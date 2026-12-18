// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/hafiles"
	"github.com/SukramJ/ha-airlock/internal/redact"
)

// ErrNotMounted is what a file tool gets where the composition root
// attached no configuration folder: it reads nothing, it never falls back
// to another path.
var ErrNotMounted = errors.New("the configuration folder of Home Assistant is not mounted into the App, so no file is read")

// Folder is Home Assistant's configuration folder as the gate reads it:
// internal/hafiles, which holds the floor and the limits.
type Folder interface {
	List(folder string) (hafiles.Listing, error)
	Read(ctx context.Context, path string) (hafiles.File, error)
}

// confinedFiles is the configuration folder the gate hands a tool of R4:
// it passes the accesses the tool declares and refuses every other, and it
// redacts every file before the tool holds its text (ADR 0020, decisions
// 5 and 9). It keeps what it handed out for the audit record: the tool
// cannot state it otherwise.
type confinedFiles struct {
	folder    Folder
	tool      string
	tier      catalog.Tier
	endpoints []catalog.Endpoint

	mu    sync.Mutex
	first *UndeclaredError
	ended bool
	// record is what was listed and read, for the audit record.
	record []audit.FileAccess
	// plain are the texts and text helpers whose state states the mode
	// text: what a file keeps under the id of any other text is hidden
	// (ADR 0033).
	plain []string
}

func confineFiles(folder Folder, tool *catalog.Tool, plain []string) *confinedFiles {
	return &confinedFiles{folder: folder, tool: tool.Name, tier: tool.Tier, endpoints: tool.Endpoints, plain: plain}
}

// secretKey says whether a file's key is the id of a text or a text
// helper not known to be in text mode: one in password mode, and one Home
// Assistant holds no state of, removed or renamed, whose captured state a
// scene may still keep. Core writes a scene's entity ids in lower case
// (homeassistant/scene.py:49 @4bd327bcfb7); a key is compared so.
func (c *confinedFiles) secretKey(key string) bool {
	key = strings.ToLower(key)
	domain, object, ok := strings.Cut(key, ".")
	return ok && object != "" && (domain == "text" || domain == "input_text") && !slices.Contains(c.plain, key)
}

// List lists a folder, if the tool declares a listing.
func (c *confinedFiles) List(ctx context.Context, folder string) (hafiles.Listing, error) {
	if err := c.pass(ctx, catalog.FileListing); err != nil {
		return hafiles.Listing{}, err
	}
	l, err := c.folder.List(folder)
	if err != nil {
		return hafiles.Listing{}, fmt.Errorf("list: %w", err)
	}
	c.note(audit.FileAccess{Op: "list", Path: folder, Shown: len(l.Entries), Hidden: l.Hidden})
	return l, nil
}

// Read reads a file, if the tool declares a read, and redacts it. The
// bytes read are hashed before redaction, so that the record names the
// file as it was.
func (c *confinedFiles) Read(ctx context.Context, path string) (catalog.FileText, error) {
	if err := c.pass(ctx, catalog.FileReading); err != nil {
		return catalog.FileText{}, err
	}
	f, err := c.folder.Read(ctx, path)
	if err != nil {
		return catalog.FileText{}, fmt.Errorf("read: %w", err)
	}
	sum := sha256.Sum256(f.Data)
	text, n := redact.YAMLHiding(string(f.Data), c.secretKey)
	out := catalog.FileText{
		Path: f.Path, Size: len(f.Data), SHA256: hex.EncodeToString(sum[:]), Modified: f.Modified, Text: text, Redactions: n,
	}
	c.note(audit.FileAccess{Op: "read", Path: path, Bytes: out.Size, SHA256: out.SHA256, Redactions: n})
	return out, nil
}

// plainTexts are the texts and text helpers in text mode, by the mode
// their state states (components/text/entity.py:57-64 @4bd327bcfb7, which
// input_text's entity inherits).
func plainTexts(ctx context.Context, core catalog.Core) ([]string, error) {
	var states []struct {
		EntityID   string `json:"entity_id"`
		Attributes struct {
			Mode json.RawMessage `json:"mode"`
		} `json:"attributes"`
	}
	if err := core.Call(ctx, "get_states", nil, &states); err != nil {
		return nil, fmt.Errorf("read the states: %w", err)
	}
	var out []string
	for _, s := range states {
		domain, _, _ := strings.Cut(s.EntityID, ".")
		if (domain == "text" || domain == "input_text") && string(s.Attributes.Mode) == `"text"` {
			out = append(out, s.EntityID)
		}
	}
	return out, nil
}

// pass checks an access before it reaches the folder: the tool's turn,
// its declaration, and that there is a folder at all.
func (c *confinedFiles) pass(ctx context.Context, access catalog.FileAccess) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("file %s: %w", access, err)
	}
	request := "file: " + access.String()
	c.mu.Lock()
	ended := c.ended
	c.mu.Unlock()
	if ended {
		return c.refuse(request + " (after the tool's turn)")
	}
	declared := false
	for i := range c.endpoints {
		if e := &c.endpoints[i]; e.ValidFor(c.tier) && e.AdmitsFile(access) {
			declared = true
		}
	}
	if !declared {
		return c.refuse(request)
	}
	// A half-wired server fails closed: without a folder no file tool
	// reads, and none is pointed anywhere else.
	if c.folder == nil {
		return ErrNotMounted
	}
	return nil
}

func (c *confinedFiles) refuse(request string) error {
	err := &UndeclaredError{Tool: c.tool, Request: request}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.first == nil {
		c.first = err
	}
	return err
}

func (c *confinedFiles) note(a audit.FileAccess) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.record = append(c.record, a)
}

func (c *confinedFiles) end() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ended = true
}

func (c *confinedFiles) violation() *UndeclaredError {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.first
}

// files is what was listed and read, for the audit record.
func (c *confinedFiles) files() []audit.FileAccess {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.record)
}

// readFiles runs a tool of R4 over the configuration folder. It is not
// announced: it writes nothing. The record holds what was listed and read
// with the hash of the bytes read, never the content (ADR 0020, decision
// 11); the result passes the same redaction as every other.
func (g *Gate) readFiles(ctx context.Context, tool *catalog.Tool, args json.RawMessage, entry *audit.Entry) Outcome {
	if tool.ReadFiles == nil {
		entry.Decision, entry.Result = "undeclared_action", "refused: the tool does not declare what it does"
		return Outcome{Message: "the tool does not declare what it does"}
	}
	// A scene the editor captured keeps a text's state in scenes.yaml,
	// under the entity's id; for a text in password mode that is the
	// secret. Without knowing which texts are not, nothing is read.
	plain, err := plainTexts(ctx, g.core)
	if err != nil {
		message, _ := redact.String(err.Error())
		entry.Decision, entry.Result = "unresolved", "refused: "+message
		return Outcome{Message: "which texts hold a secret could not be read in Home Assistant, so no file was read"}
	}
	files := confineFiles(g.files, tool, plain)
	result, err := tool.ReadFiles(ctx, files, args)
	files.end()
	if v := files.violation(); v != nil {
		entry.Decision, entry.Result = "undeclared_endpoint", "refused: "+v.Error()
		return Outcome{Message: ErrUndeclared.Error() + ", so nothing of its result is returned"}
	}
	if err != nil {
		message, _ := redact.String(err.Error())
		entry.Result = "error: " + message
		return Outcome{Allowed: true, Message: message}
	}
	own := 0
	for _, f := range files.files() {
		own += f.Redactions
	}
	outcome := finish(result, own, nil, entry) // R4: never served to a remote caller (profileFloor)
	if outcome.Output != nil {
		entry.Files = files.files()
	}
	return outcome
}

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package audit_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
)

// update rewrites the golden file of the released format. It is run once,
// when the format grows, and the diff of the file is the change reviewed.
var update = flag.Bool("update", false, "rewrite testdata/format-1.jsonl")

const golden = "testdata/format-1.jsonl"

// formatOne is one record of every shape the released format holds: an
// entry with every field set, and a write announced and closed.
func formatOne() []audit.Entry {
	return []audit.Entry{
		{
			Event: "tool_call", Client: "client-a", Tool: "config_file_read",
			Arguments: json.RawMessage(`{"path":"configuration.yaml"}`),
			Decision:  "allow", Rules: []string{"read-all"}, Approver: "owner",
			Diff: "- a\n+ b", Result: "ok", Facts: `text_mode="text"`, DurationMS: 12,
			Omitted: 3, OmittedBy: map[string]int{"rules": 2, "presence": 1},
			Files: []audit.FileAccess{
				{Op: "list", Path: ".", Shown: 4, Hidden: 1},
				{Op: "read", Path: "configuration.yaml", Bytes: 120, SHA256: strings.Repeat("ab", 32), Redactions: 2},
			},
			RulesHash: strings.Repeat("cd", 32),
		},
		{
			Event: "tool_call", Client: "client-a", Tool: "light_turn_on",
			Arguments: json.RawMessage(`{"entity_id":"light.kitchen"}`),
			Decision:  "allow", Rules: []string{"lights"}, RulesHash: strings.Repeat("cd", 32),
			Phase: audit.PhaseIntent,
		},
		{
			Event: "tool_call", Client: "client-a", Tool: "light_turn_on",
			Decision: "allow", Rules: []string{"lights"}, RulesHash: strings.Repeat("cd", 32),
			Result: "ok", DurationMS: 40, Intent: 2,
		},
	}
}

// writeFormatOne appends formatOne to a new log at path, at fixed times.
func writeFormatOne(t *testing.T, path string) {
	t.Helper()
	at := time.Date(2026, 12, 19, 18, 0, 0, 123_000_000, time.UTC)
	log, err := audit.Open(path, audit.WithClock(func() time.Time {
		at = at.Add(time.Second)
		return at
	}))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	entries := formatOne()
	for i := range entries {
		if _, err := log.Append(context.Background(), entries[i]); err != nil {
			t.Fatalf("append %d: %v", i, err)
		}
	}
	if err := log.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
}

// The released format only grows (ADR 0037): a log of format 1 verifies
// under every later server, and this server writes format 1 byte for byte
// as it was released. A renamed, removed or retyped field, a changed
// envelope or hash, or a "v" written for format 1 changes the bytes.
func TestTheReleasedFormatVerifiesAndEncodesAsItDid(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	writeFormatOne(t, path)
	written, err := os.ReadFile(path) //nolint:gosec // test file below t.TempDir
	if err != nil {
		t.Fatalf("read log: %v", err)
	}
	if *update {
		if err := os.WriteFile(golden, written, 0o600); err != nil {
			t.Fatalf("write golden: %v", err)
		}
	}
	released, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}

	summary, err := audit.VerifyFile(golden)
	if err != nil || summary.Records != 3 || len(summary.Open) != 0 {
		t.Fatalf("the released log: %d records, %d open, %v", summary.Records, len(summary.Open), err)
	}
	if !bytes.Equal(written, released) {
		t.Fatalf("this server writes format 1 otherwise than released:\nwritten:\n%s\nreleased:\n%s", written, released)
	}
}

// appendLine appends to the log at path one line whose entry is raw with
// the log's next sequence number and previous hash, and a hash that
// matches: a line a server of another format could have written.
func appendLine(t *testing.T, path, raw string) {
	t.Helper()
	summary, err := audit.VerifyFile(path)
	if err != nil {
		t.Fatalf("verify before: %v", err)
	}
	entry := strings.NewReplacer("SEQ", jsonNumber(summary.Records+1), "PREV", summary.Head).Replace(raw)
	sum := sha256.Sum256([]byte(entry))
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600) //nolint:gosec // test file below t.TempDir
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := file.WriteString(`{"hash":"` + hex.EncodeToString(sum[:]) + `","entry":` + entry + "}\n"); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
}

func jsonNumber(n uint64) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// A line of a format above this server's is reported as newer, never as
// broken, and the log is not opened for appending. The controls: the
// same line as format 1, with and without "v", verifies; the newer line
// with one byte changed is broken.
func TestALineOfANewerFormatIsRefusedNotCalledBroken(t *testing.T) {
	t.Parallel()
	const line = `{"v":VER,"seq":SEQ,"prev":"PREV","time":"2026-12-19T18:00:09Z","event":"tool_call","phase":"later"}`
	for _, c := range []struct {
		name, version string
		newer, broken bool
		changed       bool
	}{
		{name: "newer", version: "2", newer: true},
		{name: "newer and changed", version: "2", broken: true, changed: true},
		{name: "format 1 with a phase it does not know", version: "1", broken: true},
		{name: "not a version", version: "-1", broken: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			path := writeLog(t, 2)
			appendLine(t, path, strings.Replace(line, "VER", c.version, 1))
			if c.changed {
				data, err := os.ReadFile(path) //nolint:gosec // test file below t.TempDir
				if err != nil {
					t.Fatalf("read: %v", err)
				}
				data = bytes.Replace(data, []byte(`"phase":"later"`), []byte(`"phase":"lateR"`), 1)
				if err := os.WriteFile(path, data, 0o600); err != nil {
					t.Fatalf("write: %v", err)
				}
			}

			summary, err := audit.VerifyFile(path)
			if errors.Is(err, audit.ErrNewer) != c.newer || errors.Is(err, audit.ErrBroken) != c.broken {
				t.Fatalf("verify: %v; want newer %t, broken %t", err, c.newer, c.broken)
			}
			if summary.Records != 2 {
				t.Fatalf("verify checked %d records before the line, want 2", summary.Records)
			}
			if c.newer && !strings.Contains(err.Error(), "line 3: audit log was written by a newer ha-airlock: format 2") {
				t.Fatalf("verify names %q", err)
			}
			log, err := audit.Open(path)
			if err == nil {
				_ = log.Close()
				t.Fatal("a log holding the line was opened for appending")
			}
			if errors.Is(err, audit.ErrNewer) != c.newer {
				t.Fatalf("open: %v; want newer %t", err, c.newer)
			}
		})
	}
}

// A line of format 1 that names its version verifies as one without it:
// "v" is read, not required.
func TestALineOfFormatOneMayNameItsVersion(t *testing.T) {
	t.Parallel()
	path := writeLog(t, 2)
	appendLine(t, path, `{"v":1,"seq":SEQ,"prev":"PREV","time":"2026-12-19T18:00:09Z","event":"tool_call"}`)
	if summary, err := audit.VerifyFile(path); err != nil || summary.Records != 3 {
		t.Fatalf("verify: %d records, %v", summary.Records, err)
	}
}

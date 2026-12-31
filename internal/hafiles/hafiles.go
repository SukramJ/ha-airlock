// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package hafiles is the only code that opens Home Assistant's
// configuration folder, which the Supervisor mounts read-only into the App
// (ADR 0020). It holds one os.Root over the mount, the floor of what is
// never read whatever the owner's rules say, and the limits of a read, and
// it returns bytes or a refusal. It never writes: the mount is read-only,
// and the package has no call that writes.
//
// It does not decide, redact or audit: the gate does, around every call.
package hafiles

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Mount is where the Supervisor mounts Home Assistant's configuration
// folder for the map homeassistant_config (supervisor/docker/app.py:519-530,
// docker/const.py:204 @0097bc7). Inside the App, /config is the App's own
// folder, not Home Assistant's.
const Mount = "/homeassistant"

// MaxSize is the largest file that is read. A larger one is refused with
// its size, never cut (ADR 0020, decision 8).
const MaxSize = 256 << 10

// maxListed is the most entries a folder may hold to be listed; a folder
// with more is refused, not cut.
const maxListed = 10000

// maxWalked is the most entries the search for a secrets.yaml that
// includes other files visits before it gives up and refuses the read.
const maxWalked = 200000

// maxSecrets is the largest secrets.yaml that is searched for an include;
// a larger one refuses every read.
const maxSecrets = 1 << 20

// maxPath bounds a path argument.
const maxPath = 1024

// codeFolders hold code Home Assistant or a browser runs, or files it
// serves or keeps: never read (ADR 0020, decision 2).
var codeFolders = []string{"custom_components", "python_scripts", "pyscript", "www", "deps", "tts", "image", "backups"}

// secretsFile is the one name annotatedyaml opens for !secret
// (annotatedyaml 1.0.2 const.py:3, loader.py:77, as pinned by Core's
// pyproject.toml:36 @7cabde12812).
const secretsFile = "secrets.yaml"

// The errors a caller matches. A refusal is ErrRefused, with the reason in
// its text; a path that passes the floor but holds nothing is ErrNotFound.
var (
	ErrRefused  = errors.New("refused")
	ErrNotFound = errors.New("there is no such file or folder")
)

// Refusal is a path the floor or the limits refuse. Its reason is fixed
// text of this package; the path is the caller's own argument.
type Refusal struct {
	Path   string
	Reason string
}

func (r *Refusal) Error() string { return fmt.Sprintf("%q is not read: %s", r.Path, r.Reason) }

// Unwrap makes every Refusal match ErrRefused.
func (r *Refusal) Unwrap() error { return ErrRefused }

// The reasons of a refusal.
const (
	ReasonShape    = "the path is not a relative path of plain names"
	ReasonHidden   = "a name starting with a dot is never read"
	ReasonSecrets  = "a name containing \"secret\" is never read"
	ReasonCode     = "a folder of code or of served files is never read"
	ReasonKind     = "only *.yaml files and templates under custom_templates/ are read"
	ReasonLink     = "a link is never followed"
	ReasonNames    = "a file with more than one name is never read"
	ReasonNotFile  = "it is not a regular file"
	ReasonNotDir   = "it is not a folder"
	ReasonText     = "it is not UTF-8 text"
	ReasonChanged  = "it changed while it was opened"
	ReasonMany     = "the folder holds too many entries to list"
	ReasonIncludes = "a secrets.yaml includes other files, so a file of any name may hold secrets; " +
		"nothing is read while it does"
	ReasonSearch      = "the folders could not be searched for a secrets.yaml that includes other files"
	ReasonSecretsKind = "a secrets.yaml is a link or no regular file, so another file may hold the secrets; " +
		"nothing is read while it is"
)

// TooLarge is a file over MaxSize: refused with its size.
type TooLarge struct {
	Path string
	Size int64
}

func (t *TooLarge) Error() string {
	return fmt.Sprintf("%q is not read: it has %d bytes, more than %d", t.Path, t.Size, MaxSize)
}

// Unwrap makes a TooLarge match ErrRefused.
func (t *TooLarge) Unwrap() error { return ErrRefused }

// Root is Home Assistant's configuration folder, opened once.
type Root struct {
	root *os.Root
	dir  string
	scan Scanner
}

// A Scanner says why nothing is read while a secrets.yaml below dir
// includes other files (ADR 0021), empty where none does. It is the only
// code that reads a secrets.yaml.
type Scanner func(ctx context.Context, dir string) string

// Open opens the folder at dir, which is Mount in the App. scan searches
// it for a secrets.yaml that includes other files before every read; a nil
// scan refuses every read.
func Open(dir string, scan Scanner) (*Root, error) {
	r, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("open Home Assistant's configuration folder: %w", err)
	}
	return &Root{root: r, dir: dir, scan: scan}, nil
}

// Close closes the folder.
func (r *Root) Close() error { return r.root.Close() }

// Entry is one entry of a listed folder.
type Entry struct {
	Name     string
	Folder   bool
	Size     int64
	Modified time.Time
}

// Listing is what a folder holds that the floor admits, and how many
// entries it hides, without their names.
type Listing struct {
	Folder  string
	Entries []Entry
	Hidden  int
}

// File is a file read whole.
type File struct {
	Path     string
	Data     []byte
	Modified time.Time
}

// Read reads the regular file at p, a relative slash-separated path, if
// the floor admits it, no link is on its way, it has one name, it holds at
// most MaxSize bytes of UTF-8 text, and no secrets.yaml includes other
// files.
func (r *Root) Read(ctx context.Context, p string) (File, error) {
	if reason := admitted(p, false); reason != "" {
		return File{}, &Refusal{Path: p, Reason: reason}
	}
	reason := ReasonSearch
	if r.scan != nil {
		reason = r.scan(ctx, r.dir)
	}
	if reason != "" {
		return File{}, &Refusal{Path: p, Reason: reason}
	}
	info, err := r.walk(p, false)
	if err != nil {
		return File{}, err
	}
	if info.Size() > MaxSize {
		return File{}, &TooLarge{Path: p, Size: info.Size()}
	}
	f, err := r.root.Open(p)
	if err != nil {
		return File{}, opened(p, err)
	}
	defer func() { _ = f.Close() }()
	// What is read is what was checked: a file put in its place between
	// the check and the open is refused.
	if now, err := f.Stat(); err != nil || !os.SameFile(now, info) {
		return File{}, &Refusal{Path: p, Reason: ReasonChanged}
	}
	data, err := io.ReadAll(io.LimitReader(f, MaxSize+1))
	if err != nil {
		return File{}, fmt.Errorf("read %q: %w", p, err)
	}
	if len(data) > MaxSize {
		return File{}, &TooLarge{Path: p, Size: int64(len(data))}
	}
	if !utf8.Valid(data) || slices.Contains(data, 0) {
		return File{}, &Refusal{Path: p, Reason: ReasonText}
	}
	return File{Path: p, Data: data, Modified: info.ModTime()}, nil
}

// List lists one folder, "" for the configuration folder itself: the
// folders and files the floor admits, by name, and the count of the
// entries it hides. It does not descend.
func (r *Root) List(folder string) (Listing, error) {
	if reason := admitted(folder, true); reason != "" {
		return Listing{}, &Refusal{Path: folder, Reason: reason}
	}
	name := folder
	if name == "" {
		name = "."
	}
	var info fs.FileInfo
	if folder != "" {
		var err error
		if info, err = r.walk(folder, true); err != nil {
			return Listing{}, err
		}
	} else {
		var err error
		if info, err = r.root.Lstat("."); err != nil {
			return Listing{}, fmt.Errorf("read the configuration folder: %w", err)
		}
	}
	f, err := r.root.Open(name)
	if err != nil {
		return Listing{}, opened(folder, err)
	}
	defer func() { _ = f.Close() }()
	if now, err := f.Stat(); err != nil || !os.SameFile(now, info) {
		return Listing{}, &Refusal{Path: folder, Reason: ReasonChanged}
	}
	entries, err := f.ReadDir(maxListed + 1)
	if err != nil && !errors.Is(err, io.EOF) {
		return Listing{}, fmt.Errorf("list %q: %w", folder, err)
	}
	if len(entries) > maxListed {
		return Listing{}, &Refusal{Path: folder, Reason: ReasonMany}
	}
	out := Listing{Folder: folder, Entries: []Entry{}}
	for _, e := range entries {
		child := e.Name()
		if folder != "" {
			child = folder + "/" + child
		}
		entry, shown := listed(e, child)
		if !shown {
			out.Hidden++
			continue
		}
		out.Entries = append(out.Entries, entry)
	}
	slices.SortFunc(out.Entries, func(a, b Entry) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}

// listed says whether an entry is shown, and how. DirEntry.Info does not
// follow a link, so a link is hidden as a link.
func listed(e fs.DirEntry, child string) (Entry, bool) {
	info, err := e.Info()
	if err != nil {
		return Entry{}, false
	}
	switch mode := info.Mode(); {
	case mode.IsDir():
		if admitted(child, true) != "" {
			return Entry{}, false
		}
		return Entry{Name: e.Name(), Folder: true, Modified: info.ModTime()}, true
	case mode.IsRegular():
		if admitted(child, false) != "" || names(info) > 1 {
			return Entry{}, false
		}
		return Entry{Name: e.Name(), Size: info.Size(), Modified: info.ModTime()}, true
	}
	return Entry{}, false
}

// walk checks every component of p without following a link: each folder
// on the way is a folder, the last is a folder or a regular file with one
// name as wanted. It returns what the last one is.
func (r *Root) walk(p string, folder bool) (fs.FileInfo, error) {
	parts := strings.Split(p, "/")
	var info fs.FileInfo
	for i := range parts {
		sub := strings.Join(parts[:i+1], "/")
		var err error
		info, err = r.root.Lstat(sub)
		if err != nil {
			return nil, opened(p, err)
		}
		last := i == len(parts)-1
		switch mode := info.Mode(); {
		case mode&fs.ModeSymlink != 0:
			return nil, &Refusal{Path: p, Reason: ReasonLink}
		case !last || folder:
			if !mode.IsDir() {
				return nil, &Refusal{Path: p, Reason: ReasonNotDir}
			}
		case !mode.IsRegular():
			return nil, &Refusal{Path: p, Reason: ReasonNotFile}
		case names(info) > 1:
			// A hard link gives secrets.yaml a second name the floor
			// would not know (ADR 0020, decision 8).
			return nil, &Refusal{Path: p, Reason: ReasonNames}
		}
	}
	return info, nil
}

// opened turns an error of the root into a refusal or ErrNotFound. A path
// the root refuses as leaving it is a link that leads out.
func opened(p string, err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%q: %w", p, ErrNotFound)
	}
	var pe *fs.PathError
	if errors.As(err, &pe) && strings.Contains(pe.Err.Error(), "escapes") {
		return &Refusal{Path: p, Reason: ReasonLink}
	}
	return fmt.Errorf("open %q: %w", p, err)
}

// admitted returns why the floor refuses p, empty where it admits it. A
// folder is "" for the configuration folder itself, or a path of plain
// names; a file is a path of plain names whose last is a *.yaml file, or a
// *.jinja template under custom_templates/ (ADR 0020, decisions 2 and 7).
func admitted(p string, folder bool) string {
	if p == "" && folder {
		return ""
	}
	if len(p) > maxPath || !utf8.ValidString(p) || path.IsAbs(p) {
		return ReasonShape
	}
	parts := strings.Split(p, "/")
	for _, part := range parts {
		if part == "" || part == "." || part == ".." || strings.ContainsFunc(part, func(c rune) bool { return c < 0x20 || c == 0x7f || c == '\\' }) {
			return ReasonShape
		}
	}
	for _, part := range parts {
		lower := strings.ToLower(part)
		switch {
		case strings.HasPrefix(part, "."):
			return ReasonHidden
		case strings.Contains(lower, "secret"):
			// annotatedyaml opens only secrets.yaml, but copies under
			// other names hold the same values (measured: secrets.yaml.pre-m11
			// on the test instance; old_secrets.yaml is as likely), and
			// other tools keep secret.yaml.
			return ReasonSecrets
		case slices.Contains(codeFolders, lower):
			return ReasonCode
		}
	}
	if folder {
		return ""
	}
	last := parts[len(parts)-1]
	switch {
	case strings.HasSuffix(last, ".yaml") && len(last) > len(".yaml"):
		return ""
	case parts[0] == "custom_templates" && len(parts) > 1 && strings.HasSuffix(last, ".jinja") && len(last) > len(".jinja"):
		return ""
	}
	return ReasonKind
}

// yamlTag is a tag or a %TAG directive. A tag can be written escaped
// (!%69nclude) or through a %TAG handle, so the search refuses every tag
// in a secrets.yaml, not the word !include alone; a "!" inside a plain
// word, as in a password, is no tag. One directly after a colon is one
// behind a quoted key of a flow mapping, {"a":!include b.yaml}; elsewhere,
// as in a:!b, it is taken for one, the safe side. A byte order mark may
// stand before the first tag.
var yamlTag = regexp.MustCompile(`(?m)(?:^|[\s\[\]{},:\x{FEFF}])!|^\x{FEFF}?%TAG`)

// InProcess searches dir for a secrets.yaml that includes other files in
// this process. The helper runs it; the server runs the helper (Helper),
// because the App's AppArmor profile denies the server every secrets.yaml.
func InProcess(_ context.Context, dir string) string {
	r, err := os.OpenRoot(dir)
	if err != nil {
		return ReasonSearch
	}
	defer func() { _ = r.Close() }()
	return secretsInclude(r.FS())
}

// secretsInclude returns why nothing is read while a secrets.yaml anywhere
// below fsys includes other files, empty where none does.
//
// annotatedyaml loads secrets.yaml with its full loader, so !include and
// the !include_dir_* tags work inside it, and the secrets then come from a
// file of any name (loader.py:82, :251, :369-379 of annotatedyaml 1.0.2;
// measured). The floor knows secrets by name; it cannot know such a file.
// Any secrets.yaml is searched, because the lookup starts in the folder of
// the file that carries !secret (loader.py:51-61, :360). A tag in a
// comment counts too: the search does not parse.
func secretsInclude(fsys fs.FS) string {
	walked := 0
	reason := ""
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		walked++
		if walked > maxWalked {
			return errors.New("too many entries")
		}
		if d.Name() != secretsFile || d.IsDir() {
			return nil
		}
		// A secrets.yaml that is a link makes its target hold the
		// secrets under the target's name; one that is no regular file
		// could block the search. Neither is opened.
		if !d.Type().IsRegular() {
			reason = ReasonSecretsKind
			return fs.SkipAll
		}
		f, err := fsys.Open(p)
		if err != nil {
			return err
		}
		data, err := io.ReadAll(io.LimitReader(f, maxSecrets+1))
		_ = f.Close()
		if err != nil {
			return err
		}
		if len(data) > maxSecrets || yamlTag.Match(data) {
			reason = ReasonIncludes
			return fs.SkipAll
		}
		return nil
	})
	if err != nil {
		return ReasonSearch
	}
	return reason
}

// HelperPath is where the image puts the helper (Dockerfile). apparmor.txt
// moves an exec of exactly this path into the profile secrets_scan, which
// may read files named secrets.yaml and list folders, and nothing else below the mount.
const HelperPath = "/app/ha-airlock-secrets"

// helperTimeout bounds one search by the helper.
const helperTimeout = 30 * time.Second

// The helper's answer is one of these words and a newline; every other
// answer, an exit other than 0 and a helper that does not end in time
// refuse the read.
var answers = map[string]string{
	"none":     "",
	"includes": ReasonIncludes,
	"kind":     ReasonSecretsKind,
	"search":   ReasonSearch,
}

// Answer is the helper's answer for dir: InProcess as a word.
func Answer(ctx context.Context, dir string) string {
	reason := InProcess(ctx, dir)
	for word, r := range answers {
		if r == reason {
			return word + "\n"
		}
	}
	return "search\n"
}

// Helper runs the program at program in dir, with no argument, no environment
// and nothing on its input, and takes its one-word answer: the process
// that serves the network never opens a secrets.yaml itself.
func Helper(program string) Scanner {
	return func(ctx context.Context, dir string) string {
		ctx, cancel := context.WithTimeout(ctx, helperTimeout)
		defer cancel()
		cmd := exec.CommandContext(ctx, program)
		cmd.Dir = dir
		// An empty list, not nil: nil would hand the helper the server's
		// environment, the Supervisor's token among it.
		cmd.Env = []string{}
		cmd.WaitDelay = time.Second
		var out capped
		cmd.Stdout = &out
		if err := cmd.Run(); err != nil || out.over {
			return ReasonSearch
		}
		word, ok := strings.CutSuffix(out.buf.String(), "\n")
		if !ok {
			return ReasonSearch
		}
		reason, ok := answers[word]
		if !ok {
			return ReasonSearch
		}
		return reason
	}
}

// capped keeps at most 64 bytes of the helper's answer; more marks it over.
type capped struct {
	buf  bytes.Buffer
	over bool
}

func (c *capped) Write(p []byte) (int, error) {
	if c.buf.Len()+len(p) > 64 {
		c.over = true
		return 0, errors.New("the answer is too long")
	}
	return c.buf.Write(p)
}

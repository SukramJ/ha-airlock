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
	"reflect"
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

// grown are the records the format grew by since its release, appended
// behind the released ones so that those keep their bytes.
func grown() []audit.Entry {
	return []audit.Entry{{Event: "session_opened", Client: "client-a", Approver: "owner", Session: "0123456789abcdef"}}
}

// leftOpen is an announcement no outcome follows: the next start closes
// it as outcome_unknown.
var leftOpen = audit.Entry{
	Event: "tool_call", Client: "client-a", Tool: "switch_turn_off",
	Arguments: json.RawMessage(`{"entity_id":"switch.pump"}`), Decision: "allow", Phase: audit.PhaseIntent,
}

// writeFormatOne appends formatOne and leftOpen to a new log at path, at
// fixed times, opens it again as a start does, which closes leftOpen, and
// appends grown.
func writeFormatOne(t *testing.T, path string) {
	t.Helper()
	at := time.Date(2026, 12, 19, 18, 0, 0, 123_000_000, time.UTC)
	clock := audit.WithClock(func() time.Time {
		at = at.Add(time.Second)
		return at
	})
	log, err := audit.Open(path, clock)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	entries := append(formatOne(), leftOpen)
	for i := range entries {
		if _, err := log.Append(context.Background(), entries[i]); err != nil {
			t.Fatalf("append %d: %v", i, err)
		}
	}
	if err := log.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	log, err = audit.Open(path, clock)
	if err != nil {
		t.Fatalf("open again: %v", err)
	}
	if closed, err := log.CloseLeftOpen(context.Background()); err != nil || len(closed) != 1 {
		t.Fatalf("close left open: %v, %v", closed, err)
	}
	more := grown()
	for i := range more {
		if _, err := log.Append(context.Background(), more[i]); err != nil {
			t.Fatalf("append what the format grew by, %d: %v", i, err)
		}
	}
	if err := log.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
}

// formatOne and grown set every field of Entry and FileAccess in one of
// their records: a field added to either without a value here fails, so the
// golden file grows with the format.
func TestTheReleasedFormatSetsEveryField(t *testing.T) {
	t.Parallel()
	entries := append(formatOne(), grown()...)
	for _, typ := range []reflect.Type{reflect.TypeFor[audit.Entry](), reflect.TypeFor[audit.FileAccess]()} {
		for i := range typ.NumField() {
			set := false
			for j := range entries {
				values := []reflect.Value{reflect.ValueOf(entries[j])}
				if typ != values[0].Type() {
					values = values[:0]
					for _, f := range entries[j].Files {
						values = append(values, reflect.ValueOf(f))
					}
				}
				for _, v := range values {
					set = set || !v.Field(i).IsZero()
				}
			}
			if !set {
				t.Errorf("no record of the golden file sets %s.%s", typ.Name(), typ.Field(i).Name)
			}
		}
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
	if err != nil || summary.Records != 6 || len(summary.Open) != 0 || len(summary.Unknown) != 1 {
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
	if err != nil && !errors.Is(err, audit.ErrNewer) {
		t.Fatalf("verify before: %v", err)
	}
	entry := strings.NewReplacer("SEQ", jsonNumber(summary.Records+1), "PREV", summary.Head).Replace(raw)
	hash := sha256.Sum256([]byte(entry))
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600) //nolint:gosec // test file below t.TempDir
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := file.WriteString(`{"hash":"` + hex.EncodeToString(hash[:]) + `","entry":` + entry + "}\n"); err != nil {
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
		{name: "newer", version: "3", newer: true},
		{name: "newer and changed", version: "3", broken: true, changed: true},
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
			if want := map[bool]uint64{true: 3, false: 2}[c.newer]; summary.Records != want {
				t.Fatalf("verify checked the chain of %d records, want %d", summary.Records, want)
			}
			if c.newer && !strings.Contains(err.Error(), "line 3: audit log was written by a newer ha-airlock: format 3") {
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

// replaceLine replaces line n (from 1) of the log at path with a line
// whose entry is raw and whose hash matches it: the hash has no key, so
// whoever can write the file can make one.
func replaceLine(t *testing.T, path string, n int, raw string) {
	t.Helper()
	lines := readLines(t, path)
	hash := sha256.Sum256([]byte(raw))
	lines[n-1] = `{"hash":"` + hex.EncodeToString(hash[:]) + `","entry":` + raw + `}`
	writeLines(t, path, lines)
}

// A changed line that names a newer format is a break, not a newer
// line: its seq and prev are checked as every line's are, and so is the
// chain after it. The version decides only what this server cannot
// check, a line's content.
func TestAChangedLineThatNamesANewerFormatIsBroken(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, entry string }{
		{"no chain at all", `{"v":3}`},
		{"a key of another case", `{"V":7,"seq":2,"prev":"x"}`},
		{"the wrong prev", `{"v":3,"seq":2,"prev":"` + strings.Repeat("0", 64) + `","time":"2026-12-19T18:00:09Z","event":"x"}`},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			path := writeLog(t, 3)
			replaceLine(t, path, 2, c.entry)
			if _, err := audit.VerifyFile(path); !errors.Is(err, audit.ErrBroken) || errors.Is(err, audit.ErrNewer) {
				t.Fatalf("verify: %v, want broken", err)
			}
		})
	}
	t.Run("a line after a newer one", func(t *testing.T) {
		t.Parallel()
		path := writeLog(t, 2)
		appendLine(t, path, `{"v":3,"seq":SEQ,"prev":"PREV","time":"2026-12-19T18:00:09Z","event":"tool_call"}`)
		appendLine(t, path, `{"seq":SEQ,"prev":"PREV","time":"2026-12-19T18:00:10Z","event":"tool_call"}`)
		if summary, err := audit.VerifyFile(path); !errors.Is(err, audit.ErrNewer) || summary.Records != 4 {
			t.Fatalf("an intact chain past a newer line: %d records, %v; want 4, newer", summary.Records, err)
		}
		lines := readLines(t, path)
		lines[3] = strings.Replace(lines[3], `"tool_call"`, `"tool_cal1"`, 1)
		writeLines(t, path, lines)
		if _, err := audit.VerifyFile(path); !errors.Is(err, audit.ErrBroken) {
			t.Fatalf("a changed line past a newer one: %v, want broken", err)
		}
	})
}

// A running server's log is read through Read and Last: a newer line in
// it was put there behind the one writer's back, and is a break there,
// not a newer format (ADR 0037).
func TestANewerLineInAnOpenLogIsABreak(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	log, err := audit.Open(path, standing("tool_call"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = log.Close() })
	if _, err := log.Append(context.Background(), audit.Entry{Event: "tool_call"}); err != nil {
		t.Fatalf("append: %v", err)
	}
	appendLine(t, path, `{"v":3,"seq":SEQ,"prev":"PREV","time":"2026-12-19T18:00:09Z","event":"tool_call"}`)

	if _, err := log.Read(context.Background(), 0, 10, audit.Filter{}); !errors.Is(err, audit.ErrBroken) {
		t.Errorf("read: %v, want broken", err)
	}
	if _, _, err := log.Last(context.Background(), "tool_call"); !errors.Is(err, audit.ErrBroken) {
		t.Errorf("last: %v, want broken", err)
	}
}

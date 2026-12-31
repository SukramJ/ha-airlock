// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package audit_test

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/audit"
)

// A line is its hash and its entry and nothing else: what stands beside them
// is covered by no hash, so a text added there would pass with the chain and
// the head unchanged. The control is the same log untouched.
func TestALineHoldsNothingBesideItsHashAndItsEntry(t *testing.T) {
	t.Parallel()
	first := func(line, with string) string { return "{" + with + line[1:] }
	for name, change := range map[string]func(line string) string{
		"as written":                func(line string) string { return line },
		"a key added":               func(line string) string { return line[:len(line)-1] + `,"x":1}` },
		"a key added before":        func(line string) string { return first(line, `"note":"approved by the owner",`) },
		"another entry before":      func(line string) string { return first(line, `"entry":{"event":"approved"},`) },
		"another hash before":       func(line string) string { return first(line, `"hash":"`+strings.Repeat("0", 64)+`",`) },
		"a key of another case":     func(line string) string { return first(line, `"Entry":{"event":"approved"},`) },
		"the keys written elsewise": func(line string) string { return strings.Replace(line, `","entry":`, `", "entry":`, 1) },
		"space behind the line":     func(line string) string { return line + " " },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			for n, at := range map[string]int{"the first line": 0, "a line inside": 1, "the last line": 2} {
				path := writeLog(t, 3)
				before, err := audit.VerifyFile(path)
				if err != nil {
					t.Fatal(err)
				}
				lines := readLines(t, path)
				lines[at] = change(lines[at])
				writeLines(t, path, lines)
				after, err := audit.VerifyFile(path)
				if name == "as written" {
					if err != nil || after.Head != before.Head {
						t.Fatalf("%s: %v", n, err)
					}
					continue
				}
				if !errors.Is(err, audit.ErrBroken) {
					t.Errorf("%s: verify says %v, want broken", n, err)
				}
				if log, err := audit.Open(path); err == nil {
					_ = log.Close()
					t.Errorf("%s: a log holding the line was opened", n)
				}
			}
		})
	}
}

// What an entry holds stands in the file as it was hashed, whatever a JSON
// encoder would make of it today.
func TestALineIsReadWhateverItsEntryHolds(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	log, err := audit.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	entries := []audit.Entry{
		{Event: "tool_call", Result: "<a href=\"x\">&\u2028\u2029\x00\x7f\ufffd\U0001f600 \xff"},
		{Event: "tool_call", Arguments: json.RawMessage(`{ "n": 1e400, "b" : 12345678901234567890, "h":"<&>\u003c\u2028" , "e":"\ud83d\ude00" }`)},
	}
	for i := range entries {
		if _, err := log.Append(context.Background(), entries[i]); err != nil {
			t.Fatal(err)
		}
	}
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}
	// Bytes an encoder of another Go version could have chosen.
	appendLine(t, path, `{"seq":SEQ,"prev":"PREV", "time":"2026-12-19T18:00:09Z","event":"tool_call","result":"<b>&"}`)
	if summary, err := audit.VerifyFile(path); err != nil || summary.Records != 3 {
		t.Fatalf("verify: %d records, %v", summary.Records, err)
	}
}

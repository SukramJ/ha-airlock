// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/audit"
)

// seedAudit writes entries to the audit log of a data directory, as a
// process before the server would have left them.
func seedAudit(t *testing.T, path string, entries ...audit.Entry) {
	t.Helper()
	log, err := audit.Open(path)
	if err != nil {
		t.Fatalf("open audit log: %v", err)
	}
	for i := range entries {
		if _, err := log.Append(context.Background(), entries[i]); err != nil {
			t.Fatalf("append: %v", err)
		}
	}
	if err := log.Close(); err != nil {
		t.Fatalf("close audit log: %v", err)
	}
}

var seededIntent = audit.Entry{
	Event: "tool_call", Phase: audit.PhaseIntent, Client: "client-a", Tool: "switch_on",
	Arguments: json.RawMessage(`{"entity_id":"input_boolean.ha_airlock_test"}`), Decision: "allow",
}

// A server started on a log whose last write was announced and never
// closed records, before it writes or serves anything else, that the
// write's outcome is unknown. A log whose write was closed gets no such
// record.
func TestStartClosesAnIntentLeftOpenBeforeItServes(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		seeded []audit.Entry
		want   bool
	}{
		{"left open", []audit.Entry{seededIntent}, true},
		{"closed", []audit.Entry{seededIntent, {Event: "tool_call", Intent: 1, Client: "client-a", Tool: "switch_on", Result: "done"}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := launch(t, launchSpec{prepare: func(r *running) {
				seedAudit(t, filepath.Join(r.dataDir, "audit.jsonl"), tc.seeded...)
			}})

			lines := strings.Split(strings.TrimSuffix(r.auditText(t), "\n"), "\n")
			var first struct {
				Entry audit.Entry `json:"entry"`
			}
			if err := json.Unmarshal([]byte(lines[len(tc.seeded)]), &first); err != nil {
				t.Fatal(err)
			}
			closedFirst := first.Entry.Event == audit.EventOutcomeUnknown && first.Entry.Intent == 1
			if closedFirst != tc.want {
				t.Fatalf("first record of the start = %+v, want outcome_unknown naming 1: %v\nlog:\n%s", first.Entry, tc.want, strings.Join(lines, "\n"))
			}
			if n := strings.Count(r.auditText(t), `"event":"outcome_unknown"`); n != map[bool]int{true: 1, false: 0}[tc.want] {
				t.Fatalf("outcome_unknown records = %d", n)
			}
		})
	}
}

// "audit verify" on a log whose chain holds but whose writes have no known
// outcome says which, and exits with a status of its own; the same log
// with every write closed is an ordinary success.
func TestAuditVerifyCommandReportsWritesWithoutAKnownOutcomeWithItsOwnStatus(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	seedAudit(t, path, seededIntent, seededIntent, audit.Entry{Event: audit.EventOutcomeUnknown, Intent: 1})
	var out bytes.Buffer

	code := run(context.Background(), []string{"audit", "verify", path}, environment{}, &out)

	if code != exitUnfinished {
		t.Fatalf("exit code = %d, want %d; output:\n%s", code, exitUnfinished, out.String())
	}
	if want := "writes without a known outcome: closed as unknown 1; still open 2"; !strings.Contains(out.String(), want) {
		t.Fatalf("output = %q, want it to contain %q", out.String(), want)
	}

	seedAudit(t, path, audit.Entry{Event: "tool_call", Intent: 2, Result: "done"})
	out.Reset()
	code = run(context.Background(), []string{"audit", "verify", path}, environment{}, &out)
	if code != exitUnfinished || !strings.Contains(out.String(), "still open none") {
		t.Fatalf("after closing 2: exit %d, output %q; want status %d, nothing still open", code, out.String(), exitUnfinished)
	}
}

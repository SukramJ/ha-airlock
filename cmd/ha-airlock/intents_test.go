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

// "audit verify" on a log whose chain holds but that records writes
// without a known outcome, closed as unknown at a start or still open,
// says which and exits with a status of its own; the same log with the
// write closed is an ordinary success.
func TestAuditVerifyCommandReportsWritesWithoutAKnownOutcomeWithItsOwnStatus(t *testing.T) {
	t.Parallel()
	closedAsUnknown := audit.Entry{Event: audit.EventOutcomeUnknown, Intent: 1}
	closed := audit.Entry{Event: "tool_call", Intent: 1, Result: "done"}
	for _, tc := range []struct {
		name   string
		seeded []audit.Entry
		code   int
		want   string
	}{
		{"still open", []audit.Entry{seededIntent}, exitUnfinished, "writes without a known outcome: closed as unknown none; still open 1"},
		{"closed as unknown", []audit.Entry{seededIntent, closedAsUnknown}, exitUnfinished, "writes without a known outcome: closed as unknown 1; still open none"},
		{"both", []audit.Entry{seededIntent, closedAsUnknown, seededIntent}, exitUnfinished, "closed as unknown 1; still open 3"},
		{"closed", []audit.Entry{seededIntent, closed}, exitOK, "ok: 2 records, head "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "audit.jsonl")
			seedAudit(t, path, tc.seeded...)
			var out bytes.Buffer

			code := run(context.Background(), []string{"audit", "verify", path}, environment{}, &out)

			if code != tc.code || !strings.Contains(out.String(), tc.want) {
				t.Fatalf("exit %d, output %q; want status %d and %q", code, out.String(), tc.code, tc.want)
			}
		})
	}
}

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/snapshot"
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
				openedBefore(t, r.dataDir)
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

// chainOne writes a log of one intent by hand, as a process that wrote
// before the log bounded an intent would have left it: its fields other
// than the arguments fill a line of the log almost to the limit, so that
// the record closing it would not fit one. It returns the file's bytes.
func chainOne(t *testing.T, path string) []byte {
	t.Helper()
	const genesis = "0000000000000000000000000000000000000000000000000000000000000000"
	entry := func(client string) []byte {
		body, err := json.Marshal(map[string]any{
			"seq": 1, "prev": genesis, "time": time.Date(2026, 12, 5, 8, 0, 0, 0, time.UTC),
			"event": "tool_call", "client": client, "tool": "switch_on", "decision": "allow", "phase": audit.PhaseIntent,
		})
		if err != nil {
			t.Fatal(err)
		}
		return body
	}
	// The line is the hash, the entry and the newline: the entry stays
	// below 4 MiB less the hash's keys, its closing record (without the
	// phase, with the intent and a result) above 4 MiB less 1 KiB.
	const lineLimit, wrapper = 4 << 20, len(`{"hash":"`) + 64 + len(`","entry":`) + len("}\n")
	body := entry(strings.Repeat("c", lineLimit-wrapper-len(entry(""))-8))
	sum := sha256.Sum256(body)
	data := []byte(`{"hash":"` + hex.EncodeToString(sum[:]) + `","entry":` + string(body) + "}\n")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if summary, err := audit.VerifyFile(path); err != nil || len(summary.Open) != 1 {
		t.Fatalf("the seeded log: %+v, %v", summary, err)
	}
	return data
}

// openedBefore marks a seeded data directory as one a server opened, so
// that its start is one in place and not one after a restore (ADR 0051).
func openedBefore(t *testing.T, dataDir string) {
	t.Helper()
	if err := snapshot.Mark(dataDir); err != nil {
		t.Fatal(err)
	}
}

// A start that cannot close what a process before it left open does not
// serve: a server that wrote past an unclosed intent would bury it. The
// log is left as it was, for the next start to close.
func TestStartFailsClosedWhenAnOpenIntentCannotBeClosed(t *testing.T) {
	t.Parallel()
	var seeded []byte
	var code int
	r := launch(t, launchSpec{exited: &code, prepare: func(r *running) {
		seeded = chainOne(t, filepath.Join(r.dataDir, "audit.jsonl"))
		openedBefore(t, r.dataDir)
	}})

	if code == exitOK || !strings.Contains(r.log.String(), "close the intents left open") || !strings.Contains(r.log.String(), "too large") {
		t.Fatalf("exit %d; log:\n%s", code, r.log.String())
	}
	after, err := os.ReadFile(filepath.Join(r.dataDir, "audit.jsonl")) //nolint:gosec // test file below t.TempDir
	if err != nil || !bytes.Equal(after, seeded) {
		t.Fatalf("the log changed (%d bytes, was %d): %v", len(after), len(seeded), err)
	}
}

// callRecords returns the records of the tools' calls, each with its
// sequence number, leaving out those that waited for an approval.
func (r *running) callRecords(t *testing.T, tools ...string) (entries []audit.Entry, seqs []uint64) {
	t.Helper()
	for line := range strings.Lines(r.auditText(t)) {
		var rec struct {
			Entry struct {
				Seq uint64 `json:"seq"`
				audit.Entry
			} `json:"entry"`
		}
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatal(err)
		}
		if e := rec.Entry; e.Event == "tool_call" && slices.Contains(tools, e.Tool) && e.Result != "waiting for approval" {
			entries, seqs = append(entries, e.Entry), append(seqs, e.Seq)
		}
	}
	return entries, seqs
}

// Through the composition root, a write leaves its intent, with the
// arguments, before its outcome, which names it; a change's journal entry
// names it too. The control: a read leaves one record with neither.
func TestServedWriteLeavesItsIntentBeforeItsOutcome(t *testing.T) {
	t.Parallel()
	check := func(t *testing.T, mine []audit.Entry, seqs []uint64) {
		t.Helper()
		if len(mine) != 3 {
			t.Fatalf("%d records of the calls, want intent, outcome, read: %+v", len(mine), mine)
		}
		intent, outcome, read := mine[0], mine[1], mine[2]
		if intent.Phase != audit.PhaseIntent || len(intent.Arguments) == 0 || intent.Result != "" {
			t.Fatalf("intent = %+v", intent)
		}
		if outcome.Intent != seqs[0] || len(outcome.Arguments) != 0 || !strings.HasPrefix(outcome.Result, "ok: ") {
			t.Fatalf("outcome = %+v, intent at %d", outcome, seqs[0])
		}
		if read.Phase != "" || read.Intent != 0 {
			t.Fatalf("read = %+v", read)
		}
	}
	t.Run("change", func(t *testing.T) {
		t.Parallel()
		k := keyedCreations()[1]
		r, accessToken := k.start(t)
		if text, isError := r.approvedCreation(t, accessToken, &k); isError {
			t.Fatalf("the creation failed: %s", text)
		}
		if text, isError := r.callToolWith(t, accessToken, "states_get", map[string]any{"entity_ids": []string{"input_boolean.guests"}}); isError {
			t.Fatalf("the read failed: %s", text)
		}
		mine, seqs := r.callRecords(t, k.tool, "states_get")
		check(t, mine, seqs)
		if journal := r.journal(t); len(journal) != 1 || journal[0].Intent != seqs[0] {
			t.Fatalf("journal = %+v", journal)
		}
	})
	t.Run("action", func(t *testing.T) {
		t.Parallel()
		turnOn := map[string]string{"entity_id": "switch.x"}
		e := registryEntry("switch.x", "demo", "null", "null")
		r := startRegistryServer(t, []string{rule("on", `{"profile":"local"}`, `{"domains":["switch"]}`, "control", "allow")}, map[string]string{
			"config/device_registry/list":        "[]",
			"config/entity_registry/get":         e,
			"config/entity_registry/get_entries": `{"switch.x":` + e + `}`,
			"config/entity_registry/list":        `[` + e + `]`,
			"get_states":                         `[{"entity_id":"switch.x","state":"off","attributes":{}}]`,
		}, nil)
		accessToken := r.authorize(t, "local")
		if text, isError := r.callToolWith(t, accessToken, "switch_turn_on", turnOn); isError {
			t.Fatalf("the action failed: %s", text)
		}
		if text, isError := r.callToolWith(t, accessToken, "states_get", map[string]any{"entity_ids": []string{"switch.x"}}); isError {
			t.Fatalf("the read failed: %s", text)
		}
		mine, seqs := r.callRecords(t, "switch_turn_on", "states_get")
		check(t, mine, seqs)
	})
}

// Through the composition root, an administrator's undo leaves its
// intent, naming the change and the administrator, before its outcome,
// which names it; the journal's mark names it too. The control: a second
// undo, refused from the journal alone, announces nothing.
func TestServedUndoLeavesItsIntentBeforeItsOutcome(t *testing.T) {
	t.Parallel()
	k := keyedCreations()[1]
	r, accessToken := k.start(t)
	if text, isError := r.approvedCreation(t, accessToken, &k); isError {
		t.Fatalf("the creation failed: %s", text)
	}
	id := r.journal(t)[0].ID

	if got := r.undo(t, id); got.status != http.StatusOK {
		t.Fatalf("undo: status %d: %s", got.status, got.body)
	}

	undone := r.auditEvents(t, "change_undone")
	if len(undone) != 2 {
		t.Fatalf("undo recorded as %s, want its intent and its outcome", undone)
	}
	intent, outcome := undone[0], undone[1]
	if string(intent["phase"]) != `"intent"` || string(intent["arguments"]) != `{"change":"`+id+`"}` || string(intent["approver"]) != `"admin-user-id"` {
		t.Fatalf("intent = %s", intent)
	}
	if outcome["phase"] != nil || string(outcome["intent"]) != string(intent["seq"]) || outcome["arguments"] != nil {
		t.Fatalf("outcome = %s", outcome)
	}
	if mark := r.journal(t)[0].Undone; mark == nil || strconv.FormatUint(mark.Intent, 10) != string(intent["seq"]) {
		t.Fatalf("journal's mark = %+v, want intent %s", mark, intent["seq"])
	}
	if got := r.undo(t, id); got.status == http.StatusOK {
		t.Fatalf("a second undo succeeded: %s", got.body)
	}
	if n := len(r.auditEvents(t, "change_undone")); n != 2 {
		t.Fatalf("an undo refused from the journal alone was announced: %d change_undone records", n)
	}
}

// Through the composition root and the page's interface, a served write is
// listed as a pair: its outcome names its intent and carries the call's
// arguments, and the list asked to hide announcements counts it once. The
// control: a served read has no other half.
func TestServedAuditListShowsAWriteAsOnePair(t *testing.T) {
	t.Parallel()
	turnOn := map[string]string{"entity_id": "switch.x"}
	e := registryEntry("switch.x", "demo", "null", "null")
	r := startRegistryServer(t, []string{rule("on", `{"profile":"local"}`, `{"domains":["switch"]}`, "control", "allow")}, map[string]string{
		"config/device_registry/list":        "[]",
		"config/entity_registry/get":         e,
		"config/entity_registry/get_entries": `{"switch.x":` + e + `}`,
		"config/entity_registry/list":        `[` + e + `]`,
		"get_states":                         `[{"entity_id":"switch.x","state":"off","attributes":{}}]`,
	}, nil)
	accessToken := r.authorize(t, "local")
	if text, isError := r.callToolWith(t, accessToken, "switch_turn_on", turnOn); isError {
		t.Fatalf("the action failed: %s", text)
	}
	if text, isError := r.callToolWith(t, accessToken, "states_get", map[string]any{"entity_ids": []string{"switch.x"}}); isError {
		t.Fatalf("the read failed: %s", text)
	}
	type item struct {
		Seq    uint64 `json:"seq"`
		Phase  string `json:"phase"`
		Intent uint64 `json:"intent"`
		Pair   *struct {
			Seq       uint64            `json:"seq"`
			Event     string            `json:"event"`
			Arguments map[string]string `json:"arguments"`
		} `json:"pair"`
	}
	read := func(query string) (items []item, total int) {
		t.Helper()
		served := r.apiRequest(t, http.MethodGet, "/api/v1/audit?"+query, "admin-user-id", "system-admin", r.pageToken(t))
		if served.status != http.StatusOK {
			t.Fatalf("%s: status %d: %s", query, served.status, served.body)
		}
		var got struct {
			Items []item `json:"items"`
			Total int    `json:"total"`
		}
		if err := json.Unmarshal([]byte(served.body), &got); err != nil {
			t.Fatalf("%s: %v: %s", query, err, served.body)
		}
		return got.Items, got.Total
	}

	items, total := read("tool=switch_turn_on")
	if total != 2 || len(items) != 2 {
		t.Fatalf("the write: %d records, total %d; want intent and outcome", len(items), total)
	}
	outcome, intent := items[0], items[1]
	if intent.Phase != "intent" || intent.Pair == nil || intent.Pair.Seq != outcome.Seq {
		t.Errorf("intent %+v does not name its outcome %d", intent, outcome.Seq)
	}
	if outcome.Intent != intent.Seq || outcome.Pair == nil || outcome.Pair.Seq != intent.Seq ||
		outcome.Pair.Arguments["entity_id"] != "switch.x" {
		t.Errorf("outcome %+v does not name its intent %d with the call's arguments", outcome, intent.Seq)
	}
	if hidden, total := read("tool=switch_turn_on&announcements=hide"); total != 1 || len(hidden) != 1 || hidden[0].Seq != outcome.Seq {
		t.Errorf("announcements hidden: %+v, total %d; want the outcome alone", hidden, total)
	}
	if reads, _ := read("tool=states_get"); len(reads) != 1 || reads[0].Pair != nil {
		t.Errorf("the read: %+v; want one record without another half", reads)
	}
}

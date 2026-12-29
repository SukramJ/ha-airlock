// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package audit_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
)

// forge writes a log whose chain holds over the entries exactly as given,
// whatever their pairing: Append refuses a line that breaks the pairing,
// so a log that holds one is written past it.
func forge(t *testing.T, entries ...audit.Entry) string {
	t.Helper()
	type stored struct {
		Seq  uint64    `json:"seq"`
		Prev string    `json:"prev"`
		Time time.Time `json:"time"`
		audit.Entry
	}
	prev := "0000000000000000000000000000000000000000000000000000000000000000"
	lines := make([]string, 0, len(entries))
	for i := range entries {
		body, err := json.Marshal(stored{Seq: uint64(i) + 1, Prev: prev, Time: time.Unix(0, 0).UTC(), Entry: entries[i]}) //nolint:gosec // i is a small index
		if err != nil {
			t.Fatalf("encode: %v", err)
		}
		sum := sha256.Sum256(body)
		prev = hex.EncodeToString(sum[:])
		lines = append(lines, `{"hash":"`+prev+`","entry":`+string(body)+`}`)
	}
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	writeLines(t, path, lines)
	return path
}

func intent(tool string) audit.Entry {
	return audit.Entry{
		Event: "tool_call", Phase: audit.PhaseIntent, Client: "client-a", Tool: tool,
		Arguments: json.RawMessage(`{"entity_id":"input_boolean.ha_airlock_test"}`),
		Decision:  "allow", Rules: []string{"r1"}, RulesHash: "h1", Session: "s1", Approver: "owner",
	}
}

func outcome(seq uint64) audit.Entry {
	return audit.Entry{Event: "tool_call", Intent: seq, Client: "client-a", Tool: "switch_on", Result: "done"}
}

// An intent no later record closes is a finding of the log, not a break:
// the log verifies, names it, and still opens. Closing it removes the
// finding, which is what shows the report comes from the pairing.
func TestAnIntentWithoutAnOutcomeIsReportedAndTheLogStillOpens(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		entries  []audit.Entry
		wantOpen []uint64
	}{
		{"left open", []audit.Entry{intent("switch_on"), {Event: "tool_call", Tool: "states_get"}}, []uint64{1}},
		{"closed", []audit.Entry{intent("switch_on"), {Event: "tool_call", Tool: "states_get"}, outcome(1)}, []uint64{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			path := forge(t, tc.entries...)

			summary, err := audit.VerifyFile(path)
			if err != nil {
				t.Fatalf("verify: %v", err)
			}
			if got := seqs(summary.Open); !slices.Equal(got, tc.wantOpen) {
				t.Fatalf("open intents = %v, want %v", got, tc.wantOpen)
			}
			for _, r := range summary.Open {
				if r.Arguments != nil || r.Tool != "switch_on" {
					t.Fatalf("open intent = %+v, want its tool and no arguments", r)
				}
			}
			log, err := audit.Open(path)
			if err != nil {
				t.Fatalf("open a log with an open intent: %v", err)
			}
			_ = log.Close()
		})
	}
}

// An outcome names an intent that is open before it. Every other outcome,
// and a phase the log does not know, breaks the chain at its line. A
// correctly paired log forged the same way verifies, so the breaks are the
// pairing's and not the forger's.
func TestAnOutcomeNamingARecordThatIsNotAnOpenIntentBreaksTheChain(t *testing.T) {
	t.Parallel()
	plain := audit.Entry{Event: "tool_call", Tool: "states_get"}
	for _, tc := range []struct {
		name    string
		entries []audit.Entry
		want    string // empty: the log verifies
	}{
		{"paired", []audit.Entry{plain, intent("switch_on"), outcome(2)}, ""},
		{"a record that is not an intent", []audit.Entry{plain, outcome(1)}, "line 2: outcome names record 1, which is not an open intent"},
		{"a later record", []audit.Entry{plain, outcome(3), intent("switch_on")}, "line 2: outcome names record 3, a later record"},
		{"its own line", []audit.Entry{plain, outcome(2)}, "line 2: outcome names record 2, a later record"},
		{"an intent already closed", []audit.Entry{intent("switch_on"), outcome(1), outcome(1)}, "line 3: outcome names record 1, which is not an open intent"},
		{"an unknown phase", []audit.Entry{{Event: "tool_call", Phase: "maybe"}}, `line 1: phase "maybe" is not known`},
		{"an intent that names one", []audit.Entry{intent("switch_on"), {Event: "tool_call", Phase: audit.PhaseIntent, Intent: 1}}, "line 2: an intent names record 1"},
		{"an unknown outcome naming nothing", []audit.Entry{{Event: audit.EventOutcomeUnknown}}, "line 1: an outcome_unknown names no intent"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			path := forge(t, tc.entries...)
			if tc.want == "" {
				if _, err := audit.VerifyFile(path); err != nil {
					t.Fatalf("verify a paired log: %v", err)
				}
				return
			}
			wantBroken(t, path, tc.want)
			if _, err := audit.Open(path); !errors.Is(err, audit.ErrBroken) {
				t.Fatalf("open error = %v, want ErrBroken", err)
			}
		})
	}
}

// Append writes only lines Open accepts again: an outcome that names no
// open intent is refused and leaves the file as it was, while the same
// outcome after its intent is written.
func TestAppendRefusesAnEntryThatWouldBreakThePairing(t *testing.T) {
	t.Parallel()
	log, path := openLog(t, 1)
	ctx := context.Background()

	if _, err := log.Append(ctx, outcome(1)); !errors.Is(err, audit.ErrNotOpen) {
		t.Fatalf("append an outcome naming a plain record: error = %v, want ErrNotOpen", err)
	}
	if got := len(readLines(t, path)); got != 1 {
		t.Fatalf("lines after the refusal = %d, want 1", got)
	}
	receipt, err := log.Append(ctx, intent("switch_on"))
	if err != nil {
		t.Fatalf("append an intent: %v", err)
	}
	if _, err := log.Append(ctx, outcome(receipt.Seq)); err != nil {
		t.Fatalf("append its outcome: %v", err)
	}
	if _, err := log.Append(ctx, outcome(receipt.Seq)); !errors.Is(err, audit.ErrNotOpen) {
		t.Fatalf("append a second outcome: error = %v, want ErrNotOpen", err)
	}
	if _, err := audit.VerifyFile(path); err != nil {
		t.Fatalf("verify: %v", err)
	}
}

// A start closes every intent the process before it left open, once, with
// an outcome_unknown readable on its own; an intent this process announces
// itself is never closed that way.
func TestClosingWhatWasLeftOpenNamesEachIntentOnce(t *testing.T) {
	t.Parallel()
	path := forge(t, intent("switch_on"), audit.Entry{Event: "tool_call", Tool: "states_get"})
	log, err := audit.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = log.Close() })
	ctx := context.Background()
	own, err := log.Append(ctx, intent("switch_off"))
	if err != nil {
		t.Fatalf("append an intent of this process: %v", err)
	}

	closed, err := log.CloseLeftOpen(ctx)
	if err != nil {
		t.Fatalf("close: %v", err)
	}
	if !slices.Equal(closed, []uint64{1}) {
		t.Fatalf("closed = %v, want [1]", closed)
	}
	again, err := log.CloseLeftOpen(ctx)
	if err != nil || len(again) != 0 {
		t.Fatalf("second close = %v, %v; want nothing", again, err)
	}

	page, err := log.Read(ctx, 0, 10, audit.Filter{})
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(page.Records) != 4 {
		t.Fatalf("records = %d, want 4 (two forged, the own intent, one closing)", len(page.Records))
	}
	last := page.Records[0]
	if last.Event != audit.EventOutcomeUnknown || last.Intent != 1 || last.Client != "client-a" || last.Tool != "switch_on" ||
		last.Decision != "allow" || !slices.Equal(last.Rules, []string{"r1"}) ||
		last.Approver != "owner" || last.RulesHash != "h1" || last.Session != "s1" || last.Arguments != nil {
		t.Fatalf("closing record = %+v", last)
	}
	if !slices.Equal(page.Unknown, []uint64{1}) {
		t.Fatalf("unknown = %v, want [1]", page.Unknown)
	}
	if got := seqs(page.Open); !slices.Equal(got, []uint64{own.Seq}) {
		t.Fatalf("open = %v, want only this process's intent %d", got, own.Seq)
	}
}

// The open and the unknown intents speak of the whole log, whatever the
// filter selects.
func TestReadReturnsTheOpenIntentsWhateverTheFilter(t *testing.T) {
	t.Parallel()
	path := forge(t, intent("switch_on"), intent("switch_off"), audit.Entry{Event: audit.EventOutcomeUnknown, Intent: 2})
	log, err := audit.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = log.Close() })

	page, err := log.Read(context.Background(), 0, 10, audit.Filter{Client: []string{"nobody"}})
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(page.Records) != 0 {
		t.Fatalf("records = %d, want none under the filter", len(page.Records))
	}
	if got := seqs(page.Open); !slices.Equal(got, []uint64{1}) {
		t.Fatalf("open = %v, want [1]", got)
	}
	if !slices.Equal(page.Unknown, []uint64{2}) {
		t.Fatalf("unknown = %v, want [2]", page.Unknown)
	}
}

// An intent is closed by records that repeat it without its arguments: its
// outcome, or the record a start closes it with. Append refuses an intent
// whose fields beside the arguments are too large for that to stay
// possible, and only such an intent: large arguments are stated once, in
// the intent, and do not stand in the way.
func TestAnIntentTheLogCouldNotCloseIsRefused(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		entry audit.Entry
		ok    bool
	}{
		{"large identity", audit.Entry{Event: "tool_call", Phase: audit.PhaseIntent, Client: strings.Repeat("c", 2<<20)}, false},
		{"large arguments", audit.Entry{
			Event: "tool_call", Phase: audit.PhaseIntent, Client: "client-a",
			Arguments: json.RawMessage(`"` + strings.Repeat("a", 3<<20) + `"`),
		}, true},
		{"large record that is no intent", audit.Entry{Event: "tool_call", Client: strings.Repeat("c", 2<<20)}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			log, err := audit.Open(filepath.Join(t.TempDir(), "audit.jsonl"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = log.Close() })

			_, err = log.Append(context.Background(), tc.entry)

			if (err == nil) != tc.ok || (err != nil && !errors.Is(err, audit.ErrTooLarge)) {
				t.Fatalf("append: %v, want accepted %t", err, tc.ok)
			}
		})
	}
}

// Each half of a write names the other, whatever the page or the filter cuts
// between them; the outcome carries the arguments only the intent holds.
func TestReadNamesARecordsCounterpartAcrossThePageAndTheFilter(t *testing.T) {
	t.Parallel()
	plain := audit.Entry{Event: "tool_call", Client: "client-a", Tool: "states_get"}
	path := forge(t, intent("switch_on"), plain, outcome(1), intent("switch_off"))
	log, err := audit.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = log.Close() })
	ctx := context.Background()
	read := func(before uint64, filter audit.Filter) audit.Page {
		t.Helper()
		page, err := log.Read(ctx, before, 1, filter)
		if err != nil {
			t.Fatalf("read before %d: %v", before, err)
		}
		if len(page.Records) != 1 {
			t.Fatalf("read before %d: %d records, want 1", before, len(page.Records))
		}
		return page
	}

	if page := read(0, audit.Filter{}); page.Records[0].Seq != 4 || len(page.Pairs) != 0 {
		t.Fatalf("newest = %d, pairs %v; want the open intent 4 with no counterpart", page.Records[0].Seq, page.Pairs)
	}
	page := read(4, audit.Filter{})
	got, ok := page.Pairs[3]
	if page.Records[0].Seq != 3 || !ok || got.Seq != 1 || got.Event != "tool_call" ||
		string(got.Arguments) != `{"entity_id":"input_boolean.ha_airlock_test"}` {
		t.Fatalf("outcome 3: pairs %+v; want intent 1 with its arguments", page.Pairs)
	}
	if page := read(3, audit.Filter{}); page.Records[0].Seq != 2 || len(page.Pairs) != 0 {
		t.Fatalf("plain record 2: pairs %v; want none", page.Pairs)
	}
	page = read(2, audit.Filter{})
	got, ok = page.Pairs[1]
	if page.Records[0].Seq != 1 || !ok || got.Seq != 3 || got.Event != "tool_call" || got.Arguments != nil {
		t.Fatalf("intent 1 on the oldest page: pairs %+v; want outcome 3 without arguments", page.Pairs)
	}
	page = read(0, audit.Filter{Query: "ha_airlock_test", Tool: []string{"switch_on"}})
	got, ok = page.Pairs[1]
	if page.Records[0].Seq != 1 || !ok || got.Seq != 3 {
		t.Fatalf("intent 1 found by its arguments: pairs %+v; want outcome 3 named although the filter leaves it out", page.Pairs)
	}
}

// Hiding announcements selects each write once, by its outcome, and counts
// it once in the total and the facets.
func TestReadHidesAnnouncementsWhenAsked(t *testing.T) {
	t.Parallel()
	plain := audit.Entry{Event: "tool_call", Client: "client-a", Tool: "states_get"}
	path := forge(t, intent("switch_on"), plain, outcome(1), intent("switch_off"))
	log, err := audit.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = log.Close() })

	all, err := log.Read(context.Background(), 0, 10, audit.Filter{})
	if err != nil || all.Total != 4 {
		t.Fatalf("every record: total %d, %v; want 4", all.Total, err)
	}
	page, err := log.Read(context.Background(), 0, 10, audit.Filter{HideAnnouncements: true})
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if got := seqs(page.Records); page.Total != 2 || !slices.Equal(got, []uint64{3, 2}) {
		t.Fatalf("records = %v, total %d; want [3 2], 2", got, page.Total)
	}
	if n := page.Facets[audit.FacetTool]["switch_on"]; n != 1 {
		t.Fatalf("switch_on counted %d times, want once", n)
	}
	if _, ok := page.Pairs[3]; !ok {
		t.Fatalf("outcome 3 lost its intent under the filter: %v", page.Pairs)
	}
	if (audit.Filter{HideAnnouncements: true}).Matches(&audit.Entry{Phase: audit.PhaseIntent}) {
		t.Fatal("Matches selects an announcement the filter hides")
	}
}

// With announcements hidden, an outcome stands for its whole write: a
// search finds it by the arguments only its intent holds, and a write whose
// outcome is not known is selected under the event it was announced under.
// The control: the same reads with announcements shown select the intents.
func TestReadSelectsAnOutcomeAsItsWholeWriteWhenAnnouncementsAreHidden(t *testing.T) {
	t.Parallel()
	path := forge(t, intent("switch_on"), outcome(1), intent("switch_off"),
		audit.Entry{Event: audit.EventOutcomeUnknown, Intent: 3, Client: "client-a", Tool: "switch_off"})
	log, err := audit.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = log.Close() })
	read := func(filter audit.Filter) audit.Page {
		t.Helper()
		page, err := log.Read(context.Background(), 0, 10, filter)
		if err != nil {
			t.Fatalf("read %+v: %v", filter, err)
		}
		return page
	}

	if got := seqs(read(audit.Filter{Query: "ha_airlock_test"}).Records); !slices.Equal(got, []uint64{3, 1}) {
		t.Fatalf("search, announcements shown: %v; want the intents [3 1]", got)
	}
	hidden := read(audit.Filter{Query: "ha_airlock_test", HideAnnouncements: true})
	if got := seqs(hidden.Records); hidden.Total != 2 || !slices.Equal(got, []uint64{4, 2}) {
		t.Fatalf("search, announcements hidden: %v, total %d; want the outcomes [4 2]", got, hidden.Total)
	}
	if hidden.Records[1].Arguments != nil {
		t.Fatalf("the outcome's record was changed: %+v", hidden.Records[1])
	}

	if got := seqs(read(audit.Filter{Event: []string{"tool_call"}}).Records); !slices.Equal(got, []uint64{3, 2, 1}) {
		t.Fatalf("tool calls, announcements shown: %v; want [3 2 1]", got)
	}
	calls := read(audit.Filter{Event: []string{"tool_call"}, HideAnnouncements: true})
	if got := seqs(calls.Records); calls.Total != 2 || !slices.Equal(got, []uint64{4, 2}) {
		t.Fatalf("tool calls, announcements hidden: %v, total %d; want each write once [4 2]", got, calls.Total)
	}
	if calls.Records[0].Event != audit.EventOutcomeUnknown {
		t.Fatalf("the unknown outcome's record was changed: %+v", calls.Records[0])
	}
}

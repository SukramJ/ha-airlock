// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package audit_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/audit"
)

// writeLog appends n entries of client-a to a new log and returns its path.
func writeLog(t *testing.T, n int) string {
	t.Helper()
	return writeLogFor(t, n, "client-a")
}

func writeLogFor(t *testing.T, n int, client string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	log, err := audit.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	for i := range n {
		entry := audit.Entry{
			Event:     "tool_call",
			Client:    client,
			Tool:      fmt.Sprintf("tool_%d", i),
			Arguments: json.RawMessage(`{"entity":"light.<kitchen> &   ü"}`),
			Decision:  "allow",
		}
		if _, err := log.Append(context.Background(), entry); err != nil {
			t.Fatalf("append %d: %v", i, err)
		}
	}
	if err := log.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	return path
}

func readLines(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path) //nolint:gosec // test file below t.TempDir
	if err != nil {
		t.Fatalf("read log: %v", err)
	}
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
}

func writeLines(t *testing.T, path string, lines []string) {
	t.Helper()
	data := strings.Join(lines, "\n") + "\n"
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("write log: %v", err)
	}
}

func wantBroken(t *testing.T, path, wantInMessage string) {
	t.Helper()
	_, err := audit.VerifyFile(path)
	if !errors.Is(err, audit.ErrBroken) {
		t.Fatalf("verify error = %v, want ErrBroken", err)
	}
	if !strings.Contains(err.Error(), wantInMessage) {
		t.Fatalf("verify error = %q, want it to contain %q", err, wantInMessage)
	}
}

func TestVerifyAcceptsAnUntouchedLog(t *testing.T) {
	t.Parallel()
	path := writeLog(t, 3)

	summary, err := audit.VerifyFile(path)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if summary.Records != 3 {
		t.Fatalf("records = %d, want 3", summary.Records)
	}
	if len(summary.Head) != 64 {
		t.Fatalf("head = %q, want a SHA-256 in hex", summary.Head)
	}
}

func TestVerifyDetectsAChangedEntry(t *testing.T) {
	t.Parallel()
	path := writeLog(t, 3)
	lines := readLines(t, path)
	lines[1] = strings.Replace(lines[1], `"decision":"allow"`, `"decision":"deny"`, 1)
	writeLines(t, path, lines)

	wantBroken(t, path, "line 2: hash does not match the entry")
}

func TestVerifyDetectsARemovedLine(t *testing.T) {
	t.Parallel()
	path := writeLog(t, 3)
	lines := readLines(t, path)
	writeLines(t, path, []string{lines[0], lines[2]})

	wantBroken(t, path, "line 2: sequence number is 3")
}

func TestVerifyDetectsSwappedLines(t *testing.T) {
	t.Parallel()
	path := writeLog(t, 3)
	lines := readLines(t, path)
	writeLines(t, path, []string{lines[1], lines[0], lines[2]})

	wantBroken(t, path, "line 1: sequence number is 2")
}

// A line taken from another log has a fitting sequence number and a valid
// hash of its own; only the link to the line before gives it away.
func TestVerifyDetectsALineFromAnotherLog(t *testing.T) {
	t.Parallel()
	path := writeLog(t, 3)
	other := writeLogFor(t, 2, "client-b")
	lines, otherLines := readLines(t, path), readLines(t, other)
	writeLines(t, path, []string{lines[0], otherLines[1], lines[2]})

	wantBroken(t, path, "line 2: previous hash does not match the line before")
}

func TestVerifyDetectsAnIncompleteLastLine(t *testing.T) {
	t.Parallel()
	path := writeLog(t, 2)
	data, err := os.ReadFile(path) //nolint:gosec // test file below t.TempDir
	if err != nil {
		t.Fatalf("read log: %v", err)
	}
	if err := os.WriteFile(path, data[:len(data)-10], 0o600); err != nil {
		t.Fatalf("write log: %v", err)
	}

	wantBroken(t, path, "line 2: last line is incomplete")
}

// The limit of a hash chain, stated as a test so that nobody assumes more:
// whole lines cut off the end leave a shorter log whose chain still holds.
func TestVerifyDoesNotDetectLinesCutOffTheEnd(t *testing.T) {
	t.Parallel()
	path := writeLog(t, 3)
	lines := readLines(t, path)
	writeLines(t, path, lines[:2])

	summary, err := audit.VerifyFile(path)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if summary.Records != 2 {
		t.Fatalf("records = %d, want 2", summary.Records)
	}
}

func TestOpenContinuesTheChainOfAnExistingLog(t *testing.T) {
	t.Parallel()
	path := writeLog(t, 2)
	before, err := audit.VerifyFile(path)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}

	log, err := audit.Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	receipt, err := log.Append(context.Background(), audit.Entry{Event: "tool_call"})
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	if err := log.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	if receipt.Seq != 3 {
		t.Fatalf("sequence = %d, want 3", receipt.Seq)
	}
	after, err := audit.VerifyFile(path)
	if err != nil {
		t.Fatalf("verify after reopen: %v", err)
	}
	if after.Records != 3 || after.Head != receipt.Hash || after.Head == before.Head {
		t.Fatalf("summary after reopen = %+v, receipt = %+v", after, receipt)
	}
}

func TestOpenRefusesABrokenLog(t *testing.T) {
	t.Parallel()
	path := writeLog(t, 3)
	lines := readLines(t, path)
	lines[1] = strings.Replace(lines[1], `"client":"client-a"`, `"client":"client-b"`, 1)
	writeLines(t, path, lines)

	if _, err := audit.Open(path); !errors.Is(err, audit.ErrBroken) {
		t.Fatalf("open error = %v, want ErrBroken", err)
	}
}

func TestOpenCreatesTheLogReadableByItsOwnerOnly(t *testing.T) {
	t.Parallel()
	path := writeLog(t, 1)

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("mode = %o, want 600", perm)
	}
}

func TestAppendRejectsArgumentsThatAreNotJSON(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	log, err := audit.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = log.Close() })

	_, err = log.Append(context.Background(), audit.Entry{Event: "tool_call", Arguments: json.RawMessage(`{broken`)})
	if err == nil {
		t.Fatal("append accepted arguments that are not JSON")
	}
	if summary, verr := audit.VerifyFile(path); verr != nil || summary.Records != 0 {
		t.Fatalf("log after rejected append: %+v, %v", summary, verr)
	}
}

func TestAppendHonoursACancelledContext(t *testing.T) {
	t.Parallel()
	log, err := audit.Open(filepath.Join(t.TempDir(), "audit.jsonl"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = log.Close() })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := log.Append(ctx, audit.Entry{Event: "tool_call"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("append error = %v, want context.Canceled", err)
	}
}

func TestConcurrentAppendsFormOneChain(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	log, err := audit.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	const writers, each = 8, 25
	var wg sync.WaitGroup
	for range writers {
		wg.Go(func() {
			for range each {
				if _, err := log.Append(context.Background(), audit.Entry{Event: "tool_call"}); err != nil {
					t.Errorf("append: %v", err)
				}
			}
		})
	}
	wg.Wait()
	if err := log.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	summary, err := audit.VerifyFile(path)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if summary.Records != writers*each {
		t.Fatalf("records = %d, want %d", summary.Records, writers*each)
	}
}

func TestVerifyOfAnEmptyLogReportsNoRecords(t *testing.T) {
	t.Parallel()
	summary, err := audit.Verify(bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if summary.Records != 0 {
		t.Fatalf("records = %d, want 0", summary.Records)
	}
}

// An entry the log could not read back must not be written: one oversized
// line would make the whole log fail its own check.
func TestAppendRejectsAnEntryTooLargeToReadBack(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	log, err := audit.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = log.Close() })

	_, err = log.Append(context.Background(), audit.Entry{Event: "tool_call", Result: strings.Repeat("x", 5<<20)})
	if !errors.Is(err, audit.ErrTooLarge) {
		t.Fatalf("append error = %v, want ErrTooLarge", err)
	}
	if _, err := log.Append(context.Background(), audit.Entry{Event: "tool_call", Result: strings.Repeat("x", 3<<20)}); err != nil {
		t.Fatalf("append of a large entry within the limit: %v", err)
	}
	summary, err := audit.VerifyFile(path)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if summary.Records != 1 {
		t.Fatalf("records = %d, want 1", summary.Records)
	}
}

// openLog opens a log with n entries and keeps it open, as the server does.
func openLog(t *testing.T, n int) (log *audit.Log, path string) {
	t.Helper()
	path = writeLog(t, n)
	log, err := audit.Open(path, standing("rules"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = log.Close() })
	return log, path
}

// standing declares the events a test reads back by name.
func standing(events ...string) audit.Option {
	kinds := map[string]audit.Kind{}
	for _, event := range events {
		kinds[event] = audit.KeepAll
	}
	return audit.WithStanding(kinds)
}

func seqs(records []audit.Record) []uint64 {
	out := make([]uint64, 0, len(records))
	for i := range records {
		out = append(out, records[i].Seq)
	}
	return out
}

func TestReadReturnsTheNewestRecordsFirstAndPagesBackwards(t *testing.T) {
	t.Parallel()
	log, _ := openLog(t, 7)

	page, err := log.Read(context.Background(), 0, 3, audit.Filter{})
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if got := fmt.Sprint(seqs(page.Records)); got != "[7 6 5]" || page.Verified != 7 {
		t.Fatalf("newest page = %s, verified %d; want [7 6 5], 7", got, page.Verified)
	}
	if r := page.Records[0]; r.Tool != "tool_6" || r.Client != "client-a" || r.Time.IsZero() || len(r.Hash) != 64 {
		t.Fatalf("record = %+v, want the entry as it was appended", r)
	}

	older, err := log.Read(context.Background(), 5, 3, audit.Filter{})
	if err != nil {
		t.Fatalf("read older: %v", err)
	}
	if got := fmt.Sprint(seqs(older.Records)); got != "[4 3 2]" {
		t.Fatalf("older page = %s, want [4 3 2]", got)
	}
	last, err := log.Read(context.Background(), 2, 3, audit.Filter{})
	if err != nil {
		t.Fatalf("read last: %v", err)
	}
	if got := fmt.Sprint(seqs(last.Records)); got != "[1]" {
		t.Fatalf("last page = %s, want [1]", got)
	}
}

func TestReadSeesWhatWasAppendedSinceTheLogWasOpened(t *testing.T) {
	t.Parallel()
	log, _ := openLog(t, 1)
	if _, err := log.Append(context.Background(), audit.Entry{Event: "kill_switch"}); err != nil {
		t.Fatalf("append: %v", err)
	}
	page, err := log.Read(context.Background(), 0, 10, audit.Filter{})
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if got := fmt.Sprint(seqs(page.Records)); got != "[2 1]" || page.Records[0].Event != "kill_switch" {
		t.Fatalf("page = %s %q, want [2 1] with the new entry first", got, page.Records[0].Event)
	}
}

// What Verify cannot see in a file alone, a running server can: it knows the
// last line it wrote.
func TestReadDetectsLinesCutOffTheEndWhileTheServerRuns(t *testing.T) {
	t.Parallel()
	log, path := openLog(t, 3)
	writeLines(t, path, readLines(t, path)[:2])

	page, err := log.Read(context.Background(), 0, 10, audit.Filter{})
	if !errors.Is(err, audit.ErrBroken) {
		t.Fatalf("read error = %v, want ErrBroken", err)
	}
	if got := fmt.Sprint(seqs(page.Records)); got != "[2 1]" || page.Verified != 2 {
		t.Fatalf("page = %s, verified %d; want the two lines that are left", got, page.Verified)
	}
}

func TestReadDetectsAChangedEntryAndReturnsTheRecordsBeforeIt(t *testing.T) {
	t.Parallel()
	log, path := openLog(t, 3)
	lines := readLines(t, path)
	lines[1] = strings.Replace(lines[1], "client-a", "client-b", 1)
	writeLines(t, path, lines)

	page, err := log.Read(context.Background(), 0, 10, audit.Filter{})
	if !errors.Is(err, audit.ErrBroken) || !strings.Contains(err.Error(), "line 2") {
		t.Fatalf("read error = %v, want ErrBroken at line 2", err)
	}
	if got := fmt.Sprint(seqs(page.Records)); got != "[1]" || page.Verified != 1 {
		t.Fatalf("page = %s, verified %d; want only the line before the break", got, page.Verified)
	}
}

func TestReadHonoursACancelledContext(t *testing.T) {
	t.Parallel()
	log, _ := openLog(t, 2)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := log.Read(ctx, 0, 10, audit.Filter{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("read error = %v, want context.Canceled", err)
	}
}

func TestReadBoundsThePageSize(t *testing.T) {
	t.Parallel()
	log, _ := openLog(t, 3)
	page, err := log.Read(context.Background(), 0, 0, audit.Filter{})
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(page.Records) != 1 {
		t.Fatalf("records = %d, want 1 for a limit below one", len(page.Records))
	}
}

func TestLastFindsTheNewestRecordOfAnEvent(t *testing.T) {
	t.Parallel()
	log, _ := openLog(t, 2)
	ctx := context.Background()
	if _, found, err := log.Last(ctx, "rules"); err != nil || found {
		t.Fatalf("before any rules record: found %t, err %v", found, err)
	}
	for _, hash := range []string{"first", "second"} {
		if _, err := log.Append(ctx, audit.Entry{Event: "rules", RulesHash: hash}); err != nil {
			t.Fatalf("append: %v", err)
		}
		if _, err := log.Append(ctx, audit.Entry{Event: "tool_call"}); err != nil {
			t.Fatalf("append: %v", err)
		}
	}

	last, found, err := log.Last(ctx, "rules")
	if err != nil || !found || last.RulesHash != "second" || last.Seq != 5 {
		t.Fatalf("last = %+v, found %t, err %v; want the second rules record, line 5", last, found, err)
	}
}

func TestLastDetectsAChangedLog(t *testing.T) {
	t.Parallel()
	log, path := openLog(t, 3)
	writeLines(t, path, readLines(t, path)[:2])

	if _, _, err := log.Last(context.Background(), "rules"); !errors.Is(err, audit.ErrBroken) {
		t.Fatalf("last error = %v, want ErrBroken", err)
	}
}

// A filter is applied to the whole log: a match far older than one page
// of records is found, and a page with fewer records than asked for holds
// every older match.
func TestReadFiltersTheWholeLog(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	log, err := audit.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = log.Close() })
	for i := range 300 {
		entry := audit.Entry{Event: "tool_call", Client: "client-a", Tool: "states_get", Decision: "allow"}
		switch i {
		case 2:
			entry.Decision, entry.Tool = "deny", "light_turn_on"
		case 150:
			entry.Decision, entry.Client = "deny", "client-b"
		}
		if _, err := log.Append(context.Background(), entry); err != nil {
			t.Fatalf("append %d: %v", i, err)
		}
	}

	for name, tc := range map[string]struct {
		filter audit.Filter
		before uint64
		want   string
	}{
		"decision":               {audit.Filter{Decision: []string{"deny"}}, 0, "[151 3]"},
		"decision and client":    {audit.Filter{Decision: []string{"deny"}, Client: []string{"client-a"}}, 0, "[3]"},
		"tool":                   {audit.Filter{Tool: []string{"light_turn_on"}}, 0, "[3]"},
		"older than a match":     {audit.Filter{Decision: []string{"deny"}}, 151, "[3]"},
		"a value never recorded": {audit.Filter{Decision: []string{"ask"}}, 0, "[]"},
	} {
		page, err := log.Read(context.Background(), tc.before, 25, tc.filter)
		if err != nil {
			t.Fatalf("%s: read: %v", name, err)
		}
		if got := fmt.Sprint(seqs(page.Records)); got != tc.want || page.Verified != 300 {
			t.Errorf("%s: page = %s, verified %d; want %s, 300", name, got, page.Verified, tc.want)
		}
	}
}

// A filter narrows what is returned, never what is checked: a changed line
// the filter does not select still breaks the chain.
func TestReadCountsTheWholeLogByFacetAndQuery(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	log, err := audit.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = log.Close() })
	for i := range 300 {
		entry := audit.Entry{Event: "tool_call", Client: "client-a", Tool: "states_get", Decision: "allow", Rules: []string{"read-all"}}
		switch i {
		case 2:
			entry.Decision, entry.Tool, entry.Rules = "deny", "light_turn_on", nil
			entry.Arguments = json.RawMessage(`{"entity_id":"light.Kitchen"}`)
		case 150:
			entry.Decision, entry.Client = "deny", "client-b"
		case 200:
			entry.Decision = "ask"
		}
		if _, err := log.Append(context.Background(), entry); err != nil {
			t.Fatalf("append %d: %v", i, err)
		}
	}

	for name, tc := range map[string]struct {
		filter audit.Filter
		before uint64
		want   string
		total  int
		facets string
	}{
		// A page of one: the total and the counts still speak of every record.
		"no filter": {audit.Filter{}, 0, "[300]", 300, "decision map[allow:297 ask:1 deny:2] client map[client-a:299 client-b:1]"},
		// Several values of one facet: either is selected. The decision
		// facet ignores its own selection, the client facet does not.
		"two decisions":       {audit.Filter{Decision: []string{"deny", "ask"}}, 0, "[201]", 3, "decision map[allow:297 ask:1 deny:2] client map[client-a:2 client-b:1]"},
		"decision and client": {audit.Filter{Decision: []string{"deny"}, Client: []string{"client-a"}}, 0, "[3]", 1, "decision map[allow:297 ask:1 deny:1] client map[client-a:1 client-b:1]"},
		// The query reads the arguments, letter case aside.
		"query in the arguments": {audit.Filter{Query: "LIGHT.kitchen"}, 0, "[3]", 1, "decision map[deny:1] client map[client-a:1]"},
		"a page further back":    {audit.Filter{Decision: []string{"deny"}}, 151, "[3]", 2, "decision map[allow:297 ask:1 deny:2] client map[client-a:1 client-b:1]"},
		"a value never recorded": {audit.Filter{Decision: []string{"never"}}, 0, "[]", 0, "decision map[allow:297 ask:1 deny:2] client map[]"},
	} {
		page, err := log.Read(context.Background(), tc.before, 1, tc.filter)
		if err != nil {
			t.Fatalf("%s: read: %v", name, err)
		}
		facets := fmt.Sprintf("decision %v client %v", page.Facets[audit.FacetDecision], page.Facets[audit.FacetClient])
		if more := page.Total > len(page.Records) && tc.before == 0; page.More != more {
			t.Errorf("%s: more %t, want %t", name, page.More, more)
		}
		if got := fmt.Sprint(seqs(page.Records)); got != tc.want || page.Total != tc.total || facets != tc.facets || page.Verified != 300 {
			t.Errorf("%s: page %s, total %d, %s, verified %d;\nwant %s, %d, %s, 300", name, got, page.Total, facets, page.Verified, tc.want, tc.total, tc.facets)
		}
	}
}

func TestReadReportsABreakTheFilterDoesNotSelect(t *testing.T) {
	t.Parallel()
	log, path := openLog(t, 4)
	lines := readLines(t, path)
	lines[1] = strings.Replace(lines[1], "tool_1", "tool_x", 1)
	writeLines(t, path, lines)

	page, err := log.Read(context.Background(), 0, 10, audit.Filter{Tool: []string{"tool_0"}})
	if !errors.Is(err, audit.ErrBroken) || !strings.Contains(err.Error(), "line 2") {
		t.Fatalf("read error = %v, want ErrBroken at line 2", err)
	}
	if got := fmt.Sprint(seqs(page.Records)); got != "[1]" {
		t.Fatalf("page = %s, want the matching record before the break", got)
	}
}

// The page's search finds the calls of a work session by its id.
func TestTheQueryFindsACallByItsWorkSession(t *testing.T) {
	t.Parallel()
	entry := &audit.Entry{Event: "tool_call", Tool: "area_create", Result: "ok", Session: "0a1b2c3d"}
	if !(audit.Filter{Query: "0A1B2C3D"}).Matches(entry) || (audit.Filter{Query: "ffff"}).Matches(entry) {
		t.Error("the query does not go by the session")
	}
}

// The page's search finds a file read by the file's name and by its hash,
// though neither stands in the result.
func TestTheQueryFindsAFileReadByItsPathAndHash(t *testing.T) {
	t.Parallel()
	sum := strings.Repeat("ab", 32)
	entry := &audit.Entry{Event: "tool_call", Tool: "config_file_read", Result: "ok", Files: []audit.FileAccess{
		{Op: "read", Path: "packages/mqtt.yaml", Bytes: 120, SHA256: sum, Redactions: 1},
	}}
	for _, q := range []string{"Packages/MQTT", sum[:12]} {
		if !(audit.Filter{Query: q}).Matches(entry) {
			t.Errorf("query %q does not find the read", q)
		}
	}
	if (audit.Filter{Query: "automations.yaml"}).Matches(entry) {
		t.Error("a query for another file finds the read")
	}
}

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
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
)

// The two standing events of these tests.
const (
	eventState = "state"
	eventAct   = "act"
)

func standingBoth() audit.Option {
	return audit.WithStanding(map[string]audit.Kind{eventState: audit.KeepLast, eventAct: audit.KeepAll})
}

// tiny closes a segment after its first own line.
var tiny = audit.WithSegmentBytes(1)

// openTiny opens the log at path with the standing events of these tests
// and the smallest segments.
func openTiny(t *testing.T, path string, options ...audit.Option) *audit.Log {
	t.Helper()
	log, err := audit.Open(path, append([]audit.Option{standingBoth(), tiny}, options...)...)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = log.Close() })
	return log
}

func put(t *testing.T, log *audit.Log, e audit.Entry) audit.Receipt {
	t.Helper()
	r, err := log.Append(context.Background(), e)
	if err != nil {
		t.Fatalf("append %s: %v", e.Event, err)
	}
	return r
}

func act(n int) audit.Entry {
	return audit.Entry{Event: eventAct, Arguments: json.RawMessage(fmt.Sprintf(`{"n":%d,"text":"<ü> &"}`, n))}
}

// segmentFiles are the later segments of the log at path, in order.
func segmentFiles(t *testing.T, path string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(filepath.Dir(path), audit.SegmentsDir, "*.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(files)
	return files
}

func closeLog(t *testing.T, log *audit.Log) {
	t.Helper()
	if err := log.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
}

// rotated writes a log of three segments: state, act 1 | act 2 | a call.
func rotated(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	log, err := audit.Open(path, standingBoth())
	if err != nil {
		t.Fatal(err)
	}
	put(t, log, audit.Entry{Event: eventState, Decision: "on"})
	put(t, log, act(1))
	closeLog(t, log)
	log = openTiny(t, path)
	put(t, log, act(2))
	put(t, log, audit.Entry{Event: "tool_call"})
	closeLog(t, log)
	if n := len(segmentFiles(t, path)); n != 2 {
		t.Fatalf("%d later segments, want 2", n)
	}
	return path
}

func verifyLog(path string) (audit.Whole, error) {
	return audit.VerifyLog(context.Background(), path)
}

// Numbers and hashes run on over the boundary, the log verifies as a whole
// and each segment for itself, and a start goes on in the last one.
func TestTheChainRunsOnOverASegment(t *testing.T) {
	t.Parallel()
	path := rotated(t)

	whole, err := verifyLog(path)
	if err != nil || whole.Segments != 3 || whole.First != 1 || whole.Records != whole.Last || whole.Closed {
		t.Fatalf("whole = %+v, %v", whole, err)
	}
	next := uint64(1)
	for i, file := range append([]string{path}, segmentFiles(t, path)...) {
		summary, err := audit.VerifyFile(file)
		if err != nil || summary.First != next || summary.Closed != (i < 2) {
			t.Fatalf("%s: %+v, %v; want it to begin at %d", file, summary, err, next)
		}
		if i > 0 && filepath.Join(filepath.Dir(path), audit.SegmentFile(next)) != file {
			t.Errorf("%s is not named by its first record, %d", file, next)
		}
		next = summary.Last + 1
	}
	log, err := audit.Open(path, standingBoth())
	if err != nil {
		t.Fatal(err)
	}
	if r := put(t, log, audit.Entry{Event: "tool_call"}); r.Seq != whole.Last+1 || log.LastSeq() != r.Seq {
		t.Errorf("the next record is %d, want %d", r.Seq, whole.Last+1)
	}
	closeLog(t, log)
	if again, err := verifyLog(path); err != nil || again.Segments != 3 {
		t.Errorf("after a restart: %+v, %v", again, err)
	}
}

// Every record of an event kept whole and the newest of one kept by its
// last are answered for after the segments that held them are gone, as
// they were written; the unknown outcomes are, too.
func TestAStandingEventIsReadWithoutTheSegmentItWasWrittenIn(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	log := openTiny(t, path)
	ctx := context.Background()
	put(t, log, audit.Entry{Event: eventState, Decision: "on"})
	acts := make([]audit.Receipt, 0, 3)
	for n := range cap(acts) {
		acts = append(acts, put(t, log, act(n)))
	}
	state := put(t, log, audit.Entry{Event: eventState, Decision: "off"})
	intent := put(t, log, audit.Entry{Event: "tool_call", Phase: audit.PhaseIntent})
	put(t, log, audit.Entry{Event: audit.EventOutcomeUnknown, Intent: intent.Seq})
	put(t, log, audit.Entry{Event: "tool_call"})
	closeLog(t, log)
	files := segmentFiles(t, path)
	for _, file := range files[:len(files)-1] {
		if err := os.Remove(file); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Truncate(path, 0); err != nil {
		t.Fatal(err)
	}

	log = openTiny(t, path)
	last, found, err := log.Last(ctx, eventState)
	if err != nil || !found || last.Seq != state.Seq || last.Hash != state.Hash || last.Decision != "off" {
		t.Errorf("state = %+v, %t, %v; want record %d", last, found, err, state.Seq)
	}
	var got []audit.Receipt
	if err := log.Each(ctx, eventAct, func(r audit.Record) {
		got = append(got, audit.Receipt{Seq: r.Seq, Hash: r.Hash})
		if want := act(len(got) - 1).Arguments; string(r.Arguments) != string(jsonCompact(t, want)) {
			t.Errorf("act %d holds %s", r.Seq, r.Arguments)
		}
	}); err != nil || !slices.Equal(got, acts) {
		t.Errorf("acts = %v, %v; want %v", got, err, acts)
	}
	if got := log.ClosedUnknown(); !slices.Equal(got, []uint64{intent.Seq}) {
		t.Errorf("unknown = %v, want %d", got, intent.Seq)
	}
}

func jsonCompact(t *testing.T, raw json.RawMessage) []byte {
	t.Helper()
	b, err := json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// An announced write and its outcome stand in one segment: it is closed
// only once none is open, however far past its limit it is.
func TestASegmentIsNotClosedWhileAWriteIsOpen(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	log := openTiny(t, path)
	intent := put(t, log, audit.Entry{Event: "tool_call", Phase: audit.PhaseIntent})
	put(t, log, audit.Entry{Event: "tool_call"})
	put(t, log, audit.Entry{Event: "tool_call", Intent: intent.Seq})
	if files := segmentFiles(t, path); len(files) != 0 {
		t.Fatalf("closed with a write open: %v", files)
	}
	put(t, log, audit.Entry{Event: "tool_call"})
	if files := segmentFiles(t, path); len(files) != 1 {
		t.Fatalf("%d later segments once none is open, want 1", len(files))
	}
}

// What a segment carries over does not count towards its limit: a carried
// set above it would otherwise close every segment at once.
func TestWhatIsCarriedOverDoesNotCloseASegment(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	log, err := audit.Open(path, standingBoth(), audit.WithSegmentBytes(2000))
	if err != nil {
		t.Fatal(err)
	}
	for n := range 40 {
		put(t, log, act(n))
	}
	before := len(segmentFiles(t, path))
	put(t, log, audit.Entry{Event: "tool_call"})
	put(t, log, audit.Entry{Event: "tool_call"})
	closeLog(t, log)
	log, err = audit.Open(path, standingBoth(), audit.WithSegmentBytes(2000))
	if err != nil {
		t.Fatal(err)
	}
	put(t, log, audit.Entry{Event: "tool_call"})
	closeLog(t, log)
	if after := len(segmentFiles(t, path)); after > before+1 {
		t.Errorf("three short records closed %d segments", after-before)
	}
}

// A server killed after the closing line, or while the next segment was
// written, goes on in a new one, which says so.
func TestAStartAfterAKillAtEachStepOfARotationOpens(t *testing.T) {
	t.Parallel()
	for name, left := range map[string]string{"after the closing line": "", "while the next was written": ".segment-123"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			path := rotated(t)
			files := segmentFiles(t, path)
			if err := os.Remove(files[1]); err != nil {
				t.Fatal(err)
			}
			leftover := filepath.Join(filepath.Dir(files[1]), left)
			if left != "" {
				if err := os.WriteFile(leftover, []byte(`{"hash":`), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if whole, err := verifyLog(path); err != nil || !whole.Closed {
				t.Fatalf("before the start: %+v, %v", whole, err)
			}

			log := openTiny(t, path)
			put(t, log, audit.Entry{Event: "tool_call"})
			var acts int
			if err := log.Each(context.Background(), eventAct, func(audit.Record) { acts++ }); err != nil || acts != 2 {
				t.Errorf("%d acts, %v; want 2", acts, err)
			}
			closeLog(t, log)
			if whole, err := verifyLog(path); err != nil || whole.Closed {
				t.Errorf("after the start: %+v, %v", whole, err)
			}
			if first := readLines(t, files[1])[0]; !strings.Contains(first, `"after_stop":true`) {
				t.Errorf("the segment does not say that a start opened it: %s", first)
			}
			if left != "" {
				if _, err := os.Stat(leftover); !errors.Is(err, os.ErrNotExist) {
					t.Errorf("the temp file is still there: %v", err)
				}
			}
		})
	}
}

// Nothing is appended behind a closing line, and none but the Log writes
// one: every way to put a line there is a break or a refusal.
func TestALineAfterAClosingLineIsABreak(t *testing.T) {
	t.Parallel()
	path := rotated(t)
	appendLine(t, path, `{"seq":SEQ,"prev":"PREV","time":"2026-12-19T18:00:09Z","event":"tool_call"}`)
	wantBroken(t, path, "a line after the one that closes the segment")
	if _, err := verifyLog(path); !errors.Is(err, audit.ErrBroken) {
		t.Errorf("the log: %v, want broken", err)
	}
}

func TestAnAppendOfASegmentLineByACallerIsRefused(t *testing.T) {
	t.Parallel()
	log, path := openLog(t, 1)
	for _, event := range []string{audit.EventSegmentClosed, audit.EventSegmentOpened, audit.EventCarried, audit.EventSegmentsMissing} {
		if _, err := log.Append(context.Background(), audit.Entry{Event: event}); !errors.Is(err, audit.ErrReserved) {
			t.Errorf("%s: %v, want refused", event, err)
		}
	}
	appendLine(t, path, `{"seq":SEQ,"prev":"PREV","time":"2026-12-19T18:00:09Z","event":"segment_closed","arguments":{"next":3}}`)
	wantBroken(t, path, `event "segment_closed" is a line of format 2`)
}

// rewrite replaces the text old in the entry of line n of the file by new
// and gives this line, and every one after it, a hash and a previous hash
// that fit: the hash has no key, so whoever can write the file can.
func rewrite(t *testing.T, path string, n int, change func(entry string) string) {
	t.Helper()
	lines := readLines(t, path)
	type envelope struct {
		Hash  string          `json:"hash"`
		Entry json.RawMessage `json:"entry"`
	}
	prev := ""
	for i := n - 1; i < len(lines); i++ {
		var l envelope
		if err := json.Unmarshal([]byte(lines[i]), &l); err != nil {
			t.Fatal(err)
		}
		entry := string(l.Entry)
		if i == n-1 {
			if entry = change(entry); entry == string(l.Entry) {
				t.Fatalf("line %d holds nothing to change: %s", n, entry)
			}
		} else {
			entry = strings.Replace(entry, prev, hashOf(lines[i-1]), 1)
		}
		prev = l.Hash
		lines[i] = `{"hash":"` + sum(entry) + `","entry":` + entry + `}`
	}
	writeLines(t, path, lines)
}

// A carried record is the one the segment before holds: another content
// under a hash of its own, one left out and one too many are breaks of the
// whole log, though the segment alone verifies.
func TestACarriedLineThatIsNotItsOriginalIsABreak(t *testing.T) {
	t.Parallel()
	changeCarried := func(old, text string) func(string) string {
		return func(entry string) string {
			var s struct {
				Carried struct {
					Hash  string          `json:"hash"`
					Entry json.RawMessage `json:"entry"`
				} `json:"carried"`
			}
			if err := json.Unmarshal([]byte(entry), &s); err != nil {
				t.Fatal(err)
			}
			changed := strings.Replace(string(s.Carried.Entry), old, text, 1)
			return strings.Replace(strings.Replace(entry, string(s.Carried.Entry), changed, 1), s.Carried.Hash, sum(changed), 1)
		}
	}
	t.Run("another content", func(t *testing.T) {
		t.Parallel()
		path := rotated(t)
		file := segmentFiles(t, path)[1]
		rewrite(t, file, 3, changeCarried(`"n":1`, `"n":7`))
		if _, err := audit.VerifyFile(file); err != nil {
			t.Fatalf("the control: the segment alone verifies: %v", err)
		}
		if _, err := verifyLog(path); !errors.Is(err, audit.ErrBroken) || !strings.Contains(err.Error(), "is not the one the segment before holds") {
			t.Errorf("verify: %v", err)
		}
	})
	t.Run("another content under its old hash", func(t *testing.T) {
		t.Parallel()
		path := rotated(t)
		file := segmentFiles(t, path)[1]
		rewrite(t, file, 3, func(entry string) string { return strings.Replace(entry, `"n":1`, `"n":7`, 1) })
		wantBroken(t, file, "the carried record's hash does not match it")
	})
	t.Run("one left out", func(t *testing.T) {
		t.Parallel()
		path := rotated(t)
		file := segmentFiles(t, path)[1]
		lines := readLines(t, file)
		// The last carried line goes, with every line after it.
		writeLines(t, file, lines[:3])
		rewrite(t, file, 1, func(entry string) string { return strings.Replace(entry, `"carried":3`, `"carried":2`, 1) })
		if _, err := audit.VerifyFile(file); err != nil {
			t.Fatalf("the control: the segment alone verifies: %v", err)
		}
		if _, err := verifyLog(path); !errors.Is(err, audit.ErrBroken) || !strings.Contains(err.Error(), "is in force and not carried") {
			t.Errorf("verify: %v", err)
		}
	})
	t.Run("fewer than the first line says", func(t *testing.T) {
		t.Parallel()
		path := rotated(t)
		file := segmentFiles(t, path)[1]
		writeLines(t, file, readLines(t, file)[:3])
		wantBroken(t, file, "1 carried records are missing")
	})
}

// A start does not go on in a segment that does not follow the one before.
func TestASegmentThatDoesNotFollowTheOneBeforeIsNotOpened(t *testing.T) {
	t.Parallel()
	path := rotated(t)
	file := segmentFiles(t, path)[1]
	rewrite(t, file, 1, func(entry string) string {
		at := strings.Index(entry, `"prev":"`) + len(`"prev":"`)
		return entry[:at] + strings.Repeat("a", 64) + entry[at+64:]
	})
	if _, err := audit.VerifyFile(file); err != nil {
		t.Fatalf("the control: the segment alone verifies: %v", err)
	}
	if log, err := audit.Open(path, standingBoth()); !errors.Is(err, audit.ErrBroken) {
		_ = log.Close()
		t.Errorf("open: %v, want broken", err)
	}
	if _, err := verifyLog(path); !errors.Is(err, audit.ErrBroken) {
		t.Errorf("verify: %v, want broken", err)
	}
}

// An event that was not declared is refused, not answered from the active
// segment: its records may stand in another.
func TestAReadOfAnEventThatIsNotStandingIsRefused(t *testing.T) {
	t.Parallel()
	log := openTiny(t, filepath.Join(t.TempDir(), "audit.jsonl"))
	put(t, log, audit.Entry{Event: "tool_call"})
	if err := log.Each(context.Background(), "tool_call", func(audit.Record) { t.Error("visited") }); !errors.Is(err, audit.ErrNotStanding) {
		t.Errorf("each: %v, want refused", err)
	}
	if _, _, err := log.Last(context.Background(), "tool_call"); !errors.Is(err, audit.ErrNotStanding) {
		t.Errorf("last: %v, want refused", err)
	}
}

// An event a later version declares is read from the segments written
// before it was, is carried from the next one on, and stops the start
// where such a segment is gone.
func TestAnEventDeclaredLaterIsReadFromTheEarlierSegments(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	log, err := audit.Open(path, tiny, audit.WithStanding(map[string]audit.Kind{eventAct: audit.KeepLast}))
	if err != nil {
		t.Fatal(err)
	}
	put(t, log, audit.Entry{Event: eventState, Decision: "on"})
	for n := range 3 {
		put(t, log, act(n))
	}
	closeLog(t, log)
	copied := filepath.Join(t.TempDir(), "gone")
	if err := os.CopyFS(copied, os.DirFS(filepath.Dir(path))); err != nil {
		t.Fatal(err)
	}

	// The state was declared by none, the acts by their last only.
	log = openTiny(t, path)
	read := func(when string, want int) {
		t.Helper()
		if last, found, err := log.Last(context.Background(), eventState); err != nil || !found || last.Decision != "on" {
			t.Errorf("%s: state %+v, %t, %v", when, last, found, err)
		}
		var seqs []uint64
		if err := log.Each(context.Background(), eventAct, func(r audit.Record) { seqs = append(seqs, r.Seq) }); err != nil || len(seqs) != want || !slices.IsSorted(seqs) {
			t.Errorf("%s: acts %v, %v; want %d", when, seqs, err, want)
		}
	}
	read("read from the segments before", 3)
	put(t, log, act(3))
	read("carried from now on", 4)
	closeLog(t, log)
	if _, err := verifyLog(path); err != nil {
		t.Errorf("verify: %v", err)
	}

	gone := filepath.Join(copied, "audit.jsonl")
	if err := os.Remove(segmentFiles(t, gone)[0]); err != nil {
		t.Fatal(err)
	}
	if log, err := audit.Open(gone, standingBoth()); err == nil || !strings.Contains(err.Error(), "is not known") {
		_ = log.Close()
		t.Errorf("open with a segment gone: %v", err)
	}
}

// A read beside a rotation sees the log at one instant: whole, and ending
// where the server had written to.
func TestAReaderBesideARotationSeesItsInstant(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	log := openTiny(t, path)
	put(t, log, audit.Entry{Event: eventState, Decision: "on"})
	done := make(chan struct{})
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			for {
				select {
				case <-done:
					return
				default:
				}
				if _, found, err := log.Last(context.Background(), eventState); err != nil || !found {
					t.Errorf("last: %t, %v", found, err)
					return
				}
				if _, err := log.Read(context.Background(), 0, 10, audit.Filter{}); err != nil {
					t.Errorf("read: %v", err)
					return
				}
				if _, err := log.Check(context.Background()); err != nil {
					t.Errorf("check: %v", err)
					return
				}
			}
		})
	}
	for n := range 25 {
		put(t, log, act(n))
	}
	close(done)
	wg.Wait()
	if whole, err := verifyLog(path); err != nil || whole.Segments != 26 {
		t.Errorf("%d segments, %v", whole.Segments, err)
	}
}

// One process appends to a log (ADR 0013), also once a later segment is
// the active one.
func TestASecondOpenOfARotatedLogIsRefused(t *testing.T) {
	t.Parallel()
	path := rotated(t)
	log := openTiny(t, path)
	put(t, log, audit.Entry{Event: "tool_call"})
	if second, err := audit.Open(path); !errors.Is(err, audit.ErrInUse) {
		_ = second.Close()
		t.Fatalf("second open: %v, want in use", err)
	}
	closeLog(t, log)
	openTiny(t, path)
}

// A segment gone without a record is found, recorded once and told apart
// from a break; the server's start is not stopped by it, nor by a byte
// changed in a closed segment.
func TestACheckFindsWhatIsMissingAndWhatIsBrokenBesideTheRunningLog(t *testing.T) {
	t.Parallel()
	t.Run("missing", func(t *testing.T) {
		t.Parallel()
		path := rotated(t)
		if err := os.Remove(segmentFiles(t, path)[0]); err != nil {
			t.Fatal(err)
		}
		if _, err := verifyLog(path); !errors.Is(err, audit.ErrMissing) || errors.Is(err, audit.ErrBroken) {
			t.Fatalf("verify: %v, want missing", err)
		}
		for start := range 2 {
			log, err := audit.Open(path, standingBoth())
			if err != nil {
				t.Fatalf("start %d: %v", start, err)
			}
			before := log.LastSeq()
			whole, err := log.Check(context.Background())
			if !errors.Is(err, audit.ErrMissing) || len(whole.Missing) != 1 || whole.Missing[0].First != 4 {
				t.Errorf("start %d: %+v, %v", start, whole.Missing, err)
			}
			if got, want := log.LastSeq()-before, uint64(1-start); got != want {
				t.Errorf("start %d: %d records written, want %d", start, got, want)
			}
			closeLog(t, log)
		}
	})
	t.Run("the first segment gone", func(t *testing.T) {
		t.Parallel()
		path := rotated(t)
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		log := openTiny(t, path)
		if whole, err := log.Check(context.Background()); !errors.Is(err, audit.ErrMissing) || whole.Missing[0] != (audit.Gap{First: 1, Last: 3}) {
			t.Errorf("%+v, %v", whole.Missing, err)
		}
	})
	t.Run("broken", func(t *testing.T) {
		t.Parallel()
		path := rotated(t)
		lines := readLines(t, path)
		lines[1] = strings.Replace(lines[1], `"n":1`, `"n":2`, 1)
		writeLines(t, path, lines)
		log := openTiny(t, path)
		whole, err := log.Check(context.Background())
		if !errors.Is(err, audit.ErrBroken) || len(whole.Broken) != 1 || whole.Broken[0].First != 1 || len(whole.Missing) != 0 {
			t.Errorf("%+v, %v", whole, err)
		}
	})
}

// The lines of format 2 are written as released: testdata/format-2 is a
// log of two segments with a record of each kind carried over.
func TestTheSecondFormatVerifiesAndEncodesAsItDid(t *testing.T) {
	t.Parallel()
	const released = "testdata/format-2"
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	at := time.Date(2026, 12, 23, 18, 0, 0, 0, time.UTC)
	log := openTiny(t, path, audit.WithClock(func() time.Time {
		at = at.Add(time.Second)
		return at
	}))
	intent := put(t, log, audit.Entry{Event: "tool_call", Client: "client-a", Tool: "light_turn_on", Phase: audit.PhaseIntent})
	put(t, log, audit.Entry{Event: eventState, Decision: "on", Approver: "owner"})
	put(t, log, act(1))
	put(t, log, audit.Entry{Event: audit.EventOutcomeUnknown, Intent: intent.Seq})
	put(t, log, audit.Entry{Event: "tool_call", Client: "client-a", Decision: "allow"})
	closeLog(t, log)
	files := segmentFiles(t, path)
	if len(files) != 1 {
		t.Fatalf("%d later segments, want 1", len(files))
	}
	// The line that stands for a removed first segment is of format 2, too.
	moved := filepath.Join(t.TempDir(), "audit.jsonl")
	if err := os.CopyFS(filepath.Dir(moved), os.DirFS(filepath.Dir(path))); err != nil {
		t.Fatal(err)
	}
	log = openTiny(t, moved, audit.WithClock(func() time.Time { return at }))
	if err := log.Remove(context.Background(), 5, "owner", free); err != nil {
		t.Fatal(err)
	}
	closeLog(t, log)
	for file, name := range map[string]string{path: "audit.jsonl", files[0]: audit.SegmentFile(6), moved: "moved.jsonl"} {
		written, err := os.ReadFile(file) //nolint:gosec // test file below t.TempDir
		if err != nil {
			t.Fatal(err)
		}
		golden := filepath.Join(released, name)
		if *update {
			if err := os.MkdirAll(filepath.Dir(golden), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(golden, written, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		want, err := os.ReadFile(golden) //nolint:gosec // the golden file
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(written, want) {
			t.Errorf("%s is written otherwise than released:\n%s\nreleased:\n%s", name, written, want)
		}
	}
	whole, err := verifyLog(filepath.Join(released, "audit.jsonl"))
	if err != nil || whole.Segments != 2 || len(whole.Unknown) != 1 {
		t.Errorf("the released log: %+v, %v", whole, err)
	}
}

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package audit_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/audit"
)

// free lets a removal go on: no backup is under way.
func free() error { return nil }

func remove(t *testing.T, log *audit.Log, through uint64) {
	t.Helper()
	if err := log.Remove(context.Background(), through, "owner", free); err != nil {
		t.Fatalf("remove through %d: %v", through, err)
	}
}

// ends are the last records of the closed segments, oldest first.
func ends(t *testing.T, log *audit.Log) []uint64 {
	t.Helper()
	segments, err := log.Segments()
	if err != nil {
		t.Fatal(err)
	}
	var out []uint64
	for i := len(segments) - 1; i >= 0; i-- {
		if s := segments[i]; s.State != audit.SegmentActive && s.State != audit.SegmentRemoved {
			out = append(out, s.Last)
		}
	}
	return out
}

// The oldest segments go and the log still verifies, says who removed
// what, and holds what was in force. The first segment's file names the
// log as newer to a server that knows one file, and still holds the lock.
func TestRemovedSegmentsAreOnRecordAndTheLogGoesOn(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	log := openTiny(t, path)
	put(t, log, audit.Entry{Event: eventState, Decision: "on"})
	for n := range 4 {
		put(t, log, act(n))
	}
	closed := ends(t, log)
	remove(t, log, closed[1])

	holds := func(when string) {
		t.Helper()
		whole, err := verifyLog(path)
		if err != nil || whole.Removed == nil || whole.Removed.Through != closed[1] || whole.Removed.By != "owner" || whole.First != closed[1]+1 {
			t.Fatalf("%s: %+v, %v", when, whole, err)
		}
		if last, found, err := log.Last(context.Background(), eventState); err != nil || !found || last.Decision != "on" {
			t.Errorf("%s: state %+v, %t, %v", when, last, found, err)
		}
		if whole, err := log.Check(context.Background()); err != nil || len(whole.Missing) != 0 {
			t.Errorf("%s: check %+v, %v", when, whole.Missing, err)
		}
		segments, err := log.Segments()
		if err != nil {
			t.Fatal(err)
		}
		if oldest := segments[len(segments)-1]; oldest.State != audit.SegmentRemoved || oldest.Last != closed[1] || oldest.By != "owner" || oldest.Record != whole.Removed.Record {
			t.Errorf("%s: the oldest is listed as %+v", when, oldest)
		}
		if err := walkFormatOne(readLines(t, path)); !errors.Is(err, errOneNewer) {
			t.Errorf("%s: a server that knows one file says %v, want newer", when, err)
		}
		if second, err := audit.Open(path); !errors.Is(err, audit.ErrInUse) {
			_ = second.Close()
			t.Errorf("%s: a second open: %v, want in use", when, err)
		}
	}
	holds("beside the running log")
	put(t, log, act(9))
	closeLog(t, log)
	log = openTiny(t, path)
	holds("after a restart")
	remove(t, log, closed[2])
	closed[1] = closed[2]
	holds("after a second removal")
	if page := readPage(t, log, 0, 500, audit.Filter{}); page.Next != 0 {
		// Four segments a page: go on to the oldest left.
		if page = readPage(t, log, page.Next, 500, audit.Filter{}); page.Next != 0 {
			t.Errorf("the pages do not end at the oldest segment left: next %d", page.Next)
		}
	}
}

// Nothing goes before it is on record: where the record cannot be written,
// or a backup is under way, every file stays.
func TestARemovalNotOnRecordRemovesNothing(t *testing.T) {
	t.Parallel()
	log, path := sevenSegments(t)
	closed := ends(t, log)
	before := len(segmentFiles(t, path))
	backup := errors.New("a backup")
	if err := log.Remove(context.Background(), closed[1], "owner", func() error { return backup }); !errors.Is(err, backup) {
		t.Errorf("remove beside a backup: %v", err)
	}
	last := log.LastSeq()
	for _, through := range []uint64{0, closed[1] - 1, last} {
		if err := log.Remove(context.Background(), through, "owner", free); !errors.Is(err, audit.ErrNotRemovable) {
			t.Errorf("remove through %d: %v, want refused", through, err)
		}
	}
	if err := log.Remove(context.Background(), closed[1], "", free); err == nil {
		t.Error("a removal by no one is accepted")
	}
	if log.LastSeq() != last {
		t.Error("a refused removal is on record")
	}
	audit.FailNextSync(log)
	if err := log.Remove(context.Background(), closed[1], "owner", free); !errors.Is(err, audit.ErrFailed) {
		t.Errorf("remove with a failing disk: %v", err)
	}
	if after := len(segmentFiles(t, path)); after != before || len(readLines(t, path)) != 2 {
		t.Errorf("%d later segments, want %d and the first as it was", after, before)
	}
}

// A removal the server was stopped in is ended by the next start, whatever
// it had removed.
func TestARemovalCutShortIsEnded(t *testing.T) {
	t.Parallel()
	for name, back := range map[string][]int{"before the first file": {0, 1, 2}, "after the first file": {1, 2}, "before the last file": {2}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			log, path := sevenSegments(t)
			files := append([]string{path}, segmentFiles(t, path)[:2]...)
			kept := map[string][]byte{}
			for _, i := range back {
				data, err := os.ReadFile(files[i])
				if err != nil {
					t.Fatal(err)
				}
				kept[files[i]] = data
			}
			through := ends(t, log)[2]
			remove(t, log, through)
			closeLog(t, log)
			for file, data := range kept {
				if err := os.WriteFile(file, data, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if whole, err := verifyLog(path); err != nil {
				t.Fatalf("cut short: %+v, %v", whole, err)
			}

			openTiny(t, path)
			whole, err := verifyLog(path)
			if err != nil || whole.First != through+1 {
				t.Errorf("after the start: first %d, %v; want %d", whole.First, err, through+1)
			}
			if err := walkFormatOne(readLines(t, path)); !errors.Is(err, errOneNewer) {
				t.Errorf("the first segment's place: %v, want newer", err)
			}
		})
	}
}

// A removal on record does not cover for more than it names: a further
// segment gone is missing, and one that does not go on from the hash on
// record is a break.
func TestARemovalOnRecordCoversWhatItNamesOnly(t *testing.T) {
	t.Parallel()
	t.Run("one more gone", func(t *testing.T) {
		t.Parallel()
		log, path := sevenSegments(t)
		remove(t, log, ends(t, log)[1])
		if err := os.Remove(segmentFiles(t, path)[0]); err != nil {
			t.Fatal(err)
		}
		if _, err := verifyLog(path); !errors.Is(err, audit.ErrMissing) {
			t.Errorf("verify: %v, want missing", err)
		}
	})
	t.Run("another hash", func(t *testing.T) {
		t.Parallel()
		log, path := sevenSegments(t)
		remove(t, log, ends(t, log)[1])
		closeLog(t, log)
		files := segmentFiles(t, path)
		// The record and the one place it is carried to are rewritten: the
		// hash has no key.
		for _, file := range files {
			if n := indexOf(readLines(t, file), `"head":"`); n > 0 {
				rewrite(t, file, n, func(entry string) string {
					at := strings.Index(entry, `"head":"`) + len(`"head":"`)
					return entry[:at] + strings.Repeat("b", 64) + entry[at+64:]
				})
			}
		}
		if _, err := verifyLog(path); !errors.Is(err, audit.ErrBroken) || !strings.Contains(err.Error(), "does not go on from the last record removed") {
			t.Errorf("verify: %v, want broken", err)
		}
	})
}

// indexOf is the number, from 1, of the first line that holds text, zero
// without one.
func indexOf(lines []string, text string) int {
	for i, l := range lines {
		if strings.Contains(l, text) {
			return i + 1
		}
	}
	return 0
}

// The line that stands for removed segments is no record: with nothing
// else there the log is empty, the check says so, and a start begins it
// anew in the same file.
func TestTheLineOfARemovedFirstSegmentAloneIsNoLog(t *testing.T) {
	t.Parallel()
	log, path := sevenSegments(t)
	remove(t, log, ends(t, log)[0])
	closeLog(t, log)
	if empty, err := audit.Empty(path); err != nil || empty {
		t.Errorf("beside later segments: empty %t, %v", empty, err)
	}
	if err := os.RemoveAll(filepath.Join(filepath.Dir(path), audit.SegmentsDir)); err != nil {
		t.Fatal(err)
	}
	if empty, err := audit.Empty(path); err != nil || !empty {
		t.Errorf("alone: empty %t, %v", empty, err)
	}
	if _, err := verifyLog(path); !errors.Is(err, audit.ErrBroken) {
		t.Errorf("verify: %v, want broken", err)
	}
	log = openTiny(t, path)
	if r := put(t, log, audit.Entry{Event: "tool_call"}); r.Seq != 1 {
		t.Errorf("the first record is %d", r.Seq)
	}
}

// The first segment taken away by hand leaves no name an older server
// would begin a new chain in: the start puts the line there, and still
// finds the records missing.
func TestAFirstSegmentTakenAwayIsNotBegunAnewByAnOlderServer(t *testing.T) {
	t.Parallel()
	log, path := sevenSegments(t)
	closeLog(t, log)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	log = openTiny(t, path)
	if err := walkFormatOne(readLines(t, path)); !errors.Is(err, errOneNewer) {
		t.Errorf("a server that knows one file says %v, want newer", err)
	}
	if _, err := log.Check(context.Background()); !errors.Is(err, audit.ErrMissing) {
		t.Errorf("check: %v, want missing", err)
	}
}

// The file put in the first segment's place is locked before it has the
// name: a version that knows one file is kept out as before.
func TestTheFileInTheFirstSegmentsPlaceIsLocked(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	var held os.FileInfo
	log := openTiny(t, path, audit.WithLock(func(f *os.File) (err error) {
		held, err = f.Stat()
		return err
	}))
	put(t, log, act(1))
	put(t, log, act(2))
	remove(t, log, ends(t, log)[0])
	if now, err := os.Stat(path); err != nil || !os.SameFile(held, now) {
		t.Errorf("the lock taken last is not on the file at the log's path (%v)", err)
	}
}

// A later version declares one more event, reads it from the oldest segment
// and removes that: what is in force is carried first, and the next start
// still knows it.
func TestARemovalCarriesWhatOnlyTheOldSegmentsHeld(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	log := openTiny(t, path)
	put(t, log, audit.Entry{Event: "later", Decision: "on"})
	put(t, log, act(1))
	put(t, log, act(2))
	closeLog(t, log)
	open := func() *audit.Log {
		t.Helper()
		log, err := audit.Open(path, audit.WithStanding(map[string]audit.Kind{eventState: audit.KeepLast, eventAct: audit.KeepAll, "later": audit.KeepLast}))
		if err != nil {
			t.Fatalf("open: %v", err)
		}
		t.Cleanup(func() { _ = log.Close() })
		return log
	}
	log = open()
	intent := put(t, log, audit.Entry{Event: "tool_call", Phase: audit.PhaseIntent})
	if err := log.Remove(context.Background(), ends(t, log)[0], "owner", free); err == nil {
		t.Fatal("removed while a write is open, which no segment can be closed over")
	}
	put(t, log, audit.Entry{Event: "tool_call", Intent: intent.Seq})
	remove(t, log, ends(t, log)[0])
	closeLog(t, log)
	if last, found, err := open().Last(context.Background(), "later"); err != nil || !found || last.Decision != "on" {
		t.Errorf("after the removal: %+v, %t, %v", last, found, err)
	}
}

// A backup that begins between the question and the record may state the
// log without the record: the files stay until a start it has ended before.
func TestARemovalABackupOvertakesLeavesTheFiles(t *testing.T) {
	t.Parallel()
	log, path := sevenSegments(t)
	through, asked := ends(t, log)[1], 0
	before := len(segmentFiles(t, path))
	err := log.Remove(context.Background(), through, "owner", func() error {
		asked++
		if asked == 1 {
			return nil
		}
		return errors.New("a backup")
	})
	if err == nil || !strings.Contains(err.Error(), "on record") {
		t.Errorf("remove: %v", err)
	}
	if after := len(segmentFiles(t, path)); after < before || indexOf(readLines(t, path), audit.EventSegmentClosed) == 0 {
		t.Errorf("%d later segments, want %d, and the first as it was", after, before)
	}
	closeLog(t, log)
	log = openTiny(t, path, audit.WithFree(func() error { return errors.New("a backup") }))
	if after := len(segmentFiles(t, path)); after < before || indexOf(readLines(t, path), audit.EventSegmentClosed) == 0 {
		t.Errorf("a start beside the backup: %d later segments, want %d, and the first as it was", after, before)
	}
	put(t, log, act(1))
	if whole, err := verifyLog(path); err != nil {
		t.Errorf("after a start beside the backup: %+v, %v", whole, err)
	}
	closeLog(t, log)
	openTiny(t, path, audit.WithFree(free))
	if whole, err := verifyLog(path); err != nil || whole.First != through+1 {
		t.Errorf("after a start: first %d, %v", whole.First, err)
	}
}

// While a removal is put off, a shorter one is refused, because a start ends
// the last on record only; a longer one goes on from it, and names what was
// gone before the first once.
func TestARemovalBehindOnePutOff(t *testing.T) {
	t.Parallel()
	log, path := sevenSegments(t)
	closed := ends(t, log)
	closeLog(t, log)
	if err := os.Remove(segmentFiles(t, path)[0]); err != nil {
		t.Fatal(err)
	}
	log = openTiny(t, path)
	asked := 0
	if err := log.Remove(context.Background(), closed[3], "owner", func() error {
		asked++
		if asked == 1 {
			return nil
		}
		return errors.New("a backup")
	}); err == nil {
		t.Fatal("the removal was not put off")
	}
	last := log.LastSeq()
	if err := log.Remove(context.Background(), closed[2], "owner", free); err == nil || !strings.Contains(err.Error(), "not ended") {
		t.Errorf("a shorter removal: %v, want refused", err)
	}
	if log.LastSeq() != last {
		t.Error("the refused removal is on record")
	}
	remove(t, log, closed[4])
	want := audit.Gap{First: closed[0] + 1, Last: closed[1]}
	whole, err := verifyLog(path)
	if err != nil || whole.First != closed[4]+1 || whole.Removed == nil || len(whole.Removed.Missing) != 1 || whole.Removed.Missing[0] != want {
		t.Errorf("after the longer removal: first %d, %+v, %v; want %+v missing once", whole.First, whole.Removed, err, want)
	}
}

// Records that were gone before a removal are not put down to it.
func TestARemovalNamesWhatWasGoneBefore(t *testing.T) {
	t.Parallel()
	log, path := sevenSegments(t)
	closed := ends(t, log)
	closeLog(t, log)
	if err := os.Remove(segmentFiles(t, path)[0]); err != nil {
		t.Fatal(err)
	}
	log = openTiny(t, path)
	remove(t, log, closed[2])
	want := audit.Gap{First: closed[0] + 1, Last: closed[1]}
	for _, through := range []uint64{closed[2], closed[3]} {
		whole, err := verifyLog(path)
		if err != nil || whole.Removed == nil || whole.Removed.Through != through || len(whole.Removed.Missing) != 1 || whole.Removed.Missing[0] != want {
			t.Fatalf("removed %+v, %v; want %+v missing", whole.Removed, err, want)
		}
		if through == closed[2] {
			remove(t, log, closed[3])
		}
	}
}

// A start does not replace an audit.jsonl it cannot read by the line that
// stands for a removed one; an administrator's removal does.
func TestAStartLeavesAFirstFileThatIsNotTheOneRemoved(t *testing.T) {
	t.Parallel()
	log, path := sevenSegments(t)
	through := ends(t, log)[0]
	remove(t, log, through)
	closeLog(t, log)
	const torn = `{"hash":"torn`
	if err := os.WriteFile(path, []byte(torn), 0o600); err != nil {
		t.Fatal(err)
	}
	log = openTiny(t, path)
	if data, err := os.ReadFile(path); err != nil || string(data) != torn {
		t.Fatalf("the file is %q, %v", data, err)
	}
	remove(t, log, through)
	if err := walkFormatOne(readLines(t, path)); !errors.Is(err, errOneNewer) {
		t.Errorf("after the administrator's removal: %v, want newer", err)
	}
}

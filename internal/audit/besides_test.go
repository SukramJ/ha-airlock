// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package audit_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/audit"
)

// An event declared later that no segment before holds is known to have no
// record there, also when one of them is gone: the start does not fail on
// it. One that was written there is not known, and the start fails.
func TestAnEventDeclaredLaterStartsWhereASegmentIsGone(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	log := openTiny(t, path)
	put(t, log, audit.Entry{Event: "seldom"})
	put(t, log, act(1))
	put(t, log, act(2))
	closeLog(t, log)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	open := func(event string) (*audit.Log, error) {
		return audit.Open(path, audit.WithStanding(map[string]audit.Kind{eventState: audit.KeepLast, eventAct: audit.KeepAll, event: audit.KeepAll}))
	}
	if log, err := open("seldom"); !errors.Is(err, audit.ErrBroken) {
		_ = log.Close()
		t.Errorf("an event written in the segment that is gone: %v, want broken", err)
	}
	log, err := open("new_event")
	if err != nil {
		t.Fatalf("an event no segment holds: %v", err)
	}
	t.Cleanup(func() { _ = log.Close() })
	put(t, log, audit.Entry{Event: "new_event", Decision: "on"})
	if last, found, err := log.Last(context.Background(), "new_event"); err != nil || !found || last.Decision != "on" {
		t.Errorf("last: %+v, %t, %v", last, found, err)
	}
}

// The events a segment's first line names are compared with what the
// segments before hold: one left out would let its records be forgotten.
func TestASegmentThatLeavesOutAnEventIsABreak(t *testing.T) {
	t.Parallel()
	path := rotated(t)
	rewrite(t, segmentFiles(t, path)[0], 1, func(entry string) string {
		return strings.Replace(entry, `"events":["act",`, `"events":[`, 1)
	})
	if _, err := verifyLog(path); !errors.Is(err, audit.ErrBroken) || !strings.Contains(err.Error(), "the events it names") {
		t.Errorf("verify: %v, want broken", err)
	}
}

// An earlier version, told to move audit.jsonl aside, begins a new log
// beside the segments of the old one. The next start of this version does
// not go on in the old one, whose state is out of date.
func TestALogBegunBesideTheSegmentsOfAnotherIsNotPassedOver(t *testing.T) {
	t.Parallel()
	path := rotated(t)
	old := segmentFiles(t, path)[0]
	before, err := os.ReadFile(old)
	if err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(t.TempDir(), "audit.jsonl")
	log, err := audit.Open(other, standingBoth())
	if err != nil {
		t.Fatal(err)
	}
	put(t, log, audit.Entry{Event: eventState, Decision: "newer"})
	closeLog(t, log)
	if err := os.Rename(other, path); err != nil {
		t.Fatal(err)
	}

	if log, err := audit.Open(path, standingBoth()); !errors.Is(err, audit.ErrBroken) || !strings.Contains(err.Error(), "two logs") {
		_ = log.Close()
		t.Fatalf("open: %v, want refused", err)
	}
	if after, err := os.ReadFile(old); err != nil || !bytes.Equal(after, before) {
		t.Errorf("the old log was written to: %v", err)
	}
	if err := os.Rename(filepath.Dir(old), filepath.Join(filepath.Dir(path), "aside")); err != nil {
		t.Fatal(err)
	}
	log = openTiny(t, path)
	if last, _, err := log.Last(context.Background(), eventState); err != nil || last.Decision != "newer" {
		t.Errorf("after the folder was moved: %+v, %v", last, err)
	}
}

// The first segment's file moved away under a running server frees its
// name, not the log: a second process that makes the file anew finds the
// active segment locked, and takes nothing from the first.
func TestASecondOpenIsRefusedThoughTheFirstSegmentWasMovedAway(t *testing.T) {
	t.Parallel()
	path := rotated(t)
	log := openTiny(t, path)
	temp := filepath.Join(filepath.Dir(segmentFiles(t, path)[0]), ".segment-1")
	if err := os.WriteFile(temp, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path, path+".old"); err != nil {
		t.Fatal(err)
	}
	if second, err := audit.Open(path, standingBoth()); !errors.Is(err, audit.ErrInUse) {
		_ = second.Close()
		t.Errorf("second open: %v, want in use", err)
	}
	if _, err := os.Stat(temp); err != nil {
		t.Errorf("the refused start removed the first's file: %v", err)
	}
	put(t, log, audit.Entry{Event: "tool_call"})
}

// The writes of unknown outcome a log remembers are bounded: without a
// bound the line that names them reaches the limit of a line, and the log
// could not go on.
func TestTheUnknownOutcomesTheLogRemembersAreBounded(t *testing.T) {
	t.Parallel()
	const n = audit.MaxUnknown + 5
	unknown := audit.UnknownAfter(n)
	if len(unknown) != audit.MaxUnknown || unknown[0] != 11 || unknown[len(unknown)-1] != 2*n-1 {
		t.Errorf("%d remembered, %d to %d", len(unknown), unknown[0], unknown[len(unknown)-1])
	}
}

// The first segment's file is moved away, and the running log goes on in a
// new segment after a second process has listed the segments and before it
// locks the last of them, which the first has let go of by then. The second
// is refused and leaves the segment the first writes as it is.
func TestASecondOpenThatARotationOvertakesIsRefused(t *testing.T) {
	t.Parallel()
	path := rotated(t)
	log := openTiny(t, path)
	put(t, log, audit.Entry{Event: "tool_call"})
	if err := os.Rename(path, path+".old"); err != nil {
		t.Fatal(err)
	}
	locks, before := 0, len(segmentFiles(t, path))
	second, err := audit.Open(path, standingBoth(), audit.WithLock(func(f *os.File) error {
		// The first file's, the one put in its place, the segment's.
		locks++
		if locks == 3 {
			put(t, log, audit.Entry{Event: "tool_call"})
		}
		return audit.LockFile(f)
	}))
	if !errors.Is(err, audit.ErrInUse) {
		if second != nil {
			_ = second.Close()
		}
		t.Errorf("second open: %v, want in use", err)
	}
	if locks != 3 || len(segmentFiles(t, path)) != before+1 {
		t.Fatalf("%d locks, %d segments, want 3 and %d: the rotation did not fall between", locks, len(segmentFiles(t, path)), before+1)
	}
	r := put(t, log, audit.Entry{Event: "tool_call"})
	closeLog(t, log)
	files := segmentFiles(t, path)
	if s, err := audit.VerifyFile(files[len(files)-1]); err != nil || s.Last != r.Seq {
		t.Errorf("the first's segment: last record %d, %v; want %d", s.Last, err, r.Seq)
	}
}

// The next segment is locked before it has its name: a second process that
// lists it cannot take the lock first.
func TestTheNextSegmentIsLockedBeforeItHasItsName(t *testing.T) {
	t.Parallel()
	path := rotated(t)
	watched := false
	var held os.FileInfo
	log := openTiny(t, path, audit.WithLock(func(f *os.File) (err error) {
		if watched {
			held, err = f.Stat()
			for _, file := range segmentFiles(t, path) {
				if named, statErr := os.Stat(file); statErr == nil && os.SameFile(held, named) {
					t.Errorf("%s has its name before its lock", file)
				}
			}
		}
		return errors.Join(err, audit.LockFile(f))
	}))
	watched = true
	put(t, log, audit.Entry{Event: "tool_call"})
	files := segmentFiles(t, path)
	if now, err := os.Stat(files[len(files)-1]); err != nil || held == nil || !os.SameFile(held, now) {
		t.Errorf("the lock is not on the new segment (%v)", err)
	}
}

// A rotation replaces no file that has the next segment's name: the log
// takes no more entries, and the file stays as it was.
func TestARotationLeavesAFileInTheNextSegmentsPlace(t *testing.T) {
	t.Parallel()
	path := rotated(t)
	log := openTiny(t, path)
	// The closing line has the next number, the next segment the one after.
	next := filepath.Join(filepath.Dir(path), audit.SegmentFile(log.LastSeq()+2))
	const other = "another's"
	if err := os.WriteFile(next, []byte(other), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := log.Append(context.Background(), audit.Entry{Event: "tool_call"}); !errors.Is(err, audit.ErrFailed) {
		t.Errorf("append: %v, want failed", err)
	}
	if data, err := os.ReadFile(next); err != nil || string(data) != other {
		t.Errorf("the file is now %q, %v", data, err)
	}
}

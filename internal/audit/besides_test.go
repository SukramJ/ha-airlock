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

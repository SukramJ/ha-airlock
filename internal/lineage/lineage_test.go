// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package lineage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var (
	t0 = time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	t1 = t0.Add(time.Minute)
	t2 = t0.Add(2 * time.Minute)
	t3 = t0.Add(3 * time.Minute)
)

func open(t *testing.T, path string, now time.Time) (l *Lineage, reason string) {
	t.Helper()
	var err error
	if l, reason, err = Open(path, now); err != nil {
		t.Fatalf("open: %v", err)
	}
	return l, reason
}

func observe(t *testing.T, l *Lineage, present map[string]string, at time.Time) {
	t.Helper()
	if err := l.Observe(present, at); err != nil {
		t.Fatalf("observe: %v", err)
	}
}

// A read that no longer finds a registered id, absent or with a state
// only, records its removal at the read's time. An id that stays, and one
// that never was registered, records none.
func TestAReadThatNoLongerFindsARegisteredIDRecordsItsRemoval(t *testing.T) {
	t.Parallel()
	l, _ := open(t, filepath.Join(t.TempDir(), "lineage.json"), t0)
	observe(t, l, map[string]string{"light.gone": "e-g", "light.state_only": "e-s", "light.stays": "e-t", "sensor.never": ""}, t1)
	observe(t, l, map[string]string{"light.state_only": "", "light.stays": "e-t"}, t2)

	for id, removed := range map[string]time.Time{"light.gone": t2, "light.state_only": t2, "light.stays": {}, "sensor.never": {}} {
		c := l.Cut(id)
		if !c.Known || !c.FirstObserved.Equal(t1) || !c.Removed.Equal(removed) {
			t.Errorf("%s: %+v, want first observed %v and removed %v", id, c, t1, removed)
		}
		if c.Registered != (id == "light.stays") {
			t.Errorf("%s: registered %v", id, c.Registered)
		}
	}
	if c := l.Cut("light.unseen"); c.Known {
		t.Errorf("an id never observed is known: %+v", c)
	}
}

// A removal an event names is recorded though no read saw the id gone,
// also for an id no read saw at all; a read that finds the id registered
// again keeps it. A removal is never moved back.
func TestARemovalNamedByAnEventIsKeptAndNeverMovedBack(t *testing.T) {
	t.Parallel()
	l, _ := open(t, filepath.Join(t.TempDir(), "lineage.json"), t0)
	observe(t, l, map[string]string{"input_boolean.x": "e-x"}, t0)
	if err := l.Removed("input_boolean.x", t2); err != nil {
		t.Fatal(err)
	}
	observe(t, l, map[string]string{"input_boolean.x": "e-x"}, t3)
	if c := l.Cut("input_boolean.x"); !c.Removed.Equal(t2) || !c.Registered || !c.FirstObserved.Equal(t0) {
		t.Errorf("after the re-creation: %+v", c)
	}
	if err := l.Removed("input_boolean.x", t1); err != nil {
		t.Fatal(err)
	}
	if c := l.Cut("input_boolean.x"); !c.Removed.Equal(t2) {
		t.Errorf("a removal moved back: %+v", c)
	}
	if err := l.Removed("input_boolean.brief", t1); err != nil {
		t.Fatal(err)
	}
	if c := l.Cut("input_boolean.brief"); !c.Known || !c.Removed.Equal(t1) || !c.FirstObserved.Equal(t1) {
		t.Errorf("an id no read saw: %+v", c)
	}
}

// The record outlives the process: a second Open reads what the first
// wrote, and begins nothing.
func TestTheRecordIsReadBackByTheNextOpen(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "lineage.json")
	first, reason := open(t, path, t0)
	if reason != "no record was kept" {
		t.Fatalf("first open: %q", reason)
	}
	observe(t, first, map[string]string{"light.a": "e-a", "light.b": "e-b"}, t1)
	if err := first.Removed("light.a", t2); err != nil {
		t.Fatal(err)
	}

	second, reason := open(t, path, t3)
	if reason != "" {
		t.Fatalf("second open began anew: %q", reason)
	}
	if c := second.Cut("light.a"); !c.Removed.Equal(t2) || !c.FirstObserved.Equal(t1) || !c.Lost.IsZero() {
		t.Errorf("light.a: %+v", c)
	}
	if c := second.Cut("light.b"); !c.Registered || !c.Removed.IsZero() {
		t.Errorf("light.b: %+v", c)
	}
}

// A record that cannot be read is never taken for one with nothing
// removed: it is set aside, and the record begun in its place is lost
// from then on, which every id's cut says.
func TestAnUnreadableRecordIsSetAsideAndTheNewOneIsLost(t *testing.T) {
	t.Parallel()
	for name, content := range map[string]string{
		"not JSON":       "{",
		"other version":  `{"version":2,"since":"2026-12-18T10:00:00Z","entries":{}}`,
		"without a time": `{"version":1,"entries":{}}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "lineage.json")
			if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			l, reason := open(t, path, t1)
			if !strings.HasPrefix(reason, "the record could not be read: ") {
				t.Fatalf("reason %q", reason)
			}
			if c := l.Cut("light.a"); c.Known || !c.Lost.Equal(t1) {
				t.Errorf("cut %+v, want lost at %v", c, t1)
			}
			kept, err := os.ReadFile(path + ".unreadable")
			if err != nil || string(kept) != content {
				t.Errorf("the unreadable record was not kept: %q, %v", kept, err)
			}
			// The loss outlives the process.
			again, _ := open(t, path, t3)
			if c := again.Cut("light.a"); !c.Lost.Equal(t1) {
				t.Errorf("after a reopen: %+v", c)
			}
		})
	}
}

// A removal whose write failed is held in memory, so the gate still cuts
// by it, and the next change writes it.
func TestARemovalWhoseWriteFailedIsKeptAndWrittenByTheNextChange(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "lineage.json")
	l, _ := open(t, path, t0)
	observe(t, l, map[string]string{"light.a": "e-a"}, t0)
	// A directory where the file was: the rename onto it fails.
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := l.Removed("light.a", t1); err == nil {
		t.Fatal("the write onto a directory succeeded")
	}
	if c := l.Cut("light.a"); !c.Removed.Equal(t1) {
		t.Fatalf("the removal is not held: %+v", c)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	// The same read again changes nothing but the file.
	observe(t, l, map[string]string{}, t0)
	again, reason := open(t, path, t3)
	if reason != "" {
		t.Fatalf("nothing was written: %q", reason)
	}
	if c := again.Cut("light.a"); !c.Removed.Equal(t1) {
		t.Errorf("written: %+v", c)
	}
}

// Fable's review of PR 1, finding 2: a removal an event names leaves
// whether the id is registered to the reads. Removed and created again,
// then removed again unheard, the next read records the second removal.
func TestASecondRemovalUnheardAfterAHeardOneIsRecordedByTheRead(t *testing.T) {
	t.Parallel()
	l, _ := open(t, filepath.Join(t.TempDir(), "lineage.json"), t0)
	observe(t, l, map[string]string{"input_boolean.x": "e-1"}, t0)
	if err := l.Removed("input_boolean.x", t1); err != nil {
		t.Fatal(err)
	}
	// Created again and removed again with no read and no event between.
	observe(t, l, map[string]string{}, t3)
	if c := l.Cut("input_boolean.x"); !c.Removed.Equal(t3) {
		t.Errorf("the second removal is not recorded: %+v", c)
	}
}

// Finding 3: a removal and a creation under another registry entry
// between two reads change the entry's id: a removal at the read.
func TestAnotherRegistryEntryUnderTheIDIsARemoval(t *testing.T) {
	t.Parallel()
	l, _ := open(t, filepath.Join(t.TempDir(), "lineage.json"), t0)
	observe(t, l, map[string]string{"light.a": "e-1", "light.b": "e-b"}, t0)
	observe(t, l, map[string]string{"light.a": "e-2", "light.b": "e-b"}, t2)
	if c := l.Cut("light.a"); !c.Removed.Equal(t2) || c.EntryID != "e-2" {
		t.Errorf("another entry: %+v", c)
	}
	if c := l.Cut("light.b"); !c.Removed.IsZero() {
		t.Errorf("the same entry: %+v", c)
	}
}

// Finding 4: an id held by an entity with a state only, whose rows the
// gate never hands out, and then by a registered one: the registered
// entity's history starts when it was first seen registered.
func TestARegistrationOfAnIDHeldWithoutAnEntryIsACut(t *testing.T) {
	t.Parallel()
	l, _ := open(t, filepath.Join(t.TempDir(), "lineage.json"), t0)
	observe(t, l, map[string]string{"sensor.s": "", "sensor.new": "e-new"}, t0)
	observe(t, l, map[string]string{"sensor.s": "e-s", "sensor.new": "e-new"}, t2)
	if c := l.Cut("sensor.s"); !c.Removed.Equal(t2) || !c.Registered {
		t.Errorf("registered since: %+v", c)
	}
	if c := l.Cut("sensor.new"); !c.Removed.IsZero() {
		t.Errorf("an id first seen registered is cut: %+v", c)
	}
}

// Fable's review of PR 2: Core moves every row of a renamed entity to its
// new id, a removed predecessor's among them
// (components/recorder/entity_registry.py:30-37 @4bd327bcfb7). The new id
// takes the old one's cut: told by the event, and found by a read, which
// sees the same registry entry under the new id.
func TestARenamedIDTakesTheCutOfTheIDItLeft(t *testing.T) {
	t.Parallel()
	for name, heard := range map[string]bool{"event heard": true, "read only": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			l, _ := open(t, filepath.Join(t.TempDir(), "lineage.json"), t0)
			observe(t, l, map[string]string{"sensor.a": "e-1"}, t0)
			if err := l.Removed("sensor.a", t1); err != nil {
				t.Fatal(err)
			}
			observe(t, l, map[string]string{"sensor.a": "e-2"}, t1)
			if heard {
				if err := l.Renamed("sensor.a", "sensor.b", t2); err != nil {
					t.Fatal(err)
				}
				if c := l.Cut("sensor.b"); c.Removed.Before(t1) {
					t.Errorf("before the read: %+v", c)
				}
			}
			observe(t, l, map[string]string{"sensor.b": "e-2"}, t3)
			if c := l.Cut("sensor.b"); c.Removed.Before(t1) {
				t.Errorf("sensor.b: %+v, want the cut of sensor.a at least", c)
			}
			// The control: a new id under a new entry takes no cut.
			observe(t, l, map[string]string{"sensor.b": "e-2", "sensor.c": "e-3"}, t3)
			if c := l.Cut("sensor.c"); !c.Removed.IsZero() {
				t.Errorf("sensor.c: %+v", c)
			}
		})
	}
}

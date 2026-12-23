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
	if l, reason, err = Open(path, now, nil, time.Time{}); err != nil {
		t.Fatalf("open: %v", err)
	}
	return l, reason
}

// observe records a read of entries without a modified_at, every id
// heard.
func observe(t *testing.T, l *Lineage, present map[string]string, at time.Time) {
	t.Helper()
	seen := make(map[string]Seen, len(present))
	for id, entry := range present {
		seen[id] = Seen{EntryID: entry}
	}
	if _, err := l.Observe(seen, at, heardAll(present)); err != nil {
		t.Fatalf("observe: %v", err)
	}
}

func heardAll(present map[string]string) map[string]bool {
	out := make(map[string]bool, len(present))
	for id := range present {
		out[id] = true
	}
	return out
}

// read records a read of entries with their modified_at, after a gap
// (no id heard) or with every id heard, and returns how many ids it cut
// unheard.
func read(t *testing.T, l *Lineage, present map[string]Seen, at time.Time, afterGap bool) int {
	t.Helper()
	heard := map[string]bool{}
	if !afterGap {
		for id := range present {
			heard[id] = true
		}
	}
	n, err := l.Observe(present, at, heard)
	if err != nil {
		t.Fatalf("observe: %v", err)
	}
	return n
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
		"other version":  `{"version":4,"since":"2026-12-18T10:00:00Z","entries":{}}`,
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

// A first read after a gap that finds an id under the same entry with
// another modified_at cuts it at the read: the entry may have been
// removed and given back unheard (helpers/entity_registry.py:290,
// 1778-1810 @357c709e39a). The control, an entry whose modified_at is the
// same, is not cut.
func TestAnEntryChangedWhileNotListeningIsCut(t *testing.T) {
	t.Parallel()
	l, _ := open(t, filepath.Join(t.TempDir(), "lineage.json"), t0)
	read(t, l, map[string]Seen{"light.a": {EntryID: "e-a", Modified: "100.5"}, "light.b": {EntryID: "e-b", Modified: "100.5"}}, t1, true)
	if n := read(t, l, map[string]Seen{"light.a": {EntryID: "e-a", Modified: "200.25"}, "light.b": {EntryID: "e-b", Modified: "100.5"}}, t2, true); n != 1 {
		t.Errorf("cut %d ids, want 1", n)
	}
	if c := l.Cut("light.a"); !c.Unheard.Equal(t2) || !c.Removed.IsZero() || c.EntryModified != "200.25" {
		t.Errorf("light.a: %+v, want unheard at %v", c, t2)
	}
	if c := l.Cut("light.b"); !c.Unheard.IsZero() {
		t.Errorf("the control: %+v", c)
	}
	// The cut outlives the process, and is never moved back.
	again, _ := open(t, l.path, t3)
	read(t, again, map[string]Seen{"light.a": {EntryID: "e-a", Modified: "300"}}, t1, true)
	if c := again.Cut("light.a"); !c.Unheard.Equal(t2) {
		t.Errorf("after a reopen and an earlier read: %+v", c)
	}
}

// A read while every event was heard stores the new modified_at and cuts
// nothing: the event said what changed. The next gap compares with it.
func TestAnEntryChangedWhileListeningIsNotCut(t *testing.T) {
	t.Parallel()
	l, _ := open(t, filepath.Join(t.TempDir(), "lineage.json"), t0)
	read(t, l, map[string]Seen{"light.a": {EntryID: "e-a", Modified: "100"}}, t1, true)
	if n := read(t, l, map[string]Seen{"light.a": {EntryID: "e-a", Modified: "200"}}, t2, false); n != 0 {
		t.Errorf("cut %d ids, want none", n)
	}
	if c := l.Cut("light.a"); !c.Unheard.IsZero() || c.EntryModified != "200" {
		t.Errorf("light.a: %+v, want no cut and 200 kept", c)
	}
	if n := read(t, l, map[string]Seen{"light.a": {EntryID: "e-a", Modified: "200"}}, t3, true); n != 0 {
		t.Errorf("a gap with the value heard last cut %d ids", n)
	}
}

// An entry migrated from a store before 1.15 carries modified_at at the
// epoch (helpers/entity_registry.py:970-975 @357c709e39a): "0" is a value,
// and a change from it after a gap is a cut.
func TestAModifiedAtOfZeroIsAValue(t *testing.T) {
	t.Parallel()
	l, _ := open(t, filepath.Join(t.TempDir(), "lineage.json"), t0)
	read(t, l, map[string]Seen{"light.a": {EntryID: "e-a", Modified: "0"}}, t1, true)
	if n := read(t, l, map[string]Seen{"light.a": {EntryID: "e-a", Modified: "1797776710.782521"}}, t2, true); n != 1 {
		t.Errorf("cut %d ids, want 1", n)
	}
}

// A record of version 1 holds no modified_at: it is read, its first gap
// compares nothing and cuts nothing, and a later gap with a change does.
// It is written back as version 2.
func TestARecordOfVersion1IsTakenOverWithoutACut(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "lineage.json")
	v1 := `{"version":1,"since":"2026-12-18T10:00:00Z","entries":{"light.a":{"first_observed":"2026-12-18T10:00:00Z","registered":true,"entry_id":"e-a"}}}`
	if err := os.WriteFile(path, []byte(v1), 0o600); err != nil {
		t.Fatal(err)
	}
	l, reason := open(t, path, t1)
	if reason != "" {
		t.Fatalf("a record of version 1 was not read: %q", reason)
	}
	if n := read(t, l, map[string]Seen{"light.a": {EntryID: "e-a", Modified: "100"}}, t1, true); n != 0 {
		t.Errorf("the first gap cut %d ids, want none", n)
	}
	if c := l.Cut("light.a"); !c.FirstObserved.Equal(t0) || !c.Unheard.IsZero() || !c.Lost.IsZero() {
		t.Errorf("light.a: %+v, want it taken over", c)
	}
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), `"version":3`) || !strings.Contains(string(data), `"entry_modified":"100"`) {
		t.Errorf("written back: %s, %v", data, err)
	}
	if n := read(t, l, map[string]Seen{"light.a": {EntryID: "e-a", Modified: "200"}}, t2, true); n != 1 {
		t.Errorf("a later gap with a change cut %d ids, want 1", n)
	}
}

// A rename an event named carries the old id's modified_at to the new
// id: the read after the next gap compares with it, and an entry changed
// since is cut. The new id takes the old id's unheard cut too.
func TestARenamedIDIsCutAtTheNextGapPass(t *testing.T) {
	t.Parallel()
	l, _ := open(t, filepath.Join(t.TempDir(), "lineage.json"), t0)
	read(t, l, map[string]Seen{"light.a": {EntryID: "e-a", Modified: "100"}}, t1, true)
	if err := l.Renamed("light.a", "light.b", t2); err != nil {
		t.Fatal(err)
	}
	if n := read(t, l, map[string]Seen{"light.b": {EntryID: "e-a", Modified: "150"}}, t3, true); n != 1 {
		t.Errorf("cut %d ids, want 1", n)
	}
	if c := l.Cut("light.b"); !c.Unheard.Equal(t3) {
		t.Errorf("light.b: %+v, want unheard at %v", c, t3)
	}
	if err := l.Renamed("light.b", "light.c", t3.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if c := l.Cut("light.c"); !c.Unheard.Equal(t3) {
		t.Errorf("light.c: %+v, want the cut carried", c)
	}
}

// An event that named one id does not hear another: of the entries
// changed, those no event named are cut. A read that finds no
// modified_at where one was held is a change too.
func TestOnlyAnIDAnEventNamedIsHeard(t *testing.T) {
	t.Parallel()
	l, _ := open(t, filepath.Join(t.TempDir(), "lineage.json"), t0)
	read(t, l, map[string]Seen{"light.a": {EntryID: "e-a", Modified: "100"}, "light.b": {EntryID: "e-b", Modified: "100"}, "light.c": {EntryID: "e-c", Modified: "100"}}, t1, true)
	n, err := l.Observe(map[string]Seen{"light.a": {EntryID: "e-a", Modified: "200"}, "light.b": {EntryID: "e-b", Modified: "200"}, "light.c": {EntryID: "e-c", Modified: ""}}, t2, map[string]bool{"light.a": true})
	if err != nil || n != 2 {
		t.Fatalf("cut %d ids (%v), want 2", n, err)
	}
	if !l.Cut("light.a").Unheard.IsZero() || !l.Cut("light.b").Unheard.Equal(t2) || !l.Cut("light.c").Unheard.Equal(t2) {
		t.Errorf("a %+v, b %+v, c %+v", l.Cut("light.a"), l.Cut("light.b"), l.Cut("light.c"))
	}
}

// An id a read finds new under the entry another id was last read under
// was renamed unheard: it takes the old id's modified_at, and a change of
// it is cut.
func TestARenameFoundByAReadComparesTheOldIDsModifiedAt(t *testing.T) {
	t.Parallel()
	l, _ := open(t, filepath.Join(t.TempDir(), "lineage.json"), t0)
	read(t, l, map[string]Seen{"light.a": {EntryID: "e-a", Modified: "100"}}, t1, true)
	if n := read(t, l, map[string]Seen{"light.b": {EntryID: "e-a", Modified: "200"}}, t2, true); n != 1 {
		t.Errorf("cut %d ids, want 1", n)
	}
	if c := l.Cut("light.b"); !c.Unheard.Equal(t2) {
		t.Errorf("light.b: %+v, want unheard at %v", c, t2)
	}
}

// A record of version 2 did not say what mode a text was in: every text of
// it is taken over as a secret and is Unveiled at the first read that
// finds it in text mode; the light beside it is not. A version this binary
// does not know is set aside (ADR 0049).
func TestARecordOfVersion2TakesItsTextsOverAsSecret(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "lineage.json")
	held := func(version string) string {
		return `{"version":` + version + `,"since":"2026-01-01T00:00:00Z","entries":{` +
			`"input_text.a":{"first_observed":"2026-01-01T00:00:00Z","registered":true,"entry_id":"e-a","entry_modified":"1"},` +
			`"light.b":{"first_observed":"2026-01-01T00:00:00Z","registered":true,"entry_id":"e-b","entry_modified":"1"}}}`
	}
	if err := os.WriteFile(path, []byte(held("2")), 0o600); err != nil {
		t.Fatal(err)
	}
	l, reason := open(t, path, t0)
	if reason != "" || !l.Cut("input_text.a").Secret || l.Cut("light.b").Secret {
		t.Fatalf("reason %q, text %+v, light %+v", reason, l.Cut("input_text.a"), l.Cut("light.b"))
	}
	read(t, l, map[string]Seen{"input_text.a": {EntryID: "e-a", Modified: "1"}, "light.b": {EntryID: "e-b", Modified: "1"}}, t1, true)
	if c := l.Cut("input_text.a"); c.Secret || !c.Unveiled.Equal(t1) {
		t.Errorf("text %+v, want unveiled at %v", c, t1)
	}
	if c := l.Cut("light.b"); !c.Unveiled.IsZero() {
		t.Errorf("light %+v, want no cut", c)
	}
	if err := os.WriteFile(path, []byte(held("4")), 0o600); err != nil {
		t.Fatal(err)
	}
	if l, reason = open(t, path, t2); reason == "" || l.Cut("input_text.a").Lost.IsZero() {
		t.Errorf("a record of version 4: reason %q, %+v; want it set aside", reason, l.Cut("input_text.a"))
	}
}

// A renamed text takes what may be a password with it: its rows move under
// the new id, and so does the time from which they may be read (ADR 0049).
func TestARenamedTextKeepsWhenItBecameReadable(t *testing.T) {
	t.Parallel()
	l, _ := open(t, filepath.Join(t.TempDir(), "lineage.json"), t0)
	read(t, l, map[string]Seen{"text.a": {EntryID: "e-a", Modified: "1", Secret: true}, "text.b": {EntryID: "e-b", Modified: "1"}}, t0, true)
	read(t, l, map[string]Seen{"text.a": {EntryID: "e-a", Modified: "2"}, "text.b": {EntryID: "e-b", Modified: "1"}}, t1, true)
	if err := l.Renamed("text.a", "text.b", t2); err != nil {
		t.Fatal(err)
	}
	if c := l.Cut("text.b"); !c.Unveiled.Equal(t1) {
		t.Errorf("text.b %+v, want unveiled at %v", c, t1)
	}
}

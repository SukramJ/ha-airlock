// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// lineageEntry is what the record holds of an id.
type lineageEntry struct {
	FirstObserved time.Time `json:"first_observed"`
	Registered    bool      `json:"registered"`
	Removed       time.Time `json:"removed"`
	EntryModified string    `json:"entry_modified"`
	Unheard       time.Time `json:"unheard"`
	Unveiled      time.Time `json:"unveiled"`
}

// lineageOf reads the record of entity ids from the data directory.
func (r *running) lineageOf(t *testing.T) (entries map[string]lineageEntry, lost time.Time) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(r.dataDir, "entity-lineage.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Lost    time.Time               `json:"lost"`
		Entries map[string]lineageEntry `json:"entries"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	return f.Entries, f.Lost
}

// A removal made while no server listened, which fired no event a server
// heard, is recorded by the first read of the next server, as of that
// read. The control: the entity that stayed is not removed.
func TestServedRemovalWhileStoppedIsRecordedAtTheNextPass(t *testing.T) {
	t.Parallel()
	a, b := lamp{id: "light.a", entry: "e-a"}, lamp{id: "light.b", entry: "e-b"}
	first := startWatched(t, kitchen, nil, a, b)
	first.waitWatch(t, "watching", func(w watchState) bool { return w.State == "watching" })
	seen, _ := first.lineageOf(t)
	if !seen["light.a"].Registered || !seen["light.a"].Removed.IsZero() || seen["light.a"].FirstObserved.IsZero() {
		t.Fatalf("first server: %+v", seen)
	}
	first.stop()

	first.put(registryOf(kitchen, b))
	second := launch(t, launchSpec{home: first.home, dataDir: first.dataDir})
	second.waitWatch(t, "watching", func(w watchState) bool { return w.State == "watching" })
	got, _ := second.lineageOf(t)
	if got["light.a"].Registered || got["light.a"].Removed.IsZero() {
		t.Errorf("the removal while stopped is not recorded: %+v", got["light.a"])
	}
	if !got["light.a"].FirstObserved.Equal(seen["light.a"].FirstObserved) {
		t.Errorf("first observed moved: %v, then %v", seen["light.a"].FirstObserved, got["light.a"].FirstObserved)
	}
	if !got["light.b"].Registered || !got["light.b"].Removed.IsZero() {
		t.Errorf("the entity that stayed: %+v", got["light.b"])
	}
}

// An entity removed and created again under its id before a read is read
// as one never removed: the same id, the same registry entry
// (helpers/entity_registry.py:1689-1703 @4bd327bcfb7). The event that
// named the removal is what records it; a rename records the id it left.
// The control: an update that names no old id records nothing.
func TestServedRemovalNamedByAnEventIsRecordedThoughTheReadFindsTheIDAgain(t *testing.T) {
	t.Parallel()
	r := startWatched(t, kitchen, nil, lamp{id: "light.a", entry: "e-a"}, lamp{id: "light.b", entry: "e-b"})
	r.waitWatch(t, "watching", func(w watchState) bool { return w.State == "watching" })

	r.fire(t, entityRegistryEv, `{"action":"update","entity_id":"light.b","changes":{"name":null}}`)
	if got, _ := r.lineageOf(t); !got["light.b"].Removed.IsZero() {
		t.Fatalf("an update without an old id recorded a removal: %+v", got["light.b"])
	}

	r.fire(t, entityRegistryEv, `{"action":"remove","entity_id":"light.a"}`)
	r.fire(t, entityRegistryEv, `{"action":"update","entity_id":"light.c","old_entity_id":"light.b","changes":{"entity_id":"light.b"}}`)
	got, _ := r.lineageOf(t)
	if got["light.a"].Removed.IsZero() || !got["light.a"].Registered {
		t.Errorf("light.a, removed and back: %+v", got["light.a"])
	}
	if got["light.b"].Removed.IsZero() {
		t.Errorf("light.b, renamed away and back: %+v", got["light.b"])
	}
}

// An entity a read found opened and no administrator acknowledged never
// enters the baseline; its removal is recorded all the same.
func TestServedRemovalOfAPendingEntityIsRecorded(t *testing.T) {
	t.Parallel()
	a := lamp{id: "light.a", entry: "e-a"}
	r := startWatched(t, kitchen, []string{kitchenOn}, a)
	r.put(registryOf(kitchen, a, lamp{id: "light.new", entry: "e-new", area: "kitchen"}))
	r.fire(t, "area_registry_updated", `{"action":"update","area_id":"kitchen"}`)
	if got := r.opened(t); len(got.Items) != 1 || got.Items[0].EntityID != "light.new" {
		t.Fatalf("light.new is not pending: %+v", got)
	}

	// An event that names no removal: the read alone finds it gone.
	r.put(registryOf(kitchen, a))
	r.fire(t, "area_registry_updated", `{"action":"update","area_id":"kitchen"}`)
	if got, _ := r.lineageOf(t); got["light.new"].Removed.IsZero() || got["light.new"].Registered {
		t.Errorf("the pending entity's removal is not recorded: %+v", got["light.new"])
	}
}

// The record is begun once, and that is recorded with the reason; one
// that cannot be read is set aside, and the record begun in its place says
// since when nothing is known.
func TestServedLineageBegunIsRecordedAndAnUnreadableOneIsLost(t *testing.T) {
	t.Parallel()
	first := startWatched(t, kitchen, nil, lamp{id: "light.a", entry: "e-a"})
	begun := first.auditEvents(t, "entity_lineage")
	if len(begun) != 1 || !strings.Contains(string(begun[0]["result"]), "no record was kept") {
		t.Fatalf("first start recorded %v", begun)
	}
	first.stop()

	second := launch(t, launchSpec{home: first.home, dataDir: first.dataDir})
	if n := len(second.auditEvents(t, "entity_lineage")); n != 1 {
		t.Fatalf("a readable record was begun again: %d records", n)
	}
	if _, lost := second.lineageOf(t); !lost.IsZero() {
		t.Fatalf("a readable record is lost since %v", lost)
	}
	second.stop()

	path := filepath.Join(first.dataDir, "entity-lineage.json")
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	third := launch(t, launchSpec{home: first.home, dataDir: first.dataDir})
	begun = third.auditEvents(t, "entity_lineage")
	if len(begun) != 2 || !strings.Contains(string(begun[1]["result"]), "the record could not be read") {
		t.Fatalf("the unreadable record recorded %v", begun)
	}
	if _, lost := third.lineageOf(t); lost.IsZero() {
		t.Error("the record begun in place of an unreadable one is not lost")
	}
	if kept, err := os.ReadFile(path + ".unreadable"); err != nil || string(kept) != "{" {
		t.Errorf("the unreadable record was not kept: %q, %v", kept, err)
	}
	third.stop()

	// A start killed between setting it aside and writing the next leaves
	// no record: the one after it begins one that is lost, too.
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	fourth := launch(t, launchSpec{home: first.home, dataDir: first.dataDir})
	begun = fourth.auditEvents(t, "entity_lineage")
	if len(begun) != 3 || !strings.Contains(string(begun[2]["result"]), "wrote no other") {
		t.Fatalf("the record set aside without a successor recorded %v", begun)
	}
	if _, lost := fourth.lineageOf(t); lost.IsZero() {
		t.Error("the record begun after it is not lost")
	}
}

// Without the App's slug nothing is compared, but the read still records
// the lineage: a removal it finds is recorded all the same.
func TestServedRemovalIsRecordedWithoutTheAppsSlug(t *testing.T) {
	t.Parallel()
	a, b := lamp{id: "light.a", entry: "e-a"}, lamp{id: "light.b", entry: "e-b"}
	r := launch(t, launchSpec{prepare: func(r *running) {
		r.home.NoAppSlug = true
		r.home.CoreResults = registryOf(kitchen, a, b)
	}})
	r.waitWatch(t, "unreadable", func(w watchState) bool { return w.State == "unreadable" })
	if got, _ := r.lineageOf(t); !got["light.a"].Registered {
		t.Fatalf("the read recorded nothing: %+v", got)
	}
	r.put(registryOf(kitchen, b))
	r.fire(t, "area_registry_updated", `{"action":"update","area_id":"kitchen"}`)
	if got, _ := r.lineageOf(t); got["light.a"].Removed.IsZero() {
		t.Errorf("the removal is not recorded: %+v", got["light.a"])
	}
}

// An entity removed and created again under another registry entry while
// no server listened is recorded by the next read: the entry is another.
// Created again under the same entry it is not: Core gives the entry back
// with its id (helpers/entity_registry.py:1689-1703 @4bd327bcfb7), the
// limit ADR 0036 states.
func TestServedAnotherRegistryEntryWhileStoppedIsRecordedAsARemoval(t *testing.T) {
	t.Parallel()
	first := startWatched(t, kitchen, nil, lamp{id: "light.a", entry: "e-a"}, lamp{id: "light.b", entry: "e-b"})
	first.waitWatch(t, "watching", func(w watchState) bool { return w.State == "watching" })
	first.stop()

	first.put(registryOf(kitchen, lamp{id: "light.a", entry: "e-a2"}, lamp{id: "light.b", entry: "e-b"}))
	second := launch(t, launchSpec{home: first.home, dataDir: first.dataDir})
	second.waitWatch(t, "watching", func(w watchState) bool { return w.State == "watching" })
	got, _ := second.lineageOf(t)
	if got["light.a"].Removed.IsZero() || !got["light.a"].Registered {
		t.Errorf("another entry: %+v", got["light.a"])
	}
	if !got["light.b"].Removed.IsZero() {
		t.Errorf("the same entry: %+v", got["light.b"])
	}
}

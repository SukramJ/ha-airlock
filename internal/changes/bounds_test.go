// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package changes_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/changes"
)

// numbered is a change of one automation from its n-th state to the next.
func numbered(key string, n int) changes.Change {
	c := automation(key)
	c.Before = json.RawMessage(fmt.Sprintf(`{"alias":"%d"}`, n))
	c.After = json.RawMessage(fmt.Sprintf(`{"alias":"%d"}`, n+1))
	return c
}

func mustRecord(t *testing.T, j *changes.Journal, c changes.Change) changes.Change {
	t.Helper()
	made, err := j.Record(context.Background(), c)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

func fillWith(t *testing.T, j *changes.Journal, name string, n int) {
	t.Helper()
	for i := range n {
		mustRecord(t, j, update(fmt.Sprintf("%s_%d", name, i)))
	}
}

func fillDeletions(t *testing.T, j *changes.Journal, n int) {
	t.Helper()
	for i := range n {
		c := update(fmt.Sprintf("filler_%d", i))
		c.After = nil
		mustRecord(t, j, c)
	}
}

// A journal of one object that changes all the time stays bounded, and
// holds of it the change that stands, the ones before it in a row, so that
// each can be undone after the one that came later, and its first: with
// every kept one undone, the object is still known to be ha-airlock's.
func TestAnObjectChangedAllTheTimeKeepsItsNewestChangesInARow(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "changes.json")
	j := open(t, path)
	const n = changes.Keep + 20
	made := make([]changes.Change, n)
	for i := range n {
		made[i] = mustRecord(t, j, numbered("evening", i))
	}
	if got := len(j.List()); got > changes.Keep {
		t.Fatalf("%d changes of one automation: the journal holds %d, want at most %d", n, got, changes.Keep)
	}
	fillWith(t, j, "other", changes.Keep)
	if !listed(j, made[0].ID) || !listed(j, made[n-1].ID) {
		t.Fatalf("the first is listed %t, the standing one %t", listed(j, made[0].ID), listed(j, made[n-1].ID))
	}
	for i := range n {
		want := i == 0 || i >= n-1-changes.KeepHistory
		if got := listed(j, made[i].ID); got != want {
			t.Fatalf("change %d of %d is listed %t, want %t", i, n, got, want)
		}
	}
	if got := len(open(t, path).List()); got > changes.Keep {
		t.Fatalf("on disk: %d changes", got)
	}
}

// What the newest work session changed does not use up what is kept of an
// object from before it: with the whole session undone, the change before it
// stands again.
func TestASessionLeavesTheObjectsHistoryBeforeIt(t *testing.T) {
	t.Parallel()
	j := open(t, filepath.Join(t.TempDir(), "changes.json"))
	mustRecord(t, j, numbered("evening", 0))
	before := mustRecord(t, j, numbered("evening", 1))
	for i := range 60 {
		c := numbered("evening", 2+i)
		c.Session = "s1"
		mustRecord(t, j, c)
	}
	fillWith(t, j, "other", changes.Keep)
	if !listed(j, before.ID) {
		t.Fatal("the change before the session is gone")
	}
	of := 0
	for _, c := range j.List() {
		if c.Session == "s1" {
			of++
		}
	}
	if of != 60 {
		t.Fatalf("%d of the session's 60 changes are left", of)
	}
}

// A deletion takes none of the places of the other changes, so they do not
// push it out; deletions have places of their own, bounded too.
func TestADeletionIsNotPushedOutByOtherChanges(t *testing.T) {
	t.Parallel()
	gone := func(i int) changes.Change {
		c := update(fmt.Sprintf("gone_%03d", i))
		c.After = nil
		return c
	}
	j := open(t, filepath.Join(t.TempDir(), "changes.json"))
	deleted := mustRecord(t, j, gone(0))
	fillWith(t, j, "other", changes.Keep+1)
	if !listed(j, deleted.ID) {
		t.Fatal("later changes pushed a deletion out")
	}
	if got := len(j.List()); got != changes.Keep+1 {
		t.Fatalf("the journal holds %d changes, want %d and the deletion", got, changes.Keep)
	}
	for i := range changes.KeepDeletions {
		mustRecord(t, j, gone(i+1))
	}
	if listed(j, deleted.ID) {
		t.Fatal("deletions are not bounded")
	}
	if got := len(j.List()); got != changes.Keep+changes.KeepDeletions {
		t.Fatalf("the journal holds %d changes, want %d", got, changes.Keep+changes.KeepDeletions)
	}
	// One that was undone or failed has nothing left to take back.
	failed := mustRecord(t, j, gone(900))
	if err := j.Settle(context.Background(), failed.ID, "", "refused", nil); err != nil {
		t.Fatal(err)
	}
	fillWith(t, j, "more", changes.Keep)
	if listed(j, failed.ID) {
		t.Fatal("a deletion that was not made holds a deletion's place")
	}
}

// The journal says how many changes that were not taken back it let go, and
// when the last went; one undone before is none of them.
func TestTheJournalSaysWhatItLetGo(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "changes.json")
	j := open(t, path)
	undone := mustRecord(t, j, update("undone"))
	if err := j.MarkUndone(context.Background(), undone.ID, changes.Admin{ID: "admin"}, 0, nil); err != nil {
		t.Fatal(err)
	}
	fillWith(t, j, "other", changes.Keep)
	if listed(j, undone.ID) {
		t.Fatal("the undone change is still there")
	}
	if cut := changes.LetGo(j.List()); cut != nil {
		t.Fatalf("nothing that could be taken back went, and the journal says %+v", cut)
	}
	fillWith(t, j, "more", 3)
	last := mustRecord(t, j, update("last"))
	fillWith(t, j, "again", 1)
	at := j.List()[0].Time
	for name, list := range map[string][]changes.Change{"in memory": j.List(), "on disk": open(t, path).List()} {
		cut := changes.LetGo(list)
		if cut == nil || cut.Count != 5 || !cut.Last.Equal(at) {
			t.Fatalf("%s: %+v, want 5, the last at %s", name, cut, at)
		}
	}
	if last.Cut == nil || last.Cut.Count != 4 {
		t.Fatalf("Record returned %+v", last.Cut)
	}
}

// A journal written before these bounds loads whole and is cut to them by
// the next change.
func TestAJournalOfAnEarlierVersionLoadsAndIsBoundedByTheNextChange(t *testing.T) {
	t.Parallel()
	const n = 500
	old := make([]changes.Change, n)
	for i := range n {
		old[i] = numbered("evening", i)
		old[i].ID, old[i].Time = fmt.Sprintf("%032d", i), start
	}
	data, err := json.Marshal(old)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "changes.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	j := open(t, path)
	if got := len(j.List()); got != n {
		t.Fatalf("%d changes loaded, want %d", got, n)
	}
	mustRecord(t, j, update("next"))
	if got := len(j.List()); got != changes.Keep {
		t.Fatalf("%d changes after the next one, want %d", got, changes.Keep)
	}
	if !listed(j, old[n-1].ID) || !listed(j, old[0].ID) {
		t.Fatal("the standing change or the first is gone")
	}
	if cut := changes.LetGo(j.List()); cut == nil || cut.Count != n+1-changes.Keep {
		t.Fatalf("let go: %+v", cut)
	}
}

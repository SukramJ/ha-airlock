// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package changes_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/changes"
)

var start = time.Unix(1_800_000_000, 0).UTC()

func open(t *testing.T, path string) *changes.Journal {
	t.Helper()
	tick := 0
	j, err := changes.Open(path, func() time.Time {
		tick++
		return start.Add(time.Duration(tick) * time.Second)
	})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	return j
}

func update(object string) changes.Change {
	return changes.Change{
		Client: "https://client.test/metadata.json", Tool: "input_boolean_update", Kind: "input_boolean", Object: object,
		Before: json.RawMessage(`{"name":"Old"}`), After: json.RawMessage(`{"name":"New"}`),
	}
}

func TestRecordedChangeIsOnDiskWithBothStatesWhenRecordReturns(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "changes.json")
	recorded, err := open(t, path).Record(context.Background(), update("guest_mode"))
	if err != nil {
		t.Fatalf("record: %v", err)
	}
	if recorded.ID == "" || recorded.Time.IsZero() {
		t.Fatalf("recorded change has no id or time: %+v", recorded)
	}

	// A second journal over the same file sees what the first one wrote.
	got, ok := open(t, path).Get(recorded.ID)
	if !ok || string(got.Before) != `{"name":"Old"}` || string(got.After) != `{"name":"New"}` ||
		got.Kind != "input_boolean" || got.Object != "guest_mode" || !got.Time.Equal(recorded.Time) {
		t.Fatalf("after reopening: found = %t, %+v", ok, got)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("journal mode = %v, want 0600: it holds unredacted configuration", info.Mode().Perm())
	}
}

func TestChangeThatCannotBeWrittenIsNotRecorded(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "gone")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	j := open(t, filepath.Join(dir, "changes.json"))
	if _, err := j.Record(context.Background(), update("kept")); err != nil {
		t.Fatalf("record: %v", err)
	}
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}

	if _, err := j.Record(context.Background(), update("lost")); err == nil {
		t.Fatal("a change was recorded although the journal could not be written")
	}
	if got := j.List(); len(got) != 1 || got[0].Object != "kept" {
		t.Fatalf("journal after the failed record = %+v", got)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := j.Record(ctx, update("late")); !errors.Is(err, context.Canceled) {
		t.Fatalf("record with a cancelled context: %v", err)
	}
}

func TestChangeWithoutAnyStateIsRefused(t *testing.T) {
	t.Parallel()
	j := open(t, filepath.Join(t.TempDir(), "changes.json"))
	c := update("nothing")
	c.Before, c.After = nil, nil
	if _, err := j.Record(context.Background(), c); !errors.Is(err, changes.ErrEmpty) {
		t.Fatalf("err = %v, want ErrEmpty", err)
	}
	// A creation has no state before, a deletion none after.
	creation := update("created")
	creation.Before = nil
	deletion := update("deleted")
	deletion.After = nil
	for _, c := range []changes.Change{creation, deletion} {
		if _, err := j.Record(context.Background(), c); err != nil {
			t.Fatalf("record %s: %v", c.Object, err)
		}
	}
}

func TestJournalKeepsTheNewestChangesNewestFirst(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "changes.json")
	j := open(t, path)
	for i := range changes.Keep + 3 {
		if _, err := j.Record(context.Background(), update(fmt.Sprintf("helper_%03d", i))); err != nil {
			t.Fatalf("record %d: %v", i, err)
		}
	}
	for name, list := range map[string][]changes.Change{"in memory": j.List(), "on disk": open(t, path).List()} {
		if len(list) != changes.Keep {
			t.Fatalf("%s: %d changes, want %d", name, len(list), changes.Keep)
		}
		if first, last := list[0].Object, list[len(list)-1].Object; first != fmt.Sprintf("helper_%03d", changes.Keep+2) || last != "helper_003" {
			t.Fatalf("%s: newest %s, oldest %s", name, first, last)
		}
	}
}

func TestUndoIsNotedOnceAndSurvivesReopening(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "changes.json")
	j := open(t, path)
	recorded, err := j.Record(context.Background(), update("guest_mode"))
	if err != nil {
		t.Fatal(err)
	}

	if err := j.MarkUndone(context.Background(), "no-such-id", changes.Admin{ID: "admin"}, 0, nil); !errors.Is(err, changes.ErrUnknown) {
		t.Fatalf("unknown id: %v", err)
	}
	if err := j.MarkUndone(context.Background(), recorded.ID, changes.Admin{ID: "admin-user-id"}, 0, nil); err != nil {
		t.Fatalf("mark undone: %v", err)
	}
	if err := j.MarkUndone(context.Background(), recorded.ID, changes.Admin{ID: "someone-else"}, 0, nil); !errors.Is(err, changes.ErrUndone) {
		t.Fatalf("second undo: %v", err)
	}
	got, ok := open(t, path).Get(recorded.ID)
	if !ok || got.Undone == nil || got.Undone.By != "admin-user-id" || got.Undone.Time.IsZero() {
		t.Fatalf("after reopening: %+v", got)
	}
}

func TestWhatTheJournalHandsOutCannotChangeWhatItHolds(t *testing.T) {
	t.Parallel()
	j := open(t, filepath.Join(t.TempDir(), "changes.json"))
	given := update("guest_mode")
	recorded, err := j.Record(context.Background(), given)
	if err != nil {
		t.Fatal(err)
	}
	given.Before[2] = 'X'
	recorded.After[2] = 'X'
	j.List()[0].Before[3] = 'X'

	got, _ := j.Get(recorded.ID)
	if string(got.Before) != `{"name":"Old"}` || string(got.After) != `{"name":"New"}` {
		t.Fatalf("the journal's states were changed from outside: %s / %s", got.Before, got.After)
	}
}

func TestJournalThatCannotBeReadIsAnErrorNotAnEmptyJournal(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "changes.json")
	if err := os.WriteFile(path, []byte(`[{"id":`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := changes.Open(path, time.Now); err == nil {
		t.Fatal("a torn journal was opened as if it were empty")
	}
}

func TestHashIsOfTheJSONValueNotOfItsSpelling(t *testing.T) {
	t.Parallel()
	hash := func(s string) string {
		t.Helper()
		h, err := changes.Hash(json.RawMessage(s))
		if err != nil {
			t.Fatalf("hash %s: %v", s, err)
		}
		return h
	}
	if hash(`{"a":1,"b":[true,null]}`) != hash(` { "b" : [ true , null ], "a" : 1 } `) {
		t.Fatal("key order or spacing changed the hash")
	}
	for _, other := range []string{`{"a":1.0,"b":[true,null]}`, `{"a":1,"b":[null,true]}`, `{"a":"1","b":[true,null]}`, `{"a":1}`} {
		if hash(other) == hash(`{"a":1,"b":[true,null]}`) {
			t.Errorf("%s has the hash of a different value", other)
		}
	}
	if hash("") != changes.Absent || hash("  ") != changes.Absent || hash("null") == changes.Absent {
		t.Fatal("an absent state and the value null are not told apart")
	}
	for _, bad := range []string{`{"a":`, `{} {}`} {
		if _, err := changes.Hash(json.RawMessage(bad)); err == nil {
			t.Errorf("%s was hashed", bad)
		}
	}
}

// How a write ended is noted on its change: a creation learns the object's
// identifier, a failed write says why.
func TestSettleNotesTheObjectOrTheFailure(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "changes.json")
	j := open(t, path)
	creation := update("")
	creation.Before = nil
	created, err := j.Record(context.Background(), creation)
	if err != nil {
		t.Fatal(err)
	}
	failed, err := j.Record(context.Background(), update("input_boolean.guest"))
	if err != nil {
		t.Fatal(err)
	}

	if err := j.Settle(context.Background(), created.ID, "input_boolean.new", "", json.RawMessage(`{"name":"New","step":1}`)); err != nil {
		t.Fatalf("settle: %v", err)
	}
	if err := j.Settle(context.Background(), failed.ID, "", "home assistant refused", nil); err != nil {
		t.Fatalf("settle: %v", err)
	}
	if err := j.Settle(context.Background(), "no-such-id", "x", "", nil); !errors.Is(err, changes.ErrUnknown) {
		t.Fatalf("unknown id: %v", err)
	}

	reopened := open(t, path)
	if got, _ := reopened.Get(created.ID); got.Object != "input_boolean.new" || got.Failed != "" {
		t.Fatalf("creation after settling: %+v", got)
	}
	if got, _ := reopened.Get(created.ID); string(got.Left) != `{"name":"New","step":1}` || string(got.Held()) != string(got.Left) {
		t.Fatalf("state read back after the creation: %+v", got)
	}
	if got, _ := reopened.Get(failed.ID); got.Left != nil || string(got.Held()) != string(got.After) {
		t.Fatalf("state of the failed change: %+v", got)
	}
	if got, _ := reopened.Get(failed.ID); got.Object != "input_boolean.guest" || got.Failed != "home assistant refused" {
		t.Fatalf("failed change after settling: %+v", got)
	}
}

// A key recorded with the change and a write noted as unconfirmed are on
// disk, and an unconfirmed change is not a failed one.
func TestKeyAndUnconfirmedAreKeptOnDisk(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "changes.json")
	j := open(t, path)
	creation := update("")
	creation.Before, creation.Key = nil, "evening"
	created, err := j.Record(context.Background(), creation)
	if err != nil {
		t.Fatal(err)
	}
	if err := j.Unconfirm(context.Background(), created.ID, "no entity yet", ""); err != nil {
		t.Fatalf("unconfirm: %v", err)
	}
	if err := j.Unconfirm(context.Background(), "no-such-id", "x", ""); !errors.Is(err, changes.ErrUnknown) {
		t.Fatalf("unknown id: %v", err)
	}
	got, _ := open(t, path).Get(created.ID)
	if got.Key != "evening" || got.Unconfirmed != "no entity yet" || got.Failed != "" {
		t.Fatalf("after reopening: %+v", got)
	}
}

func automation(key string) changes.Change {
	return changes.Change{
		Client: "https://client.test/metadata.json", Tool: "automation_update", Kind: "automation",
		Object: "automation." + key, Key: key, Acts: true,
		Before: json.RawMessage(`{"alias":"Old"}`), After: json.RawMessage(`{"alias":"New"}`),
	}
}

func listed(j *changes.Journal, id string) bool {
	list := j.List()
	for i := range list {
		if list[i].ID == id {
			return true
		}
	}
	return false
}

func TestStandingChangeThatActsOutlivesTheRingUntilItNoLongerStands(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "changes.json")
	j := open(t, path)
	standing, err := j.Record(ctx, automation("evening"))
	if err != nil {
		t.Fatal(err)
	}
	// Control: a change of a helper recorded at the same time is cut.
	helper, err := j.Record(ctx, update("guest_mode"))
	if err != nil {
		t.Fatal(err)
	}
	for i := range changes.Keep {
		if _, err := j.Record(ctx, update(fmt.Sprintf("other_%d", i))); err != nil {
			t.Fatal(err)
		}
	}
	if !listed(j, standing.ID) {
		t.Fatal("a standing change that acts was cut after Keep later changes")
	}
	if listed(j, helper.ID) {
		t.Fatal("control: a helper's change was not cut after Keep later changes")
	}
	if n := len(j.List()); n != changes.Keep {
		t.Fatalf("the journal holds %d changes, want Keep: %d", n, changes.Keep)
	}
	if !listed(open(t, path), standing.ID) {
		t.Fatal("the standing change is not on disk")
	}

	// A newer change of the object does not release the older: an undo of
	// the newer makes the older stand again.
	newer, err := j.Record(ctx, automation("evening"))
	if err != nil {
		t.Fatal(err)
	}
	for i := range changes.Keep {
		if _, err := j.Record(ctx, update(fmt.Sprintf("next_%d", i))); err != nil {
			t.Fatal(err)
		}
	}
	if !listed(j, standing.ID) || !listed(j, newer.ID) {
		t.Fatal("a made change that acts and was not undone was cut while a newer one of its object stands")
	}

	// Once undone, a change is cut like any other.
	for _, id := range []string{newer.ID, standing.ID} {
		if err := j.MarkUndone(ctx, id, changes.Admin{ID: "admin"}, 0, nil); err != nil {
			t.Fatal(err)
		}
	}
	for i := range changes.Keep {
		if _, err := j.Record(ctx, update(fmt.Sprintf("more_%d", i))); err != nil {
			t.Fatal(err)
		}
	}
	if listed(j, newer.ID) || listed(j, standing.ID) {
		t.Fatal("an undone change that acts was not cut")
	}
}

// A change Record returns is in the journal, also where every older one
// is kept because it acts and stands: the write that follows must be
// undoable.
func TestRecordKeepsTheChangeItRecordsWhenNothingElseCanBeCut(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	j := open(t, filepath.Join(t.TempDir(), "changes.json"))
	for i := range changes.Keep {
		if _, err := j.Record(ctx, automation(fmt.Sprintf("a%d", i))); err != nil {
			t.Fatal(err)
		}
	}
	recorded, err := j.Record(ctx, update("guest_mode"))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := j.Get(recorded.ID); !ok {
		t.Fatal("Record returned a change the journal does not hold")
	}
}

func TestStandingIsTheNewestMadeChangeOfEachObject(t *testing.T) {
	t.Parallel()
	acts := func(c *changes.Change) bool { return c.Kind == "automation" }
	at := func(c changes.Change, id string) changes.Change { c.ID = id; return c }
	failed := at(automation("a"), "3")
	failed.Failed = "refused"
	undone := at(automation("b"), "5")
	undone.Undone = &changes.Undo{By: "admin"}
	list := []changes.Change{
		at(automation("a"), "1"), at(automation("a"), "2"), failed,
		at(automation("b"), "4"), undone,
		at(update("guest_mode"), "6"),
	}
	standing := changes.Standing(list, acts)
	got := make([]string, 0, len(standing))
	for i := range standing {
		got = append(got, standing[i].ID)
	}
	if fmt.Sprint(got) != "[2 4]" {
		t.Fatalf("standing = %v, want [2 4]: the newest made change of a, the change before b's undone one", got)
	}
}

// creation and deletion are a creation and a deletion of one automation
// under its key.
func creation(key string) changes.Change {
	return changes.Change{
		Client: "https://client.test/metadata.json", Tool: "automation_create", Kind: "automation", Key: key, Acts: true,
		After: json.RawMessage(`{"alias":"Evening"}`),
	}
}

func deletion(key string) changes.Change {
	return changes.Change{
		Client: "https://client.test/metadata.json", Tool: "automation_delete", Kind: "automation", Key: key, Acts: true,
		Object: "automation.evening", Before: json.RawMessage(`{"alias":"Evening"}`), Attached: json.RawMessage(`{"labels":[]}`),
	}
}

func TestCutLetsAnObjectsChangesGoWithItsDeletion(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	fill := func(t *testing.T, j *changes.Journal, n int) {
		t.Helper()
		for i := range n {
			if _, err := j.Record(ctx, update(fmt.Sprintf("other_%d", i))); err != nil {
				t.Fatal(err)
			}
		}
	}
	record := func(t *testing.T, j *changes.Journal, c changes.Change) changes.Change {
		t.Helper()
		recorded, err := j.Record(ctx, c)
		if err != nil {
			t.Fatal(err)
		}
		return recorded
	}

	t.Run("a deletion that leaves takes the creation with it", func(t *testing.T) {
		t.Parallel()
		j := open(t, filepath.Join(t.TempDir(), "changes.json"))
		created, deleted := record(t, j, creation("k1")), record(t, j, deletion("k1"))
		if got, ok := j.Get(deleted.ID); !ok || string(got.Attached) != `{"labels":[]}` {
			t.Fatalf("the deletion's Attached is not on record: %+v", got)
		}
		fillDeletions(t, j, changes.KeepDeletions)
		if listed(j, created.ID) || listed(j, deleted.ID) {
			t.Fatal("a creation and its deletion outlived the ring")
		}
	})
	t.Run("an undone deletion leaves the creation standing", func(t *testing.T) {
		t.Parallel()
		j := open(t, filepath.Join(t.TempDir(), "changes.json"))
		created, deleted := record(t, j, creation("k2")), record(t, j, deletion("k2"))
		if err := j.MarkUndone(ctx, deleted.ID, changes.Admin{ID: "admin"}, 0, nil); err != nil {
			t.Fatal(err)
		}
		fill(t, j, changes.Keep)
		if !listed(j, created.ID) || listed(j, deleted.ID) {
			t.Fatal("the creation went with an undone deletion, or the undone deletion stayed")
		}
	})
	t.Run("while the deletion is in the ring the creation stays", func(t *testing.T) {
		t.Parallel()
		j := open(t, filepath.Join(t.TempDir(), "changes.json"))
		created := record(t, j, creation("k3"))
		fill(t, j, changes.Keep-1)
		deleted := record(t, j, deletion("k3"))
		fill(t, j, 1)
		if !listed(j, created.ID) || !listed(j, deleted.ID) {
			t.Fatal("the creation or its deletion went while the deletion can still be undone")
		}
	})
	t.Run("an unconfirmed deletion is kept with the creation", func(t *testing.T) {
		t.Parallel()
		j := open(t, filepath.Join(t.TempDir(), "changes.json"))
		created, deleted := record(t, j, creation("k5")), record(t, j, deletion("k5"))
		if err := j.Unconfirm(ctx, deleted.ID, "no answer", ""); err != nil {
			t.Fatal(err)
		}
		fill(t, j, changes.Keep)
		if !listed(j, created.ID) || !listed(j, deleted.ID) {
			t.Fatal("an unconfirmed deletion, which may not have landed, left the ring")
		}
	})
	t.Run("a deletion alone is not kept beyond the deletions' places", func(t *testing.T) {
		t.Parallel()
		j := open(t, filepath.Join(t.TempDir(), "changes.json"))
		deleted := record(t, j, deletion("k4"))
		fillDeletions(t, j, changes.KeepDeletions)
		if listed(j, deleted.ID) {
			t.Fatal("a deletion was pinned")
		}
	})
}

// Forgetting an object marks its standing change and every older made
// change of it, once; it is refused for a change that is not its object's
// standing change, so that the newest write of an object is never dropped
// behind an older one.
func TestForgetMarksTheObjectsMadeChangesOnceAndOnlyFromItsStandingChange(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "changes.json")
	j := open(t, path)
	record := func(c changes.Change) changes.Change {
		t.Helper()
		recorded, err := j.Record(ctx, c)
		if err != nil {
			t.Fatal(err)
		}
		if err := j.Settle(ctx, recorded.ID, recorded.Object, "", nil); err != nil {
			t.Fatal(err)
		}
		return recorded
	}
	first := record(automation("evening"))
	undone := record(automation("evening"))
	if err := j.MarkUndone(ctx, undone.ID, changes.Admin{ID: "admin"}, 0, nil); err != nil {
		t.Fatal(err)
	}
	failed := record(automation("evening"))
	if err := j.Settle(ctx, failed.ID, "", "refused", nil); err != nil {
		t.Fatal(err)
	}
	older := record(automation("evening"))
	other := record(automation("morning"))
	standing := record(automation("evening"))

	if _, err := j.Forget(ctx, "no-such-id", changes.Admin{ID: "admin"}, 0); !errors.Is(err, changes.ErrUnknown) {
		t.Fatalf("unknown id: %v", err)
	}
	for _, c := range []changes.Change{older, first, failed} {
		if _, err := j.Forget(ctx, c.ID, changes.Admin{ID: "admin"}, 0); !errors.Is(err, changes.ErrNotStanding) {
			t.Fatalf("change %s is not standing, but Forget answered %v", c.ID, err)
		}
	}
	if _, err := j.Forget(ctx, undone.ID, changes.Admin{ID: "admin"}, 0); !errors.Is(err, changes.ErrUndone) {
		t.Fatalf("undone change: %v", err)
	}

	got, err := j.Forget(ctx, standing.ID, changes.Admin{ID: "admin-user-id", Name: "Admin"}, 0)
	if err != nil {
		t.Fatalf("forget: %v", err)
	}
	if want := []string{standing.ID, older.ID, first.ID}; !slices.Equal(got, want) {
		t.Fatalf("forgotten = %v, want %v", got, want)
	}
	if _, err := j.Forget(ctx, standing.ID, changes.Admin{ID: "admin"}, 0); !errors.Is(err, changes.ErrForgotten) {
		t.Fatalf("second forget: %v", err)
	}

	reopened := open(t, path)
	for _, c := range []changes.Change{standing, older, first} {
		got, ok := reopened.Get(c.ID)
		if !ok || got.Forgotten == nil || got.Forgotten.By != "admin-user-id" || got.Forgotten.ByName != "Admin" || got.Forgotten.Time.IsZero() {
			t.Fatalf("after reopening, %s: %+v", c.ID, got)
		}
	}
	for _, c := range []changes.Change{undone, failed, other} {
		if got, _ := reopened.Get(c.ID); got.Forgotten != nil {
			t.Fatalf("change %s was forgotten with the object, but it was not made or is another object's", c.ID)
		}
	}
}

// A forgotten change does not stand and is cut like any other: forgetting
// is what ends an object's pin in the journal.
func TestForgottenChangeIsNotStandingAndIsCut(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	j := open(t, filepath.Join(t.TempDir(), "changes.json"))
	forgotten, err := j.Record(ctx, automation("evening"))
	if err != nil {
		t.Fatal(err)
	}
	kept, err := j.Record(ctx, automation("morning"))
	if err != nil {
		t.Fatal(err)
	}
	if err := j.Settle(ctx, forgotten.ID, forgotten.Object, "", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := j.Forget(ctx, forgotten.ID, changes.Admin{ID: "admin"}, 0); err != nil {
		t.Fatal(err)
	}
	list := j.List()
	slices.Reverse(list)
	standing := changes.Standing(list, func(c *changes.Change) bool { return c.Acts })
	if len(standing) != 1 || standing[0].ID != kept.ID {
		t.Fatalf("standing = %+v, want only %s", standing, kept.ID)
	}
	for i := range changes.Keep {
		if _, err := j.Record(ctx, update(fmt.Sprintf("next_%d", i))); err != nil {
			t.Fatal(err)
		}
	}
	if listed(j, forgotten.ID) {
		t.Fatal("a forgotten change was kept beyond Keep")
	}
	if !listed(j, kept.ID) {
		t.Fatal("control: the standing change of another object was cut")
	}
}

// A change whose write is still running, recorded and not yet settled, is
// not forgotten: Home Assistant may store it a moment later, and a
// forgotten object would then run unlisted and beyond undo.
func TestForgetRefusesAChangeWhoseWriteIsStillRunning(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	j := open(t, filepath.Join(t.TempDir(), "changes.json"))
	settled, err := j.Record(ctx, automation("morning"))
	if err != nil {
		t.Fatal(err)
	}
	unconfirmed, err := j.Record(ctx, automation("noon"))
	if err != nil {
		t.Fatal(err)
	}
	running, err := j.Record(ctx, automation("evening"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := j.Forget(ctx, running.ID, changes.Admin{ID: "admin"}, 0); !errors.Is(err, changes.ErrWriting) {
		t.Fatalf("a change whose write runs: %v, want ErrWriting", err)
	}
	if err := j.Settle(ctx, running.ID, "automation.evening", "", nil); err != nil {
		t.Fatal(err)
	}
	if err := j.Settle(ctx, settled.ID, "automation.morning", "", nil); err != nil {
		t.Fatal(err)
	}
	if err := j.Unconfirm(ctx, unconfirmed.ID, "no answer", ""); err != nil {
		t.Fatal(err)
	}
	for _, c := range []changes.Change{running, settled, unconfirmed} {
		if _, err := j.Forget(ctx, c.ID, changes.Admin{ID: "admin"}, 0); err != nil {
			t.Fatalf("control: change %s once settled: %v", c.ID, err)
		}
	}
}

// The journal keeps what an undo left, read back, across reopening; a
// journal written before it was kept opens, its undone entries without it.
func TestMarkUndoneKeepsWhatTheUndoLeft(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "changes.json")
	j := open(t, path)
	recorded, err := j.Record(context.Background(), update("guest_mode"))
	if err != nil {
		t.Fatal(err)
	}
	left := json.RawMessage(`{"state":"off","left":"by the undo"}`)
	if err := j.MarkUndone(context.Background(), recorded.ID, changes.Admin{ID: "admin"}, 7, left); err != nil {
		t.Fatalf("mark undone: %v", err)
	}
	left[2] = 'X' // the journal holds its own copy
	got, ok := open(t, path).Get(recorded.ID)
	if !ok || got.Undone == nil || string(got.Undone.Left) != `{"state":"off","left":"by the undo"}` || got.Undone.Intent != 7 {
		t.Fatalf("after reopening: %+v", got.Undone)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var list []map[string]any
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatal(err)
	}
	for _, c := range list {
		if undone, ok := c["undone"].(map[string]any); ok {
			delete(undone, "left")
		}
	}
	old, err := json.Marshal(list)
	if err != nil {
		t.Fatal(err)
	}
	oldPath := filepath.Join(t.TempDir(), "changes.json")
	if err := os.WriteFile(oldPath, old, 0o600); err != nil {
		t.Fatal(err)
	}
	got, ok = open(t, oldPath).Get(recorded.ID)
	if !ok || got.Undone == nil || len(got.Undone.Left) != 0 || got.Undone.By != "admin" {
		t.Fatalf("a journal of the old form: %+v", got.Undone)
	}
}

// The newest work session stays whole in the journal, whatever fills it,
// until another session made a change.
func TestTheNewestSessionsChangesAreNotCut(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	j := open(t, filepath.Join(t.TempDir(), "changes.json"))
	record := func(c changes.Change, session string) string {
		t.Helper()
		c.Session = session
		made, err := j.Record(ctx, c)
		if err != nil {
			t.Fatal(err)
		}
		return made.ID
	}
	fill := func(name string) {
		t.Helper()
		for i := range changes.Keep {
			record(update(fmt.Sprintf("%s_%d", name, i)), "")
		}
	}
	plain := record(update("plain"), "")
	first := record(creation("kept"), "s1")
	// Without the deletion the session's creation would seem to stand.
	gone := record(deletion("kept"), "")
	fill("other")
	if listed(j, plain) || !listed(j, first) || !listed(j, gone) {
		t.Fatalf("plain listed %t, the session's %t, its deletion %t", listed(j, plain), listed(j, first), listed(j, gone))
	}
	second := record(update("next"), "s2")
	// The deletion goes in its turn among the deletions, and the creation
	// with it.
	fillDeletions(t, j, changes.KeepDeletions)
	fill("more")
	if listed(j, first) || !listed(j, second) {
		t.Errorf("the older session's listed %t, the newer's %t", listed(j, first), listed(j, second))
	}
}

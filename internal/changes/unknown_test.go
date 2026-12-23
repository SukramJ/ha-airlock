// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package changes_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/changes"
)

// UnconfirmUnknown notes as unconfirmed exactly the changes whose intent
// the audit log closed as unknown and that may have been made: not one
// settled as failed, not one noted before (its reason is kept), not one
// undone or forgotten, not one without an intent, not one whose intent is
// not among those closed as unknown. The note is on disk, and a second
// call notes nothing.
func TestUnconfirmUnknownNotesOnlyAChangeThatMayHaveBeenMade(t *testing.T) {
	t.Parallel()
	undo := &changes.Undo{By: "admin", Intent: 9}
	seeded := []changes.Change{
		{ID: "made", Intent: 1},
		{ID: "failed", Intent: 2, Failed: "refused"},
		{ID: "unconfirmed", Intent: 3, Unconfirmed: "noted before"},
		{ID: "undone", Intent: 4, Undone: undo},
		{ID: "forgotten", Intent: 5, Forgotten: undo},
		{ID: "no intent"},
		{ID: "closed otherwise", Intent: 6},
	}
	for i := range seeded {
		c := &seeded[i]
		c.Tool, c.Kind, c.Object = "input_boolean_update", "input_boolean", c.ID
		c.Before, c.After = json.RawMessage(`{"name":"Old"}`), json.RawMessage(`{"name":"New"}`)
	}
	data, err := json.Marshal(seeded)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "changes.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	j := open(t, path)
	ctx := context.Background()

	noted, err := j.UnconfirmUnknown(ctx, []uint64{1, 2, 3, 4, 5, 0}, "stopped")
	if err != nil {
		t.Fatalf("unconfirm: %v", err)
	}
	if !slices.Equal(noted, []string{"made"}) {
		t.Fatalf("noted %v, want only the change that may have been made", noted)
	}
	want := map[string]string{"made": "stopped", "unconfirmed": "noted before"}
	for _, c := range open(t, path).List() {
		if c.Unconfirmed != want[c.ID] {
			t.Errorf("on disk, %s is unconfirmed %q, want %q", c.ID, c.Unconfirmed, want[c.ID])
		}
	}
	if c, _ := j.Get("failed"); c.Failed != "refused" {
		t.Errorf("the failed change: %+v", c)
	}

	again, err := j.UnconfirmUnknown(ctx, []uint64{1, 2, 3, 4, 5}, "stopped again")
	if err != nil || len(again) != 0 {
		t.Fatalf("second call noted %v, %v; want nothing", again, err)
	}
	if c, _ := j.Get("made"); c.Unconfirmed != "stopped" {
		t.Fatalf("the note was replaced: %+v", c)
	}
}

// ForgetIntents lets go of the numbers and of nothing else, on disk too:
// a number of the new log then notes no change of the old one.
func TestForgetIntentsLetsGoOfTheNumbersOnly(t *testing.T) {
	t.Parallel()
	undo := &changes.Undo{By: "admin", Intent: 9}
	seeded := []changes.Change{{ID: "made", Intent: 1}, {ID: "failed", Intent: 2, Failed: "refused"}, {ID: "undone", Intent: 3, Undone: undo}, {ID: "forgotten", Intent: 4, Forgotten: undo}}
	data, err := json.Marshal(seeded)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "changes.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := open(t, path).ForgetIntents(context.Background()); err != nil {
		t.Fatal(err)
	}
	j := open(t, path)
	if noted, err := j.UnconfirmUnknown(context.Background(), []uint64{1}, "another write"); err != nil || len(noted) != 0 {
		t.Errorf("noted %v, %v", noted, err)
	}
	for _, c := range j.List() {
		if c.Intent != 0 || (c.Undone != nil && c.Undone.Intent != 0) || (c.Forgotten != nil && c.Forgotten.Intent != 0) {
			t.Errorf("%s keeps a number: %+v", c.ID, c)
		}
		if (c.ID == "failed") != (c.Failed == "refused") || (c.ID == "undone") != (c.Undone != nil) || (c.ID == "forgotten") != (c.Forgotten != nil) {
			t.Errorf("%s lost what was noted: %+v", c.ID, c)
		}
	}
}

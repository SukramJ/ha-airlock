// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// hallEntry is the registry entry of the helper the tests below delete: one
// created as "Hall", renamed since, with labels and an area of its own.
const hallEntry = `{"entity_id":"input_boolean.hall","id":"reg-9","platform":"input_boolean","unique_id":"hall",` +
	`"name":"The hall","original_name":"Landing","labels":["night","measure"],"area_id":"hallway","device_id":null,"entity_category":null,"original_device_class":null,"capabilities":null,"icon":null,"aliases":[],` +
	`"categories":{},"device_class":null,"disabled_by":null,"hidden_by":null,"options":{}}`

// startHallServer starts the server with that helper stored and deletes it
// as an approved call would; it returns the deletion's id in the journal.
func startHallServer(t *testing.T) (r *running, change string) {
	t.Helper()
	r, accessToken := startHelperServer(t)
	r.home.Mu.Lock()
	r.home.Helpers["input_boolean"]["hall"] = `{"name":"Landing","icon":"mdi:lamp"}`
	r.home.CoreResults["config/entity_registry/list"] = "[" + hallEntry + "]"
	r.home.CoreResults["config/entity_registry/get_entries"] = `{"input_boolean.hall":` + hallEntry + `}`
	r.home.CoreResults["config/area_registry/list"] = `[{"area_id":"hallway","name":"Hallway","floor_id":null,"labels":[]}]`
	r.home.Mu.Unlock()
	k := keyed{tool: "input_boolean_delete", args: map[string]any{"entity_id": "input_boolean.hall"}}
	if text, isError := r.approvedCreation(t, accessToken, &k); isError {
		t.Fatalf("the deletion failed: %s", text)
	}
	made := r.changes(t)
	if len(made) != 1 || !made[0].Undoable || !made[0].Change.Deletion {
		t.Fatalf("the page offers no undo of the deletion: %+v", made)
	}
	return r, made[0].ID
}

func (r *running) helper(id string) string {
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	return r.home.Helpers["input_boolean"][id]
}

// A helper renamed since its creation is filed under the slug of its first
// name. The undo of its deletion files it under that id again, so that Home
// Assistant gives back what the owner's rules select by: entity id, labels
// and area. The helper has the name it had, and the server writes no
// registry entry.
func TestServedHelperDeletionIsUndoneWithWhatTheRulesSelectBy(t *testing.T) {
	t.Parallel()
	r, change := startHallServer(t)
	got := r.undo(t, change)
	if got.status != http.StatusOK || strings.Contains(got.body, "differs") {
		t.Fatalf("undo: status %d: %s", got.status, got.body)
	}
	if held := r.helper("hall"); held != `{"icon":"mdi:lamp","name":"Landing"}` {
		t.Errorf("the store holds %q", held)
	}
	e := r.home.Entry("input_boolean.hall")
	if e == nil || e["area_id"] != "hallway" || string(mustJSON(e["labels"])) != `["night","measure"]` || e["name"] != "The hall" {
		t.Errorf("the entry did not come back: %v", e)
	}
	if sent := r.sentCore("config/entity_registry/update"); len(sent) != 0 {
		t.Errorf("the entity registry was written: %v", sent)
	}
}

// What Home Assistant does not give back is named after the press.
func TestServedHelperUndoNamesWhatDidNotComeBack(t *testing.T) {
	t.Parallel()
	r, change := startHallServer(t)
	r.home.Mu.Lock()
	r.home.DropLabelsOnRestore = []string{"measure"}
	r.home.Mu.Unlock()
	if got := r.undo(t, change); got.status != http.StatusOK || !strings.Contains(got.body, `"differs":["labels"]`) {
		t.Errorf("undo: status %d: %s", got.status, got.body)
	}
}

// A helper that would come back under another entity id is not kept under
// it: here Home Assistant's kept entry names another id by now. The undo
// fails and the store holds nothing.
func TestServedHelperUndoKeepsNoHelperUnderAnotherEntityID(t *testing.T) {
	t.Parallel()
	r, change := startHallServer(t)
	var entry map[string]any
	if err := json.Unmarshal([]byte(hallEntry), &entry); err != nil {
		t.Fatal(err)
	}
	entry["entity_id"] = "input_boolean.elsewhere"
	r.home.KeepDeleted("input_boolean", "hall", entry)
	if got := r.undo(t, change); got.status == http.StatusOK {
		t.Errorf("undo: status %d: %s", got.status, got.body)
	}
	if held := r.helper("hall"); held != "" || r.home.Entry("input_boolean.elsewhere") != nil {
		t.Errorf("a helper stands under another entity id: %q", held)
	}
}

// A helper that cannot be given its name back is not left under its id for
// a name.
func TestServedHelperUndoLeavesNoHalfMadeHelper(t *testing.T) {
	t.Parallel()
	r, change := startHallServer(t)
	r.home.Mu.Lock()
	r.home.CoreFail = map[string]string{"input_boolean/update": "unknown_error"}
	r.home.Mu.Unlock()
	if got := r.undo(t, change); got.status == http.StatusOK {
		t.Errorf("undo: status %d: %s", got.status, got.body)
	}
	if held := r.helper("hall"); held != "" {
		t.Errorf("the store holds %q", held)
	}
}

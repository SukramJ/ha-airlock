// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/provision/provisiontest"
)

// keyed is a creation whose key the client chooses, as the read-back
// guards drive it: its tool and arguments, the platform and key Core files
// the entity under, the entity id a fresh entry gets, and how a test
// starts the server and reads the store.
type keyed struct {
	tool          string
	args          map[string]any
	platform, key string
	entity        string
	start         func(t *testing.T) (*running, string)
	held          func(h *provisiontest.Home) bool
}

func keyedCreations() []keyed {
	return []keyed{{
		tool: "script_create", args: map[string]any{"object_id": "night", "name": "Night", "sequence": []any{turnOn("light.allowed")}},
		platform: "script", key: "night", entity: "script.night",
		start: func(t *testing.T) (*running, string) {
			t.Helper()
			return startScriptServer(t, map[string]string{}, nil)
		},
		held: func(h *provisiontest.Home) bool { _, ok := h.Scripts["night"]; return ok },
	}, {
		tool: "input_boolean_create", args: map[string]any{"name": "Guests"},
		platform: "input_boolean", key: "guests", entity: "input_boolean.guests",
		start: startHelperServer,
		held:  func(h *provisiontest.Home) bool { _, ok := h.Helpers["input_boolean"]["guests"]; return ok },
	}}
}

// startHelperServer starts the server with an empty input_boolean store,
// read-everything, helpers opened with approval, and one client of profile
// local.
func startHelperServer(t *testing.T) (r *running, accessToken string) {
	t.Helper()
	r = startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.home.Mu.Lock()
	r.home.Helpers = map[string]map[string]string{"input_boolean": {}}
	r.home.CoreResults["config/entity_registry/list"] = "[]"
	r.home.Mu.Unlock()
	r.setRules(t, readEverything, opens("helper", everything))
	accessToken = r.authorize(t, "local")
	return r, accessToken
}

// approvedCreation asks for the creation, approves it on the page and
// asks again.
func (r *running) approvedCreation(t *testing.T, accessToken string, k *keyed) (text string, isError bool) {
	t.Helper()
	if text, _ := r.callToolWith(t, accessToken, k.tool, k.args); !strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("%s: before the approval: %s", k.tool, text)
	}
	waiting := r.approvals(t)
	if len(waiting) != 1 {
		t.Fatalf("%s: %d waiting", k.tool, len(waiting))
	}
	if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
		t.Fatalf("%s: approve: status %d: %s", k.tool, got.status, got.body)
	}
	return r.callToolWith(t, accessToken, k.tool, k.args)
}

// keptEntry is a deleted entry Core keeps under the key, with the given
// fields over a fresh one's.
func (k *keyed) keptEntry(fields map[string]any) map[string]any {
	e := map[string]any{
		"entity_id": k.entity, "id": "reg-old", "platform": k.platform, "unique_id": k.key, "labels": []any{},
		"area_id": nil, "name": nil, "icon": nil, "aliases": []any{nil}, "categories": map[string]any{},
		"device_class": nil, "disabled_by": nil, "hidden_by": nil, "options": map[string]any{},
	}
	for f, v := range fields {
		e[f] = v
	}
	return e
}

// A creation under a key whose deleted entry Core keeps gets that entry
// back: labels, area, entity id, device class and the rest, which the
// owner's rules select on and the approval never showed. The server reads
// the entry back after the write and, where any of it is not what a fresh
// entry holds, takes the creation back: the client gets an error, the store
// does not hold it, the journal holds it undone, the audit record says
// restored_entry and which fields, and Core keeps the entry as deleted
// again. The control: the same creation with no kept entry is made.
func TestServedCreationThatRestoresADeletedEntryIsTakenBack(t *testing.T) {
	t.Parallel()
	for _, k := range keyedCreations() {
		rows := map[string]struct {
			kept  map[string]any
			field string
		}{
			"labels and area": {map[string]any{"labels": []any{"airlock"}, "area_id": "kitchen"}, "labels"},
			"entity id":       {map[string]any{"entity_id": k.platform + ".renamed"}, "entity_id"},
			"device class":    {map[string]any{"device_class": "presence"}, "device_class"},
			"name":            {map[string]any{"name": "Old"}, "name"},
		}
		for name, row := range rows {
			t.Run(k.tool+"/"+name, func(t *testing.T) {
				t.Parallel()
				r, accessToken := k.start(t)
				r.home.KeepDeleted(k.platform, k.key, k.keptEntry(row.kept))

				text, isError := r.approvedCreation(t, accessToken, &k)
				if !isError || !strings.Contains(text, "deleted") {
					t.Fatalf("answer (isError = %t): %s", isError, text)
				}
				r.home.Mu.Lock()
				held := k.held(r.home)
				r.home.Mu.Unlock()
				if held {
					t.Fatal("the store still holds the creation")
				}
				if !r.home.Kept(k.platform, k.key) {
					t.Fatal("Core no longer keeps the entry as deleted")
				}
				journal := r.journal(t)
				if len(journal) != 1 || journal[0].Undone == nil || journal[0].Failed != "" || journal[0].Restored != "" {
					t.Fatalf("the journal holds %+v, want one change undone", journal)
				}
				decision, _, result := r.lastRecord(t, k.tool)
				if decision != "restored_entry" || !strings.Contains(result, row.field) || !strings.Contains(result, "taken back") ||
					strings.Contains(result, "NOT taken back") {
					t.Fatalf("the audit record: %s, %s", decision, result)
				}
				// The take-back is announced as a write of its own,
				// naming the change, and its outcome closes it.
				log := r.auditText(t)
				if !strings.Contains(log, `"event":"change_undone","client":`) ||
					strings.Count(log, `"arguments":{"change":"`+journal[0].ID+`"}`) != 1 ||
					strings.Count(log, `"event":"change_undone"`) != 2 {
					t.Fatalf("the take-back's records:\n%s", log)
				}
			})
		}
		t.Run(k.tool+"/control", func(t *testing.T) {
			t.Parallel()
			r, accessToken := k.start(t)
			if text, isError := r.approvedCreation(t, accessToken, &k); isError {
				t.Fatalf("a fresh creation failed: %s", text)
			}
			r.home.Mu.Lock()
			held := k.held(r.home)
			r.home.Mu.Unlock()
			if !held {
				t.Fatal("the store does not hold the creation")
			}
			if journal := r.journal(t); len(journal) != 1 || journal[0].Undone != nil {
				t.Fatalf("the journal holds %+v", journal)
			}
			if decision, _, _ := r.lastRecord(t, k.tool); decision == "restored_entry" {
				t.Fatal("a fresh creation was recorded as restored")
			}
		})
	}
}

// A restored entry that cannot be taken back stays on record as made and
// flagged: the journal says why, the page shows it and offers the undo,
// and the audit record says it was NOT taken back. The client still gets
// an error.
func TestServedRestoredCreationThatCannotBeTakenBackIsFlagged(t *testing.T) {
	t.Parallel()
	k := keyedCreations()[1]
	r, accessToken := k.start(t)
	r.home.KeepDeleted(k.platform, k.key, k.keptEntry(map[string]any{"labels": []any{"airlock"}}))
	r.home.Mu.Lock()
	r.home.CoreFail = map[string]string{"input_boolean/delete": "unknown_error"}
	r.home.Mu.Unlock()

	if text, isError := r.approvedCreation(t, accessToken, &k); !isError {
		t.Fatalf("answered as made: %s", text)
	}
	journal := r.journal(t)
	if len(journal) != 1 || journal[0].Undone != nil || journal[0].Restored == "" {
		t.Fatalf("the journal holds %+v, want one change flagged", journal)
	}
	made := r.changes(t)
	if len(made) != 1 || made[0].Restored == "" || !made[0].Undoable {
		t.Fatalf("the page: %+v", made)
	}
	if decision, _, result := r.lastRecord(t, k.tool); decision != "restored_entry" || !strings.Contains(result, "the take-back may have been made") {
		t.Fatalf("the audit record: %s, %s", decision, result)
	}
}

// A creation of an entity whose plan carries no read-back is refused
// before anything waits for the owner: the gate cannot tell what Home
// Assistant gives back, so it makes nothing.
func TestServedCreationWithoutAReadBackIsRefused(t *testing.T) {
	t.Parallel()
	unread := func(env *environment) {
		tools := catalog.All()
		for i := range tools {
			if tools[i].Name != "script_create" {
				continue
			}
			plan := tools[i].Plan
			tools[i].Plan = func(ctx context.Context, core catalog.Core, args json.RawMessage) (catalog.Change, error) {
				change, err := plan(ctx, core, args)
				change.Restored = nil
				return change, err
			}
		}
		env.tools = tools
	}
	r, accessToken := startScriptServer(t, map[string]string{}, unread)
	args := map[string]any{"object_id": "night", "name": "Night", "sequence": []any{turnOn("light.allowed")}}
	text, isError := r.callToolWith(t, accessToken, "script_create", args)
	if decision, _, _ := r.lastRecord(t, "script_create"); !isError || decision != "undeclared_change" {
		t.Fatalf("isError = %t, decision %q: %s", isError, decision, text)
	}
	if waiting := r.approvals(t); len(waiting) != 0 || len(r.scriptPosts()) != 0 {
		t.Fatalf("%d waiting, %d posts", len(waiting), len(r.scriptPosts()))
	}
}

// A helper Home Assistant created whose entity has not appeared is made,
// not failed: the journal keeps it unconfirmed under the id Home Assistant
// answered, and the page's undo deletes it by that id. The control: a
// create Home Assistant refuses is a change not made, which the page
// cannot undo.
func TestServedHelperCreatedWithoutItsEntityIsUndoneByItsID(t *testing.T) {
	t.Parallel()
	k := keyedCreations()[1]
	r, accessToken := k.start(t)
	r.home.Mu.Lock()
	r.home.NoConfigEntity = true
	r.home.Mu.Unlock()

	text, isError := r.approvedCreation(t, accessToken, &k)
	journal := r.journal(t)
	if isError || len(journal) != 1 || journal[0].Key != k.key || journal[0].Unconfirmed == "" || journal[0].Failed != "" ||
		!strings.Contains(text, `"written":"`+k.key+`"`) {
		t.Fatalf("answer (isError = %t): %s; the journal holds %+v", isError, text, journal)
	}
	made := r.changes(t)
	if len(made) != 1 || !made[0].Undoable {
		t.Fatalf("the page offers no undo: %+v", made)
	}
	if got := r.undo(t, made[0].ID); got.status != http.StatusOK {
		t.Fatalf("undo: status %d: %s", got.status, got.body)
	}
	r.home.Mu.Lock()
	held := k.held(r.home)
	r.home.Mu.Unlock()
	if held {
		t.Fatal("the undo did not delete the helper")
	}

	t.Run("refused", func(t *testing.T) {
		t.Parallel()
		r, accessToken := k.start(t)
		r.home.Mu.Lock()
		r.home.RefuseConfigPost = true
		r.home.Mu.Unlock()
		if _, isError := r.approvedCreation(t, accessToken, &k); !isError {
			t.Fatal("a refused create was answered as made")
		}
		if journal := r.journal(t); len(journal) != 1 || journal[0].Failed == "" {
			t.Fatalf("the journal holds %+v, want one failed change", journal)
		}
	})
}

// A helper create whose answer was lost may have been made: Home Assistant
// files the helper under the slug of its name, with a suffix where that is
// taken, and only the answer says which. The server looks for the helper
// the create added, by the ids held before it, and keeps the change made
// and unconfirmed under that id, so the page's undo deletes it and nothing
// else; it reads the entry back, and takes the creation back where Home
// Assistant gave it a deleted entry. The control: a lost answer to a create
// that stored nothing is a change not made.
func TestServedHelperCreationWhoseAnswerWasLostIsKeptByItsID(t *testing.T) {
	t.Parallel()
	k := keyedCreations()[1]
	lost := func(t *testing.T, held map[string]string, kept map[string]any, stores bool) (r *running, text string, isError bool) {
		t.Helper()
		r, accessToken := k.start(t)
		r.home.Mu.Lock()
		maps.Copy(r.home.Helpers["input_boolean"], held)
		r.home.DropHelperCreateAnswer = stores
		if !stores {
			r.home.CoreFail = map[string]string{"input_boolean/create": provisiontest.NoAnswer}
		}
		r.home.Mu.Unlock()
		if kept != nil {
			r.home.KeepDeleted(k.platform, k.key, k.keptEntry(kept))
		}
		text, isError = r.approvedCreation(t, accessToken, &k)
		return r, text, isError
	}
	stored := func(r *running) []string {
		r.home.Mu.Lock()
		defer r.home.Mu.Unlock()
		return slices.Sorted(maps.Keys(r.home.Helpers["input_boolean"]))
	}
	for name, row := range map[string]struct {
		held map[string]string
		key  string
		left []string
	}{
		"fresh":      {nil, "guests", nil},
		"name taken": {map[string]string{"guests": `{"name":"Guests"}`}, "guests_2", []string{"guests"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r, text, isError := lost(t, row.held, nil, true)
			journal := r.journal(t)
			if isError || len(journal) != 1 || journal[0].Key != row.key || journal[0].Unconfirmed == "" || journal[0].Failed != "" ||
				!strings.Contains(text, `"written":"`+row.key+`"`) {
				t.Fatalf("answer (isError = %t): %s; the journal holds %+v", isError, text, journal)
			}
			if got := r.undo(t, journal[0].ID); got.status != http.StatusOK {
				t.Fatalf("undo: status %d: %s", got.status, got.body)
			}
			if got := stored(r); !slices.Equal(got, row.left) {
				t.Fatalf("after the undo the store holds %v, want %v", got, row.left)
			}
		})
	}
	t.Run("restored", func(t *testing.T) {
		t.Parallel()
		r, text, isError := lost(t, nil, map[string]any{"labels": []any{"airlock"}}, true)
		if !isError || !strings.Contains(text, "deleted") {
			t.Fatalf("answer (isError = %t): %s", isError, text)
		}
		if got := stored(r); len(got) != 0 {
			t.Fatalf("the store holds %v", got)
		}
		if journal := r.journal(t); len(journal) != 1 || journal[0].Undone == nil {
			t.Fatalf("the journal holds %+v, want one change undone", journal)
		}
		// The creation's own answer was lost: its outcome is unknown,
		// though the take-back is done.
		if decision, _, result := r.lastRecord(t, k.tool); decision != "restored_entry" || !strings.Contains(result, "labels") ||
			!strings.HasPrefix(result, "unknown: ") {
			t.Fatalf("the audit record: %s, %s", decision, result)
		}
	})
	t.Run("control", func(t *testing.T) {
		t.Parallel()
		r, _, isError := lost(t, nil, nil, false)
		if !isError {
			t.Fatal("a create that stored nothing was answered as made")
		}
		if journal := r.journal(t); len(journal) != 1 || journal[0].Failed == "" || journal[0].Key != "" {
			t.Fatalf("the journal holds %+v, want one failed change", journal)
		}
	})
}

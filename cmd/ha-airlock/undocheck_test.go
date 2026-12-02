// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"net/http"
	"strings"
	"testing"
)

// oneChange returns the only change the page lists.
func (r *running) oneChange(t *testing.T) shownChange {
	t.Helper()
	list := r.changes(t)
	if len(list) != 1 {
		t.Fatalf("the page lists %d changes, want one: %+v", len(list), list)
	}
	return list[0]
}

// The list offers an undo only where the undo would find the object as
// the change left it, by the check the undo itself makes: an object edited
// in Home Assistant since is not offered and named changed, one Home
// Assistant no longer holds is not offered and named gone, and one that
// cannot be read is offered with that said, since the undo reads again.
// A refused undo is audited as a refusal and leaves the change offered as
// the check finds it.
func TestServedChangesOfferUndoOnlyWhereTheUndoWouldFindTheObjectAsLeft(t *testing.T) {
	t.Parallel()
	r, accessToken := writtenAutomation(t)
	if c := r.oneChange(t); !c.Undoable || c.Check != "as_left" {
		t.Fatalf("control: the change as left: %+v, want undoable and as_left", c)
	}

	held := r.storedAutomations()[automationKey]
	r.putAutomation(strings.Replace(held, `"alias":"Late"`, `"alias":"Edited"`, 1))
	if c := r.oneChange(t); c.Undoable || c.Check != "changed_since" {
		t.Fatalf("edited in Home Assistant: %+v, want not undoable and changed_since", c)
	}
	r.putAutomation(held)

	r.home.Mu.Lock()
	r.home.FailConfigGets = true
	r.home.Mu.Unlock()
	if c := r.oneChange(t); !c.Undoable || c.Check != "unchecked" || c.CheckDetail == "" {
		t.Fatalf("Home Assistant unreadable: %+v, want undoable, unchecked and why", c)
	}
	got := r.undo(t, r.oneChange(t).ID)
	r.home.Mu.Lock()
	r.home.FailConfigGets = false
	r.home.Mu.Unlock()
	if got.status != http.StatusConflict || !strings.Contains(got.body, "error.changes.unchecked") {
		t.Fatalf("undo while Home Assistant cannot be read: status %d: %s, want 409 unchecked", got.status, got.body)
	}

	r.home.Mu.Lock()
	delete(r.home.Automations, automationKey)
	r.home.Mu.Unlock()
	c := r.oneChange(t)
	if c.Undoable || c.Check != "gone" {
		t.Fatalf("no longer in Home Assistant: %+v, want not undoable and gone", c)
	}
	audited := strings.Count(r.auditText(t), `"change_not_undone"`)
	if got := r.undo(t, c.ID); got.status != http.StatusConflict || !strings.Contains(got.body, "error.changes.gone") {
		t.Fatalf("undo of a change whose object is gone: status %d: %s, want 409 gone", got.status, got.body)
	}
	text := r.auditText(t)
	if strings.Count(text, `"change_not_undone"`) != audited+1 || strings.Contains(text, `"change_undone"`) {
		t.Fatalf("a refused undo is not audited as a refusal:\n%s", text)
	}
	r.putAutomation(held)
	if c := r.oneChange(t); !c.Undoable || c.Check != "as_left" {
		t.Fatalf("the object back as left: %+v, want undoable again", c)
	}

	// A newer change of the object leaves the older one behind: the undo
	// of the older would undo the newer too, so only the newer is offered.
	if text, isError := r.writeServed(t, accessToken, "automation_update", map[string]any{"entity_id": "automation.evening", "name": "Later"}); isError {
		t.Fatalf("the second write failed: %s", text)
	}
	list := r.changes(t)
	if len(list) != 2 || !list[0].Undoable || list[0].Check != "as_left" || list[1].Undoable || list[1].Check != "changed_since" {
		t.Fatalf("an older change of an object changed again: %+v, want the newer offered and the older changed since", list)
	}
}

// Checking the page's open changes only reads.
func TestServedChangesCheckOnlyReads(t *testing.T) {
	t.Parallel()
	r, _ := writtenAutomation(t)
	r.onlyReads(t, "the change list", func() {
		if c := r.oneChange(t); c.Check != "as_left" {
			t.Fatalf("control: %+v, want as_left", c)
		}
	})
}

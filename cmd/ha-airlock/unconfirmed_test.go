// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/provision/provisiontest"
)

// creationKind is a kind of configuration whose creation the guards below
// drive through the running server: its tool, the arguments of a creation
// the rules allow, and how a test starts the server and reads the store.
type creationKind struct {
	tool  string
	args  map[string]any
	start func(t *testing.T, change func(*environment)) (*running, string)
	store func(h *provisiontest.Home) map[string]string
}

func creationKinds() []creationKind {
	return []creationKind{{
		tool: "scene_create",
		args: map[string]any{"name": "Night", "entities": map[string]any{"light.allowed": "on"}},
		start: func(t *testing.T, change func(*environment)) (*running, string) {
			t.Helper()
			return startSceneServer(t, map[string]string{}, change)
		},
		store: func(h *provisiontest.Home) map[string]string { return h.Scenes },
	}, {
		tool: "script_create",
		args: map[string]any{"object_id": "night", "name": "Night", "sequence": []any{turnOn("light.allowed")}},
		start: func(t *testing.T, change func(*environment)) (*running, string) {
			t.Helper()
			return startScriptServer(t, map[string]string{}, change)
		},
		store: func(h *provisiontest.Home) map[string]string { return h.Scripts },
	}, {
		tool: "automation_create",
		args: map[string]any{"name": "Night", "triggers": []any{lightOn("light.allowed")}, "actions": []any{turnOn("light.allowed")}},
		start: func(t *testing.T, change func(*environment)) (*running, string) {
			t.Helper()
			return startAutomationServer(t, map[string]string{}, change)
		},
		store: func(h *provisiontest.Home) map[string]string { return h.Automations },
	}}
}

// created approves a creation and repeats it, and returns the answer.
func (r *running) created(t *testing.T, accessToken string, k creationKind) (string, bool) {
	t.Helper()
	text, isError := r.callToolWith(t, accessToken, k.tool, k.args)
	waiting := r.waitingScenes(t)
	if isError || len(waiting) != 1 {
		t.Fatalf("call before the approval: isError = %t, %d waiting, %s", isError, len(waiting), text)
	}
	if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
		t.Fatalf("approve: status %d: %s", got.status, got.body)
	}
	return r.callToolWith(t, accessToken, k.tool, k.args)
}

func (r *running) stored(k creationKind) map[string]string {
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	return maps.Clone(k.store(r.home))
}

// A creation Home Assistant accepted, whose entity never appears, is made:
// the answer names the key it was written under, the journal keeps it as
// made with its key, and the page takes it back. The control: a POST Home
// Assistant refuses is a change that was not made, which the page cannot
// undo, and the store was never written.
func TestServedCreationWrittenButNotLoadedIsUndone(t *testing.T) {
	t.Parallel()
	for _, k := range creationKinds() {
		t.Run(k.tool, func(t *testing.T) {
			t.Parallel()
			r, accessToken := k.start(t, nil)
			r.home.Mu.Lock()
			r.home.NoConfigEntity = true
			r.home.CoreResults["config/entity_registry/list"] = "[]"
			r.home.Mu.Unlock()

			text, isError := r.created(t, accessToken, k)
			journal := r.journal(t)
			if len(journal) != 1 {
				t.Fatalf("the journal holds %+v", journal)
			}
			made := journal[0]
			if isError || made.Key == "" || !strings.Contains(text, `"written":"`+made.Key+`"`) || !strings.Contains(text, made.ID) {
				t.Fatalf("answer (isError = %t): %s; want the key %q and the change %s", isError, text, made.Key, made.ID)
			}
			if made.Failed != "" || made.Unconfirmed == "" {
				t.Fatalf("the journal does not hold the creation as made and unconfirmed: %+v", made)
			}
			if held := r.stored(k); len(held) != 1 {
				t.Fatalf("the store holds %v", held)
			}
			listed := r.changes(t)
			if len(listed) != 1 || !listed[0].Undoable {
				t.Fatalf("the page offers no undo: %+v", listed)
			}
			if got := r.undo(t, listed[0].ID); got.status != http.StatusOK {
				t.Fatalf("undo: status %d: %s", got.status, got.body)
			}
			if held := r.stored(k); len(held) != 0 {
				t.Fatalf("after the undo the store holds %v", held)
			}
		})
		t.Run(k.tool+"/refused", func(t *testing.T) {
			t.Parallel()
			r, accessToken := k.start(t, nil)
			r.home.Mu.Lock()
			r.home.RefuseConfigPost = true
			r.home.Mu.Unlock()

			if _, isError := r.created(t, accessToken, k); !isError {
				t.Fatal("a refused write was answered as made")
			}
			journal := r.journal(t)
			if len(journal) != 1 || journal[0].Failed == "" || journal[0].Unconfirmed != "" {
				t.Fatalf("the journal holds %+v, want one failed change", journal)
			}
			if got := r.undo(t, journal[0].ID); got.status != http.StatusConflict {
				t.Fatalf("undo of a change not made: status %d: %s", got.status, got.body)
			}
			if held := r.stored(k); len(held) != 0 {
				t.Fatalf("the store holds %v", held)
			}
		})
	}
}

// A creation whose answer was lost may have been written: it is kept as
// made, unconfirmed, and undone by its key.
func TestServedCreationWhoseAnswerWasLostIsUndoneByItsKey(t *testing.T) {
	t.Parallel()
	for _, k := range creationKinds() {
		t.Run(k.tool, func(t *testing.T) {
			t.Parallel()
			r, accessToken := k.start(t, nil)
			r.home.Mu.Lock()
			r.home.DropConfigPostAnswer = true
			r.home.Mu.Unlock()

			if text, isError := r.created(t, accessToken, k); isError || !strings.Contains(text, "may have been written") {
				t.Fatalf("the creation: isError = %t, %s", isError, text)
			}
			journal := r.journal(t)
			if len(journal) != 1 || journal[0].Failed != "" || journal[0].Unconfirmed == "" {
				t.Fatalf("the journal holds %+v, want one change made and unconfirmed", journal)
			}
			if got := r.undo(t, journal[0].ID); got.status != http.StatusOK {
				t.Fatalf("undo: status %d: %s", got.status, got.body)
			}
			if held := r.stored(k); len(held) != 0 {
				t.Fatalf("after the undo the store holds %v", held)
			}
		})
	}
}

// A scene creation recorded by 0.32.0 holds no key beside its states but
// the key as the id of the state read back; the page still undoes it.
func TestServedSceneCreationRecordedWithoutKeyIsUndone(t *testing.T) {
	t.Parallel()
	const stored = `{"id":"legacy","name":"Night","entities":{"light.allowed":"on"}}`
	legacy := `[{"id":"0123456789abcdef0123456789abcdef","time":"2026-12-01T08:00:00Z","client":"` + testClientID +
		`","tool":"scene_create","kind":"scene","object":"scene.legacy","after":{"name":"Night","entities":{"light.allowed":"on"}},"left":` + stored + `}]`
	r, _ := startSceneServer(t, map[string]string{"legacy": stored}, func(env *environment) {
		if err := os.WriteFile(filepath.Join(env.dataDir, "changes.json"), []byte(legacy), 0o600); err != nil {
			t.Fatal(err)
		}
	})
	if got := r.undo(t, "0123456789abcdef0123456789abcdef"); got.status != http.StatusOK {
		t.Fatalf("undo: status %d: %s", got.status, got.body)
	}
	if _, kept := r.storedScene("legacy"); kept {
		t.Fatal("the scene was not deleted")
	}
}

// A creation whose state cannot be read back is undone by the key the
// journal recorded before the write, not by a key the held state would
// have to carry.
func TestServedCreationWhoseReadBackFailsIsUndoneByItsKey(t *testing.T) {
	t.Parallel()
	for _, k := range creationKinds() {
		t.Run(k.tool, func(t *testing.T) {
			t.Parallel()
			r, accessToken := k.start(t, nil)
			r.home.Mu.Lock()
			r.home.FailConfigReads = 1
			r.home.Mu.Unlock()

			if text, isError := r.created(t, accessToken, k); isError {
				t.Fatalf("the creation: %s", text)
			}
			journal := r.journal(t)
			if len(journal) != 1 || len(journal[0].Left) != 0 {
				t.Fatalf("the journal holds %+v, want no state read back", journal)
			}
			if got := r.undo(t, journal[0].ID); got.status != http.StatusOK {
				t.Fatalf("undo: status %d: %s", got.status, got.body)
			}
			if journal[0].Key == "" {
				t.Fatalf("the journal holds no key: %+v", journal[0])
			}
			if held := r.stored(k); len(held) != 0 {
				t.Fatalf("after the undo the store holds %v", held)
			}
		})
	}
}

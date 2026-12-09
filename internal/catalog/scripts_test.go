// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/phrase"
)

const scriptPath = "/api/config/script/config/{key}"

// storedScript is the script good_night of scriptHome, as Core stores it:
// without its key (components/config/view.py:184-188 @cb180946f06).
const storedScript = `{"alias":"Good night","mode":"single","max_exceeded":"WARNING",` +
	`"sequence":[{"action":"light.turn_off","target":{"entity_id":"light.a"}}]}`

// scriptHome is a Home Assistant with stored scripts behind the script
// configuration endpoint, which replaces a script on POST and stores the
// body as it came (components/config/script.py:56-64 @cb180946f06), and
// registers the entity script.<key> of a new one. It records what it was
// sent.
type scriptHome struct {
	scripts map[string]string
	// registry are the script entities: entity id to key.
	registry map[string]string
	// platform is the platform the registry gives; script if empty.
	platform string
	sent     []string
	bodies   []string
}

func newScriptHome() *scriptHome {
	return &scriptHome{
		scripts:  map[string]string{"good_night": storedScript},
		registry: map[string]string{"script.good_night": "good_night"},
	}
}

func (h *scriptHome) Call(_ context.Context, command string, params, out any) error {
	h.sent = append(h.sent, command)
	platform := h.platform
	if platform == "" {
		platform = "script"
	}
	var answer any
	switch command {
	case "config/entity_registry/get":
		raw, _ := json.Marshal(params)
		var p struct {
			EntityID string `json:"entity_id"`
		}
		_ = json.Unmarshal(raw, &p)
		key, ok := h.registry[p.EntityID]
		if !ok {
			return &hacore.CommandError{Code: "not_found", Message: "Entity not found"}
		}
		answer = map[string]any{"entity_id": p.EntityID, "platform": platform, "unique_id": key, "name": nil, "original_name": "Good night"}
	case "config/entity_registry/list":
		entries := []map[string]any{}
		for entity, key := range h.registry {
			entries = append(entries, map[string]any{"entity_id": entity, "platform": platform, "unique_id": key, "name": nil, "original_name": "Good night"})
		}
		answer = entries
	default:
		return fmt.Errorf("unexpected command %s", command)
	}
	raw, err := json.Marshal(answer)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
}

func (h *scriptHome) Do(_ context.Context, method, path, key string, body, out any) error {
	h.sent = append(h.sent, method+" "+key)
	if path != scriptPath {
		return fmt.Errorf("unexpected path %s", path)
	}
	switch method {
	case http.MethodGet:
		stored, ok := h.scripts[key]
		if !ok {
			return &hacore.StatusError{Method: method, Path: path, Status: http.StatusNotFound, Message: "Resource not found"}
		}
		return json.Unmarshal([]byte(stored), out)
	case http.MethodPost:
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		h.bodies = append(h.bodies, string(raw))
		if _, ok := h.scripts[key]; !ok {
			h.registry["script."+key] = key
		}
		h.scripts[key] = string(raw)
		return nil
	case http.MethodDelete:
		delete(h.scripts, key)
		delete(h.registry, "script."+key)
		return nil
	}
	return fmt.Errorf("unexpected method %s", method)
}

func (h *scriptHome) writes() []string {
	var out []string
	for _, s := range h.sent {
		if strings.HasPrefix(s, "POST ") || strings.HasPrefix(s, "DELETE ") {
			out = append(out, s)
		}
	}
	return out
}

func planScript(t *testing.T, home *scriptHome, name, args string) (catalog.Change, error) {
	t.Helper()
	tool, ok := catalog.Lookup(name)
	if !ok {
		t.Fatalf("no tool %s", name)
	}
	change, err := tool.Plan(context.Background(), declared(t, name, home, false), json.RawMessage(args))
	return declaredChange(t, name, change, false), err
}

func TestScriptListAndGetReadTheEditorsScriptsOnly(t *testing.T) {
	t.Parallel()
	home := newScriptHome()
	list, _ := catalog.Lookup("script_list")
	out, err := list.Handler(context.Background(), declared(t, "script_list", home, false), json.RawMessage(`{}`))
	if err != nil || string(out) != `{"scripts":[{"entity_id":"script.good_night","name":"Good night"}]}` {
		t.Fatalf("script_list = %s (%v)", out, err)
	}
	get, _ := catalog.Lookup("script_get")
	out, err = get.Handler(context.Background(), declared(t, "script_get", home, false), json.RawMessage(`{"entity_id":"script.good_night"}`))
	// max_exceeded is not returned; the rest as stored.
	want := `{"alias":"Good night","mode":"single","sequence":[{"action":"light.turn_off","target":{"entity_id":"light.a"}}]}`
	if err != nil || string(out) != want {
		t.Fatalf("script_get = %s (%v), want %s", out, err, want)
	}

	home.platform = "other"
	if out, err := list.Handler(context.Background(), home, json.RawMessage(`{}`)); err != nil || string(out) != `{"scripts":[]}` {
		t.Fatalf("scripts of another integration are listed: %s (%v)", out, err)
	}
	if _, err := get.Handler(context.Background(), home, json.RawMessage(`{"entity_id":"script.good_night"}`)); err == nil {
		t.Fatal("a script of another integration is read")
	}
}

func TestScriptCreationPostsTheStateAfterUnderItsObjectIDAndIsUndoneByDeletingIt(t *testing.T) {
	t.Parallel()
	home := newScriptHome()
	args := `{"object_id":"wake_up","name":"Wake up","sequence":[{"action":"light.turn_on","target":{"entity_id":"light.a"}}]}`
	change, err := planScript(t, home, "script_create", args)
	if err != nil {
		t.Fatal(err)
	}
	if change.Key != "wake_up" || len(change.Before) != 0 || len(home.writes()) != 0 ||
		string(change.After) != `{"alias":"Wake up","sequence":[{"action":"light.turn_on","target":{"entity_id":"light.a"}}]}` {
		t.Fatalf("plan = key %q, %s → %s, writes %v", change.Key, change.Before, change.After, home.writes())
	}
	if got := change.Sentence.In(phrase.English); !strings.Contains(got, "script.wake_up") {
		t.Fatalf("the sentence %q does not name the new entity", got)
	}
	entity, _, err := change.Apply(context.Background(), home)
	if err != nil || entity != "script.wake_up" || len(home.bodies) != 1 || home.bodies[0] != string(change.After) {
		t.Fatalf("apply = %s (%v), posted %v", entity, err, home.bodies)
	}
	left, err := change.Left(context.Background(), home, entity)
	if err != nil || string(left) != string(change.After) {
		t.Fatalf("left = %s (%v)", left, err)
	}
	if fields, err := change.Restored(context.Background(), home, entity); err != nil || len(fields) != 0 {
		t.Fatalf("a fresh entity reads back as restored: %v (%v)", fields, err)
	}

	tool, _ := catalog.Lookup("script_create")
	back, err := tool.Revert(context.Background(), declared(t, "script_create", home, true), catalog.Recorded{Object: entity, Key: change.Key, Held: left})
	if err != nil || string(back.Before) != string(left) {
		t.Fatalf("revert = %s (%v)", back.Before, err)
	}
	if _, _, err := declaredChange(t, "script_create", back, true).Apply(context.Background(), home); err != nil {
		t.Fatal(err)
	}
	if _, ok := home.scripts["wake_up"]; ok {
		t.Fatal("the created script was not deleted")
	}
}

func TestScriptCreationRefusesAKeyThatIsTakenOrReserved(t *testing.T) {
	t.Parallel()
	const sequence = `"name":"x","sequence":[{"action":"light.turn_on","target":{"entity_id":"light.a"}}]`
	for _, id := range []string{"turn_on", "toggle", "Good_night", "good__night", "good-night", ""} {
		home := newScriptHome()
		if _, err := planScript(t, home, "script_create", `{"object_id":"`+id+`",`+sequence+`}`); err == nil {
			t.Errorf("object_id %q was planned", id)
		}
	}
	// Taken: stored under the key, or the entity or the unique id in the
	// registry without a stored script.
	for _, taken := range []func(h *scriptHome){
		func(*scriptHome) {},
		func(h *scriptHome) { delete(h.scripts, "good_night") },
		func(h *scriptHome) {
			delete(h.scripts, "good_night")
			h.registry = map[string]string{"script.other": "good_night"}
		},
	} {
		home := newScriptHome()
		taken(home)
		change, err := planScript(t, home, "script_create", `{"object_id":"good_night",`+sequence+`}`)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := change.Apply(context.Background(), home); err == nil || len(home.writes()) != 0 {
			t.Errorf("a taken key was written: %v, writes %v", err, home.writes())
		}
	}
}

func TestScriptUpdateReplacesTheGivenFieldsAndIsUndoneByItsKey(t *testing.T) {
	t.Parallel()
	home := newScriptHome()
	change, err := planScript(t, home, "script_update", `{"entity_id":"script.good_night","name":"Sleep well"}`)
	if err != nil {
		t.Fatal(err)
	}
	var after map[string]json.RawMessage
	if err := json.Unmarshal(change.After, &after); err != nil || string(after["alias"]) != `"Sleep well"` ||
		string(after["max_exceeded"]) != `"WARNING"` || change.Key != "good_night" || string(change.Before) != storedScript {
		t.Fatalf("plan = key %q, %s → %s", change.Key, change.Before, change.After)
	}
	if _, _, err := change.Apply(context.Background(), home); err != nil || home.bodies[0] != string(change.After) {
		t.Fatalf("apply: %v, posted %v", err, home.bodies)
	}
	left, err := change.Left(context.Background(), home, "script.good_night")
	if err != nil {
		t.Fatal(err)
	}
	tool, _ := catalog.Lookup("script_update")
	back, err := tool.Revert(context.Background(), declared(t, "script_update", home, true),
		catalog.Recorded{Object: "script.renamed", Key: change.Key, Before: change.Before, Held: left})
	if err != nil || string(back.Before) != string(left) {
		t.Fatalf("revert = %s (%v)", back.Before, err)
	}
	if _, _, err := declaredChange(t, "script_update", back, true).Apply(context.Background(), home); err != nil {
		t.Fatal(err)
	}
	if home.scripts["good_night"] != storedScript {
		t.Fatalf("after the undo the script is %s", home.scripts["good_night"])
	}
	// No key on record, nothing to post under.
	if _, err := tool.Revert(context.Background(), home, catalog.Recorded{Object: "script.good_night", Before: change.Before, Held: left}); err == nil {
		t.Fatal("a change without a key is taken back")
	}
}

func (*scriptHome) Text(context.Context, string, string, catalog.Query) (catalog.Text, error) {
	return catalog.Text{}, errors.New("no text read here")
}

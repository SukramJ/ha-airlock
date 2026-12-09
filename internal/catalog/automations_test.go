// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/phrase"
)

const automationPath = "/api/config/automation/config/{key}"

// heldAutomation is the automation 1700000000000 of automationHome without
// its id, as a change records it: its keys in order, as a read without the
// id encodes them.
const heldAutomation = `{"actions":[{"action":"light.turn_on","target":{"entity_id":"light.porch"}}],"alias":"Porch light",` +
	`"max_exceeded":"WARNING","mode":"single","triggers":[{"trigger":"sun","event":"sunset"}]}`

// automationHome is a Home Assistant with stored automations behind the
// automation configuration endpoint: a list found by id, GET answers the
// item with its id (components/config/view.py:218-222), POST replaces the
// whole item and an id in the body overrides the key
// (components/config/automation.py:67, :85 @cb180946f06), and a new item
// registers an entity named after its alias. It records what it was sent.
type automationHome struct {
	automations map[string]string
	// registry are the automation entities: entity id to key.
	registry map[string]string
	platform string
	sent     []string
	bodies   []string
}

func newAutomationHome() *automationHome {
	return &automationHome{
		automations: map[string]string{"1700000000000": `{"id":"1700000000000",` + heldAutomation[1:]},
		registry:    map[string]string{"automation.porch_light": "1700000000000"},
	}
}

func (h *automationHome) Call(_ context.Context, command string, params, out any) error {
	h.sent = append(h.sent, command)
	platform := h.platform
	if platform == "" {
		platform = "automation"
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
		answer = map[string]any{"entity_id": p.EntityID, "platform": platform, "unique_id": key, "name": nil, "original_name": "Porch light"}
	case "config/entity_registry/list":
		entries := []map[string]any{}
		for entity, key := range h.registry {
			entries = append(entries, map[string]any{"entity_id": entity, "platform": platform, "unique_id": key, "name": nil, "original_name": "Porch light"})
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

var notSlug = regexp.MustCompile(`[^a-z0-9]+`)

func (h *automationHome) Do(_ context.Context, method, path, key string, body, out any) error {
	h.sent = append(h.sent, method+" "+key)
	if path != automationPath {
		return fmt.Errorf("unexpected path %s", path)
	}
	switch method {
	case http.MethodGet:
		stored, ok := h.automations[key]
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
		var item map[string]json.RawMessage
		if err := json.Unmarshal(raw, &item); err != nil {
			return err
		}
		id := key
		var given string
		if json.Unmarshal(item["id"], &given) == nil {
			id = given
		}
		item["id"], _ = json.Marshal(id)
		stored, _ := json.Marshal(item)
		if _, ok := h.automations[id]; !ok {
			var alias string
			_ = json.Unmarshal(item["alias"], &alias)
			h.registry["automation."+strings.Trim(notSlug.ReplaceAllString(strings.ToLower(alias), "_"), "_")] = id
		}
		h.automations[id] = string(stored)
		return nil
	case http.MethodDelete:
		delete(h.automations, key)
		for entity, k := range h.registry {
			if k == key {
				delete(h.registry, entity)
			}
		}
		return nil
	}
	return fmt.Errorf("unexpected method %s", method)
}

func (h *automationHome) writes() []string {
	var out []string
	for _, s := range h.sent {
		if strings.HasPrefix(s, "POST ") || strings.HasPrefix(s, "DELETE ") {
			out = append(out, s)
		}
	}
	return out
}

func planAutomation(t *testing.T, home *automationHome, name, args string) (catalog.Change, error) {
	t.Helper()
	tool, ok := catalog.Lookup(name)
	if !ok {
		t.Fatalf("no tool %s", name)
	}
	change, err := tool.Plan(context.Background(), declared(t, name, home, false), json.RawMessage(args))
	return declaredChange(t, name, change, false), err
}

func TestAutomationListAndGetReadTheEditorsAutomationsWithoutTheirID(t *testing.T) {
	t.Parallel()
	home := newAutomationHome()
	list, _ := catalog.Lookup("automation_list")
	out, err := list.Handler(context.Background(), declared(t, "automation_list", home, false), json.RawMessage(`{}`))
	if err != nil || string(out) != `{"automations":[{"entity_id":"automation.porch_light","name":"Porch light"}]}` {
		t.Fatalf("automation_list = %s (%v)", out, err)
	}
	get, _ := catalog.Lookup("automation_get")
	out, err = get.Handler(context.Background(), declared(t, "automation_get", home, false), json.RawMessage(`{"entity_id":"automation.porch_light"}`))
	// Neither id nor max_exceeded is returned; the rest as stored.
	want := `{"actions":[{"action":"light.turn_on","target":{"entity_id":"light.porch"}}],"alias":"Porch light","mode":"single",` +
		`"triggers":[{"trigger":"sun","event":"sunset"}]}`
	if err != nil || string(out) != want {
		t.Fatalf("automation_get = %s (%v), want %s", out, err, want)
	}
	// Every other key goes to the gate, which withholds what it cannot
	// read: a blueprint is handed on, not dropped unseen.
	home.automations["1700000000000"] = `{"id":"1700000000000","alias":"Motion","use_blueprint":{"path":"motion_light.yaml","input":{}}}`
	if out, err := get.Handler(context.Background(), home, json.RawMessage(`{"entity_id":"automation.porch_light"}`)); err != nil ||
		string(out) != `{"alias":"Motion","use_blueprint":{"path":"motion_light.yaml","input":{}}}` {
		t.Fatalf("automation_get of a blueprint = %s (%v)", out, err)
	}

	home.platform = "other"
	if out, err := list.Handler(context.Background(), home, json.RawMessage(`{}`)); err != nil || string(out) != `{"automations":[]}` {
		t.Fatalf("automations of another integration are listed: %s (%v)", out, err)
	}
	if _, err := get.Handler(context.Background(), home, json.RawMessage(`{"entity_id":"automation.porch_light"}`)); err == nil {
		t.Fatal("an automation of another integration is read")
	}
}

func TestAutomationCreationPostsTheStateAfterUnderANewKeyAndIsUndoneByDeletingIt(t *testing.T) {
	t.Parallel()
	home := newAutomationHome()
	args := `{"name":"Wake up","triggers":[{"trigger":"time","at":"07:00"}],"actions":[{"action":"light.turn_on","target":{"entity_id":"light.a"}}]}`
	change, err := planAutomation(t, home, "automation_create", args)
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(change.Key) || len(change.Before) != 0 || len(home.writes()) != 0 ||
		string(change.After) != `{"actions":[{"action":"light.turn_on","target":{"entity_id":"light.a"}}],"alias":"Wake up","triggers":[{"trigger":"time","at":"07:00"}]}` {
		t.Fatalf("plan = key %q, %s → %s, writes %v", change.Key, change.Before, change.After, home.writes())
	}
	if again, _ := planAutomation(t, home, "automation_create", args); again.Key == change.Key {
		t.Fatal("two creations got the same key")
	}
	if got := change.Sentence.In(phrase.English); !strings.Contains(got, "automation") {
		t.Fatalf("the sentence %q does not name an automation", got)
	}
	entity, _, err := change.Apply(context.Background(), home)
	if err != nil || entity != "automation.wake_up" || len(home.bodies) != 1 || home.bodies[0] != string(change.After) {
		t.Fatalf("apply = %s (%v), posted %v", entity, err, home.bodies)
	}
	left, err := change.Left(context.Background(), home, entity)
	if err != nil || string(left) != string(change.After) {
		t.Fatalf("left = %s (%v), want the state after without its id", left, err)
	}
	if fields, err := change.Restored(context.Background(), home, entity); err != nil || len(fields) != 0 {
		t.Fatalf("a fresh entity reads back as restored: %v (%v)", fields, err)
	}

	tool, _ := catalog.Lookup("automation_create")
	back, err := tool.Revert(context.Background(), declared(t, "automation_create", home, true), catalog.Recorded{Object: entity, Key: change.Key, Held: left})
	if err != nil || string(back.Before) != string(left) {
		t.Fatalf("revert = %s (%v)", back.Before, err)
	}
	if _, _, err := declaredChange(t, "automation_create", back, true).Apply(context.Background(), home); err != nil {
		t.Fatal(err)
	}
	if _, ok := home.automations[change.Key]; ok {
		t.Fatal("the created automation was not deleted")
	}
	if _, err := tool.Revert(context.Background(), home, catalog.Recorded{Object: entity, Held: left}); err == nil {
		t.Fatal("a creation without a key is taken back")
	}
}

func TestAutomationCreationRefusesAKeyThatIsTaken(t *testing.T) {
	t.Parallel()
	home := newAutomationHome()
	change, err := planAutomation(t, home, "automation_create",
		`{"name":"x","triggers":[{"trigger":"homeassistant","event":"start"}],"actions":[{"delay":1}]}`)
	if err != nil {
		t.Fatal(err)
	}
	home.automations[change.Key] = `{"id":"` + change.Key + `"}`
	if _, _, err := change.Apply(context.Background(), home); err == nil || len(home.writes()) != 0 {
		t.Fatalf("a taken key was written: %v, writes %v", err, home.writes())
	}
}

func TestAutomationArgumentsAreCheckedForTheirForm(t *testing.T) {
	t.Parallel()
	const ok = `"triggers":[{"trigger":"homeassistant","event":"start"}],"actions":[{"delay":1}]`
	for _, args := range []string{
		`{"name":"x","triggers":[{"trigger":"homeassistant","event":"start"}]}`,
		`{"name":"x","triggers":[],"actions":[{"delay":1}]}`,
		`{"name":"x","triggers":{},"actions":[{"delay":1}]}`,
		`{"name":"x",` + ok + `,"conditions":{}}`,
		`{"name":"x",` + ok + `,"max":1}`,
		`{"name":"x",` + ok + `,"id":"abc"}`,
		`{"name":"x",` + ok + `,"initial_state":false}`,
		`{"name":"",` + ok + `}`,
	} {
		if _, err := planAutomation(t, newAutomationHome(), "automation_create", args); err == nil {
			t.Errorf("planned %s", args)
		}
	}
	if _, err := planAutomation(t, newAutomationHome(), "automation_update", `{"entity_id":"automation.porch_light"}`); err == nil {
		t.Error("an update without a field was planned")
	}
}

func TestAutomationUpdateReplacesTheGivenFieldsAndIsUndoneByItsKey(t *testing.T) {
	t.Parallel()
	home := newAutomationHome()
	change, err := planAutomation(t, home, "automation_update", `{"entity_id":"automation.porch_light","name":"Porch"}`)
	if err != nil {
		t.Fatal(err)
	}
	var after map[string]json.RawMessage
	if err := json.Unmarshal(change.After, &after); err != nil || string(after["alias"]) != `"Porch"` ||
		string(after["max_exceeded"]) != `"WARNING"` || after["id"] != nil || change.Key != "1700000000000" ||
		string(change.Before) != heldAutomation {
		t.Fatalf("plan = key %q, %s → %s", change.Key, change.Before, change.After)
	}
	if _, _, err := change.Apply(context.Background(), home); err != nil || home.bodies[0] != string(change.After) {
		t.Fatalf("apply: %v, posted %v", err, home.bodies)
	}
	if len(home.automations) != 1 {
		t.Fatalf("the store holds %d items, want 1: %v", len(home.automations), home.automations)
	}
	left, err := change.Left(context.Background(), home, "automation.porch_light")
	if err != nil || string(left) != string(change.After) {
		t.Fatalf("left = %s (%v)", left, err)
	}
	tool, _ := catalog.Lookup("automation_update")
	back, err := tool.Revert(context.Background(), declared(t, "automation_update", home, true),
		catalog.Recorded{Object: "automation.renamed", Key: change.Key, Before: change.Before, Held: left})
	if err != nil || string(back.Before) != string(left) {
		t.Fatalf("revert = %s (%v)", back.Before, err)
	}
	if _, _, err := declaredChange(t, "automation_update", back, true).Apply(context.Background(), home); err != nil {
		t.Fatal(err)
	}
	if back, err := change.Left(context.Background(), home, ""); err != nil || string(back) != heldAutomation {
		t.Fatalf("after the undo the automation is %s (%v)", back, err)
	}
	if _, err := tool.Revert(context.Background(), home, catalog.Recorded{Object: "automation.porch_light", Before: change.Before, Held: left}); err == nil {
		t.Fatal("a change without a key is taken back")
	}
}

func (*automationHome) Text(context.Context, string, string, catalog.Query) (catalog.Text, error) {
	return catalog.Text{}, errors.New("no text read here")
}

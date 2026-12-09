// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/hacore"
)

const scenePath = "/api/config/scene/config/{key}"

// sceneHome is a Home Assistant with stored scenes behind the scene
// configuration endpoint, which replaces a scene on POST as Core does
// (components/config/scene.py:67-89 @78677c03648), and registers the
// entity of a new one. It records what it was sent.
type sceneHome struct {
	// scenes are the stored configurations by key, as JSON.
	scenes map[string]string
	// registry are the scene entities: entity id to key.
	registry map[string]string
	// platform is the platform the registry gives; homeassistant if empty.
	platform string
	sent     []string
	bodies   []string
}

func newSceneHome() *sceneHome {
	return &sceneHome{
		scenes: map[string]string{
			"1700000000": `{"id":"1700000000","name":"Evening","icon":"mdi:sofa","entities":{"light.a":"on","light.b":{"state":"on","brightness":120}},"metadata":{"light.a":{"entity_only":true},"light.b":{"entity_only":true}}}`,
		},
		registry: map[string]string{"scene.evening": "1700000000"},
	}
}

func (h *sceneHome) Call(_ context.Context, command string, params, out any) error {
	h.sent = append(h.sent, command)
	platform := h.platform
	if platform == "" {
		platform = "homeassistant"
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
		answer = map[string]any{"entity_id": p.EntityID, "platform": platform, "unique_id": key, "name": nil, "original_name": "Evening"}
	case "config/entity_registry/list":
		entries := []map[string]any{}
		for entity, key := range h.registry {
			entries = append(entries, map[string]any{"entity_id": entity, "platform": platform, "unique_id": key, "name": nil, "original_name": "Evening"})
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

func (h *sceneHome) Do(_ context.Context, method, path, key string, body, out any) error {
	h.sent = append(h.sent, method+" "+key)
	if path != scenePath {
		return fmt.Errorf("unexpected path %s", path)
	}
	switch method {
	case http.MethodGet:
		stored, ok := h.scenes[key]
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
		var fields map[string]any
		if err := json.Unmarshal(raw, &fields); err != nil {
			return err
		}
		fields["id"] = key
		stored, _ := json.Marshal(fields)
		if _, ok := h.scenes[key]; !ok {
			h.registry["scene.s"+key[:4]] = key
		}
		h.scenes[key] = string(stored)
		return nil
	case http.MethodDelete:
		delete(h.scenes, key)
		for entity, k := range h.registry {
			if k == key {
				delete(h.registry, entity)
			}
		}
		return nil
	}
	return fmt.Errorf("unexpected method %s", method)
}

// writes are the requests that change something.
func (h *sceneHome) writes() []string {
	var out []string
	for _, s := range h.sent {
		if strings.HasPrefix(s, "POST ") || strings.HasPrefix(s, "DELETE ") {
			out = append(out, s)
		}
	}
	return out
}

func planScene(t *testing.T, home *sceneHome, name, args string) (catalog.Change, error) {
	t.Helper()
	tool, ok := catalog.Lookup(name)
	if !ok {
		t.Fatalf("no tool %s", name)
	}
	change, err := tool.Plan(context.Background(), declared(t, name, home, false), json.RawMessage(args))
	return declaredChange(t, name, change, false), err
}

func TestSceneListGivesTheEditorsScenesOnly(t *testing.T) {
	t.Parallel()
	home := newSceneHome()
	home.registry["scene.other"] = "x"
	tool, _ := catalog.Lookup("scene_list")
	out, err := tool.Handler(context.Background(), declared(t, "scene_list", home, false), json.RawMessage(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Scenes []struct {
			EntityID string `json:"entity_id"`
			ID       string `json:"id"`
			Name     string `json:"name"`
		} `json:"scenes"`
	}
	if err := json.Unmarshal(out, &got); err != nil || len(got.Scenes) != 2 || got.Scenes[0].EntityID != "scene.evening" ||
		got.Scenes[0].ID != "1700000000" || got.Scenes[0].Name != "Evening" {
		t.Fatalf("scene_list = %s (%v)", out, err)
	}

	home.platform = "hue"
	out, err = tool.Handler(context.Background(), home, json.RawMessage(`{}`))
	if err != nil || string(out) != `{"scenes":[]}` {
		t.Fatalf("scenes of another integration are listed: %s (%v)", out, err)
	}
}

func TestSceneGetReturnsEachEntityAsAnItem(t *testing.T) {
	t.Parallel()
	home := newSceneHome()
	tool, _ := catalog.Lookup("scene_get")
	out, err := tool.Handler(context.Background(), declared(t, "scene_get", home, false), json.RawMessage(`{"entity_id":"scene.evening"}`))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"id":"1700000000","name":"Evening","icon":"mdi:sofa","entities":[` +
		`{"entity_id":"light.a","state":"on","attributes":{}},{"entity_id":"light.b","state":"on","attributes":{"brightness":120}}]}`
	if string(out) != want {
		t.Fatalf("scene_get = %s, want %s", out, want)
	}
	if err := tool.Result.Check(out); err != nil {
		t.Fatalf("the result is outside its shape: %v", err)
	}

	home.platform = "hue"
	if _, err := tool.Handler(context.Background(), home, json.RawMessage(`{"entity_id":"scene.evening"}`)); err == nil {
		t.Fatal("a scene of another integration is read")
	}
}

func TestSceneCreationPostsTheStateAfterUnderANewKeyAndIsUndoneByDeletingIt(t *testing.T) {
	t.Parallel()
	home := newSceneHome()
	args := `{"name":"Test","entities":{"input_boolean.t":"on"}}`
	change, err := planScene(t, home, "scene_create", args)
	if err != nil {
		t.Fatal(err)
	}
	if len(change.Before) != 0 || string(change.After) != `{"entities":{"input_boolean.t":"on"},"name":"Test"}` || len(home.writes()) != 0 {
		t.Fatalf("plan = %s → %s, writes %v", change.Before, change.After, home.writes())
	}
	entity, _, err := change.Apply(context.Background(), home)
	if err != nil {
		t.Fatal(err)
	}
	if len(home.bodies) != 1 || home.bodies[0] != string(change.After) {
		t.Fatalf("posted %v, want exactly the state after %s", home.bodies, change.After)
	}
	key := home.registry[entity]
	if len(key) != 32 || strings.Trim(key, "0123456789abcdef") != "" {
		t.Fatalf("the new scene's key is %q, want 32 hexadecimal characters", key)
	}
	// The key is on record beside the state; no state holds it.
	left, err := change.Left(context.Background(), home, entity)
	if err != nil || change.Key != key || strings.Contains(string(left), `"id"`) {
		t.Fatalf("left = %s (%v), key %q, want the state without id and the key %s", left, err, change.Key, key)
	}
	if fields, err := change.Restored(context.Background(), home, entity); err != nil || len(fields) != 0 {
		t.Fatalf("a fresh entity reads back as restored: %v (%v)", fields, err)
	}

	tool, _ := catalog.Lookup("scene_create")
	back, err := tool.Revert(context.Background(), declared(t, "scene_create", home, true), catalog.Recorded{Object: entity, Key: change.Key, Held: left})
	if err != nil || string(back.Before) != string(left) {
		t.Fatalf("revert = %s (%v), want the present state %s", back.Before, err, left)
	}
	back = declaredChange(t, "scene_create", back, true)
	if _, _, err := back.Apply(context.Background(), home); err != nil {
		t.Fatal(err)
	}
	if _, ok := home.scenes[key]; ok || home.writes()[len(home.writes())-1] != "DELETE "+key {
		t.Fatalf("the undo did not delete the scene %s: %v", key, home.writes())
	}
}

func TestSceneCreationWritesNothingUnderATakenKey(t *testing.T) {
	t.Parallel()
	home := newSceneHome()
	change, err := planScene(t, home, "scene_create", `{"name":"Test","entities":{"light.a":"on"}}`)
	if err != nil {
		t.Fatal(err)
	}
	// Every key the stand-in is asked for is taken.
	taken := &takenHome{home}
	if _, _, err := change.Apply(context.Background(), taken); err == nil || len(home.writes()) != 0 {
		t.Fatalf("a taken key was written: %v, %v", err, home.writes())
	}
}

// takenHome answers every scene as existing.
type takenHome struct{ *sceneHome }

func (h *takenHome) Do(ctx context.Context, method, path, key string, body, out any) error {
	if method == http.MethodGet {
		return json.Unmarshal([]byte(`{"id":"`+key+`","name":"Other","entities":{}}`), out)
	}
	return h.sceneHome.Do(ctx, method, path, key, body, out)
}

func TestSceneUpdateReplacesTheGivenFieldsAndPostsWithoutID(t *testing.T) {
	t.Parallel()
	home := newSceneHome()
	before := home.scenes["1700000000"]
	change, err := planScene(t, home, "scene_update", `{"entity_id":"scene.evening","entities":{"light.a":"off"}}`)
	if err != nil {
		t.Fatal(err)
	}
	var after map[string]json.RawMessage
	if err := json.Unmarshal(change.After, &after); err != nil {
		t.Fatal(err)
	}
	// light.b left the scene, and its metadata with it. The key is beside
	// the state, not in it.
	if _, ok := after["id"]; ok || change.Key != "1700000000" || string(after["entities"]) != `{"light.a":"off"}` ||
		string(after["metadata"]) != `{"light.a":{"entity_only":true}}` || string(after["name"]) != `"Evening"` {
		t.Fatalf("after = %s", change.After)
	}
	if strings.Contains(string(change.Before), `"id"`) || !strings.Contains(before, `"id"`) || change.Object != "scene.evening" || change.Name != "Evening" || len(home.writes()) != 0 {
		t.Fatalf("plan = %+v, writes %v", change, home.writes())
	}
	if _, _, err := change.Apply(context.Background(), home); err != nil {
		t.Fatal(err)
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal([]byte(home.bodies[0]), &body); err != nil {
		t.Fatal(err)
	}
	if _, ok := body["id"]; ok || len(body) != len(after) || home.writes()[0] != "POST 1700000000" {
		t.Fatalf("posted %s, want the state after without id", home.bodies[0])
	}

	// The undo posts the recorded state again under the key it holds, even
	// when the entity is renamed.
	left, err := change.Left(context.Background(), home, "scene.evening")
	if err != nil {
		t.Fatal(err)
	}
	tool, _ := catalog.Lookup("scene_update")
	back, err := tool.Revert(context.Background(), declared(t, "scene_update", home, true),
		catalog.Recorded{Object: "scene.renamed", Key: change.Key, Before: change.Before, Held: left})
	if err != nil || string(back.Before) != string(left) {
		t.Fatalf("revert = %s (%v)", back.Before, err)
	}
	if _, _, err := declaredChange(t, "scene_update", back, true).Apply(context.Background(), home); err != nil {
		t.Fatal(err)
	}
	var restored, original map[string]any
	_ = json.Unmarshal([]byte(home.scenes["1700000000"]), &restored)
	_ = json.Unmarshal([]byte(before), &original)
	if fmt.Sprint(restored) != fmt.Sprint(original) {
		t.Fatalf("after the undo the scene is %s, want %s", home.scenes["1700000000"], before)
	}
}

func TestSceneToolsRefuseWhatTheyDoNotDeclare(t *testing.T) {
	t.Parallel()
	cases := []struct{ tool, args string }{
		{"scene_create", `{"entities":{"light.a":"on"}}`},
		{"scene_create", `{"name":"x"}`},
		{"scene_create", `{"name":"x","entities":{}}`},
		{"scene_create", `{"name":"x","entities":{"light.a":"on"},"id":"k"}`},
		{"scene_create", `{"name":"x","entities":{"light.a":"on"},"metadata":{}}`},
		{"scene_create", `{"name":"x","icon":"sofa","entities":{"light.a":"on"}}`},
		{"scene_create", `{"name":"x","entities":{"light.a":"on"},"":1}`},
		{"scene_update", `{"entity_id":"scene.evening"}`},
		{"scene_update", `{"entity_id":"light.a","name":"x"}`},
		{"scene_update", `{"entity_id":"scene.evening","id":"other"}`},
	}
	for _, c := range cases {
		home := newSceneHome()
		if _, err := planScene(t, home, c.tool, c.args); err == nil || len(home.writes()) != 0 {
			t.Errorf("%s %s: planned (%v), writes %v", c.tool, c.args, err, home.writes())
		}
	}
	// A scene of another integration has no configuration to change.
	home := newSceneHome()
	home.platform = "hue"
	if _, err := planScene(t, home, "scene_update", `{"entity_id":"scene.evening","name":"x"}`); err == nil {
		t.Error("a scene of another integration is planned")
	}
}

func TestSceneUndoRefusesARecordWithoutKey(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"scene_create", "scene_update"} {
		tool, _ := catalog.Lookup(name)
		home := newSceneHome()
		_, err := tool.Revert(context.Background(), home, catalog.Recorded{Object: "scene.evening", Before: json.RawMessage(`{"name":"x"}`), Held: json.RawMessage(`{"name":"x"}`)})
		if err == nil || !slices.Equal(home.writes(), nil) {
			t.Errorf("%s: a record without a key is taken back: %v", name, err)
		}
		var status *hacore.StatusError
		if errors.As(err, &status) {
			t.Errorf("%s: asked Home Assistant before it had a key: %v", name, err)
		}
	}
}

// A change recorded by 0.32.0 has no key beside its states; they hold it
// as their id. Such a change is still taken back by that key, compared
// with what Core holds as it holds it.
func TestSceneUndoOfAChangeThatHoldsItsKeyInItsState(t *testing.T) {
	t.Parallel()
	const old = `{"id":"1700000000","name":"Old","entities":{"light.a":"on"}}`
	for _, c := range []struct {
		tool        string
		rec         func(stored string) catalog.Recorded
		write, kept string
	}{
		{"scene_create", func(stored string) catalog.Recorded {
			return catalog.Recorded{Object: "scene.evening", Held: json.RawMessage(stored)}
		}, "DELETE 1700000000", ""},
		{"scene_update", func(stored string) catalog.Recorded {
			return catalog.Recorded{Object: "scene.evening", Before: json.RawMessage(old), Held: json.RawMessage(stored)}
		}, "POST 1700000000", `"name":"Old"`},
	} {
		home := newSceneHome()
		stored := home.scenes["1700000000"]
		tool, _ := catalog.Lookup(c.tool)
		back, err := tool.Revert(context.Background(), declared(t, c.tool, home, true), c.rec(stored))
		if err != nil || string(back.Before) != stored {
			t.Fatalf("%s: revert = %s (%v), want the present state as Core holds it", c.tool, back.Before, err)
		}
		if _, _, err := declaredChange(t, c.tool, back, true).Apply(context.Background(), home); err != nil {
			t.Fatal(err)
		}
		writes := home.writes()
		if writes[len(writes)-1] != c.write || !strings.Contains(home.scenes["1700000000"], c.kept) {
			t.Fatalf("%s: writes %v, store %v", c.tool, writes, home.scenes)
		}
		if c.tool == "scene_update" && strings.Contains(home.bodies[len(home.bodies)-1], `"id"`) {
			t.Fatalf("posted %s, want no id in the body", home.bodies[len(home.bodies)-1])
		}
	}
}

func (*sceneHome) Text(context.Context, string, string, catalog.Query) (catalog.Text, error) {
	return catalog.Text{}, errors.New("no text read here")
}

func (*takenHome) Text(context.Context, string, string, catalog.Query) (catalog.Text, error) {
	return catalog.Text{}, errors.New("no text read here")
}

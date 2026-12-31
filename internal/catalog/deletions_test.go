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
	"time"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/phrase"
)

// editorKind is one editor as the deletion tests drive it.
type editorKind struct {
	domain, platform, path string
	// idInBody says the editor holds the key as the item's id.
	idInBody bool
	key      string
	stored   string
}

var editorKinds = []editorKind{
	{
		domain: "scene", platform: "homeassistant", path: "/api/config/scene/config/{key}", idInBody: true, key: "1700000000001",
		stored: `{"name":"Evening","entities":{"light.porch":{"state":"on"}}}`,
	},
	{
		domain: "script", platform: "script", path: "/api/config/script/config/{key}", key: "good_night",
		stored: `{"alias":"Good night","sequence":[{"action":"light.turn_off","target":{"entity_id":"light.porch"}}]}`,
	},
	{
		domain: "automation", platform: "automation", path: automationPath, idInBody: true, key: "1700000000002",
		stored: `{"alias":"Porch","triggers":[{"trigger":"sun","event":"sunset"}],"actions":[{"action":"light.turn_on","target":{"entity_id":"light.porch"}}]}`,
	},
}

// editorHome is a Home Assistant with one editor, as Core behaves on a
// deletion and a creation under the same key (notes/adr0008-delete-plan.md
// §1): DELETE removes the item and its registry entry, and keeps the
// entry; a POST under the key gives the kept entry back, the entity id
// only while it is free, and an automation's state with it.
type editorHome struct {
	kind    editorKind
	items   map[string]string
	entries map[string]map[string]any // by entity id
	states  map[string]string
	kept    map[string]map[string]any // by key
	keptOn  map[string]string
	related map[string][]string
	// dropLabels are taken out of a kept entry when it is given back;
	// comesBackOn gives an automation back switched on.
	dropLabels  []string
	comesBackOn bool
	// noState gives an automation created again no state.
	noState bool
	// lost, if set, is called once a creation is carried out, whose answer
	// then does not arrive.
	lost func()
	sent []string
}

func newEditorHome(kind editorKind) *editorHome {
	h := &editorHome{
		kind: kind, items: map[string]string{}, entries: map[string]map[string]any{}, states: map[string]string{},
		kept: map[string]map[string]any{}, keptOn: map[string]string{},
		related: map[string][]string{"automation": {"automation.wake_up"}, "area": {"porch"}},
	}
	h.items[kind.key] = h.withID(kind.stored)
	entity := kind.domain + ".evening_x7"
	h.entries[entity] = map[string]any{
		"entity_id": entity, "id": "reg-1", "platform": kind.platform, "unique_id": kind.key, "name": "M " + kind.domain,
		"original_name": "Evening", "labels": []string{"zeta", "alpha"}, "area_id": "porch", "icon": "mdi:flask",
		"aliases": []string{}, "categories": map[string]string{}, "disabled_by": nil, "hidden_by": nil,
		"options": map[string]any{}, "device_id": nil,
	}
	if kind.domain == "automation" {
		h.states[entity] = "off"
	}
	return h
}

func (h *editorHome) withID(body string) string {
	if !h.kind.idInBody {
		return body
	}
	var item map[string]json.RawMessage
	_ = json.Unmarshal([]byte(body), &item)
	item["id"], _ = json.Marshal(h.kind.key)
	raw, _ := json.Marshal(item)
	return string(raw)
}

func (h *editorHome) entityOf(key string) string {
	for entity, e := range h.entries {
		if e["unique_id"] == key && e["platform"] == h.kind.platform {
			return entity
		}
	}
	return ""
}

func answer(v, out any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
}

func (h *editorHome) Call(ctx context.Context, command string, params, out any) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("%w: %w", hacore.ErrNotSent, err)
	}
	h.sent = append(h.sent, command)
	raw, _ := json.Marshal(params)
	var p struct {
		EntityID string `json:"entity_id"`
		ItemType string `json:"item_type"`
		ItemID   string `json:"item_id"`
	}
	_ = json.Unmarshal(raw, &p)
	switch command {
	case "config/entity_registry/get":
		e, ok := h.entries[p.EntityID]
		if !ok {
			return &hacore.CommandError{Code: "not_found", Message: "Entity not found"}
		}
		return answer(e, out)
	case "config/entity_registry/list":
		var list []map[string]any
		for _, e := range h.entries {
			list = append(list, e)
		}
		return answer(list, out)
	case "search/related":
		if p.ItemType != "entity" {
			return fmt.Errorf("search/related for %s", p.ItemType)
		}
		return answer(h.related, out)
	}
	return fmt.Errorf("unexpected command %s", command)
}

func (h *editorHome) Do(ctx context.Context, method, path, key string, body, out any) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("%w: %w", hacore.ErrNotSent, err)
	}
	h.sent = append(h.sent, method+" "+path)
	notFound := &hacore.StatusError{Method: method, Path: path, Status: http.StatusNotFound, Message: "Resource not found"}
	if path == "/api/states/{key}" {
		state, ok := h.states[key]
		if !ok || method != http.MethodGet {
			return notFound
		}
		return answer(map[string]any{"entity_id": key, "state": state}, out)
	}
	if path != h.kind.path || key != h.kind.key {
		return fmt.Errorf("unexpected %s %s %s", method, path, key)
	}
	stored, exists := h.items[key]
	switch method {
	case http.MethodGet:
		if !exists {
			return notFound
		}
		return json.Unmarshal([]byte(stored), out)
	case http.MethodDelete:
		if !exists {
			return &hacore.StatusError{Method: method, Path: path, Status: http.StatusBadRequest, Message: "Resource not found"}
		}
		delete(h.items, key)
		if entity := h.entityOf(key); entity != "" {
			h.kept[key] = h.entries[entity]
			h.keptOn[key] = h.states[entity]
			delete(h.entries, entity)
			delete(h.states, entity)
		}
		return nil
	case http.MethodPost:
		raw, _ := json.Marshal(body)
		h.items[key] = h.withID(string(raw))
		if exists {
			return nil
		}
		entry, ok := h.kept[key]
		state := "on"
		if ok {
			delete(h.kept, key)
			if !h.comesBackOn {
				state = h.keptOn[key]
			}
			labels, _ := entry["labels"].([]string)
			entry["labels"] = slices.DeleteFunc(slices.Clone(labels), func(l string) bool { return slices.Contains(h.dropLabels, l) })
			if _, taken := h.entries[entry["entity_id"].(string)]; taken {
				entry["entity_id"] = h.kind.domain + "." + key
			}
		} else {
			entry = map[string]any{"entity_id": h.kind.domain + "." + key, "id": "reg-new", "platform": h.kind.platform, "unique_id": key, "labels": []string{}}
		}
		entity := entry["entity_id"].(string)
		h.entries[entity] = entry
		if h.kind.domain == "automation" && !h.noState {
			h.states[entity] = state
		}
		if h.lost != nil {
			h.lost()
			return context.DeadlineExceeded
		}
		return nil
	}
	return fmt.Errorf("unexpected method %s", method)
}

// deleted plans and applies the deletion of the kind's object, through
// the tool's declaration, and returns the change and the home.
func deleted(t *testing.T, kind editorKind, prepare func(*editorHome)) (catalog.Change, *editorHome) {
	t.Helper()
	home := newEditorHome(kind)
	if prepare != nil {
		prepare(home)
	}
	name := kind.domain + "_delete"
	tool, _ := catalog.Lookup(name)
	entity := kind.domain + ".evening_x7"
	change, err := tool.Plan(context.Background(), declared(t, name, home, false), json.RawMessage(`{"entity_id":"`+entity+`"}`))
	if err != nil {
		t.Fatalf("%s: plan: %v", name, err)
	}
	change = declaredChange(t, name, change, false)
	object, result, err := change.Apply(context.Background(), home)
	if err != nil || object != entity || string(result) != `{"deleted":"`+entity+`"}` {
		t.Fatalf("%s: apply: %q %s %v", name, object, result, err)
	}
	return change, home
}

func TestDeletionPlanHoldsTheStoredItemWhatIsAttachedAndWhoNamesIt(t *testing.T) {
	t.Parallel()
	for _, kind := range editorKinds {
		change, home := deleted(t, kind, nil)
		entity := kind.domain + ".evening_x7"
		if change.Sentence.Form != phrase.Delete || change.Object != entity || change.Key != kind.key || change.Name != "M "+kind.domain {
			t.Errorf("%s: the plan is %+v", kind.domain, change)
		}
		if !sameState(change.Before, kind.stored) || len(change.After) != 0 || change.Left != nil {
			t.Errorf("%s: before %s, after %s; want the stored item without id and nothing after", kind.domain, change.Before, change.After)
		}
		var attached map[string]json.RawMessage
		_ = json.Unmarshal(change.Attached, &attached)
		if string(attached["labels"]) != `["alpha","zeta"]` || string(attached["area_id"]) != `"porch"` || string(attached["id"]) != `"reg-1"` {
			t.Errorf("%s: attached %s", kind.domain, change.Attached)
		}
		if _, ok := attached["device_id"]; ok {
			t.Errorf("%s: attached holds a key Core does not give back: %s", kind.domain, change.Attached)
		}
		if _, ok := attached["state"]; ok != (kind.domain == "automation") {
			t.Errorf("%s: attached %s, the state recorded only for an automation", kind.domain, change.Attached)
		}
		if !slices.Equal(change.Referrers, []string{"automation.wake_up"}) {
			t.Errorf("%s: referrers %v, want what names it and not its area", kind.domain, change.Referrers)
		}
		if _, ok := home.items[kind.key]; ok || home.entityOf(kind.key) != "" {
			t.Errorf("%s: the item or its entry is still there", kind.domain)
		}
	}
}

func sameState(a json.RawMessage, b string) bool {
	var x, y any
	return json.Unmarshal(a, &x) == nil && json.Unmarshal([]byte(b), &y) == nil && fmt.Sprint(x) == fmt.Sprint(y)
}

func TestDeletionOfAnItemGoneSinceThePlanSendsNoDelete(t *testing.T) {
	t.Parallel()
	for _, kind := range editorKinds {
		home := newEditorHome(kind)
		name := kind.domain + "_delete"
		tool, _ := catalog.Lookup(name)
		change, err := tool.Plan(context.Background(), home, json.RawMessage(`{"entity_id":"`+kind.domain+`.evening_x7"}`))
		if err != nil {
			t.Fatal(err)
		}
		delete(home.items, kind.key)
		home.sent = nil
		if _, _, err := change.Apply(context.Background(), home); err == nil || slices.Contains(home.sent, "DELETE "+kind.path) {
			t.Errorf("%s: %v, sent %v; want a refusal and no DELETE", kind.domain, err, home.sent)
		}
	}
}

func TestDeletionTakesOnlyTheEntity(t *testing.T) {
	t.Parallel()
	for _, kind := range editorKinds {
		tool, _ := catalog.Lookup(kind.domain + "_delete")
		home := newEditorHome(kind)
		for _, args := range []string{`{"entity_id":"` + kind.domain + `.evening_x7","name":"x"}`, `{"entity_id":"light.porch"}`, `{}`} {
			if _, err := tool.Plan(context.Background(), home, json.RawMessage(args)); err == nil {
				t.Errorf("%s: %s was taken", kind.domain, args)
			}
		}
	}
}

// revert plans the undo of the deletion at the given age.
func revert(t *testing.T, kind editorKind, change catalog.Change, home *editorHome, age time.Duration) (catalog.Change, error) {
	t.Helper()
	name := kind.domain + "_delete"
	tool, _ := catalog.Lookup(name)
	back, err := tool.Revert(context.Background(), declared(t, name, home, true), catalog.Recorded{
		Object: change.Object, Key: change.Key, Before: change.Before, Attached: change.Attached, Age: age,
	})
	return declaredChange(t, name, back, true), err
}

func TestDeletionIsUndoneUnderItsKeyWithWhatCoreKept(t *testing.T) {
	t.Parallel()
	for _, kind := range editorKinds {
		change, home := deleted(t, kind, nil)
		back, err := revert(t, kind, change, home, time.Hour)
		if err != nil || len(back.Before) != 0 || back.Sentence.Form != phrase.Create {
			t.Fatalf("%s: revert %+v, %v", kind.domain, back, err)
		}
		object, _, err := back.Apply(context.Background(), home)
		if err != nil || object != change.Object {
			t.Fatalf("%s: undo: %q %v", kind.domain, object, err)
		}
		if stored := home.items[kind.key]; !sameState(json.RawMessage(stored), home.withID(kind.stored)) {
			t.Errorf("%s: stored %s", kind.domain, stored)
		}
		if e := home.entries[change.Object]; e == nil || e["id"] != "reg-1" {
			t.Errorf("%s: the entry %v did not come back", kind.domain, e)
		}
	}
}

func TestUndoOfADeletionSaysWhatHomeAssistantDidNotGiveBack(t *testing.T) {
	t.Parallel()
	for _, kind := range editorKinds {
		change, home := deleted(t, kind, func(h *editorHome) { h.dropLabels = []string{"zeta"} })
		back, err := revert(t, kind, change, home, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		_, _, err = back.Apply(context.Background(), home)
		var differs *catalog.Differs
		if !errors.As(err, &differs) || !slices.Equal(differs.Fields, []string{"labels"}) {
			t.Errorf("%s: %v, want the labels named", kind.domain, err)
		}
	}
}

func TestUndoOfADeletionIsRefusedWhereItWouldNotBeFaithful(t *testing.T) {
	t.Parallel()
	automation := editorKinds[2]
	for _, kind := range editorKinds {
		change, home := deleted(t, kind, nil)
		if _, err := revert(t, kind, change, home, catalog.DeletedEntryKept); !errors.Is(err, catalog.ErrExpired) {
			t.Errorf("%s: 29 days: %v, want expired", kind.domain, err)
		}
		home.entries[change.Object] = map[string]any{"entity_id": change.Object, "platform": "other", "unique_id": "x"}
		if _, err := revert(t, kind, change, home, time.Hour); err == nil || !strings.Contains(err.Error(), "taken") {
			t.Errorf("%s: entity id taken: %v", kind.domain, err)
		}
		delete(home.entries, change.Object)
		home.items[kind.key] = home.withID(`{"alias":"other"}`)
		back, err := revert(t, kind, change, home, time.Hour)
		if err != nil || len(back.Before) == 0 || back.Apply != nil {
			t.Errorf("%s: key held again: %+v %v, want the present state and nothing to apply", kind.domain, back, err)
		}
	}
	// An automation recorded off is undone only while Core keeps its state.
	change, home := deleted(t, automation, nil)
	if _, err := revert(t, automation, change, home, catalog.DeletedStateKept); !errors.Is(err, catalog.ErrExpired) {
		t.Errorf("an automation recorded off, 6 days: %v, want expired", err)
	}
	change, home = deleted(t, automation, func(h *editorHome) { h.states["automation.evening_x7"] = "on" })
	if _, err := revert(t, automation, change, home, catalog.DeletedStateKept); err != nil {
		t.Errorf("an automation recorded on, 6 days: %v, want an undo", err)
	}
}

func TestUndoOfADeletedAutomationNotConfirmedOffDeletesItAgain(t *testing.T) {
	t.Parallel()
	kind := editorKinds[2]
	change, home := deleted(t, kind, func(h *editorHome) { h.noState = true })
	back, err := revert(t, kind, change, home, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	if _, _, err := back.Apply(ctx, home); err == nil || !strings.Contains(err.Error(), "deleted again") {
		t.Errorf("%v, want the automation deleted again", err)
	}
	if _, ok := home.items[kind.key]; ok {
		t.Error("an automation not confirmed off is still there")
	}
}

// A creation whose answer is lost may have been made: an automation that was
// off is looked for all the same, also where the request that asked for the
// undo has ended, and one not confirmed off is deleted again.
func TestUndoOfADeletedAutomationWhoseAnswerIsLostLeavesNoneRunning(t *testing.T) {
	t.Parallel()
	kind := editorKinds[2]
	for _, on := range []bool{true, false} {
		ctx, end := context.WithCancel(context.Background())
		change, home := deleted(t, kind, func(h *editorHome) { h.comesBackOn, h.lost = on, end })
		back, err := revert(t, kind, change, home, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		_, _, err = back.Apply(ctx, home)
		var notWritten *catalog.NotWritten
		if errors.As(err, &notWritten) != on || !on && err != nil {
			t.Errorf("comes back on %t: %v", on, err)
		}
		if _, there := home.items[kind.key]; there == on {
			t.Errorf("comes back on %t: the automation is there %t", on, there)
		}
	}
}

func TestUndoOfADeletedAutomationThatComesBackOnDeletesItAgain(t *testing.T) {
	t.Parallel()
	kind := editorKinds[2]
	change, home := deleted(t, kind, func(h *editorHome) { h.comesBackOn = true })
	back, err := revert(t, kind, change, home, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := back.Apply(context.Background(), home); err == nil || !strings.Contains(err.Error(), "deleted again") {
		t.Errorf("%v, want the automation deleted again", err)
	}
	if _, ok := home.items[kind.key]; ok {
		t.Error("the automation that came back on is still there")
	}
}

// No delete tool declares a write of the entity registry: an undo relies
// on what Core gives back and never sets labels, an entity id or who
// disabled or hid it (ADR 0006).
func TestDeleteToolsDeclareNoRegistryWrite(t *testing.T) {
	t.Parallel()
	for _, kind := range editorKinds {
		tool, _ := catalog.Lookup(kind.domain + "_delete")
		for _, e := range catalog.Strings(tool.Endpoints) {
			if strings.Contains(e, "_registry/") && !strings.Contains(e, "/get") && !strings.Contains(e, "/list") {
				t.Errorf("%s declares %s", tool.Name, e)
			}
		}
	}
}

func (*editorHome) Text(context.Context, string, string, catalog.Query) (catalog.Text, error) {
	return catalog.Text{}, errors.New("no text read here")
}

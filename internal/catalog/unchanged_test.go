// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
)

// editedCase is a change of an object, planned forward or as the undo of
// one, and an edit of the object by someone else.
type editedCase struct {
	name string
	tool string
	// args plans the call; empty plans the undo of rec.
	args string
	rec  catalog.Recorded
	// home returns a Home Assistant, the edit, and what it was sent that
	// writes.
	home func() (catalog.Core, func(), func() []string)
}

func editedCases() []editedCase {
	scenes := func() (catalog.Core, func(), func() []string) {
		h := newSceneHome()
		return h, func() {
			h.scenes["1700000000"] = `{"id":"1700000000","name":"Edited","entities":{"light.a":"off"}}`
		}, h.writes
	}
	scripts := func() (catalog.Core, func(), func() []string) {
		h := newScriptHome()
		return h, func() {
			h.scripts["good_night"] = `{"alias":"Edited","sequence":[{"action":"light.turn_off","target":{"entity_id":"light.a"}}]}`
		}, h.writes
	}
	automations := func() (catalog.Core, func(), func() []string) {
		h := newAutomationHome()
		return h, func() {
			h.automations["1700000000000"] = `{"id":"1700000000000","alias":"Edited","triggers":[],"actions":[]}`
		}, h.writes
	}
	editors := func(kind editorKind) func() (catalog.Core, func(), func() []string) {
		return func() (catalog.Core, func(), func() []string) {
			h := newEditorHome(kind)
			return h, func() { h.items[kind.key] = h.withID(`{"alias":"Edited"}`) }, func() []string {
				return slices.DeleteFunc(slices.Clone(h.sent), func(s string) bool { return s != "DELETE "+kind.path && s != "POST "+kind.path })
			}
		}
	}
	helpers := func() (catalog.Core, func(), func() []string) {
		h := newHelperHome()
		return h, func() { h.items[1] = map[string]any{"id": "party", "name": "Edited"} }, h.writes
	}
	registries := func() (catalog.Core, func(), func() []string) {
		h := newRegistryHome()
		return h, func() {
			h.areas[1]["icon"] = "mdi:pencil"
			h.labels[1]["icon"] = "mdi:pencil"
			h.entities[0]["icon"] = "mdi:pencil"
		}, h.writes
	}
	raw := func(s string) json.RawMessage { return json.RawMessage(s) }
	return []editedCase{
		{name: "scene", tool: "scene_update", args: `{"entity_id":"scene.evening","name":"x"}`, home: scenes},
		{name: "undo of a scene's change", tool: "scene_update", rec: catalog.Recorded{Object: "scene.evening", Key: "1700000000", Before: raw(`{"name":"Old","entities":{"light.a":"on"}}`)}, home: scenes},
		{name: "undo of a scene's change that holds its id", tool: "scene_update", rec: catalog.Recorded{Object: "scene.evening", Before: raw(`{"id":"1700000000","name":"Old","entities":{"light.a":"on"}}`)}, home: scenes},
		{name: "undo of a scene's creation", tool: "scene_create", rec: catalog.Recorded{Object: "scene.evening", Key: "1700000000"}, home: scenes},
		{name: "scene's deletion", tool: "scene_delete", args: `{"entity_id":"scene.evening_x7"}`, home: editors(editorKinds[0])},
		{name: "script", tool: "script_update", args: `{"entity_id":"script.good_night","name":"x"}`, home: scripts},
		{name: "undo of a script's change", tool: "script_update", rec: catalog.Recorded{Object: "script.good_night", Key: "good_night", Before: raw(storedScript)}, home: scripts},
		{name: "undo of a script's creation", tool: "script_create", rec: catalog.Recorded{Object: "script.good_night", Key: "good_night"}, home: scripts},
		{name: "script's deletion", tool: "script_delete", args: `{"entity_id":"script.evening_x7"}`, home: editors(editorKinds[1])},
		{name: "automation", tool: "automation_update", args: `{"entity_id":"automation.porch_light","name":"x"}`, home: automations},
		{name: "undo of an automation's change", tool: "automation_update", rec: catalog.Recorded{Object: "automation.porch_light", Key: "1700000000000", Before: raw(heldAutomation)}, home: automations},
		{name: "undo of an automation's creation", tool: "automation_create", rec: catalog.Recorded{Object: "automation.porch_light", Key: "1700000000000"}, home: automations},
		{name: "automation's deletion", tool: "automation_delete", args: `{"entity_id":"automation.evening_x7"}`, home: editors(editorKinds[2])},
		{name: "helper", tool: "input_boolean_update", args: `{"entity_id":"input_boolean.party","name":"x"}`, home: helpers},
		{name: "undo of a helper's change", tool: "input_boolean_update", rec: catalog.Recorded{Object: "input_boolean.party", Before: raw(`{"name":"Old"}`)}, home: helpers},
		{name: "helper's deletion", tool: "input_boolean_delete", args: `{"entity_id":"input_boolean.party"}`, home: helpers},
		{name: "undo of a helper's creation", tool: "input_boolean_create", rec: catalog.Recorded{Object: "input_boolean.party"}, home: helpers},
		{name: "undo of a helper's creation by its id", tool: "input_boolean_create", rec: catalog.Recorded{Key: "party"}, home: helpers},
		{name: "area", tool: "area_update", args: `{"area_id":"attic","name":"x"}`, home: registries},
		{name: "undo of an area's change", tool: "area_update", rec: catalog.Recorded{Object: "attic", Before: raw(`{"name":"Old"}`)}, home: registries},
		{name: "undo of an area's creation", tool: "area_create", rec: catalog.Recorded{Object: "attic"}, home: registries},
		{name: "label", tool: "label_update", args: `{"label_id":"spare","name":"x"}`, home: registries},
		{name: "undo of a label's change", tool: "label_update", rec: catalog.Recorded{Object: "spare", Before: raw(`{"name":"Old"}`)}, home: registries},
		{name: "undo of a label's creation", tool: "label_create", rec: catalog.Recorded{Object: "spare"}, home: registries},
		{name: "entity", tool: "entity_update", args: `{"entity_id":"light.desk","name":"x"}`, home: registries},
		{name: "undo of an entity's change", tool: "entity_update", rec: catalog.Recorded{Object: "light.desk", Before: raw(`{"name":"Old"}`)}, home: registries},
	}
}

// Home Assistant's writes have no check of their own: an object someone
// changed between the plan and the write is read again and left as it is,
// forward and on the way back. The control: the same change of an object
// nobody touched is written.
func TestNoWriteReplacesWhatChangedSinceThePlan(t *testing.T) {
	t.Parallel()
	for _, c := range editedCases() {
		for _, edited := range []bool{true, false} {
			undo := c.args == ""
			core, edit, writes := c.home()
			tool, _ := catalog.Lookup(c.tool)
			held := declared(t, c.tool, core, undo)
			var change catalog.Change
			var err error
			if undo {
				change, err = tool.Revert(context.Background(), held, c.rec)
			} else {
				change, err = tool.Plan(context.Background(), held, json.RawMessage(c.args))
			}
			if err != nil {
				t.Errorf("%s: plan: %v", c.name, err)
				continue
			}
			if edited {
				edit()
			}
			_, _, err = change.Apply(context.Background(), held)
			var notWritten *catalog.NotWritten
			if errors.As(err, &notWritten) != edited || !edited && err != nil {
				t.Errorf("%s, edited %t: apply: %v", c.name, edited, err)
			}
			if got := writes(); (len(got) == 0) != edited {
				t.Errorf("%s, edited %t: wrote %v", c.name, edited, got)
			}
		}
	}
}

// The undo of a deletion replaces nothing either: a key that is held again
// by the time of the write is left alone.
func TestUndoOfADeletionWritesNothingOverAnObjectThatIsThereAgain(t *testing.T) {
	t.Parallel()
	for _, kind := range editorKinds {
		change, home := deleted(t, kind, nil)
		back, err := revert(t, kind, change, home, 0)
		if err != nil {
			t.Fatal(err)
		}
		home.items[kind.key] = home.withID(`{"alias":"Another"}`)
		home.sent = nil
		_, _, err = back.Apply(context.Background(), home)
		var notWritten *catalog.NotWritten
		if !errors.As(err, &notWritten) || slices.Contains(home.sent, "POST "+kind.path) {
			t.Errorf("%s: %v, sent %v; want nothing written", kind.domain, err, home.sent)
		}
	}
}

// An entity id can be given to another entity once it is free. The undo of a
// change knows the object by what Home Assistant gives once, and leaves
// another one under the same id alone although it reads the same. A change
// recorded without it is taken back as before.
func TestUndoLeavesAnotherObjectUnderTheSameIDAlone(t *testing.T) {
	t.Parallel()
	helpers := newHelperHome()
	helpers.registry[1]["id"] = "reg-party"
	forward, err := plan(t, helpers, "input_boolean_update", `{"entity_id":"input_boolean.party","name":"x"}`)
	if err != nil || forward.Identity == "" {
		t.Fatalf("a helper's change has the identity %q (%v)", forward.Identity, err)
	}
	registries := newRegistryHome()
	registries.entities[0]["id"] = "reg-desk"
	renamed, err := registryPlan(t, registries, "entity_update", `{"entity_id":"light.desk","name":"x"}`)
	if err != nil || renamed.Identity == "" {
		t.Fatalf("an entity's change has the identity %q (%v)", renamed.Identity, err)
	}
	for _, c := range []struct {
		name, tool string
		core       catalog.Core
		rec        catalog.Recorded
		swap       func()
	}{
		{
			"helper", "input_boolean_update", helpers,
			catalog.Recorded{Object: "input_boolean.party", Before: json.RawMessage(`{"name":"Old"}`), Identity: forward.Identity},
			func() { helpers.registry[1]["id"] = "reg-other" },
		},
		{
			"entity", "entity_update", registries,
			catalog.Recorded{Object: "light.desk", Before: json.RawMessage(`{"name":"Old"}`), Identity: renamed.Identity},
			func() { registries.entities[0]["id"] = "reg-other" },
		},
	} {
		tool, _ := catalog.Lookup(c.tool)
		planned, err := tool.Revert(context.Background(), c.core, c.rec)
		if err != nil {
			t.Fatalf("%s: the undo of the object's own change: %v", c.name, err)
		}
		c.swap()
		if _, err := tool.Revert(context.Background(), c.core, c.rec); !errors.Is(err, catalog.ErrGone) {
			t.Errorf("%s: the undo over another object: %v", c.name, err)
		}
		var notWritten *catalog.NotWritten
		if _, _, err := planned.Apply(context.Background(), c.core); !errors.As(err, &notWritten) {
			t.Errorf("%s: the undo planned before another object took the id: %v", c.name, err)
		}
		c.rec.Identity = ""
		if _, err := tool.Revert(context.Background(), c.core, c.rec); err != nil {
			t.Errorf("%s: a change recorded without an identity: %v", c.name, err)
		}
	}
}

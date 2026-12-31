// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
)

// textCases are calls that write a name or a text, with TEXT where it
// stands.
var textCases = []struct {
	tool, args string
	home       func() catalog.Core
}{
	{"input_boolean_create", `{"name":"TEXT"}`, func() catalog.Core { return newHelperHome() }},
	{"input_boolean_update", `{"entity_id":"input_boolean.party","name":"TEXT"}`, func() catalog.Core { return newHelperHome() }},
	{"area_create", `{"name":"TEXT"}`, func() catalog.Core { return newRegistryHome() }},
	{"area_create", `{"name":"Den","aliases":["TEXT"]}`, func() catalog.Core { return newRegistryHome() }},
	{"area_update", `{"area_id":"attic","aliases":["TEXT"]}`, func() catalog.Core { return newRegistryHome() }},
	{"label_create", `{"name":"x","description":"TEXT"}`, func() catalog.Core { return newRegistryHome() }},
	{"label_update", `{"label_id":"spare","name":"TEXT"}`, func() catalog.Core { return newRegistryHome() }},
	{"entity_update", `{"entity_id":"light.desk","name":"TEXT"}`, func() catalog.Core { return newRegistryHome() }},
	{"scene_create", `{"name":"TEXT","entities":{"light.a":"on"}}`, func() catalog.Core { return newSceneHome() }},
	{"scene_update", `{"entity_id":"scene.evening","name":"TEXT"}`, func() catalog.Core { return newSceneHome() }},
	{"script_create", `{"object_id":"x","name":"TEXT","sequence":[{"delay":1}]}`, func() catalog.Core { return newScriptHome() }},
	{"script_update", `{"entity_id":"script.good_night","description":"TEXT"}`, func() catalog.Core { return newScriptHome() }},
	{"automation_create", `{"name":"TEXT","triggers":[{}],"actions":[{}]}`, func() catalog.Core { return newAutomationHome() }},
	{"automation_update", `{"entity_id":"automation.porch_light","description":"TEXT"}`, func() catalog.Core { return newAutomationHome() }},
	{"dashboard_create", `{"url_path":"a-b","title":"TEXT","config":{"views":[]}}`, func() catalog.Core { return newLovelaceHome() }},
	{"dashboard_update", `{"url_path":"airlock-energy","title":"TEXT"}`, func() catalog.Core { return newLovelaceHome() }},
	{
		"dashboard_save", `{"url_path":"airlock-energy","config":{"views":[{"title":"x","type":"masonry","cards":[{"type":"heading","heading":"TEXT"}]}]}}`,
		func() catalog.Core { return newLovelaceHome() },
	},
}

// A name or a text a client writes holds only what is seen where it is
// shown: no character without a form, none that turns the text around it.
// The controls: umlauts, other scripts, and an emoji with the characters it
// is written with.
func TestNewNamesAndTextsHoldOnlyWhatIsSeen(t *testing.T) {
	t.Parallel()
	for _, c := range textCases {
		tool, _ := catalog.Lookup(c.tool)
		for _, hidden := range []string{"\u202e", "\u200b", "\u2066", "\u00ad", "\ufeff", "\ue000", "\u2800", "\U000e0041", "\ufe0f"} {
			args, _ := json.Marshal("Li" + hidden + "ght")
			_, err := tool.Plan(context.Background(), c.home(), json.RawMessage(strings.ReplaceAll(c.args, `"TEXT"`, string(args))))
			if err == nil {
				t.Errorf("%s %s: accepted %+q", c.tool, c.args, hidden)
			}
		}
		for _, seen := range []string{"Küche Süd – 21 °C", "台所", "Кухня", "🏠", "👩‍👩‍👧 ❤️", "1️⃣", "👋🏽"} {
			if _, err := tool.Plan(context.Background(), c.home(), json.RawMessage(strings.ReplaceAll(c.args, "TEXT", seen))); err != nil {
				t.Errorf("%s %s: refused %q: %v", c.tool, c.args, seen, err)
			}
		}
	}
}

// What the owner's own object holds already may stay: a change that leaves
// it, or repeats it, is planned, and so is the undo that writes it back.
func TestATextTheObjectHoldsAlreadyMayStay(t *testing.T) {
	t.Parallel()
	const held = "Gu\u200best\u202e"
	helpers := newHelperHome()
	helpers.items[1]["name"] = held
	raw, _ := json.Marshal(held)
	if _, err := plan(t, helpers, "input_boolean_update", `{"entity_id":"input_boolean.party","icon":"mdi:star","name":`+string(raw)+`}`); err != nil {
		t.Errorf("a helper's name that stays: %v", err)
	}
	registries := newRegistryHome()
	registries.areas[1]["name"] = held
	if _, err := registryPlan(t, registries, "area_update", `{"area_id":"attic","icon":"mdi:star"}`); err != nil {
		t.Errorf("an area's name that is not named: %v", err)
	}
	if _, err := registryRevert(t, newRegistryHome(), "area_update", "attic", `{"name":`+string(raw)+`}`, `{}`); err != nil {
		t.Errorf("the undo writes back what stood there: %v", err)
	}
}

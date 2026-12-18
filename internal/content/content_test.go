// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package content_test

import (
	"encoding/json"
	"reflect"
	"slices"
	"strconv"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/content"
)

func TestSceneNamesEachEntityOnceSorted(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		scene string
		want  []string
	}{
		{
			"a scene with every key",
			`{"id":"abc","name":"Evening","icon":"mdi:sofa","entities":{"light.a":"on","input_boolean.b":true,"cover.c":{"state":"open","current_position":40}},"metadata":{"light.a":{"entity_only":true}}}`,
			[]string{"cover.c", "input_boolean.b", "light.a"},
		},
		{
			"a scene of a name and its entities",
			`{"name":"Morning","entities":{"switch.z":false,"light.y":"off"}}`,
			[]string{"light.y", "switch.z"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			named, refusal := content.Scene(json.RawMessage(tc.scene))
			if refusal != nil {
				t.Fatalf("Scene refused: %v", refusal)
			}
			if !slices.Equal(named.Control, tc.want) {
				t.Errorf("Control = %v, want %v", named.Control, tc.want)
			}
		})
	}
}

// scene wraps entities into a scene that is otherwise accepted.
func scene(entities string) string {
	return `{"name":"Evening","entities":` + entities + `}`
}

func TestSceneRefusesWhatItCannotReadAndSaysWhere(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		scene string
		place string
	}{
		{"a list", `[]`, ""},
		{"a string", `"x"`, ""},
		{"a key a scene does not have", `{"name":"a","entities":{},"variables":{}}`, strconv.Quote("variables")},
		{"no entities", `{"name":"a"}`, "entities"},
		{"entities that are a list", scene(`[]`), "entities"},
		{"an entity id in upper case", scene(`{"Light.a":"on"}`), `entities["Light.a"]`},
		{"an entity id with a comma", scene(`{"light.a,light.b":"on"}`), `entities["light.a,light.b"]`},
		{"an entity id with a space", scene(`{"light.a b":"on"}`), `entities["light.a b"]`},
		{"an entity id without a dot", scene(`{"light_a":"on"}`), `entities["light_a"]`},
		{"the entity id all", scene(`{"all":"on"}`), `entities["all"]`},
		{"a script", scene(`{"script.x":"on"}`), `entities["script.x"]`},
		{"an automation", scene(`{"automation.x":"on"}`), `entities["automation.x"]`},
		{"a scene", scene(`{"scene.x":"on"}`), `entities["scene.x"]`},
		{"a group", scene(`{"group.x":"on"}`), `entities["group.x"]`},
		{"a state that is a number", scene(`{"light.a":1}`), `entities["light.a"]`},
		{"a state that is null", scene(`{"light.a":null}`), `entities["light.a"]`},
		{"a state that is a list", scene(`{"light.a":["on"]}`), `entities["light.a"]`},
		{"an entry without a state", scene(`{"light.a":{"brightness":10}}`), `entities["light.a"]`},
		{"an entry whose state is a number", scene(`{"light.a":{"state":1}}`), `entities["light.a"].state`},
		{"a template in the name", `{"name":"{{ x }}","entities":{"light.a":"on"}}`, "name"},
		{"a statement template in a state", scene(`{"light.a":"{% if x %}on{% endif %}"}`), `entities["light.a"]`},
		{"a comment template in a state of an object", scene(`{"light.a":{"state":"on{# x #}"}}`), `entities["light.a"]["state"]`},
		{"a template in an attribute list item", scene(`{"light.a":{"state":"on","effect_list":["a","{{ x }}"]}}`), `entities["light.a"]["effect_list"][1]`},
		{"a template in an attribute key", scene(`{"light.a":{"state":"on","{{ x }}":1}}`), `entities["light.a"]["{{ x }}"]`},
		{"a template in the metadata", `{"name":"a","entities":{"light.a":"on"},"metadata":{"light.a":{"note":"{% x %}"}}}`, `metadata["light.a"]["note"]`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			named, refusal := content.Scene(json.RawMessage(tc.scene))
			if refusal == nil {
				t.Fatalf("Scene accepted %s with %v", tc.scene, named.Control)
			}
			if refusal.Place != tc.place {
				t.Errorf("Place = %q, want %q (reason %q)", refusal.Place, tc.place, refusal.Reason)
			}
			if refusal.Reason == "" {
				t.Error("Reason is empty")
			}
			if named.Control != nil {
				t.Errorf("Control = %v alongside a refusal", named.Control)
			}
		})
	}
}

func TestSceneRefusesAKeyGivenTwice(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		scene string
	}{
		{"at the top", `{"name":"a","name":"b","entities":{}}`},
		{"among the entities", scene(`{"light.a":"on","light.a":"off"}`)},
		{"inside an entity's entry", scene(`{"light.a":{"state":"on","state":"off"}}`)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, refusal := content.Scene(json.RawMessage(tc.scene)); refusal == nil {
				t.Fatalf("Scene accepted %s", tc.scene)
			}
		})
	}
}

func TestRefusalErrorJoinsPlaceAndReason(t *testing.T) {
	t.Parallel()
	cases := []struct {
		refusal content.Refusal
		want    string
	}{
		{content.Refusal{Place: `entities["light.a"]`, Reason: "why"}, `entities["light.a"]: why`},
		{content.Refusal{Reason: "why"}, "why"},
	}
	for _, tc := range cases {
		if got := tc.refusal.Error(); got != tc.want {
			t.Errorf("Error() = %q, want %q", got, tc.want)
		}
	}
}

// A scene's media player carries no attribute Core reproduces through a
// service no tool calls, whatever its state: Core applies none to a player
// turned off, but a later edit of the state alone would (ADR 0031). A
// source, a volume and a mute are refused when not of the kind the tool
// sends; a mute is read since ADR 0034 gave it a tool.
// Every other attribute stays open: Core ignores it.
func TestSceneRefusesWhatAMediaPlayerHasNoToolFor(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		entry string
		place string
	}{
		{"a sound mode that is a number", `{"state":"on","sound_mode":1}`, `entities["media_player.tv"].sound_mode`},
		{"a media content", `{"state":"playing","media_content_type":"music","media_content_id":"x"}`, `entities["media_player.tv"].media_content_id`},
		{"a media content type alone", `{"state":"playing","media_content_type":"music"}`, `entities["media_player.tv"].media_content_type`},
		{"a mute that is a word", `{"state":"on","is_volume_muted":"on"}`, `entities["media_player.tv"].is_volume_muted`},
		{"a source that is a number", `{"state":"on","source":1}`, `entities["media_player.tv"].source`},
		{"a source that is null", `{"state":"on","source":null}`, `entities["media_player.tv"].source`},
		{"a volume that is a string", `{"state":"on","volume_level":"0.4"}`, `entities["media_player.tv"].volume_level`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			named, refusal := content.Scene(json.RawMessage(scene(`{"light.a":"on","media_player.tv":` + tc.entry + `}`)))
			if refusal == nil {
				t.Fatalf("Scene accepted %s with %+v", tc.entry, named)
			}
			if refusal.Place != tc.place {
				t.Errorf("Place = %q, want %q (reason %q)", refusal.Place, tc.place, refusal.Reason)
			}
			if named.Control != nil || named.Sources != nil {
				t.Errorf("Named = %+v alongside a refusal", named)
			}
		})
	}
	// The same attributes on another domain are Core's to ignore, and a
	// player's other attributes are too.
	for _, entities := range []string{
		`{"light.a":{"state":"on","is_volume_muted":true,"sound_mode":"x","media_content_id":"x"}}`,
		`{"media_player.tv":{"state":"on","volume_level":0.4,"friendly_name":"TV","supported_features":1}}`,
		`{"media_player.tv":"off"}`,
		// A mute is what volume_mute sets (ADR 0034, M5).
		`{"media_player.tv":{"state":"on","is_volume_muted":true}}`,
		`{"media_player.tv":{"state":"off","is_volume_muted":false}}`,
	} {
		if named, refusal := content.Scene(json.RawMessage(scene(entities))); refusal != nil {
			t.Errorf("Scene refused %s: %+v", entities, refusal)
		} else if named.Sources != nil {
			t.Errorf("Sources = %v for %s, which sets none", named.Sources, entities)
		}
	}
}

// A scene's media player's source is returned for the gate to answer from
// the player's list, at its own place, one per player, sorted by player;
// the player is decided for control as every member is (ADR 0031).
func TestSceneReturnsTheSourceItSets(t *testing.T) {
	t.Parallel()
	named, refusal := content.Scene(json.RawMessage(scene(`{
		"media_player.tv":{"state":"on","source":"HDMI 1","volume_level":0.4},
		"media_player.radio":{"state":"playing","source":"FM"},
		"light.a":{"state":"on","source":"not a player's"}}`)))
	if refusal != nil {
		t.Fatalf("refused: %+v", refusal)
	}
	want := []content.Source{
		{Entity: "media_player.radio", Source: "FM", Place: `entities["media_player.radio"].source`},
		{Entity: "media_player.tv", Source: "HDMI 1", Place: `entities["media_player.tv"].source`},
	}
	if !reflect.DeepEqual(named.Sources, want) {
		t.Errorf("Sources = %+v, want %+v", named.Sources, want)
	}
	if wantControl := []string{"light.a", "media_player.radio", "media_player.tv"}; !reflect.DeepEqual(named.Control, wantControl) {
		t.Errorf("Control = %v, want %v", named.Control, wantControl)
	}
}

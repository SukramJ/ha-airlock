// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package content_test

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/content"
)

// sceneOf checks a scene of the one entry given.
func sceneOf(id, entry string) (content.Named, *content.Refusal) {
	return content.Scene(json.RawMessage(scene(`{"` + id + `":` + entry + `}`)))
}

// A scene's state or attribute that Core reproduces through a service no
// tool calls, or with a key no tool sends, is refused at its place, as a
// script's call of it is (ADR 0032, T11). The control: what Core
// reproduces through the tools' services passes, the eleven of ADR 0032's
// tools and the domains of ADR 0033 among them; of these, a state or a
// value the tool would not send in that form is refused (N12).
func TestSceneRefusesWhatNoToolCalls(t *testing.T) {
	t.Parallel()
	refused := []struct {
		name, id, entry, place string
	}{
		{"a panel triggered", "alarm_control_panel.house", `"triggered"`, `entities["alarm_control_panel.house"]`},
		{"a panel armed with bypass", "alarm_control_panel.house", `{"state":"armed_custom_bypass"}`, `entities["alarm_control_panel.house"].state`},
		{"a counter's state Core would ignore", "counter.cups", `"seven"`, `entities["counter.cups"]`},
		{"a counter's state with a fraction", "counter.cups", `"7.5"`, `entities["counter.cups"]`},
		{"a counter's signed state Core's isdigit refuses", "counter.cups", `"-1"`, `entities["counter.cups"]`},
		{"a timer's duration in seconds", "timer.tea", `{"state":"active","duration":300}`, `entities["timer.tea"].duration`},
		{"a timer's signed duration", "timer.tea", `{"state":"active","duration":"-0:05:00"}`, `entities["timer.tea"].duration`},
		{"a date of no form the helper writes", "input_datetime.wake", `"7:00"`, `entities["input_datetime.wake"]`},
		{"a date that is not one", "input_datetime.wake", `"2026-02-30"`, `entities["input_datetime.wake"]`},
		{"a number Python's float takes and the tool cannot send, of a number entity", "number.level", `"nan"`, `entities["number.level"]`},
		{"a water heater's temperature as text Core's float takes", "water_heater.tank", `{"state":"eco","temperature":"nan"}`, `entities["water_heater.tank"].temperature`},
		{"an away mode Core's boolean takes and the state never writes", "water_heater.tank", `{"state":"eco","away_mode":"yes"}`, `entities["water_heater.tank"].away_mode`},
		{"a climate range", "climate.hall", `{"state":"heat_cool","target_temp_high":24}`, `entities["climate.hall"].target_temp_high`},
		{"an alert", "alert.door", `"off"`, `entities["alert.door"]`},
		{"a number Python's float takes and the tool cannot send", "input_number.level", `"nan"`, `entities["input_number.level"]`},
		{"a number with an exponent", "input_number.level", `{"state":"1e3"}`, `entities["input_number.level"].state`},
		{"a preset that is a number", "climate.hall", `{"state":"heat","preset_mode":1}`, `entities["climate.hall"].preset_mode`},
		{"a direction Core's two do not hold", "fan.ceiling", `{"state":"on","direction":"left"}`, `entities["fan.ceiling"].direction`},
		{"a tilt that is text", "cover.blind", `{"state":"open","current_tilt_position":"50"}`, `entities["cover.blind"].current_tilt_position`},
		{"a mute as text", "media_player.tv", `{"state":"on","is_volume_muted":"true"}`, `entities["media_player.tv"].is_volume_muted`},
	}
	for _, tc := range refused {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			named, refusal := sceneOf(tc.id, tc.entry)
			if refusal == nil {
				t.Fatalf("Scene accepted %s %s with %+v", tc.id, tc.entry, named)
			}
			if refusal.Place != tc.place {
				t.Errorf("Place = %q, want %q (reason %q)", refusal.Place, tc.place, refusal.Reason)
			}
		})
	}
	for _, c := range []struct{ id, entry string }{
		{"climate.hall", `{"state":"heat","temperature":21,"preset_mode":"eco","fan_mode":"low","swing_mode":"on","swing_horizontal_mode":"off","humidity":40,"hvac_modes":["heat"]}`},
		{"fan.ceiling", `{"state":"on","percentage":50,"preset_mode":"breeze","direction":"reverse","oscillating":true}`},
		{"humidifier.bedroom", `{"state":"on","mode":"eco","humidity":45}`},
		{"cover.blind", `{"state":"open","current_position":80,"current_tilt_position":40}`},
		{"cover.blind", `"closed"`},
		{"light.desk", `{"state":"on","brightness":120,"color_mode":"hs","hs_color":[30,80],"effect":"none"}`},
		{"input_number.level", `"3"`},
		{"input_number.level", `"-2.5"`},
		{"input_select.mode", `"eco"`},
		{"alarm_control_panel.house", `"armed_away"`},
		{"lock.front", `"locked"`},
		{"media_player.tv", `{"state":"playing","volume_level":0.4}`},
		{"timer.tea", `"unavailable"`},
		{"switch.fan", `"unknown"`},
		{"counter.cups", `"unknown"`},
		{"number.level", `"unavailable"`},
		{"counter.cups", `"7"`},
		{"timer.tea", `"active"`},
		{"timer.tea", `{"state":"active","duration":"0:05:00"}`},
		{"timer.tea", `{"state":"unavailable","duration":"00:05:00"}`},
		{"input_text.note", `"hello"`},
		{"text.note", `"hello"`},
		{"input_datetime.wake", `"07:00:00"`},
		{"input_datetime.wake", `"2026-12-20"`},
		{"input_datetime.wake", `"2026-12-20 07:00:00"`},
		{"number.level", `"3"`},
		{"number.level", `"-0.5"`},
		{"select.mode", `"eco"`},
		{"remote.tv", `true`},
		{"vacuum.robot", `"cleaning"`},
		{"vacuum.robot", `{"state":"docked","fan_speed":"max"}`},
		{"water_heater.tank", `"eco"`},
		{"water_heater.tank", `{"state":"on","temperature":55,"away_mode":"on"}`},
		{"water_heater.tank", `{"state":"off","away_mode":false}`},
		{"input_number.level", `{"state":"unknown"}`},
	} {
		if _, refusal := sceneOf(c.id, c.entry); refusal != nil {
			t.Errorf("Scene refused %s %s: %+v", c.id, c.entry, refusal)
		}
	}
}

// A scene's entity of a domain Core's reproduce may reach through an
// integration the check has not read, a custom integration's, is refused
// (ADR 0032, T15); one of a domain Core ships without the platform passes,
// as Core calls nothing for it.
func TestSceneOfAnUnreadDomainIsRefused(t *testing.T) {
	t.Parallel()
	if named, refusal := sceneOf("my_integration.thing", `"on"`); refusal == nil || refusal.Place != `entities["my_integration.thing"]` {
		t.Fatalf("Scene = %+v, %+v; want a refusal at the entity", named, refusal)
	}
	for _, id := range []string{"sensor.outside", "valve.garden", "input_button.ring", "binary_sensor.door"} {
		if _, refusal := sceneOf(id, `"on"`); refusal != nil {
			t.Errorf("Scene refused %s: %+v", id, refusal)
		}
	}
}

// A null attribute is read as Core reads it (ADR 0032, T17): absent where
// Core tests it is not None, a call without the key where Core drops the
// None from the data, the value itself elsewhere, which the tool's kind
// then refuses.
func TestSceneNullAttributeIsReadAsCoreReadsIt(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		id, entry string
		refused   bool
	}{
		{"climate.hall", `{"state":"heat","target_temp_high":null,"target_temp_low":null,"preset_mode":null}`, false},
		{"climate.hall", `{"state":"heat","humidity":null}`, false},
		{"cover.blind", `{"state":"open","current_position":null}`, false},
		{"fan.ceiling", `{"state":"on","percentage":null,"preset_mode":null}`, false},
		{"water_heater.tank", `{"state":"unknown","temperature":null,"away_mode":null}`, false},
		{"fan.ceiling", `{"state":"on","direction":null}`, true},
		{"fan.ceiling", `{"state":"on","oscillating":null}`, true},
		{"humidifier.bedroom", `{"state":"on","mode":null}`, true},
		{"timer.tea", `{"state":"unknown","duration":null}`, true},
	} {
		_, refusal := sceneOf(c.id, c.entry)
		if (refusal != nil) != c.refused {
			t.Errorf("Scene(%s %s) refusal %+v, want refused %t", c.id, c.entry, refusal, c.refused)
		}
	}
}

// A dropdown helper's options are returned for the gate to answer from
// the helper's own list, in their order, at their place (ADR 0032, T13);
// options that are not a list of text are refused.
func TestSceneReturnsTheOptionsItSets(t *testing.T) {
	t.Parallel()
	named, refusal := content.Scene(json.RawMessage(scene(`{
		"input_select.mode":{"state":"b","options":["b","a"]},
		"input_select.other":"a",
		"light.a":{"state":"on","options":["not a helper's"]}}`)))
	if refusal != nil {
		t.Fatalf("refused: %+v", refusal)
	}
	want := []content.Options{{Entity: "input_select.mode", Options: []string{"b", "a"}, Place: `entities["input_select.mode"].options`}}
	if !reflect.DeepEqual(named.Options, want) {
		t.Errorf("Options = %+v, want %+v", named.Options, want)
	}
	for _, bad := range []string{`[]`, `[1]`, `"a"`, `null`} {
		if _, refusal := sceneOf("input_select.mode", `{"state":"a","options":`+bad+`}`); refusal == nil ||
			refusal.Place != `entities["input_select.mode"].options` {
			t.Errorf("options %s: refusal %+v", bad, refusal)
		}
	}
}

// A select entity's state is the call of select.select_option, a tool's
// service since ADR 0033: decided by the rules, never answered by the
// gate (N13). The scene's own options attribute of a select is not read,
// as Core does not read it.
func TestSceneOfASelectSetsItsStateThroughTheTool(t *testing.T) {
	t.Parallel()
	named, refusal := content.Scene(json.RawMessage(scene(`{
		"select.effect":{"state":"unknown","options":["blink","candle"],"friendly_name":"Effect"},
		"select.mode":true,
		"light.a":"on"}`)))
	if refusal != nil {
		t.Fatalf("refused: %+v", refusal)
	}
	if len(named.Options) != 0 || !reflect.DeepEqual(named.Control, []string{"light.a", "select.effect", "select.mode"}) {
		t.Errorf("Options = %+v, Control = %v; want the three entities decided by the rules", named.Options, named.Control)
	}
}

// A run reads a scene's entries from the scene editor's file only where a
// member's domain can reach what the rules over the entity alone do not
// decide (ADR 0032, T19): a service no tool calls, a key no tool sends, or
// what the gate answers. A scene of switches, lights and helpers that only
// reach the tools' services is read from its state alone.
func TestSceneEntryDecidesWhereTheRulesAloneCannot(t *testing.T) {
	t.Parallel()
	byEntry := []string{
		"alarm_control_panel", "alert", "automation", "climate", "counter", "group", "input_datetime", "input_select",
		"input_number", "media_player", "number", "scene", "script", "water_heater", "my_custom_domain",
	}
	// The domains of ADR 0033 whose every state and value any form
	// Core takes reaches a tool's service (N14).
	byState := []string{
		"cover", "fan", "humidifier", "input_boolean", "light", "lock", "switch", "sensor", "button",
		"select", "text", "input_text", "timer", "vacuum", "remote",
	}
	for _, d := range byEntry {
		if !content.SceneEntryDecides(d + ".x") {
			t.Errorf("%s: read from the state alone", d)
		}
	}
	for _, d := range byState {
		if content.SceneEntryDecides(d + ".x") {
			t.Errorf("%s: read from the file", d)
		}
	}
}

// A state Core's reproduce of the domain did not name when the table was
// read is refused at its place: another version of Home Assistant may call a
// service for it that no tool calls. The two states of an entity that has
// none are not: Home Assistant writes them itself, and calls nothing for
// them. An attribute the table does not name stays accepted, as the scene
// editor captures every attribute of an entity.
func TestSceneRefusesAStateTheTableDoesNotName(t *testing.T) {
	t.Parallel()
	for _, domain := range []string{
		"alarm_control_panel", "climate", "cover", "fan", "humidifier", "input_boolean", "light", "lock",
		"media_player", "remote", "switch", "timer", "vacuum", "water_heater", "alert",
	} {
		id := domain + ".x"
		for _, entry := range []string{`"other"`, `{"state":"other"}`, `""`} {
			place := `entities["` + id + `"]`
			if entry[0] == '{' {
				place += ".state"
			}
			if _, refusal := sceneOf(id, entry); refusal == nil || refusal.Place != place {
				t.Errorf("%s %s: refusal %+v, want one at %s", id, entry, refusal, place)
			}
		}
		for _, entry := range []string{`"unknown"`, `{"state":"unavailable","friendly_name":"X","new_attribute":1}`} {
			if _, refusal := sceneOf(id, entry); refusal != nil {
				t.Errorf("%s %s: refused: %+v", id, entry, refusal)
			}
		}
	}
	if _, refusal := sceneOf("vacuum.robot", `"on"`); refusal == nil {
		t.Error("a vacuum's state on is accepted")
	}
}

// A scene's entry for a lock, a cover or an alarm panel is returned with
// the state it sets, for the owner to be shown: the state as Home Assistant
// takes it, a cover's position and tilt beside it. A state Home Assistant
// does not reproduce sets nothing and is not returned; an entity of another
// domain is not either.
func TestSceneReturnsTheStatesAnOwnerIsShown(t *testing.T) {
	t.Parallel()
	named, refusal := content.Scene([]byte(`{"entities":{
		"lock.front":"unlocked","lock.odd":"unavailable","light.x":"on",
		"cover.garage":{"state":"open","current_position":30,"current_tilt_position":0,"friendly_name":"G"},
		"cover.blind":{"state":"closed","current_position":null},
		"alarm_control_panel.home":{"state":"disarmed"}}}`))
	if refusal != nil {
		t.Fatal(refusal)
	}
	want := []content.State{
		{Entity: "alarm_control_panel.home", State: "disarmed"},
		{Entity: "cover.blind", State: "closed"},
		{Entity: "cover.garage", State: "open", Position: "30", Tilt: "0"},
		{Entity: "lock.front", State: "unlocked"},
	}
	if !slices.Equal(named.States, want) {
		t.Fatalf("states = %+v, want %+v", named.States, want)
	}
}

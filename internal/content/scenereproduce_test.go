// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package content_test

import (
	"encoding/json"
	"reflect"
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
// tools among them.
func TestSceneRefusesWhatNoToolCalls(t *testing.T) {
	t.Parallel()
	refused := []struct {
		name, id, entry, place string
	}{
		{"a panel triggered", "alarm_control_panel.house", `"triggered"`, `entities["alarm_control_panel.house"]`},
		{"a panel armed with bypass", "alarm_control_panel.house", `{"state":"armed_custom_bypass"}`, `entities["alarm_control_panel.house"].state`},
		{"a counter's state", "counter.cups", `"7"`, `entities["counter.cups"]`},
		{"a counter's state Core would ignore", "counter.cups", `"seven"`, `entities["counter.cups"]`},
		{"a timer started", "timer.tea", `"active"`, `entities["timer.tea"]`},
		{"a timer's duration on an idle timer", "timer.tea", `{"state":"foo","duration":"0:05:00"}`, `entities["timer.tea"].duration`},
		{"a climate range", "climate.hall", `{"state":"heat_cool","target_temp_high":24}`, `entities["climate.hall"].target_temp_high`},
		{"a text", "input_text.note", `"hello"`, `entities["input_text.note"]`},
		{"a date", "input_datetime.wake", `"07:00:00"`, `entities["input_datetime.wake"]`},
		{"a number entity", "number.level", `"3"`, `entities["number.level"]`},
		{"a remote", "remote.tv", `true`, `entities["remote.tv"]`},
		{"an alert", "alert.door", `"off"`, `entities["alert.door"]`},
		{"a vacuum", "vacuum.robot", `"cleaning"`, `entities["vacuum.robot"]`},
		{"a vacuum's fan speed", "vacuum.robot", `{"state":"foo","fan_speed":"max"}`, `entities["vacuum.robot"].fan_speed`},
		{"a number Python's float takes and the tool cannot send", "input_number.level", `"nan"`, `entities["input_number.level"]`},
		{"a number with an exponent", "input_number.level", `{"state":"1e3"}`, `entities["input_number.level"].state`},
		{"a water heater", "water_heater.tank", `"eco"`, `entities["water_heater.tank"]`},
		{"a water heater's temperature", "water_heater.tank", `{"state":"foo","temperature":55}`, `entities["water_heater.tank"].temperature`},
		{"a preset that is a number", "climate.hall", `{"state":"heat","preset_mode":1}`, `entities["climate.hall"].preset_mode`},
		{"a direction Core's two do not hold", "fan.ceiling", `{"state":"on","direction":"left"}`, `entities["fan.ceiling"].direction`},
		{"a tilt that is text", "cover.blind", `{"state":"open","current_tilt_position":"50"}`, `entities["cover.blind"].current_tilt_position`},
		{"a mute", "media_player.tv", `{"state":"on","is_volume_muted":true}`, `entities["media_player.tv"].is_volume_muted`},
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
		{"timer.tea", `"foo"`},
		{"switch.fan", `"foo"`},
		{"counter.cups", `"unknown"`},
		{"number.level", `"unavailable"`},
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
		{"water_heater.tank", `{"state":"foo","temperature":null,"away_mode":null}`, false},
		{"fan.ceiling", `{"state":"on","direction":null}`, true},
		{"fan.ceiling", `{"state":"on","oscillating":null}`, true},
		{"humidifier.bedroom", `{"state":"on","mode":null}`, true},
		{"timer.tea", `{"state":"foo","duration":null}`, true},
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

// A select entity's state is returned for the gate to answer from the
// entity's own options, at the state's place (ADR 0032, T24): Core sets it
// only where the live entity lists it. The scene's own options attribute
// of a select is not read, as Core does not read it.
func TestSceneReturnsTheSelectStateItSets(t *testing.T) {
	t.Parallel()
	named, refusal := content.Scene(json.RawMessage(scene(`{
		"select.effect":{"state":"unknown","options":["blink","candle"],"friendly_name":"Effect"},
		"select.mode":true,
		"light.a":"on"}`)))
	if refusal != nil {
		t.Fatalf("refused: %+v", refusal)
	}
	want := []content.Choice{
		{Entity: "select.effect", State: "unknown", Place: `entities["select.effect"].state`},
		{Entity: "select.mode", State: "on", Place: `entities["select.mode"]`},
	}
	if !reflect.DeepEqual(named.Choices, want) || len(named.Options) != 0 {
		t.Errorf("Choices = %+v, Options = %+v, want %+v", named.Choices, named.Options, want)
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
		"input_number", "input_text", "media_player", "number", "remote", "scene", "script", "select", "text", "timer", "vacuum",
		"water_heater", "my_custom_domain",
	}
	byState := []string{"cover", "fan", "humidifier", "input_boolean", "light", "lock", "switch", "sensor", "button"}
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

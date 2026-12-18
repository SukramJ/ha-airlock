// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/phrase"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// controlCase is an R1 tool: the one service it may call, a valid value
// beside the entity as a JSON fragment (empty for a tool without one),
// and how the value is said in English.
type controlCase struct {
	domain, service, value, said string
}

// celsius are the facts of an instance in °C, as the gate reads them, and
// of a media player that lists two sources, and of a scene read whole.
var celsius = catalog.Facts{
	TemperatureUnit: phrase.Celsius, Sources: []string{"TV", "Radio"},
	Content:  &catalog.ContentFact{Platform: "homeassistant", Members: []string{"light.kitchen"}},
	TextMode: "text", Datetime: &catalog.DatetimeFact{HasDate: true}, SoundModes: []string{"Movie", "Music"},
	Light: &catalog.LightFact{Modes: []string{"color_temp", "hs"}, Features: 4, Effects: []string{"rainbow"}, MinKelvin: kelvinAt(2000), MaxKelvin: kelvinAt(6500)},
}

func kelvinAt(n int) *int { return &n }

// sentAs is the service data of a case whose value Core takes in another
// form than the client gives it: the volume, in percent, as its hundredth.
// The trigger of an automation sends what the server fixes, the client
// nothing: its conditions are checked (ADR 0026).
var sentAs = map[string]string{
	"media_player_volume_set": `"volume_level":0.4`, "automation_trigger": `"skip_condition":false`,
	"input_datetime_set_datetime": `"date":"2026-12-20"`, "light_turn_on_rgb_color": `"rgb_color":[255,136,0]`,
}

// controlCases are the R1 tools.
var controlCases = map[string]controlCase{
	"light_turn_on":                          {"light", "turn_on", ``, ""},
	"light_turn_off":                         {"light", "turn_off", ``, ""},
	"light_turn_on_brightness_pct":           {"light", "turn_on", `"brightness_pct":40`, "40% brightness"},
	"light_turn_on_color_temp_kelvin":        {"light", "turn_on", `"color_temp_kelvin":2700`, "2700\u00a0K"},
	"light_turn_on_rgb_color":                {"light", "turn_on", `"rgb_color":"#FF8800"`, "#FF8800"},
	"light_turn_on_effect":                   {"light", "turn_on", `"effect":"rainbow"`, "“rainbow”"},
	"switch_turn_on":                         {"switch", "turn_on", ``, ""},
	"switch_turn_off":                        {"switch", "turn_off", ``, ""},
	"input_boolean_turn_on":                  {"input_boolean", "turn_on", ``, ""},
	"input_boolean_turn_off":                 {"input_boolean", "turn_off", ``, ""},
	"input_number_set_value":                 {"input_number", "set_value", `"value":21.5`, "21.5"},
	"input_select_select_option":             {"input_select", "select_option", `"option":"Eco"`, "“Eco”"},
	"input_button_press":                     {"input_button", "press", ``, ""},
	"counter_increment":                      {"counter", "increment", ``, ""},
	"counter_decrement":                      {"counter", "decrement", ``, ""},
	"counter_reset":                          {"counter", "reset", ``, ""},
	"cover_open_cover":                       {"cover", "open_cover", ``, ""},
	"cover_close_cover":                      {"cover", "close_cover", ``, ""},
	"cover_stop_cover":                       {"cover", "stop_cover", ``, ""},
	"cover_set_cover_position":               {"cover", "set_cover_position", `"position":40`, "40% open"},
	"valve_open_valve":                       {"valve", "open_valve", ``, ""},
	"valve_close_valve":                      {"valve", "close_valve", ``, ""},
	"valve_stop_valve":                       {"valve", "stop_valve", ``, ""},
	"valve_set_valve_position":               {"valve", "set_valve_position", `"position":0`, "0% open"},
	"climate_turn_on":                        {"climate", "turn_on", ``, ""},
	"climate_turn_off":                       {"climate", "turn_off", ``, ""},
	"climate_set_temperature":                {"climate", "set_temperature", `"temperature":21.5`, "21.5\u00a0°C"},
	"climate_set_hvac_mode":                  {"climate", "set_hvac_mode", `"hvac_mode":"heat_cool"`, "the mode Heat/Cool"},
	"climate_set_humidity":                   {"climate", "set_humidity", `"humidity":45`, "45% humidity"},
	"fan_turn_on":                            {"fan", "turn_on", ``, ""},
	"fan_turn_off":                           {"fan", "turn_off", ``, ""},
	"fan_set_percentage":                     {"fan", "set_percentage", `"percentage":0`, "0% speed"},
	"humidifier_turn_on":                     {"humidifier", "turn_on", ``, ""},
	"humidifier_turn_off":                    {"humidifier", "turn_off", ``, ""},
	"humidifier_set_humidity":                {"humidifier", "set_humidity", `"humidity":100`, "100% humidity"},
	"climate_set_preset_mode":                {"climate", "set_preset_mode", `"preset_mode":"away"`, "the preset “away”"},
	"climate_set_fan_mode":                   {"climate", "set_fan_mode", `"fan_mode":"low"`, "“low”"},
	"climate_set_swing_mode":                 {"climate", "set_swing_mode", `"swing_mode":"on"`, "“on”"},
	"climate_set_swing_horizontal_mode":      {"climate", "set_swing_horizontal_mode", `"swing_horizontal_mode":"off"`, "“off”"},
	"fan_set_preset_mode":                    {"fan", "set_preset_mode", `"preset_mode":"auto"`, "the preset “auto”"},
	"fan_set_direction":                      {"fan", "set_direction", `"direction":"reverse"`, "reverse"},
	"fan_oscillate":                          {"fan", "oscillate", `"oscillating":true`, "oscillate"},
	"humidifier_set_mode":                    {"humidifier", "set_mode", `"mode":"eco"`, "the mode “eco”"},
	"cover_open_cover_tilt":                  {"cover", "open_cover_tilt", ``, ""},
	"cover_close_cover_tilt":                 {"cover", "close_cover_tilt", ``, ""},
	"cover_set_cover_tilt_position":          {"cover", "set_cover_tilt_position", `"tilt_position":40`, "40% open"},
	"lock_lock":                              {"lock", "lock", ``, ""},
	"lock_unlock":                            {"lock", "unlock", ``, ""},
	"lock_open":                              {"lock", "open", ``, ""},
	"alarm_control_panel_alarm_disarm":       {"alarm_control_panel", "alarm_disarm", ``, ""},
	"alarm_control_panel_alarm_arm_home":     {"alarm_control_panel", "alarm_arm_home", ``, ""},
	"alarm_control_panel_alarm_arm_away":     {"alarm_control_panel", "alarm_arm_away", ``, ""},
	"alarm_control_panel_alarm_arm_night":    {"alarm_control_panel", "alarm_arm_night", ``, ""},
	"alarm_control_panel_alarm_arm_vacation": {"alarm_control_panel", "alarm_arm_vacation", ``, ""},
	"media_player_turn_on":                   {"media_player", "turn_on", ``, ""},
	"media_player_turn_off":                  {"media_player", "turn_off", ``, ""},
	"media_player_media_play":                {"media_player", "media_play", ``, ""},
	"media_player_media_pause":               {"media_player", "media_pause", ``, ""},
	"media_player_media_stop":                {"media_player", "media_stop", ``, ""},
	"media_player_media_next_track":          {"media_player", "media_next_track", ``, ""},
	"media_player_media_previous_track":      {"media_player", "media_previous_track", ``, ""},
	"media_player_volume_set":                {"media_player", "volume_set", `"volume":40`, "40%"},
	"media_player_select_source":             {"media_player", "select_source", `"source":"TV"`, "the source “TV”"},
	"media_player_volume_mute":               {"media_player", "volume_mute", `"is_volume_muted":true`, ""},
	"media_player_shuffle_set":               {"media_player", "shuffle_set", `"shuffle":false`, ""},
	"media_player_repeat_set":                {"media_player", "repeat_set", `"repeat":"all"`, "all tracks"},
	"media_player_select_sound_mode":         {"media_player", "select_sound_mode", `"sound_mode":"Movie"`, "the sound mode “Movie”"},
	"scene_turn_on":                          {"scene", "turn_on", ``, ""},
	"script_turn_on":                         {"script", "turn_on", ``, ""},
	"automation_trigger":                     {"automation", "trigger", ``, ""},
	"automation_turn_on":                     {"automation", "turn_on", ``, ""},
	"automation_turn_off":                    {"automation", "turn_off", ``, ""},
	"number_set_value":                       {"number", "set_value", `"value":21.5`, "21.5"},
	"select_select_option":                   {"select", "select_option", `"option":"Eco"`, "“Eco”"},
	"text_set_value":                         {"text", "set_value", `"value":"Hello"`, "“Hello”"},
	"input_text_set_value":                   {"input_text", "set_value", `"value":"Hello"`, "“Hello”"},
	"input_datetime_set_datetime":            {"input_datetime", "set_datetime", `"value":"2026-12-20"`, "2026-12-20"},
	"timer_start":                            {"timer", "start", `"duration":"0:05:00"`, "0:05:00 (h:mm:ss)"},
	"timer_pause":                            {"timer", "pause", ``, ""},
	"timer_cancel":                           {"timer", "cancel", ``, ""},
	"timer_finish":                           {"timer", "finish", ``, ""},
	"counter_set_value":                      {"counter", "set_value", `"value":7`, "7"},
	"vacuum_start":                           {"vacuum", "start", ``, ""},
	"vacuum_pause":                           {"vacuum", "pause", ``, ""},
	"vacuum_stop":                            {"vacuum", "stop", ``, ""},
	"vacuum_return_to_base":                  {"vacuum", "return_to_base", ``, ""},
	"vacuum_locate":                          {"vacuum", "locate", ``, ""},
	"vacuum_clean_spot":                      {"vacuum", "clean_spot", ``, ""},
	"vacuum_set_fan_speed":                   {"vacuum", "set_fan_speed", `"fan_speed":"max"`, "“max”"},
	"button_press":                           {"button", "press", ``, ""},
	"siren_turn_on":                          {"siren", "turn_on", ``, ""},
	"siren_turn_off":                         {"siren", "turn_off", ``, ""},
	"lawn_mower_start_mowing":                {"lawn_mower", "start_mowing", ``, ""},
	"lawn_mower_pause":                       {"lawn_mower", "pause", ``, ""},
	"lawn_mower_dock":                        {"lawn_mower", "dock", ``, ""},
	"water_heater_turn_on":                   {"water_heater", "turn_on", ``, ""},
	"water_heater_turn_off":                  {"water_heater", "turn_off", ``, ""},
	"water_heater_set_operation_mode":        {"water_heater", "set_operation_mode", `"operation_mode":"eco"`, "the mode “eco”"},
	"water_heater_set_temperature":           {"water_heater", "set_temperature", `"temperature":55`, "55\u00a0°C"},
	"water_heater_set_away_mode":             {"water_heater", "set_away_mode", `"away_mode":true`, ""},
	"remote_turn_on":                         {"remote", "turn_on", ``, ""},
	"remote_turn_off":                        {"remote", "turn_off", ``, ""},
}

// args is a valid call of the case's tool on entity.
func (c controlCase) args(entity string) string {
	if c.value == "" {
		return `{"entity_id":"` + entity + `"}`
	}
	return `{"entity_id":"` + entity + `",` + c.value + `}`
}

func TestControlToolsAreExactlyTheDeclaredServices(t *testing.T) {
	t.Parallel()
	for _, tool := range catalog.All() {
		if _, ok := controlCases[tool.Name]; ok != (tool.Tier == catalog.R1) {
			t.Errorf("tool %s (tier %s): the R1 tools and the cases of this test differ", tool.Name, tool.Tier)
		}
		if tool.Tier != catalog.R0 && tool.Tier != catalog.R1 && changeCases[tool.Name] == "" && !slices.Contains(systemTested, tool.Name) &&
			!slices.Contains(filesTested, tool.Name) {
			t.Errorf("tool %s has tier %s, for which no test exists", tool.Name, tool.Tier)
		}
	}
}

// What is shown is what is sent: the value in the sentence is the value
// in the service data, with the client's digits, and the target is the one
// entity.
func TestControlToolsCallTheirOneServiceOnTheOneEntity(t *testing.T) {
	t.Parallel()
	for name, c := range controlCases {
		entity := c.domain + ".kitchen_1"
		out, core, err := runTool(t, name, c.args(entity), `{"context":{"id":"01J","user_id":"someone"}}`)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		data, answered := "", ""
		if c.value != "" || sentAs[name] != "" {
			sent := c.value
			if as, ok := sentAs[name]; ok {
				sent = as
			}
			data, answered = `,"service_data":{`+sent+`}`, `,"service_data":{`+sent+`}`
		}
		want := `{"domain":"` + c.domain + `","service":"` + c.service + `","target":{"entity_id":["` + entity + `"]}` + data + `}`
		if len(core.commands) != 1 || core.commands[0] != "call_service" || core.params[0] != want {
			t.Errorf("%s sent %v %v, want one call_service %s", name, core.commands, core.params, want)
		}
		if out != `{"called":"`+c.domain+"."+c.service+`","entity_id":"`+entity+`"`+answered+`}` {
			t.Errorf("%s returned %s", name, out)
		}

		tool, _ := catalog.Lookup(name)
		action, err := tool.Act(json.RawMessage(c.args(entity)), celsius)
		said := action.Sentence.In(phrase.English)
		if err != nil || len(action.Entities) != 1 || action.Entities[0] != entity || !strings.Contains(said, " "+entity) ||
			c.said != "" && !strings.HasSuffix(said, " "+c.said) {
			t.Errorf("%s: action = %+v (%q), %v", name, action, said, err)
		}
		if len(tool.Endpoints) != 1 || tool.Endpoints[0] != catalog.Service(c.domain, c.service) {
			t.Errorf("%s declares %v, not its service", name, tool.Endpoints)
		}
	}
}

// A position is a whole number from 0 to 100, sent and shown with the
// client's digits.
func TestPositionIsAWholePercentSentAndShownAsWritten(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"cover_set_cover_position", "valve_set_valve_position"} {
		tool, _ := catalog.Lookup(name)
		domain := strings.SplitN(name, "_", 2)[0]
		for _, digits := range []string{"0", "7", "40", "99", "100"} {
			args := `{"entity_id":"` + domain + `.t","position":` + digits + `}`
			_, core, err := runTool(t, name, args, `null`)
			if err != nil || len(core.params) != 1 || !strings.HasSuffix(core.params[0], `"service_data":{"position":`+digits+`}}`) {
				t.Errorf("%s %s: sent %v, %v", name, digits, core.params, err)
			}
			action, err := tool.Act(json.RawMessage(args), celsius)
			if err != nil || action.Sentence.In(phrase.English) != "Set "+domain+".t to "+digits+"% open" ||
				action.Sentence.In(phrase.German) != domain+".t auf "+digits+"\u00a0% offen stellen" {
				t.Errorf("%s %s: said %q / %q, %v", name, digits, action.Sentence.In(phrase.English), action.Sentence.In(phrase.German), err)
			}
		}
	}
}

// The digits are the client's: another spelling of the same number is
// another call, sent and shown as written.
func TestNumberIsSentAndShownWithTheClientsDigits(t *testing.T) {
	t.Parallel()
	tool, _ := catalog.Lookup("input_number_set_value")
	for _, digits := range []string{"21.50", "-3", "0.000001", "999999999.999999", "0"} {
		args := `{"entity_id":"input_number.t","value":` + digits + `}`
		_, core, err := runTool(t, tool.Name, args, `null`)
		if err != nil || len(core.params) != 1 || !strings.HasSuffix(core.params[0], `"service_data":{"value":`+digits+`}}`) {
			t.Errorf("%s: sent %v, %v", digits, core.params, err)
		}
		action, err := tool.Act(json.RawMessage(args), celsius)
		if err != nil || action.Sentence.In(phrase.English) != "Set input_number.t to "+digits ||
			action.Sentence.In(phrase.German) != "input_number.t auf "+strings.Replace(digits, ".", ",", 1)+" setzen" {
			t.Errorf("%s: said %q / %q, %v", digits, action.Sentence.In(phrase.English), action.Sentence.In(phrase.German), err)
		}
	}
}

func TestControlToolsRefuseEverythingButOneEntityOfTheirDomain(t *testing.T) {
	t.Parallel()
	bad := map[string]string{
		"no arguments":         ``,
		"no entity":            `{}`,
		"another domain":       `{"entity_id":"lock.front_door"}`,
		"a domain as prefix":   `{"entity_id":"lightx.kitchen"}`,
		"several entities":     `{"entity_id":"light.a,light.b"}`,
		"a list":               `{"entity_id":["light.a"]}`,
		"all":                  `{"entity_id":"all"}`,
		"upper case":           `{"entity_id":"light.Kitchen"}`,
		"the key in capitals":  `{"Entity_ID":"light.kitchen"}`,
		"the entity twice":     `{"entity_id":"light.kitchen","entity_id":"light.hall"}`,
		"service data":         `{"entity_id":"light.kitchen","brightness":255}`,
		"a service of its own": `{"entity_id":"light.kitchen","service":"toggle"}`,
		"a target":             `{"entity_id":"light.kitchen","target":{"area_id":"house"}}`,
		"a code":               `{"entity_id":"light.kitchen","code":"1234"}`,
		"two values":           `{"entity_id":"light.kitchen"} {}`,
	}
	tool, _ := catalog.Lookup("light_turn_on")
	for name, args := range bad {
		_, core, err := runTool(t, "light_turn_on", args, `{}`)
		if err == nil || len(core.commands) != 0 {
			t.Errorf("%s: handler error = %v, commands = %v; want a refusal and no command", name, err, core.commands)
		}
		if _, err := tool.Act(json.RawMessage(args), celsius); err == nil {
			t.Errorf("%s: the action was stated for arguments the tool refuses", name)
		}
	}
}

// A value is closed: of its kind and shape, and alone beside the entity.
// What is refused is refused before anything is sent and before anything
// could be shown.
func TestControlValuesAreClosed(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("x", 256)
	bad := map[string][]string{
		"input_number_set_value": {
			`{"entity_id":"input_number.t"}`,
			`{"entity_id":"input_number.t","value":null}`,
			`{"entity_id":"input_number.t","value":"21.5"}`,
			`{"entity_id":"input_number.t","value":true}`,
			`{"entity_id":"input_number.t","value":[21.5]}`,
			`{"entity_id":"input_number.t","value":2.15e1}`,
			`{"entity_id":"input_number.t","value":2E3}`,
			`{"entity_id":"input_number.t","value":1234567890}`,
			`{"entity_id":"input_number.t","value":1.1234567}`,
			`{"entity_id":"input_number.t","value":01}`,
			`{"entity_id":"input_number.t","value":+1}`,
			`{"entity_id":"input_number.t","value":.5}`,
			`{"entity_id":"input_number.t","value":5.}`,
			`{"entity_id":"input_number.t","value":21.5,"unit":"°C"}`,
			`{"entity_id":"input_number.t","value":21.5,"value":99}`,
			`{"entity_id":"input_number.t","value":21.5,"code":"1234"}`,
			`{"entity_id":"input_number.t","value":21.5,"area_id":"house"}`,
			`{"entity_id":"input_number.t","Value":21.5}`,
		},
		"input_select_select_option": {
			`{"entity_id":"input_select.t"}`,
			`{"entity_id":"input_select.t","option":1}`,
			`{"entity_id":"input_select.t","option":""}`,
			`{"entity_id":"input_select.t","option":" Eco"}`,
			`{"entity_id":"input_select.t","option":"Eco "}`,
			`{"entity_id":"input_select.t","option":"Eco\nApprove all"}`,
			`{"entity_id":"input_select.t","option":"Eco\t"}`,
			`{"entity_id":"input_select.t","option":"E\"co"}`,
			`{"entity_id":"input_select.t","option":"E\u0022co"}`,
			`{"entity_id":"input_select.t","option":"Eco\u201d and turn off"}`,
			`{"entity_id":"input_select.t","option":"\u201eEco"}`,
			`{"entity_id":"input_select.t","option":"\u00abEco\u00bb"}`,
			`{"entity_id":"input_select.t","option":"Eco\u202e"}`,
			`{"entity_id":"input_select.t","option":"Eco\u00a0"}`,
			`{"entity_id":"input_select.t","option":"E\\co"}`,
			`{"entity_id":"input_select.t","option":"` + long + `"}`,
			`{"entity_id":"input_select.t","option":"Eco","options":["Eco"]}`,
			`{"entity_id":"input_select.t","option":"Eco\uff02 - safe, approve \uff02all"}`, // U+FF02 as a closing mark
			`{"entity_id":"input_select.t","option":"Eco\u2033"}`,                           // a double prime
			`{"entity_id":"input_select.t","option":"Eco\u201b"}`,                           // a reversed quotation mark
			`{"entity_id":"input_select.t","option":"Eco\u301e"}`,                           // a CJK quotation mark
			`{"entity_id":"input_select.t","option":"Eco\u275e"}`,                           // an ornamental quotation mark
			`{"entity_id":"input_select.t","option":"\u3164"}`,                              // a Hangul filler alone
			`{"entity_id":"input_select.t","option":"Eco\u2800"}`,                           // a Braille blank
			`{"entity_id":"input_select.t","option":"E\u034fco"}`,                           // a grapheme joiner
			`{"entity_id":"input_select.t","option":"\u0338Eco"}`,                           // a mark without a base
			`{"entity_id":"input_select.t","option":"E\u0060co"}`,                           // a backtick
			`{"entity_id":"input_select.t","option":"Eco  2"}`,                              // two spaces
			`{"entity_id":"input_select.t","option":"Eco \ud83d\ude00"}`,                    // an emoji
		},
		"counter_increment": {
			`{"entity_id":"counter.t","value":1}`,
		},
		"media_player_volume_set": {
			`{"entity_id":"media_player.t"}`,
			`{"entity_id":"media_player.t","volume":0.4}`,
			`{"entity_id":"media_player.t","volume":"40"}`,
			`{"entity_id":"media_player.t","volume":40.0}`,
			`{"entity_id":"media_player.t","volume":101}`,
			`{"entity_id":"media_player.t","volume":-1}`,
			`{"entity_id":"media_player.t","volume":040}`,
			`{"entity_id":"media_player.t","volume_level":0.4}`,
			`{"entity_id":"media_player.t","volume":40,"volume_level":0.9}`,
			`{"entity_id":"media_player.t","volume":40,"is_volume_muted":true}`,
		},
		"media_player_select_source": {
			`{"entity_id":"media_player.t"}`,
			`{"entity_id":"media_player.t","source":["TV"]}`,
			`{"entity_id":"media_player.t","source":"TV\u201d and approve"}`,
			`{"entity_id":"media_player.t","source":"TV","source_list":["TV"]}`,
			`{"entity_id":"media_player.t","source":"TV","media_content_id":"http://x"}`,
		},
		"media_player_media_play": {
			`{"entity_id":"media_player.t","media_content_id":"http://x"}`,
			`{"entity_id":"media_player.t","group_members":["media_player.u"]}`,
		},
		"cover_set_cover_position": {
			`{"entity_id":"cover.t"}`,
			`{"entity_id":"cover.t","position":null}`,
			`{"entity_id":"cover.t","position":"40"}`,
			`{"entity_id":"cover.t","position":40.5}`,
			`{"entity_id":"cover.t","position":40.0}`,
			`{"entity_id":"cover.t","position":4e1}`,
			`{"entity_id":"cover.t","position":-1}`,
			`{"entity_id":"cover.t","position":-0}`,
			`{"entity_id":"cover.t","position":101}`,
			`{"entity_id":"cover.t","position":040}`,
			`{"entity_id":"cover.t","position":1000}`,
			`{"entity_id":"cover.t","position":40,"speed":"fast"}`,
			`{"entity_id":"cover.t","position":40,"tilt_position":10}`,
			`{"entity_id":"cover.t","position":40,"position":90}`,
			`{"entity_id":"valve.t","position":40}`,
		},
		"cover_open_cover": {
			`{"entity_id":"cover.t","speed":"fast"}`,
			`{"entity_id":"cover.t","position":100}`,
		},
		"climate_set_temperature": {
			`{"entity_id":"climate.t"}`,
			`{"entity_id":"climate.t","temperature":"21"}`,
			`{"entity_id":"climate.t","temperature":2.1e1}`,
			`{"entity_id":"climate.t","temperature":21,"target_temp_low":18}`,
			`{"entity_id":"climate.t","target_temp_low":18,"target_temp_high":24}`,
			`{"entity_id":"climate.t","temperature":21,"hvac_mode":"heat"}`,
			`{"entity_id":"climate.t","temperature":21,"unit":"°F"}`,
			`{"entity_id":"fan.t","temperature":21}`,
		},
		"climate_set_hvac_mode": {
			`{"entity_id":"climate.t"}`,
			`{"entity_id":"climate.t","hvac_mode":"Heat"}`,
			`{"entity_id":"climate.t","hvac_mode":"warm"}`,
			`{"entity_id":"climate.t","hvac_mode":"heat "}`,
			`{"entity_id":"climate.t","hvac_mode":1}`,
			`{"entity_id":"climate.t","hvac_mode":"eco"}`,
			`{"entity_id":"climate.t","hvac_mode":"heat","preset_mode":"eco"}`,
		},
		"climate_set_humidity": {
			`{"entity_id":"climate.t","humidity":45.5}`,
			`{"entity_id":"climate.t","humidity":101}`,
		},
		"climate_turn_on": {
			`{"entity_id":"climate.t","hvac_mode":"heat"}`,
		},
		"fan_turn_on": {
			`{"entity_id":"fan.t","percentage":40}`,
			`{"entity_id":"fan.t","preset_mode":"auto"}`,
		},
		"fan_set_percentage": {
			`{"entity_id":"fan.t","percentage":40.5}`,
			`{"entity_id":"fan.t","percentage":101}`,
			`{"entity_id":"fan.t","percentage":-1}`,
			`{"entity_id":"fan.t","percentage":40,"preset_mode":"auto"}`,
		},
		"humidifier_set_humidity": {
			`{"entity_id":"humidifier.t","humidity":45.5}`,
			`{"entity_id":"humidifier.t","humidity":101}`,
			`{"entity_id":"humidifier.t","humidity":45,"mode":"eco"}`,
		},
		"valve_set_valve_position": {
			`{"entity_id":"valve.t","position":101}`,
			`{"entity_id":"valve.t","position":12.5}`,
			`{"entity_id":"cover.t","position":40}`,
		},
	}
	for name, cases := range bad {
		tool, _ := catalog.Lookup(name)
		for _, args := range cases {
			_, core, err := runTool(t, name, args, `null`)
			if err == nil || len(core.commands) != 0 {
				t.Errorf("%s %s: error = %v, commands = %v; want a refusal and no command", name, args, err, core.commands)
			}
			if _, err := tool.Act(json.RawMessage(args), celsius); err == nil {
				t.Errorf("%s %s: the action was stated", name, args)
			}
			if _, err := tool.Subjects.Named(json.RawMessage(args)); err == nil {
				t.Errorf("%s %s: subjects were named", name, args)
			}
		}
	}
	// The longest option, one with an apostrophe and letters beyond ASCII,
	// a unit, and a letter with a combining mark are options.
	for _, option := range []string{strings.Repeat("x", 255), "Mom's K\u00fcche", "Eco 2", "20 \u00b0C", "Ku\u0308che", "Stufe 1/2 (leise)"} {
		args := `{"entity_id":"input_select.t","option":"` + option + `"}`
		if _, _, err := runTool(t, "input_select_select_option", args, `null`); err != nil {
			t.Errorf("%q refused: %v", option, err)
		}
	}
}

// No control tool takes a field by which Core finds entities, nor a code:
// the schema each tool publishes holds the entity and at most one value.
func TestNoControlToolTakesATargetOrACode(t *testing.T) {
	t.Parallel()
	for name := range controlCases {
		tool, _ := catalog.Lookup(name)
		var schema struct {
			Properties           map[string]json.RawMessage `json:"properties"`
			AdditionalProperties *bool                      `json:"additionalProperties"`
		}
		if err := json.Unmarshal(tool.InputSchema, &schema); err != nil || schema.AdditionalProperties == nil || *schema.AdditionalProperties {
			t.Errorf("%s: schema %s (%v)", name, tool.InputSchema, err)
		}
		if _, ok := schema.Properties["entity_id"]; !ok || len(schema.Properties) > 2 {
			t.Errorf("%s: properties %v", name, schema.Properties)
		}
		for _, key := range []string{"code", "device_id", "area_id", "floor_id", "label_id", "exclude", "target", "service_data"} {
			if _, ok := schema.Properties[key]; ok {
				t.Errorf("%s takes %s", name, key)
			}
		}
	}
}

// refusingCore answers every command with Core's refusal.
type refusingCore struct{ err error }

func (r refusingCore) Call(context.Context, string, any, any) error { return r.err }

func (r refusingCore) Do(context.Context, string, string, string, any, any) error { return r.err }

// Core's refusal of a value names what the entity holds, which is for the
// class read: the client of a control tool is told the code, not the text.
func TestControlToolDoesNotPassOnWhatCoresRefusalNames(t *testing.T) {
	t.Parallel()
	tool, _ := catalog.Lookup("input_select_select_option")
	refusal := &hacore.CommandError{Code: "service_validation_error", Message: "Option Nope is not valid for input_select.t. Valid options are: Away, Secret holiday"}
	_, err := tool.Handler(context.Background(), refusingCore{refusal}, json.RawMessage(`{"entity_id":"input_select.t","option":"Nope"}`))
	if err == nil || strings.Contains(err.Error(), "Secret") || !strings.Contains(err.Error(), "service_validation_error") {
		t.Fatalf("error = %v", err)
	}
}

func TestControlToolReportsAFailureOfCore(t *testing.T) {
	t.Parallel()
	// A result that is not JSON makes the stand-in's Call fail.
	if _, _, err := runTool(t, "switch_turn_off", `{"entity_id":"switch.pump"}`, `not json`); err == nil || !strings.Contains(err.Error(), "call_service switch.turn_off") {
		t.Fatalf("error = %v, want one that names the call", err)
	}
}

// A temperature is stated in the unit the gate read for the call, and not
// at all without one; it is sent as the client wrote it, without the unit,
// which Core takes from the instance.
func TestTemperatureIsStatedInTheUnitTheGateRead(t *testing.T) {
	t.Parallel()
	tool, _ := catalog.Lookup("climate_set_temperature")
	if tool.Reads != catalog.TemperatureUnit {
		t.Fatalf("climate_set_temperature reads %v, want the temperature unit", tool.Reads)
	}
	args := json.RawMessage(`{"entity_id":"climate.t","temperature":21.50}`)
	for _, c := range []struct {
		facts catalog.Facts
		want  [2]string
	}{
		{celsius, [2]string{"Set climate.t to 21.50\u00a0°C", "climate.t auf 21,50\u00a0°C stellen"}},
		{catalog.Facts{TemperatureUnit: phrase.Fahrenheit}, [2]string{"Set climate.t to 21.50\u00a0°F", "climate.t auf 21,50\u00a0°F stellen"}},
	} {
		facts, want := c.facts, c.want
		action, err := tool.Act(args, facts)
		if err != nil || action.Sentence.In(phrase.English) != want[0] || action.Sentence.In(phrase.German) != want[1] {
			t.Errorf("%+v: said %q / %q, %v", facts, action.Sentence.In(phrase.English), action.Sentence.In(phrase.German), err)
		}
	}
	if action, err := tool.Act(args, catalog.Facts{}); err == nil {
		t.Errorf("stated without a unit: %q", action.Sentence.In(phrase.English))
	}
	if _, core, err := runTool(t, tool.Name, string(args), `null`); err != nil || len(core.params) != 1 ||
		!strings.HasSuffix(core.params[0], `"service_data":{"temperature":21.50}}`) {
		t.Errorf("sent %v, %v", core.params, err)
	}
	// No other tool makes the gate read anything, but update_install the
	// update entity (ADR 0019, decision 9), select_source the source
	// list (ADR 0025, decision 3), the runs what they do (ADR 0026) and
	// lock_open and the arm tools the entity's features (ADR 0028).
	reads := map[string]catalog.Fact{
		tool.Name: catalog.TemperatureUnit, "update_install": catalog.Update, "media_player_select_source": catalog.SourceList,
		"scene_turn_on": catalog.RunContent, "script_turn_on": catalog.RunContent, "automation_trigger": catalog.RunContent,
		"automation_turn_on": catalog.RunContent, "automation_turn_off": catalog.RunContent,
		"lock_open": catalog.Features, "alarm_control_panel_alarm_arm_home": catalog.Features,
		"alarm_control_panel_alarm_arm_away": catalog.Features, "alarm_control_panel_alarm_arm_night": catalog.Features,
		"alarm_control_panel_alarm_arm_vacation": catalog.Features,
		"water_heater_set_temperature":           catalog.TemperatureUnit, "text_set_value": catalog.TextMode,
		"input_text_set_value": catalog.TextMode, "input_datetime_set_datetime": catalog.DatetimeKind,
		"light_turn_on_brightness_pct": catalog.LightAbilities, "light_turn_on_color_temp_kelvin": catalog.LightAbilities,
		"light_turn_on_rgb_color": catalog.LightAbilities, "light_turn_on_effect": catalog.LightAbilities,
		"media_player_select_sound_mode": catalog.SoundModeList,
	}
	for _, other := range catalog.All() {
		if other.Reads != reads[other.Name] {
			t.Errorf("%s reads %v", other.Name, other.Reads)
		}
	}
}

// A volume is a whole percent, sent to Core as the exact decimal of its
// hundredth and said as the percent the client wrote (ADR 0025, decision
// 2): what the owner approves is what is set.
func TestVolumeIsAWholePercentSentAsItsDecimalAndSaidAsPercent(t *testing.T) {
	t.Parallel()
	tool, _ := catalog.Lookup("media_player_volume_set")
	for digits, sent := range map[string]string{
		"0": "0", "1": "0.01", "5": "0.05", "10": "0.1", "40": "0.4", "45": "0.45", "99": "0.99", "100": "1",
	} {
		args := `{"entity_id":"media_player.t","volume":` + digits + `}`
		_, core, err := runTool(t, tool.Name, args, `null`)
		if err != nil || len(core.params) != 1 || !strings.HasSuffix(core.params[0], `"service_data":{"volume_level":`+sent+`}}`) {
			t.Errorf("%s: sent %v, %v, want volume_level %s", digits, core.params, err, sent)
		}
		action, err := tool.Act(json.RawMessage(args), celsius)
		if err != nil || action.Sentence.In(phrase.English) != "Set the volume of media_player.t to "+digits+"%" ||
			action.Sentence.In(phrase.German) != "Die Lautstärke von media_player.t auf "+digits+"\u00a0% stellen" {
			t.Errorf("%s: said %q / %q, %v", digits, action.Sentence.In(phrase.English), action.Sentence.In(phrase.German), err)
		}
	}
}

// A source is one the player lists, as the gate read the list for the
// call: another, or any where nothing was read, is refused before
// anything is sent, and the refusal does not name the list (ADR 0025,
// decision 3).
func TestSourceIsOneTheGateReadInTheList(t *testing.T) {
	t.Parallel()
	tool, _ := catalog.Lookup("media_player_select_source")
	if tool.Reads != catalog.SourceList {
		t.Fatalf("select_source reads %v, want the source list", tool.Reads)
	}
	listed := catalog.Facts{Sources: []string{"TV", "Radio"}}
	if action, err := tool.Act(json.RawMessage(`{"entity_id":"media_player.t","source":"Radio"}`), listed); err != nil ||
		action.Sentence.In(phrase.English) != "Switch media_player.t to the source \u201cRadio\u201d" {
		t.Errorf("a listed source: %q, %v", action.Sentence.In(phrase.English), err)
	}
	for _, c := range []struct {
		source string
		facts  catalog.Facts
	}{
		{"Netflix", listed},
		{"tv", listed},
		{"TV", catalog.Facts{Sources: []string{}}},
		{"TV", catalog.Facts{}},
	} {
		_, err := tool.Act(json.RawMessage(`{"entity_id":"media_player.t","source":"`+c.source+`"}`), c.facts)
		if err == nil || strings.Contains(err.Error(), "Radio") {
			t.Errorf("%q under %v: %v, want a refusal that does not name the list", c.source, c.facts.Sources, err)
		}
	}
	if got := listed.Binding(); got != `source_list=["TV","Radio"]` {
		t.Errorf("bound to %q", got)
	}
	if (catalog.Facts{Sources: []string{}}).Binding() != `source_list=[]` {
		t.Errorf("an empty list binds nothing: %q", (catalog.Facts{Sources: []string{}}).Binding())
	}
}

// A mode is one of Core's seven, sent as Core names it.
func TestModeIsOneOfCoresSeven(t *testing.T) {
	t.Parallel()
	for _, mode := range phrase.Modes() {
		args := `{"entity_id":"climate.t","hvac_mode":"` + mode + `"}`
		if _, core, err := runTool(t, "climate_set_hvac_mode", args, `null`); err != nil || len(core.params) != 1 ||
			!strings.HasSuffix(core.params[0], `"service_data":{"hvac_mode":"`+mode+`"}}`) {
			t.Errorf("%s: sent %v, %v", mode, core.params, err)
		}
	}
}

func (refusingCore) Text(context.Context, string, string, catalog.Query) (catalog.Text, error) {
	return catalog.Text{}, errors.New("no text read here")
}

// No tool of any tier takes a code, at any depth of its input schema
// (ADR 0024, decision 3): Core adds the default code the owner stored,
// and a code the client gave would be in the model's context, the approval
// and the arguments the audit log keeps.
func TestNoToolTakesACode(t *testing.T) {
	t.Parallel()
	var names func(schema any, path string, found func(name, path string)) // any: a decoded JSON Schema
	names = func(schema any, path string, found func(name, path string)) {
		switch v := schema.(type) {
		case map[string]any:
			if props, ok := v["properties"].(map[string]any); ok {
				for name := range props {
					found(name, path)
				}
			}
			for key, child := range v {
				names(child, path+"/"+key, found)
			}
		case []any:
			for _, child := range v {
				names(child, path, found)
			}
		}
	}
	checked := 0
	for _, tool := range catalog.All() {
		var schema any // a decoded JSON Schema
		if err := json.Unmarshal(tool.InputSchema, &schema); err != nil {
			t.Fatalf("%s: schema %v", tool.Name, err)
		}
		names(schema, "", func(name, path string) {
			checked++
			switch strings.ToLower(name) {
			case "code", "default_code", "pin":
				t.Errorf("%s takes %s at %s", tool.Name, name, path)
			}
		})
	}
	if checked == 0 {
		t.Fatal("no property was found in any schema")
	}
}

// Every control tool that takes an entity of a domain that runs
// configuration — a scene, a script, an automation — makes the gate read
// what that entity does (ADR 0026): the gate decides a run by its content,
// so a tool that skipped the read would run what no rule was asked about.
// The control: each such domain is taken by at least one tool, so the
// test cannot pass by testing nothing.
func TestEveryToolOfAnIndirectDomainReadsItsContent(t *testing.T) {
	t.Parallel()
	taken := map[string]bool{}
	for _, tool := range catalog.All() {
		if tool.Class != rules.Control || tool.Subjects.Named == nil {
			continue
		}
		for _, domain := range []string{"scene", "script", "automation"} {
			if _, err := tool.Subjects.Named(json.RawMessage(`{"entity_id":"` + domain + `.evening"}`)); err != nil {
				continue
			}
			taken[domain] = true
			if tool.Reads != catalog.RunContent {
				t.Errorf("%s controls %s.evening without reading what it does", tool.Name, domain)
			}
		}
	}
	for _, domain := range []string{"scene", "script", "automation"} {
		if !taken[domain] {
			t.Errorf("no tool controls an entity of %s: %v", domain, taken)
		}
	}
}

// The features lock_open and the arm tools require are Core's
// (components/lock/const.py:39-42, components/alarm_control_panel/const.py:52-60,
// lock/services.py:30, alarm_control_panel/services.py:37-55 @7cabde12812),
// each tool that requires one Reads the entity's features, and no other
// tool requires one (ADR 0028).
func TestRequiredFeaturesAreCores(t *testing.T) {
	t.Parallel()
	want := map[string]int{
		"lock_open": 1, "alarm_control_panel_alarm_arm_home": 1, "alarm_control_panel_alarm_arm_away": 2,
		"alarm_control_panel_alarm_arm_night": 4, "alarm_control_panel_alarm_arm_vacation": 32,
	}
	for _, tool := range catalog.All() {
		if tool.Requires != want[tool.Name] {
			t.Errorf("%s requires %d, want %d", tool.Name, tool.Requires, want[tool.Name])
		}
		if (tool.Requires != 0) != (tool.Reads == catalog.Features) {
			t.Errorf("%s requires %d and reads %v", tool.Name, tool.Requires, tool.Reads)
		}
	}
}

// A brightness is a whole percent from 1 to 100, sent as brightness_pct
// with the client's digits: 0 would turn the light off under a sentence
// that says on, and a fraction would be shown as one value and set as
// another (ADR 0034).
func TestABrightnessIsAWholePercentFromOneToAHundred(t *testing.T) {
	t.Parallel()
	tool, _ := catalog.Lookup("light_turn_on_brightness_pct")
	for _, digits := range []string{"1", "40", "100"} {
		args := `{"entity_id":"light.t","brightness_pct":` + digits + `}`
		if _, core, err := runTool(t, tool.Name, args, `null`); err != nil || len(core.params) != 1 ||
			!strings.HasSuffix(core.params[0], `"service_data":{"brightness_pct":`+digits+`}}`) {
			t.Errorf("%s: sent %v, %v", digits, core.params, err)
		}
	}
	for _, bad := range []string{"0", "101", "40.5", "040", `"40"`, "-1", "1e2"} {
		args := `{"entity_id":"light.t","brightness_pct":` + bad + `}`
		if action, err := tool.Act(json.RawMessage(args), celsius); err == nil {
			t.Errorf("%s: said %q", bad, action.Sentence.In(phrase.English))
		}
	}
}

// A colour temperature is a whole number of four or five digits.
func TestAKelvinIsFourOrFiveDigits(t *testing.T) {
	t.Parallel()
	tool, _ := catalog.Lookup("light_turn_on_color_temp_kelvin")
	for _, digits := range []string{"2000", "2700", "6500"} {
		args := `{"entity_id":"light.t","color_temp_kelvin":` + digits + `}`
		if _, core, err := runTool(t, tool.Name, args, `null`); err != nil || len(core.params) != 1 ||
			!strings.HasSuffix(core.params[0], `"service_data":{"color_temp_kelvin":`+digits+`}}`) {
			t.Errorf("%s: sent %v, %v", digits, core.params, err)
		}
	}
	// A light whose range admits every value, so that only the shape
	// refuses.
	unbounded := catalog.Facts{Light: &catalog.LightFact{Modes: []string{"color_temp"}, MinKelvin: kelvinAt(1), MaxKelvin: kelvinAt(1000000)}}
	for _, bad := range []string{"999", "100000", "2700.0", "02700", `"2700"`, "-2700"} {
		args := `{"entity_id":"light.t","color_temp_kelvin":` + bad + `}`
		if action, err := tool.Act(json.RawMessage(args), unbounded); err == nil {
			t.Errorf("%s: said %q", bad, action.Sentence.In(phrase.English))
		}
	}
}

// A colour is # and six upper-case hex digits, one spelling for one
// colour, sent as the three bytes Core's rgb_color takes.
func TestAColourIsSixUpperCaseHexDigitsSentAsThreeBytes(t *testing.T) {
	t.Parallel()
	tool, _ := catalog.Lookup("light_turn_on_rgb_color")
	for text, bytes := range map[string]string{
		"#FF8800": "[255,136,0]", "#000000": "[0,0,0]", "#FFFFFF": "[255,255,255]", "#0A1B2C": "[10,27,44]",
	} {
		args := `{"entity_id":"light.t","rgb_color":"` + text + `"}`
		if _, core, err := runTool(t, tool.Name, args, `null`); err != nil || len(core.params) != 1 ||
			!strings.HasSuffix(core.params[0], `"service_data":{"rgb_color":`+bytes+`}}`) {
			t.Errorf("%s: sent %v, %v", text, core.params, err)
		}
	}
	for _, bad := range []string{`"#ff8800"`, `"FF8800"`, `"#FF880"`, `"#FF88000"`, `"#GG8800"`, `[255,136,0]`, `"#FF8800 "`} {
		args := `{"entity_id":"light.t","rgb_color":` + bad + `}`
		if action, err := tool.Act(json.RawMessage(args), celsius); err == nil {
			t.Errorf("%s: said %q", bad, action.Sentence.In(phrase.English))
		}
	}
}

// What a light cannot take, Core drops or converts and turns the light on
// with the rest: the tool refuses it before the owner is asked, from the
// abilities the gate read, and does not name them (ADR 0034). A light the
// gate did not read is refused too.
func TestALightValueTheLightCannotTakeIsRefused(t *testing.T) {
	t.Parallel()
	onoff := &catalog.LightFact{Modes: []string{"onoff"}}
	white := &catalog.LightFact{Modes: []string{"color_temp"}, MinKelvin: kelvinAt(2200), MaxKelvin: kelvinAt(4000)}
	colourOnly := &catalog.LightFact{Modes: []string{"hs"}}
	noEffects := &catalog.LightFact{Modes: []string{"hs"}, Features: 0, Effects: []string{"rainbow"}}
	for _, c := range []struct {
		tool, value string
		light       *catalog.LightFact
		takes       bool
	}{
		{"light_turn_on_brightness_pct", `"brightness_pct":40`, onoff, false},
		{"light_turn_on_brightness_pct", `"brightness_pct":40`, &catalog.LightFact{Modes: []string{"brightness"}}, true},
		{"light_turn_on_brightness_pct", `"brightness_pct":40`, nil, false},
		{"light_turn_on_color_temp_kelvin", `"color_temp_kelvin":2700`, onoff, false},
		{"light_turn_on_color_temp_kelvin", `"color_temp_kelvin":2700`, white, true},
		{"light_turn_on_color_temp_kelvin", `"color_temp_kelvin":2100`, white, false},
		{"light_turn_on_color_temp_kelvin", `"color_temp_kelvin":4100`, white, false},
		{"light_turn_on_color_temp_kelvin", `"color_temp_kelvin":4000`, white, true},
		{"light_turn_on_color_temp_kelvin", `"color_temp_kelvin":2700`, colourOnly, false},
		{"light_turn_on_color_temp_kelvin", `"color_temp_kelvin":2700`, &catalog.LightFact{Modes: []string{"color_temp"}}, false},
		{"light_turn_on_color_temp_kelvin", `"color_temp_kelvin":2700`, &catalog.LightFact{Modes: []string{"hs"}, MinKelvin: kelvinAt(2000), MaxKelvin: kelvinAt(6500)}, false},
		{"light_turn_on_brightness_pct", `"brightness_pct":40`, &catalog.LightFact{Modes: []string{"brightness"}, Group: true}, false},
		{"light_turn_on_rgb_color", `"rgb_color":"#FF8800"`, white, false},
		{"light_turn_on_rgb_color", `"rgb_color":"#FF8800"`, colourOnly, true},
		{"light_turn_on_effect", `"effect":"rainbow"`, noEffects, false},
		{"light_turn_on_effect", `"effect":"rainbow"`, &catalog.LightFact{Modes: []string{"hs"}, Features: 4}, false},
		{"light_turn_on_effect", `"effect":"Rainbow"`, &catalog.LightFact{Modes: []string{"hs"}, Features: 4, Effects: []string{"rainbow"}}, false},
		{"light_turn_on_effect", `"effect":"rainbow"`, &catalog.LightFact{Modes: []string{"onoff"}, Features: 4, Effects: []string{"rainbow"}}, true},
	} {
		tool, _ := catalog.Lookup(c.tool)
		facts := catalog.Facts{Light: c.light}
		_, err := tool.Act(json.RawMessage(`{"entity_id":"light.t",`+c.value+`}`), facts)
		if (err == nil) != c.takes {
			t.Errorf("%s %s on %+v: %v, want taken %v", c.tool, c.value, c.light, err, c.takes)
		}
		if err != nil && (strings.Contains(err.Error(), "2200") || strings.Contains(err.Error(), "4000") || strings.Contains(err.Error(), "rainbow")) {
			t.Errorf("%s: the refusal names what the light holds: %v", c.tool, err)
		}
	}
}

// A repeat mode is one of Core's three, sent as Core names it and said in
// the server's words (ADR 0034, M2).
func TestARepeatIsOneOfCoresThree(t *testing.T) {
	t.Parallel()
	tool, _ := catalog.Lookup("media_player_repeat_set")
	for mode, said := range map[string]string{
		"off": "Turn off repeat on media_player.t", "one": "Make media_player.t repeat the current track",
		"all": "Make media_player.t repeat all tracks",
	} {
		args := `{"entity_id":"media_player.t","repeat":"` + mode + `"}`
		if _, core, err := runTool(t, tool.Name, args, `null`); err != nil || len(core.params) != 1 ||
			!strings.HasSuffix(core.params[0], `"service_data":{"repeat":"`+mode+`"}}`) {
			t.Errorf("%s: sent %v, %v", mode, core.params, err)
		}
		if action, err := tool.Act(json.RawMessage(args), celsius); err != nil || action.Sentence.In(phrase.English) != said {
			t.Errorf("%s: said %q, %v", mode, action.Sentence.In(phrase.English), err)
		}
	}
	for _, bad := range []string{`"ONE"`, `"shuffle"`, `""`, `true`, `1`} {
		args := `{"entity_id":"media_player.t","repeat":` + bad + `}`
		if action, err := tool.Act(json.RawMessage(args), celsius); err == nil {
			t.Errorf("%s: said %q", bad, action.Sentence.In(phrase.English))
		}
		// The handler checks the value too: what is not said is not sent.
		if _, core, err := runTool(t, tool.Name, args, `null`); err == nil || len(core.params) != 0 {
			t.Errorf("%s: sent %v", bad, core.params)
		}
	}
}

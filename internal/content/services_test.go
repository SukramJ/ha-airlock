// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package content_test

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/content"
)

// toolServices are the services the control tools call, each with the
// data its tool sends, as a JSON object; media_player.select_source is
// not among them: only a …Calling read takes it (ADR 0030), and
// sources_test.go reads it.
var toolServices = map[string]string{
	"light.turn_on": `{"brightness":120}`, "light.turn_off": `{"transition":2}`,
	"switch.turn_on": ``, "switch.turn_off": ``,
	"input_boolean.turn_on": ``, "input_boolean.turn_off": ``,
	"input_number.set_value":     `{"value":21.5}`,
	"input_select.select_option": `{"option":"Eco"}`,
	"input_button.press":         ``,
	"counter.increment":          ``, "counter.decrement": ``, "counter.reset": ``,
	"cover.open_cover": ``, "cover.close_cover": ``, "cover.stop_cover": ``,
	"cover.set_cover_position": `{"position":40}`,
	"valve.open_valve":         ``, "valve.close_valve": ``, "valve.stop_valve": ``,
	"valve.set_valve_position": `{"position":0}`,
	"climate.turn_on":          ``, "climate.turn_off": ``,
	"climate.set_temperature":           `{"temperature":21.5}`,
	"climate.set_hvac_mode":             `{"hvac_mode":"heat_cool"}`,
	"climate.set_humidity":              `{"humidity":45}`,
	"climate.set_preset_mode":           `{"preset_mode":"away"}`,
	"climate.set_fan_mode":              `{"fan_mode":"low"}`,
	"climate.set_swing_mode":            `{"swing_mode":"on"}`,
	"climate.set_swing_horizontal_mode": `{"swing_horizontal_mode":"off"}`,
	"fan.set_preset_mode":               `{"preset_mode":"auto"}`,
	"fan.set_direction":                 `{"direction":"reverse"}`,
	"fan.oscillate":                     `{"oscillating":false}`,
	"humidifier.set_mode":               `{"mode":"eco"}`,
	"cover.open_cover_tilt":             ``, "cover.close_cover_tilt": ``,
	"cover.set_cover_tilt_position": `{"tilt_position":40}`,
	"fan.turn_on":                   ``, "fan.turn_off": ``,
	"fan.set_percentage": `{"percentage":30}`,
	"humidifier.turn_on": ``, "humidifier.turn_off": ``,
	"humidifier.set_humidity": `{"humidity":50}`,
	"lock.lock":               ``, "lock.unlock": ``, "lock.open": ``,
	"alarm_control_panel.alarm_disarm": ``, "alarm_control_panel.alarm_arm_home": ``,
	"alarm_control_panel.alarm_arm_away": ``, "alarm_control_panel.alarm_arm_night": ``,
	"alarm_control_panel.alarm_arm_vacation": ``,
	"number.set_value":                       `{"value":-0.5}`, "select.select_option": `{"option":"Eco"}`,
	"text.set_value": `{"value":"Hello"}`, "input_text.set_value": `{"value":""}`,
	"input_datetime.set_datetime": `{"date":"2026-12-20"}`,
	"timer.start":                 `{"duration":"0:05:00"}`, "timer.pause": ``, "timer.cancel": ``, "timer.finish": ``,
	"counter.set_value": `{"value":7}`,
	"vacuum.start":      ``, "vacuum.pause": ``, "vacuum.stop": ``, "vacuum.return_to_base": ``,
	"button.press": ``, "siren.turn_on": ``, "siren.turn_off": ``,
	"lawn_mower.start_mowing": ``, "lawn_mower.pause": ``, "lawn_mower.dock": ``,
	"vacuum.locate": ``, "vacuum.clean_spot": ``, "vacuum.set_fan_speed": `{"fan_speed":"max"}`,
	"water_heater.turn_on": ``, "water_heater.turn_off": ``,
	"water_heater.set_operation_mode": `{"operation_mode":"eco"}`,
	"water_heater.set_temperature":    `{"temperature":55}`, "water_heater.set_away_mode": `{"away_mode":true}`,
	"media_player.volume_mute": `{"is_volume_muted":true}`, "media_player.shuffle_set": `{"shuffle":false}`,
	"media_player.repeat_set": `{"repeat":"one"}`,
	"remote.turn_on":          ``, "remote.turn_off": ``,
	"media_player.turn_on": ``, "media_player.turn_off": ``,
	"media_player.media_play": ``, "media_player.media_pause": ``, "media_player.media_stop": ``,
	"media_player.media_next_track": ``, "media_player.media_previous_track": ``,
	"media_player.volume_set": `{"volume_level":0.4}`,
}

// call is a step calling service on the entity x of its domain, with data
// where it is not empty.
func call(service, data string) (step, entity string) {
	domain, _, _ := strings.Cut(service, ".")
	entity = domain + ".x"
	step = `{"action":"` + service + `","target":{"entity_id":"` + entity + `"}`
	if data != "" {
		step += `,"data":` + data
	}
	return step + `}`, entity
}

func TestScriptCheckKnowsEveryServiceOfTheTableWithItsField(t *testing.T) {
	t.Parallel()
	want := slices.Sorted(slices.Values(append(slices.Collect(maps.Keys(toolServices)), "media_player.select_source", "media_player.select_sound_mode", "notify.send_message")))
	if got := slices.Sorted(maps.Keys(content.KnownServices())); !slices.Equal(got, want) {
		t.Errorf("the check knows %v, want the 93 services the control tools call and notify.send_message", got)
	}
	for service, data := range toolServices {
		step, entity := call(service, data)
		for name, check := range map[string]func(json.RawMessage) (content.Named, *content.Refusal){
			"Script": content.Script, "RunningScript": content.RunningScript,
		} {
			named, refusal := check(json.RawMessage(script(step)))
			if refusal != nil || !slices.Equal(named.Control, []string{entity}) || len(named.Read) != 0 {
				t.Errorf("%s of %s: %+v, %v; want %s named for control", name, step, named, refusal, entity)
			}
		}
		automation := `{"triggers":[{"trigger":"homeassistant","event":"start"}],"actions":[` + step + `]}`
		if named, refusal := content.Automation(json.RawMessage(automation)); refusal != nil || !slices.Equal(named.Control, []string{entity}) {
			t.Errorf("Automation of %s: %+v, %v", step, named, refusal)
		}
	}
}

// A notification's text is fixed, and nothing in it is hidden from the
// owner who approves it (ADR 0055): message and title alone, both text,
// the message always, no template and no character the page cannot show.
// What is refused is refused in a script, a running script and an
// automation at its place; the controls beside it are taken.
func TestAMessageIsFixedTextTheOwnerCanSee(t *testing.T) {
	t.Parallel()
	const service = "notify.send_message"
	data := func(fields map[string]any) string {
		out, err := json.Marshal(fields)
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}
	place := func(key string) string { return `.data["` + key + `"]` }
	for name, c := range map[string]struct{ data, place string }{
		"message alone":            {`{"message":"Hello"}`, ""},
		"with a title":             {`{"message":"Hello","title":"Host updates"}`, ""},
		"lines, umlauts, symbols":  {data(map[string]any{"message": "Größe: 5 °C\n„offen“ <b> 100 %"}), ""},
		"an emoji of two parts":    {data(map[string]any{"message": "\U0001F469\u200D\U0001F527 fertig"}), ""},
		"no data":                  {``, "."},
		"a title alone":            {`{"title":"Host updates"}`, "."},
		"a number":                 {`{"message":5}`, place("message")},
		"a title as a list":        {`{"message":"x","title":["y"]}`, place("title")},
		"null":                     {`{"message":null}`, place("message")},
		"a template":               {`{"message":"{{ states('sensor.x') }}"}`, place("message")},
		"a template in the title":  {`{"message":"x","title":"{% if a %}"}`, place("title")},
		"an entity id":             {`{"message":"light.kitchen"}`, place("message")},
		"data of the integration":  {`{"message":"x","data":{"url":"/a"}}`, place("data")},
		"a recipient in data":      {`{"message":"x","target":"someone"}`, place("target")},
		"an entity in data":        {`{"message":"x","entity_id":"notify.y"}`, place("entity_id")},
		"text turned around":       {data(map[string]any{"message": "a\u202eb"}), place("message")},
		"a zero-width space":       {data(map[string]any{"message": "a\u200bb"}), place("message")},
		"a tag character":          {data(map[string]any{"message": "a\U000E0041"}), place("message")},
		"a letter showing nothing": {data(map[string]any{"title": "a\u3164", "message": "x"}), place("title")},
		"a variation selector":     {data(map[string]any{"message": "a\U000E0101"}), place("message")},
		"an unassigned one":        {data(map[string]any{"message": "a\u2065"}), place("message")},
		"an empty Braille cell":    {data(map[string]any{"message": "a\u2800b"}), place("message")},
		"a joiner in a word":       {data(map[string]any{"message": "a\u200db"}), place("message")},
		"joiners in a row":         {data(map[string]any{"message": "\U0001F469\u200d\u200d\U0001F527"}), place("message")},
		"emoji styles in a row":    {data(map[string]any{"message": "\u26a0\ufe0f\ufe0f"}), place("message")},
		"emoji forms":              {data(map[string]any{"message": "\u26a0\ufe0f 1\ufe0f\u20e3 \U0001F3F3\ufe0f\u200d\U0001F308 \U0001F469\U0001F3FD\u200d\U0001F527 \u2764\ufe0f"}), ""},
		"a carriage return":        {data(map[string]any{"message": "a\rb"}), place("message")},
		"an escape sequence":       {data(map[string]any{"message": "\x1b[2J"}), place("message")},
		"a line separator":         {data(map[string]any{"message": "a\u2028b"}), place("message")},
	} {
		step, entity := call(service, c.data)
		automation := `{"triggers":[{"trigger":"homeassistant","event":"start"}],"actions":[` + step + `]}`
		for check, read := range map[string]struct {
			of       func(json.RawMessage) (content.Named, *content.Refusal)
			in, step string
		}{
			"Script":        {content.Script, script(step), "sequence[0]"},
			"RunningScript": {content.RunningScript, script(step), "sequence[0]"},
			"Automation":    {content.Automation, automation, "actions[0]"},
		} {
			named, refusal := read.of(json.RawMessage(read.in))
			if c.place == "" {
				if refusal != nil || !slices.Equal(named.Control, []string{entity}) {
					t.Errorf("%s: %s: %+v, %v; want %s named for control", name, check, named, refusal, entity)
				}
				continue
			}
			if want := read.step + strings.TrimSuffix(c.place, "."); refusal == nil || refusal.Place != want {
				t.Errorf("%s: %s: %+v, %v; want refused at %s", name, check, named, refusal, want)
			}
		}
	}
}

// The page shows the steps of a script as one text, so nothing beside a
// message may turn it round or hide in it either (ADR 0055). The control:
// the same alias where no step sends a message, and a plain one beside it.
func TestNothingBesideAMessageHidesOrTurnsIt(t *testing.T) {
	t.Parallel()
	send := func(alias string) string {
		return `{"alias":"` + alias + `","action":"notify.send_message","target":{"entity_id":"notify.x"},"data":{"message":"Hello"}}`
	}
	other := `{"alias":"a\u202eb","action":"light.turn_on","target":{"entity_id":"light.x"}}`
	for name, c := range map[string]struct{ steps, place string }{
		"its own alias":           {send(`a\u202eb`), "sequence[0].alias"},
		"a step before":           {other + "," + send("a"), "sequence[0].alias"},
		"a step after":            {send("a") + "," + other, "sequence[1].alias"},
		"a plain alias":           {send("a"), ""},
		"nothing sends a message": {other, ""},
	} {
		_, refusal := content.Script(json.RawMessage(script(c.steps)))
		if got := refusal; (got == nil) != (c.place == "") || got != nil && got.Place != c.place {
			t.Errorf("%s: %v; want refused at %q", name, got, c.place)
		}
	}
}

// A message goes to notify entities alone, by the one service that takes
// them: the services named after a recipient, which take no entity, and
// the others of the domain stay unknown (ADR 0055).
func TestAMessageGoesToNotifyEntitiesAlone(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ step, place string }{
		"a light":                {`{"action":"notify.send_message","target":{"entity_id":"light.x"},"data":{"message":"x"}}`, "sequence[0].target.entity_id"},
		"an area":                {`{"action":"notify.send_message","target":{"area_id":"kitchen"},"data":{"message":"x"}}`, "sequence[0].target.area_id"},
		"nobody":                 {`{"action":"notify.send_message","data":{"message":"x"}}`, "sequence[0]"},
		"all":                    {`{"action":"notify.send_message","target":{"entity_id":"all"},"data":{"message":"x"}}`, "sequence[0].target.entity_id"},
		"a legacy service":       {`{"action":"notify.mobile_app_phone","data":{"message":"x"}}`, "sequence[0]"},
		"a legacy with a target": {`{"action":"notify.mobile_app_phone","target":{"entity_id":"notify.phone"},"data":{"message":"x"}}`, "sequence[0].action"},
		"notify.notify":          {`{"action":"notify.notify","target":{"entity_id":"notify.phone"},"data":{"message":"x"}}`, "sequence[0].action"},
		"persistent":             {`{"action":"notify.persistent_notification","target":{"entity_id":"notify.phone"},"data":{"message":"x"}}`, "sequence[0].action"},
	} {
		if named, refusal := content.Script(json.RawMessage(script(c.step))); refusal == nil || refusal.Place != c.place {
			t.Errorf("%s: %+v, %v; want refused at %s", name, named, refusal, c.place)
		}
	}
	two := `{"action":"notify.send_message","target":{"entity_id":["notify.b","notify.a"]},"data":{"message":"x"}}`
	if named, refusal := content.Script(json.RawMessage(script(two))); refusal != nil || !slices.Equal(named.Control, []string{"notify.a", "notify.b"}) {
		t.Errorf("two recipients: %+v, %v", named, refusal)
	}
}

func TestScriptCheckTakesNoDataAServiceIsNotKnownWith(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, service, data, place string
	}{
		{"a cover's speed", "cover.open_cover", `{"speed":"fast"}`, `sequence[0].data["speed"]`},
		{"a speed beside the position", "cover.set_cover_position", `{"position":40,"speed":"fast"}`, `sequence[0].data["speed"]`},
		{"the upper of a pair", "climate.set_temperature", `{"target_temp_high":24,"target_temp_low":20}`, `sequence[0].data["target_temp_high"]`},
		{"a mode beside the temperature", "climate.set_temperature", `{"temperature":21,"hvac_mode":"heat"}`, `sequence[0].data["hvac_mode"]`},
		{"a fan's percentage in turn_on", "fan.turn_on", `{"percentage":50}`, `sequence[0].data["percentage"]`},
		{"a fan's preset in turn_on", "fan.turn_on", `{"preset_mode":"eco"}`, `sequence[0].data["preset_mode"]`},
		{"an exclude on a cover", "cover.close_cover", `{"exclude":{"area_id":"kitchen"}}`, `sequence[0].data["exclude"]`},
		{"an exclude beside a light's key", "light.turn_on", `{"brightness":10,"exclude":{"area_id":"kitchen"}}`, `sequence[0].data["exclude"]`},
		{"a key on a switch", "switch.turn_on", `{"x":1}`, `sequence[0].data["x"]`},
		{"a siren's tone", "siren.turn_on", `{"tone":"fire"}`, `sequence[0].data["tone"]`},
		{"a siren's duration", "siren.turn_on", `{"duration":30}`, `sequence[0].data["duration"]`},
		{"a light's key on turn_off", "light.turn_off", `{"brightness":10}`, `sequence[0].data["brightness"]`},
		{"a number as a string", "input_number.set_value", `{"value":"21.5"}`, `sequence[0].data["value"]`},
		{"a position as a string", "cover.set_cover_position", `{"position":"40"}`, `sequence[0].data["position"]`},
		{"a volume as a list", "media_player.volume_set", `{"volume_level":[0.4]}`, `sequence[0].data["volume_level"]`},
		{"an option as a number", "input_select.select_option", `{"option":1}`, `sequence[0].data["option"]`},
		{"a mode outside the seven", "climate.set_hvac_mode", `{"hvac_mode":"eco"}`, `sequence[0].data["hvac_mode"]`},
		{"a mode in upper case", "climate.set_hvac_mode", `{"hvac_mode":"HEAT"}`, `sequence[0].data["hvac_mode"]`},
		{"a preset as a number", "climate.set_preset_mode", `{"preset_mode":1}`, `sequence[0].data["preset_mode"]`},
		{"a humidifier's mode as a list", "humidifier.set_mode", `{"mode":["eco"]}`, `sequence[0].data["mode"]`},
		{"a direction outside the two", "fan.set_direction", `{"direction":"left"}`, `sequence[0].data["direction"]`},
		{"a direction left out", "fan.set_direction", `{"direction":null}`, `sequence[0].data["direction"]`},
		{"an oscillation as a word", "fan.oscillate", `{"oscillating":"on"}`, `sequence[0].data["oscillating"]`},
		{"an oscillation as a number", "fan.oscillate", `{"oscillating":1}`, `sequence[0].data["oscillating"]`},
		{"a tilt as a string", "cover.set_cover_tilt_position", `{"tilt_position":"40"}`, `sequence[0].data["tilt_position"]`},
		{"a position on a tilt", "cover.open_cover_tilt", `{"position":40}`, `sequence[0].data["position"]`},
		{"the tool's name of the volume", "media_player.volume_set", `{"volume":40}`, `sequence[0].data["volume"]`},
		{"a code on a cover", "cover.open_cover", `{"code":"1234"}`, `sequence[0].data["code"]`},
		{"a source", "media_player.select_source", `{"source":"TV"}`, "sequence[0].action"},
		{"a toggle", "fan.toggle", ``, "sequence[0].action"},
		{"a counter's fraction", "counter.set_value", `{"value":5.7}`, `sequence[0].data["value"]`},
		{"a duration in seconds", "timer.start", `{"duration":300}`, `sequence[0].data["duration"]`},
		{"a duration as a mapping", "timer.start", `{"duration":{"minutes":5}}`, `sequence[0].data["duration"]`},
		{"a signed duration", "timer.start", `{"duration":"-0:05:00"}`, `sequence[0].data["duration"]`},
		{"a date that is not one", "input_datetime.set_datetime", `{"date":"2026-02-30"}`, `sequence[0].data["date"]`},
		{"a time under the key of a date", "input_datetime.set_datetime", `{"date":"08:30:00"}`, `sequence[0].data["date"]`},
		{"a timestamp", "input_datetime.set_datetime", `{"timestamp":1766000000}`, `sequence[0].data["timestamp"]`},
		{"an away mode as a word", "water_heater.set_away_mode", `{"away_mode":"on"}`, `sequence[0].data["away_mode"]`},
		{"a repeat mode Core's three do not hold", "media_player.repeat_set", `{"repeat":"shuffle"}`, `sequence[0].data["repeat"]`},
		{"a repeat mode in upper case", "media_player.repeat_set", `{"repeat":"ONE"}`, `sequence[0].data["repeat"]`},
		{"a mute as a word", "media_player.volume_mute", `{"is_volume_muted":"on"}`, `sequence[0].data["is_volume_muted"]`},
		{"a command to a remote", "remote.send_command", `{"command":"power"}`, "sequence[0].action"},
		{"a fan speed as a number", "vacuum.set_fan_speed", `{"fan_speed":2}`, `sequence[0].data["fan_speed"]`},
		{"a trigger of the panel", "alarm_control_panel.alarm_trigger", ``, "sequence[0].action"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			step, _ := call(tc.service, tc.data)
			for name, check := range map[string]func(json.RawMessage) (content.Named, *content.Refusal){
				"Script": content.Script, "RunningScript": content.RunningScript,
			} {
				named, refusal := check(json.RawMessage(script(step)))
				if refusal == nil || refusal.Place != tc.place {
					t.Errorf("%s of %s: %+v, %v; want refused at %s", name, step, named, refusal, tc.place)
				}
			}
		})
	}
}

// A code stands in the owner's script, never in what a client writes or
// reads through ha-airlock; where it is read, nothing repeats it.
func TestACodeIsReadOnlyInWhatRunsAndNeverRepeated(t *testing.T) {
	t.Parallel()
	const secret = "90817"
	type check = func(json.RawMessage) (content.Named, *content.Refusal)
	// Core keeps an automation's id in raw_config; a write holds none.
	asAutomation := func(id, step string) json.RawMessage {
		return json.RawMessage(`{` + id + `"triggers":[{"trigger":"homeassistant","event":"start"}],"actions":[` + step + `]}`)
	}
	shown := map[string]check{"Script": content.Script, "Automation": content.Automation}
	running := map[string]check{"RunningScript": content.RunningScript, "RunningAutomation": content.RunningAutomation}
	wrap := func(name, step string) json.RawMessage {
		switch name {
		case "Automation":
			return asAutomation("", step)
		case "RunningAutomation":
			return asAutomation(`"id":"1",`, step)
		}
		return json.RawMessage(script(step))
	}
	place := map[string]string{
		"Script": `sequence[0].data["code"]`, "RunningScript": `sequence[0].data["code"]`,
		"Automation": `actions[0].data["code"]`, "RunningAutomation": `actions[0].data["code"]`,
	}
	for _, service := range []string{"lock.unlock", "lock.open", "alarm_control_panel.alarm_disarm", "alarm_control_panel.alarm_arm_away"} {
		for _, code := range []string{`"` + secret + `"`, secret} {
			step, entity := call(service, `{"code":`+code+`}`)
			for name, c := range shown {
				named, refusal := c(wrap(name, step))
				if refusal == nil || refusal.Place != place[name] {
					t.Errorf("%s of %s: %+v, %v; want refused at the code", name, step, named, refusal)
				} else if strings.Contains(refusal.Error(), secret) {
					t.Errorf("%s repeats the code: %v", name, refusal)
				}
			}
			for name, c := range running {
				named, refusal := c(wrap(name, step))
				if refusal != nil || !slices.Equal(named.Control, []string{entity}) {
					t.Errorf("%s of %s: %+v, %v; want %s named", name, step, named, refusal, entity)
				}
				if strings.Contains(fmtNamed(named), secret) {
					t.Errorf("%s holds the code: %+v", name, named)
				}
			}
		}
		// A code that is no text and no number is refused where it stands,
		// and the refusal does not repeat it either.
		step, _ := call(service, `{"code":["`+secret+`"]}`)
		for name, c := range running {
			if _, refusal := c(wrap(name, step)); refusal == nil || refusal.Place != place[name] || strings.Contains(refusal.Error(), secret) {
				t.Errorf("%s of %s: %v; want refused at the code, without it", name, step, refusal)
			}
		}
	}
	// Anywhere else a code is a key no tool sends.
	step, _ := call("switch.turn_on", `{"code":"`+secret+`"}`)
	for name, c := range running {
		if _, refusal := c(wrap(name, step)); refusal == nil || refusal.Place != place[name] || strings.Contains(refusal.Error(), secret) {
			t.Errorf("%s of %s: %v; want refused at the code, without it", name, step, refusal)
		}
	}
}

func fmtNamed(n content.Named) string {
	raw, _ := json.Marshal(n)
	return string(raw)
}

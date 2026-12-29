// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package content

import (
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Every Core line cited in this file is at 7cabde12812.

// valueKind is the shape the check takes for a key of a known service's
// data (ADR 0027, decision 3): the tool's shape, so that a script means
// what the tool means, without the tool's range or digit rule, since a run
// shows no value and Core refuses what is out of range. A humidifier's mode
// is the exception: Core hands it to the integration unchecked
// (components/humidifier/entity.py:162-164 @4bd327bcfb7), so a script's
// mode is any JSON string the integration answers (ADR 0032, a limit).
// A key is not required: a fan.set_direction step without a direction
// reaches Core, whose schema has the field optional
// (components/fan/services.py:64-69 @4bd327bcfb7).
type valueKind int

const (
	// anyValue is a key of light.turn_on or light.turn_off: Core's keys,
	// read as ADR 0008 read them, the value held only by the passes that
	// refuse a template and an entity id.
	anyValue valueKind = iota + 1
	// numberValue is a JSON number. A number written as a string is not
	// read: Core would coerce it, the tool never sends one.
	numberValue
	// textValue is a JSON string: an option of a dropdown helper, a
	// preset or another mode of a climate device, a fan or a humidifier.
	textValue
	// modeValue is one of Core's seven climate modes (hvacModes).
	modeValue
	// codeValue is a lock's or an alarm panel's code: read only in what
	// runs, refused in a write and a read (ADR 0027, decision 4).
	codeValue
	// sourceValue is a media player's source or sound mode (ADR 0034): a
	// JSON string, read only by a …Calling read and by Scene, whose
	// caller answers it from the
	// player's list (ADR 0030, ADR 0031). Core's cv.string would also take a number; the tool
	// never sends one.
	sourceValue
	// directionValue is one of a fan's two directions (fanDirections).
	directionValue
	// booleanValue is a JSON true or false: whether a fan oscillates.
	// Core's cv.boolean would also take "on" or 1; the tool never sends
	// one.
	booleanValue
	// durationValue is how long a timer runs: a JSON string of hours,
	// minutes and seconds, as the timer's state writes it. Core's
	// cv.time_period also takes seconds as a number, a sign and a
	// mapping (helpers/config_validation.py:561-606 @4bd327bcfb7), which
	// the tool never sends: they are refused, not read.
	durationValue
	// wholeValue is a counter's value: a JSON number of whole digits, as
	// the tool sends it. Core coerces a fraction to an integer
	// (components/counter/services.py:21-25 @4bd327bcfb7), so 5.7 would
	// be read as one value and set as another.
	wholeValue
	// dateValue, timeValue and datetimeValue are a date and time helper's
	// value under the key of its form, a JSON string in the one form each
	// takes in the helper's state (components/input_datetime/entity.py:163-174
	// @4bd327bcfb7), a real date and time.
	dateValue
	timeValue
	datetimeValue
	// repeatValue is one of a media player's three repeat modes
	// (repeatModes), a JSON string.
	repeatValue
	// messageValue is a notification's message or title (ADR 0055): a JSON
	// string. strayEntity refuses a character in it that the owner would
	// not see. Core's cv.string would also take a number.
	messageValue
)

// sendMessage is the one service of the table no control tool calls: a
// client sends a message only by configuration whose text the owner
// approved (ADR 0055, decision 2). Core requires its message
// (components/notify/services.py:33-40 @357c709e39a) and checks that only
// when the step runs, so the check asks for it.
const sendMessage = "notify.send_message"

// durationShape is a timer's duration as its state writes it, leading
// zeros allowed, no sign.
var durationShape = regexp.MustCompile(`^\d{1,4}:[0-5]\d:[0-5]\d$`)

// wholeShape is a counter's value as the tool sends it.
var wholeShape = regexp.MustCompile(`^-?(0|[1-9]\d{0,8})$`)

// momentLayouts are the forms of a date and time helper's value, by kind.
var momentLayouts = map[valueKind]string{
	dateValue: "2006-01-02", timeValue: "15:04:05", datetimeValue: "2006-01-02 15:04:05",
}

// momentOf says whether raw is a JSON string of the form of kind, a real
// date and time written as the layout writes it.
func momentOf(of valueKind, raw json.RawMessage) bool {
	var text string
	if json.Unmarshal(raw, &text) != nil {
		return false
	}
	parsed, err := time.Parse(momentLayouts[of], text)
	return err == nil && parsed.Format(momentLayouts[of]) == text
}

// selectSource is the service whose source is answered from the player's
// list (ADR 0030): a read that does not return sources refuses it.
const selectSource = "media_player.select_source"

// sourceServices are the services whose value is answered from a list of
// the player, by the list (Source.Of): the source and, since ADR 0034, the
// sound mode, which Core hands on unchecked alike
// (components/media_player/entity.py:498-512 @4bd327bcfb7).
var sourceServices = map[string]string{selectSource: "", "media_player.select_sound_mode": SoundMode}

// hvacModes are Core's climate modes (components/climate/const.py:24-50).
var hvacModes = []string{"off", "heat", "cool", "heat_cool", "auto", "dry", "fan_only"}

// fanDirections are a fan's two directions, the only ones the tool sends
// (components/fan/const.py:23-24 @4bd327bcfb7).
var fanDirections = []string{"forward", "reverse"}

// repeatModes are Core's repeat modes, the only ones the tool sends
// (components/media_player/const.py:146-151 @4bd327bcfb7).
var repeatModes = []string{"off", "one", "all"}

// lightTurnOn and lightTurnOff are the keys Core's light services take
// beside the target (components/light/const.py:193-243,
// components/light/services.py:79-95). ADR 0008 accepted the light's data
// as Core takes it; ADR 0027 closes it to these keys, which leaves out
// exclude (helpers/config_validation.py:1384-1403).
var (
	lightTurnOn = []string{
		"profile", "transition", "brightness", "brightness_pct", "brightness_step", "brightness_step_pct",
		"color_name", "color_temp_kelvin", "hs_color", "rgb_color", "rgbw_color", "rgbww_color", "xy_color",
		"white", "flash", "effect",
	}
	lightTurnOff = []string{"transition", "flash"}
)

// knownServices are the services a script or an automation may call, each
// with the keys its data may hold: the services the control tools call,
// each with the tool's one field (ADR 0027). media_player.select_source is
// among them since ADR 0030, which supersedes ADR 0027 decision 5: the
// check returns its source in Named.Sources, and the gate answers it from
// the player's list, as the tool's is answered; a read that returns no
// sources refuses it (selectSource). A key of data beyond these is not
// read, whatever Core takes. A service joins when a tool calls it, but for
// sendMessage, which joined by ADR 0055; the guard of internal/catalog
// holds the two equal but for it.
//
// Core's schemas: input_number/services.py:61-65,
// input_select/services.py:53-57, input_button/services.py:35-37,
// counter/services.py:14-20, cover/services.py:21-49,
// valve/services.py:20-47, climate/services.py:35-57, :188-235,
// fan/services.py:18-31, :70-79, humidifier/services.py:58-81,
// lock/services.py:10-31, alarm_control_panel/services.py:18-56,
// media_player/services.py:96-182, switch/services.py:13-18,
// input_boolean/services.py:36-41 (all under components/). At
// 4bd327bcfb7, the services ADR 0032 adds: climate/services.py:215-220,
// :236-253, fan/services.py:58-69, :80-85, humidifier/services.py:67-72,
// cover/services.py:58-70, :79-88; the services ADR 0034 adds:
// media_player/services.py:183-197, :229-234, :278-300.
var knownServices = func() map[string]map[string]valueKind {
	none := map[string]valueKind{}
	code := map[string]valueKind{"code": codeValue}
	keys := func(kind valueKind, names ...string) map[string]valueKind {
		m := map[string]valueKind{}
		for _, n := range names {
			m[n] = kind
		}
		return m
	}
	return map[string]map[string]valueKind{
		"light.turn_on":                          keys(anyValue, lightTurnOn...),
		"light.turn_off":                         keys(anyValue, lightTurnOff...),
		"switch.turn_on":                         none,
		"switch.turn_off":                        none,
		"input_boolean.turn_on":                  none,
		"input_boolean.turn_off":                 none,
		"input_number.set_value":                 keys(numberValue, "value"),
		"input_select.select_option":             keys(textValue, "option"),
		"input_button.press":                     none,
		"counter.increment":                      none,
		"counter.decrement":                      none,
		"counter.reset":                          none,
		"cover.open_cover":                       none,
		"cover.close_cover":                      none,
		"cover.stop_cover":                       none,
		"cover.set_cover_position":               keys(numberValue, "position"),
		"cover.open_cover_tilt":                  none,
		"cover.close_cover_tilt":                 none,
		"cover.set_cover_tilt_position":          keys(numberValue, "tilt_position"),
		"valve.open_valve":                       none,
		"valve.close_valve":                      none,
		"valve.stop_valve":                       none,
		"valve.set_valve_position":               keys(numberValue, "position"),
		"climate.turn_on":                        none,
		"climate.turn_off":                       none,
		"climate.set_temperature":                keys(numberValue, "temperature"),
		"climate.set_hvac_mode":                  keys(modeValue, "hvac_mode"),
		"climate.set_humidity":                   keys(numberValue, "humidity"),
		"climate.set_preset_mode":                keys(textValue, "preset_mode"),
		"climate.set_fan_mode":                   keys(textValue, "fan_mode"),
		"climate.set_swing_mode":                 keys(textValue, "swing_mode"),
		"climate.set_swing_horizontal_mode":      keys(textValue, "swing_horizontal_mode"),
		"fan.turn_on":                            none,
		"fan.turn_off":                           none,
		"fan.set_percentage":                     keys(numberValue, "percentage"),
		"fan.set_preset_mode":                    keys(textValue, "preset_mode"),
		"fan.set_direction":                      keys(directionValue, "direction"),
		"fan.oscillate":                          keys(booleanValue, "oscillating"),
		"humidifier.turn_on":                     none,
		"humidifier.turn_off":                    none,
		"humidifier.set_humidity":                keys(numberValue, "humidity"),
		"humidifier.set_mode":                    keys(textValue, "mode"),
		"lock.lock":                              code,
		"lock.unlock":                            code,
		"lock.open":                              code,
		"alarm_control_panel.alarm_disarm":       code,
		"alarm_control_panel.alarm_arm_home":     code,
		"alarm_control_panel.alarm_arm_away":     code,
		"alarm_control_panel.alarm_arm_night":    code,
		"alarm_control_panel.alarm_arm_vacation": code,
		"media_player.turn_on":                   none,
		"media_player.turn_off":                  none,
		"media_player.media_play":                none,
		"media_player.media_pause":               none,
		"media_player.media_stop":                none,
		"media_player.media_next_track":          none,
		"media_player.media_previous_track":      none,
		"media_player.volume_set":                keys(numberValue, "volume_level"),
		selectSource:                             keys(sourceValue, "source"),
		"media_player.volume_mute":               keys(booleanValue, "is_volume_muted"),
		"media_player.shuffle_set":               keys(booleanValue, "shuffle"),
		"media_player.repeat_set":                keys(repeatValue, "repeat"),
		"media_player.select_sound_mode":         keys(sourceValue, "sound_mode"),
		"number.set_value":                       keys(numberValue, "value"),
		"select.select_option":                   keys(textValue, "option"),
		"text.set_value":                         keys(textValue, "value"),
		"input_text.set_value":                   keys(textValue, "value"),
		"input_datetime.set_datetime":            {"date": dateValue, "time": timeValue, "datetime": datetimeValue},
		"timer.start":                            keys(durationValue, "duration"),
		"timer.pause":                            none,
		"timer.cancel":                           none,
		"timer.finish":                           none,
		"counter.set_value":                      keys(wholeValue, "value"),
		"vacuum.start":                           none,
		"vacuum.pause":                           none,
		"vacuum.stop":                            none,
		"vacuum.return_to_base":                  none,
		"vacuum.locate":                          none,
		"vacuum.clean_spot":                      none,
		"vacuum.set_fan_speed":                   keys(textValue, "fan_speed"),
		"button.press":                           none,
		"siren.turn_on":                          none,
		"siren.turn_off":                         none,
		"lawn_mower.start_mowing":                none,
		"lawn_mower.pause":                       none,
		"lawn_mower.dock":                        none,
		"water_heater.turn_on":                   none,
		"water_heater.turn_off":                  none,
		"water_heater.set_operation_mode":        keys(textValue, "operation_mode"),
		"water_heater.set_temperature":           keys(numberValue, "temperature"),
		"water_heater.set_away_mode":             keys(booleanValue, "away_mode"),
		"remote.turn_on":                         none,
		"remote.turn_off":                        none,
		sendMessage:                              keys(messageValue, "message", "title"),
	}
}()

// calledServices are the services a …Calling read follows (ADR 0029):
// those the run tools call, by ADR 0027's rule that a service joins when a
// tool calls it. Each is followed without data: the tools send none but
// automation_trigger's skip_condition, which the server fixes. Without it
// Core skips the automation's conditions (components/automation/
// services.py:71-76 @4bd327bcfb7); the automation is read whole, its
// conditions and actions alike, so what runs is named either way. A
// service of a script's own, script.<id>, is not among them: Core
// registers it under the script's unique id, not its entity id
// (components/script/entity.py:454-461 @4bd327bcfb7), so the check could
// not say which entity it calls.
var calledServices = []string{
	"automation.trigger",
	"automation.turn_off",
	"automation.turn_on",
	"scene.turn_on",
	"script.turn_on",
}

// CalledServices returns the services a …Calling read follows, sorted. It
// is a copy, as KnownServices is.
func CalledServices() []string {
	return slices.Clone(calledServices)
}

// KnownServices returns the services the check reads, written
// domain.service, each with the keys its data may hold, sorted. It is a
// copy: the table is the check's, and a caller cannot change it.
func KnownServices() map[string][]string {
	out := make(map[string][]string, len(knownServices))
	for service, keys := range knownServices {
		out[service] = slices.Sorted(maps.Keys(keys))
	}
	return out
}

// dataValue checks the value of a known key of data by its kind. No
// refusal holds the value: a code is the owner's secret, and the place
// names where it stands.
func (c *scriptCheck) dataValue(place string, of valueKind, raw json.RawMessage) *Refusal {
	switch of {
	case anyValue:
		// Held by the passes for a template and an entity id alone.
	case numberValue:
		if !isNumber(kind(raw)) {
			return &Refusal{Place: place, Reason: "the value is a JSON number, as the control tool sends it"}
		}
	case textValue, messageValue:
		if kind(raw) != '"' {
			return &Refusal{Place: place, Reason: "the value is a JSON string"}
		}
	case modeValue:
		var mode string
		if json.Unmarshal(raw, &mode) != nil || !slices.Contains(hvacModes, mode) {
			return &Refusal{Place: place, Reason: "the mode is one of Home Assistant's climate modes: " + strings.Join(hvacModes, ", ")}
		}
	case codeValue:
		if !c.running {
			return &Refusal{Place: place, Reason: "a code is not written into configuration through ha-airlock, nor read back out of it; the device's own default code is used where none is given"}
		}
		if k := kind(raw); k != '"' && !isNumber(k) {
			return &Refusal{Place: place, Reason: "a code is text or a number"}
		}
	case directionValue, repeatValue:
		// One of a closed list: a fan's directions or a player's repeat
		// modes.
		list, noun := fanDirections, "the direction"
		if of == repeatValue {
			list, noun = repeatModes, "the repeat mode"
		}
		var text string
		if json.Unmarshal(raw, &text) != nil || !slices.Contains(list, text) {
			return &Refusal{Place: place, Reason: noun + " is one of " + strings.Join(list, ", ")}
		}
	case booleanValue:
		if k := string(raw); k != "true" && k != "false" {
			return &Refusal{Place: place, Reason: "the value is a JSON true or false, as the control tool sends it"}
		}
	case wholeValue:
		if !wholeShape.Match(raw) {
			return &Refusal{Place: place, Reason: "the value is a whole number of digits, as the control tool sends it"}
		}
	case durationValue:
		var text string
		if json.Unmarshal(raw, &text) != nil || !durationShape.MatchString(text) {
			return &Refusal{Place: place, Reason: "the duration is a JSON string of hours, minutes and seconds such as 0:05:00, as the control tool sends it"}
		}
	case dateValue, timeValue, datetimeValue:
		if !momentOf(of, raw) {
			return &Refusal{Place: place, Reason: "the value is a JSON string of the form " + momentLayouts[of] + " with a real date and time, as the control tool sends it"}
		}
	case sourceValue:
		// Reached by a …Calling read alone: serviceCall refuses the
		// service in the others.
		if kind(raw) != '"' {
			return &Refusal{Place: place, Reason: "the source or the sound mode is a JSON string, as the control tool sends it"}
		}
	}
	return nil
}

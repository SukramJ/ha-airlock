// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package content

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
)

// A scene sets what a script may call, no more (ADR 0032). Core activates
// a scene by handing each entry to the reproduce_state platform of the
// entity's domain (helpers/state.py:43-62 @4bd327bcfb7), which turns the
// entry's state and attributes into service calls. reproduceTable holds,
// per domain, which state and which attribute reach which service with
// which key of its data; Scene decides each such call as a script's call
// of the same service is decided, by knownServices. A state or attribute
// that reaches a service no tool calls is refused at its place, and a new
// tool opens it by joining knownServices, with no code of the scene's.
//
// Every Core line cited in this file is at 4bd327bcfb7, under
// homeassistant/components/<domain>/reproduce_state.py unless named
// otherwise. TestSceneReproduceTableIsCores holds the table equal to a
// copy, and TestCoreReproduceFilesAreThePinned the 25 files equal to the
// pinned blobs, so that a change of Core's fails at the next pin bump.

// nullRule says what Core does with an attribute whose value is null.
type nullRule int

const (
	// nullCalls: the call is made, with null as the key's value. The
	// value check then refuses it where the tool sends a number, a text or
	// a boolean.
	nullCalls nullRule = iota
	// nullSkips: Core tests the value is not None and makes no call.
	nullSkips
	// nullOmits: the call is made without the key: climate's call_service
	// drops a None from the data (climate :45-49).
	nullOmits
)

// reproduceAttribute is one attribute Core's reproduce acts on.
type reproduceAttribute struct {
	// service is the service whose data the value fills, domain.service.
	service string
	// key is the key of the service's data the value fills.
	key string
	// instead are the services Core may call in its place, without the
	// value, by the entity's features: a cover without a position opened
	// or closed.
	instead []string
	// null is what Core does with a null value.
	null nullRule
	// answered marks the attribute the gate answers from the entity's
	// state instead of deciding by knownServices: a dropdown helper's
	// options (ADR 0032, T13).
	answered bool
	// onOff reads the attribute as Home Assistant's state writes it, the
	// text on or off, as the tool's true or false, and nothing else Core's
	// cv.boolean would take: a water heater's away mode
	// (components/water_heater/entity.py:167-171 @4bd327bcfb7; ADR 0033,
	// N12).
	onOff bool
	// unbounded marks an attribute whose service Core neither bounds nor
	// keeps to a number: a water heater's temperature is Coerce(float),
	// which takes the text "nan", with no range
	// (components/water_heater/services.py:30-35 @4bd327bcfb7), passed on
	// as the scene holds it (reproduce_state.py:83-100). A run reads the
	// scene's file for it, so that its form is the tool's.
	unbounded bool
}

// stateAsValue is a state Core passes as the value of a service's key,
// whatever it holds.
type stateAsValue struct {
	service, key string
	// decimal accepts only a state of decimalState's form: the tool's
	// value is a JSON number, and Core parses the state with float().
	decimal bool
	// digits accepts only a state of plain digits, which Core's isdigit()
	// takes and the tool's whole number sends (ADR 0033, N12).
	digits bool
	// moment accepts only a state of one of a date and time helper's three
	// forms, read as the key of its form. Core picks the key by the live
	// helper's kind and calls only where the state parses as that kind
	// (components/input_datetime/reproduce_state.py:52-84 @4bd327bcfb7);
	// either way the call is set_datetime with a key the tool sends, an
	// equivalence stated here (ADR 0033, N12).
	moment bool
	// unparsed are states Core's own parse of the state refuses before
	// any call, so that they call nothing: Home Assistant's two states of
	// an entity without a value, which the scene editor captures as they
	// are, and which neither float() nor isdigit() takes.
	unparsed []string
}

// noValue are Home Assistant's states of an entity that has none
// (const.py STATE_UNKNOWN, STATE_UNAVAILABLE).
var noValue = []string{"unknown", "unavailable"}

// decimalState is a plain decimal number, what a JSON number of the tool
// writes as text without an exponent.
var decimalState = regexp.MustCompile(`^-?\d+(\.\d+)?$`)

// check refuses a state that is the value in a form the tool does not
// send it in, or under a key no tool sends.
func (v *stateAsValue) check(state, statePlace string) *Refusal {
	key := v.key
	if v.moment {
		of := momentKind(state)
		if of == 0 {
			return &Refusal{Place: statePlace, Reason: "the state is a date such as 2026-12-20, a time such as 08:30:00 or both, as the control tool sends its value"}
		}
		key = momentKeys[of]
	}
	if r := knownKey(statePlace, v.service, key, "this state"); r != nil {
		return r
	}
	if v.decimal && !decimalState.MatchString(state) {
		return &Refusal{Place: statePlace, Reason: "the state is a plain decimal number, as the control tool sends its value"}
	}
	if v.digits && !digitState.MatchString(state) {
		return &Refusal{Place: statePlace, Reason: "the state is a whole number of plain digits, as the control tool sends its value"}
	}
	return nil
}

// onOrOff refuses a value other than on or off, as Home Assistant states
// it, and true or false, as the tool sends it.
func onOrOff(at string, value json.RawMessage) *Refusal {
	var text string
	if k := string(value); k != "true" && k != "false" && (json.Unmarshal(value, &text) != nil || text != "on" && text != "off") {
		return &Refusal{Place: at, Reason: "the value is on or off, as Home Assistant states it, or true or false, as the control tool sends it"}
	}
	return nil
}

// digitState is a state Core's isdigit() takes and the tool can send.
var digitState = regexp.MustCompile(`^\d{1,9}$`)

// momentKind is the kind of a date and time helper's value a state is,
// by its form; 0 for none.
func momentKind(state string) valueKind {
	for _, of := range []valueKind{dateValue, timeValue, datetimeValue} {
		raw, _ := json.Marshal(state)
		if momentOf(of, raw) {
			return of
		}
	}
	return 0
}

// momentKeys are set_datetime's keys, by the kind of value.
var momentKeys = map[valueKind]string{dateValue: "date", timeValue: "time", datetimeValue: "datetime"}

// reproduceDomain is what Core's reproduce of one domain calls.
type reproduceDomain struct {
	// states are the literal states that call a service, each with every
	// service it may call: which of them Core calls depends on the
	// entity's present state and features, which a write does not read.
	// Core as read logs any other literal state and returns; it is refused
	// here all the same, but for noValue, since another version of Core may
	// know it.
	states map[string][]string
	// value is set where every state is passed as a value: Core's own
	// parse of it (a float, a digit, a date) is not copied, so a state
	// Core would ignore is decided as one it calls with (fail closed).
	value *stateAsValue
	// attributes are the attributes Core reads; every other one is
	// ignored. They are checked whatever the state (ADR 0031, decision 2):
	// a later edit of the state alone would make them act.
	attributes map[string]reproduceAttribute
}

// onOff are the two states of a domain whose reproduce turns on and off.
func onOff(domain string) map[string][]string {
	return map[string][]string{"on": {domain + ".turn_on"}, "off": {domain + ".turn_off"}}
}

// cover's services: a state opens or closes the cover and its tilt, by
// position where the cover has no open or close (:106-158, :227-250; the
// features from the live state, :202-210).
var (
	coverOpening = []string{"cover.open_cover", "cover.set_cover_position", "cover.open_cover_tilt", "cover.set_cover_tilt_position"}
	coverClosing = []string{"cover.close_cover", "cover.set_cover_position", "cover.close_cover_tilt", "cover.set_cover_tilt_position"}
)

// mediaOn are a media player's services for a state other than off: it is
// turned on where it can be (:73-84), then played, stopped or paused
// (:145-156).
var mediaOn = []string{"media_player.turn_on"}

// reproduceTable is Core's 25 reproduce platforms, each row read at its
// lines.
var reproduceTable = map[string]reproduceDomain{
	// :16-24, :51-64. armed_custom_bypass and triggered call services no
	// tool calls (internal/catalog/control.go).
	"alarm_control_panel": {states: map[string][]string{
		"armed_away":          {"alarm_control_panel.alarm_arm_away"},
		"armed_custom_bypass": {"alarm_control_panel.alarm_arm_custom_bypass"},
		"armed_home":          {"alarm_control_panel.alarm_arm_home"},
		"armed_night":         {"alarm_control_panel.alarm_arm_night"},
		"armed_vacation":      {"alarm_control_panel.alarm_arm_vacation"},
		"disarmed":            {"alarm_control_panel.alarm_disarm"},
		"triggered":           {"alarm_control_panel.alarm_trigger"},
	}},
	// :15, :42-46.
	"alert": {states: onOff("alert")},
	// :21, :48-51. Refused before the table as an indirect domain.
	"automation": {states: onOff("automation")},
	// A state among HVAC_MODES (:55-60; components/climate/const.py:28-50).
	// The temperatures are one call (:62-75), every other attribute its
	// own (:77-114); call_service drops a None from the data (:45-49).
	"climate": {
		states: map[string][]string{
			"off": {"climate.set_hvac_mode"}, "heat": {"climate.set_hvac_mode"}, "cool": {"climate.set_hvac_mode"},
			"heat_cool": {"climate.set_hvac_mode"}, "auto": {"climate.set_hvac_mode"}, "dry": {"climate.set_hvac_mode"},
			"fan_only": {"climate.set_hvac_mode"},
		},
		attributes: map[string]reproduceAttribute{
			"temperature":           {service: "climate.set_temperature", key: "temperature", null: nullSkips},
			"target_temp_high":      {service: "climate.set_temperature", key: "target_temp_high", null: nullSkips},
			"target_temp_low":       {service: "climate.set_temperature", key: "target_temp_low", null: nullSkips},
			"preset_mode":           {service: "climate.set_preset_mode", key: "preset_mode", null: nullSkips},
			"swing_mode":            {service: "climate.set_swing_mode", key: "swing_mode", null: nullSkips},
			"swing_horizontal_mode": {service: "climate.set_swing_horizontal_mode", key: "swing_horizontal_mode", null: nullSkips},
			"fan_mode":              {service: "climate.set_fan_mode", key: "fan_mode", null: nullSkips},
			// Tested for presence alone (:111-114).
			"humidity": {service: "climate.set_humidity", key: "humidity", null: nullOmits},
		},
	},
	// A digit state is the value (:28-45); another calls nothing (:28-32).
	"counter": {value: &stateAsValue{service: "counter.set_value", key: "value", digits: true, unparsed: noValue}},
	// :24-26, :227-250; a position or a tilt opens or closes where the
	// cover has none (:52-104). A null is not set (:220-225).
	"cover": {
		states: map[string][]string{
			"open": coverOpening, "opening": coverOpening,
			"closed": coverClosing, "closing": coverClosing,
		},
		attributes: map[string]reproduceAttribute{
			"current_position": {
				service: "cover.set_cover_position", key: "position",
				instead: []string{"cover.open_cover", "cover.close_cover"}, null: nullSkips,
			},
			"current_tilt_position": {
				service: "cover.set_cover_tilt_position", key: "tilt_position",
				instead: []string{"cover.open_cover_tilt", "cover.close_cover_tilt"}, null: nullSkips,
			},
		},
	},
	// :62-99. Where the fan is off, Core sends percentage and preset_mode
	// inside fan.turn_on (:62-75); they are decided as set_percentage and
	// set_preset_mode, the services Core calls for them on a fan turned on
	// (:84-87): the same effect, and fan.turn_on keeps the tool's empty
	// data (ADR 0032, T16). direction and oscillating are sent as they are
	// whenever they differ from the fan's (:93-97).
	"fan": {
		states: onOff("fan"),
		attributes: map[string]reproduceAttribute{
			"percentage":  {service: "fan.set_percentage", key: "percentage", null: nullSkips},
			"preset_mode": {service: "fan.set_preset_mode", key: "preset_mode", null: nullSkips},
			"direction":   {service: "fan.set_direction", key: "direction", null: nullCalls},
			"oscillating": {service: "fan.oscillate", key: "oscillating", null: nullCalls},
		},
	},
	// Forwards to the members (group/reproduce_state.py:20-34). Refused
	// before the table as an indirect domain.
	"group": {},
	// :53-91: mode and humidity are sent as they are whenever they differ
	// from the device's.
	"humidifier": {
		states: onOff("humidifier"),
		attributes: map[string]reproduceAttribute{
			"mode":     {service: "humidifier.set_mode", key: "mode", null: nullCalls},
			"humidity": {service: "humidifier.set_humidity", key: "humidity", null: nullCalls},
		},
	},
	// :28-41.
	"input_boolean": {states: onOff("input_boolean")},
	// The state is the datetime, the time or the date, by the helper's
	// kind (:55-84): read as the key of its own form (moment).
	"input_datetime": {value: &stateAsValue{service: "input_datetime.set_datetime", key: "datetime", moment: true}},
	// A float state is the value (:30-46). Python's float() also takes
	// "nan", "inf" and exponents, which a script cannot send (the tool's
	// number): only a plain decimal is accepted (decimalState). A state
	// float() refuses calls nothing (:30-36).
	"input_number": {value: &stateAsValue{service: "input_number.set_value", key: "value", decimal: true, unparsed: noValue}},
	// The state is the option (:54-60); options replace the helper's list
	// (:39-52), answered by the gate from the helper's own (ADR 0032, T13).
	"input_select": {
		value: &stateAsValue{service: "input_select.select_option", key: "option"},
		attributes: map[string]reproduceAttribute{
			"options": {service: "input_select.set_options", key: "options", null: nullCalls, answered: true},
		},
	},
	// The state is the value (:34-42).
	"input_text": {value: &stateAsValue{service: "input_text.set_value", key: "value"}},
	// :25-40, :127-161: the brightness, the effect, and the colour of the
	// colour mode or the first given, each a key of light.turn_on. A None
	// is not sent (:131, :142, :153-158). In the white mode the brightness
	// is sent as white (:67-69), a key of light.turn_on too.
	"light": {
		states: onOff("light"),
		attributes: map[string]reproduceAttribute{
			"brightness":        {service: "light.turn_on", key: "brightness", null: nullSkips},
			"effect":            {service: "light.turn_on", key: "effect", null: nullSkips},
			"hs_color":          {service: "light.turn_on", key: "hs_color", null: nullSkips},
			"color_temp_kelvin": {service: "light.turn_on", key: "color_temp_kelvin", null: nullSkips},
			"rgb_color":         {service: "light.turn_on", key: "rgb_color", null: nullSkips},
			"rgbw_color":        {service: "light.turn_on", key: "rgbw_color", null: nullSkips},
			"rgbww_color":       {service: "light.turn_on", key: "rgbww_color", null: nullSkips},
			"xy_color":          {service: "light.turn_on", key: "xy_color", null: nullSkips},
		},
	},
	// :16-23, :50-55.
	"lock": {states: map[string][]string{
		"locked": {"lock.lock"}, "locking": {"lock.lock"},
		"unlocked": {"lock.unlock"}, "unlocking": {"lock.unlock"},
		"open": {"lock.open"}, "opening": {"lock.open"},
	}},
	// :27-34, :66-156 (the names, components/media_player/const.py:164-187).
	// A media content is sent where both its keys are given (:132-143);
	// each is checked alone, as it would act once the other is added.
	"media_player": {
		states: map[string][]string{
			"off":       {"media_player.turn_off"},
			"on":        mediaOn,
			"buffering": append(slices.Clone(mediaOn), "media_player.media_play"),
			"playing":   append(slices.Clone(mediaOn), "media_player.media_play"),
			"idle":      append(slices.Clone(mediaOn), "media_player.media_stop"),
			"paused":    append(slices.Clone(mediaOn), "media_player.media_pause"),
		},
		attributes: map[string]reproduceAttribute{
			"source":             {service: selectSource, key: "source", null: nullCalls},
			"sound_mode":         {service: "media_player.select_sound_mode", key: "sound_mode", null: nullCalls},
			"volume_level":       {service: "media_player.volume_set", key: "volume_level", null: nullCalls},
			"is_volume_muted":    {service: "media_player.volume_mute", key: "is_volume_muted", null: nullCalls},
			"media_content_type": {service: "media_player.play_media", key: "media_content_type", null: nullCalls},
			"media_content_id":   {service: "media_player.play_media", key: "media_content_id", null: nullCalls},
		},
	},
	// A float state is the value (:28-48); one float() refuses calls
	// nothing (:28-34). Python's float() also takes "nan", which Core's
	// range check passes (components/number/services.py:19): only a plain
	// decimal is accepted, as for input_number.
	"number": {value: &stateAsValue{service: "number.set_value", key: "value", decimal: true, unparsed: noValue}},
	// :15, :42-45.
	"remote": {states: onOff("remote")},
	// A state among the entity's options is the option (:33-53); one the
	// live entity does not list, or of an entity Home Assistant holds no
	// state of, calls nothing (:29-39). select.select_option, which a tool
	// calls, is decided by the rules for the entity whatever the state;
	// Core checks the option against the list once more.
	"select": {value: &stateAsValue{service: "select.select_option", key: "option"}},
	// :15, :42-45.
	"switch": {states: onOff("switch")},
	// The state is the value (:32-40).
	"text": {value: &stateAsValue{service: "text.set_value", key: "value"}},
	// :23, :52-61 (components/timer/const.py:25-27): a duration is sent
	// with the start of an active timer.
	"timer": {
		states: map[string][]string{"active": {"timer.start"}, "paused": {"timer.pause"}, "idle": {"timer.cancel"}},
		attributes: map[string]reproduceAttribute{
			"duration": {service: "timer.start", key: "duration", null: nullCalls},
		},
	},
	// :16-22, :50-78 (components/vacuum/const.py:35-39).
	"vacuum": {
		states: map[string][]string{
			"cleaning": {"vacuum.start"}, "docked": {"vacuum.return_to_base"}, "returning": {"vacuum.return_to_base"},
			"idle": {"vacuum.stop"}, "paused": {"vacuum.pause"},
		},
		attributes: map[string]reproduceAttribute{
			"fan_speed": {service: "vacuum.set_fan_speed", key: "fan_speed", null: nullCalls},
		},
	},
	// :28-37, :70-118 (the operation modes, components/water_heater/
	// const.py:62-67).
	"water_heater": {
		states: map[string][]string{
			"on": {"water_heater.turn_on"}, "off": {"water_heater.turn_off"},
			"eco": {"water_heater.set_operation_mode"}, "electric": {"water_heater.set_operation_mode"},
			"gas": {"water_heater.set_operation_mode"}, "heat_pump": {"water_heater.set_operation_mode"},
			"high_demand": {"water_heater.set_operation_mode"}, "performance": {"water_heater.set_operation_mode"},
		},
		attributes: map[string]reproduceAttribute{
			"temperature": {service: "water_heater.set_temperature", key: "temperature", null: nullSkips, unbounded: true},
			"away_mode":   {service: "water_heater.set_away_mode", key: "away_mode", null: nullSkips, onOff: true},
		},
	},
}

// unreproduced are the entity domains Core ships without a reproduce
// platform: a scene's entry of one is logged and calls nothing
// (helpers/state.py:51-58). They are the entity platforms
// (generated/entity_platforms.py:12-57) less the 25 of reproduceTable and
// scene, an indirect domain, and the helper and core domains whose
// integration sets up an entity component of its own without the
// platform: input_button (components/input_button/__init__.py:93),
// schedule (components/schedule/__init__.py:63), zone
// (components/zone/__init__.py:437), person
// (components/person/__init__.py:423), sun (components/sun/__init__.py:63).
// A domain in neither list may be a custom integration's, whose reproduce
// the check has not read: it is refused (ADR 0032, T15).
var unreproduced = []string{
	"ai_task", "air_quality", "assist_satellite", "binary_sensor", "button", "calendar", "camera",
	"conversation", "date", "datetime", "device_tracker", "event", "geo_location", "image",
	"image_processing", "infrared", "lawn_mower", "notify", "radio_frequency", "sensor", "siren", "stt",
	"time", "timer_list", "todo", "tts", "update", "valve", "wake_word", "weather",
	"input_button", "schedule", "zone", "person", "sun",
}

// Options are the options a scene sets on a dropdown helper, which the
// gate answers from the helper's own list (ADR 0032, T13): Core replaces
// the list with them (components/input_select/entity.py:95-119), and an
// equal list changes nothing.
type Options struct {
	// Entity is the helper: input_select.x.
	Entity string
	// Options are the options as written, in their order.
	Options []string
	// Place is the options' own place.
	Place string
}

// reproduceEntry checks one scene entry of domain at place against the
// table and returns the source and the options it sets, if any. state is
// the entry's state as Core reads it, a boolean already on or off; attrs
// are the entry's other keys, none for a state alone; statePlace is where
// the state stands.
func reproduceEntry(id, domain, place, statePlace, state string, attrs map[string]json.RawMessage) (entryFacts, *Refusal) {
	if slices.Contains(indirect, domain) {
		// Scene refuses these first; kept here so that the table's empty
		// group row can never pass one.
		return entryFacts{}, &Refusal{Place: place, Reason: "an entity of the domain " + domain + " acts on configuration the check does not read"}
	}
	row, ok := reproduceTable[domain]
	if !ok {
		if slices.Contains(unreproduced, domain) {
			return entryFacts{}, nil
		}
		return entryFacts{}, &Refusal{Place: place, Reason: "Home Assistant sets an entity of the domain " + domain +
			" through an integration whose reproduction of a scene ha-airlock has not read"}
	}
	out := entryFacts{state: shownState(id, domain, state, attrs)}
	services, listed := row.states[state]
	if row.value == nil && !listed && !slices.Contains(noValue, state) {
		// Core as it was read calls nothing for it. A version that knows the
		// state may call what no tool calls.
		return entryFacts{}, &Refusal{Place: statePlace, Reason: "ha-airlock does not know what Home Assistant does for this state of an entity of the domain " + domain}
	}
	if v := row.value; v != nil && !slices.Contains(v.unparsed, state) {
		services = []string{v.service}
		if r := v.check(state, statePlace); r != nil {
			return entryFacts{}, r
		}
	}
	for _, service := range services {
		if _, known := knownServices[service]; !known {
			return entryFacts{}, &Refusal{Place: statePlace, Reason: "no tool of ha-airlock calls " + service + ", which Home Assistant calls for this state"}
		}
	}
	for _, key := range sortedKeys(attrs) {
		a, read := row.attributes[key]
		if !read {
			continue
		}
		at, value := place+"."+key, attrs[key]
		isNull := kind(value) == 'n'
		if isNull && a.null == nullSkips {
			continue
		}
		if a.answered {
			list, r := optionList(at, value)
			if r != nil {
				return entryFacts{}, r
			}
			out.options = &Options{Entity: id, Options: list, Place: at}
			continue
		}
		for _, service := range a.instead {
			if _, known := knownServices[service]; !known {
				return entryFacts{}, &Refusal{Place: at, Reason: "no tool of ha-airlock calls " + service + ", which Home Assistant calls for this attribute"}
			}
		}
		if isNull && a.null == nullOmits {
			if _, known := knownServices[a.service]; !known {
				return entryFacts{}, &Refusal{Place: at, Reason: "no tool of ha-airlock calls " + a.service + ", which Home Assistant calls for this attribute"}
			}
			continue
		}
		if r := knownKey(at, a.service, a.key, "this attribute"); r != nil {
			return entryFacts{}, r
		}
		of := knownServices[a.service][a.key]
		if a.onOff {
			if r := onOrOff(at, value); r != nil {
				return entryFacts{}, r
			}
			continue
		}
		if r := (&scriptCheck{}).dataValue(at, of, value); r != nil {
			return entryFacts{}, r
		}
		if of == sourceValue {
			var s string
			_ = json.Unmarshal(value, &s)
			out.sources = append(out.sources, Source{Entity: id, Of: sourceServices[a.service], Source: s, Place: at})
		}
	}
	return out, nil
}

// entryFacts are what the gate answers of one scene entry: the source it
// sets, the options.
type entryFacts struct {
	sources []Source
	options *Options
	state   *State
}

// shownDomains are the domains whose state a scene sets is shown to the
// owner: a lock, a cover and an alarm panel, on which the state is the
// difference between securing and opening a home. A valve and a lawn mower
// would be such, but Home Assistant reproduces no state of theirs
// (unreproduced): a scene sets nothing on them.
var shownDomains = []string{"alarm_control_panel", "cover", "lock"}

// SceneEntryShown says whether the owner is shown the state a scene sets on
// the member: its entry in the scene editor's file is then read even where
// it does not decide the scene (SceneEntryDecides).
func SceneEntryShown(id string) bool {
	domain, _, _ := strings.Cut(id, ".")
	return slices.Contains(shownDomains, domain)
}

// State is what a scene sets on an entity of shownDomains.
type State struct {
	// Entity is the lock, the cover or the panel.
	Entity string
	// State is the state as written, one the domain's reproduce calls a
	// service for.
	State string
	// Position and Tilt are the numbers a cover's entry sets beside it, as
	// written; empty where it sets none.
	Position, Tilt string
}

// shownState is what an entry sets on an entity of shownDomains, nil for
// another domain and for a state Core does not reproduce: it logs it and
// sets nothing, a position beside it included
// (components/cover/reproduce_state.py:172-174, components/lock/
// reproduce_state.py:41-45 @cdb49efc161).
func shownState(id, domain, state string, attrs map[string]json.RawMessage) *State {
	if !slices.Contains(shownDomains, domain) || reproduceTable[domain].states[state] == nil {
		return nil
	}
	out := &State{Entity: id, State: state}
	if domain == "cover" {
		number := func(key string) string {
			if raw := attrs[key]; isNumber(kind(raw)) {
				return string(raw)
			}
			return ""
		}
		out.Position, out.Tilt = number("current_position"), number("current_tilt_position")
	}
	return out
}

// knownKey refuses at place a service no tool calls, or a key of its data
// no tool sends; what names the state or the attribute Core calls it for.
func knownKey(place, service, key, what string) *Refusal {
	keys, known := knownServices[service]
	if !known {
		return &Refusal{Place: place, Reason: "no tool of ha-airlock calls " + service + ", which Home Assistant calls for " + what}
	}
	if _, ok := keys[key]; !ok {
		return &Refusal{Place: place, Reason: "no tool of ha-airlock sends " + key + " with " + service + ", which Home Assistant does for " + what}
	}
	return nil
}

// optionList reads a dropdown's options: a list of text, not empty, as
// Core's set_options takes it (components/input_select/services.py:63-71
// @4bd327bcfb7); a list of anything else is refused, not coerced, as
// cv.string would coerce a number.
func optionList(place string, raw json.RawMessage) ([]string, *Refusal) {
	var list []string
	if kind(raw) != '[' || json.Unmarshal(raw, &list) != nil || len(list) == 0 {
		return nil, &Refusal{Place: place, Reason: "the options are a list of text, as the helper holds them"}
	}
	return list, nil
}

// sceneStateText is the state Core reads from an entry: a boolean is on or
// off (components/homeassistant/scene.py:59-62 @78677c03648). ok is false
// for a value that is not a string or a boolean, which sceneState refuses.
func sceneStateText(raw json.RawMessage) (string, bool) {
	switch kind(raw) {
	case 't':
		return "on", true
	case 'f':
		return "off", true
	case '"':
		var s string
		if json.Unmarshal(raw, &s) != nil {
			return "", false
		}
		return s, true
	}
	return "", false
}

// SceneEntryDecides says whether a scene's member must be decided by its
// entry in the scene editor's file, which a run then reads (ADR 0032,
// T19): its domain's reproduce can reach a service no tool calls, a key
// no tool sends, or what the gate answers (a source, options, a state the
// entity's options decide), or a state Core passes on in a form the tool
// cannot send (input_number's "nan", which Core's float() takes and its
// range check, components/input_number/services.py:36-37, lets through),
// or its domain's reproduce was not read. A member of another domain
// reaches only the tools' services, whatever its entry holds, and is
// decided by the rules over the entity alone; a value of it the tool
// would refuse, out of range or of another type, Core's schema refuses.
func SceneEntryDecides(id string) bool {
	domain, _, _ := strings.Cut(id, ".")
	if slices.Contains(indirect, domain) {
		return true
	}
	row, ok := reproduceTable[domain]
	if !ok {
		return !slices.Contains(unreproduced, domain)
	}
	for _, services := range row.states {
		for _, service := range services {
			if _, known := knownServices[service]; !known {
				return true
			}
		}
	}
	if v := row.value; v != nil && (v.decimal || v.digits || v.moment || knownKey("", v.service, v.key, "") != nil) {
		return true
	}
	for _, a := range row.attributes {
		if a.answered || a.unbounded || knownKey("", a.service, a.key, "") != nil || knownServices[a.service][a.key] == sourceValue {
			return true
		}
		for _, service := range a.instead {
			if _, known := knownServices[service]; !known {
				return true
			}
		}
	}
	return false
}

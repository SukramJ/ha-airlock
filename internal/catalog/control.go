// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/phrase"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// Action is what one call of a tool above R0 would do, stated by the server
// from the checked arguments. It is what the owner is shown when a call
// waits for approval; nothing in it is text the client chose freely.
type Action struct {
	// Sentence states it, from the tool's own words and from identifiers
	// and values of a checked shape (ADR 0009). It is rendered when it is
	// shown.
	Sentence phrase.Sentence
	// Entities are the entities the call acts on. The gate runs the call
	// only if they are exactly the subjects the owner's rules decided.
	Entities []string
}

// fieldKind is the kind of value a control tool takes beside the entity
// (ADR 0009).
type fieldKind int

const (
	// number is a plain JSON decimal: an optional sign, at most nine
	// digits before the point and six after it, no exponent. It is sent to
	// Core with the digits the client wrote and shown with them, so that
	// 21.5 and 21.50 are different calls and different approvals. A range
	// that is the entity's own, such as an input_number's, is Core's to
	// refuse (components/input_number/services.py:37-41 @640ddbbc619).
	number fieldKind = iota + 1
	// option is text of a closed shape (optionShape), sent as written and
	// shown in quotation marks.
	option
	// percent is a whole number from 0 to 100, written with plain digits:
	// how far a cover or a valve is open. Core coerces the position to an
	// integer before it checks the range (components/cover/services.py:35-45
	// @640ddbbc619; probatio 0.13.0 validators/coerce.py:80), so 40.5 would
	// be shown as one value and set as another; the tool takes digits only.
	percent
	// temperature is a number in the instance's temperature unit, which
	// Core reads it in (components/climate/services.py:140-144
	// @640ddbbc619): the tool Reads the unit, and the sentence says it.
	temperature
	// choice is one of Core's climate modes (phrase.Modes;
	// components/climate/const.py:24-47 @640ddbbc619), sent as Core names it
	// and said in the server's words.
	choice
	// volume is a whole number from 0 to 100, written with plain digits:
	// the percent of a media player's full volume. Core takes the volume
	// as a number from 0 to 1 (components/media_player/services.py:168-182,
	// helpers/config_validation.py:179 @7cabde12812); the tool sends the
	// percent as that number's exact decimal, 40 as 0.4, and says it as the
	// percent the client wrote, so that what is shown and what is set are
	// one value (ADR 0025, decision 2).
	volume
	// source is an option, as text of the closed shape, that the media
	// player's source list holds as the gate read it for the call
	// (Facts.Sources): Core passes a source on unchecked
	// (components/media_player/entity.py:498-504 @7cabde12812), so a
	// source the list does not hold is refused before Core (ADR 0025,
	// decision 3).
	source
	// direction is one of a fan's two directions (phrase.Directions;
	// components/fan/const.py:23-24 @4bd327bcfb7), sent as Core names it
	// and said in the server's words. Core takes any text
	// (components/fan/services.py:64-69) and hands it to the integration
	// unchecked (components/fan/entity.py:138-144); the tool takes the two
	// Core's constants name, so that no text reaches the integration that
	// the sentence cannot say (ADR 0032). An integration may state another
	// (an MQTT fan states any payload, components/mqtt/fan.py:426-432):
	// its direction no tool and no script sets.
	direction
	// boolean is a JSON true or false, sent as written. Core's cv.boolean
	// would also take "on", 1 and the like
	// (components/fan/services.py:58-63, helpers/config_validation.py:213-226
	// @4bd327bcfb7); the tool takes the
	// one spelling, so that one meaning has one approval.
	boolean
)

// field is the one value a control tool takes beside the entity. The
// constructor derives from it the input schema, the check, the service
// data and the sentence, so that no value is accepted that is not shown,
// and none is shown that is not sent.
type field struct {
	// name is the key of the argument and of the service data: Core's
	// own name for the field.
	name string
	// key is the key of the service data where it is not name: the
	// volume is given in percent and sent as Core's volume_level.
	key  string
	kind fieldKind
	// about says in the schema what the value is.
	about string
}

var (
	plainDecimal = regexp.MustCompile(`^-?(0|[1-9]\d{0,8})(\.\d{1,6})?$`)
	plainPercent = regexp.MustCompile(`^(0|[1-9]\d?|100)$`)
	// reservedFields are no control tool's field. The first are the keys
	// by which Core finds the entities a service acts on, in the target or
	// in the service data (helpers/config_validation.py:1384-1403,
	// core.py:2995-2996 @640ddbbc619): the entity is the client's one
	// choice. code is a lock's or an alarm panel's code: Core adds the
	// default code the owner stored with the entity where none is given
	// (components/lock/entity.py:63-83,
	// components/alarm_control_panel/entity.py:63-75 @7cabde12812), and a
	// code the client gave would be in the model's context, the approval
	// and the audit log (ADR 0024, decision 3).
	reservedFields = map[string]bool{
		"entity_id": true, "device_id": true, "area_id": true, "floor_id": true, "label_id": true, "exclude": true,
		"code": true,
	}
)

// optionMaxRunes is the longest option: Core keeps no state longer than
// 255 characters (homeassistant/const.py:61 @640ddbbc619), and an option is
// the state it selects.
const optionMaxRunes = 255

// optionSymbols are the characters beyond letters, digits and marks that
// an option may hold: ASCII punctuation and symbols without the quotation
// mark, the backslash and the backtick, and a few common signs. Nothing
// else is admitted, so that no character can look like the sentence's
// closing quotation mark, and none is invisible.
const optionSymbols = " !#$%&'()*+,-./:;<=>?@[]^_{|}~\u00b0\u20ac\u00a3\u00a5\u00a7\u00b7\u2013\u2014\u2026"

// invisibleLetters are letters that show nothing: the Hangul fillers.
const invisibleLetters = "\u115f\u1160\u3164\uffa0"

// optionShape reports whether text is an option the server may show: one
// to optionMaxRunes characters of an allow-list — letters, digits, marks
// after a letter or a digit, and optionSymbols — with no space at either
// end and no two spaces in a row. The sentence's quotation marks enclose
// it whole, and what it shows is all it holds.
func optionShape(text string) bool {
	if !utf8.ValidString(text) || text == "" || utf8.RuneCountInString(text) > optionMaxRunes ||
		strings.TrimSpace(text) != text || strings.Contains(text, "  ") {
		return false
	}
	based := false
	for _, r := range text {
		switch {
		case unicode.IsLetter(r) && !strings.ContainsRune(invisibleLetters, r), unicode.IsDigit(r):
			based = true
		case unicode.IsMark(r) && based && r != '\u034f':
		case strings.ContainsRune(optionSymbols, r):
			based = false
		default:
			return false
		}
	}
	return true
}

// read checks the raw argument and returns what is sent and what is shown.
func (f *field) read(raw json.RawMessage) (json.RawMessage, phrase.Value, error) {
	switch f.kind {
	case number, temperature:
		if !plainDecimal.Match(raw) {
			return nil, phrase.Value{}, fmt.Errorf("%s must be a plain decimal such as 21.5: no exponent, at most 9 digits before the point and 6 after it", f.name)
		}
		kind := phrase.Number
		if f.kind == temperature {
			kind = phrase.Temperature
		}
		return raw, phrase.Value{Kind: kind, Text: string(raw)}, nil
	case choice:
		var text string
		if json.Unmarshal(raw, &text) != nil || !slices.Contains(phrase.Modes(), text) {
			return nil, phrase.Value{}, fmt.Errorf("%s must be one of %s", f.name, strings.Join(phrase.Modes(), ", "))
		}
		sent, err := json.Marshal(text)
		if err != nil {
			return nil, phrase.Value{}, fmt.Errorf("encode %s: %w", f.name, err)
		}
		return sent, phrase.Value{Kind: phrase.Mode, Text: text}, nil
	case direction:
		var text string
		if json.Unmarshal(raw, &text) != nil || !slices.Contains(phrase.Directions(), text) {
			return nil, phrase.Value{}, fmt.Errorf("%s must be one of %s", f.name, strings.Join(phrase.Directions(), ", "))
		}
		sent, err := json.Marshal(text)
		if err != nil {
			return nil, phrase.Value{}, fmt.Errorf("encode %s: %w", f.name, err)
		}
		return sent, phrase.Value{Kind: phrase.Direction, Text: text}, nil
	case boolean:
		if text := string(raw); text != "true" && text != "false" {
			return nil, phrase.Value{}, fmt.Errorf("%s must be true or false", f.name)
		}
		return raw, phrase.Value{Kind: phrase.OnOff, Text: string(raw)}, nil
	case percent:
		if !plainPercent.Match(raw) {
			return nil, phrase.Value{}, fmt.Errorf("%s must be a whole number from 0 to 100, written with digits only", f.name)
		}
		return raw, phrase.Value{Kind: phrase.Percent, Text: string(raw)}, nil
	case volume:
		if !plainPercent.Match(raw) {
			return nil, phrase.Value{}, fmt.Errorf("%s must be a whole number from 0 to 100, written with digits only", f.name)
		}
		return json.RawMessage(fraction(string(raw))), phrase.Value{Kind: phrase.Percent, Text: string(raw)}, nil
	case option, source:
		var text string
		if json.Unmarshal(raw, &text) != nil || !optionShape(text) {
			return nil, phrase.Value{}, fmt.Errorf("%s must be 1 to %d letters, digits and common punctuation, without quotation marks or a space at either end", f.name, optionMaxRunes)
		}
		sent, err := json.Marshal(text)
		if err != nil {
			return nil, phrase.Value{}, fmt.Errorf("encode %s: %w", f.name, err)
		}
		return sent, phrase.Value{Kind: phrase.Option, Text: text}, nil
	}
	return nil, phrase.Value{}, fmt.Errorf("%s has no kind", f.name)
}

// fraction writes a whole percent, plain digits from 0 to 100, as the
// exact decimal of its hundredth: 40 is 0.4, 5 is 0.05, 100 is 1. The
// digits are moved, never computed in floating point, so that the
// decimal Core reads is the one the percent names.
func fraction(percent string) string {
	switch {
	case percent == "100":
		return "1"
	case percent == "0":
		return "0"
	case len(percent) == 1:
		return "0.0" + percent
	}
	return "0." + strings.TrimSuffix(percent, "0")
}

// reads is the fact the gate reads for a tool with the field: the unit a
// temperature is said in, the list a source is checked against.
func (f *field) reads() Fact {
	switch {
	case f == nil:
		return 0
	case f.kind == temperature:
		return TemperatureUnit
	case f.kind == source:
		return SourceList
	}
	return 0
}

// dataKey is the key the value is sent under.
func (f *field) dataKey() string {
	if f.key != "" {
		return f.key
	}
	return f.name
}

// schema is the field's property in the input schema.
func (f *field) schema() map[string]any { //nolint:revive // a JSON Schema fragment: any is the encoding/json contract
	switch f.kind {
	case number, temperature:
		return map[string]any{"type": "number", "description": f.about + " A plain decimal such as 21.5: no exponent, at most 9 digits before the point and 6 after it."}
	case choice:
		return map[string]any{"type": "string", "enum": phrase.Modes(), "description": f.about}
	case direction:
		return map[string]any{"type": "string", "enum": phrase.Directions(), "description": f.about}
	case boolean:
		return map[string]any{"type": "boolean", "description": f.about}
	case percent, volume:
		return map[string]any{"type": "integer", "minimum": 0, "maximum": 100, "description": f.about + " A whole number from 0 to 100, written with digits only."}
	case option, source:
		return map[string]any{"type": "string", "minLength": 1, "maxLength": optionMaxRunes, "description": f.about +
			" Letters, digits and common punctuation, without quotation marks or a space at either end."}
	}
	return nil
}

// called is what a control tool's check found in the arguments.
type called struct {
	entity string
	// data is the service data: the field's value as it is sent, or
	// nothing for a tool without a field.
	data  map[string]json.RawMessage
	value phrase.Value
	// listed says the value must be one of the entity's sources.
	listed bool
}

// action states what the checked call does, its value said with the
// facts the gate read for it.
func (c called) action(form phrase.Form, facts Facts) (Action, error) {
	if c.listed && !slices.Contains(facts.Sources, c.value.Text) {
		// The list is not named back: what the entity holds is for the
		// class read, which a rule that allows control does not grant.
		return Action{}, fmt.Errorf("the source is not one %s lists", c.entity)
	}
	if c.value.Kind == phrase.Temperature {
		// No temperature is stated without the unit Core reads it in; the
		// gate read it for this call.
		if facts.TemperatureUnit.String() == "" {
			return Action{}, errors.New("the temperature unit of Home Assistant was not read")
		}
		c.value.Unit = facts.TemperatureUnit
	}
	if c.value.Kind != 0 && c.value.In(phrase.English) == "" {
		return Action{}, fmt.Errorf("the value of %s cannot be stated", c.entity)
	}
	return Action{Sentence: phrase.Sentence{Form: form, Object: c.entity, Value: c.value}, Entities: []string{c.entity}}, nil
}

// decodeObject reads args as one JSON object and refuses a key that occurs
// twice: a decoder takes the last of two, and what the audit log shows
// would then hold a value the call did not use.
func decodeObject(args json.RawMessage) (map[string]json.RawMessage, error) {
	dec := json.NewDecoder(bytes.NewReader(args))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil, errors.New("invalid arguments: not a JSON object")
	}
	out := map[string]json.RawMessage{}
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return nil, fmt.Errorf("invalid arguments: %w", err)
		}
		key, _ := t.(string)
		if _, twice := out[key]; twice {
			return nil, fmt.Errorf("invalid arguments: %q occurs twice", key)
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, fmt.Errorf("invalid arguments: %w", err)
		}
		out[key] = raw
	}
	if _, err := dec.Token(); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("invalid arguments: more than one JSON value")
	}
	return out, nil
}

// The features a lock's or an alarm panel's service requires, as Core
// declares them: LockEntityFeature.OPEN (components/lock/const.py:39-42,
// services.py:30) and AlarmControlPanelEntityFeature's arm modes
// (components/alarm_control_panel/const.py:52-60, services.py:37-55
// @7cabde12812). Locking, unlocking and disarming require none.
const (
	lockOpen    = 1
	armHome     = 1
	armAway     = 2
	armNight    = 4
	armVacation = 32
)

// requiring declares that the tool's service runs only on an entity that
// states the feature: the gate reads the entity's features and refuses a
// call whose entity lacks it before the owner is asked (ADR 0028). Each
// such tool always waits for the owner, who would otherwise approve a
// call Core refuses.
func requiring(t Tool, feature int) Tool {
	t.Reads, t.Requires = Features, feature
	t.Description += " Home Assistant runs it only on an entity that states the feature it needs; a call on one that does not is refused before the owner is asked."
	return t
}

// entityService declares one tool that calls one fixed service of one fixed
// domain on one entity of that domain. Domain and service are constants of
// the declaration: the client chooses the entity and nothing else.
func entityService(domain, service, title string, form phrase.Form) Tool {
	return controlTool(domain, service, title, form, nil, nil)
}

// fixedService declares one tool that calls one fixed service of one fixed
// domain on one entity of that domain with data the server fixes: the
// client chooses the entity and nothing else.
func fixedService(domain, service, title string, form phrase.Form, fixed map[string]json.RawMessage) Tool {
	return controlTool(domain, service, title, form, nil, fixed)
}

// valueService declares one tool that calls one fixed service of one fixed
// domain on one entity of that domain with one value: the client chooses
// the entity and the value, of the field's kind and nothing else.
func valueService(domain, service, title string, form phrase.Form, f field) Tool {
	return controlTool(domain, service, title, form, &f, nil)
}

func controlTool(domain, service, title string, form phrase.Form, f *field, fixed map[string]json.RawMessage) Tool {
	check := func(args json.RawMessage) (called, error) {
		if f != nil && (reservedFields[f.name] || reservedFields[f.dataKey()]) {
			return called{}, fmt.Errorf("the tool declares the field %s, which no control tool may take", f.name)
		}
		in, err := decodeObject(args)
		if err != nil {
			return called{}, err
		}
		var c called
		if json.Unmarshal(in["entity_id"], &c.entity) != nil || !entityIDShape.MatchString(c.entity) || !strings.HasPrefix(c.entity, domain+".") {
			return called{}, fmt.Errorf("entity_id must be an entity of the domain %s, such as %s.example", domain, domain)
		}
		for key := range in {
			if key != "entity_id" && (f == nil || key != f.name) {
				return called{}, fmt.Errorf("invalid arguments: unknown field %q", key)
			}
		}
		if f == nil {
			c.data = fixed
			return c, nil
		}
		raw, ok := in[f.name]
		if !ok {
			return called{}, fmt.Errorf("invalid arguments: %s is missing", f.name)
		}
		sent, value, err := f.read(raw)
		if err != nil {
			return called{}, err
		}
		c.data, c.value, c.listed = map[string]json.RawMessage{f.dataKey(): sent}, value, f.kind == source
		return c, nil
	}
	properties := map[string]any{ //nolint:revive // a JSON Schema: any is the encoding/json contract
		"entity_id": map[string]any{"type": "string", "pattern": "^" + domain + `\.[a-z0-9_]{1,128}$`, "description": "The entity, for example " + domain + ".example."},
	}
	required := []string{"entity_id"}
	what := ""
	if f != nil {
		properties[f.name] = f.schema()
		required = append(required, f.name)
		what = " with the " + f.name + " the client gives"
	}
	schema, err := json.MarshalIndent(map[string]any{"type": "object", "properties": properties, "required": required, "additionalProperties": false}, "", "  ")
	if err != nil {
		schema = nil
	}
	return Tool{
		Name:  domain + "_" + service,
		Title: title,
		Description: fmt.Sprintf("Calls the service %s.%s on one entity of the domain %s%s. The owner's rules decide "+
			"whether it may be controlled. Depending on them the call waits for the owner's approval: it then "+
			"returns without having run, and runs when it is repeated with the same arguments after the approval.",
			domain, service, domain, what),
		Tier:  R1,
		Class: rules.Control,
		Subjects: Subjects{Source: SourceNamed, Of: rules.TargetEntity, Named: func(args json.RawMessage) ([]string, error) {
			c, err := check(args)
			if err != nil {
				return nil, err
			}
			return []string{c.entity}, nil
		}},
		Endpoints:   []Endpoint{Service(domain, service)},
		InputSchema: schema,
		Reads:       f.reads(),
		Act: func(args json.RawMessage, facts Facts) (Action, error) {
			c, err := check(args)
			if err != nil {
				return Action{}, err
			}
			return c.action(form, facts)
		},
		Handler: func(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
			c, err := check(args)
			if err != nil {
				return nil, err
			}
			params := struct {
				Domain      string                     `json:"domain"`
				Service     string                     `json:"service"`
				Target      map[string][]string        `json:"target"`
				ServiceData map[string]json.RawMessage `json:"service_data,omitempty"`
			}{Domain: domain, Service: service, Target: map[string][]string{"entity_id": {c.entity}}, ServiceData: c.data}
			var answer json.RawMessage
			if err := core.Call(ctx, "call_service", params, &answer); err != nil {
				// Core's refusal names what the entity holds: an
				// input_select's options, an input_number's range
				// (components/input_select/entity.py:82-91,
				// components/input_number/services.py:37-41 @640ddbbc619).
				// That is for the class read, which a rule that allows
				// control does not grant; the client is told the code.
				var refused *hacore.CommandError
				if errors.As(err, &refused) {
					return nil, fmt.Errorf("call_service %s.%s: Home Assistant refused the call (%s)", domain, service, refused.Code)
				}
				return nil, fmt.Errorf("call_service %s.%s: %w", domain, service, err)
			}
			return json.Marshal(struct {
				Called   string                     `json:"called"`
				EntityID string                     `json:"entity_id"`
				Data     map[string]json.RawMessage `json:"service_data,omitempty"`
			}{Called: domain + "." + service, EntityID: c.entity, Data: c.data})
		},
	}
}

// controlTools are the tools of tier R1: one per service, each kind of
// entity under its own record (ADR 0005 for the switches, ADR 0009 for
// the helpers' values, ADR 0010 for covers and valves, ADR 0011 for
// climate, fan and humidifier, ADR 0024 for locks and alarm panels, ADR
// 0025 for media players).
func controlTools() []Tool {
	return []Tool{
		entityService("light", "turn_on", "Turn a light on", phrase.TurnOn),
		entityService("light", "turn_off", "Turn a light off", phrase.TurnOff),
		entityService("switch", "turn_on", "Turn a switch on", phrase.TurnOn),
		entityService("switch", "turn_off", "Turn a switch off", phrase.TurnOff),
		entityService("input_boolean", "turn_on", "Turn a toggle helper on", phrase.TurnOn),
		entityService("input_boolean", "turn_off", "Turn a toggle helper off", phrase.TurnOff),
		// The services and their fields: components/input_number/services.py:36-41,
		// :61-65, components/input_select/services.py:53-57,
		// components/input_button/services.py:35-37, components/counter/services.py:14-20
		// @640ddbbc619.
		valueService("input_number", "set_value", "Set a number helper", phrase.SetTo,
			field{name: "value", kind: number, about: "The number to set. Home Assistant refuses one outside the helper's range."}),
		valueService("input_select", "select_option", "Select an option of a dropdown helper", phrase.SetTo,
			field{name: "option", kind: option, about: "The option to select, as the helper lists it. Home Assistant refuses one it does not list."}),
		entityService("input_button", "press", "Press a button helper", phrase.Press),
		entityService("counter", "increment", "Increase a counter", phrase.Increment),
		entityService("counter", "decrement", "Decrease a counter", phrase.Decrement),
		entityService("counter", "reset", "Reset a counter", phrase.Reset),
		// The services and their fields: components/cover/services.py:21-49,
		// components/valve/services.py:20-47 @640ddbbc619 (ADR 0010).
		entityService("cover", "open_cover", "Open a cover", phrase.Open),
		entityService("cover", "close_cover", "Close a cover", phrase.Close),
		entityService("cover", "stop_cover", "Stop a cover", phrase.Stop),
		valueService("cover", "set_cover_position", "Set how far a cover is open", phrase.SetOpen,
			field{name: "position", kind: percent, about: "How far the cover is to be open: 0 is closed, 100 fully open. Home Assistant refuses it for a cover that cannot be set to a position."}),
		entityService("valve", "open_valve", "Open a valve", phrase.Open),
		entityService("valve", "close_valve", "Close a valve", phrase.Close),
		entityService("valve", "stop_valve", "Stop a valve", phrase.Stop),
		valueService("valve", "set_valve_position", "Set how far a valve is open", phrase.SetOpen,
			field{name: "position", kind: percent, about: "How far the valve is to be open: 0 is closed, 100 fully open. Home Assistant refuses it for a valve that cannot be set to a position."}),
		// The services and their fields: components/climate/services.py:35-57,
		// :188-235, components/fan/services.py:18-31, :70-79,
		// components/humidifier/services.py:58-81 @640ddbbc619 (ADR 0011).
		// Core coerces humidity and percentage to an integer, so both take
		// digits only; set_temperature takes the one temperature, never the
		// pair or a mode beside it.
		entityService("climate", "turn_on", "Turn a climate device on", phrase.TurnOn),
		entityService("climate", "turn_off", "Turn a climate device off", phrase.TurnOff),
		valueService("climate", "set_temperature", "Set the target temperature of a climate device", phrase.SetTemperature,
			field{name: "temperature", kind: temperature, about: "The target temperature, in the unit of Home Assistant's unit system, which the owner is shown. Home Assistant refuses one for a device without a single target temperature, and sets one beyond the device's range to its limit or refuses it."}),
		valueService("climate", "set_hvac_mode", "Set the mode of a climate device", phrase.SetMode,
			field{name: "hvac_mode", kind: choice, about: "The mode, as Home Assistant names it. Home Assistant refuses a mode the device does not have."}),
		valueService("climate", "set_humidity", "Set the target humidity of a climate device", phrase.SetHumidity,
			field{name: "humidity", kind: percent, about: "The target humidity in percent. Home Assistant refuses one outside the device's range."}),
		entityService("fan", "turn_on", "Turn a fan on", phrase.TurnOn),
		entityService("fan", "turn_off", "Turn a fan off", phrase.TurnOff),
		valueService("fan", "set_percentage", "Set the speed of a fan", phrase.SetSpeed,
			field{name: "percentage", kind: percent, about: "The speed in percent of the fan's highest; 0 turns the fan off."}),
		entityService("humidifier", "turn_on", "Turn a humidifier on", phrase.TurnOn),
		entityService("humidifier", "turn_off", "Turn a humidifier off", phrase.TurnOff),
		valueService("humidifier", "set_humidity", "Set the target humidity of a humidifier", phrase.SetHumidity,
			field{name: "humidity", kind: percent, about: "The target humidity in percent. Home Assistant refuses one outside the humidifier's range."}),
		// The settings a scene of these devices holds beside their state,
		// so that it runs by the rules (ADR 0032). The services and their
		// fields: components/climate/services.py:215-220, :236-253,
		// components/fan/services.py:58-69, :80-85,
		// components/humidifier/services.py:67-72,
		// components/cover/services.py:58-70, :79-88 @4bd327bcfb7. Each needs its
		// feature, which Core checks. Core refuses a climate device's
		// preset, fan, swing and horizontal swing mode and a fan's preset
		// the entity does not list (components/climate/entity.py:446-466,
		// called at :487-490, :515-518, :529-536, :549-552,
		// components/fan/entity.py:114-136); a humidifier's mode
		// it hands to the integration unchecked
		// (components/humidifier/entity.py:162-164), as an input_select's
		// option it checks. A mode is text of the closed shape every
		// option has, shown as it is sent; the list it is one of is the
		// entity's, read by the class read only. No toggle: the sentence
		// could not say the result (ADR 0010, decision 2).
		valueService("climate", "set_preset_mode", "Set the preset of a climate device", phrase.SetPreset,
			field{name: "preset_mode", kind: option, about: "The preset, as the device lists it. Home Assistant refuses one it does not list."}),
		valueService("climate", "set_fan_mode", "Set the fan mode of a climate device", phrase.SetFanMode,
			field{name: "fan_mode", kind: option, about: "The fan mode, as the device lists it. Home Assistant refuses one it does not list."}),
		valueService("climate", "set_swing_mode", "Set the swing mode of a climate device", phrase.SetSwingMode,
			field{name: "swing_mode", kind: option, about: "The swing mode, as the device lists it. Home Assistant refuses one it does not list."}),
		valueService("climate", "set_swing_horizontal_mode", "Set the horizontal swing mode of a climate device", phrase.SetSwingHorizontalMode,
			field{name: "swing_horizontal_mode", kind: option, about: "The horizontal swing mode, as the device lists it. Home Assistant refuses one it does not list."}),
		valueService("fan", "set_preset_mode", "Set the preset of a fan", phrase.SetPreset,
			field{name: "preset_mode", kind: option, about: "The preset, as the fan lists it. Home Assistant refuses one it does not list."}),
		valueService("fan", "set_direction", "Set the direction of a fan", phrase.SetDirection,
			field{name: "direction", kind: direction, about: "The direction the fan turns in."}),
		valueService("fan", "oscillate", "Make a fan oscillate or stop it", phrase.Oscillate,
			field{name: "oscillating", kind: boolean, about: "Whether the fan is to oscillate."}),
		valueService("humidifier", "set_mode", "Set the mode of a humidifier", phrase.SetMode,
			field{name: "mode", kind: option, about: "The mode, as the humidifier lists it. Home Assistant hands it to the integration, which answers one it does not have."}),
		entityService("cover", "open_cover_tilt", "Tilt a cover open", phrase.OpenTilt),
		entityService("cover", "close_cover_tilt", "Tilt a cover closed", phrase.CloseTilt),
		valueService("cover", "set_cover_tilt_position", "Set how far a cover's tilt is open", phrase.SetTiltOpen,
			field{name: "tilt_position", kind: percent, about: "How far the cover's tilt is to be open: 0 is closed, 100 fully open. Home Assistant refuses it for a cover that cannot set its tilt to a position."}),
		// The services: components/lock/services.py:9-31,
		// components/alarm_control_panel/services.py:18-56 @7cabde12812
		// (ADR 0024). Each takes an optional code, which no tool takes:
		// Core adds the default code stored with the entity, and refuses
		// a lock's call that does not meet its code_format and arming
		// that needs a code (components/lock/entity.py:70-80,
		// components/alarm_control_panel/entity.py:96-103); disarming
		// without one is the integration's to answer. Every lock and
		// panel is under the lock minimum (rules.Guarded): an approval for
		// every call, and none from the remote profile. alarm_trigger and
		// alarm_arm_custom_bypass are not offered.
		entityService("lock", "lock", "Lock a lock", phrase.Lock),
		entityService("lock", "unlock", "Unlock a lock", phrase.Unlock),
		requiring(entityService("lock", "open", "Unlatch a lock, which opens the door", phrase.Unlatch), lockOpen),
		entityService("alarm_control_panel", "alarm_disarm", "Disarm an alarm panel", phrase.Disarm),
		requiring(entityService("alarm_control_panel", "alarm_arm_home", "Arm an alarm panel for home", phrase.ArmHome), armHome),
		requiring(entityService("alarm_control_panel", "alarm_arm_away", "Arm an alarm panel for away", phrase.ArmAway), armAway),
		requiring(entityService("alarm_control_panel", "alarm_arm_night", "Arm an alarm panel for the night", phrase.ArmNight), armNight),
		requiring(entityService("alarm_control_panel", "alarm_arm_vacation", "Arm an alarm panel for vacation", phrase.ArmVacation), armVacation),
		// The services and their fields: components/media_player/services.py:96-161,
		// :168-182, :223-228 @7cabde12812 (ADR 0025). Each needs its
		// feature, which Core checks. No toggle and no volume step: the
		// sentence could not say the result (ADR 0010, decision 2).
		entityService("media_player", "turn_on", "Turn a media player on", phrase.TurnOn),
		entityService("media_player", "turn_off", "Turn a media player off", phrase.TurnOff),
		entityService("media_player", "media_play", "Play on a media player", phrase.Play),
		entityService("media_player", "media_pause", "Pause a media player", phrase.Pause),
		entityService("media_player", "media_stop", "Stop a media player", phrase.Stop),
		entityService("media_player", "media_next_track", "Skip a media player to the next track", phrase.NextTrack),
		entityService("media_player", "media_previous_track", "Return a media player to the previous track", phrase.PreviousTrack),
		valueService("media_player", "volume_set", "Set the volume of a media player", phrase.SetVolume,
			field{name: "volume", key: "volume_level", kind: volume, about: "The volume in percent of the player's full volume; it is sent to Home Assistant as its hundredth, 40 as 0.4."}),
		valueService("media_player", "select_source", "Select the source of a media player", phrase.SelectSource,
			field{name: "source", kind: source, about: "The source, exactly as the player's source list holds it. A source the list does not hold is refused."}),
	}
}

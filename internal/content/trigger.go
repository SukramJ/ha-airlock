// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package content

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
)

// Every Core line cited in this file is at cb180946f06; cv. is
// homeassistant/helpers/config_validation.py, the trigger platforms are
// under components/homeassistant/triggers/ unless named otherwise.

// triggerKeys are the keys every trigger takes beside its platform
// (cv.:1958-1967): alias, id and note as text, enabled as a boolean.
// variables is Core's too, and refused (refusedTriggerKeys).
var triggerKeys = []string{"alias", "note", "id", "enabled"}

// refusedTriggerKeys are keys Core takes in a trigger that the check
// refuses on every platform, with the reason.
var refusedTriggerKeys = map[string]string{
	"variables": "variables feed templates only, and templates are not accepted",
	// The legacy sun and zone triggers take their fields under options
	// as well (components/sun/trigger.py:589-598,
	// components/zone/trigger.py:104-113); the check reads them at the
	// top, as the frontend writes them.
	"options": "the check reads a trigger's fields at its top, not under options",
	"target":  "a trigger's target is not read; its entities are given in entity_id",
}

// triggerPlatforms are the platforms the check reads: the old-style
// triggers whose every field is known (ADR 0008, Triggers).
var triggerPlatforms = []string{"state", "numeric_state", "time", "time_pattern", "sun", "zone", "homeassistant"}

// refusedPlatforms are platforms the check refuses with a reason of their
// own; every other is refused by the default branch of triggerOf.
var refusedPlatforms = map[string]string{
	"webhook":                 "a webhook trigger fires for whoever knows its id",
	"event":                   "an event trigger fires for whatever fires the event elsewhere",
	"mqtt":                    "an MQTT trigger fires for whatever publishes on its topic",
	"conversation":            "a conversation trigger answers sentences the check does not read",
	"tag":                     "a tag trigger fires for whoever scans the tag",
	"device":                  "a device trigger runs the integration's code with no entity to decide",
	"template":                "a template trigger is not accepted",
	"calendar":                "a calendar trigger fires on events the check does not read",
	"geo_location":            "a geo_location trigger reads sources the check does not know",
	"persistent_notification": "a persistent_notification trigger fires on texts the check does not read",
}

// triggers reads a list of triggers (cv.:2012). Core also takes a single
// trigger for a list (cv.:317-338); the check takes a JSON list only. An
// item is a trigger, or an object whose only key is triggers holding a list
// of triggers, one level deep (cv.:1984-2002).
func (c *scriptCheck) triggers(place string, raw json.RawMessage) *Refusal {
	return c.triggerList(place, raw, false)
}

func (c *scriptCheck) triggerList(place string, raw json.RawMessage, nested bool) *Refusal {
	items, r := list(place, raw)
	if r != nil {
		return r
	}
	for i, item := range items {
		at := index(place, i)
		fields, err := object(item)
		if err != nil {
			return &Refusal{Place: at, Reason: "a trigger is a JSON object"}
		}
		if sub, ok := fields["triggers"]; ok {
			if nested {
				return &Refusal{Place: scriptChild(at, "triggers"), Reason: "a list of triggers inside a list of triggers is one level deep"}
			}
			if len(fields) != 1 {
				return &Refusal{Place: at, Reason: "a list of triggers is an object of triggers alone"}
			}
			if r := c.triggerList(scriptChild(at, "triggers"), sub, true); r != nil {
				return r
			}
			continue
		}
		if r := c.trigger(at, fields); r != nil {
			return r
		}
	}
	return nil
}

// trigger reads one trigger: its platform under trigger or platform, never
// both (cv.:1932-1955), and the keys of that platform.
func (c *scriptCheck) trigger(place string, fields map[string]json.RawMessage) *Refusal {
	key := "trigger"
	if _, ok := fields["platform"]; ok {
		if _, both := fields["trigger"]; both {
			return &Refusal{Place: place, Reason: "a trigger names its platform under trigger or platform, not both"}
		}
		key = "platform"
	} else if _, ok := fields["trigger"]; !ok {
		return &Refusal{Place: place, Reason: "a trigger names its platform under trigger"}
	}
	at := scriptChild(place, key)
	platform, r := text(at, fields[key])
	if r != nil {
		return r
	}
	for _, name := range sortedKeys(fields) {
		if reason, ok := refusedTriggerKeys[name]; ok {
			return &Refusal{Place: scriptChild(place, name), Reason: reason}
		}
	}
	if raw, ok := fields["id"]; ok {
		if _, r := text(scriptChild(place, "id"), raw); r != nil {
			return r
		}
	}
	return c.triggerOf(place, at, key, platform, fields)
}

// triggerOf reads a trigger by its platform. The key up to the first dot
// names an integration (helpers/trigger/__init__.py:164-171, :477-501); a
// key with a dot is a new-style trigger whose schema the check does not
// read.
func (c *scriptCheck) triggerOf(place, at, key, platform string, fields map[string]json.RawMessage) *Refusal {
	own := func(keys ...string) *Refusal {
		return closed(place, fields, triggerKeys, append([]string{key}, keys...)...)
	}
	switch platform {
	case "state":
		if r := own("entity_id", "from", "not_from", "to", "not_to", "for", "attribute"); r != nil {
			return r
		}
		return c.stateTrigger(place, fields)
	case "numeric_state":
		if _, ok := fields["value_template"]; ok {
			return &Refusal{Place: scriptChild(place, "value_template"), Reason: "a template is not accepted"}
		}
		if r := own("entity_id", "above", "below", "for", "attribute"); r != nil {
			return r
		}
		return c.numericStateTrigger(place, fields)
	case "time":
		if r := own("at", "weekday"); r != nil {
			return r
		}
		return c.timeTrigger(place, fields)
	case "time_pattern":
		if r := own("hours", "minutes", "seconds"); r != nil {
			return r
		}
		return timePattern(place, fields)
	case "sun":
		if r := own("event", "offset"); r != nil {
			return r
		}
		return sunTrigger(place, fields)
	case "zone":
		if r := own("entity_id", "zone", "event"); r != nil {
			return r
		}
		return c.zoneTrigger(place, fields)
	case "homeassistant":
		if r := own("event"); r != nil {
			return r
		}
		if r := required(place, fields, "event"); r != nil {
			return r
		}
		return oneOf(scriptChild(place, "event"), fields["event"], []string{"start", "shutdown"})
	}
	if reason, ok := refusedPlatforms[platform]; ok {
		return &Refusal{Place: at, Reason: reason}
	}
	if strings.Contains(platform, ".") {
		return &Refusal{Place: at, Reason: "a trigger of the form integration.trigger is not read; ha-airlock reads " + strings.Join(triggerPlatforms, ", ")}
	}
	return &Refusal{Place: at, Reason: "ha-airlock does not read this trigger; it reads " + strings.Join(triggerPlatforms, ", ")}
}

// stateTrigger reads a state trigger (state.py:64-106). from and to are
// compared with the state as text (helpers/event.py:1758-1769): they name
// no entity, and a string of that form in them is refused by strayEntity.
func (c *scriptCheck) stateTrigger(place string, fields map[string]json.RawMessage) *Refusal {
	if r := required(place, fields, "entity_id"); r != nil {
		return r
	}
	if r := c.readEntities(scriptChild(place, "entity_id"), fields["entity_id"]); r != nil {
		return r
	}
	_, attribute := fields["attribute"]
	if attribute {
		if _, r := text(scriptChild(place, "attribute"), fields["attribute"]); r != nil {
			return r
		}
	}
	// Each pair is Exclusive in Core (state.py:76-87).
	for _, pair := range [][2]string{{"from", "not_from"}, {"to", "not_to"}} {
		if _, a := fields[pair[0]]; a {
			if _, b := fields[pair[1]]; b {
				return &Refusal{Place: scriptChild(place, pair[1]), Reason: pair[0] + " and " + pair[1] + " exclude each other"}
			}
		}
	}
	for _, key := range []string{"from", "not_from", "to", "not_to"} {
		if raw, ok := fields[key]; ok {
			if r := stateValue(scriptChild(place, key), raw, attribute); r != nil {
				return r
			}
		}
	}
	if raw, ok := fields["for"]; ok {
		return period(scriptChild(place, "for"), raw, false)
	}
	return nil
}

// stateValue is a state trigger's from or to: a string, a list of strings
// or null; with an attribute also a number or a boolean (state.py:76-87,
// :93-104).
func stateValue(place string, raw json.RawMessage, attribute bool) *Refusal {
	switch k := kind(raw); {
	case k == 'n':
		return nil
	case attribute && (isNumber(k) || k == 't' || k == 'f'):
		return nil
	case k == '[':
		items, r := list(place, raw)
		if r != nil {
			return r
		}
		for i, item := range items {
			if _, r := text(index(place, i), item); r != nil {
				return r
			}
		}
		return nil
	}
	if _, r := text(place, raw); r != nil {
		return &Refusal{Place: place, Reason: "a state is a string, a list of strings or null"}
	}
	return nil
}

// numericStateTrigger reads a numeric_state trigger without value_template
// (numeric_state.py:81-105).
func (c *scriptCheck) numericStateTrigger(place string, fields map[string]json.RawMessage) *Refusal {
	if r := required(place, fields, "entity_id"); r != nil {
		return r
	}
	if r := anyOf(place, fields, "above", "below"); r != nil {
		return r
	}
	if r := c.readEntities(scriptChild(place, "entity_id"), fields["entity_id"]); r != nil {
		return r
	}
	if raw, ok := fields["attribute"]; ok {
		if _, r := text(scriptChild(place, "attribute"), raw); r != nil {
			return r
		}
	}
	for _, key := range []string{"above", "below"} {
		raw, ok := fields[key]
		if !ok || isNumber(kind(raw)) {
			continue
		}
		if r := c.entityOf(scriptChild(place, key), raw, thresholdDomains); r != nil {
			return r
		}
	}
	if raw, ok := fields["for"]; ok {
		return period(scriptChild(place, "for"), raw, false)
	}
	return nil
}

// timeTriggerDomains are the domains whose state a time trigger takes as a
// time (time.py:44-54).
var timeTriggerDomains = []string{"input_datetime", "sensor"}

// timeTrigger reads a time trigger (time.py:44-91): at is one item or a
// list, each a time, an entity, or an object of an entity and an offset.
func (c *scriptCheck) timeTrigger(place string, fields map[string]json.RawMessage) *Refusal {
	if r := required(place, fields, "at"); r != nil {
		return r
	}
	items, places, r := oneOrList(scriptChild(place, "at"), fields["at"])
	if r != nil {
		return r
	}
	for i, item := range items {
		if r := c.timeAt(places[i], item); r != nil {
			return r
		}
	}
	if raw, ok := fields["weekday"]; ok {
		return stringsOf(scriptChild(place, "weekday"), raw, weekdays)
	}
	return nil
}

func (c *scriptCheck) timeAt(place string, raw json.RawMessage) *Refusal {
	if kind(raw) == '{' {
		fields, err := object(raw)
		if err != nil {
			return &Refusal{Place: place, Reason: "a time is an object of entity_id and offset"}
		}
		if r := closed(place, fields, nil, "entity_id", "offset"); r != nil {
			return r
		}
		if r := required(place, fields, "entity_id"); r != nil {
			return r
		}
		if r := c.entityOf(scriptChild(place, "entity_id"), fields["entity_id"], timeTriggerDomains); r != nil {
			return r
		}
		if raw, ok := fields["offset"]; ok {
			return period(scriptChild(place, "offset"), raw, true)
		}
		return nil
	}
	s, r := text(place, raw)
	if r != nil {
		return &Refusal{Place: place, Reason: "a time is HH:MM, HH:MM:SS, an entity id or an object of entity_id and offset"}
	}
	if entityID.MatchString(s) {
		return c.entityOf(place, raw, timeTriggerDomains)
	}
	if !timeOfDay.MatchString(s) {
		return &Refusal{Place: place, Reason: "a time is HH:MM or HH:MM:SS, or an entity id"}
	}
	return nil
}

// patternString is a time_pattern value written as a string: *, /n or
// digits (time_pattern.py:30-50).
var patternString = regexp.MustCompile(`^(\*|/?\d+)$`)

// timePattern reads a time_pattern trigger (time_pattern.py:53-63): one of
// hours, minutes and seconds at least, each an integer in its range, *, or
// /n with n from 1.
func timePattern(place string, fields map[string]json.RawMessage) *Refusal {
	if r := anyOf(place, fields, "hours", "minutes", "seconds"); r != nil {
		return r
	}
	for _, p := range []struct {
		key     string
		maximum int64
	}{{"hours", 23}, {"minutes", 59}, {"seconds", 59}} {
		raw, ok := fields[p.key]
		if !ok {
			continue
		}
		if r := patternValue(scriptChild(place, p.key), raw, p.maximum); r != nil {
			return r
		}
	}
	return nil
}

func patternValue(place string, raw json.RawMessage, maximum int64) *Refusal {
	refusal := &Refusal{Place: place, Reason: "a time pattern is a whole number from 0 to " + strconv.FormatInt(maximum, 10) + ", * or /n"}
	if isNumber(kind(raw)) {
		n, ok := integer(raw)
		if !ok || n < 0 || n > maximum {
			return refusal
		}
		return nil
	}
	s, r := text(place, raw)
	if r != nil || !patternString.MatchString(s) {
		return refusal
	}
	if s == "*" {
		return nil
	}
	n, err := strconv.ParseInt(strings.TrimPrefix(s, "/"), 10, 64)
	if err != nil || n > maximum || (strings.HasPrefix(s, "/") && n == 0) {
		return refusal
	}
	return nil
}

// sunTrigger reads a sun trigger in its old form, its fields at the top
// (components/sun/trigger.py:576-587).
func sunTrigger(place string, fields map[string]json.RawMessage) *Refusal {
	if r := required(place, fields, "event"); r != nil {
		return r
	}
	// cv.sun_event (cv.:189-191).
	if r := oneOf(scriptChild(place, "event"), fields["event"], []string{"sunrise", "sunset"}); r != nil {
		return r
	}
	if raw, ok := fields["offset"]; ok {
		return period(scriptChild(place, "offset"), raw, true)
	}
	return nil
}

// zoneTrigger reads a zone trigger in its old form
// (components/zone/trigger.py:72-84). Its zone is any one entity id, whose
// state Core reads when the trigger fires (:160): it is read whatever its
// domain.
func (c *scriptCheck) zoneTrigger(place string, fields map[string]json.RawMessage) *Refusal {
	if r := required(place, fields, "entity_id", "zone"); r != nil {
		return r
	}
	if r := c.readEntities(scriptChild(place, "entity_id"), fields["entity_id"]); r != nil {
		return r
	}
	at := scriptChild(place, "zone")
	zone, r := entityString(at, fields["zone"])
	if r != nil {
		return r
	}
	c.entity(&c.read, named{zone, at})
	if raw, ok := fields["event"]; ok {
		return oneOf(scriptChild(place, "event"), raw, []string{"enter", "leave"})
	}
	return nil
}

// waitForTrigger reads a wait_for_trigger step (cv.:2082-2089): its
// triggers, a literal timeout and continue_on_timeout.
func (c *scriptCheck) waitForTrigger(place string, fields map[string]json.RawMessage) *Refusal {
	if r := closed(place, fields, stepKeys, "wait_for_trigger", "timeout", "continue_on_timeout"); r != nil {
		return r
	}
	if r := c.triggers(scriptChild(place, "wait_for_trigger"), fields["wait_for_trigger"]); r != nil {
		return r
	}
	if raw, ok := fields["timeout"]; ok {
		if r := period(scriptChild(place, "timeout"), raw, false); r != nil {
			return r
		}
	}
	if raw, ok := fields["continue_on_timeout"]; ok {
		return boolean(scriptChild(place, "continue_on_timeout"), raw)
	}
	return nil
}

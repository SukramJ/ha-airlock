// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package content

import (
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"strings"
)

// Callee is a script or an automation a configuration names where a step
// calls one: by its entity id, or a script by Key, the name of the service
// Core registers for it, which is its unique id and not its entity id
// (components/script/entity.py:454-461 @4bd327bcfb7).
type Callee struct {
	Entity, Key string
}

// runnable is a script or an automation named inside a text, a template's
// included; what follows the dot is of the characters of an entity id.
var runnable = regexp.MustCompile(`\b(?:script|automation)\.[a-z0-9_]+`)

// runningServices are the services by which a step starts a script or an
// automation, or lets one act from then on, with the entities in its target
// or data; those the run tools send are read as the check reads them.
var runningServices = []string{
	"automation.toggle", "automation.trigger", "automation.turn_off", "automation.turn_on",
	"homeassistant.toggle", "homeassistant.turn_on", "script.toggle", "script.turn_on",
}

// targetKeysOfAStep are where a step names what its service acts on.
var targetKeysOfAStep = []string{"target", "data", "data_template", "entity_id"}

// CalleesIn returns the scripts and automations a configuration the check
// cannot read whole names in call position: the service of a script of its
// own, and the entities named, in a template's text too, beside a service
// of runningServices or one a template gives. A name a template puts
// together from pieces, and an entity selected by an area, a device or a
// label, is not found. Each is returned once, sorted.
func CalleesIn(config json.RawMessage) []Callee {
	var value any // any: arbitrary JSON, walked for its steps
	if json.Unmarshal(config, &value) != nil {
		return nil
	}
	found := map[Callee]bool{}
	calleesIn(value, found)
	return slices.SortedFunc(maps.Keys(found), func(a, b Callee) int {
		return strings.Compare(a.Entity+" "+a.Key, b.Entity+" "+b.Key)
	})
}

func calleesIn(value any, found map[Callee]bool) {
	switch v := value.(type) {
	case []any:
		for _, item := range v {
			calleesIn(item, found)
		}
	case map[string]any:
		for _, key := range []string{"action", "service"} {
			if service, ok := v[key].(string); ok {
				calledBy(strings.ToLower(strings.TrimSpace(service)), v, found)
			}
		}
		for _, item := range v {
			calleesIn(item, found)
		}
	}
}

// calledBy adds what a step with the service calls.
func calledBy(service string, step map[string]any, found map[Callee]bool) {
	template := isTemplate(service)
	for _, word := range runnable.FindAllString(service, -1) {
		if key, own := strings.CutPrefix(word, "script."); own && !slices.Contains([]string{"reload", "toggle", "turn_off", "turn_on"}, key) {
			found[Callee{Key: key}] = true
		}
	}
	if !template && !slices.Contains(runningServices, service) {
		return
	}
	for _, key := range targetKeysOfAStep {
		raw, err := json.Marshal(step[key])
		if err != nil {
			continue
		}
		for _, id := range runnable.FindAllString(strings.ToLower(string(raw)), -1) {
			if !slices.Contains(runningServices, id) {
				found[Callee{Entity: id}] = true
			}
		}
	}
}

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package content

import (
	"encoding/json"
	"slices"
	"strings"
)

// Every Core line cited in this file is at cb180946f06.

// automationKeys are the keys of an automation the check reads
// (components/automation/config.py:85-105; mode, max and max_exceeded from
// helpers/script.py:306-326).
var automationKeys = []string{"alias", "description", "mode", "max", "max_exceeded", "triggers", "conditions", "actions"}

// refusedAutomationKeys are keys Core takes at the top of an automation
// that the check refuses, with the reason.
var refusedAutomationKeys = map[string]string{
	"use_blueprint":     "a blueprint's inputs are substituted when Core validates the automation, so the text approved is not what runs",
	"variables":         "variables feed templates only, and templates are not accepted",
	"trigger_variables": "trigger variables feed templates only, and templates are not accepted",
	// Core renames the three old keys in the dict it stores
	// (components/automation/config.py:77-82; cv.:1098-1110), so the text
	// stored would not be the text approved.
	"trigger":   "Core stores the old key trigger as triggers; it is written triggers",
	"condition": "Core stores the old key condition as conditions; it is written conditions",
	"action":    "Core stores the old key action as actions; it is written actions",
	// An id in the body overrides the key it is posted under
	// (components/config/automation.py:67, :85).
	"id": "an automation's id is its key, which ha-airlock sets; an id in the configuration would move it",
	// Set, it decides at every load whether the automation is on, over the
	// owner's switch (components/automation/entity.py:441-442).
	"initial_state": "whether an automation is on is the owner's, in Home Assistant",
	"trace":         "the check does not read an automation's trace settings",
	"hide_entity":   "hide_entity is deprecated in Core",
}

// Automation reads an automation's configuration as a write would leave
// it. It returns the entities its actions act on (Control) and the entities
// its triggers, conditions and waits read (Read), or refuses:
//
//   - a template anywhere, in a key or a value;
//   - a key at the top beyond alias, description, mode, max, max_exceeded,
//     triggers, conditions and actions;
//   - a trigger other than state, numeric_state, time, time_pattern, sun,
//     zone and homeassistant, or a key its platform does not take;
//   - a condition or a step the script check refuses;
//   - a string of the form of an entity id anywhere the check does not
//     read an entity.
//
// What a rule decides is the gate's, as for a script.
func Automation(after json.RawMessage) (Named, *Refusal) {
	return automation(after, mode{})
}

// AutomationCalling is Automation, returning calls as ScriptCalling does
// (ADR 0029).
func AutomationCalling(after json.RawMessage) (Named, *Refusal) {
	return automation(after, mode{calling: true})
}

// RunningAutomation reads an automation as Home Assistant runs it: the
// raw_config that automation/config returns, a copy taken before Core's
// schema runs (components/automation/config.py:123, :228-232 @7cabde12812).
// It is read as Automation reads a write, but for the key id, which Core
// keeps there as written and the editor always writes
// (components/config/automation.py:67): it names the automation and acts
// on nothing, so a text id is passed. A write is still refused one (ADR
// 0026). A lock's or an alarm panel's code is read, as RunningScript
// reads it (ADR 0027, decision 4).
func RunningAutomation(config json.RawMessage) (Named, *Refusal) {
	return automation(config, mode{running: true})
}

// RunningAutomationCalling is RunningAutomation, returning calls as
// ScriptCalling does (ADR 0029).
func RunningAutomationCalling(config json.RawMessage) (Named, *Refusal) {
	return automation(config, mode{running: true, calling: true})
}

func automation(after json.RawMessage, m mode) (Named, *Refusal) {
	if r := tooDeep(after); r != nil {
		return Named{}, r
	}
	top, err := object(after)
	if err != nil {
		return Named{}, &Refusal{Reason: "the automation is not a JSON object"}
	}
	if r := eachString("", after, scriptChild, refuseTemplate); r != nil {
		return Named{}, r
	}
	if raw, ok := top["id"]; ok && m.running {
		if _, r := text("id", raw); r != nil {
			return Named{}, r
		}
		delete(top, "id")
	}
	c := newScriptCheck(m)
	if r := c.automation(top); r != nil {
		return Named{}, r
	}
	if r := eachString("", after, scriptChild, c.strayEntity); r != nil {
		return Named{}, r
	}
	return c.named(), nil
}

func (c *scriptCheck) automation(top map[string]json.RawMessage) *Refusal {
	for _, key := range sortedKeys(top) {
		if reason, ok := refusedAutomationKeys[key]; ok {
			return &Refusal{Place: key, Reason: reason}
		}
		if !slices.Contains(automationKeys, key) {
			return &Refusal{Place: key, Reason: "an automation has no such key; it has " + strings.Join(automationKeys, ", ")}
		}
	}
	for _, key := range []string{"alias", "description", "max_exceeded"} {
		if raw, ok := top[key]; ok {
			s, r := text(key, raw)
			if r != nil {
				return r
			}
			if r := topValue(key, s); r != nil {
				return r
			}
		}
	}
	if r := runKeys(top); r != nil {
		return r
	}
	for _, key := range []string{"triggers", "actions"} {
		if _, ok := top[key]; !ok {
			return &Refusal{Place: key, Reason: "an automation needs its " + key}
		}
	}
	if r := c.triggers("triggers", top["triggers"]); r != nil {
		return r
	}
	if raw, ok := top["conditions"]; ok {
		if r := c.conditions("conditions", raw); r != nil {
			return r
		}
	}
	return c.steps("actions", top["actions"])
}

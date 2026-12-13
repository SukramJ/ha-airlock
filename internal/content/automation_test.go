// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package content_test

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/content"
)

// acceptedAutomations are the whole automations G2 walks: every accepted
// trigger, the conditions and steps of the script's fixtures, a wait for a
// trigger, and the keys at the top.
func acceptedAutomations() []string {
	out := []string{
		`{"alias":"Evening","description":"Lights","mode":"queued","max":5,"max_exceeded":"silent","triggers":[{"trigger":"sun","event":"sunset"}],"conditions":[` + cond + `],"actions":[` + svc + `]}`,
		`{"triggers":[],"actions":[]}`,
		automation(`{"trigger":"homeassistant","event":"start"}`),
	}
	for _, k := range triggerPlatforms {
		out = append(out, automation(k.step), automation(strings.Replace(k.step, `"trigger":`, `"platform":`, 1)))
	}
	for _, trigger := range moreTriggers {
		out = append(out, automation(trigger))
	}
	for _, kinds := range [][]kindCase{actionKinds, conditionKinds} {
		for _, k := range kinds {
			if k.place == "" {
				out = append(out, `{"triggers":[{"trigger":"homeassistant","event":"start"}],"actions":[`+k.step+`]}`)
			}
		}
	}
	for _, step := range moreAccepted {
		out = append(out, `{"triggers":[{"trigger":"homeassistant","event":"start"}],"actions":[`+step+`]}`)
	}
	return out
}

// TestAutomationCheckFindsEveryTemplateAndEveryEntity replaces each string
// of every accepted fixture in turn, as the script's G2 does. No position
// is listed by hand, so a key the check takes later is covered.
func TestAutomationCheckFindsEveryTemplateAndEveryEntity(t *testing.T) {
	t.Parallel()
	const entity = "lock.front_door"
	for n, s := range acceptedAutomations() {
		if _, refusal := content.Automation(json.RawMessage(s)); refusal != nil {
			t.Fatalf("fixture %d refused: %v", n, refusal)
		}
		tree := decode(t, s)
		for _, path := range stringPaths(tree, nil) {
			t.Run("fixture "+strconv.Itoa(n)+" at "+pathString(path), func(t *testing.T) {
				t.Parallel()
				withTemplate := encode(t, replaced(tree, path, "{{ x }}"))
				if named, refusal := content.Automation(withTemplate); refusal == nil {
					t.Errorf("a template accepted: %s gave %v", withTemplate, named)
				} else {
					assertPlaceUnderATopKey(t, withTemplate, refusal)
				}
				withEntity := encode(t, replaced(tree, path, entity))
				named, refusal := content.Automation(withEntity)
				if refusal != nil {
					assertPlaceUnderATopKey(t, withEntity, refusal)
					return
				}
				if !slices.Contains(named.Control, entity) && !slices.Contains(named.Read, entity) {
					t.Errorf("an entity neither refused nor named: %s gave %+v", withEntity, named)
				}
				if named.Places.Control[entity] == "" && named.Places.Read[entity] == "" {
					t.Errorf("no place for %s in %+v", entity, named.Places)
				}
			})
		}
	}
}

// TestAutomationCheckRefusesWhatCoreWouldStoreOtherwise holds the keys at
// the top that Core takes and the check refuses, each with its own reason
// (components/automation/config.py:85-105, :77-82, :210-231;
// components/config/automation.py:67, :85 at cb180946f06).
func TestAutomationCheckRefusesWhatCoreWouldStoreOtherwise(t *testing.T) {
	t.Parallel()
	const rest = `"triggers":[{"trigger":"homeassistant","event":"start"}],"actions":[]`
	for key, value := range map[string]string{
		"id":                `"1700000000000"`,
		"trigger":           `[{"trigger":"homeassistant","event":"start"}]`,
		"condition":         `[]`,
		"action":            `[]`,
		"use_blueprint":     `{"path":"motion_light.yaml","input":{}}`,
		"variables":         `{"x":1}`,
		"trigger_variables": `{"x":1}`,
		"initial_state":     `true`,
		"trace":             `{"stored_traces":5}`,
		"hide_entity":       `false`,
	} {
		t.Run(key, func(t *testing.T) {
			t.Parallel()
			s := `{"` + key + `":` + value + `,` + rest + `}`
			assertAutomationRefusedAt(t, s, key)
			_, refusal := content.Automation(json.RawMessage(s))
			if refusal != nil && strings.Contains(refusal.Reason, "no such key") {
				t.Errorf("refused as an unknown key, not with its reason: %q", refusal.Reason)
			}
		})
	}
}

func TestAutomationCheckRefusesWhatItCannotReadAtTheTop(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, automation, place string
	}{
		{"a list", `[]`, ""},
		{"another key", `{"icon":"mdi:x","triggers":[],"actions":[]}`, "icon"},
		{"no triggers", `{"actions":[]}`, "triggers"},
		{"no actions", `{"triggers":[]}`, "actions"},
		{"triggers that are one trigger", `{"triggers":{"trigger":"homeassistant","event":"start"},"actions":[]}`, "triggers"},
		{"conditions that are one condition", `{"triggers":[],"conditions":` + cond + `,"actions":[]}`, "conditions"},
		{"a mode that is not one", `{"mode":"once","triggers":[],"actions":[]}`, "mode"},
		{"a max of one", `{"max":1,"triggers":[],"actions":[]}`, "max"},
		{"a template in the alias", `{"alias":"{{ x }}","triggers":[],"actions":[]}`, "alias"},
		{"an entity in the description", `{"description":"light.a","triggers":[],"actions":[]}`, "description"},
		{"an entity in a trigger's id", automation(`{"trigger":"homeassistant","event":"start","id":"light.a"}`), "triggers[0].id"},
		{"a shell command", `{"triggers":[],"actions":[{"action":"shell_command.run"}]}`, "actions[0].action"},
		{"an automation as a target", `{"triggers":[],"actions":[{"action":"automation.trigger","entity_id":"automation.x"}]}`, "actions[0].entity_id"},
		{"a template condition", `{"triggers":[],"conditions":[{"condition":"template","value_template":"true"}],"actions":[]}`, "conditions[0].condition"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assertAutomationRefusedAt(t, tc.automation, tc.place)
		})
	}
}

func TestAutomationNamesEachEntityByItsClassAndPlacePerUse(t *testing.T) {
	t.Parallel()
	a := `{"triggers":[{"trigger":"state","entity_id":"input_boolean.t","to":"on"}],
		"conditions":[{"condition":"state","entity_id":"binary_sensor.door","state":"off"}],
		"actions":[{"wait_for_trigger":[{"trigger":"numeric_state","entity_id":"sensor.temp","above":20}]},
			{"action":"input_boolean.turn_off","target":{"entity_id":"input_boolean.t"}}]}`
	named, refusal := content.Automation(json.RawMessage(a))
	if refusal != nil {
		t.Fatalf("refused: %v", refusal)
	}
	if want := []string{"input_boolean.t"}; !slices.Equal(named.Control, want) {
		t.Errorf("Control = %v, want %v", named.Control, want)
	}
	if want := []string{"binary_sensor.door", "input_boolean.t", "sensor.temp"}; !slices.Equal(named.Read, want) {
		t.Errorf("Read = %v, want %v", named.Read, want)
	}
	if got := named.Places.Read["sensor.temp"]; got != "actions[0].wait_for_trigger[0].entity_id" {
		t.Errorf("Places.Read[sensor.temp] = %q", got)
	}
	// The helper is triggered on and targeted: a refusal for control
	// names the target, one for read the trigger.
	if got := named.Places.Control["input_boolean.t"]; got != "actions[1].target.entity_id" {
		t.Errorf("Places.Control[input_boolean.t] = %q, want the target", got)
	}
	if got := named.Places.Read["input_boolean.t"]; got != "triggers[0].entity_id" {
		t.Errorf("Places.Read[input_boolean.t] = %q, want the trigger", got)
	}
}

// A running automation's raw_config holds its id as written, which names
// it and acts on nothing (ADR 0026): RunningAutomation passes a text id
// and reads the rest as a write is read, while Automation, which reads
// what ha-airlock writes, refuses it (the control). An id that is not text
// is refused.
func TestRunningAutomationPassesItsIDAndAWriteDoesNot(t *testing.T) {
	t.Parallel()
	running := `{"id":"1700000000001","alias":"Evening","triggers":[{"trigger":"homeassistant","event":"start"}],"actions":[` + svc + `]}`
	named, r := content.RunningAutomation(json.RawMessage(running))
	if r != nil || len(named.Control) == 0 {
		t.Fatalf("running: %+v, %v", named, r)
	}
	if _, r := content.Automation(json.RawMessage(running)); r == nil || r.Place != "id" {
		t.Errorf("a write with an id: %v", r)
	}
	if _, r := content.RunningAutomation(json.RawMessage(strings.Replace(running, `"1700000000001"`, `17`, 1))); r == nil || r.Place != "id" {
		t.Errorf("an id that is a number: %v", r)
	}
	if _, r := content.RunningAutomation(json.RawMessage(strings.Replace(running, `"triggers"`, `"trigger"`, 1))); r == nil {
		t.Errorf("an old key is read: %v", r)
	}
}

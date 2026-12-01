// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package content_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/content"
)

// automation wraps triggers into an automation that is otherwise accepted.
func automation(triggers ...string) string {
	return `{"alias":"Evening","triggers":[` + strings.Join(triggers, ",") + `],"actions":[` + svc + `]}`
}

// triggerPlatforms are the seven platforms the check reads, each with every
// key it accepts, beside the common ones, at Core cb180946f06. The paths
// are under components/ unless they start with cv. (config_validation).
var triggerPlatforms = []kindCase{
	{"state", "homeassistant/triggers/state.py:64-106", `{"trigger":"state","entity_id":["light.a","light.b"],"not_from":["unavailable","unknown"],"not_to":null,"for":{"minutes":1},"attribute":"brightness","alias":"x","note":"n","id":"t1","enabled":false}`, ""},
	{"numeric_state", "homeassistant/triggers/numeric_state.py:81-105", `{"trigger":"numeric_state","entity_id":"sensor.temp","above":10,"below":"input_number.max","for":"00:01:00","attribute":"x"}`, ""},
	{"time", "homeassistant/triggers/time.py:44-91", `{"trigger":"time","at":["07:00","7:00:30","input_datetime.wake",{"entity_id":"sensor.alarm","offset":"-00:05:00"}],"weekday":["mon","fri"]}`, ""},
	{"time_pattern", "homeassistant/triggers/time_pattern.py:53-63", `{"trigger":"time_pattern","hours":"*","minutes":"/5","seconds":0}`, ""},
	{"sun", "sun/trigger.py:576-587", `{"trigger":"sun","event":"sunset","offset":"-01:00:00"}`, ""},
	{"zone", "zone/trigger.py:72-84", `{"trigger":"zone","entity_id":"person.anna","zone":"zone.home","event":"leave"}`, ""},
	{"homeassistant", "homeassistant/triggers/homeassistant.py:16-21", `{"trigger":"homeassistant","event":"start"}`, ""},
}

// moreTriggers are accepted triggers beyond one per platform: the other
// forms Core takes, so G2 walks them too.
var moreTriggers = []string{
	`{"trigger":"state","entity_id":"light.a","from":"off","to":["on"]}`,
	`{"trigger":"state","entity_id":"light.a","attribute":"brightness","to":100,"from":true}`,
	`{"trigger":"numeric_state","entity_id":"sensor.temp","below":5}`,
	`{"trigger":"time","at":"input_datetime.wake","weekday":"sat"}`,
	`{"trigger":"time","at":{"entity_id":"sensor.alarm"}}`,
	`{"trigger":"time_pattern","hours":23,"minutes":"59","seconds":"/59"}`,
	`{"trigger":"sun","event":"sunrise","offset":{"minutes":30}}`,
	`{"trigger":"zone","entity_id":"device_tracker.phone","zone":"zone.work"}`,
	`{"trigger":"homeassistant","event":"shutdown"}`,
	`{"triggers":[{"trigger":"state","entity_id":"binary_sensor.door","to":"on"},{"trigger":"homeassistant","event":"start"}]}`,
}

// refusedTriggers are the triggers the check refuses, with their place.
var refusedTriggers = []kindCase{
	// Platforms of their own integrations.
	{"webhook", "webhook/trigger.py", `{"trigger":"webhook","webhook_id":"x"}`, "triggers[0].trigger"},
	{"event", "homeassistant/triggers/event.py", `{"trigger":"event","event_type":"x"}`, "triggers[0].trigger"},
	{"mqtt", "mqtt/trigger.py", `{"trigger":"mqtt","topic":"x"}`, "triggers[0].trigger"},
	{"conversation", "conversation/trigger.py", `{"trigger":"conversation","command":"x"}`, "triggers[0].trigger"},
	{"tag", "tag/trigger.py", `{"trigger":"tag","tag_id":"x"}`, "triggers[0].trigger"},
	{"device", "device_automation/trigger.py", `{"trigger":"device","device_id":"abc","domain":"light","type":"turned_on"}`, "triggers[0].trigger"},
	{"template", "template/trigger.py", `{"trigger":"template","value_template":"true"}`, "triggers[0].trigger"},
	{"calendar", "calendar/trigger.py", `{"trigger":"calendar","entity_id":"calendar.x"}`, "triggers[0].trigger"},
	{"geo_location", "geo_location/trigger.py", `{"trigger":"geo_location","source":"x","zone":"zone.home"}`, "triggers[0].trigger"},
	{"persistent_notification", "persistent_notification/trigger.py", `{"trigger":"persistent_notification"}`, "triggers[0].trigger"},
	// One key with a dot per integration of the seven
	// (helpers/trigger/__init__.py:164-171).
	{"sun.sunrise", "sun/trigger.py:610-627", `{"trigger":"sun.sunrise"}`, "triggers[0].trigger"},
	{"zone.entered", "zone/trigger.py:339-345", `{"trigger":"zone.entered"}`, "triggers[0].trigger"},
	{"homeassistant.updated", "homeassistant/trigger.py:184-188", `{"trigger":"homeassistant.updated"}`, "triggers[0].trigger"},
	{"an unknown platform", "helpers/trigger/__init__.py:477-501", `{"trigger":"foo"}`, "triggers[0].trigger"},
	// The platform key (cv.:1932-1955) and the common keys (cv.:1958-1967).
	{"both trigger and platform", "cv.:1943-1947", `{"trigger":"state","platform":"state","entity_id":"light.a"}`, "triggers[0]"},
	{"neither trigger nor platform", "cv.:1951-1952", `{"entity_id":"light.a"}`, "triggers[0]"},
	{"a platform that is not a string", "cv.:1960", `{"trigger":1}`, "triggers[0].trigger"},
	{"variables", "cv.:1963", `{"trigger":"state","entity_id":"light.a","variables":{"x":1}}`, "triggers[0].variables"},
	{"options", "helpers/automation.py:80-101", `{"trigger":"zone","options":{"entity_id":"person.a","zone":"zone.home"}}`, "triggers[0].options"},
	{"target", "helpers/trigger/models.py:19-26", `{"trigger":"sun","event":"sunset","target":{"entity_id":"sun.sun"}}`, "triggers[0].target"},
	{"enabled as a string", "cv.:1964", `{"trigger":"homeassistant","event":"start","enabled":"yes"}`, "triggers[0].enabled"},
	{"an id that is a number", "cv.:1962", `{"trigger":"homeassistant","event":"start","id":1}`, "triggers[0].id"},
	// Sublists, one level deep (cv.:1984-2002).
	{"a sublist in a sublist", "cv.:1984-1986", `{"triggers":[{"triggers":[]}]}`, "triggers[0].triggers[0].triggers"},
	{"a sublist with another key", "cv.:1995", `{"triggers":[],"alias":"x"}`, "triggers[0]"},
	{"a trigger that is a string", "cv.:1932", `"state"`, "triggers[0]"},
	// Fields of the seven.
	{"a state without its entity", "state.py:67", `{"trigger":"state","to":"on"}`, "triggers[0]"},
	{"from and not_from", "state.py:83-88", `{"trigger":"state","entity_id":"light.a","from":"on","not_from":"off"}`, "triggers[0].not_from"},
	{"a number state without an attribute", "state.py:83-96", `{"trigger":"state","entity_id":"light.a","to":1}`, "triggers[0].to"},
	{"a registry id as an entity", "state.py:67", `{"trigger":"state","entity_id":"0123456789abcdef"}`, "triggers[0].entity_id"},
	{"an entity in to", "helpers/event.py:1758-1769", `{"trigger":"state","entity_id":"light.a","to":"input_select.mode"}`, "triggers[0].to"},
	{"a numeric_state without a bound", "numeric_state.py:101-103", `{"trigger":"numeric_state","entity_id":"sensor.t"}`, "triggers[0]"},
	{"a numeric_state with a template", "numeric_state.py:97", `{"trigger":"numeric_state","entity_id":"sensor.t","above":1,"value_template":"x"}`, "triggers[0].value_template"},
	{"a threshold of a light", "cv.:1617-1620", `{"trigger":"numeric_state","entity_id":"sensor.t","above":"light.a"}`, "triggers[0].above"},
	{"a time of a light", "time.py:44", `{"trigger":"time","at":"light.a"}`, "triggers[0].at"},
	{"a time of words", "time.py:57-64", `{"trigger":"time","at":["noon"]}`, "triggers[0].at[0]"},
	{"a time without at", "time.py:83", `{"trigger":"time"}`, "triggers[0]"},
	{"an unknown key at a time", "time.py:47-54", `{"trigger":"time","at":{"entity_id":"sensor.a","foo":1}}`, "triggers[0].at.foo"},
	{"a weekday that is not one", "time.py:86-89", `{"trigger":"time","at":"07:00","weekday":"holiday"}`, "triggers[0].weekday"},
	{"a pattern without a field", "time_pattern.py:62", `{"trigger":"time_pattern"}`, "triggers[0]"},
	{"an hour out of range", "time_pattern.py:48", `{"trigger":"time_pattern","hours":24}`, "triggers[0].hours"},
	{"a pattern of zero", "time_pattern.py:37-40", `{"trigger":"time_pattern","minutes":"/0"}`, "triggers[0].minutes"},
	{"a pattern of words", "time_pattern.py:50", `{"trigger":"time_pattern","seconds":"every"}`, "triggers[0].seconds"},
	{"a sun event that is not one", "cv.:189-191", `{"trigger":"sun","event":"noon"}`, "triggers[0].event"},
	{"a sun without its event", "sun/trigger.py:580", `{"trigger":"sun"}`, "triggers[0]"},
	{"a zone without its zone", "zone/trigger.py:74", `{"trigger":"zone","entity_id":"person.a"}`, "triggers[0]"},
	{"two zones", "zone/trigger.py:74", `{"trigger":"zone","entity_id":"person.a","zone":["zone.a"]}`, "triggers[0].zone"},
	{"a zone event that is not one", "zone/trigger.py:75", `{"trigger":"zone","entity_id":"person.a","zone":"zone.a","event":"stay"}`, "triggers[0].event"},
	{"homeassistant without its event", "homeassistant.py:19", `{"trigger":"homeassistant"}`, "triggers[0]"},
	{"homeassistant of another event", "homeassistant.py:19", `{"trigger":"homeassistant","event":"restart"}`, "triggers[0].event"},
}

func TestTriggerCheckKnowsEveryPlatform(t *testing.T) {
	t.Parallel()
	for _, k := range triggerPlatforms {
		for _, key := range []string{"trigger", "platform"} {
			t.Run(k.key+" under "+key+" ("+k.core+")", func(t *testing.T) {
				t.Parallel()
				trigger := strings.Replace(k.step, `"trigger":`, `"`+key+`":`, 1)
				if named, refusal := content.Automation(json.RawMessage(automation(trigger))); refusal != nil {
					t.Fatalf("refused: %v", refusal)
				} else if len(named.Read) == 0 && slices.Contains([]string{"state", "numeric_state", "time", "zone"}, k.key) {
					t.Errorf("no entity read from %s: %+v", trigger, named)
				}
				// An unknown key beside the platform's own is refused.
				withUnknown := strings.Replace(trigger, "{", `{"unknown_key":1,`, 1)
				if _, refusal := content.Automation(json.RawMessage(automation(withUnknown))); refusal == nil || refusal.Place != "triggers[0].unknown_key" {
					t.Errorf("an unknown key in the trigger: refusal %v, want one at triggers[0].unknown_key", refusal)
				}
			})
		}
	}
	for _, trigger := range moreTriggers {
		t.Run("accepted "+trigger, func(t *testing.T) {
			t.Parallel()
			if _, refusal := content.Automation(json.RawMessage(automation(trigger))); refusal != nil {
				t.Fatalf("refused: %v", refusal)
			}
		})
	}
	for _, k := range refusedTriggers {
		t.Run("refused "+k.key+" ("+k.core+")", func(t *testing.T) {
			t.Parallel()
			assertAutomationRefusedAt(t, automation(k.step), k.place)
		})
	}
}

func TestTriggerNamesEachEntityForReadAtItsFirstPlace(t *testing.T) {
	t.Parallel()
	a := automation(
		`{"trigger":"state","entity_id":["light.a"]}`,
		`{"triggers":[{"trigger":"time","at":[{"entity_id":"sensor.alarm"}]}]}`,
		`{"trigger":"numeric_state","entity_id":"sensor.temp","above":"input_number.min"}`,
		`{"trigger":"zone","entity_id":"person.anna","zone":"zone.home"}`,
	)
	named, refusal := content.Automation(json.RawMessage(a))
	if refusal != nil {
		t.Fatalf("refused: %v", refusal)
	}
	if want := []string{"input_number.min", "light.a", "person.anna", "sensor.alarm", "sensor.temp", "zone.home"}; !slices.Equal(named.Read, want) {
		t.Errorf("Read = %v, want %v", named.Read, want)
	}
	for id, place := range map[string]string{
		"light.a":          "triggers[0].entity_id[0]",
		"sensor.alarm":     "triggers[1].triggers[0].at[0].entity_id",
		"input_number.min": "triggers[2].above",
		"zone.home":        "triggers[3].zone",
	} {
		if named.Places.Read[id] != place {
			t.Errorf("Places.Read[%s] = %q, want %q", id, named.Places.Read[id], place)
		}
	}
}

func assertAutomationRefusedAt(t *testing.T, s, place string) {
	t.Helper()
	named, refusal := content.Automation(json.RawMessage(s))
	if refusal == nil {
		t.Fatalf("accepted %s with %+v", s, named)
	}
	if refusal.Place != place {
		t.Errorf("Place = %q, want %q (reason %q)", refusal.Place, place, refusal.Reason)
	}
	if refusal.Reason == "" {
		t.Error("Reason is empty")
	}
	if named.Control != nil || named.Read != nil {
		t.Errorf("entities named alongside a refusal: %+v", named)
	}
}

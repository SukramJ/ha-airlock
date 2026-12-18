// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

const lights = `{"domains":["light"]}`

// lightStates is the state of light.desk with the capability attributes
// Home Assistant writes for it (components/light/entity.py:160-185
// @4bd327bcfb7).
func lightStates(attributes string) string {
	return `[{"entity_id":"light.desk","state":"off","attributes":` + attributes + `}]`
}

// A value the light cannot take is refused before the owner is asked, on
// the server as main builds it (ADR 0034, L3): Core would drop it, or
// turn it into something else, and turn the light on with the rest. The
// refusal does not name what the light holds. The control of each case:
// the same call on a light that takes it waits for the owner.
func TestServedLightValueTheLightCannotTakeIsRefusedBeforeTheOwnerIsAsked(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		tool, key   string
		value       any
		cannot, can string
	}{
		"brightness on a light that cannot dim": {
			"light_turn_on_brightness_pct", "brightness_pct", 40,
			`{"supported_color_modes":["onoff"],"supported_features":0}`,
			`{"supported_color_modes":["brightness"],"supported_features":0}`,
		},
		"colour on a light of colour temperature alone": {
			"light_turn_on_rgb_color", "rgb_color", "#FF8800",
			`{"supported_color_modes":["color_temp"],"supported_features":0,"min_color_temp_kelvin":2200,"max_color_temp_kelvin":6500}`,
			`{"supported_color_modes":["color_temp","xy"],"supported_features":0,"min_color_temp_kelvin":2200,"max_color_temp_kelvin":6500}`,
		},
		"kelvin beyond the light's range": {
			"light_turn_on_color_temp_kelvin", "color_temp_kelvin", 2000,
			`{"supported_color_modes":["color_temp"],"supported_features":0,"min_color_temp_kelvin":2200,"max_color_temp_kelvin":6500}`,
			`{"supported_color_modes":["color_temp"],"supported_features":0,"min_color_temp_kelvin":2000,"max_color_temp_kelvin":6500}`,
		},
		"brightness on a group of lights": {
			"light_turn_on_brightness_pct", "brightness_pct", 40,
			`{"supported_color_modes":["brightness"],"supported_features":0,"entity_id":["light.a","light.b"]}`,
			`{"supported_color_modes":["brightness"],"supported_features":0}`,
		},
		"kelvin on a light of colour alone": {
			"light_turn_on_color_temp_kelvin", "color_temp_kelvin", 2700,
			`{"supported_color_modes":["hs"],"supported_features":0}`,
			`{"supported_color_modes":["color_temp","hs"],"supported_features":0,"min_color_temp_kelvin":2000,"max_color_temp_kelvin":6500}`,
		},
		"effect the light does not list": {
			"light_turn_on_effect", "effect", "Rainbow",
			`{"supported_color_modes":["hs"],"supported_features":4,"effect_list":["Colorloop","Strobe"]}`,
			`{"supported_color_modes":["hs"],"supported_features":4,"effect_list":["Colorloop","Rainbow"]}`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			for _, takes := range []bool{false, true} {
				attributes := c.cannot
				if takes {
					attributes = c.can
				}
				r := startServer(t, `{"public_url":"`+publicURL+`"}`)
				r.put(map[string]string{"config/entity_registry/get": lockEntry("demo"), "get_states": lightStates(attributes)})
				r.setRules(t, readEverything, rule("lights", `{"profile":"local"}`, lights, "control", "ask"))
				accessToken := r.authorize(t, "local")

				text, isError := r.callToolWith(t, accessToken, c.tool, map[string]any{"entity_id": "light.desk", c.key: c.value})
				waiting := len(r.approvals(t))
				if takes {
					if isError || !strings.HasPrefix(text, "NOT RUN YET") || waiting != 1 {
						t.Fatalf("control: isError %t, waiting %d: %s", isError, waiting, text)
					}
					continue
				}
				if !isError || waiting != 0 || len(serviceCalls(r.home, "light.turn_on")) != 0 ||
					strings.Contains(text, "2200") || strings.Contains(text, "Colorloop") {
					t.Fatalf("isError %t, waiting %d: %s", isError, waiting, text)
				}
			}
		})
	}
}

// An approval is bound to the light's abilities as the gate read them:
// changed while it waited, the call waits again and nothing is sent;
// under the abilities it was approved for it runs, the value as given.
func TestServedLightValueWaitsAgainWhenTheAbilitiesChanged(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	before := `{"supported_color_modes":["hs"],"supported_features":4,"effect_list":["Colorloop"]}`
	r.put(map[string]string{"config/entity_registry/get": lockEntry("demo"), "get_states": lightStates(before)})
	r.setRules(t, readEverything, rule("lights", `{"profile":"local"}`, lights, "control", "ask"))
	accessToken := r.authorize(t, "local")
	const tool = "light_turn_on_effect"
	args := map[string]any{"entity_id": "light.desk", "effect": "Colorloop"}

	if text, _ := r.callToolWith(t, accessToken, tool, args); !strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("does not wait: %s", text)
	}
	waiting := r.approvals(t)
	if len(waiting) != 1 || waiting[0].Summary != "Turn on light.desk with the effect “Colorloop”" {
		t.Fatalf("the page shows %+v", waiting)
	}
	if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
		t.Fatalf("approve: status %d: %s", got.status, got.body)
	}
	r.put(map[string]string{"get_states": lightStates(`{"supported_color_modes":["hs"],"supported_features":4,"effect_list":["Colorloop","Strobe"]}`)})
	if text, _ := r.callToolWith(t, accessToken, tool, args); !strings.HasPrefix(text, "NOT RUN YET") || len(serviceCalls(r.home, "light.turn_on")) != 0 {
		t.Fatalf("an approval for other abilities ran: %s", text)
	}
	r.put(map[string]string{"get_states": lightStates(before)})
	if text, isError := r.callToolWith(t, accessToken, tool, args); isError || strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("after the approval: isError %t: %s", isError, text)
	}
	sent := serviceCalls(r.home, "light.turn_on")
	var call map[string]json.RawMessage
	if len(sent) != 1 || json.Unmarshal(sent[0], &call) != nil || string(call["service_data"]) != `{"effect":"Colorloop"}` {
		t.Fatalf("Core received %s", sent)
	}
}

// A light Home Assistant holds no state of, or whose state states no
// colour modes, leaves the call undecided: nothing is taken for granted
// about what it can do. The control: the same call with the modes runs.
func TestALightWithoutAStateLeavesTheCallUndecided(t *testing.T) {
	t.Parallel()
	for name, states := range map[string]string{
		"no state":    `[]`,
		"no modes":    lightStates(`{"supported_features":0}`),
		"with modes":  lightStates(`{"supported_color_modes":["brightness"],"supported_features":0}`),
		"modes wrong": lightStates(`{"supported_color_modes":"brightness","supported_features":0}`),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.put(map[string]string{"config/entity_registry/get": lockEntry("demo"), "get_states": states})
			r.setRules(t, readEverything, rule("lights", `{"profile":"local"}`, lights, "control", "allow"))
			accessToken := r.authorize(t, "local")

			text, isError := r.callToolWith(t, accessToken, "light_turn_on_brightness_pct", map[string]any{"entity_id": "light.desk", "brightness_pct": 40})
			decision, _, _ := r.lastRecord(t, "light_turn_on_brightness_pct")
			sent := len(serviceCalls(r.home, "light.turn_on"))
			if name == "with modes" {
				if isError || decision != "allow" || sent != 1 {
					t.Fatalf("control: isError %t, recorded %q, sent %d: %s", isError, decision, sent, text)
				}
				return
			}
			if !isError || decision != "unresolved" || sent != 0 {
				t.Fatalf("isError %t, recorded %q, sent %d: %s", isError, decision, sent, text)
			}
		})
	}
}

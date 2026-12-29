// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/content"
)

// The content check reads in a script what a control tool does (ADR 0027,
// decision 7): its table is exactly the services the control tools send
// and the keys of the data each sends, measured from what each tool sends
// Home Assistant. The two differences are stated here, each by itself:
// a light's data holds Core's keys, which ADR 0008 accepted; a lock's and
// a panel's data may hold a code, read only in what runs (decision 4).
// select_source is read with its source since ADR 0030. One service no
// tool calls: notify.send_message (ADR 0055, decision 2).
func TestTheContentCheckKnowsExactlyTheControlToolsServices(t *testing.T) {
	t.Parallel()
	lights := map[string][]string{
		"light.turn_on": {
			"brightness", "brightness_pct", "brightness_step", "brightness_step_pct", "color_name", "color_temp_kelvin",
			"effect", "flash", "hs_color", "profile", "rgb_color", "rgbw_color", "rgbww_color", "transition", "white", "xy_color",
		},
		"light.turn_off": {"flash", "transition"},
	}
	coded := map[string]bool{
		"lock.lock": true, "lock.unlock": true, "lock.open": true,
		"alarm_control_panel.alarm_disarm": true, "alarm_control_panel.alarm_arm_home": true, "alarm_control_panel.alarm_arm_away": true,
		"alarm_control_panel.alarm_arm_night": true, "alarm_control_panel.alarm_arm_vacation": true,
	}
	// The runs act on configuration, which the check reads by itself
	// (content.Scene, content.Script, content.Automation), not as a service.
	runs := map[string]bool{"scene": true, "script": true, "automation": true}

	table := content.KnownServices()
	sent := map[string]bool{}
	for name, c := range controlCases {
		if runs[c.domain] {
			continue
		}
		service := c.domain + "." + c.service
		sent[service] = true
		_, core, err := runTool(t, name, c.args(c.domain+".kitchen_1"), `{"context":{"id":"01J","user_id":"someone"}}`)
		if err != nil || len(core.params) != 1 {
			t.Fatalf("%s: %v, sent %v", name, err, core.params)
		}
		var call struct {
			Data map[string]json.RawMessage `json:"service_data"`
		}
		if err := json.Unmarshal([]byte(core.params[0]), &call); err != nil {
			t.Fatalf("%s sent %s: %v", name, core.params[0], err)
		}
		want := slices.Sorted(maps.Keys(call.Data))
		switch {
		case lights[service] != nil:
			want = lights[service]
		case coded[service]:
			want = slices.Sorted(slices.Values(append(want, "code")))
		case service == "input_datetime.set_datetime":
			// The tool sends the value under the key of its form, which
			// the case gives one of (ADR 0033).
			want = []string{"date", "datetime", "time"}
		}
		keys, ok := table[service]
		if !ok {
			t.Errorf("%s: a control tool calls it, the content check does not know it", service)
			continue
		}
		if want == nil {
			want = []string{}
		}
		if !slices.Equal(keys, want) {
			t.Errorf("%s: the check reads the keys %v, want %v", service, keys, want)
		}
	}
	const untooled = "notify.send_message"
	if keys := table[untooled]; sent[untooled] || !slices.Equal(keys, []string{"message", "title"}) {
		t.Errorf("%s: read with %v, called by a tool: %t; want message and title, and no tool", untooled, keys, sent[untooled])
	}
	for service := range table {
		if !sent[service] && service != untooled {
			t.Errorf("%s: the content check knows it, no control tool calls it", service)
		}
	}
}

// A script or an automation is followed through a call of exactly the
// services the run tools call (ADR 0029, N1): the scene's, the script's
// and the automation's tools, measured from what each sends Home
// Assistant. A service no run tool calls is not followed, and a run tool's
// service is not left unread.
func TestCalledServicesAreTheRunToolsServices(t *testing.T) {
	t.Parallel()
	runs := map[string]bool{"scene": true, "script": true, "automation": true}
	var sent []string
	for name, c := range controlCases {
		if !runs[c.domain] {
			continue
		}
		_, core, err := runTool(t, name, c.args(c.domain+".kitchen_1"), `{"context":{"id":"01J","user_id":"someone"}}`)
		if err != nil || len(core.params) != 1 {
			t.Fatalf("%s: %v, sent %v", name, err, core.params)
		}
		var call struct {
			Domain  string `json:"domain"`
			Service string `json:"service"`
		}
		if err := json.Unmarshal([]byte(core.params[0]), &call); err != nil {
			t.Fatalf("%s sent %s: %v", name, core.params[0], err)
		}
		sent = append(sent, call.Domain+"."+call.Service)
	}
	slices.Sort(sent)
	if got := content.CalledServices(); !slices.Equal(got, sent) {
		t.Errorf("the content check follows %v; the run tools call %v", got, sent)
	}
}

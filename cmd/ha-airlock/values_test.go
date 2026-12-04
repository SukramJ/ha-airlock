// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/provision"
	"github.com/SukramJ/ha-airlock/internal/provision/provisiontest"
)

// valueKind is one kind of control tool of ADR 0009, served: a call, the
// same call with another value, and the sentences the page shows for it.
type valueKind struct {
	tool, entity   string
	args, other    map[string]any
	english, de    string
	data           string // the service data Core must receive, or "" for none
	stateful       bool   // whether another value is another call
	serviceInCore  string
	registryAnswer string
}

func valueKinds() map[string]valueKind {
	entry := func(platform string) string {
		return `{"labels":["airlock"],"platform":"` + platform + `","name":null,"original_name":"Test"}`
	}
	return map[string]valueKind{
		"number": {
			tool: "input_number_set_value", entity: "input_number.m8",
			args:    map[string]any{"entity_id": "input_number.m8", "value": json.Number("21.50")},
			other:   map[string]any{"entity_id": "input_number.m8", "value": json.Number("21.5")},
			english: "Set input_number.m8 to 21.50", de: "input_number.m8 auf 21,50 setzen",
			data: `{"value":21.50}`, stateful: true, serviceInCore: "input_number.set_value", registryAnswer: entry("input_number"),
		},
		"option": {
			tool: "input_select_select_option", entity: "input_select.m8",
			args:    map[string]any{"entity_id": "input_select.m8", "option": "Küche"},
			other:   map[string]any{"entity_id": "input_select.m8", "option": "Bad"},
			english: "Set input_select.m8 to “Küche”", de: "input_select.m8 auf „Küche“ setzen",
			data: `{"option":"Küche"}`, stateful: true, serviceInCore: "input_select.select_option", registryAnswer: entry("input_select"),
		},
		"percent": {
			tool: "cover_set_cover_position", entity: "cover.m10",
			args:    map[string]any{"entity_id": "cover.m10", "position": 40},
			other:   map[string]any{"entity_id": "cover.m10", "position": 41},
			english: "Set cover.m10 to 40% open", de: "cover.m10 auf 40\u00a0% offen stellen",
			data: `{"position":40}`, stateful: true, serviceInCore: "cover.set_cover_position", registryAnswer: entry("demo"),
		},
		"temperature": {
			tool: "climate_set_temperature", entity: "climate.m11",
			args:    map[string]any{"entity_id": "climate.m11", "temperature": json.Number("21.50")},
			other:   map[string]any{"entity_id": "climate.m11", "temperature": json.Number("21.5")},
			english: "Set climate.m11 to 21.50\u00a0°C", de: "climate.m11 auf 21,50\u00a0°C stellen",
			data: `{"temperature":21.50}`, stateful: true, serviceInCore: "climate.set_temperature", registryAnswer: entry("demo"),
		},
		"mode": {
			tool: "climate_set_hvac_mode", entity: "climate.m11",
			args:    map[string]any{"entity_id": "climate.m11", "hvac_mode": "heat"},
			other:   map[string]any{"entity_id": "climate.m11", "hvac_mode": "off"},
			english: "Set climate.m11 to the mode Heat", de: "climate.m11 auf den Modus Heizen stellen",
			data: `{"hvac_mode":"heat"}`, stateful: true, serviceInCore: "climate.set_hvac_mode", registryAnswer: entry("demo"),
		},
		"speed": {
			tool: "fan_set_percentage", entity: "fan.m11",
			args:    map[string]any{"entity_id": "fan.m11", "percentage": 40},
			other:   map[string]any{"entity_id": "fan.m11", "percentage": 0},
			english: "Set fan.m11 to 40% speed", de: "fan.m11 auf 40\u00a0% Geschwindigkeit stellen",
			data: `{"percentage":40}`, stateful: true, serviceInCore: "fan.set_percentage", registryAnswer: entry("demo"),
		},
		"humidity": {
			tool: "humidifier_set_humidity", entity: "humidifier.m11",
			args:    map[string]any{"entity_id": "humidifier.m11", "humidity": 45},
			other:   map[string]any{"entity_id": "humidifier.m11", "humidity": 46},
			english: "Set humidifier.m11 to 45% humidity", de: "humidifier.m11 auf 45\u00a0% Luftfeuchtigkeit stellen",
			data: `{"humidity":45}`, stateful: true, serviceInCore: "humidifier.set_humidity", registryAnswer: entry("mqtt"),
		},
		"none": {
			tool: "counter_increment", entity: "counter.m8",
			args:    map[string]any{"entity_id": "counter.m8"},
			english: "Increase counter.m8", de: "counter.m8 erhöhen",
			serviceInCore: "counter.increment", registryAnswer: entry("counter"),
		},
	}
}

// metricConfig and usConfig are what get_config answers on an instance in
// °C and in °F: the unit system, and a location beside it that the gate
// never decodes (core_config.py:690-716, util/unit_system.py:214-225
// @640ddbbc619).
const (
	metricConfig = `{"latitude":52.5,"longitude":13.4,"unit_system":{"length":"km","temperature":"°C","volume":"L"},"location_name":"Home"}`
	usConfig     = `{"latitude":52.5,"longitude":13.4,"unit_system":{"length":"mi","temperature":"°F","volume":"gal"},"location_name":"Home"}`
)

// platformKey is the integration in a registry entry.
var platformKey = regexp.MustCompile(`"platform":"[a-z_]+"`)

// serviceCalls returns what Core received for the service, as sent.
func serviceCalls(home *provisiontest.Home, service string) []json.RawMessage {
	home.Mu.Lock()
	defer home.Mu.Unlock()
	var out []json.RawMessage
	for i, s := range home.Services {
		if s == service {
			out = append(out, home.ServiceCalls[i])
		}
	}
	return out
}

// What the owner approves is what Home Assistant receives: the page shows
// the value in the reader's language, the approval holds for that value
// only, and the call that runs sends exactly that value, aimed at the one
// entity (ADR 0009). Another value is another call, and waits again.
func TestServedValueIsShownAsItIsSent(t *testing.T) {
	t.Parallel()
	for name, k := range valueKinds() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.put(map[string]string{"config/entity_registry/get": k.registryAnswer, "get_config": metricConfig})
			r.setRules(t, readEverything, controlAirlock)
			accessToken := r.authorize(t, "local")

			text, isError := r.callToolWith(t, accessToken, k.tool, k.args)
			if isError || !strings.HasPrefix(text, "NOT RUN YET") || len(serviceCalls(r.home, k.serviceInCore)) != 0 {
				t.Fatalf("call before the approval: isError = %t, %s", isError, text)
			}
			waiting := r.approvals(t)
			if len(waiting) != 1 || waiting[0].Summary != k.english {
				t.Fatalf("the page shows %+v, want %q", waiting, k.english)
			}
			if got := r.apiSend(t, http.MethodPost, "/api/v1/preferences", `{"language":"de"}`, "admin-user-id", "system-admin", r.pageToken(t)); got.status != http.StatusOK {
				t.Fatalf("preferences: status %d: %s", got.status, got.body)
			}
			if german := r.approvals(t); len(german) != 1 || german[0].Summary != k.de {
				t.Fatalf("the German page shows %+v, want %q", german, k.de)
			}
			if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
				t.Fatalf("approve: status %d: %s", got.status, got.body)
			}

			if text, isError := r.callToolWith(t, accessToken, k.tool, k.args); isError || strings.HasPrefix(text, "NOT RUN YET") {
				t.Fatalf("call after the approval: isError = %t, %s", isError, text)
			}
			sent := serviceCalls(r.home, k.serviceInCore)
			if len(sent) != 1 {
				t.Fatalf("Core received %d calls of %s", len(sent), k.serviceInCore)
			}
			var call struct {
				Target      json.RawMessage `json:"target"`
				ServiceData json.RawMessage `json:"service_data"`
			}
			if err := json.Unmarshal(sent[0], &call); err != nil ||
				string(call.Target) != `{"entity_id":["`+k.entity+`"]}` || string(call.ServiceData) != k.data {
				t.Fatalf("Core received %s, want the target %s and the data %q", sent[0], k.entity, k.data)
			}
			if decision, _, _ := r.lastRecord(t, k.tool); decision != "ask" {
				t.Errorf("the run is recorded as %q", decision)
			}
			if !k.stateful {
				return
			}
			if text, _ := r.callToolWith(t, accessToken, k.tool, k.other); !strings.HasPrefix(text, "NOT RUN YET") || len(serviceCalls(r.home, k.serviceInCore)) != 1 {
				t.Fatalf("another value ran under the approval of the first: %s", text)
			}
		})
	}
}

// Every decision reaches the tools of every kind of value: allow runs,
// ask waits, deny and no rule refuse, the kill switch stops; each is on
// record, and only allow reaches Home Assistant.
func TestServedValueToolsFollowEveryDecision(t *testing.T) {
	t.Parallel()
	rule := func(effect string) string {
		return `{"id":"r","name":"R","enabled":true,"clients":{"profile":"local"},"subject":{"labels":["airlock"]},` +
			`"except":{},"classes":["control"],"effect":"` + effect + `"}`
	}
	for name, k := range valueKinds() {
		for _, d := range []struct {
			name, rule, decision string
			halt, runs, waits    bool
		}{
			{name: "allow", rule: rule("allow"), decision: "allow", runs: true},
			{name: "ask", rule: rule("ask"), decision: "ask", waits: true},
			{name: "deny", rule: rule("deny"), decision: "deny"},
			{name: "no rule", decision: "deny"},
			{name: "halted", rule: rule("allow"), decision: "halted", halt: true},
		} {
			t.Run(name+"/"+d.name, func(t *testing.T) {
				t.Parallel()
				r := startServer(t, `{"public_url":"`+publicURL+`"}`)
				r.put(map[string]string{"config/entity_registry/get": k.registryAnswer, "get_config": metricConfig})
				set := []string{readEverything}
				if d.rule != "" {
					set = append(set, d.rule)
				}
				r.setRules(t, set...)
				if d.halt {
					r.setHalt(t, true)
				}
				accessToken := r.authorize(t, "local")

				text, isError := r.callToolWith(t, accessToken, k.tool, k.args)
				ran := len(serviceCalls(r.home, k.serviceInCore)) == 1
				waits := strings.HasPrefix(text, "NOT RUN YET")
				if ran != d.runs || waits != d.waits || isError == (d.runs || d.waits) {
					t.Fatalf("ran %t, waits %t, isError %t: %s", ran, waits, isError, text)
				}
				if decision, _, _ := r.lastRecord(t, k.tool); decision != d.decision {
					t.Errorf("recorded as %q, want %q", decision, d.decision)
				}
			})
		}
	}
}

// A value tool on an entity whose integration forwards what it is told to
// other entities is refused before anything is sent, whatever the rules.
// No helper of ADR 0009 is provided by a forwarding integration; the
// stand-in's registry says template to build the case.
func TestServedValueToolOnAForwardingEntityIsRefused(t *testing.T) {
	t.Parallel()
	for name, k := range valueKinds() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			forwarding := platformKey.ReplaceAllString(k.registryAnswer, `"platform":"template"`)
			if forwarding == k.registryAnswer {
				t.Fatalf("the case names no integration: %s", k.registryAnswer)
			}
			r.put(map[string]string{"config/entity_registry/get": forwarding, "get_config": metricConfig})
			r.setRules(t, readEverything, controlEverything)
			accessToken := r.authorize(t, "local")

			text, isError := r.callToolWith(t, accessToken, k.tool, k.args)
			if !isError || len(serviceCalls(r.home, k.serviceInCore)) != 0 {
				t.Fatalf("isError = %t, Core received %v: %s", isError, serviceCalls(r.home, k.serviceInCore), text)
			}
			if decision, _, _ := r.lastRecord(t, k.tool); decision != "forwards" {
				t.Errorf("recorded as %q, want forwards", decision)
			}
		})
	}
}

// aimedElsewhere are service calls of input_number.set_value that act on
// more than the one decided entity input_number.m8, or on another.
func aimedElsewhere() map[string]map[string]any {
	call := func(fields map[string]any) map[string]any {
		out := map[string]any{"domain": "input_number", "service": "set_value"}
		for k, v := range fields {
			out[k] = v
		}
		return out
	}
	m8 := map[string]any{"entity_id": []string{"input_number.m8"}}
	return map[string]map[string]any{
		"no target":             call(nil),
		"another entity":        call(map[string]any{"target": map[string]any{"entity_id": []string{"input_number.cellar"}}}),
		"a second entity":       call(map[string]any{"target": map[string]any{"entity_id": []string{"input_number.m8", "input_number.cellar"}}}),
		"an area":               call(map[string]any{"target": map[string]any{"area_id": []string{"house"}}}),
		"a device beside":       call(map[string]any{"target": map[string]any{"entity_id": []string{"input_number.m8"}, "device_id": []string{"d1"}}}),
		"an area in the data":   call(map[string]any{"target": m8, "service_data": map[string]any{"value": 1, "area_id": "house"}}),
		"an entity in the data": call(map[string]any{"service_data": map[string]any{"value": 1, "entity_id": "input_number.cellar"}}),
	}
}

// The negative control of the guard below: sent over Core's connection as
// the composition root builds it, unconfined, every one of the calls
// reaches the stand-in.
func TestCallsAimedElsewhereReachAnUnconfinedCore(t *testing.T) {
	t.Parallel()
	home := provisiontest.NewHome(t)
	core := provision.NewCore(home.Core.URL, provision.Credential{RefreshToken: provisiontest.RefreshToken, ClientID: home.Core.URL + "/"})
	for name, params := range aimedElsewhere() {
		if err := core.Call(context.Background(), "call_service", params, nil); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if got := len(serviceCalls(home, "input_number.set_value")); got != len(aimedElsewhere()) {
		t.Fatalf("an unconfined Core received %d of %d", got, len(aimedElsewhere()))
	}
}

// A control tool, served as main builds the server, reaches Home Assistant
// only aimed at the entity the rules decided: its own service sent with
// any other target, or with a target in its service data, is refused at
// the connection (ADR 0009), though the tool swallows the refusal.
func TestServedControlToolActsOnlyOnTheDecidedEntity(t *testing.T) {
	t.Parallel()
	r := startServerIn(t, `{"public_url":"`+publicURL+`"}`, func(env *environment) {
		tools := catalog.All()
		for i := range tools {
			if tools[i].Name == "input_number_set_value" {
				tools[i].Handler = func(ctx context.Context, core catalog.Core, _ json.RawMessage) (json.RawMessage, error) {
					for _, params := range aimedElsewhere() {
						_ = core.Call(ctx, "call_service", params, nil)
					}
					return json.RawMessage(`{}`), nil
				}
			}
		}
		env.tools = tools
	})
	r.put(map[string]string{"config/entity_registry/get": valueKinds()["number"].registryAnswer})
	r.setRules(t, readEverything, controlEverything)
	accessToken := r.authorize(t, "local")

	text, isError := r.callToolWith(t, accessToken, "input_number_set_value", map[string]any{"entity_id": "input_number.m8", "value": 1})
	decision, _, result := r.lastRecord(t, "input_number_set_value")
	if !isError || decision != "undeclared_endpoint" || !strings.Contains(result, "aimed at other than the decided entities") {
		t.Fatalf("isError = %t, decision %q, result %q: %s", isError, decision, result, text)
	}
	if got := serviceCalls(r.home, "input_number.set_value"); len(got) != 0 {
		t.Fatalf("Home Assistant received %d calls aimed elsewhere: %s", len(got), got)
	}
	if slices.ContainsFunc(r.approvals(t), func(w waitingCall) bool { return w.Tool == "input_number_set_value" }) {
		t.Fatal("a refused call waits for an approval")
	}
}

// A temperature is approved in the unit Home Assistant reads it in: the
// gate reads the unit at every call, says it in the sentence, records it
// and binds the approval to it. An approval of 21.5 °C does not run once
// the instance is in °F; the call waits again, stated in °F. A unit the
// gate cannot read, or does not know, stops the call before anything
// waits or is sent (ADR 0011).
func TestServedTemperatureIsApprovedWithTheInstancesUnit(t *testing.T) {
	t.Parallel()
	args := map[string]any{"entity_id": "climate.m11", "temperature": json.Number("21.5")}
	climate := `{"labels":["airlock"],"platform":"demo","name":null,"original_name":"Test"}`
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.put(map[string]string{"config/entity_registry/get": climate, "get_config": metricConfig})
	r.setRules(t, readEverything, controlAirlock)
	accessToken := r.authorize(t, "local")

	if text, _ := r.callToolWith(t, accessToken, "climate_set_temperature", args); !strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("the call did not wait: %s", text)
	}
	waiting := r.approvals(t)
	if len(waiting) != 1 || waiting[0].Summary != "Set climate.m11 to 21.5 °C" {
		t.Fatalf("the page shows %+v", waiting)
	}
	if facts := r.lastFacts(t, "climate_set_temperature"); facts != "temperature_unit=°C" {
		t.Errorf("the record holds the facts %q", facts)
	}
	r.put(map[string]string{"get_config": usConfig})
	if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
		t.Fatalf("approve: status %d: %s", got.status, got.body)
	}
	text, _ := r.callToolWith(t, accessToken, "climate_set_temperature", args)
	if !strings.HasPrefix(text, "NOT RUN YET") || len(serviceCalls(r.home, "climate.set_temperature")) != 0 {
		t.Fatalf("the approval in °C ran in °F: %s", text)
	}
	if again := r.approvals(t); len(again) != 1 || again[0].Summary != "Set climate.m11 to 21.5 °F" {
		t.Fatalf("the page shows %+v, want the call stated in °F", again)
	}

	for name, answer := range map[string]func(){
		"unreadable": func() { r.home.CoreFail = map[string]string{"get_config": "unknown_error"} },
		"kelvin": func() {
			r.home.CoreFail = nil
			r.home.CoreResults["get_config"] = `{"unit_system":{"temperature":"K"}}`
		},
	} {
		r.home.Mu.Lock()
		answer()
		r.home.Mu.Unlock()
		other := map[string]any{"entity_id": "climate.m11", "temperature": json.Number("19")}
		text, isError := r.callToolWith(t, accessToken, "climate_set_temperature", other)
		decision, _, _ := r.lastRecord(t, "climate_set_temperature")
		if !isError || decision != "unresolved" || len(r.approvals(t)) != 1 || len(serviceCalls(r.home, "climate.set_temperature")) != 0 {
			t.Errorf("%s: isError %t, decision %q, %d waiting: %s", name, isError, decision, len(r.approvals(t)), text)
		}
	}
}

// Only a tool that declares the unit makes the gate read it, and no
// tool's own code reads it: the confined connection refuses get_config
// to every handler (TestServedToolsSendHomeAssistantOnlyWhatTheyDeclare).
func TestServedToolWithoutAFactReadsNoConfiguration(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.put(map[string]string{
		"config/entity_registry/get": `{"labels":["airlock"],"platform":"demo","name":null,"original_name":"Test"}`,
		"get_config":                 metricConfig,
	})
	r.setRules(t, readEverything, controlEverything)
	accessToken := r.authorize(t, "local")
	for _, call := range []struct {
		tool string
		args map[string]any
	}{
		{"climate_set_hvac_mode", map[string]any{"entity_id": "climate.m11", "hvac_mode": "heat"}},
		{"fan_set_percentage", map[string]any{"entity_id": "fan.m11", "percentage": 40}},
		{"climate_turn_off", map[string]any{"entity_id": "climate.m11"}},
	} {
		if text, isError := r.callToolWith(t, accessToken, call.tool, call.args); isError {
			t.Fatalf("%s: %s", call.tool, text)
		}
	}
	r.home.Mu.Lock()
	read := slices.Contains(r.home.CoreCommands, "get_config")
	r.home.Mu.Unlock()
	if read {
		t.Fatal("the gate read the configuration for a tool that does not declare it")
	}
	if _, isError := r.callToolWith(t, accessToken, "climate_set_temperature", map[string]any{"entity_id": "climate.m11", "temperature": 20}); isError {
		t.Fatal("climate_set_temperature refused")
	}
	r.home.Mu.Lock()
	read = slices.Contains(r.home.CoreCommands, "get_config")
	r.home.Mu.Unlock()
	if !read {
		t.Fatal("the gate did not read the unit for climate_set_temperature")
	}
}

// The integrations whose climate, humidifier or fan acts on other
// entities are stopped as forwarding: a generic thermostat or hygrostat
// switches the device the owner gave it, a fan group its members
// (ADR 0011).
func TestServedThermostatsAndFanGroupsAreRefusedAsForwarding(t *testing.T) {
	t.Parallel()
	for platform, call := range map[string]struct {
		tool, service string
		args          map[string]any
	}{
		"generic_thermostat": {"climate_set_temperature", "climate.set_temperature", map[string]any{"entity_id": "climate.m11", "temperature": 20}},
		"generic_hygrostat":  {"humidifier_turn_on", "humidifier.turn_on", map[string]any{"entity_id": "humidifier.m11"}},
		"group":              {"fan_set_percentage", "fan.set_percentage", map[string]any{"entity_id": "fan.m11", "percentage": 40}},
	} {
		t.Run(platform, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.put(map[string]string{
				"config/entity_registry/get": `{"labels":["airlock"],"platform":"` + platform + `","name":null,"original_name":"Test"}`,
				"get_config":                 metricConfig,
			})
			r.setRules(t, readEverything, controlEverything)
			accessToken := r.authorize(t, "local")
			text, isError := r.callToolWith(t, accessToken, call.tool, call.args)
			if decision, _, _ := r.lastRecord(t, call.tool); !isError || decision != "forwards" || len(serviceCalls(r.home, call.service)) != 0 {
				t.Fatalf("isError %t, decision %q: %s", isError, decision, text)
			}
		})
	}
}

// lastFacts returns what the last record of a call of the tool holds of
// the facts the gate read for it.
func (r *running) lastFacts(t *testing.T, tool string) string {
	t.Helper()
	facts := ""
	for line := range strings.Lines(r.auditText(t)) {
		var rec struct {
			Entry struct {
				Event, Tool, Facts string
			}
		}
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatal(err)
		}
		if rec.Entry.Event == "tool_call" && rec.Entry.Tool == tool {
			facts = rec.Entry.Facts
		}
	}
	return facts
}

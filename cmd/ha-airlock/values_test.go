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
		"none": {
			tool: "counter_increment", entity: "counter.m8",
			args:    map[string]any{"entity_id": "counter.m8"},
			english: "Increase counter.m8", de: "counter.m8 erhöhen",
			serviceInCore: "counter.increment", registryAnswer: entry("counter"),
		},
	}
}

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
			r.put(map[string]string{"config/entity_registry/get": k.registryAnswer})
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
				r.put(map[string]string{"config/entity_registry/get": k.registryAnswer})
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
			r.put(map[string]string{"config/entity_registry/get": forwarding})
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

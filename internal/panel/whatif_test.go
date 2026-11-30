// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/rules"
	"github.com/SukramJ/ha-airlock/internal/rulestore"
)

// A what-if is exactly what was asked or nothing: a request that is not
// one object with client, tool and object arguments is refused, and the
// forecaster is not asked. The control is the well-formed request.
func TestWhatIfRefusesARequestThatIsNotOne(t *testing.T) {
	t.Parallel()
	for body, want := range map[string]int{
		`{"client":"c","tool":"states_get","arguments":{}}`:                     http.StatusOK,
		`{"client":"c","tool":"states_get","arguments":{"entity_ids":["a.b"]}}`: http.StatusOK,
		`{}`:                                 http.StatusBadRequest,
		`{"client":"c","arguments":{}}`:      http.StatusBadRequest,
		`{"client":"c","tool":"states_get"}`: http.StatusBadRequest,
		`{"client":"c","tool":"states_get","arguments":null}`:                  http.StatusBadRequest,
		`{"client":"c","tool":"states_get","arguments":[]}`:                    http.StatusBadRequest,
		`{"client":"c","tool":"states_get","arguments":"{}"}`:                  http.StatusBadRequest,
		`{"client":"c","tool":"states_get","arguments":{},"profile":"remote"}`: http.StatusBadRequest,
		`{"client":"c","tool":"states_get","arguments":{}}{"client":"c"}`:      http.StatusBadRequest,
		`not json`: http.StatusBadRequest,
		`{"client":"","tool":"states_get","arguments":{}}`:                                           http.StatusBadRequest,
		`{"client":"other","tool":"states_get","arguments":{}}`:                                      http.StatusNotFound,
		`{"client":"c","tool":"states_get","arguments":{"x":"` + strings.Repeat("a", 70<<10) + `"}}`: http.StatusRequestEntityTooLarge,
	} {
		f := newFixture(t, rulestore.View{Hash: "h"}, false)
		status, _, data := f.do(t, f.admin(), http.MethodPost, "/api/v1/what-if", "application/json", strings.NewReader(body))
		if status != want {
			t.Errorf("%.80s: status %d, want %d: %s", body, status, want, data)
		}
		if asked := f.forecast.tool != ""; asked != (want == http.StatusOK) {
			t.Errorf("%.80s: forecaster asked: %t", body, asked)
		}
	}
}

// The answer says what the forecast says, read as a cell of the in-force
// view, for the caller the grant names, with the tool's tier and class
// from the catalogue the gate is given.
func TestWhatIfShowsTheForecast(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{Hash: "h"}, false)
	f.forecast.forecast = gate.Forecast{
		Halted:   true,
		Verdict:  gate.Verdict{Effect: rules.Deny},
		Decision: "forwards", Rules: nil,
		Result: "refused: switch.x passes control on", Stopped: true, Message: "told the client",
	}
	status, _, data := f.do(t, f.admin(), http.MethodPost, "/api/v1/what-if", "application/json",
		strings.NewReader(`{"client":"c","tool":"switch_turn_on","arguments":{"entity_id":"switch.x"}}`))
	if status != http.StatusOK {
		t.Fatalf("status %d: %s", status, data)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	tool, _ := catalog.Lookup("switch_turn_on")
	want := map[string]any{
		"rules_hash": "h", "halted": true, "effect": "deny", "stop": "forwards", "rules": []any{},
		"refusal": "refused: switch.x passes control on", "needs_approval": false, "no_match": false, "raised": false,
		"client": map[string]any{"id": "c", "profile": "local"},
		"tool":   map[string]any{"name": "switch_turn_on", "tier": string(tool.Tier), "class": string(tool.Class)},
	}
	for k, v := range want {
		if gotJSON, wantJSON := mustJSON(t, got[k]), mustJSON(t, v); gotJSON != wantJSON {
			t.Errorf("%s: %s, want %s", k, gotJSON, wantJSON)
		}
	}
	if _, ok := got["message"]; ok || strings.Contains(string(data), "told the client") || strings.Contains(string(data), "entity_id") {
		t.Errorf("the answer carries more than the forecast's record: %s", data)
	}
	if f.forecast.caller != (rules.Caller{Profile: "local", Client: "c"}) || string(f.forecast.args) != `{"entity_id":"switch.x"}` {
		t.Errorf("asked for %+v with %s", f.forecast.caller, f.forecast.args)
	}

	// A call that goes on carries no stop and no refusal.
	f.forecast.forecast = gate.Forecast{
		Verdict: gate.Verdict{Effect: rules.Ask}, Decision: "ask", Rules: []string{"r"}, NeedsApproval: true, Object: "light.x",
	}
	_, _, data = f.do(t, f.admin(), http.MethodPost, "/api/v1/what-if", "application/json",
		strings.NewReader(`{"client":"c","tool":"entity_update","arguments":{}}`))
	if s := string(data); strings.Contains(s, `"stop"`) || strings.Contains(s, `"refusal"`) ||
		!strings.Contains(s, `"needs_approval":true`) || !strings.Contains(s, `"object":"light.x"`) || !strings.Contains(s, `"rules":["r"]`) {
		t.Errorf("a call that goes on: %s", data)
	}
}

// The tool list is the catalogue the gate is given, each with its tier,
// class and argument schema.
func TestToolListIsTheCatalogue(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{Hash: "h"}, false)
	status, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/tools", "", nil)
	var got struct {
		Tools []struct {
			Name, Title, Tier, Class string
			InputSchema              json.RawMessage `json:"input_schema"`
		}
	}
	if err := json.Unmarshal(data, &got); err != nil || status != http.StatusOK {
		t.Fatalf("status %d: %v: %s", status, err, data)
	}
	all := catalog.All()
	if len(got.Tools) != len(all) {
		t.Fatalf("%d tools, the catalogue has %d", len(got.Tools), len(all))
	}
	for i := range all {
		g, w := got.Tools[i], all[i]
		if g.Name != w.Name || g.Title != w.Title || g.Tier != string(w.Tier) || g.Class != string(w.Class) ||
			mustJSON(t, g.InputSchema) != mustJSON(t, w.InputSchema) {
			t.Errorf("tool %d: %+v, want %s", i, g, w.Name)
		}
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	if raw, ok := v.(json.RawMessage); ok {
		var decoded any
		if err := json.Unmarshal(raw, &decoded); err != nil {
			t.Fatal(err)
		}
		v = decoded
	}
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

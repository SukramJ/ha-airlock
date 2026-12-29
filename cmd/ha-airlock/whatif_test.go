// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/provision/provisiontest"
)

// shownWhatIf is the page's answer to a what-if.
type shownWhatIf struct {
	RulesHash string `json:"rules_hash"`
	Client    struct {
		ID      string `json:"id"`
		Profile string `json:"profile"`
	} `json:"client"`
	Tool struct {
		Name  string `json:"name"`
		Tier  string `json:"tier"`
		Class string `json:"class"`
	} `json:"tool"`
	Halted        bool     `json:"halted"`
	Effect        string   `json:"effect"`
	Rules         []string `json:"rules"`
	NoMatch       bool     `json:"no_match"`
	Raised        bool     `json:"raised"`
	Stop          string   `json:"stop"`
	Refusal       string   `json:"refusal"`
	NeedsApproval bool     `json:"needs_approval"`
	InSession     bool     `json:"in_session"`
	Filtered      bool     `json:"filtered"`
	Object        string   `json:"object"`
}

// whatIf asks the running server's page what the gate would do with a
// call of the tool by the test client.
func (r *running) whatIf(t *testing.T, tool string, args any) shownWhatIf {
	t.Helper()
	body, err := json.Marshal(map[string]any{"client": testClientID, "tool": tool, "arguments": args})
	if err != nil {
		t.Fatal(err)
	}
	got := r.apiSend(t, http.MethodPost, "/api/v1/what-if", string(body), "admin-user-id", "system-admin", r.pageToken(t))
	var out shownWhatIf
	if got.status != http.StatusOK {
		t.Fatalf("what-if: status %d: %s", got.status, got.body)
	}
	if err := json.Unmarshal([]byte(got.body), &out); err != nil {
		t.Fatalf("what-if: %v: %s", err, got.body)
	}
	return out
}

// registryEntry is an entity registry entry with the airlock label.
func registryEntry(id, platform, device, area string) string {
	return `{"entity_id":"` + id + `","labels":["airlock"],"device_id":` + device + `,"area_id":` + area + `,"platform":"` + platform +
		`","name":null,"original_name":"X","icon":null,"device_class":null,"original_device_class":null,"entity_category":null}`
}

// The page's what-if says what the gate records: on the server as main
// builds it, the forecast for a call is, case by case, the decision, the
// rules and the refusal the audit record of the same call holds when it
// is made right after — the stops before the rules, a refused argument, a
// change's plan and its checks included. A call that goes on is one that
// waits for the owner where the forecast says it needs an approval.
func TestServedWhatIfSaysWhatTheGateRecords(t *testing.T) {
	t.Parallel()
	const (
		all      = `{}`
		local    = `{"profile":"local"}`
		switches = `{"domains":["switch"]}`
		labelled = `{"labels":["airlock"]}`
		appOwns  = `[{"id":"app","area_id":null,"labels":[],"parent_device_id":null,"identifiers":[["hassio","` +
			provisiontest.AppSlug + `"]]}]`
		areas = `[{"area_id":"kitchen","name":"Kitchen","floor_id":null,"labels":[],"aliases":[],"icon":null,"picture":null},` +
			`{"area_id":"den","name":"Den","floor_id":null,"labels":[],"aliases":[],"icon":null,"picture":null}]`
	)
	turnOn := map[string]string{"entity_id": "switch.x"}
	for name, c := range map[string]struct {
		rules            []string
		entity           string // switch.x where empty
		platform, device string
		devices          string
		results          map[string]string
		tool             string
		args             any
		// want is the decision the record holds: the effect, or the stop.
		want     string
		approval bool
		// list is a tool whose items the filter decides after it runs.
		list bool
	}{
		"allow": {
			rules: []string{rule("on", local, switches, "control", "allow")}, tool: "switch_turn_on", args: turnOn, want: "allow",
		},
		"ask": {
			rules: []string{rule("ask", local, switches, "control", "ask")}, tool: "switch_turn_on", args: turnOn,
			want: "ask", approval: true,
		},
		"deny": {
			rules: []string{rule("on", local, switches, "control", "allow"), rule("not-airlock", all, labelled, "control", "deny")},
			tool:  "switch_turn_on", args: turnOn, want: "deny",
		},
		"no match": {tool: "switch_turn_on", args: turnOn, want: "deny"},
		"group": {
			rules: []string{rule("on", local, switches, "control", "allow")}, platform: "group",
			tool: "switch_turn_on", args: turnOn, want: "forwards",
		},
		"own App": {
			rules: []string{rule("on", local, switches, "control", "allow")}, device: `"app"`, devices: appOwns,
			tool: "switch_turn_on", args: turnOn, want: "own_app",
		},
		"a switch tool on a light": {
			rules: []string{rule("on", local, everything, "control", "allow")}, entity: "light.x",
			tool: "switch_turn_on", args: map[string]string{"entity_id": "light.x"}, want: "invalid_arguments",
		},
		"an entity moved into a denied area": {
			rules:   []string{opens("entity", everything), rule("no-den", all, `{"areas":["den"]}`, "configure:entity", "deny")},
			results: map[string]string{"config/area_registry/list": areas, "config/floor_registry/list": `[]`},
			tool:    "entity_update", args: map[string]string{"entity_id": "switch.x", "area_id": "den"}, want: "deny",
		},
		"a change asks": {
			rules: []string{opens("entity", everything)},
			tool:  "entity_update", args: map[string]string{"entity_id": "switch.x", "name": "Y"}, want: "ask", approval: true,
		},
		"a helper kept in YAML": {
			rules: []string{opens("helper", `{"domains":["input_boolean"]}`)}, entity: "input_boolean.x", platform: "input_boolean",
			results: map[string]string{"input_boolean/list": `[]`},
			tool:    "input_boolean_update", args: map[string]string{"entity_id": "input_boolean.x", "name": "Y"}, want: "ask",
		},
		// The forecast reads the unit the sentence needs, as the call does
		// (ADR 0011).
		"a temperature asks": {
			rules: []string{rule("ask", local, `{"domains":["climate"]}`, "control", "ask")}, entity: "climate.x",
			results: map[string]string{"get_config": metricConfig},
			tool:    "climate_set_temperature", args: map[string]any{"entity_id": "climate.x", "temperature": 21}, want: "ask", approval: true,
		},
		"a list": {tool: "states_get", args: map[string][]string{"entity_ids": {"switch.x"}}, want: "allow", list: true},
		"a list that hides the item": {
			rules: []string{rule("hide", all, labelled, "read", "deny")},
			tool:  "states_get", args: map[string][]string{"entity_ids": {"switch.x"}}, want: "allow", list: true,
		},
		"a label a rule names": {
			rules:   []string{opens("label", everything), opens("area", labelled)},
			results: map[string]string{"config/label_registry/list": labels},
			tool:    "label_update", args: map[string]string{"label_id": "airlock", "name": "Open"}, want: "rule_label",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			id := cmpOr(c.entity, "switch.x")
			e := registryEntry(id, cmpOr(c.platform, "demo"), cmpOr(c.device, "null"), "null")
			results := map[string]string{
				"config/device_registry/list":        cmpOr(c.devices, "[]"),
				"config/entity_registry/get":         e,
				"config/entity_registry/get_entries": `{"` + id + `":` + e + `}`,
				"config/entity_registry/list":        `[` + e + `]`,
				"get_states":                         `[{"entity_id":"` + id + `","state":"off","attributes":{}}]`,
			}
			for k, v := range c.results {
				results[k] = v
			}
			r := startRegistryServer(t, c.rules, results, nil)
			accessToken := r.authorize(t, "local")

			shown := r.whatIf(t, c.tool, c.args)
			text, _ := r.callToolWith(t, accessToken, c.tool, c.args)
			decision, ruleIDs, result := r.lastRecord(t, c.tool)

			said := cmpOr(shown.Stop, shown.Effect)
			if shown.Filtered != c.list {
				t.Fatalf("filtered is %t for %s", shown.Filtered, c.tool)
			}
			if shown.Filtered {
				// The list runs; its record names what decided the items.
				if shown.Refusal != "" || (decision != "allow" && decision != "filtered") || strings.HasPrefix(result, "withheld") {
					t.Fatalf("the page foresees a list that runs (%+v), the gate recorded %s: %s", shown, decision, result)
				}
				if said != c.want {
					t.Fatalf("the page foresees %s, want %s", said, c.want)
				}
				return
			}
			if !sameAsRecord(shownCell{Effect: shown.Effect, Rules: shown.Rules, Stop: shown.Stop}, decision, ruleIDs) {
				t.Fatalf("the page foresees %s by %v, the gate recorded %s by %v (%s)", said, shown.Rules, decision, ruleIDs, text)
			}
			switch {
			case shown.Refusal != "" && shown.Refusal != result:
				t.Fatalf("the page foresees the refusal %q, the record holds %q", shown.Refusal, result)
			case shown.Refusal == "" && shown.NeedsApproval && result != "waiting for approval":
				t.Fatalf("the page foresees an approval, the record holds %q", result)
			case shown.Refusal == "" && !shown.NeedsApproval && (strings.HasPrefix(result, "refused") || strings.HasPrefix(result, "error")):
				t.Fatalf("the page foresees a run, the record holds %q", result)
			}
			if said != c.want || shown.NeedsApproval != c.approval {
				t.Fatalf("the page foresees %s, approval %t, refusal %q; want %s, approval %t", said, shown.NeedsApproval, shown.Refusal,
					c.want, c.approval)
			}
			if shown.Client.ID != testClientID || shown.Client.Profile != "local" || shown.RulesHash == "" ||
				shown.Tool.Name != c.tool || shown.Tool.Tier == "" || shown.Tool.Class == "" {
				t.Fatalf("the forecast is not the client's call: %+v", shown)
			}
		})
	}
}

// lastRulesHash returns the rules_hash of the last record of a call of the
// tool.
func (r *running) lastRulesHash(t *testing.T, tool string) string {
	t.Helper()
	hash, found := "", false
	for line := range strings.Lines(r.auditText(t)) {
		var rec struct {
			Entry struct {
				Event, Tool string
				RulesHash   string `json:"rules_hash"`
			}
		}
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatal(err)
		}
		if rec.Entry.Event == "tool_call" && rec.Entry.Tool == tool {
			hash, found = rec.Entry.RulesHash, true
		}
	}
	if !found {
		t.Fatalf("no call of %s is recorded", tool)
	}
	return hash
}

// Every tool call's record names the rule set it was decided under: on the
// server as main builds it, the record of a call holds the rules_hash the
// what-if of the same call names, for an allowed call and for a refused
// one. After the owner changes the rules, both name the new set: a record
// that kept the old hash, or one constant hash, would fail here.
func TestServedToolCallRecordNamesTheRuleSetItWasDecidedUnder(t *testing.T) {
	t.Parallel()
	turnOn := map[string]string{"entity_id": "switch.x"}
	e := registryEntry("switch.x", "demo", "null", "null")
	r := startRegistryServer(t, []string{rule("on", `{"profile":"local"}`, `{"domains":["switch"]}`, "control", "allow")}, map[string]string{
		"config/device_registry/list":        "[]",
		"config/entity_registry/get":         e,
		"config/entity_registry/get_entries": `{"switch.x":` + e + `}`,
		"config/entity_registry/list":        `[` + e + `]`,
		"get_states":                         `[{"entity_id":"switch.x","state":"off","attributes":{}}]`,
	}, nil)
	accessToken := r.authorize(t, "local")

	before := r.whatIf(t, "switch_turn_on", turnOn)
	r.callToolWith(t, accessToken, "switch_turn_on", turnOn)
	if decision, _, _ := r.lastRecord(t, "switch_turn_on"); decision != "allow" || before.RulesHash == "" {
		t.Fatalf("the allowed call: decision %s, what-if hash %q", decision, before.RulesHash)
	}
	if got := r.lastRulesHash(t, "switch_turn_on"); got != before.RulesHash {
		t.Fatalf("the record names the set %q, the what-if %q", got, before.RulesHash)
	}

	r.setRules(t, readEverything)
	after := r.whatIf(t, "switch_turn_on", turnOn)
	r.callToolWith(t, accessToken, "switch_turn_on", turnOn)
	if decision, _, _ := r.lastRecord(t, "switch_turn_on"); decision != "deny" || after.RulesHash == before.RulesHash {
		t.Fatalf("the refused call: decision %s, what-if hash %q unchanged by the new rules", decision, after.RulesHash)
	}
	if got := r.lastRulesHash(t, "switch_turn_on"); got != after.RulesHash {
		t.Fatalf("after the change the record names the set %q, the what-if %q", got, after.RulesHash)
	}
}

// A what-if runs nothing: on the server as main builds it, what-ifs of a
// call the rules allow and of changes that would wait for the owner leave
// the audit log as it was, call no service, send Home Assistant no
// command that writes, park nothing on the sidebar page, and do not count
// against the client's allowance — the real call after more what-ifs
// than the allowance holds still runs, and is the control: it calls the
// service the what-ifs did not.
func TestServedWhatIfRunsNothing(t *testing.T) {
	t.Parallel()
	e := registryEntry("switch.x", "demo", "null", "null")
	r := startRegistryServer(t, []string{
		rule("on", `{"profile":"local"}`, `{"domains":["switch"]}`, "control", "allow"), opens("entity", everything),
	}, map[string]string{
		"config/device_registry/list":        `[]`,
		"config/entity_registry/get":         e,
		"config/entity_registry/get_entries": `{"switch.x":` + e + `}`,
		"config/entity_registry/list":        `[` + e + `]`,
		"get_states":                         `[{"entity_id":"switch.x","state":"off","attributes":{}}]`,
	}, nil)
	accessToken := r.authorize(t, "local")
	before := r.auditText(t)
	// Starting and approving the client notify the owner; that is before.
	r.home.Mu.Lock()
	servicesBefore, commandsBefore := len(r.home.Services), len(r.home.CoreCommands)
	r.home.Mu.Unlock()

	// The gate allows 60 calls a minute for a local client and refills one
	// a second: 90 what-ifs exhaust it however slowly they run, were they
	// counted.
	for i := range 90 {
		var shown shownWhatIf
		if i%2 == 0 {
			shown = r.whatIf(t, "switch_turn_on", map[string]string{"entity_id": "switch.x"})
		} else {
			shown = r.whatIf(t, "entity_update", map[string]string{"entity_id": "switch.x", "name": "Y"})
		}
		if shown.Refusal != "" {
			t.Fatalf("what-if %d is refused: %+v", i, shown)
		}
	}
	if after := r.auditText(t); after != before {
		t.Fatalf("what-ifs wrote to the audit log:\n%s", strings.TrimPrefix(after, before))
	}
	if len(r.approvals(t)) != 0 {
		t.Fatal("a what-if waits on the sidebar page")
	}
	r.home.Mu.Lock()
	// The watcher's first look at the registries takes its notice away, and
	// can end only now.
	services := slices.DeleteFunc(slices.Clone(r.home.Services[servicesBefore:]), func(s string) bool {
		return s == "persistent_notification.dismiss "+provisiontest.OpenedNotice
	})
	var writes []string
	for _, command := range r.home.CoreCommands[commandsBefore:] {
		if command != "get_states" && !strings.HasSuffix(command, "/list") && !strings.HasSuffix(command, "/get") &&
			!strings.HasSuffix(command, "/get_entries") && !strings.HasSuffix(command, "/list_composite_splits") {
			writes = append(writes, command)
		}
	}
	r.home.Mu.Unlock()
	if len(services) != 0 || len(writes) != 0 {
		t.Fatalf("what-ifs called %v and sent %v", services, writes)
	}

	if text, isError := r.callToolWith(t, accessToken, "switch_turn_on", map[string]string{"entity_id": "switch.x"}); isError {
		t.Fatalf("the real call after the what-ifs: %s", text)
	}
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	if !slices.Contains(r.home.Services, "switch.turn_on") {
		t.Fatalf("the real call did not run: %v", r.home.Services)
	}
}

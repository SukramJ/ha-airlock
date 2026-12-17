// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/provision/provisiontest"
)

const (
	// automationKey is the key of the stored automation automation.evening.
	automationKey = "1700000000000"
	// storedAutomationEntry is its registry entry.
	storedAutomationEntry = `{"entity_id":"automation.evening","labels":[],"device_id":null,"area_id":null,"platform":"automation",` +
		`"unique_id":"` + automationKey + `","name":null,"original_name":"Evening","icon":null,"device_class":null,` +
		`"original_device_class":null,"entity_category":null}`
	readAutomation = `{"id":"read-automation","name":"Read automation","enabled":true,"clients":{},` +
		`"subject":{"entities":["automation.evening"]},"except":{},"classes":["read"],"effect":"allow"}`
)

// automationRules is the rule set of the automation tests.
var automationRules = []string{readAirlock, readAutomation, readDenied, opens("automation", everything), sceneControl, sceneDenied, groupAllowed}

// lightOn is a state trigger on the entity turning on.
func lightOn(entity string) map[string]any {
	return map[string]any{"trigger": "state", "entity_id": entity, "to": "on"}
}

// automationConfig is the stored automation under automationKey with the
// given triggers and actions, as Core holds it: with its id.
func automationConfig(t *testing.T, triggers, actions []any) string {
	t.Helper()
	out, err := json.Marshal(map[string]any{"id": automationKey, "alias": "Evening", "triggers": triggers, "actions": actions})
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// startAutomationServer starts the server with the automation store
// holding the given automations by key, and the registries of the scene
// tests beside the automation automation.evening and the entities a
// trigger reads.
func startAutomationServer(t *testing.T, stored map[string]string, change func(*environment)) (r *running, accessToken string) {
	t.Helper()
	r = startServerIn(t, `{"public_url":"`+publicURL+`"}`, change)
	entities := sceneEntities("null")
	entities["automation.evening"] = storedAutomationEntry
	entities["sensor.level"] = sceneEntity("sensor.level", "demo", "null", "null", "null", "airlock")
	entities["person.anna"] = sceneEntity("person.anna", "person", "null", "null", "null", "airlock")
	// Entities Home Assistant knows neither in its registry nor in its
	// states: Core answers null for each (config/entity_registry/get_entries).
	for _, id := range []string{"light.nowhere", "input_number.nowhere", "input_datetime.nowhere", "zone.nowhere"} {
		entities[id] = "null"
	}
	listed := make([]string, 0, len(entities))
	for id, e := range entities {
		listed = append(listed, `"`+id+`":`+e)
	}
	slices.Sort(listed)
	r.home.Mu.Lock()
	r.home.Automations = stored
	r.home.CoreResults["config/entity_registry/list"] = "[" + storedAutomationEntry + "]"
	r.home.CoreResults["config/entity_registry/get"] = storedAutomationEntry
	r.home.CoreResults["config/entity_registry/get_entries"] = "{" + strings.Join(listed, ",") + "}"
	r.home.CoreResults["config/device_registry/list"] = `[{"id":"app","area_id":null,"labels":[],"parent_device_id":null,` +
		`"identifiers":[["hassio","` + provisiontest.AppSlug + `"]]}]`
	r.home.CoreResults["get_states"] = `[{"entity_id":"light.g","state":"on","attributes":{"entity_id":["light.allowed"]}},` +
		`{"entity_id":"light.g_free","state":"on","attributes":{"entity_id":["light.allowed"]}},` +
		`{"entity_id":"light.allowed","state":"on","attributes":{}}]`
	r.home.Mu.Unlock()
	r.setRules(t, automationRules...)
	accessToken = r.authorize(t, "local")
	return r, accessToken
}

func (r *running) automationPosts() []string {
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	return slices.Clone(r.home.AutomationBodies)
}

func (r *running) putAutomation(stored string) {
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	r.home.Automations[automationKey] = stored
}

func (r *running) storedAutomations() map[string]string {
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	return maps.Clone(r.home.Automations)
}

// automationWay is one way a trigger or a step reaches an automation's
// write; named says whether the arguments gave it.
type automationWay struct {
	name, tool, stored string
	args               map[string]any
	named              bool
}

// automationWays are the three ways a trigger (key triggers) or a step
// (key actions) reaches a write: a creation that gives it, an update that
// gives it, and an update of the name alone on a stored automation that
// holds it.
func automationWays(t *testing.T, key string, item map[string]any) []automationWay {
	t.Helper()
	triggers, actions := []any{lightOn("light.allowed")}, []any{turnOn("light.allowed")}
	plain := automationConfig(t, triggers, actions)
	holding := automationConfig(t, []any{item}, actions)
	if key == "actions" {
		holding = automationConfig(t, triggers, []any{item})
	}
	create := map[string]any{"name": "Night", "triggers": triggers, "actions": actions}
	create[key] = []any{item}
	return []automationWay{
		{"create", "automation_create", plain, create, true},
		{"update naming it", "automation_update", plain, map[string]any{"entity_id": "automation.evening", key: []any{item}}, true},
		{"update of the name", "automation_update", holding, map[string]any{"entity_id": "automation.evening", "name": "Late"}, false},
	}
}

// refusedAutomation asserts that the last call of way was refused with the
// decision, an audit record that names the place and the reason, nothing
// waiting and nothing written.
func (r *running) refusedAutomation(t *testing.T, way automationWay, decision, place, reason, text string, isError bool) {
	t.Helper()
	got, _, result := r.lastRecord(t, way.tool)
	if !isError || strings.HasPrefix(text, "NOT RUN YET") {
		t.Errorf("%s: the call was not refused: isError = %t, %s", way.name, isError, text)
	}
	// The client learns the place of what it gave, never what only the
	// stored automation holds.
	if way.named != strings.Contains(text, place) {
		t.Errorf("%s: the client is told %q; naming the place %s: %t", way.name, text, place, way.named)
	}
	if got != decision || !strings.Contains(result, place) || !strings.Contains(result, reason) {
		t.Errorf("%s: the record says %q, %q; want %q naming %s and %q", way.name, got, result, decision, place, reason)
	}
	if waiting := r.approvals(t); len(waiting) != 0 {
		t.Errorf("%s: a refused automation waits for the owner: %+v", way.name, waiting)
	}
	if posted := r.automationPosts(); len(posted) != 0 {
		t.Errorf("%s: Home Assistant was sent an automation: %v", way.name, posted)
	}
	if now := r.storedAutomations(); len(now) != 1 || now[automationKey] != way.stored {
		t.Errorf("%s: the store changed: %v", way.name, now)
	}
}

// An automation that holds what the check does not read is refused before
// anything waits for the owner, as a creation and as an update that gives
// it, and as an update of the name of a stored automation that holds it:
// a trigger off the seven platforms, a trigger with variables, a wait for
// such a trigger, a service of the Never list, an automation as a target.
// Each row's reason is its own (ADR 0008, row 5 of Guards).
func TestServedAutomationWriteRefusesWhatItCannotRead(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		key           string
		item          map[string]any
		place, reason string
	}{
		"webhook trigger":  {"triggers", map[string]any{"trigger": "webhook", "webhook_id": "x"}, "triggers[0].trigger", "webhook trigger"},
		"event trigger":    {"triggers", map[string]any{"trigger": "event", "event_type": "x"}, "triggers[0].trigger", "event trigger"},
		"template trigger": {"triggers", map[string]any{"trigger": "template", "value_template": "true"}, "triggers[0].trigger", "template trigger"},
		"new-style sun":    {"triggers", map[string]any{"trigger": "sun.sunrise"}, "triggers[0].trigger", "integration.trigger"},
		"variables": {
			"triggers",
			map[string]any{"trigger": "state", "entity_id": "light.allowed", "variables": map[string]any{"x": 1}},
			"triggers[0].variables", "variables feed templates",
		},
		"wait for a webhook": {
			"actions",
			map[string]any{"wait_for_trigger": []any{map[string]any{"trigger": "webhook", "webhook_id": "x"}}},
			"actions[0].wait_for_trigger[0].trigger", "webhook trigger",
		},
		"shell command": {
			"actions",
			map[string]any{"action": "shell_command.wipe", "target": map[string]any{"entity_id": "shell_command.wipe"}},
			"actions[0].action", "never calls this service",
		},
		// A call of another automation is followed only without data
		// (ADR 0029).
		"automation with data": {
			"actions",
			map[string]any{"action": "automation.trigger", "target": map[string]any{"entity_id": "automation.x"}, "data": map[string]any{"skip_condition": false}},
			`actions[0].data["skip_condition"]`, "only without data",
		},
		// A source is answered from the player's list (ADR 0030): one
		// that is a template cannot be.
		"source": {
			"actions",
			map[string]any{"action": "media_player.select_source", "target": map[string]any{"entity_id": "media_player.x"}, "data": map[string]any{"source": "{{ 'TV' }}"}},
			`actions[0].data["source"]`, "a template is not accepted",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r, accessToken := startAutomationServer(t, map[string]string{}, nil)
			for _, way := range automationWays(t, c.key, c.item) {
				r.putAutomation(way.stored)
				text, isError := r.callToolWith(t, accessToken, way.tool, way.args)
				r.refusedAutomation(t, way, "content_refused", c.place, c.reason, text, isError)
			}
		})
	}
}

// What only the store holds — a blueprint, the old key trigger — refuses
// an update of the name alone, and the client is not told where.
func TestServedAutomationWriteRefusesWhatOnlyTheStoreHolds(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		stored        string
		place, reason string
	}{
		"blueprint": {
			`{"id":"` + automationKey + `","alias":"Evening","use_blueprint":{"path":"motion_light.yaml","input":{}}}`,
			"use_blueprint", "inputs are substituted",
		},
		"old key": {
			`{"id":"` + automationKey + `","alias":"Evening","trigger":[{"trigger":"state","entity_id":"light.allowed"}],"actions":[]}`,
			"trigger", "old key trigger",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r, accessToken := startAutomationServer(t, map[string]string{automationKey: c.stored}, nil)
			way := automationWay{"update of the name", "automation_update", c.stored, map[string]any{"entity_id": "automation.evening", "name": "Late"}, false}
			text, isError := r.callToolWith(t, accessToken, way.tool, way.args)
			r.refusedAutomation(t, way, "content_refused", c.place, c.reason, text, isError)
			if !strings.Contains(text, "what Home Assistant holds of it already") {
				t.Errorf("the client is told %q, want the stored refusal", text)
			}
		})
	}
}

// Every entity an automation names is decided: what its triggers, its
// conditions and its waits read for read, what its actions switch for
// control, each in the order lock minimum, unknown entity, rules. One
// refusal refuses the automation.
func TestServedAutomationWriteDecidesEveryEntityItNames(t *testing.T) {
	t.Parallel()
	numeric := func(above string) map[string]any {
		return map[string]any{"trigger": "numeric_state", "entity_id": "sensor.level", "above": above}
	}
	for name, c := range map[string]struct {
		key             string
		item            map[string]any
		decision, place string
	}{
		"trigger denied":    {"triggers", lightOn("light.denied"), "deny", "triggers[0].entity_id"},
		"trigger unmatched": {"triggers", lightOn("light.unmatched"), "deny", "triggers[0].entity_id"},
		"trigger lock":      {"triggers", map[string]any{"trigger": "state", "entity_id": "lock.x", "to": "unlocked"}, "lock_minimum", "triggers[0].entity_id"},
		"trigger unknown":   {"triggers", lightOn("light.nowhere"), "unknown_entity", "triggers[0].entity_id"},
		"threshold":         {"triggers", numeric("input_number.nowhere"), "unknown_entity", "triggers[0].above"},
		"time at":           {"triggers", map[string]any{"trigger": "time", "at": "input_datetime.nowhere"}, "unknown_entity", "triggers[0].at"},
		"zone":              {"triggers", map[string]any{"trigger": "zone", "entity_id": "person.anna", "zone": "zone.nowhere"}, "unknown_entity", "triggers[0].zone"},
		"wait for trigger": {
			"actions",
			map[string]any{"wait_for_trigger": []any{lightOn("light.denied")}},
			"deny",
			"actions[0].wait_for_trigger[0].entity_id",
		},
		"control denied":        {"actions", turnOn("light.denied"), "deny", "actions[0].target.entity_id"},
		"control unmatched":     {"actions", turnOn("light.unmatched"), "deny", "actions[0].target.entity_id"},
		"control forwards":      {"actions", turnOn("light.g"), "forwards", "actions[0].target.entity_id"},
		"control group no rule": {"actions", turnOn("light.g_free"), "deny", "actions[0].target.entity_id"},
		"control own app": {
			"actions",
			map[string]any{"action": "switch.turn_on", "target": map[string]any{"entity_id": "switch.ha_airlock_running"}},
			"own_app", "actions[0].target.entity_id",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r, accessToken := startAutomationServer(t, map[string]string{}, nil)
			for _, way := range automationWays(t, c.key, c.item) {
				r.putAutomation(way.stored)
				text, isError := r.callToolWith(t, accessToken, way.tool, way.args)
				r.refusedAutomation(t, way, c.decision, c.place, ": ", text, isError)
			}
		})
	}
}

// An automation decided when it was parked is decided again when it is
// repeated: a rule tightened in between refuses it, though it was
// approved, and nothing is written.
func TestServedAutomationApprovedIsDecidedAgainWhenRepeated(t *testing.T) {
	t.Parallel()
	r, accessToken := startAutomationServer(t, map[string]string{}, nil)
	args := map[string]any{"name": "Night", "triggers": []any{lightOn("light.hidden")}, "actions": []any{turnOn("light.allowed")}}
	if text, _ := r.callToolWith(t, accessToken, "automation_create", args); !strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("before the approval: %s", text)
	}
	waiting := r.approvals(t)
	if len(waiting) != 1 {
		t.Fatalf("%d waiting", len(waiting))
	}
	r.setRules(t, append(slices.Clone(automationRules), strings.ReplaceAll(readDenied, "denied", "hidden"))...)
	if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
		t.Fatalf("approve: status %d: %s", got.status, got.body)
	}
	text, isError := r.callToolWith(t, accessToken, "automation_create", args)
	if decision, _, _ := r.lastRecord(t, "automation_create"); !isError || decision != "deny" || len(r.automationPosts()) != 0 {
		t.Fatalf("after the approval: isError = %t, decision %q, posts %v: %s", isError, decision, r.automationPosts(), text)
	}
}

// The control of the guards above: an automation whose every entity the
// rules open waits for the owner with each entity, what the automation does
// with it and the rule that decided it, and the note; once approved and
// repeated, Home Assistant is sent exactly the approved state, without an
// id, the store holds one item under the key, and the page takes it back.
func TestServedAutomationWritePostsTheApprovedStateAndIsUndone(t *testing.T) {
	t.Parallel()
	stored := automationConfig(t, []any{lightOn("light.allowed")}, []any{turnOn("light.allowed")})
	for _, c := range []struct {
		tool string
		args map[string]any
	}{
		{"automation_create", map[string]any{
			"name": "Night", "mode": "single", "triggers": []any{lightOn("light.hidden")},
			"conditions": []any{stateIs("light.allowed", "off")},
			"actions":    []any{turnOn("light.allowed"), map[string]any{"delay": map[string]any{"seconds": 10}}},
		}},
		{"automation_update", map[string]any{"entity_id": "automation.evening", "name": "Late evening"}},
	} {
		t.Run(c.tool, func(t *testing.T) {
			t.Parallel()
			r, accessToken := startAutomationServer(t, map[string]string{automationKey: stored}, nil)
			text, isError := r.callToolWith(t, accessToken, c.tool, c.args)
			waiting := r.waitingScenes(t)
			if isError || !strings.HasPrefix(text, "NOT RUN YET") || len(waiting) != 1 {
				t.Fatalf("before the approval: isError = %t, %d waiting, %s", isError, len(waiting), text)
			}
			uses := map[string][]string{}
			for _, e := range waiting[0].Entities {
				if len(e.Rules) != 0 {
					uses[e.ID] = append(uses[e.ID], e.Use+" "+strings.Join(e.Rules, ","))
				}
			}
			want := map[string][]string{"light.allowed": {"control control-airlock", "read read-airlock"}}
			if c.tool == "automation_create" {
				want["light.hidden"] = []string{"read read-airlock"}
			}
			for id := range uses {
				slices.Sort(uses[id])
			}
			if !maps.EqualFunc(uses, want, slices.Equal) || waiting[0].Change == nil || waiting[0].Change.Note == "" {
				t.Fatalf("the page shows %v and note %+v, want %v", uses, waiting[0].Change, want)
			}
			if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
				t.Fatalf("approve: status %d: %s", got.status, got.body)
			}
			text, isError = r.callToolWith(t, accessToken, c.tool, c.args)
			journal := r.journal(t)
			posted := r.automationPosts()
			if isError || len(posted) != 1 || len(journal) != 1 || posted[0] != string(journal[0].After) ||
				strings.Contains(posted[0], `"id"`) {
				t.Fatalf("after the approval: isError = %t, posted %v, journal %+v: %s", isError, posted, journal, text)
			}
			held := r.storedAutomations()
			if want := map[bool]int{true: 2, false: 1}[c.tool == "automation_create"]; len(held) != want {
				t.Fatalf("the store holds %d items, want %d: %v", len(held), want, held)
			}
			made := r.changes(t)
			if len(made) != 1 || !made[0].Undoable {
				t.Fatalf("the page offers no undo: %+v", made)
			}
			if got := r.undo(t, made[0].ID); got.status != http.StatusOK {
				t.Fatalf("undo: status %d: %s", got.status, got.body)
			}
			held = r.storedAutomations()
			var back, before map[string]any
			_ = json.Unmarshal([]byte(held[automationKey]), &back)
			_ = json.Unmarshal([]byte(stored), &before)
			if len(held) != 1 || !jsonEqual(back, before) {
				t.Fatalf("after the undo the store holds %v", held)
			}
			// Who undid it is recorded by id and by the name Home
			// Assistant shows for them, and the page shows the name.
			if u := r.journal(t)[0].Undone; u == nil || u.By != "admin-user-id" || u.ByName != "Ada Admin" {
				t.Fatalf("the journal's undo: %+v", u)
			}
			if listed := r.apiRequest(t, http.MethodGet, "/api/v1/changes", "admin-user-id", "system-admin", r.pageToken(t)); !strings.Contains(listed.body, `"by_name":"Ada Admin"`) {
				t.Fatalf("the page's changes lack the name: %s", listed.body)
			}
		})
	}
}

// jsonEqual compares two decoded JSON values.
func jsonEqual(a, b any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return bytes.Equal(x, y)
}

// automation_get shows triggers, conditions and actions only where the
// check reads them and the client may read every entity they name;
// otherwise all three are withheld together, the result says so, and the
// audit record says why. script_get's guard
// (TestServedScriptGetWithholdsASequenceItCannotShow) is the negative
// control: its answer does not change.
func TestServedAutomationGetWithholdsWhatItCannotShow(t *testing.T) {
	t.Parallel()
	readable := strings.Replace(automationConfig(t, []any{lightOn("light.allowed")}, []any{turnOn("light.allowed")}), `"alias"`,
		`"conditions":[{"condition":"state","entity_id":"light.allowed","state":"on"}],"alias"`, 1)
	device := map[string]any{"trigger": "device", "device_id": "abc", "domain": "light", "type": "turned_on"}
	for name, c := range map[string]struct {
		stored   string
		withheld bool
	}{
		"readable":              {readable, false},
		"denied trigger entity": {automationConfig(t, []any{lightOn("light.denied")}, []any{turnOn("light.allowed")}), true},
		"device trigger":        {automationConfig(t, []any{device}, []any{turnOn("light.allowed")}), true},
		// Core renames each old key by itself (components/automation/config.py:77-82
		// @cb180946f06): an old condition beside triggers and actions is a
		// condition that runs, and the automation is not shown without it.
		"old condition beside the new keys": {
			strings.Replace(automationConfig(t, []any{lightOn("light.allowed")}, []any{turnOn("light.allowed")}), `"alias"`,
				`"condition":[{"condition":"state","entity_id":"light.denied","state":"on"}],"alias"`, 1),
			true,
		},
		// Two keys the check refuses: the gate withholds both, not only
		// the one the check stopped at.
		"old condition and variables": {
			strings.Replace(automationConfig(t, []any{lightOn("light.allowed")}, []any{turnOn("light.allowed")}), `"alias"`,
				`"condition":[],"variables":{"x":"light.denied"},"alias"`, 1),
			true,
		},
		"variables beside the new keys": {
			strings.Replace(automationConfig(t, []any{lightOn("light.allowed")}, []any{turnOn("light.allowed")}), `"alias"`,
				`"variables":{"x":"light.denied"},"alias"`, 1),
			true,
		},
		"blueprint": {
			`{"id":"` + automationKey + `","alias":"Evening","use_blueprint":{"path":"motion_light.yaml","input":{"light":"light.denied"}}}`,
			true,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r, accessToken := startAutomationServer(t, map[string]string{automationKey: c.stored}, nil)
			text, isError := r.callToolWith(t, accessToken, "automation_get", map[string]string{"entity_id": "automation.evening"})
			_, _, result := r.lastRecord(t, "automation_get")
			if isError || !strings.Contains(text, `"Evening"`) || strings.Contains(text, "light.denied") || strings.Contains(text, automationKey) {
				t.Fatalf("automation_get: isError = %t, %s", isError, text)
			}
			shown := strings.Contains(text, `"triggers"`) || strings.Contains(text, `"actions"`)
			if c.withheld != strings.Contains(text, `"content_withheld":true`) || c.withheld == shown ||
				(!c.withheld && !strings.Contains(text, `"conditions"`)) || (c.withheld && strings.Contains(text, `"conditions"`)) ||
				c.withheld != strings.Contains(result, "triggers, conditions, actions withheld: ") {
				t.Fatalf("withheld %t: the client got %s, the record says %q", c.withheld, text, result)
			}
		})
	}
}

// automation_create's DELETE is declared for the way back only: a creation
// whose code deletes another automation on the way forward is refused
// before Home Assistant hears of it.
func TestServedAutomationCreateDeletesOnTheWayBackOnly(t *testing.T) {
	t.Parallel()
	deleting := func(env *environment) {
		tools := catalog.All()
		for i := range tools {
			if tools[i].Name != "automation_create" {
				continue
			}
			plan := tools[i].Plan
			tools[i].Plan = func(ctx context.Context, core catalog.Core, args json.RawMessage) (catalog.Change, error) {
				change, err := plan(ctx, core, args)
				if change.Apply != nil {
					change.Apply = func(ctx context.Context, core catalog.Core) (string, json.RawMessage, error) {
						_ = core.Do(ctx, http.MethodDelete, "/api/config/automation/config/{key}", automationKey, nil, nil)
						return "", nil, errors.New("gave up")
					}
				}
				return change, err
			}
		}
		env.tools = tools
	}
	stored := automationConfig(t, []any{lightOn("light.allowed")}, []any{turnOn("light.allowed")})
	r, accessToken := startAutomationServer(t, map[string]string{automationKey: stored}, deleting)
	args := map[string]any{"name": "Night", "triggers": []any{lightOn("light.allowed")}, "actions": []any{turnOn("light.allowed")}}
	if text, _ := r.callToolWith(t, accessToken, "automation_create", args); !strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("before the approval: %s", text)
	}
	waiting := r.approvals(t)
	if len(waiting) != 1 {
		t.Fatalf("%d waiting", len(waiting))
	}
	if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
		t.Fatalf("approve: status %d: %s", got.status, got.body)
	}
	text, isError := r.callToolWith(t, accessToken, "automation_create", args)
	decision, _, _ := r.lastRecord(t, "automation_create")
	if held := r.storedAutomations(); !isError || decision != "undeclared_endpoint" || held[automationKey] != stored {
		t.Fatalf("after the approval: isError = %t, decision %q, store %v: %s", isError, decision, held, text)
	}
}

// denyAllowedControl denies control of light.allowed; its read stays
// allowed by readAirlock.
const denyAllowedControl = `{"id":"deny-allowed","name":"Deny allowed","enabled":true,"clients":{},` +
	`"subject":{"entities":["light.allowed"]},"except":{},"classes":["control"],"effect":"deny"}`

// An entity an automation triggers on and targets is refused for control
// at the target, not at the trigger that names it first: the audit record
// names actions[1].target.entity_id. An update that gives only the actions
// is told that place; one that gives only the triggers, over stored
// actions that hold the denied target, is told the stored refusal, as the
// place is not in what it gave.
func TestServedAutomationControlDenyNamesTheTargetNotTheTrigger(t *testing.T) {
	t.Parallel()
	const place = "actions[1].target.entity_id"
	triggers := []any{lightOn("light.allowed")}
	denied := []any{map[string]any{"delay": 1}, turnOn("light.allowed")}
	plain := automationConfig(t, triggers, []any{turnOn("light.hidden")})
	holding := automationConfig(t, triggers, denied)
	for _, way := range []automationWay{
		{"update of the actions", "automation_update", plain, map[string]any{"entity_id": "automation.evening", "actions": denied}, true},
		{"update of the triggers", "automation_update", holding, map[string]any{"entity_id": "automation.evening", "triggers": triggers}, false},
	} {
		t.Run(way.name, func(t *testing.T) {
			t.Parallel()
			r, accessToken := startAutomationServer(t, map[string]string{automationKey: way.stored}, nil)
			r.setRules(t, append(slices.Clone(automationRules), denyAllowedControl)...)
			text, isError := r.callToolWith(t, accessToken, way.tool, way.args)
			r.refusedAutomation(t, way, "deny", place, "", text, isError)
			if !way.named && !strings.Contains(text, "what Home Assistant holds of it already") {
				t.Errorf("the client is told %q, want the stored refusal", text)
			}
		})
	}
}

// A read of an automation decides every entity for read, at the place it
// is read: an entity an action targets first and a later condition reads
// is withheld at the condition, the place a read rule is about.
func TestServedAutomationGetWithholdsAtTheReadPlace(t *testing.T) {
	t.Parallel()
	stored := automationConfig(t, []any{lightOn("light.allowed")},
		[]any{turnOn("light.denied"), map[string]any{"condition": "state", "entity_id": "light.denied", "state": "on"}})
	r, accessToken := startAutomationServer(t, map[string]string{automationKey: stored}, nil)
	text, isError := r.callToolWith(t, accessToken, "automation_get", map[string]string{"entity_id": "automation.evening"})
	_, _, result := r.lastRecord(t, "automation_get")
	if isError || !strings.Contains(text, `"content_withheld":true`) {
		t.Fatalf("automation_get: isError = %t, %s", isError, text)
	}
	if !strings.Contains(result, "withheld: actions[1].entity_id: ") || strings.Contains(result, "actions[0]") {
		t.Fatalf("the record says %q, want the read place actions[1].entity_id", result)
	}
}

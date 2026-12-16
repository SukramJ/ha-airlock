// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
)

// runKind is one tool that runs a script or an automation: the service it
// calls, the entity it names, and how a configuration with the given
// steps is stored, with a trigger read on light.unmatched for an
// automation.
type runKind struct {
	tool, service, entity string
	config                func(t *testing.T, steps ...map[string]any) string
	store                 func(r *running, config string)
}

// runKinds are the tools of ADR 0026 that run what a script or an
// automation holds.
func runKinds() []runKind {
	automation := func(t *testing.T, steps ...map[string]any) string {
		t.Helper()
		actions := make([]any, 0, len(steps))
		for _, s := range steps {
			actions = append(actions, s)
		}
		return automationConfig(t, []any{lightOn("light.unmatched")}, actions)
	}
	putScript := func(r *running, config string) { r.storeRun("script", config) }
	putAutomation := func(r *running, config string) { r.storeRun("automation", config) }
	return []runKind{
		{"script_turn_on", "script.turn_on", "script.evening", scriptConfig, putScript},
		{"automation_trigger", "automation.trigger", "automation.evening", automation, putAutomation},
		{"automation_turn_on", "automation.turn_on", "automation.evening", automation, putAutomation},
		{"automation_turn_off", "automation.turn_off", "automation.evening", automation, putAutomation},
	}
}

// storeRun replaces what script.evening or automation.evening runs.
func (r *running) storeRun(domain, config string) {
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	if domain == "script" {
		r.home.Scripts["evening"] = config
		return
	}
	r.home.Automations["evening"] = config
}

// args is the call of the kind's tool.
func (k runKind) args() map[string]any { return map[string]any{"entity_id": k.entity} }

// sent is how many times Home Assistant was asked for the kind's service.
func (k runKind) sent(r *running) int { return len(serviceCalls(r.home, k.service)) }

// startScriptRunServer starts the run tests' server with script.evening
// and automation.evening registered by Core's own integrations, each
// running a step that turns light.unmatched on, the rules of the run tests
// letting both profiles control both and read everything but
// light.denied, and a token for each profile.
func startScriptRunServer(t *testing.T) (r *running, local, remote string) {
	t.Helper()
	r, local = startScriptRunServerLocal(t)
	remote = r.authorize(t, "remote")
	return r, local, remote
}

// startScriptRunServerLocal is startScriptRunServer with a token of the
// profile local only: the page's forecast is asked for the one client it
// knows of.
func startScriptRunServerLocal(t *testing.T) (r *running, local string) {
	t.Helper()
	r, local = startSceneServer(t, map[string]string{}, nil)
	entities := sceneEntities("null")
	entities["script.evening"] = storedScriptEntry
	entities["automation.evening"] = storedAutomationEntry
	keyed := make([]string, 0, len(entities))
	for id, e := range entities {
		keyed = append(keyed, `"`+id+`":`+e)
	}
	slices.Sort(keyed)
	r.home.Mu.Lock()
	// Each entry is answered from the list, by entity.
	delete(r.home.CoreResults, "config/entity_registry/get")
	r.home.CoreResults["config/entity_registry/list"] = "[" + storedSceneEntry + "," + storedScriptEntry + "," + storedAutomationEntry + "]"
	r.home.CoreResults["config/entity_registry/get_entries"] = "{" + strings.Join(keyed, ",") + "}"
	r.home.Scripts = map[string]string{"evening": scriptConfig(t, turnOn("light.unmatched"))}
	r.home.Automations = map[string]string{"evening": automationConfig(t, []any{lightOn("light.unmatched")}, []any{turnOn("light.unmatched")})}
	r.home.Mu.Unlock()
	r.setRules(t, append(slices.Clone(runRules), readEverythingRemote, readDenied,
		rule("runs-local", `{"profile":"local"}`, `{"entities":["script.evening","automation.evening"]}`, "control", "allow"),
		rule("runs-remote", `{"profile":"remote"}`, `{"entities":["script.evening","automation.evening"]}`, "control", "allow"),
	)...)
	return r, local
}

// A script or an automation is run, switched on or off only where the
// owner's rules let ha-airlock control every entity its running
// configuration acts on and read every entity it reads, on the server as
// main builds it (ADR 0026, decision 1): one entity it acts on that is
// denied, unmatched, of ha-airlock's own App or unknown, or one it reads
// that is denied, refuses the call before anything is sent or parked, and
// the client is not told which. The control: what acts on and reads
// allowed entities only runs at once.
func TestServedScriptAndAutomationRunsAreDecidedOverWhatTheyActOnAndRead(t *testing.T) {
	t.Parallel()
	for _, k := range runKinds() {
		t.Run(k.tool, func(t *testing.T) {
			t.Parallel()
			r, local, _ := startScriptRunServer(t)
			if text, isError := r.callToolWith(t, local, k.tool, k.args()); isError || strings.HasPrefix(text, "NOT RUN YET") || k.sent(r) != 1 {
				t.Fatalf("control: isError %t, sent %d: %s", isError, k.sent(r), text)
			}
			for name, c := range map[string]struct {
				step   map[string]any
				member string
				want   string
			}{
				"acts on denied":     {turnOn("light.denied"), "light.denied", "deny"},
				"acts on unmatched":  {turnOn("light.allowed"), "light.allowed", "deny"},
				"acts on own App":    {map[string]any{"action": "switch.turn_on", "target": map[string]any{"entity_id": "switch.ha_airlock_running"}}, "switch.ha_airlock_running", "own_app"},
				"acts on unknown":    {turnOn("light.nowhere"), "light.nowhere", "unknown_entity"},
				"reads a denied one": {stateIs("light.denied", "on"), "light.denied", "deny"},
				// The Never list is no policy: a service on it refuses the
				// run, never asks, wherever it stands, behind what the
				// check cannot read included.
				"calls the Never list": {map[string]any{"action": "shell_command.wipe"}, "shell_command.wipe", "never_service"},
				"hides it after a template": {
					map[string]any{"choose": []any{map[string]any{
						"conditions": "{{ true }}", "sequence": []any{map[string]any{"action": "hassio.host_shutdown"}},
					}}},
					"hassio.host_shutdown", "never_service",
				},
			} {
				k.store(r, k.config(t, c.step, turnOn("light.unmatched")))
				text, isError := r.callToolWith(t, local, k.tool, k.args())
				decision, _, result := r.lastRecord(t, k.tool)
				if !isError || decision != c.want || !strings.Contains(result, c.member) || strings.Contains(text, c.member) {
					t.Errorf("%s: isError %t, recorded %q %q, told %q", name, isError, decision, result, text)
				}
				if waiting := r.approvals(t); len(waiting) != 0 {
					t.Errorf("%s: a refused run waits: %+v", name, waiting)
				}
			}
			if n := k.sent(r); n != 1 {
				t.Errorf("a refused run was sent: %d calls", n)
			}
		})
	}
}

// What the gate cannot read whole of a script or an automation never runs
// without the owner's approval, and is refused to the remote profile (ADR
// 0026, decision 2): a template, a call of a script's own service, a source a
// step selects through a service the check does not read (ADR 0027,
// decision 5), and an automation of another integration. The page says that not everything is
// read. The control is the configuration read whole, which runs at once
// for both profiles.
func TestServedScriptAndAutomationThatCannotBeReadWaitAndAreRefusedRemote(t *testing.T) {
	t.Parallel()
	for _, k := range runKinds() {
		for name, set := range map[string]func(r *running){
			"a template": func(r *running) {
				k.store(r, k.config(t, map[string]any{"action": "light.turn_on", "target": map[string]any{"entity_id": "{{ 'light.unmatched' }}"}}))
			},
			// A script's own service names it by its unique id, not its
			// entity: the check does not follow it (ADR 0029).
			"a script's own service": func(r *running) {
				k.store(r, k.config(t, map[string]any{"action": "script.x"}))
			},
			"a source": func(r *running) {
				k.store(r, k.config(t, map[string]any{"action": "media_player.select_source", "target": map[string]any{"entity_id": "media_player.x"}, "data": map[string]any{"source": "TV"}}))
			},
			"another platform": func(r *running) {
				r.home.Mu.Lock()
				defer r.home.Mu.Unlock()
				list := r.home.CoreResults["config/entity_registry/list"]
				list = strings.Replace(list, `"platform":"script"`, `"platform":"other"`, 1)
				r.home.CoreResults["config/entity_registry/list"] = strings.Replace(list, `"platform":"automation"`, `"platform":"other"`, 1)
			},
		} {
			t.Run(k.tool+"/"+name, func(t *testing.T) {
				t.Parallel()
				r, local, remote := startScriptRunServer(t)
				for _, token := range []string{local, remote} {
					if text, isError := r.callToolWith(t, token, k.tool, k.args()); isError || strings.HasPrefix(text, "NOT RUN YET") {
						t.Fatalf("control: isError %t: %s", isError, text)
					}
				}
				set(r)
				text, isError := r.callToolWith(t, remote, k.tool, k.args())
				if decision, _, _ := r.lastRecord(t, k.tool); !isError || decision != "remote_profile" || len(r.approvals(t)) != 0 {
					t.Fatalf("remote: isError %t, recorded %q: %s", isError, decision, text)
				}
				if text, _ := r.callToolWith(t, local, k.tool, k.args()); !strings.HasPrefix(text, "NOT RUN YET") {
					t.Fatalf("local does not wait: %s", text)
				}
				waiting := r.approvals(t)
				if len(waiting) != 1 || !strings.Contains(waiting[0].Summary, "cannot read everything it does") {
					t.Fatalf("the page shows %+v", waiting)
				}
				if n := k.sent(r); n != 2 {
					t.Fatalf("sent before the approval: %d calls", n)
				}
				if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
					t.Fatalf("approve: status %d: %s", got.status, got.body)
				}
				if text, isError := r.callToolWith(t, local, k.tool, k.args()); isError || k.sent(r) != 3 {
					t.Fatalf("after the approval: isError %t, sent %d: %s", isError, k.sent(r), text)
				}
			})
		}
	}
}

// An approval is for the configuration as the gate read it (ADR 0026,
// decision 5): changed after the approval, though only its alias and so
// neither the entities nor why it is not read whole, the run waits again
// and nothing is sent; set back to what was approved, it runs.
func TestAnApprovedScriptOrAutomationDoesNotRunChangedContent(t *testing.T) {
	t.Parallel()
	for _, k := range runKinds() {
		t.Run(k.tool, func(t *testing.T) {
			t.Parallel()
			r, local, _ := startScriptRunServer(t)
			unread := map[string]any{"action": "media_player.select_source", "target": map[string]any{"entity_id": "media_player.x"}, "data": map[string]any{"source": "TV"}}
			approved := k.config(t, unread)
			k.store(r, approved)
			if text, _ := r.callToolWith(t, local, k.tool, k.args()); !strings.HasPrefix(text, "NOT RUN YET") {
				t.Fatalf("does not wait: %s", text)
			}
			waiting := r.approvals(t)
			if len(waiting) != 1 {
				t.Fatalf("waiting %+v", waiting)
			}
			if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
				t.Fatalf("approve: status %d: %s", got.status, got.body)
			}
			k.store(r, strings.Replace(approved, `"alias":"Evening"`, `"alias":"Late"`, 1))
			if text, _ := r.callToolWith(t, local, k.tool, k.args()); !strings.HasPrefix(text, "NOT RUN YET") || k.sent(r) != 0 {
				t.Fatalf("an approval for other content ran: sent %d: %s", k.sent(r), text)
			}
			k.store(r, approved)
			if text, isError := r.callToolWith(t, local, k.tool, k.args()); isError || strings.HasPrefix(text, "NOT RUN YET") || k.sent(r) != 1 {
				t.Fatalf("the approved content: isError %t, sent %d: %s", isError, k.sent(r), text)
			}
		})
	}
}

// automation_trigger runs an automation's actions with its conditions
// checked (ADR 0026, plan D7): Home Assistant is sent skip_condition
// false, never its default, which skips them; the client cannot send
// another value. The control: the other automation tools send no data.
func TestServedAutomationTriggerKeepsTheConditions(t *testing.T) {
	t.Parallel()
	r, local, _ := startScriptRunServer(t)
	if text, isError := r.callToolWith(t, local, "automation_trigger", map[string]any{"entity_id": "automation.evening"}); isError {
		t.Fatalf("trigger: %s", text)
	}
	calls := serviceCalls(r.home, "automation.trigger")
	if len(calls) != 1 {
		t.Fatalf("sent %d triggers", len(calls))
	}
	var call struct {
		Data map[string]json.RawMessage `json:"service_data"`
	}
	if err := json.Unmarshal(calls[0], &call); err != nil || string(call.Data["skip_condition"]) != "false" || len(call.Data) != 1 {
		t.Errorf("trigger sent %s", calls[0])
	}
	text, isError := r.callToolWith(t, local, "automation_trigger", map[string]any{"entity_id": "automation.evening", "skip_condition": true})
	if !isError || len(serviceCalls(r.home, "automation.trigger")) != 1 {
		t.Errorf("a client's skip_condition was taken: %s", text)
	}
	if text, isError := r.callToolWith(t, local, "automation_turn_on", map[string]any{"entity_id": "automation.evening"}); isError {
		t.Fatalf("control: %s", text)
	}
	if calls := serviceCalls(r.home, "automation.turn_on"); len(calls) != 1 || strings.Contains(string(calls[0]), "service_data") {
		t.Errorf("control: turn_on sent %s", calls)
	}
}

// The page's forecast of a script's run says what the gate does with it:
// it runs, it waits, it is refused; nothing is sent.
func TestServedScriptRunWhatIfAgreesWithTheGate(t *testing.T) {
	t.Parallel()
	r, _ := startScriptRunServerLocal(t)
	k := runKinds()[0]
	for name, c := range map[string]struct {
		step          map[string]any
		effect, stop  string
		needsApproval bool
	}{
		"allowed": {turnOn("light.unmatched"), "allow", "", false},
		"unread":  {map[string]any{"action": "media_player.select_source", "target": map[string]any{"entity_id": "media_player.x"}, "data": map[string]any{"source": "TV"}}, "ask", "", true},
		// A lock is read now and decided by name: the lock minimum asks
		// (ADR 0027).
		"a lock":  {map[string]any{"action": "lock.lock", "target": map[string]any{"entity_id": "lock.x"}}, "ask", "", true},
		"denied":  {turnOn("light.denied"), "deny", "", false},
		"unknown": {turnOn("light.nowhere"), "deny", "unknown_entity", false},
	} {
		k.store(r, k.config(t, c.step))
		shown := r.whatIf(t, k.tool, k.args())
		if shown.Effect != c.effect || shown.Stop != c.stop || shown.NeedsApproval != c.needsApproval {
			t.Errorf("%s: forecast %+v, want %s, stop %q, approval %t", name, shown, c.effect, c.stop, c.needsApproval)
		}
	}
	if n := k.sent(r); n != 0 {
		t.Errorf("a forecast ran a script: %d", n)
	}
}

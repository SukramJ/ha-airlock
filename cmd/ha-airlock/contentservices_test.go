// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/changes"
)

// toolEntities are the registry entries of the content services' tests:
// a plain cover and climate device, one the rules deny, and what the lock
// minimum guards beside lock.x and cover.garage of the scene tests (ADR
// 0027). Each carries the label airlock, which the script tests' rules
// open to control with an approval.
var toolEntities = map[string]string{
	"cover.plain":            sceneEntity("cover.plain", "demo", "null", "null", `"blind"`, "airlock"),
	"climate.plain":          sceneEntity("climate.plain", "demo", "null", "null", "null", "airlock"),
	"climate.denied":         sceneEntity("climate.denied", "demo", "null", "null", "null", "airlock"),
	"alarm_control_panel.x":  sceneEntity("alarm_control_panel.x", "demo", "null", "null", "null", "airlock"),
	"valve.gas":              sceneEntity("valve.gas", "demo", "null", "null", `"gas"`, "airlock"),
	"media_player.living_tv": sceneEntity("media_player.living_tv", "demo", "null", "null", "null", "airlock"),
	helperSelect:             sceneEntity(helperSelect, "input_select", "null", "null", "null", "airlock"),
	effectSelect:             sceneEntity(effectSelect, "demo", "null", "null", "null", "airlock"),
	"counter.cups":           sceneEntity("counter.cups", "counter", "null", "null", "null", "airlock"),
}

// newDomainSteps call one service of each domain ADR 0033 and ADR 0034
// gave control tools, and the message of ADR 0055, each on an entity of
// newDomainEntities.
var newDomainSteps = []map[string]any{
	step("number.set_value", "number.plain", map[string]any{"value": 2.5}),
	step("select.select_option", "select.plain", map[string]any{"option": "eco"}),
	step("text.set_value", "text.plain", map[string]any{"value": "hello"}),
	step("input_text.set_value", "input_text.plain", map[string]any{"value": "hello"}),
	step("input_datetime.set_datetime", "input_datetime.plain", map[string]any{"time": "07:30:00"}),
	step("timer.start", "timer.plain", map[string]any{"duration": "00:05:00"}),
	step("counter.set_value", "counter.cups", map[string]any{"value": 3}),
	step("vacuum.set_fan_speed", "vacuum.plain", map[string]any{"fan_speed": "max"}),
	step("water_heater.set_away_mode", "water_heater.plain", map[string]any{"away_mode": true}),
	step("remote.turn_off", "remote.plain", nil),
	step("button.press", "button.plain", nil),
	step("siren.turn_on", "siren.plain", nil),
	step("lawn_mower.dock", "lawn_mower.plain", nil),
	step("notify.send_message", "notify.plain", map[string]any{"message": "Hello", "title": "Host"}),
}

// newDomainEntities are the entities newDomainSteps act on.
var newDomainEntities = []string{
	"number.plain", "select.plain", "text.plain", "input_text.plain", "input_datetime.plain", "timer.plain",
	"vacuum.plain", "water_heater.plain", "remote.plain", "button.plain", "siren.plain", "lawn_mower.plain", "notify.plain",
}

// toolsRule lets a client of the profile control what the content
// services' tests act on: the plain entities, and what the lock minimum
// guards, which then waits (or is refused to remote) whatever the rule
// says.
func toolsRule(profile string) string {
	return rule("tools-"+profile, `{"profile":"`+profile+`"}`,
		`{"entities":["cover.plain","climate.plain","climate.denied","lock.x","alarm_control_panel.x","cover.garage","valve.gas","media_player.living_tv",`+
			`"`+helperSelect+`","`+effectSelect+`","counter.cups","`+strings.Join(newDomainEntities, `","`)+`"]}`,
		"control", "allow")
}

// climateDenied denies controlling climate.denied to every client.
var climateDenied = rule("deny-climate", `{}`, `{"entities":["climate.denied"]}`, "control", "deny")

// addEntries adds registry entries to what Core answers for
// config/entity_registry/get_entries.
func (r *running) addEntries(t *testing.T, entries map[string]string) {
	t.Helper()
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	var all map[string]json.RawMessage
	if err := json.Unmarshal([]byte(r.home.CoreResults["config/entity_registry/get_entries"]), &all); err != nil {
		t.Fatal(err)
	}
	for id, e := range entries {
		all[id] = json.RawMessage(e)
	}
	out, err := json.Marshal(all)
	if err != nil {
		t.Fatal(err)
	}
	r.home.CoreResults["config/entity_registry/get_entries"] = string(out)
}

// journalled reports whether the journal of changes holds a file: a
// change is journalled before it is sent (ADR 0006).
func (r *running) journalled() bool {
	_, err := os.Stat(filepath.Join(r.dataDir, "changes.json"))
	return err == nil
}

// startContentRunServer is startScriptRunServer with the content services'
// entities and rules beside the run rules.
func startContentRunServer(t *testing.T) (r *running, local, remote string) {
	t.Helper()
	r, local, remote = startScriptRunServer(t)
	r.addEntries(t, toolEntities)
	more := map[string]string{}
	for _, id := range newDomainEntities {
		more[id] = sceneEntity(id, "demo", "null", "null", "null", "airlock")
	}
	r.addEntries(t, more)
	r.setRules(t, append(append([]string{}, runRules...), readEverythingRemote, readDenied, climateDenied,
		rule("runs-local", `{"profile":"local"}`, `{"entities":["script.evening","automation.evening"]}`, "control", "allow"),
		rule("runs-remote", `{"profile":"remote"}`, `{"entities":["script.evening","automation.evening"]}`, "control", "allow"),
		toolsRule("local"), toolsRule("remote"),
	)...)
	return r, local, remote
}

// step is a service call of a script on one entity, with data where it is
// given.
func step(service, entity string, data map[string]any) map[string]any {
	s := map[string]any{"action": service, "target": map[string]any{"entity_id": entity}}
	if data != nil {
		s["data"] = data
	}
	return s
}

// A script or an automation calling a service a control tool calls is
// decided by the rules over its entities alone (ADR 0027), one of every
// domain ADR 0033 added and a player's mute, shuffle and repeat (ADR
// 0034) among them: allowed, it
// runs at once and Home Assistant is sent the run, never the services
// themselves; one entity denied refuses it and nothing is sent. The
// control: a key the tool does not send (a cover's speed) leaves the
// content unread, and the run waits.
func TestServedScriptCallingAToolsServiceRunsByTheRulesAlone(t *testing.T) {
	t.Parallel()
	position := step("cover.set_cover_position", "cover.plain", map[string]any{"position": 40})
	temperature := step("climate.set_temperature", "climate.plain", map[string]any{"temperature": 21.5})
	preset := step("climate.set_preset_mode", "climate.plain", map[string]any{"preset_mode": "away"})
	// The media player's mute, shuffle and repeat of ADR 0034.
	playback := []map[string]any{
		step("media_player.volume_mute", "media_player.living_tv", map[string]any{"is_volume_muted": true}),
		step("media_player.shuffle_set", "media_player.living_tv", map[string]any{"shuffle": false}),
		step("media_player.repeat_set", "media_player.living_tv", map[string]any{"repeat": "one"}),
	}
	for _, k := range runKinds() {
		t.Run(k.tool, func(t *testing.T) {
			t.Parallel()
			r, local, remote := startContentRunServer(t)
			k.store(r, k.config(t, append(append([]map[string]any{position, temperature, preset}, newDomainSteps...), playback...)...))
			for _, token := range []string{local, remote} {
				if text, isError := r.callToolWith(t, token, k.tool, k.args()); isError || strings.HasPrefix(text, "NOT RUN YET") {
					t.Fatalf("allowed: isError %t: %s", isError, text)
				}
			}
			if n := k.sent(r); n != 2 || len(serviceCalls(r.home, "cover.set_cover_position")) != 0 ||
				len(serviceCalls(r.home, "climate.set_temperature")) != 0 || len(serviceCalls(r.home, "climate.set_preset_mode")) != 0 ||
				len(r.approvals(t)) != 0 {
				t.Fatalf("allowed: sent the run %d times, waiting %+v", n, r.approvals(t))
			}

			k.store(r, k.config(t, position, step("climate.set_temperature", "climate.denied", map[string]any{"temperature": 21.5})))
			text, isError := r.callToolWith(t, local, k.tool, k.args())
			if decision, _, result := r.lastRecord(t, k.tool); !isError || decision != "deny" || !strings.Contains(result, "climate.denied") {
				t.Fatalf("denied: isError %t, recorded %q %q: %s", isError, decision, result, text)
			}
			if n := k.sent(r); n != 2 || len(r.approvals(t)) != 0 {
				t.Fatalf("denied: sent %d, waiting %+v", n, r.approvals(t))
			}

			k.store(r, k.config(t, step("cover.open_cover", "cover.plain", map[string]any{"speed": "fast"})))
			if text, _ := r.callToolWith(t, local, k.tool, k.args()); !strings.HasPrefix(text, "NOT RUN YET") {
				t.Fatalf("a speed: does not wait: %s", text)
			}
			if waiting := r.approvals(t); len(waiting) != 1 || !strings.Contains(waiting[0].Summary, "cannot read everything it does") {
				t.Fatalf("a speed: the page shows %+v", waiting)
			}
		})
	}
}

// A script or an automation that unlocks, disarms, opens a garage or a gas
// valve waits for the owner, who is shown the entity it acts on, not that
// the server cannot read it (ADR 0027); once approved it runs. A client of
// the remote profile is refused it under a rule that names it, and
// nothing waits. A code the owner wrote into the script is in no answer,
// no approval and no audit record.
func TestServedScriptThatUnlocksWaitsNamesTheLockAndIsRefusedRemote(t *testing.T) {
	t.Parallel()
	// A letter no hex string has: a hash of the log cannot hold it.
	const secret = "q90817"
	for name, c := range map[string]struct {
		step   map[string]any
		entity string
	}{
		"unlock":       {step("lock.unlock", "lock.x", nil), "lock.x"},
		"disarm":       {step("alarm_control_panel.alarm_disarm", "alarm_control_panel.x", nil), "alarm_control_panel.x"},
		"garage":       {step("cover.open_cover", "cover.garage", nil), "cover.garage"},
		"gas":          {step("valve.open_valve", "valve.gas", nil), "valve.gas"},
		"unlock coded": {step("lock.unlock", "lock.x", map[string]any{"code": secret}), "lock.x"},
	} {
		for _, k := range runKinds() {
			t.Run(name+"/"+k.tool, func(t *testing.T) {
				t.Parallel()
				r, local, remote := startContentRunServer(t)
				k.store(r, k.config(t, c.step))

				text, isError := r.callToolWith(t, remote, k.tool, k.args())
				if decision, _, _ := r.lastRecord(t, k.tool); !isError || decision != "remote_profile" || len(r.approvals(t)) != 0 {
					t.Fatalf("remote: isError %t, recorded %q: %s", isError, decision, text)
				}
				told := make([]string, 0, 3)
				told = append(told, text)

				text, _ = r.callToolWith(t, local, k.tool, k.args())
				if !strings.HasPrefix(text, "NOT RUN YET") {
					t.Fatalf("local does not wait: %s", text)
				}
				told = append(told, text)
				waiting := r.approvals(t)
				if len(waiting) != 1 || strings.Contains(waiting[0].Summary, "cannot read everything it does") ||
					!strings.Contains(string(waiting[0].Entities), `{"id":"`+c.entity+`"`) ||
					!strings.Contains(string(waiting[0].Entities), `"use":"control"`) {
					t.Fatalf("the page shows %+v", waiting)
				}
				if n := k.sent(r); n != 0 {
					t.Fatalf("sent before the approval: %d", n)
				}
				if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
					t.Fatalf("approve: status %d: %s", got.status, got.body)
				}
				text, isError = r.callToolWith(t, local, k.tool, k.args())
				if isError || k.sent(r) != 1 {
					t.Fatalf("after the approval: isError %t, sent %d: %s", isError, k.sent(r), text)
				}
				told = append(told, text)
				shown, _ := json.Marshal(waiting)
				for _, s := range append(told, string(shown), r.auditText(t)) {
					if strings.Contains(s, secret) {
						t.Fatalf("the code leaves the server: %s", s)
					}
				}
			})
		}
	}
}

// A script or an automation that unlocks is never written through
// ha-airlock, and one stored is never shown: the lock minimum refuses the
// lock in every position (ADR 0008), and a code is refused at its key
// whatever it acts on (ADR 0027, decision 4), so that neither floor alone
// holds a code back. Nothing waits, nothing is journalled, nothing is
// sent.
func TestServedScriptThatUnlocksIsNeitherWrittenNorShown(t *testing.T) {
	t.Parallel()
	const secret = "q90817"
	unlock := step("lock.unlock", "lock.x", nil)
	coded := step("lock.unlock", "lock.x", map[string]any{"code": secret})
	for _, c := range []struct {
		name, decision, reason string
		step                   map[string]any
	}{
		{"unlock", "lock_minimum", "a lock, an alarm panel", unlock},
		{"unlock coded", "content_refused", `data["code"]`, coded},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r, accessToken := startScriptServer(t, map[string]string{"evening": scriptConfig(t, c.step)}, nil)
			text, isError := r.callToolWith(t, accessToken, "script_create",
				map[string]any{"object_id": "night", "name": "Night", "sequence": []any{c.step}})
			decision, _, result := r.lastRecord(t, "script_create")
			if !isError || decision != c.decision || !strings.Contains(result, c.reason) || len(r.approvals(t)) != 0 ||
				len(r.scriptPosts()) != 0 || r.journalled() {
				t.Errorf("script_create: isError %t, recorded %q %q: %s", isError, decision, result, text)
			}
			told := []string{text}
			text, isError = r.callToolWith(t, accessToken, "script_get", map[string]string{"entity_id": "script.evening"})
			if isError || !strings.Contains(text, `"sequence_withheld":true`) || strings.Contains(text, "lock.x") {
				t.Fatalf("script_get: isError %t: %s", isError, text)
			}
			for _, s := range append(told, text, r.auditText(t)) {
				if strings.Contains(s, secret) {
					t.Fatalf("the code leaves the server: %s", s)
				}
			}

			a, token := startAutomationServer(t, map[string]string{automationKey: automationConfig(t, []any{lightOn("light.allowed")}, []any{c.step})}, nil)
			text, isError = a.callToolWith(t, token, "automation_create",
				map[string]any{"name": "Night", "triggers": []any{lightOn("light.allowed")}, "actions": []any{c.step}})
			decision, _, result = a.lastRecord(t, "automation_create")
			if !isError || decision != c.decision || !strings.Contains(result, c.reason) || len(a.approvals(t)) != 0 ||
				len(a.automationPosts()) != 0 || a.journalled() {
				t.Errorf("automation_create: isError %t, recorded %q %q: %s", isError, decision, result, text)
			}
			told = []string{text}
			text, isError = a.callToolWith(t, token, "automation_get", map[string]string{"entity_id": "automation.evening"})
			if isError || strings.Contains(text, "lock.x") {
				t.Fatalf("automation_get: isError %t: %s", isError, text)
			}
			for _, s := range append(told, text, a.auditText(t)) {
				if strings.Contains(s, secret) {
					t.Fatalf("the code leaves the server: %s", s)
				}
			}
		})
	}
}

// A script that calls a control tool's service is written as any other:
// it waits for the owner with the entity and the difference, and once
// approved Home Assistant is sent the state approved (ADR 0027).
func TestServedScriptWriteMayCallAToolsService(t *testing.T) {
	t.Parallel()
	r, accessToken := startScriptServer(t, map[string]string{}, nil)
	r.addEntries(t, toolEntities)
	args := map[string]any{
		"object_id": "night", "name": "Night",
		"sequence": []any{step("climate.set_temperature", "climate.plain", map[string]any{"temperature": 19})},
	}
	text, isError := r.callToolWith(t, accessToken, "script_create", args)
	waiting := r.waitingScenes(t)
	if isError || !strings.HasPrefix(text, "NOT RUN YET") || len(waiting) != 1 || waiting[0].Change == nil || waiting[0].Change.Note == "" {
		t.Fatalf("before the approval: isError %t, waiting %+v: %s", isError, waiting, text)
	}
	if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
		t.Fatalf("approve: status %d: %s", got.status, got.body)
	}
	text, isError = r.callToolWith(t, accessToken, "script_create", args)
	posted := r.scriptPosts()
	if isError || len(posted) != 1 || !strings.Contains(posted[0], `"climate.set_temperature"`) {
		t.Fatalf("after the approval: isError %t, posted %v: %s", isError, posted, text)
	}
}

// An update of a stored script or automation whose state before holds a
// code is refused before anything waits, as its deletion is: the journal
// would keep the code and its undo would write it back, and ha-airlock
// writes no code (ADR 0027, decision 4). The code is in no answer and no
// record, and nothing is journalled. The control is the same update of the
// same object without the code, which waits for the owner.
func TestServedUpdateOfAScriptOrAutomationHoldingACodeIsRefused(t *testing.T) {
	t.Parallel()
	const secret = "q90817"
	coded := step("lock.unlock", "lock.x", map[string]any{"code": secret})
	plain := turnOn("light.allowed")
	for _, c := range []struct {
		name   string
		stored map[string]any
		waits  bool
	}{
		{"coded", coded, false},
		{"control", plain, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r, accessToken := startScriptServer(t, map[string]string{"evening": scriptConfig(t, c.stored)}, nil)
			text, isError := r.callToolWith(t, accessToken, "script_update",
				map[string]any{"entity_id": "script.evening", "sequence": []any{plain}})
			r.updateRefusedOrWaits(t, "script_update", secret, text, isError, c.waits)

			a, token := startAutomationServer(t, map[string]string{automationKey: automationConfig(t, []any{lightOn("light.allowed")}, []any{c.stored})}, nil)
			text, isError = a.callToolWith(t, token, "automation_update",
				map[string]any{"entity_id": "automation.evening", "actions": []any{plain}})
			a.updateRefusedOrWaits(t, "automation_update", secret, text, isError, c.waits)
		})
	}
}

// updateRefusedOrWaits asserts that the last call of tool waits for the
// owner, or else that it was refused content_refused for the state before
// with nothing waiting and nothing journalled; and that secret is in no
// answer and no record.
func (r *running) updateRefusedOrWaits(t *testing.T, tool, secret, text string, isError, waits bool) {
	t.Helper()
	decision, _, result := r.lastRecord(t, tool)
	if waits {
		if isError || !strings.HasPrefix(text, "NOT RUN YET") || len(r.approvals(t)) != 1 {
			t.Fatalf("%s without a code does not wait: isError %t: %s", tool, isError, text)
		}
		return
	}
	if !isError || decision != "content_refused" || !strings.Contains(result, "the state before holds a code") ||
		len(r.approvals(t)) != 0 || r.journalled() {
		t.Fatalf("%s: isError %t, recorded %q %q, waiting %d: %s", tool, isError, decision, result, len(r.approvals(t)), text)
	}
	for _, s := range []string{text, r.auditText(t)} {
		if strings.Contains(s, secret) {
			t.Fatalf("the code leaves the server: %s", s)
		}
	}
}

// A change a version before the refusal journalled with a code in its
// state before is shown on the page without the code and is not undone,
// on the server as main builds it (ADR 0027, decision 4): its undo would
// write the code. A code the owner adds to a script ha-airlock wrote is
// not shown in the written view either. The control is the same change
// without the code, whose undo writes its state before back.
func TestServedPageShowsNoCodeAndUndoWritesNone(t *testing.T) {
	t.Parallel()
	const secret = "q90817"
	coded := step("lock.unlock", "lock.x", map[string]any{"code": secret})
	plain := turnOn("light.allowed")
	for _, c := range []struct {
		name   string
		before map[string]any
		undone bool
	}{
		{"coded", coded, false},
		{"control", turnOn("light.other"), true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			left := scriptConfig(t, plain)
			var ids []string
			r, _ := startScriptServer(t, map[string]string{"evening": left}, func(env *environment) {
				ids = seedJournal(t, env.dataDir, changes.Change{
					Client: "client-a", Tool: "script_update", Kind: "script", Object: "script.evening", Key: "evening",
					Before: json.RawMessage(scriptConfig(t, c.before)), After: json.RawMessage(left), Acts: true,
				})
			})
			shown := r.apiRequest(t, http.MethodGet, "/api/v1/changes", "admin-user-id", "system-admin", r.pageToken(t))
			listed := r.changes(t)
			if len(listed) != 1 || len(listed[0].Change.Rows) != 2 || !strings.Contains(string(listed[0].Change.Rows[1]), `"changed":true`) {
				t.Fatalf("the page lists %+v", listed)
			}
			if strings.Contains(shown.body, secret) {
				t.Fatalf("the page shows the code: %s", shown.body)
			}

			got := r.undo(t, ids[0])
			if posted := r.scriptPosts(); c.undone != (got.status == http.StatusOK && len(posted) == 1) {
				t.Fatalf("undo: status %d, Home Assistant was sent %v: %s", got.status, posted, got.body)
			}
			for _, sent := range r.scriptPosts() {
				if strings.Contains(sent, secret) {
					t.Fatalf("the undo wrote the code: %s", sent)
				}
			}
			if c.undone {
				return
			}
			// The owner adds a code to the script ha-airlock left.
			r.home.Mu.Lock()
			r.home.Scripts["evening"] = scriptConfig(t, coded)
			r.home.Mu.Unlock()
			written := r.apiRequest(t, http.MethodGet, "/api/v1/written", "admin-user-id", "system-admin", r.pageToken(t))
			if written.status != http.StatusOK || !strings.Contains(written.body, "lock.x") || strings.Contains(written.body, secret) {
				t.Fatalf("the written view: status %d: %s", written.status, written.body)
			}
			// The owner deletes the script: the change is found gone, as any
			// other, so that it can be forgotten once its entity is gone.
			r.home.Mu.Lock()
			delete(r.home.Scripts, "evening")
			r.home.Mu.Unlock()
			if listed := r.changes(t); len(listed) != 1 || listed[0].Check != "gone" {
				t.Fatalf("the gone script's change: %+v", listed)
			}
		})
	}
}

// A code under a key of redact.CodeKeys anywhere in a script or an
// automation is refused in what a client writes, also in the data of a
// service whose other values the check does not read: the page shows a
// code as [redacted], and the owner approves nothing the page does not
// show. The deletion of a stored object holding one is refused too. The
// control is the same step without the key, which waits.
func TestServedScriptOrAutomationWithACodeKeyIsNeitherWrittenNorDeleted(t *testing.T) {
	t.Parallel()
	const secret = "q90817"
	hidden := step("light.turn_on", "light.allowed", map[string]any{"effect": map[string]any{"pin": secret}})
	plain := step("light.turn_on", "light.allowed", map[string]any{"effect": map[string]any{"name": secret}})
	for _, c := range []struct {
		name  string
		step  map[string]any
		waits bool
	}{
		{"code key", hidden, false},
		{"control", plain, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r, accessToken := startScriptServer(t, map[string]string{"evening": scriptConfig(t, c.step)}, nil)
			text, isError := r.callToolWith(t, accessToken, "script_create",
				map[string]any{"object_id": "night", "name": "Night", "sequence": []any{c.step}})
			r.codeRefusedOrWaits(t, "script_create", "the state after holds a code", text, isError, c.waits)
			text, isError = r.callToolWith(t, accessToken, "script_delete", map[string]any{"entity_id": "script.evening"})
			r.codeRefusedOrWaits(t, "script_delete", "the state before holds a code", text, isError, c.waits)

			a, token := startAutomationServer(t, map[string]string{automationKey: automationConfig(t, []any{lightOn("light.allowed")}, []any{c.step})}, nil)
			text, isError = a.callToolWith(t, token, "automation_create",
				map[string]any{"name": "Night", "triggers": []any{lightOn("light.allowed")}, "actions": []any{c.step}})
			a.codeRefusedOrWaits(t, "automation_create", "the state after holds a code", text, isError, c.waits)
			a.home.Mu.Lock()
			if a.home.States == nil {
				a.home.States = map[string]string{}
			}
			a.home.States["automation.evening"] = "on"
			a.home.Mu.Unlock()
			text, isError = a.callToolWith(t, token, "automation_delete", map[string]any{"entity_id": "automation.evening"})
			a.codeRefusedOrWaits(t, "automation_delete", "the state before holds a code", text, isError, c.waits)
		})
	}
}

// codeRefusedOrWaits asserts that the last call of tool waits for the
// owner, or else that it was refused content_refused naming reason, with
// nothing journalled and the code in no answer and no record.
func (r *running) codeRefusedOrWaits(t *testing.T, tool, reason, text string, isError, waits bool) {
	t.Helper()
	if waits {
		if isError || !strings.HasPrefix(text, "NOT RUN YET") {
			t.Fatalf("%s without a code key does not wait: isError %t: %s", tool, isError, text)
		}
		return
	}
	decision, _, result := r.lastRecord(t, tool)
	if !isError || decision != "content_refused" || !strings.Contains(result, reason) || r.journalled() {
		t.Fatalf("%s: isError %t, recorded %q %q: %s", tool, isError, decision, result, text)
	}
	for _, s := range []string{text, r.auditText(t)} {
		if strings.Contains(s, "90817") {
			t.Fatalf("the code leaves the server: %s", s)
		}
	}
}

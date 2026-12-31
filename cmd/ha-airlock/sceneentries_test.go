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

// effectSelect is the select entity of the scene entry tests, labelled
// airlock: it lists the effects blink and candle and states unknown, as a
// light's effect select does.
const effectSelect = "select.lamp_effect"

// sceneEntries makes scene.evening, of Home Assistant's own platform and under
// the key s1, set entities, both in its state and in the scene editor's
// file. The dropdown helper holds the options a and b, the select entity
// the options blink and candle.
func (r *running) sceneEntries(t *testing.T, entities map[string]any) {
	t.Helper()
	file, err := json.Marshal(map[string]any{"id": "s1", "name": "Evening", "entities": entities})
	if err != nil {
		t.Fatal(err)
	}
	members := make([]string, 0, len(entities))
	for id := range entities {
		members = append(members, id)
	}
	slices.Sort(members)
	named, _ := json.Marshal(members)
	r.home.Mu.Lock()
	r.home.Scenes["s1"] = string(file)
	r.home.CoreResults["get_states"] = "[" + sceneStates +
		`,{"entity_id":"scene.evening","state":"unknown","attributes":{"entity_id":` + string(named) + `}}` +
		`,{"entity_id":"` + effectSelect + `","state":"unknown","attributes":{"options":["blink","candle"]}}]`
	r.home.Mu.Unlock()
	r.setOptions(t, `["a","b"]`)
}

// runsAtOnce asserts that the scene runs for both profiles without
// waiting.
func (r *running) runsAtOnce(t *testing.T, local, remote, what string) {
	t.Helper()
	for _, token := range []string{local, remote} {
		if text, isError := r.callToolWith(t, token, sceneTurnOn, evening); isError || strings.HasPrefix(text, "NOT RUN YET") {
			t.Fatalf("%s: isError %t: %s", what, isError, text)
		}
	}
}

// waitsMarked asserts that the scene run is refused to the remote profile
// with nothing waiting, and waits locally with exactly marked marked for
// the owner, nothing sent; it returns the waiting call's id.
func (r *running) waitsMarked(t *testing.T, local, remote, marked string) string {
	t.Helper()
	before := r.activations()
	text, isError := r.callToolWith(t, remote, sceneTurnOn, evening)
	if decision, _, result := r.lastRecord(t, sceneTurnOn); !isError || decision != "remote_profile" || !strings.Contains(result, marked) ||
		len(r.approvals(t)) != 0 {
		t.Fatalf("remote: isError %t, recorded %q %q: %s", isError, decision, result, text)
	}
	if text, _ := r.callToolWith(t, local, sceneTurnOn, evening); !strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("does not wait: %s", text)
	}
	waiting := r.approvals(t)
	if len(waiting) != 1 || strings.Join(unlistedMarks(t, waiting[0]), ",") != marked {
		t.Fatalf("the page shows %+v", waiting)
	}
	if n := r.activations(); n != before {
		t.Fatalf("sent before the approval: %d activations, want %d", n, before)
	}
	return waiting[0].ID
}

// A scene whose state Core reproduces through a service no tool calls is
// not read whole at a run (ADR 0032, T11): a panel triggered or armed with
// bypass; and one a tool's service would set in a form the tool does not
// send (ADR 0033, N12), a counter set to a fraction; it waits locally and
// is refused to the remote profile. The control: a counter's state
// Core's own parse refuses calls nothing, and the scene runs at once.
func TestServedSceneThatTriggersAnAlarmIsUnread(t *testing.T) {
	t.Parallel()
	for name, entities := range map[string]map[string]any{
		"triggered":                   {"light.unmatched": "on", "alarm_control_panel.x": "triggered"},
		"bypass":                      {"light.unmatched": "on", "alarm_control_panel.x": map[string]any{"state": "armed_custom_bypass"}},
		"a counter set to a fraction": {"light.unmatched": "on", "counter.cups": "7.5"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r, local, remote := startContentRunServer(t)
			r.sceneEntries(t, entities)
			r.waitsUnread(t, local, remote, sceneTurnOn, evening, r.activations)
		})
	}
	r, local, remote := startContentRunServer(t)
	r.sceneEntries(t, map[string]any{"light.unmatched": "on", "counter.cups": "unknown"})
	r.runsAtOnce(t, local, remote, "control: a counter's unknown state")
}

// A scene's options for a dropdown helper are answered at a run from the
// helper's own (ADR 0032, T13): equal, the scene runs at once for both
// profiles; different, it is refused to the remote profile and waits
// locally with the helper marked, nothing sent, and runs once approved.
func TestServedSceneSettingOtherOptionsWaits(t *testing.T) {
	t.Parallel()
	r, local, remote := startContentRunServer(t)
	r.sceneEntries(t, map[string]any{"light.unmatched": "on", helperSelect: map[string]any{"state": "a", "options": []string{"a", "b"}}})
	r.runsAtOnce(t, local, remote, "control: the helper's own options")

	r.sceneEntries(t, map[string]any{"light.unmatched": "on", helperSelect: map[string]any{"state": "a", "options": []string{"x", "y"}}})
	id := r.waitsMarked(t, local, remote, helperSelect)
	if got := r.decide(t, id, true); got.status != http.StatusOK {
		t.Fatalf("approve: status %d: %s", got.status, got.body)
	}
	before := r.activations()
	if text, isError := r.callToolWith(t, local, sceneTurnOn, evening); isError || r.activations() != before+1 {
		t.Fatalf("after the approval: isError %t, sent %d: %s", isError, r.activations(), text)
	}
}

// A scene's state for a select entity is the call of select_option, a
// tool's service since ADR 0033 (N13): listed or not by the entity, the
// scene runs by the rules at once for both profiles, and no answer from
// the entity's options is recorded.
func TestServedSceneSettingASelectStateRunsByTheRules(t *testing.T) {
	t.Parallel()
	r, local, remote := startContentRunServer(t)
	r.sceneEntries(t, map[string]any{"light.unmatched": "on", effectSelect: map[string]any{"state": "unknown", "options": []string{"blink", "candle"}}})
	r.runsAtOnce(t, local, remote, "a state the entity does not list")
	r.sceneEntries(t, map[string]any{"light.unmatched": "on", effectSelect: "candle"})
	r.runsAtOnce(t, local, remote, "a state the entity lists")
	if audit := r.auditText(t); strings.Contains(audit, `\"Of\":\"state\"`) {
		t.Fatalf("a record holds an answer from the select's options")
	}
}

// A scene of the domains ADR 0033 gave control tools reaches only their
// services: on the server as main builds it, it runs by the rules at once
// for both profiles, a timer with its duration, a vacuum, a water heater
// with its mode, temperature and away mode, a remote, a select, a text, a
// text helper, a number and a date helper among it. The control: one
// entity of them the rules deny refuses the scene, and nothing is sent.
func TestServedSceneOfTheNewDomainsRunsByTheRules(t *testing.T) {
	t.Parallel()
	r, local, remote := startContentRunServer(t)
	entries := map[string]any{
		"light.unmatched":      "on",
		"timer.plain":          map[string]any{"state": "active", "duration": "0:05:00"},
		"vacuum.plain":         "cleaning",
		"water_heater.plain":   map[string]any{"state": "eco", "temperature": 55, "away_mode": "off"},
		"remote.plain":         "off",
		"select.plain":         "eco",
		"text.plain":           "hello",
		"input_text.plain":     "hello",
		"number.plain":         "2.5",
		"input_datetime.plain": "07:30:00",
	}
	r.sceneEntries(t, entries)
	r.runsAtOnce(t, local, remote, "the new domains")

	entries["climate.denied"] = "heat"
	r.sceneEntries(t, entries)
	before := r.activations()
	text, isError := r.callToolWith(t, local, sceneTurnOn, evening)
	if decision, _, _ := r.lastRecord(t, sceneTurnOn); !isError || decision != "deny" || r.activations() != before {
		t.Fatalf("a denied entity among them: isError %t, recorded %q, sent %d: %s", isError, decision, r.activations()-before, text)
	}
}

// A scene of entities whose reproduce reaches only the tools' services is
// read from its state alone (ADR 0032, T19): without any file under its id
// it runs at once for both profiles. The control: the same scene with a
// counter, which its entry decides, is not read whole without the file.
func TestSceneOfSwitchesReadsNoFile(t *testing.T) {
	t.Parallel()
	r, local, remote := startContentRunServer(t)
	r.sceneEntries(t, map[string]any{"light.unmatched": "on", "cover.plain": "open"})
	r.dropSceneFile()
	r.runsAtOnce(t, local, remote, "no file")

	r.sceneEntries(t, map[string]any{"light.unmatched": "on", "cover.plain": "open", "counter.cups": "unknown"})
	r.dropSceneFile()
	r.waitsUnread(t, local, remote, sceneTurnOn, evening, r.activations)
}

// A scene's state for a select entity, a text or a text helper is the
// value of their tools' service whatever it is (ADR 0033): such a scene
// is read from its state alone and runs without any file under its id.
// The control: a number's state, whose form the entry decides, is not
// read whole without the file.
func TestSceneOfSelectsReadsNoFile(t *testing.T) {
	t.Parallel()
	r, local, remote := startContentRunServer(t)
	r.sceneEntries(t, map[string]any{"light.unmatched": "on", "select.plain": "eco", "text.plain": "hello", "input_text.plain": "hi"})
	r.dropSceneFile()
	r.runsAtOnce(t, local, remote, "no file")

	r.sceneEntries(t, map[string]any{"light.unmatched": "on", "select.plain": "eco", "number.plain": "2.5"})
	r.dropSceneFile()
	r.waitsUnread(t, local, remote, sceneTurnOn, evening, r.activations)
}

// A scene ha-airlock stored runs by its file only once Home Assistant loaded
// it: until the event of the reload came, the file is not what runs, and
// the run waits as not read whole.
// The control: a scene stored and reloaded runs at once.
func TestASceneStoredAndNotReloadedWaits(t *testing.T) {
	t.Parallel()
	r, local, _ := startContentRunServer(t)
	r.setRules(t, readEverything, opens("scene", everything), rule("run", `{"profile":"local"}`, `{"all":true}`, "control", "allow"))
	r.sceneEntries(t, map[string]any{"light.unmatched": "on"})
	store := func(state string) {
		t.Helper()
		args := map[string]any{"entity_id": "scene.evening", "entities": map[string]any{"light.unmatched": state}}
		if text, _ := r.callToolWith(t, local, "scene_update", args); !strings.HasPrefix(text, "NOT RUN YET") {
			t.Fatalf("the update does not wait: %s", text)
		}
		waiting := r.approvals(t)
		r.approve(t, waiting[len(waiting)-1].ID)
		if text, isError := r.callToolWith(t, local, "scene_update", args); isError {
			t.Fatalf("the update: %s", text)
		}
	}
	store("off")
	if text, isError := r.callToolWith(t, local, sceneTurnOn, evening); isError || strings.HasPrefix(text, "NOT RUN YET") || r.activations() != 1 {
		t.Fatalf("control: isError %t: %s", isError, text)
	}

	r.home.Mu.Lock()
	r.home.NoSceneReload = true
	r.home.Mu.Unlock()
	store("on")
	if text, _ := r.callToolWith(t, local, sceneTurnOn, evening); !strings.HasPrefix(text, "NOT RUN YET") || r.activations() != 1 {
		t.Fatalf("a scene that is not loaded ran: %s", text)
	}
	if waiting := r.approvals(t); len(waiting) != 1 || !strings.Contains(waiting[0].Summary, "cannot read everything it does") {
		t.Fatalf("the page shows %+v", waiting)
	}

	script := runKinds()[0]
	r.addEntries(t, map[string]string{"scene.evening": storedSceneEntry})
	script.store(r, script.config(t, step("scene.turn_on", "scene.evening", nil)))
	if text, _ := r.callToolWith(t, local, script.tool, script.args()); !strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("a script calling a scene that is not loaded ran: %s", text)
	}

	r.home.Events.Fire("scene_reloaded", "{}")
	if text, isError := r.callToolWith(t, local, script.tool, script.args()); isError || strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("the script after the reload: isError %t: %s", isError, text)
	}
	if text, isError := r.callToolWith(t, local, sceneTurnOn, evening); isError || strings.HasPrefix(text, "NOT RUN YET") || r.activations() != 2 {
		t.Fatalf("after the reload: isError %t: %s", isError, text)
	}
}

// A cover's state is for the owner to see: a scene that sets one, without a
// file its state could be read from, runs where the rules allow it and,
// where they ask, waits as not read whole, since the owner cannot be shown
// what the cover is set to. The control: with the file it waits read whole
// and the state is shown.
func TestASceneThatAsksForACoverShowsItsState(t *testing.T) {
	t.Parallel()
	r, local, _ := startContentRunServer(t)
	r.setRules(t, readEverything, rule("run", `{"profile":"local"}`, `{"all":true}`, "control", "ask"))
	r.sceneEntries(t, map[string]any{"cover.plain": map[string]any{"state": "open", "current_position": 40}})
	shown := func() string {
		t.Helper()
		if text, _ := r.callToolWith(t, local, sceneTurnOn, evening); !strings.HasPrefix(text, "NOT RUN YET") {
			t.Fatalf("does not wait: %s", text)
		}
		waiting := r.approvals(t)
		return waiting[len(waiting)-1].Summary
	}
	if got := shown(); !strings.HasSuffix(got, "listed below. It sets cover.plain to: open, position 40%") {
		t.Errorf("control: the page shows %q", got)
	}
	r.dropSceneFile()
	if got := shown(); !strings.Contains(got, "cannot read everything it does") {
		t.Errorf("without the file the page shows %q", got)
	}
}

// An approval of a scene whose entries were read is bound to all of them
// (ADR 0032, T20), not only to those that made it wait: approved for other
// options, it waits again, sending nothing, once a light's state in it
// changed; set back, it runs.
func TestAnApprovedSceneDoesNotRunAChangedState(t *testing.T) {
	t.Parallel()
	r, local, remote := startContentRunServer(t)
	other := map[string]any{"state": "a", "options": []string{"x", "y"}}
	r.sceneEntries(t, map[string]any{"light.unmatched": "on", helperSelect: other})
	id := r.waitsMarked(t, local, remote, helperSelect)
	if got := r.decide(t, id, true); got.status != http.StatusOK {
		t.Fatalf("approve: status %d: %s", got.status, got.body)
	}
	r.sceneEntries(t, map[string]any{"light.unmatched": "off", helperSelect: other})
	if text, _ := r.callToolWith(t, local, sceneTurnOn, evening); !strings.HasPrefix(text, "NOT RUN YET") || r.activations() != 0 {
		t.Fatalf("an approval for another state ran: sent %d: %s", r.activations(), text)
	}
	r.sceneEntries(t, map[string]any{"light.unmatched": "on", helperSelect: other})
	if text, isError := r.callToolWith(t, local, sceneTurnOn, evening); isError || r.activations() != 1 {
		t.Fatalf("under the approved scene: isError %t, sent %d: %s", isError, r.activations(), text)
	}
}

// A script or an automation calling a scene is decided by the scene's
// entries as the scene's own run is (ADR 0032): a counter set to a
// fraction, a form no tool sends (ADR 0033), makes the run not read
// whole, waiting locally and refused to the remote profile. The control:
// a scene of a light and a select runs for both profiles.
func TestServedScriptCallingASceneThatSetsACounterWaits(t *testing.T) {
	t.Parallel()
	for _, k := range runKinds() {
		t.Run(k.tool, func(t *testing.T) {
			t.Parallel()
			r, local, remote := startContentRunServer(t)
			r.addEntries(t, map[string]string{"scene.evening": storedSceneEntry})
			k.store(r, k.config(t, callEvening))
			r.sceneEntries(t, map[string]any{"light.unmatched": "on", effectSelect: "unknown"})
			for _, token := range []string{local, remote} {
				if text, isError := r.callToolWith(t, token, k.tool, k.args()); isError || strings.HasPrefix(text, "NOT RUN YET") {
					t.Fatalf("control: isError %t: %s", isError, text)
				}
			}
			sent := k.sent(r)

			r.sceneEntries(t, map[string]any{"light.unmatched": "on", "counter.cups": "7.5"})
			r.waitsUnread(t, local, remote, k.tool, k.args(), func() int { return k.sent(r) })
			if k.sent(r) != sent {
				t.Fatalf("sent %d, want %d", k.sent(r), sent)
			}
		})
	}
}

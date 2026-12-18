// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// helperSelect is the dropdown helper of the options tests, labelled
// airlock, which the scene tests' rules open to control with an approval.
const helperSelect = "input_select.house_mode"

// setOptions replaces the helper's state in the stand-in's get_states with
// one holding options; options empty removes the state.
func (r *running) setOptions(t *testing.T, options string) {
	t.Helper()
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	var states []json.RawMessage
	if raw := r.home.CoreResults["get_states"]; raw != "" {
		if err := json.Unmarshal([]byte(raw), &states); err != nil {
			t.Fatal(err)
		}
	}
	kept := states[:0]
	for _, s := range states {
		var state struct {
			EntityID string `json:"entity_id"`
		}
		if json.Unmarshal(s, &state) == nil && state.EntityID != helperSelect {
			kept = append(kept, s)
		}
	}
	if options != "" {
		kept = append(kept, json.RawMessage(`{"entity_id":"`+helperSelect+`","state":"a","attributes":{"options":`+options+`}}`))
	}
	out, err := json.Marshal(kept)
	if err != nil {
		t.Fatal(err)
	}
	r.home.CoreResults["get_states"] = string(out)
}

// startOptionsSceneServer starts the scene server with the stored scene s1
// holding light.allowed, and the helper registered and holding the
// options a and b, and the select entity registered and listing blink and
// candle.
func startOptionsSceneServer(t *testing.T) (r *running, accessToken string) {
	t.Helper()
	r, accessToken = startSceneServer(t, map[string]string{"s1": `{"id":"s1","name":"Evening","entities":{"light.allowed":"on"}}`}, nil)
	r.addEntries(t, map[string]string{
		helperSelect:    sceneEntity(helperSelect, "input_select", "null", "null", "null", "airlock"),
		effectSelect:    sceneEntity(effectSelect, "demo", "null", "null", "null", "airlock"),
		"scene.evening": storedSceneEntry,
	})
	r.home.Mu.Lock()
	r.home.CoreResults["get_states"] = strings.TrimSuffix(r.home.CoreResults["get_states"], "]") +
		`,{"entity_id":"` + effectSelect + `","state":"unknown","attributes":{"options":["blink","candle"]}}]`
	r.home.Mu.Unlock()
	r.setOptions(t, `["a","b"]`)
	return r, accessToken
}

// helperAt is a scene's entities setting the helper to a with the options
// given.
func helperAt(options []string) map[string]any {
	return map[string]any{helperSelect: map[string]any{"state": "a", "options": options}}
}

// A scene write whose options for a dropdown helper differ from the
// helper's own, in content or order, is refused with content_refused at
// the options' place, nothing waiting and nothing written (ADR 0032,
// T13); a helper without a state is refused alike, and so is a state Core
// reproduces through a service no tool calls, or in a form no tool sends
// (a counter's fraction, ADR 0033). The control: the helper's own options
// are written after the approval, and so are a select's states, which
// select_option sets (ADR 0033, N13).
func TestServedSceneWriteWithOtherOptionsIsRefused(t *testing.T) {
	t.Parallel()
	optionsPlace := `entities["` + helperSelect + `"].options`
	for name, c := range map[string]struct {
		held     string
		entities map[string]any
		place    string
	}{
		"other":                {`["a","b"]`, helperAt([]string{"x", "y"}), optionsPlace},
		"reordered":            {`["a","b"]`, helperAt([]string{"b", "a"}), optionsPlace},
		"no state":             {"", helperAt([]string{"a", "b"}), optionsPlace},
		"a counter's fraction": {`["a","b"]`, map[string]any{"counter.cups": "7.5"}, `entities["counter.cups"]`},
		"triggered":            {`["a","b"]`, map[string]any{"alarm_control_panel.x": "triggered"}, `entities["alarm_control_panel.x"]`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r, accessToken := startOptionsSceneServer(t)
			r.setOptions(t, c.held)
			before, _ := r.storedScene("s1")
			text, isError := r.callToolWith(t, accessToken, "scene_update",
				map[string]any{"entity_id": "scene.evening", "entities": c.entities})
			decision, _, result := r.lastRecord(t, "scene_update")
			after, _ := r.storedScene("s1")
			if !isError || decision != "content_refused" || !strings.Contains(result, c.place) || !strings.Contains(text, c.place) ||
				len(r.approvals(t)) != 0 || after != before {
				t.Fatalf("isError %t, recorded %q %q, waiting %d: %s", isError, decision, result, len(r.approvals(t)), text)
			}
		})
	}

	r, accessToken := startOptionsSceneServer(t)
	if text, isError := r.writeServed(t, accessToken, "scene_update",
		map[string]any{"entity_id": "scene.evening", "entities": helperAt([]string{"a", "b"})}); isError {
		t.Fatalf("control: the helper's own options: %s", text)
	}
	if stored, _ := r.storedScene("s1"); !strings.Contains(stored, `"options":["a","b"]`) {
		t.Fatalf("control: stored %s", stored)
	}
	if text, isError := r.writeServed(t, accessToken, "scene_update",
		map[string]any{"entity_id": "scene.evening", "entities": map[string]any{effectSelect: "unknown"}}); isError {
		t.Fatalf("control: a select state the entity does not list: %s", text)
	}
	if text, isError := r.writeServed(t, accessToken, "scene_update",
		map[string]any{"entity_id": "scene.evening", "entities": map[string]any{effectSelect: "candle"}}); isError {
		t.Fatalf("control: a select state the entity lists: %s", text)
	}
}

// The written view flags a written scene whose options the helper no
// longer holds, at the options' place, and one that came to hold a state
// Core reproduces through a service no tool calls, at the state's place
// (ADR 0032): allowed while the options are the helper's.
func TestServedWrittenSceneIsFlaggedForARefusedState(t *testing.T) {
	t.Parallel()
	r, accessToken := startOptionsSceneServer(t)
	if text, isError := r.writeServed(t, accessToken, "scene_update",
		map[string]any{"entity_id": "scene.evening", "entities": helperAt([]string{"a", "b"})}); isError {
		t.Fatalf("the served write failed: %s", text)
	}
	if item := r.oneWritten(t); item.State != "allowed" {
		t.Fatalf("while equal: %+v", item)
	}
	r.setOptions(t, `["a","c"]`)
	if item := r.oneWritten(t); item.State != "flagged" || item.Decision != "content_refused" ||
		item.Place != `entities["`+helperSelect+`"].options` {
		t.Fatalf("once the helper holds others: %+v", item)
	}
	r.setOptions(t, `["a","b"]`)
	stored, _ := r.storedScene("s1")
	r.putScene("s1", strings.Replace(stored, `"entities":{`, `"entities":{"counter.cups":"7.5",`, 1))
	if item := r.oneWritten(t); item.State != "flagged" || item.Decision != "content_refused" ||
		item.Place != `entities["counter.cups"]` {
		t.Fatalf("with a counter's state: %+v", item)
	}
}

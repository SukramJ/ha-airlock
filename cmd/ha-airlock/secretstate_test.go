// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// secret is the password text.vault states, which no read may carry.
const secret = "hunter2-pin"

// secretHome is a Home Assistant with a text in password mode, text.vault,
// beside a text in text mode and a light; the registry states the mode in
// the capabilities (components/text/entity.py:57-64 @4bd327bcfb7).
func secretHome(t *testing.T, r *running) {
	t.Helper()
	entry := func(id, capabilities string) string {
		return `{"entity_id":"` + id + `","labels":[],"device_id":null,"area_id":null,"platform":"demo","unique_id":"` + id +
			`","name":null,"original_name":"Test","icon":null,"device_class":null,"original_device_class":null,` +
			`"entity_category":null,"capabilities":` + capabilities + `}`
	}
	entries := map[string]string{
		"text.vault": entry("text.vault", `{"mode":"password"}`), "text.name": entry("text.name", `{"mode":"text"}`),
		"light.desk": entry("light.desk", "null"),
	}
	list, byID := make([]string, 0, len(entries)), make([]string, 0, len(entries))
	for _, id := range slices.Sorted(func(yield func(string) bool) {
		for id := range entries {
			if !yield(id) {
				return
			}
		}
	}) {
		list = append(list, entries[id])
		byID = append(byID, `"`+id+`":`+entries[id])
	}
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	r.home.CoreResults["config/entity_registry/list"] = "[" + strings.Join(list, ",") + "]"
	r.home.CoreResults["config/entity_registry/get_entries"] = "{" + strings.Join(byID, ",") + "}"
	r.home.CoreResults["config/entity_registry/get"] = entries["text.vault"]
	r.home.CoreResults["get_states"] = `[` +
		`{"entity_id":"text.vault","state":"` + secret + `","attributes":{"mode":"password"}},` +
		`{"entity_id":"text.name","state":"Ada","attributes":{"mode":"text"}},` +
		`{"entity_id":"light.desk","state":"on","attributes":{}}]`
	r.home.CoreResults["history/history_during_period"] = `{"text.vault":[{"s":"` + secret + `"}]}`
	r.home.CoreResults["logbook/get_events"] = `[` +
		`{"when":1,"entity_id":"text.vault","state":"` + secret + `"},` +
		`{"when":2,"entity_id":"light.desk","state":"on","context_entity_id":"text.vault","context_state":"` + secret + `"},` +
		`{"when":3,"entity_id":"light.desk","state":"off","message":"turned off"},` +
		`{"when":4,"entity_id":"text.name","state":"Ada"}]`
}

// A text in password mode states its password: on the server as main
// builds it, under rules that read everything, neither profile gets its
// state from the states list, where it is listed as missing as a denied
// entity is (ADR 0033). The control: the text in text mode and the light
// come for both.
func TestServedPasswordTextIsMissingFromStatesForEveryProfile(t *testing.T) {
	t.Parallel()
	for _, profile := range []string{rules.ProfileLocal, rules.ProfileRemote} {
		t.Run(profile, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			secretHome(t, r)
			r.setRules(t, readEverything, readEverythingRemote)
			accessToken := r.authorize(t, profile)
			text, isError := r.callToolWith(t, accessToken, "states_get", map[string]any{"entity_ids": []string{"text.vault", "text.name", "light.desk"}})
			var got struct {
				Data struct {
					States []struct {
						EntityID string `json:"entity_id"`
					} `json:"states"`
					Missing []string `json:"missing"`
				} `json:"data"`
			}
			if isError || json.Unmarshal([]byte(text), &got) != nil {
				t.Fatalf("states_get: isError %t: %s", isError, text)
			}
			served := make([]string, 0, len(got.Data.States))
			for _, s := range got.Data.States {
				served = append(served, s.EntityID)
			}
			slices.Sort(served)
			if !slices.Equal(served, []string{"light.desk", "text.name"}) || !slices.Equal(got.Data.Missing, []string{"text.vault"}) ||
				strings.Contains(text, secret) {
				t.Fatalf("served %v, missing %v: %s", served, got.Data.Missing, text)
			}
		})
	}
}

// A named read of a text in password mode, its history, is refused for
// every profile where the rules let it go on (ADR 0033), before Home
// Assistant is asked; where the rules deny, the refusal is theirs and
// tells nothing of the mode.
func TestServedHistoryOfAPasswordTextIsRefusedBehindTheRulesDeny(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	secretHome(t, r)
	local := r.authorize(t, rules.ProfileLocal)
	args := map[string]any{"start_time": time.Now().Add(-time.Hour).UTC().Format(time.RFC3339), "entity_ids": []string{"text.vault"}}

	r.setRules(t, readEverything)
	text, isError := r.callToolWith(t, local, "history_read", args)
	if decision, _, _ := r.lastRecord(t, "history_read"); !isError || decision != "secret_state" || strings.Contains(text, secret) {
		t.Fatalf("with a rule: isError %t, recorded %q: %s", isError, decision, text)
	}
	r.setRules(t)
	text, isError = r.callToolWith(t, local, "history_read", args)
	if decision, _, _ := r.lastRecord(t, "history_read"); !isError || decision != "deny" || strings.Contains(text, "password") {
		t.Fatalf("without a rule: isError %t, recorded %q: %s", isError, decision, text)
	}
	if sent := r.sentCommand("history/history_during_period"); sent != 0 {
		t.Fatalf("Home Assistant was asked %d times for the history", sent)
	}
}

// The logbook leaves out, for every profile, an entry about a text in
// password mode and one its change caused, whose context carries its
// state (ADR 0033); the local client gets every other entry as Home
// Assistant gave it, its free text among it.
func TestServedLogbookCarriesNoPasswordRow(t *testing.T) {
	t.Parallel()
	for _, profile := range []string{rules.ProfileLocal, rules.ProfileRemote} {
		t.Run(profile, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			secretHome(t, r)
			r.setRules(t, readEverything, readEverythingRemote)
			accessToken := r.authorize(t, profile)
			text, isError := r.callToolWith(t, accessToken, "logbook_events", map[string]any{"start_time": "2026-12-01T00:00:00Z"})
			if isError || strings.Contains(text, secret) || strings.Contains(text, "text.vault") || !strings.Contains(text, `"Ada"`) {
				t.Fatalf("logbook: isError %t: %s", isError, text)
			}
			if keeps := strings.Contains(text, "turned off"); keeps != (profile == rules.ProfileLocal) {
				t.Fatalf("the free text is kept: %t: %s", keeps, text)
			}
			if !strings.Contains(r.auditText(t), `"omitted":2`) {
				t.Fatal("the audit does not count the two entries left out")
			}
		})
	}
}

// What the scene editor captured of a text in password mode, its state
// under its entity id in scenes.yaml, is hidden in a file read (ADR
// 0033); the text in text mode beside it is not.
func TestServedFileReadHidesWhatASceneCapturedOfAPasswordText(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	secretHome(t, r)
	scenes := "- id: '1'\n  name: Evening\n  entities:\n    text.vault:\n      state: " + secret + "\n      mode: password\n" +
		"    text.name:\n      state: Ada\n"
	if err := os.WriteFile(filepath.Join(r.haConfigDir, "scenes.yaml"), []byte(scenes), 0o600); err != nil {
		t.Fatal(err)
	}
	r.setRules(t, readEverything, readFiles)
	text, isError := r.callToolWith(t, r.authorize(t, rules.ProfileLocal), "config_file_read", map[string]any{"path": "scenes.yaml"})
	if isError || strings.Contains(text, secret) || !strings.Contains(text, `text.vault:\n      [redacted]\n      [redacted]`) ||
		!strings.Contains(text, "state: Ada") {
		t.Fatalf("read: isError %t: %s", isError, text)
	}
}

// A scene read leaves out what it sets on a text in password mode, its
// captured state, for a client the rules let read everything (ADR 0033);
// the light beside it is kept.
func TestServedSceneReadLeavesOutAPasswordText(t *testing.T) {
	t.Parallel()
	r, accessToken := startSceneServer(t, map[string]string{
		"s1": `{"id":"s1","name":"Evening","entities":{"light.allowed":"on","text.vault":{"state":"` + secret + `","mode":"password"}}}`,
	}, nil)
	r.addEntries(t, map[string]string{"text.vault": `{"entity_id":"text.vault","labels":[],"device_id":null,"area_id":null,` +
		`"platform":"demo","name":null,"original_name":"Vault","icon":null,"device_class":null,"original_device_class":null,` +
		`"entity_category":null,"capabilities":{"mode":"password"}}`})
	r.setRules(t, readEverything)
	text, isError := r.callToolWith(t, accessToken, "scene_get", map[string]string{"entity_id": "scene.evening"})
	if isError || !strings.Contains(text, "light.allowed") || strings.Contains(text, "text.vault") || strings.Contains(text, secret) {
		t.Fatalf("scene_get: isError %t: %s", isError, text)
	}
}

// A scene whose stored state holds a text's captured state that does not
// state the mode text is not updated: its state before would stand on the
// page and in the journal of changes (ADR 0033). The control: a scene
// whose text states the mode text is, by the same call.
func TestServedSceneUpdateKeepingNoPasswordInTheJournal(t *testing.T) {
	t.Parallel()
	for mode, refused := range map[string]bool{"password": true, "text": false} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			r, accessToken := startSceneServer(t, map[string]string{
				"s1": `{"id":"s1","name":"Evening","entities":{"light.allowed":"on","text.gone":{"state":"` + secret + `","mode":"` + mode + `"}}}`,
			}, nil)
			before, _ := r.storedScene("s1")
			args := map[string]any{"entity_id": "scene.evening", "entities": map[string]any{"light.allowed": "off"}}
			if !refused {
				if text, isError := r.writeServed(t, accessToken, "scene_update", args); isError {
					t.Fatalf("control: %s", text)
				}
				return
			}
			text, isError := r.callToolWith(t, accessToken, "scene_update", args)
			decision, _, _ := r.lastRecord(t, "scene_update")
			after, _ := r.storedScene("s1")
			if !isError || decision != "content_refused" || len(r.approvals(t)) != 0 || after != before || r.journalled() {
				t.Fatalf("isError %t, recorded %q: %s", isError, decision, text)
			}
		})
	}
}

// What a scene captured of a text Home Assistant no longer holds, removed
// or renamed, is hidden in a file read too: its mode cannot be read, and
// it may have been a password (ADR 0033).
func TestServedFileReadHidesWhatASceneCapturedOfARemovedText(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	secretHome(t, r)
	scenes := "- id: '1'\n  name: Evening\n  entities:\n    input_text.gone:\n      state: " + secret + "\n    text.name:\n      state: Ada\n"
	if err := os.WriteFile(filepath.Join(r.haConfigDir, "scenes.yaml"), []byte(scenes), 0o600); err != nil {
		t.Fatal(err)
	}
	r.setRules(t, readEverything, readFiles)
	text, isError := r.callToolWith(t, r.authorize(t, rules.ProfileLocal), "config_file_read", map[string]any{"path": "scenes.yaml"})
	if isError || strings.Contains(text, secret) || !strings.Contains(text, "state: Ada") {
		t.Fatalf("read: isError %t: %s", isError, text)
	}
}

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
		`{"when":4102444801,"entity_id":"text.vault","state":"` + secret + `"},` +
		`{"when":4102444802,"entity_id":"light.desk","state":"on","context_entity_id":"text.vault","context_state":"` + secret + `"},` +
		`{"when":4102444803,"entity_id":"light.desk","state":"off","message":"turned off"},` +
		`{"when":4102444804,"entity_id":"text.name","state":"Ada"}]`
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
			text, isError := r.callToolWith(t, accessToken, "logbook_events", map[string]any{"start_time": "2026-12-01T00:00:00Z", "end_time": "2026-12-02T00:00:00Z"})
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

// What the scene editor captured of a text, its state under its entity id
// in scenes.yaml, is hidden in a file read whatever mode the text is in
// now: the capture may be of when it was a password (ADR 0033, ADR 0049).
// The light beside it is not.
func TestServedFileReadHidesEveryCapturedText(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	secretHome(t, r)
	scenes := "- id: '1'\n  name: Evening\n  entities:\n    text.vault:\n      state: " + secret + "\n      mode: password\n" +
		"    text.name:\n      state: " + secret + "\n    light.desk:\n      state: dimmed\n"
	if err := os.WriteFile(filepath.Join(r.haConfigDir, "scenes.yaml"), []byte(scenes), 0o600); err != nil {
		t.Fatal(err)
	}
	r.setRules(t, readEverything, readFiles)
	token := r.authorize(t, rules.ProfileLocal)
	sent := r.sentCommand("get_states")
	text, isError := r.callToolWith(t, token, "config_file_read", map[string]any{"path": "scenes.yaml"})
	if isError || strings.Contains(text, secret) || !strings.Contains(text, `text.vault:\n      [redacted]\n      [redacted]`) ||
		!strings.Contains(text, "state: dimmed") || r.sentCommand("get_states") != sent {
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
	scenes := "- id: '1'\n  name: Evening\n  entities:\n    input_text.gone:\n      state: " + secret + "\n    light.desk:\n      state: dimmed\n"
	if err := os.WriteFile(filepath.Join(r.haConfigDir, "scenes.yaml"), []byte(scenes), 0o600); err != nil {
		t.Fatal(err)
	}
	r.setRules(t, readEverything, readFiles)
	text, isError := r.callToolWith(t, r.authorize(t, rules.ProfileLocal), "config_file_read", map[string]any{"path": "scenes.yaml"})
	if isError || strings.Contains(text, secret) || !strings.Contains(text, "state: dimmed") {
		t.Fatalf("read: isError %t: %s", isError, text)
	}
}

// text is what the stand-in holds of one text: the mode its entry's
// capabilities and its state give, and its registry entry's id. Without
// an entry it is one the registry does not hold, and without a mode as
// well one Home Assistant does not hold.
type text struct{ mode, entry string }

// setTexts makes the stand-in hold the texts and one light, light.desk.
func (r *running) setTexts(texts map[string]text) {
	list, entries, states := []string{}, []string{}, []string{}
	add := func(id, entryID, capabilities string) {
		e := `{"id":"` + entryID + `","modified_at":1,"entity_id":"` + id + `","labels":[],"device_id":null,"area_id":null,"platform":"demo",` +
			`"unique_id":"` + id + `","name":null,"original_name":"Test","icon":null,"device_class":null,"original_device_class":null,` +
			`"entity_category":null,"capabilities":` + capabilities + `}`
		list, entries = append(list, e), append(entries, `"`+id+`":`+e)
	}
	for id, h := range texts {
		if h.entry == "" {
			entries = append(entries, `"`+id+`":null`)
			if h.mode != "" {
				states = append(states, `{"entity_id":"`+id+`","state":"now","attributes":{"mode":"`+h.mode+`"}}`)
			}
			continue
		}
		add(id, h.entry, `{"mode":"`+h.mode+`"}`)
		states = append(states, `{"entity_id":"`+id+`","state":"now","attributes":{"mode":"`+h.mode+`"}}`)
	}
	add("light.desk", "e-desk", "null")
	states = append(states, `{"entity_id":"light.desk","state":"on","attributes":{}}`)
	r.put(map[string]string{
		"config/area_registry/list":          `[]`,
		"config/entity_registry/list":        "[" + strings.Join(list, ",") + "]",
		"config/entity_registry/get_entries": "{" + strings.Join(entries, ",") + "}",
		"get_states":                         "[" + strings.Join(states, ",") + "]",
	})
}

// logbook reads the logbook of the last day over the entries given.
func (r *running) logbook(t *testing.T, token string, entries ...string) string {
	t.Helper()
	r.put(map[string]string{"logbook/get_events": "[" + strings.Join(entries, ",") + "]"})
	text, isError := r.callToolWith(t, token, "logbook_events",
		map[string]any{"start_time": time.Now().Add(-24 * time.Hour).UTC().Format(time.RFC3339)})
	if isError {
		t.Fatalf("logbook_events: %s", text)
	}
	return text
}

// The recorder keeps the rows of a text that is gone, and Core's logbook
// answers them without asking the registry
// (components/logbook/helpers.py:49-59 @357c709e39a): its state may have
// been a password, so the entry and the context's state of one it caused
// leave for no profile, nor does an entry of a text in text mode without a
// registry entry, whose changes no event names. The control, an input_boolean that is gone, comes
// for the local client.
func TestServedLogbookCarriesNoRowOfATextThatIsGone(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.setTexts(map[string]text{"input_text.gone": {}, "input_boolean.gone": {}, "input_text.yaml": {mode: "text"}})
	r.setRules(t, readEverything, readEverythingRemote)
	r.fire(t, entityRegistryEv, `{"action":"update","entity_id":"light.desk","changes":{}}`)
	at := epoch(time.Now())
	for _, profile := range []string{rules.ProfileLocal, rules.ProfileRemote} {
		text := r.logbook(t, r.authorize(t, profile),
			`{"when":`+at+`,"entity_id":"input_text.gone","state":"`+secret+`"}`,
			`{"when":`+at+`,"entity_id":"light.desk","state":"on","context_entity_id":"input_text.gone","context_state":"`+secret+`"}`,
			`{"when":`+at+`,"entity_id":"input_text.yaml","state":"`+secret+`"}`,
			`{"when":`+at+`,"entity_id":"input_boolean.gone","state":"control"}`)
		if strings.Contains(text, secret) || strings.Contains(text, "control") != (profile == rules.ProfileLocal) {
			t.Errorf("%s: %s", profile, text)
		}
	}
	if !strings.Contains(r.auditText(t), `"secret_state":2`) {
		t.Error("the audit does not count the two entries left out as secret_state")
	}
}

// The logbook reads the recorder, as the history does: an entry from
// before the entity that holds the id now is left out for every profile,
// and so is the state of a cause whose id has a cut, which carries no
// time. The control: the entry after the cut, and the state of a cause
// without a cut, come for the local client.
func TestServedLogbookCutsAPredecessorsRows(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.setRegistry("sensor.a", "sensor.b")
	r.setRules(t, readEverything, readEverythingRemote)
	r.fire(t, entityRegistryEv, `{"action":"update","entity_id":"sensor.a","changes":{}}`)
	before := time.Now()
	r.fire(t, entityRegistryEv, `{"action":"remove","entity_id":"sensor.a"}`)
	entries, _ := r.lineageOf(t)
	cut := entries["sensor.a"].Removed
	if cut.IsZero() {
		t.Fatalf("no removal recorded: %+v", entries)
	}
	after := epoch(time.Now().Add(time.Second))
	for _, profile := range []string{rules.ProfileLocal, rules.ProfileRemote} {
		text := r.logbook(t, r.authorize(t, profile),
			`{"when":`+epoch(before)+`,"entity_id":"sensor.a","state":"predecessor"}`,
			`{"when":`+after+`,"entity_id":"sensor.a","state":"successor"}`,
			`{"entity_id":"sensor.a","state":"timeless"}`,
			`{"when":`+after+`,"entity_id":"sensor.b","state":"1","context_entity_id":"sensor.a","context_state":"cause-cut"}`,
			`{"when":`+after+`,"entity_id":"sensor.a","state":"2","context_entity_id":"sensor.b","context_state":"cause-uncut"}`)
		for _, not := range []string{"predecessor", "timeless", "cause-cut"} {
			if strings.Contains(text, not) {
				t.Errorf("%s: %q leaves: %s", profile, not, text)
			}
		}
		if !strings.Contains(text, "successor") || strings.Contains(text, "cause-uncut") != (profile == rules.ProfileLocal) {
			t.Errorf("%s: the control: %s", profile, text)
		}
	}
	if !strings.Contains(r.auditText(t), `"cut":2`) {
		t.Error("the audit does not count the two entries before the cut")
	}
}

// A text switched from password mode to text mode keeps its entry and its
// id, and the recorder keeps the passwords: history and logbook hand out
// its rows only from when ha-airlock saw it in text mode, and none before
// it has, for the local client too. The control: a text that was in text
// mode from its first observation gives its rows after that.
func TestServedRowsOfATextThatWasAPasswordAreCutWhereItBecameReadable(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.setTexts(map[string]text{"input_text.pin": {"password", "e-pin"}, "input_text.name": {"text", "e-name"}})
	r.setRules(t, readEverything, readEverythingRemote)
	r.fire(t, entityRegistryEv, `{"action":"update","entity_id":"input_text.pin","changes":{}}`)
	token := r.authorize(t, rules.ProfileLocal)
	start := time.Now().Add(-2 * time.Hour)
	was := epoch(time.Now())
	rows := func(after string) string {
		return historyRows(map[string][][2]string{
			"input_text.pin":  {{secret, was}, {"after", after}},
			"input_text.name": {{"unseen", epoch(start.Add(time.Hour))}, {"Ada", was}},
		})
	}
	now := map[string]text{"input_text.pin": {"text", "e-pin"}, "input_text.name": {"text", "e-name"}}

	// Core shows the text mode, no pass has read it yet.
	r.setTexts(now)
	r.answers(rows(was), `{}`)
	if got := r.states(t, token, start, "input_text.pin", "input_text.name"); len(got["input_text.pin"]) != 0 {
		t.Fatalf("before the read that saw it readable: %v", got)
	}
	r.fire(t, entityRegistryEv, `{"action":"update","entity_id":"input_text.pin","changes":{}}`)
	entries, _ := r.lineageOf(t)
	if entries["input_text.pin"].Unveiled.IsZero() {
		t.Fatalf("not unveiled: %+v", entries)
	}
	after := epoch(entries["input_text.pin"].Unveiled.Add(time.Millisecond))
	r.answers(rows(after), `{}`)
	got := r.states(t, token, start, "input_text.pin", "input_text.name")
	if !slices.Equal(got["input_text.pin"], []string{"after"}) || !slices.Equal(got["input_text.name"], []string{"Ada"}) {
		t.Errorf("history: %v", got)
	}
	log := r.logbook(t, token, `{"when":`+was+`,"entity_id":"input_text.pin","state":"`+secret+`"}`,
		`{"when":`+after+`,"entity_id":"input_text.pin","state":"after"}`)
	if strings.Contains(log, secret) || !strings.Contains(log, "after") {
		t.Errorf("logbook: %s", log)
	}
}

// What a scene captured of a text is the text's state of then: it is left
// out where the text is gone, where its mode is not known, and where the
// capture itself was taken in password mode of a text readable today. The
// control: a capture that states the mode text of a text in text mode.
func TestServedSceneReadLeavesOutATextNotKnownToBeReadable(t *testing.T) {
	t.Parallel()
	captured := func(mode string) string { return `{"state":"` + secret + `","mode":"` + mode + `"}` }
	r, token := startSceneServer(t, map[string]string{
		"s1": `{"id":"s1","name":"Evening","entities":{"text.gone":` + captured("text") + `,"text.unloaded":` + captured("text") +
			`,"text.was":` + captured("password") + `,"text.plain":{"state":"Ada","mode":"text"}}}`,
	}, nil)
	entry := func(id, capabilities string) string {
		return `{"entity_id":"` + id + `","labels":[],"device_id":null,"area_id":null,"platform":"demo","name":null,"original_name":"T",` +
			`"icon":null,"device_class":null,"original_device_class":null,"entity_category":null,"capabilities":` + capabilities + `}`
	}
	r.addEntries(t, map[string]string{
		"text.gone": "null", "text.unloaded": entry("text.unloaded", "null"),
		"text.was": entry("text.was", `{"mode":"text"}`), "text.plain": entry("text.plain", `{"mode":"text"}`),
	})
	r.setRules(t, readEverything)
	got, isError := r.callToolWith(t, token, "scene_get", map[string]string{"entity_id": "scene.evening"})
	if isError || strings.Contains(got, secret) || !strings.Contains(got, "Ada") {
		t.Fatalf("scene_get: isError %t: %s", isError, got)
	}
}

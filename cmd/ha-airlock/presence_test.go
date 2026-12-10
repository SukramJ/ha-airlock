// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// presenceEntry is an entity registry entry of the platform, without
// labels.
func presenceEntry(id, platform string) string {
	return `{"entity_id":"` + id + `","labels":[],"device_id":null,"area_id":null,"platform":"` + platform + `",` +
		`"unique_id":"` + id + `","name":null,"original_name":"Test","icon":null,"device_class":null,` +
		`"original_device_class":null,"entity_category":null}`
}

// presenceHome is a Home Assistant with one entity of each presence kind
// beside a light and a sensor: a tracker, a person, a zone and a sensor
// of the proximity integration, which makes no entity of its own domain.
func presenceHome(t *testing.T, r *running) {
	t.Helper()
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	platforms := [][2]string{
		{"light.desk", "demo"},
		{"sensor.power", "demo"},
		{"device_tracker.phone", "mobile_app"},
		{"person.owner", "person"},
		{"zone.home", "zone"},
		{"sensor.home_nearest", "proximity"},
	}
	list := make([]string, 0, len(platforms))
	byID := make([]string, 0, len(platforms)+1)
	for _, p := range platforms {
		list = append(list, presenceEntry(p[0], p[1]))
		byID = append(byID, `"`+p[0]+`":`+presenceEntry(p[0], p[1]))
	}
	// The automation of the logbook has no registry entry: Core answers
	// null for it (components/config/entity_registry.py:151-175).
	byID = append(byID, `"automation.arrive":null`)
	r.home.CoreResults["config/entity_registry/list"] = "[" + strings.Join(list, ",") + "]"
	r.home.CoreResults["config/entity_registry/get_entries"] = "{" + strings.Join(byID, ",") + "}"
	r.home.CoreResults["get_states"] = `[` +
		`{"entity_id":"light.desk","state":"on","attributes":{}},` +
		`{"entity_id":"sensor.power","state":"12","attributes":{}},` +
		`{"entity_id":"device_tracker.phone","state":"Work","attributes":{"in_zones":["zone.work"]}},` +
		`{"entity_id":"person.owner","state":"Work","attributes":{"source":"device_tracker.phone"}},` +
		`{"entity_id":"zone.home","state":"0","attributes":{"persons":[]}},` +
		`{"entity_id":"sensor.home_nearest","state":"Owner","attributes":{}}]`
	r.home.CoreResults["history/history_during_period"] = `{}`
}

var presenceIDs = []string{"device_tracker.phone", "person.owner", "zone.home", "sensor.home_nearest"}

// G1 of ADR 0023: a client of the remote profile reads nothing that tells
// where someone is, whatever the rules say. On the server as main builds
// it, under a rule that reads everything, a remote client asking the
// states of a light, a sensor and every presence kind gets the light and
// the sensor, and the others listed as missing, as a denied entity is; a
// local client gets all six. A named read of each presence kind is
// refused to the remote client before it reaches Home Assistant, the
// proximity sensor among them, which only its platform tells.
func TestRemoteClientReadsNoPresenceNow(t *testing.T) {
	t.Parallel()
	all := append([]string{"light.desk", "sensor.power"}, presenceIDs...)
	for _, profile := range []string{rules.ProfileRemote, rules.ProfileLocal} {
		t.Run(profile, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			presenceHome(t, r)
			r.setRules(t, readEverything)
			accessToken := r.authorize(t, profile)

			text, isError := r.callToolWith(t, accessToken, "states_get", map[string]any{"entity_ids": all})
			if isError {
				t.Fatalf("states_get refused: %s", text)
			}
			var got struct {
				Data struct {
					States []struct {
						EntityID string `json:"entity_id"`
					} `json:"states"`
					Missing []string `json:"missing"`
				} `json:"data"`
			}
			if err := json.Unmarshal([]byte(text), &got); err != nil {
				t.Fatalf("decode %s: %v", text, err)
			}
			served := make([]string, 0, len(got.Data.States))
			for _, s := range got.Data.States {
				served = append(served, s.EntityID)
			}
			slices.Sort(served)
			want := slices.Sorted(slices.Values(all))
			wantMissing := []string{}
			if profile == rules.ProfileRemote {
				want = []string{"light.desk", "sensor.power"}
				wantMissing = slices.Sorted(slices.Values(presenceIDs))
			}
			if !slices.Equal(served, want) || !slices.Equal(append([]string{}, got.Data.Missing...), wantMissing) {
				t.Fatalf("served %v, missing %v; want %v and %v", served, got.Data.Missing, want, wantMissing)
			}
			if profile == rules.ProfileLocal {
				return
			}
			for _, id := range presenceIDs {
				text, isError := r.callToolWith(t, accessToken, "history_read",
					map[string]any{"start_time": time.Now().Add(-time.Hour).UTC().Format(time.RFC3339), "entity_ids": []string{"sensor.power", id}})
				decision, _, _ := r.lastRecord(t, "history_read")
				if !isError || decision != "remote_profile" {
					t.Errorf("history of %s: isError %t, decision %q: %s", id, isError, decision, text)
				}
			}
			if sent := r.sentCommand("history/history_during_period"); sent != 0 {
				t.Errorf("Home Assistant was asked %d times for the history", sent)
			}
		})
	}
}

// presenceLogbook is a logbook answer with an entry of each kind the
// floor reads: a light switched on by a person's change, whose context
// carries the person and its zone; a plain light entry with a message; an
// automation run whose message is its zone trigger; an entry of the
// proximity sensor; and one about no entity.
const presenceLogbook = `[` +
	`{"when":1,"entity_id":"light.desk","state":"on","context_entity_id":"person.owner","context_state":"Work"},` +
	`{"when":2,"entity_id":"light.desk","state":"off","message":"turned off"},` +
	`{"when":3,"entity_id":"automation.arrive","name":"Arrive","message":"triggered by person.owner entered Work",` +
	`"source":"person.owner entered Work","domain":"automation","context_user_id":"abc"},` +
	`{"when":4,"entity_id":"sensor.home_nearest","state":"Owner"},` +
	`{"when":5,"name":"Note","message":"the owner is at Work","domain":"logbook"}]`

// G2 of ADR 0023: a remote client's logbook carries no entry that tells
// where someone is. On the server as main builds it, under a rule that
// reads everything, the remote client gets the plain light entry and the
// automation's, each rebuilt to the declared keys: no entry through its
// context's person, none of the proximity sensor, none about no entity,
// and no free text. The local client gets every entry as Home Assistant
// gave it.
func TestRemoteLogbookCarriesNoPresenceRow(t *testing.T) {
	t.Parallel()
	for _, profile := range []string{rules.ProfileRemote, rules.ProfileLocal} {
		t.Run(profile, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			presenceHome(t, r)
			r.home.Mu.Lock()
			r.home.CoreResults["logbook/get_events"] = presenceLogbook
			r.home.Mu.Unlock()
			r.setRules(t, readEverything)
			accessToken := r.authorize(t, profile)

			text, isError := r.callToolWith(t, accessToken, "logbook_events", map[string]any{"start_time": "2026-12-01T00:00:00Z"})
			if isError {
				t.Fatalf("logbook_events refused: %s", text)
			}
			var got struct {
				Data struct {
					Events []map[string]any `json:"events"`
				} `json:"data"`
			}
			if err := json.Unmarshal([]byte(text), &got); err != nil {
				t.Fatalf("decode %s: %v", text, err)
			}
			if profile == rules.ProfileLocal {
				if len(got.Data.Events) != 5 {
					t.Fatalf("local got %d entries, want all 5: %s", len(got.Data.Events), text)
				}
				return
			}
			want := []map[string]any{
				{"when": float64(2), "entity_id": "light.desk", "state": "off"},
				{"when": float64(3), "entity_id": "automation.arrive"},
			}
			if len(got.Data.Events) != len(want) {
				t.Fatalf("remote got %s, want %v", text, want)
			}
			for i := range want {
				if len(got.Data.Events[i]) != len(want[i]) {
					t.Errorf("entry %d is %v, want %v", i, got.Data.Events[i], want[i])
				}
				for k, v := range want[i] {
					if got.Data.Events[i][k] != v {
						t.Errorf("entry %d is %v, want %v", i, got.Data.Events[i], want[i])
					}
				}
			}
			for _, leak := range []string{"Work", "person.owner", "home_nearest", "Owner"} {
				if strings.Contains(text, leak) {
					t.Errorf("the remote result carries %q: %s", leak, text)
				}
			}
		})
	}
}

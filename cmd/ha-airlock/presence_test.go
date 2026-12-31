// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/redact"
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
		{"automation.arrive", "automation"},
	}
	list := make([]string, 0, len(platforms))
	byID := make([]string, 0, len(platforms)+1)
	for _, p := range platforms {
		list = append(list, presenceEntry(p[0], p[1]))
		byID = append(byID, `"`+p[0]+`":`+presenceEntry(p[0], p[1]))
	}
	// A removed entity the recorder still holds has no registry entry:
	// Core answers null for it (components/config/entity_registry.py:151-175).
	byID = append(byID, `"sensor.gone":null`)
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
			r.setRules(t, readEverything, readEverythingRemote)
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
// proximity sensor; one about no entity; and one of an entity the
// registry no longer holds, as the recorder keeps a removed one's.
const presenceLogbook = `[` +
	`{"when":4102444801,"entity_id":"light.desk","state":"on","context_entity_id":"person.owner","context_state":"Work"},` +
	`{"when":4102444802,"entity_id":"light.desk","state":"off","message":"turned off"},` +
	`{"when":4102444803,"entity_id":"automation.arrive","name":"Arrive","message":"triggered by person.owner entered Work",` +
	`"source":"person.owner entered Work","domain":"automation","context_user_id":"abc"},` +
	`{"when":4102444804,"entity_id":"sensor.home_nearest","state":"Owner"},` +
	`{"when":4102444805,"name":"Note","message":"the owner is at Work","domain":"logbook"},` +
	`{"when":4102444806,"entity_id":"sensor.gone","state":"Owner"}]`

// G2 of ADR 0023: a remote client's logbook carries no entry that tells
// where someone is. On the server as main builds it, under a rule that
// reads everything, the remote client gets the plain light entry and the
// automation's, each rebuilt to the declared keys: no entry through its
// context's person, none of the proximity sensor, none about no entity,
// none of an entity the registry does not hold, and no free text. Asked
// for two entries it gets both, not a list cut before the floor left
// entries out, and the audit counts the four left out. The local client
// gets the first two entries as Home Assistant gave them, cut.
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
			r.setRules(t, readEverything, readEverythingRemote)
			accessToken := r.authorize(t, profile)

			text, isError := r.callToolWith(t, accessToken, "logbook_events", map[string]any{"start_time": "2026-12-01T00:00:00Z", "end_time": "2026-12-02T00:00:00Z", "limit": 2})
			if isError {
				t.Fatalf("logbook_events refused: %s", text)
			}
			var got struct {
				Data struct {
					Events    []map[string]any `json:"events"`
					Truncated bool             `json:"truncated"`
				} `json:"data"`
			}
			if err := json.Unmarshal([]byte(text), &got); err != nil {
				t.Fatalf("decode %s: %v", text, err)
			}
			if profile == rules.ProfileLocal {
				if len(got.Data.Events) != 2 || !got.Data.Truncated || got.Data.Events[0]["context_entity_id"] != "person.owner" {
					t.Fatalf("local got %s, want the first two entries as given, cut", text)
				}
				return
			}
			if got.Data.Truncated {
				t.Errorf("the remote result says it was cut: %s", text)
			}
			if !strings.Contains(r.auditText(t), `"omitted":4`) {
				t.Errorf("the audit does not count the four entries left out")
			}
			want := []map[string]any{
				{"when": float64(4102444802), "entity_id": "light.desk", "state": "off"},
				{"when": float64(4102444803), "entity_id": "automation.arrive"},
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

// commandsSent counts the commands Core's WebSocket received.
func commandsSent(r *running) int {
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	return len(r.home.CoreCommands)
}

// G4 of ADR 0023: every tool the catalogue declares local only is refused
// to a remote client before the rules, and before Home Assistant is asked,
// under a rule that allows it to every client; the same tool runs for a
// local client. The loop is over the catalogue, so a tool declared local
// only later is held by the same test.
func TestEveryLocalOnlyToolIsRefusedToARemoteClient(t *testing.T) {
	t.Parallel()
	var localOnly []catalog.Tool
	for _, tool := range catalog.All() {
		if tool.LocalOnly {
			localOnly = append(localOnly, tool)
		}
	}
	if len(localOnly) < 3 {
		t.Fatalf("%d tools are local only, want trace_list, system_log_list and repairs_list_issues at least", len(localOnly))
	}
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.setRules(t, readEverything, readEverythingRemote)
	remote, local := r.authorize(t, rules.ProfileRemote), r.authorize(t, rules.ProfileLocal)
	for _, tool := range localOnly {
		sent := commandsSent(r)
		text, isError := r.callToolWith(t, remote, tool.Name, map[string]any{})
		decision, _, result := r.lastRecord(t, tool.Name)
		if !isError || decision != "remote_profile" || result != "refused: a diagnosis whose text can name where someone is" || commandsSent(r) != sent {
			t.Errorf("%s for a remote client: isError %t, recorded %q %q, Home Assistant asked: %t: %s",
				tool.Name, isError, decision, result, commandsSent(r) != sent, text)
		}
		r.callToolWith(t, local, tool.Name, map[string]any{})
		if decision, _, _ := r.lastRecord(t, tool.Name); decision == "remote_profile" {
			t.Errorf("%s for a local client is refused for the profile", tool.Name)
		}
	}
}

// G3 of ADR 0023 (decision 10): a remote result carries no key that tells
// where someone is, on an entity outside the kinds the floor holds back.
// On the server as main builds it, under a rule that reads everything, a
// sensor carrying every presence key, as a travel-time sensor and a
// template copying a tracker do, is served to a remote client with each of
// those keys redacted and its other attributes kept, and to a local client
// with every value as Home Assistant gave it, but for a pair of
// coordinates, which no client gets. The keys are those read in
// Core for ADR 0023's decision 10, and the redact package's own set, so
// that neither a key dropped there nor one added later goes unheld.
func TestRemoteResultCarriesNoPresenceKey(t *testing.T) {
	t.Parallel()
	keys := slices.Concat([]string{
		"in_zones", "persons", "device_trackers", "gps_accuracy", "vertical_accuracy",
		"altitude", "course", "speed", "location", "location_name", "origin", "destination",
	}, redact.PresenceKeys())
	slices.Sort(keys)
	keys = slices.Compact(keys)
	attributes := map[string]any{
		"unit_of_measurement": "min", "time_zone": "Europe/Berlin",
		"trip": map[string]any{"origin": "52.1,4.3"}, "seen": "52.5200,13.4050",
	}
	const positions = 2
	for _, key := range keys {
		attributes[key] = "Main Street 1"
	}
	encoded, err := json.Marshal(attributes)
	if err != nil {
		t.Fatal(err)
	}
	for _, profile := range []string{rules.ProfileRemote, rules.ProfileLocal} {
		t.Run(profile, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			presenceHome(t, r)
			r.home.Mu.Lock()
			r.home.CoreResults["get_states"] = `[{"entity_id":"sensor.power","state":"12","attributes":` + string(encoded) + `}]`
			r.home.Mu.Unlock()
			r.setRules(t, readEverything, readEverythingRemote)
			accessToken := r.authorize(t, profile)

			text, isError := r.callToolWith(t, accessToken, "states_get", map[string]any{"entity_ids": []string{"sensor.power"}})
			if isError {
				t.Fatalf("states_get refused: %s", text)
			}
			var got struct {
				Data struct {
					States []struct {
						Attributes map[string]any `json:"attributes"`
					} `json:"states"`
				} `json:"data"`
			}
			if err := json.Unmarshal([]byte(text), &got); err != nil || len(got.Data.States) != 1 {
				t.Fatalf("decode %s: %v", text, err)
			}
			served := got.Data.States[0].Attributes
			want := "Main Street 1"
			if profile == rules.ProfileRemote {
				want = redact.Mark
			}
			for _, key := range keys {
				if served[key] != want {
					t.Errorf("%s: %v, want %q", key, served[key], want)
				}
			}
			if served["seen"] != redact.Mark || fmt.Sprint(served["trip"]) != "map[origin:"+redact.Mark+"]" {
				t.Errorf("a position was served: %v, %v", served["seen"], served["trip"])
			}
			if served["unit_of_measurement"] != "min" || served["time_zone"] != "Europe/Berlin" {
				t.Errorf("the other attributes were not kept: %v", served)
			}
			_, _, result := r.lastRecord(t, "states_get")
			wantCount := fmt.Sprintf("%d redactions", positions)
			if profile == rules.ProfileRemote {
				wantCount = fmt.Sprintf("%d redactions", len(keys)+positions)
			}
			if !strings.Contains(result, wantCount) {
				t.Errorf("audit result %q, want %q", result, wantCount)
			}
		})
	}
}

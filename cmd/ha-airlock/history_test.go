// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

const denyPrivateReads = `{"id":"deny-private","name":"Private","enabled":true,"clients":{},` +
	`"subject":{"labels":["private"]},"except":{},"classes":["read"],"effect":"deny"}`

// historyEntry is an entity registry entry of the sensor platform with
// the labels.
func historyEntry(id, labels string) string {
	return `{"entity_id":"` + id + `","labels":[` + labels + `],"device_id":null,"area_id":null,"platform":"demo",` +
		`"unique_id":"` + id + `","name":null,"original_name":"Test","icon":null,"device_class":null,` +
		`"original_device_class":null,"entity_category":null}`
}

// sentCommand counts the commands of the type Core received.
func (r *running) sentCommand(command string) int {
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	n := 0
	for _, c := range r.home.CoreCommands {
		if c == command {
			n++
		}
	}
	return n
}

// G4: a read of what the recorder kept is decided per named entity
// (ADR 0022, decisions 3 and 5). On the server as main builds it, under a
// rule that reads everything and one that denies the label private, a
// history or statistics read of registered entities runs; one that names
// a private entity among them is refused by the rules, and one that names
// an entity the entity registry does not hold — a removed entity, whose
// history the recorder still serves (notes/r0-diagnose-plan.md §5a,
// M3a') — is refused as unregistered. Neither refusal reaches Home
// Assistant.
func TestHistoryIsDecidedPerNamedEntity(t *testing.T) {
	t.Parallel()
	start := time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
	for name, c := range map[string]struct {
		tool, command string
		ids           []string
		decision      string
	}{
		"history of registered entities":        {tool: "history_read", command: "history/history_during_period", ids: []string{"sensor.a", "sensor.b"}, decision: "allow"},
		"history naming a private entity":       {tool: "history_read", command: "history/history_during_period", ids: []string{"sensor.a", "sensor.private"}, decision: "deny"},
		"history of a removed entity":           {tool: "history_read", command: "history/history_during_period", ids: []string{"sensor.a", "sensor.removed"}, decision: "unregistered"},
		"statistics of registered entities":     {tool: "statistics_read", command: "recorder/statistics_during_period", ids: []string{"sensor.a"}, decision: "allow"},
		"statistics naming a private entity":    {tool: "statistics_read", command: "recorder/statistics_during_period", ids: []string{"sensor.private", "sensor.b"}, decision: "deny"},
		"statistics of a removed entity":        {tool: "statistics_read", command: "recorder/statistics_during_period", ids: []string{"sensor.removed"}, decision: "unregistered"},
		"a removed private entity is the rules": {tool: "history_read", command: "history/history_during_period", ids: []string{"sensor.removed", "sensor.private"}, decision: "deny"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.home.Mu.Lock()
			r.home.CoreResults["config/entity_registry/list"] = "[" + historyEntry("sensor.a", "") + "," +
				historyEntry("sensor.b", "") + "," + historyEntry("sensor.private", `"private"`) + "]"
			r.home.CoreResults[c.command] = `{}`
			r.home.Mu.Unlock()
			r.setRules(t, readEverything, denyPrivateReads)
			accessToken := r.authorize(t, rules.ProfileLocal)

			args := map[string]any{"start_time": start}
			if c.tool == "history_read" {
				args["entity_ids"] = c.ids
			} else {
				args["statistic_ids"], args["period"] = c.ids, "hour"
			}
			text, isError := r.callToolWith(t, accessToken, c.tool, args)
			decision, _, _ := r.lastRecord(t, c.tool)
			sent := r.sentCommand(c.command)
			if c.decision == "allow" {
				// A history read whose answer holds no state at the
				// start looks back for it: more than one is sent.
				if isError || sent == 0 || decision != "allow" {
					t.Fatalf("isError %t, sent %d, decision %q, want it run: %s", isError, sent, decision, text)
				}
				return
			}
			if !isError || sent != 0 || decision != c.decision {
				t.Fatalf("isError %t, sent %d, decision %q, want refused as %s with nothing sent: %s", isError, sent, decision, c.decision, text)
			}
			// A refusal by the rules does not tell that an entity is not
			// in the registry.
			if c.decision == "deny" && strings.Contains(text, "registry") {
				t.Errorf("the refusal by the rules tells about the registry: %s", text)
			}
		})
	}
}

// G5: a client of the remote profile reads no history of where someone
// was, whatever the rules (ADR 0022, decision 6). On the server as main
// builds it, under a rule that reads everything for every client, a
// remote client's history read of a device tracker or a person, also
// among other entities, is refused before the rules and Home Assistant
// receives nothing; the same read of a sensor runs, and so does a local
// client's read of the device tracker.
func TestRemoteClientReadsNoPresenceHistory(t *testing.T) {
	t.Parallel()
	start := time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
	for name, c := range map[string]struct {
		profile string
		ids     []string
		refused bool
		future  bool
	}{
		"remote, a device tracker":       {profile: rules.ProfileRemote, ids: []string{"device_tracker.phone"}, refused: true},
		"remote, a person among sensors": {profile: rules.ProfileRemote, ids: []string{"sensor.a", "person.owner"}, refused: true},
		"remote, a sensor":               {profile: rules.ProfileRemote, ids: []string{"sensor.a"}},
		"local, a device tracker":        {profile: rules.ProfileLocal, ids: []string{"device_tracker.phone", "person.owner"}},
		// A start in the future fails the floor's read of the arguments;
		// a moment later it would pass the rules' step. Refused as it is.
		"remote, a start not yet come": {profile: rules.ProfileRemote, ids: []string{"device_tracker.phone"}, refused: true, future: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.home.Mu.Lock()
			r.home.CoreResults["config/entity_registry/list"] = "[" + historyEntry("sensor.a", "") + "," +
				historyEntry("device_tracker.phone", "") + "," + historyEntry("person.owner", "") + "]"
			r.home.CoreResults["history/history_during_period"] = `{}`
			r.home.Mu.Unlock()
			r.setRules(t, readEverything, readEverythingRemote)
			accessToken := r.authorize(t, c.profile)

			from := start
			if c.future {
				from = time.Now().Add(time.Minute).UTC().Format(time.RFC3339)
			}
			text, isError := r.callToolWith(t, accessToken, "history_read", map[string]any{"start_time": from, "entity_ids": c.ids})
			decision, _, result := r.lastRecord(t, "history_read")
			sent := r.sentCommand("history/history_during_period")
			if !c.refused {
				// A history read whose answer holds no state at the
				// start looks back for it: more than one is sent.
				if isError || sent == 0 || decision != "allow" {
					t.Fatalf("isError %t, sent %d, decision %q, want it run: %s", isError, sent, decision, text)
				}
				return
			}
			want := "remote_profile"
			if c.future {
				want, result = "invalid_arguments", "refused"
			}
			if !isError || sent != 0 || decision != want || !strings.HasPrefix(result, "refused") {
				t.Fatalf("isError %t, sent %d, recorded %q %q, want refused for the profile with nothing sent: %s",
					isError, sent, decision, result, text)
			}
			if waiting := r.approvals(t); len(waiting) != 0 {
				t.Errorf("the owner is asked about it: %+v", waiting)
			}
		})
	}
}

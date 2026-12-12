// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

const mediaPlayers = `{"domains":["media_player"]}`

// playerStates is the state of media_player.living_room with the source
// list Home Assistant states for it.
func playerStates(sources string) string {
	return `[{"entity_id":"media_player.living_room","state":"on","attributes":{"source_list":` + sources + `}}]`
}

// A source the player does not list is refused before Home Assistant is
// asked to select it, on the server as main builds it: Core would pass
// any text on to the integration (ADR 0025, decision 3). A listed source
// waits under a rule that asks; once approved it runs, but not after the
// list changed: the approval is bound to the list as the gate read it.
func TestServedSourceOutsideTheListIsRefused(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.put(map[string]string{"config/entity_registry/get": lockEntry("demo"), "get_states": playerStates(`["TV","Radio"]`)})
	r.setRules(t, readEverything, rule("players", `{"profile":"local"}`, mediaPlayers, "control", "ask"))
	accessToken := r.authorize(t, "local")
	const tool = "media_player_select_source"

	text, isError := r.callToolWith(t, accessToken, tool, map[string]any{"entity_id": "media_player.living_room", "source": "Netflix"})
	if !isError || len(r.approvals(t)) != 0 || strings.Contains(text, "Radio") {
		t.Fatalf("an unlisted source: isError %t, waiting %d: %s", isError, len(r.approvals(t)), text)
	}

	args := map[string]any{"entity_id": "media_player.living_room", "source": "TV"}
	if text, _ := r.callToolWith(t, accessToken, tool, args); !strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("a listed source does not wait: %s", text)
	}
	waiting := r.approvals(t)
	if len(waiting) != 1 || waiting[0].Summary != "Switch media_player.living_room to the source “TV”" {
		t.Fatalf("the page shows %+v", waiting)
	}
	if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
		t.Fatalf("approve: status %d: %s", got.status, got.body)
	}
	// The list changed while the approval waited: the approval was for
	// another list, so the call waits again and nothing is sent.
	r.put(map[string]string{"get_states": playerStates(`["TV","Radio","Game"]`)})
	if text, _ := r.callToolWith(t, accessToken, tool, args); !strings.HasPrefix(text, "NOT RUN YET") || len(serviceCalls(r.home, "media_player.select_source")) != 0 {
		t.Fatalf("an approval for another list ran: %s", text)
	}
	// Under the list it was approved for, it runs, with the source as given.
	r.put(map[string]string{"get_states": playerStates(`["TV","Radio"]`)})
	if text, isError := r.callToolWith(t, accessToken, tool, args); isError || strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("after the approval: isError %t: %s", isError, text)
	}
	sent := serviceCalls(r.home, "media_player.select_source")
	var call map[string]json.RawMessage
	if len(sent) != 1 || json.Unmarshal(sent[0], &call) != nil || string(call["service_data"]) != `{"source":"TV"}` {
		t.Fatalf("Core received %s", sent)
	}
}

// A universal media player is refused before anything is sent, whatever
// the rules (ADR 0025, decision 4): it runs the owner's commands or the
// service on whichever child is active. The control is the same call on
// a player of the demo integration, which runs.
func TestServedUniversalPlayerIsRefused(t *testing.T) {
	t.Parallel()
	for _, platform := range []string{"universal", "demo"} {
		t.Run(platform, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.put(map[string]string{"config/entity_registry/get": lockEntry(platform)})
			r.setRules(t, readEverything, rule("players", `{"profile":"local"}`, mediaPlayers, "control", "allow"))
			accessToken := r.authorize(t, "local")

			text, isError := r.callToolWith(t, accessToken, "media_player_media_pause", map[string]any{"entity_id": "media_player.living_room"})
			decision, _, _ := r.lastRecord(t, "media_player_media_pause")
			sent := len(serviceCalls(r.home, "media_player.media_pause"))
			if platform == "demo" {
				if isError || decision != "allow" || sent != 1 {
					t.Fatalf("control: isError %t, recorded %q, sent %d: %s", isError, decision, sent, text)
				}
				return
			}
			if !isError || decision != "forwards" || sent != 0 {
				t.Fatalf("isError %t, recorded %q, sent %d: %s", isError, decision, sent, text)
			}
		})
	}
}

// A media player grouped with another is refused before anything is
// sent, whatever the rules (ADR 0025, decision 4): a grouped speaker runs
// play, pause and its source on the group's coordinator, another entity
// the rules did not decide (components/sonos/media_player.py:192-195,
// :382-393, :454-480 @7cabde12812). The controls are the player alone in its group,
// and one without the attribute, which both run.
func TestServedGroupedPlayerIsRefused(t *testing.T) {
	t.Parallel()
	for name, members := range map[string]string{
		"grouped": `["media_player.kitchen","media_player.living_room"]`,
		"alone":   `["media_player.living_room"]`,
		"none":    `null`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.put(map[string]string{
				"config/entity_registry/get": lockEntry("sonos"),
				"get_states":                 `[{"entity_id":"media_player.living_room","state":"playing","attributes":{"group_members":` + members + `}}]`,
			})
			r.setRules(t, readEverything, rule("players", `{"profile":"local"}`, `{"entities":["media_player.living_room"]}`, "control", "allow"))
			accessToken := r.authorize(t, "local")

			text, isError := r.callToolWith(t, accessToken, "media_player_media_pause", map[string]any{"entity_id": "media_player.living_room"})
			decision, _, _ := r.lastRecord(t, "media_player_media_pause")
			sent := len(serviceCalls(r.home, "media_player.media_pause"))
			if name != "grouped" {
				if isError || decision != "allow" || sent != 1 {
					t.Fatalf("control: isError %t, recorded %q, sent %d: %s", isError, decision, sent, text)
				}
				return
			}
			if !isError || decision != "forwards" || sent != 0 {
				t.Fatalf("isError %t, recorded %q, sent %d: %s", isError, decision, sent, text)
			}
		})
	}
}

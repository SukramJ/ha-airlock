// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"net/http"
	"strings"
	"testing"
)

// soundModeOn is a step that selects the sound mode on player.
func soundModeOn(player, mode string) map[string]any {
	return map[string]any{
		"action": "media_player.select_sound_mode", "target": map[string]any{"entity_id": player},
		"data": map[string]any{"sound_mode": mode},
	}
}

// crossedLists is tv's state whose source list holds "Movie" and whose
// sound mode list does not: a sound mode answered from the source list
// would pass.
const crossedLists = `{"source_list":["Movie","TV"],"sound_mode_list":["Music","Stereo"]}`

// A sound mode the player does not list is refused before the owner is
// asked, on the server as main builds it (ADR 0034, M3): Core hands it on
// unchecked. A word the source list holds is not a sound mode. A listed
// one waits under a rule that asks, and the approval is bound to the
// list as read.
func TestServedSoundModeThePlayerDoesNotListIsRefused(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.put(map[string]string{
		"config/entity_registry/get": lockEntry("demo"),
		"get_states":                 `[{"entity_id":"media_player.living_room","state":"on","attributes":` + crossedLists + `}]`,
	})
	r.setRules(t, readEverything, rule("players", `{"profile":"local"}`, mediaPlayers, "control", "ask"))
	accessToken := r.authorize(t, "local")
	const tool = "media_player_select_sound_mode"

	text, isError := r.callToolWith(t, accessToken, tool, map[string]any{"entity_id": "media_player.living_room", "sound_mode": "Movie"})
	if !isError || len(r.approvals(t)) != 0 || strings.Contains(text, "Stereo") {
		t.Fatalf("a mode of the source list: isError %t, waiting %d: %s", isError, len(r.approvals(t)), text)
	}
	args := map[string]any{"entity_id": "media_player.living_room", "sound_mode": "Music"}
	if text, _ := r.callToolWith(t, accessToken, tool, args); !strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("a listed sound mode does not wait: %s", text)
	}
	waiting := r.approvals(t)
	if len(waiting) != 1 || waiting[0].Summary != "Switch media_player.living_room to the sound mode “Music”" {
		t.Fatalf("the page shows %+v", waiting)
	}
	if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
		t.Fatalf("approve: status %d: %s", got.status, got.body)
	}
	r.put(map[string]string{"get_states": `[{"entity_id":"media_player.living_room","state":"on","attributes":{"sound_mode_list":["Music"]}}]`})
	if text, _ := r.callToolWith(t, accessToken, tool, args); !strings.HasPrefix(text, "NOT RUN YET") ||
		len(serviceCalls(r.home, "media_player.select_sound_mode")) != 0 {
		t.Fatalf("an approval for another list ran: %s", text)
	}
}

// A script or an automation that selects a sound mode is answered from
// the player's sound mode list, never from its source list (ADR 0034,
// M4): a listed mode runs by the rules for both profiles; a mode only the
// source list holds waits locally and is refused remotely.
func TestServedRunSelectingASoundModeIsAnsweredFromTheSoundModeList(t *testing.T) {
	t.Parallel()
	for _, k := range runKinds() {
		t.Run(k.tool, func(t *testing.T) {
			t.Parallel()
			r, local, remote := startContentRunServer(t)
			r.setTV(t, crossedLists)
			k.store(r, k.config(t, soundModeOn(tv, "Music")))
			for _, token := range []string{local, remote} {
				if text, isError := r.callToolWith(t, token, k.tool, k.args()); isError || strings.HasPrefix(text, "NOT RUN YET") {
					t.Fatalf("a listed sound mode: isError %t: %s", isError, text)
				}
			}
			k.store(r, k.config(t, soundModeOn(tv, "Movie")))
			text, isError := r.callToolWith(t, remote, k.tool, k.args())
			if decision, _, _ := r.lastRecord(t, k.tool); !isError || decision != "remote_profile" {
				t.Fatalf("remote: isError %t, recorded %q: %s", isError, decision, text)
			}
			if text, _ := r.callToolWith(t, local, k.tool, k.args()); !strings.HasPrefix(text, "NOT RUN YET") {
				t.Fatalf("a mode of the source list does not wait: %s", text)
			}
		})
	}
}

// A write that selects a sound mode the player does not list is refused
// with content_refused at the mode's place, as an unlisted source is (ADR
// 0030, decision S6; ADR 0034, M4). The control: a listed one is written.
func TestServedScriptSelectingAnUnlistedSoundModeIsRefused(t *testing.T) {
	t.Parallel()
	r, accessToken := startSourceAutomationServer(t)
	r.setTV(t, crossedLists)
	const place = `actions[0].data["sound_mode"]`
	before := r.storedAutomations()[automationKey]
	text, isError := r.callToolWith(t, accessToken, "automation_update",
		map[string]any{"entity_id": "automation.evening", "actions": []any{soundModeOn(tv, "Movie")}})
	decision, _, result := r.lastRecord(t, "automation_update")
	if !isError || decision != "content_refused" || !strings.Contains(result, place) || len(r.approvals(t)) != 0 ||
		r.storedAutomations()[automationKey] != before {
		t.Fatalf("isError %t, recorded %q %q: %s", isError, decision, result, text)
	}
	if text, isError := r.writeServed(t, accessToken, "automation_update",
		map[string]any{"entity_id": "automation.evening", "actions": []any{soundModeOn(tv, "Music")}}); isError {
		t.Fatalf("control: a listed sound mode: %s", text)
	}
}

// A scene that sets a player's sound mode is answered from the player's
// sound mode list (ADR 0034, M4): a listed mode runs by the rules, a mode
// only the source list holds waits; a scene write with it is refused at
// its place.
func TestServedSceneSettingASoundModeIsAnsweredFromThePlayersList(t *testing.T) {
	t.Parallel()
	r, local, _ := startContentRunServer(t)
	// sceneFile sets tv's lists to its own: the crossed lists after it.
	r.sceneFile(t, map[string]any{"state": "on", "sound_mode": "Music"})
	r.setTV(t, crossedLists)
	if text, isError := r.callToolWith(t, local, sceneTurnOn, evening); isError || strings.HasPrefix(text, "NOT RUN YET") {
		_, _, result := r.lastRecord(t, sceneTurnOn)
		t.Fatalf("a listed sound mode: isError %t, recorded %q: %s", isError, result, text)
	}
	r.sceneFile(t, map[string]any{"state": "on", "sound_mode": "Movie"})
	r.setTV(t, crossedLists)
	if text, _ := r.callToolWith(t, local, sceneTurnOn, evening); !strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("a mode of the source list does not wait: %s", text)
	}

	w, accessToken := startSourceSceneServer(t)
	w.setTV(t, crossedLists)
	const place = `entities["` + tv + `"].sound_mode`
	text, isError := w.callToolWith(t, accessToken, "scene_update", map[string]any{"entity_id": "scene.evening", "entities": tvAt(map[string]any{"sound_mode": "Movie"})})
	if decision, _, result := w.lastRecord(t, "scene_update"); !isError || decision != "content_refused" || !strings.Contains(result, place) {
		t.Fatalf("write: isError %t, recorded %q %q: %s", isError, decision, result, text)
	}
	if text, isError := w.writeServed(t, accessToken, "scene_update",
		map[string]any{"entity_id": "scene.evening", "entities": tvAt(map[string]any{"sound_mode": "Music"})}); isError {
		t.Fatalf("control: a listed sound mode: %s", text)
	}
}

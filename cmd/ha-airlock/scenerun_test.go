// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// callEvening is a script step activating scene.evening.
var callEvening = map[string]any{"action": "scene.turn_on", "target": map[string]any{"entity_id": "scene.evening"}}

// sceneFile makes scene.evening, of Home Assistant's own platform and under
// the key s1, set light.unmatched on and tv to the entry given, both in its
// state and in the scene editor's file; members, where given, are what
// the state names instead. tv lists the sources TV and Radio.
func (r *running) sceneFile(t *testing.T, tvEntry map[string]any, members ...string) {
	t.Helper()
	file, err := json.Marshal(map[string]any{"id": "s1", "name": "Evening", "entities": map[string]any{"light.unmatched": "on", tv: tvEntry}})
	if err != nil {
		t.Fatal(err)
	}
	if members == nil {
		members = []string{"light.unmatched", tv}
	}
	named, _ := json.Marshal(members)
	r.home.Mu.Lock()
	r.home.Scenes["s1"] = string(file)
	r.home.CoreResults["get_states"] = "[" + sceneStates + `,{"entity_id":"scene.evening","state":"unknown","attributes":{"entity_id":` + string(named) + `}}]`
	r.home.Mu.Unlock()
	r.setSources(t, `["TV","Radio"]`)
}

// dropSceneFile takes s1 out of the scene editor's file, as a scene in an
// included YAML file with an id is absent from it.
func (r *running) dropSceneFile() {
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	delete(r.home.Scenes, "s1")
}

// waitsUnread asserts that the scene run waits locally as not read whole
// and is refused to the remote profile, nothing sent.
func (r *running) waitsUnread(t *testing.T, local, remote, tool string, args map[string]any, sent func() int) {
	t.Helper()
	before := sent()
	text, isError := r.callToolWith(t, remote, tool, args)
	if decision, _, _ := r.lastRecord(t, tool); !isError || decision != "remote_profile" || len(r.approvals(t)) != 0 {
		t.Fatalf("remote: isError %t, recorded %q: %s", isError, decision, text)
	}
	if text, _ := r.callToolWith(t, local, tool, args); !strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("does not wait: %s", text)
	}
	waiting := r.approvals(t)
	if len(waiting) != 1 || !strings.Contains(waiting[0].Summary, "cannot read everything it does") {
		t.Fatalf("the page shows %+v", waiting)
	}
	if n := sent(); n != before {
		t.Fatalf("sent before the approval: %d, want %d", n, before)
	}
	if got := r.decide(t, waiting[0].ID, false); got.status != http.StatusOK {
		t.Fatalf("deny: status %d: %s", got.status, got.body)
	}
}

// A scene that sets a source the player lists runs by the rules, for both
// profiles, on the server as main builds it (ADR 0031). One that sets a
// source the player does not list waits for the owner, who is shown the
// player marked and not the source; a client of the remote profile is
// refused it with nothing waiting. Once approved it runs. The control is
// the listed source.
func TestServedSceneSettingAnUnlistedSourceWaits(t *testing.T) {
	t.Parallel()
	r, local, remote := startContentRunServer(t)
	r.sceneFile(t, map[string]any{"state": "on", "source": "TV", "volume_level": 0.4})
	for _, token := range []string{local, remote} {
		if text, isError := r.callToolWith(t, token, sceneTurnOn, evening); isError || strings.HasPrefix(text, "NOT RUN YET") {
			t.Fatalf("a listed source: isError %t: %s", isError, text)
		}
	}
	if audit := r.auditText(t); !strings.Contains(audit, `\"Listed\":true`) {
		t.Fatalf("no record holds a listed answer")
	}

	r.sceneFile(t, map[string]any{"state": "on", "source": "Netflix"})
	text, isError := r.callToolWith(t, remote, sceneTurnOn, evening)
	if decision, _, result := r.lastRecord(t, sceneTurnOn); !isError || decision != "remote_profile" || !strings.Contains(result, tv) ||
		len(r.approvals(t)) != 0 {
		t.Fatalf("remote: isError %t, recorded %q %q: %s", isError, decision, result, text)
	}
	if text, _ := r.callToolWith(t, local, sceneTurnOn, evening); !strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("an unlisted source does not wait: %s", text)
	}
	waiting := r.approvals(t)
	if len(waiting) != 1 || strings.Join(unlistedMarks(t, waiting[0]), ",") != tv ||
		strings.Contains(waiting[0].Summary, "Netflix") || strings.Contains(string(waiting[0].Entities), "Netflix") {
		t.Fatalf("the page shows %+v", waiting)
	}
	if n := r.activations(); n != 2 {
		t.Fatalf("sent before the approval: %d activations", n)
	}
	if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
		t.Fatalf("approve: status %d: %s", got.status, got.body)
	}
	if text, isError := r.callToolWith(t, local, sceneTurnOn, evening); isError || r.activations() != 3 {
		t.Fatalf("after the approval: isError %t, sent %d: %s", isError, r.activations(), text)
	}
}

// A scene whose media player carries an attribute Core reproduces through
// a service no tool calls is not read whole (ADR 0031): it waits locally
// and is refused to the remote profile, whatever state it sets.
func TestServedSceneWithAttributeNoToolSetsIsUnread(t *testing.T) {
	t.Parallel()
	for name, entry := range map[string]map[string]any{
		"a media content": {"state": "playing", "media_content_type": "music", "media_content_id": "x"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r, local, remote := startContentRunServer(t)
			r.sceneFile(t, entry)
			r.waitsUnread(t, local, remote, sceneTurnOn, evening, r.activations)
		})
	}
}

// A scene that mutes or unmutes a player is read whole since a tool sets
// the mute (ADR 0034, M5): it runs by the rules at once, for both
// profiles. The control: a mute written as text is not what the tool
// sends, and the scene waits, unread.
func TestServedSceneThatMutesAPlayerRunsByTheRules(t *testing.T) {
	t.Parallel()
	for name, entry := range map[string]map[string]any{
		"a mute":          {"state": "on", "is_volume_muted": true},
		"a mute when off": {"state": "off", "is_volume_muted": false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r, local, remote := startContentRunServer(t)
			r.sceneFile(t, entry)
			for _, token := range []string{local, remote} {
				if text, isError := r.callToolWith(t, token, sceneTurnOn, evening); isError || strings.HasPrefix(text, "NOT RUN YET") {
					t.Fatalf("isError %t: %s", isError, text)
				}
			}
			if r.activations() != 2 || len(r.approvals(t)) != 0 {
				t.Fatalf("sent %d, waiting %+v", r.activations(), r.approvals(t))
			}
		})
	}
	r, local, remote := startContentRunServer(t)
	r.sceneFile(t, map[string]any{"state": "on", "is_volume_muted": "true"})
	r.waitsUnread(t, local, remote, sceneTurnOn, evening, r.activations)
}

// The scene editor's file is what runs only while it names what Home
// Assistant loaded (ADR 0031): a file naming other entities than the
// scene's state, or no file under the scene's id (a scene in an included
// file, a reload pending), makes the run of a scene that sets a media
// player not read whole. The control: the same scene with its file runs.
func TestServedSceneWhoseFileDiffersFromItsStateIsUnread(t *testing.T) {
	t.Parallel()
	r, local, remote := startContentRunServer(t)
	r.sceneFile(t, map[string]any{"state": "on", "source": "TV"})
	if text, isError := r.callToolWith(t, local, sceneTurnOn, evening); isError || strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("control: isError %t: %s", isError, text)
	}
	r.sceneFile(t, map[string]any{"state": "on", "source": "TV"}, tv)
	r.waitsUnread(t, local, remote, sceneTurnOn, evening, r.activations)
	r.sceneFile(t, map[string]any{"state": "on", "source": "TV"})
	r.dropSceneFile()
	r.waitsUnread(t, local, remote, sceneTurnOn, evening, r.activations)
}

// A scene of lights alone is decided over the entities its state names,
// which is an attribute an administrator or customize can write: where the
// scene's file names others, the run is not read whole. The controls: the
// same names, in any case of letters, and no file, where the state is all
// there is.
func TestServedSceneWhoseStateNamesOtherEntitiesThanItsFileWaits(t *testing.T) {
	t.Parallel()
	r, local, remote := startContentRunServer(t)
	file := func(names string) {
		r.sceneEntries(t, map[string]any{"light.unmatched": "on"})
		r.home.Mu.Lock()
		defer r.home.Mu.Unlock()
		r.home.Scenes["s1"] = `{"id":"s1","name":"Evening","entities":{` + names + `}}`
	}
	file(`"light.Unmatched":"on"`)
	r.runsAtOnce(t, local, remote, "the same names")
	file(`"light.unmatched":"on","lock.x":"unlocked"`)
	r.waitsUnread(t, local, remote, sceneTurnOn, evening, r.activations)
	file(`"light.unmatched":"on"`)
	r.dropSceneFile()
	r.runsAtOnce(t, local, remote, "no file")
}

// An approval of a scene that sets a media player is bound to the
// players' entries (ADR 0031): approved for an unlisted source, it waits
// again, sending nothing, once the volume it sets changed; set back, it
// runs.
func TestAnApprovedSceneDoesNotRunAChangedSource(t *testing.T) {
	t.Parallel()
	r, local, _ := startContentRunServer(t)
	r.sceneFile(t, map[string]any{"state": "on", "source": "Netflix", "volume_level": 0.4})
	if text, _ := r.callToolWith(t, local, sceneTurnOn, evening); !strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("does not wait: %s", text)
	}
	waiting := r.approvals(t)
	if len(waiting) != 1 {
		t.Fatalf("waiting %+v", waiting)
	}
	if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
		t.Fatalf("approve: status %d: %s", got.status, got.body)
	}
	r.sceneFile(t, map[string]any{"state": "on", "source": "Netflix", "volume_level": 1})
	if text, _ := r.callToolWith(t, local, sceneTurnOn, evening); !strings.HasPrefix(text, "NOT RUN YET") || r.activations() != 0 {
		t.Fatalf("an approval for other attributes ran: sent %d: %s", r.activations(), text)
	}
	r.sceneFile(t, map[string]any{"state": "on", "source": "Netflix", "volume_level": 0.4})
	if text, isError := r.callToolWith(t, local, sceneTurnOn, evening); isError || r.activations() != 1 {
		t.Fatalf("under the approved attributes: isError %t, sent %d: %s", isError, r.activations(), text)
	}
}

// A script or an automation calling a scene is decided by what the scene
// sets on its media player as the scene's own run is (ADR 0031): a listed
// source runs for both profiles; an unlisted one waits locally with the
// player marked and is refused to the remote profile; an approval of it
// does not hold once the player's entry changed.
func TestServedScriptCallingASceneWithAnUnlistedSourceWaits(t *testing.T) {
	t.Parallel()
	for _, k := range runKinds() {
		t.Run(k.tool, func(t *testing.T) {
			t.Parallel()
			r, local, remote := startContentRunServer(t)
			// The callee is decided for control as a member of the run.
			r.addEntries(t, map[string]string{"scene.evening": storedSceneEntry})
			k.store(r, k.config(t, callEvening))
			r.sceneFile(t, map[string]any{"state": "on", "source": "TV"})
			for _, token := range []string{local, remote} {
				if text, isError := r.callToolWith(t, token, k.tool, k.args()); isError || strings.HasPrefix(text, "NOT RUN YET") {
					t.Fatalf("a listed source in the scene: isError %t: %s", isError, text)
				}
			}
			sent := k.sent(r)
			r.sceneFile(t, map[string]any{"state": "on", "source": "Netflix"})
			text, isError := r.callToolWith(t, remote, k.tool, k.args())
			if decision, _, _ := r.lastRecord(t, k.tool); !isError || decision != "remote_profile" || len(r.approvals(t)) != 0 {
				t.Fatalf("remote: isError %t, recorded %q: %s", isError, decision, text)
			}
			if text, _ := r.callToolWith(t, local, k.tool, k.args()); !strings.HasPrefix(text, "NOT RUN YET") {
				t.Fatalf("an unlisted source in the scene does not wait: %s", text)
			}
			waiting := r.approvals(t)
			if len(waiting) != 1 || strings.Join(unlistedMarks(t, waiting[0]), ",") != tv {
				t.Fatalf("the page shows %+v", waiting)
			}
			if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
				t.Fatalf("approve: status %d: %s", got.status, got.body)
			}
			r.sceneFile(t, map[string]any{"state": "on", "source": "Netflix", "volume_level": 0.2})
			if text, _ := r.callToolWith(t, local, k.tool, k.args()); !strings.HasPrefix(text, "NOT RUN YET") || k.sent(r) != sent {
				t.Fatalf("an approval for another scene ran: sent %d: %s", k.sent(r), text)
			}
			r.sceneFile(t, map[string]any{"state": "on", "source": "Netflix"})
			if text, isError := r.callToolWith(t, local, k.tool, k.args()); isError || k.sent(r) != sent+1 {
				t.Fatalf("under the approved scene: isError %t, sent %d: %s", isError, k.sent(r), text)
			}
		})
	}
}

// An approval of a scene not read whole is bound to its players' entries
// too (ADR 0031): approved for one media content, it waits again once the
// entry plays another, which the same reason would otherwise hide.
func TestAnApprovedUnreadSceneDoesNotRunChangedAttributes(t *testing.T) {
	t.Parallel()
	r, local, _ := startContentRunServer(t)
	r.sceneFile(t, map[string]any{"state": "playing", "media_content_type": "music", "media_content_id": "x"})
	if text, _ := r.callToolWith(t, local, sceneTurnOn, evening); !strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("does not wait: %s", text)
	}
	waiting := r.approvals(t)
	if len(waiting) != 1 {
		t.Fatalf("waiting %+v", waiting)
	}
	if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
		t.Fatalf("approve: status %d: %s", got.status, got.body)
	}
	r.sceneFile(t, map[string]any{"state": "playing", "media_content_type": "music", "media_content_id": "y"})
	if text, _ := r.callToolWith(t, local, sceneTurnOn, evening); !strings.HasPrefix(text, "NOT RUN YET") || r.activations() != 0 {
		t.Fatalf("an approval for another entry ran: sent %d: %s", r.activations(), text)
	}
	r.sceneFile(t, map[string]any{"state": "playing", "media_content_type": "music", "media_content_id": "x"})
	if text, isError := r.callToolWith(t, local, sceneTurnOn, evening); isError || r.activations() != 1 {
		t.Fatalf("under the approved entry: isError %t, sent %d: %s", isError, r.activations(), text)
	}
}

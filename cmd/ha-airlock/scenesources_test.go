// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"strings"
	"testing"
)

// startSourceSceneServer starts the scene server with the stored scene s1
// holding light.allowed, and tv registered and listing the source TV. The
// scene's own entry is in the registry too, for the written view.
func startSourceSceneServer(t *testing.T) (r *running, accessToken string) {
	t.Helper()
	r, accessToken = startSceneServer(t, map[string]string{"s1": `{"id":"s1","name":"Evening","entities":{"light.allowed":"on"}}`}, nil)
	r.addEntries(t, map[string]string{tv: toolEntities[tv], "scene.evening": storedSceneEntry})
	r.setSources(t, `["TV"]`)
	return r, accessToken
}

// tvAt is a scene's entities setting tv on with the attributes given.
func tvAt(attributes map[string]any) map[string]any {
	entry := map[string]any{"state": "on"}
	for k, v := range attributes {
		entry[k] = v
	}
	return map[string]any{tv: entry}
}

// A scene write whose media player is set to a source the player does not
// list is refused with content_refused at the source's place, nothing
// waiting and nothing written, as a script's is (ADR 0031, ADR 0030
// decision S6); a player without a state is refused alike. An attribute
// Core reproduces through a service no tool calls is refused at its place.
// The control: a listed source, a volume and a mute (ADR 0034) are
// written after the approval.
func TestServedSceneWriteWithAnUnlistedSourceIsRefused(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		sources    string
		attributes map[string]any
		place      string
	}{
		"unlisted":     {`["TV"]`, map[string]any{"source": "Netflix"}, `entities["` + tv + `"].source`},
		"no state":     {"", map[string]any{"source": "TV"}, `entities["` + tv + `"].source`},
		"a sound mode": {`["TV"]`, map[string]any{"sound_mode": "movie"}, `entities["` + tv + `"].sound_mode`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r, accessToken := startSourceSceneServer(t)
			r.setSources(t, c.sources)
			before, _ := r.storedScene("s1")
			text, isError := r.callToolWith(t, accessToken, "scene_update",
				map[string]any{"entity_id": "scene.evening", "entities": tvAt(c.attributes)})
			decision, _, result := r.lastRecord(t, "scene_update")
			after, _ := r.storedScene("s1")
			if !isError || decision != "content_refused" || !strings.Contains(result, c.place) || !strings.Contains(text, c.place) ||
				len(r.approvals(t)) != 0 || after != before {
				t.Fatalf("isError %t, recorded %q %q, waiting %d: %s", isError, decision, result, len(r.approvals(t)), text)
			}
		})
	}

	r, accessToken := startSourceSceneServer(t)
	if text, isError := r.writeServed(t, accessToken, "scene_update",
		map[string]any{"entity_id": "scene.evening", "entities": tvAt(map[string]any{"source": "TV", "volume_level": 0.4, "is_volume_muted": true})}); isError {
		t.Fatalf("control: a listed source: %s", text)
	}
	if stored, _ := r.storedScene("s1"); !strings.Contains(stored, `"source":"TV"`) {
		t.Fatalf("control: stored %s", stored)
	}
}

// The written view flags a written scene whose media player carries an
// attribute no tool sets, at the attribute's place, and one whose source
// the player no longer lists (ADR 0031): allowed while it lists it.
func TestServedWrittenSceneIsFlaggedForARefusedAttribute(t *testing.T) {
	t.Parallel()
	r, accessToken := startSourceSceneServer(t)
	if text, isError := r.writeServed(t, accessToken, "scene_update",
		map[string]any{"entity_id": "scene.evening", "entities": tvAt(map[string]any{"source": "TV"})}); isError {
		t.Fatalf("the served write failed: %s", text)
	}
	if item := r.oneWritten(t); item.State != "allowed" {
		t.Fatalf("while listed: %+v", item)
	}
	r.setSources(t, `["Radio"]`)
	if item := r.oneWritten(t); item.State != "flagged" || item.Decision != "content_refused" || item.Place != `entities["`+tv+`"].source` {
		t.Fatalf("once unlisted: %+v", item)
	}
	r.setSources(t, `["TV"]`)
	stored, _ := r.storedScene("s1")
	r.putScene("s1", strings.Replace(stored, `"source":"TV"`, `"source":"TV","sound_mode":"movie"`, 1))
	if item := r.oneWritten(t); item.State != "flagged" || item.Decision != "content_refused" || item.Place != `entities["`+tv+`"].sound_mode` {
		t.Fatalf("with a sound mode: %+v", item)
	}
}

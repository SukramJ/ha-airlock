// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package content

import (
	"maps"
	"testing"
)

// The attributes a scene's media player is checked for are the six Core's
// reproduce acts on (components/media_player/reproduce_state.py:27-34
// @4bd327bcfb7), each with the service it calls there (:93-142): one left
// out would pass a scene unread to a service no tool calls.
func TestSceneMediaAttributesAreCoresSix(t *testing.T) {
	t.Parallel()
	want := map[string]string{
		"source":             "media_player.select_source",
		"sound_mode":         "media_player.select_sound_mode",
		"volume_level":       "media_player.volume_set",
		"is_volume_muted":    "media_player.volume_mute",
		"media_content_type": "media_player.play_media",
		"media_content_id":   "media_player.play_media",
	}
	if !maps.Equal(mediaAttributes, want) {
		t.Errorf("mediaAttributes = %v, want Core's six %v", mediaAttributes, want)
	}
}

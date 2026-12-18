// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package content_test

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/content"
)

// selectSource is a step selecting source on the players given, as the
// tool sends it: the source as a JSON string in data.
func selectSource(source string, players ...string) string {
	ids, _ := json.Marshal(players)
	return `{"action":"media_player.select_source","target":{"entity_id":` + string(ids) + `},"data":{"source":` + source + `}}`
}

// A read that does not return sources refuses media_player.select_source
// at its action, for the reason that the player's list is not asked: an
// old caller of Script or Automation cannot let a source through unread
// (ADR 0030). The check bites on the calling condition in serviceCall.
func TestScriptWithoutCallingStillRefusesSelectSource(t *testing.T) {
	t.Parallel()
	for _, r := range reads {
		t.Run(r.name, func(t *testing.T) {
			t.Parallel()
			named, refusal := r.plain(json.RawMessage(r.wrap(selectSource(`"TV"`, "media_player.x"))))
			if refusal == nil {
				t.Fatalf("accepted with %+v", named)
			}
			if want := r.places + "[0].action"; refusal.Place != want {
				t.Errorf("Place = %q, want %q", refusal.Place, want)
			}
			if !strings.Contains(refusal.Reason, "against the player's list") {
				t.Errorf("Reason = %q, want that the player's list is not asked", refusal.Reason)
			}
		})
	}
}

// A read that returns sources names every source once for every player it
// is selected on, at its first place, sorted by player and source; each
// player is also decided for control, as the tool's is (ADR 0030).
func TestCallingReadsReturnEverySelectedSource(t *testing.T) {
	t.Parallel()
	steps := []string{
		selectSource(`"TV"`, "media_player.b", "media_player.a"),
		`{"if":[{"condition":"state","entity_id":"input_boolean.x","state":"on"}],"then":[` + selectSource(`"Radio"`, "media_player.a") + `]}`,
		// The same player and source again: the first place stays.
		`{"service":"media_player.select_source","entity_id":"media_player.a","data":{"source":"TV"}}`,
	}
	for _, r := range reads {
		t.Run(r.name, func(t *testing.T) {
			t.Parallel()
			named, refusal := r.calling(json.RawMessage(r.wrap(steps...)))
			if refusal != nil {
				t.Fatalf("refused: %v", refusal)
			}
			first := r.places + `[0].data["source"]`
			want := []content.Source{
				{Entity: "media_player.a", Source: "Radio", Place: r.places + `[1].then[0].data["source"]`},
				{Entity: "media_player.a", Source: "TV", Place: first},
				{Entity: "media_player.b", Source: "TV", Place: first},
			}
			if !reflect.DeepEqual(named.Sources, want) {
				t.Errorf("Sources = %+v, want %+v", named.Sources, want)
			}
			if !slices.Equal(named.Control, []string{"media_player.a", "media_player.b"}) {
				t.Errorf("Control = %v, want both players", named.Control)
			}
			if len(named.Calls) != 0 {
				t.Errorf("Calls = %+v; a source is not a call to follow", named.Calls)
			}
		})
	}
}

// A source the check cannot read as a literal string is refused by every
// read that returns sources, at the place that stops it.
func TestCallingReadsRefuseASourceTheyCannotRead(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, step, place string
	}{
		{"no data", `{"action":"media_player.select_source","target":{"entity_id":"media_player.x"}}`, "[0]"},
		{"no source", `{"action":"media_player.select_source","target":{"entity_id":"media_player.x"},"data":{}}`, "[0].data"},
		{"a number", selectSource(`3`, "media_player.x"), `[0].data["source"]`},
		{"a list", selectSource(`["TV"]`, "media_player.x"), `[0].data["source"]`},
		{"a template", selectSource(`"{{ states('input_select.x') }}"`, "media_player.x"), `[0].data["source"]`},
		{"an entity id", selectSource(`"input_select.x"`, "media_player.x"), `[0].data["source"]`},
		{"a key beside it", `{"action":"media_player.select_source","target":{"entity_id":"media_player.x"},"data":{"source":"TV","sound_mode":"movie"}}`, `[0].data["sound_mode"]`},
		{"another domain", selectSource(`"TV"`, "light.x"), "[0].target.entity_id[0]"},
	}
	for _, r := range reads {
		for _, tc := range cases {
			t.Run(r.name+" "+tc.name, func(t *testing.T) {
				t.Parallel()
				named, refusal := r.calling(json.RawMessage(r.wrap(tc.step)))
				if refusal == nil {
					t.Fatalf("accepted %s with %+v", tc.step, named)
				}
				if want := r.places + tc.place; refusal.Place != want {
					t.Errorf("Place = %q, want %q (%v)", refusal.Place, want, refusal)
				}
			})
		}
	}
}

// A sound mode is named for the gate as a source of the sound mode list,
// never of the source list (ADR 0034, M4): a calling read returns it with
// Of set, beside a source of the same word on the same player; a read
// that returns no sources refuses it at its action, as it does a source.
func TestASoundModeIsNamedForItsOwnList(t *testing.T) {
	t.Parallel()
	mode := `{"action":"media_player.select_sound_mode","target":{"entity_id":"media_player.a"},"data":{"sound_mode":"Movie"}}`
	for _, r := range reads {
		t.Run(r.name, func(t *testing.T) {
			t.Parallel()
			named, refusal := r.calling(json.RawMessage(r.wrap(mode, selectSource(`"Movie"`, "media_player.a"))))
			if refusal != nil {
				t.Fatalf("refused: %v", refusal)
			}
			want := []content.Source{
				{Entity: "media_player.a", Source: "Movie", Place: r.places + `[1].data["source"]`},
				{Entity: "media_player.a", Of: content.SoundMode, Source: "Movie", Place: r.places + `[0].data["sound_mode"]`},
			}
			if !reflect.DeepEqual(named.Sources, want) {
				t.Errorf("Sources = %+v, want %+v", named.Sources, want)
			}
			if named, refusal := r.plain(json.RawMessage(r.wrap(mode))); refusal == nil || refusal.Place != r.places+"[0].action" {
				t.Errorf("a read without sources: %+v, %+v", named, refusal)
			}
		})
	}
	named, refusal := content.Scene(json.RawMessage(scene(`{"media_player.tv":{"state":"on","source":"Movie","sound_mode":"Movie"}}`)))
	// An entry's attributes are read in the order of their keys.
	if refusal != nil || len(named.Sources) != 2 || named.Sources[0].Of != content.SoundMode || named.Sources[1].Of != "" {
		t.Errorf("a scene: %+v, %v", named.Sources, refusal)
	}
}

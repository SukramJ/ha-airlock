// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/content"
	"github.com/SukramJ/ha-airlock/internal/gate"
)

// statesCore answers get_states alone, with states, and counts the reads.
type statesCore struct {
	states string
	reads  int
}

func (c *statesCore) Call(_ context.Context, command string, _, out any) error { //nolint:revive // the catalog.Core contract
	if command != "get_states" {
		return errors.New("unknown command " + command)
	}
	c.reads++
	return json.Unmarshal([]byte(c.states), out)
}

func (*statesCore) Do(context.Context, string, string, string, any, any) error { //nolint:revive // the catalog.Core contract
	return errors.New("no REST")
}

func (*statesCore) Text(context.Context, string, string, catalog.Query) (catalog.Text, error) {
	return catalog.Text{}, errors.New("no REST")
}

// A run's sources are answered only on the players the rules let in
// (ADR 0030, decision S4): a source on a player that forwards or has no
// registry entry, so that the run is not read whole already, is not asked
// about, though its list would hold the source; the source on the player
// let in is answered from one read of get_states. The control: once both
// players are let in, both are answered listed.
func TestSourceListIsReadOnlyForPlayersTheRulesLetIn(t *testing.T) {
	t.Parallel()
	states := `[{"entity_id":"media_player.a","attributes":{"source_list":["TV"]}},` +
		`{"entity_id":"media_player.b","attributes":{"source_list":["TV"]}}]`
	for name, c := range map[string]struct {
		clean map[string]bool
		want  []bool
	}{
		"one let in": {map[string]bool{"media_player.a": true}, []bool{true, false}},
		"both":       {map[string]bool{"media_player.a": true, "media_player.b": true}, []bool{true, true}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			core := &statesCore{states: states}
			fact := &catalog.ContentFact{Sources: []catalog.SourceAnswer{
				{Entity: "media_player.a", Source: "TV"}, {Entity: "media_player.b", Source: "TV"},
			}}
			why, err := gate.AnswerRun(context.Background(), core, fact, c.clean, true)
			if err != nil || why != "" || core.reads != 1 {
				t.Fatalf("why %q, err %v, %d reads", why, err, core.reads)
			}
			for i, s := range fact.Sources {
				if s.Listed != c.want[i] {
					t.Errorf("%s answered %t, want %t", s.Entity, s.Listed, c.want[i])
				}
			}
		})
	}
}

// A source on a player that was not decided, in a run that is read whole,
// is not listed (fail closed); a player without a state, or with a list
// that is not one of text, is not listed either; neither is a source the
// list does not hold. The control: a listed source gives no reason.
func TestAnswerRunIsClosedWhereNoListSaysTheSourceIsListed(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		states string
		clean  bool
		want   string
	}{
		"listed":      {`[{"entity_id":"media_player.a","attributes":{"source_list":["TV"]}}]`, true, ""},
		"unlisted":    {`[{"entity_id":"media_player.a","attributes":{"source_list":["Radio"]}}]`, true, `media_player.a does not list the source "TV"`},
		"no list":     {`[{"entity_id":"media_player.a","attributes":{}}]`, true, `media_player.a does not list the source "TV"`},
		"no state":    {`[]`, true, "the source list of media_player.a cannot be read: Home Assistant holds no state of it"},
		"not text":    {`[{"entity_id":"media_player.a","attributes":{"source_list":[1]}}]`, true, "the source list of media_player.a cannot be read: its source list is not a list of text"},
		"not decided": {`[{"entity_id":"media_player.a","attributes":{"source_list":["TV"]}}]`, false, "media_player.a selects a source but was not decided as a player the run acts on"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			fact := &catalog.ContentFact{Sources: []catalog.SourceAnswer{{Entity: "media_player.a", Source: "TV"}}}
			why, err := gate.AnswerRun(context.Background(), &statesCore{states: c.states}, fact, map[string]bool{"media_player.a": c.clean}, false)
			if err != nil || why != c.want || fact.Sources[0].Listed != (c.want == "") {
				t.Fatalf("why %q, err %v, listed %t; want %q", why, err, fact.Sources[0].Listed, c.want)
			}
		})
	}
}

// A sound mode is answered from the player's sound mode list, never from
// its source list (ADR 0034, M4): a word the source list holds and the
// sound mode list does not is not listed. The control: a word of the
// sound mode list is.
func TestASoundModeIsNeverAnsweredFromTheSourceList(t *testing.T) {
	t.Parallel()
	states := `[{"entity_id":"media_player.a","attributes":{"source_list":["Movie"],"sound_mode_list":["Music"]}}]`
	for mode, want := range map[string]string{"Movie": `media_player.a does not list the sound mode "Movie"`, "Music": ""} {
		fact := &catalog.ContentFact{Sources: []catalog.SourceAnswer{{Entity: "media_player.a", Of: content.SoundMode, Source: mode}}}
		why, err := gate.AnswerRun(context.Background(), &statesCore{states: states}, fact, map[string]bool{"media_player.a": true}, false)
		if err != nil || why != want || fact.Sources[0].Listed != (want == "") {
			t.Errorf("%s: why %q, err %v, listed %t; want %q", mode, why, err, fact.Sources[0].Listed, want)
		}
	}
}

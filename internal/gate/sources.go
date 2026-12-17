// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"strconv"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/content"
)

// A source a script or an automation selects on a media player with
// media_player.select_source is answered from the player's list, as the
// control tool's source is (ADR 0030): Core hands any text to the
// integration (components/media_player/entity.py:498-504 @4bd327bcfb7).
// The content check names each source (content.Named.Sources); the gate
// alone reads Home Assistant, so it answers them, after the rules let the
// player in. A run, a write, a callee and the written view share this
// answerer.

// sourceLists are the source lists of media players as one read of
// get_states found them.
type sourceLists struct {
	lists map[string][]string
	// unread is why a player's list could not be read: Home Assistant
	// holds no state of it, or the list is not a list of text.
	unread map[string]string
}

// readSourceLists reads the lists of players in one read of get_states;
// none where players is empty. An error is a read Home Assistant did not
// answer.
func readSourceLists(ctx context.Context, core catalog.Core, players []string) (*sourceLists, error) {
	out := &sourceLists{lists: map[string][]string{}, unread: map[string]string{}}
	if len(players) == 0 {
		return out, nil
	}
	var states []struct {
		EntityID   string                     `json:"entity_id"`
		Attributes map[string]json.RawMessage `json:"attributes"`
	}
	if err := core.Call(ctx, "get_states", nil, &states); err != nil {
		return nil, err
	}
	for _, id := range players {
		out.unread[id] = "Home Assistant holds no state of it"
	}
	for _, s := range states {
		if _, asked := out.unread[s.EntityID]; !asked {
			continue
		}
		list, err := sourceListOf(s.Attributes)
		if err != nil {
			out.unread[s.EntityID] = err.Error()
			continue
		}
		delete(out.unread, s.EntityID)
		out.lists[s.EntityID] = list
	}
	return out, nil
}

// unlisted is the first source a player does not list, or whose player's
// list could not be read (unreadable), with why.
type unlisted struct {
	source     content.Source
	why        string
	unreadable bool
}

// answer answers each source from its player's list, in the order of
// sources, and returns the first that is not listed; nil where every
// source is. A player whose list was not read is unreadable.
func (l *sourceLists) answer(sources []content.Source) ([]catalog.SourceAnswer, *unlisted) {
	answers := make([]catalog.SourceAnswer, 0, len(sources))
	var first *unlisted
	for _, s := range sources {
		list, read := l.lists[s.Entity]
		listed := read && slices.Contains(list, s.Source)
		answers = append(answers, catalog.SourceAnswer{Entity: s.Entity, Source: s.Source, Listed: listed})
		switch {
		case listed || first != nil:
		case !read:
			why, ok := l.unread[s.Entity]
			if !ok {
				why = "its list was not read"
			}
			first = &unlisted{source: s, why: "the source list of " + s.Entity + " cannot be read: " + why, unreadable: true}
		default:
			first = &unlisted{source: s, why: s.Entity + " does not list the source " + strconv.Quote(s.Source)}
		}
	}
	return answers, first
}

// answerSources reads the lists of the players of sources and answers
// each (sourceLists.answer).
func answerSources(ctx context.Context, core catalog.Core, sources []content.Source) ([]catalog.SourceAnswer, *unlisted, error) {
	lists, err := readSourceLists(ctx, core, players(sources))
	if err != nil {
		return nil, nil, err
	}
	answers, first := lists.answer(sources)
	return answers, first, nil
}

// players are the players of sources, each once, sorted.
func players(sources []content.Source) []string {
	out := make([]string, 0, len(sources))
	for _, s := range sources {
		out = append(out, s.Entity)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// mergeSources returns the sources of a and b, each player and source
// once at its first place, a's before b's, sorted by player and source.
func mergeSources(a, b []content.Source) []content.Source {
	out := slices.Concat(a, b)
	slices.SortStableFunc(out, func(x, y content.Source) int {
		return cmp.Or(cmp.Compare(x.Entity, y.Entity), cmp.Compare(x.Source, y.Source))
	})
	return slices.CompactFunc(out, func(x, y content.Source) bool { return x.Entity == y.Entity && x.Source == y.Source })
}

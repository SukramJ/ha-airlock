// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"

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
//
// A dropdown helper's options a scene sets are answered from the same
// read (ADR 0032, T13): Core replaces the helper's list with them
// (components/input_select/entity.py:95-119 @4bd327bcfb7), and only a
// list equal to the helper's, in its order, changes nothing. So is the
// state a scene sets on a select entity (ADR 0032, T24): Core selects it
// only where the entity lists it among its options, and otherwise calls
// nothing (components/select/reproduce_state.py:29-39 @4bd327bcfb7).

// sourceLists are the source lists of media players, and the options of
// dropdown helpers and select entities, as one read of get_states found
// them.
type sourceLists struct {
	lists map[string][]string
	// options are the helpers' and the select entities' options, by
	// entity.
	options map[string][]string
	// unread is why a player's or a helper's list could not be read: Home
	// Assistant holds no state of it, or the list is not a list of text.
	unread map[string]string
}

// readSourceLists reads the lists of players, and the options of the
// helpers among ids, in one read of get_states; none where ids is empty.
// An error is a read Home Assistant did not answer.
func readSourceLists(ctx context.Context, core catalog.Core, ids []string) (*sourceLists, error) {
	out := &sourceLists{lists: map[string][]string{}, options: map[string][]string{}, unread: map[string]string{}}
	if len(ids) == 0 {
		return out, nil
	}
	var states []struct {
		EntityID   string                     `json:"entity_id"`
		Attributes map[string]json.RawMessage `json:"attributes"`
	}
	if err := core.Call(ctx, "get_states", nil, &states); err != nil {
		return nil, err
	}
	for _, id := range ids {
		out.unread[id] = "Home Assistant holds no state of it"
	}
	for _, s := range states {
		if _, asked := out.unread[s.EntityID]; !asked {
			continue
		}
		if hasOptions(s.EntityID) {
			options, err := optionsOf(s.Attributes)
			if err != nil {
				out.unread[s.EntityID] = err.Error()
				continue
			}
			delete(out.unread, s.EntityID)
			out.options[s.EntityID] = options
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

// hasOptions says whether the entity's list is its options: a dropdown
// helper or a select entity.
func hasOptions(id string) bool {
	return strings.HasPrefix(id, "input_select.") || strings.HasPrefix(id, "select.")
}

// optionsOf reads a dropdown helper's or a select entity's options from
// its state's attribute options, which Core writes as the entity's list
// (components/select/entity.py:40-44 @4bd327bcfb7, InputSelect a
// SelectEntity at components/input_select/entity.py:23): an absent or
// malformed list cannot be read.
func optionsOf(attributes map[string]json.RawMessage) ([]string, error) {
	var options []string
	if err := json.Unmarshal(attributes["options"], &options); err != nil || options == nil {
		return nil, errors.New("its options are not a list of text")
	}
	return options, nil
}

// unlisted is the first source a player does not list, or whose player's
// list could not be read (unreadable), with why; or, where options is
// set, the first options that differ from their helper's, or whose
// helper's could not be read; or, where choice is set, the first select
// state its entity lists, or whose entity's options could not be read.
type unlisted struct {
	source     content.Source
	options    *content.Options
	choice     *content.Choice
	why        string
	unreadable bool
}

// place is where the source, the options or the state stand.
func (u *unlisted) place() string {
	switch {
	case u.options != nil:
		return u.options.Place
	case u.choice != nil:
		return u.choice.Place
	}
	return u.source.Place
}

// answerChoices answers each of choices from its entity's options, in the
// order of choices, and returns the first the entity lists, which Core
// would select through a service no tool calls, or whose entity's options
// were not read; nil where the entities list none of them.
func (l *sourceLists) answerChoices(choices []content.Choice) *unlisted {
	for i := range choices {
		c := &choices[i]
		own, read := l.options[c.Entity]
		switch {
		case !read:
			why, ok := l.unread[c.Entity]
			if !ok {
				why = "they were not read"
			}
			return &unlisted{choice: c, why: "the options of " + c.Entity + " cannot be read: " + why, unreadable: true}
		case slices.Contains(own, c.State):
			return &unlisted{choice: c, why: c.Entity + " lists the state " + strconv.Quote(c.State) +
				", which Home Assistant selects through select.select_option, which no tool of ha-airlock calls"}
		}
	}
	return nil
}

// answerOptions answers each of opts from its helper's own options, in
// the order of opts, and returns the first that differ, or whose
// helper's options were not read; nil where all are equal.
func (l *sourceLists) answerOptions(opts []content.Options) *unlisted {
	for i := range opts {
		o := &opts[i]
		own, read := l.options[o.Entity]
		switch {
		case !read:
			why, ok := l.unread[o.Entity]
			if !ok {
				why = "they were not read"
			}
			return &unlisted{options: o, why: "the options of " + o.Entity + " cannot be read: " + why, unreadable: true}
		case !slices.Equal(own, o.Options):
			return &unlisted{options: o, why: "the scene sets other options on " + o.Entity + " than it holds, which would replace them"}
		}
	}
	return nil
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

// answerSources reads the lists of the players of asked's sources and the
// options of the entities of its options and choices in one read, and
// answers each (sourceLists.answer, answerOptions, answerChoices): the
// first source not listed, else the first options that differ, else the
// first select state listed.
func answerSources(ctx context.Context, core catalog.Core, asked content.Named) (*unlisted, error) {
	lists, err := readSourceLists(ctx, core, listed(asked))
	if err != nil {
		return nil, err
	}
	if _, first := lists.answer(asked.Sources); first != nil {
		return first, nil
	}
	if first := lists.answerOptions(asked.Options); first != nil {
		return first, nil
	}
	return lists.answerChoices(asked.Choices), nil
}

// listed are the players of asked's sources and the entities of its
// options and choices, each once, sorted.
func listed(asked content.Named) []string {
	out := players(asked.Sources)
	for _, o := range asked.Options {
		out = append(out, o.Entity)
	}
	for _, c := range asked.Choices {
		out = append(out, c.Entity)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// asked is what of named the gate answers from Home Assistant's lists:
// its sources, options and choices.
func asked(named content.Named) content.Named {
	return content.Named{Sources: named.Sources, Options: named.Options, Choices: named.Choices}
}

// mergeAsked returns what a and b ask, each once at its first place, a's
// before b's: the sources by mergeSources, the options and the choices by
// entity and value, sorted by entity.
func mergeAsked(a, b content.Named) content.Named {
	options := slices.Concat(a.Options, b.Options)
	slices.SortStableFunc(options, func(x, y content.Options) int { return cmp.Compare(x.Entity, y.Entity) })
	options = slices.CompactFunc(options, func(x, y content.Options) bool {
		return x.Entity == y.Entity && slices.Equal(x.Options, y.Options)
	})
	choices := slices.Concat(a.Choices, b.Choices)
	slices.SortStableFunc(choices, func(x, y content.Choice) int {
		return cmp.Or(cmp.Compare(x.Entity, y.Entity), cmp.Compare(x.State, y.State))
	})
	choices = slices.CompactFunc(choices, func(x, y content.Choice) bool { return x.Entity == y.Entity && x.State == y.State })
	return content.Named{Sources: mergeSources(a.Sources, b.Sources), Options: options, Choices: choices}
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

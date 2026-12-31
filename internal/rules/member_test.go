// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package rules_test

import (
	"slices"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// A member of a group is decided by the rules that count for it. Where none
// does it goes with the group, but for one that a rule letting the group in
// takes out by its exceptions (ADR 0058, decision 1).
func TestAMemberWithoutARuleGoesWithItsGroup(t *testing.T) {
	t.Parallel()
	room, lamp, lock := entity("light.room", "living"), entity("light.lamp", "living"), entity("lock.door", "living")
	of := func(id string, effect rules.Effect, subject, except []string) rules.Rule {
		return rules.Rule{
			ID: id, Name: id, Enabled: true, Subject: rules.Selector{Entities: subject}, Except: rules.Selector{Entities: except},
			Classes: []rules.Class{rules.Control}, Effect: effect,
		}
	}
	allowRoom := of("room", rules.Allow, []string{room.ID}, nil)
	disabled := of("off", rules.Deny, []string{lamp.ID}, nil)
	disabled.Enabled = false
	reading := of("reads", rules.Deny, []string{lamp.ID}, nil)
	reading.Classes = []rules.Class{rules.Read}
	for _, c := range []struct {
		name     string
		set      []rules.Rule
		member   rules.Target
		want     rules.Effect
		deciding []string
		noMatch  bool
	}{
		{"no rule for it", []rules.Rule{allowRoom}, lamp, rules.Allow, []string{"room"}, false},
		{"a denial", []rules.Rule{allowRoom, of("no", rules.Deny, []string{lamp.ID}, nil)}, lamp, rules.Deny, []string{"no"}, false},
		{"a question", []rules.Rule{allowRoom, of("ask", rules.Ask, []string{lamp.ID}, nil)}, lamp, rules.Ask, []string{"ask"}, false},
		{"the group asks", []rules.Rule{of("room", rules.Ask, []string{room.ID}, nil)}, lamp, rules.Ask, []string{"room"}, false},
		{"its own allowance", []rules.Rule{of("room", rules.Ask, []string{room.ID}, nil), of("lamp", rules.Allow, []string{lamp.ID}, nil)}, lamp, rules.Allow, []string{"lamp"}, false},
		{"an exception of the rule for the group", []rules.Rule{of("room", rules.Allow, []string{room.ID}, []string{lamp.ID})}, lamp, rules.Deny, []string{"room"}, false},
		{"an exception, and a rule that allows it", []rules.Rule{of("room", rules.Allow, []string{room.ID}, []string{lamp.ID}), of("lamp", rules.Allow, []string{lamp.ID}, nil)}, lamp, rules.Allow, []string{"lamp"}, false},
		{"an exception of a denial", []rules.Rule{allowRoom, of("no", rules.Deny, []string{"light.other"}, []string{lamp.ID})}, lamp, rules.Allow, []string{"room"}, false},
		{"an exception of a rule that is not for the group", []rules.Rule{allowRoom, of("others", rules.Allow, []string{"light.other"}, []string{lamp.ID})}, lamp, rules.Allow, []string{"room"}, false},
		{"a disabled denial", []rules.Rule{allowRoom, disabled}, lamp, rules.Allow, []string{"room"}, false},
		{"a denial of reading", []rules.Rule{allowRoom, reading}, lamp, rules.Allow, []string{"room"}, false},
		{"a lock", []rules.Rule{allowRoom}, lock, rules.Ask, []string{"room"}, false},
		{"a group no rule allows", nil, lamp, rules.Deny, nil, true},
		{"a denied group", []rules.Rule{of("room", rules.Deny, []string{room.ID}, nil)}, lamp, rules.Deny, nil, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := rules.DecideMember(c.set, local, room, c.member)
			if got.Effect != c.want || !slices.Equal(got.Deciding, c.deciding) || got.NoMatch != c.noMatch {
				t.Errorf("%+v, want %s by %v", got, c.want, c.deciding)
			}
		})
	}
	// Alone the lamp stays closed.
	if got := rules.Decide([]rules.Rule{allowRoom}, local, rules.Control, []rules.Target{lamp}); got.Effect != rules.Deny || !got.NoMatch {
		t.Errorf("the lamp alone: %+v", got)
	}
}

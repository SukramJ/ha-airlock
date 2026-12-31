// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate_test

import (
	"slices"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// facts answers Decide's questions for every target alike; no target is a
// group.
type facts struct{ forwards, own bool }

func (f facts) Forwards(rules.Target) bool        { return f.forwards }
func (f facts) OwnApp(rules.Target) (bool, error) { return f.own, nil }

func (facts) Members(rules.Target) (members []rules.Target, unread string) { return nil, "" }

func allowAll(classes ...rules.Class) []rules.Rule {
	return []rules.Rule{{
		ID: "open", Name: "open", Enabled: true, Subject: rules.Selector{All: true}, Classes: classes, Effect: rules.Allow,
	}}
}

// One verdict: what Opened says a class is now is what DecideClass, the
// in-force view's decision, says for the same entity — case by case,
// the stops before the rules included. A class is opened exactly where
// that decision is looser than before.
func TestOpenedSaysWhatTheGateDecidesNow(t *testing.T) {
	t.Parallel()
	caller := rules.Caller{Client: "c", Profile: rules.ProfileLocal}
	light := rules.Target{Kind: rules.TargetEntity, ID: "light.a", InRegistry: true, Area: "kitchen"}
	lock := rules.Target{Kind: rules.TargetEntity, ID: "lock.door", InRegistry: true}
	set := allowAll(rules.Read, rules.Control, rules.Configure("entity"))
	for name, c := range map[string]struct {
		before *gate.Held
		now    gate.Held
		want   map[rules.Class]rules.Effect // the classes opened, with the effect now
	}{
		"new entity": {
			now:  gate.Held{Target: light},
			want: map[rules.Class]rules.Effect{rules.Control: rules.Allow, rules.Configure("entity"): rules.Ask},
		},
		"new entity, read only": {
			now:  gate.Held{Target: rules.Target{Kind: rules.TargetEntity, ID: "sensor.t", InRegistry: true}},
			want: map[rules.Class]rules.Effect{rules.Control: rules.Allow, rules.Configure("entity"): rules.Ask},
		},
		"unchanged": {before: &gate.Held{Target: light}, now: gate.Held{Target: light}, want: map[rules.Class]rules.Effect{}},
		"group no longer forwards": {
			before: &gate.Held{Target: light, Forwards: true}, now: gate.Held{Target: light},
			want: map[rules.Class]rules.Effect{rules.Control: rules.Allow},
		},
		"new group": {
			now:  gate.Held{Target: light, Forwards: true},
			want: map[rules.Class]rules.Effect{rules.Configure("entity"): rules.Ask},
		},
		"own App": {
			now:  gate.Held{Target: light, OwnApp: true},
			want: map[rules.Class]rules.Effect{},
		},
		// A text in password mode is read by no one (ADR 0033): out of it,
		// its read opens, and its control no longer asks.
		"text out of password mode": {
			before: &gate.Held{Target: rules.Target{Kind: rules.TargetEntity, ID: "text.vault", InRegistry: true, Password: true}},
			now:    gate.Held{Target: rules.Target{Kind: rules.TargetEntity, ID: "text.vault", InRegistry: true}},
			want:   map[rules.Class]rules.Effect{rules.Read: rules.Allow, rules.Control: rules.Allow},
		},
		"lock minimum": {
			now:  gate.Held{Target: lock},
			want: map[rules.Class]rules.Effect{rules.Control: rules.Ask, rules.Configure("entity"): rules.Ask},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := map[rules.Class]rules.Effect{}
			for _, o := range gate.Opened(set, []rules.Caller{caller}, "app", c.before, c.now) {
				got[o.Class] = o.Now
				v := gate.DecideClass(set, caller, o.Class, "app", facts{c.now.Forwards, c.now.OwnApp}, c.now.Target)
				if v.Effect != o.Now || !slices.Equal(v.Deciding, o.Rules) && len(v.Deciding)+len(o.Rules) > 0 {
					t.Errorf("%s: opened says %s %v, the gate %s %v", o.Class, o.Now, o.Rules, v.Effect, v.Deciding)
				}
			}
			if len(got) != len(c.want) {
				t.Fatalf("opened %v, want %v", got, c.want)
			}
			for class, e := range c.want {
				if got[class] != e {
					t.Fatalf("opened %v, want %v", got, c.want)
				}
			}
		})
	}
}

// Both sides are decided under the same rules: a set that allows more
// opens nothing where Home Assistant did not change, and a tightening
// opens nothing either.
func TestOpenedComparesUnderOneRuleSet(t *testing.T) {
	t.Parallel()
	caller := rules.Caller{Client: "c", Profile: rules.ProfileLocal}
	in := rules.Target{Kind: rules.TargetEntity, ID: "light.a", InRegistry: true, Area: "kitchen"}
	out := rules.Target{Kind: rules.TargetEntity, ID: "light.a", InRegistry: true}
	kitchen := []rules.Rule{{
		ID: "k", Name: "k", Enabled: true, Subject: rules.Selector{Areas: []string{"kitchen"}}, Classes: []rules.Class{rules.Control}, Effect: rules.Allow,
	}}
	if got := gate.Opened(allowAll(rules.Control), []rules.Caller{caller}, "app", &gate.Held{Target: in}, gate.Held{Target: in}); len(got) != 0 {
		t.Fatalf("an unchanged entity under a loose set opened %v", got)
	}
	if got := gate.Opened(kitchen, []rules.Caller{caller}, "app", &gate.Held{Target: in}, gate.Held{Target: out}); len(got) != 0 {
		t.Fatalf("a move out of the kitchen opened %v", got)
	}
	if got := gate.Opened(kitchen, []rules.Caller{caller}, "app", &gate.Held{Target: out}, gate.Held{Target: in}); len(got) != 1 {
		t.Fatalf("a move into the kitchen opened %v", got)
	}
}

// A moved entity is noticed for read as well: only a new one is not.
func TestOpenedNoticesAMoveForRead(t *testing.T) {
	t.Parallel()
	caller := rules.Caller{Client: "c", Profile: rules.ProfileLocal}
	readKitchen := []rules.Rule{{
		ID: "k", Name: "k", Enabled: true, Subject: rules.Selector{Areas: []string{"kitchen"}}, Classes: []rules.Class{rules.Read}, Effect: rules.Allow,
	}}
	in := rules.Target{Kind: rules.TargetEntity, ID: "camera.a", InRegistry: true, Area: "kitchen"}
	out := rules.Target{Kind: rules.TargetEntity, ID: "camera.a", InRegistry: true}
	got := gate.Opened(readKitchen, []rules.Caller{caller}, "app", &gate.Held{Target: out}, gate.Held{Target: in})
	if len(got) != 1 || got[0].Class != rules.Read {
		t.Fatalf("a move into a read rule opened %v", got)
	}
}

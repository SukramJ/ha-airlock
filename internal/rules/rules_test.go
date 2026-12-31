// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package rules_test

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

var (
	local  = rules.Caller{Profile: rules.ProfileLocal, Client: "client-a"}
	remote = rules.Caller{Profile: rules.ProfileRemote, Client: "client-b"}
)

func entity(id, area string) rules.Target {
	return rules.Target{Kind: rules.TargetEntity, ID: id, InRegistry: true, Area: area}
}

// ownerExample is the owner's example of ADR 0007: read everything;
// control the switches of the hallway; deny the lamp.
func ownerExample() []rules.Rule {
	return []rules.Rule{
		{
			ID: "read-everything", Name: "Read everything", Enabled: true,
			Subject: rules.Selector{All: true},
			Classes: []rules.Class{rules.Read, rules.Diagnose}, Effect: rules.Allow,
		},
		{
			ID: "hallway-switches", Name: "Control the switches of the hallway", Enabled: true,
			Subject: rules.Selector{Domains: []string{"switch"}, Areas: []string{"hallway"}},
			Classes: []rules.Class{rules.Control}, Effect: rules.Allow,
		},
		{
			ID: "not-the-lamp", Name: "Not the lamp", Enabled: true,
			Subject: rules.Selector{Entities: []string{"switch.hallway_lamp"}},
			Classes: []rules.Class{rules.Control}, Effect: rules.Deny,
		},
	}
}

func TestTheOwnersExampleDecidesEachEntityAsIntended(t *testing.T) {
	t.Parallel()
	set := ownerExample()
	if err := rules.Validate(set); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	cases := []struct {
		name     string
		class    rules.Class
		target   rules.Target
		want     rules.Effect
		deciding []string
	}{
		{"a hallway switch is controlled", rules.Control, entity("switch.hallway_ceiling", "hallway"), rules.Allow, []string{"hallway-switches"}},
		{"the lamp is not controlled", rules.Control, entity("switch.hallway_lamp", "hallway"), rules.Deny, []string{"not-the-lamp"}},
		{"the lamp is read", rules.Read, entity("switch.hallway_lamp", "hallway"), rules.Allow, []string{"read-everything"}},
		{"a kitchen switch matches no control rule", rules.Control, entity("switch.kitchen", "kitchen"), rules.Deny, nil},
		{"a hallway light is not a switch", rules.Control, entity("light.hallway", "hallway"), rules.Deny, nil},
		{"the system log is diagnosed", rules.Diagnose, rules.Target{Kind: rules.TargetNone}, rules.Allow, []string{"read-everything"}},
		{"no helper is configured", rules.Configure("helper"), rules.Target{Kind: rules.TargetNone, Creates: "input_boolean"}, rules.Deny, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := rules.Decide(set, local, tc.class, []rules.Target{tc.target})
			if got.Effect != tc.want {
				t.Errorf("effect = %s, want %s", got.Effect, tc.want)
			}
			if !slices.Equal(got.Deciding, tc.deciding) {
				t.Errorf("deciding = %v, want %v", got.Deciding, tc.deciding)
			}
			if got.NoMatch != (tc.deciding == nil) {
				t.Errorf("no match = %v, want %v", got.NoMatch, tc.deciding == nil)
			}
		})
	}
}

// randomSet draws a rule set over a small universe, so that rules overlap.
func randomSet(r *rand.Rand, n int) []rules.Rule {
	effects := []rules.Effect{rules.Allow, rules.Ask, rules.Deny}
	set := make([]rules.Rule, 0, n)
	for i := range n {
		var s rules.Selector
		switch r.IntN(5) {
		case 0:
			s.All = true
		case 1:
			s.Domains = []string{[]string{"switch", "light", "lock"}[r.IntN(3)]}
		case 2:
			s.Areas = []string{[]string{"hallway", "kitchen"}[r.IntN(2)]}
		case 3:
			s.Entities = []string{universe[r.IntN(len(universe))].ID}
		default:
			s.Domains = []string{"switch"}
			s.Areas = []string{"hallway"}
		}
		var except rules.Selector
		if r.IntN(4) == 0 {
			except.Entities = []string{universe[r.IntN(len(universe))].ID}
		}
		set = append(set, rules.Rule{
			ID: fmt.Sprintf("r%d", i), Name: "rule", Enabled: r.IntN(5) > 0,
			Subject: s, Except: except,
			Classes: []rules.Class{rules.Control}, Effect: effects[r.IntN(3)],
		})
	}
	return set
}

var universe = []rules.Target{
	entity("switch.hallway_ceiling", "hallway"),
	entity("switch.hallway_lamp", "hallway"),
	entity("switch.kitchen", "kitchen"),
	entity("light.hallway", "hallway"),
	entity("lock.front_door", "hallway"),
}

func TestTheOrderOfTheRulesDecidesNothing(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewPCG(7, 2026))
	for range 200 {
		set := randomSet(r, 1+r.IntN(6))
		for _, target := range universe {
			want := rules.Decide(set, local, rules.Control, []rules.Target{target})
			for range 10 {
				shuffled := slices.Clone(set)
				r.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
				got := rules.Decide(shuffled, local, rules.Control, []rules.Target{target})
				if got.Effect != want.Effect || got.Raised != want.Raised || got.NoMatch != want.NoMatch {
					t.Fatalf("%s: order changed the decision: %+v, then %+v\nrules: %+v", target.ID, want, got, set)
				}
				slices.Sort(got.Deciding)
				wantDeciding := slices.Clone(want.Deciding)
				slices.Sort(wantDeciding)
				if !slices.Equal(got.Deciding, wantDeciding) {
					t.Fatalf("%s: order changed the deciding rules: %v, then %v", target.ID, wantDeciding, got.Deciding)
				}
			}
		}
	}
}

func strictness(e rules.Effect) int {
	return slices.Index([]rules.Effect{rules.Allow, rules.Ask, rules.Deny}, e)
}

func TestAnAddedAllowNeverLoosensADecision(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewPCG(11, 2026))
	for range 300 {
		set := randomSet(r, r.IntN(6))
		extra := randomSet(r, 1)[0]
		extra.ID, extra.Enabled, extra.Effect = "added", true, rules.Allow
		for _, target := range universe {
			before := rules.Decide(set, local, rules.Control, []rules.Target{target})
			after := rules.Decide(append(slices.Clone(set), extra), local, rules.Control, []rules.Target{target})
			if before.Effect == rules.Deny && !before.NoMatch && after.Effect != rules.Deny {
				t.Fatalf("%s: an added allow lifted a denial: %+v, then %+v", target.ID, before, after)
			}
			if !before.NoMatch && strictness(after.Effect) < strictness(before.Effect) {
				t.Fatalf("%s: an added allow loosened %s to %s", target.ID, before.Effect, after.Effect)
			}
		}
	}
}

func TestEachClassAcceptsItsEffectsOnly(t *testing.T) {
	t.Parallel()
	cases := []struct {
		class rules.Class
		want  []rules.Effect
	}{
		{rules.Read, []rules.Effect{rules.Allow, rules.Deny}},
		{rules.Diagnose, []rules.Effect{rules.Allow, rules.Deny}},
		{rules.Files, []rules.Effect{rules.Allow, rules.Deny}},
		{rules.Control, []rules.Effect{rules.Allow, rules.Ask, rules.Deny}},
		{rules.Configure("helper"), []rules.Effect{rules.Ask, rules.Deny}},
		{rules.Configure("area"), []rules.Effect{rules.Ask, rules.Deny}},
		{rules.Class("configure:"), nil},
		{rules.SystemBackup, []rules.Effect{rules.Ask, rules.Deny}},
		{rules.SystemRestart, []rules.Effect{rules.Ask, rules.Deny}},
		{rules.Class("system:"), nil},
		{rules.Class("system:Backup"), nil},
		{rules.Class("configure:Helper"), nil},
		{rules.Class("write"), nil},
	}
	for _, tc := range cases {
		for _, effect := range []rules.Effect{rules.Allow, rules.Ask, rules.Deny, "maybe"} {
			want := slices.Contains(tc.want, effect)
			if got := tc.class.Accepts(effect); got != want {
				t.Errorf("%q accepts %q = %v, want %v", tc.class, effect, got, want)
			}
			set := []rules.Rule{{
				ID: "r", Name: "r", Enabled: true, Subject: rules.Selector{All: true},
				Classes: []rules.Class{tc.class}, Effect: effect,
			}}
			if err := rules.Validate(set); (err == nil) != want {
				t.Errorf("Validate %q with %q: %v, want accepted = %v", tc.class, effect, err, want)
			}
		}
	}
}

func TestARuleSetThatSkippedValidationStillCannotAllowConfigurationOrParkARead(t *testing.T) {
	t.Parallel()
	set := []rules.Rule{
		{ID: "a", Name: "a", Enabled: true, Subject: rules.Selector{All: true}, Classes: []rules.Class{rules.Configure("helper")}, Effect: rules.Allow},
		{ID: "b", Name: "b", Enabled: true, Subject: rules.Selector{All: true}, Classes: []rules.Class{rules.Read}, Effect: rules.Ask},
		{ID: "c", Name: "c", Enabled: true, Subject: rules.Selector{All: true}, Classes: []rules.Class{rules.Control}, Effect: "maybe"},
	}
	none := []rules.Target{{Kind: rules.TargetNone}}
	if got := rules.Decide(set, local, rules.Configure("helper"), none).Effect; got != rules.Ask {
		t.Errorf("configure under an allow rule = %s, want ask", got)
	}
	if got := rules.Decide(set, local, rules.Read, none).Effect; got != rules.Deny {
		t.Errorf("read under an ask rule = %s, want deny", got)
	}
	if got := rules.Decide(set, local, rules.Control, none).Effect; got != rules.Deny {
		t.Errorf("control under an unknown effect = %s, want deny", got)
	}
}

// G5: a system action never runs on a rule alone (ADR 0018, decision 3).
// A rule over one that allows is refused, and one that skipped validation
// still asks; no match denies, a denial beside an approval denies, and a
// rule over one selects nothing but all.
func TestASystemRuleCannotAllow(t *testing.T) {
	t.Parallel()
	rule := func(effect rules.Effect, subject, except rules.Selector) rules.Rule {
		return rules.Rule{ID: "s-" + string(effect), Name: "s", Enabled: true, Subject: subject, Except: except, Classes: []rules.Class{rules.SystemBackup}, Effect: effect}
	}
	all := rules.Selector{All: true}
	if err := rules.Validate([]rules.Rule{rule(rules.Allow, all, rules.Selector{})}); err == nil {
		t.Error("a rule that allows a backup is accepted")
	}
	if err := rules.Validate([]rules.Rule{rule(rules.Ask, all, rules.Selector{})}); err != nil {
		t.Errorf("control: a rule that asks for a backup is refused: %v", err)
	}
	for name, sel := range map[string][2]rules.Selector{
		"a domain":     {{Domains: []string{"backup"}}, {}},
		"an exception": {all, {Domains: []string{"backup"}}},
	} {
		if err := rules.Validate([]rules.Rule{rule(rules.Ask, sel[0], sel[1])}); err == nil {
			t.Errorf("%s over a system action is accepted", name)
		}
	}
	none := []rules.Target{{Kind: rules.TargetNone}}
	if got := rules.Decide([]rules.Rule{rule(rules.Allow, all, rules.Selector{})}, local, rules.SystemBackup, none).Effect; got != rules.Ask {
		t.Errorf("a backup under an allow rule that skipped validation = %s, want ask", got)
	}
	if got := rules.Decide(nil, local, rules.SystemBackup, none); got.Effect != rules.Deny || !got.NoMatch {
		t.Errorf("a backup under no rule = %+v, want denied as no match", got)
	}
	both := []rules.Rule{rule(rules.Ask, all, rules.Selector{}), rule(rules.Deny, all, rules.Selector{})}
	if got := rules.Decide(both, local, rules.SystemBackup, none).Effect; got != rules.Deny {
		t.Errorf("a backup under ask and deny = %s, want deny", got)
	}
	if got := rules.Decide(both[:1], local, rules.SystemRestart, none).Effect; got != rules.Deny {
		t.Errorf("a restart under a rule for backups = %s, want deny", got)
	}
}

// setting is an entity of the category config whose device holds, or
// does not hold, an entity under the lock minimum.
func setting(id string, guardedDevice bool) rules.Target {
	t := entity(id, "")
	t.EntityCategory = "config"
	t.GuardedDevice = guardedDevice
	return t
}

// password is an entity that states the text mode password.
func password(id string) rules.Target {
	t := entity(id, "")
	t.Password = true
	return t
}

func TestLocksAlarmPanelsAndOpeningCoversAskAtLeast(t *testing.T) {
	t.Parallel()
	allowAll := []rules.Rule{{
		ID: "all", Name: "Control everything", Enabled: true, Subject: rules.Selector{All: true},
		Classes: []rules.Class{rules.Control, rules.Read}, Effect: rules.Allow,
	}}
	cover := func(class string) rules.Target {
		t := entity("cover.x", "hallway")
		t.DeviceClass = class
		return t
	}
	valve := func(class string) rules.Target {
		t := entity("valve.x", "hallway")
		t.DeviceClass = class
		return t
	}
	unregisteredLock := rules.Target{Kind: rules.TargetEntity, ID: "lock.template"}
	cases := []struct {
		name   string
		target rules.Target
		raised bool
	}{
		{"lock", entity("lock.front_door", "hallway"), true},
		{"lock without a registry entry", unregisteredLock, true},
		{"alarm panel", entity("alarm_control_panel.house", ""), true},
		{"garage cover", cover("garage"), true},
		{"door cover", cover("door"), true},
		{"gate cover", cover("gate"), true},
		{"window cover", cover("window"), false},
		{"cover without a class", cover(""), false},
		{"gas valve", valve("gas"), true},
		{"water valve", valve("water"), false},
		{"valve without a class", valve(""), false},
		{"gas as a cover's class", cover("gas"), false},
		{"switch", entity("switch.x", ""), false},
		{"setting of a guarded device", setting("switch.relock", true), true},
		{"setting of another device", setting("switch.relock", false), false},
		{"control entity of a guarded device", func() rules.Target { t := setting("switch.relock", true); t.EntityCategory = ""; return t }(), false},
		{"button of a guarded device", func() rules.Target { t := setting("button.start_engine", true); t.EntityCategory = ""; return t }(), true},
		{"diagnostic button of a guarded device", func() rules.Target { t := setting("button.refresh", true); t.EntityCategory = "diagnostic"; return t }(), true},
		{"button of another device", func() rules.Target { t := setting("button.start_engine", false); t.EntityCategory = ""; return t }(), false},
		{"button helper of a guarded device", func() rules.Target { t := setting("input_button.x", true); t.EntityCategory = ""; return t }(), false},
		{"diagnostic entity of a guarded device", func() rules.Target { t := setting("switch.relock", true); t.EntityCategory = "diagnostic"; return t }(), false},
		{"password text", password("text.pin"), true},
		{"password input_text", password("input_text.pin"), true},
		{"text", entity("text.name", ""), false},
		{"password mode on a sensor", password("sensor.pin"), false},
	}
	for _, tc := range cases {
		got := rules.Decide(allowAll, local, rules.Control, []rules.Target{tc.target})
		want := rules.Allow
		if tc.raised {
			want = rules.Ask
		}
		if got.Effect != want || got.Raised != tc.raised {
			t.Errorf("%s: control = %+v, want %s raised %v", tc.name, got, want, tc.raised)
		}
		if read := rules.Decide(allowAll, local, rules.Read, []rules.Target{tc.target}); read.Effect != rules.Allow || read.Raised {
			t.Errorf("%s: read = %+v, want allow, not raised", tc.name, read)
		}
	}
	deny := []rules.Rule{{
		ID: "no-locks", Name: "No locks", Enabled: true, Subject: rules.Selector{Domains: []string{"lock"}},
		Classes: []rules.Class{rules.Control}, Effect: rules.Deny,
	}}
	if got := rules.Decide(slices.Concat(deny, allowAll), local, rules.Control, []rules.Target{entity("lock.front_door", "")}); got.Effect != rules.Deny || got.Raised {
		t.Errorf("a denied lock = %+v, want deny, not raised", got)
	}
}

func TestAnExceptionNarrowsItsOwnRuleAndIsNoAllowance(t *testing.T) {
	t.Parallel()
	set := []rules.Rule{
		{
			ID: "no-locks", Name: "No locks but the shed", Enabled: true,
			Subject: rules.Selector{Domains: []string{"lock"}},
			Except:  rules.Selector{Entities: []string{"lock.shed"}},
			Classes: []rules.Class{rules.Control}, Effect: rules.Deny,
		},
	}
	if got := rules.Decide(set, local, rules.Control, []rules.Target{entity("lock.front_door", "")}); got.Effect != rules.Deny || got.NoMatch {
		t.Errorf("front door = %+v, want deny by the rule", got)
	}
	if got := rules.Decide(set, local, rules.Control, []rules.Target{entity("lock.shed", "")}); got.Effect != rules.Deny || !got.NoMatch {
		t.Errorf("shed without another rule = %+v, want deny by no match", got)
	}
	set = slices.Concat(set, []rules.Rule{{
		ID: "garden", Name: "Garden", Enabled: true, Subject: rules.Selector{All: true},
		Classes: []rules.Class{rules.Control}, Effect: rules.Allow,
	}})
	if got := rules.Decide(set, local, rules.Control, []rules.Target{entity("lock.shed", "")}); got.Effect != rules.Ask || !got.Raised {
		t.Errorf("shed under an allow = %+v, want ask raised", got)
	}
	if got := rules.Decide(set, local, rules.Control, []rules.Target{entity("lock.front_door", "")}); got.Effect != rules.Deny {
		t.Errorf("front door under an allow = %+v, want deny", got)
	}
}

func TestAWriteOverSeveralTargetsTakesTheStrictestEffect(t *testing.T) {
	t.Parallel()
	set := ownerExample()
	got := rules.Decide(set, local, rules.Control, []rules.Target{
		entity("switch.hallway_ceiling", "hallway"),
		entity("switch.hallway_lamp", "hallway"),
	})
	if got.Effect != rules.Deny || !slices.Equal(got.Deciding, []string{"not-the-lamp"}) {
		t.Errorf("ceiling and lamp = %+v, want deny by not-the-lamp", got)
	}
	got = rules.Decide(set, local, rules.Control, []rules.Target{
		entity("switch.hallway_ceiling", "hallway"),
		entity("switch.kitchen", "kitchen"),
	})
	if got.Effect != rules.Deny || !got.NoMatch {
		t.Errorf("ceiling and kitchen = %+v, want deny by no match", got)
	}
	if got := rules.Decide(set, local, rules.Read, nil); got.Effect != rules.Deny {
		t.Errorf("a call without targets = %+v, want deny", got)
	}
}

func TestRulesApplyToTheirClientsAndOnlyWhenEnabled(t *testing.T) {
	t.Parallel()
	rule := func(c rules.Clients, enabled bool) []rules.Rule {
		return []rules.Rule{{
			ID: "r", Name: "r", Enabled: enabled, Clients: c, Subject: rules.Selector{All: true},
			Classes: []rules.Class{rules.Read}, Effect: rules.Allow,
		}}
	}
	cases := []struct {
		name    string
		clients rules.Clients
		enabled bool
		caller  rules.Caller
		want    rules.Effect
	}{
		{"all clients, a local one", rules.Clients{}, true, local, rules.Allow},
		{"all clients, a remote one", rules.Clients{}, true, remote, rules.Deny},
		{"all clients, a caller without a profile", rules.Clients{}, true, rules.Caller{Client: "client-c"}, rules.Deny},
		{"the remote profile", rules.Clients{Profile: rules.Names{rules.ProfileRemote}}, true, remote, rules.Allow},
		{"disabled", rules.Clients{}, false, local, rules.Deny},
		{"its profile", rules.Clients{Profile: rules.Names{rules.ProfileLocal}}, true, local, rules.Allow},
		{"another profile", rules.Clients{Profile: rules.Names{rules.ProfileLocal}}, true, remote, rules.Deny},
		{"its client", rules.Clients{Client: rules.Names{"client-b"}}, true, remote, rules.Allow},
		{"another client", rules.Clients{Client: rules.Names{"client-b"}}, true, local, rules.Deny},
	}
	for _, tc := range cases {
		got := rules.Decide(rule(tc.clients, tc.enabled), tc.caller, rules.Read, []rules.Target{entity("switch.x", "")})
		if got.Effect != tc.want {
			t.Errorf("%s: %s, want %s", tc.name, got.Effect, tc.want)
		}
	}
}

// Opens tells the page whether a grant is refused every call: only an
// enabled rule that names the caller and opens a class its profile can be
// opened to counts.
func TestOpensCountsOnlyARuleNamingTheCallerThatOpensAClassItsProfileReaches(t *testing.T) {
	t.Parallel()
	rule := func(c rules.Clients, enabled bool, effect rules.Effect, classes ...rules.Class) []rules.Rule {
		return []rules.Rule{{
			ID: "r", Name: "r", Enabled: enabled, Clients: c, Subject: rules.Selector{All: true},
			Classes: classes, Effect: effect,
		}}
	}
	named := rules.Clients{Profile: rules.Names{rules.ProfileRemote}}
	cases := []struct {
		name   string
		set    []rules.Rule
		caller rules.Caller
		want   bool
	}{
		{"no rule", nil, remote, false},
		{"a rule for every client", rule(rules.Clients{}, true, rules.Allow, rules.Read), remote, false},
		{"its profile allowed a read", rule(named, true, rules.Allow, rules.Read), remote, true},
		{"its profile asked a control", rule(named, true, rules.Ask, rules.Control), remote, true},
		{"its client allowed a read", rule(rules.Clients{Client: rules.Names{"client-b"}}, true, rules.Allow, rules.Read), remote, true},
		{"another client", rule(rules.Clients{Client: rules.Names{"client-a"}}, true, rules.Allow, rules.Read), remote, false},
		{"its profile denied", rule(named, true, rules.Deny, rules.Read, rules.Control), remote, false},
		{"its profile disabled", rule(named, false, rules.Allow, rules.Read), remote, false},
		{"its profile asked a change of configuration", rule(named, true, rules.Ask, rules.Configure("helper")), remote, false},
		{"its profile asked a system action", rule(named, true, rules.Ask, rules.SystemBackup), remote, false},
		{"its profile allowed the files", rule(named, true, rules.Allow, rules.Files), remote, false},
		{"the local profile asked a change of configuration", rule(rules.Clients{Profile: rules.Names{rules.ProfileLocal}}, true, rules.Ask, rules.Configure("helper")), local, true},
	}
	for _, tc := range cases {
		if got := rules.Opens(tc.set, tc.caller); got != tc.want {
			t.Errorf("%s: %t, want %t", tc.name, got, tc.want)
		}
	}
}

func TestSelectorsMatchEntitiesAsCoreExpandsATarget(t *testing.T) {
	t.Parallel()
	full := rules.Target{
		Kind: rules.TargetEntity, ID: "sensor.door_battery", InRegistry: true,
		Devices: []string{"dev-child", "dev-hub"}, Area: "hallway", Floor: "ground",
		Labels: []string{"lbl-device"}, DeviceClass: "battery", Integration: "zha", EntityCategory: "diagnostic",
	}
	unregistered := full
	unregistered.InRegistry = false
	cases := []struct {
		name     string
		selector rules.Selector
		want     bool
		wantUnr  bool
	}{
		{"all", rules.Selector{All: true}, true, true},
		{"entity", rules.Selector{Entities: []string{"sensor.door_battery"}}, true, true},
		{"domain", rules.Selector{Domains: []string{"sensor"}}, true, true},
		{"device class", rules.Selector{DeviceClasses: []string{"battery"}}, true, true},
		{"the parent device", rules.Selector{Devices: []string{"dev-hub"}}, true, false},
		{"area", rules.Selector{Areas: []string{"hallway"}}, true, false},
		{"floor", rules.Selector{Floors: []string{"ground"}}, true, false},
		{"label of the device", rules.Selector{Labels: []string{"lbl-device"}}, true, false},
		{"integration", rules.Selector{Integrations: []string{"zha"}}, true, false},
		{"diagnostic category", rules.Selector{EntityCategories: []string{"diagnostic"}}, true, false},
		{"another area", rules.Selector{Areas: []string{"kitchen"}}, false, false},
		{"domain and another area", rules.Selector{Domains: []string{"sensor"}, Areas: []string{"kitchen"}}, false, false},
		{"one of two domains", rules.Selector{Domains: []string{"light", "sensor"}}, true, true},
	}
	for _, tc := range cases {
		set := []rules.Rule{{
			ID: "r", Name: "r", Enabled: true, Subject: tc.selector,
			Classes: []rules.Class{rules.Read}, Effect: rules.Allow,
		}}
		if got := len(rules.Explain(set, local, rules.Read, full)) == 1; got != tc.want {
			t.Errorf("%s: matches a registered entity = %v, want %v", tc.name, got, tc.want)
		}
		if got := len(rules.Explain(set, local, rules.Read, unregistered)) == 1; got != tc.wantUnr {
			t.Errorf("%s: matches an entity without a registry entry = %v, want %v", tc.name, got, tc.wantUnr)
		}
	}
}

func TestSelectorsMatchRegistryObjectsOnlyByWhatTheyCarry(t *testing.T) {
	t.Parallel()
	area := rules.Target{Kind: rules.TargetArea, ID: "hallway", Floor: "ground", Labels: []string{"lbl"}}
	floor := rules.Target{Kind: rules.TargetFloor, ID: "ground"}
	label := rules.Target{Kind: rules.TargetLabel, ID: "lbl"}
	creation := rules.Target{Kind: rules.TargetNone, Creates: "input_boolean"}
	system := rules.Target{Kind: rules.TargetNone}
	dashboard := rules.Target{Kind: rules.TargetDashboard, ID: "hallway"}
	app := rules.Target{Kind: rules.TargetApp, ID: "hallway", Integration: "hassio", Devices: []string{"hallway"}}
	cases := []struct {
		name     string
		selector rules.Selector
		want     map[string]bool
	}{
		{"all", rules.Selector{All: true}, map[string]bool{"area": true, "floor": true, "label": true, "creation": true, "system": true, "dashboard": true, "app": true}},
		{"area", rules.Selector{Areas: []string{"hallway"}}, map[string]bool{"area": true}},
		{"floor", rules.Selector{Floors: []string{"ground"}}, map[string]bool{"area": true, "floor": true}},
		{"label", rules.Selector{Labels: []string{"lbl"}}, map[string]bool{"area": true, "label": true}},
		{"domain", rules.Selector{Domains: []string{"input_boolean"}}, map[string]bool{"creation": true}},
		{"device", rules.Selector{Devices: []string{"hallway"}}, map[string]bool{}},
		{"entity", rules.Selector{Entities: []string{"hallway"}}, map[string]bool{}},
		{"device class", rules.Selector{DeviceClasses: []string{"hallway"}}, map[string]bool{}},
		{"area and a domain", rules.Selector{Areas: []string{"hallway"}, Domains: []string{"light"}}, map[string]bool{}},
		{"integration", rules.Selector{Integrations: []string{"hassio"}}, map[string]bool{}},
	}
	targets := map[string]rules.Target{"area": area, "floor": floor, "label": label, "creation": creation, "system": system, "dashboard": dashboard, "app": app}
	for _, tc := range cases {
		set := []rules.Rule{{
			ID: "r", Name: "r", Enabled: true, Subject: tc.selector,
			Classes: []rules.Class{rules.Read}, Effect: rules.Allow,
		}}
		for name, target := range targets {
			if got := len(rules.Explain(set, local, rules.Read, target)) == 1; got != tc.want[name] {
				t.Errorf("%s selector on %s: matches = %v, want %v", tc.name, name, got, tc.want[name])
			}
		}
	}
}

// An external statistic is matched by all and by the integration that is
// its source, never by a selector of entities, even one whose id equals the
// statistic's id, its source or its name (ADR 0044): Core records nothing
// beside it that such a selector could read.
func TestAnEntitySelectorNeverMatchesAStatistic(t *testing.T) {
	t.Parallel()
	statistic := rules.Target{Kind: rules.TargetStatistic, ID: "tibber:home", Integration: "tibber"}
	cases := map[string]struct {
		selector rules.Selector
		want     bool
	}{
		"all":                           {rules.Selector{All: true}, true},
		"its source":                    {rules.Selector{Integrations: []string{"tibber"}}, true},
		"another source":                {rules.Selector{Integrations: []string{"opower"}}, false},
		"its source and a domain":       {rules.Selector{Integrations: []string{"tibber"}, Domains: []string{"tibber"}}, false},
		"entities, its id":              {rules.Selector{Entities: []string{"tibber:home"}}, false},
		"domains, its source":           {rules.Selector{Domains: []string{"tibber"}}, false},
		"device classes, its name":      {rules.Selector{DeviceClasses: []string{"home"}}, false},
		"devices, its source":           {rules.Selector{Devices: []string{"tibber"}}, false},
		"areas, its name":               {rules.Selector{Areas: []string{"home"}}, false},
		"floors, its name":              {rules.Selector{Floors: []string{"home"}}, false},
		"labels, its source":            {rules.Selector{Labels: []string{"tibber"}}, false},
		"entity categories, its name":   {rules.Selector{EntityCategories: []string{"home"}}, false},
		"statistics, its id":            {rules.Selector{Statistics: []string{"tibber:home"}}, true},
		"statistics, another id":        {rules.Selector{Statistics: []string{"tibber:away"}}, false},
		"statistics and its source":     {rules.Selector{Statistics: []string{"tibber:home"}, Integrations: []string{"tibber"}}, true},
		"statistics and another source": {rules.Selector{Statistics: []string{"tibber:home"}, Integrations: []string{"opower"}}, false},
	}
	for name, tc := range cases {
		set := []rules.Rule{{
			ID: "r", Name: "r", Enabled: true, Subject: tc.selector,
			Classes: []rules.Class{rules.Read}, Effect: rules.Allow,
		}}
		if got := len(rules.Explain(set, local, rules.Read, statistic)) == 1; got != tc.want {
			t.Errorf("%s: matches the statistic = %v, want %v", name, got, tc.want)
		}
	}
}

// The list statistics reaches an external statistic only: an entity, an
// area, a floor, a label, a dashboard, an App and a call about nothing are
// missed, even where their id is the one the list names.
func TestTheStatisticsListReachesNothingButAStatistic(t *testing.T) {
	t.Parallel()
	for name, target := range map[string]rules.Target{
		"entity":    {Kind: rules.TargetEntity, ID: "tibber:home", InRegistry: true, Integration: "tibber"},
		"area":      {Kind: rules.TargetArea, ID: "tibber:home"},
		"floor":     {Kind: rules.TargetFloor, ID: "tibber:home"},
		"label":     {Kind: rules.TargetLabel, ID: "tibber:home"},
		"dashboard": {Kind: rules.TargetDashboard, ID: "tibber:home"},
		"app":       {Kind: rules.TargetApp, ID: "tibber:home"},
		"nothing":   {Kind: rules.TargetNone, Creates: "tibber:home"},
	} {
		set := []rules.Rule{{
			ID: "r", Name: "r", Enabled: true, Subject: rules.Selector{Statistics: []string{"tibber:home"}},
			Classes: []rules.Class{rules.Read}, Effect: rules.Allow,
		}}
		if len(rules.Explain(set, local, rules.Read, target)) != 0 {
			t.Errorf("the list statistics matches a target of kind %s", name)
		}
	}
}

func TestValidateRefusesARuleTheEngineMustNotRun(t *testing.T) {
	t.Parallel()
	good := func() rules.Rule {
		return rules.Rule{
			ID: "r", Name: "r", Enabled: true, Subject: rules.Selector{All: true},
			Classes: []rules.Class{rules.Read}, Effect: rules.Allow,
		}
	}
	if err := rules.Validate([]rules.Rule{good()}); err != nil {
		t.Fatalf("a good rule: %v", err)
	}
	cases := map[string]func(*rules.Rule){
		"a statistic of another shape": func(r *rules.Rule) { r.Subject = rules.Selector{Statistics: []string{"sensor.energy"}} },
		"statistics beside all":        func(r *rules.Rule) { r.Subject = rules.Selector{All: true, Statistics: []string{"tibber:home"}} },
		"no id":                        func(r *rules.Rule) { r.ID = "" },
		"id of another form":           func(r *rules.Rule) { r.ID = "R 1" },
		"no name":                      func(r *rules.Rule) { r.Name = " " },
		"no class":                     func(r *rules.Rule) { r.Classes = nil },
		"unknown class":                func(r *rules.Rule) { r.Classes = []rules.Class{"write"} },
		"unknown effect":               func(r *rules.Rule) { r.Effect = "maybe" },
		"empty subject":                func(r *rules.Rule) { r.Subject = rules.Selector{} },
		"all with a list":              func(r *rules.Rule) { r.Subject.Domains = []string{"light"} },
		"an empty id":                  func(r *rules.Rule) { r.Subject = rules.Selector{Areas: []string{""}} },
		"except everything":            func(r *rules.Rule) { r.Except = rules.Selector{All: true} },
		"except an empty id":           func(r *rules.Rule) { r.Except = rules.Selector{Labels: []string{""}} },
		"profile and client": func(r *rules.Rule) {
			r.Clients = rules.Clients{Profile: rules.Names{rules.ProfileLocal}, Client: rules.Names{"c"}}
		},
		"unknown profile":   func(r *rules.Rule) { r.Clients = rules.Clients{Profile: rules.Names{"guest"}} },
		"configure allowed": func(r *rules.Rule) { r.Classes = []rules.Class{rules.Configure("helper")} },
	}
	for name, spoil := range cases {
		r := good()
		spoil(&r)
		if err := rules.Validate([]rules.Rule{r}); !errors.Is(err, rules.ErrInvalid) {
			t.Errorf("%s: Validate = %v, want ErrInvalid", name, err)
		}
	}
	if err := rules.Validate([]rules.Rule{good(), good()}); !errors.Is(err, rules.ErrInvalid) {
		t.Errorf("an id used twice: Validate = %v, want ErrInvalid", err)
	}
}

func TestAListThatCannotBeFilteredRunsOnlyWhereNothingIsLeftOut(t *testing.T) {
	all := rules.Rule{
		ID: "all", Enabled: true, Subject: rules.Selector{All: true},
		Classes: []rules.Class{rules.Read}, Effect: rules.Allow,
	}
	allBut := rules.Rule{
		ID: "all-but-lamp", Enabled: true, Subject: rules.Selector{All: true},
		Except:  rules.Selector{Entities: []string{"light.lamp"}},
		Classes: []rules.Class{rules.Read}, Effect: rules.Allow,
	}
	hallway := rules.Rule{
		ID: "hallway", Enabled: true, Subject: rules.Selector{Areas: []string{"hallway"}},
		Classes: []rules.Class{rules.Read}, Effect: rules.Allow,
	}
	lamp := rules.Rule{
		ID: "not-the-lamp", Enabled: true, Subject: rules.Selector{Entities: []string{"light.lamp"}},
		Classes: []rules.Class{rules.Read}, Effect: rules.Deny,
	}
	off := lamp
	off.Enabled = false
	remoteOnly := lamp
	remoteOnly.Clients = rules.Clients{Profile: rules.Names{rules.ProfileRemote}}
	diagnose := lamp
	diagnose.Classes = []rules.Class{rules.Diagnose}

	cases := []struct {
		name string
		set  []rules.Rule
		want rules.Effect
	}{
		{"all with no exception", []rules.Rule{all}, rules.Allow},
		{"no rule", nil, rules.Deny},
		{"all with an exception", []rules.Rule{allBut}, rules.Deny},
		{"a narrower allow only", []rules.Rule{hallway}, rules.Deny},
		{"all and a narrower deny", []rules.Rule{all, lamp}, rules.Deny},
		{"all and a disabled deny", []rules.Rule{all, off}, rules.Allow},
		{"all and a deny for another profile", []rules.Rule{all, remoteOnly}, rules.Allow},
		{"all and a deny of another class", []rules.Rule{all, diagnose}, rules.Allow},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := rules.Unfiltered(tc.set, local, rules.Read).Effect; got != tc.want {
				t.Fatalf("Unfiltered = %s, want %s", got, tc.want)
			}
		})
	}
}

func TestReadableNeedsAnEnabledAllowForTheCallerAndClass(t *testing.T) {
	all := rules.Rule{
		ID: "all", Enabled: true, Subject: rules.Selector{All: true},
		Classes: []rules.Class{rules.Read}, Effect: rules.Allow,
	}
	hallway := rules.Rule{
		ID: "hallway", Enabled: true, Subject: rules.Selector{Areas: []string{"hallway"}},
		Except:  rules.Selector{Entities: []string{"light.lamp"}},
		Classes: []rules.Class{rules.Read}, Effect: rules.Allow,
	}
	off := all
	off.Enabled = false
	otherClient := all
	otherClient.Clients = rules.Clients{Client: rules.Names{"client-b"}}
	otherProfile := all
	otherProfile.Clients = rules.Clients{Profile: rules.Names{rules.ProfileRemote}}
	diagnose := all
	diagnose.Classes = []rules.Class{rules.Diagnose}
	closed := rules.Rule{
		ID: "closed", Enabled: true, Subject: rules.Selector{All: true},
		Classes: []rules.Class{rules.Read}, Effect: rules.Deny,
	}
	asking := all
	asking.Effect = rules.Ask

	cases := []struct {
		name     string
		set      []rules.Rule
		want     rules.Effect
		deciding []string
	}{
		{"an empty set", nil, rules.Deny, nil},
		{"allow all", []rules.Rule{all}, rules.Allow, []string{"all"}},
		{"allow one area with an exception", []rules.Rule{hallway}, rules.Allow, []string{"hallway"}},
		{"a disabled allow", []rules.Rule{off}, rules.Deny, nil},
		{"an allow for another client", []rules.Rule{otherClient}, rules.Deny, nil},
		{"an allow for another profile", []rules.Rule{otherProfile}, rules.Deny, nil},
		{"an allow of another class", []rules.Rule{diagnose}, rules.Deny, nil},
		{"a deny only", []rules.Rule{closed}, rules.Deny, nil},
		{"an ask, which a read takes as deny", []rules.Rule{asking}, rules.Deny, nil},
		{"an allow and a deny for all", []rules.Rule{all, closed}, rules.Allow, []string{"all"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := rules.Readable(tc.set, local, rules.Read)
			if d.Effect != tc.want || !slices.Equal(d.Deciding, tc.deciding) || d.NoMatch != (tc.want == rules.Deny) {
				t.Fatalf("Readable = %+v, want %s by %v", d, tc.want, tc.deciding)
			}
		})
	}
}

// A rule without clients opens to the local profile only, but its denial
// binds every caller (ADR 0023, decision 7): a remote client opened by a
// rule that names it is still held by a denial for every client, for a
// named target, for a list that cannot be filtered and for one that can.
func TestADenialWithoutClientsBindsARemoteClient(t *testing.T) {
	t.Parallel()
	remote := rules.Caller{Profile: rules.ProfileRemote, Client: "client-r"}
	unknown := rules.Caller{Client: "client-u"}
	set := []rules.Rule{{
		ID: "remote-reads", Name: "r", Enabled: true, Clients: rules.Clients{Profile: rules.Names{rules.ProfileRemote}},
		Subject: rules.Selector{All: true}, Classes: []rules.Class{rules.Read, rules.Control}, Effect: rules.Allow,
	}, {
		ID: "deny-heater", Name: "d", Enabled: true, Subject: rules.Selector{Entities: []string{"switch.heater"}},
		Classes: []rules.Class{rules.Read, rules.Control}, Effect: rules.Deny,
	}, {
		ID: "ask-all", Name: "a", Enabled: true, Subject: rules.Selector{All: true},
		Classes: []rules.Class{rules.Control}, Effect: rules.Ask,
	}}
	for _, class := range []rules.Class{rules.Read, rules.Control} {
		if got := rules.Decide(set, remote, class, []rules.Target{entity("switch.heater", "")}); got.Effect != rules.Deny ||
			!slices.Equal(got.Deciding, []string{"deny-heater"}) {
			t.Errorf("%s of the denied switch for a remote client = %+v, want deny by deny-heater", class, got)
		}
	}
	// An ask without clients opens to the local profile only: it does not
	// raise the remote client's allow.
	if got := rules.Decide(set, remote, rules.Control, []rules.Target{entity("switch.fan", "")}); got.Effect != rules.Allow {
		t.Errorf("control of another switch for a remote client = %+v, want allow by remote-reads alone", got)
	}
	if got := rules.Unfiltered(set, remote, rules.Read); got.Effect != rules.Deny || !slices.Equal(got.Deciding, []string{"deny-heater"}) {
		t.Errorf("an unfiltered list for a remote client = %+v, want deny by deny-heater", got)
	}
	if got := rules.Decide(set, unknown, rules.Read, []rules.Target{entity("switch.heater", "")}); got.Effect != rules.Deny || got.NoMatch {
		t.Errorf("a caller without a profile = %+v, want deny by deny-heater", got)
	}
}

// A list of clients is a union: the rule counts for each caller it names,
// by id or by profile, and for no other, whatever its effect (ADR 0040).
func TestARuleForAListOfClientsAppliesToEachNamedAndToNoOther(t *testing.T) {
	t.Parallel()
	rule := func(c rules.Clients, effect rules.Effect) []rules.Rule {
		return []rules.Rule{{
			ID: "r", Name: "r", Enabled: true, Clients: c, Subject: rules.Selector{All: true},
			Classes: []rules.Class{rules.Read}, Effect: effect,
		}}
	}
	clientsAB := rules.Clients{Client: rules.Names{"client-a", "client-b"}}
	bothProfiles := rules.Clients{Profile: rules.Names{rules.ProfileLocal, rules.ProfileRemote}}
	cases := []struct {
		name    string
		clients rules.Clients
		effect  rules.Effect
		caller  rules.Caller
		want    rules.Effect
	}{
		{"the first client named", clientsAB, rules.Allow, rules.Caller{Profile: rules.ProfileLocal, Client: "client-a"}, rules.Allow},
		{"the second client named, remote", clientsAB, rules.Allow, rules.Caller{Profile: rules.ProfileRemote, Client: "client-b"}, rules.Allow},
		{"a client not named, local", clientsAB, rules.Allow, rules.Caller{Profile: rules.ProfileLocal, Client: "client-c"}, rules.Deny},
		{"a client not named, remote", clientsAB, rules.Allow, rules.Caller{Profile: rules.ProfileRemote, Client: "client-c"}, rules.Deny},
		{"both profiles, a local caller", bothProfiles, rules.Allow, local, rules.Allow},
		{"both profiles, a remote caller", bothProfiles, rules.Allow, remote, rules.Allow},
	}
	for _, tc := range cases {
		got := rules.Decide(rule(tc.clients, tc.effect), tc.caller, rules.Read, []rules.Target{entity("switch.x", "")})
		if got.Effect != tc.want {
			t.Errorf("%s: %s, want %s", tc.name, got.Effect, tc.want)
		}
	}
	// A denial for a list binds the clients it names, not every client:
	// the other one is left to the rule that allows it.
	set := append(rule(rules.Clients{}, rules.Allow), rule(clientsAB, rules.Deny)...)
	set[1].ID = "deny"
	if got := rules.Decide(set, rules.Caller{Profile: rules.ProfileLocal, Client: "client-c"}, rules.Read, []rules.Target{entity("switch.x", "")}); got.Effect != rules.Allow {
		t.Errorf("a client the denial does not name: %s, want allow", got.Effect)
	}
	if got := rules.Decide(set, rules.Caller{Profile: rules.ProfileLocal, Client: "client-a"}, rules.Read, []rules.Target{entity("switch.x", "")}); got.Effect != rules.Deny {
		t.Errorf("a client the denial names: %s, want deny", got.Effect)
	}
}

// Opens counts a list only for the callers in it: a remote client that a
// list leaves out is still refused every call (ADR 0023, decision 7).
func TestOpensCountsAListOnlyForTheCallersItNames(t *testing.T) {
	t.Parallel()
	set := []rules.Rule{{
		ID: "r", Name: "r", Enabled: true, Clients: rules.Clients{Client: rules.Names{"client-a", "client-b"}},
		Subject: rules.Selector{All: true}, Classes: []rules.Class{rules.Read}, Effect: rules.Allow,
	}}
	for client, want := range map[string]bool{"client-a": true, "client-b": true, "client-c": false} {
		if got := rules.Opens(set, rules.Caller{Profile: rules.ProfileRemote, Client: client}); got != want {
			t.Errorf("remote %s: %t, want %t", client, got, want)
		}
	}
	set[0].Clients = rules.Clients{Profile: rules.Names{rules.ProfileLocal, rules.ProfileRemote}}
	if !rules.Opens(set, remote) {
		t.Error("a list of profiles holding remote does not open to a remote client")
	}
}

// A list that names nobody, names one twice, holds an empty name or an
// unknown profile is refused, and so is a profile beside a client: the
// meaning of both together is not decided (ADR 0040).
func TestAListNamingAClientTwiceOrAProfileBesideAClientIsRefused(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]rules.Clients{
		"an empty list of clients":  {Client: rules.Names{}},
		"an empty list of profiles": {Profile: rules.Names{}},
		"a client twice":            {Client: rules.Names{"c", "d", "c"}},
		"a profile twice":           {Profile: rules.Names{rules.ProfileRemote, rules.ProfileRemote}},
		"an empty client":           {Client: rules.Names{"c", ""}},
		"an unknown profile":        {Profile: rules.Names{rules.ProfileLocal, "guest"}},
		"profiles beside clients":   {Profile: rules.Names{rules.ProfileRemote}, Client: rules.Names{"c", "d"}},
	} {
		r := rules.Rule{
			ID: "r", Name: "r", Enabled: true, Clients: c, Subject: rules.Selector{All: true},
			Classes: []rules.Class{rules.Read}, Effect: rules.Allow,
		}
		if err := rules.Validate([]rules.Rule{r}); !errors.Is(err, rules.ErrInvalid) {
			t.Errorf("%s: Validate = %v, want ErrInvalid", name, err)
		}
	}
}

// Asks finds a rule that asks whichever client it is for, and only one that
// is in force for the target and the class.
func TestAsksFindsARuleForAnyClient(t *testing.T) {
	t.Parallel()
	rule := func(change func(r *rules.Rule)) []rules.Rule {
		r := rules.Rule{
			ID: "ask", Name: "Ask", Enabled: true,
			Subject: rules.Selector{Areas: []string{"hallway"}},
			Classes: []rules.Class{rules.Control}, Effect: rules.Ask,
		}
		change(&r)
		return []rules.Rule{r}
	}
	for name, c := range map[string]struct {
		set  []rules.Rule
		want bool
	}{
		"for all":            {rule(func(*rules.Rule) {}), true},
		"for another client": {rule(func(r *rules.Rule) { r.Clients.Client = rules.Names{"someone-else"} }), true},
		"off":                {rule(func(r *rules.Rule) { r.Enabled = false }), false},
		"allows":             {rule(func(r *rules.Rule) { r.Effect = rules.Allow }), false},
		"another class":      {rule(func(r *rules.Rule) { r.Classes = []rules.Class{rules.Read} }), false},
		"another area":       {rule(func(r *rules.Rule) { r.Subject.Areas = []string{"attic"} }), false},
		"excepted":           {rule(func(r *rules.Rule) { r.Except.Entities = []string{"switch.lamp"} }), false},
	} {
		if got := rules.Asks(c.set, rules.Control, entity("switch.lamp", "hallway")); got != c.want {
			t.Errorf("%s: %t, want %t", name, got, c.want)
		}
	}
}

// The kinds the engine knows are the catalogue's: every kind of
// configuration it changes and every system action it has a tool for.
func TestTheKindsOfClassesAreTheCatalogues(t *testing.T) {
	t.Parallel()
	want := map[rules.Class]bool{}
	for _, kind := range catalog.Kinds() {
		want[rules.Configure(string(kind))] = true
	}
	for _, tool := range catalog.All() {
		if !tool.Class.Reads() && tool.Class != rules.Control {
			want[tool.Class] = true
		}
	}
	for class := range want {
		if err := rules.KnownClasses([]rules.Rule{{ID: "r", Classes: []rules.Class{class}}}); err != nil {
			t.Errorf("the catalogue has %s: %v", class, err)
		}
	}
	if got := rules.Kinds(); len(got) != len(want) {
		t.Errorf("the engine knows %v, the catalogue has %v", got, want)
	}
}

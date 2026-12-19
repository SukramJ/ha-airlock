// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel_test

import (
	"testing"

	"github.com/SukramJ/ha-airlock/internal/panel"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

func lightRule(effect rules.Effect) rules.Rule {
	return rules.Rule{
		ID: "lights", Name: "Lights", Enabled: true,
		Subject: rules.Selector{Domains: []string{"light"}},
		Classes: []rules.Class{rules.Control}, Effect: effect,
	}
}

// A change of one rule is no loosening only where it provably opens
// nothing; every other change counts as one.
func TestLoosensChange(t *testing.T) {
	t.Parallel()
	change := func(effect rules.Effect, edit func(*rules.Rule)) (rules.Rule, rules.Rule) {
		before := lightRule(effect)
		after := lightRule(effect)
		edit(&after)
		return before, after
	}
	for name, c := range map[string]struct {
		effect  rules.Effect
		edit    func(*rules.Rule)
		loosens bool
	}{
		"deny renamed":         {rules.Deny, func(r *rules.Rule) { r.Name = "Other" }, false},
		"deny disabled":        {rules.Deny, func(r *rules.Rule) { r.Enabled = false }, true},
		"ask disabled":         {rules.Ask, func(r *rules.Rule) { r.Enabled = false }, true},
		"allow disabled":       {rules.Allow, func(r *rules.Rule) { r.Enabled = false }, false},
		"deny to ask":          {rules.Deny, func(r *rules.Rule) { r.Effect = rules.Ask }, true},
		"ask to allow":         {rules.Ask, func(r *rules.Rule) { r.Effect = rules.Allow }, true},
		"allow to deny":        {rules.Allow, func(r *rules.Rule) { r.Effect = rules.Deny }, false},
		"ask to deny":          {rules.Ask, func(r *rules.Rule) { r.Effect = rules.Deny }, false},
		"deny excepted":        {rules.Deny, func(r *rules.Rule) { r.Except.Entities = []string{"light.desk"} }, true},
		"deny for one client":  {rules.Deny, func(r *rules.Rule) { r.Clients.Client = rules.Names{"c"} }, true},
		"allow widened":        {rules.Allow, func(r *rules.Rule) { r.Subject.Domains = append(r.Subject.Domains, "switch") }, true},
		"allow class added":    {rules.Allow, func(r *rules.Rule) { r.Classes = append(r.Classes, rules.Read) }, true},
		"deny to allow":        {rules.Deny, func(r *rules.Rule) { r.Effect = rules.Allow }, true},
		"empty list written":   {rules.Deny, func(r *rules.Rule) { r.Except.Labels = []string{} }, false},
		"disabled allow moved": {rules.Allow, func(r *rules.Rule) { r.Enabled = false; r.Subject.Domains = []string{"lock"} }, false},
	} {
		before, after := change(c.effect, c.edit)
		if got := panel.LoosensChange(before, after); got != c.loosens {
			t.Errorf("%s: loosens = %t, want %t", name, got, c.loosens)
		}
	}
}

// A rule enabled again loosens as an added one does: when it grants.
func TestLoosensChangeOfARuleSwitchedOn(t *testing.T) {
	t.Parallel()
	for effect, want := range map[rules.Effect]bool{rules.Allow: true, rules.Ask: true, rules.Deny: false} {
		before := lightRule(effect)
		before.Enabled = false
		if got := panel.LoosensChange(before, lightRule(effect)); got != want {
			t.Errorf("%s switched on: loosens = %t, want %t", effect, got, want)
		}
	}
}

// At the level of sets: a granting rule added and a restricting rule
// taken away loosen; the opposite does not.
func TestDiffLoosens(t *testing.T) {
	t.Parallel()
	deny, allow := lightRule(rules.Deny), lightRule(rules.Allow)
	allow.ID = "allow-lights"
	// A switched-off allow that names a label: it decides nothing, but
	// the gate's label guard protects the label it names.
	labelled := lightRule(rules.Allow)
	labelled.ID, labelled.Enabled, labelled.Subject = "private", false, rules.Selector{Labels: []string{"private"}}
	other := deny
	other.ID, other.Except = "keeps-private", rules.Selector{Labels: []string{"private"}}
	for name, c := range map[string]struct {
		base, draft []rules.Rule
		want        bool
	}{
		"allow added":   {nil, []rules.Rule{allow}, true},
		"deny added":    {nil, []rules.Rule{deny}, false},
		"deny removed":  {[]rules.Rule{deny}, nil, true},
		"allow removed": {[]rules.Rule{allow}, nil, false},
		"unchanged":     {[]rules.Rule{deny, allow}, []rules.Rule{allow, deny}, false},
		"label freed":   {[]rules.Rule{labelled}, nil, true},
		"label moved":   {[]rules.Rule{labelled, other}, []rules.Rule{other}, false},
	} {
		if got := panel.DiffLoosens(c.base, c.draft); got != c.want {
			t.Errorf("%s: loosens = %t, want %t", name, got, c.want)
		}
	}
}

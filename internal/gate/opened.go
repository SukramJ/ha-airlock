// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"slices"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// Held is what deciding a call that names an entity reads besides the
// rules: the entity's target and what Decide asks its Registry.
// A watcher keeps it as the owner last accepted it, and decides it again
// under the rules of today (ADR 0007, step 7). The gate never reads a held
// value: every call reads Home Assistant afresh.
type Held struct {
	Target   rules.Target
	Forwards bool
	OwnApp   bool
	// Members are what controlling a group acts on, each with its own
	// facts, and Unread why they could not all be read (ADR 0058).
	Members []Held
	Unread  string
}

// HeldOf reads from reg what a decision about t reads besides the rules.
// An own App that cannot be told is held as not the App's: while the
// App's slug is unknown every call but a read is stopped before the rules
// (appUnknown), on both sides of a comparison alike.
func HeldOf(reg Registry, t rules.Target) Held {
	h := heldAlone(reg, t)
	members, unread := reg.Members(t)
	h.Unread = unread
	for i := range members {
		h.Members = append(h.Members, heldAlone(reg, members[i]))
	}
	return h
}

func heldAlone(reg Registry, t rules.Target) Held {
	own, err := reg.OwnApp(t)
	return Held{Target: t, Forwards: reg.Forwards(t), OwnApp: err == nil && own}
}

// held answers Decide's questions from a Held, for its own target and the
// members it holds.
type held struct{ h Held }

func (r held) of(t rules.Target) *Held {
	if i := slices.IndexFunc(r.h.Members, func(m Held) bool { return m.Target.ID == t.ID }); i >= 0 {
		return &r.h.Members[i]
	}
	return &r.h
}

func (r held) Forwards(t rules.Target) bool        { return r.of(t).Forwards }
func (r held) OwnApp(t rules.Target) (bool, error) { return r.of(t).OwnApp, nil }

func (r held) Members(rules.Target) (members []rules.Target, unread string) {
	for i := range r.h.Members {
		members = append(members, r.h.Members[i].Target)
	}
	return members, r.h.Unread
}

// ClassesOf are the classes of call that can name an entity of the
// domain: every entity is read, controlled and configured as an entity;
// a helper's entity is configured as a helper as well, a scene's as a
// scene, a script's as a script, an automation's as an automation. A
// scene, script or automation of another integration has no configuration
// a tool changes; what the rules decide for it is shown all the same.
func ClassesOf(domain string) []rules.Class {
	out := []rules.Class{rules.Read, rules.Control, rules.Configure(string(catalog.KindEntity))}
	if slices.Contains(catalog.HelperDomains(), domain) {
		out = append(out, rules.Configure(string(catalog.KindHelper)))
	}
	switch domain {
	case "scene":
		out = append(out, rules.Configure(string(catalog.KindScene)))
	case "script":
		out = append(out, rules.Configure(string(catalog.KindScript)))
	case "automation":
		out = append(out, rules.Configure(string(catalog.KindAutomation)))
	}
	return out
}

// DecideClass decides one class of call for the entity t, through the
// gate's own decisions: a read as the filter decides an item of the states
// list, which is not read from the entity registry, and every other class
// as the gate decides a tool that names the entity. reg answers what Decide
// asks besides the rules. The page's in-force view and the watcher's
// comparison both ask it, so that both show what the gate does.
func DecideClass(set []rules.Rule, caller rules.Caller, class rules.Class, app string, reg Registry, t rules.Target) Verdict {
	if class == rules.Read {
		return DecideItem(set, caller, class, t, false, true)
	}
	return DecideEntity(set, caller, class, app, reg, t.ID, func(string) (rules.Target, *rules.Target, error) {
		return t, nil, nil
	})
}

// Opening is one class of call a change in Home Assistant opened to one
// client: the effect before the change and now, both decided under the
// same rules, and the rules that decide it now.
type Opening struct {
	Client  string       `json:"client"`
	Profile string       `json:"profile"`
	Class   rules.Class  `json:"class"`
	Before  rules.Effect `json:"before"`
	Now     rules.Effect `json:"now"`
	Rules   []string     `json:"rules"`
}

// Opened decides what a change of an entity in Home Assistant opened: for
// every caller and every class that can name the entity, the effect for
// now against the effect for before, both under set. An entity that was
// not there before (before nil) was denied everything; it is an opening
// for every class but read, which a rule such as read-everything grants
// every new entity by design — the owner's decision of 2026-12-02 for
// ADR 0007, step 7. Only a looser effect is an opening — allow is looser
// than ask, ask than deny; a tightening and a change that keeps every
// effect open nothing.
//
// Both sides are decided by DecideClass, so an opening says what the gate
// does now and would have done then; a rule change moves both alike and
// opens nothing by itself.
func Opened(set []rules.Rule, callers []rules.Caller, app string, before *Held, now Held) []Opening {
	var out []Opening
	for _, caller := range callers {
		for _, class := range ClassesOf(now.Target.Domain()) {
			if before == nil && class == rules.Read {
				continue
			}
			n := DecideClass(set, caller, class, app, held{now}, now.Target)
			b := rules.Deny
			if before != nil && slices.Contains(ClassesOf(before.Target.Domain()), class) {
				b = DecideClass(set, caller, class, app, held{*before}, before.Target).Effect
			}
			if looseness(n.Effect) <= looseness(b) {
				continue
			}
			deciding := slices.Clone(n.Deciding)
			if deciding == nil {
				deciding = []string{}
			}
			out = append(out, Opening{
				Client: caller.Client, Profile: caller.Profile, Class: class, Before: b, Now: n.Effect, Rules: deciding,
			})
		}
	}
	return out
}

// looseness orders the effects: deny, then ask, then allow.
func looseness(e rules.Effect) int {
	switch e {
	case rules.Allow:
		return 2
	case rules.Ask:
		return 1
	case rules.Deny:
		return 0
	}
	return 0
}

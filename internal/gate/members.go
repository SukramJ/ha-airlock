// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"context"
	"slices"

	"github.com/SukramJ/ha-airlock/internal/approval"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/resolve"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

const (
	// forwardsTold is what the client is told of an entity that acts on
	// others nobody decided, a group whose members cannot all be read
	// among them. It names no member: the client may not read it.
	forwardsTold = "ha-airlock does not control an entity that acts on further entities it cannot decide"
	hassioTold   = "ha-airlock starts and stops an App only as a system action, never by controlling one of its entities"
)

// reach is what a work session asks of the entities a call names and the
// members of the groups among them (Verdict).
type reach struct{ guarded, shown, restricted bool }

// add adds t, which the rules decide for control with the effect.
func (r *reach) add(set []rules.Rule, t rules.Target, effect rules.Effect) {
	r.guarded = r.guarded || rules.Guarded(t)
	r.shown = r.shown || rules.Asks(set, rules.Control, t)
	r.restricted = r.restricted || effect != rules.Allow
}

// addMembers reads the members of the entity and adds them. A group not
// read whole may hold any entity.
func (r *reach) addMembers(ctx context.Context, reg *resolve.Registries, set []rules.Rule, caller rules.Caller, t rules.Target) error {
	if err := reg.ReadMembers(ctx, []string{t.ID}); err != nil {
		return err
	}
	members, unread := reg.Members(t)
	r.guarded = r.guarded || unread != ""
	decided := decideMembers(set, caller, t, members)
	for i := range decided {
		r.add(set, decided[i].Target, decided[i].Effect)
	}
	return nil
}

// member is an entity a group acts on, with what the rules decide for it
// as part of the group.
type member struct {
	rules.Target
	rules.Decision
}

func decideMembers(set []rules.Rule, caller rules.Caller, group rules.Target, members []rules.Target) []member {
	out := make([]member, 0, len(members))
	for i := range members {
		out = append(out, member{members[i], rules.DecideMember(set, caller, group, members[i])})
	}
	return out
}

// withDecided joins the decision over what a call names with those of the
// members.
func withDecided(named rules.Decision, members []member) rules.Decision {
	for i := range members {
		named = rules.Strictest(named, members[i].Decision)
	}
	return named
}

// controlStop is what stops the control of the entity id, t, whatever the
// rules say: its integration, or what stops a call on one of its members
// (ADR 0058). A stop no approval opens comes before the members that were
// not read, which a run of configuration may put before the owner (ADR
// 0026).
func controlStop(caller rules.Caller, reg Registry, id string, t rules.Target, members []rules.Target, unread string) (Verdict, bool) {
	// An App's switch of the hassio integration starts or stops the App
	// when it is controlled (components/hassio/switch.py:67-82
	// @7cabde12812): that is an action of tier R3, never control, and no
	// entity of the integration is controlled (ADR 0019, decision 11). The
	// own App's stop, which Decide holds before, is the more exact reason.
	if t.Kind == rules.TargetEntity && t.Integration == "hassio" {
		return stop("hassio_entity", id+" belongs to the hassio integration, which starts and stops Apps", hassioTold), true
	}
	for i := range members {
		m := members[i]
		named := id + ": its member " + m.ID
		if v, closed := subjectFloor(caller, rules.Control, named, m); closed {
			return v, true
		}
		own, err := reg.OwnApp(m)
		switch {
		case err != nil:
			return stop("own_app_unknown", "the App's own entities cannot be told apart: "+err.Error(),
				"ha-airlock cannot tell its own entities apart, so it controls and changes none"), true
		case own:
			return stop("own_app", named+" belongs to ha-airlock's own App", "ha-airlock does not control or change its own App"), true
		case m.Integration == "hassio":
			return stop("hassio_entity", named+" belongs to the hassio integration, which starts and stops Apps", hassioTold), true
		}
	}
	for i := range members {
		m := members[i]
		named := id + ": its member " + m.ID
		switch {
		case reg.Forwards(m):
			return stop("forwards", named+" acts on other entities when it is controlled", forwardsTold), true
		case !m.InRegistry:
			return stop("forwards", named+" has no entry in Home Assistant's entity registry, so what it acts on cannot be read", forwardsTold), true
		}
	}
	if unread != "" {
		return stop("forwards", id+" acts on entities that cannot all be read: "+unread, forwardsTold), true
	}
	return Verdict{}, false
}

// nameRefusedMember puts into the refusal, for the record, the member the
// rules refuse where they would let the call go on over targets, what it
// names itself, which they decide with the effect.
func nameRefusedMember(named rules.Effect, v *Verdict) {
	if named == rules.Deny {
		return
	}
	for i := range v.members {
		if v.members[i].Effect == rules.Deny {
			v.Refusal = "its member " + v.members[i].ID + ": " + v.Refusal
			return
		}
	}
}

// shownEntities is what an approval shows of the subjects a call acts on,
// with their names: an App, or an entity and the members of a group, which
// the owner approves for the entities it switches.
func shownEntities(ctx context.Context, core catalog.Core, tool *catalog.Tool, ids []string, members []approval.Entity) []approval.Entity {
	if tool.Subjects.Of == rules.TargetApp {
		return appNames(ctx, core, ids)
	}
	nameEntities(ctx, core, members)
	return append(names(ctx, core, ids), members...)
}

// memberEntities are the members of a group as an approval shows them, each
// with the rules that decided it for control.
func memberEntities(members []member) []approval.Entity {
	out := make([]approval.Entity, 0, len(members))
	for i := range members {
		m := &members[i]
		out = append(out, approval.Entity{ID: m.ID, Rules: m.Deciding, Use: string(rules.Control), Asked: m.Effect == rules.Ask})
	}
	return out
}

// withMembers adds to entities the members of a group that are not there
// for control yet.
func withMembers(entities, members []approval.Entity) []approval.Entity {
	for _, m := range members {
		if !slices.ContainsFunc(entities, func(e approval.Entity) bool { return e.ID == m.ID && e.Use == m.Use }) {
			entities = append(entities, m)
		}
	}
	return entities
}

func idsOf(members []member) []string {
	if len(members) == 0 {
		return nil
	}
	ids := make([]string, 0, len(members))
	for i := range members {
		ids = append(ids, members[i].ID)
	}
	return ids
}

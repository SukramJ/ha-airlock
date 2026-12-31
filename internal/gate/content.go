// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/SukramJ/ha-airlock/internal/approval"
	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/content"
	"github.com/SukramJ/ha-airlock/internal/redact"
	"github.com/SukramJ/ha-airlock/internal/resolve"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// contentCheck returns the check that reads configuration of the kind
// (internal/content), or nil where none is wired. The gate holds the
// mapping, not the tool: a tool cannot choose a weaker check. A script's
// and an automation's return the scenes, scripts and automations they
// call (ADR 0029): a write and the written view follow each
// (decideCalled), a read names the callee as one more entity it reads.
// They, and a scene's, return the sources they select on a media player
// too, which a write and the written view answer from the player's list
// (ADR 0030, ADR 0031); a read does not ask.
func contentCheck(kind catalog.Kind) func(json.RawMessage) (content.Named, *content.Refusal) {
	switch kind {
	case catalog.KindScene:
		return content.Scene
	case catalog.KindScript:
		return content.ScriptCalling
	case catalog.KindAutomation:
		return content.AutomationCalling
	case catalog.KindDashboard:
		return content.DashboardState
	default:
		return nil
	}
}

// viewCheck returns the check that reads what a read of configuration of
// the kind returns: the check of its kind, except for a dashboard, whose
// read returns its configuration in the form a client writes, so that it
// is checked as one (content.DashboardView).
func viewCheck(kind catalog.Kind) func(json.RawMessage) (content.Named, *content.Refusal) {
	if kind == catalog.KindDashboard {
		return content.DashboardView
	}
	return contentCheck(kind)
}

// check is the content check the gate uses for the kind: contentCheck,
// unless a test took it away to reach the fail-closed branch.
func (g *Gate) check(kind catalog.Kind) func(json.RawMessage) (content.Named, *content.Refusal) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.unchecked[kind] {
		return nil
	}
	return contentCheck(kind)
}

// checkView is the check the gate uses for a read of the kind: viewCheck,
// unless a test took the kind's check away.
func (g *Gate) checkView(kind catalog.Kind) func(json.RawMessage) (content.Named, *content.Refusal) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.unchecked[kind] {
		return nil
	}
	return viewCheck(kind)
}

// acting is what a read of configuration of a kind that acts holds of what
// acts: the keys, those of them that are always there, the keys that are
// still shown when what acts is withheld, and the flag a read sets in place
// of what it withholds.
type acting struct {
	keys, required, passive []string
	flag                    string
}

// actingOf returns the keys that act for the kind; a kind that acts and is
// not here has every read withheld whole (fail closed).
func actingOf(kind catalog.Kind) (acting, bool) {
	switch kind {
	case catalog.KindScript:
		return acting{
			keys: []string{"sequence"}, required: []string{"sequence"}, flag: "sequence_withheld",
			passive: []string{"alias", "icon", "description", "mode", "max"},
		}, true
	case catalog.KindAutomation:
		// None is required: an automation of a blueprint has neither
		// triggers nor actions, and content.Automation refuses it for that,
		// so it is withheld like any other it cannot read. What is withheld
		// takes every key but the passive ones with it — the old trigger,
		// condition and action, variables, use_blueprint — so the gate
		// vouches for the answer whatever the view holds.
		return acting{
			keys: []string{"triggers", "conditions", "actions"}, flag: "content_withheld",
			passive: []string{"alias", "description", "mode", "max"},
		}, true
	case catalog.KindDashboard:
		// The configuration is always there, null where Core holds none
		// (content.DashboardState); the panel's fields act on nothing.
		return acting{
			keys: []string{"config"}, required: []string{"config"}, flag: "content_withheld",
			passive: []string{"dashboard"},
		}, true
	default:
		return acting{}, false
	}
}

// entityRefused is what the client is told when an entity of configuration
// that acts stops the write. It is the same whatever the reason, so that a
// refusal does not tell a denied entity from one that does not exist, as a
// filtered read does not (ADR 0007, Deciding a read). The audit record
// keeps the reason.
const entityRefused = "this entity cannot be named by configuration ha-airlock writes: the owner's rules do not allow " +
	"it, Home Assistant does not know it, or it is never named by configuration that acts"

// storedRefused is what the client is told when the refusal lies in what
// the configuration holds already and the call did not give: the client
// may not be allowed to read it, so the place is not named.
const storedRefused = "this configuration is refused: what Home Assistant holds of it already cannot be written by " +
	"ha-airlock; the owner can read why in the audit log"

// given says whether the call's arguments gave the value at place, a path
// content.Refusal and content.Named use: an entity of entities that the
// arguments' entities name, or a top-level key the arguments hold, such as
// a sequence, which the arguments replace whole. What cannot be read is
// not given.
func given(args json.RawMessage, place string) bool {
	var top map[string]json.RawMessage
	if json.Unmarshal(args, &top) != nil {
		return false
	}
	if rest, ok := strings.CutPrefix(place, "entities["); ok {
		quoted, err := strconv.QuotedPrefix(rest)
		if err != nil {
			return false
		}
		id, err := strconv.Unquote(quoted)
		if err != nil {
			return false
		}
		var entities map[string]json.RawMessage
		if json.Unmarshal(top["entities"], &entities) != nil {
			return false
		}
		_, ok := entities[id]
		return ok
	}
	key := topKey(place)
	if unquoted, err := strconv.Unquote(key); err == nil {
		key = unquoted
	}
	_, ok := top[key]
	if key == "alias" && !ok {
		// A script's tools take its alias as name.
		_, ok = top["name"]
	}
	return key != "" && ok
}

// topKey is the top-level key a place lies under, as written in the place:
// bare, or quoted where it is not an identifier.
func topKey(place string) string {
	if end := strings.IndexAny(place, "[."); end >= 0 {
		return place[:end]
	}
	return place
}

// withholdUnreadable passes a read of configuration that acts through the
// check of its kind, as a write is (ADR 0008 step 3 plan, section 4; step 5
// plan, section 4). What acts — a script's sequence, an automation's
// triggers, conditions and actions — is not a list the filter can drop
// items of: where the check refuses the configuration, or one entity it
// names is not one the client may read, every key that acts is left out
// and the result says so under the kind's flag, with the reason for the
// audit record only. The check stops at its first refusal, so it vouches
// for no part it did not reach. A kind without a check withholds them too,
// and a kind whose keys the gate does not know, or a result without the
// keys that are always there, is not shown at all: fail closed. The
// configuration's other fields are passed.
func (g *Gate) withholdUnreadable(ctx context.Context, set []rules.Rule, caller rules.Caller, tool *catalog.Tool,
	result json.RawMessage, entry *audit.Entry,
) (shown json.RawMessage, note string) {
	var top map[string]json.RawMessage
	if err := json.Unmarshal(result, &top); err != nil || top == nil {
		return nil, "the result is not an object"
	}
	reason := ""
	keys, ok := actingOf(tool.Kind)
	if !ok {
		return nil, "the gate does not know which keys of the kind " + string(tool.Kind) + " act"
	}
	for _, key := range keys.required {
		if _, ok := top[key]; !ok {
			// What acts is under a key the gate does not know: fail closed.
			return nil, "the result of a kind that acts holds no " + key
		}
	}
	if check := g.checkView(tool.Kind); check == nil {
		reason = "no content check is wired for the kind " + string(tool.Kind)
	} else if named, refusal := check(result); refusal != nil {
		reason = refusal.Error()
		// The field the refusal lies in goes with what acts: it may hold
		// an entity id or a template.
		if key := topKey(refusal.Place); key != "" {
			delete(top, key)
		}
	} else if entities, place, v, err := g.decideNamed(ctx, g.core, set, caller, readingAll(named)); err != nil {
		reason = "the registries could not be read: " + err.Error()
	} else if v != nil {
		reason = place + ": " + v.Refusal
	} else {
		for i := range entities {
			entry.Rules = union(entry.Rules, entities[i].Rules)
		}
	}
	if reason == "" {
		return result, ""
	}
	for key := range top {
		if !slices.Contains(keys.passive, key) {
			delete(top, key)
		}
	}
	top[keys.flag] = json.RawMessage("true")
	out, err := json.Marshal(top)
	if err != nil {
		return nil, "the result could not be encoded"
	}
	message, _ := redact.String(reason)
	return out, strings.Join(keys.keys, ", ") + " withheld: " + message
}

// readingAll is what a read of configuration does with the entities it
// names: it reads each, whether the configuration acts on it or reads it.
// An entity's place is where the configuration reads it, else where it
// acts on it.
func readingAll(named content.Named) content.Named {
	read := maps.Clone(named.Places.Control)
	if read == nil {
		read = map[string]string{}
	}
	maps.Copy(read, named.Places.Read)
	return content.Named{Read: union(named.Control, named.Read), Places: content.Places{Read: read}}
}

// decideContent decides configuration that acts by its content (ADR 0008,
// Deciding), in the state after the write: the check of its kind reads
// which entities it names, or refuses it; then each entity is decided, for
// control where the configuration acts on it and for read where a
// condition reads it, with Home Assistant's registries as they are now,
// read once through core, the gate's own connection. In this order per
// entity and use: the lock minimum, which holds in a reading position too
// (ADR 0008, Throughout the configuration), an entity Home Assistant does
// not know, and the rules; where they would let the entity in, an entity
// that forwards and one of ha-airlock's own App are stopped (Decide). One
// refusal refuses the write. What allows or asks is absorbed by the
// approval the write needs anyway; the entities come back with the rules
// that decided them, for the owner. Then what the configuration calls is
// read through each call and decided the same way (decideCalled, ADR
// 0029); root is the configuration's entity, empty where it has none yet.
// Last, every source it and its callees select on a media player is
// answered from the player's list as it is now (ADR 0030, decision S6),
// and the options a scene sets on a dropdown helper from the helper's
// own (ADR 0032, T13), different options refusing the write:
// one not listed, or on a player whose list cannot be read, refuses the
// write, whatever the profile, since an automation fires without the
// gate. The write is decided again when its approval is used (planned),
// so a list that changed while it waited is read then. The callees read are
// returned for the approval to be bound to them.
//
// A kind that acts and has no check wired is refused: fail closed.
func (g *Gate) decideContent(ctx context.Context, core catalog.Core, set []rules.Rule, caller rules.Caller, tool *catalog.Tool,
	args, after json.RawMessage, root string, entry *audit.Entry,
) (entities []approval.Entity, callees []catalog.Called, stopped *Outcome) {
	named, refusal := g.checkContent(tool.Kind, after)
	switch {
	case refusal != nil && refusal.decision == "content_unchecked":
		entry.Decision, entry.Result = refusal.decision, "refused: "+refusal.reason
		return nil, nil, &Outcome{Message: "ha-airlock cannot read what this configuration would do, so it writes none"}
	case refusal != nil:
		entry.Decision, entry.Result = refusal.decision, "refused: "+refusal.reason
		if !given(args, refusal.place) {
			return nil, nil, &Outcome{Message: storedRefused}
		}
		return nil, nil, &Outcome{Message: "this configuration is refused: " + refusal.reason}
	}
	entities, place, v, err := g.decideNamed(ctx, core, set, caller, named)
	ask := asked(named)
	if err == nil && v == nil && len(named.Calls) > 0 {
		var more []approval.Entity
		var read *called
		more, read, place, v, err = g.decideCalled(ctx, core, set, caller, root, named.Calls)
		entities = append(entities, more...)
		if read != nil {
			ask, callees = mergeAsked(ask, read.asked), read.facts
		}
	}
	var first *unlisted
	if err == nil && v == nil && len(ask.Sources)+len(ask.Options) > 0 {
		first, err = answerSources(ctx, core, ask)
	}
	switch {
	case err != nil:
		u := unreadable(err)
		u.refused(entry)
		return nil, nil, &Outcome{Message: u.Message}
	case v != nil:
		// Each reason is a verdict built by stop or by the rules, so that
		// the page has a word for every decision.
		shown, _ := redact.String(place)
		entry.Decision, entry.Result = v.Decision, "refused: "+shown+": "+v.Refusal
		if !given(args, place) {
			return nil, nil, &Outcome{Message: storedRefused}
		}
		if v.Decision == "content_refused" {
			return nil, nil, &Outcome{Message: "this configuration is refused: " + shown + ": " + calledRefused}
		}
		return nil, nil, &Outcome{Message: "this configuration is refused: " + shown + ": " + entityRefused}
	case first != nil:
		shown, _ := redact.String(first.place())
		why, _ := redact.String(first.why)
		entry.Decision, entry.Result = "content_refused", "refused: "+shown+": "+why
		switch {
		case !given(args, first.place()):
			return nil, nil, &Outcome{Message: storedRefused}
		case !ownAsked(named, first):
			// The answer is a callee's, which the client may not read.
			return nil, nil, &Outcome{Message: "this configuration is refused: " + shown + ": " + calledSourceRefused}
		case first.options != nil:
			return nil, nil, &Outcome{Message: "this configuration is refused: " + shown + ": " + optionsRefused}
		}
		return nil, nil, &Outcome{Message: "this configuration is refused: " + shown + ": " + sourceRefused}
	}
	for i := range entities {
		entry.Rules = union(entry.Rules, entities[i].Rules)
	}
	return entities, callees, nil
}

// sourceRefused is what the client is told when a source or a sound
// mode the configuration selects stops the write; calledSourceRefused
// when one a callee selects does, which the client may not read (ADR
// 0030, ADR 0034).
const (
	sourceRefused = "the media player does not list this source or sound mode, or its list cannot be read; " +
		"ha-airlock writes only a source or a sound mode the player offers"
	calledSourceRefused = "it calls a scene, a script or an automation that selects a source or a sound mode its media player does not list, " +
		"or sets what an entity's own options refuse; the owner can read which in the audit log"
	// optionsRefused is what the client is told when a scene's options
	// for a dropdown helper stop the write (ADR 0032, T13).
	optionsRefused = "the dropdown helper holds other options, or its options cannot be read; " +
		"ha-airlock writes a scene's options only where they equal the helper's own, which they would replace"
)

// ownAsked says whether the first answer that stops a write is of the
// configuration's own, not of a callee's, which the client may not read.
func ownAsked(named content.Named, first *unlisted) bool {
	if first.options != nil {
		return slices.ContainsFunc(named.Options, func(o content.Options) bool { return o.Place == first.options.Place })
	}
	return slices.Contains(named.Sources, first.source)
}

// contentRefusal is why the check of a kind stops configuration: the
// decision, the place the reason lies in, and the reason, redacted.
type contentRefusal struct {
	decision, place, reason string
}

// checkContent is the first part of deciding configuration that acts by
// its content: the check of its kind reads which entities it names, or
// refuses it. A kind without a check is refused: fail closed. A write and
// the page's listing of what was written both pass it.
func (g *Gate) checkContent(kind catalog.Kind, state json.RawMessage) (content.Named, *contentRefusal) {
	check := g.check(kind)
	if check == nil {
		return content.Named{}, &contentRefusal{decision: "content_unchecked", reason: "no content check is wired for the kind " + string(kind)}
	}
	named, refusal := check(state)
	if refusal != nil {
		message, _ := redact.String(refusal.Error())
		return content.Named{}, &contentRefusal{decision: "content_refused", place: refusal.Place, reason: message}
	}
	return named, nil
}

// decideNamed decides every entity the check of a configuration found, for
// each use: its targets for control, what its conditions read for read.
// It returns the entities with the rules that decided each, or the first
// refusal with the place of its entity, or the error of a registry that
// could not be read. An entity named both ways is decided for both.
func (g *Gate) decideNamed(ctx context.Context, core catalog.Core, set []rules.Rule, caller rules.Caller, named content.Named,
) (entities []approval.Entity, place string, refusal *Verdict, err error) {
	snap, err := resolve.ReadActing(ctx, core, g.app, named.Control, named.Read)
	if err != nil {
		return nil, "", nil, err
	}
	if entities, place, refusal = judgeNamed(snap, set, caller, named); refusal != nil {
		return nil, place, refusal, nil
	}
	nameEntities(ctx, core, entities)
	return entities, "", nil, nil
}

// judgeNamed is the second part of deciding configuration that acts by its
// content: every entity the check named, decided in a snapshot read for
// them, in this order per entity and use: the lock minimum, an entity Home
// Assistant does not know, the rules. A group is decided by its members as
// they are now (ADR 0058); one that holds an entity under the lock minimum
// is under it. It returns the entities, a group's members among them, with
// the rules that decided each, or the first refusal with its place. A write
// and the page's listing of what was written both pass it.
func judgeNamed(snap *resolve.Snapshot, set []rules.Rule, caller rules.Caller, named content.Named,
) (entities []approval.Entity, place string, refusal *Verdict) {
	refuse := func(class rules.Class, id string, v Verdict) ([]approval.Entity, string, *Verdict) {
		places := named.Places.Read
		if class == rules.Control {
			places = named.Places.Control
		}
		return nil, places[id], &v
	}
	for _, use := range []struct {
		class rules.Class
		ids   []string
	}{{rules.Control, named.Control}, {rules.Read, named.Read}} {
		for _, id := range use.ids {
			t, err := snap.Entity(id)
			if err != nil {
				message, _ := redact.String(err.Error())
				return refuse(use.class, id, stop("unresolved", "the entity could not be read: "+message, ""))
			}
			guarded := rules.Guarded(t)
			if use.class == rules.Control {
				held, _ := snap.Members(t)
				guarded = guarded || slices.ContainsFunc(held, rules.Guarded)
			}
			switch {
			case guarded:
				return refuse(use.class, id, stop("lock_minimum", "a lock, an alarm panel, a garage, door or gate cover, a gas valve, a setting or a button of a device that holds one, the switch one is made of, or a text in password mode is never named by configuration that acts", ""))
			case !snap.Exists(id):
				return refuse(use.class, id, stop("unknown_entity", "Home Assistant does not know the entity, so its device class cannot be read", ""))
			}
			v := Decide(set, caller, use.class, rules.TargetEntity, snap, []string{id}, func(string) (rules.Target, *rules.Target, error) {
				return t, nil, nil
			})
			if v.Refusal != "" {
				return refuse(use.class, id, v)
			}
			entities = withMembers(entities, []approval.Entity{{ID: id, Rules: v.Deciding, Use: string(use.class), Asked: v.Effect == rules.Ask}})
			entities = withMembers(entities, memberEntities(v.members))
		}
	}
	return entities, "", nil
}

// nameEntities gives the entities the names Home Assistant shows, for the
// page; one that cannot be read decides nothing.
func nameEntities(ctx context.Context, core catalog.Core, entities []approval.Entity) {
	ids := make([]string, 0, len(entities))
	for i := range entities {
		ids = append(ids, entities[i].ID)
	}
	shown := map[string]string{}
	for _, n := range names(ctx, core, union(ids, nil)) {
		shown[n.ID] = n.Name
	}
	for i := range entities {
		entities[i].Name = shown[entities[i].ID]
	}
}

// union returns the ids of a and b, each once, sorted.
func union(a, b []string) []string {
	if len(a)+len(b) == 0 {
		return nil
	}
	out := slices.Concat(a, b)
	slices.Sort(out)
	return slices.Compact(out)
}

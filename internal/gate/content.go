// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"context"
	"encoding/json"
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
// mapping, not the tool: a tool cannot choose a weaker check.
func contentCheck(kind catalog.Kind) func(json.RawMessage) (content.Named, *content.Refusal) {
	switch kind {
	case catalog.KindScene:
		return content.Scene
	default:
		return nil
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
// arguments' entities name, or a top-level key the arguments hold. What
// cannot be read is not given.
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
	key, _, _ := strings.Cut(place, "[")
	if unquoted, err := strconv.Unquote(key); err == nil {
		key = unquoted
	}
	_, ok := top[key]
	return key != "" && ok
}

// decideContent decides configuration that acts by its content (ADR 0008,
// Deciding), in the state after the write: the check of its kind reads
// which entities it names, or refuses it; then each entity is decided for
// control with Home Assistant's registries as they are now, read once
// through core, the gate's own connection. In this order per entity: the
// lock minimum, an entity Home Assistant does not know, and the rules,
// which also stop an entity that forwards and one of ha-airlock's own App.
// One refusal refuses the write. What allows or asks is absorbed by the
// approval the write needs anyway; the entities come back with the rules
// that decided them, for the owner.
//
// A kind that acts and has no check wired is refused: fail closed.
func (g *Gate) decideContent(ctx context.Context, core catalog.Core, set []rules.Rule, caller rules.Caller, tool *catalog.Tool,
	args, after json.RawMessage, entry *audit.Entry,
) ([]approval.Entity, *Outcome) {
	check := contentCheck(tool.Kind)
	if check == nil {
		entry.Decision, entry.Result = "content_unchecked", "refused: no content check is wired for the kind "+string(tool.Kind)
		return nil, &Outcome{Message: "ha-airlock cannot read what this configuration would do, so it writes none"}
	}
	named, refusal := check(after)
	if refusal != nil {
		message, _ := redact.String(refusal.Error())
		entry.Decision, entry.Result = "content_refused", "refused: "+message
		if !given(args, refusal.Place) {
			return nil, &Outcome{Message: storedRefused}
		}
		return nil, &Outcome{Message: "this configuration is refused: " + message}
	}
	snap, err := resolve.ReadSnapshot(ctx, core, g.app, named.Control)
	if err != nil {
		v := unreadable(err)
		v.refused(entry)
		return nil, &Outcome{Message: v.Message}
	}
	// Each reason is a verdict built by stop or by the rules, so that the
	// page has a word for every decision.
	refuse := func(id string, v Verdict) *Outcome {
		place, _ := redact.String(named.Places[id])
		entry.Decision, entry.Result = v.Decision, "refused: "+place+": "+v.Refusal
		if !given(args, named.Places[id]) {
			return &Outcome{Message: storedRefused}
		}
		return &Outcome{Message: "this configuration is refused: " + place + ": " + entityRefused}
	}
	entities := make([]approval.Entity, 0, len(named.Control))
	var deciding []string
	for _, id := range named.Control {
		t, err := snap.Entity(id)
		if err != nil {
			message, _ := redact.String(err.Error())
			return nil, refuse(id, stop("unresolved", "the entity could not be read: "+message, ""))
		}
		switch {
		case rules.Guarded(t):
			return nil, refuse(id, stop("lock_minimum", "a lock, an alarm panel, or a garage, door or gate cover is never named by configuration that acts", ""))
		case !snap.Exists(id):
			return nil, refuse(id, stop("unknown_entity", "Home Assistant does not know the entity, so its device class cannot be read", ""))
		}
		v := Decide(set, caller, rules.Control, rules.TargetEntity, snap, []string{id}, func(string) (rules.Target, *rules.Target, error) {
			return t, nil, nil
		})
		if v.Refusal != "" {
			return nil, refuse(id, v)
		}
		deciding = union(deciding, v.Deciding)
		entities = append(entities, approval.Entity{ID: id, Rules: v.Deciding})
	}
	entry.Rules = union(entry.Rules, deciding)
	// The names are Home Assistant's, for the page; one that cannot be
	// read decides nothing.
	for i, n := range names(ctx, core, named.Control) {
		entities[i].Name = n.Name
	}
	return entities, nil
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

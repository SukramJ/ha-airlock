// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"

	"github.com/SukramJ/ha-airlock/internal/approval"
	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/redact"
	"github.com/SukramJ/ha-airlock/internal/resolve"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// scenePlatform is the platform of Home Assistant's own scenes, the one
// whose state names the entities it sets
// (components/homeassistant/scene.py:373-382 @7cabde12812).
const scenePlatform = "homeassistant"

// memberShape is an entity id as Core writes one: domain and object id in
// lower case. A member of another shape is not read.
var memberShape = regexp.MustCompile(`^[a-z0-9_]{1,64}\.[a-z0-9_]{1,128}$`)

// runsConfiguration are the domains whose entities act through
// configuration: a control of one is a run of what it holds (ADR 0026).
var runsConfiguration = []string{"automation", "scene", "script"}

// unreadDomains are the domains of a member that acts through
// configuration the gate did not read: a script's or an automation's
// actions, another scene's entities, a group's members.
var unreadDomains = []string{"automation", "group", "scene", "script"}

// readScene reads what a scene sets as Home Assistant runs it, never the
// editor's file, which may differ from what is loaded and holds no scene
// written in YAML (ADR 0026, decision 4): the platform from its registry
// entry, the entities from its state's attribute entity_id. A scene of
// another platform, or a state that does not name its entities as a list
// of entity ids, is read as not whole; an entity Home Assistant holds no
// state of is an error.
func readScene(ctx context.Context, core catalog.Core, id string) (*catalog.ContentFact, error) {
	var entry struct {
		Platform string `json:"platform"`
	}
	if err := core.Call(ctx, "config/entity_registry/get", map[string]string{"entity_id": id}, &entry); err != nil {
		return nil, err
	}
	fact := &catalog.ContentFact{Entity: id, Platform: entry.Platform, Members: []string{}}
	var states []struct {
		EntityID   string                     `json:"entity_id"`
		Attributes map[string]json.RawMessage `json:"attributes"`
	}
	if err := core.Call(ctx, "get_states", nil, &states); err != nil {
		return nil, err
	}
	i := slices.IndexFunc(states, func(s struct {
		EntityID   string                     `json:"entity_id"`
		Attributes map[string]json.RawMessage `json:"attributes"`
	},
	) bool {
		return s.EntityID == id
	})
	if i < 0 {
		return nil, errors.New("no state of it in Home Assistant")
	}
	if entry.Platform != scenePlatform {
		// An integration's own scene, such as one stored in a bridge,
		// states nothing of what it sets.
		fact.Unread = "the scene is provided by the integration " + entry.Platform + ", which does not state what it sets"
		return fact, nil
	}
	members, listed := entityList(states[i].Attributes["entity_id"])
	if !listed {
		fact.Unread = "the scene's state does not name its entities as a list"
		return fact, nil
	}
	for _, m := range members {
		if !memberShape.MatchString(m) {
			fact.Unread = "the scene names an entity that is not of the form domain.object_id"
			return fact, nil
		}
	}
	slices.Sort(members)
	fact.Members = slices.Compact(members)
	for _, m := range fact.Members {
		if domain, _, _ := strings.Cut(m, "."); slices.Contains(unreadDomains, domain) {
			fact.Unread = "the scene sets " + m + ", an entity of the domain " + domain + ", which acts on what the gate does not read"
			break
		}
	}
	return fact, nil
}

// memberRefused is what the client is told when an entity a scene sets
// stops the run. It does not name the entity: the client may not be
// allowed to read it. The audit record names it and the reason.
const memberRefused = "this scene is not activated: it sets an entity that the owner's rules do not let ha-airlock " +
	"control, or that ha-airlock never controls; the owner can read which in the audit log"

// decideRun decides the run of configuration by its content, after the
// rules allowed or asked for its entity (ADR 0026, decisions 1 to 3).
// Each entity the content names is decided for control as if it were
// controlled itself, in a snapshot of Home Assistant's registries read for
// them now, as the content of a write is (judgeNamed): one the rules deny
// or do not match refuses the run, and so does one Home Assistant does not
// know or ha-airlock never controls, such as an entity of its own App. Where an
// entity is under the lock minimum the rules raise an allow to ask
// (rules.Guarded), and a client of the remote profile is refused it
// (subjectFloor). Content the gate cannot read whole — the content
// itself, or an entity that forwards to others or that the entity
// registry does not hold — never runs without the owner's approval and is
// refused to the remote profile; the reason for an entity is noted in the
// content's Unread, so that the sentence and the binding say it. It returns the entities with the rules
// that decided each and whether the run waits for an approval, or the
// verdict that refuses it.
func (g *Gate) decideRun(ctx context.Context, core catalog.Core, set []rules.Rule, caller rules.Caller, content *catalog.ContentFact,
) (members []approval.Entity, ask bool, refused *Verdict) {
	unread := content.Unread
	if unread != "" && caller.Profile != rules.ProfileLocal {
		v := remoteUnread(unread)
		return nil, false, &v
	}
	if len(content.Members) == 0 {
		return nil, unread != "", nil
	}
	snap, err := resolve.ReadSnapshot(ctx, core, g.app, content.Members)
	if err != nil {
		v := unreadable(err)
		return nil, false, &v
	}
	for _, id := range content.Members {
		t, err := snap.Entity(id)
		if err != nil {
			message, _ := redact.String(err.Error())
			r := stop("unresolved", "the scene sets "+id+", which could not be read: "+message, memberRefused)
			return nil, false, &r
		}
		if !snap.Exists(id) {
			r := stop("unknown_entity", "the scene sets "+id+", which Home Assistant does not know", memberRefused)
			return nil, false, &r
		}
		v := Decide(set, caller, rules.Control, rules.TargetEntity, snap, []string{id}, func(string) (rules.Target, *rules.Target, error) {
			return t, nil, nil
		})
		switch {
		case v.Decision == "forwards" || v.Decision == "unregistered":
			// Held back only where the rules let the entity in: what it
			// acts on in turn is not read. Decide tells the first stop
			// it holds, and forwarding is held before the own App: an
			// entity of the own App is refused, never asked for.
			if own, err := snap.OwnApp(t); err != nil || own {
				r := stop("own_app", "the scene sets "+id+", which belongs to ha-airlock's own App or cannot be told apart from it", memberRefused)
				return nil, false, &r
			}
			if unread == "" {
				unread = id + ": " + v.Refusal
				content.Unread = unread
			}
			if caller.Profile != rules.ProfileLocal {
				r := remoteUnread(unread)
				return nil, false, &r
			}
		case v.Refusal != "":
			shown, _ := redact.String(id + ": " + v.Refusal)
			r := Verdict{Effect: rules.Deny, Decision: v.Decision, Deciding: v.Deciding, NoMatch: v.NoMatch, Refusal: "the scene sets " + shown, Message: memberRefused}
			return nil, false, &r
		case v.Effect == rules.Ask:
			ask = true
		}
		members = append(members, approval.Entity{ID: id, Rules: v.Deciding, Use: string(rules.Control)})
	}
	nameEntities(ctx, core, members)
	return members, ask || unread != "", nil
}

// remoteUnread refuses a client of the remote profile a run whose content
// the gate could not read whole: no approval on the page could tell the
// owner what it does (ADR 0026, decision 2; ADR 0023).
func remoteUnread(why string) Verdict {
	shown, _ := redact.String(why)
	return stop("remote_profile", "what the run does cannot be read whole: "+shown,
		"ha-airlock cannot read everything this would do, and a client of the remote profile is not given what cannot be read")
}

// runUnchecked refuses the control of an entity that runs configuration by
// a tool that does not read the content: fail closed, whatever the
// catalogue declares (ADR 0026).
func runUnchecked(tool *catalog.Tool, named []string, entry *audit.Entry) (*Outcome, bool) {
	if tool.Class != rules.Control || tool.Reads == catalog.RunContent {
		return nil, false
	}
	for _, id := range named {
		if domain, _, _ := strings.Cut(id, "."); slices.Contains(runsConfiguration, domain) {
			entry.Decision, entry.Rules, entry.Result = "content_unchecked", nil, "refused: "+tool.Name+" runs "+id+" without reading what it does"
			return &Outcome{Message: "ha-airlock cannot read what this would do, so it does not run it"}, true
		}
	}
	return nil, false
}

// runContent decides a run by what it sets as well, where the tool read
// its content (ADR 0026): one entity refused refuses it, and what waits
// or cannot be read whole raises the verdict to an approval, which the
// owner is shown the entities for, and told where not all is read. A tool
// that read no content is left as it was decided.
func (g *Gate) runContent(ctx context.Context, core catalog.Core, set []rules.Rule, caller rules.Caller, facts catalog.Facts,
	verdict *Verdict, entry *audit.Entry,
) ([]approval.Entity, *Outcome) {
	if facts.Content == nil {
		return nil, nil
	}
	members, ask, refused := g.decideRun(ctx, core, set, caller, facts.Content)
	if refused != nil {
		// The refusal is the run's verdict: a forecast shows it, not the
		// scene's own effect.
		*verdict = *refused
		entry.Facts, _ = redact.String(facts.Binding())
		entry.Decision, entry.Rules, entry.Result = refused.Decision, union(entry.Rules, refused.Deciding), "refused: "+refused.Refusal
		return nil, &Outcome{Message: refused.Message}
	}
	for i := range members {
		entry.Rules = union(entry.Rules, members[i].Rules)
	}
	if ask && verdict.Effect != rules.Ask {
		verdict.Effect, verdict.Raised, verdict.Decision = rules.Ask, true, string(rules.Ask)
		entry.Decision = verdict.Decision
	}
	return members, nil
}

// entityList reads a state's attribute as a list of text; false where it
// is absent, null or anything else, which is read as not naming entities.
func entityList(raw json.RawMessage) ([]string, bool) {
	var members []string
	if json.Unmarshal(raw, &members) != nil || members == nil {
		return nil, false
	}
	return members, true
}

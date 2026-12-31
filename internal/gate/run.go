// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/SukramJ/ha-airlock/internal/approval"
	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/content"
	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/phrase"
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

// RunsConfiguration says whether a control of an entity of domain is a
// run of the configuration it holds, decided at the call by what that
// does as well (ADR 0026): the page says so where it shows the rules'
// decision alone.
func RunsConfiguration(domain string) bool {
	return slices.Contains(runsConfiguration, domain)
}

// unreadDomains are the domains of a member that acts through
// configuration the gate did not read: a script's or an automation's
// actions, another scene's entities, a group's members.
var unreadDomains = []string{"automation", "group", "scene", "script"}

// readScene reads what a scene sets as Home Assistant runs it (ADR 0026,
// decision 4): the platform from its registry entry, the entities from its
// state's attribute entity_id. A scene of another platform, or a state
// that does not name its entities as a list of entity ids, is read as not
// whole; an entity Home Assistant holds no state of is an error. Where a
// member is one its entry decides, the entries are read too
// (readSceneEntries; ADR 0031, ADR 0032). The attribute is a state's,
// which an administrator or the owner's customize can write, so it is
// compared with the names in the scene editor's file wherever there is one.
func readScene(ctx context.Context, core catalog.Core, id string) (*catalog.ContentFact, error) {
	var entry struct {
		Platform string `json:"platform"`
		UniqueID string `json:"unique_id"`
	}
	if err := core.Call(ctx, "config/entity_registry/get", map[string]string{"entity_id": id}, &entry); err != nil {
		return nil, err
	}
	fact := &catalog.ContentFact{Entity: id, Platform: entry.Platform, Members: []string{}, Reads: []string{}}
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
			return fact, nil
		}
	}
	// Where every member reaches only the tools' services, whatever its
	// entry holds (ADR 0032, T19), the file is asked for its names alone.
	first, unread := "", &fact.Unread
	if i := slices.IndexFunc(fact.Members, content.SceneEntryDecides); i >= 0 {
		first = fact.Members[i]
	} else if i := slices.IndexFunc(fact.Members, content.SceneEntryShown); i >= 0 {
		// The state it sets is for the owner to see, not for the rules: it
		// is missed only where the owner is asked (runContent).
		first, unread = fact.Members[i], &fact.Unshown
	}
	return fact, readSceneEntries(ctx, core, fact, entry.UniqueID, first, unread)
}

// readSceneEntries reads what a scene sets on its members, for a scene
// with a member whose entry decides it (first, content.SceneEntryDecides;
// ADR 0031, ADR 0032). Core's scene state names its entities only
// (components/homeassistant/scene.py:375-382 @4bd327bcfb7), and no command
// answers the loaded states, so the entries are read from the scene
// editor's file under the registry's unique id, which is the scene's id
// there (GET /api/config/scene/config/{key}, components/config/
// scene.py:42-51, components/config/view.py:90-101). The file is checked
// as a write is (content.Scene): a state or an attribute Core reproduces
// through a service no tool calls makes the run not read whole; a source,
// a helper's options and a select entity's state are answered from the
// entity's list (answerRun). The file is what runs only while it names
// the entities the state names; where it does not, or holds no such id
// (404: a scene in an included file, or a reload pending), the run is not
// read whole. A hand edit of the entries alone, not reloaded, is not
// seen: Core exposes the loaded states nowhere. The hash of the whole
// entities binds an approval to them (ADR 0032, T20).
//
// first is empty where no member's entry decides: then only the names of
// the file are compared, and a scene the file does not hold is taken by
// its state, since nothing else names its entities. A read that fails
// otherwise refuses the run, as every other read of a decision does. unread
// is where it is noted why the entries could not be read; names that
// differ are always the run's not being read whole.
func readSceneEntries(ctx context.Context, core catalog.Core, fact *catalog.ContentFact, key, first string, unread *string) error {
	if key == "" && first == "" {
		return nil
	}
	if key == "" {
		*unread = "the scene sets " + first + ", which its entry decides, and has no id under which its entries could be read"
		return nil
	}
	var stored json.RawMessage
	err := core.Do(ctx, http.MethodGet, catalog.ScenePath, key, nil, &stored)
	var status *hacore.StatusError
	switch {
	case errors.As(err, &status) && status.Status == http.StatusNotFound && first == "":
		return nil
	case errors.As(err, &status) && status.Status == http.StatusNotFound:
		*unread = "the scene sets " + first + ", which its entry decides, and the scene editor holds no configuration of it to read the entries from"
		return nil
	case err != nil:
		return fmt.Errorf("read the scene's configuration: %w", err)
	}
	if first == "" && slices.Equal(sceneNames(stored), fact.Members) {
		return nil
	}
	// The entries are hashed before the check, as a script's
	// configuration is: an approval of a scene not read whole holds for
	// those entries only.
	hash, err := entriesHash(stored)
	if err != nil {
		return err
	}
	fact.Hash = hash
	if !slices.Equal(sceneNames(stored), fact.Members) && (first == "" || unread == &fact.Unshown) {
		fact.Unread = otherEntities
		return nil
	}
	named, refusal := content.Scene(stored)
	if refusal != nil {
		message, _ := redact.String(refusal.Error())
		*unread = "the scene cannot be read whole: " + message
		return nil
	}
	if !slices.Equal(named.Control, fact.Members) {
		fact.Unread = otherEntities
		return nil
	}
	fact.Sources = unanswered(named.Sources)
	fact.Entries = unansweredEntries(named)
	for _, s := range named.States {
		fact.Sets = append(fact.Sets, catalog.SetState{Entity: s.Entity, To: phrase.Target{State: s.State, Position: s.Position, Tilt: s.Tilt}})
	}
	return nil
}

// otherEntities is why a scene is not read whole where its state and its
// file differ.
const otherEntities = "the scene editor's configuration of the scene names other entities than Home Assistant has loaded"

// sceneNames are the entities a scene file names, in lower case as Core
// loads them (components/homeassistant/scene.py:44-49,
// helpers/config_validation.py:341-345 @357c709e39a), sorted; nil
// where it is no object of entities.
func sceneNames(stored json.RawMessage) []string {
	var file struct {
		Entities map[string]json.RawMessage `json:"entities"`
	}
	if json.Unmarshal(stored, &file) != nil || file.Entities == nil {
		return nil
	}
	names := make([]string, 0, len(file.Entities))
	for id := range file.Entities {
		names = append(names, strings.ToLower(id))
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// entriesHash is the SHA-256 of a scene file's entities; of the whole
// file where it is not an object of entities, which the check then
// refuses.
func entriesHash(stored json.RawMessage) (string, error) {
	raw := []byte(stored)
	var file struct {
		Entities map[string]json.RawMessage `json:"entities"`
	}
	if json.Unmarshal(stored, &file) == nil && file.Entities != nil {
		// encoding/json writes a map's keys sorted, and compacts each
		// entry: the hash depends on neither the file's order nor its
		// spacing.
		var err error
		if raw, err = json.Marshal(file.Entities); err != nil {
			return "", fmt.Errorf("hash the scene's entities: %w", err)
		}
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

// readRun reads what a script or an automation does as Home Assistant
// runs it (ADR 0026, decision 4): its platform from its registry entry and
// its configuration from script/config or automation/config, which answer
// an administrator with {"config": raw_config} of the running entity
// (components/script/__init__.py:192-215,
// components/automation/__init__.py:212-233 @7cabde12812). raw_config is
// a copy taken before Core's schema runs (components/script/config.py:122,
// components/automation/config.py:123), and of a blueprint the
// substituted configuration (components/automation/config.py:229-231);
// the editor's file is not read. The configuration's hash binds an
// approval to it. What the content check refuses, a configuration of
// another platform among them, is read as not whole, with the reason. A
// scene, a script or an automation it calls is read through the call
// (follow, ADR 0029): what each does is the run's, and each callee binds
// the approval.
func readRun(ctx context.Context, core catalog.Core, id string) (*catalog.ContentFact, error) {
	fact, calls, named, err := readOwnRun(ctx, core, id)
	if err != nil {
		return nil, err
	}
	if fact.Unread != "" {
		fact.Never, err = newBehind(core).never(ctx, named, 1)
		return fact, err
	}
	if len(calls) == 0 || fact.Never != "" {
		return fact, nil
	}
	c, err := follow(ctx, core, id, calls)
	if err != nil {
		return nil, err
	}
	c.merge(fact)
	return fact, nil
}

// readOwnRun is readRun without following the calls: it returns them, or,
// where the configuration is not read whole, what it names in call position
// (content.CalleesIn).
func readOwnRun(ctx context.Context, core catalog.Core, id string) (fact *catalog.ContentFact, calls []content.Call, named []content.Callee, err error) {
	domain, _, _ := strings.Cut(id, ".")
	if domain != "script" && domain != "automation" {
		return nil, nil, nil, errors.New("not a script or an automation")
	}
	var entry struct {
		Platform string `json:"platform"`
	}
	if err := core.Call(ctx, "config/entity_registry/get", map[string]string{"entity_id": id}, &entry); err != nil {
		return nil, nil, nil, err
	}
	config, err := runConfig(ctx, core, id)
	if err != nil {
		return nil, nil, nil, err
	}
	sum := sha256.Sum256(config)
	fact = &catalog.ContentFact{Entity: id, Platform: entry.Platform, Members: []string{}, Reads: []string{}, Hash: hex.EncodeToString(sum[:])}
	if place, service := content.NeverIn(config); service != "" {
		fact.Never = place + ": " + service
		return fact, nil, nil, nil
	}
	if entry.Platform != domain {
		// The editor finds the domain's entities by the platform of that
		// name (components/config/script.py:27-29,
		// components/config/automation.py:31-33): another is not read.
		fact.Unread = "the " + domain + " is provided by the integration " + entry.Platform + ", whose configuration the gate does not read"
		return fact, nil, content.CalleesIn(config), nil
	}
	// The running variants read a lock's or a panel's code, which a write
	// and a read refuse (ADR 0027, decision 4): what is read here is shown
	// to no one, only the entities it names.
	// The calling variants return a call of a scene, a script or an
	// automation, which the caller follows (ADR 0029), and the sources it
	// selects, which decideRun answers (ADR 0030).
	check := content.RunningScriptCalling
	if domain == "automation" {
		check = content.RunningAutomationCalling
	}
	read, refusal := check(config)
	if refusal != nil {
		message, _ := redact.String(refusal.Error())
		fact.Unread = "the " + domain + " cannot be read whole: " + message
		return fact, nil, content.CalleesIn(config), nil
	}
	if read.Control != nil {
		fact.Members = read.Control
	}
	if read.Read != nil {
		fact.Reads = read.Read
	}
	fact.Sources = unanswered(read.Sources)
	return fact, read.Calls, nil, nil
}

// entryOptions is the kind of an EntryAnswer: a dropdown helper's list.
const entryOptions = "options"

// unansweredEntries are the options of asked as a fact holds them before
// the gate answers them: none holds; nil where there are none.
func unansweredEntries(asked content.Named) []catalog.EntryAnswer {
	if len(asked.Options) == 0 {
		return nil
	}
	out := make([]catalog.EntryAnswer, 0, len(asked.Options))
	for _, o := range asked.Options {
		out = append(out, catalog.EntryAnswer{Entity: o.Entity, Of: entryOptions, Value: o.Options})
	}
	return out
}

// factAsked is what fact asks of Home Assistant's lists, as content: its
// sources and options, without places.
func factAsked(fact *catalog.ContentFact) content.Named {
	var out content.Named
	for _, s := range fact.Sources {
		out.Sources = append(out.Sources, content.Source{Entity: s.Entity, Of: s.Of, Source: s.Source})
	}
	for _, e := range fact.Entries {
		out.Options = append(out.Options, entryAsked(e)...)
	}
	return out
}

// unanswered are sources as a fact holds them before the gate answers
// them: none listed; nil where there are none.
func unanswered(sources []content.Source) []catalog.SourceAnswer {
	if len(sources) == 0 {
		return nil
	}
	out := make([]catalog.SourceAnswer, 0, len(sources))
	for _, s := range sources {
		out = append(out, catalog.SourceAnswer{Entity: s.Entity, Of: s.Of, Source: s.Source})
	}
	return out
}

// memberRefused is what the client is told when an entity a scene sets
// stops the run, runRefused when an entity a script or an automation acts
// on or reads does. Neither names the entity: the client may not be
// allowed to read it. The audit record names it and the reason.
const (
	memberRefused = "this scene is not activated: it sets an entity that the owner's rules do not let ha-airlock " +
		"control, or that ha-airlock never controls; the owner can read which in the audit log"
	runRefused = "this is not run: it acts on or reads an entity that the owner's rules do not let ha-airlock " +
		"control or read, or that ha-airlock never controls; the owner can read which in the audit log"
)

// runWords are how a refusal names what the run does with an entity, and
// what the client is told, by the run's domain and the entity's use.
func runWords(fact *catalog.ContentFact, use rules.Class) (does, told string) {
	domain, _, _ := strings.Cut(fact.Entity, ".")
	switch {
	case domain == "scene":
		return "the scene sets ", memberRefused
	case use == rules.Read:
		return "the " + domain + " reads ", runRefused
	}
	return "the " + domain + " acts on ", runRefused
}

// decideRun decides the run of configuration by its content, after the
// rules allowed or asked for its entity (ADR 0026, decisions 1 to 3).
// Each entity the content names is decided for control as if it were
// controlled itself, in a snapshot of Home Assistant's registries read for
// them now, as the content of a write is (judgeNamed): one the rules deny
// or do not match refuses the run, and so does one Home Assistant does not
// know or ha-airlock never controls, such as an entity of its own App. Where an
// entity is under the lock minimum the rules raise an allow to ask
// (rules.Guarded), and a client of the remote profile is refused it
// (subjectFloor). A group is decided by its members as well, which are
// noted in the content's Groups, so that the approval is bound to them (ADR
// 0058). Content the gate cannot read whole — the content
// itself, or an entity that forwards to others or that the entity
// registry does not hold — never runs without the owner's approval and is
// refused to the remote profile; the reason for an entity is noted in the
// content's Unread, so that the sentence and the binding say it. Then
// each source the run selects on a player the rules let in is answered
// from the player's list (ADR 0030, answerRun): one the player does not
// list, or whose list cannot be read, waits for the owner, who is shown
// the player marked, and is refused to the remote profile. It returns the entities with the rules
// that decided each and whether the run waits for an approval, or the
// verdict that refuses it.
func (g *Gate) decideRun(ctx context.Context, core catalog.Core, set []rules.Rule, caller rules.Caller, fact *catalog.ContentFact,
) (members []approval.Entity, ask bool, refused *Verdict) {
	if fact.Never != "" {
		// Before the profile and the rules: no approval opens it.
		shown, _ := redact.String(fact.Never)
		r := stop("never_service", "the "+strings.SplitN(fact.Entity, ".", 2)[0]+" calls a service ha-airlock never calls: "+shown,
			"this is not run: it calls a service that ha-airlock never calls, whatever the owner's rules say")
		return nil, false, &r
	}
	unread := fact.Unread
	if unread != "" && caller.Profile != rules.ProfileLocal {
		v := remoteUnread(unread)
		return nil, false, &v
	}
	if len(fact.Members)+len(fact.Reads) == 0 {
		return nil, unread != "", nil
	}
	snap, err := resolve.ReadActing(ctx, core, g.app, fact.Members, fact.Reads)
	if err != nil {
		v := unreadable(err)
		return nil, false, &v
	}
	// clean are the entities acted on that the rules let in and that
	// neither forward nor lack a registry entry: only their lists are read.
	clean := map[string]bool{}
	for _, use := range []struct {
		class rules.Class
		ids   []string
	}{{rules.Control, fact.Members}, {rules.Read, fact.Reads}} {
		does, told := runWords(fact, use.class)
		for _, id := range use.ids {
			t, err := snap.Entity(id)
			if err != nil {
				message, _ := redact.String(err.Error())
				r := stop("unresolved", does+id+", which could not be read: "+message, told)
				return nil, false, &r
			}
			if !snap.Exists(id) {
				r := stop("unknown_entity", does+id+", which Home Assistant does not know", told)
				return nil, false, &r
			}
			v := Decide(set, caller, use.class, rules.TargetEntity, snap, []string{id}, func(string) (rules.Target, *rules.Target, error) {
				return t, nil, nil
			})
			switch {
			case v.Decision == "forwards" || v.Decision == "unregistered":
				// Held back only where the rules let the entity in: what it
				// acts on in turn is not read. Decide tells the first stop
				// it holds, and forwarding is held before the own App: an
				// entity of the own App is refused, never asked for. Both
				// are stops of control only.
				if own, err := snap.OwnApp(t); err != nil || own {
					r := stop("own_app", does+id+", which belongs to ha-airlock's own App or cannot be told apart from it", told)
					return nil, false, &r
				}
				if unread == "" {
					unread = id + ": " + v.Refusal
					fact.Unread = unread
				}
				if caller.Profile != rules.ProfileLocal {
					r := remoteUnread(unread)
					return nil, false, &r
				}
			case v.Refusal != "":
				shown, _ := redact.String(id + ": " + v.Refusal)
				r := Verdict{Effect: rules.Deny, Decision: v.Decision, Deciding: v.Deciding, NoMatch: v.NoMatch, Refusal: does + shown, Message: told}
				return nil, false, &r
			case v.Effect == rules.Ask:
				ask = true
			}
			if use.class == rules.Control && v.Decision != "forwards" && v.Decision != "unregistered" {
				clean[id] = true
			}
			members = withMembers(members, []approval.Entity{{ID: id, Rules: v.Deciding, Use: string(use.class)}})
			if len(v.members) > 0 {
				if fact.Groups == nil {
					fact.Groups = map[string][]string{}
				}
				fact.Groups[id] = idsOf(v.members)
				members = withMembers(members, memberEntities(v.members))
			}
		}
	}
	showSets(fact, members)
	unlisted, refused := sourcesOfRun(ctx, core, caller, fact, clean, unread != "", members)
	if refused != nil {
		return nil, false, refused
	}
	nameEntities(ctx, core, members)
	return members, ask || unlisted || unread != "", nil
}

// showSets gives each entity a scene sets to a state the owner is shown that
// state (ADR 0026, decision 5).
func showSets(fact *catalog.ContentFact, members []approval.Entity) {
	for _, s := range fact.Sets {
		for i := range members {
			if members[i].ID == s.Entity && members[i].Use == string(rules.Control) {
				members[i].Sets = append(members[i].Sets, s.To)
			}
		}
	}
}

// sourcesOfRun answers the run's sources (answerRun) and says whether one
// is not listed: then the players are marked among members for the owner,
// and a client of the remote profile is refused the run. A read Home
// Assistant did not answer refuses it as unreadable.
func sourcesOfRun(ctx context.Context, core catalog.Core, caller rules.Caller, fact *catalog.ContentFact, clean map[string]bool,
	unread bool, members []approval.Entity,
) (unlisted bool, refused *Verdict) {
	why, err := answerRun(ctx, core, fact, clean, unread)
	switch {
	case err != nil:
		v := unreadable(err)
		return false, &v
	case why == "":
		return false, nil
	case caller.Profile != rules.ProfileLocal:
		v := remoteUnread(why)
		return false, &v
	}
	for i := range members {
		if members[i].Use == string(rules.Control) && (sourceUnlisted(fact.Sources, members[i].ID) || entryUnheld(fact.Entries, members[i].ID)) {
			members[i].Unlisted = true
		}
	}
	return true, nil
}

// answerRun answers the sources a run selects (ADR 0030, decisions S3 and
// S4), in fact.Sources, and the options its scenes set on a dropdown
// helper (ADR 0032, T13), in fact.Entries: each on an entity in clean
// from one read of the lists of those entities alone, after the rules
// decided every entity. One on an entity not in clean is not asked about:
// the entity forwards or has no registry entry, so the run is not read
// whole already (unread). It returns why the first source is not listed,
// the first options differ, the first select state is listed, or the
// entity's list cannot be read, empty where every answer holds; one on an
// entity that was not decided while the run is read whole does not hold
// either, fail closed. An error is a read Home Assistant did not answer.
func answerRun(ctx context.Context, core catalog.Core, fact *catalog.ContentFact, clean map[string]bool, unread bool) (string, error) {
	if len(fact.Sources)+len(fact.Entries) == 0 {
		return "", nil
	}
	var ask content.Named
	for _, s := range fact.Sources {
		if clean[s.Entity] {
			ask.Sources = append(ask.Sources, content.Source{Entity: s.Entity, Of: s.Of, Source: s.Source})
		}
	}
	for _, e := range fact.Entries {
		if clean[e.Entity] {
			ask = mergeAsked(ask, content.Named{Options: entryAsked(e)})
		}
	}
	lists, err := readSourceLists(ctx, core, listed(ask))
	if err != nil {
		return "", err
	}
	why := ""
	for i := range fact.Sources {
		s := &fact.Sources[i]
		if !clean[s.Entity] {
			if !unread && why == "" {
				what := "a source"
				if s.Of == content.SoundMode {
					what = "a sound mode"
				}
				why = s.Entity + " selects " + what + " but was not decided as a player the run acts on"
			}
			continue
		}
		answers, first := lists.answer([]content.Source{{Entity: s.Entity, Of: s.Of, Source: s.Source}})
		s.Listed = answers[0].Listed
		if first != nil && why == "" {
			why = first.why
		}
	}
	for i := range fact.Entries {
		e := &fact.Entries[i]
		if !clean[e.Entity] {
			if !unread && why == "" {
				why = e.Entity + " is answered from its options but was not decided as an entity the run acts on"
			}
			continue
		}
		first := lists.answerOptions(entryAsked(*e))
		e.Holds = first == nil
		if first != nil && why == "" {
			why = first.why
		}
	}
	return why, nil
}

// entryAsked is an entry of a fact as content asks it: the options,
// without a place.
func entryAsked(e catalog.EntryAnswer) []content.Options {
	return []content.Options{{Entity: e.Entity, Options: e.Value}}
}

// entryUnheld says whether the entity has an entry among entries whose
// answer does not hold.
func entryUnheld(entries []catalog.EntryAnswer, entity string) bool {
	return slices.ContainsFunc(entries, func(e catalog.EntryAnswer) bool { return e.Entity == entity && !e.Holds })
}

// sourceUnlisted says whether the player has a source among sources that
// is not listed.
func sourceUnlisted(sources []catalog.SourceAnswer, player string) bool {
	return slices.ContainsFunc(sources, func(s catalog.SourceAnswer) bool { return s.Entity == player && !s.Listed })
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
	if fact := facts.Content; refused == nil && fact.Unread == "" && fact.Unshown != "" && (ask || verdict.Effect == rules.Ask) {
		// The owner is asked and could not be shown what a lock or a cover
		// is set to: the run is not read whole.
		fact.Unread, ask = fact.Unshown, true
		if caller.Profile != rules.ProfileLocal {
			v := remoteUnread(fact.Unread)
			refused = &v
		}
	}
	if refused != nil {
		// The refusal is the run's verdict: a forecast shows it, not the
		// scene's own effect.
		*verdict = *refused
		entry.Facts, _ = redact.String(facts.Binding())
		entry.Decision, entry.Rules, entry.Result = refused.Decision, union(entry.Rules, refused.Deciding), "refused: "+refused.Refusal
		return nil, &Outcome{Message: refused.Message}
	}
	// The content's answers, its sources' among them (ADR 0030), were read
	// by decideRun: the record keeps the binding as it binds.
	entry.Facts, _ = redact.String(facts.Binding())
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

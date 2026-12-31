// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/SukramJ/ha-airlock/internal/approval"
	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/changes"
	"github.com/SukramJ/ha-airlock/internal/content"
	"github.com/SukramJ/ha-airlock/internal/redact"
	"github.com/SukramJ/ha-airlock/internal/resolve"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// WrittenState is what the rules of today make of configuration ha-airlock
// wrote that acts. There are three outcomes, never two: what could not be
// decided is never shown as allowed.
type WrittenState string

const (
	// WrittenAllowed says a repeated write of the present state would pass up
	// to the approval.
	WrittenAllowed WrittenState = "allowed"
	// WrittenFlagged says a repeated write would be refused.
	WrittenFlagged WrittenState = "flagged"
	// WrittenUndecided says it could not be decided.
	WrittenUndecided WrittenState = "undecided"
)

// ErrClientUnknown is what a Written caller's lookup answers for a client
// that has no approved grant: what it wrote is flagged, because no rule of
// today allows it anything.
var ErrClientUnknown = errors.New("the client has no approved grant")

// errWrittenLate is the reason of an item the card did not ask Home
// Assistant about, because Home Assistant had not answered in time for an
// item before it.
var errWrittenLate = errors.New("home assistant did not answer in time; not read")

// Written is one object of a kind that acts that ha-airlock wrote and that
// still stands, with what a repeated write of its present state would meet
// (ADR 0008, The page).
type Written struct {
	Kind, Object, Key string
	// Change is the standing change: the newest of the object that was
	// made and not undone. Time, Client and Tool are its.
	Change string
	Time   time.Time
	Client string
	Tool   string
	State  WrittenState
	// Decision is the audit record's word for why it is flagged or
	// undecided; Place where in the configuration, empty where the object
	// itself is refused; Reason the refusal, redacted; Rules the rules
	// that decided.
	Decision, Place, Reason string
	Rules                   []string
	// Entities are, for an allowed item, what it names, each with its use
	// and the rules that allowed it.
	Entities []approval.Entity
	// Present is what Home Assistant holds now, Held what the standing
	// change left. ChangedSince says they differ: an undo would be refused.
	Present, Held json.RawMessage
	ChangedSince  bool
	// Creation says the standing change created the object: its undo
	// deletes it. UndoEmpties says its undo leaves an empty configuration
	// where there was none (catalog.UndoEmpties).
	Creation, UndoEmpties bool
	// keyLost says no entity of Home Assistant holds the object's editor
	// key: Object is then only the id the change recorded, which may be
	// another object's now.
	keyLost bool
}

// Written lists every object of a kind that acts that ha-airlock wrote and
// that still stands, each decided as a repeated write of its present state
// would be up to the approval, under set and for the client that wrote it
// (callerOf). The object's own decision comes first, then its content, by
// the functions a write passes. The present state is read by the undo's
// reader, the tool's Revert, so that "flagged" and "can be undone" speak of
// the same state. Home Assistant is reached only through a Core that passes
// reading commands, and the registries are read once for every item.
// Nothing is audited, no approval is asked for, nothing counts against a
// client's allowance, and the kill switch is neither obeyed nor reported:
// the listing is a view. An object Home Assistant no longer holds is left
// out. Flagged items come first, then undecided and allowed, each newest
// first.
func (g *Gate) Written(ctx context.Context, set []rules.Rule, callerOf func(client string) (rules.Caller, error)) []Written {
	read := g.readWritten(ctx, callerOf)
	if read == nil {
		return nil
	}
	items := read.judge(g, set)
	for i := range items {
		if items[i].State == WrittenAllowed {
			nameEntities(ctx, read.core, items[i].Entities)
		}
	}
	return items
}

// WrittenChange is an item whose decision a draft set changes: the item as
// the draft decides it, and the state the set in force gives it.
type WrittenChange struct {
	Written
	From WrittenState
}

// WrittenUnder says what a draft set would make of what ha-airlock wrote:
// every item whose state, decision, place or refusing rules differ between
// base and draft, as the draft decides it, and every item the draft leaves
// undecided, whose difference is unknown. Both sets judge one reading of
// Home Assistant, made as Written makes it and with its guarantees: it
// only reads, audits nothing and asks for nothing. The error says the
// registries could not be read, so the difference is unknown for all:
// never an empty list in its place. An allowed item stays unlisted when
// only the rules that allow its entities change: the check's effects show
// that.
func (g *Gate) WrittenUnder(ctx context.Context, base, draft []rules.Rule, callerOf func(client string) (rules.Caller, error),
) ([]WrittenChange, error) {
	out := []WrittenChange{}
	read := g.readWritten(ctx, callerOf)
	if read == nil {
		return out, nil
	}
	if read.err != nil {
		return nil, read.err
	}
	before := map[string]*Written{}
	was := read.judge(g, base)
	for i := range was {
		before[was[i].Change] = &was[i]
	}
	judged := read.judge(g, draft)
	for i := range judged {
		now := &judged[i]
		then, ok := before[now.Change]
		if !ok {
			continue
		}
		if now.State != WrittenUndecided &&
			then.State == now.State && then.Decision == now.Decision && then.Place == now.Place && slices.Equal(then.Rules, now.Rules) {
			continue
		}
		out = append(out, WrittenChange{Written: *now, From: then.State})
	}
	return out, nil
}

// writtenRead is one reading of Home Assistant for what ha-airlock wrote:
// the items with their present states, what the check named in each, and
// the registries, read once; judge decides it under a rule set.
type writtenRead struct {
	core  catalog.Core
	items []Written
	// open are the items with a present state that the rules decide,
	// with their caller and what the check named.
	open []writtenPending
	// vanished are the items whose object the editor no longer holds.
	vanished []int
	snap     *resolve.Snapshot
	err      error
	// keys maps the entities of the editors' platforms by their key, read
	// on the first item that has one; keysErr is why that read failed.
	keys    map[editorKey]string
	keysErr error
}

// locate sets the item's object to the entity that holds its editor key
// now, found in the entity registry, read once per reading: an entity id
// is the owner's to change and another object's to take, the key is not.
// An item without a key (a scene recorded before keys were) keeps the
// recorded id. Where no entity holds the key an item that recorded one is
// marked keyLost; one that recorded none (a write Home Assistant did not
// confirm) stays without, as before.
func (read *writtenRead) locate(ctx context.Context, item *Written) error {
	platform, ok := catalog.Kind(item.Kind).EditorPlatform()
	if !ok || item.Key == "" {
		return nil
	}
	if read.keys == nil && read.keysErr == nil {
		read.keys, read.keysErr = editorEntities(ctx, read.core)
	}
	if read.keysErr != nil {
		return read.keysErr
	}
	entity, found := read.keys[editorKey{item.Kind, platform, item.Key}]
	switch {
	case found:
		item.Object = entity
	case item.Object != "":
		item.keyLost = true
	}
	return nil
}

// editorKey names an entity by what an editor keeps it under.
type editorKey struct{ domain, platform, key string }

// editorEntities reads the entity registry and maps every entity with a
// string unique id by its domain, platform and unique id. The list holds
// every entry's partial form, unique id included
// (components/config/entity_registry.py:47-68,
// helpers/entity_registry.py:424,443-447 @cb180946f06); Core declares the
// unique id a string but does not enforce it, so an entry with another
// type is left out rather than failing the read.
func editorEntities(ctx context.Context, core catalog.Core) (map[editorKey]string, error) {
	var entries []struct {
		EntityID string          `json:"entity_id"`
		Platform string          `json:"platform"`
		UniqueID json.RawMessage `json:"unique_id"`
	}
	if err := core.Call(ctx, "config/entity_registry/list", nil, &entries); err != nil {
		return nil, fmt.Errorf("read the entity registry: %w", err)
	}
	out := make(map[editorKey]string, len(entries))
	for i := range entries {
		e := &entries[i]
		var unique string
		domain, _, cut := strings.Cut(e.EntityID, ".")
		if !cut || json.Unmarshal(e.UniqueID, &unique) != nil || unique == "" {
			continue
		}
		out[editorKey{domain, e.Platform, unique}] = e.EntityID
	}
	return out, nil
}

// writtenPending is an item the rules decide.
type writtenPending struct {
	at      int
	caller  rules.Caller
	named   content.Named
	refusal *contentRefusal
	// called is what the configuration calls, read through each call
	// (ADR 0029); calledErr is why that read failed. Both empty where it
	// calls nothing.
	called    *called
	calledErr error
	// unlisted is the first source the configuration or a callee selects
	// that its player does not list, or whose list cannot be read, else
	// the first options a scene sets that differ from its helper's, nil
	// where all are listed and equal; sourcesErr is why the lists could
	// not be read (ADR 0030, ADR 0032).
	unlisted   *unlisted
	sourcesErr error
}

// asked are the sources the item's configuration and its callees select,
// and the options and select states its scenes set (ADR 0032); none where
// the check refused it or a callee could not be read.
func (p *writtenPending) asked() content.Named {
	if p.refusal != nil || p.calledErr != nil {
		return content.Named{}
	}
	if p.called == nil {
		return asked(p.named)
	}
	return mergeAsked(asked(p.named), p.called.asked)
}

// follow reads what the item's configuration calls, with the rest of the
// reading: the rules decide it in judge, which reads nothing (ADR 0029).
// It returns the entities the configuration and its callees name, for the
// reading's snapshot.
func (p *writtenPending) follow(ctx context.Context, core catalog.Core, root string) []string {
	ids := union(p.named.Control, p.named.Read)
	if p.refusal != nil || len(p.named.Calls) == 0 {
		return ids
	}
	p.called, p.calledErr = follow(ctx, core, root, p.named.Calls)
	if p.called == nil {
		return ids
	}
	return union(ids, union(p.called.named.Control, p.called.named.Read))
}

// readWritten reads, through a Core that passes reading commands only,
// what Home Assistant holds of every standing change of a kind that acts,
// and the registries for all of them. Nil where no journal is wired. The
// whole reading has the gate's timeout, whatever its caller allows: once
// Home Assistant has not answered in it, the items after are not asked and
// are undecided, so that the card waits for one timeout, not one per item.
func (g *Gate) readWritten(ctx context.Context, callerOf func(client string) (rules.Caller, error)) *writtenRead {
	if g.journal == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, g.timeout)
	defer cancel()
	list := g.journal.List()
	slices.Reverse(list) // oldest first, as Standing reads it
	standing := changes.Standing(list, func(c *changes.Change) bool { return catalog.Kind(c.Kind).Acts() })

	read := &writtenRead{core: readOnly{core: g.core}, items: make([]Written, 0, len(standing))}
	var ids []string
	for i := range standing {
		c := &standing[i]
		// What ha-airlock deleted is no item: it is in the list of changes,
		// with its undo, which makes the change before it stand again. An
		// object the editor holds again under the key — a deletion whose
		// answer was lost and did not land, an undo whose confirmation
		// failed — runs, and is listed and decided under the deletion. One
		// Home Assistant did not answer about in time may be such an object:
		// it is undecided, never left out.
		late := ctx.Err() != nil
		if c.Deletion() && !late {
			plan, _, err := g.undoPlan(ctx, read.core, c)
			late = ctx.Err() != nil
			if !late && (!errors.Is(err, ErrChangedSince) || plan.Before == nil) {
				continue
			}
		}
		item := Written{
			Kind: c.Kind, Object: c.Object, Key: c.Key, Change: c.ID, Time: c.Time, Client: c.Client, Tool: c.Tool,
			Held: c.Held(), Creation: len(c.Before) == 0,
			UndoEmpties: catalog.UndoEmpties(catalog.Kind(c.Kind), c.Before, c.Held()),
		}
		if late {
			read.items = append(read.items, undecided(item, errWrittenLate))
			continue
		}
		if err := read.locate(ctx, &item); err != nil {
			read.items = append(read.items, undecided(item, err))
			continue
		}
		// What an undo would find, by the undo's own check: the card and
		// the undo cannot disagree on whether the object is as left.
		plan, _, err := g.undoPlan(ctx, read.core, c)
		dashboard := catalog.Kind(c.Kind) == catalog.KindDashboard
		switch {
		case errors.Is(err, ErrGone) && dashboard:
			// A dashboard is no entity: one Core no longer lists is gone,
			// and no registry is asked about it.
			continue
		case errors.Is(err, ErrGone):
			// The editor's file no longer holds the object. That alone does
			// not say Core runs it no more: Core loads every automation,
			// script and scene of its configuration, packages included, and
			// the editor reads one file. Decided once the registries are
			// read: left out where the entity is gone too, undecided where
			// it stands. Its change stays in the journal either way, so an
			// object that comes back is listed and decided again.
			read.vanished = append(read.vanished, len(read.items))
			if item.Object != "" {
				ids = append(ids, item.Object)
			}
			read.items = append(read.items, item)
			continue
		case errors.Is(err, ErrChangedSince) && plan.Before != nil:
			item.ChangedSince = true
		case err != nil:
			read.items = append(read.items, undecided(item, err))
			continue
		}
		item.Present = plan.Before

		caller, err := callerOf(c.Client)
		switch {
		case errors.Is(err, ErrClientUnknown):
			item.State, item.Decision, item.Reason = WrittenFlagged, "client_unknown", "the client that wrote it has no approved grant"
			read.items = append(read.items, item)
			continue
		case err != nil:
			read.items = append(read.items, undecided(item, err))
			continue
		}
		named, refusal := g.checkContent(catalog.Kind(c.Kind), plan.Before)
		pending := writtenPending{at: len(read.items), caller: caller, named: named, refusal: refusal}
		ids = append(ids, pending.follow(ctx, read.core, item.Object)...)
		read.open = append(read.open, pending)
		if item.Object != "" && !dashboard {
			ids = append(ids, item.Object)
		}
		read.items = append(read.items, item)
	}
	if len(read.open) > 0 || len(read.vanished) > 0 {
		read.snap, read.err = resolve.ReadActing(ctx, read.core, g.app, ids, nil)
	}
	return read.answerSources(ctx)
}

// answerSources answers the sources and the options of every open item
// from one read of the players' lists and the helpers' options (ADR 0030,
// decision S9; ADR 0032). The listing is judged under
// rule sets it does not read for, so the lists are read before the rules
// decide; judgeWritten uses an answer only once the rules let every
// entity in.
func (read *writtenRead) answerSources(ctx context.Context) *writtenRead {
	var all content.Named
	for i := range read.open {
		all = mergeAsked(all, read.open[i].asked())
	}
	ids := listed(all)
	if len(ids) == 0 {
		return read
	}
	lists, err := readSourceLists(ctx, read.core, ids)
	for i := range read.open {
		p := &read.open[i]
		ask := p.asked()
		switch {
		case len(ask.Sources)+len(ask.Options) == 0:
		case err != nil:
			p.sourcesErr = err
		default:
			if _, p.unlisted = lists.answer(ask.Sources); p.unlisted == nil {
				p.unlisted = lists.answerOptions(ask.Options)
			}
		}
	}
	return read
}

// judge decides the reading under set, on a copy of its items, and sorts
// them: flagged first, then undecided and allowed, each newest first. It
// reads nothing from Home Assistant.
func (read *writtenRead) judge(g *Gate, set []rules.Rule) []Written {
	items := slices.Clone(read.items)
	for i := range read.open {
		p := &read.open[i]
		item := &items[p.at]
		if read.err != nil {
			*item = undecided(*item, read.err)
			continue
		}
		g.judgeWritten(read.snap, set, p, item)
	}
	if len(read.open) > 0 || len(read.vanished) > 0 {
		items = settleVanished(items, read.vanished, read.snap, read.err)
	}
	rank := map[WrittenState]int{WrittenFlagged: 0, WrittenUndecided: 1, WrittenAllowed: 2}
	slices.SortStableFunc(items, func(a, b Written) int {
		if c := cmp.Compare(rank[a.State], rank[b.State]); c != 0 {
			return c
		}
		return b.Time.Compare(a.Time)
	})
	return items
}

// settleVanished decides the items whose object the editor no longer
// holds, by the registries read for the listing: left out where the entity
// is gone too (or was never learned) or now stands for another key,
// undecided where it stands for the change's key or the registries could
// not be read.
func settleVanished(items []Written, vanished []int, snap *resolve.Snapshot, err error) []Written {
	gone := map[int]bool{}
	for _, at := range vanished {
		item := &items[at]
		switch {
		case err != nil:
			*item = undecided(*item, err)
		case entityGone(item, snap):
			gone[at] = true
		default:
			*item = undecided(*item, errors.New("Home Assistant's editor no longer holds it, but its entity "+item.Object+" is still there"))
		}
	}
	kept := items[:0]
	for i := range items {
		if !gone[i] {
			kept = append(kept, items[i])
		}
	}
	return kept
}

// entityGone is the registries' half of the test that an object the
// editor no longer holds is gone: the key no entity holds, no entity was
// ever learned, the entity is not in the registries, or it now stands for
// another key. The card leaves such an item out, and only such an item can
// be forgotten (Gate.Forget): one test, so that the two cannot disagree.
func entityGone(item *Written, snap *resolve.Snapshot) bool {
	switch {
	case item.keyLost || item.Object == "" || !snap.Exists(item.Object):
		return true
	case item.Key != "" && !snap.StandsFor(item.Object, item.Key):
		// Defence behind locate: the entity found by the key stands for
		// it unless the registry changed between the two reads, and then
		// the entity is another object's, or one without a key at all, as
		// a YAML automation without an id has no registry entry
		// (helpers/entity_platform.py:1171 @cb180946f06).
		return true
	}
	return false
}

// judgeWritten decides one item that has a present state, in the order a
// repeated write is decided: the profile, which a write passes only as
// local (profileFloor, before anything is read), the object itself, as an
// update of it is,
// the size of the difference, then its content. An item whose entity was
// never learned has no object to decide; it still stops where the App's
// slug is unknown, as every write does, and its content is decided all
// the same, and then what it calls, read through each call (ADR 0029), and
// last the sources it and its callees select, answered from the players'
// lists (ADR 0030).
func (g *Gate) judgeWritten(snap *resolve.Snapshot, set []rules.Rule, p *writtenPending, item *Written) {
	caller, named, refusal := p.caller, p.named, p.refusal
	class := rules.Configure(item.Kind)
	if v, closed := classFloor(caller, class); closed {
		flag(item, "", v)
		return
	}
	switch {
	case catalog.Kind(item.Kind) == catalog.KindDashboard:
		// A dashboard is decided as a repeated write of it is: by its
		// url_path, which only a rule over all selects (ADR 0017).
		v, unknown := appUnknown(g.app, class)
		if !unknown {
			v = Decide(set, caller, class, rules.TargetDashboard, snap, []string{item.Object}, func(id string) (rules.Target, *rules.Target, error) {
				return resolve.Dashboard(id), nil, nil
			})
		}
		if v.Refusal != "" {
			flag(item, "", v)
			return
		}
	case item.keyLost:
		// The editor holds the object, but no entity stands for its key:
		// Core has not set it up, and nothing can be asked about it. The
		// entity under the recorded id, if any, is another object.
		*item = undecided(*item, errors.New("no entity of Home Assistant stands for its key "+item.Key))
		return
	case item.Object != "" && !snap.Exists(item.Object):
		// The object is read by its key; its recorded entity is gone, most
		// likely renamed. Decided as an entity without a registry entry, it
		// would escape every rule over its labels, device or area.
		*item = undecided(*item, errors.New("the entity "+item.Object+" is no longer in Home Assistant under that id"))
		return
	case item.Object != "":
		v := DecideEntity(set, caller, class, g.app, snap, item.Object, func(id string) (rules.Target, *rules.Target, error) {
			t, err := snap.Entity(id)
			return t, nil, err
		})
		if v.Refusal != "" {
			flag(item, "", v)
			return
		}
	default:
		if v, unknown := appUnknown(g.app, class); unknown {
			flag(item, "", v)
			return
		}
	}
	// A repeated update replaces the present state with itself: both
	// sides of the difference are the present state.
	if 2*len(item.Present) > approval.MaxDifferenceBytes {
		item.State, item.Decision, item.Reason = WrittenFlagged, "too_large", "the change is too large to put before the owner"
		return
	}
	if refusal != nil {
		shown, _ := redact.String(refusal.place)
		item.State, item.Decision, item.Place, item.Reason = WrittenFlagged, refusal.decision, shown, refusal.reason
		return
	}
	entities, place, v := judgeNamed(snap, set, caller, named)
	if v != nil {
		flag(item, place, *v)
		return
	}
	switch {
	case p.calledErr != nil:
		*item = undecided(*item, p.calledErr)
		return
	case p.called != nil:
		if v := p.called.refusal(); v != nil {
			flag(item, p.called.place, *v)
			return
		}
		more, place, v := judgeNamed(snap, set, caller, p.called.named)
		if v != nil {
			flag(item, place, *v)
			return
		}
		entities = append(entities, more...)
	}
	if p.judgeSources(item) {
		return
	}
	// The same check a repeated write passes last: a code, or the state of
	// a text that may be in password mode, as the state before and after.
	var entry audit.Entry
	if refuseCodes(catalog.Kind(item.Kind), &catalog.Change{Before: item.Present, After: item.Present}, &entry) != nil {
		item.State, item.Decision, item.Reason = WrittenFlagged, entry.Decision, strings.TrimPrefix(entry.Result, "refused: ")
		return
	}
	item.State, item.Entities = WrittenAllowed, entities
}

// judgeSources notes in item where a source the configuration or a callee
// selects stops it (ADR 0030), or options a scene sets (ADR 0032):
// undecided while a list cannot be read, flagged content_refused at the
// place where the player no longer lists the source or the helper holds
// other options, as the write would be refused now (decideContent). It
// says whether it stopped the item.
func (p *writtenPending) judgeSources(item *Written) bool {
	switch u := p.unlisted; {
	case p.sourcesErr != nil:
		*item = undecided(*item, p.sourcesErr)
	case u != nil && u.unreadable:
		*item = undecided(*item, errors.New(u.why))
	case u != nil:
		why, _ := redact.String(u.why)
		flag(item, u.place(), stop("content_refused", why, ""))
	default:
		return false
	}
	return true
}

// flag notes a refusal in the item: undecided where it could not be read,
// flagged otherwise.
func flag(item *Written, place string, v Verdict) {
	item.State = WrittenFlagged
	if v.Decision == "unresolved" {
		item.State = WrittenUndecided
	}
	shown, _ := redact.String(place)
	item.Decision, item.Place, item.Reason, item.Rules = v.Decision, shown, v.Refusal, v.Deciding
}

// undecided is an item that could not be decided, with why, redacted.
func undecided(item Written, err error) Written {
	message, _ := redact.String(err.Error())
	item.State, item.Decision, item.Reason = WrittenUndecided, "unresolved", message
	return item
}

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/SukramJ/ha-airlock/internal/approval"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/changes"
	"github.com/SukramJ/ha-airlock/internal/content"
	"github.com/SukramJ/ha-airlock/internal/hacore"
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
	if g.journal == nil {
		return nil
	}
	list := g.journal.List()
	slices.Reverse(list) // oldest first, as Standing reads it
	standing := changes.Standing(list, func(c *changes.Change) bool { return catalog.Kind(c.Kind).Acts() })

	core := readOnly{core: g.core}
	items := make([]Written, 0, len(standing))
	// pending are the items with a present state that the rules decide,
	// with their caller and what the check named.
	type pending struct {
		at      int
		caller  rules.Caller
		named   content.Named
		refusal *contentRefusal
	}
	var open []pending
	var ids []string
	// vanished are the items whose object the editor no longer holds.
	var vanished []int
	for i := range standing {
		c := &standing[i]
		item := Written{
			Kind: c.Kind, Object: c.Object, Key: c.Key, Change: c.ID, Time: c.Time, Client: c.Client, Tool: c.Tool,
			Held: c.Held(),
		}
		present, err := g.present(ctx, core, c)
		var answered *hacore.StatusError
		switch {
		case errors.As(err, &answered) && answered.Status == http.StatusNotFound:
			// The editor's file no longer holds the object. That alone does
			// not say Core runs it no more: Core loads every automation,
			// script and scene of its configuration, packages included, and
			// the editor reads one file. Decided once the registries are
			// read: left out where the entity is gone too, undecided where
			// it stands. Its change stays in the journal either way, so an
			// object that comes back is listed and decided again.
			vanished = append(vanished, len(items))
			if c.Object != "" {
				ids = append(ids, c.Object)
			}
			items = append(items, item)
			continue
		case err != nil:
			items = append(items, undecided(item, err))
			continue
		}
		item.Present = present
		now, errNow := changes.Hash(present)
		held, errHeld := changes.Hash(item.Held)
		item.ChangedSince = errNow != nil || errHeld != nil || now != held

		caller, err := callerOf(c.Client)
		switch {
		case errors.Is(err, ErrClientUnknown):
			item.State, item.Decision, item.Reason = WrittenFlagged, "client_unknown", "the client that wrote it has no approved grant"
			items = append(items, item)
			continue
		case err != nil:
			items = append(items, undecided(item, err))
			continue
		}
		named, refusal := g.checkContent(catalog.Kind(c.Kind), present)
		open = append(open, pending{at: len(items), caller: caller, named: named, refusal: refusal})
		ids = append(ids, named.Control...)
		ids = append(ids, named.Read...)
		if c.Object != "" {
			ids = append(ids, c.Object)
		}
		items = append(items, item)
	}

	if len(open) > 0 || len(vanished) > 0 {
		snap, err := resolve.ReadSnapshot(ctx, core, g.app, ids)
		for _, p := range open {
			item := &items[p.at]
			if err != nil {
				*item = undecided(*item, err)
				continue
			}
			g.judgeWritten(ctx, core, snap, set, p.caller, p.named, p.refusal, item)
		}
		items = settleVanished(items, vanished, snap, err)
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
// is gone too (or was never learned), undecided where it stands or the
// registries could not be read.
func settleVanished(items []Written, vanished []int, snap *resolve.Snapshot, err error) []Written {
	gone := map[int]bool{}
	for _, at := range vanished {
		item := &items[at]
		switch {
		case err != nil:
			*item = undecided(*item, err)
		case item.Object == "" || !snap.Exists(item.Object):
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

// present reads what Home Assistant holds of the object of the standing
// change, by the Revert of the tool that made it, on a connection confined
// to that tool's reading endpoints: what an undo would compare.
func (g *Gate) present(ctx context.Context, core catalog.Core, c *changes.Change) (json.RawMessage, error) {
	tool, ok := g.tools[c.Tool]
	if !ok || tool.Revert == nil {
		return nil, errors.New("the tool that wrote it is not one this server can read back by")
	}
	runCtx, cancel := context.WithTimeout(ctx, g.timeout)
	defer cancel()
	conn := confine(core, &tool, back, reads)
	plan, err := tool.Revert(runCtx, conn, catalog.Recorded{Object: c.Object, Key: c.Key, Before: c.Before, Held: c.Held()})
	conn.end()
	if v := conn.violation(); v != nil {
		return nil, v
	}
	if err != nil {
		return nil, err
	}
	return plan.Before, nil
}

// judgeWritten decides one item that has a present state, in the order a
// repeated write is decided: the object itself, as an update of it is,
// the size of the difference, then its content. An item whose entity was
// never learned has no object to decide; it still stops where the App's
// slug is unknown, as every write does, and its content is decided all
// the same.
func (g *Gate) judgeWritten(ctx context.Context, core catalog.Core, snap *resolve.Snapshot, set []rules.Rule, caller rules.Caller,
	named content.Named, refusal *contentRefusal, item *Written,
) {
	class := rules.Configure(item.Kind)
	switch {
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
	nameEntities(ctx, core, entities)
	item.State, item.Entities = WrittenAllowed, entities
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

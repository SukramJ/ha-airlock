// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package resolve

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// Snapshot is what one filtered read reads to decide each item of its
// result (ADR 0007, step 5): the registries, the registry entries of the
// result's entities in one command, and the states. It is read once per
// call and dropped with it, never cached, like Registries.
//
// An entity resolves here as Registries.Entity resolves it; only the
// number of commands differs. One exception: an id that is not in Core's
// lower-case form is refused, because Core answers under the lower-cased
// id (helpers/config_validation.py:343 @78677c03648), where
// Registries.Entity finds the entry.
type Snapshot struct {
	reg *Registries
	// entries holds an entry for every entity read; nil where Core has
	// none.
	entries map[string]*entry
	states  map[string]state
}

// ReadListing is ReadSnapshot for entities that are only read. What guards
// a switch or a setting holds control alone: it is not read, each counts as
// guarded (Registries.guards), and the same commands are sent whatever the
// entities are.
func ReadListing(ctx context.Context, core Core, app string, entities []string) (*Snapshot, error) {
	return readSnapshot(ctx, core, app, entities, true)
}

// ReadSnapshot reads a snapshot for the entities of one result. app is the
// slug of ha-airlock's own App, as for Read. A read that fails refuses,
// as Read does: a snapshot with less in it would let an item slip past a
// rule that denies its device or area. An entity the registries cannot
// place fails alone, as Unplaced where it is resolved.
func ReadSnapshot(ctx context.Context, core Core, app string, entities []string) (*Snapshot, error) {
	return readSnapshot(ctx, core, app, entities, false)
}

func readSnapshot(ctx context.Context, core Core, app string, entities []string, listing bool) (*Snapshot, error) {
	reg, err := Read(ctx, core, app)
	if err != nil {
		return nil, err
	}
	reg.listing = listing
	s := &Snapshot{reg: reg, entries: map[string]*entry{}}
	ids := slices.Clone(entities)
	slices.Sort(ids)
	ids = slices.Compact(ids)
	if len(ids) == 0 {
		return s, nil
	}
	// Core answers every id it was asked about, null where the entity has
	// no registry entry (components/config/entity_registry.py:151-175
	// @78677c03648).
	var got map[string]*entry
	if err := core.Call(ctx, "config/entity_registry/get_entries", map[string][]string{"entity_ids": ids}, &got); err != nil {
		return nil, fmt.Errorf("read the registry entries: %w", err)
	}
	settings := false
	for _, id := range ids {
		e, ok := got[id]
		if !ok {
			return nil, fmt.Errorf("the registry did not answer for %s", id)
		}
		s.entries[id] = e
		if e != nil {
			reg.entries[id] = held{e: *e, found: true}
		} else {
			reg.entries[id] = held{}
		}
		settings = settings || e != nil && (e.setting(id) || drives(id))
	}
	// The class every entity shows is its state's.
	if s.states, err = reg.states(ctx); err != nil {
		return nil, fmt.Errorf("read the states: %w", err)
	}
	if settings && !listing {
		if err := reg.readGuards(ctx); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// Entity resolves an entity of the result. An entity the snapshot was not
// read for is an error, never a target with less in it.
func (s *Snapshot) Entity(id string) (rules.Target, error) {
	e, ok := s.entries[id]
	switch {
	case !ok:
		return rules.Target{}, fmt.Errorf("%s was not read for this decision", id)
	case e == nil:
		return s.reg.unregistered(id, s.states[id]), nil
	}
	s.reg.noteGrouped(id)
	return s.reg.registered(id, e, s.states[id], Placement{})
}

// Name returns what Home Assistant calls an entity of the snapshot: its own
// name, else its original name; empty for one without either or without a
// registry entry. Shown only, never decided on.
func (s *Snapshot) Name(id string) string {
	if e := s.entries[id]; e != nil {
		return cmp.Or(deref(e.Name), deref(e.OriginalName))
	}
	return ""
}

// EntryID returns the id of the entity's registry entry: empty for one
// without an entry or one the snapshot was not read for. Two entities
// under one entity id with different entry ids are two objects.
func (s *Snapshot) EntryID(id string) string {
	if e := s.entries[id]; e != nil {
		return e.ID
	}
	return ""
}

// Secret reports whether the entity is a text not known to be in text
// mode, as Entity resolves it (ADR 0049).
func (s *Snapshot) Secret(id string) bool {
	if e := s.entries[id]; e != nil {
		return secretText(id, e.Capabilities["mode"])
	}
	return secretText(id, s.states[id].mode)
}

// Modified returns the entry's modified_at as the text Core sent: empty
// for one without an entry, one the snapshot was not read for, or one
// Core sent none or null for. "0" is a value.
func (s *Snapshot) Modified(id string) string {
	e := s.entries[id]
	if e == nil {
		return ""
	}
	if v := strings.TrimSpace(string(e.ModifiedAt)); v != "null" {
		return v
	}
	return ""
}

// Area resolves an area of the registry, as Registries.Area does: an id
// the registry does not hold gives the id alone with a NotHeld error.
func (s *Snapshot) Area(id string) (rules.Target, error) { return s.reg.Area(id) }

// Areas returns every area of the registry, as Registries.Areas does.
func (s *Snapshot) Areas() []AreaName { return s.reg.Areas() }

// AreaName returns the name of the area, as Registries.AreaName does.
func (s *Snapshot) AreaName(id string) (string, bool) { return s.reg.AreaName(id) }

// App resolves an App of the result by its slug, as Registries.App does.
func (s *Snapshot) App(slug string) (rules.Target, error) { return s.reg.App(slug) }

// OwnApp reports whether the entity lies on a device of ha-airlock's own
// App, as Registries.OwnApp does.
func (s *Snapshot) OwnApp(t rules.Target) (bool, error) { return s.reg.OwnApp(t) }

// Forwards reports whether the entity passes control on to others, as
// Registries.Forwards does.
func (s *Snapshot) Forwards(t rules.Target) bool { return s.reg.Forwards(t) }

// ReadMembers reads the members of the entities, for Members. A snapshot
// that decides control needs it; one that filters a list does not.
func (s *Snapshot) ReadMembers(ctx context.Context, ids []string) error {
	return s.reg.ReadMembers(ctx, ids)
}

// ReadActing reads a snapshot of the entities a page or a configuration
// controls, with the members of the groups among them, and of those it
// reads.
func ReadActing(ctx context.Context, core Core, app string, control, read []string) (*Snapshot, error) {
	ids := slices.Concat(control, read)
	slices.Sort(ids)
	s, err := ReadSnapshot(ctx, core, app, slices.Compact(ids))
	if err != nil || len(control) == 0 {
		return s, err
	}
	if err := s.ReadMembers(ctx, control); err != nil {
		return nil, err
	}
	return s, nil
}

// Members returns the members of a group, as Registries.Members does.
func (s *Snapshot) Members(t rules.Target) (members []rules.Target, unread string) {
	return s.reg.Members(t)
}

// Exists reports whether Home Assistant knows the entity: it has a
// registry entry or a state. An entity the snapshot was not read for does
// not exist for it.
func (s *Snapshot) Exists(id string) bool {
	if e := s.entries[id]; e != nil {
		return true
	}
	_, ok := s.states[id]
	return ok
}

// StandsFor reports whether the entity's registry entry has the unique id
// key: whether the entity is still the object an editor keeps under key.
// For automations, scripts and scenes Core sets the unique id to the
// editor's key (components/automation/entity.py:161,
// components/script/entity.py:133, components/homeassistant/scene.py:369-371
// @cb180946f06). An entity with no registry entry, or one the snapshot was
// not read for, stands for no key.
func (s *Snapshot) StandsFor(id, key string) bool {
	e := s.entries[id]
	if e == nil {
		return false
	}
	var unique string
	return json.Unmarshal(e.UniqueID, &unique) == nil && unique == key
}

// Entities returns every entity Home Assistant knows, sorted: those with a
// registry entry, disabled ones included, and those that have only a
// state. Core lists every entry whose JSON form it could build
// (components/config/entity_registry.py:47-68 @78677c03648). One entry
// whose id is not a string is left out rather than failing the list.
func Entities(ctx context.Context, core Core) ([]string, error) {
	var entries []map[string]json.RawMessage
	if err := core.Call(ctx, "config/entity_registry/list", nil, &entries); err != nil {
		return nil, fmt.Errorf("read the entity registry: %w", err)
	}
	var states []map[string]json.RawMessage
	if err := core.Call(ctx, "get_states", nil, &states); err != nil {
		return nil, fmt.Errorf("read the states: %w", err)
	}
	out := make([]string, 0, len(entries))
	for _, list := range [][]map[string]json.RawMessage{entries, states} {
		for _, item := range list {
			var id string
			if json.Unmarshal(item["entity_id"], &id) == nil && id != "" {
				out = append(out, id)
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

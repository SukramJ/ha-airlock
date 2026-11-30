// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package resolve

import (
	"context"
	"fmt"
	"slices"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// Snapshot is what one filtered read reads to decide each item of its
// result (ADR 0007, step 5): the registries, the registry entries of the
// result's entities in one command, and the states only where an entity
// has no entry. It is read once per call and dropped with it, never
// cached, like Registries.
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

// ReadSnapshot reads a snapshot for the entities of one result. app is the
// slug of ha-airlock's own App, as for Read. A read that fails refuses,
// as Read does: a snapshot with less in it would let an item slip past a
// rule that denies its device or area.
func ReadSnapshot(ctx context.Context, core Core, app string, entities []string) (*Snapshot, error) {
	reg, err := Read(ctx, core, app)
	if err != nil {
		return nil, err
	}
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
	unregistered := false
	for _, id := range ids {
		e, ok := got[id]
		if !ok {
			return nil, fmt.Errorf("the registry did not answer for %s", id)
		}
		s.entries[id] = e
		unregistered = unregistered || e == nil
	}
	if unregistered {
		if s.states, err = reg.states(ctx); err != nil {
			return nil, fmt.Errorf("read the states: %w", err)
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
	return s.reg.registered(id, *e, Placement{})
}

// Area resolves an area of the registry.
func (s *Snapshot) Area(id string) (rules.Target, error) { return s.reg.Area(id) }

// OwnApp reports whether the entity lies on a device of ha-airlock's own
// App, as Registries.OwnApp does.
func (s *Snapshot) OwnApp(t rules.Target) (bool, error) { return s.reg.OwnApp(t) }

// Forwards reports whether the entity passes control on to others, as
// Registries.Forwards does.
func (s *Snapshot) Forwards(t rules.Target) bool { return s.reg.Forwards(t) }

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package watch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/resolve"
)

// Item is one entity a change in Home Assistant opened, as it is now.
type Item struct {
	EntityID string `json:"entity_id"`
	// Name is what Home Assistant calls the entity: shown, never decided
	// on.
	Name     string `json:"name,omitempty"`
	Area     string `json:"area,omitempty"`
	AreaName string `json:"area_name,omitempty"`
	// New says the baseline did not hold the entity, or held another
	// object under its id.
	New bool `json:"new"`
	// Hash is the entity as it was read for this listing; an
	// acknowledgment names it.
	Hash     string         `json:"hash"`
	Openings []gate.Opening `json:"openings"`
}

// Listing is what is pending now.
type Listing struct {
	State     State  `json:"watch"`
	RulesHash string `json:"rules_hash"`
	Items     []Item `json:"items"`
}

// List reads afresh each entity the last pass found opened and decides it
// again under the rules in force, against the baseline: what it shows is
// Home Assistant as it is now, never the pass's memory. An entity that
// opens nothing now, or is gone, is not listed. A read that fails is an
// error, never an empty list.
func (w *Watcher) List(ctx context.Context) (Listing, error) {
	state := w.State()
	w.mu.Lock()
	ids := slices.Sorted(maps.Keys(w.pending))
	base := make(map[string]record, len(ids))
	for _, id := range ids {
		if b, ok := w.base[id]; ok {
			base[id] = b
		}
	}
	w.mu.Unlock()
	set, rulesHash, err := w.cfg.Rules.InForce()
	if err != nil {
		return Listing{}, fmt.Errorf("%w: %w", ErrRules, err)
	}
	out := Listing{State: state, RulesHash: rulesHash, Items: []Item{}}
	if len(ids) == 0 {
		return out, nil
	}
	snap, err := resolve.ReadActing(ctx, w.cfg.Core, w.cfg.App, ids, nil)
	if err != nil {
		return Listing{}, fmt.Errorf("%w: %w", ErrUnread, err)
	}
	callers := w.cfg.Callers()
	for _, id := range ids {
		if !snap.Exists(id) {
			continue
		}
		now, err := recordOf(snap, id)
		if unplaced(err) {
			// Every call that names it is refused.
			continue
		}
		if err != nil {
			return Listing{}, fmt.Errorf("%w: %w", ErrUnread, err)
		}
		was := before(id, base, &now)
		openings := gate.Opened(set, callers, w.cfg.App, was, now.held(id))
		if len(openings) == 0 {
			continue
		}
		item := Item{EntityID: id, Name: snap.Name(id), Area: now.Area, New: was == nil, Hash: now.hash(id), Openings: openings}
		item.AreaName, _ = snap.AreaName(now.Area)
		out.Items = append(out.Items, item)
	}
	return out, nil
}

// Ack names an entity as it was shown.
type Ack struct {
	EntityID string `json:"entity_id"`
	Hash     string `json:"hash"`
}

// ErrNotAsShown reports that an entity to acknowledge is not pending, or
// not as it was shown: it moved again, or was acknowledged meanwhile.
var ErrNotAsShown = errors.New("the entity is not pending as it was shown")

// Acknowledge accepts the entities as they are now into the baseline, each
// bound to the hash it was shown with. Home Assistant is read again; if
// any entity is not pending or not as shown, none is acknowledged. Each
// acknowledged entity is recorded in the audit log with the administrator.
func (w *Watcher) Acknowledge(ctx context.Context, acks []Ack, by string) error {
	if len(acks) == 0 || by == "" {
		return fmt.Errorf("%w: nothing named, or no administrator", ErrNotAsShown)
	}
	w.work.Lock()
	defer w.work.Unlock()
	w.mu.Lock()
	ids := make([]string, 0, len(acks))
	for _, a := range acks {
		if _, ok := w.pending[a.EntityID]; !ok {
			w.mu.Unlock()
			return fmt.Errorf("%w: %s", ErrNotAsShown, a.EntityID)
		}
		ids = append(ids, a.EntityID)
	}
	w.mu.Unlock()
	snap, err := resolve.ReadActing(ctx, w.cfg.Core, w.cfg.App, ids, nil)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnread, err)
	}
	accepted := map[string]record{}
	for _, a := range acks {
		if !snap.Exists(a.EntityID) {
			return fmt.Errorf("%w: %s is gone", ErrNotAsShown, a.EntityID)
		}
		now, err := recordOf(snap, a.EntityID)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrUnread, err)
		}
		if now.hash(a.EntityID) != a.Hash {
			return fmt.Errorf("%w: %s", ErrNotAsShown, a.EntityID)
		}
		accepted[a.EntityID] = now
	}
	for _, id := range slices.Sorted(maps.Keys(accepted)) {
		r := accepted[id]
		args, _ := json.Marshal(Ack{EntityID: id, Hash: r.hash(id)})
		if _, err := w.cfg.Audit.Append(ctx, audit.Entry{Event: "registry_acknowledged", Arguments: args, Approver: by}); err != nil {
			return fmt.Errorf("record the acknowledgment: %w", err)
		}
	}
	w.mu.Lock()
	next, noted, pending := maps.Clone(w.base), maps.Clone(w.noted), maps.Clone(w.pending)
	since := w.since
	w.mu.Unlock()
	for id := range accepted {
		next[id] = accepted[id]
		delete(noted, id)
		delete(pending, id)
	}
	if err := save(w.cfg.Path, &file{Version: fileVersion, Since: since, Entities: next, Noted: noted}); err != nil {
		return err
	}
	w.mu.Lock()
	w.base, w.noted, w.pending = next, noted, pending
	empty := len(pending) == 0
	notify := w.notified == nil || *w.notified != !empty
	still := !empty
	w.notified = &still
	w.mu.Unlock()
	if notify {
		w.cfg.Notify(ctx, !empty)
	}
	return nil
}

// ErrUnread reports that Home Assistant could not be read.
var ErrUnread = errors.New("home assistant could not be read")

// ErrRules reports that the rules are not in force: nothing is decided.
var ErrRules = errors.New("the rules are not in force")

// errNotRead is a command a pass does not send: it only reads.
var errNotRead = errors.New("the watcher sends Home Assistant no command but a read")

// readOnly is Core for the watcher: it passes the reads a pass and a
// listing send and refuses every other command, so that "the watcher only
// reads" does not rest on every caller of it.
type readOnly struct{ core Core }

func (r readOnly) Call(ctx context.Context, command string, params, out any) error { //nolint:revive // command-specific JSON: any is the encoding/json contract
	switch command {
	case "get_states", "config/entity_registry/list", "config/entity_registry/get_entries",
		"config/device_registry/list", "config/device_registry/list_composite_splits", "config/area_registry/list",
		"lovelace/dashboards/list":
		return r.core.Call(ctx, command, params, out)
	}
	return fmt.Errorf("%w: %s", errNotRead, command)
}

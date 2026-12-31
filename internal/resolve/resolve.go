// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package resolve reads from Home Assistant's registries what the owner's
// rules select on, and turns the subject of a call into a rules.Target
// (ADR 0007, Deciding a call).
//
// Every decision reads afresh: a write is never decided from a cache. A
// read that fails refuses, it does not resolve to a target with less in
// it, because a target that lacks its device or area would slip past a
// rule that denies that device or area. The one exception is what a call
// names that Home Assistant does not hold, an area id as the subject or as
// where an entity moves: it resolves to its id alone with a NotHeld error,
// so that the rules decide it as they decide an entity without a registry
// entry, and a caller that does not know NotHeld refuses it as any error.
package resolve

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// Core is the WebSocket API of Home Assistant Core.
type Core interface {
	Call(ctx context.Context, command string, params, out any) error //nolint:revive // command-specific JSON: any is the encoding/json contract
}

// device is a device as config/device_registry/list gives it, as far as
// the rules read it (helpers/device_registry.py:821-855 @78677c03648).
type device struct {
	ID     string  `json:"id"`
	AreaID *string `json:"area_id"`
	// Each part is kept as it came: Core types an identifier as a pair
	// of strings (helpers/device_registry.py:638 @78677c03648) but does
	// not check it, and an integration's number reaches the list as a
	// JSON number. Decoding the parts as strings would refuse the whole
	// registry over one such device.
	Identifiers [][]json.RawMessage `json:"identifiers"`
	Labels      []string            `json:"labels"`
	Parent      *string             `json:"parent_device_id"`
	// Model tells an App's device from Core's, the Supervisor's, the
	// host's and the OS's, which carry a hassio identifier as well
	// (helpers/device_registry.py:843 @7cabde12812; ADR 0019, decision 5).
	Model *string `json:"model"`
	// Name and NameByUser are shown, never decided on
	// (helpers/device_registry.py:846-847 @cb180946f06).
	Name       *string `json:"name"`
	NameByUser *string `json:"name_by_user"`
}

// area is an area as config/area_registry/list gives it. Every item
// carries its name (components/config/area_registry.py:27-38,
// helpers/area_registry.py:88-104 @cb180946f06); it is shown, never
// decided on.
type area struct {
	ID      string   `json:"area_id"`
	Name    string   `json:"name"`
	FloorID *string  `json:"floor_id"`
	Labels  []string `json:"labels"`
}

// composite is one entry of config/device_registry/list_composite_splits
// (components/config/device_registry.py:56-70 @78677c03648).
type composite struct {
	Splits []string `json:"split_ids"`
}

// Registries is what one decision reads of the device and area registries,
// and of the entity registry entry by entry. It is read once per decision
// and dropped with it: every placement of one entity in a decision
// resolves over the same entry.
type Registries struct {
	core    Core
	app     string
	devices map[string]device
	areas   map[string]area
	// composites maps a split device to the composite ids it was split
	// from. Core expands a composite id in a target to its splits
	// (helpers/target.py:184-198 @78677c03648); a rule naming the
	// composite must reach the same devices.
	composites map[string][]string
	// forwarding are the entities without a registry entry whose state
	// lists members, as a group's does, and the media players grouped
	// with another, with or without an entry.
	forwarding map[string]bool
	// read are the states as this decision read them, once.
	read map[string]state
	// entries are the entity registry's answers so far, by entity id: the
	// entry, or that the registry does not hold one. A failed read is
	// not kept.
	entries map[string]held
	// guardedDevices are the devices that hold an entity under the lock
	// minimum, read once per decision where a setting is resolved (ADR
	// 0033); nil until then.
	guardedDevices map[string]bool
	// guardedWraps are the switches behind an entity under the lock
	// minimum, read with guardedDevices.
	guardedWraps map[string]bool
	// guardUnread is why the two above could not be read whole: a guarded
	// entity lies on a device the registry does not hold. listing says the
	// entities are only read, which the lock minimum does not hold (guards).
	guardUnread *Unplaced
	listing     bool
	// groups are the members of the entities ReadMembers was asked about.
	groups map[string]membership
	// lights are the entities whose group_entities name an entity, by that
	// entity; nil until lightOf is asked.
	lights map[string][]string
}

// Unplaced reports that what the entity registry holds of an entity names an
// area or a device the registries do not hold, which Core does not check
// when it loads them (ADR 0007): where the entity lies, and so what a rule
// over that place says of it, cannot be told. A named call is refused on it
// as on any error; a list leaves the one item out, and the watcher the one
// entity.
type Unplaced struct{ reason string }

func (u *Unplaced) Error() string { return u.reason }

// held is what the entity registry answered for one entity: its entry,
// or found false where it holds none.
type held struct {
	e     entry
	found bool
}

// Read reads the registries for one decision. app is the slug of
// ha-airlock's own App, as the Supervisor reports it; empty when it is not
// known.
func Read(ctx context.Context, core Core, app string) (*Registries, error) {
	var devices []device
	if err := core.Call(ctx, "config/device_registry/list", nil, &devices); err != nil {
		return nil, fmt.Errorf("read the device registry: %w", err)
	}
	var areas []area
	if err := core.Call(ctx, "config/area_registry/list", nil, &areas); err != nil {
		return nil, fmt.Errorf("read the area registry: %w", err)
	}
	var splits map[string]composite
	if err := core.Call(ctx, "config/device_registry/list_composite_splits", nil, &splits); err != nil {
		return nil, fmt.Errorf("read the composite devices: %w", err)
	}
	r := &Registries{
		core: core, app: app, devices: make(map[string]device, len(devices)),
		areas: make(map[string]area, len(areas)), composites: map[string][]string{}, forwarding: map[string]bool{},
		entries: map[string]held{},
	}
	for _, d := range devices {
		r.devices[d.ID] = d
	}
	for _, a := range areas {
		r.areas[a.ID] = a
	}
	for id, c := range splits {
		for _, split := range c.Splits {
			r.composites[split] = append(r.composites[split], id)
		}
	}
	for split := range r.composites {
		slices.Sort(r.composites[split])
	}
	return r, nil
}

// entry is an entity's registry entry as config/entity_registry/get gives
// it, as far as the rules read it.
type entry struct {
	// ID is the registry entry's own id: an entity id given to a new
	// entry keeps the id, an entry restored within 30 days gets its old one
	// back (helpers/entity_registry.py:97, :415, :1703 @cb180946f06). Every
	// command that answers an entry carries it (get_entries and get through
	// extended_dict, :435; list through as_partial_dict, :446).
	ID                  string   `json:"id"`
	DeviceID            *string  `json:"device_id"`
	AreaID              *string  `json:"area_id"`
	Labels              []string `json:"labels"`
	DeviceClass         *string  `json:"device_class"`
	OriginalDeviceClass *string  `json:"original_device_class"`
	Platform            string   `json:"platform"`
	EntityCategory      *string  `json:"entity_category"`
	// Name and OriginalName are shown, never decided on: get_entries
	// answers the extended dict, which carries both
	// (components/config/entity_registry.py:173, helpers/entity_registry.py:418,
	// :421, :434 @cb180946f06).
	Name         *string `json:"name"`
	OriginalName *string `json:"original_name"`
	// TranslationKey tells a Hue room from a light while neither has a
	// state (helpers/entity_registry.py:423 @54d338d0c8d).
	TranslationKey *string `json:"translation_key"`
	// UniqueID is kept as it came: Core declares it a string but does not
	// enforce that (helpers/entity_registry.py:268, :1271-1287
	// @cb180946f06), and one entry of another type must not fail the
	// decode of every entry beside it.
	UniqueID json.RawMessage `json:"unique_id"`
	// Capabilities are the entity's capability attributes, which get and
	// get_entries answer in the extended dict
	// (helpers/entity_registry.py:428-436 @4bd327bcfb7). A text's mode is
	// read (components/text/entity.py:57-64), a value of another type as no
	// mode, never as a failed decode, and a group's members (membersOf).
	Capabilities map[string]json.RawMessage `json:"capabilities"`
	// ModifiedAt is when Core last changed the entry, seconds since the
	// epoch, kept as the text Core sent: get_entries spreads
	// as_partial_dict into the extended dict
	// (helpers/entity_registry.py:417,428-440 @357c709e39a). Compared for
	// equality only (internal/lineage), never read as a time.
	ModifiedAt json.RawMessage `json:"modified_at"`
}

// secretText says whether the entity is a text not known to be in text
// mode (ADR 0049): mode is what its capabilities or its state give for the
// attribute mode (components/text/const.py:35-39 @4bd327bcfb7), nil for
// neither. Only the mode text, stated, makes a text's state readable: an
// entry whose capabilities Core has not written yet, an entity that is
// gone and a mode this server does not know are kept as a secret.
func secretText(id string, mode json.RawMessage) bool {
	return rules.IsText(id) && !isString(mode, "text")
}

// setting says whether an entry is one Guarded asks about its device: on
// a device, and of the category config or a button (ADR 0034, O1). Guarded
// reads for it whether the device holds an entity under the lock minimum.
func (e entry) setting(id string) bool {
	return (deref(e.EntityCategory) == "config" || strings.HasPrefix(id, "button.")) && deref(e.DeviceID) != ""
}

// drives says whether an id is a switch's, which Guarded asks whether an
// entity under the lock minimum is made of it.
func drives(id string) bool { return strings.HasPrefix(id, "switch.") }

// wrapped is the switch an entity of switch_as_x is made of, empty for any
// other. The integration writes it into the entity's registry options each
// time it adds the entity (components/switch_as_x/entity.py:90-97,
// :132-134 @357c709e39a), and the registry lists the options
// (helpers/entity_registry.py:420). Core's lock, cover and valve of it
// call the switch's own services (lock.py:45-65, cover.py:49-72,
// valve.py:50-73). One it never added names none.
func wrapped(platform string, options map[string]json.RawMessage) string {
	if platform != "switch_as_x" {
		return ""
	}
	var of struct {
		EntityID string `json:"entity_id"`
	}
	if json.Unmarshal(options["switch_as_x"], &of) != nil {
		return ""
	}
	return of.EntityID
}

// readGuardedDevices reads, once per decision, which devices hold an
// entity under the lock minimum: every registry entry with a device from
// config/entity_registry/list, which names no device class
// (helpers/entity_registry.py:393-425 @4bd327bcfb7), then the covers and
// valves among them through get_entries, whose extended dict does
// (:428-438), so that their class is the one Registries.registered reads.
// A failed read refuses the decision: a setting resolved without it would
// slip past the minimum.
//
// A guarded entity guards its whole device: the device, every device
// above it by parent_device_id and the composite ids of their splits are
// marked, so that a setting on the parent, on a sibling child or on
// another split of the same composite, each of whose chains holds one of
// them, is guarded too. Core calls a child device a logical part of its
// parent (helpers/device_registry.py:385-391 @4bd327bcfb7).
func (r *Registries) readGuardedDevices(ctx context.Context) error {
	if r.guardedDevices != nil {
		return nil
	}
	states, err := r.states(ctx)
	if err != nil {
		return fmt.Errorf("read the states: %w", err)
	}
	var list []struct {
		EntityID string                     `json:"entity_id"`
		DeviceID *string                    `json:"device_id"`
		Platform string                     `json:"platform"`
		Options  map[string]json.RawMessage `json:"options"`
	}
	if err := r.core.Call(ctx, "config/entity_registry/list", nil, &list); err != nil {
		return fmt.Errorf("read the entity registry: %w", err)
	}
	guarded, wraps := map[string]bool{}, map[string]bool{}
	// holds marks what a guarded entity guards beside itself: its device
	// and the switch it is made of.
	type beside struct{ device, wrapped string }
	holds := func(b beside) {
		if b.device != "" {
			guarded[b.device] = true
		}
		if b.wrapped != "" {
			wraps[b.wrapped] = true
		}
	}
	classed := map[string]beside{}
	for _, e := range list {
		b := beside{deref(e.DeviceID), wrapped(e.Platform, e.Options)}
		if b == (beside{}) {
			continue
		}
		switch domain, _, _ := strings.Cut(e.EntityID, "."); domain {
		case "lock", "alarm_control_panel":
			holds(b)
		case "cover", "valve":
			classed[e.EntityID] = b
		}
	}
	if len(classed) > 0 {
		ids := make([]string, 0, len(classed))
		for id := range classed {
			ids = append(ids, id)
		}
		slices.Sort(ids)
		var got map[string]*entry
		if err := r.core.Call(ctx, "config/entity_registry/get_entries", map[string][]string{"entity_ids": ids}, &got); err != nil {
			return fmt.Errorf("read the registry entries of covers and valves: %w", err)
		}
		for _, id := range ids {
			e, ok := got[id]
			if !ok {
				return fmt.Errorf("the registry did not answer for %s", id)
			}
			if e == nil {
				continue
			}
			t := rules.Target{Kind: rules.TargetEntity, ID: id}
			t.DeviceClass, t.RegistryClass = classes(e, states[id])
			if rules.Guarded(t) {
				holds(classed[id])
			}
		}
	}
	whole := map[string]bool{}
	for device := range guarded {
		chain, err := r.chain(device)
		if err != nil {
			err := &Unplaced{"the device of a guarded entity: " + err.Error()}
			r.guardUnread = err
			return err
		}
		for _, d := range chain {
			whole[d] = true
		}
	}
	r.guardedDevices, r.guardedWraps = whole, wraps
	return nil
}

// readGuards is readGuardedDevices for a decision over several entities: a
// guarded entity that cannot be placed fails the settings and switches
// among them, each as it is resolved (guards), and not the others.
func (r *Registries) readGuards(ctx context.Context) error {
	if r.guardUnread != nil {
		return nil //nolint:nilerr // guards returns it for the entity it concerns
	}
	err := r.readGuardedDevices(ctx)
	var unplaced *Unplaced
	if errors.As(err, &unplaced) {
		return nil
	}
	return err
}

// guards says whether marks holds one of ids: guardedDevices or
// guardedWraps, as read where id was resolved. An entity resolved without
// them is refused, never decided as unguarded. In a list they are not read
// and decide nothing, for the lock minimum holds control alone: there every
// such entity counts as guarded.
func (r *Registries) guards(marks map[string]bool, id string, ids ...string) (bool, error) {
	switch {
	case marks != nil:
		return slices.ContainsFunc(ids, func(id string) bool { return marks[id] }), nil
	case r.listing:
		return true, nil
	case r.guardUnread != nil:
		return false, r.guardUnread
	}
	return false, fmt.Errorf("what guards %s was not read for the lock minimum", id)
}

// classes are the class Core shows and, where it is another, the one the
// registry holds. The registry's is the owner's choice there, else the
// integration's; Core writes it into the state and then lets the owner's
// customize overwrite any attribute (helpers/entity.py:1178-1182,
// :1321-1327 @357c709e39a). An entity whose state gives no class shows the
// registry's.
func classes(e *entry, s state) (shown, registry string) {
	registry = deref(e.DeviceClass)
	if registry == "" {
		registry = deref(e.OriginalDeviceClass)
	}
	if s.class == "" || s.class == registry {
		return registry, ""
	}
	return s.class, registry
}

// NotHeld reports that Home Assistant does not hold what a call names: an
// area id the area registry does not hold, as the subject or as where the
// call moves an entity, or an entity without a registry entry that the call
// moves. The target returned with it is what the rules can still decide
// on, the zero target where there is none. A caller that does not know
// NotHeld treats it as any error and refuses the call; one that does lets
// the rules decide the target and refuses the call after them.
type NotHeld struct{ reason string }

func (n *NotHeld) Error() string { return n.reason }

// Placement is what a call sets that a selector reads. A nil field is not
// set by the call. An empty string clears it: for an entity's area that
// means the entity follows its device's area again.
type Placement struct {
	Area  *string
	Floor *string
}

// Entity resolves an entity. An entity without a registry entry (Core's
// answer is not_found, components/config/entity_registry.py:140-143
// @78677c03648) has only its id and the device class its state carries.
func (r *Registries) Entity(ctx context.Context, id string) (rules.Target, error) {
	return r.EntityPlaced(ctx, id, Placement{})
}

// EntityPlaced resolves an entity as it would be after a call that sets
// what the placement holds.
func (r *Registries) EntityPlaced(ctx context.Context, id string, p Placement) (rules.Target, error) {
	e, err := r.entry(ctx, id)
	switch {
	case err != nil:
		return rules.Target{}, fmt.Errorf("read the registry entry of %s: %w", id, err)
	case !e.found:
		if p.Area != nil {
			return rules.Target{}, &NotHeld{id + " has no registry entry and cannot be placed in an area"}
		}
		states, err := r.states(ctx)
		if err != nil {
			return rules.Target{}, fmt.Errorf("read the state of %s: %w", id, err)
		}
		return r.unregistered(id, states[id]), nil
	}
	states, err := r.states(ctx)
	if err != nil {
		return rules.Target{}, fmt.Errorf("read the state of %s: %w", id, err)
	}
	r.noteGrouped(id)
	if e.e.setting(id) || drives(id) {
		if err := r.readGuardedDevices(ctx); err != nil {
			return rules.Target{}, err
		}
	}
	return r.registered(id, &e.e, states[id], p)
}

// entry is the entity's registry entry as this decision read it: asked
// once, and kept with the answer that the registry holds none, which Core
// gives as not_found (components/config/entity_registry.py:140-144,
// websocket_api/const.py:38 @640ddbbc619).
func (r *Registries) entry(ctx context.Context, id string) (held, error) {
	if got, ok := r.entries[id]; ok {
		return got, nil
	}
	var e entry
	err := r.core.Call(ctx, "config/entity_registry/get", map[string]string{"entity_id": id}, &e)
	var command *hacore.CommandError
	switch {
	case errors.As(err, &command) && command.Code == "not_found":
		r.entries[id] = held{}
	case err != nil:
		return held{}, err
	default:
		r.entries[id] = held{e: e, found: true}
	}
	return r.entries[id], nil
}

// unregistered resolves an entity without a registry entry from what its
// state says; an entity without a state has nothing beyond its id.
func (r *Registries) unregistered(id string, s state) rules.Target {
	r.forwarding[id] = s.members || s.grouped
	return rules.Target{Kind: rules.TargetEntity, ID: id, DeviceClass: s.class, Password: secretText(id, s.mode)}
}

// registered resolves an entity from its registry entry and its state,
// placed as a call would leave it.
func (r *Registries) registered(id string, e *entry, s state, p Placement) (rules.Target, error) {
	t := rules.Target{Kind: rules.TargetEntity, ID: id, InRegistry: true}
	t.Integration = e.Platform
	t.EntityCategory = deref(e.EntityCategory)
	t.DeviceClass, t.RegistryClass = classes(e, s)
	t.Password = secretText(id, e.Capabilities["mode"])
	t.Labels = slices.Clone(e.Labels)
	if drives(id) {
		var err error
		if t.GuardedWrap, err = r.guards(r.guardedWraps, id, id); err != nil {
			return rules.Target{}, err
		}
	}

	// The device's area is its own, else that of the first device above it
	// that has one: a child device without an area lies in its parent's
	// (helpers/device_registry.py:5059-5080 @78677c03648). Core lets a
	// child inherit from its parent only; going further up reaches at least
	// what Core does. A label on a device above reaches the entity too, as
	// a labelled device expands to its children (helpers/target.py:332-335).
	deviceArea := ""
	if id := deref(e.DeviceID); id != "" {
		if _, ok := r.devices[id]; !ok {
			return rules.Target{}, &Unplaced{"the device " + id + " of " + t.ID + " is not in the device registry"}
		}
		chain, err := r.chain(id)
		if err != nil {
			return rules.Target{}, err
		}
		t.Devices = chain
		if e.setting(t.ID) {
			if t.GuardedDevice, err = r.guards(r.guardedDevices, t.ID, chain...); err != nil {
				return rules.Target{}, err
			}
		}
		for _, d := range chain {
			dev, ok := r.devices[d]
			if !ok {
				continue // a composite id: not a device of the registry
			}
			t.Labels = append(t.Labels, dev.Labels...)
			if deviceArea == "" {
				deviceArea = deref(dev.AreaID)
			}
		}
	}

	// The entity's own area, else its device's (helpers/target.py:382,
	// :392 @78677c03648).
	areaID := deref(e.AreaID)
	if p.Area != nil {
		areaID = *p.Area
	}
	if areaID == "" {
		areaID = deviceArea
	}
	if areaID != "" {
		a, ok := r.areas[areaID]
		switch {
		case !ok && p.Area != nil && *p.Area == areaID:
			// The call names the area: the entity is placed in it by its
			// id, with no floor and no labels of the area.
			t.Area = areaID
			t.Labels = unique(t.Labels)
			return t, &NotHeld{"there is no area " + areaID + " to place " + t.ID + " in"}
		case !ok:
			// Where the entity is now is not the call's choice. Without
			// that area's floor and labels it would slip past a rule over
			// them.
			return rules.Target{}, &Unplaced{"the area " + areaID + " of " + t.ID + " is not in the area registry"}
		}
		t.Area, t.Floor = a.ID, deref(a.FloorID)
		t.Labels = append(t.Labels, a.Labels...)
	}
	t.Labels = unique(t.Labels)
	return t, nil
}

// chain returns the device, every device above it by parent_device_id,
// and the composite ids any of them was split from. Core reaches a child
// device from its parent this way (helpers/target.py:167-176
// @78677c03648); via_device_id is not followed, as Core does not.
func (r *Registries) chain(id string) ([]string, error) {
	var out []string
	for id != "" {
		if slices.Contains(out, id) {
			return nil, &Unplaced{"the device " + id + " lies under itself"}
		}
		d, ok := r.devices[id]
		if !ok {
			return nil, &Unplaced{"the device " + id + " is not in the device registry"}
		}
		out = append(out, id)
		id = deref(d.Parent)
	}
	for _, d := range slices.Clone(out) {
		out = append(out, r.composites[d]...)
	}
	return unique(out), nil
}

// state is what the state of an entity without a registry entry says:
// its device class (helpers/entity.py:198-199 @78677c03648), and whether
// it lists members, as a group entity does in its attribute entity_id
// (components/group/switch.py:124-126, group/light.py:150-152).
type state struct {
	class   string
	members bool
	// grouped says a media player is grouped with another entity: its
	// attribute group_members (components/media_player/entity.py:728-732
	// @7cabde12812) names one beside itself. A grouped speaker runs play,
	// pause and its source on the group's coordinator
	// (components/sonos/media_player.py:192-195, :382-393, :454-480), an
	// entity the
	// rules did not decide (ADR 0025, decision 4).
	grouped bool
	// mode is the state's attribute mode as Core sent it, which a text
	// states (components/text/entity.py:57-64 @4bd327bcfb7).
	mode json.RawMessage
	// entityID and groupEntities are the attributes a group states its
	// members in, as Core sent them (Members).
	entityID, groupEntities json.RawMessage
	// hueGroup is Hue's mark of a room or a zone, is_hue_group.
	hueGroup bool
	// available says the entity has a state, and it is not unavailable.
	available bool
}

// states reads every state, by entity id, once per decision. Core has no
// command for one state, so all are read.
func (r *Registries) states(ctx context.Context) (map[string]state, error) {
	if r.read != nil {
		return r.read, nil
	}
	var states []struct {
		EntityID   string          `json:"entity_id"`
		State      json.RawMessage `json:"state"`
		Attributes struct {
			DeviceClass   json.RawMessage `json:"device_class"`
			EntityID      json.RawMessage `json:"entity_id"`
			GroupEntities json.RawMessage `json:"group_entities"`
			GroupMembers  json.RawMessage `json:"group_members"`
			IsHueGroup    json.RawMessage `json:"is_hue_group"`
			Mode          json.RawMessage `json:"mode"`
		} `json:"attributes"`
	}
	if err := r.core.Call(ctx, "get_states", nil, &states); err != nil {
		return nil, err
	}
	out := make(map[string]state, len(states))
	for i := range states {
		s := &states[i]
		out[s.EntityID] = state{
			class: text(s.Attributes.DeviceClass), members: members(s.Attributes.EntityID),
			grouped: grouped(s.EntityID, s.Attributes.GroupMembers), mode: s.Attributes.Mode,
			entityID: s.Attributes.EntityID, groupEntities: s.Attributes.GroupEntities,
			hueGroup: string(s.Attributes.IsHueGroup) == "true", available: !isString(s.State, "unavailable"),
		}
	}
	r.read = out
	return out, nil
}

// text is a JSON string's value, empty for anything else: an attribute is
// whatever an integration or the owner's customize put there, and one of
// another type must not fail the states beside it.
func text(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) != nil {
		return ""
	}
	return s
}

// members reads a state's attribute entity_id: true where it names an
// entity, and where it is there but no list, which cannot be read as none.
func members(raw json.RawMessage) bool {
	if len(raw) == 0 || string(raw) == "null" {
		return false
	}
	var ids []json.RawMessage
	return json.Unmarshal(raw, &ids) != nil || len(ids) > 0
}

// grouped reads a media player's group_members: true where it names an
// entity beside id, and where it is there but not a list of entity ids,
// which cannot be read as alone.
func grouped(id string, raw json.RawMessage) bool {
	if len(raw) == 0 || string(raw) == "null" {
		return false
	}
	var members []string
	if json.Unmarshal(raw, &members) != nil {
		return true
	}
	return slices.ContainsFunc(members, func(m string) bool { return m != id })
}

// forwardingIntegrations act on other entities when theirs is controlled:
// switch_as_x on the switch it wraps
// (switch_as_x/entity.py:141-160 @78677c03648), a template entity runs the actions the
// owner gave it (template/light.py:88, :649). A generic thermostat or
// hygrostat switches the heater, cooler or humidifier the owner gave it,
// under a context without the caller's user or none, and keeps switching
// it later from sensor events and timers
// (components/generic_thermostat/climate.py:688-729,
// components/generic_hygrostat/humidifier.py:433-463, :636-646
// @640ddbbc619; ADR 0011). A universal media player runs the owner's
// commands or the same service on whichever child is active
// (components/universal/media_player.py:227-256 @7cabde12812; ADR 0025).
// A light of the platform switch, which Core registers under "switch" when
// the switch it wraps has an entry, switches that switch
// (components/switch/light.py:44-46, :73-92;
// helpers/entity_platform.py:1136-1139); flux calls light.turn_on on
// those of the lights the owner named that are on, at once and then on a
// timer (components/flux/switch.py:98-132, :252-259); a Wake on LAN switch
// runs the owner's turn_off script (components/wake_on_lan/switch.py:135-138
// @7cabde12812). Their other service forwards nothing (flux's turn_off,
// Wake on LAN's turn_on); the list decides by entity, not by service.
var forwardingIntegrations = []string{"flux", "generic_hygrostat", "generic_thermostat", "switch", "switch_as_x", "template", "universal", "wake_on_lan"}

// forwards says whether an entity of the integration acts on others that
// are not decided: one of the list above, and a group of recipients, which
// stays refused (ADR 0055): a message cannot be taken back, and whoever
// joins the group later would get it.
func forwards(id, integration string) bool {
	return slices.Contains(forwardingIntegrations, integration) || integration == "group" && strings.HasPrefix(id, "notify.")
}

// Forwards reports whether controlling the entity acts on other entities
// that are not decided: those of the integrations above, and an entity
// without a registry entry whose state lists members. The gate controls
// none of them. A group whose members are decided with it does not count:
// Members names them.
func (r *Registries) Forwards(t rules.Target) bool {
	if t.Kind != rules.TargetEntity {
		return false
	}
	if !t.InRegistry || r.forwarding[t.ID] {
		return r.forwarding[t.ID]
	}
	return forwards(t.ID, t.Integration)
}

// AreaName is an area as the page names it: its id, which every rule and
// decision uses, and the name the owner gave it.
type AreaName struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Areas returns every area of the registry, sorted by name, then id.
func (r *Registries) Areas() []AreaName {
	out := make([]AreaName, 0, len(r.areas))
	for _, a := range r.areas {
		out = append(out, AreaName{ID: a.ID, Name: a.Name})
	}
	slices.SortFunc(out, func(a, b AreaName) int {
		if c := cmp.Compare(a.Name, b.Name); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})
	return out
}

// AreaName returns the name of the area, and false for an area the
// registry does not hold.
func (r *Registries) AreaName(id string) (string, bool) {
	a, ok := r.areas[id]
	return a.Name, ok
}

// Area resolves an area of the registry. An id the registry does not hold
// resolves to the id alone with a NotHeld error; a caller that does not
// decide by NotHeld refuses on the error and never uses that target.
func (r *Registries) Area(id string) (rules.Target, error) {
	return r.AreaPlaced(id, Placement{})
}

// AreaPlaced resolves an area as it would be after a call that sets what
// the placement holds. An empty id is an area that a call creates; an id
// the area registry does not hold resolves to the id and the placement's
// floor, with a NotHeld error.
func (r *Registries) AreaPlaced(id string, p Placement) (rules.Target, error) {
	t := rules.Target{Kind: rules.TargetArea, ID: id}
	if id != "" {
		a, ok := r.areas[id]
		if !ok {
			if p.Floor != nil {
				t.Floor = *p.Floor
			}
			return t, &NotHeld{"there is no area " + id}
		}
		t.Floor, t.Labels = deref(a.FloorID), slices.Clone(a.Labels)
	}
	if p.Floor != nil {
		t.Floor = *p.Floor
	}
	return t, nil
}

// Floor resolves a floor; a rule selects it by its id alone.
func Floor(id string) rules.Target { return rules.Target{Kind: rules.TargetFloor, ID: id} }

// Label resolves a label; a rule selects it by its id alone.
func Label(id string) rules.Target { return rules.Target{Kind: rules.TargetLabel, ID: id} }

// Statistic resolves an external statistic by its id <source>:<name>,
// from the id alone: a rule selects it by all, by its id, or by the
// integration that is its source, which Core keeps equal to the id's part
// before the colon
// (components/recorder/statistics.py:2908-2914 @357c709e39a). An id of
// another shape is an error.
func Statistic(id string) (rules.Target, error) {
	if !rules.ValidStatisticID(id) {
		return rules.Target{}, fmt.Errorf("%q is not the id of an external statistic", id)
	}
	source, _, _ := strings.Cut(id, ":")
	return rules.Target{Kind: rules.TargetStatistic, ID: id, Integration: source}, nil
}

// Dashboard resolves a dashboard by its url_path; only a rule over all
// selects it.
func Dashboard(urlPath string) rules.Target {
	return rules.Target{Kind: rules.TargetDashboard, ID: urlPath}
}

// appModel is the model of an App's device
// (components/hassio/const.py:256, coordinator.py:1122 @7cabde12812).
const appModel = "Home Assistant App"

// App resolves an App by its slug: the device registry holds a device
// with the identifier ("hassio", slug) (components/hassio/entity.py:100-102
// @7cabde12812) and the model of an App. The identifier alone would also
// take Core, the Supervisor, the host and the OS, whose devices carry
// ("hassio", "core") and the like (entity.py:145, :174, :197, :214). A
// slug the registry does not hold as an App resolves to the slug alone
// with a NotHeld error, so that the rules decide it first.
func (r *Registries) App(slug string) (rules.Target, error) {
	t := rules.Target{Kind: rules.TargetApp, ID: slug}
	for _, d := range r.devices {
		if deref(d.Model) != appModel {
			continue
		}
		for _, ident := range d.Identifiers {
			if len(ident) == 2 && isString(ident[0], "hassio") && isString(ident[1], slug) {
				return t, nil
			}
		}
	}
	return t, &NotHeld{"there is no App " + slug}
}

// selfSlug is the word by which the Supervisor names the App that asks
// (supervisor/api/apps.py:172-176 @0097bc7). Through Core it names no
// App, but it is ha-airlock's own wherever it is read so.
const selfSlug = "self"

// ErrAppUnknown reports that the slug of ha-airlock's own App is not
// known, so its boundary cannot be drawn.
var ErrAppUnknown = errors.New("the slug of ha-airlock's own App is not known")

// OwnApp reports whether the target is ha-airlock's own App. An App is,
// by its slug or by the word "self", in any case (ADR 0019, decision 6).
// An entity is where it lies on a device of the own App: a device, or a
// device above it, that carries the identifier ("hassio", slug)
// (components/hassio/entity.py:100-102 @78677c03648). Every device that
// carries it counts, not the first: linked devices share identifiers
// (components/config/device_registry.py:113-141).
func (r *Registries) OwnApp(t rules.Target) (bool, error) {
	if r.app == "" {
		return false, ErrAppUnknown
	}
	if t.Kind == rules.TargetApp {
		return strings.EqualFold(t.ID, r.app) || strings.EqualFold(t.ID, selfSlug), nil
	}
	for _, id := range t.Devices {
		for _, ident := range r.devices[id].Identifiers {
			if len(ident) == 2 && isString(ident[0], "hassio") && isString(ident[1], r.app) {
				return true, nil
			}
		}
	}
	return false, nil
}

// isString reports whether the JSON value is the string want; a value of
// another type is not.
func isString(raw json.RawMessage, want string) bool {
	var s string
	return json.Unmarshal(raw, &s) == nil && s == want
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func unique(ids []string) []string {
	var out []string
	for _, id := range ids {
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

// NewArea resolves an area a call creates, placed as the call places it.
func NewArea(p Placement) rules.Target {
	t := rules.Target{Kind: rules.TargetArea}
	if p.Floor != nil {
		t.Floor = *p.Floor
	}
	return t
}

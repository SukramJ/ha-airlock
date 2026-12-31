// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package resolve

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// The bound of what one decision reads of a group (ADR 0058): a member
// deeper than maxGroupDepth, where the group's own members are at depth 1,
// or a group of more than maxMembers in all, is not read, and the group is
// then not read whole.
const (
	maxGroupDepth = 4
	maxMembers    = 200
)

// memberShape is an entity id as Core holds it (core.py:187-190
// @54d338d0c8d): lower case, no underscore at either end of a part and no
// two in a row. Core refuses a whole command over one id of another shape.
var memberShape = regexp.MustCompile(`^[a-z0-9]+(_[a-z0-9]+)*\.[a-z0-9]+(_[a-z0-9]+)*$`)

// membership is what controlling one entity acts on beside it: every
// member down to the leaves, each once, sorted by id, and why they could
// not all be read, empty where they were.
type membership struct {
	members []rules.Target
	unread  string
}

// Members returns the entities that controlling t acts on beside t: the
// members of a group and theirs in turn, sorted by id, none for an entity
// that is no group. unread says why they could not all be read: then t
// acts on entities nobody can name, and is not controlled. Members not
// read before (ReadMembers) are unread, never none.
//
// Core states a group's members in two attributes, and four providers use
// them (all @54d338d0c8d):
//
//   - entity_id: a Hue room or zone (components/hue/v2/group.py:143-162)
//     and every platform of the integration group
//     (components/group/light.py:150-152, switch.py:124-126), only while
//     the entity is available (helpers/entity.py:1161-1167);
//   - group_entities: an entity with a Group (helpers/group.py:23-100), a
//     ZHA group (components/zha/entity.py:62-72), an MQTT entity with the
//     key group (components/mqtt/entity.py:586-587), a Hue gradient light
//     (components/hue/v2/light.py:150-157). It is a capability: written
//     while the entity is unavailable too, and kept in the registry entry
//     (helpers/entity.py:1152-1159, :1260-1299).
//
// They are read for every registered entity, whoever provides it.
func (r *Registries) Members(t rules.Target) (members []rules.Target, unread string) {
	if t.Kind != rules.TargetEntity || !t.InRegistry {
		// One without an entry is not controlled at all (ADR 0011).
		return nil, ""
	}
	m, ok := r.groups[t.ID]
	if !ok {
		return nil, "its members were not read for this decision"
	}
	return m.members, m.unread
}

// ReadMembers reads, for each entity, the members Members then returns. An
// error is a read Home Assistant did not answer; what it answered and
// cannot be read as members is the entity's own unread.
func (r *Registries) ReadMembers(ctx context.Context, ids []string) error {
	if _, err := r.states(ctx); err != nil {
		return fmt.Errorf("read the states: %w", err)
	}
	seen := map[string]bool{}
	for next, depth := ids, 0; len(next) > 0 && depth <= maxGroupDepth; depth++ {
		if err := r.readEntries(ctx, next); err != nil {
			return err
		}
		found := map[string]bool{}
		for _, id := range next {
			seen[id] = true
			named, _ := r.membersOf(id)
			for _, m := range named {
				found[m] = true
			}
		}
		maps.DeleteFunc(found, func(id string, _ bool) bool { return seen[id] })
		next = slices.Sorted(maps.Keys(found))
	}
	for id := range seen {
		if h := r.entries[id]; h.found && (h.e.setting(id) || drives(id)) {
			if err := r.readGuardedDevices(ctx); err != nil {
				return err
			}
			break
		}
	}
	if r.groups == nil {
		r.groups = make(map[string]membership, len(ids))
	}
	for _, id := range ids {
		w := walk{r: r, seen: map[string]bool{id: true}}
		w.visit(id, []string{id})
		slices.SortFunc(w.out.members, func(a, b rules.Target) int { return strings.Compare(a.ID, b.ID) })
		r.groups[id] = w.out
	}
	return nil
}

// readEntries reads the registry entries not read yet, in one command.
func (r *Registries) readEntries(ctx context.Context, ids []string) error {
	var missing []string
	for _, id := range ids {
		if _, ok := r.entries[id]; !ok {
			missing = append(missing, id)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	var got map[string]*entry
	if err := r.core.Call(ctx, "config/entity_registry/get_entries", map[string][]string{"entity_ids": missing}, &got); err != nil {
		return fmt.Errorf("read the registry entries of a group's members: %w", err)
	}
	for _, id := range missing {
		e, ok := got[id]
		switch {
		case !ok:
			return fmt.Errorf("the registry did not answer for %s", id)
		case e == nil:
			r.entries[id] = held{}
		default:
			r.entries[id] = held{e: *e, found: true}
		}
	}
	return nil
}

// walk is one reading down a group's members.
type walk struct {
	r    *Registries
	seen map[string]bool
	out  membership
}

// stop notes why the members are not read whole, the first reason only.
// The walk goes on: a member the rules deny is still found.
func (w *walk) stop(why string) {
	if w.out.unread == "" {
		w.out.unread = why
	}
}

// visit adds what id acts on, id being the last of path.
func (w *walk) visit(id string, path []string) {
	named, unread := w.r.membersOf(id)
	if unread != "" {
		w.stop(id + " " + unread)
	}
	for _, m := range named {
		if slices.Contains(path, m) {
			// A gradient light and its segment name each other.
			if !w.r.segmentOf(m, id) && !w.r.segmentOf(id, m) {
				w.stop(id + " holds " + m + ", which holds it")
			}
			continue
		}
		if w.seen[m] {
			continue
		}
		switch {
		case len(path) > maxGroupDepth:
			w.stop(m + " is a member deeper than " + strconv.Itoa(maxGroupDepth) + " groups")
			return
		case len(w.out.members) >= maxMembers:
			w.stop("it holds more than " + strconv.Itoa(maxMembers) + " members")
			return
		}
		w.seen[m] = true
		t, why := w.r.member(m)
		if why != "" {
			w.stop("its member " + m + " " + why)
			continue
		}
		w.out.members = append(w.out.members, t)
		w.visit(m, append(slices.Clone(path), m))
	}
}

// member resolves a member as a call that names it does, or says why it
// cannot be. A disabled member has an entry and no state: its integration
// still switches it, and the entry is all the rules read.
func (r *Registries) member(id string) (t rules.Target, why string) {
	h, read := r.entries[id]
	s, live := r.read[id]
	switch {
	case !read:
		return t, "was not read"
	case !h.found && !live:
		return t, "is not known to Home Assistant"
	case runsOthers(id):
		return t, "runs configuration, which is read only where it is run itself"
	case !h.found:
		return r.unregistered(id, s), ""
	}
	r.noteGrouped(id)
	t, err := r.registered(id, &h.e, s, Placement{})
	if err != nil {
		return t, "cannot be placed: " + err.Error()
	}
	return t, ""
}

// noteGrouped notes whether a registered media player is grouped with
// another.
func (r *Registries) noteGrouped(id string) {
	if strings.HasPrefix(id, "media_player.") {
		r.forwarding[id] = r.read[id].grouped
	}
}

// runsOthers says whether an entity acts through its configuration, which
// the gate reads at the call (ADR 0026): a scene's entity_id names what it
// sets, and is decided there.
func runsOthers(id string) bool {
	domain, _, _ := strings.Cut(id, ".")
	return domain == "scene" || domain == "script" || domain == "automation"
}

const (
	// hueGroup and hueSegment are the translation keys of a Hue room or
	// zone and of one segment of a gradient light, which the registry entry
	// keeps while the entity is unavailable (components/hue/v2/group.py:87-92,
	// light.py:374-378, helpers/entity_registry.py:423 @54d338d0c8d).
	hueGroup   = "hue_grouped_light"
	hueSegment = "gradient_segment"
)

// membersOf is what the entity itself names as its members, sorted, and
// why they are not all of them. Everything Home Assistant states counts:
// the state's two attributes and the capability in the registry entry
// together. An entity is known for a group by one of them being there, by
// its integration being group, or by Hue's marks of a room; one known for
// a group that names no member is not read whole. An entity of an
// integration that forwards is left to Forwards.
func (r *Registries) membersOf(id string) (ids []string, unread string) {
	h, s := r.entries[id], r.read[id]
	if !h.found || runsOthers(id) || forwards(id, h.e.Platform) {
		return nil, ""
	}
	group := h.e.Platform == "group"
	for _, raw := range []json.RawMessage{s.entityID, s.groupEntities, h.e.Capabilities["group_entities"]} {
		if len(raw) == 0 {
			continue
		}
		group = true
		named, ok := entityIDs(raw)
		if !ok {
			unread = "states members that are not a list of entity ids"
		}
		if len(named) > maxMembers {
			named, unread = named[:maxMembers], "names more than "+strconv.Itoa(maxMembers)+" members"
		}
		ids = append(ids, named...)
	}
	if h.e.Platform == "hue" && strings.HasPrefix(id, "light.") {
		switch key := deref(h.e.TranslationKey); {
		case key == hueGroup, s.hueGroup:
			group = true
		case key == hueSegment:
			// On, off and brightness of a segment are the whole light's
			// (components/hue/v2/light.py:367-446 @54d338d0c8d).
			group = true
			ids = append(ids, r.lightOf(id)...)
		case key == "" && !s.available && h.e.DeviceID == nil:
			// Of the first bridge generation, which has no translation key:
			// a room names no members, says what it is in its state only
			// and has no device, which a lamp always has
			// (components/hue/v1/light.py:515-526, :636-641 @54d338d0c8d).
			return nil, "is not available, and has no device as a lamp has: a room of a Hue bridge"
		}
	}
	if group && len(ids) == 0 && unread == "" {
		unread = "is a group, and Home Assistant states none of its members"
	}
	slices.Sort(ids)
	return slices.Compact(ids), unread
}

// entityIDs reads a list of entity ids: those in it, and false where it
// holds anything else or is no list, null among them.
func entityIDs(raw json.RawMessage) (ids []string, whole bool) {
	var items []json.RawMessage
	if json.Unmarshal(raw, &items) != nil || items == nil {
		return nil, false
	}
	whole = true
	for _, item := range items {
		if id := text(item); memberShape.MatchString(id) {
			ids = append(ids, id)
		} else {
			whole = false
		}
	}
	return ids, whole
}

// lightOf is the gradient light a Hue segment belongs to: the one whose
// group_entities name the segment.
func (r *Registries) lightOf(segment string) []string {
	if r.lights == nil {
		r.lights = map[string][]string{}
		for id := range r.read {
			if len(r.read[id].groupEntities) == 0 || !memberShape.MatchString(id) {
				continue
			}
			named, _ := entityIDs(r.read[id].groupEntities)
			for _, m := range named {
				r.lights[m] = append(r.lights[m], id)
			}
		}
	}
	return r.lights[segment]
}

// segmentOf says whether segment is a segment of the Hue light.
func (r *Registries) segmentOf(segment, light string) bool {
	e := r.entries[segment].e
	return e.Platform == "hue" && deref(e.TranslationKey) == hueSegment && slices.Contains(r.lightOf(segment), light)
}

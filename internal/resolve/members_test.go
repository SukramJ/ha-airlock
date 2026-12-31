// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package resolve_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// grouped is house() with further entities: each an entry's platform, the
// rest of the entry and the state's attributes, no state where they are
// empty.
type grouped struct{ platform, entry, attributes string }

func homeOf(t *testing.T, entities map[string]grouped) *home {
	t.Helper()
	h := house()
	var states []json.RawMessage
	if err := json.Unmarshal([]byte(h.lists["get_states"]), &states); err != nil {
		t.Fatal(err)
	}
	for id, e := range entities {
		if e.platform != "" {
			more := ""
			if e.entry != "" {
				more = "," + e.entry
			}
			h.entities[id] = `{"device_id":null,"area_id":null,"labels":[],"platform":"` + e.platform + `"` + more + `}`
		}
		if e.attributes != "" {
			states = append(states, json.RawMessage(`{"entity_id":"`+id+`","state":"on","attributes":`+e.attributes+`}`))
		}
	}
	raw, err := json.Marshal(states)
	if err != nil {
		t.Fatal(err)
	}
	h.lists["get_states"] = string(raw)
	return h
}

// membersOf reads the members of id as the gate does, and holds that the
// page's snapshot reads the same.
func membersOf(t *testing.T, h *home, id string) (ids []string, unread string) {
	t.Helper()
	ctx := context.Background()
	r := read(t, h, "")
	target, err := r.Entity(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.ReadMembers(ctx, []string{id}); err != nil {
		t.Fatal(err)
	}
	members, unread := r.Members(target)
	for i := range members {
		ids = append(ids, members[i].ID)
	}
	s := snapshot(t, h, "", []string{id})
	if err := s.ReadMembers(ctx, []string{id}); err != nil {
		t.Fatal(err)
	}
	same, why := s.Members(target)
	if why != unread || !slices.EqualFunc(same, members, equal) {
		t.Errorf("the snapshot reads %+v, %q; the registries %+v, %q", same, why, members, unread)
	}
	return ids, unread
}

func lists(attribute string, ids ...string) string {
	raw, _ := json.Marshal(map[string][]string{attribute: append([]string{}, ids...)})
	return string(raw)
}

// The members of a group are read down to the leaves, from each attribute
// Core states them in and from the registry entry's capability, whichever
// integration provides the group.
func TestMembersAreReadDownToTheLeaves(t *testing.T) {
	t.Parallel()
	const room, segment = `"translation_key":"hue_grouped_light"`, `"translation_key":"gradient_segment"`
	lamp := grouped{platform: "demo", attributes: `{}`}
	home := map[string]grouped{
		"light.a": lamp, "light.b": lamp, "light.c": lamp,
		"light.off":        {platform: "demo"}, // disabled: an entry and no state
		"light.room":       {platform: "hue", entry: room, attributes: lists("entity_id", "light.b", "light.a")},
		"light.zigbee":     {platform: "zha", attributes: lists("group_entities", "light.a", "light.off")},
		"light.capability": {platform: "mqtt", entry: `"capabilities":` + lists("group_entities", "light.a")},
		"light.both":       {platform: "mqtt", entry: `"capabilities":` + lists("group_entities", "light.a"), attributes: lists("group_entities", "light.b")},
		"light.house":      {platform: "group", attributes: lists("entity_id", "light.room", "light.c", "light.zigbee")},
		"light.strip":      {platform: "hue", entry: `"translation_key":"hue_light"`, attributes: lists("group_entities", "light.s1", "light.s2")},
		"light.s1":         {platform: "hue", entry: segment, attributes: `{}`},
		"light.s2":         {platform: "hue", entry: segment, attributes: `{}`},
		"light.over_strip": {platform: "group", attributes: lists("entity_id", "light.strip")},
		// A lamp of the first bridge generation out of reach: it has a
		// device, which a room never has.
		"light.v1_lamp": {platform: "hue", entry: `"device_id":"plug"`},
		"scene.evening": {platform: "homeassistant", attributes: lists("entity_id", "light.a")},
	}
	for id, want := range map[string][]string{
		"light.a": nil, "light.off": nil, "light.v1_lamp": nil,
		"light.room":       {"light.a", "light.b"},
		"light.zigbee":     {"light.a", "light.off"},
		"light.capability": {"light.a"},
		"light.both":       {"light.a", "light.b"},
		// light.a is in both groups of the house, and counts once.
		"light.house": {"light.a", "light.b", "light.c", "light.off", "light.room", "light.zigbee"},
		// A gradient light and its segments are one lamp: switching any of
		// them switches all.
		"light.strip":      {"light.s1", "light.s2"},
		"light.s1":         {"light.s2", "light.strip"},
		"light.over_strip": {"light.s1", "light.s2", "light.strip"},
		// What a scene sets is decided by its content.
		"scene.evening": nil,
	} {
		if got, unread := membersOf(t, homeOf(t, home), id); !slices.Equal(got, want) || unread != "" {
			t.Errorf("%s: %v, unread %q; want %v", id, got, unread, want)
		}
	}
}

// A group whose members cannot all be told says why, and still gives those
// that can, so that a member the rules deny refuses it.
func TestAGroupThatCannotBeReadWholeSaysWhy(t *testing.T) {
	t.Parallel()
	const room = `"translation_key":"hue_grouped_light"`
	many := make([]string, 201)
	for i := range many {
		many[i] = fmt.Sprintf("light.m%d", i)
	}
	entities := map[string]grouped{
		"light.a":        {platform: "demo", attributes: `{}`},
		"light.unloaded": {platform: "group"},
		"light.gone":     {platform: "group", attributes: `{}`},
		"light.room":     {platform: "hue", entry: room, attributes: `{}`},
		"light.old_room": {platform: "hue", attributes: `{"is_hue_group":true}`},
		"light.old_away": {platform: "hue"},
		"light.lost":     {platform: "hue", entry: `"translation_key":"gradient_segment"`, attributes: `{}`},
		"light.empty":    {platform: "zha", attributes: lists("group_entities")},
		"light.null":     {platform: "zha", attributes: `{"group_entities":null}`},
		"light.text":     {platform: "vendor", attributes: `{"entity_id":"light.a"}`},
		"light.mixed":    {platform: "vendor", attributes: `{"entity_id":["light.a",7,"Light.B","light.a__b"]}`},
		"light.many":     {platform: "group", attributes: lists("entity_id", many...)},
		"light.unknown":  {platform: "group", attributes: lists("entity_id", "light.a", "light.nowhere")},
		"light.script":   {platform: "group", attributes: lists("entity_id", "light.a", "script.x")},
		"script.x":       {platform: "script", attributes: `{}`},
		"light.self":     {platform: "group", attributes: lists("entity_id", "light.a", "light.self")},
		"light.ring1":    {platform: "group", attributes: lists("entity_id", "light.a", "light.ring2")},
		"light.ring2":    {platform: "group", attributes: lists("entity_id", "light.ring1")},
		"light.over":     {platform: "group", attributes: lists("entity_id", "light.a", "light.gone")},
		"light.d5":       {platform: "group", attributes: lists("entity_id", "light.a")},
		"light.unplaced": {platform: "group", attributes: lists("entity_id", "light.a", "light.astray")},
		"light.astray":   {platform: "demo", entry: `"device_id":"nowhere"`, attributes: `{}`},
	}
	for i := range 5 {
		entities[fmt.Sprintf("light.d%d", i)] = grouped{platform: "group", attributes: lists("entity_id", fmt.Sprintf("light.d%d", i+1))}
	}
	for id, want := range map[string]struct{ why, member string }{
		"light.unloaded": {why: "none of its members"}, "light.gone": {why: "none of its members"}, "light.room": {why: "none of its members"},
		"light.old_room": {why: "none of its members"}, "light.old_away": {why: "not available"}, "light.lost": {why: "none of its members"},
		"light.empty": {why: "none of its members"}, "light.null": {why: "not a list"},
		"light.text": {why: "not a list"}, "light.mixed": {"not a list", "light.a"}, "light.many": {why: "more than 200"},
		"light.unknown": {"light.nowhere is not known", "light.a"}, "light.script": {"script.x runs configuration", "light.a"},
		"light.self": {"which holds it", "light.a"}, "light.ring1": {"which holds it", "light.a"},
		"light.over": {"light.gone is a group", "light.a"}, "light.d0": {"deeper than 4", "light.d4"},
		"light.unplaced": {"cannot be placed", "light.a"},
	} {
		got, unread := membersOf(t, homeOf(t, entities), id)
		if !strings.Contains(unread, want.why) || want.member != "" && !slices.Contains(got, want.member) {
			t.Errorf("%s: %v, unread %q; want %q and %s", id, got, unread, want.why, want.member)
		}
	}
}

// Members nobody read are not taken for none, and a read Home Assistant
// did not answer is an error.
func TestMembersThatWereNotReadAreNotNone(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	group := map[string]grouped{
		"light.all": {platform: "group", attributes: lists("entity_id", "light.a")},
		"light.a":   {platform: "demo", attributes: `{}`},
	}
	h := homeOf(t, group)
	r := read(t, h, "")
	target, err := r.Entity(ctx, "light.all")
	if err != nil {
		t.Fatal(err)
	}
	if members, unread := r.Members(target); unread == "" {
		t.Errorf("read without ReadMembers: %v", members)
	}
	h.fail = map[string]error{"config/entity_registry/get_entries": errors.New("down")}
	if err := r.ReadMembers(ctx, []string{"light.all"}); err == nil {
		t.Error("members were read while the registry did not answer")
	}
	h.fail, h.unanswered = nil, []string{"light.a"}
	if err := r.ReadMembers(ctx, []string{"light.all"}); err == nil {
		t.Error("a member the registry did not answer for was passed over")
	}
}

// A member is resolved as a call that names it: with its device, its area
// and what puts it under the lock minimum.
func TestAMemberIsResolvedAsItIsNamed(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	h := homeOf(t, map[string]grouped{
		"switch.both":   {platform: "group", attributes: lists("entity_id", "switch.plug", "switch.behind")},
		"switch.behind": {platform: "demo", attributes: `{}`},
	})
	h.lists["config/entity_registry/list"] = `[{"entity_id":"lock.door","platform":"switch_as_x","device_id":null,"options":{"switch_as_x":{"entity_id":"switch.behind"}}}]`
	r := read(t, h, "")
	target, err := r.Entity(ctx, "switch.both")
	if err != nil {
		t.Fatal(err)
	}
	if err := r.ReadMembers(ctx, []string{"switch.both"}); err != nil {
		t.Fatal(err)
	}
	members, unread := r.Members(target)
	want, err := r.Entity(ctx, "switch.plug")
	if err != nil {
		t.Fatal(err)
	}
	if unread != "" || len(members) != 2 || !rules.Guarded(members[0]) || !equal(members[1], want) || want.Area != "hallway" {
		t.Fatalf("%+v, %q", members, unread)
	}
}

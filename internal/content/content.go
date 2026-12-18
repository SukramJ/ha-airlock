// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package content reads configuration that acts — a scene and a script now;
// automations later — and says which entities it names, or refuses it
// (ADR 0008, The rule this ADR adds). It is pure: no I/O, no rules. The
// gate decides the entities it returns by the owner's rules; what this
// package cannot read is refused, never passed on.
//
// It reads the state a write would leave, never the arguments of a call:
// an update that changes a scene's name alone still posts the whole scene,
// so the whole scene is what is checked.
package content

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Named are the entities a configuration names, by the class they are
// decided for, each once, sorted.
type Named struct {
	// Control are the entities the configuration acts on: the targets of
	// a service call, the entities of a scene.
	Control []string
	// Read are the entities the configuration reads without acting on
	// them: the entities of a condition. An entity may be in both.
	Read []string
	// Places holds, for every entity and use, the first place that names
	// it that way, for a refusal the gate gives.
	Places Places
	// Calls are the scenes, scripts and automations the configuration
	// calls, each called entity also in Control: what they do is read by
	// the gate, which alone reads Home Assistant (ADR 0029). Only the
	// …Calling reads return calls; the others refuse them. One per entity
	// and service, at its first place, sorted by entity and service.
	Calls []Call
	// Sources are the sources the configuration selects on a media
	// player, each player also in Control: whether the player lists the
	// source is answered by the gate from the player's state, as the
	// control tool's is (ADR 0030). Only the …Calling reads return
	// sources, and Scene, whose media player may carry a source
	// (ADR 0031); the others refuse media_player.select_source. One per
	// player and source, at its first place, sorted by player and source.
	Sources []Source
	// Options are the options a scene sets on a dropdown helper, each
	// helper also in Control: whether they equal the helper's own is
	// answered by the gate (ADR 0032). Only Scene returns them. One per
	// helper, sorted by helper.
	Options []Options
}

// Source is a source a script or an automation selects on a media player
// with media_player.select_source (ADR 0030), or a scene sets as a media
// player's attribute (ADR 0031).
type Source struct {
	// Entity is the player: media_player.x.
	Entity string
	// Of is the list the value is answered from: "" for the player's
	// source_list, SoundMode for its sound_mode_list (ADR 0034, M4). A
	// sound mode is never answered from the source list.
	Of string
	// Source is the source as written, a literal: a template is refused
	// before it is read.
	Source string
	// Place is the first place the source stands, the source's own value.
	Place string
}

// SoundMode is the Of of a sound mode: answered from the player's
// sound_mode_list (ADR 0034).
const SoundMode = "sound_mode"

// SameSource says whether a and b select the same value from the same
// list on the same player.
func SameSource(a, b Source) bool {
	return a.Entity == b.Entity && a.Of == b.Of && a.Source == b.Source
}

// CompareSource orders sources by player, list and value.
func CompareSource(a, b Source) int {
	return cmp.Or(strings.Compare(a.Entity, b.Entity), strings.Compare(a.Of, b.Of), strings.Compare(a.Source, b.Source))
}

// Call is a call of a scene, a script or an automation by a script or an
// automation (ADR 0029).
type Call struct {
	// Entity is the entity called: scene.x, script.x or automation.x.
	Entity string
	// Service is the service it is called with, domain.service; the scene
	// step is scene.turn_on, which Core calls for it.
	Service string
	// Place is the first place the call stands.
	Place string
}

// Places are the first place of every entity, by the use it is named for.
// An entity a trigger reads and an action targets has two: a refusal for
// control names the target, not the trigger.
type Places struct {
	// Control holds the first place an entity of Named.Control is acted on.
	Control map[string]string
	// Read holds the first place an entity of Named.Read is read.
	Read map[string]string
}

// newPlaces returns empty places for both uses.
func newPlaces() Places {
	return Places{Control: map[string]string{}, Read: map[string]string{}}
}

// Refusal says where a configuration cannot be read and why.
type Refusal struct {
	// Place is the path to the value, such as entities["light.x"].
	Place string
	// Reason is why it is refused.
	Reason string
}

func (r *Refusal) Error() string {
	if r.Place == "" {
		return r.Reason
	}
	return r.Place + ": " + r.Reason
}

// entityID is an entity id as Core stores it: domain and object id in
// lower case, with no comma and no space (ADR 0008, Throughout the
// configuration).
var entityID = regexp.MustCompile(`^[a-z0-9_]{1,64}\.[a-z0-9_]{1,128}$`)

// entityLike is every string Core may read as an entity id: its own test
// (VALID_ENTITY_ID, core.py:189 @cb180946f06) has no length bound and Python's \d takes
// digits of every script. A string of this form that is not of entityID's
// form is refused where Core may read it as an entity, never passed as a
// literal.
var entityLike = regexp.MustCompile(`^[\p{Nd}a-z_]+\.[\p{Nd}a-z_]+$`)

// indirect are the domains whose entities act through configuration the
// check did not read: a script's or an automation's actions, a scene's
// entities, a group's members (ADR 0008, decision 5).
var indirect = []string{"script", "automation", "scene", "group"}

// sceneKeys are the keys of a scene's configuration
// (components/homeassistant/scene.py:97-105 @78677c03648).
var sceneKeys = []string{"id", "name", "icon", "entities", "metadata"}

// Scene reads a scene's configuration as a write would leave it. Each
// entity of the scene is one the scene acts on: activating it reproduces
// the stated state through the entity's domain (ADR 0008, Scenes). It
// refuses:
//
//   - a value that is not an object, or a key beyond id, name, icon,
//     entities and metadata;
//   - entities that is not an object;
//   - an entity id that is not domain.object_id in lower case;
//   - an entity of script, automation, scene or group;
//   - a state that is neither a string nor a boolean, given alone or as
//     the state key of an object;
//   - a template, anywhere: in a key or a value, attributes and metadata
//     included;
//   - an entity of a domain Core may reproduce through an integration the
//     check has not read (reproduceTable, unreproduced);
//   - a state or an attribute Core reproduces through a service no tool
//     calls, or with a key of its data no tool sends, or an attribute
//     whose value is not of the kind the tool sends (ADR 0032).
//
// A media player's source is returned in Named.Sources, for the gate to
// answer from the player's list, as the tool's is (ADR 0031); a dropdown
// helper's options in Named.Options, for the gate to answer from the
// helper's own list (ADR 0032).
//
// What a rule decides — the lock minimum, an entity Home Assistant does not
// know — is the gate's, which reads the registries.
func Scene(after json.RawMessage) (Named, *Refusal) {
	top, err := object(after)
	if err != nil {
		return Named{}, &Refusal{Reason: "the scene is not a JSON object"}
	}
	keys := sortedKeys(top)
	for _, key := range keys {
		if !slices.Contains(sceneKeys, key) {
			return Named{}, &Refusal{Place: strconv.Quote(key), Reason: "a scene has no such key; it has " + strings.Join(sceneKeys, ", ")}
		}
	}
	if r := noTemplate("", after); r != nil {
		return Named{}, r
	}
	raw, ok := top["entities"]
	if !ok {
		return Named{}, &Refusal{Place: "entities", Reason: "a scene needs its entities"}
	}
	entities, err := object(raw)
	if err != nil {
		return Named{}, &Refusal{Place: "entities", Reason: "the entities are not an object of entity ids"}
	}
	named := Named{Places: newPlaces()}
	for _, id := range sortedKeys(entities) {
		place := "entities[" + strconv.Quote(id) + "]"
		if !entityID.MatchString(id) {
			return Named{}, &Refusal{Place: place, Reason: "not an entity id of the form domain.object_id in lower case"}
		}
		if domain, _, _ := strings.Cut(id, "."); slices.Contains(indirect, domain) {
			return Named{}, &Refusal{Place: place, Reason: "an entity of the domain " + domain + " acts on configuration the check does not read"}
		}
		if r := sceneState(place, entities[id]); r != nil {
			return Named{}, r
		}
		facts, r := sceneEntry(id, place, entities[id])
		if r != nil {
			return Named{}, r
		}
		named.Sources = append(named.Sources, facts.sources...)
		if facts.options != nil {
			named.Options = append(named.Options, *facts.options)
		}
		named.Control = append(named.Control, id)
		named.Places.Control[id] = place
	}
	return named, nil
}

// sceneState checks one entity's entry: a state, or an object of a state
// and attributes. Core refuses any other state
// (components/homeassistant/scene.py:44-68 @78677c03648).
func sceneState(place string, raw json.RawMessage) *Refusal {
	value := raw
	if fields, err := object(raw); err == nil {
		state, ok := fields["state"]
		if !ok {
			return &Refusal{Place: place, Reason: "the entry has no state"}
		}
		value, place = state, place+".state"
	}
	switch kind(value) {
	case '"', 't', 'f':
		return nil
	}
	return &Refusal{Place: place, Reason: "a state is a string or a boolean"}
}

// sceneEntry checks one entity's entry, which sceneState has read, by
// what Core's reproduce calls for it (reproduceEntry).
func sceneEntry(id, place string, raw json.RawMessage) (entryFacts, *Refusal) {
	domain, _, _ := strings.Cut(id, ".")
	stateRaw, statePlace, attrs := raw, place, map[string]json.RawMessage(nil)
	if fields, err := object(raw); err == nil {
		stateRaw, statePlace, attrs = fields["state"], place+".state", fields
		delete(attrs, "state")
	}
	state, _ := sceneStateText(stateRaw)
	return reproduceEntry(id, domain, place, statePlace, state, attrs)
}

// templateMarks start a template in Core
// (helpers/template/__init__.py:202-206 @78677c03648).
var templateMarks = []string{"{{", "{%", "{#"}

// noTemplate refuses a string that holds a template, at any depth, in a
// key or a value. place is the path to raw.
func noTemplate(place string, raw json.RawMessage) *Refusal {
	return eachString(place, raw, child, refuseTemplate)
}

// refuseTemplate is the visit of noTemplate: a key or a value that holds a
// template is refused where it stands.
func refuseTemplate(place, s string, _ bool) *Refusal {
	if isTemplate(s) {
		return &Refusal{Place: place, Reason: "a template is not accepted"}
	}
	return nil
}

// eachString calls visit for every key (key true) and every string value
// under raw, at any depth, in key order, with its place; the first refusal
// ends the walk. at writes the place of a key below a place, so each kind
// of configuration names its places in its own notation.
func eachString(place string, raw json.RawMessage, at func(place, key string) string, visit func(place, s string, key bool) *Refusal) *Refusal {
	switch kind(raw) {
	case '"':
		var s string
		if json.Unmarshal(raw, &s) != nil {
			return &Refusal{Place: place, Reason: "not a JSON string"}
		}
		return visit(place, s, false)
	case '{':
		fields, err := object(raw)
		if err != nil {
			return &Refusal{Place: place, Reason: "not a JSON object"}
		}
		for _, key := range sortedKeys(fields) {
			below := at(place, key)
			if r := visit(below, key, true); r != nil {
				return r
			}
			if r := eachString(below, fields[key], at, visit); r != nil {
				return r
			}
		}
	case '[':
		var items []json.RawMessage
		if json.Unmarshal(raw, &items) != nil {
			return &Refusal{Place: place, Reason: "not a JSON list"}
		}
		for i, item := range items {
			if r := eachString(index(place, i), item, at, visit); r != nil {
				return r
			}
		}
	}
	return nil
}

// index is the path to the item i of the list at place.
func index(place string, i int) string {
	return place + "[" + strconv.Itoa(i) + "]"
}

func isTemplate(s string) bool {
	return slices.ContainsFunc(templateMarks, func(mark string) bool { return strings.Contains(s, mark) })
}

// child is the path to the key of the object at place: a bare key at the
// top, a quoted one below.
func child(place, key string) string {
	if place == "" {
		return key
	}
	return place + "[" + strconv.Quote(key) + "]"
}

// object decodes a JSON object; a value of another kind is an error, and
// so is a key given twice, which a decoder would resolve silently.
func object(raw json.RawMessage) (map[string]json.RawMessage, error) {
	if kind(raw) != '{' {
		return nil, errors.New("not an object")
	}
	if err := uniqueKeys(raw); err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	return fields, nil
}

// uniqueKeys refuses an object that holds a key twice: the check would
// read the last, Core might read another.
func uniqueKeys(raw json.RawMessage) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if _, err := dec.Token(); err != nil {
		return err
	}
	seen := map[string]bool{}
	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			return err
		}
		key, _ := token.(string)
		if seen[key] {
			return fmt.Errorf("the key %q is given twice", key)
		}
		seen[key] = true
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			return err
		}
	}
	return nil
}

func sortedKeys(fields map[string]json.RawMessage) []string {
	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

// kind is the first byte of a JSON value: '{', '[', '"', 't', 'f', 'n' or
// a digit or '-'; 0 for nothing.
func kind(raw json.RawMessage) byte {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return 0
	}
	return trimmed[0]
}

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
}

// Source is a source a script or an automation selects on a media player
// with media_player.select_source (ADR 0030), or a scene sets as a media
// player's attribute (ADR 0031).
type Source struct {
	// Entity is the player: media_player.x.
	Entity string
	// Source is the source as written, a literal: a template is refused
	// before it is read.
	Source string
	// Place is the first place the source stands, the source's own value.
	Place string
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
//   - on a media player, an attribute Core reproduces through a service
//     no tool calls (mediaAttributes), or one whose value is not of the
//     kind the tool sends.
//
// A media player's source is returned in Named.Sources, for the gate to
// answer from the player's list, as the tool's is (ADR 0031).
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
		if domain, _, _ := strings.Cut(id, "."); domain == "media_player" {
			source, r := mediaPlayerEntry(place, entities[id])
			if r != nil {
				return Named{}, r
			}
			if source != nil {
				named.Sources = append(named.Sources, Source{Entity: id, Source: *source, Place: place + ".source"})
			}
		}
		named.Control = append(named.Control, id)
		named.Places.Control[id] = place
	}
	return named, nil
}

// mediaAttributes are the attributes Core's reproduce of a media player
// acts on, each with the service it calls for it
// (components/media_player/reproduce_state.py:27-34, :93-142
// @4bd327bcfb7; the names are components/media_player/const.py:164-187).
// Core ignores every other attribute. An attribute is read as the key of
// the same name in the service's data among knownServices: a scene sets
// what a script may call, no more (ADR 0031). Its state maps only to
// services the tools call (reproduce_state.py:67-84, :145-156).
var mediaAttributes = map[string]string{
	"source":             selectSource,
	"sound_mode":         "media_player.select_sound_mode",
	"volume_level":       "media_player.volume_set",
	"is_volume_muted":    "media_player.volume_mute",
	"media_content_type": "media_player.play_media",
	"media_content_id":   "media_player.play_media",
}

// mediaPlayerEntry checks a media player's attributes in a scene and
// returns the source it sets, if any. The attributes are refused whatever
// the state, though Core applies none to a player turned off
// (reproduce_state.py:67-71): a later edit of the state alone would make
// them act.
func mediaPlayerEntry(place string, raw json.RawMessage) (*string, *Refusal) {
	if kind(raw) != '{' {
		// A state alone: sceneState has read it.
		return nil, nil
	}
	fields, err := object(raw)
	if err != nil {
		return nil, &Refusal{Place: place, Reason: "the entry is not an object of a state and attributes"}
	}
	var source *string
	for _, key := range sortedKeys(fields) {
		service, ok := mediaAttributes[key]
		if !ok {
			continue
		}
		at := place + "." + key
		of, known := knownServices[service][key]
		if !known {
			return nil, &Refusal{Place: at, Reason: "no tool of ha-airlock calls " + service + ", which Home Assistant calls for this attribute"}
		}
		value := fields[key]
		switch of {
		case numberValue:
			if !isNumber(kind(value)) {
				return nil, &Refusal{Place: at, Reason: "the value is a JSON number, as the control tool sends it"}
			}
		case sourceValue:
			var s string
			if kind(value) != '"' || json.Unmarshal(value, &s) != nil {
				return nil, &Refusal{Place: at, Reason: "the source is a JSON string, as the control tool sends it"}
			}
			source = &s
		default:
			// A kind a scene's attribute is not read as: fail closed.
			return nil, &Refusal{Place: at, Reason: "this attribute is not read in a scene"}
		}
	}
	return source, nil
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

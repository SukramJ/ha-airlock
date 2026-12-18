// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/phrase"
)

// readFacts reads what the tool's sentence needs beside its arguments, at
// this call, through the core the preflight reads with: never the tool's
// own confined connection, so that a tool states what it does from what
// the gate read and cannot send the read itself. A fact that cannot be
// read, or is not one the server knows, is an error: no sentence is said
// with a guessed unit. named are the entities the rules decided; a fact
// about an entity is read about those only.
func readFacts(ctx context.Context, core catalog.Core, reads catalog.Fact, named []string) (catalog.Facts, error) {
	var facts catalog.Facts
	switch reads {
	case 0:
		return facts, nil
	case catalog.TemperatureUnit:
		// get_config answers the instance's configuration
		// (components/websocket_api/commands.py:752-762 @640ddbbc619); of it
		// only the unit system's temperature is decoded
		// (util/unit_system.py:214-225), never the location beside it.
		var config struct {
			UnitSystem struct {
				Temperature string `json:"temperature"`
			} `json:"unit_system"`
		}
		if err := core.Call(ctx, "get_config", nil, &config); err != nil {
			return facts, fmt.Errorf("read the temperature unit: %w", err)
		}
		switch config.UnitSystem.Temperature {
		case phrase.Celsius.String():
			facts.TemperatureUnit = phrase.Celsius
		case phrase.Fahrenheit.String():
			facts.TemperatureUnit = phrase.Fahrenheit
		default:
			return facts, fmt.Errorf("the temperature unit %q is not one the server knows", config.UnitSystem.Temperature)
		}
		return facts, nil
	case catalog.Update:
		if len(named) != 1 {
			return facts, fmt.Errorf("an update is read about one entity, not %d", len(named))
		}
		update, err := readUpdate(ctx, core, named[0])
		if err != nil {
			return facts, fmt.Errorf("read the update entity %s: %w", named[0], err)
		}
		facts.Update = update
		return facts, nil
	case catalog.SourceList:
		if len(named) != 1 {
			return facts, fmt.Errorf("a source list is read about one entity, not %d", len(named))
		}
		sources, err := readSources(ctx, core, named[0])
		if err != nil {
			return facts, fmt.Errorf("read the source list of %s: %w", named[0], err)
		}
		facts.Sources = sources
		return facts, nil
	case catalog.RunContent:
		if len(named) != 1 {
			return facts, fmt.Errorf("what a run does is read about one entity, not %d", len(named))
		}
		read := readRun
		if domain, _, _ := strings.Cut(named[0], "."); domain == "scene" {
			read = readScene
		}
		content, err := read(ctx, core, named[0])
		if err != nil {
			return facts, fmt.Errorf("read what %s does: %w", named[0], err)
		}
		facts.Content = content
		return facts, nil
	case catalog.Features:
		if len(named) != 1 {
			return facts, fmt.Errorf("the features are read about one entity, not %d", len(named))
		}
		features, err := readFeatures(ctx, core, named[0])
		if err != nil {
			return facts, fmt.Errorf("read the features of %s: %w", named[0], err)
		}
		facts.Features = &features
		return facts, nil
	case catalog.TextMode, catalog.DatetimeKind, catalog.LightAbilities, catalog.SoundModeList:
		return readKind(ctx, core, reads, named)
	}
	return facts, fmt.Errorf("the tool reads a fact the gate does not know: %d", reads)
}

// readKind reads what one entity's state says of it: a text's mode, what
// a date and time helper holds, a light's abilities, a player's sound
// mode list.
func readKind(ctx context.Context, core catalog.Core, reads catalog.Fact, named []string) (catalog.Facts, error) {
	var facts catalog.Facts
	if len(named) != 1 {
		return facts, fmt.Errorf("the kind of an entity is read about one entity, not %d", len(named))
	}
	attributes, err := readAttributes(ctx, core, named[0])
	if err != nil {
		return facts, fmt.Errorf("read the state of %s: %w", named[0], err)
	}
	switch reads {
	case catalog.TextMode:
		facts.TextMode, err = textMode(attributes)
	case catalog.LightAbilities:
		facts.Light, err = lightAbilities(attributes)
	case catalog.SoundModeList:
		facts.SoundModes, err = soundModeListOf(attributes)
	default:
		facts.Datetime, err = datetimeKind(attributes)
	}
	if err != nil {
		return facts, fmt.Errorf("read the kind of %s: %w", named[0], err)
	}
	return facts, nil
}

// readAttributes reads the attributes of one entity's state; an entity
// Home Assistant holds no state of is an error.
func readAttributes(ctx context.Context, core catalog.Core, id string) (map[string]json.RawMessage, error) {
	var states []struct {
		EntityID   string                     `json:"entity_id"`
		Attributes map[string]json.RawMessage `json:"attributes"`
	}
	if err := core.Call(ctx, "get_states", nil, &states); err != nil {
		return nil, err
	}
	for _, s := range states {
		if s.EntityID == id {
			return s.Attributes, nil
		}
	}
	return nil, errors.New("no state of it in Home Assistant")
}

// textMode is a text's mode as its state writes it: text or password
// (components/text/entity.py:57-64 @4bd327bcfb7, which input_text's
// entity inherits, input_text/entity.py:47). Any other answer is an error: a mode the server does not know
// is not taken for text.
func textMode(attributes map[string]json.RawMessage) (string, error) {
	var mode string
	if json.Unmarshal(attributes["mode"], &mode) != nil || mode != "text" && mode != "password" {
		return "", errors.New("its mode is neither text nor password")
	}
	return mode, nil
}

// datetimeKind is whether a date and time helper holds a date, a time or
// both, as its state writes it (components/input_datetime/entity.py:
// 176-183 @4bd327bcfb7).
func datetimeKind(attributes map[string]json.RawMessage) (*catalog.DatetimeFact, error) {
	var kind catalog.DatetimeFact
	if json.Unmarshal(attributes["has_date"], &kind.HasDate) != nil || json.Unmarshal(attributes["has_time"], &kind.HasTime) != nil {
		return nil, errors.New("it states no has_date and has_time")
	}
	return &kind, nil
}

// lightAbilities is what a light can take, as its state's capability
// attributes write it (components/light/entity.py:160-185 @4bd327bcfb7):
// supported_color_modes always, effect_list with the feature EFFECT, the
// colour temperature limits with the mode color_temp. A light that
// states no colour modes is an error: nothing is taken for granted about
// it. A limit or a list of another shape is an error too.
func lightAbilities(attributes map[string]json.RawMessage) (*catalog.LightFact, error) {
	var light catalog.LightFact
	if json.Unmarshal(attributes["supported_color_modes"], &light.Modes) != nil || light.Modes == nil {
		return nil, errors.New("it states no supported_color_modes")
	}
	if raw, ok := attributes["supported_features"]; ok && json.Unmarshal(raw, &light.Features) != nil {
		return nil, errors.New("its supported_features are not a number")
	}
	for key, into := range map[string]any{ //nolint:revive // wire-decoded JSON before type-dispatch: each target is a typed pointer
		"effect_list": &light.Effects, "min_color_temp_kelvin": &light.MinKelvin, "max_color_temp_kelvin": &light.MaxKelvin,
	} {
		if raw, ok := attributes[key]; ok && json.Unmarshal(raw, into) != nil {
			return nil, fmt.Errorf("its %s is not of the shape Home Assistant writes", key)
		}
	}
	// A light group names its members in entity_id
	// (components/group/light.py:150-152 @4bd327bcfb7).
	var members []string
	if raw, ok := attributes["entity_id"]; ok && (json.Unmarshal(raw, &members) != nil || len(members) > 0) {
		light.Group = true
	}
	return &light, nil
}

// readUpdate reads an update entity: its registry entry
// (components/config/entity_registry.py, entity_registry/get
// @7cabde12812), its device's model and hassio identifier from the device
// registry, and its state. An entity Home Assistant does not hold, or
// holds no state of, is an error: nothing is stated about it.
func readUpdate(ctx context.Context, core catalog.Core, id string) (*catalog.UpdateFact, error) {
	var entry struct {
		Platform string  `json:"platform"`
		DeviceID *string `json:"device_id"`
	}
	if err := core.Call(ctx, "config/entity_registry/get", map[string]string{"entity_id": id}, &entry); err != nil {
		return nil, err
	}
	fact := &catalog.UpdateFact{Entity: id, Platform: entry.Platform}
	if entry.DeviceID != nil && *entry.DeviceID != "" {
		// Each part of an identifier is kept as it came: Core types it as
		// a pair of strings but does not check it
		// (helpers/device_registry.py:638 @78677c03648).
		var devices []struct {
			ID          string              `json:"id"`
			Identifiers [][]json.RawMessage `json:"identifiers"`
			Model       *string             `json:"model"`
		}
		if err := core.Call(ctx, "config/device_registry/list", nil, &devices); err != nil {
			return nil, err
		}
		for _, d := range devices {
			if d.ID != *entry.DeviceID {
				continue
			}
			if d.Model != nil {
				fact.Model = *d.Model
			}
			for _, ident := range d.Identifiers {
				var domain, value string
				if len(ident) == 2 && json.Unmarshal(ident[0], &domain) == nil && domain == "hassio" &&
					json.Unmarshal(ident[1], &value) == nil {
					fact.HassioID = value
					break
				}
			}
			break
		}
	}
	// Each attribute is kept as it came and read leniently: one of another
	// type reads as absent, and the tool refuses what it needs and lacks.
	var states []struct {
		EntityID   string                     `json:"entity_id"`
		State      string                     `json:"state"`
		Attributes map[string]json.RawMessage `json:"attributes"`
	}
	if err := core.Call(ctx, "get_states", nil, &states); err != nil {
		return nil, err
	}
	for _, s := range states {
		if s.EntityID != id {
			continue
		}
		fact.State = s.State
		_ = json.Unmarshal(s.Attributes["installed_version"], &fact.Installed)
		_ = json.Unmarshal(s.Attributes["latest_version"], &fact.Latest)
		_ = json.Unmarshal(s.Attributes["supported_features"], &fact.Features)
		_ = json.Unmarshal(s.Attributes["in_progress"], &fact.InProgress)
		return fact, nil
	}
	return nil, errors.New("no state of it in Home Assistant")
}

// readSources reads the sources a media player lists in its state's
// attribute source_list (components/media_player/const.py,
// ATTR_INPUT_SOURCE_LIST @7cabde12812): empty, never nil, where it lists
// none, so that every source is refused. An entity Home Assistant holds
// no state of, and a list that is not a list of text, is an error.
func readSources(ctx context.Context, core catalog.Core, id string) ([]string, error) {
	var states []struct {
		EntityID   string                     `json:"entity_id"`
		Attributes map[string]json.RawMessage `json:"attributes"`
	}
	if err := core.Call(ctx, "get_states", nil, &states); err != nil {
		return nil, err
	}
	for _, s := range states {
		if s.EntityID != id {
			continue
		}
		return sourceListOf(s.Attributes)
	}
	return nil, errors.New("no state of it in Home Assistant")
}

// sourceListOf reads the attribute source_list of a media player's state:
// empty, never nil, where it is absent or null, which Core writes only
// where the list is empty or the player lacks the feature
// (components/media_player/entity.py:704-714 @4bd327bcfb7); an error
// where it is not a list of text.
func sourceListOf(attributes map[string]json.RawMessage) ([]string, error) {
	return listOf(attributes, "source_list", "source list")
}

// soundModeListOf reads the attribute sound_mode_list of a media
// player's state, which Core writes alike, only where the list is not
// empty and the player has the feature SELECT_SOUND_MODE
// (components/media_player/entity.py:716-719 @4bd327bcfb7).
func soundModeListOf(attributes map[string]json.RawMessage) ([]string, error) {
	return listOf(attributes, "sound_mode_list", "sound mode list")
}

// listOf reads a list of text from the attribute key: empty, never nil,
// where it is absent or null; an error where it is not a list of text.
func listOf(attributes map[string]json.RawMessage, key, noun string) ([]string, error) {
	list := []string{}
	raw, ok := attributes[key]
	if !ok || string(raw) == "null" {
		return list, nil
	}
	if err := json.Unmarshal(raw, &list); err != nil || list == nil {
		return nil, errors.New("its " + noun + " is not a list of text")
	}
	return list, nil
}

// readFeatures reads the supported features an entity states in its
// state's attribute supported_features. Core writes the attribute only
// where the entity has features other than None
// (helpers/entity.py:1212-1213 @7cabde12812), and refuses a service that
// requires a feature on an entity with None (helpers/service.py:780-789):
// an absent attribute, or null, is 0. An entity Home Assistant holds no
// state of, and an attribute that is not a whole number, is an error.
func readFeatures(ctx context.Context, core catalog.Core, id string) (int, error) {
	var states []struct {
		EntityID   string                     `json:"entity_id"`
		Attributes map[string]json.RawMessage `json:"attributes"`
	}
	if err := core.Call(ctx, "get_states", nil, &states); err != nil {
		return 0, err
	}
	for _, s := range states {
		if s.EntityID != id {
			continue
		}
		raw, ok := s.Attributes["supported_features"]
		if !ok || string(raw) == "null" {
			return 0, nil
		}
		var features int
		if err := json.Unmarshal(raw, &features); err != nil || features < 0 {
			return 0, errors.New("its supported features are not a whole number")
		}
		return features, nil
	}
	return 0, errors.New("no state of it in Home Assistant")
}

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/phrase"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// A script that Home Assistant's editor can change is one of the platform
// script; its key is the registry entry's unique id and the object id of
// its entity, script.<key> (components/script/entity.py:256-258,
// components/config/script.py:28-30 @cb180946f06), and the key of
// /api/config/script/config/{key} (components/config/view.py:49). The
// tools name a script by its entity, as the scene tools name a scene.

// scriptPath is Core's configuration endpoint of one script. GET answers
// the stored configuration without the key (components/config/view.py:184-188),
// POST replaces it whole (components/config/script.py:56-64), DELETE
// removes it and its registry entry (components/config/script.py:26-35
// @cb180946f06).
const scriptPath = "/api/config/script/config/{key}"

// scriptPlatform is the platform of a script that has a configuration.
const scriptPlatform = "script"

// scriptNoun is what a script is called in a sentence.
var scriptNoun = phrase.Noun{English: "script", Article: "a", German: "Skript", Gender: phrase.Neuter}

// scriptKeyShape is the key a client may give a new script: a slug as Core
// requires one (helpers/config_validation.py:640-648 @cb180946f06), in
// the form that is also its entity's object id.
var scriptKeyShape = regexp.MustCompile(`^[a-z0-9]+(_[a-z0-9]+)*$`)

// scriptReserved are the keys Core refuses for a script: they are the
// script domain's own services (components/script/config.py:68-84,
// :235-239 @cb180946f06).
var scriptReserved = []string{"reload", "turn_on", "turn_off", "toggle"}

// scriptEntitySchema is the input schema of a script's entity.
const scriptEntitySchema = `"entity_id": {"type": "string", "pattern": "^script\\.[a-z0-9_]{1,128}$", "description": "The script's entity, for example script.good_night."}`

// scriptFieldsSchema are the fields a client may give a script.
const scriptFieldsSchema = `"name": {"type": "string", "minLength": 1, "maxLength": 100, "description": "The script's name."},
    "icon": {"type": "string", "pattern": "^[a-z0-9-]{1,32}:[a-z0-9-]{1,64}$", "description": "An icon, for example mdi:weather-night."},
    "description": {"type": "string", "maxLength": 1000, "description": "What the script does, for people."},
    "mode": {"type": "string", "enum": ["single", "restart", "queued", "parallel"], "description": "What a run does while another runs."},
    "max": {"type": "integer", "minimum": 2, "description": "How many runs may be queued or run in parallel, for mode queued or parallel."},
    "sequence": {"type": "array", "minItems": 1, "items": {"type": "object"}, "description": "The steps, as Home Assistant's script syntax in JSON. Accepted: a service call with action and target.entity_id or entity_id, not both (only the services the control tools call, each with the data its tool sends and nothing else: turn_on and turn_off of light with Home Assistant's light keys, switch and input_boolean; the values of number, dropdown, button and counter helpers; opening, closing, stopping and positioning covers and valves, and tilting covers; climate devices, fans and humidifiers; switching, playing and the volume of media players; and notify.send_message on notify entities, with a message and an optional title of fixed text, shown whole for approval; each target of the service's domain, no template, no entity id inside data, no code); conditions state, numeric_state, time, sun, zone, trigger, and, or, not; if, choose, repeat, parallel, sequence, delay, stop, wait_for_trigger with the triggers automation_create takes. Refused: templates, devices, events, variables, wait_template, scenes, any entity of script, automation, scene or group, and any lock, alarm panel, garage, door or gate cover, or gas valve."}`

// scriptFields are the client's fields, by the key Core stores them under.
var scriptFields = map[string]string{
	"name": "alias", "icon": "icon", "description": "description", "mode": "mode", "max": "max", "sequence": "sequence",
}

// scriptViewKeys are the keys script_get returns: the ones the check of a
// script reads (internal/content), without max_exceeded.
var scriptViewKeys = []string{"alias", "icon", "description", "mode", "max", "sequence"}

func scriptTools() []Tool {
	return []Tool{scriptList(), scriptGet(), scriptCreate(), scriptUpdate(), scriptEditor().remove()}
}

// scriptKey returns the key of the script an entity stands for, and the
// entity's name.
func scriptKey(ctx context.Context, core Core, entity string) (key, name string, err error) {
	var e editorEntry
	if err := core.Call(ctx, "config/entity_registry/get", map[string]string{"entity_id": entity}, &e); err != nil {
		return "", "", fmt.Errorf("config/entity_registry/get: %w", err)
	}
	e.EntityID = entity
	if !e.of("script", scriptPlatform) {
		return "", "", fmt.Errorf("%s is not a script ha-airlock can read: it has no configuration in Home Assistant's script editor", entity)
	}
	return e.UniqueID, e.name(), nil
}

// scriptConfig reads the stored configuration under the key, as Core holds
// it.
func scriptConfig(ctx context.Context, core Core, key string) (json.RawMessage, error) {
	var config json.RawMessage
	if err := core.Do(ctx, http.MethodGet, scriptPath, key, nil, &config); err != nil {
		return nil, fmt.Errorf("read the script's configuration: %w", err)
	}
	return config, nil
}

// scriptEntity checks the script entity a client named.
func scriptEntity(given map[string]json.RawMessage) (string, error) {
	var id string
	if err := json.Unmarshal(given["entity_id"], &id); err != nil || !entityIDShape.MatchString(id) || !strings.HasPrefix(id, "script.") {
		return "", errors.New("entity_id must be a script's entity, such as script.good_night")
	}
	return id, nil
}

func scriptNamed(args json.RawMessage) ([]string, error) {
	given, err := decodeFields(args)
	if err != nil {
		return nil, err
	}
	entity, err := scriptEntity(given)
	if err != nil {
		return nil, err
	}
	return []string{entity}, nil
}

func scriptList() Tool {
	return Tool{
		Name:  "script_list",
		Title: "List scripts",
		Description: "Returns the scripts made in Home Assistant's script editor, each with its entity and its name. " +
			"Scripts of other integrations are not listed here; they are in entities_list.",
		Tier:  R0,
		Class: rules.Read, Subjects: Subjects{Source: SourceListed, Of: rules.TargetEntity},
		Result:      Shape{Items: "scripts", ID: "entity_id", Registered: true},
		Endpoints:   []Endpoint{Command("config/entity_registry/list")},
		InputSchema: json.RawMessage("{\n  \"type\": \"object\",\n  \"properties\": {},\n  \"additionalProperties\": false\n}"),
		Handler: func(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
			if given, err := decodeFields(args); err != nil || len(given) != 0 {
				return nil, errors.New("invalid arguments: this tool takes none")
			}
			var entries []editorEntry
			if err := core.Call(ctx, "config/entity_registry/list", nil, &entries); err != nil {
				return nil, fmt.Errorf("config/entity_registry/list: %w", err)
			}
			type script struct {
				EntityID string `json:"entity_id"`
				Name     string `json:"name"`
			}
			out := []script{}
			for i := range entries {
				if entries[i].of("script", scriptPlatform) {
					out = append(out, script{EntityID: entries[i].EntityID, Name: entries[i].name()})
				}
			}
			slices.SortFunc(out, func(a, b script) int { return strings.Compare(a.EntityID, b.EntityID) })
			return json.Marshal(struct {
				Scripts []script `json:"scripts"`
			}{out})
		},
	}
}

func scriptGet() Tool {
	return Tool{
		Name:  "script_get",
		Title: "Read a script",
		Description: "Returns one script made in Home Assistant's script editor: its name (alias), icon, description, mode " +
			"and its sequence of steps. Where ha-airlock cannot read the sequence, or it names an entity the owner's " +
			"rules do not let this client read, the sequence is left out and sequence_withheld is true.",
		Tier:  R0,
		Class: rules.Read, Subjects: Subjects{Source: SourceNamed, Of: rules.TargetEntity, Named: scriptNamed},
		// The gate passes the result through the check of a script, and
		// withholds a sequence it cannot show (ADR 0008 step 3).
		Kind:      KindScript,
		Endpoints: []Endpoint{Command("config/entity_registry/get"), REST(http.MethodGet, scriptPath)},
		InputSchema: json.RawMessage("{\n  \"type\": \"object\",\n  \"properties\": {\n    " + scriptEntitySchema +
			"\n  },\n  \"required\": [\"entity_id\"],\n  \"additionalProperties\": false\n}"),
		Handler: func(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
			given, err := decodeFields(args)
			if err != nil {
				return nil, err
			}
			entity, err := scriptEntity(given)
			if err != nil {
				return nil, err
			}
			if len(given) != 1 {
				return nil, errors.New("invalid arguments: only entity_id is taken")
			}
			key, _, err := scriptKey(ctx, core, entity)
			if err != nil {
				return nil, err
			}
			config, err := scriptConfig(ctx, core, key)
			if err != nil {
				return nil, err
			}
			var stored map[string]json.RawMessage
			if err := json.Unmarshal(config, &stored); err != nil || stored == nil {
				return nil, errors.New("the script's configuration is not an object")
			}
			view := map[string]json.RawMessage{}
			for _, k := range scriptViewKeys {
				if v, ok := stored[k]; ok {
					view[k] = v
				}
			}
			return json.Marshal(view)
		},
	}
}

// scriptGiven reads what a client gave a script, by the key Core stores it
// under, each checked for its form. What the sequence does is checked by
// the gate, on the whole state after (internal/content).
func scriptGiven(given map[string]json.RawMessage, skip string) (map[string]json.RawMessage, error) {
	fields := map[string]json.RawMessage{}
	for key, value := range given {
		if key == skip {
			continue
		}
		stored, ok := scriptFields[key]
		if !ok {
			return nil, unknownField(key)
		}
		switch key {
		case "name":
			if err := checkName(value); err != nil {
				return nil, err
			}
		case "icon":
			if err := checkIcon(value); err != nil {
				return nil, err
			}
		case "description", "mode":
			var s string
			if json.Unmarshal(value, &s) != nil {
				return nil, fmt.Errorf("%s must be a string", key)
			}
		case "max":
			var n int
			if json.Unmarshal(value, &n) != nil || n < 2 {
				return nil, errors.New("max must be an integer of at least 2")
			}
		case "sequence":
			var steps []json.RawMessage
			if json.Unmarshal(value, &steps) != nil || len(steps) == 0 {
				return nil, errors.New("sequence must be a list of at least one step")
			}
		}
		fields[stored] = value
	}
	return fields, nil
}

// scriptLeft reads what Core holds under the key once a write has run.
func scriptLeft(key string) func(ctx context.Context, core Core, _ string) (json.RawMessage, error) {
	return func(ctx context.Context, core Core, _ string) (json.RawMessage, error) {
		return scriptConfig(ctx, core, key)
	}
}

// scriptUnchanged refuses a write over a script that is no longer what the
// plan read.
func scriptUnchanged(ctx context.Context, core Core, key string, planned json.RawMessage) error {
	return unchangedSince(ctx, core, "the script", planned, func(ctx context.Context, core Core) (json.RawMessage, error) {
		return scriptConfig(ctx, core, key)
	})
}

// postScript replaces, or creates, the script under the key with body.
func postScript(ctx context.Context, core Core, key string, body json.RawMessage) error {
	if err := core.Do(ctx, http.MethodPost, scriptPath, key, body, nil); err != nil {
		return unanswered(fmt.Errorf("write the script %s: %w", key, err))
	}
	return nil
}

// scriptKeyFree refuses a key that is taken: a POST on it would replace
// that script (config/script.py:56-64), and an entity script.<key> or a
// registry entry of that unique id would give the new script another
// entity, as the frontend tests before it chooses an id
// (src/panels/config/script/ha-script-editor.ts:685-690 @baa067c).
func scriptKeyFree(ctx context.Context, core Core, key string) error {
	var absent *hacore.StatusError
	_, err := scriptConfig(ctx, core, key)
	switch {
	case err == nil:
		return fmt.Errorf("the script %s exists; nothing was written", key)
	case !errors.As(err, &absent) || absent.Status != http.StatusNotFound:
		return err
	}
	var entries []editorEntry
	if err := core.Call(ctx, "config/entity_registry/list", nil, &entries); err != nil {
		return fmt.Errorf("config/entity_registry/list: %w", err)
	}
	for i := range entries {
		if entries[i].EntityID == "script."+key || (entries[i].Platform == scriptPlatform && entries[i].UniqueID == key) {
			return fmt.Errorf("script.%s is taken in Home Assistant's entity registry; nothing was written", key)
		}
	}
	return nil
}

const scriptChangeNote = " The owner is shown every entity the script switches or reads, each decided by the owner's " +
	"rules; one they do not allow refuses the whole script. Home Assistant reloads its scripts when one is written, " +
	"which stops the runs of that script. ha-airlock does not run scripts."

func scriptCreate() Tool {
	return Tool{
		Name:  "script_create",
		Title: "Create a script",
		Description: "Creates a script in Home Assistant's script editor under the given object_id, so that its entity is " +
			"script.<object_id>: a name, a sequence of steps, and optionally an icon, a description and a mode." +
			scriptChangeNote + changeNote,
		Tier:      R2,
		InSession: true,
		Class:     rules.Configure(string(KindScript)), Subjects: Subjects{Source: SourceCreated, Creates: "script"},
		Kind: KindScript,
		Endpoints: []Endpoint{
			REST(http.MethodGet, scriptPath), REST(http.MethodPost, scriptPath), Command("config/entity_registry/list"),
			Command("config/entity_registry/get"), REST(http.MethodDelete, scriptPath).UndoOnly(),
		},
		InputSchema: json.RawMessage("{\n  \"type\": \"object\",\n  \"properties\": {\n    " +
			`"object_id": {"type": "string", "pattern": "^[a-z0-9]+(_[a-z0-9]+)*$", "maxLength": 128, "description": "The key of the new script and the object id of its entity, for example good_night for script.good_night. Not reload, turn_on, turn_off or toggle."},` +
			"\n    " + scriptFieldsSchema + "\n  },\n  \"required\": [\"object_id\", \"name\", \"sequence\"],\n  \"additionalProperties\": false\n}"),
		Plan: func(_ context.Context, _ Core, args json.RawMessage) (Change, error) {
			given, err := decodeFields(args)
			if err != nil {
				return Change{}, err
			}
			var key string
			if err := json.Unmarshal(given["object_id"], &key); err != nil || len(key) > 128 || !scriptKeyShape.MatchString(key) ||
				slices.Contains(scriptReserved, key) {
				return Change{}, errors.New("object_id must be lower-case letters and digits joined by single underscores, " +
					"and not reload, turn_on, turn_off or toggle")
			}
			fields, err := scriptGiven(given, "object_id")
			if err != nil {
				return Change{}, err
			}
			for _, required := range []string{"alias", "sequence"} {
				if _, ok := fields[required]; !ok {
					return Change{}, errors.New("name and sequence are required")
				}
			}
			after, err := json.Marshal(fields)
			if err != nil {
				return Change{}, fmt.Errorf("encode the requested state: %w", err)
			}
			entity := "script." + key
			return Change{
				Sentence: phrase.Sentence{Form: phrase.Create, Noun: scriptNoun, Object: entity},
				Key:      key, After: after, Left: scriptLeft(key),
				// The client chooses the key, which may be a deleted
				// script's: its entity is script.<key> unless Core gave the
				// deleted entity id back.
				Restored: restoredReader("script", scriptPlatform, func() string { return key }, func() string { return entity }),
				Apply: func(ctx context.Context, core Core) (string, json.RawMessage, error) {
					if err := scriptKeyFree(ctx, core, key); err != nil {
						return "", nil, err
					}
					if err := postScript(ctx, core, key, after); err != nil {
						return "", nil, err
					}
					// Written, the script is on record under its key and can
					// be undone, whether or not its entity appears.
					created, err := editorEntityOf(ctx, core, "script", scriptPlatform, key)
					if err != nil {
						return "", nil, &Unconfirmed{Err: err}
					}
					return created, json.RawMessage(fmt.Sprintf(`{"created":%q}`, created)), nil
				},
			}, nil
		},
		// What was created is taken back by deleting it under the key the
		// journal holds.
		Revert: func(ctx context.Context, core Core, rec Recorded) (Change, error) {
			if rec.Key == "" {
				return Change{}, errors.New("the recorded script holds no key")
			}
			present, err := scriptConfig(ctx, core, rec.Key)
			if err != nil {
				return Change{}, err
			}
			object := rec.Object
			if object == "" {
				object = "script." + rec.Key
			}
			return Change{
				Sentence: phrase.Sentence{Form: phrase.Delete, Noun: scriptNoun, Object: object},
				Object:   rec.Object, Key: rec.Key, Before: present,
				Apply: func(ctx context.Context, core Core) (string, json.RawMessage, error) {
					if err := scriptUnchanged(ctx, core, rec.Key, present); err != nil {
						return "", nil, err
					}
					if err := core.Do(ctx, http.MethodDelete, scriptPath, rec.Key, nil, nil); err != nil {
						return "", nil, fmt.Errorf("delete the script %s: %w", rec.Key, err)
					}
					return object, json.RawMessage(fmt.Sprintf(`{"deleted":%q}`, object)), nil
				},
			}, nil
		},
	}
}

func scriptUpdate() Tool {
	return Tool{
		Name:  "script_update",
		Title: "Change a script",
		Description: "Changes one script made in Home Assistant's script editor: the fields given replace the stored ones, " +
			"the others stay. A given sequence replaces the whole sequence." + scriptChangeNote + changeNote,
		Tier:      R2,
		InSession: true,
		Class:     rules.Configure(string(KindScript)), Subjects: Subjects{Source: SourceNamed, Of: rules.TargetEntity, Named: scriptNamed},
		Kind: KindScript,
		Endpoints: []Endpoint{
			Command("config/entity_registry/get"), REST(http.MethodGet, scriptPath), REST(http.MethodPost, scriptPath),
		},
		InputSchema: json.RawMessage("{\n  \"type\": \"object\",\n  \"properties\": {\n    " + scriptEntitySchema + ",\n    " +
			scriptFieldsSchema + "\n  },\n  \"required\": [\"entity_id\"],\n  \"additionalProperties\": false\n}"),
		Plan: func(ctx context.Context, core Core, args json.RawMessage) (Change, error) {
			given, err := decodeFields(args)
			if err != nil {
				return Change{}, err
			}
			entity, err := scriptEntity(given)
			if err != nil {
				return Change{}, err
			}
			fields, err := scriptGiven(given, "entity_id")
			if err != nil {
				return Change{}, err
			}
			if len(fields) == 0 {
				return Change{}, errors.New("invalid arguments: name, icon, description, mode, max or sequence must be given")
			}
			key, name, err := scriptKey(ctx, core, entity)
			if err != nil {
				return Change{}, err
			}
			before, err := scriptConfig(ctx, core, key)
			if err != nil {
				return Change{}, err
			}
			var state map[string]json.RawMessage
			if err := json.Unmarshal(before, &state); err != nil || state == nil {
				return Change{}, errors.New("the script's configuration is not an object")
			}
			for k, v := range fields {
				state[k] = v
			}
			after, err := json.Marshal(state)
			if err != nil {
				return Change{}, fmt.Errorf("encode the requested state: %w", err)
			}
			return planScript(entity, name, key, before, after), nil
		},
		// A change is taken back by posting the recorded state again,
		// under the recorded key: the entity may have been renamed since.
		Revert: func(ctx context.Context, core Core, rec Recorded) (Change, error) {
			if rec.Key == "" {
				return Change{}, errors.New("the recorded script holds no key")
			}
			present, err := scriptConfig(ctx, core, rec.Key)
			if err != nil {
				return Change{}, err
			}
			return planScript(rec.Object, "", rec.Key, present, rec.Before), nil
		},
	}
}

// planScript plans replacing the script under the key: before is what Core
// holds, after what the write leaves and the body that is posted.
func planScript(entity, name, key string, before, after json.RawMessage) Change {
	return Change{
		Sentence: phrase.Sentence{Form: phrase.Change, Noun: scriptNoun, Object: entity},
		Object:   entity, Name: name, Key: key, Before: before, After: after, Left: scriptLeft(key),
		Apply: func(ctx context.Context, core Core) (string, json.RawMessage, error) {
			if err := scriptUnchanged(ctx, core, key, before); err != nil {
				return "", nil, err
			}
			if err := postScript(ctx, core, key, after); err != nil {
				return "", nil, err
			}
			return entity, json.RawMessage(fmt.Sprintf(`{"changed":%q}`, entity)), nil
		},
	}
}

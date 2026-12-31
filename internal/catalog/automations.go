// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/phrase"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// An automation that Home Assistant's editor can change is one of the
// platform automation; its key is the registry entry's unique id
// (components/automation/entity.py:305, components/config/automation.py:31-33
// @cb180946f06) and the key of /api/config/automation/config/{key}
// (components/config/view.py:49). Unlike a script's, the key names nothing
// the owner sees: the entity id comes from the name. The tools name an
// automation by its entity, as the scene tools name a scene.

// automationPath is Core's configuration endpoint of one automation. GET
// answers the stored item whose id is the key, with that id
// (components/config/view.py:218-222); POST replaces the whole item, and
// an id in the body overrides the key (components/config/automation.py:59-99,
// :67, :85); DELETE removes it and its registry entry
// (components/config/view.py:147-165, components/config/automation.py:29-38
// @cb180946f06).
const automationPath = "/api/config/automation/config/{key}"

// automationPlatform is the platform of an automation that has a
// configuration.
const automationPlatform = "automation"

// automationNoun is what an automation is called in a sentence.
var automationNoun = phrase.Noun{English: "automation", Article: "an", German: "Automation", Gender: phrase.Feminine}

// automationEntitySchema is the input schema of an automation's entity.
const automationEntitySchema = `"entity_id": {"type": "string", "pattern": "^automation\\.[a-z0-9_]{1,128}$", "description": "The automation's entity, for example automation.porch_light_at_sunset."}`

// automationFieldsSchema are the fields a client may give an automation.
// No id: the key is the server's. No initial_state: whether an automation
// is on is the owner's (ADR 0008 step 5 plan, decision 4).
const automationFieldsSchema = `"name": {"type": "string", "minLength": 1, "maxLength": 100, "description": "The automation's name."},
    "description": {"type": "string", "maxLength": 1000, "description": "What the automation does, for people."},
    "mode": {"type": "string", "enum": ["single", "restart", "queued", "parallel"], "description": "What a run does while another runs."},
    "max": {"type": "integer", "minimum": 2, "description": "How many runs may be queued or run in parallel, for mode queued or parallel."},
    "triggers": {"type": "array", "minItems": 1, "items": {"type": "object"}, "description": "What starts the automation, as Home Assistant's trigger syntax in JSON, each with its platform under trigger. Accepted: state (entity_id, from, not_from, to, not_to, for, attribute), numeric_state (entity_id, above, below, for, attribute), time (at: HH:MM, HH:MM:SS, an input_datetime or sensor entity, or {entity_id, offset}; weekday), time_pattern (hours, minutes, seconds), sun (event, offset), zone (entity_id, zone, event), homeassistant (event start or shutdown), and an object {triggers: [...]} one level deep; alias, id, note and enabled on each. Refused: every other platform (webhook, event, mqtt, device, template, ...), a platform with a dot, variables, options, target, templates."},
    "conditions": {"type": "array", "items": {"type": "object"}, "description": "Conditions checked when a trigger fires: state, numeric_state, time, sun, zone, trigger, and, or, not. No template, no device."},
    "actions": {"type": "array", "minItems": 1, "items": {"type": "object"}, "description": "The steps, as a script's sequence: a service call with action and target.entity_id or entity_id, not both (only the services the control tools call, each with the data its tool sends and nothing else: turn_on and turn_off of light with Home Assistant's light keys, switch and input_boolean; the values of number, dropdown, button and counter helpers; opening, closing, stopping and positioning covers and valves, and tilting covers; climate devices, fans and humidifiers; switching, playing and the volume of media players; and notify.send_message on notify entities, with a message and an optional title of fixed text, shown whole for approval; each target of the service's domain, no template, no entity id inside data, no code); conditions; if, choose, repeat, parallel, sequence, delay, stop, wait_for_trigger with the triggers above. Refused: templates, devices, events, variables, wait_template, scenes, any entity of script, automation, scene or group, and any lock, alarm panel, garage, door or gate cover, or gas valve."}`

// automationFields are the client's fields, by the key Core stores them
// under.
var automationFields = map[string]string{
	"name": "alias", "description": "description", "mode": "mode", "max": "max",
	"triggers": "triggers", "conditions": "conditions", "actions": "actions",
}

// automationHidden are the stored keys automation_get leaves out: the id,
// which is the key, and max_exceeded, as script_get does. Every other key
// goes to the gate, so that one the check refuses — a blueprint, an old
// trigger, condition or action beside the new keys, which Core renames
// each by itself (components/automation/config.py:77-82 @cb180946f06),
// variables — withholds what acts instead of being dropped unseen.
var automationHidden = []string{"id", "max_exceeded"}

func automationTools() []Tool {
	return []Tool{automationList(), automationGet(), automationCreate(), automationUpdate(), automationEditor().remove()}
}

// automationKey returns the key of the automation an entity stands for,
// and the entity's name.
func automationKey(ctx context.Context, core Core, entity string) (key, name string, err error) {
	var e editorEntry
	if err := core.Call(ctx, "config/entity_registry/get", map[string]string{"entity_id": entity}, &e); err != nil {
		return "", "", fmt.Errorf("config/entity_registry/get: %w", err)
	}
	e.EntityID = entity
	if !e.of("automation", automationPlatform) {
		return "", "", fmt.Errorf("%s is not an automation ha-airlock can read: it has no configuration in Home Assistant's automation editor", entity)
	}
	return e.UniqueID, e.name(), nil
}

// automationConfig reads the stored item under the key, as Core holds it:
// with its id.
func automationConfig(ctx context.Context, core Core, key string) (json.RawMessage, error) {
	var config json.RawMessage
	if err := core.Do(ctx, http.MethodGet, automationPath, key, nil, &config); err != nil {
		return nil, fmt.Errorf("read the automation's configuration: %w", err)
	}
	return config, nil
}

// automationHeld reads the automation under the key in the form a change
// records it: without its id, which is the key and on record beside it
// (catalog.Change.Key).
func automationHeld(ctx context.Context, core Core, key string) (json.RawMessage, error) {
	config, err := automationConfig(ctx, core, key)
	if err != nil {
		return nil, err
	}
	return withoutID(config)
}

// automationLeft reads what Core holds under the key once a write has run.
func automationLeft(key string) func(ctx context.Context, core Core, _ string) (json.RawMessage, error) {
	return func(ctx context.Context, core Core, _ string) (json.RawMessage, error) {
		return automationHeld(ctx, core, key)
	}
}

// automationEntity checks the automation entity a client named.
func automationEntity(given map[string]json.RawMessage) (string, error) {
	var id string
	if err := json.Unmarshal(given["entity_id"], &id); err != nil || !entityIDShape.MatchString(id) || !strings.HasPrefix(id, "automation.") {
		return "", errors.New("entity_id must be an automation's entity, such as automation.porch_light_at_sunset")
	}
	return id, nil
}

func automationNamed(args json.RawMessage) ([]string, error) {
	given, err := decodeFields(args)
	if err != nil {
		return nil, err
	}
	entity, err := automationEntity(given)
	if err != nil {
		return nil, err
	}
	return []string{entity}, nil
}

func automationList() Tool {
	return Tool{
		Name:  "automation_list",
		Title: "List automations",
		Description: "Returns the automations made in Home Assistant's automation editor, each with its entity and its name. " +
			"An automation without an id in automations.yaml is not listed here; it is in entities_list.",
		Tier:  R0,
		Class: rules.Read, Subjects: Subjects{Source: SourceListed, Of: rules.TargetEntity},
		Result:      Shape{Items: "automations", ID: "entity_id", Registered: true},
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
			type automation struct {
				EntityID string `json:"entity_id"`
				Name     string `json:"name"`
			}
			out := []automation{}
			for i := range entries {
				if entries[i].of("automation", automationPlatform) {
					out = append(out, automation{EntityID: entries[i].EntityID, Name: entries[i].name()})
				}
			}
			slices.SortFunc(out, func(a, b automation) int { return strings.Compare(a.EntityID, b.EntityID) })
			return json.Marshal(struct {
				Automations []automation `json:"automations"`
			}{out})
		},
	}
}

func automationGet() Tool {
	return Tool{
		Name:  "automation_get",
		Title: "Read an automation",
		Description: "Returns one automation made in Home Assistant's automation editor: its name (alias), description, " +
			"mode, triggers, conditions and actions. Where ha-airlock cannot read what the automation does, or it names " +
			"an entity the owner's rules do not let this client read, triggers, conditions and actions are left out " +
			"together and content_withheld is true.",
		Tier:  R0,
		Class: rules.Read, Subjects: Subjects{Source: SourceNamed, Of: rules.TargetEntity, Named: automationNamed},
		// The gate passes the result through the check of an automation,
		// and withholds what acts where it cannot show it (ADR 0008 step 5).
		Kind:      KindAutomation,
		Endpoints: []Endpoint{Command("config/entity_registry/get"), REST(http.MethodGet, automationPath)},
		InputSchema: json.RawMessage("{\n  \"type\": \"object\",\n  \"properties\": {\n    " + automationEntitySchema +
			"\n  },\n  \"required\": [\"entity_id\"],\n  \"additionalProperties\": false\n}"),
		Handler: func(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
			given, err := decodeFields(args)
			if err != nil {
				return nil, err
			}
			entity, err := automationEntity(given)
			if err != nil {
				return nil, err
			}
			if len(given) != 1 {
				return nil, errors.New("invalid arguments: only entity_id is taken")
			}
			key, _, err := automationKey(ctx, core, entity)
			if err != nil {
				return nil, err
			}
			config, err := automationConfig(ctx, core, key)
			if err != nil {
				return nil, err
			}
			var stored map[string]json.RawMessage
			if err := json.Unmarshal(config, &stored); err != nil || stored == nil {
				return nil, errors.New("the automation's configuration is not an object")
			}
			for _, k := range automationHidden {
				delete(stored, k)
			}
			return json.Marshal(stored)
		},
	}
}

// automationGiven reads what a client gave an automation, by the key Core
// stores it under, each checked for its form. What the triggers,
// conditions and actions do is checked by the gate, on the whole state
// after (internal/content).
func automationGiven(given map[string]json.RawMessage, skip string) (map[string]json.RawMessage, error) {
	fields := map[string]json.RawMessage{}
	for key, value := range given {
		if key == skip {
			continue
		}
		stored, ok := automationFields[key]
		if !ok {
			return nil, unknownField(key)
		}
		switch key {
		case "name":
			if err := checkName(value); err != nil {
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
		case "conditions":
			var items []json.RawMessage
			if json.Unmarshal(value, &items) != nil || items == nil {
				return nil, errors.New("conditions must be a list")
			}
		case "triggers", "actions":
			var items []json.RawMessage
			if json.Unmarshal(value, &items) != nil || len(items) == 0 {
				return nil, fmt.Errorf("%s must be a list of at least one item", key)
			}
		}
		fields[stored] = value
	}
	return fields, nil
}

// automationUnchanged refuses a write over an automation that is no longer
// what the plan read.
func automationUnchanged(ctx context.Context, core Core, key string, planned json.RawMessage) error {
	return unchangedSince(ctx, core, "the automation", planned, func(ctx context.Context, core Core) (json.RawMessage, error) {
		return automationHeld(ctx, core, key)
	})
}

// postAutomation replaces, or creates, the automation under the key with
// body, which holds no id: Core sets it from the key
// (components/config/automation.py:67 @cb180946f06).
func postAutomation(ctx context.Context, core Core, key string, body json.RawMessage) error {
	if err := core.Do(ctx, http.MethodPost, automationPath, key, body, nil); err != nil {
		return unanswered(fmt.Errorf("write the automation %s: %w", key, err))
	}
	return nil
}

const automationChangeNote = " The owner is shown every entity the automation watches, reads or switches, each decided by " +
	"the owner's rules; one they do not allow refuses the whole automation. Once written, the automation runs by itself " +
	"whenever a trigger fires, without a user and without ha-airlock; a new one is switched on at once. Home Assistant " +
	"reloads the automation when it is written, which stops its runs."

func automationCreate() Tool {
	return Tool{
		Name:  "automation_create",
		Title: "Create an automation",
		Description: "Creates an automation in Home Assistant's automation editor: a name, its triggers and actions, and " +
			"optionally a description, conditions and a mode." + automationChangeNote + changeNote,
		Tier:      R2,
		InSession: true,
		Class:     rules.Configure(string(KindAutomation)), Subjects: Subjects{Source: SourceCreated, Creates: "automation"},
		Kind: KindAutomation,
		Endpoints: []Endpoint{
			REST(http.MethodGet, automationPath), REST(http.MethodPost, automationPath), Command("config/entity_registry/list"),
			Command("config/entity_registry/get"), REST(http.MethodDelete, automationPath).UndoOnly(),
		},
		InputSchema: json.RawMessage("{\n  \"type\": \"object\",\n  \"properties\": {\n    " + automationFieldsSchema +
			"\n  },\n  \"required\": [\"name\", \"triggers\", \"actions\"],\n  \"additionalProperties\": false\n}"),
		Plan: func(_ context.Context, _ Core, args json.RawMessage) (Change, error) {
			given, err := decodeFields(args)
			if err != nil {
				return Change{}, err
			}
			fields, err := automationGiven(given, "")
			if err != nil {
				return Change{}, err
			}
			for _, required := range []string{"alias", "triggers", "actions"} {
				if _, ok := fields[required]; !ok {
					return Change{}, errors.New("name, triggers and actions are required")
				}
			}
			after, err := json.Marshal(fields)
			if err != nil {
				return Change{}, fmt.Errorf("encode the requested state: %w", err)
			}
			key, err := newEditorKey("automation")
			if err != nil {
				return Change{}, err
			}
			return Change{
				Sentence: phrase.Sentence{Form: phrase.Create, Noun: automationNoun},
				Key:      key, After: after, Left: automationLeft(key),
				// The key is random and never a deleted automation's; read
				// back all the same. Core names the entity from the alias.
				Restored: restoredReader("automation", automationPlatform, func() string { return key }, func() string { return "" }),
				Apply: func(ctx context.Context, core Core) (string, json.RawMessage, error) {
					// A POST on a key that is taken replaces that automation.
					var absent *hacore.StatusError
					_, err := automationConfig(ctx, core, key)
					switch {
					case err == nil:
						return "", nil, fmt.Errorf("the key %s is taken; nothing was written", key)
					case !errors.As(err, &absent) || absent.Status != http.StatusNotFound:
						return "", nil, err
					}
					if err := postAutomation(ctx, core, key, after); err != nil {
						return "", nil, err
					}
					// Written, the automation is on record under its key and
					// can be undone, whether or not its entity appears.
					created, err := editorEntityOf(ctx, core, "automation", automationPlatform, key)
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
				return Change{}, errors.New("the recorded automation holds no key")
			}
			present, err := automationHeld(ctx, core, rec.Key)
			if err != nil {
				return Change{}, err
			}
			// A creation whose entity never appeared is named by its key.
			object := rec.Object
			if object == "" {
				object = rec.Key
			}
			return Change{
				Sentence: phrase.Sentence{Form: phrase.Delete, Noun: automationNoun, Object: object},
				Object:   rec.Object, Key: rec.Key, Before: present,
				Apply: func(ctx context.Context, core Core) (string, json.RawMessage, error) {
					if err := automationUnchanged(ctx, core, rec.Key, present); err != nil {
						return "", nil, err
					}
					if err := core.Do(ctx, http.MethodDelete, automationPath, rec.Key, nil, nil); err != nil {
						return "", nil, fmt.Errorf("delete the automation %s: %w", rec.Key, err)
					}
					return object, json.RawMessage(fmt.Sprintf(`{"deleted":%q}`, object)), nil
				},
			}, nil
		},
	}
}

func automationUpdate() Tool {
	return Tool{
		Name:  "automation_update",
		Title: "Change an automation",
		Description: "Changes one automation made in Home Assistant's automation editor: the fields given replace the stored " +
			"ones, the others stay. Given triggers, conditions or actions replace that whole list." + automationChangeNote +
			changeNote,
		Tier:      R2,
		InSession: true,
		Class:     rules.Configure(string(KindAutomation)), Subjects: Subjects{Source: SourceNamed, Of: rules.TargetEntity, Named: automationNamed},
		Kind: KindAutomation,
		Endpoints: []Endpoint{
			Command("config/entity_registry/get"), REST(http.MethodGet, automationPath), REST(http.MethodPost, automationPath),
		},
		InputSchema: json.RawMessage("{\n  \"type\": \"object\",\n  \"properties\": {\n    " + automationEntitySchema + ",\n    " +
			automationFieldsSchema + "\n  },\n  \"required\": [\"entity_id\"],\n  \"additionalProperties\": false\n}"),
		Plan: func(ctx context.Context, core Core, args json.RawMessage) (Change, error) {
			given, err := decodeFields(args)
			if err != nil {
				return Change{}, err
			}
			entity, err := automationEntity(given)
			if err != nil {
				return Change{}, err
			}
			fields, err := automationGiven(given, "entity_id")
			if err != nil {
				return Change{}, err
			}
			if len(fields) == 0 {
				return Change{}, errors.New("invalid arguments: name, description, mode, max, triggers, conditions or actions must be given")
			}
			key, name, err := automationKey(ctx, core, entity)
			if err != nil {
				return Change{}, err
			}
			before, err := automationHeld(ctx, core, key)
			if err != nil {
				return Change{}, err
			}
			var state map[string]json.RawMessage
			if err := json.Unmarshal(before, &state); err != nil || state == nil {
				return Change{}, errors.New("the automation's configuration is not an object")
			}
			for k, v := range fields {
				state[k] = v
			}
			after, err := json.Marshal(state)
			if err != nil {
				return Change{}, fmt.Errorf("encode the requested state: %w", err)
			}
			return planAutomation(entity, name, key, before, after), nil
		},
		// A change is taken back by posting the recorded state again,
		// under the recorded key: the entity may have been renamed since.
		Revert: func(ctx context.Context, core Core, rec Recorded) (Change, error) {
			if rec.Key == "" {
				return Change{}, errors.New("the recorded automation holds no key")
			}
			present, err := automationHeld(ctx, core, rec.Key)
			if err != nil {
				return Change{}, err
			}
			return planAutomation(rec.Object, "", rec.Key, present, rec.Before), nil
		},
	}
}

// planAutomation plans replacing the automation under the key: before is
// what Core holds, after what the write leaves and the body that is
// posted. Neither holds an id: both are read without it, and the arguments
// cannot give one.
func planAutomation(entity, name, key string, before, after json.RawMessage) Change {
	return Change{
		Sentence: phrase.Sentence{Form: phrase.Change, Noun: automationNoun, Object: entity},
		Object:   entity, Name: name, Key: key, Before: before, After: after, Left: automationLeft(key),
		Apply: func(ctx context.Context, core Core) (string, json.RawMessage, error) {
			if err := automationUnchanged(ctx, core, key, before); err != nil {
				return "", nil, err
			}
			if err := postAutomation(ctx, core, key, after); err != nil {
				return "", nil, err
			}
			return entity, json.RawMessage(fmt.Sprintf(`{"changed":%q}`, entity)), nil
		},
	}
}

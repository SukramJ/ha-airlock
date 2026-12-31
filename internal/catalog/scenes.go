// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/phrase"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// A scene that Home Assistant's editor can change is one of the platform
// homeassistant whose configuration has an id: that id is the registry
// entry's unique id (components/homeassistant/scene.py:369-371
// @78677c03648) and the key of /api/config/scene/config/{key}
// (components/config/view.py:49, components/config/scene.py:42-51). The
// tools name a scene by its entity, as the helper tools name a helper;
// the key is looked up.

// scenePath is Core's configuration endpoint of one scene. GET answers the
// stored configuration, POST replaces it whole (components/config/scene.py:67-89),
// DELETE removes it (components/config/view.py:147-165).
const scenePath = "/api/config/scene/config/{key}"

// ScenePath is scenePath for the gate, which reads the stored file
// of every scene with an id, for its names, and for its entries where one
// decides the scene (ADR 0031, ADR 0032).
const ScenePath = scenePath

// scenePlatform is the platform of a scene that has a configuration.
const scenePlatform = "homeassistant"

// sceneNoun is what a scene is called in a sentence.
var sceneNoun = phrase.Noun{English: "scene", Article: "a", German: "Szene", Gender: phrase.Feminine}

// sceneEntitySchema is the input schema of a scene's entity.
const sceneEntitySchema = `"entity_id": {"type": "string", "pattern": "^scene\\.[a-z0-9_]{1,128}$", "description": "The scene's entity, for example scene.evening."}`

// sceneFieldsSchema are the fields a client may give a scene. No id and
// no metadata: the key is the server's, and the metadata is kept as it is.
const sceneFieldsSchema = `"name": {"type": "string", "minLength": 1, "maxLength": 100, "description": "The scene's name."},
    "icon": {"type": "string", "pattern": "^[a-z0-9-]{1,32}:[a-z0-9-]{1,64}$", "description": "An icon, for example mdi:sofa."},
    "entities": {"type": "object", "minProperties": 1, "description": "The state each entity is set to when the scene is activated, by entity id: a string or a boolean, or an object of state and attributes, such as {\"state\": \"on\", \"brightness\": 120}. No template; no entity of the domains script, automation, scene or group; no lock, alarm panel, garage, door or gate cover, gas valve, setting of a device that holds one, or text in password mode. A state or an attribute counts as the service Home Assistant calls for it, and only what a control tool calls is accepted: no alarm trigger or custom bypass; a number's state only a plain decimal, a counter's only whole digits, a date helper's a date, a time or both as its state writes them; no climate target_temp_high or target_temp_low, and no entity of a domain whose integration ha-airlock has not read. On a media player, a source and a sound_mode only one the player lists, a volume_level as a number and is_volume_muted as true or false; no media_content_type or media_content_id. On a dropdown helper, options only equal to the helper's own.", "additionalProperties": {"type": ["string", "boolean", "object"]}}`

// sceneWaits bounds how long a creation waits for the new scene's entity:
// Core reloads the scenes in a task it does not await
// (components/config/view.py:140-143, components/config/scene.py:27-29
// @78677c03648), so the entity comes some time after the answer.
const (
	sceneWaitAttempts = 25
	sceneWaitStep     = 200 * time.Millisecond
)

func sceneTools() []Tool {
	return []Tool{sceneList(), sceneGet(), sceneCreate(), sceneUpdate(), sceneEditor().remove()}
}

// editorEntry is the registry entry of an entity that stands for
// configuration of one of Home Assistant's editors — a scene, a script — as
// far as the tools read it.
type editorEntry struct {
	EntityID     string  `json:"entity_id"`
	Platform     string  `json:"platform"`
	UniqueID     string  `json:"unique_id"`
	Name         *string `json:"name"`
	OriginalName *string `json:"original_name"`
}

func (e *editorEntry) name() string {
	switch {
	case e.Name != nil && *e.Name != "":
		return *e.Name
	case e.OriginalName != nil:
		return *e.OriginalName
	}
	return ""
}

func (e *editorEntry) editable() bool { return e.of("scene", scenePlatform) }

// of says whether the entry stands for configuration of the domain's
// editor: an entity of the domain, of the editor's platform, with the key
// as its unique id.
func (e *editorEntry) of(domain, platform string) bool {
	return strings.HasPrefix(e.EntityID, domain+".") && e.Platform == platform && e.UniqueID != ""
}

// sceneKey returns the key of the scene an entity stands for, and the
// entity's name.
func sceneKey(ctx context.Context, core Core, entity string) (key, name string, err error) {
	var e editorEntry
	if err := core.Call(ctx, "config/entity_registry/get", map[string]string{"entity_id": entity}, &e); err != nil {
		return "", "", fmt.Errorf("config/entity_registry/get: %w", err)
	}
	e.EntityID = entity
	if !e.editable() {
		return "", "", fmt.Errorf("%s is not a scene ha-airlock can read: it has no configuration in Home Assistant's scene editor", entity)
	}
	return e.UniqueID, e.name(), nil
}

// sceneConfig reads the stored configuration under the key, as Core holds
// it.
func sceneConfig(ctx context.Context, core Core, key string) (json.RawMessage, error) {
	var config json.RawMessage
	if err := core.Do(ctx, http.MethodGet, scenePath, key, nil, &config); err != nil {
		return nil, fmt.Errorf("read the scene's configuration: %w", err)
	}
	return config, nil
}

// sceneEntity checks the scene entity a client named.
func sceneEntity(given map[string]json.RawMessage) (string, error) {
	var id string
	if err := json.Unmarshal(given["entity_id"], &id); err != nil || !entityIDShape.MatchString(id) || !strings.HasPrefix(id, "scene.") {
		return "", errors.New("entity_id must be a scene's entity, such as scene.evening")
	}
	return id, nil
}

func sceneNamed(args json.RawMessage) ([]string, error) {
	given, err := decodeFields(args)
	if err != nil {
		return nil, err
	}
	entity, err := sceneEntity(given)
	if err != nil {
		return nil, err
	}
	return []string{entity}, nil
}

func sceneList() Tool {
	return Tool{
		Name:  "scene_list",
		Title: "List scenes",
		Description: "Returns the scenes made in Home Assistant's scene editor, each with its entity, its key and its name. " +
			"Scenes of other integrations are not listed here; they are in entities_list.",
		Tier:  R0,
		Class: rules.Read, Subjects: Subjects{Source: SourceListed, Of: rules.TargetEntity},
		Result:      Shape{Items: "scenes", ID: "entity_id", Registered: true},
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
			type scene struct {
				EntityID string `json:"entity_id"`
				ID       string `json:"id"`
				Name     string `json:"name"`
			}
			out := []scene{}
			for i := range entries {
				if entries[i].editable() {
					out = append(out, scene{EntityID: entries[i].EntityID, ID: entries[i].UniqueID, Name: entries[i].name()})
				}
			}
			slices.SortFunc(out, func(a, b scene) int { return strings.Compare(a.EntityID, b.EntityID) })
			return json.Marshal(struct {
				Scenes []scene `json:"scenes"`
			}{out})
		},
	}
}

func sceneGet() Tool {
	return Tool{
		Name:  "scene_get",
		Title: "Read a scene",
		Description: "Returns one scene made in Home Assistant's scene editor: its key, name and icon, and each entity with " +
			"the state and attributes the scene sets.",
		Tier:  R0,
		Class: rules.Read, Subjects: Subjects{Source: SourceNamed, Of: rules.TargetEntity, Named: sceneNamed},
		// Each entity of a stored scene is a read of that entity, decided
		// for read like an item of a list (ADR 0008, step 2).
		Result:    Shape{Items: "entities", ID: "entity_id", Fields: []string{"id", "name", "icon"}, States: true},
		Endpoints: []Endpoint{Command("config/entity_registry/get"), REST(http.MethodGet, scenePath)},
		InputSchema: json.RawMessage("{\n  \"type\": \"object\",\n  \"properties\": {\n    " + sceneEntitySchema +
			"\n  },\n  \"required\": [\"entity_id\"],\n  \"additionalProperties\": false\n}"),
		Handler: func(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
			given, err := decodeFields(args)
			if err != nil {
				return nil, err
			}
			entity, err := sceneEntity(given)
			if err != nil {
				return nil, err
			}
			if len(given) != 1 {
				return nil, errors.New("invalid arguments: only entity_id is taken")
			}
			key, _, err := sceneKey(ctx, core, entity)
			if err != nil {
				return nil, err
			}
			config, err := sceneConfig(ctx, core, key)
			if err != nil {
				return nil, err
			}
			return sceneView(config)
		},
	}
}

// sceneView is the stored configuration as scene_get returns it: the
// entities as a list of items, one subject each, so that the gate can
// leave out what the caller may not read. metadata is not returned.
func sceneView(config json.RawMessage) (json.RawMessage, error) {
	var stored struct {
		ID       json.RawMessage            `json:"id"`
		Name     json.RawMessage            `json:"name"`
		Icon     json.RawMessage            `json:"icon,omitempty"`
		Entities map[string]json.RawMessage `json:"entities"`
	}
	if err := json.Unmarshal(config, &stored); err != nil || stored.Entities == nil {
		return nil, errors.New("the scene's configuration has no entities that can be read")
	}
	type item struct {
		EntityID   string          `json:"entity_id"`
		State      json.RawMessage `json:"state"`
		Attributes json.RawMessage `json:"attributes"`
	}
	ids := make([]string, 0, len(stored.Entities))
	for id := range stored.Entities {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	items := make([]item, 0, len(ids))
	for _, id := range ids {
		it := item{EntityID: id, State: stored.Entities[id], Attributes: json.RawMessage(`{}`)}
		var fields map[string]json.RawMessage
		if json.Unmarshal(stored.Entities[id], &fields) == nil && fields != nil {
			it.State = fields["state"]
			if it.State == nil {
				it.State = json.RawMessage(`null`)
			}
			delete(fields, "state")
			attributes, err := json.Marshal(fields)
			if err != nil {
				return nil, fmt.Errorf("encode the attributes of %s: %w", id, err)
			}
			it.Attributes = attributes
		}
		items = append(items, it)
	}
	return json.Marshal(struct {
		ID       json.RawMessage `json:"id"`
		Name     json.RawMessage `json:"name"`
		Icon     json.RawMessage `json:"icon,omitempty"`
		Entities []item          `json:"entities"`
	}{stored.ID, stored.Name, stored.Icon, items})
}

// sceneFields reads what a client gave a scene: name, icon and entities,
// each checked for its form. What the entities name is checked by the
// gate, on the whole state after (internal/content).
func sceneFields(given map[string]json.RawMessage, skip string) (map[string]json.RawMessage, error) {
	fields := map[string]json.RawMessage{}
	for key, value := range given {
		if skip != "" && key == skip {
			continue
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
		case "entities":
			var entities map[string]json.RawMessage
			if json.Unmarshal(value, &entities) != nil || len(entities) == 0 {
				return nil, errors.New("entities must be an object that names at least one entity")
			}
		default:
			return nil, unknownField(key)
		}
		fields[key] = value
	}
	return fields, nil
}

// withoutID is a scene's or an automation's configuration as it is
// posted: Core takes the id from the key (components/config/scene.py:67
// @78677c03648, components/config/automation.py:67 @cb180946f06), and an
// id in the body would win over it (scene.py:75, automation.py:85) and
// store the configuration under another key.
func withoutID(state json.RawMessage) (json.RawMessage, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(state, &fields); err != nil || fields == nil {
		return nil, errors.New("the configuration is not an object")
	}
	delete(fields, "id")
	return json.Marshal(fields)
}

// keyOf returns the key a configuration recorded by 0.32.0 holds.
func keyOf(state json.RawMessage) (string, error) {
	var held struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(state, &held); err != nil || held.ID == "" {
		return "", errors.New("the recorded scene holds no key")
	}
	return held.ID, nil
}

// newEditorKey is the key of a new scene or automation: 32 hexadecimal
// characters, the form Core gives a scene without an id
// (components/config/scene.py:82 @78677c03648). It needs no escaping, and
// unlike the frontend's timestamp (src/panels/config/scene/ha-scene-editor.ts:1296
// @9dd88a2, src/panels/config/automation/ha-automation-editor.ts:1073
// @baa067c) it does not repeat within a millisecond.
func newEditorKey(what string) (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("make a key for the %s: %w", what, err)
	}
	return hex.EncodeToString(b[:]), nil
}

// postScene replaces, or creates, the scene under the key with body.
func postScene(ctx context.Context, core Core, key string, body json.RawMessage) error {
	if err := core.Do(ctx, http.MethodPost, scenePath, key, body, nil); err != nil {
		return unanswered(fmt.Errorf("write the scene %s: %w", key, err))
	}
	return nil
}

// unanswered is the error of a write to an editor's configuration: one
// Home Assistant answered with a status wrote nothing, since Core
// validates before it stores (components/config/view.py:118-130
// @cb180946f06); one whose answer was lost — a deadline, a broken
// connection — may have been written, because Core finishes the write in
// an executor once it has begun (:138), so it is unconfirmed, kept as made
// and undone by its key. An undo of what was not written finds the object
// other than the change left it and is refused. One that never left
// (hacore.ErrNotSent) wrote nothing either.
func unanswered(err error) error {
	var answered *hacore.StatusError
	if errors.As(err, &answered) || errors.Is(err, hacore.ErrNotSent) {
		return err
	}
	return &Unconfirmed{Err: fmt.Errorf("no answer, it may have been written: %w", err)}
}

// sceneHeld reads the scene under the key in the form a change records it:
// without its id, which is the key. The journal holds the key beside the
// state (catalog.Change.Key), so a state read back and a state asked for
// compare alike.
func sceneHeld(ctx context.Context, core Core, key string) (json.RawMessage, error) {
	config, err := sceneConfig(ctx, core, key)
	if err != nil {
		return nil, err
	}
	return withoutID(config)
}

// sceneLeft reads what Core holds under the key once a write has run.
func sceneLeft(key string) func(ctx context.Context, core Core, _ string) (json.RawMessage, error) {
	return func(ctx context.Context, core Core, _ string) (json.RawMessage, error) {
		return sceneHeld(ctx, core, key)
	}
}

// sceneUnchanged refuses a write over a scene that is no longer what the
// plan read. A state read for a change of 0.32.0 holds the id, which is not
// compared: it is the key.
func sceneUnchanged(ctx context.Context, core Core, key string, planned json.RawMessage) error {
	held, err := withoutID(planned)
	if err != nil {
		return &NotWritten{Err: err}
	}
	return unchangedSince(ctx, core, "the scene", held, func(ctx context.Context, core Core) (json.RawMessage, error) {
		return sceneHeld(ctx, core, key)
	})
}

// sceneRecorded returns the key of a recorded scene change and the state
// Core holds under it now, in the form the change recorded its states:
// without the id where the key is on record, with it in a change recorded
// by 0.32.0, whose states held the key as their id. from is that change's
// state that holds the id.
func sceneRecorded(ctx context.Context, core Core, rec Recorded, from json.RawMessage) (key string, present json.RawMessage, err error) {
	if rec.Key != "" {
		present, err = sceneHeld(ctx, core, rec.Key)
		return rec.Key, present, err
	}
	if key, err = keyOf(from); err != nil {
		return "", nil, err
	}
	present, err = sceneConfig(ctx, core, key)
	return key, present, err
}

// sceneEntityOf waits for the entity of the scene under the key.
func sceneEntityOf(ctx context.Context, core Core, key string) (string, error) {
	return editorEntityOf(ctx, core, "scene", scenePlatform, key)
}

// editorEntityOf waits for the entity of the domain's configuration under
// the key: Core starts the reload in a task it does not await, then
// answers (components/config/view.py:140-143 @cb180946f06).
func editorEntityOf(ctx context.Context, core Core, domain, platform, key string) (string, error) {
	for attempt := 0; ; attempt++ {
		var entries []editorEntry
		if err := core.Call(ctx, "config/entity_registry/list", nil, &entries); err != nil {
			return "", fmt.Errorf("config/entity_registry/list: %w", err)
		}
		for i := range entries {
			if entries[i].of(domain, platform) && entries[i].UniqueID == key {
				return entries[i].EntityID, nil
			}
		}
		if attempt == sceneWaitAttempts-1 {
			return "", fmt.Errorf("the new %s %s was written, but has no entity yet; Home Assistant may not load %ss.yaml", domain, key, domain)
		}
		select {
		case <-ctx.Done():
			return "", fmt.Errorf("look for the new %s's entity: %w", domain, ctx.Err())
		case <-time.After(sceneWaitStep):
		}
	}
}

const sceneChangeNote = " The owner is shown every entity the scene names, each decided by the owner's rules; one they do not " +
	"allow refuses the whole scene. Home Assistant reloads every scene when one is written."

func sceneCreate() Tool {
	return Tool{
		Name:  "scene_create",
		Title: "Create a scene",
		Description: "Creates a scene in Home Assistant's scene editor: a name, an optional icon, and the state each entity " +
			"is set to when the scene is activated." + sceneChangeNote + changeNote,
		Tier:      R2,
		InSession: true,
		Class:     rules.Configure(string(KindScene)), Subjects: Subjects{Source: SourceCreated, Creates: "scene"},
		Kind: KindScene,
		Endpoints: []Endpoint{
			REST(http.MethodGet, scenePath), REST(http.MethodPost, scenePath), Command("config/entity_registry/list"),
			Command("config/entity_registry/get"), REST(http.MethodDelete, scenePath).UndoOnly(),
		},
		InputSchema: json.RawMessage("{\n  \"type\": \"object\",\n  \"properties\": {\n    " + sceneFieldsSchema +
			"\n  },\n  \"required\": [\"name\", \"entities\"],\n  \"additionalProperties\": false\n}"),
		Plan: func(_ context.Context, _ Core, args json.RawMessage) (Change, error) {
			given, err := decodeFields(args)
			if err != nil {
				return Change{}, err
			}
			fields, err := sceneFields(given, "")
			if err != nil {
				return Change{}, err
			}
			for _, required := range []string{"name", "entities"} {
				if _, ok := fields[required]; !ok {
					return Change{}, fmt.Errorf("%s is required", required)
				}
			}
			after, err := json.Marshal(fields)
			if err != nil {
				return Change{}, fmt.Errorf("encode the requested state: %w", err)
			}
			key, err := newEditorKey("scene")
			if err != nil {
				return Change{}, err
			}
			return Change{
				Sentence: phrase.Sentence{Form: phrase.Create, Noun: sceneNoun},
				Key:      key, After: after, Left: sceneLeft(key),
				// The key is random and never a deleted scene's; read back
				// all the same. Core names the entity from the name.
				Restored: restoredReader("scene", scenePlatform, func() string { return key }, func() string { return "" }),
				Apply: func(ctx context.Context, core Core) (string, json.RawMessage, error) {
					// A POST on a key that is taken replaces that scene.
					var absent *hacore.StatusError
					_, err := sceneConfig(ctx, core, key)
					switch {
					case err == nil:
						return "", nil, fmt.Errorf("the key %s is taken; nothing was written", key)
					case !errors.As(err, &absent) || absent.Status != http.StatusNotFound:
						return "", nil, err
					}
					if err := postScene(ctx, core, key, after); err != nil {
						return "", nil, err
					}
					// Written, the scene is on record under its key and can
					// be undone, whether or not its entity appears.
					entity, err := sceneEntityOf(ctx, core, key)
					if err != nil {
						return "", nil, &Unconfirmed{Err: err}
					}
					return entity, json.RawMessage(fmt.Sprintf(`{"created":%q}`, entity)), nil
				},
			}, nil
		},
		// What was created is taken back by deleting it under the key the
		// journal holds (ADR 0008, step 2, decision 2).
		Revert: func(ctx context.Context, core Core, rec Recorded) (Change, error) {
			key, present, err := sceneRecorded(ctx, core, rec, rec.Held)
			if err != nil {
				return Change{}, err
			}
			// A creation whose entity never appeared is named by its key.
			object := rec.Object
			if object == "" {
				object = key
			}
			return Change{
				Sentence: phrase.Sentence{Form: phrase.Delete, Noun: sceneNoun, Object: object},
				Object:   rec.Object, Key: key, Before: present,
				Apply: func(ctx context.Context, core Core) (string, json.RawMessage, error) {
					if err := sceneUnchanged(ctx, core, key, present); err != nil {
						return "", nil, err
					}
					if err := core.Do(ctx, http.MethodDelete, scenePath, key, nil, nil); err != nil {
						return "", nil, fmt.Errorf("delete the scene %s: %w", key, err)
					}
					return object, json.RawMessage(fmt.Sprintf(`{"deleted":%q}`, object)), nil
				},
			}, nil
		},
	}
}

func sceneUpdate() Tool {
	return Tool{
		Name:  "scene_update",
		Title: "Change a scene",
		Description: "Changes one scene made in Home Assistant's scene editor: the fields given replace the stored ones, the " +
			"others stay. Given entities replace all entities of the scene." + sceneChangeNote + changeNote,
		Tier:      R2,
		InSession: true,
		Class:     rules.Configure(string(KindScene)), Subjects: Subjects{Source: SourceNamed, Of: rules.TargetEntity, Named: sceneNamed},
		Kind: KindScene,
		Endpoints: []Endpoint{
			Command("config/entity_registry/get"), REST(http.MethodGet, scenePath), REST(http.MethodPost, scenePath),
		},
		InputSchema: json.RawMessage("{\n  \"type\": \"object\",\n  \"properties\": {\n    " + sceneEntitySchema + ",\n    " +
			sceneFieldsSchema + "\n  },\n  \"required\": [\"entity_id\"],\n  \"additionalProperties\": false\n}"),
		Plan: func(ctx context.Context, core Core, args json.RawMessage) (Change, error) {
			given, err := decodeFields(args)
			if err != nil {
				return Change{}, err
			}
			entity, err := sceneEntity(given)
			if err != nil {
				return Change{}, err
			}
			fields, err := sceneFields(given, "entity_id")
			if err != nil {
				return Change{}, err
			}
			if len(fields) == 0 {
				return Change{}, errors.New("invalid arguments: name, icon or entities must be given")
			}
			key, name, err := sceneKey(ctx, core, entity)
			if err != nil {
				return Change{}, err
			}
			before, err := sceneHeld(ctx, core, key)
			if err != nil {
				return Change{}, err
			}
			after, err := sceneReplaced(before, fields)
			if err != nil {
				return Change{}, err
			}
			return planScene(entity, name, key, before, after)
		},
		// A change is taken back by posting the recorded state again,
		// under the recorded key: the entity may have been renamed since.
		Revert: func(ctx context.Context, core Core, rec Recorded) (Change, error) {
			key, present, err := sceneRecorded(ctx, core, rec, rec.Before)
			if err != nil {
				return Change{}, err
			}
			return planScene(rec.Object, "", key, present, rec.Before)
		},
	}
}

// sceneReplaced is the stored configuration with the given fields
// replaced. The metadata of an entity that is no longer in the scene is
// dropped, as the frontend's editor drops it
// (src/panels/config/scene/ha-scene-editor.ts:1065-1066 @9dd88a2).
func sceneReplaced(before json.RawMessage, fields map[string]json.RawMessage) (json.RawMessage, error) {
	var state map[string]json.RawMessage
	if err := json.Unmarshal(before, &state); err != nil || state == nil {
		return nil, errors.New("the scene's configuration is not an object")
	}
	for key, value := range fields {
		state[key] = value
	}
	if raw, ok := state["metadata"]; ok {
		var metadata, entities map[string]json.RawMessage
		if json.Unmarshal(raw, &metadata) == nil && json.Unmarshal(state["entities"], &entities) == nil && metadata != nil {
			for id := range metadata {
				if _, kept := entities[id]; !kept {
					delete(metadata, id)
				}
			}
			kept, err := json.Marshal(metadata)
			if err != nil {
				return nil, fmt.Errorf("encode the metadata: %w", err)
			}
			state["metadata"] = kept
		}
	}
	return json.Marshal(state)
}

// planScene plans replacing the scene under the key: before is what Core
// holds, after what the write leaves; the body posted is after without an
// id, which only a change recorded by 0.32.0 still holds.
func planScene(entity, name, key string, before, after json.RawMessage) (Change, error) {
	body, err := withoutID(after)
	if err != nil {
		return Change{}, err
	}
	return Change{
		Sentence: phrase.Sentence{Form: phrase.Change, Noun: sceneNoun, Object: entity},
		Object:   entity, Name: name, Key: key, Before: before, After: after, Left: sceneLeft(key),
		Apply: func(ctx context.Context, core Core) (string, json.RawMessage, error) {
			if err := sceneUnchanged(ctx, core, key, before); err != nil {
				return "", nil, err
			}
			if err := postScene(ctx, core, key, body); err != nil {
				return "", nil, err
			}
			return entity, json.RawMessage(fmt.Sprintf(`{"changed":%q}`, entity)), nil
		},
	}, nil
}

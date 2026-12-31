// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/SukramJ/ha-airlock/internal/phrase"
	"github.com/SukramJ/ha-airlock/internal/resolve"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// Areas, labels and the entity registry are registries of Home Assistant
// Core, changed through config/<registry>/create and /update
// (homeassistant/components/config/area_registry.py:42-152,
// label_registry.py:72-152, entity_registry.py:153-293, Core 3f8160ce7ff).
// Their update commands change only the keys a message holds
// (helpers/area_registry.py:381-430, helpers/label_registry.py:187-208,
// components/config/entity_registry.py:219-229), so the tools here change
// the fields a client names and leave the others as they are. A message
// holds the object's id and the client's checked fields, nothing else: never
// labels, which release objects for change.

// registryIDShape is the form Home Assistant gives the id of an area, a
// floor or a label: the slug of its name (helpers/area_registry.py:271-273,
// helpers/normalized_name_base_registry.py:70-77). An id of another form is
// refused, not passed on.
var registryIDShape = regexp.MustCompile(`^[a-z0-9_]{1,128}$`)

// picturePath is an image Home Assistant serves: every browser that shows
// the area requests it, so another address, or a path of the API that does
// something when it is requested, is none. It is what the frontend's picker
// writes, the uploaded image whole or at a size (src/data/image_upload.ts:
// 32-44, src/components/ha-picture-upload.ts:69 @3bbd1b2534) under the id
// Core gave it (components/image_upload/__init__.py:94, :194 @cdb49efc161),
// or a file of the owner's folder www. No segment begins with a dot and
// nothing is percent-encoded, so the path is the one requested.
var picturePath = regexp.MustCompile(`^(/api/image/serve/[0-9a-f]{32}/(original|256x256|512x512)|/local(/[A-Za-z0-9_~-][A-Za-z0-9._~-]*)+)$`)

// colorShape is color_hex of homeassistant/helpers/config_validation.py:461-471.
var colorShape = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

// themeColors are the named colours a label may have
// (homeassistant/components/config/label_registry.py:13-40).
var themeColors = []string{
	"primary", "accent", "disabled", "red", "pink", "purple", "deep-purple", "indigo", "blue", "light-blue", "cyan",
	"teal", "green", "light-green", "lime", "yellow", "amber", "orange", "deep-orange", "brown", "light-grey", "grey",
	"dark-grey", "blue-grey", "black", "white",
}

// registryField is one field of a registry entry a client may set.
type registryField struct {
	name   string
	schema string
	check  func(value json.RawMessage) error
	// nullable says that an update may clear the field with null. A
	// creation never sends null: Core's create schemas refuse it for some
	// fields, and a field left out is empty anyway.
	nullable bool
}

// registry declares the tools for the entries of one of Core's registries.
type registry struct {
	kind Kind
	// target is what an entry is to the owner's rules.
	target rules.TargetKind
	// noun is what an entry is called in a sentence, plural in English.
	noun   phrase.Noun
	plural string
	// command is the prefix of the registry's WebSocket commands, and
	// idKey the key that names an entry.
	command, idKey string
	fields         []registryField
	// shown are keys that are read, shown and bound, and never sent.
	shown []string
	// sets are keys whose value Home Assistant keeps as a set and sends in
	// no stated order (helpers/area_registry.py:88-104). They are sorted
	// before anything is shown or hashed.
	sets []string
	// references checks that what fields name exists.
	references func(ctx context.Context, core Core, fields map[string]json.RawMessage) error
	// unused checks that nothing refers to an entry before an undo of its
	// creation deletes it.
	unused func(ctx context.Context, core Core, id string) error
}

func registryTools() []Tool {
	return []Tool{
		areaRegistry.list(), areaRegistry.create(), areaRegistry.update(),
		floorList(),
		labelRegistry.list(), labelRegistry.create(), labelRegistry.update(),
		entityUpdate(),
	}
}

// areaRegistry has the fields of the area create and update schemas
// (components/config/area_registry.py:43-50, :112-120). Labels and the
// sensors of an area are shown and never changed here.
var areaRegistry = registry{
	kind: KindArea, target: rules.TargetArea, noun: phrase.Noun{English: "area", Article: "an", German: "Bereich", Gender: phrase.Masculine}, plural: "areas", command: "config/area_registry", idKey: "area_id",
	fields: []registryField{
		{name: "name", check: checkName, schema: `{"type": "string", "minLength": 1, "maxLength": 100, "description": "The area's name."}`},
		{name: "icon", check: checkIcon, nullable: true, schema: `{"type": ["string", "null"], "pattern": "^[a-z0-9-]{1,32}:[a-z0-9-]{1,64}$", "description": "An icon, for example mdi:sofa; null clears it."}`},
		{
			name: "floor_id", check: checkMatch("floor_id", registryIDShape, "of a floor id, such as ground_floor"), nullable: true,
			schema: `{"type": ["string", "null"], "pattern": "^[a-z0-9_]{1,128}$", "description": "The floor the area is on, as floor_list names it; null takes it off its floor."}`,
		},
		{name: "aliases", check: checkAliases, schema: `{"type": "array", "items": {"type": "string", "minLength": 1, "maxLength": 100}, "maxItems": 20, "uniqueItems": true, "description": "Other names of the area, for voice assistants. Replaces the present ones."}`},
		{name: "picture", check: checkPicture, nullable: true, schema: `{"type": ["string", "null"], "description": "An image this Home Assistant serves: an uploaded one, /api/image/serve/<id>/512x512, or a file of its folder www, such as /local/den.jpg; null clears it. Any other path or address is refused, except the one the area has."}`},
	},
	shown: []string{"labels", "temperature_entity_id", "humidity_entity_id"},
	sets:  []string{"aliases", "labels"},
	references: func(ctx context.Context, core Core, fields map[string]json.RawMessage) error {
		value, ok := fields["floor_id"]
		if !ok || isJSONNull(value) {
			return nil
		}
		var floor string
		_ = json.Unmarshal(value, &floor)
		// Core stores any floor id it is given
		// (helpers/area_registry.py:302-312, :398-410), so it is checked here.
		var floors []struct {
			ID string `json:"floor_id"`
		}
		if err := core.Call(ctx, "config/floor_registry/list", nil, &floors); err != nil {
			return fmt.Errorf("config/floor_registry/list: %w", err)
		}
		for _, f := range floors {
			if f.ID == floor {
				return nil
			}
		}
		return fmt.Errorf("there is no floor %s", floor)
	},
	unused: func(ctx context.Context, core Core, id string) error {
		return unassigned(ctx, core, "area_id", id)
	},
}

// labelRegistry has the fields of the label create and update schemas
// (components/config/label_registry.py:73-78, :126-132). A label carries no
// label; the gate keeps every label the owner's rules name out of reach.
var labelRegistry = registry{
	kind: KindLabel, target: rules.TargetLabel, noun: phrase.Noun{English: "label", Article: "a", German: "Label", Gender: phrase.Neuter}, plural: "labels", command: "config/label_registry", idKey: "label_id",
	fields: []registryField{
		{name: "name", check: checkName, schema: `{"type": "string", "minLength": 1, "maxLength": 100, "description": "The label's name."}`},
		{name: "color", check: checkColor, nullable: true, schema: `{"type": ["string", "null"], "description": "A colour, as #RRGGBB or one of the theme colours such as red, indigo, light-grey; null clears it."}`},
		{name: "icon", check: checkIcon, nullable: true, schema: `{"type": ["string", "null"], "pattern": "^[a-z0-9-]{1,32}:[a-z0-9-]{1,64}$", "description": "An icon, for example mdi:tag; null clears it."}`},
		{name: "description", check: checkText("description"), nullable: true, schema: `{"type": ["string", "null"], "maxLength": 255, "description": "What the label is for; null clears it."}`},
	},
	unused: func(ctx context.Context, core Core, id string) error {
		if err := unassigned(ctx, core, "labels", id); err != nil {
			return err
		}
		var areas []struct {
			ID     string   `json:"area_id"`
			Labels []string `json:"labels"`
		}
		if err := core.Call(ctx, "config/area_registry/list", nil, &areas); err != nil {
			return fmt.Errorf("config/area_registry/list: %w", err)
		}
		for _, a := range areas {
			if slices.Contains(a.Labels, id) {
				return inUse("the area %s carries the label %s", a.ID, id)
			}
		}
		return nil
	},
}

func checkAliases(value json.RawMessage) error {
	var aliases []json.RawMessage
	if jsonKind(value) != '[' || json.Unmarshal(value, &aliases) != nil || len(aliases) > 20 {
		return errors.New("aliases must be a list of at most 20 names")
	}
	seen := map[string]bool{}
	for _, raw := range aliases {
		if err := checkName(raw); err != nil {
			return fmt.Errorf("an alias: %w", err)
		}
		var alias string
		_ = json.Unmarshal(raw, &alias)
		// Core strips aliases and keeps them as a set
		// (components/config/area_registry.py:67-71): what it would keep
		// is what is asked for.
		if alias != strings.TrimSpace(alias) || seen[alias] {
			return errors.New("aliases must be distinct, without leading or trailing spaces")
		}
		seen[alias] = true
	}
	return nil
}

func checkPicture(value json.RawMessage) error {
	var path string
	if jsonKind(value) != '"' || json.Unmarshal(value, &path) != nil || len(path) > 255 || !picturePath.MatchString(path) {
		return errors.New("picture must be an uploaded image, /api/image/serve/<id>/512x512, or a file such as /local/den.jpg")
	}
	return nil
}

func checkColor(value json.RawMessage) error {
	var color string
	if jsonKind(value) == '"' && json.Unmarshal(value, &color) == nil && (colorShape.MatchString(color) || slices.Contains(themeColors, color)) {
		return nil
	}
	return errors.New("color must be #RRGGBB or one of " + strings.Join(themeColors, ", "))
}

// unassigned checks that no entity and no device names id under key: an
// area as area_id, a label in labels. The deleted entities and devices Home
// Assistant keeps are not in these lists (helpers/device_registry.py:4810-4816,
// helpers/entity_registry.py:2756-2760).
func unassigned(ctx context.Context, core Core, key, id string) error {
	for _, list := range []struct{ command, noun string }{
		{"config/entity_registry/list", "entity"},
		{"config/device_registry/list", "entry of the device registry"},
	} {
		var entries []map[string]json.RawMessage
		if err := core.Call(ctx, list.command, nil, &entries); err != nil {
			return fmt.Errorf("%s: %w", list.command, err)
		}
		for _, entry := range entries {
			var area string
			var labels []string
			switch {
			case key == "labels" && json.Unmarshal(entry["labels"], &labels) == nil && slices.Contains(labels, id),
				key == "area_id" && json.Unmarshal(entry["area_id"], &area) == nil && area == id:
				return inUse("an %s still refers to %s", list.noun, id)
			}
		}
	}
	return nil
}

// entries reads the registry, each entry as a state the journal can hold.
func (r registry) entries(ctx context.Context, core Core) (map[string]map[string]json.RawMessage, error) {
	var raw []map[string]json.RawMessage
	if err := core.Call(ctx, r.command+"/list", nil, &raw); err != nil {
		return nil, fmt.Errorf("%s/list: %w", r.command, err)
	}
	out := make(map[string]map[string]json.RawMessage, len(raw))
	for _, entry := range raw {
		var id string
		if err := json.Unmarshal(entry[r.idKey], &id); err != nil || id == "" {
			return nil, fmt.Errorf("%s/list: an entry has no %s", r.command, r.idKey)
		}
		state, err := r.state(entry)
		if err != nil {
			return nil, err
		}
		out[id] = state
	}
	return out, nil
}

// state is an entry as it is shown, bound and hashed: the declared fields
// and the shown keys, sets sorted, a missing key as null. The id and the
// timestamps are not part of it; modified_at moves with every write.
func (r registry) state(entry map[string]json.RawMessage) (map[string]json.RawMessage, error) {
	state := map[string]json.RawMessage{}
	keys := slices.Clone(r.shown)
	for _, f := range r.fields {
		keys = append(keys, f.name)
	}
	for _, key := range keys {
		value, ok := entry[key]
		if !ok {
			value = json.RawMessage("null")
		}
		if slices.Contains(r.sets, key) {
			sorted, err := sortedSet(value)
			if err != nil {
				return nil, fmt.Errorf("%s of an entry: %w", key, err)
			}
			value = sorted
		}
		state[key] = value
	}
	return state, nil
}

// sortedSet sorts a list of strings; null stays null.
func sortedSet(value json.RawMessage) (json.RawMessage, error) {
	if isJSONNull(value) {
		return value, nil
	}
	var items []string
	if err := json.Unmarshal(value, &items); err != nil {
		return nil, errors.New("not a list of strings")
	}
	slices.Sort(items)
	return json.Marshal(items)
}

// read returns one entry's state and its name.
func (r registry) read(ctx context.Context, core Core, id string) (state map[string]json.RawMessage, name string, err error) {
	all, err := r.entries(ctx, core)
	if err != nil {
		return nil, "", err
	}
	state, ok := all[id]
	if !ok {
		return nil, "", gone("there is no %s %s", r.noun.English, id)
	}
	_ = json.Unmarshal(state["name"], &name)
	return state, name, nil
}

// left reads an entry as a change's state after the write.
func (r registry) left(ctx context.Context, core Core, id string) (json.RawMessage, error) {
	state, _, err := r.read(ctx, core, id)
	if err != nil {
		return nil, err
	}
	return json.Marshal(state)
}

// unchanged refuses a write over an entry that is no longer what the plan
// read.
func (r registry) unchanged(ctx context.Context, core Core, id string, planned json.RawMessage) error {
	return unchangedSince(ctx, core, "the "+r.noun.English+" "+id, planned, func(ctx context.Context, core Core) (json.RawMessage, error) {
		return r.left(ctx, core, id)
	})
}

// given checks the fields a client named: declared, each checked, null only
// where an update may clear the field. held says whether the entry holds the
// value already, and is asked only for one the check refuses: what stands
// there may stay. It is nil for a creation.
func (r registry) given(args map[string]json.RawMessage, held func(key string, value json.RawMessage) bool) (map[string]json.RawMessage, error) {
	creation := held == nil
	fields := map[string]json.RawMessage{}
	for key, value := range args {
		if key == r.idKey && !creation {
			continue
		}
		i := slices.IndexFunc(r.fields, func(f registryField) bool { return f.name == key })
		if i < 0 {
			return nil, unknownField(key)
		}
		f := r.fields[i]
		switch {
		case isJSONNull(value) && (creation || !f.nullable):
			return nil, fmt.Errorf("%s cannot be null here", key)
		case isJSONNull(value):
		default:
			if err := f.check(value); err != nil && (creation || !held(key, value)) {
				return nil, err
			}
			if slices.Contains(r.sets, key) {
				sorted, err := sortedSet(value)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", key, err)
				}
				value = sorted
			}
		}
		fields[key] = value
	}
	if _, ok := fields["name"]; creation && !ok {
		return nil, errors.New("name is required")
	}
	if len(fields) == 0 {
		return nil, errors.New("invalid arguments: name at least one field to change")
	}
	return fields, nil
}

func (r registry) properties() string {
	parts := make([]string, 0, len(r.fields))
	for _, f := range r.fields {
		parts = append(parts, fmt.Sprintf("    %q: %s", f.name, f.schema))
	}
	return strings.Join(parts, ",\n")
}

func (r registry) idSchema() string {
	return fmt.Sprintf(`%q: {"type": "string", "pattern": "^[a-z0-9_]{1,128}$", "description": "The %s's id, as %s_list names it."}`,
		r.idKey, strings.TrimSuffix(r.idKey, "_id"), strings.TrimSuffix(r.idKey, "_id"))
}

func (r registry) list() Tool {
	return Tool{
		Name:        strings.TrimSuffix(r.idKey, "_id") + "_list",
		Title:       "List " + r.plural,
		Description: fmt.Sprintf("Returns the %s of Home Assistant, each with its id and what is stored for it.", r.plural),
		Tier:        R0,
		Class:       rules.Read, Subjects: Subjects{Source: SourceListed, Of: r.target},
		Result:      Shape{Items: r.plural, ID: r.idKey},
		Endpoints:   []Endpoint{Command(r.command + "/list")},
		InputSchema: json.RawMessage("{\n  \"type\": \"object\",\n  \"properties\": {},\n  \"additionalProperties\": false\n}"),
		Handler: func(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
			if given, err := decodeFields(args); err != nil || len(given) != 0 {
				return nil, errors.New("invalid arguments: this tool takes none")
			}
			all, err := r.entries(ctx, core)
			if err != nil {
				return nil, err
			}
			out := make([]map[string]json.RawMessage, 0, len(all))
			for _, id := range slices.Sorted(maps.Keys(all)) {
				entry := maps.Clone(all[id])
				entry[r.idKey], _ = json.Marshal(id)
				out = append(out, entry)
			}
			encoded, err := json.Marshal(map[string]any{r.plural: out})
			if err != nil {
				return nil, fmt.Errorf("encode result: %w", err)
			}
			return encoded, nil
		},
	}
}

func (r registry) create() Tool {
	name := strings.TrimSuffix(r.idKey, "_id")
	endpoints := []Endpoint{Command(r.command + "/create"), Command(r.command + "/list")}
	note, subjects := "", Subjects{Source: SourceCreated}
	switch r.kind {
	case KindArea:
		endpoints = append(endpoints, Command("config/floor_registry/list"))
		subjects = Subjects{Source: SourceCreated, Of: rules.TargetArea, Places: placeFloor}
		note = " Home Assistant gives the area its id from the name; no area is created while an area one of the owner's rules names is missing."
	case KindLabel:
		note = " Home Assistant gives the label its id from the name; no label is created while a label one of the owner's rules names is missing."
		// The undo of a label's creation also reads which areas carry it.
		endpoints = append(endpoints, Command("config/area_registry/list").UndoOnly())
	default:
	}
	if r.unused != nil {
		endpoints = append(endpoints, Command(r.command+"/delete").UndoOnly(),
			Command("config/entity_registry/list").UndoOnly(), Command("config/device_registry/list").UndoOnly())
	}
	return Tool{
		Name:        name + "_create",
		Title:       "Create " + r.noun.Indefinite(),
		Description: "Creates " + r.noun.Indefinite() + "." + note + changeNote,
		Tier:        R2,
		InSession:   true,
		Class:       rules.Configure(string(r.kind)), Subjects: subjects,
		Kind:      r.kind,
		Endpoints: endpoints,
		InputSchema: json.RawMessage(fmt.Sprintf("{\n  \"type\": \"object\",\n  \"properties\": {\n%s\n  },\n"+
			"  \"required\": [\"name\"],\n  \"additionalProperties\": false\n}", r.properties())),
		Plan: func(ctx context.Context, core Core, args json.RawMessage) (Change, error) {
			given, err := decodeFields(args)
			if err != nil {
				return Change{}, err
			}
			fields, err := r.given(given, nil)
			if err != nil {
				return Change{}, err
			}
			if r.references != nil {
				if err := r.references(ctx, core, fields); err != nil {
					return Change{}, err
				}
			}
			after, err := json.Marshal(fields)
			if err != nil {
				return Change{}, fmt.Errorf("encode the requested state: %w", err)
			}
			return Change{
				Sentence: phrase.Sentence{Form: phrase.Create, Noun: r.noun}, After: after, Left: r.left,
				Apply: func(ctx context.Context, core Core) (string, json.RawMessage, error) {
					var created map[string]json.RawMessage
					if err := core.Call(ctx, r.command+"/create", fields, &created); err != nil {
						return "", nil, fmt.Errorf("%s/create: %w", r.command, err)
					}
					var id string
					if err := json.Unmarshal(created[r.idKey], &id); err != nil || id == "" {
						return "", nil, fmt.Errorf("%s/create: the answer names no %s", r.command, r.idKey)
					}
					return id, json.RawMessage(fmt.Sprintf(`{"created":%q}`, id)), nil
				},
			}, nil
		},
		// What was created is taken back by deleting it, and only while
		// nothing refers to it: a deletion takes every assignment with it.
		Revert: func(ctx context.Context, core Core, rec Recorded) (Change, error) {
			if r.unused == nil {
				return Change{}, errors.New("a creation of " + r.noun.Indefinite() + " is not undone")
			}
			present, name, err := r.read(ctx, core, rec.Object)
			if err != nil {
				return Change{}, err
			}
			if err := r.unused(ctx, core, rec.Object); err != nil {
				return Change{}, err
			}
			before, err := json.Marshal(present)
			if err != nil {
				return Change{}, fmt.Errorf("encode the present state: %w", err)
			}
			return Change{
				Sentence: phrase.Sentence{Form: phrase.Delete, Noun: r.noun, Object: rec.Object}, Object: rec.Object, Name: name, Before: before,
				Apply: func(ctx context.Context, core Core) (string, json.RawMessage, error) {
					if err := r.unchanged(ctx, core, rec.Object, before); err != nil {
						return "", nil, err
					}
					if err := r.unused(ctx, core, rec.Object); err != nil {
						return "", nil, &NotWritten{Err: err}
					}
					if err := core.Call(ctx, r.command+"/delete", map[string]string{r.idKey: rec.Object}, nil); err != nil {
						return "", nil, fmt.Errorf("%s/delete: %w", r.command, err)
					}
					return rec.Object, json.RawMessage(fmt.Sprintf(`{"deleted":%q}`, rec.Object)), nil
				},
			}, nil
		},
	}
}

// subject is the entry an update names.
func (r registry) subject(given map[string]json.RawMessage) (string, error) {
	var id string
	if err := json.Unmarshal(given[r.idKey], &id); err != nil || !registryIDShape.MatchString(id) {
		return "", fmt.Errorf("%s must be an id such as living_room", r.idKey)
	}
	return id, nil
}

// named is the subject of an update, with the check its plan applies.
func (r registry) named(args json.RawMessage) ([]string, error) {
	given, err := decodeFields(args)
	if err != nil {
		return nil, err
	}
	id, err := r.subject(given)
	if err != nil {
		return nil, err
	}
	return []string{id}, nil
}

func (r registry) update() Tool {
	name := strings.TrimSuffix(r.idKey, "_id")
	endpoints := []Endpoint{Command(r.command + "/list"), Command(r.command + "/update")}
	release, subjects := " The owner's rules decide which "+name+"s may be changed.", Subjects{Source: SourceNamed, Of: r.target, Named: r.named}
	switch r.kind {
	case KindArea:
		endpoints = append(endpoints, Command("config/floor_registry/list"))
		subjects.Places = placeFloor
	case KindLabel:
		release = " A label that one of the owner's rules names is not changed."
	default:
	}
	return Tool{
		Name:  name + "_update",
		Title: "Change " + r.noun.Indefinite(),
		Description: "Changes the fields of one " + name + " that are named; the others stay as they are." + release +
			changeNote,
		Tier:      R2,
		InSession: true,
		Class:     rules.Configure(string(r.kind)), Subjects: subjects,
		Kind:      r.kind,
		Endpoints: endpoints,
		InputSchema: json.RawMessage(fmt.Sprintf("{\n  \"type\": \"object\",\n  \"properties\": {\n    %s,\n%s\n  },\n"+
			"  \"required\": [%q],\n  \"additionalProperties\": false\n}", r.idSchema(), r.properties(), r.idKey)),
		Plan: func(ctx context.Context, core Core, args json.RawMessage) (Change, error) {
			given, err := decodeFields(args)
			if err != nil {
				return Change{}, err
			}
			id, err := r.subject(given)
			if err != nil {
				return Change{}, err
			}
			fields, err := r.given(given, func(key string, value json.RawMessage) bool {
				present, _, err := r.read(ctx, core, id)
				return err == nil && sameJSON(present[key], value)
			})
			if err != nil {
				return Change{}, err
			}
			if r.references != nil {
				if err := r.references(ctx, core, fields); err != nil {
					return Change{}, err
				}
			}
			return r.planUpdate(ctx, core, id, fields)
		},
		// A change is taken back by writing the fields as they were. They
		// were read from Home Assistant, so they pass unchecked; what they
		// name is checked again, as it may be gone since.
		Revert: func(ctx context.Context, core Core, rec Recorded) (Change, error) {
			var recorded map[string]json.RawMessage
			if err := json.Unmarshal(rec.Before, &recorded); err != nil {
				return Change{}, fmt.Errorf("the recorded state is not an object: %w", err)
			}
			fields := map[string]json.RawMessage{}
			for _, f := range r.fields {
				if value, ok := recorded[f.name]; ok {
					fields[f.name] = value
				}
			}
			if r.references != nil {
				if err := r.references(ctx, core, fields); err != nil {
					return Change{}, err
				}
			}
			return r.planUpdate(ctx, core, rec.Object, fields)
		},
	}
}

// planUpdate plans writing the given fields of one entry.
func (r registry) planUpdate(ctx context.Context, core Core, id string, fields map[string]json.RawMessage) (Change, error) {
	present, name, err := r.read(ctx, core, id)
	if err != nil {
		return Change{}, err
	}
	requested := maps.Clone(present)
	maps.Copy(requested, fields)
	before, err := json.Marshal(present)
	if err != nil {
		return Change{}, fmt.Errorf("encode the present state: %w", err)
	}
	after, err := json.Marshal(requested)
	if err != nil {
		return Change{}, fmt.Errorf("encode the requested state: %w", err)
	}
	return Change{
		Sentence: phrase.Sentence{Form: phrase.Change, Noun: r.noun, Object: id}, Object: id, Name: name,
		Before: before, After: after, Left: r.left,
		Apply: func(ctx context.Context, core Core) (string, json.RawMessage, error) {
			if err := r.unchanged(ctx, core, id, before); err != nil {
				return "", nil, err
			}
			message := maps.Clone(fields)
			message[r.idKey], _ = json.Marshal(id)
			if err := core.Call(ctx, r.command+"/update", message, nil); err != nil {
				return "", nil, fmt.Errorf("%s/update: %w", r.command, err)
			}
			return id, json.RawMessage(fmt.Sprintf(`{"changed":%q}`, id)), nil
		},
	}, nil
}

// floorList names the floors, so that an area can be put on one.
func floorList() Tool {
	return Tool{
		Name:        "floor_list",
		Title:       "List floors",
		Description: "Returns the floors of Home Assistant, each with its id, name, level, icon and aliases.",
		Tier:        R0,
		Class:       rules.Read, Subjects: Subjects{Source: SourceListed, Of: rules.TargetFloor},
		Result:      Shape{Items: "floors", ID: "floor_id"},
		Endpoints:   []Endpoint{Command("config/floor_registry/list")},
		InputSchema: json.RawMessage("{\n  \"type\": \"object\",\n  \"properties\": {},\n  \"additionalProperties\": false\n}"),
		Handler: func(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
			if given, err := decodeFields(args); err != nil || len(given) != 0 {
				return nil, errors.New("invalid arguments: this tool takes none")
			}
			// The fields of homeassistant/components/config/floor_registry.py:158-168.
			var floors []struct {
				ID      string   `json:"floor_id"`
				Name    string   `json:"name"`
				Level   *int     `json:"level"`
				Icon    *string  `json:"icon"`
				Aliases []string `json:"aliases"`
			}
			if err := core.Call(ctx, "config/floor_registry/list", nil, &floors); err != nil {
				return nil, fmt.Errorf("config/floor_registry/list: %w", err)
			}
			for i := range floors {
				slices.Sort(floors[i].Aliases)
			}
			encoded, err := json.Marshal(map[string]any{"floors": floors})
			if err != nil {
				return nil, fmt.Errorf("encode result: %w", err)
			}
			return encoded, nil
		},
	}
}

// entityFields are what entity_update changes of an entity's registry
// entry: name, icon and area, nothing else (ADR 0006). The update command
// takes more (components/config/entity_registry.py:156-196); this server
// sends none of it.
var entityFields = []registryField{
	{name: "name", check: checkName, nullable: true, schema: `{"type": ["string", "null"], "minLength": 1, "maxLength": 100, "description": "The entity's name; null gives it back the name its integration gives it."}`},
	{name: "icon", check: checkIcon, nullable: true, schema: `{"type": ["string", "null"], "pattern": "^[a-z0-9-]{1,32}:[a-z0-9-]{1,64}$", "description": "An icon, for example mdi:lamp; null gives it back its own."}`},
	{name: "area_id", check: checkMatch("area_id", registryIDShape, "of an area id, such as living_room"), nullable: true, schema: `{"type": ["string", "null"], "pattern": "^[a-z0-9_]{1,128}$", "description": "The area, as area_list names it; null makes the entity follow its device's area."}`},
}

// entityState reads the fields entity_update changes from an entity's
// registry entry, the name Home Assistant shows for it, and the entry's id,
// which stays when the entity id is given to another entity
// (helpers/entity_registry.py:1716-1735 @cdb49efc161).
func entityState(ctx context.Context, core Core, entity string) (state map[string]json.RawMessage, name, entryID string, err error) {
	var entry map[string]json.RawMessage
	if err := core.Call(ctx, "config/entity_registry/get", map[string]string{"entity_id": entity}, &entry); err != nil {
		return nil, "", "", fmt.Errorf("config/entity_registry/get: %w", err)
	}
	_ = json.Unmarshal(entry["id"], &entryID)
	state = map[string]json.RawMessage{}
	for _, f := range entityFields {
		value, ok := entry[f.name]
		if !ok {
			value = json.RawMessage("null")
		}
		state[f.name] = value
	}
	var own, original *string
	_ = json.Unmarshal(entry["name"], &own)
	_ = json.Unmarshal(entry["original_name"], &original)
	switch {
	case own != nil && *own != "":
		name = *own
	case original != nil:
		name = *original
	}
	return state, name, entryID, nil
}

// entitySubject is the entity entity_update names.
func entitySubject(given map[string]json.RawMessage) (string, error) {
	var entity string
	if err := json.Unmarshal(given["entity_id"], &entity); err != nil || !entityIDShape.MatchString(entity) {
		return "", errors.New("entity_id must be an entity id such as light.kitchen")
	}
	return entity, nil
}

// namedEntity is the subject of entity_update, with the check its plan
// applies.
func namedEntity(args json.RawMessage) ([]string, error) {
	given, err := decodeFields(args)
	if err != nil {
		return nil, err
	}
	entity, err := entitySubject(given)
	if err != nil {
		return nil, err
	}
	return []string{entity}, nil
}

// placeArea is what entity_update sets that a selector reads: the
// entity's own area. null clears it, and the entity follows its device's
// area again.
func placeArea(args json.RawMessage) (resolve.Placement, error) {
	value, set, err := placed(args, "area_id")
	if err != nil || !set {
		return resolve.Placement{}, err
	}
	return resolve.Placement{Area: &value}, nil
}

// placeFloor is what area_create and area_update set that a selector
// reads: the area's floor.
func placeFloor(args json.RawMessage) (resolve.Placement, error) {
	value, set, err := placed(args, "floor_id")
	if err != nil || !set {
		return resolve.Placement{}, err
	}
	return resolve.Placement{Floor: &value}, nil
}

// placed reads one field a call sets: set is false when the call leaves
// it as it is, and a null is the empty string.
func placed(args json.RawMessage, key string) (value string, set bool, err error) {
	given, err := decodeFields(args)
	if err != nil {
		return "", false, err
	}
	raw, ok := given[key]
	if !ok {
		return "", false, nil
	}
	var v *string
	if err := json.Unmarshal(raw, &v); err != nil {
		return "", false, fmt.Errorf("%s: %w", key, err)
	}
	if v == nil {
		return "", true, nil
	}
	return *v, true, nil
}

func entityUpdate() Tool {
	properties := make([]string, 0, len(entityFields))
	for _, f := range entityFields {
		properties = append(properties, fmt.Sprintf("    %q: %s", f.name, f.schema))
	}
	return Tool{
		Name:  "entity_update",
		Title: "Change an entity's name, icon or area",
		Description: "Changes the name, the icon or the area of one entity in Home Assistant's entity registry; fields " +
			"left out stay as they are. The owner's rules decide which entities may be changed, and where to." + changeNote,
		Tier:      R2,
		InSession: true,
		Class:     rules.Configure(string(KindEntity)), Subjects: Subjects{Source: SourceNamed, Of: rules.TargetEntity, Named: namedEntity, Places: placeArea},
		Kind: KindEntity,
		Endpoints: []Endpoint{
			Command("config/entity_registry/get"), Command("config/area_registry/list"), Command("config/entity_registry/update"),
		},
		InputSchema: json.RawMessage(fmt.Sprintf("{\n  \"type\": \"object\",\n  \"properties\": {\n    "+
			`"entity_id": {"type": "string", "pattern": "^[a-z0-9_]{1,64}\\.[a-z0-9_]{1,128}$", "description": "The entity, for example light.kitchen."}`+
			",\n%s\n  },\n  \"required\": [\"entity_id\"],\n  \"additionalProperties\": false\n}", strings.Join(properties, ",\n"))),
		Plan: func(ctx context.Context, core Core, args json.RawMessage) (Change, error) {
			given, err := decodeFields(args)
			if err != nil {
				return Change{}, err
			}
			entity, err := entitySubject(given)
			if err != nil {
				return Change{}, err
			}
			delete(given, "entity_id")
			fields := map[string]json.RawMessage{}
			for key, value := range given {
				i := slices.IndexFunc(entityFields, func(f registryField) bool { return f.name == key })
				if i < 0 {
					return Change{}, unknownField(key)
				}
				// An empty name is a value of its own in Home Assistant
				// (helpers/entity_registry.py:330-336); a client clears
				// the name with null.
				if !isJSONNull(value) {
					if err := entityFields[i].check(value); err != nil {
						return Change{}, err
					}
				}
				fields[key] = value
			}
			if len(fields) == 0 {
				return Change{}, errors.New("invalid arguments: name at least one field to change")
			}
			if err := areaExists(ctx, core, fields["area_id"]); err != nil {
				return Change{}, err
			}
			return planEntityUpdate(ctx, core, entity, fields)
		},
		// A change is taken back by writing the three fields as they were,
		// and only into an area that still exists.
		Revert: func(ctx context.Context, core Core, rec Recorded) (Change, error) {
			var recorded map[string]json.RawMessage
			if err := json.Unmarshal(rec.Before, &recorded); err != nil {
				return Change{}, fmt.Errorf("the recorded state is not an object: %w", err)
			}
			fields := map[string]json.RawMessage{}
			for _, f := range entityFields {
				if value, ok := recorded[f.name]; ok {
					fields[f.name] = value
				}
			}
			if err := areaExists(ctx, core, fields["area_id"]); err != nil {
				return Change{}, err
			}
			change, err := planEntityUpdate(ctx, core, rec.Object, fields)
			if err != nil {
				return Change{}, err
			}
			if err := sameIdentity(rec, change.Identity, rec.Object); err != nil {
				return Change{}, err
			}
			return change, nil
		},
	}
}

// areaExists checks an area id a client gave: Core stores any it is given
// (helpers/entity_registry.py:2085-2132).
func areaExists(ctx context.Context, core Core, value json.RawMessage) error {
	if len(value) == 0 || isJSONNull(value) {
		return nil
	}
	var id string
	_ = json.Unmarshal(value, &id)
	if _, _, err := areaRegistry.read(ctx, core, id); err != nil {
		if errors.Is(err, ErrGone) {
			// The area is gone, not the object that names it.
			return errors.New(err.Error())
		}
		return err
	}
	return nil
}

// entityNoun is what an entity of the entity registry is called in a
// sentence.
func entityNoun() phrase.Noun {
	return phrase.Noun{English: "entity", Article: "an", German: "Entität", Gender: phrase.Feminine}
}

func planEntityUpdate(ctx context.Context, core Core, entity string, fields map[string]json.RawMessage) (Change, error) {
	present, name, entryID, err := entityState(ctx, core, entity)
	if err != nil {
		return Change{}, err
	}
	requested := maps.Clone(present)
	maps.Copy(requested, fields)
	before, err := json.Marshal(present)
	if err != nil {
		return Change{}, fmt.Errorf("encode the present state: %w", err)
	}
	after, err := json.Marshal(requested)
	if err != nil {
		return Change{}, fmt.Errorf("encode the requested state: %w", err)
	}
	return Change{
		Sentence: phrase.Sentence{Form: phrase.Change, Noun: entityNoun(), Object: entity}, Object: entity, Name: name, Identity: entryID, Before: before, After: after,
		Left: func(ctx context.Context, core Core, entity string) (json.RawMessage, error) {
			state, _, _, err := entityState(ctx, core, entity)
			if err != nil {
				return nil, err
			}
			return json.Marshal(state)
		},
		Apply: func(ctx context.Context, core Core) (string, json.RawMessage, error) {
			if err := unchangedSince(ctx, core, entity, before, func(ctx context.Context, core Core) (json.RawMessage, error) {
				state, _, now, err := entityState(ctx, core, entity)
				if err != nil {
					return nil, err
				}
				if now != entryID {
					return nil, fmt.Errorf("%s stands for another entity since it was read", entity)
				}
				return json.Marshal(state)
			}); err != nil {
				return "", nil, err
			}
			message := maps.Clone(fields)
			message["entity_id"], _ = json.Marshal(entity)
			if err := core.Call(ctx, "config/entity_registry/update", message, nil); err != nil {
				return "", nil, fmt.Errorf("config/entity_registry/update: %w", err)
			}
			return entity, json.RawMessage(fmt.Sprintf(`{"changed":%q}`, entity)), nil
		},
	}, nil
}

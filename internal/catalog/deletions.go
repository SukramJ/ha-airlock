// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"bytes"
	"context"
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

// What Core does on a deletion and on a creation under the same key, read
// at cb180946f06 and measured on the owner's instance (notes/adr0008-
// delete-plan.md §1, the hand-over of 2026-12-02): DELETE of
// /api/config/{scene,script,automation}/config/{key} removes the item and
// answers before its hook removes the registry entry
// (components/config/view.py:147-165, config/automation.py:29-38).
// Core keeps the removed entry for 30 days (helpers/entity_registry.py:97,
// :1826-1862), and an entity created under the same unique id takes it
// back: its registry id, labels, area, name, icon, aliases, categories,
// options, disabled_by and hidden_by, and its entity id while that is free
// (:1689-1712). Whether an automation is on is state, not registry: it
// comes back from the restore store by the registry id
// (helpers/restore_state.py:227-231), which keeps a state older than 7
// days only until Core restarts (:33, :294-306).

// The windows within which the undo of a deletion is offered: Core's own
// periods less one day, so that what Core restores is still there when the
// undo runs (ADR 0006: a deletion is offered only where an undo can restore
// what was deleted).
const (
	// DeletedEntryKept is how long after a deletion Core is relied on to
	// give the registry entry back (helpers/entity_registry.py:97
	// @cb180946f06: 30 days).
	DeletedEntryKept = 29 * 24 * time.Hour
	// DeletedStateKept is how long after a deletion Core is relied on to
	// give an automation's state back (helpers/restore_state.py:33
	// @cb180946f06: 7 days across a restart). It bounds the undo of an
	// automation recorded as switched off, which would come back on
	// without it.
	DeletedStateKept = 6 * 24 * time.Hour
)

// safetyWait bounds each step that keeps an automation the owner had
// switched off from running after an undo, and the deletion of a helper that
// came back wrong: they do not run on the request's time, which may have
// ended.
const safetyWait = 10 * time.Second

// ErrExpired marks a Revert's error where the deletion is older than what
// Home Assistant keeps of the deleted object: an undo would not give it
// back as it was.
var ErrExpired = errors.New("home assistant no longer keeps what belonged to the deleted object")

// Differs is the error the way back of a deletion returns when it created
// the object again and Home Assistant gave back less than was recorded:
// the fields of Attached that differ. The change is undone all the same.
type Differs struct{ Fields []string }

func (d *Differs) Error() string {
	return "undone, but home assistant did not give back: " + strings.Join(d.Fields, ", ")
}

// attachedKeys are the keys of a registry entry that Core keeps beside a
// deleted object and gives back by itself (helpers/entity_registry.py:
// 1689-1712 @cb180946f06), as config/entity_registry/get answers them
// (helpers/entity_registry.py:404-420, :435). They are recorded and
// compared, never written: labels are what the owner's rules select on
// (ADR 0006).
var attachedKeys = []string{
	"entity_id", "id", "labels", "area_id", "name", "icon", "aliases", "categories", "disabled_by", "hidden_by", "options",
}

// attachedState is the key under which Attached holds whether an
// automation is on.
const attachedState = "state"

// statePath is Core's REST endpoint of one entity's state
// (components/api/__init__.py:243-259 @cb180946f06): the state, or 404.
const statePath = "/api/states/{key}"

// referrerKeys are the keys of search/related's answer for an entity that
// name what refers to it (components/search/__init__.py:401-433
// @cb180946f06); the answer's other keys are the entity's own area, floor,
// device, config entry, labels and integration (:406-408, :663-695).
var referrerKeys = []string{"automation", "script", "scene", "group", "person"}

// editor is one of Home Assistant's configuration editors, as far as a
// deletion and its undo read and write it.
type editor struct {
	kind             Kind
	domain, platform string
	path             string
	noun             phrase.Noun
	entitySchema     string
	// switched says Attached records whether the object is on, which
	// Core keeps as state.
	switched bool
	entity   func(given map[string]json.RawMessage) (string, error)
	named    func(args json.RawMessage) ([]string, error)
	key      func(ctx context.Context, core Core, entity string) (key, name string, err error)
	// held reads the stored item without its id, as a change records it.
	held func(ctx context.Context, core Core, key string) (json.RawMessage, error)
	post func(ctx context.Context, core Core, key string, body json.RawMessage) error
	note string
}

func sceneEditor() editor {
	return editor{
		kind: KindScene, domain: "scene", platform: scenePlatform, path: scenePath, noun: sceneNoun,
		entitySchema: sceneEntitySchema, entity: sceneEntity, named: sceneNamed, key: sceneKey, held: sceneHeld, post: postScene,
		note: " Once deleted, the scene can no longer be activated, and whatever activates it fails.",
	}
}

func scriptEditor() editor {
	return editor{
		kind: KindScript, domain: "script", platform: scriptPlatform, path: scriptPath, noun: scriptNoun,
		entitySchema: scriptEntitySchema, entity: scriptEntity, named: scriptNamed, key: scriptKey, held: scriptConfig, post: postScript,
		note: " Once deleted, the script's runs in progress are stopped and its action script.<key> is gone, so " +
			"whatever calls it fails.",
	}
}

func automationEditor() editor {
	return editor{
		kind: KindAutomation, domain: "automation", platform: automationPlatform, path: automationPath, noun: automationNoun,
		entitySchema: automationEntitySchema, entity: automationEntity, named: automationNamed, key: automationKey,
		held: automationHeld, post: postAutomation, switched: true,
		note: " Once deleted, the automation no longer runs, so what it did by itself no longer happens; its runs in " +
			"progress are stopped.",
	}
}

const deleteNote = " The owner is shown the stored configuration, every entity it names, each decided by the owner's " +
	"rules as for a write, and what refers to it; one entity they do not allow refuses the deletion. What refers to " +
	"it is not changed. An undo is offered for 29 days (6 for an automation that is switched off) and creates it " +
	"again under its key, with what Home Assistant kept of it."

// remove is the editor's delete tool. The forward DELETE is declared
// plainly; the POST and the registry list are for its undo only, so the
// tool cannot write configuration forward.
func (e editor) remove() Tool {
	endpoints := []Endpoint{
		Command("config/entity_registry/get"), REST(http.MethodGet, e.path), REST(http.MethodDelete, e.path),
		Command("search/related"),
	}
	if e.switched {
		endpoints = append(endpoints, REST(http.MethodGet, statePath))
	}
	endpoints = append(endpoints, REST(http.MethodPost, e.path).UndoOnly(), Command("config/entity_registry/list").UndoOnly())
	return Tool{
		Name:  e.domain + "_delete",
		Title: "Delete " + e.noun.Article + " " + e.noun.English,
		Description: "Deletes one " + e.noun.English + " made in Home Assistant's " + e.noun.English + " editor, and its " +
			"entity." + e.note + deleteNote + changeNote,
		Tier:      R2,
		InSession: true,
		Class:     rules.Configure(string(e.kind)), Subjects: Subjects{Source: SourceNamed, Of: rules.TargetEntity, Named: e.named},
		Kind:      e.kind,
		Endpoints: endpoints,
		InputSchema: json.RawMessage("{\n  \"type\": \"object\",\n  \"properties\": {\n    " + e.entitySchema +
			"\n  },\n  \"required\": [\"entity_id\"],\n  \"additionalProperties\": false\n}"),
		Plan: func(ctx context.Context, core Core, args json.RawMessage) (Change, error) {
			given, err := decodeFields(args)
			if err != nil {
				return Change{}, err
			}
			entity, err := e.entity(given)
			if err != nil {
				return Change{}, err
			}
			if len(given) != 1 {
				return Change{}, errors.New("invalid arguments: only entity_id is taken")
			}
			return e.planDelete(ctx, core, entity)
		},
		Revert: e.revertDelete,
	}
}

// planDelete plans deleting the object an entity stands for: the state
// before is the stored item, Attached what Home Assistant keeps beside
// it, Referrers what names the entity. There is no state after.
func (e editor) planDelete(ctx context.Context, core Core, entity string) (Change, error) {
	key, name, err := e.key(ctx, core, entity)
	if err != nil {
		return Change{}, err
	}
	before, err := e.held(ctx, core, key)
	if err != nil {
		return Change{}, err
	}
	attached, err := e.attached(ctx, core, entity)
	if err != nil {
		return Change{}, err
	}
	referrers, err := referrersOf(ctx, core, entity)
	if err != nil {
		return Change{}, err
	}
	return Change{
		Sentence: phrase.Sentence{Form: phrase.Delete, Noun: e.noun, Object: entity},
		Object:   entity, Name: name, Key: key, Before: before, Attached: attached, Referrers: referrers,
		Apply: func(ctx context.Context, core Core) (string, json.RawMessage, error) {
			// An item gone since the plan is refused here too: Core answers
			// a DELETE of a key it does not hold 400, which says nothing
			// (components/config/view.py:156-157 @cb180946f06).
			if err := unchangedSince(ctx, core, "the "+e.noun.English, before, func(ctx context.Context, core Core) (json.RawMessage, error) {
				return e.held(ctx, core, key)
			}); err != nil {
				return "", nil, err
			}
			if err := core.Do(ctx, http.MethodDelete, e.path, key, nil, nil); err != nil {
				return "", nil, unanswered(fmt.Errorf("delete the %s %s: %w", e.noun.English, key, err))
			}
			result := json.RawMessage(fmt.Sprintf(`{"deleted":%q}`, entity))
			// Core answers before its hook removes the entry
			// (components/config/view.py:162-165 @cb180946f06). Deleted,
			// the item is on record and can be undone, whether or not the
			// entry goes.
			if err := e.entryGone(ctx, core, entity); err != nil {
				return entity, result, &Unconfirmed{Err: err}
			}
			return entity, result, nil
		},
	}, nil
}

// entryGone waits until the registry no longer holds the entity.
func (e editor) entryGone(ctx context.Context, core Core, entity string) error {
	for attempt := 0; ; attempt++ {
		var entry json.RawMessage
		err := core.Call(ctx, "config/entity_registry/get", map[string]string{"entity_id": entity}, &entry)
		var command *hacore.CommandError
		switch {
		case errors.As(err, &command) && command.Code == "not_found":
			return nil
		case err != nil:
			return fmt.Errorf("config/entity_registry/get: %w", err)
		}
		if attempt == sceneWaitAttempts-1 {
			return fmt.Errorf("the %s was deleted, but Home Assistant still holds its entity %s", e.noun.English, entity)
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for the removal of %s: %w", entity, ctx.Err())
		case <-time.After(sceneWaitStep):
		}
	}
}

// attached reads what Home Assistant keeps beside the object and gives
// back by itself, as one JSON object of attachedKeys (labels sorted: Core
// keeps them as a set), and for an editor that is switched, its state.
func (e editor) attached(ctx context.Context, core Core, entity string) (json.RawMessage, error) {
	out, err := attachedEntry(ctx, core, entity, attachedKeys)
	if err != nil {
		return nil, err
	}
	if e.switched {
		state, err := stateOf(ctx, core, entity)
		if err != nil {
			return nil, err
		}
		out[attachedState], _ = json.Marshal(state)
	}
	return json.Marshal(out)
}

// attachedEntry reads the given keys of an entity's registry entry, the
// labels sorted.
func attachedEntry(ctx context.Context, core Core, entity string, keys []string) (map[string]json.RawMessage, error) {
	var entry map[string]json.RawMessage
	if err := core.Call(ctx, "config/entity_registry/get", map[string]string{"entity_id": entity}, &entry); err != nil {
		return nil, fmt.Errorf("config/entity_registry/get: %w", err)
	}
	out := map[string]json.RawMessage{}
	for _, k := range keys {
		if v, ok := entry[k]; ok {
			out[k] = v
		}
	}
	if labels, ok := out["labels"]; ok {
		var ids []string
		if json.Unmarshal(labels, &ids) == nil && ids != nil {
			slices.Sort(ids)
			out["labels"], _ = json.Marshal(ids)
		}
	}
	return out, nil
}

// stateOf reads the state of an entity.
func stateOf(ctx context.Context, core Core, entity string) (string, error) {
	var state struct {
		State string `json:"state"`
	}
	if err := core.Do(ctx, http.MethodGet, statePath, entity, nil, &state); err != nil {
		return "", fmt.Errorf("read the state of %s: %w", entity, err)
	}
	return state.State, nil
}

// switchedOff says whether Attached records the object as switched off.
func switchedOff(attached json.RawMessage) bool {
	var fields map[string]json.RawMessage
	if json.Unmarshal(attached, &fields) != nil {
		return false
	}
	var state string
	return json.Unmarshal(fields[attachedState], &state) == nil && state == "off"
}

// referrersOf reads what names the entity: the automations, scripts,
// scenes, groups and persons whose entity ids Core's search finds for it,
// sorted, without the entity itself.
func referrersOf(ctx context.Context, core Core, entity string) ([]string, error) {
	var related map[string][]string
	if err := core.Call(ctx, "search/related", map[string]string{"item_type": "entity", "item_id": entity}, &related); err != nil {
		return nil, fmt.Errorf("search/related: %w", err)
	}
	var out []string
	for _, k := range referrerKeys {
		for _, id := range related[k] {
			if id != entity {
				out = append(out, id)
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

// stillAbsent refuses a creation under a key that is held by now: the POST
// would replace what it holds. Nothing was sent then.
func (e editor) stillAbsent(ctx context.Context, core Core, key string) error {
	var absent *hacore.StatusError
	switch _, err := e.held(ctx, core, key); {
	case err == nil:
		return &NotWritten{Err: fmt.Errorf("the %s %s is there again", e.noun.English, key)}
	case !errors.As(err, &absent) || absent.Status != http.StatusNotFound:
		return &NotWritten{Err: err}
	}
	return nil
}

// revertDelete plans the undo of a deletion: the recorded item posted
// under the recorded key, Core gives the entry back by itself. Offered only
// where that is faithful: the editor does not hold the key, no entity
// stands for it and the recorded entity id is free, and the deletion is
// younger than what Core keeps.
func (e editor) revertDelete(ctx context.Context, core Core, rec Recorded) (Change, error) {
	if rec.Key == "" || len(rec.Before) == 0 {
		return Change{}, fmt.Errorf("the recorded deletion of the %s holds no key or no state", e.noun.English)
	}
	// A key that is held again is the object changed since: the plan
	// carries the present state, which differs from the absent one the
	// deletion left.
	present, err := e.held(ctx, core, rec.Key)
	var status *hacore.StatusError
	switch {
	case err == nil:
		return Change{
			Sentence: phrase.Sentence{Form: phrase.Create, Noun: e.noun, Object: rec.Object},
			Object:   rec.Object, Key: rec.Key, Before: present,
		}, nil
	case !errors.As(err, &status) || status.Status != http.StatusNotFound:
		return Change{}, err
	}
	window := DeletedEntryKept
	if e.switched && switchedOff(rec.Attached) {
		window = DeletedStateKept
	}
	if rec.Age >= window {
		return Change{}, expired(window, e.noun)
	}
	var entries []editorEntry
	if err := core.Call(ctx, "config/entity_registry/list", nil, &entries); err != nil {
		return Change{}, fmt.Errorf("config/entity_registry/list: %w", err)
	}
	for i := range entries {
		switch {
		case entries[i].of(e.domain, e.platform) && entries[i].UniqueID == rec.Key:
			// The entry Core did not remove is the object's own: the POST
			// takes it up again as it is.
			if entries[i].EntityID != rec.Object {
				return Change{}, fmt.Errorf("the entity %s stands for the key %s again", entries[i].EntityID, rec.Key)
			}
		case rec.Object != "" && entries[i].EntityID == rec.Object:
			// Core would give the object another entity id
			// (helpers/entity_registry.py:1700-1702 @cb180946f06).
			return Change{}, fmt.Errorf("the entity id %s is taken by another object", rec.Object)
		}
	}
	body := rec.Before
	return Change{
		Sentence: phrase.Sentence{Form: phrase.Create, Noun: e.noun, Object: rec.Object},
		Object:   rec.Object, Key: rec.Key, After: body,
		Apply: func(ctx context.Context, core Core) (string, json.RawMessage, error) {
			if err := e.stillAbsent(ctx, core, rec.Key); err != nil {
				return "", nil, err
			}
			mustBeOff := e.switched && switchedOff(rec.Attached)
			err := e.post(ctx, core, rec.Key, body)
			// A creation whose answer is lost may have been made. What must
			// not run is looked for all the same, on a time of its own: the
			// request's may be what ended.
			var lost *Unconfirmed
			switch {
			case err == nil:
			case mustBeOff && errors.As(err, &lost):
				lookCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), safetyWait)
				defer cancel()
				ctx = lookCtx
			default:
				return "", nil, err
			}
			// What the owner had switched off is not left running: an
			// automation recorded off that is not confirmed off is deleted
			// again, whatever became of the request.
			offAgain := func(why string) (string, json.RawMessage, error) {
				deleteCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), safetyWait)
				defer cancel()
				if err := core.Do(deleteCtx, http.MethodDelete, e.path, rec.Key, nil, nil); err != nil {
					return rec.Object, nil, fmt.Errorf("the %s %s, and could not be deleted again: %w", e.noun.English, why, err)
				}
				again := fmt.Errorf("the %s %s; it was deleted again", e.noun.English, why)
				if lost != nil {
					// Core deleted it, so the creation had been made and is
					// no longer of unknown outcome.
					return rec.Object, nil, &NotWritten{Err: again}
				}
				return rec.Object, nil, again
			}
			entity, err := editorEntityOf(ctx, core, e.domain, e.platform, rec.Key)
			if err != nil {
				if mustBeOff {
					return offAgain("was created again, but its entity did not appear: " + err.Error())
				}
				return "", nil, err
			}
			now, err := e.attachedOnce(ctx, core, entity)
			if err != nil {
				if mustBeOff {
					return offAgain("was created again, but whether it is off could not be read: " + err.Error())
				}
				return entity, nil, fmt.Errorf("created again, but what Home Assistant gave back could not be read: %w", err)
			}
			if mustBeOff && !switchedOff(now) {
				// Inside the window this is not expected.
				return offAgain("came back switched on although it was off")
			}
			result := json.RawMessage(fmt.Sprintf(`{"created":%q}`, entity))
			if fields := differing(rec.Attached, now); len(fields) > 0 {
				return entity, result, &Differs{Fields: fields}
			}
			return entity, result, nil
		},
	}, nil
}

// expired says that a deletion is older than window, the time Home Assistant
// is relied on to keep what belonged to the object.
func expired(window time.Duration, noun phrase.Noun) error {
	return &marked{mark: ErrExpired, message: fmt.Sprintf(
		"the deletion is %d days old or older: Home Assistant may no longer keep what belonged to the %s", int(window.Hours()/24), noun.English)}
}

// attachedOnce reads Attached of an object created just now; the state of
// an automation may follow its registry entry by a moment.
func (e editor) attachedOnce(ctx context.Context, core Core, entity string) (json.RawMessage, error) {
	for attempt := 0; ; attempt++ {
		attached, err := e.attached(ctx, core, entity)
		var status *hacore.StatusError
		if err == nil || !errors.As(err, &status) || status.Status != http.StatusNotFound || attempt == sceneWaitAttempts-1 {
			return attached, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(sceneWaitStep):
		}
	}
}

// differing returns the keys of the recorded Attached whose value Home
// Assistant does not hold now, sorted.
func differing(recorded, now json.RawMessage) []string {
	var was, is map[string]json.RawMessage
	if json.Unmarshal(recorded, &was) != nil {
		return nil
	}
	_ = json.Unmarshal(now, &is)
	var out []string
	for k, v := range was {
		if !sameJSON(v, is[k]) {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out
}

// sameJSON says whether two values are the same JSON value, whatever the
// order of their object keys or their spacing.
func sameJSON(a, b json.RawMessage) bool {
	ca, errA := canonical(a)
	cb, errB := canonical(b)
	return errA == nil && errB == nil && bytes.Equal(ca, cb)
}

func canonical(v json.RawMessage) ([]byte, error) {
	if len(bytes.TrimSpace(v)) == 0 {
		return nil, nil
	}
	dec := json.NewDecoder(bytes.NewReader(v))
	dec.UseNumber()
	var value any // any: arbitrary JSON, decoded only to be encoded again
	if err := dec.Decode(&value); err != nil {
		return nil, err
	}
	return json.Marshal(value)
}

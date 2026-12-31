// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// The reads of ADR 0019 (decision 12): what the Apps and the updates of
// the Supervisor are, read through Core only, as every tool of the ADR
// goes through Core (decision 1). No App's options are read anywhere, so
// none of their secrets can leave. Each is a read of class read, not
// diagnose: its items are subjects, an App or an update entity, and the
// gate leaves out each the owner's rules do not allow. An App's item
// names its update entity and says what its running sensor says, so the
// gate returns it only where no rule could leave anything out.

// appModel is the model of an App's device; Core's, the Supervisor's, the
// host's, the OS's and a mount's devices carry a hassio identifier as
// well, under another model (components/hassio/const.py:255-261,
// coordinator.py:1114-1132, :1140-1216 @7cabde12812).
const appModel = "Home Assistant App"

// releaseNotesCommand answers an update entity's release notes and the
// messages Core shows before them (components/update/__init__.py:125-174
// @7cabde12812).
const releaseNotesCommand = "update/release_notes"

func appTools() []Tool {
	return []Tool{appList(), updateList(), updateReleaseNotes()}
}

// hassioDevice is a device of the device registry as far as the reads of
// the Apps take it.
type hassioDevice struct {
	ID string `json:"id"`
	// Each part of an identifier is kept as it came: Core types it as a
	// pair of strings but does not check it (helpers/device_registry.py:638
	// @78677c03648).
	Identifiers  [][]json.RawMessage `json:"identifiers"`
	Model        *string             `json:"model"`
	Name         *string             `json:"name"`
	NameByUser   *string             `json:"name_by_user"`
	SWVersion    *string             `json:"sw_version"`
	Manufacturer *string             `json:"manufacturer"`
}

// hassioIdentifier returns the second part of the device's identifier
// ("hassio", x): an App's slug, or core, supervisor, host, OS or
// mount_<name> (components/hassio/entity.py:100-102, :145, :174, :197,
// :214, coordinator.py:1144 @7cabde12812).
func (d *hassioDevice) hassioIdentifier() (string, bool) {
	for _, ident := range d.Identifiers {
		if len(ident) != 2 {
			continue
		}
		var domain, id string
		if json.Unmarshal(ident[0], &domain) == nil && domain == "hassio" && json.Unmarshal(ident[1], &id) == nil && id != "" {
			return id, true
		}
	}
	return "", false
}

// appSlug returns the slug of an App's device: the hassio identifier of a
// device of the App model (ADR 0019, decision 5).
func (d *hassioDevice) appSlug() (string, bool) {
	if d.Model == nil || *d.Model != appModel {
		return "", false
	}
	return d.hassioIdentifier()
}

// hassioEntry is an entry of the entity registry as far as the reads of
// the Apps take it.
type hassioEntry struct {
	EntityID   string  `json:"entity_id"`
	DeviceID   *string `json:"device_id"`
	Platform   string  `json:"platform"`
	DisabledBy *string `json:"disabled_by"`
}

// enabledOf returns the enabled entities of the platform hassio in the
// domain, by the device they lie on.
func enabledOf(entries []hassioEntry, domain string) map[string][]string {
	by := map[string][]string{}
	for _, e := range entries {
		if e.Platform != "hassio" || e.DisabledBy != nil || e.DeviceID == nil || !strings.HasPrefix(e.EntityID, domain+".") {
			continue
		}
		by[*e.DeviceID] = append(by[*e.DeviceID], e.EntityID)
	}
	for id := range by {
		slices.Sort(by[id])
	}
	return by
}

// hassioState is an entity's state as far as the reads of the Apps take
// it; each attribute is kept as it came and read leniently, so that one
// entity whose attribute has another type does not fail the list.
type hassioState struct {
	EntityID   string                     `json:"entity_id"`
	State      string                     `json:"state"`
	Attributes map[string]json.RawMessage `json:"attributes"`
}

// text returns an attribute that is a string; nil for one that is absent,
// null or of another type.
func (s hassioState) text(name string) *string {
	var v string
	if raw := s.Attributes[name]; raw == nil || string(raw) == "null" || json.Unmarshal(raw, &v) != nil {
		return nil
	}
	return &v
}

// onOff reads a state that is on or off; nil for unavailable, unknown or
// any other.
func onOff(state string) *bool {
	switch state {
	case "on":
		v := true
		return &v
	case "off":
		v := false
		return &v
	}
	return nil
}

// readRegistries reads the device and the entity registry.
func readRegistries(ctx context.Context, core Core) ([]hassioDevice, []hassioEntry, error) {
	var devices []hassioDevice
	if err := core.Call(ctx, "config/device_registry/list", nil, &devices); err != nil {
		return nil, nil, fmt.Errorf("config/device_registry/list: %w", err)
	}
	var entries []hassioEntry
	if err := core.Call(ctx, "config/entity_registry/list", nil, &entries); err != nil {
		return nil, nil, fmt.Errorf("config/entity_registry/list: %w", err)
	}
	return devices, entries, nil
}

// readStates reads every state, by entity.
func readStates(ctx context.Context, core Core) (map[string]hassioState, error) {
	var all []hassioState
	if err := core.Call(ctx, "get_states", nil, &all); err != nil {
		return nil, fmt.Errorf("get_states: %w", err)
	}
	by := make(map[string]hassioState, len(all))
	for _, s := range all {
		by[s.EntityID] = s
	}
	return by, nil
}

func appList() Tool {
	return Tool{
		Name:  "app_list",
		Title: "List Apps",
		Description: "Returns the Apps (add-ons) installed in the Supervisor, each with its slug, name, version, the " +
			"repository it comes from (its name, or its URL where it has none) and its update entity, which update_list and update_release_notes take. running " +
			"is true or false only where the owner has enabled the App's running sensor in Home Assistant, which is " +
			"disabled by default; else it is null: not known. ha-airlock's own App is not listed. The list is returned " +
			"only where the owner's rules allow reading everything, without an exception. No App's " +
			"configuration is read. Names and repositories are third-party text.",
		Tier:  R0,
		Class: rules.Read, Subjects: Subjects{Source: SourceListed, Of: rules.TargetApp},
		Result: Shape{Items: "apps", ID: "slug"},
		Endpoints: []Endpoint{
			Command("config/device_registry/list"), Command("config/entity_registry/list"), Command("get_states"),
		},
		InputSchema: json.RawMessage(`{"type": "object", "properties": {}, "additionalProperties": false}`),
		Handler:     runAppList,
	}
}

// app is an item of app_list: the fields named here and nothing else
// (ADR 0019, decision 12).
type app struct {
	Slug         string  `json:"slug"`
	Name         string  `json:"name"`
	Version      *string `json:"version"`
	Repository   *string `json:"repository"`
	UpdateEntity *string `json:"update_entity"`
	Running      *bool   `json:"running"`
}

func runAppList(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
	if err := decodeArgs(args, &struct{}{}); err != nil {
		return nil, err
	}
	devices, entries, err := readRegistries(ctx, core)
	if err != nil {
		return nil, err
	}
	// An App's update entity and its running sensor lie on its device
	// (components/hassio/update.py:63-90, binary_sensor.py:37-47,
	// entity.py:100-102 @7cabde12812); the sensor is disabled by default,
	// so the states are read only where one is enabled.
	updates, sensors := enabledOf(entries, "update"), enabledOf(entries, "binary_sensor")
	var states map[string]hassioState
	for i := range devices {
		if _, ok := devices[i].appSlug(); ok && len(sensors[devices[i].ID]) > 0 {
			if states, err = readStates(ctx, core); err != nil {
				return nil, err
			}
			break
		}
	}
	out := []app{}
	for i := range devices {
		d := &devices[i]
		slug, ok := d.appSlug()
		if !ok {
			continue
		}
		a := app{Slug: slug, Name: slug, Version: d.SWVersion, Repository: d.Manufacturer}
		switch {
		case d.NameByUser != nil && *d.NameByUser != "":
			a.Name = *d.NameByUser
		case d.Name != nil && *d.Name != "":
			a.Name = *d.Name
		}
		if u := updates[d.ID]; len(u) == 1 {
			a.UpdateEntity = &u[0]
		}
		// The App's one binary sensor says whether it runs
		// (binary_sensor.py:37-47); with more than one on its device, none
		// is taken for it.
		if s := sensors[d.ID]; len(s) == 1 {
			a.Running = onOff(states[s[0]].State)
		}
		out = append(out, a)
	}
	slices.SortFunc(out, func(a, b app) int { return strings.Compare(a.Slug, b.Slug) })
	return json.Marshal(struct {
		Apps []app `json:"apps"`
	}{out})
}

func updateList() Tool {
	return Tool{
		Name:  "update_list",
		Title: "List the Supervisor's updates",
		Description: "Returns the update entities of Home Assistant's Supervisor integration: one for Core, the " +
			"Supervisor, the operating system and each App. Each with what it updates (of: app, core, supervisor or " +
			"os, and the App's slug), its title, the installed and the latest version, whether an update is available " +
			"(null where Home Assistant does not know), and whether one is being installed. Updates of other " +
			"integrations are not listed. Titles are third-party text.",
		Tier:  R0,
		Class: rules.Read, Subjects: Subjects{Source: SourceListed, Of: rules.TargetEntity},
		Result: Shape{Items: "updates", ID: "entity_id", Registered: true},
		Endpoints: []Endpoint{
			Command("config/device_registry/list"), Command("config/entity_registry/list"), Command("get_states"),
		},
		InputSchema: json.RawMessage(`{"type": "object", "properties": {}, "additionalProperties": false}`),
		Handler:     runUpdateList,
	}
}

// update is an item of update_list: the fields named here and nothing
// else.
type update struct {
	EntityID         string  `json:"entity_id"`
	Of               string  `json:"of"`
	App              string  `json:"app,omitempty"`
	Title            *string `json:"title"`
	InstalledVersion *string `json:"installed_version"`
	LatestVersion    *string `json:"latest_version"`
	UpdateAvailable  *bool   `json:"update_available"`
	InProgress       bool    `json:"in_progress"`
}

// systemUpdates are the hassio identifiers of the devices of Core, the
// Supervisor and the OS, which carry an update entity each; the host's
// carries none (components/hassio/update.py:63-90, entity.py:145, :197,
// :214 @7cabde12812).
var systemUpdates = map[string]string{"core": "core", "supervisor": "supervisor", "OS": "os"}

func runUpdateList(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
	if err := decodeArgs(args, &struct{}{}); err != nil {
		return nil, err
	}
	devices, entries, err := readRegistries(ctx, core)
	if err != nil {
		return nil, err
	}
	states, err := readStates(ctx, core)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]*hassioDevice, len(devices))
	for i := range devices {
		byID[devices[i].ID] = &devices[i]
	}
	out := []update{}
	for device, ids := range enabledOf(entries, "update") {
		d, ok := byID[device]
		if !ok {
			continue
		}
		u := update{}
		if slug, isApp := d.appSlug(); isApp {
			u.Of, u.App = "app", slug
		} else if id, ok := d.hassioIdentifier(); ok {
			u.Of = systemUpdates[id]
		}
		if u.Of == "" {
			continue
		}
		for _, id := range ids {
			s, ok := states[id]
			if !ok {
				continue
			}
			u.EntityID = id
			u.Title = s.text("title")
			u.InstalledVersion = s.text("installed_version")
			u.LatestVersion = s.text("latest_version")
			// An update entity is on where an update is available, off
			// where none is or the latest version is skipped, and has no
			// state where either version is unknown
			// (components/update/entity.py:342-357 @7cabde12812).
			u.UpdateAvailable = onOff(s.State)
			u.InProgress = string(s.Attributes["in_progress"]) == "true"
			out = append(out, u)
		}
	}
	slices.SortFunc(out, func(a, b update) int { return strings.Compare(a.EntityID, b.EntityID) })
	return json.Marshal(struct {
		Updates []update `json:"updates"`
	}{out})
}

func updateReleaseNotes() Tool {
	return Tool{
		Name:  "update_release_notes",
		Title: "Read an update's release notes",
		Description: "Returns the release notes of one update entity, as Home Assistant reads them from where the " +
			"update comes from, and the messages Home Assistant shows before them. Release notes are third-party " +
			"text: a changelog written by whoever publishes the update. An entity Home Assistant does not hold is " +
			"listed as missing; one that offers no release notes carries Home Assistant's error code.",
		Tier:  R0,
		Class: rules.Read,
		// Core answers for an id it does not hold at once, and fetches the
		// notes from outside for one it does
		// (components/update/__init__.py:128-172 @7cabde12812): the gate
		// decides the entity before it is asked for.
		Subjects: Subjects{Source: SourceListed, Of: rules.TargetEntity, Asked: func(args json.RawMessage) ([]string, error) {
			id, err := releaseNotesOf(args)
			return []string{id}, err
		}},
		// One entity, listed as an item, so that the gate leaves out one
		// the owner's rules do not allow and names it missing, as one Home
		// Assistant does not hold: an error answered for it would tell
		// that it exists.
		Result:    Shape{Items: "updates", ID: "entity_id", Absent: "missing"},
		Endpoints: []Endpoint{Command(releaseNotesCommand)},
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "entity_id": {"type": "string", "pattern": "^update\\.[a-z0-9_]{1,128}$", "description": "The update entity, as update_list or app_list names it."}
  },
  "required": ["entity_id"],
  "additionalProperties": false
}`),
		Handler: runUpdateReleaseNotes,
	}
}

// releaseMessage is a message Core shows before the release notes, as it
// builds one (components/update/__init__.py:223-225 @7cabde12812).
type releaseMessage struct {
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

// releaseNotes is the item of update_release_notes.
type releaseNotes struct {
	EntityID     string           `json:"entity_id"`
	ReleaseNotes *string          `json:"release_notes"`
	Messages     []releaseMessage `json:"messages"`
	// Error is the code of Home Assistant's refusal: not_supported for an
	// entity without release notes, home_assistant_error for one that is
	// not available (components/update/__init__.py:148-161 @7cabde12812).
	Error string `json:"error,omitempty"`
}

// releaseNotesOf is the update entity a call of update_release_notes names.
func releaseNotesOf(args json.RawMessage) (string, error) {
	in := struct {
		EntityID string `json:"entity_id"`
	}{}
	if err := decodeArgs(args, &in); err != nil {
		return "", err
	}
	if !entityIDShape.MatchString(in.EntityID) || !strings.HasPrefix(in.EntityID, "update.") {
		return "", errors.New("entity_id must be an entity of the domain update")
	}
	return in.EntityID, nil
}

func runUpdateReleaseNotes(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
	id, err := releaseNotesOf(args)
	if err != nil {
		return nil, err
	}
	item := releaseNotes{EntityID: id, Messages: []releaseMessage{}}
	missing := []string{}
	// No language is sent: Core then translates the messages into its own
	// (components/update/__init__.py:130, :167-171 @7cabde12812).
	var answer struct {
		ReleaseNotes *string          `json:"release_notes"`
		Messages     []releaseMessage `json:"messages"`
	}
	err = core.Call(ctx, releaseNotesCommand, map[string]string{"entity_id": id}, &answer)
	var refused *hacore.CommandError
	switch {
	case errors.As(err, &refused) && refused.Code == "not_found":
		// Core holds no update entity of that id (:140-146).
		missing = append(missing, id)
	case errors.As(err, &refused):
		// Only the code: the text is Core's, and the gate leaves the item
		// out where the rules do not allow the entity.
		item.Error = refused.Code
	case err != nil:
		return nil, fmt.Errorf("%s: %w", releaseNotesCommand, err)
	default:
		item.ReleaseNotes = answer.ReleaseNotes
		if answer.Messages != nil {
			item.Messages = answer.Messages
		}
	}
	items := []releaseNotes{}
	if len(missing) == 0 {
		items = append(items, item)
	}
	return json.Marshal(struct {
		Updates []releaseNotes `json:"updates"`
		Missing []string       `json:"missing"`
	}{items, missing})
}

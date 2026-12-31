// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/SukramJ/ha-airlock/internal/content"
	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/phrase"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// A dashboard is two objects in Core: the panel, a collection item with
// url_path, title, icon, show_in_sidebar and require_admin
// (components/lovelace/__init__.py:250-256, const.py:72-98 @7cabde12812),
// and its configuration, the views and cards, saved whole
// (components/lovelace/dashboard.py:146-159). The tools name a dashboard
// by its url_path and record both together (content.DashboardState), so
// that one check governs every write and every undo (ADR 0017).
//
// The collection's id is not the url_path: Core slugifies it
// (helpers/collection.py:96-106 @7cabde12812; measured, notes/
// adr0017-dashboards-plan.md §8). Every tool that sends an update or a
// delete takes the id from the list it reads in the same call.

// dashboardNoun is what a dashboard is called in a sentence.
var dashboardNoun = phrase.Noun{English: "dashboard", Article: "a", German: "Dashboard", Gender: phrase.Neuter}

// dashboardURLPath is a dashboard's url_path as ha-airlock names one:
// lower-case words joined by hyphens. One word is a dashboard the owner
// made with allow_single_word, or the listed dashboard lovelace, through
// which the default is reached like any other (ADR 0017, decision 9).
// newDashboardURLPath is a new one's: at least one hyphen, as Core demands
// unless allow_single_word is sent, which ha-airlock never sends
// (components/lovelace/dashboard.py:291-294 @7cabde12812). The default
// dashboard, url_path null, is never named.
var (
	dashboardURLPath    = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	newDashboardURLPath = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)+$`)
)

// maxURLPath bounds a url_path: ha-airlock's bound, not Core's.
const maxURLPath = 64

// dashboardStorage is the mode of a dashboard whose configuration Core
// stores (components/lovelace/const.py:88-96 @7cabde12812). Any other is
// a YAML dashboard, which is listed and never read or written (ADR 0017,
// decision 8): Core reads its file with !secret resolved
// (components/lovelace/dashboard.py:254-257).
const dashboardStorage = "storage"

// emptyDashboard is what an undo saves where the state before had no
// configuration, as the frontend itself removes one by saving the
// default it generates (src/panels/lovelace/ha-panel-lovelace.ts:479-496
// @eb666715ed2) and
// never sends lovelace/config/delete (ADR 0017, decision 11). The
// journal keeps what the undo left, so an earlier change of the
// dashboard is still undone over it (gate undoneSince).
var emptyDashboard = json.RawMessage(`{"views":[]}`)

// UndoEmpties says that an undo of a change from before to after saves
// emptyDashboard: a dashboard's configuration was absent before and is
// there after, so the undo cannot give back what was before (ADR 0017,
// decision 8). It is false for every other change, a creation and a
// deletion included, whose undo deletes or creates the whole dashboard.
func UndoEmpties(kind Kind, before, after json.RawMessage) bool {
	if kind != KindDashboard || len(before) == 0 || len(after) == 0 {
		return false
	}
	was, err := decodeDashboardState(before)
	if err != nil {
		return false
	}
	is, err := decodeDashboardState(after)
	if err != nil {
		return false
	}
	return string(was.Config) == "null" && string(is.Config) != "null"
}

const dashboardURLPathSchema = `"url_path": {"type": "string", "pattern": "^[a-z0-9]+(-[a-z0-9]+)*$", "maxLength": 64, ` +
	`"description": "The dashboard's URL path as dashboard_list gives it, for example airlock-energy."}`

const newDashboardURLPathSchema = `"url_path": {"type": "string", "pattern": "^[a-z0-9]+(-[a-z0-9]+)+$", "maxLength": 64, ` +
	`"description": "The new dashboard's URL path, lower-case words joined by at least one hyphen, for example airlock-energy."}`

const dashboardPanelSchema = `"title": {"type": "string", "minLength": 1, "maxLength": 100, "description": "The title in the sidebar."},
    "icon": {"type": ["string", "null"], "pattern": "^mdi:[a-z0-9]+(-[a-z0-9]+)*$", "description": "An icon of the Material Design set, for example mdi:flash; null removes it."},
    "show_in_sidebar": {"type": "boolean", "description": "Whether the dashboard is listed in the sidebar."},
    "require_admin": {"type": "boolean", "description": "Whether only administrators see it in the sidebar. It does not keep its configuration from other users."}`

const dashboardConfigSchema = `"config": {"type": "object", "description": "The dashboard's views, replacing every view it holds: ` +
	`{\"views\": [view, ...]}. A view is {\"type\": \"sections\", \"title\", \"path\", \"icon\", \"max_columns\", \"sections\": ` +
	`[{\"type\": \"grid\", \"column_span\", \"cards\": [card, ...]}]} or {\"type\": \"masonry\", \"title\", \"path\", \"icon\", ` +
	`\"cards\": [card, ...]}. A card is one of: {\"type\": \"heading\", \"heading\", \"heading_style\": \"title\" or \"subtitle\", ` +
	`\"icon\"}; {\"type\": \"tile\", \"entity\", \"name\", \"icon\", \"color\", \"vertical\", \"control\": \"toggle\"}; ` +
	`{\"type\": \"entities\", \"title\", \"entities\": [{\"entity\", \"name\", \"icon\"}]}. Icons are mdi:name; a tile's color ` +
	`is a theme colour name such as amber. Nothing else is accepted: no action, no feature, no custom card, no template, ` +
	`no resource. ha-airlock writes every action itself: none, or with control toggle the tap on a tile's icon toggles ` +
	`its entity, which must be a light, a switch or an input_boolean."}`

// dashboardNote ends every description of a tool that writes a dashboard.
const dashboardNote = " Each entity the dashboard shows is decided by the owner's rules for read, an entity a tile " +
	"toggles for control; one they do not allow refuses the whole dashboard. A dashboard whose present configuration " +
	"ha-airlock cannot read whole, or that is defined in YAML, is not written."

func dashboardTools() []Tool {
	return []Tool{dashboardList(), dashboardGet(), dashboardCreate(), dashboardUpdate(), dashboardSave(), dashboardDelete()}
}

// dashboardItem is one item of lovelace/dashboards/list: the panel's
// config Core sends (components/lovelace/dashboard.py:326-342
// @7cabde12812).
type dashboardItem struct {
	ID            string  `json:"id"`
	URLPath       string  `json:"url_path"`
	Mode          string  `json:"mode"`
	Title         string  `json:"title"`
	Icon          *string `json:"icon,omitempty"`
	ShowInSidebar bool    `json:"show_in_sidebar"`
	RequireAdmin  bool    `json:"require_admin"`
}

// dashboardPanel is the panel as a state records it: the item without its
// id and its mode (content.DashboardState).
type dashboardPanel struct {
	URLPath       string  `json:"url_path"`
	Title         string  `json:"title"`
	Icon          *string `json:"icon,omitempty"`
	ShowInSidebar bool    `json:"show_in_sidebar"`
	RequireAdmin  bool    `json:"require_admin"`
}

func (d *dashboardItem) panel() dashboardPanel {
	return dashboardPanel{URLPath: d.URLPath, Title: d.Title, Icon: d.Icon, ShowInSidebar: d.ShowInSidebar, RequireAdmin: d.RequireAdmin}
}

// dashboardState is a dashboard's state as the tools record it.
type dashboardState struct {
	Dashboard dashboardPanel  `json:"dashboard"`
	Config    json.RawMessage `json:"config"`
}

func (s *dashboardState) encode() (json.RawMessage, error) {
	if len(s.Config) == 0 {
		s.Config = json.RawMessage("null")
	}
	out, err := json.Marshal(s)
	if err != nil {
		return nil, fmt.Errorf("encode the dashboard: %w", err)
	}
	return out, nil
}

func decodeDashboardState(raw json.RawMessage) (dashboardState, error) {
	var s dashboardState
	if err := json.Unmarshal(raw, &s); err != nil || s.Dashboard.URLPath == "" {
		return dashboardState{}, errors.New("the recorded dashboard cannot be read")
	}
	return s, nil
}

// dashboardNamed reads the url_path a call names, checked for its form
// before anything is sent: a url_path null, absent or empty would select
// the default dashboard (components/lovelace/websocket.py:44-60
// @7cabde12812).
func dashboardNamed(args json.RawMessage) ([]string, error) {
	given, err := decodeFields(args)
	if err != nil {
		return nil, err
	}
	path, err := dashboardPath(given)
	if err != nil {
		return nil, err
	}
	return []string{path}, nil
}

func dashboardPath(given map[string]json.RawMessage) (string, error) {
	var path string
	if err := json.Unmarshal(given["url_path"], &path); err != nil || len(path) > maxURLPath || !dashboardURLPath.MatchString(path) {
		return "", errors.New("url_path must be a dashboard's URL path: lower-case words, joined by hyphens, such as airlock-energy")
	}
	return path, nil
}

// listDashboards reads every dashboard Core lists: those in storage mode
// and those in YAML, never the default without a config
// (components/lovelace/dashboard.py:326-342 @7cabde12812).
func listDashboards(ctx context.Context, core Core) ([]dashboardItem, error) {
	var items []dashboardItem
	if err := core.Call(ctx, "lovelace/dashboards/list", nil, &items); err != nil {
		return nil, fmt.Errorf("lovelace/dashboards/list: %w", err)
	}
	return items, nil
}

// dashboardYAML is the mode Core lists a dashboard defined in YAML in
// (components/lovelace/const.py:28 @357c709e39a).
const dashboardYAML = "yaml"

// LearnedModes returns Core's answer to lovelace/dashboards/list with the
// url_paths ha-airlock learned as YAML set back to YAML: a listed one is
// given the mode yaml, whatever Core lists, and one not listed is added
// as a YAML dashboard with no other field (ADR 0048). Core lists a YAML
// dashboard as stored after an update of a stored dashboard it hides
// (components/lovelace/__init__.py:217-222 @357c709e39a), and a delete of
// that stored dashboard removes the YAML one until Core restarts (:193-195),
// after which it is back. So every tool refuses to read, write or create
// either, by decision 8 of ADR 0017 as it stands (storedDashboard,
// dashboardFree), and dashboard_list says what will be refused. The
// other fields of an item are kept as Core sent them. An answer that is
// not a list of objects is an error, never passed on.
func LearnedModes(answer json.RawMessage, yaml map[string]bool) (json.RawMessage, error) {
	// Wire-decoded JSON: each item's fields are kept as Core sent them.
	var items []map[string]json.RawMessage
	if err := json.Unmarshal(answer, &items); err != nil {
		return nil, fmt.Errorf("lovelace/dashboards/list: not a list of dashboards: %w", err)
	}
	if len(yaml) == 0 {
		return answer, nil
	}
	mode, _ := json.Marshal(dashboardYAML)
	listed := make(map[string]bool, len(items))
	for i, item := range items {
		if item == nil {
			return nil, fmt.Errorf("lovelace/dashboards/list: item %d is not a dashboard", i)
		}
		var path string
		if err := json.Unmarshal(item["url_path"], &path); err != nil {
			return nil, fmt.Errorf("lovelace/dashboards/list: item %d has no url_path", i)
		}
		listed[path] = true
		if yaml[path] {
			item["mode"] = mode
		}
	}
	for _, path := range slices.Sorted(maps.Keys(yaml)) {
		if listed[path] {
			continue
		}
		p, _ := json.Marshal(path)
		items = append(items, map[string]json.RawMessage{"url_path": p, "mode": mode})
	}
	out, err := json.Marshal(items)
	if err != nil {
		return nil, fmt.Errorf("lovelace/dashboards/list: encode: %w", err)
	}
	return out, nil
}

// storedDashboard returns the listed dashboard of the url_path, refused
// unless it is in storage mode: a YAML dashboard's configuration is never
// requested (ADR 0017, decision 8). One that is not listed is gone.
func storedDashboard(ctx context.Context, core Core, path string) (dashboardItem, error) {
	items, err := listDashboards(ctx, core)
	if err != nil {
		return dashboardItem{}, err
	}
	for i := range items {
		if items[i].URLPath != path {
			continue
		}
		if items[i].Mode != dashboardStorage {
			return dashboardItem{}, fmt.Errorf("the dashboard %s is defined in YAML: ha-airlock neither reads nor writes it", path)
		}
		if items[i].ID == "" {
			return dashboardItem{}, fmt.Errorf("the dashboard %s is listed without an id", path)
		}
		return items[i], nil
	}
	return dashboardItem{}, gone("there is no dashboard %s", path)
}

// dashboardConfig reads the configuration of a dashboard in storage mode,
// by its url_path and never with force; null where Core holds none
// (config_not_found, components/lovelace/websocket.py:65-66
// @7cabde12812).
func dashboardConfig(ctx context.Context, core Core, path string) (json.RawMessage, error) {
	var config json.RawMessage
	err := core.Call(ctx, "lovelace/config", map[string]string{"url_path": path}, &config)
	var notFound *hacore.CommandError
	switch {
	case errors.As(err, &notFound) && notFound.Code == "config_not_found":
		return json.RawMessage("null"), nil
	case err != nil:
		return nil, fmt.Errorf("lovelace/config: %w", err)
	case len(bytes.TrimSpace(config)) == 0:
		return json.RawMessage("null"), nil
	}
	return config, nil
}

// readDashboard reads a dashboard in storage mode whole: its item and its
// state.
func readDashboard(ctx context.Context, core Core, path string) (dashboardItem, dashboardState, error) {
	item, err := storedDashboard(ctx, core, path)
	if err != nil {
		return dashboardItem{}, dashboardState{}, err
	}
	config, err := dashboardConfig(ctx, core, path)
	if err != nil {
		return dashboardItem{}, dashboardState{}, err
	}
	return item, dashboardState{Dashboard: item.panel(), Config: config}, nil
}

// dashboardLeft reads a dashboard's state once a write has run.
func dashboardLeft(path string) func(ctx context.Context, core Core, _ string) (json.RawMessage, error) {
	return func(ctx context.Context, core Core, _ string) (json.RawMessage, error) {
		_, state, err := readDashboard(ctx, core, path)
		if err != nil {
			return nil, err
		}
		return state.encode()
	}
}

// composeConfig composes the configuration a client wrote into the form
// Core stores, through the one table (content.DashboardConfig). Its
// refusal goes to the client with its place: the client gave the value.
func composeConfig(raw json.RawMessage) (json.RawMessage, error) {
	if raw == nil {
		return nil, errors.New("config is required")
	}
	if refusal := content.ClientSize(raw); refusal != nil {
		return nil, fmt.Errorf("config: %s", refusal.Reason)
	}
	stored, _, refusal := content.DashboardConfig(raw)
	if refusal != nil {
		if refusal.Place == "" {
			return nil, fmt.Errorf("config: %s", refusal.Reason)
		}
		return nil, fmt.Errorf("config.%s", refusal.Error())
	}
	return stored, nil
}

func dashboardList() Tool {
	return Tool{
		Name:  "dashboard_list",
		Title: "List dashboards",
		Description: "Returns the dashboards of Home Assistant's sidebar, each with its URL path, title, icon, mode and " +
			"whether it is shown in the sidebar and to administrators only. A dashboard of mode yaml is defined in " +
			"Home Assistant's files: ha-airlock neither reads nor writes it. The default dashboard is not listed.",
		Tier:  R0,
		Class: rules.Read, Subjects: Subjects{Source: SourceListed, Of: rules.TargetDashboard},
		Result:      Shape{Items: "dashboards", ID: "url_path"},
		Endpoints:   []Endpoint{Command("lovelace/dashboards/list")},
		InputSchema: json.RawMessage("{\n  \"type\": \"object\",\n  \"properties\": {},\n  \"additionalProperties\": false\n}"),
		Handler: func(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
			if given, err := decodeFields(args); err != nil || len(given) != 0 {
				return nil, errors.New("invalid arguments: this tool takes none")
			}
			items, err := listDashboards(ctx, core)
			if err != nil {
				return nil, err
			}
			type listed struct {
				dashboardPanel
				Mode string `json:"mode"`
			}
			out := []listed{}
			for i := range items {
				if items[i].URLPath != "" {
					out = append(out, listed{dashboardPanel: items[i].panel(), Mode: items[i].Mode})
				}
			}
			slices.SortFunc(out, func(a, b listed) int { return strings.Compare(a.URLPath, b.URLPath) })
			return json.Marshal(struct {
				Dashboards []listed `json:"dashboards"`
			}{out})
		},
	}
}

func dashboardGet() Tool {
	return Tool{
		Name:  "dashboard_get",
		Title: "Read a dashboard",
		Description: "Returns one dashboard: its panel's fields under dashboard and its views under config, in the form " +
			"dashboard_save takes, null where it has none. Where ha-airlock cannot read the configuration whole, or the " +
			"owner's rules do not allow reading every entity it shows, config is left out and content_withheld is true.",
		Tier:  R0,
		Class: rules.Read, Subjects: Subjects{Source: SourceNamed, Of: rules.TargetDashboard, Named: dashboardNamed},
		// The configuration is checked by the gate as configuration that
		// acts (content.DashboardView): returned whole or withheld whole.
		Kind:      KindDashboard,
		Endpoints: []Endpoint{Command("lovelace/dashboards/list"), Command("lovelace/config")},
		InputSchema: json.RawMessage("{\n  \"type\": \"object\",\n  \"properties\": {\n    " + dashboardURLPathSchema +
			"\n  },\n  \"required\": [\"url_path\"],\n  \"additionalProperties\": false\n}"),
		Handler: func(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
			given, err := decodeFields(args)
			if err != nil {
				return nil, err
			}
			path, err := dashboardPath(given)
			if err != nil {
				return nil, err
			}
			if len(given) != 1 {
				return nil, errors.New("invalid arguments: only url_path is taken")
			}
			_, state, err := readDashboard(ctx, core, path)
			if err != nil {
				return nil, err
			}
			// The client reads the form it writes. What the table cannot
			// read is passed as text, which the gate's check refuses
			// (content.DashboardView), so that it is withheld: a stored
			// form that merely looks like a client's, without the action
			// keys ha-airlock writes, is not returned as one.
			if string(state.Config) != "null" {
				client, refusal := content.DashboardClient(state.Config)
				if refusal != nil {
					if client, err = json.Marshal(string(state.Config)); err != nil {
						return nil, fmt.Errorf("encode the dashboard: %w", err)
					}
				}
				state.Config = client
			}
			return state.encode()
		},
	}
}

// dashboardPanelFields reads the panel's fields a client gave, each
// checked for its form; skip names the keys that are not panel fields.
func dashboardPanelFields(given map[string]json.RawMessage, skip ...string) (map[string]json.RawMessage, error) {
	fields := map[string]json.RawMessage{}
	for key, value := range given {
		if slices.Contains(skip, key) {
			continue
		}
		switch key {
		case "title":
			if err := checkName(value); err != nil {
				return nil, errors.New("title must have between 1 and 100 characters and no control character")
			}
		case "icon":
			var icon *string
			if json.Unmarshal(value, &icon) != nil || icon != nil && !dashboardIcon.MatchString(*icon) {
				return nil, errors.New("icon must be an icon of the Material Design set, such as mdi:flash, or null")
			}
		case "show_in_sidebar", "require_admin":
			if err := checkBool(key)(value); err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf("invalid arguments: unknown field %q", key)
		}
		fields[key] = value
	}
	return fields, nil
}

// dashboardIcon is a panel's icon as ha-airlock writes one.
var dashboardIcon = regexp.MustCompile(`^mdi:[a-z0-9]+(-[a-z0-9]+)*$`)

// withPanelFields is the panel with the given fields set; an icon null
// removes the icon, as Core does (components/lovelace/dashboard.py:317-318
// @7cabde12812).
func withPanelFields(p dashboardPanel, fields map[string]json.RawMessage) (dashboardPanel, error) {
	for key, value := range fields {
		var err error
		switch key {
		case "title":
			err = json.Unmarshal(value, &p.Title)
		case "icon":
			p.Icon = nil
			err = json.Unmarshal(value, &p.Icon)
		case "show_in_sidebar":
			err = json.Unmarshal(value, &p.ShowInSidebar)
		case "require_admin":
			err = json.Unmarshal(value, &p.RequireAdmin)
		}
		if err != nil {
			return p, fmt.Errorf("decode %s: %w", key, err)
		}
	}
	return p, nil
}

// createFields are the fields lovelace/dashboards/create is sent: every
// one the panel records, so that what Core holds is what was asked
// (components/lovelace/const.py:72-77, :88-96 @7cabde12812). mode and
// allow_single_word are never sent.
func createFields(p dashboardPanel) map[string]any {
	fields := map[string]any{
		"url_path": p.URLPath, "title": p.Title, "show_in_sidebar": p.ShowInSidebar, "require_admin": p.RequireAdmin,
	}
	if p.Icon != nil {
		fields["icon"] = *p.Icon
	}
	return fields
}

// createDashboard creates the panel and saves its configuration: for a
// dashboard without one the frontend generates one
// (panels/lovelace/ha-panel-lovelace.ts:373-374 @eb666715ed2). Where Core
// answers the save with a refusal or the save never left, the panel is
// deleted again and the error says so; where the save got no answer, it
// may have been made and nothing is taken back (ADR 0016).
func createDashboard(ctx context.Context, core Core, p dashboardPanel, config json.RawMessage) error {
	var created dashboardItem
	if err := core.Call(ctx, "lovelace/dashboards/create", createFields(p), &created); err != nil {
		return fmt.Errorf("lovelace/dashboards/create: %w", err)
	}
	if string(config) == "null" {
		return nil
	}
	err := core.Call(ctx, "lovelace/config/save", map[string]any{"url_path": p.URLPath, "config": config}, nil)
	// Core's refusal and a save that never left both leave nothing saved;
	// any other error may have saved it.
	var refused *hacore.CommandError
	switch {
	case err == nil:
		return nil
	case !errors.As(err, &refused) && !errors.Is(err, hacore.ErrNotSent):
		return fmt.Errorf("lovelace/config/save: %w", err)
	}
	if created.ID == "" {
		return &Unconfirmed{Err: fmt.Errorf("lovelace/config/save: %w; the new dashboard's id is unknown, so it was not deleted again", err)}
	}
	if delErr := core.Call(ctx, "lovelace/dashboards/delete", map[string]string{"dashboard_id": created.ID}, nil); delErr != nil {
		return &Unconfirmed{Err: fmt.Errorf("lovelace/config/save: %w; the dashboard without it could not be deleted again: %w", err, delErr)}
	}
	return fmt.Errorf("lovelace/config/save: %w; the dashboard was deleted again", err)
}

func dashboardCreate() Tool {
	return Tool{
		Name:  "dashboard_create",
		Title: "Create a dashboard",
		Description: "Creates a dashboard in Home Assistant's sidebar under a new URL path, with its title and its views." +
			dashboardNote + changeNote,
		Tier:      R2,
		InSession: true,
		Class:     rules.Configure(string(KindDashboard)), Subjects: Subjects{Source: SourceCreated},
		Kind: KindDashboard,
		Endpoints: []Endpoint{
			Command("lovelace/dashboards/list"), Command("lovelace/dashboards/create"), Command("lovelace/config/save"),
			Command("lovelace/config"),
			Command("lovelace/dashboards/delete").Noted("to take back the new dashboard where its views are refused, and for undo"),
		},
		InputSchema: json.RawMessage("{\n  \"type\": \"object\",\n  \"properties\": {\n    " + newDashboardURLPathSchema + ",\n    " +
			dashboardPanelSchema + ",\n    " + dashboardConfigSchema +
			"\n  },\n  \"required\": [\"url_path\", \"title\", \"config\"],\n  \"additionalProperties\": false\n}"),
		Plan: func(ctx context.Context, core Core, args json.RawMessage) (Change, error) {
			given, err := decodeFields(args)
			if err != nil {
				return Change{}, err
			}
			path, err := dashboardPath(given)
			if err != nil {
				return Change{}, err
			}
			if !newDashboardURLPath.MatchString(path) {
				return Change{}, errors.New("url_path of a new dashboard must hold a hyphen, such as airlock-energy")
			}
			fields, err := dashboardPanelFields(given, "url_path", "config")
			if err != nil {
				return Change{}, err
			}
			if _, ok := fields["title"]; !ok {
				return Change{}, errors.New("title is required")
			}
			config, err := composeConfig(given["config"])
			if err != nil {
				return Change{}, err
			}
			panel, err := withPanelFields(dashboardPanel{URLPath: path, ShowInSidebar: true}, fields)
			if err != nil {
				return Change{}, err
			}
			if err := dashboardFree(ctx, core, path); err != nil {
				return Change{}, err
			}
			after, err := (&dashboardState{Dashboard: panel, Config: config}).encode()
			if err != nil {
				return Change{}, err
			}
			return Change{
				Sentence: phrase.Sentence{Form: phrase.Create, Noun: dashboardNoun, Object: path},
				Key:      path, After: after, Left: dashboardLeft(path),
				Apply: func(ctx context.Context, core Core) (string, json.RawMessage, error) {
					if err := dashboardFree(ctx, core, path); err != nil {
						return "", nil, &NotWritten{Err: err}
					}
					if err := createDashboard(ctx, core, panel, config); err != nil {
						return "", nil, err
					}
					return path, json.RawMessage(fmt.Sprintf(`{"created":%q}`, path)), nil
				},
			}, nil
		},
		// What was created is taken back by deleting it, which takes its
		// configuration with it (components/lovelace/__init__.py:193-195
		// @7cabde12812).
		Revert: func(ctx context.Context, core Core, rec Recorded) (Change, error) {
			path := rec.Key
			if path == "" {
				return Change{}, errors.New("the recorded dashboard holds no URL path")
			}
			item, present, err := readDashboard(ctx, core, path)
			if err != nil {
				return Change{}, err
			}
			before, err := present.encode()
			if err != nil {
				return Change{}, err
			}
			return Change{
				Sentence: phrase.Sentence{Form: phrase.Delete, Noun: dashboardNoun, Object: path},
				Object:   path, Name: item.Title, Key: path, Before: before,
				Apply: deleteDashboard(path, present),
			}, nil
		},
	}
}

// dashboardFree refuses a url_path a dashboard holds already, of either
// mode. Core refuses one that is any panel (components/lovelace/
// dashboard.py:296-301 @7cabde12812): that refusal is the second floor.
func dashboardFree(ctx context.Context, core Core, path string) error {
	items, err := listDashboards(ctx, core)
	if err != nil {
		return err
	}
	for i := range items {
		if items[i].URLPath == path {
			return fmt.Errorf("a dashboard %s exists already", path)
		}
	}
	return nil
}

// deleteDashboard deletes the dashboard of the url_path, once it reads
// again as it was planned: its id is taken from that read.
func deleteDashboard(path string, planned dashboardState) func(ctx context.Context, core Core) (string, json.RawMessage, error) {
	return func(ctx context.Context, core Core) (string, json.RawMessage, error) {
		item, now, err := readDashboard(ctx, core, path)
		if err != nil {
			return "", nil, &NotWritten{Err: err}
		}
		if err := unchanged(path, planned, now); err != nil {
			return "", nil, err
		}
		if err := core.Call(ctx, "lovelace/dashboards/delete", map[string]string{"dashboard_id": item.ID}, nil); err != nil {
			return "", nil, fmt.Errorf("lovelace/dashboards/delete: %w", err)
		}
		return path, json.RawMessage(fmt.Sprintf(`{"deleted":%q}`, path)), nil
	}
}

// unchanged refuses a write over a dashboard that is no longer what the
// plan read: Core's save has no check of its own (ADR 0017, decision 10).
// The window between this read and Core's write stays open.
func unchanged(path string, planned, now dashboardState) error {
	if !samePanel(planned.Dashboard, now.Dashboard) || !sameJSON(planned.Config, now.Config) {
		return &NotWritten{Err: fmt.Errorf("the dashboard %s changed since it was read", path)}
	}
	return nil
}

func samePanel(a, b dashboardPanel) bool {
	return a.URLPath == b.URLPath && a.Title == b.Title && a.ShowInSidebar == b.ShowInSidebar && a.RequireAdmin == b.RequireAdmin &&
		(a.Icon == nil) == (b.Icon == nil) && (a.Icon == nil || *a.Icon == *b.Icon)
}

func dashboardUpdate() Tool {
	return Tool{
		Name:  "dashboard_update",
		Title: "Change a dashboard's panel",
		Description: "Changes a dashboard's title, icon, and whether it is shown in the sidebar and to administrators " +
			"only; the fields given replace the stored ones, the others and the views stay." + dashboardNote + changeNote,
		Tier:      R2,
		InSession: true,
		Class:     rules.Configure(string(KindDashboard)), Subjects: Subjects{Source: SourceNamed, Of: rules.TargetDashboard, Named: dashboardNamed},
		Kind: KindDashboard,
		Endpoints: []Endpoint{
			Command("lovelace/dashboards/list"), Command("lovelace/config"), Command("lovelace/dashboards/update"),
		},
		InputSchema: json.RawMessage("{\n  \"type\": \"object\",\n  \"properties\": {\n    " + dashboardURLPathSchema + ",\n    " +
			dashboardPanelSchema + "\n  },\n  \"required\": [\"url_path\"],\n  \"additionalProperties\": false\n}"),
		Plan: func(ctx context.Context, core Core, args json.RawMessage) (Change, error) {
			given, err := decodeFields(args)
			if err != nil {
				return Change{}, err
			}
			path, err := dashboardPath(given)
			if err != nil {
				return Change{}, err
			}
			fields, err := dashboardPanelFields(given, "url_path")
			if err != nil {
				return Change{}, err
			}
			if len(fields) == 0 {
				return Change{}, errors.New("invalid arguments: title, icon, show_in_sidebar or require_admin must be given")
			}
			item, before, err := readDashboard(ctx, core, path)
			if err != nil {
				return Change{}, err
			}
			panel, err := withPanelFields(before.Dashboard, fields)
			if err != nil {
				return Change{}, err
			}
			return planPanel(path, item.Title, before, panel)
		},
		// A change of the panel is taken back by sending every field of the
		// panel before.
		Revert: func(ctx context.Context, core Core, rec Recorded) (Change, error) {
			was, err := decodeDashboardState(rec.Before)
			if err != nil {
				return Change{}, err
			}
			item, present, err := readDashboard(ctx, core, was.Dashboard.URLPath)
			if err != nil {
				return Change{}, err
			}
			return planPanel(was.Dashboard.URLPath, item.Title, present, was.Dashboard)
		},
	}
}

// planPanel plans setting a dashboard's panel to panel: the whole panel is
// sent, a patch Core merges into the item (components/lovelace/
// dashboard.py:312-320 @7cabde12812), an icon removed by null.
func planPanel(path, name string, before dashboardState, panel dashboardPanel) (Change, error) {
	beforeRaw, err := before.encode()
	if err != nil {
		return Change{}, err
	}
	after := dashboardState{Dashboard: panel, Config: before.Config}
	afterRaw, err := after.encode()
	if err != nil {
		return Change{}, err
	}
	return Change{
		Sentence: phrase.Sentence{Form: phrase.Change, Noun: dashboardNoun, Object: path},
		Object:   path, Name: name, Key: path, Before: beforeRaw, After: afterRaw, Left: dashboardLeft(path),
		Apply: func(ctx context.Context, core Core) (string, json.RawMessage, error) {
			item, now, err := readDashboard(ctx, core, path)
			if err != nil {
				return "", nil, &NotWritten{Err: err}
			}
			if err := unchanged(path, before, now); err != nil {
				return "", nil, err
			}
			fields := map[string]any{
				"dashboard_id": item.ID, "title": panel.Title, "show_in_sidebar": panel.ShowInSidebar,
				"require_admin": panel.RequireAdmin, "icon": panel.Icon,
			}
			if err := core.Call(ctx, "lovelace/dashboards/update", fields, nil); err != nil {
				return "", nil, fmt.Errorf("lovelace/dashboards/update: %w", err)
			}
			return path, json.RawMessage(fmt.Sprintf(`{"changed":%q}`, path)), nil
		},
	}, nil
}

func dashboardSave() Tool {
	return Tool{
		Name:  "dashboard_save",
		Title: "Replace a dashboard's views",
		Description: "Replaces every view of a dashboard with the views given; its title and other panel fields stay." +
			dashboardNote + changeNote,
		Tier:      R2,
		InSession: true,
		Class:     rules.Configure(string(KindDashboard)), Subjects: Subjects{Source: SourceNamed, Of: rules.TargetDashboard, Named: dashboardNamed},
		Kind: KindDashboard,
		Endpoints: []Endpoint{
			Command("lovelace/dashboards/list"), Command("lovelace/config"), Command("lovelace/config/save"),
		},
		InputSchema: json.RawMessage("{\n  \"type\": \"object\",\n  \"properties\": {\n    " + dashboardURLPathSchema + ",\n    " +
			dashboardConfigSchema + "\n  },\n  \"required\": [\"url_path\", \"config\"],\n  \"additionalProperties\": false\n}"),
		Plan: func(ctx context.Context, core Core, args json.RawMessage) (Change, error) {
			given, err := decodeFields(args)
			if err != nil {
				return Change{}, err
			}
			path, err := dashboardPath(given)
			if err != nil {
				return Change{}, err
			}
			for key := range given {
				if key != "url_path" && key != "config" {
					return Change{}, fmt.Errorf("invalid arguments: unknown field %q", key)
				}
			}
			config, err := composeConfig(given["config"])
			if err != nil {
				return Change{}, err
			}
			item, before, err := readDashboard(ctx, core, path)
			if err != nil {
				return Change{}, err
			}
			return planConfig(path, item.Title, before, config)
		},
		// A save is taken back by saving the configuration before; where
		// there was none, by an empty one (emptyDashboard).
		Revert: func(ctx context.Context, core Core, rec Recorded) (Change, error) {
			was, err := decodeDashboardState(rec.Before)
			if err != nil {
				return Change{}, err
			}
			item, present, err := readDashboard(ctx, core, was.Dashboard.URLPath)
			if err != nil {
				return Change{}, err
			}
			return planConfig(was.Dashboard.URLPath, item.Title, present, was.Config)
		},
	}
}

// planConfig plans saving config over the dashboard's configuration:
// read, compare, write (ADR 0017, decision 10).
func planConfig(path, name string, before dashboardState, config json.RawMessage) (Change, error) {
	beforeRaw, err := before.encode()
	if err != nil {
		return Change{}, err
	}
	after := dashboardState{Dashboard: before.Dashboard, Config: config}
	afterRaw, err := after.encode()
	if err != nil {
		return Change{}, err
	}
	saved := after.Config
	if string(saved) == "null" {
		saved = emptyDashboard
	}
	return Change{
		Sentence: phrase.Sentence{Form: phrase.Change, Noun: dashboardNoun, Object: path},
		Object:   path, Name: name, Key: path, Before: beforeRaw, After: afterRaw, Left: dashboardLeft(path),
		Apply: func(ctx context.Context, core Core) (string, json.RawMessage, error) {
			_, now, err := readDashboard(ctx, core, path)
			if err != nil {
				return "", nil, &NotWritten{Err: err}
			}
			if err := unchanged(path, before, now); err != nil {
				return "", nil, err
			}
			if err := core.Call(ctx, "lovelace/config/save", map[string]any{"url_path": path, "config": saved}, nil); err != nil {
				return "", nil, fmt.Errorf("lovelace/config/save: %w", err)
			}
			return path, json.RawMessage(fmt.Sprintf(`{"changed":%q}`, path)), nil
		},
	}, nil
}

func dashboardDelete() Tool {
	return Tool{
		Name:  "dashboard_delete",
		Title: "Delete a dashboard",
		Description: "Deletes a dashboard and its views from Home Assistant's sidebar. An undo creates it again under " +
			"its URL path with the views it had." + dashboardNote + changeNote,
		Tier:      R2,
		InSession: true,
		Class:     rules.Configure(string(KindDashboard)), Subjects: Subjects{Source: SourceNamed, Of: rules.TargetDashboard, Named: dashboardNamed},
		Kind: KindDashboard,
		Endpoints: []Endpoint{
			Command("lovelace/dashboards/list"), Command("lovelace/config"), Command("lovelace/dashboards/delete"),
			Command("lovelace/dashboards/create").UndoOnly(), Command("lovelace/config/save").UndoOnly(),
		},
		InputSchema: json.RawMessage("{\n  \"type\": \"object\",\n  \"properties\": {\n    " + dashboardURLPathSchema +
			"\n  },\n  \"required\": [\"url_path\"],\n  \"additionalProperties\": false\n}"),
		Plan: func(ctx context.Context, core Core, args json.RawMessage) (Change, error) {
			given, err := decodeFields(args)
			if err != nil {
				return Change{}, err
			}
			path, err := dashboardPath(given)
			if err != nil {
				return Change{}, err
			}
			if len(given) != 1 {
				return Change{}, errors.New("invalid arguments: only url_path is taken")
			}
			item, before, err := readDashboard(ctx, core, path)
			if err != nil {
				return Change{}, err
			}
			beforeRaw, err := before.encode()
			if err != nil {
				return Change{}, err
			}
			return Change{
				Sentence: phrase.Sentence{Form: phrase.Delete, Noun: dashboardNoun, Object: path},
				Object:   path, Name: item.Title, Key: path, Before: beforeRaw,
				Apply: deleteDashboard(path, before),
			}, nil
		},
		// A deletion is taken back by creating the dashboard again under
		// its url_path and saving its configuration, which Core deleted
		// with it (components/lovelace/__init__.py:193-195 @7cabde12812).
		// A url_path that is a dashboard again is not taken.
		Revert: func(ctx context.Context, core Core, rec Recorded) (Change, error) {
			was, err := decodeDashboardState(rec.Before)
			if err != nil {
				return Change{}, err
			}
			path := was.Dashboard.URLPath
			// A dashboard that holds the url_path again is the object
			// changed since: the plan carries its state, which differs
			// from the absent one the deletion left, so the page lists it
			// and the undo is refused. One ha-airlock cannot read is in
			// use.
			if err := dashboardFree(ctx, core, path); err != nil {
				_, present, readErr := readDashboard(ctx, core, path)
				if readErr != nil {
					return Change{}, inUse("%s", err.Error())
				}
				before, encErr := present.encode()
				if encErr != nil {
					return Change{}, encErr
				}
				return Change{
					Sentence: phrase.Sentence{Form: phrase.Create, Noun: dashboardNoun, Object: path},
					Object:   path, Key: path, Before: before,
				}, nil
			}
			return Change{
				Sentence: phrase.Sentence{Form: phrase.Create, Noun: dashboardNoun, Object: path},
				Key:      path, After: rec.Before, Left: dashboardLeft(path),
				Apply: func(ctx context.Context, core Core) (string, json.RawMessage, error) {
					if err := createDashboard(ctx, core, was.Dashboard, was.Config); err != nil {
						return "", nil, err
					}
					return path, json.RawMessage(fmt.Sprintf(`{"created":%q}`, path)), nil
				},
			}, nil
		},
	}
}

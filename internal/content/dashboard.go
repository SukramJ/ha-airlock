// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package content

import (
	"encoding/json"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// A dashboard is configuration a person later looks at and taps: a card's
// action runs on the viewer's connection, never on ha-airlock's (ADR 0017,
// Context). The check therefore accepts a closed table of cards, and the
// server writes every action key of a card itself: a key the frontend does
// not find is not "no action" but more-info
// (panels/lovelace/common/handle-action.ts:42-54 @eb666715ed2), whose
// dialog controls. Each entry of the table was read at that frontend
// commit (notes/adr0017-card-entries-fact-note.md).
//
// Two functions share the table. DashboardConfig composes the stored form
// from what a client writes; Dashboard reads a stored form and accepts it
// only when it is exactly what DashboardConfig composes, so that read,
// write, undo and the page apply one check.

// Bounds of a dashboard's configuration. They are ha-airlock's, not Core's
// (Core stores any object, components/lovelace/dashboard.py:156
// @7cabde12812): they keep an approval readable and a check bounded.
const (
	maxViews        = 20
	maxSections     = 20
	maxCards        = 50
	maxRows         = 50
	maxText         = 255
	maxColumns      = 10
	maxColumnSpan   = 10
	dashboardToggle = "toggle"
)

// dashboardControlDomains are the domains a card may switch: the domains
// ADR 0008's service table already lets configuration switch, so that a
// rule's control means on a dashboard what it means for a control tool
// (ADR 0017, decision 4).
var dashboardControlDomains = []string{"input_boolean", "light", "switch"}

// themeColors are the colour names the frontend turns into a theme
// variable; any other string it passes on verbatim into a style
// (common/color/compute-color.ts:1-26, :41-46 @eb666715ed2).
var themeColors = []string{
	"primary", "accent", "red", "pink", "purple", "deep-purple", "indigo",
	"blue", "light-blue", "cyan", "teal", "green", "light-green", "lime",
	"yellow", "amber", "orange", "deep-orange", "brown", "light-grey",
	"grey", "dark-grey", "blue-grey", "black", "white",
}

// headingStyles are the heading card's styles
// (panels/lovelace/cards/types.ts:766 @eb666715ed2).
var headingStyles = []string{"title", "subtitle"}

// mdiIcon is an icon of the Material Design set by name: nothing that
// could be read as a URL or a path.
var mdiIcon = regexp.MustCompile(`^mdi:[a-z0-9]+(-[a-z0-9]+)*$`)

// viewPath is a view's path inside its dashboard, a URL segment.
var viewPath = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// cardActionKeys are every key that makes a card act on a gesture, in every
// card of the table: the tile reads six
// (panels/lovelace/cards/types.ts:742-749 @eb666715ed2). A client never
// writes one; the server writes those of the card's type.
var cardActionKeys = []string{
	"tap_action", "hold_action", "double_tap_action",
	"icon_tap_action", "icon_hold_action", "icon_double_tap_action",
}

// tileActions, rowActions and headingActions are the action keys the server
// writes per card type. A tile has all six. A row of an entities card has
// the three of the generic row
// (panels/lovelace/components/hui-generic-entity-row.ts:110-131
// @eb666715ed2). A heading binds no hold or double tap, so its tap is its
// only gesture (panels/lovelace/cards/hui-heading-card.ts:121-122
// @eb666715ed2).
var (
	tileActions    = cardActionKeys
	rowActions     = cardActionKeys[:3]
	headingActions = cardActionKeys[:1]
)

// actionNone is the action that does nothing
// (panels/lovelace/common/handle-action.ts:108-209 @eb666715ed2: it
// matches no case).
func actionNone() map[string]any { return map[string]any{"action": "none"} }

// DashboardConfig composes the configuration a dashboard is saved with
// from the configuration a client writes, and says which entities it
// names. The client writes no action key; a tile asks for a switch with
// "control": "toggle". What the table does not hold is refused with its
// place, as views[1].sections[0].cards[2].type.
//
// Every entity is named for read; a tile's entity under control is named
// for control as well. What a rule decides — the lock minimum, an entity
// Home Assistant does not know — is the gate's.
func DashboardConfig(client json.RawMessage) (json.RawMessage, Named, *Refusal) {
	stored, named, r := composeDashboard(client)
	if r != nil {
		return nil, Named{}, r
	}
	out, err := json.Marshal(stored)
	if err != nil {
		return nil, Named{}, &Refusal{Reason: "the dashboard could not be encoded"}
	}
	return out, named, nil
}

// Dashboard reads a dashboard's configuration as Home Assistant stores it
// and says which entities it names. It accepts exactly what DashboardConfig
// composes: a configuration with a card of another type, a key the table
// does not name, or an action key that is not the one the server writes is
// refused. A configuration the owner edited in the frontend is refused as
// soon as it holds anything else (ADR 0017, decision 6).
func Dashboard(stored json.RawMessage) (Named, *Refusal) {
	if r := tooDeep(stored); r != nil {
		return Named{}, r
	}
	// The stored form is walked once as it is: a key given twice would be
	// resolved silently by the decoding below, and Core might read the other.
	if r := eachString("", stored, dashAt, refuseTemplate); r != nil {
		return Named{}, r
	}
	client, r := decomposeDashboard(stored)
	if r != nil {
		return Named{}, r
	}
	again, named, r := composeDashboard(client)
	if r != nil {
		return Named{}, r
	}
	var held any
	if err := json.Unmarshal(stored, &held); err != nil {
		return Named{}, &Refusal{Reason: "the dashboard is not JSON"}
	}
	var composed any
	raw, err := json.Marshal(again)
	if err != nil || json.Unmarshal(raw, &composed) != nil {
		return Named{}, &Refusal{Reason: "the dashboard could not be encoded"}
	}
	if !reflect.DeepEqual(held, composed) {
		return Named{}, &Refusal{Reason: "a card acts otherwise than ha-airlock writes it"}
	}
	return named, nil
}

// dashAt is the place of a key below place, in the dotted notation of a
// dashboard: views[1].sections[0].
func dashAt(place, key string) string {
	if place == "" {
		return key
	}
	if key == "" {
		return place
	}
	return place + "." + key
}

// composer builds the stored form and collects the entities it names.
type composer struct {
	named Named
}

func composeDashboard(raw json.RawMessage) (map[string]any, Named, *Refusal) {
	if r := tooDeep(raw); r != nil {
		return nil, Named{}, r
	}
	if r := eachString("", raw, dashAt, refuseTemplate); r != nil {
		return nil, Named{}, r
	}
	top, err := object(raw)
	if err != nil {
		return nil, Named{}, &Refusal{Reason: "the dashboard is not a JSON object"}
	}
	if r := dashOnlyKeys("", top, "views"); r != nil {
		return nil, Named{}, r
	}
	items, r := dashList("views", top["views"], maxViews, true)
	if r != nil {
		return nil, Named{}, r
	}
	c := &composer{named: Named{Places: newPlaces()}}
	views := make([]any, 0, len(items))
	for i, item := range items {
		view, r := c.view(index("views", i), item)
		if r != nil {
			return nil, Named{}, r
		}
		views = append(views, view)
	}
	slices.Sort(c.named.Read)
	slices.Sort(c.named.Control)
	return map[string]any{"views": views}, c.named, nil
}

// view composes one view: a sections view holds sections, a masonry view
// cards, never the other. A sections view shows its own cards only in edit
// mode (panels/lovelace/views/hui-sections-view.ts:396-400 @eb666715ed2),
// and a masonry view does not render sections.
func (c *composer) view(place string, raw json.RawMessage) (map[string]any, *Refusal) {
	fields, err := object(raw)
	if err != nil {
		return nil, &Refusal{Place: place, Reason: "a view is a JSON object"}
	}
	typ, r := dashOneOf(dashAt(place, "type"), fields["type"], []string{"sections", "masonry"})
	if r != nil {
		return nil, r
	}
	out := map[string]any{"type": typ}
	var children string
	if typ == "sections" {
		children = "sections"
		r = dashOnlyKeys(place, fields, "type", "title", "path", "icon", "max_columns", "sections")
	} else {
		children = "cards"
		r = dashOnlyKeys(place, fields, "type", "title", "path", "icon", "cards")
	}
	if r != nil {
		return nil, r
	}
	if r := dashTexts(place, fields, out, "title"); r != nil {
		return nil, r
	}
	if r := dashPattern(place, fields, out, "path", viewPath, "a view's path is lower-case words joined by hyphens"); r != nil {
		return nil, r
	}
	if r := dashIcon(place, fields, out); r != nil {
		return nil, r
	}
	if r := dashNumber(place, fields, out, "max_columns", maxColumns); r != nil {
		return nil, r
	}
	items, r := dashList(dashAt(place, children), fields[children], limitOf(children), false)
	if r != nil {
		return nil, r
	}
	composed := make([]any, 0, len(items))
	for i, item := range items {
		var part map[string]any
		if children == "sections" {
			part, r = c.section(index(dashAt(place, children), i), item)
		} else {
			part, r = c.card(index(dashAt(place, children), i), item)
		}
		if r != nil {
			return nil, r
		}
		composed = append(composed, part)
	}
	out[children] = composed
	return out, nil
}

func limitOf(children string) int {
	if children == "sections" {
		return maxSections
	}
	return maxCards
}

// section composes a grid section; everything it renders beyond its cards
// is edit mode (panels/lovelace/sections/hui-grid-section.ts:81, :150-168
// @eb666715ed2).
func (c *composer) section(place string, raw json.RawMessage) (map[string]any, *Refusal) {
	fields, err := object(raw)
	if err != nil {
		return nil, &Refusal{Place: place, Reason: "a section is a JSON object"}
	}
	if r := dashOnlyKeys(place, fields, "type", "column_span", "cards"); r != nil {
		return nil, r
	}
	if _, r := dashOneOf(dashAt(place, "type"), fields["type"], []string{"grid"}); r != nil {
		return nil, r
	}
	out := map[string]any{"type": "grid"}
	if r := dashNumber(place, fields, out, "column_span", maxColumnSpan); r != nil {
		return nil, r
	}
	items, r := dashList(dashAt(place, "cards"), fields["cards"], maxCards, false)
	if r != nil {
		return nil, r
	}
	cards := make([]any, 0, len(items))
	for i, item := range items {
		card, r := c.card(index(dashAt(place, "cards"), i), item)
		if r != nil {
			return nil, r
		}
		cards = append(cards, card)
	}
	out["cards"] = cards
	return out, nil
}

// card composes one card of the table.
func (c *composer) card(place string, raw json.RawMessage) (map[string]any, *Refusal) {
	fields, err := object(raw)
	if err != nil {
		return nil, &Refusal{Place: place, Reason: "a card is a JSON object"}
	}
	if r := noActionKey(place, fields); r != nil {
		return nil, r
	}
	typ, r := dashOneOf(dashAt(place, "type"), fields["type"], []string{"heading", "tile", "entities"})
	if r != nil {
		return nil, r
	}
	switch typ {
	case "heading":
		return c.heading(place, fields)
	case "tile":
		return c.tile(place, fields)
	default:
		return c.entities(place, fields)
	}
}

// heading composes a heading card: a text and an icon, no badge (they are
// rendered only for the key, panels/lovelace/cards/hui-heading-card.ts:141
// @eb666715ed2).
func (c *composer) heading(place string, fields map[string]json.RawMessage) (map[string]any, *Refusal) {
	if r := dashOnlyKeys(place, fields, "type", "heading", "heading_style", "icon"); r != nil {
		return nil, r
	}
	out := map[string]any{"type": "heading"}
	if r := dashTexts(place, fields, out, "heading"); r != nil {
		return nil, r
	}
	if raw, ok := fields["heading_style"]; ok {
		style, r := dashOneOf(dashAt(place, "heading_style"), raw, headingStyles)
		if r != nil {
			return nil, r
		}
		out["heading_style"] = style
	}
	if r := dashIcon(place, fields, out); r != nil {
		return nil, r
	}
	writeActions(out, headingActions)
	return out, nil
}

// tile composes a tile card: no feature is written, so none renders
// (panels/lovelace/card-features/common/feature-layout.ts:19-24
// @eb666715ed2), and all six action keys are the server's. Under control
// the icon's tap toggles the card's own entity and nothing else
// (panels/lovelace/common/handle-action.ts:166-178 @eb666715ed2).
func (c *composer) tile(place string, fields map[string]json.RawMessage) (map[string]any, *Refusal) {
	if r := dashOnlyKeys(place, fields, "type", "entity", "name", "icon", "color", "vertical", "control"); r != nil {
		return nil, r
	}
	out := map[string]any{"type": "tile"}
	entity, r := c.entity(dashAt(place, "entity"), fields["entity"])
	if r != nil {
		return nil, r
	}
	out["entity"] = entity
	if r := dashTexts(place, fields, out, "name"); r != nil {
		return nil, r
	}
	if r := dashIcon(place, fields, out); r != nil {
		return nil, r
	}
	if raw, ok := fields["color"]; ok {
		color, r := dashOneOf(dashAt(place, "color"), raw, themeColors)
		if r != nil {
			return nil, r
		}
		out["color"] = color
	}
	if raw, ok := fields["vertical"]; ok {
		if k := kind(raw); k != 't' && k != 'f' {
			return nil, &Refusal{Place: dashAt(place, "vertical"), Reason: "vertical is true or false"}
		}
		out["vertical"] = kind(raw) == 't'
	}
	writeActions(out, tileActions)
	raw, ok := fields["control"]
	if !ok {
		return out, nil
	}
	controlPlace := dashAt(place, "control")
	if _, r := dashOneOf(controlPlace, raw, []string{dashboardToggle}); r != nil {
		return nil, r
	}
	if domain, _, _ := strings.Cut(entity, "."); !slices.Contains(dashboardControlDomains, domain) {
		return nil, &Refusal{Place: controlPlace, Reason: "a card switches only an entity of " + strings.Join(dashboardControlDomains, ", ")}
	}
	out["icon_tap_action"] = map[string]any{"action": dashboardToggle}
	c.name(&c.named.Control, c.named.Places.Control, entity, controlPlace)
	return out, nil
}

// entities composes an entities card: every row is a simple-entity row,
// which a row's type makes it whatever its domain
// (panels/lovelace/create-element/create-element-base.ts:290-298
// @eb666715ed2), with the generic row's three action keys; the header
// toggle is off, which it is not by default
// (panels/lovelace/cards/hui-entities-card.ts:37-51 @eb666715ed2).
func (c *composer) entities(place string, fields map[string]json.RawMessage) (map[string]any, *Refusal) {
	if r := dashOnlyKeys(place, fields, "type", "title", "entities"); r != nil {
		return nil, r
	}
	out := map[string]any{"type": "entities", "show_header_toggle": false}
	if r := dashTexts(place, fields, out, "title"); r != nil {
		return nil, r
	}
	rowsPlace := dashAt(place, "entities")
	items, r := dashList(rowsPlace, fields["entities"], maxRows, true)
	if r != nil {
		return nil, r
	}
	if len(items) == 0 {
		return nil, &Refusal{Place: rowsPlace, Reason: "an entities card names at least one entity"}
	}
	rows := make([]any, 0, len(items))
	for i, item := range items {
		rowPlace := index(rowsPlace, i)
		row, err := object(item)
		if err != nil {
			return nil, &Refusal{Place: rowPlace, Reason: "a row is a JSON object of entity, name and icon"}
		}
		if r := noActionKey(rowPlace, row); r != nil {
			return nil, r
		}
		if r := dashOnlyKeys(rowPlace, row, "entity", "name", "icon"); r != nil {
			return nil, r
		}
		composed := map[string]any{"type": "simple-entity"}
		entity, r := c.entity(dashAt(rowPlace, "entity"), row["entity"])
		if r != nil {
			return nil, r
		}
		composed["entity"] = entity
		if r := dashTexts(rowPlace, row, composed, "name"); r != nil {
			return nil, r
		}
		if r := dashIcon(rowPlace, row, composed); r != nil {
			return nil, r
		}
		writeActions(composed, rowActions)
		rows = append(rows, composed)
	}
	out["entities"] = rows
	return out, nil
}

// entity reads a card's entity, names it for read and returns it.
func (c *composer) entity(place string, raw json.RawMessage) (string, *Refusal) {
	if raw == nil {
		return "", &Refusal{Place: place, Reason: "the card needs its entity"}
	}
	var id string
	if kind(raw) != '"' || json.Unmarshal(raw, &id) != nil || !entityID.MatchString(id) {
		return "", &Refusal{Place: place, Reason: "not an entity id of the form domain.object_id in lower case"}
	}
	c.name(&c.named.Read, c.named.Places.Read, id, place)
	return id, nil
}

// name adds an entity to one use of Named once, with its first place.
func (c *composer) name(ids *[]string, places map[string]string, id, place string) {
	if _, ok := places[id]; ok {
		return
	}
	*ids = append(*ids, id)
	places[id] = place
}

// dashTexts copies each named key that is present as a non-empty string of at
// most maxText characters.
func dashTexts(place string, fields map[string]json.RawMessage, out map[string]any, keys ...string) *Refusal {
	for _, key := range keys {
		raw, ok := fields[key]
		if !ok {
			continue
		}
		var s string
		if kind(raw) != '"' || json.Unmarshal(raw, &s) != nil || s == "" || utf8.RuneCountInString(s) > maxText {
			return &Refusal{Place: dashAt(place, key), Reason: "a text of 1 to " + strconv.Itoa(maxText) + " characters"}
		}
		out[key] = s
	}
	return nil
}

// writeActions writes the given action keys as none.
func writeActions(out map[string]any, keys []string) {
	for _, key := range keys {
		out[key] = actionNone()
	}
}

// noActionKey refuses an action key or a feature from the client: every
// action key is the server's (ADR 0017, decision 4).
func noActionKey(place string, fields map[string]json.RawMessage) *Refusal {
	for _, key := range sortedKeys(fields) {
		if slices.Contains(cardActionKeys, key) || key == "features" {
			return &Refusal{Place: dashAt(place, key), Reason: "ha-airlock writes every action of a card itself; a card switches only through \"control\": \"toggle\""}
		}
	}
	return nil
}

// dashOnlyKeys refuses a key that is not one of keys.
func dashOnlyKeys(place string, fields map[string]json.RawMessage, keys ...string) *Refusal {
	for _, key := range sortedKeys(fields) {
		if !slices.Contains(keys, key) {
			return &Refusal{Place: dashAt(place, key), Reason: "not accepted here; accepted are " + strings.Join(keys, ", ")}
		}
	}
	return nil
}

// dashOneOf reads a string that must be one of values; an absent one
// (raw nil) is refused.
func dashOneOf(place string, raw json.RawMessage, values []string) (string, *Refusal) {
	var s string
	if raw == nil || kind(raw) != '"' || json.Unmarshal(raw, &s) != nil || !slices.Contains(values, s) {
		return "", &Refusal{Place: place, Reason: "one of " + strings.Join(values, ", ")}
	}
	return s, nil
}

// dashPattern copies a string key that matches re.
func dashPattern(place string, fields map[string]json.RawMessage, out map[string]any, key string, re *regexp.Regexp, reason string) *Refusal {
	raw, ok := fields[key]
	if !ok {
		return nil
	}
	var s string
	if kind(raw) != '"' || json.Unmarshal(raw, &s) != nil || len(s) > maxText || !re.MatchString(s) {
		return &Refusal{Place: dashAt(place, key), Reason: reason}
	}
	out[key] = s
	return nil
}

// dashIcon copies an icon given by its Material Design name.
func dashIcon(place string, fields map[string]json.RawMessage, out map[string]any) *Refusal {
	return dashPattern(place, fields, out, "icon", mdiIcon, "an icon is mdi: and its name")
}

// dashNumber copies a whole number from 1 to limit; 1.0 and 1e0 are refused,
// so that the stored form is the one composed.
func dashNumber(place string, fields map[string]json.RawMessage, out map[string]any, key string, limit int) *Refusal {
	raw, ok := fields[key]
	if !ok {
		return nil
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil || n < 1 || n > limit {
		return &Refusal{Place: dashAt(place, key), Reason: "a whole number from 1 to " + strconv.Itoa(limit)}
	}
	out[key] = n
	return nil
}

// dashList reads a JSON list of at most limit items; required says whether
// the key must be present. An absent optional list is empty.
func dashList(place string, raw json.RawMessage, limit int, required bool) ([]json.RawMessage, *Refusal) {
	if raw == nil {
		if required {
			return nil, &Refusal{Place: place, Reason: "missing"}
		}
		return nil, nil
	}
	var items []json.RawMessage
	if kind(raw) != '[' || json.Unmarshal(raw, &items) != nil {
		return nil, &Refusal{Place: place, Reason: "a JSON list"}
	}
	if len(items) > limit {
		return nil, &Refusal{Place: place, Reason: "at most " + strconv.Itoa(limit)}
	}
	return items, nil
}

// decomposeDashboard turns a stored form back into the form a client
// writes: the action keys the server wrote are taken off, a tile whose
// dashIcon tap toggles gets "control": "toggle". Whether what was taken off
// was exactly what the server writes is Dashboard's comparison, not this
// function's.
func decomposeDashboard(raw json.RawMessage) (json.RawMessage, *Refusal) {
	var top any
	if err := json.Unmarshal(raw, &top); err != nil {
		return nil, &Refusal{Reason: "the dashboard is not JSON"}
	}
	fields, ok := top.(map[string]any)
	if !ok {
		return nil, &Refusal{Reason: "the dashboard is not a JSON object"}
	}
	views, _ := fields["views"].([]any)
	for _, v := range views {
		view, _ := v.(map[string]any)
		decomposeCards(view["cards"])
		sections, _ := view["sections"].([]any)
		for _, s := range sections {
			section, _ := s.(map[string]any)
			decomposeCards(section["cards"])
		}
	}
	out, err := json.Marshal(top)
	if err != nil {
		return nil, &Refusal{Reason: "the dashboard could not be encoded"}
	}
	return out, nil
}

// decomposeCards takes the server's keys off each card of a list. It
// changes only what it recognises; anything else stays and is refused by
// the composition that follows.
func decomposeCards(v any) {
	cards, _ := v.([]any)
	for _, item := range cards {
		card, ok := item.(map[string]any)
		if !ok {
			continue
		}
		switch card["type"] {
		case "tile":
			if reflect.DeepEqual(card["icon_tap_action"], map[string]any{"action": dashboardToggle}) {
				card["control"] = dashboardToggle
			}
			dashStrip(card, tileActions)
		case "heading":
			dashStrip(card, headingActions)
		case "entities":
			delete(card, "show_header_toggle")
			rows, _ := card["entities"].([]any)
			for _, r := range rows {
				row, ok := r.(map[string]any)
				if !ok {
					continue
				}
				if row["type"] == "simple-entity" {
					delete(row, "type")
				}
				dashStrip(row, rowActions)
			}
		}
	}
}

func dashStrip(fields map[string]any, keys []string) {
	for _, key := range keys {
		delete(fields, key)
	}
}

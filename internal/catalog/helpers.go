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
	"math"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/phrase"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// A helper is an item of a storage collection in Home Assistant, and an
// entity stands for it: the entity's registry entry has the helper's domain
// as platform and the item's id as unique id
// (homeassistant/helpers/collection.py:479-491, Core 3f8160ce7ff). The
// tools name a helper by that entity, because the entity is what the owner
// sees and labels; the item id is looked up.

// helperField is one field of a helper's stored configuration.
type helperField struct {
	name string
	// schema is the field's JSON Schema, for the tool's input schema.
	schema string
	// check refuses a value Home Assistant would refuse, or that this
	// server does not pass on.
	check func(value json.RawMessage) error
	// required says that the domain's schema requires the field.
	required bool
}

// helperDomain declares the tools for the helpers of one domain. The fields
// are those of the domain's storage schema; a name is required by all.
type helperDomain struct {
	domain string
	// noun is what the helper is called in a sentence.
	noun   phrase.Noun
	fields []helperField
	// secret says that a stored helper holds a secret. Such a helper's
	// configuration is not returned, and it is neither changed nor
	// deleted through this server. Nil if the domain has none.
	secret func(fields map[string]json.RawMessage) bool
}

// required renders the names of the required fields for an input schema,
// after the given ones.
func (d helperDomain) required(first ...string) string {
	names := make([]string, 0, len(first)+len(d.fields))
	for _, name := range first {
		names = append(names, fmt.Sprintf("%q", name))
	}
	for _, f := range d.fields {
		if f.required {
			names = append(names, fmt.Sprintf("%q", f.name))
		}
	}
	return strings.Join(names, ", ")
}

// withheld reports whether a stored helper holds a secret.
func (d helperDomain) withheld(fields map[string]json.RawMessage) bool {
	return d.secret != nil && d.secret(fields)
}

var iconShape = regexp.MustCompile(`^[a-z0-9-]{1,32}:[a-z0-9-]{1,64}$`)

func checkName(value json.RawMessage) error {
	var name string
	if err := json.Unmarshal(value, &name); err != nil {
		return errors.New("name must be a string")
	}
	if n := len([]rune(name)); n < 1 || n > 100 || strings.TrimSpace(name) == "" {
		return errors.New("name must have between 1 and 100 characters")
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return errors.New("name must not contain control characters")
		}
	}
	return nil
}

func checkIcon(value json.RawMessage) error {
	var icon string
	if err := json.Unmarshal(value, &icon); err != nil || !iconShape.MatchString(icon) {
		return errors.New("icon must have the form prefix:name, such as mdi:account")
	}
	return nil
}

func checkBool(name string) func(json.RawMessage) error {
	return func(value json.RawMessage) error {
		var b bool
		// A null decodes into a bool without an error.
		if k := jsonKind(value); (k != 't' && k != 'f') || json.Unmarshal(value, &b) != nil {
			return fmt.Errorf("%s must be true or false", name)
		}
		return nil
	}
}

var nameField = helperField{
	name: "name", check: checkName, required: true,
	schema: `{"type": "string", "minLength": 1, "maxLength": 100, "description": "The helper's name."}`,
}

var iconField = helperField{
	name: "icon", check: checkIcon,
	schema: `{"type": "string", "pattern": "^[a-z0-9-]{1,32}:[a-z0-9-]{1,64}$", "description": "An icon, for example mdi:account."}`,
}

// inputBoolean has the fields of
// homeassistant/components/input_boolean/__init__.py:31-35 (Core
// 3f8160ce7ff).
var inputBoolean = helperDomain{
	domain: "input_boolean", noun: phrase.Noun{English: "toggle helper", Article: "a", German: "Schalter-Helfer", Gender: phrase.Masculine},
	fields: []helperField{
		nameField, iconField,
		{
			name: "initial", check: checkBool("initial"),
			schema: `{"type": "boolean", "description": "The state the helper has when Home Assistant starts. If left out, the last state is restored."}`,
		},
	},
}

// jsonKind returns the first byte of a JSON value. json.Unmarshal takes a
// null into a string, a bool or a number without an error, and a quoted
// number into a json.Number, so a check looks at the kind first.
func jsonKind(value json.RawMessage) byte {
	trimmed := bytes.TrimSpace(value)
	if len(trimmed) == 0 {
		return 0
	}
	return trimmed[0]
}

func isJSONNumber(value json.RawMessage) bool {
	k := jsonKind(value)
	return k == '-' || (k >= '0' && k <= '9')
}

func isJSONNull(value json.RawMessage) bool {
	return string(bytes.TrimSpace(value)) == "null"
}

// checkNumber accepts a JSON number, with or without a fraction.
func checkNumber(name string) func(json.RawMessage) error {
	return func(value json.RawMessage) error {
		var f float64
		if !isJSONNumber(value) || json.Unmarshal(value, &f) != nil {
			return fmt.Errorf("%s must be a number", name)
		}
		return nil
	}
}

// checkPositiveNumber accepts a JSON number greater than zero.
func checkPositiveNumber(name string) func(json.RawMessage) error {
	return func(value json.RawMessage) error {
		var f float64
		if !isJSONNumber(value) || json.Unmarshal(value, &f) != nil || f <= 0 {
			return fmt.Errorf("%s must be a number greater than 0", name)
		}
		return nil
	}
}

// parseInteger reads a JSON number without fraction or exponent that fits
// an int64.
func parseInteger(value json.RawMessage) (int64, bool) {
	if !isJSONNumber(value) {
		return 0, false
	}
	text := string(bytes.TrimSpace(value))
	if strings.ContainsAny(text, ".eE") {
		return 0, false
	}
	n, err := strconv.ParseInt(text, 10, 64)
	return n, err == nil
}

// checkInteger accepts an integer between lo and hi, both included.
func checkInteger(name string, lo, hi int64) func(json.RawMessage) error {
	return func(value json.RawMessage) error {
		n, ok := parseInteger(value)
		if !ok || n < lo || n > hi {
			if lo == math.MinInt64 && hi == math.MaxInt64 {
				return fmt.Errorf("%s must be an integer", name)
			}
			if hi == math.MaxInt64 {
				return fmt.Errorf("%s must be an integer of at least %d", name, lo)
			}
			return fmt.Errorf("%s must be an integer between %d and %d", name, lo, hi)
		}
		return nil
	}
}

// checkIntegerOrNull accepts any integer, or null.
func checkIntegerOrNull(name string) func(json.RawMessage) error {
	return func(value json.RawMessage) error {
		if isJSONNull(value) {
			return nil
		}
		if _, ok := parseInteger(value); !ok {
			return fmt.Errorf("%s must be an integer or null", name)
		}
		return nil
	}
}

// readText reads a JSON string of at most 255 characters without control
// characters.
func readText(name string, value json.RawMessage) (string, error) {
	var text string
	if jsonKind(value) != '"' || json.Unmarshal(value, &text) != nil {
		return "", fmt.Errorf("%s must be a string", name)
	}
	if len([]rune(text)) > 255 {
		return "", fmt.Errorf("%s must have at most 255 characters", name)
	}
	for _, r := range text {
		if unicode.IsControl(r) {
			return "", fmt.Errorf("%s must not contain control characters", name)
		}
	}
	return text, nil
}

// checkText accepts a string of free text, the empty string included.
func checkText(name string) func(json.RawMessage) error {
	return func(value json.RawMessage) error {
		_, err := readText(name, value)
		return err
	}
}

// checkOneOf accepts one of the given strings.
func checkOneOf(name string, allowed ...string) func(json.RawMessage) error {
	return func(value json.RawMessage) error {
		var s string
		if jsonKind(value) == '"' && json.Unmarshal(value, &s) == nil {
			for _, a := range allowed {
				if s == a {
					return nil
				}
			}
		}
		return fmt.Errorf("%s must be one of %s", name, strings.Join(allowed, ", "))
	}
}

// checkMatch accepts a string matching the given shape.
func checkMatch(name string, shape *regexp.Regexp, form string) func(json.RawMessage) error {
	return func(value json.RawMessage) error {
		var s string
		if jsonKind(value) != '"' || json.Unmarshal(value, &s) != nil || !shape.MatchString(s) {
			return fmt.Errorf("%s must have the form %s", name, form)
		}
		return nil
	}
}

// checkTextMode accepts only the text mode: this server does not create a
// helper meant to hold a secret.
func checkTextMode(value json.RawMessage) error {
	var s string
	if jsonKind(value) == '"' && json.Unmarshal(value, &s) == nil {
		switch s {
		case "text":
			return nil
		case "password":
			return errors.New(`mode "password" is not offered: the helper would hold a secret`)
		}
	}
	return errors.New("mode must be text")
}

// checkOptions accepts between 1 and 100 distinct strings, each with at
// least one character that is not a space.
func checkOptions(value json.RawMessage) error {
	var raw []json.RawMessage
	if jsonKind(value) != '[' || json.Unmarshal(value, &raw) != nil {
		return errors.New("options must be an array of strings")
	}
	if len(raw) < 1 || len(raw) > 100 {
		return errors.New("options must have between 1 and 100 entries")
	}
	seen := make(map[string]bool, len(raw))
	for _, r := range raw {
		option, err := readText("each entry of options", r)
		if err != nil {
			return err
		}
		if strings.TrimSpace(option) == "" {
			return errors.New("options must not contain an empty entry")
		}
		if seen[option] {
			return fmt.Errorf("options must not contain %q twice", option)
		}
		seen[option] = true
	}
	return nil
}

var (
	deviceClassShape = regexp.MustCompile(`^[a-z0-9_]{1,64}$`)
	durationShape    = regexp.MustCompile(`^\d{1,4}:[0-5]\d:[0-5]\d$`)
)

// inputNumber has the fields of
// homeassistant/components/input_number/__init__.py:103-118 (Core
// 3f8160ce7ff).
var inputNumber = helperDomain{
	domain: "input_number", noun: phrase.Noun{English: "number helper", Article: "a", German: "Zahlen-Helfer", Gender: phrase.Masculine},
	fields: []helperField{
		nameField,
		{
			name: "min", check: checkNumber("min"), required: true,
			schema: `{"type": "number", "description": "The smallest value."}`,
		},
		{
			name: "max", check: checkNumber("max"), required: true,
			schema: `{"type": "number", "description": "The largest value."}`,
		},
		{
			name: "initial", check: checkNumber("initial"),
			schema: `{"type": "number", "description": "The value the helper has when Home Assistant starts."}`,
		},
		{
			name: "step", check: checkPositiveNumber("step"),
			schema: `{"type": "number", "exclusiveMinimum": 0, "description": "The step between two values."}`,
		},
		iconField,
		{
			name: "unit_of_measurement", check: checkText("unit_of_measurement"),
			schema: `{"type": "string", "maxLength": 255, "description": "The unit of the value."}`,
		},
		{
			name: "device_class", check: checkMatch("device_class", deviceClassShape, "of up to 64 characters a-z, 0-9 and _"),
			schema: `{"type": "string", "pattern": "^[a-z0-9_]{1,64}$", "description": "The kind of quantity the value is."}`,
		},
		{
			name: "mode", check: checkOneOf("mode", "box", "slider"),
			schema: `{"type": "string", "enum": ["box", "slider"], "description": "How the value is entered."}`,
		},
	},
}

// inputText has the fields of
// homeassistant/components/input_text/__init__.py:52-67 (Core 3f8160ce7ff).
var inputText = helperDomain{
	domain: "input_text", noun: phrase.Noun{English: "text helper", Article: "a", German: "Text-Helfer", Gender: phrase.Masculine},
	// In the password mode the text, and with it the initial text, is
	// meant to be a secret.
	secret: func(fields map[string]json.RawMessage) bool {
		var mode string
		return json.Unmarshal(fields["mode"], &mode) != nil || mode != "text"
	},
	fields: []helperField{
		nameField,
		{
			name: "min", check: checkInteger("min", 0, 255),
			schema: `{"type": "integer", "minimum": 0, "maximum": 255, "description": "The smallest length of the text."}`,
		},
		{
			name: "max", check: checkInteger("max", 1, 255),
			schema: `{"type": "integer", "minimum": 1, "maximum": 255, "description": "The largest length of the text."}`,
		},
		{
			name: "initial", check: checkText("initial"),
			schema: `{"type": "string", "maxLength": 255, "description": "The text the helper has when Home Assistant starts."}`,
		},
		iconField,
		{
			name: "unit_of_measurement", check: checkText("unit_of_measurement"),
			schema: `{"type": "string", "maxLength": 255, "description": "The unit of the text."}`,
		},
		{
			name: "pattern", check: checkText("pattern"),
			schema: `{"type": "string", "maxLength": 255, "description": "A regular expression the text must match."}`,
		},
		{
			name: "mode", check: checkTextMode,
			schema: `{"type": "string", "enum": ["text"], "description": "How the text is entered."}`,
		},
	},
}

// inputSelect has the fields of
// homeassistant/components/input_select/__init__.py:74-81 (Core
// 3f8160ce7ff).
var inputSelect = helperDomain{
	domain: "input_select", noun: phrase.Noun{English: "dropdown helper", Article: "a", German: "Auswahl-Helfer", Gender: phrase.Masculine},
	fields: []helperField{
		nameField,
		{
			name: "options", check: checkOptions, required: true,
			schema: `{"type": "array", "minItems": 1, "maxItems": 100, "uniqueItems": true, "items": {"type": "string", "minLength": 1, "maxLength": 255}, "description": "The options to choose from."}`,
		},
		{
			name: "initial", check: checkText("initial"),
			schema: `{"type": "string", "maxLength": 255, "description": "The option chosen when Home Assistant starts."}`,
		},
		iconField,
	},
}

// inputDatetime has the fields of
// homeassistant/components/input_datetime/__init__.py:34-40 (Core
// 3f8160ce7ff).
var inputDatetime = helperDomain{
	domain: "input_datetime", noun: phrase.Noun{English: "date and time helper", Article: "a", German: "Datum-und-Uhrzeit-Helfer", Gender: phrase.Masculine},
	fields: []helperField{
		nameField,
		{
			name: "has_date", check: checkBool("has_date"),
			schema: `{"type": "boolean", "description": "Whether the helper holds a date."}`,
		},
		{
			name: "has_time", check: checkBool("has_time"),
			schema: `{"type": "boolean", "description": "Whether the helper holds a time."}`,
		},
		iconField,
		{
			name: "initial", check: checkText("initial"),
			schema: `{"type": "string", "maxLength": 255, "description": "The date or time the helper has when Home Assistant starts."}`,
		},
	},
}

// inputButton has the fields of
// homeassistant/components/input_button/__init__.py:28-31 (Core
// 3f8160ce7ff).
var inputButton = helperDomain{
	domain: "input_button", noun: phrase.Noun{English: "button helper", Article: "a", German: "Taster-Helfer", Gender: phrase.Masculine},
	fields: []helperField{nameField, iconField},
}

// counterHelper has the fields of
// homeassistant/components/counter/__init__.py:48-60 (Core 3f8160ce7ff).
var counterHelper = helperDomain{
	domain: "counter", noun: phrase.Noun{English: "counter", Article: "a", German: "Zähler", Gender: phrase.Masculine},
	fields: []helperField{
		nameField, iconField,
		{
			name: "initial", check: checkInteger("initial", math.MinInt64, math.MaxInt64),
			schema: `{"type": "integer", "description": "The value the counter is reset to."}`,
		},
		{
			name: "maximum", check: checkIntegerOrNull("maximum"),
			schema: `{"type": ["integer", "null"], "description": "The largest value, or null for none."}`,
		},
		{
			name: "minimum", check: checkIntegerOrNull("minimum"),
			schema: `{"type": ["integer", "null"], "description": "The smallest value, or null for none."}`,
		},
		{
			name: "restore", check: checkBool("restore"),
			schema: `{"type": "boolean", "description": "Whether the last value is restored when Home Assistant starts."}`,
		},
		{
			name: "step", check: checkInteger("step", 1, math.MaxInt64),
			schema: `{"type": "integer", "minimum": 1, "description": "The amount one increment or decrement changes the value by."}`,
		},
	},
}

// timerHelper has the fields of homeassistant/components/timer/__init__.py:41-46
// (Core 3f8160ce7ff); a duration is stored in the form hours:minutes:seconds
// (homeassistant/components/timer/entity.py:36-40, Core 3f8160ce7ff).
var timerHelper = helperDomain{
	domain: "timer", noun: phrase.Noun{English: "timer", Article: "a", German: "Timer", Gender: phrase.Masculine},
	fields: []helperField{
		nameField, iconField,
		{
			name: "duration", check: checkMatch("duration", durationShape, "hours:minutes:seconds, such as 0:05:00"),
			schema: `{"type": "string", "pattern": "^\\d{1,4}:[0-5]\\d:[0-5]\\d$", "description": "The time the timer runs, as hours:minutes:seconds."}`,
		},
		{
			name: "restore", check: checkBool("restore"),
			schema: `{"type": "boolean", "description": "Whether a running timer is restored when Home Assistant starts."}`,
		},
	},
}

// helperDomains are the helper domains the catalogue declares tools for.
func helperDomains() []helperDomain {
	return []helperDomain{inputBoolean, inputButton, inputNumber, inputText, inputSelect, inputDatetime, counterHelper, timerHelper}
}

// HelperDomains returns the domains whose entities the helper tools
// change, the class configure:helper: a page that shows what that class
// would meet shows it for these entities only.
func HelperDomains() []string {
	domains := helperDomains()
	out := make([]string, len(domains))
	for i, d := range domains {
		out[i] = d.domain
	}
	return out
}

// helperTools returns the tools for every declared helper domain.
func helperTools() []Tool {
	domains := helperDomains()
	tools := make([]Tool, 0, 4*len(domains))
	for _, d := range domains {
		tools = append(tools, d.list(), d.create(), d.update(), d.remove())
	}
	return tools
}

// properties renders the fields as JSON Schema properties.
func (d helperDomain) properties() string {
	parts := make([]string, 0, len(d.fields))
	for _, f := range d.fields {
		parts = append(parts, fmt.Sprintf("    %q: %s", f.name, f.schema))
	}
	return strings.Join(parts, ",\n")
}

func (d helperDomain) entitySchema() string {
	return fmt.Sprintf(`"entity_id": {"type": "string", "pattern": "^%s\\.[a-z0-9_]{1,128}$", "description": "The helper's entity, for example %s.example."}`,
		d.domain, d.domain)
}

// state reads the fields a client gave into the state a write would leave:
// the declared fields, each checked, and nothing else. skip names keys that
// are not fields of the helper.
func (d helperDomain) state(given map[string]json.RawMessage, skip string) (map[string]json.RawMessage, error) {
	state := map[string]json.RawMessage{}
	for key, value := range given {
		if key == skip {
			continue
		}
		known := false
		for _, f := range d.fields {
			if f.name != key {
				continue
			}
			known = true
			if err := f.check(value); err != nil {
				return nil, err
			}
			state[key] = value
		}
		if !known {
			return nil, unknownField(key)
		}
	}
	for _, f := range d.fields {
		if _, ok := state[f.name]; f.required && !ok {
			return nil, fmt.Errorf("%s is required", f.name)
		}
	}
	return state, nil
}

// entity checks the entity id a client gave.
func (d helperDomain) entity(given map[string]json.RawMessage) (string, error) {
	var id string
	if err := json.Unmarshal(given["entity_id"], &id); err != nil || !entityIDShape.MatchString(id) || !strings.HasPrefix(id, d.domain+".") {
		return "", fmt.Errorf("entity_id must be an entity of the domain %s, such as %s.example", d.domain, d.domain)
	}
	return id, nil
}

// named is the subject an update or a deletion names: the helper's entity,
// with the check its plan applies.
func (d helperDomain) named(args json.RawMessage) ([]string, error) {
	given, err := decodeFields(args)
	if err != nil {
		return nil, err
	}
	entity, err := d.entity(given)
	if err != nil {
		return nil, err
	}
	return []string{entity}, nil
}

// helperItem is a helper as Home Assistant stores it.
type helperItem struct {
	id     string
	fields map[string]json.RawMessage
	// entry is the id of the registry entry of the helper's entity, where
	// the helper was found by it.
	entry string
}

// identity is what tells the helper from another one that has its entity id
// later: its registry entry's id and its own. Empty where Home Assistant
// gave no entry id.
func (it *helperItem) identity() string {
	if it.entry == "" {
		return ""
	}
	return it.entry + "/" + it.id
}

// items reads the domain's helpers.
func (d helperDomain) items(ctx context.Context, core Core) ([]helperItem, error) {
	var raw []map[string]json.RawMessage
	if err := core.Call(ctx, d.domain+"/list", nil, &raw); err != nil {
		return nil, fmt.Errorf("%s/list: %w", d.domain, err)
	}
	items := make([]helperItem, 0, len(raw))
	for _, fields := range raw {
		var id string
		if err := json.Unmarshal(fields["id"], &id); err != nil || id == "" {
			return nil, fmt.Errorf("%s/list: an item has no id", d.domain)
		}
		delete(fields, "id")
		items = append(items, helperItem{id: id, fields: fields})
	}
	return items, nil
}

// find returns the helper an entity stands for, and the entity's name.
func (d helperDomain) find(ctx context.Context, core Core, entity string) (item helperItem, name string, err error) {
	var reg struct {
		ID           string  `json:"id"`
		Platform     string  `json:"platform"`
		UniqueID     string  `json:"unique_id"`
		Name         *string `json:"name"`
		OriginalName *string `json:"original_name"`
	}
	if err := core.Call(ctx, "config/entity_registry/get", map[string]string{"entity_id": entity}, &reg); err != nil {
		return helperItem{}, "", fmt.Errorf("config/entity_registry/get: %w", err)
	}
	if reg.Platform != d.domain || reg.UniqueID == "" {
		return helperItem{}, "", fmt.Errorf("%s is not a %s created in Home Assistant's user interface", entity, d.noun.English)
	}
	items, err := d.items(ctx, core)
	if err != nil {
		return helperItem{}, "", err
	}
	switch {
	case reg.Name != nil && *reg.Name != "":
		name = *reg.Name
	case reg.OriginalName != nil:
		name = *reg.OriginalName
	}
	for _, it := range items {
		if it.id != reg.UniqueID {
			continue
		}
		if d.withheld(it.fields) {
			return helperItem{}, "", fmt.Errorf("%s holds a secret and is not changed through this server", entity)
		}
		it.entry = reg.ID
		return it, name, nil
	}
	return helperItem{}, "", gone("%s has no stored configuration", entity)
}

// entityOf returns the entity that stands for the item with the given id.
// Home Assistant registers it when the item is created; the registry is
// asked a few times, in case that has not happened yet.
func (d helperDomain) entityOf(ctx context.Context, core Core, id string) (string, error) {
	for attempt := 0; ; attempt++ {
		var entries []struct {
			EntityID string `json:"entity_id"`
			Platform string `json:"platform"`
			UniqueID string `json:"unique_id"`
		}
		if err := core.Call(ctx, "config/entity_registry/list", nil, &entries); err != nil {
			return "", fmt.Errorf("config/entity_registry/list: %w", err)
		}
		for i := range entries {
			if entries[i].Platform == d.domain && entries[i].UniqueID == id {
				return entries[i].EntityID, nil
			}
		}
		if attempt == 4 {
			return "", fmt.Errorf("the new %s has no entity yet", d.noun.English)
		}
		select {
		case <-ctx.Done():
			return "", fmt.Errorf("look for the new entity: %w", ctx.Err())
		case <-time.After(200 * time.Millisecond):
		}
	}
}

func decodeFields(args json.RawMessage) (map[string]json.RawMessage, error) {
	given := map[string]json.RawMessage{}
	if err := decodeArgs(args, &given); err != nil {
		return nil, err
	}
	return given, nil
}

func (d helperDomain) list() Tool {
	return Tool{
		Name:  d.domain + "_list",
		Title: "List " + d.noun.English + "s",
		Description: fmt.Sprintf("Returns the %ss created in Home Assistant's user interface, each with its entity and "+
			"its stored configuration.", d.noun.English),
		Tier:  R0,
		Class: rules.Read, Subjects: Subjects{Source: SourceListed, Of: rules.TargetEntity},
		// A helper whose entity is not registered is listed with an empty
		// entity_id.
		Result:      Shape{Items: "helpers", ID: "entity_id", NoID: true, Registered: true},
		Endpoints:   []Endpoint{Command(d.domain + "/list"), Command("config/entity_registry/list")},
		InputSchema: json.RawMessage("{\n  \"type\": \"object\",\n  \"properties\": {},\n  \"additionalProperties\": false\n}"),
		Handler: func(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
			if given, err := decodeFields(args); err != nil || len(given) != 0 {
				return nil, errors.New("invalid arguments: this tool takes none")
			}
			items, err := d.items(ctx, core)
			if err != nil {
				return nil, err
			}
			var entries []struct {
				EntityID string `json:"entity_id"`
				Platform string `json:"platform"`
				UniqueID string `json:"unique_id"`
			}
			if err := core.Call(ctx, "config/entity_registry/list", nil, &entries); err != nil {
				return nil, fmt.Errorf("config/entity_registry/list: %w", err)
			}
			entityOf := map[string]string{}
			for i := range entries {
				if entries[i].Platform == d.domain {
					entityOf[entries[i].UniqueID] = entries[i].EntityID
				}
			}
			type helper struct {
				EntityID      string                     `json:"entity_id"`
				Configuration map[string]json.RawMessage `json:"configuration,omitempty"`
				// Withheld says why there is no configuration.
				Withheld string `json:"withheld,omitempty"`
			}
			out := make([]helper, 0, len(items))
			for _, it := range items {
				if d.withheld(it.fields) {
					out = append(out, helper{EntityID: entityOf[it.id], Withheld: "the helper holds a secret"})
					continue
				}
				out = append(out, helper{EntityID: entityOf[it.id], Configuration: it.fields})
			}
			encoded, err := json.Marshal(struct {
				Helpers []helper `json:"helpers"`
			}{out})
			if err != nil {
				return nil, fmt.Errorf("encode result: %w", err)
			}
			return encoded, nil
		},
	}
}

const changeNote = " The call waits for the owner's approval: it runs once the owner approves while the call is open; otherwise it returns without having run, and runs when it is " +
	"repeated with the same arguments after the approval. The owner is shown the present configuration beside the " +
	"requested one."

func (d helperDomain) create() Tool {
	return Tool{
		Name:        d.domain + "_create",
		Title:       "Create a " + d.noun.English,
		Description: fmt.Sprintf("Creates a %s. ha-airlock releases what it created for later changes.", d.noun.English) + changeNote,
		Tier:        R2,
		InSession:   true,
		Class:       rules.Configure(string(KindHelper)), Subjects: Subjects{Source: SourceCreated, Creates: d.domain},
		Kind: KindHelper,
		Endpoints: []Endpoint{
			Command(d.domain + "/create"), Command("config/entity_registry/list"),
			Command("config/entity_registry/get"), Command(d.domain + "/list"), Command("search/related"),
			Command(d.domain + "/delete").UndoOnly(),
		},
		InputSchema: json.RawMessage(fmt.Sprintf("{\n  \"type\": \"object\",\n  \"properties\": {\n%s\n  },\n"+
			"  \"required\": [%s],\n  \"additionalProperties\": false\n}", d.properties(), d.required())),
		Plan: func(ctx context.Context, core Core, args json.RawMessage) (Change, error) {
			given, err := decodeFields(args)
			if err != nil {
				return Change{}, err
			}
			state, err := d.state(given, "")
			if err != nil {
				return Change{}, err
			}
			change, err := d.planCreate(state)
			if err != nil {
				return Change{}, err
			}
			entity, err := d.expected(ctx, core, state)
			if err != nil {
				return Change{}, err
			}
			if entity == "" {
				change.Note = phrase.HelperIDUnknown
				return change, nil
			}
			change.Sentence.Object = entity
			// An automation can name an entity that is not there, and acts
			// on the new helper from the moment it is.
			change.Referrers, err = referrersOf(ctx, core, entity)
			return change, err
		},
		// What was created is taken back by deleting it; a creation whose
		// entity never appeared, by the id it is on record under.
		Revert: func(ctx context.Context, core Core, rec Recorded) (Change, error) {
			if rec.Object == "" && rec.Key != "" {
				return d.planDeleteID(ctx, core, rec.Key)
			}
			return d.planDelete(ctx, core, rec.Object)
		},
	}
}

// recorded reads a state the journal holds into the fields of a helper,
// through the same checks a client's fields pass.
func (d helperDomain) recorded(state json.RawMessage) (map[string]json.RawMessage, error) {
	given := map[string]json.RawMessage{}
	if err := json.Unmarshal(state, &given); err != nil {
		return nil, fmt.Errorf("the recorded state is not an object: %w", err)
	}
	return d.state(given, "")
}

// planUpdate plans replacing the stored configuration of the helper an
// entity stands for by the given state.
func (d helperDomain) planUpdate(ctx context.Context, core Core, entity string, state map[string]json.RawMessage) (Change, error) {
	item, name, err := d.find(ctx, core, entity)
	if err != nil {
		return Change{}, err
	}
	before, err := json.Marshal(item.fields)
	if err != nil {
		return Change{}, fmt.Errorf("encode the present state: %w", err)
	}
	after, err := json.Marshal(state)
	if err != nil {
		return Change{}, fmt.Errorf("encode the requested state: %w", err)
	}
	return Change{
		Sentence: phrase.Sentence{Form: phrase.Change, Noun: d.noun, Object: entity},
		Object:   entity, Name: name, Identity: item.identity(), Before: before, After: after, Left: d.left,
		Apply: func(ctx context.Context, core Core) (string, json.RawMessage, error) {
			if err := d.unchanged(ctx, core, entity, &item, before); err != nil {
				return "", nil, err
			}
			message := map[string]json.RawMessage{}
			for key, value := range state {
				message[key] = value
			}
			id, err := json.Marshal(item.id)
			if err != nil {
				return "", nil, fmt.Errorf("encode the helper's id: %w", err)
			}
			message[d.domain+"_id"] = id
			if err := core.Call(ctx, d.domain+"/update", message, nil); err != nil {
				return "", nil, fmt.Errorf("%s/update: %w", d.domain, err)
			}
			return entity, json.RawMessage(fmt.Sprintf(`{"changed":%q}`, entity)), nil
		},
	}, nil
}

// unchanged refuses a write over a helper that is no longer what the plan
// read, or whose entity stands for another one.
func (d helperDomain) unchanged(ctx context.Context, core Core, entity string, was *helperItem, planned json.RawMessage) error {
	return unchangedSince(ctx, core, entity, planned, func(ctx context.Context, core Core) (json.RawMessage, error) {
		item, _, err := d.find(ctx, core, entity)
		if err != nil {
			return nil, err
		}
		if item.id != was.id || item.entry != was.entry {
			return nil, fmt.Errorf("%s stands for another %s since it was read", entity, d.noun.English)
		}
		return json.Marshal(item.fields)
	})
}

// left reads the stored configuration of the helper an entity stands for,
// as a change's state after the write.
func (d helperDomain) left(ctx context.Context, core Core, entity string) (json.RawMessage, error) {
	item, _, err := d.find(ctx, core, entity)
	if err != nil {
		return nil, err
	}
	held, err := json.Marshal(item.fields)
	if err != nil {
		return nil, fmt.Errorf("encode the state after the change: %w", err)
	}
	return held, nil
}

// planDelete plans deleting the helper an entity stands for.
func (d helperDomain) planDelete(ctx context.Context, core Core, entity string) (Change, error) {
	item, name, err := d.find(ctx, core, entity)
	if err != nil {
		return Change{}, err
	}
	before, err := json.Marshal(item.fields)
	if err != nil {
		return Change{}, fmt.Errorf("encode the present state: %w", err)
	}
	return Change{
		Sentence: phrase.Sentence{Form: phrase.Delete, Noun: d.noun, Object: entity},
		Object:   entity, Name: name, Before: before,
		Apply: func(ctx context.Context, core Core) (string, json.RawMessage, error) {
			if err := d.unchanged(ctx, core, entity, &item, before); err != nil {
				return "", nil, err
			}
			if err := core.Call(ctx, d.domain+"/delete", map[string]string{d.domain + "_id": item.id}, nil); err != nil {
				return "", nil, fmt.Errorf("%s/delete: %w", d.domain, err)
			}
			return entity, json.RawMessage(fmt.Sprintf(`{"deleted":%q}`, entity)), nil
		},
	}, nil
}

// planCreate plans creating a helper with the given state.
func (d helperDomain) planCreate(state map[string]json.RawMessage) (Change, error) {
	after, err := json.Marshal(state)
	if err != nil {
		return Change{}, fmt.Errorf("encode the requested state: %w", err)
	}
	// made is the id Home Assistant filed the helper under, once Apply has
	// created it: the slug of its name, which the client chooses, so it may
	// be a deleted helper's (helpers/collection.py:96-106 @cb180946f06).
	// Apply sets it before Left and Restored read it; the gate calls the
	// three in turn.
	var made string
	return Change{
		Sentence: phrase.Sentence{Form: phrase.Create, Noun: d.noun},
		After:    after,
		Left: func(ctx context.Context, core Core, object string) (json.RawMessage, error) {
			if object == "" && made != "" {
				return d.leftByID(ctx, core, made)
			}
			return d.left(ctx, core, object)
		},
		// A fresh entry's entity id is taken to be <domain>.<id>. The
		// entity's unique id is the item's id, the slug of the name
		// (components/input_boolean/entity.py:26, helpers/collection.py:
		// 96-106 @cb180946f06); a stored helper's entity id Core makes
		// from its name (entity.py:30-34), which is inferred to give the
		// same slug, not measured. Where it does not, a fresh creation is
		// taken back: that fails closed.
		Restored: restoredReader(d.domain, d.domain, func() string { return made }, func() string {
			if made == "" {
				return ""
			}
			return d.domain + "." + made
		}),
		Apply: func(ctx context.Context, core Core) (string, json.RawMessage, error) {
			// The ids held before the create tell the helper it adds
			// from one that was there, should its answer be lost.
			held, err := d.items(ctx, core)
			if err != nil {
				return "", nil, err
			}
			var created struct {
				ID string `json:"id"`
			}
			if err := core.Call(ctx, d.domain+"/create", state, &created); err != nil {
				return "", nil, d.unanswered(ctx, core, state, held, &made, fmt.Errorf("%s/create: %w", d.domain, err))
			}
			made = created.ID
			entity, err := d.entityOf(ctx, core, created.ID)
			if err != nil {
				// Created, the helper is on record under its id and can be
				// undone, whether or not its entity appears.
				return "", nil, &Unconfirmed{Err: err, Key: created.ID}
			}
			return entity, json.RawMessage(fmt.Sprintf(`{"created":%q}`, entity)), nil
		},
	}, nil
}

// unansweredWait bounds the look for the helper a create whose answer was
// lost added: the call's own context may be what ended it.
const unansweredWait = 10 * time.Second

// unanswered is the error of a create that got no answer, or an error. The
// helper may be stored all the same: Core stores the item before it adds
// its entity, and the answer comes last (helpers/collection.py:309-324,
// :668-677 @cb180946f06); an error raised while the entity is added is
// answered as one after the store (:164-176, :684-685). A create that was
// never sent stored nothing, and err stands. Otherwise the one helper the
// list holds now, under an id not held before, whose stored fields are
// every field asked for, is the one the create added: it is kept made and
// unconfirmed under that id, which made takes for the read-back and the
// state after. Where the list holds no new helper, nothing was stored:
// NotWritten. Where it cannot be read, or the new helpers are not exactly
// one that matches, the create may have been made under an id that cannot
// be told, and claiming another's helper would let an undo delete it:
// unconfirmed, without a key. A field Core stores in another form than it
// was asked for, such as a timer's duration given as 00:05:00 and stored
// as 0:05:00 (components/timer/__init__.py:143-148 @cb180946f06), does
// not match, and so ends there too.
func (d helperDomain) unanswered(ctx context.Context, core Core, state map[string]json.RawMessage, held []helperItem, made *string,
	err error,
) error {
	if errors.Is(err, hacore.ErrNotSent) {
		return err
	}
	lookCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), unansweredWait)
	defer cancel()
	items, lookErr := d.items(lookCtx, core)
	if lookErr != nil {
		return &Unconfirmed{Err: fmt.Errorf("%w; the %s list could not be read for it: %w", err, d.noun.English, lookErr)}
	}
	before := make(map[string]bool, len(held))
	for _, it := range held {
		before[it.id] = true
	}
	added, matched := 0, ""
	for _, it := range items {
		if before[it.id] {
			continue
		}
		added++
		if !holdsAll(it.fields, state) {
			continue
		}
		if matched != "" {
			return &Unconfirmed{Err: fmt.Errorf("%w; more than one new %s is what was asked for", err, d.noun.English)}
		}
		matched = it.id
	}
	switch {
	case added == 0:
		return &NotWritten{Err: err}
	case matched == "":
		return &Unconfirmed{Err: fmt.Errorf("%w; a new %s is stored, none as asked for", err, d.noun.English)}
	}
	*made = matched
	return &Unconfirmed{Err: fmt.Errorf("%w; stored as %s", err, matched), Key: matched}
}

// holdsAll says the stored fields hold every field asked for, with the
// same value once decoded.
func holdsAll(stored, asked map[string]json.RawMessage) bool {
	for k, want := range asked {
		have, ok := stored[k]
		if !ok {
			return false
		}
		// Wire-decoded JSON, compared by value.
		var a, b any
		if json.Unmarshal(want, &a) != nil || json.Unmarshal(have, &b) != nil || !reflect.DeepEqual(a, b) {
			return false
		}
	}
	return true
}

// leftByID reads the stored configuration of the helper with the id, as a
// change's state after a creation whose entity has not appeared.
func (d helperDomain) leftByID(ctx context.Context, core Core, id string) (json.RawMessage, error) {
	items, err := d.items(ctx, core)
	if err != nil {
		return nil, err
	}
	for _, it := range items {
		if it.id == id {
			held, err := json.Marshal(it.fields)
			if err != nil {
				return nil, fmt.Errorf("encode the state after the change: %w", err)
			}
			return held, nil
		}
	}
	return nil, gone("the %s %s is no longer stored", d.noun.English, id)
}

// planDeleteID plans deleting the helper with the id, which no entity was
// known to stand for when it was created.
func (d helperDomain) planDeleteID(ctx context.Context, core Core, id string) (Change, error) {
	before, err := d.leftByID(ctx, core, id)
	if err != nil {
		return Change{}, err
	}
	return Change{
		Sentence: phrase.Sentence{Form: phrase.Delete, Noun: d.noun, Object: d.domain + "." + id},
		Key:      id, Before: before,
		Apply: func(ctx context.Context, core Core) (string, json.RawMessage, error) {
			if err := unchangedSince(ctx, core, "the "+d.noun.English+" "+id, before, func(ctx context.Context, core Core) (json.RawMessage, error) {
				return d.leftByID(ctx, core, id)
			}); err != nil {
				return "", nil, err
			}
			if err := core.Call(ctx, d.domain+"/delete", map[string]string{d.domain + "_id": id}, nil); err != nil {
				return "", nil, fmt.Errorf("%s/delete: %w", d.domain, err)
			}
			return "", json.RawMessage(fmt.Sprintf(`{"deleted":%q}`, id)), nil
		},
	}, nil
}

func (d helperDomain) update() Tool {
	return Tool{
		Name:  d.domain + "_update",
		Title: "Change a " + d.noun.English,
		Description: fmt.Sprintf("Replaces the stored configuration of one %s: every field that is left out is removed, or "+
			"set to Home Assistant's default where it has one. "+
			"The owner's rules decide which helpers may be changed.", d.noun.English) + changeNote,
		Tier:      R2,
		InSession: true,
		Class:     rules.Configure(string(KindHelper)), Subjects: Subjects{Source: SourceNamed, Of: rules.TargetEntity, Named: d.named},
		Kind: KindHelper,
		Endpoints: []Endpoint{
			Command("config/entity_registry/get"), Command(d.domain + "/list"), Command("search/related"), Command(d.domain + "/update"),
		},
		InputSchema: json.RawMessage(fmt.Sprintf("{\n  \"type\": \"object\",\n  \"properties\": {\n    %s,\n%s\n  },\n"+
			"  \"required\": [%s],\n  \"additionalProperties\": false\n}", d.entitySchema(), d.properties(), d.required("entity_id"))),
		Plan: func(ctx context.Context, core Core, args json.RawMessage) (Change, error) {
			given, err := decodeFields(args)
			if err != nil {
				return Change{}, err
			}
			entity, err := d.entity(given)
			if err != nil {
				return Change{}, err
			}
			state, err := d.state(given, "entity_id")
			if err != nil {
				return Change{}, err
			}
			change, err := d.planUpdate(ctx, core, entity, state)
			if err != nil {
				return Change{}, err
			}
			if d.movesValue(change.Before, state) {
				change.Note = phrase.HelperValueMoves
			}
			change.Referrers, err = referrersOf(ctx, core, entity)
			return change, err
		},
		// A change is taken back by writing the recorded state again.
		Revert: func(ctx context.Context, core Core, rec Recorded) (Change, error) {
			state, err := d.recorded(rec.Before)
			if err != nil {
				return Change{}, err
			}
			change, err := d.planUpdate(ctx, core, rec.Object, state)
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

func (d helperDomain) remove() Tool {
	return Tool{
		Name:  d.domain + "_delete",
		Title: "Delete a " + d.noun.English,
		Description: fmt.Sprintf("Deletes one %s and its entity. The owner's rules decide which helpers may be changed.", d.noun.English) +
			changeNote,
		Tier:      R2,
		InSession: true,
		Class:     rules.Configure(string(KindHelper)), Subjects: Subjects{Source: SourceNamed, Of: rules.TargetEntity, Named: d.named},
		Kind: KindHelper,
		Endpoints: []Endpoint{
			Command("config/entity_registry/get"), Command(d.domain + "/list"), Command("search/related"), Command(d.domain + "/delete"),
			Command(d.domain + "/create").UndoOnly(), Command(d.domain + "/update").UndoOnly(),
			Command("config/entity_registry/list").UndoOnly(),
		},
		InputSchema: json.RawMessage(fmt.Sprintf("{\n  \"type\": \"object\",\n  \"properties\": {\n    %s\n  },\n"+
			"  \"required\": [\"entity_id\"],\n  \"additionalProperties\": false\n}", d.entitySchema())),
		Plan: func(ctx context.Context, core Core, args json.RawMessage) (Change, error) {
			given, err := decodeFields(args)
			if err != nil {
				return Change{}, err
			}
			entity, err := d.entity(given)
			if err != nil {
				return Change{}, err
			}
			if len(given) != 1 {
				return Change{}, errors.New("invalid arguments: only entity_id is taken")
			}
			change, err := d.planDelete(ctx, core, entity)
			if err != nil {
				return Change{}, err
			}
			if change.Attached, err = d.attached(ctx, core, entity); err != nil {
				return Change{}, err
			}
			change.Referrers, err = referrersOf(ctx, core, entity)
			return change, err
		},
		// A deletion is taken back by creating the helper again, under the
		// entity id it had or not at all.
		Revert: func(ctx context.Context, core Core, rec Recorded) (Change, error) {
			state, err := d.recorded(rec.Before)
			if err != nil {
				return Change{}, err
			}
			var entries []struct {
				EntityID string `json:"entity_id"`
			}
			if err := core.Call(ctx, "config/entity_registry/list", nil, &entries); err != nil {
				return Change{}, fmt.Errorf("config/entity_registry/list: %w", err)
			}
			for i := range entries {
				if entries[i].EntityID == rec.Object {
					return Change{}, fmt.Errorf("%s exists again", rec.Object)
				}
			}
			if rec.Age >= DeletedEntryKept {
				return Change{}, expired(DeletedEntryKept, d.noun)
			}
			return d.planRecreate(state, rec)
		},
	}
}

// attachedUnique is the key under which a helper's Attached holds the id
// Home Assistant files the helper under, which is its entity's unique id.
const attachedUnique = "unique_id"

// attached reads what Home Assistant keeps beside a helper's entity once it
// is deleted, and the helper's id, under which it gives that back.
func (d helperDomain) attached(ctx context.Context, core Core, entity string) (json.RawMessage, error) {
	entry, err := attachedEntry(ctx, core, entity, append(slices.Clone(attachedKeys), attachedUnique))
	if err != nil {
		return nil, err
	}
	return json.Marshal(entry)
}

// planRecreate plans creating a deleted helper again as rec holds it. Core
// files a new helper under the slug of its name (helpers/collection.py:
// 96-107 @54d338d0c8d) and gives it the deleted entry of that id, with its
// entity id, labels and area (helpers/entity_registry.py:1689-1712
// @cb180946f06). A helper that was renamed has another slug by now, so it
// is created with the recorded id for its name, whose slug is the id
// itself, and given its state after. The rules select by what the entry
// holds: a helper that gets another entity id than the recorded one is
// deleted again.
func (d helperDomain) planRecreate(state map[string]json.RawMessage, rec Recorded) (Change, error) {
	change, err := d.planCreate(state)
	if err != nil {
		return Change{}, err
	}
	change.Apply = func(ctx context.Context, core Core) (string, json.RawMessage, error) {
		result := json.RawMessage(fmt.Sprintf(`{"created":%q}`, rec.Object))
		id := recordedID(rec.Attached)
		if id == "" {
			// Recorded before what Home Assistant keeps was: there is
			// neither an id to create it under nor anything to compare.
			if err := d.createAs(ctx, core, state, rec.Object); err != nil {
				return "", nil, err
			}
			return rec.Object, result, nil
		}
		if err := d.createUnder(ctx, core, state, id, rec.Object); err != nil {
			return "", nil, err
		}
		now, err := d.attached(ctx, core, rec.Object)
		if err != nil {
			return rec.Object, nil, fmt.Errorf("created again, but what Home Assistant gave back could not be read: %w", err)
		}
		if fields := differing(rec.Attached, now); len(fields) > 0 {
			return rec.Object, result, &Differs{Fields: fields}
		}
		return rec.Object, result, nil
	}
	return change, nil
}

// recordedID is the id a deleted helper was filed under, empty where the
// record does not hold it.
func recordedID(attached json.RawMessage) string {
	var fields struct {
		UniqueID string `json:"unique_id"`
	}
	_ = json.Unmarshal(attached, &fields)
	return fields.UniqueID
}

// createAs creates a helper and keeps it only if its entity is entity.
func (d helperDomain) createAs(ctx context.Context, core Core, state map[string]json.RawMessage, entity string) error {
	change, err := d.planCreate(state)
	if err != nil {
		return err
	}
	got, _, err := change.Apply(ctx, core)
	var made *Unconfirmed
	switch {
	case errors.As(err, &made) && made.Key != "":
		return d.deleteAgain(ctx, core, made.Key, fmt.Errorf("%w; the helper was deleted again, and nothing was undone", made.Err))
	case err != nil:
		return err
	case got == entity:
		return nil
	}
	findCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), safetyWait)
	defer cancel()
	item, _, err := d.find(findCtx, core, got)
	if err != nil {
		return fmt.Errorf("created again as %s instead of %s, and its id could not be read to delete it: %w", got, entity, err)
	}
	return d.deleteAgain(ctx, core, item.id, fmt.Errorf(
		"home assistant gives the helper the entity id %s instead of %s; it was deleted again, and nothing was undone", got, entity))
}

// createUnder creates a helper under the id, by way of its name, and then
// writes its state. One that cannot be given its state is deleted again.
func (d helperDomain) createUnder(ctx context.Context, core Core, state map[string]json.RawMessage, id, entity string) error {
	named := maps.Clone(state)
	named["name"], _ = json.Marshal(id)
	if err := d.createAs(ctx, core, named, entity); err != nil {
		return err
	}
	item, _, err := d.find(ctx, core, entity)
	if err != nil {
		return fmt.Errorf("%s was created again under the name %s, and could not be read to give it its own: %w", entity, id, err)
	}
	message := maps.Clone(state)
	message[d.domain+"_id"], _ = json.Marshal(item.id)
	if err := core.Call(ctx, d.domain+"/update", message, nil); err != nil {
		return d.deleteAgain(ctx, core, item.id, fmt.Errorf("%s/update: %w; the helper was deleted again, and nothing was undone", d.domain, err))
	}
	return nil
}

// deleteAgain deletes the helper with the id and returns why, or that it is
// still there. It does not run on the request's time, which may have ended.
func (d helperDomain) deleteAgain(ctx context.Context, core Core, id string, why error) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), safetyWait)
	defer cancel()
	if err := core.Call(ctx, d.domain+"/delete", map[string]string{d.domain + "_id": id}, nil); err != nil {
		return fmt.Errorf("the %s was created again as %s, not as it was, and could not be deleted: %w", d.noun.English, id, err)
	}
	return why
}

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package content

import (
	"bytes"
	"cmp"
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Every Core line cited in this file without a commit is at cb180946f06;
// a line read later carries its own (@7cabde12812). cv. is
// homeassistant/helpers/config_validation.py.

// scriptKeys are the keys of a script's configuration the check reads
// (components/script/config.py:86-107; mode, max and max_exceeded from
// helpers/script.py:306-326). variables, fields, trace and use_blueprint
// are Core's too, and refused (refusedScriptKeys).
var scriptKeys = []string{"alias", "icon", "description", "mode", "max", "max_exceeded", "sequence"}

// refusedScriptKeys are keys Core takes at the top of a script that the
// check refuses, with the reason.
var refusedScriptKeys = map[string]string{
	"use_blueprint": "a blueprint's inputs are substituted when Core validates the script, so the text approved is not what runs",
	"variables":     "variables feed templates only, and templates are not accepted",
	"fields":        "fields feed templates only, and templates are not accepted",
	"trace":         "the check does not read a script's trace settings",
}

// scriptModes are Core's modes (helpers/script.py:124-133).
var scriptModes = []string{"parallel", "queued", "restart", "single"}

// maxExceeded are the values of max_exceeded, upper case as Core makes
// them (helpers/script.py:323; components/logger/const.py:19-28).
var maxExceeded = []string{"CRITICAL", "FATAL", "ERROR", "WARNING", "WARN", "INFO", "DEBUG", "NOTSET", "SILENT"}

// actionKeys are the keys of Core's ACTIONS_MAP (cv.:2192-2214): a step
// has exactly one of them.
var actionKeys = []string{
	"delay", "wait_template", "condition", "and", "or", "not", "event",
	"device_id", "scene", "repeat", "choose", "wait_for_trigger", "variables",
	"if", "action", "service", "service_template", "stop", "parallel",
	"sequence", "set_conversation_response",
}

// stepKeys are the keys every step but a condition takes: Core's
// SCRIPT_ACTION_BASE_SCHEMA (cv.:1551-1556). note is the frontend's.
var stepKeys = []string{"alias", "note", "enabled", "continue_on_error"}

// conditionKeys are the keys every condition takes, a condition step
// included: Core's CONDITION_BASE_SCHEMA (cv.:1622-1626).
var conditionKeys = []string{"alias", "note", "enabled"}

// neverDomains and neverServices are refused whatever the rules say: they
// spawn a shell, execute code, reach the Supervisor or the backups, stop
// Home Assistant (CLAUDE.md, the Never list; ADR 0008, A service call), or
// install an update, which a tool of R3 does only with an approval, or
// skip one, which hides it from the owner (ADR 0019, decisions 3 and 4).
var (
	neverDomains  = []string{"shell_command", "python_script", "pyscript", "command_line", "hassio", "backup"}
	neverServices = []string{"homeassistant.restart", "homeassistant.stop", "update.install", "update.skip", "update.clear_skipped"}
)

// NeverService reports whether service, written domain.service, is on the
// list that no rule opens: every service of shell_command, python_script,
// pyscript, command_line, hassio and backup, homeassistant.restart,
// homeassistant.stop, update.install, update.skip, update.clear_skipped
// and every homeassistant.reload_*. Case is ignored:
// Core lowers a service name when it validates it (cv.:630-637).
func NeverService(service string) bool {
	service = strings.ToLower(service)
	domain, name, _ := strings.Cut(service, ".")
	return slices.Contains(neverDomains, domain) ||
		slices.Contains(neverServices, service) ||
		(domain == "homeassistant" && strings.HasPrefix(name, "reload_"))
}

// dotted is every word of the form domain.service inside a text, a
// template's included.
var dotted = regexp.MustCompile(`[A-Za-z0-9_]+\.[A-Za-z0-9_]+`)

// NeverIn finds a service on the Never list (NeverService) named anywhere
// in a configuration: as a step's service, in a key, in data or inside a
// template's text. It returns the place and the service, or "" for both.
// A run is refused for it whatever the rules or an approval say, also
// where the check cannot read the configuration whole: the Never list is
// no policy (ADR 0026). A service a template puts together from pieces is
// not found; such a template is not read whole, and the run waits for the
// owner.
func NeverIn(config json.RawMessage) (place, service string) {
	_ = eachString("", config, scriptChild, func(at, s string, _ bool) *Refusal {
		for _, word := range dotted.FindAllString(s, -1) {
			if NeverService(word) {
				place, service = at, strings.ToLower(word)
				return &Refusal{}
			}
		}
		return nil
	})
	return place, service
}

// Script reads a script's configuration as a write would leave it. It
// returns the entities the script's service calls act on (Control) and the
// entities its conditions read (Read), or refuses:
//
//   - a template anywhere, in a key or a value;
//   - a key at the top beyond alias, icon, description, mode, max,
//     max_exceeded and sequence;
//   - a step that is not exactly one of Core's actions, a kind of step the
//     check does not read, or a key a step of its kind does not take;
//   - a service call outside the rules of ADR 0008, A service call, of a
//     service the check does not know, or with a key of data its control
//     tool does not send (ADR 0027), a lock's or a panel's code included;
//   - a condition other than and, or, not, state, numeric_state, time,
//     trigger, sun and zone;
//   - a string of the form of an entity id anywhere the check does not
//     read an entity: in a service's data, an alias, a trigger id.
//
// What a rule decides — the lock minimum, an entity Home Assistant does not
// know — is the gate's.
func Script(after json.RawMessage) (Named, *Refusal) {
	return script(after, mode{})
}

// ScriptCalling is Script, but a call of a scene, a script or an
// automation with one of the followed services (CalledServices), or the
// scene step, is not refused: it is returned in Named.Calls, and the
// called entity in Named.Control (ADR 0029). A call with data is still
// refused. Its caller reads what each call does; a caller that does not
// uses Script, which refuses every call, so a call never passes unread.
func ScriptCalling(after json.RawMessage) (Named, *Refusal) {
	return script(after, mode{calling: true})
}

// RunningScript reads a script as Home Assistant runs it: the raw_config
// that script/config returns, which the gate reads for a run and shows to
// no one. It is read as Script reads a write, but for a lock's or an alarm
// panel's code in a service's data, which it reads: the owner wrote it
// into the owner's script, the run asks for the lock in any case, and the
// approval then names the lock instead of saying that the server cannot
// read the script (ADR 0027, decision 4). A write and a read are still
// refused one.
func RunningScript(config json.RawMessage) (Named, *Refusal) {
	return script(config, mode{running: true})
}

// RunningScriptCalling is RunningScript, returning calls as ScriptCalling
// does.
func RunningScriptCalling(config json.RawMessage) (Named, *Refusal) {
	return script(config, mode{running: true, calling: true})
}

// mode is how a script or an automation is read.
type mode struct {
	// running reads the configuration as Home Assistant runs it, never
	// shown: there a lock's or a panel's code is read (ADR 0027,
	// decision 4).
	running bool
	// calling returns a followed call instead of refusing it (ADR 0029).
	calling bool
}

func script(after json.RawMessage, m mode) (Named, *Refusal) {
	if r := tooDeep(after); r != nil {
		return Named{}, r
	}
	top, err := object(after)
	if err != nil {
		return Named{}, &Refusal{Reason: "the script is not a JSON object"}
	}
	if r := eachString("", after, scriptChild, refuseTemplate); r != nil {
		return Named{}, r
	}
	c := newScriptCheck(m)
	if r := c.top(top); r != nil {
		return Named{}, r
	}
	if r := eachString("", after, scriptChild, c.strayEntity); r != nil {
		return Named{}, r
	}
	return c.named(), nil
}

// scriptCheck collects what a script names while it is read.
type scriptCheck struct {
	control, read []string
	places        Places
	// calls are the followed calls in the order they were read.
	calls []Call
	// sources are the selected sources in the order they were read.
	sources []Source
	// names are the places the check read as a name — an entity or a
	// service — and nothing else may hold a string of that form.
	names map[string]bool
	// sends says that a step sends a message (sendMessage).
	sends bool
	mode
}

func newScriptCheck(m mode) scriptCheck {
	return scriptCheck{places: newPlaces(), names: map[string]bool{}, mode: m}
}

// named is what the check read, each entity once, sorted.
func (c *scriptCheck) named() Named {
	slices.Sort(c.control)
	slices.Sort(c.read)
	calls := slices.Clone(c.calls)
	slices.SortStableFunc(calls, func(a, b Call) int {
		return cmp.Or(strings.Compare(a.Entity, b.Entity), strings.Compare(a.Service, b.Service))
	})
	calls = slices.CompactFunc(calls, func(a, b Call) bool { return a.Entity == b.Entity && a.Service == b.Service })
	sources := slices.Clone(c.sources)
	slices.SortStableFunc(sources, CompareSource)
	sources = slices.CompactFunc(sources, SameSource)
	return Named{Control: slices.Compact(c.control), Read: slices.Compact(c.read), Places: c.places, Calls: calls, Sources: sources}
}

func (c *scriptCheck) top(top map[string]json.RawMessage) *Refusal {
	for _, key := range sortedKeys(top) {
		if reason, ok := refusedScriptKeys[key]; ok {
			return &Refusal{Place: key, Reason: reason}
		}
		if !slices.Contains(scriptKeys, key) {
			return &Refusal{Place: key, Reason: "a script has no such key; it has " + strings.Join(scriptKeys, ", ")}
		}
	}
	for _, key := range []string{"alias", "description", "max_exceeded", "icon"} {
		if raw, ok := top[key]; ok {
			s, r := text(key, raw)
			if r != nil {
				return r
			}
			if r := topValue(key, s); r != nil {
				return r
			}
		}
	}
	if r := runKeys(top); r != nil {
		return r
	}
	raw, ok := top["sequence"]
	if !ok {
		return &Refusal{Place: "sequence", Reason: "a script needs its sequence"}
	}
	return c.steps("sequence", raw)
}

// runKeys checks how a script or an automation runs: mode and max
// (helpers/script.py:306-326).
func runKeys(top map[string]json.RawMessage) *Refusal {
	if raw, ok := top["mode"]; ok {
		if r := oneOf("mode", raw, scriptModes); r != nil {
			return r
		}
	}
	if raw, ok := top["max"]; ok {
		// Core: Coerce(int), Range(min=2) (helpers/script.py:318-320).
		if n, ok := integer(raw); !ok || n < 2 {
			return &Refusal{Place: "max", Reason: "max is a whole number of at least 2"}
		}
	}
	return nil
}

// topValue checks the string values at the top whose form Core fixes.
func topValue(key, s string) *Refusal {
	switch key {
	case "icon":
		// cv.icon (cv.:479-486): prefix:name, no white space.
		if !strings.Contains(s, ":") || strings.ContainsAny(s, " \t\n\r") {
			return &Refusal{Place: key, Reason: "an icon is written prefix:name"}
		}
	case "max_exceeded":
		if !slices.Contains(maxExceeded, strings.ToUpper(s)) {
			return &Refusal{Place: key, Reason: "max_exceeded is one of " + strings.Join(maxExceeded, ", ")}
		}
	}
	return nil
}

// steps reads a list of steps. Core also takes a single step for a list
// (cv.:317-338); the check takes a JSON list only.
func (c *scriptCheck) steps(place string, raw json.RawMessage) *Refusal {
	items, r := list(place, raw)
	if r != nil {
		return r
	}
	for i, item := range items {
		if r := c.step(index(place, i), item); r != nil {
			return r
		}
	}
	return nil
}

// refusedSteps are the kinds of step the check does not read, by their
// key, with the reason.
var refusedSteps = map[string]string{
	"service_template":          "a service named by a template is not accepted",
	"wait_template":             "a wait for a template is not accepted",
	"variables":                 "variables feed templates only, and templates are not accepted",
	"event":                     "an event reaches whatever listens to it elsewhere",
	"device_id":                 "a device action runs the integration's code with no entity to decide",
	"scene":                     "a scene acts through configuration this check did not read",
	"set_conversation_response": "a conversation response renders a template",
}

// step reads one step: an object with exactly one key of ACTIONS_MAP. Core
// resolves a step with several by the table's order (cv.:2219-2229); the
// check refuses it.
func (c *scriptCheck) step(place string, raw json.RawMessage) *Refusal {
	fields, err := object(raw)
	if err != nil {
		return &Refusal{Place: place, Reason: "a step is a JSON object"}
	}
	key := actionKey(fields)
	if key == "scene" && c.calling {
		return c.sceneStep(place, fields)
	}
	if reason, ok := refusedSteps[key]; ok {
		return &Refusal{Place: scriptChild(place, key), Reason: reason}
	}
	switch key {
	case "action", "service":
		return c.serviceCall(place, fields, key)
	case "condition", "and", "or", "not":
		return c.condition(place, raw)
	case "if":
		return c.ifStep(place, fields)
	case "choose":
		return c.choose(place, fields)
	case "repeat":
		return c.repeat(place, fields)
	case "parallel":
		return c.parallel(place, fields)
	case "sequence":
		return c.sequence(place, fields)
	case "delay":
		if r := closed(place, fields, stepKeys, "delay"); r != nil {
			return r
		}
		return period(scriptChild(place, "delay"), fields["delay"], false)
	case "stop":
		return c.stop(place, fields)
	case "wait_for_trigger":
		return c.waitForTrigger(place, fields)
	default:
		return &Refusal{Place: place, Reason: "a step has exactly one key of Core's actions (" + strings.Join(actionKeys, ", ") + ")"}
	}
}

// actionKey is the one key of ACTIONS_MAP in a step, or "" when it has
// none or several.
func actionKey(fields map[string]json.RawMessage) string {
	found := ""
	for _, key := range actionKeys {
		if _, ok := fields[key]; ok {
			if found != "" {
				return ""
			}
			found = key
		}
	}
	return found
}

// serviceKeys are the keys of a service call beside the common ones
// (cv.:1587-1615); serviceRefused those of them the check refuses.
var (
	serviceKeys    = []string{"target", "entity_id", "data"}
	serviceRefused = map[string]string{
		"data_template":     "data by template is not accepted",
		"response_variable": "a response is not kept: it feeds templates only",
		"metadata":          "the frontend's metadata is not accepted in a service call",
	}
)

// dataTargets are the keys of a target that data must not hold: Core
// merges data into the call (ADR 0008, A service call).
var dataTargets = []string{"entity_id", "device_id", "area_id", "floor_id", "label_id"}

// serviceCall reads a service call (ADR 0008, A service call).
func (c *scriptCheck) serviceCall(place string, fields map[string]json.RawMessage, key string) *Refusal {
	for name := range fields {
		if reason, ok := serviceRefused[name]; ok {
			return &Refusal{Place: scriptChild(place, name), Reason: reason}
		}
	}
	if r := closed(place, fields, stepKeys, append([]string{key}, serviceKeys...)...); r != nil {
		return r
	}
	at := scriptChild(place, key)
	service, r := text(at, fields[key])
	if r != nil {
		return r
	}
	// Core lowers the name when it validates and stores it as posted
	// (cv.:630-637): the check reads it only as stored.
	if !entityID.MatchString(service) {
		return &Refusal{Place: at, Reason: "a service is domain.service in lower case"}
	}
	c.names[at] = true
	if NeverService(service) {
		return &Refusal{Place: at, Reason: "ha-airlock never calls this service, whatever the rules say"}
	}
	domain, _, _ := strings.Cut(service, ".")
	targets, r := serviceTargets(place, fields)
	if r != nil {
		return r
	}
	if c.calling && slices.Contains(calledServices, service) {
		return c.calledService(place, fields, service, targets)
	}
	if _, answered := sourceServices[service]; answered && !c.calling {
		return &Refusal{Place: at, Reason: sourceUnanswered}
	}
	for _, t := range targets {
		if r := targetDomain(t, domain); r != nil {
			return r
		}
	}
	if r := c.serviceData(place, at, fields, service); r != nil {
		return r
	}
	if of, answered := sourceServices[service]; answered {
		if r := c.source(place, fields, targets, service, of); r != nil {
			return r
		}
	}
	for _, t := range targets {
		c.entity(&c.control, t)
	}
	return nil
}

// sourceUnanswered is why a read that returns no sources refuses
// media_player.select_source and media_player.select_sound_mode: its
// caller would not ask the player's list.
const sourceUnanswered = "a source or a sound mode is checked against the player's list, which this read of the configuration does not answer"

// source records the source a select_source step selects, or the sound
// mode a select_sound_mode step selects, once for every target, at the
// value's place. Core requires the value and takes any text
// (components/media_player/services.py:223-234 @4bd327bcfb7); it was read
// by serviceData, so here it is a JSON string.
func (c *scriptCheck) source(place string, fields map[string]json.RawMessage, targets []named, service, of string) *Refusal {
	key := "source"
	if of == SoundMode {
		key = SoundMode
	}
	in := scriptChild(place, "data")
	data, _ := object(fields["data"])
	raw, ok := data[key]
	if !ok {
		if _, given := fields["data"]; !given {
			in = place
		}
		return &Refusal{Place: in, Reason: service + " names the " + strings.ReplaceAll(key, "_", " ") + " it selects"}
	}
	var source string
	_ = json.Unmarshal(raw, &source) // a JSON string: serviceData's dataValue refused any other
	for _, t := range targets {
		c.sources = append(c.sources, Source{Entity: t.id, Of: of, Source: source, Place: scriptChild(in, key)})
	}
	return nil
}

// named is an entity id at its place.
type named struct{ id, place string }

// calledService reads a call of a followed service (ADR 0029): every
// target of the service's own domain, and no data, an empty object
// excepted (calledServices says why the trigger's skip_condition is not
// needed). A key such as variables, transition, skip_condition or
// stop_actions would change what the call does beyond what the called
// configuration says.
func (c *scriptCheck) calledService(place string, fields map[string]json.RawMessage, service string, targets []named) *Refusal {
	domain, _, _ := strings.Cut(service, ".")
	for _, t := range targets {
		if of, _, _ := strings.Cut(t.id, "."); of != domain {
			return &Refusal{Place: t.place, Reason: "the entity is not of the service's domain " + domain}
		}
	}
	if raw, ok := fields["data"]; ok {
		in := scriptChild(place, "data")
		data, err := object(raw)
		if err != nil {
			return &Refusal{Place: in, Reason: "data is a JSON object"}
		}
		if keys := sortedKeys(data); len(keys) > 0 {
			return &Refusal{Place: scriptChild(in, keys[0]), Reason: "ha-airlock follows " + service + " only without data; with data the call does more than the called configuration says"}
		}
	}
	for _, t := range targets {
		c.call(t, service)
	}
	return nil
}

// sceneStep reads the scene step, which Core runs as scene.turn_on on
// its entity (helpers/script.py:1374-1384 @4bd327bcfb7); its keys are the
// step's own and scene (helpers/config_validation.py:2041-2043
// @4bd327bcfb7). Core also takes a list of one or a registry id there
// (:432-443); the check takes the entity id alone.
func (c *scriptCheck) sceneStep(place string, fields map[string]json.RawMessage) *Refusal {
	if r := closed(place, fields, stepKeys, "scene"); r != nil {
		return r
	}
	at := scriptChild(place, "scene")
	id, r := entityString(at, fields["scene"])
	if r != nil {
		return r
	}
	if of, _, _ := strings.Cut(id, "."); of != "scene" {
		return &Refusal{Place: at, Reason: "the entity is not a scene"}
	}
	c.call(named{id, at}, "scene.turn_on")
	return nil
}

// call records a followed call: the called entity is acted on, so it is
// decided for control first, as its own tool decides it (ADR 0029), and
// its content is the gate's to read.
func (c *scriptCheck) call(t named, service string) {
	c.entity(&c.control, t)
	c.calls = append(c.calls, Call{Entity: t.id, Service: service, Place: t.place})
}

// serviceTargets reads the targets of a service call: target.entity_id or
// a top-level entity_id, never both, since the top-level one overrides the
// other in Core (helpers/service.py:349-353); at least one.
func serviceTargets(place string, fields map[string]json.RawMessage) ([]named, *Refusal) {
	var targets []named
	if raw, ok := fields["target"]; ok {
		at := scriptChild(place, "target")
		target, err := object(raw)
		if err != nil {
			return nil, &Refusal{Place: at, Reason: "a target is an object of entity_id"}
		}
		if r := closed(at, target, nil, "entity_id"); r != nil {
			return nil, r
		}
		if raw, ok := target["entity_id"]; ok {
			if _, both := fields["entity_id"]; both {
				return nil, &Refusal{Place: scriptChild(place, "entity_id"), Reason: "the entities are given in target and beside it; Core reads one of them"}
			}
			ids, r := entities(scriptChild(at, "entity_id"), raw)
			if r != nil {
				return nil, r
			}
			targets = ids
		}
	}
	if raw, ok := fields["entity_id"]; ok {
		ids, r := entities(scriptChild(place, "entity_id"), raw)
		if r != nil {
			return nil, r
		}
		targets = ids
	}
	if len(targets) == 0 {
		return nil, &Refusal{Place: place, Reason: "a service call names the entities it acts on"}
	}
	return targets, nil
}

// targetDomain refuses a target of another domain than the service's, and
// one of an indirect domain.
func targetDomain(t named, domain string) *Refusal {
	of, _, _ := strings.Cut(t.id, ".")
	if of != domain {
		return &Refusal{Place: t.place, Reason: "the entity is not of the service's domain " + domain}
	}
	if slices.Contains(indirect, of) {
		return &Refusal{Place: t.place, Reason: "an entity of the domain " + of + " acts on configuration the check does not read"}
	}
	return nil
}

// serviceData reads data: an object without a key Core takes as a target,
// of a service the check knows, holding only the keys that service takes
// (knownServices). A string of the form of an entity id in it is refused
// by strayEntity.
func (c *scriptCheck) serviceData(place, at string, fields map[string]json.RawMessage, service string) *Refusal {
	keys, known := knownServices[service]
	raw, ok := fields["data"]
	messaged := false
	if ok {
		in := scriptChild(place, "data")
		data, err := object(raw)
		if err != nil {
			return &Refusal{Place: in, Reason: "data is a JSON object"}
		}
		for _, key := range dataTargets {
			if _, ok := data[key]; ok {
				return &Refusal{Place: scriptChild(in, key), Reason: "the entities a call acts on are given in target, not in data"}
			}
		}
		_, messaged = data["message"]
		if known {
			for _, key := range sortedKeys(data) {
				of, ok := keys[key]
				if !ok {
					return &Refusal{Place: scriptChild(in, key), Reason: "ha-airlock does not read this key in the data of " + service + "; it reads what its control tool sends"}
				}
				if r := c.dataValue(scriptChild(in, key), of, data[key]); r != nil {
					return r
				}
			}
		}
	}
	if !known {
		return &Refusal{Place: at, Reason: "ha-airlock does not know this service's data; it reads the services its control tools call, and " + sendMessage}
	}
	if service == sendMessage {
		if !messaged {
			return &Refusal{Place: place, Reason: service + " needs its message"}
		}
		c.sends = true
	}
	return nil
}

func (c *scriptCheck) ifStep(place string, fields map[string]json.RawMessage) *Refusal {
	// cv.:2091-2098.
	if r := closed(place, fields, stepKeys, "if", "then", "else"); r != nil {
		return r
	}
	if r := c.conditions(scriptChild(place, "if"), fields["if"]); r != nil {
		return r
	}
	if _, ok := fields["then"]; !ok {
		return &Refusal{Place: place, Reason: "an if needs its then"}
	}
	if r := c.steps(scriptChild(place, "then"), fields["then"]); r != nil {
		return r
	}
	if raw, ok := fields["else"]; ok {
		return c.steps(scriptChild(place, "else"), raw)
	}
	return nil
}

func (c *scriptCheck) choose(place string, fields map[string]json.RawMessage) *Refusal {
	// cv.:2065-2080.
	if r := closed(place, fields, stepKeys, "choose", "default"); r != nil {
		return r
	}
	at := scriptChild(place, "choose")
	options, r := list(at, fields["choose"])
	if r != nil {
		return r
	}
	for i, raw := range options {
		option := index(at, i)
		f, err := object(raw)
		if err != nil {
			return &Refusal{Place: option, Reason: "an option is a JSON object"}
		}
		if r := closed(option, f, []string{"alias", "note"}, "conditions", "sequence"); r != nil {
			return r
		}
		if _, ok := f["sequence"]; !ok {
			return &Refusal{Place: option, Reason: "an option needs its sequence"}
		}
		if r := c.conditions(scriptChild(option, "conditions"), f["conditions"]); r != nil {
			return r
		}
		if r := c.steps(scriptChild(option, "sequence"), f["sequence"]); r != nil {
			return r
		}
	}
	if raw, ok := fields["default"]; ok {
		return c.steps(scriptChild(place, "default"), raw)
	}
	return nil
}

// repeatKinds are the four ways of a repeat, of which it has exactly one
// (cv.:2045-2063).
var repeatKinds = []string{"count", "for_each", "while", "until"}

func (c *scriptCheck) repeat(place string, fields map[string]json.RawMessage) *Refusal {
	if r := closed(place, fields, stepKeys, "repeat"); r != nil {
		return r
	}
	at := scriptChild(place, "repeat")
	inner, err := object(fields["repeat"])
	if err != nil {
		return &Refusal{Place: at, Reason: "a repeat is a JSON object"}
	}
	if r := closed(at, inner, nil, append([]string{"sequence"}, repeatKinds...)...); r != nil {
		return r
	}
	way := ""
	for _, k := range repeatKinds {
		if _, ok := inner[k]; ok {
			if way != "" {
				return &Refusal{Place: at, Reason: "a repeat has exactly one of " + strings.Join(repeatKinds, ", ")}
			}
			way = k
		}
	}
	switch way {
	case "count":
		if _, ok := integer(inner["count"]); !ok {
			return &Refusal{Place: scriptChild(at, "count"), Reason: "count is a whole number"}
		}
	case "for_each":
		if r := forEach(scriptChild(at, "for_each"), inner["for_each"]); r != nil {
			return r
		}
	case "while", "until":
		if r := c.conditions(scriptChild(at, way), inner[way]); r != nil {
			return r
		}
	default:
		return &Refusal{Place: at, Reason: "a repeat has exactly one of " + strings.Join(repeatKinds, ", ")}
	}
	if _, ok := inner["sequence"]; !ok {
		return &Refusal{Place: at, Reason: "a repeat needs its sequence"}
	}
	return c.steps(scriptChild(at, "sequence"), inner["sequence"])
}

// forEach reads the items a repeat runs over: strings and numbers.
func forEach(place string, raw json.RawMessage) *Refusal {
	items, r := list(place, raw)
	if r != nil {
		return r
	}
	for i, item := range items {
		if k := kind(item); k != '"' && !isNumber(k) {
			return &Refusal{Place: index(place, i), Reason: "an item of for_each is a string or a number"}
		}
	}
	return nil
}

// parallel reads its branches: each a step or a list of steps
// (cv.:2146-2171).
func (c *scriptCheck) parallel(place string, fields map[string]json.RawMessage) *Refusal {
	if r := closed(place, fields, stepKeys, "parallel"); r != nil {
		return r
	}
	at := scriptChild(place, "parallel")
	branches, r := list(at, fields["parallel"])
	if r != nil {
		return r
	}
	for i, branch := range branches {
		var r *Refusal
		if kind(branch) == '[' {
			r = c.steps(index(at, i), branch)
		} else {
			r = c.step(index(at, i), branch)
		}
		if r != nil {
			return r
		}
	}
	return nil
}

func (c *scriptCheck) sequence(place string, fields map[string]json.RawMessage) *Refusal {
	// cv.:2136-2142; metadata is the frontend's, which Core drops.
	if _, ok := fields["metadata"]; ok {
		return &Refusal{Place: scriptChild(place, "metadata"), Reason: "the frontend's metadata is not accepted in a sequence"}
	}
	if r := closed(place, fields, stepKeys, "sequence"); r != nil {
		return r
	}
	return c.steps(scriptChild(place, "sequence"), fields["sequence"])
}

func (c *scriptCheck) stop(place string, fields map[string]json.RawMessage) *Refusal {
	// cv.:2117-2131.
	if _, ok := fields["response_variable"]; ok {
		return &Refusal{Place: scriptChild(place, "response_variable"), Reason: "a response feeds templates only, and templates are not accepted"}
	}
	if r := closed(place, fields, stepKeys, "stop", "error"); r != nil {
		return r
	}
	if _, r := text(scriptChild(place, "stop"), fields["stop"]); r != nil {
		return r
	}
	if raw, ok := fields["error"]; ok {
		return boolean(scriptChild(place, "error"), raw)
	}
	return nil
}

// closed refuses a key of a step or an object beyond common and own, and
// checks the common keys it holds: alias and note strings, enabled and
// continue_on_error booleans. Core also takes a template for enabled
// (cv.:1555), which the template walk has refused.
func closed(place string, fields map[string]json.RawMessage, common []string, own ...string) *Refusal {
	for _, key := range sortedKeys(fields) {
		if !slices.Contains(common, key) && !slices.Contains(own, key) {
			return &Refusal{Place: scriptChild(place, key), Reason: "no such key here; it takes " + strings.Join(append(slices.Clone(own), common...), ", ")}
		}
	}
	if r := textFields(place, fields, "alias", "note"); r != nil {
		return r
	}
	for _, key := range []string{"enabled", "continue_on_error"} {
		if raw, ok := fields[key]; ok && slices.Contains(common, key) {
			if r := boolean(scriptChild(place, key), raw); r != nil {
				return r
			}
		}
	}
	return nil
}

// textFields checks that the given keys, where present, hold strings.
func textFields(place string, fields map[string]json.RawMessage, keys ...string) *Refusal {
	for _, key := range keys {
		if raw, ok := fields[key]; ok {
			if _, r := text(scriptChild(place, key), raw); r != nil {
				return r
			}
		}
	}
	return nil
}

// entity records an entity the check read at its place, in the class it
// is named for — c.control or c.read — and its first place for that use.
func (c *scriptCheck) entity(class *[]string, e named) {
	*class = append(*class, e.id)
	c.names[e.place] = true
	places := c.places.Read
	if class == &c.control {
		places = c.places.Control
	}
	if _, ok := places[e.id]; !ok {
		places[e.id] = e.place
	}
}

// strayEntity is the walk's visit after the check: a string of the form of
// an entity id is refused wherever the check did not read it as a name.
// It is one pass, not a rule per key, so a key the check takes later
// cannot carry an entity past it: in a service's data, where some services
// take entities under keys of their own (ADR 0008, A service call), in an
// alias, a trigger id or an item of for_each.
//
// Where a step sends a message, a string anywhere that the owner would not
// see whole is refused as well (ADR 0055): the page shows the steps as one
// text, in which a direction override in an alias turns the message round.
func (c *scriptCheck) strayEntity(place, s string, key bool) *Refusal {
	if c.sends && !seenWhole(s) {
		return &Refusal{Place: strings.ToValidUTF8(place, ""), Reason: "the text holds a character that cannot be seen when it is approved, such as a control character or one that changes the direction of the text"}
	}
	if !entityLike.MatchString(s) || (!key && c.names[place]) {
		return nil
	}
	if inData(place) {
		return &Refusal{Place: place, Reason: "data names an entity; the entities a call acts on are given in its target"}
	}
	return &Refusal{Place: place, Reason: "an entity id stands where the check does not read an entity"}
}

// scriptChild is the path to key below place: bare at the top, .key for a
// key of Core's schema, ["key"] inside a service's data and for a key that
// is not an identifier.
func scriptChild(place, key string) string {
	switch {
	case place == "":
		return key
	case identifier.MatchString(key) && !inData(place):
		return place + "." + key
	default:
		return place + "[" + strconv.Quote(key) + "]"
	}
}

var identifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// inData reports whether place is a service's data or lies inside it.
// data is a key of a service call only, so a step's data is the one that
// ends a place written .data.
func inData(place string) bool {
	return strings.HasSuffix(place, ".data") || strings.Contains(place, ".data[")
}

// entities reads an entity position: one entity id, or a non-empty list of
// them. Core also takes a registry id and splits a string at its commas
// (cv.:343-390); the form refuses both.
func entities(place string, raw json.RawMessage) ([]named, *Refusal) {
	if kind(raw) == '"' {
		id, r := entityString(place, raw)
		if r != nil {
			return nil, r
		}
		return []named{{id, place}}, nil
	}
	items, r := list(place, raw)
	if r != nil {
		return nil, r
	}
	if len(items) == 0 {
		return nil, &Refusal{Place: place, Reason: "an empty list names no entity"}
	}
	out := make([]named, 0, len(items))
	for i, item := range items {
		at := index(place, i)
		id, r := entityString(at, item)
		if r != nil {
			return nil, r
		}
		out = append(out, named{id, at})
	}
	return out, nil
}

func entityString(place string, raw json.RawMessage) (string, *Refusal) {
	id, r := text(place, raw)
	if r != nil {
		return "", r
	}
	if !entityID.MatchString(id) {
		return "", &Refusal{Place: place, Reason: "not an entity id of the form domain.object_id in lower case"}
	}
	return id, nil
}

// periodString is a period as Core's time_period_str reads it, H:M or
// H:M:S with fractional seconds, or seconds (cv.:561-602).
var periodString = regexp.MustCompile(`^[+-]?(\d+:\d+(:\d+(\.\d+)?)?|\d+(\.\d+)?)$`)

// periodKeys are the keys of a period written as an object (cv.:500-526).
var periodKeys = []string{"days", "hours", "minutes", "seconds", "milliseconds"}

// period reads a literal period: a number of seconds, a string, or an
// object of periodKeys with numbers (cv.:604-622, :808-810). Unless
// negative, a period below zero is refused, as Core's positive_time_period.
func period(place string, raw json.RawMessage, negative bool) *Refusal {
	switch k := kind(raw); {
	case isNumber(k):
		if !negative && k == '-' {
			return &Refusal{Place: place, Reason: "a period is not negative"}
		}
		return nil
	case k == '"':
		s, r := text(place, raw)
		if r != nil {
			return r
		}
		if !periodString.MatchString(s) || (!negative && strings.HasPrefix(s, "-")) {
			return &Refusal{Place: place, Reason: "a period is seconds, H:M or H:M:S"}
		}
		return nil
	case k == '{':
		fields, err := object(raw)
		if err != nil || len(fields) == 0 {
			return &Refusal{Place: place, Reason: "a period is an object of " + strings.Join(periodKeys, ", ")}
		}
		if r := closed(place, fields, nil, periodKeys...); r != nil {
			return r
		}
		for _, key := range sortedKeys(fields) {
			if v := kind(fields[key]); !isNumber(v) || (!negative && v == '-') {
				return &Refusal{Place: scriptChild(place, key), Reason: "a part of a period is a number, not negative"}
			}
		}
		return nil
	}
	return &Refusal{Place: place, Reason: "a period is a number, a string or an object"}
}

// list decodes a JSON list.
func list(place string, raw json.RawMessage) ([]json.RawMessage, *Refusal) {
	var items []json.RawMessage
	if kind(raw) != '[' || json.Unmarshal(raw, &items) != nil {
		return nil, &Refusal{Place: place, Reason: "not a JSON list"}
	}
	return items, nil
}

// text decodes a JSON string.
func text(place string, raw json.RawMessage) (string, *Refusal) {
	var s string
	if kind(raw) != '"' || json.Unmarshal(raw, &s) != nil {
		return "", &Refusal{Place: place, Reason: "not a JSON string"}
	}
	return s, nil
}

func boolean(place string, raw json.RawMessage) *Refusal {
	if k := kind(raw); k != 't' && k != 'f' {
		return &Refusal{Place: place, Reason: "not a JSON boolean"}
	}
	return nil
}

// oneOf checks a string that is one of choices, as written.
func oneOf(place string, raw json.RawMessage, choices []string) *Refusal {
	s, r := text(place, raw)
	if r != nil {
		return r
	}
	if !slices.Contains(choices, s) {
		return &Refusal{Place: place, Reason: "one of " + strings.Join(choices, ", ")}
	}
	return nil
}

// integer decodes a JSON number without a fraction or an exponent.
func integer(raw json.RawMessage) (int64, bool) {
	if !isNumber(kind(raw)) {
		return 0, false
	}
	n, err := strconv.ParseInt(string(bytes.TrimSpace(raw)), 10, 64)
	return n, err == nil
}

func isNumber(k byte) bool {
	return k == '-' || (k >= '0' && k <= '9')
}

// conditions reads a list of conditions (cv.:1910).
func (c *scriptCheck) conditions(place string, raw json.RawMessage) *Refusal {
	items, r := list(place, raw)
	if r != nil {
		return r
	}
	for i, item := range items {
		if r := c.condition(index(place, i), item); r != nil {
			return r
		}
	}
	return nil
}

// logical are the conditions over conditions, each also written as its
// own key (cv.:1743-1778, :1832-1849).
var logical = []string{"and", "or", "not"}

// condition reads one condition, in a list or as a step: Core's
// CONDITION_SCHEMA (cv.:1903-1908) and CONDITION_ACTION_SCHEMA
// (cv.:1925-1929). and, or and not are taken in their three forms: the
// kind with conditions, the kind's own key, and a list under condition.
func (c *scriptCheck) condition(place string, raw json.RawMessage) *Refusal {
	fields, err := object(raw)
	if err != nil {
		// A string is Core's shorthand for a template condition
		// (cv.:1795-1802).
		return &Refusal{Place: place, Reason: "a condition is a JSON object; a template condition is not accepted"}
	}
	if _, ok := fields["conditions"]; ok {
		if r := oneOf(scriptChild(place, "condition"), fields["condition"], logical); r != nil {
			return r
		}
		return c.logical(place, fields, "conditions", "condition")
	}
	kindRaw, ok := fields["condition"]
	if !ok {
		for _, key := range logical {
			if _, ok := fields[key]; ok {
				return c.logical(place, fields, key)
			}
		}
		return &Refusal{Place: place, Reason: "a condition names its kind under condition"}
	}
	if kind(kindRaw) == '[' {
		return c.logical(place, fields, "condition")
	}
	name, r := text(scriptChild(place, "condition"), kindRaw)
	if r != nil {
		return r
	}
	return c.conditionOf(place, name, fields)
}

func (c *scriptCheck) logical(place string, fields map[string]json.RawMessage, listKey string, own ...string) *Refusal {
	if r := closed(place, fields, conditionKeys, append(own, listKey)...); r != nil {
		return r
	}
	return c.conditions(scriptChild(place, listKey), fields[listKey])
}

// conditionOf reads a condition by its kind. The built-in kinds are nine
// (cv.:1804-1814); every other is an integration's platform
// (helpers/condition/__init__.py:617-627), of which sun and zone are read
// in their old form, with their options at the top.
func (c *scriptCheck) conditionOf(place, name string, fields map[string]json.RawMessage) *Refusal {
	switch name {
	case "and", "or", "not":
		return &Refusal{Place: place, Reason: "a condition " + name + " needs its conditions"}
	case "state":
		return c.stateCondition(place, fields)
	case "numeric_state":
		return c.numericState(place, fields)
	case "time":
		return c.timeCondition(place, fields)
	case "trigger":
		return triggerCondition(place, fields)
	case "sun":
		return sunCondition(place, fields)
	case "zone":
		return c.zoneCondition(place, fields)
	case "template":
		return &Refusal{Place: scriptChild(place, "condition"), Reason: "a template condition is not accepted"}
	case "device":
		return &Refusal{Place: scriptChild(place, "condition"), Reason: "a device condition runs the integration's code with no entity to decide"}
	default:
		return &Refusal{Place: scriptChild(place, "condition"), Reason: "ha-airlock does not read this condition; it reads and, or, not, state, numeric_state, time, trigger, sun and zone"}
	}
}

// required refuses a condition that lacks one of keys.
func required(place string, fields map[string]json.RawMessage, keys ...string) *Refusal {
	for _, key := range keys {
		if _, ok := fields[key]; !ok {
			return &Refusal{Place: place, Reason: "it needs " + key}
		}
	}
	return nil
}

// anyOf refuses a condition that holds none of keys.
func anyOf(place string, fields map[string]json.RawMessage, keys ...string) *Refusal {
	for _, key := range keys {
		if _, ok := fields[key]; ok {
			return nil
		}
	}
	return &Refusal{Place: place, Reason: "it needs one of " + strings.Join(keys, ", ")}
}

// read records the entities of an entity position of a condition.
func (c *scriptCheck) readEntities(place string, raw json.RawMessage) *Refusal {
	ids, r := entities(place, raw)
	if r != nil {
		return r
	}
	for _, e := range ids {
		c.entity(&c.read, e)
	}
	return nil
}

// stateCondition reads a state condition (cv.:1647-1699). A state of the
// form of an entity id is that entity's state to Core when it is an
// input_* (cv.:1643-1645), so the check reads every such state as an
// entity.
func (c *scriptCheck) stateCondition(place string, fields map[string]json.RawMessage) *Refusal {
	if r := closed(place, fields, conditionKeys, "condition", "entity_id", "state", "attribute", "match", "for"); r != nil {
		return r
	}
	if r := required(place, fields, "entity_id", "state"); r != nil {
		return r
	}
	if r := c.readEntities(scriptChild(place, "entity_id"), fields["entity_id"]); r != nil {
		return r
	}
	_, attribute := fields["attribute"]
	if attribute {
		if _, r := text(scriptChild(place, "attribute"), fields["attribute"]); r != nil {
			return r
		}
	}
	if raw, ok := fields["match"]; ok {
		if r := oneOf(scriptChild(place, "match"), raw, []string{"all", "any"}); r != nil {
			return r
		}
	}
	byEntity, r := c.states(scriptChild(place, "state"), fields["state"], attribute)
	if r != nil {
		return r
	}
	raw, ok := fields["for"]
	if !ok {
		return nil
	}
	at := scriptChild(place, "for")
	if attribute || byEntity {
		// Core refuses for with an attribute and with a state taken from
		// an entity (cv.:1685-1697).
		return &Refusal{Place: at, Reason: "for is taken with a literal state of the entity only"}
	}
	return period(at, raw, false)
}

// states reads the state of a state condition: a string or a list of
// strings; with an attribute also a number or a boolean (cv.:1658-1670).
// It reports whether a state names an entity.
func (c *scriptCheck) states(place string, raw json.RawMessage, attribute bool) (bool, *Refusal) {
	if k := kind(raw); attribute && (isNumber(k) || k == 't' || k == 'f') {
		return false, nil
	}
	items, places, r := oneOrList(place, raw)
	if r != nil {
		return false, r
	}
	byEntity := false
	for i, item := range items {
		s, r := text(places[i], item)
		if r != nil {
			return false, r
		}
		if entityID.MatchString(s) {
			byEntity = true
			c.entity(&c.read, named{s, places[i]})
		}
	}
	return byEntity, nil
}

// oneOrList is a value, or the items of a non-empty list, with their
// places.
func oneOrList(place string, raw json.RawMessage) (items []json.RawMessage, places []string, refusal *Refusal) {
	if kind(raw) != '[' {
		return []json.RawMessage{raw}, []string{place}, nil
	}
	items, refusal = list(place, raw)
	if refusal != nil {
		return nil, nil, refusal
	}
	if len(items) == 0 {
		return nil, nil, &Refusal{Place: place, Reason: "an empty list"}
	}
	places = make([]string, len(items))
	for i := range items {
		places[i] = index(place, i)
	}
	return items, places, nil
}

// thresholdDomains are the domains whose state a numeric_state condition
// takes as a threshold (cv.:1617-1620).
var thresholdDomains = []string{"input_number", "number", "sensor", "zone"}

// numericState reads a numeric_state condition without value_template
// (cv.:1628-1641).
func (c *scriptCheck) numericState(place string, fields map[string]json.RawMessage) *Refusal {
	if _, ok := fields["value_template"]; ok {
		return &Refusal{Place: scriptChild(place, "value_template"), Reason: "a template is not accepted"}
	}
	if r := closed(place, fields, conditionKeys, "condition", "entity_id", "attribute", "above", "below"); r != nil {
		return r
	}
	if r := required(place, fields, "entity_id"); r != nil {
		return r
	}
	if r := anyOf(place, fields, "above", "below"); r != nil {
		return r
	}
	if r := c.readEntities(scriptChild(place, "entity_id"), fields["entity_id"]); r != nil {
		return r
	}
	if raw, ok := fields["attribute"]; ok {
		if _, r := text(scriptChild(place, "attribute"), raw); r != nil {
			return r
		}
	}
	for _, key := range []string{"above", "below"} {
		raw, ok := fields[key]
		if !ok || isNumber(kind(raw)) {
			continue
		}
		if r := c.entityOf(scriptChild(place, key), raw, thresholdDomains); r != nil {
			return r
		}
	}
	return nil
}

// entityOf reads one entity id of one of domains, for read.
func (c *scriptCheck) entityOf(place string, raw json.RawMessage, domains []string) *Refusal {
	id, r := entityString(place, raw)
	if r != nil {
		return r
	}
	if domain, _, _ := strings.Cut(id, "."); !slices.Contains(domains, domain) {
		return &Refusal{Place: place, Reason: "an entity here is of " + strings.Join(domains, ", ")}
	}
	c.entity(&c.read, named{id, place})
	return nil
}

// timeDomains are the domains whose state a time condition takes as a
// time (cv.:1715-1722); weekdays are Core's (const.py:1037).
var (
	timeDomains = []string{"input_datetime", "time", "sensor"}
	weekdays    = []string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}
	timeOfDay   = regexp.MustCompile(`^\d{1,2}:\d{2}(:\d{2})?$`)
)

// timeCondition reads a time condition (cv.:1710-1726).
func (c *scriptCheck) timeCondition(place string, fields map[string]json.RawMessage) *Refusal {
	if r := closed(place, fields, conditionKeys, "condition", "before", "after", "weekday"); r != nil {
		return r
	}
	if r := anyOf(place, fields, "before", "after", "weekday"); r != nil {
		return r
	}
	for _, key := range []string{"after", "before"} {
		raw, ok := fields[key]
		if !ok {
			continue
		}
		at := scriptChild(place, key)
		s, r := text(at, raw)
		if r != nil {
			return r
		}
		if entityID.MatchString(s) {
			if r := c.entityOf(at, raw, timeDomains); r != nil {
				return r
			}
		} else if !timeOfDay.MatchString(s) {
			return &Refusal{Place: at, Reason: "a time is H:MM or H:MM:SS, or an entity id"}
		}
	}
	if raw, ok := fields["weekday"]; ok {
		return stringsOf(scriptChild(place, "weekday"), raw, weekdays)
	}
	return nil
}

// stringsOf reads a string or a non-empty list of strings; with choices,
// each is one of them.
func stringsOf(place string, raw json.RawMessage, choices []string) *Refusal {
	items, places, r := oneOrList(place, raw)
	if r != nil {
		return r
	}
	for i, item := range items {
		if choices != nil {
			if r := oneOf(places[i], item, choices); r != nil {
				return r
			}
		} else if _, r := text(places[i], item); r != nil {
			return r
		}
	}
	return nil
}

// triggerCondition reads a trigger condition (cv.:1729-1735).
func triggerCondition(place string, fields map[string]json.RawMessage) *Refusal {
	if r := closed(place, fields, conditionKeys, "condition", "id"); r != nil {
		return r
	}
	if r := required(place, fields, "id"); r != nil {
		return r
	}
	return stringsOf(scriptChild(place, "id"), fields["id"], nil)
}

// sunCondition reads a sun condition in its old form, its options at the
// top (components/sun/condition.py:66-80, moved into options at :168-175).
func sunCondition(place string, fields map[string]json.RawMessage) *Refusal {
	if r := closed(place, fields, conditionKeys, "condition", "before", "after", "before_offset", "after_offset"); r != nil {
		return r
	}
	if r := anyOf(place, fields, "before", "after"); r != nil {
		return r
	}
	for _, key := range []string{"after", "before"} {
		if raw, ok := fields[key]; ok {
			// cv.sun_event (cv.:189-191).
			if r := oneOf(scriptChild(place, key), raw, []string{"sunrise", "sunset"}); r != nil {
				return r
			}
		}
	}
	for _, key := range []string{"after_offset", "before_offset"} {
		if raw, ok := fields[key]; ok {
			if r := period(scriptChild(place, key), raw, true); r != nil {
				return r
			}
		}
	}
	return nil
}

// zoneCondition reads a zone condition in its old form; both its entity
// and its zone are read (components/zone/condition.py:48-52, moved into
// options at :137-144).
func (c *scriptCheck) zoneCondition(place string, fields map[string]json.RawMessage) *Refusal {
	if r := closed(place, fields, conditionKeys, "condition", "entity_id", "zone"); r != nil {
		return r
	}
	if r := required(place, fields, "entity_id", "zone"); r != nil {
		return r
	}
	if r := c.readEntities(scriptChild(place, "entity_id"), fields["entity_id"]); r != nil {
		return r
	}
	return c.readEntities(scriptChild(place, "zone"), fields["zone"])
}

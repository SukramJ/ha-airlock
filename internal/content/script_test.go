// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package content_test

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/content"
)

// Fixtures shared by the cases: a service call and a condition the check
// accepts.
const (
	svc  = `{"action":"light.turn_on","target":{"entity_id":"light.a"}}`
	cond = `{"condition":"state","entity_id":"binary_sensor.door","state":"off"}`
)

// script wraps steps into a script that is otherwise accepted.
func script(steps ...string) string {
	return `{"alias":"Evening","sequence":[` + strings.Join(steps, ",") + `]}`
}

// kindCase is one key of Core's tables with the verdict the check gives.
type kindCase struct {
	key   string
	core  string // the line of the key in Core at cb180946f06
	step  string // a step of this kind; "" for an accepted kind with no fixture of its own
	place string // the refusal's place; "" when the step is accepted
}

// actionKinds are the 21 keys of ACTIONS_MAP
// (helpers/config_validation.py:2192-2214 @cb180946f06).
var actionKinds = []kindCase{
	{"delay", "cv.:2193", `{"delay":{"minutes":1,"seconds":5},"alias":"Wait a minute"}`, ""},
	{"wait_template", "cv.:2194", `{"wait_template":"true"}`, "sequence[0].wait_template"},
	{"condition", "cv.:2195", `{"condition":"state","entity_id":"binary_sensor.door","state":"off","alias":"Door closed","enabled":true}`, ""},
	{"and", "cv.:2196", `{"and":[` + cond + `,{"condition":"time","after":"07:00"}]}`, ""},
	{"or", "cv.:2197", `{"or":[` + cond + `]}`, ""},
	{"not", "cv.:2198", `{"not":[` + cond + `]}`, ""},
	{"event", "cv.:2199", `{"event":"my_event"}`, "sequence[0].event"},
	{"device_id", "cv.:2200", `{"device_id":"abc","domain":"light","type":"turn_on"}`, "sequence[0].device_id"},
	{"scene", "cv.:2201", `{"scene":"scene.evening"}`, "sequence[0].scene"},
	{"repeat", "cv.:2202", `{"repeat":{"count":3,"sequence":[` + svc + `]}}`, ""},
	{"choose", "cv.:2203", `{"choose":[{"alias":"Night","note":"n","conditions":[` + cond + `],"sequence":[` + svc + `]}],"default":[{"action":"switch.turn_off","entity_id":"switch.fan"}]}`, ""},
	{"wait_for_trigger", "cv.:2204", `{"wait_for_trigger":[{"trigger":"state","entity_id":"binary_sensor.door","to":"on"},{"triggers":[{"trigger":"time","at":"07:00"}]}],"timeout":"00:10:00","continue_on_timeout":false}`, ""},
	{"variables", "cv.:2205", `{"variables":{"x":1}}`, "sequence[0].variables"},
	{"if", "cv.:2206", `{"if":[` + cond + `],"then":[` + svc + `],"else":[{"action":"light.turn_off","target":{"entity_id":["light.a","light.b"]}}]}`, ""},
	{"action", "cv.:2207", `{"action":"light.turn_on","target":{"entity_id":"light.a"},"data":{"brightness":120,"transition":2},"continue_on_error":true,"note":"n"}`, ""},
	{"service", "cv.:2208", `{"service":"switch.turn_off","entity_id":["switch.fan"]}`, ""},
	{"service_template", "cv.:2209", `{"service_template":"light.turn_on"}`, "sequence[0].service_template"},
	{"stop", "cv.:2210", `{"stop":"Done","error":false}`, ""},
	{"parallel", "cv.:2211", `{"parallel":[` + svc + `,[` + svc + `,{"delay":5}],{"sequence":[` + svc + `]}]}`, ""},
	{"sequence", "cv.:2212", `{"sequence":[` + svc + `,{"delay":"00:00:05"}]}`, ""},
	{"set_conversation_response", "cv.:2213", `{"set_conversation_response":"ok"}`, "sequence[0].set_conversation_response"},
}

// conditionKinds are the nine built-in conditions
// (helpers/config_validation.py:1804-1814 @cb180946f06) and the platforms
// sun (components/sun/condition.py:66-80) and zone
// (components/zone/condition.py:48-52), each as a condition step but one.
var conditionKinds = []kindCase{
	{"and", "cv.:1805", `{"condition":"and","conditions":[` + cond + `]}`, ""},
	// As a step, its device_id is a second key of ACTIONS_MAP; in an if it
	// is read as a condition.
	{"device", "cv.:1806", `{"if":[{"condition":"device","device_id":"abc","domain":"light","type":"is_on"}],"then":[]}`, "sequence[0].if[0].condition"},
	{"not", "cv.:1807", `{"condition":"not","conditions":[` + cond + `]}`, ""},
	{"numeric_state", "cv.:1808", `{"condition":"numeric_state","entity_id":"sensor.temp","attribute":"x","above":10,"below":"input_number.max"}`, ""},
	{"or", "cv.:1809", `{"condition":"or","conditions":[` + cond + `,` + cond + `]}`, ""},
	{"state", "cv.:1810", `{"condition":"state","entity_id":["light.a","light.b"],"state":["on","input_select.mode"],"match":"any"}`, ""},
	{"template", "cv.:1811", `{"condition":"template","value_template":"true"}`, "sequence[0].condition"},
	{"time", "cv.:1812", `{"condition":"time","after":"07:00","before":"input_datetime.end","weekday":["mon","fri"]}`, ""},
	{"trigger", "cv.:1813", `{"condition":"trigger","id":["start","stop"]}`, ""},
	{"sun", "sun/condition.py:66-80", `{"condition":"sun","after":"sunset","after_offset":"-01:00:00","before":"sunrise"}`, ""},
	{"zone", "zone/condition.py:48-52", `{"condition":"zone","entity_id":"person.anna","zone":"zone.home"}`, ""},
}

// notOneAction are steps without exactly one key of ACTIONS_MAP: Core
// finds no action, or picks one by the table's order
// (helpers/config_validation.py:2219-2229 @cb180946f06).
var notOneAction = []kindCase{
	{"no key", "cv.:2221", `{"alias":"x"}`, "sequence[0]"},
	{"an empty step", "cv.:2221", `{}`, "sequence[0]"},
	{"an unknown key", "cv.:2221", `{"foo":1}`, "sequence[0]"},
	{"two keys", "cv.:2223-2228", `{"delay":5,"stop":"x"}`, "sequence[0]"},
	{"action and service", "cv.:2223-2228", `{"action":"light.turn_on","service":"light.turn_on","entity_id":"light.a"}`, "sequence[0]"},
	{"a condition with an action", "cv.:2223-2228", `{"condition":"state","entity_id":"light.a","state":"on","delay":1}`, "sequence[0]"},
}

// moreAccepted are accepted steps beyond one per kind: the other forms
// Core takes, so G2 walks them too.
var moreAccepted = []string{
	`{"condition":[` + cond + `]}`,
	`{"condition":"state","entity_id":"light.a","attribute":"brightness","state":100}`,
	`{"condition":"state","entity_id":"light.a","state":"on","for":{"minutes":5}}`,
	`{"condition":"state","entity_id":"light.a","state":"on","for":"00:05:00"}`,
	`{"condition":"time","weekday":"sat"}`,
	`{"condition":"trigger","id":"start"}`,
	`{"if":[{"or":[{"not":[` + cond + `]}]}],"then":[{"action":"input_boolean.turn_on","entity_id":"input_boolean.away"}]}`,
	`{"repeat":{"for_each":["a",1,"b"],"sequence":[` + svc + `]}}`,
	`{"repeat":{"while":[` + cond + `],"sequence":[{"delay":0.5}]}}`,
	`{"repeat":{"until":[` + cond + `],"sequence":[` + svc + `]}}`,
	`{"action":"switch.turn_on","target":{"entity_id":["switch.a","switch.b"]},"enabled":false}`,
	`{"action":"light.turn_on","target":{"entity_id":"light.a"},"data":{"effect":{"y":["z",1,true,null]}}}`,
	`{"stop":"Halt"}`,
}

// acceptedScripts are the whole scripts G1 accepts, whole-config keys
// included.
func acceptedScripts() []string {
	out := []string{
		`{"alias":"Evening","icon":"mdi:sofa","description":"Lights","mode":"queued","max":5,"max_exceeded":"silent","sequence":[` + svc + `]}`,
		`{"sequence":[]}`,
	}
	for _, kinds := range [][]kindCase{actionKinds, conditionKinds} {
		for _, k := range kinds {
			if k.place == "" {
				out = append(out, script(k.step))
			}
		}
	}
	for _, step := range moreAccepted {
		out = append(out, script(step))
	}
	return out
}

func TestScriptCheckKnowsEveryActionKey(t *testing.T) {
	t.Parallel()
	if len(actionKinds) != 21 || len(conditionKinds) != 11 {
		t.Fatalf("the tables hold %d actions and %d conditions; Core has 21 and 9 plus sun and zone", len(actionKinds), len(conditionKinds))
	}
	for _, group := range []struct {
		name  string
		kinds []kindCase
	}{{"action", actionKinds}, {"condition", conditionKinds}, {"step", notOneAction}} {
		for _, k := range group.kinds {
			t.Run(group.name+" "+k.key+" ("+k.core+")", func(t *testing.T) {
				t.Parallel()
				named, refusal := content.Script(json.RawMessage(script(k.step)))
				if k.place == "" {
					if refusal != nil {
						t.Fatalf("refused: %v", refusal)
					}
					// An unknown key beside the kind's own is refused.
					withUnknown := strings.Replace(k.step, "{", `{"unknown_key":1,`, 1)
					if _, refusal := content.Script(json.RawMessage(script(withUnknown))); refusal == nil || refusal.Place != "sequence[0].unknown_key" {
						t.Errorf("an unknown key in the step: refusal %v, want one at sequence[0].unknown_key", refusal)
					}
					return
				}
				if refusal == nil {
					t.Fatalf("accepted with %v", named)
				}
				if refusal.Place != k.place {
					t.Errorf("Place = %q, want %q (reason %q)", refusal.Place, k.place, refusal.Reason)
				}
			})
		}
	}
}

func TestScriptCheckRefusesAStepThatIsNotOneAction(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, step, place string
	}{
		{"a step that is a string", `"light.turn_on"`, "sequence[0]"},
		{"an unknown key in a nested step", `{"sequence":[{"foo":1}]}`, "sequence[0].sequence[0]"},
		{"an unknown key in a repeat", `{"repeat":{"count":1,"sequence":[],"foo":1}}`, "sequence[0].repeat.foo"},
		{"an unknown key in an option", `{"choose":[{"conditions":[],"sequence":[],"foo":1}]}`, "sequence[0].choose[0].foo"},
		{"an unknown key in a target", `{"action":"light.turn_on","target":{"entity_id":"light.a","area_id":"kitchen"}}`, "sequence[0].target.area_id"},
		{"an unknown key in a period", `{"delay":{"weeks":1}}`, "sequence[0].delay.weeks"},
		{"an unknown key in a condition of an if", `{"if":[{"condition":"zone","entity_id":"person.a","zone":"zone.home","foo":1}],"then":[]}`, "sequence[0].if[0].foo"},
		{"an unknown key in a logical condition", `{"if":[{"condition":"or","conditions":[],"foo":1}],"then":[]}`, "sequence[0].if[0].foo"},
		{"continue_on_error on a condition step", `{"condition":"trigger","id":"x","continue_on_error":true}`, "sequence[0].continue_on_error"},
		{"two ways of a repeat", `{"repeat":{"count":1,"while":[],"sequence":[]}}`, "sequence[0].repeat"},
		{"no way of a repeat", `{"repeat":{"sequence":[]}}`, "sequence[0].repeat"},
		{"a count that is not whole", `{"repeat":{"count":1.5,"sequence":[]}}`, "sequence[0].repeat.count"},
		{"a for_each item that is an object", `{"repeat":{"for_each":[{"a":1}],"sequence":[]}}`, "sequence[0].repeat.for_each[0]"},
		{"a sequence that is one step", `{"sequence":` + svc + `}`, "sequence[0].sequence"},
		{"metadata on a sequence", `{"sequence":[],"metadata":{}}`, "sequence[0].metadata"},
		{"an if without then", `{"if":[]}`, "sequence[0]"},
		{"a negative delay", `{"delay":-1}`, "sequence[0].delay"},
		{"a delay of words", `{"delay":"soon"}`, "sequence[0].delay"},
		{"a stop with a response", `{"stop":"x","response_variable":"r"}`, "sequence[0].response_variable"},
		{"enabled as a string", `{"delay":1,"enabled":"yes"}`, "sequence[0].enabled"},
		{"a shorthand template condition", `{"if":["true"],"then":[]}`, "sequence[0].if[0]"},
		{"a condition without its kind", `{"if":[{"entity_id":"light.a"}],"then":[]}`, "sequence[0].if[0]"},
		{"a condition platform", `{"condition":"sun.is_up"}`, "sequence[0].condition"},
		{"options of a platform", `{"condition":"zone","options":{"entity_id":"person.a","zone":"zone.home"}}`, "sequence[0].options"},
		{"and without conditions", `{"condition":"and"}`, "sequence[0]"},
		{"conditions under state", `{"condition":"state","conditions":[]}`, "sequence[0].condition"},
		{"a numeric_state with a template", `{"condition":"numeric_state","entity_id":"sensor.t","above":1,"value_template":"x"}`, "sequence[0].value_template"},
		{"a numeric_state without a bound", `{"condition":"numeric_state","entity_id":"sensor.t"}`, "sequence[0]"},
		{"a threshold of a light", `{"condition":"numeric_state","entity_id":"sensor.t","above":"light.a"}`, "sequence[0].above"},
		{"a threshold of words", `{"condition":"numeric_state","entity_id":"sensor.t","above":"ten"}`, "sequence[0].above"},
		{"a time of a light", `{"condition":"time","after":"light.a"}`, "sequence[0].after"},
		{"a time of words", `{"condition":"time","after":"noon"}`, "sequence[0].after"},
		{"a weekday that is not one", `{"condition":"time","weekday":["mon","holiday"]}`, "sequence[0].weekday[1]"},
		{"for with an attribute", `{"condition":"state","entity_id":"light.a","attribute":"x","state":"y","for":5}`, "sequence[0].for"},
		{"for with a state of an entity", `{"condition":"state","entity_id":"light.a","state":"input_select.mode","for":5}`, "sequence[0].for"},
		{"a number state without an attribute", `{"condition":"state","entity_id":"light.a","state":1}`, "sequence[0].state"},
		{"a match that is not one", `{"condition":"state","entity_id":"light.a","state":"on","match":"some"}`, "sequence[0].match"},
		{"a sun event that is not one", `{"condition":"sun","after":"noon"}`, "sequence[0].after"},
		{"a zone without its zone", `{"condition":"zone","entity_id":"person.a"}`, "sequence[0]"},
		{"a platform off the list in a wait", `{"wait_for_trigger":[{"trigger":"webhook","webhook_id":"x"}]}`, "sequence[0].wait_for_trigger[0].trigger"},
		{"a template timeout of a wait", `{"wait_for_trigger":[{"trigger":"homeassistant","event":"start"}],"timeout":"soon"}`, "sequence[0].timeout"},
		{"a wait that is one trigger", `{"wait_for_trigger":{"trigger":"homeassistant","event":"start"}}`, "sequence[0].wait_for_trigger"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assertRefusedAt(t, script(tc.step), tc.place)
		})
	}
}

func TestScriptCheckReadsServiceCallsByADR0008(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, step, place string
	}{
		{"a target of another domain", `{"action":"light.turn_on","entity_id":"switch.a"}`, "sequence[0].entity_id"},
		{"the generic call on a light", `{"action":"homeassistant.turn_on","target":{"entity_id":"light.a"}}`, "sequence[0].target.entity_id"},
		{"targets in target and beside it", `{"action":"light.turn_on","target":{"entity_id":"light.a"},"entity_id":"light.b"}`, "sequence[0].entity_id"},
		{"an entity_id in data", `{"action":"light.turn_on","target":{"entity_id":"light.a"},"data":{"entity_id":"light.b"}}`, `sequence[0].data["entity_id"]`},
		{"an area_id in data", `{"action":"light.turn_on","target":{"entity_id":"light.a"},"data":{"area_id":"kitchen"}}`, `sequence[0].data["area_id"]`},
		{"a label_id in data", `{"action":"light.turn_on","target":{"entity_id":"light.a"},"data":{"label_id":"x"}}`, `sequence[0].data["label_id"]`},
		// Core removes what an exclude block resolves to from the targets
		// (helpers/target.py:219-238 @7cabde12812): the run would act on
		// fewer entities than the check names.
		{"an exclude in data", `{"action":"light.turn_on","target":{"entity_id":"light.a"},"data":{"exclude":{"area_id":"kitchen"}}}`, `sequence[0].data["exclude"]`},
		{"an entity in a key of data", `{"action":"light.turn_on","target":{"entity_id":"light.a"},"data":{"x":"light.b"}}`, `sequence[0].data["x"]`},
		{"an entity deep in data", `{"action":"light.turn_on","target":{"entity_id":"light.a"},"data":{"effect":{"y":["z","lock.door"]}}}`, `sequence[0].data["effect"]["y"][1]`},
		{"an entity as a key of data", `{"action":"light.turn_on","target":{"entity_id":"light.a"},"data":{"light.b":1}}`, `sequence[0].data["light.b"]`},
		{"data that is not an object", `{"action":"light.turn_on","target":{"entity_id":"light.a"},"data":"x"}`, "sequence[0].data"},
		{"data by template", `{"action":"light.turn_on","target":{"entity_id":"light.a"},"data_template":{}}`, "sequence[0].data_template"},
		{"a response variable", `{"action":"light.turn_on","target":{"entity_id":"light.a"},"response_variable":"r"}`, "sequence[0].response_variable"},
		{"metadata", `{"action":"light.turn_on","target":{"entity_id":"light.a"},"metadata":{}}`, "sequence[0].metadata"},
		{"a target of an indirect domain", `{"action":"script.turn_on","entity_id":"script.x"}`, "sequence[0].entity_id"},
		{"a scene as a target", `{"action":"scene.turn_on","target":{"entity_id":["scene.x"]}}`, "sequence[0].target.entity_id[0]"},
		{"a shell command", `{"action":"shell_command.run","entity_id":"shell_command.run"}`, "sequence[0].action"},
		{"a restart", `{"action":"homeassistant.restart"}`, "sequence[0].action"},
		{"a reload", `{"service":"homeassistant.reload_all"}`, "sequence[0].service"},
		{"a service not on the table", `{"action":"light.toggle","entity_id":"light.a"}`, "sequence[0].action"},
		{"a service of an unknown integration", `{"action":"vacuum.send_command","entity_id":"vacuum.a","data":{"command":"x"}}`, "sequence[0].action"},
		{"no target", `{"action":"light.turn_on"}`, "sequence[0]"},
		{"a target without entities", `{"action":"light.turn_on","target":{}}`, "sequence[0]"},
		{"an empty list of targets", `{"action":"light.turn_on","entity_id":[]}`, "sequence[0].entity_id"},
		{"a service in upper case", `{"action":"Light.turn_on","entity_id":"light.a"}`, "sequence[0].action"},
		{"a service without a dot", `{"action":"light","entity_id":"light.a"}`, "sequence[0].action"},
		{"a registry id as a target", `{"action":"light.turn_on","entity_id":"0123456789abcdef"}`, "sequence[0].entity_id"},
		{"two targets in one string", `{"action":"light.turn_on","entity_id":"light.a,light.b"}`, "sequence[0].entity_id"},
		{"all as a target", `{"action":"light.turn_on","target":{"entity_id":"all"}}`, "sequence[0].target.entity_id"},
		{"a target that is a number", `{"action":"light.turn_on","entity_id":[1]}`, "sequence[0].entity_id[0]"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assertRefusedAt(t, script(tc.step), tc.place)
		})
	}
}

func TestScriptCheckRefusesWhatItCannotReadAtTheTop(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, script, place string
	}{
		{"a list", `[]`, ""},
		{"a blueprint", `{"use_blueprint":{"path":"x"},"sequence":[]}`, "use_blueprint"},
		{"variables", `{"variables":{"x":1},"sequence":[]}`, "variables"},
		{"fields", `{"fields":{},"sequence":[]}`, "fields"},
		{"trace", `{"trace":{},"sequence":[]}`, "trace"},
		{"another key", `{"id":"x","sequence":[]}`, "id"},
		{"no sequence", `{"alias":"x"}`, "sequence"},
		{"a sequence that is one step", `{"sequence":` + svc + `}`, "sequence"},
		{"a max of one", `{"max":1,"sequence":[]}`, "max"},
		{"a max that is not whole", `{"max":2.5,"sequence":[]}`, "max"},
		{"a mode that is not one", `{"mode":"once","sequence":[]}`, "mode"},
		{"a max_exceeded that is not one", `{"max_exceeded":"loud","sequence":[]}`, "max_exceeded"},
		{"an icon without a prefix", `{"icon":"sofa","sequence":[]}`, "icon"},
		{"an alias that is a number", `{"alias":1,"sequence":[]}`, "alias"},
		{"a template in the alias", `{"alias":"{{ x }}","sequence":[]}`, "alias"},
		{"a template in a key", script(`{"action":"light.turn_on","target":{"entity_id":"light.a"},"data":{"{% x %}":1}}`), `sequence[0].data["{% x %}"]`},
		{"a template in a refused key", `{"variables":{"x":"{# y #}"},"sequence":[]}`, "variables.x"},
		{"an entity in the description", `{"description":"light.a","sequence":[]}`, "description"},
		{"an entity in a trigger id", script(`{"condition":"trigger","id":"light.a"}`), "sequence[0].id"},
		{"an entity in for_each", script(`{"repeat":{"for_each":["light.a"],"sequence":[]}}`), "sequence[0].repeat.for_each[0]"},
		{"an entity in a stop", script(`{"stop":"light.a"}`), "sequence[0].stop"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assertRefusedAt(t, tc.script, tc.place)
		})
	}
}

func TestScriptCheckRefusesAKeyGivenTwice(t *testing.T) {
	t.Parallel()
	for _, s := range []string{
		`{"alias":"a","alias":"b","sequence":[]}`,
		script(`{"action":"light.turn_on","entity_id":"light.a","entity_id":"light.b"}`),
		script(`{"action":"light.turn_on","entity_id":"light.a","data":{"x":1,"x":2}}`),
	} {
		if _, refusal := content.Script(json.RawMessage(s)); refusal == nil {
			t.Errorf("accepted %s", s)
		}
	}
}

func TestScriptNamesEachEntityByItsClassAndFirstPlacePerUse(t *testing.T) {
	t.Parallel()
	s := `{"sequence":[
		{"delay":1},
		{"if":[{"condition":"state","entity_id":"binary_sensor.door","state":"off"}],"then":[{"action":"light.turn_on","target":{"entity_id":["light.a"]}}]},
		{"action":"light.turn_off","target":{"entity_id":["light.b","light.a"]}},
		{"choose":[{"conditions":[{"condition":"zone","entity_id":"person.anna","zone":"zone.home"},{"condition":"state","entity_id":"light.a","state":"on"}],"sequence":[{"action":"switch.turn_on","entity_id":"switch.fan"}]}]}
	]}`
	named, refusal := content.Script(json.RawMessage(s))
	if refusal != nil {
		t.Fatalf("refused: %v", refusal)
	}
	if want := []string{"light.a", "light.b", "switch.fan"}; !slices.Equal(named.Control, want) {
		t.Errorf("Control = %v, want %v", named.Control, want)
	}
	if want := []string{"binary_sensor.door", "light.a", "person.anna", "zone.home"}; !slices.Equal(named.Read, want) {
		t.Errorf("Read = %v, want %v", named.Read, want)
	}
	control := map[string]string{
		"light.a":    "sequence[1].then[0].target.entity_id[0]",
		"light.b":    "sequence[2].target.entity_id[0]",
		"switch.fan": "sequence[3].choose[0].sequence[0].entity_id",
	}
	read := map[string]string{
		"binary_sensor.door": "sequence[1].if[0].entity_id",
		"light.a":            "sequence[3].choose[0].conditions[1].entity_id",
		"person.anna":        "sequence[3].choose[0].conditions[0].entity_id",
		"zone.home":          "sequence[3].choose[0].conditions[0].zone",
	}
	if !maps.Equal(named.Places.Control, control) {
		t.Errorf("Places.Control = %v, want %v", named.Places.Control, control)
	}
	if !maps.Equal(named.Places.Read, read) {
		t.Errorf("Places.Read = %v, want %v", named.Places.Read, read)
	}
}

func TestNeverServiceHoldsForTheNeverList(t *testing.T) {
	t.Parallel()
	for service, want := range map[string]bool{
		"shell_command.run":           true,
		"python_script.x":             true,
		"pyscript.x":                  true,
		"command_line.x":              true,
		"hassio.addon_start":          true,
		"backup.create":               true,
		"homeassistant.restart":       true,
		"homeassistant.stop":          true,
		"homeassistant.reload_all":    true,
		"HomeAssistant.Reload_Core":   true,
		"homeassistant.turn_on":       false,
		"homeassistant.update_entity": false,
		"light.turn_on":               false,
		"shell.run":                   false,
	} {
		if got := content.NeverService(service); got != want {
			t.Errorf("NeverService(%q) = %v, want %v", service, got, want)
		}
	}
}

// TestScriptCheckFindsEveryTemplateAndEveryEntity replaces each string of
// every accepted fixture in turn. No position is listed by hand, so a key
// the check takes later is covered.
func TestScriptCheckFindsEveryTemplateAndEveryEntity(t *testing.T) {
	t.Parallel()
	const entity = "lock.front_door"
	for n, s := range acceptedScripts() {
		tree := decode(t, s)
		paths := stringPaths(tree, nil)
		if len(paths) == 0 {
			continue
		}
		for _, path := range paths {
			t.Run("fixture "+strconv.Itoa(n)+" at "+pathString(path), func(t *testing.T) {
				t.Parallel()
				withTemplate := encode(t, replaced(tree, path, "{{ x }}"))
				if named, refusal := content.Script(withTemplate); refusal == nil {
					t.Errorf("a template accepted: %s gave %v", withTemplate, named)
				} else {
					assertPlaceUnderATopKey(t, withTemplate, refusal)
				}
				withEntity := encode(t, replaced(tree, path, entity))
				named, refusal := content.Script(withEntity)
				if refusal != nil {
					assertPlaceUnderATopKey(t, withEntity, refusal)
					return
				}
				if !slices.Contains(named.Control, entity) && !slices.Contains(named.Read, entity) {
					t.Errorf("an entity neither refused nor named: %s gave %+v", withEntity, named)
				}
				if named.Places.Control[entity] == "" && named.Places.Read[entity] == "" {
					t.Errorf("no place for %s in %+v", entity, named.Places)
				}
			})
		}
	}
}

func assertRefusedAt(t *testing.T, s, place string) {
	t.Helper()
	named, refusal := content.Script(json.RawMessage(s))
	if refusal == nil {
		t.Fatalf("accepted %s with %+v", s, named)
	}
	if refusal.Place != place {
		t.Errorf("Place = %q, want %q (reason %q)", refusal.Place, place, refusal.Reason)
	}
	if refusal.Reason == "" {
		t.Error("Reason is empty")
	}
	if named.Control != nil || named.Read != nil {
		t.Errorf("entities named alongside a refusal: %+v", named)
	}
}

// assertPlaceUnderATopKey holds the gate's reading of a place: it starts
// with the top-level key it lies under, cut at the first [ or .
func assertPlaceUnderATopKey(t *testing.T, s []byte, refusal *content.Refusal) {
	t.Helper()
	var top map[string]json.RawMessage
	if err := json.Unmarshal(s, &top); err != nil {
		t.Fatal(err)
	}
	key, _, _ := strings.Cut(refusal.Place, "[")
	key, _, _ = strings.Cut(key, ".")
	if _, ok := top[key]; !ok {
		t.Errorf("the place %q does not start with a top-level key of %s", refusal.Place, s)
	}
}

// node is wire-decoded JSON before type-dispatch: an object, a list, a
// string, a json.Number, a boolean or nil.
type node = any

func decode(t *testing.T, s string) node {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()
	var v node
	if err := dec.Decode(&v); err != nil {
		t.Fatalf("decode %s: %v", s, err)
	}
	return v
}

func encode(t *testing.T, v node) json.RawMessage {
	t.Helper()
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		t.Fatal(err)
	}
	return bytes.TrimSpace(buf.Bytes())
}

// stringPaths are the paths to every string value under v; a step of a
// path is a string key or an int index.
func stringPaths(v node, at []node) [][]node {
	var out [][]node
	switch v := v.(type) {
	case string:
		out = append(out, slices.Clone(at))
	case map[string]node:
		for _, key := range slices.Sorted(maps.Keys(v)) {
			out = append(out, stringPaths(v[key], append(slices.Clone(at), key))...)
		}
	case []node:
		for i, item := range v {
			out = append(out, stringPaths(item, append(slices.Clone(at), i))...)
		}
	}
	return out
}

// replaced is a copy of v with the value at path set to s.
func replaced(v node, path []node, s string) node {
	if len(path) == 0 {
		return s
	}
	switch v := v.(type) {
	case map[string]node:
		out := maps.Clone(v)
		key, _ := path[0].(string)
		out[key] = replaced(v[key], path[1:], s)
		return out
	case []node:
		out := slices.Clone(v)
		i, _ := path[0].(int)
		out[i] = replaced(v[i], path[1:], s)
		return out
	}
	return v
}

func pathString(path []node) string {
	var b strings.Builder
	for _, step := range path {
		switch step := step.(type) {
		case string:
			b.WriteString("/" + step)
		case int:
			b.WriteString("/" + strconv.Itoa(step))
		}
	}
	return b.String()
}

// A state Core may read as an entity id, but not of the form the check
// reads — longer than its bound, or with a digit of another script — is
// refused, not passed as a literal no rule decides.
func TestScriptCheckRefusesAStateCoreMayReadAsAnUnreadEntity(t *testing.T) {
	t.Parallel()
	for _, state := range []string{"input_text." + strings.Repeat("a", 129), "input_text.١"} {
		config, _ := json.Marshal(map[string]any{"sequence": []any{
			map[string]any{"condition": "state", "entity_id": "light.a", "state": state},
			map[string]any{"action": "light.turn_on", "target": map[string]any{"entity_id": "light.a"}},
		}})
		if named, r := content.Script(config); r == nil {
			t.Errorf("%q passed: %+v", state, named)
		}
	}
}

// G3: the catalogue lets one tool of R3 restart Core (ADR 0018, decision
// 6); configuration that acts still cannot, whether as a script or an
// automation, and it is refused as on the Never floor, not merely as a
// service the check does not know.
func TestAScriptStillCannotRestart(t *testing.T) {
	t.Parallel()
	const never = "ha-airlock never calls this service, whatever the rules say"
	for _, step := range []string{`{"action":"homeassistant.restart"}`, `{"service":"homeassistant.restart","data":{"safe_mode":false}}`} {
		if _, refusal := content.Script(json.RawMessage(script(step))); refusal == nil || refusal.Reason != never {
			t.Errorf("script %s: %+v", step, refusal)
		}
		automation := `{"alias":"A","triggers":[{"trigger":"homeassistant","event":"start"}],"actions":[` + step + `]}`
		if _, refusal := content.Automation(json.RawMessage(automation)); refusal == nil || refusal.Reason != never {
			t.Errorf("automation %s: %+v", step, refusal)
		}
	}
}

// G3 of ADR 0019: the catalogue lets a tool of R3 start, stop and restart
// an App and install an update (decision 4); configuration that acts
// still cannot, and it is refused as on the Never floor, not merely as a
// service the check does not know.
func TestAScriptStillCannotStartAnApp(t *testing.T) {
	t.Parallel()
	const never = "ha-airlock never calls this service, whatever the rules say"
	for _, step := range []string{
		`{"action":"hassio.app_start","data":{"app":"core_mosquitto"}}`,
		`{"action":"hassio.app_stop","data":{"app":"core_mosquitto"}}`,
		`{"action":"hassio.app_restart","data":{"app":"core_mosquitto"}}`,
		`{"action":"hassio.app_stdin","data":{"app":"core_mosquitto","input":"x"}}`,
		`{"action":"update.install","target":{"entity_id":"update.mosquitto_update"}}`,
	} {
		if _, refusal := content.Script(json.RawMessage(script(step))); refusal == nil || refusal.Reason != never {
			t.Errorf("script %s: %+v", step, refusal)
		}
		automation := `{"alias":"A","triggers":[{"trigger":"homeassistant","event":"start"}],"actions":[` + step + `]}`
		if _, refusal := content.Automation(json.RawMessage(automation)); refusal == nil || refusal.Reason != never {
			t.Errorf("automation %s: %+v", step, refusal)
		}
	}
}

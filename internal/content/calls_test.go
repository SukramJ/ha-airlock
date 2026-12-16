// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package content_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/content"
)

// reads are the four reads of a script or an automation, each with the
// one that returns calls, applied to steps.
var reads = []struct {
	name           string
	plain, calling func(json.RawMessage) (content.Named, *content.Refusal)
	wrap           func(steps ...string) string
	places         string // the top key the steps stand under
}{
	{"script", content.Script, content.ScriptCalling, script, "sequence"},
	{"running script", content.RunningScript, content.RunningScriptCalling, script, "sequence"},
	{"automation", content.Automation, content.AutomationCalling, automationOf, "actions"},
	{"running automation", content.RunningAutomation, content.RunningAutomationCalling, automationOf, "actions"},
}

// automationOf wraps steps into an automation that is otherwise accepted.
func automationOf(steps ...string) string {
	return `{"alias":"Evening","triggers":[{"trigger":"homeassistant","event":"start"}],"actions":[` + strings.Join(steps, ",") + `]}`
}

// calls are a step of every followed call, with the call each is read as.
var calls = []struct {
	step string
	call content.Call
}{
	{`{"action":"script.turn_on","target":{"entity_id":"script.b"}}`, content.Call{Entity: "script.b", Service: "script.turn_on", Place: "[0].target.entity_id"}},
	{`{"action":"scene.turn_on","entity_id":"scene.evening"}`, content.Call{Entity: "scene.evening", Service: "scene.turn_on", Place: "[0].entity_id"}},
	{`{"scene":"scene.evening","alias":"Evening","enabled":true,"continue_on_error":false}`, content.Call{Entity: "scene.evening", Service: "scene.turn_on", Place: "[0].scene"}},
	{`{"action":"automation.trigger","target":{"entity_id":"automation.c"},"data":{}}`, content.Call{Entity: "automation.c", Service: "automation.trigger", Place: "[0].target.entity_id"}},
	{`{"action":"automation.turn_on","target":{"entity_id":"automation.c"}}`, content.Call{Entity: "automation.c", Service: "automation.turn_on", Place: "[0].target.entity_id"}},
	{`{"service":"automation.turn_off","entity_id":["automation.c"]}`, content.Call{Entity: "automation.c", Service: "automation.turn_off", Place: "[0].entity_id[0]"}},
}

// A read that does not return calls refuses every call of a scene, a
// script or an automation as before ADR 0029, for the reason that the
// configuration it calls is not read: an old caller of Script or
// Automation cannot let a call through unread. The check bites on the
// indirect line of targetDomain and on the scene step's refusal.
func TestScriptWithoutCallsOptionStillRefusesIndirectTargets(t *testing.T) {
	t.Parallel()
	for _, r := range reads {
		for _, c := range calls {
			t.Run(r.name+" "+c.call.Service+" "+c.call.Place, func(t *testing.T) {
				t.Parallel()
				named, refusal := r.plain(json.RawMessage(r.wrap(c.step)))
				if refusal == nil {
					t.Fatalf("accepted %s with %+v", c.step, named)
				}
				if want := r.places + c.call.Place; refusal.Place != want {
					t.Errorf("Place = %q, want %q", refusal.Place, want)
				}
				if !strings.Contains(refusal.Reason, "configuration") {
					t.Errorf("Reason = %q, want that the configuration it acts through is not read", refusal.Reason)
				}
			})
		}
	}
}

// A read that returns calls names each followed call, and the called
// entity for control: the gate decides it as its own tool would, then
// reads what it does (ADR 0029, N1 and N6).
func TestCallingReadsReturnEveryFollowedCall(t *testing.T) {
	t.Parallel()
	for _, r := range reads {
		for _, c := range calls {
			t.Run(r.name+" "+c.call.Service+" "+c.call.Place, func(t *testing.T) {
				t.Parallel()
				named, refusal := r.calling(json.RawMessage(r.wrap(c.step)))
				if refusal != nil {
					t.Fatalf("refused %s: %v", c.step, refusal)
				}
				want := c.call
				want.Place = r.places + want.Place
				if !reflect.DeepEqual(named.Calls, []content.Call{want}) {
					t.Errorf("Calls = %+v, want %+v", named.Calls, want)
				}
				if !reflect.DeepEqual(named.Control, []string{want.Entity}) || named.Places.Control[want.Entity] != want.Place {
					t.Errorf("Control = %v at %v, want %s at %s", named.Control, named.Places.Control, want.Entity, want.Place)
				}
			})
		}
	}
}

// The calls are one per entity and service, at the first place, sorted
// by entity and service, beside the entities the rest of the script acts
// on.
func TestCallingReadsReturnEachCallOnceSorted(t *testing.T) {
	t.Parallel()
	s := script(
		`{"action":"script.turn_on","target":{"entity_id":["script.z","script.b"]}}`,
		`{"scene":"scene.evening"}`,
		`{"if":[`+cond+`],"then":[{"action":"script.turn_on","entity_id":"script.b"}]}`,
		`{"action":"automation.turn_off","entity_id":"automation.c"}`,
		`{"action":"automation.trigger","entity_id":"automation.c"}`,
		svc,
	)
	named, refusal := content.ScriptCalling(json.RawMessage(s))
	if refusal != nil {
		t.Fatal(refusal)
	}
	want := []content.Call{
		{Entity: "automation.c", Service: "automation.trigger", Place: "sequence[4].entity_id"},
		{Entity: "automation.c", Service: "automation.turn_off", Place: "sequence[3].entity_id"},
		{Entity: "scene.evening", Service: "scene.turn_on", Place: "sequence[1].scene"},
		{Entity: "script.b", Service: "script.turn_on", Place: "sequence[0].target.entity_id[1]"},
		{Entity: "script.z", Service: "script.turn_on", Place: "sequence[0].target.entity_id[0]"},
	}
	if !reflect.DeepEqual(named.Calls, want) {
		t.Errorf("Calls =\n%+v\nwant\n%+v", named.Calls, want)
	}
	if control := []string{"automation.c", "light.a", "scene.evening", "script.b", "script.z"}; !reflect.DeepEqual(named.Control, control) {
		t.Errorf("Control = %v, want %v", named.Control, control)
	}
}

// What a call cannot be followed through stays refused in a read that
// returns calls: data, which would change what the call does beyond the
// configuration read (N2); a service the run tools do not call; a
// script's own service, named by its unique id; a target of another
// domain; a scene step that names no single scene.
func TestCallingReadsRefuseWhatACallCannotBeFollowedThrough(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, step, place string
	}{
		{"variables", `{"action":"script.turn_on","target":{"entity_id":"script.b"},"data":{"variables":{"x":1}}}`, `sequence[0].data["variables"]`},
		{"skip_condition", `{"action":"automation.trigger","entity_id":"automation.c","data":{"skip_condition":false}}`, `sequence[0].data["skip_condition"]`},
		{"stop_actions", `{"action":"automation.turn_off","entity_id":"automation.c","data":{"stop_actions":true}}`, `sequence[0].data["stop_actions"]`},
		{"transition", `{"action":"scene.turn_on","entity_id":"scene.evening","data":{"transition":2}}`, `sequence[0].data["transition"]`},
		{"data that is not an object", `{"action":"script.turn_on","entity_id":"script.b","data":[]}`, "sequence[0].data"},
		{"a script's own service", `{"action":"script.b","data":{}}`, "sequence[0]"},
		{"a script's own service with a target", `{"action":"script.b","entity_id":"script.b"}`, "sequence[0].entity_id"},
		{"a service the run tools do not call", `{"action":"script.toggle","entity_id":"script.b"}`, "sequence[0].entity_id"},
		{"scene.apply", `{"action":"scene.apply","entity_id":"scene.evening"}`, "sequence[0].entity_id"},
		{"a target of another domain", `{"action":"script.turn_on","entity_id":"automation.c"}`, "sequence[0].entity_id"},
		{"a group", `{"action":"group.set","entity_id":"group.all"}`, "sequence[0].entity_id"},
		{"a scene step of another domain", `{"scene":"script.b"}`, "sequence[0].scene"},
		{"a scene step of a list", `{"scene":["scene.evening"]}`, "sequence[0].scene"},
		{"a scene step of a registry id", `{"scene":"0123456789abcdef"}`, "sequence[0].scene"},
		{"a scene step with data", `{"scene":"scene.evening","data":{"transition":2}}`, "sequence[0].data"},
		{"a scene step by template", `{"scene":"{{ 'scene.evening' }}"}`, "sequence[0].scene"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			named, refusal := content.ScriptCalling(json.RawMessage(script(tc.step)))
			if refusal == nil {
				t.Fatalf("accepted %s with %+v", tc.step, named)
			}
			if refusal.Place != tc.place {
				t.Errorf("Place = %q, want %q (reason %q)", refusal.Place, tc.place, refusal.Reason)
			}
			if named.Control != nil || named.Calls != nil {
				t.Errorf("entities named alongside a refusal: %+v", named)
			}
		})
	}
}

// The followed services are the run tools' (ADR 0027's rule, by which a
// service joins when a tool calls it); the table is a copy.
func TestCalledServicesIsACopy(t *testing.T) {
	t.Parallel()
	got := content.CalledServices()
	got[0] = "lock.unlock"
	if content.CalledServices()[0] == "lock.unlock" {
		t.Error("a caller changed the check's table")
	}
}

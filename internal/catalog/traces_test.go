// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
)

// answeringCore answers every command and every REST GET with the one
// answer it holds, and records what was sent.
type answeringCore struct {
	answer string
	sent   []string
}

func (c *answeringCore) Call(_ context.Context, command string, _, out any) error {
	c.sent = append(c.sent, command)
	return json.Unmarshal([]byte(c.answer), out)
}

func (c *answeringCore) Do(_ context.Context, method, path, key string, _, out any) error {
	c.sent = append(c.sent, method+" "+path+" "+key)
	return json.Unmarshal([]byte(c.answer), out)
}

func (*answeringCore) Text(context.Context, string, string, catalog.Query) (catalog.Text, error) {
	return catalog.Text{}, errors.New("no text endpoint here")
}

// runAnswered runs the tool against a core that answers with answer.
func runAnswered(t *testing.T, name, args, answer string) (string, *answeringCore) {
	t.Helper()
	tool, ok := catalog.Lookup(name)
	if !ok {
		t.Fatalf("no tool %s", name)
	}
	core := &answeringCore{answer: answer}
	out, err := tool.Handler(context.Background(), declared(t, name, core, false), json.RawMessage(args))
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return string(out), core
}

const runArgs = `{"domain":"automation","item_id":"evening","run_id":"0123456789abcdef0123456789abcdef"}`

// A trace as Core's extended form holds it (components/trace/models.py:132-173,
// helpers/trace.py:107-124): a secret in the configuration, the context, a
// changed variable, a call's data, the state a condition read, a stop's
// text, under a result key nobody listed and as a choice that is text.
const secretTrace = `{
 "run_id":"0123456789abcdef0123456789abcdef","domain":"automation","item_id":"evening","state":"stopped",
 "script_execution":"finished","timestamp":{"start":"2026-12-18T08:00:00+00:00","finish":"2026-12-18T08:00:01+00:00"},
 "last_step":"action/1","trigger":"state of input_boolean.x",
 "config":{"actions":[{"action":"notify.x","data":{"message":"sec-config"}}]},
 "blueprint_inputs":{"token":"sec-blueprint"},
 "context":{"id":"sec-context","user_id":"sec-user"},
 "trace":{
  "trigger/0":[{"path":"trigger/0","timestamp":"2026-12-18T08:00:00.1+00:00","changed_variables":{"trigger":{"to_state":{"state":"sec-variable"}}}}],
  "condition/0":[{"path":"condition/0","timestamp":"2026-12-18T08:00:00.2+00:00","result":{"result":true,"entities":["text.pw"]}}],
  "condition/0/entity_id/0":[{"path":"condition/0/entity_id/0","timestamp":"2026-12-18T08:00:00.3+00:00","result":{"result":true,"state":"sec-state","wanted_state":"sec-wanted"}}],
  "action/0":[{"path":"action/0","timestamp":"2026-12-18T08:00:00.4+00:00","child_id":{"domain":"script","item_id":"inner","run_id":"fedcba9876543210fedcba9876543210"},
   "result":{"params":{"domain":"notify","service":"x","service_data":{"message":"sec-data"},"target":{"entity_id":["notify.sec"]}},"running_script":false,"choice":"sec-choice","stop":"sec-stop","unknown":"sec-unknown"}}],
  "action/1":[{"path":"action/1","timestamp":"2026-12-18T08:00:00.5+00:00","result":{"choice":2,"delay":1.5,"done":true,"timeout":null},"template_errors":["sec-template"]}]
 }
}`

// A trace leaves rebuilt from a closed list of keys, each of its type
// (ADR 0035, T2): of the steps only the path, the time, the run started
// and of the result whether a condition held, the branch and
// which service was called. The configuration, the context, the
// variables, a call's data and target, a state read and every key not
// listed are left out and counted. The control: what is listed leaves.
func TestATraceLeavesOnlyItsDeclaredKeys(t *testing.T) {
	t.Parallel()
	out, core := runAnswered(t, "trace_get", runArgs, secretTrace)
	if len(core.sent) != 1 || core.sent[0] != "trace/get" {
		t.Fatalf("sent %v", core.sent)
	}
	if strings.Contains(out, "sec-") {
		t.Fatalf("a secret left: %s", out)
	}
	var got struct {
		RunID string `json:"run_id"`
		Steps []struct {
			Path   string          `json:"path"`
			Child  json.RawMessage `json:"child"`
			Result map[string]any  `json:"result"`
		} `json:"steps"`
		Omitted   int  `json:"omitted"`
		Truncated bool `json:"truncated"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	if got.RunID != "0123456789abcdef0123456789abcdef" || len(got.Steps) != 5 || got.Truncated {
		t.Fatalf("the trace: %s", out)
	}
	// config, blueprint_inputs, context; changed_variables; entities;
	// state, wanted_state; service_data, target, choice, stop, unknown;
	// delay, a null timeout, template_errors.
	if got.Omitted != 15 {
		t.Errorf("omitted %d, want 15: %s", got.Omitted, out)
	}
	call, last := got.Steps[3], got.Steps[4]
	if call.Path != "action/0" || !strings.Contains(string(call.Child), `"item_id":"inner"`) ||
		!strings.Contains(out, `"params":{"domain":"notify","service":"x"}`) || call.Result["running_script"] != false {
		t.Errorf("the call's step: %+v", call)
	}
	if _, null := last.Result["timeout"]; last.Result["choice"] != float64(2) || last.Result["done"] != true || null || last.Result["delay"] != nil {
		t.Errorf("the last step: %+v", last)
	}
	if got.Steps[1].Result["result"] != true {
		t.Errorf("the condition: %+v", got.Steps[1])
	}
}

// A trace's error, its trigger and a step's error are free text that can
// quote a value (helpers/validation_errors.py:299): each leaves through
// the log redactor (ADR 0035, T3); an error strictly, as it can state a
// value unquoted, a text's tried password among them (text/strings.json:57-63).
// The control: an entity id in the trigger stays, as in a log line.
func TestATraceErrorLeavesAsLogText(t *testing.T) {
	t.Parallel()
	trace := `{"run_id":"0123456789abcdef0123456789abcdef","domain":"automation","item_id":"evening","state":"stopped",
	 "script_execution":"error","timestamp":{"start":null,"finish":null},"last_step":"action/0",
	 "error":"expected str for dictionary value @ data['note']. Got 'sec-one'",
	 "trigger":"state of input_boolean.x",
	 "trace":{"action/0":[{"path":"action/0","timestamp":"t","error":"Invalid value 'sec-two' for light.kitchen"}],
	  "action/1":[{"path":"action/1","timestamp":"u","error":"Value sec-three for text.pw is too long"}]}}`
	out, _ := runAnswered(t, "trace_get", runArgs, trace)
	if strings.Contains(out, "sec-") || !strings.Contains(out, `"trigger":"state of input_boolean.x"`) {
		t.Fatalf("the trace: %s", out)
	}
}

// trace_list leaves with the keys Core states for a run, its error and
// trigger as log text (ADR 0035, T4); a key Core adds is left out. The
// control: the run's id and state leave.
func TestTraceListLeavesOnlyItsTypedKeys(t *testing.T) {
	t.Parallel()
	list := `[{"run_id":"0123456789abcdef0123456789abcdef","domain":"automation","item_id":"evening","state":"stopped",
	 "script_execution":"error","timestamp":{"start":"s","finish":"f"},"last_step":"action/0",
	 "error":"Error rendering 'sec-one'","trigger":"time pattern","added":"sec-two"}]`
	out, core := runAnswered(t, "trace_list", `{"domain":"automation"}`, list)
	if len(core.sent) != 1 || core.sent[0] != "trace/list" {
		t.Fatalf("sent %v", core.sent)
	}
	if strings.Contains(out, "sec-") || !strings.Contains(out, `"run_id":"0123456789abcdef0123456789abcdef"`) ||
		!strings.Contains(out, `"state":"stopped"`) {
		t.Fatalf("the list: %s", out)
	}
}

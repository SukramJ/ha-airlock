// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"unicode/utf8"

	"github.com/SukramJ/ha-airlock/internal/redact"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// A trace is rebuilt from what Core states it holds, never passed on: Core
// redacts nothing in it (no redaction in components/trace or
// helpers/trace.py at core 4bd327bcfb7), and its extended form holds the
// configuration as it ran, every variable that changed at a step, the
// state a condition read and the data of every call
// (components/trace/models.py:132-138, helpers/trace.py:107-124,
// helpers/script.py:1320-1323, helpers/condition/conditions.py:277, :289).
// What leaves says which path ran, where it stopped and with which error;
// what stands at a path is the configuration's read, which the content
// rules decide (ADR 0035).
const (
	// traceMostSteps bounds the steps of one trace.
	traceMostSteps = 300
	// traceTextMost is where a free text of a trace is cut, in bytes, as a
	// log line is (ADR 0022, decision 1).
	traceTextMost = 2000
)

var (
	// runIDShape is a run's id: random_uuid_hex (components/trace/models.py:90,
	// util/uuid.py:7-13).
	runIDShape = regexp.MustCompile(`^[0-9a-f]{32}$`)
	// tracePathShape is a step's path in a configuration: its keys and
	// indices joined by "/" (helpers/trace.py:223-228).
	tracePathShape = regexp.MustCompile(`^[a-z_]+(?:/[a-z0-9_]+)*$`)
	// choiceWords are the branches a choose or an if step states besides an
	// option's index (helpers/script.py:1020, :1032, :1077, :1083).
	choiceWords = map[string]bool{"default": true, "then": true, "else": true}
	// traceFlags are the results that are a boolean (helpers/script.py:816,
	// :931, :1062, :1320-1323, :1459-1471, :1486; helpers/condition/tracing.py:62-71).
	// A delay is left out: it can be a template's rendered value
	// (helpers/script.py:1436-1438, :1453-1462).
	traceFlags = []string{"result", "enabled", "done", "timeout", "running_script"}
)

// traceSummary is one run as trace/list states it
// (components/trace/models.py:158-173; an automation adds trigger,
// components/automation/trace.py:48). Error and trigger are free text and
// leave through the log redactor.
type traceSummary struct {
	RunID           string         `json:"run_id"`
	Domain          string         `json:"domain"`
	ItemID          string         `json:"item_id"`
	State           string         `json:"state"`
	ScriptExecution *string        `json:"script_execution"`
	Timestamp       traceTimestamp `json:"timestamp"`
	LastStep        *string        `json:"last_step"`
	NotTriggered    bool           `json:"not_triggered,omitempty"`
	Error           *string        `json:"error,omitempty"`
	Trigger         *string        `json:"trigger,omitempty"`
}

// traceTimestamp is when a run started and finished, as Core encodes it.
type traceTimestamp struct {
	Start  *string `json:"start"`
	Finish *string `json:"finish"`
}

// clean passes the summary's free text through the log redactor and drops
// a last step that is no path; it returns how many parts it replaced.
func (s *traceSummary) clean() int {
	n := cleanTraceError(s.Error) + cleanTraceText(s.Trigger)
	if s.LastStep != nil && !isTracePath(*s.LastStep) {
		s.LastStep = nil
		n++
	}
	return n
}

// cleanTraceText replaces in place what can quote a configured value, cut
// at traceTextMost; it returns how many parts it replaced.
func cleanTraceText(text *string) int {
	if text == nil {
		return 0
	}
	clean, n := redact.LogText("", cutText(*text, traceTextMost))
	*text = clean
	return n
}

// cleanTraceError is cleanTraceText for an error, strictly: an error is
// the exception's text (helpers/trace.py:120, components/trace/models.py:173),
// which can state a value without quoting it, as a text's tried value
// ("Value {value} for {entity_id} is too long", components/text/strings.json:57-63).
func cleanTraceError(text *string) int {
	if text == nil {
		return 0
	}
	clean, n := redact.StrictText(cutText(*text, traceTextMost))
	*text = clean
	return n
}

// cutText cuts s at most bytes, on a rune boundary.
func cutText(s string, most int) string {
	if len(s) <= most {
		return s
	}
	cut := most
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut]
}

// traceListArgs reads the domain and, where given, the item of a trace
// tool's arguments.
func traceListArgs(args json.RawMessage) (map[string]string, error) {
	in := struct {
		Domain string  `json:"domain"`
		ItemID *string `json:"item_id"`
	}{}
	if err := decodeArgs(args, &in); err != nil {
		return nil, err
	}
	if in.Domain != "automation" && in.Domain != "script" {
		return nil, errors.New("domain must be automation or script")
	}
	params := map[string]string{"domain": in.Domain}
	if in.ItemID != nil {
		if !itemIDShape.MatchString(*in.ItemID) {
			return nil, errors.New("item_id must be the id of an automation or script")
		}
		params["item_id"] = *in.ItemID
	}
	return params, nil
}

// traceList reads the summaries of automation or script runs.
func traceList() Tool {
	return Tool{
		Name:  "trace_list",
		Title: "List automation and script traces",
		Description: "Returns summaries of the stored runs of automations or scripts: when a run started and " +
			"finished, how it ended, the step it ended at, and its error and trigger with every quoted value " +
			"replaced. Optionally for one automation or script; item_id is its id, not its entity." + localOnlyNote,
		Tier: R0, LocalOnly: true, Cleans: true,
		Class: rules.Diagnose, Subjects: Subjects{Source: SourceNone},
		Endpoints: []Endpoint{Command("trace/list")},
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "domain": {"type": "string", "enum": ["automation", "script"]},
    "item_id": {"type": "string", "pattern": "^[A-Za-z0-9_]{1,128}$", "description": "The id of one automation or script. All of the domain if left out."}
  },
  "required": ["domain"],
  "additionalProperties": false
}`),
		Handler: func(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
			params, err := traceListArgs(args)
			if err != nil {
				return nil, err
			}
			var runs []traceSummary
			if err := core.Call(ctx, "trace/list", params, &runs); err != nil {
				return nil, fmt.Errorf("trace/list: %w", err)
			}
			if runs == nil {
				runs = []traceSummary{}
			}
			redactions := 0
			for i := range runs {
				redactions += runs[i].clean()
			}
			return encodeResult(struct {
				Runs       []traceSummary `json:"runs"`
				Redactions int            `json:"redactions"`
			}{runs, redactions})
		},
	}
}

// traceStep is one step of a trace as it leaves.
type traceStep struct {
	Path      string         `json:"path"`
	Timestamp string         `json:"timestamp"`
	Error     *string        `json:"error,omitempty"`
	Child     *traceChild    `json:"child,omitempty"`
	Result    map[string]any `json:"result,omitempty"` //nolint:revive // the kept results, each of the type traceResult checked
}

// traceChild is the run a step started (helpers/trace.py:109-115).
type traceChild struct {
	Domain string `json:"domain"`
	ItemID string `json:"item_id"`
	RunID  string `json:"run_id"`
}

// traceElement is a step as Core sends it (helpers/trace.py:107-124). Its
// other keys are read only to be counted as left out.
type traceElement struct {
	Path      string                     `json:"path"`
	Timestamp string                     `json:"timestamp"`
	ChildID   *traceChild                `json:"child_id"`
	Error     *string                    `json:"error"`
	Result    map[string]json.RawMessage `json:"result"`
}

// traceElementKept are the keys of an element that leave, rebuilt.
var traceElementKept = map[string]bool{"path": true, "timestamp": true, "child_id": true, "error": true, "result": true}

// traceResult keeps of a step's result the keys of a closed list, each
// only of the type named; it returns them and how many it left out.
func traceResult(raw map[string]json.RawMessage) (kept map[string]any, omitted int) { //nolint:revive // the kept values are of the types checked here
	kept = map[string]any{}
	for key, value := range raw {
		switch {
		case string(value) == "null":
			omitted++
		case slices.Contains(traceFlags, key):
			var b bool
			if json.Unmarshal(value, &b) != nil {
				omitted++
				continue
			}
			kept[key] = b
		case key == "choice":
			var index int
			var word string
			switch {
			case json.Unmarshal(value, &index) == nil && index >= 0:
				kept[key] = index
			case json.Unmarshal(value, &word) == nil && choiceWords[word]:
				kept[key] = word
			default:
				omitted++
			}
		case key == "params":
			// Of a call only which service it was: its data and target
			// carry the values (helpers/script.py:1320-1323).
			var params map[string]json.RawMessage
			if json.Unmarshal(value, &params) != nil {
				omitted++
				continue
			}
			call := map[string]string{}
			for name, v := range params {
				var s string
				if (name == "domain" || name == "service") && json.Unmarshal(v, &s) == nil && domainShape.MatchString(s) {
					call[name] = s
					continue
				}
				omitted++
			}
			if len(call) > 0 {
				kept[key] = call
			}
		default:
			omitted++
		}
	}
	if len(kept) == 0 {
		return nil, omitted
	}
	return kept, omitted
}

// rebuildTrace makes the trace that leaves from Core's extended trace.
func rebuildTrace(raw map[string]json.RawMessage) (json.RawMessage, error) {
	var summary traceSummary
	short, err := json.Marshal(raw)
	if err != nil {
		return nil, fmt.Errorf("encode trace: %w", err)
	}
	if err := json.Unmarshal(short, &summary); err != nil {
		return nil, fmt.Errorf("decode trace: %w", err)
	}
	redactions := summary.clean()
	omitted := 0
	for key := range raw {
		switch key {
		case "run_id", "domain", "item_id", "state", "script_execution", "timestamp", "last_step", "not_triggered", "error", "trigger", "trace":
		default:
			// config, blueprint_inputs, context and any key Core adds.
			omitted++
		}
	}
	var paths map[string][]json.RawMessage
	if t, ok := raw["trace"]; ok {
		if err := json.Unmarshal(t, &paths); err != nil {
			return nil, fmt.Errorf("decode the steps: %w", err)
		}
	}
	steps := []traceStep{}
	for _, elements := range paths {
		for _, e := range elements {
			var el traceElement
			if err := json.Unmarshal(e, &el); err != nil || !isTracePath(el.Path) {
				omitted++
				continue
			}
			var keys map[string]json.RawMessage
			if err := json.Unmarshal(e, &keys); err != nil {
				return nil, fmt.Errorf("decode a step: %w", err)
			}
			for key := range keys {
				if !traceElementKept[key] {
					// changed_variables, template_errors and any key Core adds.
					omitted++
				}
			}
			step := traceStep{Path: el.Path, Timestamp: el.Timestamp, Error: el.Error}
			redactions += cleanTraceError(step.Error)
			if c := el.ChildID; c != nil {
				if (c.Domain == "automation" || c.Domain == "script") && itemIDShape.MatchString(c.ItemID) && runIDShape.MatchString(c.RunID) {
					step.Child = c
				} else {
					omitted++
				}
			}
			var n int
			step.Result, n = traceResult(el.Result)
			omitted += n
			steps = append(steps, step)
		}
	}
	slices.SortFunc(steps, func(a, b traceStep) int {
		return cmp.Or(cmp.Compare(a.Timestamp, b.Timestamp), cmp.Compare(a.Path, b.Path))
	})
	truncated := len(steps) > traceMostSteps
	if truncated {
		steps = steps[:traceMostSteps]
	}
	return encodeResult(struct {
		traceSummary
		Steps      []traceStep `json:"steps"`
		Omitted    int         `json:"omitted"`
		Redactions int         `json:"redactions"`
		Truncated  bool        `json:"truncated"`
	}{summary, steps, omitted, redactions, truncated})
}

// traceGet reads one run of an automation or script, rebuilt.
func traceGet() Tool {
	return Tool{
		Name:  "trace_get",
		Title: "Read an automation or script trace",
		Description: "Returns one stored run of an automation or script, as trace_list names it: how it ended, " +
			"and its steps in order with the path each ran at, its error with every quoted value replaced, the " +
			"run it started, and of its result only whether a condition held, the branch chosen, and " +
			"which service a step called; the trigger and whether a condition held can tell about any entity. The configuration, variables, states read and the data of calls are " +
			"left out and counted in omitted; read the configuration with automation_get or script_get. At " +
			"most 300 steps, then truncated is set." + localOnlyNote,
		Tier: R0, LocalOnly: true, Cleans: true,
		Class: rules.Diagnose, Subjects: Subjects{Source: SourceNone},
		Endpoints: []Endpoint{Command("trace/get")},
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "domain": {"type": "string", "enum": ["automation", "script"]},
    "item_id": {"type": "string", "pattern": "^[A-Za-z0-9_]{1,128}$", "description": "The id of the automation or script, as trace_list states it; not its entity."},
    "run_id": {"type": "string", "pattern": "^[0-9a-f]{32}$", "description": "The run, as trace_list states it."}
  },
  "required": ["domain", "item_id", "run_id"],
  "additionalProperties": false
}`),
		Handler: func(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
			in := struct {
				Domain string `json:"domain"`
				ItemID string `json:"item_id"`
				RunID  string `json:"run_id"`
			}{}
			if err := decodeArgs(args, &in); err != nil {
				return nil, err
			}
			switch {
			case in.Domain != "automation" && in.Domain != "script":
				return nil, errors.New("domain must be automation or script")
			case !itemIDShape.MatchString(in.ItemID):
				return nil, errors.New("item_id must be the id of an automation or script")
			case !runIDShape.MatchString(in.RunID):
				return nil, errors.New("run_id must be a run's id as trace_list states it")
			}
			// trace/get takes exactly these three (components/trace/websocket_api.py:48-56),
			// as the frontend sends them (src/data/trace.ts:172-183).
			var trace map[string]json.RawMessage
			if err := core.Call(ctx, "trace/get", map[string]string{"domain": in.Domain, "item_id": in.ItemID, "run_id": in.RunID}, &trace); err != nil {
				return nil, fmt.Errorf("trace/get: %w", err)
			}
			return rebuildTrace(trace)
		},
	}
}

// encodeResult encodes a tool's rebuilt answer.
func encodeResult(v any) (json.RawMessage, error) { //nolint:revive // a rebuilt answer of any tool: any is the encoding/json contract
	out, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("encode result: %w", err)
	}
	return out, nil
}

// isTracePath reports whether s is a step's path of at most 512 bytes.
func isTracePath(s string) bool {
	return len(s) <= 512 && tracePathShape.MatchString(s)
}

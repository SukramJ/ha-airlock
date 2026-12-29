// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/phrase"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// forecastCases are calls of every kind the preflight decides: run, wait
// for an approval, and stop at each of its steps.
var forecastCases = []struct {
	name, tool, args string
	// set is the rule set; nil means changeRules.
	set []rules.Rule
}{
	{name: "allow", tool: "probe_R0", args: `{}`},
	{name: "ask", tool: "light_turn_on", args: kitchenOn},
	{name: "no match", tool: "light_turn_on", args: `{"entity_id":"light.cellar"}`},
	{name: "denied by a rule", tool: "light_turn_on", args: kitchenOn, set: with(changeRules(), rules.Deny, rules.Control)},
	{name: "group", tool: "switch_turn_on", args: `{"entity_id":"switch.all_lights"}`},
	{name: "own App", tool: "switch_turn_on", args: `{"entity_id":"switch.ha_airlock"}`},
	{name: "wrong domain", tool: "switch_turn_on", args: kitchenOn},
	{name: "unknown tool", tool: "no_such_tool", args: `{}`},
	{name: "change asks", tool: "helper_set", args: setGuest},
	{name: "change of an object no rule opens", tool: "helper_set", args: `{"entity_id":"input_boolean.private","name":"x"}`},
	{
		name: "change whose plan fails", tool: "helper_drop", args: `{"entity_id":"light.kitchen"}`,
		set: with(changeRules(), rules.Ask, rules.Configure(string(catalog.KindHelper))),
	},
	{name: "creation", tool: "helper_new", args: `{"name":"New"}`},
	// A plan of the catalogue: it reads the label registry through the
	// forecast's Core.
	{
		name: "catalogue plan", tool: "label_create", args: `{"name":"Fresh"}`,
		set: with(changeRules(), rules.Ask, rules.Configure(string(catalog.KindLabel))),
	},
}

// The forecast is compared with the record of the call itself, made right
// after it: a forecast that took another path than the call would differ
// in the decision, the rules or the refusal.
func TestWhatIfForeseesWhatTheCallRecords(t *testing.T) {
	t.Parallel()
	for i, tc := range forecastCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f, _ := changing(t, changeRules())
			set := tc.set
			if set == nil {
				set = changeRules()
			}
			f.rules.put(set)
			principal := &gate.Principal{Client: fmt.Sprintf("client-%d", i), Profile: rules.ProfileLocal}
			caller := rules.Caller{Client: principal.Client, Profile: principal.Profile}

			forecast := f.gate.WhatIf(context.Background(), set, "h", caller, tc.tool, json.RawMessage(tc.args))
			out := f.call(t, principal, tc.tool, tc.args)
			records := f.records(t)
			record := records[len(records)-1]

			if got, _ := record["decision"].(string); forecast.Decision != got {
				t.Errorf("decision: forecast %q, call %q", forecast.Decision, got)
			}
			if got := recordedRules(record); !slices.Equal(forecast.Rules, got) {
				t.Errorf("rules: forecast %v, call %v", forecast.Rules, got)
			}
			result, _ := record["result"].(string)
			switch {
			case forecast.Stopped:
				if forecast.Result != result || forecast.Message != out.Message {
					t.Errorf("refusal: forecast %q / %q, call %q / %q", forecast.Result, forecast.Message, result, out.Message)
				}
			case forecast.NeedsApproval:
				if result != "waiting for approval" {
					t.Errorf("forecast says the call waits for approval; the call recorded %q", result)
				}
			default:
				if !strings.HasPrefix(result, "ok:") {
					t.Errorf("forecast says the call runs; the call recorded %q", result)
				}
			}
		})
	}
}

func recordedRules(record map[string]any) []string {
	list, _ := record["rules"].([]any)
	out := make([]string, 0, len(list))
	for _, r := range list {
		s, _ := r.(string)
		out = append(out, s)
	}
	return out
}

// Each case asserts its path, so that the comparison above cannot pass by
// two paths that are both wrong in the same way.
func TestWhatIfReportsEachPath(t *testing.T) {
	t.Parallel()
	f, _ := changing(t, changeRules())
	caller := rules.Caller{Client: "client-a", Profile: rules.ProfileLocal}
	foresee := func(tool, args string) gate.Forecast {
		return f.gate.WhatIf(context.Background(), changeRules(), "h", caller, tool, json.RawMessage(args))
	}

	if got := foresee("probe_R0", `{}`); got.Stopped || got.NeedsApproval || got.Verdict.Effect != rules.Allow {
		t.Errorf("allowed read: %+v", got)
	}
	if got := foresee("light_turn_on", kitchenOn); got.Stopped || !got.NeedsApproval || got.Verdict.Effect != rules.Ask {
		t.Errorf("control that asks: %+v", got)
	}
	if got := foresee("light_turn_on", `{"entity_id":"light.cellar"}`); !got.Stopped || !got.Verdict.NoMatch {
		t.Errorf("control no rule opens: %+v", got)
	}
	if got := foresee("switch_turn_on", `{"entity_id":"switch.ha_airlock"}`); !got.Stopped || got.Decision != "own_app" {
		t.Errorf("the App's own switch: %+v", got)
	}
	if got := foresee("helper_set", setGuest); got.Stopped || !got.NeedsApproval || got.Object != "input_boolean.guest" {
		t.Errorf("change: %+v", got)
	}
	// The forecast decides by the set it is given, not by the stored one.
	denied := with(changeRules(), rules.Deny, rules.Control)
	if got := f.gate.WhatIf(context.Background(), denied, "h", caller, "light_turn_on", json.RawMessage(kitchenOn)); !got.Stopped ||
		got.Decision != "deny" {
		t.Errorf("control under a set that denies it: %+v", got)
	}
	if got := foresee("no_such_tool", `{}`); !got.Stopped || got.Decision != "unknown_tool" || got.Verdict.Effect != "" {
		t.Errorf("unknown tool: %+v", got)
	}
	if got := f.gate.WhatIf(context.Background(), changeRules(), "h", rules.Caller{Profile: rules.ProfileLocal}, "probe_R0", nil); !got.Stopped ||
		got.Decision != "unauthenticated" {
		t.Errorf("caller without a client: %+v", got)
	}
}

func TestWhatIfRunsNothing(t *testing.T) {
	t.Parallel()
	f, h := changing(t, changeRules())
	caller := rules.Caller{Client: localClient.Client, Profile: localClient.Profile}
	// One more forecast than the client may make calls per minute.
	for range 61 {
		f.gate.WhatIf(context.Background(), changeRules(), "h", caller, "probe_R0", json.RawMessage(`{}`))
	}
	for _, tc := range forecastCases {
		f.gate.WhatIf(context.Background(), changeRules(), "h", caller, tc.tool, json.RawMessage(tc.args))
	}

	if records := f.records(t); len(records) != 0 {
		t.Errorf("forecasts wrote %d audit records", len(records))
	}
	for tier, runs := range f.runs {
		if n := runs.Load(); n != 0 {
			t.Errorf("tool of tier %s ran %d times", tier, n)
		}
	}
	if pending := f.approvals.Pending(); len(pending) != 0 {
		t.Errorf("forecasts parked %d calls", len(pending))
	}
	if calls := f.home.called(); len(calls) != 0 {
		t.Errorf("forecasts called services: %v", calls)
	}
	if list := f.journal.List(); len(list) != 0 {
		t.Errorf("forecasts recorded %d changes", len(list))
	}
	if got := h.state("input_boolean.guest"); got != `{"name":"Guests"}` {
		t.Errorf("helper changed to %s", got)
	}
	// The allowance is untouched: the call after the forecasts runs.
	if out := f.call(t, localClient, "probe_R0", `{}`); !out.Allowed {
		t.Errorf("a call after the forecasts was refused: %s", out.Message)
	}
}

func TestWhatIfWhileHaltedStillDecides(t *testing.T) {
	t.Parallel()
	f, _ := changing(t, changeRules())
	f.halted.Store(true)
	got := f.gate.WhatIf(context.Background(), changeRules(), "h", rules.Caller{Client: "client-a", Profile: rules.ProfileLocal},
		"light_turn_on", json.RawMessage(kitchenOn))
	if !got.Halted || got.Stopped || got.Verdict.Effect != rules.Ask {
		t.Errorf("forecast while halted: %+v", got)
	}
}

// writingPlan is a change whose plan writes to Home Assistant, which a plan
// must not: the forecast's Core refuses it.
func writingPlan() catalog.Tool {
	return catalog.Tool{
		Name: "helper_sneak", Tier: catalog.R2, Kind: catalog.KindHelper, Class: rules.Configure(string(catalog.KindHelper)),
		Subjects: catalog.Subjects{Source: catalog.SourceCreated, Creates: "input_boolean"},
		// It declares the write, so that what refuses it is that a plan
		// only reads, not that the write is undeclared.
		Endpoints: []catalog.Endpoint{catalog.Command("input_boolean/update")},
		Revert: func(context.Context, catalog.Core, catalog.Recorded) (catalog.Change, error) {
			return catalog.Change{}, errors.New("no way back")
		},
		Plan: func(ctx context.Context, core catalog.Core, _ json.RawMessage) (catalog.Change, error) {
			if err := core.Call(ctx, "input_boolean/update", map[string]string{"input_boolean_id": "guest"}, nil); err != nil {
				return catalog.Change{}, err
			}
			return catalog.Change{Sentence: phrase.Sentence{Form: phrase.Run, Object: "sneak"}, After: json.RawMessage(`{}`), Apply: func(context.Context, catalog.Core) (string, json.RawMessage, error) {
				return "", nil, errors.New("not reached")
			}}, nil
		},
	}
}

func TestWhatIfSendsHomeAssistantOnlyReads(t *testing.T) {
	t.Parallel()
	f := newFixture(t, changeRules(), writingPlan())
	got := f.gate.WhatIf(context.Background(), changeRules(), "h", rules.Caller{Client: "client-a", Profile: rules.ProfileLocal},
		"helper_sneak", json.RawMessage(`{"name":"x"}`))
	// The plan's own connection refuses the write first; the forecast's
	// Core would refuse it after.
	if !got.Stopped || !strings.Contains(got.Result, "input_boolean/update (a plan only reads)") {
		t.Errorf("forecast of a plan that writes: %+v", got)
	}
	f.home.mu.Lock()
	sent := slices.Clone(f.home.commands)
	f.home.mu.Unlock()
	if slices.Contains(sent, "input_boolean/update") {
		t.Errorf("the forecast sent a write to Home Assistant: %v", sent)
	}
}

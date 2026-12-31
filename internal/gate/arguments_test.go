// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate_test

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// The approval of an App action is one App's. Two texts that name two Apps,
// under the field and under the same name in another case or twice under the
// field, would have one key and be read as two Apps: neither waits, and
// neither runs. The control is the plain call, which waits and runs.
func TestAnAppActionNamesOneAppInOneWay(t *testing.T) {
	t.Parallel()
	for _, tool := range []string{"app_start", "app_stop", "app_restart"} {
		for name, texts := range map[string][2]string{
			"another case": {`{"App":"core_mosquitto","app":"core_samba"}`, `{"app":"core_samba","App":"core_mosquitto"}`},
			"twice":        {`{"app":"core_mosquitto","app":"core_samba"}`, `{"app":"core_samba","app":"core_samba"}`},
		} {
			t.Run(tool+" "+name, func(t *testing.T) {
				t.Parallel()
				f := appFixture(t, with(nil, rules.Ask, rules.SystemApp), startApp)
				f.home.devices = append(f.home.devices, map[string]any{
					"id": "samba", "identifiers": [][]string{{"hassio", "core_samba"}}, "labels": []string{}, "model": "Home Assistant App",
				})
				if out := f.call(t, localClient, tool, texts[0]); out.Waiting {
					t.Errorf("%s waits for the owner", texts[0])
					f.decide(t, true)
				}
				if out := f.call(t, localClient, tool, texts[1]); out.Allowed || len(f.home.called()) != 0 {
					t.Errorf("%s ran: %v", texts[1], f.home.called())
				}
				if r := lastRecord(t, &f); r["decision"] != "invalid_arguments" {
					t.Errorf("record = %v", r)
				}
				if out := f.call(t, localClient, tool, `{"app":"core_samba"}`); !out.Waiting {
					t.Fatalf("control: %+v", out)
				}
				f.decide(t, true)
				f.call(t, localClient, tool, `{"app":"core_samba"}`)
				if called := f.home.called(); len(called) != 1 || !strings.Contains(called[0], `"app":"core_samba"`) {
					t.Fatalf("control: Home Assistant was sent %v", called)
				}
			})
		}
	}
}

// Every tool of the catalogue is held to it, whatever reads its arguments:
// a name given twice, at any depth, or one the tool declares in another
// spelling stops the call before the rules and before Home Assistant is read.
func TestEveryToolRefusesArgumentsThatCanBeReadInTwoWays(t *testing.T) {
	t.Parallel()
	f := newFixture(t, with(nil, rules.Allow, rules.Read, rules.Diagnose, rules.Control))
	f.gate.SetLimit(rules.ProfileLocal, 1<<20)
	tools := catalog.All()
	for i := range tools {
		tool := &tools[i]
		var schema struct {
			Properties map[string]json.RawMessage `json:"properties"`
		}
		if err := json.Unmarshal(tool.InputSchema, &schema); err != nil {
			t.Fatalf("%s: %v", tool.Name, err)
		}
		names := slices.Sorted(maps.Keys(schema.Properties))
		calls := []string{`{"none":"a","none":"b"}`, `{"none":[{"deep":{"a":1,"a":2}}]}`}
		for _, name := range names {
			if err := tool.CheckArguments(json.RawMessage(`{"` + name + `":"a"}`)); err != nil {
				t.Errorf("control: %s takes no %s: %v", tool.Name, name, err)
			}
			for _, other := range []string{strings.ToUpper(name[:1]) + name[1:], strings.ToUpper(name), "_" + name} {
				both := `{"` + name + `":"a","` + other + `":"b"}`
				for _, args := range []string{both, `{"` + other + `":"a"}`} {
					if tool.CheckArguments(json.RawMessage(args)) == nil {
						t.Errorf("%s takes %s", tool.Name, args)
					}
				}
				calls = append(calls[:2], both)
			}
		}
		for _, args := range calls {
			out := f.call(t, localClient, tool.Name, args)
			if out.Allowed || out.Waiting || !strings.Contains(out.Message, "invalid arguments: ") {
				t.Errorf("%s %s: %+v", tool.Name, args, out)
			}
		}
	}
	for _, r := range f.records(t) {
		if r["decision"] != "invalid_arguments" {
			t.Errorf("record = %v", r)
		}
	}
	if len(f.home.commands) != 0 {
		t.Errorf("Home Assistant was asked %d times, first %s", len(f.home.commands), f.home.commands[0])
	}
}

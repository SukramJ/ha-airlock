// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// modeHome is the test's Home Assistant whose text.pin states a mode.
type modeHome struct {
	*home
	mode string
}

func (h modeHome) Call(ctx context.Context, command string, params, out any) error {
	if command != "get_states" {
		return h.home.Call(ctx, command, params, out)
	}
	if h.failing[command] {
		return h.home.Call(ctx, command, params, out)
	}
	return json.Unmarshal([]byte(`[{"entity_id":"text.pin","state":"","attributes":{"mode":"`+h.mode+`"}}]`), out)
}

// The value a client tries to set on a text is on record only once the
// text is known to be in text mode: a call stopped before that keeps the
// entity and hides the value, for it may be a password (ADR 0033). The
// control: a text in text mode, whose value stands in the record and in
// the request the owner is shown.
func TestTheValueTriedOnATextIsRecordedOnlyOnceItsModeIsText(t *testing.T) {
	t.Parallel()
	const tried = "zQpassw0rdzQ"
	args := `{"entity_id":"text.pin","value":"` + tried + `"}`
	pin := append(defaultRules(), rules.Rule{
		ID: "pin", Enabled: true, Clients: localOnly, Subject: rules.Selector{Entities: []string{"text.pin"}},
		Classes: []rules.Class{rules.Control}, Effect: rules.Ask,
	})
	for name, c := range map[string]struct {
		args, mode, decision string
		shown                bool
		change               func(*gate.Config)
		before               func(*fixture)
	}{
		"text mode":          {args, "text", "ask", true, nil, nil},
		"password mode":      {args, "password", "ask", false, nil, nil},
		"halted":             {args, "text", "halted", false, nil, func(f *fixture) { f.halted.Store(true) }},
		"rules broken":       {args, "text", "rules_broken", false, nil, func(f *fixture) { f.rules.broken.Store(true) }},
		"no rule":            {args, "text", "deny", false, nil, func(f *fixture) { f.rules.put(defaultRules()) }},
		"own App not known":  {args, "text", "own_app_unknown", false, func(cfg *gate.Config) { cfg.App = "" }, nil},
		"registries gone":    {args, "text", "unresolved", false, nil, func(f *fixture) { f.home.failing["config/device_registry/list"] = true }},
		"an unknown key":     {`{"entity_id":"text.pin","value":"` + tried + `","x":1}`, "text", "invalid_arguments", false, nil, nil},
		"a refused value":    {`{"entity_id":"text.pin","value":"` + tried + `\\"}`, "text", "invalid_arguments", false, nil, nil},
		"another case's key": {`{"entity_id":"text.pin","Value":"` + tried + `"}`, "text", "invalid_arguments", false, nil, nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newChangedFixture(t, nil, func(cfg *gate.Config) {
				h, _ := cfg.Core.(*home)
				h.labels["text.pin"] = nil
				h.modes = map[string]string{"text.pin": c.mode}
				cfg.Core = modeHome{home: h, mode: c.mode}
				if c.change != nil {
					c.change(cfg)
				}
			}, pin)
			if c.before != nil {
				c.before(&f)
			}

			f.call(t, localClient, "text_set_value", c.args)

			r := lastRecord(t, &f)
			if r["decision"] != c.decision {
				t.Fatalf("record = %v, want the decision %s", r, c.decision)
			}
			if args := fmt.Sprint(r["arguments"]); !strings.Contains(args, "text.pin") {
				t.Errorf("the record does not name the entity: %s", args)
			}
			text, err := os.ReadFile(f.auditPath)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Contains(string(text), tried); got != c.shown {
				t.Errorf("the value tried is on record: %t, want %t: %s", got, c.shown, text)
			}
			if pending := f.approvals.Pending(); c.shown && (len(pending) != 1 || !strings.Contains(string(pending[0].Arguments), tried)) {
				t.Errorf("the owner is not shown the value: %+v", pending)
			}
		})
	}
}

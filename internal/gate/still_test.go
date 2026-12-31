// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate_test

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// meanwhile is Home Assistant where something happens while it answers the
// first command after it was armed: after the call was let in, and before
// it writes.
type meanwhile struct {
	catalog.Core
	armed atomic.Bool
	does  func()
}

func (m *meanwhile) Call(ctx context.Context, command string, params, out any) error { //nolint:revive // the interface's
	if m.armed.CompareAndSwap(true, false) {
		m.does()
	}
	return m.Core.Call(ctx, command, params, out) //nolint:wrapcheck // a stand-in
}

// A call that was let in sends no write once tool calls are halted, its
// client's access ended or another rule set is in force: that is looked at
// again directly before the first request that writes, for a call a rule
// allows, one approved by a click, a change of configuration and a system
// action alike. The control is the same call with nothing happening.
func TestACallAlreadyLetInWritesNothingOnceItMayNoLongerRun(t *testing.T) {
	t.Parallel()
	set := append(with(nil, rules.Ask, rules.SystemApp, rules.Configure(string(catalog.KindLabel))), rules.Rule{
		ID: "kitchen", Enabled: true, Subject: rules.Selector{Entities: []string{"light.kitchen"}}, Classes: []rules.Class{rules.Control}, Effect: rules.Allow,
	}, rules.Rule{
		ID: "hall", Enabled: true, Subject: rules.Selector{Entities: []string{"light.hall"}}, Classes: []rules.Class{rules.Control}, Effect: rules.Ask,
	})
	type cause struct {
		does             func(f *fixture, granted *atomic.Bool)
		decision, result string
	}
	for tool, call := range map[string]struct {
		name, args string
		asks       bool
	}{
		"allowed":              {"light_turn_on", `{"entity_id":"light.kitchen"}`, false},
		"approved":             {"light_turn_on", `{"entity_id":"light.hall"}`, true},
		"an App":               {"app_start", `{"app":"core_samba"}`, true},
		"configuration change": {"label_update", `{"label_id":"other","name":"New"}`, true},
	} {
		for what, c := range map[string]cause{
			"nothing":       {func(*fixture, *atomic.Bool) {}, "", "ok"},
			"halted":        {func(f *fixture, _ *atomic.Bool) { f.halted.Store(true) }, "halted", "refused: tool calls were halted"},
			"access ended":  {func(_ *fixture, granted *atomic.Bool) { granted.Store(false) }, "unauthenticated", "refused: the client's access ended"},
			"other rules":   {func(f *fixture, _ *atomic.Bool) { f.rules.put(set[:1]) }, "", "refused: the rules changed"},
			"rules broken":  {func(f *fixture, _ *atomic.Bool) { f.rules.broken.Store(true) }, "rules_broken", "refused: the rules"},
			"same rules":    {func(f *fixture, _ *atomic.Bool) { f.rules.put(append([]rules.Rule{}, set...)) }, "", "ok"},
			"released soon": {func(f *fixture, _ *atomic.Bool) { f.halted.Store(true); f.halted.Store(false) }, "", "ok"},
		} {
			t.Run(tool+", "+what, func(t *testing.T) {
				t.Parallel()
				var granted atomic.Bool
				granted.Store(true)
				var f fixture
				core := &meanwhile{does: func() { c.does(&f, &granted) }}
				f = newChangedFixture(t, nil, func(cfg *gate.Config) {
					core.Core, cfg.Core = cfg.Core, core
					cfg.Granted = func(string) bool { return granted.Load() }
				}, set)
				if call.asks {
					if out := f.call(t, localClient, call.name, call.args); !out.Waiting {
						t.Fatalf("the call does not wait: %+v", out)
					}
					f.decide(t, true)
				}
				core.armed.Store(true)
				out := f.call(t, localClient, call.name, call.args)

				runs := c.result == "ok"
				if sent := len(f.home.called()) + len(f.home.updates); out.Allowed != runs || (sent != 0) != runs {
					t.Errorf("%d writes were sent, allowed %t: %s", sent, out.Allowed, out.Message)
				}
				r := lastRecord(t, &f)
				if result, _ := r["result"].(string); !strings.HasPrefix(result, c.result) || r["intent"] == nil || c.decision != "" && r["decision"] != c.decision {
					t.Errorf("record = %v", r)
				}
				if made := f.journal.List(); !runs && call.name == "label_update" && (len(made) != 1 || !strings.Contains(made[0].Failed, "nothing was written")) {
					t.Errorf("the journal does not say that nothing was written: %+v", made)
				}
			})
		}
	}
}

// A gate that cannot tell whether a client still has access writes nothing.
func TestAGateThatCannotAskForTheAccessWritesNothing(t *testing.T) {
	t.Parallel()
	f := newChangedFixture(t, nil, func(cfg *gate.Config) { cfg.Granted = nil }, with(nil, rules.Allow, rules.Control))
	if out := f.call(t, localClient, "light_turn_on", `{"entity_id":"light.kitchen"}`); out.Allowed || len(f.home.called()) != 0 {
		t.Fatalf("sent %v: %+v", f.home.called(), out)
	}
}

// A call that was let in before tool calls were halted, or its client's
// access ended, is not left waiting for the owner afterwards: what waited
// was withdrawn then, and a call that parks later is told the same. The
// control is the same call with nothing happening, which waits.
func TestACallParkedAfterAHaltOrTheEndOfItsAccessDoesNotWait(t *testing.T) {
	t.Parallel()
	for what, c := range map[string]struct {
		does     func(f *fixture, granted *atomic.Bool)
		decision string
	}{
		"nothing":      {func(*fixture, *atomic.Bool) {}, "ask"},
		"halted":       {func(f *fixture, _ *atomic.Bool) { f.halted.Store(true) }, "halted"},
		"access ended": {func(_ *fixture, granted *atomic.Bool) { granted.Store(false) }, "unauthenticated"},
	} {
		var granted atomic.Bool
		granted.Store(true)
		var f fixture
		core := &meanwhile{does: func() { c.does(&f, &granted) }}
		f = newChangedFixture(t, nil, func(cfg *gate.Config) {
			core.Core, cfg.Core = cfg.Core, core
			cfg.Granted = func(string) bool { return granted.Load() }
		}, with(nil, rules.Ask, rules.Control))
		core.armed.Store(true)
		out := f.call(t, localClient, "light_turn_on", `{"entity_id":"light.kitchen"}`)
		if waits := c.decision == "ask"; out.Waiting != waits || (len(f.approvals.Pending()) == 1) != waits {
			t.Errorf("%s: waiting %t, %d put before the owner: %s", what, out.Waiting, len(f.approvals.Pending()), out.Message)
		}
		if r := lastRecord(t, &f); r["decision"] != c.decision {
			t.Errorf("%s: record = %v", what, r)
		}
	}
}

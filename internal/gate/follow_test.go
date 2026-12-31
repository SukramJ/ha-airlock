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
	"github.com/SukramJ/ha-airlock/internal/content"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/hacore"
)

// scriptsCore is a Home Assistant of scripts only, each of Core's script
// integration, by object id: what each runs. It counts the scripts read.
type scriptsCore struct {
	scripts map[string]string
	read    []string
}

func (c *scriptsCore) Call(_ context.Context, command string, params, out any) error { //nolint:revive // the catalog.Core contract
	if command == "config/entity_registry/list" {
		return json.Unmarshal([]byte(`[{"entity_id":"script.renamed","platform":"script","unique_id":"wiper"}]`), out)
	}
	id := params.(map[string]string)["entity_id"]
	key, _ := strings.CutPrefix(id, "script.")
	config, ok := c.scripts[key]
	if !ok {
		return &hacore.CommandError{Code: "not_found"}
	}
	switch command {
	case "config/entity_registry/get":
		return json.Unmarshal([]byte(`{"platform":"script"}`), out)
	case "script/config":
		c.read = append(c.read, id)
		return json.Unmarshal([]byte(`{"config":`+config+`}`), out)
	}
	return fmt.Errorf("unknown command %s", command)
}

func (*scriptsCore) Do(context.Context, string, string, string, any, any) error { //nolint:revive // the catalog.Core contract
	return errors.New("no REST")
}

func (*scriptsCore) Text(context.Context, string, string, catalog.Query) (catalog.Text, error) {
	return catalog.Text{}, errors.New("no REST")
}

// calling is a script that turns light.<own> on and calls each of next.
func calling(own string, next ...string) string {
	steps := make([]string, 0, 1+len(next))
	steps = append(steps, `{"action":"light.turn_on","target":{"entity_id":"light.`+own+`"}}`)
	for _, n := range next {
		steps = append(steps, `{"action":"script.turn_on","target":{"entity_id":"script.`+n+`"}}`)
	}
	return `{"alias":"` + own + `","sequence":[` + strings.Join(steps, ",") + `]}`
}

// call is a script's call of script.<to>.
func call(to string) content.Call {
	return content.Call{Entity: "script." + to, Service: "script.turn_on", Place: "sequence[1].target.entity_id"}
}

// Following calls stops where Core would run without bound or where the
// gate would read without bound (ADR 0029, N4 and N5): a script that calls
// back into one on its path is a cycle, and the run is not read whole; so
// is a chain deeper than four calls and a set past sixteen scripts. The
// controls: a script reached twice by two paths that do not loop (a
// diamond) is read once and is no cycle; a chain of exactly four calls is
// read whole; so are sixteen scripts.
func TestFollowStopsAtACycleAndAtTheBound(t *testing.T) {
	t.Parallel()
	chain := func(n int) map[string]string {
		out := map[string]string{}
		for i := 1; i <= n; i++ {
			next := []string{}
			if i < n {
				next = append(next, fmt.Sprintf("s%d", i+1))
			}
			out[fmt.Sprintf("s%d", i)] = calling(fmt.Sprintf("s%d", i), next...)
		}
		return out
	}
	wide := func(n int) map[string]string {
		out := map[string]string{}
		for i := 1; i <= n; i++ {
			out[fmt.Sprintf("s%d", i)] = calling(fmt.Sprintf("s%d", i))
		}
		return out
	}
	wideCalls := func(n int) []content.Call {
		var calls []content.Call
		for i := 1; i <= n; i++ {
			calls = append(calls, call(fmt.Sprintf("s%d", i)))
		}
		return calls
	}
	for name, c := range map[string]struct {
		root    string
		scripts map[string]string
		calls   []content.Call
		stopped string
		members int
	}{
		"cycle back to the root": {"script.a", map[string]string{"b": calling("b", "a"), "a": calling("a", "b")}, []content.Call{call("b")}, "script.a calls script.b calls script.a, a cycle", 0},
		"cycle among callees":    {"script.a", map[string]string{"b": calling("b", "c"), "c": calling("c", "b")}, []content.Call{call("b")}, "script.a calls script.b calls script.c calls script.b, a cycle", 0},
		"self call written":      {"script.a", map[string]string{"a": calling("a")}, []content.Call{call("a")}, "script.a calls script.a, a cycle", 0},
		"diamond":                {"script.a", map[string]string{"b": calling("b", "d"), "c": calling("c", "d"), "d": calling("d")}, []content.Call{call("b"), call("c")}, "", 3},
		"four deep":              {"script.a", chain(4), []content.Call{call("s1")}, "", 4},
		"five deep":              {"script.a", chain(5), []content.Call{call("s1")}, "script.s5 is called deeper than 4 calls", 0},
		// A callee that cannot be read whole does not hide one read after
		// it: a service of the Never list there still refuses the run.
		"never behind unread": {"script.a", map[string]string{
			"b": `{"alias":"b","sequence":[{"action":"light.turn_on","target":{"entity_id":"{{ 'light.b' }}"}}]}`,
			"z": `{"alias":"z","sequence":[{"action":"shell_command.wipe"}]}`,
		}, []content.Call{call("b"), call("z")}, "script.z: sequence[0].action: shell_command.wipe", 0},
		"sixteen":   {"script.a", wide(16), wideCalls(16), "", 16},
		"seventeen": {"script.a", wide(17), wideCalls(17), "script.s17 is called past 16 called scenes, scripts and automations", 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			core := &scriptsCore{scripts: c.scripts}
			members, called, stopped, err := gate.FollowCalls(context.Background(), core, c.root, c.calls)
			if err != nil {
				t.Fatal(err)
			}
			if stopped != c.stopped {
				t.Fatalf("stopped %q, want %q", stopped, c.stopped)
			}
			if c.stopped == "" {
				// What was read whole: every script's light and every
				// script called, each read once.
				lights := slices.DeleteFunc(slices.Clone(members), func(m string) bool { return !strings.HasPrefix(m, "light.") })
				if len(lights) != c.members || len(called) != c.members || len(core.read) != c.members {
					t.Fatalf("lights %v, called %v, read %v", lights, called, core.read)
				}
			}
		})
	}
}

// The Never list is looked for behind a script that is itself not read
// whole: in every script and automation it names in call position, and
// behind those, within the bound of following. The controls: nothing of
// the list behind it, and one named that Home Assistant does not hold, wait
// as before.
func TestTheNeverListIsLookedForBehindAnUnreadScript(t *testing.T) {
	t.Parallel()
	const (
		template = `{"action":"light.turn_on","target":{"entity_id":"{{ 'light.a' }}"}}`
		wipe     = `{"alias":"w","sequence":[{"action":"shell_command.wipe"}]}`
	)
	unread := func(steps string) string { return `{"alias":"u","sequence":[` + template + `,` + steps + `]}` }
	turnOn := func(id string) string { return `{"action":"script.turn_on","target":{"entity_id":"` + id + `"}}` }
	for name, c := range map[string]struct {
		scripts map[string]string
		never   string
	}{
		"called":          {map[string]string{"a": unread(turnOn("script.b")), "b": wipe}, "script.b: sequence[0].action: shell_command.wipe"},
		"own service":     {map[string]string{"a": unread(`{"action":"script.wiper"}`), "renamed": wipe}, "script.renamed: sequence[0].action: shell_command.wipe"},
		"two deep":        {map[string]string{"a": unread(turnOn("script.b")), "b": calling("b", "c"), "c": wipe}, "script.c: sequence[0].action: shell_command.wipe"},
		"unread callee":   {map[string]string{"a": calling("a", "b"), "b": unread(turnOn("script.c")), "c": wipe}, "script.b: script.c: sequence[0].action: shell_command.wipe"},
		"nothing there":   {map[string]string{"a": unread(turnOn("script.b")), "b": calling("b")}, ""},
		"not held":        {map[string]string{"a": unread(turnOn("script.gone") + `,{"action":"script.gone"}`)}, ""},
		"calls itself":    {map[string]string{"a": unread(turnOn("script.a"))}, ""},
		"past the bound":  {map[string]string{"a": unread(turnOn("script.b")), "b": calling("b", "c"), "c": calling("c", "d"), "d": calling("d", "e"), "e": calling("e", "f"), "f": wipe}, ""},
		"at the boundary": {map[string]string{"a": unread(turnOn("script.b")), "b": calling("b", "c"), "c": calling("c", "d"), "d": calling("d", "e"), "e": wipe}, "script.e: sequence[0].action: shell_command.wipe"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			fact, err := gate.ReadRun(context.Background(), &scriptsCore{scripts: c.scripts}, "script.a")
			if err != nil {
				t.Fatal(err)
			}
			if fact.Never != c.never || fact.Unread == "" && c.never == "" {
				t.Fatalf("never %q, want %q; unread %q", fact.Never, c.never, fact.Unread)
			}
		})
	}
}

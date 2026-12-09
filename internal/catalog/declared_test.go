// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sync"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
)

// declaredCore holds a tool to its declaration the way the gate does: it
// passes every request on, and fails the test for one the tool does not
// declare. The tests that drive a tool's code through it show that the
// declaration is complete, so that the gate's confinement refuses nothing
// a tool needs.
type declaredCore struct {
	t    testing.TB
	tool *catalog.Tool
	core catalog.Core
	undo bool
}

// declared returns core held to what the named tool declares. undo is
// true for the work of taking a change back.
func declared(tb testing.TB, name string, core catalog.Core, undo bool) catalog.Core {
	tb.Helper()
	tool, ok := catalog.Lookup(name)
	if !ok {
		tb.Fatalf("no tool %s", name)
	}
	return declaredCore{t: tb, tool: &tool, core: core, undo: undo}
}

// declaredChange holds the change's Apply and Left to the declaration.
func declaredChange(tb testing.TB, name string, change catalog.Change, undo bool) catalog.Change {
	tb.Helper()
	if apply := change.Apply; apply != nil {
		change.Apply = func(ctx context.Context, core catalog.Core) (string, json.RawMessage, error) {
			return apply(ctx, declared(tb, name, core, undo))
		}
	}
	if left := change.Left; left != nil {
		change.Left = func(ctx context.Context, core catalog.Core, object string) (json.RawMessage, error) {
			return left(ctx, declared(tb, name, core, undo), object)
		}
	}
	if restored := change.Restored; restored != nil {
		change.Restored = func(ctx context.Context, core catalog.Core, object string) ([]string, error) {
			return restored(ctx, declared(tb, name, core, undo), object)
		}
	}
	return change
}

// seen is every declared endpoint a tool sent through a declaredCore in
// this test run, by tool and endpoint.
var seen = struct {
	sync.Mutex
	by map[string]map[string]bool
}{by: map[string]map[string]bool{}}

func (d declaredCore) admits(match func(catalog.Endpoint) bool) bool {
	for i := range d.tool.Endpoints {
		e := d.tool.Endpoints[i]
		if (!d.undo && e.Undo()) || !match(e) {
			continue
		}
		// An endpoint the forward path may send counts as seen only when
		// the forward path sends it: one that only the way back sends is
		// declared undo only.
		if d.undo && !e.Undo() {
			return true
		}
		seen.Lock()
		if seen.by[d.tool.Name] == nil {
			seen.by[d.tool.Name] = map[string]bool{}
		}
		seen.by[d.tool.Name][e.String()] = true
		seen.Unlock()
		return true
	}
	return false
}

// TestMain runs the package's tests and then, when all of them ran, holds
// the catalogue to the other half of its declaration: every endpoint a
// tool declares is one some test saw it send. A declared endpoint no code
// sends is a permission the gate would grant for nothing.
func TestMain(m *testing.M) {
	flag.Parse()
	code := m.Run()
	// Only a run of every test can have seen every endpoint: -run, -skip
	// and -list leave it out.
	if code == 0 && flag.Lookup("test.run").Value.String() == "" && flag.Lookup("test.skip").Value.String() == "" &&
		flag.Lookup("test.list").Value.String() == "" {
		tools := catalog.All()
		for i := range tools {
			tool := &tools[i]
			for j := range tool.Endpoints {
				if e := &tool.Endpoints[j]; !seen.by[tool.Name][e.String()] {
					fmt.Fprintf(os.Stderr, "tool %s declares %s, but no test saw it sent\n", tool.Name, e)
					code = 1
				}
			}
		}
	}
	os.Exit(code)
}

func (d declaredCore) Call(ctx context.Context, command string, params, out any) error {
	domain, service := "", ""
	if command == "call_service" {
		raw, _ := json.Marshal(params)
		var fields map[string]json.RawMessage
		_ = json.Unmarshal(raw, &fields)
		_ = json.Unmarshal(fields["domain"], &domain)
		_ = json.Unmarshal(fields["service"], &service)
	}
	if !d.admits(func(e catalog.Endpoint) bool { return e.AdmitsCommand(command, domain, service) }) {
		d.t.Errorf("%s sends %s (%s.%s), which it does not declare (undo %t): %v", d.tool.Name, command, domain, service, d.undo, catalog.Strings(d.tool.Endpoints))
	}
	return d.core.Call(ctx, command, params, out)
}

func (d declaredCore) Do(ctx context.Context, method, path, key string, body, out any) error {
	if !d.admits(func(e catalog.Endpoint) bool { return e.AdmitsREST(method, path, key) }) {
		d.t.Errorf("%s sends %s %s, which it does not declare: %v", d.tool.Name, method, path, catalog.Strings(d.tool.Endpoints))
	}
	return d.core.Do(ctx, method, path, key, body, out)
}

func (d declaredCore) Text(ctx context.Context, path, key string, query catalog.Query) (catalog.Text, error) {
	if !d.admits(func(e catalog.Endpoint) bool { return e.AdmitsText(path, key, query) }) {
		d.t.Errorf("%s reads %s (%s, %+v), which it does not declare: %v", d.tool.Name, path, key, query, catalog.Strings(d.tool.Endpoints))
	}
	return d.core.Text(ctx, path, key, query)
}

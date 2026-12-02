// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"context"
	"errors"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
)

// recordingCore records what passed the confinement.
type recordingCore struct{ sent []string }

func (r *recordingCore) Call(_ context.Context, command string, _, _ any) error {
	r.sent = append(r.sent, command)
	return nil
}

func (r *recordingCore) Do(_ context.Context, method, path, _ string, _, _ any) error {
	r.sent = append(r.sent, method+" "+path)
	return nil
}

func TestConfinedCoreRefusesWhatTheToolDoesNotDeclare(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	tool := &catalog.Tool{Name: "t", Endpoints: []catalog.Endpoint{
		catalog.Command("a/list"), catalog.Service("light", "turn_on"), catalog.REST("GET", "/api/x/{key}"),
		catalog.Command("a/delete").UndoOnly(), catalog.Command("call_service"),
	}}
	core := &recordingCore{}
	c := confine(core, tool, forward, writes)
	passed := []error{
		c.Call(ctx, "a/list", nil, nil),
		c.Call(ctx, "call_service", map[string]any{"domain": "light", "service": "turn_on"}, nil),
		c.Do(ctx, "GET", "/api/x/{key}", "1", nil, nil),
	}
	for i, err := range passed {
		if err != nil {
			t.Errorf("declared request %d refused: %v", i, err)
		}
	}
	if c.violation() != nil {
		t.Fatalf("a violation after declared requests: %v", c.violation())
	}
	refused := []error{
		c.Call(ctx, "a/update", nil, nil),
		// Only for undo.
		c.Call(ctx, "a/delete", nil, nil),
		// Another service; and a declaration of call_service as a command
		// admits none.
		c.Call(ctx, "call_service", map[string]any{"domain": "lock", "service": "unlock"}, nil),
		// Core reads the key "domain" exactly; "Domain" is not it.
		c.Call(ctx, "call_service", map[string]any{"Domain": "light", "domain": "lock", "service": "turn_on"}, nil),
		c.Call(ctx, "call_service", map[string]any{"service": "turn_on"}, nil),
		c.Call(ctx, "call_service", []int{1}, nil),
		c.Do(ctx, "POST", "/api/x/{key}", "1", nil, nil),
		c.Do(ctx, "GET", "/api/x/1", "", nil, nil),
	}
	for i, err := range refused {
		if !errors.Is(err, ErrUndeclared) {
			t.Errorf("undeclared request %d: err = %v", i, err)
		}
	}
	if len(core.sent) != len(passed) {
		t.Errorf("Core received %v", core.sent)
	}
	if v := c.violation(); v == nil || v.Request != "websocket: a/update" {
		t.Errorf("first violation = %v", v)
	}

	undo := confine(core, tool, back, writes)
	if err := undo.Call(ctx, "a/delete", nil, nil); err != nil {
		t.Errorf("the way back may send what is declared for undo: %v", err)
	}
}

func TestConfinedCoreOfAToolThatDeclaresNothingRefusesEverything(t *testing.T) {
	t.Parallel()
	core := &recordingCore{}
	c := confine(core, &catalog.Tool{Name: "t"}, back, writes)
	if err := c.Call(context.Background(), "get_states", nil, nil); !errors.Is(err, ErrUndeclared) {
		t.Errorf("err = %v", err)
	}
	if err := c.Do(context.Background(), "GET", "/api/states", "", nil, nil); !errors.Is(err, ErrUndeclared) {
		t.Errorf("err = %v", err)
	}
	if len(core.sent) != 0 {
		t.Errorf("Core received %v", core.sent)
	}
}

// A plan is made before the approval: its connection passes reads only,
// declared or not otherwise. And a connection a tool keeps past its turn
// passes nothing.
func TestConfinedCoreOfAPlanReadsOnlyAndEndsWithItsTurn(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	tool := &catalog.Tool{Name: "t", Endpoints: []catalog.Endpoint{
		catalog.Command("a/list"), catalog.Command("a/update"), catalog.Service("light", "turn_on"),
		catalog.REST("GET", "/api/x/{key}"), catalog.REST("POST", "/api/x/{key}"),
	}}
	core := &recordingCore{}
	c := confine(core, tool, forward, reads)
	if err := c.Call(ctx, "a/list", nil, nil); err != nil {
		t.Errorf("a plan's read: %v", err)
	}
	if err := c.Do(ctx, "GET", "/api/x/{key}", "1", nil, nil); err != nil {
		t.Errorf("a plan's REST read: %v", err)
	}
	for i, err := range []error{
		c.Call(ctx, "a/update", nil, nil),
		c.Call(ctx, "call_service", map[string]any{"domain": "light", "service": "turn_on"}, nil),
		c.Do(ctx, "POST", "/api/x/{key}", "1", nil, nil),
	} {
		if !errors.Is(err, ErrUndeclared) {
			t.Errorf("a plan's write %d: err = %v", i, err)
		}
	}
	if len(core.sent) != 2 || !c.sentAny() {
		t.Errorf("Core received %v", core.sent)
	}

	later := confine(core, tool, forward, writes)
	later.end()
	if err := later.Call(ctx, "a/list", nil, nil); !errors.Is(err, ErrUndeclared) || later.sentAny() {
		t.Errorf("a request after the turn: err = %v", err)
	}
	if len(core.sent) != 2 {
		t.Errorf("Core received %v", core.sent)
	}
}

// A delete tool cannot write configuration forward, and a create tool
// cannot delete forward: each holds the other's request for its way back
// only (ADR 0008 delete plan §4).
func TestDeleteToolPostsAndCreateToolDeletesOnlyOnTheWayBack(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for kind, path := range map[string]string{
		"scene": "/api/config/scene/config/{key}", "script": "/api/config/script/config/{key}",
		"automation": "/api/config/automation/config/{key}",
	} {
		for tool, method := range map[string]string{kind + "_delete": "POST", kind + "_create": "DELETE"} {
			declared, ok := catalog.Lookup(tool)
			if !ok {
				t.Fatalf("no tool %s", tool)
			}
			if err := confine(&recordingCore{}, &declared, forward, writes).Do(ctx, method, path, "k", nil, nil); !errors.Is(err, ErrUndeclared) {
				t.Errorf("%s sent %s forward: %v", tool, method, err)
			}
			if err := confine(&recordingCore{}, &declared, back, writes).Do(ctx, method, path, "k", nil, nil); err != nil {
				t.Errorf("%s may not send %s on its way back: %v", tool, method, err)
			}
		}
		deletion, _ := catalog.Lookup(kind + "_delete")
		if err := confine(&recordingCore{}, &deletion, forward, writes).Do(ctx, "DELETE", path, "k", nil, nil); err != nil {
			t.Errorf("%s_delete may not delete forward: %v", kind, err)
		}
	}
}

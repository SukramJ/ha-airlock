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
	c := confine(core, tool, false)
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

	undo := confine(core, tool, true)
	if err := undo.Call(ctx, "a/delete", nil, nil); err != nil {
		t.Errorf("the way back may send what is declared for undo: %v", err)
	}
}

func TestConfinedCoreOfAToolThatDeclaresNothingRefusesEverything(t *testing.T) {
	t.Parallel()
	core := &recordingCore{}
	c := confine(core, &catalog.Tool{Name: "t"}, true)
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

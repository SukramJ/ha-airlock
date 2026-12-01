// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
)

// ErrUndeclared is what a confined connection answers for a request the
// tool does not declare.
var ErrUndeclared = errors.New("the tool tried to send Home Assistant a request it does not declare")

// UndeclaredError names the request a tool sent outside its declaration.
type UndeclaredError struct {
	Tool    string
	Request string
}

func (e *UndeclaredError) Error() string {
	return fmt.Sprintf("tool %s tried to send an endpoint it does not declare: %s", e.Tool, e.Request)
}

// Unwrap makes every UndeclaredError match ErrUndeclared.
func (e *UndeclaredError) Unwrap() error { return ErrUndeclared }

// confined is the connection to Core the gate hands a tool: it passes what
// the tool declares in its Endpoints and refuses everything else (ADR 0008,
// Writing). A tool cannot reach a command, a service or a path it did not
// declare, whatever its code does.
//
// It also remembers the first refusal. A tool that swallows the error is
// still caught: the gate asks violation after the tool returns and refuses
// the call.
type confined struct {
	core catalog.Core
	tool string
	// endpoints is the declaration; undo admits also the endpoints that
	// are for taking a change back only.
	endpoints []catalog.Endpoint
	undo      bool

	mu    sync.Mutex
	first *UndeclaredError
}

// confine returns core confined to what tool declares. undo is true for
// the work that takes a change back: the tool's Revert and the apply of
// its plan.
func confine(core catalog.Core, tool *catalog.Tool, undo bool) *confined {
	return &confined{core: core, tool: tool.Name, endpoints: tool.Endpoints, undo: undo}
}

// Call passes a declared WebSocket command on and refuses every other.
// For call_service, the service is read from the command's own domain and
// service fields, exactly as Core reads them.
func (c *confined) Call(ctx context.Context, command string, params, out any) error { //nolint:revive // command-specific JSON: any is the encoding/json contract
	domain, service := "", ""
	if command == "call_service" {
		domain, service = serviceOf(params)
	}
	if !c.admits(func(e catalog.Endpoint) bool { return e.AdmitsCommand(command, domain, service) }) {
		request := "websocket: " + command
		if command == "call_service" {
			request += " (" + domain + "." + service + ")"
		}
		return c.refuse(request)
	}
	return c.core.Call(ctx, command, params, out)
}

// Do passes a declared REST request on and refuses every other.
func (c *confined) Do(ctx context.Context, method, path, key string, body, out any) error { //nolint:revive // endpoint-specific JSON: any is the encoding/json contract
	if !c.admits(func(e catalog.Endpoint) bool { return e.AdmitsREST(method, path, key) }) {
		return c.refuse("rest: " + method + " " + path)
	}
	return c.core.Do(ctx, method, path, key, body, out)
}

func (c *confined) admits(match func(catalog.Endpoint) bool) bool {
	for _, e := range c.endpoints {
		if e.Valid() && (c.undo || !e.Undo()) && match(e) {
			return true
		}
	}
	return false
}

func (c *confined) refuse(request string) error {
	err := &UndeclaredError{Tool: c.tool, Request: request}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.first == nil {
		c.first = err
	}
	return err
}

// violation returns the first request the connection refused, or nil.
func (c *confined) violation() *UndeclaredError {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.first
}

// serviceOf reads the domain and the service a call_service command names.
// The keys are read exactly, as Core's schema reads them: a decoding into
// a struct would also take "Domain" for "domain". What cannot be read
// names no service, and no declaration admits it.
func serviceOf(params any) (domain, service string) { //nolint:revive // params is command-specific JSON: any is the encoding/json contract
	raw, err := json.Marshal(params)
	if err != nil {
		return "", ""
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil {
		return "", ""
	}
	if json.Unmarshal(fields["domain"], &domain) != nil || json.Unmarshal(fields["service"], &service) != nil {
		return "", ""
	}
	return domain, service
}

// undeclared notes in entry that the tool sent a request it does not
// declare, and returns the refusal. Nothing the tool returned goes out:
// the call is a defect of ha-airlock, not an answer.
func undeclared(entry *audit.Entry, v *UndeclaredError) Outcome {
	entry.Decision, entry.Result = "undeclared_endpoint", "refused: "+v.Error()
	return Outcome{Message: ErrUndeclared.Error() + ", so nothing of its result is returned"}
}

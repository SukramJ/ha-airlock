// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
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
	// planning admits reads only: a plan is made before the approval
	// and writes nothing.
	planning bool

	mu    sync.Mutex
	first *UndeclaredError
	// passed says whether a request went on to Core; ended, that the
	// tool's turn with this connection is over.
	passed, ended bool
}

// The stages at which the gate hands a tool a connection.
const (
	forward = false
	back    = true
	reads   = true
	writes  = false
)

// confine returns core confined to what tool declares. undo is true for
// the work that takes a change back: the tool's Revert and the apply of
// its plan. planning is true for a plan, the tool's Plan or Revert, which
// may only read.
func confine(core catalog.Core, tool *catalog.Tool, undo, planning bool) *confined {
	return &confined{core: core, tool: tool.Name, endpoints: tool.Endpoints, undo: undo, planning: planning}
}

// end closes the tool's turn: whatever it sends later over a connection it
// kept is refused.
func (c *confined) end() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ended = true
}

// Call passes a declared WebSocket command on and refuses every other.
// For call_service, the service is read from the command's own domain and
// service fields, exactly as Core reads them.
//
// The parameters are encoded once: what is checked is what is sent.
func (c *confined) Call(ctx context.Context, command string, params, out any) error { //nolint:revive // command-specific JSON: any is the encoding/json contract
	var sent json.RawMessage
	if params != nil {
		raw, err := json.Marshal(params)
		if err != nil {
			return fmt.Errorf("encode %s: %w", command, err)
		}
		sent = raw
	}
	domain, service := "", ""
	if command == "call_service" {
		domain, service = serviceOf(sent)
	}
	request := "websocket: " + command
	if command == "call_service" {
		request += " (" + domain + "." + service + ")"
	}
	if !c.admits(func(e catalog.Endpoint) bool { return e.AdmitsCommand(command, domain, service) }) {
		return c.refuse(request)
	}
	if err := c.open(request, readsOnly(command)); err != nil {
		return err
	}
	if sent == nil {
		return c.core.Call(ctx, command, nil, out)
	}
	return c.core.Call(ctx, command, sent, out)
}

// Do passes a declared REST request on and refuses every other.
func (c *confined) Do(ctx context.Context, method, path, key string, body, out any) error { //nolint:revive // endpoint-specific JSON: any is the encoding/json contract
	request := "rest: " + method + " " + path
	if !c.admits(func(e catalog.Endpoint) bool { return e.AdmitsREST(method, path, key) }) {
		return c.refuse(request)
	}
	if err := c.open(request, method == http.MethodGet); err != nil {
		return err
	}
	return c.core.Do(ctx, method, path, key, body, out)
}

// open lets a declared request through, unless the tool's turn is over or
// a plan would write; it notes that one went through.
func (c *confined) open(request string, read bool) error {
	c.mu.Lock()
	ended := c.ended
	c.mu.Unlock()
	switch {
	case ended:
		return c.refuse(request + " (after the tool's turn)")
	case c.planning && !read:
		return c.refuse(request + " (a plan only reads)")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.passed = true
	return nil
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

// sentAny says whether a declared request went on to Core.
func (c *confined) sentAny() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.passed
}

// serviceOf reads the domain and the service a call_service command names.
// The keys are read exactly, as Core's schema reads them: a decoding into
// a struct would also take "Domain" for "domain". What cannot be read
// names no service, and no declaration admits it.
func serviceOf(raw json.RawMessage) (domain, service string) {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil {
		return "", ""
	}
	if json.Unmarshal(fields["domain"], &domain) != nil || json.Unmarshal(fields["service"], &service) != nil {
		return "", ""
	}
	return domain, service
}

// undeclared notes in entry that the tool tried to send a request it does
// not declare, and returns the refusal. Nothing the tool returned goes out:
// the call is a defect of ha-airlock, not an answer. The record says when
// declared requests had gone to Home Assistant all the same.
func undeclared(entry *audit.Entry, conn *confined, v *UndeclaredError) Outcome {
	entry.Decision, entry.Result = "undeclared_endpoint", "refused: "+v.Error()
	if conn.sentAny() {
		entry.Result += "; the tool had sent requests within its declaration"
	}
	return Outcome{Message: ErrUndeclared.Error() + ", so nothing of its result is returned"}
}

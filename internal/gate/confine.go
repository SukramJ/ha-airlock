// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"sync"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/hacore"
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
	// tier is the tool's: a tool of R0 gets a connection that only reads,
	// and only a tool of R3 one that admits a system service
	// (catalog.Endpoint.ValidFor).
	tier catalog.Tier
	// endpoints is the declaration; undo admits also the endpoints that
	// are for taking a change back only.
	endpoints []catalog.Endpoint
	undo      bool
	// planning admits reads only: a plan is made before the approval
	// and writes nothing.
	planning bool
	// targets are the entities the owner's rules decided for this call.
	// A service call may name these and nothing else (ADR 0009).
	targets []string

	mu    sync.Mutex
	first *UndeclaredError
	// passed says whether a request went on to Core; ended, that the
	// tool's turn with this connection is over; lost, that a request that
	// writes went to Core and got no answer (ADR 0016).
	passed, ended, lost bool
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
// may only read. targets are the entities decided for the call; without
// them no service call passes.
func confine(core catalog.Core, tool *catalog.Tool, undo, planning bool, targets ...string) *confined {
	return &confined{core: core, tool: tool.Name, tier: tool.Tier, endpoints: tool.Endpoints, undo: undo, planning: planning, targets: targets}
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
// service fields, exactly as Core reads them, and the call must aim at the
// decided entities only (aimsAt); a system service, admitted to a tool of
// R3 only, is sent bare, with no target and no data (bare).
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
	if command == "call_service" && catalog.SystemService(domain, service) {
		if !bare(sent) {
			return c.refuse(request + " (a system service takes no target and no data)")
		}
	} else if command == "call_service" && !aimsAt(sent, c.targets) {
		return c.refuse(request + " (aimed at other than the decided entities)")
	}
	read := readsOnly(command)
	if err := c.open(request, read); err != nil {
		return err
	}
	var err error
	if sent == nil {
		err = c.core.Call(ctx, command, nil, out)
	} else {
		err = c.core.Call(ctx, command, sent, out)
	}
	c.answered(read, err)
	return err
}

// Do passes a declared REST request on and refuses every other.
func (c *confined) Do(ctx context.Context, method, path, key string, body, out any) error { //nolint:revive // endpoint-specific JSON: any is the encoding/json contract
	request := "rest: " + method + " " + path
	if !c.admits(func(e catalog.Endpoint) bool { return e.AdmitsREST(method, path, key) }) {
		return c.refuse(request)
	}
	read := method == http.MethodGet
	if err := c.open(request, read); err != nil {
		return err
	}
	err := c.core.Do(ctx, method, path, key, body, out)
	c.answered(read, err)
	return err
}

// answered notes a write whose answer was lost: a request that writes,
// went to Core, and ended in neither success, nor Core's refusal, nor an
// error marked as never sent. A deadline, a stop that cut the call and a
// broken connection are such endings; Core may have carried the write
// out. An answer that came and could not be decoded counts too: the side
// that claims less. The mark is the gate's, not the tool's, so that a
// tool that does not classify its errors records unknown, never an error
// (ADR 0016).
func (c *confined) answered(read bool, err error) {
	if read || err == nil || !lostAnswer(err) {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lost = true
}

// lostAnswer says whether err leaves open what Core did: it is not Core's
// own answer, and not an error of a request that never left.
func lostAnswer(err error) bool {
	var command *hacore.CommandError
	var status *hacore.StatusError
	return !errors.As(err, &command) && !errors.As(err, &status) && !errors.Is(err, hacore.ErrNotSent)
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
	case c.planning && !read && c.tier == catalog.R0:
		return c.refuse(request + " (a tool of tier R0 only reads)")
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
		if e.ValidFor(c.tier) && (c.undo || !e.Undo()) && match(e) {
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

// unanswered says whether a request that writes went to Core and got no
// answer (answered).
func (c *confined) unanswered() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lost
}

// unknown says whether err ends a write whose outcome is not known: a
// write over conn went unanswered, and the tool did not find that nothing
// was stored (catalog.NotWritten). A tool can only narrow the verdict.
func unknown(conn *confined, err error) bool {
	var notWritten *catalog.NotWritten
	return err != nil && conn.unanswered() && !errors.As(err, &notWritten)
}

// targetKeys are the keys by which Core finds the entities a service acts
// on (helpers/config_validation.py:1384-1403 @640ddbbc619). Core merges the
// target into the service data before the service reads either
// (core.py:2995-2996), so in the service data they would name entities as
// well.
var targetKeys = []string{"entity_id", "device_id", "area_id", "floor_id", "label_id", "exclude"}

// aimsAt reports whether a call_service command acts on the decided
// entities and on nothing else: a target that holds entity_id and nothing
// beside it, a list of entities each of which was decided, and service
// data that names no target of its own. The command holds no key but
// domain, service, target and service_data
// (components/websocket_api/commands.py:347-352 @640ddbbc619);
// return_response is one ha-airlock never sends. A key that occurs twice
// is refused: which of the two Core reads is not ours to guess.
//
// This goes beyond what the gate checks before the call, that the entities
// the tool states are the decided ones: here it is what is sent.
func aimsAt(raw json.RawMessage, decided []string) bool {
	command, ok := object(raw)
	if !ok {
		return false
	}
	for key := range command {
		if key != "domain" && key != "service" && key != "target" && key != "service_data" {
			return false
		}
	}
	target, ok := object(command["target"])
	if !ok || len(target) != 1 {
		return false
	}
	var entities []string
	if json.Unmarshal(target["entity_id"], &entities) != nil || len(entities) == 0 {
		return false
	}
	for _, e := range entities {
		if !slices.Contains(decided, e) {
			return false
		}
	}
	if data, sent := command["service_data"]; sent {
		fields, ok := object(data)
		if !ok {
			return false
		}
		for _, key := range targetKeys {
			if _, names := fields[key]; names {
				return false
			}
		}
	}
	return true
}

// bare says whether a call_service command names its domain and service
// and nothing else: no target, no data, no response wanted.
func bare(raw json.RawMessage) bool {
	command, ok := object(raw)
	if !ok || len(command) != 2 {
		return false
	}
	_, domain := command["domain"]
	_, service := command["service"]
	return domain && service
}

// object reads raw as one JSON object, refusing a key that occurs twice.
func object(raw json.RawMessage) (map[string]json.RawMessage, bool) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil, false
	}
	out := map[string]json.RawMessage{}
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return nil, false
		}
		key, _ := t.(string)
		if _, twice := out[key]; twice {
			return nil, false
		}
		var value json.RawMessage
		if dec.Decode(&value) != nil {
			return nil, false
		}
		out[key] = value
	}
	if _, err := dec.Token(); err != nil {
		return nil, false
	}
	_, err := dec.Token()
	return out, errors.Is(err, io.EOF)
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

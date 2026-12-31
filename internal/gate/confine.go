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
	"strconv"
	"strings"
	"sync"
	"time"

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
	// targets are the subjects the owner's rules decided for this call:
	// entities, or the slugs of Apps. A service call may name these and
	// nothing else (ADR 0009, ADR 0019).
	targets []string
	// own is the slug of ha-airlock's own App, empty where it is not
	// known; no App service names it, nor "self" (ADR 0019, decision 6).
	own string
	// recorded is set for a tool that reads the recorder: its every
	// command passes its answer through the endpoint's cutter with cuts,
	// and without a cutter, or without cuts decided, it is refused (ADR
	// 0036).
	recorded bool
	cuts     map[string]time.Time

	// holds, if set, is asked directly before the first request that writes:
	// whether what let the call in still stands (standing, ADR 0057). Only
	// the first, so that a write of several requests is not cut in half.
	holds func() bool

	// scenes, if set, is told of every scene stored (sceneReloads).
	scenes *sceneReloads

	mu    sync.Mutex
	first *UndeclaredError
	// wrote says that a request that writes went on; over, that holds said
	// no: nothing that writes went on, and nothing will.
	wrote, over bool
	// passed says whether a request went on to Core; ended, that the
	// tool's turn with this connection is over; lost, that a request that
	// writes went to Core and its outcome is not known (ADR 0016).
	passed, ended, lost bool
	// reported says that Core answered a write that is lost with an error
	// that does not say that nothing ran.
	reported bool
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
// may only read. own is the slug of ha-airlock's own App; where it is
// empty, no App service passes. targets are the subjects decided for the
// call; without them no service call passes.
func confine(core catalog.Core, tool *catalog.Tool, undo, planning bool, own string, targets ...string) *confined {
	return &confined{
		core: core, tool: tool.Name, tier: tool.Tier, endpoints: tool.Endpoints, undo: undo, planning: planning,
		own: own, targets: targets, recorded: tool.Subjects.Recorded,
	}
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
// decided entities only (aimsAt). A system service, admitted to a tool of
// R3 only, is sent in its shape (catalog.ServiceShape): bare, with no
// target and no data (bare); to a decided App other than the own, by its
// slug alone (forApp); or to the decided entities with a backup choice
// and nothing else (aimsAt, backupOnly).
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
	var cut catalog.Cutter
	if !c.admits(func(e catalog.Endpoint) bool {
		if !e.AdmitsCommand(command, domain, service) {
			return false
		}
		cut = e.Cut()
		return true
	}) {
		return c.refuse(request)
	}
	if c.recorded && (cut == nil || c.cuts == nil) {
		return c.refuse(request + " (a read of the recorder without its cut)")
	}
	if command == "call_service" {
		// Core lowers the domain and the service it calls (core.py:2961-2964
		// @7cabde12812): the shape is chosen as Core will read the call, so
		// that a declaration admitted in another case still meets its shape.
		switch catalog.SystemService(strings.ToLower(domain), strings.ToLower(service)) {
		case catalog.ShapeBare:
			if !bare(sent) {
				return c.refuse(request + " (a system service takes no target and no data)")
			}
		case catalog.ShapeApp:
			if !forApp(sent, c.targets, c.own) {
				return c.refuse(request + " (an App service takes the decided App's slug and nothing else, never the own App)")
			}
		case catalog.ShapeInstall:
			if !aimsAt(sent, c.targets) || !backupOnly(sent) {
				return c.refuse(request + " (an install takes the decided entities and a backup choice, nothing else)")
			}
		default:
			if !aimsAt(sent, c.targets) {
				return c.refuse(request + " (aimed at other than the decided entities)")
			}
		}
	}
	read := readsOnly(command)
	if err := c.open(request, read); err != nil {
		return err
	}
	if c.recorded {
		return c.cutCall(ctx, command, sent, out, cut)
	}
	var err error
	if sent == nil {
		err = c.core.Call(ctx, command, nil, out)
	} else {
		err = c.core.Call(ctx, command, sent, out)
	}
	c.answered(command, read, err)
	return err
}

// cutCall sends a read of the recorder and hands the tool only what the
// cut leaves of the answer: the tool never sees a removed predecessor's
// rows (ADR 0036).
func (c *confined) cutCall(ctx context.Context, command string, sent json.RawMessage, out any, cut catalog.Cutter) error { //nolint:revive // command-specific JSON: any is the encoding/json contract
	var answer json.RawMessage
	err := c.core.Call(ctx, command, sent, &answer)
	c.answered(command, true, err)
	if err != nil {
		return err
	}
	// A cut's refusal comes back as Core's own errors do: the tool that
	// sent the command names it, so the gate does not name it a second time.
	kept, err := cut(answer, sent, c.cuts)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(kept, out); err != nil {
		return fmt.Errorf("decode %s: %w", command, err)
	}
	return nil
}

// Do passes a declared REST request on and refuses every other.
func (c *confined) Do(ctx context.Context, method, path, key string, body, out any) error { //nolint:revive // endpoint-specific JSON: any is the encoding/json contract
	request := "rest: " + method + " " + path
	if !c.admits(func(e catalog.Endpoint) bool { return e.AdmitsREST(method, path, key) }) {
		return c.refuse(request)
	}
	read := restReadsOnly(method, path, c.tier)
	if err := c.open(request, read); err != nil {
		return err
	}
	if c.scenes == nil || method != http.MethodPost || path != catalog.ScenePath {
		err := c.core.Do(ctx, method, path, key, body, out)
		c.answered("", read, err)
		return err
	}
	// Noted before it is sent: the reload may end before the answer is read.
	refused := c.scenes.storing(key)
	err := c.core.Do(ctx, method, path, key, body, out)
	c.answered("", read, err)
	if err != nil && !lostAnswer("", err) {
		refused()
	}
	return err
}

// Text passes a declared text read on and refuses every other: the path,
// the key and the query as the tool declares them (catalog.AdmitsText),
// and for an App's log the slug of an App the rules decided, never the
// own App's nor "self", in any case (ADR 0022, decision 11). What comes
// back is held to catalog.TextLimit here as well, whatever the Core
// behind the connection read: the bound is the connection's, not the
// tool's.
func (c *confined) Text(ctx context.Context, path, key string, query catalog.Query) (catalog.Text, error) {
	request := "rest: GET " + path
	if query != (catalog.Query{}) {
		request += "?" + query.Key + "=" + strconv.Itoa(query.Value)
	}
	// The key is the model's and is not written into the refusal, as Do
	// does not write it either.
	var app bool
	if !c.admits(func(e catalog.Endpoint) bool {
		if e.AdmitsText(path, key, query) {
			app = e.AppKey()
			return true
		}
		return false
	}) {
		return catalog.Text{}, c.refuse(request)
	}
	if app && !decidedApp(key, c.targets, c.own) {
		return catalog.Text{}, c.refuse(request + " (an App's log takes the decided App's slug, never the own App)")
	}
	if err := c.open(request, true); err != nil {
		return catalog.Text{}, err
	}
	text, err := c.core.Text(ctx, path, key, query)
	if err != nil {
		return catalog.Text{}, err
	}
	if len(text.Body) > catalog.TextLimit {
		text = catalog.Text{Body: text.Body[:catalog.TextLimit], Truncated: true}
	}
	return text, nil
}

// decidedApp says whether slug is a decided App other than the own, and
// not "self", in any case; where own is empty the own App cannot be told
// apart, and no slug passes. A slug holds only the characters of the
// Supervisor's own pattern, RE_SLUG (supervisor/apps/const.py:104
// @0097bc7), and is not "." or "..": beside the escaping of the key,
// nothing in it could reach another path of Core's view once unescaped.
func decidedApp(slug string, decided []string, own string) bool {
	if own == "" || slug == "" || slug == "." || slug == ".." ||
		strings.Trim(slug, "-_.ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789") != "" {
		return false
	}
	return slices.Contains(decided, slug) && !strings.EqualFold(slug, own) && !strings.EqualFold(slug, "self")
}

// answered notes a write whose outcome is open: a request that writes,
// went to Core, and ended in neither success, nor an answer that says
// nothing ran (lostAnswer), nor an error marked as never sent. A deadline,
// a stop that cut the call and a broken connection are such endings, and so
// is an error Core reports from inside the work; Core may have carried the
// write out. An answer that came and could not be decoded counts too: the
// side that claims less. The mark is the gate's, not the tool's, so that a
// tool that does not classify its errors records unknown, never an error
// (ADR 0016).
func (c *confined) answered(command string, read bool, err error) {
	if read || err == nil || !lostAnswer(command, err) {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lost = true
	c.reported = c.reported || reported(err)
}

// refusals are the error codes by which Core says that a command did
// nothing. The first five are given before a command's handler runs or by a
// lookup before it writes (components/websocket_api/connection.py:315-356,
// :375-377, components/lovelace/websocket.py:56-60); for a service,
// not_found is the answer only where the very service called does not exist,
// not where one it calls does not (components/websocket_api/commands.py:353-378).
// invalid_format and invalid_info are what the registries and the helpers'
// collections answer to what they validate before they store
// (components/config/area_registry.py:78-81, :149-152, label_registry.py:66-69,
// :120-123, helpers/collection.py:679-686, :756-763). All @cdb49efc161.
var refusals = []string{"id_reuse", "unknown_command", "unauthorized", "not_found", "config_not_found", "invalid_format", "invalid_info"}

// lostAnswer says whether err leaves open what Core did: it is not Core's
// answer that nothing ran, and not an error of a request that never left.
//
// Of a service, invalid_format and service_validation_error do not say so.
// Core checks the call's data before the service runs (core.py:3041-3050),
// but a service that calls others — a scene, a group, an automation's
// actions, a template entity — hands on what those raise, after others of
// them ran, under the same codes (components/websocket_api/commands.py:379-391;
// helpers/script.py:1373). home_assistant_error, timeout and unknown_error
// are raised by the work itself (commands.py:392-422, connection.py:381-389).
//
// The editors answer what they do not store with 400
// (components/config/view.py:42-57); a status of 5xx, a proxy's among them,
// says nothing of it. All @cdb49efc161.
func lostAnswer(command string, err error) bool {
	if errors.Is(err, hacore.ErrNotSent) {
		return false
	}
	if answer := (*hacore.CommandError)(nil); errors.As(err, &answer) {
		return !slices.Contains(refusals, answer.Code) || command == "call_service" && answer.Code == "invalid_format"
	}
	if answer := (*hacore.StatusError)(nil); errors.As(err, &answer) {
		return answer.Status >= http.StatusInternalServerError
	}
	return true
}

// reported says whether err is an answer of Core's, not the lack of one.
func reported(err error) bool {
	var command *hacore.CommandError
	var status *hacore.StatusError
	return errors.As(err, &command) || errors.As(err, &status)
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
	if !read && !c.wrote {
		if c.over = c.over || c.holds != nil && !c.holds(); c.over {
			return errApprovalOver
		}
		c.wrote = true
	}
	c.passed = true
	return nil
}

// errApprovalOver is what a tool gets for a write that may no longer be
// made. It is no violation: the tool did as it declared.
var errApprovalOver = errors.New("what let this call in no longer holds; nothing was written")

// approvalOver says whether the write was stopped because what let the call
// in no longer held, whatever the tool made of the error.
func (c *confined) approvalOver() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.over
}

func (c *confined) admits(match func(catalog.Endpoint) bool) bool {
	for i := range c.endpoints {
		if e := c.endpoints[i]; e.ValidFor(c.tier) && (c.undo || !e.Undo()) && match(e) {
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
// answer that says what became of it (answered).
func (c *confined) unanswered() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lost
}

// why is how a write of unknown outcome ended, for the client: Core said
// nothing, or reported an error of the work itself.
func (c *confined) why() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.reported {
		return "home assistant reported an error while it ran"
	}
	return "home assistant did not answer"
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

// forApp says whether a call_service command names its domain, its
// service and data that holds exactly the key app, whose value is the slug
// of a decided App: no target, which Core would merge into the data
// (core.py:2995-2996 @640ddbbc619), and never ha-airlock's own App, by its
// slug or as "self", in any case (ADR 0019, decisions 4 and 6). Where own
// is empty the own App cannot be told apart, and nothing passes.
func forApp(raw json.RawMessage, decided []string, own string) bool {
	command, ok := object(raw)
	if !ok || len(command) != 3 || own == "" {
		return false
	}
	_, domain := command["domain"]
	_, service := command["service"]
	data, ok := object(command["service_data"])
	if !domain || !service || !ok || len(data) != 1 {
		return false
	}
	// A JSON null decodes into a string without an error, and leaves it
	// empty: the value must be a string.
	var slug string
	if value := data["app"]; len(value) == 0 || value[0] != '"' || json.Unmarshal(value, &slug) != nil {
		return false
	}
	return slices.Contains(decided, slug) && !strings.EqualFold(slug, own) && !strings.EqualFold(slug, "self")
}

// backupOnly says whether a call_service command carries data that holds
// exactly the key backup, a JSON boolean: no version, so the update
// installed is the one the entity offers (ADR 0019, decision 9).
func backupOnly(raw json.RawMessage) bool {
	command, ok := object(raw)
	if !ok {
		return false
	}
	data, ok := object(command["service_data"])
	if !ok || len(data) != 1 {
		return false
	}
	// Compared as written: a JSON null decodes into a bool without an
	// error.
	value := string(data["backup"])
	return value == "true" || value == "false"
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

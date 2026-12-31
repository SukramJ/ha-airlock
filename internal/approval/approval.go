// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package approval holds the tool calls that wait for an administrator's
// decision.
//
// A request is bound to one client, one tool and the exact arguments by a
// hash over all three. An approval lets exactly one call with that hash
// through and is then used up. Nothing here is reachable for the MCP
// client: it cannot list, approve or extend a request, only repeat its call,
// or stay on the line until it is decided (Await, ADR 0056).
//
// Requests live in memory. A restart forgets them, which refuses what was
// waiting or approved and not yet run.
package approval

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/phrase"
	"github.com/SukramJ/ha-airlock/internal/redact"
)

const (
	// WaitFor is how long a request waits for a decision.
	WaitFor = 5 * time.Minute
	// UseWithin is how long an approval can be used, and how long a denial
	// is remembered, after the decision.
	UseWithin = 2 * time.Minute
	// maxWaitingPerClient bounds what one client can put before the owner
	// at a time.
	maxWaitingPerClient = 5
)

// ErrUnknown reports a decision on a request that does not wait: it never
// existed, expired or was decided already.
var ErrUnknown = errors.New("approval: no such waiting request")

// maxArguments bounds the arguments of a request as its records hold them,
// encoded. Every decision and every end of a request repeats them, so one
// past it could wait and never be decided on record. The states a change
// asks for are at most MaxDifferenceBytes, each byte at most six encoded.
const maxArguments = 512 << 10

// ErrTooLarge reports a request whose arguments are too large for the record
// of a decision; it is not parked.
var ErrTooLarge = errors.New("approval: the arguments are too large to put before the owner")

// Status is what the store says about a call.
type Status int

const (
	// Waiting means the call is parked and has not been decided.
	Waiting Status = iota
	// Approved means an administrator approved this call. Resolve reports
	// it once: the approval is used up by being reported.
	Approved
	// Denied means an administrator refused this call.
	Denied
	// TooMany means the client has too many calls waiting already; this one
	// was not parked.
	TooMany
	// Covered means another approval covers the call: it runs, and nothing
	// waits for it any more.
	Covered
	// withdrawn is of a request taken back (WithdrawAll): it is no longer
	// held, and only the call on the line for it still sees it.
	withdrawn
)

// Entity is an entity a request acts on, with the name Home Assistant
// shows for it.
type Entity struct {
	ID   string
	Name string
	// Rules are the rules that decided the entity, where the request acts
	// on it through configuration (ADR 0008, Deciding); empty otherwise.
	Rules []string
	// Use is what the configuration does with the entity, the class it
	// was decided for: control where it acts on it, read where a
	// condition reads it; empty otherwise. An entity used both ways is
	// listed once for each.
	Use string
	// Asked says that the rules ask for this use: the approval of the
	// request is what answers it.
	Asked bool
	// App says that ID is an App's slug, not an entity: Home Assistant
	// keeps no state for it that the page could show (ADR 0019).
	App bool
	// Unlisted says that what the configuration sets on this entity is
	// not what its own list allows: a source the media player does not
	// list (ADR 0030), options other than the dropdown helper's own, a
	// state the select entity lists and would select through a service no
	// tool calls (ADR 0032); or the list could not be read. The value
	// itself is not shown: it is text of the configuration.
	Unlisted bool
	// Sets are the states a scene sets on the entity, where it is a lock, a
	// cover or an alarm panel: what the owner approves (ADR 0026, decision
	// 5). More than one where scenes a run calls differ.
	Sets []phrase.Target
}

// Difference is what a configuration change would replace, as the owner is
// shown it. The state before is read from Home Assistant by the server; the
// state after is what the call would leave.
type Difference struct {
	// Kind is the kind of configuration, Object the identifier of what is
	// changed; Object is empty for a creation.
	Kind   string
	Object string
	// Name is the name Home Assistant has for the object now.
	Name string
	// Before is absent for a creation, After for a deletion.
	Before json.RawMessage
	After  json.RawMessage
	// Note is a remark of the server on what the change brings with it.
	Note phrase.Note
	// Attached is what Home Assistant keeps beside an object a deletion
	// removes and gives back on an undo; Referrers are the entities that
	// name it. Both are for a deletion only, and shown to the owner alone.
	Attached  json.RawMessage
	Referrers []string
}

// MaxDifferenceBytes bounds the two states of a difference together. A
// larger change is refused, not cut: the owner approves what is shown.
const MaxDifferenceBytes = 64 << 10

// Request is one call as the owner is shown it. Every field comes from the
// server: the sentence from the tool's declaration, the names from Home
// Assistant, the arguments after redaction.
type Request struct {
	// ID names the request on the page. It is not shown to the client.
	ID string
	// Key binds the request to client, tool and arguments; see Key.
	Key    string
	Client string
	Tool   string
	// Sentence states what the call would do. It is rendered when it is
	// shown: in English for the audit log, in the administrator's
	// language on the page.
	Sentence  phrase.Sentence
	Arguments json.RawMessage
	Entities  []Entity
	// Change is set for a call that changes configuration.
	Change    *Difference
	CreatedAt time.Time
	// Expires is when the request stops waiting.
	Expires time.Time
}

// Summary states in the language what the call would do, with the states it
// sets on its entities where they are part of what is approved.
func (r *Request) Summary(l phrase.Language) string {
	var sets []phrase.Set
	for i := range r.Entities {
		for _, to := range r.Entities[i].Sets {
			sets = append(sets, phrase.Set{Object: r.Entities[i].ID, To: to})
		}
	}
	return r.Sentence.In(l) + phrase.Sets(sets, l)
}

// Appender is the audit log as the store uses it.
type Appender interface {
	Append(ctx context.Context, entry audit.Entry) (audit.Receipt, error)
}

type item struct {
	Request
	status   Status
	approver string
	// expires is when the item is forgotten in its current status.
	expires time.Time
	// holder is closed to wake the one call that stays on the line for the
	// decision; nil where none does. told says that a decision woke one.
	holder chan struct{}
	told   bool
}

// Notify is told when the first request starts to wait and when the last
// one stops. It learns nothing about the requests.
type Notify func(ctx context.Context, waiting bool)

// Store holds the requests. It is safe for concurrent use.
type Store struct {
	audit  Appender
	notify Notify

	mu    sync.Mutex
	items map[string]*item // by Key
	now   func() time.Time

	// announceMu serialises calls of notify, so that they arrive in the
	// order of the changes. announced is what notify was told last.
	announceMu sync.Mutex
	announced  bool
}

// New returns an empty store that records decisions in the audit log and
// reads the time from now. notify may be nil.
func New(log Appender, notify Notify, now func() time.Time) *Store {
	return &Store{audit: log, notify: notify, items: map[string]*item{}, now: now}
}

// announce tells notify whether something waits, if that changed. It is
// called without the lock: notify may take its time.
func (s *Store) announce(ctx context.Context) {
	if s.notify == nil {
		return
	}
	s.announceMu.Lock()
	defer s.announceMu.Unlock()
	s.mu.Lock()
	now := s.now()
	waiting := false
	for _, it := range s.items {
		waiting = waiting || (it.status == Waiting && now.Before(it.expires))
	}
	s.mu.Unlock()
	if waiting != s.announced {
		s.announced = waiting
		s.notify(ctx, waiting)
	}
}

// Sweep forgets what has expired, records it, and tells notify if nothing
// waits any more. The server calls it from time to time, so that an expiry
// does not wait for the next call to be noticed.
func (s *Store) Sweep(ctx context.Context) {
	s.mu.Lock()
	s.prune(ctx, s.now())
	s.mu.Unlock()
	s.announce(ctx)
}

// Key returns the hash that binds an approval to a client, a tool and
// arguments. Arguments that are the same JSON value give the same key
// whatever the order of their object keys or their spacing; any other
// difference gives another key.
func Key(client, tool string, args json.RawMessage) (string, error) {
	return key(client, tool, args)
}

// KeyBoundTo is Key for a call that replaces something: the approval is
// bound, beyond client, tool and arguments, to the state the owner was
// shown as the present one. state identifies that state; a call against
// another state has another key.
func KeyBoundTo(client, tool string, args json.RawMessage, state string) (string, error) {
	return key(client, tool, args, []byte("state"), []byte(state))
}

func key(client, tool string, args json.RawMessage, more ...[]byte) (string, error) {
	canonical := []byte("null")
	if len(bytes.TrimSpace(args)) > 0 {
		dec := json.NewDecoder(bytes.NewReader(args))
		// Numbers keep their digits: 1 and 1.0 are different arguments.
		dec.UseNumber()
		var value any // any: arbitrary JSON, decoded only to be encoded again
		if err := dec.Decode(&value); err != nil {
			return "", fmt.Errorf("approval: arguments are not JSON: %w", err)
		}
		if dec.More() {
			return "", errors.New("approval: arguments are more than one JSON value")
		}
		// encoding/json writes object keys sorted.
		var err error
		if canonical, err = json.Marshal(value); err != nil {
			return "", fmt.Errorf("approval: encode arguments: %w", err)
		}
	}
	h := sha256.New()
	for _, part := range append([][]byte{[]byte(client), []byte(tool), canonical}, more...) {
		// Each part is preceded by its length, so that no two different
		// triples give the same bytes.
		h.Write([]byte(strconv.Itoa(len(part)) + ":"))
		h.Write(part)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Resolve says where the call described by req stands, and parks it if it
// is new. req needs Key, Client, Tool, Sentence, Arguments and Entities.
//
// An approval is reported once, with the administrator who gave it, and is
// gone afterwards: the caller runs the call now or not at all.
//
// covered, if not nil, says whether another approval covers the call, a work
// session's (ADR 0057). It is asked only where no administrator has decided
// on this very call: a call that was denied stays denied, and one approved by
// itself uses up nothing of the other approval. Where it says yes, a request
// that waits for the same call is withdrawn, so that the owner is not asked
// for what has run. It is called with the store locked, so that no decision
// falls between the two; it must not call the store.
func (s *Store) Resolve(ctx context.Context, req *Request, covered func() bool) (status Status, approver string, err error) {
	if encoded, err := json.Marshal(req.Arguments); err != nil || len(encoded) > maxArguments {
		return Waiting, "", ErrTooLarge
	}
	defer s.announce(ctx)
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	s.prune(ctx, now)

	it, known := s.items[req.Key]
	if known && it.status != Waiting {
		if it.status == Approved {
			delete(s.items, req.Key)
		}
		return it.status, it.approver, nil
	}
	if covered != nil && covered() {
		if known {
			delete(s.items, req.Key)
			if it.holder != nil {
				// An earlier call on the line for it is told that it waits.
				close(it.holder)
			}
		}
		return Covered, "", nil
	}
	if known {
		return Waiting, "", nil
	}
	waiting := 0
	for _, it := range s.items {
		if it.Client == req.Client && it.status == Waiting {
			waiting++
		}
	}
	if waiting >= maxWaitingPerClient {
		return TooMany, "", nil
	}
	id := make([]byte, 8)
	if _, err := rand.Read(id); err != nil {
		return Waiting, "", fmt.Errorf("approval: %w", err)
	}
	parked := detached(req)
	parked.ID = hex.EncodeToString(id)
	parked.CreatedAt = now
	parked.Expires = now.Add(WaitFor)
	s.items[req.Key] = &item{Request: parked, status: Waiting, expires: parked.Expires}
	return Waiting, "", nil
}

// Await waits until the request with the key is decided and says whether it
// was; false means that ctx ended, that another call took the wait over, or
// that no such request waits. It uses nothing up: the caller makes its call
// again, and Resolve answers that one as it answers any other.
//
// One call waits for a request, the newest: a client whose own time ran out
// and that calls again would otherwise leave a call behind that nobody
// listens to, and that one would run. A decision is told to one call only,
// for the same reason.
func (s *Store) Await(ctx context.Context, key string) bool {
	s.mu.Lock()
	it, ok := s.items[key]
	if !ok || ctx.Err() != nil {
		s.mu.Unlock()
		return false
	}
	if it.status != Waiting {
		first := !it.told
		it.told = true
		s.mu.Unlock()
		return first
	}
	if it.holder != nil {
		close(it.holder)
	}
	mine := make(chan struct{})
	it.holder = mine
	s.mu.Unlock()

	select {
	case <-mine:
	case <-ctx.Done():
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if it.holder != mine {
		return false
	}
	it.holder = nil
	if it.status != Waiting && ctx.Err() != nil {
		// Decided as this caller left: the decision is still to be told.
		it.told = false
	}
	return it.status != Waiting && ctx.Err() == nil
}

// detached returns a copy of the request that shares nothing with it, so
// that what the owner is shown cannot be changed after it was parked.
func detached(req *Request) Request {
	out := *req
	out.Arguments = bytes.Clone(req.Arguments)
	out.Entities = append([]Entity(nil), req.Entities...)
	for i := range out.Entities {
		out.Entities[i].Rules, out.Entities[i].Sets = slices.Clone(out.Entities[i].Rules), slices.Clone(out.Entities[i].Sets)
	}
	if req.Change != nil {
		change := *req.Change
		change.Before, change.After = bytes.Clone(change.Before), bytes.Clone(change.After)
		out.Change = &change
	}
	return out
}

// Pending returns the requests that wait for a decision, oldest first.
func (s *Store) Pending() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	var out []Request
	for _, it := range s.items {
		if it.status == Waiting && now.Before(it.expires) {
			out = append(out, detached(&it.Request))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.Before(out[j].CreatedAt)
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// Decide records an administrator's decision on the waiting request with
// the given ID. The decision takes effect only once it is in the audit log.
func (s *Store) Decide(ctx context.Context, id string, approve bool, by string) error {
	defer s.announce(ctx)
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	s.prune(ctx, now)
	var found *item
	for _, it := range s.items {
		if it.ID == id && it.status == Waiting {
			found = it
		}
	}
	if found == nil || id == "" {
		return ErrUnknown
	}
	entry := audit.Entry{
		Event: "action_denied", Client: found.Client, Tool: found.Tool, Arguments: found.Arguments,
		Decision: "denied", Approver: by, Result: recorded(found.Summary(phrase.English)),
	}
	if approve {
		entry.Event, entry.Decision = "action_approved", "approved"
	}
	if _, err := s.audit.Append(ctx, entry); err != nil {
		return fmt.Errorf("approval: record decision: %w", err)
	}
	found.status, found.approver = Denied, by
	if approve {
		found.status = Approved
	}
	found.expires = now.Add(UseWithin)
	if found.holder != nil {
		found.told = true
		close(found.holder)
	}
	return nil
}

// WithdrawAll takes back every request that waits and every approval not
// yet used, for the reason why, and says how many. Each is recorded with an
// outcome of its own, and a call on the line for one is told to ask again:
// it is then decided as things are now. What was denied stays denied.
//
// Whoever stops calls ends what lets them in first and withdraws then: a
// call that parks its request afterwards has to look again (the gate does).
// It does not tell notify, which may take its time while a caller holds a
// lock of its own; the next Sweep does.
func (s *Store) WithdrawAll(ctx context.Context, why string) int {
	return s.withdraw(ctx, why, func(*item) bool { return true })
}

// WithdrawClient is WithdrawAll for what one client asked for.
func (s *Store) WithdrawClient(ctx context.Context, client, why string) int {
	return s.withdraw(ctx, why, func(it *item) bool { return it.Client == client })
}

func (s *Store) withdraw(ctx context.Context, why string, which func(*item) bool) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.prune(ctx, s.now())
	n := 0
	for key, it := range s.items {
		if it.status == Denied || !which(it) {
			continue
		}
		n++
		delete(s.items, key)
		it.status = withdrawn
		if it.holder != nil {
			it.told = true
			close(it.holder)
		}
		// Best effort, as an expiry: nothing runs either way.
		_, _ = s.audit.Append(context.WithoutCancel(ctx), audit.Entry{
			Event: "action_withdrawn", Client: it.Client, Tool: it.Tool, Arguments: it.Arguments,
			Decision: "withdrawn", Approver: it.approver, Result: why + "; not run",
		})
	}
	return n
}

// maxResult bounds the sentence in a decision's record: encoded, where a
// byte can take six, it stays within the 64 KiB the gate gives a result.
const maxResult = 10 << 10

// recorded is a sentence as the audit log holds it: without a credential,
// which the page shows and the arguments beside it hold redacted, and cut
// to maxResult.
func recorded(sentence string) string {
	clean, _ := redact.String(sentence)
	if len(clean) > maxResult {
		clean = strings.ToValidUTF8(clean[:maxResult], "") + " … (cut)"
	}
	return clean
}

// prune forgets what has expired. A request that expired while waiting, and
// an approval that was never used, are recorded: the owner can see that
// nothing ran. Called with the lock held.
func (s *Store) prune(ctx context.Context, now time.Time) {
	for key, it := range s.items {
		if now.Before(it.expires) {
			continue
		}
		delete(s.items, key)
		if it.holder != nil && it.status == Waiting {
			// Nothing is decided any more: who waits is told so now.
			close(it.holder)
		}
		if it.status == Denied {
			continue
		}
		result := "expired without a decision; not run"
		if it.status == Approved {
			result = "approved, but the call was not repeated in time; not run"
		}
		// Best effort: the call did not run either way, and the request
		// itself is already on record as a tool call.
		_, _ = s.audit.Append(context.WithoutCancel(ctx), audit.Entry{
			Event: "action_expired", Client: it.Client, Tool: it.Tool, Arguments: it.Arguments,
			Decision: "expired", Approver: it.approver, Result: result,
		})
	}
}

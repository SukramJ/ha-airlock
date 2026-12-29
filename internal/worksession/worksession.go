// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package worksession holds the work session: an administrator's approval
// of a scope, for one client and a time (ADR 0057). It is the sibling of
// package approval, which holds the approvals of single calls.
//
// The store answers one question: may a call that waits for the owner run
// under the open session? It decides that from the class of the call, what
// is done and to which object, and from the numbers left. What only the
// gate can know keeps a call from being asked about at all: an entity the
// lock minimum guards, content that is not read whole, acts on an entity a
// rule sets to ask or sends a message, a move to another area or floor, a
// new name for an entity whose control waits.
//
// Nothing here is reachable for the MCP client. The session lives in
// memory; a restart ends it, and Load records that.
package worksession

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// The audit log's events of a session. Each record names its session. The
// last of each is read by Load, so a log that is read by it has to be told
// that they stand.
const (
	EventOpened   = "session_opened"
	EventEnded    = "session_ended"
	EventReviewed = "session_reviewed"
)

const (
	// idleAfter is how long a session stays open without a covered call.
	idleAfter = 15 * time.Minute
	// maxAppActions is how many starts, stops and restarts of Apps one
	// session covers.
	maxAppActions = 10
	// maxBackups is how many backups one session covers.
	maxBackups = 1
	// maxRefused is the refused write that ends the session.
	maxRefused = 5
)

var (
	// ErrInvalid reports a session that cannot be opened as asked for.
	ErrInvalid = errors.New("work session: not a valid scope or number")
	// ErrOpen reports that a session is open already.
	ErrOpen = errors.New("work session: one is open already")
	// ErrUnreviewed reports that the last session was not reviewed.
	ErrUnreviewed = errors.New("work session: the last one has not been reviewed")
	// ErrUnknown reports a session that is not the one open, or not the one
	// that waits for its review.
	ErrUnknown = errors.New("work session: no such session")
)

// Reason says why a session ended.
type Reason string

const (
	// ReasonTime is the time approved being up.
	ReasonTime Reason = "time"
	// ReasonIdle is no covered call for too long.
	ReasonIdle Reason = "idle"
	// ReasonClock is a clock set back to before the opening: how long the
	// session has been open can no longer be told by it.
	ReasonClock Reason = "clock"
	// ReasonAdministrator is an administrator ending it.
	ReasonAdministrator Reason = "administrator"
	// ReasonDenied is an administrator denying a call of the client.
	ReasonDenied Reason = "denied"
	// ReasonRefused is too many writes refused.
	ReasonRefused Reason = "refused"
	// ReasonKillSwitch is the kill switch engaged.
	ReasonKillSwitch Reason = "kill_switch"
	// ReasonRules is a change of the owner's rules.
	ReasonRules Reason = "rules"
	// ReasonRevoked is the client's access ended.
	ReasonRevoked Reason = "revoked"
	// ReasonProfile is the client no longer having the local profile.
	ReasonProfile Reason = "profile"
	// ReasonRestart is the server having stopped with the session open.
	ReasonRestart Reason = "restart"
)

// Scope is what an administrator ticked.
type Scope struct {
	// Registries are helpers, areas, labels and names.
	Registries bool `json:"registries,omitempty"`
	Dashboards bool `json:"dashboards,omitempty"`
	// Acting are scenes, scripts and automations.
	Acting bool `json:"acting,omitempty"`
	// Existing extends Acting to those the session did not create.
	Existing bool `json:"existing,omitempty"`
	Backup   bool `json:"backup,omitempty"`
	// Apps are the slugs of the Apps that may be started, stopped and
	// restarted.
	Apps []string `json:"apps,omitempty"`
	// Control is the direct control of an entity a rule sets to ask.
	Control bool `json:"control,omitempty"`
}

// Numbers are what an administrator chooses within the maxima.
type Numbers struct {
	Minutes int `json:"minutes"`
	// Writes is how many calls the session covers, of whatever kind.
	Writes int `json:"writes"`
	// Automations is how many automations may be created.
	Automations int `json:"automations"`
	// Existing is how many scenes, scripts and automations the session did
	// not create may be changed or deleted, under the tick for them.
	Existing int `json:"existing"`
}

// Defaults are the numbers proposed to the administrator.
func Defaults() Numbers { return Numbers{Minutes: 30, Writes: 30, Automations: 5, Existing: 10} }

// Maxima are the largest numbers a session can be opened with.
func Maxima() Numbers { return Numbers{Minutes: 120, Writes: 60, Automations: 10, Existing: 20} }

// Request is a session as an administrator asks for it on the page.
type Request struct {
	Client string
	// Profile is the client's profile, RulesHash the hash of the rule set
	// in force. The session ends when a call shows another of either.
	Profile   string
	RulesHash string
	Scope     Scope
	Numbers   Numbers
}

// valid reports what keeps the session from being opened. A number out of
// range is refused, not cut: what is opened is what the administrator read.
func (r *Request) valid() error {
	most, s := Maxima(), &r.Scope
	switch {
	case r.Client == "":
		return fmt.Errorf("%w: no client", ErrInvalid)
	case r.Profile != rules.ProfileLocal:
		return fmt.Errorf("%w: the client's profile is not local", ErrInvalid)
	case r.RulesHash == "":
		return fmt.Errorf("%w: no rule set", ErrInvalid)
	case !s.Registries && !s.Dashboards && !s.Acting && !s.Backup && !s.Control && len(s.Apps) == 0:
		return fmt.Errorf("%w: the scope is empty", ErrInvalid)
	case s.Existing && !s.Acting:
		return fmt.Errorf("%w: existing objects without scenes, scripts and automations", ErrInvalid)
	case slices.Contains(s.Apps, ""):
		return fmt.Errorf("%w: an App without a slug", ErrInvalid)
	}
	for _, n := range []struct {
		name             string
		value, from, end int
	}{
		{"minutes", r.Numbers.Minutes, 1, most.Minutes},
		{"writes", r.Numbers.Writes, 1, most.Writes},
		{"automations", r.Numbers.Automations, 0, most.Automations},
		{"existing", r.Numbers.Existing, 0, most.Existing},
	} {
		if n.value < n.from || n.value > n.end {
			return fmt.Errorf("%w: %s is %d, not %d to %d", ErrInvalid, n.name, n.value, n.from, n.end)
		}
	}
	return nil
}

// Action is what a call does to its object.
type Action string

const (
	// Create makes a new object.
	Create Action = "create"
	// Change changes an object that is there.
	Change Action = "change"
	// Delete removes one.
	Delete Action = "delete"
	// Act does something that is no change of configuration: a system
	// action, or control.
	Act Action = "act"
)

// Call is a call that waits for the owner, as the gate read it.
type Call struct {
	Client    string
	Profile   string
	RulesHash string
	Class     rules.Class
	Action    Action
	// Object identifies what is changed or deleted, the way Left was told
	// of it; for an App it is the slug. Empty for a creation.
	Object string
	// OwnOnly says that only an object the session created may be changed.
	OwnOnly bool
	// State identifies the state the call would replace or delete, the way
	// Left was told of it. Empty for a creation and for what is no change of
	// configuration.
	State string
}

// Cover is the approval a covered call runs with.
type Cover struct {
	Session string
	// Approver is the administrator who opened the session.
	Approver string
}

// Used is what of a session's numbers is used up.
type Used struct {
	Writes      int `json:"writes"`
	Automations int `json:"automations"`
	Existing    int `json:"existing"`
	AppActions  int `json:"app_actions"`
	Backups     int `json:"backups"`
	Refused     int `json:"refused"`
}

// Session is the open session as the page shows it.
type Session struct {
	ID       string
	Client   string
	Approver string
	Scope    Scope
	Numbers  Numbers
	Used     Used
	Opened   time.Time
	// Until is when the time is up, IdleUntil when the session ends without
	// a further covered call.
	Until, IdleUntil time.Time
}

// Review is an ended session no administrator has acknowledged yet.
type Review struct {
	ID       string
	Client   string
	Approver string
	Scope    Scope
	Numbers  Numbers
	Opened   time.Time
	// Ended is when the end was recorded; Reason is why.
	Ended  time.Time
	Reason Reason
	// Used is nil after a restart: what was used was in memory only.
	Used *Used
}

// Clock tells the time of day, and beside it a time that only runs on. A
// session ends by whichever says so first: the time of day can be set back,
// and the other can stand still while the machine sleeps.
type Clock func() (wall time.Time, running time.Duration)

// SystemClock is the machine's clock.
func SystemClock() Clock {
	start := time.Now()
	return func() (time.Time, time.Duration) {
		now := time.Now()
		// Without Round, comparing two times would use the running reading.
		return now.Round(0), now.Sub(start)
	}
}

// Log is the audit log as the store uses it.
type Log interface {
	Append(ctx context.Context, entry audit.Entry) (audit.Receipt, error)
	Last(ctx context.Context, event string) (audit.Record, bool, error)
}

// moment is one reading of the Clock.
type moment struct {
	wall    time.Time
	running time.Duration
}

// since reports whether d has passed since the moment, by either reading.
func (m moment) since(then moment, d time.Duration) bool {
	return m.running-then.running >= d || !m.wall.Before(then.wall.Add(d))
}

// open is the open session.
type open struct {
	id, approver string
	Request
	used Used
	// opened is the opening, active the last covered call or the opening.
	opened, active moment
	// created are the objects the session created and has not deleted, each
	// with the state the session left it in: an object in another state is
	// no longer the session's own, whoever changed it, or made another one
	// under its identifier.
	created map[string]string
	// touched are the others it changed or deleted under the tick for them.
	touched map[string]bool
}

// Store holds the one session. It is safe for concurrent use.
type Store struct {
	log   Log
	clock Clock

	mu   sync.Mutex
	open *open
	// review is the last session while nobody has acknowledged it.
	review *Review

	// changed holds one signal while a session was opened, ended or
	// reviewed since it was last read.
	changed chan struct{}
}

// Changed gives a signal after a session was opened, ended or reviewed. It
// says that something changed, not what: whoever reads it asks Current and
// Pending. One reader is served.
func (s *Store) Changed() <-chan struct{} { return s.changed }

// tell leaves the signal of Changed. It never waits: one that was not read
// yet stands for this change too.
func (s *Store) tell() {
	select {
	case s.changed <- struct{}{}:
	default:
	}
}

// openedArgs are the arguments of the record of an opening.
type openedArgs struct {
	Scope   Scope   `json:"scope"`
	Numbers Numbers `json:"numbers"`
}

// endedArgs are the arguments of the record of an end.
type endedArgs struct {
	Reason Reason `json:"reason"`
	Used   *Used  `json:"used,omitempty"`
}

// Load returns a store without an open session. A session the log holds
// without its end was open when the server stopped: Load records its end.
// The last session waits for its review until the log holds one.
func Load(ctx context.Context, log Log, clock Clock) (*Store, error) {
	s := &Store{log: log, clock: clock, changed: make(chan struct{}, 1)}
	opened, found, err := log.Last(ctx, EventOpened)
	if err != nil {
		return nil, fmt.Errorf("work session: read the last opening: %w", err)
	}
	ended, hasEnd, err := log.Last(ctx, EventEnded)
	if err != nil {
		return nil, fmt.Errorf("work session: read the last end: %w", err)
	}
	reviewed, hasReview, err := log.Last(ctx, EventReviewed)
	if err != nil {
		return nil, fmt.Errorf("work session: read the last review: %w", err)
	}
	if !found {
		return s, nil
	}
	r := &Review{ID: opened.Session, Client: opened.Client, Approver: opened.Approver, Opened: opened.Time}
	// The log's chain holds, so arguments that cannot be read were written
	// by another version: the session still ends and waits for its review.
	var as openedArgs
	if json.Unmarshal(opened.Arguments, &as) == nil {
		r.Scope, r.Numbers = as.Scope, as.Numbers
	}
	if hasEnd && ended.Session == opened.Session {
		var how endedArgs
		if json.Unmarshal(ended.Arguments, &how) == nil {
			r.Reason, r.Used = how.Reason, how.Used
		}
		r.Ended = ended.Time
	} else {
		r.Reason = ReasonRestart
		r.Ended, _ = clock()
		if err := s.recordEnd(ctx, r, ""); err != nil {
			return nil, err
		}
	}
	if !hasReview || reviewed.Session != opened.Session {
		s.review = r
	}
	return s, nil
}

// Open opens a session for the administrator by and returns its id. It
// takes effect only once it is in the audit log.
func (s *Store) Open(ctx context.Context, req *Request, by string) (string, error) {
	if by == "" {
		return "", fmt.Errorf("%w: no administrator", ErrInvalid)
	}
	if err := req.valid(); err != nil {
		return "", err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.settle(ctx)
	switch {
	case s.open != nil:
		return "", ErrOpen
	case s.review != nil:
		return "", ErrUnreviewed
	}
	raw := make([]byte, 8)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("work session: %w", err)
	}
	next := &open{
		id: hex.EncodeToString(raw), approver: by, Request: *req,
		opened: now, active: now, created: map[string]string{}, touched: map[string]bool{},
	}
	next.Scope = req.Scope.clone()
	args, err := json.Marshal(openedArgs{next.Scope, next.Numbers})
	if err != nil {
		return "", fmt.Errorf("work session: encode the opening: %w", err)
	}
	if _, err := s.log.Append(ctx, audit.Entry{
		Event: EventOpened, Session: next.id, Client: req.Client, Approver: by,
		RulesHash: req.RulesHash, Arguments: args,
	}); err != nil {
		return "", fmt.Errorf("work session: record the opening: %w", err)
	}
	s.open = next
	s.tell()
	return next.id, nil
}

// Take reports whether the call runs under the open session, and counts it
// if so. What was counted is not given back, whatever becomes of the call.
// A call that is not covered waits for the owner as without a session.
func (s *Store) Take(ctx context.Context, call *Call) (Cover, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.settle(ctx)
	o := s.open
	if o == nil || call.Client != o.Client {
		return Cover{}, false
	}
	// What ends the session when it changes is compared with each call as
	// well: a change nobody told the store of covers nothing.
	if call.Profile != o.Profile {
		s.endQuietly(ctx, ReasonProfile)
		return Cover{}, false
	}
	if call.RulesHash != o.RulesHash {
		s.endQuietly(ctx, ReasonRules)
		return Cover{}, false
	}
	if o.used.Writes >= o.Numbers.Writes || !o.take(call) {
		return Cover{}, false
	}
	o.used.Writes++
	o.active = now
	return Cover{Session: o.id, Approver: o.approver}, true
}

// Covers reports whether Take would let the call run now. It counts nothing
// and ends nothing: it is for a forecast.
func (s *Store) Covers(ctx context.Context, call *Call) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.settle(ctx)
	o := s.open
	if o == nil || call.Client != o.Client || call.Profile != o.Profile || call.RulesHash != o.RulesHash || o.used.Writes >= o.Numbers.Writes {
		return false
	}
	tried := *o
	tried.created, tried.touched = maps.Clone(o.created), maps.Clone(o.touched)
	return tried.take(call)
}

// Holds reports whether the session a call was covered by is still open.
// The gate asks it directly before the write is sent.
func (s *Store) Holds(ctx context.Context, session string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.settle(ctx)
	return s.open != nil && s.open.id == session
}

// Left tells the store in which state a call covered by the session left the
// object it created, or changed. It does nothing once the session has ended,
// and for a change of an object that is not the session's own.
func (s *Store) Left(session string, class rules.Class, object, state string, created bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.open == nil || s.open.id != session || object == "" || state == "" {
		return
	}
	key := objectKey(class, object)
	if _, own := s.open.created[key]; own || created {
		s.open.created[key] = state
	}
}

// Disown tells the store that somebody undid a change of the object: it is no
// longer the session's own, also where another one is made in its state.
func (s *Store) Disown(class rules.Class, object string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.open != nil {
		delete(s.open.created, objectKey(class, object))
	}
}

// Refused counts a write of the client that the rules or a check refused.
// The last one allowed for ends the session: it is what probing looks like.
func (s *Store) Refused(ctx context.Context, client string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.settle(ctx)
	if s.open == nil || s.open.Client != client {
		return
	}
	s.open.used.Refused++
	if s.open.used.Refused >= maxRefused {
		s.endQuietly(ctx, ReasonRefused)
	}
}

// End ends the session with the id for the administrator by.
//
// This and every other end takes effect even if it cannot be recorded: the
// error says that it could not, and the next start records it.
func (s *Store) End(ctx context.Context, session, by string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.settle(ctx)
	if s.open == nil || s.open.id != session {
		return ErrUnknown
	}
	return s.end(ctx, ReasonAdministrator, by)
}

// EndAny ends the open session, whichever it is, and does nothing without
// one: for what concerns every client, the kill switch and the rules.
func (s *Store) EndAny(ctx context.Context, reason Reason) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.settle(ctx)
	if s.open == nil {
		return nil
	}
	return s.end(ctx, reason, "")
}

// EndClient ends the open session if it is the client's, and does nothing
// otherwise: for a denied call, and a client whose access or profile
// changed.
func (s *Store) EndClient(ctx context.Context, client string, reason Reason) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.settle(ctx)
	if s.open == nil || s.open.Client != client {
		return nil
	}
	return s.end(ctx, reason, "")
}

// Sweep ends a session whose time is up. The server calls it from time to
// time, so that the end does not wait for the next call to be recorded.
func (s *Store) Sweep(ctx context.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.settle(ctx)
}

// Current returns the open session, nil without one.
func (s *Store) Current(ctx context.Context) *Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.settle(ctx)
	o := s.open
	if o == nil {
		return nil
	}
	return &Session{
		ID: o.id, Client: o.Client, Approver: o.approver, Scope: o.Scope.clone(), Numbers: o.Numbers, Used: o.used,
		Opened: o.opened.wall, Until: o.opened.wall.Add(o.duration()), IdleUntil: o.active.wall.Add(idleAfter),
	}
}

// Pending returns the ended session that waits for its review, nil without
// one.
func (s *Store) Pending(ctx context.Context) *Review {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.settle(ctx)
	if s.review == nil {
		return nil
	}
	r := *s.review
	r.Scope = r.Scope.clone()
	if r.Used != nil {
		used := *r.Used
		r.Used = &used
	}
	return &r
}

// Acknowledge records that the administrator by has reviewed the session.
// It takes effect only once it is recorded.
func (s *Store) Acknowledge(ctx context.Context, session, by string) error {
	if by == "" {
		return fmt.Errorf("%w: no administrator", ErrInvalid)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.review == nil || s.review.ID != session {
		return ErrUnknown
	}
	if _, err := s.log.Append(ctx, audit.Entry{
		Event: EventReviewed, Session: session, Client: s.review.Client, Approver: by,
	}); err != nil {
		return fmt.Errorf("work session: record the review: %w", err)
	}
	s.review = nil
	s.tell()
	return nil
}

func (s *Store) now() moment {
	wall, running := s.clock()
	return moment{wall, running}
}

// settle ends a session whose time is up and returns the time it went by.
// Called with the lock held.
func (s *Store) settle(ctx context.Context) moment {
	now := s.now()
	if s.open != nil {
		if reason, over := s.open.over(now); over {
			s.endQuietly(ctx, reason)
		}
	}
	return now
}

// endQuietly is end where nobody is there to be told that it could not be
// recorded. The error is not lost: an audit log that failed takes no more
// entries and says so itself, every call then fails, and the next start
// records the end. Called with the lock held.
func (s *Store) endQuietly(ctx context.Context, reason Reason) {
	_ = s.end(ctx, reason, "")
}

// end ends the open session, first in effect and then on record. Called
// with the lock held.
func (s *Store) end(ctx context.Context, reason Reason, by string) error {
	o := s.open
	used := o.used
	s.open = nil
	s.review = &Review{
		ID: o.id, Client: o.Client, Approver: o.approver, Scope: o.Scope, Numbers: o.Numbers,
		Opened: o.opened.wall, Ended: s.now().wall, Reason: reason, Used: &used,
	}
	s.tell()
	return s.recordEnd(ctx, s.review, by)
}

// recordEnd records the end r states. It does not depend on whoever caused
// it still being there.
func (s *Store) recordEnd(ctx context.Context, r *Review, by string) error {
	args, err := json.Marshal(endedArgs{r.Reason, r.Used})
	if err != nil {
		return fmt.Errorf("work session: encode the end: %w", err)
	}
	if _, err := s.log.Append(context.WithoutCancel(ctx), audit.Entry{
		Event: EventEnded, Session: r.ID, Client: r.Client, Approver: by, Arguments: args,
	}); err != nil {
		return fmt.Errorf("work session: record the end: %w", err)
	}
	return nil
}

func (o *open) duration() time.Duration { return time.Duration(o.Numbers.Minutes) * time.Minute }

// over reports whether the session has ended by the clock, and why.
func (o *open) over(now moment) (Reason, bool) {
	switch {
	case now.since(o.opened, o.duration()):
		return ReasonTime, true
	case now.since(o.active, idleAfter):
		return ReasonIdle, true
	case now.wall.Before(o.opened.wall):
		return ReasonClock, true
	}
	return "", false
}

// The classes of configuration a session can cover, by the tick that covers
// them. A class that is in none of them, and is neither a backup, an App's
// nor control, waits for its click: an update, a restart of Core and
// whatever is added later.
var (
	registries = []rules.Class{
		rules.Configure("helper"), rules.Configure("area"), rules.Configure("label"), rules.Configure("entity"),
	}
	dashboards = []rules.Class{rules.Configure("dashboard")}
	automation = rules.Configure("automation")
	acting     = []rules.Class{rules.Configure("scene"), rules.Configure("script"), automation}
)

// take reports whether the scope and the numbers cover the call, and counts
// it against every number but the writes.
func (o *open) take(call *Call) bool {
	switch {
	case o.Scope.Registries && slices.Contains(registries, call.Class),
		o.Scope.Dashboards && slices.Contains(dashboards, call.Class):
		return o.takeQuiet(call)
	case o.Scope.Acting && slices.Contains(acting, call.Class):
		return o.takeActing(call)
	case call.Action != Act:
		return false
	case o.Scope.Backup && call.Class == rules.SystemBackup:
		return count(&o.used.Backups, maxBackups)
	case call.Class == rules.SystemApp && call.Object != "" && slices.Contains(o.Scope.Apps, call.Object):
		return count(&o.used.AppActions, maxAppActions)
	case o.Scope.Control && call.Class == rules.Control:
		return true
	}
	return false
}

// takeQuiet decides for configuration that does not act by itself: it is
// created and changed, and deleted where the session created it.
func (o *open) takeQuiet(call *Call) bool {
	switch call.Action {
	case Create:
		return true
	case Change:
		own := o.own(call)
		return call.Object != "" && (own || !call.OwnOnly)
	case Delete:
		return o.deleteOwn(call)
	case Act:
	}
	return false
}

// takeActing decides for scenes, scripts and automations: created, and
// changed or deleted where the session created them, or under the tick for
// existing ones.
func (o *open) takeActing(call *Call) bool {
	key := objectKey(call.Class, call.Object)
	switch call.Action {
	case Create:
		return call.Class != automation || count(&o.used.Automations, o.Numbers.Automations)
	case Change:
		if o.own(call) {
			return true
		}
	case Delete:
		if o.deleteOwn(call) {
			return true
		}
	case Act:
		return false
	default:
		return false
	}
	if !o.Scope.Existing || call.Object == "" {
		return false
	}
	// The number is of objects: a second change of the same one is free. One
	// that has the identifier after a deletion is another object.
	if !o.touched[key] && !count(&o.used.Existing, o.Numbers.Existing) {
		return false
	}
	o.touched[key] = call.Action != Delete
	return true
}

// own reports whether the session created the object a change is of, and it
// still is as the session left it. One found in another state is not the
// session's from then on: the change would otherwise leave someone else's
// object in a state the session knows.
func (o *open) own(call *Call) bool {
	key := objectKey(call.Class, call.Object)
	left, created := o.created[key]
	if created && left != call.State {
		delete(o.created, key)
		return false
	}
	return created
}

// deleteOwn reports whether the session created the object and it is as the
// session left it, and forgets that it did: an object that has its identifier
// later is another one.
func (o *open) deleteOwn(call *Call) bool {
	key := objectKey(call.Class, call.Object)
	if left, created := o.created[key]; !created || left != call.State {
		return false
	}
	delete(o.created, key)
	return true
}

// count adds one to n and reports true, or false where n is at most.
func count(n *int, most int) bool {
	if *n >= most {
		return false
	}
	*n++
	return true
}

func objectKey(class rules.Class, object string) string { return string(class) + "\x00" + object }

// clone returns a copy that shares nothing with the scope.
func (s Scope) clone() Scope {
	s.Apps = slices.Clone(s.Apps)
	return s
}

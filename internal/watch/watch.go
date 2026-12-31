// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package watch watches Home Assistant's registries and says which entity
// a change there opened under the owner's rules (ADR 0007, step 7).
//
// An event is a trigger for what opened: on each, after a quiet spell,
// the watcher reads every entity afresh, as the page's in-force view does,
// and compares it with a baseline, what the owner last accepted. A change
// that opens nothing advances the baseline silently; one that opens a
// class of call to a client is recorded in the audit log once and stays
// pending until an administrator acknowledges it or it opens nothing any
// more. Missed events, a lost connection and a restart all end in the
// same full read.
//
// The watcher also keeps the lineage of each entity id (internal/lineage,
// ADR 0036): every full read records which ids are registered and which
// went, and an entity registry event that names a removal is recorded at
// once. That is the one thing taken from an event's payload, and it can
// only cut what leaves.
//
// The gate never reads the watcher: every tool call reads Home Assistant
// afresh. A repository guard keeps the gate's packages from importing
// this one.
package watch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"slices"
	"sync"
	"syscall"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/datafile"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/lineage"
	"github.com/SukramJ/ha-airlock/internal/redact"
	"github.com/SukramJ/ha-airlock/internal/resolve"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// EventTypes are the events of the registries a selector reads: entities,
// devices, areas, floors and labels (helpers/entity_registry.py:86-88,
// device_registry.py:79-81, area_registry.py:36-38, floor_registry.py:27-29,
// label_registry.py:24-26 @cb180946f06). Core lets a user who is not an
// administrator subscribe to each (auth/permissions/events.py:30-50).
var EventTypes = []string{
	"entity_registry_updated", "device_registry_updated", "area_registry_updated",
	"floor_registry_updated", "label_registry_updated",
}

// scenesReloaded is the event Core fires once it loaded its scenes again
// (components/homeassistant/scene.py:214 @cdb49efc161). It needs an
// administrator, as ha-airlock's user is one
// (components/websocket_api/commands.py:206-215). It names no change of a
// registry and starts no pass.
const scenesReloaded = "scene_reloaded"

// Core is what a pass reads Home Assistant through.
type Core interface {
	Call(ctx context.Context, command string, params, out any) error //nolint:revive // command-specific JSON: any is the encoding/json contract
}

// Listen subscribes to the event types and hands on each event, as
// provision.Core.Listen does, until ctx ends or the connection fails.
type Listen func(ctx context.Context, eventTypes []string, interval time.Duration, subscribed func(), on func(hacore.Event)) error

// Lineage is the record of when each entity id was first observed and
// last removed (internal/lineage, ADR 0036).
type Lineage interface {
	// Removed records that an event named the removal of the entity that
	// held id, at at.
	Removed(id string, at time.Time) error
	// Renamed records that an event named a rename of from to to, at at.
	Renamed(from, to string, at time.Time) error
	// Observe records a whole read of the registry: every id it found,
	// with the id of its registry entry, empty for one with a state only,
	// and the entry's modified_at. heard holds the ids an event named since
	// the read before, under the subscription that holds now; it returns
	// how many ids it cut for a change no event was heard of.
	Observe(present map[string]lineage.Seen, at time.Time, heard map[string]bool) (unheard int, err error)
}

// Rules is the rule set in force, as the gate decides by it.
type Rules interface {
	InForce() ([]rules.Rule, string, error)
}

// Appender is the audit log.
type Appender interface {
	Append(ctx context.Context, entry audit.Entry) (audit.Receipt, error)
}

// Pace is how often the watcher reads.
type Pace struct {
	// Quiet is how long the events must pause before a pass; Late bounds
	// how long a stream of events delays it.
	Quiet, Late time.Duration
	// Every is the pass that runs without an event: it sees entities
	// without a registry entry, which fire no registry event.
	Every time.Duration
	// Ping is the listening connection's ping interval.
	Ping time.Duration
	// RetryMin and RetryMax bound the wait before a lost connection is
	// opened again; it doubles from one to the other, except after a
	// refused connection, which waits RetryMin.
	RetryMin, RetryMax time.Duration
}

// DefaultPace is the pace the owner chose on 2026-12-02: two seconds of
// quiet, at most thirty late, a pass every hour.
func DefaultPace() Pace {
	return Pace{
		Quiet: 2 * time.Second, Late: 30 * time.Second, Every: time.Hour,
		Ping: 30 * time.Second, RetryMin: time.Second, RetryMax: time.Minute,
	}
}

// passTimeout bounds one pass's reads.
const passTimeout = 2 * time.Minute

// Config is what a Watcher is built from. Every field is required.
type Config struct {
	// Path is the baseline file.
	Path   string
	Core   Core
	Listen Listen
	// App is the slug of ha-airlock's own App, as the gate is given it.
	App   string
	Rules Rules
	// Lineage is written from every full read and every removal an event
	// names.
	Lineage Lineage
	// Modes learns the url_paths Core lists in YAML, read at every
	// subscription (ADR 0048).
	Modes Modes
	// Callers are the approved clients, each with the profile of a grant.
	Callers func() []rules.Caller
	Audit   Appender
	// Notify tells the owner, outside the page, whether an entity is
	// pending.
	Notify func(ctx context.Context, pending bool)
	// Scenes, if set, is called when Core loaded its scenes again.
	Scenes func()
	Logger *slog.Logger
	Now    func() time.Time
	Pace   Pace
}

// Modes is the record of the dashboards' modes, as internal/dashmodes keeps
// it.
type Modes interface {
	// Learn takes one reading of the url_paths Core lists in YAML; fresh
	// says it was taken right after a Core start and replaces the record.
	Learn(listed []string, fresh bool, at time.Time) (yaml []string, changed bool, err error)
}

// Phase is what the watcher is doing.
type Phase string

// The phases. Only Watching says the registries are followed; every other
// phase means a change may not have been seen yet.
const (
	// Starting: no pass has run on a live subscription yet.
	Starting Phase = "starting"
	// Watching: subscribed, and the last pass succeeded.
	Watching Phase = "watching"
	// Behind: the connection is lost; changes may pass unseen until it is
	// back and a pass has run.
	Behind Phase = "behind"
	// Unreadable: subscribed, but the last pass failed.
	Unreadable Phase = "unreadable"
)

// State is what the watcher is doing and found, from memory: reading it
// costs no read of Home Assistant.
type State struct {
	Phase Phase `json:"state"`
	// Since is when the baseline was taken whole; zero before.
	Since time.Time `json:"since"`
	// BehindSince is when the connection was lost, for Behind.
	BehindSince time.Time `json:"behind_since"`
	// Error is the redacted reason for Unreadable or Behind.
	Error string `json:"error,omitempty"`
	// Pending counts the entities the last pass found opened.
	Pending int `json:"pending"`
	// Skipped counts the entities the last pass could not compare: the
	// registries do not hold the area or the device they are said to lie
	// in. Each keeps its baseline and is compared once it can be placed.
	Skipped int `json:"skipped"`
}

// Watcher watches the registries.
type Watcher struct {
	cfg Config
	// work orders the passes and the acknowledgments: each compares with
	// the baseline and advances it.
	work sync.Mutex
	// mu guards the fields below.
	mu sync.Mutex
	// base is the baseline; nil until a pass has taken it where none
	// could be read.
	base  map[string]record
	noted map[string]string
	since time.Time
	// rebuild is why the next pass takes the present as the baseline.
	rebuild string
	// unreadable keeps an unreadable file aside rather than lose it.
	unreadable bool
	// pending maps each entity the last pass found opened to its hash.
	pending  map[string]string
	notified *bool
	// skipped counts the entities the last pass could not place; uncompared
	// says it had no approved client to compare for.
	skipped    int
	uncompared bool
	live       bool
	passed     bool
	lostAt     time.Time
	// heard is each id an entity registry event named, under the
	// subscription that holds, with when it arrived: emptied at every
	// subscription, since what changed before it fired no event this
	// server heard, and of the ids a read recorded in the lineage those
	// heard before the read began. A change of an entry whose id is not in
	// it was not heard of, whatever the connection seemed to do: a socket
	// that died unnoticed hears nothing (internal/hacore/listen.go:80-88).
	// untold counts the ids cut that the audit log does not yet hold.
	heard   map[string]time.Time
	untold  int
	lastErr string
	poke    chan struct{}
	// refusedAt is when Core last refused a connection since the last
	// subscription, zero where it did not: Core's address refuses while
	// Core starts (ADR 0048). The window counts from it, not from the
	// subscription: other failures can lie between the two, for any time,
	// and in that time a dashboard's mode can have been overwritten. The next
	// subscription takes it into freshUntil: until then a reading is the
	// list of a Core run that began, which no update has touched yet. The
	// first reading learned, the end of that subscription, or the time
	// ends it; a reading after it only adds.
	refusedAt  time.Time
	freshUntil time.Time
}

// freshWindow bounds how long after a refused connection a reading in the
// subscription that follows it still counts as taken at Core's start: the
// list command is answered once lovelace is set up, and a reading that
// fails is tried again at the shortest wait meanwhile.
const freshWindow = 10 * time.Second

// Open reads the baseline. A missing or unreadable one is not an error:
// the first pass takes the present as the baseline and records why in
// the audit log (the owner's decision 4 of the plan of step 7).
func Open(cfg Config) (*Watcher, error) {
	switch {
	case cfg.Path == "":
		return nil, errors.New("watch: no baseline file")
	case cfg.Core == nil:
		return nil, errors.New("watch: no Home Assistant")
	case cfg.Listen == nil:
		return nil, errors.New("watch: no subscription")
	case cfg.Rules == nil:
		return nil, errors.New("watch: no rule set")
	case cfg.Lineage == nil:
		return nil, errors.New("watch: no lineage record")
	case cfg.Modes == nil:
		return nil, errors.New("watch: no record of the dashboards' modes")
	case cfg.Callers == nil:
		return nil, errors.New("watch: no clients")
	case cfg.Audit == nil:
		return nil, errors.New("watch: no audit log")
	case cfg.Notify == nil:
		return nil, errors.New("watch: no notice")
	case cfg.Logger == nil:
		return nil, errors.New("watch: no logger")
	case cfg.Now == nil:
		return nil, errors.New("watch: no clock")
	case cfg.Pace.Quiet <= 0 || cfg.Pace.Late < cfg.Pace.Quiet || cfg.Pace.Every <= 0 || cfg.Pace.Ping <= 0 ||
		cfg.Pace.RetryMin <= 0 || cfg.Pace.RetryMax < cfg.Pace.RetryMin:
		return nil, errors.New("watch: the pace is not usable")
	}
	cfg.Core = readOnly{cfg.Core}
	w := &Watcher{cfg: cfg, pending: map[string]string{}, poke: make(chan struct{}, 1)}
	// Leftovers of a killed write. Safe to remove: Open runs under the data
	// directory's lock (ADR 0014), so no other process is writing them.
	if err := datafile.Sweep(cfg.Path, baselineTemp); err != nil {
		return nil, fmt.Errorf("watch: remove leftover temp files: %w", err)
	}
	f, err := load(cfg.Path)
	switch {
	case err != nil:
		message, _ := redact.String(err.Error())
		w.rebuild, w.unreadable = "the baseline could not be read: "+message, true
		cfg.Logger.Warn("the registry baseline is taken anew", slog.String("reason", w.rebuild))
	case f == nil:
		w.rebuild = "no baseline was kept"
	default:
		w.base, w.noted, w.since = f.Entities, f.Noted, f.Since
	}
	return w, nil
}

// State returns what the watcher is doing and found.
func (w *Watcher) State() State {
	w.mu.Lock()
	defer w.mu.Unlock()
	s := State{Since: w.since, Pending: len(w.pending), Skipped: w.skipped, Error: w.lastErr}
	switch {
	case !w.lostAt.IsZero():
		// Lost, and no pass has run since it is back.
		s.Phase, s.BehindSince = Behind, w.lostAt
	case !w.live || !w.passed:
		s.Phase = Starting
	case w.lastErr != "":
		s.Phase = Unreadable
	default:
		s.Phase = Watching
	}
	if s.Phase == Starting || s.Phase == Watching {
		s.Error = ""
	}
	return s
}

// Poke asks for what is pending to be decided again soon: the rules
// changed. A rule change opens nothing by itself — the baseline is Home
// Assistant's alone — so only the pending entities are read, and nothing
// when none is pending.
func (w *Watcher) Poke() {
	select {
	case w.poke <- struct{}{}:
	default:
	}
}

// Run watches until ctx ends: it subscribes, then runs a full pass, then a
// pass after each burst of events and every Pace.Every. A lost connection
// is opened again after a growing wait, and a full pass follows: that pass
// sees what changed while it was lost.
//
// A refused connection is the exception: it is tried again at the
// shortest wait, and the same failure is logged once. Core's address
// refuses while Core starts, and what Core rewrites in the registry at its
// start before the subscription is back is cut as changed unheard (ADR
// 0042). Measured on a Core update, Core took connections nine seconds
// before its first rewrite, and a doubling wait reached it fifteen
// seconds late (ADR 0042, Measured).
func (w *Watcher) Run(ctx context.Context) {
	retry := w.cfg.Pace.RetryMin
	logged := ""
	for {
		held, err := w.listen(ctx)
		if ctx.Err() != nil {
			return
		}
		if held {
			retry, logged = w.cfg.Pace.RetryMin, ""
		}
		refused := errors.Is(err, syscall.ECONNREFUSED)
		if refused {
			retry = w.cfg.Pace.RetryMin
		}
		w.mu.Lock()
		// A subscription that held took the refusal before it; a
		// connection that never subscribed keeps it for the next one.
		if refused {
			w.refusedAt = w.cfg.Now()
		}
		w.freshUntil = time.Time{}
		w.mu.Unlock()
		message, _ := redact.String(err.Error())
		w.mu.Lock()
		if w.lostAt.IsZero() {
			w.lostAt = w.cfg.Now().UTC()
		}
		w.live, w.lastErr = false, message
		w.mu.Unlock()
		if message != logged {
			w.cfg.Logger.WarnContext(ctx, "the registries are not watched until the connection is back", slog.String("error", message))
			logged = message
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(retry):
		}
		if !refused {
			retry = min(2*retry, w.cfg.Pace.RetryMax)
		}
	}
}

// listen holds one subscription and runs the passes while it lasts. It
// returns whether the subscription held, and what ended it.
func (w *Watcher) listen(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	subscribed := make(chan struct{})
	triggers := make(chan struct{}, 1)
	ended := make(chan error, 1)
	go func() {
		// Ends with ctx, which this method cancels on return.
		ended <- w.cfg.Listen(ctx, append(slices.Clone(EventTypes), scenesReloaded), w.cfg.Pace.Ping, func() { close(subscribed) }, func(e hacore.Event) {
			if e.Type == scenesReloaded {
				if w.cfg.Scenes != nil {
					w.cfg.Scenes()
				}
				return
			}
			w.removedBy(ctx, e)
			select {
			case triggers <- struct{}{}:
			default:
			}
		})
	}()
	select {
	case <-subscribed:
	case err := <-ended:
		return false, err
	case <-ctx.Done():
		return false, ctx.Err()
	}
	w.mu.Lock()
	// Every subscription, the first of a start and each after a lost
	// connection: what changed before it fired no event this server heard.
	w.live, w.heard = true, map[string]time.Time{}
	if !w.refusedAt.IsZero() {
		w.freshUntil = w.refusedAt.Add(freshWindow)
	}
	w.refusedAt = time.Time{}
	w.mu.Unlock()
	// The modes before the pass: the dashboard tools wait on them, and a
	// reading that fails is tried again at the shortest wait.
	// learn is nil while the modes of this subscription are learned.
	var learn <-chan time.Time
	if !w.learnModes(ctx) {
		learn = time.After(w.cfg.Pace.RetryMin)
	}
	// Subscribed first, then read: a change after the read fires an event
	// that is already heard.
	w.pass(ctx)

	every := time.NewTicker(w.cfg.Pace.Every)
	defer every.Stop()
	// What changed while no client was approved waits for one: asked of
	// memory, so that it is not listed an hour after the client is.
	client := time.NewTicker(w.cfg.Pace.Late)
	defer client.Stop()
	quiet := time.NewTimer(0)
	<-quiet.C
	var first time.Time
	for {
		select {
		case <-ctx.Done():
			return true, ctx.Err()
		case err := <-ended:
			return true, err
		case <-triggers:
			now := time.Now()
			if first.IsZero() {
				first = now
			}
			// After Quiet without an event, but never later than Late
			// after the first.
			quiet.Reset(min(w.cfg.Pace.Quiet, w.cfg.Pace.Late-now.Sub(first)))
		case <-quiet.C:
			first = time.Time{}
			w.pass(ctx)
		case <-learn:
			learn = nil
			if !w.learnModes(ctx) {
				learn = time.After(w.cfg.Pace.RetryMin)
			}
		case <-w.poke:
			w.recheck(ctx)
		case <-every.C:
			w.pass(ctx)
		case <-client.C:
			w.mu.Lock()
			waits := w.uncompared
			w.mu.Unlock()
			if waits && len(w.cfg.Callers()) > 0 {
				w.pass(ctx)
			}
		}
	}
}

// pass reads every entity and compares it with the baseline. A pass that
// fails advances nothing.
func (w *Watcher) pass(ctx context.Context) {
	w.work.Lock()
	defer w.work.Unlock()
	start := time.Now()
	n, err := w.compare(ctx)
	w.mu.Lock()
	w.passed = true
	if err != nil {
		message, _ := redact.String(err.Error())
		w.lastErr = message
		w.mu.Unlock()
		w.cfg.Logger.WarnContext(ctx, "the registries could not be compared with the baseline", slog.String("error", message))
		return
	}
	w.lastErr, w.lostAt = "", time.Time{}
	count, skipped := len(w.pending), w.skipped
	pending := count > 0
	notify := w.notified == nil || *w.notified != pending
	w.notified = &pending
	w.mu.Unlock()
	w.cfg.Logger.InfoContext(ctx, "the registries were compared with the baseline",
		slog.Int("entities", n), slog.Int("pending", count), slog.Int("skipped", skipped), slog.Duration("took", time.Since(start)))
	if notify {
		w.cfg.Notify(ctx, pending)
	}
}

// read reads every entity Home Assistant knows, as the page's in-force
// view reads them, and records in the lineage what the read found: also
// without the App's slug, which nothing of the lineage needs. Its time is
// taken after the read returned (lineage.Lineage.Observe).
func (w *Watcher) read(ctx context.Context) ([]string, *resolve.Snapshot, error) {
	// Monotonic, as the times heard: an order, never shown.
	began := time.Now()
	ids, err := resolve.Entities(ctx, w.cfg.Core)
	if err != nil {
		return nil, nil, err
	}
	snap, err := resolve.ReadActing(ctx, w.cfg.Core, w.cfg.App, ids, nil)
	if err != nil {
		return nil, nil, err
	}
	entries := make(map[string]lineage.Seen, len(ids))
	for _, id := range ids {
		entries[id] = lineage.Seen{EntryID: snap.EntryID(id), Modified: snap.Modified(id), Secret: snap.Secret(id)}
	}
	w.mu.Lock()
	heard := make(map[string]bool, len(w.heard))
	for id := range w.heard {
		heard[id] = true
	}
	w.mu.Unlock()
	n, err := w.cfg.Lineage.Observe(entries, w.cfg.Now(), heard)
	// Observe holds what it found in memory whether or not the write
	// succeeded. An event heard while the read ran may name a change the
	// read did not see yet: it stays for the next read.
	w.mu.Lock()
	for id, at := range w.heard {
		if at.Before(began) {
			delete(w.heard, id)
		}
	}
	w.untold += n
	untold := w.untold
	w.mu.Unlock()
	if err != nil {
		return nil, nil, err
	}
	if err := w.tellUnheard(ctx, untold); err != nil {
		return nil, nil, err
	}
	return ids, snap, nil
}

// tellUnheard records in the audit log how many ids a read cut for a
// change of their entry no event was heard of: a count, never an id
// (ADR 0036, decision 4). A record that failed is made by the next pass.
func (w *Watcher) tellUnheard(ctx context.Context, n int) error {
	if n == 0 {
		return nil
	}
	result := fmt.Sprintf("%d entity ids are cut from now: their registry entry changed while no event was heard, and may have been removed and given back", n)
	if _, err := w.cfg.Audit.Append(ctx, audit.Entry{Event: "entity_lineage", Result: result}); err != nil {
		return fmt.Errorf("record the ids cut for an unheard change: %w", err)
	}
	w.mu.Lock()
	w.untold -= n
	w.mu.Unlock()
	return nil
}

// recordsOf is every entity of a read as the baseline holds it. skipped are
// those the registries cannot place: nothing is known of what opened them,
// and the gate refuses every call that names one.
func recordsOf(ids []string, snap *resolve.Snapshot) (present map[string]record, skipped map[string]bool, err error) {
	present, skipped = make(map[string]record, len(ids)), map[string]bool{}
	for _, id := range ids {
		r, err := recordOf(snap, id)
		switch {
		case unplaced(err):
			skipped[id] = true
		case err != nil:
			return nil, nil, err
		default:
			present[id] = r
		}
	}
	return present, skipped, nil
}

// unplaced says whether an entity could not be read because the registries
// do not hold where it lies.
func unplaced(err error) bool { return errors.As(err, new(*resolve.Unplaced)) }

// removedBy records the removal an entity registry event names: the
// entity's own, or, for a rename, the id it left, whose cut the new id
// takes. It is recorded at once,
// not at the pass the event triggers: an entity removed and created again
// under its id before that pass reads the same as one never removed
// (helpers/entity_registry.py:1689-1703 @4bd327bcfb7). A record that
// could not be written is kept in memory and written by the next change.
func (w *Watcher) removedBy(ctx context.Context, e hacore.Event) {
	if e.Type != "entity_registry_updated" {
		return
	}
	// Every action names the entity (helpers/entity_registry.py:1866-1871
	// @357c709e39a for a removal): heard, a change of its entry is not cut
	// as unheard. A rename names the id it left as well.
	w.mu.Lock()
	if w.heard != nil {
		now := time.Now()
		for _, id := range []string{e.EntityID, e.OldEntityID} {
			if id != "" {
				w.heard[id] = now
			}
		}
	}
	w.mu.Unlock()
	var err error
	switch {
	case e.Action == "remove" && e.EntityID != "":
		err = w.cfg.Lineage.Removed(e.EntityID, w.cfg.Now())
	case e.Action == "update" && e.OldEntityID != "":
		// Core moves the rows with a rename, a predecessor's among them:
		// the new id takes the old one's cut.
		err = w.cfg.Lineage.Renamed(e.OldEntityID, e.EntityID, w.cfg.Now())
	}
	if err != nil {
		message, _ := redact.String(err.Error())
		w.cfg.Logger.WarnContext(ctx, "a removal is not yet written down", slog.String("error", message))
	}
}

// opening is what the audit log records of an entity a pass found opened.
type opening struct {
	Entity   string         `json:"entity"`
	New      bool           `json:"new,omitempty"`
	Openings []gate.Opening `json:"openings"`
}

// compare is one pass: it returns the number of entities read. The caller
// holds w.work.
func (w *Watcher) compare(ctx context.Context) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, passTimeout)
	defer cancel()
	// The lineage first, whatever the slug and the rules: a removal this
	// read found is recorded even where nothing else can be compared.
	ids, snap, err := w.read(ctx)
	if err != nil {
		return 0, err
	}
	// Without the App's slug every call but a read is stopped on both
	// sides of a comparison: nothing could be seen as opened, and a
	// baseline advanced now would hide what a start with the slug opens.
	if w.cfg.App == "" {
		return 0, fmt.Errorf("the App's own entities cannot be told apart, so nothing is compared: %w", resolve.ErrAppUnknown)
	}
	present, skipped, err := recordsOf(ids, snap)
	if err != nil {
		return 0, err
	}
	set, rulesHash, err := w.cfg.Rules.InForce()
	if err != nil {
		return 0, fmt.Errorf("the rules are not in force: %w", err)
	}
	w.mu.Lock()
	base, noted, rebuild, aside := w.base, w.noted, w.rebuild, w.unreadable
	w.mu.Unlock()
	if rebuild != "" {
		if err := w.rebuildFrom(ctx, present, rebuild, aside); err != nil {
			return 0, err
		}
		w.mu.Lock()
		w.skipped = len(skipped)
		w.mu.Unlock()
		return len(present), nil
	}

	callers := w.cfg.Callers()
	next, nextNoted := maps.Clone(base), map[string]string{}
	pending := map[string]string{}
	var recorded []audit.Entry
	for _, id := range slices.Sorted(maps.Keys(present)) {
		now := present[id]
		if b, ok := base[id]; ok && b.hash(id) == now.hash(id) {
			continue
		}
		if len(callers) == 0 {
			// Nobody to decide it for: nothing is opened to no one, and a
			// baseline advanced now would hide what it opens to the client
			// approved next. It keeps what it held, and only loses what is
			// gone, so it does not grow meanwhile.
			if h, ok := noted[id]; ok {
				nextNoted[id] = h
			}
			continue
		}
		was := before(id, base, &now)
		openings := gate.Opened(set, callers, w.cfg.App, was, now.held(id))
		if len(openings) == 0 {
			// An entity once found opened is accepted by an
			// acknowledgment only: while the rules open nothing of it,
			// it is hidden, and it comes back with a rule that opens it.
			if h, ok := noted[id]; ok {
				nextNoted[id] = h
				continue
			}
			// A group states no members while it is unavailable, as after
			// every start of Core: the baseline keeps the members it had,
			// or the group would be found opened each time it comes back.
			if was != nil && was.Unread == "" && now.Unread != "" {
				continue
			}
			next[id] = now
			continue
		}
		h := now.hash(id)
		pending[id], nextNoted[id] = h, h
		if noted[id] != h {
			recorded = append(recorded, openedEntry(id, was == nil, openings, rulesHash))
		}
	}
	settle(present, skipped, base, next, noted, nextNoted)
	// Recorded first: a pass whose record failed advances nothing and
	// records again.
	for i := range recorded {
		if _, err := w.cfg.Audit.Append(ctx, recorded[i]); err != nil {
			return 0, fmt.Errorf("record an opened entity: %w", err)
		}
	}
	if err := w.store(base, next, noted, nextNoted); err != nil {
		return 0, err
	}
	w.mu.Lock()
	w.base, w.noted, w.pending = next, nextNoted, pending
	w.skipped, w.uncompared = len(skipped), len(callers) == 0
	w.mu.Unlock()
	return len(present), nil
}

// settle takes what is gone out of the next baseline and carries on what
// was skipped.
//
// An entity with a registry entry that is gone leaves the baseline:
// one that comes back under its registry id, as Core gives a deleted
// entry back to a creation under the same key
// (helpers/entity_registry.py:1689-1712 @cb180946f06), is then new,
// not the entity the baseline held. Absent is neither registered nor
// with a state; a pass that could not read has returned above. An
// entity with a state only stays: its state is missing for a while
// whenever Core starts, and Core gives back registry entries only. One
// that was skipped is there: it keeps its baseline, and what was
// recorded of it, until it can be placed.
func settle(present map[string]record, skipped map[string]bool, base, next map[string]record, noted, nextNoted map[string]string) {
	for id := range base {
		if _, ok := present[id]; !ok && base[id].InRegistry && !skipped[id] {
			delete(next, id)
		}
	}
	for id := range skipped {
		if h, ok := noted[id]; ok {
			nextNoted[id] = h
		}
	}
}

// store writes the baseline and what was recorded, where a pass changed
// them.
func (w *Watcher) store(base, next map[string]record, noted, nextNoted map[string]string) error {
	if maps.EqualFunc(next, base, func(a, b record) bool { return a.hash("") == b.hash("") }) && maps.Equal(nextNoted, noted) {
		return nil
	}
	w.mu.Lock()
	since := w.since
	w.mu.Unlock()
	return save(w.cfg.Path, &file{Version: fileVersion, Since: since, Entities: next, Noted: nextNoted})
}

func openedEntry(id string, isNew bool, openings []gate.Opening, rulesHash string) audit.Entry {
	var deciding []string
	for _, o := range openings {
		for _, r := range o.Rules {
			if !slices.Contains(deciding, r) {
				deciding = append(deciding, r)
			}
		}
	}
	args, _ := json.Marshal(opening{Entity: id, New: isNew, Openings: openings})
	return audit.Entry{Event: "registry_opened", Arguments: args, Rules: deciding, RulesHash: rulesHash}
}

// rebuildFrom takes the present as the baseline and records why.
func (w *Watcher) rebuildFrom(ctx context.Context, present map[string]record, reason string, aside bool) error {
	since := w.cfg.Now().UTC()
	args, _ := json.Marshal(struct {
		Entities int `json:"entities"`
	}{len(present)})
	if _, err := w.cfg.Audit.Append(ctx, audit.Entry{Event: "registry_baseline", Arguments: args, Result: reason}); err != nil {
		return fmt.Errorf("record the new baseline: %w", err)
	}
	if aside {
		// Kept, not lost: what it held may still be read by hand.
		_ = os.Rename(w.cfg.Path, w.cfg.Path+".unreadable")
	}
	if err := save(w.cfg.Path, &file{Version: fileVersion, Since: since, Entities: present, Noted: map[string]string{}}); err != nil {
		return err
	}
	w.mu.Lock()
	w.base, w.noted, w.since, w.rebuild, w.unreadable = present, map[string]string{}, since, "", false
	w.pending = map[string]string{}
	w.mu.Unlock()
	return nil
}

// recheck decides again, under the rules in force, every entity a pass
// found opened and no administrator acknowledged: one the rules open no
// more leaves the list, one they open again comes back. Nothing is
// accepted into the baseline here; every other entity is left to the
// passes. A recheck that fails changes nothing.
func (w *Watcher) recheck(ctx context.Context) {
	w.work.Lock()
	defer w.work.Unlock()
	if err := w.recheckNoted(ctx); err != nil {
		message, _ := redact.String(err.Error())
		w.cfg.Logger.WarnContext(ctx, "the pending entities could not be decided again", slog.String("error", message))
	}
}

func (w *Watcher) recheckNoted(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, passTimeout)
	defer cancel()
	w.mu.Lock()
	ids := slices.Sorted(maps.Keys(w.noted))
	base := maps.Clone(w.base)
	w.mu.Unlock()
	if len(ids) == 0 {
		return nil
	}
	set, _, err := w.cfg.Rules.InForce()
	if err != nil {
		return fmt.Errorf("%w: %w", ErrRules, err)
	}
	snap, err := resolve.ReadActing(ctx, w.cfg.Core, w.cfg.App, ids, nil)
	if err != nil {
		return err
	}
	callers := w.cfg.Callers()
	pending := map[string]string{}
	for _, id := range ids {
		if !snap.Exists(id) {
			continue
		}
		now, err := recordOf(snap, id)
		if unplaced(err) {
			continue
		}
		if err != nil {
			return err
		}
		if len(gate.Opened(set, callers, w.cfg.App, before(id, base, &now), now.held(id))) > 0 {
			pending[id] = now.hash(id)
		}
	}
	w.mu.Lock()
	w.pending = pending
	shown := len(pending) > 0
	notify := w.notified == nil || *w.notified != shown
	w.notified = &shown
	w.mu.Unlock()
	if notify {
		w.cfg.Notify(ctx, shown)
	}
	return nil
}

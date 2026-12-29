// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package worksession_test

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/rules"
	"github.com/SukramJ/ha-airlock/internal/worksession"
)

const (
	client = "client-a"
	admin  = "admin-1"
	hash   = "hash-1"
)

var (
	helper     = rules.Configure("helper")
	label      = rules.Configure("label")
	dashboard  = rules.Configure("dashboard")
	scene      = rules.Configure("scene")
	script     = rules.Configure("script")
	automation = rules.Configure("automation")
)

// failing is an audit log whose appends can be made to fail.
type failing struct {
	*audit.Log
	fail atomic.Bool
}

func (f *failing) Append(ctx context.Context, e audit.Entry) (audit.Receipt, error) {
	if f.fail.Load() {
		return audit.Receipt{}, errors.New("disk full")
	}
	return f.Log.Append(ctx, e) //nolint:wrapcheck // a stand-in
}

type fixture struct {
	*worksession.Store
	log *failing

	mu      sync.Mutex
	wall    time.Time
	running time.Duration
}

// openLog opens the audit log in dir. Every record begins a segment, so
// what is read from it was carried over.
func openLog(t *testing.T, dir string) *audit.Log {
	t.Helper()
	log, err := audit.Open(filepath.Join(dir, "audit.jsonl"), audit.WithSegmentBytes(1), audit.WithStanding(map[string]audit.Kind{
		worksession.EventOpened: audit.KeepLast, worksession.EventEnded: audit.KeepLast, worksession.EventReviewed: audit.KeepLast,
	}))
	if err != nil {
		t.Fatalf("open the log: %v", err)
	}
	t.Cleanup(func() { _ = log.Close() })
	return log
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	return startIn(t, t.TempDir())
}

// startIn loads a store from the log in dir, as a start does.
func startIn(t *testing.T, dir string) *fixture {
	t.Helper()
	f := &fixture{log: &failing{Log: openLog(t, dir)}, wall: time.Unix(1_800_000_000, 0)}
	store, err := worksession.Load(context.Background(), f.log, func() (time.Time, time.Duration) {
		f.mu.Lock()
		defer f.mu.Unlock()
		return f.wall, f.running
	})
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	f.Store = store
	return f
}

// pass moves the time of day and the running time on, each by its own.
func (f *fixture) pass(wall, running time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.wall, f.running = f.wall.Add(wall), f.running+running
}

func everything() worksession.Scope {
	return worksession.Scope{
		Registries: true, Dashboards: true, Acting: true, Existing: true,
		Backup: true, Apps: []string{"core_mosquitto"}, Control: true,
	}
}

func asked(scope worksession.Scope) *worksession.Request {
	return &worksession.Request{
		Client: client, Profile: rules.ProfileLocal, RulesHash: hash, Scope: scope, Numbers: worksession.Defaults(),
	}
}

func (f *fixture) open(t *testing.T, req *worksession.Request) string {
	t.Helper()
	id, err := f.Open(context.Background(), req, admin)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	return id
}

// call asks for a call on an object in the state "s1".
func call(class rules.Class, action worksession.Action, object string) *worksession.Call {
	return &worksession.Call{
		Client: client, Profile: rules.ProfileLocal, RulesHash: hash, Class: class, Action: action, Object: object, State: "s1",
	}
}

func (f *fixture) covers(class rules.Class, action worksession.Action, object string) bool {
	_, ok := f.Take(context.Background(), call(class, action, object))
	return ok
}

// records returns the log's session records, oldest first.
func (f *fixture) records(t *testing.T) []audit.Record {
	t.Helper()
	var out []audit.Record
	for before := uint64(0); ; {
		page, err := f.log.Read(context.Background(), before, 100, audit.Filter{
			Event: []string{worksession.EventOpened, worksession.EventEnded, worksession.EventReviewed},
		})
		if err != nil {
			t.Fatalf("read the log: %v", err)
		}
		for i := range page.Records {
			out = append([]audit.Record{page.Records[i]}, out...)
		}
		if page.Next == 0 {
			return out
		}
		before = page.Next
	}
}

func reasonOf(t *testing.T, r *audit.Record) worksession.Reason {
	t.Helper()
	var args struct {
		Reason worksession.Reason `json:"reason"`
	}
	if err := json.Unmarshal(r.Arguments, &args); err != nil {
		t.Fatalf("arguments %s: %v", r.Arguments, err)
	}
	return args.Reason
}

// Each tick covers its own calls and no others. The controls are in the
// table: every covered call is refused under every scope but its own.
func TestEachTickCoversItsOwnCalls(t *testing.T) {
	t.Parallel()
	scopes := map[string]worksession.Scope{
		"registries": {Registries: true},
		"dashboards": {Dashboards: true},
		"acting":     {Acting: true},
		"existing":   {Acting: true, Existing: true},
		"backup":     {Backup: true},
		"apps":       {Apps: []string{"core_mosquitto"}},
		"control":    {Control: true},
	}
	create, change, remove, act := worksession.Create, worksession.Change, worksession.Delete, worksession.Act
	for _, c := range []struct {
		call *worksession.Call
		by   []string
	}{
		{call(helper, create, ""), []string{"registries"}},
		{call(helper, change, "input_boolean.x"), []string{"registries"}},
		{call(rules.Configure("area"), create, ""), []string{"registries"}},
		{call(label, change, "x"), []string{"registries"}},
		{call(rules.Configure("entity"), change, "light.x"), []string{"registries"}},
		{call(dashboard, create, ""), []string{"dashboards"}},
		{call(dashboard, change, "x"), []string{"dashboards"}},
		{call(scene, create, ""), []string{"acting", "existing"}},
		{call(script, create, ""), []string{"acting", "existing"}},
		{call(automation, create, ""), []string{"acting", "existing"}},
		{call(scene, change, "x"), []string{"existing"}},
		{call(script, remove, "x"), []string{"existing"}},
		{call(automation, change, "x"), []string{"existing"}},
		{call(rules.SystemBackup, act, ""), []string{"backup"}},
		{call(rules.SystemApp, act, "core_mosquitto"), []string{"apps"}},
		{call(rules.Control, act, "light.x"), []string{"control"}},
	} {
		want := map[string]bool{}
		for _, name := range c.by {
			want[name] = true
		}
		for name, scope := range scopes {
			f := newFixture(t)
			f.open(t, asked(scope))
			cover, got := f.Take(context.Background(), c.call)
			if got != want[name] {
				t.Errorf("%s %s under %s: covered %t, want %t", c.call.Class, c.call.Action, name, got, want[name])
			}
			if got && cover.Approver != admin {
				t.Errorf("%s: approver %q", c.call.Class, cover.Approver)
			}
		}
	}
}

// With everything ticked, what no session covers still waits. The control
// is TestEachTickCoversItsOwnCalls.
func TestWhatNoSessionCoversWaitsWithEverythingTicked(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.open(t, asked(everything()))
	for _, c := range []*worksession.Call{
		call(rules.SystemUpdate, worksession.Act, "core_mosquitto"),
		call(rules.SystemRestart, worksession.Act, ""),
		call(rules.System("later"), worksession.Act, ""),
		call(rules.Configure("later"), worksession.Create, ""),
		call(rules.Read, worksession.Act, ""),
		call(rules.Diagnose, worksession.Act, ""),
		call(rules.Files, worksession.Act, ""),
		call(rules.SystemApp, worksession.Act, "core_ssh"),
		call(rules.SystemApp, worksession.Act, ""),
		call(helper, worksession.Delete, "input_boolean.x"),
		call(rules.Configure("area"), worksession.Delete, "x"),
		call(label, worksession.Delete, "x"),
		call(dashboard, worksession.Delete, "x"),
		call(helper, worksession.Change, ""),
		call(automation, worksession.Change, ""),
		call(automation, worksession.Act, "x"),
		call(automation, "", "x"),
		call(helper, "", "x"),
		call(rules.SystemBackup, worksession.Create, ""),
		call(rules.SystemApp, worksession.Delete, "core_mosquitto"),
		call(rules.Control, "", "light.x"),
	} {
		if _, ok := f.Take(context.Background(), c); ok {
			t.Errorf("%s %q %q is covered", c.Class, c.Action, c.Object)
		}
	}
	if used := f.Current(context.Background()).Used; used != (worksession.Used{}) {
		t.Errorf("calls that wait were counted: %+v", used)
	}
}

// Every kind of configuration of the catalogue has a tick: the classes the
// store names are the ones the gate decides.
func TestEveryKindOfConfigurationHasATick(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.open(t, asked(everything()))
	for _, kind := range catalog.Kinds() {
		if !f.covers(rules.Configure(string(kind)), worksession.Change, "x") {
			t.Errorf("%s has no tick", kind)
		}
	}
}

func TestWhatTheSessionCreatedCanBeChangedAndDeletedOnce(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	id := f.open(t, asked(worksession.Scope{Registries: true, Dashboards: true, Acting: true}))
	for _, class := range []rules.Class{helper, dashboard, automation} {
		if f.covers(class, worksession.Delete, "x") {
			t.Fatalf("%s: one that was there before is deleted", class)
		}
		f.Left("another", class, "x", "s1", true)
		if f.covers(class, worksession.Delete, "x") {
			t.Fatalf("%s: one another session created is deleted", class)
		}
		f.Left(id, class, "x", "s1", true)
		if !f.covers(class, worksession.Change, "x") || !f.covers(class, worksession.Delete, "x") {
			t.Errorf("%s: the session's own waits", class)
		}
		// Whoever creates it again: it is not the session's.
		if f.covers(class, worksession.Delete, "x") {
			t.Errorf("%s: deleted a second time", class)
		}
	}
	f.Left(id, script, "x", "s1", true)
	if f.covers(scene, worksession.Delete, "x") {
		t.Error("a scene is deleted that has the identifier of the session's script")
	}
	if used := f.Current(context.Background()).Used; used.Existing != 0 {
		t.Errorf("the session's own count as existing: %+v", used)
	}
}

// An object is the session's own only as the session left it: one in another
// state may be another object under the same identifier.
func TestAnObjectInAnotherStateIsNotTheSessionsOwn(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		then func(f *fixture, id string)
		own  bool
	}{
		"as created":             {func(*fixture, string) {}, true},
		"changed by the session": {func(f *fixture, id string) { f.Left(id, helper, "x", "s1", false) }, true},
		"left in another state":  {func(f *fixture, id string) { f.Left(id, helper, "x", "s2", false) }, false},
		"left in a state not known": {func(f *fixture, id string) {
			f.Left(id, helper, "y", "", true)
			f.Left(id, helper, "x", "s2", false)
		}, false},
		"found in another state by a change": {func(f *fixture, id string) {
			other := call(helper, worksession.Change, "x")
			other.State = "s9"
			f.Take(context.Background(), other)
			f.Left(id, helper, "x", "s1", false)
		}, false},
		"undone":               {func(f *fixture, _ string) { f.Disown(helper, "x") }, false},
		"another one's undone": {func(f *fixture, _ string) { f.Disown(label, "x") }, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			id := f.open(t, asked(worksession.Scope{Registries: true}))
			f.Left(id, helper, "x", "s1", true)
			c.then(f, id)
			if got := f.covers(helper, worksession.Delete, "x"); got != c.own {
				t.Errorf("deleted = %t, want %t", got, c.own)
			}
			if f.covers(helper, worksession.Delete, "y") {
				t.Error("an object in a state not known is deleted")
			}
		})
	}
	f := newFixture(t)
	id := f.open(t, asked(worksession.Scope{Registries: true}))
	f.Left(id, helper, "x", "s1", false)
	if f.covers(helper, worksession.Delete, "x") {
		t.Error("what the session only changed is its own")
	}
}

// A change that only the session's own may have waits for any other object.
func TestAChangeOfTheOwnOnlyWaitsForAnother(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	id := f.open(t, asked(worksession.Scope{Registries: true}))
	f.Left(id, helper, "x", "s1", true)
	for object, want := range map[string]bool{"x": true, "y": false} {
		c := call(helper, worksession.Change, object)
		c.OwnOnly = true
		if _, got := f.Take(context.Background(), c); got != want {
			t.Errorf("%s: covered = %t, want %t", object, got, want)
		}
	}
	if used := f.Current(context.Background()).Used; used.Writes != 1 {
		t.Errorf("the call that waits is counted: %+v", used)
	}
}

// Beyond a number a call waits and the session stays open.
func TestBeyondANumberACallWaits(t *testing.T) {
	t.Parallel()
	numbers := worksession.Numbers{Minutes: 30, Writes: 20, Automations: 2, Existing: 2}
	for _, c := range []struct {
		name string
		next func(i int) *worksession.Call
		most int
	}{
		{"writes", func(int) *worksession.Call { return call(helper, worksession.Create, "") }, 20},
		{"automations", func(int) *worksession.Call { return call(automation, worksession.Create, "") }, 2},
		{"existing", func(i int) *worksession.Call { return call(script, worksession.Change, strconv.Itoa(i)) }, 2},
		{"app actions", func(int) *worksession.Call { return call(rules.SystemApp, worksession.Act, "core_mosquitto") }, 10},
		{"backups", func(int) *worksession.Call { return call(rules.SystemBackup, worksession.Act, "") }, 1},
	} {
		f := newFixture(t)
		req := asked(everything())
		req.Numbers = numbers
		id := f.open(t, req)
		covered := 0
		for i := range 25 {
			if _, ok := f.Take(context.Background(), c.next(i)); ok {
				covered++
			}
		}
		if covered != c.most || f.Current(context.Background()).Used.Writes != c.most {
			t.Errorf("%s: %d covered, %d counted, want %d", c.name, covered, f.Current(context.Background()).Used.Writes, c.most)
		}
		if !f.Holds(context.Background(), id) {
			t.Errorf("%s: the session ended", c.name)
		}
	}
}

func TestExistingCountsObjects(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	req := asked(everything())
	req.Numbers.Existing = 1
	f.open(t, req)
	for _, action := range []worksession.Action{worksession.Change, worksession.Change, worksession.Delete} {
		if !f.covers(script, action, "x") {
			t.Fatalf("%s of the one object waits", action)
		}
	}
	if f.covers(script, worksession.Change, "x") {
		t.Error("the object that has the identifier after the deletion is not counted")
	}
}

func TestCallsAtOnceTakeNoMoreThanTheNumber(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.open(t, asked(everything()))
	var covered atomic.Int32
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			if f.covers(helper, worksession.Create, "") {
				covered.Add(1)
			}
		})
	}
	wg.Wait()
	if covered.Load() != 30 {
		t.Errorf("%d covered, want 30", covered.Load())
	}
}

func TestASessionCoversItsClientOnly(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	id := f.open(t, asked(everything()))
	other := call(helper, worksession.Create, "")
	other.Client, other.RulesHash, other.Profile = "client-b", "hash-2", rules.ProfileRemote
	if _, ok := f.Take(context.Background(), other); ok {
		t.Error("another client is covered")
	}
	for range 10 {
		f.Refused(context.Background(), "client-b")
	}
	if err := f.EndClient(context.Background(), "client-b", worksession.ReasonDenied); err != nil {
		t.Fatal(err)
	}
	if !f.Holds(context.Background(), id) {
		t.Error("another client ended the session")
	}
}

// Every way a session ends: nothing is covered any more, the end is on
// record with its reason, and the session waits for its review.
func TestEveryEndIsOnRecordAndCoversNothing(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	must := func(t *testing.T, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	for reason, c := range map[worksession.Reason]struct {
		end func(t *testing.T, f *fixture, id string)
		by  string
	}{
		worksession.ReasonTime: {end: func(_ *testing.T, f *fixture, _ string) {
			for range 3 {
				f.pass(10*time.Minute, 10*time.Minute)
				f.covers(helper, worksession.Create, "")
			}
		}},
		worksession.ReasonIdle: {end: func(_ *testing.T, f *fixture, _ string) {
			f.pass(15*time.Minute, 15*time.Minute)
			f.Sweep(ctx)
		}},
		worksession.ReasonClock: {end: func(_ *testing.T, f *fixture, _ string) {
			f.pass(-time.Second, 0)
			f.Sweep(ctx)
		}},
		worksession.ReasonAdministrator: {by: admin, end: func(t *testing.T, f *fixture, id string) {
			t.Helper()
			if err := f.End(ctx, "another", admin); !errors.Is(err, worksession.ErrUnknown) {
				t.Errorf("end of another session: %v", err)
			}
			must(t, f.End(ctx, id, admin))
		}},
		worksession.ReasonDenied: {end: func(t *testing.T, f *fixture, _ string) {
			t.Helper()
			must(t, f.EndClient(ctx, client, worksession.ReasonDenied))
		}},
		worksession.ReasonRevoked: {end: func(t *testing.T, f *fixture, _ string) {
			t.Helper()
			must(t, f.EndClient(ctx, client, worksession.ReasonRevoked))
		}},
		worksession.ReasonKillSwitch: {end: func(t *testing.T, f *fixture, _ string) {
			t.Helper()
			must(t, f.EndAny(ctx, worksession.ReasonKillSwitch))
		}},
		worksession.ReasonRefused: {end: func(t *testing.T, f *fixture, id string) {
			t.Helper()
			for range 4 {
				f.Refused(ctx, client)
			}
			if !f.Holds(ctx, id) {
				t.Error("four refusals ended the session")
			}
			f.Refused(ctx, client)
		}},
		worksession.ReasonRules: {end: func(t *testing.T, f *fixture, _ string) {
			t.Helper()
			changed := call(helper, worksession.Create, "")
			changed.RulesHash = "hash-2"
			if _, ok := f.Take(ctx, changed); ok {
				t.Error("covered under other rules")
			}
		}},
		worksession.ReasonProfile: {end: func(t *testing.T, f *fixture, _ string) {
			t.Helper()
			remote := call(helper, worksession.Create, "")
			remote.Profile = rules.ProfileRemote
			if _, ok := f.Take(ctx, remote); ok {
				t.Error("covered for the remote profile")
			}
		}},
	} {
		t.Run(string(reason), func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			id := f.open(t, asked(everything()))
			if !f.covers(helper, worksession.Create, "") || !f.Holds(ctx, id) {
				t.Fatal("the open session does not cover")
			}
			c.end(t, f, id)
			if f.covers(helper, worksession.Create, "") || f.Holds(ctx, id) || f.Current(context.Background()) != nil {
				t.Error("the session goes on")
			}
			records := f.records(t)
			if len(records) != 2 {
				t.Fatalf("%d records, want an opening and an end", len(records))
			}
			end := &records[1]
			if end.Event != worksession.EventEnded || end.Session != id || end.Client != client || end.Approver != c.by || reasonOf(t, end) != reason {
				t.Errorf("the end on record: %+v %s", end.Entry, end.Arguments)
			}
			if r := f.Pending(context.Background()); r == nil || r.ID != id || r.Reason != reason || r.Used == nil || r.Used.Writes == 0 {
				t.Errorf("the review: %+v", r)
			}
		})
	}
}

// Time counts by whichever clock says so first. The control is a moment
// short of the end by both.
func TestASessionEndsByEitherClock(t *testing.T) {
	t.Parallel()
	const all = 10 * time.Minute
	for name, c := range map[string]struct {
		wall, running time.Duration
		open          bool
	}{
		"neither":               {all - 1, all - 1, true},
		"the time of day":       {all, 0, false},
		"the running time":      {0, all, false},
		"set back, but running": {time.Second, all, false},
	} {
		f := newFixture(t)
		req := asked(everything())
		req.Numbers.Minutes = 10
		id := f.open(t, req)
		f.pass(c.wall, c.running)
		if (f.Current(context.Background()) != nil) != c.open || f.Holds(context.Background(), id) != c.open {
			t.Errorf("%s: open is not %t", name, c.open)
		}
	}
}

// A session whose time is up is shown as the review it waits for by whoever
// asks first, without a call or a sweep in between.
func TestASessionThatRanOutIsShownAsItsReview(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for name, first := range map[string]func(*fixture){
		"the session is asked for first": func(f *fixture) { f.Current(ctx) },
		"the review is asked for first":  func(*fixture) {},
	} {
		f := newFixture(t)
		id := f.open(t, asked(everything()))
		f.pass(time.Hour, time.Hour)
		first(f)
		if r := f.Pending(ctx); r == nil || r.ID != id || f.Current(ctx) != nil {
			t.Errorf("%s: the review is %+v", name, r)
		}
	}
}

func TestACoveredCallAloneKeepsTheSessionFromIdling(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		call *worksession.Call
		open bool
	}{
		"covered":     {call(helper, worksession.Create, ""), true},
		"not covered": {call(rules.SystemUpdate, worksession.Act, ""), false},
	} {
		f := newFixture(t)
		id := f.open(t, asked(everything()))
		f.pass(10*time.Minute, 10*time.Minute)
		f.Take(context.Background(), c.call)
		f.pass(10*time.Minute, 10*time.Minute)
		if f.Holds(context.Background(), id) != c.open {
			t.Errorf("%s: open is not %t", name, c.open)
		}
	}
}

func TestTheNextSessionOpensAfterTheReview(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFixture(t)
	id := f.open(t, asked(everything()))
	if _, err := f.Open(ctx, asked(everything()), admin); !errors.Is(err, worksession.ErrOpen) {
		t.Errorf("a second session: %v", err)
	}
	if err := f.Acknowledge(ctx, id, admin); !errors.Is(err, worksession.ErrUnknown) {
		t.Errorf("review of an open session: %v", err)
	}
	if err := f.End(ctx, id, admin); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Open(ctx, asked(everything()), admin); !errors.Is(err, worksession.ErrUnreviewed) {
		t.Errorf("a session before the review: %v", err)
	}
	f.log.fail.Store(true)
	if err := f.Acknowledge(ctx, id, admin); err == nil || f.Pending(context.Background()) == nil {
		t.Errorf("a review that is not on record counts: %v", err)
	}
	f.log.fail.Store(false)
	if err := f.Acknowledge(ctx, id, admin); err != nil || f.Pending(context.Background()) != nil {
		t.Fatalf("review: %v", err)
	}
	f.open(t, asked(everything()))
}

func TestASessionOutsideTheMaximaIsNotOpened(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(*worksession.Request){
		"no client":              func(r *worksession.Request) { r.Client = "" },
		"the remote profile":     func(r *worksession.Request) { r.Profile = rules.ProfileRemote },
		"no rules":               func(r *worksession.Request) { r.RulesHash = "" },
		"an empty scope":         func(r *worksession.Request) { r.Scope = worksession.Scope{} },
		"existing alone":         func(r *worksession.Request) { r.Scope = worksession.Scope{Existing: true, Backup: true} },
		"an App without a slug":  func(r *worksession.Request) { r.Scope.Apps = []string{""} },
		"no time":                func(r *worksession.Request) { r.Numbers.Minutes = 0 },
		"too long":               func(r *worksession.Request) { r.Numbers.Minutes = 121 },
		"no writes":              func(r *worksession.Request) { r.Numbers.Writes = 0 },
		"too many writes":        func(r *worksession.Request) { r.Numbers.Writes = 61 },
		"too many automations":   func(r *worksession.Request) { r.Numbers.Automations = 11 },
		"fewer than none":        func(r *worksession.Request) { r.Numbers.Automations = -1 },
		"too many existing ones": func(r *worksession.Request) { r.Numbers.Existing = 21 },
	} {
		f := newFixture(t)
		req := asked(everything())
		change(req)
		if _, err := f.Open(context.Background(), req, admin); !errors.Is(err, worksession.ErrInvalid) || f.Current(context.Background()) != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	f := newFixture(t)
	if _, err := f.Open(context.Background(), asked(everything()), ""); !errors.Is(err, worksession.ErrInvalid) {
		t.Errorf("no administrator: %v", err)
	}
	// The control: the maxima themselves.
	most := asked(everything())
	most.Numbers = worksession.Numbers{Minutes: 120, Writes: 60, Automations: 10, Existing: 20}
	f.open(t, most)
}

func TestTheScopeOpenedIsNotChangedFromOutside(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	req := asked(everything())
	f.open(t, req)
	req.Scope.Apps[0] = "core_ssh"
	f.Current(context.Background()).Scope.Apps[0] = "core_ssh"
	if f.covers(rules.SystemApp, worksession.Act, "core_ssh") {
		t.Error("the scope was changed after the opening")
	}
}

func TestAnOpeningNotOnRecordOpensNothing(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.log.fail.Store(true)
	if _, err := f.Open(context.Background(), asked(everything()), admin); err == nil || f.Current(context.Background()) != nil {
		t.Errorf("open: %v", err)
	}
}

// An end takes effect though it cannot be recorded, and the next start
// records it.
func TestAnEndNotOnRecordEndsTheSession(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	f := startIn(t, dir)
	id := f.open(t, asked(everything()))
	f.log.fail.Store(true)
	if err := f.End(context.Background(), id, admin); err == nil {
		t.Error("the end was not recorded and nobody is told")
	}
	if f.Current(context.Background()) != nil || f.covers(helper, worksession.Create, "") {
		t.Error("the session goes on")
	}
	_ = f.log.Close()
	if next := startIn(t, dir); len(next.records(t)) != 2 {
		t.Error("the next start did not record the end")
	}
}

// A caller that has gone away does not keep an end from its record.
func TestAnEndIsRecordedForACallerThatLeft(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.open(t, asked(everything()))
	f.pass(time.Hour, time.Hour)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	f.Take(ctx, call(helper, worksession.Create, ""))
	if got := len(f.records(t)); got != 2 {
		t.Errorf("%d records, want the end too", got)
	}
}

// A session a stop left open is ended by the start and waits for its
// review. The controls: one that had ended gets no second end, and one that
// was reviewed waits for nothing.
func TestAStartEndsTheSessionAStopLeftOpen(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for name, c := range map[string]struct {
		ended, reviewed bool
		reason          worksession.Reason
		records         int
	}{
		"left open": {reason: worksession.ReasonRestart, records: 2},
		"ended":     {ended: true, reason: worksession.ReasonAdministrator, records: 2},
		"reviewed":  {ended: true, reviewed: true, records: 3},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			f := startIn(t, dir)
			// A session before it, ended and reviewed, answers for itself only.
			before := f.open(t, asked(everything()))
			if err := errors.Join(f.End(ctx, before, admin), f.Acknowledge(ctx, before, admin)); err != nil {
				t.Fatal(err)
			}
			id := f.open(t, asked(everything()))
			if c.ended {
				if err := f.End(ctx, id, admin); err != nil {
					t.Fatal(err)
				}
			}
			if c.reviewed {
				if err := f.Acknowledge(ctx, id, admin); err != nil {
					t.Fatal(err)
				}
			}
			_ = f.log.Close()

			for range 2 { // the second start finds the first one's record
				next := startIn(t, dir)
				if next.Current(context.Background()) != nil || next.Holds(ctx, id) {
					t.Error("the session came back")
				}
				if got := len(next.records(t)); got != 3+c.records {
					t.Errorf("%d records, want %d", got, 3+c.records)
				}
				r := next.Pending(context.Background())
				if (r == nil) != c.reviewed {
					t.Fatalf("the review: %+v", r)
				}
				if r != nil && (r.ID != id || r.Client != client || r.Approver != admin || r.Reason != c.reason ||
					!r.Scope.Existing || r.Numbers != worksession.Defaults() || (r.Used != nil) != c.ended) {
					t.Errorf("the review: %+v", r)
				}
				_ = next.log.Close()
			}
		})
	}
}

func TestAStartThatCannotRecordTheEndFails(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	f := startIn(t, dir)
	f.open(t, asked(everything()))
	_ = f.log.Close()
	log := &failing{Log: openLog(t, dir)}
	log.fail.Store(true)
	if _, err := worksession.Load(context.Background(), log, worksession.SystemClock()); err == nil {
		t.Error("the start goes on without the record")
	}
}

// Covers says what Take would, and uses up nothing: also of the numbers of
// one kind, and of what the session created.
func TestAForecastUsesUpNothing(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFixture(t)
	backup := call(rules.SystemBackup, worksession.Act, "")
	if f.Covers(ctx, backup) {
		t.Error("covered without a session")
	}
	f.open(t, asked(everything()))
	other := *backup
	other.Client = "another"
	stale := *backup
	stale.RulesHash = "another"
	if f.Covers(ctx, &other) || f.Covers(ctx, &stale) || f.Covers(ctx, call(rules.Configure("helper"), worksession.Delete, "guests")) {
		t.Error("covered though Take would not")
	}
	for range 5 {
		if !f.Covers(ctx, backup) {
			t.Fatal("not covered")
		}
	}
	if s := f.Current(ctx); s == nil || s.Used != (worksession.Used{}) {
		t.Fatalf("the forecast changed the session: %+v", s)
	}
	for f.covers(rules.SystemBackup, worksession.Act, "") {
	}
	if f.Covers(ctx, backup) {
		t.Error("covered beyond the number")
	}
}

// Every opening, end and review leaves one signal, also one nobody waited
// for, and nothing else does.
func TestAChangeOfTheSessionIsSignalled(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFixture(t)
	told := func(after string, want bool) {
		t.Helper()
		select {
		case <-f.Changed():
			if !want {
				t.Errorf("%s is signalled", after)
			}
		default:
			if want {
				t.Errorf("%s is not signalled", after)
			}
		}
	}
	told("the start", false)
	id := f.open(t, asked(everything()))
	told("the opening", true)
	f.covers(rules.Configure("area"), worksession.Create, "")
	told("a covered call", false)
	f.pass(3*time.Hour, 3*time.Hour)
	f.Sweep(ctx)
	told("the end", true)
	if err := f.Acknowledge(ctx, id, admin); err != nil {
		t.Fatal(err)
	}
	told("the review", true)
	id = f.open(t, asked(everything()))
	if err := f.End(ctx, id, admin); err != nil {
		t.Fatal(err)
	}
	told("two changes", true)
	told("two changes read", false)
}

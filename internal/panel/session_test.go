// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/changes"
	"github.com/SukramJ/ha-airlock/internal/panel"
	"github.com/SukramJ/ha-airlock/internal/rulestore"
	"github.com/SukramJ/ha-airlock/internal/worksession"
)

// fakeSessions holds one ended session and answers with err.
type fakeSessions struct {
	current *worksession.Session
	pending *worksession.Review
	err     error
	// done is what was asked of it, opened the requests, opening runs
	// within an opening.
	done    []string
	opened  []worksession.Request
	opening func()
}

func (f *fakeSessions) Open(_ context.Context, req *worksession.Request, by string) (string, error) {
	f.done, f.opened = append(f.done, "open by "+by), append(f.opened, *req)
	if f.opening != nil {
		f.opening()
	}
	return "s2", f.err
}

func (f *fakeSessions) End(_ context.Context, session, by string) error {
	f.done = append(f.done, "end "+session+" by "+by)
	return f.err
}

func (f *fakeSessions) EndAny(_ context.Context, reason worksession.Reason) error {
	f.done = append(f.done, "end any: "+string(reason))
	return f.err
}

func (f *fakeSessions) Current(context.Context) *worksession.Session { return f.current }

func (f *fakeSessions) Pending(context.Context) *worksession.Review { return f.pending }

func (f *fakeSessions) Acknowledge(_ context.Context, session, by string) error {
	f.done = append(f.done, "acknowledge "+session+" by "+by)
	return f.err
}

const openRequest = `{"client":"c","scope":{"registries":true},"numbers":{"minutes":30,"writes":20}}`

// What bars a session and comes while one is being opened found none to
// end, so the opening ends it itself. The control: with nothing in between,
// the session stands.
func TestASessionBarredWhileItOpensDoesNotStand(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		between func(f *fixture)
		key     panel.Key
		done    []string
	}{
		"nothing": {func(*fixture) {}, "", nil},
		"halted":  {func(f *fixture) { f.halt.engaged = true }, panel.KeySessionHalted, []string{"end any: kill_switch"}},
		"revoked": {func(f *fixture) { f.clients.approved = nil }, panel.KeySessionClient, []string{"end any: revoked"}},
		"remote":  {func(f *fixture) { f.clients.approved[0].Profile = "remote" }, panel.KeySessionClient, []string{"end any: revoked"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, rulestore.View{Hash: "h"}, false)
			f.sessions.opening = func() { c.between(f) }
			status, body := f.post(t, "/api/v1/session/open", openRequest)
			want := http.StatusOK
			if c.key != "" {
				want = http.StatusConflict
			}
			if status != want || !strings.Contains(body, string(c.key)) {
				t.Errorf("status %d: %s", status, body)
			}
			if !slices.Equal(f.sessions.done, append([]string{"open by admin-id"}, c.done...)) {
				t.Errorf("asked of the store: %v", f.sessions.done)
			}
		})
	}
}

// The page passes on what was ticked and read, for the rule set in force. A
// number without the tick that uses it is not passed on, and what the page
// does not offer is refused, not left out.
func TestASessionIsOpenedAsAsked(t *testing.T) {
	t.Parallel()
	numbers := worksession.Numbers{Minutes: 30, Writes: 20, Automations: 3, Existing: 4}
	for name, c := range map[string]struct {
		scope   string
		want    worksession.Scope
		numbers worksession.Numbers
	}{
		"quiet":    {`"registries":true`, worksession.Scope{Registries: true}, worksession.Numbers{Minutes: 30, Writes: 20}},
		"acting":   {`"acting":true`, worksession.Scope{Acting: true}, worksession.Numbers{Minutes: 30, Writes: 20, Automations: 3}},
		"existing": {`"acting":true,"existing":true`, worksession.Scope{Acting: true, Existing: true}, numbers},
		"acts": {
			`"backup":true,"control":true,"apps":["a"]`,
			worksession.Scope{Backup: true, Control: true, Apps: []string{"a"}},
			worksession.Numbers{Minutes: 30, Writes: 20},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, rulestore.View{Hash: "h"}, false)
			body := `{"client":"c","scope":{` + c.scope + `},"numbers":{"minutes":30,"writes":20,"automations":3,"existing":4}}`
			if status, got := f.post(t, "/api/v1/session/open", body); status != http.StatusOK {
				t.Fatalf("status %d: %s", status, got)
			}
			want := worksession.Request{Client: "c", Profile: "local", RulesHash: "h", Scope: c.want, Numbers: c.numbers}
			if got := fmt.Sprintf("%+v", f.sessions.opened); got != fmt.Sprintf("%+v", []worksession.Request{want}) {
				t.Errorf("opened %s", got)
			}
			if status, _ := f.post(t, "/api/v1/session/open", strings.Replace(body, `"scope":{`, `"scope":{"update":true,`, 1)); status != http.StatusBadRequest {
				t.Errorf("a tick that is not offered: status %d", status)
			}
		})
	}
}

// What the store refuses or cannot record reaches the administrator as
// what it is.
func TestTheStoresAnswerIsTold(t *testing.T) {
	t.Parallel()
	disk := errors.New("disk full")
	for _, c := range []struct {
		action string
		err    error
		status int
		key    panel.Key
	}{
		{"open", fmt.Errorf("%w: minutes is 0", worksession.ErrInvalid), http.StatusBadRequest, panel.KeySessionInvalid},
		{"open", worksession.ErrOpen, http.StatusConflict, panel.KeySessionOpen},
		{"open", worksession.ErrUnreviewed, http.StatusConflict, panel.KeySessionUnreviewed},
		{"open", disk, http.StatusInternalServerError, panel.KeySessionUnrecorded},
		{"end", worksession.ErrUnknown, http.StatusConflict, panel.KeySessionGone},
		{"end", disk, http.StatusInternalServerError, panel.KeySessionEndUnrecorded},
		{"acknowledge", worksession.ErrUnknown, http.StatusConflict, panel.KeySessionNotPending},
		{"acknowledge", disk, http.StatusInternalServerError, panel.KeySessionReviewUnrecorded},
	} {
		f := newFixture(t, rulestore.View{Hash: "h"}, false)
		f.sessions.err = c.err
		body := `{"session":"s1"}`
		if c.action == "open" {
			body = openRequest
		}
		if status, got := f.post(t, "/api/v1/session/"+c.action, body); status != c.status || !strings.Contains(got, string(c.key)) {
			t.Errorf("%s, %v: status %d: %s", c.action, c.err, status, got)
		}
		if status, got := f.post(t, "/api/v1/session/"+c.action, `{}`); status == http.StatusOK {
			t.Errorf("%s of nothing: %s", c.action, got)
		}
	}
}

// Undo all takes the session's own changes that stand, in the order of the
// list, and goes past one that stays. An audit log that takes nothing more
// ends it at once.
func TestUndoAllTakesTheSessionsStandingChanges(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{Hash: "h"}, false)
	f.changes.list = []changes.Change{
		{ID: "c6", Session: "s1"},
		{ID: "c5"},
		{ID: "c4", Session: "s1", Failed: "refused"},
		{ID: "c3", Session: "s1", Undone: &changes.Undo{}},
		{ID: "c2", Session: "s0"},
		{ID: "c1", Session: "s1"},
	}
	both := []string{"c6 by admin-id Ada Admin", "c1 by admin-id Ada Admin"}
	for _, c := range []struct {
		err    error
		status int
		body   string
		undone []string
	}{
		{nil, http.StatusOK, `{"undone":2,"left":0,"differs":0}`, both},
		{errors.New("changed since"), http.StatusOK, `{"undone":0,"left":2,"differs":0}`, both},
		{fmt.Errorf("undo: %w", audit.ErrFailed), http.StatusServiceUnavailable, string(panel.KeyAuditFailed), both[:1]},
	} {
		f.changes.err, f.changes.undone = c.err, nil
		status, body := f.post(t, "/api/v1/session/undo", `{"session":"s1"}`)
		if status != c.status || !strings.Contains(body, c.body) || !slices.Equal(f.changes.undone, c.undone) {
			t.Errorf("%v: status %d: %s, undone %q", c.err, status, body, f.changes.undone)
		}
	}
	f.changes.undone = nil
	if status, _ := f.post(t, "/api/v1/session/undo", `{"session":"s0"}`); status != http.StatusConflict || f.changes.undone != nil {
		t.Errorf("a session that is not reviewed: status %d, undone %q", status, f.changes.undone)
	}
}

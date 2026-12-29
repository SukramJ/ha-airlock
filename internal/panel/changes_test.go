// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/changes"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/panel"
	"github.com/SukramJ/ha-airlock/internal/rulestore"
)

// fakeChanges is a journal with what it was given, and remembers what it
// was asked to undo.
type fakeChanges struct {
	list   []changes.Change
	checks map[string]gate.UndoCheck
	asked  [][]string
	undone []string
	err    error
	// differs is what UndoReport says Home Assistant did not give back.
	differs []string
	// forgotten is what Forget was asked, forgetErr its answer.
	forgotten []string
	forgetErr error
}

func (f *fakeChanges) Forget(_ context.Context, id string, by changes.Admin) ([]string, error) {
	f.forgotten = append(f.forgotten, id+" by "+by.ID+" "+by.Name)
	if f.forgetErr != nil {
		return nil, f.forgetErr
	}
	return []string{id, "older"}, nil
}

// CheckUndo answers what checks holds, and as left for every other change.
func (f *fakeChanges) CheckUndo(_ context.Context, ids []string) map[string]gate.UndoCheck {
	f.asked = append(f.asked, ids)
	out := map[string]gate.UndoCheck{}
	for _, id := range ids {
		c, ok := f.checks[id]
		if !ok {
			c = gate.UndoCheck{State: gate.UndoAsLeft}
		}
		out[id] = c
	}
	return out
}

func (f *fakeChanges) List() []changes.Change { return f.list }

func (f *fakeChanges) UndoReport(_ context.Context, id string, by changes.Admin) ([]string, error) {
	f.undone = append(f.undone, id+" by "+by.ID+" "+by.Name)
	if f.err != nil {
		return nil, f.err
	}
	return f.differs, nil
}

// The list carries every change the journal holds, laid out field by
// field by the server, with the client's name, and says which one can be
// undone: made and not taken back.
func TestChangesAreListedFieldByField(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	at := time.Date(2026, 11, 13, 9, 30, 0, 0, time.FixedZone("CET", 3600))
	f.changes.list = []changes.Change{
		{
			ID: "c3", Time: at, Client: "c", Tool: "input_boolean_update", Kind: "helper", Object: "input_boolean.guest",
			Before: json.RawMessage(`{"name":"<b>Old</b>","icon":"mdi:a"}`), After: json.RawMessage(`{"name":"New"}`),
			Left: json.RawMessage(`{"name": "New", "initial": false}`),
		},
		{ID: "c2", Time: at, Client: "c", Tool: "input_boolean_create", Kind: "helper", Object: "input_boolean.x", After: json.RawMessage(`{"name":"X"}`), Undone: &changes.Undo{By: "admin-id", Time: at}},
		{ID: "c1", Time: at, Client: "other", Tool: "input_boolean_delete", Kind: "helper", Object: "input_boolean.y", Before: json.RawMessage(`[1]`), Failed: "home assistant refused"},
	}

	status, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/changes", "", nil)

	if status != http.StatusOK {
		t.Fatalf("status %d: %s", status, data)
	}
	var got struct {
		Changes []struct {
			ID         string        `json:"id"`
			Time       string        `json:"time"`
			Client     string        `json:"client"`
			ClientName string        `json:"client_name"`
			Failed     string        `json:"failed"`
			Undone     *changes.Undo `json:"undone"`
			Undoable   bool          `json:"undoable"`
			Change     struct {
				Kind     string            `json:"kind"`
				Object   string            `json:"object"`
				Creation bool              `json:"creation"`
				Deletion bool              `json:"deletion"`
				Rows     []json.RawMessage `json:"rows"`
			} `json:"change"`
		} `json:"items"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("%s: %v", data, err)
	}
	if len(got.Changes) != 3 {
		t.Fatalf("%d changes: %s", len(got.Changes), data)
	}
	c3, c2, c1 := got.Changes[0], got.Changes[1], got.Changes[2]
	if c3.ID != "c3" || c3.Time != "2026-11-13T08:30:00Z" || c3.ClientName != "Client" || !c3.Undoable ||
		c3.Change.Kind != "helper" || c3.Change.Object != "input_boolean.guest" || c3.Change.Creation || c3.Change.Deletion {
		t.Errorf("c3: %+v", c3)
	}
	// After is what Home Assistant held, read back, compacted; every value
	// is the JSON it is.
	rows := fmt.Sprint(c3.Change.Rows)
	for _, want := range []string{
		`{"field":"icon","before":"\"mdi:a\"","after":"","in_before":true,"in_after":false,"changed":true}`,
		`{"field":"initial","before":"","after":"false","in_before":false,"in_after":true,"changed":true}`,
		`{"field":"name","before":"\"\u003cb\u003eOld\u003c/b\u003e\"","after":"\"New\"","in_before":true,"in_after":true,"changed":true}`,
	} {
		if !strings.Contains(rows, want) {
			t.Errorf("c3 lacks the row %s: %s", want, rows)
		}
	}
	if c2.Undoable || c2.Undone == nil || c2.Undone.By != "admin-id" || !c2.Change.Creation {
		t.Errorf("c2: %+v", c2)
	}
	if c1.Undoable || c1.Failed != "home assistant refused" || c1.ClientName != "" || !c1.Change.Deletion ||
		len(c1.Change.Rows) != 1 || !strings.Contains(string(c1.Change.Rows[0]), `"field":"value","before":"[1]"`) {
		t.Errorf("c1: %+v", c1)
	}
}

// A caller the guard refuses never reaches the journal.
func TestARefusedCallerUndoesNothing(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	for name, c := range map[string]caller{
		"nobody":                  {},
		"administrator, no token": {admin: true, user: "admin-id"},
		"user with the token":     {user: "user-id", token: f.guard.Token()},
	} {
		if status, _, _ := f.do(t, c, http.MethodPost, "/api/v1/changes/undo", "application/json", strings.NewReader(`{"id":"c3"}`)); status != http.StatusForbidden {
			t.Errorf("%s: status %d", name, status)
		}
	}
	if len(f.changes.undone) != 0 {
		t.Fatalf("a refused caller undid %v", f.changes.undone)
	}
}

func TestAnEmptyJournalIsAnEmptyList(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	_, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/changes", "", nil)
	if strings.TrimSpace(string(data)) != `{"items":[],"total":0,"facets":{"client":[],"kind":[],"session":[],"state":[],"tool":[]}}` {
		t.Fatalf("got %s", data)
	}
}

// An undo is asked for one change, by the administrator the guard names,
// never by one the body names; what the journal answers decides the status.
func TestUndoAnswersWhatTheJournalSays(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		body   string
		err    error
		want   int
		undone bool
		key    panel.Key
		detail string
	}{
		"done":               {`{"id":"c3"}`, nil, http.StatusOK, true, "", ""},
		"unknown":            {`{"id":"c3"}`, changes.ErrUnknown, http.StatusNotFound, true, panel.KeyChangeUnknown, ""},
		"undone already":     {`{"id":"c3"}`, changes.ErrUndone, http.StatusConflict, true, panel.KeyUndoUndone, ""},
		"not made":           {`{"id":"c3"}`, gate.ErrNotMade, http.StatusConflict, true, panel.KeyUndoNotMade, ""},
		"changed since":      {`{"id":"c3"}`, fmt.Errorf("%w: it moved", gate.ErrChangedSince), http.StatusConflict, true, panel.KeyUndoChangedSince, "it moved"},
		"a rule's label":     {`{"id":"c3"}`, gate.ErrRuleLabel, http.StatusConflict, true, panel.KeyUndoRuleLabel, ""},
		"no undo":            {`{"id":"c3"}`, gate.ErrNoUndo, http.StatusConflict, true, panel.KeyUndoNotUndoable, ""},
		"busy":               {`{"id":"c3"}`, gate.ErrBusy, http.StatusConflict, true, panel.KeyChangeBusy, ""},
		"core failed":        {`{"id":"c3"}`, errors.New("home assistant said no"), http.StatusInternalServerError, true, panel.KeyUndoFailed, "home assistant said no"},
		"not announced":      {`{"id":"c3"}`, fmt.Errorf("%w: %w", gate.ErrNotAnnounced, errors.New("disk full")), http.StatusInternalServerError, true, panel.KeyUndoNotAnnounced, "disk full"},
		"the log refuses":    {`{"id":"c3"}`, fmt.Errorf("%w; and the attempt could not be recorded: %w", fmt.Errorf("%w: announce the write: %w", gate.ErrNotAnnounced, fmt.Errorf("%w: sync audit log: input/output error", audit.ErrFailed)), fmt.Errorf("%w: sync audit log: input/output error", audit.ErrFailed)), http.StatusServiceUnavailable, true, panel.KeyAuditFailed, "the write could not be announced in the audit log; nothing was written: announce the write: audit log takes no more entries until the server restarts: sync audit log: input/output error; and the attempt could not be recorded: audit log takes no more entries until the server restarts: sync audit log: input/output error"},
		"gone, unrecorded":   {`{"id":"c3"}`, fmt.Errorf("%w; and the attempt could not be recorded: %w", gate.ErrGone, audit.ErrFailed), http.StatusServiceUnavailable, true, panel.KeyAuditFailed, "home assistant does not find the object any more; nothing was undone; and the attempt could not be recorded: audit log takes no more entries until the server restarts"},
		"undone, unrecorded": {`{"id":"c3"}`, fmt.Errorf("the change was undone, but that could not be recorded: %w", audit.ErrFailed), http.StatusServiceUnavailable, true, panel.KeyAuditFailed, "the change was undone, but that could not be recorded: audit log takes no more entries until the server restarts"},
		"no id":              {`{}`, nil, http.StatusBadRequest, false, panel.KeyChangeUnnamed, ""},
		"another field":      {`{"id":"c3","by":"someone-else"}`, nil, http.StatusBadRequest, false, panel.KeyRequestShape, ""},
		"two values":         {`{"id":"c3"}{"id":"c2"}`, nil, http.StatusBadRequest, false, panel.KeyRequestShape, ""},
		"not json":           {`id=c3`, nil, http.StatusBadRequest, false, panel.KeyRequestShape, ""},
		"beyond the size":    {`{"id":"` + strings.Repeat("a", 70<<10) + `"}`, nil, http.StatusRequestEntityTooLarge, false, panel.KeyRequestTooLarge, ""},
	} {
		f := newFixture(t, rulestore.View{}, false)
		f.changes.err = c.err
		status, _, data := f.do(t, f.admin(), http.MethodPost, "/api/v1/changes/undo", "application/json", strings.NewReader(c.body))
		if status != c.want {
			t.Errorf("%s: status %d, want %d: %s", name, status, c.want, data)
		}
		if asked := len(f.changes.undone) == 1 && f.changes.undone[0] == "c3 by admin-id Ada Admin"; asked != c.undone {
			t.Errorf("%s: undo asked %v", name, f.changes.undone)
		}
		if c.key == "" {
			continue
		}
		var answer struct {
			Key    panel.Key `json:"key"`
			Detail string    `json:"detail"`
		}
		if err := json.Unmarshal(data, &answer); err != nil || answer.Key != c.key || answer.Detail != c.detail {
			t.Errorf("%s: the answer does not say why: %s", name, data)
		}
	}
}

// The list offers an undo by what the undo's check found for the changes
// it shows, made and not taken back, and only for those: as left and
// unchecked are offered, every other state is not, and each carries the
// state and why; a failed or undone change is not checked.
func TestChangesOfferUndoByTheUndosCheck(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	at := time.Date(2026, 12, 2, 9, 30, 0, 0, time.UTC)
	made := func(id string) changes.Change {
		return changes.Change{ID: id, Time: at, Client: "c", Tool: "input_boolean_update", Kind: "helper", Object: "input_boolean." + id, Before: json.RawMessage(`{"name":"A"}`), After: json.RawMessage(`{"name":"B"}`)}
	}
	failed, undone := made("failed"), made("undone")
	failed.Failed, undone.Undone = "refused", &changes.Undo{By: "admin-id", Time: at}
	f.changes.list = []changes.Change{made("left"), made("unread"), made("gone"), made("edited"), failed, undone}
	f.changes.checks = map[string]gate.UndoCheck{
		"unread": {State: gate.UndoUnchecked, Detail: "timeout"},
		"gone":   {State: gate.UndoGone, Detail: "404"},
		"edited": {State: gate.UndoChangedSince, Detail: "hash"},
	}

	status, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/changes", "", nil)
	if status != http.StatusOK {
		t.Fatalf("status %d: %s", status, data)
	}
	var got struct {
		Items []struct {
			ID          string `json:"id"`
			Undoable    bool   `json:"undoable"`
			Check       string `json:"check"`
			CheckDetail string `json:"check_detail"`
		} `json:"items"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("%s: %v", data, err)
	}
	want := map[string]string{
		"left": "true as_left ", "unread": "true unchecked timeout", "gone": "false gone 404",
		"edited": "false changed_since hash", "failed": "false  ", "undone": "false  ",
	}
	for _, c := range got.Items {
		if line := fmt.Sprintf("%t %s %s", c.Undoable, c.Check, c.CheckDetail); line != want[c.ID] {
			t.Errorf("%s: %q, want %q", c.ID, line, want[c.ID])
		}
	}
	if len(got.Items) != len(want) || len(f.changes.asked) != 1 || strings.Join(f.changes.asked[0], ",") != "left,unread,gone,edited" {
		t.Fatalf("checked %v for %d items", f.changes.asked, len(got.Items))
	}
}

// A forget is asked for one change, by the administrator the guard names;
// what the gate answers decides the status.
func TestForgetAnswersWhatTheGateSays(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		body  string
		err   error
		want  int
		asked bool
		key   panel.Key
	}{
		"done":               {`{"id":"c3"}`, nil, http.StatusOK, true, ""},
		"unknown":            {`{"id":"c3"}`, changes.ErrUnknown, http.StatusNotFound, true, panel.KeyChangeUnknown},
		"forgotten":          {`{"id":"c3"}`, changes.ErrForgotten, http.StatusConflict, true, panel.KeyForgetForgotten},
		"undone":             {`{"id":"c3"}`, changes.ErrUndone, http.StatusConflict, true, panel.KeyForgetUndone},
		"not forgettable":    {`{"id":"c3"}`, gate.ErrNotForgettable, http.StatusConflict, true, panel.KeyForgetNotForgettable},
		"no longer standing": {`{"id":"c3"}`, changes.ErrNotStanding, http.StatusConflict, true, panel.KeyForgetNotForgettable},
		"not gone":           {`{"id":"c3"}`, fmt.Errorf("%w: its entity automation.a is still there", gate.ErrNotGone), http.StatusConflict, true, panel.KeyForgetNotGone},
		"unchecked":          {`{"id":"c3"}`, gate.ErrForgetUnchecked, http.StatusConflict, true, panel.KeyForgetUnchecked},
		"write running":      {`{"id":"c3"}`, changes.ErrWriting, http.StatusConflict, true, panel.KeyForgetWriting},
		"busy":               {`{"id":"c3"}`, gate.ErrBusy, http.StatusConflict, true, panel.KeyChangeBusy},
		"failed":             {`{"id":"c3"}`, errors.New("disk full"), http.StatusInternalServerError, true, panel.KeyForgetFailed},
		"not announced":      {`{"id":"c3"}`, fmt.Errorf("%w: %w", gate.ErrNotAnnounced, errors.New("disk full")), http.StatusInternalServerError, true, panel.KeyForgetNotAnnounced},
		"the log refuses":    {`{"id":"c3"}`, fmt.Errorf("%w; and the attempt could not be recorded: %w", fmt.Errorf("%w: announce the write: %w", gate.ErrNotAnnounced, fmt.Errorf("%w: sync audit log: input/output error", audit.ErrFailed)), fmt.Errorf("%w: sync audit log: input/output error", audit.ErrFailed)), http.StatusServiceUnavailable, true, panel.KeyAuditFailed},
		"no id":              {`{}`, nil, http.StatusBadRequest, false, panel.KeyChangeUnnamed},
		"another field":      {`{"id":"c3","by":"someone-else"}`, nil, http.StatusBadRequest, false, panel.KeyRequestShape},
	} {
		f := newFixture(t, rulestore.View{}, false)
		f.changes.forgetErr = c.err
		status, _, data := f.do(t, f.admin(), http.MethodPost, "/api/v1/changes/forget", "application/json", strings.NewReader(c.body))
		if status != c.want {
			t.Errorf("%s: status %d, want %d: %s", name, status, c.want, data)
		}
		if asked := len(f.changes.forgotten) == 1 && f.changes.forgotten[0] == "c3 by admin-id Ada Admin"; asked != c.asked {
			t.Errorf("%s: forget asked %v", name, f.changes.forgotten)
		}
		if c.key == "" {
			if strings.TrimSpace(string(data)) != `{"id":"c3","forgotten":["c3","older"]}` {
				t.Errorf("%s: answer %s", name, data)
			}
			continue
		}
		var answer struct {
			Key panel.Key `json:"key"`
		}
		if err := json.Unmarshal(data, &answer); err != nil || answer.Key != c.key {
			t.Errorf("%s: the answer does not say why: %s", name, data)
		}
	}
}

// The list offers to forget what the gate's one check finds forgettable;
// a forgotten change is not checked again and is listed in its own state.
func TestChangesOfferForgetOnlyWhereTheObjectIsGone(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	at := time.Date(2026, 12, 3, 9, 30, 0, 0, time.UTC)
	made := func(id string) changes.Change {
		return changes.Change{ID: id, Time: at, Client: "c", Tool: "automation_update", Kind: "automation", Object: "automation." + id, Key: id, Acts: true, Before: json.RawMessage(`{"alias":"A"}`), After: json.RawMessage(`{"alias":"B"}`)}
	}
	forgotten := made("forgotten")
	forgotten.Forgotten = &changes.Undo{By: "admin-id", ByName: "Ada", Time: at}
	f.changes.list = []changes.Change{made("left"), made("gone"), made("entity_stays"), forgotten}
	f.changes.checks = map[string]gate.UndoCheck{
		"gone":         {State: gate.UndoGone, Forgettable: true},
		"entity_stays": {State: gate.UndoGone},
	}

	status, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/changes?state=forgotten&state=made", "", nil)
	if status != http.StatusOK {
		t.Fatalf("status %d: %s", status, data)
	}
	var got struct {
		Items []struct {
			ID          string        `json:"id"`
			Forgettable bool          `json:"forgettable"`
			Forgotten   *changes.Undo `json:"forgotten"`
			Check       string        `json:"check"`
		} `json:"items"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("%s: %v", data, err)
	}
	want := map[string]string{"left": "false as_left false", "gone": "true gone false", "entity_stays": "false gone false", "forgotten": "false  true"}
	for _, c := range got.Items {
		if line := fmt.Sprintf("%t %s %t", c.Forgettable, c.Check, c.Forgotten != nil); line != want[c.ID] {
			t.Errorf("%s: %q, want %q", c.ID, line, want[c.ID])
		}
	}
	if len(got.Items) != len(want) {
		t.Fatalf("listed %d items, want %d: %s", len(got.Items), len(want), data)
	}
	if len(f.changes.asked) != 1 || strings.Join(f.changes.asked[0], ",") != "left,gone,entity_stays" {
		t.Fatalf("undo checked %v", f.changes.asked)
	}
}

// An undo or a forget whose request has gone away is answered with no
// sentence, whatever the gate answered: nobody reads it, and the gate's
// record says what happened. The same failed announcement under a request
// still waiting is answered.
func TestUndoAndForgetAnswerNothingToARequestThatIsGone(t *testing.T) {
	t.Parallel()
	gone := fmt.Errorf("%w: announce the write: append audit entry: %w", gate.ErrNotAnnounced, context.Canceled)
	for _, route := range []struct {
		path string
		key  panel.Key
	}{
		{"/api/v1/changes/undo", panel.KeyUndoNotAnnounced},
		{"/api/v1/changes/forget", panel.KeyForgetNotAnnounced},
	} {
		for _, c := range []struct {
			name      string
			err       error
			cancelled bool
		}{
			{"not announced", gone, true},
			{"the log refuses", fmt.Errorf("%w; and the attempt could not be recorded: %w", gone, audit.ErrFailed), true},
			{"busy", gate.ErrBusy, true},
			{"control: waiting", gone, false},
		} {
			f := newFixture(t, rulestore.View{}, false)
			f.changes.err, f.changes.forgetErr = c.err, c.err
			ctx, cancel := context.WithCancel(context.Background())
			if c.cancelled {
				cancel()
			}
			req := f.request(ctx, t, f.admin(), http.MethodPost, route.path, "application/json", strings.NewReader(`{"id":"c3"}`))
			rec := httptest.NewRecorder()
			f.server.Config.Handler.ServeHTTP(rec, req)
			cancel()
			if len(f.changes.undone)+len(f.changes.forgotten) != 1 {
				t.Fatalf("%s, %s: the gate was not asked: %v %v", route.path, c.name, f.changes.undone, f.changes.forgotten)
			}
			if c.cancelled {
				if rec.Code != 499 || rec.Body.Len() != 0 {
					t.Errorf("%s, %s, request gone: %d %q, want 499 and no body", route.path, c.name, rec.Code, rec.Body)
				}
				continue
			}
			var answer struct {
				Key panel.Key `json:"key"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &answer); rec.Code != http.StatusInternalServerError || err != nil || answer.Key != route.key {
				t.Errorf("%s, request waiting: %d %s, want 500 and %s", route.path, rec.Code, rec.Body, route.key)
			}
		}
	}
}

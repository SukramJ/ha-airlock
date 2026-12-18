// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/approval"
	"github.com/SukramJ/ha-airlock/internal/phrase"
	"github.com/SukramJ/ha-airlock/internal/rulestore"
)

// fakeApprovals holds the calls it was given, and remembers each decision
// it was asked to record.
type fakeApprovals struct {
	list    []approval.Request
	decided []string
	err     error
}

func (f *fakeApprovals) Pending() []approval.Request { return f.list }

func (f *fakeApprovals) Decide(_ context.Context, id string, approve bool, by string) error {
	verdict := "deny"
	if approve {
		verdict = "approve"
	}
	f.decided = append(f.decided, verdict+" "+id+" by "+by)
	return f.err
}

// countingCore answers get_states with its states and counts the calls,
// or fails.
type countingCore struct {
	states string
	fail   bool
	calls  int
}

func (c *countingCore) Call(_ context.Context, command string, _, out any) error {
	c.calls++
	if c.fail || command != "get_states" {
		return errors.New("no answer")
	}
	return json.Unmarshal([]byte(c.states), out)
}

// shownCall is a waiting call as api/v1/approvals lists it.
type shownCall struct {
	ID         string `json:"id"`
	Client     string `json:"client"`
	ClientName string `json:"client_name"`
	Tool       string `json:"tool"`
	Summary    string `json:"summary"`
	Colour     string `json:"colour"`
	Arguments  string `json:"arguments"`
	System     bool   `json:"system"`
	Entities   []struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Kind  string `json:"kind"`
		State string `json:"state"`
		Known bool   `json:"known"`
	} `json:"entities"`
	Change *struct {
		Kind     string            `json:"kind"`
		Object   string            `json:"object"`
		Name     string            `json:"name"`
		Note     string            `json:"note"`
		Creation bool              `json:"creation"`
		Deletion bool              `json:"deletion"`
		Rows     []json.RawMessage `json:"rows"`
	} `json:"change"`
	Created string `json:"created"`
	Expires string `json:"expires"`
	Waiting int64  `json:"waiting_seconds"`
}

func (f *fixture) approvals(t *testing.T) []shownCall {
	t.Helper()
	status, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/approvals", "", nil)
	if status != http.StatusOK {
		t.Fatalf("status %d: %s", status, data)
	}
	var got struct {
		Approvals []shownCall `json:"approvals"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("%s: %v", data, err)
	}
	if got.Approvals == nil {
		t.Fatalf("the list is not an array: %s", data)
	}
	return got.Approvals
}

// A waiting call is listed as the server made it: the summary, the
// entities with their names and their present states, the arguments, the
// client's name and how long it has waited. The key the approval is bound
// to is not shown.
func TestWaitingCallIsListedWithItsEntitiesStates(t *testing.T) {
	t.Parallel()
	core := &countingCore{states: `[{"entity_id":"light.other","state":"on"},{"entity_id":"light.kitchen","state":"<i>off</i>"}]`}
	f := newFixtureOn(t, rulestore.View{}, false, core)
	created := time.Now().Add(-90 * time.Second)
	f.waiting.list = []approval.Request{{
		ID: "a1", Key: "secret-key-of-the-binding", Client: "c", Tool: "light_turn_on", Sentence: phrase.Sentence{Form: phrase.TurnOn, Object: "light.kitchen"},
		Arguments: json.RawMessage(`{"entity_id":"light.kitchen","n":9007199254740993}`),
		Entities:  []approval.Entity{{ID: "light.kitchen", Name: "Kitchen <b>ceiling</b>"}, {ID: "light.gone"}},
		CreatedAt: created, Expires: created.Add(approval.WaitFor),
	}}

	got := f.approvals(t)

	if len(got) != 1 {
		t.Fatalf("%d calls listed", len(got))
	}
	c := got[0]
	if c.ID != "a1" || c.Client != "c" || c.ClientName != "Client" || c.Tool != "light_turn_on" || c.Summary != "Turn on light.kitchen" ||
		c.Arguments != `{"entity_id":"light.kitchen","n":9007199254740993}` || c.Change != nil {
		t.Fatalf("listed %+v", c)
	}
	if len(c.Entities) != 2 || c.Entities[0].ID != "light.kitchen" || c.Entities[0].Name != "Kitchen <b>ceiling</b>" ||
		c.Entities[0].State != "<i>off</i>" || !c.Entities[0].Known || c.Entities[1].Known || c.Entities[1].State != "" {
		t.Fatalf("entities %+v", c.Entities)
	}
	if c.Waiting < 89 || c.Waiting > 100 || !strings.HasSuffix(c.Created, "Z") || !strings.HasSuffix(c.Expires, "Z") {
		t.Fatalf("waiting %d s, created %s, expires %s", c.Waiting, c.Created, c.Expires)
	}
	_, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/approvals", "", nil)
	if strings.Contains(string(data), "secret-key-of-the-binding") {
		t.Fatalf("the list shows the key: %s", data)
	}
}

// A waiting call says whether it is a system action, which cannot be
// undone, by the tier of the served tool: a switch is not, a backup is,
// and a tool the catalogue does not serve is marked as one, so that the
// warning is never missing where it applies.
func TestAWaitingSystemActionIsMarkedAsOne(t *testing.T) {
	t.Parallel()
	f := newFixtureOn(t, rulestore.View{}, false, &countingCore{states: `[]`})
	created := time.Now()
	for i, tool := range []string{"light_turn_on", "backup_create", "core_restart", "not_served"} {
		f.waiting.list = append(f.waiting.list, approval.Request{
			ID: tool, Client: "c", Tool: tool, Sentence: phrase.Sentence{Form: phrase.Run, Object: tool},
			CreatedAt: created.Add(time.Duration(i) * time.Second), Expires: created.Add(approval.WaitFor),
		})
	}

	want := map[string]bool{"light_turn_on": false, "backup_create": true, "core_restart": true, "not_served": true}
	got := f.approvals(t)
	if len(got) != len(want) {
		t.Fatalf("%d calls listed", len(got))
	}
	for _, c := range got {
		if c.System != want[c.Tool] {
			t.Errorf("%s: system %t", c.Tool, c.System)
		}
	}
}

// States are read only when an entity waits; without an answer from Home
// Assistant every call is still listed, its states unknown, so that it can
// still be decided.
func TestWaitingCallIsListedWithoutStatesWhenHomeAssistantDoesNotAnswer(t *testing.T) {
	t.Parallel()
	core := &countingCore{fail: true}
	f := newFixtureOn(t, rulestore.View{}, false, core)
	if got := f.approvals(t); len(got) != 0 || core.calls != 0 {
		t.Fatalf("%d calls listed, %d reads of the states with nothing waiting", len(got), core.calls)
	}
	f.waiting.list = []approval.Request{{
		ID: "a1", Client: "unknown-client", Tool: "light_turn_on", Sentence: phrase.Sentence{Form: phrase.TurnOn, Object: "light.kitchen"},
		Entities: []approval.Entity{{ID: "light.kitchen", Name: "Kitchen"}},
	}}

	got := f.approvals(t)

	if len(got) != 1 || len(got[0].Entities) != 1 || got[0].Entities[0].Known || core.calls != 1 {
		t.Fatalf("listed %+v after %d reads", got, core.calls)
	}
	if got[0].ClientName != "" || got[0].Arguments != `{}` {
		t.Fatalf("a client without a grant has a name, or no arguments are not an object: %+v", got[0])
	}
	if !strings.Contains(f.log.String(), "entity states could not be read") {
		t.Fatalf("the failure is not logged:\n%s", f.log)
	}
}

// A configuration change is listed field by field, as the server laid it
// out; a creation and a deletion say so.
func TestWaitingChangeIsListedFieldByField(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	f.waiting.list = []approval.Request{
		{ID: "u", Client: "c", Tool: "input_boolean_update", Sentence: phrase.Sentence{Form: phrase.Change, Noun: phrase.Noun{English: "helper", Article: "a", German: "Helfer", Gender: phrase.Masculine}, Object: "input_boolean.guest"}, Change: &approval.Difference{
			Kind: "helper", Object: "input_boolean.guest", Name: "Guests <i>",
			Before: json.RawMessage(`{"name":"Guests","icon":"mdi:account","initial":false}`),
			After:  json.RawMessage(`{"initial": false, "name":"<b>Visitors</b>"}`),
			Note:   phrase.AreaFloorMoves,
		}},
		{ID: "c", Client: "c", Tool: "input_boolean_create", Change: &approval.Difference{Kind: "helper", After: json.RawMessage(`{"name":"Guests"}`)}},
		{ID: "d", Client: "c", Tool: "input_boolean_delete", Change: &approval.Difference{Kind: "helper", Object: "input_boolean.old", Before: json.RawMessage(`{"name":"Old"}`)}},
	}

	got := f.approvals(t)

	if len(got) != 3 || got[0].Change == nil || got[1].Change == nil || got[2].Change == nil {
		t.Fatalf("listed %+v", got)
	}
	u := got[0].Change
	rows := string(u.Rows[0]) + string(u.Rows[1]) + string(u.Rows[2])
	if u.Kind != "helper" || u.Object != "input_boolean.guest" || u.Name != "Guests <i>" || u.Note != phrase.AreaFloorMoves.In(phrase.English) || u.Creation || u.Deletion ||
		rows != `{"field":"icon","before":"\"mdi:account\"","after":"","in_before":true,"in_after":false,"changed":true}`+
			`{"field":"initial","before":"false","after":"false","in_before":true,"in_after":true,"changed":false}`+
			`{"field":"name","before":"\"Guests\"","after":"\"\u003cb\u003eVisitors\u003c/b\u003e\"","in_before":true,"in_after":true,"changed":true}` {
		t.Fatalf("update %+v rows %s", u, rows)
	}
	if !got[1].Change.Creation || got[1].Change.Deletion || got[2].Change.Creation || !got[2].Change.Deletion {
		t.Fatalf("creation %+v, deletion %+v", got[1].Change, got[2].Change)
	}
}

// A decision is recorded for the administrator the guard names, as the
// request says: approve or deny. A call that no longer waits answers 404,
// a failure to record 500.
func TestWaitingCallIsDecidedForTheAdministrator(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	for _, c := range []struct {
		body string
		want string
	}{
		{`{"id":"a1","approve":true}`, "approve a1 by admin-id"},
		{`{"id":"a2","approve":false}`, "deny a2 by admin-id"},
	} {
		status, _, data := f.do(t, f.admin(), http.MethodPost, "/api/v1/approvals/decide", "application/json", strings.NewReader(c.body))
		if status != http.StatusOK || f.waiting.decided[len(f.waiting.decided)-1] != c.want {
			t.Fatalf("%s: status %d, decided %v: %s", c.body, status, f.waiting.decided, data)
		}
		if want := strings.TrimSuffix(c.body, "}"); !strings.HasPrefix(strings.Replace(string(data), "approved", "approve", 1), want) {
			t.Errorf("%s: answer %s", c.body, data)
		}
	}

	for _, c := range []struct {
		err  error
		want int
	}{
		{approval.ErrUnknown, http.StatusNotFound},
		{errors.New("approval: record decision: disk full"), http.StatusInternalServerError},
	} {
		f.waiting.err = c.err
		status, _, data := f.do(t, f.admin(), http.MethodPost, "/api/v1/approvals/decide", "application/json", strings.NewReader(`{"id":"a3","approve":true}`))
		if status != c.want || strings.Contains(string(data), "disk full") {
			t.Errorf("%v: status %d, want %d: %s", c.err, status, c.want, data)
		}
	}
	if !strings.Contains(f.log.String(), "approval=a3 user=admin-id") {
		t.Errorf("a failed decision leaves no line:\n%s", f.log)
	}
}

// A request that does not name the call and the decision, or carries
// anything else, decides nothing.
func TestADecisionMustNameTheCallAndTheVerdict(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	for _, body := range []string{
		`{"id":"a1"}`, `{"approve":true}`, `{"id":"","approve":true}`, `{"id":"a1","approve":"yes"}`,
		`{"id":"a1","approve":true,"by":"someone"}`, `{"id":"a1","approve":true}{}`, `[]`,
	} {
		status, _, data := f.do(t, f.admin(), http.MethodPost, "/api/v1/approvals/decide", "application/json", strings.NewReader(body))
		if status != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400: %s", body, status, data)
		}
	}
	if len(f.waiting.decided) != 0 {
		t.Fatalf("decided %v", f.waiting.decided)
	}
}

// An App a waiting call acts on is listed as an App, by its slug and name,
// with no state: Home Assistant keeps none for it, so no states are read
// for a call that names only an App.
func TestAWaitingAppIsListedAsAnAppWithoutAState(t *testing.T) {
	t.Parallel()
	core := &countingCore{states: `[{"entity_id":"core_samba","state":"on"}]`}
	f := newFixtureOn(t, rulestore.View{}, false, core)
	created := time.Now()
	f.waiting.list = []approval.Request{{
		ID: "a1", Client: "c", Tool: "app_stop", Sentence: phrase.Sentence{Form: phrase.StopApp, Object: "core_samba"},
		Arguments: json.RawMessage(`{"app":"core_samba"}`),
		Entities:  []approval.Entity{{ID: "core_samba", Name: "Samba share", App: true}},
		CreatedAt: created, Expires: created.Add(approval.WaitFor),
	}}

	got := f.approvals(t)

	if len(got) != 1 || len(got[0].Entities) != 1 {
		t.Fatalf("listed %+v", got)
	}
	if e := got[0].Entities[0]; e.ID != "core_samba" || e.Name != "Samba share" || e.Kind != "app" || e.State != "" || e.Known {
		t.Fatalf("the App is listed as %+v", e)
	}
	if core.calls != 0 {
		t.Fatalf("states were read %d times for a call that names only an App", core.calls)
	}
}

// A waiting call that names a text in password mode, such as a scene that
// sets it, shows no state of it: its state is the password (ADR 0033).
// The control: a text in text mode beside it shows its state.
func TestWaitingCallShowsNoStateOfAPasswordText(t *testing.T) {
	t.Parallel()
	core := &countingCore{states: `[{"entity_id":"text.vault","state":"hunter2","attributes":{"mode":"password"}},` +
		`{"entity_id":"input_text.note","state":"Ada","attributes":{"mode":"text"}}]`}
	f := newFixtureOn(t, rulestore.View{}, false, core)
	created := time.Now()
	f.waiting.list = []approval.Request{{
		ID: "a1", Key: "k", Client: "c", Tool: "scene_turn_on", Sentence: phrase.Sentence{Form: phrase.Activate, Object: "scene.evening"},
		Arguments: json.RawMessage(`{"entity_id":"scene.evening"}`),
		Entities:  []approval.Entity{{ID: "text.vault"}, {ID: "input_text.note"}},
		CreatedAt: created, Expires: created.Add(approval.WaitFor),
	}}
	got := f.approvals(t)
	if len(got) != 1 || len(got[0].Entities) != 2 || got[0].Entities[0].State != "[redacted]" || got[0].Entities[1].State != "Ada" {
		t.Fatalf("listed %+v", got)
	}
	_, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/approvals", "", nil)
	if strings.Contains(string(data), "hunter2") {
		t.Fatalf("the list shows the password: %s", data)
	}
}

// A call that sets a colour carries it for the page's swatch, from the
// sentence's checked value (ADR 0034, L6); a call of another value, or a
// colour of another shape, carries none.
func TestWaitingCallShowsASwatchOfTheCheckedColour(t *testing.T) {
	t.Parallel()
	f := newFixtureOn(t, rulestore.View{}, false, &countingCore{states: `[]`})
	created := time.Now()
	request := func(id string, value phrase.Value) approval.Request {
		return approval.Request{
			ID: id, Key: id, Client: "c", Tool: "light_turn_on_rgb_color",
			Sentence:  phrase.Sentence{Form: phrase.TurnOnInColour, Object: "light.desk", Value: value},
			Arguments: json.RawMessage(`{"entity_id":"light.desk"}`), Entities: []approval.Entity{{ID: "light.desk"}},
			CreatedAt: created, Expires: created.Add(approval.WaitFor),
		}
	}
	f.waiting.list = []approval.Request{
		request("a1", phrase.Value{Kind: phrase.Colour, Text: "#FF8800"}),
		request("a2", phrase.Value{Kind: phrase.Option, Text: "#FF8800"}),
		request("a3", phrase.Value{Kind: phrase.Colour, Text: "red;x"}),
	}
	got := f.approvals(t)
	if len(got) != 3 || got[0].Colour != "#FF8800" || got[1].Colour != "" || got[2].Colour != "" {
		t.Fatalf("listed %+v", got)
	}
}

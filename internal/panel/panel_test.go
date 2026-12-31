// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/panel"
	"github.com/SukramJ/ha-airlock/internal/resolve"
	"github.com/SukramJ/ha-airlock/internal/restored"
	"github.com/SukramJ/ha-airlock/internal/rules"
	"github.com/SukramJ/ha-airlock/internal/rulestore"
	"github.com/SukramJ/ha-airlock/internal/snapshot"
	"github.com/SukramJ/ha-airlock/internal/worksession"
)

type fakeRules struct{ view rulestore.View }

func (f fakeRules) View() rulestore.View { return f.view }

func (f fakeRules) InForce() ([]rules.Rule, string, error) { return nil, f.view.Hash, nil }

// The fake takes every change and keeps none: the composition root's
// tests change the rules through the real store.
func (fakeRules) Apply(context.Context, string, []byte, rulestore.Administrator) error { return nil }

func (fakeRules) Accept(context.Context, string, rulestore.Administrator) error { return nil }

func (fakeRules) Reset(context.Context, rulestore.Administrator) error { return nil }

// noCore is a Home Assistant that answers nothing.
type noCore struct{}

func (noCore) Call(context.Context, string, any, any) error {
	return errors.New("no Home Assistant here")
}

// cannedCore answers each command with its canned JSON result.
type cannedCore map[string]string

func (c cannedCore) Call(_ context.Context, command string, _, out any) error {
	result, ok := c[command]
	if !ok {
		return fmt.Errorf("no answer for %s", command)
	}
	return json.Unmarshal([]byte(result), out)
}

// oneLight is a Home Assistant with one light that has only a state.
var oneLight = cannedCore{
	"config/device_registry/list": `[]`, "config/area_registry/list": `[]`,
	"config/device_registry/list_composite_splits": `{}`, "config/entity_registry/list": `[]`,
	"get_states": `[{"entity_id":"light.desk","attributes":{}}]`, "config/entity_registry/get_entries": `{"light.desk":null}`,
	"config/floor_registry/list": `[]`, "config/label_registry/list": `[]`,
}

// routeQuery is the query each route needs to answer an administrator,
// and routeBody the body of each route that is not a GET.
var (
	routeQuery = map[string]string{
		"/api/v1/in-force": "?client=c",
		"/api/v1/explain":  "?client=c&entity=light.desk",
		"/api/v1/names":    "?kind=areas",

		"/api/v1/session/acts": "?session=s1",
	}
	routeBody = map[string]string{
		"/api/v1/what-if":             `{"client":"c","tool":"states_get","arguments":{}}`,
		"/api/v1/changes/undo":        `{"id":"c1"}`,
		"/api/v1/changes/forget":      `{"id":"c1"}`,
		"/api/v1/opened/acknowledge":  `{"items":[{"entity_id":"light.a","hash":"h"}]}`,
		"/api/v1/approvals/decide":    `{"id":"a1","approve":false}`,
		"/api/v1/filters":             `{"view":"audit","name":"Denied","query":"decision=deny"}`,
		"/api/v1/filters/delete":      `{"view":"audit","name":"Denied"}`,
		"/api/v1/clients/decide":      `{"code":"ABCD-EFGH","approve":false}`,
		"/api/v1/clients/revoke":      `{"grant":"g1"}`,
		"/api/v1/halt":                `{"engage":false}`,
		"/api/v1/restore/acknowledge": `{"record":7}`,
		"/api/v1/audit/remove":        `{"through":7}`,
		"/api/v1/preferences":         `{"language":""}`,
		"/api/v1/rules/check":         `{"base":"h","rules":"{\"version\":1,\"rules\":[]}"}`,
		"/api/v1/rules":               `{"base":"h","rules":"{\"version\":1,\"rules\":[]}","shown":""}`,
		"/api/v1/rules/accept":        `{"shown":"h"}`,
		"/api/v1/rules/reset":         `{}`,
		"/api/v1/session/open":        `{"client":"c","scope":{"registries":true},"numbers":{"minutes":30,"writes":30}}`,
		"/api/v1/session/end":         `{"session":"s1"}`,
		"/api/v1/session/undo":        `{"session":"s1"}`,
		"/api/v1/session/acknowledge": `{"session":"s1"}`,
	}
)

// fakeForecaster answers every what-if with its forecast and keeps what it
// was asked.
type fakeForecaster struct {
	forecast gate.Forecast
	caller   rules.Caller
	tool     string
	args     json.RawMessage
}

func (f *fakeForecaster) WhatIf(_ context.Context, _ []rules.Rule, _ string, caller rules.Caller, tool string, args json.RawMessage) gate.Forecast {
	f.caller, f.tool, f.args = caller, tool, args
	return f.forecast
}

// fakeWriter answers the listing of what was written with its items and
// keeps the caller lookup it was given.
type fakeWriter struct {
	items    []gate.Written
	callerOf func(string) (rules.Caller, error)
	would    []gate.WrittenChange
	wouldErr error
}

func (f *fakeWriter) WrittenUnder(_ context.Context, _, _ []rules.Rule, callerOf func(string) (rules.Caller, error)) ([]gate.WrittenChange, error) {
	f.callerOf = callerOf
	return f.would, f.wouldErr
}

func (f *fakeWriter) Written(_ context.Context, _ []rules.Rule, callerOf func(string) (rules.Caller, error)) []gate.Written {
	f.callerOf = callerOf
	return f.items
}

type fakeAudit struct {
	page   audit.Page
	err    error
	before uint64
	limit  int
	filter audit.Filter

	segments []audit.SegmentInfo

	removeErr error
	removed   uint64
	by        string
}

func (f *fakeAudit) RemoveSegments(_ context.Context, through uint64, by string) error {
	if f.removeErr == nil {
		f.removed, f.by = through, by
	}
	return f.removeErr
}

func (f *fakeAudit) Segments() ([]audit.SegmentInfo, error) { return f.segments, nil }

func (f *fakeAudit) Read(_ context.Context, before uint64, limit int, filter audit.Filter) (audit.Page, error) {
	f.before, f.limit, f.filter = before, limit, filter
	return f.page, f.err
}

type fixture struct {
	guard    *panel.Guard
	api      *panel.API
	audit    *fakeAudit
	changes  *fakeChanges
	waiting  *fakeApprovals
	clients  *fakeClients
	halt     *fakeSwitch
	forecast *fakeForecaster
	writer   *fakeWriter
	prefs    *fakePrefs
	watcher  *fakeWatcher
	restores *fakeRestores
	sessions *fakeSessions
	standing []panel.Notice
	server   *httptest.Server
	log      *bytes.Buffer
}

func newFixture(t *testing.T, view rulestore.View, halted bool) *fixture {
	t.Helper()
	return newFixtureOn(t, view, halted, oneLight)
}

// newFixtureOn is newFixture over the Home Assistant given.
func newFixtureOn(t *testing.T, view rulestore.View, halted bool, core resolve.Core) *fixture {
	t.Helper()
	f := &fixture{audit: &fakeAudit{}, changes: &fakeChanges{}, waiting: &fakeApprovals{}, clients: oneClient(), halt: &fakeSwitch{engaged: halted}, forecast: &fakeForecaster{}, writer: &fakeWriter{}, prefs: &fakePrefs{}, watcher: &fakeWatcher{}, restores: &fakeRestores{pending: &restored.Pending{Record: 7}}, sessions: &fakeSessions{pending: &worksession.Review{ID: "s1"}}, log: &bytes.Buffer{}}
	logger := slog.New(slog.NewTextHandler(f.log, nil))
	guard, err := panel.NewGuard(logger)
	if err != nil {
		t.Fatal(err)
	}
	f.guard = guard
	api, err := panel.New(panel.Config{
		Guard: guard, Version: "1.2.3-test", Halt: f.halt,
		Rules: fakeRules{view}, Audit: f.audit, Core: core, Clients: f.clients, Changes: f.changes,
		Approvals: f.waiting, Forecaster: f.forecast, Writer: f.writer, Tools: catalog.All(), Prefs: f.prefs, Watcher: f.watcher, Restores: f.restores, Sessions: f.sessions, Standing: func() []panel.Notice { return f.standing }, Logger: logger,
	})
	if err != nil {
		t.Fatal(err)
	}
	f.api = api
	mux := http.NewServeMux()
	api.Register(mux)
	f.server = httptest.NewServer(mux)
	t.Cleanup(f.server.Close)
	return f
}

type caller struct {
	admin bool
	user  string
	token string
}

func (f *fixture) do(t *testing.T, c caller, method, path, contentType string, body io.Reader) (status int, header http.Header, data []byte) {
	t.Helper()
	req := f.request(context.Background(), t, c, method, path, contentType, body)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, err = io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, resp.Header, data
}

// request is the request do sends, under ctx.
func (f *fixture) request(ctx context.Context, t *testing.T, c caller, method, path, contentType string, body io.Reader) *http.Request {
	t.Helper()
	if body == nil {
		body = http.NoBody
	}
	req, err := http.NewRequestWithContext(ctx, method, f.server.URL+path, body)
	if err != nil {
		t.Fatal(err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if c.user != "" {
		req.Header.Set("X-Remote-User-Id", c.user)
		req.Header.Set("X-Remote-User-Display-Name", "Ada Admin")
		if c.admin {
			req.Header.Set("X-Remote-User-Groups", "system-users, system-admin")
		} else {
			req.Header.Set("X-Remote-User-Groups", "system-users")
		}
	}
	if c.token != "" {
		req.Header.Set("X-Airlock-Token", c.token)
	}
	return req
}

func (f *fixture) admin() caller {
	return caller{admin: true, user: "admin-id", token: f.guard.Token()}
}

// Every route refuses a caller who is not a Home Assistant administrator
// or does not send the page's token, and answers the one who is and does.
func TestEveryRouteNeedsTheAdministratorAndTheToken(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{Hash: "h"}, false)
	if len(panel.Routes()) == 0 {
		t.Fatal("the API has no routes")
	}
	for _, route := range panel.Routes() {
		for name, c := range map[string]struct {
			who  caller
			want int
		}{
			"nobody":                  {caller{}, http.StatusForbidden},
			"administrator, no token": {caller{admin: true, user: "admin-id"}, http.StatusForbidden},
			"administrator, wrong token": {
				caller{admin: true, user: "admin-id", token: f.guard.Token() + "x"}, http.StatusForbidden,
			},
			"user with the token":          {caller{user: "user-id", token: f.guard.Token()}, http.StatusForbidden},
			"no user id, with the token":   {caller{token: f.guard.Token()}, http.StatusForbidden},
			"administrator with the token": {f.admin(), http.StatusOK},
		} {
			var body io.Reader
			contentType := ""
			if route.Method != http.MethodGet {
				body, contentType = strings.NewReader(routeBody[route.Path]), "application/json"
			}
			got, header, data := f.do(t, c.who, route.Method, route.Path+routeQuery[route.Path], contentType, body)
			if got != c.want {
				t.Errorf("%s %s, %s: status %d, want %d: %s", route.Method, route.Path, name, got, c.want, data)
			}
			if ct := header.Get("Content-Type"); ct != "application/json" {
				t.Errorf("%s %s, %s: Content-Type %q", route.Method, route.Path, name, ct)
			}
			if cc := header.Get("Cache-Control"); cc != "no-store" {
				t.Errorf("%s %s, %s: Cache-Control %q", route.Method, route.Path, name, cc)
			}
		}
	}
	if !strings.Contains(f.log.String(), "api refused") {
		t.Errorf("a refusal leaves no log line:\n%s", f.log)
	}
	if strings.Contains(f.log.String(), f.guard.Token()) {
		t.Errorf("the token is in the log:\n%s", f.log)
	}
}

// Two guards never share a token: a page drawn before a restart is not
// answered by the next process.
func TestEachGuardHasItsOwnToken(t *testing.T) {
	t.Parallel()
	a, err := panel.NewGuard(slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	b, err := panel.NewGuard(slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	if a.Token() == b.Token() || len(a.Token()) < 40 {
		t.Fatalf("tokens %q and %q", a.Token(), b.Token())
	}
	if !a.Matches(a.Token()) || a.Matches(b.Token()) || a.Matches("") {
		t.Fatal("Matches accepts another token or none")
	}
}

// A request that changes something carries JSON of bounded size: a form a
// foreign page can post without a preflight is refused before the
// handler reads it.
func TestAWriteNeedsAJSONBodyOfBoundedSize(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	var read []byte
	mux := http.NewServeMux()
	mux.Handle("POST /echo", f.guard.Protect(func(w http.ResponseWriter, r *http.Request, _ string) {
		data, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "too large", http.StatusRequestEntityTooLarge)
			return
		}
		read = data
		w.WriteHeader(http.StatusOK)
	}))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	f.server = srv

	for name, c := range map[string]struct {
		contentType string
		body        string
		want        int
	}{
		"form":              {"application/x-www-form-urlencoded", "a=b", http.StatusUnsupportedMediaType},
		"plain text":        {"text/plain", `{}`, http.StatusUnsupportedMediaType},
		"no type":           {"", `{}`, http.StatusUnsupportedMediaType},
		"json":              {"application/json", `{}`, http.StatusOK},
		"json with charset": {"application/json; charset=utf-8", `{}`, http.StatusOK},
		"json beyond limit": {"application/json", `"` + strings.Repeat("a", panel.BodyLimit) + `"`, http.StatusRequestEntityTooLarge},
	} {
		got, _, data := f.do(t, f.admin(), http.MethodPost, "/echo", c.contentType, strings.NewReader(c.body))
		if got != c.want {
			t.Errorf("%s: status %d, want %d: %s", name, got, c.want, data)
		}
	}
	if string(read) != `{}` {
		t.Errorf("the handler read %q", read)
	}
}

func TestStatusNamesVersionHaltAndRules(t *testing.T) {
	t.Parallel()
	for _, halted := range []bool{false, true} {
		f := newFixture(t, rulestore.View{Hash: "abc", Rules: 2, Broken: ""}, halted)
		_, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/status", "", nil)
		var got map[string]any // wire-decoded JSON
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatalf("%s: %v", data, err)
		}
		if got["version"] != "1.2.3-test" || got["halted"] != halted || got["rules_hash"] != "abc" {
			t.Errorf("halted %t: %s", halted, data)
		}
		if _, ok := got["rules_broken"]; ok {
			t.Errorf("rules in force are reported broken: %s", data)
		}
		// Without a notice the list is empty, never null.
		if !strings.Contains(string(data), `"notices":[]`) {
			t.Errorf("no empty list of notices: %s", data)
		}
	}
	f := newFixture(t, rulestore.View{Hash: "abc", Broken: "changed outside the page"}, false)
	_, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/status", "", nil)
	if !strings.Contains(string(data), `"rules_broken":"changed outside the page"`) {
		t.Errorf("broken rules: %s", data)
	}
}

func TestRulesAreTheStoredSet(t *testing.T) {
	t.Parallel()
	view := rulestore.View{Text: `{"version":1,"rules":[]}`, Hash: "abc", Rules: 0, Broken: "b", Acceptable: true}
	f := newFixture(t, view, false)
	_, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/rules", "", nil)
	want := `{"text":"{\"version\":1,\"rules\":[]}","hash":"abc","count":0,"broken":"b","acceptable":true,"classes":[`
	if !strings.HasPrefix(strings.TrimSpace(string(data)), want) {
		t.Errorf("rules:\n%s\nwant\n%s", data, want)
	}
}

func TestAuditCarriesTheRecordsAsLogged(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	at := time.Date(2026, 11, 30, 8, 0, 0, 0, time.UTC)
	f.audit.page = audit.Page{Verified: 250, First: 1, Last: 250, More: true, Next: 151, Records: make([]audit.Record, 100)}
	for i := range f.audit.page.Records {
		f.audit.page.Records[i] = audit.Record{Seq: uint64(250 - i), Time: at, Entry: audit.Entry{Event: "tool_call"}}
	}
	f.audit.page.Records[0].Entry = audit.Entry{
		Event: "tool_call", Client: "c", Tool: "entities_list", Decision: "filtered", Rules: []string{"r1"},
		Arguments: json.RawMessage(`{"a":1}`), Result: "ok", DurationMS: 7, Omitted: 3,
	}

	_, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/audit?after=251&limit=100", "", nil)

	if f.audit.before != 251 || f.audit.limit != 100 {
		t.Errorf("read before %d, limit %d", f.audit.before, f.audit.limit)
	}
	var got struct {
		Items    []map[string]any `json:"items"` // wire-decoded JSON
		Verified uint64           `json:"verified"`
		Next     string           `json:"next"`
		Broken   string           `json:"broken"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("%s: %v", data, err)
	}
	first := got.Items[0]
	if got.Verified != 250 || got.Next != "151" || len(got.Items) != 100 || got.Broken != "" {
		t.Errorf("page: verified %d, next %q, %d records", got.Verified, got.Next, len(got.Items))
	}
	if first["seq"] != float64(250) || first["decision"] != "filtered" || first["omitted"] != float64(3) ||
		first["time"] != "2026-11-30T08:00:00Z" || fmt.Sprint(first["arguments"]) != "map[a:1]" {
		t.Errorf("first record: %v", first)
	}
}

// A log in segments: the page names the records it speaks of, goes on in
// an older segment though it holds no match, shows a carried record with
// the one it repeats, and lists the segments. A log of one file has no
// list.
func TestAuditOfALogInSegmentsSaysWhatItRead(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	f.audit.page = audit.Page{Verified: 40, First: 61, Last: 100, More: true, Next: 61, Records: []audit.Record{
		{Seq: 62, Entry: audit.Entry{Event: audit.EventCarried}, Carried: &audit.Record{Seq: 7, Hash: "h7", Entry: audit.Entry{Event: "kill_switch", Decision: "engaged"}}},
	}}
	f.audit.segments = []audit.SegmentInfo{
		{First: 61, Last: 100, State: audit.SegmentActive, File: "audit/00000000000000000061.jsonl"},
		{First: 1, Last: 60, State: audit.SegmentBroken, File: "audit.jsonl", Reason: "line 3"},
	}
	type answer struct {
		First, Last uint64
		Next        string
		Items       []struct {
			Carried struct {
				Seq             uint64
				Event, Decision string
			}
		}
		Segments []audit.SegmentInfo
	}
	read := func() (got answer) {
		_, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/audit", "", nil)
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatalf("%s: %v", data, err)
		}
		return got
	}
	got := read()
	if got.First != 61 || got.Last != 100 || got.Next != "61" || len(got.Segments) != 2 || got.Segments[1].Reason != "line 3" {
		t.Errorf("answer %+v", got)
	}
	if c := got.Items[0].Carried; c.Seq != 7 || c.Event != "kill_switch" || c.Decision != "engaged" {
		t.Errorf("carried %+v", c)
	}
	f.audit.segments = f.audit.segments[:1]
	if got := read(); got.Segments != nil {
		t.Errorf("one file is listed as segments: %+v", got.Segments)
	}
}

// The administrator removes the log's files up to the record they name; a
// refusal says why, and removes nothing.
func TestSegmentsAreRemovedForTheAdministratorWhoNamesTheirEnd(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	for err, want := range map[error]int{
		audit.ErrNotRemovable:   http.StatusConflict,
		audit.ErrRemovalPending: http.StatusConflict,
		snapshot.ErrStanding:    http.StatusConflict,
		errors.New("disk"):      http.StatusInternalServerError,
	} {
		f.audit.removeErr = fmt.Errorf("remove: %w", err)
		if status, data := f.post(t, "/api/v1/audit/remove", `{"through":60}`); status != want {
			t.Errorf("%v: status %d: %s", err, status, data)
		}
	}
	f.audit.removeErr = nil
	if status, _ := f.post(t, "/api/v1/audit/remove", `{}`); status != http.StatusBadRequest || f.audit.removed != 0 {
		t.Errorf("no record named: status %d, removed %d", status, f.audit.removed)
	}
	if status, data := f.post(t, "/api/v1/audit/remove", `{"through":60}`); status != http.StatusOK || f.audit.removed != 60 || f.audit.by == "" {
		t.Errorf("status %d: %s; removed %d by %q", status, data, f.audit.removed, f.audit.by)
	}
}

// The list states each half of a write's other half, and, for the whole
// log, the writes announced and not closed and those whose outcome is not
// known; a page without any says nothing of them.
func TestAuditStatesThePairAndTheWritesWithoutAnOutcome(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	at := time.Date(2026, 12, 5, 8, 0, 0, 0, time.FixedZone("CET", 3600))
	f.audit.page = audit.Page{Verified: 3, Records: []audit.Record{
		{Seq: 3, Time: at, Entry: audit.Entry{Event: "tool_call", Intent: 1}},
		{Seq: 2, Time: at, Entry: audit.Entry{Event: "tool_call", Tool: "states_get"}},
	}}
	plain, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/audit", "", nil)
	if plain != http.StatusOK || strings.Contains(string(data), `"pair"`) ||
		strings.Contains(string(data), `"open"`) || strings.Contains(string(data), `"unknown"`) {
		t.Fatalf("a page without pairs: status %d: %s", plain, data)
	}

	f.audit.page.Pairs = map[uint64]audit.Counterpart{3: {Seq: 1, Time: at, Event: "tool_call", Arguments: json.RawMessage(`{"a":1}`)}}
	f.audit.page.Open = []audit.Record{{Seq: 4, Time: at, Entry: audit.Entry{Event: "change_undone", Client: "ha-airlock", Tool: "scene_set", Phase: audit.PhaseIntent}}}
	f.audit.page.Unknown = []uint64{1}
	_, _, data = f.do(t, f.admin(), http.MethodGet, "/api/v1/audit", "", nil)
	var got struct {
		Items []struct {
			Seq  uint64 `json:"seq"`
			Pair *struct {
				Seq       uint64          `json:"seq"`
				Time      string          `json:"time"`
				Event     string          `json:"event"`
				Arguments json.RawMessage `json:"arguments"`
			} `json:"pair"`
		} `json:"items"`
		Open []struct {
			Seq    uint64 `json:"seq"`
			Time   string `json:"time"`
			Event  string `json:"event"`
			Client string `json:"client"`
			Tool   string `json:"tool"`
		} `json:"open"`
		Unknown []uint64 `json:"unknown"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("%s: %v", data, err)
	}
	if p := got.Items[0].Pair; p == nil || p.Seq != 1 || p.Event != "tool_call" || p.Time != "2026-12-05T07:00:00Z" || string(p.Arguments) != `{"a":1}` {
		t.Errorf("outcome 3: pair %+v; want intent 1 with its arguments, in UTC", p)
	}
	if got.Items[1].Pair != nil {
		t.Errorf("record 2 has no other half: %+v", got.Items[1].Pair)
	}
	if len(got.Open) != 1 || got.Open[0].Seq != 4 || got.Open[0].Event != "change_undone" || got.Open[0].Client != "ha-airlock" ||
		got.Open[0].Tool != "scene_set" || got.Open[0].Time != "2026-12-05T07:00:00Z" {
		t.Errorf("open = %+v", got.Open)
	}
	if !slices.Equal(got.Unknown, []uint64{1}) {
		t.Errorf("unknown = %v", got.Unknown)
	}

	f.audit.err = fmt.Errorf("line 3: %w", audit.ErrBroken)
	_, _, data = f.do(t, f.admin(), http.MethodGet, "/api/v1/audit", "", nil)
	if strings.Contains(string(data), `"open"`) || strings.Contains(string(data), `"unknown"`) {
		t.Errorf("a broken chain names no open or unknown writes: %s", data)
	}
}

// Announcements=hide asks the log to leave out the records that announce a
// write; any other value is refused rather than read as none.
func TestAuditHidesAnnouncementsOnlyWhenAsked(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	f.do(t, f.admin(), http.MethodGet, "/api/v1/audit", "", nil)
	if f.audit.filter.HideAnnouncements {
		t.Error("announcements hidden although not asked")
	}
	f.do(t, f.admin(), http.MethodGet, "/api/v1/audit?announcements=hide", "", nil)
	if !f.audit.filter.HideAnnouncements {
		t.Error("announcements=hide did not reach the log")
	}
	f.audit.filter = audit.Filter{}
	for _, bad := range []string{"announcements=show", "announcements=hide&announcements=show"} {
		status, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/audit?"+bad, "", nil)
		if status != http.StatusBadRequest || !strings.Contains(string(data), `"error.audit.announcements"`) {
			t.Errorf("%s: status %d: %s", bad, status, data)
		}
	}
}

func TestAuditPassesTheFiltersAndBoundsTheLimit(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	f.audit.page = audit.Page{Verified: 3, Records: []audit.Record{{Seq: 2, Entry: audit.Entry{Event: "tool_call", Decision: "deny"}}}}

	f.audit.page.Total = 7
	f.audit.page.Facets = map[audit.Facet]map[string]int{audit.FacetDecision: {"deny": 7, "allow": 40}}
	_, _, data := f.do(t, f.admin(), http.MethodGet,
		"/api/v1/audit?decision=deny&decision=ask&client=c1&tool=light_turn_on&event=tool_call&rule=r1&q=Kitchen", "", nil)
	want := audit.Filter{
		Decision: []string{"deny", "ask"}, Client: []string{"c1"}, Tool: []string{"light_turn_on"},
		Event: []string{"tool_call"}, Rule: []string{"r1"}, Query: "Kitchen",
	}
	if f.audit.limit != 25 || fmt.Sprintf("%+v", f.audit.filter) != fmt.Sprintf("%+v", want) {
		t.Errorf("read limit %d, filter %+v; want 25 and %+v", f.audit.limit, f.audit.filter, want)
	}
	if !strings.Contains(string(data), `"total":7`) ||
		!strings.Contains(string(data), `"decision":[{"value":"allow","count":40},{"value":"deny","count":7}]`) {
		t.Errorf("the answer carries the log's total and facets, most frequent first: %s", data)
	}
	if strings.Contains(string(data), `"next"`) {
		t.Errorf("a page with fewer records than the limit has no older page: %s", data)
	}
	f.do(t, f.admin(), http.MethodGet, "/api/v1/audit?limit=100000", "", nil)
	if f.audit.limit != 200 {
		t.Errorf("limit %d, want the cap 200", f.audit.limit)
	}
	for _, bad := range []string{"0", "-1", "ten"} {
		if status, _, _ := f.do(t, f.admin(), http.MethodGet, "/api/v1/audit?limit="+bad, "", nil); status != http.StatusBadRequest {
			t.Errorf("limit %s: status %d, want 400", bad, status)
		}
	}
}

func TestAuditSaysWhenTheLogIsNotIntact(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	f.audit.page = audit.Page{Verified: 4, Records: []audit.Record{{Seq: 4, Entry: audit.Entry{Event: "tool_call"}}}}
	f.audit.err = fmt.Errorf("line 5: %w", audit.ErrBroken)
	status, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/audit", "", nil)
	if status != http.StatusOK || !strings.Contains(string(data), `"broken":"line 5:`) || !strings.Contains(string(data), `"seq":4`) {
		t.Errorf("status %d: %s", status, data)
	}

	f.audit.err = errors.New("disk")
	if status, _, data = f.do(t, f.admin(), http.MethodGet, "/api/v1/audit", "", nil); status != http.StatusInternalServerError || strings.Contains(string(data), "disk") {
		t.Errorf("unreadable log: status %d: %s", status, data)
	}
	if status, _, _ = f.do(t, f.admin(), http.MethodGet, "/api/v1/audit?after=newest", "", nil); status != http.StatusBadRequest {
		t.Errorf("bad before: status %d", status)
	}
}

// A half-wired API is not built: a missing collaborator is an error, never
// a route that answers without it.
func TestNewRefusesAMissingCollaborator(t *testing.T) {
	t.Parallel()
	logger := slog.New(slog.DiscardHandler)
	guard, err := panel.NewGuard(logger)
	if err != nil {
		t.Fatal(err)
	}
	full := panel.Config{
		Guard: guard, Version: "v", Halt: &fakeSwitch{}, Rules: fakeRules{}, Audit: &fakeAudit{},
		Core: noCore{}, Clients: &fakeClients{}, Changes: &fakeChanges{}, Approvals: &fakeApprovals{}, Forecaster: &fakeForecaster{}, Writer: &fakeWriter{}, Tools: catalog.All(), Prefs: &fakePrefs{}, Watcher: &fakeWatcher{}, Restores: &fakeRestores{}, Sessions: &fakeSessions{}, Logger: logger,
	}
	for name, change := range map[string]func(*panel.Config){
		"guard":      func(c *panel.Config) { c.Guard = nil },
		"halt":       func(c *panel.Config) { c.Halt = nil },
		"rules":      func(c *panel.Config) { c.Rules = nil },
		"audit":      func(c *panel.Config) { c.Audit = nil },
		"core":       func(c *panel.Config) { c.Core = nil },
		"clients":    func(c *panel.Config) { c.Clients = nil },
		"changes":    func(c *panel.Config) { c.Changes = nil },
		"approvals":  func(c *panel.Config) { c.Approvals = nil },
		"forecaster": func(c *panel.Config) { c.Forecaster = nil },
		"writer":     func(c *panel.Config) { c.Writer = nil },
		"tools":      func(c *panel.Config) { c.Tools = nil },
		"prefs":      func(c *panel.Config) { c.Prefs = nil },
		"watcher":    func(c *panel.Config) { c.Watcher = nil },
		"restores":   func(c *panel.Config) { c.Restores = nil },
		"sessions":   func(c *panel.Config) { c.Sessions = nil },
		"logger":     func(c *panel.Config) { c.Logger = nil },
	} {
		cfg := full
		change(&cfg)
		if _, err := panel.New(cfg); err == nil {
			t.Errorf("without %s: built", name)
		}
	}
	if _, err := panel.New(full); err != nil {
		t.Fatal(err)
	}
}

// A guard not made by NewGuard has no token, and accepts none: a request
// without the header never matches an empty token.
func TestAGuardWithoutATokenAcceptsNone(t *testing.T) {
	t.Parallel()
	var g panel.Guard
	if g.Matches("") || g.Matches("x") {
		t.Fatal("a guard without a token accepts a request")
	}
}

// The rule set names every class a rule can govern with the effects it
// may have, as the engine accepts them: the form offers no effect the
// server would refuse for the class, and says which class takes a subject
// of all only.
func TestRuleSetOffersEveryClassWithItsEffects(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{Hash: "h"}, false)
	_, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/rules", "", nil)
	for _, want := range []string{
		`{"class":"read","effects":["allow","deny"],"whole":false,"local_only":false}`,
		`{"class":"control","effects":["allow","ask","deny"],"whole":false,"local_only":false}`,
		`{"class":"configure:automation","effects":["ask","deny"],"whole":false,"local_only":true}`,
		`{"class":"system:backup","effects":["ask","deny"],"whole":true,"local_only":true}`,
		`{"class":"system:restart","effects":["ask","deny"],"whole":true,"local_only":true}`,
	} {
		if !strings.Contains(string(data), want) {
			t.Errorf("the rule set lacks %s: %s", want, data)
		}
	}
}

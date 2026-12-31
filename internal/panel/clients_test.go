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

	"github.com/SukramJ/ha-airlock/internal/panel"
	"github.com/SukramJ/ha-airlock/internal/rulestore"
)

// fakeClients holds the grants and the requests it was given, and
// remembers each decision and revocation it was asked for.
type fakeClients struct {
	approved []panel.Client
	waiting  []panel.WaitingClient
	done     []string
	err      error
}

// oneClient is one approved client with one grant.
func oneClient() *fakeClients {
	return &fakeClients{approved: []panel.Client{{ID: "c", Name: "Client", Profile: "local", Grant: "g1"}}}
}

func (f *fakeClients) Approved() []panel.Client { return f.approved }

func (f *fakeClients) Waiting() []panel.WaitingClient { return f.waiting }

func (f *fakeClients) Decide(_ context.Context, code string, approve bool, profile, userID string) error {
	verdict := "deny"
	if approve {
		verdict = "approve " + profile
	}
	f.done = append(f.done, verdict+" "+code+" by "+userID)
	return f.err
}

func (f *fakeClients) Revoke(_ context.Context, grant, userID string) error {
	f.done = append(f.done, "revoke "+grant+" by "+userID)
	return f.err
}

func (f *fixture) post(t *testing.T, path, body string) (status int, data string) {
	t.Helper()
	status, _, raw := f.do(t, f.admin(), http.MethodPost, path, "application/json", strings.NewReader(body))
	return status, string(raw)
}

// Every grant is listed, two of one client as two entries, with the
// grant's id and times; the views that decide for a client still offer
// each client and profile once.
func TestEveryGrantIsListedAndEachClientOfferedOnce(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	at := time.Date(2026, 11, 30, 10, 0, 0, 0, time.FixedZone("x", 3600))
	f.clients.approved = []panel.Client{
		{ID: "c", Name: "Client", Profile: "local", Grant: "g2", Created: at, LastUsed: at.Add(time.Hour)},
		{ID: "c", Name: "Client", Profile: "local", Grant: "g1", Created: at.Add(-time.Hour), LastUsed: at},
	}

	status, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/clients", "", nil)

	var got struct {
		Clients []struct {
			ID, Grant, Created, LastUsed string
		} `json:"clients"`
	}
	if err := json.Unmarshal(data, &got); err != nil || status != http.StatusOK {
		t.Fatalf("status %d: %s", status, data)
	}
	if len(got.Clients) != 2 || got.Clients[0].Grant != "g2" || got.Clients[1].Grant != "g1" {
		t.Fatalf("listed %s", data)
	}
	if !strings.Contains(string(data), `"created":"2026-11-30T09:00:00Z","last_used":"2026-11-30T10:00:00Z"`) {
		t.Fatalf("times not in UTC: %s", data)
	}
	// The in-force view decides for the one client and profile.
	if status, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/in-force?client=c", "", nil); status != http.StatusOK {
		t.Fatalf("in-force over two grants of one profile: status %d: %s", status, data)
	}
}

// A waiting request is listed with the code its browser shows, the hosts
// to compare, the loopback warning and its age, never with the id the
// browser holds as its secret.
func TestWaitingClientIsListedWithItsCodeAndHosts(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	created := time.Now().Add(-75 * time.Second)
	f.clients.waiting = []panel.WaitingClient{
		{Code: "ABCD-EFGH", ClientID: "https://client.example/meta.json", Name: "Test <Client>", RedirectURI: "http://127.0.0.1:33418/cb", Created: created},
		{Code: "JKLM-NPQR", ClientID: "https://other.example/m", Name: "Other", RedirectURI: "https://other.example/cb", Created: created},
	}

	status, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/clients/waiting", "", nil)

	var got struct {
		Waiting []struct {
			Code         string `json:"code"`
			ClientID     string `json:"client_id"`
			Name         string `json:"name"`
			ClientHost   string `json:"client_host"`
			RedirectHost string `json:"redirect_host"`
			Loopback     bool   `json:"loopback"`
			Waiting      int64  `json:"waiting_seconds"`
		} `json:"waiting"`
		Profiles []string `json:"profiles"`
	}
	if err := json.Unmarshal(data, &got); err != nil || status != http.StatusOK || len(got.Waiting) != 2 {
		t.Fatalf("status %d: %s", status, data)
	}
	w := got.Waiting[0]
	if w.Code != "ABCD-EFGH" || w.ClientID != "https://client.example/meta.json" || w.Name != "Test <Client>" ||
		w.ClientHost != "client.example" || w.RedirectHost != "127.0.0.1:33418" || !w.Loopback || w.Waiting < 74 || w.Waiting > 90 {
		t.Fatalf("listed %+v", w)
	}
	if got.Waiting[1].Loopback || got.Waiting[1].RedirectHost != "other.example" {
		t.Fatalf("listed %+v", got.Waiting[1])
	}
	if strings.Join(got.Profiles, ",") != "local,remote" {
		t.Fatalf("profiles %v", got.Profiles)
	}

	f.clients.waiting = nil
	if _, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/clients/waiting", "", nil); !strings.HasPrefix(string(data), `{"waiting":[]`) {
		t.Fatalf("an empty list is not an array: %s", data)
	}
}

// The warning that the answer goes to the client's own computer follows the
// host, whatever the scheme.
func TestAWaitingClientsLoopbackAddressIsKnownByItsHost(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	want := map[string]bool{
		"http://127.0.0.1:1/cb": true, "http://localhost/cb": true, "http://[::1]:1/cb": true,
		"https://localhost/cb": true, "https://LOCALHOST./cb": true, "https://app.localhost/cb": true, "https://127.9.9.9/cb": true,
		"https://[::ffff:127.0.0.1]/cb": true, "https://0.0.0.0/cb": true, "https://[::1]:8443/cb": true,
		"https://app.example/cb": false, "https://localhost.example/cb": false, "https://192.0.2.1/cb": false,
	}
	for uri := range want {
		f.clients.waiting = append(f.clients.waiting, panel.WaitingClient{Code: uri, ClientID: "https://client.example/m", Name: "X", RedirectURI: uri, Created: time.Now()})
	}
	_, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/clients/waiting", "", nil)
	var got struct {
		Waiting []struct {
			Code     string `json:"code"`
			Loopback bool   `json:"loopback"`
		} `json:"waiting"`
	}
	if err := json.Unmarshal(data, &got); err != nil || len(got.Waiting) != len(want) {
		t.Fatalf("%v: %s", err, data)
	}
	for _, w := range got.Waiting {
		if w.Loopback != want[w.Code] {
			t.Errorf("%s: loopback %t, want %t", w.Code, w.Loopback, want[w.Code])
		}
	}
}

// A decision on a client is recorded for the administrator the guard
// names, with the profile an approval grants; a request that no longer
// waits answers 404, a failure to record 500.
func TestWaitingClientIsDecidedForTheAdministrator(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	for body, want := range map[string]string{
		`{"code":"ABCD-EFGH","approve":true,"profile":"remote"}`: "approve remote ABCD-EFGH by admin-id",
		`{"code":"ABCD-EFGH","approve":false}`:                   "deny ABCD-EFGH by admin-id",
		`{"code":"ABCD-EFGH","approve":false,"profile":""}`:      "deny ABCD-EFGH by admin-id",
	} {
		if status, data := f.post(t, "/api/v1/clients/decide", body); status != http.StatusOK || f.clients.done[len(f.clients.done)-1] != want {
			t.Fatalf("%s: status %d, done %v: %s", body, status, f.clients.done, data)
		}
	}
	for _, c := range []struct {
		err  error
		want int
	}{
		{panel.ErrNotWaiting, http.StatusNotFound},
		{errors.New("oauth: record decision: disk full"), http.StatusInternalServerError},
	} {
		f.clients.err = c.err
		if status, data := f.post(t, "/api/v1/clients/decide", `{"code":"ABCD-EFGH","approve":true,"profile":"local"}`); status != c.want ||
			strings.Contains(data, "disk full") {
			t.Errorf("%v: status %d, want %d: %s", c.err, status, c.want, data)
		}
	}
	if log := f.log.String(); !strings.Contains(log, `msg="decision on a waiting client" user=admin-id`) || strings.Contains(log, "ABCD-EFGH") {
		t.Errorf("a failed decision leaves no line, or names the code:\n%s", log)
	}
}

// A request that does not name the code and the decision, approves
// without a known profile, or carries anything else, decides nothing.
func TestAClientDecisionMustNameTheCodeTheVerdictAndAProfile(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	for _, body := range []string{
		`{"code":"ABCD-EFGH"}`, `{"approve":false}`, `{"code":"","approve":false}`,
		`{"code":"ABCD-EFGH","approve":true}`, `{"code":"ABCD-EFGH","approve":true,"profile":"admin"}`,
		`{"code":"ABCD-EFGH","approve":"yes","profile":"local"}`, `{"code":"ABCD-EFGH","approve":false,"by":"x"}`,
		`{"code":"ABCD-EFGH","approve":false}{}`, `[]`,
	} {
		if status, data := f.post(t, "/api/v1/clients/decide", body); status != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400: %s", body, status, data)
		}
	}
	if len(f.clients.done) != 0 {
		t.Fatalf("decided %v", f.clients.done)
	}
}

// A grant is revoked for the administrator the guard names; an unknown
// one answers 404, one that ended but was not saved 500, and a request
// that does not name exactly a grant revokes nothing.
func TestGrantIsRevokedForTheAdministrator(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	if status, data := f.post(t, "/api/v1/clients/revoke", `{"grant":"g1"}`); status != http.StatusOK ||
		strings.TrimSpace(data) != `{"grant":"g1","revoked":true}` || strings.Join(f.clients.done, ";") != "revoke g1 by admin-id" {
		t.Fatalf("status %d, done %v: %s", status, f.clients.done, data)
	}
	for _, body := range []string{`{}`, `{"grant":""}`, `{"grant":"g1","by":"x"}`, `{"grant":1}`, `{"grant":"g1"}{}`} {
		if status, data := f.post(t, "/api/v1/clients/revoke", body); status != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400: %s", body, status, data)
		}
	}
	for _, c := range []struct {
		err  error
		want int
	}{
		{panel.ErrNotApproved, http.StatusNotFound},
		{errors.New("oauth: save: disk full"), http.StatusInternalServerError},
	} {
		f.clients.err = c.err
		if status, data := f.post(t, "/api/v1/clients/revoke", `{"grant":"g9"}`); status != c.want || strings.Contains(data, "disk full") {
			t.Errorf("%v: status %d, want %d: %s", c.err, status, c.want, data)
		}
	}
	if len(f.clients.done) != 3 {
		t.Fatalf("a malformed request reached the store: %v", f.clients.done)
	}
	if !strings.Contains(f.log.String(), `msg=revoke grant=g9 user=admin-id`) {
		t.Errorf("a failed revoke leaves no line:\n%s", f.log)
	}
}

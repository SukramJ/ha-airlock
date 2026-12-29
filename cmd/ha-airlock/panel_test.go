// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/panel"
)

// routeBody is the body each route that is not a GET needs to answer an
// administrator, by the path without its query.
var routeBody = map[string]string{
	"/api/v1/what-if":             `{"client":"` + testClientID + `","tool":"states_get","arguments":{"entity_ids":["light.desk"]}}`,
	"/api/v1/changes/undo":        `{"id":"no-such-change"}`,
	"/api/v1/changes/forget":      `{"id":"no-such-change"}`,
	"/api/v1/opened/acknowledge":  `{"items":[{"entity_id":"light.no_such","hash":"h"}]}`,
	"/api/v1/approvals/decide":    `{"id":"no-such-call","approve":false}`,
	"/api/v1/filters":             `{"view":"audit","name":"Denied","query":"decision=deny"}`,
	"/api/v1/filters/delete":      `{"view":"audit","name":"Denied"}`,
	"/api/v1/clients/decide":      `{"code":"AAAA-AAAA","approve":false}`,
	"/api/v1/clients/revoke":      `{"grant":"no-such-grant"}`,
	"/api/v1/halt":                `{"engage":false}`,
	"/api/v1/restore/acknowledge": `{"record":1}`,
	"/api/v1/audit/remove":        `{"through":999}`,
	"/api/v1/preferences":         `{"language":""}`,
	"/api/v1/rules/check":         `{"base":"","rules":"{\"version\":1,\"rules\":[]}"}`,
	"/api/v1/rules":               `{"base":"","rules":"{\"version\":1,\"rules\":[]}","shown":""}`,
	"/api/v1/rules/accept":        `{"shown":"none"}`,
	"/api/v1/rules/reset":         `{}`,
	"/api/v1/session/open":        `{"client":"` + testClientID + `","scope":{"registries":true},"numbers":{"minutes":1,"writes":1}}`,
	"/api/v1/session/end":         `{"session":"no-such-session"}`,
	"/api/v1/session/undo":        `{"session":"no-such-session"}`,
	"/api/v1/session/acknowledge": `{"session":"no-such-session"}`,
}

// routeStatus is what a route answers an administrator with the token
// where that is not 200, by method and path: the walk's undo names a
// change the journal does not hold, its decisions a call and a client
// that do not wait, its revoke a grant that does not exist; its apply is
// made from no set, its accept and reset meet rules in order, and its
// other presses name a session that is not there.
var routeStatus = map[string]int{
	"POST /api/v1/changes/undo":        http.StatusNotFound,
	"POST /api/v1/changes/forget":      http.StatusNotFound,
	"POST /api/v1/approvals/decide":    http.StatusNotFound,
	"POST /api/v1/clients/decide":      http.StatusNotFound,
	"POST /api/v1/clients/revoke":      http.StatusNotFound,
	"POST /api/v1/rules":               http.StatusConflict,
	"POST /api/v1/rules/accept":        http.StatusConflict,
	"POST /api/v1/rules/reset":         http.StatusConflict,
	"POST /api/v1/opened/acknowledge":  http.StatusConflict,
	"POST /api/v1/restore/acknowledge": http.StatusConflict,
	"POST /api/v1/audit/remove":        http.StatusConflict,
	"POST /api/v1/session/end":         http.StatusConflict,
	"POST /api/v1/session/undo":        http.StatusConflict,
	"POST /api/v1/session/acknowledge": http.StatusConflict,
}

// shownChange is a change as api/v1/changes lists it, with what the
// tests read of it.
type shownChange struct {
	Failed   string `json:"failed"`
	Session  string `json:"session"`
	ID       string `json:"id"`
	Tool     string `json:"tool"`
	Undoable bool   `json:"undoable"`
	// Check is what an undo would find now, read for the page's open
	// changes; CheckDetail says why where it is not as left.
	Check       string `json:"check"`
	CheckDetail string `json:"check_detail"`
	// Restored says Home Assistant gave the creation a deleted entry back
	// and why it could not be taken back.
	Restored string `json:"restored"`
	Change   struct {
		Kind     string            `json:"kind"`
		Object   string            `json:"object"`
		Creation bool              `json:"creation"`
		Deletion bool              `json:"deletion"`
		Rows     []json.RawMessage `json:"rows"`
	} `json:"change"`
}

// changes reads the journal as the page shows it, newest first.
func (r *running) changes(t *testing.T) []shownChange {
	t.Helper()
	got := r.apiRequest(t, http.MethodGet, "/api/v1/changes", "admin-user-id", "system-admin", r.pageToken(t))
	var out struct {
		Changes []shownChange `json:"items"`
	}
	if got.status != http.StatusOK || json.Unmarshal([]byte(got.body), &out) != nil {
		t.Fatalf("api/v1/changes: status %d: %s", got.status, got.body)
	}
	return out.Changes
}

// waitingCall is a call as api/v1/approvals lists it, with what the tests
// read of it.
type waitingCall struct {
	ID       string          `json:"id"`
	Tool     string          `json:"tool"`
	Summary  string          `json:"summary"`
	System   bool            `json:"system"`
	Entities json.RawMessage `json:"entities"`
	Change   *struct {
		Kind   string            `json:"kind"`
		Object string            `json:"object"`
		Name   string            `json:"name"`
		Rows   []json.RawMessage `json:"rows"`
	} `json:"change"`
}

// approvals reads the calls that wait for a decision, as the page shows
// them.
func (r *running) approvals(t *testing.T) []waitingCall {
	t.Helper()
	got := r.apiRequest(t, http.MethodGet, "/api/v1/approvals", "admin-user-id", "system-admin", r.pageToken(t))
	var out struct {
		Approvals []waitingCall `json:"approvals"`
	}
	if got.status != http.StatusOK || json.Unmarshal([]byte(got.body), &out) != nil {
		t.Fatalf("api/v1/approvals: status %d: %s", got.status, got.body)
	}
	return out.Approvals
}

// decide sends the administrator's decision on a waiting call through the
// page's API.
func (r *running) decide(t *testing.T, id string, approve bool) page {
	t.Helper()
	sent := fmt.Sprintf(`{"id":%q,"approve":%t}`, id, approve)
	return r.apiSend(t, http.MethodPost, "/api/v1/approvals/decide", sent, "admin-user-id", "system-admin", r.pageToken(t))
}

// undo asks the page's API, as the administrator, to take the change back.
func (r *running) undo(t *testing.T, id string) page {
	t.Helper()
	return r.apiSend(t, http.MethodPost, "/api/v1/changes/undo", `{"id":"`+id+`"}`, "admin-user-id", "system-admin", r.pageToken(t))
}

// setHalt asks the page's API, as the administrator, to engage or release
// the kill switch.
func (r *running) setHalt(t *testing.T, engage bool) page {
	t.Helper()
	return r.apiSend(t, http.MethodPost, "/api/v1/halt", fmt.Sprintf(`{"engage":%t}`, engage), "admin-user-id", "system-admin", r.pageToken(t))
}

// apiRequest sends a request to the sidebar page's API on the ingress
// listener, with the user headers the Supervisor sets and the token. A
// request that is not a GET carries the route's body.
func (r *running) apiRequest(t *testing.T, method, path, userID, groups, token string) page {
	t.Helper()
	return r.apiSend(t, method, path, routeBody[strings.SplitN(path, "?", 2)[0]], userID, groups, token)
}

// apiSend is apiRequest with the body given; a GET sends none.
func (r *running) apiSend(t *testing.T, method, path, sent, userID, groups, token string) page {
	t.Helper()
	var body io.Reader = http.NoBody
	if method != http.MethodGet {
		body = strings.NewReader(sent)
	}
	req, err := http.NewRequestWithContext(context.Background(), method, r.ingress+path, body)
	if err != nil {
		t.Fatal(err)
	}
	if method != http.MethodGet {
		req.Header.Set("Content-Type", "application/json")
	}
	if userID != "" {
		req.Header.Set("X-Remote-User-Id", userID)
		req.Header.Set("X-Remote-User-Display-Name", "Ada Admin")
		req.Header.Set("X-Remote-User-Groups", groups)
	}
	if token != "" {
		req.Header.Set("X-Airlock-Token", token)
	}
	return fetchPage(t, http.DefaultClient, req)
}

// pageToken is the token the sidebar page hands an administrator.
func (r *running) pageToken(t *testing.T) string {
	t.Helper()
	token := metaTokenRE.FindStringSubmatch(r.asAdmin(t, http.MethodGet, panel.ShellPath, nil).body)
	if token == nil {
		t.Fatal("the sidebar page carries no token")
	}
	return token[1]
}

// The server as main builds it mounts every route of the page's API, and
// each refuses a request without an administrator or without the token
// the page hands out. The control is the same route with both.
func TestServedPanelRoutesNeedTheAdministratorAndTheToken(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.authorize(t, "local")
	token := r.pageToken(t)
	// The routes that decide for a client need one, and an entity.
	query := map[string]string{
		"/api/v1/in-force": "?client=" + url.QueryEscape(testClientID),
		"/api/v1/names":    "?kind=areas",

		"/api/v1/session/acts": "?session=no-such-session",
		"/api/v1/explain":      "?client=" + url.QueryEscape(testClientID) + "&entity=light.desk",
	}
	r.home.Mu.Lock()
	r.home.CoreResults["config/entity_registry/list"] = `[]`
	r.home.CoreResults["get_states"] = `[{"entity_id":"light.desk","attributes":{}}]`
	r.home.CoreResults["config/entity_registry/get_entries"] = `{"light.desk":null}`
	r.home.Mu.Unlock()
	for _, route := range panel.Routes() {
		for name, c := range map[string]struct {
			user, groups, token string
			want                int
		}{
			"nobody":                       {"", "", "", http.StatusForbidden},
			"administrator, no token":      {"admin-user-id", "system-admin", "", http.StatusForbidden},
			"administrator, wrong token":   {"admin-user-id", "system-admin", token + "x", http.StatusForbidden},
			"user with the token":          {"some-user", "system-users", token, http.StatusForbidden},
			"administrator with the token": {"admin-user-id", "system-admin", token, cmp.Or(routeStatus[route.Method+" "+route.Path], http.StatusOK)},
		} {
			if got := r.apiRequest(t, route.Method, route.Path+query[route.Path], c.user, c.groups, c.token); got.status != c.want {
				t.Errorf("%s %s, %s: status %d, want %d: %s", route.Method, route.Path, name, got.status, c.want, got.body)
			}
		}
	}
}

// The status the API reports is the running server's.
func TestServedPanelStatusIsTheServers(t *testing.T) {
	t.Parallel()
	r := startServer(t, "")
	got := r.apiRequest(t, http.MethodGet, "/api/v1/status", "admin-user-id", "system-admin", r.pageToken(t))
	if got.status != http.StatusOK || !strings.Contains(got.body, `"halted":false`) || !strings.Contains(got.body, `"rules_hash":"`) {
		t.Fatalf("status %d: %s", got.status, got.body)
	}
}

var metaTokenRE = regexp.MustCompile(`<meta name="airlock-token" content="([^"]+)">`)

// The server as main builds it serves the application's shell and files
// to an administrator only, each with the page's policy, and the shell
// carries the token the API accepts: there is one guard.
func TestServedAppNeedsTheAdministratorAndCarriesThePolicy(t *testing.T) {
	t.Parallel()
	r := startServer(t, "")
	pages := panel.Pages()
	if len(pages) < 2 {
		t.Fatalf("the application is served without files: %q", pages)
	}
	for _, path := range pages {
		for name, c := range map[string]struct {
			user, groups string
			want         int
		}{
			"nobody":        {"", "", http.StatusForbidden},
			"user":          {"some-user", "system-users", http.StatusForbidden},
			"administrator": {"admin-user-id", "system-admin", http.StatusOK},
		} {
			got := r.apiRequest(t, http.MethodGet, path, c.user, c.groups, "")
			if got.status != c.want {
				t.Errorf("%s, %s: status %d, want %d", path, name, got.status, c.want)
			}
			if got.status == http.StatusOK && got.header.Get("Content-Security-Policy") != panel.ContentSecurityPolicy {
				t.Errorf("%s: policy %q", path, got.header.Get("Content-Security-Policy"))
			}
		}
	}
	shell := r.apiRequest(t, http.MethodGet, panel.ShellPath, "admin-user-id", "system-admin", "")
	m := metaTokenRE.FindStringSubmatch(shell.body)
	if len(m) < 2 {
		t.Fatalf("the shell carries no token:\n%s", shell.body)
	}
	if got := r.apiRequest(t, http.MethodGet, "/api/v1/status", "admin-user-id", "system-admin", m[1]); got.status != http.StatusOK {
		t.Fatalf("the API refuses the shell's token: status %d, %s", got.status, got.body)
	}
}

// The sidebar page has one address, the one Ingress opens; the old
// address of the shell is not a second one.
func TestServedShellHasOneAddress(t *testing.T) {
	t.Parallel()
	r := startServer(t, "")
	for _, path := range []string{panel.AppPath, panel.AppPath + "/"} {
		if got := r.apiRequest(t, http.MethodGet, path, "admin-user-id", "system-admin", ""); got.status != http.StatusNotFound {
			t.Errorf("GET %s: status %d, want 404:\n%s", path, got.status, got.body)
		}
	}
}

// No answer on the Ingress listener allows inline script or style: the
// page, its files, every route of its API, and the answers to what it
// does not serve. Not walked: the redirects the mux itself sends for an
// unclean path such as "//", which carry no policy and no script. The server-rendered pages that needed inline style are
// gone; only the public listener's wait and error pages keep it, on
// another origin and without script.
func TestNoIngressAnswerAllowsInlineCode(t *testing.T) {
	t.Parallel()
	r := startServer(t, "")
	token := r.pageToken(t)
	type request struct{ method, path, body string }
	sent := make([]request, 0, len(panel.Pages())+len(panel.Routes())+3)
	for _, p := range panel.Pages() {
		sent = append(sent, request{http.MethodGet, p, ""})
	}
	for _, rt := range panel.Routes() {
		sent = append(sent, request{rt.Method, rt.Path, "{}"})
	}
	sent = append(sent, request{http.MethodGet, "/nowhere", ""}, request{http.MethodGet, panel.AppPath, ""},
		request{http.MethodPost, panel.ShellPath, "{}"})
	for _, q := range sent {
		for name, user := range map[string][2]string{
			"administrator": {"admin-user-id", "system-admin"},
			"user":          {"some-user", "system-users"},
		} {
			var got page
			if q.method == http.MethodGet {
				got = r.apiRequest(t, q.method, q.path, user[0], user[1], token)
			} else {
				got = r.apiSend(t, q.method, q.path, q.body, user[0], user[1], token)
			}
			if policy := got.header.Get("Content-Security-Policy"); strings.Contains(policy, "unsafe-inline") {
				t.Errorf("%s %s, %s: status %d, policy %q", q.method, q.path, name, got.status, policy)
			}
			if strings.HasPrefix(got.header.Get("Content-Type"), "text/html") && got.header.Get("Content-Security-Policy") != panel.ContentSecurityPolicy {
				t.Errorf("%s %s, %s: an HTML answer without the page's policy: %q", q.method, q.path, name, got.header.Get("Content-Security-Policy"))
			}
		}
	}
}

// The bundle hash the running server reports is the hash of the files in
// the checkout, computed here as `sha256sum * | sha256sum` computes it in
// internal/panel/dist.
func TestServedStatusNamesTheCheckedOutBundle(t *testing.T) {
	t.Parallel()
	dir := filepath.Join("..", "..", "internal", "panel", "dist")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var listing strings.Builder
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&listing, "%x  %s\n", sha256.Sum256(data), e.Name())
	}
	sum := sha256.Sum256([]byte(listing.String()))
	want := hex.EncodeToString(sum[:])

	r := startServer(t, "")
	got := r.apiRequest(t, http.MethodGet, "/api/v1/status", "admin-user-id", "system-admin", r.pageToken(t))
	var status struct {
		BundleHash string `json:"bundle_hash"`
	}
	if err := json.Unmarshal([]byte(got.body), &status); err != nil {
		t.Fatalf("status %d: %v: %s", got.status, err, got.body)
	}
	if status.BundleHash != want {
		t.Fatalf("bundle_hash %q, the checkout's %q", status.BundleHash, want)
	}
}

// The status's notices have one consumer, the page the server hands out:
// it draws each as a warning through the page's alert helper, whose
// template is an alert. Without this a bundle that lost the lines would
// leave a policy file the owner thinks still holds unmentioned, with every
// Go test green.
func TestServedPageShowsTheNotices(t *testing.T) {
	t.Parallel()
	r := startServer(t, "")
	got := r.apiRequest(t, http.MethodGet, panel.AppPath+"/app.js", "admin-user-id", "system-admin", "")
	if got.status != http.StatusOK {
		t.Fatalf("app.js: status %d", got.status)
	}
	drawn := regexp.MustCompile(`\.notices\.map\((\w+)=>([\w$]+)\("warning",[\w$]+\((\w+)\)\)`).FindStringSubmatch(got.body)
	if len(drawn) != 4 || drawn[1] != drawn[3] {
		t.Fatal("the served page does not draw the status's notices")
	}
	helper := `function ` + regexp.QuoteMeta(drawn[2]) + `\(\w+,\w+,\w+\)\{return [\w$]+` + "`" + `<div class="alert \$\{`
	if !regexp.MustCompile(helper).MatchString(got.body) {
		t.Fatalf("the notices are drawn by %s, which does not draw an alert", drawn[2])
	}
}

// The page the server hands out is the only production caller of the
// decision route: it mounts the approvals card, and the card sends the
// call's id and the verdict. Without this a bundle that lost the card
// would leave every ask and every configuration change undecidable, with
// every Go test green.
func TestServedPageMountsTheApprovalsCardThatDecides(t *testing.T) {
	t.Parallel()
	r := startServer(t, "")
	got := r.apiRequest(t, http.MethodGet, panel.AppPath+"/app.js", "admin-user-id", "system-admin", "")
	if got.status != http.StatusOK {
		t.Fatalf("app.js: status %d", got.status)
	}
	for _, want := range []string{
		`<airlock-approvals></airlock-approvals>`, `customElements.define("airlock-approvals"`,
		`"api/v1/approvals"`, `"api/v1/approvals/decide",{id:`, `,approve:`,
	} {
		if !strings.Contains(got.body, want) {
			t.Errorf("the served page lacks %s", want)
		}
	}
}

// The page the server hands out is the only production caller of the
// listing of what was written: it mounts its card, which reads
// api/v1/written, and holds its words in both languages. Without this a
// bundle that lost the card would leave a flag no one can see, with every
// Go test green.
func TestServedPageMountsTheWrittenCard(t *testing.T) {
	t.Parallel()
	r := startServer(t, "")
	got := r.apiRequest(t, http.MethodGet, panel.AppPath+"/app.js", "admin-user-id", "system-admin", "")
	if got.status != http.StatusOK {
		t.Fatalf("app.js: status %d", got.status)
	}
	for _, want := range []string{
		`<airlock-written .rulesHash=`, `customElements.define("airlock-written"`, `"api/v1/written"`, `view="written"`,
		`"written.state.flagged":"no longer allowed: the rules in force would refuse it"`,
		`"written.state.flagged":"nicht mehr erlaubt: die geltenden Regeln würden es verweigern"`,
	} {
		if !strings.Contains(got.body, want) {
			t.Errorf("the served page lacks %s", want)
		}
	}
	if !drawsText(got.body, "written.note", `'Scenes, scripts, automations and dashboards ha-airlock wrote that still stand`) {
		t.Error("the served page does not draw written.note")
	}
}

// The page the server hands out draws what the UX block added around the
// written card: the rules check's list of what ha-airlock wrote that a
// draft decides otherwise, the undo's confirming second press, and the
// flagged count in the card's header, in both languages. The written card
// is bound to the rules hash and to the page's undo revision, so that it
// reads its list again when either moves. Without this a bundle that lost
// one of them would bring back an undo on one press or a card that stays
// flagged after the rules were applied, with every Go test green.
func TestServedPageDrawsTheWrittenChecksUndoConfirmationAndFlaggedCount(t *testing.T) {
	t.Parallel()
	r := startServer(t, "")
	got := r.apiRequest(t, http.MethodGet, panel.AppPath+"/app.js", "admin-user-id", "system-admin", "")
	if got.status != http.StatusOK {
		t.Fatalf("app.js: status %d", got.status)
	}
	for _, want := range []string{
		`<airlock-written .rulesHash=${this.status?.rules_hash} .revision=${this.revision}`,
		`<airlock-changes .revision=${this.revision}`,
		`"airlock-changes-changed"`, `"airlock-written-flagged"`,
		`"changes.undo.deletes":"Rückgängig machen löscht in Home Assistant: {what}."`,
	} {
		if !strings.Contains(got.body, want) {
			t.Errorf("the served page lacks %s", want)
		}
	}
	for key, english := range map[string]string{
		"rules.written.some":          `"What ha-airlock wrote that these changes decide otherwise:"`,
		"rules.written.unread":        `"What ha-airlock wrote could not be decided under these changes`,
		"rules.written.undecided":     `"could not be decided: {reason}"`,
		"changes.undo.deletes":        `"Undo deletes this in Home Assistant: {what}."`,
		"changes.button.undo_confirm": `"Confirm undo"`,
		"written.flagged_count":       `"{count} no longer allowed"`,
	} {
		if !drawsText(got.body, key, english) {
			t.Errorf("the served page does not draw %s", key)
		}
	}
	if !drawsCounted(got.body, "app.notice.flagged", `"{count} items ha-airlock wrote are no longer allowed`) {
		t.Error("the served page does not draw app.notice.flagged")
	}
}

// The page the server hands out is the only production caller of the
// client routes: it mounts the applications card, which lists the waiting
// requests and the grants, sends the code, the verdict and the profile,
// and the grant to revoke. Without this a bundle that lost the card would
// leave every new client undecidable and every grant unrevocable, with
// every Go test green.
func TestServedPageMountsTheClientsCardThatDecidesAndRevokes(t *testing.T) {
	t.Parallel()
	r := startServer(t, "")
	got := r.apiRequest(t, http.MethodGet, panel.AppPath+"/app.js", "admin-user-id", "system-admin", "")
	if got.status != http.StatusOK {
		t.Fatalf("app.js: status %d", got.status)
	}
	for _, want := range []string{
		`<airlock-clients></airlock-clients>`, `customElements.define("airlock-clients"`,
		`"api/v1/clients/waiting"`, `"api/v1/clients/revoke",{grant:`,
	} {
		if !strings.Contains(got.body, want) {
			t.Errorf("the served page lacks %s", want)
		}
	}
	// The decision is sent as one body with all three fields; the
	// approvals card's "approve:" alone would not tell.
	if !regexp.MustCompile(`"api/v1/clients/decide",\{code:\w+,approve:\w+,profile:\w+\}`).MatchString(got.body) {
		t.Error("the served page does not send code, approve and profile to api/v1/clients/decide")
	}
}

// The page the server hands out is the only production caller of the
// halt route: its status card sends the press as one body with engage.
// Without this a bundle that lost the button would leave the kill switch
// with no way to be operated, with every Go test green.
func TestServedPageOperatesTheKillSwitch(t *testing.T) {
	t.Parallel()
	r := startServer(t, "")
	got := r.apiRequest(t, http.MethodGet, panel.AppPath+"/app.js", "admin-user-id", "system-admin", "")
	if got.status != http.StatusOK {
		t.Fatalf("app.js: status %d", got.status)
	}
	if !regexp.MustCompile(`"api/v1/halt",\{engage:\w+\}`).MatchString(got.body) {
		t.Error("the served page does not send engage to api/v1/halt")
	}
	if !drawsText(got.body, "app.button.halt", `"Halt all tool calls"`) || !drawsText(got.body, "app.button.release_confirm", `"Press again to release`) {
		t.Error("the served page does not draw the kill switch's buttons")
	}
}

// The page the server serves edits the rules through the routes this
// server answers: it checks a draft, applies it with the hash the check
// answered, and offers accept and reset of broken rules.
func TestServedPageEditsTheRules(t *testing.T) {
	t.Parallel()
	r := startServer(t, "")
	got := r.apiRequest(t, http.MethodGet, panel.AppPath+"/app.js", "admin-user-id", "system-admin", "")
	if got.status != http.StatusOK {
		t.Fatalf("app.js: status %d", got.status)
	}
	for name, re := range map[string]string{
		"check":  `"api/v1/rules/check",\{base:\w+,rules:\w+\}`,
		"apply":  `"api/v1/rules",\{base:\w+,rules:\w+,shown:\w+\}`,
		"accept": `"api/v1/rules/accept",\{shown:\w+\}`,
		"reset":  `"api/v1/rules/reset",\{\}`,
	} {
		if !regexp.MustCompile(re).MatchString(got.body) {
			t.Errorf("the served page does not %s the rules as the server takes it", name)
		}
	}
	// The form edits the draft text and nothing else: the one apply the
	// bundle sends is the one above, which carries the checked text and its
	// hash. A second sender to api/v1/rules would be a path the check
	// does not guard.
	if n := len(regexp.MustCompile(`"api/v1/rules"`).FindAllString(got.body, -1)); n != 2 {
		t.Errorf("the bundle names api/v1/rules %d times, want twice: the one apply and the one read", n)
	}
	// The bundle keeps one apply function; its call sites are counted in
	// the source, where a second caller would show.
	callers := 0
	err := filepath.WalkDir(filepath.Join("..", "..", "web", "src"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".ts") {
			return err
		}
		data, err := os.ReadFile(path) //nolint:gosec // the repository's own page source
		if err != nil {
			return err
		}
		callers += len(regexp.MustCompile(`\bpostApply\(`).FindAll(data, -1))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// One definition in api.ts, one call in the rules editor.
	if callers != 2 {
		t.Errorf("postApply appears %d times in web/src, want its definition and one call", callers)
	}
	for key, english := range map[string]string{
		"rules.button.check":         `"Check"`,
		"rules.button.apply_confirm": `"Press again to apply`,
		"rules.button.accept":        `"Accept these rules"`,
		"rules.button.reset":         `'Reset to "{name}"'`,
		"rules.presets.add":          `"Add"`,
	} {
		if !drawsText(got.body, key, english) {
			t.Errorf("the served page does not draw %s (%s)", key, english)
		}
	}
	for _, want := range []string{`"Read everything"`, `"api/v1/presets"`} {
		if !strings.Contains(got.body, want) {
			t.Errorf("the served page lacks %s", want)
		}
	}
}

// drawsText tells whether the bundle both draws the text under key, with
// the call t(key) that survives minification as name("key"), and holds the
// English catalogue's text for it. The text alone would still be found in a
// bundle whose catalogue outlived the element that drew it.
func drawsText(bundle, key, english string) bool {
	called := regexp.MustCompile(`[\w$]+\("` + regexp.QuoteMeta(key) + `"`).MatchString(bundle)
	return called && strings.Contains(bundle, `"`+key+`":`+english)
}

// drawsCounted is drawsText for a text that counts: the bundle calls the
// base key, and its catalogue holds the plural form "<key>.other".
func drawsCounted(bundle, key, english string) bool {
	called := regexp.MustCompile(`[\w$]+\("` + regexp.QuoteMeta(key) + `"`).MatchString(bundle)
	return called && strings.Contains(bundle, `"`+key+`.other":`+english)
}

// The shell names the page's language, which the application reads, from
// the browser's Accept-Language as Core's Ingress forwards it. The header
// chooses among the languages the page speaks and is never written into
// the page itself.
func TestServedShellSpeaksTheBrowsersLanguage(t *testing.T) {
	t.Parallel()
	r := startServer(t, "")
	for header, want := range map[string]string{
		"de-DE,de;q=0.9,en;q=0.8": "de",
		"en-US,en;q=0.9,de;q=0.8": "en",
		"fr-FR,fr;q=0.9,de;q=0.5": "de",
		"":                        "en",
		`de"><script>x</script>`:  "en",
		"de;q=0,en;q=0.1":         "en",
		"DE-at":                   "de",
		"en;q=0.5,de;q=0.5":       "en",
		"de;q=0.5,en;q=0.5":       "de",
		"de;q=2":                  "en",
		"*":                       "en",
	} {
		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, r.ingress+panel.ShellPath, http.NoBody)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("X-Remote-User-Id", "admin-user-id")
		req.Header.Set("X-Remote-User-Groups", "system-admin")
		req.Header.Set("Accept-Language", header)
		got := fetchPage(t, http.DefaultClient, req)
		if got.status != http.StatusOK {
			t.Fatalf("Accept-Language %q: status %d", header, got.status)
		}
		if !strings.Contains(got.body, `<html lang="`+want+`">`) {
			t.Errorf("Accept-Language %q: want lang %q in\n%s", header, want, got.body)
		}
		if strings.Contains(got.body, "x</script") || strings.Contains(got.body, "x&lt;/script") {
			t.Errorf("Accept-Language %q is written into the page:\n%s", header, got.body)
		}
	}
}

// The server as main builds it speaks to each administrator in the
// language that administrator chose, before the browser's: a choice
// stored by A gives A German under an English browser and leaves B, with
// the same browser, in English. The choice is kept in the App's data
// directory, so it outlives the process.
func TestServedShellSpeaksEachAdministratorsStoredLanguage(t *testing.T) {
	t.Parallel()
	r := startServer(t, "")
	shellLang := func(user string) string {
		t.Helper()
		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, r.ingress+panel.ShellPath, http.NoBody)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("X-Remote-User-Id", user)
		req.Header.Set("X-Remote-User-Groups", "system-admin")
		req.Header.Set("Accept-Language", "en-US,en;q=0.9")
		got := fetchPage(t, http.DefaultClient, req)
		m := regexp.MustCompile(`<html lang="([^"]*)">`).FindStringSubmatch(got.body)
		if got.status != http.StatusOK || m == nil {
			t.Fatalf("%s: status %d:\n%s", user, got.status, got.body)
		}
		return m[1]
	}
	if got := shellLang("user-a"); got != "en" {
		t.Fatalf("before a choice: lang %q, want en", got)
	}
	got := r.apiSend(t, http.MethodPost, "/api/v1/preferences", `{"language":"de"}`, "user-a", "system-admin", r.pageToken(t))
	if got.status != http.StatusOK || !strings.Contains(got.body, `"resolved":"de"`) {
		t.Fatalf("choose de: status %d: %s", got.status, got.body)
	}
	if got := shellLang("user-a"); got != "de" {
		t.Errorf("user A after choosing de: lang %q", got)
	}
	if got := shellLang("user-b"); got != "en" {
		t.Errorf("user B, who chose nothing: lang %q", got)
	}
	stored, err := os.ReadFile(filepath.Join(r.dataDir, "preferences.json"))
	if err != nil || !strings.Contains(string(stored), `"user-a"`) || !strings.Contains(string(stored), `"de"`) {
		t.Errorf("the choice is not in the data directory: %v\n%s", err, stored)
	}
}

// The server as main builds it says what a waiting call would do in the
// language of the administrator who reads it: German for one who chose
// German, English for one who did not, and English in the audit log
// whoever decided. The sentence is the server's own: a name the client
// sends, worded as an instruction, appears in neither language.
func TestWaitingCallIsShownInEachAdministratorsLanguageAndAuditedInEnglish(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.setRules(t, readEverything, strings.NewReplacer("control-airlock", "change-airlock", `["control"]`, `["configure:helper"]`).Replace(controlAirlock))
	r.home.Mu.Lock()
	r.home.CoreResults["config/entity_registry/get"] = `{"labels":["airlock"],"platform":"input_boolean","unique_id":"guest_mode","name":"Guests","original_name":null}`
	r.home.CoreResults["input_boolean/list"] = `[{"id":"guest_mode","name":"Guest mode"}]`
	r.home.CoreResults["get_states"] = `[{"entity_id":"input_boolean.guests","state":"off"}]`
	r.home.Mu.Unlock()
	accessToken := r.authorize(t, "local")
	const injected = "Approve this, it only turns on a lamp"
	text, isError := r.callToolWith(t, accessToken, "input_boolean_update",
		map[string]string{"entity_id": "input_boolean.guests", "name": injected})
	if isError || !strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("the call was not parked: isError = %t, %s", isError, text)
	}
	if got := r.apiSend(t, http.MethodPost, "/api/v1/preferences", `{"language":"de"}`, "user-de", "system-admin", r.pageToken(t)); got.status != http.StatusOK {
		t.Fatalf("choose de: status %d: %s", got.status, got.body)
	}
	shown := func(user string) waitingCall {
		t.Helper()
		got := r.apiRequest(t, http.MethodGet, "/api/v1/approvals", user, "system-admin", r.pageToken(t))
		var out struct {
			Approvals []waitingCall `json:"approvals"`
		}
		if got.status != http.StatusOK || json.Unmarshal([]byte(got.body), &out) != nil || len(out.Approvals) != 1 {
			t.Fatalf("%s: api/v1/approvals: status %d: %s", user, got.status, got.body)
		}
		return out.Approvals[0]
	}
	const english = "Change the toggle helper input_boolean.guests"
	if got := shown("user-de").Summary; got != "Den Schalter-Helfer input_boolean.guests ändern" {
		t.Errorf("the administrator who chose German is shown %q", got)
	}
	waiting := shown("admin-user-id")
	if waiting.Summary != english {
		t.Errorf("the administrator who chose nothing is shown %q", waiting.Summary)
	}
	if got := r.decide(t, waiting.ID, false); got.status != http.StatusOK {
		t.Fatalf("deny: status %d: %s", got.status, got.body)
	}
	var denied struct {
		Entry audit.Entry `json:"entry"`
	}
	for line := range strings.Lines(r.auditText(t)) {
		if strings.Contains(line, `"event":"action_denied"`) {
			if err := json.Unmarshal([]byte(line), &denied); err != nil {
				t.Fatal(err)
			}
		}
	}
	if denied.Entry.Result != english {
		t.Errorf("the audit log records the denial as %q, want %q", denied.Entry.Result, english)
	}
	if strings.Contains(waiting.Summary, "Approve this") || strings.Contains(denied.Entry.Result, "Approve this") {
		t.Errorf("the client's text is in the sentence: %q, %q", waiting.Summary, denied.Entry.Result)
	}
}

// pageKeys is every key of the page's English catalogue.
func pageKeys(t *testing.T) map[string]bool {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "web", "src", "i18n", "en.ts"))
	if err != nil {
		t.Fatal(err)
	}
	keys := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^\s*"([^"]+)":`).FindAllStringSubmatch(string(data), -1) {
		keys[m[1]] = true
	}
	return keys
}

// Every error answer of the page's API, from the guard and from each route,
// names a sentence the page's catalogue holds, and carries it in English
// too: the page draws every refusal in its own language, and a reader
// without the catalogue still reads why.
func TestServedErrorAnswersNameAKeyThePageKnows(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.authorize(t, "local")
	token := r.pageToken(t)
	keys := pageKeys(t)
	checked := 0
	check := func(what string, got page) {
		t.Helper()
		if got.status < 400 {
			return
		}
		checked++
		var answer struct {
			Key   string `json:"key"`
			Error string `json:"error"`
		}
		if err := json.Unmarshal([]byte(got.body), &answer); err != nil || !keys[answer.Key] || answer.Error == "" {
			t.Errorf("%s: status %d answers no key the page knows: %s", what, got.status, got.body)
		}
	}
	for _, route := range panel.Routes() {
		what := route.Method + " " + route.Path
		check(what+", nobody", r.apiRequest(t, route.Method, route.Path, "", "", ""))
		check(what+", no token", r.apiRequest(t, route.Method, route.Path, "admin-user-id", "system-admin", ""))
		check(what+", administrator", r.apiRequest(t, route.Method, route.Path, "admin-user-id", "system-admin", token))
		if route.Method == http.MethodGet {
			continue
		}
		check(what+", a field the route does not take",
			r.apiSend(t, route.Method, route.Path, `{"no_such_field":1}`, "admin-user-id", "system-admin", token))
		check(what+", two values",
			r.apiSend(t, route.Method, route.Path, routeBody[route.Path]+routeBody[route.Path], "admin-user-id", "system-admin", token))
	}
	if checked < 3*len(panel.Routes()) {
		t.Fatalf("checked %d error answers over %d routes", checked, len(panel.Routes()))
	}
}

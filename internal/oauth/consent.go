// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package oauth

import (
	"context"
	"errors"
	"html/template"
	"log/slog"
	"net/http"

	"github.com/SukramJ/ha-airlock/internal/approval"
	"github.com/SukramJ/ha-airlock/internal/panel"
	"github.com/SukramJ/ha-airlock/internal/rules"
	"github.com/SukramJ/ha-airlock/internal/rulestore"
)

// Consent is the form page in Home Assistant's sidebar on which an
// administrator operates the kill switch and edits the rules. Clients and
// tool calls are decided on the new page.
//
// It trusts the user headers through its guard, and so must be served only
// to the Supervisor: the listener it is mounted on accepts no other peer.
type Consent struct {
	store  *Store
	halt   KillSwitch
	action Actions
	rules  Rules
	// notices are what the owner must know about the App's files, such as
	// a file an earlier version read and this one does not.
	notices []string
	// guard checks the administrator and holds the token the forms carry,
	// the same one the page's API checks.
	guard  *panel.Guard
	logger *slog.Logger
}

// KillSwitch is the switch the page shows and operates.
type KillSwitch interface {
	Engaged() bool
	Set(ctx context.Context, engage bool, by string) error
}

// Actions are the tool calls that wait for an administrator's decision.
// This page only counts them; they are shown and decided on the new page.
type Actions interface {
	Pending() []approval.Request
}

// Rules is the owner's rule set as the page shows and edits it (ADR 0007,
// "Where the rules live"). The page is the only place it is changed.
type Rules interface {
	View() rulestore.View
	Apply(ctx context.Context, base string, text []byte, by rulestore.Administrator) error
	Accept(ctx context.Context, shown string, by rulestore.Administrator) error
	Reset(ctx context.Context, by rulestore.Administrator) error
}

// NewConsent returns the consent page over a store, the kill switch, the
// waiting actions, the owner's rules, and the guard every request to the
// page passes.
func NewConsent(
	store *Store, killSwitch KillSwitch, actions Actions, ruleSet Rules,
	guard *panel.Guard, notices []string, logger *slog.Logger,
) (*Consent, error) {
	if ruleSet == nil {
		return nil, errors.New("consent page: no rule set to show")
	}
	if guard == nil {
		return nil, errors.New("consent page: no guard")
	}
	if actions == nil {
		return nil, errors.New("consent page: no waiting actions")
	}
	return &Consent{store: store, halt: killSwitch, action: actions, rules: ruleSet, notices: notices, guard: guard, logger: logger}, nil
}

// Register adds the consent page to mux. The paths are relative to the
// address Ingress gives the App.
func (c *Consent) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", c.page)
	mux.HandleFunc("POST /halt", c.setHalt)
	mux.HandleFunc("POST /rules", c.applyRules)
	mux.HandleFunc("POST /rules/accept", c.acceptRules)
	mux.HandleFunc("POST /rules/reset", c.resetRules)
}

func (c *Consent) page(w http.ResponseWriter, r *http.Request) {
	if _, ok := c.guard.Administrator(r); !ok {
		http.Error(w, "Only a Home Assistant administrator can manage ha-airlock.", http.StatusForbidden)
		return
	}
	c.render(w, r, "")
}

func (c *Consent) render(w http.ResponseWriter, r *http.Request, message string) {
	view := struct {
		CSRF, Message string
		Halted        bool
		Rules         rulestore.View
		// Waiting is the number of tool calls waiting for a decision,
		// Clients the number of client requests.
		Waiting, Clients int
		Notices          []string
	}{
		CSRF: c.guard.Token(), Message: message, Halted: c.halt.Engaged(), Rules: c.rules.View(), Notices: c.notices,
		Waiting: len(c.action.Pending()), Clients: len(c.store.PendingRequests()),
	}
	c.write(w, r, consentPage, view)
}

// write sends one of the pages. Nothing on them comes from anywhere but
// this server: no script, no image, no frame.
func (c *Consent) write(w http.ResponseWriter, r *http.Request, page *template.Template, view any) { // any: each page has its own view struct
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'")
	h.Set("Content-Type", "text/html; charset=utf-8")
	if err := page.Execute(w, view); err != nil {
		c.logger.WarnContext(r.Context(), "page could not be written", slog.Any("error", err))
	}
}

// checked reports whether a POST comes from an administrator and from the
// consent page itself. A refused form is logged with its reason: the
// answer is a plain error the administrator may not read, and without the
// line a press that did nothing leaves no trace. The line names the path
// and the user, never a form value.
func (c *Consent) checked(w http.ResponseWriter, r *http.Request) (userID string, ok bool) {
	return c.checkedWithin(w, r, 4<<10)
}

// checkedWithin is checked for a form of up to limit bytes.
func (c *Consent) checkedWithin(w http.ResponseWriter, r *http.Request, limit int64) (userID string, ok bool) {
	userID, ok = c.guard.Administrator(r)
	if !ok {
		c.refused(r, "not administrator", r.Header.Get(panel.HeaderUserID))
		http.Error(w, "Only a Home Assistant administrator can manage ha-airlock.", http.StatusForbidden)
		return "", false
	}
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	if err := r.ParseForm(); err != nil {
		c.refused(r, "unreadable form", userID)
		http.Error(w, "The form could not be read.", http.StatusBadRequest)
		return "", false
	}
	if !c.guard.Matches(r.PostForm.Get("csrf")) {
		// The token is made once per process: a page drawn before a
		// restart sends one that no longer matches. A missing or forged
		// token is refused the same way.
		c.refused(r, "csrf mismatch", userID)
		http.Error(w, "The form is out of date. Open ha-airlock again.", http.StatusForbidden)
		return "", false
	}
	return userID, true
}

// refused logs a form the page turned away.
func (c *Consent) refused(r *http.Request, reason, userID string) {
	c.logger.WarnContext(r.Context(), "form refused",
		slog.String("reason", reason), slog.String("path", r.URL.Path), slog.String("user", userID))
}

func (c *Consent) setHalt(w http.ResponseWriter, r *http.Request) {
	userID, ok := c.checked(w, r)
	if !ok {
		return
	}
	engage := r.PostForm.Get("action") == "engage"
	if err := c.halt.Set(r.Context(), engage, userID); err != nil {
		c.logger.ErrorContext(r.Context(), "kill switch", slog.Any("error", err))
		c.render(w, r, "The kill switch reported a problem: "+err.Error())
		return
	}
	if engage {
		c.render(w, r, "Halted. No tool runs until you release the kill switch.")
		return
	}
	c.render(w, r, "Released. Tools run again.")
}

// rulesForm bounds the form that carries a rule set: the store's own bound,
// with room for the form's encoding.
const rulesForm = 1 << 20

func (c *Consent) applyRules(w http.ResponseWriter, r *http.Request) {
	userID, ok := c.checkedWithin(w, r, rulesForm)
	if !ok {
		return
	}
	err := c.rules.Apply(r.Context(), r.PostForm.Get("base"), []byte(r.PostForm.Get("rules")), rulestore.Administrator(userID))
	c.renderRules(w, r, err, "Applied. The new rules are recorded in the audit log.")
}

func (c *Consent) acceptRules(w http.ResponseWriter, r *http.Request) {
	userID, ok := c.checked(w, r)
	if !ok {
		return
	}
	err := c.rules.Accept(r.Context(), r.PostForm.Get("shown"), rulestore.Administrator(userID))
	c.renderRules(w, r, err, "Accepted. The stored rules are in force again, and your acceptance is recorded.")
}

func (c *Consent) resetRules(w http.ResponseWriter, r *http.Request) {
	userID, ok := c.checked(w, r)
	if !ok {
		return
	}
	err := c.rules.Reset(r.Context(), rulestore.Administrator(userID))
	c.renderRules(w, r, err, "Reset. The only rule is \"Read everything\", and the reset is recorded.")
}

// renderRules draws the page after a change to the rules, with what came
// of it.
func (c *Consent) renderRules(w http.ResponseWriter, r *http.Request, err error, done string) {
	switch {
	case err == nil:
		c.render(w, r, done)
	case errors.Is(err, rulestore.ErrStale):
		c.render(w, r, "Nothing changed: the rules are not the ones this page showed any more. Look at them again.")
	case errors.Is(err, rulestore.ErrInOrder):
		c.render(w, r, "Nothing changed: the stored rules are in order.")
	case errors.Is(err, rules.ErrInvalid), errors.Is(err, rulestore.ErrBroken):
		c.render(w, r, "Nothing changed: "+err.Error())
	default:
		c.logger.ErrorContext(r.Context(), "rules", slog.Any("error", err))
		c.render(w, r, "The rules reported a problem: "+err.Error())
	}
}

var consentPage = template.Must(template.New("consent").Parse(`<!doctype html><html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1"><title>ha-airlock</title>
<style>` + colours + `body{font-family:system-ui,sans-serif;max-width:46rem;margin:2rem auto;padding:0 1rem;line-height:1.5}
section{border:1px solid var(--line);border-radius:.5rem;padding:1rem;margin:1rem 0}.code{font-size:1.6rem;letter-spacing:.15em;font-weight:600}
.msg{background:var(--note);padding:.6rem 1rem;border-radius:.5rem}button{font-size:1rem;padding:.4rem .9rem;margin-right:.5rem}
dt{font-weight:600}dd{margin:0 0 .4rem 0}table{border-collapse:collapse;width:100%;margin:.5rem 0}
th,td{border:1px solid var(--line);padding:.25rem .5rem;text-align:left;vertical-align:top;overflow-wrap:anywhere}
tr.changed td{background:var(--note)}textarea,pre{width:100%;font-family:monospace;overflow-wrap:anywhere;white-space:pre-wrap}</style></head><body>
<h1>ha-airlock</h1>
<p><a href="./">Reload</a> · <a href="app">New page (preview)</a>: actions and applications waiting for approval, approved applications, rules in force, what if, audit log, configuration changes</p>
{{if .Message}}<p class="msg">{{.Message}}</p>{{end}}
{{range .Notices}}<p class="warn">{{.}}</p>{{end}}
<section><h2>Kill switch</h2>
{{if .Halted}}<p class="warn"><strong>ha-airlock is halted.</strong> Every tool call is refused.</p>
<form method="post" action="halt"><input type="hidden" name="csrf" value="{{.CSRF}}"><button name="action" value="release">Release</button></form>
{{else}}<p>Tools run for approved applications, as the rules allow.</p>
<form method="post" action="halt"><input type="hidden" name="csrf" value="{{.CSRF}}"><button name="action" value="engage">Halt all tool calls</button></form>{{end}}
</section>
<section><h2>Rules</h2>
{{with .Rules}}{{if .Broken}}<p class="warn"><strong>Every tool call is refused.</strong> {{.Broken}}</p>
{{if .Acceptable}}<p>Below are the stored rules as they would be in force. Accept them only if you know who changed them, and why.</p>
<pre>{{.Text}}</pre>
<form method="post" action="rules/accept"><input type="hidden" name="csrf" value="{{$.CSRF}}"><input type="hidden" name="shown" value="{{.Hash}}"><button>Accept these rules</button></form>
{{else if .Text}}<p>The stored file cannot be used, so it cannot be accepted. It reads:</p>
<pre>{{.Text}}</pre>{{end}}
<form method="post" action="rules/reset"><input type="hidden" name="csrf" value="{{$.CSRF}}"><button>Reset to "Read everything"</button></form>
{{else}}<p>{{.Rules}} rules are in force. Every tool call is decided by them, with the strictest effect that matches; a call no rule matches is refused, and a list leaves out what no rule allows. A configuration change always waits for approval.</p>
<form method="post" action="rules"><input type="hidden" name="csrf" value="{{$.CSRF}}"><input type="hidden" name="base" value="{{.Hash}}">
<textarea name="rules" rows="20" spellcheck="false">{{.Text}}</textarea>
<p><button>Apply</button></p></form>
<p><small>Hash of the rules in force: <code>{{.Hash}}</code>. Every change is recorded in the audit log with the hash after it; a file changed outside this page refuses every call at the next start.</small></p>{{end}}{{end}}
</section>
<h2>Actions waiting for your approval</h2>
{{if .Waiting}}<p class="warn"><strong>{{.Waiting}} waiting.</strong> <a href="app">Open the new page</a> to see and decide them.</p>{{else}}<p>No action is waiting.</p>{{end}}
<h2>Applications</h2>
{{if .Clients}}<p class="warn"><strong>{{.Clients}} waiting.</strong> <a href="app">Open the new page</a> to see and decide them.</p>{{else}}<p>No application is waiting.</p>{{end}}
<p><a href="app">The new page</a> lists the approved applications, where their access is revoked.</p>
</body></html>`))

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package oauth

import (
	"errors"
	"html/template"
	"log/slog"
	"net/http"

	"github.com/SukramJ/ha-airlock/internal/approval"
	"github.com/SukramJ/ha-airlock/internal/panel"
	"github.com/SukramJ/ha-airlock/internal/rulestore"
)

// Consent is the server-rendered page in Home Assistant's sidebar. It
// changes nothing: it shows whether the kill switch is engaged, whether
// the rules are in order, what waits, and the notices about the App's
// files, and links to the new page, where all of it is operated.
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
	// guard checks the administrator.
	guard  *panel.Guard
	logger *slog.Logger
}

// KillSwitch is the switch the page shows. It is operated on the new
// page.
type KillSwitch interface {
	Engaged() bool
}

// Actions are the tool calls that wait for an administrator's decision.
// This page only counts them; they are shown and decided on the new page.
type Actions interface {
	Pending() []approval.Request
}

// Rules is the owner's rule set as this page shows it. It is changed on
// the new page only (internal/panel).
type Rules interface {
	View() rulestore.View
}

// NewConsent returns the consent page over a store, the kill switch, the
// waiting actions, the owner's rules, and the guard every request to the
// page passes.
func NewConsent(
	store *Store, killSwitch KillSwitch, actions Actions, ruleSet Rules,
	guard *panel.Guard, notices []string, logger *slog.Logger,
) (*Consent, error) {
	if killSwitch == nil {
		return nil, errors.New("consent page: no kill switch to show")
	}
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
}

func (c *Consent) page(w http.ResponseWriter, r *http.Request) {
	if _, ok := c.guard.Administrator(r); !ok {
		http.Error(w, "Only a Home Assistant administrator can manage ha-airlock.", http.StatusForbidden)
		return
	}
	view := struct {
		Halted bool
		Rules  rulestore.View
		// Waiting is the number of tool calls waiting for a decision,
		// Clients the number of client requests.
		Waiting, Clients int
		Notices          []string
	}{
		Halted: c.halt.Engaged(), Rules: c.rules.View(), Notices: c.notices,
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

var consentPage = template.Must(template.New("consent").Parse(`<!doctype html><html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1"><title>ha-airlock</title>
<style>` + colours + `body{font-family:system-ui,sans-serif;max-width:46rem;margin:2rem auto;padding:0 1rem;line-height:1.5}
section{border:1px solid var(--line);border-radius:.5rem;padding:1rem;margin:1rem 0}.code{font-size:1.6rem;letter-spacing:.15em;font-weight:600}
.msg{background:var(--note);padding:.6rem 1rem;border-radius:.5rem}button{font-size:1rem;padding:.4rem .9rem;margin-right:.5rem}
dt{font-weight:600}dd{margin:0 0 .4rem 0}table{border-collapse:collapse;width:100%;margin:.5rem 0}
th,td{border:1px solid var(--line);padding:.25rem .5rem;text-align:left;vertical-align:top;overflow-wrap:anywhere}
tr.changed td{background:var(--note)}textarea,pre{width:100%;font-family:monospace;overflow-wrap:anywhere;white-space:pre-wrap}</style></head><body>
<h1>ha-airlock</h1>
<p><a href="./">Reload</a> · <a href="app">New page (preview)</a>: kill switch, actions and applications waiting for approval, approved applications, the rules and their draft, rules in force, what if, audit log, configuration changes</p>
{{range .Notices}}<p class="warn">{{.}}</p>{{end}}
<section><h2>Kill switch</h2>
{{if .Halted}}<p class="warn"><strong>ha-airlock is halted.</strong> Every tool call is refused. <a href="app">Open the new page</a> to release it.</p>
{{else}}<p>Tools run for approved applications, as the rules allow. <a href="app">The new page</a> halts every tool call.</p>{{end}}
</section>
<section><h2>Rules</h2>
{{with .Rules}}{{if .Broken}}<p class="warn"><strong>Every tool call is refused.</strong> {{.Broken}} <a href="app">Open the new page</a> to accept the stored rules or reset them.</p>
{{else}}<p>{{.Rules}} rules are in force. Every tool call is decided by them, with the strictest effect that matches; a call no rule matches is refused, and a list leaves out what no rule allows. A configuration change always waits for approval. <a href="app">The new page</a> shows them and changes them.</p>
<p><small>Hash of the rules in force: <code>{{.Hash}}</code>.</small></p>{{end}}{{end}}
</section>
<h2>Actions waiting for your approval</h2>
{{if .Waiting}}<p class="warn"><strong>{{.Waiting}} waiting.</strong> <a href="app">Open the new page</a> to see and decide them.</p>{{else}}<p>No action is waiting.</p>{{end}}
<h2>Applications</h2>
{{if .Clients}}<p class="warn"><strong>{{.Clients}} waiting.</strong> <a href="app">Open the new page</a> to see and decide them.</p>{{else}}<p>No application is waiting.</p>{{end}}
<p><a href="app">The new page</a> lists the approved applications, where their access is revoked.</p>
</body></html>`))

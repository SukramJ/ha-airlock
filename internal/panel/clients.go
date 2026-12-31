// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

var (
	// ErrNotWaiting reports a client request that does not wait for a
	// decision: it never did, it expired, or it was decided already.
	ErrNotWaiting = errors.New("panel: no such client request waits")
	// ErrNotApproved reports a grant that does not exist, or no longer.
	ErrNotApproved = errors.New("panel: no such grant")
)

// Clients are the MCP clients: those approved, one entry per grant, and
// those that wait for an administrator's decision, with the way to decide
// one and to end a grant. A decision takes effect only once it is in the
// audit log, with the administrator named. A revocation takes effect even
// when its record cannot be written: a failure to record must not keep a
// grant alive.
type Clients interface {
	Approved() []Client
	Waiting() []WaitingClient
	// Decide records the decision on the request that shows code; profile
	// is the profile an approval grants. An unknown code is ErrNotWaiting.
	Decide(ctx context.Context, code string, approve bool, profile, userID string) error
	// Revoke ends the grant at once: its tokens stop working. An unknown
	// grant is ErrNotApproved.
	Revoke(ctx context.Context, grant, userID string) error
}

// shownClients gives the clients' names as the page shows them: a client
// chooses its own, and no view needs it as it was sent.
type shownClients struct{ Clients }

func (s shownClients) Approved() []Client {
	out := slices.Clone(s.Clients.Approved())
	for i := range out {
		out[i].Name = legible(out[i].Name)
	}
	return out
}

// Client is an approved MCP client as the page shows it: one grant, the
// client id the rules select on, the name it gave itself, and the profile
// the grant was approved with. Name is the client's own text and
// untrusted. Unopened, set by the page's list only, says that no rule in
// force opens anything to a grant of another profile than local, so that
// every call it makes is refused (ADR 0023, decision 7).
type Client struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Profile  string    `json:"profile"`
	Grant    string    `json:"grant"`
	Created  time.Time `json:"created"`
	LastUsed time.Time `json:"last_used"`
	Unopened bool      `json:"unopened,omitempty"`
}

// WaitingClient is a client's authorization request that waits for an
// administrator. Code is the code the client's browser shows, for the
// administrator to compare; the request's own id, which the browser holds
// as a secret, is never given out. Name and both addresses are the
// client's own and untrusted.
type WaitingClient struct {
	Code        string
	ClientID    string
	Name        string
	RedirectURI string
	Created     time.Time
}

// profiles are the profiles an approval can grant, in the order the page
// offers them.
var profiles = []string{rules.ProfileLocal, rules.ProfileRemote}

// clientsOf lists the approved clients the views decide for, one entry
// per id and profile, ordered by id; the grant's own fields are left out.
func (a *API) clientsOf() []Client {
	var out []Client
	for _, c := range a.clients.Approved() {
		if !slices.ContainsFunc(out, func(o Client) bool { return o.ID == c.ID && o.Profile == c.Profile }) {
			out = append(out, Client{ID: c.ID, Name: c.Name, Profile: c.Profile})
		}
	}
	slices.SortFunc(out, func(x, y Client) int { return cmp.Or(cmp.Compare(x.ID, y.ID), cmp.Compare(x.Profile, y.Profile)) })
	return out
}

// clientList lists every grant, newest first, as the implementation gives
// them: two grants of one client are two entries, each revoked on its own.
// A grant of another profile than local that no rule in force opens
// anything to is marked; under a broken rule set, which refuses every
// call and is shown as such, none is.
func (a *API) clientList(w http.ResponseWriter, _ *http.Request, _ string) {
	out := a.clients.Approved()
	set, _, err := a.rules.InForce()
	for i := range out {
		out[i].Created, out[i].LastUsed = out[i].Created.UTC(), out[i].LastUsed.UTC()
		caller := rules.Caller{Profile: out[i].Profile, Client: out[i].ID}
		out[i].Unopened = err == nil && caller.Profile != rules.ProfileLocal && !rules.Opens(set, caller)
	}
	if out == nil {
		out = []Client{}
	}
	writeJSON(w, struct {
		Clients []Client `json:"clients"`
	}{out})
}

// waitingRequest is a waiting client request as the page shows it. The
// hosts are the parts of the addresses an administrator can compare;
// Loopback warns that the answer goes to the computer the client runs
// on, where any program can claim to be it.
type waitingRequest struct {
	Code         string    `json:"code"`
	ClientID     string    `json:"client_id"`
	Name         string    `json:"name"`
	ClientHost   string    `json:"client_host"`
	RedirectHost string    `json:"redirect_host"`
	Loopback     bool      `json:"loopback"`
	Created      time.Time `json:"created"`
	// Waiting is how long the request has waited, in whole seconds, by the
	// server's clock.
	Waiting int64 `json:"waiting_seconds"`
}

// waitingClients lists the client requests that wait for a decision,
// oldest first, with the profiles an approval can grant.
func (a *API) waitingClients(w http.ResponseWriter, _ *http.Request, _ string) {
	waiting := a.clients.Waiting()
	now := time.Now()
	out := make([]waitingRequest, 0, len(waiting))
	for i := range waiting {
		c := &waiting[i]
		out = append(out, waitingRequest{
			Code: c.Code, ClientID: legible(c.ClientID), Name: legible(c.Name), ClientHost: legible(hostOf(c.ClientID)),
			RedirectHost: legible(hostOf(c.RedirectURI)), Loopback: isLoopback(c.RedirectURI),
			Created: c.Created.UTC(), Waiting: int64(now.Sub(c.Created) / time.Second),
		})
	}
	writeJSON(w, struct {
		Waiting  []waitingRequest `json:"waiting"`
		Profiles []string         `json:"profiles"`
	}{out, profiles})
}

// hostOf returns the host of an address for display, or the whole value
// when it has none.
func hostOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return raw
	}
	return u.Host
}

// isLoopback reports whether an address leads back to the computer the
// browser runs on, whatever its scheme: localhost, a name below it, an
// address of the loopback range, or the unspecified one, which a browser
// connects to itself with.
func isLoopback(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	addr, err := netip.ParseAddr(host)
	addr = addr.Unmap()
	return err == nil && (addr.IsLoopback() || addr.IsUnspecified())
}

// decideClient records the decision of the administrator the guard names
// on a waiting client request. Approve must be given, and an approval
// names a profile: a request that does not say what it grants grants
// nothing. A request that does not wait answers 404.
func (a *API) decideClient(w http.ResponseWriter, r *http.Request, userID string) {
	var asked struct {
		Code    string `json:"code"`
		Approve *bool  `json:"approve"`
		Profile string `json:"profile"`
	}
	if !readBody(w, r, &asked) {
		return
	}
	if asked.Code == "" || asked.Approve == nil {
		writeError(w, http.StatusBadRequest, KeyClientDecisionUnnamed)
		return
	}
	if *asked.Approve && !slices.Contains(profiles, asked.Profile) {
		writeError(w, http.StatusBadRequest, KeyClientProfile)
		return
	}
	err := a.clients.Decide(r.Context(), asked.Code, *asked.Approve, asked.Profile, userID)
	switch {
	case err == nil:
		writeJSON(w, struct {
			Approved bool `json:"approved"`
		}{*asked.Approve})
		return
	case errors.Is(err, ErrNotWaiting):
		writeError(w, http.StatusNotFound, KeyClientRequestGone)
	default:
		writeError(w, http.StatusInternalServerError, KeyDecisionUnrecorded)
	}
	// The code is not logged: it is what the waiting browser shows.
	a.logger.WarnContext(r.Context(), "decision on a waiting client", slog.String("user", userID), slog.Any("error", err))
}

// revoke ends a grant for the administrator the guard names. A grant that
// does not exist answers 404. A grant that ended but could not be recorded
// or saved answers 500: its tokens no longer work. Only where neither the
// record nor the file could be written would it return with a restart
// (internal/oauth, Open). Revoking again cannot help: the grant is no longer
// known to the store.
func (a *API) revoke(w http.ResponseWriter, r *http.Request, userID string) {
	var asked struct {
		Grant string `json:"grant"`
	}
	if !readBody(w, r, &asked) {
		return
	}
	if asked.Grant == "" {
		writeError(w, http.StatusBadRequest, KeyGrantUnnamed)
		return
	}
	err := a.clients.Revoke(r.Context(), asked.Grant, userID)
	switch {
	case err == nil:
		writeJSON(w, struct {
			Grant   string `json:"grant"`
			Revoked bool   `json:"revoked"`
		}{asked.Grant, true})
		return
	case errors.Is(err, ErrNotApproved):
		writeError(w, http.StatusNotFound, KeyGrantGone)
	default:
		writeError(w, http.StatusInternalServerError, KeyRevokeUnsaved)
	}
	a.logger.WarnContext(r.Context(), "revoke",
		slog.String("grant", asked.Grant), slog.String("user", userID), slog.Any("error", err))
}

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/changes"
	"github.com/SukramJ/ha-airlock/internal/resolve"
	"github.com/SukramJ/ha-airlock/internal/rules"
	"github.com/SukramJ/ha-airlock/internal/worksession"
)

// Sessions is the work session as an administrator opens, ends and reviews
// it (ADR 0057). The page is the only place that does: no tool reaches these
// methods, and a repository guard keeps it so.
type Sessions interface {
	Open(ctx context.Context, req *worksession.Request, by string) (string, error)
	End(ctx context.Context, session, by string) error
	EndAny(ctx context.Context, reason worksession.Reason) error
	Current(ctx context.Context) *worksession.Session
	Pending(ctx context.Context) *worksession.Review
	Acknowledge(ctx context.Context, session, by string) error
}

// undoAllFor is how long an "undo all" goes on to the next change. What is
// left then stays on the list, and another press goes on with it.
const undoAllFor = 2 * time.Minute

// sessionClient is a client a session can be opened for.
type sessionClient struct {
	ID   string `json:"id"`
	Name string `json:"name,omitempty"`
}

// openSession is the open session as the page shows it. The seconds are by
// the server's clock, so that the browser's need not agree.
type openSession struct {
	ID         string              `json:"id"`
	Client     string              `json:"client"`
	ClientName string              `json:"client_name,omitempty"`
	Scope      worksession.Scope   `json:"scope"`
	Numbers    worksession.Numbers `json:"numbers"`
	// Used holds the refused writes as well.
	Used   worksession.Used `json:"used"`
	Opened time.Time        `json:"opened"`
	Until  time.Time        `json:"until"`
	// Left is how long the session lasts at most, IdleLeft how long without
	// another covered call.
	Left     int64 `json:"left_seconds"`
	IdleLeft int64 `json:"idle_left_seconds"`
}

// endedSession is a session that waits for its review.
type endedSession struct {
	ID         string             `json:"id"`
	Client     string             `json:"client"`
	ClientName string             `json:"client_name,omitempty"`
	Scope      worksession.Scope  `json:"scope"`
	Reason     worksession.Reason `json:"reason"`
	Opened     time.Time          `json:"opened"`
	Ended      time.Time          `json:"ended"`
	// Used is absent after a restart: it was in memory only.
	Used *worksession.Used `json:"used,omitempty"`
}

// session shows the open session or the one that waits for its review, and
// what a new one can be opened with. What a session changed is in the list
// of changes, which the facet session selects.
func (a *API) session(w http.ResponseWriter, r *http.Request, _ string) {
	names := map[string]string{}
	local := []sessionClient{}
	for _, c := range a.clientsOf() {
		names[c.ID] = c.Name
		if c.Profile == rules.ProfileLocal {
			local = append(local, sessionClient{c.ID, c.Name})
		}
	}
	var out struct {
		Open     *openSession        `json:"open,omitempty"`
		Review   *endedSession       `json:"review,omitempty"`
		Clients  []sessionClient     `json:"clients"`
		Defaults worksession.Numbers `json:"defaults"`
		Maxima   worksession.Numbers `json:"maxima"`
	}
	out.Clients, out.Defaults, out.Maxima = local, worksession.Defaults(), worksession.Maxima()
	if s := a.sessions.Current(r.Context()); s != nil {
		left := time.Until(s.Until)
		out.Open = &openSession{
			ID: s.ID, Client: s.Client, ClientName: names[s.Client], Scope: s.Scope,
			Numbers: s.Numbers, Used: s.Used, Opened: s.Opened.UTC(), Until: s.Until.UTC(),
			Left: seconds(left), IdleLeft: seconds(min(left, time.Until(s.IdleUntil))),
		}
	}
	if s := a.sessions.Pending(r.Context()); s != nil {
		out.Review = &endedSession{
			ID: s.ID, Client: s.Client, ClientName: names[s.Client], Scope: s.Scope,
			Reason: s.Reason, Opened: s.Opened.UTC(), Ended: s.Ended.UTC(), Used: s.Used,
		}
	}
	writeJSON(w, out)
}

// seconds is d in whole seconds, zero for one that has passed.
func seconds(d time.Duration) int64 { return int64(max(d, 0) / time.Second) }

// barred says what keeps a session of the client from being opened, or one
// opened a moment ago from standing: the reason it would have ended for. hash
// is the rule set the session is opened under, empty where none was read yet.
func (a *API) barred(client, hash string) (worksession.Reason, bool) {
	_, now, err := a.rules.InForce()
	switch {
	case a.halt.Engaged():
		return worksession.ReasonKillSwitch, true
	case err != nil || (hash != "" && now != hash):
		return worksession.ReasonRules, true
	case !slices.ContainsFunc(a.clients.Approved(), func(c Client) bool { return c.ID == client && c.Profile == rules.ProfileLocal }):
		return worksession.ReasonRevoked, true
	}
	return "", false
}

// sessionApps lists the Apps an administrator can name for a session: every
// one but ha-airlock's own, which no rule opens.
func (a *API) sessionApps(w http.ResponseWriter, r *http.Request, _ string) {
	ctx, cancel := context.WithTimeout(r.Context(), readTimeout)
	defer cancel()
	apps, err := resolve.Apps(ctx, a.core, a.app)
	if err != nil {
		a.unreadable(w, r, err)
		return
	}
	out := struct {
		Apps []sessionApp `json:"apps"`
	}{Apps: make([]sessionApp, 0, len(apps))}
	for _, app := range apps {
		out.Apps = append(out.Apps, sessionApp{app.ID, legible(app.Name)})
	}
	writeJSON(w, out)
}

// sessionApp is an App a session can cover the start and stop of.
type sessionApp struct {
	Slug string `json:"slug"`
	Name string `json:"name,omitempty"`
}

// sessionAct is a call of a session that no undo takes back.
type sessionAct struct {
	Seq       uint64          `json:"seq"`
	Time      time.Time       `json:"time"`
	Tool      string          `json:"tool"`
	Arguments json.RawMessage `json:"arguments,omitempty"`
	// Shown are the arguments as the text the page shows.
	Shown  string `json:"arguments_shown,omitempty"`
	Result string `json:"result"`
}

// sessionActs lists, newest first, what the session did that is no change of
// configuration: the journal does not hold it and no undo takes it back, so
// the audit log is where it is read from. The record of the opening is the
// oldest that names a session and ends the reading.
func (a *API) sessionActs(w http.ResponseWriter, r *http.Request, _ string) {
	id := r.URL.Query().Get("session")
	if id == "" {
		writeError(w, http.StatusBadRequest, KeySessionUnnamed)
		return
	}
	out := struct {
		Acts []sessionAct `json:"acts"`
	}{Acts: []sessionAct{}}
	for before, done := uint64(0), false; !done; {
		page, err := a.audit.Read(r.Context(), before, pageMax, audit.Filter{Session: id})
		if err != nil {
			a.logger.ErrorContext(r.Context(), "audit log could not be read", slog.Any("error", err))
			writeError(w, http.StatusInternalServerError, KeyAuditUnread)
			return
		}
		for i := range page.Records {
			rec := &page.Records[i]
			done = done || rec.Event == worksession.EventOpened
			other, paired := page.Pairs[rec.Seq]
			// A call is listed once, by its outcome; one still under way has
			// none, and is listed by its announcement.
			if rec.Tool == "" || !a.actsAlone(rec.Tool) || rec.Phase == audit.PhaseIntent && paired {
				continue
			}
			act := sessionAct{Seq: rec.Seq, Time: rec.Time.UTC(), Tool: legible(rec.Tool), Arguments: rec.Arguments, Result: legible(rec.Result)}
			if len(act.Arguments) == 0 {
				act.Arguments = other.Arguments
			}
			act.Shown = string(readable(act.Arguments))
			out.Acts = append(out.Acts, act)
		}
		done = done || page.Next == 0 || before != 0 && page.Next >= before
		before = page.Next
	}
	writeJSON(w, out)
}

// actsAlone says whether the tool does something that is no change of
// configuration. A tool this build does not have counts as one that does:
// the review shows too much rather than too little.
func (a *API) actsAlone(name string) bool {
	for i := range a.tools {
		if a.tools[i].Name == name {
			return a.tools[i].Tier != catalog.R2
		}
	}
	return true
}

// openWorkSession opens a session for the administrator the guard names. A
// field the page does not offer is refused with the request.
func (a *API) openWorkSession(w http.ResponseWriter, r *http.Request, userID string) {
	var asked struct {
		Client  string              `json:"client"`
		Scope   worksession.Scope   `json:"scope"`
		Numbers worksession.Numbers `json:"numbers"`
	}
	if !readBody(w, r, &asked) {
		return
	}
	if reason, stop := a.barred(asked.Client, ""); stop {
		refuseSession(w, reason)
		return
	}
	_, hash, err := a.rules.InForce()
	if err != nil {
		writeError(w, http.StatusConflict, KeyRulesNotInForce)
		return
	}
	// A number without the tick that uses it would stand on record as if it
	// allowed something.
	if !asked.Scope.Acting {
		asked.Numbers.Automations = 0
	}
	if !asked.Scope.Existing {
		asked.Numbers.Existing = 0
	}
	id, err := a.sessions.Open(r.Context(), &worksession.Request{
		Client: asked.Client, Profile: rules.ProfileLocal, RulesHash: hash,
		Scope: asked.Scope, Numbers: asked.Numbers,
	}, userID)
	switch {
	case err == nil:
	case errors.Is(err, worksession.ErrInvalid):
		writeErrorWith(w, http.StatusBadRequest, KeySessionInvalid, nil, beyond(err, worksession.ErrInvalid))
		return
	case errors.Is(err, worksession.ErrOpen):
		writeError(w, http.StatusConflict, KeySessionOpen)
		return
	case errors.Is(err, worksession.ErrUnreviewed):
		writeError(w, http.StatusConflict, KeySessionUnreviewed)
		return
	default:
		a.logger.ErrorContext(r.Context(), "open a work session", slog.String("user", userID), slog.Any("error", err))
		writeError(w, http.StatusInternalServerError, KeySessionUnrecorded)
		return
	}
	// What bars a session ends an open one, after it has taken effect. One
	// that came between the look above and the opening found none to end, so
	// it is looked for once more now that there is one.
	if reason, stop := a.barred(asked.Client, hash); stop {
		if err := a.sessions.EndAny(r.Context(), reason); err != nil {
			a.logger.ErrorContext(r.Context(), "the end of the work session is not recorded", slog.Any("error", err))
		}
		refuseSession(w, reason)
		return
	}
	writeJSON(w, struct {
		Session string `json:"session"`
	}{id})
}

// refuseSession answers a session that was barred.
func refuseSession(w http.ResponseWriter, reason worksession.Reason) {
	switch reason {
	case worksession.ReasonKillSwitch:
		writeError(w, http.StatusConflict, KeySessionHalted)
	case worksession.ReasonRules:
		writeError(w, http.StatusConflict, KeySessionRules)
	default:
		writeError(w, http.StatusConflict, KeySessionClient)
	}
}

// namedSession reads a request that names one session and nothing else.
func namedSession(w http.ResponseWriter, r *http.Request) (string, bool) {
	var asked struct {
		Session string `json:"session"`
	}
	if !readBody(w, r, &asked) {
		return "", false
	}
	if asked.Session == "" {
		writeError(w, http.StatusBadRequest, KeySessionUnnamed)
		return "", false
	}
	return asked.Session, true
}

// endSession ends the open session for the administrator the guard names. It
// names the session the page showed, so that a press meant for one never
// ends another.
func (a *API) endSession(w http.ResponseWriter, r *http.Request, userID string) {
	id, ok := namedSession(w, r)
	if !ok {
		return
	}
	switch err := a.sessions.End(r.Context(), id, userID); {
	case err == nil:
		writeJSON(w, struct {
			Ended string `json:"ended"`
		}{id})
	case errors.Is(err, worksession.ErrUnknown):
		writeError(w, http.StatusConflict, KeySessionGone)
	default:
		a.logger.ErrorContext(r.Context(), "end the work session", slog.String("user", userID), slog.Any("error", err))
		writeError(w, http.StatusInternalServerError, KeySessionEndUnrecorded)
	}
}

// acknowledgeSession records that the administrator has reviewed the ended
// session, which opens the way for the next one.
func (a *API) acknowledgeSession(w http.ResponseWriter, r *http.Request, userID string) {
	id, ok := namedSession(w, r)
	if !ok {
		return
	}
	switch err := a.sessions.Acknowledge(r.Context(), id, userID); {
	case err == nil:
		writeJSON(w, struct {
			Acknowledged string `json:"acknowledged"`
		}{id})
	case errors.Is(err, worksession.ErrUnknown):
		writeError(w, http.StatusConflict, KeySessionNotPending)
	default:
		a.logger.ErrorContext(r.Context(), "acknowledge a work session", slog.String("user", userID), slog.Any("error", err))
		writeError(w, http.StatusInternalServerError, KeySessionReviewUnrecorded)
	}
}

// goneAgain are the changes, newest first in made, of an object that was
// created and deleted again, from the one to the other. Undoing them would
// bring the object back only to delete it, and one that was renamed comes
// back under another identifier, where the undo of its creation does not find
// it. A deletion that may not have landed counts as none.
func goneAgain(made []changes.Change) map[string]bool {
	gone, since := map[string]bool{}, map[string][]string{}
	for i := len(made) - 1; i >= 0; i-- {
		m := &made[i]
		if m.Failed != "" || m.Undone != nil || m.Forgotten != nil {
			continue
		}
		of := m.Of()
		ids, created := since[of]
		switch {
		case len(m.Before) == 0:
			since[of] = []string{m.ID}
		case !created:
		case m.Deletion() && m.Unconfirmed == "":
			for _, id := range append(ids, m.ID) {
				gone[id] = true
			}
			delete(since, of)
		default:
			since[of] = append(ids, m.ID)
		}
	}
	return gone
}

// undoSession takes back, newest first, every change of the session that
// waits for its review, each by the undo the list offers for one, with its
// own check and its own records, but for an object the session made and
// deleted, which is gone already. A change that is not taken back does not
// stop the next: it stays on the list, which says why. Only an audit log that
// takes nothing more ends the run, as every further undo would be refused.
func (a *API) undoSession(w http.ResponseWriter, r *http.Request, userID string) {
	id, ok := namedSession(w, r)
	if !ok {
		return
	}
	if s := a.sessions.Pending(r.Context()); s == nil || s.ID != id {
		writeError(w, http.StatusConflict, KeySessionNotPending)
		return
	}
	by := changes.Admin{ID: userID, Name: r.Header.Get(HeaderUserDisplayName)}
	began := time.Now()
	out := struct {
		Undone int `json:"undone"`
		Left   int `json:"left"`
		// Differs counts the changes undone of which Home Assistant did not
		// give everything back.
		Differs int `json:"differs"`
	}{}
	made := a.changes.List()
	gone := goneAgain(made)
	for i := range made {
		m := &made[i]
		if m.Session != id || gone[m.ID] || m.Failed != "" || m.Undone != nil || m.Forgotten != nil {
			continue
		}
		if r.Context().Err() != nil {
			writeGone(w)
			return
		}
		if time.Since(began) > undoAllFor {
			out.Left++
			continue
		}
		differs, err := a.changes.UndoReport(r.Context(), m.ID, by)
		if err != nil {
			a.logger.WarnContext(r.Context(), "undo of a work session", slog.String("session", id), slog.String("change", m.ID), slog.String("user", userID), slog.Any("error", err))
		}
		switch {
		case errors.Is(err, audit.ErrFailed):
			writeErrorWith(w, http.StatusServiceUnavailable, KeyAuditFailed, nil, err.Error())
			return
		case err != nil:
			out.Left++
		default:
			out.Undone++
			if len(differs) > 0 {
				out.Differs++
			}
		}
	}
	writeJSON(w, out)
}

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"time"

	"github.com/SukramJ/ha-airlock/internal/approval"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/phrase"
	"github.com/SukramJ/ha-airlock/internal/redact"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// Approvals are the tool calls that wait for an administrator's decision,
// and the way to decide one. The decision takes effect once it is in the
// audit log; the call runs when the client repeats it.
type Approvals interface {
	Pending() []approval.Request
	Decide(ctx context.Context, id string, approve bool, by string) error
}

// statesTimeout bounds how long the list of waiting calls waits for the
// states of the entities they act on.
const statesTimeout = 5 * time.Second

// waitingEntity is an entity a waiting call acts on, with the state Home
// Assistant gives it now. Known is false when it gave none. An App is
// listed here too, by its slug, with Kind "app" and no state: an App is
// not an entity, and its running sensor is disabled unless the owner
// enabled it (ADR 0019), so the page names it and shows no state line.
type waitingEntity struct {
	ID    string `json:"id"`
	Name  string `json:"name,omitempty"`
	Kind  string `json:"kind,omitempty"`
	State string `json:"state"`
	Known bool   `json:"known"`
	// Rules are the rules that decided the entity, for an entity named by
	// configuration that acts.
	Rules []string `json:"rules,omitempty"`
	// Use is what the configuration does with it: control or read.
	Use string `json:"use,omitempty"`
	// Unlisted says that the configuration selects a source or a sound
	// mode on it that it does not list (ADR 0030, ADR 0034).
	Unlisted bool `json:"unlisted,omitempty"`
}

// waitingCall is a call as the page shows it for a decision. Every field
// comes from the server: the summary rendered from the tool's declaration
// in the administrator's language, the
// names and states from Home Assistant, the arguments after redaction,
// the change laid out field by field. The key the approval is bound to is
// not shown.
type waitingCall struct {
	ID         string `json:"id"`
	Client     string `json:"client"`
	ClientName string `json:"client_name,omitempty"`
	Tool       string `json:"tool"`
	Summary    string `json:"summary"`
	// Colour is the colour the call sets, # and six upper-case hex
	// digits, taken from the sentence's checked value and never from
	// text: the page draws a swatch of it beside the summary, as a hex
	// code is not read by an owner (ADR 0034, L6).
	Colour string `json:"colour,omitempty"`
	// Arguments are the redacted arguments as readable text: decoded in
	// the browser, a number beyond 2^53 would be shown rounded.
	Arguments string          `json:"arguments"`
	Entities  []waitingEntity `json:"entities"`
	Change    *ChangeView     `json:"change,omitempty"`
	// System says the call is a system action (tier R3, ADR 0018): it
	// keeps no journal and cannot be undone, and the page says so. A tool
	// the served catalogue does not hold is marked too: the warning errs
	// on the side of being shown.
	System  bool      `json:"system"`
	Created time.Time `json:"created"`
	Expires time.Time `json:"expires"`
	// Waiting is how long the call has waited, in whole seconds, by the
	// server's clock.
	Waiting int64 `json:"waiting_seconds"`
}

// approvalList returns the calls that wait for a decision, oldest first.
// The entities' states are read from Home Assistant; without an answer the
// list is still given, every state unknown, so that a decision stays
// possible.
func (a *API) approvalList(w http.ResponseWriter, r *http.Request, user string) {
	lang := phrase.Language(a.language(r, user))
	names := map[string]string{}
	for _, c := range a.clients.Approved() {
		names[c.ID] = c.Name
	}
	waiting := a.approvals.Pending()
	states := a.statesOf(r.Context(), waiting)
	now := time.Now()
	out := make([]waitingCall, 0, len(waiting))
	for i := range waiting {
		p := &waiting[i]
		call := waitingCall{
			ID: p.ID, Client: p.Client, ClientName: names[p.Client], Tool: legible(p.Tool), Summary: legible(p.Sentence.In(lang)),
			Arguments: string(readable(p.Arguments)), Entities: make([]waitingEntity, 0, len(p.Entities)),
			Created: p.CreatedAt.UTC(), Expires: p.Expires.UTC(), Waiting: int64(now.Sub(p.CreatedAt) / time.Second),
		}
		call.System = a.isSystemAction(p.Tool)
		if v := p.Sentence.Value; v.Kind == phrase.Colour && swatchColour.MatchString(v.Text) {
			call.Colour = v.Text
		}
		if call.Arguments == "" {
			call.Arguments = "{}"
		}
		for _, e := range p.Entities {
			if e.App {
				call.Entities = append(call.Entities, waitingEntity{ID: e.ID, Name: legible(e.Name), Kind: "app"})
				continue
			}
			state, known := states[e.ID]
			call.Entities = append(call.Entities, waitingEntity{ID: e.ID, Name: legible(e.Name), State: legible(state), Known: known, Rules: e.Rules, Use: e.Use, Unlisted: e.Unlisted})
		}
		if p.Change != nil {
			call.Change = viewOf(p.Change)
			call.Change.Note = legible(p.Change.Note.In(lang))
		}
		out = append(out, call)
	}
	writeJSON(w, struct {
		Approvals []waitingCall `json:"approvals"`
	}{out})
}

// swatchColour is the one shape of a colour the page draws.
var swatchColour = regexp.MustCompile(`^#[0-9A-F]{6}$`)

// isSystemAction says whether the served tool of the name is a system
// action, or is not served at all.
func (a *API) isSystemAction(name string) bool {
	for i := range a.tools {
		if a.tools[i].Name == name {
			return a.tools[i].Tier == catalog.R3
		}
	}
	return true
}

// statesOf reads the present state of every entity the waiting calls act
// on. Core has no command for single states over the WebSocket API, so all
// are read and the named ones kept; an App is no entity and asks for none.
// A failure is logged and answers none.
func (a *API) statesOf(ctx context.Context, waiting []approval.Request) map[string]string {
	var ids []string
	for i := range waiting {
		for _, e := range waiting[i].Entities {
			if !e.App {
				ids = append(ids, e.ID)
			}
		}
	}
	if len(ids) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, statesTimeout)
	defer cancel()
	var all []struct {
		EntityID   string `json:"entity_id"`
		State      string `json:"state"`
		Attributes struct {
			Mode json.RawMessage `json:"mode"`
		} `json:"attributes"`
	}
	if err := a.core.Call(ctx, "get_states", nil, &all); err != nil {
		a.logger.WarnContext(ctx, "entity states could not be read for the waiting calls", slog.Any("error", fmt.Errorf("get_states: %w", err)))
		return nil
	}
	out := make(map[string]string, len(ids))
	for i := range all {
		if !slices.Contains(ids, all[i].EntityID) {
			continue
		}
		// A text not known to be in text mode may state its password: the
		// page says no more than that it holds one (ADR 0033, ADR 0049).
		state := all[i].State
		if rules.IsText(all[i].EntityID) && string(all[i].Attributes.Mode) != `"text"` {
			state = redact.Mark
		}
		out[all[i].EntityID] = state
	}
	return out
}

// decide records the decision of the administrator the guard names on a
// waiting call. Approve must be given: a request that does not say what it
// decides decides nothing. A call that does not wait, because it never
// did, expired or was decided already, answers 404.
func (a *API) decide(w http.ResponseWriter, r *http.Request, userID string) {
	var asked struct {
		ID      string `json:"id"`
		Approve *bool  `json:"approve"`
	}
	if !readBody(w, r, &asked) {
		return
	}
	if asked.ID == "" || asked.Approve == nil {
		writeError(w, http.StatusBadRequest, KeyCallDecisionUnnamed)
		return
	}
	err := a.approvals.Decide(r.Context(), asked.ID, *asked.Approve, userID)
	switch {
	case err == nil:
		writeJSON(w, struct {
			ID       string `json:"id"`
			Approved bool   `json:"approved"`
		}{asked.ID, *asked.Approve})
		return
	case errors.Is(err, approval.ErrUnknown):
		writeError(w, http.StatusNotFound, KeyCallGone)
	default:
		writeError(w, http.StatusInternalServerError, KeyDecisionUnrecorded)
	}
	a.logger.WarnContext(r.Context(), "decision on a waiting call",
		slog.String("approval", asked.ID), slog.String("user", userID), slog.Any("error", err))
}

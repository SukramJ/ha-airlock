// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// Forecaster foresees a tool call as the gate would decide it, up to the
// approval, and runs nothing. *gate.Gate is one.
type Forecaster interface {
	WhatIf(ctx context.Context, set []rules.Rule, rulesHash string, caller rules.Caller, tool string, args json.RawMessage) gate.Forecast
}

// toolShown is a tool of the catalogue as the page offers it for a
// what-if: what it is called, what it is governed by and what its
// arguments are.
type toolShown struct {
	Name        string          `json:"name"`
	Title       string          `json:"title"`
	Tier        catalog.Tier    `json:"tier"`
	Class       rules.Class     `json:"class"`
	InputSchema json.RawMessage `json:"input_schema"`
}

// toolList lists the tools the gate is given, in the catalogue's order.
func (a *API) toolList(w http.ResponseWriter, _ *http.Request, _ string) {
	out := make([]toolShown, 0, len(a.tools))
	for i := range a.tools {
		t := &a.tools[i]
		out = append(out, toolShown{Name: t.Name, Title: t.Title, Tier: t.Tier, Class: t.Class, InputSchema: t.InputSchema})
	}
	writeJSON(w, struct {
		Tools []toolShown `json:"tools"`
	}{out})
}

// whatIfAsked is a what-if as the page sends it: the client the call
// would come from and the profile of its grant the call would come
// through, the tool and its arguments. The profile names one of the
// client's grants; it is never one the client does not hold.
type whatIfAsked struct {
	Client    string          `json:"client"`
	Profile   string          `json:"profile"`
	Tool      string          `json:"tool"`
	Arguments json.RawMessage `json:"arguments"`
}

type toolRef struct {
	Name  string       `json:"name"`
	Tier  catalog.Tier `json:"tier"`
	Class rules.Class  `json:"class"`
}

// whatIfShown is what the gate would do with the call. Effect, Rules,
// NoMatch, Raised and Stop read as a cell of the in-force view. Refusal
// is what the call's audit record would hold as its result where the call
// stops before the approval, redacted; empty where it goes on. Filtered
// says the tool is a list whose items the filter decides after it runs:
// the rules shown then say only whether the list runs, and its record will
// name the rules that decided the items, or that items were left out. The
// arguments are not repeated: the page has them.
type whatIfShown struct {
	RulesHash     string       `json:"rules_hash"`
	Client        clientShown  `json:"client"`
	Tool          toolRef      `json:"tool"`
	Halted        bool         `json:"halted"`
	Effect        rules.Effect `json:"effect"`
	Rules         []string     `json:"rules"`
	NoMatch       bool         `json:"no_match"`
	Raised        bool         `json:"raised"`
	Stop          string       `json:"stop,omitempty"`
	Refusal       string       `json:"refusal,omitempty"`
	NeedsApproval bool         `json:"needs_approval"`
	// InSession says the open work session covers the call: it would run
	// without waiting for the approval it otherwise needs.
	InSession bool   `json:"in_session,omitempty"`
	Filtered  bool   `json:"filtered"`
	Object    string `json:"object,omitempty"`
}

// whatIf says what the gate would do with a call of the client's, by the
// rules in force and Home Assistant as it is now: the same steps the
// call passes up to the approval. Nothing runs, nothing is asked for and
// nothing is written to the audit log.
func (a *API) whatIf(w http.ResponseWriter, r *http.Request, _ string) {
	asked, ok := readWhatIf(w, r)
	if !ok {
		return
	}
	caller, ok := a.caller(w, asked.Client, asked.Profile)
	if !ok {
		return
	}
	set, hash, ok := a.ruleSetInForce(w)
	if !ok {
		return
	}
	f := a.forecaster.WhatIf(r.Context(), set, hash, caller, asked.Tool, asked.Arguments)
	shown := whatIfShown{
		RulesHash: hash, Client: clientShown{caller.Client, caller.Profile}, Tool: toolRef{Name: asked.Tool},
		Halted: f.Halted, Effect: f.Verdict.Effect, Rules: f.Rules, NoMatch: f.Verdict.NoMatch, Raised: f.Verdict.Raised,
		NeedsApproval: f.NeedsApproval, InSession: f.InSession, Object: legible(f.Object),
	}
	if shown.Rules == nil {
		shown.Rules = []string{}
	}
	if f.Decision != string(f.Verdict.Effect) {
		shown.Stop = f.Decision
	}
	if f.Stopped {
		shown.Refusal = legible(f.Result)
	}
	for i := range a.tools {
		if t := &a.tools[i]; t.Name == asked.Tool {
			shown.Tool.Tier, shown.Tool.Class = t.Tier, t.Class
			shown.Filtered = t.Subjects.Source == catalog.SourceListed
		}
	}
	writeJSON(w, shown)
}

// readWhatIf decodes the request. A field the page does not send, a
// second value after the object, a missing tool or arguments that are not
// an object answer 400: what is foreseen is exactly what was asked.
func readWhatIf(w http.ResponseWriter, r *http.Request) (whatIfAsked, bool) {
	var asked whatIfAsked
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err := dec.Decode(&asked)
	if err == nil {
		if _, extra := dec.Token(); !errors.Is(extra, io.EOF) {
			err = errors.New("more than one value")
		}
	}
	if maxErr := (*http.MaxBytesError)(nil); errors.As(err, &maxErr) {
		writeError(w, http.StatusRequestEntityTooLarge, KeyRequestTooLarge)
		return whatIfAsked{}, false
	}
	switch {
	case err != nil:
		writeError(w, http.StatusBadRequest, KeyWhatIfShape)
	case asked.Tool == "":
		writeError(w, http.StatusBadRequest, KeyWhatIfToolUnnamed)
	case !bytes.HasPrefix(bytes.TrimSpace(asked.Arguments), []byte("{")):
		writeError(w, http.StatusBadRequest, KeyWhatIfArgsNotObject)
	default:
		return asked, true
	}
	return whatIfAsked{}, false
}

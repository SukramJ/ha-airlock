// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"sort"
	"time"

	"github.com/SukramJ/ha-airlock/internal/approval"
	"github.com/SukramJ/ha-airlock/internal/changes"
	"github.com/SukramJ/ha-airlock/internal/gate"
)

// Changes are the configuration changes that were made, newest first, and
// the way to take one back. Undo goes through the gate, which writes only
// if the object is still as the change left it and records what it did.
type Changes interface {
	List() []changes.Change
	Undo(ctx context.Context, id, by string) error
}

// ChangeView is a configuration change laid out field by field, as the
// page shows it. The server lays it out, so that the page draws rows and
// compares nothing itself.
type ChangeView struct {
	Kind   string `json:"kind"`
	Object string `json:"object,omitempty"`
	Name   string `json:"name,omitempty"`
	Note   string `json:"note,omitempty"`
	// Creation and Deletion say that one of the two states is absent.
	Creation bool        `json:"creation"`
	Deletion bool        `json:"deletion"`
	Rows     []ChangeRow `json:"rows"`
}

// ChangeRow is one field of the object, before and after, each as the
// JSON it is, so that a string cannot pass for a number or for nothing.
type ChangeRow struct {
	Field  string `json:"field"`
	Before string `json:"before"`
	After  string `json:"after"`
	// InBefore and InAfter say whether the state has the field at all.
	InBefore bool `json:"in_before"`
	InAfter  bool `json:"in_after"`
	Changed  bool `json:"changed"`
}

// viewOf lays a difference out field by field; its note is the caller's,
// in the reader's language. Two states that are JSON
// objects are compared key by key; anything else is one row.
func viewOf(d *approval.Difference) *ChangeView {
	v := &ChangeView{
		Kind: d.Kind, Object: d.Object, Name: d.Name,
		Creation: len(d.Before) == 0, Deletion: len(d.After) == 0,
	}
	before, beforeIsObject := fieldsOf(d.Before)
	after, afterIsObject := fieldsOf(d.After)
	if !beforeIsObject || !afterIsObject {
		v.Rows = []ChangeRow{{
			Field: "value", Before: string(d.Before), After: string(d.After),
			InBefore: !v.Creation, InAfter: !v.Deletion, Changed: !bytes.Equal(d.Before, d.After),
		}}
		return v
	}
	names := make([]string, 0, len(before)+len(after))
	for name := range before {
		names = append(names, name)
	}
	for name := range after {
		if _, ok := before[name]; !ok {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	v.Rows = make([]ChangeRow, 0, len(names))
	for _, name := range names {
		b, inBefore := before[name]
		a, inAfter := after[name]
		v.Rows = append(v.Rows, ChangeRow{
			Field: name, Before: string(b), After: string(a), InBefore: inBefore, InAfter: inAfter,
			Changed: inBefore != inAfter || !bytes.Equal(b, a),
		})
	}
	return v
}

// fieldsOf returns the fields of a state that is a JSON object, each value
// in compact form. An absent state has no fields and counts as an object.
func fieldsOf(state json.RawMessage) (map[string]json.RawMessage, bool) {
	if len(state) == 0 {
		return nil, true
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(state, &fields); err != nil || fields == nil {
		return nil, false
	}
	for name, value := range fields {
		var compact bytes.Buffer
		if err := json.Compact(&compact, value); err == nil {
			fields[name] = compact.Bytes()
		}
	}
	return fields, true
}

// madeChange is a change from the journal as the page lists it. Before is
// what the object was, After what Home Assistant held after the write (read
// back where it was), which is what an undo compares the present with.
type madeChange struct {
	ID         string    `json:"id"`
	Time       time.Time `json:"time"`
	Client     string    `json:"client"`
	ClientName string    `json:"client_name,omitempty"`
	Tool       string    `json:"tool"`
	Failed     string    `json:"failed,omitempty"`
	// Unconfirmed says why a write Home Assistant accepted could not be
	// confirmed; the change was made and can be undone.
	Unconfirmed string        `json:"unconfirmed,omitempty"`
	Undone      *changes.Undo `json:"undone,omitempty"`
	// Undoable says the change was made and not taken back; whether the
	// object is still as it left it is checked when the undo is asked.
	Undoable bool        `json:"undoable"`
	Change   *ChangeView `json:"change"`
}

// changeList returns every change the journal holds, newest first.
func (a *API) changeList(w http.ResponseWriter, _ *http.Request, _ string) {
	names := map[string]string{}
	for _, c := range a.clients.Approved() {
		names[c.ID] = c.Name
	}
	made := a.changes.List()
	out := make([]madeChange, 0, len(made))
	for i := range made {
		m := &made[i]
		var undone *changes.Undo
		if m.Undone != nil {
			undone = &changes.Undo{By: m.Undone.By, Time: m.Undone.Time.UTC()}
		}
		out = append(out, madeChange{
			ID: m.ID, Time: m.Time.UTC(), Client: m.Client, ClientName: names[m.Client], Tool: m.Tool,
			Failed: m.Failed, Unconfirmed: m.Unconfirmed, Undone: undone, Undoable: m.Failed == "" && m.Undone == nil,
			Change: viewOf(&approval.Difference{Kind: m.Kind, Object: m.Object, Before: m.Before, After: m.Held()}),
		})
	}
	writeJSON(w, struct {
		Changes []madeChange `json:"changes"`
	}{out})
}

// undo takes a change back for the administrator the guard names. A change
// the journal does not hold answers 404; one that cannot be taken back, or
// whose object has changed since, 409. The message is the gate's, which
// carries nothing unredacted from Home Assistant.
func (a *API) undo(w http.ResponseWriter, r *http.Request, userID string) {
	var asked struct {
		ID string `json:"id"`
	}
	if !readBody(w, r, &asked) {
		return
	}
	if asked.ID == "" {
		writeError(w, http.StatusBadRequest, KeyChangeUnnamed)
		return
	}
	err := a.changes.Undo(r.Context(), asked.ID, userID)
	switch {
	case err == nil:
		writeJSON(w, struct {
			ID     string `json:"id"`
			Undone bool   `json:"undone"`
		}{asked.ID, true})
		return
	case errors.Is(err, changes.ErrUnknown):
		writeError(w, http.StatusNotFound, KeyChangeUnknown)
	case errors.Is(err, changes.ErrUndone):
		writeErrorWith(w, http.StatusConflict, KeyUndoUndone, nil, beyond(err, changes.ErrUndone))
	case errors.Is(err, gate.ErrNotMade):
		writeErrorWith(w, http.StatusConflict, KeyUndoNotMade, nil, beyond(err, gate.ErrNotMade))
	case errors.Is(err, gate.ErrNoUndo):
		writeErrorWith(w, http.StatusConflict, KeyUndoNotUndoable, nil, beyond(err, gate.ErrNoUndo))
	case errors.Is(err, gate.ErrChangedSince):
		writeErrorWith(w, http.StatusConflict, KeyUndoChangedSince, nil, beyond(err, gate.ErrChangedSince))
	case errors.Is(err, gate.ErrRuleLabel):
		writeErrorWith(w, http.StatusConflict, KeyUndoRuleLabel, nil, beyond(err, gate.ErrRuleLabel))
	default:
		writeErrorWith(w, http.StatusInternalServerError, KeyUndoFailed, nil, err.Error())
	}
	a.logger.WarnContext(r.Context(), "undo", slog.String("change", asked.ID), slog.String("user", userID), slog.Any("error", err))
}

// readBody decodes a request that is exactly one JSON value into v. A
// field the page does not send or a second value answers 400, a body over
// the guard's limit 413; it reports whether v holds the request.
func readBody(w http.ResponseWriter, r *http.Request, v any) bool { // any: each route has its own request shape
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err := dec.Decode(v)
	if err == nil {
		if _, extra := dec.Token(); !errors.Is(extra, io.EOF) {
			err = errors.New("more than one value")
		}
	}
	if maxErr := (*http.MaxBytesError)(nil); errors.As(err, &maxErr) {
		writeError(w, http.StatusRequestEntityTooLarge, KeyRequestTooLarge)
		return false
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, KeyRequestShape)
		return false
	}
	return true
}

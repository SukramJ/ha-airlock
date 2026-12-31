// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sort"
	"strconv"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/SukramJ/ha-airlock/internal/approval"
	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/changes"
	"github.com/SukramJ/ha-airlock/internal/content"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/redact"
)

// changesPageSize is the number of changes a list request returns when it
// names no limit; pageMax bounds every list.
const (
	changesPageSize = 25
)

// Changes are the configuration changes that were made, newest first, and
// the way to take one back. Undo goes through the gate, which writes only
// if the object is still as the change left it and records what it did.
type Changes interface {
	List() []changes.Change
	// CheckUndo reads what an undo of each named change would find now,
	// by the check the undo itself makes; it writes and records nothing.
	CheckUndo(ctx context.Context, ids []string) map[string]gate.UndoCheck
	// UndoReport takes a change back and says which fields of what Home
	// Assistant kept beside a deleted object it did not give back.
	UndoReport(ctx context.Context, id string, by changes.Admin) (differs []string, err error)
	// Forget forgets the object of a standing change that Home Assistant
	// no longer holds, and returns the ids of the changes forgotten.
	Forget(ctx context.Context, id string, by changes.Admin) ([]string, error)
}

// ChangeView is a configuration change laid out field by field, as the
// page shows it. The server lays it out, so that the page draws rows and
// compares nothing itself.
type ChangeView struct {
	Kind   string `json:"kind"`
	Object string `json:"object,omitempty"`
	Name   string `json:"name,omitempty"`
	// NameBefore and NameAfter are the object's name in each state, read
	// from the state itself; empty where the state has none.
	NameBefore string `json:"name_before,omitempty"`
	NameAfter  string `json:"name_after,omitempty"`
	Note       string `json:"note,omitempty"`
	// Creation and Deletion say that one of the two states is absent.
	Creation bool `json:"creation"`
	Deletion bool `json:"deletion"`
	// UndoEmpties says that an undo of the change leaves an empty
	// configuration where there was none (catalog.UndoEmpties).
	UndoEmpties bool        `json:"undo_empties,omitempty"`
	Rows        []ChangeRow `json:"rows"`
	// Attached is what Home Assistant keeps beside an object a deletion
	// removes and gives back on an undo, field by field, each value as
	// the JSON it is; Referrers are the entities that name the object.
	// Both only for a deletion.
	Attached  []AttachedRow `json:"attached,omitempty"`
	Referrers []string      `json:"referrers,omitempty"`
}

// AttachedRow is one field of what Home Assistant keeps beside an object.
type AttachedRow struct {
	Field string `json:"field"`
	Value string `json:"value"`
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
		Kind: d.Kind, Object: legible(d.Object), Name: legible(d.Name),
		Creation: len(d.Before) == 0, Deletion: len(d.After) == 0,
		UndoEmpties: catalog.UndoEmpties(catalog.Kind(d.Kind), d.Before, d.After),
	}
	v.Referrers = legibleAll(d.Referrers)
	if fields, ok := fieldsOf(d.Attached); ok {
		names := make([]string, 0, len(fields))
		for name := range fields {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			v.Attached = append(v.Attached, AttachedRow{Field: legible(name), Value: string(readable(fields[name]))})
		}
	}
	nameBefore, _ := nameOf(d.Kind, d.Before)
	nameAfter, _ := nameOf(d.Kind, d.After)
	v.NameBefore, v.NameAfter = legible(nameBefore), legible(nameAfter)
	// What changed is read in the states as they are; what is shown holds
	// no code.
	shownBefore, shownAfter := shown(d.Kind, d.Before), shown(d.Kind, d.After)
	before, beforeIsObject := fieldsOf(d.Before)
	after, afterIsObject := fieldsOf(d.After)
	if !beforeIsObject || !afterIsObject {
		v.Rows = []ChangeRow{{
			Field: "value", Before: string(shownBefore), After: string(shownAfter),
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
	showBefore, _ := fieldsOf(shownBefore)
	showAfter, _ := fieldsOf(shownAfter)
	v.Rows = make([]ChangeRow, 0, len(names))
	for _, name := range names {
		b, inBefore := before[name]
		a, inAfter := after[name]
		v.Rows = append(v.Rows, ChangeRow{
			Field: legible(name), Before: string(showBefore[name]), After: string(showAfter[name]), InBefore: inBefore, InAfter: inAfter,
			Changed: inBefore != inAfter || !bytes.Equal(b, a),
		})
	}
	return v
}

// shown is a state of configuration of the kind as the page shows it: as
// stored, but for a lock's or an alarm panel's code where the kind can
// hold one (ADR 0027, decision 4). A state that cannot be read for a code
// is not shown. Its text is readable.
func shown(kind string, state json.RawMessage) json.RawMessage {
	if len(state) == 0 || !catalog.Kind(kind).HoldsCodes() {
		return readable(state)
	}
	clean, _, err := redact.Keys(state, redact.CodeKeys()...)
	if err != nil {
		return json.RawMessage(strconv.Quote(redact.Mark))
	}
	return readable(clean)
}

// readable is JSON with every character that is seen written as itself, not
// as an escape: a client that escapes ü, or Go's own escape of <, would
// otherwise show the owner a text nobody can read. What is not seen, or
// turns the text around it, is an escape, also where the text holds it as
// itself, and the quotation mark and the backslash stay as they were
// written, so that the result is the same JSON.
func readable(raw json.RawMessage) json.RawMessage {
	unit := func(at int) rune {
		if at+6 > len(raw) || raw[at] != '\\' || raw[at+1] != 'u' {
			return -1
		}
		n, err := strconv.ParseUint(string(raw[at+2:at+6]), 16, 16)
		if err != nil {
			return -1
		}
		return rune(n)
	}
	text := string(raw)
	out := make([]byte, 0, len(raw))
	for i := 0; i < len(raw); {
		if raw[i] != '\\' || i+1 == len(raw) {
			r, size := utf8.DecodeRune(raw[i:])
			// A control character JSON holds as itself is white space
			// between its values.
			if r < ' ' {
				out = append(out, raw[i])
			} else {
				out = appendSeen(out, r, content.SeenAt(text, i))
			}
			i += size
			continue
		}
		r, size := unit(i), 6
		if utf16.IsSurrogate(r) {
			r, size = utf16.DecodeRune(r, unit(i+6)), 12
		}
		switch {
		case r > 0 && r != '"' && r != '\\' && content.Visible(r):
			out = utf8.AppendRune(out, r)
		case raw[i+1] == 'u':
			size = 6
			out = append(out, raw[i:min(i+size, len(raw))]...)
		default:
			size = 2
			out = append(out, raw[i:i+size]...)
		}
		i += size
	}
	return out
}

// legible is a text of a client or of Home Assistant that is no JSON, such
// as a name, as the page shows it: what is not seen, or turns the text
// around it, is written as the escape readable writes. It is for showing
// only: what a request names an object by stays as it is.
func legible(text string) string {
	out := make([]byte, 0, len(text))
	for i, r := range text {
		out = appendSeen(out, r, content.SeenAt(text, i))
	}
	return string(out)
}

// legibleAll is legible for each text.
func legibleAll(texts []string) []string {
	if texts == nil {
		return nil
	}
	out := make([]string, len(texts))
	for i, text := range texts {
		out[i] = legible(text)
	}
	return out
}

// appendSeen appends r, or JSON's escape of it where it is not seen.
func appendSeen(out []byte, r rune, seen bool) []byte {
	if seen {
		return utf8.AppendRune(out, r)
	}
	for _, unit := range utf16.Encode([]rune{r}) {
		out = fmt.Appendf(out, `\u%04x`, unit)
	}
	return out
}

// nameOf returns the name a recorded state of the kind carries, "" where
// it carries none: a script or an automation is named by its alias, a
// helper, an area, a label, a scene or an entity by its name (an entity's
// may be null), and a dashboard by the title of its panel. It reports whether it
// knows the kind, so that a kind added without a case is found by a test.
func nameOf(kind string, state json.RawMessage) (string, bool) {
	var key string
	switch catalog.Kind(kind) {
	case catalog.KindHelper, catalog.KindArea, catalog.KindLabel, catalog.KindScene, catalog.KindEntity:
		key = "name"
	case catalog.KindScript, catalog.KindAutomation:
		key = "alias"
	case catalog.KindDashboard:
		// A dashboard's state holds its panel under dashboard
		// (content.DashboardState); its title is its name.
		var held struct {
			Dashboard struct {
				Title string `json:"title"`
			} `json:"dashboard"`
		}
		if json.Unmarshal(state, &held) != nil {
			return "", true
		}
		return held.Dashboard.Title, true
	default:
		return "", false
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(state, &fields) != nil {
		return "", true
	}
	var name string
	if json.Unmarshal(fields[key], &name) != nil {
		return "", true
	}
	return name, true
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
	Unconfirmed string `json:"unconfirmed,omitempty"`
	// Restored says Home Assistant gave the creation a deleted entry back
	// and why it could not be taken back; the change was made and can be
	// undone.
	Restored string        `json:"restored,omitempty"`
	Undone   *changes.Undo `json:"undone,omitempty"`
	// Forgotten says who forgot the object and when: Home Assistant no
	// longer held it, and the change no longer stands.
	Forgotten *changes.Undo `json:"forgotten,omitempty"`
	// Forgettable says the page offers to forget the object: the change is
	// its standing change and Home Assistant holds the object no more, by
	// the test the card of what ha-airlock wrote leaves it out by.
	Forgettable bool `json:"forgettable"`
	// Undoable says the page offers the undo: the change was made and not
	// taken back, and the undo's own check, run for the changes of the
	// page, finds the object as it left it or could not read it. The undo
	// checks again when it is asked for.
	Undoable bool `json:"undoable"`
	// Check is what that check found, for a change made and not taken
	// back; CheckDetail says why where it is not as left, redacted.
	Check       gate.UndoState `json:"check,omitempty"`
	CheckDetail string         `json:"check_detail,omitempty"`
	// Session is the work session the change was made in, empty for one
	// with an approval of its own.
	Session string      `json:"session,omitempty"`
	Change  *ChangeView `json:"change"`
}

// changeState is a change's state as its facet names it.
func changeState(m *madeChange) string {
	switch {
	case m.Failed != "":
		return "failed"
	case m.Undone != nil:
		return "undone"
	case m.Forgotten != nil:
		return "forgotten"
	case m.Restored != "":
		return "restored"
	case m.Unconfirmed != "":
		return "unconfirmed"
	}
	return "made"
}

// changeLister cuts the journal for the page: facets kind, client, tool,
// state and session; the search reads the tool, the client, the object and its names.
func changeLister(names map[string]string) lister[madeChange] {
	return lister[madeChange]{
		facets: []string{"kind", "client", "tool", "state", "session"},
		values: func(m *madeChange, facet string) []string {
			switch facet {
			case "kind":
				return []string{m.Change.Kind}
			case "client":
				return []string{m.Client}
			case "tool":
				return []string{m.Tool}
			case "state":
				return []string{changeState(m)}
			case "session":
				return []string{m.Session}
			}
			return nil
		},
		text: func(m *madeChange) []string {
			return []string{m.Tool, m.Client, m.ClientName, m.Change.Kind, m.Change.Object, m.Change.Name, m.Change.NameBefore, m.Change.NameAfter}
		},
		key: func(m *madeChange) string { return m.ID },
		name: func(facet, value string) string {
			if facet == "client" {
				return names[value]
			}
			return ""
		},
	}
}

// changeList returns the changes the journal holds, newest first, in the
// page's list shape: the facets kind, client, tool, state and session each take
// several values, q searches the tool, client and object; the page follows
// the change after names. Total and facets speak of the whole journal. A
// cursor that names no change the filter selects answers 400.
func (a *API) changeList(w http.ResponseWriter, r *http.Request, _ string) {
	q := r.URL.Query()
	limit, ok := pageLimit(q.Get("limit"), changesPageSize)
	if !ok {
		writeError(w, http.StatusBadRequest, KeyPageLimit)
		return
	}
	names := map[string]string{}
	for _, c := range a.clients.Approved() {
		names[c.ID] = c.Name
	}
	made := a.changes.List()
	all := make([]madeChange, 0, len(made))
	for i := range made {
		m := &made[i]
		var undone, forgotten *changes.Undo
		if m.Undone != nil {
			undone = &changes.Undo{By: m.Undone.By, ByName: m.Undone.ByName, Time: m.Undone.Time.UTC()}
		}
		if m.Forgotten != nil {
			forgotten = &changes.Undo{By: m.Forgotten.By, ByName: m.Forgotten.ByName, Time: m.Forgotten.Time.UTC()}
		}
		all = append(all, madeChange{
			ID: m.ID, Time: m.Time.UTC(), Client: m.Client, ClientName: names[m.Client], Tool: m.Tool,
			Failed: legible(m.Failed), Unconfirmed: legible(m.Unconfirmed), Restored: legible(m.Restored), Undone: undone, Forgotten: forgotten, Session: m.Session,
			Change: viewOf(&approval.Difference{Kind: m.Kind, Object: m.Object, Before: m.Before, After: m.Held(), Attached: m.Attached}),
		})
	}
	out, ok := changeLister(names).cut(all, q, limit)
	if !ok {
		writeError(w, http.StatusBadRequest, KeyChangeCursor)
		return
	}
	// Only the changes of this page are checked: each check reads Home
	// Assistant, and the facets count the whole journal.
	var open []string
	for i := range out.Items {
		if m := &out.Items[i]; m.Failed == "" && m.Undone == nil && m.Forgotten == nil {
			open = append(open, m.ID)
		}
	}
	if len(open) > 0 {
		checks := a.changes.CheckUndo(r.Context(), open)
		for i := range out.Items {
			m := &out.Items[i]
			if m.Failed != "" || m.Undone != nil || m.Forgotten != nil {
				continue
			}
			c, ok := checks[m.ID]
			if !ok {
				c = gate.UndoCheck{State: gate.UndoUnchecked, Detail: "the change was not checked"}
			}
			m.Check, m.CheckDetail, m.Undoable, m.Forgettable = c.State, legible(c.Detail), c.Offered(), c.Forgettable
		}
	}
	writeJSON(w, struct {
		list[madeChange]
		// Cut is what the journal let go that could have been taken back,
		// whatever the filter.
		Cut *changes.Cut `json:"cut,omitempty"`
	}{out, changes.LetGo(made)})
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
	differs, err := a.changes.UndoReport(r.Context(), asked.ID, changes.Admin{ID: userID, Name: r.Header.Get(HeaderUserDisplayName)})
	switch {
	case err == nil:
		// Differs names what Home Assistant did not give back of a deleted
		// object created again: undone all the same.
		writeJSON(w, struct {
			ID      string   `json:"id"`
			Undone  bool     `json:"undone"`
			Differs []string `json:"differs,omitempty"`
		}{asked.ID, true, legibleAll(differs)})
		return
	case r.Context().Err() != nil:
		// The request has gone away: nobody reads the answer. What the gate
		// did is in the audit log, or, where the log took no more, in this
		// line. The gate's own time limit is not this case, since the
		// request is still waiting for its answer.
		writeGone(w)
		a.logger.InfoContext(r.Context(), "undo: the request went away", slog.String("change", asked.ID), slog.String("user", userID), slog.Any("error", err))
		return
	case errors.Is(err, audit.ErrFailed):
		// Before every refusal: once a write or a sync failed, the log
		// takes nothing more until a restart, so no other answer helps.
		// The detail is the gate's whole text, since only it says whether
		// this one was made ("nothing was written", "was undone, but").
		writeErrorWith(w, http.StatusServiceUnavailable, KeyAuditFailed, nil, err.Error())
	case errors.Is(err, gate.ErrBusy):
		writeErrorWith(w, http.StatusConflict, KeyChangeBusy, nil, beyond(err, gate.ErrBusy))
	case errors.Is(err, changes.ErrUnknown):
		writeError(w, http.StatusNotFound, KeyChangeUnknown)
	case errors.Is(err, changes.ErrUndone):
		writeErrorWith(w, http.StatusConflict, KeyUndoUndone, nil, beyond(err, changes.ErrUndone))
	case errors.Is(err, changes.ErrForgotten):
		writeErrorWith(w, http.StatusConflict, KeyUndoForgotten, nil, beyond(err, changes.ErrForgotten))
	case errors.Is(err, gate.ErrNotMade):
		writeErrorWith(w, http.StatusConflict, KeyUndoNotMade, nil, beyond(err, gate.ErrNotMade))
	case errors.Is(err, gate.ErrNoUndo):
		writeErrorWith(w, http.StatusConflict, KeyUndoNotUndoable, nil, beyond(err, gate.ErrNoUndo))
	case errors.Is(err, gate.ErrExpired):
		writeErrorWith(w, http.StatusConflict, KeyUndoExpired, nil, beyond(err, gate.ErrExpired))
	case errors.Is(err, gate.ErrChangedSince):
		writeErrorWith(w, http.StatusConflict, KeyUndoChangedSince, nil, beyond(err, gate.ErrChangedSince))
	case errors.Is(err, gate.ErrRevertRefused):
		writeErrorWith(w, http.StatusConflict, KeyUndoNotUndoable, nil, beyond(err, gate.ErrRevertRefused))
	case errors.Is(err, gate.ErrRulesUnread):
		writeErrorWith(w, http.StatusConflict, KeyUndoRulesUnread, nil, beyond(err, gate.ErrRulesUnread))
	case errors.Is(err, gate.ErrGone):
		writeErrorWith(w, http.StatusConflict, KeyUndoGone, nil, beyond(err, gate.ErrGone))
	case errors.Is(err, gate.ErrInUse):
		writeErrorWith(w, http.StatusConflict, KeyUndoInUse, nil, beyond(err, gate.ErrInUse))
	case errors.Is(err, gate.ErrUnchecked):
		writeErrorWith(w, http.StatusConflict, KeyUndoUnchecked, nil, beyond(err, gate.ErrUnchecked))
	case errors.Is(err, gate.ErrRuleLabel):
		writeErrorWith(w, http.StatusConflict, KeyUndoRuleLabel, nil, beyond(err, gate.ErrRuleLabel))
	case errors.Is(err, gate.ErrNotAnnounced):
		writeErrorWith(w, http.StatusInternalServerError, KeyUndoNotAnnounced, nil, beyond(err, gate.ErrNotAnnounced))
	default:
		writeErrorWith(w, http.StatusInternalServerError, KeyUndoFailed, nil, err.Error())
	}
	a.logger.WarnContext(r.Context(), "undo", slog.String("change", asked.ID), slog.String("user", userID), slog.Any("error", err))
}

// forget forgets, for the administrator the guard names, the object of a
// standing change that Home Assistant no longer holds. A change the
// journal does not hold answers 404; one that cannot be forgotten, or
// whose object Home Assistant still holds, 409.
func (a *API) forget(w http.ResponseWriter, r *http.Request, userID string) {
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
	ids, err := a.changes.Forget(r.Context(), asked.ID, changes.Admin{ID: userID, Name: r.Header.Get(HeaderUserDisplayName)})
	switch {
	case err == nil:
		writeJSON(w, struct {
			ID        string   `json:"id"`
			Forgotten []string `json:"forgotten"`
		}{asked.ID, ids})
		return
	case r.Context().Err() != nil:
		// The request has gone away: nobody reads the answer. What the gate
		// did is in the audit log, or, where the log took no more, in this
		// line. The gate's own time limit is not this case, since the
		// request is still waiting for its answer.
		writeGone(w)
		a.logger.InfoContext(r.Context(), "forget: the request went away", slog.String("change", asked.ID), slog.String("user", userID), slog.Any("error", err))
		return
	case errors.Is(err, audit.ErrFailed):
		// Before every refusal: once a write or a sync failed, the log
		// takes nothing more until a restart, so no other answer helps.
		// The detail is the gate's whole text, since only it says whether
		// this one was made ("nothing was written", "was undone, but").
		writeErrorWith(w, http.StatusServiceUnavailable, KeyAuditFailed, nil, err.Error())
	case errors.Is(err, gate.ErrBusy):
		writeErrorWith(w, http.StatusConflict, KeyChangeBusy, nil, beyond(err, gate.ErrBusy))
	case errors.Is(err, changes.ErrUnknown):
		writeError(w, http.StatusNotFound, KeyChangeUnknown)
	case errors.Is(err, changes.ErrForgotten):
		writeErrorWith(w, http.StatusConflict, KeyForgetForgotten, nil, beyond(err, changes.ErrForgotten))
	case errors.Is(err, changes.ErrUndone):
		writeErrorWith(w, http.StatusConflict, KeyForgetUndone, nil, beyond(err, changes.ErrUndone))
	case errors.Is(err, gate.ErrNotForgettable):
		writeErrorWith(w, http.StatusConflict, KeyForgetNotForgettable, nil, beyond(err, gate.ErrNotForgettable))
	case errors.Is(err, changes.ErrNotStanding):
		writeErrorWith(w, http.StatusConflict, KeyForgetNotForgettable, nil, beyond(err, changes.ErrNotStanding))
	case errors.Is(err, gate.ErrNotGone):
		writeErrorWith(w, http.StatusConflict, KeyForgetNotGone, nil, beyond(err, gate.ErrNotGone))
	case errors.Is(err, gate.ErrForgetUnchecked):
		writeErrorWith(w, http.StatusConflict, KeyForgetUnchecked, nil, beyond(err, gate.ErrForgetUnchecked))
	case errors.Is(err, changes.ErrWriting):
		writeErrorWith(w, http.StatusConflict, KeyForgetWriting, nil, beyond(err, changes.ErrWriting))
	case errors.Is(err, gate.ErrNotAnnounced):
		writeErrorWith(w, http.StatusInternalServerError, KeyForgetNotAnnounced, nil, beyond(err, gate.ErrNotAnnounced))
	default:
		writeErrorWith(w, http.StatusInternalServerError, KeyForgetFailed, nil, err.Error())
	}
	a.logger.WarnContext(r.Context(), "forget", slog.String("change", asked.ID), slog.String("user", userID), slog.Any("error", err))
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

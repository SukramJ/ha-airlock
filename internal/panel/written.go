// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/SukramJ/ha-airlock/internal/approval"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// Writer lists the configuration that acts ha-airlock wrote and that still
// stands, each decided as a repeated write of it would be by the rules
// given, and says which of it a draft set would decide otherwise. It reads
// only. *gate.Gate is one.
type Writer interface {
	Written(ctx context.Context, set []rules.Rule, callerOf func(client string) (rules.Caller, error)) []gate.Written
	WrittenUnder(ctx context.Context, base, draft []rules.Rule, callerOf func(client string) (rules.Caller, error)) ([]gate.WrittenChange, error)
}

// errProfiles is a client whose grants differ in profile and a request
// that names none of them: a view decided for one client and one profile
// could show only one.
var errProfiles = errors.New("the client holds grants of different profiles")

// callerIn is the caller a view is decided for: the client with the
// profile the request names, which one of its approved grants must hold,
// or, where it names none, the profile of its grants if they all have one.
// The profile is a grant's, never the browser's choice of an unheld one.
func callerIn(approved []Client, id, profile string) (rules.Caller, error) {
	var held []string
	for _, c := range approved {
		if c.ID == id {
			held = append(held, c.Profile)
		}
	}
	switch {
	case len(held) == 0:
		return rules.Caller{}, gate.ErrClientUnknown
	case profile != "":
		if !slices.Contains(held, profile) {
			return rules.Caller{}, gate.ErrClientUnknown
		}
		return rules.Caller{Profile: profile, Client: id}, nil
	case len(held) == 1:
		return rules.Caller{Profile: held[0], Client: id}, nil
	}
	return rules.Caller{}, errProfiles
}

// writerIn is the caller what a client wrote is decided for, as the gate
// would decide the client writing it again. A write is configuration,
// which the gate opens to the local profile only (classFloor): a client
// that holds a local grant among others could repeat the write through
// it, so it is decided as local; one without is decided with the profile
// it holds, which the floor then flags wherever Home Assistant was read. Which grant wrote the change is
// not what the view asks; the journal does not record it.
func writerIn(approved []Client, id string) (rules.Caller, error) {
	profile := ""
	for _, c := range approved {
		if c.ID != id {
			continue
		}
		if profile == "" || c.Profile == rules.ProfileLocal {
			profile = c.Profile
		}
	}
	if profile == "" {
		return rules.Caller{}, gate.ErrClientUnknown
	}
	return rules.Caller{Profile: profile, Client: id}, nil
}

// writtenPageSize is the number of items a request returns when it names
// no limit; pageMax bounds every list.
const (
	writtenPageSize = 25
)

// writtenLister cuts what was written for the page: facets state, kind and
// client; the search reads the object, its name, the tool and the client.
func writtenLister(names map[string]string) lister[writtenItem] {
	return lister[writtenItem]{
		facets: []string{"state", "kind", "client"},
		values: func(it *writtenItem, facet string) []string {
			switch facet {
			case "state":
				return []string{string(it.State)}
			case "kind":
				return []string{it.Kind}
			case "client":
				return []string{it.Client}
			}
			return nil
		},
		text: func(it *writtenItem) []string {
			out := []string{it.Object, it.Key, it.Tool, it.Client, it.ClientName, it.Kind}
			if it.View != nil {
				out = append(out, it.View.Name, it.View.NameBefore, it.View.NameAfter)
			}
			for _, e := range it.Entities {
				out = append(out, e.ID, e.Name)
			}
			return out
		},
		key: func(it *writtenItem) string { return it.Change },
		name: func(facet, value string) string {
			if facet == "client" {
				return names[value]
			}
			return ""
		},
	}
}

// writtenItem is one object as the page lists it. Change is the standing
// change, which the changes view's undo takes back; View lays the state
// the change left beside the one Home Assistant holds now, so that an edit
// made outside ha-airlock shows as its rows. The states are shown as the
// changes view shows them, to an administrator.
type writtenItem struct {
	Kind         string            `json:"kind"`
	Object       string            `json:"object,omitempty"`
	Key          string            `json:"key,omitempty"`
	Change       string            `json:"change"`
	Time         time.Time         `json:"time"`
	Client       string            `json:"client"`
	ClientName   string            `json:"client_name,omitempty"`
	Tool         string            `json:"tool"`
	State        gate.WrittenState `json:"state"`
	Decision     string            `json:"decision,omitempty"`
	Place        string            `json:"place,omitempty"`
	Reason       string            `json:"reason,omitempty"`
	Rules        []string          `json:"rules"`
	Entities     []writtenEntity   `json:"entities"`
	ChangedSince bool              `json:"changed_since"`
	Creation     bool              `json:"creation"`
	// UndoEmpties says the undo leaves an empty configuration where there
	// was none (catalog.UndoEmpties).
	UndoEmpties bool        `json:"undo_empties,omitempty"`
	View        *ChangeView `json:"view,omitempty"`
}

// writtenEntity is an entity an allowed item names, under the field names
// the page reads: approval.Entity carries no JSON names of its own.
type writtenEntity struct {
	ID    string   `json:"id"`
	Name  string   `json:"name,omitempty"`
	Rules []string `json:"rules,omitempty"`
	Use   string   `json:"use,omitempty"`
}

// writtenWould is an item of what ha-airlock wrote that a draft would
// decide otherwise, as the rules check shows it: the state the set in force
// gives it (From) and the one the draft gives it, with the draft's
// decision, place and rules.
type writtenWould struct {
	Kind       string            `json:"kind"`
	Object     string            `json:"object,omitempty"`
	Key        string            `json:"key,omitempty"`
	Change     string            `json:"change"`
	Client     string            `json:"client"`
	ClientName string            `json:"client_name,omitempty"`
	From       gate.WrittenState `json:"from"`
	State      gate.WrittenState `json:"state"`
	Decision   string            `json:"decision,omitempty"`
	Place      string            `json:"place,omitempty"`
	Reason     string            `json:"reason,omitempty"`
	Rules      []string          `json:"rules"`
}

// writtenWouldOf says what the draft would make of what ha-airlock wrote,
// for every approved client's items, or why it could not be read.
func (a *API) writtenWouldOf(ctx context.Context, base, draft []rules.Rule) ([]writtenWould, error) {
	approved := a.clientsOf()
	names := map[string]string{}
	for _, c := range approved {
		names[c.ID] = c.Name
	}
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	changed, err := a.writer.WrittenUnder(ctx, base, draft, func(id string) (rules.Caller, error) { return writerIn(approved, id) })
	if err != nil {
		return nil, err
	}
	out := make([]writtenWould, 0, len(changed))
	for i := range changed {
		it := &changed[i]
		item := writtenWould{
			Kind: it.Kind, Object: legible(it.Object), Key: legible(it.Key), Change: it.Change, Client: it.Client, ClientName: names[it.Client],
			From: it.From, State: it.State, Decision: it.Decision, Place: legible(it.Place), Reason: legible(it.Reason), Rules: it.Rules,
		}
		if item.Rules == nil {
			item.Rules = []string{}
		}
		out = append(out, item)
	}
	return out, nil
}

// written lists what ha-airlock wrote that acts, decided by the rules in
// force for the client that wrote each, as the gate decides a repeated
// write. Nothing is asked for, counted or written to the audit log.
func (a *API) written(w http.ResponseWriter, r *http.Request, _ string) {
	limit, ok := pageLimit(r.URL.Query().Get("limit"), writtenPageSize)
	if !ok {
		writeError(w, http.StatusBadRequest, KeyPageLimit)
		return
	}
	set, hash, ok := a.ruleSetInForce(w)
	if !ok {
		return
	}
	approved := a.clientsOf()
	names := map[string]string{}
	for _, c := range approved {
		names[c.ID] = c.Name
	}
	ctx, cancel := context.WithTimeout(r.Context(), readTimeout)
	defer cancel()
	listed := a.writer.Written(ctx, set, func(id string) (rules.Caller, error) { return writerIn(approved, id) })
	out := make([]writtenItem, 0, len(listed))
	for i := range listed {
		it := &listed[i]
		item := writtenItem{
			Kind: it.Kind, Object: legible(it.Object), Key: legible(it.Key), Change: it.Change, Time: it.Time.UTC(),
			Client: it.Client, ClientName: names[it.Client], Tool: it.Tool, State: it.State,
			Decision: it.Decision, Place: legible(it.Place), Reason: legible(it.Reason), Rules: it.Rules,
			ChangedSince: it.ChangedSince, Creation: it.Creation, UndoEmpties: it.UndoEmpties,
		}
		if item.Rules == nil {
			item.Rules = []string{}
		}
		item.Entities = make([]writtenEntity, 0, len(it.Entities))
		for _, e := range it.Entities {
			item.Entities = append(item.Entities, writtenEntity{ID: e.ID, Name: legible(e.Name), Rules: e.Rules, Use: e.Use})
		}
		if len(it.Present) != 0 {
			item.View = viewOf(&approval.Difference{Kind: it.Kind, Object: it.Object, Before: it.Held, After: it.Present})
			// The view lays the state as left beside the present one; it
			// is no change, and no undo of it is offered.
			item.View.UndoEmpties = false
		}
		out = append(out, item)
	}
	flagged := 0
	for i := range out {
		if out[i].State == gate.WrittenFlagged {
			flagged++
		}
	}
	page, ok := writtenLister(names).cut(out, r.URL.Query(), limit)
	if !ok {
		writeError(w, http.StatusBadRequest, KeyListCursor)
		return
	}
	writeJSON(w, struct {
		list[writtenItem]
		RulesHash string `json:"rules_hash"`
		// Flagged counts the flagged items of the whole list, whatever the
		// filter: the page's badge.
		Flagged int `json:"flagged"`
	}{page, hash, flagged})
}

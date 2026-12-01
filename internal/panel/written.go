// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/SukramJ/ha-airlock/internal/approval"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// Writer lists the configuration that acts ha-airlock wrote and that still
// stands, each decided as a repeated write of it would be by the rules
// given. It reads only. *gate.Gate is one.
type Writer interface {
	Written(ctx context.Context, set []rules.Rule, callerOf func(client string) (rules.Caller, error)) []gate.Written
}

// errProfiles is a client whose grants differ in profile: what it wrote,
// or a view of it, cannot be decided for one of them.
var errProfiles = errors.New("the client holds grants of different profiles")

// callerIn is the caller a view is decided for: the client with the
// profile of its grant among the approved. The profile is the grant's,
// never the browser's.
func callerIn(approved []Client, id string) (rules.Caller, error) {
	var profiles []string
	for _, c := range approved {
		if c.ID == id {
			profiles = append(profiles, c.Profile)
		}
	}
	switch len(profiles) {
	case 0:
		return rules.Caller{}, gate.ErrClientUnknown
	case 1:
		return rules.Caller{Profile: profiles[0], Client: id}, nil
	}
	return rules.Caller{}, errProfiles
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
	View         *ChangeView       `json:"view,omitempty"`
}

// writtenEntity is an entity an allowed item names, under the field names
// the page reads: approval.Entity carries no JSON names of its own.
type writtenEntity struct {
	ID    string   `json:"id"`
	Name  string   `json:"name,omitempty"`
	Rules []string `json:"rules,omitempty"`
	Use   string   `json:"use,omitempty"`
}

// written lists what ha-airlock wrote that acts, decided by the rules in
// force for the client that wrote each, as the gate decides a repeated
// write. Nothing is asked for, counted or written to the audit log.
func (a *API) written(w http.ResponseWriter, r *http.Request, _ string) {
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
	listed := a.writer.Written(ctx, set, func(id string) (rules.Caller, error) { return callerIn(approved, id) })
	out := make([]writtenItem, 0, len(listed))
	for i := range listed {
		it := &listed[i]
		item := writtenItem{
			Kind: it.Kind, Object: it.Object, Key: it.Key, Change: it.Change, Time: it.Time.UTC(),
			Client: it.Client, ClientName: names[it.Client], Tool: it.Tool, State: it.State,
			Decision: it.Decision, Place: it.Place, Reason: it.Reason, Rules: it.Rules,
			ChangedSince: it.ChangedSince,
		}
		if item.Rules == nil {
			item.Rules = []string{}
		}
		item.Entities = make([]writtenEntity, 0, len(it.Entities))
		for _, e := range it.Entities {
			item.Entities = append(item.Entities, writtenEntity{ID: e.ID, Name: e.Name, Rules: e.Rules, Use: e.Use})
		}
		if len(it.Present) != 0 {
			item.View = viewOf(&approval.Difference{Kind: it.Kind, Object: it.Object, Before: it.Held, After: it.Present})
		}
		out = append(out, item)
	}
	writeJSON(w, struct {
		RulesHash string        `json:"rules_hash"`
		Written   []writtenItem `json:"written"`
	}{hash, out})
}

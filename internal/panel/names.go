// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"github.com/SukramJ/ha-airlock/internal/resolve"
)

// namesPageSize is the number of names a request returns when it names no
// limit; pageMax bounds every list.
const (
	namesPageSize = 50
)

// nameItem is one value a selector can hold: its id as the rule text holds
// it, Home Assistant's name for it (untrusted text, shown only), the
// entities a selector of that value would match, and whether Home
// Assistant knows the value at all.
type nameItem struct {
	ID    string `json:"id"`
	Name  string `json:"name,omitempty"`
	Count int    `json:"count"`
	// Series counts the external statistics an integration is the source
	// of (ADR 0044, decision 2); no other kind has any.
	Series int  `json:"series,omitempty"`
	Known  bool `json:"known"`
}

// names answers the values of one selector kind for the rule editor's
// pickers, read from Home Assistant as a decision reads it: kind is a list
// of the rule text (areas, labels, ...); q keeps the values whose id or
// name holds it, letter case aside; ids returns exactly those values, each
// marked known or not, so a rule that names a value Home Assistant no
// longer has shows it. The names are shown, never decided on: the rule
// text holds ids only.
func (a *API) names(w http.ResponseWriter, r *http.Request, _ string) {
	query := r.URL.Query()
	kind := resolve.NameKind(query.Get("kind"))
	if !slices.Contains(resolve.NameKinds, kind) {
		writeError(w, http.StatusBadRequest, KeyNameKind)
		return
	}
	limit, ok := pageLimit(query.Get("limit"), namesPageSize)
	if !ok {
		writeError(w, http.StatusBadRequest, KeyPageLimit)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), readTimeout)
	defer cancel()
	all, err := resolve.ReadNames(ctx, a.core, a.app, kind)
	if err != nil {
		a.unreadable(w, r, err)
		return
	}
	out := list[nameItem]{Items: []nameItem{}, Facets: map[string][]facetValue{}}
	if ids := selected(query, "ids"); len(ids) > 0 {
		for _, id := range ids {
			item := nameItem{ID: id}
			if i := slices.IndexFunc(all, func(n resolve.Name) bool { return n.ID == id }); i >= 0 {
				item = nameItem{ID: id, Name: legible(all[i].Name), Count: all[i].Count, Series: all[i].Series, Known: true}
			}
			out.Items = append(out.Items, item)
		}
		out.Total = len(out.Items)
		writeJSON(w, out)
		return
	}
	q := strings.ToLower(query.Get("q"))
	for _, n := range all {
		if q != "" && !strings.Contains(strings.ToLower(n.ID), q) && !strings.Contains(strings.ToLower(n.Name), q) {
			continue
		}
		out.Total++
		if len(out.Items) < limit {
			out.Items = append(out.Items, nameItem{ID: n.ID, Name: legible(n.Name), Count: n.Count, Series: n.Series, Known: true})
		}
	}
	writeJSON(w, out)
}

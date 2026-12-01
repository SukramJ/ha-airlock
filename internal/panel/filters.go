// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"unicode/utf8"

	"github.com/SukramJ/ha-airlock/internal/prefs"
)

// The bounds of saved filters: the views that have them, the number one
// view keeps, and the length of a name and of a query.
const (
	filtersPerView = 20
	filterNameMax  = 64
	filterQueryMax = 512
)

// filterViews are the page's lists a filter can be saved for.
var filterViews = []string{"audit", "changes", "written", "in-force", "rules"}

// savedFilters answers the saved filters of the administrator the guard
// names, by view. The user id is the guard's, never the request's: one
// administrator never reads another's.
func (a *API) savedFilters(w http.ResponseWriter, _ *http.Request, userID string) {
	saved := a.prefs.Get(userID).Filters
	out := make(map[string][]prefs.Filter, len(filterViews))
	for _, view := range filterViews {
		out[view] = saved[view]
		if out[view] == nil {
			out[view] = []prefs.Filter{}
		}
	}
	writeJSON(w, struct {
		Filters map[string][]prefs.Filter `json:"filters"`
	}{out})
}

// saveFilter saves a filter under its name for the guard's administrator,
// replacing one of the same name in the view. The query is the list's
// query as the page holds it in its address; it is stored, never run here.
func (a *API) saveFilter(w http.ResponseWriter, r *http.Request, userID string) {
	var asked struct {
		View  string `json:"view"`
		Name  string `json:"name"`
		Query string `json:"query"`
	}
	if !readBody(w, r, &asked) {
		return
	}
	switch {
	case !slices.Contains(filterViews, asked.View):
		writeError(w, http.StatusBadRequest, KeyFilterView)
		return
	case asked.Name == "" || utf8.RuneCountInString(asked.Name) > filterNameMax || !utf8.ValidString(asked.Name):
		writeError(w, http.StatusBadRequest, KeyFilterName)
		return
	}
	if _, err := url.ParseQuery(asked.Query); err != nil || len(asked.Query) > filterQueryMax {
		writeError(w, http.StatusBadRequest, KeyFilterQuery)
		return
	}
	a.prefsMu.Lock()
	defer a.prefsMu.Unlock()
	p := a.prefs.Get(userID)
	if p.Filters == nil {
		p.Filters = map[string][]prefs.Filter{}
	}
	saved := p.Filters[asked.View]
	if i := slices.IndexFunc(saved, func(f prefs.Filter) bool { return f.Name == asked.Name }); i >= 0 {
		saved[i].Query = asked.Query
	} else {
		if len(saved) >= filtersPerView {
			writeError(w, http.StatusConflict, KeyFilterTooMany)
			return
		}
		saved = append(saved, prefs.Filter{Name: asked.Name, Query: asked.Query})
	}
	p.Filters[asked.View] = saved
	a.storeFilters(w, r, userID, p)
}

// deleteFilter removes the guard's administrator's filter of that name;
// one the administrator does not have answers 404, whoever else has it.
func (a *API) deleteFilter(w http.ResponseWriter, r *http.Request, userID string) {
	var asked struct {
		View string `json:"view"`
		Name string `json:"name"`
	}
	if !readBody(w, r, &asked) {
		return
	}
	a.prefsMu.Lock()
	defer a.prefsMu.Unlock()
	p := a.prefs.Get(userID)
	saved := p.Filters[asked.View]
	i := slices.IndexFunc(saved, func(f prefs.Filter) bool { return f.Name == asked.Name })
	if i < 0 {
		writeError(w, http.StatusNotFound, KeyFilterUnknown)
		return
	}
	p.Filters[asked.View] = slices.Delete(saved, i, i+1)
	a.storeFilters(w, r, userID, p)
}

// storeFilters stores the administrator's choices and answers the saved
// filters as they now stand.
func (a *API) storeFilters(w http.ResponseWriter, r *http.Request, userID string, p prefs.Preferences) {
	if err := a.prefs.Set(userID, p); err != nil {
		a.logger.ErrorContext(r.Context(), "saved filters", slog.String("user", userID), slog.Any("error", err))
		writeError(w, http.StatusInternalServerError, KeyPreferenceUnstored)
		return
	}
	a.savedFilters(w, r, userID)
}

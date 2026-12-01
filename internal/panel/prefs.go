// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"log/slog"
	"net/http"

	"github.com/SukramJ/ha-airlock/internal/phrase"
	"github.com/SukramJ/ha-airlock/internal/prefs"
)

// Preferences is what each Home Assistant user chose for the page
// (internal/prefs). Set takes effect only once it is stored.
type Preferences interface {
	Get(user string) prefs.Preferences
	Set(user string, p prefs.Preferences) error
}

// preferenceView is the answer of both preference routes: what the user
// chose, empty for the browser's language, and the language the page
// speaks for them now.
type preferenceView struct {
	Language string `json:"language"`
	Resolved string `json:"resolved"`
}

// chosenLanguage is the language user chose, or empty when they chose none
// or one the page does not speak, so a stored value the page cannot draw
// falls back to the browser's language instead of reaching the page.
func (a *API) chosenLanguage(user string) string {
	if l := a.prefs.Get(user).Language; phrase.Language(l).Supported() {
		return l
	}
	return ""
}

// language is the page's language for user: what they chose, then the
// browser's Accept-Language, then English.
func (a *API) language(r *http.Request, user string) string {
	if l := a.chosenLanguage(user); l != "" {
		return l
	}
	return pageLanguage(r)
}

func (a *API) preferences(w http.ResponseWriter, r *http.Request, userID string) {
	writeJSON(w, preferenceView{a.chosenLanguage(userID), a.language(r, userID)})
}

// setPreferences stores the administrator's choice. Language must be
// given: empty follows the browser, otherwise one the page speaks.
func (a *API) setPreferences(w http.ResponseWriter, r *http.Request, userID string) {
	var asked struct {
		Language *string `json:"language"`
	}
	if !readBody(w, r, &asked) {
		return
	}
	if asked.Language == nil || (*asked.Language != "" && !phrase.Language(*asked.Language).Supported()) {
		writeError(w, http.StatusBadRequest, KeyLanguageUnknown)
		return
	}
	a.prefsMu.Lock()
	defer a.prefsMu.Unlock()
	p := a.prefs.Get(userID)
	p.Language = *asked.Language
	if err := a.prefs.Set(userID, p); err != nil {
		a.logger.ErrorContext(r.Context(), "preferences", slog.String("user", userID), slog.Any("error", err))
		writeError(w, http.StatusInternalServerError, KeyPreferenceUnstored)
		return
	}
	a.preferences(w, r, userID)
}

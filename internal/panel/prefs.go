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
// chose, empty for the browser's language, the language the page speaks
// for them now, and the appearance they chose, empty for the browser's.
type preferenceView struct {
	Language   string `json:"language"`
	Resolved   string `json:"resolved"`
	Appearance string `json:"appearance"`
}

// appearances are the colour schemes an administrator can choose; empty
// follows the browser.
var appearances = map[string]bool{"": true, "light": true, "dark": true}

// chosenAppearance is the appearance user chose, or empty when they chose
// none or one the page does not draw, so a stored value the page cannot
// draw follows the browser instead of reaching the shell.
func (a *API) chosenAppearance(user string) string {
	if s := a.prefs.Get(user).Appearance; appearances[s] {
		return s
	}
	return ""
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
	writeJSON(w, preferenceView{a.chosenLanguage(userID), a.language(r, userID), a.chosenAppearance(userID)})
}

// setPreferences stores the administrator's choice of language,
// appearance or both; what the body leaves out stays as it was, and a
// body that names neither stores nothing. Each value given must be one the
// page knows: empty follows the browser.
func (a *API) setPreferences(w http.ResponseWriter, r *http.Request, userID string) {
	var asked struct {
		Language   *string `json:"language"`
		Appearance *string `json:"appearance"`
	}
	if !readBody(w, r, &asked) {
		return
	}
	if asked.Language == nil && asked.Appearance == nil {
		writeError(w, http.StatusBadRequest, KeyPreferenceNone)
		return
	}
	if asked.Language != nil && *asked.Language != "" && !phrase.Language(*asked.Language).Supported() {
		writeError(w, http.StatusBadRequest, KeyLanguageUnknown)
		return
	}
	if asked.Appearance != nil && !appearances[*asked.Appearance] {
		writeError(w, http.StatusBadRequest, KeyAppearanceUnknown)
		return
	}
	a.prefsMu.Lock()
	defer a.prefsMu.Unlock()
	p := a.prefs.Get(userID)
	if asked.Language != nil {
		p.Language = *asked.Language
	}
	if asked.Appearance != nil {
		p.Appearance = *asked.Appearance
	}
	if err := a.prefs.Set(userID, p); err != nil {
		a.logger.ErrorContext(r.Context(), "preferences", slog.String("user", userID), slog.Any("error", err))
		writeError(w, http.StatusInternalServerError, KeyPreferenceUnstored)
		return
	}
	a.preferences(w, r, userID)
}

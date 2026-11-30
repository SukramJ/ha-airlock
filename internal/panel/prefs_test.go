// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/panel"
	"github.com/SukramJ/ha-airlock/internal/prefs"
	"github.com/SukramJ/ha-airlock/internal/rulestore"
)

// fakePrefs keeps each user's choice in memory; err makes every store fail
// and keeps what was there.
type fakePrefs struct {
	users map[string]prefs.Preferences
	err   error
}

func (f *fakePrefs) Get(user string) prefs.Preferences { return f.users[user] }

func (f *fakePrefs) Set(user string, p prefs.Preferences) error {
	if f.err != nil {
		return f.err
	}
	if f.users == nil {
		f.users = map[string]prefs.Preferences{}
	}
	f.users[user] = p
	return nil
}

// The administrator's choice is stored under their own user id and is
// answered with the language the page then speaks; empty follows the
// browser again.
func TestLanguageChoiceIsStoredForTheAdministrator(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)

	status, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/preferences", "", nil)
	if status != http.StatusOK || strings.TrimSpace(string(data)) != `{"language":"","resolved":"en"}` {
		t.Fatalf("before a choice: status %d: %s", status, data)
	}
	if status, got := f.post(t, "/api/v1/preferences", `{"language":"de"}`); status != http.StatusOK ||
		strings.TrimSpace(got) != `{"language":"de","resolved":"de"}` {
		t.Fatalf("choose de: status %d: %s", status, got)
	}
	if got := f.prefs.users["admin-id"].Language; got != "de" {
		t.Fatalf("stored for admin-id: %q", got)
	}
	if status, got := f.post(t, "/api/v1/preferences", `{"language":""}`); status != http.StatusOK ||
		strings.TrimSpace(got) != `{"language":"","resolved":"en"}` {
		t.Fatalf("follow the browser: status %d: %s", status, got)
	}
}

// A language the page does not speak, or a body that names none, stores
// nothing.
func TestUnknownLanguageIsRefused(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	for _, body := range []string{`{}`, `{"language":null}`, `{"language":"fr"}`, `{"language":"DE"}`, `{"language":"de-DE"}`, `{"language":1}`, `{"language":"de","user":"x"}`} {
		status, data := f.post(t, "/api/v1/preferences", body)
		if status != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400: %s", body, status, data)
		}
	}
	if len(f.prefs.users) != 0 {
		t.Fatalf("a refused body stored %v", f.prefs.users)
	}
	if _, data := f.post(t, "/api/v1/preferences", `{"language":"fr"}`); !strings.Contains(data, `"key":"`+string(panel.KeyLanguageUnknown)+`"`) {
		t.Errorf("refusal names no key: %s", data)
	}
}

// A choice that cannot be stored says so and changes nothing.
func TestUnstoredLanguageChoiceIsAnError(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	f.prefs.err = errors.New("disk full")
	status, data := f.post(t, "/api/v1/preferences", `{"language":"de"}`)
	if status != http.StatusInternalServerError || !strings.Contains(data, string(panel.KeyPreferenceUnstored)) {
		t.Fatalf("status %d: %s", status, data)
	}
}

// The shell speaks the stored language before the browser's, and a stored
// value the page does not speak is ignored.
func TestShellSpeaksTheStoredLanguageFirst(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	f.prefs.users = map[string]prefs.Preferences{"admin-id": {Language: "de"}, "other-id": {Language: "<x>"}}
	for user, want := range map[string]string{"admin-id": "de", "other-id": "en", "third-id": "en"} {
		_, _, data := f.do(t, caller{admin: true, user: user}, http.MethodGet, panel.ShellPath, "", nil)
		if !strings.Contains(string(data), `<html lang="`+want+`">`) {
			t.Errorf("%s: want lang %q in\n%s", user, want, data)
		}
	}
}

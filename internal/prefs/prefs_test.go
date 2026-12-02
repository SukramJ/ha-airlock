// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package prefs_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/prefs"
)

func TestChoiceSurvivesReopenPerUser(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "preferences.json")
	s, err := prefs.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Get("a"); got.Language != "" || got.Filters != nil {
		t.Fatalf("empty store: got %+v", got)
	}
	if err := s.Set("a", prefs.Preferences{Language: "de"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("b", prefs.Preferences{Language: "en"}); err != nil {
		t.Fatal(err)
	}
	again, err := prefs.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := again.Get("a").Language; got != "de" {
		t.Errorf("user a: got %q, want de", got)
	}
	if got := again.Get("b").Language; got != "en" {
		t.Errorf("user b: got %q, want en", got)
	}
	if got := again.Get("c").Language; got != "" {
		t.Errorf("user c chose nothing: got %q", got)
	}
}

func TestChoosingNothingRemovesTheUser(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "preferences.json")
	s, err := prefs.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Set("a", prefs.Preferences{Language: "de"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("a", prefs.Preferences{}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "{\n  \"users\": {}\n}\n" {
		t.Errorf("file after clearing: %q", data)
	}
}

func TestChoiceWithoutUserIsRefused(t *testing.T) {
	t.Parallel()
	s, err := prefs.Open(filepath.Join(t.TempDir(), "preferences.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Set("", prefs.Preferences{Language: "de"}); err == nil {
		t.Error("a choice without a user was stored")
	}
}

func TestDamagedFileIsAnError(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "preferences.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := prefs.Open(path); err == nil {
		t.Error("a damaged file opened as an empty store")
	}
}

func TestFailedWriteKeepsTheChoiceBefore(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	s, err := prefs.Open(filepath.Join(dir, "missing", "preferences.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Set("a", prefs.Preferences{Language: "de"}); err == nil {
		t.Fatal("a write into a missing directory succeeded")
	}
	if got := s.Get("a").Language; got != "" {
		t.Errorf("an unstored choice took effect: %q", got)
	}
}

func TestOversizedFileIsNeverWritten(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "preferences.json")
	s, err := prefs.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Set(strings.Repeat("u", prefs.MaxFile), prefs.Preferences{Language: "de"}); err == nil {
		t.Fatal("a file over MaxFile was written")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("the file exists after a refused write: %v", err)
	}
}

// Saved filters are stored per user and survive a reopen; what a caller
// does with a value Get returned is not the store's until it is Set; a
// user whose last filter is removed leaves the file.
func TestSavedFiltersAreKeptPerUserAndCopied(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "preferences.json")
	s, err := prefs.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	saved := prefs.Preferences{Filters: map[string][]prefs.Filter{"audit": {{Name: "Denied", Query: "decision=deny"}}}}
	if err := s.Set("a", saved); err != nil {
		t.Fatal(err)
	}
	saved.Filters["audit"][0].Name = "changed after Set"
	got := s.Get("a")
	got.Filters["audit"] = nil
	reopened, err := prefs.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	for name, p := range map[string]prefs.Preferences{"the store": s.Get("a"), "the file": reopened.Get("a")} {
		if len(p.Filters["audit"]) != 1 || p.Filters["audit"][0] != (prefs.Filter{Name: "Denied", Query: "decision=deny"}) {
			t.Errorf("%s: %+v", name, p.Filters)
		}
	}
	if b := s.Get("b"); b.Filters != nil {
		t.Errorf("another user reads %+v", b.Filters)
	}
	if err := s.Set("a", prefs.Preferences{Filters: map[string][]prefs.Filter{"audit": {}}}); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); strings.Contains(string(data), `"a"`) {
		t.Errorf("a user with nothing chosen is still in the file: %s", data)
	}
}

// An appearance alone is a choice: the user stays in the file and the
// appearance is read back after a reopen.
func TestAppearanceAloneSurvivesReopen(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "preferences.json")
	s, err := prefs.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Set("a", prefs.Preferences{Appearance: "dark"}); err != nil {
		t.Fatal(err)
	}
	again, err := prefs.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := again.Get("a"); got.Appearance != "dark" || got.Language != "" {
		t.Errorf("after reopen: got %+v, want appearance dark", got)
	}
}

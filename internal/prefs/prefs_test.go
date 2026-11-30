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
	if got := s.Get("a"); got != (prefs.Preferences{}) {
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

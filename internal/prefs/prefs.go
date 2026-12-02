// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package prefs keeps what each Home Assistant user chose for the sidebar
// page: the page's language, its appearance and the saved filters. A preference changes how the page
// reads, never what a tool call may do, so it is not recorded in the
// audit log.
package prefs

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
)

// MaxFile bounds the file the store reads: a file this long was not
// written by the store.
const MaxFile = 1 << 20

// Preferences is what one user chose. The zero value is "nothing chosen".
type Preferences struct {
	Language string `json:"language,omitempty"`
	// Appearance is the colour scheme: "light", "dark", or empty to
	// follow the browser.
	Appearance string `json:"appearance,omitempty"`
	// Filters are the administrator's saved filters, by the page's view
	// they belong to.
	Filters map[string][]Filter `json:"filters,omitempty"`
}

// Filter is a saved filter: a name the administrator gave it and the query
// of the view's list it stands for.
type Filter struct {
	Name  string `json:"name"`
	Query string `json:"query"`
}

// empty reports whether nothing is chosen, so that the user is left out of
// the file.
func (p *Preferences) empty() bool {
	if p.Language != "" || p.Appearance != "" {
		return false
	}
	for _, saved := range p.Filters {
		if len(saved) > 0 {
			return false
		}
	}
	return true
}

// clone returns a copy that shares no map or slice with p, so that what a
// caller changes is not the store's until it is Set.
func (p Preferences) clone() Preferences {
	out := Preferences{Language: p.Language, Appearance: p.Appearance}
	if p.Filters != nil {
		out.Filters = make(map[string][]Filter, len(p.Filters))
		for view, saved := range p.Filters {
			out.Filters[view] = append([]Filter(nil), saved...)
		}
	}
	return out
}

// Store is every user's preferences, kept in one file and keyed by the
// Home Assistant user id.
type Store struct {
	mu    sync.RWMutex
	path  string
	users map[string]Preferences
}

// file is the stored form.
type file struct {
	Users map[string]Preferences `json:"users"`
}

// Open returns the store kept at path. A missing file is an empty store; a
// file that cannot be read or decoded is an error, so that a damaged file
// is noticed instead of being overwritten by the next choice.
func Open(path string) (*Store, error) {
	s := &Store{path: path, users: map[string]Preferences{}}
	f, err := os.Open(path) //nolint:gosec // the path is the App's data directory, not client input
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, fmt.Errorf("preferences: read the file: %w", err)
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, MaxFile+1))
	if err != nil {
		return nil, fmt.Errorf("preferences: read the file: %w", err)
	}
	if len(data) > MaxFile {
		return nil, fmt.Errorf("preferences: the file is longer than %d bytes", MaxFile)
	}
	var stored file
	if err := json.Unmarshal(data, &stored); err != nil {
		return nil, fmt.Errorf("preferences: decode the file: %w", err)
	}
	for id, p := range stored.Users {
		if id != "" {
			s.users[id] = p
		}
	}
	return s, nil
}

// Get returns what user chose; the zero value when the user chose nothing.
func (s *Store) Get(user string) Preferences {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.users[user].clone()
}

// Set stores what user chose. It takes effect only once the file is
// written; a user who chose nothing is removed from the file.
func (s *Store) Set(user string, p Preferences) error {
	if user == "" {
		return errors.New("preferences: a choice needs the user who made it")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	next := make(map[string]Preferences, len(s.users)+1)
	for id, q := range s.users {
		next[id] = q
	}
	if p.empty() {
		delete(next, user)
	} else {
		next[user] = p.clone()
	}
	data, err := json.MarshalIndent(file{Users: next}, "", "  ")
	if err != nil {
		return fmt.Errorf("preferences: encode: %w", err)
	}
	if len(data)+1 > MaxFile {
		return fmt.Errorf("preferences: the file would be longer than %d bytes", MaxFile)
	}
	if err := save(s.path, append(data, '\n')); err != nil {
		return err
	}
	s.users = next
	return nil
}

// save replaces the file: written beside it, synced, then renamed over it,
// so that a crash leaves the old file or the new one.
func save(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".preferences-*")
	if err != nil {
		return fmt.Errorf("preferences: write the file: %w", err)
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("preferences: write the file: %w", err)
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("preferences: write the file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("preferences: write the file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("preferences: write the file: %w", err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("preferences: write the file: %w", err)
	}
	return nil
}

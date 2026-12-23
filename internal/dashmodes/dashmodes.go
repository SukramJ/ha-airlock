// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package dashmodes keeps the url_paths of the dashboards Home Assistant
// defines in YAML, as ha-airlock learned them from Core's list (ADR 0048).
//
// Core's list cannot be trusted for the mode within one Core run: an
// update of a stored dashboard that a YAML dashboard of the same url_path
// hides makes Core list the YAML dashboard as stored until Core restarts
// (components/lovelace/__init__.py:217-222 @357c709e39a). What Core lists
// right after it started is true, since a YAML dashboard is only ever set
// up in async_setup (__init__.py:172, :227-235) and before the stored ones
// (:238-241). So a reading taken right after a Core start replaces the
// record; every other reading only adds to it.
//
// The watcher learns; the gate applies the record to every list a tool
// reads. The record survives a restart of ha-airlock, which may come in
// the middle of a Core run whose list is already wrong.
package dashmodes

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/SukramJ/ha-airlock/internal/datafile"
)

// maxFile bounds the file the record is read from: a url_path is at most
// a hundred bytes, and an instance has a handful of dashboards.
const maxFile = 1 << 20

// fileVersion is the shape of the file. A file of another shape is not
// read: the record is begun anew.
const fileVersion = 1

// tempPattern names the temp file a write goes through, and what Open
// sweeps after a killed write.
const tempPattern = ".dashboard-modes-*"

// file is the record on disk.
type file struct {
	Version int `json:"version"`
	// ReadAt is when a reading last changed the record, and FreshAt when a
	// reading taken right after a Core start last replaced it; zero for
	// never.
	ReadAt  time.Time `json:"read_at,omitzero"`
	FreshAt time.Time `json:"fresh_at,omitzero"`
	// YAML are the url_paths of the dashboards defined in YAML, sorted.
	YAML []string `json:"yaml"`
}

// Modes is the record. It is safe for concurrent use.
type Modes struct {
	path string
	mu   sync.Mutex
	f    file
	// read is set once a reading of this process was learned: until then
	// the record is refused to every tool (YAML).
	read bool
	// dirty is set when memory holds what the file does not: a write
	// failed, and the next reading writes it all.
	dirty bool
}

// Open reads the record at path. A missing file begins an empty record; a
// file that cannot be read is moved aside, kept for a reader, and an empty
// record is begun. reason says why a record was begun, empty when one was
// read.
func Open(path string) (m *Modes, reason string, err error) {
	if path == "" {
		return nil, "", errors.New("dashmodes: no file")
	}
	// Leftovers of a killed write. Safe to remove: Open runs under the data
	// directory's lock (ADR 0014), so no other process is writing them.
	if err := datafile.Sweep(path, tempPattern); err != nil {
		return nil, "", fmt.Errorf("dashmodes: remove leftover temp files: %w", err)
	}
	m = &Modes{path: path}
	f, err := load(path)
	switch {
	case err == nil && f != nil:
		m.f = *f
		return m, "", nil
	case err == nil:
		reason = "no record was kept"
		if _, serr := os.Lstat(path + ".unreadable"); serr == nil {
			reason = "the record could not be read at an earlier start, which wrote no other"
		}
	default:
		reason = "the record could not be read: " + err.Error()
		if rerr := os.Rename(path, path+".unreadable"); rerr != nil {
			return nil, "", fmt.Errorf("dashmodes: set the unreadable record aside: %w", rerr)
		}
	}
	m.f = file{Version: fileVersion, YAML: []string{}}
	if err := m.saveLocked(); err != nil {
		return nil, "", err
	}
	return m, reason, nil
}

// Learn takes one reading of Core's list: the url_paths it lists in YAML.
// fresh says the reading was taken right after a Core start: it replaces
// the record. Any other reading only adds to it, since a list read later
// in a Core run may show a YAML dashboard as stored. changed says the
// record changed; then yaml is the record as it now stands. Memory holds
// the reading even when the write fails, and the error says so.
func (m *Modes) Learn(listed []string, fresh bool, at time.Time) (yaml []string, changed bool, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.read = true
	next := slices.Clone(listed)
	if !fresh {
		next = append(next, m.f.YAML...)
	}
	slices.Sort(next)
	next = slices.Compact(next)
	if next == nil {
		next = []string{}
	}
	changed = !slices.Equal(next, m.f.YAML)
	if !changed && !fresh && !m.dirty {
		return slices.Clone(m.f.YAML), false, nil
	}
	m.f.YAML = next
	if changed {
		m.f.ReadAt = at.UTC()
	}
	if fresh {
		m.f.FreshAt = at.UTC()
	}
	if err := m.saveLocked(); err != nil {
		m.dirty = true
		return slices.Clone(next), changed, err
	}
	return slices.Clone(next), changed, nil
}

// YAML returns the url_paths learned as YAML, and whether a reading of
// this process was learned: a record only read from the file may miss a
// dashboard of a Core run ha-airlock did not see start, so the gate
// refuses the list until read is true.
func (m *Modes) YAML() (set map[string]bool, read bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	set = make(map[string]bool, len(m.f.YAML))
	for _, p := range m.f.YAML {
		set[p] = true
	}
	return set, m.read
}

// saveLocked writes the record. The caller holds m.mu.
func (m *Modes) saveLocked() error {
	m.f.Version = fileVersion
	data, err := json.Marshal(&m.f)
	if err != nil {
		return fmt.Errorf("dashmodes: encode the record: %w", err)
	}
	if err := datafile.Write(m.path, tempPattern, append(data, '\n')); err != nil {
		return fmt.Errorf("dashmodes: write the record: %w", err)
	}
	m.dirty = false
	return nil
}

// load reads the file. A missing file is (nil, nil); one that cannot be
// read or is not of this version is an error, never an empty record.
func load(path string) (*file, error) {
	f, err := os.Open(path) //nolint:gosec // a fixed file in the App's data directory
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open the record: %w", err)
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, maxFile+1))
	if err != nil {
		return nil, fmt.Errorf("read the record: %w", err)
	}
	if len(data) > maxFile {
		return nil, fmt.Errorf("the record is longer than %d bytes", maxFile)
	}
	var out file
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("decode the record: %w", err)
	}
	if out.Version != fileVersion {
		return nil, fmt.Errorf("the record is of version %d, not %d", out.Version, fileVersion)
	}
	if out.YAML == nil {
		out.YAML = []string{}
	}
	return &out, nil
}

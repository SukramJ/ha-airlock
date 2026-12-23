// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package lineage keeps what Home Assistant cannot say of an entity id:
// when ha-airlock first saw it, and when an entity that held it was last
// removed (ADR 0036).
//
// Core's recorder keeps a removed entity's rows under its id and purges
// nothing on the removal: its one listener on the entity registry acts on
// renames only (components/recorder/entity_registry.py:20-56
// @4bd327bcfb7). An entity created again under the id answers with them,
// and its registry entry does not tell the two apart: a deleted entry is
// given back to a creation under the same key with its old created_at,
// for 30 days (helpers/entity_registry.py:97,1689-1703,2768). The record
// kept here is the only place a predecessor's rows can be told from the
// entity's own.
//
// The watcher writes the record, from every full read of the registry and
// from each removal an event names; the gate reads it. A removal recorded
// here can only cut what leaves, never open anything.
//
// A removal and a creation under the same entry while no event was heard
// leave one trace: the entry given back is built anew, so its modified_at
// is the time of the creation (helpers/entity_registry.py:290,1778-1810
// @357c709e39a). The record keeps the modified_at Core last sent for each
// entry, and a read cuts an id whose entry carries another where no event
// named the id since the read before (ADR 0042). An edit while nothing was heard looks
// the same (:2130-2179) and is cut too: the safe side.
package lineage

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"sync"
	"time"

	"github.com/SukramJ/ha-airlock/internal/datafile"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// maxFile bounds the file the record is read from. An entry is under a
// hundred bytes: a million ids keep well below it.
const maxFile = 64 << 20

// fileVersion is the shape of the file. A file of another shape is
// unreadable, never taken for an empty record. Version 2 added
// entry_modified and unheard; a file of version 1 is read and taken over,
// its entries without a modified_at, so its first comparison cuts nothing.
// A binary that knows version 1 only sets a file of version 2 aside and
// cuts every id (Lost), rather than drop what it cannot keep. Version 3
// added secret and unveiled (ADR 0049); of an earlier one every text is
// taken over as secret, since the record did not say what mode it was in.
const (
	fileVersion = 3
	version2    = 2
	version1    = 1
)

// tempPattern names the temp file a write goes through, and what Open
// sweeps after a killed write.
const tempPattern = ".entity-lineage-*"

// Entry is what the record holds of one entity id.
type Entry struct {
	// FirstObserved is when a read of the registry, or an event, first
	// named the id.
	FirstObserved time.Time `json:"first_observed"`
	// Registered is whether the last read found the id in the entity
	// registry, and EntryID the id of the registry entry it found.
	// Only a read sets them: an event that names a removal is not taken
	// for the registry's state.
	Registered bool   `json:"registered,omitempty"`
	EntryID    string `json:"entry_id,omitempty"`
	// Removed is when the entity that holds the id was last seen to be
	// another than the one before: the time an event naming a removal
	// arrived, or the time of a read that found the id no longer
	// registered, registered under another entry, or registered where the
	// read before found it without an entry or not at all. Zero when
	// none was.
	Removed time.Time `json:"removed,omitzero"`
	// EntryModified is the modified_at Core last sent for the entry, as
	// the text of its number: compared for equality only, never as a
	// time, so no clock and no rounding enters. Empty where Core sent
	// none or the id has no entry; "0" is a value (an entry migrated from
	// a store before 1.15, helpers/entity_registry.py:970-975 @357c709e39a).
	EntryModified string `json:"entry_modified,omitempty"`
	// Unheard is when a read found the entry with another modified_at
	// than the record held, and no event had named the id since the read
	// before: it may have been removed and given back unheard. Zero when
	// none was.
	Unheard time.Time `json:"unheard,omitzero"`
	// Secret is whether the last read found a text not known to be in
	// text mode: what it recorded may be a password.
	Secret bool `json:"secret,omitempty"`
	// Unveiled is when a read found in text mode a text that was Secret
	// before: what was recorded until then may be a password. Zero when
	// none was.
	Unveiled time.Time `json:"unveiled,omitzero"`
}

// Seen is what a whole read of the registry found of one id.
type Seen struct {
	// EntryID is the id of its registry entry, empty for one with a state
	// only.
	EntryID string
	// Modified is the entry's modified_at as Core sent it, empty where it
	// sent none.
	Modified string
	// Secret is whether it is a text not known to be in text mode.
	Secret bool
}

// Cut is what the record says of one id at the time it is asked.
type Cut struct {
	// Known is whether the id was ever observed.
	Known bool
	Entry
	// Lost is when a record that could not be read was replaced, or when
	// the audit log was begun anew and the restores it held went with it,
	// the later of the two; zero without either. What was removed before it
	// is unknown.
	Lost time.Time
	// Forgotten is the last restore before the id was first observed, or
	// the last of all for one never observed; zero without one. What the
	// server learned between the backup and the restore went with the
	// restore, so an earlier holder of the id may have been removed then
	// (ADR 0051).
	Forgotten time.Time
}

// file is the record on disk.
type file struct {
	Version int `json:"version"`
	// Since is when the record was begun.
	Since time.Time `json:"since"`
	// Lost is when an unreadable record was set aside and this one begun.
	Lost    time.Time        `json:"lost,omitzero"`
	Entries map[string]Entry `json:"entries"`
}

// Lineage is the record. It is safe for concurrent use.
type Lineage struct {
	path string
	mu   sync.Mutex
	f    file
	// restores are when the data directory came from a backup, oldest
	// first; the audit log holds them, not the file.
	restores []time.Time
	// logBegun is when the audit log was begun anew, zero if it never was.
	logBegun time.Time
	// dirty is set when memory holds what the file does not: a write
	// failed, and the next change writes it all.
	dirty bool
}

// unreadable ends the name of a record set aside.
const unreadable = ".unreadable"

// Open reads the record at path. A missing file begins an empty record at
// now. A file that cannot be read is moved aside, kept for a reader, and
// a new record is begun whose Lost is now: what it held is not taken for
// nothing removed. So is one begun where only the file set aside is there:
// the start that moved it did not get to write the next. reason says why a
// record was begun, empty when one was read. restores are when the data
// directory came from a backup, oldest first (Cut.Forgotten); logBegun is
// when the log that holds them was begun anew, zero if it never was: from
// before it no restore is known, so nothing before it is told (Cut.Lost).
func Open(path string, now time.Time, restores []time.Time, logBegun time.Time) (l *Lineage, reason string, err error) {
	if path == "" {
		return nil, "", errors.New("lineage: no file")
	}
	// Leftovers of a killed write. Safe to remove: Open runs under the data
	// directory's lock (ADR 0014), so no other process is writing them.
	if err := datafile.Sweep(path, tempPattern); err != nil {
		return nil, "", fmt.Errorf("lineage: remove leftover temp files: %w", err)
	}
	l = &Lineage{path: path, restores: restores, logBegun: logBegun}
	f, err := load(path)
	switch {
	case err == nil && f != nil:
		l.f = *f
		if f.Version != fileVersion {
			for id := range l.f.Entries {
				if rules.IsText(id) {
					e := l.f.Entries[id]
					e.Secret = true
					l.f.Entries[id] = e
				}
			}
		}
		// Taken over: the next write is of this version.
		l.f.Version = fileVersion
		return l, "", nil
	case err == nil:
		reason = "no record was kept"
		l.f = file{Version: fileVersion, Since: now.UTC(), Entries: map[string]Entry{}}
		switch _, serr := os.Lstat(path + unreadable); {
		case serr == nil:
			reason = "the record could not be read at an earlier start, which wrote no other"
			l.f.Lost = now.UTC()
		case !errors.Is(serr, os.ErrNotExist):
			return nil, "", fmt.Errorf("lineage: look for a record set aside: %w", serr)
		}
	default:
		reason = "the record could not be read: " + err.Error()
		if rerr := os.Rename(path, path+unreadable); rerr != nil {
			return nil, "", fmt.Errorf("lineage: set the unreadable record aside: %w", rerr)
		}
		l.f = file{Version: fileVersion, Since: now.UTC(), Lost: now.UTC(), Entries: map[string]Entry{}}
	}
	if err := l.save(); err != nil {
		return nil, "", err
	}
	return l, reason, nil
}

// Cut returns what the record says of id.
func (l *Lineage) Cut(id string) Cut {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.f.Entries[id]
	c := Cut{Known: ok, Entry: e, Lost: later(l.f.Lost, l.logBegun)}
	for _, at := range l.restores {
		if !ok || !e.FirstObserved.Before(at) {
			c.Forgotten = at
		}
	}
	return c
}

// Removed records that an event named the removal of the entity that held
// id, at at. Whether the id is registered is left to the reads: an entity
// created again and removed once more unheard is then still a registered
// id the next read finds gone. It is kept in memory whatever the write
// does: a failed write is retried by the next change.
func (l *Lineage) Removed(id string, at time.Time) error {
	if id == "" {
		return nil
	}
	at = at.UTC()
	l.mu.Lock()
	defer l.mu.Unlock()
	was, ok := l.f.Entries[id]
	e := was
	if !ok {
		e.FirstObserved = at
	}
	e.Removed = later(e.Removed, at)
	if ok && e == was && !l.dirty {
		return nil
	}
	l.f.Entries[id] = e
	l.dirty = true
	return l.saveLocked()
}

// Renamed records that an event named a rename of the entity that held
// from to to, at at. Core moves every row under from to to, a removed
// predecessor's among them (components/recorder/entity_registry.py:30-37
// @4bd327bcfb7): to takes from's cut and its registry entry, and from is
// cut at at, as a removal.
func (l *Lineage) Renamed(from, to string, at time.Time) error {
	if from == "" || to == "" || from == to {
		return nil
	}
	at = at.UTC()
	l.mu.Lock()
	defer l.mu.Unlock()
	src, known := l.f.Entries[from]
	if !known {
		src.FirstObserved = at
	}
	dst, ok := l.f.Entries[to]
	if !ok {
		dst.FirstObserved = at
	}
	dst.Removed = later(dst.Removed, src.Removed)
	dst.Unheard = later(dst.Unheard, src.Unheard)
	if rules.IsText(from) {
		// The rows that moved were a text's: what may have been a password
		// under from, a predecessor's before from was first observed among
		// it, still may be under to.
		dst.Secret = dst.Secret || src.Secret
		dst.Unveiled = later(dst.Unveiled, later(src.Unveiled, src.FirstObserved))
	}
	// A rename keeps the registry entry: to is registered under from's, so
	// the read that follows takes it for the same entity. An event that
	// lies about it is corrected by that read, on the side of a cut.
	if src.EntryID != "" {
		dst.Registered, dst.EntryID, dst.EntryModified = true, src.EntryID, src.EntryModified
	}
	src.Removed = later(src.Removed, at)
	l.f.Entries[from], l.f.Entries[to] = src, dst
	l.dirty = true
	return l.saveLocked()
}

// Observe records a whole read of the registry made by at: present maps
// every id the read found to its registry entry, an empty EntryID for one
// with a state only. An id seen for the first time is first observed at
// at. An id is cut at at where the read before found it registered and
// this one does not (absent or with a state only), finds it under another
// entry (removed and created again under another unique id), or finds it
// registered where the read before did not (an entity with a state only,
// whose rows the gate never handed out, or one an event named removed).
// An id new to the record under the entry another id was last read under
// was renamed from it, and takes its cut: Core moved the rows with it.
// A removal and a creation under the same entry between two reads gives
// the entry back with its id (helpers/entity_registry.py:1689-1703
// @357c709e39a) and a new modified_at (:290,1778-1810). An id under the
// same entry whose modified_at differs from the one the record held is
// cut at at, as Unheard, unless heard says an event named it since the
// read before: Core fires one for every creation and update
// (:1815-1820, :2247-2262), and the event said what changed. An id the record held no
// modified_at for, new or of a record of version 1, is taken over
// without a cut. unheard is the number of ids so cut.
//
// A text found in text mode that was Secret at the read before is
// Unveiled at at, whether or not an event named the change: the rows until
// then may hold a password (ADR 0049).
//
// at must be taken after the read returned: a removal the read missed
// happened before it, so the cut at at loses none of the predecessor's
// rows; it may cut a few of the successor's, which is the safe side.
func (l *Lineage) Observe(present map[string]Seen, at time.Time, heard map[string]bool) (unheard int, err error) {
	at = at.UTC()
	l.mu.Lock()
	defer l.mu.Unlock()
	next := maps.Clone(l.f.Entries)
	// The entry each id was last read under: an id new to the record under
	// an entry another id held was renamed from it, and takes its cut.
	held := make(map[string]Entry, len(l.f.Entries))
	for id := range l.f.Entries {
		e := l.f.Entries[id]
		if e.EntryID != "" {
			held[e.EntryID] = e
		}
	}
	for id, seen := range present {
		entryID := seen.EntryID
		registered := entryID != ""
		e, ok := next[id]
		switch {
		case !ok:
			e.FirstObserved = at
			if was, renamed := held[entryID]; registered && renamed {
				e.Removed, e.Unheard = was.Removed, was.Unheard
				e.EntryModified = was.EntryModified
				if !heard[id] && changedUnheard(e.EntryModified, seen.Modified) {
					e.Unheard = later(e.Unheard, at)
					unheard++
				}
			}
		case e.Registered != registered,
			registered && e.EntryID != "" && e.EntryID != entryID:
			e.Removed = later(e.Removed, at)
		case registered && !heard[id] && changedUnheard(e.EntryModified, seen.Modified):
			e.Unheard = later(e.Unheard, at)
			unheard++
		}
		if e.Secret && !seen.Secret {
			e.Unveiled = later(e.Unveiled, at)
		}
		e.Secret = seen.Secret
		e.Registered, e.EntryID = registered, entryID
		e.EntryModified = ""
		if registered {
			e.EntryModified = seen.Modified
		}
		next[id] = e
	}
	for id := range next {
		e := next[id]
		if _, ok := present[id]; ok || !e.Registered {
			continue
		}
		e.Registered, e.EntryID, e.EntryModified, e.Removed = false, "", "", later(e.Removed, at)
		next[id] = e
	}
	if maps.Equal(next, l.f.Entries) && !l.dirty {
		return 0, nil
	}
	l.f.Entries = next
	l.dirty = true
	return unheard, l.saveLocked()
}

// changedUnheard is whether a read's modified_at says the entry changed
// since the record held one. A record that held none, a new id or one of
// a record of version 1, takes the value over without a cut; a value read
// as absent where one was held is a change.
func changedUnheard(held, read string) bool {
	return held != "" && held != read
}

// later is the later of two times: a removal recorded is never moved
// back, which would hand a predecessor's rows out again.
func later(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

func (l *Lineage) save() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.saveLocked()
}

// saveLocked writes the record. The caller holds l.mu.
func (l *Lineage) saveLocked() error {
	data, err := json.Marshal(&l.f)
	if err != nil {
		return fmt.Errorf("lineage: encode the record: %w", err)
	}
	if err := datafile.Write(l.path, tempPattern, append(data, '\n')); err != nil {
		return fmt.Errorf("lineage: write the record: %w", err)
	}
	l.dirty = false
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
	if out.Version != fileVersion && out.Version != version2 && out.Version != version1 {
		return nil, fmt.Errorf("the record is of version %d, not %d", out.Version, fileVersion)
	}
	if out.Entries == nil || out.Since.IsZero() {
		return nil, errors.New("the record holds no entries or no time it was begun")
	}
	return &out, nil
}

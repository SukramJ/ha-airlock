// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package snapshot gives a backup of the running App one instant of its
// data directory (ADR 0047). The Supervisor archives the directory file by
// file while the server writes it; the hook it runs before the copy
// writes, beside the live files, a copy of every store and the boundary of
// the audit log at one instant, and the server, when it opens a directory
// that came from a restore, puts that instant back.
//
// A directory the server opened holds the marker file, which the App's
// backup_exclude leaves out of every archive: a directory without it came
// from a restore, or was never opened. The live files themselves stay in
// the archive, so a backup of a stopped App, which runs no hook
// (supervisor/apps/app.py:1787-1788 @e56442f), holds them at rest.
//
// Take runs in a second process beside the server and takes no lock: it
// only reads the live files and writes below Dir, which nothing else
// writes while the server runs. Restore runs in the server, under the
// audit log's lock, before the log is verified.
package snapshot

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/datafile"
)

const (
	// Dir is the snapshot's directory in the data directory.
	Dir = "backup-snapshot"
	// Marker is the file the server writes once it has opened the data
	// directory; the App's backup_exclude names it, and only it.
	Marker = "not-in-a-backup"
	// LogName is the audit log's file in the data directory.
	LogName = "audit.jsonl"
	// options is the Supervisor's file, which it writes at every start
	// (supervisor/apps/app.py:1653 @e56442f): the snapshot leaves it alone.
	options      = "options.json"
	manifestName = "manifest.json"
	// asidePrefix names the directory a restore sets aside what was
	// written after the snapshot's instant in, followed by the boundary's
	// record count.
	asidePrefix   = "set-aside-after-"
	tempPattern   = ".snapshot-*"
	markerPattern = ".marker-*"
	// format is the manifest's format. A boundary in a later segment of the
	// audit log is formatSegments, which a server that knows one file only
	// refuses: it would cut the first segment at the later one's length. A
	// log never rotated keeps the first, so that its backup restores on
	// such a server too.
	format         = 1
	formatSegments = 2
	// attempts bounds the reads of one instant: a store replaced between
	// the first read and the second starts it again.
	attempts = 5
)

// ErrNotOpened is Take on a data directory without the marker: the server
// has not opened it since it was restored, so its files are not an
// instant the server stands behind.
var ErrNotOpened = errors.New("the server has not opened the data directory since it was restored")

// ErrBusy is Take when every attempt saw a store replaced between its
// reads.
var ErrBusy = errors.New("the stores changed during every attempt")

// ErrStanding is Free while a snapshot stands or is being written: a backup
// is under way, or its post hook did not run.
var ErrStanding = errors.New("a backup of the data directory is under way")

// Free says whether no backup is under way: nothing it may still copy is
// to be removed from the data directory while one is.
func Free(dataDir string) error {
	_, err := os.Stat(filepath.Join(dataDir, Dir))
	switch {
	case errors.Is(err, os.ErrNotExist):
		return nil
	case err != nil:
		return fmt.Errorf("look for a backup's snapshot: %w", err)
	}
	return ErrStanding
}

// ErrMismatch is Restore on a snapshot that does not belong to the data
// directory: a file that is not what the manifest says, or an audit log
// that does not hold the boundary. The start is refused; nothing is
// changed.
var ErrMismatch = errors.New("the backup's snapshot does not match the data directory")

// Boundary is the audit log at the snapshot's instant: its length up to
// the last whole line, the records in it and the hash of the last one. Of
// a log in segments (ADR 0054) it is a place in the active one.
type Boundary struct {
	// Segment is the number of the first record of the active segment, left
	// out for the first one; Bytes is the length of that segment's file.
	Segment uint64 `json:"segment,omitempty"`
	Bytes   int64  `json:"bytes"`
	// Records is the number of the last record.
	Records uint64 `json:"records"`
	Head    string `json:"head"`
}

// file is the boundary's segment, relative to the data directory.
func (b Boundary) file() string {
	if b.Segment == 0 {
		return LogName
	}
	return audit.SegmentFile(b.Segment)
}

// File is one store in the snapshot.
type File struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// Manifest is the snapshot's description, written last: a snapshot
// without one is not one.
type Manifest struct {
	Format int       `json:"format"`
	Taken  time.Time `json:"taken"`
	Log    Boundary  `json:"log"`
	Files  []File    `json:"files"`
}

// Origin is where a data directory came from, as its files tell.
type Origin int

const (
	// Opened is a directory the server opened before: the marker stands.
	Opened Origin = iota
	// First is an empty directory, the first start.
	First
	// Snapshot is a directory from a backup of the running App; its
	// snapshot's instant is put back.
	Snapshot
	// AtRest is a directory with records but neither marker nor snapshot:
	// from a backup of the stopped App, or last opened by a version before
	// 0.112.0. Nothing in it tells the two apart, and both are treated as
	// the first.
	AtRest
	// LogBegun is a directory with stores beside an empty audit log, or one
	// from a backup whose snapshot is that: the log was moved aside or
	// removed. What only it held is gone: which grants were revoked, when
	// the directory was restored, and the records the stores name by number.
	LogBegun
)

// Restored is what Restore did.
type Restored struct {
	// Origin is where the directory came from.
	Origin Origin
	// Log is the boundary the audit log was cut back to.
	Log Boundary
	// Aside is the directory, relative to the data directory, that holds
	// what was written after the instant, also by an earlier attempt of the
	// same restore; empty when there is none.
	Aside string
	// TailBytes is how many bytes of the audit log were set aside from the
	// boundary's segment.
	TailBytes int64
	// Segments are the audit log's segments begun after the instant, set
	// aside whole.
	Segments []string
	// Moved are the stores written after the instant, set aside.
	Moved []string
}

// stores reads every file of the data directory the snapshot holds: each
// regular file at its top that is not the audit log, the marker, the
// Supervisor's options or a temp file. Directories, the snapshot's own
// and the set-aside ones, are not entered.
func stores(dataDir string) (map[string][]byte, error) {
	data, _, err := read(dataDir)
	return data, err
}

// read reads the stores as stores does, and the file each was read from:
// a store replaced by a rename is another file, even with the same bytes.
func read(dataDir string) (data map[string][]byte, infos map[string]os.FileInfo, err error) {
	entries, err := os.ReadDir(dataDir)
	if err != nil {
		return nil, nil, fmt.Errorf("list the data directory: %w", err)
	}
	data = map[string][]byte{}
	infos = map[string]os.FileInfo{}
	for _, e := range entries {
		if !held(e) {
			continue
		}
		body, info, err := readFile(filepath.Join(dataDir, e.Name()))
		if errors.Is(err, os.ErrNotExist) {
			// Removed since the listing; the second read sees it gone.
			continue
		}
		if err != nil {
			return nil, nil, fmt.Errorf("read %s: %w", e.Name(), err)
		}
		data[e.Name()], infos[e.Name()] = body, info
	}
	return data, infos, nil
}

func readFile(path string) (body []byte, info os.FileInfo, err error) {
	f, err := os.Open(path) //nolint:gosec // a name the data directory listed
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = f.Close() }()
	if info, err = f.Stat(); err != nil {
		return nil, nil, err
	}
	body, err = io.ReadAll(f)
	return body, info, err
}

// same says whether two reads of the stores saw the same files with the
// same bytes: no store was written in between, also not to its old bytes.
func same(dataA, dataB map[string][]byte, infoA, infoB map[string]os.FileInfo) bool {
	if !maps.EqualFunc(dataA, dataB, bytes.Equal) {
		return false
	}
	for name, a := range infoA {
		b := infoB[name]
		if !os.SameFile(a, b) || !a.ModTime().Equal(b.ModTime()) || a.Size() != b.Size() {
			return false
		}
	}
	return true
}

// sameFile says whether a and b are the same file, or both none.
func sameFile(a, b os.FileInfo) bool {
	return a == nil && b == nil || a != nil && b != nil && os.SameFile(a, b)
}

// held says whether the snapshot holds a directory entry.
func held(e os.DirEntry) bool {
	name := e.Name()
	return e.Type().IsRegular() && !strings.HasPrefix(name, ".") &&
		name != LogName && name != Marker && name != options
}

// segments lists the audit log's later segments and says which is active:
// the number of its first record, zero for the first segment.
// first is the first segment's file, nil where there is none: a removal
// puts another in its place.
func segments(dataDir string) (active uint64, later []audit.Segment, first os.FileInfo, err error) {
	path := filepath.Join(dataDir, LogName)
	if later, err = audit.LaterSegments(path); err != nil {
		return 0, nil, nil, err
	}
	if first, err = os.Stat(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return 0, nil, nil, fmt.Errorf("read the audit log: %w", err)
	}
	if len(later) > 0 {
		active = later[len(later)-1].First
	}
	return active, later, first, nil
}

// boundary reads the audit log's active segment up to its last whole line
// and verifies that prefix. A line in flight, written in part, is left
// out: the instant is before its append. The closed segments are at rest
// and not read.
func boundary(dataDir string, segment uint64) (Boundary, error) {
	b := Boundary{Segment: segment}
	log, err := os.Open(filepath.Join(dataDir, b.file())) //nolint:gosec // the data directory's own log
	if errors.Is(err, os.ErrNotExist) {
		summary, err := audit.Verify(strings.NewReader(""))
		return Boundary{Segment: segment, Records: summary.Last, Head: summary.Head}, err
	}
	if err != nil {
		return Boundary{}, fmt.Errorf("read the audit log: %w", err)
	}
	defer func() { _ = log.Close() }()
	info, err := log.Stat()
	if err != nil {
		return Boundary{}, fmt.Errorf("read the audit log: %w", err)
	}
	end, err := wholeLines(log, info.Size())
	if err != nil {
		return Boundary{}, fmt.Errorf("read the audit log: %w", err)
	}
	summary, err := audit.Verify(io.NewSectionReader(log, 0, end))
	if err != nil {
		return Boundary{}, fmt.Errorf("verify the audit log: %w", err)
	}
	return Boundary{Segment: segment, Bytes: end, Records: summary.Last, Head: summary.Head}, nil
}

// wholeLines is the offset behind the last newline in the first size bytes
// of r, zero without one. It is read from its end in pieces and never held
// whole.
func wholeLines(r io.ReaderAt, size int64) (int64, error) {
	piece := make([]byte, 64<<10)
	for size > 0 {
		n := min(size, int64(len(piece)))
		if _, err := r.ReadAt(piece[:n], size-n); err != nil && !errors.Is(err, io.EOF) {
			return 0, fmt.Errorf("find its last whole line: %w", err)
		}
		if i := bytes.LastIndexByte(piece[:n], '\n'); i >= 0 {
			return size - n + int64(i) + 1, nil
		}
		size -= n
	}
	return 0, nil
}

// Take writes the snapshot of the data directory at one instant: the
// stores are read, then the audit log's boundary, then the stores again,
// and only two reads that agree are written; the instant is the
// boundary's. An audit log that went on in a new segment meanwhile, or
// whose oldest were removed, starts it again, too: the boundary is in the
// active one, and what is archived holds every segment it goes on from.
// The manifest is removed first and written last, so a Take cut short
// leaves no snapshot. It refuses a directory without the marker
// (ErrNotOpened).
func Take(dataDir string, now func() time.Time) (Manifest, error) {
	return take(dataDir, now, func() {})
}

// take is Take with between run after the boundary is read and before the
// stores are read again: a test replaces a store there.
func take(dataDir string, now func() time.Time, between func()) (_ Manifest, failed error) {
	if _, err := os.Stat(filepath.Join(dataDir, Marker)); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Manifest{}, ErrNotOpened
		}
		return Manifest{}, fmt.Errorf("read the marker: %w", err)
	}
	// It is there before the instant is read: a removal of the log's segments
	// that does not see it has written its record by then (Free).
	dir := filepath.Join(dataDir, Dir)
	switch err := os.Mkdir(dir, 0o700); {
	case err == nil:
		defer func() {
			if failed != nil {
				// Only while it is empty: nothing else is ours to take away.
				_ = os.Remove(dir)
			}
		}()
	case !errors.Is(err, os.ErrExist):
		return Manifest{}, fmt.Errorf("make the snapshot's directory: %w", err)
	}
	for range attempts {
		before, beforeInfo, err := read(dataDir)
		if err != nil {
			return Manifest{}, err
		}
		segment, later, first, err := segments(dataDir)
		if err != nil {
			return Manifest{}, err
		}
		log, err := boundary(dataDir, segment)
		if err != nil {
			return Manifest{}, err
		}
		between()
		after, afterInfo, err := read(dataDir)
		if err != nil {
			return Manifest{}, err
		}
		_, still, stillFirst, err := segments(dataDir)
		if err != nil {
			return Manifest{}, err
		}
		if !slices.Equal(still, later) || !sameFile(first, stillFirst) || !same(before, after, beforeInfo, afterInfo) {
			continue
		}
		f := format
		if segment != 0 {
			f = formatSegments
		}
		return write(dataDir, Manifest{Format: f, Taken: now().UTC(), Log: log}, before)
	}
	return Manifest{}, ErrBusy
}

// write puts the stores and then the manifest into the snapshot's
// directory, and removes what an earlier snapshot left there.
func write(dataDir string, m Manifest, files map[string][]byte) (Manifest, error) {
	dir := filepath.Join(dataDir, Dir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return Manifest{}, fmt.Errorf("make the snapshot's directory: %w", err)
	}
	manifestPath := filepath.Join(dir, manifestName)
	if err := datafile.Remove(manifestPath); err != nil {
		return Manifest{}, fmt.Errorf("remove the earlier manifest: %w", err)
	}
	if err := datafile.Sweep(manifestPath, tempPattern); err != nil {
		return Manifest{}, fmt.Errorf("sweep the snapshot's directory: %w", err)
	}
	old, err := os.ReadDir(dir)
	if err != nil {
		return Manifest{}, fmt.Errorf("list the snapshot's directory: %w", err)
	}
	for _, e := range old {
		if _, kept := files[e.Name()]; !kept {
			if err := os.RemoveAll(filepath.Join(dir, e.Name())); err != nil {
				return Manifest{}, fmt.Errorf("remove %s from the earlier snapshot: %w", e.Name(), err)
			}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		data := files[name]
		if err := datafile.Write(filepath.Join(dir, name), tempPattern, data); err != nil {
			return Manifest{}, fmt.Errorf("write %s: %w", name, err)
		}
		m.Files = append(m.Files, File{Name: name, Size: int64(len(data)), SHA256: hashOf(data)})
	}
	body, err := json.Marshal(m)
	if err != nil {
		return Manifest{}, fmt.Errorf("encode the manifest: %w", err)
	}
	if err := datafile.Write(manifestPath, tempPattern, body); err != nil {
		return Manifest{}, fmt.Errorf("write the manifest: %w", err)
	}
	return m, nil
}

// Remove removes the snapshot, its manifest first, so that a removal cut
// short leaves no snapshot. An absent snapshot is no error.
func Remove(dataDir string) error {
	dir := filepath.Join(dataDir, Dir)
	if err := datafile.Remove(filepath.Join(dir, manifestName)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove the manifest: %w", err)
	}
	if err := os.RemoveAll(dir); err != nil {
		return fmt.Errorf("remove the snapshot: %w", err)
	}
	return nil
}

// Mark writes the marker: the server has opened the data directory.
func Mark(dataDir string) error {
	path := filepath.Join(dataDir, Marker)
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	if err := datafile.Write(path, markerPattern, []byte("written by ha-airlock; left out of every backup (ADR 0047)\n")); err != nil {
		return fmt.Errorf("write the marker: %w", err)
	}
	return nil
}

// manifest reads the snapshot's manifest; found is false without one.
func manifest(dataDir string) (Manifest, bool, error) {
	body, err := os.ReadFile(filepath.Join(dataDir, Dir, manifestName)) //nolint:gosec // the data directory's own snapshot
	if errors.Is(err, os.ErrNotExist) {
		return Manifest{}, false, nil
	}
	if err != nil {
		return Manifest{}, false, fmt.Errorf("read the manifest: %w", err)
	}
	var m Manifest
	if err := json.Unmarshal(body, &m); err != nil {
		return Manifest{}, false, fmt.Errorf("%w: the manifest does not decode: %w", ErrMismatch, err)
	}
	if m.Format != format && m.Format != formatSegments {
		return Manifest{}, false, fmt.Errorf("%w: the manifest's format is %d, this server reads up to %d", ErrMismatch, m.Format, formatSegments)
	}
	if (m.Format == formatSegments) != (m.Log.Segment > 1) {
		return Manifest{}, false, fmt.Errorf("%w: a manifest of format %d names segment %d", ErrMismatch, m.Format, m.Log.Segment)
	}
	return m, true, nil
}

// Restore puts the snapshot's instant back when the data directory came
// from a restore: the marker is absent and a manifest is present. log is
// the audit log's first segment, opened and locked by the caller, read from
// its start; the later ones are found beside it.
// Everything after the instant is set aside, never removed or replaced:
// the audit log's bytes past the boundary, the segments begun after it, and
// every live store the
// snapshot does not hold as it is; then the snapshot's stores take their
// places. With the marker present, or without a manifest, nothing is
// changed; Origin says which of the two, and whether the directory without
// a manifest is empty or came from a backup of the stopped App (ADR 0051).
// The exception is an empty log beside stores (LogBegun): the marker goes,
// and the caller settles the directory as a restored one. A snapshot that
// is an empty log beside stores is put back and is LogBegun, too.
//
// Every step can run again: a start cut short in the middle of Restore
// finds the marker still absent and the manifest still present, and ends
// what it began. The caller appends the record of the restore and then
// writes the marker, and removes the snapshot after it.
func Restore(dataDir string, log *os.File) (Restored, error) {
	// What a restore or a marker killed in the middle of its write left at
	// the top of the data directory: the lock is held, so no write of
	// another process is in flight there.
	for _, pattern := range []string{tempPattern, markerPattern} {
		if err := datafile.Sweep(filepath.Join(dataDir, Marker), pattern); err != nil {
			return Restored{}, fmt.Errorf("sweep the data directory: %w", err)
		}
	}
	_, err := os.Stat(filepath.Join(dataDir, Marker))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return Restored{}, fmt.Errorf("read the marker: %w", err)
	}
	opened := err == nil
	later, err := audit.LaterSegments(filepath.Join(dataDir, LogName))
	if err != nil {
		return Restored{}, err
	}
	// A log whose first segment is gone still holds what is in force: only
	// one without any record is begun anew.
	empty, err := audit.Empty(filepath.Join(dataDir, LogName))
	if err != nil {
		return Restored{}, err
	}
	if opened {
		return begun(dataDir, empty)
	}
	m, found, err := manifest(dataDir)
	if err != nil {
		return Restored{}, err
	}
	if !found {
		return unmarked(dataDir, empty)
	}
	files, err := snapshotFiles(dataDir, m)
	if err != nil {
		return Restored{}, err
	}
	if m.Log.Segment != 0 {
		// The boundary is in a later segment: the first holds the lock, and
		// this one is cut.
		if log, err = os.OpenFile(filepath.Join(dataDir, m.Log.file()), os.O_RDWR, 0o600); err != nil { //nolint:gosec // a name built from a number
			return Restored{}, fmt.Errorf("%w: open the segment of the boundary: %w", ErrMismatch, err)
		}
		defer func() { _ = log.Close() }()
	}
	tail, err := tailOf(log, m.Log)
	if err != nil {
		return Restored{}, err
	}
	later = slices.DeleteFunc(later, func(s audit.Segment) bool { return s.First <= m.Log.Segment })
	r := Restored{Origin: Snapshot, Log: m.Log}
	if m.Log.Records == 0 && len(files) > 0 {
		// The log was gone when the snapshot was taken: what is put back is
		// stores beside an empty log.
		r.Origin = LogBegun
	}
	aside := asidePrefix + strconv.FormatUint(m.Log.Records, 10)
	asideDir := filepath.Join(dataDir, aside)
	live, err := stores(dataDir)
	if err != nil {
		return Restored{}, err
	}
	// Every live store the snapshot does not hold as it is, absent from it
	// or another content, was written after the instant: it is set aside
	// before the snapshot's copy takes its place, never overwritten.
	var moved []string
	for _, name := range slices.Sorted(maps.Keys(live)) {
		if held, kept := files[name]; !kept || !bytes.Equal(held, live[name]) {
			moved = append(moved, name)
		}
	}
	if err := setAside(dataDir, aside, filepath.Base(m.Log.file()), tail, moved); err != nil {
		return Restored{}, err
	}
	if r.Segments, err = setSegmentsAside(dataDir, aside, later); err != nil {
		return Restored{}, err
	}
	r.TailBytes = int64(len(tail))
	r.Moved = moved
	if _, err := os.Stat(asideDir); err == nil {
		r.Aside = aside
	}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if err := datafile.Write(filepath.Join(dataDir, name), tempPattern, files[name]); err != nil {
			return Restored{}, fmt.Errorf("put %s back: %w", name, err)
		}
	}
	if err := cutAt(log, m.Log.Bytes); err != nil {
		return Restored{}, err
	}
	return r, nil
}

// cutAt cuts the file of the audit log at size and rewinds it.
func cutAt(log *os.File, size int64) error {
	if err := log.Truncate(size); err != nil {
		return fmt.Errorf("cut the audit log back to the snapshot: %w", err)
	}
	if err := log.Sync(); err != nil {
		return fmt.Errorf("sync the audit log: %w", err)
	}
	if _, err := log.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("rewind the audit log: %w", err)
	}
	return nil
}

// unmarked tells what a directory with neither marker nor snapshot is, by
// whether its audit log is empty and its stores.
func unmarked(dataDir string, empty bool) (Restored, error) {
	if !empty {
		return Restored{Origin: AtRest}, nil
	}
	live, err := stores(dataDir)
	if err != nil {
		return Restored{}, err
	}
	if len(live) > 0 {
		return Restored{Origin: LogBegun}, nil
	}
	return Restored{Origin: First}, nil
}

// begun tells a directory the server opened before from one whose audit
// log was taken away since: every store is written after a record, so
// stores beside an empty log mean that it once held some. The marker is
// then removed, so that a start cut short before the caller has settled
// this finds the directory unmarked and does it again; a snapshot left
// beside the marker goes first, because without the marker the next start
// would hold the empty log against it.
func begun(dataDir string, empty bool) (Restored, error) {
	if !empty {
		return Restored{}, nil
	}
	live, err := stores(dataDir)
	if err != nil {
		return Restored{}, err
	}
	if len(live) == 0 {
		return Restored{}, nil
	}
	if err := Remove(dataDir); err != nil {
		return Restored{}, err
	}
	if err := datafile.Remove(filepath.Join(dataDir, Marker)); err != nil {
		return Restored{}, fmt.Errorf("remove the marker: %w", err)
	}
	return Restored{Origin: LogBegun}, nil
}

// setAside puts what was written after the snapshot's instant into the
// folder aside: the tail of the boundary's segment, under its file name,
// and the live stores in moved.
func setAside(dataDir, aside, segment string, tail []byte, moved []string) error {
	asideDir := filepath.Join(dataDir, aside)
	if len(tail) > 0 || len(moved) > 0 {
		if err := os.MkdirAll(asideDir, 0o700); err != nil {
			return fmt.Errorf("make %s: %w", aside, err)
		}
	}
	// Nothing set aside is ever replaced: an attempt after one cut short
	// finds the log already cut, and what it finds past the boundary, the
	// record of the first attempt's restore, goes under a free name beside
	// the first attempt's tail.
	if len(tail) > 0 {
		name, err := freeName(asideDir, segment)
		if err != nil {
			return err
		}
		if err := datafile.Write(filepath.Join(asideDir, name), tempPattern, tail); err != nil {
			return fmt.Errorf("set the audit log's tail aside: %w", err)
		}
	}
	for _, name := range moved {
		to, err := freeName(asideDir, name)
		if err != nil {
			return err
		}
		if err := os.Rename(filepath.Join(dataDir, name), filepath.Join(asideDir, to)); err != nil {
			return fmt.Errorf("set %s aside: %w", name, err)
		}
	}
	if len(moved) > 0 {
		if err := datafile.SyncDir(asideDir); err != nil {
			return fmt.Errorf("sync %s: %w", aside, err)
		}
		if err := datafile.SyncDir(dataDir); err != nil {
			return fmt.Errorf("sync the data directory: %w", err)
		}
	}
	return nil
}

// setSegmentsAside moves the audit log's segments begun after the instant
// into the folder aside, the newest first: cut short, what is left is
// still a log without a gap, and the next attempt moves the rest.
func setSegmentsAside(dataDir, aside string, later []audit.Segment) ([]string, error) {
	if len(later) == 0 {
		return nil, nil
	}
	asideDir := filepath.Join(dataDir, aside)
	if err := os.MkdirAll(asideDir, 0o700); err != nil {
		return nil, fmt.Errorf("make %s: %w", aside, err)
	}
	var names []string
	for _, s := range slices.Backward(later) {
		name := filepath.Base(s.Path)
		to, err := freeName(asideDir, name)
		if err != nil {
			return nil, err
		}
		if err := os.Rename(s.Path, filepath.Join(asideDir, to)); err != nil {
			return nil, fmt.Errorf("set the segment %s aside: %w", name, err)
		}
		names = append(names, name)
	}
	slices.Reverse(names)
	for _, dir := range []string{asideDir, filepath.Join(dataDir, audit.SegmentsDir), dataDir} {
		if err := datafile.SyncDir(dir); err != nil {
			return nil, fmt.Errorf("sync %s: %w", filepath.Base(dir), err)
		}
	}
	return names, nil
}

// snapshotFiles reads the snapshot's stores and checks each against the
// manifest; a file missing or changed refuses the restore. A file in the
// snapshot's folder the manifest does not name is not read.
func snapshotFiles(dataDir string, m Manifest) (map[string][]byte, error) {
	dir := filepath.Join(dataDir, Dir)
	files := make(map[string][]byte, len(m.Files))
	for _, f := range m.Files {
		if f.Name != filepath.Base(f.Name) || strings.HasPrefix(f.Name, ".") || f.Name == LogName || f.Name == Marker || f.Name == options {
			return nil, fmt.Errorf("%w: the manifest names %q", ErrMismatch, f.Name)
		}
		data, err := os.ReadFile(filepath.Join(dir, f.Name)) //nolint:gosec // a name checked to be a plain one
		if err != nil {
			return nil, fmt.Errorf("%w: read %s: %w", ErrMismatch, f.Name, err)
		}
		if int64(len(data)) != f.Size || hashOf(data) != f.SHA256 {
			return nil, fmt.Errorf("%w: %s is not the file the manifest names", ErrMismatch, f.Name)
		}
		files[f.Name] = data
	}
	return files, nil
}

// tailOf checks that log holds the boundary and returns what stands behind
// it.
func tailOf(log *os.File, b Boundary) ([]byte, error) {
	info, err := log.Stat()
	if err != nil {
		return nil, fmt.Errorf("read the audit log: %w", err)
	}
	if err := holds(log, info.Size(), b); err != nil {
		return nil, err
	}
	tail, err := io.ReadAll(io.NewSectionReader(log, b.Bytes, info.Size()-b.Bytes))
	if err != nil {
		return nil, fmt.Errorf("read the audit log past the snapshot: %w", err)
	}
	return tail, nil
}

// holds checks that the audit log's content begins with the boundary: as
// long, its lines up to there verify, as many as the manifest says, the
// last with the manifest's hash.
func holds(log io.ReaderAt, size int64, b Boundary) error {
	if b.Bytes < 0 || size < b.Bytes {
		return fmt.Errorf("%w: the audit log holds %d bytes, the snapshot's boundary is at %d", ErrMismatch, size, b.Bytes)
	}
	summary, err := audit.Verify(io.NewSectionReader(log, 0, b.Bytes))
	if err != nil {
		return fmt.Errorf("%w: the audit log up to the boundary: %w", ErrMismatch, err)
	}
	if summary.First > 1 && summary.First != b.Segment {
		return fmt.Errorf("%w: the segment of the boundary begins at record %d, the snapshot names %d", ErrMismatch, summary.First, b.Segment)
	}
	if summary.Last != b.Records || summary.Head != b.Head {
		return fmt.Errorf("%w: the audit log up to the boundary ends at record %d with head %s, the snapshot names %d with head %s",
			ErrMismatch, summary.Last, summary.Head, b.Records, b.Head)
	}
	return nil
}

// freeName is name, or name followed by ".2", ".3" and so on, the first
// that dir does not hold: what is set aside is never replaced.
func freeName(dir, name string) (string, error) {
	for i := 1; ; i++ {
		candidate := name
		if i > 1 {
			candidate = name + "." + strconv.Itoa(i)
		}
		_, err := os.Lstat(filepath.Join(dir, candidate))
		if errors.Is(err, os.ErrNotExist) {
			return candidate, nil
		}
		if err != nil {
			return "", fmt.Errorf("look for a free name for %s: %w", name, err)
		}
	}
}

func hashOf(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// Event is the audit record's event of a data directory that came from a
// backup.
const Event = "data_restored"

// Ending is what a restore's record says of the approvals in the folder:
// the start that wrote it ends them all (ADR 0051). Versions before wrote
// the record without it and ended none.
type Ending struct {
	EndsGrants bool `json:"ends_grants"`
	// LogBegun says that no backup was found but an audit log begun anew
	// beside the stores: the restores the earlier log held are not known.
	LogBegun bool `json:"log_begun,omitempty"`
}

// Result says what a restore did, for its audit record: the boundary and
// what was set aside, never a file's content.
func (r Restored) Result() string {
	if r.Origin == AtRest {
		return "the data directory holds no marker: it came from a backup of the stopped App, was last opened by a version before 0.112.0, or a start after a restore was cut short; nothing is put back"
	}
	var b strings.Builder
	if r.Origin == LogBegun {
		b.WriteString("the data directory holds stores of an earlier audit log, which was moved aside or removed, and this one is begun anew; what only the earlier log held is gone")
		if r.Aside == "" {
			return b.String()
		}
	} else {
		fmt.Fprintf(&b, "restored from a backup: the data directory is put back to its snapshot at record %d", r.Log.Records)
		if r.Aside == "" {
			b.WriteString("; nothing was written after it")
			return b.String()
		}
	}
	fmt.Fprintf(&b, "; set aside in %s: ", r.Aside)
	var parts []string
	if r.TailBytes > 0 {
		parts = append(parts, fmt.Sprintf("%d bytes of the audit log written after it", r.TailBytes))
	}
	if len(r.Segments) > 0 {
		parts = append(parts, "the audit log's segments begun after it ("+strings.Join(r.Segments, ", ")+")")
	}
	if len(r.Moved) > 0 {
		parts = append(parts, "the files written after it ("+strings.Join(r.Moved, ", ")+")")
	}
	if len(parts) == 0 {
		parts = append(parts, "what an earlier start set aside")
	}
	b.WriteString(strings.Join(parts, " and "))
	return b.String()
}

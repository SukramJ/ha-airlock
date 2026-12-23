// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package snapshot

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
)

// opened is a data directory the server opened: a log of n records, a
// store and the marker.
func opened(t *testing.T, n int) string {
	t.Helper()
	dir := t.TempDir()
	log, err := audit.Open(filepath.Join(dir, LogName))
	if err != nil {
		t.Fatal(err)
	}
	for range n {
		if _, err := log.Append(context.Background(), audit.Entry{Event: "test"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "rules.json"), []byte(`{"v":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Mark(dir); err != nil {
		t.Fatal(err)
	}
	return dir
}

// A store replaced between the first read and the second starts the
// instant again: the snapshot holds the store as it stood at the boundary
// of the attempt whose reads agree, never one read before a change.
func TestASnapshotCutByAStoreWriteIsTakenAgain(t *testing.T) {
	t.Parallel()
	dir := opened(t, 2)
	calls := 0
	m, err := take(dir, time.Now, func() {
		calls++
		if calls == 1 {
			if err := os.WriteFile(filepath.Join(dir, "rules.json"), []byte(`{"v":2}`), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	held, err := os.ReadFile(filepath.Join(dir, Dir, "rules.json")) //nolint:gosec // the test's own directory
	if err != nil {
		t.Fatal(err)
	}
	if string(held) != `{"v":2}` || calls != 2 {
		t.Fatalf("snapshot holds %s after %d attempts, want the store after the change, taken again", held, calls)
	}
	if m.Log.Records != 2 {
		t.Fatalf("boundary at %d records, want 2", m.Log.Records)
	}
}

// Stores that change during every attempt give no snapshot.
func TestASnapshotOfStoresThatNeverHoldStillFails(t *testing.T) {
	t.Parallel()
	dir := opened(t, 1)
	n := 0
	_, err := take(dir, time.Now, func() {
		n++
		if err := os.WriteFile(filepath.Join(dir, "rules.json"), []byte{byte('0' + n)}, 0o600); err != nil {
			t.Fatal(err)
		}
	})
	if !errors.Is(err, ErrBusy) {
		t.Fatalf("take: %v, want ErrBusy", err)
	}
	if _, found, _ := manifest(dir); found {
		t.Fatal("a failed snapshot left a manifest")
	}
}

// A directory without the marker, one the server has not opened since its
// restore, gives no snapshot.
func TestASnapshotOfADirectoryNotOpenedIsRefused(t *testing.T) {
	t.Parallel()
	dir := opened(t, 1)
	if err := os.Remove(filepath.Join(dir, Marker)); err != nil {
		t.Fatal(err)
	}
	if _, err := Take(dir, time.Now); !errors.Is(err, ErrNotOpened) {
		t.Fatalf("take: %v, want ErrNotOpened", err)
	}
}

// A line in flight, its bytes in part in the file, is not in the
// boundary: the instant is before its append.
func TestTheBoundaryEndsAtTheLastWholeLine(t *testing.T) {
	t.Parallel()
	dir := opened(t, 3)
	path := filepath.Join(dir, LogName)
	whole, err := os.ReadFile(path) //nolint:gosec // the test's own directory
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(whole, `{"hash":"ab`...), 0o600); err != nil {
		t.Fatal(err)
	}
	m, err := Take(dir, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	if m.Log.Records != 3 || m.Log.Bytes != int64(len(whole)) {
		t.Fatalf("boundary %+v, want 3 records and %d bytes", m.Log, len(whole))
	}
}

// restoreOpen runs Restore as the server does, on the locked log.
func restoreOpen(t *testing.T, dir string) (Restored, error) {
	t.Helper()
	var r Restored
	log, err := audit.Open(filepath.Join(dir, LogName), audit.WithRestore(func(f *os.File) error {
		var err error
		r, err = Restore(dir, f)
		return err
	}))
	if err == nil {
		_ = log.Close()
	}
	return r, err
}

// A snapshot whose files are not those its manifest names is not put
// back, and the start is refused with the log untouched.
func TestASnapshotThatIsNotItsManifestIsNotPutBack(t *testing.T) {
	t.Parallel()
	dir := opened(t, 2)
	if _, err := Take(dir, time.Now); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, Dir, "rules.json"), []byte(`{"v":9}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, Marker)); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(filepath.Join(dir, LogName)) //nolint:gosec // the test's own directory
	if err != nil {
		t.Fatal(err)
	}
	if _, err := restoreOpen(t, dir); !errors.Is(err, ErrMismatch) {
		t.Fatalf("open: %v, want ErrMismatch", err)
	}
	after, err := os.ReadFile(filepath.Join(dir, LogName)) //nolint:gosec // the test's own directory
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("a refused restore changed the audit log")
	}
}

// A log that does not hold the snapshot's boundary, shorter than it or
// another chain, is not cut.
func TestALogWithoutTheBoundaryIsNotCut(t *testing.T) {
	t.Parallel()
	dir := opened(t, 2)
	if _, err := Take(dir, time.Now); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, Marker)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, LogName), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := restoreOpen(t, dir); !errors.Is(err, ErrMismatch) {
		t.Fatalf("open: %v, want ErrMismatch", err)
	}
}

// A restore cut short after it set the tail aside and cut the log runs
// again to the same end, and the tail it set aside stays.
func TestARestoreCutShortRunsAgain(t *testing.T) {
	t.Parallel()
	dir := opened(t, 2)
	if _, err := Take(dir, time.Now); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, LogName)
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600) //nolint:gosec // the test's own directory
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("cut"); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	if err := os.Remove(filepath.Join(dir, Marker)); err != nil {
		t.Fatal(err)
	}
	first, err := restoreOpen(t, dir)
	if err != nil || first.TailBytes != 3 {
		t.Fatalf("first restore: %+v, %v", first, err)
	}
	second, err := restoreOpen(t, dir)
	if err != nil || second.Origin != Snapshot || second.TailBytes != 0 {
		t.Fatalf("second restore: %+v, %v", second, err)
	}
	kept, err := os.ReadFile(filepath.Join(dir, first.Aside, LogName)) //nolint:gosec // the test's own directory
	if err != nil || string(kept) != "cut" {
		t.Fatalf("the tail set aside: %q, %v", kept, err)
	}
}

// A start cut short after it recorded the restore and before it wrote the
// marker runs the restore again: the record past the boundary is set aside
// beside the first attempt's tail, which stays as it was.
func TestARestoreCutShortAfterItsRecordKeepsTheTail(t *testing.T) {
	t.Parallel()
	dir := opened(t, 2)
	if _, err := Take(dir, time.Now); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, LogName)
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600) //nolint:gosec // the test's own directory
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("cut"); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	if err := os.Remove(filepath.Join(dir, Marker)); err != nil {
		t.Fatal(err)
	}
	first, err := restoreOpen(t, dir)
	if err != nil {
		t.Fatal(err)
	}
	log, err := audit.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := log.Append(context.Background(), audit.Entry{Event: Event}); err != nil {
		t.Fatal(err)
	}
	_ = log.Close()
	second, err := restoreOpen(t, dir)
	if err != nil || second.Aside != first.Aside || second.TailBytes == 0 {
		t.Fatalf("second restore: %+v, %v", second, err)
	}
	kept, err := os.ReadFile(filepath.Join(dir, first.Aside, LogName)) //nolint:gosec // the test's own directory
	if err != nil || string(kept) != "cut" {
		t.Fatalf("the first attempt's tail: %q, %v", kept, err)
	}
	record, err := os.ReadFile(filepath.Join(dir, first.Aside, LogName+".2")) //nolint:gosec // the test's own directory
	if err != nil || !bytes.Contains(record, []byte(Event)) {
		t.Fatalf("the first attempt's record set aside: %q, %v", record, err)
	}
}

// A store the snapshot holds, written again after it, is set aside before
// the snapshot's copy takes its place.
func TestAStoreChangedAfterTheSnapshotIsSetAside(t *testing.T) {
	t.Parallel()
	dir := opened(t, 1)
	if _, err := Take(dir, time.Now); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "rules.json"), []byte(`{"v":2}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, Marker)); err != nil {
		t.Fatal(err)
	}
	r, err := restoreOpen(t, dir)
	if err != nil {
		t.Fatal(err)
	}
	live, _ := os.ReadFile(filepath.Join(dir, "rules.json"))           //nolint:gosec // the test's own directory
	aside, _ := os.ReadFile(filepath.Join(dir, r.Aside, "rules.json")) //nolint:gosec // the test's own directory
	if string(live) != `{"v":1}` || string(aside) != `{"v":2}` {
		t.Fatalf("live %q, set aside %q (in %q); want the snapshot's and the later one", live, aside, r.Aside)
	}
}

// A store replaced by a rename between the reads, even with the bytes it
// had, starts the instant again: another write may have come between.
func TestASnapshotCutByAStoreRewrittenToItsBytesIsTakenAgain(t *testing.T) {
	t.Parallel()
	dir := opened(t, 1)
	calls := 0
	if _, err := take(dir, time.Now, func() {
		calls++
		if calls == 1 {
			tmp := filepath.Join(dir, ".rules-tmp")
			if err := os.WriteFile(tmp, []byte(`{"v":1}`), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(tmp, filepath.Join(dir, "rules.json")); err != nil {
				t.Fatal(err)
			}
		}
	}); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("%d attempts, want the instant taken again after the rename", calls)
	}
}

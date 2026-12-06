// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package datafile

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func dirNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path) //nolint:gosec // the test's own temp directory
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// replaceSyncDir swaps syncDir for fake for the test's duration.
func replaceSyncDir(t *testing.T, fake func(string) error) {
	t.Helper()
	orig := syncDir
	syncDir = fake
	t.Cleanup(func() { syncDir = orig })
}

func TestAStoreWriteIsSyncedAndLeavesNoTempFile(t *testing.T) {
	t.Run("written and replaced", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "x.json")
		if err := Write(path, ".x-*", []byte("v1")); err != nil {
			t.Fatalf("Write: %v", err)
		}
		if got := readFile(t, path); got != "v1" {
			t.Fatalf("content = %q, want %q", got, "v1")
		}
		fi, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if mode := fi.Mode().Perm(); mode != 0o600 {
			t.Fatalf("mode = %o, want 600", mode)
		}
		if names := dirNames(t, dir); !slices.Equal(names, []string{"x.json"}) {
			t.Fatalf("directory holds %v, want only x.json", names)
		}
		if err := Write(path, ".x-*", []byte("v2")); err != nil {
			t.Fatalf("second Write: %v", err)
		}
		if got := readFile(t, path); got != "v2" {
			t.Fatalf("content after second Write = %q, want %q", got, "v2")
		}
		if names := dirNames(t, dir); !slices.Equal(names, []string{"x.json"}) {
			t.Fatalf("directory holds %v after second Write, want only x.json", names)
		}
	})

	t.Run("a failed rename leaves no temp file and the target intact", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "x.json")
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
		inside := filepath.Join(path, "keep")
		if err := os.WriteFile(inside, []byte("kept"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := Write(path, ".x-*", []byte("v1")); err == nil {
			t.Fatal("Write onto a non-empty directory returned nil")
		}
		if names := dirNames(t, dir); !slices.Equal(names, []string{"x.json"}) {
			t.Fatalf("directory holds %v, want only x.json (no temp file)", names)
		}
		if got := readFile(t, inside); got != "kept" {
			t.Fatalf("file inside the directory at path = %q, want %q", got, "kept")
		}
	})

	t.Run("a write that fails before the rename leaves the old content", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root writes into a read-only directory")
		}
		dir := t.TempDir()
		path := filepath.Join(dir, "x.json")
		if err := Write(path, ".x-*", []byte("v1")); err != nil {
			t.Fatalf("Write: %v", err)
		}
		if err := os.Chmod(dir, 0o500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
		if err := Write(path, ".x-*", []byte("v2")); err == nil {
			t.Fatal("Write into a read-only directory returned nil")
		}
		if got := readFile(t, path); got != "v1" {
			t.Fatalf("content = %q, want the old %q", got, "v1")
		}
		if names := dirNames(t, dir); !slices.Equal(names, []string{"x.json"}) {
			t.Fatalf("directory holds %v, want only x.json", names)
		}
	})
}

func TestAStoreWriteSyncsItsDirectoryAfterTheRename(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "x.json")
	if err := Write(path, ".x-*", []byte("v1")); err != nil {
		t.Fatalf("Write: %v", err)
	}
	var calls []string
	var seen string
	sentinel := errors.New("sync failed")
	replaceSyncDir(t, func(d string) error {
		calls = append(calls, d)
		b, err := os.ReadFile(path) //nolint:gosec // the test's own temp directory
		if err != nil {
			t.Errorf("reading x.json inside syncDir: %v", err)
		}
		seen = string(b)
		return sentinel
	})
	err := Write(path, ".x-*", []byte("v2"))
	if !errors.Is(err, sentinel) {
		t.Fatalf("Write returned %v, want the directory sync's error", err)
	}
	if !slices.Equal(calls, []string{dir}) {
		t.Fatalf("syncDir calls = %v, want exactly one on %q", calls, dir)
	}
	if seen != "v2" {
		t.Fatalf("x.json held %q when the directory was synced, want the new %q", seen, "v2")
	}
}

func TestARemoveSyncsItsDirectory(t *testing.T) {
	for _, present := range []bool{true, false} {
		name := "absent file"
		if present {
			name = "present file"
		}
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "x.json")
			if present {
				if err := os.WriteFile(path, []byte("v1"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			var calls []string
			replaceSyncDir(t, func(d string) error {
				calls = append(calls, d)
				if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
					t.Errorf("x.json still there when the directory was synced: %v", err)
				}
				return nil
			})
			if err := Remove(path); err != nil {
				t.Fatalf("Remove: %v", err)
			}
			if !slices.Equal(calls, []string{dir}) {
				t.Fatalf("syncDir calls = %v, want exactly one on %q", calls, dir)
			}
		})
	}
}

func TestASweepRemovesOnlyWhatAKilledWriteLeft(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "x.json")
	for _, f := range []string{".x-123", ".x-backup", ".x-", "x.json"} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte(f), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, ".x-456"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := Sweep(path, ".x-*"); err != nil {
		t.Fatalf("Sweep: %v", err)
	}
	want := []string{".x-", ".x-456", ".x-backup", "x.json"}
	if names := dirNames(t, dir); !slices.Equal(names, want) {
		t.Fatalf("directory holds %v after Sweep, want %v", names, want)
	}

	for _, bad := range []string{".x", "*.x", ""} {
		if err := Sweep(path, bad); err == nil {
			t.Errorf("Sweep with pattern %q returned nil", bad)
		}
	}
}

// A store whose directory does not exist yet has no leftover; its own
// read or write reports the missing directory.
func TestASweepOfAMissingDirectoryFindsNothing(t *testing.T) {
	if err := Sweep(filepath.Join(t.TempDir(), "missing", "x.json"), ".x-*"); err != nil {
		t.Fatalf("Sweep: %v", err)
	}
}

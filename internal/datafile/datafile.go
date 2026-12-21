// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package datafile writes the files of the data directory so that each is
// complete or unchanged, and so that a completed write is on the disk
// before the caller goes on: the file is synced before it is renamed into
// place and the directory is synced after it.
//
// The package takes no lock. Every caller writes below the data
// directory's lock, the audit log's (ADR 0013, ADR 0014): Sweep run by a
// second process would remove the first one's temp file between its
// creation and its rename. The one exception is the backup hook, which
// writes beside the server without the lock, in its own folder only,
// which no store is in and Sweep of the data directory does not enter
// (ADR 0047).
package datafile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// syncDir syncs a directory, so that a rename or a removal in it is
// durable. A variable so that a test sees it called.
var syncDir = func(dir string) error {
	d, err := os.Open(dir) //nolint:gosec // the caller's own data directory
	if err != nil {
		return err
	}
	if err := d.Sync(); err != nil {
		_ = d.Close()
		return err
	}
	return d.Close()
}

// Write replaces path with data. The temp file is created from pattern in
// path's directory (pattern as for os.CreateTemp, its "*" last), made
// 0600, written, synced, closed and renamed onto path; then the directory
// is synced. On an error before the rename, path is unchanged and the
// temp file is removed.
func Write(path, pattern string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, pattern)
	if err != nil {
		return err
	}
	renamed := false
	defer func() {
		if !renamed {
			_ = os.Remove(tmp.Name())
		}
	}()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return err
	}
	renamed = true
	return syncDir(dir)
}

// SyncDir syncs dir, so that a rename or a removal in it is durable.
func SyncDir(dir string) error {
	return syncDir(dir)
}

// Remove removes path, an absent path included, and syncs its directory.
func Remove(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return syncDir(filepath.Dir(path))
}

// Sweep removes what a killed Write left in path's directory: the names
// that are pattern's prefix followed by decimal digits only, which is the
// suffix os.CreateTemp appends. Any other name is kept, so a file of the
// owner's beside the store (a backup they named) survives.
func Sweep(path, pattern string) error {
	prefix, suffix, ok := strings.Cut(pattern, "*")
	if !ok || suffix != "" || prefix == "" {
		return fmt.Errorf("datafile: sweep pattern %q is not a prefix followed by \"*\"", pattern)
	}
	dir := filepath.Dir(path)
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		// A directory that does not exist holds no leftover; the store's
		// own read or write reports the missing directory.
		return nil
	}
	if err != nil {
		return err
	}
	removed := false
	for _, e := range entries {
		rest, found := strings.CutPrefix(e.Name(), prefix)
		if !found || !allDigits(rest) || e.IsDir() {
			continue
		}
		if err := os.Remove(filepath.Join(dir, e.Name())); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		removed = true
	}
	if !removed {
		return nil
	}
	return syncDir(dir)
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

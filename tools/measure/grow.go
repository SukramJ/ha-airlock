// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/snapshot"
)

// fillerSize is about what a tool call's record takes with the arguments
// of a changed automation; the smaller it is, the longer the growing takes,
// one sync a record.
const fillerSize = 4 << 10

// growLog returns the App's data with an audit log longer by size bytes in
// its last file, and the snapshot a backup of it would hold.
func growLog(ctx context.Context, files map[string][]byte, size int64) (map[string][]byte, error) {
	dir, err := os.MkdirTemp("", "airlock-grow-")
	if err != nil {
		return nil, fmt.Errorf("work directory: %w", err)
	}
	// It holds the App's credentials.
	defer func() { _ = os.RemoveAll(dir) }()
	for name, body := range files {
		if strings.HasPrefix(name, snapshot.Dir+"/") {
			continue
		}
		if !filepath.IsLocal(name) {
			return nil, fmt.Errorf("the backup names a file outside the data directory: %q", name)
		}
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return nil, fmt.Errorf("lay the data out: %w", err)
		}
		if err := os.WriteFile(path, body, 0o600); err != nil {
			return nil, fmt.Errorf("lay the data out: %w", err)
		}
	}
	if err := fill(ctx, filepath.Join(dir, snapshot.LogName), size); err != nil {
		return nil, err
	}
	if err := snapshot.Mark(dir); err != nil {
		return nil, fmt.Errorf("mark the data: %w", err)
	}
	if _, err := snapshot.Take(dir, time.Now); err != nil {
		return nil, fmt.Errorf("take the snapshot: %w", err)
	}
	if err := os.Remove(filepath.Join(dir, snapshot.Marker)); err != nil {
		return nil, fmt.Errorf("take the marker away: %w", err)
	}
	return collect(dir)
}

// fill appends records to the log at path until it is longer by size.
func fill(ctx context.Context, path string, size int64) (err error) {
	log, err := audit.Open(path, audit.WithSegmentBytes(math.MaxInt64))
	if err != nil {
		return fmt.Errorf("open the backup's audit log: %w", err)
	}
	defer func() { err = errors.Join(err, log.Close()) }()
	args, err := json.Marshal(map[string]string{"filler": strings.Repeat("0123456789abcdef", fillerSize/16)})
	if err != nil {
		return fmt.Errorf("encode the filler: %w", err)
	}
	for written := int64(0); written < size; written += fillerSize {
		if _, err := log.Append(ctx, audit.Entry{Event: "tool_call", Client: "measure-grow", Tool: "states_get", Decision: "deny", Arguments: args}); err != nil {
			return fmt.Errorf("grow the audit log: %w", err)
		}
	}
	return nil
}

// collect reads every file below dir.
func collect(dir string) (map[string][]byte, error) {
	files := map[string][]byte{}
	err := filepath.WalkDir(dir, func(path string, e fs.DirEntry, err error) error {
		if err != nil || !e.Type().IsRegular() {
			return err
		}
		body, err := os.ReadFile(path) //nolint:gosec // a file laid out above
		if err != nil {
			return err
		}
		name, err := filepath.Rel(dir, path)
		files[filepath.ToSlash(name)] = body
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("read the grown data: %w", err)
	}
	return files, nil
}

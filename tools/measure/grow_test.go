// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/snapshot"
)

// The grown log is one longer file that verifies, and a restore of the data
// sets nothing of it aside.
func TestAGrownLogVerifiesAndIsRestoredWhole(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	log, err := audit.Open(filepath.Join(dir, snapshot.LogName))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := log.Append(context.Background(), audit.Entry{Event: "tool_call"}); err != nil {
		t.Fatal(err)
	}
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}
	files, err := collect(dir)
	if err != nil {
		t.Fatal(err)
	}
	files["rules.json"] = []byte(`{"version":1,"rules":[]}`)
	files[snapshot.Dir+"/manifest.json"] = []byte("of the shorter log")

	const size = 1 << 20
	grown, err := growLog(context.Background(), files, size)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(grown[snapshot.LogName]); n < size || grown["audit/"] != nil {
		t.Errorf("the log is %d bytes", n)
	}
	restored := t.TempDir()
	for name, body := range grown {
		path := filepath.Join(restored, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, body, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(restored, snapshot.LogName)
	file, err := os.OpenFile(path, os.O_RDWR, 0o600) //nolint:gosec // test file below t.TempDir
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	if _, err := snapshot.Restore(restored, file); err != nil {
		t.Fatalf("restore: %v", err)
	}
	if after, err := os.Stat(path); err != nil || after.Size() != int64(len(grown[snapshot.LogName])) {
		t.Errorf("the restore cut the log: %v", err)
	}
	if whole, err := audit.VerifyLog(context.Background(), path); err != nil || whole.Segments != 1 {
		t.Errorf("verify: %+v, %v", whole, err)
	}
}

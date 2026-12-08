// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// builtHelper is cmd/ha-airlock-secrets built for this test run: the
// servers the tests start search for a secrets.yaml through the program
// the image ships, as the App does, not through a stand-in. TestMain sets
// it once before any test runs and removes it after the last.
var builtHelper string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "ha-airlock-secrets")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	builtHelper = filepath.Join(dir, "ha-airlock-secrets")
	build := exec.Command("go", "build", "-o", builtHelper, "../ha-airlock-secrets")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "build the helper: %v\n%s", err, out)
		_ = os.RemoveAll(dir)
		os.Exit(1)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

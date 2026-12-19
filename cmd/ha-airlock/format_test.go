// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/audit"
)

// appendNewerLine appends to the log at path a line of format 2 whose
// chain and hash hold: a line a newer ha-airlock wrote.
func appendNewerLine(t *testing.T, path string) {
	t.Helper()
	summary, err := audit.VerifyFile(path)
	if err != nil {
		t.Fatalf("verify before: %v", err)
	}
	entry := `{"v":2,"seq":` + strconv.FormatUint(summary.Records+1, 10) + `,"prev":"` + summary.Head +
		`","time":"2026-12-19T18:00:09Z","event":"tool_call"}`
	sum := sha256.Sum256([]byte(entry))
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600) //nolint:gosec // test file below t.TempDir
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := file.WriteString(`{"hash":"` + hex.EncodeToString(sum[:]) + `","entry":` + entry + "}\n"); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
}

// "audit verify" on a log a newer ha-airlock wrote exits with a status of
// its own, not the status of a broken chain (ADR 0037). The control is
// TestAuditVerifyCommandFailsOnAChangedLog: a changed line exits failed.
func TestAuditVerifyCommandTellsANewerLogFromABrokenOne(t *testing.T) {
	t.Parallel()
	path := writeAuditLog(t)
	appendNewerLine(t, path)
	var out bytes.Buffer

	code := run(context.Background(), []string{"audit", "verify", path}, environment{}, &out)

	if code != exitNewer {
		t.Fatalf("exit code = %d, want %d; output:\n%s", code, exitNewer, out.String())
	}
	if !strings.Contains(out.String(), "audit log holds lines of a newer format") || !strings.Contains(out.String(), "records_checked=2") {
		t.Fatalf("output does not name the newer format:\n%s", out.String())
	}
}

// The server as main builds it does not start on a log a newer ha-airlock
// wrote, says so, and leaves the log as it found it: appending would put
// lines of format 1 after a line of format 2 (ADR 0037).
func TestServedServerDoesNotStartOnANewerLog(t *testing.T) {
	t.Parallel()
	var code int
	var before []byte
	r := launch(t, launchSpec{exited: &code, prepare: func(r *running) {
		path := filepath.Join(r.dataDir, "audit.jsonl")
		written := writeAuditLog(t)
		data, err := os.ReadFile(written) //nolint:gosec // test file below t.TempDir
		if err != nil {
			t.Fatalf("read: %v", err)
		}
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatalf("write: %v", err)
		}
		appendNewerLine(t, path)
		if before, err = os.ReadFile(path); err != nil { //nolint:gosec // test file below t.TempDir
			t.Fatalf("read: %v", err)
		}
	}})

	if code != exitFailed || !strings.Contains(r.log.String(), "cannot start: the audit log was written by a newer ha-airlock") {
		t.Fatalf("server: exit %d; log:\n%s", code, r.log.String())
	}
	after, err := os.ReadFile(filepath.Join(r.dataDir, "audit.jsonl"))
	if err != nil || !bytes.Equal(after, before) {
		t.Fatalf("the log changed: %v", err)
	}
}

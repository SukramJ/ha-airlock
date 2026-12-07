// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/provision"
	"github.com/SukramJ/ha-airlock/internal/provision/provisiontest"
	"github.com/SukramJ/ha-airlock/internal/supervisor"
)

// auditLines counts the lines of a server's audit log.
func auditLines(t *testing.T, r *running) int {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(r.dataDir, "audit.jsonl"))
	if err != nil {
		t.Fatalf("read audit log: %v", err)
	}
	return bytes.Count(data, []byte("\n"))
}

// provisionBeside runs the provision command on a server's data directory
// and stand-in Home Assistant.
func provisionBeside(r *running) (code int, log string) {
	env := environment{
		supervisorAPI: supervisor.API{URL: r.home.Supervisor.URL, Token: provisiontest.SupervisorToken},
		coreHost:      "127.0.0.1",
		dataDir:       r.dataDir,
	}
	var out bytes.Buffer
	code = run(context.Background(), []string{"provision"}, env, &out)
	return code, out.String()
}

// The provision command beside a running server, with the credential gone
// so that it would write, is refused for the audit log: it appends
// nothing, and the server's next record still continues the chain. Once
// the server has stopped, the same command opens the log and records its
// refusal of a user it did not create.
func TestProvisionBesideARunningServerIsRefusedAndTheChainHolds(t *testing.T) {
	t.Parallel()
	r := launch(t, launchSpec{})
	path := filepath.Join(r.dataDir, "audit.jsonl")
	// The stand-in lists only the users it was given; Core lists the one
	// the server created.
	r.home.Mu.Lock()
	r.home.ExistingUsers = append(r.home.ExistingUsers, provision.Username)
	r.home.Mu.Unlock()
	if err := os.Remove(filepath.Join(r.dataDir, "core-credential.json")); err != nil {
		t.Fatal(err)
	}
	before := auditLines(t, r)

	code, out := provisionBeside(r)
	appended := auditLines(t, r) - before
	if got := r.setHalt(t, true); got.status != 200 {
		t.Fatalf("engage the kill switch: %d %s", got.status, got.body)
	}

	if _, err := audit.VerifyFile(path); err != nil {
		t.Fatalf("audit log after the server's next record: %v", err)
	}
	if code != exitFailed || !strings.Contains(out, "Provisioning is the server's own first step") {
		t.Fatalf("provision beside the server: exit %d; log:\n%s", code, out)
	}
	if appended != 0 {
		t.Fatalf("provision beside the server appended %d records", appended)
	}

	r.stop()
	before = auditLines(t, r)
	code, out = provisionBeside(r)
	if code != exitFailed || strings.Contains(out, "audit log is in use") {
		t.Fatalf("provision after the server stopped: exit %d; log:\n%s", code, out)
	}
	if after := auditLines(t, r); after != before+1 {
		t.Fatalf("provision after the server stopped appended %d records, want its refusal", after-before)
	}
	if _, err := audit.VerifyFile(path); err != nil {
		t.Fatalf("audit log after provision: %v", err)
	}
}

// A second server on the data directory of a running one does not start,
// and the first serves on with a log that verifies.
func TestASecondServerOnTheDataDirectoryDoesNotStart(t *testing.T) {
	t.Parallel()
	first := launch(t, launchSpec{})
	var code int
	second := launch(t, launchSpec{home: first.home, dataDir: first.dataDir, exited: &code})

	if code != exitFailed || !strings.Contains(second.log.String(), "cannot start: the audit log is in use by another ha-airlock process on this data directory") {
		t.Fatalf("second server: exit %d; log:\n%s", code, second.log.String())
	}
	if got := first.setHalt(t, true); got.status != 200 {
		t.Fatalf("the first server after the refused start: %d %s", got.status, got.body)
	}
	if _, err := audit.VerifyFile(filepath.Join(first.dataDir, "audit.jsonl")); err != nil {
		t.Fatalf("audit log: %v", err)
	}
}

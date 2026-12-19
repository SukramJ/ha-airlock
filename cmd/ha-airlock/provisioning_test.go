// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/provision"
)

// provisioningRecord is a provisioning line of the audit log with its
// number.
type provisioningRecord struct {
	Seq uint64 `json:"seq"`
	audit.Entry
}

// provisioningRecords reads the provisioning records of an audit file.
func provisioningRecords(t *testing.T, path string) []provisioningRecord {
	t.Helper()
	data, err := os.ReadFile(path) //nolint:gosec // a test's own temporary file
	if err != nil {
		t.Fatalf("read audit log: %v", err)
	}
	var out []provisioningRecord
	for line := range strings.Lines(string(data)) {
		var rec struct {
			Entry provisioningRecord `json:"entry"`
		}
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatalf("decode audit line: %v", err)
		}
		if rec.Entry.Event == "provisioning" {
			out = append(out, rec.Entry)
		}
	}
	return out
}

// The server as main builds it announces its own user in the audit log
// before the command that creates it reaches Home Assistant, with the
// parameters that command carries, and the next provisioning record is its
// outcome.
func TestStartAnnouncesItsOwnUserBeforeItCreatesIt(t *testing.T) {
	t.Parallel()
	var (
		mu       sync.Mutex
		atCreate []byte
	)
	r := launch(t, launchSpec{prepare: func(r *running) {
		path := filepath.Join(r.dataDir, "audit.jsonl")
		r.home.Mu.Lock()
		defer r.home.Mu.Unlock()
		r.home.OnProxy = func(command string) {
			if command != "config/auth/create" {
				return
			}
			// Read only: the test's checks run on its own goroutine.
			read, _ := os.ReadFile(path) //nolint:gosec // a test's own temporary file
			mu.Lock()
			atCreate = read
			mu.Unlock()
		}
	}})

	mu.Lock()
	raw := atCreate
	mu.Unlock()
	snapshot := filepath.Join(t.TempDir(), "at-create.jsonl")
	if err := os.WriteFile(snapshot, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	seen := provisioningRecords(t, snapshot)
	if len(seen) != 1 || seen[0].Phase != audit.PhaseIntent {
		t.Fatalf("provisioning records when the user was created = %+v, want its intent alone", seen)
	}
	r.home.Mu.Lock()
	sent := r.home.CreatedParams
	r.home.Mu.Unlock()
	if len(sent) != 1 {
		t.Fatalf("users created: %d", len(sent))
	}
	var announced, carried map[string]any
	if err := json.Unmarshal(seen[0].Arguments, &announced); err != nil {
		t.Fatalf("decode the intent's arguments: %v", err)
	}
	if err := json.Unmarshal(sent[0], &carried); err != nil {
		t.Fatalf("decode what was sent: %v", err)
	}
	carried["username"] = provision.Username
	a, _ := json.Marshal(announced)
	b, _ := json.Marshal(carried)
	if !bytes.Equal(a, b) {
		t.Fatalf("announced %s, sent %s (with the username)", a, b)
	}

	path := filepath.Join(r.dataDir, "audit.jsonl")
	all := provisioningRecords(t, path)
	if len(all) != 2 || all[1].Intent != all[0].Seq || !strings.HasPrefix(all[1].Result, "created home assistant user ") {
		t.Fatalf("provisioning records = %+v, want the intent and its outcome", all)
	}
	summary, err := audit.VerifyFile(path)
	if err != nil || len(summary.Open) != 0 {
		t.Fatalf("audit log: %+v, %v; want no intent left open", summary, err)
	}
}

// A server that starts has its user, created or restored with a backup, so
// the notification that named a leftover user is taken away (ADR 0041).
func TestAStartedServerTakesAwayTheNoticeOfALeftoverUser(t *testing.T) {
	t.Parallel()
	r := launch(t, launchSpec{})

	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	if !slices.Contains(r.home.Services, "persistent_notification.dismiss "+provision.UserExistsNotice) {
		t.Fatalf("services as the server's user = %v, want the dismissal of %s", r.home.Services, provision.UserExistsNotice)
	}
}

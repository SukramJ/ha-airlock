// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/phrase"
	"github.com/SukramJ/ha-airlock/internal/provision/provisiontest"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

const (
	denyBackups = `{"id":"no-backups","name":"No backups","enabled":true,"clients":{},"subject":{"all":true},` +
		`"except":{},"classes":["system:backup"],"effect":"deny"}`
	allowDiagnose = `{"id":"diagnose","name":"Diagnose","enabled":true,"clients":{},"subject":{"all":true},` +
		`"except":{},"classes":["diagnose"],"effect":"allow"}`
)

// startBackupServer starts the server as main builds it, beside a backup
// manager whose stored settings name the agents.
func startBackupServer(t *testing.T, agents ...string) *running {
	t.Helper()
	r := startServerIn(t, `{"public_url":"`+publicURL+`"}`, nil)
	r.home.Mu.Lock()
	r.home.Backup = &provisiontest.Backup{Agents: agents}
	r.home.Mu.Unlock()
	return r
}

// backupMessages are the backup commands Core received, as they arrived.
func backupMessages(home *provisiontest.Home) []string {
	home.Mu.Lock()
	defer home.Mu.Unlock()
	var out []string
	for _, m := range home.CoreMessages {
		if strings.HasPrefix(m, "backup/") {
			out = append(out, m)
		}
	}
	return out
}

// approvedBackup calls backup_create, approves the call it parked and
// calls again.
func approvedBackup(t *testing.T, r *running, accessToken string) (text string, isError bool, waiting waitingCall) {
	t.Helper()
	if text, _ := r.callTool(t, accessToken, "backup_create"); !strings.Contains(text, "NOT RUN YET") {
		t.Fatalf("the first call did not wait: %s", text)
	}
	approvals := r.approvals(t)
	if len(approvals) != 1 {
		t.Fatalf("waiting %+v", approvals)
	}
	if got := r.decide(t, approvals[0].ID, true); got.status != http.StatusOK {
		t.Fatalf("approve: status %d: %s", got.status, got.body)
	}
	text, isError = r.callTool(t, accessToken, "backup_create")
	return text, isError, approvals[0]
}

// G7: on the server as main builds it, backup_create waits for the owner
// with the server's sentence, and once approved Home Assistant receives
// one backup command, the one without arguments, carrying nothing but its
// id and type. The call is recorded by its intent and its outcome.
func TestBackupCreateSendsOnlyTheArgumentlessCommand(t *testing.T) {
	t.Parallel()
	r := startBackupServer(t, "hassio.local")
	r.setRules(t, askForBackups)
	accessToken := r.authorize(t, rules.ProfileLocal)

	text, isError, waiting := approvedBackup(t, r, accessToken)
	if isError || !strings.Contains(text, `"backup_job_id":"job-1"`) {
		t.Fatalf("approved call: isError %t: %s", isError, text)
	}
	if want := (phrase.Sentence{Form: phrase.StartBackup}).In(phrase.English); waiting.Summary != want {
		t.Fatalf("the owner was asked %q, want %q", waiting.Summary, want)
	}
	if !waiting.System {
		t.Fatal("the page is not told that the waiting backup is a system action, which cannot be undone")
	}
	sent := backupMessages(r.home)
	if len(sent) != 1 {
		t.Fatalf("Home Assistant received %v, want the one backup command", sent)
	}
	command, raw, _ := strings.Cut(sent[0], " ")
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &fields); err != nil {
		t.Fatal(err)
	}
	if keys := slices.Sorted(maps.Keys(fields)); command != "backup/generate_with_automatic_settings" || !slices.Equal(keys, []string{"id", "type"}) {
		t.Fatalf("Home Assistant received %s with %v, want the command with id and type only", command, keys)
	}
	entries, seqs := r.callRecords(t, "backup_create")
	n := len(entries)
	if n < 2 || entries[n-2].Phase != audit.PhaseIntent || entries[n-1].Intent != seqs[n-2] || !strings.HasPrefix(entries[n-1].Result, "ok") {
		t.Fatalf("the approved call is not recorded by intent and outcome: %+v", entries)
	}
}

// Home Assistant's refusal is an error result the client is told: a manager
// that is busy, and stored settings that name no backup location. Its code
// is the one of any failure, also of one after the start, so the record
// says that the outcome is unknown (ADR 0016). The control is the same
// call that starts.
func TestABackupHomeAssistantRefusesIsAnErrorOfUnknownOutcome(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		agents []string
		state  string
	}{
		"busy":        {agents: []string{"hassio.local"}, state: "create_backup"},
		"no location": {},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startBackupServer(t, c.agents...)
			r.home.Mu.Lock()
			r.home.Backup.State = c.state
			r.home.Mu.Unlock()
			r.setRules(t, askForBackups)
			accessToken := r.authorize(t, rules.ProfileLocal)

			text, isError, _ := approvedBackup(t, r, accessToken)
			if !isError || !strings.Contains(text, "home_assistant_error") {
				t.Fatalf("isError %t: %s", isError, text)
			}
			entries := systemRecords(t, r, "backup_create")
			if last := entries[len(entries)-1]; last.Event != audit.EventOutcomeUnknown || !strings.HasPrefix(last.Result, "unknown: ") || !strings.Contains(last.Result, "home_assistant_error") {
				t.Fatalf("recorded %q, %q", last.Event, last.Result)
			}
		})
	}
}

// A backup runs under a rule that asks only: with no rule for it, and
// with a rule that denies it beside one that asks, nothing waits and
// nothing reaches Home Assistant.
func TestABackupWithoutARuleThatAsksIsDenied(t *testing.T) {
	t.Parallel()
	for name, set := range map[string][]string{
		"no rule":       {allowControlForAll},
		"deny over ask": {askForBackups, denyBackups},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startBackupServer(t, "hassio.local")
			r.setRules(t, set...)
			accessToken := r.authorize(t, rules.ProfileLocal)
			text, isError := r.callTool(t, accessToken, "backup_create")
			if !isError || len(r.approvals(t)) != 0 || len(backupMessages(r.home)) != 0 {
				t.Fatalf("isError %t, waiting %d, sent %v: %s", isError, len(r.approvals(t)), backupMessages(r.home), text)
			}
			if decision, _, _ := r.lastRecord(t, "backup_create"); decision != "deny" {
				t.Fatalf("recorded %q", decision)
			}
		})
	}
}

// backup_list reads on the server as main builds it: under a rule that
// lets the client diagnose it runs without an approval, as a read, and
// shows the backup a start made and the manager at work.
func TestBackupListShowsWhatABackupStarted(t *testing.T) {
	t.Parallel()
	r := startBackupServer(t, "hassio.local")
	r.setRules(t, askForBackups, allowDiagnose)
	accessToken := r.authorize(t, rules.ProfileLocal)
	if _, isError, _ := approvedBackup(t, r, accessToken); isError {
		t.Fatal("the backup did not start")
	}
	text, isError := r.callTool(t, accessToken, "backup_list")
	if isError || !strings.Contains(text, `"backup_id":"backup-1"`) || !strings.Contains(text, `"state":"create_backup"`) ||
		strings.Contains(text, "instance_id") {
		t.Fatalf("isError %t: %s", isError, text)
	}
	if decision, _, result := r.lastRecord(t, "backup_list"); decision != "allow" || !strings.HasPrefix(result, "ok") {
		t.Fatalf("recorded %q, %q", decision, result)
	}
}

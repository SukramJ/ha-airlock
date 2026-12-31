// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/phrase"
	"github.com/SukramJ/ha-airlock/internal/provision/provisiontest"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// approvedRestart calls core_restart, approves the call it parked and
// calls again.
func approvedRestart(t *testing.T, r *running, accessToken string) (text string, isError bool, waiting waitingCall) {
	t.Helper()
	if text, _ := r.callTool(t, accessToken, "core_restart"); !strings.Contains(text, "NOT RUN YET") {
		t.Fatalf("the first call did not wait: %s", text)
	}
	approvals := r.approvals(t)
	if len(approvals) != 1 {
		t.Fatalf("waiting %+v", approvals)
	}
	if got := r.decide(t, approvals[0].ID, true); got.status != http.StatusOK {
		t.Fatalf("approve: status %d: %s", got.status, got.body)
	}
	text, isError = r.callTool(t, accessToken, "core_restart")
	return text, isError, approvals[0]
}

// restartsSent are the restarts of Core the stand-in received, as sent.
// The server's own services (its notices, the logbook) are not among them.
func restartsSent(home *provisiontest.Home) []json.RawMessage {
	home.Mu.Lock()
	defer home.Mu.Unlock()
	var out []json.RawMessage
	for i, s := range home.Services {
		if s == "homeassistant.restart" {
			out = append(out, home.ServiceCalls[i])
		}
	}
	return out
}

// systemRecords are the records of a system action after its approval: its
// intent and what closed it, whatever the event.
func systemRecords(t *testing.T, r *running, tool string) []auditRecord {
	t.Helper()
	var out []auditRecord
	for line := range strings.Lines(r.auditText(t)) {
		var rec struct {
			Entry auditRecord `json:"entry"`
		}
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatal(err)
		}
		if e := rec.Entry; e.Tool == tool && e.Result != "waiting for approval" &&
			(e.Event == "tool_call" || e.Event == audit.EventOutcomeUnknown) {
			out = append(out, e)
		}
	}
	return out
}

// G8: on the server as main builds it, an approved restart that Core runs
// closes the connection without an answer, as measured (plan §6a): the
// call is recorded by its intent and an outcome unknown that closes it,
// never as a success or an error, and the client is told the restart may
// have run. Core received the one service, bare. A call after it reaches
// Home Assistant again: the server dials anew.
func TestARestartWhoseAnswerIsLostIsUnknown(t *testing.T) {
	t.Parallel()
	r := startServerIn(t, `{"public_url":"`+publicURL+`"}`, nil)
	r.home.Mu.Lock()
	r.home.CoreFail = map[string]string{"homeassistant.restart": provisiontest.NoAnswer}
	r.home.Backup = &provisiontest.Backup{}
	r.home.Mu.Unlock()
	r.setRules(t, askForRestarts, allowDiagnose)
	accessToken := r.authorize(t, rules.ProfileLocal)

	text, isError, waiting := approvedRestart(t, r, accessToken)
	if !isError || !strings.Contains(text, "did not answer") {
		t.Fatalf("isError %t: %s", isError, text)
	}
	if want := (phrase.Sentence{Form: phrase.RestartCore}).In(phrase.English); waiting.Summary != want {
		t.Fatalf("the owner was asked %q, want %q", waiting.Summary, want)
	}
	restarts := restartsSent(r.home)
	if len(restarts) != 1 {
		t.Fatalf("Home Assistant received %d restarts", len(restarts))
	}
	var sent map[string]json.RawMessage
	if err := json.Unmarshal(restarts[0], &sent); err != nil {
		t.Fatal(err)
	}
	delete(sent, "id")
	delete(sent, "type")
	if len(sent) != 2 || string(sent["domain"]) != `"homeassistant"` || string(sent["service"]) != `"restart"` {
		t.Fatalf("Home Assistant received %s, want the service alone", restarts[0])
	}
	recs := systemRecords(t, r, "core_restart")
	if len(recs) != 2 || recs[0].Phase != audit.PhaseIntent || recs[1].Event != audit.EventOutcomeUnknown ||
		recs[1].Intent != recs[0].Seq || !strings.HasPrefix(recs[1].Result, "unknown: ") {
		t.Fatalf("the restart is not recorded by its intent and an unknown outcome: %+v", recs)
	}

	if text, isError := r.callTool(t, accessToken, "backup_list"); isError {
		t.Fatalf("a call after the restart did not reach Home Assistant: %s", text)
	}
}

// Core's refusal over an invalid configuration is an answer the client is
// told, with its code. The code is the one of any failure of the service,
// also of one after the restart was handed on, so the record closes the
// intent as an outcome unknown and holds the code (ADR 0016).
func TestARestartCoreRefusesIsAnErrorOfUnknownOutcome(t *testing.T) {
	t.Parallel()
	r := startServerIn(t, `{"public_url":"`+publicURL+`"}`, nil)
	r.home.Mu.Lock()
	r.home.CoreFail = map[string]string{"homeassistant.restart": "home_assistant_error"}
	r.home.Mu.Unlock()
	r.setRules(t, askForRestarts)
	accessToken := r.authorize(t, rules.ProfileLocal)

	text, isError, _ := approvedRestart(t, r, accessToken)
	if !isError || !strings.Contains(text, "home_assistant_error") {
		t.Fatalf("isError %t: %s", isError, text)
	}
	recs := systemRecords(t, r, "core_restart")
	if len(recs) != 2 || recs[1].Event != audit.EventOutcomeUnknown || recs[1].Intent != recs[0].Seq || !strings.Contains(recs[1].Result, "home_assistant_error") {
		t.Fatalf("recorded %+v", recs)
	}
}

// A restart runs under a rule that asks only: with no rule for it, under
// a rule that asks for backups, and with a rule that denies it beside one
// that asks, nothing waits and no service reaches Home Assistant.
func TestARestartWithoutARuleThatAsksIsDenied(t *testing.T) {
	t.Parallel()
	denyRestarts := strings.Replace(strings.Replace(askForRestarts, `"ask"`, `"deny"`, 1), `"restarts"`, `"no-restarts"`, 1)
	for name, set := range map[string][]string{
		"no rule":       {allowControlForAll},
		"backups only":  {askForBackups},
		"deny over ask": {askForRestarts, denyRestarts},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServerIn(t, `{"public_url":"`+publicURL+`"}`, nil)
			r.setRules(t, set...)
			accessToken := r.authorize(t, rules.ProfileLocal)
			text, isError := r.callTool(t, accessToken, "core_restart")
			if !isError || len(r.approvals(t)) != 0 || len(restartsSent(r.home)) != 0 {
				t.Fatalf("isError %t, waiting %d, restarts %d: %s", isError, len(r.approvals(t)), len(restartsSent(r.home)), text)
			}
			if decision, _, _ := r.lastRecord(t, "core_restart"); decision != "deny" {
				t.Fatalf("recorded %q", decision)
			}
		})
	}
}

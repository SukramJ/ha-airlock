// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/provision/provisiontest"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// logLine is a record of Core's raw log that quotes a configured value.
const logLine = "\x1b[31m2026-12-09 11:46:39.223+01:00 ERROR (MainThread) [homeassistant.config] Invalid config for " +
	"'template' at configuration.yaml, line 12: expected str for dictionary value 'sensor->0->state', got 'hunter2-in-log'\x1b[0m\n"

// startLogServer is the App server with every raw log served as text.
func startLogServer(t *testing.T) *running {
	t.Helper()
	r := startAppServer(t)
	r.home.Mu.Lock()
	r.home.CoreText = map[string]string{}
	for _, path := range []string{"core", "supervisor", "host", "addons/core_samba", "addons/" + provisiontest.AppSlug} {
		r.home.CoreText["GET /api/hassio/"+path+"/logs"] = logLine
	}
	r.home.Mu.Unlock()
	return r
}

// logReads are the requests for a raw log Home Assistant received.
func logReads(r *running) []string {
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	var out []string
	for _, req := range r.home.CoreRequests {
		if strings.Contains(req, "/logs") {
			out = append(out, req)
		}
	}
	return out
}

// G7: ha-airlock's own App's log is refused whatever the rules (ADR 0022,
// decision 8), by its slug in any case and as self; Core's view would
// serve it (measured, notes/r0-diagnose-plan.md §5a M6). On the server as
// main builds it, under a rule that diagnoses everything, nothing reaches
// Home Assistant for it, while another App's log is read with its lines
// asked for and leaves cleaned.
func TestOwnAppLogIsRefused(t *testing.T) {
	t.Parallel()
	r := startLogServer(t)
	r.setRules(t, readEverything)
	accessToken := r.authorize(t, rules.ProfileLocal)
	for slug, want := range map[string]string{
		provisiontest.AppSlug: "own_app", strings.ToUpper(provisiontest.AppSlug): "own_app",
		"self": "invalid_arguments", // refused by its shape, before the rules
	} {
		text, isError := r.callToolWith(t, accessToken, "app_log_read", map[string]any{"app": slug})
		decision, _, _ := r.lastRecord(t, "app_log_read")
		if !isError || decision != want || strings.Contains(text, "Invalid config") {
			t.Errorf("%s: isError %t, decision %q: %s", slug, isError, decision, text)
		}
	}
	if sent := logReads(r); len(sent) != 0 {
		t.Fatalf("Home Assistant received %v", sent)
	}
	text, isError := r.callToolWith(t, accessToken, "app_log_read", map[string]any{"app": "core_samba", "lines": 7})
	if decision, _, _ := r.lastRecord(t, "app_log_read"); isError || decision != "allow" ||
		!strings.Contains(text, "Invalid config for 'template'") || strings.Contains(text, "hunter2") || strings.Contains(text, `\u001b`) {
		t.Errorf("another App: isError %t, decision %q: %s", isError, decision, text)
	}
	if sent := logReads(r); len(sent) != 1 || sent[0] != "GET /api/hassio/addons/core_samba/logs?lines=8" {
		t.Errorf("Home Assistant received %v", sent)
	}
}

// G7: no raw log reaches a client of the remote profile, whatever the
// rules (ADR 0022, decision 9). Under a rule that diagnoses everything for
// every client, a remote client's read of each log is refused before the
// rules and Home Assistant receives nothing; a local client's read runs.
func TestRawLogsAreRefusedForRemote(t *testing.T) {
	t.Parallel()
	r := startLogServer(t)
	r.setRules(t, readEverything)
	reads := map[string]map[string]any{
		"supervisor_log_read": {"provider": "host"},
		"app_log_read":        {"app": "core_samba"},
	}
	remote := r.authorize(t, rules.ProfileRemote)
	for tool, args := range reads {
		text, isError := r.callToolWith(t, remote, tool, args)
		decision, _, result := r.lastRecord(t, tool)
		if !isError || decision != "remote_profile" || result != "refused: a raw log" {
			t.Errorf("%s remote: isError %t, recorded %q %q: %s", tool, isError, decision, result, text)
		}
	}
	if sent := logReads(r); len(sent) != 0 {
		t.Fatalf("Home Assistant received %v for a remote client", sent)
	}
	local := r.authorize(t, rules.ProfileLocal)
	for tool, args := range reads {
		if text, isError := r.callToolWith(t, local, tool, args); isError {
			t.Errorf("%s local: %s", tool, text)
		}
	}
	if sent := logReads(r); len(sent) != 2 {
		t.Errorf("Home Assistant received %v for the local client", sent)
	}
}

// A record Docker split at 16 KiB into two lines (notes/r0-diagnose-plan.md
// §5d) leaves the served log with its quoted value replaced, and the
// audit's count holds what the tool cleaned itself, not only the gate's
// pass over the cleaned result.
func TestServedLogJoinsASplitRecordAndTheAuditCountsTheCleaning(t *testing.T) {
	t.Parallel()
	r := startLogServer(t)
	first := "\x1b[33m2026-12-10 10:00:00.000 WARNING (MainThread) [m16.probe] note \""
	first += strings.Repeat("x", 16384-len(first))
	r.home.Mu.Lock()
	r.home.CoreText["GET /api/hassio/core/logs"] = logLine + first + "\nTAILSECRET\" after\x1b[0m\n"
	r.home.Mu.Unlock()
	r.setRules(t, readEverything)
	accessToken := r.authorize(t, rules.ProfileLocal)
	text, isError := r.callToolWith(t, accessToken, "supervisor_log_read", map[string]any{"provider": "core"})
	if isError || strings.Contains(text, "SECRET") || strings.Contains(text, "hunter2") || !strings.Contains(text, `[redacted] after`) {
		t.Fatalf("isError %t: %.300s", isError, text)
	}
	var out struct {
		Data struct {
			Redactions int `json:"redactions"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(text), &out); err != nil || out.Data.Redactions < 2 {
		t.Fatalf("result %v: %.300s", err, text)
	}
	_, _, result := r.lastRecord(t, "supervisor_log_read")
	if !strings.Contains(result, fmt.Sprintf(" %d redactions,", out.Data.Redactions)) {
		t.Errorf("the audit records %q, the tool cleaned %d parts", result, out.Data.Redactions)
	}
}

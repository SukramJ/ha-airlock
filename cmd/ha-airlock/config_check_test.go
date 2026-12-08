// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"strings"
	"testing"
)

// G12: Core's check of the configuration, served as main builds the server,
// is decided by the class diagnose, sent as the one POST it declares, and
// leaves with what its messages quote replaced, in the result and in the
// audit log. The control is the stand-in's answer, which holds the value.
func TestConfigCheckResultIsRedacted(t *testing.T) {
	t.Parallel()
	const quoted = "hunter2-in-error"
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.home.Mu.Lock()
	r.home.CoreREST = map[string]string{"POST /api/config/core/check_config": `{"result":"invalid","errors":` +
		`"Invalid config for 'http' at configuration.yaml, line 26: value must be one of ['intermediate', 'modern'] ` +
		`for dictionary value 'http->ssl_profile', got '` + quoted + `'","warnings":null}`}
	r.home.Mu.Unlock()
	accessToken := r.authorize(t, "local")

	r.setRules(t, readFiles)
	text, isError := r.callToolWith(t, accessToken, "config_check", nil)
	if decision, _, _ := r.lastRecord(t, "config_check"); !isError || decision != "deny" {
		t.Fatalf("check without a rule for diagnose: decision %q, %s", decision, text)
	}
	if sent := checksSent(r); len(sent) != 0 {
		t.Fatalf("a denied check reached Core: %v", sent)
	}

	r.setRules(t, allowDiagnose)
	text, isError = r.callToolWith(t, accessToken, "config_check", nil)
	if isError || strings.Contains(text, quoted) || !strings.Contains(text, `"result":"invalid"`) ||
		!strings.Contains(text, "line 26: the value at 'http-\\u003essl_profile' is invalid: [redacted]") {
		t.Fatalf("check: error %t: %s", isError, text)
	}
	if sent := checksSent(r); len(sent) != 1 || sent[0] != "POST /api/config/core/check_config" {
		t.Fatalf("Core received %v", sent)
	}
	if decision, _, _ := r.lastRecord(t, "config_check"); decision != "allow" {
		t.Fatalf("recorded %q", decision)
	}
	if strings.Contains(r.auditText(t), quoted) {
		t.Fatal("the audit log holds what the check quoted")
	}
}

// checksSent are the requests to Core's check the stand-in received.
func checksSent(r *running) []string {
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	var sent []string
	for _, request := range r.home.CoreRequests {
		if strings.Contains(request, "check_config") {
			sent = append(sent, request)
		}
	}
	return sent
}

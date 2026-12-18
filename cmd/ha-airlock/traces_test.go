// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// passwordTrace is the trace of an automation whose condition read a text
// in password mode: Core records the state it read and the call's data
// (helpers/condition/conditions.py:277, helpers/script.py:1320-1323).
const passwordTrace = `{"run_id":"0123456789abcdef0123456789abcdef","domain":"automation","item_id":"evening","state":"stopped",
 "script_execution":"finished","timestamp":{"start":"2026-12-18T08:00:00+00:00","finish":"2026-12-18T08:00:01+00:00"},
 "last_step":"action/0","trigger":"state of input_boolean.x","config":{"conditions":[{"condition":"state","entity_id":"text.pw","state":"pw-hunter2"}]},
 "trace":{"condition/0/entity_id/0":[{"path":"condition/0/entity_id/0","timestamp":"2026-12-18T08:00:00.1+00:00",
  "result":{"result":true,"state":"pw-hunter2","wanted_state":"pw-hunter2"}}],
 "action/0":[{"path":"action/0","timestamp":"2026-12-18T08:00:00.2+00:00","changed_variables":{"code":"pw-hunter2"},
  "result":{"params":{"domain":"input_boolean","service":"turn_off","service_data":{"note":"pw-hunter2"}},"running_script":false}}]}}`

// A trace never carries the state of a text in password mode, on the
// server as main builds it: the state a condition read, the configuration
// and a call's data are left out of every trace that leaves (ADR 0035, T2;
// the credential invariant). A client of the remote profile is refused
// the trace whole. The control: the steps' paths and the service called
// leave for the local client.
func TestServedTraceCarriesNoStateOfAPasswordText(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.put(map[string]string{"trace/get": passwordTrace})
	remote, local := r.authorize(t, rules.ProfileRemote), r.authorize(t, rules.ProfileLocal)
	args := map[string]any{"domain": "automation", "item_id": "evening", "run_id": "0123456789abcdef0123456789abcdef"}

	text, isError := r.callToolWith(t, local, "trace_get", args)
	if isError || strings.Contains(text, "hunter2") || !strings.Contains(text, `"path":"condition/0/entity_id/0"`) ||
		!strings.Contains(text, `"service":"turn_off"`) {
		t.Fatalf("local: isError %t: %s", isError, text)
	}
	if _, _, result := r.lastRecord(t, "trace_get"); strings.Contains(result, "hunter2") {
		t.Fatalf("the audit holds the password: %s", result)
	}
	text, isError = r.callToolWith(t, remote, "trace_get", args)
	if decision, _, _ := r.lastRecord(t, "trace_get"); !isError || decision != "remote_profile" {
		t.Fatalf("remote: isError %t, recorded %q: %s", isError, decision, text)
	}
}

// A config entry's diagnostics leave with Core's part only, on the server
// as main builds it: the integration's data, which holds what the
// integration chose to return, never does (ADR 0035, O1). A client of the
// remote profile is refused. The control: the version leaves locally.
func TestServedDiagnosticsWithholdTheIntegrationsData(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.home.Mu.Lock()
	if r.home.CoreREST == nil {
		r.home.CoreREST = map[string]string{}
	}
	r.home.CoreREST["GET /api/diagnostics/config_entry/01JABCDEFGHJKMNPQRSTVWXYZ0"] = `{"home_assistant":{"version":"2026.12.0","timezone":"Europe/Secret"},` +
		`"custom_components":{},"integration_manifest":{"domain":"demo","name":"Demo"},"setup_times":{},"issues":[],` +
		`"data":{"config_entry":{"data":{"password":"diag-hunter2"}}}}`
	r.home.Mu.Unlock()
	remote, local := r.authorize(t, rules.ProfileRemote), r.authorize(t, rules.ProfileLocal)
	args := map[string]any{"entry_id": "01JABCDEFGHJKMNPQRSTVWXYZ0"}

	text, isError := r.callToolWith(t, local, "diagnostics_get", args)
	if isError || strings.Contains(text, "hunter2") || strings.Contains(text, "Secret") || !strings.Contains(text, `"version":"2026.12.0"`) ||
		!strings.Contains(text, `"data_keys_withheld":1`) {
		t.Fatalf("local: isError %t: %s", isError, text)
	}
	text, isError = r.callToolWith(t, remote, "diagnostics_get", args)
	if decision, _, _ := r.lastRecord(t, "diagnostics_get"); !isError || decision != "remote_profile" {
		t.Fatalf("remote: isError %t, recorded %q: %s", isError, decision, text)
	}
}

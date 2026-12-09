// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"strings"
	"testing"
)

// G1, G2: Core's system log, served as main builds the server, leaves with
// what its messages and its traceback quote of the configuration replaced,
// in the result and in the audit log, and with only the fields Core is
// known to send. The control is the stand-in's answer, which holds the
// values as Core 2026.12.0 logged them and a field ha-airlock does not know.
func TestSystemLogMessagesLeaveRebuiltWithOnlyKnownFields(t *testing.T) {
	t.Parallel()
	const (
		quoted     = "hunter2-in-log"
		fromSecret = "hunter2-from-secret"
		inTrace    = "hunter2-in-trace"
		unknown    = "unknown-field-value"
	)
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.home.Mu.Lock()
	r.home.CoreResults = map[string]string{"system_log/list": `[{"name":"homeassistant.config","level":"ERROR",` +
		`"source":["config.py",345],"timestamp":1796788547.5,"first_occurred":1796788537.1,"count":2,` +
		`"message":["Invalid config for 'template' at m1-template.yaml, line 4: expected SensorStateClass ` +
		`for dictionary value 'sensor->0->state_class', got '` + quoted + `'",` +
		`"Invalid config for 'template' at secrets.yaml, line 7: expected SensorStateClass ` +
		`for dictionary value 'sensor->0->state_class', got '` + fromSecret + `'"],` +
		`"exception":"Traceback (most recent call last):\n  File \"/usr/src/homeassistant/homeassistant/config.py\", line 803, in f\n` +
		`homeassistant.exceptions.HomeAssistantError: ` + inTrace + `",` +
		`"root_cause":"` + unknown + `"}]`}
	r.home.Mu.Unlock()
	accessToken := r.authorize(t, "local")

	r.setRules(t, allowDiagnose)
	text, isError := r.callToolWith(t, accessToken, "system_log_list", nil)
	if isError {
		t.Fatalf("system log: %s", text)
	}
	for _, leaked := range []string{quoted, fromSecret, inTrace} {
		if strings.Contains(text, leaked) {
			t.Fatalf("value served: %q in %s", leaked, text)
		}
	}
	if strings.Contains(text, unknown) || strings.Contains(text, "root_cause") {
		t.Fatalf("a field ha-airlock does not know was served: %s", text)
	}
	for _, kept := range []string{
		"line 4: the value at 'sensor-\\u003e0-\\u003estate_class' is invalid: [redacted]",
		"secrets.yaml, line 7: the value at",
		`line 803, in f`,
		"HomeAssistantError: [redacted]",
		`"source":["config.py",345]`,
		`"redactions":3`,
	} {
		if !strings.Contains(text, kept) {
			t.Fatalf("missing %q in %s", kept, text)
		}
	}
	audited := r.auditText(t)
	for _, leaked := range []string{quoted, fromSecret, inTrace, unknown} {
		if strings.Contains(audited, leaked) {
			t.Fatalf("the audit log holds %q", leaked)
		}
	}
}

// Repair issues, served as main builds the server, lose what an
// automation's validation error quotes in their placeholders, in the result
// and in the audit log. The control is the stand-in's answer, which holds
// the value.
func TestRepairIssuesLeaveWithoutWhatTheirPlaceholdersQuote(t *testing.T) {
	t.Parallel()
	const quoted = "hunter2-in-issue"
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.home.Mu.Lock()
	r.home.CoreResults = map[string]string{"repairs/list_issues": `{"issues":[{"domain":"automation","severity":"error",` +
		`"issue_id":"automation.x_validation","translation_placeholders":{"entity_id":"automation.x",` +
		`"error":"expected str for dictionary value @ data['api_pin']. Got '` + quoted + `'"}}]}`}
	r.home.Mu.Unlock()
	accessToken := r.authorize(t, "local")

	r.setRules(t, allowDiagnose)
	text, isError := r.callToolWith(t, accessToken, "repairs_list_issues", nil)
	if isError || strings.Contains(text, quoted) || !strings.Contains(text, `"entity_id":"automation.x"`) ||
		!strings.Contains(text, "got [redacted]") {
		t.Fatalf("repairs: error %t: %s", isError, text)
	}
	if strings.Contains(r.auditText(t), quoted) {
		t.Fatal("the audit log holds what the issue quoted")
	}
}

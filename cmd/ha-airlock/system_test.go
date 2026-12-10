// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/phrase"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

const (
	askForBackups = `{"id":"backups","name":"Backups","enabled":true,"clients":{},"subject":{"all":true},` +
		`"except":{},"classes":["system:backup"],"effect":"ask"}`
	askForApps = `{"id":"apps","name":"Apps","enabled":true,"clients":{},"subject":{"all":true},` +
		`"except":{},"classes":["system:app"],"effect":"ask"}`
	askForUpdates = `{"id":"updates","name":"Updates","enabled":true,"clients":{},"subject":{"all":true},` +
		`"except":{},"classes":["system:update"],"effect":"ask"}`
	allowControlForAll = `{"id":"control-all","name":"Control for every client","enabled":true,"clients":{},` +
		`"subject":{"all":true},"except":{},"classes":["control"],"effect":"allow"}`
)

// systemProbe is a tool of R3 governed by class that counts its runs. A
// tool of the catalogue is governed by a system class; one governed by
// control is what a rule could let through on its own, were R3 not always
// approved.
func systemProbe(class rules.Class, runs *atomic.Int32) catalog.Tool {
	return catalog.Tool{
		Name: "system_probe", Title: "System probe", Description: "Counts its runs.",
		Tier: catalog.R3, Class: class, Subjects: catalog.Subjects{Source: catalog.SourceNone},
		Endpoints:   []catalog.Endpoint{catalog.Command("backup/info")},
		InputSchema: json.RawMessage(`{"type":"object","properties":{},"additionalProperties":false}`),
		Act: func(json.RawMessage, catalog.Facts) (catalog.Action, error) {
			return catalog.Action{Sentence: phrase.Sentence{Form: phrase.Run, Object: "system_probe"}}, nil
		},
		Handler: func(context.Context, catalog.Core, json.RawMessage) (json.RawMessage, error) {
			runs.Add(1)
			return json.RawMessage(`{"started":true}`), nil
		},
	}
}

func startSystemServer(t *testing.T, class rules.Class, runs *atomic.Int32) *running {
	t.Helper()
	return startServerIn(t, `{"public_url":"`+publicURL+`"}`, func(env *environment) {
		env.tools = append(catalog.All(), systemProbe(class, runs))
	})
}

// G4: on the server as main builds it, a call of R3 runs only after an
// administrator approved it, whatever the rules say: under a rule that
// asks, and under a rule that would allow its class. Once approved, the
// repeated call runs once and is recorded by its intent and its outcome.
func TestAnR3CallNeverRunsWithoutAnApproval(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		class        rules.Class
		rule, decide string
	}{
		"a system rule that asks":    {class: rules.SystemBackup, rule: askForBackups, decide: "ask"},
		"a control rule that allows": {class: rules.Control, rule: allowControlForAll, decide: "allow"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var runs atomic.Int32
			r := startSystemServer(t, c.class, &runs)
			r.setRules(t, c.rule)
			accessToken := r.authorize(t, rules.ProfileLocal)

			text, isError := r.callTool(t, accessToken, "system_probe")
			waiting := r.approvals(t)
			if runs.Load() != 0 || len(waiting) != 1 || !strings.Contains(text, "NOT RUN YET") {
				t.Fatalf("first call: isError %t, runs %d, waiting %+v: %s", isError, runs.Load(), waiting, text)
			}
			if decision, _, result := r.lastRecord(t, "system_probe"); decision != c.decide || result != "waiting for approval" {
				t.Fatalf("first call recorded %q, %q", decision, result)
			}
			if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
				t.Fatalf("approve: status %d: %s", got.status, got.body)
			}
			if text, isError := r.callTool(t, accessToken, "system_probe"); isError || runs.Load() != 1 {
				t.Fatalf("approved call: isError %t, runs %d: %s", isError, runs.Load(), text)
			}
			entries, seqs := r.callRecords(t, "system_probe")
			n := len(entries)
			if n < 2 || entries[n-2].Phase != audit.PhaseIntent || entries[n-1].Intent != seqs[n-2] || !strings.HasPrefix(entries[n-1].Result, "ok") {
				t.Fatalf("the approved call is not recorded by intent and outcome: %+v", entries)
			}
		})
	}
}

// G6: a client of the remote profile is refused a call of R3 before the
// rules, under rules that would ask it, and nothing waits for the owner.
// The control is the same call of a local client, which waits.
func TestARemoteClientIsRefusedR3WhateverTheRules(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		class rules.Class
		rule  string
	}{
		"a system rule for every client":  {class: rules.SystemBackup, rule: askForBackups},
		"a control rule for every client": {class: rules.Control, rule: allowControlForAll},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var runs atomic.Int32
			r := startSystemServer(t, c.class, &runs)
			r.setRules(t, c.rule)

			remote := r.authorize(t, rules.ProfileRemote)
			text, isError := r.callTool(t, remote, "system_probe")
			if !isError || runs.Load() != 0 || len(r.approvals(t)) != 0 {
				t.Fatalf("remote: isError %t, runs %d, waiting %d: %s", isError, runs.Load(), len(r.approvals(t)), text)
			}
			if decision, _, result := r.lastRecord(t, "system_probe"); decision != "remote_profile" || result != "refused: a system action" {
				t.Fatalf("remote recorded %q, %q", decision, result)
			}

			local := r.authorize(t, rules.ProfileLocal)
			if text, _ := r.callTool(t, local, "system_probe"); !strings.Contains(text, "NOT RUN YET") || len(r.approvals(t)) != 1 || runs.Load() != 0 {
				t.Fatalf("control: the local call does not wait (waiting %d, runs %d)", len(r.approvals(t)), runs.Load())
			}
		})
	}
}

const askForRestarts = `{"id":"restarts","name":"Restarts","enabled":true,"clients":{},"subject":{"all":true},` +
	`"except":{},"classes":["system:restart"],"effect":"ask"}`

// restartProbe is a tool of the tier that declares restarting Core and
// sends it, with the fields beside domain and service.
func restartProbe(name string, tier catalog.Tier, class rules.Class, beside map[string]any) catalog.Tool {
	return catalog.Tool{
		Name: name, Title: "Restart probe", Description: "Restarts Core.",
		Tier: tier, Class: class, Subjects: catalog.Subjects{Source: catalog.SourceNone},
		Endpoints:   []catalog.Endpoint{catalog.Service("homeassistant", "restart")},
		InputSchema: json.RawMessage(`{"type":"object","properties":{},"additionalProperties":false}`),
		Act: func(json.RawMessage, catalog.Facts) (catalog.Action, error) {
			return catalog.Action{Sentence: phrase.Sentence{Form: phrase.Run, Object: name}}, nil
		},
		Handler: func(ctx context.Context, core catalog.Core, _ json.RawMessage) (json.RawMessage, error) {
			sent := map[string]any{"domain": "homeassistant", "service": "restart"}
			maps.Copy(sent, beside)
			if err := core.Call(ctx, "call_service", sent, nil); err != nil {
				return nil, err
			}
			return json.RawMessage(`{}`), nil
		},
	}
}

// The gate confines a tool by its tier: on the server as main builds it,
// a tool of R1 that declares restarting Core is refused it at the
// connection, and so is a tool of R3 that sends it with data or a
// target; a tool of R3 sends it bare once approved (ADR 0018, decision 6).
func TestTheRestartReachesCoreFromATierR3ToolOnly(t *testing.T) {
	t.Parallel()
	r := startServerIn(t, `{"public_url":"`+publicURL+`"}`, func(env *environment) {
		env.tools = append(catalog.All(),
			restartProbe("restart_r1", catalog.R1, rules.Control, nil),
			restartProbe("restart_data", catalog.R3, rules.SystemRestart, map[string]any{"service_data": map[string]any{"safe_mode": true}}),
			restartProbe("restart_target", catalog.R3, rules.SystemRestart, map[string]any{"target": map[string]any{"entity_id": []string{"light.a"}}}),
			restartProbe("restart_r3", catalog.R3, rules.SystemRestart, nil))
	})
	r.setRules(t, askForRestarts, allowControlForAll)
	accessToken := r.authorize(t, rules.ProfileLocal)

	if text, isError := r.callTool(t, accessToken, "restart_r1"); !isError || len(serviceCalls(r.home, "homeassistant.restart")) != 0 {
		t.Fatalf("a tool of R1 restarted Core (isError %t): %s", isError, text)
	}
	if decision, _, _ := r.lastRecord(t, "restart_r1"); decision != "undeclared_endpoint" {
		t.Fatalf("the tool of R1 is recorded as %q", decision)
	}

	approved := func(name string) (string, bool) {
		r.callTool(t, accessToken, name)
		waiting := r.approvals(t)
		if len(waiting) != 1 {
			t.Fatalf("%s: waiting %+v", name, waiting)
		}
		r.decide(t, waiting[0].ID, true)
		return r.callTool(t, accessToken, name)
	}
	for _, name := range []string{"restart_data", "restart_target"} {
		if text, isError := approved(name); !isError || len(serviceCalls(r.home, "homeassistant.restart")) != 0 {
			t.Fatalf("%s restarted Core (isError %t): %s", name, isError, text)
		}
	}
	if text, isError := approved("restart_r3"); isError || len(serviceCalls(r.home, "homeassistant.restart")) != 1 {
		t.Fatalf("control: the approved tool of R3 did not restart Core (isError %t): %s", isError, text)
	}
}

// The rule editor of the server as main builds it offers every system
// action a served tool is, with ask and deny only and a subject of all:
// a class the editor does not offer can be governed only as text.
func TestTheRuleEditorOffersEverySystemActionAsAWhole(t *testing.T) {
	t.Parallel()
	r := startServerIn(t, `{"public_url":"`+publicURL+`"}`, nil)
	got := r.apiRequest(t, http.MethodGet, "/api/v1/rules", "admin-user-id", "system-admin", r.pageToken(t))
	var view struct {
		Classes []struct {
			Class   string   `json:"class"`
			Effects []string `json:"effects"`
			Whole   bool     `json:"whole"`
		} `json:"classes"`
	}
	if got.status != http.StatusOK || json.Unmarshal([]byte(got.body), &view) != nil {
		t.Fatalf("api/v1/rules: status %d: %s", got.status, got.body)
	}
	offered := map[string]bool{}
	for _, c := range view.Classes {
		_, system := rules.Class(c.Class).SystemKind()
		if c.Whole != system {
			t.Errorf("%s: whole %t", c.Class, c.Whole)
		}
		if system && !slices.Equal(c.Effects, []string{"ask", "deny"}) {
			t.Errorf("%s: effects %v, want ask and deny", c.Class, c.Effects)
		}
		offered[c.Class] = true
	}
	for _, tool := range catalog.All() {
		if !offered[string(tool.Class)] {
			t.Errorf("%s: its class %s is not offered", tool.Name, tool.Class)
		}
	}
}

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"net/http"
	"slices"
	"strings"
	"testing"
)

// notifyEntities are the recipients of the notification tests: a phone and
// an e-mail address the rules let a client control, one they deny, one no
// rule names, a group that passes a message on and one that Home Assistant
// does not know.
var notifyEntities = map[string]string{
	"notify.phone":     sceneEntity("notify.phone", "mobile_app", "null", "null", "null", "airlock"),
	"notify.mail":      sceneEntity("notify.mail", "smtp", "null", "null", "null", "airlock"),
	"notify.denied":    sceneEntity("notify.denied", "smtp", "null", "null", "null", "airlock"),
	"notify.unmatched": sceneEntity("notify.unmatched", "smtp", "null", "null", "null"),
	"notify.family":    sceneEntity("notify.family", "group", "null", "null", "null", "airlock"),
	"notify.nowhere":   "null",
}

// message is a step that sends a message to the recipients.
func message(data map[string]any, to ...string) map[string]any {
	return map[string]any{"action": "notify.send_message", "target": map[string]any{"entity_id": to}, "data": data}
}

// notifyWays are the four writes that can hold a message, each with the
// server it runs on, its arguments and what Home Assistant was sent.
func notifyWays() []struct {
	tool   string
	start  func(t *testing.T) (*running, string)
	args   func(step map[string]any) map[string]any
	posted func(r *running) []string
} {
	rules := func(t *testing.T, r *running, set []string) {
		t.Helper()
		r.addEntries(t, notifyEntities)
		r.setRules(t, append(slices.Clone(set), rule("deny-mail", `{}`, `{"entities":["notify.denied"]}`, "control", "deny"))...)
	}
	scripts := func(t *testing.T) (*running, string) {
		t.Helper()
		r, token := startScriptServer(t, map[string]string{"evening": scriptConfig(t, turnOn("light.allowed"))}, nil)
		rules(t, r, scriptRules)
		return r, token
	}
	automations := func(t *testing.T) (*running, string) {
		t.Helper()
		r, token := startAutomationServer(t, map[string]string{
			automationKey: automationConfig(t, []any{lightOn("light.allowed")}, []any{turnOn("light.allowed")}),
		}, nil)
		rules(t, r, automationRules)
		return r, token
	}
	return []struct {
		tool   string
		start  func(t *testing.T) (*running, string)
		args   func(step map[string]any) map[string]any
		posted func(r *running) []string
	}{
		{"script_create", scripts, func(s map[string]any) map[string]any {
			return map[string]any{"object_id": "night", "name": "Night", "sequence": []any{s}}
		}, (*running).scriptPosts},
		{"script_update", scripts, func(s map[string]any) map[string]any {
			return map[string]any{"entity_id": "script.evening", "sequence": []any{s}}
		}, (*running).scriptPosts},
		{"automation_create", automations, func(s map[string]any) map[string]any {
			return map[string]any{"name": "Night", "triggers": []any{lightOn("light.allowed")}, "actions": []any{s}}
		}, (*running).automationPosts},
		{"automation_update", automations, func(s map[string]any) map[string]any {
			return map[string]any{"entity_id": "automation.evening", "actions": []any{s}}
		}, (*running).automationPosts},
	}
}

// A script or an automation that sends a message waits for the owner, who
// is shown every recipient with the rule that let it through and the whole
// text; approved, Home Assistant is sent exactly that (ADR 0055).
func TestServedMessageWaitsWithItsRecipientsAndItsWholeText(t *testing.T) {
	t.Parallel()
	// A text shaped like a credential is masked in a record, and never in
	// what the owner approves.
	const title = "Host updates"
	text := strings.Repeat("The host has had a problem for three hours. ", 40) + "token: abcdef123456 END"
	for _, way := range notifyWays() {
		t.Run(way.tool, func(t *testing.T) {
			t.Parallel()
			r, token := way.start(t)
			args := way.args(message(map[string]any{"title": title, "message": text}, "notify.phone", "notify.mail"))
			answer, isError := r.callToolWith(t, token, way.tool, args)
			waiting := r.waitingScenes(t)
			if isError || !strings.HasPrefix(answer, "NOT RUN YET") || len(waiting) != 1 || len(way.posted(r)) != 0 {
				t.Fatalf("before the approval: isError %t, %d waiting, posted %v: %s", isError, len(waiting), way.posted(r), answer)
			}
			for _, to := range []string{"notify.phone", "notify.mail"} {
				named := false
				for _, e := range waiting[0].Entities {
					named = named || e.ID == to && e.Use == "control" && slices.Equal(e.Rules, []string{"control-airlock"})
				}
				if !named {
					t.Errorf("the page does not name the recipient %s: %+v", to, waiting[0].Entities)
				}
			}
			page := r.apiRequest(t, http.MethodGet, "/api/v1/approvals", "admin-user-id", "system-admin", r.pageToken(t)).body
			if !strings.Contains(page, text) || !strings.Contains(page, title) {
				t.Errorf("the page does not show the whole text: %s", page)
			}
			if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
				t.Fatalf("approve: status %d: %s", got.status, got.body)
			}
			answer, isError = r.callToolWith(t, token, way.tool, args)
			if posted := way.posted(r); isError || len(posted) != 1 || !strings.Contains(posted[0], text) || !strings.Contains(posted[0], `"notify.mail"`) {
				t.Fatalf("after the approval: isError %t, posted %v: %s", isError, posted, answer)
			}
			if n := len(serviceCalls(r.home, "notify.send_message")); n != 0 {
				t.Errorf("ha-airlock itself sent %d messages", n)
			}
		})
	}
}

// A message is refused before the owner is asked where one recipient is
// denied, opened by no rule, a group that passes it on or unknown, and
// where its text is a template. The control is the test above.
func TestServedMessageIsRefusedForOneRecipientOrATemplate(t *testing.T) {
	t.Parallel()
	fixed := map[string]any{"message": "Hello"}
	for name, c := range map[string]struct {
		step     map[string]any
		decision string
	}{
		"denied":    {message(fixed, "notify.phone", "notify.denied"), "deny"},
		"unmatched": {message(fixed, "notify.phone", "notify.unmatched"), "deny"},
		"group":     {message(fixed, "notify.phone", "notify.family"), "forwards"},
		"unknown":   {message(fixed, "notify.phone", "notify.nowhere"), "unknown_entity"},
		"template":  {message(map[string]any{"message": "{{ states('light.denied') }}"}, "notify.phone"), "content_refused"},
		"legacy":    {map[string]any{"action": "notify.mobile_app_phone", "data": fixed}, "content_refused"},
	} {
		for _, way := range notifyWays() {
			t.Run(name+" "+way.tool, func(t *testing.T) {
				t.Parallel()
				r, token := way.start(t)
				answer, isError := r.callToolWith(t, token, way.tool, way.args(c.step))
				decision, _, _ := r.lastRecord(t, way.tool)
				if !isError || decision != c.decision || len(r.approvals(t)) != 0 || len(way.posted(r)) != 0 {
					t.Fatalf("isError %t, decision %q, want %q, waiting %+v: %s", isError, decision, c.decision, r.approvals(t), answer)
				}
			})
		}
	}
}

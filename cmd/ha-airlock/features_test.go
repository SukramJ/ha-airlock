// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"net/http"
	"strings"
	"testing"
)

// featureTools are the tools of ADR 0028: each calls a service Core runs
// only on an entity that states the feature in supported_features
// (components/lock/services.py:30, components/alarm_control_panel/services.py:37-55
// @7cabde12812), with the entity it is called on and the feature.
var featureTools = []struct {
	tool, entity, feature string
}{
	{"lock_open", "lock.front_door", "1"},
	{"alarm_control_panel_alarm_arm_home", "alarm_control_panel.house", "1"},
	{"alarm_control_panel_alarm_arm_away", "alarm_control_panel.house", "2"},
	{"alarm_control_panel_alarm_arm_night", "alarm_control_panel.house", "4"},
	{"alarm_control_panel_alarm_arm_vacation", "alarm_control_panel.house", "32"},
}

// featureStates is the state of entity with the given supported_features
// as raw JSON; empty leaves the attribute out.
func featureStates(entity, features string) string {
	attributes := `{}`
	if features != "" {
		attributes = `{"supported_features":` + features + `}`
	}
	return `[{"entity_id":"` + entity + `","state":"locked","attributes":` + attributes + `}]`
}

// A lock or a panel that does not state the feature the service needs is
// refused before the owner is asked, on the server as main builds it (ADR
// 0028): Core would refuse the approved call. Nothing waits and nothing is
// sent, and the record says why and holds the features read. The control is the entity with the
// feature, whose call waits and, once approved, sends the service; and the
// feature gone between the approval and the repeat refuses the repeat.
func TestServedLockOrPanelWithoutTheFeatureIsRefusedBeforeItAsks(t *testing.T) {
	t.Parallel()
	for _, c := range featureTools {
		t.Run(c.tool, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.put(map[string]string{"config/entity_registry/get": lockEntry("demo"), "get_states": featureStates(c.entity, "0")})
			r.setRules(t, readEverything, rule("locks", `{"profile":"local"}`, locksAndPanels, "control", "allow"))
			accessToken := r.authorize(t, "local")
			args := map[string]any{"entity_id": c.entity}

			text, isError := r.callToolWith(t, accessToken, c.tool, args)
			decision, by, _ := r.lastRecord(t, c.tool)
			if !isError || decision != "unsupported" || len(by) != 1 || len(r.approvals(t)) != 0 || len(serviceCalls(r.home, service(c.tool))) != 0 {
				t.Fatalf("without the feature: isError %t, recorded %q by %v, waiting %d: %s", isError, decision, by, len(r.approvals(t)), text)
			}
			// The record holds what was read, the reason of the refusal.
			if facts := r.lastFacts(t, c.tool); facts != "supported_features=0" {
				t.Fatalf("the refusal's record holds the facts %q", facts)
			}

			// The control: every feature but the one needed is still refused,
			// the one needed waits.
			r.put(map[string]string{"get_states": featureStates(c.entity, "63")})
			if text, _ := r.callToolWith(t, accessToken, c.tool, args); !strings.HasPrefix(text, "NOT RUN YET") {
				t.Fatalf("with the feature the call does not wait: %s", text)
			}
			waiting := r.approvals(t)
			if len(waiting) != 1 {
				t.Fatalf("waiting %d, want 1", len(waiting))
			}
			if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
				t.Fatalf("approve: status %d: %s", got.status, got.body)
			}
			// The feature is gone before the repeat: refused, nothing sent.
			r.put(map[string]string{"get_states": featureStates(c.entity, "0")})
			if _, isError := r.callToolWith(t, accessToken, c.tool, args); !isError || len(serviceCalls(r.home, service(c.tool))) != 0 {
				t.Fatalf("the repeat without the feature ran: isError %t", isError)
			}
			if decision, _, _ := r.lastRecord(t, c.tool); decision != "unsupported" {
				t.Fatalf("the repeat without the feature is recorded %q", decision)
			}
			// Back, the approval holds and the service is sent once.
			r.put(map[string]string{"get_states": featureStates(c.entity, "63")})
			if text, isError := r.callToolWith(t, accessToken, c.tool, args); isError || strings.HasPrefix(text, "NOT RUN YET") {
				t.Fatalf("after the approval: isError %t: %s", isError, text)
			}
			if sent := serviceCalls(r.home, service(c.tool)); len(sent) != 1 {
				t.Fatalf("Core received %s, want one call", sent)
			}
		})
	}
}

// A client the rules do not let in learns nothing of the entity's
// features (ADR 0028, decision 3): the check runs after the verdict, so
// with no rule, under a rule that denies and from the remote profile the
// call is refused alike, with and without the feature. The control is
// that the decision and the answer are the rules' own, not unsupported.
func TestServedFeatureRefusalTellsNothingToAClientTheRulesRefuse(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, profile, want string
		rules               []string
	}{
		{"no rule", "local", "deny", []string{readEverything}},
		{"deny", "local", "deny", []string{readEverything, rule("no-locks", `{"profile":"local"}`, locksAndPanels, "control", "deny")}},
		{"remote", "remote", "remote_profile", []string{readEverything, readEverythingRemote, rule("locks-remote", `{"profile":"remote"}`, locksAndPanels, "control", "allow")}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.put(map[string]string{"config/entity_registry/get": lockEntry("demo")})
			r.setRules(t, c.rules...)
			accessToken := r.authorize(t, c.profile)
			args := map[string]any{"entity_id": "lock.front_door"}

			answers := make([]string, 0, 2)
			for _, features := range []string{"0", "1"} {
				r.put(map[string]string{"get_states": featureStates("lock.front_door", features)})
				text, isError := r.callToolWith(t, accessToken, "lock_open", args)
				decision, _, _ := r.lastRecord(t, "lock_open")
				if !isError || decision != c.want {
					t.Fatalf("features %s: isError %t, recorded %q, want %q: %s", features, isError, decision, c.want, text)
				}
				answers = append(answers, text)
			}
			if answers[0] != answers[1] {
				t.Fatalf("the answer tells the feature: %q against %q", answers[0], answers[1])
			}
		})
	}
}

// A lock whose features cannot be read is not asked for (ADR 0028,
// decision 2): no state, or an attribute that is no whole number, is
// unresolved, and nothing waits or is sent. An attribute that is absent
// is Core's None, which Core refuses (helpers/service.py:780-789,
// helpers/entity.py:1212-1213 @7cabde12812): unsupported. The control is
// the lock with the feature, which waits.
func TestServedLockWhoseFeaturesCannotBeReadIsNotAskedFor(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, states, want string
	}{
		{"no state", `[]`, "unresolved"},
		{"text", featureStates("lock.front_door", `"1"`), "unresolved"},
		{"fraction", featureStates("lock.front_door", `1.5`), "unresolved"},
		{"absent", featureStates("lock.front_door", ""), "unsupported"},
		{"null", featureStates("lock.front_door", "null"), "unsupported"},
		{"control", featureStates("lock.front_door", "1"), "ask"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.put(map[string]string{"config/entity_registry/get": lockEntry("demo"), "get_states": c.states})
			r.setRules(t, readEverything, rule("locks", `{"profile":"local"}`, locksAndPanels, "control", "allow"))
			accessToken := r.authorize(t, "local")

			text, isError := r.callToolWith(t, accessToken, "lock_open", map[string]any{"entity_id": "lock.front_door"})
			decision, _, _ := r.lastRecord(t, "lock_open")
			if decision != c.want || len(serviceCalls(r.home, "lock.open")) != 0 {
				t.Fatalf("recorded %q, want %q: %s", decision, c.want, text)
			}
			if c.want == "ask" {
				if len(r.approvals(t)) != 1 {
					t.Fatalf("control: waiting %d: %s", len(r.approvals(t)), text)
				}
				return
			}
			if !isError || len(r.approvals(t)) != 0 {
				t.Fatalf("isError %t, waiting %d: %s", isError, len(r.approvals(t)), text)
			}
		})
	}
}

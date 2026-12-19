// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/redact"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// lockTools are the tools of ADR 0024, with the entity each is called on
// and how the page says the call.
var lockTools = []struct {
	tool, entity, english string
}{
	{"lock_lock", "lock.front_door", "Lock lock.front_door"},
	{"lock_unlock", "lock.front_door", "Unlock lock.front_door"},
	{"lock_open", "lock.front_door", "Unlatch lock.front_door: the door opens"},
	{"alarm_control_panel_alarm_disarm", "alarm_control_panel.house", "Disarm alarm_control_panel.house"},
	{"alarm_control_panel_alarm_arm_home", "alarm_control_panel.house", "Arm alarm_control_panel.house: home"},
	{"alarm_control_panel_alarm_arm_away", "alarm_control_panel.house", "Arm alarm_control_panel.house: away"},
	{"alarm_control_panel_alarm_arm_night", "alarm_control_panel.house", "Arm alarm_control_panel.house: night"},
	{"alarm_control_panel_alarm_arm_vacation", "alarm_control_panel.house", "Arm alarm_control_panel.house: vacation"},
}

// lockEntry is the stand-in's registry entry of a lock or a panel of the
// integration platform, without a device class: neither kind has one the
// lock minimum reads.
func lockEntry(platform string) string {
	return `{"labels":[],"platform":"` + platform + `","name":null,"original_name":"Test","device_id":null,"area_id":null,` +
		`"device_class":null,"original_device_class":null,"entity_category":null}`
}

// service is the tool's service as the stand-in records it.
func service(tool string) string {
	domain, name, _ := strings.Cut(tool, "_")
	if strings.HasPrefix(tool, "alarm_control_panel_") {
		domain, name = "alarm_control_panel", strings.TrimPrefix(tool, "alarm_control_panel_")
	}
	return domain + "." + name
}

const locksAndPanels = `{"domains":["lock","alarm_control_panel"]}`

// everyFeature are the states of the lock and the panel with every
// feature their services require (ADR 0028).
const everyFeature = `[{"entity_id":"lock.front_door","state":"locked","attributes":{"supported_features":1}},` +
	`{"entity_id":"alarm_control_panel.house","state":"disarmed","attributes":{"supported_features":63}}]`

// Every lock and alarm panel tool waits for the owner under a rule that
// allows control, and sends nothing until then (ADR 0024, decision 2): the
// lock minimum raises allow to ask. On the server as main builds it, the
// page says the call, and after the approval the repeated call sends
// exactly the one service on the one entity, and no service data, so no
// code: Core adds the default code the owner stored.
func TestServedLockAndAlarmToolsWaitUnderARuleThatAllows(t *testing.T) {
	t.Parallel()
	for _, c := range lockTools {
		t.Run(c.tool, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.put(map[string]string{"config/entity_registry/get": lockEntry("demo"), "get_states": everyFeature})
			r.setRules(t, readEverything, rule("locks", `{"profile":"local"}`, locksAndPanels, "control", "allow"))
			accessToken := r.authorize(t, "local")
			args := map[string]any{"entity_id": c.entity}

			text, isError := r.callToolWith(t, accessToken, c.tool, args)
			if isError || !strings.HasPrefix(text, "NOT RUN YET") || len(serviceCalls(r.home, service(c.tool))) != 0 {
				t.Fatalf("under a rule that allows: isError %t, sent %d: %s", isError, len(serviceCalls(r.home, service(c.tool))), text)
			}
			if decision, by, _ := r.lastRecord(t, c.tool); decision != "ask" || len(by) != 1 || by[0] != "locks" {
				t.Errorf("recorded as %q by %v, want ask by the rule that allows", decision, by)
			}
			waiting := r.approvals(t)
			if len(waiting) != 1 || waiting[0].Summary != c.english {
				t.Fatalf("the page shows %+v, want %q", waiting, c.english)
			}
			if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
				t.Fatalf("approve: status %d: %s", got.status, got.body)
			}
			if text, isError := r.callToolWith(t, accessToken, c.tool, args); isError || strings.HasPrefix(text, "NOT RUN YET") {
				t.Fatalf("after the approval: isError %t: %s", isError, text)
			}
			sent := serviceCalls(r.home, service(c.tool))
			var call map[string]json.RawMessage
			if len(sent) != 1 || json.Unmarshal(sent[0], &call) != nil ||
				string(call["target"]) != `{"entity_id":["`+c.entity+`"]}` || call["service_data"] != nil || strings.Contains(string(sent[0]), "code") {
				t.Fatalf("Core received %s, want %s on %s alone, without data", sent, service(c.tool), c.entity)
			}
		})
	}
}

// A client of the remote profile is refused every lock and alarm panel
// tool, even under a rule that names its profile and allows control, and
// nothing waits or is sent (ADR 0023, decision 9). The control is the
// local client under the same kind of rule, whose call waits.
func TestServedRemoteClientIsRefusedLockAndAlarm(t *testing.T) {
	t.Parallel()
	for _, c := range lockTools {
		t.Run(c.tool, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.put(map[string]string{"config/entity_registry/get": lockEntry("demo"), "get_states": everyFeature})
			r.setRules(t, readEverything, readEverythingRemote,
				rule("locks-local", `{"profile":"local"}`, locksAndPanels, "control", "allow"),
				rule("locks-remote", `{"profile":"remote"}`, locksAndPanels, "control", "allow"))
			remote, local := r.authorize(t, rules.ProfileRemote), r.authorize(t, rules.ProfileLocal)
			args := map[string]any{"entity_id": c.entity}

			text, isError := r.callToolWith(t, remote, c.tool, args)
			decision, _, _ := r.lastRecord(t, c.tool)
			if !isError || len(serviceCalls(r.home, service(c.tool))) != 0 || len(r.approvals(t)) != 0 || decision != "remote_profile" {
				t.Fatalf("remote: isError %t, waiting %d, recorded %q: %s", isError, len(r.approvals(t)), decision, text)
			}
			if text, _ := r.callToolWith(t, local, c.tool, args); !strings.HasPrefix(text, "NOT RUN YET") || len(r.approvals(t)) != 1 {
				t.Fatalf("control: the local call does not wait (waiting %d): %s", len(r.approvals(t)), text)
			}
		})
	}
}

// A lock or a panel of an integration that forwards what it is told to
// other entities is refused before anything is sent, whatever the rules
// (ADR 0024, decision 5): a lock group's call is expanded by Core to its
// members (helpers/group.py:168-196 @7cabde12812), switch_as_x switches
// the switch it wraps, and a template lock or panel runs the owner's
// actions. The control is the same call on an entity of the demo
// integration, which waits.
func TestServedLockOnAForwardingEntityIsRefused(t *testing.T) {
	t.Parallel()
	for _, platform := range []string{"group", "switch_as_x", "template", "demo"} {
		for _, c := range []struct{ tool, entity string }{
			{"lock_unlock", "lock.front_door"},
			{"alarm_control_panel_alarm_disarm", "alarm_control_panel.house"},
		} {
			t.Run(platform+"/"+c.tool, func(t *testing.T) {
				t.Parallel()
				r := startServer(t, `{"public_url":"`+publicURL+`"}`)
				r.put(map[string]string{"config/entity_registry/get": lockEntry(platform)})
				r.setRules(t, readEverything, rule("locks", `{"profile":"local"}`, locksAndPanels, "control", "allow"))
				accessToken := r.authorize(t, "local")

				text, isError := r.callToolWith(t, accessToken, c.tool, map[string]any{"entity_id": c.entity})
				decision, _, _ := r.lastRecord(t, c.tool)
				if len(serviceCalls(r.home, service(c.tool))) != 0 {
					t.Fatalf("Core received the call: %s", text)
				}
				if platform == "demo" {
					if decision != "ask" || !strings.HasPrefix(text, "NOT RUN YET") {
						t.Fatalf("control: recorded %q: %s", decision, text)
					}
					return
				}
				if !isError || decision != "forwards" || len(r.approvals(t)) != 0 {
					t.Fatalf("isError %t, recorded %q, waiting %d: %s", isError, decision, len(r.approvals(t)), text)
				}
			})
		}
	}
}

// A code a client sends never reaches the audit log, whatever the tool
// and however the call ends (ADR 0024, decision 3): no tool takes one, so
// every such call is refused, and the record of a refused call keeps its
// arguments. On the server as main builds it, a call of a control tool
// with a code, and of a tool that does not exist with a nested PIN and a
// default code, leave the mark in the log where each value was; the
// entity's identifier beside them is still there, so the arguments were
// recorded at all.
func TestACodeInTheArgumentsNeverReachesTheAuditLog(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.setRules(t, readEverything)
	accessToken := r.authorize(t, "local")

	calls := []struct {
		tool string
		args any // whatever encodes to the arguments
	}{
		{tool: "light_turn_on", args: map[string]any{"entity_id": "light.control_one", "code": "q471100"}},
		{tool: "lock_set_code", args: map[string]any{"entity_id": "lock.control_two", "options": map[string]any{"Default_Code": "q471101", "pin": 471102}}},
		// Arguments that are not an object, here an object encoded once
		// more as a string, are kept as a fact only: their keys are not
		// keys to the redaction.
		{tool: "lock_unlock", args: `{"entity_id":"lock.control_three","code":"q471103","alarm_code":"q471104"}`},
		{tool: "light_turn_on", args: map[string]any{"entity_id": "light.control_four", "user_code": "q471105", "zip_code": "kept-10115"}},
	}
	for _, c := range calls {
		if _, isError := r.callToolWith(t, accessToken, c.tool, c.args); !isError {
			t.Fatalf("%s with a code was not refused", c.tool)
		}
	}
	text := r.auditText(t)
	// Each code holds a letter no hex string has, so a hash of the log
	// cannot hold it by chance; the one number is looked for as a JSON
	// value, after its colon, which no hash holds either.
	for _, secret := range []string{"q471100", "q471101", ":471102", "q471103", "q471104", "q471105"} {
		if strings.Contains(text, secret) {
			t.Errorf("the audit log holds the code %s", secret)
		}
	}
	for _, kept := range []string{"light.control_one", "lock.control_two", "kept-10115"} {
		if !strings.Contains(text, kept) {
			t.Errorf("control: the audit log does not hold %s, the arguments were not recorded", kept)
		}
	}
	if strings.Count(text, redact.Mark) < 3 {
		t.Errorf("the audit log holds the mark fewer than three times:\n%s", text)
	}
}

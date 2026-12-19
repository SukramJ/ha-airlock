// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// textEntry is the registry entry of a text entity in the mode given, as
// Core's extended dict states it in its capabilities
// (components/text/entity.py:57-64 @4bd327bcfb7).
func textEntry(mode string) string {
	return `{"labels":[],"platform":"demo","name":null,"original_name":"Pin","device_id":null,"area_id":null,` +
		`"device_class":null,"original_device_class":null,"entity_category":null,"capabilities":{"mode":"` + mode + `"}}`
}

// A text in password mode is never set through the server, on the server
// as main builds it (ADR 0033, O2): a client of the remote profile is
// refused by the lock minimum before anything is read, and a local one
// is refused by the tool once the mode is read, before the owner is
// asked. Nothing waits and nothing is sent, and the value tried is in no
// record. The control: the same text in text mode runs by the rule at
// once, its value on record.
func TestServedPasswordTextIsRefusedBeforeTheOwnerIsAsked(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"password", "text"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.put(map[string]string{
				"config/entity_registry/get": textEntry(mode),
				"get_states":                 `[{"entity_id":"text.pin","state":"","attributes":{"mode":"` + mode + `"}}]`,
			})
			pin := `{"entities":["text.pin"]}`
			r.setRules(t, readEverything, readEverythingRemote,
				rule("pin-local", `{"profile":"local"}`, pin, "control", "allow"),
				rule("pin-remote", `{"profile":"remote"}`, pin, "control", "allow"))
			remote, local := r.authorize(t, rules.ProfileRemote), r.authorize(t, rules.ProfileLocal)
			// The value tried is one no hash, time or number in the audit
			// text can hold: a run of digits occurs there by chance.
			const tried = "pin-Zq!x"
			args := map[string]any{"entity_id": "text.pin", "value": tried}
			guarded := mode == "password"

			text, isError := r.callToolWith(t, remote, "text_set_value", args)
			decision, _, _ := r.lastRecord(t, "text_set_value")
			if refused := isError && decision == "remote_profile"; refused != guarded {
				t.Fatalf("remote: isError %t, recorded %q: %s", isError, decision, text)
			}
			sent := len(serviceCalls(r.home, "text.set_value"))
			text, isError = r.callToolWith(t, local, "text_set_value", args)
			_, _, result := r.lastRecord(t, "text_set_value")
			refused := isError && strings.Contains(result, "password mode") && len(r.approvals(t)) == 0
			if refused != guarded || (len(serviceCalls(r.home, "text.set_value")) == sent) != guarded {
				t.Fatalf("local: isError %t, recorded %q, waiting %d, sent %d after %d: %s",
					isError, result, len(r.approvals(t)), len(serviceCalls(r.home, "text.set_value")), sent, text)
			}
			if facts := r.lastFacts(t, "text_set_value"); facts != `text_mode="`+mode+`"` {
				t.Fatalf("the record holds the facts %q", facts)
			}
			if recorded := strings.Contains(r.auditText(t), tried); recorded == guarded {
				t.Fatalf("the value tried is on record: %t, want %t", recorded, !guarded)
			}
		})
	}
}

// A date sent to a helper that holds a time alone is refused before the
// owner is asked, on the server as main builds it (ADR 0033, N4): Core
// would refuse it, as the value holds no part the helper holds. The control: a time to the same
// helper runs by the rule, sent under the key time.
func TestServedDateSentToATimeHelperIsRefusedBeforeTheOwnerIsAsked(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.put(map[string]string{
		"config/entity_registry/get": lockEntry("input_datetime"),
		"get_states": `[{"entity_id":"input_datetime.wake","state":"07:00:00",` +
			`"attributes":{"has_date":false,"has_time":true,"editable":true}}]`,
	})
	r.setRules(t, readEverything, rule("wake", `{"profile":"local"}`, `{"entities":["input_datetime.wake"]}`, "control", "allow"))
	local := r.authorize(t, rules.ProfileLocal)

	text, isError := r.callToolWith(t, local, "input_datetime_set_datetime", map[string]any{"entity_id": "input_datetime.wake", "value": "2026-12-20"})
	_, _, result := r.lastRecord(t, "input_datetime_set_datetime")
	if !isError || !strings.Contains(result, "holds a time alone") || len(r.approvals(t)) != 0 ||
		len(serviceCalls(r.home, "input_datetime.set_datetime")) != 0 {
		t.Fatalf("a date: isError %t, recorded %q: %s", isError, result, text)
	}
	if facts := r.lastFacts(t, "input_datetime_set_datetime"); facts != "datetime_kind=false,true" {
		t.Fatalf("the record holds the facts %q", facts)
	}

	text, isError = r.callToolWith(t, local, "input_datetime_set_datetime", map[string]any{"entity_id": "input_datetime.wake", "value": "06:30:00"})
	sent := serviceCalls(r.home, "input_datetime.set_datetime")
	if isError || len(sent) != 1 || !strings.Contains(string(sent[0]), `"time":"06:30:00"`) {
		t.Fatalf("a time: isError %t, sent %s: %s", isError, sent, text)
	}
}

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/phrase"
)

// Each App action states its one App in the server's words, acts on that
// slug alone, and sends its one service with the data {app: slug} and
// nothing else: no target, no other key (ADR 0019, decision 4).
func TestAppActionsSendTheirServiceWithTheSlugAlone(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]struct {
		service string
		form    phrase.Form
		done    string
	}{
		"app_start":   {"app_start", phrase.StartApp, "start"},
		"app_stop":    {"app_stop", phrase.StopApp, "stop"},
		"app_restart": {"app_restart", phrase.RestartApp, "restart"},
	} {
		tool, ok := catalog.Lookup(name)
		if !ok || tool.Tier != catalog.R3 {
			t.Fatalf("%s: not an R3 tool of the catalogue", name)
		}
		action, err := tool.Act(json.RawMessage(`{"app":"core_samba"}`), catalog.Facts{})
		if err != nil || action.Sentence != (phrase.Sentence{Form: want.form, Object: "core_samba"}) ||
			len(action.Entities) != 1 || action.Entities[0] != "core_samba" {
			t.Errorf("%s: action %+v, %v", name, action, err)
		}
		out, core, err := runTool(t, name, `{"app":"core_samba"}`, `null`)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		sent := `{"domain":"hassio","service":"` + want.service + `","service_data":{"app":"core_samba"}}`
		if len(core.commands) != 1 || core.commands[0] != "call_service" || core.params[0] != sent {
			t.Errorf("%s: sent %v %v", name, core.commands, core.params)
		}
		if out != `{"app":"core_samba","done":"`+want.done+`"}` {
			t.Errorf("%s: result %s", name, out)
		}
	}
}

// What is no slug of the shape Core admits, and the word by which the
// Supervisor names the App that asks, are refused before Home Assistant
// is asked anything. The control is the valid slug above.
func TestAppActionsRefuseWhatIsNoSlug(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"app_start", "app_stop", "app_restart"} {
		tool, _ := catalog.Lookup(name)
		for _, args := range []string{
			`{"app":"self"}`, `{"app":"SELF"}`, `{"app":""}`, `{"app":null}`, `{"app":"core samba"}`,
			`{"app":"core_samba\n"}`, `{"app":"../x"}`, `{}`, `{"app":"core_samba","entity_id":"update.x"}`,
			`{"app":"` + strings.Repeat("a", 129) + `"}`, `[]`,
		} {
			if got, err := tool.Subjects.Named(json.RawMessage(args)); err == nil {
				t.Errorf("%s: named %v of %s", name, got, args)
			}
			if _, err := tool.Act(json.RawMessage(args), catalog.Facts{}); err == nil {
				t.Errorf("%s: Act took %s", name, args)
			}
			if _, core, err := runTool(t, name, args, `null`); err == nil || len(core.commands) != 0 {
				t.Errorf("%s: the handler took %s or asked Home Assistant: %v", name, args, core.commands)
			}
		}
	}
}

// Core's refusal carries the Supervisor's message, which for a start can
// quote the App's options, a password among them: the tool passes on the
// code, never the words. The control is the code, which is there.
func TestARefusedAppActionCarriesNotTheSupervisorsText(t *testing.T) {
	t.Parallel()
	tool, _ := catalog.Lookup("app_start")
	message := "Failed to start app core_samba: App core_samba has invalid options: expected int for dictionary " +
		"value @ data['password']. Got '" + backupCanary + "'"
	core := declared(t, "app_start", refusingCore{&hacore.CommandError{Code: "home_assistant_error", Message: message}}, false)
	_, err := tool.Handler(context.Background(), core, json.RawMessage(`{"app":"core_samba"}`))
	if err == nil || strings.Contains(err.Error(), backupCanary) || !strings.Contains(err.Error(), "home_assistant_error") {
		t.Fatalf("error %v", err)
	}
}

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

// systemTested are the tools of R3 this file tests.
var systemTested = []string{"backup_create", "core_restart", "app_start", "app_stop", "app_restart", "update_install"}

const backupCanary = "canary-7f3a9e"

// backupInfoAnswer is backup/info as Core builds it
// (components/backup/websocket.py:76-99 @7cabde12812), with the canary in
// every field backup_list leaves out and in fields Core does not send.
const backupInfoAnswer = `{
  "agent_errors": {"cloud.cloud": "login failed for ` + backupCanary + `"},
  "agent_error_translations": {"cloud.cloud": {"message": "` + backupCanary + `"}},
  "backups": [{
    "addons": [{"name": "SSH", "slug": "core_ssh", "version": "1.0"}],
    "agents": {"hassio.local": {"protected": true, "size": 1024}},
    "backup_id": "abc123",
    "date": "2026-12-07T08:00:00+01:00",
    "database_included": true,
    "extra_metadata": {"instance_id": "` + backupCanary + `", "with_automatic_settings": true},
    "failed_addons": [],
    "failed_agent_ids": [],
    "failed_folders": [],
    "folders": ["share"],
    "homeassistant_included": true,
    "homeassistant_version": "2026.12.0",
    "name": "Automatic backup 2026.12.0",
    "password": "` + backupCanary + `",
    "with_automatic_settings": true
  }],
  "last_attempted_automatic_backup": "2026-12-07T08:00:00+01:00",
  "last_completed_automatic_backup": "2026-12-07T08:01:00+01:00",
  "last_action_event": {"manager_state": "create_backup", "reason": "` + backupCanary + `", "stage": null, "state": "failed"},
  "next_automatic_backup": null,
  "next_automatic_backup_additional": false,
  "create_backup": {"password": "` + backupCanary + `"},
  "state": "idle"
}`

// G9: backup_list passes on the fields it names and nothing else: no
// password, not the agents' errors as text, not the instance's id. Every
// field it keeps is there.
func TestBackupListCarriesNoPassword(t *testing.T) {
	t.Parallel()
	out, core, err := runTool(t, "backup_list", `{}`, backupInfoAnswer)
	if err != nil {
		t.Fatal(err)
	}
	if len(core.commands) != 1 || core.commands[0] != "backup/info" || core.params[0] != "null" {
		t.Fatalf("sent %v %v, want backup/info without parameters", core.commands, core.params)
	}
	if strings.Contains(out, backupCanary) {
		t.Fatalf("the result carries what it leaves out: %s", out)
	}
	for _, kept := range []string{
		`"agents_with_errors":["cloud.cloud"]`, `"backup_id":"abc123"`, `"state":"idle"`,
		`"agents":{"hassio.local":{"protected":true,"size":1024}}`, `"with_automatic_settings":true`,
		`"last_completed_automatic_backup":"2026-12-07T08:01:00+01:00"`, `"slug":"core_ssh"`,
	} {
		if !strings.Contains(out, kept) {
			t.Errorf("the result lacks %s: %s", kept, out)
		}
	}
	if _, _, err := runTool(t, "backup_list", `{"agent_id":"hassio.local"}`, backupInfoAnswer); err == nil {
		t.Error("backup_list took an argument")
	}
}

// An instance without backups lists none, never null.
func TestBackupListOfNoBackupsIsAnEmptyList(t *testing.T) {
	t.Parallel()
	out, _, err := runTool(t, "backup_list", ``, `{"agent_errors":{},"backups":[],"state":"idle"}`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"backups":[]`) || !strings.Contains(out, `"agents_with_errors":[]`) {
		t.Fatalf("result: %s", out)
	}
}

// backup_create states the backup in the server's words, acts on no
// entity, and sends its one command without parameters: it takes no
// argument a client could shape.
func TestBackupCreateSendsItsCommandWithoutParameters(t *testing.T) {
	t.Parallel()
	tool, _ := catalog.Lookup("backup_create")
	action, err := tool.Act(json.RawMessage(`{}`), catalog.Facts{})
	if err != nil || action.Sentence != (phrase.Sentence{Form: phrase.StartBackup}) || len(action.Entities) != 0 {
		t.Fatalf("action %+v, %v", action, err)
	}
	for _, args := range []string{`{"password":"x"}`, `{"agent_ids":["hassio.local"]}`, `[]`} {
		if _, err := tool.Act(json.RawMessage(args), catalog.Facts{}); err == nil {
			t.Errorf("Act took %s", args)
		}
		if _, _, err := runTool(t, "backup_create", args, `{}`); err == nil {
			t.Errorf("the handler took %s", args)
		}
	}

	out, core, err := runTool(t, "backup_create", `{}`, `{"backup_job_id":"job-1"}`)
	if err != nil {
		t.Fatal(err)
	}
	if len(core.commands) != 1 || core.commands[0] != "backup/generate_with_automatic_settings" || core.params[0] != "null" {
		t.Fatalf("sent %v %v", core.commands, core.params)
	}
	if out != `{"started":true,"backup_job_id":"job-1"}` {
		t.Fatalf("result %s", out)
	}
}

// core_restart states the restart in the server's words, acts on no
// entity, and sends the one service it declares with no target and no
// data: no safe mode a client could ask for.
func TestCoreRestartSendsTheBareService(t *testing.T) {
	t.Parallel()
	tool, _ := catalog.Lookup("core_restart")
	action, err := tool.Act(json.RawMessage(`{}`), catalog.Facts{})
	if err != nil || action.Sentence != (phrase.Sentence{Form: phrase.RestartCore}) || len(action.Entities) != 0 {
		t.Fatalf("action %+v, %v", action, err)
	}
	for _, args := range []string{`{"safe_mode":true}`, `{"entity_id":"homeassistant.core"}`, `[]`} {
		if _, err := tool.Act(json.RawMessage(args), catalog.Facts{}); err == nil {
			t.Errorf("Act took %s", args)
		}
		if _, _, err := runTool(t, "core_restart", args, `null`); err == nil {
			t.Errorf("the handler took %s", args)
		}
	}

	out, core, err := runTool(t, "core_restart", `{}`, `null`)
	if err != nil {
		t.Fatal(err)
	}
	if len(core.commands) != 1 || core.commands[0] != "call_service" || core.params[0] != `{"domain":"homeassistant","service":"restart"}` {
		t.Fatalf("sent %v %v", core.commands, core.params)
	}
	if out != `{"restart_requested":true}` {
		t.Fatalf("result %s", out)
	}
}

// Core's refusal over an invalid configuration quotes an option's value,
// which can be a resolved secret: core_restart passes on the code, never
// Core's words. The control is the code, which is there.
func TestARefusedRestartCarriesNotCoresText(t *testing.T) {
	t.Parallel()
	tool, _ := catalog.Lookup("core_restart")
	message := "The system cannot restart because the configuration is not valid: Invalid config for 'x': " +
		"expected int for dictionary value 'x->api_key', got '" + backupCanary + "'"
	_, err := tool.Handler(context.Background(), declared(t, "core_restart", refusingCore{&hacore.CommandError{Code: "home_assistant_error", Message: message}}, false), json.RawMessage(`{}`))
	if err == nil || strings.Contains(err.Error(), backupCanary) || !strings.Contains(err.Error(), "home_assistant_error") {
		t.Fatalf("error %v", err)
	}
}

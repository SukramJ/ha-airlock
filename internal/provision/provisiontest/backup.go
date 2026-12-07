// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package provisiontest

import (
	"encoding/json"
	"fmt"
)

// Backup stands in for Core's backup manager as far as the backup tools
// reach it: backup/info and backup/generate_with_automatic_settings
// (components/backup/websocket.py:66-100, :265-291 @7cabde12812).
type Backup struct {
	// Agents are the backup locations the stored settings name. With none
	// a backup is refused, as Core refuses it (measured, notes/
	// adr0018-system-actions-plan.md §6a).
	Agents []string
	// State is the manager's state: "idle", or "create_backup" from a
	// start until the test sets it back. A start while it is not idle is
	// refused, as Core refuses it (components/backup/manager.py:1161-1162).
	State string
	// Started counts the backups started; each is listed as a backup.
	Started int
}

// backupCommand answers the backup commands, with the code Core answers a
// refusal with: a HomeAssistantError becomes home_assistant_error
// (components/websocket_api/connection.py:385-386 @7cabde12812).
func (h *Home) backupCommand(commandType string) (result, errorCode string) {
	b := h.Backup
	switch commandType {
	case "backup/info":
		backups := make([]map[string]any, 0, b.Started)
		for i := 1; i <= b.Started; i++ {
			backups = append(backups, map[string]any{
				"addons": []any{}, "agents": map[string]any{"hassio.local": map[string]any{"protected": false, "size": 1024}},
				"backup_id": fmt.Sprintf("backup-%d", i), "date": "2026-12-07T08:00:00+01:00", "database_included": true,
				"extra_metadata": map[string]any{"instance_id": "instance"}, "failed_addons": []any{}, "failed_agent_ids": []any{},
				"failed_folders": []any{}, "folders": []any{}, "homeassistant_included": true, "homeassistant_version": "2026.12.0",
				"name": "Automatic backup", "with_automatic_settings": true,
			})
		}
		raw, _ := json.Marshal(map[string]any{
			"agent_errors": map[string]any{}, "agent_error_translations": map[string]any{}, "backups": backups,
			"last_action_event": nil, "last_attempted_automatic_backup": nil, "last_completed_automatic_backup": nil,
			"next_automatic_backup": nil, "next_automatic_backup_additional": false, "state": b.state(),
		})
		return string(raw), ""
	case "backup/generate_with_automatic_settings":
		if b.state() != "idle" || len(b.Agents) == 0 {
			return "", "home_assistant_error"
		}
		b.Started++
		b.State = "create_backup"
		return fmt.Sprintf(`{"backup_job_id":"job-%d"}`, b.Started), ""
	}
	return "", "unknown_command"
}

func (b *Backup) state() string {
	if b.State == "" {
		return "idle"
	}
	return b.State
}

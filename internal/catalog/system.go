// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/phrase"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// The backup commands of Core that a tool declares (ADR 0018, decision 5):
// the list of backups and the manager's state
// (components/backup/websocket.py:66-100 @7cabde12812), and a backup with
// the settings stored in Core, which takes no argument (:265-291).
const (
	backupInfoCommand   = "backup/info"
	backupCreateCommand = "backup/generate_with_automatic_settings"
)

// systemTools are the system actions and the read that shows what they
// did (ADR 0018).
func systemTools() []Tool {
	return []Tool{backupList(), backupCreate(), coreRestart()}
}

// backupList reads the backups and whether one is being made.
func backupList() Tool {
	return Tool{
		Name:  "backup_list",
		Title: "List backups",
		Description: "Returns the backups Home Assistant knows in its backup locations: id, name, date, " +
			"per location its size and whether it is encrypted, what it holds, and whether it was made with the " +
			"automatic settings; and the backup manager's state (create_backup while a backup is made) with the " +
			"times of the last and the next automatic backup. The newest 100, newest first; truncated is true where " +
			"there are more. A location that could not be listed is named " +
			"without its error. It holds no password and no encryption key.",
		Tier:  R0,
		Class: rules.Diagnose, Subjects: Subjects{Source: SourceNone},
		Endpoints:   []Endpoint{Command(backupInfoCommand)},
		InputSchema: json.RawMessage(`{"type": "object", "properties": {}, "additionalProperties": false}`),
		Handler:     runBackupList,
	}
}

// backupsMost bounds the backups backup_list returns: Core answers all it
// knows, in no order (components/backup/manager.py:730-785 @cdb49efc161).
const backupsMost = 100

// newestBackups sorts the backups by when they were made, newest first, and
// cuts them to backupsMost. One without a readable date is the oldest.
func newestBackups(backups []backupItem) (kept []backupItem, truncated bool) {
	made := func(b backupItem) time.Time {
		at, _ := time.Parse(time.RFC3339, b.Date)
		return at
	}
	slices.SortStableFunc(backups, func(a, b backupItem) int { return made(b).Compare(made(a)) })
	if len(backups) <= backupsMost {
		return backups, false
	}
	return backups[:backupsMost], true
}

// backupInfo is what backup_list passes on of Core's answer: the fields
// named here and nothing else (ADR 0018, decision 5). Core's answer is
// built at components/backup/websocket.py:76-99, a backup's fields at
// models.py:36-48 and manager.py:96-104 @7cabde12812. Left out are the
// agents' errors as text (websocket.py:80-82, the exception's own words),
// their translations, the last action event, the flag of an additional
// automatic backup (:95-97) and a backup's extra metadata, which holds the
// instance's id: a field Core adds later is left out too, until it is
// named here. An agent's id is kept: it names the backup location, and
// for some integrations it is derived from the account
// (components/backup/agent.py:39).
type backupInfo struct {
	Backups []backupItem `json:"backups"`
	// Truncated says there are more backups than the list holds.
	Truncated     bool    `json:"truncated"`
	State         string  `json:"state"`
	LastAttempted *string `json:"last_attempted_automatic_backup"`
	LastCompleted *string `json:"last_completed_automatic_backup"`
	NextAutomatic *string `json:"next_automatic_backup"`
	// AgentErrors are only the locations whose list failed.
	AgentErrors []string `json:"agents_with_errors"`
}

type backupItem struct {
	BackupID              string                 `json:"backup_id"`
	Name                  string                 `json:"name"`
	Date                  string                 `json:"date"`
	Agents                map[string]backupAgent `json:"agents"`
	Addons                []backupAddon          `json:"addons"`
	Folders               []string               `json:"folders"`
	DatabaseIncluded      bool                   `json:"database_included"`
	HomeAssistantIncluded bool                   `json:"homeassistant_included"`
	HomeAssistantVersion  *string                `json:"homeassistant_version"`
	WithAutomaticSettings *bool                  `json:"with_automatic_settings"`
	FailedAgentIDs        []string               `json:"failed_agent_ids"`
	FailedAddons          []backupAddon          `json:"failed_addons"`
	FailedFolders         []string               `json:"failed_folders"`
}

// backupAgent is one location of a backup. Core's size is an integer
// (components/backup/manager.py:89-94); it is passed on as the number it
// is, so that an agent that reports another kind of number does not make
// the whole list fail.
type backupAgent struct {
	Protected bool        `json:"protected"`
	Size      json.Number `json:"size"`
}

type backupAddon struct {
	Slug    string  `json:"slug"`
	Name    *string `json:"name"`
	Version *string `json:"version"`
}

func runBackupList(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
	if err := decodeArgs(args, &struct{}{}); err != nil {
		return nil, err
	}
	// The list of failed locations is set below from Core's map, whatever
	// the embedded field decoded.
	var answer struct {
		backupInfo
		AgentErrors map[string]json.RawMessage `json:"agent_errors"`
	}
	if err := core.Call(ctx, backupInfoCommand, nil, &answer); err != nil {
		return nil, fmt.Errorf("%s: %w", backupInfoCommand, err)
	}
	info := answer.backupInfo
	info.AgentErrors = make([]string, 0, len(answer.AgentErrors))
	for agent := range answer.AgentErrors {
		info.AgentErrors = append(info.AgentErrors, agent)
	}
	slices.Sort(info.AgentErrors)
	if info.Backups == nil {
		info.Backups = []backupItem{}
	}
	info.Backups, info.Truncated = newestBackups(info.Backups)
	out, err := json.Marshal(info)
	if err != nil {
		return nil, fmt.Errorf("encode result: %w", err)
	}
	return out, nil
}

// backupCreate starts a backup with the settings the owner stored in Home
// Assistant. It takes no argument, so nothing of it is the model's to
// shape: not the locations, not the contents, not the password (ADR 0018,
// decision 5).
func backupCreate() Tool {
	return Tool{
		Name:  "backup_create",
		Title: "Start a backup",
		Description: "Starts a backup of Home Assistant with the settings stored in Home Assistant's backup " +
			"settings: locations, contents, name and encryption. It takes no arguments. It returns when the backup " +
			"has started, with its job id; backup_list shows when it is done. Under the stored retention a new " +
			"automatic backup may remove older automatic backups. Home Assistant refuses it while another backup " +
			"is being made and when no backup location is set; after an error, backup_list shows whether a backup " +
			"is being made. Where the stored contents include ha-airlock, it keeps running: it writes a snapshot of " +
			"its data folder first, from which a restore starts. Every call waits for an administrator's approval, " +
			"unless a work session covers it, and cannot be undone.",
		Tier:      R3,
		InSession: true,
		Class:     rules.SystemBackup, Subjects: Subjects{Source: SourceNone},
		Endpoints:   []Endpoint{Command(backupCreateCommand)},
		InputSchema: json.RawMessage(`{"type": "object", "properties": {}, "additionalProperties": false}`),
		Act: func(args json.RawMessage, _ Facts) (Action, error) {
			if err := decodeArgs(args, &struct{}{}); err != nil {
				return Action{}, err
			}
			return Action{Sentence: phrase.Sentence{Form: phrase.StartBackup}}, nil
		},
		Handler: runBackupCreate,
	}
}

func runBackupCreate(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
	if err := decodeArgs(args, &struct{}{}); err != nil {
		return nil, err
	}
	// Core answers once the backup is started, with the job's id
	// (components/backup/websocket.py:291, manager.py:82-85 @7cabde12812).
	// A busy manager is refused before anything starts
	// (manager.py:1161-1162); stored settings without a location are
	// refused after the attempt is stamped (:1164-1166, :1222-1229), and
	// Core raises a repair issue for the failed automatic backup
	// (:1199-1200). Both come with a code Core gives any failure too
	// (home_assistant_error), which is not proof that nothing was started:
	// the gate records an unknown outcome with Core's error (ADR 0016), and
	// backup_list shows the state.
	var started struct {
		BackupJobID string `json:"backup_job_id"`
	}
	if err := core.Call(ctx, backupCreateCommand, nil, &started); err != nil {
		return nil, fmt.Errorf("%s: %w", backupCreateCommand, err)
	}
	out, err := json.Marshal(struct {
		Started     bool   `json:"started"`
		BackupJobID string `json:"backup_job_id"`
	}{Started: true, BackupJobID: started.BackupJobID})
	if err != nil {
		return nil, fmt.Errorf("encode result: %w", err)
	}
	return out, nil
}

// coreRestart restarts Home Assistant's Core. It takes no argument and
// sends the service with no data: no safe mode, never a stop (ADR 0018,
// decision 6).
func coreRestart() Tool {
	return Tool{
		Name:  "core_restart",
		Title: "Restart Home Assistant Core",
		Description: "Restarts Home Assistant Core. It takes no arguments. Home Assistant checks its configuration " +
			"first and refuses the restart, with an error, when the configuration is not valid. Until Core is back, " +
			"every automation stops and no tool can reach Home Assistant. A restart that runs gives no answer: the " +
			"call ends with its outcome unknown, and the next call after Core is back shows the result. Every call " +
			"waits for an administrator's approval and cannot be undone.",
		Tier:  R3,
		Class: rules.SystemRestart, Subjects: Subjects{Source: SourceNone},
		Endpoints:   []Endpoint{Service("homeassistant", "restart")},
		InputSchema: json.RawMessage(`{"type": "object", "properties": {}, "additionalProperties": false}`),
		Act: func(args json.RawMessage, _ Facts) (Action, error) {
			if err := decodeArgs(args, &struct{}{}); err != nil {
				return Action{}, err
			}
			return Action{Sentence: phrase.Sentence{Form: phrase.RestartCore}}, nil
		},
		Handler: runCoreRestart,
	}
}

func runCoreRestart(ctx context.Context, core Core, args json.RawMessage) (json.RawMessage, error) {
	if err := decodeArgs(args, &struct{}{}); err != nil {
		return nil, err
	}
	// Core checks the configuration before it restarts and refuses over an
	// invalid one with an error answer
	// (components/homeassistant/services.py:154-172 @7cabde12812), as it
	// does during a database upgrade (:144-147); on a Supervisor system the
	// restart that passes is handed to the Supervisor
	// (components/hassio/__init__.py:567-577). Measured: that restart
	// closes the connection without an answer (plan §6a), so the gate
	// records the call's outcome as unknown (ADR 0016). An answer that does
	// come is passed on as the request accepted.
	params := struct {
		Domain  string `json:"domain"`
		Service string `json:"service"`
	}{Domain: "homeassistant", Service: "restart"}
	var answer json.RawMessage
	if err := core.Call(ctx, "call_service", params, &answer); err != nil {
		// Core's refusal over an invalid configuration quotes the
		// configuration, an option's value included, which can be a
		// resolved secret that no redaction pattern knows
		// (config.py:496-503 @7cabde12812). The client is told the code,
		// as for a control tool's refusal; the reason is in Home
		// Assistant's log and notification.
		var refused *hacore.CommandError
		if errors.As(err, &refused) {
			return nil, fmt.Errorf("call_service homeassistant.restart: Home Assistant refused the restart (%s); "+
				"it refuses one over an invalid configuration or during a database upgrade, its log says why", refused.Code)
		}
		return nil, fmt.Errorf("call_service homeassistant.restart: %w", err)
	}
	return json.RawMessage(`{"restart_requested":true}`), nil
}

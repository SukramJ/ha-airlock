// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// Forecast is what the gate would do with a call up to the approval,
// found by the steps the call itself passes. What happens after it is not
// foreseen: whether the owner approves, whether the tool or the write
// fails, what a list's filter leaves out.
type Forecast struct {
	// Halted reports that the kill switch is engaged: the call would be
	// refused for that alone. The rest says what it meets once released.
	Halted bool
	// Verdict is what the rules decided, or the stop that refuses the
	// call besides them; its Effect is empty where the call stopped
	// before the rules were asked.
	Verdict Verdict
	// Decision, Rules and Result are what the call's audit record would
	// hold up to the approval. Result is empty where the call goes on, and
	// otherwise the refusal as the record has it, redacted.
	Decision string
	Rules    []string
	Result   string
	// Stopped reports that the call would be refused before the approval;
	// Message is what its client would be told.
	Stopped bool
	Message string
	// NeedsApproval reports that the call would wait for the owner. It is
	// true for every change of configuration that is not stopped.
	NeedsApproval bool
	// InSession reports that the open work session covers the call, so that
	// it would run without waiting. A decision an administrator took on the
	// very call comes before the session and is not foreseen.
	InSession bool
	// Object is what a change of configuration would change; empty for a
	// creation and for the other tiers.
	Object string
}

// WhatIf foresees a call of the caller with the arguments under the rule
// set, as Call would decide it: through the same preflight, with Home
// Assistant as it is now. Nothing runs: no tool, no write, no approval is
// asked for, nothing counts against the caller's allowance and nothing is
// written to the audit log. Home Assistant is reached only through a Core
// that passes reading commands, so a tool's plan that wrote would be
// refused, not carried out. The set, with its hash, is the one the asker read and shows;
// the kill switch is reported, not obeyed.
func (g *Gate) WhatIf(ctx context.Context, set []rules.Rule, rulesHash string, caller rules.Caller, toolName string, args json.RawMessage) Forecast {
	f := Forecast{Halted: g.halted()}
	// The entry is a scratch pad for the preflight's notes; it is never
	// appended to the audit log.
	scratch := audit.Entry{Event: "tool_call", Tool: toolName, Client: caller.Client, Arguments: g.keptArguments(toolName, args)}
	if caller.Client == "" {
		f.Decision, f.Result, f.Stopped, f.Message = "unauthenticated", "refused", true, "the caller is not authenticated"
		return f
	}
	runCtx, cancel := context.WithTimeout(ctx, g.timeout)
	defer cancel()

	c, stopped := g.preflight(runCtx, readOnly{core: g.core}, set, caller, toolName, args, &scratch)
	f.Verdict, f.Decision, f.Rules, f.Result = c.verdict, scratch.Decision, scratch.Rules, scratch.Result
	if stopped != nil {
		f.Stopped, f.Message = true, stopped.Message
		return f
	}
	f.NeedsApproval = c.key != "" || alwaysApproved(c.tool.Tier)
	if f.NeedsApproval && g.session != nil {
		call := c.sessionCall(caller, set, rulesHash, args)
		f.InSession = call != nil && g.session.Covers(ctx, call)
	}
	f.Object = c.plan.Object
	return f
}

// errNotRead is what readOnly answers for a command that is not a read.
var errNotRead = errors.New("a forecast sends Home Assistant no command but a read")

// readOnly is Home Assistant's Core for a forecast. It passes the reading
// commands the preflight sends — the states and the registries' lists and
// entries — and REST GETs, and refuses every other, so that "nothing ran" does not rest
// on every tool's plan keeping to reading.
type readOnly struct {
	core catalog.Core
}

// Call passes a reading command on and refuses every other.
func (r readOnly) Call(ctx context.Context, command string, params, out any) error { //nolint:revive // command-specific JSON: any is the encoding/json contract
	if !readsOnly(command) {
		return fmt.Errorf("%w: %s", errNotRead, command)
	}
	return r.core.Call(ctx, command, params, out)
}

// Do passes a REST GET on and refuses every other method.
func (r readOnly) Do(ctx context.Context, method, path, key string, body, out any) error { //nolint:revive // endpoint-specific JSON: any is the encoding/json contract
	if method != http.MethodGet {
		return fmt.Errorf("%w: %s %s", errNotRead, method, path)
	}
	return r.core.Do(ctx, method, path, key, body, out)
}

// Text passes a text read on: it is a GET.
func (r readOnly) Text(ctx context.Context, path, key string, query catalog.Query) (catalog.Text, error) {
	return r.core.Text(ctx, path, key, query)
}

// readsOnly says whether a command only reads: get_states and the registries'
// list and get commands, the entity registry's entries by id, which the
// check of configuration that acts reads (resolve.ReadSnapshot), and
// get_config, from which the gate reads a fact a sentence needs; and the
// two reads of the tools of R0 that fit no pattern, repairs/list_issues
// (homeassistant/components/repairs/websocket_api.py:90-119) and
// logbook/get_events (homeassistant/components/logbook/websocket_api.py:453-520),
// both at core 640ddbbc619, which only answer.
func readsOnly(command string) bool {
	return command == "get_states" || command == "get_config" || command == "config/entity_registry/get_entries" || command == "search/related" ||
		// A dashboard's configuration: without force a read of what Core
		// holds (components/lovelace/websocket.py:130-146, dashboard.py:137-144
		// @7cabde12812); no tool sends force, and none reads a YAML
		// dashboard, whose read can fire an event (dashboard.py:232-241).
		command == "lovelace/config" ||
		command == "repairs/list_issues" || command == "logbook/get_events" ||
		// History and statistics: each reads the recorder's database in
		// its executor and answers (components/history/websocket_api.py:110-184,
		// :66-94; components/recorder/websocket_api.py:218-284, :315-340
		// @7cabde12812).
		command == "history/history_during_period" || command == "recorder/statistics_during_period" ||
		command == "recorder/list_statistic_ids" ||
		// The metadata of named statistics: answered from the recorder's
		// cache, else read in its executor in a read-only session
		// (components/recorder/websocket_api.py:455-469, statistics.py:1100-1124,
		// :1177-1230 @357c709e39a).
		command == "recorder/get_statistics_metadata" ||
		// The validation of the sensors' statistics: run in the recorder's
		// executor, it reads the states and the metadata and answers what
		// it found; the repair issues are written by another command,
		// recorder/update_statistics_issues (components/recorder/websocket_api.py:357-390,
		// statistics.py:2768-2780, sensor/recorder.py:1070-1137 @357c709e39a).
		command == "recorder/validate_statistics" ||
		// One statistic's summary over a period: read in the recorder's
		// executor in a read-only session and answered
		// (components/recorder/websocket_api.py:161-217, statistics.py:1860-1880
		// @357c709e39a).
		command == "recorder/statistic_during_period" ||
		// The backups and the manager's state: lists what each backup
		// location holds and answers (components/backup/websocket.py:66-100,
		// manager.py:729-791 @7cabde12812).
		command == "backup/info" ||
		// An update entity's release notes: read from where the update
		// comes from, an App's changelog from the Supervisor
		// (components/update/__init__.py:125-174, hassio/update.py:166-182
		// @7cabde12812).
		command == "update/release_notes" ||
		// What a script or an automation runs: the handler looks the
		// entity up and answers its raw_config
		// (components/script/__init__.py:192-215,
		// components/automation/__init__.py:212-233 @7cabde12812).
		command == "script/config" || command == "automation/config" ||
		// The hardware the platforms state and Core's network adapters:
		// each handler answers what is held, the hardware platforms imported
		// once (components/hardware/websocket_api.py:25-43,
		// helpers/integration_platform.py:318-380; components/network/websocket.py:25-41
		// from the singleton of network.py:33-41, set up at
		// network/__init__.py:194 @4bd327bcfb7).
		command == "hardware/info" || command == "network" ||
		strings.HasSuffix(command, "/list") ||
		strings.HasSuffix(command, "/get") ||
		strings.HasSuffix(command, "/list_composite_splits")
}

// restReadsOnly says whether a REST request only reads: a GET, and Core's
// check of the configuration, a POST without a body that loads the files
// on disk and answers whether they are valid (components/config/core.py:27-47,
// helpers/check_config.py:149-164 @7cabde12812): the tool of R0 that
// ADR 0020 decides (decision 10). The check is not free of effect: Core
// loads the integrations the files name and installs what they require and
// is missing (ADR 0020, F6). That is Core's own check, as its developer
// tools run it, and the tool's description says so to the owner. The
// check is a read for a tool of R0 alone: a plan of R2 that sent it would
// run it before the approval.
func restReadsOnly(method, path string, tier catalog.Tier) bool {
	return method == http.MethodGet || tier == catalog.R0 && method == http.MethodPost && path == "/api/config/core/check_config"
}

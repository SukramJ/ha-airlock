// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// A half-wired gate fails closed (ADR 0036): without the record of
// removed entities a read of the recorder is refused before Home
// Assistant is asked, since a removed predecessor's rows could not be
// told apart. The control: a read that is not of the recorder runs.
func TestARecordedReadWithoutALineageIsRefused(t *testing.T) {
	t.Parallel()
	f := newChangedFixture(t, nil, func(cfg *gate.Config) { cfg.Lineage = nil }, defaultRules())
	start := time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
	out := f.call(t, localClient, "history_read", `{"start_time":"`+start+`","entity_ids":["light.kitchen"]}`)
	if out.Allowed || !strings.Contains(out.Message, "cannot tell a removed entity's history") {
		t.Fatalf("history_read without a lineage: %+v", out)
	}
	if out := f.call(t, localClient, "states_get", `{"entity_ids":["light.kitchen"]}`); out.Output == nil {
		t.Fatalf("the control was refused: %+v", out)
	}
	records := f.records(t)
	if got := records[0]; got["decision"] != "lineage_unknown" {
		t.Errorf("recorded %v", got)
	}
}

// A tool that reads the recorder and declares its command without a
// cutter is refused by the connection, its answer never handed on: the
// cut does not depend on the tool.
func TestARecordedCommandWithoutACutterIsRefused(t *testing.T) {
	t.Parallel()
	uncut := catalog.Tool{
		Name: "uncut_history", Tier: catalog.R0, Class: rules.Read,
		Subjects: catalog.Subjects{
			Source: catalog.SourceNamed, Of: rules.TargetEntity, Recorded: true,
			Named: func(json.RawMessage) ([]string, error) { return []string{"light.kitchen"}, nil },
		},
		Endpoints: []catalog.Endpoint{catalog.Command("history/history_during_period")},
		Handler: func(ctx context.Context, core catalog.Core, _ json.RawMessage) (json.RawMessage, error) {
			var out json.RawMessage
			err := core.Call(ctx, "history/history_during_period", map[string]any{"entity_ids": []string{"light.kitchen"}}, &out)
			return out, err
		},
	}
	f := newFixture(t, defaultRules(), uncut)
	out := f.call(t, localClient, "uncut_history", `{}`)
	if out.Output != nil {
		t.Fatalf("an uncut read of the recorder ran: %+v", out)
	}
	if got := f.records(t)[0]["result"]; !strings.Contains(got.(string), "without its cut") {
		t.Errorf("recorded %v", got)
	}
}

// The logbook reads the recorder too (ADR 0049): without the record of
// removed entities it is refused. The control: with it, it is read.
func TestTheLogbookWithoutALineageIsRefused(t *testing.T) {
	t.Parallel()
	for _, kept := range []bool{true, false} {
		f := newChangedFixture(t, nil, func(cfg *gate.Config) {
			if !kept {
				cfg.Lineage = nil
			}
		}, defaultRules())
		out := f.call(t, localClient, "logbook_events", `{"start_time":"2026-12-01T00:00:00Z","end_time":"2026-12-02T00:00:00Z"}`)
		if (out.Output != nil) != kept || strings.Contains(out.Message, "cannot tell a removed entity's entries") == kept {
			t.Fatalf("lineage kept %t: %+v", kept, out)
		}
	}
}

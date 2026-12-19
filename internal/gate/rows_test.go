// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate_test

import (
	"context"
	"encoding/json"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// G3 of ADR 0023: a list whose items are not one subject each, and which
// does not declare what a remote client is given of an item, is refused to
// a remote client before it runs; the same list declaring its rows runs.
// The undeclared one is refused to a local client too, before it runs: its
// rows of a text in password mode could not be left out (ADR 0033).
func TestAWholeListWithoutRowsIsRefusedToARemoteClientBeforeItRuns(t *testing.T) {
	t.Parallel()
	var ran atomic.Int32
	whole := func(name string, rows *catalog.Rows) catalog.Tool {
		return catalog.Tool{
			Name: name, Tier: catalog.R0, Class: rules.Read,
			Subjects: catalog.Subjects{Source: catalog.SourceListed, Of: rules.TargetEntity},
			Result:   catalog.Shape{Items: "events", Whole: true, Rows: rows},
			Handler: func(context.Context, catalog.Core, json.RawMessage) (json.RawMessage, error) {
				ran.Add(1)
				return json.RawMessage(`{"events":[]}`), nil
			},
		}
	}
	everyone := []rules.Rule{{
		ID: "read-everything", Enabled: true, Subject: rules.Selector{All: true},
		Classes: []rules.Class{rules.Read}, Effect: rules.Allow,
	}, {
		ID: "read-everything-remote", Enabled: true, Clients: rules.Clients{Profile: rules.Names{rules.ProfileRemote}},
		Subject: rules.Selector{All: true}, Classes: []rules.Class{rules.Read}, Effect: rules.Allow,
	}}
	declared := &catalog.Rows{Subjects: []string{"entity_id"}, Keep: []string{"entity_id"}}
	f := newFixture(t, everyone, whole("undeclared", nil), whole("declared", declared))
	remote := &gate.Principal{Client: "r", Profile: rules.ProfileRemote}

	if out := f.call(t, remote, "declared", `{}`); out.Output == nil || ran.Load() != 1 {
		t.Fatalf("the declared list for a remote client = %s (%s), ran %d", out.Output, out.Message, ran.Load())
	}
	if out := f.call(t, localClient, "undeclared", `{}`); out.Output != nil || ran.Load() != 1 {
		t.Fatalf("the undeclared list for a local client = %s (%s), ran %d", out.Output, out.Message, ran.Load())
	}
	if last := f.records(t); last[len(last)-1]["decision"] != "undeclared_subjects" {
		t.Fatalf("record = %v", last[len(last)-1])
	}
	out := f.call(t, remote, "undeclared", `{}`)
	if out.Output != nil || ran.Load() != 1 || !strings.Contains(out.Message, "local profile only") {
		t.Errorf("the undeclared list for a remote client = %s (%s), ran %d; want it refused before it runs", out.Output, out.Message, ran.Load())
	}
	r := f.records(t)
	if last := r[len(r)-1]; last["decision"] != "remote_profile" || last["result"] != "refused: a list whose items cannot be told apart from where someone is" {
		t.Errorf("record = %v", last)
	}
}

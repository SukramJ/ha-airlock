// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/phrase"
)

// A tool that controls a scene without making the gate read what the
// scene sets is refused before the rules' approval and before anything is
// sent, whatever the catalogue declares (ADR 0026): the gate fails closed
// and does not rely on every run tool declaring the read. The control is
// the catalogue's scene_turn_on on the same scene, which passes that stop.
func TestARunWithoutAContentReaderIsRefused(t *testing.T) {
	t.Parallel()
	scene, ok := catalog.Lookup("scene_turn_on")
	if !ok {
		t.Fatal("no scene_turn_on")
	}
	blind := scene
	blind.Name, blind.Reads = "scene_run_blind", 0
	blind.Act = func(json.RawMessage, catalog.Facts) (catalog.Action, error) {
		return catalog.Action{Sentence: phrase.Sentence{Form: phrase.Activate, Object: "scene.x"}, Entities: []string{"scene.x"}}, nil
	}
	f := newFixture(t, defaultRules(), blind)
	f.home.labels["scene.x"] = []string{"airlock"}
	args := json.RawMessage(`{"entity_id":"scene.x"}`)

	out, err := f.gate.Call(context.Background(), localClient, blind.Name, args)
	records := f.records(t)
	last := records[len(records)-1]
	if err != nil || out.Output != nil || last["decision"] != "content_unchecked" {
		t.Fatalf("a run without the read: %+v, %v, recorded %v", out, err, last)
	}
	if waiting := f.approvals.Pending(); len(waiting) != 0 {
		t.Fatalf("a refused run waits: %+v", waiting)
	}

	_, _ = f.gate.Call(context.Background(), localClient, scene.Name, args)
	records = f.records(t)
	if got := records[len(records)-1]["decision"]; got == "content_unchecked" {
		t.Fatalf("control: scene_turn_on is refused as unchecked")
	}
}

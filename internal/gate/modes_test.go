// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
)

// listedCore answers the list of dashboards as Core does after an update
// of a stored dashboard a YAML one hides: the YAML one as storage
// (components/lovelace/__init__.py:217-222 @357c709e39a).
type listedCore struct{ recordingCore }

func (c *listedCore) Call(ctx context.Context, command string, params, out any) error { //nolint:revive // the Core contract
	_ = c.recordingCore.Call(ctx, command, params, out)
	if command == listCommand {
		return json.Unmarshal([]byte(`[{"id":"yaml_dash","url_path":"yaml-dash","mode":"storage","title":"Y"}]`), out)
	}
	return nil
}

type fixedModes struct {
	yaml map[string]bool
	read bool
}

func (m fixedModes) YAML() (map[string]bool, bool) { return m.yaml, m.read }

// The gate's connection to Core corrects every list of dashboards by the
// modes learned, and refuses the list, before Core is asked, where no
// record is attached or none was learned yet (ADR 0048). The control: a
// learned record turns the path back to YAML, and any other command passes
// without one.
func TestTheGatesCoreListsDashboardsOnlyByTheLearnedModes(t *testing.T) {
	t.Parallel()
	for name, modes := range map[string]Modes{"no record": nil, "not learned": fixedModes{read: false}} {
		core := &listedCore{}
		g := New(Config{Core: core, Modes: modes})
		var items []map[string]any
		if err := g.core.Call(context.Background(), listCommand, nil, &items); !errors.Is(err, errNoModes) {
			t.Errorf("%s: the list: %v, %v", name, err, items)
		}
		if len(core.sent) != 0 {
			t.Errorf("%s: Core was asked %v", name, core.sent)
		}
		if err := g.core.Call(context.Background(), "get_states", nil, nil); err != nil {
			t.Errorf("%s: another command: %v", name, err)
		}
	}

	core := &listedCore{}
	g := New(Config{Core: core, Modes: fixedModes{yaml: map[string]bool{"yaml-dash": true, "gone-yaml": true}, read: true}})
	var items []map[string]any
	if err := g.core.Call(context.Background(), listCommand, nil, &items); err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0]["mode"] != "yaml" || items[0]["title"] != "Y" || items[1]["url_path"] != "gone-yaml" || items[1]["mode"] != "yaml" {
		t.Errorf("the list as corrected: %v", items)
	}
}

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package watch

import (
	"context"
	"errors"
	"testing"
)

type recordingCore struct{ sent []string }

func (c *recordingCore) Call(_ context.Context, command string, _, _ any) error { //nolint:revive // the Core contract
	c.sent = append(c.sent, command)
	return nil
}

// The watcher's Core passes the reads a pass sends and refuses any other
// command before it reaches Home Assistant.
func TestTheWatchersCoreOnlyReads(t *testing.T) {
	t.Parallel()
	core := &recordingCore{}
	ro := readOnly{core}
	for _, c := range []string{"get_states", "config/entity_registry/list", "config/entity_registry/get_entries", "lovelace/dashboards/list"} {
		if err := ro.Call(context.Background(), c, nil, nil); err != nil {
			t.Errorf("%s refused: %v", c, err)
		}
	}
	for _, c := range []string{"call_service", "config/entity_registry/update", "subscribe_events", "lovelace/dashboards/update", "lovelace/config"} {
		if err := ro.Call(context.Background(), c, nil, nil); !errors.Is(err, errNotRead) {
			t.Errorf("%s: %v, want refused", c, err)
		}
	}
	if len(core.sent) != 4 {
		t.Fatalf("reached Home Assistant: %v", core.sent)
	}
}

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/changes"
	"github.com/SukramJ/ha-airlock/internal/gate"
)

// silentCore is a Home Assistant that never answers: each request waits
// until its context ends. It notes the key of every REST request.
type silentCore struct {
	mu   sync.Mutex
	keys []string
}

func (c *silentCore) Call(ctx context.Context, _ string, _, _ any) error { //nolint:revive // the catalog.Core contract
	<-ctx.Done()
	return ctx.Err()
}

func (c *silentCore) Do(ctx context.Context, _, _, key string, _, _ any) error { //nolint:revive // the catalog.Core contract
	c.mu.Lock()
	c.keys = append(c.keys, key)
	c.mu.Unlock()
	<-ctx.Done()
	return ctx.Err()
}

func (c *silentCore) asked() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.keys...)
}

// Once Home Assistant has not answered in time for one object, the list of
// changes does not wait for it once more per further object: CheckForget
// asks nothing more and offers none of them, as CheckUndo does.
func TestCheckForgetAsksNothingMoreOnceHomeAssistantIsLate(t *testing.T) {
	t.Parallel()
	log, err := audit.Open(filepath.Join(t.TempDir(), "audit.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = log.Close() })
	journal, err := changes.Open(filepath.Join(t.TempDir(), "changes.json"), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	ids := make([]string, 0, 2)
	for _, key := range []string{"first", "second"} {
		c, err := journal.Record(ctx, changes.Change{
			Client: "client-a", Tool: "automation_update", Kind: string(catalog.KindAutomation),
			Object: "automation." + key, Key: key,
			Before: json.RawMessage(`{"id":"` + key + `","alias":"A"}`), After: json.RawMessage(`{"id":"` + key + `","alias":"B"}`),
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := journal.Settle(ctx, c.ID, c.Object, "", c.After); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, c.ID)
	}
	core := &silentCore{}
	g := gate.New(gate.Config{
		Audit: log, Core: core, Tools: catalog.All(), Timeout: 50 * time.Millisecond, Journal: journal,
		Rules: &testRules{set: defaultRules()}, App: testSlug,
	})

	got := g.CheckForget(ctx, ids)
	if got[ids[0]] || got[ids[1]] {
		t.Errorf("offered while Home Assistant does not answer: %v", got)
	}
	if asked := core.asked(); len(asked) == 0 || asked[0] != "first" || len(asked) != 1 {
		t.Errorf("Home Assistant was asked for %v; want the first object only", asked)
	}
}

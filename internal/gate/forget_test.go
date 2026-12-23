// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/changes"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/hacore"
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

// standingAutomations is a journal holding one standing change of each
// named automation, its key the name, and an audit log.
func standingAutomations(t *testing.T, keys ...string) (*audit.Log, *changes.Journal, []string) {
	t.Helper()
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
	ids := make([]string, 0, len(keys))
	for _, key := range keys {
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
	return log, journal, ids
}

// firstGone is a Home Assistant whose automation editor answers, after
// delay, that it does not hold the first object, and that answers nothing
// else: each other request waits until its context ends.
type firstGone struct {
	silentCore
	delay time.Duration
}

func (c *firstGone) Do(ctx context.Context, method, path, key string, body, out any) error { //nolint:revive // the catalog.Core contract
	if key == "first" {
		c.mu.Lock()
		c.keys = append(c.keys, key)
		c.mu.Unlock()
		time.Sleep(c.delay)
		return &hacore.StatusError{Method: method, Path: path, Status: http.StatusNotFound}
	}
	return c.silentCore.Do(ctx, method, path, key, body, out)
}

// The list of changes waits for Home Assistant once: the undo's check and
// the forget's check of an object share its timeout, and once Home
// Assistant is late the rest are not asked and offer nothing. Home
// Assistant answers, after most of a timeout, that the first object is
// gone and is then silent: the list returns after one timeout, not after
// that answer and a timeout more, the second object is never asked, and
// neither is offered to be forgotten.
func TestTheListOfChangesWaitsOnceForHomeAssistant(t *testing.T) {
	t.Parallel()
	log, journal, ids := standingAutomations(t, "first", "second")
	const timeout = 200 * time.Millisecond
	core := &firstGone{delay: timeout * 6 / 10}
	g := gate.New(gate.Config{
		End:   endNone,
		Audit: log, Core: core, Tools: catalog.All(), Timeout: timeout, Journal: journal,
		Rules: &testRules{set: defaultRules()}, App: testSlug,
	})

	start := time.Now()
	got := g.CheckUndo(context.Background(), ids)
	if took := time.Since(start); took >= timeout*3/2 {
		t.Errorf("the list took %v; want one timeout of %v", took, timeout)
	}
	if got[ids[0]].State != gate.UndoGone || got[ids[1]].State != gate.UndoUnchecked {
		t.Errorf("states %q, %q; want gone, unchecked", got[ids[0]].State, got[ids[1]].State)
	}
	if got[ids[0]].Forgettable || got[ids[1]].Forgettable {
		t.Errorf("offered to forget while Home Assistant does not answer: %+v", got)
	}
	if asked := core.asked(); len(asked) != 1 || asked[0] != "first" {
		t.Errorf("Home Assistant was asked for %v; want the first object only", asked)
	}
}

// editorGone is a Home Assistant whose automation editor holds nothing,
// and which counts how often it was asked for each key.
type editorGone struct {
	*home
	asked map[string]int
}

func (h *editorGone) Do(_ context.Context, method, path, key string, _, _ any) error { //nolint:revive // the catalog.Core contract
	h.mu.Lock()
	defer h.mu.Unlock()
	h.asked[key]++
	return &hacore.StatusError{Method: method, Path: path, Status: http.StatusNotFound}
}

// An object the editor no longer holds is read once for the list: the
// undo's reading of it is the forget's first half. It is offered to be
// forgotten where its entity is gone too, and not where the registry
// still holds it under its key.
func TestAGoneObjectIsReadOnceForTheList(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name        string
		registered  bool
		forgettable bool
	}{
		{"entity gone", false, true},
		{"entity still registered", true, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			log, journal, ids := standingAutomations(t, "first")
			h := &home{labels: map[string][]string{}, platform: map[string]string{}, unique: map[string]string{}}
			if c.registered {
				h.labels["automation.first"] = nil
				h.platform["automation.first"] = "automation"
				h.unique["automation.first"] = "first"
			}
			core := &editorGone{home: h, asked: map[string]int{}}
			g := gate.New(gate.Config{
				End:   endNone,
				Audit: log, Core: core, Tools: catalog.All(), Timeout: 5 * time.Second, Journal: journal,
				Rules: &testRules{set: defaultRules()}, App: testSlug,
			})

			got := g.CheckUndo(context.Background(), ids)[ids[0]]
			if got.State != gate.UndoGone || got.Forgettable != c.forgettable {
				t.Errorf("state %q, forgettable %t; want gone, %t", got.State, got.Forgettable, c.forgettable)
			}
			if n := core.asked["first"]; n != 1 {
				t.Errorf("the editor was asked for the object %d times; want once", n)
			}
		})
	}
}

func (*editorGone) Text(context.Context, string, string, catalog.Query) (catalog.Text, error) {
	return catalog.Text{}, errors.New("no text read here")
}

func (*firstGone) Text(context.Context, string, string, catalog.Query) (catalog.Text, error) {
	return catalog.Text{}, errors.New("no text read here")
}

func (*silentCore) Text(context.Context, string, string, catalog.Query) (catalog.Text, error) {
	return catalog.Text{}, errors.New("no text read here")
}

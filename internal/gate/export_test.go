// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"context"
	"slices"
	"time"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/content"
)

// SetClock replaces the gate's clock in tests.
func (g *Gate) SetClock(now func() time.Time) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.now = now
}

// SetLimit replaces the calls per minute a profile's clients may make.
func (g *Gate) SetLimit(profile string, perMinute int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.limits[profile] = perMinute
}

// WithoutContentCheck takes the content check of the kind away from this
// gate, so that a test reaches the branch a kind without one takes.
func (g *Gate) WithoutContentCheck(kind catalog.Kind) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.unchecked == nil {
		g.unchecked = map[catalog.Kind]bool{}
	}
	g.unchecked[kind] = true
}

// ContentChecked reports whether the gate has a content check wired for
// configuration of the kind.
func ContentChecked(kind catalog.Kind) bool { return contentCheck(kind) != nil }

// FollowCalls reads what the calls of root's configuration do, as the gate
// follows them: the entities the callees act on, the callees read, and
// the first reason a callee is not read whole or cannot run.
func FollowCalls(ctx context.Context, core catalog.Core, root string, calls []content.Call) (members []string, called []catalog.Called, stopped string, err error) {
	c, err := follow(ctx, core, root, calls)
	if err != nil {
		return nil, nil, "", err
	}
	if c.never != "" {
		return c.named.Control, c.facts, c.never, nil
	}
	return c.named.Control, c.facts, c.unread, nil
}

// AnswerRun is answerRun: it answers fact's sources on the players in
// clean.
func AnswerRun(ctx context.Context, core catalog.Core, fact *catalog.ContentFact, clean map[string]bool, unread bool) (string, error) {
	return answerRun(ctx, core, fact, clean, unread)
}

// LeavesOpen says whether err, the end of a write by command, leaves open
// whether Core carried it out.
func LeavesOpen(command string, err error) bool { return lostAnswer(command, err) }

// ReadRun is readRun: what a script or an automation does.
func ReadRun(ctx context.Context, core catalog.Core, id string) (*catalog.ContentFact, error) {
	return readRun(ctx, core, id)
}

// SceneReloads are the scenes stored and not loaded (sceneReloads).
type SceneReloads struct{ r *sceneReloads }

// NewSceneReloads returns an empty record.
func NewSceneReloads(now func() time.Time) SceneReloads { return SceneReloads{newSceneReloads(now)} }

// Storing is storing.
func (r SceneReloads) Storing(key string) (refused func()) { return r.r.storing(key) }

// Reloaded is reloaded.
func (r SceneReloads) Reloaded() { r.r.reloaded() }

// Pending are the keys not loaded, sorted.
func (r SceneReloads) Pending() []string {
	keys, _ := r.r.pending()
	slices.Sort(keys)
	return keys
}

// SetSessions gives the gate the work session of a test.
func (g *Gate) SetSessions(s Sessions) { g.session = s }

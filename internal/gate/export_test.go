// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"time"

	"github.com/SukramJ/ha-airlock/internal/catalog"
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

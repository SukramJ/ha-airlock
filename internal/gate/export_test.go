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

// ContentChecked reports whether the gate has a content check wired for
// configuration of the kind.
func ContentChecked(kind catalog.Kind) bool { return contentCheck(kind) != nil }

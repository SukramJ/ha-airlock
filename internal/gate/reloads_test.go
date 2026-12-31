// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate_test

import (
	"slices"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/gate"
)

// A scene stored is loaded once Home Assistant reloaded as often as reloads
// could be under way when it was stored: the event of an earlier save's
// reload does not stand for it. A reload that failed, which fires nothing,
// leaves the scene not loaded until a later one, and does not count against
// what is stored a minute after it. A save that was refused is none.
func TestASceneIsLoadedAfterTheReloadOfItsOwnSave(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		does string // s, t: store that scene; r: a refused save of s; e: an event; +: a minute passes
		left []string
	}{
		"stored":                         {"s", []string{"s"}},
		"reloaded":                       {"se", nil},
		"an earlier save's reload":       {"tse", []string{"s"}},
		"both reloads":                   {"tsee", nil},
		"stored twice, one reload":       {"sse", []string{"s"}},
		"refused":                        {"r", nil},
		"refused after a save":           {"sr", []string{"s"}},
		"refused does not count":         {"rse", nil},
		"failed, then another's reload":  {"t+s", []string{"s", "t"}},
		"failed, then its own reload":    {"t+se", nil},
		"failed, then a reload much on":  {"s+e", nil},
		"an event before there is a one": {"es", []string{"s"}},
	} {
		now := time.Unix(1_800_000_000, 0)
		r := gate.NewSceneReloads(func() time.Time { return now })
		for _, step := range c.does {
			switch step {
			case 's', 't':
				r.Storing(string(step))
			case 'r':
				r.Storing("s")()
			case 'e':
				r.Reloaded()
			case '+':
				now = now.Add(time.Minute)
			}
			now = now.Add(time.Millisecond)
		}
		if left := r.Pending(); !slices.Equal(left, c.left) {
			t.Errorf("%s: %v not loaded, want %v", name, left, c.left)
		}
	}
}

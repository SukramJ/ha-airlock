// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"errors"
	"testing"
)

// A marked error reads as its own message, so a client and the audit see
// the cause unchanged, and matches its mark and no other.
func TestMarkedErrorsKeepTheirMessageAndMatchTheirMark(t *testing.T) {
	t.Parallel()
	g, u := gone("there is no area %s", "attic"), inUse("an entity still refers to %s", "attic")
	if g.Error() != "there is no area attic" || !errors.Is(g, ErrGone) || errors.Is(g, ErrInUse) {
		t.Fatalf("gone: %q", g)
	}
	if u.Error() != "an entity still refers to attic" || !errors.Is(u, ErrInUse) || errors.Is(u, ErrGone) {
		t.Fatalf("in use: %q", u)
	}
}

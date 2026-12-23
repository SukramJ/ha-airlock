// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// Only a local caller keeps the keys that tell where someone is; a caller
// of the remote profile, and one whose profile is not known, loses them
// (ADR 0023, decision 10).
func TestOnlyALocalCallerKeepsPresenceKeys(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		profile string
		kept    bool
	}{{rules.ProfileLocal, true}, {rules.ProfileRemote, false}, {"", false}} {
		if got := withheldKeys(rules.Caller{Profile: c.profile}, &catalog.Tool{LocalKeys: []string{"title"}}); (len(got) == 0) != c.kept {
			t.Errorf("profile %q: withheld %v", c.profile, got)
		}
	}
}

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package watch

import "testing"

// An entity is compared with what the baseline accepted only while it is
// the same object: another registry entry, or none where there was one,
// is a new object, denied everything before.
func TestBeforeIsTheSameObjectOnly(t *testing.T) {
	t.Parallel()
	base := map[string]record{
		"light.a": {EntryID: "e-a", InRegistry: true},
		"light.s": {},
	}
	for name, c := range map[string]struct {
		id   string
		now  record
		same bool
	}{
		"same entry":           {"light.a", record{EntryID: "e-a", InRegistry: true}, true},
		"another entry":        {"light.a", record{EntryID: "e-b", InRegistry: true}, false},
		"entry gone":           {"light.a", record{}, false},
		"state only, still":    {"light.s", record{}, true},
		"state only, now kept": {"light.s", record{EntryID: "e-s", InRegistry: true}, true},
		"not in the baseline":  {"light.n", record{}, false},
	} {
		if got := before(c.id, base, &c.now) != nil; got != c.same {
			t.Errorf("%s: compared with the baseline = %v, want %v", name, got, c.same)
		}
	}
}

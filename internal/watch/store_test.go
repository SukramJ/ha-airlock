// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package watch

import (
	"testing"

	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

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

// What puts an entity under the lock minimum is held in the record: a
// setting whose device no longer holds a lock, or a text out of password
// mode, is another record, and what that opens is reported (ADR 0033).
func TestTheRecordHoldsWhatTheLockMinimumReads(t *testing.T) {
	t.Parallel()
	set := []rules.Rule{{
		ID: "open", Name: "open", Enabled: true, Subject: rules.Selector{All: true}, Classes: []rules.Class{rules.Control}, Effect: rules.Allow,
	}}
	callers := []rules.Caller{{Client: "c", Profile: rules.ProfileLocal}}
	for name, c := range map[string]struct {
		id       string
		was, now record
	}{
		"a setting whose device lost its lock": {
			"switch.relock",
			record{InRegistry: true, Devices: []string{"d"}, EntityCategory: "config", GuardedDevice: true},
			record{InRegistry: true, Devices: []string{"d"}, EntityCategory: "config"},
		},
		"a text out of password mode": {"text.pin", record{InRegistry: true, Password: true}, record{InRegistry: true}},
	} {
		if c.was.hash(c.id) == c.now.hash(c.id) {
			t.Errorf("%s: the two records have one hash", name)
		}
		was := c.was.held(c.id)
		opened := gate.Opened(set, callers, "app", &was, c.now.held(c.id))
		if len(opened) != 1 || opened[0].Class != rules.Control || opened[0].Now != rules.Allow {
			t.Errorf("%s: opened %+v, want control, now allowed", name, opened)
		}
	}
}

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/restored"
	"github.com/SukramJ/ha-airlock/internal/rulestore"
)

// fakeRestores holds one restore and remembers who acknowledged it.
type fakeRestores struct {
	pending *restored.Pending
	by      string
	err     error
}

func (f *fakeRestores) Pending() *restored.Pending { return f.pending }

func (f *fakeRestores) Acknowledge(_ context.Context, record uint64, by string) error {
	if f.err != nil {
		return f.err
	}
	if f.pending == nil || f.pending.Record != record {
		return restored.ErrNotPending
	}
	f.pending, f.by = nil, by
	return nil
}

// The administrator acknowledges the restore the page showed: another
// number, a request that names none and a failed record take nothing away.
func TestARestoreIsAcknowledgedByTheAdministratorAsShown(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	for body, want := range map[string]int{
		`{}`: http.StatusBadRequest, `{"record":6}`: http.StatusConflict,
	} {
		if status, data := f.post(t, "/api/v1/restore/acknowledge", body); status != want || f.restores.pending == nil {
			t.Errorf("%s: status %d, want %d: %s", body, status, want, data)
		}
	}
	f.restores.err = errors.New("disk full")
	if status, data := f.post(t, "/api/v1/restore/acknowledge", `{"record":7}`); status != http.StatusInternalServerError ||
		strings.Contains(data, "disk full") {
		t.Errorf("a failed record: status %d: %s", status, data)
	}
	f.restores.err = nil
	if status, data := f.post(t, "/api/v1/restore/acknowledge", `{"record":7}`); status != http.StatusOK || f.restores.by != "admin-id" {
		t.Errorf("status %d, by %q: %s", status, f.restores.by, data)
	}
}

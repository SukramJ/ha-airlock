// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package restored_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/restored"
	"github.com/SukramJ/ha-airlock/internal/snapshot"
)

// A restore recorded by a version that ended no approval is not shown as
// one that did, but its time counts for the record of entity ids. The
// control is the record this version writes.
func TestARestoreThatEndedNoApprovalIsNotShown(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		args  json.RawMessage
		shown bool
	}{"before ADR 0051": {}, "since": {json.RawMessage(`{"ends_grants":true}`), true}} {
		log, err := audit.Open(filepath.Join(t.TempDir(), "audit.jsonl"), audit.WithStanding(map[string]audit.Kind{
			snapshot.Event: audit.KeepAll, restored.EventAcknowledged: audit.KeepLast,
		}))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := log.Append(context.Background(), audit.Entry{Event: snapshot.Event, Arguments: c.args}); err != nil {
			t.Fatal(err)
		}
		r, err := restored.Open(context.Background(), log)
		if err != nil || (r.Pending() != nil) != c.shown || len(r.Times()) != 1 {
			t.Errorf("%s: pending %+v, times %v, %v", name, r.Pending(), r.Times(), err)
		}
		_ = log.Close()
	}
}

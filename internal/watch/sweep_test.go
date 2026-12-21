// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package watch

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/lineage"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

type noRules struct{}

func (noRules) InForce() ([]rules.Rule, string, error) { return nil, "", nil }

type noAudit struct{}

func (noAudit) Append(context.Context, audit.Entry) (audit.Receipt, error) {
	return audit.Receipt{}, nil
}

// A temp file a killed write left beside the store is removed when the
// store opens; a file that only shares its prefix is the owner's and kept.
func TestALeftoverTempFileIsRemovedAtOpen(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "registry-baseline.json")
	leftover := filepath.Join(filepath.Dir(path), ".registry-baseline-123")
	kept := filepath.Join(filepath.Dir(path), ".registry-baseline-backup")
	for _, p := range []string{leftover, kept} {
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	_, err := Open(Config{
		Path:    path,
		Core:    &recordingCore{},
		Listen:  func(context.Context, []string, time.Duration, func(), func(hacore.Event)) error { return nil },
		Rules:   noRules{},
		Lineage: noLineage{},
		Modes:   noModes{},
		Callers: func() []rules.Caller { return nil },
		Audit:   noAudit{},
		Notify:  func(context.Context, bool) {},
		Logger:  slog.New(slog.DiscardHandler),
		Now:     time.Now,
		Pace:    Pace{Quiet: time.Second, Late: time.Second, Every: time.Second, Ping: time.Second, RetryMin: time.Second, RetryMax: time.Second},
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(leftover); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the leftover temp file is still there: %v", err)
	}
	if _, err := os.Stat(kept); err != nil {
		t.Errorf("the owner's file beside the store is gone: %v", err)
	}
}

// noModes is a record of the dashboards' modes that keeps nothing.
type noModes struct{}

func (noModes) Learn([]string, bool, time.Time) (yaml []string, changed bool, err error) {
	return nil, false, nil
}

// noLineage is a lineage record that keeps nothing.
type noLineage struct{}

func (noLineage) Renamed(string, string, time.Time) error { return nil }

func (noLineage) Removed(string, time.Time) error { return nil }
func (noLineage) Observe(map[string]lineage.Seen, time.Time, map[string]bool) (int, error) {
	return 0, nil
}

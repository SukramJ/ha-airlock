// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/oauth"
	"github.com/SukramJ/ha-airlock/internal/snapshot"
)

// openAudit opens the data directory's audit log, the directory's lock
// (ADR 0014), and settles where the directory came from (ADR 0051): under
// the lock and before the log is verified, a backup's snapshot is put back
// (ADR 0047). A directory without the marker that is not empty came from a
// backup: that is recorded, and every grant in it is ended, since one that
// was revoked after the backup cannot be told from the others.
//
// The marker comes last. Until it stands no backup takes a snapshot, so
// the one removed here is the backup's and never a new one; and a start
// cut short before it finds the directory unmarked and does it again.
func openAudit(ctx context.Context, dataDir string, logger *slog.Logger) (*audit.Log, error) {
	return openAuditBetween(ctx, dataDir, logger, func() {})
}

// openAuditBetween is openAudit with between run before each step after
// the log is opened: a test asks for a snapshot there.
func openAuditBetween(ctx context.Context, dataDir string, logger *slog.Logger, between func()) (*audit.Log, error) {
	var from snapshot.Restored
	log, err := audit.Open(filepath.Join(dataDir, snapshot.LogName), audit.WithLogger(logger),
		audit.WithRestore(func(file *os.File) error {
			var err error
			from, err = snapshot.Restore(dataDir, file)
			return err
		}))
	if err != nil {
		return nil, err
	}
	if from.Origin == snapshot.Snapshot || from.Origin == snapshot.AtRest {
		if err := settle(ctx, dataDir, log, from, logger, between); err != nil {
			_ = log.Close()
			return nil, err
		}
	}
	between()
	if err := snapshot.Mark(dataDir); err != nil {
		_ = log.Close()
		return nil, err
	}
	return log, nil
}

// settle records that the data directory came from a backup, ends its
// grants and removes the backup's snapshot.
func settle(ctx context.Context, dataDir string, log *audit.Log, from snapshot.Restored, logger *slog.Logger, between func()) error {
	result := from.Result()
	logger.WarnContext(ctx, "the data directory came from a backup; every application is approved again", slog.String("result", result))
	args, err := json.Marshal(snapshot.Ending{EndsGrants: true})
	if err != nil {
		return fmt.Errorf("encode the restore: %w", err)
	}
	between()
	if _, err := log.Append(ctx, audit.Entry{Event: snapshot.Event, Result: result, Arguments: args}); err != nil {
		return fmt.Errorf("record the restore: %w", err)
	}
	between()
	if err := oauth.EndAll(ctx, filepath.Join(dataDir, grantsFile), log, "ended: the data directory was restored"); err != nil {
		return fmt.Errorf("end the restored grants: %w", err)
	}
	between()
	return snapshot.Remove(dataDir)
}

// grantsFile is the grants' file in the data directory.
const grantsFile = "grants.json"

// runBackup handles "backup snapshot" and "backup snapshot --remove", the
// App's backup_pre and backup_post (ADR 0047): the Supervisor runs them in
// the App's container, beside the server, around its copy of the data
// directory. It prints no file's content. A snapshot that cannot be
// written exits non-zero, which fails the App's part of the backup
// (supervisor/apps/app.py:1763-1770 @e56442f) rather than archiving a
// copy no instant stands behind.
func runBackup(ctx context.Context, args []string, env environment, logger *slog.Logger) int {
	switch {
	case slices.Equal(args, []string{"snapshot"}):
		now := env.now
		if now == nil {
			now = time.Now
		}
		m, err := snapshot.Take(env.dataDir, now)
		if errors.Is(err, snapshot.ErrNotOpened) {
			logger.ErrorContext(ctx, "no snapshot: the server has not opened the data directory since it was restored; the backup would hold no instant", slog.Any("error", err))
			return exitFailed
		}
		if err != nil {
			logger.ErrorContext(ctx, "no snapshot", slog.Any("error", err))
			return exitFailed
		}
		logger.InfoContext(ctx, "snapshot written", slog.Uint64("records", m.Log.Records), slog.Int("files", len(m.Files)))
		return exitOK
	case slices.Equal(args, []string{"snapshot", "--remove"}):
		if err := snapshot.Remove(env.dataDir); err != nil {
			logger.ErrorContext(ctx, "the snapshot is not removed", slog.Any("error", err))
			return exitFailed
		}
		return exitOK
	default:
		logger.ErrorContext(ctx, "usage: ha-airlock backup snapshot [--remove]")
		return exitUsage
	}
}

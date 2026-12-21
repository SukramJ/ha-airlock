// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/snapshot"
)

// openAudit opens the data directory's audit log, the directory's lock
// (ADR 0014), and puts a backup's snapshot back where the directory came
// from a restore (ADR 0047): under the lock and before the log is
// verified. A restore is recorded before the marker is written, so that a
// start cut short between the two records it again rather than not at
// all; the snapshot is removed after the marker.
func openAudit(ctx context.Context, dataDir string, logger *slog.Logger) (*audit.Log, error) {
	var restored snapshot.Restored
	log, err := audit.Open(filepath.Join(dataDir, snapshot.LogName), audit.WithLogger(logger),
		audit.WithRestore(func(file *os.File) error {
			var err error
			restored, err = snapshot.Restore(dataDir, file)
			return err
		}))
	if err != nil {
		return nil, err
	}
	if restored.Adopted {
		result := restored.Result()
		logger.WarnContext(ctx, "the data directory came from a backup; its snapshot is put back", slog.String("result", result))
		if _, err := log.Append(ctx, audit.Entry{Event: snapshot.Event, Result: result}); err != nil {
			_ = log.Close()
			return nil, fmt.Errorf("record the restore: %w", err)
		}
	}
	if err := snapshot.Mark(dataDir); err != nil {
		_ = log.Close()
		return nil, err
	}
	if restored.Adopted {
		if err := snapshot.Remove(dataDir); err != nil {
			_ = log.Close()
			return nil, err
		}
	}
	return log, nil
}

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

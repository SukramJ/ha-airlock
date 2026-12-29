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
	"github.com/SukramJ/ha-airlock/internal/changes"
	"github.com/SukramJ/ha-airlock/internal/halt"
	"github.com/SukramJ/ha-airlock/internal/oauth"
	"github.com/SukramJ/ha-airlock/internal/restored"
	"github.com/SukramJ/ha-airlock/internal/rulestore"
	"github.com/SukramJ/ha-airlock/internal/snapshot"
	"github.com/SukramJ/ha-airlock/internal/worksession"
)

// standingEvents are the audit log's records a start reads back, declared
// to the log so that every new segment carries them over (ADR 0054): the
// state each stands for does not end with the segment it was recorded in.
// A reader of an event missing here is refused, so a start fails rather
// than read a state from one segment only.
func standingEvents() map[string]audit.Kind {
	return map[string]audit.Kind{
		halt.Event:                 audit.KeepLast,
		rulestore.Event:            audit.KeepLast,
		restored.EventAcknowledged: audit.KeepLast,
		worksession.EventOpened:    audit.KeepLast,
		worksession.EventEnded:     audit.KeepLast,
		worksession.EventReviewed:  audit.KeepLast,
		snapshot.Event:             audit.KeepAll,
		oauth.EventRevoked:         audit.KeepAll,
	}
}

// openAudit opens the data directory's audit log, the directory's lock
// (ADR 0014), and settles where the directory came from (ADR 0051): under
// the lock and before the log is verified, a backup's snapshot is put back
// (ADR 0047). A directory without the marker that is not empty came from a
// backup: that is recorded, and every grant in it is ended, since one that
// was revoked after the backup cannot be told from the others.
//
// The marker comes last: a start cut short before it finds the directory
// unmarked and does it again. Until it stands no backup begins a snapshot,
// so the one removed here is the restored backup's; only a hook that read
// the marker before a log begun anew took it away can still be writing
// one: Restore knows one without a record, begunUnsettled one with the
// records of this settling.
func openAudit(ctx context.Context, env environment, logger *slog.Logger) (*audit.Log, error) {
	return openAuditBetween(ctx, env, logger, func() {})
}

// openAuditBetween is openAudit with between run before each step after
// the log is opened: a test asks for a snapshot there.
func openAuditBetween(ctx context.Context, env environment, logger *slog.Logger, between func()) (*audit.Log, error) {
	dataDir, standing := env.dataDir, env.standing
	if standing == nil {
		standing = standingEvents()
	}
	var from snapshot.Restored
	log, err := audit.Open(filepath.Join(dataDir, snapshot.LogName), audit.WithLogger(logger),
		audit.WithStanding(standing), audit.WithSegmentBytes(env.segmentBytes),
		audit.WithRestore(func(file *os.File) error {
			var err error
			from, err = snapshot.Restore(dataDir, file)
			return err
		}),
		// The snapshot in a directory that came from a backup is that
		// backup's, which has ended; in one the server opened before, a
		// backup may be under way.
		audit.WithFree(func() error {
			if from.Origin != snapshot.Opened {
				return nil
			}
			return snapshot.Free(dataDir)
		}))
	if err != nil {
		return nil, err
	}
	if from.Origin == snapshot.AtRest || from.Origin == snapshot.Snapshot {
		unsettled, err := begunUnsettled(ctx, log)
		if err != nil {
			_ = log.Close()
			return nil, err
		}
		if unsettled {
			from.Origin = snapshot.LogBegun
		}
	}
	if from.Origin == snapshot.Snapshot || from.Origin == snapshot.AtRest || from.Origin == snapshot.LogBegun {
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

// begunUnsettled says whether the audit log holds, after the record that it
// was begun anew, nothing but the ends of grants: the start that wrote the
// record may have been cut short before the marker, and this one settles
// the same thing again, not a backup. Any other record was written by a
// server that had settled it. A backup of a folder in which nothing was
// recorded since is settled so too: its journal holds no number to lose.
func begunUnsettled(ctx context.Context, log *audit.Log) (bool, error) {
	last, found, err := log.Last(ctx, snapshot.Event)
	if err != nil {
		return false, fmt.Errorf("read the last restore: %w", err)
	}
	var e snapshot.Ending
	// A version before ADR 0051 wrote the record without arguments.
	decoded := found && json.Unmarshal(last.Arguments, &e) == nil
	if !decoded || !e.LogBegun {
		return false, nil
	}
	ended := uint64(0)
	if err := log.Each(ctx, oauth.EventRevoked, func(r audit.Record) {
		if r.Seq > last.Seq {
			ended++
		}
	}); err != nil {
		return false, fmt.Errorf("read the ended grants: %w", err)
	}
	return log.LastSeq() == last.Seq+ended, nil
}

// settle records that the data directory came from a backup, or that its
// audit log was begun anew beside its stores, ends its grants and removes
// the backup's snapshot. A log begun anew numbers its records from one
// again: the journal lets go of the numbers it holds before the first
// record is written, because from then on they name other records.
func settle(ctx context.Context, dataDir string, log *audit.Log, from snapshot.Restored, logger *slog.Logger, between func()) error {
	result := from.Result()
	logger.WarnContext(ctx, "the data directory came from a backup or lost its audit log; every application is approved again", slog.String("result", result))
	logBegun := from.Origin == snapshot.LogBegun
	if logBegun {
		journal, err := changes.Open(filepath.Join(dataDir, changesFile), time.Now)
		if err != nil {
			return err
		}
		if err := journal.ForgetIntents(ctx); err != nil {
			return err
		}
	}
	args, err := json.Marshal(snapshot.Ending{EndsGrants: true, LogBegun: logBegun})
	if err != nil {
		return fmt.Errorf("encode the restore: %w", err)
	}
	between()
	if _, err := log.Append(ctx, audit.Entry{Event: snapshot.Event, Result: result, Arguments: args}); err != nil {
		return fmt.Errorf("record the restore: %w", err)
	}
	between()
	reason := "ended: the data directory was restored"
	if logBegun {
		reason = "ended: the audit log was begun anew"
	}
	if err := oauth.EndAll(ctx, filepath.Join(dataDir, grantsFile), log, reason); err != nil {
		return fmt.Errorf("end the restored grants: %w", err)
	}
	between()
	return snapshot.Remove(dataDir)
}

// grantsFile is the grants' file in the data directory.
const grantsFile = "grants.json"

// changesFile is the journal of changes in the data directory.
const changesFile = "changes.json"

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

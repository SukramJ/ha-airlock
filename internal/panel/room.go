// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"context"
	"log/slog"
	"slices"
	"strconv"
	"sync"

	"github.com/SukramJ/ha-airlock/internal/audit"
)

// The audit log is said to be large beyond logLarge, and its disk to be full
// soon below diskShort. Only the owner removes old records (ADR 0054), so
// ha-airlock says when it is time to.
const (
	logLarge  = 1 << 30
	diskShort = 1 << 30
)

// Room watches how much the audit log takes and how much is left on its
// disk. It holds what stands since the last look; the caller looks at the
// start and from time to time, since a look asks the filesystem.
type Room struct {
	log interface {
		Segments() ([]audit.SegmentInfo, error)
	}
	free   func() (uint64, error)
	logger *slog.Logger

	mu       sync.Mutex
	standing []Notice
}

// NewRoom returns the watch over log's room. free says how many bytes are
// free on its disk; where that cannot be known it is an error, and there is
// no notice of it.
func NewRoom(log interface {
	Segments() ([]audit.SegmentInfo, error)
}, free func() (uint64, error), logger *slog.Logger,
) *Room {
	return &Room{log: log, free: free, logger: logger}
}

// Notices are the notices that stand since the last look.
func (r *Room) Notices() []Notice {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.standing)
}

// Look measures, and logs each notice that did not stand before.
func (r *Room) Look(ctx context.Context) {
	var now []Notice
	mib := func(bytes uint64) map[string]string {
		return map[string]string{"mib": strconv.FormatUint(bytes>>20, 10)}
	}
	if segments, err := r.log.Segments(); err != nil {
		r.logger.WarnContext(ctx, "the audit log's size could not be read", slog.Any("error", err))
	} else {
		var size uint64
		for i := range segments {
			size += uint64(max(segments[i].Bytes, 0))
		}
		if size > logLarge {
			now = append(now, Notice{Key: KeyNoticeAuditSize, Params: mib(size)})
		}
	}
	if free, err := r.free(); err != nil {
		r.logger.DebugContext(ctx, "the free space of the App's data could not be read", slog.Any("error", err))
	} else if free < diskShort {
		now = append(now, Notice{Key: KeyNoticeDiskFree, Params: mib(free)})
	}
	r.mu.Lock()
	before := r.standing
	r.standing = now
	r.mu.Unlock()
	for _, n := range now {
		if !slices.ContainsFunc(before, func(b Notice) bool { return b.Key == n.Key }) {
			r.logger.WarnContext(ctx, n.English())
		}
	}
}

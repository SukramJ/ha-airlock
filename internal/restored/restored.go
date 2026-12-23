// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package restored says whether the data directory came from a backup and
// no administrator has looked since: the rules, the kill switch and what
// was recorded are then the backup's, not the last ones (ADR 0051). The
// audit log is the whole state: a restore is a record, and so is its
// acknowledgement.
package restored

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/snapshot"
)

// EventAcknowledged is the event of an administrator's acknowledgement.
const EventAcknowledged = "restore_acknowledged"

// ErrNotPending is Acknowledge for a restore that does not wait for one:
// acknowledged before, or not the last.
var ErrNotPending = errors.New("that restore does not wait to be acknowledged")

// Log is the audit log as this package uses it.
type Log interface {
	Append(ctx context.Context, entry audit.Entry) (audit.Receipt, error)
	Each(ctx context.Context, event string, visit func(audit.Record)) error
}

// Pending is the last restore while no administrator has acknowledged it.
type Pending struct {
	// Record is the number of its audit record.
	Record uint64 `json:"record"`
	// At is when the start that found it recorded it.
	At time.Time `json:"at"`
	// LogBegun says that it was no backup but an audit log begun anew
	// beside the stores.
	LogBegun bool `json:"log_begun,omitempty"`
}

// Restores is what the audit log holds of restores. It is safe for
// concurrent use.
type Restores struct {
	log   Log
	times []time.Time
	// begun is when an audit log was last begun anew beside the stores.
	begun   time.Time
	mu      sync.Mutex
	pending *Pending
}

// acknowledged are the arguments of the acknowledgement's record.
type acknowledged struct {
	Record uint64 `json:"record"`
}

// Open reads the restores and the last acknowledgement from the log. A
// restore recorded by a version that ended no approval waits for none: the
// page would say of it what did not happen.
func Open(ctx context.Context, log Log) (*Restores, error) {
	r := &Restores{log: log}
	if err := log.Each(ctx, snapshot.Event, func(rec audit.Record) {
		r.times = append(r.times, rec.Time)
		r.pending = nil
		var e snapshot.Ending
		if json.Unmarshal(rec.Arguments, &e) == nil && e.EndsGrants {
			r.pending = &Pending{Record: rec.Seq, At: rec.Time, LogBegun: e.LogBegun}
		}
		if e.LogBegun {
			r.begun = rec.Time
		}
	}); err != nil {
		return nil, fmt.Errorf("read the restores: %w", err)
	}
	if err := log.Each(ctx, EventAcknowledged, func(rec audit.Record) {
		if r.pending != nil && rec.Seq > r.pending.Record {
			r.pending = nil
		}
	}); err != nil {
		return nil, fmt.Errorf("read the acknowledged restores: %w", err)
	}
	return r, nil
}

// Times are when the restores were recorded, oldest first.
func (r *Restores) Times() []time.Time { return r.times }

// LogBegun is when the audit log was begun anew beside the stores, zero
// if it never was. The restores before it are not known.
func (r *Restores) LogBegun() time.Time { return r.begun }

// Pending is the restore that waits to be acknowledged, nil without one.
func (r *Restores) Pending() *Pending {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.pending == nil {
		return nil
	}
	p := *r.pending
	return &p
}

// Acknowledge records that the administrator by has seen the restore with
// the number given. It takes effect only once it is recorded.
func (r *Restores) Acknowledge(ctx context.Context, record uint64, by string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.pending == nil || r.pending.Record != record {
		return ErrNotPending
	}
	args, err := json.Marshal(acknowledged{record})
	if err != nil {
		return fmt.Errorf("encode the acknowledgement: %w", err)
	}
	if _, err := r.log.Append(ctx, audit.Entry{Event: EventAcknowledged, Arguments: args, Approver: by}); err != nil {
		return fmt.Errorf("record the acknowledgement: %w", err)
	}
	r.pending = nil
	return nil
}

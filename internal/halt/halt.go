// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package halt is the kill switch: one persistent flag that, while set,
// makes the gate refuse every tool call. It survives a restart, so that a
// server stopped in an emergency does not come back open.
package halt

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/datafile"
)

// Event is the audit log's event for a change of the switch; its
// decision is "engaged" or "released".
const Event = "kill_switch"

// flagTemp is the pattern of the flag's temp file.
const flagTemp = ".halted-*"

// Appender is the audit log as the switch records a change in it.
type Appender interface {
	Append(ctx context.Context, entry audit.Entry) (audit.Receipt, error)
}

// Log is the audit log as the switch uses it: it records a change, and at
// Open it is read for the last one.
type Log interface {
	Appender
	Last(ctx context.Context, event string) (audit.Record, bool, error)
}

// Switch is the kill switch. The flag is the existence of a file.
type Switch struct {
	mu      sync.RWMutex
	path    string
	audit   Appender
	engaged bool
}

// Open returns the switch whose state is kept at path. It is engaged when
// the flag file exists or when the audit log's last change of the switch
// engaged it: either alone keeps tool calls halted, so neither a lost flag
// (a write cut by a power loss, a file deleted by hand) nor a record that
// could not be written releases it. A release needs both: its record, and
// the flag gone.
//
// A flag the log says is engaged but the file lacks is written again. If
// that fails, Open fails: the disk under the data directory is broken, and
// a server that does not start halts every call too.
func Open(ctx context.Context, path string, log Log) (*Switch, error) {
	// A write killed between its temp file and the rename left the temp
	// file. Removing it is safe because Open runs under the data
	// directory's lock (ADR 0014).
	if err := datafile.Sweep(path, flagTemp); err != nil {
		return nil, fmt.Errorf("kill switch: remove leftover temp files: %w", err)
	}
	s := &Switch{path: path, audit: log}
	_, err := os.Stat(path)
	flagged := err == nil
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		// A state that cannot be read is treated as an error, not as "off".
		return nil, fmt.Errorf("kill switch: %w", err)
	}
	last, recorded, err := log.Last(ctx, Event)
	if err != nil {
		return nil, fmt.Errorf("kill switch: read the last record: %w", err)
	}
	logged := recorded && last.Decision == "engaged"
	s.engaged = flagged || logged
	if logged && !flagged {
		if err := datafile.Write(path, flagTemp, flag); err != nil {
			return nil, fmt.Errorf("kill switch is engaged by the audit log's line %d, but its flag could not be stored again: %w", last.Seq, err)
		}
	}
	return s, nil
}

// flag is the content of the flag file; only its existence counts.
var flag = []byte("engaged\n")

// Engaged reports whether tool calls are halted.
func (s *Switch) Engaged() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.engaged
}

// Set engages or releases the switch. by is the Home Assistant user who
// did it.
//
// Engaging takes effect even if it cannot be recorded or stored: stopping
// must not depend on a working disk. Releasing takes effect only once it is
// in the audit log and the stored flag is gone.
func (s *Switch) Set(ctx context.Context, engage bool, by string) error {
	if by == "" {
		return errors.New("kill switch: a change needs the user who made it")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if engage {
		s.engaged = true
		_, auditErr := s.audit.Append(ctx, audit.Entry{Event: Event, Decision: "engaged", Approver: by})
		fileErr := datafile.Write(s.path, flagTemp, flag)
		if err := errors.Join(auditErr, fileErr); err != nil {
			return fmt.Errorf("kill switch is engaged, but that could not be recorded or stored: %w", err)
		}
		return nil
	}
	if _, err := s.audit.Append(ctx, audit.Entry{Event: Event, Decision: "released", Approver: by}); err != nil {
		return fmt.Errorf("kill switch stays engaged, the release could not be recorded: %w", err)
	}
	if err := datafile.Remove(s.path); err != nil {
		return fmt.Errorf("kill switch stays engaged, the stored flag could not be removed: %w", err)
	}
	s.engaged = false
	return nil
}

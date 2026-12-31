// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package audit

import (
	"errors"
	"os"
	"time"
)

// errInjected is the failure the stand-in files below report.
var errInjected = errors.New("injected I/O failure")

// syncFailsOnce writes every line whole, but reports the first sync after
// it as failed: the line is in the file, the caller is told it is not.
type syncFailsOnce struct {
	appendFile
	failed bool
}

func (f *syncFailsOnce) Sync() error {
	if !f.failed {
		f.failed = true
		return errInjected
	}
	return f.appendFile.Sync()
}

// writeTornOnce writes half of the first line it is given and reports the
// write as failed, as a full disk does.
type writeTornOnce struct {
	appendFile
	torn bool
}

func (f *writeTornOnce) Write(p []byte) (int, error) {
	if !f.torn {
		f.torn = true
		n, err := f.appendFile.Write(p[:len(p)/2])
		if err != nil {
			return n, err
		}
		return n, errInjected
	}
	return f.appendFile.Write(p)
}

// keepsItsTail is a file that cannot be made shorter.
type keepsItsTail struct{ appendFile }

func (keepsItsTail) Truncate(int64) error { return errInjected }

// tailOfAnother writes half of the first line it is given, reports the
// write as failed, and has another process's bytes follow at once.
type tailOfAnother struct{ writeTornOnce }

func (f *tailOfAnother) Write(p []byte) (int, error) {
	n, err := f.writeTornOnce.Write(p)
	if err != nil {
		_, _ = f.appendFile.Write([]byte("another's"))
	}
	return n, err
}

// FailNextSync makes the next sync of l's file fail after its line was
// written.
func FailNextSync(l *Log) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.file = &syncFailsOnce{appendFile: l.file}
}

// TearNextWrite makes the next write to l's file stop halfway and fail.
func TearNextWrite(l *Log) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.file = &writeTornOnce{appendFile: l.file}
}

// TearNextWriteForGood is TearNextWrite on a file that cannot be made
// shorter afterwards.
func TearNextWriteForGood(l *Log) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.file = &writeTornOnce{appendFile: keepsItsTail{l.file}}
}

// TearNextWriteBeforeAnother is TearNextWrite with bytes this Log did not
// write behind the torn line.
func TearNextWriteBeforeAnother(l *Log) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.file = &tailOfAnother{writeTornOnce{appendFile: l.file}}
}

// WithLock has Open take the lock with lock instead of the platform's.
func WithLock(lock func(*os.File) error) Option {
	return func(l *Log) { l.lock = lock }
}

// WithClock gives the log a clock of the test's own, so that a line's
// bytes are the same in every run.
func WithClock(now func() time.Time) Option {
	return func(l *Log) { l.now = now }
}

// MaxUnknown is maxUnknown.
const MaxUnknown = maxUnknown

// UnknownAfter returns what is remembered after n writes, the records 1,
// 3, 5 and on, were each closed as unknown.
func UnknownAfter(n uint64) []uint64 {
	p := pairing{open: map[uint64]Record{}}
	for i := range n {
		p.take(Record{Seq: 2*i + 1, Entry: Entry{Phase: PhaseIntent}})
		p.take(Record{Seq: 2*i + 2, Entry: Entry{Event: EventOutcomeUnknown, Intent: 2*i + 1}})
	}
	return p.unknown
}

// LockFile is the platform's lock.
var LockFile = lockFile

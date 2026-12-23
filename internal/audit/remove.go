// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package audit

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/SukramJ/ha-airlock/internal/datafile"
)

// EventSegmentsRemoved records that an administrator removes the oldest
// segments of the log. It is written before the first file goes.
const EventSegmentsRemoved = "segments_removed"

// ErrNotRemovable reports a removal that does not name the end of a closed
// segment.
var ErrNotRemovable = errors.New("no closed segment of the audit log ends there")

// ErrRemovalPending reports a removal shorter than the one on record, whose
// files are still there.
var ErrRemovalPending = errors.New("a longer removal is on record and not ended")

// removed are the arguments of a segments_removed record.
type removed struct {
	// Through is the number of the last record removed, Head its hash: the
	// one the oldest segment left names as the one before its own.
	Through uint64 `json:"through"`
	Head    string `json:"head"`
	// Segments and Bytes are what the removal frees.
	Segments int   `json:"segments"`
	Bytes    int64 `json:"bytes"`
	// Missing are the records up to Through that were gone before, by this
	// removal and the ones it follows: it does not answer for them.
	Missing []Gap `json:"missing,omitempty"`
}

// Removal is a removal of the log's oldest segments, as it is on record.
type Removal struct {
	Through uint64
	Head    string
	// At is when, By who and Record the number of the record.
	At     time.Time
	By     string
	Record uint64
	// Missing are the records up to Through no removal took.
	Missing []Gap
}

// removalOf reads the removal from its record.
func removalOf(r *Record) (Removal, error) {
	var args removed
	if err := json.Unmarshal(r.Arguments, &args); err != nil {
		return Removal{}, fmt.Errorf("%w: arguments of the removal in record %d: %w", ErrBroken, r.Seq, err)
	}
	return Removal{Through: args.Through, Head: args.Head, At: r.Time, By: r.Approver, Record: r.Seq, Missing: args.Missing}, nil
}

// removal is the last removal on record. The caller holds l.mu, or is Open.
func (l *Log) removal() (Removal, bool) {
	held := l.standing.held[EventSegmentsRemoved]
	if len(held) == 0 {
		return Removal{}, false
	}
	r, err := removalOf(&held[len(held)-1].record)
	return r, err == nil
}

// Remove removes the closed segments up to the one that ends with record
// through, for the administrator by. The removal is on record first, with
// the hash the log goes on from; then the files go, the oldest first. What
// is in force does not change: the segments left carry it. A removal cut
// short is ended by the next start that no backup stands beside (WithFree).
//
// free refuses the removal by an error: while a backup is taken its archive
// would hold the log without these segments and without the record. It is
// asked before the record is written and again behind it: a backup that
// began in between may state the log without the record, so the files stay
// until such a start. One that begins later states it with the record.
func (l *Log) Remove(ctx context.Context, through uint64, by string, free func() error) error {
	if by == "" {
		return errors.New("audit log: a removal needs the user who made it")
	}
	// Readers of closed segments end first, and none begins until the files
	// and the list of them agree again.
	l.keep.Lock()
	defer l.keep.Unlock()
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.failed != nil {
		return l.failed
	}
	if len(l.early) > 0 {
		// The active segment does not carry what this start read from the
		// ones before: the next one does.
		if len(l.pairs.open) > 0 {
			return errors.New("audit log: a write is under way, and the segments before hold what is in force until it ends")
		}
		if err := l.rotate(ctx, l.now().UTC()); err != nil {
			return err
		}
	}
	segments := append(slices.Clone(l.closed), l.active)
	at := slices.IndexFunc(segments, func(s Segment) bool { return s.First == through+1 })
	if at < 1 {
		return fmt.Errorf("%w: record %d", ErrNotRemovable, through)
	}
	// The last removal on record is the one a start ends: a shorter one
	// behind it would leave files the first says are gone.
	if r, ok := l.removal(); ok && through < r.Through {
		return fmt.Errorf("%w: up to record %d, by record %d; one up to record %d would undo it", ErrRemovalPending, r.Through, r.Record, through)
	}
	// The hash is the one the next segment goes on from, so that the
	// record holds also where the last segment removed is broken.
	head, err := prevOf(segments[at].Path)
	if err != nil {
		return fmt.Errorf("read the segment after record %d: %w", through, err)
	}
	args := removed{Through: through, Head: head, Segments: at, Missing: l.missingBefore(segments[:at], through)}
	for _, seg := range segments[:at] {
		info, err := os.Stat(seg.Path)
		if err != nil {
			return fmt.Errorf("read the audit log's segment: %w", err)
		}
		args.Bytes += info.Size()
	}
	encoded, err := json.Marshal(args)
	if err != nil {
		return fmt.Errorf("encode the removal: %w", err)
	}
	if err := free(); err != nil {
		return err
	}
	if _, err := l.append(ctx, Entry{Event: EventSegmentsRemoved, Arguments: encoded, Approver: by}); err != nil {
		return fmt.Errorf("record the removal: %w", err)
	}
	if err := free(); err != nil {
		return fmt.Errorf("the removal is on record, and the next start without a backup under way ends it: %v", err) //nolint:errorlint // not the refusal that leaves no record
	}
	return l.endRemoval(true)
}

// missingBefore are the records up to through that neither segments nor a
// removal before account for.
func (l *Log) missingBefore(segments []Segment, through uint64) []Gap {
	next := uint64(1)
	var gaps []Gap
	if r, ok := l.removal(); ok {
		next, gaps = r.Through+1, slices.Clone(r.Missing)
	}
	for i, seg := range segments {
		if seg.First > next {
			gaps = append(gaps, Gap{First: next, Last: seg.First - 1})
		}
		if e, err := readEnds(seg.Path); err == nil {
			// A removal not ended yet accounts for more than its files say.
			next = max(next, e.last.Seq+1)
		} else if i+1 < len(segments) {
			// Where it ends is not known, nor whether something is missing.
			next = max(next, segments[i+1].First)
		} else {
			next = through + 1
		}
	}
	if next <= through {
		gaps = append(gaps, Gap{First: next, Last: through})
	}
	return gaps
}

// endRemoval removes the segments the last removal on record names and
// that are still there, the oldest first: a file that is left always
// follows the ones that are gone. The caller holds l.keep and l.mu, or is
// Open. asked says that an administrator asks now: a start does not take a
// first file away that is not whole and the one the record speaks of, and
// none while a backup may still copy it (WithFree).
func (l *Log) endRemoval(asked bool) error {
	r, ok := l.removal()
	if !ok {
		return nil
	}
	gone := false
	for len(l.closed) > 0 {
		seg := l.closed[0]
		next := l.active.First
		if len(l.closed) > 1 {
			next = l.closed[1].First
		}
		if next > r.Through+1 {
			break
		}
		if !asked && seg.Path == l.path {
			if e, err := readEnds(l.path); err != nil || !e.closed || e.last.Seq > r.Through {
				if l.logger != nil {
					l.logger.Warn("a removal of the audit log's first files is on record, and audit.jsonl is not the file it speaks of or is not whole; it stays, look at it and remove it on the page",
						slog.Uint64("record", r.Record), slog.Any("error", err))
				}
				break
			}
		}
		if !asked && !gone && l.free != nil {
			if err := l.free(); err != nil {
				if l.logger != nil {
					l.logger.Warn("a removal of the audit log's oldest files is on record and not ended; the files stay until a start with no backup under way",
						slog.Uint64("record", r.Record), slog.Uint64("through", r.Through), slog.Any("error", err))
				}
				return nil
			}
		}
		if seg.Path == l.path {
			if err := l.putMoved(); err != nil {
				return err
			}
		} else if err := os.Remove(seg.Path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove the audit log's segment: %w", err)
		}
		l.closed = slices.Clone(l.closed[1:])
		delete(l.facts, seg.First)
		gone = true
	}
	if !gone {
		return nil
	}
	if !asked && l.logger != nil {
		l.logger.Warn("ended a removal of the audit log's oldest files that was cut short", slog.Uint64("record", r.Record), slog.Uint64("through", r.Through))
	}
	if err := datafile.SyncDir(filepath.Join(filepath.Dir(l.path), SegmentsDir)); err != nil {
		return fmt.Errorf("sync the segments' directory: %w", err)
	}
	return nil
}

// settleFirst says whether the first segment's file holds records. Where
// it holds none and later segments are there, it is made to say so.
// Where there is none of either, the line that says the log is elsewhere is
// taken out: the log begins anew.
func (l *Log) settleFirst(later bool) (bool, error) {
	if err := datafile.Sweep(l.path, movedTemp); err != nil {
		return false, fmt.Errorf("sweep the audit log's directory: %w", err)
	}
	info, err := l.first.Stat()
	if err != nil {
		return false, fmt.Errorf("read audit log: %w", err)
	}
	holds, err := holdsRecords(l.path)
	switch {
	case err != nil || holds:
		return holds, err
	case later && info.Size() == 0:
		return false, l.putMoved()
	case later || info.Size() == 0:
		return false, nil
	}
	if err := l.first.Truncate(0); err != nil {
		return false, fmt.Errorf("begin the audit log anew: %w", err)
	}
	if err := l.first.Sync(); err != nil {
		return false, fmt.Errorf("begin the audit log anew: %w", err)
	}
	return false, nil
}

// movedTemp is the pattern of the temp file of the line that stands for the
// first segment.
const movedTemp = ".audit-moved-*"

// putMoved puts a file with the one line EventMoved in the first segment's
// place. The new file is locked before it takes the name, and the old one
// stays locked until then, so the log's path never names a file another
// process could lock.
func (l *Log) putMoved() error {
	body, hash, err := encode(&stored{V: formatSegments, Seq: 1, Prev: genesis, Time: l.now().UTC(), Entry: Entry{Event: EventMoved}})
	if err != nil {
		return err
	}
	var out bytes.Buffer
	writeLine(&out, body, hash)
	out.WriteByte('\n')
	dir := filepath.Dir(l.path)
	file, err := os.CreateTemp(dir, movedTemp)
	if err != nil {
		return fmt.Errorf("replace the first segment: %w", err)
	}
	if err := l.takePlace(file, l.path, out.Bytes()); err != nil {
		_ = file.Close()
		_ = os.Remove(file.Name())
		return fmt.Errorf("replace the first segment: %w", err)
	}
	_ = l.first.Close()
	l.first = file
	if err := datafile.SyncDir(dir); err != nil {
		return fmt.Errorf("sync the audit log's directory: %w", err)
	}
	return nil
}

// takePlace writes data to file, locks it and gives it the name path.
func (l *Log) takePlace(file *os.File, path string, data []byte) error {
	if err := file.Chmod(0o600); err != nil {
		return err
	}
	if _, err := file.Write(data); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := l.lock(file); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

// holdsRecords says whether the file at path, the first segment's, holds
// records: it is there, is not empty and is not the line that stands for a
// segment that is gone.
func holdsRecords(path string) (bool, error) {
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("open audit log: %w", err)
	}
	if info.Size() == 0 {
		return false, nil
	}
	if info.Size() > maxLine {
		return true, nil
	}
	first, s, err := readFirstLine(path)
	if err != nil {
		// It holds something; the walk says what is wrong with it.
		return true, nil //nolint:nilerr // see above
	}
	return s.V != formatSegments || first.Event != EventMoved, nil
}

// Empty says whether the log at path holds no record in any segment.
func Empty(path string) (bool, error) {
	later, err := LaterSegments(path)
	if err != nil || len(later) > 0 {
		return false, err
	}
	holds, err := holdsRecords(path)
	return !holds, err
}

// removed takes the records an administrator removed out of what is
// missing, and checks that the log goes on from the hash the removal names.
func (c *checker) removed() error {
	held := c.fold.held[EventSegmentsRemoved]
	if len(held) == 0 {
		return nil
	}
	r, err := removalOf(&held[len(held)-1].record)
	if err != nil {
		return err
	}
	c.whole.Removed = &r
	if len(c.whole.Missing) == 0 || c.whole.Missing[0].First != 1 || c.first-1 > r.Through {
		return nil
	}
	c.whole.Missing = c.whole.Missing[1:]
	if c.first-1 == r.Through && c.firstPrev != r.Head {
		return fmt.Errorf("%w: it does not go on from the last record removed (record %d)", ErrBroken, r.Record)
	}
	return nil
}

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package audit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// EventSegmentsMissing records that segments of the log are gone though no
// record says that an administrator removed them.
const EventSegmentsMissing = "segments_missing"

// ErrMissing is wrapped by the error that reports a log whose segments
// hold, each and to one another, and of which some are not there.
var ErrMissing = errors.New("segments of the audit log are missing")

// Gap is a run of records that no file holds.
type Gap struct {
	First uint64 `json:"first"`
	Last  uint64 `json:"last"`
}

// missing are the arguments of a segments_missing record.
type missing struct {
	Records []Gap `json:"records"`
}

// Whole is what the check of a log's segments, all of them, found.
type Whole struct {
	// Summary is of the records there are: Records counts them, First and
	// Last are the ends, Head, Closed, Open and Unknown are the last
	// segment's.
	Summary
	// Segments is the number of files.
	Segments int
	// Broken names, by its first record, each segment that does not hold,
	// and says why.
	Broken []BrokenSegment
	// Missing are the records whose segments are gone, and no record says
	// that an administrator removed them.
	Missing []Gap
	// Removed is the last removal on record, nil without one.
	Removed *Removal
}

// BrokenSegment is a segment whose chain does not hold, or that does not
// go on from the one before.
type BrokenSegment struct {
	First uint64
	Err   error
}

// VerifyLog verifies the log whose first segment is at path, all of its
// segments and how each goes on from the one before: that it is closed,
// that numbers and hashes run on, and that the records carried over are
// the ones in force, each as it was written. It takes no lock and can run
// beside the server that writes the log.
//
// The error is the first finding: ErrBroken before ErrNewer before
// ErrMissing.
func VerifyLog(ctx context.Context, path string) (Whole, error) {
	for {
		segments, err := segmentsOf(path)
		if err != nil {
			return Whole{}, err
		}
		if len(segments) == 0 {
			return Whole{}, fmt.Errorf("open audit log: %w: %s", os.ErrNotExist, path)
		}
		w, err := verifySegments(ctx, segments, -1)
		if !w.Closed || len(w.Broken) > 0 {
			return w, err
		}
		// The last segment is closed. A server may have gone on in the next
		// since the files were listed.
		again, listErr := segmentsOf(path)
		if listErr != nil {
			return w, listErr
		}
		if len(again) == len(segments) {
			return w, err
		}
	}
}

// segmentsOf lists every segment of the log at path that is there.
func segmentsOf(path string) ([]Segment, error) {
	later, err := LaterSegments(path)
	if err != nil {
		return nil, err
	}
	if len(later) > 0 {
		// The file in the first segment's place may hold the lock and no
		// record.
		if holds, err := holdsRecords(path); err != nil || !holds {
			return later, err
		}
	} else if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("open audit log: %w", err)
	}
	return append([]Segment{{First: 1, Path: path}}, later...), nil
}

// verifySegments verifies segments in order. size, unless negative, is how
// much of the last one is read: what a running server had written.
func verifySegments(ctx context.Context, segments []Segment, size int64) (Whole, error) {
	c := checker{fold: newStanding(declaredIn(segments)), next: 1, prev: genesis, sure: true}
	c.whole.Segments = len(segments)
	var newer error
	for i, seg := range segments {
		last := i == len(segments)-1
		limit := int64(-1)
		if last {
			limit = size
		}
		summary, err := c.segment(ctx, seg, limit)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return c.whole, fmt.Errorf("verify audit log: %w", ctxErr)
		}
		if err == nil && !summary.Closed && !last {
			err = fmt.Errorf("%w: another segment follows, and this one is not closed", ErrBroken)
		}
		if err == nil && summary.Moved {
			err = fmt.Errorf("%w: the file only says that the log goes on in %s, and nothing is there", ErrBroken, SegmentsDir)
		}
		c.whole.Records += summary.Records
		if c.whole.First == 0 {
			c.whole.First = summary.First
		}
		c.whole.Last, c.whole.Head, c.whole.Closed = summary.Last, summary.Head, summary.Closed
		c.whole.Open, c.whole.Unknown = summary.Open, summary.Unknown
		if i == 0 {
			c.first, c.firstPrev = summary.First, summary.prev
		}
		c.next, c.prev, c.unknown, c.sure = summary.Last+1, summary.Head, summary.Unknown, err == nil
		switch {
		case errors.Is(err, ErrNewer):
			if newer == nil {
				newer = named(seg, err)
			}
		case err != nil:
			c.whole.Broken = append(c.whole.Broken, BrokenSegment{First: seg.First, Err: named(seg, err)})
		}
	}
	if err := c.removed(); err != nil {
		c.whole.Broken = append([]BrokenSegment{{First: segments[0].First, Err: named(segments[0], err)}}, c.whole.Broken...)
	}
	switch {
	case len(c.whole.Broken) > 0:
		return c.whole, c.whole.Broken[0].Err
	case newer != nil:
		return c.whole, newer
	case len(c.whole.Missing) > 0:
		return c.whole, fmt.Errorf("%w: %s", ErrMissing, gaps(c.whole.Missing))
	}
	return c.whole, nil
}

// named puts the file's name before an error about a segment.
func named(seg Segment, err error) error {
	return fmt.Errorf("%s: %w", filepath.Base(seg.Path), err)
}

func gaps(missing []Gap) string {
	parts := make([]string, len(missing))
	for i, g := range missing {
		parts[i] = fmt.Sprintf("records %d to %d", g.First, g.Last)
	}
	return strings.Join(parts, ", ")
}

// declaredIn are the standing events any of the segments declares, with
// the kind that keeps more where two differ. A first line that cannot be
// read declares none; the walk reports it.
func declaredIn(segments []Segment) map[string]Kind {
	kinds := map[string]Kind{}
	for _, seg := range segments {
		if seg.First == 1 {
			continue
		}
		e, err := readFirst(seg.Path)
		if err != nil {
			continue
		}
		var o opening
		if json.Unmarshal(e.Arguments, &o) != nil {
			continue
		}
		for event, kind := range o.Standing {
			if kinds[event] != KeepAll {
				kinds[event] = kind
			}
		}
	}
	return kinds
}

// readFirst reads the first line of the file at path.
func readFirst(path string) (Record, error) {
	r, _, err := readFirstLine(path)
	return r, err
}

func readFirstLine(path string) (Record, *parsed, error) {
	file, err := os.Open(path) //nolint:gosec // a file of the operator's log
	if err != nil {
		return Record{}, nil, fmt.Errorf("open audit log: %w", err)
	}
	defer func() { _ = file.Close() }()
	raw, err := readLine(newReader(file))
	if err != nil {
		return Record{}, nil, err
	}
	return parseLine(raw)
}

// checker goes through a log's segments and holds what the next one must
// go on from.
type checker struct {
	whole Whole
	fold  *standing
	// next, prev and unknown are the number, the hash and the intents
	// closed as unknown the next segment goes on from.
	next    uint64
	prev    string
	unknown []uint64
	// sure says that the segment before was read to its end and holds;
	// without it nothing is said of how the next one follows.
	sure bool
	// first and firstPrev are the first record there is and the hash it
	// names as the one before it.
	first     uint64
	firstPrev string
}

// segment verifies one segment and how it follows the one before.
func (c *checker) segment(ctx context.Context, seg Segment, size int64) (Summary, error) {
	file, err := os.Open(seg.Path)
	if err != nil {
		return Summary{}, fmt.Errorf("%w: %w", ErrBroken, err)
	}
	defer func() { _ = file.Close() }()
	var r io.Reader = file
	if size >= 0 {
		r = io.LimitReader(file, size)
	}
	var expected, carried []kept
	var known map[string]bool
	summary, err := walk(r, func(v visited) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if v.opening != nil {
			follows, err := c.follows(seg, v)
			if err != nil {
				return err
			}
			if !follows {
				c.fold.forget()
			}
			// Only of an event whose every record was read can the carried
			// ones be told right or wrong.
			known = maps.Clone(c.fold.whole)
			expected = slices.DeleteFunc(c.fold.carry(v.opening.Standing), func(k kept) bool { return !known[k.record.Event] })
			if follows && !slices.Equal(v.opening.Unknown, c.unknown) {
				return fmt.Errorf("%w: line %d: the writes of unknown outcome are not the ones the segments before hold", ErrBroken, v.Seq)
			}
			if follows && !slices.Equal(v.opening.Events, c.fold.events()) {
				return fmt.Errorf("%w: line %d: the events it names are not the ones the segments before hold", ErrBroken, v.Seq)
			}
			c.fold.open(v.opening, follows)
		}
		if v.Carried != nil && known[v.Carried.Event] {
			carried = append(carried, v.kept)
		}
		c.fold.take(v)
		return nil
	})
	if err != nil {
		return summary, err
	}
	if summary.First != seg.First && (summary.Records > 0 || seg.First != 1) {
		return summary, fmt.Errorf("%w: it begins at record %d, not at %d", ErrBroken, summary.First, seg.First)
	}
	return summary, sameCarried(expected, carried)
}

// follows says whether the segment that opens with v goes on from the one
// before, and notes the records missing between them.
func (c *checker) follows(seg Segment, v visited) (bool, error) {
	switch {
	case v.Seq != seg.First:
		return false, fmt.Errorf("%w: it begins at record %d, not at %d", ErrBroken, v.Seq, seg.First)
	case !c.sure:
		return false, nil
	case v.Seq < c.next:
		return false, fmt.Errorf("%w: it begins at record %d, which the segment before it holds", ErrBroken, v.Seq)
	case v.Seq > c.next:
		c.whole.Missing = append(c.whole.Missing, Gap{First: c.next, Last: v.Seq - 1})
		return false, nil
	case v.prev != c.prev:
		return false, fmt.Errorf("%w: line %d: previous hash does not match the segment before", ErrBroken, v.Seq)
	}
	return true, nil
}

// sameCarried checks what a segment carries against what the segments
// before it hold.
func sameCarried(expected, carried []kept) error {
	for i := range max(len(expected), len(carried)) {
		switch {
		case i >= len(carried) || (i < len(expected) && expected[i].record.Seq < carried[i].record.Seq):
			return fmt.Errorf("%w: record %d (%s) is in force and not carried", ErrBroken, expected[i].record.Seq, expected[i].record.Event)
		case i >= len(expected) || expected[i].record.Seq > carried[i].record.Seq:
			return fmt.Errorf("%w: record %d (%s) is carried and not in force", ErrBroken, carried[i].record.Seq, carried[i].record.Event)
		case expected[i].record.Hash != carried[i].record.Hash:
			return fmt.Errorf("%w: the carried record %d is not the one the segment before holds", ErrBroken, carried[i].record.Seq)
		}
	}
	return nil
}

// Check verifies every segment of the open log, the closed ones among
// them, which Open leaves aside so that a start does not grow with the
// log. A finding does not stop the server: a closed segment takes no more
// lines, so nothing can bury it. Segments that are gone without a record
// of their removal are recorded, once for the same ones.
func (l *Log) Check(ctx context.Context) (Whole, error) {
	l.keep.RLock()
	defer l.keep.RUnlock()
	l.mu.Lock()
	info, err := l.file.Stat()
	segments := append(slices.Clone(l.closed), l.active)
	l.mu.Unlock()
	if err != nil {
		return Whole{}, fmt.Errorf("read audit log: %w", err)
	}
	w, err := verifySegments(ctx, segments, info.Size())
	if ctx.Err() != nil {
		return w, err
	}
	l.mu.Lock()
	l.checked = &w
	l.mu.Unlock()
	if len(w.Missing) == 0 {
		return w, err
	}
	if recordErr := l.recordMissing(ctx, w.Missing); recordErr != nil {
		return w, errors.Join(err, recordErr)
	}
	return w, err
}

// recordMissing appends that records are gone, unless the last record of
// it names the same ones.
func (l *Log) recordMissing(ctx context.Context, gone []Gap) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if held := l.standing.held[EventSegmentsMissing]; len(held) > 0 {
		var last missing
		if json.Unmarshal(held[len(held)-1].record.Arguments, &last) == nil && slices.Equal(last.Records, gone) {
			return nil
		}
	}
	args, err := json.Marshal(missing{Records: gone})
	if err != nil {
		return fmt.Errorf("encode the missing segments: %w", err)
	}
	if l.logger != nil {
		l.logger.WarnContext(ctx, "segments of the audit log are gone, and no record says who removed them", slog.String("missing", gaps(gone)))
	}
	if l.failed != nil {
		return l.failed
	}
	if _, err := l.append(ctx, Entry{Event: EventSegmentsMissing, Arguments: args}); err != nil {
		return fmt.Errorf("record the missing segments: %w", err)
	}
	return nil
}

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package audit

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// maxSegments bounds the segments one Read goes through, so that a page
// costs no more on a log of years than on one of days. A filter that
// matches nothing in them returns an empty page and where to go on.
const maxSegments = 4

// Read returns up to limit records older than the one numbered before that
// the filter selects, newest first; before 0 starts at the newest record.
// It reads the segment that holds the record before that one, and the
// segments before it until the page is full, up to maxSegments. A page
// that holds fewer than limit records and has no Next holds every older
// match there is.
//
// Each segment is verified whole as it is read, with how the next one goes
// on from it; the active one is compared with the last line this Log
// wrote. A file that was changed, or cut short, while the server runs is
// therefore reported, with an error wrapped around ErrBroken; the page then
// holds the records up to the break. Lines appended while Read runs are not
// part of its page.
func (l *Log) Read(ctx context.Context, before uint64, limit int, filter Filter) (Page, error) {
	l.keep.RLock()
	defer l.keep.RUnlock()
	at, err := l.instant()
	if err != nil {
		return Page{}, err
	}
	p := newPager(before, min(max(limit, 1), maxPage), filter)
	p.page.Open, p.page.Unknown = at.open, at.unknown
	segments := append(slices.Clone(at.closed), at.active)
	i := len(segments) - 1
	for i > 0 && before != 0 && segments[i].First >= before {
		i--
	}
	for read := 0; i >= 0 && read < maxSegments && len(p.page.Records) < p.limit; i-- {
		if read > 0 && !reaches(segments[i], p.page.First) {
			// Records between the two are gone: a page speaks of records that
			// follow one another.
			break
		}
		p.begin()
		var summary Summary
		if i == len(segments)-1 {
			summary, err = at.walk(ctx, p.visit)
		} else {
			summary, err = walkClosed(ctx, segments[i], segments[i+1], p.visit)
		}
		p.end(&summary)
		if err != nil {
			// The segments before may hold.
			switch {
			case !errors.Is(err, ErrBroken):
			case p.older > 0:
				p.page.Next = p.page.Records[len(p.page.Records)-1].Seq
			case i > 0:
				p.page.Next = segments[i].First
			}
			p.page.More = p.page.Next != 0
			return p.page, err
		}
		read++
	}
	switch {
	case p.older > 0:
		p.page.Next = p.page.Records[len(p.page.Records)-1].Seq
	case i >= 0:
		p.page.Next = p.page.First
	}
	p.page.More = p.page.Next != 0
	return p.page, nil
}

// reaches says whether the closed segment ends right before the record
// next. One that cannot be read is said to: reading it reports it.
func reaches(seg Segment, next uint64) bool {
	e, err := readEnds(seg.Path)
	return err != nil || e.last.Seq+1 == next
}

// walkClosed verifies a closed segment and how next goes on from it. That
// records between the two are gone is not its finding but Check's.
func walkClosed(ctx context.Context, seg, next Segment, visit func(visited) error) (Summary, error) {
	summary, err := walkSegment(seg, func(v visited) error {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("read audit log: %w", err)
		}
		return visit(v)
	})
	if err != nil {
		if ctx.Err() == nil && !errors.Is(err, ErrBroken) {
			// It cannot be opened or read, or holds what no closed segment does.
			err = fmt.Errorf("%w: %w", ErrBroken, err)
		}
		return summary, named(seg, err)
	}
	if !summary.Closed {
		return summary, named(seg, fmt.Errorf("%w: another segment follows, and this one is not closed", ErrBroken))
	}
	if summary.Last+1 != next.First {
		return summary, nil
	}
	prev, err := prevOf(next.Path)
	if err != nil {
		return summary, nil //nolint:nilerr // the next one's finding: reading that reports it, and this one holds
	}
	if prev != summary.Head {
		return summary, named(next, fmt.Errorf("%w: previous hash does not match the segment before", ErrBroken))
	}
	return summary, nil
}

// pager gathers a page from the segments read for it, the newest first.
type pager struct {
	page   Page
	before uint64
	limit  int
	filter Filter
	// query is the filter's, folded to lower case.
	query string

	// The rest is of the segment being read, whose records come oldest
	// first: ring holds the last of them the page still takes, oldest at
	// next; older counts the selected ones that fell out of it.
	ring        []Record
	next, older int
	// held are the intents no outcome has closed yet, with their arguments
	// (the walk's own pairing drops them); inRing are the Seqs the ring
	// holds. A write and its outcome stand in one segment.
	held   map[uint64]Counterpart
	inRing map[uint64]bool
}

func newPager(before uint64, limit int, filter Filter) *pager {
	p := &pager{before: before, limit: limit, filter: filter, query: strings.ToLower(filter.Query)}
	p.page.Facets = make(map[Facet]map[string]int, len(Facets))
	for _, facet := range Facets {
		p.page.Facets[facet] = map[string]int{}
	}
	p.page.Records = []Record{}
	p.page.Pairs = map[uint64]Counterpart{}
	return p
}

// begin starts a segment.
func (p *pager) begin() {
	p.ring = make([]Record, 0, p.limit-len(p.page.Records))
	p.next, p.older = 0, 0
	p.held, p.inRing = map[uint64]Counterpart{}, map[uint64]bool{}
}

// visit takes one line.
func (p *pager) visit(v visited) error {
	r := v.Record
	// Pairing runs before the filter and the page's cut: a pair split by
	// either still names its other half.
	var intent Counterpart
	switch {
	case r.Phase == PhaseIntent:
		p.held[r.Seq] = Counterpart{Seq: r.Seq, Time: r.Time, Event: r.Event, Arguments: r.Arguments}
	case r.Intent != 0:
		intent = p.held[r.Intent]
		delete(p.held, r.Intent)
		if p.inRing[r.Intent] {
			p.page.Pairs[r.Intent] = Counterpart{Seq: r.Seq, Time: r.Time, Event: r.Event}
		}
	}
	// The chain is verified over every line whatever the filter: a filter
	// narrows what is returned, never what is checked. The total and the
	// facets speak of every record read, the page only of what is older
	// than before.
	selected := &r.Entry
	if p.filter.HideAnnouncements && intent.Seq != 0 {
		selected = asWrite(r.Entry, intent)
	}
	if !p.filter.count(selected, p.query, p.page.Facets) {
		return nil
	}
	p.page.Total++
	if p.before != 0 && r.Seq >= p.before {
		return nil
	}
	if len(p.ring) < cap(p.ring) {
		p.ring = append(p.ring, r)
	} else {
		p.older++
		delete(p.inRing, p.ring[p.next].Seq)
		delete(p.page.Pairs, p.ring[p.next].Seq)
		p.ring[p.next] = r
		p.next = (p.next + 1) % len(p.ring)
	}
	p.inRing[r.Seq] = true
	if intent.Seq != 0 {
		p.page.Pairs[r.Seq] = intent
	}
	return nil
}

// end puts the segment's records behind those of the newer ones.
func (p *pager) end(summary *Summary) {
	for i := range p.ring {
		p.page.Records = append(p.page.Records, p.ring[(p.next+len(p.ring)-1-i)%len(p.ring)])
	}
	p.page.Verified += summary.Records
	if summary.Records > 0 {
		p.page.First = summary.First
	}
	p.page.Last = max(p.page.Last, summary.Last)
}

// SegmentState is what is known of a segment.
type SegmentState string

const (
	// SegmentActive takes the log's lines; Open or Read has verified it.
	SegmentActive SegmentState = "active"
	// SegmentUnchecked is closed, and the check of this start has not yet
	// ended.
	SegmentUnchecked SegmentState = "unchecked"
	// SegmentVerified is closed and holds.
	SegmentVerified SegmentState = "verified"
	// SegmentBroken does not hold.
	SegmentBroken SegmentState = "broken"
	// SegmentMissing is gone, and no record says who removed it.
	SegmentMissing SegmentState = "missing"
	// SegmentRemoved was removed by an administrator, on record.
	SegmentRemoved SegmentState = "removed"
)

// SegmentInfo is a segment as the page lists it.
type SegmentInfo struct {
	// First and Last are the numbers of its first and last record; Last is
	// zero where the file does not say.
	First uint64       `json:"first"`
	Last  uint64       `json:"last,omitempty"`
	State SegmentState `json:"state"`
	// File is its name, relative to the data directory.
	File string `json:"file,omitempty"`
	// From and To are when its first and last record were written.
	From  *time.Time `json:"from,omitempty"`
	To    *time.Time `json:"to,omitempty"`
	Bytes int64      `json:"bytes,omitempty"`
	// Reason says why a broken segment does not hold.
	Reason string `json:"reason,omitempty"`
	// By is who removed a segment, and Record the record that says so; To
	// is then when.
	By     string `json:"by,omitempty"`
	Record uint64 `json:"record,omitempty"`
	// Missing are those among removed records that were gone before.
	Missing []Gap `json:"missing,omitempty"`
}

// Segments lists the log's segments, the newest first, with those that are
// gone in their place. It reads the ends of each closed file once.
func (l *Log) Segments() ([]SegmentInfo, error) {
	l.keep.RLock()
	defer l.keep.RUnlock()
	at, err := l.instant()
	if err != nil {
		return nil, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]SegmentInfo, 0, len(at.closed)+1)
	for _, seg := range at.closed {
		out = append(out, l.info(seg))
	}
	now := SegmentInfo{First: at.active.First, Last: at.seq, State: SegmentActive, Bytes: at.size, File: l.name(at.active)}
	if first, err := readFirst(at.active.Path); err == nil {
		now.From = &first.Time
	}
	out = append(out, now)
	r, onRecord := l.removal()
	if onRecord {
		out = append(out, SegmentInfo{First: 1, Last: r.Through, State: SegmentRemoved, To: &r.At, By: r.By, Record: r.Record, Missing: r.Missing})
	}
	if l.checked != nil {
		for _, gone := range l.checked.Missing {
			if onRecord && gone.Last <= r.Through {
				// Removed since the check ran, with what was left around it.
				continue
			}
			out = append(out, SegmentInfo{First: gone.First, Last: gone.Last, State: SegmentMissing})
		}
	}
	slices.SortFunc(out, func(a, b SegmentInfo) int {
		if a.First > b.First {
			return -1
		}
		return 1
	})
	return out, nil
}

func (l *Log) name(seg Segment) string {
	if seg.Path == l.path {
		return filepath.Base(l.path)
	}
	return SegmentFile(seg.First)
}

// info is a closed segment's entry of the list. The caller holds l.mu.
func (l *Log) info(seg Segment) SegmentInfo {
	info, known := l.facts[seg.First]
	if !known {
		info = SegmentInfo{First: seg.First, File: l.name(seg)}
		e, err := readEnds(seg.Path)
		if err == nil {
			info.Last, info.From, info.To, info.Bytes = e.last.Seq, &e.first.Time, &e.last.Time, e.size
		}
		if l.facts == nil {
			l.facts = map[uint64]SegmentInfo{}
		}
		l.facts[seg.First] = info
	}
	if l.checked == nil {
		info.State = SegmentUnchecked
		return info
	}
	// One closed after the check was active when it ran, or was written by
	// this Log since.
	info.State = SegmentVerified
	for _, b := range l.checked.Broken {
		if b.First == seg.First {
			info.State, info.Reason = SegmentBroken, b.Err.Error()
		}
	}
	return info
}

// prevOf is the hash the first line of the file at path names as the one
// before it.
func prevOf(path string) (string, error) {
	_, s, err := readFirstLine(path)
	if err != nil {
		return "", err
	}
	if s.Event != EventSegmentOpened {
		return "", errors.New("it does not open a segment")
	}
	return s.Prev, nil
}

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package audit

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// A log is kept in segments (ADR 0054). The first is the file the log is
// opened by; each later one is a file of SegmentsDir beside it, named by
// the number of its first line. A segment is closed by its last line and
// takes no more; the last segment alone is active and has no closing line.
// Numbers and hashes run on over the boundary: the segments in order are
// one chain.
//
// The first line of a later segment says what it carries over: the records
// still in force, each verbatim with its own hash, so that a start reads
// one segment, and a segment removed later changes nothing that holds.
const (
	// SegmentsDir is the directory of the later segments, beside the first.
	SegmentsDir = "audit"
	// segmentTemp is the pattern of a segment's temp file.
	segmentTemp = ".segment-*"
	// segmentSuffix ends a segment's name; its first line's number, in
	// segmentDigits digits, comes before it.
	segmentSuffix = ".jsonl"
	segmentDigits = 20
	// segmentBytes is how much a segment holds, beside what it carries
	// over, before it is closed.
	segmentBytes = 16 << 20
)

// The events of the lines of format 2, which only the Log itself writes.
const (
	// EventSegmentClosed is the last line of a segment.
	EventSegmentClosed = "segment_closed"
	// EventSegmentOpened is the first line of a later segment.
	EventSegmentOpened = "segment_opened"
	// EventCarried is one record still in force, repeated from the segments
	// before.
	EventCarried = "carried"
	// EventMoved is the one line of the file that stands in the first
	// segment's place once that is gone: the log goes on in SegmentsDir.
	// It is no record of the log. Without it a server that knows one file
	// only would find none there, and begin a new chain in silence.
	EventMoved = "log_moved"
)

// formatSegments is the format of the three lines above. A server that
// reads format 1 only finds the chain whole and a newer line, and leaves
// the log alone (ADR 0037).
const formatSegments = 2

// ErrReserved reports an entry whose event only the Log itself writes.
var ErrReserved = errors.New("audit event is the log's own")

// ErrNotStanding reports a read of an event the log was not told to carry
// over. Its records may stand in a segment before, so an answer from the
// active one could be wrong; the read is refused instead.
var ErrNotStanding = errors.New("audit event is not declared as standing")

// Kind says which records of a standing event are carried over a boundary.
type Kind string

const (
	// KeepLast carries the newest record of the event.
	KeepLast Kind = "last"
	// KeepAll carries every record of the event.
	KeepAll Kind = "all"
)

// ownStanding are the Log's own standing events.
var ownStanding = map[string]Kind{EventSegmentsMissing: KeepLast, EventSegmentsRemoved: KeepLast}

// opening are the arguments of a segment_opened line.
type opening struct {
	// Standing are the events carried over, and how: an event missing here
	// was not declared when the segment was opened.
	Standing map[string]Kind `json:"standing"`
	// Carried is the number of carried lines that follow.
	Carried int `json:"carried"`
	// Events are the names of all events the segments before hold, sorted.
	// By it an event declared later is known to have no record there, also
	// when they are gone.
	Events []string `json:"events"`
	// Unknown are the last maxUnknown intents closed as outcome_unknown in
	// the segments before, in the order they were closed.
	Unknown []uint64 `json:"unknown,omitempty"`
	// AfterStop says that a start opened the segment, having found the one
	// before closed and none after it: the server stopped in between, or
	// the segment that followed was taken away.
	AfterStop bool `json:"after_stop,omitempty"`
}

// closing are the arguments of a segment_closed line.
type closing struct {
	// Next is the number the next segment's first line has.
	Next uint64 `json:"next"`
}

func segmentLine(event string) bool {
	return event == EventSegmentClosed || event == EventSegmentOpened || event == EventCarried || event == EventMoved
}

// reserved says whether only the Log itself writes the event.
func reserved(event string) bool {
	return segmentLine(event) || event == EventSegmentsMissing || event == EventSegmentsRemoved
}

// segmentName is the file name of the later segment that begins at first.
func segmentName(first uint64) string {
	return fmt.Sprintf("%0*d%s", segmentDigits, first, segmentSuffix)
}

// SegmentFile names the later segment that begins at first, relative to
// the first segment's directory.
func SegmentFile(first uint64) string {
	return filepath.Join(SegmentsDir, segmentName(first))
}

// Segment is one file of a log.
type Segment struct {
	// First is the number of its first line: 1 for the first segment, what
	// the name says for a later one until a walk has compared it.
	First uint64
	Path  string
}

// LaterSegments lists the segments after the first of the log at path, in
// order. Any other name in their directory is not the log's.
func LaterSegments(path string) ([]Segment, error) {
	dir := filepath.Join(filepath.Dir(path), SegmentsDir)
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list the audit log's segments: %w", err)
	}
	var found []Segment
	for _, e := range entries {
		digits, ok := strings.CutSuffix(e.Name(), segmentSuffix)
		if !ok || len(digits) != segmentDigits || !e.Type().IsRegular() {
			continue
		}
		first, err := strconv.ParseUint(digits, 10, 64)
		if err != nil || first < 2 || segmentName(first) != e.Name() {
			continue
		}
		found = append(found, Segment{First: first, Path: filepath.Join(dir, e.Name())})
	}
	slices.SortFunc(found, func(a, b Segment) int { return cmp.Compare(a.First, b.First) })
	return found, nil
}

// kept is a record as it is carried over: its line's hash and the exact
// bytes that hash is of.
type kept struct {
	record Record
	entry  json.RawMessage
}

// visited is a line as walk hands it on.
type visited struct {
	Record
	// kept is the record the line stands for as a carried line repeats it:
	// for a carried line the one it carries, else the line itself.
	kept kept
	// opening is set on a later segment's first line, with the hash it
	// names as the line's before it.
	opening *opening
	prev    string
}

// standing is the fold of the records still in force.
type standing struct {
	kinds map[string]Kind
	held  map[string][]kept
	// whole says of an event that held is all there is to know of it since
	// the log began.
	whole map[string]bool
	// seen are the events of every line since the log began, declared or
	// not, the segments' own lines left out.
	seen map[string]bool
}

func newStanding(kinds map[string]Kind) *standing {
	s := &standing{kinds: kinds, held: map[string][]kept{}, whole: map[string]bool{}, seen: map[string]bool{}}
	for event := range kinds {
		s.whole[event] = true
	}
	return s
}

// covers says whether records carried as have answer for want.
func covers(have, want Kind) bool {
	return have == want || have == KeepAll
}

// open starts a later segment: what it carries replaces what was held of
// the events it declares, and one that no segment before holds has no
// record. Of any other event the segments before are the only source; follows says that nothing between them and this one is
// missing.
func (s *standing) open(o *opening, follows bool) {
	for event, kind := range s.kinds {
		if covers(o.Standing[event], kind) || !slices.Contains(o.Events, event) {
			s.held[event], s.whole[event] = nil, true
		} else if !follows {
			s.whole[event] = false
		}
	}
	clear(s.seen)
	for _, event := range o.Events {
		s.seen[event] = true
	}
}

// events are the names of all events the log holds, sorted.
func (s *standing) events() []string {
	return slices.Sorted(maps.Keys(s.seen))
}

// forget drops everything: segments are missing, and what they held of any
// event is not known.
func (s *standing) forget() {
	clear(s.held)
	for event := range s.whole {
		s.whole[event] = false
	}
}

// take adds a line, the carried ones included.
func (s *standing) take(v visited) {
	event := v.kept.record.Event
	if !segmentLine(event) {
		s.seen[event] = true
	}
	kind, declared := s.kinds[event]
	if !declared {
		return
	}
	if v.Carried != nil {
		// Held already where the segment does not declare the event as this
		// fold does: open left what the segments before gave.
		for i := range s.held[event] {
			if s.held[event][i].record.Seq == v.kept.record.Seq {
				return
			}
		}
	}
	// The walk reads into a buffer of its own per line, so the bytes are
	// held as they are.
	if kind == KeepLast {
		s.held[event] = s.held[event][:0]
	}
	s.held[event] = append(s.held[event], v.kept)
}

// unsure are the events of which records may be missing.
func (s *standing) unsure() []string {
	var events []string
	for event := range s.kinds {
		if !s.whole[event] {
			events = append(events, event)
		}
	}
	slices.Sort(events)
	return events
}

// carry is what a segment opened now with kinds carries, oldest first.
func (s *standing) carry(kinds map[string]Kind) []kept {
	var out []kept
	for event, kind := range kinds {
		held := s.held[event]
		if kind == KeepLast && len(held) > 1 {
			held = held[len(held)-1:]
		}
		out = append(out, held...)
	}
	slices.SortFunc(out, func(a, b kept) int { return cmp.Compare(a.record.Seq, b.record.Seq) })
	return out
}

// encode returns the bytes of an entry and their hash.
func encode(s *stored) (body []byte, hash string, err error) {
	if body, err = json.Marshal(s); err != nil {
		return nil, "", fmt.Errorf("encode audit entry: %w", err)
	}
	return body, hashOf(body), nil
}

// encodeCarried returns the bytes of a carried line's entry and their
// hash. The record it carries is put in by hand, so that its bytes are the
// ones its own hash is of.
func encodeCarried(s *stored, k *kept) (body []byte, hash string, err error) {
	if body, err = json.Marshal(s); err != nil {
		return nil, "", fmt.Errorf("encode audit entry: %w", err)
	}
	var out bytes.Buffer
	out.Write(bytes.TrimSuffix(body, []byte{'}'}))
	out.WriteString(`,"carried":`)
	writeLine(&out, k.entry, k.record.Hash)
	out.WriteString("}")
	return out.Bytes(), hashOf(out.Bytes()), nil
}

// writeLine assembles a line, without its newline, by hand, so that the
// entry's bytes reach the file exactly as they were hashed.
func writeLine(out *bytes.Buffer, body []byte, hash string) {
	out.WriteString(lineHash)
	out.WriteString(hash)
	out.WriteString(lineEntry)
	out.Write(body)
	out.WriteString(lineEnd)
}

// What stands around a line's hash and its entry. Every version wrote
// exactly this (ADR 0037, decision 1), so a line that differs was changed.
const (
	lineHash  = `{"hash":"`
	lineEntry = `","entry":`
	lineEnd   = "}"
)

// asWritten says whether raw is the line writeLine makes of its entry and
// its hash. The hash covers the entry alone: a key added or repeated beside
// it would be read by a person and by no check.
func asWritten(raw, body []byte, hash string) bool {
	rest, ok := bytes.CutPrefix(raw, []byte(lineHash+hash+lineEntry))
	return ok && len(rest) == len(body)+len(lineEnd) && bytes.HasPrefix(rest, body) && string(rest[len(body):]) == lineEnd
}

// checkSegmentLine checks that a line of format 2 stands where it may, and
// that no other stands in its place, and sets in v what it says. first says
// that it is the file's first line; due is how many carried lines the
// opening o still announces, open how many announced writes are open.
func checkSegmentLine(v *visited, s *parsed, first bool, due int, o *opening, open int) error {
	carries := s.V == formatSegments && v.Event == EventCarried
	switch {
	case due > 0 && !carries:
		return fmt.Errorf("%d carried records are missing", due)
	case s.V < formatSegments && (segmentLine(v.Event) || s.Carried != nil):
		return fmt.Errorf("event %q is a line of format %d", v.Event, formatSegments)
	case s.V < formatSegments:
		return nil
	case s.Carried != nil && !carries:
		return fmt.Errorf("event %q carries a record", v.Event)
	}
	switch v.Event {
	case EventMoved:
		if !first {
			return errors.New("the line that stands for a removed segment, inside another")
		}
		return nil
	case EventSegmentOpened:
		if !first {
			return errors.New("a segment is opened inside another")
		}
		var opened opening
		if err := json.Unmarshal(v.Arguments, &opened); err != nil {
			return fmt.Errorf("arguments of the segment's first line: %w", err)
		}
		if opened.Carried < 0 {
			return fmt.Errorf("the segment's first line announces %d carried records", opened.Carried)
		}
		v.opening, v.prev = &opened, s.Prev
		return nil
	case EventCarried:
		if due == 0 {
			return errors.New("a carried record the segment's first line does not announce")
		}
		k, err := checkCarried(s.Carried, o)
		if err != nil {
			return err
		}
		v.kept, v.Carried = k, &k.record
		return nil
	case EventSegmentClosed:
		var c closing
		if err := json.Unmarshal(v.Arguments, &c); err != nil {
			return fmt.Errorf("arguments of the closing line: %w", err)
		}
		if c.Next != v.Seq+1 {
			return fmt.Errorf("the closing line names record %d as the next", c.Next)
		}
		if open > 0 {
			return fmt.Errorf("the segment is closed with %d announced writes open", open)
		}
		return nil
	}
	return fmt.Errorf("event %q is none of format %d", v.Event, formatSegments)
}

// checkCarried checks a carried record against its own hash and against
// what the segment's first line says it carries.
func checkCarried(carried *line, o *opening) (kept, error) {
	if carried == nil {
		return kept{}, errors.New("a carried line without its record")
	}
	if hashOf(carried.Entry) != carried.Hash {
		return kept{}, errors.New("the carried record's hash does not match it")
	}
	var s stored
	if err := json.Unmarshal(carried.Entry, &s); err != nil {
		return kept{}, fmt.Errorf("the carried record is not valid: %w", err)
	}
	if s.V > 1 || s.Carried != nil {
		return kept{}, fmt.Errorf("the carried record is of format %d", s.V)
	}
	if _, declared := o.Standing[s.Event]; !declared {
		return kept{}, fmt.Errorf("the carried record's event %q is not declared", s.Event)
	}
	return kept{record: Record{Seq: s.Seq, Time: s.Time, Hash: carried.Hash, Entry: s.Entry}, entry: carried.Entry}, nil
}

// anchorOf is where a log begins that begins with raw: a later segment is
// anchored by its own first line, anything else at record 1.
func anchorOf(raw []byte) (first uint64, prev string) {
	var l line
	var s stored
	if json.Unmarshal(raw, &l) == nil && json.Unmarshal(l.Entry, &s) == nil &&
		s.V >= formatSegments && s.Event == EventSegmentOpened && s.Seq > 1 {
		return s.Seq, s.Prev
	}
	return 1, genesis
}

// ends is what the first and the last line of a segment say, read without
// the lines between them.
type ends struct {
	first, last Record
	size        int64
	// closed says that the last line closes the segment.
	closed bool
}

// readEnds reads the first and the last line of the file at path. Each is
// checked against its own hash, not against the chain.
func readEnds(path string) (ends, error) {
	file, err := os.Open(path) //nolint:gosec // a file of the operator's log
	if err != nil {
		return ends{}, fmt.Errorf("open audit log: %w", err)
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil {
		return ends{}, fmt.Errorf("read audit log: %w", err)
	}
	e := ends{size: info.Size()}
	raw, err := readLine(newReader(file))
	if err != nil {
		return ends{}, fmt.Errorf("%w: first line: %w", ErrBroken, err)
	}
	if e.first, _, err = parseLine(raw); err != nil {
		return ends{}, fmt.Errorf("%w: first line: %w", ErrBroken, err)
	}
	if raw, err = lastLine(file, info.Size()); err != nil {
		return ends{}, fmt.Errorf("%w: last line: %w", ErrBroken, err)
	}
	if e.last, _, err = parseLine(raw); err != nil {
		return ends{}, fmt.Errorf("%w: last line: %w", ErrBroken, err)
	}
	e.closed = e.last.Event == EventSegmentClosed
	return e, nil
}

// lastLine returns the last line of the first size bytes of r, without its
// newline. It reads from the end, no more than the line and a piece.
func lastLine(r io.ReaderAt, size int64) ([]byte, error) {
	const piece = 64 << 10
	var tail []byte
	for at := size; at > 0; {
		n := min(at, piece)
		longer := make([]byte, int(n)+len(tail))
		copy(longer[n:], tail)
		if _, err := r.ReadAt(longer[:n], at-n); err != nil && !errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("read: %w", err)
		}
		at -= n
		tail = longer
		if tail[len(tail)-1] != '\n' {
			return nil, errors.New("last line is incomplete")
		}
		body := tail[:len(tail)-1]
		if i := bytes.LastIndexByte(body, '\n'); i >= 0 {
			return body[i+1:], nil
		}
		if at == 0 {
			return body, nil
		}
		if len(tail) > maxLine {
			return nil, errors.New("line is longer than the limit")
		}
	}
	return nil, errors.New("the file is empty")
}

// nextSegment builds the segment that follows a closed one: its first
// line and the carried ones.
func nextSegment(seq uint64, prev string, at time.Time, kinds map[string]Kind, carry []kept, events []string, unknown []uint64, afterStop bool) (data []byte, last uint64, head string, err error) {
	args, err := json.Marshal(opening{Standing: kinds, Carried: len(carry), Events: events, Unknown: unknown, AfterStop: afterStop})
	if err != nil {
		return nil, 0, "", fmt.Errorf("encode the segment's first line: %w", err)
	}
	body, hash, err := encode(&stored{V: formatSegments, Seq: seq, Prev: prev, Time: at, Entry: Entry{Event: EventSegmentOpened, Arguments: args}})
	if err != nil {
		return nil, 0, "", err
	}
	if len(body) > maxEntry {
		return nil, 0, "", fmt.Errorf("%w: the segment's first line is %d bytes encoded", ErrTooLarge, len(body))
	}
	var out bytes.Buffer
	writeLine(&out, body, hash)
	out.WriteByte('\n')
	for i := range carry {
		k := &carry[i]
		seq++
		if body, hash, err = encodeCarried(&stored{V: formatSegments, Seq: seq, Prev: hash, Time: at, Entry: Entry{Event: EventCarried}}, k); err != nil {
			return nil, 0, "", err
		}
		before := out.Len()
		writeLine(&out, body, hash)
		out.WriteByte('\n')
		if n := out.Len() - before; n > maxLine {
			return nil, 0, "", fmt.Errorf("%w: carried record %d is a line of %d bytes", ErrTooLarge, k.record.Seq, n)
		}
	}
	return out.Bytes(), seq, hash, nil
}

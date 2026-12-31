// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package audit is the audit log: one JSON line per event, each line chained
// to the one before it by a SHA-256 hash.
//
// A line is {"hash":H,"entry":E}. E carries the sequence number, the hash of
// the previous line and the event; H is the SHA-256 of the bytes of E exactly
// as written. Changing, removing, inserting or reordering a line therefore
// breaks the chain at that line.
//
// The chain does not show that lines were cut off its end, and it does not
// stop someone who can write the file from rewriting all of it. Both need an
// anchor outside the file.
//
// A log that has grown goes on in a further file, a segment of the same
// chain (segment.go, ADR 0054).
package audit

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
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
	"sync"
	"time"

	"github.com/SukramJ/ha-airlock/internal/datafile"
)

// genesis is the previous-hash of the first line.
const genesis = "0000000000000000000000000000000000000000000000000000000000000000"

// maxLine bounds one line of the log when reading it back.
const maxLine = 4 << 20

// maxEntry bounds an encoded entry when appending, so that every line the
// log writes is one it can read back: the hash, the keys and the newline
// around the entry stay well below the difference to maxLine.
const maxEntry = maxLine - 1024

// maxIdentity bounds an intent without its arguments: what its outcome and
// the record that closes it as unknown repeat of it. Kept well below
// maxEntry, so that every intent the log writes can be closed, by the
// gate's outcome, whose result the gate bounds, or at start.
const maxIdentity = 1 << 20

// ErrTooLarge reports an entry that would not fit a line of the log, or an
// intent that could not be closed in one.
var ErrTooLarge = errors.New("audit entry is too large")

// ErrBroken is wrapped by every error that reports a log whose chain does
// not hold.
var ErrBroken = errors.New("audit log is broken")

// Format is the version of the line format this server writes and reads
// (ADR 0037). The format only grows: a later version adds optional
// fields, events, decisions and omitted_by keys, and never renames,
// removes or retypes a field, nor changes the envelope, the hash or the
// chain. A line without "v" is format 1; a version is raised only for a
// line an older server could not check, such as a phase its pairing does
// not know, so that the older server says the log is newer instead of
// broken. Format 2 is the lines at a segment's ends and the records it
// carries over (ADR 0054); every other line stays format 1, so that a log
// that was never closed into segments is one an older server still opens.
const Format = formatSegments

// ErrNewer reports a log whose chain holds from its first line to its
// last, and which holds a line of a format above Format: a newer
// ha-airlock wrote it. The chain is the same in every format, so it is
// checked through every line, a newer one included; only the content of
// a newer line, and the pairing from it on, are left to the server that
// wrote it. A change anywhere is therefore still a break, whatever a line
// says its format is: the hash has no key, and a "v" proves nothing.
// Open refuses such a log as it refuses a broken one: appending to it
// would put lines of an older format after a newer one.
var ErrNewer = errors.New("audit log was written by a newer ha-airlock")

// ErrInUse reports a log that another process holds open for appending.
// One process appends to a log: the number and the hash of the last line
// are kept in memory, and a second writer would write the same number
// again. Open refuses at once instead of waiting.
var ErrInUse = errors.New("audit log is in use by another ha-airlock process")

// ErrNotOpen reports an entry that would break the pairing of intents and
// outcomes: an outcome naming no open intent, or a phase the log does not
// know. Append refuses it, so that every line the log writes is one Open
// accepts again.
var ErrNotOpen = errors.New("audit entry does not pair with an open intent")

// ErrFailed reports a Log that takes no more entries because a write or a
// sync to its file failed. The line of that append may have reached the
// file whole, in part or not at all, so the Log no longer knows its own
// number and head: an append after it would write a second line with the
// same number and a stale hash before it, and the chain would break for
// good. The Log therefore refuses every later append until the server
// restarts; Open then reads the file again, and an intent whose line did
// reach it is closed as outcome_unknown, which is what is known of it.
var ErrFailed = errors.New("audit log takes no more entries until the server restarts")

// PhaseIntent marks the record that announces a write before it is made
// (ADR 0012). Its outcome is a later record whose Intent is its sequence
// number.
const PhaseIntent = "intent"

// EventOutcomeUnknown is the outcome of a write whose outcome is not
// known: appended by the gate when a write went to Home Assistant and got
// no answer, and by a server at start for an intent a process before it
// left open (ADR 0016). The write was announced, and what became of it
// was never recorded.
const EventOutcomeUnknown = "outcome_unknown"

// resultUnknown is the result of an outcome_unknown record.
const resultUnknown = "unknown: the server stopped before the outcome was recorded"

// Entry is one event as the caller describes it. Callers redact before they
// append: the log stores what it is given.
type Entry struct {
	// Event names what happened.
	Event string `json:"event"`
	// Client is the identity of the MCP client the event belongs to.
	Client string `json:"client,omitempty"`
	Tool   string `json:"tool,omitempty"`
	// Arguments are the tool's arguments as JSON.
	Arguments json.RawMessage `json:"arguments,omitempty"`
	// Decision is what the gate decided: the effect of the owner's rules,
	// or the check that refused the call before them.
	Decision string `json:"decision,omitempty"`
	// Rules are the ids of the owner's rules that set the effect.
	Rules []string `json:"rules,omitempty"`
	// Approver is the Home Assistant user who approved, if anyone had to.
	Approver string `json:"approver,omitempty"`
	Diff     string `json:"diff,omitempty"`
	Result   string `json:"result,omitempty"`
	// Facts is what the gate read of Home Assistant for the call's
	// sentence beside its arguments, such as the temperature unit the
	// value was stated in (ADR 0011).
	Facts      string `json:"facts,omitempty"`
	DurationMS int64  `json:"duration_ms,omitempty"`
	// Omitted counts the items the owner's rules left out of a list. Which
	// ones is not recorded.
	Omitted int `json:"omitted,omitempty"`
	// OmittedBy counts the same items by why each was left out: the
	// owner's rules, or a floor no rule opens (ADR 0036). Never which.
	OmittedBy map[string]int `json:"omitted_by,omitempty"`
	// Files is what a tool of R4 listed and read of Home Assistant's
	// configuration folder, in the order it happened: never the content
	// (ADR 0020, decision 11).
	Files []FileAccess `json:"files,omitempty"`
	// RulesHash is the hash of the owner's rule set: after a change to it,
	// the set the rule store compares its file with at start; on a tool call
	// or an undo, the set the decision was taken under.
	RulesHash string `json:"rules_hash,omitempty"`
	// Phase is PhaseIntent on the record that announces a write; empty on
	// every other record.
	Phase string `json:"phase,omitempty"`
	// Intent is, on the outcome of a write, the sequence number of the
	// intent it closes; zero on every other record. Sequence numbers start
	// at 1.
	Intent uint64 `json:"intent,omitempty"`
	// Session names the work session the record belongs to (ADR 0057): the
	// one a call ran under, or the one that was opened, ended or reviewed.
	Session string `json:"session,omitempty"`
}

// FileAccess is one listing or one read of Home Assistant's configuration
// folder. A listing holds what it showed and how many entries the floor hid,
// without their names; a read holds the size and the SHA-256 of the bytes
// read, before redaction, and how many values redaction replaced.
type FileAccess struct {
	// Op is "list" or "read".
	Op         string `json:"op"`
	Path       string `json:"path"`
	Shown      int    `json:"shown,omitempty"`
	Hidden     int    `json:"hidden,omitempty"`
	Bytes      int    `json:"bytes,omitempty"`
	SHA256     string `json:"sha256,omitempty"`
	Redactions int    `json:"redactions,omitempty"`
}

// stored is an Entry as it stands in the file.
type stored struct {
	// V is the line's format; zero, and left out, for format 1.
	V    int       `json:"v,omitempty"`
	Seq  uint64    `json:"seq"`
	Prev string    `json:"prev"`
	Time time.Time `json:"time"`
	Entry
	// Carried is, on a line that repeats a record of a segment before, that
	// record's line.
	Carried *line `json:"carried,omitempty"`
}

// line is one line of the file. Entry keeps the exact bytes that were
// hashed, so verification never depends on re-encoding.
type line struct {
	Hash  string          `json:"hash"`
	Entry json.RawMessage `json:"entry"`
}

// Receipt identifies an appended line.
type Receipt struct {
	Seq  uint64
	Hash string
}

// Summary is what Verify found in a log whose chain holds.
type Summary struct {
	// Records is the number of lines.
	Records uint64
	// First and Last are the numbers of the first and the last line, zero
	// for an empty log. First is above 1 only for a later segment, which is
	// anchored by its own first line.
	First, Last uint64
	// Closed says that the last line closes the segment: the log goes on in
	// another, which begins at Last+1.
	Closed bool
	// Moved says that the file is no segment but stands in the first one's
	// place: that was removed, and the log is in SegmentsDir.
	Moved bool
	// Head is the hash of the last line, or the genesis value for an empty
	// log.
	Head string
	// Open are the intents no later record closes, oldest first, without
	// their arguments.
	Open []Record
	// Unknown are the sequence numbers of the intents closed as
	// outcome_unknown, in the order they were closed. A later segment also
	// names those closed in the segments before it.
	Unknown []uint64

	// opening is what a later segment's first line says, nil for the first
	// segment; prev is the hash that line names as the one before it.
	opening *opening
	prev    string
	// head is how many bytes the first line and the carried ones take.
	head int64
}

// Log appends to one audit file. It is safe for concurrent use. It is the
// file's only writer: Open takes an exclusive lock on the file, held until
// Close or the end of the process, because the number and the hash of the
// last line live in memory and are never read back before an append.
type Log struct {
	// path is the first segment's: the name the log is opened by.
	path string
	mu   sync.Mutex
	// keep is held shared by whoever reads closed segments, and alone while
	// they are removed. It is taken before mu, never after.
	keep sync.RWMutex
	// first is the first segment's file. It holds the lock for as long as
	// the Log is open, also when a later segment is the active one.
	first *os.File
	// file is the active segment's.
	file appendFile
	// active is the segment lines are appended to, closed those before it.
	active Segment
	closed []Segment
	// own is how many bytes the active segment holds beside what it carries
	// over; limit is where it is closed.
	own, limit int64
	// standing is the fold of the records still in force, which the next
	// segment carries.
	standing *standing
	// early are the records of standing events that the active segment does
	// not carry, because they were declared after it was opened.
	early map[string][]kept
	// lock takes the exclusive lock on the file Open opened; it reports
	// ErrInUse when another process holds it.
	lock func(*os.File) error
	// failed is set by the first write or sync that fails, and refuses every
	// append after it (ErrFailed).
	failed error
	// logger says once that the Log has failed: the server stays up and
	// refuses every call, and the page is not the only place that says why.
	logger *slog.Logger
	seq    uint64
	head   string
	now    func() time.Time
	// pairs are the intents open at the last line written, kept so that
	// Append refuses a line that would break the pairing.
	pairs pairing
	// left are the intents a process before this one left open, as Open
	// found them; CloseLeftOpen closes them. That process has ended: it
	// held the lock Open took.
	left []Record
	// checked is what the last Check found, nil before one has ended.
	checked *Whole
	// facts are what the closed segments' ends say, by their first record:
	// read once, because a closed segment does not change.
	facts map[uint64]SegmentInfo
	// restore, if set, is handed the file once it is locked and before it
	// is verified (WithRestore).
	restore func(*os.File) error
	// free, if set, is asked before a start ends a removal that was cut
	// short (WithFree).
	free func() error
}

// appendFile is what a Log needs of its file. It is *os.File; tests put a
// file in its place that fails a write or a sync.
type appendFile interface {
	io.Writer
	io.ReaderAt
	Truncate(size int64) error
	Sync() error
	Stat() (os.FileInfo, error)
	Close() error
}

// Option configures a Log at Open.
type Option func(*Log)

// WithLogger has the Log report, once, the write or sync that made it take
// no more entries.
func WithLogger(logger *slog.Logger) Option {
	return func(l *Log) { l.logger = logger }
}

// WithRestore has Open hand the file, locked and read from its start, to
// restore before it verifies it: the data directory's restore from a
// backup's snapshot, which may cut the log back to the snapshot's
// boundary (ADR 0047). It runs under the lock, so no second process
// reads or writes the directory meanwhile; an error refuses the open.
func WithRestore(restore func(file *os.File) error) Option {
	return func(l *Log) { l.restore = restore }
}

// WithFree has Open ask free before it ends a removal of the oldest
// segments that was cut short, as Remove asks its own: an error leaves the
// files to a later start, because a backup may still be copying them. It is
// asked after restore has run.
func WithFree(free func() error) Option {
	return func(l *Log) { l.free = free }
}

// WithStanding names the events whose records stay in force after they are
// written, and which of them: what a start reads from the log. They are
// carried over into every new segment, and Each and Last answer for them
// and for no other event.
func WithStanding(events map[string]Kind) Option {
	return func(l *Log) {
		for event, kind := range events {
			l.standing.kinds[event] = kind
		}
	}
}

// WithSegmentBytes sets how much a segment holds before it is closed; a
// value that is not positive leaves the log's own.
func WithSegmentBytes(n int64) Option {
	return func(l *Log) {
		if n > 0 {
			l.limit = n
		}
	}
}

// Open opens the log at path for appending, creating it if it does not
// exist, takes the exclusive lock on it and verifies it. A log another
// process holds is not opened (ErrInUse), nor is one that cannot be locked:
// a second writer would break the chain. A log whose chain does not hold is
// not opened either: appending to it would bury the break under valid
// lines.
//
// Of a log in segments it verifies the active one, and that it goes on from
// the one before. The closed ones take no more lines, so a break in them
// cannot be buried; Check reads them.
func Open(path string, options ...Option) (*Log, error) {
	l := &Log{
		path: path, lock: lockFile, now: time.Now, limit: segmentBytes,
		standing: newStanding(maps.Clone(ownStanding)),
	}
	for _, option := range options {
		option(l)
	}
	file, err := l.openLocked()
	if err != nil {
		return nil, err
	}
	if l.restore != nil {
		if err := l.restore(file); err != nil {
			_ = file.Close()
			return nil, fmt.Errorf("restore the data directory: %w", err)
		}
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			_ = file.Close()
			return nil, fmt.Errorf("rewind audit log: %w", err)
		}
	}
	l.first = file
	if err := l.load(); err != nil {
		_ = l.closeFiles()
		return nil, err
	}
	return l, nil
}

// load finds the active segment, verifies it and takes its state. A log
// whose last segment is closed goes on in a new one: the server stopped
// between the closing line and the next file.
func (l *Log) load() error {
	later, err := LaterSegments(l.path)
	if err != nil {
		return err
	}
	holds, err := l.settleFirst(len(later) > 0)
	if err != nil {
		return err
	}
	l.active, l.file = Segment{First: 1, Path: l.path}, l.first
	// The file verified is the file written: one descriptor, read from the
	// start, appended at the end.
	reader := l.first
	if len(later) > 0 {
		if holds {
			l.closed = append(l.closed, l.active)
		}
		l.closed = append(l.closed, later[:len(later)-1]...)
		l.active = later[len(later)-1]
		if reader, err = l.openSegment(l.active.Path); err != nil {
			return err
		}
		l.file = reader
	}
	// The list was made before the active segment was locked. With the first
	// file moved away, a process that still writes the log may have closed
	// that segment since and let go of it: it holds the one after. Behind
	// the lock the list stands, as only a process that holds it rotates.
	now, err := LaterSegments(l.path)
	if err != nil {
		return err
	}
	if !slices.Equal(now, later) {
		return fmt.Errorf("%w: %s went on in another segment meanwhile", ErrInUse, l.path)
	}
	// Only behind the locks: another process that still writes the log would
	// lose the segment it is about to put in place.
	if err := datafile.Sweep(filepath.Join(filepath.Dir(l.path), SegmentsDir, "-"), segmentTemp); err != nil {
		return fmt.Errorf("sweep the audit log's segments: %w", err)
	}
	summary, err := walk(reader, func(v visited) error {
		if v.opening != nil {
			l.standing.open(v.opening, false)
		}
		l.standing.take(v)
		return nil
	})
	if err != nil {
		return l.inSegment(err)
	}
	if err := l.anchored(&summary); err != nil {
		return l.inSegment(err)
	}
	if err := l.foldEarlier(); err != nil {
		return err
	}
	l.pairs = pairing{open: make(map[uint64]Record, len(summary.Open)), unknown: slices.Clone(summary.Unknown)}
	for i := range summary.Open {
		l.pairs.open[summary.Open[i].Seq] = summary.Open[i]
	}
	l.seq, l.head, l.left = summary.Last, summary.Head, slices.Clone(summary.Open)
	size, err := l.file.Stat()
	if err != nil {
		return fmt.Errorf("read audit log: %w", err)
	}
	l.own = size.Size() - summary.head
	if !summary.Closed {
		return l.endRemoval(false)
	}
	if l.logger != nil {
		l.logger.Warn("the audit log's last segment is closed and none follows: the server stopped in between, or the one that followed was taken away; the log goes on in a new one",
			slog.Uint64("last_seq", l.seq))
	}
	if err := l.openNext(l.now().UTC(), true); err != nil {
		return err
	}
	return l.endRemoval(false)
}

// inSegment names the active segment in an error of a later one.
func (l *Log) inSegment(err error) error {
	if l.active.Path == l.path {
		return err
	}
	return fmt.Errorf("segment %s: %w", filepath.Base(l.active.Path), err)
}

// openSegment opens a later segment for appending, and locks it: the lock
// on the first segment's file is of no use against a process that finds
// another file under that name. It is there: only a rotation creates one,
// whole.
func (l *Log) openSegment(path string) (*os.File, error) {
	file, err := os.OpenFile(path, os.O_APPEND|os.O_RDWR, 0o600) //nolint:gosec // a file of the operator's log
	if err != nil {
		return nil, fmt.Errorf("open the audit log's segment: %w", err)
	}
	if err := l.lock(file); err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("lock the audit log's segment %s: %w", path, err)
	}
	return file, nil
}

// anchored checks that the active segment is the one its name says, and
// that it goes on from the segment before where that one names it as the
// next. A segment before that cannot be read, or that names another, is
// Check's finding: no line is appended to it. A first segment that reads
// well and is not closed is refused: a rotation closes it before there is
// a later one, so it is the file of another log, which a release that
// knows one file only began, and what is in force stands there.
func (l *Log) anchored(summary *Summary) error {
	if summary.Records == 0 && l.active.First == 1 {
		return nil
	}
	if summary.First != l.active.First {
		return fmt.Errorf("%w: it begins at record %d, not at %d", ErrBroken, summary.First, l.active.First)
	}
	if len(l.closed) == 0 {
		return nil
	}
	if l.closed[0].Path == l.path {
		if first, err := readEnds(l.path); err == nil && !first.closed {
			return fmt.Errorf("%w: %s goes on by itself at record %d and is not the start of this segment: two logs lie side by side; move the older one aside, which is the folder %s if an earlier version ran since",
				ErrBroken, filepath.Base(l.path), first.last.Seq, SegmentsDir)
		}
	}
	before, err := readEnds(l.closed[len(l.closed)-1].Path)
	if err != nil {
		return nil //nolint:nilerr // see above
	}
	if before.closed && before.last.Seq+1 == summary.First && before.last.Hash != summary.prev {
		return fmt.Errorf("%w: it does not go on from the segment before it", ErrBroken)
	}
	return nil
}

// foldEarlier reads, from the closed segments, the standing events the
// active one was opened without: a later version may declare one more. One
// that no segment before holds, by the active one's first line, is known
// without them. It
// fails where a segment that may hold such a record is gone: what the
// event stands for is then not known, and the start would guess it.
func (l *Log) foldEarlier() error {
	events := l.standing.unsure()
	if len(events) == 0 {
		return nil
	}
	kinds := map[string]Kind{}
	for _, event := range events {
		kinds[event] = l.standing.kinds[event]
	}
	s := newStanding(kinds)
	next, head := uint64(1), genesis
	for _, seg := range l.closed {
		summary, err := walkSegment(seg, func(v visited) error {
			if v.opening != nil {
				s.open(v.opening, seg.First == next)
			}
			s.take(v)
			return nil
		})
		if err == nil && seg.First == next && summary.prev != head {
			err = fmt.Errorf("%w: it does not go on from the segment before it", ErrBroken)
		}
		if err != nil {
			return fmt.Errorf("read %s from the segments before: %s: %w", strings.Join(events, ", "), filepath.Base(seg.Path), err)
		}
		next, head = summary.Last+1, summary.Head
	}
	if next != l.active.First {
		s.forget()
	}
	if missing := s.unsure(); len(missing) > 0 {
		return fmt.Errorf("%w: what the audit log holds of %s is not known: a segment before the active one is gone, and the active one does not carry it",
			ErrBroken, strings.Join(missing, ", "))
	}
	l.early = map[string][]kept{}
	for _, event := range events {
		early := slices.Clone(s.held[event])
		l.early[event] = early
		held := slices.Clone(early)
		for i := range l.standing.held[event] {
			k := &l.standing.held[event][i]
			if len(early) == 0 || k.record.Seq > early[len(early)-1].record.Seq {
				held = append(held, *k)
			}
		}
		l.standing.held[event], l.standing.whole[event] = held, true
	}
	return nil
}

// openLocked is the only place that opens the log for appending, and it
// returns the file only with the lock held. Closing the file releases the
// lock.
func (l *Log) openLocked() (*os.File, error) {
	file, err := os.OpenFile(l.path, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0o600) //nolint:gosec // the path is the operator's configuration, not client input
	if err != nil {
		return nil, fmt.Errorf("open audit log: %w", err)
	}
	if err := l.lock(file); err != nil {
		_ = file.Close()
		if errors.Is(err, ErrInUse) {
			return nil, fmt.Errorf("%w: %s", ErrInUse, l.path)
		}
		return nil, fmt.Errorf("lock audit log: %w", err)
	}
	// The process that held the log may have put another file in this one's
	// place since it was opened (putMoved): the lock is then on a file that
	// is the log's no more.
	held, err := file.Stat()
	if err == nil {
		var named os.FileInfo
		if named, err = os.Stat(l.path); err == nil && !os.SameFile(held, named) {
			err = fmt.Errorf("%w: %s", ErrInUse, l.path)
		}
	}
	if err != nil {
		_ = file.Close()
		return nil, err
	}
	return file, nil
}

// CloseLeftOpen appends, for every intent that was open when the log was
// opened, an outcome_unknown record naming it, and returns their sequence
// numbers. It closes only what a process before this one left, and that
// process has ended: it held the lock Open took. An intent appended through
// this Log is never among them. A second call appends nothing.
//
// It is meant to run once, at start, before anything else appends: an
// outcome appended meanwhile for one of these intents makes the closing
// fail. A failure ends the start; the intents it did not close stay open
// in the file, and the next start closes them.
func (l *Log) CloseLeftOpen(ctx context.Context) ([]uint64, error) {
	l.mu.Lock()
	left := l.left
	l.left = nil
	l.mu.Unlock()
	closed := make([]uint64, 0, len(left))
	for i := range left {
		r := &left[i]
		if _, err := l.Append(ctx, Entry{
			Event:     EventOutcomeUnknown,
			Intent:    r.Seq,
			Client:    r.Client,
			Tool:      r.Tool,
			Decision:  r.Decision,
			Rules:     r.Rules,
			RulesHash: r.RulesHash,
			Approver:  r.Approver,
			Session:   r.Session,
			Result:    resultUnknown,
		}); err != nil {
			return closed, fmt.Errorf("close intent %d: %w", r.Seq, err)
		}
		closed = append(closed, r.Seq)
	}
	return closed, nil
}

// ClosedUnknown returns the intents the log holds closed as
// outcome_unknown, in the order they were closed: those Open found,
// those CloseLeftOpen closed and those appended since.
func (l *Log) ClosedUnknown() []uint64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.pairs.unknown)
}

// Append writes one entry and returns once it is on stable storage.
func (l *Log) Append(ctx context.Context, entry Entry) (Receipt, error) {
	if err := ctx.Err(); err != nil {
		return Receipt{}, fmt.Errorf("append audit entry: %w", err)
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.failed != nil {
		return Receipt{}, l.failed
	}
	if reserved(entry.Event) {
		return Receipt{}, fmt.Errorf("%w: %s", ErrReserved, entry.Event)
	}
	return l.append(ctx, entry)
}

// append is Append with l.mu held, for the Log's own events too.
func (l *Log) append(ctx context.Context, entry Entry) (Receipt, error) {
	if err := l.pairs.check(l.seq+1, &entry); err != nil {
		return Receipt{}, fmt.Errorf("%w: %w", ErrNotOpen, err)
	}
	if entry.Phase == PhaseIntent {
		identity := entry
		identity.Arguments = nil
		body, err := json.Marshal(identity)
		if err != nil {
			return Receipt{}, fmt.Errorf("encode audit entry: %w", err)
		}
		if len(body) > maxIdentity {
			return Receipt{}, fmt.Errorf("%w: an intent of %d bytes without its arguments could not be closed", ErrTooLarge, len(body))
		}
	}
	at := l.now().UTC()
	// An announced write and its outcome stand in one segment: a segment is
	// closed only while none is open, so it can grow past its limit.
	if l.own >= l.limit && len(l.pairs.open) == 0 {
		if err := l.rotate(ctx, at); err != nil {
			return Receipt{}, err
		}
	}
	return l.write(ctx, &stored{Time: at, Entry: entry})
}

// write appends one line, whose number and previous hash it sets, and
// returns once it is on stable storage. The caller holds l.mu.
func (l *Log) write(ctx context.Context, s *stored) (Receipt, error) {
	s.Seq, s.Prev = l.seq+1, l.head
	body, hash, err := encode(s)
	if err != nil {
		return Receipt{}, err
	}
	if len(body) > maxEntry {
		return Receipt{}, fmt.Errorf("%w: %d bytes encoded", ErrTooLarge, len(body))
	}
	var out bytes.Buffer
	writeLine(&out, body, hash)
	out.WriteByte('\n')
	info, err := l.file.Stat()
	if err != nil {
		return Receipt{}, l.fail(ctx, fmt.Errorf("%w: write audit line: %w", ErrFailed, err))
	}
	if n, err := l.file.Write(out.Bytes()); err != nil {
		err = fmt.Errorf("%w: write audit line: %w", ErrFailed, err)
		if left := l.takeBack(info.Size(), out.Bytes()[:n]); left != nil {
			err = fmt.Errorf("%w; what was written of it stays in the file, and no start accepts it: %w", err, left)
		}
		return Receipt{}, l.fail(ctx, err)
	}
	if err := l.file.Sync(); err != nil {
		return Receipt{}, l.fail(ctx, fmt.Errorf("%w: sync audit log: %w", ErrFailed, err))
	}
	l.seq++
	l.head = hash
	l.own += int64(out.Len())
	r := Record{Seq: l.seq, Time: s.Time, Hash: hash, Entry: s.Entry}
	l.pairs.take(r)
	l.standing.take(visited{Record: r, kept: kept{record: r, entry: body}})
	return Receipt{Seq: l.seq, Hash: hash}, nil
}

// takeBack removes what a failed write left of its line, torn, from the end
// of the file, which was size long before it. No receipt was given for the
// line, and only the process that wrote it knows that these bytes are its
// own: a start, which cannot, refuses a torn line and cuts nothing (ADR
// 0046, decision 4). Where the file does not end in exactly these bytes
// nothing is cut. The caller holds l.mu.
func (l *Log) takeBack(size int64, torn []byte) error {
	info, err := l.file.Stat()
	if err != nil {
		return err
	}
	if info.Size() != size+int64(len(torn)) {
		return errors.New("the file does not end in it")
	}
	if len(torn) == 0 {
		return nil
	}
	end := make([]byte, len(torn))
	if _, err := l.file.ReadAt(end, size); err != nil {
		return err
	}
	if !bytes.Equal(end, torn) {
		return errors.New("the file does not end in it")
	}
	if err := l.file.Truncate(size); err != nil {
		return err
	}
	return l.file.Sync()
}

// rotate closes the active segment and goes on in the next. The caller
// holds l.mu, and no announced write is open. A failure at either step
// leaves the Log without a segment to append to, so it takes no more
// entries (ErrFailed); the next start ends what was begun.
func (l *Log) rotate(ctx context.Context, at time.Time) error {
	args, err := json.Marshal(closing{Next: l.seq + 2})
	if err != nil {
		return fmt.Errorf("encode the segment's last line: %w", err)
	}
	if _, err := l.write(ctx, &stored{V: formatSegments, Time: at, Entry: Entry{Event: EventSegmentClosed, Arguments: args}}); err != nil {
		return err
	}
	if err := l.openNext(at, false); err != nil {
		return l.fail(ctx, fmt.Errorf("%w: %w", ErrFailed, err))
	}
	return nil
}

// openNext makes the segment that follows the closed active one and
// appends to it from now on. The file appears whole, with every record it
// carries over, or not at all.
func (l *Log) openNext(at time.Time, afterStop bool) error {
	data, last, head, err := nextSegment(l.seq+1, l.head, at, l.standing.kinds, l.standing.carry(l.standing.kinds), l.standing.events(), l.pairs.unknown, afterStop)
	if err != nil {
		return err
	}
	dir := filepath.Join(filepath.Dir(l.path), SegmentsDir)
	if err := os.Mkdir(dir, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
		return fmt.Errorf("make the segments' directory: %w", err)
	}
	// Also where it was there: the run that made it may have ended before
	// this.
	if err := datafile.SyncDir(filepath.Dir(l.path)); err != nil {
		return fmt.Errorf("sync the audit log's directory: %w", err)
	}
	next := Segment{First: l.seq + 1, Path: filepath.Join(dir, segmentName(l.seq+1))}
	// The rename replaces what has the name. Nothing of this log can have it:
	// what is there is another's, and stays.
	if _, err := os.Lstat(next.Path); err == nil {
		return fmt.Errorf("write the next segment: %s: %w", next.Path, os.ErrExist)
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("look for the next segment: %w", err)
	}
	file, err := l.placeSegment(next.Path, data)
	if err != nil {
		return fmt.Errorf("write the next segment: %w", err)
	}
	if l.active.Path != l.path {
		_ = l.file.Close()
	}
	l.closed = append(slices.Clone(l.closed), l.active)
	l.active, l.file, l.own, l.early = next, file, 0, nil
	l.seq, l.head = last, head
	return nil
}

// placeSegment puts a segment with data at path, whole or not at all, and
// returns it open for appending. It is locked before it has the name, so no
// process that lists the segments finds one it could lock.
func (l *Log) placeSegment(path string, data []byte) (*os.File, error) {
	dir := filepath.Dir(path)
	temp, err := os.CreateTemp(dir, segmentTemp)
	if err != nil {
		return nil, err
	}
	_ = temp.Close()
	file, err := os.OpenFile(temp.Name(), os.O_APPEND|os.O_RDWR, 0o600)
	if err != nil {
		_ = os.Remove(temp.Name())
		return nil, err
	}
	if err := l.takePlace(file, path, data); err != nil {
		_ = file.Close()
		_ = os.Remove(temp.Name())
		return nil, err
	}
	if err := datafile.SyncDir(dir); err != nil {
		_ = file.Close()
		return nil, err
	}
	return file, nil
}

// fail sets the Log to take no more entries and reports it. The caller
// holds l.mu.
func (l *Log) fail(ctx context.Context, err error) error {
	l.failed = err
	if l.logger != nil {
		l.logger.ErrorContext(ctx, "audit log takes no more entries; every call is refused until the server restarts",
			slog.Uint64("last_seq", l.seq), slog.Any("error", err))
	}
	return err
}

// Close closes the files, which releases the lock Open took.
func (l *Log) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.closeFiles(); err != nil {
		return fmt.Errorf("close audit log: %w", err)
	}
	return nil
}

// closeFiles closes the active segment and then the first one, whose lock
// is the log's.
func (l *Log) closeFiles() error {
	var err error
	if l.active.Path != l.path && l.file != nil {
		err = l.file.Close()
	}
	return errors.Join(err, l.first.Close())
}

// LastSeq is the number of the last line written.
func (l *Log) LastSeq() uint64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.seq
}

// VerifyFile verifies the file at path: a log that is one file, or one
// segment of a log.
func VerifyFile(path string) (Summary, error) {
	file, err := os.Open(path) //nolint:gosec // the path is the operator's configuration, not client input
	if err != nil {
		return Summary{}, fmt.Errorf("open audit log: %w", err)
	}
	defer func() { _ = file.Close() }()
	return Verify(file)
}

// Verify reads a log, or one segment of it, and checks every line against
// the chain. It returns the first break it finds, wrapped around ErrBroken.
// A later segment is anchored by its own first line: that it goes on from
// the one before is for VerifyLog to say.
func Verify(r io.Reader) (Summary, error) {
	return walk(r, func(visited) error { return nil })
}

// walkSegment is walk over a segment's file.
func walkSegment(seg Segment, visit func(visited) error) (Summary, error) {
	file, err := os.Open(seg.Path)
	if err != nil {
		return Summary{}, fmt.Errorf("open audit log: %w", err)
	}
	defer func() { _ = file.Close() }()
	return walk(file, visit)
}

// walk reads a log, checks every line against the chain and hands each line
// that holds to visit. It stops at the first break, wrapped around
// ErrBroken, or at the first error visit returns.
//
// Beside the chain, walk pairs intents with their outcomes (ADR 0012): an
// intent left open is a finding, returned in the summary, never a break; an
// outcome naming a record that is not an open intent is a break. A record
// with neither a phase nor an intent, as every record written before the
// pairing was, passes.
func walk(r io.Reader, visit func(visited) error) (Summary, error) {
	summary := Summary{Head: genesis}
	pairs := pairing{open: map[uint64]Record{}}
	reader := newReader(r)
	next, due := uint64(1), 0
	var newer error
	for {
		raw, err := readLine(reader)
		if errors.Is(err, io.EOF) {
			if newer != nil {
				return summary, newer
			}
			if due > 0 {
				return summary, fmt.Errorf("%w: line %d: %d carried records are missing", ErrBroken, next, due)
			}
			summary.Open, summary.Unknown = pairs.opened(), pairs.unknown
			return summary, nil
		}
		first := summary.Records == 0
		if first && err == nil {
			next, summary.Head = anchorOf(raw)
			summary.First, summary.prev = next, summary.Head
		}
		broken := func(err error) (Summary, error) {
			return summary, fmt.Errorf("%w: line %d: %w", ErrBroken, next, err)
		}
		if err != nil {
			return broken(err)
		}
		if summary.Closed || summary.Moved {
			return broken(errors.New("a line after the one that closes the segment"))
		}
		record, s, err := checkLine(raw, next, summary.Head)
		if err != nil {
			return broken(err)
		}
		if s.V > Format && newer == nil {
			newer = fmt.Errorf("line %d: %w: format %d, this server reads up to %d", next, ErrNewer, s.V, Format)
		}
		if newer != nil {
			// From a newer line on, an outcome may close an intent this
			// server cannot read: the pairing is the newer server's.
			summary.Records, summary.Last, summary.Head = summary.Records+1, next, record.Hash
			next++
			continue
		}
		v := visited{Record: record, kept: kept{record: record, entry: s.body}}
		if err := checkSegmentLine(&v, s, first, due, summary.opening, len(pairs.open)); err != nil {
			return broken(err)
		}
		switch {
		case v.opening != nil:
			summary.opening, due, pairs.unknown = v.opening, v.opening.Carried, slices.Clone(v.opening.Unknown)
		case v.Carried != nil:
			due--
		}
		summary.Closed = s.V == formatSegments && record.Event == EventSegmentClosed
		summary.Moved = s.V == formatSegments && record.Event == EventMoved
		if err := pairs.check(next, &record.Entry); err != nil {
			return broken(err)
		}
		pairs.take(record)
		if v.opening != nil || v.Carried != nil {
			summary.head += int64(len(raw)) + 1
		}
		summary.Records, summary.Last, summary.Head = summary.Records+1, next, record.Hash
		next++
		if err := visit(v); err != nil {
			return summary, err
		}
	}
}

// pairing is the set of intents no later record has closed. It holds only
// those, never the closed ones, so it stays as small as the writes in
// flight; an outcome naming an intent closed before is therefore told the
// same as one naming a record that was never an intent.
type pairing struct {
	open map[uint64]Record
	// unknown are the last maxUnknown intents closed as outcome_unknown, in
	// log order.
	unknown []uint64
}

// maxUnknown bounds the writes of unknown outcome the log remembers over
// its segments: each segment's first line names them, and a line has a
// limit.
const maxUnknown = 10_000

// check reports whether the entry, as the record numbered seq, keeps the
// pairing. It changes nothing.
func (p *pairing) check(seq uint64, e *Entry) error {
	switch {
	case e.Phase != "" && e.Phase != PhaseIntent:
		return fmt.Errorf("phase %q is not known", e.Phase)
	case e.Phase != "" && e.Intent != 0:
		return fmt.Errorf("an intent names record %d as its own intent", e.Intent)
	case e.Event == EventOutcomeUnknown && e.Intent == 0:
		return errors.New("an outcome_unknown names no intent")
	case e.Intent == 0:
		return nil
	case e.Intent >= seq:
		return fmt.Errorf("outcome names record %d, a later record", e.Intent)
	}
	if _, ok := p.open[e.Intent]; !ok {
		return fmt.Errorf("outcome names record %d, which is not an open intent", e.Intent)
	}
	return nil
}

// take adds a record that check accepted: an intent opens, an outcome
// closes the intent it names.
func (p *pairing) take(r Record) {
	switch {
	case r.Phase == PhaseIntent:
		r.Arguments = nil
		p.open[r.Seq] = r
	case r.Intent != 0:
		delete(p.open, r.Intent)
		if r.Event == EventOutcomeUnknown {
			p.unknown = append(p.unknown, r.Intent)
			p.unknown = p.unknown[max(0, len(p.unknown)-maxUnknown):]
		}
	}
}

// opened returns the open intents, oldest first.
func (p *pairing) opened() []Record {
	open := make([]Record, 0, len(p.open))
	for seq := range p.open {
		open = append(open, p.open[seq])
	}
	slices.SortFunc(open, func(a, b Record) int { return cmp.Compare(a.Seq, b.Seq) })
	return open
}

// Record is one line of the log as it was written.
type Record struct {
	Seq  uint64
	Time time.Time
	Hash string
	Entry
	// Carried is, on a line that repeats a record of a segment before, that
	// record, with its own number, time and hash.
	Carried *Record
}

// Page is a part of the log read back.
type Page struct {
	// Records are the newest first.
	Records []Record
	// First and Last are the numbers of the oldest and the newest record of
	// the segments that were read. Total and Facets speak of these records:
	// a log in segments is read from its end, and as far back as the page
	// needs (ADR 0054, decision 10).
	First, Last uint64
	// Verified is how many of these records the chain holds for.
	Verified uint64
	// Total is the number of these records the filter selects, whatever
	// page was asked for.
	Total int
	// More reports whether older records are selected too, or may be: a
	// segment that was not read can hold some.
	More bool
	// Next is where the next page begins, the before of its Read; zero
	// without one. It is not always the page's oldest record: a page that
	// ends without a match in the segments read goes on before them.
	Next uint64
	// Facets counts, for each facet, the records read by their
	// value: those the filter selects when the facet's own selection is
	// left out, so a facet shows what choosing another of its values would
	// find. A record with no value for a facet is not counted under it.
	Facets map[Facet]map[string]int
	// Open are the intents of the whole log no later record closes, and
	// Unknown those closed as outcome_unknown, whatever the filter. On a
	// running server an open intent may be a write still in flight.
	Open    []Record
	Unknown []uint64
	// Pairs names, for a record of Records that is half of a write, the
	// other half (ADR 0012), keyed by the record's Seq: an outcome's intent,
	// with the arguments only the intent holds, and an intent's outcome. An
	// open intent, and every record without a phase or an intent, has none.
	// A counterpart is named whether or not the filter or the page holds it,
	// so a pair split by a page or a filter still says where its other half
	// is.
	Pairs map[uint64]Counterpart
}

// Counterpart is the other half of a write: the intent of an outcome, or the
// outcome of an intent.
type Counterpart struct {
	Seq   uint64
	Time  time.Time
	Event string
	// Arguments are the intent's, set only when the counterpart is an
	// intent: the outcome does not repeat them.
	Arguments json.RawMessage
}

// maxPage bounds the number of records one Read returns.
const maxPage = 500

// Facet names a field of an entry by which records are selected and
// counted.
type Facet string

// The facets of the log.
const (
	FacetDecision Facet = "decision"
	FacetClient   Facet = "client"
	FacetTool     Facet = "tool"
	FacetEvent    Facet = "event"
	FacetRule     Facet = "rule"
)

// Facets are every facet of the log, in the order they are shown.
var Facets = []Facet{FacetDecision, FacetClient, FacetTool, FacetEvent, FacetRule}

// values returns what the entry records for the facet: one value, or for
// rules every rule that set the effect.
func (e *Entry) values(f Facet) []string {
	var one string
	switch f {
	case FacetDecision:
		one = e.Decision
	case FacetClient:
		one = e.Client
	case FacetTool:
		one = e.Tool
	case FacetEvent:
		one = e.Event
	case FacetRule:
		return e.Rules
	}
	if one == "" {
		return nil
	}
	return []string{one}
}

// Filter selects records by what the gate recorded. Within a facet a record
// is selected when it carries any of the values; across facets, when every
// facet selects it. A facet with no values selects every record.
type Filter struct {
	Decision []string
	Client   []string
	Tool     []string
	Event    []string
	Rule     []string
	// Session selects the records that name the work session; empty selects
	// every record. It is no facet: nothing counts by it.
	Session string
	// HideAnnouncements leaves out the records that announce a write, so
	// each write is selected once, by its outcome. The outcome is then read
	// as the whole write (Read): with the arguments it was announced with,
	// and, where its outcome is not known, with the event it was announced
	// under. An intent no outcome closes yet is left out too: its write is
	// not done.
	HideAnnouncements bool
	// Query selects records whose text holds it, letter case aside: the
	// event, client, tool, decision, rules, approver, result and the
	// arguments as they were recorded (redacted before they were written).
	// Empty selects every record.
	Query string
}

// selection returns the filter's values for the facet.
func (f *Filter) selection(facet Facet) []string {
	switch facet {
	case FacetDecision:
		return f.Decision
	case FacetClient:
		return f.Client
	case FacetTool:
		return f.Tool
	case FacetEvent:
		return f.Event
	case FacetRule:
		return f.Rule
	}
	return nil
}

// selects reports whether the facet's selection takes the entry.
func (f *Filter) selects(facet Facet, e *Entry) bool {
	want := f.selection(facet)
	if len(want) == 0 {
		return true
	}
	for _, v := range e.values(facet) {
		for _, w := range want {
			if v == w {
				return true
			}
		}
	}
	return false
}

// holds reports whether the entry's text holds the query, which is folded
// to lower case already.
func holds(e *Entry, query string) bool {
	if query == "" {
		return true
	}
	for _, field := range []string{e.Event, e.Client, e.Tool, e.Decision, e.Approver, e.Session, e.Result, string(e.Arguments)} {
		if strings.Contains(strings.ToLower(field), query) {
			return true
		}
	}
	for _, rule := range e.Rules {
		if strings.Contains(strings.ToLower(rule), query) {
			return true
		}
	}
	for _, f := range e.Files {
		if strings.Contains(strings.ToLower(f.Path), query) || strings.Contains(f.SHA256, query) {
			return true
		}
	}
	return false
}

// Matches reports whether the record's entry is one the filter selects.
func (f Filter) Matches(e *Entry) bool {
	if f.hides(e) || !holds(e, strings.ToLower(f.Query)) {
		return false
	}
	for _, facet := range Facets {
		if !f.selects(facet, e) {
			return false
		}
	}
	return true
}

// asWrite is an outcome read as the whole write it closes, for a filter that
// hides the announcements: the outcome does not repeat the arguments, so it
// takes its intent's, and a record saying the outcome is not known takes the
// event the write was announced under. The record itself is not changed.
func asWrite(outcome Entry, intent Counterpart) *Entry {
	if len(outcome.Arguments) == 0 {
		outcome.Arguments = intent.Arguments
	}
	if outcome.Event == EventOutcomeUnknown {
		outcome.Event = intent.Event
	}
	return &outcome
}

// hides reports whether the filter leaves the entry out whatever else it
// selects: an announcement, when announcements are hidden, and a record of
// another work session than the one asked for.
func (f *Filter) hides(e *Entry) bool {
	return f.HideAnnouncements && e.Phase == PhaseIntent || f.Session != "" && e.Session != f.Session
}

// count adds the entry to the facets and reports whether the filter selects
// it. A facet counts the entry when every other part of the filter selects
// it.
func (f *Filter) count(e *Entry, query string, facets map[Facet]map[string]int) bool {
	if f.hides(e) || !holds(e, query) {
		return false
	}
	missed, miss := 0, Facet("")
	for _, facet := range Facets {
		if !f.selects(facet, e) {
			missed++
			miss = facet
			if missed > 1 {
				return false
			}
		}
	}
	for _, facet := range Facets {
		if missed == 1 && facet != miss {
			continue
		}
		for _, v := range e.values(facet) {
			facets[facet][v]++
		}
	}
	return missed == 0
}

// instant is the active segment as this Log has written it. That is the
// anchor of every read: reading stops there, so a line being written right
// now is never seen half, and a segment closed meanwhile is read up to
// where it stood.
type instant struct {
	active Segment
	size   int64
	seq    uint64
	head   string
	failed error
	early  map[string][]kept
	// closed are the segments before the active one; open and unknown the
	// writes without a known outcome, over the whole log.
	closed  []Segment
	open    []Record
	unknown []uint64
}

func (l *Log) instant() (instant, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	info, err := l.file.Stat()
	if err != nil {
		return instant{}, fmt.Errorf("read audit log: %w", err)
	}
	return instant{
		active: l.active, size: info.Size(), seq: l.seq, head: l.head, failed: l.failed, early: l.early,
		closed: l.closed, open: l.pairs.opened(), unknown: slices.Clone(l.pairs.unknown),
	}, nil
}

// walk verifies the active segment up to the instant, compares its end
// with the last line written and hands every line to visit.
func (at *instant) walk(ctx context.Context, visit func(visited) error) (Summary, error) {
	file, err := os.Open(at.active.Path)
	if err != nil {
		return Summary{}, fmt.Errorf("read audit log: %w", err)
	}
	defer func() { _ = file.Close() }()
	summary, err := walk(io.LimitReader(file, at.size), func(v visited) error {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("read audit log: %w", err)
		}
		return visit(v)
	})
	switch {
	case at.failed != nil:
		// The file may hold the line of the failed append, whole or torn,
		// which this Log never counted; the failure, not that line, is the
		// finding.
		return summary, fmt.Errorf("%w: %w", ErrBroken, at.failed)
	case errors.Is(err, ErrNewer):
		// This Log opened the file without such a line and is its one
		// writer: a newer line in it was put there behind its back.
		return summary, fmt.Errorf("%w: a line this server did not write: %w", ErrBroken, err)
	case err != nil:
		return summary, err
	case summary.Last != at.seq || summary.Head != at.head:
		return summary, fmt.Errorf("%w: the file ends at line %d, this server wrote %d and its last line is not the file's", ErrBroken, summary.Last, at.seq)
	}
	return summary, nil
}

// Last returns the newest record of the event, and false if the log holds
// none. It reads as Each does.
func (l *Log) Last(ctx context.Context, event string) (Record, bool, error) {
	var last Record
	found := false
	if err := l.Each(ctx, event, func(r Record) { last, found = r, true }); err != nil {
		return Record{}, false, err
	}
	return last, found, nil
}

// Each hands every record of a standing event to visit, oldest first, the
// records carried over from the segments before as they were written there.
// Of an event declared KeepLast only the newest is sure to be among them.
// An event that was not declared is refused (ErrNotStanding).
//
// Like Read, it verifies the active segment up to the last line this Log
// wrote, and reports a file changed behind it with an error wrapped around
// ErrBroken; what visit was given before an error is not to be used.
func (l *Log) Each(ctx context.Context, event string, visit func(Record)) error {
	if _, declared := l.standing.kinds[event]; !declared {
		return fmt.Errorf("read audit log: %w: %s", ErrNotStanding, event)
	}
	at, err := l.instant()
	if err != nil {
		return err
	}
	early := at.early[event]
	for i := range early {
		visit(early[i].record)
	}
	_, err = at.walk(ctx, func(v visited) error {
		if r := v.kept.record; r.Event == event && (len(early) == 0 || r.Seq > early[len(early)-1].record.Seq) {
			visit(r)
		}
		return nil
	})
	return err
}

func newReader(r io.Reader) *bufio.Reader { return bufio.NewReader(r) }

// readLine returns the next line without its newline. A last line that does
// not end in a newline was not written completely and is an error.
func readLine(reader *bufio.Reader) ([]byte, error) {
	var raw []byte
	for {
		part, err := reader.ReadSlice('\n')
		raw = append(raw, part...)
		if len(raw) > maxLine {
			return nil, errors.New("line is longer than the limit")
		}
		switch {
		case err == nil:
			return bytes.TrimSuffix(raw, []byte{'\n'}), nil
		case errors.Is(err, bufio.ErrBufferFull):
			continue
		case errors.Is(err, io.EOF) && len(raw) == 0:
			return nil, io.EOF
		case errors.Is(err, io.EOF):
			return nil, errors.New("last line is incomplete")
		default:
			return nil, fmt.Errorf("read: %w", err)
		}
	}
}

// parsed is a line's entry as it was stored, with its format set and the
// bytes its hash is of.
type parsed struct {
	stored
	body json.RawMessage
}

// parseLine reads one line and checks it against its own hash.
func parseLine(raw []byte) (Record, *parsed, error) {
	var l line
	if err := json.Unmarshal(raw, &l); err != nil {
		return Record{}, nil, fmt.Errorf("not a JSON line: %w", err)
	}
	if hashOf(l.Entry) != l.Hash {
		return Record{}, nil, errors.New("hash does not match the entry")
	}
	if !asWritten(raw, l.Entry, l.Hash) {
		return Record{}, nil, errors.New("the line holds more than its hash and its entry, or not in the form the log writes")
	}
	s := parsed{body: l.Entry}
	if err := json.Unmarshal(l.Entry, &s.stored); err != nil {
		return Record{}, nil, fmt.Errorf("entry is not valid: %w", err)
	}
	return Record{Seq: s.Seq, Time: s.Time, Hash: l.Hash, Entry: s.Entry}, &s, nil
}

// checkLine verifies one line against its position and the hash before it.
// It checks what every format holds alike, the envelope, the hash, seq and
// prev; whether this server can read the rest is the caller's to decide by
// the format, which is set to 1 where the line names none.
func checkLine(raw []byte, number uint64, prev string) (Record, *parsed, error) {
	r, s, err := parseLine(raw)
	if err != nil {
		return Record{}, nil, err
	}
	if s.Seq != number {
		return Record{}, nil, fmt.Errorf("sequence number is %d", s.Seq)
	}
	if s.Prev != prev {
		return Record{}, nil, errors.New("previous hash does not match the line before")
	}
	if s.V < 0 {
		return Record{}, nil, fmt.Errorf("format %d is not a version", s.V)
	}
	s.V = max(s.V, 1)
	return r, s, nil
}

func hashOf(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

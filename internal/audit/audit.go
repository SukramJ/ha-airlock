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
	"os"
	"slices"
	"strings"
	"sync"
	"time"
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
// chain. A line without "v" is format 1, which is every line written so
// far; this server writes none. A version is raised only for a line an
// older server could not check, such as a phase its pairing does not
// know, so that the older server says the log is newer instead of broken.
const Format = 1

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
	// Head is the hash of the last line, or the genesis value for an empty
	// log.
	Head string
	// Open are the intents no later record closes, oldest first, without
	// their arguments.
	Open []Record
	// Unknown are the sequence numbers of the intents closed as
	// outcome_unknown, in the order they were closed.
	Unknown []uint64
}

// Log appends to one audit file. It is safe for concurrent use. It is the
// file's only writer: Open takes an exclusive lock on the file, held until
// Close or the end of the process, because the number and the hash of the
// last line live in memory and are never read back before an append.
type Log struct {
	path string
	mu   sync.Mutex
	file appendFile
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
	// restore, if set, is handed the file once it is locked and before it
	// is verified (WithRestore).
	restore func(*os.File) error
}

// appendFile is what a Log needs of its file. It is *os.File; tests put a
// file in its place that fails a write or a sync.
type appendFile interface {
	io.Writer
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

// Open opens the log at path for appending, creating it if it does not
// exist, takes the exclusive lock on it and verifies it. A log another
// process holds is not opened (ErrInUse), nor is one that cannot be locked:
// a second writer would break the chain. A log whose chain does not hold is
// not opened either: appending to it would bury the break under valid
// lines.
func Open(path string, options ...Option) (*Log, error) {
	l := &Log{path: path, lock: lockFile, now: time.Now}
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
	// The file verified is the file locked is the file written: one
	// descriptor, read from the start, appended at the end.
	summary, err := Verify(file)
	if err != nil {
		_ = file.Close()
		return nil, err
	}
	pairs := pairing{open: make(map[uint64]Record, len(summary.Open)), unknown: slices.Clone(summary.Unknown)}
	for i := range summary.Open {
		pairs.open[summary.Open[i].Seq] = summary.Open[i]
	}
	l.file, l.seq, l.head = file, summary.Records, summary.Head
	l.pairs, l.left = pairs, slices.Clone(summary.Open)
	return l, nil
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
	body, err := json.Marshal(stored{
		Seq:   l.seq + 1,
		Prev:  l.head,
		Time:  at,
		Entry: entry,
	})
	if err != nil {
		return Receipt{}, fmt.Errorf("encode audit entry: %w", err)
	}
	if len(body) > maxEntry {
		return Receipt{}, fmt.Errorf("%w: %d bytes encoded", ErrTooLarge, len(body))
	}
	hash := hashOf(body)
	// The line is assembled by hand so that the entry's bytes reach the file
	// exactly as they were hashed.
	var out bytes.Buffer
	out.WriteString(`{"hash":"`)
	out.WriteString(hash)
	out.WriteString(`","entry":`)
	out.Write(body)
	out.WriteString("}\n")
	if _, err := l.file.Write(out.Bytes()); err != nil {
		return Receipt{}, l.fail(ctx, fmt.Errorf("%w: write audit line: %w", ErrFailed, err))
	}
	if err := l.file.Sync(); err != nil {
		return Receipt{}, l.fail(ctx, fmt.Errorf("%w: sync audit log: %w", ErrFailed, err))
	}
	l.seq++
	l.head = hash
	l.pairs.take(Record{Seq: l.seq, Time: at, Hash: hash, Entry: entry})
	return Receipt{Seq: l.seq, Hash: hash}, nil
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

// Close closes the file, which releases the lock Open took.
func (l *Log) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.file.Close(); err != nil {
		return fmt.Errorf("close audit log: %w", err)
	}
	return nil
}

// VerifyFile verifies the log at path.
func VerifyFile(path string) (Summary, error) {
	file, err := os.Open(path) //nolint:gosec // the path is the operator's configuration, not client input
	if err != nil {
		return Summary{}, fmt.Errorf("open audit log: %w", err)
	}
	defer func() { _ = file.Close() }()
	return Verify(file)
}

// Verify reads a log and checks every line against the chain. It returns
// the first break it finds, wrapped around ErrBroken.
func Verify(r io.Reader) (Summary, error) {
	return walk(r, func(Record) error { return nil })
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
func walk(r io.Reader, visit func(Record) error) (Summary, error) {
	summary := Summary{Head: genesis}
	pairs := pairing{open: map[uint64]Record{}}
	reader := bufio.NewReader(r)
	var newer error
	for {
		raw, err := readLine(reader)
		if errors.Is(err, io.EOF) && newer != nil {
			return summary, newer
		}
		if errors.Is(err, io.EOF) {
			summary.Open = pairs.opened()
			summary.Unknown = pairs.unknown
			return summary, nil
		}
		number := summary.Records + 1
		if err != nil {
			return summary, fmt.Errorf("%w: line %d: %w", ErrBroken, number, err)
		}
		record, format, err := checkLine(raw, number, summary.Head)
		if err != nil {
			return summary, fmt.Errorf("%w: line %d: %w", ErrBroken, number, err)
		}
		if format > Format && newer == nil {
			newer = fmt.Errorf("line %d: %w: format %d, this server reads up to %d", number, ErrNewer, format, Format)
		}
		if newer != nil {
			// From a newer line on, an outcome may close an intent this
			// server cannot read: the pairing is the newer server's.
			summary.Records, summary.Head = number, record.Hash
			continue
		}
		if err := pairs.check(number, &record.Entry); err != nil {
			return summary, fmt.Errorf("%w: line %d: %w", ErrBroken, number, err)
		}
		pairs.take(record)
		summary.Records, summary.Head = number, record.Hash
		if err := visit(record); err != nil {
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
	// unknown are the intents closed as outcome_unknown, in log order.
	unknown []uint64
}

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
}

// Page is a part of the log read back.
type Page struct {
	// Records are the newest first.
	Records []Record
	// Verified is the number of lines, counted from the start of the log,
	// whose chain holds.
	Verified uint64
	// Total is the number of records in the whole log the filter selects,
	// whatever page was asked for.
	Total int
	// More reports whether records older than the page's oldest are
	// selected too.
	More bool
	// Facets counts, for each facet, the records of the whole log by their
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
	for _, field := range []string{e.Event, e.Client, e.Tool, e.Decision, e.Approver, e.Result, string(e.Arguments)} {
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
// selects: an announcement, when announcements are hidden.
func (f *Filter) hides(e *Entry) bool {
	return f.HideAnnouncements && e.Phase == PhaseIntent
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

// Read returns up to limit records older than the one numbered before that
// the filter selects, newest first; before 0 starts at the newest record.
// The filter is applied to the whole log, so a page that holds fewer than
// limit records holds every older match there is.
//
// Every Read verifies the whole chain and compares its end with the last
// line this Log wrote. A file that was changed, or cut short, while the
// server runs is therefore reported, with an error wrapped around
// ErrBroken; the page then holds the records up to the break. Lines appended
// while Read runs are not part of its page.
func (l *Log) Read(ctx context.Context, before uint64, limit int, filter Filter) (Page, error) {
	limit = min(max(limit, 1), maxPage)
	// What this Log has written is the anchor: reading stops there, so a
	// line being written right now is never seen half.
	l.mu.Lock()
	seq, head, failed := l.seq, l.head, l.failed
	info, err := l.file.Stat()
	l.mu.Unlock()
	if err != nil {
		return Page{}, fmt.Errorf("read audit log: %w", err)
	}
	file, err := os.Open(l.path)
	if err != nil {
		return Page{}, fmt.Errorf("read audit log: %w", err)
	}
	defer func() { _ = file.Close() }()

	// ring holds the last limit records seen, oldest at next.
	ring := make([]Record, 0, limit)
	next := 0
	query := strings.ToLower(filter.Query)
	facets := make(map[Facet]map[string]int, len(Facets))
	for _, facet := range Facets {
		facets[facet] = map[string]int{}
	}
	total, older := 0, 0
	// held are the intents no outcome has closed yet, with their arguments
	// (the walk's own pairing drops them); inRing are the Seqs the ring
	// holds; pairs the counterparts of those.
	held := map[uint64]Counterpart{}
	inRing := map[uint64]bool{}
	pairs := map[uint64]Counterpart{}
	summary, err := walk(io.LimitReader(file, info.Size()), func(r Record) error {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("read audit log: %w", err)
		}
		// Pairing runs before the filter and the page's cut: a pair split by
		// either still names its other half.
		var intent Counterpart
		switch {
		case r.Phase == PhaseIntent:
			held[r.Seq] = Counterpart{Seq: r.Seq, Time: r.Time, Event: r.Event, Arguments: r.Arguments}
		case r.Intent != 0:
			intent = held[r.Intent]
			delete(held, r.Intent)
			if inRing[r.Intent] {
				pairs[r.Intent] = Counterpart{Seq: r.Seq, Time: r.Time, Event: r.Event}
			}
		}
		keep := func() {
			inRing[r.Seq] = true
			if intent.Seq != 0 {
				pairs[r.Seq] = intent
			}
		}
		// The chain is verified over every line whatever the filter: a
		// filter narrows what is returned, never what is checked. The total
		// and the facets speak of the whole log, the page only of what is
		// older than before.
		selected := &r.Entry
		if filter.HideAnnouncements && intent.Seq != 0 {
			selected = asWrite(r.Entry, intent)
		}
		if !filter.count(selected, query, facets) {
			return nil
		}
		total++
		if before != 0 && r.Seq >= before {
			return nil
		}
		older++
		if len(ring) < limit {
			ring = append(ring, r)
			keep()
			return nil
		}
		delete(inRing, ring[next].Seq)
		delete(pairs, ring[next].Seq)
		ring[next] = r
		next = (next + 1) % limit
		keep()
		return nil
	})
	page := Page{
		Verified: summary.Records, Total: total, More: older > len(ring), Facets: facets,
		Records: make([]Record, 0, len(ring)), Open: summary.Open, Unknown: summary.Unknown,
		Pairs: pairs,
	}
	for i := range ring {
		page.Records = append(page.Records, ring[(next+len(ring)-1-i)%len(ring)])
	}
	switch {
	case failed != nil:
		// The file may hold the line of the failed append, whole or torn,
		// which this Log never counted; the failure, not that line, is the
		// finding.
		return page, fmt.Errorf("%w: %w", ErrBroken, failed)
	case errors.Is(err, ErrNewer):
		// This Log opened the file without such a line and is its one
		// writer: a newer line in it was put there behind its back.
		return page, fmt.Errorf("%w: a line this server did not write: %w", ErrBroken, err)
	case err != nil:
		return page, err
	case summary.Records != seq || summary.Head != head:
		return page, fmt.Errorf("%w: the file holds %d lines, this server wrote %d and its last line is not the file's", ErrBroken, summary.Records, seq)
	}
	return page, nil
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

// Each hands every record of the event to visit, oldest first. Like Read,
// it verifies the whole chain up to the last line this Log wrote, and
// reports a file changed behind it with an error wrapped around ErrBroken;
// what visit was given before an error is not to be used.
func (l *Log) Each(ctx context.Context, event string, visit func(Record)) error {
	l.mu.Lock()
	seq, head, failed := l.seq, l.head, l.failed
	info, err := l.file.Stat()
	l.mu.Unlock()
	if err != nil {
		return fmt.Errorf("read audit log: %w", err)
	}
	file, err := os.Open(l.path)
	if err != nil {
		return fmt.Errorf("read audit log: %w", err)
	}
	defer func() { _ = file.Close() }()
	summary, err := walk(io.LimitReader(file, info.Size()), func(r Record) error {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("read audit log: %w", err)
		}
		if r.Event == event {
			visit(r)
		}
		return nil
	})
	switch {
	case failed != nil:
		return fmt.Errorf("%w: %w", ErrBroken, failed)
	case errors.Is(err, ErrNewer):
		return fmt.Errorf("%w: a line this server did not write: %w", ErrBroken, err)
	case err != nil:
		return err
	case summary.Records != seq || summary.Head != head:
		return fmt.Errorf("%w: the file holds %d lines, this server wrote %d and its last line is not the file's", ErrBroken, summary.Records, seq)
	}
	return nil
}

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

// checkLine verifies one line against its position and the hash before it,
// and returns the line and its format. It checks what every format holds
// alike, the envelope, the hash, seq and prev; whether this server can
// read the rest is the caller's to decide by the format.
func checkLine(raw []byte, number uint64, prev string) (Record, int, error) {
	var l line
	if err := json.Unmarshal(raw, &l); err != nil {
		return Record{}, 0, fmt.Errorf("not a JSON line: %w", err)
	}
	if hashOf(l.Entry) != l.Hash {
		return Record{}, 0, errors.New("hash does not match the entry")
	}
	var s stored
	if err := json.Unmarshal(l.Entry, &s); err != nil {
		return Record{}, 0, fmt.Errorf("entry is not valid: %w", err)
	}
	if s.Seq != number {
		return Record{}, 0, fmt.Errorf("sequence number is %d", s.Seq)
	}
	if s.Prev != prev {
		return Record{}, 0, errors.New("previous hash does not match the line before")
	}
	if s.V < 0 {
		return Record{}, 0, fmt.Errorf("format %d is not a version", s.V)
	}
	return Record{Seq: s.Seq, Time: s.Time, Hash: l.Hash, Entry: s.Entry}, max(s.V, 1), nil
}

func hashOf(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

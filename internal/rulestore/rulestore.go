// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package rulestore keeps the owner's rule set (ADR 0007, "Where the rules
// live"): one file in the App's data directory, written atomically and
// changed only through the sidebar page. Every change is recorded in the
// audit log first, with the hash of the file after it. At start the file
// must hash to the last recorded value; if it does not, the store is
// broken and every tool call is refused until an administrator accepts the
// stored set or resets it.
//
// No tool reaches this package: only the composition root and the sidebar
// page import it, which a repository guard checks. The gate sees the rules
// through a read-only interface.
package rulestore

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/datafile"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// Event is the audit event of every change to the rule set.
const Event = "rules"

// The decisions an Event record carries.
const (
	// DecisionCreated is the rule set the first start writes.
	DecisionCreated = "created"
	// DecisionApplied is a rule set an administrator applied.
	DecisionApplied = "applied"
	// DecisionAccepted is a stored set an administrator accepted although it
	// did not match the last record.
	DecisionAccepted = "accepted"
	// DecisionReset is a broken set an administrator replaced by the preset.
	DecisionReset = "reset"
)

// format is the version of the file's shape.
const format = 1

// MaxFile bounds the file and an applied text. A rule set is ids, not
// data; a larger one is a mistake or an attack on the page.
const MaxFile = 256 << 10

var (
	// ErrBroken is wrapped by the error of a store whose file is not the one
	// last recorded.
	ErrBroken = errors.New("the stored rules are not the ones last recorded")
	// ErrStale reports an edit made against a rule set that has changed
	// since the page showed it.
	ErrStale = errors.New("the rules changed since they were shown")
	// ErrInOrder reports an accept or a reset of a store that is not
	// broken.
	ErrInOrder = errors.New("the stored rules are in order")
	// ErrTooLarge reports a text longer than a rule set may be.
	ErrTooLarge = fmt.Errorf("the text is longer than %d bytes", MaxFile)
)

// Administrator is the Home Assistant administrator a change is made for.
// The write methods take it as its own type: an interface that declares
// them names this package, so a package can reach them only by importing
// this package or one that declares such an interface (the sidebar page's
// Rules). A repository guard allows the first to the composition root and
// the page, and the second to the composition root.
type Administrator string

// Log is the audit log as the store uses it: it records every change and
// tells the hash recorded last.
type Log interface {
	Append(ctx context.Context, entry audit.Entry) (audit.Receipt, error)
	Last(ctx context.Context, event string) (audit.Record, bool, error)
}

// file is the shape of the stored file.
type file struct {
	Version int          `json:"version"`
	Rules   []rules.Rule `json:"rules"`
}

// Store is the owner's rule set. It is safe for concurrent use.
type Store struct {
	mu    sync.RWMutex
	path  string
	audit Log
	// set is the rule set in force. It is replaced, never changed in place,
	// so a slice handed out by Current stays as it was.
	set []rules.Rule
	// text and hash are the bytes of the file as last read or written, and
	// their hash; while broken, what the page shows for an accept.
	text []byte
	hash string
	// broken is non-nil while the file is not the one last recorded.
	broken error
}

// Preset is the rule set the first start creates and a reset restores:
// read everything, for every client of the local profile, and nothing
// else. A rule without clients does not reach the remote profile (ADR
// 0023, D1), so the first start opens nothing to a remote client.
func Preset() []rules.Rule {
	return []rules.Rule{{
		ID: "read-everything", Name: "Read everything", Enabled: true,
		Subject: rules.Selector{All: true},
		Classes: []rules.Class{rules.Read, rules.Diagnose},
		Effect:  rules.Allow,
	}}
}

// Named is a preset the page offers to add to a draft: rules, not a set
// in force. Adding one changes nothing until the draft is checked and
// applied like any other.
type Named struct {
	ID          string
	Name        string
	Description string
	Rules       []rules.Rule
}

// Presets are the presets of ADR 0007 ("The page"): read everything, the
// set the first start creates; control lights and switches; configure
// helpers, which always waits for an approval.
func Presets() []Named {
	return []Named{
		{
			ID: "read-everything", Name: "Read everything",
			Description: "Every application of the profile local reads every entity and diagnoses the system. Denying the reading of an entity " +
				"does not remove its name from the free text of a diagnosis.",
			Rules: Preset(),
		},
		{
			ID: "control-lights-and-switches", Name: "Control lights and switches",
			Description: "Every application of the profile local switches every light and every switch, without asking.",
			Rules: []rules.Rule{{
				ID: "control-lights-and-switches", Name: "Control lights and switches", Enabled: true,
				Subject: rules.Selector{Domains: []string{"light", "switch"}},
				Classes: []rules.Class{rules.Control},
				Effect:  rules.Allow,
			}},
		},
		{
			ID: "configure-helpers", Name: "Configure helpers",
			Description: "Every application of the profile local may propose a change to a helper; each one needs your approval.",
			Rules: []rules.Rule{{
				ID: "configure-helpers", Name: "Configure helpers", Enabled: true,
				Subject: rules.Selector{All: true},
				Classes: []rules.Class{rules.Configure("helper")},
				Effect:  rules.Ask,
			}},
		},
	}
}

// Open returns the store kept at path. With neither a file nor a record it
// creates the preset and records it. A file that does not match the last
// record, or a record without a file, gives a broken store, not an error:
// the server runs, refuses every call, and the page says why. An error
// means the audit log could not be read or the first set not be recorded.
func Open(ctx context.Context, path string, log Log) (*Store, error) {
	s := &Store{path: path, audit: log}
	// Leftovers of a killed write. Safe to remove: Open runs under the data
	// directory's lock (ADR 0014), so no other process is writing them.
	if err := datafile.Sweep(path, ".rules-*"); err != nil {
		return nil, fmt.Errorf("rules: remove leftover temp files: %w", err)
	}
	last, recorded, err := log.Last(ctx, Event)
	if err != nil {
		return nil, fmt.Errorf("rules: read the last record: %w", err)
	}
	data, err := readFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist) && !recorded:
		data, err := encode(Preset())
		if err != nil {
			return nil, err
		}
		if err := s.record(ctx, Preset(), data, DecisionCreated, ""); err != nil {
			return nil, err
		}
		return s, nil
	case errors.Is(err, os.ErrNotExist):
		s.broken = fmt.Errorf("%w: the file is missing, the audit log records a rule set (line %d)", ErrBroken, last.Seq)
		return s, nil
	case err != nil:
		s.broken = fmt.Errorf("%w: %w", ErrBroken, err)
		return s, nil
	}
	s.text, s.hash = data, hashOf(data)
	switch {
	case !recorded:
		s.broken = fmt.Errorf("%w: the audit log records no rule set, but a file is there", ErrBroken)
		return s, nil
	case s.hash != last.RulesHash:
		s.broken = fmt.Errorf("%w: the file does not hash to the value recorded last (line %d)", ErrBroken, last.Seq)
		return s, nil
	}
	set, err := decode(data)
	if err != nil {
		s.broken = fmt.Errorf("%w: the file is the one recorded, but cannot be used: %w", ErrBroken, err)
		return s, nil
	}
	s.set = set
	return s, nil
}

// Current returns the rule set in force, or an error wrapped around
// ErrBroken while there is none. The caller must not change the slice.
func (s *Store) Current() ([]rules.Rule, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.broken != nil {
		return nil, s.broken
	}
	return s.set, nil
}

// InForce returns the rule set in force and the hash of the file it was
// read from, under one lock, so that a page names the hash of exactly the
// set it shows. It fails as Current does.
func (s *Store) InForce() ([]rules.Rule, string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.broken != nil {
		return nil, "", s.broken
	}
	return s.set, s.hash, nil
}

// View is what the page shows of the store.
type View struct {
	// Text is the stored file, or empty when there is none to show.
	Text string
	// Hash is the hash of Text; an edit or an accept names it.
	Hash string
	// Rules counts the rules in force.
	Rules int
	// Broken says why every call is refused, or is empty.
	Broken string
	// Acceptable reports whether a broken set can be accepted.
	Acceptable bool
}

// View returns what the page shows.
func (s *Store) View() View {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v := View{Text: string(s.text), Hash: s.hash, Rules: len(s.set)}
	if s.broken == nil {
		return v
	}
	v.Broken, v.Rules = s.broken.Error(), 0
	// A broken file is shown as it would be in force, not as it is
	// written: JSON keys match fields without regard to case and the last
	// one wins, so a file's text can show one effect and hold another.
	// Hash stays the file's, which binds an accept to these bytes.
	if s.text == nil {
		return v
	}
	if set, err := decode(s.text); err == nil {
		if shown, err := encode(set); err == nil {
			v.Text, v.Acceptable = string(shown), true
		}
	}
	return v
}

// Check reads text as Apply would and changes nothing: the rule set it
// holds, and the hash the file would have once applied, which is the hash
// Apply records. A text over the bound is ErrTooLarge; one Apply would
// refuse is an error wrapped around rules.ErrInvalid.
//
// A draft is held to more than a stored set is: a key it repeats or spells
// in another case, and a class whose kind does not exist, are refused. The
// file is read without them, so that a set in force stays in force.
func Check(text []byte) ([]rules.Rule, string, error) {
	if len(text) > MaxFile {
		return nil, "", ErrTooLarge
	}
	set, err := decode(text)
	if err != nil {
		return nil, "", err
	}
	if err := onceSpelled(text); err != nil {
		return nil, "", fmt.Errorf("%w: %w", rules.ErrInvalid, err)
	}
	if err := rules.KnownClasses(set); err != nil {
		return nil, "", err
	}
	data, err := encode(set)
	if err != nil {
		return nil, "", err
	}
	return set, hashOf(data), nil
}

// Apply replaces the rule set by the one in text, on behalf of the
// administrator by. base is the hash of the set the edit was made from;
// an edit made from an older set is refused with ErrStale, so that one
// page does not silently overwrite another's change. The set must pass
// rules.Validate. It is recorded first and written second; a set that
// cannot be recorded changes nothing.
func (s *Store) Apply(ctx context.Context, base string, text []byte, by Administrator) error {
	if by == "" {
		return errors.New("rules: a change needs the administrator who made it")
	}
	set, _, err := Check(text)
	if err != nil {
		return err
	}
	data, err := encode(set)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.broken != nil {
		return s.broken
	}
	if base != s.hash {
		return ErrStale
	}
	return s.record(ctx, set, data, DecisionApplied, by)
}

// Accept takes the stored file as the rule set in force, on behalf of the
// administrator by, while the store is broken. shown is the hash of the
// file whose decoded set the page showed: a file changed since is refused with ErrStale, so
// that what is accepted is what was seen. The file is read again and must
// pass rules.Validate.
func (s *Store) Accept(ctx context.Context, shown string, by Administrator) error {
	if by == "" {
		return errors.New("rules: an accept needs the administrator who made it")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.broken == nil {
		return ErrInOrder
	}
	data, err := readFile(s.path)
	if err != nil {
		return err
	}
	hash := hashOf(data)
	if hash != shown {
		s.text, s.hash = data, hash
		return ErrStale
	}
	set, err := decode(data)
	if err != nil {
		return err
	}
	if _, err := s.audit.Append(ctx, audit.Entry{Event: Event, Decision: DecisionAccepted, Approver: string(by), RulesHash: hash}); err != nil {
		return fmt.Errorf("rules: the accept could not be recorded: %w", err)
	}
	s.set, s.text, s.hash, s.broken = set, data, hash, nil
	return nil
}

// Reset replaces a broken rule set by the preset, on behalf of the
// administrator by.
func (s *Store) Reset(ctx context.Context, by Administrator) error {
	if by == "" {
		return errors.New("rules: a reset needs the administrator who made it")
	}
	data, err := encode(Preset())
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.broken == nil {
		return ErrInOrder
	}
	return s.record(ctx, Preset(), data, DecisionReset, by)
}

// record writes set, encoded as data, to the audit log and then to the
// file. A set that is not recorded changes nothing. A set recorded but not
// written leaves the store broken: the file no longer matches the record,
// and the next start would find the same. Called with the lock held, or
// before the store is shared.
func (s *Store) record(ctx context.Context, set []rules.Rule, data []byte, decision string, by Administrator) error {
	hash := hashOf(data)
	if _, err := s.audit.Append(ctx, audit.Entry{Event: Event, Decision: decision, Approver: string(by), RulesHash: hash}); err != nil {
		return fmt.Errorf("rules: the change could not be recorded: %w", err)
	}
	if err := save(s.path, data); err != nil {
		s.broken = fmt.Errorf("%w: the change is recorded, but the file could not be written", ErrBroken)
		return err
	}
	s.set, s.text, s.hash, s.broken = set, data, hash, nil
	return nil
}

// decode reads a rule set in the file's shape. Unknown fields and trailing
// data are refused: a field the engine does not know could be a
// restriction the owner meant and the engine would drop.
func decode(data []byte) ([]rules.Rule, error) {
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("%w: the text is not UTF-8", rules.ErrInvalid)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var f file
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("%w: %w", rules.ErrInvalid, err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%w: data after the rule set", rules.ErrInvalid)
	}
	if f.Version != format {
		return nil, fmt.Errorf("%w: version %d, this server reads version %d", rules.ErrInvalid, f.Version, format)
	}
	if err := rules.Validate(f.Rules); err != nil {
		return nil, err
	}
	if f.Rules == nil {
		f.Rules = []rules.Rule{}
	}
	return f.Rules, nil
}

// onceSpelled refuses a text decode took whose objects repeat a key or
// spell one in another case. encoding/json matches a key without regard to
// case and reads a repeated one into the same field, keeping what the first
// one set, while the page's form shows the last one alone: the text would
// hold more than the owner is shown.
// Every key of the file's shape is lower case, so one that is not is no key
// as it is written.
func onceSpelled(text []byte) error {
	dec := json.NewDecoder(bytes.NewReader(text))
	// open holds, for each open object, the keys read in it; nil for a
	// list. atKey says the next token of an object is a key.
	var open []map[string]bool
	atKey := false
	for {
		token, err := dec.Token()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		switch t := token.(type) {
		case json.Delim:
			switch t {
			case '{':
				open, atKey = append(open, map[string]bool{}), true
				continue
			case '[':
				open, atKey = append(open, nil), false
				continue
			}
			open = open[:len(open)-1]
		case string:
			if atKey {
				keys := open[len(open)-1]
				if strings.Trim(t, "abcdefghijklmnopqrstuvwxyz_") != "" {
					return fmt.Errorf("%q is not a key as a rule set spells it", t)
				}
				if keys[t] {
					return fmt.Errorf("the key %q twice in one object: only one of them would be shown", t)
				}
				keys[t] = true
				atKey = false
				continue
			}
		}
		// A value ended: in an object a key follows.
		atKey = len(open) > 0 && open[len(open)-1] != nil
	}
}

// encode returns the file for set. The stored bytes are the ones hashed,
// so the shape is fixed here and nowhere else.
//
// The bound is checked here, on what is written, not on the text an
// administrator applied: the layout is longer than a compact text, and a
// file over the bound could not be read at the next start.
func encode(set []rules.Rule) ([]byte, error) {
	if set == nil {
		set = []rules.Rule{}
	}
	data, err := json.MarshalIndent(file{Version: format, Rules: set}, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("rules: encode the rule set: %w", err)
	}
	if len(data)+1 > MaxFile {
		return nil, fmt.Errorf("%w: stored, the rule set would be longer than %d bytes", rules.ErrInvalid, MaxFile)
	}
	return append(data, '\n'), nil
}

// readFile reads the stored file, at most MaxFile bytes of it.
func readFile(path string) ([]byte, error) {
	f, err := os.Open(path) //nolint:gosec // the path is the App's data directory, not client input
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		return nil, fmt.Errorf("rules: read the file: %w", err)
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, MaxFile+1))
	if err != nil {
		return nil, fmt.Errorf("rules: read the file: %w", err)
	}
	if len(data) > MaxFile {
		return nil, fmt.Errorf("rules: the file is longer than %d bytes", MaxFile)
	}
	return data, nil
}

// save replaces the file: written beside it, synced, then renamed over it,
// so that a crash leaves the old file or the new one.
func save(path string, data []byte) error {
	if err := datafile.Write(path, ".rules-*", data); err != nil {
		return fmt.Errorf("rules: write the file: %w", err)
	}
	return nil
}

func hashOf(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

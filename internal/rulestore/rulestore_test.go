// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package rulestore_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/rules"
	"github.com/SukramJ/ha-airlock/internal/rulestore"
)

// place is a data directory with an audit log, as the server has one.
type place struct {
	dir   string
	log   *audit.Log
	rules string
}

func newPlace(t *testing.T) *place {
	t.Helper()
	dir := t.TempDir()
	return &place{dir: dir, log: openAudit(t, dir), rules: filepath.Join(dir, "rules.json")}
}

func openAudit(t *testing.T, dir string) *audit.Log {
	t.Helper()
	log, err := audit.Open(filepath.Join(dir, "audit.jsonl"), audit.WithStanding(map[string]audit.Kind{rulestore.Event: audit.KeepLast}))
	if err != nil {
		t.Fatalf("open audit log: %v", err)
	}
	t.Cleanup(func() { _ = log.Close() })
	return log
}

// open opens the store as a start of the server does.
func (p *place) open(t *testing.T) *rulestore.Store {
	t.Helper()
	s, err := rulestore.Open(context.Background(), p.rules, p.log)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	return s
}

// restart opens the audit log and the store again, as the next start does.
func (p *place) restart(t *testing.T) *rulestore.Store {
	t.Helper()
	_ = p.log.Close()
	p.log = openAudit(t, p.dir)
	return p.open(t)
}

func (p *place) records(t *testing.T) []audit.Record {
	t.Helper()
	page, err := p.log.Read(context.Background(), 0, 100, audit.Filter{})
	if err != nil {
		t.Fatalf("read audit log: %v", err)
	}
	var out []audit.Record
	for i := range page.Records {
		if page.Records[i].Event == rulestore.Event {
			out = append(out, page.Records[i])
		}
	}
	return out
}

func (p *place) file(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(p.rules)
	if err != nil {
		t.Fatalf("read rules file: %v", err)
	}
	return string(data)
}

func hashOf(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// openedWith is a store whose file holds text, as one written outside the
// page: broken until an administrator accepts it, then read as at a start.
func openedWith(t *testing.T, text string) *rulestore.Store {
	t.Helper()
	p := newPlace(t)
	if err := os.WriteFile(p.rules, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return p.open(t)
}

const controlHallway = `{"version":1,"rules":[
{"id":"read-everything","name":"Read everything","enabled":true,"clients":{},"subject":{"all":true},"except":{},"classes":["read","diagnose"],"effect":"allow"},
{"id":"hallway","name":"Hallway switches","enabled":true,"clients":{"profile":"local"},"subject":{"areas":["hallway"],"domains":["switch"]},"except":{},"classes":["control"],"effect":"ask"}]}`

func TestFirstStartCreatesReadEverythingAndRecordsItsHash(t *testing.T) {
	t.Parallel()
	p := newPlace(t)
	s := p.open(t)

	set, err := s.Current()
	if err != nil || len(set) != 1 || set[0].ID != "read-everything" || !set[0].Subject.All || set[0].Effect != rules.Allow {
		t.Fatalf("current = %+v, %v; want read everything", set, err)
	}
	recs := p.records(t)
	if len(recs) != 1 || recs[0].Decision != rulestore.DecisionCreated || recs[0].RulesHash != hashOf(p.file(t)) {
		t.Fatalf("records = %+v; want one creation with the file's hash %s", recs, hashOf(p.file(t)))
	}
	if again, err := p.restart(t).Current(); err != nil || len(again) != 1 {
		t.Fatalf("after restart: %+v, %v", again, err)
	}
	if n := len(p.records(t)); n != 1 {
		t.Fatalf("a restart recorded again: %d records", n)
	}
}

func TestAppliedSetIsRecordedThenStoredAndHoldsAfterRestart(t *testing.T) {
	t.Parallel()
	p := newPlace(t)
	s := p.open(t)

	if err := s.Apply(context.Background(), s.View().Hash, []byte(controlHallway), "admin-1"); err != nil {
		t.Fatalf("apply: %v", err)
	}
	recs := p.records(t)
	if len(recs) != 2 || recs[0].Decision != rulestore.DecisionApplied || recs[0].Approver != "admin-1" || recs[0].RulesHash != hashOf(p.file(t)) {
		t.Fatalf("newest record = %+v; want the apply by admin-1 with the file's hash", recs[0])
	}
	if v := s.View(); v.Hash != hashOf(p.file(t)) || v.Text != p.file(t) || v.Rules != 2 {
		t.Fatalf("view = %+v", v)
	}
	set, err := p.restart(t).Current()
	if err != nil || len(set) != 2 || set[1].Effect != rules.Ask {
		t.Fatalf("after restart: %+v, %v", set, err)
	}
}

func TestEditThatTheEngineRefusesChangesNothing(t *testing.T) {
	t.Parallel()
	for name, text := range map[string]string{
		"allow for configure": `{"version":1,"rules":[{"id":"h","name":"Helpers","enabled":true,"clients":{},"subject":{"all":true},"except":{},"classes":["configure:helper"],"effect":"allow"}]}`,
		"unknown field":       `{"version":1,"rules":[{"id":"h","name":"H","enabled":true,"clients":{},"subject":{"all":true},"except":{},"classes":["read"],"effect":"allow","priority":1}]}`,
		"unknown version":     `{"version":2,"rules":[]}`,
		"trailing data":       `{"version":1,"rules":[]} {}`,
		"not JSON":            `rules: all`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := newPlace(t)
			s := p.open(t)
			before := p.file(t)

			err := s.Apply(context.Background(), s.View().Hash, []byte(text), "admin-1")

			if !errors.Is(err, rules.ErrInvalid) {
				t.Fatalf("apply error = %v, want ErrInvalid", err)
			}
			if p.file(t) != before || len(p.records(t)) != 1 {
				t.Fatal("a refused edit changed the file or was recorded")
			}
		})
	}
}

func TestEditFromASetThatChangedSinceIsRefused(t *testing.T) {
	t.Parallel()
	p := newPlace(t)
	s := p.open(t)
	shown := s.View().Hash
	if err := s.Apply(context.Background(), shown, []byte(controlHallway), "admin-1"); err != nil {
		t.Fatalf("first apply: %v", err)
	}

	if err := s.Apply(context.Background(), shown, []byte(`{"version":1,"rules":[]}`), "admin-2"); !errors.Is(err, rulestore.ErrStale) {
		t.Fatalf("apply from the old set: %v, want ErrStale", err)
	}
	if set, _ := s.Current(); len(set) != 2 {
		t.Fatalf("the stale edit took effect: %+v", set)
	}
}

func TestChangeWithoutAnAdministratorIsRefused(t *testing.T) {
	t.Parallel()
	p := newPlace(t)
	s := p.open(t)
	if err := s.Apply(context.Background(), s.View().Hash, []byte(controlHallway), ""); err == nil {
		t.Fatal("apply without an administrator was taken")
	}
	if err := s.Reset(context.Background(), ""); err == nil {
		t.Fatal("reset without an administrator was taken")
	}
	if err := s.Accept(context.Background(), s.View().Hash, ""); err == nil {
		t.Fatal("accept without an administrator was taken")
	}
	if len(p.records(t)) != 1 {
		t.Fatal("a refused change was recorded")
	}
}

// failingLog records nothing.
type failingLog struct{ *audit.Log }

func (failingLog) Append(context.Context, audit.Entry) (audit.Receipt, error) {
	return audit.Receipt{}, errors.New("disk full")
}

func TestSetThatCannotBeRecordedIsNotStored(t *testing.T) {
	t.Parallel()
	p := newPlace(t)
	s := p.open(t)
	before := p.file(t)
	unrecorded, err := rulestore.Open(context.Background(), p.rules, failingLog{p.log})
	if err != nil {
		t.Fatalf("open: %v", err)
	}

	if err := unrecorded.Apply(context.Background(), s.View().Hash, []byte(controlHallway), "admin-1"); err == nil {
		t.Fatal("an unrecorded apply was taken")
	}
	if p.file(t) != before {
		t.Fatal("an unrecorded set was stored")
	}
	if set, err := unrecorded.Current(); err != nil || len(set) != 1 {
		t.Fatalf("current after the refused apply: %+v, %v", set, err)
	}
}

func TestFirstStartThatCannotRecordDoesNotStart(t *testing.T) {
	t.Parallel()
	p := newPlace(t)
	if _, err := rulestore.Open(context.Background(), p.rules, failingLog{p.log}); err == nil {
		t.Fatal("the first start ran without a record of its rules")
	}
	if _, err := os.Stat(p.rules); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("an unrecorded set was stored: %v", err)
	}
}

func TestSetRecordedButNotWrittenLeavesTheStoreBroken(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root writes into a read-only directory")
	}
	p := newPlace(t)
	s := p.open(t)
	ruleDir := filepath.Join(p.dir, "rules")
	if err := os.Mkdir(ruleDir, 0o700); err != nil {
		t.Fatal(err)
	}
	p.rules = filepath.Join(ruleDir, "rules.json")
	if err := os.WriteFile(p.rules, []byte(s.View().Text), 0o600); err != nil {
		t.Fatal(err)
	}
	s = p.restart(t)
	if err := os.Chmod(ruleDir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(ruleDir, 0o700) })

	if err := s.Apply(context.Background(), s.View().Hash, []byte(controlHallway), "admin-1"); err == nil {
		t.Fatal("apply into a read-only directory reported success")
	}
	if _, err := s.Current(); !errors.Is(err, rulestore.ErrBroken) {
		t.Fatalf("current = %v, want ErrBroken: the record and the file differ", err)
	}
}

func TestStoredSetThatIsNotTheOneRecordedIsBroken(t *testing.T) {
	t.Parallel()
	for name, tamper := range map[string]func(t *testing.T, p *place){
		"file changed": func(t *testing.T, p *place) {
			t.Helper()
			if err := os.WriteFile(p.rules, []byte(controlHallway), 0o600); err != nil {
				t.Fatal(err)
			}
		},
		"file removed": func(t *testing.T, p *place) {
			t.Helper()
			if err := os.Remove(p.rules); err != nil {
				t.Fatal(err)
			}
		},
		"file without a record": func(t *testing.T, p *place) {
			t.Helper()
			if err := os.WriteFile(p.rules, []byte(controlHallway), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(filepath.Join(p.dir, "audit.jsonl")); err != nil {
				t.Fatal(err)
			}
		},
		"recorded but refused by the engine": func(t *testing.T, p *place) {
			t.Helper()
			text := `{"version":1,"rules":[{"id":"h","name":"Helpers","enabled":true,"clients":{},"subject":{"all":true},"except":{},"classes":["configure:helper"],"effect":"allow"}]}`
			if err := os.WriteFile(p.rules, []byte(text), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := p.log.Append(context.Background(), audit.Entry{Event: rulestore.Event, RulesHash: hashOf(text)}); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := newPlace(t)
			p.open(t)
			tamper(t, p)

			s := p.restart(t)

			if set, err := s.Current(); !errors.Is(err, rulestore.ErrBroken) || set != nil {
				t.Fatalf("current = %+v, %v; want no rules and ErrBroken", set, err)
			}
			if v := s.View(); v.Broken == "" || v.Rules != 0 {
				t.Fatalf("view = %+v; want the reason and no rules in force", v)
			}
			if err := s.Apply(context.Background(), s.View().Hash, []byte(controlHallway), "admin-1"); !errors.Is(err, rulestore.ErrBroken) {
				t.Fatalf("apply while broken = %v, want ErrBroken", err)
			}
		})
	}
}

// brokenPlace returns a store whose file was changed outside the page to
// controlHallway.
func brokenPlace(t *testing.T) (*place, *rulestore.Store) {
	t.Helper()
	p := newPlace(t)
	p.open(t)
	if err := os.WriteFile(p.rules, []byte(controlHallway), 0o600); err != nil {
		t.Fatal(err)
	}
	s := p.restart(t)
	return p, s
}

func TestAcceptTakesTheStoredSetThatWasShownAndRecordsIt(t *testing.T) {
	t.Parallel()
	p, s := brokenPlace(t)
	shown := s.View()
	if !shown.Acceptable || !strings.Contains(shown.Text, `"id": "hallway"`) || shown.Hash != hashOf(controlHallway) {
		t.Fatalf("view = %+v; want the stored set to decide on, bound to the file's hash", shown)
	}

	if err := s.Accept(context.Background(), shown.Hash, "admin-1"); err != nil {
		t.Fatalf("accept: %v", err)
	}
	if set, err := s.Current(); err != nil || len(set) != 2 {
		t.Fatalf("current after accept: %+v, %v", set, err)
	}
	recs := p.records(t)
	if recs[0].Decision != rulestore.DecisionAccepted || recs[0].Approver != "admin-1" || recs[0].RulesHash != shown.Hash {
		t.Fatalf("newest record = %+v", recs[0])
	}
	if _, err := p.restart(t).Current(); err != nil {
		t.Fatalf("after restart: %v", err)
	}
}

func TestAcceptOfAFileChangedSinceItWasShownIsRefused(t *testing.T) {
	t.Parallel()
	p, s := brokenPlace(t)
	shown := s.View().Hash
	changed := strings.Replace(controlHallway, `"ask"`, `"allow"`, 1)
	if err := os.WriteFile(p.rules, []byte(changed), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := s.Accept(context.Background(), shown, "admin-1"); !errors.Is(err, rulestore.ErrStale) {
		t.Fatalf("accept = %v, want ErrStale", err)
	}
	if _, err := s.Current(); !errors.Is(err, rulestore.ErrBroken) {
		t.Fatalf("current = %v, want still broken", err)
	}
	if v := s.View(); v.Hash != hashOf(changed) || !strings.Contains(v.Text, `"effect": "allow"`) {
		t.Fatalf("the page does not show the file as it is now: %+v", v)
	}
}

func TestAcceptOfAFileTheEngineRefusesIsRefused(t *testing.T) {
	t.Parallel()
	p, s := brokenPlace(t)
	text := `{"version":1,"rules":[{"id":"x","name":"X","enabled":true,"clients":{},"subject":{"all":true},"except":{},"classes":["configure:helper"],"effect":"allow"}]}`
	if err := os.WriteFile(p.rules, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := s.Accept(context.Background(), hashOf(text), "admin-1"); !errors.Is(err, rules.ErrInvalid) {
		t.Fatalf("accept = %v, want ErrInvalid", err)
	}
	if _, err := s.Current(); !errors.Is(err, rulestore.ErrBroken) {
		t.Fatalf("current = %v, want still broken", err)
	}
}

func TestResetRestoresReadEverythingAndRecordsIt(t *testing.T) {
	t.Parallel()
	p, s := brokenPlace(t)

	if err := s.Reset(context.Background(), "admin-1"); err != nil {
		t.Fatalf("reset: %v", err)
	}
	set, err := s.Current()
	if err != nil || len(set) != 1 || set[0].ID != "read-everything" {
		t.Fatalf("current after reset: %+v, %v", set, err)
	}
	recs := p.records(t)
	if recs[0].Decision != rulestore.DecisionReset || recs[0].Approver != "admin-1" || recs[0].RulesHash != hashOf(p.file(t)) {
		t.Fatalf("newest record = %+v", recs[0])
	}
	if _, err := p.restart(t).Current(); err != nil {
		t.Fatalf("after restart: %v", err)
	}
}

func TestAcceptAndResetOfASetInOrderAreRefused(t *testing.T) {
	t.Parallel()
	p := newPlace(t)
	s := p.open(t)
	if err := s.Accept(context.Background(), s.View().Hash, "admin-1"); !errors.Is(err, rulestore.ErrInOrder) {
		t.Fatalf("accept = %v, want ErrInOrder", err)
	}
	if err := s.Reset(context.Background(), "admin-1"); !errors.Is(err, rulestore.ErrInOrder) {
		t.Fatalf("reset = %v, want ErrInOrder", err)
	}
}

func TestPresetPassesTheEngine(t *testing.T) {
	t.Parallel()
	if err := rules.Validate(rulestore.Preset()); err != nil {
		t.Fatal(err)
	}
}

// The store writes its own layout, which is longer than a compact text: the
// bound holds for what is written, or the next start could not read it.
func TestEditWhoseStoredLayoutExceedsTheBoundIsRefused(t *testing.T) {
	t.Parallel()
	p := newPlace(t)
	s := p.open(t)
	var b strings.Builder
	b.WriteString(`{"version":1,"rules":[`)
	for i := range 2500 {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"id":"r%d","name":"N","enabled":true,"subject":{"all":true},"classes":["read"],"effect":"allow"}`, i)
	}
	b.WriteString(`]}`)
	if b.Len() > 256<<10 {
		t.Fatalf("the text is %d bytes, it must fit the bound to test the layout", b.Len())
	}

	if err := s.Apply(context.Background(), s.View().Hash, []byte(b.String()), "admin-1"); err == nil {
		t.Fatal("a set too long to be read at the next start was stored")
	}
	if len(p.records(t)) != 1 {
		t.Fatal("the refused set was recorded")
	}
	if _, err := p.restart(t).Current(); err != nil {
		t.Fatalf("after restart: %v", err)
	}
}

// JSON keys match fields without regard to case, and the last one wins: a
// file can show one effect near the top and hold another. The page shows
// what would be in force, not the file's text.
func TestBrokenSetIsShownAsItWouldBeInForce(t *testing.T) {
	t.Parallel()
	p, _ := brokenPlace(t)
	twoFaced := `{"version":1,"rules":[{"id":"locks","name":"Locks","effect":"deny","enabled":true,"clients":{},` +
		`"subject":{"domains":["switch"]},"except":{},"classes":["control"],"EFFECT":"allow"}]}`
	if err := os.WriteFile(p.rules, []byte(twoFaced), 0o600); err != nil {
		t.Fatal(err)
	}
	s := p.restart(t)

	v := s.View()
	if strings.Contains(v.Text, "deny") || !strings.Contains(v.Text, `"effect": "allow"`) || !v.Acceptable {
		t.Fatalf("view = %+v; want the effect that would be in force", v)
	}
	if err := s.Accept(context.Background(), v.Hash, "admin-1"); err != nil {
		t.Fatalf("accept of what was shown: %v", err)
	}
	if set, _ := s.Current(); set[0].Effect != rules.Allow {
		t.Fatalf("in force: %+v", set[0])
	}
}

func TestBrokenSetThatCannotBeUsedIsNotOfferedForAccept(t *testing.T) {
	t.Parallel()
	p, _ := brokenPlace(t)
	if err := os.WriteFile(p.rules, []byte(`{"version":1,"rules":[{"id":"x"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if v := p.restart(t).View(); v.Acceptable || !strings.Contains(v.Text, `"id":"x"`) || v.Broken == "" {
		t.Fatalf("view = %+v; want the raw text, not offered for accept", v)
	}
}

// Check answers the set and the hash Apply records for the same text,
// and changes nothing itself.
func TestCheckAnswersTheHashApplyRecords(t *testing.T) {
	t.Parallel()
	p := newPlace(t)
	s := p.open(t)
	text := []byte(`{"version":1,"rules":[{"id":"hall","name":"Hall","enabled":true,"clients":{},"subject":{"areas":["hall"]},` +
		`"except":{},"classes":["control"],"effect":"ask"}]}`)
	before, recorded := p.file(t), len(p.records(t))

	set, hash, err := rulestore.Check(text)

	if err != nil || len(set) != 1 || set[0].ID != "hall" {
		t.Fatalf("check: %+v, %v", set, err)
	}
	if p.file(t) != before || len(p.records(t)) != recorded {
		t.Fatal("a check changed the file or the audit log")
	}
	if err := s.Apply(context.Background(), s.View().Hash, text, "admin"); err != nil {
		t.Fatal(err)
	}
	if s.View().Hash != hash {
		t.Fatalf("applied hash %s, checked hash %s", s.View().Hash, hash)
	}
}

func TestCheckRefusesWhatApplyRefuses(t *testing.T) {
	t.Parallel()
	if _, _, err := rulestore.Check([]byte(strings.Repeat(" ", 256<<10+1))); !errors.Is(err, rulestore.ErrTooLarge) {
		t.Fatalf("a text over the bound: %v", err)
	}
	if _, _, err := rulestore.Check([]byte(`{"version":1,"rules":[],"x":1}`)); !errors.Is(err, rules.ErrInvalid) {
		t.Fatalf("an unknown field: %v", err)
	}
	if _, _, err := rulestore.Check([]byte(`{"version":1,"rules":[]}`)); err != nil {
		t.Fatalf("the empty set: %v", err)
	}
}

// Every preset is a valid set of its own, the first is the one the first
// start creates, and their rule ids do not collide.
func TestPresetsAreValid(t *testing.T) {
	t.Parallel()
	presets := rulestore.Presets()
	if len(presets) != 3 || presets[0].Rules[0].ID != rulestore.Preset()[0].ID {
		t.Fatalf("presets: %+v", presets)
	}
	var all []rules.Rule
	for _, p := range presets {
		if err := rules.Validate(p.Rules); err != nil {
			t.Errorf("%s: %v", p.ID, err)
		}
		all = append(all, p.Rules...)
	}
	if err := rules.Validate(all); err != nil {
		t.Fatalf("the presets together: %v", err)
	}
}

// oldShape is a rule set as the server stored it before a rule could
// name a list of clients (ADR 0040), byte for byte: one client and one
// profile, each a string.
const oldShape = `{
  "version": 1,
  "rules": [
    {
      "id": "a",
      "name": "A",
      "enabled": true,
      "clients": {
        "client": "client-a"
      },
      "subject": {
        "all": true
      },
      "except": {},
      "classes": [
        "read"
      ],
      "effect": "allow"
    },
    {
      "id": "b",
      "name": "B",
      "enabled": true,
      "clients": {
        "profile": "remote"
      },
      "subject": {
        "all": true
      },
      "except": {},
      "classes": [
        "read"
      ],
      "effect": "allow"
    }
  ]
}
`

// A set stored before lists were read is read, and decides as it did:
// the client and the profile it names, and no other.
func TestAStoredSetOfTheOldShapeIsReadAndDecidesAsBefore(t *testing.T) {
	t.Parallel()
	set, _, err := rulestore.Check([]byte(oldShape))
	if err != nil {
		t.Fatalf("the old shape: %v", err)
	}
	target := []rules.Target{{Kind: rules.TargetEntity, ID: "switch.x", InRegistry: true}}
	for _, tc := range []struct {
		caller rules.Caller
		want   rules.Effect
	}{
		{rules.Caller{Profile: rules.ProfileLocal, Client: "client-a"}, rules.Allow},
		{rules.Caller{Profile: rules.ProfileRemote, Client: "client-b"}, rules.Allow},
		{rules.Caller{Profile: rules.ProfileLocal, Client: "client-b"}, rules.Deny},
	} {
		if got := rules.Decide(set, tc.caller, rules.Read, target); got.Effect != tc.want {
			t.Errorf("%+v: %s, want %s", tc.caller, got.Effect, tc.want)
		}
	}
}

// A set that names one client or one profile per rule is stored in the
// bytes it had before lists were read, so its hash does not change and an
// older server still reads it.
func TestASetOfSingleClientsIsStoredInTheBytesItHadBefore(t *testing.T) {
	t.Parallel()
	compact := `{"version":1,"rules":[` +
		`{"id":"a","name":"A","enabled":true,"clients":{"client":["client-a"]},"subject":{"all":true},"classes":["read"],"effect":"allow"},` +
		`{"id":"b","name":"B","enabled":true,"clients":{"profile":"remote"},"subject":{"all":true},"classes":["read"],"effect":"allow"}]}`
	if _, hash, err := rulestore.Check([]byte(compact)); err != nil || hash != hashOf(oldShape) {
		t.Fatalf("check: %v; hash %s, want the old bytes' %s", err, hash, hashOf(oldShape))
	}
	p := newPlace(t)
	s := p.open(t)
	if err := s.Apply(context.Background(), s.View().Hash, []byte(compact), "admin"); err != nil {
		t.Fatal(err)
	}
	if got := p.file(t); got != oldShape {
		t.Fatalf("stored:\n%s\nwant:\n%s", got, oldShape)
	}
}

// An empty list names nobody; it is refused, never read as a rule for
// every client, which a rule whose last name was deleted would become.
func TestAnEmptyListOfClientsIsRefusedAndNotReadAsEveryClient(t *testing.T) {
	t.Parallel()
	for _, key := range []string{"client", "profile"} {
		text := `{"version":1,"rules":[{"id":"a","name":"A","enabled":true,"clients":{"` + key + `":[]},` +
			`"subject":{"all":true},"classes":["read"],"effect":"allow"}]}`
		if _, _, err := rulestore.Check([]byte(text)); !errors.Is(err, rules.ErrInvalid) {
			t.Errorf("an empty %s list: %v, want ErrInvalid", key, err)
		}
	}
}

// null leaves a name as it was, as it left the string before lists were
// read: a stored set whose client is repeated and ends in null keeps the
// rule for its client. An applied one is refused for the repeated key.
func TestANullAfterANameKeepsTheName(t *testing.T) {
	t.Parallel()
	text := `{"version":1,"rules":[{"id":"a","name":"A","enabled":true,"clients":{"client":"client-a","client":null},` +
		`"subject":{"all":true},"classes":["read"],"effect":"allow"}]}`
	s := openedWith(t, text)
	if err := s.Accept(context.Background(), hashOf(text), "admin"); err != nil {
		t.Fatal(err)
	}
	set, err := s.Current()
	if err != nil {
		t.Fatal(err)
	}
	other := rules.Caller{Profile: rules.ProfileLocal, Client: "client-b"}
	if got := rules.Decide(set, other, rules.Read, []rules.Target{{Kind: rules.TargetEntity, ID: "switch.x", InRegistry: true}}); got.Effect != rules.Deny {
		t.Fatalf("another local client: %s, want deny", got.Effect)
	}
	if _, _, err := rulestore.Check([]byte(strings.Replace(text, `"client":"client-a","client":null`, `"profile":[null]`, 1))); !errors.Is(err, rules.ErrInvalid) {
		t.Fatalf("a list holding null: %v, want ErrInvalid", err)
	}
}

// ruleText is a draft of one rule with the members given beside a subject
// and an effect.
func ruleText(members string) string {
	return `{"version":1,"rules":[{"id":"a","name":"A","enabled":true,` + members + `,"subject":{"all":true},"effect":"deny"}]}`
}

// An empty name names nobody. Read as no name it would make a rule for one
// client a rule for every local one, so neither a draft nor a stored set
// that holds one is used.
func TestAnEmptyNameOfAClientIsRefusedAndNotReadAsEveryClient(t *testing.T) {
	t.Parallel()
	for _, clients := range []string{`{"client":""}`, `{"profile":""}`, `{"client":"client-a","client":""}`} {
		text := ruleText(`"clients":` + clients + `,"classes":["read"]`)
		if _, _, err := rulestore.Check([]byte(text)); !errors.Is(err, rules.ErrInvalid) {
			t.Errorf("a draft with %s: %v, want ErrInvalid", clients, err)
		}
		s := openedWith(t, text)
		if err := s.Accept(context.Background(), hashOf(text), "admin"); !errors.Is(err, rules.ErrInvalid) {
			t.Errorf("a stored set with %s: %v, want ErrInvalid", clients, err)
		}
	}
}

// A kind of class no tool has is refused in a draft: a denial over it would
// deny nothing. A set stored with one stays in force.
func TestAnUnknownKindOfClassIsRefusedInADraftAndKeptInAStoredSet(t *testing.T) {
	t.Parallel()
	for _, class := range []string{"configure:automations", "system:updates"} {
		text := ruleText(`"classes":["` + class + `"]`)
		_, _, err := rulestore.Check([]byte(text))
		if !errors.Is(err, rules.ErrInvalid) || !strings.Contains(err.Error(), class) {
			t.Errorf("a draft over %s: %v, want ErrInvalid naming it", class, err)
		}
		if err := openedWith(t, text).Accept(context.Background(), hashOf(text), "admin"); err != nil {
			t.Errorf("a stored set over %s: %v", class, err)
		}
	}
	if _, _, err := rulestore.Check([]byte(ruleText(`"classes":["configure:automation","system:update"]`))); err != nil {
		t.Errorf("the kinds there are: %v", err)
	}
}

// A draft that repeats a key, or spells one in another case, shows less
// than the server would read: it is refused. A stored set is read as before.
func TestADraftThatRepeatsOrMisspellsAKeyIsRefused(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ text, says string }{
		"an exception twice": {ruleText(`"except":{"areas":["a"]},"except":{"labels":["l"]},"classes":["read"]`), `"except" twice`},
		"a list twice":       {ruleText(`"except":{"areas":["a"],"areas":["b"]},"classes":["read"]`), `"areas" twice`},
		"the rules twice":    {`{"version":1,"rules":[],"rules":[]}`, `"rules" twice`},
		"another case":       {ruleText(`"Except":{"areas":["a"]},"classes":["read"]`), `"Except"`},
		"another letter":     {ruleText("\"cla\u017f\u017fes\":[\"read\"]"), "is not a key"},
	} {
		if _, _, err := rulestore.Check([]byte(tc.text)); !errors.Is(err, rules.ErrInvalid) || !strings.Contains(err.Error(), tc.says) {
			t.Errorf("%s: %v, want ErrInvalid with %s", name, err, tc.says)
		}
		if err := openedWith(t, tc.text).Accept(context.Background(), hashOf(tc.text), "admin"); err != nil {
			t.Errorf("%s, stored: %v", name, err)
		}
	}
}

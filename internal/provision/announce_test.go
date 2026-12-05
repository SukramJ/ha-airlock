// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package provision_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/provision"
	"github.com/SukramJ/ha-airlock/internal/provision/provisiontest"
)

// record is one line of the audit log as the tests read it.
type record struct {
	Seq uint64 `json:"seq"`
	audit.Entry
}

// readRecords reads the audit file line by line, without verifying it.
func readRecords(t *testing.T, path string) []record {
	t.Helper()
	file, err := os.Open(path) //nolint:gosec // a test's own temporary file
	if err != nil {
		t.Fatalf("open audit log: %v", err)
	}
	defer func() { _ = file.Close() }()
	var out []record
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 1<<16), 1<<24)
	for scanner.Scan() {
		var line struct {
			Entry record `json:"entry"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &line); err != nil {
			t.Fatalf("decode audit line: %v", err)
		}
		out = append(out, line.Entry)
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("read audit log: %v", err)
	}
	return out
}

// refusing is an audit log that refuses every append from the n-th on
// (counted from 1) and hands the earlier ones to the log beneath.
type refusing struct {
	log *audit.Log
	n   int

	mu    sync.Mutex
	calls int
}

var errRefused = errors.New("the audit log refused for the test")

func (r *refusing) Append(ctx context.Context, entry audit.Entry) (audit.Receipt, error) {
	r.mu.Lock()
	r.calls++
	calls := r.calls
	r.mu.Unlock()
	if calls >= r.n {
		return audit.Receipt{}, errRefused
	}
	return r.log.Append(ctx, entry)
}

func TestEnsureCreatesNoUserWhenTheAnnouncementIsRefused(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		refuse  bool
		created int
	}{
		{name: "the log refuses the intent", refuse: true, created: 0},
		{name: "control: the log takes it", refuse: false, created: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h := provisiontest.NewHome(t)
			s := newSetup(t, h)
			if tc.refuse {
				s.cfg.Audit = &refusing{log: s.cfg.Audit.(*audit.Log), n: 1}
			}

			_, created, err := ensure(t, s.cfg)

			h.Mu.Lock()
			commands := strings.Join(h.ProxyCommands, ",")
			made := len(h.Created)
			h.Mu.Unlock()
			if made != tc.created {
				t.Fatalf("users created = %d, want %d; commands: %s", made, tc.created, commands)
			}
			if !tc.refuse {
				if err != nil || !created {
					t.Fatalf("ensure = %v, created %v", err, created)
				}
				return
			}
			if !errors.Is(err, errRefused) || created {
				t.Fatalf("ensure = %v, created %v; want the log's refusal", err, created)
			}
			if commands != "config/auth/list" {
				t.Fatalf("commands sent through the proxy = %q, want the list only", commands)
			}
			if _, statErr := os.Stat(s.cfg.CredentialPath); !errors.Is(statErr, os.ErrNotExist) {
				t.Fatalf("a credential file exists: %v", statErr)
			}
		})
	}
}

func TestEnsureAnnouncesTheUserItCreatesBeforeItCreatesIt(t *testing.T) {
	t.Parallel()
	h := provisiontest.NewHome(t)
	s := newSetup(t, h)
	var (
		mu       sync.Mutex
		atCreate []byte
	)
	h.Mu.Lock()
	h.OnProxy = func(command string) {
		if command == "config/auth/create" {
			// Read only: the test's checks run on its own goroutine.
			read, _ := os.ReadFile(s.auditPath)
			mu.Lock()
			atCreate = read
			mu.Unlock()
		}
	}
	h.Mu.Unlock()

	if _, _, err := ensure(t, s.cfg); err != nil {
		t.Fatalf("ensure: %v", err)
	}
	mu.Lock()
	raw := atCreate
	mu.Unlock()
	snapshot := filepath.Join(t.TempDir(), "at-create.jsonl")
	if err := os.WriteFile(snapshot, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	seen := readRecords(t, snapshot)

	if len(seen) != 1 {
		t.Fatalf("records when the user was created = %+v, want the intent alone", seen)
	}
	intent := seen[0]
	if intent.Phase != audit.PhaseIntent || intent.Event != "provisioning" || intent.Decision != "bootstrap" {
		t.Fatalf("record at the create = %+v, want the provisioning intent", intent)
	}
	h.Mu.Lock()
	sent := h.CreatedParams[0]
	h.Mu.Unlock()
	var announced, sentFields map[string]any
	if err := json.Unmarshal(intent.Arguments, &announced); err != nil {
		t.Fatalf("decode the intent's arguments: %v", err)
	}
	if err := json.Unmarshal(sent, &sentFields); err != nil {
		t.Fatalf("decode the parameters sent: %v", err)
	}
	sentFields["username"] = provision.Username
	if a, b := mustJSON(t, announced), mustJSON(t, sentFields); a != b {
		t.Fatalf("announced %s, sent %s (with the username)", a, b)
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	out, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	return string(out)
}

func TestEnsureRecordsWhatBecameOfTheUserAsTheOutcome(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		setup  func(*provisiontest.Home)
		result string
	}{
		{
			name:   "created",
			setup:  func(*provisiontest.Home) {},
			result: "created home assistant user " + newUserID,
		},
		{
			name:   "the login fails, the user is removed",
			setup:  func(h *provisiontest.Home) { h.LoginFails = true },
			result: "; the user " + newUserID + " it created was removed",
		},
		{
			name: "the login fails, the user cannot be removed",
			setup: func(h *provisiontest.Home) {
				h.LoginFails = true
				h.ProxyFail = map[string]string{"config/auth/delete": "unknown_error"}
			},
			result: "; the user " + newUserID + " it created was NOT removed: ",
		},
		{
			name:   "the creation fails",
			setup:  func(h *provisiontest.Home) { h.ProxyFail = map[string]string{"config/auth/create": "unknown_error"} },
			result: "failed: provision: create user: ",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h := provisiontest.NewHome(t)
			tc.setup(h)
			s := newSetup(t, h)

			_, _, err := ensure(t, s.cfg)

			summary, verifyErr := audit.VerifyFile(s.auditPath)
			if verifyErr != nil || len(summary.Open) != 0 {
				t.Fatalf("audit log: %+v, %v; want every intent closed", summary, verifyErr)
			}
			records := readRecords(t, s.auditPath)
			if len(records) != 2 {
				t.Fatalf("records = %+v, want the intent and its outcome", records)
			}
			outcome := records[1]
			if outcome.Intent != records[0].Seq || outcome.Phase != "" || outcome.Event != "provisioning" {
				t.Fatalf("outcome = %+v, want the outcome of intent %d", outcome, records[0].Seq)
			}
			if len(outcome.Arguments) != 0 {
				t.Fatalf("the outcome carries arguments: %s", outcome.Arguments)
			}
			if !strings.Contains(outcome.Result, tc.result) {
				t.Fatalf("outcome result = %q, want it to contain %q", outcome.Result, tc.result)
			}
			if failed := strings.HasPrefix(outcome.Result, "failed: "); failed != (err != nil) {
				t.Fatalf("outcome %q, ensure error %v", outcome.Result, err)
			}
			if err != nil && !strings.Contains(outcome.Result, err.Error()) {
				t.Fatalf("outcome %q does not say what ensure returned: %v", outcome.Result, err)
			}
		})
	}
}

func TestEnsureEndsTheStartWhenTheOutcomeIsRefused(t *testing.T) {
	t.Parallel()
	h := provisiontest.NewHome(t)
	s := newSetup(t, h)
	s.cfg.Audit = &refusing{log: s.cfg.Audit.(*audit.Log), n: 2}

	_, created, err := ensure(t, s.cfg)

	if !errors.Is(err, errRefused) || created {
		t.Fatalf("ensure = %v, created %v; want the log's refusal", err, created)
	}
	summary, verifyErr := audit.VerifyFile(s.auditPath)
	if verifyErr != nil || len(summary.Open) != 1 || summary.Open[0].Event != "provisioning" {
		t.Fatalf("audit log: %+v, %v; want the provisioning intent open", summary, verifyErr)
	}

	// The next start, once this process has let go of the log, closes it
	// as unknown.
	if err := s.cfg.Audit.(*refusing).log.Close(); err != nil {
		t.Fatalf("close audit log: %v", err)
	}
	next, err := audit.Open(s.auditPath)
	if err != nil {
		t.Fatalf("reopen audit log: %v", err)
	}
	defer func() { _ = next.Close() }()
	closed, err := next.CloseLeftOpen(context.Background())
	if err != nil || len(closed) != 1 || closed[0] != summary.Open[0].Seq {
		t.Fatalf("closed = %v, %v; want intent %d", closed, err, summary.Open[0].Seq)
	}
}

func TestEnsureRefusesWithoutAnAuditLog(t *testing.T) {
	t.Parallel()
	h := provisiontest.NewHome(t)
	s := newSetup(t, h)
	s.cfg.Audit = nil

	_, _, err := ensure(t, s.cfg)

	if !errors.Is(err, provision.ErrNoAuditLog) {
		t.Fatalf("ensure error = %v, want ErrNoAuditLog", err)
	}
	h.Mu.Lock()
	defer h.Mu.Unlock()
	if len(h.ProxyCommands) != 0 {
		t.Fatalf("commands sent through the proxy: %v", h.ProxyCommands)
	}
}

func TestARefusalBeforeTheUserIsCreatedStaysOneRecord(t *testing.T) {
	t.Parallel()
	h := provisiontest.NewHome(t)
	h.ExistingUsers = []string{provision.Username}
	s := newSetup(t, h)

	if _, _, err := ensure(t, s.cfg); !errors.Is(err, provision.ErrUserExists) {
		t.Fatalf("ensure error = %v, want ErrUserExists", err)
	}

	records := readRecords(t, s.auditPath)
	if len(records) != 1 || records[0].Phase != "" || records[0].Intent != 0 ||
		!strings.HasPrefix(records[0].Result, "failed: ") {
		t.Fatalf("records = %+v, want one failed record without a phase", records)
	}
}

func TestEnsureRefusesAUserOfItsNameWithoutALogin(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		names []string
		want  error
	}{
		{name: "a user named ha-airlock without a login", names: []string{"ha-airlock"}, want: provision.ErrUserExists},
		{name: "control: another user without a login", names: []string{"Kitchen tablet"}, want: nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h := provisiontest.NewHome(t)
			h.ExistingNames = tc.names
			s := newSetup(t, h)

			_, _, err := ensure(t, s.cfg)

			if !errors.Is(err, tc.want) || (tc.want == nil) != (err == nil) {
				t.Fatalf("ensure error = %v, want %v", err, tc.want)
			}
			h.Mu.Lock()
			defer h.Mu.Unlock()
			if want := map[bool]int{true: 0, false: 1}[tc.want != nil]; len(h.Created) != want {
				t.Fatalf("users created = %v, want %d", h.Created, want)
			}
		})
	}
}

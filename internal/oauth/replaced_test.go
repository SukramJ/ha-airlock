// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package oauth_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/oauth"
)

// refreshed refreshes and fails the test if that is refused.
func (f *fixture) refreshed(t *testing.T, token string) string {
	t.Helper()
	next, err := f.store.Refresh(t.Context(), token, clientID)
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	return next.RefreshToken
}

// Every refresh token a grant ever gave out and replaced ends it, however
// many replaced it since, also after a restart. The controls are the token in
// force and tokens nobody was given, among them ones made from a real one.
func TestAnyReplacedRefreshTokenPresentedAgainEndsTheGrant(t *testing.T) {
	t.Parallel()
	for _, reopened := range []bool{false, true} {
		for back := 1; back <= 5; back++ {
			f := newFixture(t)
			var given [6]string
			given[0] = f.tokens(t, "local").RefreshToken
			for i := range 5 {
				given[i+1] = f.refreshed(t, given[i])
			}
			if reopened {
				f.open(t)
			}
			if _, err := f.store.Refresh(t.Context(), given[5-back], clientID); !errors.Is(err, oauth.ErrInvalidGrant) {
				t.Errorf("%d back, reopened %t: %v, want invalid_grant", back, reopened, err)
			}
			if n := len(f.store.Grants()); n != 0 {
				t.Errorf("%d back, reopened %t: the grant still stands", back, reopened)
			}
			if !strings.Contains(f.auditText(t), "replaced refresh token presented again") {
				t.Errorf("%d back, reopened %t: the end is not on record", back, reopened)
			}
		}
	}
}

func TestATokenNobodyWasGivenEndsNoGrant(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	first := f.tokens(t, "local").RefreshToken
	other := f.tokens(t, "remote").RefreshToken
	current := f.refreshed(t, f.refreshed(t, first))
	half := len(first) / 2
	for _, made := range []string{"", ".", first[:half], first[half:], first + "x", "x" + first, first[:half] + other[half:], strings.Repeat("A", len(first))} {
		if _, err := f.store.Refresh(t.Context(), made, clientID); !errors.Is(err, oauth.ErrInvalidGrant) {
			t.Errorf("%q: %v, want invalid_grant", made, err)
		}
	}
	if n := len(f.store.Grants()); n != 2 {
		t.Fatalf("%d grants stand, want both", n)
	}
	f.refreshed(t, current)
	f.refreshed(t, other)
}

// The file of a version that gave out other refresh tokens is read, and its
// token in force goes on working; from then on the grant is like a new one.
// That version in turn finds the fields it knows. What the grants take up
// does not grow with the number of tokens given out.
func TestGrantsOfAnotherVersionAreRead(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	path := filepath.Join(f.dir, "grants.json")
	current := f.tokens(t, "local").RefreshToken

	// known are the fields an earlier version reads and writes.
	type known struct {
		ID           string `json:"id"`
		ClientID     string `json:"client_id"`
		ClientName   string `json:"client_name"`
		Profile      string `json:"profile"`
		Resource     string `json:"resource"`
		ApprovedBy   string `json:"approved_by"`
		CreatedAt    string `json:"created_at"`
		LastUsed     string `json:"last_used"`
		RefreshHash  string `json:"refresh_hash"`
		PreviousHash string `json:"previous_hash,omitempty"`
	}
	stored, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var grants []known
	if err := json.Unmarshal(stored, &grants); err != nil || len(grants) != 1 || grants[0].RefreshHash == "" {
		t.Fatalf("an earlier version reads %+v, %v", grants, err)
	}
	earlier, err := json.Marshal(grants)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, earlier, 0o600); err != nil {
		t.Fatal(err)
	}
	f.open(t)

	first := f.refreshed(t, current)
	second := f.refreshed(t, first)
	size := func() int {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		return int(info.Size())
	}
	before, last := size(), second
	for range 20 {
		f.clock.Advance(time.Minute)
		last = f.refreshed(t, last)
	}
	if after := size(); after != before {
		t.Errorf("the file grew from %d to %d bytes with the tokens given out", before, after)
	}
	if _, err := f.store.Refresh(t.Context(), first, clientID); !errors.Is(err, oauth.ErrInvalidGrant) || len(f.store.Grants()) != 0 {
		t.Errorf("a replaced token of the grant: %v, %d grants stand", err, len(f.store.Grants()))
	}
}

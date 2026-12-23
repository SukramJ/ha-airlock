// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package oauth_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/oauth"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// A grant whose revocation is on record is not loaded again from a file
// that still holds it, and the file is brought to the record. The
// control: the grant beside it, of the same client, is loaded.
func TestAGrantRevokedOnRecordIsNotLoadedAgain(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	for _, profile := range []string{rules.ProfileLocal, rules.ProfileRemote} {
		code := f.approvedCode(t, profile)
		if _, err := f.store.Exchange(context.Background(), code, clientID, redirectURI, resource, verifier); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(f.dir, "grants.json")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// One list: two grants of one instant have no order between two.
	grants := f.store.Grants()
	ended, kept := grants[0].ID, grants[1].ID
	if err := f.store.Revoke(context.Background(), ended, "user x"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, before, 0o600); err != nil {
		t.Fatal(err)
	}

	f.open(t)

	if got := f.store.Grants(); len(got) != 1 || got[0].ID != kept {
		t.Fatalf("loaded %+v, want only %s", got, kept)
	}
	if after, err := os.ReadFile(path); err != nil || strings.Contains(string(after), ended) {
		t.Errorf("the file still holds the revoked grant: %v", err)
	}
}

// A revocation that cannot be stored ends the grant at once and says so.
// The control is the same store on a folder that takes the write.
func TestARevocationThatCannotBeStoredSaysSo(t *testing.T) {
	t.Parallel()
	for name, stored := range map[string]bool{"stored": true, "not stored": false} {
		f := newFixture(t)
		tokens, err := f.store.Exchange(context.Background(), f.approvedCode(t, rules.ProfileLocal), clientID, redirectURI, resource, verifier)
		if err != nil {
			t.Fatal(err)
		}
		if !stored {
			// A folder under the file's name: no write can replace it.
			path := filepath.Join(f.dir, "grants.json")
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Join(path, "x"), 0o700); err != nil {
				t.Fatal(err)
			}
		}
		if err := f.store.Revoke(context.Background(), f.store.Grants()[0].ID, "user x"); (err == nil) != stored {
			t.Errorf("%s: Revoke: %v", name, err)
		}
		if _, err := f.store.Verify(tokens.AccessToken); !errors.Is(err, oauth.ErrInvalidToken) {
			t.Errorf("%s: the token still stands: %v", name, err)
		}
	}
}

// failing is a log whose Append fails from the call numbered on.
type failing struct {
	oauth.Log
	from, calls int
}

func (l *failing) Append(ctx context.Context, e audit.Entry) (audit.Receipt, error) {
	l.calls++
	if l.calls >= l.from {
		return audit.Receipt{}, errors.New("no space left on device")
	}
	return l.Log.Append(ctx, e)
}

// EndAll drops no grant from the file before every one is on record: a
// start cut short in between would leave an end nobody recorded. The next
// start ends them all, and a refresh token of the backup is refused.
func TestEndAllStoresNothingBeforeEveryEndIsRecorded(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	var tokens oauth.Tokens
	for _, profile := range []string{rules.ProfileLocal, rules.ProfileRemote} {
		var err error
		if tokens, err = f.store.Exchange(context.Background(), f.approvedCode(t, profile), clientID, redirectURI, resource, verifier); err != nil {
			t.Fatal(err)
		}
	}
	grants := f.store.Grants()
	path := filepath.Join(f.dir, "grants.json")
	holds := func() (n int) {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, g := range grants {
			if strings.Contains(string(data), g.ID) {
				n++
			}
		}
		return n
	}
	if err := oauth.EndAll(context.Background(), path, &failing{Log: f.auditLog, from: 2}, "ended"); err == nil || holds() != 2 {
		t.Fatalf("a record failed: %v, the file holds %d grants, want 2", err, holds())
	}
	if err := oauth.EndAll(context.Background(), path, f.auditLog, "ended"); err != nil || holds() != 0 {
		t.Fatalf("EndAll: %v, the file holds %d grants", err, holds())
	}
	f.open(t)
	if _, err := f.store.Refresh(context.Background(), tokens.RefreshToken, clientID); !errors.Is(err, oauth.ErrInvalidGrant) {
		t.Errorf("a refresh token of an ended grant: %v, want ErrInvalidGrant", err)
	}
}

// RevokeClient ends every grant of the client and the approvals it has not
// collected; the control is a request that no administrator decided.
func TestRevokeClientEndsWhatTheClientHasNotCollected(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	if _, err := f.store.Exchange(context.Background(), f.approvedCode(t, rules.ProfileLocal), clientID, redirectURI, resource, verifier); err != nil {
		t.Fatal(err)
	}
	code := f.approvedCode(t, rules.ProfileRemote)
	var parked [2]oauth.Pending
	for i := range parked {
		var err error
		if parked[i], err = f.store.Park(request()); err != nil {
			t.Fatal(err)
		}
	}
	undecided, approved := parked[0], parked[1]
	if err := f.store.Decide(context.Background(), approved.UserCode, true, rules.ProfileLocal, admin); err != nil {
		t.Fatal(err)
	}

	if err := f.store.RevokeClient(context.Background(), clientID, "ended"); err != nil {
		t.Fatal(err)
	}

	if got := f.store.Grants(); len(got) != 0 {
		t.Errorf("grants left: %+v", got)
	}
	if _, err := f.store.Exchange(context.Background(), code, clientID, redirectURI, resource, verifier); !errors.Is(err, oauth.ErrInvalidGrant) {
		t.Errorf("the code still stands: %v", err)
	}
	if _, _, err := f.store.Collect(approved.ID); !errors.Is(err, oauth.ErrUnknownRequest) {
		t.Errorf("the approved request still stands: %v", err)
	}
	if _, _, err := f.store.Collect(undecided.ID); err != nil {
		t.Errorf("the undecided request is gone: %v", err)
	}
}

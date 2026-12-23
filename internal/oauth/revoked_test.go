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
	ended, kept := f.store.Grants()[0].ID, f.store.Grants()[1].ID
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

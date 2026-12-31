// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package oauth_test

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/oauth"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// recorded are the records of the event, with the grant each names.
func (f *fixture) recorded(t *testing.T, event string) (records []audit.Record, grants []string) {
	t.Helper()
	page, err := f.auditLog.Read(t.Context(), 0, 100, audit.Filter{})
	if err != nil {
		t.Fatal(err)
	}
	for i := range page.Records {
		r := &page.Records[i]
		if r.Event != event {
			continue
		}
		var named struct {
			Grant string `json:"grant"`
		}
		if err := json.Unmarshal(r.Arguments, &named); err != nil {
			t.Fatalf("arguments of %s: %v", event, err)
		}
		records, grants = append(records, *r), append(grants, named.Grant)
	}
	return records, grants
}

// The audit log names each grant when it is issued and when it ends unused,
// so that what a later record names can be found.
func TestAGrantIsOnRecordFromItsIssueToItsEnd(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.tokens(t, rules.ProfileRemote)
	id := f.store.Grants()[0].ID

	issued, named := f.recorded(t, oauth.EventIssued)
	if len(issued) != 1 || named[0] != id || issued[0].Client != clientID || issued[0].Approver != admin || issued[0].Decision != "profile remote" {
		t.Fatalf("issue on record: %+v naming %v, want grant %s", issued, named, id)
	}
	f.clock.Advance(oauth.RefreshIdle)
	if n := len(f.store.Grants()); n != 1 {
		t.Fatalf("%d grants at the end of the time, want 1", n)
	}
	f.clock.Advance(time.Second)
	if n := len(f.store.Grants()); n != 0 {
		t.Fatalf("%d grants after it, want none", n)
	}
	_ = f.store.Grants()
	ended, named := f.recorded(t, oauth.EventRevoked)
	if len(ended) != 1 || named[0] != id || ended[0].Result != "ended: not used for 30 days" {
		t.Fatalf("end on record: %+v naming %v, want one of grant %s", ended, named, id)
	}
}

// refusingLog is a log that refuses the events it names.
type refusingLog struct {
	oauth.Log
	refuse map[string]bool
}

func (l *refusingLog) Append(ctx context.Context, e audit.Entry) (audit.Receipt, error) {
	if l.refuse[e.Event] {
		return audit.Receipt{}, errors.New("disk full")
	}
	return l.Log.Append(ctx, e)
}

func TestAGrantWhoseIssueCannotBeRecordedIsNotIssued(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	log := &refusingLog{f.auditLog, map[string]bool{oauth.EventIssued: true}}
	store, err := oauth.Open(t.Context(), filepath.Join(f.dir, "grants.json"), log)
	if err != nil {
		t.Fatal(err)
	}
	store.SetClock(f.clock.Now)
	f.store = store
	if tokens, err := f.store.Exchange(t.Context(), f.approvedCode(t, rules.ProfileLocal), clientID, redirectURI, resource, verifier); err == nil || tokens.AccessToken != "" {
		t.Fatalf("exchange: %+v, %v; want an error and no token", tokens, err)
	}
	if n := len(f.store.Grants()); n != 0 {
		t.Fatalf("%d grants, want none", n)
	}
}

// An unused grant whose end cannot be recorded lets nobody in, and its end
// is recorded once it can be.
func TestAnUnusedGrantIsRecordedOnceTheLogTakesIt(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	log := &refusingLog{f.auditLog, map[string]bool{oauth.EventRevoked: true}}
	store, err := oauth.Open(t.Context(), filepath.Join(f.dir, "grants.json"), log)
	if err != nil {
		t.Fatal(err)
	}
	store.SetClock(f.clock.Now)
	store.Serve(resource)
	f.store = store
	tokens := f.tokens(t, rules.ProfileLocal)
	f.clock.Advance(oauth.RefreshIdle + time.Second)
	if _, err := f.store.Refresh(t.Context(), tokens.RefreshToken, clientID); !errors.Is(err, oauth.ErrInvalidGrant) {
		t.Fatalf("refresh of an unused grant: %v", err)
	}
	log.refuse = nil
	if n := len(f.store.Grants()); n != 0 {
		t.Fatalf("%d grants, want none", n)
	}
	if ended, _ := f.recorded(t, oauth.EventRevoked); len(ended) != 1 {
		t.Fatalf("ends on record: %+v, want one", ended)
	}
}

// A grant is for the address it was approved for. Under another one its
// tokens are refused; under the first they go on working.
func TestAGrantForAnotherAddressIsRefused(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	tokens := f.tokens(t, rules.ProfileLocal)
	for _, other := range []string{"https://moved.example/mcp", "https://airlock.example:8443/mcp", "https://airlock.example/other", ""} {
		f.store.Serve(other)
		if _, err := f.store.Verify(tokens.AccessToken); !errors.Is(err, oauth.ErrInvalidToken) {
			t.Errorf("%q: verify: %v, want ErrInvalidToken", other, err)
		}
		if _, err := f.store.Refresh(t.Context(), tokens.RefreshToken, clientID); !errors.Is(err, oauth.ErrInvalidGrant) {
			t.Errorf("%q: refresh: %v, want invalid_grant", other, err)
		}
	}
	for _, same := range []string{"https://Airlock.Example/mcp", "https://airlock.example:443/mcp", resource} {
		f.store.Serve(same)
		if _, err := f.store.Verify(tokens.AccessToken); err != nil {
			t.Errorf("%q: verify: %v", same, err)
		}
	}
	if _, err := f.store.Refresh(t.Context(), tokens.RefreshToken, clientID); err != nil {
		t.Errorf("refresh under the first address: %v", err)
	}
}

// A refresh ends the access tokens before it after a short while, in which a
// request already sent with one is still answered.
func TestARefreshEndsTheEarlierAccessTokens(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	first := f.tokens(t, rules.ProfileLocal)
	second, err := f.store.Refresh(t.Context(), first.RefreshToken, clientID)
	if err != nil {
		t.Fatal(err)
	}
	f.clock.Advance(oauth.AccessGrace)
	if _, err := f.store.Verify(first.AccessToken); err != nil {
		t.Errorf("the earlier token within the while: %v", err)
	}
	f.clock.Advance(time.Second)
	if _, err := f.store.Verify(first.AccessToken); !errors.Is(err, oauth.ErrInvalidToken) {
		t.Errorf("the earlier token after it: %v, want ErrInvalidToken", err)
	}
	if _, err := f.store.Verify(second.AccessToken); err != nil {
		t.Errorf("the new token: %v", err)
	}
}

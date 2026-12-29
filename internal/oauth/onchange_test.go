// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package oauth_test

import (
	"context"
	"slices"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/rules"
)

// Every way a client's access is given or taken is told, and a renewal, which
// changes nothing of it, is not.
func TestAChangedAccessIsTold(t *testing.T) {
	t.Parallel()
	issued := []string{clientID + " " + rules.ProfileRemote}
	revoked := append(slices.Clone(issued), clientID+" ")
	for name, c := range map[string]struct {
		then func(t *testing.T, f *fixture, refresh string)
		want []string
	}{
		"issued": {func(*testing.T, *fixture, string) {}, issued},
		"renewed": {func(t *testing.T, f *fixture, refresh string) {
			t.Helper()
			if _, err := f.store.Refresh(t.Context(), refresh, clientID); err != nil {
				t.Fatal(err)
			}
		}, issued},
		"revoked": {func(t *testing.T, f *fixture, _ string) {
			t.Helper()
			if err := f.store.Revoke(t.Context(), f.store.Grants()[0].ID, admin); err != nil {
				t.Fatal(err)
			}
		}, revoked},
		"a replaced token used again": {func(t *testing.T, f *fixture, refresh string) {
			t.Helper()
			if _, err := f.store.Refresh(t.Context(), refresh, clientID); err != nil {
				t.Fatal(err)
			}
			if _, err := f.store.Refresh(t.Context(), refresh, clientID); err == nil {
				t.Fatal("the replaced token is taken")
			}
		}, revoked},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			var told []string
			f.store.OnChange(func(_ context.Context, client, profile string) { told = append(told, client+" "+profile) })
			c.then(t, f, f.tokens(t, rules.ProfileRemote).RefreshToken)
			if !slices.Equal(told, c.want) {
				t.Errorf("told %q, want %q", told, c.want)
			}
		})
	}
}

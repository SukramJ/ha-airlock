// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import "testing"

// Every noun the catalogue puts into an approval sentence can be said in
// every language the page speaks: a missing German word would leave the
// administrator a sentence with a gap.
func TestEveryDeclaredNounIsSaidInEveryLanguage(t *testing.T) {
	t.Parallel()
	for _, d := range helperDomains() {
		if !d.noun.Complete() {
			t.Errorf("helper %s: noun %+v", d.domain, d.noun)
		}
	}
	for _, r := range []registry{areaRegistry, labelRegistry} {
		if !r.noun.Complete() {
			t.Errorf("registry %s: noun %+v", r.command, r.noun)
		}
	}
	if !entityNoun().Complete() {
		t.Errorf("entity registry: noun %+v", entityNoun())
	}
}

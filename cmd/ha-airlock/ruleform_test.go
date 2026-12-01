// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"os"
	"path/filepath"
	"testing"
)

// The rule form's fixtures (web/test/fixtures, guard W4a on the page's
// side) are read by the server as the page sends them: the text the form
// reads and the text it writes back check to one rule set, and a key the
// form keeps without knowing it is refused by the server rather than
// dropped. The control is the unknown-key fixture, which differs from the
// first by that key only in what the engine would read.
func TestFormFixturesCheckToTheSameRuleSet(t *testing.T) {
	t.Parallel()
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join("..", "..", "web", "test", "fixtures", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	r := startServer(t, "")
	base := r.ruleSet(t).Hash

	in, out := r.checkRules(t, base, read("form-in.json")), r.checkRules(t, base, read("form-out.json"))
	if !in.Valid || !out.Valid || in.Hash == "" || in.Hash != out.Hash || in.Count != 2 {
		t.Errorf("read %v %q, written %v %q, %d rules; want both valid with one hash over 2 rules", in.Valid, in.Hash, out.Valid, out.Hash, in.Count)
	}
	if unknown := r.checkRules(t, base, read("form-unknown.json")); unknown.Valid {
		t.Errorf("a key the engine does not know was accepted: %+v", unknown)
	}
}

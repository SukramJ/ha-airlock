// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package repoguard_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/hafiles"
)

func readRepoFile(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(moduleRoot(t), name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// supervisorProfileLine is the Supervisor's match for a profile's name, line
// by line from the start (supervisor/utils/apparmor.py:11, :24-27
// @0097bc7): a second name refuses the file, and with it the install
// (:38-42; apps/app.py:1485-1517).
var supervisorProfileLine = regexp.MustCompile(`^profile ([^ ]+).*$`)

// TestAppArmorProfileHasOneTopLevelProfile holds apparmor.txt to what the
// Supervisor loads: one top-level profile; the helper's profile is nested,
// indented, so the Supervisor does not count it.
func TestAppArmorProfileHasOneTopLevelProfile(t *testing.T) {
	t.Parallel()
	var names []string
	for line := range strings.Lines(readRepoFile(t, "addon/apparmor.txt")) {
		if m := supervisorProfileLine.FindStringSubmatch(strings.TrimRight(line, "\n")); m != nil {
			names = append(names, m[1])
		}
	}
	if len(names) != 1 {
		t.Fatalf("apparmor.txt has %d top-level profiles %v, the Supervisor loads exactly one", len(names), names)
	}
}

// profileRules are the lines apparmor.txt must hold: the floor of
// internal/hafiles under the process, and the move of the helper, at the
// path the server runs, into the one profile that reads a secrets.yaml
// (ADR 0020, decision 4).
var profileRules = []string{
	"deny /homeassistant/** wlk,",
	"deny /homeassistant/**[sS][eE][cC][rR][eE][tT]* rwlkmx,",
	"deny /homeassistant/**[sS][eE][cC][rR][eE][tT]*/{,**} rwlkmx,",
	"deny /homeassistant/.storage/{,**} rwlkmx,",
	"deny /app/** wlk,",
	hafiles.HelperPath + " cx -> secrets_scan,",
	"profile secrets_scan flags=(attach_disconnected,mediate_deleted) {",
	hafiles.HelperPath + " mr,",
	"/homeassistant/{,**/}secrets.yaml r,",
}

// TestAppArmorProfileNamesTheHelperTheImageShips holds the profile, the
// image and the server to one path for the helper: the profile moves an
// exec of hafiles.HelperPath into secrets_scan, the Dockerfile puts the
// helper there, and main runs it from there. A helper elsewhere would run
// under the server's profile and find no secrets.yaml it may read.
func TestAppArmorProfileNamesTheHelperTheImageShips(t *testing.T) {
	t.Parallel()
	profile := readRepoFile(t, "addon/apparmor.txt")
	lines := map[string]bool{}
	for line := range strings.Lines(profile) {
		lines[strings.TrimSpace(line)] = true
	}
	for _, rule := range profileRules {
		if !lines[rule] {
			t.Errorf("apparmor.txt lacks the line %q", rule)
		}
	}
	if !strings.Contains(readRepoFile(t, "Dockerfile"), "COPY --from=builder /out/ha-airlock-secrets "+hafiles.HelperPath+"\n") {
		t.Errorf("the Dockerfile does not put the helper at %s", hafiles.HelperPath)
	}
	if !strings.Contains(readRepoFile(t, "cmd/ha-airlock/main.go"), "secretsHelper: hafiles.HelperPath,") {
		t.Errorf("main does not run the helper from hafiles.HelperPath")
	}
}

// TestSecretsHelperImportsOnlyTheStandardLibrary keeps the program that
// may read a secrets.yaml small enough to read whole: the standard library
// and internal/hafiles, which itself imports only the standard library.
func TestSecretsHelperImportsOnlyTheStandardLibrary(t *testing.T) {
	t.Parallel()
	root := moduleRoot(t)
	for _, dir := range []string{"cmd/ha-airlock-secrets", "internal/hafiles"} {
		entries, err := os.ReadDir(filepath.Join(root, dir))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
				continue
			}
			f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(root, dir, e.Name()), nil, parser.ImportsOnly)
			if err != nil {
				t.Fatal(err)
			}
			for _, imp := range f.Imports {
				p, _ := strconv.Unquote(imp.Path.Value)
				if p == "github.com/SukramJ/ha-airlock/internal/hafiles" && dir == "cmd/ha-airlock-secrets" {
					continue
				}
				if first, _, _ := strings.Cut(p, "/"); strings.Contains(first, ".") {
					t.Errorf("%s/%s imports %s: the helper's code takes the standard library only", dir, e.Name(), p)
				}
			}
		}
	}
}

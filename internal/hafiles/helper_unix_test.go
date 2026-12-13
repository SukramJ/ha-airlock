// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

//go:build unix

package hafiles_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/hafiles"
)

// helperScript writes a shell script that stands in for the helper. A
// child process writes it, never this one: a file this process holds open
// for writing is inherited by every process a parallel test forks until
// that one execs, and running the script then fails with ETXTBSY, which
// the server rightly refuses as a search that failed.
func helperScript(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "helper")
	cmd := exec.CommandContext(t.Context(), "/bin/sh", "-c", `cat > "$0" && chmod 755 "$0"`, p)
	cmd.Stdin = strings.NewReader("#!/bin/sh\n" + body + "\n")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("write the helper: %v: %s", err, out)
	}
	return p
}

// A read passes only where the helper answers exactly "none": every other
// answer, a failed or missing helper and one that does not end refuse it
// (ADR 0021, fail closed). The first two cases are the controls: the same
// folder reads, and an include is told as such.
func TestReadRefusesUnlessTheHelperSaysNone(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, body string
		want       string // "" reads
	}{
		{"none", `printf 'none\n'`, ""},
		{"includes", `printf 'includes\n'`, hafiles.ReasonIncludes},
		{"kind", `printf 'kind\n'`, hafiles.ReasonSecretsKind},
		{"search", `printf 'search\n'`, hafiles.ReasonSearch},
		{"exit 1", `printf 'none\n'; exit 1`, hafiles.ReasonSearch},
		{"unknown word", `printf 'fine\n'`, hafiles.ReasonSearch},
		{"no newline", `printf 'none'`, hafiles.ReasonSearch},
		{"empty", `:`, hafiles.ReasonSearch},
		{"two lines", `printf 'none\nnone\n'`, hafiles.ReasonSearch},
		{"too long", `printf '%0100d\n' 0`, hafiles.ReasonSearch},
		{"missing", "", hafiles.ReasonSearch},
		{"does not end", `PATH=/usr/bin:/bin sleep 30; printf 'none\n'`, hafiles.ReasonSearch},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "a.yaml"), []byte("a: 1\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			helper := filepath.Join(dir, "no-such-helper")
			if tc.body != "" {
				helper = helperScript(t, tc.body)
			}
			root, err := hafiles.Open(dir, hafiles.Helper(helper))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = root.Close() })
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancel()
			start := time.Now()
			f, err := root.Read(ctx, "a.yaml")
			if tc.want == "" {
				if err != nil || string(f.Data) != "a: 1\n" {
					t.Fatalf("not read: %v", err)
				}
				return
			}
			refusedFor(t, err, tc.want)
			if d := time.Since(start); d > 10*time.Second {
				t.Fatalf("the refusal took %v: a helper that does not end was waited for", d)
			}
		})
	}
}

// The helper runs in the folder, with no argument and no environment: the
// server's environment holds the Supervisor's token. The stand-in answers
// "none" only then; the control is the stand-in that answers "none"
// always, above.
func TestHelperGetsNoArgumentsAndNoEnvironment(t *testing.T) {
	t.Setenv("HA_AIRLOCK_TEST_TOKEN", "must-not-reach-the-helper")
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.yaml"), []byte("a: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	helper := helperScript(t, `[ $# -eq 0 ] && [ -z "${HA_AIRLOCK_TEST_TOKEN+set}" ] && [ "$(pwd -P)" = "`+mustReal(t, dir)+`" ] && printf 'none\n'`)
	root, err := hafiles.Open(dir, hafiles.Helper(helper))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	if _, err := root.Read(t.Context(), "a.yaml"); err != nil {
		t.Fatalf("the helper got arguments, an environment or another folder: %v", err)
	}
}

func mustReal(t *testing.T, p string) string {
	t.Helper()
	r, err := filepath.EvalSymlinks(p)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// Without a Scanner nothing is read: a server that names no helper fails
// closed.
func TestReadWithoutAScannerRefuses(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.yaml"), []byte("a: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	root, err := hafiles.Open(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	_, err = root.Read(t.Context(), "a.yaml")
	refusedFor(t, err, hafiles.ReasonSearch)
}

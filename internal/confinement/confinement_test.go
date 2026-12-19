// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package confinement_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/confinement"
)

func labelFile(t *testing.T, text string) string {
	t.Helper()
	name := filepath.Join(t.TempDir(), "current")
	if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return name
}

// Only the App's own profile in enforce mode is enforced; another profile
// in enforce mode (Docker's default, where the host refused the App's),
// an unreadable label, an unconfined process, a profile in complain mode
// and a process that does not know its profile's name are not.
func TestOnlyAProfileInEnforceModeIsEnforced(t *testing.T) {
	t.Parallel()
	missing := filepath.Join(t.TempDir(), "missing")
	for _, c := range []struct {
		name    string
		files   []string
		profile string
		want    confinement.State
	}{
		{"docker's default", []string{labelFile(t, "docker-default (enforce)\n")}, "", confinement.State{Label: "docker-default (enforce)"}},
		{"no name known", []string{labelFile(t, "ha_airlock (enforce)\n")}, "-", confinement.State{Label: "ha_airlock (enforce)"}},
		{"enforce", []string{labelFile(t, "ha_airlock (enforce)\n")}, "", confinement.State{Label: "ha_airlock (enforce)", Enforced: true}},
		{"complain", []string{labelFile(t, "ha_airlock (complain)\n")}, "", confinement.State{Label: "ha_airlock (complain)"}},
		{"unconfined", []string{labelFile(t, "unconfined\x00")}, "", confinement.State{Label: "unconfined"}},
		{"the second file", []string{missing, labelFile(t, "ha_airlock (enforce)")}, "", confinement.State{Label: "ha_airlock (enforce)", Enforced: true}},
		{"an empty file, then none", []string{labelFile(t, ""), missing}, "", confinement.State{}},
		{"no file", nil, "", confinement.State{}},
	} {
		profile := c.profile
		switch profile {
		case "":
			profile = "ha_airlock"
		case "-":
			profile = ""
		}
		if got := confinement.Read(c.files, profile); got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
}

// The attempts tell an allowed call from a denied one: as a user without
// privilege, writing and executing in a folder of one's own is allowed,
// writing in a folder without write permission and reading a file
// without read permission are denied. The attempts that need a capability
// are denied too. What a confinement denies is measured in the App
// (ADR 0038); this test holds the telling apart.
func TestAttemptsTellAllowedFromDenied(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root is allowed what the denials below need refused")
	}
	locked := t.TempDir()
	passwd := filepath.Join(locked, "passwd")
	if err := os.WriteFile(passwd, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(passwd, 0); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o700) })
	data := t.TempDir()

	got := confinement.Try(confinement.Places{Data: data, Root: locked, Temp: data, Passwd: passwd})

	want := []confinement.Outcome{
		confinement.Allowed, confinement.Allowed, confinement.Denied, confinement.Denied,
		confinement.Allowed, confinement.Denied, confinement.Denied, confinement.Denied,
	}
	if len(got) != len(want) {
		t.Fatalf("%d attempts, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i].Outcome != want[i] {
			t.Errorf("%s: %s (%s), want %s", got[i].Name, got[i].Outcome, got[i].Error, want[i])
		}
	}
	if left, _ := os.ReadDir(data); len(left) != 0 {
		t.Errorf("the attempts left %d files behind", len(left))
	}
}

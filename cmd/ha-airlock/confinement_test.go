// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/confinement"
	"github.com/SukramJ/ha-airlock/internal/panel"
	"github.com/SukramJ/ha-airlock/internal/provision/provisiontest"
)

// The server as main builds it reads its AppArmor label at start, and the
// sidebar page's status carries it; where the profile is not in enforce
// mode, or no label can be read, the status carries a notice that says so
// (ADR 0038). The control: under the profile in enforce mode there is no
// such notice.
func TestServedStatusNamesTheConfinement(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, label string
		enforced    bool
		noticed     string
	}{
		{name: "enforce", label: provisiontest.AppSlug + " (enforce)", enforced: true},
		{name: "complain", label: provisiontest.AppSlug + " (complain)", noticed: provisiontest.AppSlug + " (complain)"},
		{name: "docker's default", label: "docker-default (enforce)", noticed: "docker-default (enforce)"},
		{name: "unconfined", label: "unconfined", noticed: "unconfined"},
		{name: "unknown", noticed: "unknown"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			files := []string{filepath.Join(t.TempDir(), "missing")}
			if c.label != "" {
				files[0] = filepath.Join(t.TempDir(), "current")
				if err := os.WriteFile(files[0], []byte(c.label+"\n"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			r := startServerIn(t, `{"public_url":"`+publicURL+`"}`, func(env *environment) { env.confinementFiles = files })

			got := r.apiRequest(t, http.MethodGet, "/api/v1/status", "admin-user-id", "system-admin", r.pageToken(t))
			var status struct {
				Confinement confinement.State `json:"confinement"`
				Notices     []panel.Notice    `json:"notices"`
			}
			if err := json.Unmarshal([]byte(got.body), &status); err != nil {
				t.Fatalf("status %d: %v: %s", got.status, err, got.body)
			}
			if status.Confinement != (confinement.State{Label: c.label, Enforced: c.enforced}) {
				t.Errorf("confinement %+v, want label %q, enforced %t", status.Confinement, c.label, c.enforced)
			}
			noticed := slices.IndexFunc(status.Notices, func(n panel.Notice) bool { return n.Key == panel.KeyNoticeNotConfined })
			switch {
			case c.noticed == "" && noticed >= 0:
				t.Errorf("a notice under the profile in force: %v", status.Notices)
			case c.noticed != "" && (noticed < 0 || status.Notices[noticed].Params["label"] != c.noticed):
				t.Errorf("notices %v, want one naming %q", status.Notices, c.noticed)
			}
		})
	}
}

// "probe confinement" prints the label and one line per attempt, made
// where the environment says.
func TestConfinementProbePrintsTheLabelAndEveryAttempt(t *testing.T) {
	t.Parallel()
	label := filepath.Join(t.TempDir(), "current")
	if err := os.WriteFile(label, []byte("ha_airlock (enforce)\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	status := filepath.Join(t.TempDir(), "status")
	if err := os.WriteFile(status, []byte("Name:\tha-airlock\nCapInh:\t0000000000000000\nCapEff:\t00000000a80425fb\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	env := environment{
		statusFile:       status,
		confinementFiles: []string{label},
		probePlaces:      confinement.Places{Data: dir, Root: dir, Temp: dir, Passwd: label},
	}
	var out bytes.Buffer

	if code := run(context.Background(), []string{"probe", "confinement"}, env, &out); code != exitOK {
		t.Fatalf("exit %d: %s", code, out.String())
	}
	lines := bufio.NewScanner(&out)
	var state confinement.State
	if !lines.Scan() || json.Unmarshal(lines.Bytes(), &state) != nil || state.Label != "ha_airlock (enforce)" || state.Enforced {
		t.Fatalf("the first line is not the label, unattributed without the Supervisor: %q", lines.Text())
	}
	var caps map[string]string
	if !lines.Scan() || json.Unmarshal(lines.Bytes(), &caps) != nil || caps["capabilities_effective"] != "00000000a80425fb" {
		t.Fatalf("the second line is not the effective capabilities: %q", lines.Text())
	}
	n := 0
	for lines.Scan() {
		var a confinement.Attempt
		if err := json.Unmarshal(lines.Bytes(), &a); err != nil || a.Name == "" || a.Outcome == "" {
			t.Fatalf("not an attempt: %q", lines.Text())
		}
		n++
	}
	if n != 8 {
		t.Fatalf("%d attempts, want 8", n)
	}
}

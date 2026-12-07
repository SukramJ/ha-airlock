// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/provision/provisiontest"
	"github.com/SukramJ/ha-airlock/internal/supervisor"
)

// overSocket is the environment of a container the Supervisor gave only
// its socket: no token, and a host no resolver knows, so that nothing can
// reach the Supervisor over TCP.
func overSocket(t *testing.T, home *provisiontest.Home) supervisor.API {
	t.Helper()
	return supervisor.API{URL: "http://supervisor.invalid", Socket: home.SupervisorSocket(t)}
}

// Provisioning, built the way main builds it, reaches the Supervisor and
// its proxy to Core over the socket alone.
func TestProvisionReachesTheSupervisorOverItsSocket(t *testing.T) {
	t.Parallel()
	home := provisiontest.NewHome(t)
	env := environment{supervisorAPI: overSocket(t, home), coreHost: "127.0.0.1", dataDir: t.TempDir()}
	var out bytes.Buffer

	if code := run(context.Background(), []string{"provision"}, env, &out); code != exitOK {
		t.Fatalf("exit code = %d, want %d; log:\n%s", code, exitOK, out.String())
	}
	home.Mu.Lock()
	defer home.Mu.Unlock()
	if len(home.Created) != 1 || len(home.ProxyCommands) == 0 {
		t.Fatalf("created %v over proxy commands %v", home.Created, home.ProxyCommands)
	}
}

// The server, built the way main builds it, starts over the socket alone
// and reads the App's slug there: without it no entity would be
// controlled.
func TestTheServerReachesTheSupervisorOverItsSocket(t *testing.T) {
	t.Parallel()
	home := provisiontest.NewHome(t)
	sock := overSocket(t, home)
	r := launch(t, launchSpec{home: home, change: func(env *environment) { env.supervisorAPI = sock }})
	log := r.log.String()
	if !strings.Contains(log, "way=socket") || strings.Contains(log, "own cannot be told apart") {
		t.Fatalf("log:\n%s", log)
	}
	home.Mu.Lock()
	defer home.Mu.Unlock()
	if len(home.Created) != 1 {
		t.Fatalf("users created: %v", home.Created)
	}
}

// A container given neither a socket nor a token is not inside an App,
// and every command that needs the Supervisor says so.
func TestNoWayToTheSupervisorIsAUsageError(t *testing.T) {
	t.Parallel()
	for _, command := range []string{"probe", "provision", "serve"} {
		var out bytes.Buffer
		if code := run(context.Background(), []string{command}, environment{}, &out); code != exitUsage {
			t.Errorf("%s: exit code = %d, want %d", command, code, exitUsage)
		}
		if !strings.Contains(out.String(), "neither SUPERVISOR_SOCKET nor SUPERVISOR_TOKEN") {
			t.Errorf("%s: log:\n%s", command, out.String())
		}
	}
}

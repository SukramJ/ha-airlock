// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/panel"
)

// The server looks at the space beside its audit log when it starts and
// again while it runs: the page's status and the App's log say when it runs
// short, and the page stops saying so once there is room again.
func TestTheServerSaysWhenItsDiskRunsFull(t *testing.T) {
	t.Parallel()
	var free atomic.Uint64
	free.Store(100 << 20)
	r := startServerIn(t, `{"public_url":"`+publicURL+`"}`, func(env *environment) {
		dir := env.dataDir
		env.roomEvery = 10 * time.Millisecond
		env.freeSpace = func(asked string) (uint64, error) {
			if asked != dir {
				t.Errorf("asked for %s, want the data directory %s", asked, dir)
			}
			return free.Load(), nil
		}
	})
	noticed := func() string {
		got := r.apiRequest(t, http.MethodGet, "/api/v1/status", "admin-user-id", "system-admin", r.pageToken(t))
		var status struct {
			Notices []panel.Notice `json:"notices"`
		}
		if err := json.Unmarshal([]byte(got.body), &status); err != nil {
			t.Fatalf("status %d: %v: %s", got.status, err, got.body)
		}
		for _, n := range status.Notices {
			if n.Key == panel.KeyNoticeDiskFree {
				return n.Params["mib"]
			}
		}
		return ""
	}
	if got := noticed(); got != "100" || !strings.Contains(r.log.String(), "Only 100 MiB are free") {
		t.Fatalf("at the start the page says %q, the log: %s", got, r.log.String())
	}
	free.Store(2 << 30)
	for end := time.Now().Add(10 * time.Second); noticed() != ""; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the notice stays though there is room again")
		}
	}
}

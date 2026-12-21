// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package provision_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/provision"
	"github.com/SukramJ/ha-airlock/internal/provision/provisiontest"
)

// A command that never reached Core says so, for a caller that has to know
// whether Core may have acted on it: no token is not sent; a command whose
// answer was lost, or that Core refused, is not marked so.
func TestCoreCallSaysWhenTheCommandWasNotSent(t *testing.T) {
	t.Parallel()
	rows := map[string]struct {
		change  func(h *provisiontest.Home)
		notSent bool
	}{
		"no token": {func(h *provisiontest.Home) { h.RefreshStatus = http.StatusBadRequest }, true},
		"answer lost": {func(h *provisiontest.Home) {
			h.CoreFail = map[string]string{"config/label_registry/list": provisiontest.NoAnswer}
		}, false},
		"core refused": {func(h *provisiontest.Home) {
			h.CoreFail = map[string]string{"config/label_registry/list": "unknown_error"}
		}, false},
	}
	for name, row := range rows {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h := provisiontest.NewHome(t)
			h.Mu.Lock()
			row.change(h)
			h.Mu.Unlock()
			core := provision.NewCore(h.Core.URL, provision.Credential{RefreshToken: refreshToken, ClientID: h.Core.URL + "/"})
			err := core.Call(context.Background(), "config/label_registry/list", nil, nil)
			if err == nil || errors.Is(err, hacore.ErrNotSent) != row.notSent {
				t.Fatalf("not sent = %t, want %t: %v", errors.Is(err, hacore.ErrNotSent), row.notSent, err)
			}
		})
	}
}

// A REST request for which no token could be had never reached Core, and
// says so.
func TestCoreDoWithoutATokenIsMarkedNotSent(t *testing.T) {
	t.Parallel()
	h := provisiontest.NewHome(t)
	h.Mu.Lock()
	h.RefreshStatus = http.StatusBadRequest
	h.Mu.Unlock()
	core := provision.NewCore(h.Core.URL, provision.Credential{RefreshToken: refreshToken, ClientID: h.Core.URL + "/"})
	err := core.Do(context.Background(), http.MethodGet, "/api/config", "", nil, nil)
	if err == nil || !errors.Is(err, hacore.ErrNotSent) {
		t.Fatalf("err = %v, want ErrNotSent", err)
	}
}

// Core's text read sends the declared query and holds the answer to
// catalog.TextLimit: the bound is set where the production connection
// reads, not by the tool.
func TestCoreTextReadsTheQueryToTheTextLimit(t *testing.T) {
	t.Parallel()
	for size, truncated := range map[int]bool{catalog.TextLimit: false, catalog.TextLimit + 1: true} {
		h := provisiontest.NewHome(t)
		h.Mu.Lock()
		h.CoreText = map[string]string{"GET /api/hassio/host/logs": strings.Repeat("x", size)}
		h.Mu.Unlock()
		core := provision.NewCore(h.Core.URL, provision.Credential{RefreshToken: refreshToken, ClientID: h.Core.URL + "/"})
		got, err := core.Text(context.Background(), "/api/hassio/host/logs", "", catalog.Query{Key: "lines", Value: 42})
		if err != nil || len(got.Body) != catalog.TextLimit || got.Truncated != truncated {
			t.Errorf("%d bytes: %d bytes, truncated %t, %v", size, len(got.Body), got.Truncated, err)
		}
		h.Mu.Lock()
		if !slices.Contains(h.CoreRequests, "GET /api/hassio/host/logs?lines=42") {
			t.Errorf("requests %v", h.CoreRequests)
		}
		h.Mu.Unlock()
	}
}

// While Core starts, its address refuses the connection. Listen hands the
// refusal on so that it can be told from any other failure: the watcher
// tries a refused connection again at once (internal/watch, Run).
func TestListenToACoreThatRefusesSaysRefused(t *testing.T) {
	t.Parallel()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	url := "http://" + l.Addr().String()
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	core := provision.NewCore(url, provision.Credential{RefreshToken: refreshToken, ClientID: url + "/"})
	err = core.Listen(context.Background(), []string{"entity_registry_updated"}, time.Second, func() {}, func(hacore.Event) {})
	if !errors.Is(err, syscall.ECONNREFUSED) {
		t.Fatalf("err = %v, want a refused connection", err)
	}
}

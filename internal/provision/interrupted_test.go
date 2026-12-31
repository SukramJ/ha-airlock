// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package provision_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/hacore/hacoretest"
	"github.com/SukramJ/ha-airlock/internal/provision"
	"github.com/SukramJ/ha-airlock/internal/provision/provisiontest"
)

// A first start that is stopped, or loses the proxy, after it created the
// user removes the user all the same, and the log says so.
func TestAnInterruptedFirstStartRemovesTheUserItCreated(t *testing.T) {
	t.Parallel()
	const login = "config/auth_provider/homeassistant/create"
	for name, interrupt := range map[string]func(*provisiontest.Home, context.CancelFunc){
		"the start is stopped": func(h *provisiontest.Home, stop context.CancelFunc) {
			h.OnProxy = func(command string) {
				if command == login {
					stop()
				}
			}
		},
		"the connection breaks": func(h *provisiontest.Home, _ context.CancelFunc) {
			h.ProxyFail = map[string]string{login: hacoretest.NoAnswer}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h := provisiontest.NewHome(t)
			s := newSetup(t, h)
			ctx, stop := context.WithCancel(t.Context())
			defer stop()
			interrupt(h, stop)

			if _, _, err := provision.Ensure(ctx, s.cfg); err == nil {
				t.Fatal("the interrupted start succeeded")
			}

			h.Mu.Lock()
			defer h.Mu.Unlock()
			if !slices.Equal(h.Deleted, []string{newUserID}) {
				t.Fatalf("deleted %v, want the created user", h.Deleted)
			}
			records := readRecords(t, s.auditPath)
			if last := records[len(records)-1].Result; !strings.Contains(last, "the user "+newUserID+" it created was removed") {
				t.Fatalf("outcome %q, want the removal", last)
			}
		})
	}
}

// A Home Assistant that stops answering does not hold the start for ever;
// the refusal is on record.
func TestProvisioningHasADeadline(t *testing.T) {
	t.Parallel()
	h := provisiontest.NewHome(t)
	answer := make(chan struct{})
	h.OnProxy = func(string) { <-answer }
	t.Cleanup(func() { close(answer) })
	s := newSetup(t, h)
	ended := make(chan error, 1)
	go func() {
		_, _, err := provision.Ensure(context.WithoutCancel(t.Context()), s.cfg.Within(300*time.Millisecond))
		ended <- err
	}()
	select {
	case err := <-ended:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("ensure: %v, want the deadline", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the start still waits")
	}
	if records := readRecords(t, s.auditPath); len(records) != 1 || !strings.HasPrefix(records[0].Result, "failed: ") {
		t.Fatalf("records = %+v, want the one refusal", records)
	}
}

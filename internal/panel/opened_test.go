// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/rulestore"
	"github.com/SukramJ/ha-airlock/internal/watch"
)

func (f *fixture) get(t *testing.T, path string) (status int, data string) {
	t.Helper()
	status, _, raw := f.do(t, f.admin(), http.MethodGet, path, "", nil)
	return status, string(raw)
}

// fakeWatcher is the watch over the registries for the page's own tests.
type fakeWatcher struct {
	state   watch.State
	listing watch.Listing
	listErr error
	ackErr  error
	acked   []watch.Ack
	by      string
}

func (f *fakeWatcher) State() watch.State { return f.state }

func (f *fakeWatcher) List(context.Context) (watch.Listing, error) { return f.listing, f.listErr }

func (f *fakeWatcher) Acknowledge(_ context.Context, acks []watch.Ack, by string) error {
	f.acked, f.by = acks, by
	return f.ackErr
}

func TestOpenedAnswersByWhatTheWatcherSays(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		err    error
		status int
		key    string
	}{
		"listed":     {nil, http.StatusOK, ""},
		"rules":      {fmt.Errorf("%w: broken", watch.ErrRules), http.StatusServiceUnavailable, "error.rules.not_in_force"},
		"unreadable": {fmt.Errorf("%w: refused", watch.ErrUnread), http.StatusBadGateway, "error.home_assistant_unread"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, rulestore.View{}, false)
			f.watcher.listing = watch.Listing{State: watch.State{Phase: watch.Watching}, Items: []watch.Item{{EntityID: "light.a", Hash: "h"}}}
			f.watcher.listErr = tc.err
			status, body := f.get(t, "/api/v1/opened")
			if status != tc.status || (tc.key != "" && !strings.Contains(body, tc.key)) {
				t.Fatalf("answer %d %s", status, body)
			}
			if tc.err == nil && !strings.Contains(body, `"entity_id":"light.a"`) {
				t.Fatalf("listing not carried: %s", body)
			}
		})
	}
}

func TestAcknowledgingNamesTheAdministratorAndIsBoundToTheShownState(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		body   string
		err    error
		status int
		key    string
	}{
		"acknowledged": {`{"items":[{"entity_id":"light.a","hash":"h"}]}`, nil, http.StatusOK, ""},
		"moved":        {`{"items":[{"entity_id":"light.a","hash":"h"}]}`, fmt.Errorf("%w: light.a", watch.ErrNotAsShown), http.StatusConflict, "error.opened.not_as_shown"},
		"unread":       {`{"items":[{"entity_id":"light.a","hash":"h"}]}`, fmt.Errorf("%w: x", watch.ErrUnread), http.StatusBadGateway, "error.home_assistant_unread"},
		"unrecorded":   {`{"items":[{"entity_id":"light.a","hash":"h"}]}`, errors.New("disk full"), http.StatusInternalServerError, "error.opened.unrecorded"},
		"none":         {`{"items":[]}`, nil, http.StatusBadRequest, "error.opened.unnamed"},
		"no hash":      {`{"items":[{"entity_id":"light.a"}]}`, nil, http.StatusBadRequest, "error.opened.unnamed"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, rulestore.View{}, false)
			f.watcher.ackErr = tc.err
			status, body := f.post(t, "/api/v1/opened/acknowledge", tc.body)
			if status != tc.status || (tc.key != "" && !strings.Contains(body, tc.key)) {
				t.Fatalf("answer %d %s", status, body)
			}
			if tc.status == http.StatusBadRequest {
				if f.watcher.acked != nil {
					t.Fatalf("an incomplete request reached the watcher: %+v", f.watcher.acked)
				}
				return
			}
			var sent struct {
				Items []watch.Ack `json:"items"`
			}
			_ = json.Unmarshal([]byte(tc.body), &sent)
			if len(f.watcher.acked) != 1 || f.watcher.acked[0] != sent.Items[0] || f.watcher.by != "admin-id" {
				t.Fatalf("watcher got %+v by %q", f.watcher.acked, f.watcher.by)
			}
		})
	}
}

func TestStatusCarriesTheWatchFromMemory(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	f.watcher.state = watch.State{Phase: watch.Behind, Pending: 2}
	_, body := f.get(t, "/api/v1/status")
	if !strings.Contains(body, `"watch":{"state":"behind"`) || !strings.Contains(body, `"pending":2`) {
		t.Fatalf("status %s", body)
	}
}

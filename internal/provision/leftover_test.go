// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package provision_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/provision"
	"github.com/SukramJ/ha-airlock/internal/provision/provisiontest"
)

// notice is a persistent_notification call as it arrived.
type notice struct {
	Domain      string `json:"domain"`
	Service     string `json:"service"`
	ServiceData struct {
		NotificationID string `json:"notification_id"`
		Message        string `json:"message"`
	} `json:"service_data"`
}

func notices(t *testing.T, raws []json.RawMessage) []notice {
	t.Helper()
	out := make([]notice, 0, len(raws))
	for _, raw := range raws {
		var n notice
		if err := json.Unmarshal(raw, &n); err != nil {
			t.Fatalf("decode %s: %v", raw, err)
		}
		out = append(out, n)
	}
	return out
}

// leftoverCases are the two users that stop the start.
var leftoverCases = []struct {
	name  string
	setUp func(h *provisiontest.Home)
	says  string
}{
	{name: "a user holding the login", setUp: func(h *provisiontest.Home) { h.ExistingUsers = []string{provision.Username} }, says: "holds the login"},
	{name: "a user of the name without a login", setUp: func(h *provisiontest.Home) { h.ExistingNames = []string{provision.Username} }, says: "has no login"},
}

func TestAStopAtALeftoverUserTellsTheOwnerWhichUser(t *testing.T) {
	t.Parallel()
	for _, tc := range leftoverCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h := provisiontest.NewHome(t)
			tc.setUp(h)
			s := newSetup(t, h)
			var (
				mu       sync.Mutex
				atNotice []byte
			)
			h.OnProxy = func(command string) {
				if command != "call_service" {
					return
				}
				// Read only: the test's checks run on its own goroutine.
				read, _ := os.ReadFile(s.auditPath)
				mu.Lock()
				atNotice = read
				mu.Unlock()
			}

			if _, _, err := ensure(t, s.cfg); !errors.Is(err, provision.ErrUserExists) {
				t.Fatalf("ensure error = %v, want ErrUserExists", err)
			}

			mu.Lock()
			recorded := bytes.Count(atNotice, []byte("\n"))
			mu.Unlock()
			if recorded != 1 {
				t.Fatalf("records in the audit log when the notification was sent = %d, want the refusal", recorded)
			}
			h.Mu.Lock()
			defer h.Mu.Unlock()
			got := notices(t, h.ProxyServiceCalls)
			if len(got) != 1 {
				t.Fatalf("service calls through the proxy = %d, want one notification", len(got))
			}
			n := got[0]
			id := provisiontest.ExistingID(provision.Username)
			if n.Domain != "persistent_notification" || n.Service != "create" || n.ServiceData.NotificationID != provisiontest.UserExistsNotice {
				t.Fatalf("service call = %+v, want the notification %s", n, provisiontest.UserExistsNotice)
			}
			for _, want := range []string{"`" + id + "`", tc.says, "Delete this user"} {
				if !strings.Contains(n.ServiceData.Message, want) {
					t.Fatalf("notification %q does not say %q", n.ServiceData.Message, want)
				}
			}
			if len(h.Created) != 0 || len(h.Deleted) != 0 || len(h.Services) != 0 {
				t.Fatalf("created %v, deleted %v, services as a user %v", h.Created, h.Deleted, h.Services)
			}
		})
	}
}

func TestTheRefusalNamesTheUserInBothCases(t *testing.T) {
	t.Parallel()
	for _, tc := range leftoverCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h := provisiontest.NewHome(t)
			tc.setUp(h)
			s := newSetup(t, h)

			_, _, err := ensure(t, s.cfg)

			id := provisiontest.ExistingID(provision.Username)
			if !errors.Is(err, provision.ErrUserExists) || !strings.Contains(err.Error(), id) {
				t.Fatalf("ensure error = %v, want ErrUserExists naming %s", err, id)
			}
			records := readRecords(t, s.auditPath)
			if len(records) != 1 || !strings.Contains(records[0].Result, id) {
				t.Fatalf("records = %+v, want one naming %s", records, id)
			}
		})
	}
}

func TestAFailedNoticeLeavesTheRefusalAsItIs(t *testing.T) {
	t.Parallel()
	h := provisiontest.NewHome(t)
	h.ExistingUsers = []string{provision.Username}
	h.ProxyFail = map[string]string{"call_service": "unauthorized"}
	s := newSetup(t, h)

	_, _, err := ensure(t, s.cfg)

	if !errors.Is(err, provision.ErrUserExists) || strings.Contains(err.Error(), "unauthorized") {
		t.Fatalf("ensure error = %v, want ErrUserExists alone", err)
	}
	records := readRecords(t, s.auditPath)
	if len(records) != 1 || !strings.HasPrefix(records[0].Result, "failed: ") {
		t.Fatalf("records = %+v, want the one refusal", records)
	}
	if !strings.Contains(s.log.String(), "which user stops the start") {
		t.Fatalf("the failed notification is not logged:\n%s", s.log.String())
	}
}

func TestAnIdThatIsNotHexIsNotWrittenIntoTheNotice(t *testing.T) {
	t.Parallel()
	for _, hostile := range []string{
		"0123456789abcdef0123456789abcde](https://example.invalid)",
		// Of Core's length, with a character Core's ids do not hold.
		"0123456789abcdef0123456789abcde_",
		// Hex, but not of Core's length.
		"abc123",
	} {
		t.Run(hostile, func(t *testing.T) {
			t.Parallel()
			h := provisiontest.NewHome(t)
			h.ExistingUsers = []string{provision.Username}
			h.ExistingIDs = map[string]string{provision.Username: hostile}
			s := newSetup(t, h)

			if _, _, err := ensure(t, s.cfg); !errors.Is(err, provision.ErrUserExists) {
				t.Fatalf("ensure error = %v, want ErrUserExists", err)
			}

			h.Mu.Lock()
			defer h.Mu.Unlock()
			got := notices(t, h.ProxyServiceCalls)
			if len(got) != 1 {
				t.Fatalf("service calls through the proxy = %d, want one notification", len(got))
			}
			if msg := got[0].ServiceData.Message; strings.Contains(msg, hostile) || strings.Contains(msg, "(id ") {
				t.Fatalf("the notification carries an id not of Core's form: %q", msg)
			}
		})
	}
}

func TestALeftoverUserIsNotNamedInHomeAssistantWhenTheAuditLogRefusedTheRecord(t *testing.T) {
	t.Parallel()
	h := provisiontest.NewHome(t)
	h.ExistingUsers = []string{provision.Username}
	s := newSetup(t, h)
	s.cfg.Audit = &refusing{log: s.cfg.Audit.(*audit.Log), n: 1}

	_, _, err := ensure(t, s.cfg)

	if !errors.Is(err, provision.ErrUserExists) || !errors.Is(err, errRefused) {
		t.Fatalf("ensure error = %v, want ErrUserExists and the log's refusal", err)
	}
	h.Mu.Lock()
	defer h.Mu.Unlock()
	if len(h.ProxyServiceCalls) != 0 {
		t.Fatalf("service calls through the proxy without a record: %s", h.ProxyServiceCalls)
	}
}

func TestAStopAtTheOwnerSaysHomeAssistantDoesNotDeleteIt(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		setUp func(h *provisiontest.Home)
		says  string
	}{
		{name: "the owner holding the login", setUp: func(h *provisiontest.Home) {
			h.ExistingUsers, h.ExistingOwner = []string{provision.Username}, true
		}, says: "another username"},
		{name: "a system user of the name without a login", setUp: func(h *provisiontest.Home) {
			h.ExistingNames, h.ExistingSystemGenerated = []string{provision.Username}, true
		}, says: "another name"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h := provisiontest.NewHome(t)
			tc.setUp(h)
			s := newSetup(t, h)

			if _, _, err := ensure(t, s.cfg); !errors.Is(err, provision.ErrUserExists) {
				t.Fatalf("ensure error = %v, want ErrUserExists", err)
			}

			h.Mu.Lock()
			defer h.Mu.Unlock()
			got := notices(t, h.ProxyServiceCalls)
			if len(got) != 1 {
				t.Fatalf("service calls through the proxy = %d, want one notification", len(got))
			}
			msg := got[0].ServiceData.Message
			if !strings.Contains(msg, "does not delete this user") || !strings.Contains(msg, tc.says) || strings.Contains(msg, "Delete this user") {
				t.Fatalf("the notification at a user Core does not delete = %q", msg)
			}
		})
	}
}

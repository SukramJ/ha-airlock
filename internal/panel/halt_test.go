// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/rulestore"
)

// fakeSwitch is a kill switch that remembers who operated it. A failing
// switch behaves as internal/halt does: an engage holds, a release does
// not.
type fakeSwitch struct {
	engaged bool
	by      []string
	err     error
}

func (f *fakeSwitch) Engaged() bool { return f.engaged }

func (f *fakeSwitch) Set(_ context.Context, engage bool, by string) error {
	f.by = append(f.by, by)
	if engage || f.err == nil {
		f.engaged = engage
	}
	return f.err
}

func TestKillSwitchIsOperatedForTheAdministrator(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)

	if status, data := f.post(t, "/api/v1/halt", `{"engage":true}`); status != http.StatusOK ||
		strings.TrimSpace(data) != `{"halted":true}` || !f.halt.engaged {
		t.Fatalf("engage: status %d, engaged %t: %s", status, f.halt.engaged, data)
	}
	if status, data := f.post(t, "/api/v1/halt", `{"engage":false}`); status != http.StatusOK ||
		strings.TrimSpace(data) != `{"halted":false}` || f.halt.engaged {
		t.Fatalf("release: status %d, engaged %t: %s", status, f.halt.engaged, data)
	}
	if strings.Join(f.halt.by, ";") != "admin-id;admin-id" {
		t.Fatalf("operated by %v", f.halt.by)
	}
	// A body that does not say which way operates nothing.
	for _, body := range []string{`{}`, `{"engage":null}`, `{"engage":"true"}`, `{"engage":1}`, `{"engage":true,"by":"x"}`, `{"engage":true}{}`, `{"action":"engage"}`} {
		if status, data := f.post(t, "/api/v1/halt", body); status != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400: %s", body, status, data)
		}
	}
	if len(f.halt.by) != 2 || f.halt.engaged {
		t.Fatalf("a malformed request operated the switch: %v", f.halt.by)
	}
}

// A press the switch reports a problem with answers 500, and the message
// says which way the switch stands: a failed engage still halts, a failed
// release does not release. The switch's own error is logged, not shown.
func TestKillSwitchProblemSaysWhichWayTheSwitchStands(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		body, want string
		halted     bool
	}{
		{`{"engage":true}`, "Halted now", true},
		{`{"engage":false}`, "Still halted", true},
		{`{"engage":false}`, "Not halted", false},
	} {
		f := newFixture(t, rulestore.View{}, c.halted)
		f.halt.err = errors.New("kill switch: disk full")

		status, data := f.post(t, "/api/v1/halt", c.body)

		if status != http.StatusInternalServerError || !strings.Contains(data, c.want) || strings.Contains(data, "disk full") {
			t.Errorf("%s: status %d: %s", c.body, status, data)
		}
		if f.halt.engaged != c.halted {
			t.Errorf("%s: engaged %t, want %t", c.body, f.halt.engaged, c.halted)
		}
		if !strings.Contains(f.log.String(), `msg="kill switch"`) || !strings.Contains(f.log.String(), "user=admin-id") ||
			!strings.Contains(f.log.String(), "disk full") {
			t.Errorf("%s: no log line:\n%s", c.body, f.log)
		}
	}
}

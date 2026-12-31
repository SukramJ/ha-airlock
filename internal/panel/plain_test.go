// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/changes"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/panel"
	"github.com/SukramJ/ha-airlock/internal/rulestore"
	"github.com/SukramJ/ha-airlock/internal/watch"
)

// A cause named beside ha-airlock's own sentence is a text of Home
// Assistant, of a client or of a file: what cannot be seen in it is shown as
// its escape, in every answer that carries one.
func TestNoCauseShowsACharacterThatCannotBeSeenAsItself(t *testing.T) {
	t.Parallel()
	cause := errors.New(turned)
	broken := fmt.Errorf("%w: %s", audit.ErrBroken, turned)
	f := newFixture(t, rulestore.View{Hash: "h", Broken: turned}, false)
	f.watcher.state = watch.State{Phase: watch.Behind, Error: turned}
	f.watcher.listErr = cause
	f.audit.err = broken
	f.audit.segments = []audit.SegmentInfo{{First: 9, State: audit.SegmentActive}, {First: 1, Reason: turned}}
	f.forecast.forecast = gate.Forecast{Decision: "invalid", Stopped: true, Result: turned, Object: turned}
	f.changes.err = fmt.Errorf("%w: %s", gate.ErrNoUndo, turned)
	for name, c := range map[string]struct {
		method, path, body string
		want               int
	}{
		"status":         {http.MethodGet, "/api/v1/status", "", 2},
		"rules":          {http.MethodGet, "/api/v1/rules", "", 1},
		"unread":         {http.MethodGet, "/api/v1/opened", "", 2},
		"audit":          {http.MethodGet, "/api/v1/audit", "", 2},
		"what-if":        {http.MethodPost, "/api/v1/what-if", `{"client":"c","tool":"x","arguments":{}}`, 2},
		"undo":           {http.MethodPost, "/api/v1/changes/undo", `{"id":"c1"}`, 2},
		"an invalid set": {http.MethodPost, "/api/v1/rules/check", `{"base":"h","rules":"{\"version\":1,\"rules\":[{\"id\":\"` + turned + `\"}]}"}`, 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := f
			if name == "what-if" || name == "an invalid set" {
				f = newFixture(t, rulestore.View{Hash: "h"}, false)
				f.forecast.forecast = gate.Forecast{Decision: "invalid", Stopped: true, Result: turned, Object: turned}
			}
			kind := ""
			if c.body != "" {
				kind = "application/json"
			}
			_, _, data := f.do(t, f.admin(), c.method, c.path, kind, strings.NewReader(c.body))
			var got any // any: every string of the answer is looked at, whatever its place
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatalf("%v: %s", err, data)
			}
			seen := 0
			each(got, "", func(at, s string) {
				if strings.ContainsAny(s, "\u202e\u200b") {
					t.Errorf("%s is shown as itself: %q", at, s)
				}
				if strings.Contains(s, shownTurned) {
					seen++
				}
			})
			if seen < c.want {
				t.Errorf("the cause is shown %d times, want at least %d: %s", seen, c.want, data)
			}
		})
	}
}

// The page is told how many values a facet left out, for the lists the
// server holds and for the audit log.
func TestAListSaysHowManyValuesAFacetLeftOut(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{Hash: "h"}, false)
	tools := map[string]int{}
	for i := range 130 {
		tools[fmt.Sprintf("tool_%03d", i)] = 1
		f.changes.list = append(f.changes.list, changes.Change{ID: strconv.Itoa(i), Kind: "script", Tool: fmt.Sprintf("tool_%03d", i), Failed: "x"})
	}
	f.audit.page.Facets = map[audit.Facet]map[string]int{audit.FacetTool: tools, audit.FacetEvent: {"tool_call": 130}}
	for _, path := range []string{"/api/v1/audit", "/api/v1/changes"} {
		_, _, data := f.do(t, f.admin(), http.MethodGet, path, "", nil)
		var got struct {
			Cut map[string]int `json:"facets_cut"`
		}
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		if len(got.Cut) != 1 || got.Cut["tool"] != 30 {
			t.Errorf("%s: %v, want 30 tools left out and nothing else", path, got.Cut)
		}
	}
}

// The list of changes says what the journal let go, however it is filtered.
func TestTheChangesSayWhatTheJournalLetGo(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{Hash: "h"}, false)
	at := time.Date(2026, 12, 30, 8, 0, 0, 0, time.UTC)
	f.changes.list = []changes.Change{{ID: "b", Kind: "script", Cut: &changes.Cut{Count: 4, Last: at}}, {ID: "a", Kind: "script"}}
	for _, path := range []string{"/api/v1/changes", "/api/v1/changes?kind=none"} {
		_, _, data := f.do(t, f.admin(), http.MethodGet, path, "", nil)
		if !strings.Contains(string(data), `"cut":{"count":4,"last":"2026-12-30T08:00:00Z"}`) {
			t.Errorf("%s: %s", path, data)
		}
	}
	f.changes.list = f.changes.list[1:]
	if _, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/changes", "", nil); strings.Contains(string(data), `"cut"`) {
		t.Errorf("nothing went: %s", data)
	}
}

// The status carries the notices of the start and those that stand now.
func TestTheStatusCarriesTheNoticesThatStandNow(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{Hash: "h"}, false)
	count := func() int {
		_, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/status", "", nil)
		var got struct {
			Notices []panel.Notice `json:"notices"`
		}
		if err := json.Unmarshal(data, &got); err != nil || got.Notices == nil {
			t.Fatalf("%v: %s", err, data)
		}
		return len(got.Notices)
	}
	if n := count(); n != 0 {
		t.Fatalf("%d notices", n)
	}
	f.standing = []panel.Notice{{Key: panel.KeyNoticeDiskFree}}
	if n := count(); n != 1 {
		t.Fatalf("%d notices, want the one that stands", n)
	}
	f.standing = nil
	if n := count(); n != 0 {
		t.Fatalf("%d notices after it went", n)
	}
}

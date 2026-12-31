// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/approval"
	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/changes"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/panel"
	"github.com/SukramJ/ha-airlock/internal/phrase"
	"github.com/SukramJ/ha-airlock/internal/rulestore"
	"github.com/SukramJ/ha-airlock/internal/watch"
)

// turned is a text that would turn what follows it around, and hides a
// character; shownTurned is how the page shows it.
const (
	turned      = "a\u202eb\u200bc"
	shownTurned = `a\u202eb\u200bc`
)

// Every text of an application or of Home Assistant that the page shows for
// an approval, in the journal, in what was written and in the log carries
// what cannot be seen as an escape. An id a press sends stays as it is.
func TestNoViewShowsACharacterThatCannotBeSeenAsItself(t *testing.T) {
	t.Parallel()
	f := newFixtureOn(t, rulestore.View{Hash: "h"}, false, &countingCore{states: `[{"entity_id":"light.x","state":"` + turned + `"}]`})
	at := time.Date(2026, 12, 5, 8, 0, 0, 0, time.UTC)
	state, err := json.Marshal(map[string]any{"alias": turned, turned: []string{turned}})
	if err != nil {
		t.Fatal(err)
	}
	f.clients.approved = []panel.Client{{ID: "c", Name: turned, Profile: "local", Grant: "g"}}
	f.clients.waiting = []panel.WaitingClient{{Code: "AB", ClientID: "https://x.example/" + turned, Name: turned, RedirectURI: "https://x.example/"}}
	f.waiting.list = []approval.Request{{
		ID: "a1", Client: "c", Tool: turned, Sentence: phrase.Sentence{Form: phrase.TurnOn, Object: turned}, Arguments: state,
		Entities: []approval.Entity{{ID: "light.x", Name: turned}, {ID: "slug", Name: turned, App: true}},
		Change:   &approval.Difference{Kind: "script", Object: turned, Name: turned, Before: state, Attached: state, Referrers: []string{turned}},
	}}
	f.changes.list = []changes.Change{{ID: "c1", Time: at, Client: "c", Tool: "script_update", Kind: "script", Object: turned, Before: state, After: state, Failed: turned, Unconfirmed: turned, Restored: turned}}
	f.writer.items = []gate.Written{{
		Kind: "script", Object: turned, Key: turned, Change: "c1", Client: "c", State: gate.WrittenUndecided,
		Place: turned, Reason: turned, Held: state, Present: state, Entities: []approval.Entity{{ID: "light.x", Name: turned}},
	}}
	entry := audit.Entry{Event: "tool_call", Client: "c", Tool: turned, Arguments: state, Result: turned, Diff: turned, Files: []audit.FileAccess{{Op: "read", Path: turned}}}
	f.audit.page = audit.Page{
		Records: []audit.Record{{Seq: 3, Time: at, Entry: entry, Carried: &audit.Record{Seq: 1, Time: at, Entry: entry}}},
		Pairs:   map[uint64]audit.Counterpart{3: {Seq: 2, Time: at, Event: "tool_call", Arguments: state}},
		Facets:  map[audit.Facet]map[string]int{audit.FacetTool: {turned: 1}},
	}
	f.watcher.listing = watch.Listing{Items: []watch.Item{{EntityID: "light.x", Hash: "h", Name: turned, AreaName: turned}}}

	for path, want := range map[string]int{
		"/api/v1/approvals": 12, "/api/v1/changes": 9, "/api/v1/written": 9, "/api/v1/clients": 1, "/api/v1/clients/waiting": 2,
		"/api/v1/opened": 2, "/api/v1/session": 1, "/api/v1/audit": 10, "/api/v1/session/acts?session=s1": 3,
	} {
		status, _, data := f.do(t, f.admin(), http.MethodGet, path, "", nil)
		if status != http.StatusOK {
			t.Errorf("%s: status %d: %s", path, status, data)
			continue
		}
		var got any // any: every string of the answer is looked at, whatever its place
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		seen := 0
		each(got, "", func(at, s string) {
			switch {
			case strings.HasSuffix(at, ".arguments") || strings.Contains(at, ".arguments."), strings.HasSuffix(at, ".value") && strings.Contains(at, ".facets."):
				// The recorded value and the value a filter sends: neither
				// is shown, the one beside it is.
				if path == "/api/v1/approvals" && strings.Contains(s, turned) {
					t.Errorf("%s %s is shown as itself: %q", path, at, s)
				}
			case strings.ContainsAny(s, "\u202e\u200b"):
				t.Errorf("%s %s is shown as itself: %q", path, at, s)
			case strings.Contains(s, shownTurned):
				seen++
			}
		})
		if seen < want {
			t.Errorf("%s shows the text %d times, want at least %d: %s", path, seen, want, data)
		}
	}
}

// each calls visit for every string of a decoded JSON value, keys included,
// with its path.
func each(v any, at string, visit func(at, s string)) { // any: decoded JSON
	switch v := v.(type) {
	case string:
		visit(at, v)
	case []any:
		for _, e := range v {
			each(e, at, visit)
		}
	case map[string]any:
		for k, e := range v {
			visit(at+"."+k, k)
			each(e, at+"."+k, visit)
		}
	}
}

// The log's arguments are shown as they stand in the record: a number the
// browser would round keeps its digits.
func TestTheLogShowsArgumentsAsTheTextTheyAre(t *testing.T) {
	t.Parallel()
	f := newFixture(t, rulestore.View{}, false)
	f.audit.page = audit.Page{Records: []audit.Record{{Seq: 1, Entry: audit.Entry{Event: "tool_call", Tool: "light_turn_on", Arguments: json.RawMessage(`{"n":12345678901234567890,"m":1e400}`)}}}}
	_, _, data := f.do(t, f.admin(), http.MethodGet, "/api/v1/audit", "", nil)
	var got struct {
		Items []struct {
			Shown string `json:"arguments_shown"`
		} `json:"items"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 1 || got.Items[0].Shown != `{"n":12345678901234567890,"m":1e400}` {
		t.Errorf("shown: %s", data)
	}
}

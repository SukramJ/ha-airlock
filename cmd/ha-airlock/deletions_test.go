// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/provision/provisiontest"
)

// deletable is one kind of configuration a delete tool removes, as the
// served deletion tests drive it.
type deletable struct {
	domain, platform, key, entity string
	// stored is the stored item that names the entity as something it
	// switches, as Core holds it.
	stored func(t *testing.T, entity string) string
	// store is the stand-in's store of the kind.
	store func(h *provisiontest.Home) *map[string]string
}

var deletables = []deletable{
	{
		domain: "scene", platform: "homeassistant", key: "s1", entity: "scene.evening",
		stored: func(t *testing.T, entity string) string {
			t.Helper()
			out, _ := json.Marshal(map[string]any{"id": "s1", "name": "Evening", "entities": map[string]any{entity: map[string]any{"state": "on"}}})
			return string(out)
		},
		store: func(h *provisiontest.Home) *map[string]string { return &h.Scenes },
	},
	{
		domain: "script", platform: "script", key: "evening", entity: "script.evening",
		stored: func(t *testing.T, entity string) string { t.Helper(); return scriptConfig(t, turnOn(entity)) },
		store:  func(h *provisiontest.Home) *map[string]string { return &h.Scripts },
	},
	{
		domain: "automation", platform: "automation", key: automationKey, entity: "automation.evening",
		stored: func(t *testing.T, entity string) string {
			t.Helper()
			return automationConfig(t, []any{lightOn("light.allowed")}, []any{turnOn(entity)})
		},
		store: func(h *provisiontest.Home) *map[string]string { return &h.Automations },
	},
}

// deletedEntry is the registry entry of the object to delete, with what
// Core keeps beside it.
func (d *deletable) entry() map[string]any {
	return map[string]any{
		"entity_id": d.entity, "id": "reg-1", "platform": d.platform, "unique_id": d.key, "labels": []string{"measure"},
		"area_id": nil, "name": "M " + d.domain, "icon": "mdi:flask", "aliases": []string{}, "categories": map[string]string{},
		"disabled_by": nil, "hidden_by": nil, "options": map[string]any{}, "original_name": "Evening", "device_id": nil,
	}
}

// startDeletionServer starts the server with the kind's store holding the
// stored item under its key and its entity registered, the registries of
// the scene tests, and the rules given or else: read everything, the kind
// opened with approval, control of what carries airlock with approval,
// light.denied denied. clock, when not nil, is how far the server's clock
// is ahead.
func startDeletionServer(t *testing.T, d *deletable, stored string, clock *atomic.Int64, set ...string) (r *running, accessToken string) {
	t.Helper()
	r = startServerIn(t, `{"public_url":"`+publicURL+`"}`, func(env *environment) {
		if clock != nil {
			env.now = func() time.Time { return time.Now().Add(time.Duration(clock.Load())) }
		}
	})
	entities := sceneEntities("null")
	entities[d.entity] = sceneEntity(d.entity, d.platform, "null", "null", "null", "airlock")
	entities["light.nowhere"] = "null"
	listed := make([]string, 0, len(entities))
	for id, e := range entities {
		listed = append(listed, `"`+id+`":`+e)
	}
	slices.Sort(listed)
	entry, _ := json.Marshal([]any{d.entry()})
	r.home.Mu.Lock()
	*d.store(r.home) = map[string]string{d.key: stored}
	r.home.CoreResults["config/entity_registry/list"] = string(entry)
	r.home.CoreResults["config/entity_registry/get_entries"] = "{" + strings.Join(listed, ",") + "}"
	r.home.CoreResults["config/device_registry/list"] = `[{"id":"app","area_id":null,"labels":[],"parent_device_id":null,` +
		`"identifiers":[["hassio","` + provisiontest.AppSlug + `"]]}]`
	r.home.CoreResults["get_states"] = `[{"entity_id":"light.allowed","state":"on","attributes":{}}]`
	r.home.CoreResults["search/related"] = `{"script":["script.caller"],"area":["porch"],"label":["measure"]}`
	if d.domain == "automation" {
		r.home.States = map[string]string{d.entity: "on"}
	}
	r.home.Mu.Unlock()
	if len(set) == 0 {
		set = []string{readEverything, opens(d.domain, everything), sceneControl, sceneDenied}
	}
	r.setRules(t, set...)
	accessToken = r.authorize(t, "local")
	return r, accessToken
}

// deletesSent counts the DELETEs of the kind's configuration Core received.
func (r *running) deletesSent(d *deletable) int {
	return r.restSent(http.MethodDelete + " /api/config/" + d.domain + "/config/")
}

func (r *running) restSent(prefix string) int {
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	n := 0
	for _, req := range r.home.CoreRequests {
		if strings.HasPrefix(req, prefix) {
			n++
		}
	}
	return n
}

func (r *running) storedItem(d *deletable) (string, bool) {
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	s, ok := (*d.store(r.home))[d.key]
	return s, ok
}

// approvedDeletion asks for the deletion, approves it on the page and asks
// again.
func (r *running) approvedDeletion(t *testing.T, accessToken string, d *deletable) (text string, isError bool) {
	t.Helper()
	args := map[string]any{"entity_id": d.entity}
	if text, _ := r.callToolWith(t, accessToken, d.domain+"_delete", args); !strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("%s: before the approval: %s", d.domain, text)
	}
	waiting := r.approvals(t)
	if len(waiting) != 1 {
		t.Fatalf("%s: %d waiting", d.domain, len(waiting))
	}
	if waiting[0].System {
		t.Fatalf("%s: a deletion, which can be undone, is shown as a system action", d.domain)
	}
	if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
		t.Fatalf("%s: approve: status %d: %s", d.domain, got.status, got.body)
	}
	return r.callToolWith(t, accessToken, d.domain+"_delete", args)
}

// A deletion is decided by what the stored object names, as a write of it
// is: an entity a rule denies, one no rule opens, a lock, an unknown
// entity, what the check cannot read each refuse it before anything waits
// for the owner, the client is not told where, the audit record says why,
// and Home Assistant is sent no DELETE. A rule tightened between the
// approval and the repetition refuses it too. The control: an object that
// names only what the rules open is deleted once approved.
func TestServedDeleteDecidesWhatTheObjectNames(t *testing.T) {
	t.Parallel()
	for i := range deletables {
		d := &deletables[i]
		rows := map[string]struct {
			stored    string
			decisions []string
		}{
			"denied":    {d.stored(t, "light.denied"), []string{"deny"}},
			"unmatched": {d.stored(t, "light.unmatched"), []string{"deny"}},
			"lock":      {d.stored(t, "lock.x"), []string{"lock_minimum", "content_refused"}},
			"unknown":   {d.stored(t, "light.nowhere"), []string{"unknown_entity"}},
		}
		switch d.domain {
		case "script":
			rows["template"] = struct {
				stored    string
				decisions []string
			}{scriptConfig(t, turnOn("{{ states('light.allowed') }}")), []string{"content_refused"}}
		case "automation":
			rows["device trigger"] = struct {
				stored    string
				decisions []string
			}{automationConfig(t, []any{map[string]any{"trigger": "device", "device_id": "d", "domain": "light", "type": "turned_on"}},
				[]any{turnOn("light.allowed")}), []string{"content_refused"}}
			rows["blueprint"] = struct {
				stored    string
				decisions []string
			}{`{"id":"` + automationKey + `","alias":"Evening","use_blueprint":{"path":"x.yaml","input":{}}}`, []string{"content_refused"}}
		}
		for name, row := range rows {
			t.Run(d.domain+" "+name, func(t *testing.T) {
				t.Parallel()
				r, accessToken := startDeletionServer(t, d, row.stored, nil)
				text, isError := r.callToolWith(t, accessToken, d.domain+"_delete", map[string]any{"entity_id": d.entity})
				decision, _, result := r.lastRecord(t, d.domain+"_delete")
				if !isError || !strings.Contains(text, "what Home Assistant holds of it already") {
					t.Errorf("the client is told %q (isError %t), want the stored refusal", text, isError)
				}
				if !slices.Contains(row.decisions, decision) || !strings.HasPrefix(result, "refused: ") {
					t.Errorf("the record says %q, %q; want one of %v", decision, result, row.decisions)
				}
				if waiting := r.approvals(t); len(waiting) != 0 {
					t.Errorf("a refused deletion waits for the owner: %+v", waiting)
				}
				if s, ok := r.storedItem(d); r.deletesSent(d) != 0 || !ok || s != row.stored {
					t.Errorf("Home Assistant was sent a DELETE or the store changed: %d, %q", r.deletesSent(d), s)
				}
			})
		}
		t.Run(d.domain+" tightened after the approval", func(t *testing.T) {
			t.Parallel()
			r, accessToken := startDeletionServer(t, d, d.stored(t, "light.allowed"), nil)
			args := map[string]any{"entity_id": d.entity}
			if text, _ := r.callToolWith(t, accessToken, d.domain+"_delete", args); !strings.HasPrefix(text, "NOT RUN YET") {
				t.Fatalf("before the approval: %s", text)
			}
			waiting := r.approvals(t)
			if len(waiting) != 1 {
				t.Fatalf("%d waiting", len(waiting))
			}
			denyAllowed := strings.ReplaceAll(strings.ReplaceAll(sceneDenied, "light.denied", "light.allowed"), "deny-denied", "deny-allowed")
			r.setRules(t, readEverything, opens(d.domain, everything), sceneControl, sceneDenied, denyAllowed)
			if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
				t.Fatalf("approve: status %d: %s", got.status, got.body)
			}
			text, isError := r.callToolWith(t, accessToken, d.domain+"_delete", args)
			if decision, _, _ := r.lastRecord(t, d.domain+"_delete"); !isError || decision != "deny" || r.deletesSent(d) != 0 {
				t.Fatalf("after the approval: isError %t, decision %q, %d DELETEs: %s", isError, decision, r.deletesSent(d), text)
			}
		})
		t.Run(d.domain+" control", func(t *testing.T) {
			t.Parallel()
			r, accessToken := startDeletionServer(t, d, d.stored(t, "light.allowed"), nil)
			text, isError := r.approvedDeletion(t, accessToken, d)
			if _, ok := r.storedItem(d); isError || r.deletesSent(d) != 1 || ok || r.home.Entry(d.entity) != nil {
				t.Fatalf("isError %t, %d DELETEs, item stored %t, entry %v: %s", isError, r.deletesSent(d), ok, r.home.Entry(d.entity), text)
			}
			journal := r.journal(t)
			if len(journal) != 1 || len(journal[0].After) != 0 || !strings.Contains(string(journal[0].Attached), `"labels":["measure"]`) {
				t.Fatalf("the journal: %+v", journal)
			}
		})
	}
}

// A deletion is decided by the rule on the object, as an update of it:
// deny and no match refuse, ask waits for the owner (a configure class
// takes no allow: the rule set refuses it), and an
// approval given before the owner changed the object does not run after.
func TestServedDeleteIsDecidedByTheRuleOnTheObject(t *testing.T) {
	t.Parallel()
	for i := range deletables {
		d := &deletables[i]
		effect := func(e string) string {
			return strings.Replace(opens(d.domain, everything), `"effect":"ask"`, `"effect":"`+e+`"`, 1)
		}
		for name, row := range map[string]struct {
			rule   string
			parked bool
		}{
			"deny": {effect("deny"), false}, "no match": {"", false}, "ask": {effect("ask"), true},
		} {
			t.Run(d.domain+" "+name, func(t *testing.T) {
				t.Parallel()
				set := []string{readEverything, sceneControl, sceneDenied}
				if row.rule != "" {
					set = append(set, row.rule)
				}
				r, accessToken := startDeletionServer(t, d, d.stored(t, "light.allowed"), nil, set...)
				text, isError := r.callToolWith(t, accessToken, d.domain+"_delete", map[string]any{"entity_id": d.entity})
				if parked := strings.HasPrefix(text, "NOT RUN YET"); parked != row.parked || (!parked && !isError) {
					t.Errorf("isError %t: %s; want parked %t", isError, text, row.parked)
				}
				if r.deletesSent(d) != 0 {
					t.Errorf("a DELETE was sent before an approval")
				}
			})
		}
		t.Run(d.domain+" changed after the approval", func(t *testing.T) {
			t.Parallel()
			r, accessToken := startDeletionServer(t, d, d.stored(t, "light.allowed"), nil)
			args := map[string]any{"entity_id": d.entity}
			r.callToolWith(t, accessToken, d.domain+"_delete", args)
			waiting := r.approvals(t)
			if len(waiting) != 1 {
				t.Fatalf("%d waiting", len(waiting))
			}
			if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
				t.Fatalf("approve: status %d: %s", got.status, got.body)
			}
			r.home.Mu.Lock()
			(*d.store(r.home))[d.key] = d.stored(t, "light.hidden")
			r.home.Mu.Unlock()
			if text, _ := r.callToolWith(t, accessToken, d.domain+"_delete", args); !strings.HasPrefix(text, "NOT RUN YET") || r.deletesSent(d) != 0 {
				t.Fatalf("an approval of the object before it changed ran after: %s", text)
			}
		})
	}
}

// What the approval shows of a deletion: the stored configuration as rows
// that go, the entities it names with their rules, what Home Assistant
// keeps beside it, what refers to it, and the deletion's note.
func TestServedDeleteShowsTheOwnerWhatGoesAndWhatStays(t *testing.T) {
	t.Parallel()
	for i := range deletables {
		d := &deletables[i]
		t.Run(d.domain, func(t *testing.T) {
			t.Parallel()
			r, accessToken := startDeletionServer(t, d, d.stored(t, "light.allowed"), nil)
			r.callToolWith(t, accessToken, d.domain+"_delete", map[string]any{"entity_id": d.entity})
			got := r.apiRequest(t, http.MethodGet, "/api/v1/approvals", "admin-user-id", "system-admin", r.pageToken(t))
			var out struct {
				Approvals []struct {
					Entities []struct {
						ID    string   `json:"id"`
						Rules []string `json:"rules"`
					} `json:"entities"`
					Change struct {
						Deletion  bool                `json:"deletion"`
						Note      string              `json:"note"`
						Attached  []map[string]string `json:"attached"`
						Referrers []string            `json:"referrers"`
					} `json:"change"`
				} `json:"approvals"`
			}
			if err := json.Unmarshal([]byte(got.body), &out); err != nil || len(out.Approvals) != 1 {
				t.Fatalf("approvals: %v: %s", err, got.body)
			}
			c := out.Approvals[0].Change
			if !c.Deletion || !strings.Contains(c.Note, "29 days") || !slices.Equal(c.Referrers, []string{"script.caller"}) {
				t.Errorf("the change shown: %+v", c)
			}
			if !slices.ContainsFunc(c.Attached, func(a map[string]string) bool { return a["field"] == "labels" && a["value"] == `["measure"]` }) {
				t.Errorf("what is kept beside it is not shown: %+v", c.Attached)
			}
			if !slices.ContainsFunc(out.Approvals[0].Entities, func(e struct {
				ID    string   `json:"id"`
				Rules []string `json:"rules"`
			},
			) bool {
				return e.ID == "light.allowed" && slices.Contains(e.Rules, "control-airlock")
			}) {
				t.Errorf("the named entity is not shown with its rule: %+v", out.Approvals[0].Entities)
			}
		})
	}
}

// The undo of a deletion posts the recorded configuration under its key,
// and Core gives back what it kept: the entity id, the registry id, the
// labels. Refused with nothing sent: the key held again, the entity id
// taken, a deletion older than Core keeps the entry, an automation
// recorded off older than Core keeps its state; an automation recorded on
// at that age is undone. No message of the deletion or its undo writes the
// entity registry (ADR 0006).
func TestServedDeletionIsUndoneUnderItsKey(t *testing.T) {
	t.Parallel()
	for i := range deletables {
		d := &deletables[i]
		t.Run(d.domain, func(t *testing.T) {
			t.Parallel()
			stored := d.stored(t, "light.allowed")
			r, accessToken := startDeletionServer(t, d, stored, nil)
			if _, isError := r.approvedDeletion(t, accessToken, d); isError {
				t.Fatal("the deletion failed")
			}
			made := r.changes(t)
			if len(made) != 1 || !made[0].Undoable || !made[0].Change.Deletion {
				t.Fatalf("the page offers no undo of the deletion: %+v", made)
			}
			if got := r.undo(t, made[0].ID); got.status != http.StatusOK || strings.Contains(got.body, "differs") {
				t.Fatalf("undo: status %d: %s", got.status, got.body)
			}
			back, ok := r.storedItem(d)
			var was, is map[string]any
			_ = json.Unmarshal([]byte(stored), &was)
			_ = json.Unmarshal([]byte(back), &is)
			if !ok || !jsonEqual(was, is) {
				t.Fatalf("the store holds %q, want %q", back, stored)
			}
			e := r.home.Entry(d.entity)
			if e == nil || e["id"] != "reg-1" || e["name"] != "M "+d.domain || !strings.Contains(string(mustJSON(e["labels"])), "measure") {
				t.Fatalf("the entry did not come back: %v", e)
			}
			if sent := r.sentCore("config/entity_registry/update"); len(sent) != 0 {
				t.Fatalf("the entity registry was written: %v", sent)
			}
			if audit := r.auditText(t); !strings.Contains(audit, `"event":"change_undone"`) || strings.Contains(audit, "did not give back") {
				t.Fatalf("the audit log: %s", audit)
			}
		})
		t.Run(d.domain+" refused", func(t *testing.T) {
			t.Parallel()
			for name, c := range map[string]struct {
				prepare func(r *running, clock *atomic.Int64)
				state   string
			}{
				"key held again": {func(r *running, _ *atomic.Int64) {
					r.home.Mu.Lock()
					(*d.store(r.home))[d.key] = d.stored(t, "light.allowed")
					r.home.Mu.Unlock()
				}, "changed_since"},
				"entity id taken": {func(r *running, _ *atomic.Int64) {
					r.home.Mu.Lock()
					r.home.CoreResults["config/entity_registry/list"] = `[{"entity_id":"` + d.entity + `","platform":"other","unique_id":"x"}]`
					r.home.Mu.Unlock()
				}, "not_undoable"},
				"30 days": {func(_ *running, clock *atomic.Int64) { clock.Store(int64(30 * 24 * time.Hour)) }, "expired"},
			} {
				t.Run(name, func(t *testing.T) {
					var clock atomic.Int64
					r, accessToken := startDeletionServer(t, d, d.stored(t, "light.allowed"), &clock)
					if _, isError := r.approvedDeletion(t, accessToken, d); isError {
						t.Fatal("the deletion failed")
					}
					c.prepare(r, &clock)
					posts := r.restSent(http.MethodPost + " /api/config/" + d.domain + "/config/")
					made := r.changes(t)
					if len(made) != 1 || made[0].Undoable || made[0].Check != c.state {
						t.Fatalf("the page: %+v, want %s", made, c.state)
					}
					if got := r.undo(t, made[0].ID); got.status != http.StatusConflict {
						t.Fatalf("undo: status %d: %s", got.status, got.body)
					}
					if after := r.restSent(http.MethodPost + " /api/config/" + d.domain + "/config/"); after != posts {
						t.Fatal("a refused undo posted")
					}
				})
			}
		})
	}
	automation := &deletables[2]
	for name, c := range map[string]struct {
		state string
		check string
	}{"recorded off, 7 days": {"off", "expired"}, "recorded on, 7 days": {"on", "as_left"}} {
		t.Run("automation "+name, func(t *testing.T) {
			t.Parallel()
			var clock atomic.Int64
			r, accessToken := startDeletionServer(t, automation, automation.stored(t, "light.allowed"), &clock)
			r.home.Mu.Lock()
			r.home.States[automation.entity] = c.state
			r.home.Mu.Unlock()
			if _, isError := r.approvedDeletion(t, accessToken, automation); isError {
				t.Fatal("the deletion failed")
			}
			clock.Store(int64(7 * 24 * time.Hour))
			if made := r.changes(t); len(made) != 1 || made[0].Check != c.check {
				t.Fatalf("the page: %+v, want %s", made, c.check)
			}
		})
	}
}

func mustJSON(v any) []byte {
	out, _ := json.Marshal(v)
	return out
}

// Where Home Assistant gives back less than was recorded, the undo is made
// and says so: the page's answer and the audit record name the field. An
// automation recorded off that comes back on is deleted again, and the undo
// fails saying so. The control is the first row of
// TestServedDeletionIsUndoneUnderItsKey, which names nothing.
func TestServedUndoSaysWhatHomeAssistantDidNotGiveBack(t *testing.T) {
	t.Parallel()
	for i := range deletables {
		d := &deletables[i]
		t.Run(d.domain, func(t *testing.T) {
			t.Parallel()
			r, accessToken := startDeletionServer(t, d, d.stored(t, "light.allowed"), nil)
			r.home.Mu.Lock()
			r.home.DropLabelsOnRestore = []string{"measure"}
			r.home.Mu.Unlock()
			if _, isError := r.approvedDeletion(t, accessToken, d); isError {
				t.Fatal("the deletion failed")
			}
			made := r.changes(t)
			got := r.undo(t, made[0].ID)
			if got.status != http.StatusOK || !strings.Contains(got.body, `"differs":["labels"]`) {
				t.Fatalf("undo: status %d: %s", got.status, got.body)
			}
			if audit := r.auditText(t); !strings.Contains(audit, "home assistant did not give back: labels") {
				t.Fatalf("the audit log does not name the field: %s", audit)
			}
		})
	}
	t.Run("automation back on", func(t *testing.T) {
		t.Parallel()
		d := &deletables[2]
		r, accessToken := startDeletionServer(t, d, d.stored(t, "light.allowed"), nil)
		r.home.Mu.Lock()
		r.home.States[d.entity] = "off"
		r.home.RestoreOn = true
		r.home.Mu.Unlock()
		if _, isError := r.approvedDeletion(t, accessToken, d); isError {
			t.Fatal("the deletion failed")
		}
		made := r.changes(t)
		if got := r.undo(t, made[0].ID); got.status == http.StatusOK {
			t.Fatalf("undo: status %d: %s", got.status, got.body)
		}
		if _, ok := r.storedItem(d); ok || r.deletesSent(d) != 2 {
			t.Fatalf("the automation that came back on stays: %d DELETEs", r.deletesSent(d))
		}
		if audit := r.auditText(t); !strings.Contains(audit, `"event":"change_undo_failed"`) || !strings.Contains(audit, "deleted again") {
			t.Fatalf("the audit log: %s", audit)
		}
	})
}

// What ha-airlock wrote is on the card until ha-airlock deletes it, and on
// it again once the deletion is undone.
func TestServedWrittenLeavesOutWhatHaAirlockDeleted(t *testing.T) {
	t.Parallel()
	d := &deletables[2]
	r, accessToken := startDeletionServer(t, d, automationConfig(t, []any{lightOn("light.allowed")}, []any{turnOn("light.allowed")}), nil)
	args := map[string]any{"name": "Night", "triggers": []any{lightOn("light.allowed")}, "actions": []any{turnOn("light.allowed")}}
	r.callToolWith(t, accessToken, "automation_create", args)
	waiting := r.approvals(t)
	if len(waiting) != 1 {
		t.Fatalf("%d waiting", len(waiting))
	}
	r.decide(t, waiting[0].ID, true)
	if _, isError := r.callToolWith(t, accessToken, "automation_create", args); isError {
		t.Fatal("the creation failed")
	}
	created := r.journal(t)[0]
	written := func() []string {
		got := r.apiRequest(t, http.MethodGet, "/api/v1/written", "admin-user-id", "system-admin", r.pageToken(t))
		var out struct {
			Items []struct {
				Key string `json:"key"`
			} `json:"items"`
		}
		if err := json.Unmarshal([]byte(got.body), &out); err != nil {
			t.Fatalf("written: %v: %s", err, got.body)
		}
		keys := make([]string, 0, len(out.Items))
		for _, it := range out.Items {
			keys = append(keys, it.Key)
		}
		return keys
	}
	if !slices.Contains(written(), created.Key) {
		t.Fatalf("the creation is not on the card: %v", written())
	}
	deleting := deletable{domain: "automation", platform: "automation", key: created.Key, entity: created.Object, store: d.store}
	if _, isError := r.approvedDeletion(t, accessToken, &deleting); isError {
		t.Fatal("the deletion failed")
	}
	if slices.Contains(written(), created.Key) {
		t.Fatalf("what ha-airlock deleted is on the card: %v", written())
	}
	// Held again under the key, the object runs: it is listed under the
	// deletion and decided.
	r.home.Mu.Lock()
	r.home.Automations[created.Key] = `{"id":"` + created.Key + `","alias":"Night","triggers":[],"actions":[]}`
	r.home.Mu.Unlock()
	if !slices.Contains(written(), created.Key) {
		t.Fatalf("an object held again after its deletion is not on the card: %v", written())
	}
	r.home.Mu.Lock()
	delete(r.home.Automations, created.Key)
	r.home.Mu.Unlock()
	made := r.changes(t)
	if got := r.undo(t, made[0].ID); got.status != http.StatusOK {
		t.Fatalf("undo: %d %s", got.status, got.body)
	}
	if !slices.Contains(written(), created.Key) {
		t.Fatalf("the undone deletion did not bring the creation back on the card: %v", written())
	}
}

// A deletion whose entry Home Assistant keeps is made and on record,
// unconfirmed, and can be undone: the POST takes the entry up again.
func TestServedDeletionWhoseEntityStaysIsUndoable(t *testing.T) {
	t.Parallel()
	d := &deletables[1]
	r, accessToken := startDeletionServer(t, d, d.stored(t, "light.allowed"), nil)
	r.home.Mu.Lock()
	r.home.KeepEntryOnDelete = true
	r.home.Mu.Unlock()
	text, isError := r.approvedDeletion(t, accessToken, d)
	if isError || !strings.Contains(text, "unconfirmed") {
		t.Fatalf("isError %t: %s", isError, text)
	}
	if journal := r.journal(t); len(journal) != 1 || journal[0].Unconfirmed == "" || journal[0].Failed != "" {
		t.Fatalf("the journal: %+v", journal)
	}
	made := r.changes(t)
	if got := r.undo(t, made[0].ID); got.status != http.StatusOK || r.restSent(http.MethodPost+" /api/config/script/config/") != 1 {
		t.Fatalf("undo: status %d: %s", got.status, got.body)
	}
	if _, ok := r.storedItem(d); !ok {
		t.Fatal("the undo did not create the script again")
	}
}

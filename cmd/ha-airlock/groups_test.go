// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
)

// groupHome is a Home Assistant of one group and the entities beside it:
// entries by entity, and each state's attributes.
type groupHome struct {
	entries, attributes map[string]string
}

// plainEntry is a registry entry of a light with the platform and what else
// the entry holds, as further JSON members.
func plainEntry(id, platform, more string) string {
	if more != "" {
		more = "," + more
	}
	return `{"id":"e-` + id + `","entity_id":"` + id + `","labels":[],"device_id":null,"area_id":null,"platform":"` + platform +
		`","name":null,"original_name":"X","device_class":null,"original_device_class":null,"entity_category":null` + more + `}`
}

// lampsBeside adds light.a and light.b of the platform to the group's own
// entry and state.
func lampsBeside(group, platform, entryMore, attributes string) groupHome {
	return groupHome{
		entries: map[string]string{
			group:     plainEntry(group, platform, entryMore),
			"light.a": plainEntry("light.a", "demo", ""), "light.b": plainEntry("light.b", "demo", ""),
		},
		attributes: map[string]string{group: attributes, "light.a": `{}`, "light.b": `{}`},
	}
}

// putGroup makes the stand-in hold the home; config/entity_registry/get
// answers for group.
func (r *running) putGroup(group string, h groupHome) {
	var list, entries, states []string //nolint:prealloc // a handful
	for id, e := range h.entries {
		list = append(list, e)
		entries = append(entries, `"`+id+`":`+e)
	}
	for id, a := range h.attributes {
		states = append(states, `{"entity_id":"`+id+`","state":"on","attributes":`+a+`}`)
	}
	for _, id := range []string{"light.ghost"} {
		entries = append(entries, `"`+id+`":null`)
	}
	r.put(map[string]string{
		"config/entity_registry/get":         h.entries[group],
		"config/entity_registry/get_entries": "{" + strings.Join(entries, ",") + "}",
		"config/entity_registry/list":        "[" + strings.Join(list, ",") + "]",
		"get_states":                         "[" + strings.Join(states, ",") + "]",
	})
}

const hueRoom = `"translation_key":"hue_grouped_light"`

// groupsOf are the four providers of a group as Home Assistant states
// each: a Hue room by its attribute entity_id (hue/v2/group.py:143-162),
// a ZHA group and an MQTT entity with group by group_entities
// (helpers/entity.py:1153-1157), a group of the integration group by
// entity_id (group/light.py:150-152), all @54d338d0c8d.
func groupsOf() map[string]groupHome {
	const members = `["light.a","light.b"]`
	return map[string]groupHome{
		"hue":   lampsBeside("light.all", "hue", hueRoom, `{"is_hue_group":true,"entity_id":`+members+`}`),
		"zha":   lampsBeside("light.all", "zha", `"capabilities":{"group_entities":`+members+`}`, `{"group_entities":`+members+`}`),
		"mqtt":  lampsBeside("light.all", "mqtt", `"capabilities":{"group_entities":`+members+`}`, `{"group_entities":`+members+`}`),
		"group": lampsBeside("light.all", "group", "", `{"entity_id":`+members+`}`),
	}
}

func lightsAllowed() string {
	return rule("lights", `{"profile":"local"}`, `{"domains":["light"]}`, "control", "allow")
}

func onLight(id, effect string) string {
	return rule(effect+"-"+strings.TrimPrefix(id, "light."), `{}`, `{"entities":["`+id+`"]}`, "control", effect)
}

// A rule that denies one member of a group refuses the group before anything is sent,
// on the server as main builds it, whichever integration provides the
// group. The control: without that rule the group is switched, by one
// call on the group alone.
func TestServedGroupIsDecidedByEveryMember(t *testing.T) {
	t.Parallel()
	for name, home := range groupsOf() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.putGroup("light.all", home)
			r.setRules(t, readEverything, lightsAllowed())
			accessToken := r.authorize(t, "local")
			call := map[string]any{"entity_id": "light.all"}

			text, isError := r.callToolWith(t, accessToken, "light_turn_off", call)
			sent := serviceCalls(r.home, "light.turn_off")
			if decision, _, _ := r.lastRecord(t, "light_turn_off"); isError || decision != "allow" || len(sent) != 1 || strings.Contains(string(sent[0]), "light.a\"") {
				t.Fatalf("control: isError %t, decision %q, sent %s: %s", isError, decision, sent, text)
			}
			if facts := r.lastFacts(t, "light_turn_off"); !strings.Contains(facts, "light.a") || !strings.Contains(facts, "light.b") {
				t.Errorf("the record does not name the members: %q", facts)
			}

			r.setRules(t, readEverything, lightsAllowed(), onLight("light.b", "deny"))
			text, isError = r.callToolWith(t, accessToken, "light_turn_off", call)
			decision, deciding, result := r.lastRecord(t, "light_turn_off")
			if !isError || decision != "deny" || !slices.Equal(deciding, []string{"deny-b"}) || !strings.Contains(result, "light.b") || strings.Contains(text, "light.b") {
				t.Errorf("isError %t, decision %q by %v, result %q: %s", isError, decision, deciding, result, text)
			}
			if n := len(serviceCalls(r.home, "light.turn_off")); n != 1 {
				t.Errorf("a refused call was sent: %d", n)
			}
			// The in-force view and the forecast say the same as the gate.
			_, shown, _ := r.inForce(t, "&class=control&q=light.all")
			if len(shown.Rows) != 1 || !sameAsRecord(shown.Rows[0].Classes["control"], decision, deciding) {
				t.Errorf("in force shows %+v", shown.Rows)
			}
			if w := r.whatIf(t, "light_turn_off", call); w.Effect != "deny" || !slices.Equal(w.Rules, deciding) {
				t.Errorf("what-if says %+v", w)
			}
		})
	}
}

// A rule for the group alone switches it: a member no rule is about goes with
// the group and stays closed alone. One the group's rule takes out by its
// exceptions refuses the group as a denial does, and a garage door without a
// rule of its own makes it wait.
func TestServedGroupTakesMembersWithoutARuleAlong(t *testing.T) {
	t.Parallel()
	for name, home := range groupsOf() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.putGroup("light.all", home)
			room := rule("room", `{"profile":"local"}`, `{"entities":["light.all"]}`, "control", "allow")
			r.setRules(t, readEverything, room)
			accessToken := r.authorize(t, "local")
			call := map[string]any{"entity_id": "light.all"}

			text, isError := r.callToolWith(t, accessToken, "light_turn_off", call)
			decision, deciding, _ := r.lastRecord(t, "light_turn_off")
			if isError || decision != "allow" || !slices.Equal(deciding, []string{"room"}) || len(serviceCalls(r.home, "light.turn_off")) != 1 {
				t.Fatalf("isError %t, decision %q by %v: %s", isError, decision, deciding, text)
			}
			_, shown, _ := r.inForce(t, "&class=control&q=light.all")
			if len(shown.Rows) != 1 || !sameAsRecord(shown.Rows[0].Classes["control"], decision, deciding) {
				t.Errorf("in force shows %+v", shown.Rows)
			}
			if _, isError := r.callToolWith(t, accessToken, "light_turn_off", map[string]any{"entity_id": "light.a"}); !isError {
				t.Error("the member alone was switched")
			}

			r.setRules(t, readEverything, strings.Replace(room, `"except":{}`, `"except":{"entities":["light.b"]}`, 1))
			text, isError = r.callToolWith(t, accessToken, "light_turn_off", call)
			decision, deciding, result := r.lastRecord(t, "light_turn_off")
			if !isError || decision != "deny" || !slices.Equal(deciding, []string{"room"}) || !strings.Contains(result, "light.b") || strings.Contains(text, "light.b") {
				t.Errorf("excepted: isError %t, decision %q by %v, result %q: %s", isError, decision, deciding, result, text)
			}
			if n := len(serviceCalls(r.home, "light.turn_off")); n != 1 {
				t.Errorf("a refused call was sent: %d", n)
			}
		})
	}
	t.Run("garage", func(t *testing.T) {
		t.Parallel()
		r := startServer(t, `{"public_url":"`+publicURL+`"}`)
		r.putGroup("cover.all", groupHome{
			entries: map[string]string{
				"cover.all": plainEntry("cover.all", "group", ""),
				"cover.one": strings.Replace(plainEntry("cover.one", "demo", ""), `"original_device_class":null`, `"original_device_class":"garage"`, 1),
			},
			attributes: map[string]string{"cover.all": `{"entity_id":["cover.one"],"supported_features":15}`, "cover.one": `{}`},
		})
		r.setRules(t, readEverything, rule("covers", `{"profile":"local"}`, `{"entities":["cover.all"]}`, "control", "allow"))
		text, _ := r.callToolWith(t, r.authorize(t, "local"), "cover_open_cover", map[string]any{"entity_id": "cover.all"})
		if !strings.HasPrefix(text, "NOT RUN YET") || len(serviceCalls(r.home, "cover.open_cover")) != 0 {
			t.Errorf("does not wait: %s", text)
		}
	})
}

// A member the rules ask about makes the group wait. The owner is shown
// each member, and the approval is for those members: when the group
// holds another by the time it is used, the call waits again.
func TestServedGroupApprovalIsForItsMembers(t *testing.T) {
	t.Parallel()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	home := groupsOf()["hue"]
	home.entries["light.c"] = plainEntry("light.c", "demo", "")
	home.attributes["light.c"] = `{}`
	r.putGroup("light.all", home)
	r.setRules(t, readEverything, lightsAllowed(), onLight("light.b", "ask"))
	accessToken := r.authorize(t, "local")
	call := map[string]any{"entity_id": "light.all"}

	approve := func(members ...string) {
		t.Helper()
		if text, _ := r.callToolWith(t, accessToken, "light_turn_off", call); !strings.HasPrefix(text, "NOT RUN YET") {
			t.Fatalf("does not wait: %s", text)
		}
		waiting := r.approvals(t)
		if len(waiting) != 1 {
			t.Fatalf("%d calls wait", len(waiting))
		}
		var shown []struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(waiting[0].Entities, &shown); err != nil {
			t.Fatal(err)
		}
		ids := make([]string, 0, len(shown))
		for _, e := range shown {
			ids = append(ids, e.ID)
		}
		if !slices.Equal(ids, append([]string{"light.all"}, members...)) {
			t.Fatalf("the page shows %v", ids)
		}
		if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
			t.Fatalf("approve: %d %s", got.status, got.body)
		}
	}
	approve("light.a", "light.b")
	if text, isError := r.callToolWith(t, accessToken, "light_turn_off", call); isError || len(serviceCalls(r.home, "light.turn_off")) != 1 {
		t.Fatalf("control: the approved call did not run: %s", text)
	}

	approve("light.a", "light.b")
	home.attributes["light.all"] = `{"is_hue_group":true,"entity_id":["light.a","light.b","light.c"]}`
	r.putGroup("light.all", home)
	if text, _ := r.callToolWith(t, accessToken, "light_turn_off", call); !strings.HasPrefix(text, "NOT RUN YET") || len(serviceCalls(r.home, "light.turn_off")) != 1 {
		t.Fatalf("ran with another member than approved: %s", text)
	}
}

// A group whose members cannot all be told is not controlled, whatever a
// rule says, and neither the owner nor Home Assistant is asked.
func TestServedGroupWithoutReadableMembersIsRefused(t *testing.T) {
	t.Parallel()
	wrapped := lampsBeside("light.all", "group", "", `{"entity_id":["light.a","light.b"]}`)
	wrapped.entries["light.b"] = plainEntry("light.b", "switch_as_x", "")
	for name, home := range map[string]groupHome{
		"unavailable room":           lampsBeside("light.all", "hue", hueRoom, `{}`),
		"room of the first bridge":   lampsBeside("light.all", "hue", "", `{"is_hue_group":true}`),
		"unavailable group":          lampsBeside("light.all", "group", "", `{}`),
		"no list":                    lampsBeside("light.all", "zha", "", `{"group_entities":"light.a"}`),
		"no entity id":               lampsBeside("light.all", "zha", "", `{"group_entities":["light.a","a lamp"]}`),
		"a number":                   lampsBeside("light.all", "mqtt", "", `{"group_entities":["light.a",7]}`),
		"no member":                  lampsBeside("light.all", "mqtt", "", `{"group_entities":[]}`),
		"registry names another":     lampsBeside("light.all", "zha", `"capabilities":{"group_entities":["light.ghost"]}`, `{"group_entities":["light.a"]}`),
		"unknown member":             lampsBeside("light.all", "group", "", `{"entity_id":["light.a","light.ghost"]}`),
		"itself":                     lampsBeside("light.all", "group", "", `{"entity_id":["light.a","light.all"]}`),
		"member that acts on others": wrapped,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.putGroup("light.all", home)
			r.setRules(t, readEverything, lightsAllowed())
			accessToken := r.authorize(t, "local")
			text, isError := r.callToolWith(t, accessToken, "light_turn_off", map[string]any{"entity_id": "light.all"})
			if decision, _, _ := r.lastRecord(t, "light_turn_off"); !isError || decision != "forwards" || len(serviceCalls(r.home, "light.turn_off")) != 0 || len(r.approvals(t)) != 0 {
				t.Fatalf("isError %t, decision %q: %s", isError, decision, text)
			}
		})
	}
}

// A cover group without a class that holds a garage door is held as the
// door is: it waits under a rule that allows it, and the remote profile
// does not reach it. The control is the same group over a blind.
func TestServedGroupOfAGuardedMemberIsUnderTheLockMinimum(t *testing.T) {
	t.Parallel()
	for class, guarded := range map[string]bool{"garage": true, "blind": false} {
		t.Run(class, func(t *testing.T) {
			t.Parallel()
			home := groupHome{
				entries: map[string]string{
					"cover.all":  plainEntry("cover.all", "group", ""),
					"cover.one":  strings.Replace(plainEntry("cover.one", "demo", ""), `"original_device_class":null`, `"original_device_class":"`+class+`"`, 1),
					"cover.shed": plainEntry("cover.shed", "demo", ""),
				},
				attributes: map[string]string{
					"cover.all": `{"entity_id":["cover.shed","cover.one"],"supported_features":15}`, "cover.one": `{}`, "cover.shed": `{}`,
				},
			}
			r := startServer(t, `{"public_url":"`+publicURL+`"}`)
			r.putGroup("cover.all", home)
			covers := `{"domains":["cover"]}`
			r.setRules(t, readEverything, rule("near", `{"profile":"local"}`, covers, "control", "allow"), rule("far", `{"profile":"remote"}`, covers, "control", "allow"))
			call := map[string]any{"entity_id": "cover.all"}
			text, _ := r.callToolWith(t, r.authorize(t, "local"), "cover_open_cover", call)
			if waits := strings.HasPrefix(text, "NOT RUN YET"); waits != guarded {
				t.Errorf("waits %t: %s", waits, text)
			}
			before := len(serviceCalls(r.home, "cover.open_cover"))
			text, isError := r.callToolWith(t, r.authorize(t, "remote"), "cover_open_cover", call)
			decision, _, _ := r.lastRecord(t, "cover_open_cover")
			if sent := len(serviceCalls(r.home, "cover.open_cover")) - before; isError != guarded || (decision == "remote_profile") != guarded || (sent == 0) != guarded {
				t.Errorf("remote: isError %t, decision %q, sent %d: %s", isError, decision, sent, text)
			}
		})
	}
}

// holdRoom adds light.room, a Hue room, to a server of the scene tests:
// it lies under the label the rules open, as light.allowed does.
func (r *running) holdRoom(members string) {
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	entry := strings.Replace(sceneEntity("light.room", "hue", "null", "null", "null", "airlock"), `{`, `{`+hueRoom+`,`, 1)
	var entries map[string]json.RawMessage
	if err := json.Unmarshal([]byte(r.home.CoreResults["config/entity_registry/get_entries"]), &entries); err != nil {
		panic(err)
	}
	entries["light.room"] = json.RawMessage(entry)
	raw, err := json.Marshal(entries)
	if err != nil {
		panic(err)
	}
	r.home.CoreResults["config/entity_registry/get_entries"] = string(raw)
	r.home.CoreResults["config/entity_registry/list"] = strings.Replace(r.home.CoreResults["config/entity_registry/list"], "[", "["+entry+",", 1)
	r.home.CoreResults["get_states"] = "[" + sceneStates + `,{"entity_id":"light.room","state":"on","attributes":{"is_hue_group":true,"entity_id":` + members + `}}]`
}

// A scene ha-airlock writes that names a group is decided by the group's
// members as well: one a rule denies, or one under the lock minimum,
// refuses the scene, and the owner is shown each member. The control is
// the same scene over a group of allowed members.
func TestServedSceneWriteDecidesTheMembersOfAGroup(t *testing.T) {
	t.Parallel()
	for members, decision := range map[string]string{
		`["light.allowed","light.hidden"]`:  "",
		`["light.allowed","light.denied"]`:  "deny",
		`["light.allowed","lock.x"]`:        "lock_minimum",
		`["light.allowed","light.nowhere"]`: "forwards",
	} {
		t.Run(members, func(t *testing.T) {
			t.Parallel()
			r, accessToken := startSceneServer(t, map[string]string{}, nil)
			r.holdRoom(members)
			text, isError := r.callToolWith(t, accessToken, "scene_create", map[string]any{"name": "Night", "entities": map[string]any{"light.room": "on"}})
			waiting := r.waitingScenes(t)
			if decision == "" {
				if isError || len(waiting) != 1 {
					t.Fatalf("isError %t, %d wait: %s", isError, len(waiting), text)
				}
				var shown []string //nolint:prealloc // a handful
				for _, e := range waiting[0].Entities {
					shown = append(shown, e.ID)
				}
				if !slices.Equal(shown, []string{"light.room", "light.allowed", "light.hidden"}) {
					t.Errorf("the page shows %v", shown)
				}
				return
			}
			if got, _, result := r.lastRecord(t, "scene_create"); !isError || got != decision || len(waiting) != 0 || len(r.scenePosts()) != 0 {
				t.Errorf("isError %t, decision %q, %q, %d wait: %s", isError, got, result, len(waiting), text)
			}
		})
	}
}

// A script or an automation that acts on a group runs only where the
// rules let every member be controlled; the record holds the members. One
// that holds a lock waits for the owner.
func TestServedRunsAreDecidedByTheMembersOfAGroup(t *testing.T) {
	t.Parallel()
	for _, k := range runKinds() {
		t.Run(k.tool, func(t *testing.T) {
			t.Parallel()
			r, local := startScriptRunServerLocal(t)
			r.setRules(t, readEverything,
				rule("runs", `{"profile":"local"}`, `{"entities":["script.evening","automation.evening","light.room","light.allowed","light.unmatched","lock.x"]}`, "control", "allow"),
				onLight("light.denied", "deny"))
			k.store(r, k.config(t, turnOn("light.room")))

			r.holdRoom(`["light.allowed","light.unmatched"]`)
			if text, isError := r.callToolWith(t, local, k.tool, k.args()); isError || k.sent(r) != 1 {
				t.Fatalf("control: isError %t, sent %d: %s", isError, k.sent(r), text)
			}
			if facts := r.lastFacts(t, k.tool); !strings.Contains(facts, `"light.room":["light.allowed","light.unmatched"]`) {
				t.Errorf("the record does not hold the members: %s", facts)
			}

			r.holdRoom(`["light.allowed","light.denied"]`)
			text, isError := r.callToolWith(t, local, k.tool, k.args())
			if decision, _, result := r.lastRecord(t, k.tool); !isError || decision != "deny" || !strings.Contains(result, "light.denied") || k.sent(r) != 1 {
				t.Errorf("a denied member: isError %t, decision %q, %q, sent %d: %s", isError, decision, result, k.sent(r), text)
			}

			r.holdRoom(`["light.allowed","lock.x"]`)
			if text, _ := r.callToolWith(t, local, k.tool, k.args()); !strings.HasPrefix(text, "NOT RUN YET") || k.sent(r) != 1 {
				t.Errorf("a lock among the members: sent %d: %s", k.sent(r), text)
			}
		})
	}
}

// A work session covers a group as it covers each member: one that holds
// an entity under the lock minimum waits although the session is open, and
// so does a new name for a group that waits for one of its members, as the
// next approval would show it. A member a rule asks about is covered as it
// is where the call names it.
func TestServedSessionCoversAGroupAsItsMembers(t *testing.T) {
	t.Parallel()
	for members, runs := range map[string]struct{ control, rename bool }{
		`["light.desk"]`:               {control: true, rename: true},
		`["light.desk","light.asked"]`: {control: true},
		`["light.desk","lock.door"]`:   {},
	} {
		t.Run(members, func(t *testing.T) {
			t.Parallel()
			w := startWorking(t, nil)
			w.setRules(t, append(workingRules(), rule("room", `{"profile":"local"}`, `{"entities":["light.room","lock.door"]}`, "control", "allow"))...)
			w.holdRoom(members)
			w.open(t)
			if got := w.ran(t, "light_turn_off", map[string]any{"entity_id": "light.room"}); got != runs.control {
				t.Errorf("control ran %t, want %t", got, runs.control)
			}
			if got := w.ran(t, "entity_update", map[string]any{"entity_id": "light.room", "name": "Everything"}); got != runs.rename {
				t.Errorf("the new name ran %t, want %t", got, runs.rename)
			}
		})
	}
}

// A group that states no members for a while, as after every start of
// Home Assistant, opens nothing when they are back. One that comes back
// with other members, which the rules let in, is listed.
func TestServedGroupThatComesBackOpensNothing(t *testing.T) {
	t.Parallel()
	home := groupsOf()["group"]
	home.entries["light.c"], home.attributes["light.c"] = plainEntry("light.c", "demo", ""), `{}`
	r := launch(t, launchSpec{options: `{"public_url":"` + publicURL + `"}`, prepare: func(r *running) {
		r.home.CoreResults = map[string]string{"config/area_registry/list": "[]"}
		r.putGroup("light.all", home)
	}})
	r.setRules(t, readEverything, lightsAllowed(), onLight("light.b", "deny"))
	r.authorize(t, "local")
	pass := func(attributes string) shownOpened {
		t.Helper()
		home.attributes["light.all"] = attributes
		r.putGroup("light.all", home)
		r.fire(t, entityRegistryEv, `{"action":"update","entity_id":"light.a","changes":{"name":null}}`)
		return r.opened(t)
	}
	pass(`{"entity_id":["light.a","light.c"]}`)
	for _, i := range r.opened(t).Items {
		if got := r.acknowledge(t, [2]string{i.EntityID, i.Hash}); got.status != http.StatusOK {
			t.Fatalf("acknowledge: %d %s", got.status, got.body)
		}
	}
	if got := pass(`{}`); len(got.Items) != 0 {
		t.Errorf("without members: %+v", got.Items)
	}
	if got := pass(`{"entity_id":["light.a","light.c"]}`); len(got.Items) != 0 {
		t.Errorf("with its members back: %+v", got.Items)
	}
	// The control: from a denied member to allowed ones is an opening.
	if got := pass(`{"entity_id":["light.a","light.b"]}`); len(got.Items) != 0 {
		t.Errorf("with a denied member: %+v", got.Items)
	}
	pass(`{}`)
	if got := pass(`{"entity_id":["light.a"]}`); len(got.Items) != 1 || got.Items[0].EntityID != "light.all" {
		t.Errorf("without the denied member: %+v", got.Items)
	}
}

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"net/http"
	"strings"
	"testing"
)

const (
	// runMembers are the entities the run tests' scenes may set.
	runMembers = `{"entities":["scene.evening","light.unmatched","lock.x","script.x","light.g","light.yaml",` +
		`"switch.ha_airlock_running","switch.broker_running","light.nowhere","switch.app_as_x"]}`
	// sceneTurnOn is the tool of the run tests, and evening its call.
	sceneTurnOn = "scene_turn_on"
)

// evening is the call of the run tests: scene.evening, activated.
var evening = map[string]any{"entity_id": "scene.evening"}

// runRules allow both profiles to control the scene and every entity it
// may set, by rules that name each profile (ADR 0023, D1); light.denied
// is denied to everyone. No rule asks: what waits is raised by the gate.
var runRules = []string{
	readEverything, sceneDenied,
	rule("run-local", `{"profile":"local"}`, runMembers, "control", "allow"),
	rule("run-remote", `{"profile":"remote"}`, runMembers, "control", "allow"),
}

// lockedEvening is the scene editor's file of a scene.evening that turns a
// light on and locks a lock.
const lockedEvening = `{"id":"s1","name":"Evening","entities":{"light.unmatched":"on","lock.x":"locked"}}`

// startRunServer starts the server with the scene tests' registries, the
// run rules, and a token for each profile.
func startRunServer(t *testing.T) (r *running, local, remote string) {
	t.Helper()
	r, local = startSceneServer(t, map[string]string{}, nil)
	r.setRules(t, runRules...)
	remote = r.authorize(t, "remote")
	return r, local, remote
}

// sceneSets makes scene.evening, of Home Assistant's own platform, name
// the entities as Home Assistant states them.
func (r *running) sceneSets(members string) {
	r.put(map[string]string{
		"config/entity_registry/get": storedSceneEntry,
		"get_states":                 "[" + sceneStates + `,{"entity_id":"scene.evening","state":"unknown","attributes":{"entity_id":` + members + `}}]`,
	})
}

// activations is how many times Home Assistant was asked to activate a scene.
func (r *running) activations() int {
	return len(serviceCalls(r.home, "scene.turn_on"))
}

// A scene is activated only where the owner's rules let ha-airlock control
// every entity it sets, read as Home Assistant runs it, on the server as
// main builds it (ADR 0026, decision 1): one entity denied, unmatched, of
// ha-airlock's own App, of the hassio integration or unknown refuses the
// run before anything is sent or parked, and the client is not told which.
// The control: a scene whose entities are all allowed runs at once.
func TestServedSceneRunIsDecidedOverEveryEntityItNames(t *testing.T) {
	t.Parallel()
	r, local, _ := startRunServer(t)
	r.sceneSets(`["light.unmatched"]`)
	if text, isError := r.callToolWith(t, local, sceneTurnOn, evening); isError || strings.HasPrefix(text, "NOT RUN YET") || r.activations() != 1 {
		t.Fatalf("control: isError %t, sent %d: %s", isError, r.activations(), text)
	}
	if decision, _, _ := r.lastRecord(t, sceneTurnOn); decision != "allow" {
		t.Fatalf("control recorded %q", decision)
	}
	for member, want := range map[string]string{
		"light.denied":              "deny",
		"light.allowed":             "deny",
		"switch.ha_airlock_running": "own_app",
		"switch.broker_running":     "hassio_entity",
		"light.nowhere":             "unknown_entity",
		// The own App's entity that also forwards is refused as the own
		// App's, never asked for as unread.
		"switch.app_as_x": "own_app",
	} {
		r.sceneSets(`["light.unmatched","` + member + `"]`)
		text, isError := r.callToolWith(t, local, sceneTurnOn, evening)
		decision, _, result := r.lastRecord(t, sceneTurnOn)
		if !isError || decision != want || !strings.Contains(result, member) || strings.Contains(text, member) {
			t.Errorf("%s: isError %t, recorded %q %q, told %q", member, isError, decision, result, text)
		}
		if waiting := r.approvals(t); len(waiting) != 0 {
			t.Errorf("%s: a refused run waits: %+v", member, waiting)
		}
	}
	if n := r.activations(); n != 1 {
		t.Errorf("a refused run was sent: %d activations", n)
	}
}

// A scene that sets a lock is the control of that lock (ADR 0026,
// decision 3): under a rule that allows it, the run waits for the owner,
// who is shown the lock among the entities, and runs once approved; a
// client of the remote profile is refused it, with nothing parked or
// sent. The control: the same scene without the lock runs at once for
// both profiles.
func TestServedSceneNamingALockWaitsAndIsRefusedRemote(t *testing.T) {
	t.Parallel()
	r, local, remote := startRunServer(t)
	r.sceneSets(`["light.unmatched"]`)
	r.putScene("s1", `{"id":"s1","name":"Evening","entities":{"light.unmatched":"on"}}`)
	for _, token := range []string{local, remote} {
		if text, isError := r.callToolWith(t, token, sceneTurnOn, evening); isError || strings.HasPrefix(text, "NOT RUN YET") {
			t.Fatalf("control: isError %t: %s", isError, text)
		}
	}
	r.sceneSets(`["light.unmatched","lock.x"]`)
	r.putScene("s1", lockedEvening)
	text, isError := r.callToolWith(t, remote, sceneTurnOn, evening)
	if decision, _, _ := r.lastRecord(t, sceneTurnOn); !isError || decision != "remote_profile" || len(r.approvals(t)) != 0 {
		t.Fatalf("remote: isError %t, recorded %q, waiting %d: %s", isError, decision, len(r.approvals(t)), text)
	}
	if text, _ := r.callToolWith(t, local, sceneTurnOn, evening); !strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("a scene with a lock does not wait: %s", text)
	}
	waiting := r.approvals(t)
	if len(waiting) != 1 || waiting[0].Summary != "Activate scene.evening, which sets each entity listed below. It sets lock.x to: locked" ||
		!strings.Contains(string(waiting[0].Entities), `"lock.x"`) || !strings.Contains(string(waiting[0].Entities), `"light.unmatched"`) {
		t.Fatalf("the page shows %+v", waiting)
	}
	if n := r.activations(); n != 2 {
		t.Fatalf("sent before the approval: %d activations", n)
	}
	if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
		t.Fatalf("approve: status %d: %s", got.status, got.body)
	}
	if text, isError := r.callToolWith(t, local, sceneTurnOn, evening); isError || strings.HasPrefix(text, "NOT RUN YET") || r.activations() != 3 {
		t.Fatalf("after the approval: isError %t, sent %d: %s", isError, r.activations(), text)
	}
}

// What the gate cannot read whole of a scene never runs without the
// owner's approval, and is refused to the remote profile (ADR 0026,
// decision 2): a scene that sets a script, a group that forwards, an
// entity without a registry entry, a scene of another integration, and a
// state that names no entities. The page says that not everything is
// read. The control is the scene read whole, which runs at once.
func TestServedSceneThatCannotBeReadWaitsAndIsRefusedRemote(t *testing.T) {
	t.Parallel()
	for name, set := range map[string]func(r *running){
		"a script":      func(r *running) { r.sceneSets(`["light.unmatched","script.x"]`) },
		"a group":       func(r *running) { r.sceneSets(`["light.unmatched","light.g"]`) },
		"no entry":      func(r *running) { r.sceneSets(`["light.unmatched","light.yaml"]`) },
		"no entity ids": func(r *running) { r.sceneSets(`"light.unmatched"`) },
		"another platform": func(r *running) {
			r.sceneSets(`["light.unmatched"]`)
			r.put(map[string]string{"config/entity_registry/get": strings.Replace(storedSceneEntry, `"homeassistant"`, `"hue"`, 1)})
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r, local, remote := startRunServer(t)
			r.sceneSets(`["light.unmatched"]`)
			if text, isError := r.callToolWith(t, local, sceneTurnOn, evening); isError || strings.HasPrefix(text, "NOT RUN YET") {
				t.Fatalf("control: isError %t: %s", isError, text)
			}
			set(r)
			text, isError := r.callToolWith(t, remote, sceneTurnOn, evening)
			if decision, _, _ := r.lastRecord(t, sceneTurnOn); !isError || decision != "remote_profile" || len(r.approvals(t)) != 0 {
				t.Fatalf("remote: isError %t, recorded %q: %s", isError, decision, text)
			}
			if text, _ := r.callToolWith(t, local, sceneTurnOn, evening); !strings.HasPrefix(text, "NOT RUN YET") {
				t.Fatalf("local does not wait: %s", text)
			}
			waiting := r.approvals(t)
			if len(waiting) != 1 || !strings.Contains(waiting[0].Summary, "cannot read everything it does") {
				t.Fatalf("the page shows %+v", waiting)
			}
			if n := r.activations(); n != 1 {
				t.Fatalf("sent before the approval: %d activations", n)
			}
			if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
				t.Fatalf("approve: status %d: %s", got.status, got.body)
			}
			if text, isError := r.callToolWith(t, local, sceneTurnOn, evening); isError || r.activations() != 2 {
				t.Fatalf("after the approval: isError %t, sent %d: %s", isError, r.activations(), text)
			}
		})
	}
}

// An approval is for the scene as the gate read it (ADR 0026, decision
// 5): changed after the approval, the scene waits again and nothing is
// sent; set back to what was approved, it runs.
func TestAnApprovedRunDoesNotRunChangedContent(t *testing.T) {
	t.Parallel()
	r, local, _ := startRunServer(t)
	r.sceneSets(`["light.unmatched","lock.x"]`)
	if text, _ := r.callToolWith(t, local, sceneTurnOn, evening); !strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("does not wait: %s", text)
	}
	waiting := r.approvals(t)
	if len(waiting) != 1 {
		t.Fatalf("waiting %+v", waiting)
	}
	if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
		t.Fatalf("approve: status %d: %s", got.status, got.body)
	}
	r.sceneSets(`["lock.x"]`)
	if text, _ := r.callToolWith(t, local, sceneTurnOn, evening); !strings.HasPrefix(text, "NOT RUN YET") || r.activations() != 0 {
		t.Fatalf("an approval for other content ran: sent %d: %s", r.activations(), text)
	}
	r.sceneSets(`["light.unmatched","lock.x"]`)
	if text, isError := r.callToolWith(t, local, sceneTurnOn, evening); isError || strings.HasPrefix(text, "NOT RUN YET") || r.activations() != 1 {
		t.Fatalf("the approved content: isError %t, sent %d: %s", isError, r.activations(), text)
	}
}

// A scene that sets a lock shows the owner what it sets the lock to, in the
// owner's language, and the approval is for that state (ADR 0026, decision
// 5): the scene changed from locking to unlocking after the approval waits
// again, and set back it runs. The record of the decision states it too.
func TestAnApprovedSceneDoesNotSetALockToAnotherState(t *testing.T) {
	t.Parallel()
	r, local, _ := startRunServer(t)
	r.sceneSets(`["light.unmatched","lock.x"]`)
	stored := func(state string) string {
		return `{"id":"s1","name":"Evening","entities":{"light.unmatched":"on","lock.x":{"state":"` + state + `"}}}`
	}
	r.putScene("s1", stored("locked"))
	if text, _ := r.callToolWith(t, local, sceneTurnOn, evening); !strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("does not wait: %s", text)
	}
	const shown = "Activate scene.evening, which sets each entity listed below. It sets lock.x to: locked"
	waiting := r.approvals(t)
	if len(waiting) != 1 || waiting[0].Summary != shown {
		t.Fatalf("the page shows %+v, want %q", waiting, shown)
	}
	if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
		t.Fatalf("approve: status %d: %s", got.status, got.body)
	}
	if text := r.auditText(t); !strings.Contains(text, `"result":"`+shown+`"`) {
		t.Fatalf("the decision's record does not state it: %s", text)
	}
	r.putScene("s1", stored("unlocked"))
	if text, _ := r.callToolWith(t, local, sceneTurnOn, evening); !strings.HasPrefix(text, "NOT RUN YET") || r.activations() != 0 {
		t.Fatalf("an approval to lock unlocked: sent %d: %s", r.activations(), text)
	}
	if waiting := r.approvals(t); len(waiting) != 1 || !strings.HasSuffix(waiting[0].Summary, "to: unlocked") {
		t.Fatalf("the page shows %+v", waiting)
	}
	r.putScene("s1", stored("locked"))
	if text, isError := r.callToolWith(t, local, sceneTurnOn, evening); isError || strings.HasPrefix(text, "NOT RUN YET") || r.activations() != 1 {
		t.Fatalf("the approved state: isError %t, sent %d: %s", isError, r.activations(), text)
	}
}

// The page's forecast of a run says what the gate does with it, for each
// of its outcomes: it runs, it waits, it is refused; nothing is sent.
func TestServedSceneRunWhatIfAgreesWithTheGate(t *testing.T) {
	t.Parallel()
	// The forecast is asked for the one client the page knows of.
	r, _ := startSceneServer(t, map[string]string{}, nil)
	r.setRules(t, runRules...)
	for members, want := range map[string]struct {
		effect, stop string
		approval     bool
	}{
		`["light.unmatched"]`:                 {"allow", "", false},
		`["light.unmatched","lock.x"]`:        {"ask", "", true},
		`["light.unmatched","script.x"]`:      {"ask", "", true},
		`["light.unmatched","light.denied"]`:  {"deny", "", false},
		`["light.unmatched","light.nowhere"]`: {"deny", "unknown_entity", false},
	} {
		r.sceneSets(members)
		shown := r.whatIf(t, sceneTurnOn, evening)
		if shown.Effect != want.effect || shown.Stop != want.stop || shown.NeedsApproval != want.approval {
			t.Errorf("%s: forecast %+v, want %s, stop %q, approval %t", members, shown, want.effect, want.stop, want.approval)
		}
	}
	if n := r.activations(); n != 0 {
		t.Errorf("a forecast activated a scene: %d", n)
	}
}

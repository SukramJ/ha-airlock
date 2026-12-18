// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"net/http"
	"slices"
	"strings"
	"testing"
)

// startGuardedRunServer is startScriptRunServer with the lock-minimum
// fixtures beside it: the devices of guardedDevices, lock.door on the
// device given, and on the device "door" the setting switch.relock and the
// button button.start_engine, which the rules let both profiles control.
// The scripts and automations are registered by Core's own integrations
// and stored as the owner wrote them, never through ha-airlock.
func startGuardedRunServer(t *testing.T, lockDevice string) (r *running, local, remote string) {
	t.Helper()
	r, local, remote = startScriptRunServer(t)
	r.addEntries(t, map[string]string{"switch.relock": relockEntry, "button.start_engine": startEngineEntry})
	r.home.Mu.Lock()
	list := r.home.CoreResults["config/entity_registry/list"]
	r.home.CoreResults["config/entity_registry/list"] = strings.TrimSuffix(list, "]") + "," +
		sceneEntity("lock.door", "demo", `"`+lockDevice+`"`, "null", "null", "airlock") + "," + relockEntry + "," + startEngineEntry + "]"
	r.home.CoreResults["config/device_registry/list"] = guardedDevices
	r.home.Mu.Unlock()
	guarded := `{"entities":["switch.relock","button.start_engine"]}`
	r.setRules(t, append(slices.Clone(runRules), readEverythingRemote, readDenied,
		rule("runs-local", `{"profile":"local"}`, `{"entities":["script.evening","automation.evening"]}`, "control", "allow"),
		rule("runs-remote", `{"profile":"remote"}`, `{"entities":["script.evening","automation.evening"]}`, "control", "allow"),
		rule("guarded-local", `{"profile":"local"}`, guarded, "control", "allow"),
		rule("guarded-remote", `{"profile":"remote"}`, guarded, "control", "allow"),
	)...)
	return r, local, remote
}

// A script or an automation the owner wrote by hand that presses a button
// or switches a setting of a lock's device is under the lock minimum when
// it is run (ADR 0033, ADR 0034, O1), on the server as main builds it: in
// its own steps, or in those of a script it calls (ADR 0029). A rule that
// allows control of the run and of the entity makes the local run wait
// for the owner, who is shown the entity, and nothing is sent; a client of
// the remote profile is refused and nothing waits for it. The control:
// with the lock on another device, the same run goes at once for both.
func TestServedRunOverAGuardedSettingOrButtonWaitsAndIsRefusedRemotely(t *testing.T) {
	t.Parallel()
	for _, k := range runKinds() {
		for _, c := range []struct {
			lockDevice string
			guarded    bool
		}{{"door", true}, {"elsewhere", false}} {
			t.Run(k.tool+"/"+c.lockDevice, func(t *testing.T) {
				t.Parallel()
				r, local, remote := startGuardedRunServer(t, c.lockDevice)
				for _, acts := range []struct{ service, entity string }{
					{"button.press", "button.start_engine"},
					{"switch.turn_on", "switch.relock"},
				} {
					for _, called := range []bool{false, true} {
						name := acts.entity
						if called {
							name += ", called"
							k.store(r, k.config(t, callX))
							r.setCallee(t, turnOn("light.unmatched"), step(acts.service, acts.entity, nil))
						} else {
							k.store(r, k.config(t, turnOn("light.unmatched"), step(acts.service, acts.entity, nil)))
						}
						sent := k.sent(r)

						text, isError := r.callToolWith(t, remote, k.tool, k.args())
						decision, _, _ := r.lastRecord(t, k.tool)
						refused := isError && decision == "remote_profile" && len(r.approvals(t)) == 0
						if refused != c.guarded || (k.sent(r) == sent) != c.guarded {
							t.Fatalf("%s, remote: isError %t, recorded %q, sent %d after %d: %s", name, isError, decision, k.sent(r), sent, text)
						}

						sent = k.sent(r)
						text, isError = r.callToolWith(t, local, k.tool, k.args())
						decision, _, _ = r.lastRecord(t, k.tool)
						waits := !isError && strings.HasPrefix(text, "NOT RUN YET") && decision == "ask"
						if waits != c.guarded || (k.sent(r) == sent) != c.guarded {
							t.Fatalf("%s, local: isError %t, recorded %q, sent %d after %d: %s", name, isError, decision, k.sent(r), sent, text)
						}
						if !c.guarded {
							continue
						}
						waiting := r.approvals(t)
						if len(waiting) != 1 || !strings.Contains(string(waiting[0].Entities), `{"id":"`+acts.entity+`"`) {
							t.Fatalf("%s: the page shows %+v", name, waiting)
						}
						if got := r.decide(t, waiting[0].ID, false); got.status != http.StatusOK {
							t.Fatalf("%s, deny: status %d: %s", name, got.status, got.body)
						}
					}
				}
			})
		}
	}
}

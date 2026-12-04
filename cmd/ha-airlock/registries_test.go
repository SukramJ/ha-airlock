// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// startRegistryServer starts the server as main builds it, with the
// owner's rules set on the sidebar page, and a Home Assistant that answers
// with the given results.
func startRegistryServer(t *testing.T, set []string, results map[string]string, then map[string]map[string]string) *running {
	t.Helper()
	r := startServer(t, `{"public_url":"`+publicURL+`"}`)
	r.home.Mu.Lock()
	for command, result := range results {
		r.home.CoreResults[command] = result
	}
	r.home.CoreThen = then
	r.home.Mu.Unlock()
	r.setRules(t, append([]string{readEverything}, set...)...)
	return r
}

// opens is a rule that lets profile local change the kind of
// configuration, with approval, for the subject given as JSON.
func opens(kind, subject string) string {
	return `{"id":"open-` + kind + `","name":"Open ` + kind + `","enabled":true,"clients":{"profile":"local"},"subject":` +
		subject + `,"except":{},"classes":["configure:` + kind + `"],"effect":"ask"}`
}

const everything = `{"all":true}`

// sentCore returns the messages Core received of the given command type.
func (r *running) sentCore(command string) []string {
	r.home.Mu.Lock()
	defer r.home.Mu.Unlock()
	var out []string
	for _, m := range r.home.CoreMessages {
		if strings.HasPrefix(m, command+" ") {
			out = append(out, m)
		}
	}
	return out
}

const (
	kitchenArea = `{"area_id":"kitchen","name":"Kitchen","icon":null,"floor_id":null,"aliases":[],"picture":null,` +
		`"labels":["airlock"],"temperature_entity_id":null,"humidity_entity_id":null,"created_at":1,"modified_at":1}`
	kitchenRenamed = `{"area_id":"kitchen","name":"Cook","icon":null,"floor_id":null,"aliases":[],"picture":null,` +
		`"labels":["airlock"],"temperature_entity_id":null,"humidity_entity_id":null,"created_at":1,"modified_at":2}`
	bareKitchen = `{"area_id":"kitchen","name":"Kitchen","aliases":[],"labels":[],"created_at":1,"modified_at":1}`
	denArea     = `{"area_id":"den","name":"Den","icon":null,"floor_id":null,"aliases":[],"picture":null,` +
		`"labels":[],"temperature_entity_id":null,"humidity_entity_id":null,"created_at":3,"modified_at":3}`
	denLabelled = `{"area_id":"den","name":"Den","icon":null,"floor_id":null,"aliases":[],"picture":null,` +
		`"labels":["airlock"],"temperature_entity_id":null,"humidity_entity_id":null,"created_at":3,"modified_at":4}`
	labels       = `[{"label_id":"airlock","name":"Airlock","color":null,"icon":null,"description":null},{"label_id":"spare","name":"Spare","color":null,"icon":null,"description":null}]`
	labelsAfter  = `[{"label_id":"airlock","name":"Airlock","color":null,"icon":null,"description":null},{"label_id":"spare","name":"Reserve","color":null,"icon":null,"description":null}]`
	desk         = `{"entity_id":"light.desk","labels":["airlock"],"name":null,"original_name":"Desk","icon":null,"area_id":null,"platform":"hue"}`
	deskRenamed  = `{"entity_id":"light.desk","labels":["airlock"],"name":"Desk lamp","original_name":"Desk","icon":null,"area_id":null,"platform":"hue"}`
	deskUnmarked = `{"entity_id":"light.desk","labels":[],"name":null,"original_name":"Desk","icon":null,"area_id":null,"platform":"hue"}`
)

// Areas, labels and entities are changed through the server as main
// builds it: the policy file opens the kind, the call waits with its
// difference on the sidebar page, after the approval exactly the client's
// fields go to Home Assistant, the change is journalled, and an
// administrator takes it back on the sidebar page.
func TestRegistryObjectsAreChangedOnlyAfterApprovalAndAreJournalledAndUndone(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, kind, tool string
		args             map[string]string
		results          map[string]string
		then             map[string]map[string]string
		// shown is on the sidebar page while the call waits.
		shown string
		// write is the command of the change; message what it carries.
		write   string
		message []string
		object  string
		// undo is the command and what it carries when the change is
		// taken back.
		undo        string
		undoMessage []string
	}{
		{
			name: "area", kind: "area", tool: "area_update",
			args: map[string]string{"area_id": "kitchen", "name": "Cook"},
			results: map[string]string{
				"config/area_registry/list": "[" + kitchenArea + "]", "config/floor_registry/list": `[]`,
				"config/area_registry/update": kitchenRenamed,
			},
			then:  map[string]map[string]string{"config/area_registry/update": {"config/area_registry/list": "[" + kitchenRenamed + "]"}},
			shown: "Change the area kitchen", write: "config/area_registry/update",
			message: []string{`"area_id":"kitchen"`, `"name":"Cook"`}, object: "kitchen",
			undo: "config/area_registry/update", undoMessage: []string{`"area_id":"kitchen"`, `"name":"Kitchen"`},
		},
		{
			name: "area created", kind: "area", tool: "area_create",
			args: map[string]string{"name": "Den"},
			results: map[string]string{
				"config/area_registry/list": "[" + kitchenArea + "]", "config/floor_registry/list": `[]`,
				"config/area_registry/create": denArea, "config/area_registry/update": denLabelled,
				"config/area_registry/delete": `"success"`, "config/entity_registry/list": `[]`, "config/device_registry/list": `[]`,
			},
			then: map[string]map[string]string{
				"config/area_registry/create": {"config/area_registry/list": "[" + kitchenArea + "," + denArea + "]"},
				"config/area_registry/update": {"config/area_registry/list": "[" + kitchenArea + "," + denLabelled + "]"},
			},
			shown: "Create an area", write: "config/area_registry/create",
			message: []string{`"name":"Den"`}, object: "den",
			undo: "config/area_registry/delete", undoMessage: []string{`"area_id":"den"`},
		},
		{
			name: "label", kind: "label", tool: "label_update",
			args: map[string]string{"label_id": "spare", "name": "Reserve"},
			results: map[string]string{
				"config/label_registry/list": labels, "config/label_registry/update": `{"label_id":"spare","name":"Reserve"}`,
			},
			then:  map[string]map[string]string{"config/label_registry/update": {"config/label_registry/list": labelsAfter}},
			shown: "Change the label spare", write: "config/label_registry/update",
			message: []string{`"label_id":"spare"`, `"name":"Reserve"`}, object: "spare",
			undo: "config/label_registry/update", undoMessage: []string{`"label_id":"spare"`, `"name":"Spare"`},
		},
		{
			name: "entity", kind: "entity", tool: "entity_update",
			args: map[string]string{"entity_id": "light.desk", "name": "Desk lamp"},
			results: map[string]string{
				"config/entity_registry/get": desk, "config/entity_registry/update": `{"entity_entry":` + deskRenamed + `}`,
				"get_states": `[{"entity_id":"light.desk","state":"off"}]`,
			},
			then:  map[string]map[string]string{"config/entity_registry/update": {"config/entity_registry/get": deskRenamed}},
			shown: "Change the entity light.desk", write: "config/entity_registry/update",
			message: []string{`"entity_id":"light.desk"`, `"name":"Desk lamp"`}, object: "light.desk",
			undo: "config/entity_registry/update", undoMessage: []string{`"entity_id":"light.desk"`, `"name":null`},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := startRegistryServer(t, []string{opens(c.kind, everything)}, c.results, c.then)
			accessToken := r.authorize(t, "local")

			text, isError := r.callToolWith(t, accessToken, c.tool, c.args)
			if isError || !strings.HasPrefix(text, "NOT RUN YET") || len(r.sentCore(c.write)) != 0 {
				t.Fatalf("call before the approval: isError = %t, sent %v, %s", isError, r.sentCore(c.write), text)
			}
			waiting := r.approvals(t)
			if len(waiting) != 1 || waiting[0].Summary != c.shown {
				t.Fatalf("the sidebar page does not show %q: %+v", c.shown, waiting)
			}
			if got := r.decide(t, waiting[0].ID, true); got.status != http.StatusOK {
				t.Fatalf("approve: status %d: %s", got.status, got.body)
			}

			text, isError = r.callToolWith(t, accessToken, c.tool, c.args)
			written := r.sentCore(c.write)
			if isError || len(written) != 1 {
				t.Fatalf("call after the approval: isError = %t, sent %v, %s", isError, written, text)
			}
			for _, want := range c.message {
				if !strings.Contains(written[0], want) {
					t.Errorf("the change lacks %s: %s", want, written[0])
				}
			}
			if strings.Contains(written[0], `"labels"`) {
				t.Errorf("the change carries labels: %s", written[0])
			}
			if c.tool == "area_create" {
				// Nothing labels what was created: the rules decide.
				if labelled := r.sentCore("config/area_registry/update"); len(labelled) != 0 {
					t.Errorf("the new area was written to again: %v", labelled)
				}
			}
			journal, err := os.ReadFile(filepath.Join(r.dataDir, "changes.json")) //nolint:gosec // test file below t.TempDir
			if err != nil || !strings.Contains(string(journal), `"object":"`+c.object+`"`) || !strings.Contains(string(journal), `"left":`) {
				t.Fatalf("the journal of changes does not hold the change: %v\n%s", err, journal)
			}

			before := len(r.sentCore(c.undo))
			made := r.changes(t)
			if len(made) != 1 || !made[0].Undoable || made[0].Tool != c.tool {
				t.Fatalf("the sidebar page offers no undo: %+v", made)
			}
			got := r.undo(t, made[0].ID)
			undone := r.sentCore(c.undo)
			if got.status != http.StatusOK || len(undone) != before+1 {
				t.Fatalf("undo: status %d, sent %v:\n%s", got.status, undone, got.body)
			}
			for _, want := range c.undoMessage {
				if !strings.Contains(undone[before], want) {
					t.Errorf("the undo lacks %s: %s", want, undone[before])
				}
			}
			if c.undo != "config/area_registry/delete" && strings.Contains(undone[before], `"labels"`) {
				t.Errorf("the undo carries labels: %s", undone[before])
			}
			if audited := r.auditText(t); !strings.Contains(audited, `"event":"change_undone"`) {
				t.Errorf("the audit log does not record the undo:\n%s", audited)
			}
		})
	}
}

// What the rules refuse is refused by the running server before anything
// is parked or written.
func TestRegistryChangesTheServerRefuses(t *testing.T) {
	t.Parallel()
	base := map[string]string{
		"config/area_registry/list": "[" + bareKitchen + "]", "config/floor_registry/list": `[]`,
		"config/label_registry/list": labels, "config/entity_registry/get": deskUnmarked,
		"get_states": `[{"entity_id":"light.desk","state":"off"}]`,
	}
	airlock := `{"labels":["airlock"]}`
	cases := []struct {
		name, tool string
		set        []string
		args       map[string]string
		results    map[string]string
		// refusal is in the answer, decision in the audit record.
		refusal, decision string
	}{
		{"area not opened", "area_update", []string{opens("helper", everything)}, map[string]string{"area_id": "kitchen", "name": "Cook"}, nil, "rules do not allow", `"decision":"deny"`},
		{"label not opened", "label_update", []string{opens("helper", everything)}, map[string]string{"label_id": "spare", "name": "R"}, nil, "rules do not allow", `"decision":"deny"`},
		{"entity not opened", "entity_update", []string{opens("helper", everything)}, map[string]string{"entity_id": "light.desk", "name": "D"}, nil, "rules do not allow", `"decision":"deny"`},
		{"area no rule selects", "area_update", []string{opens("area", airlock)}, map[string]string{"area_id": "kitchen", "name": "Cook"}, nil, "rules do not allow", `"result":"refused: no rule allows it"`},
		{"entity no rule selects", "entity_update", []string{opens("entity", airlock)}, map[string]string{"entity_id": "light.desk", "name": "D"}, nil, "rules do not allow", `"result":"refused: no rule allows it"`},
		{"a label a rule names", "label_update", []string{opens("label", everything), opens("area", airlock)}, map[string]string{"label_id": "airlock", "name": "Open"}, nil, "rules name", `"decision":"rule_label"`},
		{
			"a label while a label a rule names is missing", "label_create",
			[]string{opens("label", everything), opens("area", airlock)},
			map[string]string{"name": "Airlock"},
			map[string]string{"config/label_registry/list": `[{"label_id":"spare","name":"Spare"}]`},
			"does not exist", `"decision":"rule_label"`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			results := map[string]string{}
			for k, v := range base {
				results[k] = v
			}
			for k, v := range c.results {
				results[k] = v
			}
			r := startRegistryServer(t, c.set, results, nil)
			accessToken := r.authorize(t, "local")
			text, _ := r.callToolWith(t, accessToken, c.tool, c.args)
			if strings.HasPrefix(text, "NOT RUN YET") || !strings.Contains(text, c.refusal) {
				t.Errorf("answer %q, want a refusal with %q", text, c.refusal)
			}
			if !strings.Contains(r.auditText(t), c.decision) {
				t.Errorf("the audit log lacks %s:\n%s", c.decision, r.auditText(t))
			}
			if len(r.approvals(t)) != 0 {
				t.Error("the refused call waits on the sidebar page")
			}
			r.home.Mu.Lock()
			defer r.home.Mu.Unlock()
			for _, m := range r.home.CoreMessages {
				if command := strings.SplitN(m, " ", 2)[0]; strings.HasSuffix(command, "/update") || strings.HasSuffix(command, "/create") || strings.HasSuffix(command, "/delete") {
					t.Errorf("sent %s", m)
				}
			}
		})
	}
}

// A rule for all areas opens every area, labelled or not.
func TestAreaOpenedForAllWaitsForApprovalWithoutALabel(t *testing.T) {
	t.Parallel()
	r := startRegistryServer(t, []string{opens("area", everything)},
		map[string]string{"config/area_registry/list": "[" + bareKitchen + "]", "config/floor_registry/list": `[]`}, nil)
	accessToken := r.authorize(t, "local")
	if text, isError := r.callToolWith(t, accessToken, "area_update", map[string]string{"area_id": "kitchen", "name": "Cook"}); isError || !strings.HasPrefix(text, "NOT RUN YET") {
		t.Fatalf("the call was not parked: isError = %t, %s", isError, text)
	}
}

// A refusal by the rules does not tell a client which areas Home Assistant
// holds. On the server as main builds it, an area that does not exist is
// refused in the words of one that does, as the subject of area_update
// under rules that only read and as where entity_update moves an entity
// that a rule covers only where it is. Where a rule would let the call go
// on, the absent area stops it as unresolved: nothing waits on the sidebar
// page and Home Assistant receives no update.
func TestServedRefusalByTheRulesDoesNotTellWhichAreasExist(t *testing.T) {
	t.Parallel()
	deskInKitchen := `{"entity_id":"light.desk","labels":[],"name":null,"original_name":"Desk","icon":null,"area_id":"kitchen","platform":"hue"}`
	results := map[string]string{
		"config/area_registry/list": "[" + bareKitchen + "," + denArea + "]", "config/floor_registry/list": `[]`,
		"config/label_registry/list": labels, "config/entity_registry/get": deskInKitchen,
		"get_states": `[{"entity_id":"light.desk","state":"off"}]`,
	}
	type call struct {
		tool string
		args map[string]string
	}
	refused := func(set []string, calls ...call) []string {
		texts := make([]string, 0, len(calls))
		for _, c := range calls {
			r := startRegistryServer(t, set, results, nil)
			text, isError := r.callToolWith(t, r.authorize(t, "local"), c.tool, c.args)
			if decision, _, result := r.lastRecord(t, c.tool); !isError || decision != "deny" || result != "refused: no rule allows it" {
				t.Errorf("%s %v: isError %t, decision %q, result %q, want refused by the rules: %s", c.tool, c.args, isError, decision, result, text)
			}
			texts = append(texts, text)
		}
		return texts
	}
	same := func(texts []string) {
		if texts[0] != texts[1] {
			t.Errorf("the refusal tells the client whether the area exists: %q, %q", texts[1], texts[0])
		}
	}
	same(refused(nil,
		call{"area_update", map[string]string{"area_id": "kitchen", "name": "Cook"}},
		call{"area_update", map[string]string{"area_id": "ghost", "name": "Cook"}}))
	same(refused([]string{opens("entity", `{"areas":["kitchen"]}`)},
		call{"entity_update", map[string]string{"entity_id": "light.desk", "area_id": "den"}},
		call{"entity_update", map[string]string{"entity_id": "light.desk", "area_id": "ghost"}}))

	for _, c := range []struct {
		rule string
		call call
	}{
		{opens("area", `{"areas":["ghost"]}`), call{"area_update", map[string]string{"area_id": "ghost", "name": "Cook"}}},
		{opens("entity", `{"domains":["light"]}`), call{"entity_update", map[string]string{"entity_id": "light.desk", "area_id": "ghost"}}},
	} {
		r := startRegistryServer(t, []string{c.rule}, results, nil)
		text, isError := r.callToolWith(t, r.authorize(t, "local"), c.call.tool, c.call.args)
		if decision, _, _ := r.lastRecord(t, c.call.tool); !isError || decision != "unresolved" {
			t.Errorf("%s under a rule that lets it go on: isError %t, decision %q, want unresolved: %s", c.call.tool, isError, decision, text)
		}
		if len(r.approvals(t)) != 0 {
			t.Errorf("%s waits on the sidebar page", c.call.tool)
		}
		for _, m := range r.sentCore("config/area_registry/update") {
			t.Errorf("sent %s", m)
		}
		for _, m := range r.sentCore("config/entity_registry/update") {
			t.Errorf("sent %s", m)
		}
	}
}

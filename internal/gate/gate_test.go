// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate_test

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/approval"
	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/changes"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/hafiles"
	"github.com/SukramJ/ha-airlock/internal/lineage"
	"github.com/SukramJ/ha-airlock/internal/phrase"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

const secretInResult = "hunter2pass"

// probeTool is a tool of the given tier that counts how often it ran and
// returns a result with a credential in it.
func probeTool(tier catalog.Tier, runs *atomic.Int32) catalog.Tool {
	tool := catalog.Tool{
		Name: "probe_" + string(tier),
		Tier: tier,
		// R3 is a system action about no subject; R4 reads a file of the
		// fixture's folder.
		Handler: func(context.Context, catalog.Core, json.RawMessage) (json.RawMessage, error) {
			runs.Add(1)
			return json.RawMessage(`{"password":"` + secretInResult + `","state":"on"}`), nil
		},
	}
	switch tier {
	case catalog.R0:
		tool.Class, tool.Subjects = rules.Diagnose, catalog.Subjects{Source: catalog.SourceNone}
	case catalog.R2:
		// A tool that changes configuration has a plan and nothing else.
		run := tool.Handler
		tool.Handler, tool.Kind = nil, catalog.KindHelper
		tool.Class = rules.Configure(string(catalog.KindHelper))
		tool.Subjects = catalog.Subjects{Source: catalog.SourceCreated, Creates: "input_boolean"}
		tool.Revert = func(context.Context, catalog.Core, catalog.Recorded) (catalog.Change, error) {
			return catalog.Change{}, errors.New("the probe has no way back")
		}
		tool.Plan = func(context.Context, catalog.Core, json.RawMessage) (catalog.Change, error) {
			return catalog.Change{
				Sentence: phrase.Sentence{Form: phrase.Run, Object: "probe R2"}, After: json.RawMessage(`{"probe":true}`), Restored: landedFresh,
				Apply: func(ctx context.Context, core catalog.Core) (string, json.RawMessage, error) {
					result, err := run(ctx, core, nil)
					return "", result, err
				},
			}, nil
		}
	case catalog.R1:
		// The probe controls the kitchen light, whatever it is given.
		tool.Class = rules.Control
		tool.Subjects = catalog.Subjects{Source: catalog.SourceNamed, Of: rules.TargetEntity, Named: func(json.RawMessage) ([]string, error) {
			return []string{"light.kitchen"}, nil
		}}
		tool.Act = func(json.RawMessage, catalog.Facts) (catalog.Action, error) {
			return catalog.Action{Sentence: phrase.Sentence{Form: phrase.Run, Object: "probe " + string(tier)}, Entities: []string{"light.kitchen"}}, nil
		}
	case catalog.R4:
		tool.Handler, tool.Class, tool.Subjects = nil, rules.Files, catalog.Subjects{Source: catalog.SourceNone}
		tool.Endpoints = []catalog.Endpoint{catalog.File(catalog.FileReading)}
		tool.ReadFiles = func(ctx context.Context, files catalog.Files, _ json.RawMessage) (json.RawMessage, error) {
			runs.Add(1)
			f, err := files.Read(ctx, probeFile)
			if err != nil {
				return nil, err
			}
			return json.Marshal(map[string]string{"text": f.Text, "state": "on"})
		}
	case catalog.R3:
		tool.Class, tool.Subjects = rules.SystemBackup, catalog.Subjects{Source: catalog.SourceNone}
		fallthrough
	default:
		tool.Act = func(json.RawMessage, catalog.Facts) (catalog.Action, error) {
			return catalog.Action{Sentence: phrase.Sentence{Form: phrase.Run, Object: "probe " + string(tier)}}, nil
		}
	}
	return tool
}

// probeFile is the file the probe of R4 reads, holding secretInResult
// under a sensitive key.
const probeFile = "probe.yaml"

// configFolder is a configuration folder with probeFile.
func configFolder(t *testing.T) *hafiles.Root {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, probeFile), []byte("mqtt:\n  password: "+secretInResult+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	root, err := hafiles.Open(dir, hafiles.InProcess)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	return root
}

// testSlug is the slug of ha-airlock's own App in the tests.
const testSlug = "816cd011_ha_airlock"

// home is a Home Assistant that knows entities and their labels, and
// records the services called on it.
type home struct {
	mu sync.Mutex
	// labels are the entities of the entity registry, with their labels.
	labels   map[string][]string
	names    map[string]string
	services []string
	// place is an entity's own area, device its device, platform its
	// integration where it is not "test".
	place    map[string]string
	platform map[string]string
	device   map[string]string
	// unique is an entity's unique id where the test needs one.
	unique map[string]string
	// devices is the device registry, as config/device_registry/list
	// gives it.
	devices []map[string]any
	// areas are the labels of each area in the area registry, floors the
	// floor of each area.
	areas  map[string][]string
	floors map[string]string
	// registry is the label registry; unknown, labels Home Assistant drops
	// from a write without an error, as it does an id it does not know.
	registry []string
	unknown  map[string]bool
	// updates are the registry updates written, as sent.
	updates []string
	// states are the entities' states, as get_states gives them.
	states map[string]string
	// toggles are the input_boolean helpers, by id, with the unique id of
	// their entity in the registry; an id without one has no entity.
	toggles map[string]string
	// failing are the commands that fail; failFrom, the commands that
	// fail from their nth sending on; commands, every command sent.
	failing  map[string]bool
	failFrom map[string]int
	commands []string
	// vanished are entities the entity registry still lists but no longer
	// answers for one by one: removed in between. appearsFrom are entities
	// config/entity_registry/get answers not_found for before its nth
	// sending: registered in between.
	vanished    map[string]bool
	appearsFrom map[string]int
	// lost are the commands whose answer does not come back: the error
	// they end in, and whether Home Assistant carried them out first.
	// down, once a lost answer sets it, makes every command end in that
	// error, as a connection that is gone does.
	lost map[string]lostAnswer
	down error
	// labelNames are the names of labels in the registry where a write
	// gave them one; the others are named as their id.
	labelNames map[string]string
	// modes are the modes the registry states of texts.
	modes map[string]string
}

// lostAnswer is how a command ends whose answer does not come back.
type lostAnswer struct {
	err     error
	carried bool
	// breaks makes the connection gone after it: every command after it
	// ends in err.
	breaks bool
}

// Call carries the command out unless the connection is gone or its
// answer is lost before it is carried out; a lost answer replaces what
// Home Assistant answered.
func (h *home) Call(ctx context.Context, command string, params, out any) error {
	h.mu.Lock()
	down := h.down
	lost, isLost := h.lost[command]
	if isLost && lost.breaks {
		h.down = lost.err
	}
	h.mu.Unlock()
	if down != nil {
		return down
	}
	if !isLost {
		return h.carry(ctx, command, params, out)
	}
	if lost.carried {
		_ = h.carry(ctx, command, params, nil)
	}
	return lost.err
}

// loseAnswer makes the answer to command lost from now on.
func (h *home) loseAnswer(command string, lost lostAnswer) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.lost == nil {
		h.lost = map[string]lostAnswer{}
	}
	h.lost[command] = lost
}

// answerAgain ends every lost answer and a connection that is gone.
func (h *home) answerAgain() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.lost, h.down = nil, nil
}

// entry is an entity's registry entry, as Home Assistant gives it.
func (h *home) entry(id string) map[string]any {
	platform := h.platform[id]
	if platform == "" {
		platform = "test"
	}
	e := map[string]any{"entity_id": id, "labels": h.labels[id], "name": nil, "original_name": h.names[id], "platform": platform}
	if area := h.place[id]; area != "" {
		e["area_id"] = area
	}
	if device := h.device[id]; device != "" {
		e["device_id"] = device
	}
	if unique := h.unique[id]; unique != "" {
		e["unique_id"] = unique
	}
	for helper, unique := range h.toggles {
		if unique != "" && "input_boolean."+helper == id {
			e["platform"], e["unique_id"] = "input_boolean", unique
		}
	}
	if mode := h.modes[id]; mode != "" {
		e["capabilities"] = map[string]any{"mode": mode}
	}
	return e
}

// kept is what Home Assistant keeps of a label set it was sent.
func (h *home) kept(labels []string) []string {
	out := []string{}
	for _, l := range labels {
		if !h.unknown[l] {
			out = append(out, l)
		}
	}
	return out
}

func (h *home) carry(_ context.Context, command string, params, out any) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	raw, err := json.Marshal(params)
	if err != nil {
		return err
	}
	h.commands = append(h.commands, command)
	if h.failing[command] || (h.failFrom[command] > 0 && count(h.commands, command) >= h.failFrom[command]) {
		return errors.New("home assistant command failed: " + command)
	}
	switch command {
	case "config/entity_registry/get":
		var p struct {
			EntityID string `json:"entity_id"`
		}
		_ = json.Unmarshal(raw, &p)
		if _, ok := h.labels[p.EntityID]; !ok || count(h.commands, command) < h.appearsFrom[p.EntityID] {
			return &hacore.CommandError{Code: "not_found", Message: "Entity not found"}
		}
		answer, _ := json.Marshal(h.entry(p.EntityID))
		return json.Unmarshal(answer, out)
	case "config/entity_registry/list":
		ids := slices.Sorted(maps.Keys(h.labels))
		list := make([]map[string]any, 0, len(ids))
		for _, id := range ids {
			list = append(list, h.entry(id))
		}
		answer, _ := json.Marshal(list)
		return json.Unmarshal(answer, out)
	case "config/entity_registry/get_entries":
		var p struct {
			EntityIDs []string `json:"entity_ids"`
		}
		_ = json.Unmarshal(raw, &p)
		entries := map[string]any{}
		for _, id := range p.EntityIDs {
			entries[id] = nil
			if _, ok := h.labels[id]; ok && !h.vanished[id] {
				entries[id] = h.entry(id)
			}
		}
		answer, _ := json.Marshal(entries)
		return json.Unmarshal(answer, out)
	case "input_boolean/list":
		list := []map[string]any{}
		for _, id := range slices.Sorted(maps.Keys(h.toggles)) {
			unique := h.toggles[id]
			if unique == "" {
				unique = id
			}
			list = append(list, map[string]any{"id": unique, "name": id})
		}
		answer, _ := json.Marshal(list)
		return json.Unmarshal(answer, out)
	case "config/floor_registry/list":
		list := []map[string]any{}
		for _, id := range slices.Sorted(maps.Values(h.floors)) {
			list = append(list, map[string]any{"floor_id": id, "name": id})
		}
		answer, _ := json.Marshal(slices.CompactFunc(list, func(a, b map[string]any) bool { return a["floor_id"] == b["floor_id"] }))
		return json.Unmarshal(answer, out)
	case "logbook/get_events":
		return json.Unmarshal([]byte(`[{"entity_id":"light.cellar","state":"on","when":1.0}]`), out)
	case "config/device_registry/list":
		answer, _ := json.Marshal(h.devices)
		return json.Unmarshal(answer, out)
	case "config/device_registry/list_composite_splits":
		return json.Unmarshal([]byte(`{}`), out)
	case "get_states":
		list := []map[string]any{}
		for _, id := range slices.Sorted(maps.Keys(h.states)) {
			list = append(list, map[string]any{
				"entity_id": id, "state": h.states[id], "attributes": map[string]any{}, "last_changed": "t", "last_updated": "t",
			})
		}
		answer, _ := json.Marshal(list)
		return json.Unmarshal(answer, out)
	case "call_service":
		h.services = append(h.services, string(raw))
		return json.Unmarshal([]byte(`{"context":{"id":"01J"}}`), out)
	case "config/entity_registry/update":
		var p struct {
			EntityID string   `json:"entity_id"`
			Labels   []string `json:"labels"`
		}
		_ = json.Unmarshal(raw, &p)
		if _, ok := h.labels[p.EntityID]; !ok {
			return errors.New("home assistant command failed: not_found: Entity not found")
		}
		h.updates = append(h.updates, command+" "+string(raw))
		h.labels[p.EntityID] = h.kept(p.Labels)
		answer, _ := json.Marshal(map[string]any{"entity_entry": map[string]any{"entity_id": p.EntityID, "labels": h.labels[p.EntityID]}})
		return decodeInto(answer, out)
	case "config/area_registry/list":
		list := []map[string]any{}
		for id, labels := range h.areas {
			list = append(list, map[string]any{"area_id": id, "name": id, "labels": labels, "floor_id": h.floors[id]})
		}
		answer, _ := json.Marshal(list)
		return json.Unmarshal(answer, out)
	case "config/area_registry/update":
		var p struct {
			AreaID string   `json:"area_id"`
			Labels []string `json:"labels"`
		}
		_ = json.Unmarshal(raw, &p)
		if _, ok := h.areas[p.AreaID]; !ok {
			return errors.New("home assistant command failed: unknown_error")
		}
		h.updates = append(h.updates, command+" "+string(raw))
		h.areas[p.AreaID] = h.kept(p.Labels)
		answer, _ := json.Marshal(map[string]any{"area_id": p.AreaID, "labels": h.areas[p.AreaID]})
		return decodeInto(answer, out)
	case "config/label_registry/list":
		list := []map[string]any{}
		for _, id := range h.registry {
			list = append(list, map[string]any{"label_id": id, "name": cmp.Or(h.labelNames[id], id)})
		}
		answer, _ := json.Marshal(list)
		return json.Unmarshal(answer, out)
	case "config/label_registry/update":
		var p struct {
			LabelID string `json:"label_id"`
			Name    string `json:"name"`
		}
		_ = json.Unmarshal(raw, &p)
		if !slices.Contains(h.registry, p.LabelID) {
			return &hacore.CommandError{Code: "not_found", Message: "Label not found"}
		}
		if h.labelNames == nil {
			h.labelNames = map[string]string{}
		}
		h.updates = append(h.updates, command+" "+string(raw))
		h.labelNames[p.LabelID] = p.Name
		return decodeInto([]byte(`{"label_id":"`+p.LabelID+`"}`), out)
	default:
		return errors.New("unexpected command " + command)
	}
}

// decodeInto decodes a result where the caller wants one.
func decodeInto(answer []byte, out any) error {
	if out == nil {
		return nil
	}
	return json.Unmarshal(answer, out)
}

func (h *home) labelsOf(entity string) []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]string(nil), h.labels[entity]...)
}

func (h *home) setLabels(entity string, labels ...string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.labels[entity] = labels
}

// moveTo puts an entity into an area of its own.
func (h *home) moveTo(entity, area string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.place[entity] = area
}

// count says how often the command is in the list.
func count(commands []string, command string) int {
	n := 0
	for _, c := range commands {
		if c == command {
			n++
		}
	}
	return n
}

func (h *home) called() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]string(nil), h.services...)
}

type fixture struct {
	gate      *gate.Gate
	auditPath string
	runs      map[catalog.Tier]*atomic.Int32
	// halted is the kill switch of the test.
	halted *atomic.Bool
	// rules is the rule store of the test; it can be made broken.
	rules     *testRules
	approvals *approval.Store
	journal   *changes.Journal
	// journalDir holds the journal's file.
	journalDir string
	home       *home
}

func newFixture(t *testing.T, set []rules.Rule, extra ...catalog.Tool) fixture {
	t.Helper()
	return newLoggedFixture(t, nil, set, extra...)
}

// newLoggedFixture is newFixture whose gate appends through wrap, where
// wrap is not nil; the approvals append to the log itself.
func newLoggedFixture(t *testing.T, wrap func(gate.Appender) gate.Appender, set []rules.Rule, extra ...catalog.Tool) fixture {
	t.Helper()
	return newChangedFixture(t, wrap, nil, set, extra...)
}

// newChangedFixture is newLoggedFixture whose gate is built from the
// configuration as change leaves it, where change is not nil.
func newChangedFixture(t *testing.T, wrap func(gate.Appender) gate.Appender, change func(*gate.Config), set []rules.Rule, extra ...catalog.Tool) fixture {
	t.Helper()
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	log, err := audit.Open(path)
	if err != nil {
		t.Fatalf("open audit log: %v", err)
	}
	t.Cleanup(func() { _ = log.Close() })
	f := fixture{
		auditPath: path, runs: map[catalog.Tier]*atomic.Int32{}, halted: &atomic.Bool{}, rules: &testRules{set: set}, approvals: approval.New(log, nil, time.Now),
		home: &home{
			labels: map[string][]string{
				"light.kitchen": {"other", "airlock"}, "light.hall": {"airlock"}, "light.cellar": {"other"},
				"switch.ha_airlock": {"airlock"}, "switch.all_lights": {"airlock"},
			},
			platform: map[string]string{"switch.all_lights": "group"},
			names:    map[string]string{"light.kitchen": "Kitchen ceiling"},
			place:    map[string]string{"light.kitchen": "kitchen", "light.cellar": "cellar"},
			device:   map[string]string{"switch.ha_airlock": "app-device"},
			devices: []map[string]any{
				{"id": "app-device", "identifiers": [][]string{{"hassio", testSlug}}, "labels": []string{}},
				{"id": "samba-device", "identifiers": [][]string{{"hassio", "core_samba"}}, "labels": []string{}, "model": "Home Assistant App"},
			},
			areas:    map[string][]string{"kitchen": {"other", "airlock"}, "cellar": {"other"}},
			floors:   map[string]string{"kitchen": "ground", "cellar": "basement"},
			registry: []string{"airlock", "other", "kitchen"},
			unknown:  map[string]bool{},
			states:   map[string]string{"light.kitchen": "on", "light.cellar": "off", "light.hall": "on"},
			failing:  map[string]bool{},
		},
	}
	f.journalDir = filepath.Join(t.TempDir(), "journal")
	if err := os.Mkdir(f.journalDir, 0o700); err != nil {
		t.Fatal(err)
	}
	journal, err := changes.Open(filepath.Join(f.journalDir, "changes.json"), time.Now)
	if err != nil {
		t.Fatalf("open journal: %v", err)
	}
	f.journal = journal
	tools := append([]catalog.Tool{}, extra...)
	tools = append(tools, catalog.All()...)
	for _, tier := range catalog.Tiers() {
		f.runs[tier] = &atomic.Int32{}
		tools = append(tools, probeTool(tier, f.runs[tier]))
	}
	var appender gate.Appender = log
	if wrap != nil {
		appender = wrap(log)
	}
	cfg := gate.Config{
		End:     endNone,
		Granted: func(string) bool { return true },
		Audit:   appender, Core: f.home, Tools: tools, Timeout: 5 * time.Second, Halted: f.halted.Load, Approvals: f.approvals,
		Journal: f.journal, Rules: f.rules, App: testSlug, Files: configFolder(t), Lineage: emptyLineage(t),
	}
	if change != nil {
		change(&cfg)
	}
	f.gate = gate.New(cfg)
	return f
}

// emptyLineage is a record of entity ids that has seen no removal.
func emptyLineage(t *testing.T) *lineage.Lineage {
	t.Helper()
	l, _, err := lineage.Open(filepath.Join(t.TempDir(), "entity-lineage.json"), time.Now(), nil, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// records returns the audit log's entries after checking its chain.
func (f fixture) records(t *testing.T) []map[string]any {
	t.Helper()
	if _, err := audit.VerifyFile(f.auditPath); err != nil {
		t.Fatalf("audit log does not verify: %v", err)
	}
	data, err := os.ReadFile(f.auditPath)
	if err != nil {
		t.Fatalf("read audit log: %v", err)
	}
	var out []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if line == "" {
			continue
		}
		var l struct {
			Entry map[string]any `json:"entry"`
		}
		if err := json.Unmarshal([]byte(line), &l); err != nil {
			t.Fatalf("audit line: %v", err)
		}
		out = append(out, l.Entry)
	}
	return out
}

// localOnly is whom the rules of the tests apply to.
var localOnly = rules.Clients{Profile: rules.Names{rules.ProfileLocal}}

// defaultRules is what the tests start from: the local profile reads and
// diagnoses everything, and controls what carries the label airlock after
// an approval. Nothing else is allowed; the remote profile nothing at all.
func defaultRules() []rules.Rule {
	return []rules.Rule{
		{
			ID: "read-everything", Enabled: true, Clients: localOnly, Subject: rules.Selector{All: true},
			Classes: []rules.Class{rules.Read, rules.Diagnose}, Effect: rules.Allow,
		},
		{
			ID: "control-airlock", Enabled: true, Clients: localOnly, Subject: rules.Selector{Labels: []string{"airlock"}},
			Classes: []rules.Class{rules.Control}, Effect: rules.Ask,
		},
	}
}

// changeRules adds to defaultRules that the local profile changes the
// helpers carrying the label airlock and creates toggle helpers, with
// approval.
func changeRules() []rules.Rule {
	helper := rules.Configure(string(catalog.KindHelper))
	return append(defaultRules(),
		rules.Rule{
			ID: "change-airlock", Enabled: true, Clients: localOnly, Subject: rules.Selector{Labels: []string{"airlock"}},
			Classes: []rules.Class{helper}, Effect: rules.Ask,
		},
		rules.Rule{
			ID: "create-toggles", Enabled: true, Clients: localOnly, Subject: rules.Selector{Domains: []string{"input_boolean"}},
			Except: rules.Selector{Labels: []string{"kitchen"}}, Classes: []rules.Class{helper}, Effect: rules.Ask,
		},
	)
}

// with returns the rules with a rule set to the effect for the classes,
// for every client and every subject.
func with(set []rules.Rule, effect rules.Effect, classes ...rules.Class) []rules.Rule {
	return append(slices.Clone(set), rules.Rule{
		ID: "all-" + string(effect), Enabled: true, Subject: rules.Selector{All: true}, Classes: classes, Effect: effect,
	})
}

var localClient = &gate.Principal{Client: "client-a", Profile: rules.ProfileLocal}

func TestAllowedCallReturnsRedactedDataWithTheNoticeAndIsRecorded(t *testing.T) {
	t.Parallel()
	f := newFixture(t, defaultRules())

	out, err := f.gate.Call(context.Background(), localClient, "probe_R0", json.RawMessage(`{"api_key":"abcd1234efgh","limit":5}`))
	if err != nil {
		t.Fatalf("call: %v", err)
	}

	if !out.Allowed || f.runs[catalog.R0].Load() != 1 {
		t.Fatalf("allowed = %t, runs = %d", out.Allowed, f.runs[catalog.R0].Load())
	}
	var wrapped struct {
		Notice string         `json:"notice"`
		Data   map[string]any `json:"data"`
	}
	if err := json.Unmarshal(out.Output, &wrapped); err != nil {
		t.Fatalf("output: %v", err)
	}
	if wrapped.Notice != gate.Notice || wrapped.Data["state"] != "on" {
		t.Fatalf("output = %s", out.Output)
	}
	if strings.Contains(string(out.Output), secretInResult) {
		t.Fatalf("the credential left the gate: %s", out.Output)
	}

	records := f.records(t)
	if len(records) != 1 {
		t.Fatalf("%d audit records, want 1", len(records))
	}
	r := records[0]
	if r["client"] != "client-a" || r["tool"] != "probe_R0" || r["decision"] != "allow" {
		t.Fatalf("audit record = %v", r)
	}
	if result, _ := r["result"].(string); !strings.HasPrefix(result, "ok: ") || !strings.Contains(result, "1 redactions") {
		t.Fatalf("audit result = %v", r["result"])
	}
	recorded, _ := json.Marshal(r)
	if strings.Contains(string(recorded), "abcd1234efgh") || strings.Contains(string(recorded), secretInResult) {
		t.Fatalf("the audit record holds a credential: %s", recorded)
	}
	if args, _ := r["arguments"].(map[string]any); args["limit"] != float64(5) {
		t.Fatalf("audit arguments = %v", r["arguments"])
	}
}

// Every tier, under the default rules and for both profiles: only the
// local profile's diagnosis runs, its control of a labelled entity waits
// for an approval; every refusal is recorded and runs nothing. A change
// of configuration, a system action and a read of files are refused to
// every profile but the local one before the rules (ADR 0023, D2; ADR
// 0018, decision 4; ADR 0020, decision 6), and to the local one by no
// rule.
func TestRulesDecideEveryTierForEveryProfile(t *testing.T) {
	t.Parallel()
	for _, profile := range []string{rules.ProfileLocal, rules.ProfileRemote, "unknown"} {
		for _, tier := range catalog.Tiers() {
			f := newFixture(t, defaultRules())
			wantRun := profile == rules.ProfileLocal && tier == catalog.R0

			out, err := f.gate.Call(context.Background(), &gate.Principal{Client: "c", Profile: profile}, "probe_"+string(tier), nil)
			if err != nil {
				t.Fatalf("%s/%s: %v", profile, tier, err)
			}

			ran := f.runs[tier].Load() == 1
			if ran != wantRun || out.Allowed != wantRun {
				t.Errorf("%s/%s: ran = %t, allowed = %t, want %t", profile, tier, ran, out.Allowed, wantRun)
			}
			records := f.records(t)
			wantDecision, wantResult := "deny", "refused: no rule allows it"
			switch {
			case wantRun:
				wantDecision = "allow"
			case profile == rules.ProfileLocal && tier == catalog.R1:
				wantDecision, wantResult = "ask", "waiting for approval"
			case (tier == catalog.R2 || tier == catalog.R3 || tier == catalog.R4) && profile != rules.ProfileLocal:
				wantDecision, wantResult = "remote_profile", map[catalog.Tier]string{
					catalog.R2: "refused: a change of configuration",
					catalog.R3: "refused: a system action",
					catalog.R4: "refused: a read of configuration files",
				}[tier]
			}
			if len(records) != 1 || records[0]["decision"] != wantDecision {
				t.Errorf("%s/%s: audit records = %v", profile, tier, records)
			}
			if !wantRun && (out.Output != nil || records[0]["result"] != wantResult) {
				t.Errorf("%s/%s: a call that did not run produced output or was recorded as %v", profile, tier, records[0]["result"])
			}
			if out.Waiting != (wantDecision == "ask") {
				t.Errorf("%s/%s: waiting = %t", profile, tier, out.Waiting)
			}
		}
	}
}

// Every effect for every class, end to end through the gate: allow runs,
// ask waits, deny refuses. A configuration change cannot be allowed: the
// engine bounds allow to ask, and the call waits. A read cannot be asked
// for: the engine bounds ask to deny.
func TestEveryEffectOfARuleDecidesEveryClass(t *testing.T) {
	t.Parallel()
	helper := rules.Configure(string(catalog.KindHelper))
	cases := []struct {
		tier   catalog.Tier
		class  rules.Class
		effect rules.Effect
		want   string
	}{
		{catalog.R0, rules.Diagnose, rules.Allow, "ran"},
		{catalog.R0, rules.Diagnose, rules.Ask, "refused"},
		{catalog.R0, rules.Diagnose, rules.Deny, "refused"},
		{catalog.R1, rules.Control, rules.Allow, "ran"},
		{catalog.R1, rules.Control, rules.Ask, "waits"},
		{catalog.R1, rules.Control, rules.Deny, "refused"},
		{catalog.R2, helper, rules.Allow, "waits"},
		{catalog.R2, helper, rules.Ask, "waits"},
		{catalog.R2, helper, rules.Deny, "refused"},
		{catalog.R3, rules.SystemBackup, rules.Allow, "waits"},
		{catalog.R3, rules.SystemBackup, rules.Ask, "waits"},
		{catalog.R3, rules.SystemBackup, rules.Deny, "refused"},
		{catalog.R4, rules.Files, rules.Allow, "ran"},
		{catalog.R4, rules.Files, rules.Ask, "refused"},
		{catalog.R4, rules.Files, rules.Deny, "refused"},
	}
	// The local profile, which every tier is open to: what the remote
	// profile never reaches is held by the tests of its floors.
	caller := &gate.Principal{Client: "c", Profile: rules.ProfileLocal}
	for _, c := range cases {
		f := newFixture(t, with(nil, c.effect, c.class))
		out := f.call(t, caller, "probe_"+string(c.tier), `{}`)
		got := "refused"
		switch {
		case out.Allowed && f.runs[c.tier].Load() == 1:
			got = "ran"
		case out.Waiting && f.runs[c.tier].Load() == 0:
			got = "waits"
		}
		if got != c.want {
			t.Errorf("%s under %s: %s (%+v), want %s", c.class, c.effect, got, out, c.want)
		}
		if r := f.records(t)[0]; c.want != "refused" && fmt.Sprint(r["rules"]) != "[all-"+string(c.effect)+"]" {
			t.Errorf("%s under %s: the record names the rules %v", c.class, c.effect, r["rules"])
		}
	}
}

func TestUnknownToolIsRefusedAndRecorded(t *testing.T) {
	t.Parallel()
	f := newFixture(t, defaultRules())

	out, err := f.gate.Call(context.Background(), localClient, "call_any_service", json.RawMessage(`{"password":"x12345"}`))
	if err != nil {
		t.Fatalf("call: %v", err)
	}

	if out.Allowed || out.Output != nil {
		t.Fatalf("outcome = %+v", out)
	}
	records := f.records(t)
	if len(records) != 1 || records[0]["decision"] != "unknown_tool" || records[0]["tool"] != "call_any_service" {
		t.Fatalf("audit records = %v", records)
	}
}

func TestCallerWithoutIdentityIsRefusedAndRecorded(t *testing.T) {
	t.Parallel()
	for name, principal := range map[string]*gate.Principal{"nil": nil, "empty client": {Profile: rules.ProfileLocal}} {
		f := newFixture(t, defaultRules())

		out, err := f.gate.Call(context.Background(), principal, "probe_R0", nil)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}

		if out.Allowed || f.runs[catalog.R0].Load() != 0 {
			t.Errorf("%s: the tool ran for a caller without identity", name)
		}
		if records := f.records(t); len(records) != 1 || records[0]["decision"] != "unauthenticated" {
			t.Errorf("%s: audit records = %v", name, records)
		}
	}
}

func TestToolErrorIsRedactedReturnedAndRecorded(t *testing.T) {
	t.Parallel()
	failing := catalog.Tool{
		Name: "failing", Tier: catalog.R0, Class: rules.Diagnose, Subjects: catalog.Subjects{Source: catalog.SourceNone},
		Handler: func(context.Context, catalog.Core, json.RawMessage) (json.RawMessage, error) {
			return nil, errors.New("connect to mqtt://user:" + secretInResult + "@broker failed")
		},
	}
	f := newFixture(t, defaultRules(), failing)

	out, err := f.gate.Call(context.Background(), localClient, "failing", nil)
	if err != nil {
		t.Fatalf("call: %v", err)
	}

	if out.Output != nil || !strings.Contains(out.Message, "failed") || strings.Contains(out.Message, secretInResult) {
		t.Fatalf("outcome = %+v", out)
	}
	records := f.records(t)
	recorded, _ := json.Marshal(records)
	if len(records) != 1 || strings.Contains(string(recorded), secretInResult) || !strings.Contains(string(recorded), "error: ") {
		t.Fatalf("audit records = %s", recorded)
	}
}

// A tool that cleans its own result (catalog.Tool.Cleans) has the parts it
// replaced counted in the audit with the gate's own; a result that does
// not state them is withheld, and one of a tool that does not declare it
// is not read for them.
func TestTheAuditCountsWhatAToolCleanedItself(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		cleans bool
		result string
		want   string
	}{
		"stated":                 {true, `{"redactions":7,"password":"` + secretInResult + `"}`, "8 redactions"},
		"not stated":             {true, `{"lines":[]}`, "error: the tool does not state what it cleaned"},
		"negative":               {true, `{"redactions":-1}`, "error: the tool does not state what it cleaned"},
		"not declared, not read": {false, `{"redactions":7}`, "0 redactions"},
	} {
		tool := catalog.Tool{
			Name: "cleaning", Tier: catalog.R0, Class: rules.Diagnose, Subjects: catalog.Subjects{Source: catalog.SourceNone},
			Cleans: c.cleans,
			Handler: func(context.Context, catalog.Core, json.RawMessage) (json.RawMessage, error) {
				return json.RawMessage(c.result), nil
			},
		}
		f := newFixture(t, defaultRules(), tool)
		out, err := f.gate.Call(context.Background(), localClient, "cleaning", nil)
		if err != nil {
			t.Fatalf("%s: call: %v", name, err)
		}
		records := f.records(t)
		result, _ := records[len(records)-1]["result"].(string)
		if !strings.Contains(result, c.want) || (strings.HasPrefix(c.want, "error") != (out.Output == nil)) {
			t.Errorf("%s: recorded %q, output %s, want %q", name, result, out.Output, c.want)
		}
	}
}

func TestResultThatCannotBeRedactedIsWithheld(t *testing.T) {
	t.Parallel()
	broken := catalog.Tool{
		Name: "broken", Tier: catalog.R0,
		Handler: func(context.Context, catalog.Core, json.RawMessage) (json.RawMessage, error) {
			return json.RawMessage(`{"password":"` + secretInResult + `"`), nil
		},
	}
	f := newFixture(t, defaultRules(), broken)

	out, err := f.gate.Call(context.Background(), localClient, "broken", nil)
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	if out.Output != nil || strings.Contains(out.Message, secretInResult) {
		t.Fatalf("outcome = %+v", out)
	}
}

// failingLog refuses every append.
type failingLog struct{}

func (failingLog) Append(context.Context, audit.Entry) (audit.Receipt, error) {
	return audit.Receipt{}, errors.New("disk full")
}

func TestResultIsWithheldWhenTheCallCannotBeRecorded(t *testing.T) {
	t.Parallel()
	var runs atomic.Int32
	g := gate.New(gate.Config{
		End:   endNone,
		Audit: failingLog{}, Tools: []catalog.Tool{probeTool(catalog.R0, &runs)}, Timeout: time.Second,
		Rules: soundRules{},
	})

	out, err := g.Call(context.Background(), localClient, "probe_R0", nil)

	if err == nil {
		t.Fatal("call succeeded although it was not recorded")
	}
	if out.Output != nil || out.Allowed {
		t.Fatalf("an unrecorded call returned something: %+v", out)
	}
}

func TestCallIsRecordedEvenWhenTheCallerHasGone(t *testing.T) {
	t.Parallel()
	f := newFixture(t, defaultRules())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := f.gate.Call(ctx, localClient, "probe_R0", nil); err != nil {
		t.Fatalf("call: %v", err)
	}
	if records := f.records(t); len(records) != 1 {
		t.Fatalf("%d audit records, want 1", len(records))
	}
}

// Every tool of the real catalogue is decided by the rules: under the
// default rules the local profile reads and diagnoses, and is asked about
// nothing else it has no rule for.
func TestEveryCatalogueToolIsDecidedByTheRules(t *testing.T) {
	t.Parallel()
	f := newFixture(t, defaultRules())
	for _, tool := range catalog.All() {
		if tool.Tier != catalog.R0 {
			continue
		}
		args := `{}`
		if tool.Subjects.Source == catalog.SourceNamed {
			args = `{"entity_id":"scene.evening"}`
			if strings.HasPrefix(tool.Name, "script_") {
				args = `{"entity_id":"script.evening"}`
			}
			if strings.HasPrefix(tool.Name, "automation_") {
				args = `{"entity_id":"automation.evening"}`
			}
			if strings.HasPrefix(tool.Name, "dashboard_") {
				args = `{"url_path":"airlock-energy"}`
			}
			start := time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
			if tool.Name == "history_read" {
				args = `{"start_time":"` + start + `","entity_ids":["light.kitchen"]}`
			}
			if tool.Name == "app_log_read" {
				args = `{"app":"core_samba"}`
			}
			if tool.Name == "statistics_read" {
				args = `{"start_time":"` + start + `","statistic_ids":["light.kitchen"],"period":"hour"}`
			}
			if tool.Name == "external_statistics_read" {
				args = `{"start_time":"` + start + `","statistic_ids":["tibber:energy_home"],"period":"hour"}`
			}
			if tool.Name == "statistics_summary" {
				args = `{"start_time":"` + start + `","statistic_id":"light.kitchen"}`
			}
			if tool.Name == "external_statistics_summary" {
				args = `{"start_time":"` + start + `","statistic_id":"tibber:energy_home"}`
			}
		}
		if out := f.call(t, localClient, tool.Name, args); out.Message == "the tool does not declare what it is about" ||
			strings.HasPrefix(out.Message, "the owner's rules") {
			t.Errorf("tool %s: %+v", tool.Name, out)
		}
	}
	for _, r := range f.records(t) {
		if r["decision"] != "allow" {
			t.Errorf("tool %s was decided %v: %v", r["tool"], r["decision"], r["result"])
		}
	}
}

func TestEngagedKillSwitchRefusesEveryCallAndRecordsIt(t *testing.T) {
	t.Parallel()
	f := newFixture(t, with(defaultRules(), rules.Allow, rules.Control, rules.Configure(string(catalog.KindHelper))))
	f.halted.Store(true)

	for _, tier := range catalog.Tiers() {
		out, err := f.gate.Call(context.Background(), localClient, "probe_"+string(tier), nil)
		if err != nil {
			t.Fatalf("%s: %v", tier, err)
		}
		if out.Allowed || out.Output != nil || f.runs[tier].Load() != 0 {
			t.Errorf("%s ran although the kill switch is engaged", tier)
		}
	}
	records := f.records(t)
	if len(records) != len(catalog.Tiers()) {
		t.Fatalf("%d audit records, want %d", len(records), len(catalog.Tiers()))
	}
	for _, r := range records {
		if r["decision"] != "halted" || r["result"] != "refused" {
			t.Errorf("audit record = %v", r)
		}
	}

	f.halted.Store(false)
	if out, _ := f.gate.Call(context.Background(), localClient, "probe_R0", nil); !out.Allowed {
		t.Fatal("the gate stayed closed after the kill switch was released")
	}
}

// soundRules is a rule set in order.
type soundRules struct{}

func (soundRules) InForce() ([]rules.Rule, string, error) { return nil, "", nil }

// testRules is a rule store that can be changed and made broken.
type testRules struct {
	mu     sync.Mutex
	set    []rules.Rule
	broken atomic.Bool
}

func (r *testRules) InForce() ([]rules.Rule, string, error) {
	if r.broken.Load() {
		return nil, "", errors.New("the file does not hash to the value recorded last")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.set, setHash(r.set), nil
}

// setHash stands in for the hash of the file a set was read from: two
// different sets have different hashes.
func setHash(set []rules.Rule) string {
	data, err := json.Marshal(set)
	if err != nil {
		panic(err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// put puts a rule set in force.
func (r *testRules) put(set []rules.Rule) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.set = set
}

func TestRuleSetThatIsNotTheOneRecordedRefusesEveryCallAndRecordsIt(t *testing.T) {
	t.Parallel()
	f := newFixture(t, with(defaultRules(), rules.Allow, rules.Control, rules.Configure(string(catalog.KindHelper))))
	f.rules.broken.Store(true)

	for _, tier := range catalog.Tiers() {
		out, err := f.gate.Call(context.Background(), localClient, "probe_"+string(tier), nil)
		if err != nil {
			t.Fatalf("%s: %v", tier, err)
		}
		if out.Allowed || out.Waiting || out.Output != nil || f.runs[tier].Load() != 0 || !strings.Contains(out.Message, "rules") {
			t.Errorf("%s: %+v, although the rule set is broken", tier, out)
		}
		if strings.Contains(out.Message, "hash") {
			t.Errorf("%s: the client is told the store's reason: %s", tier, out.Message)
		}
	}
	records := f.records(t)
	if len(records) != len(catalog.Tiers()) {
		t.Fatalf("%d audit records, want %d", len(records), len(catalog.Tiers()))
	}
	for _, r := range records {
		if r["decision"] != "rules_broken" || r["result"] != "refused" || r["rules_hash"] != nil {
			t.Errorf("audit record = %v", r)
		}
	}

	f.rules.broken.Store(false)
	if out, _ := f.gate.Call(context.Background(), localClient, "probe_R0", nil); !out.Allowed {
		t.Fatal("the gate stayed closed after the rule set was in order again")
	}
}

func TestRefusalsForBrokenRulesCountAgainstTheCallLimit(t *testing.T) {
	t.Parallel()
	f := newFixture(t, defaultRules())
	f.gate.SetLimit(rules.ProfileLocal, 3)
	f.rules.broken.Store(true)

	for range 5 {
		f.call(t, localClient, "probe_R0", `{}`)
	}
	limited := 0
	for _, r := range f.records(t) {
		if r["decision"] == "rate_limited" {
			limited++
		}
	}
	if limited != 2 {
		t.Fatalf("%d of 5 calls were limited, want 2: a client fills the audit log while the rules are broken", limited)
	}
}

// endNone ends no client, for a gate whose clients stay within bounds.
func endNone(context.Context, string, string) error { return nil }

// A gate that cannot end a client refuses every call, as one without
// rules does. The control is the same gate with it.
func TestAGateWithoutAnEndRefusesEveryCall(t *testing.T) {
	t.Parallel()
	for _, wired := range []bool{false, true} {
		f := newFixture(t, defaultRules())
		cfg := gate.Config{
			Audit: openLog(t, &f), Core: f.home, Tools: []catalog.Tool{probeTool(catalog.R0, &atomic.Int32{})},
			Timeout: time.Second, Rules: f.rules,
		}
		if wired {
			cfg.End = endNone
		}
		out, err := gate.New(cfg).Call(context.Background(), localClient, "probe_R0", nil)
		if err != nil || out.Allowed != wired {
			t.Errorf("wired %t: %+v, %v", wired, out, err)
		}
	}
}

func TestGateWithoutARuleSetRefusesEveryCall(t *testing.T) {
	t.Parallel()
	var runs atomic.Int32
	log, err := audit.Open(filepath.Join(t.TempDir(), "audit.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = log.Close() })
	g := gate.New(gate.Config{End: endNone, Audit: log, Tools: []catalog.Tool{probeTool(catalog.R0, &runs)}, Timeout: time.Second})

	out, err := g.Call(context.Background(), localClient, "probe_R0", nil)

	if err != nil || out.Allowed || runs.Load() != 0 || !strings.Contains(out.Message, "rules") {
		t.Fatalf("call = %+v, %v, runs = %d; want a refusal", out, err, runs.Load())
	}
}

func TestClientIsLimitedToItsCallsPerMinuteAndRecovers(t *testing.T) {
	t.Parallel()
	f := newFixture(t, defaultRules())
	f.gate.SetLimit(rules.ProfileLocal, 3)
	now := time.Unix(1_800_000_000, 0)
	f.gate.SetClock(func() time.Time { return now })
	other := &gate.Principal{Client: "client-b", Profile: rules.ProfileLocal}

	for i := range 3 {
		if out, _ := f.gate.Call(context.Background(), localClient, "probe_R0", nil); !out.Allowed {
			t.Fatalf("call %d within the limit was refused", i+1)
		}
	}
	out, err := f.gate.Call(context.Background(), localClient, "probe_R0", nil)
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	if out.Allowed || f.runs[catalog.R0].Load() != 3 {
		t.Fatalf("the fourth call ran: allowed = %t, runs = %d", out.Allowed, f.runs[catalog.R0].Load())
	}
	records := f.records(t)
	if last := records[len(records)-1]; last["decision"] != "rate_limited" || last["result"] != "refused" {
		t.Fatalf("audit record of the refused call = %v", last)
	}

	// Another client has its own allowance.
	if out, _ := f.gate.Call(context.Background(), other, "probe_R0", nil); !out.Allowed {
		t.Fatal("another client was refused because of the first one's calls")
	}

	// A third of a minute refills one call of three.
	now = now.Add(21 * time.Second)
	if out, _ := f.gate.Call(context.Background(), localClient, "probe_R0", nil); !out.Allowed {
		t.Fatal("the client was still refused after waiting")
	}
	if out, _ := f.gate.Call(context.Background(), localClient, "probe_R0", nil); out.Allowed {
		t.Fatal("the client got more than its refill")
	}
}

// A record keeps a refused call's arguments up to a bound, then their size
// and hash, and none beyond the allowance: a client cannot fill the disk
// with what it sends. The control is a call with few.
func TestARefusedCallRecordsNoMoreThanABoundOfItsArguments(t *testing.T) {
	t.Parallel()
	f := newFixture(t, defaultRules())
	f.gate.SetLimit(rules.ProfileLocal, 2)
	now := time.Unix(1_800_000_000, 0)
	f.gate.SetClock(func() time.Time { return now })
	long := `{"text":"` + strings.Repeat("x", 64<<10) + `"}`
	for _, args := range []string{`{"text":"few"}`, long, long} {
		if _, err := f.gate.Call(context.Background(), localClient, "no_such_tool", json.RawMessage(args)); err != nil {
			t.Fatal(err)
		}
	}
	records := f.records(t)
	if got := fmt.Sprint(records[0]["arguments"]); got != "map[text:few]" {
		t.Errorf("few arguments are recorded as %s", got)
	}
	if kept, ok := records[1]["arguments"].(map[string]any); !ok || kept["omitted_bytes"] != float64(len(long)) || len(kept) != 2 {
		t.Errorf("long arguments are recorded as %.200v", records[1]["arguments"])
	}
	if records[2]["decision"] != "rate_limited" || records[2]["arguments"] != nil {
		t.Errorf("beyond the allowance: %.200v", records[2])
	}
}

// Refused calls count too, so a client cannot fill the audit log faster
// than its limit allows.
func TestRefusedCallsCountAgainstTheLimit(t *testing.T) {
	t.Parallel()
	f := newFixture(t, defaultRules())
	f.gate.SetLimit(rules.ProfileLocal, 2)
	now := time.Unix(1_800_000_000, 0)
	f.gate.SetClock(func() time.Time { return now })

	for range 2 {
		if _, err := f.gate.Call(context.Background(), localClient, "no_such_tool", nil); err != nil {
			t.Fatal(err)
		}
	}
	if out, _ := f.gate.Call(context.Background(), localClient, "probe_R0", nil); out.Allowed {
		t.Fatal("an allowed call ran after the limit was used up by refused ones")
	}
}

const kitchenOn = `{"entity_id":"light.kitchen"}`

func (f fixture) call(t *testing.T, principal *gate.Principal, tool, args string) gate.Outcome {
	t.Helper()
	out, err := f.gate.Call(context.Background(), principal, tool, json.RawMessage(args))
	if err != nil {
		t.Fatalf("call %s: %v", tool, err)
	}
	return out
}

// decide approves or denies the one waiting request as admin-1.
func (f fixture) decide(t *testing.T, approve bool) approval.Request {
	t.Helper()
	pending := f.approvals.Pending()
	if len(pending) != 1 {
		t.Fatalf("%d requests wait, want 1", len(pending))
	}
	if err := f.approvals.Decide(context.Background(), pending[0].ID, approve, "admin-1"); err != nil {
		t.Fatalf("decide: %v", err)
	}
	return pending[0]
}

// The approval decision, end to end on a real control tool: the call waits
// without running, runs once after the approval, and waits again after.
func TestCallThatNeedsApprovalRunsOnceAfterAnAdministratorApprovedIt(t *testing.T) {
	t.Parallel()
	f := newFixture(t, defaultRules())

	first := f.call(t, localClient, "light_turn_on", kitchenOn)
	if !first.Waiting || first.Allowed || first.Output != nil || !strings.HasPrefix(first.Message, "NOT RUN YET") {
		t.Fatalf("first call = %+v, want it to wait", first)
	}
	if len(f.home.called()) != 0 {
		t.Fatal("the service was called before the approval")
	}
	shown := f.decide(t, true)
	if shown.Sentence.In(phrase.English) != "Turn on light.kitchen" || shown.Client != "client-a" || shown.Tool != "light_turn_on" ||
		len(shown.Entities) != 1 || shown.Entities[0].ID != "light.kitchen" || shown.Entities[0].Name != "Kitchen ceiling" || shown.Entities[0].Rules != nil ||
		string(shown.Arguments) != kitchenOn {
		t.Fatalf("the owner was shown %+v", shown)
	}

	// The same JSON value, written differently.
	second := f.call(t, localClient, "light_turn_on", ` { "entity_id" : "light.kitchen" } `)
	if !second.Allowed || second.Waiting || !strings.Contains(string(second.Output), `"called":"light.turn_on"`) {
		t.Fatalf("call after the approval = %+v", second)
	}
	want := `{"domain":"light","service":"turn_on","target":{"entity_id":["light.kitchen"]}}`
	if calls := f.home.called(); len(calls) != 1 || calls[0] != want {
		t.Fatalf("services called = %v, want one %s", calls, want)
	}

	third := f.call(t, localClient, "light_turn_on", kitchenOn)
	if !third.Waiting || len(f.home.called()) != 1 {
		t.Fatalf("the approval was used twice: %+v, %d service calls", third, len(f.home.called()))
	}

	records := f.records(t)
	if len(records) != 5 {
		t.Fatalf("%d audit records, want 5: %v", len(records), records)
	}
	if r := records[0]; r["decision"] != "ask" || r["result"] != "waiting for approval" || r["approver"] != nil {
		t.Errorf("record of the waiting call = %v", r)
	}
	if r := records[1]; r["event"] != "action_approved" || r["approver"] != "admin-1" || r["tool"] != "light_turn_on" {
		t.Errorf("record of the approval = %v", r)
	}
	// The run is announced once approved, and its outcome names the intent.
	if r := records[2]; r["phase"] != "intent" || r["decision"] != "ask" || r["approver"] != "admin-1" || r["arguments"] == nil || r["result"] != nil {
		t.Errorf("intent of the run = %v", r)
	}
	if r := records[3]; r["intent"] != records[2]["seq"] || r["approver"] != "admin-1" || r["arguments"] != nil ||
		!strings.HasPrefix(fmt.Sprint(r["result"]), "ok: ") {
		t.Errorf("outcome of the run = %v", r)
	}
}

func TestApprovalDoesNotCarryOverToAnotherClientToolOrEntity(t *testing.T) {
	t.Parallel()
	f := newFixture(t, defaultRules())
	f.call(t, localClient, "light_turn_on", kitchenOn)
	f.decide(t, true)

	otherClient := &gate.Principal{Client: "client-b", Profile: rules.ProfileLocal}
	if out := f.call(t, otherClient, "light_turn_on", kitchenOn); !out.Waiting {
		t.Errorf("another client used the approval: %+v", out)
	}
	if out := f.call(t, localClient, "light_turn_off", kitchenOn); !out.Waiting {
		t.Errorf("another tool used the approval: %+v", out)
	}
	if out := f.call(t, localClient, "light_turn_on", `{"entity_id":"light.hall"}`); !out.Waiting {
		t.Errorf("another entity used the approval: %+v", out)
	}
	if calls := f.home.called(); len(calls) != 0 {
		t.Fatalf("services called without an approval of their own: %v", calls)
	}
	if out := f.call(t, localClient, "light_turn_on", kitchenOn); !out.Allowed {
		t.Fatalf("the approved call itself did not run: %+v", out)
	}
}

func TestDeniedCallDoesNotRunAndIsRecorded(t *testing.T) {
	t.Parallel()
	f := newFixture(t, defaultRules())
	f.call(t, localClient, "light_turn_on", kitchenOn)
	f.decide(t, false)

	out := f.call(t, localClient, "light_turn_on", kitchenOn)

	if out.Allowed || out.Waiting || !strings.Contains(out.Message, "denied") || len(f.home.called()) != 0 {
		t.Fatalf("call after the denial = %+v, %d service calls", out, len(f.home.called()))
	}
	records := f.records(t)
	if r := records[len(records)-1]; r["result"] != "refused: denied by an administrator" || r["approver"] != "admin-1" {
		t.Fatalf("record = %v", r)
	}
}

// An entity is controlled only if a rule selects it — whether the rule
// asks for an approval or allows. Nothing else is even put before the
// owner, and the refusal does not tell the client whether it exists, nor
// what it is: a group, a template entity and an entity of ha-airlock's own
// App, none under a rule, are refused by the rules as an entity that does
// not exist is.
func TestOnlyEntitiesARuleSelectsAreControlled(t *testing.T) {
	t.Parallel()
	allow := defaultRules()
	allow[1].Effect = rules.Allow
	sets := map[string][]rules.Rule{"ask": defaultRules(), "allow": allow}
	for name, set := range sets {
		f := newFixture(t, set)
		f.home.mu.Lock()
		for _, id := range []string{"switch.group", "switch.template", "switch.app_other"} {
			f.home.labels[id] = []string{"other"}
		}
		f.home.platform["switch.group"] = "group"
		f.home.platform["switch.template"] = "template"
		f.home.device["switch.app_other"] = "app-device"
		f.home.mu.Unlock()
		calls := []struct{ tool, entity, why string }{
			{"light_turn_on", "light.cellar", "carries another label"},
			{"light_turn_on", "light.unknown", "does not exist"},
			{"switch_turn_on", "switch.group", "is a group"},
			{"switch_turn_on", "switch.template", "is a template entity"},
			{"switch_turn_on", "switch.app_other", "lies on the App's device"},
		}
		messages := make([]string, 0, len(calls))
		for _, c := range calls {
			out := f.call(t, localClient, c.tool, `{"entity_id":"`+c.entity+`"}`)
			if out.Allowed || out.Waiting {
				t.Errorf("%s: %s (%s) = %+v, want a refusal", name, c.entity, c.why, out)
			}
			messages = append(messages, out.Message)
		}
		for i, m := range messages {
			if m != messages[0] {
				t.Errorf("%s: the refusal of %s (%s) tells the client what it is: %q, want %q", name, calls[i].entity, calls[i].why, m, messages[0])
			}
		}
		if out := f.call(t, localClient, "light_turn_on", `{"entity_id":"lock.front_door"}`); out.Allowed || out.Waiting {
			t.Errorf("%s: an entity of another domain = %+v", name, out)
		}
		if len(f.approvals.Pending()) != 0 || len(f.home.called()) != 0 {
			t.Errorf("%s: %d requests wait, %d services called; want none", name, len(f.approvals.Pending()), len(f.home.called()))
		}
		records := f.records(t)
		for i, c := range calls {
			if records[i]["decision"] != "deny" || records[i]["result"] != "refused: no rule allows it" {
				t.Errorf("%s: record of %s = %v", name, c.entity, records[i])
			}
		}
	}

	f := newFixture(t, allow)
	if out := f.call(t, localClient, "light_turn_on", kitchenOn); !out.Allowed || len(f.home.called()) != 1 {
		t.Fatalf("a selected entity under allow = %+v", out)
	}
	if r := f.records(t)[0]; r["decision"] != "allow" || fmt.Sprint(r["rules"]) != "[control-airlock]" {
		t.Fatalf("record = %v", r)
	}
}

// A denial is not lifted by an allow, whatever their order: the lamp a
// rule denies stays dark under a rule that allows every light.
func TestADenialIsNotLiftedByAnAllow(t *testing.T) {
	t.Parallel()
	set := with(defaultRules(), rules.Allow, rules.Control)
	set = append(set, rules.Rule{
		ID: "not-the-kitchen", Enabled: true, Subject: rules.Selector{Entities: []string{"light.kitchen"}},
		Classes: []rules.Class{rules.Control}, Effect: rules.Deny,
	})
	f := newFixture(t, set)
	if out := f.call(t, localClient, "light_turn_on", kitchenOn); out.Allowed || out.Waiting {
		t.Errorf("the denied lamp = %+v", out)
	}
	if r := f.records(t)[0]; r["result"] != "refused: denied by not-the-kitchen" {
		t.Errorf("record = %v", r)
	}
	if out := f.call(t, localClient, "light_turn_on", `{"entity_id":"light.cellar"}`); !out.Allowed {
		t.Errorf("another lamp = %+v", out)
	}
}

// A call repeated after its approval is decided afresh, with the
// registries and the rules as they are then: a label taken away or a rule tightened while
// the call waited stops it.
func TestADenialAfterTheApprovalStopsTheCall(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(f *fixture){
		// The kitchen area carries the label too; the cellar does not.
		"moved out of the label": func(f *fixture) {
			f.home.setLabels("light.kitchen")
			f.home.moveTo("light.kitchen", "cellar")
		},
		"rule tightened": func(f *fixture) {
			f.rules.put(append(defaultRules(), rules.Rule{
				ID: "dark", Enabled: true, Subject: rules.Selector{All: true}, Classes: []rules.Class{rules.Control}, Effect: rules.Deny,
			}))
		},
		"rules broken": func(f *fixture) { f.rules.broken.Store(true) },
	} {
		f := newFixture(t, defaultRules())
		f.call(t, localClient, "light_turn_on", kitchenOn)
		f.decide(t, true)
		change(&f)

		out := f.call(t, localClient, "light_turn_on", kitchenOn)

		if out.Allowed || out.Waiting || len(f.home.called()) != 0 {
			t.Fatalf("%s: call = %+v, %d service calls; want a refusal", name, out, len(f.home.called()))
		}
	}
}

func TestApprovedCallDoesNotRunWhileTheKillSwitchIsEngaged(t *testing.T) {
	t.Parallel()
	f := newFixture(t, defaultRules())
	f.call(t, localClient, "light_turn_on", kitchenOn)
	f.decide(t, true)
	f.halted.Store(true)

	out := f.call(t, localClient, "light_turn_on", kitchenOn)

	if out.Allowed || len(f.home.called()) != 0 || !strings.Contains(out.Message, "halted") {
		t.Fatalf("call = %+v, %d service calls", out, len(f.home.called()))
	}
}

// A change about no existing object waits like an action, and runs after
// the approval.
func TestApprovalWorksForACallWithoutEntities(t *testing.T) {
	t.Parallel()
	f := newFixture(t, changeRules())
	if out := f.call(t, localClient, "probe_R2", `{}`); !out.Waiting || f.runs[catalog.R2].Load() != 0 {
		t.Fatalf("%+v", out)
	}
	if shown := f.decide(t, true); shown.Sentence.In(phrase.English) != "Run probe R2" {
		t.Fatalf("the owner was shown %q", shown.Sentence.In(phrase.English))
	}
	if out := f.call(t, localClient, "probe_R2", `{}`); !out.Allowed || f.runs[catalog.R2].Load() != 1 {
		t.Fatalf("after approval: %+v", out)
	}
}

func TestToolAboveR0ThatDoesNotStateItsActionIsRefused(t *testing.T) {
	t.Parallel()
	var runs atomic.Int32
	silent := probeTool(catalog.R1, &runs)
	silent.Name, silent.Act = "silent", nil
	other := probeTool(catalog.R1, &runs)
	other.Name = "other"
	other.Act = func(json.RawMessage, catalog.Facts) (catalog.Action, error) {
		return catalog.Action{Sentence: phrase.Sentence{Form: phrase.Run, Object: "acts_elsewhere"}, Entities: []string{"light.hall"}}, nil
	}
	f := newFixture(t, with(defaultRules(), rules.Allow, rules.Control), silent, other)

	for _, name := range []string{"silent", "other"} {
		out := f.call(t, localClient, name, `{}`)
		if out.Allowed || runs.Load() != 0 {
			t.Fatalf("%s: call = %+v, runs = %d", name, out, runs.Load())
		}
		if r := lastRecord(t, &f); r["decision"] != "undeclared_action" {
			t.Fatalf("%s: record = %v", name, r)
		}
	}
}

func TestCallThatNeedsApprovalIsRefusedWhereNoneCanBeGiven(t *testing.T) {
	t.Parallel()
	f := newFixture(t, defaultRules())
	log, err := audit.Open(filepath.Join(t.TempDir(), "audit.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = log.Close() })
	var runs atomic.Int32
	g := gate.New(gate.Config{
		End:   endNone,
		Audit: log, Core: f.home, Tools: []catalog.Tool{probeTool(catalog.R1, &runs)}, Timeout: time.Second,
		Rules: f.rules, App: testSlug,
	})

	out, err := g.Call(context.Background(), localClient, "probe_R1", nil)

	if err != nil || out.Allowed || out.Waiting || runs.Load() != 0 {
		t.Fatalf("call = %+v, %v, runs = %d", out, err, runs.Load())
	}
}

func TestClientWithTooManyWaitingCallsIsToldSo(t *testing.T) {
	t.Parallel()
	f := newFixture(t, changeRules())
	var last gate.Outcome
	for i := range 6 {
		last = f.call(t, localClient, "probe_R2", `{"n":`+string(rune('0'+i))+`}`)
	}
	if last.Waiting || last.Allowed || !strings.Contains(last.Message, "too many") || len(f.approvals.Pending()) != 5 {
		t.Fatalf("sixth call = %+v, %d waiting", last, len(f.approvals.Pending()))
	}
}

// Do refuses: this stand-in speaks no REST.
func (*home) Do(context.Context, string, string, string, any, any) error {
	return errors.New("this stand-in speaks no REST")
}

// landedFresh is the read-back of a creation whose entity Home Assistant
// registered fresh.
func landedFresh(context.Context, catalog.Core, string) ([]string, error) { return nil, nil }

// The always-approval and the profile floor are bound to R3, so a tool
// of a tier the gate does not run, or a system class below R3, runs
// nothing, under a rule that would allow it and for the local profile.
// The control is a tool of R1 with the class control, which runs.
func TestATierOrSystemClassTheGateDoesNotRunIsRefused(t *testing.T) {
	t.Parallel()
	var runs atomic.Int32
	tool := func(name string, tier catalog.Tier, class rules.Class) catalog.Tool {
		return catalog.Tool{
			Name: name, Tier: tier, Class: class, Subjects: catalog.Subjects{Source: catalog.SourceNone},
			Act: func(json.RawMessage, catalog.Facts) (catalog.Action, error) {
				return catalog.Action{Sentence: phrase.Sentence{Form: phrase.Run, Object: name}}, nil
			},
			Handler: func(context.Context, catalog.Core, json.RawMessage) (json.RawMessage, error) {
				runs.Add(1)
				return json.RawMessage(`{}`), nil
			},
		}
	}
	set := with(with(nil, rules.Allow, rules.Control), rules.Ask, rules.SystemBackup)
	set[1].ID = "all-ask-system"
	f := newFixture(t, set,
		tool("r4_control", catalog.R4, rules.Control), tool("r5_control", "R5", rules.Control),
		tool("r1_system", catalog.R1, rules.SystemBackup), tool("r1_control", catalog.R1, rules.Control))
	for _, name := range []string{"r4_control", "r5_control", "r1_system"} {
		out := f.call(t, localClient, name, `{}`)
		if out.Allowed || out.Waiting || runs.Load() != 0 {
			t.Errorf("%s: %+v, runs %d", name, out, runs.Load())
		}
	}
	if out := f.call(t, localClient, "r1_control", `{}`); !out.Allowed || runs.Load() != 1 {
		t.Fatalf("control: %+v, runs %d", out, runs.Load())
	}
}

func (*home) Text(context.Context, string, string, catalog.Query) (catalog.Text, error) {
	return catalog.Text{}, errors.New("no text read here")
}

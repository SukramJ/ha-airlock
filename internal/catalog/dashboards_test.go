// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/content"
	"github.com/SukramJ/ha-airlock/internal/hacore"
)

// lovelaceHome is Core's dashboards and their configurations, as the
// tools see them: a dashboard's id is its url_path slugified
// (helpers/collection.py:96-106 @7cabde12812), a create adds one in
// storage mode, a delete takes its configuration with it
// (components/lovelace/__init__.py:193-195), a read of a dashboard without
// a configuration answers config_not_found (websocket.py:65-66). It
// records every command with its parameters.
type lovelaceHome struct {
	dashboards []map[string]any
	configs    map[string]string
	sent       []string
	// refuseSave answers every lovelace/config/save with an error.
	refuseSave bool
	// unsentSave answers every lovelace/config/save with an error that
	// says it never left.
	unsentSave bool
	// loseSave stores what a lovelace/config/save carries and answers with
	// an error that is not Core's: the answer was lost.
	loseSave bool
	// onConfig is called after each lovelace/config, to change what a
	// later read finds.
	onConfig func(h *lovelaceHome)
}

func newLovelaceHome() *lovelaceHome {
	return &lovelaceHome{
		dashboards: []map[string]any{
			{
				"id": "airlock_energy", "url_path": "airlock-energy", "mode": "storage", "title": "Energy", "icon": "mdi:flash",
				"show_in_sidebar": true, "require_admin": false,
			},
			{"url_path": "yaml-dash", "mode": "yaml", "title": "YAML", "show_in_sidebar": true, "require_admin": false},
		},
		configs: map[string]string{"airlock-energy": storedEnergy},
	}
}

const (
	// clientEnergy is a configuration as a client writes it, storedEnergy
	// as ha-airlock stores it.
	clientEnergy = `{"views":[{"type":"masonry","title":"Energy","cards":[{"type":"tile","entity":"light.desk","control":"toggle"}]}]}`
	storedEnergy = `{"views":[{"type":"masonry","title":"Energy","cards":[{"type":"tile","entity":"light.desk",` +
		`"tap_action":{"action":"none"},"hold_action":{"action":"none"},"double_tap_action":{"action":"none"},` +
		`"icon_tap_action":{"action":"toggle"},"icon_hold_action":{"action":"none"},"icon_double_tap_action":{"action":"none"}}]}]}`
	clientHeading = `{"views":[{"type":"masonry","cards":[{"type":"heading","heading":"Home"}]}]}`
)

func (h *lovelaceHome) Call(_ context.Context, command string, params, out any) error {
	raw, _ := json.Marshal(params)
	h.sent = append(h.sent, command+" "+string(raw))
	var msg map[string]any
	_ = json.Unmarshal(raw, &msg)
	var answer any
	switch command {
	case "lovelace/dashboards/list":
		answer = h.dashboards
	case "lovelace/config":
		path, _ := msg["url_path"].(string)
		config, ok := h.configs[path]
		if h.onConfig != nil {
			h.onConfig(h)
		}
		if !ok {
			return &hacore.CommandError{Code: "config_not_found", Message: "No config found."}
		}
		return json.Unmarshal([]byte(config), out)
	case "lovelace/config/save":
		if h.refuseSave {
			return &hacore.CommandError{Code: "error", Message: "Not supported"}
		}
		if h.unsentSave {
			return fmt.Errorf("lovelace/config/save: %w: the connection could not be opened", hacore.ErrNotSent)
		}
		path, _ := msg["url_path"].(string)
		config, _ := json.Marshal(msg["config"])
		h.configs[path] = string(config)
		if h.loseSave {
			return errors.New("the connection broke")
		}
		answer = nil
	case "lovelace/dashboards/create":
		path, _ := msg["url_path"].(string)
		msg["id"] = strings.ReplaceAll(path, "-", "_")
		msg["mode"] = "storage"
		h.dashboards = append(h.dashboards, msg)
		answer = msg
	case "lovelace/dashboards/update":
		i := h.index(msg["dashboard_id"])
		if i < 0 {
			return &hacore.CommandError{Code: "not_found", Message: "not found"}
		}
		for key, value := range msg {
			if key == "dashboard_id" {
				continue
			}
			h.dashboards[i][key] = value
			if key == "icon" && value == nil {
				delete(h.dashboards[i], "icon")
			}
		}
		answer = h.dashboards[i]
	case "lovelace/dashboards/delete":
		i := h.index(msg["dashboard_id"])
		if i < 0 {
			return &hacore.CommandError{Code: "not_found", Message: "not found"}
		}
		path, _ := h.dashboards[i]["url_path"].(string)
		delete(h.configs, path)
		h.dashboards = slices.Delete(h.dashboards, i, i+1)
		answer = nil
	default:
		return fmt.Errorf("unexpected command %s", command)
	}
	if out == nil {
		return nil
	}
	encoded, err := json.Marshal(answer)
	if err != nil {
		return err
	}
	return json.Unmarshal(encoded, out)
}

func (h *lovelaceHome) Do(context.Context, string, string, string, any, any) error {
	return errors.New("no REST request is expected")
}

func (h *lovelaceHome) index(id any) int {
	return slices.IndexFunc(h.dashboards, func(d map[string]any) bool { return d["id"] == id })
}

// sentOf returns the commands of the type that were sent, with their
// parameters.
func (h *lovelaceHome) sentOf(command string) []string {
	var out []string
	for _, s := range h.sent {
		if c, params, _ := strings.Cut(s, " "); c == command {
			out = append(out, params)
		}
	}
	return out
}

func dashboardTool(t *testing.T, name string) catalog.Tool {
	t.Helper()
	tool, ok := catalog.Lookup(name)
	if !ok {
		t.Fatalf("no tool %s", name)
	}
	return tool
}

// dashboardWrite plans the tool's call on home and applies it, each
// through the tool's declaration.
func dashboardWrite(t *testing.T, home *lovelaceHome, name, args string) (catalog.Change, error) {
	t.Helper()
	tool := dashboardTool(t, name)
	change, err := tool.Plan(context.Background(), declared(t, name, home, false), json.RawMessage(args))
	if err != nil {
		t.Fatalf("%s: plan: %v", name, err)
	}
	change = declaredChange(t, name, change, false)
	_, _, err = change.Apply(context.Background(), home)
	return change, err
}

// dashboardUndo reverts what the change left, as the journal records it,
// and applies the undo.
func dashboardUndo(t *testing.T, home *lovelaceHome, name string, change catalog.Change) (catalog.Change, error) {
	t.Helper()
	held := change.After
	if change.Left != nil {
		left, err := change.Left(context.Background(), home, change.Object)
		if err != nil {
			t.Fatalf("%s: read back: %v", name, err)
		}
		held = left
	}
	undo, err := dashboardTool(t, name).Revert(context.Background(), declared(t, name, home, true), catalog.Recorded{
		Object: change.Object, Key: change.Key, Before: change.Before, Held: held,
	})
	if err != nil {
		return catalog.Change{}, err
	}
	undo = declaredChange(t, name, undo, true)
	_, _, err = undo.Apply(context.Background(), home)
	return undo, err
}

func TestDashboardListGivesEveryListedDashboardWithItsMode(t *testing.T) {
	t.Parallel()
	home := newLovelaceHome()
	out, err := dashboardTool(t, "dashboard_list").Handler(context.Background(), declared(t, "dashboard_list", home, false), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"dashboards":[{"url_path":"airlock-energy","title":"Energy","icon":"mdi:flash","show_in_sidebar":true,` +
		`"require_admin":false,"mode":"storage"},{"url_path":"yaml-dash","title":"YAML","show_in_sidebar":true,` +
		`"require_admin":false,"mode":"yaml"}]}`
	if string(out) != want {
		t.Errorf("list = %s\nwant %s", out, want)
	}
}

func TestDashboardGetReturnsTheFormAClientWrites(t *testing.T) {
	t.Parallel()
	home := newLovelaceHome()
	get := dashboardTool(t, "dashboard_get")
	out, err := get.Handler(context.Background(), declared(t, "dashboard_get", home, false), json.RawMessage(`{"url_path":"airlock-energy"}`))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"dashboard":{"url_path":"airlock-energy","title":"Energy","icon":"mdi:flash","show_in_sidebar":true,` +
		`"require_admin":false},"config":` + clientEnergy + `}`
	if !sameValue(string(out), want) {
		t.Errorf("get = %s\nwant %s", out, want)
	}
	if got := home.sentOf("lovelace/config"); len(got) != 1 || got[0] != `{"url_path":"airlock-energy"}` {
		t.Errorf("lovelace/config was sent %v; want the url_path and nothing else", got)
	}

	// A dashboard without a configuration reads as null.
	delete(home.configs, "airlock-energy")
	out, err = get.Handler(context.Background(), home, json.RawMessage(`{"url_path":"airlock-energy"}`))
	if err != nil || !strings.HasSuffix(string(out), `"config":null}`) {
		t.Errorf("get without a configuration = %s, %v", out, err)
	}
}

// A YAML dashboard's configuration is never requested: Core reads its
// file with !secret resolved (ADR 0017, decision 8).
func TestDashboardToolsRefuseAYAMLDashboardBeforeReadingIt(t *testing.T) {
	t.Parallel()
	for name, args := range map[string]string{
		"dashboard_get":    `{"url_path":"yaml-dash"}`,
		"dashboard_update": `{"url_path":"yaml-dash","title":"X"}`,
		"dashboard_save":   `{"url_path":"yaml-dash","config":` + clientHeading + `}`,
		"dashboard_delete": `{"url_path":"yaml-dash"}`,
	} {
		home := newLovelaceHome()
		tool := dashboardTool(t, name)
		var err error
		if tool.Plan != nil {
			_, err = tool.Plan(context.Background(), home, json.RawMessage(args))
		} else {
			_, err = tool.Handler(context.Background(), home, json.RawMessage(args))
		}
		if err == nil || !strings.Contains(err.Error(), "YAML") {
			t.Errorf("%s on a YAML dashboard: %v", name, err)
		}
		if got := home.sentOf("lovelace/config"); len(got) != 0 {
			t.Errorf("%s requested a YAML dashboard's configuration: %v", name, got)
		}
	}
}

func TestDashboardCreationSavesTheComposedConfigAndIsUndoneByDeletingIt(t *testing.T) {
	t.Parallel()
	home := newLovelaceHome()
	change, err := dashboardWrite(t, home, "dashboard_create", `{"url_path":"airlock-new","title":"New","config":`+clientEnergy+`}`)
	if err != nil {
		t.Fatal(err)
	}
	if got := home.sentOf("lovelace/dashboards/create"); len(got) != 1 ||
		got[0] != `{"require_admin":false,"show_in_sidebar":true,"title":"New","url_path":"airlock-new"}` {
		t.Errorf("create sent %v", got)
	}
	if got := home.configs["airlock-new"]; !sameValue(got, storedEnergy) {
		t.Errorf("saved %s, want %s", got, storedEnergy)
	}
	left, err := change.Left(context.Background(), home, "airlock-new")
	if err != nil || !sameValue(string(left), string(change.After)) {
		t.Errorf("read back %s (%v), want %s", left, err, change.After)
	}
	if _, err := dashboardUndo(t, home, "dashboard_create", change); err != nil {
		t.Fatal(err)
	}
	if got := home.sentOf("lovelace/dashboards/delete"); len(got) != 1 || got[0] != `{"dashboard_id":"airlock_new"}` {
		t.Errorf("the undo deleted %v; want the id from the list", got)
	}
	if _, ok := home.configs["airlock-new"]; ok || len(home.dashboards) != 2 {
		t.Errorf("the undo left %v, %v", home.dashboards, home.configs)
	}
}

// A dashboard without its configuration would show a generated one of
// every entity: where Core refuses the save, the new dashboard is deleted
// again.
func TestDashboardCreationWhoseConfigIsRefusedIsDeletedAgain(t *testing.T) {
	t.Parallel()
	home := newLovelaceHome()
	home.refuseSave = true
	_, err := dashboardWrite(t, home, "dashboard_create", `{"url_path":"airlock-new","title":"New","config":`+clientHeading+`}`)
	var unconfirmed *catalog.Unconfirmed
	if err == nil || errors.As(err, &unconfirmed) || !strings.Contains(err.Error(), "deleted again") {
		t.Fatalf("a refused save: %v", err)
	}
	if got := home.sentOf("lovelace/dashboards/delete"); len(got) != 1 || len(home.dashboards) != 2 {
		t.Errorf("deleted %v; dashboards %v", got, home.dashboards)
	}
}

// A save whose answer was lost may have landed: the new dashboard is not
// deleted again, and the error is not Core's, so that the gate records the
// write as of unknown outcome (ADR 0016).
func TestDashboardCreationWhoseSaveGotNoAnswerIsNotDeletedAgain(t *testing.T) {
	t.Parallel()
	home := newLovelaceHome()
	home.loseSave = true
	_, err := dashboardWrite(t, home, "dashboard_create", `{"url_path":"airlock-new","title":"New","config":`+clientHeading+`}`)
	var answered *hacore.CommandError
	if err == nil || errors.As(err, &answered) {
		t.Fatalf("a lost save: %v", err)
	}
	if got := home.sentOf("lovelace/dashboards/delete"); len(got) != 0 || len(home.dashboards) != 3 {
		t.Errorf("deleted %v; dashboards %v", got, home.dashboards)
	}
}

// A save that never left saved nothing: the new dashboard is deleted
// again, as for Core's refusal.
func TestDashboardCreationWhoseSaveWasNotSentIsDeletedAgain(t *testing.T) {
	t.Parallel()
	home := newLovelaceHome()
	home.unsentSave = true
	_, err := dashboardWrite(t, home, "dashboard_create", `{"url_path":"airlock-new","title":"New","config":`+clientHeading+`}`)
	if err == nil || !strings.Contains(err.Error(), "deleted again") {
		t.Fatalf("a save not sent: %v", err)
	}
	if got := home.sentOf("lovelace/dashboards/delete"); len(got) != 1 || len(home.dashboards) != 2 {
		t.Errorf("deleted %v; dashboards %v", got, home.dashboards)
	}
}

// A new dashboard needs a hyphen; an existing one of one word is named.
func TestDashboardCreationNeedsAHyphenAndAOneWordDashboardIsNamed(t *testing.T) {
	t.Parallel()
	home := newLovelaceHome()
	if _, err := dashboardTool(t, "dashboard_create").Plan(context.Background(), home,
		json.RawMessage(`{"url_path":"single","title":"X","config":`+clientHeading+`}`)); err == nil || len(home.sent) != 0 {
		t.Errorf("a one-word creation: %v; sent %v", err, home.sent)
	}
	got, err := dashboardTool(t, "dashboard_get").Subjects.Named(json.RawMessage(`{"url_path":"lovelace"}`))
	if err != nil || len(got) != 1 || got[0] != "lovelace" {
		t.Errorf("the dashboard lovelace is named %v, %v", got, err)
	}
}

// A stored configuration that has the client's form but not the action
// keys ha-airlock writes is passed as text, which the gate's check refuses.
func TestDashboardGetPassesAConfigItCannotReadAsText(t *testing.T) {
	t.Parallel()
	home := newLovelaceHome()
	home.configs["airlock-energy"] = clientEnergy
	out, err := dashboardTool(t, "dashboard_get").Handler(context.Background(), home, json.RawMessage(`{"url_path":"airlock-energy"}`))
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Config json.RawMessage `json:"config"`
	}
	if json.Unmarshal(out, &got) != nil || !strings.HasPrefix(string(got.Config), `"`) {
		t.Errorf("get = %s, want the config as text", out)
	}
}

func TestDashboardCreationRefusesATakenURLPath(t *testing.T) {
	t.Parallel()
	home := newLovelaceHome()
	tool := dashboardTool(t, "dashboard_create")
	for _, path := range []string{"airlock-energy", "yaml-dash"} {
		_, err := tool.Plan(context.Background(), home, json.RawMessage(`{"url_path":"`+path+`","title":"X","config":`+clientHeading+`}`))
		if err == nil || !strings.Contains(err.Error(), "exists already") {
			t.Errorf("create over %s: %v", path, err)
		}
	}
	if got := home.sentOf("lovelace/dashboards/create"); len(got) != 0 {
		t.Errorf("created %v", got)
	}
}

func TestDashboardCreationRefusesWhatTheTableDoesNotHoldWithItsPlace(t *testing.T) {
	t.Parallel()
	home := newLovelaceHome()
	_, err := dashboardTool(t, "dashboard_create").Plan(context.Background(), home,
		json.RawMessage(`{"url_path":"airlock-new","title":"X","config":{"views":[{"type":"masonry","cards":[{"type":"custom:x"}]}]}}`))
	if err == nil || !strings.HasPrefix(err.Error(), "config.views[0].cards[0].type") {
		t.Errorf("a custom card: %v", err)
	}
	if len(home.sent) != 0 {
		t.Errorf("sent %v before refusing", home.sent)
	}
}

func TestDashboardUpdateSendsThePanelByTheListedIDAndIsUndone(t *testing.T) {
	t.Parallel()
	home := newLovelaceHome()
	change, err := dashboardWrite(t, home, "dashboard_update", `{"url_path":"airlock-energy","title":"Power","icon":null}`)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"dashboard_id":"airlock_energy","icon":null,"require_admin":false,"show_in_sidebar":true,"title":"Power"}`
	if got := home.sentOf("lovelace/dashboards/update"); len(got) != 1 || got[0] != want {
		t.Errorf("update sent %v, want %s", got, want)
	}
	if _, err := dashboardUndo(t, home, "dashboard_update", change); err != nil {
		t.Fatal(err)
	}
	if got := home.dashboards[0]; got["title"] != "Energy" || got["icon"] != "mdi:flash" {
		t.Errorf("the undo left %v", got)
	}
}

func TestDashboardSaveIsUndoneBySavingTheConfigBefore(t *testing.T) {
	t.Parallel()
	home := newLovelaceHome()
	change, err := dashboardWrite(t, home, "dashboard_save", `{"url_path":"airlock-energy","config":`+clientHeading+`}`)
	if err != nil {
		t.Fatal(err)
	}
	if got := home.configs["airlock-energy"]; strings.Contains(got, "light.desk") || !strings.Contains(got, `"heading":"Home"`) {
		t.Errorf("saved %s", got)
	}
	if _, err := dashboardUndo(t, home, "dashboard_save", change); err != nil {
		t.Fatal(err)
	}
	if got := home.configs["airlock-energy"]; !sameValue(got, storedEnergy) {
		t.Errorf("the undo saved %s, want %s", got, storedEnergy)
	}
}

// An absent configuration is given back as an empty one, never by
// lovelace/config/delete, which would bring the generated dashboard of
// every entity (ADR 0017, decision 11).
func TestDashboardSaveOverNoConfigIsUndoneByAnEmptyOne(t *testing.T) {
	t.Parallel()
	home := newLovelaceHome()
	delete(home.configs, "airlock-energy")
	change, err := dashboardWrite(t, home, "dashboard_save", `{"url_path":"airlock-energy","config":`+clientHeading+`}`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(string(change.Before), `"config":null}`) {
		t.Errorf("state before %s", change.Before)
	}
	if _, err := dashboardUndo(t, home, "dashboard_save", change); err != nil {
		t.Fatal(err)
	}
	if got := home.configs["airlock-energy"]; got != `{"views":[]}` {
		t.Errorf("the undo saved %s", got)
	}
}

// Core's save has no check of its own: the configuration is read again
// before it is written, and a change since the plan writes nothing
// (ADR 0017, decision 10).
func TestDashboardSaveWritesNothingOverAConfigChangedSinceThePlan(t *testing.T) {
	t.Parallel()
	home := newLovelaceHome()
	tool := dashboardTool(t, "dashboard_save")
	change, err := tool.Plan(context.Background(), home, json.RawMessage(`{"url_path":"airlock-energy","config":`+clientHeading+`}`))
	if err != nil {
		t.Fatal(err)
	}
	home.configs["airlock-energy"] = `{"views":[]}`
	_, _, err = change.Apply(context.Background(), home)
	var notWritten *catalog.NotWritten
	if !errors.As(err, &notWritten) {
		t.Fatalf("apply over a changed config: %v", err)
	}
	if got := home.sentOf("lovelace/config/save"); len(got) != 0 {
		t.Errorf("saved %v", got)
	}
}

func TestDashboardDeletionIsUndoneByCreatingItAgainWithItsConfig(t *testing.T) {
	t.Parallel()
	home := newLovelaceHome()
	change, err := dashboardWrite(t, home, "dashboard_delete", `{"url_path":"airlock-energy"}`)
	if err != nil {
		t.Fatal(err)
	}
	if got := home.sentOf("lovelace/dashboards/delete"); len(got) != 1 || got[0] != `{"dashboard_id":"airlock_energy"}` {
		t.Errorf("deleted %v", got)
	}
	if _, err := dashboardUndo(t, home, "dashboard_delete", change); err != nil {
		t.Fatal(err)
	}
	if got := home.sentOf("lovelace/dashboards/create"); len(got) != 1 ||
		got[0] != `{"icon":"mdi:flash","require_admin":false,"show_in_sidebar":true,"title":"Energy","url_path":"airlock-energy"}` {
		t.Errorf("the undo created %v", got)
	}
	if got := home.configs["airlock-energy"]; !sameValue(got, storedEnergy) {
		t.Errorf("the undo saved %s", got)
	}
}

func TestDashboardDeletionIsNotUndoneOverANewDashboard(t *testing.T) {
	t.Parallel()
	home := newLovelaceHome()
	change, err := dashboardWrite(t, home, "dashboard_delete", `{"url_path":"airlock-energy"}`)
	if err != nil {
		t.Fatal(err)
	}
	home.dashboards = append(home.dashboards, map[string]any{
		"id": "airlock_energy", "url_path": "airlock-energy",
		"mode": "storage", "title": "Other", "show_in_sidebar": true, "require_admin": false,
	})
	undo, err := dashboardTool(t, "dashboard_delete").Revert(context.Background(), home, catalog.Recorded{
		Object: change.Object, Key: change.Key, Before: change.Before,
	})
	// The present dashboard is the plan's state before, which differs from
	// the absent one the deletion left: changed since, and nothing to apply.
	if err != nil || !strings.Contains(string(undo.Before), `"Other"`) || undo.Apply != nil {
		t.Errorf("undo over a new dashboard: %+v, %v", undo, err)
	}
	if got := home.sentOf("lovelace/dashboards/create"); len(got) != 0 {
		t.Errorf("created %v", got)
	}
}

// sameValue says whether two JSON texts hold the same value.
func sameValue(a, b string) bool {
	var x, y any
	if json.Unmarshal([]byte(a), &x) != nil || json.Unmarshal([]byte(b), &y) != nil {
		return false
	}
	ex, _ := json.Marshal(x)
	ey, _ := json.Marshal(y)
	return bytes.Equal(ex, ey)
}

func (*lovelaceHome) Text(context.Context, string, string, catalog.Query) (catalog.Text, error) {
	return catalog.Text{}, errors.New("no text read here")
}

// A config larger than anything the owner could be shown is refused before
// it is composed, and Home Assistant is asked nothing for it.
func TestDashboardToolsRefuseAConfigOverTheSizeBoundBeforeReadingIt(t *testing.T) {
	t.Parallel()
	large := `{"views":[{"type":"masonry","title":"` + strings.Repeat("x", content.MaxClientBytes) + `"}]}`
	for tool, args := range map[string]string{
		"dashboard_create": `{"url_path":"airlock-new","title":"X","config":` + large + `}`,
		"dashboard_save":   `{"url_path":"airlock-energy","config":` + large + `}`,
	} {
		home := newLovelaceHome()
		_, err := dashboardTool(t, tool).Plan(context.Background(), home, json.RawMessage(args))
		if err == nil || !strings.Contains(err.Error(), "larger than") {
			t.Errorf("%s: %.200v", tool, err)
		}
	}
}

// A config the check refuses at no place is named as config itself, and a
// refusal at a place below it under config: the client reads where.
func TestDashboardSaveNamesWhereItsConfigIsRefused(t *testing.T) {
	t.Parallel()
	for config, want := range map[string]string{
		`[1]`: "config: ",
		`{"views":[{"type":"masonry","cards":[{"type":"custom:x"}]}]}`: "config.views[0].cards[0].type: ",
	} {
		home := newLovelaceHome()
		_, err := dashboardTool(t, "dashboard_save").Plan(context.Background(), home,
			json.RawMessage(`{"url_path":"airlock-energy","config":`+config+`}`))
		if err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("save of %s: %v, want it to start %q", config, err, want)
		}
	}
}

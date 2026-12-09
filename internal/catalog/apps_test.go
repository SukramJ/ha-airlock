// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/hacore"
)

// hassioHome answers each command with its canned answer or error, and
// records what was sent.
type hassioHome struct {
	answers  map[string]string
	refused  map[string]string
	commands []string
	params   []string
}

func (h *hassioHome) Call(_ context.Context, command string, params, out any) error {
	h.commands = append(h.commands, command)
	raw, err := json.Marshal(params)
	if err != nil {
		return err
	}
	h.params = append(h.params, string(raw))
	if code, ok := h.refused[command]; ok {
		return &hacore.CommandError{Code: code, Message: "refused for " + appCanary}
	}
	answer, ok := h.answers[command]
	if !ok {
		return errors.New("unexpected command " + command)
	}
	return json.Unmarshal([]byte(answer), out)
}

// Do refuses: no read of the Apps uses Core's REST API.
func (*hassioHome) Do(context.Context, string, string, string, any, any) error {
	return errors.New("no REST request is expected")
}

const appCanary = "canary-4b1c0d"

// The devices of an App, of Core, of the host and of another integration,
// as the device registry lists them (components/hassio/coordinator.py:
// 1114-1132, entity.py:145, :174 @7cabde12812), the App's with the canary
// in fields app_list leaves out and in fields Core does not send.
const hassioDevices = `[
  {"id": "dev-samba", "identifiers": [["hassio", "core_samba"]], "model": "Home Assistant App", "name": "Samba share",
   "name_by_user": null, "sw_version": "12.3.0", "manufacturer": "Official apps", "configuration_url": "homeassistant://app/core_samba",
   "options": {"password": "` + appCanary + `"}, "serial_number": "` + appCanary + `", "connections": [["mac", "` + appCanary + `"]]},
  {"id": "dev-ssh", "identifiers": [["hassio", "a0d7b954_ssh"]], "model": "Home Assistant App", "name": "Advanced SSH",
   "name_by_user": "Terminal", "sw_version": "21.0.0", "manufacturer": "Home Assistant Community Apps"},
  {"id": "dev-core", "identifiers": [["hassio", "core"]], "model": "Home Assistant Core", "name": "Home Assistant Core"},
  {"id": "dev-host", "identifiers": [["hassio", "host"]], "model": "Home Assistant Host", "name": "Home Assistant Host"},
  {"id": "dev-hue", "identifiers": [["hue", "bridge"]], "model": "Home Assistant App", "name": "Not an App"},
  {"id": "dev-num", "identifiers": [["hassio", 7]], "model": "Home Assistant App", "name": "A number"}
]`

// hassioEntries are the entity registry's entries of those devices: an
// update entity per App and for Core, the Samba App's running sensor
// enabled, the SSH App's disabled, and an update entity of another
// platform.
const hassioEntries = `[
  {"entity_id": "update.samba_share_update", "device_id": "dev-samba", "platform": "hassio", "disabled_by": null, "unique_id": "core_samba_version_latest"},
  {"entity_id": "binary_sensor.samba_share_running", "device_id": "dev-samba", "platform": "hassio", "disabled_by": null, "unique_id": "core_samba_state"},
  {"entity_id": "switch.samba_share", "device_id": "dev-samba", "platform": "hassio", "disabled_by": null, "unique_id": "core_samba_state"},
  {"entity_id": "update.ssh_update", "device_id": "dev-ssh", "platform": "hassio", "disabled_by": null, "unique_id": "a0d7b954_ssh_version_latest"},
  {"entity_id": "binary_sensor.ssh_running", "device_id": "dev-ssh", "platform": "hassio", "disabled_by": "integration", "unique_id": "a0d7b954_ssh_state"},
  {"entity_id": "update.home_assistant_core_update", "device_id": "dev-core", "platform": "hassio", "disabled_by": null},
  {"entity_id": "update.hue_firmware", "device_id": "dev-hue", "platform": "hue", "disabled_by": null}
]`

const hassioStates = `[
  {"entity_id": "binary_sensor.samba_share_running", "state": "on", "attributes": {}},
  {"entity_id": "update.samba_share_update", "state": "on", "attributes": {"title": "Samba share", "installed_version": "12.3.0",
   "latest_version": "12.4.0", "in_progress": false, "release_summary": "` + appCanary + `", "release_url": "https://` + appCanary + `"}},
  {"entity_id": "update.ssh_update", "state": "unavailable", "attributes": {"title": "Advanced SSH", "installed_version": "21.0.0",
   "latest_version": null, "in_progress": 7}},
  {"entity_id": "update.home_assistant_core_update", "state": "off", "attributes": {"title": "Home Assistant Core",
   "installed_version": "2026.12.0", "latest_version": "2026.12.0", "in_progress": true}},
  {"entity_id": "update.hue_firmware", "state": "on", "attributes": {"installed_version": "1", "latest_version": "2"}}
]`

func newHassioHome() *hassioHome {
	return &hassioHome{answers: map[string]string{
		"config/device_registry/list": hassioDevices, "config/entity_registry/list": hassioEntries, "get_states": hassioStates,
	}}
}

// G12: app_list passes on the fields it names and nothing else: not an
// App's options, nor any field of the device the tool does not name.
func TestAppListCarriesNoOptions(t *testing.T) {
	t.Parallel()
	home := newHassioHome()
	raw, err := catalogTool(t, "app_list").Handler(context.Background(), declared(t, "app_list", home, false), json.RawMessage(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), appCanary) {
		t.Fatalf("the result carries what it leaves out: %s", raw)
	}
	var out struct {
		Apps []map[string]json.RawMessage `json:"apps"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	want := []string{"name", "repository", "running", "slug", "update_entity", "version"}
	for _, item := range out.Apps {
		var keys []string
		for k := range item {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		if !slices.Equal(keys, want) {
			t.Errorf("an App carries %v, want exactly %v", keys, want)
		}
	}
	wantOut := `{"apps":[` +
		`{"slug":"a0d7b954_ssh","name":"Terminal","version":"21.0.0","repository":"Home Assistant Community Apps","update_entity":"update.ssh_update","running":null},` +
		`{"slug":"core_samba","name":"Samba share","version":"12.3.0","repository":"Official apps","update_entity":"update.samba_share_update","running":true}]}`
	if string(raw) != wantOut {
		t.Errorf("app_list returned\n%s\nwant\n%s", raw, wantOut)
	}
	if !slices.Equal(home.commands, []string{"config/device_registry/list", "config/entity_registry/list", "get_states"}) {
		t.Errorf("sent %v", home.commands)
	}
}

// The states are read only where an App's running sensor is enabled: it
// is disabled by default (components/hassio/binary_sensor.py:37-47
// @7cabde12812).
func TestAppListReadsNoStatesWithoutARunningSensor(t *testing.T) {
	t.Parallel()
	home := newHassioHome()
	home.answers["config/entity_registry/list"] = strings.Replace(hassioEntries,
		`"binary_sensor.samba_share_running", "device_id": "dev-samba", "platform": "hassio", "disabled_by": null`,
		`"binary_sensor.samba_share_running", "device_id": "dev-samba", "platform": "hassio", "disabled_by": "integration"`, 1)
	raw, err := catalogTool(t, "app_list").Handler(context.Background(), declared(t, "app_list", home, false), json.RawMessage(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(home.commands, "get_states") || strings.Contains(string(raw), `"running":true`) {
		t.Errorf("read %v and returned %s", home.commands, raw)
	}
	if _, err := catalogTool(t, "app_list").Handler(context.Background(), declared(t, "app_list", home, false), json.RawMessage(`{"slug":"core_samba"}`)); err == nil {
		t.Error("app_list took an argument")
	}
}

// update_list holds the Supervisor's update entities, of Apps and of Core,
// and no other integration's; an unknown state is not an update.
func TestUpdateListHoldsTheSupervisorsUpdatesOnly(t *testing.T) {
	t.Parallel()
	home := newHassioHome()
	raw, err := catalogTool(t, "update_list").Handler(context.Background(), declared(t, "update_list", home, false), json.RawMessage(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"updates":[` +
		`{"entity_id":"update.home_assistant_core_update","of":"core","title":"Home Assistant Core","installed_version":"2026.12.0","latest_version":"2026.12.0","update_available":false,"in_progress":true},` +
		`{"entity_id":"update.samba_share_update","of":"app","app":"core_samba","title":"Samba share","installed_version":"12.3.0","latest_version":"12.4.0","update_available":true,"in_progress":false},` +
		`{"entity_id":"update.ssh_update","of":"app","app":"a0d7b954_ssh","title":"Advanced SSH","installed_version":"21.0.0","latest_version":null,"update_available":null,"in_progress":false}]}`
	if string(raw) != want {
		t.Errorf("update_list returned\n%s\nwant\n%s", raw, want)
	}
}

// update_release_notes sends the one entity and passes on the notes and
// the messages; an entity Core does not hold is missing, a refusal is its
// code only.
func TestUpdateReleaseNotesNamesTheEntityAndPassesOnlyTheCode(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, answer, refused, want string
	}{
		{
			"notes", `{"release_notes": "## 12.4.0\n- fixes", "messages": [{"severity": "warning", "message": "Read first"}]}`, "",
			`{"updates":[{"entity_id":"update.samba_share_update","release_notes":"## 12.4.0\n- fixes","messages":[{"severity":"warning","message":"Read first"}]}],"missing":[]}`,
		},
		{"none", `{"release_notes": null, "messages": []}`, "", `{"updates":[{"entity_id":"update.samba_share_update","release_notes":null,"messages":[]}],"missing":[]}`},
		{"not held", "", "not_found", `{"updates":[],"missing":["update.samba_share_update"]}`},
		{
			"not supported", "", "not_supported",
			`{"updates":[{"entity_id":"update.samba_share_update","release_notes":null,"messages":[],"error":"not_supported"}],"missing":[]}`,
		},
	}
	for _, tc := range cases {
		home := &hassioHome{answers: map[string]string{"update/release_notes": tc.answer}, refused: map[string]string{}}
		if tc.refused != "" {
			home.refused["update/release_notes"] = tc.refused
		}
		raw, err := catalogTool(t, "update_release_notes").Handler(context.Background(), declared(t, "update_release_notes", home, false),
			json.RawMessage(`{"entity_id":"update.samba_share_update"}`))
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if string(raw) != tc.want {
			t.Errorf("%s: returned\n%s\nwant\n%s", tc.name, raw, tc.want)
		}
		if len(home.params) != 1 || home.params[0] != `{"entity_id":"update.samba_share_update"}` {
			t.Errorf("%s: sent %v", tc.name, home.params)
		}
	}
	for _, args := range []string{`{"entity_id":"switch.samba_share"}`, `{}`, `{"entity_id":"update.a","language":"de"}`} {
		home := &hassioHome{}
		if _, err := catalogTool(t, "update_release_notes").Handler(context.Background(), home, json.RawMessage(args)); err == nil || len(home.commands) != 0 {
			t.Errorf("%s: taken (%v), sent %v", args, err, home.commands)
		}
	}
}

func catalogTool(t *testing.T, name string) catalog.Tool {
	t.Helper()
	tool, ok := catalog.Lookup(name)
	if !ok {
		t.Fatalf("no tool %s", name)
	}
	return tool
}

func (*hassioHome) Text(context.Context, string, string, catalog.Query) (catalog.Text, error) {
	return catalog.Text{}, errors.New("no text read here")
}

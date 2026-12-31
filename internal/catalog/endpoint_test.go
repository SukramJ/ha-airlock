// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
)

// Every tool declares what it sends in a shape the gate can enforce: no
// endpoint that admits nothing, no command that calls any service, no
// path that could be read as another.
func TestEveryDeclaredEndpointIsOneTheGateCanEnforce(t *testing.T) {
	t.Parallel()
	for _, tool := range catalog.All() {
		for _, e := range tool.Endpoints {
			if !e.ValidFor(tool.Tier) {
				t.Errorf("tool %s declares %s, which is not a valid endpoint", tool.Name, e)
			}
		}
	}
}

func TestEndpointValidity(t *testing.T) {
	t.Parallel()
	cases := []struct {
		e    catalog.Endpoint
		want bool
	}{
		{catalog.Command("config/area_registry/list"), true},
		{catalog.Command(""), false},
		{catalog.Command("call_service"), false},
		{catalog.Service("light", "turn_on"), true},
		{catalog.Service("light", ""), false},
		{catalog.Service("light.x", "turn_on"), false},
		{catalog.REST("GET", "/api/config/scene/config/{key}"), true},
		{catalog.REST("get", "/api/config/scene/config/{key}"), false},
		{catalog.REST("GET", "api/config"), false},
		{catalog.REST("GET", "/api//config"), false},
		{catalog.REST("GET", "/api/../config"), false},
		{catalog.REST("GET", "/api/config?x=1"), false},
		{catalog.REST("GET", "/api/config#x"), false},
		// A service called over REST would pass beside the check of its
		// target (ADR 0009).
		{catalog.REST("POST", "/api/services/light/turn_on"), false},
		{catalog.REST("POST", "/api/services/{key}"), false},
		{catalog.REST("GET", "/api/services"), false},
		{catalog.REST("GET", "/api/%2e%2e/config"), false},
		{catalog.REST("GET", "/api/{key}/{key}"), false},
		{catalog.REST("GET", "/api/x{key}"), false},
		{catalog.Endpoint{}, false},
		// The Never list, on declarations: user and token management, and
		// the services no rule opens.
		{catalog.Command("auth/current_user"), false},
		{catalog.Command("config/auth/list"), false},
		{catalog.Command("config/auth_provider/homeassistant/create"), false},
		{catalog.Command("config/area_registry/list"), true},
		{catalog.Service("shell_command", "wipe"), false},
		{catalog.Service("homeassistant", "restart"), false},
		{catalog.Service("homeassistant", "reload_all"), false},
		{catalog.Service("hassio", "addon_start"), false},
		{catalog.Service("homeassistant", "turn_on"), true},
	}
	for _, c := range cases {
		if got := c.e.Valid(); got != c.want {
			t.Errorf("%s: valid = %t, want %t", c.e, got, c.want)
		}
	}
}

func TestEndpointAdmitsExactlyWhatItDeclares(t *testing.T) {
	t.Parallel()
	list := catalog.Command("config/area_registry/list")
	if !list.AdmitsCommand("config/area_registry/list", "", "") || list.AdmitsCommand("config/area_registry/update", "", "") {
		t.Error("a command endpoint admits another command, or not its own")
	}
	if catalog.Command("call_service").AdmitsCommand("call_service", "homeassistant", "restart") {
		t.Error("a command endpoint admits any service")
	}
	on := catalog.Service("light", "turn_on")
	if !on.AdmitsCommand("call_service", "light", "turn_on") {
		t.Error("a service endpoint does not admit its service")
	}
	for _, s := range [][2]string{{"light", "turn_off"}, {"lock", "turn_on"}, {"", ""}} {
		if on.AdmitsCommand("call_service", s[0], s[1]) {
			t.Errorf("light.turn_on admits %s.%s", s[0], s[1])
		}
	}
	if on.AdmitsCommand("light/turn_on", "", "") {
		t.Error("a service endpoint admits a command")
	}

	scene := catalog.REST("GET", "/api/config/scene/config/{key}")
	if !scene.AdmitsREST("GET", "/api/config/scene/config/{key}", "1700000000") {
		t.Error("a REST endpoint does not admit its own path with a key")
	}
	refused := []struct{ method, path, key string }{
		{"POST", "/api/config/scene/config/{key}", "1"},
		{"GET", "/api/config/script/config/{key}", "1"},
		{"GET", "/api/config/scene/config/1", ""},
		{"GET", "/api/config/scene/config/{key}", ""},
		{"GET", "/api/config/scene/config/{key}", "."},
		{"GET", "/api/config/scene/config/{key}", ".."},
	}
	for _, r := range refused {
		if scene.AdmitsREST(r.method, r.path, r.key) {
			t.Errorf("%s admits %s %s with key %q", scene, r.method, r.path, r.key)
		}
	}
	if catalog.REST("GET", "/api/config").AdmitsREST("GET", "/api/config", "x") {
		t.Error("a path without a key segment takes a key")
	}
}

func TestEndpointsReadAsTheToolListShowsThem(t *testing.T) {
	t.Parallel()
	for e, want := range map[catalog.Endpoint]string{
		catalog.Command("system_log/list"):                      "websocket: system_log/list",
		catalog.Service("light", "turn_on"):                     "websocket: call_service (light.turn_on)",
		catalog.REST("POST", "/api/config/scene/config/{key}"):  "rest: POST /api/config/scene/config/{key}",
		catalog.Command("config/area_registry/list").UndoOnly(): "websocket: config/area_registry/list (undo only)",
		catalog.Command("x/update").Noted("labels").UndoOnly():  "websocket: x/update (labels, undo only)",
	} {
		if got := e.String(); got != want {
			t.Errorf("%q, want %q", got, want)
		}
	}
}

// TestNoEndpointDeclaresADashboardResourceCommand pins that no tool can
// declare a command of a dashboard's resources, the list included: a
// resource is code every viewer's browser runs (ADR 0017, decision 7).
func TestNoEndpointDeclaresADashboardResourceCommand(t *testing.T) {
	for _, command := range []string{"lovelace/resources", "lovelace/resources/create", "lovelace/resources/update", "lovelace/resources/delete"} {
		if catalog.Command(command).Valid() {
			t.Errorf("%s is valid", command)
		}
	}
	for _, command := range []string{"lovelace/config", "lovelace/config/save", "lovelace/dashboards/list"} {
		if !catalog.Command(command).Valid() {
			t.Errorf("control: %s is not valid", command)
		}
	}
}

// G1: no tool can declare the Supervisor's pass-through or a backup
// command that reads the encryption key, deletes, restores or takes a
// client's password, whatever its tier (ADR 0018, decision 2). The
// argumentless backup and the backup list stay declarable.
func TestNoToolDeclaresASupervisorPassThroughOrABackupSecret(t *testing.T) {
	t.Parallel()
	for _, command := range []string{
		"supervisor/api", "supervisor/event", "supervisor/subscribe",
		"backup/config/info", "backup/config/update", "backup/delete", "backup/restore",
		"backup/can_decrypt_on_download", "backup/generate",
	} {
		for _, tier := range catalog.Tiers() {
			if catalog.Command(command).ValidFor(tier) {
				t.Errorf("%s is declarable by a tool of %s", command, tier)
			}
		}
	}
	for _, rest := range []catalog.Endpoint{
		catalog.REST("POST", "/api/hassio/backups/{key}/restore/full"), catalog.REST("GET", "/api/hassio/addons"),
		catalog.REST("GET", "/api/backup/download/{key}"),
	} {
		for _, tier := range catalog.Tiers() {
			if rest.ValidFor(tier) {
				t.Errorf("%s is declarable by a tool of %s", rest, tier)
			}
		}
	}
	for _, command := range []string{"backup/generate_with_automatic_settings", "backup/info"} {
		if !catalog.Command(command).Valid() {
			t.Errorf("control: %s is not declarable", command)
		}
	}
}

// G2: restarting Core is declarable by a tool of R3 and by no other tier;
// stopping Core and every other service of the Never floor by none
// (ADR 0018, decision 6).
func TestOnlyAnR3ToolDeclaresRestartAndNoneDeclaresStop(t *testing.T) {
	t.Parallel()
	restart := catalog.Service("homeassistant", "restart")
	for _, tier := range catalog.Tiers() {
		if got := restart.ValidFor(tier); got != (tier == catalog.R3) {
			t.Errorf("homeassistant.restart for a tool of %s: %t", tier, got)
		}
	}
	if restart.Valid() {
		t.Error("homeassistant.restart is valid without a tier")
	}
	for _, e := range []catalog.Endpoint{
		catalog.Service("homeassistant", "stop"), catalog.Service("homeassistant", "reload_all"),
		catalog.Service("HomeAssistant", "Restart"), catalog.Service("hassio", "addon_stop"),
		catalog.Service("backup", "create"), catalog.Service("shell_command", "x"),
	} {
		for _, tier := range catalog.Tiers() {
			if e.ValidFor(tier) {
				t.Errorf("%s is declarable by a tool of %s", e, tier)
			}
		}
	}
}

// G1 of ADR 0019: no tool, whatever its tier, declares writing to an
// App's stdin, which is code execution, or an update by slug through
// hassio/update/, which passes beside the gate's stop of the own App and
// writes the backup options (decision 3). Nor does the catalogue.
func TestNoToolDeclaresStdinOrASlugTypedUpdate(t *testing.T) {
	t.Parallel()
	never := []catalog.Endpoint{
		catalog.Service("hassio", "app_stdin"), catalog.Service("hassio", "addon_stdin"),
		catalog.Command("hassio/update/addon"), catalog.Command("hassio/update/core"),
		catalog.Command("hassio/update/config/info"), catalog.Command("hassio/update/config/update"),
	}
	for _, e := range never {
		for _, tier := range catalog.Tiers() {
			if e.ValidFor(tier) {
				t.Errorf("%s is declarable by a tool of %s", e, tier)
			}
		}
	}
	for _, tool := range catalog.All() {
		for _, e := range tool.Endpoints {
			if slices.ContainsFunc(never, func(n catalog.Endpoint) bool { return n.String() == e.String() }) {
				t.Errorf("%s declares %s", tool.Name, e)
			}
		}
	}
	if !catalog.Command("hassio/addon_info").Valid() {
		t.Error("control: a hassio command outside hassio/update/ is not declarable")
	}
}

// G2 of ADR 0019: starting, stopping and restarting an App and installing
// an update are declarable by a tool of R3 and by no other tier, however
// the name is written; the legacy addon_* services and update.skip by
// none (decisions 3 and 4).
func TestOnlyAnR3ToolDeclaresAnAppServiceOrInstall(t *testing.T) {
	t.Parallel()
	for _, e := range []catalog.Endpoint{
		catalog.Service("hassio", "app_start"), catalog.Service("hassio", "app_stop"),
		catalog.Service("hassio", "app_restart"), catalog.Service("update", "install"),
	} {
		for _, tier := range catalog.Tiers() {
			if got := e.ValidFor(tier); got != (tier == catalog.R3) {
				t.Errorf("%s for a tool of %s: %t", e, tier, got)
			}
		}
		if e.Valid() {
			t.Errorf("%s is valid without a tier", e)
		}
	}
	// Every service of the table, in any case, not only the four named.
	for _, s := range catalog.SystemServices() {
		domain, service, _ := strings.Cut(s, ".")
		for _, e := range []catalog.Endpoint{catalog.Service(domain, service), catalog.Service(strings.ToUpper(domain), strings.ToUpper(service))} {
			for _, tier := range catalog.Tiers() {
				if tier != catalog.R3 && e.ValidFor(tier) {
					t.Errorf("%s is declarable by a tool of %s", e, tier)
				}
			}
		}
	}
	for _, e := range []catalog.Endpoint{
		catalog.Service("Update", "Install"), catalog.Service("hassio", "App_Start"),
		catalog.Service("hassio", "addon_start"), catalog.Service("hassio", "addon_stop"),
		catalog.Service("hassio", "host_reboot"), catalog.Service("hassio", "backup_full"),
		catalog.Service("update", "skip"), catalog.Service("update", "clear_skipped"),
	} {
		for _, tier := range catalog.Tiers() {
			if e.ValidFor(tier) {
				t.Errorf("%s is declarable by a tool of %s", e, tier)
			}
		}
	}
}

// The log paths of Core's Supervisor view are the one opening of the floor
// below /api/hassio/, and only as a text read; a query is declarable on a
// text read only, one key of lower-case letters with a bound of at least
// 1 (ADR 0022, decisions 7, 8 and 11).
func TestOnlyTheLogPathsOfTheSupervisorViewAreDeclarableAndOnlyAsText(t *testing.T) {
	t.Parallel()
	for _, e := range []catalog.Endpoint{
		catalog.TextREST("/api/hassio/core/logs"),
		catalog.TextREST("/api/hassio/supervisor/logs").WithQuery("lines", 500),
		catalog.TextREST("/api/hassio/host/logs").WithQuery("lines", 1),
		catalog.TextREST("/api/hassio/addons/{key}/logs").WithQuery("lines", 500),
	} {
		if !e.ValidFor(catalog.R0) || e.ValidFor(catalog.R4) {
			t.Errorf("%s: valid for R0 %t, for R4 %t", e, e.ValidFor(catalog.R0), e.ValidFor(catalog.R4))
		}
	}
	for _, e := range []catalog.Endpoint{
		catalog.REST("GET", "/api/hassio/host/logs"),
		catalog.REST("GET", "/api/hassio/addons/{key}/logs"),
		catalog.TextREST("/api/hassio/host/logs/follow"),
		catalog.TextREST("/api/hassio/host/logs/boots/{key}"),
		catalog.TextREST("/api/hassio/dns/logs"),
		catalog.TextREST("/api/hassio/addons/{key}/info"),
		catalog.TextREST("/api/hassio/backups/{key}/restore/full"),
		catalog.TextREST("/api/hassio/host/logs?lines=5"),
		catalog.TextREST("/api/error_log"),
		catalog.REST("GET", "/api/config").WithQuery("lines", 5),
		catalog.REST("GET", "/api/config").WithQuery("", 5),
		catalog.Command("system_log/list").WithQuery("lines", 5),
		catalog.TextREST("/api/hassio/host/logs").WithQuery("lines", 0),
		catalog.TextREST("/api/hassio/host/logs").WithQuery("Lines", 5),
		catalog.TextREST("/api/hassio/host/logs").WithQuery("lines&follow", 5),
		catalog.TextREST("/api/hassio/host/logs").WithQuery("", 5),
	} {
		for _, tier := range catalog.Tiers() {
			if e.ValidFor(tier) {
				t.Errorf("%s is declarable by a tool of %s", e, tier)
			}
		}
	}
}

func TestATextEndpointAdmitsItsQueryAndOnlyTheTextRead(t *testing.T) {
	t.Parallel()
	logs := catalog.TextREST("/api/hassio/addons/{key}/logs").WithQuery("lines", 500)
	if !logs.AdmitsText("/api/hassio/addons/{key}/logs", "core_ssh", catalog.Query{Key: "lines", Value: 500}) {
		t.Error("a text endpoint does not admit its own path, key and query")
	}
	if logs.AdmitsREST("GET", "/api/hassio/addons/{key}/logs", "core_ssh") {
		t.Error("a text endpoint admits the JSON read")
	}
	if !logs.AppKey() || catalog.TextREST("/api/hassio/host/logs").AppKey() {
		t.Error("the App log's key is not an App's, or another log's is")
	}
	for _, r := range []struct {
		key   string
		query catalog.Query
	}{
		{"core_ssh", catalog.Query{}},
		{"core_ssh", catalog.Query{Key: "lines", Value: 501}},
		{"core_ssh", catalog.Query{Key: "lines", Value: 0}},
		{"core_ssh", catalog.Query{Key: "boot", Value: 1}},
		{"", catalog.Query{Key: "lines", Value: 5}},
		{"..", catalog.Query{Key: "lines", Value: 5}},
	} {
		if logs.AdmitsText("/api/hassio/addons/{key}/logs", r.key, r.query) {
			t.Errorf("%s admits key %q with %+v", logs, r.key, r.query)
		}
	}
	if catalog.REST("GET", "/api/config").AdmitsText("/api/config", "", catalog.Query{}) {
		t.Error("a JSON endpoint admits a text read")
	}
	if got, want := logs.String(), "rest: GET /api/hassio/addons/{key}/logs?lines=1..500 (text, at most 256 KiB)"; got != want {
		t.Errorf("%q, want %q", got, want)
	}
}

// No tool can declare a command of Core that does whatever the call holds:
// runs actions, fires an event, renders a template, evaluates a trigger or a
// condition, or has an agent act on a sentence. The control reads one thing.
func TestNoToolDeclaresACommandThatDoesWhatItIsGiven(t *testing.T) {
	t.Parallel()
	for _, command := range []string{
		"call_service", "execute_script", "fire_event", "render_template", "subscribe_trigger", "test_condition",
		"subscribe_condition", "conversation/process", "assist_pipeline/run",
	} {
		for _, tier := range catalog.Tiers() {
			if catalog.Command(command).ValidFor(tier) {
				t.Errorf("%s is declarable by a tool of %s", command, tier)
			}
		}
	}
	if !catalog.Command("get_states").Valid() {
		t.Error("control: get_states is not declarable")
	}
}

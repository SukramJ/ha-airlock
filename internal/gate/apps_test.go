// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate_test

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/phrase"
	"github.com/SukramJ/ha-airlock/internal/resolve"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// appProbe is a tool of R3 that starts the App its argument app names,
// sending Core the data that send makes of the slug.
func appProbe(send func(slug string) string) catalog.Tool {
	slugOf := func(args json.RawMessage) string {
		var a struct {
			App string `json:"app"`
		}
		_ = json.Unmarshal(args, &a)
		return a.App
	}
	return catalog.Tool{
		Name: "app_probe", Tier: catalog.R3, Class: rules.SystemApp,
		Subjects: catalog.Subjects{Source: catalog.SourceNamed, Of: rules.TargetApp, Named: func(args json.RawMessage) ([]string, error) {
			return []string{slugOf(args)}, nil
		}},
		Endpoints: []catalog.Endpoint{catalog.Service("hassio", "app_start")},
		Act: func(args json.RawMessage, _ catalog.Facts) (catalog.Action, error) {
			return catalog.Action{Sentence: phrase.Sentence{Form: phrase.Run, Object: "app probe"}, Entities: []string{slugOf(args)}}, nil
		},
		Handler: func(ctx context.Context, core catalog.Core, args json.RawMessage) (json.RawMessage, error) {
			err := core.Call(ctx, "call_service", json.RawMessage(send(slugOf(args))), nil)
			return json.RawMessage(`{}`), err
		},
	}
}

// startApp is the data an App service is sent with.
func startApp(slug string) string {
	return `{"domain":"hassio","service":"app_start","service_data":{"app":"` + slug + `"}}`
}

// appFixture is a fixture with the App probe whose device registry holds
// two Apps, the own and the broker, and the devices of Core, the
// Supervisor, the host and the OS, which carry a hassio identifier too.
func appFixture(t *testing.T, set []rules.Rule, send func(string) string) fixture {
	t.Helper()
	f := newFixture(t, set, appProbe(send))
	f.home.devices = []map[string]any{
		{"id": "app-device", "identifiers": [][]string{{"hassio", testSlug}}, "labels": []string{}, "model": "Home Assistant App"},
		{"id": "broker", "identifiers": [][]string{{"hassio", "core_mosquitto"}}, "labels": []string{}, "model": "Home Assistant App"},
		{"id": "core", "identifiers": [][]string{{"hassio", "core"}}, "labels": []string{}, "model": "Home Assistant Core"},
		{"id": "supervisor", "identifiers": [][]string{{"hassio", "supervisor"}}, "labels": []string{}, "model": "Home Assistant Supervisor"},
		{"id": "host", "identifiers": [][]string{{"hassio", "host"}}, "labels": []string{}, "model": "Home Assistant Host"},
		{"id": "os", "identifiers": [][]string{{"hassio", "OS"}}, "labels": []string{}, "model": "Home Assistant Operating System"},
	}
	return f
}

// G4 of ADR 0019: no rule opens ha-airlock's own App to an App action, by
// its slug or as "self", in any case; nothing waits and nothing reaches
// Home Assistant (decision 6). Another App waits for its approval, and
// what is no App, Core's or the Supervisor's device among them, is not
// placed as one.
func TestTheOwnAppAndSelfAreRefusedWhateverTheRules(t *testing.T) {
	t.Parallel()
	f := appFixture(t, with(nil, rules.Ask, rules.SystemApp), startApp)
	for slug, want := range map[string]string{
		testSlug: "own_app", strings.ToUpper(testSlug): "own_app", "self": "own_app", "Self": "own_app",
		"core": "unresolved", "supervisor": "unresolved", "host": "unresolved", "OS": "unresolved", "nowhere": "unresolved",
	} {
		out := f.call(t, localClient, "app_probe", `{"app":"`+slug+`"}`)
		if out.Allowed || out.Waiting || len(f.approvals.Pending()) != 0 {
			t.Errorf("%s: %+v", slug, out)
		}
		if r := lastRecord(t, &f); r["decision"] != want {
			t.Errorf("%s: record = %v, want %s", slug, r, want)
		}
	}
	if out := f.call(t, localClient, "app_probe", `{"app":"core_mosquitto"}`); !out.Waiting {
		t.Fatalf("control: another App does not wait: %+v", out)
	}
	f.decide(t, true)
	if out := f.call(t, localClient, "app_probe", `{"app":"core_mosquitto"}`); !out.Allowed {
		t.Fatalf("control: the approved App call did not run: %+v", out)
	}
	if called := f.home.called(); len(called) != 1 || !strings.Contains(called[0], `"app":"core_mosquitto"`) {
		t.Fatalf("Home Assistant was sent %v", called)
	}
	// A rule that denies is told first, as for every subject.
	f = appFixture(t, with(nil, rules.Deny, rules.SystemApp), startApp)
	f.call(t, localClient, "app_probe", `{"app":"self"}`)
	if r := lastRecord(t, &f); r["decision"] != "deny" {
		t.Fatalf("record = %v", r)
	}
}

// G5 of ADR 0019: where the App's own slug is not known, no App call
// runs or waits, and nothing reaches Home Assistant; deciding an App
// without the slug stops before the rules, whatever they say.
func TestAnAppCallWithTheSlugUnknownRunsNothing(t *testing.T) {
	t.Parallel()
	f := appFixture(t, with(nil, rules.Ask, rules.SystemApp), startApp)
	f.gate = gate.New(gate.Config{
		End:   endNone,
		Audit: openLog(t, &f), Core: f.home, Timeout: 5 * time.Second, Rules: f.rules, Approvals: f.approvals,
		Tools: []catalog.Tool{appProbe(startApp)},
	})
	if out := f.call(t, localClient, "app_probe", `{"app":"core_mosquitto"}`); out.Allowed || out.Waiting || len(f.home.called()) != 0 {
		t.Fatalf("an App call without the slug: %+v", out)
	}
	if r := lastRecord(t, &f); r["decision"] != "own_app_unknown" {
		t.Fatalf("record = %v", r)
	}

	reg, err := resolve.Read(context.Background(), f.home, "")
	if err != nil {
		t.Fatal(err)
	}
	v := gate.Decide(with(nil, rules.Ask, rules.SystemApp), rules.Caller{Client: "c", Profile: rules.ProfileLocal}, rules.SystemApp, rules.TargetApp, reg, []string{"core_mosquitto"},
		func(id string) (rules.Target, *rules.Target, error) {
			app, err := reg.App(id)
			return app, nil, err
		})
	if v.Decision != "own_app_unknown" {
		t.Fatalf("Decide without the slug: %+v", v)
	}
	reg, err = resolve.Read(context.Background(), f.home, testSlug)
	if err != nil {
		t.Fatal(err)
	}
	if v := gate.Decide(with(nil, rules.Ask, rules.SystemApp), rules.Caller{Client: "c", Profile: rules.ProfileLocal}, rules.SystemApp, rules.TargetApp, reg, []string{"core_mosquitto"},
		func(id string) (rules.Target, *rules.Target, error) {
			app, err := reg.App(id)
			return app, nil, err
		}); v.Effect != rules.Ask || v.Refusal != "" {
		t.Fatalf("control: Decide with the slug: %+v", v)
	}
}

// A tool whose code sends another App than the one decided, or the own,
// is refused at the connection, and nothing reaches Home Assistant
// (ADR 0019, decision 6, second line).
func TestAnAppToolThatSendsAnotherSlugIsRefused(t *testing.T) {
	t.Parallel()
	for name, send := range map[string]func(string) string{
		"another App": func(string) string { return startApp("core_samba") },
		"the own App": func(string) string { return startApp(testSlug) },
		"self":        func(string) string { return startApp("self") },
	} {
		f := appFixture(t, with(nil, rules.Ask, rules.SystemApp), send)
		out := approved(t, &f, "app_probe", `{"app":"core_mosquitto"}`)
		if out.Allowed || len(f.home.called()) != 0 {
			t.Errorf("%s: %+v, sent %v", name, out, f.home.called())
		}
		if r := lastRecord(t, &f); r["decision"] != "undeclared_endpoint" {
			t.Errorf("%s: record = %v", name, r)
		}
	}
}

// app_list holds no App the rules do not open, and never ha-airlock's
// own App, whatever they say (ADR 0019, decision 6): an App is opened by
// a rule over all only. Where the own slug is not known, no App is
// listed.
func TestAppListHoldsNeitherTheOwnAppNorOneNoRuleOpens(t *testing.T) {
	t.Parallel()
	f := appFixture(t, with(nil, rules.Allow, rules.Read), startApp)
	if ids, _ := f.callList(t, "app_list", `{}`, "apps", "slug"); !slices.Equal(ids, []string{"core_mosquitto"}) {
		t.Errorf("app_list under a rule over all = %v, want only the broker", ids)
	}

	entities := []rules.Rule{{
		ID: "kitchen", Enabled: true, Subject: rules.Selector{Entities: []string{"light.kitchen"}},
		Classes: []rules.Class{rules.Read}, Effect: rules.Allow,
	}}
	f = appFixture(t, entities, startApp)
	if ids, _ := f.callList(t, "app_list", `{}`, "apps", "slug"); len(ids) != 0 {
		t.Errorf("app_list under a rule over one entity = %v, want none", ids)
	}

	f = appFixture(t, with(nil, rules.Allow, rules.Read), startApp)
	f.gate = gate.New(gate.Config{End: endNone, Audit: openLog(t, &f), Core: f.home, Timeout: 5 * time.Second, Rules: f.rules, Approvals: f.approvals, Tools: catalog.All()})
	if out := f.call(t, localClient, "app_list", `{}`); out.Allowed && len(out.Output) != 0 {
		t.Errorf("app_list without the own slug returned %s", out.Output)
	}
	if r := lastRecord(t, &f); r["decision"] != "unresolved" {
		t.Errorf("record = %v", r)
	}
}

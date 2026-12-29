// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
)

// recordingCore records what passed the confinement.
type recordingCore struct {
	sent []string
	// text is the body a text read answers.
	text string
}

func (r *recordingCore) Call(_ context.Context, command string, _, _ any) error {
	r.sent = append(r.sent, command)
	return nil
}

func (r *recordingCore) Do(_ context.Context, method, path, _ string, _, _ any) error {
	r.sent = append(r.sent, method+" "+path)
	return nil
}

func TestConfinedCoreRefusesWhatTheToolDoesNotDeclare(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	tool := &catalog.Tool{Name: "t", Endpoints: []catalog.Endpoint{
		catalog.Command("a/list"), catalog.Service("light", "turn_on"), catalog.REST("GET", "/api/x/{key}"),
		catalog.Command("a/delete").UndoOnly(), catalog.Command("call_service"),
	}}
	core := &recordingCore{}
	c := confine(core, tool, forward, writes, "", "light.desk")
	passed := []error{
		c.Call(ctx, "a/list", nil, nil),
		c.Call(ctx, "call_service", map[string]any{"domain": "light", "service": "turn_on", "target": map[string]any{"entity_id": []string{"light.desk"}}}, nil),
		c.Do(ctx, "GET", "/api/x/{key}", "1", nil, nil),
	}
	for i, err := range passed {
		if err != nil {
			t.Errorf("declared request %d refused: %v", i, err)
		}
	}
	if c.violation() != nil {
		t.Fatalf("a violation after declared requests: %v", c.violation())
	}
	refused := []error{
		c.Call(ctx, "a/update", nil, nil),
		// Only for undo.
		c.Call(ctx, "a/delete", nil, nil),
		// Another service; and a declaration of call_service as a command
		// admits none.
		c.Call(ctx, "call_service", map[string]any{"domain": "lock", "service": "unlock"}, nil),
		// Core reads the key "domain" exactly; "Domain" is not it.
		c.Call(ctx, "call_service", map[string]any{"Domain": "light", "domain": "lock", "service": "turn_on"}, nil),
		c.Call(ctx, "call_service", map[string]any{"service": "turn_on"}, nil),
		c.Call(ctx, "call_service", []int{1}, nil),
		c.Do(ctx, "POST", "/api/x/{key}", "1", nil, nil),
		c.Do(ctx, "GET", "/api/x/1", "", nil, nil),
	}
	for i, err := range refused {
		if !errors.Is(err, ErrUndeclared) {
			t.Errorf("undeclared request %d: err = %v", i, err)
		}
	}
	if len(core.sent) != len(passed) {
		t.Errorf("Core received %v", core.sent)
	}
	if v := c.violation(); v == nil || v.Request != "websocket: a/update" {
		t.Errorf("first violation = %v", v)
	}

	undo := confine(core, tool, back, writes, "")
	if err := undo.Call(ctx, "a/delete", nil, nil); err != nil {
		t.Errorf("the way back may send what is declared for undo: %v", err)
	}
}

func TestConfinedCoreOfAToolThatDeclaresNothingRefusesEverything(t *testing.T) {
	t.Parallel()
	core := &recordingCore{}
	c := confine(core, &catalog.Tool{Name: "t"}, back, writes, "")
	if err := c.Call(context.Background(), "get_states", nil, nil); !errors.Is(err, ErrUndeclared) {
		t.Errorf("err = %v", err)
	}
	if err := c.Do(context.Background(), "GET", "/api/states", "", nil, nil); !errors.Is(err, ErrUndeclared) {
		t.Errorf("err = %v", err)
	}
	if len(core.sent) != 0 {
		t.Errorf("Core received %v", core.sent)
	}
}

// A plan is made before the approval: its connection passes reads only,
// declared or not otherwise. And a connection a tool keeps past its turn
// passes nothing.
func TestConfinedCoreOfAPlanReadsOnlyAndEndsWithItsTurn(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	tool := &catalog.Tool{Name: "t", Endpoints: []catalog.Endpoint{
		catalog.Command("a/list"), catalog.Command("a/update"), catalog.Service("light", "turn_on"),
		catalog.REST("GET", "/api/x/{key}"), catalog.REST("POST", "/api/x/{key}"),
	}}
	core := &recordingCore{}
	c := confine(core, tool, forward, reads, "")
	if err := c.Call(ctx, "a/list", nil, nil); err != nil {
		t.Errorf("a plan's read: %v", err)
	}
	if err := c.Do(ctx, "GET", "/api/x/{key}", "1", nil, nil); err != nil {
		t.Errorf("a plan's REST read: %v", err)
	}
	for i, err := range []error{
		c.Call(ctx, "a/update", nil, nil),
		c.Call(ctx, "call_service", map[string]any{"domain": "light", "service": "turn_on"}, nil),
		c.Do(ctx, "POST", "/api/x/{key}", "1", nil, nil),
	} {
		if !errors.Is(err, ErrUndeclared) {
			t.Errorf("a plan's write %d: err = %v", i, err)
		}
	}
	if len(core.sent) != 2 || !c.sentAny() {
		t.Errorf("Core received %v", core.sent)
	}

	later := confine(core, tool, forward, writes, "")
	later.end()
	if err := later.Call(ctx, "a/list", nil, nil); !errors.Is(err, ErrUndeclared) || later.sentAny() {
		t.Errorf("a request after the turn: err = %v", err)
	}
	if len(core.sent) != 2 {
		t.Errorf("Core received %v", core.sent)
	}
}

// A delete tool cannot write configuration forward, and a create tool
// cannot delete forward: each holds the other's request for its way back
// only (ADR 0008 delete plan §4).
func TestDeleteToolPostsAndCreateToolDeletesOnlyOnTheWayBack(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for kind, path := range map[string]string{
		"scene": "/api/config/scene/config/{key}", "script": "/api/config/script/config/{key}",
		"automation": "/api/config/automation/config/{key}",
	} {
		for tool, method := range map[string]string{kind + "_delete": "POST", kind + "_create": "DELETE"} {
			declared, ok := catalog.Lookup(tool)
			if !ok {
				t.Fatalf("no tool %s", tool)
			}
			if err := confine(&recordingCore{}, &declared, forward, writes, "").Do(ctx, method, path, "k", nil, nil); !errors.Is(err, ErrUndeclared) {
				t.Errorf("%s sent %s forward: %v", tool, method, err)
			}
			if err := confine(&recordingCore{}, &declared, back, writes, "").Do(ctx, method, path, "k", nil, nil); err != nil {
				t.Errorf("%s may not send %s on its way back: %v", tool, method, err)
			}
		}
		deletion, _ := catalog.Lookup(kind + "_delete")
		if err := confine(&recordingCore{}, &deletion, forward, writes, "").Do(ctx, "DELETE", path, "k", nil, nil); err != nil {
			t.Errorf("%s_delete may not delete forward: %v", kind, err)
		}
	}
}

// A service call passes only aimed at the entities the rules decided: by
// a target of entity_id alone, with service data that names no target of
// its own (ADR 0009). Each refused call below would act on something the
// rules did not decide, or on what Core reads in a way the check does not.
func TestConfinedServiceCallActsOnTheDecidedEntitiesOnly(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	tool := &catalog.Tool{Name: "t", Endpoints: []catalog.Endpoint{catalog.Service("input_number", "set_value")}}
	call := func(rest string) json.RawMessage {
		return json.RawMessage(`{"domain":"input_number","service":"set_value"` + rest + `}`)
	}
	desk := `,"target":{"entity_id":["input_number.desk"]}`
	passes := map[string]json.RawMessage{
		"the decided entity":             call(desk),
		"with service data":              call(desk + `,"service_data":{"value":21.5}`),
		"the decided entities, both":     call(`,"target":{"entity_id":["input_number.desk","input_number.hall"]}`),
		"service data before the target": json.RawMessage(`{"service_data":{"value":1},"domain":"input_number","service":"set_value"` + desk + `}`),
	}
	refused := map[string]json.RawMessage{
		"no target":                    call(``),
		"an empty target":              call(`,"target":{}`),
		"no entity":                    call(`,"target":{"entity_id":[]}`),
		"another entity":               call(`,"target":{"entity_id":["input_number.cellar"]}`),
		"a decided and another entity": call(`,"target":{"entity_id":["input_number.desk","input_number.cellar"]}`),
		"all":                          call(`,"target":{"entity_id":["all"]}`),
		"all as text":                  call(`,"target":{"entity_id":"all"}`),
		"the entity as text":           call(`,"target":{"entity_id":"input_number.desk"}`),
		"entities as one text":         call(`,"target":{"entity_id":"input_number.desk,input_number.cellar"}`),
		"an area":                      call(`,"target":{"area_id":["house"]}`),
		"an area beside the entity":    call(`,"target":{"entity_id":["input_number.desk"],"area_id":["house"]}`),
		"a device beside the entity":   call(`,"target":{"entity_id":["input_number.desk"],"device_id":["d1"]}`),
		"a floor beside the entity":    call(`,"target":{"entity_id":["input_number.desk"],"floor_id":["f1"]}`),
		"a label beside the entity":    call(`,"target":{"entity_id":["input_number.desk"],"label_id":["l1"]}`),
		"an exclusion":                 call(`,"target":{"entity_id":["input_number.desk"],"exclude":{"entity_id":["input_number.hall"]}}`),
		"the target twice":             call(desk + `,"target":{"area_id":["house"]}`),
		"the entity twice":             call(`,"target":{"entity_id":["input_number.desk"],"entity_id":["input_number.cellar"]}`),
		"an entity in the data":        call(desk + `,"service_data":{"entity_id":"input_number.cellar"}`),
		"an area in the data":          call(desk + `,"service_data":{"area_id":"house"}`),
		"a device in the data":         call(desk + `,"service_data":{"device_id":"d1"}`),
		"a floor in the data":          call(desk + `,"service_data":{"floor_id":"f1"}`),
		"a label in the data":          call(desk + `,"service_data":{"label_id":"l1"}`),
		"an exclusion in the data":     call(desk + `,"service_data":{"exclude":{}}`),
		"data that is not an object":   call(desk + `,"service_data":[1]`),
		"a response asked for":         call(desk + `,"return_response":true`),
		"a key Core does not read":     call(desk + `,"Target":{"area_id":["house"]}`),
	}
	for name, raw := range passes {
		core := &recordingCore{}
		if err := confine(core, tool, forward, writes, "", "input_number.desk", "input_number.hall").Call(ctx, "call_service", raw, nil); err != nil || len(core.sent) != 1 {
			t.Errorf("%s: err = %v, sent %v", name, err, core.sent)
		}
	}
	for name, raw := range refused {
		core := &recordingCore{}
		c := confine(core, tool, forward, writes, "", "input_number.desk", "input_number.hall")
		if err := c.Call(ctx, "call_service", raw, nil); !errors.Is(err, ErrUndeclared) || len(core.sent) != 0 || c.violation() == nil {
			t.Errorf("%s: err = %v, sent %v", name, err, core.sent)
		}
	}
	// A connection the gate made without decided entities passes no
	// service call at all.
	core := &recordingCore{}
	if err := confine(core, tool, forward, writes, "").Call(ctx, "call_service", call(desk), nil); !errors.Is(err, ErrUndeclared) || len(core.sent) != 0 {
		t.Errorf("without decided entities: err = %v, sent %v", err, core.sent)
	}
}

// G6 of ADR 0019: an App service passes to a tool of R3 only with data
// that is exactly the slug of a decided App, and no target; never the own
// App's slug or "self", even where it was among the decided, and nothing
// where the own slug is not known (decisions 4 and 6).
func TestAnAppServiceCarriesOnlyTheDecidedSlug(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	tool := &catalog.Tool{Name: "t", Tier: catalog.R3, Endpoints: []catalog.Endpoint{catalog.Service("hassio", "app_stop")}}
	call := func(rest string) json.RawMessage {
		return json.RawMessage(`{"domain":"hassio","service":"app_stop"` + rest + `}`)
	}
	const own = "816cd011_ha_airlock"
	passes := map[string]json.RawMessage{
		"the decided App":         call(`,"service_data":{"app":"core_mosquitto"}`),
		"the other decided App":   call(`,"service_data":{"app":"core_samba"}`),
		"data before the service": json.RawMessage(`{"service_data":{"app":"core_mosquitto"},"domain":"hassio","service":"app_stop"}`),
	}
	refused := map[string]json.RawMessage{
		"no data":                 call(``),
		"empty data":              call(`,"service_data":{}`),
		"another App":             call(`,"service_data":{"app":"core_ssh"}`),
		"the own App":             call(`,"service_data":{"app":"` + own + `"}`),
		"the own App, upper case": call(`,"service_data":{"app":"816CD011_HA_AIRLOCK"}`),
		"self":                    call(`,"service_data":{"app":"self"}`),
		"Self":                    call(`,"service_data":{"app":"Self"}`),
		"the legacy key":          call(`,"service_data":{"addon":"core_mosquitto"}`),
		"a second key":            call(`,"service_data":{"app":"core_mosquitto","input":"x"}`),
		"the slug twice":          call(`,"service_data":{"app":"core_mosquitto","app":"core_ssh"}`),
		"a list of slugs":         call(`,"service_data":{"app":["core_mosquitto"]}`),
		"null":                    call(`,"service_data":{"app":null}`),
		"a target":                call(`,"service_data":{"app":"core_mosquitto"},"target":{"entity_id":["update.x"]}`),
		"a response asked for":    call(`,"service_data":{"app":"core_mosquitto"},"return_response":true`),
		"data that is a list":     call(`,"service_data":[{"app":"core_mosquitto"}]`),
	}
	decided := []string{"core_mosquitto", "core_samba", own, "self", "Self", "816CD011_HA_AIRLOCK"}
	for name, raw := range passes {
		core := &recordingCore{}
		if err := confine(core, tool, forward, writes, own, decided...).Call(ctx, "call_service", raw, nil); err != nil || len(core.sent) != 1 {
			t.Errorf("%s: err = %v, sent %v", name, err, core.sent)
		}
	}
	for name, raw := range refused {
		core := &recordingCore{}
		c := confine(core, tool, forward, writes, own, decided...)
		if err := c.Call(ctx, "call_service", raw, nil); !errors.Is(err, ErrUndeclared) || len(core.sent) != 0 || c.violation() == nil {
			t.Errorf("%s: err = %v, sent %v", name, err, core.sent)
		}
	}
	core := &recordingCore{}
	if err := confine(core, tool, forward, writes, "", decided...).Call(ctx, "call_service", passes["the decided App"], nil); !errors.Is(err, ErrUndeclared) || len(core.sent) != 0 {
		t.Errorf("without the own slug: err = %v, sent %v", err, core.sent)
	}
	r1 := &catalog.Tool{Name: "t", Tier: catalog.R1, Endpoints: tool.Endpoints}
	if err := confine(&recordingCore{}, r1, forward, writes, own, decided...).Call(ctx, "call_service", passes["the decided App"], nil); !errors.Is(err, ErrUndeclared) {
		t.Errorf("a tool of R1: err = %v", err)
	}
}

// G7 of ADR 0019: an install passes to a tool of R3 only aimed at the
// decided entities, with data that is exactly a backup choice: no version,
// nothing else (decisions 4 and 9).
func TestInstallCarriesNoVersionAndOnlyTheDecidedEntity(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	tool := &catalog.Tool{Name: "t", Tier: catalog.R3, Endpoints: []catalog.Endpoint{catalog.Service("update", "install")}}
	call := func(rest string) json.RawMessage {
		return json.RawMessage(`{"domain":"update","service":"install"` + rest + `}`)
	}
	broker := `,"target":{"entity_id":["update.mosquitto_update"]}`
	passes := map[string]json.RawMessage{
		"with a backup":    call(broker + `,"service_data":{"backup":true}`),
		"without a backup": call(broker + `,"service_data":{"backup":false}`),
		"spaced":           call(broker + `,"service_data":{ "backup" : true }`),
	}
	refused := map[string]json.RawMessage{
		"no data":                call(broker),
		"empty data":             call(broker + `,"service_data":{}`),
		"a version":              call(broker + `,"service_data":{"backup":true,"version":"1.0"}`),
		"a version alone":        call(broker + `,"service_data":{"version":"1.0"}`),
		"backup as text":         call(broker + `,"service_data":{"backup":"true"}`),
		"backup as a number":     call(broker + `,"service_data":{"backup":1}`),
		"backup null":            call(broker + `,"service_data":{"backup":null}`),
		"backup twice":           call(broker + `,"service_data":{"backup":false,"backup":true}`),
		"another entity":         call(`,"target":{"entity_id":["update.home_assistant_core_update"]},"service_data":{"backup":true}`),
		"no target":              call(`,"service_data":{"backup":true}`),
		"an entity in the data":  call(broker + `,"service_data":{"backup":true,"entity_id":"update.x"}`),
		"a response asked for":   call(broker + `,"service_data":{"backup":true},"return_response":true`),
		"an area beside":         call(`,"target":{"entity_id":["update.mosquitto_update"],"area_id":["house"]},"service_data":{"backup":true}`),
		"data that is not a map": call(broker + `,"service_data":[true]`),
	}
	for name, raw := range passes {
		core := &recordingCore{}
		if err := confine(core, tool, forward, writes, "own", "update.mosquitto_update").Call(ctx, "call_service", raw, nil); err != nil || len(core.sent) != 1 {
			t.Errorf("%s: err = %v, sent %v", name, err, core.sent)
		}
	}
	for name, raw := range refused {
		core := &recordingCore{}
		c := confine(core, tool, forward, writes, "own", "update.mosquitto_update")
		if err := c.Call(ctx, "call_service", raw, nil); !errors.Is(err, ErrUndeclared) || len(core.sent) != 0 || c.violation() == nil {
			t.Errorf("%s: err = %v, sent %v", name, err, core.sent)
		}
	}
}

func (r *recordingCore) Text(_ context.Context, path, key string, query catalog.Query) (catalog.Text, error) {
	r.sent = append(r.sent, fmt.Sprintf("GET %s %s %+v", path, key, query))
	return catalog.Text{Body: r.text}, nil
}

// G6 of ADR 0022: a text read passes with the query key the tool declares
// and a value within its bound, and with nothing else; the JSON way to a
// text endpoint, a text read of a JSON endpoint and a read after the
// tool's turn are refused (decision 11).
func TestConfinedRestQueryIsTheDeclaredKeyOnly(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	const logs, bare = "/api/hassio/host/logs", "/api/hassio/core/logs"
	tool := &catalog.Tool{Name: "t", Tier: catalog.R0, Endpoints: []catalog.Endpoint{
		catalog.TextREST(logs).WithQuery("lines", 500), catalog.TextREST(bare), catalog.REST("GET", "/api/config"),
	}}
	passes := map[string]func(c *confined) error{
		"the declared key, the least":   func(c *confined) error { return text(c, logs, "", catalog.Query{Key: "lines", Value: 1}) },
		"the declared key, the largest": func(c *confined) error { return text(c, logs, "", catalog.Query{Key: "lines", Value: 500}) },
		"no query where none is declared": func(c *confined) error {
			return text(c, bare, "", catalog.Query{})
		},
	}
	refused := map[string]func(c *confined) error{
		"no query where one is declared": func(c *confined) error { return text(c, logs, "", catalog.Query{}) },
		"another key":                    func(c *confined) error { return text(c, logs, "", catalog.Query{Key: "follow", Value: 1}) },
		"the key in another case":        func(c *confined) error { return text(c, logs, "", catalog.Query{Key: "Lines", Value: 5}) },
		"zero":                           func(c *confined) error { return text(c, logs, "", catalog.Query{Key: "lines", Value: 0}) },
		"below zero":                     func(c *confined) error { return text(c, logs, "", catalog.Query{Key: "lines", Value: -1}) },
		"beyond the bound":               func(c *confined) error { return text(c, logs, "", catalog.Query{Key: "lines", Value: 501}) },
		"a query where none is declared": func(c *confined) error { return text(c, bare, "", catalog.Query{Key: "lines", Value: 5}) },
		"the query in the path":          func(c *confined) error { return text(c, logs+"?lines=5", "", catalog.Query{}) },
		"a key where the path has none":  func(c *confined) error { return text(c, bare, "x", catalog.Query{}) },
		"an undeclared log":              func(c *confined) error { return text(c, "/api/hassio/supervisor/logs", "", catalog.Query{}) },
		"a JSON endpoint as text":        func(c *confined) error { return text(c, "/api/config", "", catalog.Query{}) },
		"a text endpoint as JSON":        func(c *confined) error { return c.Do(ctx, "GET", bare, "", nil, nil) },
		"after the tool's turn": func(c *confined) error {
			c.end()
			return text(c, logs, "", catalog.Query{Key: "lines", Value: 5})
		},
	}
	for name, send := range passes {
		core := &recordingCore{}
		c := confine(core, tool, forward, reads, "")
		if err := send(c); err != nil || len(core.sent) != 1 || c.violation() != nil {
			t.Errorf("%s: err = %v, sent %v", name, err, core.sent)
		}
	}
	for name, send := range refused {
		core := &recordingCore{}
		c := confine(core, tool, forward, reads, "")
		if err := send(c); !errors.Is(err, ErrUndeclared) || len(core.sent) != 0 || c.violation() == nil {
			t.Errorf("%s: err = %v, sent %v", name, err, core.sent)
		}
	}
}

// An App's log is read only for an App the rules decided, never for the
// own App nor "self", in any case, and not where the own App is unknown
// (ADR 0022, decision 11).
func TestConfinedAppLogTakesOnlyADecidedSlugNeverTheOwn(t *testing.T) {
	t.Parallel()
	const path, own = "/api/hassio/addons/{key}/logs", "816cd011_ha_airlock"
	tool := &catalog.Tool{Name: "t", Tier: catalog.R0, Endpoints: []catalog.Endpoint{catalog.TextREST(path).WithQuery("lines", 500)}}
	lines := catalog.Query{Key: "lines", Value: 100}
	decided := []string{"core_mosquitto", "a0d7b954-ssh.x", own, "816CD011_HA_AIRLOCK", "self", "Self", "a/b", "a%2Fb", "..", "a b"}
	for slug, passes := range map[string]bool{
		"core_mosquitto":      true,
		"core_samba":          false,
		own:                   false,
		"816CD011_HA_AIRLOCK": false,
		"self":                false,
		"Self":                false,
		"a0d7b954-ssh.x":      true,
		"a/b":                 false,
		"a%2Fb":               false,
		"..":                  false,
		"a b":                 false,
	} {
		core := &recordingCore{}
		c := confine(core, tool, forward, reads, own, decided...)
		err := text(c, path, slug, lines)
		if passes != (err == nil) || passes != (len(core.sent) == 1) {
			t.Errorf("%s: err = %v, sent %v", slug, err, core.sent)
		}
	}
	core := &recordingCore{}
	if err := text(confine(core, tool, forward, reads, "", decided...), path, "core_mosquitto", lines); !errors.Is(err, ErrUndeclared) || len(core.sent) != 0 {
		t.Errorf("without the own slug: err = %v, sent %v", err, core.sent)
	}
}

// The connection holds a text answer to catalog.TextLimit whatever the
// Core behind it read, and says it was cut.
func TestConfinedTextIsHeldToTheLimit(t *testing.T) {
	t.Parallel()
	const path = "/api/hassio/core/logs"
	tool := &catalog.Tool{Name: "t", Tier: catalog.R0, Endpoints: []catalog.Endpoint{catalog.TextREST(path)}}
	for size, truncated := range map[int]bool{catalog.TextLimit: false, catalog.TextLimit + 1: true} {
		core := &recordingCore{text: strings.Repeat("x", size)}
		got, err := confine(core, tool, forward, reads, "").Text(context.Background(), path, "", catalog.Query{})
		if err != nil || len(got.Body) != min(size, catalog.TextLimit) || got.Truncated != truncated {
			t.Errorf("%d bytes: %d bytes, truncated %t, %v", size, len(got.Body), got.Truncated, err)
		}
	}
}

func text(c *confined, path, key string, query catalog.Query) error {
	_, err := c.Text(context.Background(), path, key, query)
	return err
}

// Once the approval of a write has ended, nothing that writes goes on, also
// where the tool tries again and the approval seems to hold; a read does.
func TestConfinedCoreSendsNoWriteOnceTheApprovalEnded(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	core := &recordingCore{}
	c := confine(core, &catalog.Tool{Name: "t", Endpoints: []catalog.Endpoint{catalog.Command("a/list"), catalog.Command("a/update")}}, forward, writes, "")
	holds := false
	c.holds = func() bool { return holds }
	for range 2 {
		if err := c.Call(ctx, "a/update", nil, nil); !errors.Is(err, errApprovalOver) {
			t.Errorf("the write: %v", err)
		}
		holds = true
	}
	if !c.approvalOver() || len(core.sent) != 0 {
		t.Errorf("over = %t, sent %v", c.approvalOver(), core.sent)
	}
	if err := c.Call(ctx, "a/list", nil, nil); err != nil {
		t.Errorf("the read: %v", err)
	}
}

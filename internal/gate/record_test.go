// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// What a client chooses freely does not make the record of a refused call
// long, however it is sent: the tool's name, the client's own id, the name
// of a field, and a value an error quotes. Each is refused within the
// allowance and beyond it. The size is that of the line in the log, where
// one "<" takes six bytes. The control is a name that is recorded whole.
func TestTheRecordOfARefusedCallIsShort(t *testing.T) {
	t.Parallel()
	const long = 1 << 20
	many := strings.Repeat("<", long)
	for name, c := range map[string]struct {
		client, tool, args string
	}{
		"tool":           {"client-a", many, `{}`},
		"client":         {"https://client.example/" + many, "no_such_tool", `{}`},
		"field":          {"client-a", "light_turn_on", `{"` + many + `":1}`},
		"field twice":    {"client-a", "light_turn_on", `{"` + many + `":1,"` + many + `":1}`},
		"field deep":     {"client-a", "scene_create", `{"entities":{"` + many + `":"on"}}`},
		"value":          {"client-a", "app_log_read", `{"app":"` + many + `"}`},
		"arguments":      {"client-a", "no_such_tool", `{"text":"` + strings.Repeat("<", 16<<10-20) + `"}`},
		"every of them":  {"https://client.example/" + many, many, `{"` + many + `":"` + many + `"}`},
		"a file's name":  {"client-a", "config_file_read", `{"path":"` + many + `"}`},
		"the control":    {"client-a", "no_such_tool", `{}`},
		"not an object":  {"client-a", "light_turn_on", `"` + many + `"`},
		"an entity's id": {"client-a", "states_get", `{"entity_id":"light.` + many + `"}`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, defaultRules())
			f.gate.SetLimit(rules.ProfileLocal, 1)
			now := time.Now()
			f.gate.SetClock(func() time.Time { return now })
			for range 3 {
				out, err := f.gate.Call(context.Background(), &gate.Principal{Client: c.client, Profile: rules.ProfileLocal}, c.tool, json.RawMessage(c.args))
				if err != nil || out.Output != nil || out.Waiting {
					t.Fatalf("call = %+v, %v", out, err)
				}
			}
			data, err := os.ReadFile(f.auditPath)
			if err != nil {
				t.Fatal(err)
			}
			for line := range strings.Lines(string(data)) {
				if len(line) > 24<<10 {
					t.Errorf("a record of %d bytes: %.300s", len(line), line)
				}
			}
			records := f.records(t)
			if len(records) != 3 {
				t.Fatalf("%d records, want 3", len(records))
			}
			tool := fmt.Sprint(records[0]["tool"])
			if len(c.tool) < 100 && tool != c.tool || len(c.tool) == long && !strings.Contains(tool, "(1048576 bytes, sha256 ") {
				t.Errorf("the tool is recorded as %.200s", tool)
			}
			if client := fmt.Sprint(records[0]["client"]); len(c.client) < 100 && client != c.client {
				t.Errorf("the client is recorded as %.200s", client)
			}
		})
	}
}

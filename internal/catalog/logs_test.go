// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
)

// textCore answers a text read with body and records what it was asked.
type textCore struct {
	fakeCore
	body      string
	truncated bool
	reads     []string
	queries   []catalog.Query
}

func (c *textCore) Text(_ context.Context, path, key string, query catalog.Query) (catalog.Text, error) {
	c.reads = append(c.reads, strings.Replace(path, "{key}", key, 1))
	c.queries = append(c.queries, query)
	return catalog.Text{Body: c.body, Truncated: c.truncated}, nil
}

type logResult struct {
	Lines      []string `json:"lines"`
	Redactions int      `json:"redactions"`
	Truncated  bool     `json:"truncated"`
}

func readLogTool(t *testing.T, name string, core *textCore, args string) (logResult, error) {
	t.Helper()
	tool, _ := catalog.Lookup(name)
	raw, err := tool.Handler(context.Background(), declared(t, name, core, false), json.RawMessage(args))
	if err != nil {
		return logResult{}, err
	}
	var out logResult
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("result is not the expected JSON: %v: %s", err, raw)
	}
	return out, nil
}

func TestLogReadsSendTheDeclaredPathAndLines(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		tool, args, path string
		lines            int
	}{
		{"supervisor_log_read", `{"provider":"core"}`, "/api/hassio/core/logs", 100},
		{"supervisor_log_read", `{"provider":"supervisor","lines":5}`, "/api/hassio/supervisor/logs", 5},
		{"supervisor_log_read", `{"provider":"host","lines":500}`, "/api/hassio/host/logs", 500},
		{"app_log_read", `{"app":"core_samba","lines":20}`, "/api/hassio/addons/core_samba/logs", 20},
	} {
		core := &textCore{body: "one\ntwo\n"}
		out, err := readLogTool(t, c.tool, core, c.args)
		if err != nil {
			t.Fatalf("%s %s: %v", c.tool, c.args, err)
		}
		want := catalog.Query{Key: "lines", Value: c.lines}
		if len(core.reads) != 1 || core.reads[0] != c.path || core.queries[0] != want {
			t.Errorf("%s %s: read %v %+v, want %s %+v", c.tool, c.args, core.reads, core.queries, c.path, want)
		}
		if strings.Join(out.Lines, "|") != "one|two" || out.Truncated {
			t.Errorf("%s %s: %+v", c.tool, c.args, out)
		}
	}
}

func TestLogReadsRefuseWhatTheyDoNotReadBeforeAskingHomeAssistant(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ tool, args string }{
		{"supervisor_log_read", `{}`},
		{"supervisor_log_read", `{"provider":"dns"}`},
		{"supervisor_log_read", `{"provider":"core","lines":0}`},
		{"supervisor_log_read", `{"provider":"core","lines":501}`},
		{"supervisor_log_read", `{"provider":"core","follow":true}`},
		{"app_log_read", `{"app":"self"}`},
		{"app_log_read", `{"app":"SELF"}`},
		{"app_log_read", `{"app":"../core"}`},
		{"app_log_read", `{"app":"core_samba","lines":501}`},
	} {
		core := &textCore{}
		if _, err := readLogTool(t, c.tool, core, c.args); err == nil || len(core.reads) != 0 {
			t.Errorf("%s %s: err %v, read %v, want a refusal with nothing read", c.tool, c.args, err, core.reads)
		}
	}
}

func TestLogReadCleansEveryLineAndDropsALineTheLimitCut(t *testing.T) {
	t.Parallel()
	body := "\x1b[31m2026-12-09 11:46:39.223+01:00 ERROR (MainThread) [homeassistant.config] Invalid config for 'template' at " +
		"configuration.yaml, line 12: expected str for dictionary value 'sensor->0->state', got 'hunter2-in-log'\x1b[0m\n" +
		"2026-12-09 11:46:40.000+01:00 WARNING (MainThread) [homeassistant.components.rest.data] " +
		"Error fetching data: https://api.example.com/v1/key-abc123?appid=secret42 failed\n" +
		strings.Repeat("x", 3000) + "\n" +
		"partial 'secret-half"
	core := &textCore{body: body, truncated: true}
	out, err := readLogTool(t, "app_log_read", core, `{"app":"core_samba"}`)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(out.Lines, "\n")
	for _, leak := range []string{"hunter2", "key-abc123", "secret42", "secret-half", "\x1b"} {
		if strings.Contains(joined, leak) {
			t.Errorf("%q left: %q", leak, joined)
		}
	}
	if len(out.Lines) != 3 || !out.Truncated || out.Redactions < 2 || len(out.Lines[2]) != 2000 {
		t.Errorf("lines %d, truncated %t, redactions %d, third %d bytes: %q", len(out.Lines), out.Truncated, out.Redactions, len(out.Lines[2]), joined)
	}
	if !strings.HasPrefix(out.Lines[0], "2026-12-09 11:46:39.223+01:00 ERROR (MainThread) [homeassistant.config] Invalid config for 'template'") {
		t.Errorf("the record's head or where the error stands is lost: %q", out.Lines[0])
	}
}

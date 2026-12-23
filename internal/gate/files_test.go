// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gate_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/rules"
)

// filesForAll lets every client of every profile read files: no rule
// keeps a remote client out.
func filesForAll() []rules.Rule {
	return []rules.Rule{{ID: "files", Enabled: true, Subject: rules.Selector{All: true}, Classes: []rules.Class{rules.Files}, Effect: rules.Allow}}
}

// G8: a read of files is closed to a remote client whatever the rules
// say; the control is the same call from a local client, which runs.
func TestAFileReadIsClosedToARemoteClientWhateverTheRules(t *testing.T) {
	t.Parallel()
	f := newFixture(t, filesForAll())
	remote := f.call(t, &gate.Principal{Client: "r", Profile: rules.ProfileRemote}, "probe_R4", `{}`)
	if remote.Allowed || remote.Output != nil || f.runs[catalog.R4].Load() != 0 {
		t.Fatalf("a remote client read a file: %+v", remote)
	}
	if r := f.records(t)[0]; r["decision"] != "remote_profile" || r["result"] != "refused: a read of configuration files" {
		t.Fatalf("recorded %v", r)
	}
	local := f.call(t, localClient, "probe_R4", `{}`)
	if !local.Allowed || f.runs[catalog.R4].Load() != 1 {
		t.Fatalf("the local client did not read: %+v", local)
	}
}

// A file read leaves redacted, and its record holds the hash of the bytes
// read and never the content.
func TestAFileReadIsRedactedAndRecordedWithoutItsContent(t *testing.T) {
	t.Parallel()
	f := newFixture(t, filesForAll())
	out := f.call(t, localClient, "probe_R4", `{}`)
	if !out.Allowed || strings.Contains(string(out.Output), secretInResult) || !strings.Contains(string(out.Output), "password: [redacted]") {
		t.Fatalf("output = %s", out.Output)
	}
	records := f.records(t)
	raw, _ := json.Marshal(records)
	files, _ := records[0]["files"].([]any)
	if len(files) != 1 {
		t.Fatalf("the record holds %d file accesses, want 1: %v", len(files), records[0])
	}
	read, _ := files[0].(map[string]any)
	sum, _ := read["sha256"].(string)
	if strings.Contains(string(raw), secretInResult) || strings.Contains(string(raw), "mqtt") ||
		read["op"] != "read" || read["path"] != "probe.yaml" || len(sum) != 64 || read["redactions"] != float64(1) {
		t.Fatalf("record = %s", raw)
	}
	if len(records) != 1 {
		t.Fatalf("a read of a file was announced as a write: %d records", len(records))
	}
}

// A tool reading what it does not declare is refused and returns nothing;
// a gate without the folder refuses every file tool and points it nowhere
// else. The control is the declared read in the fixture, above.
func TestAFileToolReadsOnlyWhatItDeclaresAndNothingWithoutTheFolder(t *testing.T) {
	t.Parallel()
	lister := catalog.Tool{
		Name: "lister", Tier: catalog.R4, Class: rules.Files, Subjects: catalog.Subjects{Source: catalog.SourceNone},
		Endpoints: []catalog.Endpoint{catalog.File(catalog.FileListing)},
		ReadFiles: func(ctx context.Context, files catalog.Files, _ json.RawMessage) (json.RawMessage, error) {
			_, _ = files.Read(ctx, probeFile) // swallowed: the gate still sees it
			return json.RawMessage(`{"ok":true}`), nil
		},
	}
	f := newFixture(t, filesForAll(), lister)
	out := f.call(t, localClient, "lister", `{}`)
	if out.Allowed || out.Output != nil {
		t.Fatalf("an undeclared read passed: %+v", out)
	}
	if r := f.records(t)[0]; r["decision"] != "undeclared_endpoint" {
		t.Fatalf("recorded %v", r)
	}

	log, err := audit.Open(filepath.Join(t.TempDir(), "audit.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = log.Close() })
	var tools []catalog.Tool
	for _, tool := range catalog.All() {
		if tool.Tier == catalog.R4 {
			tools = append(tools, tool)
		}
	}
	g := gate.New(gate.Config{End: endNone, Audit: log, Core: f.home, Tools: tools, Timeout: 5 * time.Second, Rules: &testRules{set: filesForAll()}, App: testSlug})
	for _, tool := range tools {
		args := `{}`
		if tool.Name == "config_file_read" {
			args = `{"path":"probe.yaml"}`
		}
		out, err := g.Call(context.Background(), localClient, tool.Name, json.RawMessage(args))
		if err != nil || out.Output != nil || !strings.Contains(out.Message, gate.ErrNotMounted.Error()) {
			t.Errorf("%s without the folder: %+v, %v", tool.Name, out, err)
		}
	}
}

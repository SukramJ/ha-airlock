// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/hafiles"
)

// filesTested are the tools of R4 this file drives.
var filesTested = []string{"config_file_list", "config_file_read"}

// declaredFiles holds a file tool to its declaration as the gate does, and
// answers from a fixed folder.
type declaredFiles struct {
	t       testing.TB
	tool    *catalog.Tool
	listing hafiles.Listing
	text    string
	err     error
}

func (d *declaredFiles) admit(access catalog.FileAccess) {
	match := func(e catalog.Endpoint) bool { return e.AdmitsFile(access) }
	if !(declaredCore{t: d.t, tool: d.tool}).admits(match) {
		d.t.Errorf("%s accesses %s, which it does not declare: %v", d.tool.Name, access, catalog.Strings(d.tool.Endpoints))
	}
}

func (d *declaredFiles) List(_ context.Context, folder string) (hafiles.Listing, error) {
	d.admit(catalog.FileListing)
	l := d.listing
	l.Folder = folder
	return l, d.err
}

func (d *declaredFiles) Read(_ context.Context, path string) (catalog.FileText, error) {
	d.admit(catalog.FileReading)
	return catalog.FileText{Path: path, Size: len(d.text), SHA256: "abc", Text: d.text}, d.err
}

func runFiles(t *testing.T, name string, files *declaredFiles, args string) (map[string]any, error) {
	t.Helper()
	tool, ok := catalog.Lookup(name)
	if !ok {
		t.Fatalf("no tool %s", name)
	}
	files.t, files.tool = t, &tool
	raw, err := tool.ReadFiles(context.Background(), files, json.RawMessage(args))
	if err != nil {
		return nil, err
	}
	var out map[string]any // wire-decoded JSON before type-dispatch
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("result is not JSON: %v", err)
	}
	return out, nil
}

func TestConfigFileListReturnsWhatTheFolderAdmitsAndTheHiddenCount(t *testing.T) {
	t.Parallel()
	when := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	files := &declaredFiles{listing: hafiles.Listing{
		Entries: []hafiles.Entry{{Name: "configuration.yaml", Size: 488, Modified: when}, {Name: "packages", Folder: true, Modified: when}},
		Hidden:  7,
	}}
	out, err := runFiles(t, "config_file_list", files, `{"folder": "x"}`)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(out)
	want := `{"entries":[{"kind":"file","modified":"2026-12-08T10:00:00Z","name":"configuration.yaml","size":488},` +
		`{"kind":"folder","modified":"2026-12-08T10:00:00Z","name":"packages"}],"folder":"x","hidden":7}`
	if string(raw) != want {
		t.Fatalf("got %s\nwant %s", raw, want)
	}
}

func TestConfigFileReadReturnsTheRangeAsked(t *testing.T) {
	t.Parallel()
	files := &declaredFiles{text: "a: 1\nb: 2\nc: 3\nd: 4\n"}
	out, err := runFiles(t, "config_file_read", files, `{"path": "p.yaml", "from_line": 2, "lines": 2}`)
	if err != nil {
		t.Fatal(err)
	}
	if out["text"] != "b: 2\nc: 3\n" || out["total_lines"] != float64(4) || out["to_line"] != float64(3) || out["sha256"] != "abc" {
		t.Fatalf("got %v", out)
	}
	out, err = runFiles(t, "config_file_read", files, `{"path": "p.yaml", "from_line": 3}`)
	if err != nil || out["text"] != "c: 3\nd: 4\n" {
		t.Fatalf("the rest is not returned: %v %v", out, err)
	}
	for _, args := range []string{`{}`, `{"path": "p.yaml", "from_line": 9}`, `{"path": "p.yaml", "lines": 2001}`, `{"path": "p.yaml", "from_line": 0}`, `{"path": "p.yaml", "x": 1}`} {
		if _, err := runFiles(t, "config_file_read", files, args); err == nil {
			t.Errorf("%s: not refused", args)
		}
	}
}

func TestAFileRefusalIsToldAsItIs(t *testing.T) {
	t.Parallel()
	refusal := &hafiles.Refusal{Path: "secrets.yaml", Reason: hafiles.ReasonSecrets}
	_, err := runFiles(t, "config_file_read", &declaredFiles{err: refusal}, `{"path": "secrets.yaml"}`)
	if !errors.Is(err, hafiles.ErrRefused) || !strings.Contains(err.Error(), hafiles.ReasonSecrets) {
		t.Fatalf("got %v", err)
	}
}

// G6: no endpoint can declare a write of the folder. The two accesses
// are valid for R4 alone; anything else of the kind is not valid at all,
// and a tool of R4 declares nothing but the folder.
func TestNoEndpointDeclaresAFileWrite(t *testing.T) {
	t.Parallel()
	for _, access := range []catalog.FileAccess{catalog.FileListing, catalog.FileReading} {
		e := catalog.File(access)
		for _, tier := range catalog.Tiers() {
			if e.ValidFor(tier) != (tier == catalog.R4) {
				t.Errorf("%s valid for %s: %t", e, tier, e.ValidFor(tier))
			}
		}
	}
	for _, access := range []catalog.FileAccess{0, 3, 99, -1} {
		if e := catalog.File(access); e.Valid() || e.ValidFor(catalog.R4) {
			t.Errorf("access %d is declarable: %s", access, e)
		}
	}
	if catalog.Command("system_log/list").ValidFor(catalog.R4) {
		t.Error("a tool of R4 may declare a command")
	}
	for _, tool := range catalog.All() {
		for _, e := range tool.Endpoints {
			if e.IsFile() != (tool.Tier == catalog.R4) {
				t.Errorf("tool %s (tier %s) declares %s", tool.Name, tool.Tier, e)
			}
		}
	}
}

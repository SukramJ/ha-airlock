// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package measure_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/measure"
)

const (
	appSlug   = "816cd011_ha_airlock"
	installed = "0.109.0"
	measured  = "0.0.0-m.9f7577691739"
)

// The layout is the one a backup of the test instance's App held
// (2026-12-21, notes/measure-unreleased-plan.md, "Pre-measured"): an outer
// tar with backup.json, homeassistant.tar.gz and <slug>.tar.gz, the inner a
// plain gzip tar with addon.json, apparmor.txt, data/ and config/.
type member struct {
	name string
	dir  bool
	body []byte
}

func appConfig(mut func(user, system, top map[string]any)) []byte {
	user := map[string]any{
		"access_token": "secret-supervisor-token", "auto_update": true,
		"image": "ghcr.io/sukramj/ha-airlock-amd64", "ingress_panel": false,
		"options": map[string]any{"public_url": ""}, "version": installed, "watchdog": false,
	}
	system := map[string]any{"image": "ghcr.io/sukramj/ha-airlock-{arch}", "version": installed, "timeout": json.Number("10")}
	top := map[string]any{"user": user, "system": system, "version": installed, "state": "stopped"}
	if mut != nil {
		mut(user, system, top)
	}
	b, _ := json.Marshal(top)
	return b
}

func meta(mut func(map[string]any)) []byte {
	m := map[string]any{
		"slug": "7cdd38c8", "version": 2, "name": "B0", "type": "partial",
		"compressed": true, "protected": false,
		"homeassistant": map[string]any{"version": "2026.12.3"},
		"folders":       []any{},
		"repositories":  []any{"https://github.com/SukramJ/ha-airlock"},
		"addons": []any{
			map[string]any{"slug": appSlug, "name": "ha-airlock", "version": installed},
			map[string]any{"slug": "core_samba", "name": "Samba", "version": "12.0.0"},
		},
	}
	if mut != nil {
		mut(m)
	}
	b, _ := json.Marshal(m)
	return b
}

func innerMembers(config []byte) []member {
	return []member{
		{name: "./", dir: true},
		{name: "./addon.json", body: config},
		{name: "./apparmor.txt", body: []byte("profile 816cd011_ha_airlock {}\n")},
		{name: "data/", dir: true},
		{name: "data/audit.jsonl", body: []byte(`{"seq":1}` + "\n")},
		{name: "data/rules.json", body: []byte(`{"version":1,"rules":[]}`)},
		{name: "config/", dir: true},
	}
}

func tarOf(t *testing.T, ms []member) []byte {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, m := range ms {
		h := &tar.Header{Name: m.name, Mode: 0o600, Size: int64(len(m.body)), Typeflag: tar.TypeReg}
		if m.dir {
			h = &tar.Header{Name: m.name, Mode: 0o755, Typeflag: tar.TypeDir}
		}
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(m.body); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func gzipOf(t *testing.T, b []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(b); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func backup(t *testing.T, metaJSON, config []byte) []byte {
	t.Helper()
	inner := gzipOf(t, tarOf(t, innerMembers(config)))
	return tarOf(t, []member{
		{name: "homeassistant.tar.gz", body: []byte("not read")},
		{name: appSlug + ".tar.gz", body: inner},
		{name: "core_samba.tar.gz", body: []byte("not read either")},
		{name: "./backup.json", body: metaJSON},
	})
}

var image = []byte("a docker save archive")

func plan(fresh bool) measure.Plan {
	return measure.Plan{
		AppSlug: appSlug, Version: measured, BackupSlug: "0a1b2c3d",
		Image: bytes.NewReader(image), ImageSize: int64(len(image)), Fresh: fresh,
	}
}

func rewrite(t *testing.T, src []byte, p measure.Plan) (map[string][]byte, measure.Found) {
	t.Helper()
	var out bytes.Buffer
	found, err := measure.Rewrite(&out, bytes.NewReader(src), int64(len(src)), p)
	if err != nil {
		t.Fatalf("Rewrite: %v", err)
	}
	return members(t, out.Bytes()), found
}

// members reads the outer tar and the App's inner one into one map; inner
// names are prefixed "inner:".
func members(t *testing.T, b []byte) map[string][]byte {
	t.Helper()
	got := map[string][]byte{}
	tr := tar.NewReader(bytes.NewReader(b))
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(tr)
		got[path.Clean(h.Name)] = body
	}
	inner, ok := got[appSlug+".tar.gz"]
	if !ok {
		t.Fatalf("no inner archive among %v", slices.Sorted(maps.Keys(got)))
	}
	zr, err := gzip.NewReader(bytes.NewReader(inner))
	if err != nil {
		t.Fatal(err)
	}
	itr := tar.NewReader(zr)
	for {
		h, err := itr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(itr)
		got["inner:"+path.Clean(h.Name)] = body
	}
	return got
}

func TestRewriteNamesTheMeasuredVersionAtEveryPlace(t *testing.T) {
	t.Parallel()
	got, found := rewrite(t, backup(t, meta(nil), appConfig(nil)), plan(false))
	if found.InstalledVersion != installed {
		t.Errorf("installed version read %q, want %q", found.InstalledVersion, installed)
	}
	var cfg struct {
		Version string
		State   string
		User    map[string]any
		System  map[string]any
	}
	if err := json.Unmarshal(got["inner:addon.json"], &cfg); err != nil {
		t.Fatal(err)
	}
	for where, v := range map[string]any{"version": cfg.Version, "user.version": cfg.User["version"], "system.version": cfg.System["version"]} {
		if v != measured {
			t.Errorf("%s is %v, want %s", where, v, measured)
		}
	}
	if cfg.State != "started" {
		t.Errorf("state %q, want started", cfg.State)
	}
	var m struct {
		Slug, Name, Type string
		Homeassistant    any
		Addons           []struct{ Slug, Version string }
	}
	if err := json.Unmarshal(got["backup.json"], &m); err != nil {
		t.Fatal(err)
	}
	if m.Slug != "0a1b2c3d" || m.Name != "measure "+measured || m.Type != "partial" || m.Homeassistant != nil {
		t.Errorf("backup.json slug %q name %q type %q homeassistant %v", m.Slug, m.Name, m.Type, m.Homeassistant)
	}
	if len(m.Addons) != 1 || m.Addons[0].Slug != appSlug || m.Addons[0].Version != measured {
		t.Errorf("backup.json lists %+v, want only %s at %s", m.Addons, appSlug, measured)
	}
	if !bytes.Equal(got["inner:image.tar"], image) {
		t.Errorf("image.tar is %q, want the image given", got["inner:image.tar"])
	}
}

func TestRewriteKeepsEveryOtherByte(t *testing.T) {
	t.Parallel()
	src := backup(t, meta(nil), appConfig(nil))
	got, found := rewrite(t, src, plan(false))
	for _, m := range innerMembers(nil) {
		name := "inner:" + path.Clean(m.name)
		if m.dir || name == "inner:addon.json" {
			continue
		}
		if sha256.Sum256(got[name]) != sha256.Sum256(m.body) {
			t.Errorf("%s changed: %q, want %q", name, got[name], m.body)
		}
	}
	for _, n := range []string{"homeassistant.tar.gz", "core_samba.tar.gz"} {
		if _, ok := got[n]; ok {
			t.Errorf("%s was carried into a backup of the App alone", n)
		}
		if !slices.Contains(found.Dropped, n) {
			t.Errorf("%s was dropped without being named: %v", n, found.Dropped)
		}
	}
	var cfg struct {
		User   map[string]any
		System map[string]any
	}
	if err := json.Unmarshal(got["inner:addon.json"], &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.User["access_token"] != "secret-supervisor-token" || cfg.User["image"] != "ghcr.io/sukramj/ha-airlock-amd64" {
		t.Errorf("user part lost keys it does not rewrite: %v", cfg.User)
	}
	if cfg.System["timeout"] != float64(10) {
		t.Errorf("system.timeout %v, want 10", cfg.System["timeout"])
	}

	fresh, found := rewrite(t, src, plan(true))
	for name := range fresh {
		if strings.HasPrefix(name, "inner:data/") || strings.HasPrefix(name, "inner:config/") {
			t.Errorf("a fresh rewrite kept %s", name)
		}
	}
	if !slices.Contains(found.Dropped, appSlug+".tar.gz:data/audit.jsonl") {
		t.Errorf("a fresh rewrite did not name the data it dropped: %v", found.Dropped)
	}
	if _, ok := fresh["inner:data"]; !ok {
		t.Error("a fresh rewrite dropped the data directory itself; the restore needs it to replace /data")
	}
}

func TestAMeasuredVersionIsNeverAReleaseVersion(t *testing.T) {
	t.Parallel()
	src := backup(t, meta(nil), appConfig(nil))
	for _, v := range []string{"0.110.0", "0.109.0", "0.0.0-dev", "0.0.0-m.9f757769173", "0.0.0-m.9F7577691739", "0.110.0-m.9f7577691739"} {
		p := plan(false)
		p.Version = v
		var out bytes.Buffer
		if _, err := measure.Rewrite(&out, bytes.NewReader(src), int64(len(src)), p); !errors.Is(err, measure.ErrRefused) {
			t.Errorf("version %q: err %v, want ErrRefused", v, err)
		}
	}
}

func TestRewriteRefusesWhatItDoesNotRead(t *testing.T) {
	t.Parallel()
	cases := map[string][]byte{
		"protected": backup(t, meta(func(m map[string]any) { m["protected"] = true }), appConfig(nil)),
		"uncompressed": backup(t, meta(func(m map[string]any) { m["compressed"] = false }),
			appConfig(nil)),
		"another slug": backup(t, meta(func(m map[string]any) {
			m["addons"] = []any{map[string]any{"slug": "core_samba", "version": "12.0.0"}}
		}), appConfig(nil)),
		"a locally built App":    backup(t, meta(nil), appConfig(func(_, system, _ map[string]any) { delete(system, "image") })),
		"versions that disagree": backup(t, meta(nil), appConfig(func(user, _, _ map[string]any) { user["version"] = "0.108.0" })),
		"no auto_update":         backup(t, meta(nil), appConfig(func(user, _, _ map[string]any) { delete(user, "auto_update") })),
		"no backup.json": tarOf(t, []member{
			{name: appSlug + ".tar.gz", body: gzipOf(t, tarOf(t, innerMembers(appConfig(nil))))},
		}),
		"no inner archive": tarOf(t, []member{{name: "./backup.json", body: meta(nil)}}),
		"an inner archive that is not gzip": tarOf(t, []member{
			{name: "./backup.json", body: meta(nil)},
			{name: appSlug + ".tar.gz", body: tarOf(t, innerMembers(appConfig(nil)))},
		}),
	}
	for name, src := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var out bytes.Buffer
			if _, err := measure.Rewrite(&out, bytes.NewReader(src), int64(len(src)), plan(false)); !errors.Is(err, measure.ErrRefused) {
				t.Errorf("err %v, want ErrRefused", err)
			}
		})
	}
}

func TestRewriteTurnsAutoUpdateOff(t *testing.T) {
	t.Parallel()
	got, _ := rewrite(t, backup(t, meta(nil), appConfig(nil)), plan(false))
	var cfg struct{ User map[string]any }
	if err := json.Unmarshal(got["inner:addon.json"], &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.User["auto_update"] != false {
		t.Errorf("user.auto_update %v, want false: the store offers the release as an update of the measured build", cfg.User["auto_update"])
	}
}

// Keys the plan names are set in the system part, the rest kept.
func TestRewriteSetsTheSystemKeysThePlanNames(t *testing.T) {
	t.Parallel()
	p := plan(false)
	p.System = map[string]any{"backup": "hot", "backup_exclude": []any{"not-in-a-backup"}}
	got, _ := rewrite(t, backup(t, meta(nil), appConfig(nil)), p)
	var cfg struct{ System map[string]any }
	if err := json.Unmarshal(got["inner:addon.json"], &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.System["backup"] != "hot" || fmt.Sprint(cfg.System["backup_exclude"]) != "[not-in-a-backup]" || cfg.System["image"] == nil {
		t.Errorf("system part %v", cfg.System)
	}
}

// The data directory is restored as Data returns it: a file changed, one
// added, one left out; nothing beside it moves.
func TestRewriteChangesTheDataAsThePlanSays(t *testing.T) {
	src := backup(t, meta(nil), appConfig(nil))
	p := plan(false)
	p.Data = func(files map[string][]byte) (map[string][]byte, error) {
		if len(files) != 2 {
			t.Errorf("%d files given", len(files))
		}
		return map[string][]byte{"audit.jsonl": append(files["audit.jsonl"], "more\n"...), "audit/2.jsonl": []byte("new")}, nil
	}
	got, _ := rewrite(t, src, p)
	if string(got["inner:data/audit.jsonl"]) != `{"seq":1}`+"\nmore\n" || string(got["inner:data/audit/2.jsonl"]) != "new" {
		t.Errorf("log %q, added %q", got["inner:data/audit.jsonl"], got["inner:data/audit/2.jsonl"])
	}
	if _, ok := got["inner:data/rules.json"]; ok {
		t.Error("a file left out is restored")
	}
	if _, ok := got["inner:apparmor.txt"]; !ok || !bytes.Equal(got["inner:image.tar"], image) {
		t.Error("a member beside the data directory is gone")
	}
}

func TestTheNegativeControlCarriesNoImage(t *testing.T) {
	t.Parallel()
	p := plan(false)
	p.Image, p.ImageSize = nil, 0
	got, _ := rewrite(t, backup(t, meta(nil), appConfig(nil)), p)
	if _, ok := got["inner:image.tar"]; ok {
		t.Error("the control backup carries an image")
	}
}

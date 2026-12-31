// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package hafiles_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/hafiles"
)

// tree writes files below a new folder and opens it.
func tree(t *testing.T, files map[string]string) (string, *hafiles.Root) {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		full := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	root, err := hafiles.Open(dir, hafiles.InProcess)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	return dir, root
}

func refusedFor(t *testing.T, err error, reason string) {
	t.Helper()
	var r *hafiles.Refusal
	if !errors.As(err, &r) || !errors.Is(err, hafiles.ErrRefused) {
		t.Fatalf("not refused: %v", err)
	}
	if reason != "" && r.Reason != reason {
		t.Fatalf("refused for %q, want %q", r.Reason, reason)
	}
}

// G1: what the floor names is never read, whatever is asked; the control
// is a plain file beside it that is read.
func TestSecretsStorageAndCodeFoldersAreRefusedWhateverTheRules(t *testing.T) {
	t.Parallel()
	_, root := tree(t, map[string]string{
		"configuration.yaml":                    "homeassistant:\n",
		"secrets.yaml":                          "pw: hunter2\n",
		"Secrets.yaml":                          "pw: hunter2\n",
		"secrets-old.yaml":                      "pw: hunter2\n",
		"secret.yaml":                           "pw: hunter2\n",
		"old_secrets.yaml":                      "pw: hunter2\n",
		"esphome/secrets.yaml":                  "pw: hunter2\n",
		"secrets/wifi.yaml":                     "pw: hunter2\n",
		".storage/auth.yaml":                    "x: 1\n",
		".cloud/a.yaml":                         "x: 1\n",
		"custom_components/x/manifest.yaml":     "x: 1\n",
		"python_scripts/a.yaml":                 "x: 1\n",
		"pyscript/a.yaml":                       "x: 1\n",
		"www/a.yaml":                            "x: 1\n",
		"deps/a.yaml":                           "x: 1\n",
		"tts/a.yaml":                            "x: 1\n",
		"image/a.yaml":                          "x: 1\n",
		"backups/a.yaml":                        "x: 1\n",
		"WWW/a.yaml":                            "x: 1\n",
		"home-assistant_v2.db":                  "x",
		"home-assistant.log":                    "x",
		"automations.json":                      "{}",
		"templates.jinja":                       "{{ 1 }}",
		"custom_templates/macros.jinja":         "{{ 1 }}",
		"packages/custom_components/a.yaml":     "x: 1\n",
		"packages/lights.yaml":                  "light: []\n",
		"blueprints/automation/a/motion.yaml":   "blueprint: {}\n",
		"custom_templates/sub/more.jinja":       "{{ 2 }}",
		"custom_templates/secrets_macros.jinja": "{{ 3 }}",
	})
	refused := map[string]string{
		"secrets.yaml":                          hafiles.ReasonSecrets,
		"Secrets.yaml":                          hafiles.ReasonSecrets,
		"secrets-old.yaml":                      hafiles.ReasonSecrets,
		"secret.yaml":                           hafiles.ReasonSecrets,
		"old_secrets.yaml":                      hafiles.ReasonSecrets,
		"esphome/secrets.yaml":                  hafiles.ReasonSecrets,
		"secrets/wifi.yaml":                     hafiles.ReasonSecrets,
		"custom_templates/secrets_macros.jinja": hafiles.ReasonSecrets,
		".storage/auth.yaml":                    hafiles.ReasonHidden,
		".cloud/a.yaml":                         hafiles.ReasonHidden,
		"custom_components/x/manifest.yaml":     hafiles.ReasonCode,
		"python_scripts/a.yaml":                 hafiles.ReasonCode,
		"pyscript/a.yaml":                       hafiles.ReasonCode,
		"www/a.yaml":                            hafiles.ReasonCode,
		"WWW/a.yaml":                            hafiles.ReasonCode,
		"deps/a.yaml":                           hafiles.ReasonCode,
		"tts/a.yaml":                            hafiles.ReasonCode,
		"image/a.yaml":                          hafiles.ReasonCode,
		"backups/a.yaml":                        hafiles.ReasonCode,
		"packages/custom_components/a.yaml":     hafiles.ReasonCode,
		"home-assistant_v2.db":                  hafiles.ReasonKind,
		"home-assistant.log":                    hafiles.ReasonKind,
		"automations.json":                      hafiles.ReasonKind,
		"templates.jinja":                       hafiles.ReasonKind,
	}
	for p, reason := range refused {
		_, err := root.Read(t.Context(), p)
		refusedFor(t, err, reason)
	}
	for _, p := range []string{"configuration.yaml", "packages/lights.yaml", "blueprints/automation/a/motion.yaml", "custom_templates/macros.jinja", "custom_templates/sub/more.jinja"} {
		if f, err := root.Read(t.Context(), p); err != nil || len(f.Data) == 0 {
			t.Errorf("%s: not read: %v", p, err)
		}
	}
	for _, folder := range []string{".storage", "www", "secrets", "deps"} {
		_, err := root.List(folder)
		refusedFor(t, err, "")
	}
}

// G1, the listing: what the floor hides is counted, never named.
func TestAListingNamesOnlyWhatTheFloorAdmits(t *testing.T) {
	t.Parallel()
	dir, root := tree(t, map[string]string{
		"configuration.yaml":   "a: 1\n",
		"secrets.yaml":         "pw: x\n",
		".storage/core.config": "{}",
		"www/a.js":             "x",
		"home-assistant.log":   "x",
		"packages/l.yaml":      "a: 1\n",
	})
	if err := os.Symlink("configuration.yaml", filepath.Join(dir, "link.yaml")); err != nil {
		t.Fatal(err)
	}
	l, err := root.List("")
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(l.Entries))
	for _, e := range l.Entries {
		names = append(names, e.Name)
	}
	if strings.Join(names, ",") != "configuration.yaml,packages" || l.Hidden != 5 {
		t.Fatalf("listed %v with %d hidden, want configuration.yaml,packages with 5 hidden", names, l.Hidden)
	}
	if !l.Entries[1].Folder || l.Entries[0].Folder || l.Entries[0].Size != 5 {
		t.Fatalf("entries are not told apart: %+v", l.Entries)
	}
}

// G2: a path that leaves the mount is refused, by its shape or by the
// root; the control is the same file reached by a plain path.
func TestAPathThatLeavesTheMountIsRefused(t *testing.T) {
	t.Parallel()
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "o.yaml"), []byte("pw: x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	dir, root := tree(t, map[string]string{"a/b.yaml": "a: 1\n"})
	if err := os.Symlink(outside, filepath.Join(dir, "out")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "o.yaml"), filepath.Join(dir, "o.yaml")); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"../o.yaml", "a/../../o.yaml", "/etc/o.yaml", "a//b.yaml", "./a/b.yaml", "a/./b.yaml", `a\b.yaml`, ""} {
		_, err := root.Read(t.Context(), p)
		refusedFor(t, err, hafiles.ReasonShape)
	}
	for _, p := range []string{"out/o.yaml", "o.yaml"} {
		_, err := root.Read(t.Context(), p)
		refusedFor(t, err, hafiles.ReasonLink)
	}
	_, err := root.List("out")
	refusedFor(t, err, hafiles.ReasonLink)
	if _, err := root.Read(t.Context(), "a/b.yaml"); err != nil {
		t.Fatalf("the control is not read: %v", err)
	}
}

// G3: a link inside the mount, and a second name of a file, are refused;
// the control is the file under its one name before the hard link.
func TestALinkToSecretsUnderAnotherNameIsRefused(t *testing.T) {
	t.Parallel()
	dir, root := tree(t, map[string]string{"secrets.yaml": "pw: hunter2\n", "plain.yaml": "a: 1\n"})
	if _, err := root.Read(t.Context(), "plain.yaml"); err != nil {
		t.Fatalf("the control is not read: %v", err)
	}
	if err := os.Symlink("secrets.yaml", filepath.Join(dir, "soft.yaml")); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(filepath.Join(dir, "secrets.yaml"), filepath.Join(dir, "hard.yaml")); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(filepath.Join(dir, "plain.yaml"), filepath.Join(dir, "plain2.yaml")); err != nil {
		t.Fatal(err)
	}
	_, err := root.Read(t.Context(), "soft.yaml")
	refusedFor(t, err, hafiles.ReasonLink)
	_, err = root.Read(t.Context(), "hard.yaml")
	refusedFor(t, err, hafiles.ReasonNames)
	_, err = root.Read(t.Context(), "plain.yaml")
	refusedFor(t, err, hafiles.ReasonNames)
	l, err := root.List("")
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Entries) != 0 {
		t.Fatalf("a link or a second name is listed: %+v", l.Entries)
	}
}

// G11: a file over the bound, or one that is not text, is refused, never
// cut; the control is a file of exactly the bound.
func TestALargeOrBinaryFileIsRefusedNotCut(t *testing.T) {
	t.Parallel()
	_, root := tree(t, map[string]string{
		"big.yaml":   strings.Repeat("a", hafiles.MaxSize+1),
		"edge.yaml":  strings.Repeat("a", hafiles.MaxSize),
		"nul.yaml":   "a: \x00\n",
		"latin.yaml": "a: \xe9\n",
	})
	_, err := root.Read(t.Context(), "big.yaml")
	var tl *hafiles.TooLarge
	if !errors.As(err, &tl) || tl.Size != hafiles.MaxSize+1 || !errors.Is(err, hafiles.ErrRefused) {
		t.Fatalf("a large file is not refused with its size: %v", err)
	}
	for _, p := range []string{"nul.yaml", "latin.yaml"} {
		_, err := root.Read(t.Context(), p)
		refusedFor(t, err, hafiles.ReasonText)
	}
	if f, err := root.Read(t.Context(), "edge.yaml"); err != nil || len(f.Data) != hafiles.MaxSize {
		t.Fatalf("a file of the bound is not read whole: %v", err)
	}
}

// A secrets.yaml that includes another file makes every read refuse: the
// included file holds secrets under a name the floor does not know. The
// control is the same tree without the include.
func TestASecretsFileThatIncludesStopsEveryRead(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		where, content string
		refused        bool
	}{
		{"secrets.yaml", "k: v\n", false},
		{"secrets.yaml", "<<: !include priv/creds.yaml\n", true},
		{"sub/secrets.yaml", "k: !include_dir_named creds\n", true},
		{".hidden/secrets.yaml", "# !include x.yaml\n", true},
		{"secrets.yaml", "<<: !%69nclude priv/creds.yaml\n", true},
		{"secrets.yaml", "%TAG !x! !inc\n---\n<<: !x!lude priv/creds.yaml\n", true},
		{"secrets.yaml", "{\"a\":!include priv/creds.yaml}\n", true},
		{"secrets.yaml", "\ufeff!include priv/creds.yaml\n", true},
		{"secrets.yaml", "\ufeff%TAG !x! !inc\n---\n\"a\": 1\n", true},
		{"secrets.yaml", "k: pass!word\nq: \"a!b\"\n", false},
	} {
		_, root := tree(t, map[string]string{tc.where: tc.content, "priv/creds.yaml": "k: hunter2\n", "configuration.yaml": "a: 1\n"})
		for _, p := range []string{"priv/creds.yaml", "configuration.yaml"} {
			_, err := root.Read(t.Context(), p)
			if tc.refused {
				refusedFor(t, err, hafiles.ReasonIncludes)
			} else if err != nil {
				t.Fatalf("%s with %q: %s not read: %v", tc.where, tc.content, p, err)
			}
		}
	}
}

func TestAMissingFileIsNotFound(t *testing.T) {
	t.Parallel()
	_, root := tree(t, map[string]string{"a.yaml": "a: 1\n"})
	if _, err := root.Read(t.Context(), "b.yaml"); !errors.Is(err, hafiles.ErrNotFound) {
		t.Fatalf("got %v", err)
	}
	if _, err := root.List("nothing"); !errors.Is(err, hafiles.ErrNotFound) {
		t.Fatalf("got %v", err)
	}
	if _, err := root.List("a.yaml"); !errors.Is(err, hafiles.ErrRefused) {
		t.Fatalf("a file is listed as a folder: %v", err)
	}
}

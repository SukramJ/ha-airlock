// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package repoguard_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// webDirect is every package web/package.json may name, by section. Lit
// (BSD-3-Clause) is the page's only runtime dependency; esbuild (MIT) and
// TypeScript (Apache-2.0) build and check it and never reach the bundle.
// A new name is a decision: a CHANGELOG entry, its licence checked, its
// notice in THIRD-PARTY-NOTICES.md if it reaches the bundle, then here.
var webDirect = map[string][]string{
	"dependencies":    {"lit"},
	"devDependencies": {"esbuild", "typescript"},
}

// webLocked is every package the lock may install: the direct ones and
// what they pull in. A prefix ends in "/".
var webLocked = []string{
	"lit", "lit-element", "lit-html", "@lit/", "@lit-labs/ssr-dom-shim", "@types/trusted-types",
	"esbuild", "@esbuild/",
	"typescript", "@typescript/",
}

var exactVersion = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

// TestWebDependenciesAreTheAllowedOnes fails when web/package.json names
// a package outside the allow-list, pins a version loosely, declares a
// section that installs more, or runs a script when it is installed; and
// when the lock installs a package outside the allow-list.
func TestWebDependenciesAreTheAllowedOnes(t *testing.T) {
	t.Parallel()
	web := filepath.Join(moduleRoot(t), "web")

	var manifest map[string]json.RawMessage
	readJSON(t, filepath.Join(web, "package.json"), &manifest)
	for section := range manifest {
		switch section {
		case "optionalDependencies", "peerDependencies", "bundleDependencies", "bundledDependencies", "overrides":
			t.Errorf("web/package.json declares %s", section)
		}
	}
	var scripts map[string]string
	if raw, ok := manifest["scripts"]; ok {
		if err := json.Unmarshal(raw, &scripts); err != nil {
			t.Fatal(err)
		}
	}
	for _, hook := range []string{"preinstall", "install", "postinstall", "prepare", "prepublish", "preprepare", "postprepare"} {
		if _, ok := scripts[hook]; ok {
			t.Errorf("web/package.json runs a %s script", hook)
		}
	}
	for section, allowed := range webDirect {
		var deps map[string]string
		if raw, ok := manifest[section]; ok {
			if err := json.Unmarshal(raw, &deps); err != nil {
				t.Fatal(err)
			}
		}
		for name, version := range deps {
			if !slices.Contains(allowed, name) {
				t.Errorf("web/package.json %s names %s, which is not allowed", section, name)
			}
			if !exactVersion.MatchString(version) {
				t.Errorf("web/package.json %s pins %s at %q, not an exact version", section, name, version)
			}
		}
	}

	var lock struct {
		Packages map[string]json.RawMessage `json:"packages"`
	}
	readJSON(t, filepath.Join(web, "package-lock.json"), &lock)
	if len(lock.Packages) < 2 {
		t.Fatal("web/package-lock.json installs nothing")
	}
	for key := range lock.Packages {
		if key == "" {
			continue
		}
		name, ok := strings.CutPrefix(key, "node_modules/")
		if !ok || strings.Contains(name, "/node_modules/") {
			t.Errorf("web/package-lock.json installs %s outside the top level", key)
			continue
		}
		if !lockedAllowed(name) {
			t.Errorf("web/package-lock.json installs %s, which is not allowed", name)
		}
		var entry struct {
			Resolved  string `json:"resolved"`
			Integrity string `json:"integrity"`
			Link      bool   `json:"link"`
		}
		if err := json.Unmarshal(lock.Packages[key], &entry); err != nil {
			t.Fatalf("web/package-lock.json %s: %v", key, err)
		}
		if entry.Link || !strings.HasPrefix(entry.Resolved, "https://registry.npmjs.org/") {
			t.Errorf("web/package-lock.json fetches %s from %q, not the npm registry", name, entry.Resolved)
		}
		if !strings.HasPrefix(entry.Integrity, "sha512-") {
			t.Errorf("web/package-lock.json has no sha512 integrity for %s", name)
		}
	}
}

func lockedAllowed(name string) bool {
	for _, allowed := range webLocked {
		if name == allowed || (strings.HasSuffix(allowed, "/") && strings.HasPrefix(name, allowed)) {
			return true
		}
	}
	return false
}

// readJSON decodes a JSON file; v is any because it is json.Unmarshal's target.
func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package repoguard_test

import (
	"regexp"
	"strings"
	"testing"
)

var (
	appVersion     = regexp.MustCompile(`(?m)^version: "([^"]+)"$`)
	releaseVersion = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
)

// TestAReleasedVersionHasItsChangelogSection holds main to what the
// store offers: addon/config.yaml names the App's version, which is always
// a release one (ADR 0039), and both changelogs have its section, so the
// store never offers a version whose changes are not written down, nor a
// version a tag could not publish. The release workflow refuses the tag on
// the same ground, after the fact; this refuses the commit before it.
func TestAReleasedVersionHasItsChangelogSection(t *testing.T) {
	t.Parallel()
	m := appVersion.FindStringSubmatch(readRepoFile(t, "addon/config.yaml"))
	if m == nil {
		t.Fatal("addon/config.yaml names no version")
	}
	if !releaseVersion.MatchString(m[1]) {
		t.Fatalf("addon/config.yaml names %s, not a release version: it changes only in a release commit", m[1])
	}
	if !strings.Contains(readRepoFile(t, "CHANGELOG.md"), "\n## ["+m[1]+"]") {
		t.Errorf("addon/config.yaml names the release %s, and CHANGELOG.md has no section ## [%s]", m[1], m[1])
	}
	if !strings.Contains(readRepoFile(t, "addon/CHANGELOG.md"), "\n## "+m[1]+"\n") {
		t.Errorf("addon/config.yaml names the release %s, and addon/CHANGELOG.md has no section ## %s", m[1], m[1])
	}
}

var (
	ciGoVersion    = regexp.MustCompile(`(?m)^ {2}GO_VERSION: "([^"]+)"$`)
	imageGoVersion = regexp.MustCompile(`(?m)^FROM --platform=\$BUILDPLATFORM golang:([0-9.]+)-alpine@sha256:[0-9a-f]{64} AS builder$`)
)

// TestTheImageIsBuiltWithTheGatesGo holds the image's compiler to the one
// the gate tests with (ci.yml's GO_VERSION): a release is the code the
// gate passed, built by the same toolchain. A base image's bump that
// moves one moves both, or fails here.
func TestTheImageIsBuiltWithTheGatesGo(t *testing.T) {
	t.Parallel()
	ci := ciGoVersion.FindStringSubmatch(readRepoFile(t, ".github/workflows/ci.yml"))
	image := imageGoVersion.FindStringSubmatch(readRepoFile(t, "Dockerfile"))
	if ci == nil || image == nil {
		t.Fatalf("no Go version in ci.yml (%v) or no digest-pinned builder in the Dockerfile (%v)", ci, image)
	}
	if ci[1] != image[1] {
		t.Errorf("the image builds with Go %s, the gate tests with %s", image[1], ci[1])
	}
}

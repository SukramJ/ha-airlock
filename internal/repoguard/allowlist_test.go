// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package repoguard_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/hafiles"
)

// rule is one line of apparmor.txt that grants or denies, with the
// profile it stands in: "" for the server's, the name of a nested one
// otherwise.
type rule struct {
	profile, text string
}

var nestedProfile = regexp.MustCompile(`^\s+profile (\S+) `)

// includes are the only files the profile pulls in: AppArmor's global
// variables and its base abstraction, which every profile of Docker's and
// the Supervisor's own holds. Anything else included would grant what no
// guard here reads.
var includes = []string{"#include <tunables/global>", "#include <abstractions/base>"}

// ruleForms is the grammar the guards read: a rule of another form, or on
// two lines, or two on one, fails the parse rather than passing a guard
// unread.
var ruleForms = []*regexp.Regexp{
	pathRule,
	capabilityRule,
	regexp.MustCompile(`^network (inet|inet6|unix) (stream|dgram),$`),
	regexp.MustCompile(`^signal \([a-z,]+\)( peer=\S+)?,$`),
	regexp.MustCompile(`^ptrace \([a-z,]+\) peer=\S+,$`),
	regexp.MustCompile(`^deny (mount|umount|network),$`),
	regexp.MustCompile(`^deny [/@]\S* [rwaklmx]+,$`),
}

// profileLines returns every rule of apparmor.txt, without comments,
// includes and the profile lines themselves, and fails on any line the
// grammar above does not know.
func profileLines(t *testing.T) []rule {
	t.Helper()
	var out []rule
	nested := ""
	for line := range strings.Lines(readRepoFile(t, "addon/apparmor.txt")) {
		text, _, _ := strings.Cut(line, "#")
		text = strings.TrimSpace(text)
		switch {
		case strings.HasPrefix(strings.TrimSpace(line), "#include") || strings.HasPrefix(strings.TrimSpace(line), "include"):
			if !slices.Contains(includes, strings.TrimSpace(line)) {
				t.Errorf("apparmor.txt includes %q: only %v", strings.TrimSpace(line), includes)
			}
		case text == "" || strings.HasPrefix(line, "profile "):
		case nestedProfile.MatchString(line):
			nested = nestedProfile.FindStringSubmatch(line)[1]
		case text == "}":
			nested = ""
		default:
			if !slices.ContainsFunc(ruleForms, func(form *regexp.Regexp) bool { return form.MatchString(text) }) {
				t.Errorf("apparmor.txt holds a rule of a form the guards do not read: %q", text)
				continue
			}
			out = append(out, rule{profile: nested, text: text})
		}
	}
	return out
}

// TestAppArmorProfileHoldsOnlyRulesTheGuardsRead fails on a rule of a form
// the guards below do not parse, so that none of them passes it unread.
func TestAppArmorProfileHoldsOnlyRulesTheGuardsRead(t *testing.T) {
	t.Parallel()
	if len(profileLines(t)) == 0 {
		t.Fatal("apparmor.txt holds no rule")
	}
}

// pathRule matches a file rule that grants: a path, its permissions, and
// a transition where it has one.
var pathRule = regexp.MustCompile(`^(?:owner )?([/@][^\s"]*) ([rwaklmixpcuPCU]+)( -> [a-z_]+)?,$`)

// TestAppArmorProfileHasNoBlanketRule holds the profile to an allow-list
// (ADR 0038): no rule grants every file, every capability, every network
// family, or a mount, as Docker's default does.
// It reads the file's lines itself, not profileLines, whose grammar
// would drop them first.
func TestAppArmorProfileHasNoBlanketRule(t *testing.T) {
	t.Parallel()
	for line := range strings.Lines(readRepoFile(t, "addon/apparmor.txt")) {
		text, _, _ := strings.Cut(line, "#")
		switch text = strings.TrimSpace(text); text {
		case "file,", "capability,", "network,", "mount,", "umount,", "pivot_root,", "change_profile,":
			t.Errorf("apparmor.txt grants %q: the profile is an allow-list", text)
		}
	}
}

// TestAppArmorProfileGivesExecOnlyToTheHelper holds the server's profile
// to one program executed: the helper, in its own profile (ADR 0021,
// ADR 0038). A file the server wrote, or anything else, is not executed.
func TestAppArmorProfileGivesExecOnlyToTheHelper(t *testing.T) {
	t.Parallel()
	for _, r := range profileLines(t) {
		m := pathRule.FindStringSubmatch(r.text)
		if len(m) < 3 || !strings.ContainsAny(m[2], "xX") {
			continue
		}
		if r.profile != "" || r.text != hafiles.HelperPath+" cx -> secrets_scan," {
			t.Errorf("apparmor.txt lets %q execute: %s", cmpProfile(r.profile), r.text)
		}
	}
}

// written are the paths the server's profile may write: its data folder,
// and the Supervisor's socket folder, which a connect to the socket
// needs written.
var written = []string{"/data/**", "/run/supervisor/{api,core}/{,**}"}

// TestAppArmorProfileWritesOnlyTheDataFolder holds the server's profile
// to one folder it writes (ADR 0038); the helper's writes nothing but
// /dev/null.
func TestAppArmorProfileWritesOnlyTheDataFolder(t *testing.T) {
	t.Parallel()
	for _, r := range profileLines(t) {
		m := pathRule.FindStringSubmatch(r.text)
		if len(m) < 3 || !strings.ContainsAny(m[2], "wa") {
			continue
		}
		allowed := (r.profile == "" && slices.Contains(written, m[1])) || (r.profile == "secrets_scan" && m[1] == "/dev/null")
		if !allowed {
			t.Errorf("apparmor.txt lets %q write %s", cmpProfile(r.profile), m[1])
		}
	}
}

// capabilities are the only ones each profile holds: the server reads
// past a file's mode, as root did under Docker's default, and the helper
// reads past it as well (ADR 0021, ADR 0038). No other capability, so no
// chown, no raw socket, no device node.
var capabilities = map[string][]string{
	"":             {"dac_override"},
	"secrets_scan": {"dac_override", "dac_read_search"},
}

var capabilityRule = regexp.MustCompile(`^capability\s+(.+),$`)

// TestAppArmorProfileHoldsOnlyTheCapabilitiesItWasMeasuredToNeed holds
// each profile to its capabilities above, and no profile beside them to
// any (ADR 0038).
func TestAppArmorProfileHoldsOnlyTheCapabilitiesItWasMeasuredToNeed(t *testing.T) {
	t.Parallel()
	got := map[string][]string{}
	for _, r := range profileLines(t) {
		if m := capabilityRule.FindStringSubmatch(r.text); m != nil {
			got[r.profile] = append(got[r.profile], strings.Fields(m[1])...)
		}
	}
	for profile, want := range capabilities {
		slices.Sort(got[profile])
		if !slices.Equal(got[profile], want) {
			t.Errorf("%q holds the capabilities %v, want %v", cmpProfile(profile), got[profile], want)
		}
	}
	for profile := range got {
		if _, ok := capabilities[profile]; !ok {
			t.Errorf("%q holds capabilities %v", profile, got[profile])
		}
	}
}

func cmpProfile(p string) string {
	if p == "" {
		return "the server's profile"
	}
	return p
}

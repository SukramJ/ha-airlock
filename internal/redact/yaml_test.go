// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package redact_test

import (
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/redact"
)

// G10: a value under a sensitive key goes, and so does the block beneath
// it; a secret's reference stays; what is not sensitive is untouched.
func TestYAMLRedactionRemovesAValueAndItsBlockAndKeepsASecretReference(t *testing.T) {
	t.Parallel()
	in := strings.Join([]string{
		"homeassistant:",
		"  name: Home",
		"  latitude: 52.52",
		"  longitude: 13.40",
		"  elevation: 34",
		"mqtt:",
		"  broker: core-mosquitto",
		"  username: ha",
		"  password: hunter2",
		"  api_password: !secret mqtt_pw",
		"rest:",
		"  - resource: http://x",
		"    token: |",
		"      line-one-of-a-token",
		"      line-two-of-a-token",
		"    method: GET",
		"alarm_control_panel:",
		"  - platform: manual",
		"    code: 1234",
		"    code_arm_required: false",
		"    barcode_format: ean",
		"lock: {name: door, pin: 9876}",
		"\"private_key\":",
		"- aaaa",
		"- bbbb",
		"next: 1",
		"key: !env_var MY_KEY defaultvalue",
		"other_key: !env_var MY_KEY",
		"# the old password: hunter3",
	}, "\n")
	out, n := redact.YAML(in)
	for _, gone := range []string{"52.52", "13.40", "34", "username: ha", "hunter2", "line-one", "line-two", "1234", "9876", "aaaa", "bbbb", "defaultvalue", "hunter3"} {
		if strings.Contains(out, gone) {
			t.Errorf("%q is left:\n%s", gone, out)
		}
	}
	for _, kept := range []string{
		"  name: Home", "  broker: core-mosquitto", "  api_password: !secret mqtt_pw", "    method: GET",
		"    code_arm_required: [redacted]", "    barcode_format: ean", "next: 1", "key: !env_var MY_KEY [redacted]",
		"other_key: !env_var MY_KEY", "    token: [redacted]", "lock: {name: door, pin: [redacted]}",
	} {
		if !strings.Contains(out, kept) {
			t.Errorf("%q is not in the result:\n%s", kept, out)
		}
	}
	// What YAML left passes String unchanged: a removed value and a
	// reference are not removed again.
	if again, more := redact.String(out); more != 0 || again != out {
		t.Errorf("String removed %d more:\n%s", more, again)
	}
	if n != 15 {
		t.Errorf("%d redactions, want 15:\n%s", n, out)
	}
	clean, none := redact.YAML("light:\n  - platform: group\n    entities: [light.a]\n")
	if none != 0 || clean != "light:\n  - platform: group\n    entities: [light.a]\n" {
		t.Fatalf("a file without anything sensitive changed (%d):\n%s", none, clean)
	}
}

// String keeps only a value that is exactly a mark or a reference: the
// part of a value beside a mark still goes.
func TestStringKeepsOnlyAWholeMarkOrReference(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"password: [redacted]":        "password: [redacted]",
		"api_password: !secret":       "api_password: !secret",
		"token=prefix[redacted]":      "[redacted]",
		"password: hunter2":           "[redacted]",
		"password=\"!secretive\" end": "[redacted]\" end",
		"password=hunter2:[redacted]": "[redacted]",
	} {
		if got, _ := redact.String(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

// What a line scanner could miss: a comment that ends a block early, a
// value that runs on to lines not indented deeper, a nested or quoted
// flow value, a commented-out entry, and the short words of a password.
// Each case states what must go and what must stay.
func TestYAMLRedactionHidesWhatRunsOnPastItsLine(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in         string
		gone, kept []string
	}{
		{"rest:\n  auth:\n# was basic\n    user: bob\n    pass: X1\nnext: 1", []string{"bob", "X1", "was basic"}, []string{"next: 1", "rest:"}},
		{"api_keys:\n# old\n- k1secret\n- k2secret\nnext: 1", []string{"k1secret", "k2secret"}, []string{"next: 1"}},
		{"password: \"abc\ndef\"\nnext: 1", []string{"abc", "def"}, []string{"next: 1"}},
		{"password: 'it''s\nmore'\nnext: 1", []string{"it''s", "more"}, []string{"next: 1"}},
		{"api_keys: [\nk1secret,\nk2secret]\nnext: 1", []string{"k1secret", "k2secret"}, []string{"next: 1"}},
		{"mqtt: {host: x, password:\n  hunter2}\nnext: 1", []string{"hunter2"}, []string{"next: 1", "host: x"}},
		{"a: {b: {pin: 1234}}", []string{"1234"}, []string{"a: {b: {pin: [redacted]}}"}},
		{"a: {password: \"ab,cd\", host: y}", []string{"ab", "cd"}, []string{"host: y"}},
		{"#   latitude: 52.52\n# code: 1234\n# a plain remark", []string{"52.52", "1234"}, []string{"# a plain remark", "#   latitude: [redacted]"}},
		{"pass: x1\npassphrase: x2\nwifi_pwd: x3\nwpa_psk: x4", []string{"x1", "x2", "x3", "x4"}, nil},
		{"a: [1,\n2]\nb: 3", nil, []string{"a: [1,", "2]", "b: 3"}},
	}
	for _, c := range cases {
		out, _ := redact.YAML(c.in)
		for _, g := range c.gone {
			if strings.Contains(out, g) {
				t.Errorf("%q: %q is left:\n%s", c.in, g, out)
			}
		}
		for _, k := range c.kept {
			if !strings.Contains(out, k) {
				t.Errorf("%q: %q is not in the result:\n%s", c.in, k, out)
			}
		}
	}
}

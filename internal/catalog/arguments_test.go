// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog

import (
	"encoding/json"
	"strings"
	"testing"
)

// A tool's own decoder reads a field under its exact name and once, also
// where the gate did not look first.
func TestDecodeArgsTakesAFieldUnderItsExactNameAndOnce(t *testing.T) {
	t.Parallel()
	for args, want := range map[string]string{
		`{"app":"a"}`:                "",
		`{}`:                         "",
		` null `:                     "",
		``:                           "",
		`{"App":"a"}`:                `unknown field "App"`,
		`{"app":"a","APP":"b"}`:      `unknown field "APP"`,
		`{"app":"a","app":"b"}`:      `"app" occurs twice`,
		`{"app":"a"}{"app":"b"}`:     "more than one JSON value",
		`["app"]`:                    "not a JSON object",
		`{"app":"a","\u0061pp":"b"}`: `"app" occurs twice`,
		`{"app":`:                    "invalid arguments",
		`{"` + strings.Repeat("ä", 4096) + `":1}`: `(8192 bytes)`,
	} {
		var in struct {
			App string `json:"app"`
		}
		err := decodeArgs(json.RawMessage(args), &in)
		if (want == "") != (err == nil) || err != nil && (!strings.Contains(err.Error(), want) || len(err.Error()) > 200) {
			t.Errorf("%.40s: %v, want %q", args, err, want)
		}
	}
}

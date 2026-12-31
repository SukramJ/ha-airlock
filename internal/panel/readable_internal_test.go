// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"encoding/json"
	"reflect"
	"testing"
)

// What the owner approves reads as text, however the client wrote it: an
// escaped letter is the letter, and what cannot be seen stays an escape.
// The result is the same JSON.
func TestAnEscapedTextIsShownReadable(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		`"Gr\u00f6\u00dfe \u003c 5"`:           `"Größe < 5"`,
		`{"m":"\u0048i \ud83d\udd27"}`:         `{"m":"Hi 🔧"}`,
		`"a\u202eb\u200b\u000a\n\u2028\ufe0f"`: `"a\u202eb\u200b\u000a\n\u2028\ufe0f"`,
		`"a\u0022b\u005cc \\u0041 \\\u0041"`:   `"a\u0022b\u005cc \\u0041 \\A"`,
		`"\ud83d x \udd27"`:                    `"\ud83d x \udd27"`,
		`"ö plain"`:                            `"ö plain"`,
	} {
		got := string(readable(json.RawMessage(in)))
		if got != want {
			t.Errorf("%s is shown as %s, want %s", in, got, want)
		}
		var a, b any
		if json.Unmarshal([]byte(in), &a) != nil || json.Unmarshal([]byte(got), &b) != nil || !reflect.DeepEqual(a, b) {
			t.Errorf("%s and %s are not the same JSON", in, got)
		}
	}
}

// A character that is not seen, or that turns the text around it, is shown
// as its escape also where the text holds it as itself, so that no alias
// can change the order the owner reads. The result is the same JSON.
func TestWhatIsNotSeenIsShownAsItsEscape(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"{\"alias\":\"a\u202eb\",\n \"x\": 1}":   `{"alias":"a\u202eb",` + "\n" + ` "x": 1}`,
		"\"\u2066a\u2069 \u200b \u00ad \ufeff\"": `"\u2066a\u2069 \u200b \u00ad \ufeff"`,
		"\"k\u202e\\u00fc\"":                     `"k\u202eü"`,
		"\"tag \U000e0041\"":                     `"tag \udb40\udc41"`,
		"\"\u007f\u0085\u2028\"":                 `"\u007f\u0085\u2028"`,
		"\"broken \xff\"":                        `"broken \ufffd"`,
		"\"Größe 🔧 שלום\"":                       `"Größe 🔧 שלום"`,
		"\"☀\ufe0f 1\ufe0f\u20e3 👩\u200d🔧\"":     "\"☀\ufe0f 1\ufe0f\u20e3 👩\u200d🔧\"",
		"\"☀\ufe0f\ufe0f a\ufe0f a\u200db\"":     "\"☀\ufe0f" + `\ufe0f a\ufe0f a\u200db"`,
		"{\"\u200fkey\":[\"\u061c\"]}":           `{"\u200fkey":["\u061c"]}`,
	} {
		got := string(readable(json.RawMessage(in)))
		if got != want {
			t.Errorf("%q is shown as %s, want %s", in, got, want)
		}
		var a, b any
		if json.Unmarshal([]byte(in), &a) != nil || json.Unmarshal([]byte(got), &b) != nil || !reflect.DeepEqual(a, b) {
			t.Errorf("%q and %s are not the same JSON", in, got)
		}
	}
}

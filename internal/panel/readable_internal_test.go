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

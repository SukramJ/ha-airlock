// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/redact"
)

// What stands in a result for a removed value is no value: a client that
// reads an object and writes it back would put it in the value's place. The
// control is the same call with an ordinary text.
func TestNoWriteTakesTheMarkOfARemovedValueForAValue(t *testing.T) {
	t.Parallel()
	cases := append(textCases[:len(textCases):len(textCases)], struct {
		tool, args string
		home       func() catalog.Core
	}{"scene_create", `{"name":"x","entities":{"input_text.a":{"state":"TEXT"}}}`, func() catalog.Core { return newSceneHome() }})
	for _, c := range cases {
		tool, _ := catalog.Lookup(c.tool)
		for text, taken := range map[string]bool{"a text": true, redact.Mark: false, "to " + redact.Mark + " now": false} {
			_, err := tool.Plan(context.Background(), c.home(), json.RawMessage(strings.ReplaceAll(c.args, "TEXT", text)))
			if (err == nil) != taken {
				t.Errorf("%s %q: %v", c.tool, text, err)
			}
		}
	}
}

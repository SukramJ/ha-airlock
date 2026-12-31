// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package content_test

import (
	"encoding/json"
	"runtime"
	"strings"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/approval"
	"github.com/SukramJ/ha-airlock/internal/content"
)

// checks are every way a configuration is read whole, each with a
// configuration of its kind that holds %s at a place of any shape.
var checks = map[string]struct {
	around string
	read   func(json.RawMessage) *content.Refusal
}{
	"scene":      {`{"name":"x","entities":{"light.a":{"state":"on","x":%s}}}`, refusalOf(content.Scene)},
	"script":     {`{"alias":"x","sequence":[%s]}`, refusalOf(content.Script)},
	"automation": {`{"alias":"x","triggers":[],"actions":[%s]}`, refusalOf(content.Automation)},
	"dashboard": {`{"views":[%s]}`, func(raw json.RawMessage) *content.Refusal {
		_, _, r := content.DashboardConfig(raw)
		return r
	}},
	"stored dashboard": {`{"views":[%s]}`, refusalOf(content.Dashboard)},
}

func refusalOf(read func(json.RawMessage) (content.Named, *content.Refusal)) func(json.RawMessage) *content.Refusal {
	return func(raw json.RawMessage) *content.Refusal {
		_, r := read(raw)
		return r
	}
}

func nested(around string, levels int, text string) json.RawMessage {
	return json.RawMessage(strings.Replace(around, "%s", strings.Repeat("[", levels)+`"`+text+`"`+strings.Repeat("]", levels), 1))
}

// What reading a configuration costs grows with its size, not with its size
// times its depth, and one deeper than Home Assistant can give out is
// refused. It does not run beside other tests: it counts what is allocated.
func TestADeeplyNestedConfigurationIsNotCopiedPerLevel(t *testing.T) {
	for name, check := range checks {
		for _, levels := range []int{200, 900} {
			raw := nested(check.around, levels, strings.Repeat("x", 1<<20))
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			r := check.read(raw)
			runtime.ReadMemStats(&after)
			if levels > 254 && (r == nil || !strings.Contains(r.Reason, "nested deeper than 254 levels")) {
				t.Errorf("%s nested %d levels: %v", name, levels, r)
			}
			if got := (after.TotalAlloc - before.TotalAlloc) / uint64(len(raw)); got > 30 {
				t.Errorf("%s nested %d levels: %d times its size was allocated", name, levels, got)
			}
		}
	}
}

// The deepest configuration Home Assistant gives out is still read.
func TestAConfigurationAsDeepAsHomeAssistantGivesIsRead(t *testing.T) {
	t.Parallel()
	step := `{"action":"light.turn_on","target":{"entity_id":"light.a"}}`
	// A step inside a parallel or a sequence stands two levels deeper; the
	// step itself takes two, the script and its sequence two.
	script := func(steps int) json.RawMessage {
		return json.RawMessage(`{"alias":"x","sequence":[` + strings.Repeat(`{"sequence":[`, steps) + step + strings.Repeat(`]}`, steps) + `]}`)
	}
	if named, r := content.Script(script(125)); r != nil || len(named.Control) != 1 {
		t.Errorf("a script 254 levels deep: %v, %v", named.Control, r)
	}
	if _, r := content.Script(script(126)); r == nil || !strings.Contains(r.Reason, "nested deeper") {
		t.Errorf("a script 256 levels deep: %v", r)
	}
}

// The Never list is found at any depth: no bound ends the search for it.
func TestTheNeverListIsFoundBelowTheDepthBound(t *testing.T) {
	t.Parallel()
	if _, service := content.NeverIn(nested(`{"sequence":[%s]}`, 900, "hassio.host_reboot")); service != "hassio.host_reboot" {
		t.Errorf("found %q", service)
	}
}

// What the owner could be shown is not refused for its size, however it is
// written; white space does not count.
func TestTheSizeBoundLetsThroughWhatTheOwnerCanBeShown(t *testing.T) {
	t.Parallel()
	if content.MaxClientBytes < 6*approval.MaxDifferenceBytes {
		t.Fatal("a configuration written in escapes could be shown and is refused")
	}
	inner := strings.Repeat(`\u0061`, approval.MaxDifferenceBytes-100)
	raw := json.RawMessage(`{"views": ` + strings.Repeat(" ", 1<<20) + `["` + inner + `"]}`)
	if r := content.ClientSize(raw); r != nil {
		t.Errorf("refused: %v", r)
	}
	if r := content.ClientSize(json.RawMessage(`["` + strings.Repeat("x", content.MaxClientBytes) + `"]`)); r == nil {
		t.Error("a configuration over the bound was accepted")
	}
}

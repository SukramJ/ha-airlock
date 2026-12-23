// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package catalog_test

import (
	"slices"
	"testing"

	"github.com/SukramJ/ha-airlock/internal/catalog"
)

// The tools that clean what they read inside their handler, through
// redact.CheckConfig, redact.LogText, redact.StrictText or redact.LogLines, declare it, so
// that the audit counts their cleaning (catalog.Tool.Cleans); no other
// tool does, none without a Handler and none whose result the gate
// filters. A new tool that cleans itself joins this list in the same
// change. Reviewed: the list is not derived from the handlers.
func TestTheToolsThatCleanThemselvesDeclareIt(t *testing.T) {
	t.Parallel()
	want := []string{"app_log_read", "config_check", "config_entries_list", "repairs_list_issues", "supervisor_log_read", "system_log_list", "trace_get", "trace_list"}
	var got []string
	for _, tool := range catalog.All() {
		if tool.Cleans {
			got = append(got, tool.Name)
			if tool.Handler == nil {
				t.Errorf("%s declares Cleans without a Handler", tool.Name)
			}
			// The gate reads the count from the result as the tool
			// returns it: no list filter may reshape it first.
			if tool.Subjects.Source == catalog.SourceListed {
				t.Errorf("%s declares Cleans and lists its subjects", tool.Name)
			}
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("tools that declare Cleans: %v, want %v", got, want)
	}
}

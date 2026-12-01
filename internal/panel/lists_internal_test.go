// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"fmt"
	"testing"
)

// A facet answers at most facetMax values, the most frequent first: a
// client that sends many tool names it invents cannot grow every answer of
// the audit list without bound.
func TestAFacetAnswersItsMostFrequentValuesOnly(t *testing.T) {
	t.Parallel()
	counts := map[string]int{"common": 1000}
	for i := range 3 * facetMax {
		counts[fmt.Sprintf("invented_%03d", i)] = 1
	}
	got := facetValues(counts, nil)
	if len(got) != facetMax || got[0].Value != "common" {
		t.Fatalf("%d values, first %+v; want %d, the most frequent first", len(got), got[0], facetMax)
	}
}

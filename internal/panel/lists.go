// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"cmp"
	"net/url"
	"slices"
)

// facetValue is one value of a facet and the number of items that carry it
// among those the other parts of the filter select. Name is what Home
// Assistant calls the value, where the value is an id that has a name.
type facetValue struct {
	Value string `json:"value"`
	Name  string `json:"name,omitempty"`
	Count int    `json:"count"`
}

// list is the one shape every list of the page answers in: the items of
// the page, how many the filter selects in the whole list, the cursor of
// the next page (empty on the last), and the facets with their counts over
// the whole list.
type list[T any] struct {
	Items  []T                     `json:"items"`
	Total  int                     `json:"total"`
	Next   string                  `json:"next,omitempty"`
	Facets map[string][]facetValue `json:"facets"`
}

// facetValues orders a facet's counts for showing: the most frequent
// first, then by value.
func facetValues(counts map[string]int, name func(string) string) []facetValue {
	out := make([]facetValue, 0, len(counts))
	for v, n := range counts {
		fv := facetValue{Value: v, Count: n}
		if name != nil {
			fv.Name = name(v)
		}
		out = append(out, fv)
	}
	slices.SortFunc(out, func(a, b facetValue) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Value, b.Value))
	})
	return out
}

// selected returns the values a list request selects for a facet: the
// parameter repeated, empty values left out.
func selected(query url.Values, name string) []string {
	var out []string
	for _, v := range query[name] {
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}

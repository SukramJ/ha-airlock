// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"cmp"
	"net/url"
	"slices"
	"strings"
)

// pageMax bounds the limit a request to any list may name.
const pageMax = 200

// facetValue is one value of a facet and the number of items that carry it
// among those the other parts of the filter select. Name is what Home
// Assistant calls the value, where the value is an id that has a name, or
// the value as it is shown, where it holds what cannot be seen.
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
	// FacetsCut says of each facet that holds more values than it answers
	// how many it left out: the search finds what they select.
	FacetsCut map[string]int `json:"facets_cut,omitempty"`
}

// facetMax bounds the values one facet answers: a client can name any tool,
// and every name it sends is recorded, so the values of a facet are not
// bounded by the catalogue.
const facetMax = 100

// setFacet puts a facet's counts into the list.
func (l *list[T]) setFacet(facet string, counts map[string]int, name func(string) string) {
	values, left := facetValues(counts, name)
	l.Facets[facet] = values
	if left > 0 {
		if l.FacetsCut == nil {
			l.FacetsCut = map[string]int{}
		}
		l.FacetsCut[facet] = left
	}
}

// facetValues orders a facet's counts for showing: the most frequent
// first, then by value; at most facetMax of them. Left is how many it left
// out.
func facetValues(counts map[string]int, name func(string) string) (values []facetValue, left int) {
	out := make([]facetValue, 0, len(counts))
	for v, n := range counts {
		fv := facetValue{Value: v, Count: n}
		if name != nil {
			fv.Name = legible(name(v))
		}
		if shown := legible(v); fv.Name == "" && shown != v {
			fv.Name = shown
		}
		out = append(out, fv)
	}
	slices.SortFunc(out, func(a, b facetValue) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Value, b.Value))
	})
	n := min(len(out), facetMax)
	return out[:n], len(out) - n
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

// lister cuts a list the server holds whole into the page's list shape:
// it selects the items by facet and text, counts every facet over the
// whole list, each leaving out its own selection as the audit log's
// facets do, and cuts the page after the item a cursor names.
type lister[T any] struct {
	// facets are the facet names, in the order they are shown.
	facets []string
	// values returns the item's values for a facet; empty values are not
	// counted.
	values func(item *T, facet string) []string
	// text returns what the search reads of the item.
	text func(item *T) []string
	// key names the item for the cursor.
	key func(item *T) string
	// name returns what a facet value is called, or "" (may be nil).
	name func(facet, value string) string
}

// cut answers the query over items, in their order. A cursor that names no
// selected item answers false.
func (l lister[T]) cut(items []T, query url.Values, limit int) (list[T], bool) {
	chosen := make(map[string][]string, len(l.facets))
	for _, f := range l.facets {
		chosen[f] = selected(query, f)
	}
	// The items hold their texts as they are shown.
	q := strings.ToLower(legible(query.Get("q")))
	counts := make(map[string]map[string]int, len(l.facets))
	for _, f := range l.facets {
		counts[f] = map[string]int{}
	}
	matched := make([]*T, 0, len(items))
	for i := range items {
		item := &items[i]
		if q != "" && !slices.ContainsFunc(l.text(item), func(s string) bool { return strings.Contains(strings.ToLower(s), q) }) {
			continue
		}
		missed, miss := 0, ""
		for _, f := range l.facets {
			if want := chosen[f]; len(want) > 0 && !slices.ContainsFunc(l.values(item, f), func(v string) bool { return slices.Contains(want, v) }) {
				missed++
				miss = f
			}
		}
		if missed > 1 {
			continue
		}
		for _, f := range l.facets {
			if missed == 1 && f != miss {
				continue
			}
			for _, v := range l.values(item, f) {
				if v != "" {
					counts[f][v]++
				}
			}
		}
		if missed == 0 {
			matched = append(matched, item)
		}
	}
	start := 0
	if after := query.Get("after"); after != "" {
		i := slices.IndexFunc(matched, func(item *T) bool { return l.key(item) == after })
		if i < 0 {
			return list[T]{}, false
		}
		start = i + 1
	}
	end := min(start+limit, len(matched))
	out := list[T]{Items: make([]T, 0, end-start), Total: len(matched), Facets: make(map[string][]facetValue, len(l.facets))}
	for _, item := range matched[start:end] {
		out.Items = append(out.Items, *item)
	}
	if end < len(matched) && end > start {
		out.Next = l.key(matched[end-1])
	}
	for _, f := range l.facets {
		var name func(string) string
		if l.name != nil {
			name = func(v string) string { return l.name(f, v) }
		}
		out.setFacet(f, counts[f], name)
	}
	return out, true
}

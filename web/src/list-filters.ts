// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import type { Facet } from "./components/airlock-list.js";

// The list takes every parameter of its address it does not own as a
// filter, whether or not it offers a facet for it, and every one of them
// narrows what the server answers. A filter without a chip would narrow
// the list invisibly and could only be removed with all the others, so
// every selected value is shown: a facet's under the facet's label, a
// value the host names under the host's label, any other one raw. This
// module draws nothing, so the rule is tested without a document.

// A choice is a filter the host sets other than through a facet (a link
// of the overview) and names for the chip that shows it.
export interface Choice {
  name: string;
  value: string;
  label: string;
}

// A shown filter is one chip: the parameter and value it removes, and
// its text.
export interface ShownFilter {
  name: string;
  value: string;
  label: string;
}

// shownFilters returns one entry per selected value, in the order of
// selected. valueLabel names a facet's value; without it the value is
// shown as it is.
export function shownFilters(
  selected: Map<string, string[]>,
  facets: readonly Facet[],
  choices: readonly Choice[],
  valueLabel: (name: string, value: string) => string = (_name, value) => value,
): ShownFilter[] {
  const out: ShownFilter[] = [];
  for (const [name, values] of selected) {
    const facet = facets.find((f) => f.name === name);
    for (const value of values) {
      let label: string;
      if (facet !== undefined) {
        label = `${facet.label}: ${valueLabel(name, value)}`;
      } else {
        label = choices.find((c) => c.name === name && c.value === value)?.label ?? `${name}: ${value}`;
      }
      out.push({ name, value, label });
    }
  }
  return out;
}

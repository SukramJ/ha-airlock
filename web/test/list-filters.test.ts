// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Which chips the list draws over its items: every filter its address
// holds gets one, so none narrows the list unseen.

import assert from "node:assert/strict";
import { test } from "node:test";

import { shownFilters } from "../src/list-filters.ts";

test("every filter the list holds has a chip, a facet's or not", () => {
  const selected = new Map([
    ["decision", ["deny"]],
    ["announcements", ["hide"]],
    ["foo", ["bar"]],
  ]);
  const facets = [{ name: "decision", label: "Decision" }];
  const choices = [{ name: "announcements", value: "hide", label: "Each write once" }];
  const shown = shownFilters(selected, facets, choices, (_name, value) => (value === "deny" ? "denied" : value));
  assert.deepEqual(shown, [
    { name: "decision", value: "deny", label: "Decision: denied" },
    { name: "announcements", value: "hide", label: "Each write once" },
    { name: "foo", value: "bar", label: "foo: bar" },
  ]);
});

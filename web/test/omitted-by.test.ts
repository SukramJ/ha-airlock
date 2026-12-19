// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// How the audit view names why a list left items out (ADR 0036): each
// cause with its count in a fixed order, a cause the page does not know by
// its name, and nothing where the record counts none.

import "./page-lang.ts";

import assert from "node:assert/strict";
import { test } from "node:test";

import type { AuditRecord } from "../src/api.ts";
import { omittedBy } from "../src/labels.ts";

const base: AuditRecord = { seq: 1, time: "2026-12-19T10:00:00Z", hash: "h", event: "tool_call", decision: "filtered", omitted: 3 };

test("each cause is named with its count, in a fixed order", () => {
  assert.equal(omittedBy({ ...base, omitted_by: { secret_state: 2, rules: 1 } }), " (1 by the rules, 2 password)");
});

test("a cause the page does not know is shown by its name", () => {
  assert.equal(omittedBy({ ...base, omitted_by: { later_cause: 3 } }), " (3 later_cause)");
});

test("a record without causes adds nothing", () => {
  assert.equal(omittedBy(base), "");
  assert.equal(omittedBy({ ...base, omitted_by: {} }), "");
});

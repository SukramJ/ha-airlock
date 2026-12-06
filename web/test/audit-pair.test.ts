// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// How the audit view draws the two records of an announced write: an
// announcement is never named with its outcome's words, each side knows
// where it stands, and a record outside any pair is drawn as before.

import "./page-lang.ts";

import assert from "node:assert/strict";
import { test } from "node:test";

import type { AuditRecord } from "../src/api.ts";
import { eventLabel, pairState, recordLabel } from "../src/labels.ts";

const base = { time: "2026-12-05T10:00:00Z", hash: "h" };

const announced: AuditRecord = {
  ...base,
  seq: 5,
  event: "change_undone",
  phase: "intent",
  pair: { seq: 7, time: base.time, event: "change_undone" },
};
const open: AuditRecord = { ...base, seq: 9, event: "tool_call", phase: "intent" };
const unknownIntent: AuditRecord = {
  ...base,
  seq: 10,
  event: "tool_call",
  phase: "intent",
  pair: { seq: 11, time: base.time, event: "outcome_unknown" },
};
const unknown: AuditRecord = {
  ...base,
  seq: 11,
  event: "outcome_unknown",
  intent: 10,
  pair: { seq: 10, time: base.time, event: "tool_call", arguments: { entity_id: "input_boolean.x" } },
};
const outcome: AuditRecord = {
  ...base,
  seq: 7,
  event: "change_undone",
  intent: 5,
  pair: { seq: 5, time: base.time, event: "change_undone", arguments: { id: "c1" } },
};
const refusal: AuditRecord = { ...base, seq: 12, event: "change_not_undone", decision: "deny" };

test("each record of an announced write knows its side of the pair", () => {
  assert.equal(pairState(announced), "announced");
  assert.equal(pairState(open), "open");
  assert.equal(pairState(unknownIntent), "unknown");
  assert.equal(pairState(unknown), "unknown");
  assert.equal(pairState(outcome), "outcome");
});

test("a record of an unknown outcome is a warning even with a duration and its announcement named", () => {
  const timedOut: AuditRecord = { ...base, seq: 13, event: "outcome_unknown", intent: 10, duration_ms: 30000 };
  assert.equal(pairState(timedOut), "unknown");
  assert.equal(recordLabel(timedOut), "Outcome not known");
});

test("an announcement is named as one, never with the words of a done write", () => {
  assert.equal(recordLabel(announced), "Undo announced", "an announced undo must not read as done");
  assert.notEqual(recordLabel(announced), eventLabel("change_undone"));
  assert.equal(recordLabel(open), "Tool call announced");
  assert.equal(recordLabel({ event: "some_future_write", phase: "intent" }), "Announced: some_future_write");
  assert.equal(recordLabel(outcome), "Change undone");
  // The creation of ha-airlock's own user is announced like any write, and
  // its records are named whether it succeeded or failed.
  assert.equal(recordLabel({ event: "provisioning", phase: "intent" }), "Creation of own user announced");
  assert.equal(recordLabel({ event: "provisioning" }), "Creation of own user");
  assert.equal(recordLabel(unknown), "Outcome not known");
});

test("a record without phase or announcement stands alone and is named by its event", () => {
  assert.equal(pairState(refusal), "alone");
  assert.equal(recordLabel(refusal), eventLabel(refusal.event));
  assert.equal(recordLabel(refusal), "Change not undone");
});

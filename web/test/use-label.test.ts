// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// What the approval says a configuration does with an entity: a recipient
// is sent a message, not switched (ADR 0055).

import "./page-lang.ts";

import assert from "node:assert/strict";
import { test } from "node:test";

import { useLabel } from "../src/labels.ts";

test("a recipient is sent a message", () => {
  assert.equal(useLabel("control", "notify.phone"), "to send it a message");
});

test("a recipient a trigger reads is read, and another entity is switched", () => {
  assert.equal(useLabel("read", "notify.phone"), "to read it");
  assert.equal(useLabel("control", "light.notify"), "to switch it");
});

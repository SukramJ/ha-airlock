// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// The check's list of changes shows of a rule all that decides: two rules of
// one name, or one rule that selects something else now, read differently.

import { draw } from "./drawn.ts";

import assert from "node:assert/strict";
import { test } from "node:test";

import { AirlockRules } from "../src/components/airlock-rules.ts";
import type { Checked, Rule } from "../src/api.ts";

const rule = (more: Partial<Rule>): Rule => ({
  id: "r1", name: "Lights", enabled: true, clients: {}, subject: { domains: ["light"] }, except: {}, classes: ["control"], effect: "allow", ...more,
});

test("a changed rule is listed with its id, what it selects and what it excepts, before and after", () => {
  const el = new AirlockRules();
  const checked = {
    valid: true, stale: false, loosens: true, hash: "h", shown: "s", count: 1, effects: [], written: [],
    rules: {
      added: [{ rule: rule({ id: "r2", subject: { all: true } }), loosens: true }], removed: [],
      changed: [{ before: rule({ except: { areas: ["hall"] } }), after: rule({ subject: { domains: ["light", "lock"], areas: ["attic"] } }), loosens: true }],
    },
  } as unknown as Checked;
  const { text } = draw((el as unknown as { renderChecked: (c: Checked) => unknown }).renderChecked(checked));
  const [before = "", after = ""] = text.slice(text.indexOf("Changed:")).split("→");
  assert.match(text, /Added:[^]*r2[^]*everything/);
  assert.match(before, /r1/);
  assert.match(before, /: light; except [^]*hall/);
  assert.match(after, /r1/);
  assert.match(after, /attic/);
  assert.match(after, /light, lock/);
  assert.doesNotMatch(after, /except/);
});

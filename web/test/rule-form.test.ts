// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// The form says of a rule's conditions what the engine does with them
// (internal/rules, Selector): any value of a kind is enough, and every kind
// given must apply. The engine's side is held by its own tests.

import { draw } from "./drawn.ts";

import assert from "node:assert/strict";
import { test } from "node:test";

import { AirlockRuleForm } from "../src/components/airlock-rule-form.ts";
import { AirlockRules } from "../src/components/airlock-rules.ts";
import { de } from "../src/i18n/de.ts";
import { en } from "../src/i18n/en.ts";
import type { JsonObject } from "../src/rules/rule-text.ts";

const rule = (subject: JsonObject, except: JsonObject): JsonObject => ({
  id: "r", name: "r", enabled: true, clients: {}, subject, except, classes: ["control"], effect: "deny",
});
const form = (r: JsonObject) => {
  const el = new AirlockRuleForm();
  el.rule = r;
  return draw(el.render()).text;
};

test("the form does not say one condition is enough", () => {
  for (const key of ["rules.form.subject", "rules.form.except"] as const) {
    assert.doesNotMatch(en[key], /any condition/);
    assert.match(en[key], /every kind.*must apply.*one value of a kind is enough/i);
    assert.doesNotMatch(de[key], /eine Bedingung genügt/);
    assert.match(de[key], /jede Art.*muss zutreffen.*ein Wert je Art genügt/i);
  }
});

test("a rule of several kinds is said to cover only what meets them all", () => {
  const both = form(rule({ areas: ["bedroom"], domains: ["cover"] }, { labels: ["x"], floors: ["up"] }));
  assert.match(both, /Covers only what meets all of these at once: Domains, Areas/);
  assert.match(both, /Leaves out only what meets all of these at once: Floors, Labels/);
  const one = form(rule({ areas: ["bedroom", "hall"] }, { labels: ["x"] }));
  assert.doesNotMatch(one, /at once/);
  assert.doesNotMatch(form(rule({ all: true, areas: ["a"], domains: ["b"] }, {})), /at once/);
});

test("the table joins the kinds of a rule with and", () => {
  const el = new AirlockRules();
  const text = JSON.stringify({ version: 1, rules: [rule({ areas: ["bedroom"], domains: ["cover"] }, {})] });
  el.set = { text, hash: "h", count: 1, broken: "", acceptable: false } as unknown as NonNullable<typeof el.set>;
  el.draft = text;
  assert.match(draw(el.render()).text, /Domains: cover and Areas: bedroom/);
});

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// The rule form's text round trip (guard W4a). The fixtures are shared with
// the server's check (TestFormFixturesCheckToTheSameRuleSet): what the form
// writes is what the server reads.

import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";

import * as rt from "../src/rules/rule-text.ts";

const fixture = (name: string): string => readFileSync(new URL(`../test/fixtures/${name}`, import.meta.url), "utf8").trimEnd();

test("a rule set read and written unchanged is the committed text", () => {
  assert.equal(rt.write(rt.parse(fixture("form-in.json"))), fixture("form-out.json"));
});

test("a key the form does not know is written back, for the server to refuse", () => {
  const out = rt.write(rt.parse(fixture("form-unknown.json")));
  assert.match(out, /"schedule": "nights"/);
  assert.match(out, /"comment": "kept"/);
});

test("editing through the form keeps every field it does not edit", () => {
  const rs = rt.parse(fixture("form-in.json"));
  const rule = rs.rules[1];
  assert.ok(rule);
  rt.setValues(rule, "subject", "areas", ["kitchen", "cellar"]);
  rt.setWhom(rule, { kind: "profile", profiles: ["local"] });
  rt.setClasses(rule, ["control"]);
  rule["effect"] = "ask";
  const back = rt.parse(rt.write(rs)).rules[1];
  assert.ok(back);
  assert.deepEqual(back["except"], { labels: ["kritisch"] });
  assert.equal(back["enabled"], false);
  assert.deepEqual(back["subject"], { domains: ["light"], areas: ["kitchen", "cellar"] });
  assert.deepEqual(back["clients"], { profile: "local" });
  assert.equal(back["effect"], "ask");
});

test("an empty list and a false all leave the selector as the server writes it", () => {
  const rs = rt.parse(fixture("form-in.json"));
  const rule = rs.rules[0];
  assert.ok(rule);
  rt.setAll(rule, "subject", false);
  rt.setValues(rule, "subject", "labels", []);
  assert.deepEqual(rule["subject"], {});
});

test("a new rule is disabled and denies, with an id no other rule has", () => {
  const rs = rt.parse(fixture("form-in.json"));
  const rule = rt.newRule(rs, "Read everything");
  assert.equal(rule["id"], "read-everything-2");
  assert.equal(rule["enabled"], false);
  assert.equal(rule["effect"], "deny");
});

test("a text that is not a rule set is refused with a reason", () => {
  assert.throws(() => rt.parse("[]"), rt.RuleTextError);
  assert.throws(() => rt.parse('{"rules":[1]}'), rt.RuleTextError);
  assert.throws(() => rt.parse("{"), rt.RuleTextError);
});

test("reading a malformed selector changes nothing, and the rule is not offered for editing", () => {
  const rs = rt.parse('{"version":1,"rules":[{"id":"x","except":["kritisch"],"classes":"read"}]}');
  const rule = rs.rules[0];
  assert.ok(rule);
  assert.deepEqual(rt.values(rule, "except", "labels"), []);
  assert.equal(rt.selectsAll(rule, "subject"), false);
  assert.deepEqual(rt.malformed(rule), ["except", "classes"]);
  assert.throws(() => rt.setValues(rule, "except", "labels", ["a"]), rt.RuleTextError);
  const back = rt.parse(rt.write(rs)).rules[0];
  assert.ok(back);
  assert.deepEqual(back["except"], ["kritisch"]);
  assert.equal("subject" in back, false);
});

test("whom reads a string and a list; setWhom writes one as a string, several as a list", () => {
  const rs = rt.parse(fixture("form-in.json"));
  const [, one, two] = rs.rules;
  assert.ok(one && two);
  assert.deepEqual(rt.whom(one), { kind: "client", clients: ["https://client.test/metadata.json"] });
  assert.deepEqual(rt.whom(two), {
    kind: "client",
    clients: ["https://client.test/a/metadata.json", "https://client.test/b/metadata.json"],
  });
  rt.setWhom(one, { kind: "client", clients: ["x", "y"] });
  assert.deepEqual(one["clients"], { client: ["x", "y"] });
  rt.setWhom(two, { kind: "profile", profiles: ["remote"] });
  assert.deepEqual(two["clients"], { profile: "remote" });
  assert.throws(() => rt.setWhom(two, { kind: "client", clients: [] }), rt.RuleTextError);
  assert.deepEqual(two["clients"], { profile: "remote" });
});

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// What the page shows is what the server last said, and where it can no
// longer say so, the page does not go on showing it as if it were.

import { answers, draw, sent, settled, type Drawn } from "./drawn.ts";

import assert from "node:assert/strict";
import { beforeEach, mock, test } from "node:test";

import { AirlockApp } from "../src/app.ts";
import { AirlockApprovals } from "../src/components/airlock-approvals.ts";
import { AirlockChanges } from "../src/components/airlock-changes.ts";
import { AirlockInForce } from "../src/components/airlock-in-force.ts";
import { AirlockList } from "../src/components/airlock-list.ts";
import { AirlockRules } from "../src/components/airlock-rules.ts";
import { AirlockWhatIf } from "../src/components/airlock-what-if.ts";
import { holdFor } from "../src/hold.ts";

type Inner = Record<string, unknown> & {
  load: () => Promise<void>;
  poll: () => Promise<void>;
  updated: (changed: Map<string, unknown>) => void;
  render: () => unknown;
};
const inner = (el: unknown): Inner => el as Inner;
const drawn = (el: unknown): Drawn => draw(inner(el).render());

const status = { version: "1", halted: false, rules_hash: "h1", bundle_hash: "b", notices: [] };
const open = {
  id: "s1", client: "c", scope: { registries: true }, numbers: { minutes: 30, writes: 60, automations: 1, existing: 1 },
  used: { writes: 1, automations: 0, existing: 0 }, opened: "", until: "", left_seconds: 600, idle_left_seconds: 600,
};
const refuse = (message: string) => () => {
  throw new Error(message);
};

beforeEach(() => {
  mock.timers.reset();
  mock.timers.enable({ apis: ["setTimeout"] });
  answers.clear();
  sent.length = 0;
  answers.set("api/v1/approvals", { approvals: [] });
  answers.set("api/v1/written", { items: [], total: 0, facets: {}, flagged: 0 });
});

test("the status is read again with the counts, and one that fails is marked as not current", async () => {
  answers.set("api/v1/status", status);
  answers.set("api/v1/session", { open });
  const app = new AirlockApp();
  await inner(app).poll();
  assert.match(drawn(app).text, /ha-airlock Running /);
  assert.doesNotMatch(drawn(app).text, /not current/i);
  answers.set("api/v1/status", { ...status, halted: true });
  await inner(app).poll();
  assert.match(drawn(app).text, /Halted: every tool call is refused/, "a halt from elsewhere is not shown");

  answers.set("api/v1/status", refuse("The page is out of date. Open ha-airlock again."));
  answers.set("api/v1/session", refuse("The page is out of date. Open ha-airlock again."));
  await inner(app).poll();
  const lost = drawn(app).text;
  assert.equal(lost.split("The page is out of date. Open ha-airlock again.").length - 1, 1, lost);
  assert.equal(lost.match(/not current/gi)?.length, 2, `header and session bar: ${lost}`);

  answers.set("api/v1/status", status);
  answers.set("api/v1/session", { open });
  await inner(app).poll();
  assert.doesNotMatch(drawn(app).text, /not current|out of date/i);
});

test("a session that cannot be read keeps its own error beside a status that can", async () => {
  answers.set("api/v1/status", status);
  answers.set("api/v1/session", refuse("no session today"));
  const app = new AirlockApp();
  await inner(app).poll();
  assert.match(drawn(app).text, /no session today/);
  assert.doesNotMatch(drawn(app).text, /not current/i);
});

test("a status that a later one overtook is dropped", async () => {
  let release: (v: unknown) => void = () => undefined;
  answers.set("api/v1/status", () => new Promise((done) => (release = done)));
  const app = new AirlockApp();
  const first = inner(app).load();
  await settled();
  answers.set("api/v1/status", { ...status, halted: true });
  await inner(app).load();
  release(status);
  await first;
  assert.equal(app.status?.halted, true);
});

test("what appears above a list holds its buttons, whichever view draws them", async () => {
  answers.set("api/v1/status", status);
  answers.set("api/v1/session", {});
  answers.set("api/v1/approvals", {
    approvals: [{ id: "a", client: "c", tool: "x", summary: "S", arguments: "{}", entities: [], system: false, created: "", expires: "", waiting_seconds: 1 }],
  });
  const app = new AirlockApp();
  const list = new AirlockApprovals();
  (list as unknown as { hold: { hostConnected: () => void } }).hold.hostConnected();
  await inner(list).load();
  await inner(app).poll();
  inner(app).updated(new Map());
  mock.timers.tick(holdFor);
  await inner(app).poll();
  inner(app).updated(new Map());
  assert.equal(drawn(list).buttons[0]?.disabled, false, "nothing moved, and the buttons are held");
  answers.set("api/v1/status", { ...status, notices: [{ key: "notice.disk_free", params: { mib: "9" } }] });
  await inner(app).poll();
  inner(app).updated(new Map());
  assert.equal(drawn(list).buttons[0]?.disabled, true, "a notice moved the list, and its buttons are live");
  mock.timers.tick(holdFor);
  assert.equal(drawn(list).buttons[0]?.disabled, false);
  (list as unknown as { hold: { hostDisconnected: () => void } }).hold.hostDisconnected();
});

test("a notice of the log's room leads to where old files are removed", async () => {
  answers.set("api/v1/status", { ...status, notices: [{ key: "notice.audit_size", params: { mib: "1100" } }, { key: "notice.policy_file", params: { path: "/x" } }] });
  const app = new AirlockApp();
  await inner(app).load();
  const { html } = drawn(app);
  assert.match(html, /takes 1100 MiB[^]*?href="#\/activity\/audit"/);
  assert.equal(html.split('href="#/activity/audit"').length - 1, 1);
});

const a = { id: "a", name: "A", profile: "local", grant: "1", created: "", last_used: "" };
const b = { id: "b", name: "B", profile: "local", grant: "2", created: "", last_used: "" };
const tools = [
  { name: "one", title: "", tier: "R0", class: "read", input_schema: {} },
  { name: "two", title: "", tier: "R0", class: "read", input_schema: {} },
];
const answer = {
  rules_hash: "h1", client: { id: "b", profile: "local" }, tool: { name: "two", tier: "R0", class: "read" }, halted: false, effect: "allow",
  rules: ["r"], no_match: false, raised: false, needs_approval: false, filtered: false,
};

// The page sets rulesHash and active; Lit then says what they were before.
const setHash = async (el: { rulesHash: string | undefined }, hash: string) => {
  const was = el.rulesHash;
  el.rulesHash = hash;
  inner(el).updated(new Map([["rulesHash", was]]));
  await settled();
};
const show = async (el: { active: boolean }) => {
  el.active = true;
  inner(el).updated(new Map([["active", false]]));
  await settled();
};

test("a what-if is asked again under other rules, and what is being typed stays", async () => {
  answers.set("api/v1/clients", { clients: [a, b] });
  answers.set("api/v1/tools", { tools });
  answers.set("api/v1/what-if", answer);
  const el = new AirlockWhatIf();
  el.active = true;
  el.rulesHash = "h1";
  await inner(el).load();
  const submit = () => (el as unknown as { onSubmit: (e: unknown) => Promise<void> }).onSubmit({ preventDefault: () => undefined });
  Object.assign(el, { client: "b", profile: "local", tool: "two", args: '{"n": 12345678901234567890, "e": 1e400}' });
  await submit();
  assert.match(sent[0]?.text ?? "", /"arguments":\{"n": 12345678901234567890, "e": 1e400\}/, "a large number is rounded");
  assert.match(drawn(el).text, /h1/);

  answers.set("api/v1/what-if", { ...answer, effect: "deny", rules_hash: "h2" });
  await setHash(el, "h2");
  assert.equal(sent.length, 2, "the answer of the earlier rules stays");
  assert.equal(sent[1]?.text, sent[0]?.text);
  assert.match(drawn(el).text, /h2/);

  el.args = '{"n": 1';
  answers.set("api/v1/clients", { clients: [b] });
  await show(el);
  assert.equal(el.args, '{"n": 1', "the entry was thrown away");
  assert.deepEqual([el.client, el.tool], ["b", "two"]);
  assert.equal(el.clients?.length, 1, "the applications were not read again");
  assert.equal(sent.length, 2, "an unfinished entry was asked");
  assert.doesNotMatch(drawn(el).text, /h2/, "an answer of before stands beside another entry");

  answers.set("api/v1/clients", { clients: [a] });
  await show(el);
  assert.deepEqual([el.client, el.args], ["a", '{"n": 1'], "a revoked application stays chosen");
});

test("what an application may do is asked again under other rules", async () => {
  answers.set("api/v1/clients", { clients: [a, b] });
  let explained = 0;
  answers.set("api/v1/explain", () => ({ n: ++explained }));
  const el = new AirlockInForce();
  el.active = true;
  el.rulesHash = "h1";
  await (el as unknown as { loadClients: () => Promise<void> }).loadClients();
  Object.assign(el, { client: "b", profile: "local" });
  let reloads = 0;
  Object.defineProperty(el, "renderRoot", { value: { querySelector: () => ({ reload: () => reloads++ }) } });
  await (el as unknown as { loadExplain: (id: string) => Promise<void> }).loadExplain("light.x");
  await setHash(el, "h2");
  assert.equal(reloads, 1);
  assert.equal(el.client, "b");
  assert.deepEqual(el.explains.get("light.x"), { n: 2 }, "an open row keeps the reason of the earlier rules");
  answers.set("api/v1/clients", { clients: [a] });
  await show(el);
  assert.equal(reloads, 2);
  assert.equal(el.client, "a", "a revoked application stays chosen");
  assert.equal(el.explains.size, 0);
});

test("the rule form offers the applications as they are when it is shown again", async () => {
  answers.set("api/v1/rules", { text: "", hash: "h", count: 0, classes: [] });
  answers.set("api/v1/clients", { clients: [a] });
  const el = new AirlockRules();
  await show(el);
  assert.equal(el.clients.length, 1);
});

test("a list says how many values a facet left out", () => {
  const list = new AirlockList();
  list.key = () => "";
  list.facets = [{ name: "tool", label: "Tool" }, { name: "kind", label: "Kind" }];
  list.answer = { items: [], total: 0, facets: { tool: [{ value: "x", count: 1 }], kind: [] }, facets_cut: { tool: 30 } };
  for (const layout of ["chips", "columns"] as const) {
    list.layout = layout;
    assert.equal(drawn(list).text.match(/30 more[^.]*search/g)?.length, 1, layout);
  }
});

test("the changes say that some can no longer be undone", () => {
  const el = new AirlockChanges();
  assert.doesNotMatch(drawn(el).text, /no longer kept/);
  el.cut = { count: 3, last: "2026-12-30T08:00:00Z" };
  assert.match(drawn(el).text, /3 changes that could have been undone are no longer kept/);
});

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// What the lists and the review say where a read found nothing, or failed.

import { answers, draw, settled } from "./drawn.ts";

import assert from "node:assert/strict";
import { beforeEach, test } from "node:test";

import { AirlockAudit, shorten } from "../src/components/airlock-audit.ts";
import { AirlockChanges } from "../src/components/airlock-changes.ts";
import { AirlockList } from "../src/components/airlock-list.ts";
import { AirlockOpened } from "../src/components/airlock-opened.ts";

const drawn = (el: unknown) => draw((el as { render: () => unknown }).render());

beforeEach(() => answers.clear());

test("a page that found nothing but has older files behind it says so and offers them", () => {
  const audit = new AirlockAudit() as unknown as { emptyLabel: (answer: unknown) => string | undefined };
  for (const cursors of [[""], ["", "2000"]]) {
    const list = new AirlockList();
    list.selected = new Map([["tool", ["lock_open"]]]);
    list.cursors = cursors;
    list.emptyLabel = (answer) => audit.emptyLabel(answer);
    list.answer = { items: [], total: 0, next: "900", first: 900, last: 1300, segments: [{ first: 1, state: "active" }] } as unknown as NonNullable<typeof list.answer>;
    const d = drawn(list);
    assert.equal(d.buttons.find((b) => b.text === "Older")?.disabled, false, "the way to the older files is hidden");
    assert.match(d.text, /900 to 1300/);
    assert.doesNotMatch(d.text, /Nothing matches the filter|Nothing older/);
  }
  const last = new AirlockList();
  last.selected = new Map([["tool", ["lock_open"]]]);
  last.answer = { items: [], total: 0 };
  assert.match(drawn(last).text, /Nothing matches the filter/);
});

test("a failed read takes back what the earlier one said of the log", async () => {
  const el = new AirlockAudit() as unknown as { chain: unknown; onError: () => void; onAnswer: (e: unknown) => void };
  el.onAnswer({ detail: { verified: 3, items: [], total: 3 } });
  assert.match(drawn(el).text, /complete and unchanged/);
  el.onError();
  assert.doesNotMatch(drawn(el).text, /complete and unchanged/);

  const list = new AirlockList();
  let told = 0;
  list.addEventListener("airlock-list-error", () => told++);
  list.fetch = () => Promise.reject(new Error("no"));
  await (list as unknown as { load: () => Promise<void> }).load();
  assert.equal(told, 1);
});

test("the card of opened entities says nothing opened only from the present read", async () => {
  const el = new AirlockOpened() as unknown as { load: () => Promise<void> };
  answers.set("api/v1/opened", { watch: { state: "watching", since: "", behind_since: "", pending: 0 }, items: [] });
  await el.load();
  const said = "No change in Home Assistant opened anything";
  assert.match(drawn(el).text, new RegExp(said));
  answers.clear();
  await el.load();
  assert.doesNotMatch(drawn(el).text, new RegExp(said));
});

test("the card of opened entities counts what could not be compared", async () => {
  const el = new AirlockOpened() as unknown as { load: () => Promise<void> };
  const watch = { state: "watching", since: "", behind_since: "", pending: 0 };
  answers.set("api/v1/opened", { watch: { ...watch, skipped: 2 }, items: [] });
  await el.load();
  assert.match(drawn(el).text, /2 entities could not be compared/);
  answers.set("api/v1/opened", { watch: { ...watch, skipped: 0 }, items: [] });
  await el.load();
  assert.doesNotMatch(drawn(el).text, /could not be compared/);
});

test("a session whose calls could not be read is not said to have done nothing", async () => {
  const el = new AirlockChanges();
  el.session = "s1";
  answers.set("api/v1/changes", { items: [], total: 0 });
  const load = el as unknown as { loadSession: (id: string) => Promise<void> };
  await load.loadSession("s1");
  await settled();
  assert.doesNotMatch(drawn(el).text, /Nothing was done/);
  assert.match(drawn(el).text, /could not be read/);
  answers.set("api/v1/session/acts", { acts: [] });
  await load.loadSession("s1");
  assert.match(drawn(el).text, /Nothing was done/);
});

test("the log shows the arguments the server wrote out, not a number the browser rounded", () => {
  assert.equal(shorten('{"n":12345678901234567890}'), '{"n":12345678901234567890}');
  const el = new AirlockAudit() as unknown as { renderDetail: (r: unknown) => unknown };
  const d = draw(el.renderDetail({ seq: 1, time: "", hash: "h", event: "tool_call", arguments: { n: 12345678901234567890 }, arguments_shown: '{"n":12345678901234567890}' }));
  assert.match(d.text, /12345678901234567890/);
});

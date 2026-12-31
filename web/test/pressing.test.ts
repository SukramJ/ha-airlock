// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// A press acts on the request it was made on: a list is keyed by what its
// buttons act on, and after it changed its buttons take no press for a
// moment, so that none meant for one request reaches the next.

import { answers, draw, sent, settled, type Drawn } from "./drawn.ts";

import assert from "node:assert/strict";
import { beforeEach, mock, test } from "node:test";

import { AirlockApprovals } from "../src/components/airlock-approvals.ts";
import { AirlockChanges } from "../src/components/airlock-changes.ts";
import { AirlockClients } from "../src/components/airlock-clients.ts";
import { AirlockList } from "../src/components/airlock-list.ts";
import { AirlockOpened } from "../src/components/airlock-opened.ts";
import { AirlockSession } from "../src/components/airlock-session.ts";
import { AirlockApp } from "../src/app.ts";
import { Hold, holdFor, sameStart } from "../src/hold.ts";

// Inner is what a test reaches of a component besides its public face.
type Inner = { load: () => Promise<void>; render: () => unknown };
const inner = (el: unknown): Inner => el as Inner;
const drawn = (el: unknown): Drawn => draw(inner(el).render());
const named = (d: Drawn, text: string) => d.buttons.filter((b) => b.text === text);

const call = (id: string) => ({
  id, client: "c", tool: "light_turn_on", summary: `Call ${id}`, arguments: "{}", entities: [], system: false, created: "", expires: "", waiting_seconds: 1,
});

beforeEach(() => {
  mock.timers.reset();
  mock.timers.enable({ apis: ["setTimeout"] });
  answers.clear();
  sent.length = 0;
});

test("after a decision the next request takes no press until its button has stood a moment", async () => {
  answers.set("api/v1/approvals", { approvals: [call("a"), call("b")] });
  answers.set("api/v1/approvals/decide", () => {
    answers.set("api/v1/approvals", { approvals: [call("b")] });
    return { id: "a", approved: true };
  });
  const el = new AirlockApprovals();
  await inner(el).load();
  mock.timers.tick(holdFor);
  assert.deepEqual(drawn(el).keys, ["a", "b"], "the list is not keyed by the request");
  const first = named(drawn(el), "Approve")[0];
  first?.press();
  await settled();

  const next = drawn(el);
  assert.deepEqual(next.keys, ["b"]);
  assert.equal(named(next, "Approve")[0]?.disabled, true, "the next request's button is live under the pointer");
  named(next, "Approve")[0]?.press();
  first?.press();
  await settled();
  assert.equal(sent.length, 1, "a second press decided another request");

  mock.timers.tick(holdFor);
  assert.equal(named(drawn(el), "Approve")[0]?.disabled, false, "the button stays dead");
  named(drawn(el), "Approve")[0]?.press();
  await settled();
  assert.deepEqual(sent.map((s) => s.body), [{ id: "a", approve: true }, { id: "b", approve: true }]);
});

test("a request that leaves the list by itself holds the ones that move up; one that joins at the end does not", async () => {
  answers.set("api/v1/approvals", { approvals: [call("a"), call("b")] });
  const el = new AirlockApprovals();
  await inner(el).load();
  mock.timers.tick(holdFor);
  answers.set("api/v1/approvals", { approvals: [call("a"), call("b"), call("c")] });
  await inner(el).load();
  assert.equal(named(drawn(el), "Approve")[0]?.disabled, false);
  answers.set("api/v1/approvals", { approvals: [call("b"), call("c")] });
  await inner(el).load();
  named(drawn(el), "Approve")[0]?.press();
  await settled();
  assert.equal(sent.length, 0);
});

test("applications and grants that move up take no press for a moment", async () => {
  const grant = (id: string) => ({ id, name: id, profile: "local", grant: `g-${id}`, created: "", last_used: "" });
  const waiting = (code: string) => ({ code, client_id: "c", name: code, client_host: "h", redirect_host: "h", loopback: false, created: "", waiting_seconds: 1 });
  answers.set("api/v1/clients", { clients: [grant("x"), grant("y")] });
  answers.set("api/v1/clients/waiting", { waiting: [waiting("A"), waiting("B")], profiles: ["local"] });
  const el = new AirlockClients();
  await inner(el).load();
  mock.timers.tick(holdFor);
  answers.set("api/v1/clients/waiting", { waiting: [waiting("B")], profiles: ["local"] });
  await inner(el).load();
  assert.ok(drawn(el).buttons.every((b) => b.disabled), "a button is live right after the list changed");
  mock.timers.tick(holdFor);
  named(drawn(el), "Revoke access")[0]?.press();
  assert.equal(named(drawn(el), "Revoke")[0]?.disabled, true, "a double click revokes");
  named(drawn(el), "Revoke")[0]?.press();
  await settled();
  assert.equal(sent.length, 0);
});

test("an opened entity is acknowledged only from a list that has stood a moment", async () => {
  const item = (id: string, hash: string) => ({ entity_id: id, new: false, hash, openings: [] });
  const watch = { state: "watching", since: "", behind_since: "", pending: 1 };
  answers.set("api/v1/opened", { watch, items: [item("light.a", "1"), item("light.b", "1")] });
  const el = new AirlockOpened();
  await inner(el).load();
  mock.timers.tick(holdFor);
  assert.equal(new Set(drawn(el).keys).size, 2);
  answers.set("api/v1/opened", { watch, items: [item("light.b", "1"), item("light.c", "1")] });
  await inner(el).load();
  for (const b of drawn(el).buttons.filter((x) => x.text !== "Read again")) {
    assert.equal(b.disabled || !/ccept|cknowledge/.test(b.text), true, `${b.text} is live`);
  }
});

test("the second press of an undo waits a moment, and a list's rows are keyed", async () => {
  const el = new AirlockChanges();
  const undo = el as unknown as { undo: (id: string) => Promise<void> };
  await undo.undo("c1");
  await undo.undo("c1");
  assert.equal(sent.length, 0, "a double click undoes");
  mock.timers.tick(holdFor);
  answers.set("api/v1/changes/undo", { id: "c1", undone: true });
  await undo.undo("c1");
  assert.deepEqual(sent.map((s) => s.body), [{ id: "c1" }]);

  const list = new AirlockList();
  list.key = (item) => (item as { id: string }).id;
  list.answer = { items: [{ id: "x" }, { id: "y" }], total: 2 };
  assert.deepEqual(drawn(list).keys, ["x", "y"]);
});

test("undoing a whole session, and releasing the halt, take a second press only after a moment", async () => {
  const el = new AirlockSession();
  el.state = { review: { id: "s1", client: "c", scope: {}, reason: "time", opened: "", ended: "" } } as unknown as NonNullable<typeof el.state>;
  const all = el as unknown as { undoAll: (id: string) => void };
  all.undoAll("s1");
  all.undoAll("s1");
  const app = new AirlockApp();
  const halt = app as unknown as { setHalt: (engage: boolean) => Promise<void>; confirm: boolean };
  await halt.setHalt(false);
  await halt.setHalt(false);
  await settled();
  assert.equal(sent.length, 0, "a double click passes the second press");
  mock.timers.tick(30_000);
  assert.equal(halt.confirm, false, "an armed release stays armed");
});

test("the hold ends by itself and with its host", () => {
  let asked = 0;
  const hold = new Hold({ addController: () => undefined, removeController: () => undefined, requestUpdate: () => asked++, updateComplete: Promise.resolve(true) });
  hold.start();
  assert.equal(hold.on, true);
  mock.timers.tick(holdFor);
  assert.equal(hold.on, false);
  assert.equal(asked, 2);
  assert.equal(sameStart(["a"], ["a", "b"]), true);
  assert.equal(sameStart(["a", "b"], ["b"]), false);
  assert.equal(sameStart(undefined, ["b"]), false);
});

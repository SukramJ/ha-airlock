// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// A rule holds what the owner chose: Enter takes the text as typed, and an
// offered name only where the owner went to it.

import { answers, draw, settled } from "./drawn.ts";

import assert from "node:assert/strict";
import { beforeEach, mock, test } from "node:test";

import { AirlockNamePicker } from "../src/components/airlock-name-picker.ts";

const item = (id: string) => ({ id, name: `Name of ${id}`, count: 1, known: true });
let el: AirlockNamePicker;
let chosen: string[][];
const press = (key: string) => (el as unknown as { key: (e: unknown) => void }).key({ key, preventDefault: () => undefined });
const type = async (q: string) => {
  (el as unknown as { type: (e: unknown) => void }).type({ target: { value: q } });
  mock.timers.tick(250);
  await settled();
};

beforeEach(() => {
  mock.timers.reset();
  mock.timers.enable({ apis: ["setTimeout"] });
  answers.clear();
  answers.set("api/v1/names", { items: [item("light.lamp_two"), item("light.lamp")], total: 45, facets: {} });
  el = new AirlockNamePicker();
  chosen = [];
  el.addEventListener("ids-change", (e) => chosen.push((e as CustomEvent<string[]>).detail));
});

test("Enter takes what was typed, not the first name offered", async () => {
  await type("light.lamp");
  press("Enter");
  assert.deepEqual(chosen, [["light.lamp"]]);
  await type("lamp");
  press("Enter");
  assert.deepEqual(chosen[1], ["lamp"]);
});

test("an arrow key goes to an offered name, and Enter then takes it", async () => {
  await type("lamp");
  press("ArrowDown");
  press("ArrowDown");
  press("ArrowDown");
  press("ArrowUp");
  assert.match(draw(el.render()).html, /aria-selected=true[^]*Name of light\.lamp_two/);
  press("Enter");
  assert.deepEqual(chosen, [["light.lamp_two"]]);
  // Typing on leaves the name gone to.
  await type("lamp");
  press("ArrowDown");
  await type("lamp x");
  press("Enter");
  assert.deepEqual(chosen[1], ["lamp x"]);
});

test("a list that was cut says so", async () => {
  await type("lamp");
  assert.match(draw(el.render()).text, /43 more/);
  answers.set("api/v1/names", { items: [item("light.lamp")], total: 1, facets: {} });
  await type("light.lamp");
  assert.doesNotMatch(draw(el.render()).text, /more/);
});

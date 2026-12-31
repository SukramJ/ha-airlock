// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// A name an application or Home Assistant chose stands apart from the text
// around it, and never alone where two can bear it.

import { draw } from "./drawn.ts";

import assert from "node:assert/strict";
import { test } from "node:test";

import { html } from "lit";

import { changeTitle, jsonText, renderKept, undoObject } from "../src/components/cell.ts";
import { AirlockClients } from "../src/components/airlock-clients.ts";
import { AirlockInForce } from "../src/components/airlock-in-force.ts";
import { AirlockRuleForm } from "../src/components/airlock-rule-form.ts";
import { AirlockWhatIf } from "../src/components/airlock-what-if.ts";
import { applicationLabel, isolated, recordLabel } from "../src/labels.ts";

const hebrew = "\u05d0\u05d1";
const drawn = (el: unknown) => draw((el as { render: () => unknown }).render());

test("a name inside a sentence keeps its direction to itself", () => {
  const view = { kind: "script", object: "script.x", name_before: hebrew, name_after: "B", creation: false, deletion: false, rows: [] };
  assert.ok(changeTitle(view).includes(isolated(hebrew)));
  assert.ok(undoObject("script", "script.x", hebrew).includes(isolated(hebrew)));
  assert.equal(isolated(hebrew), `\u2068${hebrew}\u2069`);
  assert.equal(isolated(""), "");
});

test("an undo names the object's identifier beside its name", () => {
  assert.match(undoObject("script", "script.x", "Lights"), /Lights.*script\.x/);
});

test("what refers to an object is listed for its creation and its change too", () => {
  const view = { kind: "helper", object: "input_boolean.x", creation: true, deletion: false, rows: [], referrers: ["automation.night"] };
  assert.ok(draw(renderKept(view)).html.includes("automation.night"));
  assert.ok(draw(renderKept({ ...view, creation: false })).html.includes("automation.night"));
  assert.ok(!draw(html`${renderKept({ ...view, referrers: [] })}`).html.includes("<p"));
});

test("each text of a JSON value stands apart, so its order is the value's", () => {
  const text = `{"a":"${hebrew}","b":["${hebrew} \\"x","y"]}`;
  const d = draw(jsonText(text));
  assert.equal(d.html.replace(/<\/?bdi>/g, ""), text);
  assert.ok(d.html.includes(`<bdi>"${hebrew}"</bdi>`));
  assert.ok(d.html.includes(`<bdi>"${hebrew} \\"x"</bdi>`));
  assert.equal(jsonText('{"a":1}'), '{"a":1}');
  assert.equal(draw(jsonText(`{"cut":"${hebrew} …`)).html.replace(/<\/?bdi>/g, ""), `{"cut":"${hebrew} …`);
});

test("two applications of one name are told apart by their ids", () => {
  const clients = [
    { id: "https://a.example/c", name: "Claude", profile: "local", grant: "1", created: "", last_used: "" },
    { id: "https://b.example/c", name: "Claude", profile: "local", grant: "2", created: "", last_used: "" },
  ];
  assert.equal(applicationLabel("https://a.example/\u202e", "Claude"), `${isolated("Claude")} (https://a.example/%E2%80%AE)`);
  const form = new AirlockRuleForm();
  form.clients = clients;
  form.rule = { id: "r", name: "r", enabled: true, clients: { client: clients[0]?.id ?? "" }, subject: { all: true }, except: {}, classes: ["read"], effect: "deny" };
  const inForce = new AirlockInForce();
  inForce.clients = clients;
  const whatIf = new AirlockWhatIf();
  whatIf.clients = clients;
  whatIf.tools = [];
  for (const el of [form, inForce, whatIf]) {
    const { text } = drawn(el);
    assert.ok(text.includes("https://a.example/c") && text.includes("https://b.example/c"), text);
  }
});

test("a request for access shows the application's whole id beside the name it gave itself", () => {
  const el = new AirlockClients();
  const request = (name: string) => ({
    code: "A", client_id: "https://a.example/apps/\u0430/client.json", name, client_host: "a.example", redirect_host: "b.example", loopback: false, created: "", waiting_seconds: 1,
  });
  const text = (name: string) => draw((el as unknown as { renderRequest: (w: unknown) => unknown }).renderRequest(request(name))).text;
  assert.ok(text("Claude").includes(`${isolated("Claude")} (https://a.example/apps/%D0%B0/client.json)`), text("Claude"));
  assert.ok(text("").includes("https://a.example/apps/%D0%B0/client.json"));
});

test("the log names the event of an access that was issued", () => {
  assert.equal(recordLabel({ seq: 1, time: "", hash: "", event: "grant_issued" }), "Access issued");
});

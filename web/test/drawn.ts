// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// What a view draws, read without a browser: node has no document, so a
// test asks a component for its template and reads the text, the buttons
// and the keys of its lists out of it. Where a node stays or goes in the
// page is Lit's own work and is not shown here.

import "./page-lang.ts";

const g = globalThis as Record<string, unknown>;
const doc = g["document"] as Record<string, unknown>;
doc["querySelector"] ??= () => null;
// Lit makes one when it is loaded; only its drawing walks it.
doc["createTreeWalker"] ??= () => null;
g["window"] ??= globalThis;
// The page's window is an event target; node's global object is none.
const events = new EventTarget();
g["addEventListener"] ??= events.addEventListener.bind(events);
g["removeEventListener"] ??= events.removeEventListener.bind(events);
g["dispatchEvent"] ??= events.dispatchEvent.bind(events);
g["location"] ??= { hash: "", reload: () => undefined };
g["history"] ??= { replaceState: () => undefined };

// answers is what the server says to each path; a function is asked with
// the request's body, and one that throws is a server that refuses.
export const answers = new Map<string, unknown>();
export const sent: { path: string; body: unknown; text: string }[] = [];

g["fetch"] = async (input: unknown, init?: { body?: string }) => {
  const path = String(input).split("?")[0] ?? "";
  const body = init?.body === undefined ? undefined : (JSON.parse(init.body) as unknown);
  if (body !== undefined) {
    sent.push({ path, body, text: init?.body ?? "" });
  }
  const answer = answers.get(path);
  if (answer === undefined) {
    return new Response(JSON.stringify({ error: `no answer for ${path}` }), { status: 500 });
  }
  try {
    const value: unknown = await (typeof answer === "function" ? (answer as (body: unknown) => unknown)(body) : answer);
    return new Response(JSON.stringify(value), { status: 200 });
  } catch (err) {
    return new Response(JSON.stringify({ error: (err as Error).message }), { status: 403 });
  }
};

export interface Button {
  text: string;
  disabled: boolean;
  press: () => void;
}

export interface Drawn {
  text: string;
  html: string;
  buttons: Button[];
  // keys are the keys of every keyed list, in order.
  keys: unknown[];
}

interface Template {
  strings: readonly string[];
  values: unknown[];
}

// draw reads a value a component's render returns.
export function draw(value: unknown): Drawn {
  const handlers: unknown[] = [];
  const keys: unknown[] = [];
  const write = (v: unknown): string => {
    if (v === null || v === undefined || typeof v === "symbol" || typeof v === "boolean") {
      return "";
    }
    if (Array.isArray(v)) {
      return v.map(write).join("");
    }
    if (typeof v !== "object") {
      return String(v);
    }
    if ("_$litDirective$" in v) {
      const args = (v as unknown as { values: unknown[] }).values;
      const [items, key, template] = args;
      if (typeof key === "function" && typeof template === "function") {
        const all = [...(items as Iterable<unknown>)];
        keys.push(...all.map((item, i) => key(item, i) as unknown));
        return all.map((item, i) => write(template(item, i))).join("");
      }
      if (args.length === 2) {
        keys.push(items);
        return write(key);
      }
      return write(items);
    }
    const { strings, values } = v as Template;
    return strings
      .map((s, i) => {
        if (i >= values.length) {
          return s;
        }
        const x = values[i];
        const attribute = /([@.?]?[\w-]+)=["']?$/.exec(s);
        if (attribute === null) {
          return s + write(x);
        }
        if (attribute[1]?.startsWith("@")) {
          return `${s}${handlers.push(x) - 1}`;
        }
        return s + (typeof x === "object" || typeof x === "function" ? "" : String(x));
      })
      .join("");
  };
  const html = write(value);
  const plain = (s: string): string => s.replace(/<[^>]*>/g, " ").replace(/\s+/g, " ").trim();
  const buttons = [...html.matchAll(/<button([^>]*)>([\s\S]*?)<\/button>/g)].map((m) => ({
    text: plain(m[2] ?? ""),
    disabled: /\?disabled=true/.test(m[1] ?? ""),
    press: () => (handlers[Number(/@click=(\d+)/.exec(m[1] ?? "")?.[1])] as (e: unknown) => void)({ detail: 1 }),
  }));
  return { text: plain(html), html, buttons, keys };
}

// settled lets every answered request take effect.
export async function settled(): Promise<void> {
  for (let i = 0; i < 20; i++) {
    await new Promise((done) => setImmediate(done));
  }
}

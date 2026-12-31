// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// The rule set as the form edits it: the text the server checks and
// applies, parsed into plain objects and written back. Nothing here
// decides: the server parses, checks and applies the text, and refuses a
// field it does not know. So the form must never drop one: every object is
// edited in place, and a key the form does not know is written back as it
// was read, for the server to refuse. A form that dropped "except" or
// "enabled" would loosen a rule without a word.
//
// This module imports nothing, so that it runs under node:test as it runs
// in the page.

// A JSON object as parsed: the form reads the fields it knows and keeps
// the rest.
export type Json = null | boolean | number | string | Json[] | { [key: string]: Json };
export type JsonObject = { [key: string]: Json };

// The lists of a selector, as the rule text names them.
export const selectorLists = [
  "entities",
  "domains",
  "devices",
  "areas",
  "floors",
  "labels",
  "device_classes",
  "integrations",
  "entity_categories",
  "statistics",
] as const;
export type SelectorList = (typeof selectorLists)[number];

// The two selectors of a rule.
export type SelectorPart = "subject" | "except";

// The effects, strictest last.
export const effects = ["allow", "ask", "deny"] as const;
export type Effect = (typeof effects)[number];

// A rule set as parsed: the object itself, whose "rules" are the rules.
export interface RuleSet {
  set: JsonObject;
  rules: JsonObject[];
}

// RuleTextError says why a text is not a rule set the form can show.
export class RuleTextError extends Error {}

function isObject(v: Json | undefined): v is JsonObject {
  return typeof v === "object" && v !== null && !Array.isArray(v);
}

// parse reads a rule set. Only the shape the form needs is checked: an
// object whose "rules" is a list of objects. Every other judgement is the
// server's.
export function parse(text: string): RuleSet {
  let set: Json;
  try {
    set = JSON.parse(text) as Json;
  } catch (e) {
    throw new RuleTextError(e instanceof Error ? e.message : String(e));
  }
  if (!isObject(set)) {
    throw new RuleTextError("the rule set is not an object");
  }
  const rules = set["rules"] ?? [];
  if (!Array.isArray(rules) || !rules.every((r) => isObject(r))) {
    throw new RuleTextError("rules is not a list of objects");
  }
  set["rules"] = rules;
  return { set, rules: rules as JsonObject[] };
}

// write returns the text of a rule set: the parsed object with every key,
// known or not, in the order it was read, as the server's file lays it out
// (two spaces).
export function write(rs: RuleSet): string {
  rs.set["rules"] = rs.rules;
  return JSON.stringify(rs.set, null, 2);
}

// text reads a string field; "" where it is absent or not a string.
export function text(rule: JsonObject, key: string): string {
  const v = rule[key];
  return typeof v === "string" ? v : "";
}

// malformed names the fields of the rule whose shape the form cannot edit
// (a selector that is not an object, classes that are not a list): such a
// rule is edited as text, and the server's check says what is wrong. The
// form never replaces such a field: a list where an object belongs could be
// an exception the owner meant.
export function malformed(rule: JsonObject): string[] {
  const out: string[] = [];
  for (const key of ["clients", "subject", "except"]) {
    if (key in rule && !isObject(rule[key])) {
      out.push(key);
    }
  }
  if ("classes" in rule && !Array.isArray(rule["classes"])) {
    out.push("classes");
  }
  return out;
}

// existing returns a selector of the rule as it stands, without changing
// the rule: undefined where it has none or one that is not an object.
function existing(rule: JsonObject, part: SelectorPart): JsonObject | undefined {
  const s = rule[part];
  return isObject(s) ? s : undefined;
}

// selector returns a selector of the rule for an edit, adding an empty one
// where the rule has none. A selector that is not an object is refused,
// never replaced.
export function selector(rule: JsonObject, part: SelectorPart): JsonObject {
  if (part in rule && !isObject(rule[part])) {
    throw new RuleTextError(`${part} is not an object; edit the rule as text`);
  }
  const s = existing(rule, part);
  if (s) {
    return s;
  }
  const made: JsonObject = {};
  rule[part] = made;
  return made;
}

// values returns a list of a selector as strings; a value that is not a
// string is left out of what the form shows, not out of the rule. Reading
// changes nothing.
export function values(rule: JsonObject, part: SelectorPart, list: SelectorList): string[] {
  const v = existing(rule, part)?.[list];
  return Array.isArray(v) ? v.filter((x): x is string => typeof x === "string") : [];
}

// setValues sets a list of a selector; an empty list is removed, as the
// server writes it. Values that are not strings stay where they were.
export function setValues(rule: JsonObject, part: SelectorPart, list: SelectorList, ids: string[]): void {
  const s = selector(rule, part);
  const old = s[list];
  const kept = Array.isArray(old) ? old.filter((x) => typeof x !== "string") : [];
  const next: Json[] = [...kept, ...ids];
  if (next.length === 0) {
    delete s[list];
  } else {
    s[list] = next;
  }
}

// all says whether a selector selects everything.
export function selectsAll(rule: JsonObject, part: SelectorPart): boolean {
  return existing(rule, part)?.["all"] === true;
}

// kindsOf are the kinds of condition a selector gives, none where it selects
// everything. Within one any value is enough, and all of them must apply
// (internal/rules, Selector).
export function kindsOf(rule: JsonObject, part: SelectorPart): SelectorList[] {
  return selectsAll(rule, part) ? [] : selectorLists.filter((list) => values(rule, part, list).length > 0);
}

// setAll sets or clears "all" of a selector; false removes the key, as the
// server writes it.
export function setAll(rule: JsonObject, part: SelectorPart, all: boolean): void {
  const s = selector(rule, part);
  if (all) {
    s["all"] = true;
  } else {
    delete s["all"];
  }
}

// Whom a rule is for: every client, the clients of the profiles it
// names, or the clients it names (ADR 0040).
export type Whom = { kind: "every" } | { kind: "profile"; profiles: string[] } | { kind: "client"; clients: string[] };

// names reads a name of "clients" as the server does: a string is one
// name, "" none; a list is its strings.
export function names(v: unknown): string[] {
  if (typeof v === "string") {
    return v === "" ? [] : [v];
  }
  return Array.isArray(v) ? v.filter((x): x is string => typeof x === "string") : [];
}

export function whom(rule: JsonObject): Whom {
  const c = rule["clients"];
  if (isObject(c)) {
    const clients = names(c["client"]);
    if (clients.length > 0) {
      return { kind: "client", clients };
    }
    const profiles = names(c["profile"]);
    if (profiles.length > 0) {
      return { kind: "profile", profiles };
    }
  }
  return { kind: "every" };
}

// written is a list of names as the server stores it: one name as a
// string, more as a list, so that an untouched rule reads back unchanged.
function written(list: string[]): string | string[] {
  return list.length === 1 ? (list[0] as string) : list;
}

// setWhom sets whom the rule is for, keeping any other key of "clients".
export function setWhom(rule: JsonObject, w: Whom): void {
  if ("clients" in rule && !isObject(rule["clients"])) {
    throw new RuleTextError("clients is not an object; edit the rule as text");
  }
  // An empty list is never written: the server refuses it rather than
  // read it as every client.
  if ((w.kind === "client" && w.clients.length === 0) || (w.kind === "profile" && w.profiles.length === 0)) {
    throw new RuleTextError("a rule names at least one client or profile");
  }
  const old = rule["clients"];
  const c: JsonObject = isObject(old) ? old : {};
  delete c["client"];
  delete c["profile"];
  if (w.kind === "client") {
    c["client"] = written(w.clients);
  } else if (w.kind === "profile") {
    c["profile"] = written(w.profiles);
  }
  rule["clients"] = c;
}

// classes returns the rule's classes as strings.
export function classes(rule: JsonObject): string[] {
  const v = rule["classes"];
  return Array.isArray(v) ? v.filter((x): x is string => typeof x === "string") : [];
}

// setClasses sets the rule's classes; values that are not strings stay.
export function setClasses(rule: JsonObject, cs: string[]): void {
  if ("classes" in rule && !Array.isArray(rule["classes"])) {
    throw new RuleTextError("classes is not a list; edit the rule as text");
  }
  const old = rule["classes"];
  const kept = Array.isArray(old) ? old.filter((x) => typeof x !== "string") : [];
  rule["classes"] = [...kept, ...cs];
}

// newRule returns a rule that selects nothing and denies, disabled: a rule
// the owner has not finished can never open anything.
export function newRule(rs: RuleSet, name: string): JsonObject {
  const taken = new Set(rs.rules.map((r) => text(r, "id")));
  const base =
    name
      .toLowerCase()
      .normalize("NFKD")
      .replace(/[^a-z0-9]+/g, "-")
      .replace(/^-+|-+$/g, "") || "rule";
  let id = base;
  for (let i = 2; taken.has(id); i++) {
    id = `${base}-${i}`;
  }
  return { id, name, enabled: false, clients: {}, subject: {}, except: {}, classes: [], effect: "deny" };
}

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { de } from "./de.js";
import { en } from "./en.js";
import { counted, fill, type PluralBase } from "./plural.js";

export type Key = keyof typeof en;

// lang is the page's language, read once from the root element: the server
// chooses it and writes it there. The browser's
// own language is never read, so the page and the server cannot disagree.
// German for any "de" tag, English for everything else.
export const lang: "en" | "de" =
  (document.documentElement.lang || "").toLowerCase().split("-")[0] === "de" ? "de" : "en";

const table: Record<Key, string> = lang === "de" ? de : en;

// known tells whether a key the server sent is one this page has a text
// for. A key it does not know is shown by the text the server sent along.
export function known(key: string): key is Key {
  return Object.hasOwn(en, key);
}

// t returns the text for key in the page's language with each {name}
// replaced by its parameter. A parameter that is not given leaves its
// placeholder visible, so a missing value shows instead of vanishing.
export function t(key: Key, params?: Record<string, string | number>): string {
  return fill(table[key], params);
}

// tn returns the text that counts: the form of key for count in the page's
// language ("1 Entität", "2 Entitäten"), with {count} and params filled.
export function tn(key: PluralBase<typeof en>, count: number, params?: Record<string, string | number>): string {
  return counted(table, lang, key, count, params);
}

const formatter = new Intl.DateTimeFormat(lang, { dateStyle: "medium", timeStyle: "medium" });

// formatTime shows a time the server sent in the page's language and the
// browser's time zone. A text that is not a time is shown as it came, so a
// malformed record stays readable instead of breaking the view.
export function formatTime(iso: string): string {
  const date = new Date(iso);
  if (iso === "" || Number.isNaN(date.getTime())) {
    return iso;
  }
  return formatter.format(date);
}

// utcTitle is the time as the server holds it, in UTC to the second, for the
// tooltip of a formatted time.
export function utcTitle(iso: string): string {
  if (iso === "") {
    return "";
  }
  return iso.replace("T", " ").replace(/(\.\d+)?Z$/, "") + " UTC";
}

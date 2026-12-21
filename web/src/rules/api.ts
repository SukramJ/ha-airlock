// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { getJSON, getRuleSet } from "../api.js";
import type { SelectorList } from "./rule-text.js";

// A value a selector can hold, with Home Assistant's name for it (text from
// Home Assistant: shown, never decided on), the entities a selector of
// that value alone would match, and whether Home Assistant knows it.
export interface NameItem {
  id: string;
  name?: string;
  count: number;
  // series counts the external statistics an integration is the source
  // of (ADR 0044); absent where there are none.
  series?: number;
  known: boolean;
}

interface NameList {
  items: NameItem[];
  total: number;
}

// getNames reads the values of a selector list whose id or name contains q.
export function getNames(kind: SelectorList, q: string, limit = 50): Promise<NameList> {
  const query = new URLSearchParams({ kind, limit: String(limit) });
  if (q) {
    query.set("q", q);
  }
  return getJSON<NameList>(`api/v1/names?${query.toString()}`);
}

// getNamed reads exactly the values a rule names, each marked known or not.
export function getNamed(kind: SelectorList, ids: string[]): Promise<NameList> {
  const query = new URLSearchParams({ kind });
  for (const id of ids) {
    query.append("ids", id);
  }
  return getJSON<NameList>(`api/v1/names?${query.toString()}`);
}

// A class of call a rule can govern, with the effects a rule governing it
// may have.
export interface ClassOffered {
  class: string;
  effects: string[];
  // whole says a rule over the class selects all, with no exception: a
  // system action has no subject to select.
  whole: boolean;
  // local_only says the class is closed to the remote profile before the
  // rules: a rule naming that profile decides nothing for it.
  local_only: boolean;
}

// getClasses reads the classes the server offers with the rule set.
export async function getClasses(): Promise<ClassOffered[]> {
  return (await getRuleSet()).classes;
}

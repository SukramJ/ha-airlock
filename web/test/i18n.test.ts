// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// The page's words: counted texts take the form of their count (guard W1),
// and no text uses a word of the developer's inside view (guard W2).

import assert from "node:assert/strict";
import { test } from "node:test";

import { de } from "../src/i18n/de.ts";
import { en } from "../src/i18n/en.ts";
import { counted } from "../src/i18n/plural.ts";

test("a count of one takes the singular, any other count the plural", () => {
  assert.equal(counted(de, "de", "rules.form.count", 1), "1 Entität");
  assert.equal(counted(de, "de", "rules.form.count", 2), "2 Entitäten");
  assert.equal(counted(de, "de", "rules.form.count", 0), "0 Entitäten");
  assert.equal(counted(en, "en", "rules.form.count", 1), "1 entity");
  assert.equal(counted(en, "en", "rules.form.count", 2), "2 entities");
});

test("a counted text fills its further parameters", () => {
  assert.equal(counted(de, "de", "rules.filter.count", 1, { shown: 1 }), "1 von 1 Regel");
  assert.equal(counted(en, "en", "rules.bar.summary", 3, { removed: 1 }), "3 rules added or changed, 1 removed");
});

test("every counted text has its singular and its plural in both languages", () => {
  for (const table of [en, de] as Record<string, string>[]) {
    for (const key of Object.keys(table)) {
      if (key.endsWith(".one")) {
        assert.ok(Object.hasOwn(table, `${key.slice(0, -4)}.other`), `${key} has no .other`);
      }
    }
  }
});

// The words the owner does not use for what they see (notes/page-polish-plan.md,
// section 1.2), in German and in English. "Geräteklasse" and "device class"
// are Home Assistant's own words and stay.
const inside: [string, Record<string, string>, RegExp[]][] = [
  ["de", de, [/Entwurf/i, /Hash/i, /(?<!Geräte)klasse/i, /Client/i, /Journal/i, /markiert/i, /Not-Aus/i, /Durchspielen/i]],
  [
    "en",
    en,
    [/\bdraft/i, /\bhash/i, /(?<!device )\bclass(es)?\b/i, /\bclient/i, /\bjournal/i, /\bflagged\b/i, /kill switch/i, /\bforesee/i],
  ],
];

// A placeholder is a parameter's name, not a word the reader sees.
test("no text of the page uses a word of the developer's inside view", () => {
  const found: string[] = [];
  for (const [lang, table, words] of inside) {
    for (const [key, text] of Object.entries(table)) {
      const shown = text.replace(/\{\w+\}/g, "");
      for (const word of words) {
        if (word.test(shown)) {
          found.push(`${lang} ${key} (${word.source}): ${JSON.stringify(text)}`);
        }
      }
    }
  }
  assert.deepEqual(found, []);
});

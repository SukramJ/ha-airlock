// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// The plural forms of a catalogue, free of the document so a test can run
// them: a counted text has a key per form, "<key>.one" and "<key>.other",
// and Intl.PluralRules of the page's language picks the form. English and
// German know only these two forms; a form a catalogue does not hold falls
// back to "other".

// PluralBase is every base key K for which the catalogue C holds both
// "K.one" and "K.other".
export type PluralBase<C> = {
  [K in keyof C & string]: K extends `${infer B}.other` ? (`${B}.one` extends keyof C ? B : never) : never;
}[keyof C & string];

// fill replaces each {name} in text by its parameter. A parameter that is
// not given leaves its placeholder visible, so a missing value shows
// instead of vanishing.
export function fill(text: string, params?: Record<string, string | number>): string {
  if (params === undefined) {
    return text;
  }
  return text.replace(/\{(\w+)\}/g, (whole, name: string) =>
    Object.hasOwn(params, name) ? String(params[name]) : whole,
  );
}

// counted returns the form of base for count in lang, with {count} and
// each further parameter filled.
export function counted<C extends Record<string, string>>(
  table: C,
  lang: string,
  base: PluralBase<C>,
  count: number,
  params?: Record<string, string | number>,
): string {
  const form = new Intl.PluralRules(lang).select(count);
  const text = table[`${base}.${form}`] ?? table[`${base}.other`] ?? base;
  return fill(text, { count, ...params });
}

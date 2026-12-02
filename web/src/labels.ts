// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { known, t } from "./i18n/index.js";

// The page's words for the values the server and the rules hold raw: an
// effect, a type of access, a kind of configuration, an audit record's
// event and decision. The stored value never changes; only how it is shown.
// A value the page does not know is shown as it came, so a new value on
// the server stays readable instead of vanishing.

// label returns the text of prefix + value where the catalogue has one.
function label(prefix: string, value: string): string | undefined {
  const key = `${prefix}${value}`;
  return known(key) ? t(key) : undefined;
}

// effectLabel names an effect of the rules: allow, ask, deny.
export function effectLabel(effect: string): string {
  return label("label.effect.", effect) ?? effect;
}

// configurePrefix opens the type of access that changes one kind of
// configuration (internal/rules: Configure).
const configurePrefix = "configure:";

// classLabel names a type of access: read, control, diagnose, or the change
// of one kind of configuration ("Helfer ändern").
export function classLabel(klass: string): string {
  if (klass.startsWith(configurePrefix)) {
    const kind = klass.slice(configurePrefix.length);
    const kinds = label("label.kinds.", kind);
    return kinds === undefined ? klass : t("label.class.configure", { kinds });
  }
  return label("label.class.", klass) ?? klass;
}

// kindLabel names one object of a kind of configuration ("Automation").
export function kindLabel(kind: string): string {
  return label("label.kind.", kind) ?? kind;
}

// named puts a name in the page's quotation marks.
export function named(name: string): string {
  return t("label.named", { name });
}

// objectLabel names one object for a sentence: its kind and its name where
// one was read, else its kind and its identifier.
export function objectLabel(kind: string, object: string, name?: string): string {
  const what = name ? named(name) : object;
  return what ? `${kindLabel(kind)} ${what}` : kindLabel(kind);
}

// eventLabel names an audit record's event.
export function eventLabel(event: string): string {
  return label("label.event.", event) ?? event;
}

// profilePrefix opens the decision of a client's approval, which names the
// profile it was approved with (internal/oauth: the approval's record).
const profilePrefix = "profile ";

// decisionLabel names an audit record's decision: an effect of the rules,
// what an administrator decided, or why the gate stopped a call.
export function decisionLabel(decision: string): string {
  if (decision.startsWith(profilePrefix)) {
    return t("label.decision.profile", { profile: decision.slice(profilePrefix.length) });
  }
  return label("label.effect.", decision) ?? label("label.decision.", decision) ?? label("stop.", decision) ?? decision;
}

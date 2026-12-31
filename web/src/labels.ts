// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import type { AuditRecord, SessionScope } from "./api.js";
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

// useLabel says what a configuration or a run does with an entity: it
// switches it, reads it or, where the entity is a recipient, sends it a
// message (ADR 0055).
export function useLabel(use: "control" | "read", entity: string): string {
  return t(use === "control" && entity.startsWith("notify.") ? "approvals.use.notify" : `approvals.use.${use}`);
}

// isolated sets a text of an application or of Home Assistant apart where it
// stands inside a sentence, so that a name written from right to left does
// not turn what stands beside it. The server writes the characters that
// could end the isolation as escapes.
export function isolated(text: string): string {
  return text === "" ? "" : `\u2068${text}\u2069`;
}

// applicationLabel names an application by the name it gave itself, which
// two can share, and its id, which is its own. An id is an address and what
// requests name it by, so it comes as it is; what is not ASCII in it is
// shown percent-encoded, as in any address.
export function applicationLabel(id: string, name?: string): string {
  const shown = id.replace(/[^\x20-\x7e]/gu, encodeURIComponent);
  return name ? `${isolated(name)} (${shown})` : shown;
}

// named puts a name in the page's quotation marks.
export function named(name: string): string {
  return t("label.named", { name: isolated(name) });
}

// objectLabel names one object for a sentence: its kind and its name where
// one was read, else its kind and its identifier.
export function objectLabel(kind: string, object: string, name?: string): string {
  const what = name ? named(name) : isolated(object);
  return what ? `${kindLabel(kind)} ${what}` : kindLabel(kind);
}

// scopeLabel names what a work session covers.
export function scopeLabel(scope: SessionScope): string {
  const parts = (["registries", "dashboards", "acting", "existing", "backup", "control"] as const)
    .filter((name) => scope[name])
    .map((name) => t(`session.scope.${name}`));
  if (scope.apps?.length) {
    parts.push(t("session.scope.apps_named", { apps: scope.apps.join(", ") }));
  }
  return parts.join("; ");
}

// sessionClient names the application a work session is for.
export function sessionClient(s: { client: string; client_name?: string }): string {
  return applicationLabel(s.client, s.client_name);
}

// endReason says why a work session ended.
export function endReason(reason: string): string {
  return label("session.reason.", reason) ?? reason;
}

// eventLabel names an audit record's event.
export function eventLabel(event: string): string {
  return label("label.event.", event) ?? event;
}

// outcomeUnknown is the event of the record the server writes for an
// announced write whose outcome it could not record before it stopped.
const outcomeUnknown = "outcome_unknown";

// recordLabel names an audit record. An announcement is named as one,
// never with the words of its event, which say the write was done: the
// announcement is written before the write is made.
export function recordLabel(r: Pick<AuditRecord, "event" | "phase">): string {
  if (r.phase === "intent") {
    return label("label.announced.", r.event) ?? t("label.announced_as", { event: r.event });
  }
  return eventLabel(r.event);
}

// PairState is where a record stands in the pairing of announced writes:
// alone outside any pair, announced with its outcome recorded, open with
// no outcome yet, unknown where the outcome is not known, outcome where it
// is the result of an announcement.
export type PairState = "alone" | "announced" | "open" | "unknown" | "outcome";

// pairState reads a record's place in a pair from its phase, the number of
// its announcement and the counterpart the server named; a record without
// them (a refusal, a read) stands alone. The one event read is the record
// of an unknown outcome, which is a warning wherever it stands.
export function pairState(r: Pick<AuditRecord, "event" | "phase" | "intent" | "pair">): PairState {
  if (r.phase === "intent") {
    if (r.pair === undefined) {
      return "open";
    }
    return r.pair.event === outcomeUnknown ? "unknown" : "announced";
  }
  if (r.event === outcomeUnknown) {
    return "unknown";
  }
  return r.intent === undefined ? "alone" : "outcome";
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

// omittedBy names, in parentheses, why the items of a list were left out
// and how many for each cause, as the record counts them (ADR 0036); a
// cause the page does not know is shown by its name.
export function omittedBy(r: AuditRecord): string {
  const by = Object.entries(r.omitted_by ?? {}).sort(([a], [b]) => a.localeCompare(b));
  if (by.length === 0) {
    return "";
  }
  const parts = by.map(([cause, count]) => {
    const key = `audit.omitted_by.${cause}`;
    return known(key) ? t(key, { count }) : `${count} ${cause}`;
  });
  return ` (${parts.join(", ")})`;
}

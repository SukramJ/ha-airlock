// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { css, html, nothing } from "lit";

import { stopText, type Cell, type ChangeView } from "../api.js";
import { t } from "../i18n/index.js";

// How a decision is drawn wherever the page shows one: the effect as a chip,
// the markers for no rule and a raise, then the stop or the deciding rules.
export const cellStyles = css`
  .chip {
    display: inline-block;
    padding: 0 var(--ha-space-2);
    border-radius: 10px;
    color: #ffffff;
    font-weight: var(--ha-font-weight-medium);
  }
  .chip.allow {
    background: var(--success-color);
  }
  .chip.ask {
    background: var(--warning-color);
    color: #141414;
  }
  .chip.deny {
    background: var(--error-color);
  }
  .marker {
    display: inline-block;
    margin-left: var(--ha-space-1);
    padding: 0 var(--ha-space-1);
    border: 1px solid var(--divider-color);
    border-radius: 4px;
    color: var(--secondary-text-color);
  }
  .rules {
    display: block;
    color: var(--secondary-text-color);
  }
`;

// An effect the server did not name is shown as it came, with no colour:
// the page does not guess what it means. A decision taken before the rules
// were asked has no effect; its stop says why.
export function renderCell(cell: Cell) {
  const known = cell.effect === "allow" || cell.effect === "ask" || cell.effect === "deny";
  const rules = cell.rules ?? [];
  return html`${cell.effect
      ? html`<span class="chip ${known ? cell.effect : ""}">${cell.effect}</span>`
      : nothing}${cell.no_match ? html`<span class="marker">${t("cell.no_rule")}</span>` : nothing}${cell.raised
      ? html`<span class="marker">${t("cell.raised")}</span>`
      : nothing}
    ${cell.stop
      ? html`<span class="rules">${t("cell.stop", { stop: stopText(cell.stop) })}</span>`
      : rules.length > 0
        ? html`<span class="rules">${rules.join(", ")}</span>`
        : nothing}`;
}

// How the undo control is drawn in the cards that offer one.
export const undoStyles = css`
  .confirm {
    color: var(--error-color);
    margin: var(--ha-space-2) 0;
  }
  button.stop {
    color: var(--error-color);
    border-color: var(--error-color);
  }
`;

// An undo the page offers: the change, the object it names, and whether
// the change created that object, undefined where the card cannot tell.
// busy is the change an undo waits for, confirm the one waiting for its
// second press; press is both presses, cancel drops the first.
export interface Undo {
  id: string;
  what: string;
  creation: boolean;
  busy: string;
  confirm: string;
  press: () => void;
  cancel: () => void;
}

// renderUndo draws the one undo control of the page. The first press only
// shows what the undo would do in Home Assistant, the second sends it, as
// the kill switch's release and the rules' Apply do: an undo of a creation
// deletes the object, which a single stray press must not do.
export function renderUndo(u: Undo) {
  if (u.confirm !== u.id) {
    return html`<button ?disabled=${u.busy !== ""} @click=${u.press}>
      ${u.busy === u.id ? t("changes.button.undoing") : t("changes.button.undo")}
    </button>`;
  }
  const effect = u.creation
    ? t("changes.undo.deletes", { what: u.what })
    : t("changes.undo.restores", { what: u.what });
  return html`<p class="confirm" role="alert">${effect}</p>
    <button class="stop" ?disabled=${u.busy !== ""} @click=${u.press}>${t("changes.button.undo_confirm")}</button>
    <button @click=${u.cancel}>${t("common.cancel")}</button>`;
}

// How the pager is drawn in the cards that show a long list a page at a
// time.
export const pagerStyles = css`
  .pager {
    display: flex;
    flex-wrap: wrap;
    gap: var(--ha-space-2);
    margin: var(--ha-space-3) 0;
  }
`;

// A long list the server hands out a page at a time. first names the way
// back to the first page, next the way on; atFirst says the first page is
// shown, which makes the first button a reload; more says the server named
// a following page. toFirst and toNext ask the server, which alone knows
// where a page begins.
export interface Pager {
  first: string;
  next: string;
  atFirst: boolean;
  more: boolean;
  loading: boolean;
  toFirst: () => void;
  toNext: () => void;
}

// renderPager draws the one pager of the page: back to the first page, and
// on to the page the server's cursor names.
export function renderPager(p: Pager) {
  return html`<div class="pager">
    <button type="button" ?disabled=${p.loading} @click=${p.toFirst}>
      ${p.atFirst ? t("pager.reload") : p.first}
    </button>
    <button type="button" ?disabled=${p.loading || !p.more} @click=${p.toNext}>${p.next}</button>
  </div>`;
}

// changeTitle names what a change did to which object, by the object's
// names in the recorded states where the server read them: "automation
// A → B changed (automation.x)" for a rename, the one name otherwise. A
// change whose states name nothing, or that names no object, keeps the
// kind and the object alone.
export function changeTitle(v: ChangeView): string {
  const object = v.object ?? "";
  const before = v.name_before ?? "";
  const after = v.name_after ?? "";
  const what = `${v.kind}${object ? ` ${object}` : ""}`;
  if (v.creation) {
    return object && after
      ? t("changes.title.created_named", { kind: v.kind, name: after, object })
      : t("changes.title.created", { what });
  }
  if (v.deletion) {
    return object && before
      ? t("changes.title.deleted_named", { kind: v.kind, name: before, object })
      : t("changes.title.deleted", { what });
  }
  if (object && before && after && before !== after) {
    return t("changes.title.renamed", { kind: v.kind, before, after, object });
  }
  const name = after || before;
  return object && name
    ? t("changes.title.changed_named", { kind: v.kind, name, object })
    : t("changes.title.changed", { what });
}

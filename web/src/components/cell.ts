// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { css, html, nothing } from "lit";

import { stopText, type Cell, type ChangeView, type Undone } from "../api.js";
import { t } from "../i18n/index.js";
import { effectLabel, isolated, kindLabel, named } from "../labels.js";

// How an effect is drawn wherever the page shows one, in the rules table
// as in a decision: a dense chip (controls.ts) tinted in the effect's
// colour. A rule's draft mark is the same chip in the warning colour, so
// the two badges of a row read as one kind.
export const effectStyles = css`
  .effect.allow {
    background: color-mix(in srgb, var(--success-color) 20%, transparent);
  }
  .effect.ask {
    background: color-mix(in srgb, var(--warning-color) 20%, transparent);
  }
  .effect.deny {
    background: color-mix(in srgb, var(--error-color) 20%, transparent);
  }
  .draft {
    background: color-mix(in srgb, var(--warning-color) 20%, transparent);
  }
`;

// renderEffect draws an effect in the page's words. An effect the page does
// not know is shown as it came, with no colour: the page does not guess
// what it means.
export function renderEffect(effect: string) {
  const known = effect === "allow" || effect === "ask" || effect === "deny";
  return html`<span class="chip dense effect ${known ? effect : ""}">${effectLabel(effect)}</span>`;
}

// How a decision is drawn wherever the page shows one: the effect, the
// markers for no rule and a raise, then the stop or the deciding rules.
export const cellStyles = css`
  ${effectStyles}
  .marker {
    display: inline-block;
    margin-left: var(--ha-space-1);
    padding: 0 var(--ha-space-1);
    border: 1px solid var(--divider-color);
    border-radius: var(--ha-border-radius-sm);
    color: var(--secondary-text-color);
  }
  .rules {
    display: block;
    color: var(--secondary-text-color);
  }
`;

// A decision taken besides the rules, before them or where they would let
// the call go on, has its stop say why.
export function renderCell(cell: Cell) {
  const rules = cell.rules ?? [];
  return html`${cell.effect ? renderEffect(cell.effect) : nothing}${cell.no_match ? html`<span class="marker">${t("cell.no_rule")}</span>` : nothing}${cell.raised
      ? html`<span class="marker">${t("cell.raised")}</span>`
      : nothing}${cell.by_content ? html`<span class="marker">${t("cell.by_content")}</span>` : nothing}
    ${cell.stop
      ? html`<span class="rules">${t("cell.stop", { stop: stopText(cell.stop) })}</span>`
      : rules.length > 0
        ? html`<span class="rules">${rules.join(", ")}</span>`
        : nothing}`;
}

// jsonText draws a JSON value the server wrote out. Each text in it stands
// apart, so that one written from right to left does not change the order
// of what follows it.
export function jsonText(text: string): unknown {
  if (!/[^\x00-\x7f]/.test(text)) {
    return text;
  }
  return text.split(/("(?:[^"\\]|\\.)*"?)/s).map((part, i) => (i % 2 === 1 ? html`<bdi>${part}</bdi>` : part));
}

// How the undo control is drawn in the cards that offer one.
export const undoStyles = css`
  .confirm {
    color: var(--error-color);
    margin: var(--ha-space-2) 0;
  }
`;

// An undo the page offers: the change, the object it names in the page's
// words (undoObject), and whether
// the change created that object, undefined where the card cannot tell.
// empties says the undo leaves an empty configuration where there was
// none, as the server said it (undo_empties).
// busy is the change an undo waits for, confirm the one waiting for its
// second press; press is both presses, cancel drops the first. held says
// that no press is taken now (hold.ts).
export interface Undo {
  id: string;
  what: string;
  creation: boolean;
  empties?: boolean;
  busy: string;
  held: boolean;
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
    return html`<button ?disabled=${u.busy !== "" || u.held} @click=${u.press}>
      ${u.busy === u.id ? t("changes.button.undoing") : t("changes.button.undo")}
    </button>`;
  }
  const effect = u.creation
    ? t("changes.undo.deletes", { what: u.what })
    : u.empties
      ? t("changes.undo.empties", { what: u.what })
      : t("changes.undo.restores", { what: u.what });
  return html`<p class="confirm" role="alert">${effect}</p>
    <button class="danger" ?disabled=${u.busy !== "" || u.held} @click=${u.press}>${t("changes.button.undo_confirm")}</button>
    <button class="plain" @click=${u.cancel}>${t("common.cancel")}</button>`;
}

// undoObject names the object an undo acts on, as the undo's warning
// says it: the kind in the page's words and the object's name where one
// was read, with its identifier, as two objects can share a name
// ("Automation „Licht aus“ (automation.licht_aus)"), else its identifier.
export function undoObject(kind: string, object: string, name: string): string {
  if (name) {
    return `${kindLabel(kind)} ${named(name)}${object ? ` (${isolated(object)})` : ""}`;
  }
  return object ? `${kindLabel(kind)} ${isolated(object)}` : kindLabel(kind);
}

// changeTitle names what a change did to which object, by the object's
// names in the recorded states where the server read them: "Automation
// „A“ → „B“ geändert (automation.x)" for a rename, the one name otherwise.
// A change whose states name nothing, or that names no object, keeps the
// kind and the object alone.
export function changeTitle(v: ChangeView): string {
  const object = isolated(v.object ?? "");
  const before = isolated(v.name_before ?? "");
  const after = isolated(v.name_after ?? "");
  const kind = kindLabel(v.kind);
  const what = `${kind}${object ? ` ${object}` : ""}`;
  if (v.creation) {
    return object && after
      ? t("changes.title.created_named", { kind, name: after, object })
      : t("changes.title.created", { what });
  }
  if (v.deletion) {
    return object && before
      ? t("changes.title.deleted_named", { kind, name: before, object })
      : t("changes.title.deleted", { what });
  }
  if (object && before && after && before !== after) {
    return t("changes.title.renamed", { kind, before, after, object });
  }
  const name = after || before;
  return object && name
    ? t("changes.title.changed_named", { kind, name, object })
    : t("changes.title.changed", { what });
}

// undoneText is the success notice of an undo: the plain one, or the
// fields of a deleted object's kept entry Home Assistant did not give
// back, as the server named them.
export function undoneText(answer: Undone): string {
  return answer.differs?.length ? t("changes.done_differs", { fields: answer.differs.map(isolated).join(", ") }) : t("changes.done");
}

// renderKept draws, for a deletion, what Home Assistant keeps beside the
// object and gives back on undo, field by field, or that this was not
// recorded, as before helpers' was, and which entities refer
// to it, which the deletion leaves as they are. For a creation or an update
// it draws only what refers to the object, where something does: it acts on
// the change too. The host supplies the table, code and .note styles.
export function renderKept(v: ChangeView) {
  const attached = v.attached ?? [];
  const referrers = v.referrers ?? [];
  const list = html`<ul class="note">
    ${referrers.map((id) => html`<li><code>${id}</code></li>`)}
  </ul>`;
  if (!v.deletion) {
    return referrers.length ? html`<p class="note">${t("changes.referrers.title")}</p>${list}` : nothing;
  }
  return html`${attached.length
      ? html`<p class="note">${t("changes.kept.title")}</p>
          <div class="scroll">
            <table>
              <thead>
                <tr>
                  <th>${t("common.column.field")}</th>
                  <th>${t("changes.kept.column.value")}</th>
                </tr>
              </thead>
              <tbody>
                ${attached.map((r) => html`<tr><td><bdi>${r.field}</bdi></td><td><code>${jsonText(r.value)}</code></td></tr>`)}
              </tbody>
            </table>
          </div>`
      : html`<p class="note">${t("changes.kept.unrecorded")}</p>`}
    <p class="note">${t("changes.referrers.title")}</p>
    ${referrers.length
      ? list
      : html`<p class="note">${t("changes.referrers.none")}</p>`}`;
}

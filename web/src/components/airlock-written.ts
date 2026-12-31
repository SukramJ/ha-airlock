// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html, nothing } from "lit";

import {
  getWritten,
  postUndo,
  stopText,
  type ChangeRow,
  type FacetValue,
  type ListAnswer,
  type WrittenItem,
  type WrittenList,
} from "../api.js";
import { alert, controls } from "../controls.js";
import { Hold } from "../hold.js";
import { formatTime, t, utcTitle } from "../i18n/index.js";
import { applicationLabel, isolated, kindLabel, useLabel } from "../labels.js";
import { clientNames } from "./airlock-audit.js";
import { listStyles, type Facet } from "./airlock-list.js";
import { jsonText, renderUndo, undoObject, undoStyles, undoneText } from "./cell.js";

// why says why an item is flagged or undecided: the rules that denied it,
// or the stop the server named, and the place in the configuration.
// stateLabel names a state facet's value in the page's words, in the short
// form the rules check uses; a value the page does not know stays as it came.
function stateLabel(value: string): string {
  switch (value) {
    case "allowed":
    case "flagged":
    case "undecided":
      return t(`rules.written.state.${value}`);
  }
  return "";
}

function why(w: WrittenItem): string {
  let text: string;
  if (w.decision === "deny") {
    text = w.rules.length > 0 ? t("written.denied", { rules: w.rules.join(", ") }) : t("written.no_rule");
  } else {
    text = w.decision ? stopText(w.decision) : "";
  }
  if (w.place) {
    text += ` ${t("written.at", { place: isolated(w.place) })}`;
  }
  return text;
}

// changedSince says that an item changed in Home Assistant since it was
// written, naming the fields whose rows differ between as written and now.
function changedSince(w: WrittenItem): string {
  const fields = (w.view?.rows ?? []).filter((r) => r.changed).map((r) => isolated(r.field));
  return fields.length > 0
    ? t("written.changed_since_fields", { fields: fields.join(", ") })
    : t("written.changed_since");
}

// The scenes, scripts, automations and dashboards ha-airlock wrote that
// still stand, each decided by the server as a repeated write of its
// present state would be: flagged first, then undecided and allowed, as the server
// orders them, on the one list (facets state, kind and client, filtered by
// the server). The view decides nothing; undo is the changes view's, with
// the standing change. It reads the list again when the page's rulesHash
// moves, so that applied rules show here, and when the page's revision
// moves after an undo; an undo made here is announced as
// airlock-changes-changed. Each list read announces the flagged count of
// the whole list as airlock-written-flagged, which the page shows as the
// badge and the notice. Lit binds every value as text, never as markup.
export class AirlockWritten extends LitElement {
  static override properties = {
    names: { state: true },
    failure: { state: true },
    message: { state: true },
    busy: { state: true },
    confirm: { state: true },
    rulesHash: { attribute: false },
    revision: { attribute: false },
  };

  // names are the approved clients' names by id.
  declare names: Map<string, string>;
  // failure is why the last undo failed; message is the answer to the
  // last undo.
  declare failure: string;
  declare message: string;
  // busy is the change an undo waits for; no other is sent meanwhile.
  declare busy: string;
  // confirm is the change whose undo waits for its second press.
  declare confirm: string;
  // rulesHash is the hash of the rules in force as the page last read it;
  // revision is raised by the page whenever a change was undone on it.
  declare rulesHash: string | undefined;
  declare revision: number | undefined;

  // hold keeps the second press from being the first one's echo, and a
  // press meant for one item from another.
  private readonly hold = new Hold(this);

  private readonly fetchList = (query: URLSearchParams): Promise<ListAnswer<unknown>> => getWritten(query);

  constructor() {
    super();
    this.names = new Map();
    this.failure = "";
    this.message = "";
    this.busy = "";
    this.confirm = "";
    this.rulesHash = undefined;
    this.revision = undefined;
  }

  static override styles = [
    controls,
    undoStyles,
    listStyles,
    css`
    :host {
      display: block;
    }
    p {
      margin: 0 0 var(--ha-space-3);
    }
    section.flagged {
      border-left: 4px solid var(--error-color);
      padding-left: var(--ha-space-3);
    }
    section.undecided {
      border-left: 4px solid var(--warning-color);
      padding-left: var(--ha-space-3);
    }
    .alert {
      margin-bottom: var(--ha-space-3);
    }
    .warn {
      color: var(--error-color);
    }
    small,
    .note {
      color: var(--secondary-text-color);
      font-size: var(--ha-font-size-s);
    }
    ul {
      margin: 0 0 var(--ha-space-2);
      padding-left: var(--ha-space-5);
    }
    .scroll {
      overflow-x: auto;
    }
    table {
      margin: var(--ha-space-2) 0;
    }
    tr.changed td {
      background: var(--secondary-background-color);
    }
    code {
      font-size: var(--ha-font-size-s);
    }
    .top {
      margin-bottom: var(--ha-space-3);
    }
  `,
  ];

  override connectedCallback(): void {
    super.connectedCallback();
    void clientNames().then((names) => (this.names = names));
  }

  // The first value the page sets of either finds the list already
  // loading; only a later one reads it again.
  override updated(changed: Map<string, unknown>): void {
    if (
      (changed.has("rulesHash") && changed.get("rulesHash") !== undefined) ||
      (changed.has("revision") && changed.get("revision") !== undefined)
    ) {
      void this.load();
    }
  }

  // load reads the shown page again.
  private load(): void {
    this.renderRoot.querySelector("airlock-list")?.reload();
  }

  private onAnswer(e: CustomEvent<WrittenList>): void {
    this.hold.start();
    const count = e.detail.flagged;
    this.dispatchEvent(new CustomEvent("airlock-written-flagged", { detail: count, bubbles: true, composed: true }));
  }

  private clientLabel(id: string, name?: string): string {
    return applicationLabel(id, name || this.names.get(id));
  }

  private async undo(change: string): Promise<void> {
    if (this.busy !== "" || this.hold.on) {
      return;
    }
    if (this.confirm !== change) {
      this.confirm = change;
      this.hold.start();
      return;
    }
    this.confirm = "";
    this.busy = change;
    try {
      this.message = undoneText(await postUndo(change));
      this.failure = "";
      this.busy = "";
      // The page raises revision on it, which reads this list again.
      this.dispatchEvent(new CustomEvent("airlock-changes-changed", { bubbles: true, composed: true }));
    } catch (err) {
      this.message = "";
      this.failure = err instanceof Error ? err.message : String(err);
      this.busy = "";
      this.load();
    }
  }

  override render() {
    const facets: Facet[] = [
      { name: "state", label: t("list.facet.state") },
      { name: "kind", label: t("list.facet.kind") },
      { name: "client", label: t("common.label.application") },
    ];
    return html`
      <div class="top">
        <button ?disabled=${this.busy !== ""} @click=${() => this.load()}>${t("written.load")}</button>
      </div>
      ${this.failure ? alert("error", this.failure) : nothing}
      ${this.message ? alert("success", this.message) : nothing}
      <p class="note">${t("written.note")}</p>
      <airlock-list
        view="written"
        route="activity/written"
        layout="chips"
        .empty=${t("written.empty")}
        .facets=${facets}
        .fetch=${this.fetchList}
        .key=${(w: unknown) => (w as WrittenItem).change}
        .renderItem=${(w: unknown) => this.renderItem(w as WrittenItem)}
        .facetLabel=${(facet: string, v: FacetValue) =>
          facet === "client"
            ? this.clientLabel(v.value, v.name)
            : facet === "kind"
              ? kindLabel(v.value)
              : facet === "state"
                ? stateLabel(v.value)
                : ""}
        @airlock-list-answer=${this.onAnswer}
      ></airlock-list>
    `;
  }

  private renderItem(w: WrittenItem) {
    const what = isolated(w.object || w.key || "");
    // The name as Home Assistant holds it now, else as it was written.
    const name = w.view?.name_after || w.view?.name_before || "";
    return html`<section class=${w.state}>
      <p>
        <strong
          >${name && what
            ? t("written.title_named", { kind: kindLabel(w.kind), name: isolated(name), what })
            : t("written.title", { kind: kindLabel(w.kind), what })}</strong
        >
        — <span class=${w.state === "flagged" ? "warn" : ""}>${t(`written.state.${w.state}`)}</span>
        ${w.state === "flagged" || w.state === "undecided" ? html`<br />${why(w)}` : nothing}
        ${w.state === "undecided" && w.reason ? html`<br /><small><bdi>${w.reason}</bdi></small>` : nothing}
        <br /><small
          ><span title=${utcTitle(w.time)}>${formatTime(w.time)}</span> ·
          ${this.clientLabel(w.client, w.client_name)} · ${w.tool}</small
        >
      </p>
      ${w.object ? nothing : html`<p class="note">${t("written.object_unknown")}</p>`}
      ${w.changed_since ? html`<p class="warn">${changedSince(w)}</p>` : nothing}
      ${w.state === "allowed" && w.entities.length > 0
        ? html`<ul>
            ${w.entities.map(
              (e) =>
                html`<li>
                  <code>${e.id}</code>${e.name ? ` (${isolated(e.name)})` : ""} ${e.use ? useLabel(e.use, e.id) : ""}
                  ${e.rules && e.rules.length > 0 ? html`<small>${e.rules.join(", ")}</small>` : nothing}
                </li>`,
            )}
          </ul>`
        : nothing}
      ${w.view
        ? html`<details>
            <summary>${t("written.details")}</summary>
            <div class="scroll">
              <table>
                <thead>
                  <tr>
                    <th>${t("common.column.field")}</th>
                    <th>${t("written.column.written")}</th>
                    <th>${t("written.column.now")}</th>
                  </tr>
                </thead>
                <tbody>
                  ${w.view.rows.map((r) => this.renderRow(r))}
                </tbody>
              </table>
            </div>
          </details>`
        : nothing}
      ${!w.changed_since
        ? renderUndo({
            id: w.change,
            what: undoObject(w.kind, w.object || w.key || "", name),
            creation: w.creation,
            empties: w.undo_empties === true,
            busy: this.busy,
            held: this.hold.on,
            confirm: this.confirm,
            press: () => void this.undo(w.change),
            cancel: () => (this.confirm = ""),
          })
        : nothing}
    </section>`;
  }

  private renderRow(r: ChangeRow) {
    return html`<tr class=${r.changed ? "changed" : ""}>
      <td><bdi>${r.field}</bdi></td>
      <td>${r.in_before ? html`<code>${jsonText(r.before)}</code>` : nothing}</td>
      <td>${r.in_after ? html`<code>${jsonText(r.after)}</code>` : nothing}</td>
    </tr>`;
  }
}

customElements.define("airlock-written", AirlockWritten);

declare global {
  interface HTMLElementTagNameMap {
    "airlock-written": AirlockWritten;
  }
}

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html, nothing } from "lit";

import { getChanges, postUndo, type ChangeRow, type MadeChange } from "../api.js";
import { formatTime, t, utcTitle } from "../i18n/index.js";
import { changeTitle, pagerStyles, renderPager, renderUndo, undoStyles } from "./cell.js";

// objectOf names the object a change is about.
function objectOf(m: MadeChange): string {
  const c = m.change;
  return `${c.kind}${c.object ? ` ${c.object}` : ""}`;
}

// The configuration changes made through ha-airlock, newest first and a
// page at a time, as the
// server laid them out field by field. Undo asks the server, which takes a
// change back only if the object is still as the change left it; this view
// decides nothing and shows what the server answered. An undo that was
// made is announced as airlock-changes-changed, and revision, which the
// page raises on it, reads the list again here and in the written card.
// Lit binds every value as text, never as markup.
export class AirlockChanges extends LitElement {
  static override properties = {
    made: { state: true },
    from: { state: true },
    older: { state: true },
    loading: { state: true },
    error: { state: true },
    failure: { state: true },
    message: { state: true },
    busy: { state: true },
    confirm: { state: true },
    revision: { attribute: false },
  };

  declare made: MadeChange[] | undefined;
  // from is the change the shown page starts before, "" for the newest;
  // older is the server's cursor for the next page, "" when there is none.
  declare from: string;
  declare older: string;
  declare loading: boolean;
  // error is why the list could not be read, failure why the last
  // undo failed. A reload clears only the first, so that a failed
  // press stays on the page.
  declare error: string;
  declare failure: string;
  // message is the answer to the last undo.
  declare message: string;
  // busy is the change an undo is waiting for; no other is sent meanwhile.
  declare busy: string;
  // confirm is the change whose undo waits for its second press.
  declare confirm: string;
  // revision is raised by the page whenever a change was undone anywhere
  // on it; a new value reads the list again.
  declare revision: number | undefined;

  // An answer whose number is no longer the latest is dropped.
  private request = 0;

  constructor() {
    super();
    this.made = undefined;
    this.from = "";
    this.older = "";
    this.loading = false;
    this.error = "";
    this.failure = "";
    this.message = "";
    this.busy = "";
    this.confirm = "";
    this.revision = undefined;
  }

  static override styles = [
    undoStyles,
    pagerStyles,
    css`
    :host {
      display: block;
    }
    p {
      margin: 0 0 var(--ha-space-3);
    }
    section {
      border-top: 1px solid var(--divider-color);
      padding: var(--ha-space-3) 0;
    }
    section:first-of-type {
      border-top: none;
      padding-top: 0;
    }
    button {
      font: inherit;
      color: var(--primary-text-color);
      background: var(--card-background-color);
      border: 1px solid var(--divider-color);
      border-radius: 4px;
      padding: var(--ha-space-1) var(--ha-space-2);
      cursor: pointer;
    }
    button:disabled {
      cursor: default;
      color: var(--secondary-text-color);
    }
    .alert {
      border-left: 4px solid var(--error-color);
      padding: var(--ha-space-2) var(--ha-space-3);
      background: var(--secondary-background-color);
      margin-bottom: var(--ha-space-3);
    }
    .done {
      border-left: 4px solid var(--success-color);
      padding: var(--ha-space-2) var(--ha-space-3);
      background: var(--secondary-background-color);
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
    .scroll {
      overflow-x: auto;
    }
    table {
      border-collapse: collapse;
      width: 100%;
      font-size: var(--ha-font-size-s);
      margin: var(--ha-space-2) 0;
    }
    th,
    td {
      text-align: left;
      vertical-align: top;
      padding: var(--ha-space-1) var(--ha-space-2);
      border-bottom: 1px solid var(--divider-color);
      overflow-wrap: anywhere;
    }
    th {
      color: var(--secondary-text-color);
      font-weight: var(--ha-font-weight-medium);
    }
    tr.changed td {
      background: var(--secondary-background-color);
    }
    code {
      font-size: var(--ha-font-size-s);
    }
  `,
  ];

  override connectedCallback(): void {
    super.connectedCallback();
    void this.load("");
  }

  // The first revision the page sets finds the list already loading.
  override updated(changed: Map<string, unknown>): void {
    if (changed.has("revision") && changed.get("revision") !== undefined) {
      void this.load(this.from);
    }
  }

  // load reads the page older than the change before; "" reads the newest.
  private async load(before: string): Promise<void> {
    const request = ++this.request;
    this.loading = true;
    try {
      const list = await getChanges(before);
      if (request !== this.request) {
        return;
      }
      this.made = list.changes;
      this.from = before;
      this.older = list.older;
      this.error = "";
    } catch (err) {
      if (request === this.request) {
        this.error = err instanceof Error ? err.message : String(err);
      }
    } finally {
      if (request === this.request) {
        this.loading = false;
      }
    }
  }

  private async undo(id: string): Promise<void> {
    if (this.busy !== "") {
      return;
    }
    if (this.confirm !== id) {
      this.confirm = id;
      return;
    }
    this.confirm = "";
    this.busy = id;
    try {
      await postUndo(id);
      this.message = t("changes.done");
      this.failure = "";
      this.busy = "";
      // The page raises revision on it, which reads this list again.
      this.dispatchEvent(new CustomEvent("airlock-changes-changed", { bubbles: true, composed: true }));
    } catch (err) {
      this.message = "";
      this.failure = err instanceof Error ? err.message : String(err);
      this.busy = "";
      await this.load(this.from);
    }
  }

  override render() {
    return html`
      ${this.error ? html`<div class="alert" role="alert">${this.error}</div>` : nothing}
      ${this.failure ? html`<div class="alert" role="alert">${this.failure}</div>` : nothing}
      ${this.message ? html`<div class="done" role="status">${this.message}</div>` : nothing}
      ${this.made ? this.renderList(this.made) : nothing}
    `;
  }

  private renderList(made: MadeChange[]) {
    const pager = renderPager({
      first: t("changes.button.newest"),
      next: t("changes.button.older"),
      atFirst: this.from === "",
      more: this.older !== "",
      loading: this.loading,
      toFirst: () => void this.load(""),
      toNext: () => void this.load(this.older),
    });
    if (made.length === 0) {
      return html`<p>${t("changes.empty")}</p>
        ${this.from !== "" ? pager : nothing}`;
    }
    return html`
      <p class="note">${t("changes.note")}</p>
      ${pager} ${made.map((m) => this.renderChange(m))} ${pager}
    `;
  }

  private renderChange(m: MadeChange) {
    const c = m.change;
    return html`<section>
      <p>
        <strong>${changeTitle(c)}</strong>
        ${m.failed
          ? html`<span class="warn">${t("changes.not_made", { reason: m.failed })}</span>`
          : m.undone
            ? html`${t("changes.undone")} <span title=${utcTitle(m.undone.time)}>${formatTime(m.undone.time)}</span>
                <small title=${m.undone.by}>${t("common.by", { name: m.undone.by_name || m.undone.by })}</small>`
            : nothing}
        ${m.unconfirmed ? html`<span class="warn">${t("changes.unconfirmed", { reason: m.unconfirmed })}</span>` : nothing}
        <br /><small
          ><span title=${utcTitle(m.time)}>${formatTime(m.time)}</span> ·
          ${m.client_name ? `${m.client_name} (${m.client})` : m.client} · ${m.tool}</small
        >
      </p>
      <details>
        <summary>${t("changes.details")}</summary>
        <div class="scroll">
          <table>
            <thead>
              <tr>
                <th>${t("common.column.field")}</th>
                <th>${t("changes.column.before")}</th>
                <th>${t("changes.column.after")}</th>
              </tr>
            </thead>
            <tbody>
              ${c.rows.map((r) => this.renderRow(r))}
            </tbody>
          </table>
        </div>
      </details>
      ${m.undoable
        ? renderUndo({
            id: m.id,
            what: objectOf(m),
            creation: c.creation,
            busy: this.busy,
            confirm: this.confirm,
            press: () => void this.undo(m.id),
            cancel: () => (this.confirm = ""),
          })
        : nothing}
    </section>`;
  }

  private renderRow(r: ChangeRow) {
    return html`<tr class=${r.changed ? "changed" : ""}>
      <td>${r.field}</td>
      <td>${r.in_before ? html`<code>${r.before}</code>` : nothing}</td>
      <td>${r.in_after ? html`<code>${r.after}</code>` : nothing}</td>
    </tr>`;
  }
}

customElements.define("airlock-changes", AirlockChanges);

declare global {
  interface HTMLElementTagNameMap {
    "airlock-changes": AirlockChanges;
  }
}

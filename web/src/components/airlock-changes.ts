// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html, nothing } from "lit";

import { getChanges, postUndo, type ChangeRow, type MadeChange } from "../api.js";

// time shows a change's time in UTC, to the minute.
function time(iso: string): string {
  return iso.replace("T", " ").replace(/:\d\d(\.\d+)?Z$/, "");
}

function verb(m: MadeChange): string {
  if (m.change.creation) {
    return "Created";
  }
  return m.change.deletion ? "Deleted" : "Changed";
}

// The configuration changes made through ha-airlock, newest first, as the
// server laid them out field by field. Undo asks the server, which takes a
// change back only if the object is still as the change left it; this view
// decides nothing and shows what the server answered. Lit binds every value
// as text, never as markup.
export class AirlockChanges extends LitElement {
  static override properties = {
    made: { state: true },
    error: { state: true },
    failure: { state: true },
    message: { state: true },
    busy: { state: true },
  };

  declare made: MadeChange[] | undefined;
  // error is why the list could not be read, failure why the last
  // undo failed. A reload clears only the first, so that a failed
  // press stays on the page.
  declare error: string;
  declare failure: string;
  // message is the answer to the last undo.
  declare message: string;
  // busy is the change an undo is waiting for; no other is sent meanwhile.
  declare busy: string;

  // An answer whose number is no longer the latest is dropped.
  private request = 0;

  constructor() {
    super();
    this.made = undefined;
    this.error = "";
    this.failure = "";
    this.message = "";
    this.busy = "";
  }

  static override styles = css`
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
  `;

  override connectedCallback(): void {
    super.connectedCallback();
    void this.load();
  }

  private async load(): Promise<void> {
    const request = ++this.request;
    try {
      const list = await getChanges();
      if (request !== this.request) {
        return;
      }
      this.made = list.changes;
      this.error = "";
    } catch (err) {
      if (request === this.request) {
        this.error = err instanceof Error ? err.message : String(err);
      }
    }
  }

  private async undo(id: string): Promise<void> {
    if (this.busy !== "") {
      return;
    }
    this.busy = id;
    try {
      await postUndo(id);
      this.message = "Undone. The object is as it was before the change.";
      this.failure = "";
    } catch (err) {
      this.message = "";
      this.failure = err instanceof Error ? err.message : String(err);
    } finally {
      this.busy = "";
      await this.load();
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
    if (made.length === 0) {
      return html`<p>No configuration was changed through ha-airlock.</p>`;
    }
    return html`
      <p class="note">
        Times are UTC. "After" is what Home Assistant held once the change was made, read back by ha-airlock. Undo
        writes "Before" back, and only if the object is still as "After" shows it; that is checked when you press it.
      </p>
      ${made.map((m) => this.renderChange(m))}
    `;
  }

  private renderChange(m: MadeChange) {
    const c = m.change;
    return html`<section>
      <p>
        <strong>${verb(m)} ${c.kind}${c.object ? ` ${c.object}` : ""}</strong>
        ${m.failed
          ? html`<span class="warn">— not made: ${m.failed}</span>`
          : m.undone
            ? html`— undone ${time(m.undone.time)} <small>by ${m.undone.by}</small>`
            : nothing}
        <br /><small
          >${time(m.time)} · ${m.client_name ? `${m.client_name} (${m.client})` : m.client} · ${m.tool}</small
        >
      </p>
      <details>
        <summary>Before and after</summary>
        <div class="scroll">
          <table>
            <thead>
              <tr>
                <th>Field</th>
                <th>Before</th>
                <th>After</th>
              </tr>
            </thead>
            <tbody>
              ${c.rows.map((r) => this.renderRow(r))}
            </tbody>
          </table>
        </div>
      </details>
      ${m.undoable
        ? html`<button ?disabled=${this.busy !== ""} @click=${() => void this.undo(m.id)}>
            ${this.busy === m.id ? "Undoing …" : "Undo"}
          </button>`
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

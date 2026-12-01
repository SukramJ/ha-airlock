// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html, nothing } from "lit";

import { getWritten, postUndo, stopText, type ChangeRow, type WrittenItem } from "../api.js";
import { formatTime, t, utcTitle } from "../i18n/index.js";

// why says why an item is flagged or undecided: the rules that denied it,
// or the stop the server named, and the place in the configuration.
function why(w: WrittenItem): string {
  let text: string;
  if (w.decision === "deny") {
    text = w.rules.length > 0 ? t("written.denied", { rules: w.rules.join(", ") }) : t("written.no_rule");
  } else {
    text = w.decision ? stopText(w.decision) : "";
  }
  if (w.place) {
    text += ` ${t("written.at", { place: w.place })}`;
  }
  return text;
}

// The scenes, scripts and automations ha-airlock wrote that still stand,
// each decided by the server as a repeated write of its present state
// would be: flagged first, then undecided, allowed and gone, as the server
// orders them. The view decides nothing; undo is the changes view's, with
// the standing change. Lit binds every value as text, never as markup.
export class AirlockWritten extends LitElement {
  static override properties = {
    items: { state: true },
    error: { state: true },
    failure: { state: true },
    message: { state: true },
    busy: { state: true },
  };

  declare items: WrittenItem[] | undefined;
  // error is why the list could not be read, failure why the last undo
  // failed; message is the answer to the last undo.
  declare error: string;
  declare failure: string;
  declare message: string;
  // busy is the change an undo waits for; no other is sent meanwhile.
  declare busy: string;

  // An answer whose number is no longer the latest is dropped.
  private request = 0;

  constructor() {
    super();
    this.items = undefined;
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
    section.flagged {
      border-left: 4px solid var(--error-color);
      padding-left: var(--ha-space-3);
    }
    section.undecided {
      border-left: 4px solid var(--warning-color);
      padding-left: var(--ha-space-3);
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
    ul {
      margin: 0 0 var(--ha-space-2);
      padding-left: var(--ha-space-5);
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
      const list = await getWritten();
      if (request !== this.request) {
        return;
      }
      this.items = list.written;
      this.error = "";
    } catch (err) {
      if (request === this.request) {
        this.error = err instanceof Error ? err.message : String(err);
      }
    }
  }

  private async undo(change: string): Promise<void> {
    if (this.busy !== "") {
      return;
    }
    this.busy = change;
    try {
      await postUndo(change);
      this.message = t("changes.done");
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
      ${this.items ? this.renderList(this.items) : nothing}
      <button ?disabled=${this.busy !== ""} @click=${() => void this.load()}>${t("written.load")}</button>
    `;
  }

  private renderList(items: WrittenItem[]) {
    if (items.length === 0) {
      return html`<p>${t("written.empty")}</p>`;
    }
    return html`
      <p class="note">${t("written.note")}</p>
      ${items.map((w) => this.renderItem(w))}
    `;
  }

  private renderItem(w: WrittenItem) {
    const what = w.object || w.key || "";
    return html`<section class=${w.state}>
      <p>
        <strong>${t("written.title", { kind: w.kind, what })}</strong>
        — <span class=${w.state === "flagged" ? "warn" : ""}>${t(`written.state.${w.state}`)}</span>
        ${w.state === "flagged" || w.state === "undecided" ? html`<br />${why(w)}` : nothing}
        ${w.state === "undecided" && w.reason ? html`<br /><small>${w.reason}</small>` : nothing}
        <br /><small
          ><span title=${utcTitle(w.time)}>${formatTime(w.time)}</span> ·
          ${w.client_name ? `${w.client_name} (${w.client})` : w.client} · ${w.tool}</small
        >
      </p>
      ${w.object ? nothing : html`<p class="note">${t("written.object_unknown")}</p>`}
      ${w.changed_since ? html`<p class="warn">${t("written.changed_since")}</p>` : nothing}
      ${w.state === "allowed" && w.entities.length > 0
        ? html`<ul>
            ${w.entities.map(
              (e) =>
                html`<li>
                  <code>${e.id}</code>${e.name ? ` (${e.name})` : ""} ${e.use ? t(`approvals.use.${e.use}`) : ""}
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
      ${w.state !== "gone" && !w.changed_since
        ? html`<button ?disabled=${this.busy !== ""} @click=${() => void this.undo(w.change)}>
            ${this.busy === w.change ? t("changes.button.undoing") : t("changes.button.undo")}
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

customElements.define("airlock-written", AirlockWritten);

declare global {
  interface HTMLElementTagNameMap {
    "airlock-written": AirlockWritten;
  }
}

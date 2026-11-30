// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html, nothing } from "lit";

import { getAudit, type AuditPage, type AuditRecord } from "../api.js";
import { formatTime, t, utcTitle } from "../i18n/index.js";

// argumentsShown bounds the arguments shown for one record, in characters;
// the file and the API answer hold them in full.
export const argumentsShown = 400;

// shorten returns the arguments as JSON, cut after argumentsShown
// characters. It counts code points, so a cut never splits a character.
export function shorten(args: unknown): string {
  if (args === undefined || args === null) {
    return "";
  }
  const text = JSON.stringify(args);
  const chars = Array.from(text);
  return chars.length > argumentsShown ? `${chars.slice(0, argumentsShown).join("")} …` : text;
}

// The audit log, newest first, a page at a time. The server checks the
// whole chain on every read and says where it breaks; this view only shows
// what it answered. Lit binds every recorded text as text, never as markup.
export class AirlockAudit extends LitElement {
  static override properties = {
    page: { state: true },
    from: { state: true },
    error: { state: true },
    loading: { state: true },
  };

  declare page: AuditPage | undefined;
  // from is the record the shown page starts before; 0 is the newest page.
  declare from: number;
  declare error: string;
  declare loading: boolean;

  // An answer whose number is no longer the latest is dropped, so a slow
  // answer cannot stand for a newer request.
  private request = 0;

  constructor() {
    super();
    this.page = undefined;
    this.from = 0;
    this.error = "";
    this.loading = false;
  }

  static override styles = css`
    :host {
      display: block;
    }
    p {
      margin: 0 0 var(--ha-space-3);
    }
    .nav {
      display: flex;
      flex-wrap: wrap;
      gap: var(--ha-space-2);
      margin-bottom: var(--ha-space-3);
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
    .ok {
      color: var(--success-color);
    }
    .alert {
      border-left: 4px solid var(--error-color);
      padding: var(--ha-space-2) var(--ha-space-3);
      background: var(--secondary-background-color);
      margin-bottom: var(--ha-space-3);
    }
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
    }
    th,
    td {
      text-align: left;
      vertical-align: top;
      padding: var(--ha-space-1) var(--ha-space-2);
      border-bottom: 1px solid var(--divider-color);
    }
    th {
      color: var(--secondary-text-color);
      font-weight: var(--ha-font-weight-medium);
      white-space: nowrap;
    }
    td {
      overflow-wrap: anywhere;
    }
    td.nowrap {
      white-space: nowrap;
    }
    code {
      font-size: var(--ha-font-size-s);
    }
    small {
      color: var(--secondary-text-color);
    }
  `;

  override connectedCallback(): void {
    super.connectedCallback();
    void this.load(0);
  }

  private async load(before: number): Promise<void> {
    const request = ++this.request;
    this.loading = true;
    try {
      const page = await getAudit(before);
      if (request !== this.request) {
        return;
      }
      this.page = page;
      this.from = before;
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

  override render() {
    const page = this.page;
    return html`
      ${this.error ? html`<div class="alert" role="alert">${this.error}</div>` : nothing}
      ${page ? this.renderPage(page) : nothing}
    `;
  }

  private renderPage(page: AuditPage) {
    return html`
      ${page.broken
        ? html`<div class="alert" role="alert">
            <strong>${t("audit.broken.title")}</strong> ${t("audit.broken.detail", { reason: page.broken })}
          </div>`
        : html`<p class="ok">
            ${t("audit.intact", { count: page.verified })}
          </p>`}
      <p class="note">${t("audit.note")}</p>
      <div class="nav">
        <button ?disabled=${this.loading} @click=${() => void this.load(0)}>
          ${this.from === 0 ? t("audit.button.reload") : t("audit.button.newest")}
        </button>
        <button ?disabled=${this.loading || page.older === 0} @click=${() => void this.load(page.older)}>
          ${t("audit.button.older")}
        </button>
      </div>
      <div class="scroll">
        <table>
          <thead>
            <tr>
              <th>#</th>
              <th>${t("audit.column.time")}</th>
              <th>${t("audit.column.event")}</th>
              <th>${t("common.label.application")}</th>
              <th>${t("audit.column.tool")}</th>
              <th>${t("audit.column.decision")}</th>
              <th>${t("audit.column.result")}</th>
            </tr>
          </thead>
          <tbody>
            ${page.records.length === 0
              ? html`<tr>
                  <td colspan="7">${this.from === 0 ? t("audit.empty") : t("audit.empty_older")}</td>
                </tr>`
              : page.records.map((r) => this.renderRecord(r))}
          </tbody>
        </table>
      </div>
    `;
  }

  private renderRecord(r: AuditRecord) {
    const args = shorten(r.arguments);
    const rules = r.rules ?? [];
    return html`<tr>
      <td class="nowrap">${r.seq}</td>
      <td class="nowrap" title=${utcTitle(r.time)}>${formatTime(r.time)}</td>
      <td>${r.event}</td>
      <td>${r.client ?? ""}${r.approver ? html`<br /><small>${t("common.by", { name: r.approver })}</small>` : nothing}</td>
      <td>${r.tool ?? ""}${args ? html`<br /><code>${args}</code>` : nothing}</td>
      <td>
        ${r.decision ?? ""}${r.omitted ? ` · ${t("audit.omitted", { count: r.omitted })}` : ""}
        ${rules.length > 0 ? html`<br /><small>${rules.join(", ")}</small>` : nothing}
      </td>
      <td>
        ${r.result ?? ""}${r.duration_ms ? html`<br /><small>${t("audit.duration", { ms: r.duration_ms })}</small>` : nothing}
      </td>
    </tr>`;
  }
}

customElements.define("airlock-audit", AirlockAudit);

declare global {
  interface HTMLElementTagNameMap {
    "airlock-audit": AirlockAudit;
  }
}

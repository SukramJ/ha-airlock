// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html, nothing } from "lit";

import { getAudit, type AuditPage, type AuditRecord } from "../api.js";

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

// time shows a record's time in UTC, to the second, as the log holds it.
function time(iso: string): string {
  return iso.replace("T", " ").replace(/(\.\d+)?Z$/, "");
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
            <strong>The audit log is not intact.</strong> ${page.broken}. The records below are the ones before the
            break.
          </div>`
        : html`<p class="ok">
            The chain holds for all ${page.verified} records, and the file ends with the last line this server wrote.
          </p>`}
      <p class="note">
        Times are UTC. Arguments are shown as recorded, after redaction, and shortened here; the file holds them in
        full.
      </p>
      <div class="nav">
        <button ?disabled=${this.loading} @click=${() => void this.load(0)}>
          ${this.from === 0 ? "Reload" : "Newest"}
        </button>
        <button ?disabled=${this.loading || page.older === 0} @click=${() => void this.load(page.older)}>
          Older records
        </button>
      </div>
      <div class="scroll">
        <table>
          <thead>
            <tr>
              <th>#</th>
              <th>Time</th>
              <th>Event</th>
              <th>Application</th>
              <th>Tool</th>
              <th>Decision</th>
              <th>Result</th>
            </tr>
          </thead>
          <tbody>
            ${page.records.length === 0
              ? html`<tr>
                  <td colspan="7">${this.from === 0 ? "Nothing is recorded yet." : "No older record."}</td>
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
      <td class="nowrap">${time(r.time)}</td>
      <td>${r.event}</td>
      <td>${r.client ?? ""}${r.approver ? html`<br /><small>by ${r.approver}</small>` : nothing}</td>
      <td>${r.tool ?? ""}${args ? html`<br /><code>${args}</code>` : nothing}</td>
      <td>
        ${r.decision ?? ""}${r.omitted ? ` · ${r.omitted} omitted` : ""}
        ${rules.length > 0 ? html`<br /><small>${rules.join(", ")}</small>` : nothing}
      </td>
      <td>
        ${r.result ?? ""}${r.duration_ms ? html`<br /><small>${r.duration_ms} ms</small>` : nothing}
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

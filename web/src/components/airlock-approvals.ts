// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html, nothing } from "lit";

import { getApprovals, postDecision, type ChangeRow, type WaitingCall } from "../api.js";

// refreshEvery is how often the list is read again while the view is on
// the page: a call parked after the page was opened appears without a
// reload, well within the time it waits.
const refreshEvery = 10_000;

function age(seconds: number): string {
  if (seconds < 60) {
    return `${seconds} s`;
  }
  return `${Math.floor(seconds / 60)} min ${seconds % 60} s`;
}

function verb(call: WaitingCall): string {
  if (!call.change) {
    return "";
  }
  if (call.change.creation) {
    return "Creates";
  }
  return call.change.deletion ? "Deletes" : "Changes";
}

// The tool calls that wait for the administrator's decision, oldest first,
// as the server lists them. Approve and Deny send the decision to the
// server, which records it in the audit log and binds it to exactly this
// call; this view decides nothing itself. Lit binds every value as text,
// never as markup: names, states and arguments come from Home Assistant
// and the client.
export class AirlockApprovals extends LitElement {
  static override properties = {
    waiting: { state: true },
    error: { state: true },
    failure: { state: true },
    message: { state: true },
    busy: { state: true },
  };

  declare waiting: WaitingCall[] | undefined;
  // error is why the list could not be read, failure why the last
  // decision failed. A reload clears only the first, so that a failed
  // press stays on the page.
  declare error: string;
  declare failure: string;
  // message is the answer to the last decision.
  declare message: string;
  // busy is the call a decision is waiting for; no other is sent meanwhile.
  declare busy: string;

  // An answer whose number is no longer the latest is dropped.
  private request = 0;
  // timer reads the list again; it runs while the view is connected and is
  // stopped when it is taken off the page.
  private timer: number | undefined;

  constructor() {
    super();
    this.waiting = undefined;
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
    dl {
      display: grid;
      grid-template-columns: max-content 1fr;
      gap: var(--ha-space-1) var(--ha-space-4);
      margin: 0 0 var(--ha-space-3);
    }
    dt {
      color: var(--secondary-text-color);
    }
    dd {
      margin: 0;
      overflow-wrap: anywhere;
    }
    button {
      font: inherit;
      color: var(--primary-text-color);
      background: var(--card-background-color);
      border: 1px solid var(--divider-color);
      border-radius: 4px;
      padding: var(--ha-space-1) var(--ha-space-2);
      margin-right: var(--ha-space-2);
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
      overflow-wrap: anywhere;
      white-space: pre-wrap;
    }
  `;

  override connectedCallback(): void {
    super.connectedCallback();
    void this.load();
    this.timer = window.setInterval(() => {
      if (this.busy === "") {
        void this.load();
      }
    }, refreshEvery);
  }

  override disconnectedCallback(): void {
    super.disconnectedCallback();
    window.clearInterval(this.timer);
    this.timer = undefined;
  }

  private async load(): Promise<void> {
    const request = ++this.request;
    try {
      const list = await getApprovals();
      if (request !== this.request) {
        return;
      }
      this.waiting = list.approvals;
      this.error = "";
    } catch (err) {
      if (request === this.request) {
        this.error = err instanceof Error ? err.message : String(err);
      }
    }
  }

  private async decide(id: string, approve: boolean): Promise<void> {
    if (this.busy !== "") {
      return;
    }
    this.busy = id;
    try {
      await postDecision(id, approve);
      this.message = approve
        ? "Approved. The call runs when the application repeats it."
        : "Denied. The call does not run.";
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
      ${this.waiting ? this.renderList(this.waiting) : nothing}
    `;
  }

  private renderList(waiting: WaitingCall[]) {
    if (waiting.length === 0) {
      return html`<p>No call is waiting.</p>`;
    }
    return waiting.map((c) => this.renderCall(c));
  }

  private renderCall(c: WaitingCall) {
    const change = c.change;
    return html`<section>
      <p><strong>${c.summary}</strong></p>
      <dl>
        ${c.entities.map(
          (e) =>
            html`<dt>Entity</dt>
              <dd>${e.id}${e.name ? ` — ${e.name}` : ""}</dd>
              <dt>State now</dt>
              <dd>${e.known ? e.state : "not known"}</dd>`,
        )}
        ${change
          ? html`<dt>${verb(c)}</dt>
              <dd>${change.kind}${change.object ? ` ${change.object}` : ""}${change.name ? ` — ${change.name}` : ""}</dd>`
          : nothing}
        <dt>Requested by</dt>
        <dd>${c.client_name ? `${c.client_name} (${c.client})` : c.client}</dd>
        <dt>Tool</dt>
        <dd>${c.tool}</dd>
        <dt>Arguments</dt>
        <dd><code>${c.arguments}</code></dd>
        <dt>Waiting since</dt>
        <dd>${age(c.waiting_seconds)}</dd>
      </dl>
      ${change
        ? html`<div class="scroll">
              <table>
                <thead>
                  <tr>
                    <th>Field</th>
                    <th>${change.creation ? "—" : "Now"}</th>
                    <th>${change.deletion ? "—" : "After"}</th>
                  </tr>
                </thead>
                <tbody>
                  ${change.rows.map((r) => this.renderRow(r))}
                </tbody>
              </table>
            </div>
            <p class="note">
              ${change.creation
                ? "This object is new: every value in the table was chosen by the application. "
                : `The column "Now" was read from Home Assistant by ha-airlock${change.deletion ? "" : '; the column "After" is what the application asks for'}. If the object changes before the call runs, the approval does not apply. `}${change.note ??
              ""}
            </p>`
        : nothing}
      <p class="note">
        The line in bold was written by ha-airlock from the arguments, not by the application. The approval is for
        exactly this call, once.
      </p>
      <button ?disabled=${this.busy !== ""} @click=${() => void this.decide(c.id, true)}>
        ${this.busy === c.id ? "Sending …" : "Approve"}
      </button>
      <button ?disabled=${this.busy !== ""} @click=${() => void this.decide(c.id, false)}>Deny</button>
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

customElements.define("airlock-approvals", AirlockApprovals);

declare global {
  interface HTMLElementTagNameMap {
    "airlock-approvals": AirlockApprovals;
  }
}

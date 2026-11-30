// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html, nothing } from "lit";
import { repeat } from "lit/directives/repeat.js";

import {
  getClients,
  getWaitingClients,
  postClientDecision,
  postRevoke,
  type Client,
  type WaitingClient,
  type WaitingClientList,
} from "../api.js";

// refreshEvery is how often the lists are read again while the view is on
// the page: a client that starts its authorization after the page was
// opened appears without a reload.
const refreshEvery = 10_000;

// time shows a time in UTC, to the minute.
function time(iso: string): string {
  return iso.replace("T", " ").replace(/:\d\d(\.\d+)?Z$/, "") + " UTC";
}

function age(seconds: number): string {
  if (seconds < 60) {
    return `${seconds} s`;
  }
  return `${Math.floor(seconds / 60)} min ${seconds % 60} s`;
}

// The applications: those that wait for the administrator to approve them,
// oldest first, and those approved, one entry per grant, newest first, as
// the server lists them. Approve, Deny and Revoke send the decision to the
// server, which records it in the audit log with the administrator; this
// view decides nothing itself. Names and addresses are the applications'
// own: Lit binds them as text, never as markup.
export class AirlockClients extends LitElement {
  static override properties = {
    waiting: { state: true },
    approved: { state: true },
    profiles: { state: true },
    chosen: { state: true },
    confirm: { state: true },
    error: { state: true },
    failure: { state: true },
    message: { state: true },
    busy: { state: true },
  };

  declare waiting: WaitingClient[] | undefined;
  declare approved: Client[] | undefined;
  // profiles are those an approval can grant; chosen is the one picked
  // for each waiting code. Nothing is picked for the administrator: an
  // approval without a choice is not sent.
  declare profiles: string[];
  declare chosen: Record<string, string>;
  // confirm is the grant whose revoke waits for a second press.
  declare confirm: string;
  // error is why the lists could not be read, failure why the last press
  // failed. A reload clears only the first, so that a failed press stays
  // on the page.
  declare error: string;
  declare failure: string;
  declare message: string;
  // busy is the code or grant a press is waiting for; no other is sent
  // meanwhile.
  declare busy: string;

  // An answer whose number is no longer the latest is dropped.
  private request = 0;
  // timer reads the lists again; it runs while the view is connected and
  // is stopped when it is taken off the page.
  private timer: number | undefined;

  constructor() {
    super();
    this.waiting = undefined;
    this.approved = undefined;
    this.profiles = [];
    this.chosen = {};
    this.confirm = "";
    this.error = "";
    this.failure = "";
    this.message = "";
    this.busy = "";
  }

  static override styles = css`
    :host {
      display: block;
    }
    h3 {
      font-size: var(--ha-font-size-m);
      font-weight: var(--ha-font-weight-medium);
      margin: var(--ha-space-3) 0 var(--ha-space-2);
    }
    h3:first-of-type {
      margin-top: 0;
    }
    p {
      margin: 0 0 var(--ha-space-3);
    }
    section {
      border-top: 1px solid var(--divider-color);
      padding: var(--ha-space-3) 0;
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
    .code {
      font-size: 1.6rem;
      letter-spacing: 0.15em;
      font-weight: var(--ha-font-weight-medium);
      margin-bottom: var(--ha-space-2);
    }
    select,
    button {
      font: inherit;
      color: var(--primary-text-color);
      background: var(--card-background-color);
      border: 1px solid var(--divider-color);
      border-radius: 4px;
      padding: var(--ha-space-1) var(--ha-space-2);
      margin-right: var(--ha-space-2);
    }
    button {
      cursor: pointer;
    }
    button:disabled {
      cursor: default;
      color: var(--secondary-text-color);
    }
    .warn {
      color: var(--error-color);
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
    .note {
      color: var(--secondary-text-color);
      font-size: var(--ha-font-size-s);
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
      const [waiting, approved]: [WaitingClientList, { clients: Client[] }] = await Promise.all([
        getWaitingClients(),
        getClients(),
      ]);
      if (request !== this.request) {
        return;
      }
      this.waiting = waiting.waiting;
      this.profiles = waiting.profiles;
      this.approved = approved.clients ?? [];
      this.error = "";
    } catch (err) {
      if (request === this.request) {
        this.error = err instanceof Error ? err.message : String(err);
      }
    }
  }

  // press sends one decision or revoke and reads the lists again, whatever
  // came of it.
  private async press(key: string, send: () => Promise<string>): Promise<void> {
    if (this.busy !== "") {
      return;
    }
    this.busy = key;
    try {
      this.message = await send();
      this.failure = "";
    } catch (err) {
      this.message = "";
      this.failure = err instanceof Error ? err.message : String(err);
    } finally {
      this.busy = "";
      this.confirm = "";
      await this.load();
    }
  }

  private decide(code: string, approve: boolean): void {
    const profile = approve ? (this.chosen[code] ?? "") : "";
    void this.press(code, async () => {
      await postClientDecision(code, approve, profile);
      return approve
        ? `Approved with the profile ${profile}. The application continues on its own.`
        : "Denied. The application is told so.";
    });
  }

  private revoke(grant: string): void {
    void this.press(grant, async () => {
      await postRevoke(grant);
      return "Access revoked. The application's tokens no longer work.";
    });
  }

  private onProfile(code: string, e: Event): void {
    this.chosen = { ...this.chosen, [code]: (e.target as HTMLSelectElement).value };
  }

  override render() {
    return html`
      ${this.error ? html`<div class="alert" role="alert">${this.error}</div>` : nothing}
      ${this.failure ? html`<div class="alert" role="alert">${this.failure}</div>` : nothing}
      ${this.message ? html`<div class="done" role="status">${this.message}</div>` : nothing}
      ${this.waiting ? this.renderWaiting(this.waiting) : nothing}
      ${this.approved ? this.renderApproved(this.approved) : nothing}
    `;
  }

  // Both lists are keyed by code and grant: a request or grant that leaves
  // the list must not hand its profile select or its confirmation to the
  // one that moves into its place.
  private renderWaiting(waiting: WaitingClient[]) {
    return html`<h3>Waiting for your approval</h3>
      ${waiting.length === 0
        ? html`<p>No application is waiting.</p>`
        : repeat(
            waiting,
            (w) => w.code,
            (w) => this.renderRequest(w),
          )}`;
  }

  private renderRequest(w: WaitingClient) {
    const profile = this.chosen[w.code] ?? "";
    return html`<section>
      <div class="code">${w.code}</div>
      <dl>
        <dt>Application</dt>
        <dd>${w.name || w.client_id}</dd>
        <dt>Identified by</dt>
        <dd>${w.client_host}</dd>
        <dt>Answer goes to</dt>
        <dd>
          ${w.redirect_host}${w.loopback
            ? html` <span class="warn"
                >— an address on the computer running the application. Any program on that computer can claim to
                be this application.</span
              >`
            : nothing}
        </dd>
        <dt>Waiting since</dt>
        <dd>${age(w.waiting_seconds)}</dd>
      </dl>
      <p class="note">
        Approve only if you started this yourself just now and the code above is the one your browser shows.
      </p>
      <label
        >Profile
        <select @change=${(e: Event) => this.onProfile(w.code, e)}>
          <option value="" ?selected=${profile === ""}>choose …</option>
          ${this.profiles.map((p) => html`<option value=${p} ?selected=${p === profile}>${p}</option>`)}
        </select>
      </label>
      <button ?disabled=${this.busy !== "" || profile === ""} @click=${() => this.decide(w.code, true)}>
        ${this.busy === w.code ? "Sending …" : "Approve"}
      </button>
      <button ?disabled=${this.busy !== ""} @click=${() => this.decide(w.code, false)}>Deny</button>
    </section>`;
  }

  private renderApproved(approved: Client[]) {
    return html`<h3>Approved</h3>
      ${approved.length === 0
        ? html`<p>No application is approved.</p>`
        : repeat(
            approved,
            (c) => c.grant,
            (c) => this.renderGrant(c),
          )}`;
  }

  private renderGrant(c: Client) {
    return html`<section>
      <dl>
        <dt>Application</dt>
        <dd>${c.name ? `${c.name} (${c.id})` : c.id}</dd>
        <dt>Profile</dt>
        <dd>${c.profile}</dd>
        <dt>Approved</dt>
        <dd>${time(c.created)}</dd>
        <dt>Last used</dt>
        <dd>${time(c.last_used)}</dd>
      </dl>
      ${this.confirm === c.grant
        ? html`<p>Revoke this access? The application's tokens stop working at once.</p>
            <button ?disabled=${this.busy !== ""} @click=${() => this.revoke(c.grant)}>
              ${this.busy === c.grant ? "Sending …" : "Revoke"}
            </button>
            <button ?disabled=${this.busy !== ""} @click=${() => (this.confirm = "")}>Cancel</button>`
        : html`<button ?disabled=${this.busy !== ""} @click=${() => (this.confirm = c.grant)}>Revoke access</button>`}
    </section>`;
  }
}

customElements.define("airlock-clients", AirlockClients);

declare global {
  interface HTMLElementTagNameMap {
    "airlock-clients": AirlockClients;
  }
}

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
import { alert, controls } from "../controls.js";
import { Hold, sameStart } from "../hold.js";
import { formatTime, t, utcTitle } from "../i18n/index.js";
import { applicationLabel } from "../labels.js";

// refreshEvery is how often the lists are read again while the view is on
// the page: a client that starts its authorization after the page was
// opened appears without a reload.
const refreshEvery = 10_000;

function age(seconds: number): string {
  if (seconds < 60) {
    return t("common.age.seconds", { s: seconds });
  }
  return t("common.age.minutes", { m: Math.floor(seconds / 60), s: seconds % 60 });
}

// keys names what both lists show, in the order it stands on the page.
function keys(waiting: WaitingClient[], approved: Client[]): string[] {
  return [...waiting.map((w) => `waiting ${w.code}`), ...approved.map((c) => `grant ${c.grant}`)];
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
  // hold keeps a press meant for one request or grant from another, and the
  // second press of a revocation from being the first one's echo.
  private readonly hold = new Hold(this);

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

  static override styles = [
    controls,
    css`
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
      margin-right: var(--ha-space-2);
    }
    .warn {
      color: var(--error-color);
    }
    .alert {
      margin-bottom: var(--ha-space-3);
    }
    .note {
      color: var(--secondary-text-color);
      font-size: var(--ha-font-size-s);
    }
  `,
  ];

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
      // A request that joins moves the grants below it.
      const shown = this.waiting && this.approved && keys(this.waiting, this.approved);
      if (this.error !== "" || !sameStart(shown, keys(waiting.waiting, approved.clients ?? []))) {
        this.hold.start();
      }
      this.waiting = waiting.waiting;
      this.profiles = waiting.profiles;
      this.approved = approved.clients ?? [];
      this.error = "";
    } catch (err) {
      if (request === this.request) {
        if (this.error === "") {
          this.hold.start();
        }
        this.error = err instanceof Error ? err.message : String(err);
      }
    }
  }

  // press sends one decision or revoke and reads the lists again, whatever
  // came of it.
  private async press(key: string, send: () => Promise<string>): Promise<void> {
    if (this.busy !== "" || this.hold.on) {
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
      this.confirm = "";
      await this.load();
      this.busy = "";
      this.hold.start();
    }
  }

  private decide(code: string, approve: boolean): void {
    const profile = approve ? (this.chosen[code] ?? "") : "";
    void this.press(code, async () => {
      await postClientDecision(code, approve, profile);
      return approve
        ? t("clients.done.approved", { profile })
        : t("clients.done.denied");
    });
  }

  // still says that no press is taken now.
  private still(): boolean {
    return this.busy !== "" || this.hold.on;
  }

  // ask shows what a revocation does; its second press waits a moment.
  private ask(grant: string): void {
    if (this.still()) {
      return;
    }
    this.confirm = grant;
    this.hold.start();
  }

  private revoke(grant: string): void {
    void this.press(grant, async () => {
      await postRevoke(grant);
      return t("clients.done.revoked");
    });
  }

  private onProfile(code: string, e: Event): void {
    this.chosen = { ...this.chosen, [code]: (e.target as HTMLSelectElement).value };
  }

  override render() {
    return html`
      ${this.error ? alert("error", this.error) : nothing}
      ${this.failure ? alert("error", this.failure) : nothing}
      ${this.message ? alert("success", this.message) : nothing}
      ${this.waiting ? this.renderWaiting(this.waiting) : nothing}
      ${this.approved ? this.renderApproved(this.approved) : nothing}
    `;
  }

  // Both lists are keyed by code and grant: a request or grant that leaves
  // the list must not hand its profile select or its confirmation to the
  // one that moves into its place.
  private renderWaiting(waiting: WaitingClient[]) {
    return html`<h3>${t("clients.waiting.heading")}</h3>
      ${waiting.length === 0
        ? html`<p>${t("clients.waiting.empty")}</p>`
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
        <dt>${t("common.label.application")}</dt>
        <dd>${applicationLabel(w.client_id, w.name)}</dd>
        <dt>${t("clients.label.identified_by")}</dt>
        <dd><bdi>${w.client_host}</bdi></dd>
        <dt>${t("clients.label.answer_to")}</dt>
        <dd>
          <bdi>${w.redirect_host}</bdi>${w.loopback
            ? html` <span class="warn">${t("clients.loopback")}</span>`
            : nothing}
        </dd>
        <dt>${t("common.label.waiting_since")}</dt>
        <dd>${age(w.waiting_seconds)}</dd>
      </dl>
      <p class="note">${t("clients.note.approve_only")}</p>
      <label
        >${t("common.label.profile")}
        <select @change=${(e: Event) => this.onProfile(w.code, e)}>
          <option value="" ?selected=${profile === ""}>${t("clients.profile.choose")}</option>
          ${this.profiles.map((p) => html`<option value=${p} ?selected=${p === profile}>${p}</option>`)}
        </select>
      </label>
      ${profile !== "" && profile !== "local" ? html`<p class="note">${t("clients.note.remote")}</p>` : nothing}
      <button class="accent" ?disabled=${this.still() || profile === ""} @click=${() => this.decide(w.code, true)}>
        ${this.busy === w.code ? t("common.sending") : t("common.approve")}
      </button>
      <button ?disabled=${this.still()} @click=${() => this.decide(w.code, false)}>${t("common.deny")}</button>
    </section>`;
  }

  private renderApproved(approved: Client[]) {
    return html`<h3>${t("clients.approved.heading")}</h3>
      ${approved.length === 0
        ? html`<p>${t("clients.approved.empty")}</p>`
        : repeat(
            approved,
            (c) => c.grant,
            (c) => this.renderGrant(c),
          )}`;
  }

  private renderGrant(c: Client) {
    return html`<section>
      <dl>
        <dt>${t("common.label.application")}</dt>
        <dd>${applicationLabel(c.id, c.name)}</dd>
        <dt>${t("common.label.profile")}</dt>
        <dd>${c.profile}</dd>
        <dt>${t("clients.label.approved")}</dt>
        <dd title=${utcTitle(c.created)}>${formatTime(c.created)}</dd>
        <dt>${t("clients.label.last_used")}</dt>
        <dd title=${utcTitle(c.last_used)}>${formatTime(c.last_used)}</dd>
      </dl>
      ${c.unopened ? html`<p class="warn">${t("clients.unopened")}</p>` : nothing}
      ${this.confirm === c.grant
        ? html`<p>${t("clients.revoke.confirm")}</p>
            <button class="danger" ?disabled=${this.still()} @click=${() => this.revoke(c.grant)}>
              ${this.busy === c.grant ? t("common.sending") : t("clients.button.revoke")}
            </button>
            <button class="plain" ?disabled=${this.still()} @click=${() => (this.confirm = "")}>${t("common.cancel")}</button>`
        : html`<button ?disabled=${this.still()} @click=${() => this.ask(c.grant)}>${t("clients.button.revoke_access")}</button>`}
    </section>`;
  }
}

customElements.define("airlock-clients", AirlockClients);

declare global {
  interface HTMLElementTagNameMap {
    "airlock-clients": AirlockClients;
  }
}

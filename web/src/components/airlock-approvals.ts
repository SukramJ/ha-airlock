// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html, nothing } from "lit";
import { repeat } from "lit/directives/repeat.js";

import { getApprovals, postDecision, type ChangeRow, type WaitingCall } from "../api.js";
import { alert, controls } from "../controls.js";
import { Hold, sameStart } from "../hold.js";
import { t } from "../i18n/index.js";
import { applicationLabel, isolated, kindLabel, useLabel } from "../labels.js";
import { jsonText, renderKept } from "./cell.js";

// refreshEvery is how often the list is read again while the view is on
// the page: a call parked after the page was opened appears without a
// reload, well within the time it waits.
const refreshEvery = 10_000;

function age(seconds: number): string {
  if (seconds < 60) {
    return t("common.age.seconds", { s: seconds });
  }
  return t("common.age.minutes", { m: Math.floor(seconds / 60), s: seconds % 60 });
}

function verb(call: WaitingCall): string {
  if (!call.change) {
    return "";
  }
  if (call.change.creation) {
    return t("approvals.verb.creates");
  }
  return t(call.change.deletion ? "approvals.verb.deletes" : "approvals.verb.changes");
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
  // hold keeps a press meant for one call from deciding the next.
  private readonly hold = new Hold(this);

  constructor() {
    super();
    this.waiting = undefined;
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
    p {
      margin: 0 0 var(--ha-space-3);
    }
    section {
      border-top: 1px solid var(--divider-color);
      padding: var(--ha-space-3) 0;
    }
    .swatch {
      width: 1.2em;
      height: 1.2em;
      vertical-align: -0.2em;
      margin-inline-start: var(--ha-space-2);
    }
    .swatch rect {
      stroke: var(--divider-color);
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
      margin-right: var(--ha-space-2);
    }
    .alert {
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
      margin: var(--ha-space-2) 0;
    }
    tr.changed td {
      background: var(--secondary-background-color);
    }
    code {
      font-size: var(--ha-font-size-s);
      overflow-wrap: anywhere;
      white-space: pre-wrap;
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
      const list = await getApprovals();
      if (request !== this.request) {
        return;
      }
      const ids = (calls: WaitingCall[]): string[] => calls.map((c) => c.id);
      if (this.error !== "" || !sameStart(this.waiting && ids(this.waiting), ids(list.approvals))) {
        this.hold.start();
      }
      this.waiting = list.approvals;
      this.error = "";
    } catch (err) {
      if (request === this.request) {
        // The message moves the list.
        if (this.error === "") {
          this.hold.start();
        }
        this.error = err instanceof Error ? err.message : String(err);
      }
    }
  }

  private async decide(id: string, approve: boolean): Promise<void> {
    if (this.busy !== "" || this.hold.on) {
      return;
    }
    this.busy = id;
    try {
      await postDecision(id, approve);
      this.message = approve
        ? t("approvals.done.approved")
        : t("approvals.done.denied");
      this.failure = "";
    } catch (err) {
      this.message = "";
      this.failure = err instanceof Error ? err.message : String(err);
    } finally {
      // The buttons wait for the list as it is after the decision, and a
      // moment more: another call may stand where this one stood.
      await this.load();
      this.busy = "";
      this.hold.start();
    }
  }

  override render() {
    return html`
      ${this.error ? alert("error", this.error) : nothing}
      ${this.failure ? alert("error", this.failure) : nothing}
      ${this.message ? alert("success", this.message) : nothing}
      ${this.waiting ? this.renderList(this.waiting) : nothing}
    `;
  }

  private renderList(waiting: WaitingCall[]) {
    if (waiting.length === 0) {
      return html`<p>${t("approvals.empty")}</p>`;
    }
    // Keyed, so that neither a button nor the focus on it passes to the call
    // that moves up.
    return repeat(
      waiting,
      (c) => c.id,
      (c) => this.renderCall(c),
    );
  }

  // renderSwatch draws the colour a call sets, which the server took from
  // the checked value (ADR 0034). It is the fill of an SVG shape, a
  // presentation attribute, so that the page's content security policy,
  // which admits no inline style, holds.
  private renderSwatch(colour: string) {
    return html`<svg class="swatch" viewBox="0 0 16 16" role="img" aria-label=${t("approvals.swatch", { colour })}>
      <rect x="0.5" y="0.5" width="15" height="15" rx="3" fill=${colour}></rect>
    </svg>`;
  }

  private renderCall(c: WaitingCall) {
    const change = c.change;
    const still = this.busy !== "" || this.hold.on;
    return html`<section>
      <p><strong><bdi>${c.summary}</bdi></strong>${c.colour ? this.renderSwatch(c.colour) : nothing}</p>
      <dl>
        ${c.entities.map(
          (e) =>
            html`<dt>${e.kind === "app" ? t("common.label.app") : t("common.label.entity")}</dt>
              <dd>${e.id}${e.name ? ` — ${isolated(e.name)}` : ""}</dd>
              ${e.kind === "app"
                ? nothing
                : html`<dt>${t("approvals.label.state_now")}</dt>
                    <dd>${e.known ? isolated(e.state) : t("approvals.state_unknown")}</dd>`}
              ${e.rules?.length
                ? html`<dt>${t("approvals.label.decided_by")}</dt>
                    <dd>
                      ${e.use ? `${useLabel(e.use, e.id)}: ` : ""}${e.rules.join(", ")}
                    </dd>`
                : nothing}
              ${e.unlisted
                ? html`<dt>${t("approvals.label.source")}</dt>
                    <dd>${t("approvals.source_unlisted")}</dd>`
                : nothing}`,
        )}
        ${change
          ? html`<dt>${verb(c)}</dt>
              <dd>${kindLabel(change.kind)}${change.object ? ` ${isolated(change.object)}` : ""}${change.name ? ` — ${isolated(change.name)}` : ""}</dd>`
          : nothing}
        <dt>${t("approvals.label.requested_by")}</dt>
        <dd>${applicationLabel(c.client, c.client_name)}</dd>
        <dt>${t("common.label.tool")}</dt>
        <dd><bdi>${c.tool}</bdi></dd>
        <dt>${t("approvals.label.arguments")}</dt>
        <dd><code>${jsonText(c.arguments)}</code></dd>
        <dt>${t("common.label.waiting_since")}</dt>
        <dd>${age(c.waiting_seconds)}</dd>
      </dl>
      ${change
        ? html`<div class="scroll">
              <table>
                <thead>
                  <tr>
                    <th>${t("common.column.field")}</th>
                    <th>${change.creation ? "—" : t("approvals.column.now")}</th>
                    <th>${change.deletion ? "—" : t("approvals.column.after")}</th>
                  </tr>
                </thead>
                <tbody>
                  ${change.rows.map((r) => this.renderRow(r))}
                </tbody>
              </table>
            </div>
            <p class="note">
              ${t(
                change.creation
                  ? "approvals.note.creation"
                  : change.deletion
                    ? "approvals.note.deletion"
                    : "approvals.note.update",
              )}
              ${change.note ?? ""}
            </p>
            ${renderKept(change)}`
        : nothing}
      ${c.system ? alert("warning", t("approvals.note.system"), t("approvals.title.system")) : nothing}
      <p class="note">${t("approvals.note.summary")}</p>
      <button class="accent" ?disabled=${still} @click=${() => void this.decide(c.id, true)}>
        ${this.busy === c.id ? t("common.sending") : t("common.approve")}
      </button>
      <button ?disabled=${still} @click=${() => void this.decide(c.id, false)}>${t("common.deny")}</button>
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

customElements.define("airlock-approvals", AirlockApprovals);

declare global {
  interface HTMLElementTagNameMap {
    "airlock-approvals": AirlockApprovals;
  }
}

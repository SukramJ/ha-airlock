// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html } from "lit";

import { getStatus, type Status } from "./api.js";
import "./components/airlock-approvals.js";
import "./components/airlock-audit.js";
import "./components/airlock-card.js";
import "./components/airlock-changes.js";
import "./components/airlock-clients.js";
import "./components/airlock-in-force.js";
import "./components/airlock-what-if.js";
import { tokens } from "./theme.js";

// The application. It draws no title bar: on a narrow screen the frontend
// draws one above the frame (frontend src/panels/app/ha-panel-app.ts:133-146
// at 9dd88a24), and on a wide one the sidebar names the App.
export class AirlockApp extends LitElement {
  static override properties = { status: { state: true }, error: { state: true } };

  declare status: Status | undefined;
  declare error: string;

  constructor() {
    super();
    this.status = undefined;
    this.error = "";
  }

  static override styles = [
    tokens,
    css`
      :host {
        display: block;
        min-height: 100vh;
        box-sizing: border-box;
        padding: var(--ha-space-4);
        background: var(--primary-background-color);
        color: var(--primary-text-color);
        font-family: var(--ha-font-family-body);
        font-size: var(--ha-font-size-m);
      }
      main {
        max-width: 720px;
        margin: 0 auto;
        display: grid;
        gap: var(--ha-space-4);
      }
      dl {
        display: grid;
        grid-template-columns: max-content 1fr;
        gap: var(--ha-space-2) var(--ha-space-4);
        margin: 0;
      }
      dt {
        color: var(--secondary-text-color);
      }
      dd {
        margin: 0;
        overflow-wrap: anywhere;
      }
      code {
        font-size: var(--ha-font-size-s);
      }
      .halted {
        color: var(--error-color);
        font-weight: var(--ha-font-weight-medium);
      }
      .running {
        color: var(--success-color);
        font-weight: var(--ha-font-weight-medium);
      }
      .alert {
        border-left: 4px solid var(--error-color);
        padding: var(--ha-space-2) var(--ha-space-3);
        background: var(--secondary-background-color);
      }
    `,
  ];

  override connectedCallback(): void {
    super.connectedCallback();
    void this.load();
  }

  private async load(): Promise<void> {
    try {
      this.status = await getStatus();
      this.error = "";
    } catch (err) {
      this.error = err instanceof Error ? err.message : String(err);
    }
  }

  override render() {
    return html`<main>
      ${this.error ? html`<div class="alert" role="alert">${this.error}</div>` : null}
      ${this.status ? this.renderStatus(this.status) : null}
      <airlock-card header="Waiting for your approval"><airlock-approvals></airlock-approvals></airlock-card>
      <airlock-card header="Applications"><airlock-clients></airlock-clients></airlock-card>
      <airlock-card header="Rules in force"><airlock-in-force></airlock-in-force></airlock-card>
      <airlock-card header="What if"><airlock-what-if></airlock-what-if></airlock-card>
      <airlock-card header="Configuration changes"><airlock-changes></airlock-changes></airlock-card>
      <airlock-card header="Audit log"><airlock-audit></airlock-audit></airlock-card>
    </main>`;
  }

  private renderStatus(s: Status) {
    return html`<airlock-card header="ha-airlock">
      <dl>
        <dt>State</dt>
        <dd>
          ${s.halted
            ? html`<span class="halted">Halted: every tool call is refused</span>`
            : html`<span class="running">Running</span>`}
        </dd>
        <dt>Version</dt>
        <dd>${s.version}</dd>
        <dt>Rules</dt>
        <dd><code>${s.rules_hash}</code></dd>
        ${s.rules_broken
          ? html`<dt>Rules broken</dt>
              <dd class="halted">${s.rules_broken}</dd>`
          : null}
        <dt>Page</dt>
        <dd><code>${s.bundle_hash}</code></dd>
      </dl>
    </airlock-card>`;
  }
}

customElements.define("airlock-app", AirlockApp);

declare global {
  interface HTMLElementTagNameMap {
    "airlock-app": AirlockApp;
  }
}

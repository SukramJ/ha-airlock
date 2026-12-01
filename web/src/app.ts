// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html } from "lit";

import { getPreferences, getStatus, noticeText, postHalt, postPreferences, type Preferences, type Status } from "./api.js";
import "./components/airlock-approvals.js";
import "./components/airlock-audit.js";
import "./components/airlock-card.js";
import "./components/airlock-changes.js";
import "./components/airlock-written.js";
import "./components/airlock-clients.js";
import "./components/airlock-in-force.js";
import "./components/airlock-rules.js";
import "./components/airlock-what-if.js";
import { t } from "./i18n/index.js";
import { tokens } from "./theme.js";

// The application. It draws no title bar: on a narrow screen the frontend
// draws one above the frame (frontend src/panels/app/ha-panel-app.ts:133-146
// at 9dd88a24), and on a wide one the sidebar names the App.
export class AirlockApp extends LitElement {
  static override properties = {
    status: { state: true },
    error: { state: true },
    failure: { state: true },
    confirm: { state: true },
    busy: { state: true },
    language: { state: true },
    languageFailure: { state: true },
    revision: { state: true },
    flagged: { state: true },
  };

  declare status: Status | undefined;
  // language is what the administrator chose, undefined until it is read.
  declare language: Preferences["language"] | undefined;
  declare languageFailure: string;
  // error is why the status could not be read, failure why the last press
  // of the kill switch did not do what it asked; a reload keeps it.
  declare error: string;
  declare failure: string;
  // confirm is set while a release waits for its second press. Halting
  // takes one press: stopping must never wait.
  declare confirm: boolean;
  // busy is set while a press waits for its answer; no other is sent.
  declare busy: boolean;
  // revision is raised on every undo a card made; the written and the
  // changes card read their lists again when it moves.
  declare revision: number;
  // flagged is how many items the written card's last list flagged.
  declare flagged: number;

  constructor() {
    super();
    this.status = undefined;
    this.error = "";
    this.failure = "";
    this.confirm = false;
    this.busy = false;
    this.language = undefined;
    this.languageFailure = "";
    this.revision = 0;
    this.flagged = 0;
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
      main,
      section {
        max-width: 720px;
        margin: 0 auto;
        display: grid;
        gap: var(--ha-space-4);
      }
      section {
        width: 100%;
      }
      h2 {
        margin: var(--ha-space-4) 0 0;
        font-size: var(--ha-font-size-l);
        font-weight: var(--ha-font-weight-medium);
        color: var(--secondary-text-color);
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
      button {
        font: inherit;
        color: var(--primary-text-color);
        background: var(--card-background-color);
        border: 1px solid var(--divider-color);
        border-radius: 4px;
        padding: var(--ha-space-1) var(--ha-space-2);
        margin: var(--ha-space-2) var(--ha-space-2) 0 0;
        cursor: pointer;
      }
      button.stop {
        color: var(--error-color);
        border-color: var(--error-color);
      }
      button:disabled {
        cursor: default;
        color: var(--secondary-text-color);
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
    void this.loadLanguage();
  }

  private async loadLanguage(): Promise<void> {
    try {
      this.language = (await getPreferences()).language;
      this.languageFailure = "";
    } catch (err) {
      this.languageFailure = err instanceof Error ? err.message : String(err);
    }
  }

  // setLanguage stores the choice and loads the page again: the server
  // writes the language into the shell, and every text is drawn from it.
  // A choice that was not stored leaves the select on the stored one.
  private async setLanguage(select: HTMLSelectElement): Promise<void> {
    try {
      await postPreferences(select.value as Preferences["language"]);
      location.reload();
    } catch (err) {
      select.value = this.language ?? "";
      this.languageFailure = err instanceof Error ? err.message : String(err);
    }
  }

  private async load(): Promise<void> {
    try {
      this.status = await getStatus();
      this.error = "";
    } catch (err) {
      this.error = err instanceof Error ? err.message : String(err);
    }
  }

  // setHalt sends one press of the kill switch and reads the status again,
  // whatever came of it: the server's answer, not the press, says which way
  // the switch stands.
  private async setHalt(engage: boolean): Promise<void> {
    if (this.busy) {
      return;
    }
    if (!engage && !this.confirm) {
      this.confirm = true;
      return;
    }
    this.busy = true;
    this.confirm = false;
    try {
      await postHalt(engage);
      this.failure = "";
    } catch (err) {
      this.failure = err instanceof Error ? err.message : String(err);
    } finally {
      this.busy = false;
      await this.load();
    }
  }

  override render() {
    const written =
      this.flagged > 0
        ? `${t("app.card.written")} · ${t("written.flagged_count", { count: this.flagged })}`
        : t("app.card.written");
    return html`<main
      @airlock-rules-changed=${() => void this.load()}
      @airlock-changes-changed=${() => this.revision++}
      @airlock-written-flagged=${(e: CustomEvent<number>) => (this.flagged = e.detail)}
    >
      <section>
        <h2>${t("app.group.waiting")}</h2>
        ${this.error ? html`<div class="alert" role="alert">${this.error}</div>` : null}
        ${this.status ? this.renderStatus(this.status) : null}
        <airlock-card .header=${t("app.card.approvals")}><airlock-approvals></airlock-approvals></airlock-card>
      </section>
      <section>
        <h2>${t("app.group.happened")}</h2>
        <airlock-card .header=${written}
          ><airlock-written .rulesHash=${this.status?.rules_hash} .revision=${this.revision}></airlock-written
        ></airlock-card>
        <airlock-card collapsible .header=${t("app.card.changes")}
          ><airlock-changes .revision=${this.revision}></airlock-changes
        ></airlock-card>
        <airlock-card collapsible .header=${t("app.card.audit")}><airlock-audit></airlock-audit></airlock-card>
      </section>
      <section>
        <h2>${t("app.group.may_happen")}</h2>
        <airlock-card .header=${t("app.card.clients")}><airlock-clients></airlock-clients></airlock-card>
        <airlock-card .header=${t("app.card.rules")}><airlock-rules></airlock-rules></airlock-card>
        <airlock-card collapsible .header=${t("app.card.in_force")}><airlock-in-force></airlock-in-force></airlock-card>
        <airlock-card .header=${t("app.card.what_if")}><airlock-what-if></airlock-what-if></airlock-card>
      </section>
    </main>`;
  }

  private renderStatus(s: Status) {
    return html`<airlock-card header="ha-airlock">
      ${s.notices.map((n) => html`<div class="alert" role="alert">${noticeText(n)}</div>`)}
      ${this.flagged > 0
        ? html`<div class="alert" role="alert">${t("app.notice.flagged", { count: this.flagged })}</div>`
        : null}
      <dl>
        <dt>${t("app.label.state")}</dt>
        <dd>
          ${s.halted
            ? html`<span class="halted">${t("app.state.halted")}</span>`
            : html`<span class="running">${t("app.state.running")}</span>`}
          <div>${this.renderSwitch(s.halted)}</div>
          ${this.failure ? html`<div class="alert" role="alert">${this.failure}</div>` : null}
        </dd>
        <dt>${t("app.label.version")}</dt>
        <dd>${s.version}</dd>
        <dt>${t("common.label.rules")}</dt>
        <dd><code>${s.rules_hash}</code></dd>
        ${s.rules_broken
          ? html`<dt>${t("app.label.rules_broken")}</dt>
              <dd class="halted">${s.rules_broken}</dd>`
          : null}
        <dt>${t("app.label.page")}</dt>
        <dd><code>${s.bundle_hash}</code></dd>
        <dt>${t("app.label.language")}</dt>
        <dd>${this.renderLanguage()}</dd>
      </dl>
    </airlock-card>`;
  }

  private renderLanguage() {
    const options: [Preferences["language"], string][] = [
      ["", t("app.language.browser")],
      ["en", t("app.language.en")],
      ["de", t("app.language.de")],
    ];
    return html`<select
        aria-label=${t("app.label.language")}
        ?disabled=${this.language === undefined}
        @change=${(e: Event) =>
          void this.setLanguage(e.target as HTMLSelectElement)}
      >
        ${options.map(([value, label]) => html`<option value=${value} ?selected=${this.language === value}>${label}</option>`)}
      </select>
      ${this.languageFailure ? html`<div class="alert" role="alert">${this.languageFailure}</div>` : null}`;
  }

  private renderSwitch(halted: boolean) {
    if (!halted) {
      return html`<button class="stop" ?disabled=${this.busy} @click=${() => this.setHalt(true)}>
        ${t("app.button.halt")}
      </button>`;
    }
    return html`<button ?disabled=${this.busy} @click=${() => this.setHalt(false)}>
        ${this.confirm ? t("app.button.release_confirm") : t("app.button.release")}
      </button>
      ${this.confirm ? html`<button @click=${() => (this.confirm = false)}>${t("common.cancel")}</button>` : null}`;
  }
}

customElements.define("airlock-app", AirlockApp);

declare global {
  interface HTMLElementTagNameMap {
    "airlock-app": AirlockApp;
  }
}

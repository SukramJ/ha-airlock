// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html, nothing } from "lit";

import { getApprovals, getPreferences, getStatus, getWritten, noticeText, postHalt, postPreferences, type Preferences, type Status } from "./api.js";
import "./components/airlock-approvals.js";
import "./components/airlock-audit.js";
import "./components/airlock-card.js";
import "./components/airlock-changes.js";
import "./components/airlock-written.js";
import "./components/airlock-clients.js";
import "./components/airlock-in-force.js";
import "./components/airlock-overview.js";
import "./components/airlock-rules.js";
import "./components/airlock-what-if.js";
import { hashParts } from "./components/airlock-list.js";
import { t, type Key } from "./i18n/index.js";
import { tokens } from "./theme.js";

// The areas of the page, each one view with its own address, in the order
// the navigation shows them; tabs are the addresses within an area, the
// first its default.
const areas = ["overview", "approvals", "activity", "rules", "access", "applications", "settings"] as const;
type Area = (typeof areas)[number];

const tabs: Partial<Record<Area, readonly string[]>> = {
  activity: ["audit", "changes", "written"],
  access: ["in-force", "what-if"],
};

// route reads the address: "#/activity/changes?kind=scene" is the area
// activity and its tab changes; an address the page does not know shows
// the overview, an area without a tab its first.
export function route(): { area: Area; tab: string } {
  const [path] = hashParts();
  const [first = "", second = ""] = path.split("/");
  const area: Area = (areas as readonly string[]).includes(first) ? (first as Area) : "overview";
  const known = tabs[area];
  const tab = known === undefined ? "" : known.includes(second) ? second : (known[0] ?? "");
  return { area, tab };
}

// refreshEvery is how often the shell reads how many calls wait, for the
// navigation's badge.
const refreshEvery = 10_000;

// The application: a header with the state and the kill switch, a
// navigation with one entry per area, and the area the address names. An
// area once shown stays in the page, hidden while another is shown, so a
// draft, a filter or an open row survives a visit elsewhere. It draws no
// title bar: on a narrow screen the frontend draws one above the frame
// (frontend src/panels/app/ha-panel-app.ts:133-146 at 9dd88a24), and on a
// wide one the sidebar names the App.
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
    waiting: { state: true },
    draft: { state: true },
    area: { state: true },
    tab: { state: true },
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
  // revision is raised on every undo a view made; the written and the
  // changes view read their lists again when it moves.
  declare revision: number;
  // flagged is how many items of what ha-airlock wrote the rules in force
  // would refuse, over the whole list; waiting how many calls wait.
  declare flagged: number;
  declare waiting: number;
  // draft is set while the rules view holds a draft that is not applied.
  declare draft: boolean;
  // area and tab are what the address names.
  declare area: Area;
  declare tab: string;

  // visited are the areas and tabs shown since the page loaded; they stay
  // in the page.
  private readonly visited = new Set<string>();
  private timer: number | undefined;
  private readonly onHash = (): void => this.follow();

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
    this.waiting = 0;
    this.draft = false;
    this.area = "overview";
    this.tab = "";
  }

  static override styles = [
    tokens,
    css`
      :host {
        display: block;
        min-height: 100vh;
        box-sizing: border-box;
        background: var(--primary-background-color);
        color: var(--primary-text-color);
        font-family: var(--ha-font-family-body);
        font-size: var(--ha-font-size-m);
      }
      header {
        display: flex;
        flex-wrap: wrap;
        gap: var(--ha-space-2) var(--ha-space-4);
        align-items: center;
        padding: var(--ha-space-3) var(--ha-space-4);
        background: var(--card-background-color);
        border-bottom: 1px solid var(--divider-color);
      }
      header .name {
        font-size: var(--ha-font-size-l);
        font-weight: var(--ha-font-weight-medium);
      }
      header .meta {
        color: var(--secondary-text-color);
        font-size: var(--ha-font-size-s);
      }
      header .spacer {
        flex: 1;
      }
      .layout {
        display: grid;
        grid-template-columns: 12rem minmax(0, 1fr);
        min-height: calc(100vh - 4rem);
      }
      nav {
        display: flex;
        flex-direction: column;
        gap: 2px;
        padding: var(--ha-space-3) var(--ha-space-2);
        border-right: 1px solid var(--divider-color);
      }
      nav a {
        display: flex;
        align-items: center;
        gap: var(--ha-space-2);
        padding: var(--ha-space-2) var(--ha-space-3);
        border-radius: 8px;
        color: var(--primary-text-color);
        text-decoration: none;
      }
      nav a:hover {
        background: var(--secondary-background-color);
      }
      nav a[aria-current="page"] {
        background: var(--secondary-background-color);
        color: var(--primary-color);
        font-weight: var(--ha-font-weight-medium);
      }
      .badge {
        margin-left: auto;
        min-width: 1.25rem;
        padding: 0 var(--ha-space-1);
        border-radius: 10px;
        background: var(--primary-color);
        color: #ffffff;
        font-size: var(--ha-font-size-s);
        text-align: center;
      }
      .badge.warn {
        background: var(--error-color);
      }
      .badge.draft {
        background: var(--warning-color);
        color: #141414;
      }
      @media (max-width: 720px) {
        .layout {
          grid-template-columns: minmax(0, 1fr);
        }
        nav {
          flex-direction: row;
          flex-wrap: wrap;
          border-right: none;
          border-bottom: 1px solid var(--divider-color);
        }
      }
      main {
        padding: var(--ha-space-4);
        min-width: 0;
      }
      main > section {
        max-width: 1100px;
        margin: 0 auto;
        display: grid;
        gap: var(--ha-space-4);
      }
      [hidden] {
        display: none !important;
      }
      h2 {
        margin: 0;
        font-size: var(--ha-font-size-xl);
        font-weight: 400;
      }
      .tabs {
        display: flex;
        flex-wrap: wrap;
        gap: var(--ha-space-1);
        border-bottom: 1px solid var(--divider-color);
      }
      .tabs a {
        padding: var(--ha-space-2) var(--ha-space-3);
        color: var(--secondary-text-color);
        text-decoration: none;
        border-bottom: 2px solid transparent;
      }
      .tabs a[aria-current="page"] {
        color: var(--primary-color);
        border-bottom-color: var(--primary-color);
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
      .alert a {
        color: var(--primary-color);
      }
    `,
  ];

  override connectedCallback(): void {
    super.connectedCallback();
    window.addEventListener("hashchange", this.onHash);
    this.follow();
    void this.load();
    void this.loadLanguage();
    void this.loadCounts();
    this.timer = window.setInterval(() => void this.loadWaiting(), refreshEvery);
  }

  override disconnectedCallback(): void {
    super.disconnectedCallback();
    window.removeEventListener("hashchange", this.onHash);
    window.clearInterval(this.timer);
    this.timer = undefined;
  }

  // follow shows what the address names, and keeps it in the page.
  // An address that leaves out the tab, or names none the page knows, is
  // written as the one shown, so a list finds its own route in it.
  private follow(): void {
    const { area, tab } = route();
    const [path, query] = hashParts();
    const shown = tab === "" ? area : `${area}/${tab}`;
    if (path !== shown) {
      history.replaceState(null, "", `#/${shown}${query ? `?${query}` : ""}`);
    }
    this.area = area;
    this.tab = tab;
    this.visited.add(area);
    if (tab !== "") {
      this.visited.add(`${area}/${tab}`);
    }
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
      const before = this.status?.rules_hash;
      this.status = await getStatus();
      this.error = "";
      if (before !== undefined && before !== this.status.rules_hash) {
        void this.loadFlagged();
      }
    } catch (err) {
      this.error = err instanceof Error ? err.message : String(err);
    }
  }

  // The badges' counts, read from the lists themselves. A count that
  // cannot be read keeps its last value; the view says why when shown.
  private async loadCounts(): Promise<void> {
    await Promise.all([this.loadWaiting(), this.loadFlagged()]);
  }

  private async loadWaiting(): Promise<void> {
    try {
      this.waiting = ((await getApprovals()).approvals ?? []).length;
    } catch {
      // The approvals view shows the error.
    }
  }

  private async loadFlagged(): Promise<void> {
    try {
      this.flagged = (await getWritten(new URLSearchParams({ limit: "1" }))).flagged;
    } catch {
      // The written view shows the error.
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
    return html`${this.renderHeader()}
      <div
        class="layout"
        @airlock-rules-changed=${() => void this.load()}
        @airlock-rules-draft=${(e: CustomEvent<boolean>) => (this.draft = e.detail)}
        @airlock-changes-changed=${() => this.revision++}
        @airlock-written-flagged=${(e: CustomEvent<number>) => (this.flagged = e.detail)}
      >
        ${this.renderNav()}
        <main>
          <section>
            ${this.error ? html`<div class="alert" role="alert">${this.error}</div>` : nothing}
            ${this.status ? this.renderNotices(this.status) : nothing}
            ${areas.map((a) => (this.visited.has(a) ? html`<div ?hidden=${a !== this.area}>${this.renderArea(a)}</div>` : nothing))}
          </section>
        </main>
      </div>`;
  }

  private renderHeader() {
    const s = this.status;
    return html`<header>
      <span class="name">ha-airlock</span>
      ${s
        ? html`${s.halted
              ? html`<span class="halted">${t("app.state.halted")}</span>`
              : html`<span class="running">${t("app.state.running")}</span>`}
            <span class="meta">${s.version}</span>
            <span class="meta" title=${s.rules_hash}>${t("common.label.rules")} <code>${s.rules_hash.slice(0, 8)}</code></span>
            <span class="spacer"></span>
            <span>${this.renderSwitch(s.halted)}</span>
            ${this.failure ? html`<div class="alert" role="alert">${this.failure}</div>` : nothing}`
        : nothing}
    </header>`;
  }

  private renderNav() {
    const label: Record<Area, Key> = {
      overview: "nav.overview",
      approvals: "nav.approvals",
      activity: "nav.activity",
      rules: "nav.rules",
      access: "nav.access",
      applications: "nav.applications",
      settings: "nav.settings",
    };
    const badge = (a: Area) => {
      if (a === "approvals" && this.waiting > 0) {
        return html`<span class="badge warn">${this.waiting}</span>`;
      }
      if (a === "activity" && this.flagged > 0) {
        return html`<span class="badge warn" title=${t("written.flagged_count", { count: this.flagged })}>${this.flagged}</span>`;
      }
      if (a === "rules" && this.draft) {
        return html`<span class="badge draft">${t("nav.badge.draft")}</span>`;
      }
      return nothing;
    };
    return html`<nav aria-label=${t("nav.label")}>
      ${areas.map(
        (a) =>
          html`<a href="#/${a}" aria-current=${a === this.area ? "page" : "false"}>${t(label[a])}${badge(a)}</a>`,
      )}
    </nav>`;
  }

  private renderNotices(s: Status) {
    return html`${s.notices.map((n) => html`<div class="alert" role="alert">${noticeText(n)}</div>`)}
    ${this.flagged > 0
      ? html`<div class="alert" role="alert">
          ${t("app.notice.flagged", { count: this.flagged })}
          <a href="#/activity/written?state=flagged">${t("app.notice.flagged_link")}</a>
        </div>`
      : nothing}`;
  }

  // tabbed draws an area's tabs and each tab shown once, hidden while
  // another is shown.
  private tabbed(area: Area, names: Record<string, Key>, body: (tab: string) => unknown) {
    const known = tabs[area] ?? [];
    return html`<div class="tabs" role="tablist">
        ${known.map(
          (tab) =>
            html`<a role="tab" href="#/${area}/${tab}" aria-current=${this.area === area && tab === this.tab ? "page" : "false"}
              >${t(names[tab] as Key)}${area === "activity" && tab === "written" && this.flagged > 0
                ? html` <span class="badge warn">${this.flagged}</span>`
                : nothing}</a
            >`,
        )}
      </div>
      ${known.map((tab) =>
        this.visited.has(`${area}/${tab}`) ? html`<div ?hidden=${tab !== this.tab}>${body(tab)}</div>` : nothing,
      )}`;
  }

  private renderArea(a: Area) {
    switch (a) {
      case "overview":
        return html`<h2>${t("nav.overview")}</h2>
          <airlock-overview .active=${this.area === "overview"}></airlock-overview>`;
      case "approvals":
        return html`<h2>${t("app.card.approvals")}</h2>
          <airlock-card><airlock-approvals></airlock-approvals></airlock-card>`;
      case "activity":
        return html`<h2>${t("nav.activity")}</h2>
          ${this.tabbed(a, { audit: "app.card.audit", changes: "app.card.changes", written: "app.card.written" }, (tab) => {
            switch (tab) {
              case "audit":
                return html`<airlock-card><airlock-audit></airlock-audit></airlock-card>`;
              case "changes":
                return html`<airlock-card><airlock-changes .revision=${this.revision}></airlock-changes></airlock-card>`;
              default:
                return html`<airlock-card
                  ><airlock-written .rulesHash=${this.status?.rules_hash} .revision=${this.revision}></airlock-written
                ></airlock-card>`;
            }
          })}`;
      case "rules":
        return html`<h2>${t("nav.rules")}</h2>
          <airlock-card><airlock-rules></airlock-rules></airlock-card>`;
      case "access":
        return html`<h2>${t("nav.access")}</h2>
          ${this.tabbed(a, { "in-force": "app.card.in_force", "what-if": "app.card.what_if" }, (tab) =>
            tab === "in-force"
              ? html`<airlock-card><airlock-in-force></airlock-in-force></airlock-card>`
              : html`<airlock-card><airlock-what-if></airlock-what-if></airlock-card>`,
          )}`;
      case "applications":
        return html`<h2>${t("app.card.clients")}</h2>
          <airlock-card><airlock-clients></airlock-clients></airlock-card>`;
      case "settings":
        return html`<h2>${t("nav.settings")}</h2>
          ${this.status ? this.renderStatus(this.status) : nothing}`;
    }
  }

  private renderStatus(s: Status) {
    return html`<airlock-card header="ha-airlock">
      <dl>
        <dt>${t("app.label.state")}</dt>
        <dd>
          ${s.halted
            ? html`<span class="halted">${t("app.state.halted")}</span>`
            : html`<span class="running">${t("app.state.running")}</span>`}
        </dd>
        <dt>${t("app.label.version")}</dt>
        <dd>${s.version}</dd>
        <dt>${t("common.label.rules")}</dt>
        <dd><code>${s.rules_hash}</code></dd>
        ${s.rules_broken
          ? html`<dt>${t("app.label.rules_broken")}</dt>
              <dd class="halted">${s.rules_broken}</dd>`
          : nothing}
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
      ${this.languageFailure ? html`<div class="alert" role="alert">${this.languageFailure}</div>` : nothing}`;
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
      ${this.confirm ? html`<button @click=${() => (this.confirm = false)}>${t("common.cancel")}</button>` : nothing}`;
  }
}

customElements.define("airlock-app", AirlockApp);

declare global {
  interface HTMLElementTagNameMap {
    "airlock-app": AirlockApp;
  }
}

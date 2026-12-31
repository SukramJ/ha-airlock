// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html, nothing } from "lit";

import { getApprovals, getPreferences, getSession, getStatus, getWritten, noticeText, postAcknowledgeRestore, postHalt, postPreferences, postSession, type Notice, type OpenSession, type Preferences, type SessionState, type Status } from "./api.js";
import "./components/airlock-approvals.js";
import "./components/airlock-audit.js";
import "./components/airlock-card.js";
import "./components/airlock-changes.js";
import "./components/airlock-opened.js";
import "./components/airlock-written.js";
import "./components/airlock-clients.js";
import "./components/airlock-in-force.js";
import "./components/airlock-overview.js";
import "./components/airlock-rules.js";
import "./components/airlock-session.js";
import "./components/airlock-what-if.js";
import { hashParts } from "./components/airlock-list.js";
import { formatTime, t, tn, type Key } from "./i18n/index.js";
import { alert, controls } from "./controls.js";
import { Hold, moved } from "./hold.js";
import { scopeLabel, sessionClient } from "./labels.js";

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

// roomNotices are the notices whose way out is to remove the audit log's
// oldest files.
const roomNotices = ["notice.audit_size", "notice.disk_free"];

// noticeBody is a notice as the page draws it, with the way to what it asks.
function noticeBody(n: Notice): unknown {
  return roomNotices.includes(n.key)
    ? html`${noticeText(n)} <a href="#/activity/audit">${t("app.notice.room_link")}</a>`
    : noticeText(n);
}

// refreshEvery is how often the shell reads the status, how many calls wait,
// for the navigation's badge, and the work session, for the bar.
const refreshEvery = 10_000;

// armedFor is how long the release of the halt waits for its second press.
const armedFor = 30_000;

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
    sessionError: { state: true },
    failure: { state: true },
    confirm: { state: true },
    busy: { state: true },
    language: { state: true },
    appearance: { state: true },
    languageFailure: { state: true },
    revision: { state: true },
    flagged: { state: true },
    waiting: { state: true },
    draft: { state: true },
    session: { state: true },
    area: { state: true },
    tab: { state: true },
  };

  declare status: Status | undefined;
  // language is what the administrator chose, undefined until it is read.
  declare language: Preferences["language"] | undefined;
  // appearance is the colour scheme the administrator chose, undefined
  // until it is read.
  declare appearance: Preferences["appearance"] | undefined;
  declare languageFailure: string;
  // error is why the status could not be read the last time, and
  // sessionError why the work session could not: what was read before is
  // then marked as not current. failure is why the last press of the kill
  // switch did not do what it asked; a reload keeps it.
  declare error: string;
  declare sessionError: string;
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
  // session is the work session as last read, undefined until it is.
  declare session: SessionState | undefined;
  // area and tab are what the address names.
  declare area: Area;
  declare tab: string;

  // visited are the areas and tabs shown since the page loaded; they stay
  // in the page.
  private readonly visited = new Set<string>();
  private statusReads = 0;
  private sessionReads = 0;
  // shownAbove is what stood above the views when they were last drawn.
  private shownAbove = "";
  private timer: number | undefined;
  // hold keeps the second press of the release from being the first one's
  // echo; disarm takes back a first press that no second one followed.
  private readonly hold = new Hold(this);
  private disarm: number | undefined;
  private readonly onHash = (): void => this.follow();

  constructor() {
    super();
    this.status = undefined;
    this.error = "";
    this.sessionError = "";
    this.failure = "";
    this.confirm = false;
    this.busy = false;
    this.language = undefined;
    this.appearance = undefined;
    this.languageFailure = "";
    this.revision = 0;
    this.flagged = 0;
    this.waiting = 0;
    this.draft = false;
    this.session = undefined;
    this.area = "overview";
    this.tab = "";
  }

  static override styles = [
    controls,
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
        color: var(--ha-color-on-primary-loud);
        font-size: var(--ha-font-size-s);
        text-align: center;
      }
      .badge.warn {
        background: var(--error-color);
      }
      .badge.draft {
        background: var(--warning-color);
        color: var(--ha-color-neutral-05);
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
      /* frontend ha-tab-group.ts:228-239 and ha-tab-group-tab.ts:11-31 at
         baa067c: a 2px divider track, the active tab in the primary colour
         with a 2px indicator on the track, the others at 0.8 opacity. */
      .tabs {
        display: flex;
        flex-wrap: wrap;
        border-bottom: 2px solid var(--divider-color);
      }
      .tabs a {
        padding: var(--ha-space-3) var(--ha-space-4);
        margin-bottom: -2px;
        color: inherit;
        opacity: 0.8;
        font-size: var(--ha-font-size-m);
        text-decoration: none;
        border-bottom: 2px solid transparent;
      }
      @media (hover: hover) {
        .tabs a:hover {
          color: var(--primary-color);
        }
      }
      .tabs a[aria-current="page"] {
        opacity: 1;
        color: var(--primary-color);
        border-bottom-color: var(--primary-color);
      }
      dl {
        display: grid;
        grid-template-columns: max-content 1fr;
        gap: var(--ha-space-2) var(--ha-space-4);
        align-items: center;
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
      .stale {
        color: var(--secondary-text-color);
        font-weight: var(--ha-font-weight-medium);
      }
      .next {
        margin-top: var(--ha-space-4);
      }
      .switch {
        display: flex;
        flex-wrap: wrap;
        gap: var(--ha-space-2);
      }
    `,
  ];

  override connectedCallback(): void {
    super.connectedCallback();
    window.addEventListener("hashchange", this.onHash);
    this.follow();
    void this.poll();
    void this.loadLanguage();
    void this.loadFlagged();
    this.timer = window.setInterval(() => void this.poll(), refreshEvery);
  }

  // poll reads what can change without this page: another administrator
  // halts, a rule set is applied, the server starts again.
  private async poll(): Promise<void> {
    await Promise.all([this.load(), this.loadWaiting(), this.loadSession()]);
  }

  // A notice, an error or the session's bar moves every view below it, so
  // their buttons take no press for a moment.
  override updated(): void {
    const above = this.above();
    if (above !== this.shownAbove) {
      this.shownAbove = above;
      moved();
    }
  }

  private above(): string {
    const s = this.status;
    return JSON.stringify([
      this.error,
      this.sessionError,
      this.failure,
      this.session?.open?.id,
      this.session?.review?.id,
      this.area === "approvals",
      s?.restored?.record,
      s?.notices.map((n) => n.key),
      this.flagged > 0,
    ]);
  }

  override disconnectedCallback(): void {
    super.disconnectedCallback();
    window.removeEventListener("hashchange", this.onHash);
    window.clearInterval(this.timer);
    this.timer = undefined;
    window.clearTimeout(this.disarm);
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
      const p = await getPreferences();
      this.language = p.language;
      this.appearance = p.appearance;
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
      await postPreferences({ language: select.value as Preferences["language"] });
      location.reload();
    } catch (err) {
      select.value = this.language ?? "";
      this.languageFailure = err instanceof Error ? err.message : String(err);
    }
  }

  // setAppearance stores the choice and shows it at once: the server
  // writes it into the shell for the next load, and the root element
  // carries it now. A choice that was not stored leaves the select and the
  // page on the stored one.
  private async setAppearance(select: HTMLSelectElement): Promise<void> {
    try {
      const p = await postPreferences({ appearance: select.value as Preferences["appearance"] });
      this.appearance = p.appearance;
      if (p.appearance === "") {
        delete document.documentElement.dataset["appearance"];
      } else {
        document.documentElement.dataset["appearance"] = p.appearance;
      }
      this.languageFailure = "";
    } catch (err) {
      select.value = this.appearance ?? "";
      this.languageFailure = err instanceof Error ? err.message : String(err);
    }
  }

  // An answer that a later read overtook is dropped: it may be from before a
  // press.
  private async load(): Promise<void> {
    const read = ++this.statusReads;
    try {
      const status = await getStatus();
      if (read !== this.statusReads) {
        return;
      }
      const before = this.status?.rules_hash;
      this.status = status;
      this.error = "";
      if (before !== undefined && before !== status.rules_hash) {
        void this.loadFlagged();
      }
    } catch (err) {
      if (read === this.statusReads) {
        this.error = err instanceof Error ? err.message : String(err);
      }
    }
  }

  // The badges' counts are read from the lists themselves. A count that
  // cannot be read keeps its last value; the view says why when shown.
  private async loadWaiting(): Promise<void> {
    try {
      this.waiting = ((await getApprovals()).approvals ?? []).length;
    } catch {
      // The approvals view shows the error.
    }
  }

  // An answer that a later read overtook is dropped: it may show a session
  // that has ended since.
  private async loadSession(): Promise<void> {
    const read = ++this.sessionReads;
    try {
      const session = await getSession();
      if (read === this.sessionReads) {
        this.session = session;
        this.sessionError = "";
      }
    } catch (err) {
      // The bar of the session last read stays, marked as not current.
      if (read === this.sessionReads) {
        this.sessionError = err instanceof Error ? err.message : String(err);
      }
    }
  }

  // endSession ends the open session with one press, as halting does.
  private async endSession(session: string): Promise<void> {
    if (this.busy) {
      return;
    }
    this.busy = true;
    try {
      await postSession("end", session);
      this.failure = "";
    } catch (err) {
      this.failure = err instanceof Error ? err.message : String(err);
    } finally {
      this.busy = false;
      await this.loadSession();
    }
  }

  // renderSession is the bar every view shows while a session is open or
  // waits for its review.
  private renderSession() {
    const open: OpenSession | undefined = this.session?.open;
    const old = this.sessionError ? html`<strong>${t("session.bar.not_current")}</strong> ` : nothing;
    if (open !== undefined) {
      return alert(
        "warning",
        html`${old}${t("session.bar", {
            application: sessionClient(open),
            scope: scopeLabel(open.scope),
            minutes: Math.ceil(open.left_seconds / 60),
            writes: open.numbers.writes - open.used.writes,
          })}
          <a href="#/approvals">${t("session.bar.link")}</a>
          <button class="danger s" ?disabled=${this.busy} @click=${() => void this.endSession(open.id)}>${t("session.button.end")}</button>`,
        t("session.bar.title"),
      );
    }
    return this.session?.review && this.area !== "approvals"
      ? alert("warning", html`${old}${t("session.bar.review")} <a href="#/approvals">${t("session.bar.link")}</a>`)
      : nothing;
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
    if (this.busy || (!engage && this.hold.on)) {
      return;
    }
    window.clearTimeout(this.disarm);
    if (!engage && !this.confirm) {
      this.confirm = true;
      this.hold.start();
      this.disarm = window.setTimeout(() => (this.confirm = false), armedFor);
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
      // Halting ends the work session.
      await Promise.all([this.load(), this.loadSession()]);
    }
  }

  // acknowledgeRestore says the administrator has looked at what a restore
  // brought back.
  private async acknowledgeRestore(record: number): Promise<void> {
    if (this.busy) {
      return;
    }
    this.busy = true;
    try {
      await postAcknowledgeRestore(record);
      this.failure = "";
    } catch (err) {
      this.failure = err instanceof Error ? err.message : String(err);
    } finally {
      this.busy = false;
      await this.load();
    }
  }

  private renderRestored(s: Status) {
    const restored = s.restored;
    return restored
      ? alert(
          "warning",
          html`${t(restored.log_begun ? "app.restored.log_begun" : "app.restored.text", { time: formatTime(restored.at) })}
            <button ?disabled=${this.busy} @click=${() => this.acknowledgeRestore(restored.record)}>${t("app.restored.acknowledge")}</button>`,
        )
      : nothing;
  }

  override render() {
    return html`${this.renderHeader()}
      <div
        class="layout"
        @airlock-rules-changed=${() => void Promise.all([this.load(), this.loadSession()])}
        @airlock-session-changed=${() => void this.loadSession()}
        @airlock-rules-draft=${(e: CustomEvent<boolean>) => (this.draft = e.detail)}
        @airlock-changes-changed=${() => this.revision++}
        @airlock-written-flagged=${(e: CustomEvent<number>) => (this.flagged = e.detail)}
      >
        ${this.renderNav()}
        <main>
          <section>
            ${this.error ? alert("error", this.error) : nothing}
            ${this.sessionError && this.sessionError !== this.error ? alert("error", this.sessionError) : nothing}
            ${this.renderSession()} ${this.status ? this.renderNotices(this.status) : nothing}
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
        ? html`${this.renderState(s)}
            <span class="spacer"></span>
            <span class="switch">${this.renderSwitch(s.halted)}</span>
            ${this.failure ? alert("error", this.failure) : nothing}`
        : nothing}
    </header>`;
  }

  // renderState says which way the switch stands, and once the status can no
  // longer be read that it is what was last read: neither colour stays.
  private renderState(s: Status) {
    const state = t(s.halted ? "app.state.halted" : "app.state.running");
    return this.error
      ? html`<span class="stale">${t("app.state.not_current", { state })}</span>`
      : html`<span class=${s.halted ? "halted" : "running"}>${state}</span>`;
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
    return html`${this.renderRestored(s)}${s.notices.map((n) => alert("warning", noticeBody(n)))}
    ${this.flagged > 0
      ? alert(
          "warning",
          html`${tn("app.notice.flagged", this.flagged)}
            <a href="#/activity/written?state=flagged">${t("app.notice.flagged_link")}</a>`,
        )
      : nothing}`;
  }

  // tabbed draws an area's tabs and each tab shown once, hidden while
  // another is shown.
  private tabbed(area: Area, names: Record<string, Key>, body: (tab: string) => unknown) {
    const known = tabs[area] ?? [];
    return html`<div class="tabs">
        ${known.map(
          (tab) =>
            html`<a href="#/${area}/${tab}" aria-current=${this.area === area && tab === this.tab ? "page" : "false"}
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
          <airlock-card><airlock-approvals></airlock-approvals></airlock-card>
          <airlock-card class="next" header=${t("session.title")}
            ><airlock-session .state=${this.session} .revision=${this.revision}></airlock-session
          ></airlock-card>`;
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
                    ><airlock-opened
                      .rulesHash=${this.status?.rules_hash}
                      .pending=${this.status?.watch?.pending}
                    ></airlock-opened></airlock-card
                  ><airlock-card
                  ><airlock-written .rulesHash=${this.status?.rules_hash} .revision=${this.revision}></airlock-written
                ></airlock-card>`;
            }
          })}`;
      case "rules":
        return html`<h2>${t("nav.rules")}</h2>
          <airlock-card><airlock-rules .active=${this.area === "rules"}></airlock-rules></airlock-card>`;
      case "access":
        return html`<h2>${t("nav.access")}</h2>
          ${this.tabbed(a, { "in-force": "app.card.in_force", "what-if": "app.card.what_if" }, (tab) =>
            tab === "in-force"
              ? html`<airlock-card><airlock-in-force .rulesHash=${this.status?.rules_hash} .active=${this.area === a && this.tab === tab}></airlock-in-force></airlock-card>`
              : html`<airlock-card><airlock-what-if .rulesHash=${this.status?.rules_hash} .active=${this.area === a && this.tab === tab}></airlock-what-if></airlock-card>`,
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
          ${this.renderState(s)}
        </dd>
        <dt>${t("app.label.version")}</dt>
        <dd>${s.version}</dd>
        <dt>${t("app.label.rules_checksum")}</dt>
        <dd><code>${s.rules_hash}</code></dd>
        ${s.rules_broken
          ? html`<dt>${t("app.label.rules_broken")}</dt>
              <dd class="halted">${s.rules_broken}</dd>`
          : nothing}
        <dt>${t("app.label.confinement")}</dt>
        <dd>
          ${s.confinement?.enforced
            ? html`<code>${s.confinement.label}</code>`
            : html`<span class="halted">${s.confinement?.label || t("app.confinement.unknown")}</span>`}
        </dd>
        <dt>${t("app.label.page")}</dt>
        <dd><code>${s.bundle_hash}</code></dd>
        <dt>${t("app.label.language")}</dt>
        <dd>${this.renderLanguage()}</dd>
        <dt>${t("app.label.appearance")}</dt>
        <dd>${this.renderAppearance()}</dd>
      </dl>
      ${this.languageFailure ? alert("error", this.languageFailure) : nothing}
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
      </select>`;
  }

  private renderAppearance() {
    const options: [Preferences["appearance"], string][] = [
      ["", t("app.appearance.browser")],
      ["light", t("app.appearance.light")],
      ["dark", t("app.appearance.dark")],
    ];
    return html`<select
      aria-label=${t("app.label.appearance")}
      ?disabled=${this.appearance === undefined}
      @change=${(e: Event) => void this.setAppearance(e.target as HTMLSelectElement)}
    >
      ${options.map(([value, label]) => html`<option value=${value} ?selected=${this.appearance === value}>${label}</option>`)}
    </select>`;
  }

  private renderSwitch(halted: boolean) {
    if (!halted) {
      return html`<button class="danger" ?disabled=${this.busy} @click=${() => this.setHalt(true)}>
        ${t("app.button.halt")}
      </button>`;
    }
    return html`<button class=${this.confirm ? "danger" : ""} ?disabled=${this.busy} aria-disabled=${this.hold.on} @click=${() => this.setHalt(false)}>
        ${this.confirm ? t("app.button.release_confirm") : t("app.button.release")}
      </button>
      ${this.confirm ? html`<button class="plain" @click=${() => (this.confirm = false)}>${t("common.cancel")}</button>` : nothing}`;
  }
}

customElements.define("airlock-app", AirlockApp);

declare global {
  interface HTMLElementTagNameMap {
    "airlock-app": AirlockApp;
  }
}

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html, nothing, type PropertyValues } from "lit";
import { keyed } from "lit/directives/keyed.js";

import {
  getSessionApps,
  postSession,
  postSessionOpen,
  postSessionUndo,
  type EndedSession,
  type OpenSession,
  type SessionApp,
  type SessionNumbers,
  type SessionScope,
  type SessionState,
  type SessionUsed,
} from "../api.js";
import { alert, controls } from "../controls.js";
import { Hold } from "../hold.js";
import { formatTime, t, tn, utcTitle } from "../i18n/index.js";
import { applicationLabel, endReason, scopeLabel, sessionClient } from "../labels.js";
import "./airlock-changes.js";

// The work session: opening one, what the open one changed, and the review
// of the one that ended. state is what the server last answered; the page
// reads it and hands it in, and reads it again on airlock-session-changed,
// which this view sends after every press, whatever came of it. This view
// decides nothing: the server says what a session covers and when it ends.
export class AirlockSession extends LitElement {
  static override properties = {
    state: { attribute: false },
    revision: { attribute: false },
    scope: { state: true },
    numbers: { state: true },
    apps: { state: true },
    appsFailure: { state: true },
    client: { state: true },
    busy: { state: true },
    confirm: { state: true },
    failure: { state: true },
    message: { state: true },
    partly: { state: true },
  };

  declare state: SessionState | undefined;
  // revision is raised by the page whenever a change was undone on it.
  declare revision: number;
  // scope, numbers and client are what the form holds; numbers and client
  // are undefined until the administrator changes them.
  declare scope: SessionScope;
  declare numbers: SessionNumbers | undefined;
  declare client: string | undefined;
  // apps are the Apps that can be named, undefined until they are read.
  declare apps: SessionApp[] | undefined;
  declare appsFailure: string;
  declare busy: boolean;
  // confirm is set while undoing everything waits for its second press.
  declare confirm: boolean;
  declare failure: string;
  declare message: string;
  // partly is set where message says that something was not undone.
  declare partly: boolean;

  constructor() {
    super();
    this.state = undefined;
    this.revision = 0;
    this.apps = undefined;
    this.appsFailure = "";
    this.scope = {};
    this.numbers = undefined;
    this.client = undefined;
    this.busy = false;
    this.confirm = false;
    this.failure = "";
    this.message = "";
    this.partly = false;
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
      .alert {
        margin-bottom: var(--ha-space-3);
      }
      .note,
      small {
        color: var(--secondary-text-color);
        font-size: var(--ha-font-size-s);
      }
      form {
        display: grid;
        grid-template-columns: minmax(0, 1fr);
        gap: var(--ha-space-3);
        justify-items: start;
      }
      select {
        max-width: 100%;
      }
      airlock-changes {
        margin-bottom: var(--ha-space-3);
      }
      label.tick {
        display: flex;
        gap: var(--ha-space-2);
        align-items: flex-start;
      }
      label.field {
        display: grid;
        grid-template-columns: minmax(0, auto);
        max-width: 100%;
        gap: var(--ha-space-1);
      }
      .within {
        margin-inline-start: var(--ha-space-6);
      }
      details {
        max-width: 100%;
      }
      details[open] > * + * {
        margin-top: var(--ha-space-2);
      }
      .row {
        display: flex;
        flex-wrap: wrap;
        gap: var(--ha-space-3);
      }
      dl {
        display: grid;
        grid-template-columns: max-content 1fr;
        gap: var(--ha-space-2) var(--ha-space-4);
        margin: 0 0 var(--ha-space-3);
      }
      dt {
        color: var(--secondary-text-color);
      }
      dd {
        margin: 0;
        overflow-wrap: anywhere;
      }
    `,
  ];

  // hold keeps a press meant for one session from the next, and the second
  // press from being the first one's echo.
  private readonly hold = new Hold(this);
  // reads is raised to read the open session's changes again.
  private reads = 0;
  private again = false;

  // A press waiting for its confirmation belongs to the session shown. A
  // call is counted before its change is on record, so the changes are read
  // once more with the state after the one that counted it.
  override willUpdate(changed: PropertyValues<this>): void {
    if (!changed.has("state")) {
      return;
    }
    const before = changed.get("state");
    const shown = (s: SessionState | undefined): string | undefined => s?.open?.id ?? s?.review?.id;
    if (shown(before) !== shown(this.state)) {
      this.confirm = false;
      this.hold.start();
    }
    const counted = before?.open?.used.writes !== this.state?.open?.used.writes;
    if (counted || this.again) {
      this.reads++;
    }
    this.again = counted;
  }

  // The Apps are read once the administrator unfolds their list: the form is
  // drawn without waiting for Home Assistant.
  private async loadApps(): Promise<void> {
    if (this.apps !== undefined) {
      return;
    }
    try {
      this.apps = (await getSessionApps()).apps;
      this.appsFailure = "";
    } catch (err) {
      this.appsFailure = err instanceof Error ? err.message : String(err);
    }
  }

  // press runs one request and says it is over: the page then reads the
  // state again, also after a failure, which may have found another one.
  private async press(ask: () => Promise<string>): Promise<void> {
    if (this.busy || this.hold.on) {
      return;
    }
    this.busy = true;
    this.confirm = false;
    this.partly = false;
    try {
      this.message = await ask();
      this.failure = "";
    } catch (err) {
      this.message = "";
      this.failure = err instanceof Error ? err.message : String(err);
    } finally {
      this.busy = false;
      this.dispatchEvent(new CustomEvent("airlock-session-changed", { bubbles: true, composed: true }));
    }
  }

  private open(e: Event, client: string, numbers: SessionNumbers): void {
    e.preventDefault();
    void this.press(async () => {
      await postSessionOpen(client, this.scope, numbers);
      // The next one is ticked anew.
      this.scope = {};
      this.numbers = undefined;
      this.client = undefined;
      return "";
    });
  }

  private undoAll(id: string): void {
    if (this.busy || this.hold.on) {
      return;
    }
    if (!this.confirm) {
      this.confirm = true;
      this.hold.start();
      return;
    }
    void this.press(async () => {
      const done = await postSessionUndo(id);
      this.partly = done.left > 0 || done.differs > 0;
      // The lists of changes are read again on it.
      this.dispatchEvent(new CustomEvent("airlock-changes-changed", { bubbles: true, composed: true }));
      return [
        tn("session.undone", done.undone),
        ...(done.differs > 0 ? [tn("session.undone_differs", done.differs)] : []),
        ...(done.left > 0 ? [tn("session.undone_left", done.left)] : []),
      ].join(" ");
    });
  }

  override render() {
    const s = this.state;
    return html`${this.failure ? alert("error", this.failure) : nothing}
    ${this.message ? alert(this.partly ? "warning" : "success", this.message) : nothing}
    ${s === undefined ? nothing : s.open ? keyed(s.open.id, this.renderOpen(s.open)) : s.review ? keyed(s.review.id, this.renderReview(s.review)) : this.renderForm(s)}`;
  }

  private renderForm(s: SessionState) {
    if (s.clients.length === 0) {
      return html`<p>${t("session.about")}</p>
        <p class="note">${t("session.no_client")}</p>`;
    }
    // Only the one there is is chosen without the administrator, and the first
    // tick holds it: an application approved meanwhile never takes its place.
    const wanted = this.client ?? (s.clients.length === 1 ? s.clients[0]?.id : undefined);
    const client = s.clients.find((c) => c.id === wanted)?.id ?? "";
    const numbers = this.numbers ?? s.defaults;
    const chosen = this.scope.apps ?? [];
    const tick = (name: Exclude<keyof SessionScope, "apps">) => html`<label class="tick">
      <input
        type="checkbox"
        .checked=${this.scope[name] ?? false}
        @change=${(e: Event) => {
          this.client = client;
          const on = (e.target as HTMLInputElement).checked;
          // What was there before is part of what acts, and goes with it.
          this.scope = { ...this.scope, [name]: on, ...(name === "acting" && !on ? { existing: false } : {}) };
        }}
      />
      <span>${t(`session.scope.${name}`)}<br /><small>${t(`session.scope.${name}.about`)}</small></span>
    </label>`;
    const app = (a: SessionApp) => html`<label class="tick">
      <input
        type="checkbox"
        .checked=${chosen.includes(a.slug)}
        @change=${(e: Event) => {
          this.client = client;
          const others = chosen.filter((slug) => slug !== a.slug);
          this.scope = { ...this.scope, apps: (e.target as HTMLInputElement).checked ? [...others, a.slug] : others };
        }}
      />
      <span>${a.name ? html`<bdi>${a.name}</bdi> <small>${a.slug}</small>` : a.slug}</span>
    </label>`;
    const something = Object.values(this.scope).some((v) => (Array.isArray(v) ? v.length > 0 : v));
    const number = (name: keyof SessionNumbers) => html`<label class="field">
      ${t(`session.label.${name}`, { max: s.maxima[name] })}
      <input
        type="number"
        required
        min=${name === "minutes" || name === "writes" ? "1" : "0"}
        max=${s.maxima[name]}
        .value=${String(numbers[name])}
        @input=${(e: Event) => (this.numbers = { ...numbers, [name]: Math.trunc((e.target as HTMLInputElement).valueAsNumber || 0) })}
      />
    </label>`;
    return html`<p>${t("session.about")}</p>
      <form @submit=${(e: Event) => this.open(e, client, numbers)}>
        <label class="field">
          ${t("common.label.application")}
          <select @change=${(e: Event) => (this.client = (e.target as HTMLSelectElement).value)}>
            ${client === "" ? html`<option value="" selected>${t("session.choose")}</option>` : nothing}
            ${s.clients.map((c) => html`<option value=${c.id} ?selected=${c.id === client}>${applicationLabel(c.id, c.name)}</option>`)}
          </select>
        </label>
        ${tick("registries")} ${tick("dashboards")} ${tick("acting")}
        ${this.scope.acting ? html`<div class="within">${tick("existing")}</div>` : nothing}
        ${tick("backup")} ${tick("control")}
        <details @toggle=${(e: Event) => void ((e.target as HTMLDetailsElement).open && this.loadApps())}>
          <summary>${tn("session.scope.apps", chosen.length)}</summary>
          <small>${t("session.scope.apps.about")}</small>
          ${this.appsFailure ? alert("error", this.appsFailure) : nothing}
          ${this.apps?.length === 0 ? html`<p class="note">${t("session.no_apps")}</p>` : this.apps?.map(app)}
        </details>
        <div class="row">
          ${number("minutes")} ${number("writes")} ${this.scope.acting ? number("automations") : nothing} ${this.scope.existing ? number("existing") : nothing}
        </div>
        <p class="note">${t("session.still_asks")}</p>
        <button class="accent" type="submit" ?disabled=${this.busy || this.hold.on || client === "" || !something}>${t("session.button.open")}</button>
      </form>`;
  }

  private renderOpen(s: OpenSession) {
    return html`<dl>
        <dt>${t("common.label.application")}</dt>
        <dd>${sessionClient(s)}</dd>
        <dt>${t("session.label.scope")}</dt>
        <dd>${scopeLabel(s.scope)}</dd>
        <dt>${t("session.label.opened")}</dt>
        <dd title=${utcTitle(s.opened)}>${formatTime(s.opened)}</dd>
        <dt>${t("session.label.until")}</dt>
        <dd title=${utcTitle(s.until)}>${formatTime(s.until)}<br /><small>${tn("session.idle", Math.ceil(s.idle_left_seconds / 60))}</small></dd>
        <dt>${t("session.label.used")}</dt>
        <dd>${t("session.used_of", { used: s.used.writes, writes: s.numbers.writes })}${this.renderUsed(s.scope, s.used, s.numbers)}</dd>
      </dl>
      <p><button class="danger" ?disabled=${this.busy || this.hold.on} @click=${() => void this.press(async () => { await postSession("end", s.id); return ""; })}>${t("session.button.end")}</button></p>
      <p class="note">${t("session.changes")}</p>
      <airlock-changes .session=${s.id} .revision=${this.revision + this.reads}></airlock-changes>`;
  }

  // The numbers of what acts, beside the one of all changes.
  private renderUsed(scope: SessionScope, used: SessionUsed, numbers: SessionNumbers) {
    return html`${scope.acting ? html`<br /><small>${t("session.used.automations", { used: used.automations, max: numbers.automations })}</small>` : nothing}
    ${scope.existing ? html`<br /><small>${t("session.used.existing", { used: used.existing, max: numbers.existing })}</small>` : nothing}`;
  }

  private renderReview(s: EndedSession) {
    return html`<p>${t("session.review.about")}</p>
      <dl>
        <dt>${t("common.label.application")}</dt>
        <dd>${sessionClient(s)}</dd>
        <dt>${t("session.label.scope")}</dt>
        <dd>${scopeLabel(s.scope)}</dd>
        <dt>${t("session.label.opened")}</dt>
        <dd title=${utcTitle(s.opened)}>${formatTime(s.opened)}</dd>
        <dt>${t("session.label.ended")}</dt>
        <dd title=${utcTitle(s.ended)}>${formatTime(s.ended)}<br /><small>${endReason(s.reason)}</small></dd>
        ${s.used === undefined
          ? nothing
          : html`<dt>${t("session.label.used")}</dt>
              <dd>${s.used.writes}</dd>`}
        ${s.used?.refused
          ? html`<dt>${t("session.label.refused")}</dt>
              <dd>${s.used.refused}</dd>`
          : nothing}
      </dl>
      <airlock-changes .session=${s.id} .revision=${this.revision}></airlock-changes>
      ${this.confirm ? alert("warning", t("session.undo_confirm")) : nothing}
      <div class="row">
        <button class="accent" ?disabled=${this.busy || this.hold.on} @click=${() => void this.press(async () => { await postSession("acknowledge", s.id); return t("session.acknowledged"); })}>
          ${t("session.button.acknowledge")}
        </button>
        <button class="danger" ?disabled=${this.busy || (this.hold.on && !this.confirm)} @click=${() => this.undoAll(s.id)}>
          ${this.busy ? t("session.button.busy") : this.confirm ? t("session.button.undo_confirm") : t("session.button.undo")}
        </button>
        ${this.confirm ? html`<button class="plain" @click=${() => (this.confirm = false)}>${t("common.cancel")}</button>` : nothing}
      </div>`;
  }
}

customElements.define("airlock-session", AirlockSession);

declare global {
  interface HTMLElementTagNameMap {
    "airlock-session": AirlockSession;
  }
}

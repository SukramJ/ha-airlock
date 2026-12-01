// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html, nothing } from "lit";

import {
  getPresets,
  getRuleSet,
  postAccept,
  postApply,
  postCheck,
  postReset,
  type Checked,
  type EffectShown,
  type Preset,
  type Rule,
  type RuleSet,
  type WrittenWould,
} from "../api.js";
import { t } from "../i18n/index.js";

// resetRule is the name of the one rule a reset leaves, as the server
// names it; it is the server's text, so it is not translated.
const resetRule = "Read everything";

function message(err: unknown): string {
  return err instanceof Error ? err.message : String(err);
}

// summary is one rule in a line: what it is called, whom it is for, and its
// effect. The rule itself is shown as text beside it.
function summary(r: Rule): string {
  const whom = r.clients.client
    ? t("rules.whom.client", { client: r.clients.client })
    : r.clients.profile
      ? t("rules.whom.profile", { profile: r.clients.profile })
      : t("rules.whom.every");
  const line = t("rules.summary", { name: r.name, id: r.id, effect: r.effect, classes: r.classes.join(", "), whom });
  return r.enabled ? line : t("rules.summary.off", { summary: line });
}

// The owner's rules: the set in force as text, a draft, and what the
// server says the draft would change. Every check is the server's: the
// page sends the draft as text and shows the answer. Apply is offered
// only for the text that was checked, unchanged, and sends the hash the
// check answered for it; a draft that loosens the rules takes a second
// press. While the stored rules are broken the page offers the server's
// accept and reset instead, each on a second press. Lit binds every value
// as text, never as markup.
export class AirlockRules extends LitElement {
  static override properties = {
    set: { state: true },
    draft: { state: true },
    checked: { state: true },
    checkedText: { state: true },
    presets: { state: true },
    error: { state: true },
    failure: { state: true },
    message: { state: true },
    confirm: { state: true },
    busy: { state: true },
  };

  declare set: RuleSet | undefined;
  // draft is the text being edited; checked is the server's answer for
  // checkedText, which the draft must still equal for Apply.
  declare draft: string;
  declare checked: Checked | undefined;
  declare checkedText: string;
  declare presets: Preset[];
  // error is why the rules could not be read, failure why the last press
  // did not do what it asked, message what the last press did.
  declare error: string;
  declare failure: string;
  declare message: string;
  // confirm names the act waiting for its second press: apply, accept or
  // reset.
  declare confirm: string;
  // busy is set while a press waits for its answer; no other is sent.
  declare busy: boolean;

  constructor() {
    super();
    this.set = undefined;
    this.draft = "";
    this.checked = undefined;
    this.checkedText = "";
    this.presets = [];
    this.error = "";
    this.failure = "";
    this.message = "";
    this.confirm = "";
    this.busy = false;
  }

  static override styles = css`
    :host {
      display: block;
    }
    p {
      margin: 0 0 var(--ha-space-3);
    }
    h3 {
      font-size: var(--ha-font-size-m);
      font-weight: var(--ha-font-weight-medium);
      margin: var(--ha-space-4) 0 var(--ha-space-2);
    }
    textarea,
    pre {
      box-sizing: border-box;
      width: 100%;
      font-family: var(--ha-font-family-code, monospace);
      font-size: var(--ha-font-size-s);
      color: var(--primary-text-color);
      background: var(--secondary-background-color);
      border: 1px solid var(--divider-color);
      border-radius: 4px;
      padding: var(--ha-space-2);
      white-space: pre-wrap;
      overflow-wrap: anywhere;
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
      margin-bottom: var(--ha-space-3);
    }
    .done {
      border-left: 4px solid var(--success-color);
      padding: var(--ha-space-2) var(--ha-space-3);
      background: var(--secondary-background-color);
      margin-bottom: var(--ha-space-3);
    }
    .loosens {
      color: var(--error-color);
      font-weight: var(--ha-font-weight-medium);
    }
    small,
    .note {
      color: var(--secondary-text-color);
      font-size: var(--ha-font-size-s);
    }
    ul {
      margin: 0 0 var(--ha-space-3);
      padding-left: var(--ha-space-5, 20px);
    }
    li {
      overflow-wrap: anywhere;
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
    code {
      font-size: var(--ha-font-size-s);
    }
  `;

  override connectedCallback(): void {
    super.connectedCallback();
    void this.load(true);
    void this.loadPresets();
  }

  // load reads the rules; fresh puts the set in force into the draft.
  private async load(fresh: boolean): Promise<void> {
    try {
      const set = await getRuleSet();
      this.set = set;
      if (fresh) {
        this.draft = set.text;
        this.checked = undefined;
        this.checkedText = "";
      }
      this.error = "";
    } catch (err) {
      this.error = message(err);
    }
  }

  private async loadPresets(): Promise<void> {
    try {
      this.presets = (await getPresets()).presets;
    } catch (err) {
      this.error = message(err);
    }
  }

  private edit(e: Event): void {
    this.draft = (e.target as HTMLTextAreaElement).value;
    this.confirm = "";
  }

  private async check(): Promise<void> {
    if (this.busy || !this.set) {
      return;
    }
    this.busy = true;
    this.confirm = "";
    const text = this.draft;
    try {
      this.checked = await postCheck(this.set.hash, text);
      this.checkedText = text;
      this.failure = "";
      this.message = "";
    } catch (err) {
      this.checked = undefined;
      this.failure = message(err);
    } finally {
      this.busy = false;
    }
  }

  // applicable says whether Apply may be offered: a valid check of exactly
  // this text, made from the set in force.
  private applicable(): boolean {
    const c = this.checked;
    return c !== undefined && c.valid && !c.stale && this.checkedText === this.draft;
  }

  private async apply(): Promise<void> {
    const c = this.checked;
    if (this.busy || !this.set || !c || !c.shown || !this.applicable()) {
      return;
    }
    if (c.loosens && this.confirm !== "apply") {
      this.confirm = "apply";
      return;
    }
    this.busy = true;
    this.confirm = "";
    try {
      const done = await postApply(this.set.hash, this.checkedText, c.shown);
      this.message = t("rules.done.applied", { count: done.count });
      this.failure = "";
      this.changed();
      await this.load(true);
    } catch (err) {
      // The check no longer holds: Apply waits for a new one.
      this.checked = undefined;
      this.checkedText = "";
      this.failure = message(err);
      await this.load(false);
    } finally {
      this.busy = false;
    }
  }

  private async acceptOrReset(act: "accept" | "reset"): Promise<void> {
    if (this.busy || !this.set) {
      return;
    }
    if (this.confirm !== act) {
      this.confirm = act;
      return;
    }
    this.busy = true;
    this.confirm = "";
    try {
      if (act === "accept") {
        await postAccept(this.set.hash);
        this.message = t("rules.done.accepted");
      } else {
        await postReset();
        this.message = t("rules.done.reset", { name: resetRule });
      }
      this.failure = "";
      this.changed();
    } catch (err) {
      this.failure = message(err);
    } finally {
      this.busy = false;
      await this.load(true);
    }
  }

  // changed tells the page that the rules in force changed, so that what
  // it shows of them is read again.
  private changed(): void {
    this.dispatchEvent(new CustomEvent("airlock-rules-changed", { bubbles: true, composed: true }));
  }

  // addPreset appends a preset's rules to the draft. Nothing is applied:
  // the draft is checked and applied like any other.
  private addPreset(p: Preset): void {
    let parsed: { version?: unknown; rules?: unknown };
    try {
      parsed = JSON.parse(this.draft) as { version?: unknown; rules?: unknown };
    } catch {
      this.failure = t("rules.preset.not_json");
      return;
    }
    if (parsed === null || typeof parsed !== "object" || !Array.isArray(parsed.rules)) {
      this.failure = t("rules.preset.no_list");
      return;
    }
    parsed.rules = [...(parsed.rules as unknown[]), ...p.rules];
    this.draft = JSON.stringify(parsed, null, 2) + "\n";
    this.confirm = "";
    this.failure = "";
    this.message = t("rules.preset.added", { name: p.name });
  }

  override render() {
    return html`
      ${this.error ? html`<div class="alert" role="alert">${this.error}</div>` : nothing}
      ${this.failure ? html`<div class="alert" role="alert">${this.failure}</div>` : nothing}
      ${this.message ? html`<div class="done" role="status">${this.message}</div>` : nothing}
      ${this.set ? (this.set.broken ? this.renderBroken(this.set) : this.renderEditor(this.set)) : nothing}
    `;
  }

  private renderBroken(s: RuleSet) {
    return html`
      <div class="alert" role="alert"><strong>${t("rules.broken.title")}</strong> ${s.broken}</div>
      ${s.acceptable
        ? html`<p>${t("rules.broken.acceptable")}</p>
            <pre>${s.text}</pre>
            <button ?disabled=${this.busy} @click=${() => void this.acceptOrReset("accept")}>
              ${this.confirm === "accept" ? t("rules.button.accept_confirm") : t("rules.button.accept")}
            </button>`
        : s.text
          ? html`<p>${t("rules.broken.unusable")}</p>
              <pre>${s.text}</pre>`
          : nothing}
      <button class="stop" ?disabled=${this.busy} @click=${() => void this.acceptOrReset("reset")}>
        ${this.confirm === "reset"
          ? t("rules.button.reset_confirm", { name: resetRule })
          : t("rules.button.reset", { name: resetRule })}
      </button>
      ${this.confirm ? html`<button @click=${() => (this.confirm = "")}>${t("common.cancel")}</button>` : nothing}
    `;
  }

  private renderEditor(s: RuleSet) {
    const changed = this.draft !== s.text;
    return html`
      <p>${t("rules.in_force", { count: s.count })}</p>
      <label for="draft" class="note">${t("rules.label.draft")}</label>
      <textarea id="draft" rows="18" spellcheck="false" .value=${this.draft} @input=${this.edit}></textarea>
      <div>
        <button ?disabled=${this.busy} @click=${() => void this.check()}>${t("rules.button.check")}</button>
        <button
          class=${this.checked?.loosens ? "stop" : ""}
          ?disabled=${this.busy || !this.applicable()}
          @click=${() => void this.apply()}
        >
          ${this.confirm === "apply" ? t("rules.button.apply_confirm") : t("rules.button.apply")}
        </button>
        ${this.confirm ? html`<button @click=${() => (this.confirm = "")}>${t("common.cancel")}</button>` : nothing}
        <button ?disabled=${this.busy} @click=${() => void this.load(true)}>
          ${changed ? t("rules.button.discard") : t("rules.button.reread")}
        </button>
      </div>
      <p class="note">
        ${t("rules.note.apply")}
        <code>${s.hash}</code>
      </p>
      ${this.checked ? this.renderChecked(this.checked) : nothing} ${this.renderPresets()}
    `;
  }

  private renderChecked(c: Checked) {
    if (!c.valid) {
      return html`<div class="alert" role="alert">${t("rules.invalid", { error: c.error ?? "" })}</div>`;
    }
    const r = c.rules;
    const none = r.added.length + r.removed.length + r.changed.length === 0;
    return html`
      <h3>${t("rules.checked.heading")}</h3>
      ${this.checkedText !== this.draft
        ? html`<div class="alert" role="alert">${t("rules.checked.edited")}</div>`
        : nothing}
      ${c.stale
        ? html`<div class="alert" role="alert">
            ${t("rules.checked.stale")}
          </div>`
        : nothing}
      ${c.loosens
        ? html`<p class="loosens">${t("rules.checked.loosens")}</p>`
        : nothing}
      ${none ? html`<p>${t("rules.checked.none")}</p>` : nothing}
      ${r.added.length
        ? html`<p>${t("rules.checked.added")}</p>
            <ul>
              ${r.added.map((a) => this.renderLine(summary(a.rule), a.loosens))}
            </ul>`
        : nothing}
      ${r.removed.length
        ? html`<p>${t("rules.checked.removed")}</p>
            <ul>
              ${r.removed.map((a) => this.renderLine(summary(a.rule), a.loosens))}
            </ul>`
        : nothing}
      ${r.changed.length
        ? html`<p>${t("rules.checked.changed")}</p>
            <ul>
              ${r.changed.map((a) =>
                this.renderLine(`${summary(a.before)} → ${summary(a.after)}`, a.loosens),
              )}
            </ul>`
        : nothing}
      ${this.renderEffects(c)} ${this.renderWritten(c)}
    `;
  }

  // renderWritten shows what ha-airlock wrote that the draft decides
  // otherwise. It is shown only: Apply asks for no second press for it.
  // A list that could not be read says so, never that nothing changes.
  private renderWritten(c: Checked) {
    if (c.written_unread) {
      return html`<p class="note">${t("rules.written.unread", { reason: c.written_unread })}</p>`;
    }
    if (c.written.length === 0) {
      return html`<p class="note">${t("rules.written.none")}</p>`;
    }
    return html`<p>${t("rules.written.some")}</p>
      <ul>
        ${c.written.map((w) => this.renderWrittenLine(w))}
      </ul>`;
  }

  private renderWrittenLine(w: WrittenWould) {
    const what = w.object || w.key || "";
    const to = w.state === "flagged" ? "loosens" : "";
    // An item the draft leaves undecided has no known difference: its
    // reason is shown in place of a move from one state to another.
    if (w.state === "undecided") {
      return html`<li>
        ${t("written.title", { kind: w.kind, what })}:
        ${t("rules.written.undecided", { reason: w.reason ?? "" })}
        ${w.place ? html`<br /><small>${t("written.at", { place: w.place })}</small>` : nothing}
        <br /><small>${w.client_name ? `${w.client_name} (${w.client})` : w.client}</small>
      </li>`;
    }
    return html`<li>
      ${t("written.title", { kind: w.kind, what })}: ${t(`rules.written.state.${w.from}`)} →
      <span class=${to}>${t(`rules.written.state.${w.state}`)}</span>
      ${w.rules.length > 0 ? html`<br /><small>${t("rules.written.rules", { rules: w.rules.join(", ") })}</small>` : nothing}
      ${w.place ? html`<br /><small>${t("written.at", { place: w.place })}</small>` : nothing}
      ${w.reason ? html`<br /><small>${w.reason}</small>` : nothing}
      <br /><small>${w.client_name ? `${w.client_name} (${w.client})` : w.client}</small>
    </li>`;
  }

  private renderLine(text: string, loosens: boolean) {
    return html`<li>${text}${loosens ? html` <span class="loosens">${t("rules.checked.line_loosens")}</span>` : nothing}</li>`;
  }

  private renderEffects(c: Checked) {
    if (c.unread) {
      return html`<p class="note">${t("rules.effects.unread", { reason: c.unread })}</p>`;
    }
    if (c.effects.length === 0) {
      return html`<p class="note">${t("rules.effects.none")}</p>`;
    }
    return html`<p>${t("rules.effects.some")}</p>
      <div class="scroll">
        <table>
          <thead>
            <tr>
              <th>${t("common.label.application")}</th>
              <th>${t("rules.effects.column.class")}</th>
              <th>${t("rules.effects.column.from")}</th>
              <th>${t("rules.effects.column.to")}</th>
              <th>${t("rules.effects.column.entities")}</th>
            </tr>
          </thead>
          <tbody>
            ${c.effects.map((e) => this.renderEffect(e))}
          </tbody>
        </table>
      </div>
      <p class="note">${t("rules.effects.note")}</p>`;
  }

  private renderEffect(e: EffectShown) {
    const more = e.count - e.examples.length;
    return html`<tr>
      <td>${e.client.id} <small>(${e.client.profile})</small></td>
      <td>${e.class}</td>
      <td>${e.from}</td>
      <td class=${e.loosens ? "loosens" : ""}>${e.to}</td>
      <td>
        ${more > 0
          ? t("rules.effects.more", { count: e.count, examples: e.examples.join(", "), more })
          : `${e.count}: ${e.examples.join(", ")}`}
      </td>
    </tr>`;
  }

  private renderPresets() {
    if (this.presets.length === 0) {
      return nothing;
    }
    return html`<h3>${t("rules.presets.heading")}</h3>
      <p class="note">${t("rules.presets.note")}</p>
      ${this.presets.map(
        (p) =>
          html`<p>
            <strong>${p.name}</strong>: ${p.description}<br />
            <button ?disabled=${this.busy} @click=${() => this.addPreset(p)}>${t("rules.presets.add")}</button>
          </p>`,
      )}`;
  }
}

customElements.define("airlock-rules", AirlockRules);

declare global {
  interface HTMLElementTagNameMap {
    "airlock-rules": AirlockRules;
  }
}

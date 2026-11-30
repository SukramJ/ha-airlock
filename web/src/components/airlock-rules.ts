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
} from "../api.js";

function message(err: unknown): string {
  return err instanceof Error ? err.message : String(err);
}

// summary is one rule in a line: what it is called, whom it is for, and its
// effect. The rule itself is shown as text beside it.
function summary(r: Rule): string {
  const whom = r.clients.client
    ? `client ${r.clients.client}`
    : r.clients.profile
      ? `profile ${r.clients.profile}`
      : "every client";
  return `${r.name} (${r.id}): ${r.effect} ${r.classes.join(", ")} for ${whom}${r.enabled ? "" : ", switched off"}`;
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
      this.message = `Applied: ${done.count} rules are in force, recorded in the audit log.`;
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
        this.message = "Accepted: the stored rules are in force again, and your acceptance is recorded.";
      } else {
        await postReset();
        this.message = 'Reset: the only rule is "Read everything", and the reset is recorded.';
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
      this.failure = "The draft is not JSON; correct it before adding a preset.";
      return;
    }
    if (parsed === null || typeof parsed !== "object" || !Array.isArray(parsed.rules)) {
      this.failure = "The draft holds no list of rules; correct it before adding a preset.";
      return;
    }
    parsed.rules = [...(parsed.rules as unknown[]), ...p.rules];
    this.draft = JSON.stringify(parsed, null, 2) + "\n";
    this.confirm = "";
    this.failure = "";
    this.message = `"${p.name}" is added to the draft. Check it to see what it changes, then apply it.`;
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
      <div class="alert" role="alert"><strong>Every tool call is refused.</strong> ${s.broken}</div>
      ${s.acceptable
        ? html`<p>
              Below are the stored rules as they would be in force. Accept them only if you know who changed them, and
              why.
            </p>
            <pre>${s.text}</pre>
            <button ?disabled=${this.busy} @click=${() => void this.acceptOrReset("accept")}>
              ${this.confirm === "accept" ? "Press again to accept: these rules decide every call" : "Accept these rules"}
            </button>`
        : s.text
          ? html`<p>The stored file cannot be used, so it cannot be accepted. It reads:</p>
              <pre>${s.text}</pre>`
          : nothing}
      <button class="stop" ?disabled=${this.busy} @click=${() => void this.acceptOrReset("reset")}>
        ${this.confirm === "reset" ? 'Press again to reset: only "Read everything" stays' : 'Reset to "Read everything"'}
      </button>
      ${this.confirm ? html`<button @click=${() => (this.confirm = "")}>Cancel</button>` : nothing}
    `;
  }

  private renderEditor(s: RuleSet) {
    const changed = this.draft !== s.text;
    return html`
      <p>
        ${s.count} rules are in force. Every tool call is decided by them, with the strictest effect that matches; a
        call no rule matches is refused, and a list leaves out what no rule allows. A configuration change always waits
        for approval.
      </p>
      <label for="draft" class="note">Draft (the rules as JSON)</label>
      <textarea id="draft" rows="18" spellcheck="false" .value=${this.draft} @input=${this.edit}></textarea>
      <div>
        <button ?disabled=${this.busy} @click=${() => void this.check()}>Check</button>
        <button
          class=${this.checked?.loosens ? "stop" : ""}
          ?disabled=${this.busy || !this.applicable()}
          @click=${() => void this.apply()}
        >
          ${this.confirm === "apply" ? "Press again to apply: this loosens the rules" : "Apply"}
        </button>
        ${this.confirm ? html`<button @click=${() => (this.confirm = "")}>Cancel</button>` : nothing}
        <button ?disabled=${this.busy} @click=${() => void this.load(true)}>
          ${changed ? "Discard the draft" : "Read the rules again"}
        </button>
      </div>
      <p class="note">
        Apply is offered once the draft is checked, and only for the text that was checked. Hash of the rules in force:
        <code>${s.hash}</code>
      </p>
      ${this.checked ? this.renderChecked(this.checked) : nothing} ${this.renderPresets()}
    `;
  }

  private renderChecked(c: Checked) {
    if (!c.valid) {
      return html`<div class="alert" role="alert">The draft cannot be applied: ${c.error}</div>`;
    }
    const r = c.rules;
    const none = r.added.length + r.removed.length + r.changed.length === 0;
    return html`
      <h3>What the draft changes</h3>
      ${this.checkedText !== this.draft
        ? html`<div class="alert" role="alert">The draft was edited after the check. Check it again.</div>`
        : nothing}
      ${c.stale
        ? html`<div class="alert" role="alert">
            The rules in force changed since this page read them. Discard the draft or copy it, and start from the rules
            in force.
          </div>`
        : nothing}
      ${c.loosens
        ? html`<p class="loosens">This draft loosens the rules: it lets calls run that are refused or wait now.</p>`
        : nothing}
      ${none ? html`<p>No rule changes.</p>` : nothing}
      ${r.added.length
        ? html`<p>Added:</p>
            <ul>
              ${r.added.map((a) => this.renderLine(summary(a.rule), a.loosens))}
            </ul>`
        : nothing}
      ${r.removed.length
        ? html`<p>Removed:</p>
            <ul>
              ${r.removed.map((a) => this.renderLine(summary(a.rule), a.loosens))}
            </ul>`
        : nothing}
      ${r.changed.length
        ? html`<p>Changed:</p>
            <ul>
              ${r.changed.map((a) =>
                this.renderLine(`${summary(a.before)} → ${summary(a.after)}`, a.loosens),
              )}
            </ul>`
        : nothing}
      ${this.renderEffects(c)}
    `;
  }

  private renderLine(text: string, loosens: boolean) {
    return html`<li>${text}${loosens ? html` <span class="loosens">— loosens</span>` : nothing}</li>`;
  }

  private renderEffects(c: Checked) {
    if (c.unread) {
      return html`<p class="note">
        What it changes for each entity could not be read: Home Assistant could not be read: ${c.unread}. The rules above
        are compared all the same.
      </p>`;
    }
    if (c.effects.length === 0) {
      return html`<p class="note">For the approved applications, no entity is decided otherwise.</p>`;
    }
    return html`<p>For the approved applications, these entities are decided otherwise:</p>
      <div class="scroll">
        <table>
          <thead>
            <tr>
              <th>Application</th>
              <th>Class</th>
              <th>From</th>
              <th>To</th>
              <th>Entities</th>
            </tr>
          </thead>
          <tbody>
            ${c.effects.map((e) => this.renderEffect(e))}
          </tbody>
        </table>
      </div>
      <p class="note">Tools that name no entity are compared by the rules above only.</p>`;
  }

  private renderEffect(e: EffectShown) {
    const more = e.count - e.examples.length;
    return html`<tr>
      <td>${e.client.id} <small>(${e.client.profile})</small></td>
      <td>${e.class}</td>
      <td>${e.from}</td>
      <td class=${e.loosens ? "loosens" : ""}>${e.to}</td>
      <td>${e.count}: ${e.examples.join(", ")}${more > 0 ? ` and ${more} more` : ""}</td>
    </tr>`;
  }

  private renderPresets() {
    if (this.presets.length === 0) {
      return nothing;
    }
    return html`<h3>Presets</h3>
      <p class="note">A preset is added to the draft; check the draft and apply it to put it in force.</p>
      ${this.presets.map(
        (p) =>
          html`<p>
            <strong>${p.name}</strong>: ${p.description}<br />
            <button ?disabled=${this.busy} @click=${() => this.addPreset(p)}>Add to the draft</button>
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

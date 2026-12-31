// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html, nothing } from "lit";

import {
  getClients,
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
  type Client,
} from "../api.js";
import { askAgain } from "../again.js";
import { alert, controls } from "../controls.js";
import { Hold } from "../hold.js";
import { known, t, tn } from "../i18n/index.js";
import { applicationLabel, classLabel, effectLabel, isolated, kindLabel } from "../labels.js";
import { getClasses, type ClassOffered } from "../rules/api.js";
import * as rt from "../rules/rule-text.js";

import "./airlock-rule-form.js";
import { effectStyles, renderEffect } from "./cell.js";

// resetRule is the name of the one rule a reset leaves, as the server
// names it; it is the server's text, so it is not translated.
const resetRule = "Read everything";

function message(err: unknown): string {
  return err instanceof Error ? err.message : String(err);
}

// selects is what a selector of the rule names, every condition with its
// values, "" for none.
function selects(r: rt.JsonObject, part: rt.SelectorPart): string {
  const parts = rt.selectsAll(r, part) ? [t("rules.form.all")] : [];
  for (const list of rt.selectorLists) {
    const v = rt.values(r, part, list);
    if (v.length > 0) {
      parts.push(`${t(listKey(list))}: ${v.join(", ")}`);
    }
  }
  return parts.join(` ${t("rules.and")} `);
}

// summary is one rule in a line, with everything that decides: what it is
// called and its id, what it selects and excepts, whom it is for, and its
// effect.
function summary(r: Rule): string {
  const clients = rt.names(r.clients.client);
  const profiles = rt.names(r.clients.profile);
  const whom =
    clients.length > 0
      ? t(clients.length > 1 ? "rules.whom.clients" : "rules.whom.client", { client: clients.map((id) => applicationLabel(id)).join(", ") })
      : profiles.length > 0
        ? t(profiles.length > 1 ? "rules.whom.profiles" : "rules.whom.profile", { profile: profiles.join(", ") })
        : t("rules.whom.every");
  const text = r as unknown as rt.JsonObject;
  const except = selects(text, "except");
  const line = t("rules.summary", {
    name: isolated(r.name || r.id),
    id: r.id,
    selects: [selects(text, "subject") || "—", ...(except ? [t("rules.column.except", { except })] : [])].join("; "),
    effect: effectLabel(r.effect),
    classes: r.classes.map(classLabel).join(", "),
    whom,
  });
  return r.enabled ? line : t("rules.summary.off", { summary: line });
}

// presetText is a preset's name or description in the page's language, by
// its id; a preset the page has no text for keeps the server's.
function presetText(p: Preset, field: "name" | "description"): string {
  const key = `preset.${p.id}.${field}`;
  return known(key) ? t(key) : p[field];
}

// listKey names a selector list in the page's language.
function listKey(list: rt.SelectorList): Parameters<typeof t>[0] {
  return `rules.form.list.${list}` as Parameters<typeof t>[0];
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
    active: { attribute: false },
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
    mode: { state: true },
    selected: { state: true },
    search: { state: true },
    effectShown: { state: true },
    classShown: { state: true },
    changedOnly: { state: true },
    offered: { state: true },
    clients: { state: true },
  };

  // active says that the view is shown; shown again, it reads again which
  // applications a rule may name.
  declare active: boolean;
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
  // mode is how the draft is edited: as a form over its rules, or as
  // text. Both edit the one draft text.
  declare mode: "form" | "text";
  // selected is the id of the rule the form shows, "" for none.
  declare selected: string;
  // search, effectShown, classShown and changedOnly narrow the table of
  // rules; they change nothing in the draft.
  declare search: string;
  declare effectShown: string;
  declare classShown: string;
  declare changedOnly: boolean;
  declare offered: ClassOffered[];
  declare clients: Client[];

  // hold keeps a second press from being the first one's echo.
  private readonly hold = new Hold(this);
  // wasDraft is what the page was last told about the draft, so that it is
  // told only of a change.
  private wasDraft = false;

  constructor() {
    super();
    this.active = false;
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
    this.mode = "form";
    this.selected = "";
    this.search = "";
    this.effectShown = "";
    this.classShown = "";
    this.changedOnly = false;
    this.offered = [];
    this.clients = [];
  }

  static override styles = [
    controls,
    effectStyles,
    css`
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
    textarea {
      width: 100%;
      white-space: pre-wrap;
      overflow-wrap: anywhere;
    }
    pre {
      box-sizing: border-box;
      width: 100%;
      font-family: var(--ha-font-family-code, monospace);
      font-size: var(--ha-font-size-s);
      color: var(--primary-text-color);
      background: var(--secondary-background-color);
      border: 1px solid var(--divider-color);
      border-radius: var(--ha-border-radius-sm);
      padding: var(--ha-space-2);
      white-space: pre-wrap;
      overflow-wrap: anywhere;
    }
    button {
      margin: var(--ha-space-2) var(--ha-space-2) 0 0;
    }
    .alert {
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
      margin: var(--ha-space-2) 0;
    }
    code {
      font-size: var(--ha-font-size-s);
    }
    .toolbar,
    .filters,
    .bar {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      gap: var(--ha-space-2, 8px);
    }
    .grow {
      flex: 1;
    }
    .filters {
      margin: var(--ha-space-2, 8px) 0;
    }
    .filters input:not([type="checkbox"]) {
      flex: 1 1 220px;
      max-width: 360px;
    }
    .check {
      display: inline-flex;
      gap: 6px;
      align-items: center;
    }
    /* One control of two halves: the buttons lose their own pill and
       fill, the group draws the outline, the pressed half the primary
       fill. */
    .seg {
      display: inline-flex;
      border: 1px solid var(--ha-color-border-neutral-quiet);
      border-radius: var(--ha-border-radius-pill);
      overflow: hidden;
    }
    .seg button {
      border: 0;
      border-right: 1px solid var(--ha-color-border-neutral-quiet);
      border-radius: 0;
      margin: 0;
      background-color: transparent;
    }
    .seg button:last-child {
      border-right: 0;
    }
    /* Under the pointer a quiet fill, not the filled button's. */
    .seg button:not(:disabled):not([aria-pressed="true"]):hover {
      background-color: var(--ha-color-fill-neutral-quiet-hover);
    }
    .seg button[aria-pressed="true"] {
      color: var(--ha-color-on-primary-normal);
      background-color: var(--ha-color-fill-primary-normal-resting);
    }
    .split {
      display: flex;
      flex-wrap: wrap;
      gap: var(--ha-space-4, 16px);
      align-items: flex-start;
    }
    .table {
      flex: 999 1 480px;
      min-width: 0;
    }
    .form {
      flex: 1 1 340px;
      max-width: 520px;
      border: 1px solid var(--divider-color);
      border-radius: 12px;
      padding: var(--ha-space-3, 12px);
    }
    tr.selected {
      background: var(--secondary-background-color);
    }
    tr.off {
      opacity: 0.65;
    }
    /* The rule's name opens it in the form: a link in the text, not a
       button's pill, also under the pointer. */
    button.link {
      display: inline;
      min-height: 0;
      border: 0;
      border-radius: 0;
      background: none;
      padding: 0;
      margin: 0;
      color: var(--primary-color);
      font: inherit;
      font-weight: var(--ha-font-weight-medium, 500);
      cursor: pointer;
      text-align: left;
    }
    button.link:not(:disabled):hover {
      background: none;
      text-decoration: underline;
    }
    .id {
      font-family: var(--ha-font-family-code, monospace);
      font-size: 12px;
      color: var(--secondary-text-color);
    }
    .bar {
      position: sticky;
      bottom: 0;
      z-index: 1;
      margin-top: var(--ha-space-3, 12px);
      padding: var(--ha-space-2, 8px) var(--ha-space-3, 12px);
      background: var(--card-background-color);
      border: 1px solid var(--divider-color);
      border-radius: 12px;
      box-shadow: 0 -2px 8px rgb(0 0 0 / 8%);
    }
  `,
  ];

  override connectedCallback(): void {
    super.connectedCallback();
    void this.load(true);
    void this.loadPresets();
    void this.loadForm();
  }

  // loadForm reads what the form offers: the classes with their effects,
  // and the approved clients a rule may name.
  private async loadForm(): Promise<void> {
    try {
      this.offered = await getClasses();
      this.clients = (await getClients()).clients;
    } catch (err) {
      this.error = message(err);
    }
  }

  // updated tells the page whether a draft differs from the rules in
  // force, for the navigation's mark: the draft lives here, while the page
  // is open, and is never stored.
  override updated(changed: Map<string, unknown>): void {
    if (askAgain(this, changed)) {
      void this.loadForm();
    }
    const draft = this.set !== undefined && !this.set.broken && this.draft !== this.set.text;
    if (draft !== this.wasDraft) {
      this.wasDraft = draft;
      this.dispatchEvent(new CustomEvent<boolean>("airlock-rules-draft", { detail: draft, bubbles: true, composed: true }));
    }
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
    if (this.busy || this.hold.on || !this.set || !c || !c.shown || !this.applicable()) {
      return;
    }
    if (c.loosens && this.confirm !== "apply") {
      this.confirm = "apply";
      this.hold.start();
      return;
    }
    this.busy = true;
    this.confirm = "";
    try {
      const done = await postApply(this.set.hash, this.checkedText, c.shown);
      this.message = tn("rules.done.applied", done.count);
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
    if (this.busy || this.hold.on || !this.set) {
      return;
    }
    if (this.confirm !== act) {
      this.confirm = act;
      this.hold.start();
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
      ${this.error ? alert("error", this.error) : nothing}
      ${this.failure ? alert("error", this.failure) : nothing}
      ${this.message ? alert("success", this.message) : nothing}
      ${this.set ? (this.set.broken ? this.renderBroken(this.set) : this.renderEditor(this.set)) : nothing}
    `;
  }

  private renderBroken(s: RuleSet) {
    return html`
      ${alert("error", s.broken, t("rules.broken.title"))}
      ${s.acceptable
        ? html`<p>${t("rules.broken.acceptable")}</p>
            <pre>${s.text}</pre>
            <button class=${this.confirm === "accept" ? "danger" : ""} ?disabled=${this.busy} aria-disabled=${this.hold.on} @click=${() => void this.acceptOrReset("accept")}>
              ${this.confirm === "accept" ? t("rules.button.accept_confirm") : t("rules.button.accept")}
            </button>`
        : s.text
          ? html`<p>${t("rules.broken.unusable")}</p>
              <pre>${s.text}</pre>`
          : nothing}
      <button class=${this.confirm === "reset" ? "danger" : ""} ?disabled=${this.busy} aria-disabled=${this.hold.on} @click=${() => void this.acceptOrReset("reset")}>
        ${this.confirm === "reset"
          ? t("rules.button.reset_confirm", { name: resetRule })
          : t("rules.button.reset", { name: resetRule })}
      </button>
      ${this.confirm ? html`<button class="plain" @click=${() => (this.confirm = "")}>${t("common.cancel")}</button>` : nothing}
    `;
  }

  private renderEditor(s: RuleSet) {
    const changed = this.draft !== s.text;
    let parsed: rt.RuleSet | undefined;
    let unreadable = "";
    try {
      parsed = rt.parse(this.draft);
    } catch (err) {
      unreadable = message(err);
    }
    const form = this.mode === "form" && parsed !== undefined;
    return html`
      <div class="toolbar">
        <p>${tn("rules.in_force", s.count)}</p>
        <span class="grow"></span>
        <div class="seg" role="group" aria-label=${t("rules.mode.label")}>
          <button aria-pressed=${this.mode === "form"} @click=${() => (this.mode = "form")}>${t("rules.mode.form")}</button>
          <button aria-pressed=${this.mode === "text"} @click=${() => (this.mode = "text")}>${t("rules.mode.text")}</button>
        </div>
        ${parsed ? html`<button @click=${() => this.addRule()}>${t("rules.button.new")}</button>` : nothing}
      </div>
      ${this.mode === "form" && unreadable
        ? alert("error", t("rules.form.unreadable", { error: unreadable }))
        : nothing}
      ${form && parsed ? this.renderForm(s, parsed) : this.renderText()}
      <div class="bar" role="region" aria-label=${t("rules.bar.label")}>
        ${changed
          ? html`<span class="chip dense draft">${t("rules.bar.draft")}</span>
              <span>${parsed ? this.draftSummary(s, parsed) : t("rules.bar.text_only")}</span>`
          : html`<span class="note">${t("rules.bar.none")}</span>`}
        <span class="grow"></span>
        <button class="plain" ?disabled=${this.busy || !changed} @click=${() => void this.load(true)}>${t("rules.button.discard")}</button>
        <button ?disabled=${this.busy} @click=${() => void this.check()}>${t("rules.button.check")}</button>
        <button
          class=${this.checked?.loosens ? "danger" : "accent"}
          ?disabled=${this.busy || !this.applicable()}
          aria-disabled=${this.hold.on}
          @click=${() => void this.apply()}
        >
          ${this.confirm === "apply" ? t("rules.button.apply_confirm") : t("rules.button.apply")}
        </button>
        ${this.confirm ? html`<button class="plain" @click=${() => (this.confirm = "")}>${t("common.cancel")}</button>` : nothing}
      </div>
      <p class="note">
        ${t("rules.note.apply")}
        <code>${s.hash}</code>
      </p>
      ${this.checked ? this.renderChecked(this.checked) : nothing} ${this.renderPresets()}
    `;
  }

  private renderText() {
    return html`<label for="draft" class="note">${t("rules.label.draft")}</label>
      <textarea id="draft" rows="18" spellcheck="false" .value=${this.draft} @input=${this.edit}></textarea>`;
  }

  // inForceRules are the rules in force by id, as their text: the table
  // marks a rule of the draft that differs.
  private inForceRules(s: RuleSet): Map<string, string> {
    const out = new Map<string, string>();
    try {
      for (const r of rt.parse(s.text).rules) {
        out.set(rt.text(r, "id"), JSON.stringify(r));
      }
    } catch {
      // A rule set in force that does not parse is shown as broken.
    }
    return out;
  }

  private draftSummary(s: RuleSet, parsed: rt.RuleSet): string {
    const before = this.inForceRules(s);
    const ids = new Set(parsed.rules.map((r) => rt.text(r, "id")));
    let changed = 0;
    for (const r of parsed.rules) {
      if (before.get(rt.text(r, "id")) !== JSON.stringify(r)) {
        changed++;
      }
    }
    const removed = [...before.keys()].filter((id) => !ids.has(id)).length;
    return tn("rules.bar.summary", changed, { removed });
  }

  // rewrite writes the parsed draft back into the draft text after an edit
  // through the form; the check of an earlier text no longer holds.
  private rewrite(parsed: rt.RuleSet): void {
    this.draft = rt.write(parsed) + "\n";
    this.confirm = "";
  }

  private addRule(): void {
    let parsed: rt.RuleSet;
    try {
      parsed = rt.parse(this.draft);
    } catch {
      return;
    }
    const rule = rt.newRule(parsed, t("rules.form.new_name"));
    parsed.rules.push(rule);
    this.rewrite(parsed);
    this.selected = rt.text(rule, "id");
    this.mode = "form";
  }

  private renderForm(s: RuleSet, parsed: rt.RuleSet) {
    const before = this.inForceRules(s);
    const q = this.search.trim().toLowerCase();
    const shown = parsed.rules.filter((r) => {
      if (q && !JSON.stringify(r).toLowerCase().includes(q)) {
        return false;
      }
      if (this.effectShown && rt.text(r, "effect") !== this.effectShown) {
        return false;
      }
      if (this.classShown && !rt.classes(r).includes(this.classShown)) {
        return false;
      }
      return !this.changedOnly || before.get(rt.text(r, "id")) !== JSON.stringify(r);
    });
    const rule = parsed.rules.find((r) => rt.text(r, "id") === this.selected);
    return html`
      <div class="filters">
        <input
          aria-label=${t("rules.filter.search")}
          placeholder=${t("rules.filter.search")}
          .value=${this.search}
          @input=${(e: Event) => (this.search = (e.target as HTMLInputElement).value)}
        />
        <select aria-label=${t("rules.filter.effect")} @change=${(e: Event) => (this.effectShown = (e.target as HTMLSelectElement).value)}>
          <option value="">${t("rules.filter.effect_all")}</option>
          ${rt.effects.map((e) => html`<option value=${e} ?selected=${this.effectShown === e}>${effectLabel(e)}</option>`)}
        </select>
        <select aria-label=${t("rules.filter.class")} @change=${(e: Event) => (this.classShown = (e.target as HTMLSelectElement).value)}>
          <option value="">${t("rules.filter.class_all")}</option>
          ${this.offered.map(
            (c) => html`<option value=${c.class} ?selected=${this.classShown === c.class}>${classLabel(c.class)}</option>`,
          )}
        </select>
        <label class="check">
          <input type="checkbox" .checked=${this.changedOnly} @change=${(e: Event) => (this.changedOnly = (e.target as HTMLInputElement).checked)} />
          ${t("rules.filter.changed")}
        </label>
        <span class="note">${tn("rules.filter.count", parsed.rules.length, { shown: shown.length })}</span>
      </div>
      <div class="split">
        <div class="scroll table">
          <table>
            <thead>
              <tr>
                <th>${t("rules.column.on")}</th>
                <th>${t("rules.column.rule")}</th>
                <th>${t("rules.column.selects")}</th>
                <th>${t("rules.column.classes")}</th>
                <th>${t("rules.column.effect")}</th>
              </tr>
            </thead>
            <tbody>
              ${shown.map((r) => this.renderRuleRow(r, before, parsed))}
            </tbody>
          </table>
        </div>
        <div class="form">
          <airlock-rule-form
            .rule=${rule}
            .classes=${this.offered}
            .clients=${this.clients}
            @rule-edit=${() => this.rewrite(parsed)}
            @rule-remove=${() => {
              parsed.rules = parsed.rules.filter((r) => r !== rule);
              this.selected = "";
              this.rewrite(parsed);
            }}
          ></airlock-rule-form>
        </div>
      </div>
    `;
  }

  private renderRuleRow(r: rt.JsonObject, before: Map<string, string>, parsed: rt.RuleSet) {
    const id = rt.text(r, "id");
    const was = before.get(id);
    const mark = was === undefined ? t("rules.mark.added") : was !== JSON.stringify(r) ? t("rules.mark.changed") : "";
    const w = rt.whom(r);
    const whom =
      w.kind === "client"
        ? t(w.clients.length > 1 ? "rules.whom.clients" : "rules.whom.client", {
            client: w.clients.map((id) => applicationLabel(id, this.clients.find((c) => c.id === id)?.name)).join(", "),
          })
        : w.kind === "profile"
          ? t(w.profiles.length > 1 ? "rules.whom.profiles" : "rules.whom.profile", { profile: w.profiles.join(", ") })
          : t("rules.whom.every");
    const except = selects(r, "except");
    return html`<tr class=${id === this.selected ? "selected" : r["enabled"] === true ? "" : "off"} title=${id}>
      <td>
        <input
          type="checkbox"
          role="switch"
          aria-label=${`${t("rules.column.on")}: ${rt.text(r, "name") || id}`}
          .checked=${r["enabled"] === true}
          @change=${(e: Event) => {
            r["enabled"] = (e.target as HTMLInputElement).checked;
            this.rewrite(parsed);
          }}
        />
      </td>
      <td>
        <button class="link" @click=${() => (this.selected = id)}>${rt.text(r, "name") || id}</button>
        ${mark ? html`<span class="chip dense draft">${mark}</span>` : nothing}
        <div class="id">${whom}</div>
      </td>
      <td>${selects(r, "subject") || "—"}${except ? html`<div class="note">${t("rules.column.except", { except })}</div>` : nothing}</td>
      <td>${rt.classes(r).map(classLabel).join(", ")}</td>
      <td>${renderEffect(rt.text(r, "effect"))}</td>
    </tr>`;
  }

  private renderChecked(c: Checked) {
    if (!c.valid) {
      return alert("error", t("rules.invalid", { error: c.error ?? "" }));
    }
    const r = c.rules;
    const none = r.added.length + r.removed.length + r.changed.length === 0;
    return html`
      <h3>${t("rules.checked.heading")}</h3>
      ${this.checkedText !== this.draft
        ? alert("error", t("rules.checked.edited"))
        : nothing}
      ${c.stale
        ? alert("error", t("rules.checked.stale"))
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
                this.renderLine(html`${summary(a.before)}<br />→ ${summary(a.after)}`, a.loosens),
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
    const what = isolated(w.object || w.key || "");
    const to = w.state === "flagged" ? "loosens" : "";
    // An item the draft leaves undecided has no known difference: its
    // reason is shown in place of a move from one state to another.
    if (w.state === "undecided") {
      return html`<li>
        ${t("written.title", { kind: kindLabel(w.kind), what })}:
        ${t("rules.written.undecided", { reason: isolated(w.reason ?? "") })}
        ${w.place ? html`<br /><small>${t("written.at", { place: isolated(w.place) })}</small>` : nothing}
        <br /><small>${applicationLabel(w.client, w.client_name)}</small>
      </li>`;
    }
    return html`<li>
      ${t("written.title", { kind: kindLabel(w.kind), what })}: ${t(`rules.written.state.${w.from}`)} →
      <span class=${to}>${t(`rules.written.state.${w.state}`)}</span>
      ${w.rules.length > 0 ? html`<br /><small>${t("rules.written.rules", { rules: w.rules.join(", ") })}</small>` : nothing}
      ${w.place ? html`<br /><small>${t("written.at", { place: isolated(w.place) })}</small>` : nothing}
      ${w.reason ? html`<br /><small><bdi>${w.reason}</bdi></small>` : nothing}
      <br /><small>${applicationLabel(w.client, w.client_name)}</small>
    </li>`;
  }

  private renderLine(text: unknown, loosens: boolean) {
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
      <td>${applicationLabel(e.client.id)} <small>(${e.client.profile})</small></td>
      <td>${classLabel(e.class)}</td>
      <td>${effectLabel(e.from)}</td>
      <td class=${e.loosens ? "loosens" : ""}>${effectLabel(e.to)}</td>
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
            <strong>${presetText(p, "name")}</strong>: ${presetText(p, "description")}<br />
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

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html, nothing } from "lit";

import { getCallers, getTools, postWhatIf, type Client, type Tool, type WhatIf } from "../api.js";
import { askAgain } from "../again.js";
import { alert, controls } from "../controls.js";
import { t } from "../i18n/index.js";
import { applicationLabel, classLabel } from "../labels.js";
import { cellStyles, renderCell } from "./cell.js";

// A placeholder for each JSON Schema type, so that the arguments start as an
// object with every required property; the administrator fills in the rest.
const placeholders: Record<string, unknown> = {
  string: "",
  number: 0,
  integer: 0,
  boolean: false,
  array: [],
  object: {},
};

// skeleton is the arguments of a tool with its required properties, each
// with a placeholder of its type. A schema the page does not read gives {}.
export function skeleton(schema: unknown): string {
  const out: Record<string, unknown> = {};
  if (typeof schema === "object" && schema !== null) {
    const s = schema as { required?: unknown; properties?: Record<string, { type?: unknown }> };
    const required = Array.isArray(s.required) ? s.required.filter((r): r is string => typeof r === "string") : [];
    for (const name of required) {
      const type = s.properties?.[name]?.type;
      out[name] = typeof type === "string" && type in placeholders ? placeholders[type] : null;
    }
  }
  return JSON.stringify(out, null, 2);
}

// What the gate would do with one call of a client, up to the approval: the
// server runs the call's own steps and runs nothing. The browser only parses
// the arguments as JSON; whether they fit the tool is the server's to say.
export class AirlockWhatIf extends LitElement {
  static override properties = {
    active: { attribute: false },
    rulesHash: { attribute: false },
    clients: { state: true },
    tools: { state: true },
    client: { state: true },
    profile: { state: true },
    tool: { state: true },
    args: { state: true },
    answer: { state: true },
    error: { state: true },
    loading: { state: true },
  };

  // active says that the view is shown, rulesHash which rules are in force:
  // when either changes the view is read again.
  declare active: boolean;
  declare rulesHash: string | undefined;
  declare clients: Client[] | undefined;
  declare tools: Tool[] | undefined;
  declare client: string;
  // profile is the chosen grant's: a client may hold grants of both.
  declare profile: string;
  declare tool: string;
  declare args: string;
  declare answer: WhatIf | undefined;
  declare error: string;
  declare loading: boolean;

  // As in the in-force view: an answer whose number is no longer the latest
  // is dropped, so a slow answer cannot stand for a newer question.
  private request = 0;
  // asked is the question last sent, as text.
  private asked = "";

  constructor() {
    super();
    this.active = false;
    this.rulesHash = undefined;
    this.clients = undefined;
    this.tools = undefined;
    this.client = "";
    this.profile = "";
    this.tool = "";
    this.args = "{}";
    this.answer = undefined;
    this.error = "";
    this.loading = false;
  }

  static override styles = [
    controls,
    cellStyles,
    css`
      :host {
        display: block;
      }
      form {
        display: grid;
        gap: var(--ha-space-2);
        margin-bottom: var(--ha-space-3);
      }
      .row {
        display: flex;
        flex-wrap: wrap;
        gap: var(--ha-space-2) var(--ha-space-3);
        align-items: end;
      }
      label {
        display: grid;
        gap: var(--ha-space-1);
        color: var(--secondary-text-color);
        font-size: var(--ha-font-size-s);
      }
      textarea {
        min-height: 6em;
        resize: vertical;
      }
      form > button {
        justify-self: start;
      }
      p {
        margin: 0 0 var(--ha-space-3);
      }
      dl {
        display: grid;
        grid-template-columns: max-content 1fr;
        gap: var(--ha-space-1) var(--ha-space-3);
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
      .alert {
        margin-bottom: var(--ha-space-3);
      }
      .halted {
        color: var(--error-color);
        font-weight: var(--ha-font-weight-medium);
      }
    `,
  ];

  override connectedCallback(): void {
    super.connectedCallback();
    void this.load();
  }

  override updated(changed: Map<string, unknown>): void {
    if (askAgain(this, changed)) {
      void this.again();
    }
  }

  // again reads the applications and the tools once more. An answer shown or
  // on its way is asked for again if the form still holds its question;
  // beside another entry it goes, and the entry stays as it is.
  private async again(): Promise<void> {
    const ask = (this.answer !== undefined || this.loading) && this.asked === this.question();
    this.drop();
    await this.load();
    if (ask && this.asked === this.question()) {
      await this.ask();
    }
  }

  // question is what the form holds now.
  private question(): string {
    return JSON.stringify([this.client, this.profile, this.tool, this.args]);
  }

  private fail(err: unknown): void {
    this.error = err instanceof Error ? err.message : String(err);
    this.answer = undefined;
  }

  private async load(): Promise<void> {
    const id = ++this.request;
    try {
      const [clients, tools] = await Promise.all([getCallers(), getTools()]);
      if (id !== this.request) {
        return;
      }
      this.clients = clients.clients ?? [];
      this.tools = tools.tools ?? [];
      // What was chosen and typed stays while it can still be asked.
      if (!this.clients.some((c) => c.id === this.client && c.profile === this.profile)) {
        this.client = this.clients[0]?.id ?? "";
        this.profile = this.clients[0]?.profile ?? "";
      }
      const first = this.tools[0];
      if (first !== undefined && !this.tools.some((x) => x.name === this.tool)) {
        this.selectTool(first);
      }
      this.error = "";
    } catch (err) {
      if (id === this.request) {
        this.clients = undefined;
        this.fail(err);
      }
    }
  }

  // drop forgets the question in flight: its answer would be for another
  // client or tool than the form now shows, so it is neither shown nor left
  // to clear the loading line of a later question.
  private drop(): void {
    this.request++;
    this.answer = undefined;
    this.loading = false;
  }

  private selectTool(tool: Tool): void {
    this.tool = tool.name;
    this.args = skeleton(tool.input_schema);
    this.drop();
  }

  private onClient(e: Event): void {
    const chosen = this.clients?.[Number((e.target as HTMLSelectElement).value)];
    this.client = chosen?.id ?? "";
    this.profile = chosen?.profile ?? "";
    this.drop();
  }

  private onTool(e: Event): void {
    const name = (e.target as HTMLSelectElement).value;
    const tool = this.tools?.find((x) => x.name === name);
    if (tool !== undefined) {
      this.selectTool(tool);
    }
  }

  private onArgs(e: Event): void {
    this.args = (e.target as HTMLTextAreaElement).value;
  }

  private async onSubmit(e: Event): Promise<void> {
    e.preventDefault();
    await this.ask();
  }

  private async ask(): Promise<void> {
    const id = ++this.request;
    // The previous answer goes before the request leaves: it was for other
    // arguments, or for the rules as they were.
    this.answer = undefined;
    // Parsed only to say so here if it is no JSON; the text itself is sent.
    try {
      JSON.parse(this.args);
    } catch {
      this.error = t("what_if.not_json");
      return;
    }
    this.loading = true;
    this.asked = this.question();
    try {
      const answer = await postWhatIf(this.client, this.profile, this.tool, this.args);
      if (id !== this.request) {
        return;
      }
      this.answer = answer;
      this.error = "";
    } catch (err) {
      if (id === this.request) {
        this.fail(err);
      }
    } finally {
      if (id === this.request) {
        this.loading = false;
      }
    }
  }

  override render() {
    if (this.clients === undefined || this.tools === undefined) {
      return this.error ? alert("error", this.error) : nothing;
    }
    if (this.clients.length === 0) {
      return html`<p>${t("what_if.no_client")}</p>`;
    }
    return html`
      <p>${t("what_if.intro")}</p>
      <form @submit=${this.onSubmit}>
        <div class="row">
          <label
            >${t("common.label.application")}
            <select @change=${this.onClient}>
              ${this.clients.map(
                (c, i) =>
                  html`<option value=${i} ?selected=${c.id === this.client && c.profile === this.profile}>
                    ${applicationLabel(c.id, c.name)}, ${c.profile}
                  </option>`,
              )}
            </select>
          </label>
          <label
            >${t("common.label.tool")}
            <select @change=${this.onTool}>
              ${this.tools.map(
                (tool) =>
                  html`<option value=${tool.name} ?selected=${tool.name === this.tool}>${tool.name} (${tool.tier})</option>`,
              )}
            </select>
          </label>
        </div>
        <label
          >${t("what_if.label.arguments")}
          <textarea .value=${this.args} @input=${this.onArgs} spellcheck="false"></textarea>
        </label>
        <button class="accent" type="submit">${t("what_if.button.foresee")}</button>
      </form>
      ${this.error ? alert("error", this.error) : nothing}
      ${this.loading ? html`<p>${t("what_if.asking")}</p>` : nothing} ${this.answer ? this.renderAnswer(this.answer) : nothing}
    `;
  }

  private renderAnswer(a: WhatIf) {
    let outcome: string;
    if (a.refusal) {
      outcome = t("what_if.outcome.refused");
    } else if (a.filtered) {
      outcome = t("what_if.outcome.filtered");
    } else if (a.in_session) {
      outcome = t("what_if.outcome.in_session");
    } else if (a.needs_approval) {
      outcome = t("what_if.outcome.approval");
    } else {
      outcome = t("what_if.outcome.runs");
    }
    return html`<dl>
      ${a.halted
        ? html`<dt>${t("what_if.label.kill_switch")}</dt>
            <dd class="halted">${t("what_if.halted")}</dd>`
        : nothing}
      <dt>${t("what_if.label.decision")}</dt>
      <dd>${renderCell(a)}</dd>
      <dt>${t("what_if.label.outcome")}</dt>
      <dd>${outcome}</dd>
      ${a.refusal
        ? html`<dt>${t("what_if.label.record")}</dt>
            <dd><code>${a.refusal}</code></dd>`
        : nothing}
      ${a.object
        ? html`<dt>${t("what_if.label.changes")}</dt>
            <dd><code>${a.object}</code></dd>`
        : nothing}
      <dt>${t("common.label.tool")}</dt>
      <dd>${a.tool.name} (${a.tool.tier || "—"}, ${a.tool.class ? classLabel(a.tool.class) : "—"})</dd>
      <dt>${t("common.label.profile")}</dt>
      <dd>${a.client.profile}</dd>
      <dt>${t("common.label.rules")}</dt>
      <dd><code>${a.rules_hash}</code></dd>
    </dl>`;
  }
}

customElements.define("airlock-what-if", AirlockWhatIf);

declare global {
  interface HTMLElementTagNameMap {
    "airlock-what-if": AirlockWhatIf;
  }
}

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html, nothing } from "lit";

import { getCallers, getTools, postWhatIf, type Client, type Tool, type WhatIf } from "../api.js";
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
    clients: { state: true },
    tools: { state: true },
    client: { state: true },
    tool: { state: true },
    args: { state: true },
    answer: { state: true },
    error: { state: true },
    loading: { state: true },
  };

  declare clients: Client[] | undefined;
  declare tools: Tool[] | undefined;
  declare client: string;
  declare tool: string;
  declare args: string;
  declare answer: WhatIf | undefined;
  declare error: string;
  declare loading: boolean;

  // As in the in-force view: an answer whose number is no longer the latest
  // is dropped, so a slow answer cannot stand for a newer question.
  private request = 0;

  constructor() {
    super();
    this.clients = undefined;
    this.tools = undefined;
    this.client = "";
    this.tool = "";
    this.args = "{}";
    this.answer = undefined;
    this.error = "";
    this.loading = false;
  }

  static override styles = [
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
      select,
      textarea,
      button {
        font: inherit;
        color: var(--primary-text-color);
        background: var(--card-background-color);
        border: 1px solid var(--divider-color);
        border-radius: 4px;
        padding: var(--ha-space-1) var(--ha-space-2);
      }
      textarea {
        font-family: monospace;
        font-size: var(--ha-font-size-s);
        min-height: 6em;
        resize: vertical;
      }
      button.apply {
        justify-self: start;
        background: var(--primary-color);
        border-color: var(--primary-color);
        color: #ffffff;
        cursor: pointer;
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
        border-left: 4px solid var(--error-color);
        padding: var(--ha-space-2) var(--ha-space-3);
        background: var(--secondary-background-color);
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
      this.client = this.clients[0]?.id ?? "";
      const first = this.tools[0];
      if (first !== undefined) {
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

  private selectTool(t: Tool): void {
    this.tool = t.name;
    this.args = skeleton(t.input_schema);
    this.answer = undefined;
  }

  private onClient(e: Event): void {
    this.client = (e.target as HTMLSelectElement).value;
    this.answer = undefined;
  }

  private onTool(e: Event): void {
    const name = (e.target as HTMLSelectElement).value;
    const t = this.tools?.find((x) => x.name === name);
    if (t !== undefined) {
      this.selectTool(t);
    }
  }

  private onArgs(e: Event): void {
    this.args = (e.target as HTMLTextAreaElement).value;
  }

  private async onSubmit(e: Event): Promise<void> {
    e.preventDefault();
    const id = ++this.request;
    // The previous answer goes before the request leaves: it was for other
    // arguments, or for the rules as they were.
    this.answer = undefined;
    let args: unknown;
    try {
      args = JSON.parse(this.args);
    } catch {
      this.error = "The arguments are not JSON.";
      return;
    }
    this.loading = true;
    try {
      const answer = await postWhatIf(this.client, this.tool, args);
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
      return this.error ? html`<div class="alert" role="alert">${this.error}</div>` : nothing;
    }
    if (this.clients.length === 0) {
      return html`<p>No MCP client is approved yet, so no call can be foreseen.</p>`;
    }
    return html`
      <p>
        What ha-airlock would do with one call, by the rules in force and Home Assistant as it is now.
        Nothing runs, nothing is asked for and nothing is recorded.
      </p>
      <form @submit=${this.onSubmit}>
        <div class="row">
          <label
            >Client
            <select @change=${this.onClient}>
              ${this.clients.map(
                (c) =>
                  html`<option value=${c.id} ?selected=${c.id === this.client}>
                    ${c.name || c.id} (${c.profile})
                  </option>`,
              )}
            </select>
          </label>
          <label
            >Tool
            <select @change=${this.onTool}>
              ${this.tools.map(
                (t) =>
                  html`<option value=${t.name} ?selected=${t.name === this.tool}>${t.name} (${t.tier})</option>`,
              )}
            </select>
          </label>
        </div>
        <label
          >Arguments (JSON)
          <textarea .value=${this.args} @input=${this.onArgs} spellcheck="false"></textarea>
        </label>
        <button class="apply" type="submit">Foresee</button>
      </form>
      ${this.error ? html`<div class="alert" role="alert">${this.error}</div>` : nothing}
      ${this.loading ? html`<p>Asking…</p>` : nothing} ${this.answer ? this.renderAnswer(this.answer) : nothing}
    `;
  }

  private renderAnswer(a: WhatIf) {
    let outcome: string;
    if (a.refusal) {
      outcome = "Refused before it runs.";
    } else if (a.filtered) {
      outcome = "Runs; the filter then decides each item, so the rules above say only that the list runs.";
    } else if (a.needs_approval) {
      outcome = "Waits for the owner's approval in this page.";
    } else {
      outcome = "Runs.";
    }
    return html`<dl>
      ${a.halted
        ? html`<dt>Kill switch</dt>
            <dd class="halted">Engaged: the call is refused for that alone. Below is what it meets once released.</dd>`
        : nothing}
      <dt>Decision</dt>
      <dd>${renderCell(a)}</dd>
      <dt>Outcome</dt>
      <dd>${outcome}</dd>
      ${a.refusal
        ? html`<dt>Record</dt>
            <dd><code>${a.refusal}</code></dd>`
        : nothing}
      ${a.object
        ? html`<dt>Changes</dt>
            <dd><code>${a.object}</code></dd>`
        : nothing}
      <dt>Tool</dt>
      <dd>${a.tool.name} (${a.tool.tier || "—"}, ${a.tool.class || "—"})</dd>
      <dt>Profile</dt>
      <dd>${a.client.profile}</dd>
      <dt>Rules</dt>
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

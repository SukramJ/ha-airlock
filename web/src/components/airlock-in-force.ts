// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html, nothing } from "lit";

import {
  classNames,
  getClients,
  getExplain,
  getInForce,
  type Cell,
  type Client,
  type Explain,
  type InForce,
  type Row,
} from "../api.js";

// The rules in force for one approved client: per entity and class of call,
// the effect the server decided. The browser decides nothing; it shows what
// the server answered, and on an error it shows the error and no rows, so a
// stale table never reads as the current one.
export class AirlockInForce extends LitElement {
  static override properties = {
    clients: { state: true },
    client: { state: true },
    area: { state: true },
    domain: { state: true },
    inForce: { state: true },
    explain: { state: true },
    error: { state: true },
    loading: { state: true },
  };

  declare clients: Client[] | undefined;
  declare client: string;
  declare area: string;
  declare domain: string;
  declare inForce: InForce | undefined;
  declare explain: Explain | undefined;
  declare error: string;
  declare loading: boolean;

  // Each request takes the next number; an answer whose number is no longer
  // the latest is dropped, so a slow answer cannot overwrite a newer one.
  private request = 0;

  constructor() {
    super();
    this.clients = undefined;
    this.client = "";
    this.area = "";
    this.domain = "";
    this.inForce = undefined;
    this.explain = undefined;
    this.error = "";
    this.loading = false;
  }

  static override styles = css`
    :host {
      display: block;
    }
    form {
      display: flex;
      flex-wrap: wrap;
      gap: var(--ha-space-2) var(--ha-space-3);
      align-items: end;
      margin-bottom: var(--ha-space-3);
    }
    label {
      display: grid;
      gap: var(--ha-space-1);
      color: var(--secondary-text-color);
      font-size: var(--ha-font-size-s);
    }
    select,
    input,
    button {
      font: inherit;
      color: var(--primary-text-color);
      background: var(--card-background-color);
      border: 1px solid var(--divider-color);
      border-radius: 4px;
      padding: var(--ha-space-1) var(--ha-space-2);
    }
    button.apply {
      background: var(--primary-color);
      border-color: var(--primary-color);
      color: #ffffff;
      cursor: pointer;
    }
    p {
      margin: 0 0 var(--ha-space-3);
    }
    .meta {
      display: grid;
      grid-template-columns: max-content 1fr;
      gap: var(--ha-space-1) var(--ha-space-3);
      margin: 0 0 var(--ha-space-3);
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
    .scroll {
      overflow-x: auto;
    }
    table {
      border-collapse: collapse;
      min-width: 100%;
      font-size: var(--ha-font-size-s);
    }
    th,
    td {
      text-align: left;
      vertical-align: top;
      padding: var(--ha-space-1) var(--ha-space-2);
      border-bottom: 1px solid var(--divider-color);
      white-space: nowrap;
    }
    th {
      color: var(--secondary-text-color);
      font-weight: var(--ha-font-weight-medium);
    }
    tbody tr {
      cursor: pointer;
    }
    tbody tr:hover,
    tbody tr.selected {
      background: var(--secondary-background-color);
    }
    button.entity {
      border: none;
      background: none;
      padding: 0;
      cursor: pointer;
      text-align: left;
      font-family: monospace;
      font-size: var(--ha-font-size-s);
    }
    .chip {
      display: inline-block;
      padding: 0 var(--ha-space-2);
      border-radius: 10px;
      color: #ffffff;
      font-weight: var(--ha-font-weight-medium);
    }
    .chip.allow {
      background: var(--success-color);
    }
    .chip.ask {
      background: var(--warning-color);
      color: #141414;
    }
    .chip.deny {
      background: var(--error-color);
    }
    .marker {
      display: inline-block;
      margin-left: var(--ha-space-1);
      padding: 0 var(--ha-space-1);
      border: 1px solid var(--divider-color);
      border-radius: 4px;
      color: var(--secondary-text-color);
    }
    .rules {
      display: block;
      color: var(--secondary-text-color);
    }
    .absent {
      color: var(--secondary-text-color);
    }
    .alert {
      border-left: 4px solid var(--error-color);
      padding: var(--ha-space-2) var(--ha-space-3);
      background: var(--secondary-background-color);
      margin-bottom: var(--ha-space-3);
    }
    .explain {
      margin-top: var(--ha-space-4);
      padding-top: var(--ha-space-3);
      border-top: 1px solid var(--divider-color);
    }
    h3 {
      margin: 0 0 var(--ha-space-2);
      font-size: var(--ha-font-size-l);
      font-weight: var(--ha-font-weight-medium);
      overflow-wrap: anywhere;
    }
    h4 {
      margin: var(--ha-space-3) 0 var(--ha-space-1);
      font-size: var(--ha-font-size-m);
      font-weight: var(--ha-font-weight-medium);
    }
    ul {
      margin: 0;
      padding-left: var(--ha-space-4);
    }
  `;

  override connectedCallback(): void {
    super.connectedCallback();
    void this.loadClients();
  }

  private fail(err: unknown): void {
    this.error = err instanceof Error ? err.message : String(err);
    this.inForce = undefined;
    this.explain = undefined;
  }

  private async loadClients(): Promise<void> {
    const id = ++this.request;
    try {
      const list = await getClients();
      if (id !== this.request) {
        return;
      }
      this.clients = list.clients ?? [];
      this.error = "";
      const first = this.clients[0];
      if (first !== undefined) {
        this.client = first.id;
        await this.loadInForce();
      }
    } catch (err) {
      if (id === this.request) {
        this.clients = undefined;
        this.fail(err);
      }
    }
  }

  private async loadInForce(): Promise<void> {
    const id = ++this.request;
    // The previous answer goes before the request leaves: rows of another
    // client or filter must not stand while this one is open.
    this.inForce = undefined;
    this.explain = undefined;
    if (this.client === "") {
      return;
    }
    this.loading = true;
    try {
      const answer = await getInForce(this.client, this.area.trim(), this.domain.trim());
      if (id !== this.request) {
        return;
      }
      this.inForce = answer;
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

  private async loadExplain(entity: string): Promise<void> {
    const id = ++this.request;
    const client = this.client;
    this.explain = undefined;
    try {
      const answer = await getExplain(entity, client);
      if (id !== this.request) {
        return;
      }
      this.explain = answer;
      this.error = "";
    } catch (err) {
      if (id === this.request) {
        this.fail(err);
      }
    }
  }

  private onClient(e: Event): void {
    this.client = (e.target as HTMLSelectElement).value;
    void this.loadInForce();
  }

  private onSubmit(e: Event): void {
    e.preventDefault();
    const data = new FormData(e.target as HTMLFormElement);
    this.area = String(data.get("area") ?? "");
    this.domain = String(data.get("domain") ?? "");
    void this.loadInForce();
  }

  override render() {
    if (this.clients === undefined) {
      return this.error ? html`<div class="alert" role="alert">${this.error}</div>` : nothing;
    }
    if (this.clients.length === 0) {
      return html`<p>No MCP client is approved yet, so no rules apply to one.</p>`;
    }
    return html`
      <form @submit=${this.onSubmit}>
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
          >Area
          <input name="area" .value=${this.area} placeholder="area id" autocomplete="off" />
        </label>
        <label
          >Domain
          <input name="domain" .value=${this.domain} placeholder="domain" autocomplete="off" />
        </label>
        <button class="apply" type="submit">Show</button>
      </form>
      ${this.error ? html`<div class="alert" role="alert">${this.error}</div>` : nothing}
      ${this.loading ? html`<p>Loading…</p>` : nothing}
      ${this.inForce ? this.renderInForce(this.inForce) : nothing}
      ${this.explain ? this.renderExplain(this.explain) : nothing}
    `;
  }

  private renderInForce(f: InForce) {
    const rows = f.rows ?? [];
    const selected = this.explain?.row.entity_id;
    return html`
      <dl class="meta">
        <dt>Rules</dt>
        <dd><code>${f.rules_hash}</code></dd>
        <dt>Profile</dt>
        <dd>${f.client.profile}</dd>
        <dt>List tools</dt>
        <dd>${this.renderCell(f.list_runs)}</dd>
      </dl>
      ${rows.length === 0
        ? html`<p>No entity matches.</p>`
        : html`<div class="scroll">
            <table>
              <thead>
                <tr>
                  <th>Entity</th>
                  <th>Area</th>
                  ${classNames.map((c) => html`<th>${c}</th>`)}
                </tr>
              </thead>
              <tbody>
                ${rows.map((r) => this.renderRow(r, r.entity_id === selected))}
              </tbody>
            </table>
          </div>`}
    `;
  }

  private renderRow(r: Row, selected: boolean) {
    const open = () => void this.loadExplain(r.entity_id);
    return html`<tr class=${selected ? "selected" : ""} @click=${open}>
      <td><button class="entity" type="button">${r.entity_id}</button></td>
      <td>${r.area || html`<span class="absent">—</span>`}</td>
      ${classNames.map((c) => {
        const cell = r.classes[c];
        return html`<td>
          ${cell ? this.renderCell(cell) : html`<span class="absent">—</span>`}
        </td>`;
      })}
    </tr>`;
  }

  // An effect the server did not name is shown as it came, with no colour:
  // the page does not guess what it means.
  private renderCell(cell: Cell) {
    const known = cell.effect === "allow" || cell.effect === "ask" || cell.effect === "deny";
    const rules = cell.rules ?? [];
    return html`<span class="chip ${known ? cell.effect : ""}">${cell.effect}</span>${cell.no_match
        ? html`<span class="marker">no rule</span>`
        : nothing}${cell.raised ? html`<span class="marker">raised</span>` : nothing}
      ${cell.stop
        ? html`<span class="rules">stop: ${cell.stop}</span>`
        : rules.length > 0
          ? html`<span class="rules">${rules.join(", ")}</span>`
          : nothing}`;
  }

  private renderExplain(x: Explain) {
    const t = x.target;
    const list = (v: string[] | null | undefined) => ((v ?? []).length > 0 ? (v ?? []).join(", ") : "—");
    return html`<section class="explain">
      <h3>${t.entity_id}</h3>
      <dl class="meta">
        <dt>In registry</dt>
        <dd>${t.in_registry ? "yes" : "no"}</dd>
        <dt>Devices</dt>
        <dd>${list(t.devices)}</dd>
        <dt>Area</dt>
        <dd>${t.area || "—"}</dd>
        <dt>Floor</dt>
        <dd>${t.floor || "—"}</dd>
        <dt>Labels</dt>
        <dd>${list(t.labels)}</dd>
        <dt>Device class</dt>
        <dd>${t.device_class || "—"}</dd>
        <dt>Integration</dt>
        <dd>${t.integration || "—"}</dd>
        <dt>Entity category</dt>
        <dd>${t.entity_category || "—"}</dd>
      </dl>
      ${classNames.map((c) => {
        const cell = x.row.classes[c];
        if (cell === undefined) {
          return nothing;
        }
        const matches = x.matches[c] ?? [];
        return html`<h4>${c}: ${this.renderCell(cell)}</h4>
          ${matches.length === 0
            ? html`<p class="absent">No rule matches.</p>`
            : html`<ul>
                ${matches.map(
                  (m) => html`<li><code>${m.rule}</code>: ${m.effect}</li>`,
                )}
              </ul>`}`;
      })}
    </section>`;
  }
}

customElements.define("airlock-in-force", AirlockInForce);

declare global {
  interface HTMLElementTagNameMap {
    "airlock-in-force": AirlockInForce;
  }
}

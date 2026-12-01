// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html, nothing } from "lit";

import {
  classNames,
  getCallers,
  getExplain,
  getInForce,
  type Area,
  type Client,
  type Explain,
  type InForce,
  type Row,
} from "../api.js";
import { t } from "../i18n/index.js";
import { cellStyles, pagerStyles, renderCell, renderPager } from "./cell.js";

// The rules in force for one approved client: per entity and class of call,
// the effect the server decided. The browser decides nothing; it shows what
// the server answered, and on an error it shows the error and no rows, so a
// stale table never reads as the current one.
// areaLabel names an area as the owner knows it and by the id every rule
// selects on: a name may equal another area's id, so the id is always shown.
function areaLabel(id: string, name?: string): string {
  return name && name !== id ? `${name} (${id})` : id;
}

export class AirlockInForce extends LitElement {
  static override properties = {
    clients: { state: true },
    client: { state: true },
    area: { state: true },
    domain: { state: true },
    q: { state: true },
    cursor: { state: true },
    areas: { state: true },
    inForce: { state: true },
    explain: { state: true },
    error: { state: true },
    loading: { state: true },
  };

  declare clients: Client[] | undefined;
  declare client: string;
  declare area: string;
  declare domain: string;
  // q is a part of an entity id the rows must contain.
  declare q: string;
  // cursor is the cursor of the shown page, "" for the first.
  declare cursor: string;
  // areas are the areas the last answer named; they stay while the next
  // request is open, so the select keeps its choice.
  declare areas: Area[];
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
    this.q = "";
    this.cursor = "";
    this.areas = [];
    this.inForce = undefined;
    this.explain = undefined;
    this.error = "";
    this.loading = false;
  }

  static override styles = [
    cellStyles,
    pagerStyles,
    css`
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
  `,
  ];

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
      const list = await getCallers();
      if (id !== this.request) {
        return;
      }
      this.clients = list.clients ?? [];
      this.error = "";
      const first = this.clients[0];
      if (first !== undefined) {
        this.client = first.id;
        await this.loadInForce("");
      }
    } catch (err) {
      if (id === this.request) {
        this.clients = undefined;
        this.fail(err);
      }
    }
  }

  // loadInForce reads the page after the cursor; "" reads the first.
  private async loadInForce(after: string): Promise<void> {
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
      const filter = { area: this.area, domain: this.domain.trim(), q: this.q.trim() };
      const answer = await getInForce(this.client, filter, after);
      if (id !== this.request) {
        return;
      }
      this.inForce = answer;
      this.cursor = after;
      this.areas = answer.areas ?? [];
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
    void this.loadInForce("");
  }

  private onSubmit(e: Event): void {
    e.preventDefault();
    const data = new FormData(e.target as HTMLFormElement);
    this.area = String(data.get("area") ?? "");
    this.domain = String(data.get("domain") ?? "");
    this.q = String(data.get("q") ?? "");
    void this.loadInForce("");
  }

  override render() {
    if (this.clients === undefined) {
      return this.error ? html`<div class="alert" role="alert">${this.error}</div>` : nothing;
    }
    if (this.clients.length === 0) {
      return html`<p>${t("in_force.no_client")}</p>`;
    }
    return html`
      <form @submit=${this.onSubmit}>
        <label
          >${t("common.label.client")}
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
          >${t("common.label.area")}
          <select name="area">
            <option value="" ?selected=${this.area === ""}>${t("in_force.area.all")}</option>
            ${this.areaOptions().map(
              (a) => html`<option value=${a.id} ?selected=${a.id === this.area}>${a.name || a.id}</option>`,
            )}
          </select>
        </label>
        <label
          >${t("in_force.label.domain")}
          <input name="domain" .value=${this.domain} placeholder=${t("in_force.placeholder.domain")} autocomplete="off" />
        </label>
        <label
          >${t("in_force.label.search")}
          <input name="q" .value=${this.q} placeholder=${t("in_force.placeholder.search")} autocomplete="off" />
        </label>
        <button class="apply" type="submit">${t("in_force.button.show")}</button>
      </form>
      ${this.error ? html`<div class="alert" role="alert">${this.error}</div>` : nothing}
      ${this.loading ? html`<p>${t("in_force.loading")}</p>` : nothing}
      ${this.inForce ? this.renderInForce(this.inForce) : nothing}
      ${this.explain ? this.renderExplain(this.explain) : nothing}
    `;
  }

  private renderInForce(f: InForce) {
    const rows = f.items ?? [];
    const selected = this.explain?.row.entity_id;
    return html`
      <dl class="meta">
        <dt>${t("common.label.rules")}</dt>
        <dd><code>${f.rules_hash}</code></dd>
        <dt>${t("common.label.profile")}</dt>
        <dd>${f.client.profile}</dd>
        <dt>${t("in_force.label.list_tools")}</dt>
        <dd>${renderCell(f.list_runs)}</dd>
      </dl>
      ${rows.length === 0
        ? html`<p>${t("in_force.no_entity")}</p>`
        : html`<p>${t("in_force.total", { total: f.total })}</p>
            ${this.renderPager(f)}
            <div class="scroll">
            <table>
              <thead>
                <tr>
                  <th>${t("common.label.entity")}</th>
                  <th>${t("common.label.area")}</th>
                  ${classNames.map((c) => html`<th>${c}</th>`)}
                </tr>
              </thead>
              <tbody>
                ${rows.map((r) => this.renderRow(r, r.entity_id === selected))}
              </tbody>
            </table>
          </div>
            ${this.renderPager(f)}`}
    `;
  }

  // areaOptions are the areas the server named, and the chosen one even if
  // the last answer did not name it, so the select never shows a filter
  // other than the one in force.
  private areaOptions(): Area[] {
    if (this.area === "" || this.areas.some((a) => a.id === this.area)) {
      return this.areas;
    }
    return [...this.areas, { id: this.area, name: "" }];
  }

  private renderPager(f: InForce) {
    return renderPager({
      first: t("in_force.button.first"),
      next: t("in_force.button.next"),
      atFirst: this.cursor === "",
      more: (f.next ?? "") !== "",
      loading: this.loading,
      toFirst: () => void this.loadInForce(""),
      toNext: () => void this.loadInForce(f.next ?? ""),
    });
  }

  private renderRow(r: Row, selected: boolean) {
    const open = () => void this.loadExplain(r.entity_id);
    return html`<tr class=${selected ? "selected" : ""} @click=${open}>
      <td><button class="entity" type="button">${r.entity_id}</button></td>
      <td>${r.area ? areaLabel(r.area, r.area_name) : html`<span class="absent">—</span>`}</td>
      ${classNames.map((c) => {
        const cell = r.classes[c];
        return html`<td>
          ${cell ? renderCell(cell) : html`<span class="absent">—</span>`}
        </td>`;
      })}
    </tr>`;
  }

  private renderExplain(x: Explain) {
    const target = x.target;
    const list = (v: string[] | null | undefined) => ((v ?? []).length > 0 ? (v ?? []).join(", ") : "—");
    return html`<section class="explain">
      <h3>${target.entity_id}</h3>
      <dl class="meta">
        <dt>${t("in_force.label.in_registry")}</dt>
        <dd>${target.in_registry ? t("in_force.yes") : t("in_force.no")}</dd>
        <dt>${t("in_force.label.devices")}</dt>
        <dd>${list(target.devices)}</dd>
        <dt>${t("common.label.area")}</dt>
        <dd>${target.area ? areaLabel(target.area, target.area_name) : "—"}</dd>
        <dt>${t("in_force.label.floor")}</dt>
        <dd>${target.floor || "—"}</dd>
        <dt>${t("in_force.label.labels")}</dt>
        <dd>${list(target.labels)}</dd>
        <dt>${t("in_force.label.device_class")}</dt>
        <dd>${target.device_class || "—"}</dd>
        <dt>${t("in_force.label.integration")}</dt>
        <dd>${target.integration || "—"}</dd>
        <dt>${t("in_force.label.entity_category")}</dt>
        <dd>${target.entity_category || "—"}</dd>
      </dl>
      ${classNames.map((c) => {
        const cell = x.row.classes[c];
        if (cell === undefined) {
          return nothing;
        }
        const matches = x.matches[c] ?? [];
        return html`<h4>${c}: ${renderCell(cell)}</h4>
          ${matches.length === 0
            ? html`<p class="absent">${t("in_force.no_rule")}</p>`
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

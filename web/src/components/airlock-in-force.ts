// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html, nothing } from "lit";

import {
  classNames,
  getCallers,
  getExplain,
  getInForce,
  type ClassName,
  type Client,
  type Explain,
  type FacetValue,
  type InForce,
  type ListAnswer,
  type Row,
} from "../api.js";
import { askAgain } from "../again.js";
import { alert, controls } from "../controls.js";
import { t } from "../i18n/index.js";
import { applicationLabel, classLabel, effectLabel } from "../labels.js";
import { listStyles, type Facet } from "./airlock-list.js";
import { cellStyles, renderCell, renderEffect } from "./cell.js";

// areaLabel names an area as the owner knows it and by the id every rule
// selects on: a name may equal another area's id, so the id is always shown.
function areaLabel(id: string, name?: string): string {
  return name && name !== id ? `${name} (${id})` : id;
}

// The ways the list can be grouped, as the server orders it.
const groups = ["area", "domain", ""] as const;
type Group = (typeof groups)[number];

// What applies to one approved client: per entity, the effect the server
// decided for the chosen class of call, on the one list with its facets
// beside it (effect, area, floor, domain, label), every count over all
// entities. A row opens to why: every class and the rules that match,
// read from the server. The browser decides nothing; it shows what the
// server answered, and on an error it shows the error and no rows, so a
// stale table never reads as the current one.
export class AirlockInForce extends LitElement {
  static override properties = {
    active: { attribute: false },
    rulesHash: { attribute: false },
    clients: { state: true },
    client: { state: true },
    profile: { state: true },
    klass: { state: true },
    group: { state: true },
    answer: { state: true },
    explains: { state: true },
    error: { state: true },
  };

  // active says that the view is shown, rulesHash which rules are in force:
  // when either changes the view is read again.
  declare active: boolean;
  declare rulesHash: string | undefined;
  declare clients: Client[] | undefined;
  declare client: string;
  // profile is the chosen grant's: a client may hold grants of both.
  declare profile: string;
  // klass is the class of call the effect facet decides.
  declare klass: ClassName;
  declare group: Group;
  // answer is the last page the list accepted: its meta and its areas.
  declare answer: InForce | undefined;
  // explains holds, per entity whose row is open, why it is decided so,
  // or why that could not be read.
  declare explains: Map<string, Explain | string>;
  declare error: string;

  // reads numbers the readings of the open rows: an answer of an earlier one
  // may be of other rules.
  private reads = 0;

  private readonly fetchList = (query: URLSearchParams): Promise<ListAnswer<unknown>> => getInForce(query);

  constructor() {
    super();
    this.active = false;
    this.rulesHash = undefined;
    this.clients = undefined;
    this.client = "";
    this.profile = "";
    this.klass = "control";
    this.group = "";
    this.answer = undefined;
    this.explains = new Map();
    this.error = "";
  }

  static override styles = [
    controls,
    cellStyles,
    listStyles,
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
    label.control {
      display: grid;
      gap: var(--ha-space-1);
      color: var(--secondary-text-color);
      font-size: var(--ha-font-size-s);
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
    .entity-row {
      display: grid;
      grid-template-columns: minmax(0, 2fr) minmax(0, 1fr) minmax(8rem, auto);
      gap: var(--ha-space-1) var(--ha-space-3);
      align-items: baseline;
      font-size: var(--ha-font-size-s);
      padding: 0 var(--ha-space-1);
    }
    .entity-row > span {
      overflow-wrap: anywhere;
    }
    .entity-row code {
      display: block;
      color: var(--secondary-text-color);
    }
    .absent {
      color: var(--secondary-text-color);
    }
    .alert {
      margin-bottom: var(--ha-space-3);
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

  override updated(changed: Map<string, unknown>): void {
    if (askAgain(this, changed)) {
      void this.again();
    }
  }

  // again reads everything shown once more: the applications, the list and
  // why the entities of the open rows are decided as they are.
  private async again(): Promise<void> {
    await this.loadClients();
    this.reads++;
    const open = [...this.explains.keys()];
    this.explains = new Map();
    this.renderRoot.querySelector("airlock-list")?.reload();
    await Promise.all(open.map((entity) => this.loadExplain(entity)));
  }

  // loadClients keeps the application chosen while it still has its access.
  private async loadClients(): Promise<void> {
    try {
      const list = await getCallers();
      this.clients = list.clients ?? [];
      this.error = "";
      if (!this.clients.some((c) => c.id === this.client && c.profile === this.profile)) {
        const first = this.clients[0];
        this.client = first?.id ?? "";
        this.profile = first?.profile ?? "";
        this.explains = new Map();
        this.answer = undefined;
      }
    } catch (err) {
      this.clients = undefined;
      this.error = err instanceof Error ? err.message : String(err);
    }
  }

  // extra are the choices outside the list's facets; a new value reads the
  // list's first page again.
  private extra(): URLSearchParams {
    const query = new URLSearchParams({ client: this.client, profile: this.profile, class: this.klass });
    if (this.group !== "") {
      query.set("group", this.group);
    }
    return query;
  }

  private onAnswer(e: CustomEvent<InForce>): void {
    this.answer = e.detail;
  }

  private onChoice(e: Event, what: "client" | "class" | "group"): void {
    const value = (e.target as HTMLSelectElement).value;
    if (what === "client") {
      const chosen = this.clients?.[Number(value)];
      this.client = chosen?.id ?? "";
      this.profile = chosen?.profile ?? "";
    } else if (what === "class") {
      this.klass = value as ClassName;
    } else {
      this.group = value as Group;
    }
    // A why read for another client or class must not stand.
    this.explains = new Map();
    this.answer = undefined;
  }

  private async loadExplain(entity: string): Promise<void> {
    const client = this.client;
    const profile = this.profile;
    const reads = this.reads;
    const current = (): boolean => client === this.client && profile === this.profile && reads === this.reads;
    try {
      const answer = await getExplain(entity, client, profile);
      if (current()) {
        this.explains = new Map(this.explains).set(entity, answer);
      }
    } catch (err) {
      if (current()) {
        this.explains = new Map(this.explains).set(entity, err instanceof Error ? err.message : String(err));
      }
    }
  }

  override render() {
    if (this.clients === undefined) {
      return this.error ? alert("error", this.error) : nothing;
    }
    if (this.clients.length === 0) {
      return html`<p>${t("in_force.no_client")}</p>`;
    }
    const facets: Facet[] = [
      { name: "effect", label: t("in_force.facet.effect") },
      { name: "area", label: t("common.label.area") },
      { name: "floor", label: t("in_force.label.floor") },
      { name: "domain", label: t("in_force.label.domain") },
      { name: "label", label: t("in_force.label.labels") },
    ];
    return html`
      <form @submit=${(e: Event) => e.preventDefault()}>
        <label class="control"
          >${t("common.label.application")}
          <select @change=${(e: Event) => this.onChoice(e, "client")}>
            ${this.clients.map(
              (c, i) =>
                html`<option value=${i} ?selected=${c.id === this.client && c.profile === this.profile}>
                  ${applicationLabel(c.id, c.name)}, ${c.profile}
                </option>`,
            )}
          </select>
        </label>
        <label class="control"
          >${t("in_force.label.class")}
          <select @change=${(e: Event) => this.onChoice(e, "class")}>
            ${classNames.map((c) => html`<option value=${c} ?selected=${c === this.klass}>${classLabel(c)}</option>`)}
          </select>
        </label>
        <label class="control"
          >${t("in_force.label.group")}
          <select @change=${(e: Event) => this.onChoice(e, "group")}>
            ${groups.map(
              (g) => html`<option value=${g} ?selected=${g === this.group}>${t(`in_force.group.${g || "none"}`)}</option>`,
            )}
          </select>
        </label>
      </form>
      ${this.answer ? this.renderMeta(this.answer) : nothing}
      <airlock-list
        view="in-force"
        route="access/in-force"
        layout="columns"
        .empty=${t("in_force.no_entity")}
        .facets=${facets}
        .facetLabel=${(facet: string, v: FacetValue) => (facet === "effect" && v.value ? effectLabel(v.value) : "")}
        .extra=${this.extra()}
        .fetch=${this.fetchList}
        .key=${(r: unknown) => (r as Row).entity_id}
        .renderItem=${(r: unknown) => this.renderRow(r as Row)}
        .renderDetail=${(r: unknown) => this.renderDetail(r as Row)}
        .onExpand=${(r: unknown) => void this.loadExplain((r as Row).entity_id)}
        .groupOf=${this.group === "" ? undefined : (r: unknown) => this.groupOf(r as Row)}
        @airlock-list-answer=${this.onAnswer}
      ></airlock-list>
    `;
  }

  private renderMeta(f: InForce) {
    return html`<dl class="meta">
      <dt>${t("common.label.rules")}</dt>
      <dd><code>${f.rules_hash}</code></dd>
      <dt>${t("common.label.profile")}</dt>
      <dd>${f.client.profile}</dd>
      <dt>${t("in_force.label.list_tools")}</dt>
      <dd>${renderCell(f.list_runs)}</dd>
    </dl>`;
  }

  // groupOf names the header a row falls under: its area by name, or its
  // domain, as the server ordered the list.
  private groupOf(r: Row): string {
    if (this.group === "domain") {
      return r.domain;
    }
    return r.area ? areaLabel(r.area, r.area_name) : t("in_force.group.no_area");
  }

  private renderRow(r: Row) {
    const cell = r.classes[this.klass];
    return html`<div class="entity-row">
      <span>${r.name ? html`${r.name}<code>${r.entity_id}</code>` : html`<code>${r.entity_id}</code>`}</span>
      <span>${r.area ? areaLabel(r.area, r.area_name) : html`<span class="absent">—</span>`}</span>
      <span>${cell ? renderCell(cell) : html`<span class="absent">—</span>`}</span>
    </div>`;
  }

  private renderDetail(r: Row) {
    const x = this.explains.get(r.entity_id);
    if (x === undefined) {
      return html`<p>${t("in_force.loading")}</p>`;
    }
    if (typeof x === "string") {
      return alert("error", x);
    }
    return this.renderExplain(x);
  }

  private renderExplain(x: Explain) {
    const target = x.target;
    const list = (v: string[] | null | undefined) => ((v ?? []).length > 0 ? (v ?? []).join(", ") : "—");
    return html`<section>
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
        return html`<h4>${classLabel(c)}: ${renderCell(cell)}</h4>
          ${matches.length === 0
            ? html`<p class="absent">${t("in_force.no_rule")}</p>`
            : html`<ul>
                ${matches.map(
                  (m) => html`<li><code>${m.rule}</code>: ${renderEffect(m.effect)}</li>`,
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

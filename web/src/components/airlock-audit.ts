// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html, nothing } from "lit";

import { getAudit, getClients, type AuditList, type AuditRecord, type FacetValue, type ListAnswer } from "../api.js";
import { formatTime, t, tn, utcTitle } from "../i18n/index.js";
import { decisionLabel, eventLabel } from "../labels.js";
import { listStyles, type Facet } from "./airlock-list.js";

// argumentsShown bounds the arguments shown for one record, in characters;
// the file and the API answer hold them in full.
export const argumentsShown = 400;

// shorten returns the arguments as JSON, cut after argumentsShown
// characters. It counts code points, so a cut never splits a character.
export function shorten(args: unknown): string {
  if (args === undefined || args === null) {
    return "";
  }
  const text = JSON.stringify(args);
  const chars = Array.from(text);
  return chars.length > argumentsShown ? `${chars.slice(0, argumentsShown).join("")} …` : text;
}

// clientNames reads the approved clients' names by id, for the facets and
// rows that name a client by id only. A failed read leaves the ids.
export async function clientNames(): Promise<Map<string, string>> {
  const names = new Map<string, string>();
  try {
    for (const c of (await getClients()).clients ?? []) {
      if (c.name) {
        names.set(c.id, c.name);
      }
    }
  } catch {
    // The ids alone still say who it was.
  }
  return names;
}

// The audit log, newest first, on the one list: the server filters the
// whole log by decision, client, tool, event and rule and by the text,
// and checks the whole chain on every read, saying where it breaks; this
// view only shows what it answered. A row opens to the record's arguments,
// rules and hash. Lit binds every recorded text as text, never as markup.
export class AirlockAudit extends LitElement {
  static override properties = {
    chain: { state: true },
    names: { state: true },
  };

  // chain is the chain's state as the last answer gave it.
  declare chain: { verified: number; broken?: string } | undefined;
  // names are the approved clients' names by id.
  declare names: Map<string, string>;

  private readonly fetchList = (query: URLSearchParams): Promise<ListAnswer<unknown>> => getAudit(query);

  constructor() {
    super();
    this.chain = undefined;
    this.names = new Map();
  }

  static override styles = [
    listStyles,
    css`
      :host {
        display: block;
      }
      p {
        margin: 0 0 var(--ha-space-3);
      }
      .ok {
        color: var(--success-color);
      }
      .alert {
        border-left: 4px solid var(--error-color);
        padding: var(--ha-space-2) var(--ha-space-3);
        background: var(--secondary-background-color);
        margin-bottom: var(--ha-space-3);
      }
      .note,
      small {
        color: var(--secondary-text-color);
        font-size: var(--ha-font-size-s);
      }
      .record {
        display: grid;
        grid-template-columns: 4rem 11rem minmax(6rem, 1fr) minmax(6rem, 1fr) minmax(6rem, 1fr);
        gap: var(--ha-space-1) var(--ha-space-3);
        font-size: var(--ha-font-size-s);
        padding: 0 var(--ha-space-1);
      }
      .record > span {
        overflow-wrap: anywhere;
      }
      .deny {
        color: var(--error-color);
      }
      @media (max-width: 720px) {
        .record {
          grid-template-columns: 3rem minmax(0, 1fr) minmax(0, 1fr);
        }
      }
      dl {
        display: grid;
        grid-template-columns: max-content minmax(0, 1fr);
        gap: var(--ha-space-1) var(--ha-space-3);
        margin: 0;
        font-size: var(--ha-font-size-s);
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
    `,
  ];

  override connectedCallback(): void {
    super.connectedCallback();
    void clientNames().then((names) => (this.names = names));
  }

  // reload reads the shown page of the log again.
  reload(): void {
    this.renderRoot.querySelector("airlock-list")?.reload();
  }

  private onAnswer(e: CustomEvent<AuditList>): void {
    const chain: { verified: number; broken?: string } = { verified: e.detail.verified };
    if (e.detail.broken !== undefined) {
      chain.broken = e.detail.broken;
    }
    this.chain = chain;
  }

  private clientLabel(id: string): string {
    const name = this.names.get(id);
    return name ? `${name} (${id})` : id;
  }

  override render() {
    const facets: Facet[] = [
      { name: "decision", label: t("audit.label.decision") },
      { name: "client", label: t("common.label.application") },
      { name: "tool", label: t("audit.label.tool") },
      { name: "event", label: t("audit.column.event") },
      { name: "rule", label: t("list.facet.rule") },
    ];
    return html`
      ${this.chain ? this.renderChain(this.chain) : nothing}
      <p class="note">${t("audit.note")}</p>
      <airlock-list
        view="audit"
        route="activity/audit"
        layout="chips"
        .empty=${t("audit.empty")}
        .facets=${facets}
        .fetch=${this.fetchList}
        .key=${(r: unknown) => String((r as AuditRecord).seq)}
        .renderItem=${(r: unknown) => this.renderRecord(r as AuditRecord)}
        .renderDetail=${(r: unknown) => this.renderDetail(r as AuditRecord)}
        .facetLabel=${(facet: string, v: FacetValue) => this.facetLabel(facet, v.value)}
        @airlock-list-answer=${this.onAnswer}
      ></airlock-list>
    `;
  }

  // facetLabel names a facet's value in the page's words; an empty text
  // leaves the list to show the value as it came.
  private facetLabel(facet: string, value: string): string {
    switch (facet) {
      case "client":
        return this.clientLabel(value);
      case "decision":
        return value ? decisionLabel(value) : "";
      case "event":
        return value ? eventLabel(value) : "";
    }
    return "";
  }

  private renderChain(chain: { verified: number; broken?: string }) {
    return chain.broken
      ? html`<div class="alert" role="alert">
          <strong>${t("audit.broken.title")}</strong> ${t("audit.broken.detail", { reason: chain.broken })}
        </div>`
      : html`<p class="ok">${tn("audit.intact", chain.verified)}</p>`;
  }

  private renderRecord(r: AuditRecord) {
    return html`<div class="record">
      <span>${r.seq}</span>
      <span title=${utcTitle(r.time)}>${formatTime(r.time)}</span>
      <span>${eventLabel(r.event)}${r.client ? html`<br /><small>${this.clientLabel(r.client)}</small>` : nothing}</span>
      <span>${r.tool ?? ""}</span>
      <span class=${r.decision === "deny" ? "deny" : ""}
        >${r.decision ? decisionLabel(r.decision) : ""}${r.omitted ? ` · ${t("audit.omitted", { count: r.omitted })}` : ""}</span
      >
    </div>`;
  }

  private renderDetail(r: AuditRecord) {
    const args = shorten(r.arguments);
    const rules = r.rules ?? [];
    return html`<dl>
      ${args
        ? html`<dt>${t("audit.label.arguments")}</dt>
            <dd><code>${args}</code></dd>`
        : nothing}
      ${rules.length > 0
        ? html`<dt>${t("common.label.rules")}</dt>
            <dd>${rules.join(", ")}</dd>`
        : nothing}
      ${r.approver
        ? html`<dt>${t("approvals.label.decided_by")}</dt>
            <dd>${r.approver}</dd>`
        : nothing}
      ${r.result
        ? html`<dt>${t("audit.column.result")}</dt>
            <dd>${r.result}</dd>`
        : nothing}
      ${r.duration_ms
        ? html`<dt>${t("audit.label.duration")}</dt>
            <dd>${t("audit.duration", { ms: r.duration_ms })}</dd>`
        : nothing}
      ${r.diff
        ? html`<dt>${t("audit.label.diff")}</dt>
            <dd><code>${r.diff}</code></dd>`
        : nothing}
      ${r.rules_hash
        ? html`<dt>${t("audit.label.rules_hash")}</dt>
            <dd><code>${r.rules_hash}</code></dd>`
        : nothing}
      <dt>${t("audit.label.hash")}</dt>
      <dd><code>${r.hash}</code></dd>
    </dl>`;
  }
}

customElements.define("airlock-audit", AirlockAudit);

declare global {
  interface HTMLElementTagNameMap {
    "airlock-audit": AirlockAudit;
  }
}

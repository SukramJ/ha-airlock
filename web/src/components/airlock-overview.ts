// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html, nothing } from "lit";

import { getApprovals, getAudit, getRuleSet, getWritten, type AuditRecord } from "../api.js";
import { alert, controls } from "../controls.js";
import { moved } from "../hold.js";
import { formatTime, t, tn, utcTitle } from "../i18n/index.js";
import { decisionLabel, recordLabel } from "../labels.js";
import "./airlock-approvals.js";
import "./airlock-card.js";

// The counts the overview shows, each read from the list it links to.
interface Counts {
  waiting: number;
  flagged: number;
  written: number;
  calls: number;
  denied: number;
  rules: number;
}

// query is a list's query from its parameters; the overview asks with
// the smallest page, as it needs the list's total and facets.
function query(params: Record<string, string>): URLSearchParams {
  return new URLSearchParams(params);
}

// writesOnce leaves out the records announcing a write, so the counts and
// the latest records hold every write once, by its outcome; the tile's
// link carries it, so the list shows what the tile counted.
const writesOnce = { announcements: "hide" };

// The overview: how many calls wait, what ha-airlock wrote that the rules
// would refuse, how many tool calls were made and refused, and how many
// rules are in force, each read from its list with the smallest page and
// linking to it; below, the waiting calls and the latest audit records.
// It has no route of its own on the server: every number is a list's
// total or facet count, so the overview and the list cannot disagree.
// It reads again each time it is shown.
export class AirlockOverview extends LitElement {
  static override properties = {
    active: { type: Boolean },
    counts: { state: true },
    latest: { state: true },
    error: { state: true },
  };

  declare active: boolean;
  declare counts: Counts | undefined;
  declare latest: AuditRecord[] | undefined;
  declare error: string;

  // An answer whose number is no longer the latest is dropped.
  private request = 0;

  constructor() {
    super();
    this.active = false;
    this.counts = undefined;
    this.latest = undefined;
    this.error = "";
  }

  static override styles = [
    controls,
    css`
    :host {
      display: grid;
      gap: var(--ha-space-4);
    }
    .tiles {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(10rem, 1fr));
      gap: var(--ha-space-3);
    }
    a.tile {
      display: grid;
      gap: var(--ha-space-1);
      padding: var(--ha-space-3) var(--ha-space-4);
      background: var(--card-background-color);
      border: 1px solid var(--divider-color);
      border-radius: var(--ha-card-border-radius);
      color: var(--primary-text-color);
      text-decoration: none;
    }
    a.tile:hover {
      border-color: var(--primary-color);
    }
    a.tile.warn {
      border-left: 4px solid var(--error-color);
    }
    .number {
      font-size: var(--ha-font-size-xl);
      font-weight: var(--ha-font-weight-medium);
    }
    .label,
    small {
      color: var(--secondary-text-color);
      font-size: var(--ha-font-size-s);
    }
    ul {
      list-style: none;
      margin: 0 0 var(--ha-space-3);
      padding: 0;
    }
    li {
      display: grid;
      grid-template-columns: 11rem minmax(0, 1fr) minmax(0, 1fr) auto;
      gap: var(--ha-space-3);
      padding: var(--ha-space-1) 0;
      border-bottom: 1px solid var(--divider-color);
      font-size: var(--ha-font-size-s);
    }
    li > span {
      overflow-wrap: anywhere;
    }
    @media (max-width: 560px) {
      li {
        grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
      }
    }
    .deny {
      color: var(--error-color);
    }
    a {
      color: var(--primary-color);
    }
  `,
  ];

  override updated(changed: Map<string, unknown>): void {
    if (changed.has("active") && this.active) {
      void this.load();
    }
    // Both stand above the calls that wait.
    if (changed.has("error") || (changed.has("counts") && changed.get("counts") === undefined)) {
      moved();
    }
  }

  private async load(): Promise<void> {
    const request = ++this.request;
    try {
      const [approvals, written, calls, latest, rules] = await Promise.all([
        getApprovals(),
        getWritten(query({ limit: "1" })),
        getAudit(query({ event: "tool_call", limit: "1", ...writesOnce })),
        getAudit(query({ limit: "5", ...writesOnce })),
        getRuleSet(),
      ]);
      if (request !== this.request) {
        return;
      }
      const denied = (calls.facets?.["decision"] ?? []).find((v) => v.value === "deny")?.count ?? 0;
      this.counts = {
        waiting: (approvals.approvals ?? []).length,
        flagged: written.flagged,
        written: written.total,
        calls: calls.total,
        denied,
        rules: rules.count,
      };
      this.latest = latest.items ?? [];
      this.error = "";
    } catch (err) {
      if (request === this.request) {
        this.error = err instanceof Error ? err.message : String(err);
      }
    }
  }

  override render() {
    return html`
      ${this.error ? alert("error", this.error) : nothing}
      ${this.counts ? this.renderCounts(this.counts) : nothing}
      <airlock-card .header=${t("app.card.approvals")}><airlock-approvals></airlock-approvals></airlock-card>
      <airlock-card .header=${t("overview.latest")}>
        ${this.latest ? this.renderLatest(this.latest) : nothing}
        <a href="#/activity/audit">${t("overview.to_activity")}</a>
      </airlock-card>
    `;
  }

  private renderCounts(c: Counts) {
    const tile = (href: string, n: number, label: string, warn = false) =>
      html`<a class="tile ${warn ? "warn" : ""}" href=${href}
        ><span class="number">${n}</span><span class="label">${label}</span></a
      >`;
    return html`<div class="tiles">
      ${tile("#/approvals", c.waiting, tn("overview.waiting", c.waiting), c.waiting > 0)}
      ${tile("#/activity/written?state=flagged", c.flagged, tn("overview.flagged", c.flagged, { total: c.written }), c.flagged > 0)}
      ${tile(`#/activity/audit?${query({ event: "tool_call", ...writesOnce }).toString()}`, c.calls, tn("overview.calls", c.calls))}
      ${tile("#/activity/audit?event=tool_call&decision=deny", c.denied, tn("overview.denied", c.denied))}
      ${tile("#/rules", c.rules, tn("overview.rules", c.rules))}
    </div>`;
  }

  private renderLatest(records: AuditRecord[]) {
    if (records.length === 0) {
      return html`<p>${t("audit.empty")}</p>`;
    }
    return html`<ul>
      ${records.map(
        (r) =>
          html`<li>
            <span title=${utcTitle(r.time)}>${formatTime(r.time)}</span>
            <span>${recordLabel(r)}${r.client ? html`<br /><small>${r.client}</small>` : nothing}</span>
            <span>${r.tool ?? ""}</span>
            <span class=${r.decision === "deny" ? "deny" : ""}>${r.decision ? decisionLabel(r.decision) : ""}</span>
          </li>`,
      )}
    </ul>`;
  }
}

customElements.define("airlock-overview", AirlockOverview);

declare global {
  interface HTMLElementTagNameMap {
    "airlock-overview": AirlockOverview;
  }
}

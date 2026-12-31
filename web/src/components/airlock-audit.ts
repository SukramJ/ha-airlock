// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html, nothing } from "lit";
import { repeat } from "lit/directives/repeat.js";

import { getAudit, getClients, postRemoveSegments, type AuditFile, type AuditList, type AuditOpen, type AuditRecord, type AuditSegment, type FacetValue, type ListAnswer } from "../api.js";
import { alert, controls } from "../controls.js";
import { Hold } from "../hold.js";
import { formatTime, t, tn, utcTitle } from "../i18n/index.js";
import { applicationLabel, decisionLabel, eventLabel, isolated, omittedBy, pairState, recordLabel } from "../labels.js";
import { jsonText } from "./cell.js";
import { listStyles, type Facet } from "./airlock-list.js";

// argumentsShown bounds the arguments shown for one record, in characters;
// the file and the API answer hold them in full.
export const argumentsShown = 400;

// shorten returns the arguments, as the text the server wrote out, cut after
// argumentsShown characters. It counts code points, so a cut never splits a
// character.
export function shorten(text: string | undefined): string {
  if (text === undefined || text === "null") {
    return "";
  }
  const chars = Array.from(text);
  return chars.length > argumentsShown ? `${chars.slice(0, argumentsShown).join("")} …` : text;
}

// Chain is the chain's state as the last answer gave it: how many records
// it holds for and where it breaks (empty where it does not), the writes
// announced without an outcome yet and the numbers of the announcements
// whose outcome is not known.
interface Chain {
  verified: number;
  broken: string;
  open: AuditOpen[];
  unknown: number[];
  // first and last are the records the answer was read from, segments the
  // files of a log that has more than one.
  first: number;
  last: number;
  segments: AuditSegment[];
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
// rules and hash. A write is announced in one record and has its outcome
// in another: a row says which side it is and names its counterpart, and
// below the chain's state the page warns of every write whose outcome is
// not known and notes those without one yet. Lit binds every recorded
// text as text, never as markup.
export class AirlockAudit extends LitElement {
  static override properties = {
    chain: { state: true },
    names: { state: true },
    confirm: { state: true },
    busy: { state: true },
    message: { state: true },
    failure: { state: true },
  };

  // chain is the chain's state as the last answer gave it, with the writes
  // it names as open or of unknown outcome over the whole log.
  declare chain: Chain | undefined;
  // names are the approved clients' names by id.
  declare names: Map<string, string>;
  // confirm is the last record of the files whose removal waits for its
  // second press, zero without one.
  declare confirm: number;
  declare busy: boolean;
  declare message: string;
  declare failure: string;

  // hold keeps the second press of a removal from being the first one's
  // echo, and a press meant for one file from another.
  private readonly hold = new Hold(this);

  private readonly fetchList = (query: URLSearchParams): Promise<ListAnswer<unknown>> => getAudit(query);

  constructor() {
    super();
    this.chain = undefined;
    this.names = new Map();
    this.confirm = 0;
    this.busy = false;
    this.message = "";
    this.failure = "";
  }

  static override styles = [
    controls,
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
      .record.open > span:nth-child(3),
      .record.announced > span:nth-child(3) {
        font-style: italic;
      }
      .segments {
        margin-bottom: var(--ha-space-3);
        font-size: var(--ha-font-size-s);
      }
      .segments summary {
        cursor: pointer;
      }
      .segment {
        display: grid;
        grid-template-columns: 10rem minmax(0, 2fr) 5rem minmax(0, 1fr) max-content;
        gap: var(--ha-space-1) var(--ha-space-3);
        padding: var(--ha-space-1) 0;
        border-bottom: 1px solid var(--divider-color);
      }
      .segment .confirm {
        grid-column: 1 / -1;
      }
      .pair {
        color: var(--secondary-text-color);
      }
      .pair.unknown,
      dd.unknown,
      .record.unknown > span:nth-child(3) {
        color: var(--warning-color);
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

  // A failed read takes back what an earlier one said of the chain.
  private onError(): void {
    this.chain = undefined;
  }

  private onAnswer(e: CustomEvent<AuditList>): void {
    const files = (of: AuditSegment[]): string => of.map((s) => s.first).join();
    if (this.chain === undefined || files(this.chain.segments) !== files(e.detail.segments ?? [])) {
      this.hold.start();
    }
    this.chain = {
      verified: e.detail.verified,
      broken: e.detail.broken ?? "",
      open: e.detail.open ?? [],
      unknown: e.detail.unknown ?? [],
      first: e.detail.first ?? 0,
      last: e.detail.last ?? 0,
      segments: e.detail.segments ?? [],
    };
  }

  private clientLabel(id: string): string {
    return applicationLabel(id, this.names.get(id));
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
        .choices=${[{ name: "announcements", value: "hide", label: t("audit.filter.writes_once") }]}
        .fetch=${this.fetchList}
        .key=${(r: unknown) => String((r as AuditRecord).seq)}
        .renderItem=${(r: unknown) => this.renderRecord(r as AuditRecord)}
        .renderDetail=${(r: unknown) => this.renderDetail(r as AuditRecord)}
        .emptyLabel=${(answer: ListAnswer<unknown>) => this.emptyLabel(answer as AuditList)}
        .countLabel=${(answer: ListAnswer<unknown>, shown: number) => this.countLabel(answer as AuditList, shown)}
        .facetLabel=${(facet: string, v: FacetValue) => this.facetLabel(facet, v.value)}
        @airlock-list-answer=${this.onAnswer}
        @airlock-list-error=${this.onError}
      ></airlock-list>
    `;
  }

  // countLabel says, of a log in segments, which records the count is of:
  // an older page is read from older files, and counts those. A log of one
  // file is counted as any list.
  private countLabel(answer: AuditList, shown: number): string | undefined {
    if (!answer.segments?.length) {
      return undefined;
    }
    return t("audit.count", { shown, total: answer.total, first: answer.first ?? 0, last: answer.last ?? 0 });
  }

  // emptyLabel says of a page that found nothing which records were searched,
  // where that is not all of them: the server reads some files at a time, and
  // no further than a break.
  private emptyLabel(answer: AuditList): string | undefined {
    const searched = { first: answer.first ?? 0, last: answer.last ?? 0 };
    if (answer.next) {
      return answer.last ? t("audit.empty_part", searched) : t("audit.empty_part_none");
    }
    return answer.broken ? t("audit.empty_broken") : undefined;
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

  private renderChain(chain: Chain) {
    if (chain.broken) {
      return html`${alert("error", t("audit.broken.detail", { reason: chain.broken }), t("audit.broken.title"))}${this.renderSegments(chain.segments)}`;
    }
    const unknown = chain.unknown.length;
    const open = chain.open.length;
    const intact =
      chain.segments.length > 0
        ? tn("audit.intact_part", chain.verified, { first: chain.first, last: chain.last })
        : tn("audit.intact", chain.verified);
    return html`<p class="ok">${intact}</p>
      ${this.renderSegments(chain.segments)}
      ${unknown > 0
        ? alert(
            "warning",
            html`${tn("audit.unknown", unknown)} <a href="#/activity/audit?event=outcome_unknown">${t("audit.unknown.link")}</a>`,
            t("audit.unknown.title"),
          )
        : nothing}
      ${open > 0 ? html`<p class="note">${tn("audit.open", open, { records: chain.open.map((o) => o.seq).join(", ") })}</p>` : nothing}`;
  }

  // removeFiles asks the server to remove the files up to the one that ends with
  // the record through, on the second press: the first shows what goes.
  private async removeFiles(through: number): Promise<void> {
    if (this.busy || this.hold.on) {
      return;
    }
    if (this.confirm !== through) {
      this.confirm = through;
      this.hold.start();
      return;
    }
    this.confirm = 0;
    this.busy = true;
    try {
      await postRemoveSegments(through);
      this.message = t("audit.remove.done", { last: through });
      this.failure = "";
    } catch (err) {
      this.message = "";
      this.failure = err instanceof Error ? err.message : String(err);
    }
    this.busy = false;
    this.renderRoot.querySelector("airlock-list")?.reload();
  }

  // renderRemove offers the removal of a closed file, with those before it:
  // the log keeps no gap.
  private renderRemove(s: AuditSegment) {
    if (!s.last || (s.state !== "unchecked" && s.state !== "verified" && s.state !== "broken")) {
      return html`<span></span>`;
    }
    const through = s.last;
    if (this.confirm !== through) {
      return html`<button class="plain" ?disabled=${this.busy || this.hold.on} @click=${() => void this.removeFiles(through)}>${t("audit.remove.button")}</button>`;
    }
    return html`<span></span>
      <div class="confirm" role="alert">
        <p>${t("audit.remove.confirm", { last: through })}</p>
        <button class="danger" ?disabled=${this.busy || this.hold.on} @click=${() => void this.removeFiles(through)}>${t("audit.remove.button_confirm")}</button>
        <button class="plain" @click=${() => (this.confirm = 0)}>${t("common.cancel")}</button>
      </div>`;
  }

  // renderSegments warns of files that do not hold or are gone, and lists
  // every file of the log below a line that opens the list.
  private renderSegments(segments: AuditSegment[]) {
    if (segments.length === 0) {
      return nothing;
    }
    const wrong = segments.filter((s) => s.state === "broken" || s.state === "missing");
    return html`${wrong.length > 0
        ? alert(
            "error",
            wrong.map((s) => html`<div>${segmentRecords(s)}: ${segmentState(s)}${s.reason ? ` (${s.reason})` : ""}</div>`),
            t("audit.segments.wrong"),
          )
        : nothing}
      ${this.failure ? alert("error", this.failure) : nothing}
      ${this.message ? html`<p class="ok" role="status">${this.message}</p>` : nothing}
      <details class="segments">
        <summary>${tn("audit.segments", segments.filter((s) => s.file).length)}</summary>
        <p class="note">${t("audit.segments.note")}</p>
        ${repeat(
          segments,
          (s) => s.first,
          (s) =>
            html`<div class="segment">
              <span>${segmentRecords(s)}</span>
              <span>${s.from ? html`${formatTime(s.from)}${s.to ? html` – ${formatTime(s.to)}` : nothing}` : nothing}</span>
              <span>${s.bytes ? t("audit.segments.size", { size: (s.bytes / (1 << 20)).toFixed(1) }) : ""}</span>
              <span
                >${segmentState(s)}${(s.missing ?? []).map((g) => html`<br />${t("audit.segments.gone_before", { first: g.first, last: g.last })}`)}</span
              >
              ${this.renderRemove(s)}
            </div>`,
        )}
      </details>`;
  }

  // renderMark says which side of an announced write a row is, and where
  // its counterpart is; a record outside any pair has none.
  private renderMark(r: AuditRecord) {
    const state = pairState(r);
    switch (state) {
      case "announced":
        return html`<br /><small class="pair">${t("audit.mark.announced", { seq: r.pair?.seq ?? "" })}</small>`;
      case "open":
        return html`<br /><small class="pair">${t("audit.mark.open")}</small>`;
      case "unknown":
        return html`<br /><small class="pair unknown">${t("audit.mark.unknown")}</small>`;
      case "outcome":
        return html`<br /><small class="pair">${t("audit.mark.outcome", { seq: r.intent ?? r.pair?.seq ?? "" })}</small>`;
    }
    return nothing;
  }

  // renderPair names the record's counterpart in the detail: an
  // announcement's outcome, or an outcome's announcement and the
  // arguments it was announced with.
  private renderPair(r: AuditRecord) {
    const state = pairState(r);
    if (r.phase === "intent") {
      const outcome = r.pair
        ? t("audit.pair.record_event", { seq: r.pair.seq, event: eventLabel(r.pair.event) })
        : t("audit.pair.none");
      return html`<dt>${t("audit.label.outcome")}</dt>
        <dd class=${state === "unknown" ? "unknown" : ""}>${outcome}</dd>`;
    }
    const seq = r.intent ?? r.pair?.seq;
    if (state === "alone" || seq === undefined) {
      return nothing;
    }
    const args = shorten(r.pair?.arguments_shown);
    return html`<dt>${t("audit.label.announced")}</dt>
      <dd>${t("audit.pair.record", { seq })}</dd>
      ${args
        ? html`<dt>${t("audit.label.announced_arguments")}</dt>
            <dd><code>${jsonText(args)}</code></dd>`
        : nothing}`;
  }

  private renderRecord(r: AuditRecord) {
    return html`<div class="record ${pairState(r)}">
      <span>${r.seq}</span>
      <span title=${utcTitle(r.time)}>${formatTime(r.time)}</span>
      <span
        >${recordLabel(r)}${this.renderMark(r)}${r.client ? html`<br /><small>${this.clientLabel(r.client)}</small>` : nothing}</span
      >
      <span><bdi>${r.tool ?? ""}</bdi></span>
      <span class=${r.decision === "deny" ? "deny" : ""}
        >${r.decision ? decisionLabel(r.decision) : ""}${r.omitted ? ` · ${t("audit.omitted", { count: r.omitted })}${omittedBy(r)}` : ""}</span
      >
    </div>`;
  }

  private renderDetail(r: AuditRecord) {
    const args = shorten(r.arguments_shown);
    const rules = r.rules ?? [];
    return html`<dl>
      ${this.renderPair(r)}
      ${r.carried
        ? html`<dt>${t("audit.label.carried")}</dt>
            <dd>
              ${t("audit.pair.record_event", { seq: r.carried.seq, event: eventLabel(r.carried.event) })}, ${formatTime(r.carried.time)}
              ${r.carried.decision ? html`<br />${decisionLabel(r.carried.decision)}` : nothing}
              ${r.carried.approver ? html`<br />${t("approvals.label.decided_by")}: ${r.carried.approver}` : nothing}
              ${r.carried.result ? html`<br /><bdi>${r.carried.result}</bdi>` : nothing}
              <br /><code>${jsonText(shorten(r.carried.arguments_shown))}</code>
            </dd>`
        : nothing}
      ${args
        ? html`<dt>${t("audit.label.arguments")}</dt>
            <dd><code>${jsonText(args)}</code></dd>`
        : nothing}
      ${rules.length > 0
        ? html`<dt>${t("common.label.rules")}</dt>
            <dd>${rules.join(", ")}</dd>`
        : nothing}
      ${r.approver
        ? html`<dt>${t("approvals.label.decided_by")}</dt>
            <dd>${r.approver}</dd>`
        : nothing}
      ${r.session
        ? html`<dt>${t("audit.label.session")}</dt>
            <dd><code>${r.session}</code></dd>`
        : nothing}
      ${r.result
        ? html`<dt>${t("audit.column.result")}</dt>
            <dd><bdi>${r.result}</bdi></dd>`
        : nothing}
      ${r.files?.length
        ? html`<dt>${t("audit.label.files")}</dt>
            <dd>
              ${r.files.map((f) => html`<div>${fileLine(f)}${f.sha256 ? html`<br /><code>${f.sha256}</code>` : nothing}</div>`)}
            </dd>`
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

function segmentRecords(s: AuditSegment): string {
  return s.last ? t("audit.segments.records", { first: s.first, last: s.last }) : t("audit.segments.from", { first: s.first });
}

function segmentState(s: AuditSegment): string {
  switch (s.state) {
    case "active":
      return t("audit.segments.active");
    case "unchecked":
      return t("audit.segments.unchecked");
    case "verified":
      return t("audit.segments.verified");
    case "broken":
      return t("audit.segments.broken");
    case "missing":
      return t("audit.segments.missing");
    case "removed":
      return t("audit.segments.removed", { by: s.by ?? "", record: s.record ?? "" });
  }
}

// fileLine says what one access did to the configuration folder; a listing
// of the folder itself has the empty path.
function fileLine(f: AuditFile): string {
  const path = f.path === "" || f.path === "." ? t("audit.file.root") : isolated(f.path);
  if (f.op === "list") {
    return t("audit.file.list", { path, shown: f.shown ?? 0, hidden: f.hidden ?? 0 });
  }
  return t("audit.file.read", { path, bytes: f.bytes ?? 0, redactions: f.redactions ?? 0 });
}

customElements.define("airlock-audit", AirlockAudit);

declare global {
  interface HTMLElementTagNameMap {
    "airlock-audit": AirlockAudit;
  }
}


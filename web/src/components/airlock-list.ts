// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html, nothing, type TemplateResult } from "lit";
import { repeat } from "lit/directives/repeat.js";

import { deleteFilter, getFilters, saveFilter, type FacetValue, type ListAnswer, type SavedFilter } from "../api.js";
import { alert } from "../controls.js";
import { Hold } from "../hold.js";
import { t, tn } from "../i18n/index.js";
import { shownFilters, type Choice } from "../list-filters.js";

// The lists that keep saved filters, as the server names them.
export type ListView = "audit" | "changes" | "written" | "in-force";

// A facet the list offers: the name the server counts it under and the
// label the page shows for it.
export interface Facet {
  name: string;
  label: string;
}

// The page sizes offered; the first is the default and is left out of the
// address.
const pageSizes = [25, 50, 200] as const;
const defaultLimit = pageSizes[0];

// searchDelay is how long typing must pause before the search is sent.
const searchDelay = 300;

// The parameters the list owns besides the facets.
const ownParams = new Set(["q", "limit", "after"]);

// hashParts splits the page's address into the route and its query:
// "#/activity/audit?decision=deny" is "activity/audit" and "decision=deny".
export function hashParts(): [string, string] {
  const raw = location.hash.replace(/^#\/?/, "");
  const at = raw.indexOf("?");
  return at < 0 ? [raw, ""] : [raw.slice(0, at), raw.slice(at + 1)];
}

// How the list is drawn. The list renders into its host's shadow root, so
// the host's styles reach the rows it draws; each host adopts these after
// controls (controls.ts), which draws the list's buttons, fields and
// alerts. What is left here is layout, and the chips' own buttons.
export const listStyles = css`
  airlock-list {
    display: block;
  }
  .list-bar {
    display: flex;
    flex-wrap: wrap;
    gap: var(--ha-space-2);
    align-items: center;
    margin-bottom: var(--ha-space-2);
  }
  .list-bar input[type="search"] {
    flex: 1 1 14rem;
    min-width: 10rem;
  }
  details.facet {
    position: relative;
  }
  details.facet > summary {
    list-style: none;
    cursor: pointer;
    background: var(--card-background-color);
  }
  details.facet > summary::-webkit-details-marker {
    display: none;
  }
  details.facet[open] > summary,
  details.facet.active > summary {
    border-color: var(--primary-color);
    color: var(--primary-color);
  }
  .facet-panel {
    position: absolute;
    z-index: 2;
    top: calc(100% + 4px);
    left: 0;
    min-width: 14rem;
    max-width: 22rem;
    max-height: 18rem;
    overflow-y: auto;
    padding: var(--ha-space-2);
    background: var(--card-background-color);
    border: 1px solid var(--divider-color);
    border-radius: var(--ha-border-radius-md);
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.2);
  }
  .facet-value {
    display: flex;
    gap: var(--ha-space-2);
    align-items: baseline;
    padding: 2px 0;
    cursor: pointer;
  }
  .facet-value span.name {
    flex: 1;
    overflow-wrap: anywhere;
  }
  .facet-value span.count,
  .list-count,
  .list-note {
    color: var(--secondary-text-color);
    font-size: var(--ha-font-size-s);
  }
  .chips,
  .saved {
    display: flex;
    flex-wrap: wrap;
    gap: var(--ha-space-1) var(--ha-space-2);
    align-items: center;
    margin-bottom: var(--ha-space-2);
  }
  /* A chosen value or a saved filter is a chip (controls.ts) on the quiet
     fill; its buttons are part of the chip, not buttons of their own: the
     remove button a small round icon, a saved filter's name a link. */
  .chip.chip-filter {
    padding-right: var(--ha-space-1);
    background: var(--ha-color-fill-neutral-quiet-resting);
  }
  .chip-filter button.remove {
    min-height: 0;
    width: 24px;
    height: 24px;
    padding: 0;
    border-radius: var(--ha-border-radius-pill);
    background-color: transparent;
    color: var(--secondary-text-color);
  }
  .chip-filter button.remove:not(:disabled):hover {
    background-color: var(--ha-color-fill-neutral-quiet-hover);
  }
  .chip-filter button.name {
    min-height: 0;
    padding: 0;
    border-radius: 0;
    background-color: transparent;
    font-size: inherit;
    color: var(--primary-color);
  }
  .chip-filter button.name:not(:disabled):hover {
    background-color: transparent;
    text-decoration: underline;
  }
  .list-columns {
    display: grid;
    grid-template-columns: minmax(10rem, 14rem) minmax(0, 1fr);
    gap: var(--ha-space-4);
  }
  .list-columns aside h4 {
    margin: var(--ha-space-3) 0 var(--ha-space-1);
    font-size: var(--ha-font-size-m);
    font-weight: var(--ha-font-weight-medium);
    color: var(--secondary-text-color);
  }
  .list-columns aside h4:first-child {
    margin-top: 0;
  }
  .list-columns aside .facet-values {
    max-height: 14rem;
    overflow-y: auto;
  }
  @media (max-width: 720px) {
    .list-columns {
      grid-template-columns: minmax(0, 1fr);
    }
  }
  .list-rows {
    border-top: 1px solid var(--divider-color);
  }
  .list-row {
    border-bottom: 1px solid var(--divider-color);
    padding: var(--ha-space-2) 0;
  }
  .list-row.expandable > .list-line {
    cursor: pointer;
  }
  .list-row.expandable > .list-line:hover,
  .list-row.open > .list-line {
    background: var(--secondary-background-color);
  }
  .list-detail {
    padding: var(--ha-space-2) var(--ha-space-3);
  }
  .list-group {
    padding: var(--ha-space-3) 0 var(--ha-space-1);
    font-weight: var(--ha-font-weight-medium);
    color: var(--secondary-text-color);
    border-bottom: 1px solid var(--divider-color);
  }
  .list-pager {
    display: flex;
    flex-wrap: wrap;
    gap: var(--ha-space-2);
    align-items: center;
    margin: var(--ha-space-3) 0;
  }
  .list-pager .spacer {
    flex: 1;
  }
  .list-error {
    margin-bottom: var(--ha-space-3);
  }
`;

// The one list of the page: a search, facets with several values each
// (any value of a facet selects an item, every facet must), saved filters,
// a counter and pages. The server filters, counts and cuts the pages; the
// list only asks and shows. Its query follows the page's address under
// its route, without the cursor, so a link or a reload shows the same
// list. A host supplies fetch, the facets and how an item is drawn; the
// items are whatever its fetch answered, so the drawing functions take
// them as unknown and the host names their type. The list draws into its
// host's shadow root (light DOM), so the host's styles reach every row.
export class AirlockList extends LitElement {
  static override properties = {
    view: {},
    route: {},
    layout: {},
    facets: { attribute: false },
    choices: { attribute: false },
    fetch: { attribute: false },
    extra: { attribute: false },
    renderItem: { attribute: false },
    renderDetail: { attribute: false },
    key: { attribute: false },
    groupOf: { attribute: false },
    facetLabel: { attribute: false },
    countLabel: { attribute: false },
    onExpand: { attribute: false },
    empty: {},
    answer: { state: true },
    error: { state: true },
    loading: { state: true },
    q: { state: true },
    selected: { state: true },
    limit: { state: true },
    cursors: { state: true },
    open: { state: true },
    saved: { state: true },
    savedError: { state: true },
    naming: { state: true },
  };

  // view names the list for its saved filters; route is its address,
  // such as "activity/audit"; layout draws the facets as chips over the
  // list or as a column beside it.
  declare view: ListView;
  declare route: string;
  declare layout: "chips" | "columns";
  declare facets: Facet[];
  // choices name the filters the host sets other than through a facet,
  // so each still gets a chip that removes it.
  declare choices: Choice[];
  // fetch asks the server for one page; it is the host's typed read.
  declare fetch: ((query: URLSearchParams) => Promise<ListAnswer<unknown>>) | undefined;
  // extra are parameters the host chooses outside the list (a client, a
  // class); they are sent with every request, and a new value reads the
  // first page again.
  declare extra: URLSearchParams | undefined;
  declare renderItem: (item: unknown) => unknown;
  // countLabel says how many items a page shows of how many, where the
  // list's own words, which count from the first page on, do not hold.
  declare countLabel: ((answer: ListAnswer<unknown>, shown: number) => string) | undefined;
  // emptyLabel says what a page without items means, where the server did not
  // look at the whole list; undefined leaves the list's own words.
  declare emptyLabel: ((answer: ListAnswer<unknown>) => string | undefined) | undefined;
  declare renderDetail: ((item: unknown) => unknown) | undefined;
  declare key: (item: unknown) => string;
  // groupOf names the group an item belongs to; a header is drawn where
  // the group changes. Undefined draws no headers.
  declare groupOf: ((item: unknown) => string) | undefined;
  declare facetLabel: ((facet: string, value: FacetValue) => string) | undefined;
  declare onExpand: ((item: unknown) => void) | undefined;
  // empty is what an empty list says when no filter is set.
  declare empty: string;

  declare answer: ListAnswer<unknown> | undefined;
  declare error: string;
  declare loading: boolean;
  declare q: string;
  declare selected: Map<string, string[]>;
  declare limit: number;
  // cursors are the after of every page shown on the way to this one; the
  // last is this page's, "" for the first.
  declare cursors: string[];
  // open are the keys of the rows drawn with their detail.
  declare open: Set<string>;
  declare saved: SavedFilter[];
  declare savedError: string;
  // naming is set while the name of a filter to save is typed.
  declare naming: boolean;

  // An answer whose number is no longer the latest is dropped, so a slow
  // answer cannot stand for a newer request.
  private request = 0;
  private started = false;
  private extraText = "";
  // hold keeps the press that deleted one saved filter from the next one.
  private readonly hold = new Hold(this);
  private searchTimer: number | undefined;
  private readonly onHash = (): void => this.adoptHash();

  constructor() {
    super();
    this.view = "audit";
    this.route = "";
    this.layout = "chips";
    this.facets = [];
    this.choices = [];
    this.fetch = undefined;
    this.extra = undefined;
    this.renderItem = () => nothing;
    this.renderDetail = undefined;
    this.key = (item) => String(item);
    this.groupOf = undefined;
    this.facetLabel = undefined;
    this.countLabel = undefined;
    this.emptyLabel = undefined;
    this.onExpand = undefined;
    this.empty = "";
    this.answer = undefined;
    this.error = "";
    this.loading = false;
    this.q = "";
    this.selected = new Map();
    this.limit = defaultLimit;
    this.cursors = [""];
    this.open = new Set();
    this.saved = [];
    this.savedError = "";
    this.naming = false;
  }

  // The list draws into its host's shadow root: see listStyles.
  protected override createRenderRoot(): HTMLElement {
    return this;
  }

  override connectedCallback(): void {
    super.connectedCallback();
    window.addEventListener("hashchange", this.onHash);
  }

  override disconnectedCallback(): void {
    super.disconnectedCallback();
    window.removeEventListener("hashchange", this.onHash);
    window.clearTimeout(this.searchTimer);
  }

  protected override willUpdate(changed: Map<string, unknown>): void {
    if (!changed.has("extra")) {
      return;
    }
    const text = this.extra?.toString() ?? "";
    if (text === this.extraText) {
      return;
    }
    this.extraText = text;
    if (this.started) {
      this.first();
    }
  }

  protected override updated(): void {
    if (this.started || this.fetch === undefined) {
      return;
    }
    this.started = true;
    const [route, query] = hashParts();
    if (route === this.route) {
      this.setQuery(query);
    }
    void this.loadSaved();
    void this.load();
  }

  // reload reads the shown page again, as after an undo.
  reload(): void {
    void this.load();
  }

  // adoptHash follows the address when it names this list with another
  // query, as a link from the overview or the browser's back does. An
  // address with no query, as the navigation's links are, keeps the list
  // as it was left and writes its query back into the address.
  private adoptHash(): void {
    const [route, query] = hashParts();
    if (route !== this.route || query === this.queryText()) {
      return;
    }
    if (query === "") {
      this.writeHash();
      return;
    }
    this.setQuery(query);
    this.first();
  }

  // setQuery takes the list's state from a query: the search, the page
  // size and every other parameter as a facet's value.
  private setQuery(text: string): void {
    const query = new URLSearchParams(text);
    const selected = new Map<string, string[]>();
    for (const [name, value] of query) {
      if (ownParams.has(name) || value === "") {
        continue;
      }
      const values = selected.get(name) ?? [];
      if (!values.includes(value)) {
        values.push(value);
      }
      selected.set(name, values);
    }
    this.selected = selected;
    this.q = query.get("q") ?? "";
    const limit = Number(query.get("limit") ?? defaultLimit);
    this.limit = (pageSizes as readonly number[]).includes(limit) ? limit : defaultLimit;
  }

  // query is the list's own state: what the address and a saved filter
  // hold, without the cursor.
  private query(): URLSearchParams {
    const query = new URLSearchParams();
    if (this.q.trim() !== "") {
      query.set("q", this.q.trim());
    }
    for (const [name, values] of this.selected) {
      for (const value of values) {
        query.append(name, value);
      }
    }
    if (this.limit !== defaultLimit) {
      query.set("limit", String(this.limit));
    }
    return query;
  }

  private queryText(): string {
    return this.query().toString();
  }

  // writeHash puts the list's query into the address while the list is
  // the one shown; it replaces the entry, so the back button leaves the
  // view rather than stepping through every click of a filter.
  private writeHash(): void {
    const [route] = hashParts();
    if (route !== this.route) {
      return;
    }
    const text = this.queryText();
    history.replaceState(null, "", `#/${this.route}${text ? `?${text}` : ""}`);
  }

  private filtered(): boolean {
    return this.q.trim() !== "" || this.selected.size > 0;
  }

  // first reads the first page under the list's state, and writes the
  // state into the address.
  private first(): void {
    this.cursors = [""];
    this.open = new Set();
    this.writeHash();
    void this.load();
  }

  private async load(): Promise<void> {
    const fetch = this.fetch;
    if (fetch === undefined) {
      return;
    }
    const request = ++this.request;
    const query = this.query();
    query.set("limit", String(this.limit));
    for (const [name, value] of this.extra ?? []) {
      query.append(name, value);
    }
    const after = this.cursors[this.cursors.length - 1] ?? "";
    if (after !== "") {
      query.set("after", after);
    }
    this.loading = true;
    try {
      const answer = await fetch(query);
      if (request !== this.request) {
        return;
      }
      this.answer = answer;
      this.error = "";
      this.dispatchEvent(new CustomEvent("airlock-list-answer", { detail: answer }));
    } catch (err) {
      if (request === this.request) {
        // A stale list must never read as the current one.
        this.answer = undefined;
        this.error = err instanceof Error ? err.message : String(err);
        this.dispatchEvent(new CustomEvent("airlock-list-error"));
        // A page whose cursor no longer stands in the list (the item was
        // undone, or the rules moved it out of the filter) would fail on
        // every reload: go back to the first page, which always exists.
        if (after !== "") {
          this.cursors = [""];
          void this.load();
        }
      }
    } finally {
      if (request === this.request) {
        this.loading = false;
      }
    }
  }

  private async loadSaved(): Promise<void> {
    try {
      this.saved = (await getFilters()).filters[this.view] ?? [];
      this.savedError = "";
    } catch (err) {
      this.savedError = err instanceof Error ? err.message : String(err);
    }
  }

  private onSearch(e: Event): void {
    this.q = (e.target as HTMLInputElement).value;
    // The old page's cursor does not belong to the new search: a press of
    // Older before the search is sent would mix them.
    this.cursors = [""];
    window.clearTimeout(this.searchTimer);
    this.searchTimer = window.setTimeout(() => this.first(), searchDelay);
  }

  private toggle(facet: string, value: string): void {
    const selected = new Map(this.selected);
    const values = selected.get(facet) ?? [];
    const next = values.includes(value) ? values.filter((v) => v !== value) : [...values, value];
    if (next.length > 0) {
      selected.set(facet, next);
    } else {
      selected.delete(facet);
    }
    this.selected = selected;
    this.first();
  }

  private clear(): void {
    window.clearTimeout(this.searchTimer);
    this.q = "";
    this.selected = new Map();
    this.first();
  }

  private onLimit(e: Event): void {
    this.limit = Number((e.target as HTMLSelectElement).value);
    this.first();
  }

  private older(): void {
    const next = this.answer?.next ?? "";
    if (next === "") {
      return;
    }
    this.cursors = [...this.cursors, next];
    this.open = new Set();
    void this.load();
  }

  private newer(): void {
    if (this.cursors.length <= 1) {
      return;
    }
    this.cursors = this.cursors.slice(0, -1);
    this.open = new Set();
    void this.load();
  }

  private applySaved(f: SavedFilter): void {
    this.setQuery(f.query);
    this.first();
  }

  private async save(e: Event): Promise<void> {
    e.preventDefault();
    const data = new FormData(e.target as HTMLFormElement);
    const name = String(data.get("name") ?? "").trim();
    if (name === "") {
      return;
    }
    try {
      this.saved = (await saveFilter(this.view, name, this.queryText())).filters[this.view] ?? [];
      this.savedError = "";
      this.naming = false;
    } catch (err) {
      this.savedError = err instanceof Error ? err.message : String(err);
    }
  }

  private async removeSaved(f: SavedFilter): Promise<void> {
    if (this.hold.on) {
      return;
    }
    this.hold.start();
    try {
      this.saved = (await deleteFilter(this.view, f.name)).filters[this.view] ?? [];
      this.hold.start();
      this.savedError = "";
    } catch (err) {
      this.savedError = err instanceof Error ? err.message : String(err);
    }
  }

  private toggleRow(item: unknown): void {
    const key = this.key(item);
    const open = new Set(this.open);
    if (open.has(key)) {
      open.delete(key);
    } else {
      open.add(key);
      this.onExpand?.(item);
    }
    this.open = open;
  }

  // label is how a facet's value is shown: the host's name for it, else
  // the name the server gave, else the value itself.
  private label(facet: string, v: FacetValue): string {
    return this.facetLabel?.(facet, v) || v.name || v.value || t("list.value.none");
  }

  // values are the facet's values as the server counted them, and every
  // selected value even where the answer did not count it, so a selection
  // can always be taken back.
  private values(facet: string): FacetValue[] {
    const counted = this.answer?.facets?.[facet] ?? [];
    const out = [...counted];
    for (const value of this.selected.get(facet) ?? []) {
      if (!out.some((v) => v.value === value)) {
        out.push({ value, count: 0 });
      }
    }
    return out;
  }

  override render() {
    const facets = this.layout === "columns" ? nothing : this.facets.map((f) => this.renderFacetChip(f));
    const body = html`
      <div class="list-bar">
        <input
          type="search"
          .value=${this.q}
          placeholder=${t("list.search")}
          aria-label=${t("list.search")}
          autocomplete="off"
          @input=${this.onSearch}
        />
        ${facets}
      </div>
      ${this.renderSelection()} ${this.renderSaved()}
      ${this.error ? html`<div class="list-error">${alert("error", this.error)}</div>` : nothing}
      ${this.answer ? this.renderAnswer(this.answer) : this.loading ? html`<p class="list-note">${t("list.loading")}</p>` : nothing}
    `;
    if (this.layout !== "columns") {
      return body;
    }
    return html`<div class="list-columns">
      <aside>${this.facets.map((f) => this.renderFacetColumn(f))}</aside>
      <div>${body}</div>
    </div>`;
  }

  private renderValue(facet: string, v: FacetValue) {
    const on = (this.selected.get(facet) ?? []).includes(v.value);
    return html`<label class="facet-value">
      <input type="checkbox" .checked=${on} @change=${() => this.toggle(facet, v.value)} />
      <span class="name"><bdi>${this.label(facet, v)}</bdi></span>
      <span class="count">${v.count}</span>
    </label>`;
  }

  private renderFacetChip(f: Facet) {
    const values = this.values(f.name);
    const chosen = (this.selected.get(f.name) ?? []).length;
    return html`<details class="facet ${chosen > 0 ? "active" : ""}">
      <summary class="chip">${f.label}${chosen > 0 ? ` (${chosen})` : ""} ▾</summary>
      <div class="facet-panel">
        ${values.length === 0
          ? html`<span class="list-note">${t("list.facet.none")}</span>`
          : values.map((v) => this.renderValue(f.name, v))}
        ${this.renderCut(f.name)}
      </div>
    </details>`;
  }

  // renderCut says how many values the server left out of a facet.
  private renderCut(facet: string) {
    const cut = this.answer?.facets_cut?.[facet] ?? 0;
    return cut > 0 ? html`<span class="list-note">${tn("list.facet.cut", cut)}</span>` : nothing;
  }

  private renderFacetColumn(f: Facet) {
    const values = this.values(f.name);
    return html`<h4>${f.label}</h4>
      <div class="facet-values">
        ${values.length === 0
          ? html`<span class="list-note">${t("list.facet.none")}</span>`
          : values.map((v) => this.renderValue(f.name, v))}
        ${this.renderCut(f.name)}
      </div>`;
  }

  private renderSelection() {
    if (!this.filtered()) {
      return nothing;
    }
    const label = (name: string, value: string): string =>
      this.label(name, this.values(name).find((x) => x.value === value) ?? { value, count: 0 });
    const chips: TemplateResult[] = shownFilters(this.selected, this.facets, this.choices, label).map(
      (f) =>
        html`<span class="chip chip-filter"
          >${f.label}<button
            type="button"
            class="remove"
            aria-label=${t("list.filter.remove")}
            @click=${() => this.toggle(f.name, f.value)}
          >
            ×
          </button></span
        >`,
    );
    return html`<div class="chips">
      ${chips}
      <button type="button" class="plain s" @click=${this.clear}>${t("list.filter.clear")}</button>
    </div>`;
  }

  private renderSaved() {
    return html`<div class="saved">
      ${this.saved.length > 0 ? html`<span class="list-note">${t("list.saved.label")}</span>` : nothing}
      ${repeat(
        this.saved,
        (f) => f.name,
        (f) =>
          html`<span class="chip chip-filter"
            ><button type="button" class="name" title=${f.query} @click=${() => this.applySaved(f)}>${f.name}</button
            ><button type="button" class="remove" aria-label=${t("list.saved.delete", { name: f.name })} ?disabled=${this.hold.on} @click=${() => void this.removeSaved(f)}>
              ×
            </button></span
          >`,
      )}
      ${this.naming
        ? html`<form @submit=${this.save}>
            <input name="name" maxlength="64" required placeholder=${t("list.saved.name")} aria-label=${t("list.saved.name")} />
            <button type="submit" class="s">${t("list.saved.store")}</button>
            <button type="button" class="plain s" @click=${() => (this.naming = false)}>${t("common.cancel")}</button>
          </form>`
        : this.filtered()
          ? html`<button type="button" class="s" @click=${() => (this.naming = true)}>${t("list.saved.save")}</button>`
          : nothing}
    </div>
    ${this.savedError ? html`<div class="list-error">${alert("error", this.savedError)}</div>` : nothing}`;
  }

  private renderAnswer(answer: ListAnswer<unknown>) {
    const items = answer.items ?? [];
    const pager = this.renderPager(answer, items.length);
    if (items.length === 0) {
      // A page can be empty and have an older one behind it.
      const more = (answer.next ?? "") !== "";
      const text =
        this.emptyLabel?.(answer) ??
        (more
          ? t("list.empty_more")
          : this.cursors.length > 1
            ? t("list.empty_older")
            : this.filtered()
              ? t("list.empty_filtered")
              : this.empty);
      return html`${more || this.cursors.length > 1 ? pager : nothing}
        <p>${text}</p>`;
    }
    return html`${pager}
      <div class="list-rows">${this.renderRows(items)}</div>
      ${pager}`;
  }

  private renderRows(items: unknown[]) {
    let group: string | undefined;
    // Keyed, so that what a row holds, its buttons and the focus on them, does
    // not pass to the item that moves into its place.
    return repeat(items, this.key, (item) => {
      const g = this.groupOf?.(item);
      const header = g !== undefined && g !== group ? html`<div class="list-group">${g}</div>` : nothing;
      group = g;
      return html`${header}${this.renderRow(item)}`;
    });
  }

  private renderRow(item: unknown) {
    if (this.renderDetail === undefined) {
      return html`<div class="list-row">${this.renderItem(item)}</div>`;
    }
    const open = this.open.has(this.key(item));
    return html`<div class="list-row expandable ${open ? "open" : ""}">
      <div
        class="list-line"
        role="button"
        tabindex="0"
        aria-expanded=${open ? "true" : "false"}
        @click=${() => this.toggleRow(item)}
        @keydown=${(e: KeyboardEvent) => {
          if (e.key === "Enter" || e.key === " ") {
            e.preventDefault();
            this.toggleRow(item);
          }
        }}
      >
        ${this.renderItem(item)}
      </div>
      ${open ? html`<div class="list-detail">${this.renderDetail(item)}</div>` : nothing}
    </div>`;
  }

  private renderPager(answer: ListAnswer<unknown>, shown: number) {
    const before = (this.cursors.length - 1) * this.limit;
    const from = shown > 0 ? before + 1 : 0;
    return html`<div class="list-pager">
      <span class="list-count">${this.countLabel?.(answer, shown) ?? t("list.count", { from, to: before + shown, total: answer.total })}</span>
      <span class="spacer"></span>
      <button type="button" class="plain" ?disabled=${this.loading || this.cursors.length <= 1} @click=${this.newer}>${t("list.newer")}</button>
      <button type="button" class="plain" ?disabled=${this.loading || (answer.next ?? "") === ""} @click=${this.older}>${t("list.older")}</button>
      <select aria-label=${t("list.page_size")} @change=${this.onLimit}>
        ${pageSizes.map((n) => html`<option value=${n} ?selected=${n === this.limit}>${t("list.per_page", { count: n })}</option>`)}
      </select>
    </div>`;
  }
}

customElements.define("airlock-list", AirlockList);

declare global {
  interface HTMLElementTagNameMap {
    "airlock-list": AirlockList;
  }
}

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html, nothing } from "lit";

import { alert, controls } from "../controls.js";
import { t, tn } from "../i18n/index.js";
import { getNamed, getNames, type NameItem } from "../rules/api.js";
import type { SelectorList } from "../rules/rule-text.js";

// The values of one selector list, picked by what Home Assistant calls
// them. The rule holds ids only; the picker shows each id with its name and
// the entities it would match, marks one Home Assistant no longer knows,
// and offers values by name as the owner types. Names are Home Assistant's
// text: Lit binds them as text, never as markup. It changes nothing itself:
// it tells the form the new list with an "ids-change" event.
export class AirlockNamePicker extends LitElement {
  static override properties = {
    kind: { type: String },
    ids: { attribute: false },
    label: { type: String },
    named: { state: true },
    offered: { state: true },
    more: { state: true },
    marked: { state: true },
    query: { state: true },
    failure: { state: true },
  };

  declare kind: SelectorList;
  declare ids: string[];
  declare label: string;
  declare named: Map<string, NameItem>;
  declare offered: NameItem[];
  // more is how many names that match were left out of the offered ones;
  // marked is the offered one the arrow keys went to, -1 for none.
  declare more: number;
  declare marked: number;
  declare query: string;
  declare failure: string;
  private timer: ReturnType<typeof setTimeout> | undefined;
  private asked = 0;

  constructor() {
    super();
    this.kind = "entities";
    this.ids = [];
    this.label = "";
    this.named = new Map();
    this.offered = [];
    this.more = 0;
    this.marked = -1;
    this.query = "";
    this.failure = "";
  }

  static override styles = [
    controls,
    css`
    :host {
      display: block;
    }
    .chips {
      display: flex;
      flex-wrap: wrap;
      gap: var(--ha-space-1, 4px);
      margin-bottom: var(--ha-space-1, 4px);
    }
    /* A chosen name is a chip (controls.ts) that may wrap: a long name
       and its identifier must stay readable in the form's column. */
    .chip {
      height: auto;
      min-height: 32px;
      padding: 0 0 0 var(--ha-space-2, 8px);
      white-space: normal;
      max-width: 100%;
      overflow-wrap: anywhere;
    }
    .chip.unknown {
      border-color: var(--error-color);
    }
    .id {
      font-family: var(--ha-font-family-code, monospace);
      color: var(--secondary-text-color);
      font-size: 12px;
    }
    /* The remove button is a small round icon inside the chip, its
       target kept at 32px. */
    .chip button {
      flex: none;
      width: 32px;
      min-height: 32px;
      padding: 0;
      border-radius: var(--ha-border-radius-pill);
      background-color: transparent;
      color: inherit;
    }
    .chip button:not(:disabled):hover {
      background-color: var(--ha-color-fill-neutral-quiet-hover);
    }
    input {
      width: 100%;
    }
    ul {
      list-style: none;
      margin: 4px 0 0;
      padding: 0;
      border: 1px solid var(--divider-color);
      border-radius: var(--ha-border-radius-md);
      max-height: 220px;
      overflow-y: auto;
    }
    /* An offer is a row of the list, not a button's pill: full width,
       square, the text's weight, a fill only under the pointer or focus. */
    li button {
      display: block;
      width: 100%;
      min-height: 0;
      text-align: left;
      border: 0;
      border-radius: 0;
      background-color: transparent;
      padding: 6px 8px;
      color: inherit;
      font: inherit;
    }
    ul li button:not(:disabled):hover,
    ul li button.marked,
    ul li button:focus {
      background-color: var(--ha-color-fill-neutral-quiet-hover);
    }
    .alert {
      margin-top: var(--ha-space-1, 4px);
    }
  `,
  ];

  override willUpdate(changed: Map<string, unknown>): void {
    // A picker reused for another list must not show the old list's names:
    // an area and a label may share an id.
    if (changed.has("kind") && changed.get("kind") !== undefined) {
      this.named = new Map();
      this.offer([], 0);
      this.query = "";
    }
  }

  override updated(changed: Map<string, unknown>): void {
    if (changed.has("ids") || changed.has("kind")) {
      void this.loadNamed();
    }
    if (changed.has("marked") && this.marked >= 0) {
      this.renderRoot.querySelector("button.marked")?.scrollIntoView({ block: "nearest" });
    }
  }

  override disconnectedCallback(): void {
    super.disconnectedCallback();
    clearTimeout(this.timer);
  }

  // loadNamed reads the names of the values the rule holds that the picker
  // does not know yet.
  private async loadNamed(): Promise<void> {
    const missing = this.ids.filter((id) => !this.named.has(id));
    if (missing.length === 0) {
      return;
    }
    try {
      const got = await getNamed(this.kind, missing);
      const next = new Map(this.named);
      for (const item of got.items) {
        next.set(item.id, item);
      }
      this.named = next;
      this.failure = "";
    } catch (err) {
      this.failure = err instanceof Error ? err.message : String(err);
    }
  }

  private type(e: Event): void {
    this.query = (e.target as HTMLInputElement).value;
    this.marked = -1;
    clearTimeout(this.timer);
    this.timer = setTimeout(() => void this.search(), 250);
  }

  private async search(): Promise<void> {
    const asked = ++this.asked;
    const q = this.query.trim();
    if (!q) {
      this.offer([], 0);
      return;
    }
    try {
      const got = await getNames(this.kind, q, 20);
      if (asked === this.asked) {
        this.offer(got.items.filter((i) => !this.ids.includes(i.id)), got.total - got.items.length);
        this.failure = "";
      }
    } catch (err) {
      if (asked === this.asked) {
        this.failure = err instanceof Error ? err.message : String(err);
      }
    }
  }

  private offer(items: NameItem[], more: number): void {
    this.offered = items;
    this.more = more;
    this.marked = -1;
  }

  private emit(ids: string[]): void {
    this.dispatchEvent(new CustomEvent<string[]>("ids-change", { detail: ids }));
  }

  private add(item: NameItem): void {
    this.named = new Map(this.named).set(item.id, item);
    this.query = "";
    this.offer([], 0);
    this.emit([...this.ids, item.id]);
  }

  // Enter takes the text as typed, as an id: a rule may name something Home
  // Assistant does not hold yet, which is then marked unknown. An offered
  // name is taken only where the owner went to it, by a click or with the
  // arrow keys: the first one offered need not be the one meant.
  private key(e: KeyboardEvent): void {
    if (e.key === "ArrowDown" || e.key === "ArrowUp") {
      e.preventDefault();
      this.marked = Math.max(-1, Math.min(this.offered.length - 1, this.marked + (e.key === "ArrowDown" ? 1 : -1)));
      return;
    }
    if (e.key !== "Enter") {
      return;
    }
    e.preventDefault();
    const marked = this.offered[this.marked];
    if (marked) {
      this.add(marked);
      return;
    }
    const id = this.query.trim();
    if (id && !this.ids.includes(id)) {
      this.query = "";
      this.offer([], 0);
      this.emit([...this.ids, id]);
    }
  }

  // counts says whether a value's number of entities means anything: an
  // external statistic is no entity, so its list shows none.
  private counts(): boolean {
    return this.kind !== "statistics";
  }

  // amount says what a selector holding only the value would match: its
  // entities, and an integration's external statistics where it has any.
  private amount(n: NameItem): string {
    const entities = tn("rules.form.count", n.count);
    return n.series ? `${entities} · ${tn("rules.form.series", n.series)}` : entities;
  }

  override render() {
    return html`
      ${this.ids.length > 0
        ? html`<div class="chips">
            ${this.ids.map((id) => {
              const n = this.named.get(id);
              const unknown = n !== undefined && !n.known;
              return html`<span class="chip ${unknown ? "unknown" : ""}">
                ${n?.name ? html`${n.name} <span class="id">${id}</span>` : html`<span class="id">${id}</span>`}
                ${unknown
                  ? html`<small>${t("rules.form.unknown")}</small>`
                  : n && this.counts()
                    ? html`<small>${this.amount(n)}</small>`
                    : nothing}
                <button
                  aria-label=${t("rules.form.remove", { id })}
                  @click=${() => this.emit(this.ids.filter((x) => x !== id))}
                >
                  ×
                </button>
              </span>`;
            })}
          </div>`
        : nothing}
      <input
        aria-label=${this.label}
        placeholder=${t("rules.form.search")}
        .value=${this.query}
        @input=${this.type}
        @keydown=${this.key}
        autocomplete="off"
        role="combobox"
        aria-expanded=${this.offered.length > 0 ? "true" : "false"}
        aria-controls="offered"
        aria-activedescendant=${this.marked >= 0 ? `offered-${this.marked}` : nothing}
      />
      ${this.offered.length > 0
        ? html`<ul id="offered" role="listbox" aria-label=${this.label}>
            ${this.offered.map(
              (item, i) =>
                html`<li role="none">
                  <button
                    id=${`offered-${i}`}
                    role="option"
                    aria-selected=${i === this.marked ? "true" : "false"}
                    class=${i === this.marked ? "marked" : ""}
                    @click=${() => this.add(item)}
                  >
                    ${item.name || item.id} ${item.name ? html`<span class="id">${item.id}</span>` : nothing}
                    ${this.counts() ? html`· ${this.amount(item)}` : nothing}
                  </button>
                </li>`,
            )}
          </ul>`
        : nothing}
      ${this.more > 0 ? html`<small>${tn("rules.form.more", this.more)}</small>` : nothing}
      ${this.failure ? alert("error", this.failure) : nothing}
    `;
  }
}

customElements.define("airlock-name-picker", AirlockNamePicker);

declare global {
  interface HTMLElementTagNameMap {
    "airlock-name-picker": AirlockNamePicker;
  }
}

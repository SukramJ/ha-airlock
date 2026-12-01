// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html, nothing } from "lit";

import { t } from "../i18n/index.js";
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
    query: { state: true },
    failure: { state: true },
  };

  declare kind: SelectorList;
  declare ids: string[];
  declare label: string;
  declare named: Map<string, NameItem>;
  declare offered: NameItem[];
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
    this.query = "";
    this.failure = "";
  }

  static override styles = css`
    :host {
      display: block;
    }
    .chips {
      display: flex;
      flex-wrap: wrap;
      gap: var(--ha-space-1, 4px);
      margin-bottom: var(--ha-space-1, 4px);
    }
    .chip {
      display: inline-flex;
      align-items: center;
      gap: 4px;
      border: 1px solid var(--divider-color);
      border-radius: 8px;
      padding: 2px 4px 2px 8px;
      font-size: var(--ha-font-size-s, 13px);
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
    .chip button {
      border: 0;
      background: none;
      cursor: pointer;
      min-width: 32px;
      min-height: 32px;
      color: inherit;
    }
    input {
      width: 100%;
      box-sizing: border-box;
      padding: 6px 8px;
      border: 1px solid var(--divider-color);
      border-radius: 8px;
      background: var(--card-background-color);
      color: var(--primary-text-color);
      font: inherit;
    }
    ul {
      list-style: none;
      margin: 4px 0 0;
      padding: 0;
      border: 1px solid var(--divider-color);
      border-radius: 8px;
      max-height: 220px;
      overflow-y: auto;
    }
    li button {
      display: block;
      width: 100%;
      text-align: left;
      border: 0;
      background: none;
      padding: 6px 8px;
      cursor: pointer;
      color: inherit;
      font: inherit;
    }
    li button:hover,
    li button:focus {
      background: var(--secondary-background-color);
    }
    .alert {
      color: var(--error-color);
      font-size: var(--ha-font-size-s, 13px);
    }
  `;

  // offeredFor is the query the offered values were read for: Enter takes
  // an offer only for the query as it stands.
  private offeredFor = "";

  override willUpdate(changed: Map<string, unknown>): void {
    // A picker reused for another list must not show the old list's names:
    // an area and a label may share an id.
    if (changed.has("kind") && changed.get("kind") !== undefined) {
      this.named = new Map();
      this.offered = [];
      this.offeredFor = "";
      this.query = "";
    }
  }

  override updated(changed: Map<string, unknown>): void {
    if (changed.has("ids") || changed.has("kind")) {
      void this.loadNamed();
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
    clearTimeout(this.timer);
    this.timer = setTimeout(() => void this.search(), 250);
  }

  private async search(): Promise<void> {
    const asked = ++this.asked;
    const q = this.query.trim();
    if (!q) {
      this.offered = [];
      return;
    }
    try {
      const got = await getNames(this.kind, q, 20);
      if (asked === this.asked) {
        this.offered = got.items.filter((i) => !this.ids.includes(i.id));
        this.offeredFor = q;
        this.failure = "";
      }
    } catch (err) {
      if (asked === this.asked) {
        this.failure = err instanceof Error ? err.message : String(err);
      }
    }
  }

  private emit(ids: string[]): void {
    this.dispatchEvent(new CustomEvent<string[]>("ids-change", { detail: ids }));
  }

  private add(item: NameItem): void {
    this.named = new Map(this.named).set(item.id, item);
    this.query = "";
    this.offered = [];
    this.emit([...this.ids, item.id]);
  }

  // A value typed and confirmed with Enter is taken as an id: a rule may
  // name something Home Assistant does not hold yet. It is marked unknown.
  private key(e: KeyboardEvent): void {
    if (e.key !== "Enter") {
      return;
    }
    e.preventDefault();
    const first = this.offeredFor === this.query.trim() ? this.offered[0] : undefined;
    if (first) {
      this.add(first);
      return;
    }
    const id = this.query.trim();
    if (id && !this.ids.includes(id)) {
      this.query = "";
      this.emit([...this.ids, id]);
    }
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
                  : n
                    ? html`<small>${t("rules.form.count", { count: n.count })}</small>`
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
      />
      ${this.offered.length > 0
        ? html`<ul>
            ${this.offered.map(
              (item) =>
                html`<li>
                  <button @click=${() => this.add(item)}>
                    ${item.name || item.id} ${item.name ? html`<span class="id">${item.id}</span>` : nothing}
                    · ${t("rules.form.count", { count: item.count })}
                  </button>
                </li>`,
            )}
          </ul>`
        : nothing}
      ${this.failure ? html`<div class="alert" role="alert">${this.failure}</div>` : nothing}
    `;
  }
}

customElements.define("airlock-name-picker", AirlockNamePicker);

declare global {
  interface HTMLElementTagNameMap {
    "airlock-name-picker": AirlockNamePicker;
  }
}

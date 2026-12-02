// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html, nothing } from "lit";

import {
  ApiError,
  getOpened,
  postAcknowledgeOpened,
  type OpenedItem,
  type OpenedList,
  type Opening,
  type WatchState,
} from "../api.js";
import { alert, controls } from "../controls.js";
import { formatTime, t, utcTitle } from "../i18n/index.js";
import { classLabel, effectLabel } from "../labels.js";
import { clientNames } from "./airlock-audit.js";

// set tells whether the server sent a time: Go's zero time stands for none.
function set(iso: string | undefined): iso is string {
  return iso !== undefined && iso !== "" && !iso.startsWith("0001-");
}

function time(iso: string) {
  return html`<span title=${utcTitle(iso)}>${formatTime(iso)}</span>`;
}

// The entities a change in Home Assistant's registries (a new entity, a
// move into an area, a label) opened to a client under the rules in force,
// each read afresh by the server, with the watch's state. A state other
// than watching is an alert: a change may have gone unseen, so the card
// never says "nothing opened" then. An acknowledgment names each entity
// with the hash it was shown with; the server refuses it when the entity
// changed again, and the card reads the list again. It reads the list
// again when the page's rulesHash moves, and when pending moves (the
// page's status poll).
export class AirlockOpened extends LitElement {
  static override properties = {
    list: { state: true },
    names: { state: true },
    error: { state: true },
    failure: { state: true },
    message: { state: true },
    busy: { state: true },
    rulesHash: { attribute: false },
    pending: { attribute: false },
  };

  // list is the last answer; undefined before the first.
  declare list: OpenedList | undefined;
  // names are the approved clients' names by id.
  declare names: Map<string, string>;
  // error is why the list could not be read; failure why the last
  // acknowledgment failed; message the answer to it.
  declare error: string;
  declare failure: string;
  declare message: string;
  // busy is set while an acknowledgment or a read is under way.
  declare busy: boolean;
  // rulesHash is the hash of the rules in force as the page last read it;
  // pending is the watch's count as the page's status last read it.
  declare rulesHash: string | undefined;
  declare pending: number | undefined;

  constructor() {
    super();
    this.list = undefined;
    this.names = new Map();
    this.error = "";
    this.failure = "";
    this.message = "";
    this.busy = false;
    this.rulesHash = undefined;
    this.pending = undefined;
  }

  static override styles = [
    controls,
    css`
      :host {
        display: block;
      }
      p {
        margin: 0 0 var(--ha-space-3);
      }
      section.item {
        border-left: 4px solid var(--warning-color);
        padding-left: var(--ha-space-3);
        margin-bottom: var(--ha-space-4);
      }
      .alert {
        margin-bottom: var(--ha-space-3);
      }
      .new {
        color: var(--warning-color);
        font-weight: bold;
      }
      small,
      .note {
        color: var(--secondary-text-color);
        font-size: var(--ha-font-size-s);
      }
      ul {
        margin: 0 0 var(--ha-space-2);
        padding-left: var(--ha-space-5);
      }
      code {
        font-size: var(--ha-font-size-s);
      }
      .top {
        display: flex;
        gap: var(--ha-space-2);
        flex-wrap: wrap;
        margin-bottom: var(--ha-space-3);
      }
    `,
  ];

  override connectedCallback(): void {
    super.connectedCallback();
    void clientNames().then((names) => (this.names = names));
    void this.load();
  }

  // The first value the page sets of either finds the list already
  // loading; only a later one reads it again.
  override updated(changed: Map<string, unknown>): void {
    if (
      (changed.has("rulesHash") && changed.get("rulesHash") !== undefined) ||
      (changed.has("pending") && changed.get("pending") !== undefined)
    ) {
      void this.load();
    }
  }

  private async load(): Promise<void> {
    try {
      this.list = await getOpened();
      this.error = "";
    } catch (err) {
      this.error = err instanceof Error ? err.message : String(err);
    }
  }

  private clientLabel(id: string): string {
    const known = this.names.get(id);
    return known ? `${known} (${id})` : id;
  }

  private async acknowledge(items: OpenedItem[]): Promise<void> {
    if (this.busy || items.length === 0) {
      return;
    }
    this.busy = true;
    try {
      const answer = await postAcknowledgeOpened(items.map((it) => ({ entity_id: it.entity_id, hash: it.hash })));
      this.message = t("opened.done", { count: answer.acknowledged });
      this.failure = "";
    } catch (err) {
      this.message = "";
      this.failure = err instanceof Error ? err.message : String(err);
      if (!(err instanceof ApiError)) {
        // A failure of the connection leaves the list as shown.
        return;
      }
    } finally {
      this.busy = false;
    }
    // The answer, success or refusal (an entity changed again), is read
    // against the list as it is now.
    await this.load();
  }

  override render() {
    const items = this.list?.items ?? [];
    return html`
      <div class="top">
        <button ?disabled=${this.busy} @click=${() => void this.load()}>${t("opened.load")}</button>
        ${items.length > 0
          ? html`<button ?disabled=${this.busy} @click=${() => void this.acknowledge(items)}>
              ${t("opened.acknowledge_all")}
            </button>`
          : nothing}
      </div>
      ${this.error ? alert("error", this.error) : nothing}
      ${this.failure ? alert("error", this.failure) : nothing}
      ${this.message ? alert("success", this.message) : nothing}
      <p class="note">${t("opened.note")}</p>
      ${this.list ? this.renderWatch(this.list.watch, items.length) : nothing}
      ${items.map((it) => this.renderItem(it))}
    `;
  }

  // renderWatch says what the list can be trusted for: only a watch that
  // is watching may say that nothing was opened.
  private renderWatch(w: WatchState, count: number) {
    switch (w.state) {
      case "watching":
        if (count > 0) {
          return nothing;
        }
        return html`<p>
          ${set(w.since)
            ? html`${t("opened.empty_since")} ${time(w.since)}`
            : t("opened.empty")}
        </p>`;
      case "behind":
        return alert(
          "warning",
          html`${t("opened.state.behind")}${set(w.behind_since) ? html` ${t("opened.since")} ${time(w.behind_since)}` : nothing}${w.error
            ? html`<br /><small>${w.error}</small>`
            : nothing}`,
          t("opened.state.title"),
        );
      case "unreadable":
        return alert(
          "error",
          html`${t("opened.state.unreadable")}${w.error ? html`<br /><small>${w.error}</small>` : nothing}`,
          t("opened.state.title"),
        );
      default:
        return alert("info", t("opened.state.starting"), t("opened.state.title"));
    }
  }

  private renderItem(it: OpenedItem) {
    return html`<section class="item">
      <p>
        <code>${it.entity_id}</code>${it.name ? html` <strong>${it.name}</strong>` : nothing}
        ${it.new ? html` <span class="new">${t("opened.new")}</span>` : nothing}
        ${it.area_name || it.area
          ? html`<br /><small>${t("common.label.area")}: ${it.area_name || it.area}</small>`
          : nothing}
      </p>
      <ul>
        ${(it.openings ?? []).map((o) => this.renderOpening(o))}
      </ul>
      <button ?disabled=${this.busy} @click=${() => void this.acknowledge([it])}>${t("opened.acknowledge")}</button>
    </section>`;
  }

  private renderOpening(o: Opening) {
    const rules = o.rules ?? [];
    return html`<li>
      ${this.clientLabel(o.client)} · ${t("common.label.profile")}: ${o.profile} · ${classLabel(o.class)}:
      ${effectLabel(o.before)} → <strong>${effectLabel(o.now)}</strong>
      ${rules.length > 0 ? html`<br /><small>${t("opened.rules", { rules: rules.join(", ") })}</small>` : nothing}
    </li>`;
  }
}

customElements.define("airlock-opened", AirlockOpened);

declare global {
  interface HTMLElementTagNameMap {
    "airlock-opened": AirlockOpened;
  }
}

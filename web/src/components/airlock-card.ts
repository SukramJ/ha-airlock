// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html } from "lit";

// A card in the frontend's shape: radius 12 px, a 1 px border in the
// divider colour, no shadow (frontend src/components/ha-card.ts:10-27 at
// 9dd88a24); its header 24 px at weight 400 (ha-card.ts:12-22,43-50 at
// baa067c). A collapsible card starts closed and opens on its header;
// its content is in the page while closed, so a list inside it loads with
// the page and is there when the card is opened.
export class AirlockCard extends LitElement {
  static override properties = { header: {}, collapsible: { type: Boolean } };

  declare header: string;
  declare collapsible: boolean;

  constructor() {
    super();
    this.header = "";
    this.collapsible = false;
  }

  static override styles = css`
    :host {
      display: block;
      background: var(--card-background-color);
      color: var(--primary-text-color);
      border: 1px solid var(--divider-color);
      border-radius: var(--ha-card-border-radius);
    }
    h3 {
      margin: 0;
      padding: var(--ha-space-4) var(--ha-space-4) 0;
      font-size: 24px;
      font-weight: 400;
    }
    .content {
      padding: var(--ha-space-4);
    }
    summary {
      cursor: pointer;
      padding: var(--ha-space-4);
    }
    summary h3 {
      display: inline;
      padding: 0;
    }
    details[open] > summary {
      padding-bottom: 0;
    }
  `;

  override render() {
    if (this.collapsible) {
      return html`<details>
        <summary><h3>${this.header}</h3></summary>
        <div class="content"><slot></slot></div>
      </details>`;
    }
    return html`${this.header ? html`<h3>${this.header}</h3>` : null}
      <div class="content"><slot></slot></div>`;
  }
}

customElements.define("airlock-card", AirlockCard);

declare global {
  interface HTMLElementTagNameMap {
    "airlock-card": AirlockCard;
  }
}

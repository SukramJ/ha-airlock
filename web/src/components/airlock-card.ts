// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html } from "lit";

// A card in the frontend's shape: radius 12 px, a 1 px border in the
// divider colour, no shadow (frontend src/components/ha-card.ts:10-27 at
// 9dd88a24).
export class AirlockCard extends LitElement {
  static override properties = { header: {} };

  declare header: string;

  constructor() {
    super();
    this.header = "";
  }

  static override styles = css`
    :host {
      display: block;
      background: var(--card-background-color);
      color: var(--primary-text-color);
      border: 1px solid var(--divider-color);
      border-radius: var(--ha-card-border-radius);
    }
    h2 {
      margin: 0;
      padding: var(--ha-space-4) var(--ha-space-4) 0;
      font-size: var(--ha-font-size-xl);
      font-weight: 400;
    }
    .content {
      padding: var(--ha-space-4);
    }
  `;

  override render() {
    return html`${this.header ? html`<h2>${this.header}</h2>` : null}
      <div class="content"><slot></slot></div>`;
  }
}

customElements.define("airlock-card", AirlockCard);

declare global {
  interface HTMLElementTagNameMap {
    "airlock-card": AirlockCard;
  }
}

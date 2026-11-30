// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { css, html, nothing } from "lit";

import { stopText, type Cell } from "../api.js";
import { t } from "../i18n/index.js";

// How a decision is drawn wherever the page shows one: the effect as a chip,
// the markers for no rule and a raise, then the stop or the deciding rules.
export const cellStyles = css`
  .chip {
    display: inline-block;
    padding: 0 var(--ha-space-2);
    border-radius: 10px;
    color: #ffffff;
    font-weight: var(--ha-font-weight-medium);
  }
  .chip.allow {
    background: var(--success-color);
  }
  .chip.ask {
    background: var(--warning-color);
    color: #141414;
  }
  .chip.deny {
    background: var(--error-color);
  }
  .marker {
    display: inline-block;
    margin-left: var(--ha-space-1);
    padding: 0 var(--ha-space-1);
    border: 1px solid var(--divider-color);
    border-radius: 4px;
    color: var(--secondary-text-color);
  }
  .rules {
    display: block;
    color: var(--secondary-text-color);
  }
`;

// An effect the server did not name is shown as it came, with no colour:
// the page does not guess what it means. A decision taken before the rules
// were asked has no effect; its stop says why.
export function renderCell(cell: Cell) {
  const known = cell.effect === "allow" || cell.effect === "ask" || cell.effect === "deny";
  const rules = cell.rules ?? [];
  return html`${cell.effect
      ? html`<span class="chip ${known ? cell.effect : ""}">${cell.effect}</span>`
      : nothing}${cell.no_match ? html`<span class="marker">${t("cell.no_rule")}</span>` : nothing}${cell.raised
      ? html`<span class="marker">${t("cell.raised")}</span>`
      : nothing}
    ${cell.stop
      ? html`<span class="rules">${t("cell.stop", { stop: stopText(cell.stop) })}</span>`
      : rules.length > 0
        ? html`<span class="rules">${rules.join(", ")}</span>`
        : nothing}`;
}

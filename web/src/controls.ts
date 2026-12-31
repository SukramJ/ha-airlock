// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// The page's controls in Home Assistant's look, on native elements: one
// stylesheet every view adopts, so a button is written once. The values
// are the frontend's at baa067c, through the tokens of theme.ts; the
// components they come from are cited at each block. Native elements keep
// form submission, focus and the browser's accessibility; nothing here is
// a custom element.
//
// Buttons (src/components/ha-button.ts):
//   - <button>                  filled neutral, every other action;
//   - <button class="accent">   the view's one main action (accent brand);
//   - <button class="danger">   an action that stops, removes or loosens
//                               (accent danger), also the second press of
//                               a two-press confirm;
//   - <button class="plain">    cancel and secondary actions;
//   - class "s" on any of them  32px instead of 40px, for rows of chips.
// A switch is <input type="checkbox" role="switch">; a plain checkbox
// keeps the browser's box in the primary colour.

import { css, html, nothing } from "lit";

import { alertIcon, type AlertType } from "./icons.js";

export const controls = css`
  /* ha-button.ts:59-78: 40px, pill radius, 16px inline padding, weight
     500, 14px, a 150ms background transition. */
  button {
    box-sizing: border-box;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: var(--ha-space-2);
    min-height: 40px;
    padding: 0 var(--ha-space-4);
    border: 1px solid transparent;
    border-radius: var(--ha-border-radius-pill);
    font: inherit;
    font-size: var(--ha-font-size-m);
    font-weight: var(--ha-font-weight-medium);
    line-height: 1;
    color: var(--ha-color-on-neutral-normal);
    background-color: var(--ha-color-fill-neutral-normal-resting);
    cursor: pointer;
    transition: background-color var(--ha-animation-duration-fast) ease-out;
    -webkit-tap-highlight-color: transparent;
  }
  /* :98-105: size s, 32px with 12px padding. */
  button.s {
    min-height: 32px;
    padding: 0 var(--ha-space-3);
  }
  /* :220-246: hover, the filled disabled state. */
  @media (hover: hover) {
    button:not(:disabled):hover {
      background-color: var(--ha-color-fill-neutral-normal-hover);
    }
    button.accent:not(:disabled):hover {
      background-color: var(--airlock-accent-fill-hover);
    }
    button.danger:not(:disabled):hover {
      background-color: var(--ha-color-fill-danger-loud-hover);
    }
  }
  button:disabled {
    cursor: default;
    color: var(--ha-color-on-disabled-normal);
    background-color: var(--ha-color-fill-disabled-normal-resting);
  }
  /* :252-265: accent, white on the loud fill (the brand fill is the
     page's own, theme.ts). */
  button.accent {
    color: var(--ha-color-on-primary-loud);
    background-color: var(--airlock-accent-fill);
  }
  button.danger {
    color: var(--ha-color-on-danger-loud);
    background-color: var(--ha-color-fill-danger-loud-resting);
  }
  button.accent:disabled,
  button.danger:disabled {
    color: var(--ha-color-on-disabled-loud);
    background-color: var(--ha-color-fill-disabled-loud-resting);
  }
  /* :205-232: plain, no fill, also under the pointer. */
  button.plain {
    background-color: transparent;
  }
  button.plain:disabled {
    color: var(--ha-color-on-disabled-quiet);
    background-color: transparent;
  }

  /* input/ha-input.ts:497-506,561-570, the outlined form: 1px quiet
     border, card background, radius 8px, 8px inline padding; a normal
     border under the pointer, the primary colour with focus, the form's
     disabled fill. Its 32px is raised to the button's 40px, so a field and
     a button in one row line up. */
  input:not([type="checkbox"]):not([type="radio"]),
  select,
  textarea {
    box-sizing: border-box;
    font: inherit;
    font-size: var(--ha-font-size-m);
    color: var(--primary-text-color);
    background-color: var(--card-background-color);
    border: 1px solid var(--ha-color-border-neutral-quiet);
    border-radius: var(--ha-border-radius-md);
    transition: border-color var(--ha-animation-duration-fast) ease-in-out;
  }
  input:not([type="checkbox"]):not([type="radio"]),
  select {
    min-height: 40px;
    padding: 0 var(--ha-space-2);
  }
  textarea {
    padding: var(--ha-space-2) var(--ha-space-3);
    font-family: var(--ha-font-family-code);
    font-size: var(--ha-font-size-s);
  }
  input:not([type="checkbox"]):not([type="radio"]):hover,
  select:hover,
  textarea:hover {
    border-color: var(--ha-color-border-neutral-normal);
  }
  input:not([type="checkbox"]):not([type="radio"]):focus,
  select:focus,
  textarea:focus {
    border-color: var(--primary-color);
    outline: none;
  }
  input:disabled,
  select:disabled,
  textarea:disabled {
    color: var(--ha-color-text-disabled);
    background-color: var(--ha-color-form-background-disabled);
  }
  input[type="checkbox"]:not([role="switch"]),
  input[type="radio"] {
    accent-color: var(--primary-color);
  }

  /* ha-switch.ts:79-89,115-202,227: a 48 by 24 track, an 18px thumb; off is
     the quiet disabled fill with a neutral border and thumb, on the normal
     primary fill with a loud primary border and thumb. The thumb is drawn
     as the track's background, so the native checkbox stays the control.
     Disabled, the track is dimmed to 0.3. */
  input[type="checkbox"][role="switch"] {
    appearance: none;
    box-sizing: border-box;
    flex: none;
    width: 48px;
    height: 24px;
    margin: 0;
    border: 1px solid var(--ha-color-border-neutral-normal);
    border-radius: var(--ha-border-radius-pill);
    background-color: var(--ha-color-fill-disabled-quiet-resting);
    background-image: radial-gradient(circle, var(--ha-color-on-neutral-normal) 8.5px, transparent 9px);
    background-size: 22px 22px;
    background-repeat: no-repeat;
    background-position: left center;
    cursor: pointer;
    transition:
      background-position var(--ha-animation-duration-fast) ease-out,
      background-color var(--ha-animation-duration-fast) ease-out;
  }
  input[type="checkbox"][role="switch"]:not(:disabled):hover {
    background-color: var(--ha-color-fill-disabled-quiet-hover);
  }
  input[type="checkbox"][role="switch"]:checked {
    border-color: var(--ha-color-border-primary-loud);
    background-color: var(--ha-color-fill-primary-normal-resting);
    background-image: radial-gradient(circle, var(--ha-color-on-primary-normal) 8.5px, transparent 9px);
    background-position: right center;
  }
  input[type="checkbox"][role="switch"]:checked:not(:disabled):hover {
    background-color: var(--ha-color-fill-primary-normal-hover);
  }
  input[type="checkbox"][role="switch"]:disabled {
    cursor: default;
    opacity: 0.3;
  }

  button:focus-visible,
  input:focus-visible,
  select:focus-visible,
  textarea:focus-visible,
  a:focus-visible {
    outline: 2px solid var(--ha-color-focus);
    outline-offset: 2px;
  }

  /* ha-alert.ts:93-175: 8px padding, a 12 % tint of the type's colour,
     radius 4px, a 24px icon in the colour, a bold title. */
  .alert {
    display: flex;
    gap: var(--ha-space-2);
    align-items: flex-start;
    padding: var(--ha-space-2);
    border-radius: var(--ha-border-radius-sm);
    color: var(--primary-text-color);
    background-color: color-mix(in srgb, var(--alert-color) 12%, transparent);
    overflow-wrap: anywhere;
    line-height: normal;
    --alert-color: var(--error-color);
  }
  .alert.info {
    --alert-color: var(--info-color);
  }
  .alert.warning {
    --alert-color: var(--warning-color);
  }
  .alert.success {
    --alert-color: var(--success-color);
  }
  .alert > .icon {
    flex: none;
    width: 24px;
    height: 24px;
    color: var(--alert-color);
  }
  .alert > .body {
    flex: 1;
    min-width: 0;
    align-self: center;
  }
  .alert .title {
    font-weight: var(--ha-font-weight-bold);
  }
  .alert a {
    color: var(--primary-color);
  }

  /* ha-label.ts:75-90,122,133-138: 32px, radius 16px, 16px padding, 12px
     at weight 500, a 1px outline, no wrap; dense is 20px with radius 8px
     and 12px padding. */
  .chip {
    box-sizing: border-box;
    display: inline-flex;
    align-items: center;
    gap: var(--ha-space-1);
    height: 32px;
    padding: 0 var(--ha-space-4);
    border: 1px solid var(--outline-color);
    border-radius: var(--ha-border-radius-xl);
    font-size: var(--ha-font-size-s);
    font-weight: var(--ha-font-weight-medium);
    white-space: nowrap;
    color: var(--primary-text-color);
  }
  .chip.dense {
    height: 20px;
    padding: 0 var(--ha-space-3);
    border-radius: var(--ha-border-radius-md);
  }

  /* data-table/ha-data-table.ts:1647-1649,1677,1708,1956-1958: rows 52px,
     the header 56px, 14px text, the header 12px at weight 500. */
  table {
    border-collapse: collapse;
    width: 100%;
    font-size: var(--ha-font-size-m);
  }
  /* A value as it is: its runs of spaces are seen, and it does not turn
     what stands beside it. */
  code {
    white-space: pre-wrap;
    unicode-bidi: isolate;
  }
  th,
  td {
    text-align: left;
    vertical-align: middle;
    padding: var(--ha-space-2) var(--ha-space-3);
    border-bottom: 1px solid var(--divider-color);
    overflow-wrap: anywhere;
  }
  th {
    height: 56px;
    box-sizing: border-box;
    font-size: var(--ha-font-size-s);
    font-weight: var(--ha-font-weight-medium);
    color: var(--secondary-text-color);
  }
  td {
    height: 52px;
    box-sizing: border-box;
  }
`;

// alert draws a message of type with the type's icon; title, when given,
// goes above it in bold. role="alert" is kept for an error or a warning
// only, so that a note is not read out as if it went wrong.
export function alert(type: AlertType, body: unknown, title?: unknown) {
  return html`<div class="alert ${type}" role=${type === "error" || type === "warning" ? "alert" : "status"}>
    ${alertIcon(type)}
    <div class="body">${title ? html`<div class="title">${title}</div>` : nothing}${body}</div>
  </div>`;
}

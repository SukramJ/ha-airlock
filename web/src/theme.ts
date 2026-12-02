// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Home Assistant's theme does not reach an Ingress page: "CSS variables
// don't cross the iframe boundary" (frontend
// src/panels/app/ha-panel-app.ts:559-560 at baa067c). The page uses the
// frontend's token names with the default values copied at that commit:
//
//   - the palette from src/resources/theme/color/core.globals.ts:11-82;
//   - the semantic tokens from color/semantic.globals.ts, light :8-180 and
//     dark :182-333, only those the page draws with;
//   - the older names (--primary-color and its kin) from
//     color/color.globals.ts, light :8-48 and dark :341-350;
//   - spacing, radii and type from core.globals.ts and
//     typography.globals.ts.
//
// A pin bump re-reads these files; a value here that differs from the pin
// is a divergence and says so where it is made.
//
// The scheme follows the browser (prefers-color-scheme, which the frontend
// itself reads: src/state/themes-mixin.ts:25) unless the administrator chose
// one: the server writes the choice into the shell as
// <html data-appearance="light|dark">, and the page sets it when it changes.

import { css } from "lit";

// palette is core.globals.ts:11-82, the hues the page uses.
const palette = css`
  --ha-color-white: #ffffff;
  --ha-color-black: #000000;
  --ha-color-primary-05: #001721;
  --ha-color-primary-10: #002e3e;
  --ha-color-primary-20: #004156;
  --ha-color-primary-30: #006787;
  --ha-color-primary-40: #009ac7;
  --ha-color-primary-50: #18bcf2;
  --ha-color-primary-60: #37c8fd;
  --ha-color-primary-70: #7bd4fb;
  --ha-color-primary-80: #b9e6fc;
  --ha-color-primary-90: #dff3fc;
  --ha-color-primary-95: #eff9fe;
  --ha-color-neutral-05: #141414;
  --ha-color-neutral-10: #202020;
  --ha-color-neutral-20: #363636;
  --ha-color-neutral-30: #4a4a4a;
  --ha-color-neutral-40: #5e5e5e;
  --ha-color-neutral-50: #7a7a7a;
  --ha-color-neutral-60: #989898;
  --ha-color-neutral-70: #b1b1b1;
  --ha-color-neutral-80: #cccccc;
  --ha-color-neutral-90: #e6e6e6;
  --ha-color-neutral-95: #f3f3f3;
  --ha-color-red-05: #2a040b;
  --ha-color-red-10: #3e0913;
  --ha-color-red-20: #631323;
  --ha-color-red-30: #8a132c;
  --ha-color-red-40: #b30532;
  --ha-color-red-50: #dc3146;
  --ha-color-red-60: #f3676c;
  --ha-color-red-70: #fd8f90;
  --ha-color-red-80: #ffb8b6;
  --ha-color-red-90: #ffdedc;
  --ha-color-red-95: #fff0ef;
`;

// light is semantic.globals.ts:8-180 and color.globals.ts:8-48.
const light = css`
  --ha-color-focus: var(--ha-color-neutral-60);
  --ha-color-text-primary: var(--ha-color-neutral-05);
  --ha-color-text-secondary: var(--ha-color-neutral-40);
  --ha-color-text-disabled: var(--ha-color-neutral-60);
  --ha-color-border-primary-loud: var(--ha-color-primary-40);
  --ha-color-border-neutral-quiet: var(--ha-color-neutral-90);
  --ha-color-border-neutral-normal: var(--ha-color-neutral-60);
  --ha-color-border-neutral-loud: var(--ha-color-neutral-40);
  --ha-color-border-danger-loud: var(--ha-color-red-40);
  --ha-color-fill-primary-normal-resting: var(--ha-color-primary-90);
  --ha-color-fill-primary-normal-hover: var(--ha-color-primary-80);
  --ha-color-fill-neutral-quiet-resting: var(--ha-color-neutral-95);
  --ha-color-fill-neutral-quiet-hover: var(--ha-color-neutral-90);
  --ha-color-fill-neutral-normal-resting: var(--ha-color-neutral-90);
  --ha-color-fill-neutral-normal-hover: var(--ha-color-neutral-80);
  --ha-color-fill-disabled-quiet-resting: var(--ha-color-neutral-95);
  --ha-color-fill-disabled-quiet-hover: var(--ha-color-neutral-90);
  --ha-color-fill-disabled-normal-resting: var(--ha-color-neutral-95);
  --ha-color-fill-disabled-loud-resting: var(--ha-color-neutral-80);
  --ha-color-fill-danger-quiet-resting: var(--ha-color-red-95);
  --ha-color-fill-danger-loud-resting: var(--ha-color-red-50);
  --ha-color-fill-danger-loud-hover: var(--ha-color-red-40);
  --ha-color-on-primary-normal: var(--ha-color-primary-40);
  --ha-color-on-primary-loud: var(--ha-color-white);
  --ha-color-on-neutral-quiet: var(--ha-color-neutral-50);
  --ha-color-on-neutral-normal: var(--ha-color-neutral-40);
  --ha-color-on-disabled-quiet: var(--ha-color-neutral-80);
  --ha-color-on-disabled-normal: var(--ha-color-neutral-70);
  --ha-color-on-disabled-loud: var(--ha-color-neutral-95);
  --ha-color-on-danger-normal: var(--ha-color-red-40);
  --ha-color-on-danger-loud: var(--ha-color-white);
  --ha-color-form-background-disabled: var(--ha-color-neutral-80);

  --primary-color: var(--ha-color-primary-40);
  --primary-text-color: var(--ha-color-text-primary);
  --secondary-text-color: var(--ha-color-text-secondary);
  --disabled-text-color: #bdbdbd;
  --divider-color: rgba(0, 0, 0, 0.12);
  --outline-color: rgba(0, 0, 0, 0.12);
  --error-color: #db4437;
  --warning-color: #ffa600;
  --success-color: #43a047;
  --info-color: #039be5;
  --card-background-color: #ffffff;
  --primary-background-color: #fafafa;
  --secondary-background-color: #e5e5e5;
`;

// dark is semantic.globals.ts:182-333 and color.globals.ts:341-351, the
// same names as light; what the frontend leaves unchanged in the dark
// (the focus ring, disabled text, the loud primary border, on-primary-loud,
// --primary-color and the four status colours) keeps its light value.
const dark = css`
  --ha-color-text-primary: var(--ha-color-white);
  --ha-color-text-secondary: var(--ha-color-neutral-80);
  --ha-color-border-neutral-quiet: var(--ha-color-neutral-40);
  --ha-color-border-neutral-normal: var(--ha-color-neutral-50);
  --ha-color-border-neutral-loud: var(--ha-color-neutral-70);
  --ha-color-border-danger-loud: var(--ha-color-red-50);
  --ha-color-fill-primary-normal-resting: var(--ha-color-primary-10);
  --ha-color-fill-primary-normal-hover: var(--ha-color-primary-20);
  --ha-color-fill-neutral-quiet-resting: var(--ha-color-neutral-05);
  --ha-color-fill-neutral-quiet-hover: var(--ha-color-neutral-10);
  --ha-color-fill-neutral-normal-resting: var(--ha-color-neutral-10);
  --ha-color-fill-neutral-normal-hover: var(--ha-color-neutral-20);
  --ha-color-fill-disabled-quiet-resting: var(--ha-color-neutral-10);
  --ha-color-fill-disabled-quiet-hover: var(--ha-color-neutral-20);
  --ha-color-fill-disabled-normal-resting: var(--ha-color-neutral-20);
  --ha-color-fill-disabled-loud-resting: var(--ha-color-neutral-30);
  --ha-color-fill-danger-quiet-resting: var(--ha-color-red-05);
  --ha-color-fill-danger-loud-resting: var(--ha-color-red-40);
  --ha-color-fill-danger-loud-hover: var(--ha-color-red-30);
  --ha-color-on-primary-normal: var(--ha-color-primary-60);
  --ha-color-on-neutral-quiet: var(--ha-color-neutral-70);
  --ha-color-on-neutral-normal: var(--ha-color-neutral-60);
  --ha-color-on-disabled-quiet: var(--ha-color-neutral-40);
  --ha-color-on-disabled-normal: var(--ha-color-neutral-50);
  --ha-color-on-disabled-loud: var(--ha-color-neutral-50);
  --ha-color-on-danger-normal: var(--ha-color-red-60);
  --ha-color-form-background-disabled: var(--ha-color-neutral-20);

  --primary-background-color: #111111;
  --card-background-color: #1c1c1c;
  --secondary-background-color: #282828;
  --primary-text-color: #e1e1e1;
  --secondary-text-color: #9b9b9b;
  --disabled-text-color: #6f6f6f;
  --divider-color: rgba(225, 225, 225, 0.12);
  --outline-color: rgba(225, 225, 225, 0.12);
`;

// The page's own tokens. The main action's fill departs from the frontend:
// ha-button's accent brand is white on fill-primary-loud, primary-40
// (src/components/ha-button.ts:252-257; color/semantic.globals.ts:57-59,
// unchanged in the dark), which measures 3.3:1 and fails the 4.5:1 text contrast. The page fills it
// with primary-30, the frontend's own hover value (6.4:1), and darkens the
// hover one step further, in both schemes.
const own = css`
  --airlock-accent-fill: var(--ha-color-primary-30);
  --airlock-accent-fill-hover: var(--ha-color-primary-20);
`;

// shape is core.globals.ts and typography.globals.ts at the pin. The
// frontend multiplies its font sizes by --ha-font-size-scale, 1 by default
// (typography.globals.ts:11-16); the page has no scale and uses the
// default sizes.
const shape = css`
  --ha-space-1: 4px;
  --ha-space-2: 8px;
  --ha-space-3: 12px;
  --ha-space-4: 16px;
  --ha-space-5: 20px;
  --ha-space-6: 24px;
  --ha-space-10: 40px;
  --ha-border-radius-sm: 4px;
  --ha-border-radius-md: 8px;
  --ha-border-radius-lg: 12px;
  --ha-border-radius-xl: 16px;
  --ha-border-radius-pill: 9999px;
  --ha-card-border-radius: var(--ha-border-radius-lg);
  --ha-animation-duration-fast: 150ms;
  --ha-font-family-body: Roboto, Noto, sans-serif;
  --ha-font-family-code: monospace;
  --ha-font-size-s: 12px;
  --ha-font-size-m: 14px;
  --ha-font-size-l: 16px;
  --ha-font-size-xl: 20px;
  --ha-font-weight-medium: 500;
  --ha-font-weight-bold: 700;
`;

// theme is adopted by the document (main.ts), so every shadow root
// inherits the tokens from the root element. No margin, and the page's
// colours where the application does not paint. Adopted from script,
// because the page's policy allows no inline style.
export const theme = css`
  html {
    color-scheme: light;
    ${palette}
    ${shape}
    ${light}
    ${own}
  }
  html[data-appearance="dark"] {
    color-scheme: dark;
    ${dark}
  }
  @media (prefers-color-scheme: dark) {
    html:not([data-appearance="light"]) {
      color-scheme: dark;
      ${dark}
    }
  }
  @media (prefers-reduced-motion: reduce) {
    html {
      --ha-animation-duration-fast: 1ms;
    }
  }
  body {
    margin: 0;
    background: var(--primary-background-color);
  }
`;

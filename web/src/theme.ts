// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Home Assistant's theme does not reach an Ingress page: "CSS variables
// don't cross the iframe boundary" (frontend
// src/panels/app/ha-panel-app.ts:559-560 at 9dd88a24). The page uses the
// frontend's token names with the default values copied from
// src/resources/theme/color/color.globals.ts (light :8-48, dark :343-350)
// and core.globals.ts at that commit, and follows prefers-color-scheme,
// which is the frontend's own fallback (src/state/themes-mixin.ts:115-116).

import { css } from "lit";

export const tokens = css`
  :host {
    --primary-color: #009ac7;
    --primary-background-color: #fafafa;
    --card-background-color: #ffffff;
    --secondary-background-color: #e5e5e5;
    --primary-text-color: #141414;
    --secondary-text-color: #5e5e5e;
    --divider-color: rgba(0, 0, 0, 0.12);
    --error-color: #db4437;
    --warning-color: #ffa600;
    --success-color: #43a047;
    --info-color: #039be5;
    --ha-space-1: 4px;
    --ha-space-2: 8px;
    --ha-space-3: 12px;
    --ha-space-4: 16px;
    --ha-space-6: 24px;
    --ha-font-family-body: Roboto, Noto, sans-serif;
    --ha-font-size-s: 12px;
    --ha-font-size-m: 14px;
    --ha-font-size-l: 16px;
    --ha-font-size-xl: 20px;
    --ha-font-weight-medium: 500;
    --ha-card-border-radius: 12px;
  }
  @media (prefers-color-scheme: dark) {
    :host {
      --primary-background-color: #111111;
      --card-background-color: #1c1c1c;
      --secondary-background-color: #282828;
      --primary-text-color: #e1e1e1;
      --secondary-text-color: #9b9b9b;
      --divider-color: rgba(225, 225, 225, 0.12);
    }
  }
`;

// The document around the application: no margin, and the page's colours
// where the application does not paint. Adopted from script, because the
// page's policy allows no inline style.
export const documentStyles = css`
  html {
    color-scheme: light dark;
  }
  body {
    margin: 0;
    background: #fafafa;
  }
  @media (prefers-color-scheme: dark) {
    body {
      background: #111111;
    }
  }
`;

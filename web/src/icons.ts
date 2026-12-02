// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// The icons of the page's alerts: the Material Design Icons the frontend's
// ha-alert draws (src/components/ha-alert.ts:18-23 at baa067c), copied
// as path strings from @mdi/js 7.4.47 (mdi.js), the version the frontend
// pins (package.json:76). Pictogrammers Free License: the icons are
// Apache-2.0; the licence travels in THIRD-PARTY-NOTICES.md. Copied, not
// installed: four strings do not warrant a package.

import { html } from "lit";

/*! Material Design Icons 7.4.47 (@mdi/js): information-outline,
 * alert-outline, alert-circle-outline, checkbox-marked-circle-outline.
 * Pictogrammers Free License, icons Apache-2.0. https://pictogrammers.com */

export type AlertType = "info" | "warning" | "error" | "success";

// paths are mdiInformationOutline, mdiAlertOutline, mdiAlertCircleOutline
// and mdiCheckboxMarkedCircleOutline (mdi.js:3979, :205, :196, :1681).
const paths: Record<AlertType, string> = {
  info: "M11,9H13V7H11M12,20C7.59,20 4,16.41 4,12C4,7.59 7.59,4 12,4C16.41,4 20,7.59 20,12C20,16.41 16.41,20 12,20M12,2A10,10 0 0,0 2,12A10,10 0 0,0 12,22A10,10 0 0,0 22,12A10,10 0 0,0 12,2M11,17H13V11H11V17Z",
  warning: "M12,2L1,21H23M12,6L19.53,19H4.47M11,10V14H13V10M11,16V18H13V16",
  error:
    "M11,15H13V17H11V15M11,7H13V13H11V7M12,2C6.47,2 2,6.5 2,12A10,10 0 0,0 12,22A10,10 0 0,0 22,12A10,10 0 0,0 12,2M12,20A8,8 0 0,1 4,12A8,8 0 0,1 12,4A8,8 0 0,1 20,12A8,8 0 0,1 12,20Z",
  success:
    "M20,12A8,8 0 0,1 12,20A8,8 0 0,1 4,12A8,8 0 0,1 12,4C12.76,4 13.5,4.11 14.2,4.31L15.77,2.74C14.61,2.26 13.34,2 12,2A10,10 0 0,0 2,12A10,10 0 0,0 12,22A10,10 0 0,0 22,12M7.91,10.08L6.5,11.5L11,16L21,6L19.59,4.58L11,13.17L7.91,10.08Z",
};

// alertIcon draws the icon of an alert of type, 24 by 24, in the current
// colour; the alert's style colours it.
export const alertIcon = (type: AlertType) =>
  html`<svg class="icon" viewBox="0 0 24 24" aria-hidden="true" focusable="false"><path fill="currentColor" d=${paths[type]}></path></svg>`;

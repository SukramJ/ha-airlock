// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import "./app.js";
import { documentStyles } from "./theme.js";

const sheet = documentStyles.styleSheet;
if (sheet) {
  document.adoptedStyleSheets = [...document.adoptedStyleSheets, sheet];
}
document.body.append(document.createElement("airlock-app"));

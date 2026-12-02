// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import "./app.js";
import { theme } from "./theme.js";

const sheet = theme.styleSheet;
if (sheet) {
  document.adoptedStyleSheets = [...document.adoptedStyleSheets, sheet];
}
document.body.append(document.createElement("airlock-app"));

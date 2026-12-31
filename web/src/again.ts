// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Shown is a view that stays in the page while another is shown, with the
// hash of the rules it was read under.
interface Shown {
  active: boolean;
  rulesHash?: string | undefined;
}

// askAgain says whether a view must read again what it shows: it is shown
// again after another view was, or the rules in force changed while it is.
// The first value the page sets of either finds the view already loading.
export function askAgain(view: Shown, changed: Map<string, unknown>): boolean {
  return (
    view.active &&
    ((changed.has("active") && changed.get("active") === false) ||
      (changed.has("rulesHash") && changed.get("rulesHash") !== undefined && changed.get("rulesHash") !== view.rulesHash))
  );
}

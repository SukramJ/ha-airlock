// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import type { ReactiveController, ReactiveControllerHost } from "lit";

// holdFor is how long buttons take no press after something else came to
// stand under the pointer: longer than a double click and than a press
// already on its way.
export const holdFor = 1000;

// Hold keeps a view's buttons from taking a press meant for what stood in
// their place a moment ago: another entry of a list that moved up, or the
// first press of a button that asks for two. The view starts it when that
// changes, ignores a press while it is on, and is drawn again when it ends.
export class Hold implements ReactiveController {
  private timer: number | undefined;

  constructor(private readonly host: ReactiveControllerHost) {
    host.addController(this);
  }

  get on(): boolean {
    return this.timer !== undefined;
  }

  start(): void {
    window.clearTimeout(this.timer);
    this.timer = window.setTimeout(() => {
      this.timer = undefined;
      this.host.requestUpdate();
    }, holdFor);
    this.host.requestUpdate();
  }

  hostDisconnected(): void {
    window.clearTimeout(this.timer);
    this.timer = undefined;
  }
}

// sameStart says whether every entry shown before stands where it stood:
// entries that join at the end move none.
export function sameStart(before: string[] | undefined, after: string[]): boolean {
  return before !== undefined && before.every((key, i) => after[i] === key);
}

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// The page's calls to its server. Every call carries the token the server
// put into the page; the paths are relative, so they resolve under the
// address Ingress gives the App.

const tokenMeta = document.querySelector<HTMLMetaElement>('meta[name="airlock-token"]');
const token = tokenMeta?.content ?? "";

export interface Status {
  version: string;
  halted: boolean;
  rules_hash: string;
  rules_broken?: string;
  bundle_hash: string;
}

export class ApiError extends Error {
  readonly status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

export async function getJSON<T>(path: string): Promise<T> {
  const response = await fetch(path, {
    headers: { "X-Airlock-Token": token, Accept: "application/json" },
    credentials: "same-origin",
    cache: "no-store",
  });
  if (!response.ok) {
    let message = `The server answered ${response.status}.`;
    try {
      const body = (await response.json()) as { error?: unknown };
      if (typeof body.error === "string" && body.error !== "") {
        message = body.error;
      }
    } catch {
      // The answer was not JSON; the status line says enough.
    }
    throw new ApiError(response.status, message);
  }
  return (await response.json()) as T;
}

export const getStatus = (): Promise<Status> => getJSON<Status>("api/v1/status");

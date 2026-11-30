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

// An MCP client the administrator approved.
export interface Client {
  id: string;
  name: string;
  profile: string;
}

export interface ClientList {
  clients: Client[];
}

export type Effect = "allow" | "ask" | "deny";

// The decision for one class of call on one entity. A set stop means the
// call ends before the rules are read, and names why.
export interface Cell {
  effect: Effect;
  rules?: string[] | null;
  no_match: boolean;
  raised: boolean;
  stop?: string;
}

// The classes of call a decision is made for; configure:helper exists only
// for a helper entity.
export const classNames = ["read", "control", "configure:entity", "configure:helper"] as const;
export type ClassName = (typeof classNames)[number];

export interface Row {
  entity_id: string;
  area: string;
  domain: string;
  classes: Partial<Record<ClassName, Cell>>;
}

export interface ClientRef {
  id: string;
  profile: string;
}

export interface InForce {
  rules_hash: string;
  client: ClientRef;
  list_runs: Cell;
  rows: Row[] | null;
}

export interface RuleMatch {
  rule: string;
  effect: string;
}

export interface Target {
  entity_id: string;
  in_registry: boolean;
  devices: string[] | null;
  area: string;
  floor: string;
  labels: string[] | null;
  device_class: string;
  integration: string;
  entity_category: string;
}

export interface Explain {
  rules_hash: string;
  client: ClientRef;
  row: Row;
  matches: Partial<Record<ClassName, RuleMatch[] | null>>;
  target: Target;
}

export const getClients = (): Promise<ClientList> => getJSON<ClientList>("api/v1/clients");

// The filters go to the server, which decides what a row is; an empty filter
// is not sent.
export function getInForce(client: string, area: string, domain: string): Promise<InForce> {
  const query = new URLSearchParams({ client });
  if (area !== "") {
    query.set("area", area);
  }
  if (domain !== "") {
    query.set("domain", domain);
  }
  return getJSON<InForce>(`api/v1/in-force?${query.toString()}`);
}

export function getExplain(entity: string, client: string): Promise<Explain> {
  const query = new URLSearchParams({ entity, client });
  return getJSON<Explain>(`api/v1/explain?${query.toString()}`);
}

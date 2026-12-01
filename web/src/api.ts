// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// The page's calls to its server. Every call carries the token the server
// put into the page; the paths are relative, so they resolve under the
// address Ingress gives the App.

import { known, t } from "./i18n/index.js";

const tokenMeta = document.querySelector<HTMLMetaElement>('meta[name="airlock-token"]');
const token = tokenMeta?.content ?? "";

export interface Status {
  version: string;
  halted: boolean;
  rules_hash: string;
  rules_broken?: string;
  bundle_hash: string;
  // notices are what the owner must know about the App's files, such as a
  // policy file an earlier version read; usually none.
  notices: Notice[];
}

// A notice names one of the server's sentences by key, with its parameters.
export interface Notice {
  key: string;
  params?: Record<string, string>;
}

// noticeText is the notice in the page's language; a key the page does not
// know is shown as it came.
export function noticeText(n: Notice): string {
  return known(n.key) ? t(n.key, n.params) : n.key;
}

// stopText names in the page's language why a call stops before the rules:
// the gate's decision as the audit record holds it. A decision the page
// does not know is shown as it came.
export function stopText(stop: string): string {
  const key = `stop.${stop}`;
  return known(key) ? t(key) : stop;
}

// An error answer names one of the server's own sentences by key, with its
// parameters; detail is a cause that is not ha-airlock's own sentence and
// stays English. error is the whole answer in English, for a key the page
// does not know.
interface ErrorAnswer {
  key?: unknown;
  params?: unknown;
  error?: unknown;
  detail?: unknown;
}

function errorText(body: ErrorAnswer): string | undefined {
  if (typeof body.key === "string" && known(body.key)) {
    const params = typeof body.params === "object" && body.params !== null ? (body.params as Record<string, string>) : undefined;
    const message = t(body.key, params);
    return typeof body.detail === "string" && body.detail !== ""
      ? t("common.error.detail", { message, detail: body.detail })
      : message;
  }
  return typeof body.error === "string" && body.error !== "" ? body.error : undefined;
}

export class ApiError extends Error {
  readonly status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

export function getJSON<T>(path: string): Promise<T> {
  return send<T>(path, {
    headers: { "X-Airlock-Token": token, Accept: "application/json" },
    credentials: "same-origin",
    cache: "no-store",
  });
}

// postJSON sends body as JSON; the server refuses a request that changes or
// asks anything without the token and a JSON body.
export function postJSON<T>(path: string, body: unknown): Promise<T> {
  return send<T>(path, {
    method: "POST",
    headers: { "X-Airlock-Token": token, Accept: "application/json", "Content-Type": "application/json" },
    credentials: "same-origin",
    cache: "no-store",
    body: JSON.stringify(body),
  });
}

async function send<T>(path: string, init: RequestInit): Promise<T> {
  const response = await fetch(path, init);
  if (!response.ok) {
    let message = t("common.error.status", { status: response.status });
    try {
      message = errorText((await response.json()) as ErrorAnswer) ?? message;
    } catch {
      // The answer was not JSON; the status line says enough.
    }
    throw new ApiError(response.status, message);
  }
  return (await response.json()) as T;
}

export const getStatus = (): Promise<Status> => getJSON<Status>("api/v1/status");

// A grant: an MCP client the administrator approved, with the profile it
// was approved with. The server lists every grant, newest first; two grants
// of one client are two entries, each revoked on its own.
export interface Client {
  id: string;
  name: string;
  profile: string;
  grant: string;
  created: string;
  last_used: string;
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
// for a helper entity, configure:scene only for a scene, configure:script
// only for a script, configure:automation only for an automation.
export const classNames = [
  "read",
  "control",
  "configure:entity",
  "configure:helper",
  "configure:scene",
  "configure:script",
  "configure:automation",
] as const;
export type ClassName = (typeof classNames)[number];

export interface Row {
  entity_id: string;
  area: string;
  // area_name is the area's name in Home Assistant, absent where it has none.
  area_name?: string;
  domain: string;
  classes: Partial<Record<ClassName, Cell>>;
}

export interface ClientRef {
  id: string;
  profile: string;
}

// An area Home Assistant knows: its id, which every filter and decision
// uses, and the name the owner knows it by.
export interface Area {
  id: string;
  name: string;
}

// One page of the rules in force. total counts the rows the filters match
// over all pages; next is the cursor of the following page, "" when this
// is the last; areas fills the area filter.
export interface InForce {
  rules_hash: string;
  client: ClientRef;
  list_runs: Cell;
  items: Row[] | null;
  total: number;
  next?: string;
  areas: Area[] | null;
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
  // area_name is the area's name in Home Assistant, absent where it has none.
  area_name?: string;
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

// getCallers lists the clients the views decide for: one entry per id and
// profile, ordered by id, as the server decides for them.
export async function getCallers(): Promise<ClientList> {
  const list = await getClients();
  const out: Client[] = [];
  for (const c of list.clients ?? []) {
    if (!out.some((o) => o.id === c.id && o.profile === c.profile)) {
      out.push(c);
    }
  }
  out.sort((x, y) => (x.id === y.id ? x.profile.localeCompare(y.profile) : x.id < y.id ? -1 : 1));
  return { clients: out };
}

// A client's authorization request that waits for the administrator. The
// code is the one the client's browser shows; name and hosts are the
// client's own.
export interface WaitingClient {
  code: string;
  client_id: string;
  name: string;
  client_host: string;
  redirect_host: string;
  loopback: boolean;
  created: string;
  waiting_seconds: number;
}

export interface WaitingClientList {
  waiting: WaitingClient[];
  profiles: string[];
}

export const getWaitingClients = (): Promise<WaitingClientList> =>
  getJSON<WaitingClientList>("api/v1/clients/waiting");

// postClientDecision decides a waiting request; an approval names the
// profile it grants.
export function postClientDecision(code: string, approve: boolean, profile: string): Promise<{ approved: boolean }> {
  return postJSON<{ approved: boolean }>("api/v1/clients/decide", { code, approve, profile });
}

// postHalt engages or releases the kill switch; the answer is the
// switch's state after the press.
export function postHalt(engage: boolean): Promise<{ halted: boolean }> {
  return postJSON<{ halted: boolean }>("api/v1/halt", { engage });
}

// Preferences is what the administrator chose for the page: language is
// "" to follow the browser; resolved is the language the server draws the
// page in for them now.
export interface Preferences {
  language: "" | "en" | "de";
  resolved: "en" | "de";
}

export const getPreferences = (): Promise<Preferences> => getJSON<Preferences>("api/v1/preferences");

export function postPreferences(language: Preferences["language"]): Promise<Preferences> {
  return postJSON<Preferences>("api/v1/preferences", { language });
}

export function postRevoke(grant: string): Promise<{ grant: string; revoked: boolean }> {
  return postJSON<{ grant: string; revoked: boolean }>("api/v1/clients/revoke", { grant });
}

// The filters of the rules in force: area is an area id, q a part of an
// entity id.
export interface InForceFilter {
  area: string;
  domain: string;
  q: string;
}

// setFilled sets each filter that is not empty; an empty filter is not sent.
function setFilled(query: URLSearchParams, filter: object): void {
  for (const [name, value] of Object.entries(filter)) {
    if (typeof value === "string" && value !== "") {
      query.set(name, value);
    }
  }
}

// The filters go to the server, which decides what a row is and applies
// them to the whole list before it cuts a page; after is the cursor of the
// page, "" for the first.
export function getInForce(client: string, filter: InForceFilter, after: string): Promise<InForce> {
  const query = new URLSearchParams({ client });
  setFilled(query, { ...filter, after });
  return getJSON<InForce>(`api/v1/in-force?${query.toString()}`);
}

export function getExplain(entity: string, client: string): Promise<Explain> {
  const query = new URLSearchParams({ entity, client });
  return getJSON<Explain>(`api/v1/explain?${query.toString()}`);
}

// A tool of the catalogue, as the what-if offers it.
export interface Tool {
  name: string;
  title: string;
  tier: string;
  class: string;
  input_schema: unknown;
}

export interface ToolList {
  tools: Tool[];
}

// What the gate would do with a call, up to the approval. effect, rules,
// no_match, raised and stop read as a cell; refusal is what the call's audit
// record would hold where it stops before the approval.
export interface WhatIf extends Cell {
  rules_hash: string;
  client: ClientRef;
  tool: { name: string; tier: string; class: string };
  halted: boolean;
  refusal?: string;
  needs_approval: boolean;
  filtered: boolean;
  object?: string;
}

export const getTools = (): Promise<ToolList> => getJSON<ToolList>("api/v1/tools");

export function postWhatIf(client: string, tool: string, args: unknown): Promise<WhatIf> {
  return postJSON<WhatIf>("api/v1/what-if", { client, tool, arguments: args });
}

// An audit record as the log file holds it: its number, time and hash, and
// the fields of its entry. Every text in it was written by a client or by
// Home Assistant, after redaction, and is shown as text only.
export interface AuditRecord {
  seq: number;
  time: string;
  hash: string;
  event: string;
  client?: string;
  tool?: string;
  arguments?: unknown;
  decision?: string;
  rules?: string[] | null;
  approver?: string;
  diff?: string;
  result?: string;
  duration_ms?: number;
  omitted?: number;
  rules_hash?: string;
}

// A page of the audit log, newest first. older is the before of the next
// page, 0 when there is none; broken says where the chain breaks, and the
// records are then the ones before the break.
export interface AuditPage {
  records: AuditRecord[];
  verified: number;
  broken?: string;
  older: number;
}

// The filters of the audit log; the server applies them to the whole log.
export interface AuditFilter {
  decision: string;
  client: string;
  tool: string;
}

// The answer of api/v1/audit: the list shape with the chain's state.
interface AuditList {
  items: AuditRecord[];
  total: number;
  next?: string;
  verified: number;
  broken?: string;
}

// getAudit reads the records older than before that match the filter; 0
// reads the newest.
export async function getAudit(before: number, filter: AuditFilter): Promise<AuditPage> {
  const query = new URLSearchParams();
  if (before > 0) {
    query.set("after", String(before));
  }
  setFilled(query, filter);
  const text = query.toString();
  const list = await getJSON<AuditList>(text ? `api/v1/audit?${text}` : "api/v1/audit");
  const page: AuditPage = { records: list.items, verified: list.verified, older: Number(list.next ?? 0) };
  if (list.broken !== undefined) {
    page.broken = list.broken;
  }
  return page;
}

// One field of a changed object, before and after, each as the JSON it is.
// in_before and in_after say whether the state has the field at all.
export interface ChangeRow {
  field: string;
  before: string;
  after: string;
  in_before: boolean;
  in_after: boolean;
  changed: boolean;
}

// A configuration change laid out by the server, field by field.
export interface ChangeView {
  kind: string;
  object?: string;
  name?: string;
  // The object's name in the state before and after the change, read by the
  // server from the recorded states; absent where a state names none.
  name_before?: string;
  name_after?: string;
  note?: string;
  creation: boolean;
  deletion: boolean;
  rows: ChangeRow[];
}

// A change from the journal. after is what Home Assistant held after the
// write; undoable says it was made and not taken back, and the server
// checks at the undo whether the object is still as it left it.
export interface MadeChange {
  id: string;
  time: string;
  client: string;
  client_name?: string;
  tool: string;
  failed?: string;
  // Why a write Home Assistant accepted was not confirmed; it was made.
  unconfirmed?: string;
  undone?: { by: string; by_name?: string; time: string };
  undoable: boolean;
  change: ChangeView;
}

// A page of the journal, newest first. older is the before of the next
// page, "" when there is none.
export interface ChangeList {
  changes: MadeChange[];
  older: string;
}

// getChanges reads the changes older than the change before; "" reads the
// newest.
export async function getChanges(before: string): Promise<ChangeList> {
  const list = await getJSON<{ items: MadeChange[]; next?: string }>(
    before ? `api/v1/changes?${new URLSearchParams({ after: before }).toString()}` : "api/v1/changes",
  );
  return { changes: list.items, older: list.next ?? "" };
}

export function postUndo(id: string): Promise<{ id: string; undone: boolean }> {
  return postJSON<{ id: string; undone: boolean }>("api/v1/changes/undo", { id });
}

// An object of a kind that acts that ha-airlock wrote and that still
// stands, decided by the server as a repeated write of it would be.
// change is the standing change, which postUndo takes back. view lays the
// state the change left (before) beside the state Home Assistant holds now
// (after); it is absent for an object that could not be read.
export interface WrittenItem {
  kind: string;
  object?: string;
  key?: string;
  change: string;
  time: string;
  client: string;
  client_name?: string;
  tool: string;
  state: "allowed" | "flagged" | "undecided";
  decision?: string;
  place?: string;
  reason?: string;
  rules: string[];
  entities: { id: string; name?: string; rules?: string[]; use?: "control" | "read" }[];
  changed_since: boolean;
  creation: boolean;
  view?: ChangeView;
}

export interface WrittenList {
  rules_hash: string;
  written: WrittenItem[];
}

export async function getWritten(): Promise<WrittenList> {
  const list = await getJSON<{ rules_hash: string; items: WrittenItem[] }>("api/v1/written?limit=200");
  return { rules_hash: list.rules_hash, written: list.items };
}

// An entity a waiting call acts on, with the state Home Assistant gives it
// now; known is false when it gave none.
export interface WaitingEntity {
  id: string;
  name?: string;
  state: string;
  known: boolean;
  // rules decided the entity, where configuration that acts names it.
  rules?: string[];
  // use says what the configuration does with it: control or read.
  use?: "control" | "read";
}

// A call that waits for the administrator's decision. Every field comes
// from the server: the summary from the tool's declaration, names and
// states from Home Assistant, the arguments after redaction.
export interface WaitingCall {
  id: string;
  client: string;
  client_name?: string;
  tool: string;
  summary: string;
  // arguments are the JSON the approval is bound to, as text: parsed and
  // written again, a large number would be shown rounded.
  arguments: string;
  entities: WaitingEntity[];
  change?: ChangeView;
  created: string;
  expires: string;
  waiting_seconds: number;
}

export interface ApprovalList {
  approvals: WaitingCall[];
}

export const getApprovals = (): Promise<ApprovalList> => getJSON<ApprovalList>("api/v1/approvals");

export function postDecision(id: string, approve: boolean): Promise<{ id: string; approved: boolean }> {
  return postJSON<{ id: string; approved: boolean }>("api/v1/approvals/decide", { id, approve });
}

// A rule as the server stores it. The page shows it and carries it as
// text; it never decides by it.
export interface Rule {
  id: string;
  name: string;
  enabled: boolean;
  clients: { profile?: string; client?: string };
  subject: Record<string, unknown>;
  except: Record<string, unknown>;
  classes: string[];
  effect: Effect;
}

// The rule set in force, or the stored file while it is broken.
export interface RuleSet {
  text: string;
  hash: string;
  count: number;
  broken: string;
  acceptable: boolean;
}

export const getRuleSet = (): Promise<RuleSet> => getJSON<RuleSet>("api/v1/rules");

export interface RuleShown {
  rule: Rule;
  loosens: boolean;
}

export interface RuleChanged {
  before: Rule;
  after: Rule;
  loosens: boolean;
}

// One line of the difference in effect: for one approved client and one
// class of call, the entities whose decision moves from one effect to
// another.
export interface EffectShown {
  client: ClientRef;
  class: string;
  from: Effect;
  to: Effect;
  count: number;
  examples: string[];
  loosens: boolean;
}

// An object ha-airlock wrote that a draft decides otherwise: the state the
// rules in force give it (from) and the one the draft gives it, with the
// draft's decision, place and rules.
export interface WrittenWould {
  kind: string;
  object?: string;
  key?: string;
  change: string;
  client: string;
  client_name?: string;
  from: WrittenItem["state"];
  state: WrittenItem["state"];
  decision?: string;
  place?: string;
  reason?: string;
  rules: string[];
}

// What the server says a draft would change. hash is the hash the draft
// would be recorded with; an apply names it as shown. written are the
// objects ha-airlock wrote that the draft decides otherwise; written_unread
// says why they could not be read, and then written is empty.
export interface Checked {
  valid: boolean;
  error?: string;
  hash?: string;
  shown?: string;
  in_force: string;
  stale: boolean;
  count: number;
  rules: { added: RuleShown[]; removed: RuleShown[]; changed: RuleChanged[] };
  loosens: boolean;
  effects: EffectShown[];
  unread?: string;
  written: WrittenWould[];
  written_unread?: string;
}

// postCheck asks what the draft would change; the server writes nothing.
export function postCheck(base: string, rules: string): Promise<Checked> {
  return postJSON<Checked>("api/v1/rules/check", { base, rules });
}

// postApply puts the checked draft in force; shown is what the check
// answered for exactly this text against the set in force.
export function postApply(base: string, rules: string, shown: string): Promise<{ hash: string; count: number }> {
  return postJSON<{ hash: string; count: number }>("api/v1/rules", { base, rules, shown });
}

export function postAccept(shown: string): Promise<{ hash: string; count: number }> {
  return postJSON<{ hash: string; count: number }>("api/v1/rules/accept", { shown });
}

export function postReset(): Promise<{ hash: string; count: number }> {
  return postJSON<{ hash: string; count: number }>("api/v1/rules/reset", {});
}

export interface Preset {
  id: string;
  name: string;
  description: string;
  rules: Rule[];
}

export const getPresets = (): Promise<{ presets: Preset[] }> => getJSON<{ presets: Preset[] }>("api/v1/presets");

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
  // restored is the restore from a backup that no administrator has
  // acknowledged; log_begun says it was no backup but an audit log begun
  // anew beside the stored data.
  restored?: { record: number; at: string; log_begun?: boolean };
  // watch is the watch over Home Assistant's registries, from memory.
  watch?: WatchState;
  // confinement is the server's AppArmor label as the kernel stated it at
  // start; an empty label is unknown.
  confinement?: { label: string; enforced: boolean };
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

// stopText names in the page's language why a call stops besides the rules
// (before them, or where they would let it go on): the gate's decision as
// the audit record holds it. A decision the page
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
  return postText<T>(path, JSON.stringify(body));
}

// postText posts a body that is JSON already.
function postText<T>(path: string, body: string): Promise<T> {
  return send<T>(path, {
    method: "POST",
    headers: { "X-Airlock-Token": token, Accept: "application/json", "Content-Type": "application/json" },
    credentials: "same-origin",
    cache: "no-store",
    body,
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

// One value of a facet: the value the filter sends, the name Home Assistant
// gives it where it is an id that has one, and how many items carry it
// among those the rest of the filter selects.
export interface FacetValue {
  value: string;
  name?: string;
  count: number;
}

// The one shape every list of the page is answered in: the page's items,
// how many the filter selects in the whole list, the cursor of the next
// page (absent on the last) and the facets counted over the whole list.
// The server filters and counts; the page only shows what it answered.
export interface ListAnswer<T> {
  items: T[] | null;
  total: number;
  next?: string;
  facets: Record<string, FacetValue[] | null> | null;
  // facets_cut says of a facet with more values than are answered how many
  // were left out.
  facets_cut?: Record<string, number>;
}

// listPath is a list's route with the query, or the route alone where the
// query is empty.
function listPath(path: string, query?: URLSearchParams): string {
  const text = query?.toString() ?? "";
  return text ? `${path}?${text}` : path;
}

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
  // unopened says no rule in force opens anything to this grant of a
  // profile other than local: every call it makes is refused.
  unopened?: boolean;
}

export interface ClientList {
  clients: Client[];
}

export type Effect = "allow" | "ask" | "deny";

// The decision for one class of call on one entity. A set stop means the
// call ends besides the rules, before them or where they would let it go
// on, and names why.
export interface Cell {
  effect: Effect;
  rules?: string[] | null;
  no_match: boolean;
  raised: boolean;
  stop?: string;
  // Set where the rules let a run of a scene, script or automation
  // through: the gate decides it at the call by what it does as well.
  by_content?: boolean;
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
  // name is the entity's name in Home Assistant, absent where it has none.
  name?: string;
  area: string;
  // area_name is the area's name in Home Assistant, absent where it has none.
  area_name?: string;
  floor?: string;
  labels?: string[] | null;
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

// One page of the rules in force, in the list shape: class is the class
// the effect facet decided, list_runs what the list tools meet.
export interface InForce extends ListAnswer<Row> {
  rules_hash: string;
  client: ClientRef;
  class: ClassName;
  list_runs: Cell;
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

// postAcknowledgeRestore takes the notice of the restore away.
export function postAcknowledgeRestore(record: number): Promise<{ acknowledged: number }> {
  return postJSON<{ acknowledged: number }>("api/v1/restore/acknowledge", { record });
}

// postHalt engages or releases the kill switch; the answer is the
// switch's state after the press.
export function postHalt(engage: boolean): Promise<{ halted: boolean }> {
  return postJSON<{ halted: boolean }>("api/v1/halt", { engage });
}

// SessionScope is what a work session covers, SessionNumbers how long and
// for how many calls it lasts at most.
export interface SessionScope {
  registries?: boolean;
  dashboards?: boolean;
  acting?: boolean;
  existing?: boolean;
  backup?: boolean;
  apps?: string[];
  control?: boolean;
}

export interface SessionNumbers {
  minutes: number;
  writes: number;
  automations: number;
  existing: number;
}

// SessionUsed is what of the numbers is used up.
export interface SessionUsed {
  writes: number;
  automations: number;
  existing: number;
  app_actions: number;
  backups: number;
  refused: number;
}

// The open work session. The seconds are by the server's clock.
export interface OpenSession {
  id: string;
  client: string;
  client_name?: string;
  scope: SessionScope;
  numbers: SessionNumbers;
  used: SessionUsed;
  opened: string;
  until: string;
  left_seconds: number;
  idle_left_seconds: number;
}

// A work session that ended and that no administrator has acknowledged.
// After a restart of the server what it used is not known.
export interface EndedSession {
  id: string;
  client: string;
  client_name?: string;
  scope: SessionScope;
  reason: string;
  opened: string;
  ended: string;
  used?: SessionUsed;
}

// The work session, and what a new one can be opened with.
export interface SessionState {
  open?: OpenSession;
  review?: EndedSession;
  clients: { id: string; name?: string }[];
  defaults: SessionNumbers;
  maxima: SessionNumbers;
}

export const getSession = (): Promise<SessionState> => getJSON<SessionState>("api/v1/session");

export function postSessionOpen(client: string, scope: SessionScope, numbers: SessionNumbers): Promise<unknown> {
  return postJSON<unknown>("api/v1/session/open", { client, scope, numbers });
}

// An App a session can cover the start and stop of.
export interface SessionApp {
  slug: string;
  name?: string;
}

export const getSessionApps = (): Promise<{ apps: SessionApp[] }> => getJSON<{ apps: SessionApp[] }>("api/v1/session/apps");

// A call of a session that no undo takes back.
export interface SessionAct {
  seq: number;
  time: string;
  tool: string;
  arguments?: Record<string, unknown>;
  // arguments_shown is the text to show of them (AuditRecord).
  arguments_shown?: string;
  result: string;
}

export const getSessionActs = (session: string): Promise<{ acts: SessionAct[] }> =>
  getJSON<{ acts: SessionAct[] }>(`api/v1/session/acts?${new URLSearchParams({ session }).toString()}`);

// postSession ends the open session, or acknowledges the ended one. It
// names the one shown, so a press never reaches another.
export function postSession(action: "end" | "acknowledge", session: string): Promise<unknown> {
  return postJSON<unknown>(`api/v1/session/${action}`, { session });
}

// postSessionUndo undoes every change of the ended session that can be;
// left is how many could not, differs how many Home Assistant did not give
// back whole.
export function postSessionUndo(session: string): Promise<{ undone: number; left: number; differs: number }> {
  return postJSON<{ undone: number; left: number; differs: number }>("api/v1/session/undo", { session });
}

// Preferences is what the administrator chose for the page: language is
// "" to follow the browser; resolved is the language the server draws the
// page in for them now; appearance is the colour scheme, "" to follow the
// browser.
export interface Preferences {
  language: "" | "en" | "de";
  resolved: "en" | "de";
  appearance: "" | "light" | "dark";
}

export const getPreferences = (): Promise<Preferences> => getJSON<Preferences>("api/v1/preferences");

// postPreferences stores the choices it names; the server keeps the other.
export function postPreferences(choice: Partial<Pick<Preferences, "language" | "appearance">>): Promise<Preferences> {
  return postJSON<Preferences>("api/v1/preferences", choice);
}

export function postRevoke(grant: string): Promise<{ grant: string; revoked: boolean }> {
  return postJSON<{ grant: string; revoked: boolean }>("api/v1/clients/revoke", { grant });
}

// The query names the client, the class, the grouping, the facets and the
// page; the server decides every entity and applies the filter to the
// whole list before it cuts a page.
export const getInForce = (query: URLSearchParams): Promise<InForce> =>
  getJSON<InForce>(listPath("api/v1/in-force", query));

export function getExplain(entity: string, client: string, profile: string): Promise<Explain> {
  const query = new URLSearchParams({ entity, client, profile });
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
  // in_session: the open work session gives that approval.
  in_session?: boolean;
  filtered: boolean;
  object?: string;
}

export const getTools = (): Promise<ToolList> => getJSON<ToolList>("api/v1/tools");

// postWhatIf sends the arguments as the text they were typed as: args must be
// one JSON value. Parsed and written again, a number of more digits than the
// browser holds would be another one.
export function postWhatIf(client: string, profile: string, tool: string, args: string): Promise<WhatIf> {
  const rest = JSON.stringify({ client, profile, tool });
  return postText<WhatIf>("api/v1/what-if", `${rest.slice(0, -1)},"arguments":${args}}`);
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
  // arguments_shown is the text to show of them, as the record holds them:
  // parsed and written again, a large number would be rounded.
  arguments_shown?: string;
  decision?: string;
  rules?: string[] | null;
  approver?: string;
  session?: string;
  diff?: string;
  result?: string;
  duration_ms?: number;
  omitted?: number;
  // omitted_by counts the same items by why each was left out (ADR 0036):
  // the rules, or a floor no rule opens. Never which.
  omitted_by?: Record<string, number>;
  // files is what a tool of R4 listed and read of Home Assistant's
  // configuration folder: the path, and for a read the size and the
  // SHA-256 of the bytes read; never the content.
  files?: AuditFile[];
  rules_hash?: string;
  // phase "intent" marks the record that announced a write before it was
  // made; intent, on an outcome, is the number of that announcement.
  phase?: "intent";
  intent?: number;
  // pair is the record's counterpart as the server paired them over the
  // whole log, whatever the page and the filter: an outcome's announcement
  // with its arguments, or an announcement's outcome. It is absent while
  // an announcement has no outcome, and on every record outside a pair.
  pair?: AuditPair;
  // carried is, on a line that repeats a record of an earlier segment of
  // the log, that record.
  carried?: AuditRecord;
}

export interface AuditFile {
  op: "list" | "read";
  path: string;
  shown?: number;
  hidden?: number;
  bytes?: number;
  sha256?: string;
  redactions?: number;
}

// The counterpart of an announced write: its record's number, time and
// event; arguments only where the counterpart is the announcement.
export interface AuditPair {
  seq: number;
  time: string;
  event: string;
  arguments?: unknown;
  // arguments_shown is the text to show of them, as the record holds them:
  // parsed and written again, a large number would be rounded.
  arguments_shown?: string;
}

// A write announced in the log and not followed by its outcome yet.
export interface AuditOpen {
  seq: number;
  time: string;
  event: string;
  client: string;
  tool: string;
}

// A segment of the audit log, one file of it: the active one takes the
// lines; a closed one was verified, is broken (reason says why), or is not
// checked yet since the start; a missing one is gone without a record.
export interface AuditSegment {
  first: number;
  last?: number;
  state: "active" | "unchecked" | "verified" | "broken" | "missing" | "removed";
  file?: string;
  from?: string;
  to?: string;
  bytes?: number;
  reason?: string;
  // by, record and to say, of removed ones, who removed them, the record
  // that says so and when.
  by?: string;
  record?: number;
  // missing are those among removed records that were gone before.
  missing?: { first: number; last: number }[];
}

// postRemoveSegments removes the audit log's files up to the one that ends
// with the record through.
export function postRemoveSegments(through: number): Promise<{ removed: number }> {
  return postJSON<{ removed: number }>("api/v1/audit/remove", { through });
}

// A page of the audit log, newest first, in the list shape with the
// chain's state: verified counts the records the chain holds for, broken
// says where it breaks, and the records are then the ones before the break.
// first and last are the records it was read from: total, the facets and
// verified speak of these. segments lists the log's files where it has
// more than one.
export interface AuditList extends ListAnswer<AuditRecord> {
  verified: number;
  first?: number;
  last?: number;
  segments?: AuditSegment[];
  broken?: string;
  // open and unknown are over the whole log, whatever the filter: the
  // writes announced without an outcome yet, and the numbers of the
  // announcements whose outcome is not known (the announcements', not
  // those of the records saying so). Both are absent when
  // empty and on a broken chain.
  open?: AuditOpen[];
  unknown?: number[];
}

export const getAudit = (query?: URLSearchParams): Promise<AuditList> =>
  getJSON<AuditList>(listPath("api/v1/audit", query));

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
  // undo_empties says an undo leaves an empty configuration where Home
  // Assistant held none before the change, and so does not give back
  // what was before.
  undo_empties?: boolean;
  rows: ChangeRow[];
  // For a deletion: what Home Assistant keeps beside the deleted object
  // (its registry entry), each value as the JSON it is, which an undo
  // gives back; and the entities that refer to the object, which the
  // deletion does not change.
  attached?: { field: string; value: string }[];
  referrers?: string[];
}

// A change from the journal. after is what Home Assistant held after the
// write; undoable says the server offers the undo: the change was made and
// not taken back, and the undo's own check, which the server runs for the
// changes of this page, found the object as left or could not read it.
// check is what that check found, check_detail why, where not as left.
export interface MadeChange {
  id: string;
  time: string;
  client: string;
  client_name?: string;
  tool: string;
  failed?: string;
  // Why a write Home Assistant accepted was not confirmed; it was made.
  unconfirmed?: string;
  // Why a creation Home Assistant gave a deleted entry back could not be
  // taken back; it was made.
  restored?: string;
  undone?: { by: string; by_name?: string; time: string };
  // Who forgot the object, which Home Assistant no longer held, and when.
  forgotten?: { by: string; by_name?: string; time: string };
  // The server offers to forget the object: Home Assistant no longer holds
  // it, by the test the card of what ha-airlock wrote leaves it out by.
  forgettable: boolean;
  undoable: boolean;
  check?: string;
  check_detail?: string;
  // The work session the change was made in.
  session?: string;
  change: ChangeView;
}

// A page of the journal, newest first.
// A list of changes with what the journal let go for want of room: how many
// changes that could have been undone, and when the last went.
export interface JournalCut {
  count: number;
  last: string;
}

export type ChangeList = ListAnswer<MadeChange> & { cut?: JournalCut };

export const getChanges = (query?: URLSearchParams): Promise<ChangeList> =>
  getJSON<ChangeList>(listPath("api/v1/changes", query));

// An undo's answer. differs names what Home Assistant did not give back
// of a deleted object's kept fields; absent where it gave back everything.
export interface Undone {
  id: string;
  undone: boolean;
  differs?: string[];
}

export function postUndo(id: string): Promise<Undone> {
  return postJSON<Undone>("api/v1/changes/undo", { id });
}

// A forget's answer: the changes of the object that were forgotten.
export interface Forgotten {
  id: string;
  forgotten: string[];
}

export function postForget(id: string): Promise<Forgotten> {
  return postJSON<Forgotten>("api/v1/changes/forget", { id });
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
  // undo_empties: as ChangeView's, for the standing change.
  undo_empties?: boolean;
  view?: ChangeView;
}

// A page of what ha-airlock wrote, flagged first. flagged counts the
// flagged items of the whole list, whatever the filter.
export interface WrittenList extends ListAnswer<WrittenItem> {
  rules_hash: string;
  flagged: number;
}

export const getWritten = (query?: URLSearchParams): Promise<WrittenList> =>
  getJSON<WrittenList>(listPath("api/v1/written", query));

// The watch over Home Assistant's registries: starting before its first
// whole read, watching, behind while the connection is lost, unreadable
// while a read fails. Only watching means no change went unseen. since is
// when the baseline was taken whole; pending counts what the last pass
// found opened.
export interface WatchState {
  state: "starting" | "watching" | "behind" | "unreadable";
  since: string;
  behind_since: string;
  error?: string;
  pending: number;
  // skipped counts the entities the last pass could not compare.
  skipped?: number;
}

// One way a change in Home Assistant opened an entity to a client: the
// effect for its class before the change and now, and the deciding rules.
export interface Opening {
  client: string;
  profile: string;
  class: string;
  before: string;
  now: string;
  rules: string[] | null;
}

// An entity a change in Home Assistant's registries opened under the rules
// in force, read afresh by the server; hash names it as it was read, and an
// acknowledgment sends it back.
export interface OpenedItem {
  entity_id: string;
  name?: string;
  area?: string;
  area_name?: string;
  new: boolean;
  hash: string;
  openings: Opening[] | null;
}

export interface OpenedList {
  watch: WatchState;
  rules_hash: string;
  items: OpenedItem[] | null;
}

export const getOpened = (): Promise<OpenedList> => getJSON<OpenedList>("api/v1/opened");

export function postAcknowledgeOpened(items: { entity_id: string; hash: string }[]): Promise<{ acknowledged: number }> {
  return postJSON<{ acknowledged: number }>("api/v1/opened/acknowledge", { items });
}

// A filter an administrator saved for one list: its name and the list's
// query as the page holds it in its address. The server keeps them per
// administrator and never runs them.
export interface SavedFilter {
  name: string;
  query: string;
}

export interface SavedFilters {
  filters: Record<string, SavedFilter[] | null>;
}

export const getFilters = (): Promise<SavedFilters> => getJSON<SavedFilters>("api/v1/filters");

export function saveFilter(view: string, name: string, query: string): Promise<SavedFilters> {
  return postJSON<SavedFilters>("api/v1/filters", { view, name, query });
}

export function deleteFilter(view: string, name: string): Promise<SavedFilters> {
  return postJSON<SavedFilters>("api/v1/filters/delete", { view, name });
}

// An entity a waiting call acts on, with the state Home Assistant gives it
// now; known is false when it gave none.
export interface WaitingEntity {
  id: string;
  name?: string;
  // kind "app" says id is an App's slug: it has no state to show.
  kind?: "app";
  state: string;
  known: boolean;
  // rules decided the entity, where configuration that acts names it.
  rules?: string[];
  // use says what the configuration does with it: control or read.
  use?: "control" | "read";
  // unlisted says what the configuration sets on this entity is not what
  // its own list allows: a source the player does not list (ADR 0030),
  // other options than a helper's, a state a select lists (ADR 0032), or a
  // list that cannot be read; the value itself is not sent.
  unlisted?: boolean;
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
  // colour is the colour the call sets, # and six upper-case hex digits,
  // from the checked value: the page draws a swatch of it (ADR 0034).
  colour?: string;
  // arguments are the JSON the call sent, as the audit log records it
  // (credentials and codes redacted), as text: parsed and written again,
  // a large number would be shown rounded. The approval is bound to the
  // arguments as sent.
  arguments: string;
  entities: WaitingEntity[];
  change?: ChangeView;
  // system says the call is a system action (ADR 0018): it keeps no
  // journal and cannot be undone. The server sets it from the tool's tier.
  system: boolean;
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
  // One name is a string, more are a list (ADR 0040).
  clients: { profile?: string | string[]; client?: string | string[] };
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
  // classes are the classes a rule can govern, each with the effects a
  // rule governing it may have: what the rule form offers.
  classes: { class: string; effects: string[]; whole: boolean; local_only: boolean }[];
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

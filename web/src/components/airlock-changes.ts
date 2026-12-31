// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html, nothing } from "lit";
import { repeat } from "lit/directives/repeat.js";

import {
  getChanges,
  getSessionActs,
  postForget,
  postUndo,
  type ChangeRow,
  type FacetValue,
  type ListAnswer,
  type ChangeList,
  type JournalCut,
  type MadeChange,
  type SessionAct,
} from "../api.js";
import { formatTime, known, t, tn, utcTitle } from "../i18n/index.js";
import { applicationLabel, isolated, kindLabel } from "../labels.js";
import { clientNames } from "./airlock-audit.js";
import { listStyles, type Facet } from "./airlock-list.js";
import { alert, controls } from "../controls.js";
import { Hold } from "../hold.js";
import { changeTitle, jsonText, renderKept, renderUndo, undoObject, undoStyles, undoneText } from "./cell.js";

// objectOf names the object a change is about: by the name it holds after
// the change where the server read one, the name an undo restores or
// deletes.
function objectOf(m: MadeChange): string {
  const c = m.change;
  return undoObject(c.kind, c.object ?? "", c.name_after || c.name_before || "");
}

// actingKinds are the kinds of configuration that act by themselves.
const actingKinds = ["scene", "script", "automation"];

// checkLabel says what the undo's check found where it is not as left; an
// unknown state is named as the server sent it.
function checkLabel(state: string): string {
  const key = `changes.check.${state}`;
  return known(key) ? t(key) : state;
}

// stateLabel names a change's state as the server counts it; a state the
// page does not know is shown as it came.
function stateLabel(state: string): string {
  const key = `list.change_state.${state}`;
  return known(key) ? t(key) : state;
}

// The configuration changes made through ha-airlock, newest first, on the
// one list (facets kind, client, tool and state, filtered by the server),
// as the server laid them out field by field. Undo asks the server, which takes a
// change back only if the object is still as the change left it; this view
// decides nothing and shows what the server answered. An undo that was
// made is announced as airlock-changes-changed, and revision, which the
// page raises on it, reads the shown page again here and in the written
// view. With session set it shows what that work session did, all of it,
// without the list's filters and its address: its changes, and the calls no
// undo takes back.
// Lit binds every value as text, never as markup.
export class AirlockChanges extends LitElement {
  static override properties = {
    names: { state: true },
    failure: { state: true },
    message: { state: true },
    busy: { state: true },
    confirm: { state: true },
    revision: { attribute: false },
    session: { attribute: false },
    made: { state: true },
    acts: { state: true },
    actsUnread: { state: true },
    cut: { state: true },
  };

  // names are the approved clients' names by id, for a client the
  // server's facet names by id only.
  declare names: Map<string, string>;
  // failure is why the last undo failed; it stays on the page while the
  // list is read again.
  declare failure: string;
  // message is the answer to the last undo.
  declare message: string;
  // busy is the change an undo is waiting for; no other is sent meanwhile.
  declare busy: string;
  // confirm is the change whose undo waits for its second press.
  declare confirm: string;
  // revision is raised by the page whenever a change was undone anywhere
  // on it; a new value reads the list again.
  declare revision: number | undefined;
  declare session: string | undefined;
  // made are the changes of the session, undefined until they are read.
  declare made: MadeChange[] | undefined;
  // acts are its calls that are no change, read with them; actsUnread says
  // that the last read of them failed.
  declare acts: SessionAct[];
  declare actsUnread: boolean;
  // cut is what the journal let go that could have been undone.
  declare cut: JournalCut | undefined;

  private reads = 0;
  // hold keeps the second press from being the first one's echo, and a
  // press meant for one change from another.
  private readonly hold = new Hold(this);

  private readonly fetchList = (query: URLSearchParams): Promise<ListAnswer<unknown>> => getChanges(query);

  constructor() {
    super();
    this.names = new Map();
    this.failure = "";
    this.message = "";
    this.busy = "";
    this.confirm = "";
    this.revision = undefined;
    this.session = undefined;
    this.made = undefined;
    this.acts = [];
    this.actsUnread = false;
    this.cut = undefined;
  }

  static override styles = [
    controls,
    undoStyles,
    listStyles,
    css`
    :host {
      display: block;
    }
    p {
      margin: 0 0 var(--ha-space-3);
    }
    .alert {
      margin-bottom: var(--ha-space-3);
    }
    .warn {
      color: var(--error-color);
    }
    small,
    .note {
      color: var(--secondary-text-color);
      font-size: var(--ha-font-size-s);
    }
    .scroll {
      overflow-x: auto;
    }
    table {
      margin: var(--ha-space-2) 0;
    }
    tr.changed td {
      background: var(--secondary-background-color);
    }
    h3 {
      margin: var(--ha-space-3) 0 var(--ha-space-2);
      font-size: var(--ha-font-size-m);
    }
    .made {
      overflow-wrap: anywhere;
      padding: var(--ha-space-3) 0;
      border-top: 1px solid var(--divider-color);
    }
    code {
      font-size: var(--ha-font-size-s);
    }
  `,
  ];

  override connectedCallback(): void {
    super.connectedCallback();
    void clientNames().then((names) => (this.names = names));
  }

  // What is shown and pressed belongs to the session it was read for.
  override willUpdate(changed: Map<string, unknown>): void {
    if (changed.has("session")) {
      this.made = undefined;
      this.acts = [];
      this.actsUnread = false;
      this.confirm = "";
      this.message = "";
      this.failure = "";
    }
  }

  // The first revision the page sets finds the list already loading.
  override updated(changed: Map<string, unknown>): void {
    if (this.session !== undefined) {
      if (changed.has("revision") || changed.has("session")) {
        this.load();
      }
      return;
    }
    if (changed.has("revision") && changed.get("revision") !== undefined) {
      this.load();
    }
  }

  // load reads the shown page again.
  private load(): void {
    if (this.session !== undefined) {
      void this.loadSession(this.session);
      return;
    }
    this.renderRoot.querySelector("airlock-list")?.reload();
  }

  // A session covers fewer calls than a page of the list holds at most.
  // An answer that a later read overtook is dropped.
  private async loadSession(session: string): Promise<void> {
    const read = ++this.reads;
    try {
      // What one read answers is shown though the other fails.
      const [changes, acts] = await Promise.allSettled([
        getChanges(new URLSearchParams({ session, limit: "200" })),
        getSessionActs(session),
      ]);
      if (read === this.reads) {
        this.made = changes.status === "fulfilled" ? (changes.value.items ?? []) : this.made;
        this.acts = acts.status === "fulfilled" ? acts.value.acts : [];
        this.actsUnread = acts.status === "rejected";
        this.hold.start();
      }
      for (const answer of [changes, acts]) {
        if (answer.status === "rejected") {
          throw answer.reason;
        }
      }
    } catch (err) {
      this.failure = err instanceof Error ? err.message : String(err);
    }
  }

  private async undo(id: string): Promise<void> {
    if (this.busy !== "" || this.hold.on) {
      return;
    }
    if (this.confirm !== id) {
      this.confirm = id;
      this.hold.start();
      return;
    }
    this.confirm = "";
    this.busy = id;
    try {
      this.message = undoneText(await postUndo(id));
      this.failure = "";
      this.busy = "";
      // The page raises revision on it, which reads this list again.
      this.dispatchEvent(new CustomEvent("airlock-changes-changed", { bubbles: true, composed: true }));
    } catch (err) {
      this.message = "";
      this.failure = err instanceof Error ? err.message : String(err);
      this.busy = "";
      this.load();
    }
  }

  // forget asks the server to forget a gone object, on the second press:
  // the first shows what forgetting does.
  private async forget(m: MadeChange): Promise<void> {
    if (this.busy !== "" || this.hold.on) {
      return;
    }
    const key = `forget:${m.id}`;
    if (this.confirm !== key) {
      this.confirm = key;
      this.hold.start();
      return;
    }
    this.confirm = "";
    this.busy = key;
    try {
      await postForget(m.id);
      this.message = t("changes.forget.done", { what: objectOf(m) });
      this.failure = "";
      this.busy = "";
      this.dispatchEvent(new CustomEvent("airlock-changes-changed", { bubbles: true, composed: true }));
    } catch (err) {
      this.message = "";
      this.failure = err instanceof Error ? err.message : String(err);
      this.busy = "";
      this.load();
    }
  }

  private renderForget(m: MadeChange) {
    const key = `forget:${m.id}`;
    if (this.confirm !== key) {
      return html`<button class="plain" ?disabled=${this.busy !== "" || this.hold.on} @click=${() => void this.forget(m)}>
        ${this.busy === key ? t("changes.button.forgetting") : t("changes.button.forget")}
      </button>`;
    }
    return html`<p class="confirm" role="alert">${t("changes.forget.confirm", { what: objectOf(m) })}</p>
      <button class="danger" ?disabled=${this.busy !== "" || this.hold.on} @click=${() => void this.forget(m)}>
        ${t("changes.button.forget_confirm")}
      </button>
      <button class="plain" @click=${() => (this.confirm = "")}>${t("common.cancel")}</button>`;
  }

  private clientLabel(id: string, name?: string): string {
    return applicationLabel(id, name || this.names.get(id));
  }

  override render() {
    const facets: Facet[] = [
      { name: "kind", label: t("list.facet.kind") },
      { name: "client", label: t("common.label.application") },
      { name: "tool", label: t("common.label.tool") },
      { name: "state", label: t("list.facet.state") },
    ];
    return html`
      ${this.failure ? alert("error", this.failure) : nothing}
      ${this.message ? alert("success", this.message) : nothing}
      ${this.session === undefined ? this.renderList(facets) : this.renderSession()}
    `;
  }

  private renderSession() {
    if (this.made === undefined) {
      return nothing;
    }
    // What acts by itself goes on after the session, so it comes first.
    const acting = this.made.filter((m) => actingKinds.includes(m.change.kind));
    const quiet = this.made.filter((m) => !actingKinds.includes(m.change.kind));
    if (this.made.length + this.acts.length === 0 && !this.actsUnread) {
      return html`<p class="note">${t("session.no_changes")}</p>`;
    }
    const made = (m: MadeChange) => html`<div class="made">${this.renderChange(m)}</div>`;
    const keyed = (of: MadeChange[]) => repeat(of, (m) => m.id, made);
    return html`${acting.length === 0 ? nothing : html`<h3>${t("session.made.acting")}</h3>${keyed(acting)}`}
    ${quiet.length === 0 ? nothing : html`${acting.length + this.acts.length === 0 && !this.actsUnread ? nothing : html`<h3>${t("session.made.quiet")}</h3>`}${keyed(quiet)}`}
    ${this.acts.length === 0
      ? this.actsUnread
        ? html`<h3>${t("session.made.acts")}</h3>
            <p class="warn">${t("session.acts_unread")}</p>`
        : nothing
      : html`<h3>${t("session.made.acts")}</h3>
          ${this.acts.map((a) => this.renderAct(a))}`}`;
  }

  private renderAct(a: SessionAct) {
    const args = a.arguments_shown === "{}" ? "" : (a.arguments_shown ?? "");
    return html`<div class="made">
      <strong><bdi>${a.tool}</bdi></strong> ${args ? html`<code>${jsonText(args)}</code>` : nothing}
      <br /><small><span title=${utcTitle(a.time)}>${formatTime(a.time)}</span> · ${a.result.startsWith("ok:") ? t("session.act.done") : isolated(a.result) || t("session.act.open")}</small>
    </div>`;
  }

  private renderList(facets: Facet[]) {
    return html`<p class="note">${t("changes.note")}</p>
      ${this.cut ? alert("warning", tn("changes.cut", this.cut.count, { time: formatTime(this.cut.last) })) : nothing}
      <airlock-list
        view="changes"
        route="activity/changes"
        layout="chips"
        .empty=${t("changes.empty")}
        .facets=${facets}
        .fetch=${this.fetchList}
        .key=${(m: unknown) => (m as MadeChange).id}
        .renderItem=${(m: unknown) => this.renderChange(m as MadeChange)}
        .facetLabel=${(facet: string, v: FacetValue) =>
          facet === "client"
            ? this.clientLabel(v.value, v.name)
            : facet === "state"
              ? stateLabel(v.value)
              : facet === "kind"
                ? kindLabel(v.value)
                : ""}
        @airlock-list-answer=${(e: CustomEvent<ChangeList>) => {
          this.cut = e.detail.cut;
          this.hold.start();
        }}
      ></airlock-list>
    `;
  }

  private renderChange(m: MadeChange) {
    const c = m.change;
    return html`<section>
      <p>
        <strong>${changeTitle(c)}</strong>
        ${m.failed
          ? html`<span class="warn">${t("changes.not_made", { reason: isolated(m.failed) })}</span>`
          : m.undone
            ? html`${t("changes.undone")} <span title=${utcTitle(m.undone.time)}>${formatTime(m.undone.time)}</span>
                <small title=${m.undone.by}>${t("common.by", { name: m.undone.by_name || m.undone.by })}</small>`
            : m.forgotten
              ? html`${t("changes.forgotten")}
                  <span title=${utcTitle(m.forgotten.time)}>${formatTime(m.forgotten.time)}</span>
                  <small title=${m.forgotten.by}>${t("common.by", { name: m.forgotten.by_name || m.forgotten.by })}</small>`
              : nothing}
        ${m.unconfirmed ? html`<span class="warn">${t("changes.unconfirmed", { reason: isolated(m.unconfirmed) })}</span>` : nothing}
        ${m.restored ? html`<span class="warn">${t("changes.restored", { reason: isolated(m.restored) })}</span>` : nothing}
        <br /><small
          ><span title=${utcTitle(m.time)}>${formatTime(m.time)}</span> ·
          ${this.clientLabel(m.client, m.client_name)} · ${m.tool}${m.session && this.session === undefined ? ` · ${t("changes.in_session")}` : ""}</small
        >
      </p>
      <details>
        <summary>${t("changes.details")}</summary>
        <div class="scroll">
          <table>
            <thead>
              <tr>
                <th>${t("common.column.field")}</th>
                <th>${t("changes.column.before")}</th>
                <th>${t("changes.column.after")}</th>
              </tr>
            </thead>
            <tbody>
              ${c.rows.map((r) => this.renderRow(r))}
            </tbody>
          </table>
        </div>
        ${renderKept(c)}
      </details>
      ${m.check && m.check !== "as_left"
        ? html`<p class=${m.undoable ? "note" : "warn"} title=${m.check_detail ?? ""}>${checkLabel(m.check)}</p>`
        : nothing}
      ${m.undoable
        ? renderUndo({
            id: m.id,
            what: objectOf(m),
            creation: c.creation,
            empties: c.undo_empties === true,
            busy: this.busy,
            held: this.hold.on,
            confirm: this.confirm,
            press: () => void this.undo(m.id),
            cancel: () => (this.confirm = ""),
          })
        : nothing}
      ${m.forgettable ? this.renderForget(m) : nothing}
    </section>`;
  }

  private renderRow(r: ChangeRow) {
    return html`<tr class=${r.changed ? "changed" : ""}>
      <td><bdi>${r.field}</bdi></td>
      <td>${r.in_before ? html`<code>${jsonText(r.before)}</code>` : nothing}</td>
      <td>${r.in_after ? html`<code>${jsonText(r.after)}</code>` : nothing}</td>
    </tr>`;
  }
}

customElements.define("airlock-changes", AirlockChanges);

declare global {
  interface HTMLElementTagNameMap {
    "airlock-changes": AirlockChanges;
  }
}

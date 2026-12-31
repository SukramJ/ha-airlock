// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

import { LitElement, css, html, nothing } from "lit";
import { live } from "lit/directives/live.js";
import { repeat } from "lit/directives/repeat.js";

import type { Client } from "../api.js";
import { controls } from "../controls.js";
import { Hold } from "../hold.js";
import { t, type Key } from "../i18n/index.js";
import { applicationLabel, classLabel, effectLabel } from "../labels.js";
import type { ClassOffered } from "../rules/api.js";
import * as rt from "../rules/rule-text.js";

import "./airlock-name-picker.js";

// listKey names a selector list in the page's language.
const listKey: Record<rt.SelectorList, Key> = {
  entities: "rules.form.list.entities",
  domains: "rules.form.list.domains",
  devices: "rules.form.list.devices",
  areas: "rules.form.list.areas",
  floors: "rules.form.list.floors",
  labels: "rules.form.list.labels",
  device_classes: "rules.form.list.device_classes",
  integrations: "rules.form.list.integrations",
  entity_categories: "rules.form.list.entity_categories",
  statistics: "rules.form.list.statistics",
};

// One rule of the draft, as a form. The form edits the rule object in place
// through rule-text, which keeps every key it does not know, and tells the
// editor after each edit with a "rule-edit" event; the editor writes the
// draft text from it. Nothing here checks or applies: the draft is checked
// and applied by the server as text, like a draft typed by hand.
export class AirlockRuleForm extends LitElement {
  static override properties = {
    rule: { attribute: false },
    classes: { attribute: false },
    clients: { attribute: false },
    adding: { state: true },
    confirmRemove: { state: true },
  };

  declare rule: rt.JsonObject | undefined;
  declare classes: ClassOffered[];
  declare clients: Client[];
  // adding holds, per selector, the lists the owner added that hold no
  // value yet, so that their picker is shown.
  declare adding: Record<rt.SelectorPart, rt.SelectorList[]>;
  declare confirmRemove: boolean;

  // hold keeps the second press of the removal from being the first one's echo.
  private readonly hold = new Hold(this);

  constructor() {
    super();
    this.rule = undefined;
    this.classes = [];
    this.clients = [];
    this.adding = { subject: [], except: [] };
    this.confirmRemove = false;
  }

  static override styles = [
    controls,
    css`
    :host {
      display: block;
    }
    fieldset {
      border: 0;
      margin: 0 0 var(--ha-space-3, 12px);
      padding: 0;
    }
    legend,
    label.title {
      display: block;
      font-size: var(--ha-font-size-s, 13px);
      color: var(--secondary-text-color);
      margin-bottom: 4px;
    }
    input[type="text"] {
      width: 100%;
    }
    /* One control of several parts: the buttons lose their own pill and
       fill, the group draws the outline, the pressed part the primary
       fill. */
    .seg {
      display: inline-flex;
      flex-wrap: wrap;
      border: 1px solid var(--ha-color-border-neutral-quiet);
      border-radius: var(--ha-border-radius-xl);
      overflow: hidden;
    }
    .seg button {
      border: 0;
      border-right: 1px solid var(--ha-color-border-neutral-quiet);
      border-radius: 0;
      background-color: transparent;
    }
    .seg button:last-child {
      border-right: 0;
    }
    /* Under the pointer a quiet fill, not the filled button's. */
    .seg button:not(:disabled):not([aria-pressed="true"]):hover {
      background-color: var(--ha-color-fill-neutral-quiet-hover);
    }
    .seg button[aria-pressed="true"] {
      color: var(--ha-color-on-primary-normal);
      background-color: var(--ha-color-fill-primary-normal-resting);
    }
    .seg button:disabled {
      color: var(--ha-color-on-disabled-quiet);
      background-color: transparent;
      cursor: not-allowed;
    }
    .list {
      margin-bottom: var(--ha-space-2, 8px);
    }
    .checks {
      display: flex;
      flex-wrap: wrap;
      gap: 4px 16px;
    }
    .checks label {
      display: inline-flex;
      gap: 6px;
      align-items: center;
    }
    .note {
      font-size: var(--ha-font-size-s, 13px);
      color: var(--secondary-text-color);
    }
    .id {
      font-family: var(--ha-font-family-code, monospace);
      font-size: 12px;
      color: var(--secondary-text-color);
    }
    .stop {
      color: var(--error-color);
    }
  `,
  ];

  override willUpdate(changed: Map<string, unknown>): void {
    if (changed.has("rule")) {
      this.adding = { subject: [], except: [] };
      this.confirmRemove = false;
    }
  }

  private edited(): void {
    this.requestUpdate();
    this.dispatchEvent(new CustomEvent("rule-edit"));
  }

  override render() {
    const rule = this.rule;
    if (!rule) {
      return html`<p class="note">${t("rules.form.none")}</p>`;
    }
    const bad = rt.malformed(rule);
    if (bad.length > 0) {
      return html`<p class="stop">${t("rules.form.malformed", { fields: bad.join(", ") })}</p>`;
    }
    return html`
      <fieldset>
        <label class="title" for="name">${t("rules.form.name")}</label>
        <input
          id="name"
          type="text"
          .value=${rt.text(rule, "name")}
          @input=${(e: Event) => {
            rule["name"] = (e.target as HTMLInputElement).value;
            this.edited();
          }}
        />
        <div class="note">${t("rules.form.id")} <span class="id">${rt.text(rule, "id")}</span></div>
      </fieldset>
      <fieldset>
        <label class="checks">
          <input
            type="checkbox"
            role="switch"
            .checked=${rule["enabled"] === true}
            @change=${(e: Event) => {
              rule["enabled"] = (e.target as HTMLInputElement).checked;
              this.edited();
            }}
          />
          ${t("rules.form.enabled")}
        </label>
      </fieldset>
      ${this.renderWhom(rule)} ${this.renderSelector(rule, "subject")} ${this.renderSelector(rule, "except")}
      ${this.renderClasses(rule)} ${this.renderEffect(rule)}
      <button
        class=${this.confirmRemove ? "danger" : ""}
        aria-disabled=${this.hold.on}
        @click=${() => {
          if (this.hold.on) {
            return;
          }
          if (!this.confirmRemove) {
            this.confirmRemove = true;
            this.hold.start();
            return;
          }
          this.confirmRemove = false;
          this.dispatchEvent(new CustomEvent("rule-remove"));
        }}
      >
        ${this.confirmRemove ? t("rules.form.remove_confirm") : t("rules.form.remove_rule")}
      </button>
    `;
  }

  private renderWhom(rule: rt.JsonObject) {
    const w = rt.whom(rule);
    // Both profiles are offered whether or not a client of each is approved
    // yet: a rule for the remote profile is the only way to open anything
    // to it (ADR 0023, D1).
    const profiles = ["local", "remote"];
    // A client is named by its id, and the rule counts for each profile it
    // holds a grant in (ADR 0040): an id with a remote grant says so.
    const ids = [...new Map(this.clients.map((c) => [c.id, c.name])).entries()];
    const remote = new Set(this.clients.filter((c) => c.profile === "remote").map((c) => c.id));
    const chosenProfiles = w.kind === "profile" ? w.profiles : [];
    const chosenClients = w.kind === "client" ? w.clients : [];
    // A list keeps one name at least: the last one cannot be unticked, so
    // its box is disabled, and the boxes are bound live, so that a box
    // always shows what the rule names.
    const toggle = (list: string[], name: string, on: boolean): string[] => {
      if (on) {
        return list.includes(name) ? list : [...list, name];
      }
      const rest = list.filter((n) => n !== name);
      return rest.length > 0 ? rest : list;
    };
    const last = (list: string[], name: string): boolean => list.every((n) => n === name);
    return html`<fieldset>
      <legend>${t("rules.form.whom")}</legend>
      <div class="seg" role="group">
        <button aria-pressed=${w.kind === "every"} @click=${() => this.setWhom({ kind: "every" })}>
          ${t("rules.form.whom.every")}
        </button>
        <button
          aria-pressed=${w.kind === "profile"}
          @click=${() => this.setWhom({ kind: "profile", profiles: w.kind === "profile" ? w.profiles : ["local"] })}
        >
          ${t("rules.form.whom.profile")}
        </button>
        <button
          aria-pressed=${w.kind === "client"}
          ?disabled=${w.kind !== "client" && ids.length === 0}
          @click=${() => {
            const first = ids[0]?.[0];
            if (w.kind !== "client" && first !== undefined) {
              this.setWhom({ kind: "client", clients: [first] });
            }
          }}
        >
          ${t("rules.form.whom.client")}
        </button>
      </div>
      ${w.kind === "profile"
        ? html`<div role="group" aria-label=${t("rules.form.whom.profile")}>
            ${[...new Set([...profiles, ...chosenProfiles])].map(
              (p) =>
                html`<label class="checks"
                  ><input
                    type="checkbox"
                    .checked=${live(chosenProfiles.includes(p))}
                    ?disabled=${last(chosenProfiles, p)}
                    @change=${(e: Event) =>
                      this.setWhom({
                        kind: "profile",
                        profiles: toggle(chosenProfiles, p, (e.target as HTMLInputElement).checked),
                      })}
                  />
                  ${p}</label
                >`,
            )}
          </div>`
        : nothing}
      ${w.kind === "client"
        ? html`<div role="group" aria-label=${t("rules.form.whom.client")}>
            ${[...chosenClients.filter((id) => !ids.some(([known]) => known === id)).map((id) => [id, id] as [string, string]), ...ids].map(
              ([id, name]) =>
                html`<label class="checks"
                  ><input
                    type="checkbox"
                    .checked=${live(chosenClients.includes(id))}
                    ?disabled=${last(chosenClients, id)}
                    @change=${(e: Event) =>
                      this.setWhom({
                        kind: "client",
                        clients: toggle(chosenClients, id, (e.target as HTMLInputElement).checked),
                      })}
                  />
                  ${applicationLabel(id, name === id ? "" : name)}${remote.has(id) ? html` <span class="note">${t("rules.form.whom.remote_grant")}</span>` : nothing}</label
                >`,
            )}
          </div>`
        : nothing}
    </fieldset>`;
  }

  private setWhom(w: rt.Whom): void {
    if (this.rule) {
      rt.setWhom(this.rule, w);
      this.edited();
    }
  }

  private renderSelector(rule: rt.JsonObject, part: rt.SelectorPart) {
    const shown = rt.selectorLists.filter((l) => rt.values(rule, part, l).length > 0 || this.adding[part].includes(l));
    const free = rt.selectorLists.filter((l) => !shown.includes(l));
    const all = rt.selectsAll(rule, part);
    const kinds = rt.kindsOf(rule, part);
    return html`<fieldset>
      <legend>${part === "subject" ? t("rules.form.subject") : t("rules.form.except")}</legend>
      <label class="checks">
        <input
          type="checkbox"
          .checked=${all}
          @change=${(e: Event) => {
            rt.setAll(rule, part, (e.target as HTMLInputElement).checked);
            this.edited();
          }}
        />
        ${t("rules.form.all")}
      </label>
      ${repeat(
        shown,
        (list) => list,
        (list) => html`<div class="list">
          <label class="title">${t(listKey[list])}</label>
          <airlock-name-picker
            .kind=${list}
            .ids=${rt.values(rule, part, list)}
            .label=${t(listKey[list])}
            @ids-change=${(e: CustomEvent<string[]>) => {
              rt.setValues(rule, part, list, e.detail);
              this.edited();
            }}
          ></airlock-name-picker>
        </div>`,
      )}
      ${free.length > 0
        ? html`<select
            aria-label=${part === "subject" ? t("rules.form.add_condition") : t("rules.form.add_exception")}
            @change=${(e: Event) => {
              const el = e.target as HTMLSelectElement;
              const list = el.value as rt.SelectorList;
              el.value = "";
              if (list) {
                this.adding = { ...this.adding, [part]: [...this.adding[part], list] };
              }
            }}
          >
            <option value="">
              ${part === "subject" ? t("rules.form.add_condition") : t("rules.form.add_exception")}
            </option>
            ${free.map((l) => html`<option value=${l}>${t(listKey[l])}</option>`)}
          </select>`
        : nothing}
      ${kinds.length > 1
        ? html`<p class="note">
            ${t(part === "subject" ? "rules.form.only_all" : "rules.form.except_only_all", {
              kinds: kinds.map((l) => t(listKey[l])).join(", "),
            })}
          </p>`
        : nothing}
    </fieldset>`;
  }

  private renderClasses(rule: rt.JsonObject) {
    const chosen = rt.classes(rule);
    const offered = [...this.classes.map((c) => c.class), ...chosen.filter((c) => !this.classes.some((o) => o.class === c))];
    return html`<fieldset>
      <legend>${t("rules.form.classes")}</legend>
      <div class="checks">
        ${offered.map(
          (c) => html`<label>
            <input
              type="checkbox"
              .checked=${chosen.includes(c)}
              @change=${(e: Event) => {
                const on = (e.target as HTMLInputElement).checked;
                rt.setClasses(rule, on ? [...chosen, c] : chosen.filter((x) => x !== c));
                this.edited();
              }}
            />
            ${classLabel(c)}
          </label>`,
        )}
      </div>
      ${this.closedToRemote(rule, chosen)
        ? html`<p class="note">${t("rules.form.remote_closed")}</p>`
        : nothing}
    </fieldset>`;
  }

  // closedToRemote says the rule names the remote profile with a class
  // closed to it before the rules: for that class the rule decides nothing
  // (ADR 0023).
  private closedToRemote(rule: rt.JsonObject, chosen: string[]): boolean {
    const w = rt.whom(rule);
    return (
      w.kind === "profile" &&
      w.profiles.includes("remote") &&
      chosen.some((c) => this.classes.find((o) => o.class === c)?.local_only ?? false)
    );
  }

  private renderEffect(rule: rt.JsonObject) {
    const effect = rt.text(rule, "effect");
    const chosen = rt.classes(rule);
    // An effect one of the chosen classes does not take is offered all the
    // same, marked: the server refuses the draft and says why.
    const takes = (e: string) =>
      chosen.every((c) => this.classes.find((o) => o.class === c)?.effects.includes(e) ?? true);
    return html`<fieldset>
      <legend>${t("rules.form.effect")}</legend>
      <div class="seg" role="group">
        ${rt.effects.map(
          (e) => html`<button
            aria-pressed=${effect === e}
            title=${takes(e) ? "" : t("rules.form.effect_refused")}
            @click=${() => {
              rule["effect"] = e;
              this.edited();
            }}
          >
            ${effectLabel(e)}${takes(e) ? "" : " *"}
          </button>`,
        )}
      </div>
      ${takes(effect) ? nothing : html`<div class="note stop">${t("rules.form.effect_refused")}</div>`}
      ${this.wholeRefused(rule) ? html`<div class="note stop">${t("rules.form.whole_refused")}</div>` : nothing}
    </fieldset>`;
  }

  // wholeRefused says a chosen class takes a subject of all with no
  // exception, and the rule selects less or leaves something out: the
  // server refuses the draft and says why.
  private wholeRefused(rule: rt.JsonObject): boolean {
    const whole = rt.classes(rule).some((c) => this.classes.find((o) => o.class === c)?.whole ?? false);
    if (!whole) {
      return false;
    }
    const except = rule["except"];
    const leavesOut = typeof except === "object" && except !== null && Object.keys(except).length > 0;
    return !rt.selectsAll(rule, "subject") || leavesOut;
  }
}

customElements.define("airlock-rule-form", AirlockRuleForm);

declare global {
  interface HTMLElementTagNameMap {
    "airlock-rule-form": AirlockRuleForm;
  }
}

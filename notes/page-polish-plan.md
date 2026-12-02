# Page polish — plan

Planned by Fable on 2026-12-02 over `docs/page-polish-requirements` (0.38.0-dev); frontend at `baa067c` (2026-12-01). Every claim is **read** at the cited line unless marked *measured* (hand-over, or a grep count at the pin) or *unverified*. Nothing was run. Not read: the Supervisor's source and developer docs, and Web Awesome's source (`node_modules` is not installed in `../frontend`). The owner's decisions go in section 5.

## 1. Wording

### 1.1 Principle

- One word per thing, and it is the word for what the owner sees or does, not for how the page holds it.
- A softer word never hides one of three facts: denied, waits for approval, written to Home Assistant.
- An identifier (rule id, entity id, checksum, tool name) is shown second, small, after the name.
- A value the server sends raw gets a label by key; an unknown value is shown as it came (the rule of `web/src/i18n/en.ts:7-11`).
- A count has a singular.
- A protocol error speaks to the owner ("reload the page"), not to the caller.

### 1.2 Glossary

| Inside word | German | English | Meaning that must stay |
| --- | --- | --- | --- |
| Entwurf / draft | nicht angewendete Änderungen | changes not applied | nothing is in force until "Anwenden" |
| Client, MCP-Client | Anwendung | application | — |
| Klasse / class | Zugriffsart | type of access | — |
| read, control, diagnose, `configure:<x>` | Lesen, Steuern, Diagnose, "<X> ändern" | Read, Control, Diagnose, "Change <x>" | stored value unchanged |
| allow, ask, deny | Erlauben, Nachfragen, Ablehnen | Allow, Ask first, Deny | D3; stored value unchanged |
| Hash | Prüfsumme | checksum | still shown in Settings and the audit detail |
| markiert / flagged | nicht mehr erlaubt | no longer allowed | "läuft weiter, bis du es rückgängig machst" stays |
| Journal | Änderungsliste | list of changes | — |
| Not-Aus / kill switch | Angehalten | Halted | every call is denied |
| Durchspielen / Foresee | Testen | Test | nothing runs, nothing is recorded |
| Objekt | the kind's word (Automation, Skript, Szene, Helfer) | same | — |
| Domain / Domäne | Domäne (HA's German word *unverified*) | Domain | — |

### 1.3 Inventory

Lines are `web/src/i18n/de.ts`; the English key is the same.

**Jargon**

| Line | Now | German | English |
| --- | --- | --- | --- |
| 299 | Regel aus dem Entwurf entfernen | Regel löschen | Delete rule |
| 300 | Zum Entfernen aus dem Entwurf erneut drücken | Zum Löschen erneut drücken – gilt erst nach „Anwenden“ | Press again to delete – takes effect after "Apply" |
| 61, 260-261 | Entwurf | nicht angewendet | not applied |
| 218 | Entwurf verwerfen | Änderungen verwerfen | Discard changes |
| 223 | Was der Entwurf ändert | Was sich durch Anwenden ändert | What applying changes |
| 262 | Kein Entwurf: … | Keine offenen Änderungen. | No pending changes. |
| 214 | Entwurf (die Regeln als JSON) | Regeln als Text (JSON) | Rules as text (JSON) |
| 255 | Zum Entwurf hinzufügen | Hinzufügen | Add |
| 199-202, 220-228, 244-246, 254, 256, 263, 270, 282, 298, 392, 395-396 | "Entwurf" in sentences | "die Änderungen" | "the changes" |
| 97, 98, 220-221 | Hash der Regeln, Hash des Eintrags | Prüfsumme der Regeln, … des Eintrags | Checksum of the rules, … of the record |
| 100, 238, 268-269, 275, 296, 298 | Klasse(n), Art des Aufrufs | Zugriffsart(en) | Type(s) of access |
| 21, 193, 195, 315, 331, 382-384, 419 | Client, MCP-Client, jeden Client | Anwendung, alle Anwendungen | application, every application |
| 34 | Was wäre, wenn | Aufruf testen | Test a call |
| 335 | Durchspielen | Testen | Test |
| 343 | Not-Aus | Angehalten | Halted |
| 33 | Geltende Regeln (tab under Zugriff) | Was eine Anwendung darf | What an application may do |
| 35 | Was ha-airlock geschrieben hat, das wirkt | In Home Assistant geschrieben | Written to Home Assistant |
| 248, 446, 458 | markiert | nicht mehr erlaubt | no longer allowed |
| 113-114 | Die Kette ist … intakt … | Das Protokoll ist vollständig und unverändert ({count} Einträge geprüft). | The log is complete and unchanged ({count} records checked). |
| 173, 187 | Die Tokens der Anwendung funktionieren … nicht mehr | Die Anwendung hat sofort keinen Zugriff mehr | The application loses access at once |
| 364, 366 | Das Journal enthält … | Diese Änderung gibt es nicht (mehr). | That change does not exist (any more). |
| 41 | Seite (label of the bundle hash, `web/src/app.ts:579-580`) | Prüfsumme der Seite | Checksum of the page |
| 354, 363, 374, 376, 379, 382, 387-389, 397, 401, 407, 412 | "Nenne die Änderung." and the like | Die Seite hat eine unvollständige Anfrage gesendet. Lade sie neu. | The page sent an incomplete request. Reload it. |

The last row keeps one key per server key; the cause still follows through `common.error.detail` (351).

**Technical ids instead of names**

- Undo warning: `web/src/components/cell.ts:97-99` prints `what`, which is kind + object (`airlock-changes.ts:13-16`, `airlock-written.ts:317`). It becomes "die Automation „Name“", the id only when no name was read. The name is already there (`cell.ts:111-113`, `airlock-written.ts:267`).
- The kind is the raw English word on a German page: `cell.ts:114`, `airlock-written.ts:273`, de 129-135, 443-444. It gets a label by key.
- Header: version and `Regeln f970bbde` (`app.ts:440-441`) leave the header; Settings already shows both (`app.ts:571-574`).
- Rules table: id beside the name (`airlock-rules.ts:769`), "ID:" in the form (de 285), `{name} ({id})` (de 191). The id moves into the row's `title`; the form keeps it small.

**Raw values shown untranslated**

- Effect chip (`cell.ts:50`) and the rules table's badge (`airlock-rules.ts:774`).
- The effect and class filter options (`airlock-rules.ts:686`, `:690`) and the classes cell (`:773`).
- The audit's event and decision (`airlock-audit.ts:188-191`, `airlock-overview.ts:199-201`).
- The presets: English in `internal/rulestore/rulestore.go:136-158`, passed through `internal/panel/draft.go:280`, shown at `airlock-rules.ts:915`.

**Grammar and layout**

- `t()` has no plural (`web/src/i18n/index.ts:27-35`). Affected: de 302 ("1 Entitäten"), 51, 62-65, 113, 196, 212, 264, 271.
- "Domain" (103, 316) against "Domänen" (306).
- "allo w": cells carry `overflow-wrap: anywhere` (`airlock-rules.ts:220-226`) and the badge has no `white-space: nowrap` (`:331-336`).

## 2. Design

### 2.1 The frontend's controls at `baa067c`

- **Built on Web Awesome.** The frontend pins a fork, `@home-assistant/webawesome` 3.14.0-ha.2 (`package.json:66`). `ha-button`, `ha-switch`, `ha-checkbox`, `ha-input`, `ha-textarea`, `ha-tab-group` and `ha-dialog` extend or wrap it (`src/components/ha-button.ts:1,38`; `ha-switch.ts:1,46`; `ha-tab-group.ts:1,14`; `input/ha-input.ts:2`). `ha-card`, `ha-alert`, `ha-select`, `ha-icon-button`, `ha-label` and `ha-data-table` are plain `LitElement`s. Licence: Apache-2.0 (`LICENSE.md:1-3`, `package.json:40`); Web Awesome's own is *unverified*.
- **Button** (`ha-button.ts`):
  - Variants brand (default, `:39`), neutral, success, warning, danger; appearances accent, filled, outlined, plain (`:5`). The default appearance comes from the base class: *unverified*.
  - Height 40px; `s` 32, `xs` 24, `l` 48 (`:67-70`, `:83-113`). Pill radius (`:62-65`; `core.globals.ts:19`). Inline padding 16px (`:60`), weight 500 (`:61`), 14px (`:73`), 150ms background transition (`:77-78`).
  - Filled: background fill-normal, text on-normal, no border (`:234-238`). Accent: fill-loud (`:252-257`). Plain: transparent (`:205-208`). Disabled states at `:209-218`, `:243-246`, `:262-265`; hover and active at `:220-261`.
  - Values, brand light: normal `#dff3fc` with text `#009ac7`, loud `#009ac7` with white (`color/semantic.globals.ts:52-59,134-136`; `color/core.globals.ts:22,27`). Danger loud `#dc3146` (`:99`; core `:62`). The dark set is `semantic.globals.ts:196-258`.
  - Use: the confirm dialog's cancel is plain, its confirm is danger when destructive (`src/dialogs/generic/dialog-box.ts:187,206`). *Measured* by grep: 47 plain, 28 filled, 1 outlined among the explicit ones.
- **Card:** 1px `--divider-color` border, radius 12px, no shadow, header 24px at weight 400, content padding 16px (`ha-card.ts:12-22,43-50,65`).
- **Alert:** 8px padding, a 12 % tint of the type's colour, radius 4px, a 24px icon, bold title (`ha-alert.ts:93-112,143,149-175`). Ours is a left bar on grey (`airlock-rules.ts:183-188`).
- **Switch:** 48×24 track, 18px thumb, checked = fill-primary-normal with a border-primary-loud border (`ha-switch.ts:79,88-89,137-142`).
- **Input:** outlined is 32px without a label, radius 8px, card background; the default "material" is 56px with an underline (`input/ha-input.ts:87,493-524`).
- **Tabs:** the active tab is `--primary-color`, an indicator sits on a `--divider-color` track (`ha-tab-group-tab.ts:14-31`, `ha-tab-group.ts:229-238`).
- **Label chip:** 32px, radius 16px, 12px at weight 500, 1px outline; dense 20px with radius 8px (`ha-label.ts:75-86,134-135`).
- **Table:** rows 52px, header 56px, 14px text, header 12px at weight 500 (`data-table/ha-data-table.ts:1647-1649,1677,1708,1956-1958`).

### 2.2 What reaches the Ingress frame

- **No theme.** "CSS variables don't cross the iframe boundary" (`src/panels/app/ha-panel-app.ts:559-560`). The `<iframe>` carries only class, title and src (`:148-159`).
- **The only channel** is `postMessage`: `home-assistant/navigate`, `toggle-menu`, `subscribe-properties` (`:466-498`), answered with `narrow`, `route` and `safeAreaInsets` (`:511-538`). Whether this protocol is documented is *unverified*.
- **Dark mode:** the frontend sets the top document's `meta[name=color-scheme]` to `dark` (`src/state/themes-mixin.ts:159-169`). Whether the framed page's `prefers-color-scheme` follows that (the CSS rule for embedded documents) is *unverified*; item 9 measures it.
- **The frame is same-origin:** the frontend reads `iframe.contentDocument` (`:404`). So `parent.document` is reachable, and it is an undocumented internal.
- **Today:** `web/src/theme.ts:14-50` copies HA's defaults and follows `prefers-color-scheme`. The values still equal the pin (`color/color.globals.ts:15,20,40-48,343-350`), but the comment cites `9dd88a24`.
- **Button styles are written six times:** `airlock-changes.ts:82`, `airlock-what-if.ts:101`, `airlock-approvals.ts:100`, `airlock-rules.ts:165`, `airlock-clients.ts:126`, `airlock-list.ts:74`.
- **Font:** the policy has no `font-src` (`internal/panel/bundle.go:39`), so Roboto shows only where it is installed; the frontend ships `roboto-fontface` (`package.json:120`).

### 2.3 Options

| Option | What it takes | Risk |
| --- | --- | --- |
| (i) Own native elements, HA's tokens — **recommended** | One `web/src/controls.ts` stylesheet for `button`, `input`, `select`, switch, tabs, alert, chip and table; `theme.ts` grows by the palette and semantic tokens copied at the pin; the six copies go | The look drifts when HA changes; bounded by the pin comment and a re-read at each pin bump |
| (ii) Vendor HA's components | Not possible alone: the button, switch, input and tabs extend Web Awesome, so it is (iii) plus copies. Only card, alert and label are copyable (Apache-2.0, with attribution) | Copies of code that imports HA internals (`ha-alert.ts:11-16`) |
| (iii) Dependency on Web Awesome | The fork or upstream in `web/package.json`, the allow-list widened (`internal/repoguard/web_dependencies_test.go:22,29`), and HA's `--wa-*` mapping still copied (`color/wa.globals.ts:5-71`) | A fork versioned for HA's own use; a larger bundle; the supply chain grows from one package family to two |
| (iv) Read the parent frame's theme | `getComputedStyle(parent.document.documentElement)` | Undocumented internal (CLAUDE.md "Only documented APIs"); fails when the page is opened outside the frame, which is how it is measured |

**Recommendation: (i). It is the best architecture.**

- **Better than the comparison targets:** an Ingress page gets no theme, so every app copies or ignores HA's look. HA's token names with the pinned values is the one approach that tracks the source by citation.
- **Better than before:** one stylesheet instead of six; tokens for hover, active, disabled and focus instead of ad-hoc colours.
- **Right cut:** native elements keep form submission, focus and accessibility; the page stays lit-only with no run-time code.
- **Objection on record:** a user's custom theme (primary colour) is not followed under any documented option.

**Dark mode and the selected theme**

- Tokens become one table with `light-dark()`, switched by `color-scheme` on the host. Browser support in the companion apps' WebViews is *unverified*; the fallback is today's media block plus a host attribute.
- Default: follow `prefers-color-scheme`.
- D2 adds an appearance setting (auto / light / dark) beside the language (`app.ts:583-599`), so an HA profile set to dark on a light system can be matched. It is stored where the language is.

## 3. Slices

Two pull requests; each rebuilds `internal/panel/dist`, so each needs a `config.yaml` bump and a CHANGELOG entry.

**PR 1 — wording (0.39.0-dev)**

1. **Plurals.** `web/src/i18n/index.ts` gets `tn(key, count, params)` over `Intl.PluralRules(lang)`, with `.one` / `.other` keys in `en.ts` and `de.ts`. Guard W1, `i18n.test.ts` (`node --test`, in `make web`): "1 Entität", "2 Entitäten". Bite: the `select` call.
2. **Glossary.** `en.ts` and `de.ts` per section 1; the comment `de.ts:9-10` is rewritten. Guard W2, a `node:test` over both catalogues: no value contains Entwurf, Hash, Klasse (outside Geräteklasse), Client, Journal or markiert, nor their English words. Bite: one string put back.
3. **Value labels.** New `web/src/labels.ts` for effect, class, kind, event and decision, with the raw value as fallback. Used at the places of section 1.3. The chip and badge get `white-space: nowrap`; the two effect styles (`cell.ts:12-28`, `airlock-rules.ts:331-345`) become one.
4. **Presets.** Keys `preset.<id>.name` and `.description`; the server's text is the fallback. Guard W3, a Go test: every id of `rulestore.Presets()` has both keys in `en.ts`, on the pattern of the existing server-key check (which test that is: *unverified*).
5. **Undo warning and titles.** `Undo.what` is built from the kind's label and the name (`cell.ts`, `airlock-changes.ts:13-16`, `airlock-written.ts:317`).
6. **Header and ids.** `app.ts:440-441`, `airlock-rules.ts:769`.

*Measured after the update, German and English:*

- A text scan of the seven areas and all tabs finds none of W2's words. Control: the same scan on 0.38.0-dev finds "Entwurf".
- A rule naming one entity reads "1 Entität". Control: two read "2 Entitäten".
- The presets are German. Control: `lang=en` shows English.
- The first undo press names the automation by its name. Control: an item without a read name shows the id.
- The effect badge has one client rect at 1280 and 800px. Control: 0.38.0-dev has two.

**PR 2 — controls (0.40.0-dev)**

7. **Tokens.** `theme.ts`: palette and semantic tokens, light and dark, cited at `baa067c`; the stale commit in its header corrected.
8. **Controls.** New `controls.ts`, and the six button blocks removed. The mapping:
   - accent brand = the view's one main action (Anwenden, Freigeben, Testen);
   - accent danger = Alle Tool-Aufrufe anhalten, Zugriff widerrufen, the undo's confirm, and Anwenden when it loosens;
   - plain = Abbrechen and secondary actions;
   - filled neutral = the rest.

   A two-press confirm keeps its text and turns danger on the second press.
9. **Card, alert, tabs, switch, inputs, table, chips** per section 2.1. Files: `airlock-card.ts`, `app.ts:153-200`, `airlock-list.ts:51-160`, `airlock-rules.ts:155-345`, `airlock-rule-form.ts`, `airlock-name-picker.ts`. The rules table's "An" checkbox (`airlock-rules.ts:755-763`) becomes a `role="switch"`.
10. **Appearance setting, if D2 says so.** `internal/prefs`, the preferences route, `app.ts`; one more CHANGELOG line. Not a security path.

*Measured headless, computed styles:*

- The main button is 40px high, radius ≥ 20px, background `rgb(0,154,199)`; the danger one `rgb(220,49,70)`; the card radius 12px.
- With `colorScheme: "dark"` the body is `rgb(17,17,17)`. Control: light gives `rgb(250,250,250)`.
- **Framed in Home Assistant**, profile dark and emulated system light: `matchMedia("(prefers-color-scheme: dark)")` inside the frame. This settles the *unverified* point of 2.2.
- No CSP violation in the console.
- Text contrast on each button variant ≥ 4.5:1 in both schemes.
- Control for the whole PR: the same probes on 0.39.0-dev fail (button 4px radius).

## 4. Decisions put to the owner

All independent.

1. **How the controls get HA's look.** Recommended: (i) own native elements with HA's token names and pinned values. Alternatives: (iii) a Web Awesome dependency; (iv) read the parent frame's theme.
2. **Dark mode.** Recommended: follow the browser, plus an appearance setting (auto / light / dark) beside the language. Alternatives: browser only; the parent's theme (falls with D1 iv).
3. **The rule effects' words.** Recommended: "Erlauben / Nachfragen / Ablehnen" as labels, stored `allow / ask / deny` unchanged and visible in text mode. Alternatives: keep English; both.
4. **The word for the draft.** Recommended: "nicht angewendete Änderungen", badge "nicht angewendet". Alternatives: keep "Entwurf" with an explaining sentence; "ungespeicherte Änderungen".
5. **Presets in the page's language.** Recommended: the page translates by preset id. Alternatives: the server renders them in the stored language; keep English.
6. **Font.** Recommended: no font file, system sans-serif where Roboto is missing. Alternative: bundle Roboto.
7. **Icons in alerts and buttons.** Recommended: copy the few MDI path strings HA's alert uses (`ha-alert.ts:18-23`) with attribution (MDI's licence *unverified*). Alternatives: no icons; `@mdi/js` as a dependency.
8. **The cut.** Recommended: two pull requests, wording then controls. Alternative: one pull request.

## 5. The owner's decisions

Taken on 2026-12-02 in the wizard; every recommendation of section 4 was chosen.

- D1: (i) own native elements with HA's token names and the values at `baa067c`.
- D2: follow the browser, plus an appearance setting (auto / light / dark) beside the language — item 10 is in.
- D3: "Erlauben / Nachfragen / Ablehnen" (en: Allow / Ask first / Deny) as labels; stored `allow / ask / deny` unchanged.
- D4: "nicht angewendete Änderungen", badge "nicht angewendet".
- D5: the page translates presets by id; the server keeps one set.
- D6: no font file; Roboto where installed, else the system sans-serif.
- D7: copy the few MDI path strings of `ha-alert.ts:18-23` with attribution; MDI's licence is checked first (and goes to `THIRD-PARTY-NOTICES.md` if it must travel).
- D8: two pull requests: wording (0.39.0-dev), then controls (0.40.0-dev).
- D9 (2026-12-02, while building PR 2): the frontend's accent brand button (white on primary-40, `ha-button.ts:252-257`, `semantic.globals.ts:57-59`) measures 3.26:1 and fails item 9's 4.5:1. The owner chose the recommended fix: the page's main action is filled with primary-30 (6.38:1), hover primary-20; the divergence is stated in `web/src/theme.ts`.

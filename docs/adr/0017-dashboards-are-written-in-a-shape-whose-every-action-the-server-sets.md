# ADR 0017 — Dashboards are written in a shape whose every action the server sets

Status: accepted, 2026-12-06. Takes the decision ADR 0008 deferred
(decision 2, "Dashboards get their own ADR") and replaces what remained
of ADR 0006's *Dashboards*: the release by URL path and the line-by-line
difference are not built (the approval shows ADR 0006's difference of
the state before and after, as for every kind), and "no tool creates or deletes a dashboard"
(ADR 0006) is reversed, as ADR 0008 step 7 reversed it for the other
kinds. The owner chose the slice and decided D4b (the Never row names
dashboard resources) on 2026-12-06; every other decision is decided by
default (recommendation) and listed in `notes/decisions.md`. The plan
with the options is `notes/adr0017-dashboards-plan.md`; the reference
facts are in `notes/adr0017-dashboards-fact-note.md`, read by Fable at
Core `7cabde12812` and frontend `eb666715ed2`. Core paths are relative
to `homeassistant/`, frontend paths to `src/`; ha-airlock lines are of
`a8789ce`.

## Context

A dashboard is configuration a **human** later looks at and taps. Nothing
it does runs on ha-airlock's connection: a card's action calls the
service on the connection of whoever looks at the dashboard
(`panels/lovelace/common/handle-action.ts:180-196`,
`state/connection-mixin.ts:113`, `:132-133`). The gate sees the
write and never the act. What Core and the frontend do, as read:

- **The save replaces the whole config, unchecked and without a
  concurrency token.** `lovelace/config/save` takes `url_path` and
  `config` (`components/lovelace/websocket.py:149-166`); the storage
  dashboard keeps what it is given (`components/lovelace/dashboard.py:156`).
  Deleting a dashboard deletes its config
  (`components/lovelace/__init__.py:193-195`).
- **Resources are code in every viewer's browser**: a resource is loaded
  as a `<script>` (`common/dom/load_resource.ts:4-36`). A top-level
  `resources` key in the config of the default dashboard (`url_path`
  absent or null) is imported as resources at the first resource load
  of a run (`components/lovelace/websocket.py:109-111`) when no resource
  store exists (`components/lovelace/resources.py:99-100`) and no
  dashboard `lovelace` exists (`components/lovelace/websocket.py:49-52`);
  inferred from the lines, not run.
- **A YAML dashboard** refuses a save (`dashboard.py:73-79`); its read
  returns `!secret` values resolved (`dashboard.py:254-257`), and a forced
  read can fire `lovelace_updated` (`dashboard.py:239-240`).
- **`lovelace_updated` carries only the `url_path`**
  (`dashboard.py:88`) and fires for ha-airlock's own saves too.
- **An absent action key is not "no action"**: the frontend takes
  `more-info` for a gesture whose key is missing
  (`handle-action.ts:42-54`); `action: "none"` matches no case of the
  dispatch (`handle-action.ts:108-209`). The more-info dialog controls,
  a lock's for one (`dialogs/more-info/controls/more-info-lock.ts:66`). Rows switch by their entity's domain
  (`panels/lovelace/create-element/create-row-element.ts:64-98`).
- **Nothing in a config restricts.** A view's `visible`
  (`panels/lovelace/hui-root.ts:481-485`), a card's `visibility`
  (`panels/lovelace/common/validate-condition.ts:57-127`) and an action's
  `confirmation` (`handle-action.ts:56-106`) are decided in the browser;
  `lovelace/config` has no administrator check (`websocket.py:130-146`).
- **Not every config can be read for what it names**: strategies,
  `custom:` cards, templates, area cards and targets by area, device or
  label are expanded in the browser at view time.

ha-airlock knows `KindDashboard` but no tool for it, and the kind does
not act (`internal/catalog/catalog.go:56`, `:62-64`). The rules know four
target kinds, none a dashboard (`internal/rules/rules.go:216-227`).

## Decision

1. **Six tools, one per Core write** (D1). R0: `dashboard_list`
   (`lovelace/dashboards/list`) and `dashboard_get` (the list, then
   `lovelace/config` with the `url_path`, never `force`). R2:
   `dashboard_create` (the dashboard and its config in one change: a
   dashboard without a config shows a default the frontend generates on
   `config_not_found` (`src/panels/lovelace/ha-panel-lovelace.ts:373-375`,
   `:513-517` @eb666715ed2), at that commit one `sections` view with one
   heading card and no entity (`src/panels/lovelace/views/default-view.ts:5-12`,
   `default-section.ts:3-18`); measured on the test instance as a user
   who is not an administrator: one heading card, no entity, M15),
   `dashboard_update` (the panel fields `title`, `icon`,
   `show_in_sidebar`, `require_admin`), `dashboard_save` (the config,
   whole) and `dashboard_delete`. A dashboard is named by its `url_path`
   (a hyphen is required, `dashboard.py:291-294`). Its id is not the
   `url_path`: Core slugifies it and appends `_2`, `_3` on a collision
   (`dashboard.py:305-309`, `helpers/collection.py:96-106`; measured on
   the test instance, `airlock-m9` → `airlock_m9`), so a tool that sends
   `lovelace/dashboards/update` or `…/delete` takes the id from the list
   it reads in the same call, matched by `url_path`, and the journal's
   key is the `url_path`. `allow_single_word` and `mode` are never sent; `lovelace/config/delete` is declared by no
   tool. If the save of a creation fails, the tool deletes the dashboard
   again and ADR 0016 decides what is recorded.
2. **A dashboard is a target of its own**: `rules.TargetDashboard`, its
   id the `url_path`. No selector reaches it, so only a rule over `all`
   for the class matches (`internal/rules/rules.go:279-282`): `read` for
   the two R0 tools, `configure:dashboard` for R2, which no rule may
   `allow` (ADR 0007). A `dashboards` selector is a later, additive step.
3. **The accepted shape is a closed table** (D2), checked by
   `content.Dashboard`, pure, in the form of the scene check. What the
   table does not hold is refused with its place
   (`views[1].sections[0].cards[2].type`).
   - Top level: exactly `views`.
   - View: `title`, `path`, `icon`, `type` (`sections` or `masonry`),
     `max_columns`, and `sections` for a sections view or `cards` for a
     masonry view, never the other: a sections view shows its `cards`
     only in edit mode (`panels/lovelace/views/hui-sections-view.ts:396-400`),
     and a masonry view does not render `sections` (inferred).
   - Section: `type: grid`, `column_span`, `cards`.
   - Card, first cut: `heading` (`heading`, `heading_style`, `icon`),
     `tile` (`entity`, `name` as a string, `icon`, `color` from the
     frontend's closed set of colour names, `vertical`, `control`),
     `entities` (`title`, `entities` of `{entity, name, icon}`). No
     `custom:`, no `visibility`, no key the entry does not name, no
     template mark in any string. Each entry was read at the pinned
     frontend (`notes/adr0017-card-entries-fact-note.md`): a heading has
     only a tap gesture and no badge without its key
     (`panels/lovelace/cards/hui-heading-card.ts:68-75`, `:121-122`,
     `:141`); a tile renders no feature without `features`
     (`panels/lovelace/card-features/common/feature-layout.ts:19-24`); a
     row's `type` overrides its domain's row
     (`panels/lovelace/create-element/create-element-base.ts:290-298`),
     and an entities card shows a header toggle unless
     `show_header_toggle: false` (`panels/lovelace/cards/hui-entities-card.ts:37-51`).
   - Each further card, row, action or domain is an entry that lands
     with a read of its element at the pinned frontend.
4. **Every action key is the server's.** The client never supplies
   `tap_action`, `hold_action`, `double_tap_action`, `icon_*_action` or
   `features`; a config carrying one is refused. The tool writes every
   action key of the card type itself: `none`, or `toggle` where the
   client asked for it through `control: toggle` on a `light`, `switch`
   or `input_boolean`. The stored config has no gesture that falls
   through to `more-info`. On a tile whose icon toggles, the icon's
   hold and double tap are stored as `none` and so are not bound
   (`hasAction` is false for `none`, `src/panels/lovelace/common/has-action.ts:4-6`;
   `hui-tile-card.ts:323-324`), and the action handler then ends a hold
   and each click of a double tap as a tap
   (`common/directives/action-handler-directive.ts:286-287`, `:313-314`
   @eb666715ed2) — read at the pin; measured on the instance's frontend
   (M5): a hold on that icon switches the entity once and a double tap
   twice. No stored key makes them inert while the
   tap toggles; they act on the same entity, decided for `control`. It also writes `show_header_toggle: false` on
   an `entities` card and `type: simple-entity` on each of its rows.
   `more-info` is not accepted in the first cut: the dialog controls.
5. **Every entity is decided** (D2): literal entity ids only; the lock
   minimum and an entity Home Assistant does not know are refused
   everywhere, the indirect domains in a control position. An entity in
   a display position is decided for `read`, one in a control position
   for `control`, for the writing client, when parked and again when
   repeated (ADR 0008, *Deciding*). The approval lists each entity as
   "shown" or "can be switched".
6. **A dashboard acts, and what cannot be read is not touched** (D3).
   `Acts()` is true for `KindDashboard`. `dashboard_get` returns the
   config only when the check reads it whole and every entity it names
   is allowed the client for `read`; otherwise the panel fields and
   `content_withheld: true`, never a part. A state before that the
   check refuses is neither replaced nor deleted, because its undo
   would write it back. An absent config is an empty state before.
7. **Resources are never reached** (D4). `lovelace/resources` joins the
   command floor `neverCommands` (`internal/catalog/endpoint.go:20`); as
   a prefix it covers the list, which performs the import, and the three
   writes, so no tool can declare them (`endpoint.go:127-131`). The
   **Never** row of `CONCEPT.md` §4 names dashboard resources as code
   execution (owner's decision D4b).
8. **A YAML dashboard is listed, never read and never written** (D5).
   Every tool that names an existing dashboard (`get`, `update`, `save`,
   `delete`) reads the list first and refuses, before any other command,
   a `url_path` that is not listed with `mode: storage`;
   `dashboard_create` reads the list and refuses a listed `url_path`. Core never resolves a `!secret` for ha-airlock; its
   own refusal of the save is the second floor. Amended by ADR 0048:
   the list every tool reads holds the url_paths learned as YAML in
   this Core run as `yaml`, whatever Core lists, since a third party can
   make Core list a YAML dashboard as stored (*Known weakness*).
9. **The default dashboard is not addressable** (D6). `url_path` is a
   required non-empty string in every schema and every command sent;
   the default is reached only as the listed dashboard `lovelace`, like
   any other. The import of decision 7 has two floors: the default is
   unreachable, and a top-level `resources` is refused by the shape.
10. **The write is bound to the state before by read, compare, write**
    (D7). The approval is bound to the hash of the state before (ADR
    0006); `Apply` reads once more immediately before the save and
    writes nothing when the config differs (`*catalog.NotWritten`);
    `Left` reads back what Core holds.
11. **Undo per tool, no new mechanism** (D8). A save is undone by saving
    the config before, an absent before by saving `{"views": []}`, not
    by `lovelace/config/delete`: the frontend itself removes a config
    by saving the default it generates (`lovelace.deleteConfig`,
    `src/panels/lovelace/ha-panel-lovelace.ts:479-496`, called from
    `src/panels/lovelace/hui-editor.ts:216` @eb666715ed2) and never sends
    the command, whose data function has no caller
    (`src/data/lovelace/config/types.ts:56-63`); Core's tests send it
    only to see it fail (`tests/components/lovelace/test_dashboard.py:132-136`
    @7cabde12812). An undo built on it would have no caller that works. An update is undone by the fields before; a creation by
    deleting the dashboard; a deletion by creating it under the same
    `url_path` and saving its config, refused when the `url_path` is a
    panel again. If that save fails, the dashboard is deleted again and
    ADR 0016 decides what is recorded. Every undo is refused when the state held is not the
    state after, or the state ha-airlock's own undo of a later change
    of the same dashboard left, read back and kept by the journal
    (`changes.Undo.Left`), where that later change started from the
    state after.
12. **The page flags a written dashboard** (D9) as ADR 0008 step 6 does
    for the other acting kinds: a rule tightened after the write shows
    on the "what acts" card with the rule and the place; a dashboard
    that no longer passes the check shows as changed since. The registry
    watcher (ADR 0007 step 7) does not watch dashboards (D10): no
    registry change opens one.

## Order of building

1. This ADR and `CONCEPT.md` §4.
2. `content.Dashboard`, the floor, `rules.TargetDashboard` — nothing
   served changes.
3. The six tools, `Acts()`, the gate's mapping, journal and undo, the
   composition-root tests — `0.55.0-dev`.
4. The page — `0.56.0-dev`.

## Guards

Each is accepted by its bite proof (`CLAUDE.md`, *Testing*); the plan,
section 4, names the bite line of each.

- The resource commands are on the floor:
  `TestNoEndpointDeclaresADashboardResourceCommand`.
- What the table does not hold is refused, with its place:
  `TestDashboardRefusesWhatItCannotRead`.
- A stored config carries every action key, `none` outside an accepted
  control: `TestDashboardConfigWritesEveryActionKeyItself`.
- Every named entity is decided, when parked and when repeated:
  `TestServedDashboardWriteDecidesEveryEntityItNames`,
  `TestServedDashboardApprovedIsDecidedAgainWhenRepeated`.
- A YAML dashboard's config is never requested:
  `TestServedDashboardToolsNeverReadAYAMLDashboard`.
- The default and `force` are never sent:
  `TestServedDashboardToolsAlwaysNameTheDashboard`.
- What the check cannot read is neither returned nor written over:
  `TestServedDashboardGetWithholdsWhatItCannotRead`,
  `TestServedDashboardIsNotWrittenOverWhatCannotBeRead`.
- The binding: `TestServedDashboardSaveIsBoundToTheStateBefore`.
- Undo: `TestServedDashboardChangeIsUndone`,
  `TestServedDashboardUndoIsRefusedWhenChangedSince`,
  `TestServedDashboardDeletionIsNotUndoneOverANewPanel`.
- One end-to-end test per policy decision per tool:
  `TestServedDashboardToolsFollowTheRules`.
- The existing catalogue-wide guards cover the six tools:
  `TestServedToolsSendHomeAssistantOnlyWhatTheyDeclare`,
  `TestServedChangeSendsHomeAssistantOnlyWhatItDeclaresWhenWrittenAndUndone`,
  `TestEveryWritingToolRecordsALostAnswerAsUnknown`.
- The page: `TestWrittenFlagsADashboardARuleNoLongerAllows`,
  `TestServedWrittenShowsADashboard`.

## Consequences

- The owner's own dashboards with custom cards, strategies (Core's
  generated map dashboard among them, `components/lovelace/__init__.py:311-312`)
  or any action are neither readable nor writable by ha-airlock. It works
  on the dashboards it wrote and on those as plain as its table.
- The first cut is small: three card types, one action on three
  domains. A client that wants more gets a refusal that names the place;
  each extension is an entry with a read.
- `require_admin` is shown as what it is: it hides the sidebar entry
  and does not protect the content. Measured (M7, M7b): a user who is
  not an administrator reads the config of a `require_admin` dashboard
  by `lovelace/config` and is refused its save (`unauthorized`);
  `lovelace/dashboards/list` lists the dashboard to them; their
  sidebar shows no entry for it (no administrator was compared) and its
  URL sends them to `/home/overview`.
- A dashboard's config is not more private than before: any user of the
  house can read it in Home Assistant (`websocket.py:130-146`). What
  ha-airlock adds is that it does not show the model what the rules do
  not allow.

## Known weakness

- **Decision 8 trusts a mode a third party can overwrite.** Measured
  above: after an administrator sends `lovelace/dashboards/update` on a
  stored dashboard that a YAML dashboard of the same url_path hides,
  Core lists the YAML dashboard as `storage` until it restarts, and
  `dashboard_get` returns what the YAML file resolves, a `!secret`
  included. No command of Core's interface tells that dashboard from a
  stored one; the frontend's list does not show the hidden id either.
  Closed by ADR 0048: the mode is learned per Core run, and only a
  reading after Core's start can unlearn it; its residuals are listed
  there.

- **One round trip of overwriting.** Between `Apply`'s read and Core's
  store (`dashboard.py:156`) lies one round trip. A save from the
  owner's editor in that window is overwritten, the journal's state
  before does not hold it, and no undo brings it back. The same holds
  for an undo, and for `dashboard_update` against a panel edit of the
  same field. Core's interface has no token that could close it; the
  right design is a hash on Core's save, which is not this project's to
  ship.
- **"Display-only" is a claim about the frontend at `eb666715ed2`.** A
  later frontend may give a card a new gesture or a new default; a stored
  config cannot defend against that. The table names the frontend commit
  it was read at, and the measurement repeats the claim per entry on the
  instance's version.
- **An absent state before is not restored exactly**: the undo leaves an
  empty config where there was none. An earlier change of the
  dashboard can still be undone over it while no later change of the
  dashboard stands and the journal holds what the undo left, read back
  (decision 11); where that read failed, or the entry was cut, the
  earlier change stays refused.

## Better than others, better than before, the right cut

- **Better than others.** A server that forwards `lovelace/config/save`
  hands the model the browser of every user of the house: any service,
  any label on the button, code through a resource. Here the server
  writes every part that acts, and the client names entities the rules
  decide. The frontend's own editor has the same overwriting window and
  does not say so.
- **Better than before.** ADR 0006 planned a release by URL path and a
  line difference: it would have shown the owner a `call-service` and
  trusted the reading. This refuses it, decides every entity under the
  rules the other kinds use, and keeps resources out by a compile-time
  floor.
- **The right cut.** `content` reads, pure and without rules; `catalog`
  composes the action keys and sends; `gate` decides, binds, journals;
  `rules` gains one target kind and no selector. No new package, no new
  dependency, no new endpoint kind. One check governs read, write, undo
  and the page.

## Measured

On the test instance (Core 2026.12.0, its frontend), as a user in
`system-users` logged in through the login page; the log is
`notes/adr0017-dashboards-plan.md` §10.

- **The card entries (M5).** Tap, hold and double tap on the heading,
  a display tile (card and icon), a tile with `control: toggle` (card
  and icon) and an entities row: no dialog, no service call, the URL
  unchanged, except the control icon (decision 4). The control: on a
  copy whose keys were `more-info` (the heading: `navigate`), every one
  of these gestures opened the dialog or navigated, or switched (the
  control icon's tap, kept `toggle`).
- **The viewer in the context (M6).** The state switched by the
  control icon carries the viewer's user id; switched by ha-airlock's
  control tool, the App's user; by the administrator's token, the
  administrator: three ids.
- **The instance's frontend switched by `input_boolean.turn_on` /
  `turn_off`.** `toggleEntity` at the pin calls `<domain>.toggle` when
  the domain has one (`src/panels/lovelace/common/entity/toggle-entity.ts:13-15`
  @eb666715ed2), and Core registers `input_boolean.toggle`
  (`homeassistant/components/input_boolean/services.py:43-45`
  @7cabde12812); so the instance's frontend is, inferred, not the pin.
  Either call acts on the decided entity only.

On the test instance (Core 2026.12.0, App 0.55.0-dev, 2026-12-06), with
the administrator's token (`notes/adr0017-dashboards-plan.md` §9):

- **A YAML dashboard by its id (M2, M3).** `lovelace/dashboards/update`
  and `…/delete` with `airlock_yaml` and with `airlock-yaml` answer
  `not_found: Unable to find dashboard_id`; `lovelace/config/save`
  answers `error: Not supported`; the list holds it with `mode: yaml`.
  Control: `update` of a storage dashboard by its id succeeds.

On the test instance (Core 2026.12.3, App 0.112.1, 2026-12-21), with the
administrator's token; `configuration.yaml` put back afterwards:

- **The legacy key no longer makes the default a YAML dashboard.** With `lovelace: mode: yaml`
  and a `ui-lovelace.yaml` holding a canary title, after a restart:
  `check_config` answers `valid`; the log holds, at the restart, "The
  'mode' option near /config/configuration.yaml:18 has been removed,
  please remove it from your configuration" (level `ERROR`); the list
  holds no entry for the default; `lovelace/config` without `url_path`
  answers `config_not_found`, as before the change; `lovelace/info`
  answers `resource_mode: storage`. Control: a YAML dashboard
  `airlock-m48` declared on the same file in the same restart returns
  the canary. Core drops the key in its schema
  (`components/lovelace/__init__.py:89`) and sets the default up as a
  storage dashboard (`:128`) @357c709e39a, since `b7f46b8c927` (#191958,
  first in 2026.12.0). A YAML dashboard declared under `dashboards:` at
  the url_path `lovelace` still replaces the default (`:243-245`), and
  `lovelace/config` without `url_path` resolves to it
  (`websocket.py:46-52`): read, not measured. It is listed as any YAML
  dashboard and refused by decision 8; the default without a url_path is
  never addressed (decision 9).
- **A reload does not add or remove a YAML dashboard.** With
  `airlock-m48` renamed to `airlock-m48b` in `configuration.yaml` and
  Core running, `homeassistant.reload_all` succeeded and
  `lovelace.reload_resources` answered `service_validation_error`
  ("Dashboard resources can only be reloaded when they are configured in
  YAML"); the list still held `airlock-m48`, `lovelace/config` read it,
  and `airlock-m48b` answered `config_not_found: Unknown config
  specified`. Control: after a restart the list held `airlock-m48b` and
  no `airlock-m48`. Core reads the YAML dashboards only in its setup
  (`components/lovelace/__init__.py:172`, `:227-230`) and registers no
  service but `reload_resources` (`services.py:55-61`) @357c709e39a.
- **A third party's command changes the mode the list shows (found).**
  A storage dashboard `airlock-m48s` created first (id `airlock_m48s`),
  then a YAML dashboard on the same url_path declared, reading a file
  with `!secret m11_canary`; after a restart Core logs "Cannot register
  panel at airlock-m48s, it is already defined in <…LovelaceYAML…>" and
  lists it once, `mode: yaml`: `dashboard_get` is refused (decision 8;
  the control). Core keeps the stored item in its collection, unlisted
  (`components/lovelace/__init__.py:201-210`, the list is built from the
  dashboards it set up, `dashboard.py:328-342` @357c709e39a). With the
  administrator's token, `lovelace/dashboards/update` on the hidden id
  succeeded; Core set the stored item as the YAML dashboard's listed
  config (`__init__.py:217-222`): the list showed `airlock_m48s`,
  `mode: storage`, and `lovelace/config` still read the YAML file,
  the secret resolved. `dashboard_get` through ha-airlock then sent
  `lovelace/config`; with the file in the shape ha-airlock writes
  (a masonry view, a heading `!secret m11_canary`, tap `none`) its
  result held `heading: canary-secret-4b7e`. With the file's view
  without `type` the config was withheld (`config.views[0].type: one of
  sections, masonry`), the canary in no result and not in the audit
  log. `lovelace/dashboards/delete` on the hidden id answered `error:
  Not supported` and the YAML dashboard was gone from the list
  (`__init__.py:193-195`). ha-airlock never sends either
  command for it: every id it sends is read from the list
  (`internal/catalog/dashboards.go:209-227`), which does not hold the
  hidden one. *Known weakness* below.

## Unverified

- Core's permission check on a card's service call: M6 reads the user
  in the state's context, not the check.
- That `render_template` has no per-user limit, and the fields of
  `HassServiceTarget`: neither is reachable, no template and no target is
  accepted.
- The resource import of decision 7 as behaviour (read, not run).
- A Core before 2026.12.0 with the default in YAML mode, as behaviour. Read
  at 2026.8.0, 2026.9.0, 2026.10.0 and 2026.11.0: Core adds it as a YAML
  dashboard `lovelace` (`components/lovelace/__init__.py:207-224` @2026.8.0),
  without an id (`:214-223`, `dashboard.py:52-53` @2026.8.0), listed with
  `mode: yaml` (`dashboard.py:337-343` @2026.8.0), and
  `lovelace/config` without `url_path` reads the same file
  (`websocket.py:49-54` @2026.8.0). Decision 8 refuses it by its mode,
  decision 9 never sends the request without `url_path`; a stored item on
  the same url_path is the case of ADR 0048, with its limit. From 2026.12.0
  on the legacy key is dropped (*Measured*).
- A YAML dashboard at the url_path `lovelace` (read, not measured).
- The card entries on a later frontend: measured on the instance's
  only (above). That Core registers `toggle` for `light` and `switch`
  is not read here.
- Who sends `config` as a string; a string state before is refused by
  decision 6 whoever sent it.
- Whether `lovelace_updated` names a user in its context.

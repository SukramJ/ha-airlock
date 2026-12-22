# Plan: dashboards in R2 (ADR 0017, 0.55.0-dev)

Planned by Fable on 2026-12-06, read-only. Fact base:
[`adr0017-dashboards-fact-note.md`](./adr0017-dashboards-fact-note.md)
(Core `7cabde12812`, frontend `eb666715ed2`; cited below as **FN §n**
where the note already carries the line). Lines read for this plan
beyond the note are cited in full, at the same commits. ha-airlock read
at `a8789ce`. R = read at the line, I = inferred, U = unverified.
**Nothing was run for this plan.**

Core paths are relative to `homeassistant/`, frontend paths to `src/`.

## 0. Read vs inferred (beyond the fact note)

- An action key that is absent is not "no action": `handleAction` takes
  `more-info` whenever the key for the gesture is missing, for tap, hold
  and double tap alike (`panels/lovelace/common/handle-action.ts:42-54`).
  `hasAction` is false only for `action: "none"`
  (`panels/lovelace/common/has-action.ts:4-6`). R. Hence a position is
  display-only only with **every** action key present and `none`. I.
- The tile card merges `getTileActionDefaults(entity)` under the config
  (`panels/lovelace/cards/hui-tile-card.ts:122-125`) and has a second key
  family `icon_tap_action`, `icon_hold_action`, `icon_double_tap_action`
  (`:183-195`, `:323-324`). R. What the defaults are: U (function not
  read).
- The heading card defaults `tap_action` to `none`
  (`panels/lovelace/cards/hui-heading-card.ts:68-75`). R. Its badges act
  (FN §4).
- An entities row of type `simple-entity` exists and is always loaded
  (`panels/lovelace/create-element/create-row-element.ts:22`); the generic
  row shows a pointer and takes `more-info` unless `tap_action` is `none`
  (`panels/lovelace/components/hui-generic-entity-row.ts:110-131`). R.
  That an explicit row `type` overrides the domain's row: U
  (`create-element-base.ts` not read).
- A config is `{background?, views[]}` or `{strategy}`; `resources` is
  the legacy key (`data/lovelace/config/types.ts:12-23`). A view has
  `type`, `badges`, `cards`, `sections`, `background`, `visible`,
  `header`, `footer`, `sidebar`, or is `{strategy}`
  (`data/lovelace/config/view.ts:59-89`); a section has `type`, `cards`,
  `badges`, `visibility`, or is `{strategy}`
  (`data/lovelace/config/section.ts:15-37`). R.
- `url_path` absent or `None` reaches the dashboard `lovelace` or
  `dashboards[None]` (`components/lovelace/websocket.py:44-52`); a
  `url_path` string reaches exactly that dashboard (`:53-54`). R.
- A new dashboard's id is its `url_path`
  (`components/lovelace/dashboard.py:305-309`); a `url_path` that is
  already a panel is refused (`:296-301`). R.
- ha-airlock: `KindDashboard` exists, does not act, and has no tool
  (`internal/catalog/catalog.go:56`, `:62-64`). The gate maps a kind to
  its content check and withholds a read of an acting kind it has no
  mapping for (`internal/gate/content.go:26-38`, `:61-83`). A tool of R2
  has source named or created, and a named subject has a target kind
  (`internal/catalog/subjects_test.go:49-51`, `:62-66`). The command
  floor is `neverCommands` (`internal/catalog/endpoint.go:20`,
  `:127-131`). The rules know four target kinds, none a dashboard
  (`internal/rules/rules.go:216-227`); a selector with `all` matches any
  target (`:279-282`). R.

## 1. Threat model

The client is untrusted and writes configuration a **human** later
looks at and taps. Nothing a dashboard does runs on ha-airlock's
connection (FN §4, Consequences); the gate's chain therefore sees the
write and never the act. Each row is one way that matters.

| # | Threat | Source | Answer (decision) |
| --- | --- | --- | --- |
| T1 | **Resource = code in every viewer's browser.** A `<script>` with any URL, no sandbox | FN §3 | No tool, and the commands are on the code floor (D4) |
| T2 | **A config save that becomes a resource write**: `resources` in the default dashboard's config is imported on the first resource load | FN §3 (I, not run) | No tool addresses `url_path` null; top-level `resources` refused; `lovelace/resources` never sent, the list included, since the first list triggers the import (D4, D6); M1 |
| T3 | **`!secret` on read.** A YAML dashboard's config comes back with secrets resolved; a forced or stale read fires `lovelace_updated` | FN §1 | `lovelace/config` is never sent for a dashboard not listed as `mode: storage`; `force` never sent (D5) |
| T4 | **Secrets in a storage config**: a `custom:` card's token, an iframe or camera URL | FN §4 (I: any key) | A config is returned only when the content check reads it whole; otherwise withheld (D3) |
| T5 | **Whole-config replace, no concurrency token.** A save silently overwrites what was saved in between; an undo does the same | FN §1 | Binding by read–compare–write, the residual window stated (D7) |
| T6 | **The planted control.** A card acts on the viewer's connection when tapped; any service, any data; the client chooses label and icon | FN §4, §7 | Allow-list of shapes; every action position is the server's, not the client's; every entity decided (D2) |
| T7 | **Naming is offering control.** Absent action keys mean `more-info`; rows and buttons act by domain; features, badges | FN §4, §5; §0 | The server writes every action key itself (`none` unless the position is an accepted control) (D2) |
| T8 | **What cannot be read**: strategies, `custom:`, templates, area cards, targets by area, device or label, conditions | FN §5 | Refused by the allow-list: nothing outside the table is written, overwritten or read out (D2, D3) |
| T9 | **Nothing in a config restricts.** `require_admin`, `visible`, `visibility`, `confirmation` are the browser's; `lovelace/config` serves any user | FN §6 | `visible`, `visibility`, `confirmation` are not accepted (they would read as a control they are not); `require_admin` is shown as "hides the sidebar entry, does not protect the content" (D1) |
| T10 | **Text a human trusts**: title, headings, later markdown links | I | Shown in the approval as the client's value (ADR 0006); no markdown, link, image or URL key in the first cut (D2) |
| T11 | **Injection towards the model**: titles and headings of the owner's dashboards read back | CLAUDE.md invariant | As for entity names: redaction, and no new channel — a config outside the shape is withheld, so free keys do not reach the model (D3) |
| T12 | **Deleting a dashboard deletes its config** | FN §1 | The deletion records both and the undo restores both (D8) |

Not a threat this slice answers: a viewer's own rights in Home
Assistant. A card gives a viewer nothing the viewer's connection could
not already do (I; Core's permission check on the call is U, FN
Unverified). The harm is the *choice* the client makes for the viewer.

## 2. Decisions

Each: the options, the recommendation first, the three questions, and
whether it goes to the owner. **Only D4b goes to the owner.**

### D1. The tools — *by default (recommendation)*

**Recommended:** six tools, two objects kept apart as Core keeps them
(FN §1).

| Tool | Tier | Sends | Change recorded |
| --- | --- | --- | --- |
| `dashboard_list` | R0 `read` | `lovelace/dashboards/list` | — |
| `dashboard_get` | R0 `read` | `lovelace/dashboards/list`, `lovelace/config` (with `url_path`, never `force`) | — |
| `dashboard_create` | R2 | `…/list`, `lovelace/dashboards/create`, `lovelace/config/save`; `lovelace/dashboards/delete` undo-only | before absent; after `{dashboard, config}` |
| `dashboard_update` | R2 | `…/list`, `lovelace/dashboards/update` | the panel fields `title`, `icon`, `show_in_sidebar`, `require_admin` |
| `dashboard_save` | R2 | `…/list`, `lovelace/config`, `lovelace/config/save` | the config, whole |
| `dashboard_delete` | R2 | `…/list`, `lovelace/config`, `lovelace/dashboards/delete`; `…/create` and `lovelace/config/save` undo-only | before `{dashboard, config}`; after absent |

- A dashboard is named by its `url_path`, pattern
  `^[a-z0-9]+(-[a-z0-9]+)+$` (the hyphen Core demands,
  `dashboard.py:291-294`); `allow_single_word` and `mode` are never
  sent. `lovelace/config/delete` is not declared: the frontend does not
  use it either (FN §1), and a deleted config shows the generated
  default, which names every entity.
- `dashboard_create` takes the config and makes both writes. A
  dashboard without a config would show the generated default (FN §1,
  `ha-panel-lovelace.ts:355`): a dashboard ha-airlock created whose
  content it never decided. If the save fails after the create, the
  tool deletes the dashboard (the declared undo-only command) and the
  change is settled by ADR 0016's rules.
- Subject: a new target kind `rules.TargetDashboard`, its id the
  `url_path`. No selector list applies to it, so only a rule over `all`
  for the class matches (`rules.go:279-282`): `read` for the two R0
  tools, `configure:dashboard` for R2, which the rules never `allow`
  (ADR 0007). ADR 0006's "the policy file names the dashboards by URL
  path" (`:317-323`) predates ADR 0007 and is replaced: the approval
  names the `url_path`, and D3 keeps ha-airlock off every dashboard it
  cannot read. A `dashboards` selector is the later, additive step.
- This reverses ADR 0006's "no tool creates or deletes a dashboard"
  (`:323`), as ADR 0008 step 7 reversed it for the other kinds. Named
  in the status as decided by default.

*Options not taken:* (b) one `dashboard_write` for panel and config —
two writes of different shape (patch against replace) under one
approval, with a half-made state on every update; (c) R0 only now — the
slice the owner chose is R2; (d) no create or delete — then ha-airlock
could only write over what the owner built, the riskier half.
*Better than others:* ha-mcp is not read for this (U); the comparison
is the frontend, which lets an administrator save any object.
*Better than before:* no dashboard tool exists.
*Right cut:* one tool per Core write, so that a change is one state
before and one after; the single exception, `create`, is forced by the
generated default.

### D2. The accepted shape — *by default (recommendation)*

**Recommended:** a closed table in `internal/content`, pure, the same
package form as scenes (`content.Dashboard(after) (Named, *Refusal)`).
What the table does not hold is refused with its place
(`views[1].sections[0].cards[2].type`), as ADR 0008 refuses.

1. **Top level:** exactly `views`. No `strategy`, `background`,
   `resources`, or other key.
2. **View:** `title`, `path`, `icon`, `type` ∈ {`sections`, `masonry`},
   `max_columns`, `cards`, `sections`. No `strategy`, `badges`,
   `background`, `visible`, `header`, `footer`, `sidebar`, `theme`,
   `subview`, `back_path`.
3. **Section:** `type: grid`, `column_span`, `cards`. No `title` (the
   frontend marks it deprecated for the heading card,
   `data/lovelace/config/section.ts:21-24`), `strategy`, `badges`,
   `visibility`.
4. **Card:** a `type` of the table below with exactly the keys the
   entry lists. No `custom:`, no `visibility`, no key the entry does not
   name. No template mark in any string (`{{`, `{%`, `{#`, ADR 0008's
   test), although no accepted key renders one.
5. **Action keys are the server's.** The client never supplies
   `tap_action`, `hold_action`, `double_tap_action`, `icon_*_action` or
   `features`; a config that carries one from the client is refused.
   The tool writes every action key of the card type itself: `none`,
   or, where the client asked for a control through the tool's own
   field (`"control": "toggle"`), the one accepted action. What is
   stored is therefore complete: no gesture falls through to
   `more-info` (§0).
6. **Entities:** literal entity ids as ADR 0008 writes them; the lock
   minimum and an entity Home Assistant does not know are refused in
   every position; the indirect domains (`script`, `automation`,
   `scene`, `group`) are refused in a control position.
7. **Deciding:** an entity in a display position is decided for `read`,
   one in a control position for `control`, for the client that writes;
   strictest wins, no match denies; decided when parked and again when
   repeated (ADR 0008, Deciding). The approval lists each entity with
   "shown" or "can be switched".

First cut of the table. Each entry lands in PR 2 only with a read of
its element at the pin, as ADR 0008's service table does; the U marks
say what that read must settle.

| Card | Keys from the client | Position | To read before it lands |
| --- | --- | --- | --- |
| `heading` | `heading`, `heading_style`, `icon` | no entity; `tap_action: none` written | badges default (U); the default is already `none` (§0) |
| `tile` | `entity`, `name`, `icon`, `color`, `vertical`, `control` | display: all six action keys `none`; control (`toggle`, domains `light`, `switch`, `input_boolean`): `icon_tap_action: toggle`, the other five `none` | `getTileActionDefaults`, `getTileIconActionConfig`; that no feature renders without `features` (U) |
| `entities` | `title`, `entities[]` of `{entity, name?, icon?}` | display: each row `type: simple-entity` with the three action keys `none`; `show_header_toggle: false` written | that a row `type` overrides the domain's row; that `simple-entity` renders no control (U) |

Control means `toggle` on the three domains of ADR 0008's service
table and nothing else: a rule's `control` then means on a dashboard
what it means for a control tool. `more-info` is not accepted in the
first cut, not even for a sensor: the dialog controls (FN §4) and which
domains' dialogs do not is unread. Every further card, row, action and
domain is an entry with a read.

*Options not taken:* (b) **refuse anything that acts**, display only —
smaller, but it is the same table without one column, and it makes the
tool useless for the one thing dashboards are for; the control column
costs one action on three domains already decided by ADR 0008. (c)
**Accept the frontend's config and decide every entity for `control`**
— not extractable (FN §5): strategies, templates, area cards, targets
by label. (d) **Accept client-supplied action keys and validate them**
— then every absent key is a `more-info` and every new key of a
frontend release is an unchecked one; with server-written keys the
check has nothing to miss in what the client sent.
*Better than others:* a tool that saves any object (the frontend's own
call, FN §1: "no content validation") leaves the content to the model;
here the server composes what acts. *Better than before:* ADR 0008
decides what Core runs later; this decides what a human is handed
later, with the same package, the same refusal form and the same rule
semantics. *Right cut:* the check is pure and knows no rules; the gate
decides the entities; the tool composes the action keys — three places,
each the only one for its job.

**Known weakness, stated:** "display-only" is a claim about the
frontend at `eb666715ed2`. A later frontend may give a card a new
gesture or a new default. The stored config cannot defend against
that. Mitigation: M5 measures the claim per entry on the instance's
version; the table names the frontend commit it was read at; the page
flags nothing here (it cannot see the frontend's version: U whether
Core reports it usefully). This goes into the ADR's Known weakness.

### D3. Reading — *by default (recommendation)*

**Recommended:** `Kind.Acts()` becomes true for `KindDashboard`
(`catalog.go:62-64`), so `dashboard_get` goes through the gate's
existing path for acting configuration (`gate/content.go:61-83`,
`:157`). The config is returned only when `content.Dashboard` reads it
whole **and** every entity it names is allowed the client for `read`;
otherwise the answer is the panel fields and `content_withheld: true`.
No part-wise withholding: a client that saw half a config would replace
the whole with its half.

The same check governs writes over existing content: **a state before
that the check refuses cannot be replaced or deleted** (the client is
told `storedRefused`, `gate/content.go:95`). The reason is the undo: it
would write that state back, and ha-airlock writes nothing it cannot
read (ADR 0008 step 7 for deletions). An absent config
(`config_not_found`) is an empty state before and can be saved over.

Consequence, wanted: the owner's own dashboards with custom cards,
strategies (Core's generated map dashboard among them,
`components/lovelace/__init__.py:311-312`) or any action are neither
readable nor writable by ha-airlock. It works on dashboards it wrote
and on those as plain as its table.

*Options not taken:* (b) return every storage config, redacted — T4:
`redact` knows key names and token forms, not a custom card's keys; (c)
withhold card by card — see above. *Better than others / before:* the
read cannot leak what the write could not have put there. *Right cut:*
one check for read, write, undo and the page (D9).

### D4. Resources

**D4a — *by default (recommendation)*: on the code floor.**
`neverCommands` (`endpoint.go:20`) gains `lovelace/resources`, which as
a prefix covers the list (`lovelace/resources`), `…/create`, `…/update`
and `…/delete` (FN §3). The list is refused too: its first call in a
run performs the import of T2 (`websocket.py:109-111`,
`resources.py:97-130`, FN §3). No tool can then declare any of them
(`endpoint.go:127-131`), whatever a later slice wants. ADR 0006 already
says "no tool adds, changes or removes a dashboard resource"
(`:209-210`); this makes the sentence a compile-time fact. Adding to
the floor is not a change of the Never list.

**D4b — *to the owner (scope boundary: the Never list)*.** Should
`CONCEPT.md` §4's Never row name it: "shell or code execution,
*including dashboard resources (code every viewer's browser runs)*"?
- **Recommended: yes, as a clarification.** A resource is code
  execution by FN §3; naming it means no later ADR can argue it is
  merely configuration. It widens nothing that is allowed.
- Alternative: leave the row; the floor and ADR 0017 carry it. Works,
  but the one list that is "not policy-configurable" then omits its
  least obvious member.
The build does not wait for the answer: D4a holds either way.

*Related, by default:* `frontend/update_panel` and the service
`lovelace.reload_resources` (FN §3, §6) are declared by no tool. They
are not put on the floor: neither loads code that is not already
configured.

### D5. YAML-mode dashboards — *by default (recommendation)*

**Recommended:** listed (title, `url_path`, `mode: yaml`), never read,
never written. Every tool that names an existing dashboard (corrected
on Fable's read: `dashboard_create` refuses a listed `url_path`) first reads
`lovelace/dashboards/list` and refuses, **before any other command**, a
`url_path` that is not there with `mode: storage`. So `lovelace/config`
is not sent for a YAML dashboard at all: Core never resolves a
`!secret` for ha-airlock (T3), and no forced read fires the event.
Core's own refusal of a save (`dashboard.py:73-79`) is the second
floor, not the first.

*Options not taken:* (b) read and redact — the resolved secret is a
bare value under any key; `redact` cannot know it; (c) rely on Core's
refusal for writes and withhold reads after the fact — the secret has
then already crossed into ha-airlock's process and the event has
fired. *Right cut:* the mode is decided from the list, which carries
it (FN §1); the content never has to be judged.
U: that a dashboard cannot change mode without a restart (I from
`__init__.py:227-241`); the check reads the list in the same call, so
the window is one round trip either way.

### D6. The default dashboard — *by default (recommendation)*

**Recommended:** not addressable. `url_path` is required, a non-empty
string, in every schema and in every command the tools send; null and
absent are never sent. The default therefore is reached only where it
exists as the listed dashboard `lovelace` (after Core's migration,
`__init__.py:243-245`, FN §3), like any other — and D3 then decides
whether it is plain enough. `dashboards[None]`, the object of the
import path, is unreachable (`websocket.py:44-54`), and D2.1 refuses a
top-level `resources` besides. Two floors for T2, each with its guard.

*Option not taken:* address the default by a reserved name — it is the
only path to T2 and adds nothing the listed `lovelace` does not give.
U: on an instance where the default is a YAML dashboard (`lovelace:
mode: yaml`), whether `lovelace` is listed with `mode: yaml`; M3
measures it. If it is not listed, it is not addressable: fail closed.

### D7. Binding to the state before — *by default (recommendation)*

Core offers no token (FN §1). **Recommended: read–compare–write, in
three steps, and the window said out loud.**

1. As for every R2 change (ADR 0006): `Plan` reads the state before;
   the approval is bound to its SHA-256; the repetition reads again and
   a changed state is a new request.
2. `Apply` reads once more immediately before `lovelace/config/save`
   and refuses with nothing written when the config no longer equals
   the state before (`*catalog.NotWritten`).
3. `Left` reads back after the save; the journal keeps what Core holds.

**Residual race (in the ADR, under Known weakness):** between the read
of step 2 and Core's `self._data["config"] = config`
(`dashboard.py:156`) lies one round trip. A save by the owner's editor
in that window is overwritten, the journal's state before does not hold
it, and no undo brings it back. Nothing in Core's interface closes
this. The same holds for an undo and for `dashboard_update` against a
concurrent panel edit (a patch, so only the same field is lost).

*Options not taken:* (b) steps 1 and 3 only — leaves the whole time
`Plan`→`Apply` (journal write, fsync) open for no saving; (c) count
`lovelace_updated` events around the write and mark the change
"overlapped" when two arrive — detects, does not prevent, cannot
recover the lost state, and needs a subscription on the confined
connection, a new endpoint kind; worth its own decision later; (d) an
ADR for a Core change (a hash on save) — right, and not ours to ship.
*Better than others:* the frontend's editor has the same window and
does not say so. *Better than before:* —. *Right cut:* the compare is
in the tool's `Apply`, where the write is; the gate's binding is
unchanged.

### D8. Undo — *by default (recommendation)*

**Recommended:** the existing journal and `Revert`, one per tool; no
new mechanism.

| Change | Undo | Refused when |
| --- | --- | --- |
| `dashboard_save` | save the config before; an absent before is restored by saving `{"views": []}` — **not** by `lovelace/config/delete`, which would bring the generated default | the config held ≠ the state after (`ErrChangedSince`) |
| `dashboard_update` | `update` with the fields before | the fields held ≠ after |
| `dashboard_create` | `lovelace/dashboards/delete` (takes the config with it, `__init__.py:193-195`) | panel or config held ≠ after; the dashboard is gone (`ErrGone`) |
| `dashboard_delete` | `create` under the same `url_path` with the fields before, then `save` of the config before | the `url_path` is a panel again (`dashboard.py:296-301`): `ErrInUse` |

- `Change.Key` is the `url_path`, recorded before the write. **Corrected
  after M9 (§8):** the `dashboard_id` is not the `url_path`; it is taken
  from the list in the same call.
- The undo of a deletion makes two writes. If the save fails after the
  create, the take-back deletes the dashboard again; ADR 0016 decides
  what is recorded.
- The absent-before case of `dashboard_save` is not a full restore
  (`config_not_found` before, an empty config after). Said on the page
  and in the ADR; the alternative restores a dashboard of every entity.
- The audit log's format does not change: its record carries the two
  hashes, as for every kind. The journal gains a kind it already names
  (`internal/panel/changes.go:152`). Nothing here is hard to reverse.

### D9. The page (ADR 0008 step 6) — *by default: in this slice, PR 4*

**Recommended: in.** With `Acts()` true the dashboards ha-airlock wrote
belong on the "what acts" card by the ADR's own rule, and a rule
tightened after a write has no other answer (ADR 0008, The page).
`gate.Written` (`gate/written.go:97`) gets the dashboard's way to its
current state: by `url_path` through list and config, not through an
editor's entity (`:185-239`). A dashboard that no longer passes the
check — the owner added a custom card — shows as changed since, not as
flagged against a rule.

### D10. The registry watcher (ADR 0007 step 7) — *by default: out*

**Recommended: out.** The watcher says what a registry change opened
under the rules, per entity. A dashboard is no selector target, so no
registry change opens one; an entity that moves under a denying rule
is D9's flag at the next look. Subscribing to `lovelace_updated` would
make the watcher a change detector for content — another job, with an
event that names only the `url_path` and fires for our own saves (FN
§2). Recorded as not built; D7's option (c) is where it would return.

### Better than others, better than before, the right cut (the ADR's section)

- **Others:** a server that forwards `lovelace/config/save` hands the
  model the browser of every user of the house. Here the server writes
  the part that acts, and the client names entities the rules decide.
- **Before:** ADR 0006 planned a release by URL path and a line diff.
  That shows the owner a `call-service` and trusts the reading. This
  refuses it.
- **The cut:** `content` reads (pure); `catalog` composes and sends;
  `gate` decides, binds, journals; `rules` gains one target kind and no
  selector. No new package, no new dependency, no new endpoint kind.

## 3. Order of building

The brief's cut is kept with one shift: the catalogue goes with the
gate, not with the content check. A tool in `catalog.All()` is served;
six served tools whose kind the gate cannot check would be a dead
feature for one pull request.

| PR | Content | Files | Acceptance | Who |
| --- | --- | --- | --- | --- |
| 1 | ADR 0017 (decisions D1–D10, Known weakness, the three questions, Unverified); `CONCEPT.md` §4 per the owner's D4b; this plan, the fact note, `notes/decisions.md` | `docs/adr/0017-*.md`, `docs/adr/README` index if one exists (U), `CONCEPT.md`, `notes/` | `make lint`; Fable reads the ADR once against the fact note | Opus writes, Fable reads |
| 2 | `content.Dashboard` and its table; the floor `lovelace/resources`; `rules.TargetDashboard` and its resolution. Nothing served changes: **no version bump** | `internal/content/dashboard.go`, `_test.go`; `internal/catalog/endpoint.go`, `endpoint_test.go`; `internal/rules/rules.go`, `internal/resolve/` (U: where a target kind is resolved) | `go test -count=1 ./internal/content/ ./internal/catalog/ ./internal/rules/ ./internal/resolve/` | coordinator (security paths); Fable's read of each card entry first |
| 3 | The six tools; `Acts()`; the gate's mapping and `actingOf`; journal and undo; composition-root tests; `docs/tools.md` regenerated; `docs/` page on dashboards; `CHANGELOG.md`; `CLAUDE.md` state paragraph (26 R0, 42 R2). **`config.yaml` → 0.55.0-dev** | `internal/catalog/dashboards.go`, `_test.go`, `catalog.go`, `subjects_test.go` (`dashboard_list` → `TargetDashboard`); `internal/gate/content.go`; `internal/phrase/` (noun, sentences, de/en); `internal/hacore/hacoretest` (lovelace stand-in); `cmd/ha-airlock/dashboards_test.go`, `confine_test.go`, `unknown_test.go` | `go test -count=1 ./internal/... ./cmd/ha-airlock/`, then `make ci` | coordinator; `impl` for phrase, docs, the stand-in |
| 4 | The page: dashboards on the "what acts" card, the absent-before note on undo, i18n. Version by the rule for a new behaviour (**0.56.0-dev**) | `internal/gate/written.go`, `_test.go`; `internal/panel/`; `web/src/…`, `web/test/…`; `internal/panel/dist` by `make web` | `go test -count=1 ./internal/gate/ ./internal/panel/ ./cmd/ha-airlock/`, `make web-check`, then `make ci` | coordinator (gate); `impl` (web) |

Measurement (§5): M1–M9 before PR 2 merges (they can change the
table and D5/D6); M10–M12 on 0.55.0-dev after PR 3; M13 after PR 4.
`make race` before any release.

## 4. Guards

Each: the property, the test, the bite line. A guard is accepted red
with its message, then green (CLAUDE.md, Testing).

| # | Property | Test | Bite line |
| --- | --- | --- | --- |
| G1 | No tool can declare a resource command, the list included | `internal/catalog` `TestNoEndpointDeclaresADashboardResourceCommand` (table: the four commands invalid; control: `lovelace/config` valid) | the `lovelace/resources` entry of `neverCommands` |
| G2 | What the table does not hold is refused, with its place | `internal/content` `TestDashboardRefusesWhatItCannotRead`: one case per refused construct — `strategy` at each of three levels, `custom:x`, unknown card type, unknown key, `resources`, `background`, `badges`, `visible`, `visibility`, each action key from the client, `features`, a template mark, an entity as registry id / `all` / upper case, a lock, a `script.*` in a control position, `control` on a domain off the table. Control: the accepted config of each card type passes | the default branch that refuses an unknown key; per case the lookup it names |
| G3 | A stored config has every action key of its card, and `none` outside an accepted control | `internal/catalog` `TestDashboardConfigWritesEveryActionKeyItself`: for each table entry, the composed config holds exactly the entry's action keys; display → all `none`. Control case: `control: toggle` on a light yields one `toggle` | the line that writes the action keys of the entry (per entry: remove one key) |
| G4 | Every entity a config names is decided, display for `read`, control for `control`, when parked and when repeated | `cmd/ha-airlock` `TestServedDashboardWriteDecidesEveryEntityItNames`, `TestServedDashboardApprovedIsDecidedAgainWhenRepeated` (pattern: `scenes_test.go:188`, `:252`). Cases: denied for read; read allowed but control denied in a control position; lock; unknown entity; rule tightened between park and repetition. Control: all allowed → parked | the `KindDashboard` case of `contentCheck` (`gate/content.go:26-38`) — without it the gate must fail closed, which is asserted too |
| G5 | A YAML dashboard's config is never requested | `cmd/ha-airlock` `TestServedDashboardToolsNeverReadAYAMLDashboard`: the stand-in lists one `mode: yaml` and records commands; `get`, `save`, `update`, `delete` on it are refused and the recorded commands hold no `lovelace/config*` for it. Control: the same calls on a storage dashboard record the command | the mode check after the list |
| G6 | The default dashboard and `force` are never sent | `cmd/ha-airlock` `TestServedDashboardToolsAlwaysNameTheDashboard`: every recorded `lovelace/config*` carries a non-empty string `url_path` and no `force`; arguments with `url_path` null, absent, `""` are refused before anything is sent. Control: the stand-in fails the test when fed a message without `url_path` | the `url_path` argument check |
| G7 | A config the check cannot read is neither returned, replaced nor deleted | `cmd/ha-airlock` `TestServedDashboardGetWithholdsWhatItCannotRead` (a custom card holding a token-like value: the value is in neither the result nor the audit log; a config naming an entity denied for read: withheld), `TestServedDashboardIsNotWrittenOverWhatCannotBeRead` (save and delete refused, nothing sent beyond reads). Control: a plain config is returned and replaced | the `KindDashboard` case of `actingOf`; the decision of the state before |
| G8 | The write is bound to the state before; a change between approval and repetition, and between plan and apply, stops it | `cmd/ha-airlock` `TestServedDashboardSaveIsBoundToTheStateBefore`: (a) config changed after approval → new request, nothing saved; (b) the stand-in changes the config between `Plan`'s read and `Apply`'s read → nothing saved, change recorded not written. Control: unchanged → saved | (a) the gate's hash of before (existing); (b) the compare in `Apply` |
| G9 | Undo restores, per tool, and refuses when changed since | `cmd/ha-airlock` `TestServedDashboardChangeIsUndone` (table over the four tools: save → before; save over absent → `{"views": []}` and no `lovelace/config/delete`; create → gone; delete → panel and config back), `TestServedDashboardUndoIsRefusedWhenChangedSince`, `TestServedDashboardDeletionIsNotUndoneOverANewPanel` | each tool's `Revert`; the comparison with the state after |
| G10 | Tools send only what they declare, written and undone | `TestServedToolsSendHomeAssistantOnlyWhatTheyDeclare` and `TestServedChangeSendsHomeAssistantOnlyWhatItDeclaresWhenWrittenAndUndone` (`cmd/ha-airlock/confine_test.go:227`, `:275`): both loop over the catalogue (U: confirm no per-tool fixture is needed; the stand-in must answer the lovelace commands or the tools are not exercised — a tool not exercised must fail the test). `TestMain` of `internal/catalog`: every declaration matched by code | one `Endpoints` entry of `dashboard_save` removed → red in the first; the undo-only `delete` of `dashboard_create` removed → red in the second |
| G11 | One end-to-end test per policy decision per new tool | `cmd/ha-airlock` `TestServedDashboardToolsFollowTheRules`, a table through `launch`: R0 ×2 — `allow` over `all` runs, no rule denies, a rule over a domain only denies (`TargetDashboard` matched by `all` alone); R2 ×4 — `ask` parks and runs once approved, `deny` refuses, no match refuses, and `allow` for `configure:dashboard` is refused when the rules are loaded (existing rule of ADR 0007: assert it for this class). Every refusal has its audit record | the `TargetDashboard` branch of the selector match; the tool's `Class` |
| G12 | A lost answer is unknown, not failed | `TestEveryWritingToolRecordsALostAnswerAsUnknown` (`cmd/ha-airlock/unknown_test.go:338`) covers the four R2 tools by its loop; the two-write tools get a case each for the answer lost on the second write | the `unanswered` wrap of the save |
| G13 | The page flags a written dashboard a rule no longer allows | `internal/gate` `TestWrittenFlagsADashboardARuleNoLongerAllows`; `cmd/ha-airlock` `TestServedWrittenShowsADashboard`. Control: unchanged rules → allowed; a custom card added outside → changed since, not flagged | the dashboard branch of `locate` in `written.go` |
| G14 | Declared equals enforced | `internal/catalog/subjects_test.go`, `declared_test.go`, `shape_test.go`, `phrase_test.go` extended; `internal/panel` `nameOf` already has the kind | the tool's `Subjects` |

Pins, green before and said so: redaction of a `dashboard_get` result
(existing chain); the approval text never from the client (existing).

## 5. Test-instance measurement (172.18.4.36, `.ha-test.cred`)

Free to use: restarts, `configuration.yaml`, a second user. Each row
names the control — the result the check gives when the claim is false
or the cause absent. Direct WebSocket with the admin token unless
"through ha-airlock" is said; a headless browser for M5–M6.

| # | Claim | Check | Negative control | Settles (FN Unverified) |
| --- | --- | --- | --- | --- |
| M1 | A `resources` key saved to `url_path` null is imported as resources | fresh run, no `.storage/lovelace_resources`, no dashboard `lovelace`: save, then list resources → the entry is there and the config has lost the key | the same save **after** a first list imports nothing; a save to a named dashboard imports nothing | "the resource-import path as behaviour" |
| M2 | `lovelace/dashboards/update` and `…/delete` cannot address a YAML dashboard | declare one in `configuration.yaml`, restart, send both with its key | the same commands on a storage dashboard succeed | "the answer for a YAML dashboard's id" (record code and message) |
| M3 | A YAML dashboard is listed with `mode: yaml`, a save answers `error`; with `lovelace: mode: yaml`, what `…/list` holds for the default | list; save; then the default in YAML mode | a storage dashboard lists `storage` and saves | D5's and D6's U |
| M4 | `lovelace/config` returns a `!secret` resolved | canary in `secrets.yaml`, referenced in the YAML dashboard; read | a storage config holding the string `!secret canary` returns the string, not the value | T3 as behaviour |
| M5 | Each table entry is display-only as composed, and controls only as composed | as a non-admin viewer in a headless browser: tap, hold, double tap on card and icon → no dialog, state of `input_boolean` unchanged; with `control: toggle` the icon tap switches it and nothing else does | the same card with one action key removed opens `more-info` on that gesture; with `toggle` removed nothing switches | "no display-only card set was established", for the first cut; D2's three U |
| M6 | The state change of M5 carries the **viewer's** user | read the new state's `context.user_id` | a switch through ha-airlock carries the App's user, through the admin token the admin's | "runs with the viewer's rights": the user only; Core's permission check stays U |
| M7 | A non-admin reads any dashboard's config; `require_admin` does not protect it | as the second user: `lovelace/config` on a `require_admin` dashboard → the config | the same user's `lovelace/config/save` → unauthorized | FN §6 as behaviour |
| M8 | No concurrency check; one `lovelace_updated` per save, `url_path` only; whether its context names a user | subscribe; two saves from two connections without a read between → both `success`, the second stands, two events | a `lovelace/config` read on a storage dashboard fires none | "whether `lovelace_updated` carries a user" |
| M9 | Create rules and delete | no hyphen → refused; an existing panel → refused; `id == url_path`; delete, then create the same `url_path` → `config_not_found` | before the delete the config is returned | D8's key and delete-undo premise |
| M10 | Through ha-airlock 0.55.0-dev: each tool under `ask`, `deny`, no rule; the diff; the audit records | the six tools on dashboards created for it | — (each decision is the others' control) | wiring on a real Core |
| M11 | YAML and unreadable configs stay closed through ha-airlock | `dashboard_get` on the M4 dashboard and on a storage dashboard with a `custom:` card holding the canary → refused / withheld; canary in neither result nor audit log | the direct read of M4 shows the canary was there to leak | G5, G7 on a real Core |
| M12 | Binding and undo | approve a save, change the dashboard in the UI, repeat → new request; undo each of the four; undo after an outside edit → refused | repeat without the outside edit → runs; undo without it → restores | G8, G9 on a real Core |
| M13 | The page flags | write a dashboard with a control, tighten the rule, open the page headless → flagged with rule and place; undo from there | before the rule change: not flagged | G13 |

Not settled by any of it, and staying Unverified in the ADR:
`render_template` without a per-user limit and the fields of
`HassServiceTarget` (neither is reachable: no template, no target is
accepted); how the frontend routes a non-admin to a `require_admin`
URL; who sends `config` as a string (a string state before is refused
by D3 whoever sent it); the complete list of acting cards (the
allow-list makes it unnecessary); a later frontend's behaviour (D2's
known weakness). The owner's instance: no write is planned there; a
read of `lovelace/dashboards/list` on the owner's version is free and
is the one check to repeat (M3's first half).

## 6. Version and files

- `config.yaml`: **0.55.0-dev** with PR 3, the first that changes what
  the App runs; PR 4 by the rule (0.56.0-dev). PR 1 and PR 2 do not
  bump.
- `CHANGELOG.md` `[Unreleased]`: Added — the six tools, the dashboard
  check, the page; Security — `lovelace/resources` on the floor.
- No new dependency, no CGo; licence header on the new `.go` files.
- `docs/tools.md` is regenerated, never patched.

## 7. Decided by default, and the one question

By default (recommendation), each a line in `notes/decisions.md`:
D1 six tools, `TargetDashboard` matched by `all`, create and delete
(reverses ADR 0006 `:323`); D2 the closed table with server-written
action keys, `read` for display and `control` for `toggle` on three
domains; D3 withheld whole, and no write over what cannot be read; D4a
the floor; D5 YAML listed only; D6 the default not addressable; D7
read–compare–write with the window stated; D8 undo per tool, empty
config for an absent before; D9 the page in; D10 the watcher out.

To the owner, as one wizard step: **D4b** — name dashboard resources
in the Never row of `CONCEPT.md` §4 (recommended: yes). Reason it is
asked: the Never list is a decided scope boundary.

Stated where the best architecture is not reachable: D7. The right
design is a hash on Core's save; it is not ours, and the plan says
what is lost without it.

## 8. Measured (2026-12-06, test instance, Core as installed there, admin token, direct WebSocket)

Script and full output: the session's scratchpad (`m_lovelace.py`, `.out`); not kept.

- **M9, contradicts D8's premise.** `lovelace/dashboards/create` with
  `url_path: airlock-m9` answers `id: airlock_m9`: the id is **not** the
  `url_path`. Read afterwards at the pin: `_get_suggested_id` returns the
  `url_path` (`components/lovelace/dashboard.py:305-309`), and the
  collection's `generate_id` slugifies it and appends `_2`, `_3` on a
  collision (`helpers/collection.py:96-106`). Control: the same create
  answered the `url_path` unchanged in its own field. **Consequence:**
  `Change.Key` is the `url_path`; every tool that sends
  `lovelace/dashboards/update` or `…/delete` takes the `dashboard_id` from
  the list it reads first, in the same call, matched by `url_path`.
- **M9, the rest.** No hyphen → `invalid_format`; the `url_path` of a
  dashboard that exists → `home_assistant_error` `url_already_exists`;
  a new dashboard's config → `config_not_found`; after delete and create
  under the same `url_path` → `config_not_found` again (the config went
  with the dashboard). Not measured: the refusal of a hyphenated
  `url_path` that is a built-in panel (none was tried).
- **M8.** Two saves from two connections, no read between: both
  `success`, the second stands — no concurrency check. One
  `lovelace_updated` per save, `data` = `{url_path}` only,
  `context.user_id: null` although both connections carried the admin's
  token. Control: a `lovelace/config` read fired no event (read on a
  dashboard without config: `config_not_found`; a read of a stored
  config was not tried). Settles "user in the event's context": none.
- **M3, first half.** The list held only `map` (`mode: storage`); no
  `lovelace` entry — on this instance the default dashboard is not
  listed, so by D6 it is not addressable (fail closed).

## 9. Measured after PR 3 (2026-12-06, test instance, App 0.55.0-dev, Core 2026.12.0)

Driver `.measure/m10` (MCP over the published port with an approved
client, page API through Ingress with the admin token's session);
direct reads and the outside edits through `.measure/ws`. Approvals
were pressed through the page API (test instance, free to use). The
App was updated by `/store/reload` and `/store/addons/…/update` (41 s);
the port 8443 had to be published again (`network` was `null`).

- **M10, passed.** Rules `read-everything` + `configure:dashboard ask`
  over all + `control` allow on `input_boolean.ha_airlock_test`:
  `create` (a tile with `control: toggle`), `update`, `save` each parked,
  ran once approved; the approval showed both uses of the entity with
  their rules and the stored form with every action key (`icon_tap_action:
  toggle`, the rest `none`). `deny` over all and no rule: the four
  writes refused ("the owner's rules do not allow this call"); `read`
  denied and no read rule: `list` and `get` refused; a rule over a
  domain only: `list` empty (`filtered`), `get` refused. Every call has
  its record (seq 12–50). Control: each decision is the others'.
- **M11, passed.** A storage dashboard holding `custom:x` with the canary
  `canary-m11-9d2e`: `dashboard_get` → `content_withheld: true`, panel
  fields only; `save`, `update`, `delete` → `content_refused` ("what Home
  Assistant holds of it already cannot be written"); no approval opened;
  the canary in neither a result nor the audit log. Control: the direct
  read returns the canary. **Found:** the withheld read's record gave
  the reason "config.: the dashboard is not a JSON object" — fixed in
  PR 4 (the record names the refused card's place).
- **M4, measured.** A YAML dashboard `airlock-yaml` (`configuration.yaml`,
  file `airlock-m11.yaml`, a view title `!secret m11_canary`):
  `lovelace/config` as admin returns `canary-secret-4b7e` resolved.
  Control: a storage config holding the string `!secret m11_canary`
  returns the string. **M11, YAML half, passed:** listed with `mode:
  yaml`; `get`, `save`, `update`, `delete` through ha-airlock → "defined
  in YAML: ha-airlock neither reads nor writes it"; canary in no result
  and not in the audit log.
- **M2, measured.** `lovelace/dashboards/update` and `…/delete` with
  `airlock_yaml` (and with `airlock-yaml`) → `not_found: Unable to find
  dashboard_id`. Control: `update` of a storage dashboard by its id
  succeeds. **M3, measured:** `lovelace/config/save` on the YAML
  dashboard → `error: Not supported`; the list shows `mode: yaml`.
- **M12, passed.** Binding: a save approved, the views changed outside,
  the call repeated → a new request whose "now" is the outside edit,
  nothing saved; approved again and repeated without an edit → saved.
  Undo: `save` → the views before; `update` (title, icon) → the fields
  before, the icon gone; `create` → the dashboard gone
  (`config_not_found`); `delete` → panel back, views byte-identical;
  `save` over none → `{"views":[]}`. Refused: undo of a save after an
  outside edit → 409 `changed_since`, views unchanged; after putting
  back the state as left → undone (control). Undo of a deletion while
  another dashboard holds the url_path → 409, the other untouched.
- **Left on the test instance:** App 0.55.0-dev, rules `c4cf9cb8…`
  (read, control on the test helper, `configure:dashboard ask`); the
  dashboards `airlock-m10`, `airlock-m11c`, `airlock-m12d` (the other),
  `airlock-m12e`, `airlock-yaml`; `configuration.yaml` and
  `secrets.yaml` with the M4 lines (backups `*.pre-m11`); the SSH App
  holds a new key `ha-airlock-measure` (private half in the session
  scratchpad).

## 10. Measured after the follow-up (2026-12-06, test instance, Core 2026.12.0, App 0.56.1-dev / 0.56.2-dev)

Plan: [`adr0017-followup-plan.md`](./adr0017-followup-plan.md) §4.
Set-up: user `airlock-viewer` in `system-users` (`config/auth/create`,
`config/auth_provider/homeassistant/create`, admin token); on its own
connection `auth/current_user` said `is_admin: false`, so the rows
count. Helper `input_boolean.airlock_m5`; rule `ctrl-m5` (control
allow, that entity). `airlock-m5` written through ha-airlock
(`dashboard_create`, approved through the page API): heading, display
tile, tile with `control: toggle`, entities card. Stored as read back:
every action key `none`, the control tile's `icon_tap_action: toggle`,
the row `simple-entity`. `airlock-m5n` (admin token): the same with
every key `more-info`, the control tile's icon tap kept `toggle`, the
heading's tap `navigate` (the heading binds tap only,
`hui-heading-card.ts:121-122`). Headless: playwright-core 1.58.2,
login through the login page as the viewer, every `call_service` frame
the page sent, `ha-more-info-dialog._entityId`, the URL.

| # | Result | Control |
| --- | --- | --- |
| M5 | `airlock-m5`, 18 gestures (6 targets × tap, hold 700 ms, double tap): no dialog, no URL change, no `call_service`, except the control icon: tap → `input_boolean.turn_on`; hold → one `turn_off`; double tap → `turn_on` + `turn_off`. **Contrary for hold and double tap of the control icon**: unbound (`none` is no action), they act as one and two taps. Same entity; no other entity, no dialog | `airlock-m5n`: every one of the 18 gestures opened the dialog for the helper, navigated (heading), or switched (control icon tap): every gesture performable |
| M6 | after the viewer's icon tap: `context.user_id` = the viewer (`b9ec8a1a…`) | ha-airlock's `input_boolean_turn_on`: the App user `ha-airlock` (`bb9a3b2c…`); REST with the admin token: the administrator (`34601605…`). Three ids |
| M7 | `dashboard_update require_admin: true` on `airlock-m5` (through ha-airlock); the viewer's `lovelace/config` → the config | same connection: `lovelace/config/save` → `unauthorized`; `is_admin: false` |
| M7b | the viewer's `lovelace/dashboards/list` lists `airlock-m5` with `require_admin: true`; opening `/airlock-m5` lands on `/home/overview`, no sidebar entry | the viewer opens `airlock-m5n` (not `require_admin`) and sees its cards (M5's control). The admin in the browser was not run: no admin password for the login page |
| M14 | 0.56.2-dev, `airlock-m14` made without config (as the UI does): `dashboard_update`, `dashboard_save`, undo, undo → both 200, title back, config `{"views":[]}` | the same on 0.56.1-dev (`airlock-m14c`): first undo leaves `{"views":[]}`, second 409 `changed_since`. F3: that old entry on 0.56.2-dev → still 409 |
| M15 | as the viewer (no admin password): `airlock-m15` without config renders one `hui-heading-card`, no entity | after a save with one tile: one `hui-tile-card` on `input_boolean.airlock_m5` |

Also seen: the instance's frontend switches `input_boolean` by
`turn_on`/`turn_off`; the pin's `toggleEntity` calls `<domain>.toggle`
when the domain has one (`toggle-entity.ts:13-15` @eb666715ed2) and
Core registers `input_boolean.toggle` (`input_boolean/services.py:43-45`
@7cabde12812): the instance's frontend is, inferred, not the pin.

Consequence: the ADR, the docs page and the approval note say that a
hold or a double tap on a toggling icon acts as one or two taps
(0.56.3-dev). No stored key makes them inert while the tap toggles
(a bound key is an action); the effect is the decided toggle of the
same entity, so the entry stays.

Removed afterwards: the viewer, `input_boolean.airlock_m5`, rule
`ctrl-m5` (the rule set's hash is the one before), dashboards
`airlock-m5`, `-m5n`, `-m14`, `-m14c`, `-m15`. Their journal entries
stay on the instance's page.

### Fable's read of PR 4 (2026-12-06)

No finding on the security path (a text config never passes; the reason
that now enters the record is the one the save path already records).
Taken: `composeConfig` names a place-less refusal as `config: …` (was
`config.the …`, guarded by `TestDashboardSaveNamesWhereItsConfigIsRefused`,
bite shown); the gate and the changes list read `undo_empties` from the
same state (`Held()`); the "what acts" card's drift view carries no
`undo_empties`; a stale comment. The finding on an earlier
`dashboard_update` whose undo was refused behind an emptying undo is
closed by #216 (`undoneSince`, `internal/gate/undocheck.go`;
measured as M14, section 10). The commit was left out of #213 and
brought to `main` on 2026-12-22 (#409).

Measured that day on the test instance (the build of `485cc8d`; the
control on 0.112.2): `dashboard_save` with the config `[1]` answers
"config: the dashboard is not a JSON object" (0.112.2: "config.the
dashboard …"), a card of type `custom:x` answers
"config.views[0].cards[0].type: …" on both. After a `dashboard_update`
over a dashboard without a configuration and a configuration saved by
the administrator, the comparison in `/api/v1/written` carries no
`undo_empties` (0.112.2: `true`). Not measured: the gate's reading from
what the change left, which needs a write whose result differs from what
was sent; `TestWrittenReadsAnEmptyingUndoFromWhatTheChangeLeft` holds it.

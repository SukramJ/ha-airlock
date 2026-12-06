# Plan: after ADR 0017 — the undo behind an emptying undo, and M5–M7 (0.56.2-dev)

Planner's note, 2026-12-06. Two open points of
[`handover.md`](./handover.md): the medium finding of PR 3's review, and
the three measurements of
[`adr0017-dashboards-plan.md`](./adr0017-dashboards-plan.md) §5 that need
a second Home Assistant user. Sources: Core `7cabde12812`, frontend
`eb666715ed2`. Nothing here was run: no test, no instance. Every
statement about behaviour is **read** at those commits or marked
**inferred** / **unverified**.

## 0. Read vs inferred

### The defect, in this repo (read)

- All four dashboard writes record one state, `{dashboard, config}`,
  with `config: null` where Core holds none
  (`internal/catalog/dashboards.go:147-159`, `:228-243`;
  `internal/content/dashboardstate.go:11-19`, `:86-88`).
- An undo runs only when the hash of the present state equals the hash
  of what the change left (`internal/gate/undocheck.go:203-207`,
  `changes.Change.Held`, `internal/changes/changes.go:174-179`).
- The undo of a `dashboard_save` over no config saves `{"views":[]}`
  (`dashboards.go:65`, `:774-777`); its plan's `After` says `null`, Core
  then holds `{"views":[]}`.
- **An undo's result is not kept.** `sendUndo` calls `plan.Apply` and
  never `plan.Left` (`internal/gate/gate.go:1412-1433`); `MarkUndone`
  stores who, when and the intent (`changes.go:62-67`, `:383-404`). The
  forward path reads `Left` (`gate.go:1172`, `:1216`).
- The sequence: `E1` `dashboard_update` on a dashboard without config
  (held `{p1, null}`); `E2` `dashboard_save` (before `{p1, null}`);
  undo `E2` → Core holds `{p1, {"views":[]}}`; undo `E1` → present ≠
  held → `ErrChangedSince`. The "what acts" card and the changes list
  go through the same `undoPlan` (`internal/gate/written.go:295-297`),
  so they show `E1` as changed since.

### Which entries can hold `config: null` (read)

| Entry | Held config `null`? | Its undo writes |
| --- | --- | --- |
| `dashboard_update` | yes, over a dashboard without config | the panel only (`dashboards.go:691-701`) |
| `dashboard_save` | no: a save always stores a config, `Left` reads it back | the config |
| `dashboard_create` | no: `config` is required (`:505-513`) | deletes |
| `dashboard_delete` | no held state (a deletion) | create, then save unless the config before was `null` (`:455-457`) |

So the mismatch hits exactly one pair: an earlier `dashboard_update`
behind an emptying undo of a later `dashboard_save`. The others:

- **delete → undo** restores exactly, `null` included: `createDashboard`
  skips the save for `null` (`dashboards.go:455-457`). An earlier entry
  becomes undoable again. (M12 measured the views byte-identical.)
- **create → undo** deletes; no state is compared afterwards except by
  an older deletion's undo, which asks only whether the `url_path` is
  free (`:855-868`).
- **save over none, not undone**: later entries record their own
  before. No mismatch.
- A dashboard without config cannot be made by a client (`create`
  requires `config`); it is the owner's, made in the UI.

### Core (read, `7cabde12812`)

- A storage dashboard without stored data loads as `{"config": None}`
  (`components/lovelace/dashboard.py:172-176`); `lovelace/config` then
  raises `ConfigNotFound` (`:178-184`, `:137-144`), sent as
  `config_not_found` (`components/lovelace/websocket.py:65-66`).
- `lovelace/config/delete` exists, `require_admin`
  (`websocket.py:169-185`): it removes the store and sets the data to
  `None` (`dashboard.py:161-170`). After it, by the lines above, a read
  answers `config_not_found` — read, not run.
- Core's tests send `lovelace/config/delete` once, on a YAML dashboard,
  and expect a failure
  (`tests/components/lovelace/test_dashboard.py:132-136`). **No test
  with a successful delete was found** (grep over
  `tests/components/lovelace/`).

### Frontend (read, `eb666715ed2`) — two statements of ADR 0017 do not hold at the pin

- On `config_not_found` the panel generates
  `{views: [generateDefaultView(localize, true)]}`
  (`src/panels/lovelace/ha-panel-lovelace.ts:373-375`, `:513-517`): one
  `sections` view with one `grid` section holding one `heading` card
  (`src/panels/lovelace/views/default-view.ts:5-12`,
  `default-section.ts:3-18`). **It names no entity.** ADR 0017
  decision 1 says the generated default "inferred, names every entity";
  decision 11 and `dashboards.go:60-64` give "would bring the generated
  default" as the reason against `lovelace/config/delete`. At the pin
  the reason is not a security reason. What the test instance's
  frontend generates is **unverified** (M15).
- **The frontend never sends `lovelace/config/delete`.** Its
  `lovelace.deleteConfig` saves the generated default
  (`ha-panel-lovelace.ts:479-496`; called from
  `src/panels/lovelace/hui-editor.ts:216`). The data function that
  would send the command (`src/data/lovelace/config/types.ts:56-63`)
  has no caller (grep over `src/`). So the command has no working
  caller at either pin.
- What the frontend shows for `{"views":[]}`: **not read**. Unverified.

### Gestures (read, frontend `eb666715ed2`)

- A gesture is detected by `action-handler`: hold after 500 ms
  (`src/panels/lovelace/common/directives/action-handler-directive.ts:58`,
  `:218-223`), double tap as a second click within 250 ms on the same
  target or a click with `detail ≥ 2` (`:37`, `:288-311`), else tap
  (`:313-314`). Hold and double tap are detected **only** when the
  element was bound with `hasHold` / `hasDoubleClick`.
- The tile card binds them from `hasAction(config.hold_action)` and
  `hasAction(config.double_tap_action)`, the icon likewise
  (`src/panels/lovelace/cards/hui-tile-card.ts:314-315`, `:323-324`);
  `hasAction(undefined)` is **false**
  (`src/panels/lovelace/common/has-action.ts:4-6`). An icon tap without
  an icon action goes to the card (`hui-tile-card.ts:177-186`).
- `handleAction` falls back to `more-info` when the gesture's key is
  absent (`src/panels/lovelace/common/handle-action.ts:50-53`), opens
  the dialog by `hass-more-info` (`:109-116`;
  `src/state/more-info-mixin.ts:25`, `:43`), and `toggle` calls
  `<domain>.toggle` (`:166-168`;
  `src/panels/lovelace/common/entity/toggle-entity.ts:6-18`).
- **Consequence for M5's control** (plan §5 says "one action key
  removed opens `more-info` on that gesture"): true for `tap_action`
  only. On the tile a removed `hold_action` or `double_tap_action`
  means the gesture is not detected at all. The control for those two
  is the key set to `{"action": "more-info"}`. The heading card and the
  entities row are not read here: the measurer reads their binding
  before choosing the control, the same way.

### Users, sessions, context (read, Core `7cabde12812`)

- `config/auth/create` `{name, group_ids?, local_only?}` → `{user}`
  (`components/config/auth.py:84-106`); the non-admin group is
  `system-users` (`auth/const.py:10`).
  `config/auth_provider/homeassistant/create`
  `{user_id, username, password}` (`components/config/auth_provider_homeassistant.py:31-84`).
  Both `require_admin`. Callers that work: the frontend
  (`src/data/user.ts:46-52`, `src/data/auth.ts:119-125`) and this repo
  (`internal/provision/provision.go:316`, `:249`).
- Login: `POST /auth/login_flow`, `POST /auth/login_flow/{flow_id}`,
  `POST /auth/token` with `grant_type=authorization_code`
  (`components/auth/login_flow.py:352-436`, `:442`;
  `components/auth/__init__.py:281-323`). This repo's caller:
  `internal/provision/coreauth.go:62`, `:74`, `:130`.
- A WebSocket service call carries `Context(user_id=connection.user.id)`
  (`components/websocket_api/connection.py:124-126`,
  `commands.py:361-367`). That the entity's new state carries this
  context is **inferred**; M6 measures it.
- `require_admin` on a command raises `Unauthorized` for a non-admin
  (`components/websocket_api/decorators.py:54-69`), answered with the
  code `unauthorized` (`connection.py:375-377`). `lovelace/config` has
  no such decorator (`components/lovelace/websocket.py:130-146`);
  `lovelace/config/save` has (`:149`).
- The frontend keeps its tokens in `localStorage` under `hassTokens`
  (`src/common/auth/token_storage.ts:44`, `:67`); the shape of that
  value is **not read**.

## 1. Decisions

### F1. The fix — *by default (recommendation)*

**Recommended: the journal keeps what an undo left, and the undo check
accepts the state ha-airlock's own undo left in place of the state it
restored.**

1. `changes.Undo` gains `Left json.RawMessage` (`json:"left,omitempty"`).
   The gate reads `plan.Left` after a successful undo, through the same
   confined connection, before it ends (as `gate.go:1172` does for a
   write), and `MarkUndone` stores it. A read that fails leaves `Left`
   empty; the undo stands and its audit result says the state left
   could not be read.
2. `undoPlan` (`undocheck.go:203-207`): the present state is "as the
   change left it" when its hash is in the set `S`: `S` starts as
   `{hash(Held(E))}`; for every change `E'` of the same object
   (`Change.Of`), newer than `E`, made, undone, with `Undone.Left` set
   and `hash(E'.Before) ∈ S`, `hash(E'.Undone.Left)` joins `S`; repeated
   until nothing joins.

In words: *the present is what ha-airlock left when it took back a later
change that started from the state this change left.* The invariant is
kept, and stated more exactly than before: the comparison is still
between the present and a state the journal recorded by reading Core.
For every kind whose undo restores exactly the rule adds nothing
(`Undone.Left` = `E'.Before`, already in `S`).

*Options not taken:*

- (a) **`null` and `{"views":[]}` as one canonical state** in
  `content.DashboardState` or in the hash. Rejected: they are two
  states in Core (`dashboard.py:172-184`) and to a viewer; the page's
  note (`catalog.UndoEmpties`) lives on the difference; and an empty
  config the *owner* saved over none would pass as unchanged. Worse:
  with a standing later `dashboard_save` of `{"views":[]}` over none,
  the earlier update's undo would run under it and leave that save
  not undoable.
- (b) **The update's undo compares the panel only.** Rejected for the
  same last reason: an older change undone under a newer standing one
  breaks the newer one's undo. The whole-state compare is what keeps
  the order.
- (c) **Restore exactly, by `lovelace/config/delete`.** The cleanest
  result: no change in the gate, the Known weakness and `UndoEmpties`
  gone. Rejected: the command has no working caller at the pins — the
  frontend stopped sending it, Core's tests only see it fail (§0) —
  and CLAUDE.md makes an existing caller the specification. An undo
  built on it fails the day Core drops it. It would also reverse
  decision 1 ("declared by no tool"). If the owner wants the exact
  restore, this is the option, with an ADR amendment.
- (d) **The link computed, not recorded** (`before` with
  `emptyDashboard` put in): no journal field, but the gate would trust
  a state nobody read, and would need to know the dashboard kind.

*Better than others:* the frontend has no undo at all. *Better than
before:* an undo was the one write whose result the journal did not
hold; now every write's is. *Right cut:* `changes` stores, `gate`
compares, `catalog` and `content` do not change; no kind is named in
the gate.

**Known limit, unchanged and now said:** a later change that leaves the
same state as an earlier one (a no-op) lets the earlier be undone under
it. This holds today for every kind; the rule does not widen it beyond
states the journal recorded.

### F2. Decision 11 stays, its reason is corrected — *by default (recommendation)*

The undo of a save over none keeps saving `{"views":[]}`. The ADR's
reason changes from "would bring the generated default [of every
entity]" to: **the frontend itself restores "no config" by a save and
never sends `lovelace/config/delete`** (§0). Decision 1's "inferred,
names every entity" is replaced by what the pin generates, with the
instance's version marked measured or unverified by M15. The Known
weakness stays; it gains one sentence: the earlier changes of the
dashboard stay undoable.

### F3. No migration of entries undone before — *by default (recommendation)*

An entry undone by 0.55.0–0.56.1-dev carries no `Undone.Left`, so no
link: the earlier update stays refused (fail closed; "forget" is the
way out). Nothing is released; only the test instance holds such
entries. A back-fill would be option (d) through the back door.

### F4. How M5–M7 are driven — *by default (recommendation)*

- The viewer is a real user in `system-users`, created by the two
  commands of §0 with the admin token.
- **The browser logs in through the login page** as that user
  (username, password, submit). It is the frontend's own path; nothing
  about `hassTokens`' shape is assumed. *Not taken:* injecting tokens
  into `localStorage` — its shape is unread (§0).
- The WebSocket checks of M6/M7 use a token from the login flow of
  §0 (the repo's own caller is the pattern).
- **The dashboards under test are written through ha-airlock**
  (`.measure/m10`'s way: MCP on the published port, approval through
  the page API), so what is tapped is what the server composes. The
  control dashboards are written with the admin token directly:
  ha-airlock would refuse them.
- Entities: an `input_boolean` the measurement creates. Everything it
  creates it removes, the user included; what stays is named in the
  hand-over.

### F5. The controls of M5 — *by default (recommendation)*

Per gesture, the control is a card that must react: `tap_action`
removed (default `more-info`), and for hold and double tap the key set
to `{"action": "more-info"}` (§0, Gestures). This corrects plan §5,
row M5. A gesture counts as "delivered" only when its control opened
the dialog in the same run.

## 2. Order of building

| PR | Content | Files | Acceptance | Who |
| --- | --- | --- | --- | --- |
| A | `fix/dashboard-undo-after-emptying`. Reproducer first, red (G1). `Undo.Left`; the gate reads and stores it; the set `S` in `undoPlan`. ADR 0017: decisions 1 and 11 and Known weakness per F2. `CHANGELOG.md` Fixed. `docs/` page on dashboards if it words the undo (grep "views"). `notes/decisions.md` rows, this plan. **`config.yaml` → 0.56.2-dev** | `internal/changes/changes.go`, `_test.go`; `internal/gate/undocheck.go`, `gate.go` (`sendUndo`, `UndoReport`, the `MarkUndone` seam `:89`, take-back `:1346` passes none), their tests; `cmd/ha-airlock/dashboards_test.go`; `docs/adr/0017-*.md`; comment `internal/catalog/dashboards.go:60-64` | `go test -count=1 ./internal/changes/ ./internal/gate/ ./cmd/ha-airlock/`, then `make ci` once | coordinator (gate and journal are security paths); Opus writes the ADR text from §0, Fable reads it once |
| B | Docs only, after the measurements: ADR 0017 Unverified → measured (or changed, §4); `notes/adr0017-dashboards-plan.md` gains "§10 Measured"; the hand-over. **No version bump** unless a result is contrary | `docs/adr/0017-*.md`, `notes/` | `make lint` | Opus writes from the measurement's output; Fable reads the ADR lines against it |

M5–M7 and M15 do not depend on PR A and can run before it; M14 needs
PR A on the instance. A contrary M5 is its own fix PR (§4).

## 3. Guards

Each accepted red with its message, then green. G1 is written and seen
red **before** any production line changes.

| # | Property | Test | Bite line |
| --- | --- | --- | --- |
| G1 | An earlier panel change is undone after the emptying undo of a later save | `cmd/ha-airlock/dashboards_test.go` `TestServedDashboardUpdateIsUndoneBehindAnEmptyingUndo`, through `launch`: a stand-in dashboard without config; `dashboard_update` approved; `dashboard_save` approved; undo the save (stand-in holds `{"views":[]}`); undo the update → done, the panel's fields before, the config still `{"views":[]}`, one audit record each. Red today: 409 `changed_since` | the loop that adds `Undone.Left` to `S` in `undoPlan` |
| G2 | Nothing else passes | same file, `TestServedDashboardUndoBehindAnEmptyingUndoStaysBound`, table: (a) the owner saved `{"views":[]}` over none, no undone entry → refused; (b) the later save stands → refused; (c) an outside edit after the emptying undo → refused; (d) the later save started from another state (title changed outside between `E1` and `E2`) → refused; (e) the undone entry carries no `left` (journal file written in the old form) → refused. Control: G1's sequence passes in the same table | (d): the condition `hash(E'.Before) ∈ S`; (b): the `Undone != nil` condition; (e): the empty-`Left` skip |
| G3 | The journal keeps what an undo left, and reads entries without it | `internal/changes` `TestMarkUndoneKeepsWhatTheUndoLeft` (round trip through `Open`; an old-form file opens, `Left` empty) | the assignment of `Left` in `MarkUndone` |
| G4 | The undo's read-back is declared and a failed one does not fail the undo | `TestServedChangeSendsHomeAssistantOnlyWhatItDeclaresWhenWrittenAndUndone` (`cmd/ha-airlock/confine_test.go`) stays green with the read inside the confined connection; `cmd/ha-airlock` `TestAnUndoWhoseStateLeftCannotBeReadIsStillUndone` (stand-in fails `lovelace/config` after the save: change marked undone, audit result names it, the earlier update then refused). Control: G1 | the `plan.Left` call in the undo path (removed → G1 red, this test's last assertion still green: say so) |
| G5 | The page agrees with the undo | `cmd/ha-airlock` `TestServedWrittenShowsADashboardAsLeftBehindAnEmptyingUndo`: after G1's first undo the "what acts" card lists the update's dashboard not as changed since. Pin on `written.go:295-297` going through `undoPlan` | route the card around `undoPlan` (a compare of its own) → red |
| G6 | The chain is transitive and kind-blind | `internal/gate` `TestUndoPlanFollowsTheStatesItsOwnUndosLeft`: two links; a link of another object ignored; a kind whose undo restores exactly behaves as before | the fixpoint (one pass only → the two-link case red); the `Of()` condition |

Pins, green before and said so: `TestServedDashboardChangeIsUndone`,
`TestServedDashboardUndoIsRefusedWhenChangedSince`,
`TestServedDashboardPageSaysWhereAnUndoLeavesNoViews`,
`TestEveryWritingToolRecordsALostAnswerAsUnknown` (an unanswered undo
is not marked undone, so it adds no link).

## 4. Measurement protocol (test instance 172.18.4.36, `.ha-test.cred`, never printed)

Set-up, once: admin WebSocket → `config/auth/create`
`{name: "airlock-viewer", group_ids: ["system-users"]}` →
`config/auth_provider/homeassistant/create`; `auth/current_user` on the
viewer's own connection must say `is_admin: false` — **without that
line no row below counts**. `input_boolean.airlock_m5` created.
Through ha-airlock: `airlock-m5` with a `heading`, a display `tile`, a
`tile` with `control: toggle`, an `entities` card, all on that entity.
With the admin token: `airlock-m5n`, the stored config of `airlock-m5`
with the controls of F5. Headless: playwright-core, viewer logged in
through the login page; the script records every WebSocket frame the
page sends whose `type` is `call_service`, and whether
`ha-more-info-dialog` is open.

| # | Claim | Check | Negative control | If contrary |
| --- | --- | --- | --- | --- |
| M5 | Each table entry acts only as composed | per card and, on tiles, per icon: tap, hold (press 700 ms), double tap (two clicks < 250 ms) → no dialog, no `call_service` frame, the entity's `last_changed` unchanged, the URL unchanged. Control tile: the icon tap sends one `input_boolean.toggle`, the state flips; the five other gestures nothing | on `airlock-m5n` the same gesture opens the dialog (F5); the control tile with `icon_tap_action: none` sends nothing. A gesture whose control did not open the dialog is **not performable**, not passed | the entry is wrong: fix PR on `content`/`catalog` (the composed keys) or the entry is removed; ADR decision 3's table and Known weakness; patch or minor bump by what changes |
| M6 | The switch of M5 carries the viewer | `GET /api/states/input_boolean.airlock_m5` (admin) after the icon tap: `context.user_id` = the viewer's id from `config/auth/create` | the same entity switched through ha-airlock's control tool carries the App user's id (`config/auth/list`), through the admin token the admin's: three different ids | ADR Context and Unverified: "runs with the viewer's rights" is reworded to what was seen; no code |
| M7 | A non-admin reads a `require_admin` dashboard's config | `dashboard_update` `require_admin: true` on `airlock-m5`; viewer's WebSocket: `lovelace/config {url_path}` → the config | same connection: `lovelace/config/save` → `unauthorized`; and the `is_admin: false` line | ADR Consequences (two bullets), the schema text `dashboards.go:96` ("does not keep its configuration from other users"), the docs page: all three say what was seen. A behaviour text change: patch bump, `docs/tools.md` regenerated |
| M7b | *Observation:* where the frontend sends the viewer who opens `/airlock-m5` with `require_admin: true`; whether `lovelace/dashboards/list` shows it to them | headless, viewer | the admin opens the same URL and sees the dashboard | fills the ADR's Unverified item on routing; nothing depends on it |
| M14 | The fix on a real Core | App 0.56.2-dev: a dashboard made in the UI without config; `dashboard_update`, `dashboard_save`, undo, undo through the page API → both undone, config `{"views":[]}`, panel as before | the same sequence on 0.56.1-dev (run first, before the update): 409 `changed_since` on the second undo | F1's premise about what Core holds after the save fails: back to this plan |
| M15 | What "no config" shows on the instance's frontend | headless, admin: a new dashboard without config → count the cards and the entities in the rendered view | the same dashboard after a save with one tile shows that tile | ADR decision 1 says what was seen; if every entity: F2's wording keeps "may name every entity, by version" |

Not measured, staying Unverified in the ADR: Core's permission check on
the service call (M6 reads the user, not the check); a later frontend.
Clean-up: the viewer (`config/auth/delete`), `airlock-m5`,
`airlock-m5n`, the M14 and M15 dashboards, the helper.

## 5. Version and files

- `config.yaml`: **0.56.2-dev** with PR A (a fix). PR B: none.
- `CHANGELOG.md` `[Unreleased]` → Fixed: a dashboard's earlier panel
  change can be undone after the undo of a later save left it without
  views.
- The journal file gains one optional field; older files open
  unchanged (G3). The audit log's format does not change.
- No new dependency, no new endpoint, no new tool; `docs/tools.md`
  unchanged unless M7 is contrary.

## 6. Decided by default, and what is asked

By default (recommendation): F1 the journal keeps what an undo left and
the check follows it; F2 decision 11 kept, its reason corrected; F3 no
migration; F4 login page, writes through ha-airlock, controls by admin
token; F5 the corrected controls.

**To ask: nothing.** No scope boundary is touched, the writes are on
the test instance, and the journal's new field is additive. Said
because the standard asks for it: F1 is not the smallest fix, and
option (c) would be the better result if `lovelace/config/delete` had
a caller. It has none, so F1 is the best architecture reachable.

Rows for `notes/decisions.md` (not written by this plan):

```
| 2026-12-06 | ADR 0017 follow-up | F1: the journal keeps what an undo left; an undo accepts the state a later undo of ha-airlock left (not: null = empty views; not: lovelace/config/delete) | by default (recommendation) | [adr0017-followup-plan §1](./adr0017-followup-plan.md) |
| 2026-12-06 | ADR 0017 follow-up | F2: decision 11 kept; its reason is that the frontend restores "no config" by a save and never sends lovelace/config/delete | by default (recommendation) | [adr0017-followup-plan §1](./adr0017-followup-plan.md) |
| 2026-12-06 | ADR 0017 follow-up | F3: entries undone before 0.56.2-dev are not back-filled; the earlier change stays refused | by default (recommendation) | [adr0017-followup-plan §1](./adr0017-followup-plan.md) |
| 2026-12-06 | ADR 0017 follow-up | F4: M5–M7 as a real non-admin through the login page; dashboards under test written through ha-airlock, controls by admin token | by default (recommendation) | [adr0017-followup-plan §1](./adr0017-followup-plan.md) |
| 2026-12-06 | ADR 0017 follow-up | F5: M5's control for hold and double tap is an explicit more-info, not a removed key | by default (recommendation) | [adr0017-followup-plan §1](./adr0017-followup-plan.md) |
```

# UX block after ADR 0008 step 6 — plan

Planned by Fable on 2026-12-01 over `main` at `1e500a1` (0.35.1-dev);
the owner's decisions in section 7. Every claim is **read** at the cited
line unless marked *measured* (from `notes/handover.md`, the 0.35.0-dev
measurement) or *unverified*. Nothing here was run. No item needs an ADR
as decided; item 6's rejected alternative would.

## 1. Place per entity and use (a defect, wider than the card)

- `content.Named.Places` is one map per entity, the first place wins
  (`internal/content/content.go:35-37`, `internal/content/script.go:620-626`);
  `judgeNamed` looks it up by id alone (`internal/gate/content.go:316-317`).
  *Measured:* a control deny on the helper is reported at
  `triggers[0].entity_id`, where it is only read, not at the denied use
  `actions[1].target.entity_id`.
- The same place feeds `given(args, place)` (`internal/gate/content.go:255`):
  an update that gives only `actions`, with a denied target first named in
  `triggers`, is answered `storedRefused` instead of the place. Derived
  from the read, *unverified* by a run.
- `internal/phrase` holds no place text; the refusal text is
  `internal/gate/content.go:258`, the card's `written.at`
  (`web/src/i18n/en.ts:315`).
- **Design:** `Places` becomes `struct{ Control, Read map[string]string }`.
  `scriptCheck.entity` already receives the class and records into the
  matching map; `Scene` fills Control only (`content.go:128`).
  `readingAll` (`internal/gate/content.go:211-213`) takes the Read place,
  else the Control place; `refuse` takes the class.

## 2. The card after the rules are applied: it does not reload

- `airlock-rules-changed` (`web/src/components/airlock-rules.ts:313-315`)
  has one consumer, `web/src/app.ts:189`, which reloads the status only.
  The written card loads at `airlock-written.ts:150` and `:193` only. This
  settles the hand-over's open point: the card stayed *flagged* because it
  does not reload.
- **Design:** no second event consumer. The status already carries
  `rules_hash` (`internal/panel/api.go:224`); the app binds it to
  `airlock-written`, which reloads when it changes.
- The same staleness exists between the written and the changes card after
  an undo: one event, `airlock-changes-changed`, sent by both, each card
  reloading on it.

## 3. Undo

- The changes card's undo is unguarded too: one press
  (`web/src/components/airlock-changes.ts:226`).
- The page's guard is the second press with Cancel
  (`airlock-rules.ts:287-290`, `:365`; `app.ts:171-174`).
- **Design:** one two-press undo control in `web/src/components/cell.ts`,
  used by both cards; the confirming text names the effect ("deletes
  automation X in Home Assistant"). "Check again" moves to the card's top,
  away from the items' actions.

## 4. Count and placement

- The page never polls `status` (`app.ts:127-131`, `:155-162`; only
  approvals and clients have timers), so step 6's plan §7 premise was off.
  A count in `status` would still tie the kill-switch card's read to one
  Core GET per item plus the registries.
- **Design:** the card emits its count from the answer it already loaded;
  the app shows it in the card's header and, above zero, as a notice line
  in the top card. No further Core read. The card stays above the changes.

## 5. The rules check lists what the draft would flag

- The seam exists: `Writer.Written(ctx, set, callerOf)` takes the set
  (`internal/panel/written.go:21`); `checkRules` already reads Core for
  effects (`internal/panel/draft.go:119-124`).
- **Design:** a gate function reads the present states and the snapshot
  once and judges under both sets; `checkShown` gains `written`: the items
  whose decision differs, with rule and place, and `unread` as for effects.
  Apply stays free of Core reads (`draft.go:166-170`); the `shown` hash is
  unchanged. Shown only, no second press (decision 4).

## 6. `description: ""` — stays as recorded

- The frontend's save dialog always sends `description`, empty when unset
  (`frontend/…/dialog-automation-save.ts:81,100`); Core's schema has no
  default (`core/homeassistant/components/automation/config.py:55` at
  `cb180946f06`). *Measured:* rename and rename back leaves the item
  *changed since*.
- `changes.Hash` is exact by design (`internal/changes/changes.go:359-383`)
  and the undo binds to it (`internal/gate/gate.go:1017-1023`). A per-key
  equivalence would put a Home Assistant fact into the undo's one
  invariant and amend ADR 0006.
- The allowed/flagged decision is made over the present state and is
  unaffected; only the card's undo is lost. Step 7 (delete) is the exit.
- **Design:** wording only; the card says which fields differ.

## 7. Decisions of the owner (2026-12-01)

1. **The cut:** items 1–6 in one pull request, 0.36.0-dev — *against
   the recommendation* (three PRs: the gate fix 0.35.2-dev, the page
   0.36.0-dev, the check 0.37.0-dev, so the defect fix waits for no page
   work and each is measured alone). The owner chose one review and one
   measurement. The page requirements (a)–(d) of section 12 go in a
   second pull request, 0.37.0-dev, as recommended (section 12.4).
2. **Item 6:** wording only, as recommended.
3. **Count:** from the card's own answer, as recommended.
4. **Would-be flagged at Apply:** shown, no second press, as recommended;
   the second press stays reserved for loosening.
5. **Undo guard:** both cards through one control, as recommended.
6. **Web behaviour tests:** a step of their own after this block, as
   recommended (a runner is an npm dependency decision).

## 8. Guards and bite lines

| # | Guard | Bite line |
| --- | --- | --- |
| U1 | `internal/content`: an entity triggered on and targeted has two places | the class-keyed write in `entity` |
| U2 | Composition root: a control deny gives `actions[1].target.entity_id` in the audit record and in `api/v1/written`; step 6's G2 still holds | the class in `refuse` |
| U3 | An `actions`-only update with a denied target names the place; a `triggers`-only update over a stored denied action gets `storedRefused` | the same line (test-first: red today) |
| U4 | A read of an automation withholds with the Read place | `readingAll`'s merge |
| U5 | The check lists an item a draft deny would flag and none for an unchanged draft; registries unreadable give `unread`, never an empty list | the draft-set judging; the error branch |
| U6 | The check only reads (as G6) | the `readOnly` wrapping |
| U7 | The bundle and both languages hold the new strings (`page_text_test.go`) | the strings |

`web/` has no behaviour test runner (`web/package.json:6-9`): items 2–4
are guarded by text only and proven on the instance.

## 9. Cut and measurement (PR 1, 0.36.0-dev)

One pull request, 0.36.0-dev: `config.yaml`, `CHANGELOG.md` and the
`docs/` sidebar page in it. Items 1 and 5 are security path (gate,
content, panel draft) and the coordinator's own, with Fable's read before
merge; the page part (items 2–4, 6's wording) may go to `impl`.

On the owner's instance, `automation.ha_airlock_test_automation` and
`input_boolean.ha_airlock_test`, with the three measuring rules of the
hand-over again:

0. *Control:* the card empty, the helper `off`.
1. Create the automation: *allowed*.
2. Draft the control deny, press Check: the check lists the automation as
   would-be flagged. *Negative control:* a draft changing an unrelated rule
   lists none.
3. Apply: the card turns *flagged* without a reload, at
   `actions[1].target.entity_id`, header count 1.
4. Remove the deny: *allowed* without a reload, the count gone.
5. Undo, first press: nothing deleted (config still 200). Second press:
   gone, and the changes card shows it undone without a reload.
6. The owner removes the rules.

## 10. Not in this block

- Per-key normalisation (item 6).
- A web test runner (decision 6).
- A sidebar badge outside the page (*unverified* whether an Ingress panel
  can carry one).
- Reloading the in-force card on a rules change (it loads on demand,
  `airlock-in-force.ts:182-185`).
- Step 7 (dismiss, delete).
- Floors by name (decision 12.4 e): the resolver reads no floor
  registry (`internal/resolve/resolve.go:84` reads areas only), so it
  would be a new read.

## 11. Better than others, better than before, the right cut

**Others.** Home Assistant knows no writer and no permission. ha-mcp:
*unverified* (not on this machine).

**Before.** The place named a use that was not refused; the flag appeared
only on a manual reload; a destructive button had no second press; a
tightened rule showed its effect on what was written only after Apply.

**The cut.** The place stays the check's output, the gate only selects by
class. Freshness hangs on the rule hash the server already states, not on
a second consumer of an event. The count costs no read. The check judges
with the write's own function, so the draft cannot disagree with the card.

**Is it the best architecture?** For items 1–5, yes. One respect is not:
the page's behaviour is unguarded by tests — a gap of all of `web/`, left
for its own step. The single pull request is the owner's choice over the
recommended three.

## 12. The owner's page requirements (PR 2, 0.37.0-dev)

The requirements the owner set on 2026-12-01 (`notes/handover.md`,
section "0.32.0-dev measured": card order, long lists, area by name, the
*Changes* title), planned by Fable as an extension. Read unless marked.
None touches a gate decision; none needs an ADR.

### 12.1 What is there, and the design

**(a) Order and grouping.** Today: approvals, clients, rules, in-force,
what-if, written, changes, audit (`web/src/app.ts:192-199`); the audit
log is last, under the two longest cards. **Design:** three groups with a
heading each — *Waiting* (status, approvals), *What happened* (written,
changes, audit), *What may happen* (clients, rules, in-force, what-if).
The long lists start collapsed. The written card leads its group.

**(b) Long lists.**
- Audit is paged by the server, 100 per request with a `before` cursor
  (`internal/panel/api.go:23`, `:252-285`); the card shows one page with
  "Older" (`airlock-audit.ts:135`, `:175`). No filter.
- In-force is unpaged, one row per entity Core knows
  (`internal/panel/inforce.go:146-171`), filtered on the server by area
  and domain only.
- Changes is unpaged, the whole journal with its full view
  (`internal/panel/changes.go:135-160`); it can exceed 200 entries.
- **Design:** one shape for all three: a capped `limit`, a cursor, filters
  evaluated by the server (a filter over one page in the browser would
  wrongly claim "none"). Audit: `limit` (default 25), filters `decision`,
  `client`, `tool`; a chain break is reported whatever the filter.
  In-force: `after=<entity_id>`, `limit` 50, a total, an id search beside
  area and domain. Changes: `before=<id>`, `limit` 25. One pager control
  in `web/src/components/cell.ts`.

**(c) Area by name.** The row and the explain view show the area id
(`inforce.go:112`, `:251`; `airlock-in-force.ts:346`, `:367`); the
filter is a text input (`:296`). The resolver already calls
`config/area_registry/list` per decision (`internal/resolve/resolve.go:84`)
but keeps only id, floor and labels (`:45-50`). **Design:** keep `name`
from that same answer, no new command; the in-force answer gains
`area_name` per row and `areas: [{id, name}]`, which fills a select. The
filter value and every decision stay the id. *Unverified:* that the
answer carries `name` (Core not read for this) — read before building.

**(d) The *Changes* title by name.** The title is kind and object id
(`airlock-changes.ts:10-17`). The journal holds no name
(`internal/changes/changes.go:49-80`); the plan's name goes to the
approval only (`internal/gate/gate.go:811`). `ChangeView.Name` exists
(`internal/panel/changes.go:36`, filled at `:61` from `d.Name`; whether
the list path fills it is to be read when building). The name is in the
recorded states under a key per kind (`alias` for scripts and
automations, `name` elsewhere; *unverified* per kind). **Design:** one
function per `catalog.Kind` from state to name; the view fills
`name_before` and `name_after` from Before and Held. No journal field,
no Core read; old entries and the written card are covered. Title:
"automation A → B changed (automation.x)".

### 12.2 Guards and bite lines

| # | Guard | Bite line |
| --- | --- | --- |
| V1 | Composition root: in-force gives `area_name` and `areas`; a rule over the area id decides the same after the area is renamed | the name's fill |
| V2 | For every written kind of `catalog.Kinds()` (fails for a kind without a case): a rename gives two names, a creation one | the kind's case |
| V3 | Changes and in-force pages cover the list with no gap and no duplicate; `limit` is capped | the cursor comparison |
| V4 | An audit filter never hides a chain break; a filtered page lists a matching record from beyond the first 100 | the break's report; the filter in the read |
| V5 | `Routes` and `page_text_test.go` extended | the strings |

The audit read's filter is the coordinator's; the rest may go to `impl`.

### 12.3 Measurement additions

Reads, except one approved alias update of the test automation.

1. In-force: the area select lists names. *Control:* one area's row count
   equals `entities_list` for that area.
2. Paging: "Older" through two audit pages, no seq missing or doubled.
   Filter `decision=deny`. *Negative control:* a decision that never
   occurred gives the empty text, not an error.
3. `automation_update` of the test automation's alias (parked, approved):
   the title shows "old → new". Undo it: the title reversed.
4. The changes pager reaches the oldest entry.

### 12.4 Decisions of the owner (2026-12-01), all as recommended

a. **Cut:** a second pull request, 0.37.0-dev, after 0.36.0-dev.
b. **Grouping:** the three groups above.
c. **Filters:** on the server, so a filter speaks of the whole list.
d. **Name source:** derived from the recorded states, one function per
   kind; no journal field.
e. **Floors by name:** not in this block (a new registry read).

### 12.6 Added after the measurement of 0.36.0-dev: an old key, a new object

Measured on 2026-12-01 (`notes/handover.md` top section): a standing
change whose editor key no longer exists is listed *undecided* when
another object has since taken its entity id. It must be left out, as a
vanished object whose entity is gone is. The owner put the fix into this
PR. Test first: a journal with a standing create under key A, the editor
404 for A, the entity standing with `unique_id` B → not listed; bite line
the key comparison in `settleVanished`. Fable reads first where the
snapshot gets `unique_id` from (Core's entity registry commands, at the
pin) and whether scenes' key is their `unique_id` too.

### 12.5 Better than before, the right cut

The page answers "what happened" and "what may happen" in separate
places; a filter speaks of the whole list; an area and a change are named
as the owner knows them. The names come from data already read (the
resolver's area answer, the journal's states), so no new path reaches
Core around the gate's view. Is it the best architecture? Yes; the one
open respect is the same as PR 1's: the page's behaviour has no test
runner (decision 6).

## 13. The page redesign (PR 3, 0.38.0-dev)

Asked by the owner on 2026-12-01 after the measurement of 0.37.0-dev was
cut short: "the unclear UI makes working very hard; the lists are
extremely long and must be filterable very well; the rules editor is
important." The design was shown as a canvas
(<https://claude.ai/artifact/Em8h4gpHoCGmPSQoFW7cmS>, four screens:
overview and navigation, rules editor, activity as the list pattern,
access).

### 13.1 Decisions of the owner (2026-12-01, wizard)

a. **Layout:** a side navigation with one view per area (overview,
   approvals, activity, rules, access, applications, settings); the
   overview shows counts, the waiting approval and the latest calls; each
   view has its own address. As recommended.
b. **Rules editor:** a table of the rules with search and filters, a form
   beside it (selectors picked by name: areas, floors, labels, entities,
   devices, domains), a draft over several rules with a sticky bar
   (check, discard, apply; loosening takes a second press), the server's
   effect check under the form, the text mode kept as a switch. The form
   produces the same rule-set text; check and apply stay the server's,
   bound to the hash. As recommended.
c. **Lists:** one list pattern for activity (audit, changes, written),
   access and rules: search, filter chips, facet columns with counts,
   saved filters, counter, expandable rows, pages; filters on the server;
   the filter state in the address. As recommended.
d. **Cut:** ONE pull request (recommended: three — A navigation and the
   list component, B the rules editor with the name pickers, C access
   facets — each measurable alone). The owner chose one to save rounds;
   the reasons for three are on record here.

### 13.2 Open before the build

- Fable's plan: the routes the pickers and facets need (a registry read
  for the page behind the guard: areas, floors, labels, devices,
  entities by name), where saved filters live (per administrator, beside
  `internal/prefs`?), facet counts on the server, the guards and their
  bite lines, and the address scheme.
- The measurement of 0.37.0-dev (§12.3 plus handover points 5–7) is still
  open, see `notes/handover.md`.

### 13.3 Server (Fable's plan, 2026-12-01; Core at `cb180946f06`)

One list envelope for the four lists: `{items, total, next,
facets:{<name>:[{value,name?,count}]}}`, cursor `after`, `limit` capped by
`pageLimit` (`internal/panel/api.go:308`). Filter parameters repeat (OR
within one, AND across). A facet is counted over the whole filtered list,
without its own selection.

| Route | Change | Source | Security path |
| --- | --- | --- | --- |
| `GET /api/v1/audit` | params `decision, client, tool, event, rule, q`; adds `total, facets`; envelope; `verified, broken` stay | the one walk of `Log.Read` (`internal/audit/audit.go:295-311`); `audit.Filter` (`:252`) takes lists; counting in the callback | **audit**: coordinator; verification stays ahead of the filter (`:299-301`) |
| `GET /api/v1/changes` | params `kind, client, tool, state, q`; envelope | `a.changes.List()` (`internal/panel/changes.go:188`) | no |
| `GET /api/v1/written` | paged (unpaged today, `internal/panel/written.go:146-171`); params `state, kind, client, q`; adds `flagged` | `Writer.Written`, unchanged | shows gate decisions; none changes |
| `GET /api/v1/in-force` | params `class` (default `control`), `effect, label, floor, group`; rows gain `labels, floor`; facets effect, area, domain, label | same reads (`internal/panel/inforce.go:165-176`); every matching entity decided for `class` through `gate.DecideItem/DecideEntity` (`:126-128`); today only the page's rows (`:207-211`) | mirrors the gate: Fable read |
| `GET /api/v1/names` (new) | `kind` (the nine `Selector` lists, `internal/rules/rules.go:168-176`), `q`, `ids`, `limit` → `{items:[{id,name,count?,known}], total}` | see below | no; names are untrusted text, shown only |
| `GET`, `POST /api/v1/filters`, `POST /api/v1/filters/delete` (new) | `{view,name,query}` | `prefs.Store` | no |
| `GET /api/v1/rules` | adds `classes:[{class,effects}]` | `Class.Accepts` (`rules.go:105`) | no (read) |

`rules/check`, `rules`, `rules/accept`, `rules/reset` (`api.go:173-176`)
are unchanged. The form posts the same `{base,rules,shown}`
(`internal/panel/draft.go:148-152`); there is no second apply path.

**Names.** A new `resolve.ReadNames`, through the panel's `resolve.Core`
(`api.go:60`). Areas: held (`internal/resolve/resolve.go:50-55`). Devices:
`config/device_registry/list` already read (`:85`); keep `name`,
`name_by_user` (Core `helpers/device_registry.py:846-847`). Entities:
`config/entity_registry/list` already read (`internal/resolve/snapshot.go:138`);
keep `name`, `original_name` (Core `helpers/entity_registry.py:418-421`).
Floors and labels: two commands resolve does not send yet,
`config/floor_registry/list` and `config/label_registry/list` (Core
`components/config/floor_registry.py:158-168`, `label_registry.py:129-139`);
the catalogue already sends both (`internal/catalog/registries.go:128`,
`:147`). Domains, integrations, device classes, entity categories:
distinct values of the snapshot's targets, with counts (Core's list item
carries no `device_class`, `helpers/entity_registry.py:393-425`). A failed
read answers 502 with no items. Rule text holds ids only.

**Saved filters.** `prefs.Preferences` gains `Filters`, keyed by the
guard's user id (`internal/panel/guard.go:76-87`), never the body. View
from a fixed set, 20 per view, name ≤ 64 runes, query ≤ 512 bytes;
bounded by `MaxFile` (`internal/prefs/prefs.go:22`). `Set` compares the
struct with `==` (`prefs.go:96`): needs an `empty()` method.

### 13.4 Page

- `app.ts`: shell with side navigation, router on `location.hash`
  (`#/activity/audit?decision=deny`); status, kill switch, draft, badges.
- `components/airlock-list.ts`: the one list. A view supplies
  `fetch(query)` and `renderRow`.
- Views: overview, approvals, activity (three tabs), rules, access,
  clients, settings.
- `rules/rule-text.ts`: pure; `parse(text)`, `write(model)`; the form
  edits the parsed object in place, unknown keys stay (a form that drops
  `except` or `enabled` would loosen a rule silently; the server refuses
  unknown fields, `internal/rulestore/rulestore.go:398`).
- `airlock-rule-form.ts`, `airlock-name-picker.ts`; the sticky bar calls
  `postCheck`/`postApply` (`web/src/api.ts:616-622`).
- Deleted: the card groups (`web/src/app.ts:212-240`), the per-card list
  and pager code, `renderPager` (`web/src/components/cell.ts:133`), the
  textarea-only editor, the event relay (`app.ts:213-215`).

### 13.5 Guards

| # | Test | Asserts | Bite line |
| --- | --- | --- | --- |
| W1 | `TestServedAuditFacetsCountTheWholeLog` (root) | counts and `total` cover records beyond the page; a break is reported under any filter | the count in the walk's callback |
| W2 | `TestServedInForceFacetsCountEveryEntity` (root) | with `limit=1` the effect counts sum to `total` and equal the gate's decisions | the decision loop over `matching` |
| W3 | `TestChangesAndWrittenFiltersSpeakOfTheWholeList` | a match beyond page one is listed; facets ignore their own selection | the filter before the cut |
| W4a | `rule-text.test.ts` (`node --test`, in `make web`) | `write(parse(in))` equals `out`; an unknown key is kept | the object spread in `write` |
| W4b | `TestFormFixturesCheckToTheSameRuleSet` (root, real `rules/check`) | `in` and `out` give one hash; the unknown-key fixture is refused | `DisallowUnknownFields` (`rulestore.go:398`) |
| W5 | `TestSavedFiltersBelongToTheirAdministrator` | B reads none of A's, cannot delete them; the 21st refused | `prefs.Get(userID)`; the count check |
| W6 | `TestServedNamesNeedTheGuardAndSendOnlyListCommands` (root) | 403 without admin or token; only list commands reach Core | `ProtectWithin` (`api.go:217`) |
| W7 | `TestServedPageEditsTheRules` extended (`cmd/ha-airlock/panel_test.go:505`) | one call site posts to `api/v1/rules` | a second `postApply` |

Commits: 1 audit filter and facets (coordinator; reviewable alone) · 2
names in `resolve` · 3 envelope, changes, written, in-force · 4 filters in
`prefs` · 5 shell, router, list · 6 `rule-text`, form, pickers · 7 access
and overview · 8 `config.yaml` 0.38.0-dev, CHANGELOG, docs, bundle.

### 13.6 Better than before, the right cut

- Better than before: one list instead of four; counts over the whole
  list; rules edited by Home Assistant's names, stored by id.
- Right cut: the browser edits, the server parses, checks and applies;
  names from reads resolve already makes, plus two.
- Best architecture: yes for the server; for the page only with W4a.
- Objections on record: one PR puts the audit read (a security path)
  inside a large page diff — commit 1 reviewable alone; the effect facet
  decides every entity per request (measure on the instance); whether
  Home Assistant's address carries the frame's hash is unverified;
  entity names are not unique, a picker shows name and id.

### 13.7 Decisions of the owner on the plan (2026-12-01, wizard), all as recommended

1. Page test runner: `node:test` now, no dependency, in `make web` (W4a).
2. Envelope: unified for the four lists (`items, total, next, facets`).
3. Access: a class selector, default `control`.
4. Draft on navigation: kept in the shell while the page is open, with a
   badge on Rules; nothing stored that was not applied.
5. Audit search includes the (redacted) arguments.
6. Saved filters in `preferences.json`, per administrator, 20 per view.
7. Facet selection: several values (OR within a facet, AND across).
8. Overview: composed from the lists (`limit` small, `total`, `flagged`);
   no route of its own.

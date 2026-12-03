# Plan: read back a creation, take back a restored entry (0.42.1-dev)

Fable, 2026-12-03. Read at Core `cb180946f06` and ha-airlock `8865423`;
nothing was run. The coordinator re-read the citations marked ✓. Lines
marked *inferred* are conclusions, not reads. Background and the owner's
four decisions: `notes/script-key-restore-fact-note.md`.

## a. Tools affected

- Steerable key: `script_create` (`internal/catalog/scripts.go:303`) and
  the eight helper `<domain>_create` tools (`internal/catalog/helpers.go:760`).
- Same mechanism, key not steerable: `scene_create` (`scenes.go:435`),
  `automation_create` (`automations.go:292`), both `SourceCreated` with
  `Creates`. *Inferred*: read back all four kinds; a random key never trips it.
- Out of scope: area and label create (`registries.go:411-415`; Core's
  `helpers/area_registry.py` and `label_registry.py` keep no deleted list);
  `entity_update` has no `new_entity_id` (`internal/catalog/entities.go`).
- The undo of a deletion is structurally exempt: it runs in `UndoReport`
  (`internal/gate/gate.go:1012-1076`), never through `write` (`gate.go:880`),
  no client reaches it (`gate.go:999-1002`), it needs a `changes.Admin` and
  compares `Attached` (`deletions.go:59-66`). *Inferred*: no bypass while
  the check sits only in `write`.

## b. Where the read-back sits

- In `Gate.write`, after `plan.Apply` returns the object (`gate.go:895`),
  before `finish` (`gate.go:943`).
- The reader is catalog code: a new `Change.Restored func(ctx, core,
  object) ([]string, error)`, set by one shared constructor that reuses
  `attachedKeys` (`deletions.go:75-77`). Catalog code because its
  `TestMain` (`internal/catalog/declared_test.go:90-108`) demands every
  declared endpoint be seen sent by a catalog test.
- Fail closed: a creation with `Creates != ""` and nil `Restored` is
  refused in the existing `undeclared_change` switch (`gate.go:789-796`).
- Endpoint `config/entity_registry/get` (the list's entry lacks
  `device_class` and aliases: Core `helpers/entity_registry.py:404-425`
  vs `:436-442`). Helpers declare it already (`helpers.go:763`);
  `script_create`, `scene_create`, `automation_create` must add it
  (`scripts.go:305`, `scenes.go:438`).
- Entity id: `Apply` already returns it (`editorEntityOf`, `scenes.go:403`;
  `entityOf`, `helpers.go:656` ✓ called at `:884`). Expected: script
  `plan.Sentence.Object` (`scripts.go:333`); helper nothing is asked
  (`helpers.go:876` ✓), *inferred* `<domain>.<unique_id>`. Caveat: Core
  names a stored helper's entity from its name (`components/input_boolean/
  entity.py:30-34`; id from `helpers/collection.py:96-106`), so a fresh
  helper can differ → false refusal, fail closed, to be measured.
- Timing: helper create awaits `async_add_entities`
  (`collection.py:676`, `:313-322`, `:535-536`), *inferred* entry present
  at the answer. Script: the POST answers before the reload
  (`components/config/view.py:140-143`), the existing poll stays.
- Gap: an `Unconfirmed` creation (`scripts.go:343-346`, `gate.go:961`) is
  never read back (decision 3).

## c. What counts as restored

- Rules select on entities, domains, devices, areas, floors, labels,
  device classes, integrations, entity categories (`internal/rules/rules.go:166-177`).
- **`device_class` is missing from the fact note**: Core restores it
  (`entity_registry.py:1696` ✓), `resolve` reads it ahead of the original
  (`internal/resolve/resolve.go:133-134` ✓). It must count.
- Minimum set: labels not empty, `area_id` set, `device_class` set, entity
  id other than expected. Not selector-relevant: name, icon, aliases,
  categories, `hidden_by`, `disabled_by` (the name shows on approval pages,
  `gate.go:1159-1180`). Options excluded (a fresh entry may carry initial
  options, `entity_registry.py:1710-1712` ✓).

## d. The take-back

- The existing way back: `undoPlan` (`internal/gate/undocheck.go:151`) plus
  `Apply` under `confine(..., back, writes)` as at `gate.go:1048-1049`.
  Script: the `UndoOnly` DELETE (`scripts.go:306`); helper: the `UndoOnly`
  `<domain>/delete` (`helpers.go:763`). No forward delete declared, so
  `TestServedScriptCreateDeletesOnTheWayBackOnly`
  (`cmd/ha-airlock/scripts_test.go:364`) keeps its meaning.
- Journal: the record exists before the write (`gate.go:883-890`); settle
  it with the object, then `MarkUndone` (`changes.go:279`) by a fixed
  system `Admin`.
- Audit: `tool_call`, decision `restored_entry`; result `refused: home
  assistant gave back a deleted entry (<fields>); taken back; change <id>`,
  or `…; NOT taken back: <error>; change <id>` — then a new journal field
  modelled on `Unconfirmed` (`changes.go:93-96`), flagged on the page like
  `internal/panel/changes.go:216`, undo offered.
- Client: an error, no result. Approval: consumed (`approval.go:57`).
- Core afterwards: `async_remove` puts the entry back in the deleted list
  (`entity_registry.py:1840-1862`); the key keeps failing until Core purges
  it after 30 days (`:97`). The message says so.

## e. The watch prune

- In `compare`, after the loop (`internal/watch/watch.go:432-455` ✓),
  delete from `next` every id of `base` not in `present`.
- Absent = no registry entry and no state (`present` is the union:
  `internal/resolve/snapshot.go:157-176`). A failed read returns before the
  loop (`watch.go:415-418`): nothing pruned.
- `nextNoted` and `pending` are already built from present ids only.
- Effect: a returning id has no baseline, `before()` returns nil
  (`watch/store.go:92-95`), noticed as new.
- Residual (*inferred*): delete and create inside one quiet window (2 s,
  `watch.go:88`) is never seen absent; only the read-back covers that.

## f. Guards

All through the composition root, new file `cmd/ha-airlock/restored_test.go`;
style reference `TestServedDeletionIsUndoneUnderItsKey`
(`deletions_test.go:352`).

| # | Test | Asserts | Bite line |
|---|---|---|---|
| 1 | `TestServedCreationThatRestoresADeletedEntryIsTakenBack` (script) | delete a labelled script, create again: error, store empty, change undone, audit `restored_entry`; control: a fresh key succeeds | the `plan.Restored` call in `write` |
| 2 | same for `input_boolean_create` | as 1, helper | same line |
| 3 | `TestServedRestoredCreationThatCannotBeTakenBackIsFlagged` | DELETE answers 500: page flags it, audit "NOT taken back" | the journal mark |
| 4 | `TestServedCreationWithoutAReadBackIsRefused` | nil `Restored` refused | the nil check in the switch |
| 5 | `TestServedReturningEntityIsNoticedAsNew` (`opened_test.go`, near `:543`) | removed, a pass, returns with the same registry id: listed as new | the prune loop |

The declaration guards (`confine_test.go:213`, catalog `TestMain`) cover
the new `get`. Stand-in: `internal/provision/provisiontest/home.go`, which
models the restore for config stores (`:487-533`); it needs a helper store
with the same `register`/`unregister` and `device_class` among the
restored fields (`:509`).

## g. Docs

`config.yaml` `0.42.1-dev`; `CHANGELOG.md` (Unreleased / Security);
`docs/changing-configuration.md` (creation and undo); `docs/audit-log.md`
(new decision); `docs/tools.md` regenerated; ADR 0007 after `:211-218` one
line that a creation is read back; ADR 0006 near `:541` a cross-reference.

## h. Measurement after the build

Fresh `ha_airlock_restore_test` objects only, every step with the owner's yes.

| Step | Action | Expected |
|---|---|---|
| 1 | create a helper through the tool | succeeds (control: fresh) |
| 2 | label it, delete it, create it again | refused, `input_boolean/list` unchanged, audit `restored_entry` |
| 3 | repeat step 2 | refused again |
| 4 | steps 1–3 for a script | same |
| 5 | watch: delete a labelled test helper in the UI, a pass, re-create it in the UI | listed as new; control: an unrelated change raises nothing |
| 6 | create a helper whose name's slug differs from its entity id | the false-refusal case of b |

### Measured (2026-12-03, 0.42.1-dev, with the owner)

Measuring rules `measure-restore-helper` (`configure:helper`, `ask`, domain
`input_boolean`) and `measure-restore-script` (`configure:script`, `ask`,
domain `script`), every client. Labels set by the owner in the UI
(`entity_update` sets no labels).

1. `input_boolean_create` `ha_airlock_restore_h`: created (control).
2. Label `airlock`, deleted through the tool, created again: refused
   „the creation was taken back …“, audit `restored_entry`,
   `input_boolean/list` the three helpers of before.
3. Again: refused, list unchanged.
4. Script `ha_airlock_restore_s` (`delay` only): created; labelled,
   deleted; created twice more: both refused, audit 407/411
   `restored_entry (labels); taken back; change …`, journal `undone` by
   `ha-airlock`; `script_list` without it.
5. Watch: `ha_airlock_watch_h` made and labelled in the UI → listed new,
   acknowledged, list empty; control: `ha_airlock_test` renamed and back →
   nothing listed; deleted in the UI, re-created without label → Core gave
   back registry id `cf60d013…` with `airlock`, listed **new** again
   (audit 417).
6. The UI helper's entity id renamed to `input_boolean.ha_airlock_slug_b`;
   `input_boolean_create` `ha_airlock_slug_b` → Core named the entity
   `…_slug_b_2`; refused `restored_entry (entity_id)`, taken back (audit
   422, change `15bab8…`). The predicted false refusal: a fresh helper whose
   entity id was taken by a renamed one is refused (fail closed).

All six pass. **Beside the plan:** `input_boolean.ha_airlock_test` was
deleted at 17:35:53Z during step 5 from the UI (no ha-airlock record
between audit 416 and 417; who pressed is not in any source read:
unverified). Recreated by the coordinator with the admin token and the
owner's yes: Core gave back registry id `b40daea1…`, `created_at`
2026-11-12, label `airlock`. Lesson: the UI steps of a measurement are the
coordinator's admin-token calls with the owner's yes, not clicks for the
owner. UX: the registry openings sit under Activity → „In Home Assistant
geschrieben“, a tab named for writes (UX block).

## i. Open decisions

See the owner's wizard; the answers are recorded below.

**Owner's decisions (wizard, 2026-12-03), all four as recommended:**

1. **Restored set**: every attached field except options counts (labels,
   area, `device_class`, entity id, name, icon, aliases, categories,
   `hidden_by`, `disabled_by`): what lands must be what was approved; one
   comparison over `attachedKeys` plus `device_class`.
2. **`device_class` counts** (correction to the fact note's decision 1).
3. **An unconfirmed keyed creation is read back by its key** and taken
   back like a confirmed one; the helper recorded as "not made" although
   it exists (`helpers.go:884-886`, `gate.go:917-921`) is fixed in the
   same PR.
4. **Helper expected id** `<domain>.<unique_id>`, fail closed; the false
   refusal rate is measured (§h step 6).

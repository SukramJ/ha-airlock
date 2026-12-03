# Fact note: a creation under a deleted entity's key restores its registry entry

Fable `hunt`, 2026-12-03. Read at Core `cb180946f06` (2026.12.0b3) and
ha-airlock `edede40`; nothing was run. Measured is only the script case
(`notes/handover.md`, 2026-12-03 section); everything else below is read
from source. The coordinator re-read the citations marked ✓.

## Verdicts

1. **The gate decides the creation without the entry Core restores —
   holds.** `script_create` is `SourceCreated`
   (`internal/catalog/scripts.go:302`); the gate decides
   `Target{TargetNone, Creates: "script"}` and reads no registry
   (`internal/gate/gate.go:510-521` ✓). Such a target is matched only by
   `all` or `domains` (`internal/rules/rules.go:314-315` ✓): no label,
   area or entity selector — a `deny` or `except` included — can match.
   `scriptKeyFree` reads live entries only (`scripts.go:270-289`); Core
   lists no deleted ones (`components/config/entity_registry.py:63`).
2. **Partly holds.** Scripts: no looser effect (creating needs a domain
   or `all` rule, R2 always asks, no tool controls a script:
   `control.go:102-107`, `content/script.go:59-63`); but what lands
   bypasses a `configure:script` `deny`/`except` on the restored label,
   area or entity id (against ADR 0007:211-218). The approval is silent:
   the sentence says `script.<key>` (`scripts.go:336-338`); a creation
   carries no `Attached` (`gate.go:826-835`).
3. **The watch does not report it** when the old entity was in the
   baseline: the baseline never prunes (`internal/watch/watch.go:427-433`
   ✓), same registry id and place give the same hash. `before()`'s
   new-object test (`watch/store.go:91-99`) is defeated by the restored
   registry id.
4. **Scenes and automations: does not hold** — `crypto/rand` key
   (`scenes.go:327-333`, `:461`; `automations.go:318`), a client `id`
   refused or stripped (`scenes.go:289`, `:301-308`). Undo: nothing new.
5. **Core** ✓: `helpers/entity_registry.py:1689` pops the deleted entry by
   (domain, platform, unique_id), no config-entry condition (`:1840` only
   stamps the orphan); restores aliases, area `:1693`, categories,
   `disabled_by`, the entity id if free `:1701`, the registry id `:1703`,
   `hidden_by`, icon, labels `:1707`, name `:1708`, options `:1710`.
   `components/config/script.py:42` is `cv.slug`; the key becomes the
   unique id at `components/script/entity.py:256`.

## Findings

- **MEDIUM, inferred, not measured — helpers.** `input_boolean_create`
  with a deleted helper's name gets the same id
  (`helpers/collection.py:96-106`, `:310`) and unique id
  (`components/input_boolean/entity.py:26`); deletion keeps the entry
  (`collection.py:482-485`). The creation is decided as `TargetNone`
  (`internal/catalog/helpers.go:760` ✓); `input_boolean_turn_on` then
  matches a `control allow` on the restored label — a fresh helper would
  be denied. Content naming it passes `judgeNamed` the same way
  (`internal/gate/content.go:334`). No check of deleted entries in
  `planCreate` (`helpers.go:869-890`).
- **MEDIUM — the watch is silent on a restored entity** (verdict 3).
- **LOW-MEDIUM, measured — scripts.** The owner approves `script.<key>`;
  the old entity id, name, icon, area, labels and options land.
- **LOW — the approval binds no registry state** (`gate.go:851`): a
  deleted entry appearing after parking changes what lands.

## Owner's decision (wizard, 2026-12-03), all four as recommended

1. **Read back, else take back.** After the write, read the created
   registry entry; if it carries labels, an area or an entity id other
   than the one asked for, delete the object again and refuse (audit and
   journal record it). The only option covering scripts, helpers and
   entries deleted in Home Assistant's UI; deciding before the write is
   not performable (Core exposes no deleted entries).
2. **The watch prunes absent entities** from the baseline, so a returning
   one counts as new (noticed for control/configure).
3. **Own PR `0.42.1-dev`**, test-first, before PR B (Forget, now
   `0.42.2-dev`).
4. **Measure the helper case first** (admin token, a fresh test helper —
   not `input_boolean.ha_airlock_test` — every step with the owner's
   yes): the negative control the fix must catch.

## Measured: the helper case (2026-12-03, admin token, Core directly)

With the owner's yes, through Core's WebSocket API, no ha-airlock path:

1. `input_boolean/create` name `ha_airlock_restore_test`; label
   `ha_airlock_measure` and area „ha-airlock Messung“ created;
   `config/entity_registry/update` set labels, area, name „R name“, icon
   `mdi:flask` (registry id `cab5044e…`).
2. `input_boolean/delete`; `config/entity_registry/get` → `not_found`.
3. `input_boolean/create` with the same name: id `ha_airlock_restore_test`,
   registry id `cab5044e…`, labels `[ha_airlock_measure]`, area
   `ha_airlock_messung`, name „R name“, icon `mdi:flask` — **the deleted
   entry came back whole.**
4. *Control*: `input_boolean/create` name `ha_airlock_restore_control`:
   fresh registry id, labels `[]`, area, name, icon `null`.
5. Clean-up: the entry reset (labels, area, name, icon), both helpers,
   the label and the area deleted; `input_boolean/list` is the three
   helpers of before.

So the helper finding is **measured, holds** for Core; that
`input_boolean_create` passes ha-airlock's gate as `TargetNone` remains
read from source (`internal/catalog/helpers.go:760`), not measured
through the tool.

# ADR 0042: An entry changed unheard is cut

- **Status:** accepted, 2026-12-20 (the cut; the start state follows;
  [`notes/adr0036-open-plan.md`](../../notes/adr0036-open-plan.md))
- **Decided by:** the owner (the cut applies to every profile; the
  record's file goes to version 2); the rest by default, as recommended
- **Closes:** ADR 0036 *Open*, its first point (step 6's case)
- **Amends:** ADR 0036, the limit "a removal and a creation under the
  same registry entry while ha-airlock is stopped … are not seen"

The reference facts were read by Fable at core `357c709e39a`; every
file ADR 0036 cites there is unchanged from `4bd327bcfb7`. Paths without
a prefix are relative to `homeassistant/`.

## Context

ADR 0036 cuts a removed predecessor's rows from history and statistics
by ha-airlock's own record of entity ids. Its *Measured* step 6 showed
the case it did not see: a helper deleted and created again while the
App was stopped. Core gives the deleted entry back with its id and its
old `created_at` (`helpers/entity_registry.py:1689-1703`), so a read of
the registry finds the same entry as before, and both profiles read the
predecessor's rows.

One trace is left. The entry given back is built anew, with no
`modified_at` passed (`helpers/entity_registry.py:1778-1810`), so the
field takes its default, the time of building (`:290`). Every command
the watcher reads carries it: `as_partial_dict` (`:417`) for
`config/entity_registry/list`, and `extended_dict` spreads it (`:428-440`)
for `config/entity_registry/get_entries`
(`components/config/entity_registry.py:151-175`). A registry load keeps
the stored value (`helpers/entity_registry.py:482`, `:2536`); it is
rewritten at load only for an entry whose derived `disabled_by` is
repaired (`:2625-2647`). An update sets it only where a value differs
(`:2130-2132`, `:2176-2179`), and the values compared include what an
integration describes at every setup (`:2100-2128`).

Nothing tells a restored entry from an edited one: both have the old id
and `created_at` and a new `modified_at`, and the deleted entries are in
no WebSocket answer.

## Decision

1. **The record keeps Core's `modified_at` for each entry**, as the text
   of the number Core sent, and compares it for equality only, never
   as a time: no clock and no rounding enters. `"0"` is a value (an entry
   migrated from a store before 1.15 has it at the epoch,
   `helpers/entity_registry.py:970-975`).
2. **The first read after every subscription is the comparison.** A
   start is a subscription, and so is every reconnection after a lost
   connection. Until a read after the subscription has been recorded,
   what changed fired no event this server heard. That read cuts every
   id under the same entry whose `modified_at` differs from the one the
   record held, at the read's time on ha-airlock's clock (as ADR 0036,
   decision 1). A read while every event was heard stores the new value
   and cuts nothing for it: the event said what changed. Nothing about
   the gap is persisted.
3. **For every profile** (the owner's choice). A local client no longer
   reads a predecessor that was restored unheard.
4. **Its own field.** The cut is kept as `unheard` beside `removed`, so
   a seen removal and a possible one stay apart. A rename carries both,
   and the stored `modified_at`, to the new id.
5. **`entity-lineage.json` goes to version 2** (the owner's choice). A
   record of version 1 is read and taken over: it holds no
   `modified_at`, so its first comparison cuts nothing. A binary that
   knows version 1 only sets a version 2 record aside and cuts every id
   from then on (`lost`), rather than silently drop the new fields and
   leave the gap unseen.
6. **The owner is told how many, never which:** one `entity_lineage`
   record per read that cut, its count in the result. No new field in the
   audit format. A record that failed is made by the next read.
7. **Not used:** the recorder's null row of a removal. It misses the
   removal of an entity without a state, and the watcher would become a
   reader of the recorder.

## Consequences

- The price is false cuts: an entry edited, repaired at load or
  described anew by its integration while ha-airlock was not listening
  is cut like a restore, permanently, and loses its `sum`. A plain Core
  restart changed none of 2624 entries (*Measured*); a Core update was
  not measured.
- An edit heard whose read did not run before the connection was lost,
  and a change between the subscription and its read, are cut too: the
  safe side.
- Not covered: a restore during the stop for the update to the first
  version with this ADR (decision 5); Home Assistant restored from a
  backup whose registry and recorder are of different times (not
  analysed).
- `docs/rules.md` states the cut, its price and its limit; `CONCEPT.md`'s
  R0 row names it.
- **Guards** (each with its bite proof in the pull request):
  `TestAnEntryChangedWhileNotListeningIsCut`,
  `TestAnEntryChangedWhileListeningIsNotCut`,
  `TestAModifiedAtOfZeroIsAValue`,
  `TestARecordOfVersion1IsTakenOverWithoutACut`,
  `TestARenamedIDIsCutAtTheNextGapPass` (`internal/lineage`);
  `TestServedRestoreUnderTheSameEntryWhileStoppedIsCut`,
  `TestServedRestoreWhileTheEventConnectionWasDownIsCut`,
  `TestServedEntryEditedWhileListeningKeepsItsHistory`,
  `TestServedReconnectWithUnchangedEntriesCutsNothing`,
  `TestServedUnheardChangesAreCountedNeverNamed` (`cmd/ha-airlock`).

## Better than others, better than before, the right cut

- **Others.** ha-mcp and Core's own history command do not look at the
  registry at all (ADR 0036).
- **Before.** The one case ADR 0036 had no input for gets one; a local
  client is no longer the exception.
- **The cut.** The watcher already reads the entry and already knows
  when a subscription begins; the gate reads one more time from the
  same record. No clock is compared with Core's.
- **Is it the best architecture?** Yes for detection: Core's own value
  against Core's own earlier value. Its weakness is Core's: nothing tells
  a restore from an edit, so the price is false cuts on the safe side.

## Measured

**Before building** (test instance, Home Assistant 2026.12.2, 2026-12-20,
`config/entity_registry/list` with the admin token, `modified_at`
compared as the JSON text):

| Step (UTC) | Entries | the same | changed |
|---|---|---|---|
| two reads without a restart, 14:23:49 and 14:23:54 (control of the reading) | 2624 | 2624 | 0 |
| Core restarted 14:23:59, read 14:24:55 | 2624 | 2624 | 0 |
| `input_boolean.m42_x` deleted 14:25:07 and created again 14:25:10, read 14:25:13 | 2624 | 2623 | 1: `m42_x`, the same registry id and `created_at`, `modified_at` 1797776626.443077 → 1797776710.782521 |

The restart took place: `m42_x`'s state had `last_changed` 14:24:13.84,
after its creation at 14:23:46. Had `modified_at` not survived a restart,
every entry would have differed in the second row.

**After the release:** not yet measured (ADR 0039). The plan's steps:
ADR 0036 *Measured* 6 again on the release before (both profiles read
the predecessor), then on this one (one `entity_lineage` record of 1,
no state before the start); a stop and start with nothing changed and a
Core restart with the App running (no record); a name edited while
stopped (cut, count 1).

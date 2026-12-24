# ADR 0042: An entry changed unheard is cut

- **Status:** accepted, 2026-12-20 (the cut, then the start state;
  [`notes/adr0036-open-plan.md`](../../notes/adr0036-open-plan.md))
- **Decided by:** the owner (the cut applies to every profile; the
  record's file goes to version 2); the rest by default, as recommended
- **Closes:** ADR 0036 *Open*, both points (step 6's case; the start
  state of a cut id)
- **Amends:** ADR 0036, the limits "a removal and a creation under the
  same registry entry while ha-airlock is stopped … are not seen" and "a
  cut id's history has no state at the start of the period"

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
(`:2128-2130`, `:2176-2179`), and the values compared include what an
integration describes at every setup (`:2100-2126`). Every creation and
every update fires `entity_registry_updated` naming the entity
(`:1815-1820`, `:2247-2262`).

Nothing tells a restored entry from an edited one: both have the old id
and `created_at` and a new `modified_at`, and the deleted entries are in
no WebSocket answer.

## Decision

1. **The record keeps Core's `modified_at` for each entry**, as the text
   of the number Core sent, and compares it for equality only, never
   as a time: no clock and no rounding enters. `"0"` is a value (an entry
   migrated from a store before 1.15 has it at the epoch,
   `helpers/entity_registry.py:970-975`).
2. **A change no event named is cut.** The watcher keeps, in memory,
   the ids the registry events named under the subscription that holds;
   the set is emptied at every subscription (a start, and every
   reconnection after a lost connection), since what changed before it
   fired no event this server heard. Every read cuts each id under the
   same entry whose `modified_at` differs from the one the record held
   and that no event named since the read before, at the read's time on
   ha-airlock's clock (as ADR 0036, decision 1). A change an event named
   stores the new value and is not cut: the event said what changed. An
   event heard while a read runs is kept for the next read. The set does
   not rest on the connection seeming alive: a socket that died
   unnoticed hears nothing for up to two pings
   (`internal/hacore/listen.go:80-88`), and a read in that time cuts
   what it finds changed. Nothing about the gap is persisted.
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
   audit format. A record whose append failed is made by the next read;
   the count is kept in memory only, so a process killed before that
   loses the record, never the cut.
7. **Not used:** the recorder's null row of a removal. It misses the
   removal of an entity without a state, and the watcher would become a
   reader of the recorder.
8. **`history_read` looks back for the state at the start.** Core's
   state at the start is the last row before it, given the start as its
   time (`components/recorder/history/__init__.py:116`, `:733-828`,
   `:882-900`, `models/state.py:157-158`), so the gate drops it for a cut id: whose
   it was cannot be told. For each id whose answer holds no state at the
   start, the tool sends the same command for the day before the start,
   without the state at the start; for the ids still without, once more
   for the 7 days before it (the tool's longest period). Such a read
   returns the rows before the start with their own times (`:207-210`,
   `:215-216`), the gate cuts it as it cut the first, and the latest
   row left comes first in the id's states, with its own time. The
   caller's filters are kept, so with the default
   `significant_changes_only` it is the last change of the state, where
   Core's state at the start is the last row of any kind; the tool's
   description says so. Reading is the tool's, cutting stays the gate's:
   the tool only ever holds what the cut left. An id with no state
   before the start costs one or two empty reads.

## Consequences

- The price is false cuts: an entry edited, repaired at load or
  described anew by its integration while ha-airlock was not listening
  is cut like a restore, permanently, and loses its `sum`. A plain Core
  restart changed none of 2624 entries (*Measured*). A Core update across
  a month rewrote 27 entries at its start; before a refused connection
  was tried again at the shortest wait, 10 to 26 of them were cut, after
  it none (*Measured*, a Core update).
- An edit whose event arrived after the read that saw it, and a change
  between the subscription and its read, are cut too: the safe side.
- Not held: until the read that cuts, the gate answers from the record
  as it was. At a start that is the first pass, seconds after the
  subscription; while the connection to Core's events is down it is
  until the first pass after it is back. A removal there was open the
  same way under ADR 0036.
- Not covered: an id an event named, whose connection then died
  unnoticed and which was restored before the loss was noticed (up to
  two pings): the read in that window takes the event for the change
  and does not cut. The set holds ids, not the change each event named.
  A restore during the stop for the update to the first version with
  this ADR (decision 5); Home Assistant restored from a
  backup whose registry and recorder are of different times (not
  analysed).
- A first state found by the look-back lies before `start_time`; one
  older than 7 days before the start is not looked for, and the id then
  starts with its first state of the period. Without the state at the
  start, Core answers nothing where no named entity's state changed
  after the look-back's start (`components/history/websocket_api.py:152-165`,
  `helpers.py:10-23`), so a row of attributes alone is not found there.
  The three reads of one call share its time limit; a look-back that
  fails fails the call, and nothing is returned. A look-back of a day of a
  chatty entity is one more answer of that size, within the bounds the
  first read has (ADR 0022).
- `docs/rules.md` states the cut, its price and its limit; `CONCEPT.md`'s
  R0 row names it.
- **Guards** (each with its bite proof in the pull request):
  `TestAnEntryChangedWhileNotListeningIsCut`,
  `TestAnEntryChangedWhileListeningIsNotCut`,
  `TestAModifiedAtOfZeroIsAValue`,
  `TestARecordOfVersion1IsTakenOverWithoutACut`,
  `TestARenamedIDIsCutAtTheNextGapPass`,
  `TestOnlyAnIDAnEventNamedIsHeard`,
  `TestARenameFoundByAReadComparesTheOldIDsModifiedAt` (`internal/lineage`);
  `TestServedRestoreUnderTheSameEntryWhileStoppedIsCut`,
  `TestServedRestoreWhileTheEventConnectionWasDownIsCut`,
  `TestServedChangeNoEventNamedIsCutThoughTheServerListens`,
  `TestServedEntryEditedWhileListeningKeepsItsHistory`,
  `TestServedReconnectWithUnchangedEntriesCutsNothing`,
  `TestServedUnheardChangesAreCountedNeverNamed`,
  `TestServedCutIDsStartStateComesBackWithItsRealTime`,
  `TestServedLookBackHandsOutNoPredecessorsState` (`cmd/ha-airlock`);
  `TestALookBackNamesOnlyIDsWithoutAStartState`,
  `TestALookBackEndsSevenDaysBeforeTheStart`,
  `TestAStartWithAFractionFindsTheStateAtTheStart` (`internal/catalog`).
  Reviewed, without a guard of its own: the set emptied at every
  subscription, and an event heard during a read kept for the next
  (each depends on an event arriving within a read's time).

## Better than others, better than before, the right cut

- **Others.** ha-mcp and Core's own history command do not look at the
  registry at all (ADR 0036).
- **Before.** The one case ADR 0036 had no input for gets one; a local
  client is no longer the exception. A cut id's history starts with the
  state it had, at its real time, instead of its first change.
- **The cut.** The watcher already reads the entry and already hears
  the events; the gate reads one more time from the same record. No
  clock is compared with Core's.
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

**After the release** (test instance, Home Assistant 2026.12.2,
2026-12-20, times UTC; driver `.measure/m42b`, untracked). Rules: read
and diagnose over everything, and for the measurement only `read` of
the domain `input_boolean` for the profile `remote`. Clients `local` and
`remote` were approved anew after each start of the App. "Read" means
`history_read` of `input_boolean.m42_x` by both clients, and "Core"
means Core's answer to the admin token, with the state at the start.
The helper and the rule were removed afterwards.

1. **Negative control, 0.108.0.** `m42_x` was switched at 16:55:40 and
   16:55:42. The App was stopped at 16:55:44.7, the helper deleted at
   16:55:44.90 and created again at 16:55:46.92, and switched at
   16:55:48.9; the App was started at 16:55:49. Read from 16:50: both
   profiles alike, the predecessor's `on` and `off`, the removal's
   null at 16:55:44.92, and the successor's two states.
2. **Negative control of the start state, 0.108.0.** `m42_x` was
   deleted and created again with the App running (16:56:44 and
   16:56:46, so it is cut) and switched at 16:57:01.7. Read from
   16:57:16: both profiles, no state. Core returned the state at the
   start, `off`.
3. **Update to 0.109.0** (between 16:57:32 and 16:58:00). The audit holds no new
   `entity_lineage` record, only the earlier "no record was kept" of
   the reinstall. Read from 16:50, before and after: identical.
4. **Restore while stopped, 0.109.0.** `m42_x` was switched at 16:58:20.
   The App was stopped at 16:58:22.5, the helper deleted at 16:58:22.85
   and created again at 16:58:25.04, and switched at 16:58:27.13; the
   App was started at 16:58:27.5 and the helper switched at 16:58:52.59.
   The audit holds one record at 16:58:27.838: "1 entity ids are cut
   from now". Read from 16:50: both profiles, the `on` at 16:58:52.59
   only. Core also returned the predecessor's `on` at 16:58:20.30 and
   its removal's null at 16:58:23.04.
   **Had the cut not worked, this read would show what step 1 shows.**
   The successor's two states before the pass were cut too, the safe
   side of ADR 0036.
5. **Controls against a false cut.** The App was stopped and started
   with nothing changed, then Core was restarted (16:59:29) with the
   App running. The App's log shows passes after the reconnection, at
   16:59:45 and 16:59:54. No new record; the read was unchanged. A
   wrong comparison would have shown a count near 2663, the number of
   entities the pass compared.
6. **The price.** The App was stopped, `m42_x`'s name edited at
   17:00:50.95, and the App started. One record at 17:00:52.21, a
   count of 1: an edit while stopped is cut like a restore.
7. **The state at the start, 0.109.0.** `m42_x`, cut in step 6, was
   switched at 17:01:19.51. Read from 17:01:39: both profiles, first
   state `off` with its own time, 17:01:19.508871. On 0.108.0 the same
   read held no state (step 2). *Control:* read from 17:00:55, between
   the cut and the switch. Its look-back holds only states from before
   the cut. Both profiles: the switch only. Core returned the state at
   the start, `on`, the state from before the cut.

Not measured: statistics. Step 3 of the plan's template sensor was left
out, because a template sensor created again gets a new registry entry
(ADR 0036 *Measured* 1), not the same one. A Core update was measured
later (below). Seen, not analysed: the first pass after Core's restart
compared 2632 entities, the next 2663.

**A Core update** (test instance, 2026-12-21, the App running
throughout, rule set `read-everything`). Each step updated Core through
the Supervisor (`POST /core/update` with a `version`), then compared
`config/entity_registry/list` before and after with the admin token and
read the `entity_lineage` records on the page. A poller dialled Core's
WebSocket every 250 ms and noted when it authenticated and what
`get_config` named as Core's state. Of 2623 entries:

| Release | Step | Entries with a new `modified_at` | Ids cut |
| --- | --- | --- | --- |
| 0.112.0 | Core restart (the control) | 0 | 0 |
| 0.112.0 | 2026.12.3 → 2026.12.2 | 0 | 0 |
| 0.112.0 | 2026.12.2 → 2026.12.3 | 0 | 0 |
| 0.112.0 | 2026.12.3 → 2026.11.3 | 27 | 26 |
| 0.112.0 | 2026.11.3 → 2026.12.3 | 27 | 10 |
| 0.112.0 | 2026.12.3 → 2026.11.3 | 27 | 26 |
| 0.112.0 | 2026.11.3 → 2026.12.3 | 27 | 13 |
| build `0.0.0-m.5fc0b11c9da4` | 2026.12.3 → 2026.11.3 | 27 | 0 |
| build `0.0.0-m.5fc0b11c9da4` | 2026.11.3 → 2026.12.3 | 27 | 0 |

The 27 are 17 `mqtt` climate entities and 10 `demo` entities (climate,
cover, water heater, weather). `config/entity_registry/get_entries`
before and after the update to 2026.12.3 shows what changed:
`capabilities` for 24 (a `temperature_unit`; a weather entity's units
where it had none), `original_device_class` for one cover, both for two.
Inferred, not read from Core's source: these are entries described anew
by their integration at load, the price this ADR names, not restores.

Which were cut is a matter of time, read from the App's log, the
poller and the entries' `modified_at`. The App's wait before a new
connection doubled from one second (`internal/watch/watch.go`,
`DefaultPace`): its logged tries followed waits of 1, 2, 4 and 8
seconds, and the next one a wait of 16. Core took connections, in the state
`NOT_RUNNING`, 9.0 and 8.9 seconds before its first rewrite (16:16:31.18
and 16:16:40.17; 16:19:48.94 and 16:19:57.82). The App's last refused
try came 0.8 and 1.6 seconds before Core took connections, so its next,
reckoned from the 16-second wait, came 15.2 and 14.4 seconds after. Every rewrite before that next try was cut;
those after it were heard. In the second step, the 10 demo rewrites at
16:12:44.4 were cut, and the 17 mqtt rewrites from 16:12:50.9 on, after
the subscription, were not.

The build tries a refused connection again at the shortest wait. In
both steps it was subscribed within 1.6 seconds of Core's first
connection (16:25:42.71, first pass ended 16:25:44.22; 16:28:43.72 and
16:28:45.05), 9 seconds before the first rewrite, and no id was cut.
*Control:* the same build, stopped, a demo entry's name edited, started:
one record, a count of 1, so the build still cuts a change it did not
hear. Restoring the App's data from before the build's steps (`tools/
measure back`) then cut 28: the 27 rewritten twice since, and the edited
entry, the restore this ADR is for.

Not measured: an update that takes longer than these (about 16 seconds
refused), a Core whose integrations rewrite entries before its WebSocket
answers, and an update with the App stopped, which is cut like a restore
whatever the wait. That is kept as a limit: ha-airlock did not hear the
change and cannot tell it from a restore; the price is older history a client
no longer reads, and Home Assistant loses nothing.

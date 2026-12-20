# Plan: closing ADR 0036 *Open* (an unseen restore, a cut id's start state)

Fable's plan, 2026-12-20, at ha-airlock `d66d653`. Not yet spot-checked by
the coordinator. Core was read at `../core` @`357c709e39a`; ADR 0036 was
read at `4bd327bcfb7`. `git diff 4bd327bcfb7 357c709e39a` is empty for
every Core file cited here except `homeassistant/core.py` (hunks at `:17`
and `:2913`), so ADR 0036's Core lines did not move; the `core.py` lines
below are those of `357c709e39a`. Core paths are relative to
`homeassistant/`.

## The two points

1. **An unseen restore** (ADR 0036 *Measured* 6). An entity removed and
   created again under the same registry entry while ha-airlock is
   stopped, or while its event connection is down, reads the same as one
   never removed. Both profiles then read the predecessor's rows.
2. **The start state of a cut id.** A cut id's history holds no state at
   the start of the period (owner's choice on 2026-12-19, with a bounded
   look-back named as the later change).

## Facts

### Point 1, Core

- `modified_at` defaults to the time the entry object is built:
  `helpers/entity_registry.py:290`. A creation builds the entry without
  one, also where it takes a deleted entry back (`:1689-1703` pops the
  deleted entry and keeps its `created_at`, id, labels, area, name,
  options; `:1778-1810` builds the entry, no `modified_at` passed). So
  **every restore gives a new `modified_at`**; no other path gives a
  deleted entry back (the only reader of `deleted_entities.pop` for a
  creation is `:1689`).
- An update sets it only when a value differs: `:2130-2132` collects the
  differences, `:2176-2179` returns the old entry unchanged when there are
  none, otherwise sets `modified_at`. The values compared (`:2100-2128`)
  include what an integration sets at every entity setup: `capabilities`,
  `original_name`, `original_icon`, `original_device_class`,
  `supported_features`, `translation_key`, `unit_of_measurement`,
  `device_id`, `config_entry_id`. An integration's setup reaches this
  through `async_get_or_create` on an existing entry (`:1650-1667`).
- A registry load keeps it: stored at `:482`, read back at `:2536`. One
  load path rewrites it: an entry whose derived `disabled_by` is stale is
  repaired with `modified_at=utcnow()` (`:2625-2647`). A plain Core restart
  therefore changes `modified_at` only for repaired entries and for
  entries whose integration reports another value than before.
- **No field tells a restored entry from an edited one.** The restored
  entry has the old `created_at` and id (`:1696`, `:1702`); the deleted
  entries are in no WebSocket answer (`grep deleted_entities
  components/`: `mikrotik`, `mqtt`, `unifiprotect` only, none in
  `components/config/`).
- Both commands the watcher reads carry `modified_at` as seconds since the
  epoch: `as_partial_dict` (`:417`) is what `config/entity_registry/list`
  sends (`components/config/entity_registry.py:43-71`), and
  `extended_dict` spreads it (`helpers/entity_registry.py:428-440`) for
  `config/entity_registry/get_entries` (`components/config/entity_registry.py:151-175`).
- An entry migrated from storage before 1.15 has `modified_at` at the
  epoch, so `0` is a real value (`:970-975`).
- *Inferred, not read:* that the number Core sends for an unchanged entry
  is bit-identical before and after a Core restart (the store writes the
  datetime, `:482`; the encoder that turns it into text was not read to
  its precision). Measured in M0 below before anything is built on it.
- *Unverified:* how many entries a Core restart, or a Core update, gives a
  new `modified_at` on a real installation. Not derivable from source: it
  depends on each integration. Measured in M0.
- *Unverified:* that Core closes a WebSocket whose events it cannot
  deliver instead of dropping them silently. The listening case rests on
  it today already (ADR 0036, decision 1); not changed by this plan.

### Point 1, the recorder as a second signal

- A removed state is written as a row: `core.py:2384-2408` fires
  `state_changed` with `new_state: None`, and
  `components/recorder/db_schema.py:476-486` stores it at the event's
  time. ADR 0036 *Measured* 1 saw it as the removal's null.
- The row exists only where the entity had a state when it was removed:
  `core.py:2393-2396` returns without an event when there was none. An
  entity whose config entry is disabled, or which is disabled itself, has
  no state at the removal (ADR 0036 *Measured* 5): its rows from before
  stay, and no null row marks the removal.
- The recorder's own registry listener acts on renames only
  (`components/recorder/entity_registry.py:20-45`).

### Point 2, Core

- `history/history_during_period` takes `start_time`, `end_time`,
  `entity_ids`, `include_start_time_state`, `significant_changes_only`,
  `minimal_response`, `no_attributes`
  (`components/history/websocket_api.py:97-108`). No limit, no order. The
  only other command of the file is `history/stream` (`:422-424`).
- The start state is the last row before the start
  (`components/recorder/history/__init__.py:882-900`), selected with its
  times as the literal `0` (`:109-118`) and then given the start of the
  period (`components/recorder/models/state.py:157-158`). Its real time is
  in no answer. Rows of the period lie strictly after the start
  (`history/__init__.py:207`).
- A request with `include_start_time_state: false` returns only real rows
  with their real times (`:215-216`).
- *Not read:* the REST history endpoint and whether any other documented
  API returns the last state before a time with its real time.

### ha-airlock (@`d66d653`)

- The record per id: `first_observed`, `registered`, `entry_id`,
  `removed` (`internal/lineage/lineage.go:50-67`); file version 1, another
  version is unreadable (`:40-42`, `:311-313`), and an unreadable record
  sets `lost` (`:126-131`).
- `Observe` names the gap itself: a removal and a creation under the same
  entry between two reads, with no event heard, is not seen (`:212-214`).
- The record knows nothing of when ha-airlock was listening: no pass
  time, no stop, no gap. The watcher keeps `lostAt` in memory only
  (`internal/watch/watch.go:296-300`).
- Every subscription starts with a full pass (`watch.go:337-342`), and a
  lost connection ends `listen` and starts a new one (`:285-308`). A pass
  reads `get_entries` for every id (`internal/resolve/snapshot.go:56`),
  whose answer already carries `modified_at`; `resolve` does not decode it.
- The gate's cut of an id is the latest of `removed`, `lost` and, for
  every profile but local, `first_observed` (`internal/gate/gate.go:777-795`).
- `cutHistory` drops every state at or before the later of the cut and
  the start sent (`internal/catalog/cut.go:27-62`); the tool sends one
  request with `include_start_time_state: true`
  (`internal/catalog/history.go:126-139`, `:210`). The confined connection
  applies the cutter to every call of a recorded tool
  (`internal/gate/confine.go:153-155`, `:182-184`, `:197-212`) and admits
  several calls in one turn (`:310-326`).
- 0.108.0 is released with file version 1.

## Options

### Point 1

- **A. Leave open, the limit stated.** Nothing to build. The case stays
  the one place where ADR 0036 says of itself "not complete".
- **B. Cut on a changed `modified_at` after a gap.** The record keeps the
  `modified_at` Core last sent for the entry. At the first pass after each
  subscription, an id registered under the same entry with another
  `modified_at` is cut at that pass. Covers every restore (first fact
  above). Costs a cut for every entry edited, repaired or re-described by
  its integration during a gap, and Core restarts are gaps.
- **C. Narrow B by the recorder's null row** (cut only where the gap holds
  a removal row). Rejected: it misses a removal of an entity without a
  state, whose earlier rows are exactly what must not leave, and it makes
  the watcher a reader of the recorder. As an additional signal beside B
  it adds nothing: B already covers every restore.
- **D. Compare `modified_at` with persisted listening intervals** (the
  ADR's wording). Rejected in favour of B's form: it compares Core's clock
  with ha-airlock's, needs the intervals written at every stop (a killed
  process writes none) and decides the same cases.

B against the standard. *Others:* ha-mcp and Core's history command do
not look at the registry at all (ADR 0036). *Before:* the one case with no
input gets one. *The cut:* the watcher already reads the entry and already
knows when a subscription begins; the gate reads one more time from the
same record. *Best architecture?* Yes for detection: equality of Core's
own value against Core's own earlier value, no clock, no convention. Its
weakness is not the design but Core: nothing tells a restore from an edit,
so the price is false cuts. How many is measured first (M0).

### Point 2

- **A. Leave open.** A cut id's history starts with its first change in
  the period.
- **B. The tool reads back.** For every id whose answer holds no state at
  the start, `history_read` sends the same command again for the time
  before the start, `include_start_time_state: false`, and takes the last
  state returned. The cutter is unchanged and runs on that answer too, so
  the tool never holds a state from before the cut.
- **C. The gate widens the request and the cutter folds it.** Rejected:
  the gate would compose what the tool declared to send, and every read
  would fetch the wider period for the rare cut id.
- **D. The cutter recovers it.** Not possible: a cutter is pure and sees
  one answer, and the start state's real time is in none.

B against the standard. *Others:* none recovers or cuts anything.
*Before:* the first state of a cut id is back, with the time it really
had. *The cut:* reading is the tool's, cutting is the gate's; the tool
cannot err to the unsafe side because it only ever holds cut answers.
*Best architecture?* Yes, within what Core's command offers; the bound is
a limit that stays stated.

## Decisions

| # | Decision | Options | Choice |
|---|---|---|---|
| D1 | Close point 1 | A leave open; B cut on `modified_at`; C with the null row | B: by default (recommendation); M0 measured, B kept |
| D2 | What a gap is | the first pass of every subscription, in memory; or persisted intervals compared by clock (option D) | the first pass: by default (recommendation) |
| D3 | Which profiles the new cut applies to | every profile; or every profile but local, the limit for local kept | every profile: **owner chose (the recommendation)**, 2026-12-20, after M0 (a Core restart changed none of 2624 entries). A false cut also nulls `sum` |
| D4 | The record's format (released as version 1) | version 2, version 1 read and taken over; or two optional fields in version 1 | version 2: **owner chose (the recommendation)**, 2026-12-20 (hard to reverse). A downgraded binary then sets the record aside and cuts everything (`lost`), instead of silently dropping the new fields and leaving the gap unseen |
| D5 | Where the new cut is kept | its own field `unheard`; or merged into `removed` | its own field: by default. A seen removal and a possible one stay apart, so D3 can be changed later |
| D6 | A version 1 record at the first start | taken over without a cut; or every id cut once | taken over: by default. The stop for the update is then the last unseen gap; stated in the ADR |
| D7 | The time of the cut | ha-airlock's clock after the read (as decision 1 of ADR 0036); or Core's `modified_at` | after the read: by default |
| D8 | The owner is told | one audit record per pass that cut, event `entity_lineage`, a count and never an id; or nothing | the record: by default. No new field in the audit format |
| D9 | The recorder's null row | not used (option C) | by default |
| D10 | Close point 2 | A leave open; B the tool reads back | B: by default (recommendation) |
| D11 | How far back | 24 hours, then 7 days for the ids still without (the tool's own longest period, `history.go:26`); or one fixed window | two steps: by default |
| D12 | The look-back's filters | the caller's own; or `significant_changes_only: false` to mirror Core's last row of any kind | the caller's own: by default. The difference to Core's start state is stated in the tool's description |
| D13 | Where it is recorded | a new ADR 0042 that closes ADR 0036 *Open*, the bullets there marked closed with their text kept (as ADR 0023's were); or ADR 0036 amended | ADR 0042: by default. The number is to be checked free |

## Design

### Point 1

- `internal/resolve`: the entry decodes `modified_at`; `Snapshot` gets a
  reader beside `EntryID` that returns the value and whether Core sent
  one. Absent and `0` are different.
- `internal/lineage`: `Entry` gains `entry_modified` (a number, kept as
  Core sent it, present or not) and `unheard` (a time). `Observe` takes,
  per id, the entry id and the `modified_at`, and whether the read is the
  first after a gap. For an id registered under the same entry as before:
  - stored value present, read value different, first after a gap:
    `unheard` becomes the later of itself and the pass time;
  - otherwise nothing is cut.
  In every case the value read is stored. A stored value that is absent is
  taken over without a cut (a new id, a version 1 record). `Renamed`
  carries the old id's stored value to the new one, so a rename whose pass
  never ran is cut at the next gap pass (the safe side). `Cut` returns
  `unheard`. The value is compared for equality only, never with a clock.
- `internal/watch`: `listen` marks the watcher "not yet read since
  subscribed" before its first pass; `read` hands the mark to `Observe`
  and clears it once `Observe` was called. A pass that fails before
  `Observe` leaves it set. Nothing is persisted: a start is a
  subscription. After a pass that set `unheard` for n > 0 ids, one audit
  record (D8).
- `internal/gate`: `cutsOf` takes `unheard` into the latest time, for the
  profiles of D3.
- Known false cuts, all on the safe side: an entry edited, repaired at
  load or re-described by its integration during a gap; an edit heard
  whose pass did not run before the connection was lost; a change between
  the subscription and the read.
- Not covered: a restore during the stop for the update to this version
  (D6); Home Assistant restored from a backup whose registry and recorder
  database are of different times (not analysed).

### Point 2

- `internal/catalog/history.go` only. After the first answer: the ids
  with no state whose time equals the start sent. If there are any, one
  more `history/history_during_period` for them, from start − 24 h to
  start, `include_start_time_state: false`, the other parameters as
  first sent; for the ids still without, once more from start − 7 d to
  start − 24 h. The last state returned per id is put first in that id's
  states, with its real times.
- `cut.go`, `endpoint.go`, `confine.go`: unchanged. The cutter uses the
  start of the request it is given, so a look-back answer keeps only what
  lies after the cut.
- The result's shape is unchanged; the description says that a first
  state may lie before `start_time` and then carries its real time, and
  that nothing older than 7 days before the start is looked for.
- An uncut id with no earlier state costs one or two empty reads.

## Guards

| Guard | Asserts | Bite line |
|---|---|---|
| `TestAnEntryChangedWhileNotListeningIsCut` (`internal/lineage`) | same entry, other `modified_at`, first after a gap: `unheard` is the pass time | the comparison in `Observe` |
| `TestAnEntryChangedWhileListeningIsNotCut` (`internal/lineage`) | the same without the gap: value stored, no cut | the gap condition (made always true) |
| `TestAModifiedAtOfZeroIsAValue` (`internal/lineage`) | stored `0`, read non-zero, gap: cut | the presence flag (zero taken as absent) |
| `TestARecordOfVersion1IsTakenOverWithoutACut` (`internal/lineage`) | a version 1 file opens; the first gap pass cuts nothing; a later one with a change cuts | the take-over of an absent value |
| `TestARenamedIDIsCutAtTheNextGapPass` (`internal/lineage`) | `Renamed`, then a gap pass with the new value: the new id is cut | the carry in `Renamed` |
| `TestAnUnheardChangeCutsTheRead` (`internal/gate`) | `cutsOf` per profile, as D3 decides | `unheard` in `cutsOf` |
| `TestServedRestoreUnderTheSameEntryWhileStoppedIsCut` (`cmd/ha-airlock`) | states, stop, the stand-in gives the same entry a new `modified_at`, start, `history_read` and `statistics_read`: no predecessor row | the mark set in `listen` |
| `TestServedRestoreWhileTheEventConnectionWasDownIsCut` (`cmd/ha-airlock`) | the same with the listening connection dropped and back | the mark set on every subscription, not only the first |
| `TestServedEntryEditedWhileListeningKeepsItsHistory` (`cmd/ha-airlock`) | an update event and a new `modified_at` while running: every row still read | the clearing of the mark after `Observe` |
| `TestServedReconnectWithUnchangedEntriesCutsNothing` (`cmd/ha-airlock`) | connection dropped and back, nothing changed: every row still read, no audit record | the equality (made "always different") |
| `TestServedUnheardChangesAreCountedNeverNamed` (`cmd/ha-airlock`) | one `entity_lineage` record with the count, no entity id in it | the append in the watcher |
| `TestServedCutIDsStartStateComesBackWithItsRealTime` (`cmd/ha-airlock`) | a successor's state after the cut and before the start is the first state, with its own time | the look-back call in `runHistoryRead` |
| `TestServedLookBackHandsOutNoPredecessorsState` (`cmd/ha-airlock`) | only the predecessor has states before the start: none returned | `return c.cutCall(…)` in `confine.go` |
| `TestALookBackNamesOnlyIDsWithoutAStartState` (`internal/catalog`) | the second request's `entity_ids`; none sent when every id has one | the selection of ids |
| `TestALookBackEndsSevenDaysBeforeTheStart` (`internal/catalog`) | at most two further requests, the periods sent | the second step's bound |

`TestServedToolsSendHomeAssistantOnlyWhatTheyDeclare` and
`TestEveryRecordedCommandIsCut` stay green unchanged; the stand-in
(`provisiontest`) learns `modified_at` per entry.

## Measurement (test instance; `m*_` helpers and demo objects only)

**M0, before PR 1, read-only but for the restart** (decides D1 and D3;
the test instance may be restarted). With the admin token: read
`config/entity_registry/list`, keep `entity_id`, `id`, `modified_at`.
Restart Core, read again. Result: how many entries changed, and whether
the unchanged ones carry the identical number. Then delete and create
`input_boolean.m42_x` and read once more: its `modified_at` is new, id
and `created_at` old. On the owner's instance only the two reads, around
a restart or update the owner makes anyway.
*Control:* the unchanged entries are the control for the restore; had the
value not survived a restart, every entry would differ, and B would be
dropped for option A.

**M0, measured 2026-12-20** (test instance, Home Assistant 2026.12.2,
driver `.measure/m42`, untracked; `config/entity_registry/list` with the
admin token, `modified_at` compared as the raw JSON text):

| Step (UTC) | Entries | `modified_at` the same | changed |
|---|---|---|---|
| `input_boolean.m42_x` created 14:23:46; read 14:23:49 and 14:23:54, no restart (control of the reading) | 2624 | 2624 | 0 |
| Core restarted 14:23:59 (`homeassistant.restart`); read 14:24:55 | 2624 | 2624 | 0 |
| `m42_x` deleted 14:25:07, created again 14:25:10; read 14:25:13 | 2624 | 2623 | 1: `m42_x`, the same registry id, `created_at` 1797776626.442366 unchanged, `modified_at` 1797776626.443077 → 1797776710.782521 |

The restart took place: `m42_x`'s state has `last_changed`
14:24:13.84, after its creation at 14:23:46 (REST `/api/states`). So a
plain Core restart left every number bit-identical, and the restore is
the only entry that differs: option B is kept. Not measured: a Core
*update*, where integrations may describe their entities anew
(`:2100-2179`); that rate stays unknown (*Open risks*). The helper was
deleted afterwards.

**After the release (ADR 0039):**

1. *Negative control, 0.108.0:* ADR 0036 *Measured* 6 again with
   `input_boolean.m42_x`: both profiles read the predecessor's states.
2. Update. The audit holds no `entity_lineage` record of a cut; both
   profiles read as before (D6).
3. Step 1 again on the new version: App stopped, helper deleted and
   created, App started. Expected: one audit record with count 1; no
   state before the start; statistics of a template sensor `sensor.m42_e`
   treated the same way hold no `sum`. **Had the fix not worked, this
   step would show what step 1 shows.**
4. *False-positive control:* App stopped and started with nothing
   changed, then Core restarted with the App running. Expected: no audit
   record, `m42_x`'s history whole. A wrong comparison shows as a count
   in the hundreds here.
5. App stopped, `m42_x`'s name edited, App started. Expected: cut, count
   1. This is the stated price, measured so the ADR can say it.
6. Start state: `m42_x` cut, switched, 10 minutes later `history_read`
   from 5 minutes ago. Expected: the first state is the switch, at its
   real time. On 0.108.0 the same read holds no state. *Control:* a read
   whose look-back window holds only the predecessor's states returns
   none; Core with the admin token returns them.

## Docs

- ADR 0042 (D13), with *Measured* and the three questions; ADR 0036
  *Open* and its two limits marked closed; the ADR index.
- `docs/rules.md:434-438` (the "Not held" sentence) and `:427-428` (no
  state at the start); `docs/tools.md` regenerated; `CONCEPT.md`'s R0 row
  if it names the limit.
- `CHANGELOG.md` under `[Unreleased]`; `notes/decisions.md` one line per
  decision; `notes/handover.md`.
- Comments in `lineage.go:8-16`, `:212-214` and `cut.go:19-26` name the
  limit as open and are rewritten from this note's facts.

## PR cut

1. This plan and the decisions (after M0 and the owner's D3, D4).
2. Point 1: `resolve`, `lineage`, `watch`, `gate`, the stand-in, guards,
   docs. Security paths: the coordinating session writes it, Fable reads
   the diff.
3. Point 2: `catalog/history.go`, guards, the description, docs.
4. Release, then ADR 0042 *Measured*.

## Open risks

- The number equality across a Core restart is inferred until M0.
- The false-cut rate on the owner's installation after a Core update is
  unknown until measured there; a cut is permanent for the id.
- A look-back over 7 days of a frequently updating entity can be a large
  answer; whether `hacore` bounds an answer's size was not read.
- A silently dropped event (no disconnect) is not covered, as today.

## Fable's read of the PR 2 diff, and what changed

- **Medium, taken:** a read with no gap stored a changed `modified_at`
  without a cut on the assumption that every event was heard; a socket
  that died unnoticed hears nothing for up to two pings
  (`internal/hacore/listen.go:80-88`). D2 is replaced (by default): the
  watcher keeps the ids the registry events named under the
  subscription that holds, emptied at every subscription; every read
  cuts a change no event named. Guard
  `TestServedChangeNoEventNamedIsCutThoughTheServerListens`.
- **Medium, documented:** until the read that cuts, the gate answers
  from the record as it was (a start's first pass, the time the
  connection is down). Stated under *Not held* in ADR 0042 and
  `docs/rules.md`; the same window was open for a removal under
  ADR 0036.
- **Low, taken:** citations `:2128-2130`, `:2100-2126`; the count of an
  audit record kept in memory only, stated; tests for a rename a read
  finds, a `modified_at` read as absent, and the statistics loop that
  passed on no statistics.
- **Bite proofs** (each mutation red, the file restored): the
  comparison; the heard check; heard per id; `"0"` a value; the v1
  take-over; the carry in `Renamed`; the rename a read finds; `Unheard`
  in `cutsOf`; the heard set used by the read; an event recorded as
  heard; the set emptied after a read; the equality; the audit append.
  Without a guard of their own, reviewed: the set emptied at every
  subscription, and an event heard during a read kept for the next.

## Fable's read of the PR 3 diff, and what changed

- No path found by which a state from before a cut reaches the tool:
  every look-back passes `cutCall` with the call's own cuts.
- Medium, fixed: a `start_time` with a fraction of a second is sent
  without it, so the start state never matched and every id was looked
  back for. The tool now keeps the start as sent
  (`TestAStartWithAFractionFindsTheStateAtTheStart`, bite proof red).
- Citation narrowed: `:882-900` is the single-id start state; several ids
  are `:733-828`, the zero time `:116`.
- Stated in ADR 0042 *Consequences*: without the start state Core answers
  `{}` where no named entity changed after the look-back's start
  (`history/websocket_api.py:152-165`), so a row of attributes alone is
  not found; the three reads share the call's time limit.
- Low, kept: the guards use whole-second starts and the local profile
  only; the filters are asserted at their defaults.
- Unverified: what an answer over 64 MiB (`hacore/conn.go:27`) does to
  the connection; the `:152-165` shortcut on a live Core.

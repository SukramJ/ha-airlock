# ADR 0036 — A removed predecessor's rows stay behind, and a left-out item says why

Status: accepted, 2026-12-19 (0.98.0-dev the record, 0.99.0-dev the
cut, 0.100.0-dev the causes in the audit, 0.101.0-dev the causes on
the page; [`notes/removal-record-plan.md`](../../notes/removal-record-plan.md)).
Closes ADR 0023 *Open* (D9, and the in-force view's bare deny).
Amends ADR 0022 (history and statistics of a registered id are cut)
and ADR 0007 step 5 (the audit counts a list's left-out items per
cause). The
reference facts were read by Fable at core `4bd327bcfb7`; paths
without a prefix are relative to `homeassistant/`. Every Core fact is
read from source, not measured, unless the section *Measured* says
otherwise.

## Context

`history_read` and `statistics_read` are decided per named entity
(ADR 0022), and an id the entity registry does not hold is refused
(`unregistered`, ADR 0023). A registered id still answered with the
rows of a removed predecessor of the same id (ADR 0023, D9):

- The recorder keeps a removed entity's rows under its id. It acts on
  a rename only (`components/recorder/entity_registry.py:23-45`, the
  filter at `:40-44`); that it purges nothing on removal was inferred
  from that file and is measured below (*Measured* 1).
- The registry entry gives no sign that tells the two apart. A helper
  deleted and created again under the same name gets its deleted entry
  back, with its id and its old `created_at`
  (`helpers/entity_registry.py:1689-1703`): for 30 days after the
  deletion where it belongs to no config entry, otherwise until 30 days
  after its config entry is removed (`:97`, `:1840`, `:2728`,
  `:2765-2768`). Cutting at `created_at` therefore
  misses exactly that case.
- A removal fires `entity_registry_updated` with `action: remove` and
  the `entity_id` (`helpers/entity_registry.py:1866-1871`); the watcher
  was subscribed to the event but handed on its type only (at
  ha-airlock `0eee7bf`, `internal/watch/watch.go:297`, before this ADR).

A second open point of ADR 0023: a list's item left out by a floor
(a text in password mode, presence for the remote profile) showed on
the page's in-force view as a bare `deny`, and the audit counted the
left-out items as one number without a cause.

## Decision

1. **ha-airlock keeps its own record of entity ids**
   (`internal/lineage`, `entity-lineage.json` in the data directory).
   Per id: when it was first observed, the last removal seen, whether
   it is registered and under which registry entry. The watcher writes
   it from the removal and the rename events at once, and from every
   full read of the registry (a pass): an id a pass no longer finds
   registered, finds under another entry, or finds registered where
   the pass before found it without an entry, is cut at that pass. A
   time is ha-airlock's clock after the event arrived or the read
   returned, never Core's `time_fired`: it is never earlier than the
   change, so the cut loses none of the predecessor's rows. A removal
   is never dropped, also while the id is unregistered (the recorder
   keeps the rows). A record that cannot be read is set aside, the new
   one carries `lost` (every id is cut at that time), and a begun
   record is audited as `entity_lineage`. The record is not derived
   from the audit log (R5).
2. **The gate cuts what Core answers.** The catalogue declares a cutter
   on `history/history_during_period` and
   `recorder/statistics_during_period`; the confined connection applies
   it to Core's answer before redaction. The cut of an id is the latest
   of its removal, the record's `lost` and the period's start. History
   keeps the states after it and no state at the start of the
   period. Statistics keep the rows that start at or after it; `sum` is
   null in every row of a cut id (the successor's sum goes on from the
   predecessor's, *Measured* 1), `change` null in the earliest row kept,
   and a `last_reset` before the cut null (R6). A rename carries the
   cut of the id it left to the new id: Core moves the rows with it
   (`components/recorder/entity_registry.py:30-37`). A recorded read
   without a record is refused (`lineage_unknown`); a recorded command
   without a cutter is refused by the confined connection as undeclared.
3. **A client of the remote profile reads every entity only from when
   ha-airlock first saw it**, and nothing of an id it never saw (R2,
   owner's choice): a predecessor removed before the first observation
   cannot be detected, so the remote profile does not read before it.
   It therefore never receives a `sum`. Every profile but `local` is
   cut as remote. A local client is not cut at first observation; the
   limit is stated.
4. **The audit counts a list's left-out items per cause, never by id**
   (R4): `omitted_by` beside `omitted`, with seven causes — `rules`,
   `secret_state`, `presence`, `removed`, `unregistered`, `no_entity`
   and `own_app`; the first cause found counts for an item. An id is
   never a key, so the audit does not name what it withheld. An eighth
   cause, `unplaced`, counts an entity whose area or device the registries
   do not hold (ADR 0007, *Deciding a call*).
5. **The page says why a floor leaves an item out.** The in-force
   view's `read` cell names `secret_state` or `presence` instead of a
   bare `deny`; the audit view shows the causes.

## Consequences

- The tools' descriptions, `docs/rules.md` and `docs/tools.md` state
  the cut; `CONCEPT.md`'s R0 row names it.
- **Limits, stated in `docs/rules.md`:**
  - A removal and a creation under the same registry entry while
    ha-airlock is stopped, or while its connection to Core's events is
    down, are not seen (*Measured* 6): a client of
    either profile then reads the predecessor's rows, a remote one
    those after ha-airlock first saw the id. *Amended by ADR 0042:* the
    entry's new `modified_at` cuts it at the first read after the
    gap, since no event named it.
  - The cut is ha-airlock's clock. A clock behind Core's, or an
    integration slow to take its entity's state away, can leave the
    removal's own null row, and in the first 5-minute row of statistics
    the predecessor's last value, after the cut.
  - The successor's states up to the pass that sees it registered
    again (a quiet time of 2 seconds after the last event, at most 30
    seconds under a stream of events, `internal/watch/watch.go:109`,
    plus the read's own time) are cut with the predecessor's
    (*Measured* 4): the safe side.
  - A cut id's history has no state at the start of the period (owner's
    choice; a bounded look-back that recovers it with its real time is
    a later change). *Closed by [ADR 0042](0042-an-entry-changed-unheard-is-cut.md),
    decision 8.*
  - A removal whose write failed is lost if the process dies before
    the next write and the id is created again before the restart.
  - The record grows with every id ever seen; one over 64 MiB is not
    read at the next start and is set aside, every id then cut at that
    time (`internal/lineage/lineage.go:38`).
- **Guards** (each with its bite proof, in the pull requests):
  PR 1 #336 `TestServedRemovalWhileStoppedIsRecordedAtTheNextPass`,
  `TestServedRemovalNamedByAnEventIsRecordedThoughTheReadFindsTheIDAgain`,
  `TestServedAnotherRegistryEntryWhileStoppedIsRecordedAsARemoval`,
  `TestARegistrationOfAnIDHeldWithoutAnEntryIsACut`,
  `TestServedLineageBegunIsRecordedAndAnUnreadableOneIsLost`,
  `TestARemovalNamedByAnEventIsKeptAndNeverMovedBack`;
  PR 2 #337 `TestServedRemovedPredecessorsRowsDoNotLeave`,
  `TestServedRemoteReadStartsAtFirstObserved`,
  `TestServedRenamedSuccessorKeepsItsPredecessorsCut`,
  `TestAStatisticsCutDropsRowsBeforeTheCutEverySumAndTheFirstChange`,
  `TestEveryRecordedCommandIsCut`, `TestARecordedReadWithoutALineageIsRefused`;
  PR 3 #338 `TestServedAFilteredItemsCauseIsCountedNeverNamed`;
  PR 4 #339 `TestServedInForceShowsWhyAFloorLeavesAnItemOut`.

## Measured

On the test instance (172.18.4.36, Home Assistant 2026.12.2), with the
rule set of the first start (`read` and `diagnose` over everything)
and one rule added for the measurement and removed afterwards: `read`
of `input_boolean.m37_x` and `sensor.m37_e` for the profile `remote`.
Clients `local` and `remote` approved anew after each start of the
App. Created for the measurement and removed afterwards:
`input_boolean.m37_x`, `input_number.m37_n`, and the template sensor
`sensor.m37_e` (device class `energy`, state class `total_increasing`,
kWh) whose state is `m37_n`'s. Times are UTC, those of the App's stop and start when the
Supervisor's request returned; "read" means
`history_read` and `statistics_read` (`5minute`) from 04:55 by both
clients, "Core" Core's answer to the admin token outside ha-airlock.

1. **Negative control, App 0.97.0-dev.** From 05:01:19 `m37_x` switched
   four times, `m37_n` set to 10, 30, 50: statistics rows 05:00 and
   05:05 with `sum` 30 and 50. At 05:10:34 `m37_x` and the sensor deleted, at 05:10:39
   created again (`m37_n` kept): `m37_x` got its registry entry back with the same id
   and `created_at` 05:01:19.157; the sensor (a new config entry, so a
   new unique id) a new entry. Read at 05:15:35: both profiles alike,
   every state of the predecessors from 05:01:19 and the removal's null
   at 05:10:34; three statistics rows, the successor's at 05:10 with
   `sum` 60, going on from the predecessor's 50. The recorder kept the
   removed entities' rows.
2. **Update to 0.101.0-dev** at 05:16:41: the audit holds
   `entity_lineage` "no record was kept" at 05:16:41.485. Read at
   05:17:03: local as in step 1 (the removal lay before the first
   observation: decision 3's limit); remote no state and no row.
3. **Removal and creation while the App runs.** `m37_x` deleted at
   05:17:20.86 and created again and switched by 05:17:30; the sensor
   removed at 05:17:39.68 and created again at 05:17:45 under a new
   entry, then 90 at 05:17:48 and 100 at 05:21:16. Read at 05:25:31:
   both profiles alike; `m37_x` no state (all of the successor's lay
   before the pass that saw it again, step 4), the sensor 90 and 100,
   no start state; statistics one row, 05:20, `state` 100, `sum` null,
   `change` null. Core: rows from 05:00 with `sum` 30 to 100, the
   successor's row at 05:15 (`sum` 90) among them.
4. **Where the cut lies.** `m37_x` deleted at 05:26:21.19, created
   again at 05:26:36.22, switched on at 05:26:51.28. Both profiles: the
   `on` at 05:26:51.31 only; Core also the creation's `off` at
   05:26:36.26. The cut lies after the creation, at the pass that found
   the id registered again; its exact time was not read (the record is
   not reachable from outside the App), only bounded by these two
   states.
5. **A removal with the integration unloaded.** The sensor at 110
   (05:27:21), its config entry disabled (state gone, registry entry
   kept with `disabled_by: config_entry`), the registry entry removed
   at 05:27:27.87, the config entry enabled again: Core gave the same
   registry entry back with its old `created_at`; 120 at 05:27:56.
   Both profiles: 120 only; Core also the restored 110 at 05:27:42.92.
   `m37_n` set to 130 at 05:30:00. Statistics read at 05:35:44: one
   row, 05:30, `state` 130, `sum` null,
   `change` null; Core: rows 05:15 to 05:30 with `sum` 90 to 130.
6. **Removal and creation while the App is stopped.** `m37_x` switched
   at 05:28:28 and 05:28:30, the App stopped at 05:28:31.04, the helper
   deleted at 05:28:31.07 and created again at 05:28:34.12 (same entry
   id, same `created_at`, `modified_at` 05:28:34.11), switched at
   05:28:37, the App started at 05:28:39.76. Both profiles: every state
   from 05:26:51 on, the predecessor's two and its removal's null among
   them. Not seen, as *Consequences* states; for the remote profile too,
   because the id was first observed at 05:16:41.
7. **Removal while the App is stopped, creation after.** Switched at
   05:29:14, the App stopped at 05:29:16.66, the helper deleted at
   05:29:16.69, the App started at 05:29:17.03, the helper created at
   05:29:37.09 and switched on at 05:29:47.11. Both profiles: the `on`
   at 05:29:47.14 only: the first pass after the start recorded the
   removal.

Had the cut not worked, steps 3, 5 and 7 would have shown what step 1
shows for the same actions; step 6, where the record has no input,
shows it. Not measured live, pinned by the served tests of
*Consequences*: a rename and an unreadable record; a failed write is
pinned by `TestARemovalWhoseWriteFailedIsKeptAndWrittenByTheNextChange`
(`internal/lineage`, not served). The clock skew is neither measured
nor pinned. The causes of decision 4 and 5 were not measured live: no
password text or presence entity was created for this measurement;
`TestServedAFilteredItemsCauseIsCountedNeverNamed` and
`TestServedInForceShowsWhyAFloorLeavesAnItemOut` pin them through the
composition root.

## Open

- *Closed by [ADR 0042](0042-an-entry-changed-unheard-is-cut.md):*
  a read cuts an id whose entry carries another `modified_at` and that
  no event named, for every profile. The point as it stood:
  Step 6's case has a signal in Core: an entry given back gets a new
  `modified_at` (the entry is built without one at
  `helpers/entity_registry.py:1778-1796`, so the field's default,
  `:290`, is the time of creation; measured in step 6). Any other
  change of the entry sets it too (`:2179`). Cutting an id whose
  `modified_at` lies in a time ha-airlock was not listening would close
  the case on the safe side, at the cost of a cut for every entry
  edited while ha-airlock was stopped. Not decided here.
- *Closed by [ADR 0042](0042-an-entry-changed-unheard-is-cut.md),
  decision 8:* `history_read` looks back up to 7 days for the state at
  the start, cut as the first answer. The point as it stood: the start
  state of a cut id (*Consequences*).

## Better than others, better than before, the right cut

- **Others.** ha-mcp sends `history/history_during_period` and
  `recorder/statistics_during_period` with the caller's ids and passes
  the recorder's answer on, paged and reformatted
  (`src/ha_mcp/tools/tools_history.py:554-588`, `:726-756` at
  `aab8f38f`); nothing there looks at the registry or a removal. Core's
  `mcp_server` exposes no history (a grep of
  `components/mcp_server/*.py` and `helpers/llm.py`; its tool list was
  not enumerated). Core's own history command checks only that an id
  has a state or is valid, and the user's read permission
  (`components/history/websocket_api.py:137-143`); an administrator
  gets a predecessor's rows, as *Measured* 1 shows.
- **Before.** A helper deleted and created again under its name handed
  every client its predecessor's history, and an energy sensor's `sum`
  went on from the old one's. A floor's left-out item was a bare deny
  on the page and an anonymous count in the audit.
- **The cut.** The record is the watcher's, which already reads the
  registry and listens to it; the gate reads it through an interface
  and imports nothing of the watcher. The cut is applied where Core's
  answer enters the gate, by a pure cutter the catalogue declares per
  endpoint, so no recorded read can leave uncut. The audit and the page
  name causes, never ids.
- **Is it the best architecture?** For what Core lets ha-airlock see,
  yes: a removal is cut from the event and from every read, and the
  remote profile never reads before the first observation. It is not
  complete: the case of step 6 stays open (*Open*), and a local client
  reads what lay before the first observation, by the owner's choice.

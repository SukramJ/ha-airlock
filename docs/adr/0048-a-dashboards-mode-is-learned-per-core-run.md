# ADR 0048: A dashboard's mode is learned per Core run

- **Status:** accepted, 2026-12-21; released in 0.112.2 and measured
- **Decided by:** the owner (the pattern, `notes/decisions.md`,
  2026-12-21, ADR 0017 *Known weakness*), as recommended; the rest by
  default (`notes/decisions.md`, 2026-12-21)
- **Amends:** ADR 0017, decision 8: the mode it refuses by is no longer
  Core's list alone

The reference facts were read by Fable at core `357c709e39a`. Paths
without a prefix are relative to Core's
`homeassistant/components/lovelace/`.

## Context

ADR 0017 decision 8 refuses every tool that names a dashboard not listed
with `mode: storage`, so that Core never reads a YAML dashboard's file,
`!secret` resolved, for ha-airlock. ADR 0017 *Measured* found that a
third party can overwrite that mode:

- Core sets up the YAML dashboards first, as `LovelaceYAML` objects under
  their url_path (`__init__.py:227-235`), and loads the stored ones
  afterwards (`:238-241`). A stored dashboard whose url_path a YAML one
  holds is logged and kept in the collection, unlisted (`:201-210`).
- An update of that hidden stored dashboard takes the other branch: the
  stored item becomes the YAML object's `config`, and the panel is
  registered again as `storage` (`:217-222`). The list returns each
  object's `config` (`dashboard.py:335-341`), so Core now lists the YAML
  dashboard as `storage`, while `lovelace/config` still reads the YAML
  object (`websocket.py:54`, `:146`). Measured: `dashboard_get` returned
  the resolved `!secret`.
- A delete of the hidden id pops the YAML dashboard out of Core's
  dashboards (`__init__.py:193-195`; measured: the delete answers
  `Not supported`, and the YAML dashboard is gone from the list). Its
  url_path is then free: a stored dashboard created there is hidden again
  by the next start.
- Nothing else changes the mode within one Core run. A YAML dashboard is
  only ever set up in `async_setup` (`__init__.py:172`, `:227`), so it
  cannot appear without a restart (measured: `homeassistant.reload_all`
  leaves the list as it was, ADR 0017 *Measured*). A create on a YAML
  url_path is refused (`dashboard.py:296-301`); an update holds no
  url_path (`const.py:80-85`, `:98`). No command tells the two apart:
  `lovelace/info` answers only the resources' mode
  (`websocket.py:116-127`).

So within one Core run a listed `yaml` is always true, and a listed
`storage` is true only until the first such update. Right after Core
started, the list is true whole.

## Decision

1. **The record.** `internal/dashmodes` keeps the url_paths learned as
   YAML in `dashboard-modes.json` in the App's data directory, written
   whole or not at all (`internal/datafile`, ADR 0014), and swept of a
   killed write's leftovers at open. A missing file begins an empty
   record, one that cannot be read is set aside as
   `dashboard-modes.json.unreadable`; either is recorded in the audit
   log as `dashboard_modes` with the reason.
2. **The watcher learns.** At every subscription, before its pass, the
   registry watcher reads `lovelace/dashboards/list` and learns every
   url_path listed in a mode other than `storage`. A reading that fails
   is tried again at the shortest wait (`RetryMin`), not at the hourly
   pass.
3. **Only a reading after Core's start replaces the record.** Core's
   address refuses the connection while Core starts; ADR 0042 already
   relies on it. The first reading learned in the subscription that
   follows a refused connection, within ten seconds of it, is *fresh*:
   it replaces the record, and a url_path no longer listed in YAML
   leaves it. That subscription spends the refusal, whether its reading
   succeeded or not, so a reading taken later in the Core run, after an
   update had time to come, is never fresh. Every other reading only
   adds. A restart of ha-airlock
   in the middle of a Core run, whose list may already be wrong, sees no
   refusal: its reading adds to what the file holds and takes nothing
   out. A change of the record is recorded in the audit log as
   `dashboard_modes`, with the url_paths and whether the reading came
   after Core's start.
4. **The gate applies it to every list.** The gate's connection to Core
   passes every answer to `lovelace/dashboards/list` through
   `catalog.LearnedModes` before any tool sees it, with the record as it
   stands once Core answered: a learned url_path is
   listed as `yaml` whatever Core says, and one Core no longer lists is
   added as a YAML dashboard. Decision 8 of ADR 0017 then refuses as it
   stands: `dashboard_get`, `update`, `save` and `delete` refuse it
   before any other command, `dashboard_create` refuses its url_path, and
   `dashboard_list` names it `yaml`. The correction sits below the
   confined connection the gate hands every tool, an undo's included, so
   no tool, present or later, reads the list around it; the command
   needs no mark in a declaration.
5. **Fail closed.** Until this process has learned one reading, and
   where the composition root attaches no record, the gate refuses the
   list itself, and so every dashboard tool. The watcher does not start
   without the record.

## Consequences

- The promise of ADR 0017 holds again: Core never resolves a `!secret`
  for ha-airlock through a dashboard tool, whatever an administrator's
  update did to the list.
- **What Core's list says before a learned reading is taken on trust.**
  Without a file (the first start, or one that could not be read and was
  set aside), nothing was learned before; the same holds for a YAML
  dashboard declared at a Core start the watcher did not see (ha-airlock
  stopped, or no refusal observed). If Core's list is already wrong at
  that reading, the YAML dashboard is not learned until a Core start the
  watcher sees. A record begun anew is in the audit log.
- **A Core start ha-airlock does not see keeps an old path refused.** A
  YAML dashboard removed during a Core restart while ha-airlock was
  stopped stays learned until a Core start the watcher sees. A stored
  dashboard created on that url_path is refused until then. That is the
  safe side.
- **A window of one reading.** Between Core taking connections and the
  watcher's fresh reading lies about a second (ADR 0042, *Measured*),
  at most ten; an update in that window is learned as stored until the
  next start.
- **A fresh reading whose write fails** is held in memory and written by
  the next reading; a process that dies before keeps the file of before,
  which may lack a YAML dashboard declared at that start (the case
  above).
- **A refusal is taken for a start.** A connection refused for another
  reason (Core's address unreachable while Core runs) makes the next
  reading fresh. Unverified whether that occurs in an App's network.

## Better than others, better than before, the right cut

- **Than others:** a client that trusts Core's list cannot see this
  case at all (how ha-mcp decides on a YAML dashboard is not read here).
  No command of Core's
  interface tells the two apart, so an observation ha-airlock makes
  itself, at the one moment the list is true, is the only answer that
  stays on the documented interface. Reading `.storage/lovelace.<id>`
  from the mount was weighed and rejected by the owner: an undocumented
  format, only where the mount exists.
- **Than before:** decision 8 believed a field any administrator's
  command can overwrite; now the mode is a record ha-airlock keeps,
  which only a reading at Core's start replaces; a record lost (an
  unreadable file) is begun anew and said so in the audit log.
- **The split:** the watcher already holds the one subscription that
  sees Core start (ADR 0042) and writes the lineage the gate reads (ADR
  0036): it writes this record too. The gate's connection applies it,
  where every tool's commands pass; the catalogue's rule stays one line
  and the correction is a pure function there, next to the shape it
  knows.

## Guards

- `TestServedDashboardHiddenByYAMLIsRefusedWhenListedStorage`
  (`cmd/ha-airlock`): a YAML dashboard listed as stored is refused to
  `get`, `update`, `save` and `delete`, named `yaml` by
  `dashboard_list`, also after a restart of ha-airlock; after the hidden
  delete, a create on its url_path is refused; no `lovelace/config` names
  it, nothing waits, the canary is not in the audit log. Control: the
  stored dashboard without a twin reads. Bite: the wrapping in
  `gate.New` removed, red on every refusal; the added item in
  `LearnedModes` removed, red on the create; the mode set in
  `LearnedModes` removed, red on the refusals.
- `TestServedDashboardToolsNeverReadAYAMLDashboard` (ADR 0017) bites on
  the watcher's reading removed: the control's stored dashboard is no
  longer read, the list refused before a reading.
- `TestTheDashboardsModesAreReplacedOnlyAfterACoreStart`
  (`internal/watch`): a reading after a connection lost without a
  refusal keeps the path, and so does one two subscriptions after a
  refusal whose subscription read no list; after a refusal, the reading
  takes it out. Bite: the refusal never taken, red on the control; the
  adding branch of `Learn` removed, red on the kept path; the refusal
  not spent by its subscription, red on the second.
- `TestTheGatesCoreListsDashboardsOnlyByTheLearnedModes`
  (`internal/gate`): no record and a record not learned refuse the list
  before Core is asked; another command passes.
- `TestTheRecordAddsUntilAFreshReadingAndOutlivesAReopen`,
  `TestAnUnreadableRecordIsSetAside` (`internal/dashmodes`).

## Unverified

- That a refused connection always means the Core process was replaced
  (decision 3): read for the start, not for every other cause. None other
  was seen in 20 days on the test instance (*Measured*).
- The stand-in cannot refuse a connection: the fresh reading is guarded
  in `internal/watch`, not through the composition root.

## Measured

2026-12-21, test instance, Core 2026.12.3, an unreleased build (ADR
0043), rules read-everything plus every dashboard with approval. A
stored dashboard `airlock-m48s`, then a YAML dashboard on the same
url_path whose file holds `heading: !secret m11_canary`.

- **Core's start is seen.** On each of two Core restarts the watcher
  logged one refused connection, and the reading after it is in the
  audit log as `after_core_start: true`; the first reading after the
  App's own start, Core running, as `false`.
- **After the administrator's `lovelace/dashboards/update` on the hidden
  id** Core listed the path as `storage`, and `lovelace/config` with the
  administrator's token returned the resolved secret (control: the
  weakness is there). Through ha-airlock `dashboard_get`, `update`,
  `save` and `delete` were refused as defined in YAML, `dashboard_create`
  as existing, `dashboard_list` said `yaml`; the secret was in no result
  and not in the audit log's page. Control: `dashboard_get` read the
  stored `airlock-m10`, and `dashboard_update` on it waited for approval.
- **After a restart of the App only**, Core still listing `storage`: the
  same refusals.
- **After `lovelace/dashboards/delete` on the hidden id** (`Not
  supported`, the path gone from Core's list): the same refusals, the
  create included. Control: a create on a free url_path waited for
  approval.
- **After the YAML declaration was removed and Core restarted** the path
  left the record; a stored dashboard created there was read, while the
  remaining YAML dashboard stayed refused.

2026-12-24, 0.114.1, Core 2026.12.3: the ten seconds of decision 3 at real
Core restarts. The Core process was stopped (`SIGSTOP`) as soon as its port
listened, so that connections were taken and not answered.

- **Not held:** a YAML dashboard declared before the restart was learned about
  a second after the port listened, `after_core_start: true`.
- **Held for 13 seconds**, its declaration removed: the reading after it
  replaced nothing. Core no longer listed the path, the record kept it,
  `dashboard_list` named it `yaml` and `dashboard_get` refused it.
- **Held for 5 seconds**, the control: the path left the record,
  `after_core_start: true`, and `dashboard_get` found no such dashboard.

2026-12-24, the test instance's journal from 2026-12-04 on: whether a
connection is refused while Core runs. The App logged 131 refused
connections. 115 came at most 35 seconds before a start of the Core
container's services, the other 16 at most 7 seconds after one: Core
stopping or starting each time, and no refusal while it ran. *Control:* of
252,433 instants spread evenly over the period, 0.11 % lie within 35 seconds
before a start. *Limits:* one instance on one network; later versions log the
same failure once until the connection is back, so a repeated refusal is not
counted there.

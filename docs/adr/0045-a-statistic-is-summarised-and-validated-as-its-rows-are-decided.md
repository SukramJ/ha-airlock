# ADR 0045: A statistic is summarised and validated as its rows are decided

- **Status:** accepted, 2026-12-21
  ([`notes/adr0044-open-plan.md`](../../notes/adr0044-open-plan.md))
- **Decided by:** the owner (the single-statistic read is built, D7);
  the rest by default, as recommended (`notes/decisions.md`, 2026-12-21)
- **Closes:** ADR 0022 decision 5, "not built: the single-statistic
  read, metadata and validation"; the tools ADR 0044 *Consequences*
  left open
- **Amends:** ADR 0036, the cut of a read of the recorder, by a cut for
  an aggregate

The reference facts were read by Fable at core `357c709e39a` and
frontend `63aba4e08ea`, and the load-bearing ones again by the
coordinator at the same commits. Paths without a prefix are relative to
Core's `homeassistant/`.

## Context

ADR 0022 decision 5 built the list and the rows of the recorder's
statistics and left three reads for later, on the same pattern. The
recorder answers each over its WebSocket API to any user
(`components/recorder/websocket_api.py`):

- `recorder/statistic_during_period` (`:161-217`): one statistic's
  `max`, `mean`, `min` and `change` over a period, built by Core from
  its five-minute rows at the edges and its hourly rows between
  (`components/recorder/statistics.py:1860-2010`). It takes at most one
  of `fixed_period`, `calendar` and `rolling_window`
  (`components/recorder/util.py:1037-1065`), every type where `types`
  is left out (`statistics.py:1873-1874`), and answers `{}` for an id it
  holds nothing of (`:1877-1885`). `change` is the newest sum less the
  sum before the start (`:1972-2004`). The dashboard's statistic card
  sends `fixed_period` with both times (frontend
  `src/data/recorder.ts:258-294`).
- `recorder/validate_statistics` (`:357-372`): no parameters; it asks
  every recorder platform and answers `{statistic_id: [{type, data}]}`
  (`statistics.py:500-509`, `:2768-2780`). Only the sensor platform
  validates (`components/sensor/recorder.py:1070`), over the metadata of
  the recorder's own statistics (`:1078`), so every key is a sensor's
  entity id. Its six types are `entity_no_longer_recorded`,
  `entity_not_recorded`, `no_state` (`:1099-1135`),
  `state_class_removed`, `units_changed` and `mean_type_changed`
  (`:102-104`, `:952-1020`). `units_changed` carries the entity's raw
  unit attribute, which can be any value (`:945`, `:967-969`). The
  frontend sends the type alone (`src/data/recorder.ts:296-299`).
  `recorder/update_statistics_issues` (`websocket_api.py:375-390`)
  writes repair issues from the same check.
- `recorder/get_statistics_metadata` (`:455-469`) answers through the
  flattening `recorder/list_statistic_ids` answers through
  (`statistics.py:1102-1129`, `:1156-1174`): the same fields, which
  `statistics_list` and `external_statistics_list` already pass on.

A read of the recorder about an entity is cut at the time ha-airlock
last saw the id change holders (ADR 0036): its rows before it are a
removed predecessor's. A row can be left out; an aggregate over the
period cannot be taken apart after Core built it.

## Decision

1. **`statistics_summary` and `external_statistics_summary`, R0, class
   `read`**, one per kind of subject (ADR 0044 decision 3). One id, a
   `start_time`, an optional `end_time` (now). Sent as `fixed_period`
   with both times and all four `types` named; no `calendar`, no
   `rolling_window`, no `units`, so Core answers in the unit the entity
   states now, the one `statistics_list` names
   `display_unit_of_measurement` (`statistics.py:2006-2019`, `:364-383`,
   `:386-412`). The answer is rebuilt: the id, the period sent, and the
   four values, each a number or null.
2. **The entity's summary is named and recorded** as `statistics_read`
   is: decided per entity, an entity the registry does not hold refused
   as `unregistered` (ADR 0022 decision 3), and its one command declared
   with a cut.
3. **The cut of a summary refuses what it cannot cut.** Where the id
   holds a cut and the period starts before it, the call is refused,
   naming the first whole second from which it can start. Where it
   starts at or after the cut, `change` is null: Core takes it against
   the sum before the start, which can be the predecessor's, as the
   first row's change is in `statistics_read`. A client of the remote
   profile is cut at ha-airlock's first sight of the entity, the same
   way. Computing the summary from cut rows instead would be a second
   implementation of Core's arithmetic.
4. **The external summary asks for the metadata first**, and refuses an
   id Core holds nothing of, or one whose stored source is not its
   prefix, before the values (ADR 0044 decisions 4 and 5).
5. **`statistics_validate`, R0, class `read`**: a list filtered item by
   item over entities, held to the entity registry, as
   `statistics_list`. Each item is the key Core answers under and its
   issues, rebuilt: the type, only one of the six, and the seven fields
   Core's types carry where an issue holds them, the units as strings or
   left out, the mean types as whole numbers. A statistic id an issue's data names is not passed on;
   the rules decided the key. No external variant: Core validates none.
6. **`recorder/update_statistics_issues` is never declared**: it writes.
7. **No metadata tool.** Its answer is field for field what the two
   lists return.

## Consequences

- A `no_state` issue names a statistic whose sensor has no state, often
  one removed; with its registry entry gone it is left out, as its rows
  are refused.
- A summary of an id that holds any cut, however long before the
  period, gives no `change`; for a client of the remote profile that is
  every summary of an entity (`internal/gate/gate.go`, the cut at the
  first sight). The rows of `statistics_read` give the change of each
  row after the first.
- A summary's max, mean and min can carry the predecessor's last value where the
  removal's own state lands in a later five-minute period than the cut,
  the limit ADR 0036 states for `statistics_read`'s first row.
- A summary of an entity whose statistics Core does not keep answers
  four nulls.

## Better than others, better than before, the right cut

- **Others.** ha-mcp sends neither `recorder/statistic_during_period`
  nor `recorder/validate_statistics` (no match under `src/` @`aab8f38f`);
  Core decides no permission per statistic at all.
- **Before.** A total over a month needed the rows by day and a sum by
  the client; a predecessor's part of it was cut row by row. Now Core
  computes it, and what cannot be cut is refused instead of answered.
- **The cut.** A summary per kind of subject keeps the entity's registry
  and lineage checks apart from the external series' source check. The
  refusal names the time to start from, so a client can ask again
  within the entity's own history.
- **Is it the best architecture?** Yes. A summary computed by ha-airlock
  from cut rows would answer where Core does not, and differ from Core's
  own numbers at the edges of the period.

## Guards

- `TestASummaryThatStartsBeforeTheCutIsRefused` (`internal/catalog`):
  before the cut refused, naming the second that is then let through;
  after it without `change`; an id without a cut as Core answers. Bites:
  the comparison with the cut; the `change` set to null.
- `TestServedSummaryOfACutIdStartsAtTheCut` (`cmd/ha-airlock`): the
  same through the lineage of a removal, and a client of the remote
  profile before the first sight. Bite: the comparison with the cut.
- `TestServedStatisticsSummaryRefusesAnUnregisteredOrDeniedEntity`.
  Bite: `Recorded` on the tool's subjects.
- `TestServedExternalSummaryIsDecidedBySourceAndRefusesAnUnknownID`.
  Bite: the check of the metadata.
- `TestStatisticsValidationRebuildsEveryIssue` (`internal/catalog`).
  Bites: the check of the type; the null that is no unit; the external
  id left out.
- `TestServedStatisticsValidationHoldsOnlyWhatARuleSelects`
  (`cmd/ha-airlock`): a deny beats *everything*, a rule over one entity,
  a removed entity left out, a remote client no rule names refused.
  Bite: `Registered` on the tool's result.
- `TestEveryRecordedCommandIsCut` counts the summary among the reads of
  the recorder; the catalogue's `TestMain` and
  `TestServedToolsSendHomeAssistantOnlyWhatTheyDeclare` hold the new
  commands to their declarations.

## Measured

On the test instance (Core 2026.12.3), 2026-12-21, with the
administrator's token: an external series `m45a:energy` (source `m45a`,
three hourly rows, sums 1, 2.5 and 4) imported through
`recorder/import_statistics`, and a template sensor `sensor.m45_probe`
(state `5`, no state class) created through the config flow, with one
hourly row of the recorder's own source imported for it, so that Core's
validation reports `state_class_removed` for it. Core's validation also
reports `no_state` for 25 statistics, none of them in the entity
registry.

**Before, on 0.109.0** (the control): `names?kind=integrations&ids=m45a`
answers `known: false`; `statistics_validate` and
`external_statistics_summary` are "no such tool".

**On the build `0.0.0-m.c562750b5f8b`** (by `tools/measure put` on the
installed App's data, ADR 0043; the rule set's hash `d7dde984…` kept),
through the page and the MCP endpoint:

| Rules in force | Client | Call | Answer |
| --- | --- | --- | --- |
| `read-everything` | page | `names?kind=integrations&ids=m45a` | `count: 0, series: 1, known: true` |
| `read-everything` | local | `statistics_validate` | `sensor.m45_probe` with `state_class_removed`, none of the 25 unregistered |
| `read-everything` | local | `external_statistics_summary` 02:00–05:00 | `change: 4`, the rest null, as Core's own answer to the token |
| `read-everything` | local | `statistics_summary` of `sensor.m45_probe` | `max`, `mean`, `min` 5, `change` null, as Core's own answer |
| `read-everything` | local | `external_statistics_summary` of `m45a:gone` | refused: "Home Assistant holds no external statistic m45a:gone" |
| `read-everything` | local | `statistics_summary` of `m45a:energy` | refused, naming `external_statistics_summary` |
| and a deny over `sensor.m45_probe`, one over `integrations: [m45a]` (`df080d17…`) | local | the validation, both summaries | an empty list; both refused by the rules |
| `read-everything` | remote | the validation, both summaries | refused by the rules |

`back` and `clean` returned the instance to 0.109.0 with
`read-everything`; the two statistics were cleared and the template
sensor's entry deleted.

**On the release 0.110.0** (installed from the store over 0.109.0's
data, rule set `read-everything`, 2026-12-21), the refusal before an
id's cut: a template sensor `sensor.m110_probe` (state `5`) created
through the config flow, three hourly rows of the recorder's source
imported for it (04:00–06:00 UTC, max 6, mean 5, min 4, sums 1, 2.5 and
4), its config entry deleted at 08:44:30 and a new one of the same name
created at 08:44:40, which took the same id. Through the MCP endpoint,
the local client:

| When | Call | Answer |
| --- | --- | --- |
| before the removal (the control) | `statistics_summary` 04:00–07:00 | `change: 4, max: 6, mean: 5, min: 4`, as Core's own answer to the token |
| after the new entry | the same call | refused: "the statistic of sensor.m110_probe is its entity's own only from 2026-12-21T08:44:43Z on; start_time must be that time or later"; Core still answers `change: 4, max: 6, mean: 5, min: 4` |
| after the new entry | start 08:44:42Z | refused, the same time named |
| after the new entry | start 08:44:43Z | answered, `change: null` (Core's own answer holds no row there either, so this row does not tell the cut's `null` from Core's) |

The audit log records both refusals as errors with that text and the
answers as `ok`. The text carries the command's name twice
(`recorder/statistic_during_period: recorder/statistic_during_period:`):
the confined connection names the command before the cut's error
(`internal/gate/confine.go:206`) and the tool names it again
(`internal/catalog/statistics_summary.go:203`). The entry and the
statistic were deleted afterwards.

A summary converted to another unit (test instance, Core 2026.12.3, App
0.112.1, 2026-12-21; the local client, rule set `read-everything`). Two
demo sensors, period 17:00–18:45Z, Core's own answer read with the
administrator's token beside each call:

| When | Subject | Core's answer | `statistics_summary` | `statistics_list` |
| --- | --- | --- | --- | --- |
| before (the control) | `sensor.outside_temperature`, state `15.6 °C` | `max = mean = min = 15.6`, `change: null` | the same | `display_unit_of_measurement: °C` |
| before (the control) | `sensor.total_energy_kwh`, state `2495.0 kWh` | `change: 10.5` | the same | `kWh` |
| the entity registry's sensor option `unit_of_measurement` set to `°F` / `Wh` | `sensor.outside_temperature`, state `60.08 °F` | `max = mean = min = 60.08` | the same | `°F` (`statistics_unit_of_measurement` still `°C`) |
| the same | `sensor.total_energy_kwh`, state `2495000.0 Wh` | `change: 10500.0` | `change: 10500` | `Wh` (still `kWh` stored) |

So the summary is in the unit the entity states now and that
`statistics_list` names (decision 1), the change by Core's own
conversion of a change (`components/recorder/statistics.py:2017`
@357c709e39a). The answer itself names no unit; a unit changed between a
`statistics_list` and a summary is not seen in the summary. The options
were set back and both answers read in `°C` and `kWh` again. A first try
from 06:00Z was refused: the temperature's statistic is its entity's own
only from 16:31:19Z on (ADR 0036).

**Without the recorder** (test instance, Core 2026.12.3, App 0.112.2,
2026-12-22; the local client, rule set `read-everything`).
`default_config:` in `configuration.yaml` was replaced by its
dependencies without `energy`, `history`, `logbook` and
`usage_prediction`, which name the recorder as theirs (line 5 of each
one's `manifest.json` @357c709e39a), and Core restarted; none of the
five and no `recorder` was then among Core's components. The external
series `m45b:energy` had been imported before. The same calls before the
change and after its removal (the control) all answered:

| Call | With the recorder | Without |
| --- | --- | --- |
| `statistics_list`, `statistics_read`, `statistics_summary`, `statistics_validate`, `external_statistics_list`, `external_statistics_read`, `external_statistics_summary`, `history_read`, `logbook_events` | answered | an error each: Core's command, then "home assistant command failed: unknown_command: Unknown command." |
| `states_get`, `config_check` | answered | answered |
| page: `names?kind=integrations` | `m45b` with `series: 1` | answered without `m45b`; asked by id, `known: false` |
| page: `names?kind=statistics`, also by id | `m45b:energy`, `known: true` | 502, `error.home_assistant_unread` with the same cause |

So no tool reads as an empty list what Core cannot answer, and the
refused reads are in the audit log as errors. The App, restarted without
the recorder, started and its watcher watched. In 0.112.2 the page
treated the same answer of Core in two ways: the integrations were
offered without series, the list of external statistics failed. Since
then both read it as no external statistic (`readExternalStatistics`,
`internal/resolve/names.go`), so the list is empty and a statistic asked
by id is `known: false`; every other failure still answers 502.

Measured on the test instance the same day (the build of `485cc8d`, put
there as ADR 0043 describes; the same `configuration.yaml` without the
recorder; the external series `m49:energy` imported before):

| Call | Build, with the recorder | Build, without | 0.112.2, without (the control) |
| --- | --- | --- | --- |
| `names?kind=statistics` | `m49:energy`, `known: true` | 200, no items | 502 |
| the same by id | `known: true` | `known: false` | 502 |
| `names?kind=integrations`, by id | `m49`, `series: 1` | `known: false` | not asked |

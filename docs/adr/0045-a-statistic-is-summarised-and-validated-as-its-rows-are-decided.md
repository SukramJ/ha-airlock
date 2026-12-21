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

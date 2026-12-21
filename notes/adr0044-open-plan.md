# Plan: closing ADR 0044 *Left open* and ADR 0022 decision 5 *Not built*

Fable's plan, 2026-12-21, at ha-airlock `0cca0e3`, Core `../core`
@`357c709e39a`, frontend `../frontend` @`63aba4e08e`. Core paths are
relative to `homeassistant/`. Read from source, nothing run. Not yet
spot-checked by the coordinator.

## Facts

### P1, the editor's integrations

- `resolve.ReadNames` builds `integrations` from entities only
  (`internal/resolve/names.go:92-108`, `:139-140`); statistics are read
  apart for the kind `statistics` (`:60-62`, `:180-200`).
- `Name.Count` is "the number of entities a selector holding only that
  value would match" (`names.go:40-47`).
- The page marks an id `known: false` when it is not listed
  (`internal/panel/names.go:60-66`); the picker shows "unknown" or the
  count (`web/src/components/airlock-name-picker.ts:245-251`, `:277`).
  `ReadNames` has one caller (`internal/panel/names.go:53`).
- `elvia` has no entity platform (only `importer.py`, `config_flow.py`,
  `const.py`, `__init__.py`): a series-only source. `tibber` and
  `kitchen_sink` have `sensor.py`.

### P2, the watcher

- Core fires no event on an import: the recorder's statistics code fires
  only `recorder_5min_statistics_generated` and
  `recorder_hourly_statistics_generated`, in the compile run
  (`components/recorder/statistics.py:849-851`); the import path
  (`:2809-2868`, `:2920-2967`) fires none. Noticing a new series means
  polling `recorder/list_statistic_ids` (`:1177-1230`, a database session
  and every recorder platform asked).
- The watcher reports a change in Home Assistant that opens a class of
  call under unchanged rules (`internal/watch/watch.go:5-14`); a subject
  that was not there before is no opening for class `read`
  (`internal/gate/opened.go:88-96`, `:105-107`, the owner's decision of
  2026-12-02). A statistic has class `read` only
  (`internal/catalog/external_statistics.go:30-31`, `:101-104`), and its
  id and source never change after the first write
  (`table_managers/statistics_meta.py:219-239`): it can only be new.

### P3, the recorder commands (`components/recorder/websocket_api.py`)

- `recorder/get_statistics_metadata` (`:455-469`) answers through the
  same flattening as `recorder/list_statistic_ids` (`statistics.py:1102-1129`,
  `:1156-1174`); both list tools already pass every field
  (`internal/catalog/history.go:403-415`).
- `recorder/validate_statistics` (`:357-372`), no parameters, no
  `require_admin`, answers `{statistic_id: [{type, data}]}`
  (`statistics.py:499-508`, `:2768-2780`). Only the sensor platform
  validates (`components/sensor/recorder.py:1070`), with
  `statistic_source=RECORDER_DOMAIN` (`:1078`): no external statistic,
  every key a `sensor.*` id. Types: `entity_no_longer_recorded`,
  `entity_not_recorded`, `no_state`, `state_class_removed` (data
  `{statistic_id}`, `:1099-1135`, `:952-957`); `units_changed` (adds
  `state_unit`, `state_unit_class`, `metadata_unit`,
  `metadata_unit_class`, `supported_unit`, `:975-1003`; `state_unit` is
  the raw attribute and can be any JSON value, `:945`, `:967-969`);
  `mean_type_changed` (two integers, frontend `src/data/recorder.ts:110-117`).
  The frontend sends the type only (`recorder.ts:296-299`).
  `recorder/update_statistics_issues` (`:375-390`) writes repair issues.
- `recorder/statistic_during_period` (`:181-217`): `statistic_id`,
  optional `types` (max, mean, min, change), `units`, one of
  `fixed_period`, `calendar`, `rolling_window` (`util.py:1037-1062`); `{}`
  for an id it holds nothing of (`statistics.py:1877-1885`); the frontend
  sends `fixed_period: {start_time, end_time}` (`recorder.ts:258-294`),
  caller `hui-statistic-card.ts:526`.
- An entity's recorder read declares a `Cutter`
  (`internal/gate/confine.go:150-152`, `:200-207`); `cutStatistics` cuts
  row by row (`internal/catalog/cut.go:82-120`), an aggregate cannot be
  cut after the fact. `internal/gate/whatif.go:132-138` lists the
  recorder reads.

Unverified: whether a non-admin user may subscribe to the compile
events; whether the recorder can be absent on a supported install and how
`hacore` surfaces `unknown_command`; `_get_oldest_sum_statistic`
(`statistics.py:1685`) not read.

## Decisions

- **D1** For `integrations`, `ReadNames` also reads
  `recorder/list_statistic_ids` and adds the source of every external
  statistic that passes the existing check (valid id, stored source equals
  prefix), one helper shared with `readStatisticNames`. Not config-entry
  domains: a rule matches the stored source. The editor offers exactly
  what `TargetStatistic.Integration` can match.
- **D2** `Count` stays entities; a new `Series` (`series`) counts external
  statistics; the picker shows it where above zero. Summing would break
  the contract.
- **D3** A failed recorder read fails the `integrations` kind, as every
  names read does. If the recorder can be absent, that one code is
  tolerated (checked first).
- **D4** The watcher is not extended; ADR 0044 decision 9 stands. By the
  watcher's own rule a new subject's `read` is no opening, and a
  statistic is only new and only read: such a watcher would report
  nothing, or reverse the owner's 2026-12-02 decision for one kind, with
  an hourly poll since Core has no event. ADR 0044's point is closed as
  decided.
- **D5** No metadata tool: Core's metadata answer is field for field what
  the two list tools return.
- **D6** `statistics_validate`, R0, class `read`: `SourceListed` over
  `TargetEntity`, `Shape{Items: "statistics", ID: "statistic_id",
  Registered: true}` as `statistics_list`. The answer rebuilt as
  `[{statistic_id, issues: [...]}]`, the id from the key, never from
  `data.statistic_id`; an unknown type dropped; unit fields strings or
  null; mean types integers. No external variant (Core validates none).
  `recorder/update_statistics_issues` never declared. Stated limit: a
  `no_state` issue of an entity gone from the registry is left out (ADR
  0022 decision 3).
- **D7** The single-statistic read: `statistics_summary` (entity,
  `Recorded: true`) and `external_statistics_summary` (metadata first,
  unknown id refused); one id, `start_time`, optional `end_time`, sent as
  `fixed_period` with all four `types`. Weighs close against "not built,
  `statistics_read` by day or month suffices": the owner's question.
- **D8** If D7: a cutter for the summary fails the call when the id's cut
  lies after the sent `start_time`, naming the time to start from; with a
  cut present `change` is nulled. Amends ADR 0036, so in ADR 0045.

## PR cut

1. **Sources in the editor (D1–D3), D4 recorded.** `internal/resolve/names.go`,
   `internal/panel/names.go`, `web/src/api.ts`, the picker, i18n, ADR 0044,
   CHANGELOG. `TestNamesOfIntegrationsHoldTheSourcesOfExternalStatistics`
   (bites: the line adding the source; the source-equals-prefix
   comparison); `TestServedNamesNeedTheGuardAndSendOnlyListCommands`
   extended with `series` (bite: the `Series` assignment).
2. **`statistics_validate`, ADR 0045 (D5, D6).** New
   `internal/catalog/statistics_validate.go`, catalogue registration,
   `whatif.go`, ADR 0045, ADR 0022 decision 5, docs, CHANGELOG.
   `TestServedStatisticsValidationHoldsOnlyWhatARuleSelects` (bite: the
   subjects' shape); `TestStatisticsValidationRebuildsEveryIssue` (bites:
   the typed decode, the type check, the id from the key).
3. **The summaries (D7, D8)**, only if the owner chooses D7.

## Measurable on the test instance

- P1: import `m45a:energy`; on the release `names?kind=integrations&ids=m45a`
  is `known: false`, on the build `known: true, count: 0, series: 1`;
  unknown again after `recorder/clear_statistics`.
- Validation: an issue on a test sensor (a template sensor's unit
  changed, `units_changed`), raw `recorder/validate_statistics` as the
  reference; the tool under all, under a deny over that entity (absent),
  and a remote client no rule names (refused).
- Summary: on `m45a:energy` against raw `recorder/statistic_during_period`;
  `m45a:gone` refused. The served cut refusal is not performable there.

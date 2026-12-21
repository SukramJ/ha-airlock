# Plan: an owner's rule selects an external statistic (ADR 0022 *Open*)

Fable's plan, 2026-12-21, at ha-airlock `6aa8073`. Not yet spot-checked by
the coordinator. Core was read at `../core` @`357c709e39a`, the frontend at
`../frontend` @`63aba4e08ea`. Core paths are relative to `homeassistant/`.
Nothing was run against an instance: every fact below is read from source,
and what was not read is under *Unverified*.

## The point

ADR 0022, decision 5
(`docs/adr/0022-log-text-and-time-series-leave-rebuilt-and-bounded.md:98-105`)
and *Open* (`:206-207`): an external statistic (`domain:name`, imported
energy, cost or price data) drops out of `statistics_list`
(`internal/catalog/history.go:435-443`) and is refused by name in
`statistics_read` (`:509-512`, and the schema's pattern at `:481`), because
no rule can select it. The question is whether to open it, and by what a
rule selects it.

## Facts

### Core: what an external statistic is (read)

- **The id.** `<domain>:<name>`, both slugs:
  `components/recorder/statistics.py:481-489`. The split is at the first
  colon (`:476-478`). The frontend tells an external statistic by the
  colon alone: `src/data/recorder.ts:446-447`.
- **The source equals the id's domain, at every write Core offers.**
  `async_add_external_statistics` refuses an empty source and one that
  differs from the id's domain (`statistics.py:2908-2914`). The other
  writer, `async_import_statistics`, takes only an entity id and the
  source `recorder` (`:2882-2887`).
- **Nothing changes it afterwards.** A later import updates `mean_type`,
  `has_sum`, `name`, `unit_class`, `unit_of_measurement`, never `source`
  or the id (`components/recorder/table_managers/statistics_meta.py:219-239`).
  A rename of a statistic id is filtered to the source it is called with
  (`statistics_meta.py:393-396`), and its only caller passes the
  recorder's own domain (`statistics.py:1090-1098`) on an entity rename
  (`components/recorder/entity_registry.py:32-34`). So an external id is
  never renamed by Core.
- **The source is declared by the writer, not attested by Core.** Nothing
  checks that the domain is a loaded integration. The WebSocket command
  `recorder/import_statistics` takes any id and source
  (`components/recorder/websocket_api.py:615-671`) and is for
  administrators only (`:615`). The other writers are integration code
  inside Core.
- **No link to anything a rule selects on.** The metadata row holds `id`,
  `statistic_id`, `source`, `unit_of_measurement`, `unit_class`,
  `has_mean`, `has_sum`, `name`, `mean_type`
  (`components/recorder/db_schema.py:758-775`); the typed metadata the
  same (`components/recorder/models/statistics.py:61-73`). No entity,
  device, area, label or config entry. `name` is free text of the writer
  (`websocket_api.py:626`).
- **Who writes them in Core.** `grep -rl async_add_external_statistics
  components/` gives 13 files: the recorder's two and **11 integrations**:
  `anglian_water`, `elvia`, `ista_ecotrend`, `kitchen_sink`, `mill`,
  `opower`, `solaredge`, `srp_energy`, `suez_water`, `tibber`,
  `waterfurnace`. Each passes its own `DOMAIN` as source (for example
  `components/opower/coordinator.py:182-183`,
  `components/tibber/coordinator.py:307-308`).
- **An id can carry an account's number.** `opower`: the utility, the
  meter type and `utility_account_id`
  (`components/opower/coordinator.py:151-165`); `elvia`: the metering
  point id (`components/elvia/importer.py:64`); `suez_water`: the counter
  id (`components/suez_water/coordinator.py:79-83`).
- **Rows are hourly.** An imported row must start at the top of an hour
  (`statistics.py:2849-2853`).
- **The reads.** `recorder/list_statistic_ids` returns per statistic
  `statistic_id`, `display_unit_of_measurement`, `has_mean`, `mean_type`,
  `has_sum`, `name`, `source`, `statistics_unit_of_measurement`,
  `unit_class` (`statistics.py:1156-1174`; command
  `websocket_api.py:343-354`). `recorder/get_statistics_metadata` returns
  the same items for named ids (`websocket_api.py:455-469`).
  `recorder/statistics_during_period` takes any list of strings as
  `statistic_ids` (`websocket_api.py:287-305`). None of the three needs an
  administrator; the administrator-only commands are the writes (`:393`,
  `:472`, `:523`, `:549`, `:615`).
- **Home Assistant has a selector for a statistic**, by id:
  `helpers/selector.py:2161-2170`.
- **A demo source exists.** `kitchen_sink` writes five external
  statistics, `kitchen_sink:temperature_outdoor` among them
  (`components/kitchen_sink/__init__.py:306-370`).

### ha-airlock (@`6aa8073`, read)

- A rule's selector has nine lists (`internal/rules/rules.go:322-334`),
  `integrations` among them, which for an entity is its platform
  (`:504-505`; `docs/adr/0007-*.md:80`). A list that cannot apply to a
  target's kind misses it (`rules.go:435-453`).
- A dashboard and an App are targets no list reaches, so only a rule over
  `all` matches (`rules.go:369-375`, `:475-478`; ADR 0017 decision 2,
  `docs/adr/0017-*.md:89-93`, which names a selector as "a later,
  additive step").
- A tool declares one kind of subject (`Subjects.Of`,
  `internal/catalog/catalog.go:264-270`). Both statistics tools declare
  `rules.TargetEntity` (`history.go:389`, `:468`). `statistics_read` is
  `Recorded` (`:468`): the gate refuses a named id the entity registry
  does not hold and cuts by the lineage record
  (`internal/gate/gate.go:739-760`, `:780-798`).
- A listed read runs where some rule allows the caller the class, then is
  filtered item by item (`gate.go:1191-1200`, `rules.go:658-678`); the
  gate resolves a dashboard's item from its id without a read
  (`internal/gate/filter.go:246-247`, `internal/resolve/resolve.go:641-645`).
- A rule without `clients` opens to the local profile only; its deny
  binds everyone (`rules.go:290-302`; ADR 0023 decision 7,
  `docs/adr/0023-*.md:116-128`).
- A selector's ids are checked only for being non-empty
  (`rules.go:819-831`).

### Inferred, not read

- That an existing rule set with `integrations: [tibber]` exists on any
  installation. The effect of the recommendation on such a rule is stated
  under *Design* whether or not one exists.

### Unverified

- **A stored row whose `source` differs from its id's domain.** Core's
  API cannot write one (above); a row written into the database directly,
  or by a Core version before the check, was not ruled out. The design
  does not rest on it: it compares the two per item and leaves the
  statistic out.
- **What an older binary does with a rule that holds an unknown list.**
  `internal/rulestore/rulestore.go:405` sets `DisallowUnknownFields`; the
  path from there to "every call refused" was not read.
- **Whether `kitchen_sink` is set up on the test instance.** Checked in
  M1 before anything is measured.
- **What custom integrations and import tools use as source.** Not in the
  trees read.

## Options

- **A. Keep closed.** Nothing to build; ADR 0022's bullet stays. The
  data an energy question needs most (the utility's own consumption and
  cost) stays unreadable while the same integration's sensors are
  readable.
- **B. A target of its own, matched by a rule over `all` only** (the
  dashboard pattern). Small and with a precedent. But it answers "how
  could a rule select one" with "none can": to hand a client Tibber's
  series the owner opens everything, and a deny over an integration does
  not close that integration's statistics under an `all` rule.
- **C. A target of its own, matched by `all`, by the existing
  `integrations` list over the statistic's source, and by a new list
  `statistics` of exact ids.** The source is the one value Core records
  about where the series came from, and Home Assistant itself selects a
  statistic by id.
- **D. As C, but a new list `statistic_sources` instead of
  `integrations`.** No existing rule changes its reach. But an owner's
  `deny` over `integrations: [opower]` then leaves `opower:*` open under
  any `all` rule, and one concept (what an integration brought in) gets
  two names.
- **E. Per-id only, through the `entities` list.** Validates today
  (`rules.go:819-831`) and is wrong by name: the engine would match a
  non-entity through a list every other part of the system reads as
  entity ids (`docs/rules.md`, the page's form, `Target.Domain`).
- **F. Through a linked entity or config entry.** Not performable: Core
  records no such link (`db_schema.py:758-775`).

**Recommendation: C.** *Others:* ha-mcp passes statistic ids through
without a decision; Core has no per-statistic permission at all. *Before:*
closed and stated as open; after, an external series is decided like every
other subject: no match denies, strictest wins, the list filtered per
item. *The cut:* the statistic is a target kind of its own, so no entity
selector (domain, device class, area, label) can match it by accident and
the entity tools keep `Recorded` with registry and lineage untouched; the
target is built from the id alone, as a dashboard's is, with no read at
decision time. *Best architecture?* Yes. `integrations` over the source
is preferred to D because it fails to the safe side: the upgrade opens an
integration's series only where the owner already opened that integration
for reading, and an existing deny over the integration closes them too.
The source being self-declared does not weaken it: only an administrator
or code inside Core can write a statistic, and ha-airlock declares none of
the recorder's writes (ADR 0022 decision 5).

## Decisions

| # | Decision | Options | Choice |
|---|---|---|---|
| D1 | Open external statistics | A keep closed; B `all` only; C `all`, `integrations`, `statistics`; D own source list | C: by default (recommendation) |
| D2 | What the source matches | the existing `integrations`; a new `statistic_sources` | `integrations`: by default. The CHANGELOG states that a rule over an integration now also decides that integration's external statistics |
| D3 | **What a remote client gets** | (a) what a rule naming its profile or client selects, by `all`, `integrations` or `statistics`, as for an entity's statistics; (b) only what a rule naming it selects in `statistics` by id, so that the upgrade opens nothing to any remote client; (c) local profile only | **to the owner.** Recommendation (a): one rule model, no second floor, and the same integration's sensors are already the rules' to open remotely (ADR 0023 decision 4). Against it: under (a) a rule that names a remote client over `all` or an integration starts handing out the series on upgrade, ids with account numbers included; ADR 0023 decision 7 was built so that a version "closes and never opens". (b) keeps that sentence true by construction at the price of a profile-dependent match |
| D4 | One tool or two | two new R0 tools, `external_statistics_list` and `external_statistics_read`, declaring `rules.TargetStatistic`; or the two existing tools taking both kinds | two tools: by default. A tool declares one kind (`catalog.go:264-270`); mixing would need a kind per id in the gate and would put ids without registry and lineage behind `Recorded` |
| D5 | The target's source | the id's domain, with the item's `source` compared and the statistic left out on a difference; or `source` alone | the id's domain, compared: by default. What a rule selects on is then in the id the client names, and no stored value is trusted unchecked |
| D6 | A named id Core holds no metadata for | refused by the tool once the rules allowed it, naming the id; or empty rows as Core answers | refused: by default, told only where the rules do not deny (the pattern of `gate.go:739-755`), so a typo is not read as "no data" |
| D7 | Ids and names that carry an account's number | passed as they are; or rewritten | as they are: by default. A rewritten id cannot be named back, and the owner's rule selected it; `docs/rules.md` says what such an id can hold. `name` passes redaction as every result does |
| D8 | Lineage (ADR 0036) | none for a statistic; or a record of first observation | none: by default. A statistic has no registry entry that could be given to another holder, and everything a rule selects on is in the id |
| D9 | The watcher (ADR 0007, step 7) | does not report a newly imported statistic a rule opens; or a poll of the list | not reported: by default, stated as a limit in the ADR and under *Open* |
| D10 | Bounds of the read | those of `statistics_read` without `5minute` (external rows are hourly, `statistics.py:2849-2853`): 20 ids, 2000 rows, `truncated` | by default |
| D11 | Where it is recorded | ADR 0044 (next free after `0043-…`), ADR 0022's *Open* bullet marked closed with its text kept | by default; the number is checked free again before the PR |

Only D3 goes to the owner: it is a security choice for the remote profile
where the options weigh about the same. A new selector list changes the
stored rule format for whoever uses it (see *Open risks*); ADR 0040 did
the same, so it is taken by default and named in the status.

## Design

- **`internal/rules`**: `TargetStatistic` (id the statistic id,
  `Integration` the id's domain). `listMatches` gets its case: `statistics`
  matches the id, `integrations` the `Integration`, every other list
  misses. `Selector` gets `Statistics []string` (`statistics`), which
  misses every other kind. `Target.Domain` stays empty for it.
- **`internal/resolve`**: `Statistic(id)`, from the id alone; an id that
  is not `VALID_STATISTIC_ID`'s shape (`statistics.py:481`) is an error.
- **`internal/gate`**: the two switches over the kind
  (`filter.go:240-254`, `gate.go:1232-1249`) get the case; nothing else.
  For D3 (b), if chosen: one condition where an opening rule is applied
  to a caller of another profile than local.
- **`internal/catalog`**: the two tools of D4. The list is
  `SourceListed`, `Shape{Items: "statistics", ID: "statistic_id"}`, keeps
  only ids with a colon whose `source` equals the id's domain. The read
  is `SourceNamed`, not `Recorded`, no cutter; it sends
  `recorder/get_statistics_metadata` for the named ids, then
  `recorder/statistics_during_period`, and declares both. The existing
  tools do not change; their descriptions name the new ones.
- **Page and words**: the rule form, the rule text and both languages
  know the new list (`web/src/components/airlock-rule-form.ts`,
  `web/src/rules/rule-text.ts`, `web/src/i18n/{en,de}.ts`); the what-if
  view shows the list tool as filtered (`internal/panel/whatif.go:124`
  does so from the declaration).

## Guards

Each through the composition root unless it names a package; the bite
line is the production line removed to see it red.

| Guard | Asserts | Bite line |
|---|---|---|
| `TestServedExternalStatisticsListHoldsOnlyWhatARuleSelects` (`cmd/ha-airlock`) | under a rule over `integrations: [a]`, `a:x` is listed and `b:y` is not; under no rule the list is refused | the `integrations` case for `TargetStatistic` in `listMatches` |
| `TestServedExternalStatisticIsReadOnlyByARuleOverItsIdItsSourceOrAll` (`cmd/ha-airlock`) | one case per selector, and a deny over the integration beats an allow over `all` | the `statistics` case in `listMatches` |
| `TestAnEntitySelectorNeverMatchesAStatistic` (`internal/rules`) | `entities`, `domains`, `device_classes`, `areas`, `labels`, `devices`, `floors`, `entity_categories` each miss a statistic whose id or domain equals the list's id | the `return false` for the other lists of the new case |
| `TestServedExternalStatisticIsClosedToARemoteClientNoRuleNames` (`cmd/ha-airlock`) | a remote client under local-only rules reads none and lists none; with D3 (b), also under a rule naming it over `all` | `rules.go:301`; for (b) the new condition |
| `TestAStatisticWhoseSourceIsNotItsDomainIsLeftOut` (`internal/catalog`) | list and read both | the comparison of D5 |
| `TestStatisticsReadRefusesAnExternalStatisticByName` (exists, `internal/catalog/history_test.go:169`) | the entity tool stays closed to a colon id | unchanged |

The endpoint guards named in `CLAUDE.md`
(`TestServedToolsSendHomeAssistantOnlyWhatTheyDeclare`, `TestMain` of
`internal/catalog`) cover the two tools by the declaration; their run with
the new tools is part of PR 1's acceptance, not a new guard.

## Measurement (test instance; `kitchen_sink` only)

- **M1.** `kitchen_sink` present, its five statistics in
  `recorder/list_statistic_ids` with `source: kitchen_sink`. If absent, it
  is set up (the test instance is free).
- **M2.** An unreleased build (ADR 0043): the list under no rule, under
  `integrations: [kitchen_sink]`, under `statistics: [one id]`; the read
  of an allowed, a denied and an unknown id; the same as a remote client.
  Negative control for each "left out": the same call under a rule over
  `all` returns the item.
- **M3.** `recorder/get_statistics_metadata` for an unknown id: what Core
  answers (read as an empty list from `statistics.py:1113-1129`, not
  measured).

## Docs

`docs/rules.md` (the list of selectors, `:282`, `:413-417`), `docs/tools.md`
regenerated, `CLAUDE.md`'s tool count, `CHANGELOG.md` (Added: the tools
and the list; Changed: what `integrations` now also decides), ADR 0044 with
the three questions, ADR 0022 *Open* closed with a pointer.

## PR cut

1. `rules`, `resolve`, `gate`, `catalog`: the target kind, `all` and
   `integrations`, the two tools, their guards. Security path: the
   coordinating session implements, Fable reads the diff.
2. The `statistics` list: `rules`, the page's form and words, the rule
   text, `docs/rules.md`, its guards. D3 (b), if chosen, goes here.
3. ADR 0044, the measurement's results, ADR 0022 closed, the CHANGELOG
   entries not yet made.

## Open risks

- **A downgrade.** A rule set that holds `statistics` cannot be read by a
  binary before PR 2 (*Unverified* above for what that binary then does).
  The ADR states it; nothing is written into a stored set by the upgrade
  itself.
- **A source nobody attested.** A rule over `integrations: [x]` also
  matches `x:*` written by something else than integration `x`. Only an
  administrator can do that; stated in `docs/rules.md`.
- **Occupancy from hourly consumption.** True of an entity's statistics
  today as well; it is the owner's rules' (ADR 0023 decision 4) and one of
  the reasons D3 is asked.
- **Left open after this slice:** the watcher does not report a statistic
  a rule newly opens (D9); the single-statistic read, validation and
  metadata tools of ADR 0022 decision 5 stay unbuilt.

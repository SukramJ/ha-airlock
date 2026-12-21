# ADR 0044: An external statistic is decided by its source

- **Status:** accepted, 2026-12-21
  ([`notes/external-statistics-plan.md`](../../notes/external-statistics-plan.md))
- **Decided by:** the owner (what a client of the remote profile gets,
  D3); the rest by default, as recommended (`notes/decisions.md`,
  2026-12-21)
- **Closes:** ADR 0022 *Open*, "how a rule could select an external
  statistic"
- **Amends:** ADR 0022 decision 5, "an external statistic drops out,
  because no rule can select it"; ADR 0007, the reach of the selector
  `integrations`

The reference facts were read by Fable at core `357c709e39a`, and the
load-bearing ones again by the coordinator at the same commit. Paths
without a prefix are relative to `homeassistant/`.

## Context

The recorder keeps long-term statistics of entities and of series an
integration writes without an entity: a utility's consumption and cost,
an energy price. Such an *external statistic* has the id
`<source>:<name>`, two slugs (`components/recorder/statistics.py:476-489`;
the frontend tells one apart by the colon alone, `src/data/recorder.ts:446-447`
@`63aba4e08ea`). ADR 0022 decision 5 left them out of `statistics_list`
and refused them by name in `statistics_read`, because no rule could
select one; its *Open* left how a rule could.

What Core records of an external statistic:

- **Its source equals its id's prefix, at every write Core offers.**
  `async_add_external_statistics` refuses an empty source and one that
  differs from the part of the id before the colon
  (`components/recorder/statistics.py:2910-2913`). The other writer,
  `async_import_statistics`, takes only an entity id with the source
  `recorder` (`:2882-2887`). A later import changes the units, the name
  and the mean and sum flags, never the source or the id
  (`components/recorder/table_managers/statistics_meta.py:219-239`).
- **The source is declared, not attested.** The WebSocket command
  `recorder/import_statistics`, for administrators only, passes an
  external id to the same writer and its check of the prefix
  (`components/recorder/websocket_api.py:615-672`); no line read checks
  that the prefix names a loaded integration (`_async_import_statistics`
  was not read: unverified beyond that).
- **Nothing beside it is selectable.** The metadata row holds its id,
  source, units, unit class, mean and sum flags and a free-text name
  (`components/recorder/db_schema.py:758-775`); no entity, device, area,
  label or config entry.
- **Who writes them.** Eleven integrations in Core, each with its own
  domain as source: `anglian_water`, `elvia`, `ista_ecotrend`,
  `kitchen_sink` (the demo), `mill`, `opower`, `solaredge`,
  `srp_energy`, `suez_water`, `tibber`, `waterfurnace`.
- **An id can hold an account's number.** `opower` builds it from the
  utility, the meter type and the utility account id
  (`components/opower/coordinator.py:151-163`); `elvia` from the metering
  point (`components/elvia/importer.py:64`).
- **Rows are hourly.** An imported row must start at the top of an hour
  (`components/recorder/statistics.py:2849-2853`).
- **The reads need no administrator.** `recorder/list_statistic_ids`,
  `recorder/get_statistics_metadata` and
  `recorder/statistics_during_period` answer any user
  (`components/recorder/websocket_api.py:343-355`, `:455-469`,
  `:287-311`); the writes are for administrators.

## Decision

1. **An external statistic is a target of its own**,
   `rules.TargetStatistic`, built from its id alone: the id, and its
   prefix as the integration. Nothing read from a registry enters it, as
   nothing does for a dashboard (ADR 0017).
2. **A rule selects it by *everything* or by `integrations` naming its
   source.** Every other list misses it, also one whose id equals the
   statistic's id, prefix or name. The source is the one thing Core
   records of where the series came from. Reusing `integrations` fails to
   the safe side: a rule over an integration decides the entities it
   brought and the series it imported alike, and a `deny` over it closes
   both.
3. **Two tools of R0, class `read`:** `external_statistics_list`
   (`recorder/list_statistic_ids`, a list filtered item by item) and
   `external_statistics_read` (`recorder/get_statistics_metadata`, then
   `recorder/statistics_during_period`, its ids named). The entity tools
   stay as they are: one tool declares one kind of subject, and an
   entity's read keeps its registry and lineage checks (ADR 0022
   decision 3, ADR 0036).
4. **A series whose stored source is not its id's prefix is left out**,
   from the list and from the read. Core's API cannot write one; a rule
   over that prefix would otherwise decide another integration's series.
5. **An id Core holds nothing of is refused** once the rules allowed it,
   naming the id: Core answers it with no rows
   (`components/recorder/statistics.py:2149-2153`), which reads as a
   series without data. A refusal by the rules comes first and is theirs.
6. **Ids and names pass as they are.** The owner's rule selected the
   series; an id rewritten could not be named back. `docs/rules.md` says
   what an id can hold.
7. **Bounds:** those of `statistics_read` without rows of five minutes:
   20 ids, at most 2000 hours or 2000 days, 2000 rows, `truncated`.
8. **A client of the remote profile** reads an external statistic where
   a rule naming it selects one, by *everything* or by its source, as it
   reads an entity's (ADR 0023 decisions 4 and 7). *The owner's choice*
   (D3), among a match by id only for the remote profile and the local
   profile only.
9. **No lineage and no watcher.** A statistic has no registry entry that
   could pass to another holder, and what a rule selects on is in its id.
   The watcher (ADR 0007, step 7) does not report a statistic a rule
   newly opens.

## Consequences

- **An upgrade opens series.** A rule that allows reading over
  *everything*, or over an integration that imports statistics, opens
  that integration's series on the first start of this version. So does
  such a rule that names a client of the remote profile (decision 8).
  The CHANGELOG states it under *Changed*.
- **A source nobody attested.** A rule over `integrations: [x]` also
  matches a series `x:*` written by something else than the integration
  `x`. Only an administrator, or code inside Home Assistant, can write
  one.
- **What a series tells.** Hourly consumption tells when someone is at
  home, as an entity's statistics do today; it is the owner's rules'.
- **Left open:** the watcher does not report a newly imported statistic
  (decision 9); a selector of one statistic by its id; the
  single-statistic read, the metadata and validation tools of ADR 0022
  decision 5.

## Better than others, better than before, the right cut

- **Others.** ha-mcp sends the ids it is given to
  `recorder/statistics_during_period` without a decision per id
  (`src/ha_mcp/tools/tools_history.py:716-727` @`aab8f38f`); Core has no
  permission per statistic at all.
- **Before.** The series were closed, and the same integration's
  sensors readable; an energy question had no answer for the data it
  needs most. Now an external series is decided like every other
  subject: no match denies, the strictest effect wins, a list is
  filtered item by item.
- **The cut.** A target kind of its own means no entity selector matches
  a series by accident, and the entity tools keep their registry and
  lineage checks. The target is built from the id the client names, so
  what a rule decides on is in the arguments, not read from a store.
- **Is it the best architecture?** Yes. A separate list of sources
  (`statistic_sources`) would leave an integration's series open under a
  rule over *everything* that denies the integration, and give one
  concept two names. A match through a linked entity is not performable:
  Core records no link.

## Guards

- `TestAnEntitySelectorNeverMatchesAStatistic` (`internal/rules`): every
  list but `integrations` misses, the source matches. Bite: the
  `integrations` case of `TargetStatistic` returning `true` and `false`.
- `TestServedExternalStatisticsListHoldsOnlyWhatARuleSelects`,
  `TestServedExternalStatisticIsReadOnlyByARuleOverItsSourceOrAll`
  (`cmd/ha-airlock`): by source, by *everything*, a deny over the source
  beating *everything*, an unknown id refused after the rules. Bite: the
  same case returning `false`; the refusal of an id Core does not hold.
- `TestServedExternalStatisticIsClosedToARemoteClientNoRuleNames`
  (`cmd/ha-airlock`). Bite: `Clients.applies` (`internal/rules/rules.go`),
  by which only a rule naming a remote client opens to it, returning
  `true`.
- `TestAStatisticWhoseSourceIsNotItsDomainIsLeftOut` (`internal/catalog`).
  Bite: the comparison of decision 4.
- `TestStatisticsReadRefusesAnExternalStatisticByName` (unchanged): the
  entity tool stays closed to a colon id.

## Measured

Not yet: on the test instance with `kitchen_sink`'s series, on an
unreleased build (ADR 0043).

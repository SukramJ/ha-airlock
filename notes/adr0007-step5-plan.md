# ADR 0007 step 5 — reads filtered by the rules: plan

Draft by Fable (2026-11-29).

## The owner's decisions (2026-11-29, each the recommended option)

1. A denied id in `states_get` goes into `missing`.
2. `logbook_events` stays a whole list under `Unfiltered`.
3. References to a denied area, label or floor inside an allowed item stay, and the ADR says so.
4. The client learns about filtering from a fixed sentence in the tool descriptions, not from a flag per call.
5. The snapshot is read fresh on every call; a cache waits for step 7.
6. The audit record holds the count of omitted items and the deciding rules, not the omitted ids.
7. The gate applies the limit after the filter.
Core is cited at `../core` @78677c03648.

## R0 tools and their filter

| Tool | Item subject | Filter |
|---|---|---|
| `entities_list` | entity | by `entity_id`; the limit moves into the gate, because today it cuts before the filter (`internal/catalog/entities.go:111-114`) |
| `states_get` | entity | by `entity_id`; a denied id goes into `missing` |
| `<helper>_list` | entity, or none for an empty id (`helpers.go:713,716`) | by `entity_id`; an empty id is kept only where `rules.Unfiltered` allows it |
| `area_list`, `label_list`, `floor_list` | area / label / floor | by id key (`registries.go:373-397`, `:616-645`) |
| `logbook_events` | not one entity each (`logbook/processor.py:404-417`, `:508-509`, `:537-546`) | the whole list under `Unfiltered` |
| `system_log_list`, `repairs_list_issues`, `config_entries_list`, `trace_list` | free text / none | none (`diagnose`) |

## Design

- `Tool.Result catalog.Shape` holds `Items`, `ID`, `Flags`, `Limit`, `Absent`, `NoID` and `Whole`. Every listed tool must declare it; the catalogue test refuses one that does not.
- The order is Execution → **Filter** → Redaction → Audit. The filter sits between `tool.Handler` and `finish` (`internal/gate/gate.go:323-329`).
- Each item gets `rules.Decide` over its own target, and anything that is not allow is left out.
- One snapshot is read per call and never cached: `resolve.Read`, plus `config/entity_registry/get_entries` for the result's ids (`components/config/entity_registry.py:150-174`), plus `get_states` for unregistered ids.
- `states_get`: `missing` = sorted union of the handler's `missing` and the denied ids. A denied entity then looks exactly like one that does not exist.
- The gate applies the limit after the filter, because `truncated` would otherwise leak a denied entity.
- Audit: `Omitted int` (omitempty) plus the deciding rule ids. The client is not told the count.
- Fail closed: a result outside its declared shape is withheld as `shape_mismatch`, and a snapshot read error is refused as `unresolved`.

## Guards (bite line in brackets)

- catalog `TestEveryListedToolDeclaresItsResultShape` [a tool's `Result:`]
- catalog `TestListedResultsMatchTheirDeclaredShape` [the `Items`/`ID` value]
- gate `TestDeniedSubjectIsAbsentFromEveryList` [the filter call]
- gate `TestDeniedStateReadsLikeAMissingOne` [the merge into `Absent`]
- gate `TestLimitIsAppliedAfterTheFilter` [the gate's cut]
- gate `TestResultOutsideItsShapeIsWithheld` [the mismatch return]
- gate `TestOmissionsAreCountedInTheAuditRecord` [`entry.Omitted = n`]
- gate `TestHelperWithoutEntityNeedsAnUnfilteredRead` [the `NoID` branch]
- gate `TestLogbookRunsOnlyWhereNothingIsLeftOut` [`Unfiltered` in the `Whole` branch]
- gate `TestListIsWithheldWhenTheRegistriesCannotBeRead` [the snapshot error]
- resolve `TestSnapshotResolvesLikeEntity` [the device/area chain]
- cmd `TestServedListLeavesOutWhatARuleDenies` [the filter call; its control is the same call with the rule disabled]

## Slices

- **A**, no behaviour change: `catalog.Shape`, the declarations and the catalogue tests.
- **B**, no behaviour change: `resolve.Snapshot` and its tests.
- **C**, ships: `internal/gate/filter.go`, the gate, the audit record, the limit moved out of `entities.go`, the cmd test, the descriptions, the ADR amendment, CHANGELOG and `config.yaml` 0.12.0-dev.

## Measure on the instance

1. The owner denies read for one named entity and one area.
2. `entities_list` and `area_list` lack them.
3. `states_get` with that entity and an invented id lists both in `missing`.
4. `logbook_events` is refused.
5. The audit record carries `omitted`.

Negative control: disable the rule, and the entity is back with `omitted` absent. Also compare `duration_ms` of `entities_list` before and after, and count the entities without a registry entry (ADR *Unverified*).

## Unverified

- Decision 3's premise has been read: an `areas`/`floors`/`labels` list matches an entity through its placement (`internal/rules/rules.go:279-330`). An allowed item can still name the id of a denied area or label.
- ha-mcp's access model: its source is not on this machine.

# A list call without a rule allowing read is refused: plan

This is Fable's draft from 2026-11-29. It is the gate slice that `notes/handover.md` asks for. It goes in before step 6, or beside it.

## The owner's decisions (2026-11-29, each the recommended option)

1. A list call is refused (`deny`) when no enabled rule allows read for the caller. When such a rule exists, the list is filtered as it is today. The test looks only at the rules, never at data.
2. `states_get` is refused too. Every listed read follows one rule, and the refusal does not depend on the ids. While the call runs, denied ids and missing ids still look the same.
3. Example: an allow-read rule exists, but a deny for `all` closes everything. The list comes back empty and the decision is `filtered`. The call is not refused. There is one predicate, and the record names the rule that denies.

## Predicate

`rules.Readable(set, c, class) Decision` goes beside `Unfiltered` (`internal/rules/rules.go:470`).

A rule counts when all of these hold:

- `r.Enabled`
- `r.Clients.applies(c)` (`rules.go:152`)
- `slices.Contains(r.Classes, class)`, where `class` is the tool's own class
- `class.bound(r.Effect) == Allow` (`rules.go:124`). An `ask` on read is bound to deny (`rules.go:109-110`).

The rule's subject and exceptions are not looked at. A rule for one area counts: whether it matches anything is a question about data.

- If at least one rule counts, the result is `Decision{Effect: Allow, Deciding: ids}`.
- If none counts, the result is `Decision{Effect: Deny, NoMatch: true}`.

**Which tools.** Every tool that is `SourceListed` and not `Whole`. All of them are class `read`:

- `entities_list`
- `states_get`
- the helper lists
- `area_list`, `label_list`, `floor_list`

**Unchanged.**

- `logbook_events` is `Whole` (`internal/catalog/diagnostics.go:142`) and keeps `Unfiltered` (`internal/gate/gate.go:502-503`).
- The diagnose lists are `SourceNone` and are already decided over `all` (`gate.go:422-423`).

## Where the check goes

In `listVerdict` (`internal/gate/gate.go:501`), the branch for lists that are not `Whole` (`gate.go:505`) allows the call unconditionally today. It now returns `judged(rules.Readable(...), nil)` when that decision denies.

- `decide` calls `listVerdict` at `gate.go:421`. That is before the handler (`gate.go:323`) and before the filter reads the registries, so nothing is read from Home Assistant.
- The audit record gets `decision: deny` and `result: refused: no rule allows it`. It carries no `omitted`.
- The client gets the usual sentence, "the owner's rules do not allow this call" (`gate.go:514`).

## Tests first

**Rules.** `TestReadableNeedsAnEnabledAllowForTheCallerAndClass` is a table test with these rows:

- an empty set
- allow all
- allow one area, with an exception
- a disabled rule
- another client
- another profile
- class `diagnose` only
- `deny` only
- allow plus a deny for `all`: this one counts

**Gate reproducer.** `TestListWithoutARuleAllowingReadIsRefused` in `internal/gate/filter_test.go`.

- It runs over every catalogue tool that is `SourceListed` and not `Whole`.
- It asserts:
  - `Output == nil`
  - `decision == "deny"` and `result == "refused: no rule allows it"`
  - no `omitted`
  - no call to Home Assistant
- Today it fails with `filtered`.

**Further gate cases.**

- Allow only for another client or another profile: refused.
- A disabled allow: refused.
- Only a deny: refused.
- Allow for one area: the call runs and the result is `filtered` with `omitted > 0`.
- The same allow plus a deny for `all`: empty and `filtered`.
- `logbook_events` with an allow for one area: still refused, and nothing is read.

**Bite.** Put back the unconditional allow in `listVerdict`. The reproducer must go red with its message.

**End to end.** `TestServedListIsRefusedWithoutARuleAllowingRead` in `cmd/ha-airlock/lists_test.go`.

- Start with `setRules` (`serve_test.go:960`) and only a deny, without the `readEverything` that `startRegistryServer` prepends (`registries_test.go:27`).
- Assert `isError`, `"decision":"deny"` in the audit, and no call to `config/entity_registry/list`.
- Negative control: the same call with `readEverything`.

## Text

- **ADR 0007** "A read over many entities" (`:146`): add a sub-bullet on the predicate. The monotonicity sentence (`:137-138`) gets a clause: an added allow turns a refusal into a list, possibly an empty one.
- **Comments**: `listVerdict` (`gate.go:497-500`) and `internal/catalog/catalog.go:125`.
- **docs**:
  - `docs/rules.md:88-96`: a refusal now means "no rule allows reading", and an empty list means "everything is denied, or nothing is there".
  - `docs/audit-log.md:26-27`: `deny` can now appear for a list.
- **CHANGELOG** `### Changed`, and `config.yaml` goes to minor `0.13.0-dev`.
- `FilteredNote` stays, so `docs/tools.md` does not change.
- **Hand-over**: replace the lesson "Without an allowing rule every read comes back empty".

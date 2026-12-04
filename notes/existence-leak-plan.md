# 0.45.1-dev — a refusal by the rules comes first: `forwards`, `own_app` and an unplaceable move behind the rules; two lows

Plan and fact note for one PR (`fix/existence-leak`, 0.45.1-dev, test-first), in the form of `notes/adr0011-plan.md`. Read by Fable on 2026-12-04 at this repository `4d79a48`. No Home Assistant source was read for it: the change moves the order of checks this repository already makes and adds no Home Assistant fact.

Nothing was run, no instance was touched, no guard was observed. Every "leaks" below is read from the code, not measured; the guards of §6 measure it (red before the change). Everything not read is under *Unverified*.

## 1. What is there (read)

### The decision chain today

`Gate.decide` (`internal/gate/gate.go:510-571`) and `Decide` (`:638-689`), for a tool that names its subjects:

1. `appUnknown` (`:513`, `:576-582`): a call other than a read while the App's slug is empty → `own_app_unknown`.
2. arguments (`:543-556`) → `invalid_arguments`; registries unreadable (`:557-558`) → `unresolved`.
3. per named id, in `Decide`'s loop: `locate` fails → `unresolved` (`:643-646`); control of an entity that forwards → **`forwards`** (`:655-658`); control or configuration of an entity on the App's device → **`own_app`**, or `own_app_unknown` where `OwnApp` errs (`:664-673`).
4. the rules (`:676`).
5. `unregistered`, only where the rules did not deny (`:684-687`, since 0.45.0-dev).

Steps 1–3 answer before the rules are asked. The client is told a different sentence for each: `forwards` "ha-airlock does not control groups …" (`:657`), `own_app` "ha-airlock does not control or change its own App" (`:672`), `unresolved` "what this call is about could not be read …" (`:741`), the rules "the owner's rules do not allow this call" (`:724`).

### The leaks

- **L-a `forwards`.** A client with no rule over `switch.x` calls `switch_turn_on`: the answer says whether `switch.x` is a group, a template, a `switch_as_x` or a generic thermostat/hygrostat (`internal/resolve/resolve.go:319-331`), and so that it exists. An id that does not exist gets the rules' sentence.
- **L-b `own_app`.** The same for an entity on the App's device (`resolve.go:400-412`), for `control` and every `configure` class that names an entity.
- **L-c an unplaceable move (found while reading; not in the hand-over).** `entity_update` declares `Places: placeArea` (`internal/catalog/registries.go:769`). The gate's resolver places the entity twice (`gate.go:559-566`); the second placement fails for an entity without a registry entry (`resolve.go:173-175`) and for an area the registry does not hold (`resolve.go:244-247`), and `Decide` answers `unresolved` before the rules (`gate.go:644-646`). A client with no `configure:entity` rule that sends an `area_id` learns: with any area id, whether an entity id has a registry entry; with a registered entity id, whether an area id exists.
- **L-d an absent area as the subject (found while reading; out of this PR, §9 decision 2).** `AreaPlaced` fails with "there is no area …" (`resolve.go:375`) for the named subject itself → `unresolved` before the rules: a client with no rule over areas learns which area ids exist. Only the error line was read, not the tools that reach it.

### `own_app_unknown` leaks nothing about an id

`OwnApp` errs in exactly one case, `r.app == ""` (`resolve.go:401-403`); the target is not read before it. So `own_app_unknown` is a function of the server's state, the same for every id, existing or not. The stop at `gate.go:668` is reachable only where `appUnknown` did not run first: `judgeNamed` (`content.go:347`) calls `Decide` directly; the tool path (`gate.go:513`) and `DecideEntity` (`:590`) stop earlier.

### The consumers, each read

| Consumer | What it reads of a verdict | After the change |
| --- | --- | --- |
| tool path, `gate.go:382-385`, `:496-503` | `Decision`, `Refusal`, `Message` → audit record and client | under no rule: `deny` / "no rule allows it" instead of `forwards` / `own_app`; under allow or ask: unchanged |
| in-force cell, `internal/panel/inforce.go:69-76`; `DecideClass`, `gate/opened.go:66-74` | `Stop` = `Decision` where it differs from the effect | a group or the App's entity under no rule shows `deny`, `no_match`; under an allowing rule `Stop` as today. `cmd/ha-airlock/inforce_test.go:157-164` (both under `allow`) stays green |
| what-if, `internal/panel/whatif.go:113-114` | the same | the same. `cmd/ha-airlock/whatif_test.go:110-117` (both under `allow`), `internal/gate/whatif_test.go:127` (unverified which rule; see *Unverified*) |
| list filter, `gate/filter.go:84-116`, `itemDecision` `gate.go:609-613` | the rules only; `forwards` and `own_app` are never asked for a read | none. A list hides neither groups nor the App's entities: reading the App is "decided like anything else" (`docs/rules.md:180`). No order to leak |
| content, `gate/content.go:322-355` | `Decide` per entity; the client is told `entityRefused` (`content.go:89`, `:266`) for every reason alike | client: nothing changes, and nothing leaked before (one sentence for `deny`, `forwards`, `own_app`, `unregistered`, `lock_minimum`, `unknown_entity`). Audit and the written card: an entity that forwards under no rule is recorded as `deny`. `scenes_test.go:191-193`, `scripts_test.go:212-213`, `automations_test.go:271-275` expect the stop codes; whether their rules allow those entities is unverified — if one turns red it is a wrong expectation of the old order, corrected to `deny` with a second case under an allowing rule |
| written card, `gate/written.go:427-434` | `DecideEntity` for `configure:<kind>` of the object; `flag` with the decision | a scene, script or automation is never the App's entity and `forwards` is control only: none |
| watch, `gate/opened.go:100-110`, `internal/watch/store.go:44-45` | effects only (`Before`, `Now`); `Held.Forwards`, `Held.OwnApp` feed `Decide` | none: a stop is `Deny` in either order. `gate/opened_test.go:50` compares effects |
| audit | `decision`, `result` | the reason of a refusal under no rule becomes the rules'. The arguments are in the record (`gate.go:390`, `entry.Arguments`), so the owner still reads which id was tried |

## 2. `own_app_unknown` stays before the rules

Decided here, not put to the owner: both stops (`gate.go:576-582` and `:667-669`) stay where they are.

- **It leaks nothing** (§1): the answer is the same for every id. Moving it would hide nothing about an entity.
- **Fail closed must be loud.** A server that cannot draw the App's boundary is half-wired (`CLAUDE.md`, *A half-wired server fails closed*). Behind the rules, a client without a rule would read "the rules do not allow" and the audit `deny`, on a server that would refuse everything else too; the owner would learn of the defect only at the first allowed call.
- **Its guard keeps its meaning**: `TestTheOwnAppIsNeverControlledOrChanged` (`gate/registry_test.go:354-377`), `written_test.go:158`.

What it does tell every client is that the server's App slug is missing: a fact about ha-airlock, not about the owner's Home Assistant.

## 3. The cut

**One rule, stated once in `Decide`'s comment:** what Home Assistant holds about a named subject is told only where the rules would let the call go on. A refusal by the rules is theirs, whatever the subject is or whether it exists. What does not depend on the subject stays in front: kill switch, rate limit, broken rules, the App's slug, the arguments, a registry that cannot be read.

**The chain after the change**, for a tool that names its subjects:

```
Auth → halted → rate limit → rules_broken → unknown_tool / undeclared_change
  → own_app_unknown (slug empty; the same for every id)
  → invalid_arguments → unresolved (registries or the subject itself unreadable)
  → the rules over every place ──deny──▶ refused by the rules
  → where they allow or ask, the first of, per id in the arguments' order:
        unresolved (the move cannot be placed) · forwards · own_app
     then unregistered
  → ask: approval (R1) · every change: plan, approval (R2) → execution → redaction → audit
```

The set of calls that run is unchanged: a call ran only if no stop fired **and** the rules did not deny; it still does. Only the reason of a refusal that both would give changes. "ha-airlock's own App is opened by no rule" (ADR 0007, *What no rule opens*, `docs/adr/0007-…md:238-244`) holds as written.

### Changes

1. `internal/gate/gate.go:638-689`, `Decide`. The loop no longer returns at `:656` and `:671`; it notes the first such stop in a local `held *Verdict` and goes on. `:668` (`own_app_unknown`) and `:645` (the subject itself unreadable) still return at once. After `:676`: `if v.Effect == rules.Deny { return v }`, then `held`, then `unregistered` (order kept: ADR 0011 decision 6, "a group … keeps its more exact `forwards`"). The condition at `:684` loses its `v.Effect != rules.Deny`, which the line above now carries for all three.
2. L-c: the resolver says when only the move failed. `gate.go:559-566`: where the second `target` call fails, return `now` and the error wrapped in an unexported `*unplaced`; `Decide` at `:644`: `errors.As(err, &unplaced)` → append `before`, note `unreadable(err)` as `held`, continue. A failure of the first placement returns as today. `Resolver`'s comment (`:625-630`) states the contract.
3. Comments that say "before the rules" for these stops: `gate.go:478-480`, `:484`, `:631-637`, `content.go:228-232` (the order sentence), `internal/panel/inforce.go:57-58`, `internal/gate/whatif.go:28`, `web/src/api.ts:38`, `web/src/components/cell.ts:55`, `web/src/i18n/en.ts:468`. The web edits are comments only; `make web-check` shows whether the bundle moves (expected: not).
4. No change in `internal/resolve`, `internal/rules`, `internal/watch`, `internal/panel` code, the catalogue, the page's texts.

Security path (`internal/gate`): implemented in the coordinating session, Fable reads the diff before merge.

## 4. The lows

| Low | Code | Failure path | Size | Verdict |
| --- | --- | --- | --- | --- |
| CheckForget has no `late` short-circuit | `gate/forget.go:81-94`; each `forgetGone` opens its own timeout (`:120`); model: `gate/undocheck.go:89-104` | Home Assistant stops answering after `CheckUndo`: the list of changes waits one timeout per gone object (`panel/changes.go:340-341`) instead of one | ~10 lines: `CheckForget` opens the timeout, passes it to `forgetGone`, sets `late` as `CheckUndo` does; the rest are not offered | **in** |
| Undo and Forget not serialised | `gate.go:1134-1196` (`UndoReport`), `forget.go:42-74`; the journal's `writing` is set by `Record` only (`changes.go:228`) | Undo of an older state has read the object as left (`gate.go:1146`); the object is deleted in Home Assistant; a second administrator's Forget reads it gone and marks (`forget.go:63-67`); the undo's write lands (`gate.go:1171`) and may create the object again, whose changes are forgotten, so the written card no longer reads it; `MarkUndone` then fails as forgotten (`:1188`). Needs two clicks and a delete inside one undo | one `sync.Mutex` in `Gate` taken by `UndoReport` and `Forget` (~6 lines); held across Home Assistant I/O up to one timeout, which is the point | **in**, with the stop condition of §6 G4 |
| journal marked before the success audit | `forget.go:67-73`, `gate.go:1188-1196` | the audit append fails after the journal mark: the change is undone or forgotten without a record; the caller gets the error | not small: the other order writes a record of what may not have happened into an append-only log. The sound answer is an intent record before and an outcome record after, for undo, forget, take-back and the write alike | **out**: ADR-shaped, own slice; same order as ADR 0006's write on purpose |
| an unconfirmed deletion that landed stays pinned | `changes.go:467` (kept), `:379` and `forget.go:105` (a deletion is not forgettable) | the delete's answer is lost, the object is gone: the change and the older changes of its object are never cut and never forgettable | not small: for a deletion "gone" is the undo's "as left", not `ErrGone` (`forget.go:122-126`), so Forget needs a second test, a second offer on the page, and gives up the undo of the deletion | **out**: own PR with its own guard; it fails toward keeping, nothing runs unseen |

## 5. Measurement on the test instance

After the merge and the App update on `172.18.4.36` (free to use), through the MCP tools, client `m10`:

1. Rules: read everything, nothing else. `switch_turn_on` on a demo group / a config-flow `generic_thermostat` twin, on the App's own switch, and on `switch.does_not_exist`: three refusals, one sentence, audit `deny` three times.
2. Negative control: add a rule that allows control of the three ids. Now `forwards`, `own_app`, and for the missing id `unregistered`: the stops still bite.
3. L-c: no `configure:entity` rule; `entity_update` with `area_id` on a registered entity with an area that does not exist, on a YAML entity, on a missing id: one sentence. With an asking rule: `unresolved`.
4. Control before the update, on 0.45.0-dev: step 1 gives three different sentences. Without it step 1 measures nothing.

### Measured (2026-12-04, test instance, client `m10`)

Targets: `switch.m10_group` (a switch group over the demo's
`switch.decorative_lights`, created by config flow for the measurement and
removed after it), `switch.ha_airlock` (the App's own switch),
`switch.does_not_exist`; for L-c `switch.decorative_lights` (registered),
`lock.front_door` (demo, no registry entry), the area `m10_nowhere` (absent)
and `wohnzimmer` (present). Rules `d7dde984…` (read and diagnose only)
unless stated.

| Step | Version | Calls | Client | Audit `decision` |
| --- | --- | --- | --- | --- |
| 4, control | 0.45.0-dev | `switch_turn_on` group / App / missing | three sentences: "does not control groups …", "does not control or change its own App", "the owner's rules do not allow this call" | `forwards`, `own_app`, `deny` (seq 92–94) |
| 4, control L-c | 0.45.0-dev | `entity_update` registered + `m10_nowhere` / YAML + `wohnzimmer` / missing + `wohnzimmer`; registered + `wohnzimmer` | "could not be read …" three times; the rules' sentence once | `unresolved` ×3, `deny` (seq 95–98) |
| 1 + 3 | 0.45.1-dev | the same seven calls | the rules' sentence seven times | `deny` ×7 (seq 100–106) |
| 2 + 3b, negative control | 0.45.1-dev | `control` allowed for the three switches; `configure:entity` asked for the three L-c entities (rules `c5e6d64c…`) | "does not control groups …", "… its own App", "… that Home Assistant's entity registry does not hold"; "could not be read …" ×3 | `forwards`, `own_app`, `unregistered`, `unresolved` ×3 (seq 108–113) |

What would have shown the change absent: step 1 on 0.45.1-dev giving the
sentences of the 0.45.0-dev row; it gave the rules' sentence. What would
have shown the stops gone: step 2 running a call or waiting for an
approval; every call was refused by its stop, no approval was opened, the
journal of changes stayed empty and `switch.decorative_lights` kept no
area. Rules restored to `d7dde984…`, the group's config entry deleted.

Not measured: the page's cells (in-force, what-if) for these ids; low 1
(an area id probeable under a rule that covers the present place) is L-d's.

## 6. Guards

Each is accepted by its bite proof. All red before the change except G3's control half.

| | Test | Asserts | Bite line |
| --- | --- | --- | --- |
| G1 | `TestOnlyEntitiesARuleSelectsAreControlled` (`gate/gate_test.go:1057`), extended: besides `light.cellar` and `light.unknown`, a group, a registered template entity and an entity on the App's device, none under a rule | every refusal carries the same message; every record is `deny` / "refused: no rule allows it"; nothing waits, nothing is sent | the `return v` on `Deny` before `held` in `Decide` (removed: the group answers `forwards`) |
| G2 | new, same file: `TestAMoveThatCannotBePlacedIsRefusedByTheRulesFirst` — `entity_set`/`entity_update` with an area on an unregistered id and with a missing area on a registered id, no configure rule; then under an asking rule | no rule: the rules' sentence and `deny`, equal to a missing id; asking rule: `unresolved`, nothing waits | the `errors.As(…unplaced)` branch in `Decide` |
| G3 | existing, unchanged, must stay green: `TestAGroupIsNotControlled` (`registry_test.go:384`), `TestTheOwnAppIsNeverControlledOrChanged` (`:334`), `TestTheAppsOwnSwitchIsNotControlledWhateverTheRules` (`cmd/ha-airlock/serve_test.go:1127`), `inforce_test.go:157-164`, `whatif_test.go:110-117` | the stops still fire under an allowing rule, through the composition root | already proven; re-run the bite of one: drop the `held` return, `TestAGroupIsNotControlled` red |
| G4 | new, `cmd/ha-airlock/forget_test.go`: `TestServedUndoAndForgetOfOneObjectDoNotInterleave` — the stand-in holds the undo's write until a read by Forget arrives or 200 ms pass | no read of Forget lies between the undo's read and its write; the object ends undone or not forgotten, never both | `g.admin.Lock()` in `Forget` |
| G5 | new, `gate`: `TestCheckForgetAsksNothingMoreOnceHomeAssistantIsLate` — two gone objects, a stand-in that never answers | the stand-in is asked for the first only; both not offered | the `late` `continue` in `CheckForget` |

G4's stop condition: if the stand-in (`internal/hacore/hacoretest`) has no way to hold one command and adding it costs more than a small hook, the Undo/Forget low moves out of this PR and is said so. G2 goes through the gate fixture; one case of G1 and G2 each also through `cmd/ha-airlock` (wiring is pinned at the composition root), beside `unregistered_test.go`.

## 7. CHANGELOG, version, docs, ADR

- `config.yaml:8`: `0.45.1-dev`.
- `CHANGELOG.md`, `[Unreleased]` → *Fixed*: a refusal no longer tells a client without a rule that an entity is a group, a template or ha-airlock's own, nor whether an entity or area of a move exists; the list of changes waits once where Home Assistant does not answer; undo and forget of one object no longer interleave.
- `docs/rules.md`: `:180-188` add, as `:192-194` has it for `unregistered`: "Where the rules refuse anyway, the refusal is theirs." `:231` "the check that refused it before the rules" → two groups: before the rules (`halted`, `rate_limited`, `rules_broken`, `own_app_unknown`), and where the rules would let the call go on (`own_app`, `forwards`, `unregistered`). `:249-250` the same split for the cell's `Stop`.
- `docs/audit-log.md:78-79`: unchanged (names only stops that stay in front); read once against the new text of `rules.md`.
- **ADR 0007** (`docs/adr/0007-…md:236-249`, *What no rule opens*): one added sentence under "ha-airlock itself", dated: the refusal names the App only where a rule would let the call go on; where the rules refuse, the refusal is theirs (0.45.1-dev, guard G1). The decision does not move; `:438` is a measurement and is not edited. **ADR 0011** decision 6 (`:138-152`) already states the principle; add "since 0.45.1-dev `forwards` and `own_app` follow it". No new ADR: no decision is new, one already taken is applied to its siblings.
- `docs/tools.md`: not regenerated, the catalogue does not change.
- `notes/handover.md`: rewritten at the end, with L-d and the two lows that stay out.

## 8. Cut and touch points

Commits, each green:

1. `test(gate)`: G1 extended, G2 — red.
2. `fix(gate)`: `Decide` and the resolver (§3, 1–2) — green; bite proofs G1, G2, G3.
3. `fix(gate)`: `CheckForget` late (G5, test first); the Undo/Forget mutex (G4, test first).
4. `docs`: comments, `docs/rules.md`, the two ADR sentences, `CHANGELOG.md`, `config.yaml`.

All of 1–3 is `internal/gate` and `cmd/ha-airlock` tests: the coordinating session's own work, no agent. `make ci` once at the end.

## 9. Open decisions for the owner

1. **L-c, the unplaceable move: in this PR?**
   - *Recommended:* in. It is the same leak through the same function, closed by the same `held` and proven by the same kind of guard; a guard that says "a refusal does not tell what exists" beside a known way to ask is a guard that overstates. About ten lines.
   - Out, own PR: keeps this PR at exactly what the wizard named.
2. **L-d, an absent area as the subject: now or next?**
   - *Recommended:* next, after a read of the area tools. Closing it means deciding an area Home Assistant does not hold by its id alone, as an unknown entity already is — right, but a new statement about what the rules see, and only one error line of it was read.
   - Now: complete in one PR, on an unread path.
3. **The Undo/Forget mutex: in this PR?**
   - *Recommended:* in, with G4's stop condition. One lock at the two places an administrator writes to one object is the smallest shape that is complete; a per-object lock buys nothing at two clicks.
   - Out with the other two lows: the PR stays a pure change of order.

**Decided by the owner (wizard, 2026-12-04), all as recommended:** L-c (the
unplaceable move, `entity_update` with `area_id`) is in this PR; L-d (an
absent area as the subject) is the next cut, after a read of the area tools;
the Undo/Forget mutex is in this PR, with G4's stop condition.

## 10. Better than others, better than before, the right cut

- **Better than the comparison targets.** ha-mcp and Core's own API answer every caller that holds a token with what exists; ha-airlock already refused to, for an entity (ADR 0011). After this PR that holds for every per-subject stop of a named call, not for one of four. (ha-mcp was not re-read for this plan: the sentence rests on `CONCEPT.md` §8.)
- **Better than before.** Before, the order of checks was an accident of when each was written, and the newest (`unregistered`) was the only one that asked the rules first. After, there is one stated rule — subject-dependent stops behind the rules, server-dependent ones in front — and a reader can place the next stop without asking.
- **The right cut.** `own_app_unknown` stays in front because it says nothing about a subject and must be loud. The stops stay in `Decide`, so the tools, content, the cells, the what-if and the watch move together and cannot diverge. The page keeps showing a stop exactly where a rule would otherwise let the call go on, which is where the owner needs the reason. What is not done: the rules engine does not learn the stops (they are facts about Home Assistant, not policy), and lists stay untouched because a read never asked them.
- **Is it the best architecture?** For L-a to L-c, yes. It is not complete: L-d remains, and timing was not looked at (a refusal by the rules for a missing id costs a state read, `resolve.go:176-180`; a registered one does not).

## Unverified

- Nothing was run; every leak is read, none measured. G1 and G2 red before the change is the first measurement.
- Which rules select `light.g`, `switch.ha_airlock_running` in `scenes_test.go:191-193`, `scripts_test.go:212-213`, `automations_test.go:271-275`, and the rule set of `gate/whatif_test.go:127` (`changeRules()`): not read. They decide whether those expectations stay.
- L-d: `AreaPlaced` beyond its error line, and which tools name an area as subject.
- That the undo's write creates a deleted object again in Core (the failure path of the Undo/Forget low): inferred from the low's wording, not read in Core or in the catalogue's `Apply`.
- Whether `hacoretest` can hold one command (G4), and whether the page's request context bounds `CheckForget` already.
- The exact line ranges of the web comments; `web/` was read by grep only.
- Timing as a channel: not examined.

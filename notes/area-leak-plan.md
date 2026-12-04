# 0.45.2-dev — an area Home Assistant does not hold is decided by its id alone: L-d and low 1

Plan and fact note for one PR (`fix/area-leak`, 0.45.2-dev, test-first), in the form of `notes/existence-leak-plan.md`. Read by Fable on 2026-12-04 at this repository `aee0368`; Home Assistant Core at `640ddbbc619` for one fact (§1, the present area).

Nothing was run, no instance was touched, no guard was observed. Every "leaks" below is read from the code; the guards of §5 measure it (red before the change). Everything not read is under *Unverified*.

## 1. What is there (read)

### How an unknown entity is decided today (the model)

- `EntityPlaced` (`internal/resolve/resolve.go:167-185`): Core answers `not_found` → the states are read (`:176-180`) → `unregistered` (`:189-192`) returns `Target{Kind: TargetEntity, ID, DeviceClass}`, no error.
- The rules see that target: only `all`, `entities`, `domains` and `device_classes` match it (`internal/rules/rules.go:321-331`; ADR 0007 `:96-101`).
- Whether the entity exists is never an error in front of the rules. Where the rules let the call go on, a later stop tells it: `unregistered` for control (`gate.go`, end of `Decide`), the plan's error for a change.
- `unknown_entity` itself is a content code only (`internal/gate/content.go:346`), told to the client as `entityRefused` like every other reason. It is not part of this path.

### An area today

- `AreaPlaced` (`resolve.go:370-383`): an empty id is a creation; an id the registry holds gets its floor and labels (`:377`), then the placement's floor (`:379-381`); an id it does not hold is `fmt.Errorf("there is no area %s")` with the zero target (`:375`). No I/O: `r.areas` was read by `Read` (`:93`).
- The rules match an area target by `areas` (its id), `floors` (its floor, if any) and `labels` (`rules.go:301-309`). A target with only an id is matched by `all` and by an `areas` list naming it. Floors and labels are already resolved by id alone (`resolve.go:386-389`).
- **Which tools name an area as subject: one.** `area_update` (`internal/catalog/registries.go:524-528`: `SourceNamed`, `Of: r.target` = `TargetArea` `:103`, `Places: placeFloor`). The others:
  - `area_create` is `SourceCreated` (`:415`, resolved by `resolve.NewArea`, never reads the registry).
  - `area_list` is `SourceListed` (`:381`).
  - `label_update` names a label (id alone).
  - There is no area deletion (`deletions.go:162` is entities only).
- An area as the destination: `entity_update` (`registries.go:769`, `Places: placeArea`) → `registered` (`resolve.go:236-250`) → `:244-247` "the area … is not in the area registry".

### The leaks

- **L-d.** `area_update` under no `configure:area` rule: the gate's resolver (`gate.go:566-576`) calls `target` → `AreaPlaced` → a plain error → `Decide` returns `unreadable(err)` at once (`gate.go:~684`). The client reads "could not be read …" for an absent id and the rules' sentence for a present one.
- **Low 1.** `entity_update` with `area_id`, under a rule that covers the entity where it is:
  - destination present and not covered → `moved` is decided → `deny`;
  - destination absent → the second placement fails → `&unplaced{err}` (`gate.go:573`) → the rules decide over `now` alone → allow/ask → the held `unresolved`.
  - The absent destination is never shown to the rules; that is the defect.
- **Low 2 (hand-over, same lines).** `gate.go:572-574` wraps every error of the second placement as `unplaced`, a transport error included.

### What stays a hard stop in front, and why

`resolve.go:244-247` also fires where the entity's *present* area (its own or its device's) is missing from the area list. Core clears the area id of every device and entity when an area is deleted (`homeassistant/helpers/area_registry.py:324-340` @640ddbbc619), but it does not check a stored `area_id` on load (`helpers/entity_registry.py:2512`, `helpers/device_registry.py:4579`), so an entry can point at an area the registry does not hold (corrected 2026-12-04 by Fable's read of the `async_clear_area_id` bodies; this plan first said it could not). Either way the present area is not something a client chooses by id. It stays an error before the rules: a present place with less in it could slip past a floor or label rule (`resolve.go:8-11`).

### The consumers, each checked for the area case

| Consumer | Area case | After |
| --- | --- | --- |
| tool path, `gate.go:566-576` | the only caller with `Of != TargetEntity` and the only one with a placement | changed (§3) |
| list filter, `gate/filter.go:189-209` (`snapshot.Area`) | an `area_list` item whose area is gone between the two reads | unchanged: `NotHeld` is an error, `unresolvedItems` as today |
| content `content.go:348`, written card `written.go:427`, `DecideClass` `opened.go:71` | entity resolvers, no placement | not re-read further; unaffected (`registered` returns `NotHeld` only with `p.Area` set) |
| in-force, what-if, watch | decide entities only (`grep TargetArea` in `internal/panel`, `internal/watch`: none) | unaffected |
| audit | `decision` of the absent area under no rule | `unresolved` → `deny`; the id stays in `entry.Arguments` |

## 2. The cut

**The statement (new, for ADR 0007):** an area id the area registry does not hold is, to the rules, an area with nothing but its id, as an entity without a registry entry is an entity with nothing but its id and device class. `all` and an `areas` list that names it match; `floors` and `labels` do not. As a destination, the entity is placed in it by the id: no floor, no area labels.

**Unchanged:** the rule of the last cut. Subject-dependent stops sit behind the rules, server-dependent ones in front. Where the rules do not deny, the absent area stops the call as `unresolved`, as today. The set of calls that run is unchanged.

```
… → invalid_arguments → unresolved (registries unreadable; the subject or its present place unreadable; any read error)
  → the rules over every place, an absent area by its id ──deny──▶ refused by the rules
  → held, in the arguments' order: unresolved (area not held · entity without entry cannot be placed) · forwards · own_app
  → unregistered → plan …
```

## 3. Changes

1. **`internal/resolve/resolve.go`: one typed error.** `type NotHeld struct{…}`, `Error()`. Contract in its comment: Home Assistant does not hold what the call names; the target returned with it is what the rules can still decide on, the zero target where there is none; a caller that does not know it treats it as any error and refuses.
   - `AreaPlaced` `:373-376`: absent → build `t` with the id and the placement's floor, return `t, &NotHeld{"there is no area …"}`.
   - `registered` `:243-247`: absent **and** `p.Area != nil && *p.Area == areaID` → `t.Area = areaID`, finish the labels, return `t, &NotHeld{…}`. Otherwise the plain error as today.
   - `EntityPlaced` `:173-175`: the same sentence as `&NotHeld{}` with the zero target (nothing new to decide: no selector over a place matches an entity without an entry).
   - Package comment `:8-11` gains the exception in one sentence.
   - `Area`, `Snapshot.Area`: signatures and "error for an absent area" unchanged (`resolve_test.go:211`, `snapshot_test.go:117` stay).
2. **`internal/gate/gate.go:566-576`, the resolver closure.**
   - A first placement that is `NotHeld` keeps `now`; any other error returns at once.
   - With a placement, the second is computed too: `NotHeld` with a target → `&moved` and the error; `NotHeld` without a target → `nil` and the error.
   - Any other error is returned bare, so `Decide` answers `unresolved` in front. This closes low 2.
3. **`Decide` (`gate.go:~682`).** `errors.As(err, *resolve.NotHeld)` instead of `*unplaced`; type `unplaced` (`:645-650`) is deleted. The loop already appends `before` and `moved` beside a held error. Comments: `Resolver` (`:634-643`) and `Decide` (`:652-667`).
4. **No change** in `internal/rules`, the catalogue, the panel, the web, the texts or the codes.

Security path: implemented in the coordinating session; Fable reads the diff before merge.

**Timing.** Nothing is added. The absent area costs no read (the area list is read by `Read` either way), and both placements of an entity make the same two `config/entity_registry/get` calls whether the area exists or not. The older channel (a missing entity costs `get_states`, `resolve.go:176-180`) stays, named and not solved.

**What is not closed, by the stated rule.** A client whose rule lets the call go on learns that the area is absent. A deny rule over a floor tells such a client that an area lies on it. Both are answers of or behind the rules.

## 4. Measurement on the test instance (172.18.4.36, client `m10`)

Preparation (free to use): put `switch.decorative_lights` into `wohnzimmer`; make sure a second area exists (`m10_other`, created and removed after); `m10_nowhere` absent.

1. **Control, 0.45.1-dev, rules read-only (`d7dde984…`).** `area_update` `wohnzimmer` / `m10_nowhere`. Expected: the rules' sentence / "could not be read …"; audit `deny` / `unresolved`.
2. **Control, low 1, 0.45.1-dev.** Rule: `configure:entity` asks over `areas: [wohnzimmer]`. `entity_update` to `m10_other` / `m10_nowhere`. Expected: `deny` / `unresolved`.
3. **0.45.2-dev, the same four calls.** One sentence, `deny` four times.
4. **Negative control, 0.45.2-dev.**
   - `configure:area` asks over `areas: [m10_nowhere]` → `unresolved`.
   - `configure:entity` asks over `domains: [switch]`, move to `m10_nowhere` → `unresolved`.
   - `area_update` `wohnzimmer` under an asking rule → an approval opens (the stop does not over-fire); it is declined.
   - Nothing parked for the first two; the journal stays empty.

What would show the change absent: step 3 giving step 1's and step 2's two sentences. What would show the stop gone: step 4 opening an approval for `m10_nowhere`. Rules, the area and the entity's area are restored afterwards.

### Measured (2026-12-04, test instance, client `m10`)

Preparation: Core refuses an own area for `switch.decorative_lights` (no name of its own, `invalid_info`), so its demo device was put into `wohnzimmer`; `m10_other` created.

| Step | Version, rules | Calls | Answer, audit (seq) |
| --- | --- | --- | --- |
| 1 | 0.45.1-dev, read only | `area_update` `wohnzimmer` / `m10_nowhere` | rules' sentence, `deny` (116) / "could not be read …", `unresolved` (117) |
| 2 | 0.45.1-dev, `configure:entity` asked over `areas: [wohnzimmer]` | `entity_update` to `m10_other` / `m10_nowhere` | `deny` (119) / `unresolved` (120) |
| 3 | 0.45.2-dev, same rules | the four calls | one sentence, the rules', `deny` four times (122–125) |
| 4 | 0.45.2-dev, `configure:area` asked over `areas: [m10_nowhere, wohnzimmer]`, `configure:entity` asked over `domains: [switch]` | `area_update` `m10_nowhere`; move to `m10_nowhere`; `area_update` `wohnzimmer` | `unresolved` (127), `unresolved` (128), no approval; `ask` by `m10-area` (129), approval declined (130) |

The change is present (step 3 is not steps 1 and 2), the stop is kept (step 4 opened no approval for `m10_nowhere`) and does not over-fire (it opened one for `wohnzimmer`). Journal empty. Audit chain verified to seq 130. Restored: device area null, `m10_other` deleted, rules `d7dde984…`.

## 5. Guards

Each is accepted by its bite proof. G1 to G5 are red before the change.

| | Test | Asserts | Bite line |
| --- | --- | --- | --- |
| G1 | new, `gate/registry_test.go`: `TestAnAreaThatDoesNotExistIsRefusedByTheRulesFirst` | `area_set` on `nowhere` under no area rule: the message and record of `kitchen` (`deny`, "no rule allows it"). Under the floor rule, with and without `floor: ground`: `deny`. Under allow-all plus a deny over `areas: [nowhere]`: `deny` with that rule's id. Under an asking `areas: [nowhere]`: `unresolved`, nothing waits. | the `NotHeld` branch of the closure's first placement (removed: `unresolved`); returning `t` in `AreaPlaced`'s absent branch (zero target: the deny case answers `unresolved`) |
| G2 | new, same file: `TestAMoveIntoAnAreaThatDoesNotExistIsDecidedAsIntoOneNoRuleCovers` | rule covers `light.cellar` by `areas: [cellar]`: the move to `kitchen` and to `nowhere` give the same message, `deny`. Rule by domain: `nowhere` → `unresolved`, nothing waits. Domain rule plus a deny over `areas: [nowhere]`: `deny`. | `return now, &moved, err` in the closure (with `nil`: `unresolved`); `t.Area = areaID` in `registered`'s absent branch |
| G3 | new, `resolve/resolve_test.go`: `TestAnAreaTheRegistryDoesNotHoldResolvesByItsIdAlone` | `AreaPlaced` and `EntityPlaced` give the id-alone target and `NotHeld`. An entry whose own area is missing, with no placement: an error that is **not** `NotHeld`. | the condition `p.Area != nil && *p.Area == areaID` |
| G4 | new, gate: `TestAMoveWhoseSecondReadFailsIsUnresolvedBeforeTheRules` (low 2) | the second `config/entity_registry/get` fails with a transport error, no rule: `unresolved`, not `deny` | the closure's bare `return now, nil, err` for an error that is not `NotHeld` |
| G5 | new, `cmd/ha-airlock/registries_test.go`: `TestServedRefusalByTheRulesDoesNotTellWhichAreasExist` (pattern of `unregistered_test.go:73`) | through `startServer`, rules read-only: `area_update` `kitchen` / `ghost` in the same words, `deny`. With `configure:entity` over `areas: [kitchen]`: `entity_update` to `den` / `ghost` in the same words, `deny`. With `areas: [ghost]` asked: `unresolved`, nothing parked, no `…/update` sent. | as G1 and G2, through the composition root |
| G6 | existing, stay green: `TestAMoveThatCannotBePlacedIsRefusedByTheRulesFirst`, `TestAnAreaIsDecidedOnItsFloorBeforeAndAfter`, `resolve_test.go:211`, `snapshot_test.go:117`, `registries_test.go:229-232` | the older stops and the fail-closed `Area` | re-bite one: the `held` return in `Decide` |

G4's stop condition: if the gate fixture cannot fail one command on its second call without more than a small hook, low 2 stays closed by the code and its guard is named missing in the hand-over.

## 6. CHANGELOG, version, docs, ADR

- `config.yaml:8`: `0.45.2-dev`. Patch: a refusal's reason changes; no tool and no behaviour of an allowed call does.
- `CHANGELOG.md`, `[Unreleased]` → *Fixed*: a refusal by the rules no longer tells which area ids exist, for `area_update` and for the destination of `entity_update`; a read error while placing a move is `unresolved` before the rules.
- `docs/rules.md`:
  - `:150-154`: add "An area id Home Assistant does not hold is decided by its id alone: only *everything* and an area selector naming it match."
  - `:236-237`: "`unresolved` for an area that does not exist, as subject or destination".
  - `:241`: add "an area that does not exist" to what is refused alike.
- **ADR 0007** (`docs/adr/0007-…md:96-110`): a dated paragraph after "A registry object as subject" (decision 1 below).
- `docs/audit-log.md`: read once against the new text. `docs/tools.md`: not regenerated.
- `notes/handover.md`: L-d, low 1 and low 2 closed; lows 3 and 4 and the two outs stay.

## 7. Commits, each green

1. `test(resolve,gate)`: G1 to G5, red.
2. `fix(resolve)`: `NotHeld`, the three sites; G3 green.
3. `fix(gate)`: the closure and `Decide`, `unplaced` removed; G1, G2, G4, G5 green; bite proofs.
4. `docs`: comments, `rules.md`, ADR 0007, `CHANGELOG.md`, `config.yaml`.

`make ci` once at the end. No agent: `internal/resolve`, `internal/gate` and `cmd/ha-airlock` tests are the coordinating session's.

## 8. Open decisions for the owner

1. **Where the new statement is written.**
   - *Recommended:* a dated paragraph in ADR 0007 beside "Entities without a registry entry". The decision "selectors match what the registries hold" does not move; the paragraph says what an id without an entry is to them, exactly as the ADR already does for entities.
   - A new ADR 0012: one statement in two records.
2. **Low 2 in this PR?**
   - *Recommended:* in. The typed error is the cut; holding only `NotHeld` is what makes it exact, and a read error belongs in front by the stated rule.
   - Out: the closure would keep wrapping every error, a seam kept on purpose.
3. **The code where the rules let the call go on.**
   - *Recommended:* keep `unresolved`. It is already documented (`rules.md:236`), and the audit reason names the area.
   - A new `unknown_area`: more exact on the page, but a new code, two texts, and a behaviour change beyond a fix (minor bump).

## 9. Better than others, better than before, the right cut

- **Better than the comparison targets.** Core and ha-mcp answer any token holder with which areas exist. After this cut, ha-airlock tells an area's absence only to a client whose rule reaches that id. (ha-mcp was not re-read; this rests on `CONCEPT.md` §8.)
- **Better than before.** The absent area was the last named subject that stopped in front of the rules, and `unplaced` was a gate-side guess at what an error meant. Now the package that reads the registries says what is not held, with a type, and the gate holds exactly that.
- **The right cut.**
  - The id-alone target is built where every other target is built (`resolve`), not in the gate and not in the rules engine.
  - It travels with an error, so every caller that does not know it still refuses: fail closed by construction. The alternative (no error plus a `HasArea` on `gate.Registry`) would rely on each caller to ask.
  - The present place stays a hard stop.
  - `Decide` stays the one place the order is stated.
- **Is it the best architecture?** For areas, yes. Not complete: an unregistered entity's move is still decided over its present place only (no place selector can match it, so nothing differs), and timing for a missing entity remains.

## Unverified

- Nothing was run; G1 to G5 red before the change is the first measurement.
- Whether a test in `cmd/ha-airlock` or `internal/gate` expects `unresolved` for an absent area under no rule. Only `registry_test.go:411-441` and `registries_test.go:220-236` were read.
- Whether the gate fixture (`registries(t, …)`) or `provisiontest` can fail only the second `config/entity_registry/get` (G4).
- ~~That Core never leaves an entity or device pointing at a deleted area~~ — read 2026-12-04: deletion clears (`device_registry.py:4901-4912`, `entity_registry.py:2773-2780`), load does not check (see §1). The cut is unchanged.
- Exact line numbers in `gate.go` after `:566` (`Decide`'s loop, `unreadable`): read by `sed` range, not pinned.
- `docs/audit-log.md` and the web texts for `unresolved`: not read.
- The test instance's areas beyond `wohnzimmer`; whether `switch.decorative_lights` can be given an area there without side effects on other measurements.
- Timing as a channel: named, not examined.

**Decided by the owner (wizard, 2026-12-04), all as recommended:** the
statement goes into ADR 0007 as a dated paragraph; low 2 is in this PR;
an absent area under a rule that lets the call go on stays `unresolved`
(patch, 0.45.2-dev).

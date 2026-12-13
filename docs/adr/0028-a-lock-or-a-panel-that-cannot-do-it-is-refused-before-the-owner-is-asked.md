# ADR 0028 — A lock or a panel that cannot do it is refused before the owner is asked

Status: accepted, 2026-12-13 (0.81.1-dev; content services slice,
[`notes/content-services-plan.md`](../../notes/content-services-plan.md)
§4, PR 2). Supersedes the sentence of ADR 0024, decision 1, that a lock
that cannot be opened and a panel without the arm mode are Core's to
refuse. The reference facts were read by Fable for the plan at core
`7cabde12812` and the lines below checked again at that commit; paths
without a prefix are relative to `homeassistant/`.

## Context

`lock.open` and the four arm services each require a feature of the
entity: `LockEntityFeature.OPEN` (`components/lock/services.py:30`), and
`ARM_HOME`, `ARM_AWAY`, `ARM_NIGHT`, `ARM_VACATION`
(`components/alarm_control_panel/services.py:37`, `:43`, `:49`, `:55`).
Their values are 1 (`components/lock/const.py:39-42`) and 1, 2, 4 and 32
(`components/alarm_control_panel/const.py:52-60`). Core runs such a
service only on an entity whose `supported_features` holds the feature;
an entity named in the call that lacks it, or states None, raises
`ServiceNotSupported` (`helpers/service.py:779-789`). An entity writes
the attribute `supported_features` into its state only where it is not
None (`helpers/entity.py:1212-1213`).

Every call of these five tools waits for the owner: a lock and a panel
are under the lock minimum (ADR 0024, decision 2). The gate read no
feature, so the owner was asked to approve a call Core then refused.
Measured on the test instance with 0.78.0-dev (ADR 0024, *Measured*):
`lock_open` on a lock without `open` asked *Unlatch
lock.wohnzimmer_wandthermostat_wz: the door opens*, a sentence about a
door that lock cannot open, and Core refused the approved call.

## Decision

1. **The five tools read the entity's features** (plan D8). `lock_open`
   and `alarm_control_panel_alarm_arm_home`, `_away`, `_night`,
   `_vacation` declare the feature their service requires
   (`catalog.Tool.Requires`) and read the fact `Features`: the decided
   entity's `supported_features`, from its state, at every call, through
   the gate's own connection, as every fact (ADR 0011). The other
   control tools read none: they do not always wait, and Core's refusal
   comes at once. Locking, unlocking and disarming require no feature.
2. **What is read.** An absent attribute or `null` is Core's None: 0,
   which no required feature is in. An entity with no state, or an
   attribute that is not a whole number, is not read: `unresolved`,
   nothing waits, as for every fact that cannot be read.
3. **The refusal comes after the verdict and before the approval**
   (plan D10). A call whose entity lacks the feature is refused with
   the decision `unsupported` and a fixed sentence: the rules that let
   it in are recorded, nothing is parked and nothing is sent. The check
   runs only once the rules allowed or asked: a client the rules deny or
   do not match, and a client of the remote profile (ADR 0023), is
   refused as before and learns nothing of the entity's features.
   **The limit:** a client under `ask` learns one bit of the entity
   before the owner approved, which Core's refusal would tell it after;
   the same limit as ADR 0025, decision 3.
4. **The approval is bound to the features as read.** The binding of
   the approval holds `supported_features`; the repeat reads them again,
   so a feature gone between the approval and the repeat refuses the
   repeat, and an approval given under other features is not used.
5. **The page says it.** The decision `unsupported` is named on the
   page in English and German, in the audit log, the rules in force and
   the what-if, which runs the same preflight.

### Guards

- `TestServedLockOrPanelWithoutTheFeatureIsRefusedBeforeItAsks`,
  `TestServedFeatureRefusalTellsNothingToAClientTheRulesRefuse`,
  `TestServedLockWhoseFeaturesCannotBeReadIsNotAskedFor`
  (`cmd/ha-airlock`).
- `TestRequiredFeaturesAreCores` (`internal/catalog`).

Each bit when its line was changed: the check in the gate removed (the
call without the feature waited), the check moved before the verdict
(a denied and a remote client were told `unsupported`), the read made
lenient (text and no state read as 0, `unsupported` instead of
`unresolved`), and a feature's value changed.

## Consequences

- The owner is no longer asked to approve `lock_open` on a lock that
  cannot be opened, nor an arm mode a panel lacks.
- These five tools fail with `unresolved` where Home Assistant holds no
  state of the entity; before, the call waited and Core refused it.
- A lock or a panel with the feature is unchanged: the call waits, and
  runs once approved.
- Not changed: a script that calls these services (ADR 0026, ADR 0027)
  still waits and Core refuses a call it cannot run; a run reads no
  feature of its members.

## Better than others, better than before, the right cut

**Better than the comparison targets.** ha-mcp is not on this machine;
the comparison is not performable here. Home Assistant's own frontend
offers a lock's *Open* only where the entity states the feature
(`src/dialogs/more-info/controls/more-info-lock.ts:112` at frontend
`b92b7af8ab0`), and offers only the arm modes whose feature the panel
states (`src/data/alarm_control_panel.ts:74-89`, `:104-107`); a service call from
elsewhere is refused by Core.
ha-airlock now refuses it where the frontend would not offer it, before
it costs the owner a decision.

**Better than before.** An approval asked for a call Core refuses is a
decision the owner makes for nothing, and `lock_open`'s sentence stated
a consequence that could not happen. Both are gone; what is asked is
what Core would run.

**The right cut.** One fact read by the gate, a declaration per tool,
held to Core's values by a guard; the check stands in the one place
every call passes, after the rules and before the approval, so it adds
nothing a refused client could learn. Reading features for every
control tool would need a set of facts per tool and gain little where
no approval is asked; reading them for the members of a run would
need a fact per member, as `select_source` would (ADR 0027).

**Is it the best architecture?** Yes, with two stated limits. The one
of decision 3: a client the rules let in learns whether the entity has
the feature before the owner decides, as it would learn it from Core
after. And the state is not always the entity: a `customize:` entry of
the owner's YAML overwrites the state's attributes after
`supported_features` is written (`helpers/entity.py:1321-1327`), while
Core tests the entity's own property (`helpers/service.py:781-785`).
A customization that removes the bit makes ha-airlock refuse a call Core
would run (it fails closed); one that adds it leaves the call asked for
and refused by Core, as before this record.

## Measured

On the test instance with 0.81.1-dev served, 2026-12-13 (Core
2026.12.0; a rule `m28-locks` for every local client allowing `control`
on the two MQTT locks below and `script.m27_unlock`; the four base
rules restored at the end):

- **Without the feature, refused before it asks.** `lock_open` on
  `lock.wohnzimmer_wandthermostat_wz` (`supported_features` 0) answered
  *the entity does not state the feature this service needs in Home
  Assistant, so the call was not made*; no approval was parked, the
  record reads `unsupported` by `m28-locks`, the lock stayed `locked`.
  Before this record the same call parked an approval and Core refused
  it once approved (ADR 0024, *Measured*, 0.78.0-dev).
- **With the feature, asked as before (the control).** `lock_open` on
  `lock.hausanschlussraum_turschloss_ne` (`supported_features` 1)
  waited, *Unlatch lock.hausanschlussraum_turschloss_ne: the door
  opens*, the record bound to `supported_features=1`; approved and
  repeated, `lock.open` was sent and the state turned `unlocked`.
  `lock_lock`, approved, returned it to `locked`.
- **The page.** The audit log in German names the refusal *die Entität
  nennt die Funktion nicht, die der Dienst braucht, Home Assistant
  würde ihn ablehnen* (headless).

Not performable here: an arm mode a panel lacks. Every alarm panel on
the test instance states 63, all four arm modes; the guards hold the
arm tools.

The facts of a refusal, with 0.81.3-dev served, 2026-12-13 (rule
`m30-ctrl` allowing `control` on both locks): `lock_open` on
`lock.wohnzimmer_wandthermostat_wz` refused `unsupported`, the record's
`facts` `supported_features=0`, nothing parked. The control:
`lock_open` on `lock.hausanschlussraum_turschloss_ne` waited, its record
`supported_features=1`, and was denied; the lock stayed `locked`. With
0.81.1-dev the record of the refusal held no fact.

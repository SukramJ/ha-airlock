# ADR 0024 — A lock and an alarm panel are controlled with an approval and without a code from the client

Status: accepted, 2026-12-12. The fourth kind of control tool in the form
ADR 0009 sets (*What every kind's record states*), and the first of the
R1 breadth slice ([`notes/r1-breadth-plan.md`](../../notes/r1-breadth-plan.md)
§4, PR 1; 0.77.0-dev). It brings the tools to the two kinds the lock
minimum of ADR 0007 has named since it was written. The reference facts
were read by Fable at these commits; paths without a prefix are relative
to `homeassistant/`:

- Core `7cabde12812`;
- frontend `b92b7af8ab0`;
- this repository `5afab0f`.

## Context

`CONCEPT.md` §4 promises R1 in the local profile "lock, alarm, garage
door with approval". Covers and gas valves came with ADR 0010; locks and
alarm panels had no tool, although the lock minimum
(`internal/rules/rules.go`, `Guarded`) and the remote floor of ADR 0023
(decision 9) name them. Two things are new against ADR 0010.

- **A code.** Every service of both kinds takes an optional `code`
  (`components/lock/services.py:9-31`,
  `components/alarm_control_panel/services.py:18-68`). Where the client
  gives none, Core adds the default code the owner stored with the
  entity, an option of its registry entry
  (`components/lock/entity.py:63-83`, `:229-245`;
  `components/alarm_control_panel/entity.py:63-75`, `:229-240`), set
  through `config/entity_registry/update` with `options_domain`
  (`components/config/entity_registry.py:219-220`, `:298-300`). A lock
  keeps a default code only where it has a `code_format` the code
  matches (`components/lock/entity.py:239-243`), and refuses a call
  whose code does not match its `code_format` (`:70-80`); a panel that
  needs a code to arm refuses arming without one
  (`components/alarm_control_panel/entity.py:96-103`); disarming passes
  what it has to the integration (`:106-109`), which decides.
- **A leak served today.** The gate records the arguments of every call,
  refused ones included, after `redact.JSON` without exact keys, and no
  credential key took `code`: `{"entity_id": "light.x", "code": "1234"}`
  sent to any tool was refused and left `1234` in the audit log.
  Reproduced red through the composition root before the fix
  (`TestACodeInTheArgumentsNeverReachesTheAuditLog`).

## Decision

1. **Services and fields.**

   | Tool | Core | Sentence (English / German) |
   | --- | --- | --- |
   | `lock_lock` | `components/lock/services.py:23-25` | "Lock lock.x" / "lock.x verriegeln" |
   | `lock_unlock` | `:20-22` | "Unlock lock.x" / "lock.x entriegeln" |
   | `lock_open` | `:26-31`, feature `OPEN` (`components/lock/const.py:39-42`) | "Unlatch lock.x: the door opens" / "lock.x öffnen: die Tür geht auf" |
   | `alarm_control_panel_alarm_disarm` | `components/alarm_control_panel/services.py:28-32` | "Disarm alarm_control_panel.x" / "alarm_control_panel.x unscharf schalten" |
   | `…_alarm_arm_home`, `_away`, `_night`, `_vacation` | `:33-56`, each by its feature | "Arm alarm_control_panel.x: home" / "alarm_control_panel.x scharf schalten: zu Hause", and *away* / *abwesend*, *night* / *Nacht*, *vacation* / *Urlaub* |

   Each takes the entity and nothing else. A lock that cannot be opened,
   and a panel without the arm mode, are Core's to refuse
   (`helpers/service.py`, `ServiceNotSupported`, as ADR 0010 has it).

2. **Every call waits, every remote call is refused.** All eight are
   decided per entity by the lock minimum as built: an `allow` for
   `control` is raised to `ask` (`rules.Decide`), so locking and arming
   wait like unlocking and disarming; a client of the remote profile is
   refused them all (`remote_profile`, ADR 0023 decision 9). Opening the
   securing direction to remote clients would reopen that record and is
   the owner's decision, not this one's (plan D11). A rule that denies
   still denies; there is no class of its own for `open`: its sentence
   says that the door opens.

3. **No code from the client.** No tool takes a `code`, at any depth of
   its schema (`reservedFields` in `internal/catalog/control.go`, held by
   `TestNoToolTakesACode`). The owner stores the default code in Home
   Assistant, in the entity's settings; Core adds it. A code in the
   arguments would be in the model's context, in the approval and in the
   input of its hash. Where a lock's `code_format` is not met, or a panel
   needs a code to arm and none is stored, Core refuses, and the client
   reads Home Assistant's refusal code; disarming without a code is the
   integration's to answer (unverified per integration: `ifttt`'s panel
   returns without an error, `components/ifttt/alarm_control_panel.py:137-138`). This
   diverges from the frontend, which asks for a code where none is stored
   (`src/data/lock.ts:91-113`, `src/data/alarm_control_panel.ts:125-140`
   at `b92b7af8ab0`): ha-airlock never asks. No tool of ha-airlock sets
   the default code: `entity_update` writes name, icon and area only.

   **And whatever a client sends is redacted where it is kept.** The
   arguments the gate records, in the audit log and on a waiting
   approval, lose the values of the keys `code`, `pin`, `pin_code`,
   `alarm_code`, `user_code`, `usercode`, `access_code` and `passcode`,
   compared whole and in lower case, at any depth (`redact.CodeKeys`).
   Whole names and arguments only: a part would take `zip_code`, and in
   a result `code` is the code of Core's error. Arguments that are not a
   JSON object, as an object encoded once more as a string, are recorded
   as that fact only, since their keys are no keys to the redaction.
   **The limit:** configuration a client writes (R2) is shown to the
   owner and stored as it would stand in Home Assistant; a `code` in a
   script's service data is redacted from the audit log, but stands in
   the approval's difference, in the journal of changes and in Home
   Assistant once approved. A script that names a lock or a panel is
   refused anyway (ADR 0008). `default_code` joins the credential keys
   (`redact.sensitiveKeys`): removed as any part of a key name, in
   arguments and in results alike, so that a registry entry's options
   never leave with it.

4. **Not offered.** `alarm_trigger` sounds the alarm
   (`components/alarm_control_panel/services.py:63-68`);
   `alarm_arm_custom_bypass` (`:57-62`) arms in a mode whose meaning is
   the integration's, which the sentence could not say. `lock` and
   `alarm_control_panel` have no toggle. Each is addable on this record
   only with a sentence that says what it does.

5. **Forwarding.** Fable's sweep of the 53 `lock.py` and 47
   `alarm_control_panel.py` platforms found three integrations whose
   entity acts on other entities, all on the gate's forwarding list
   already (`internal/resolve/resolve.go`, `forwardingIntegrations`); no
   entry is added:
   - `group`: a lock group holds a `GenericGroup`
     (`components/group/lock.py:102-116`), whose call Core expands to the
     members (`helpers/group.py:191-206`, called from
     `helpers/target.py:292-295`);
   - `switch_as_x`: a switch shown as a lock switches it
     (`components/switch_as_x/lock.py:48`, `:59`);
   - `template`: a lock or a panel that runs the owner's actions
     (`components/template/lock.py:250`, `:269`, `:288`;
     `components/template/alarm_control_panel.py:212`).

   Not forwarding entities, so not listed: `ifttt`'s panel calls its
   own webhook service (`components/ifttt/alarm_control_panel.py:166`),
   `manual_mqtt` publishes to MQTT, and an integration's own group (MQTT,
   ZHA) is not expanded by Core, which expands a `GenericGroup` only
   (`helpers/group.py:191-192`); and a near-miss key name (`codes`,
   `door_code`) is kept, as any key the lists do not name. The sweep is a grep, with ADR 0010's
   limits: forwarding through a library, MQTT or a custom integration is
   not found, and an entity without a registry entry is refused
   (`unregistered`, ADR 0011).

6. **The measurement** runs on the test instance (`CLAUDE.md`) with
   Core's demo entities (plan §5, steps 1–3): locks, one of which can be
   opened (`components/demo/lock.py:22-25`), and a panel with the code
   `1234` that needs it to arm (`components/demo/alarm_control_panel.py:21-29`).
   Its result is entered under *Measured* below.

### Guards

- `TestACodeInTheArgumentsNeverReachesTheAuditLog`: a control tool's
  call with `code`, an unknown tool's with a nested `pin` and
  `Default_Code`, one with `user_code`, and one whose arguments are an
  object encoded once more as a string leave no value in the audit log;
  the entities and a `zip_code` beside them are kept (the control). Red
  before the fix; bites: the code keys out of `redactedArguments`, and
  its refusal of what is not an object.
- `TestServedLockAndAlarmToolsWaitUnderARuleThatAllows`: each of the
  eight waits under `allow`, sends nothing, is shown in its sentence,
  and after the approval sends its one service on the one entity without
  service data. Bite: the raise in `rules.Decide`.
- `TestServedRemoteClientIsRefusedLockAndAlarm`: each of the eight is
  refused a remote client under a rule naming it, nothing waits; the
  local client waits (the control). Bite: the guarded case of the
  gate's remote floor.
- `TestServedLockOnAForwardingEntityIsRefused`: a lock and a panel of
  `group`, `switch_as_x` and `template` are refused `forwards`; one of
  `demo` waits (the control). Bite: `switch_as_x` out of the list.
- `TestNoToolTakesACode` (`internal/catalog`): no schema of any tool has
  a property `code`, `default_code` or `pin`. Bite: a `code` field given
  to `lock_unlock`.
- `TestEveryFormIsSaidInEnglishAndGerman` (`internal/phrase`) and the
  catalogue's control cases.

## Consequences

- The promise of `CONCEPT.md` §4 for locks and alarm panels is kept: the
  owner approves every call on the page, whatever a rule allows.
- A code is never in the model's context, the approval or the audit log.
  An owner whose lock or panel needs a code stores it in Home Assistant
  first, or the call is refused by Home Assistant.
- A code a client sends anyway as an argument is gone from the audit log
  and the approval page, also for a call refused before the rules; in
  configuration a client writes it stays where the configuration goes
  (decision 3, *the limit*).

## Better than others, better than before, the right cut

**Better than the comparison targets.** ha-mcp is not on this machine;
the comparison is not performable here. Home Assistant's own frontend
asks the person in front of it for the code; an MCP client is not a
person, and ha-airlock leaves the code where the owner put it.

**Better than before.** Locks and panels were named by the minimum and
reached by no tool; a code sent by any client stood in the audit log.
Now both are controlled, every call waits, and no code is kept.

**The right cut.** Table rows on ADR 0009's pattern, eight sentences
and two key lists in the one redaction function: no new mechanism, no
path around the gate. The approval, the remote floor and the forwarding
list were already built for exactly these entities.

**Is it the best architecture?** Yes, with one stated limit: the owner
cannot let a lock be locked without an approval while unlocking waits,
because rules decide per entity and class, not per service. That is the
decision of plan D10; a class per direction would need a change to the
rule format and is not worth it while every call is one approval.

## Measured

On the test instance with 0.77.0-dev served, 2026-12-12 (Core 2026.12.0,
the client of the local profile through the published port, approvals
decided on the page's interface):

- **No code in the audit log.** `lock_unlock` and `states_get` called
  with `"code": "1234"` were refused for the unknown key; their records
  hold `"code": "[redacted]"` beside the entity id in clear (the
  control: the record is written and readable), and `lock_lock` with a
  bare string is recorded as `[not a JSON object]`. No `1234` on the
  audit page or in the approvals. The leak before the fix was not
  measured served: the App was updated before the first call.
- **Core's demo locks are refused.** `lock.front_door` and the other
  demo locks are created without a unique id
  (`components/demo/lock.py:20-27,35-47` at core `7cabde12812`; such an
  entity is not registered, `helpers/entity_platform.py:1171`), and the
  registry listed none of them: `lock_unlock` is refused `unregistered` under a rule
  that allows it, before an approval is asked. Step 2 used an MQTT
  lock of the test instance instead (`lock.wohnzimmer_wandthermostat_wz`,
  registered, no `open` feature).
- **A lock waits under `allow`.** `lock_unlock` returned *not run yet*,
  the state stayed `locked`; approved and repeated, it ran and the state
  turned `unlocked` with ha-airlock's user in the context.
- **The remote profile is refused.** A client of the remote profile,
  under a rule naming `profile: remote` that allows `control` on the
  lock and the panel, was refused `remote_profile` for `lock_lock` and
  `alarm_arm_away`: no approval parked, the lock's state unchanged. The
  control: the same rule let it switch `input_boolean.ha_airlock_test`.
- **The panel takes no code from the client.** `alarm_arm_away` on
  `alarm_control_panel.security` (code `1234`, `code_arm_required`),
  approved, was refused by Core (`service_validation_error`), the state
  stayed `disarmed`. With the default code `1234` set in the entity
  registry by the admin token, the same call, approved, ran: `arming`,
  then `armed_away` 5 s later; `alarm_disarm`, approved, returned it to
  `disarmed`. The default code passes Core only. The one read checked,
  `entities_list`, carries no registry options and held no `1234`;
  that is no control of redaction, which the guards hold.

- **`lock_open`, measured 2026-12-13 with 0.78.0-dev served.** On
  `lock.hausanschlussraum_turschloss_ne` (MQTT, registered, feature
  `open`) the call waited under `allow` (state unchanged), approved and
  repeated it ran: `lock.open` was sent and the state turned `unlocked`
  about 9 s later, reported by the device over MQTT (no user in that
  state's context); `lock_lock`, approved, returned it to `locked`. On
  `lock.wohnzimmer_wandthermostat_wz` (no `open` feature) the approved
  call was refused by Core (`service_validation_error`): `lock.open`
  requires the feature (`components/lock/services.py:30`), and an entity
  named without it raises `ServiceNotSupported`
  (`helpers/service.py:780-789`, a `ServiceValidationError`,
  `exceptions.py:442`; core `7cabde12812`). The approval asked for that
  call read *Unlatch lock.wohnzimmer_wandthermostat_wz: the door opens*,
  a sentence about a door the lock cannot open: the gate does not read
  the feature before it asks.

**The approval page** (plan §5 step 7), 0.80.0-dev, 2026-12-13:
`lock_unlock` waiting reads *Unlock lock.wohnzimmer_wandthermostat_wz*
(German *… entriegeln*), with the entity's name and state, the client,
the tool and the arguments as sent; no code on the page.

Not measured: what an integration does on disarm
without a code (disarm ran with the default code set; without it, not
tried), and whether a lock's `changed_by` names a person
(both MQTT and demo report none).

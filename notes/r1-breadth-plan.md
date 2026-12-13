# R1 breadth slice: plan (`CONCEPT.md` §4, local R1 "lock, alarm, garage door with approval")

Planned by Fable on 2026-12-12. HA source read at core `7cabde12812`,
frontend `b92b7af8ab0`. Nothing has been measured on 172.18.4.36 and no
code was run for this plan: every "measured from the code" below is a
read of the named lines, and every line range still gets the
coordinator's range check. ha-mcp is **not on this machine**
(`../../GitHub-Ext/ha-mcp` does not exist), so the comparison with it is
not performable (§6).

## 1. What exists

### Measured from the code (ha-airlock, branch `docs/r1-breadth-plan`)

- **The R1 pattern is one fixed service on one entity with at most one
  checked value** (`internal/catalog/control.go:255-378`, ADR 0009). The
  tool list ends at climate, fan and humidifier (`control.go:380-435`);
  "Lock and alarm panel are not among them" (`:379`).
- **The lock minimum already names locks and alarm panels.**
  `rules.Guarded` (`internal/rules/rules.go:618-640`) holds `lock`,
  `alarm_control_panel`, garage/door/gate covers and gas valves; an
  `allow` for `control` is raised to `ask` (`rules.go:558-561`), and a
  remote client is refused them (`internal/gate/gate.go:834-837`, ADR
  0023 decision 9). No tool reaches a lock or a panel, so both lines are
  exercised today only by covers and valves.
- **No control tool may declare a field `code`**
  (`control.go:81-93`, `:268-270`): the reason written there is that the
  audit log would hold it with the arguments.
- **A code a client sends is written to the audit log today.**
  `gate.Call` records `redactedArguments(args)` for every call, refused
  ones too (`gate.go:273`); that function calls `redact.JSON(args)` with
  no exact keys (`gate.go:1990-2000`), and `sensitiveKeys`
  (`internal/redact/redact.go:28-32`) has no `code`. `redact.JSON`
  already takes exact key names (`redact.go:75-77`).
- **Indirect domains are refused where ha-airlock writes.** `script`,
  `automation`, `scene` and `group` are refused as a target and in a
  scene (ADR 0008, *Throughout the configuration*;
  `internal/content/content.go:136-138`). The check knows six services
  (`internal/content/script.go:60-64`).
- **The machinery to decide content exists for R2 and for reads**:
  `content.Scene` / `Script` / `Automation` return the entities named
  for `control` and `read` or a refusal
  (`content.go:26-38`, `:108`; `script.go:108`; `automation.go:55`);
  `gate.decideContent` decides them (`internal/gate/content.go:269-304`);
  an unreadable configuration is withheld from a read
  (`content.go:188-220` of `internal/gate`).
- **A fact the gate reads per call and binds the approval to exists**
  (`catalog.Tool.Reads`, `Facts.Binding`,
  `internal/catalog/catalog.go:209-212`, `:592-669`;
  `approval.KeyBoundTo`, `internal/approval/approval.go:210-216`).
- **Forwarding entities are refused** by integration (`group`,
  `switch_as_x`, `template`, the generic thermostat and hygrostat), and
  an unregistered entity whose state lists members
  (`internal/resolve/resolve.go:371-396`): "Until a record decides the
  members as well, the gate controls none of them." A scene's state lists
  its members (below), so a scene is that case.
- **No tool serves a registry entry's `options`** except the record of
  what ha-airlock itself deletes (`internal/catalog/deletions.go:74-76`;
  `entity_update` copies name, icon and area only,
  `registries.go:659-682`).

### Read at core `7cabde12812` (frontend `b92b7af8ab0`)

Scenes

- `scene.turn_on` takes `transition` only (`components/scene/services.py:12-21`).
  The frontend sends the entity alone (`src/data/scene.ts:150`).
- A Home Assistant scene reproduces its stored states
  (`components/homeassistant/scene.py:384-392`) and states its entities
  in the attribute `entity_id` (`:373-382`). That is the running scene,
  not the file.
- Reproducing a state locks, unlocks or opens a lock
  (`components/lock/reproduce_state.py:51-55`) and arms, disarms or
  triggers a panel (`components/alarm_control_panel/reproduce_state.py:52-64`).
- `scene.apply` takes any entities and states from the caller
  (`components/homeassistant/scene.py:221-250`).

Scripts

- `script.turn_on` takes `variables` (`components/script/services.py:18-20`),
  starts the script with `wait=False` and returns nothing (`:32-40`;
  `components/script/entity.py:357-387`).
- Each script is also a service of its own, named by its unique id,
  which waits for the run and returns the script's response
  (`entity.py:438-446`, `:458-464`). The frontend calls that one
  (`src/data/script.ts:299-303`).
- `script/config` returns the running entity's `raw_config`, to an
  administrator (`components/script/__init__.py:192-215`).

Automations

- `automation.trigger` takes `variables` and `skip_condition`, **default
  true** (`components/automation/services.py:70-79`); the frontend sends
  `skip_condition: true` (`src/data/automation.ts:398-406`). Conditions
  are checked only when it is false (`components/automation/entity.py:526`).
- A run starts in a new context without a user (`entity.py:487-489`), as
  ADR 0008 states.
- `turn_on` takes nothing; `turn_off` takes `stop_actions`
  (`services.py:83-94`).
- `automation/config` returns `raw_config` of the running entity
  (`components/automation/__init__.py:212-233`); for a blueprint it is
  the configuration after substitution
  (`components/automation/config.py:229-231`).

Locks and alarm panels

- `lock.lock`, `unlock` and `open` take an optional `code`; `open` needs
  the feature `OPEN` (`components/lock/services.py:9-31`,
  `const.py:39-42`).
- Without a code Core takes the entity's default code, an option in the
  entity registry, and refuses the call where the lock's `code_format`
  does not match (`components/lock/entity.py:63-83`, `:229-245`).
- The panel's services take an optional `code`
  (`components/alarm_control_panel/services.py:18-68`): `alarm_disarm`,
  four arm modes by feature, `arm_custom_bypass`, `alarm_trigger`.
  Arming without a code or a default code is refused where
  `code_arm_required` (`entity.py:93-104`); disarm passes what it has to
  the integration (`:106-109`, `:63-75`).
- The frontend asks for a code only when no default code is stored
  (`src/data/lock.ts:91-113`, `src/data/alarm_control_panel.ts:132`).
  The default code is set through `config/entity_registry/update` with
  `options_domain` (`components/config/entity_registry.py:219-220`,
  `:298-300`).

Media players

- Services by feature (`components/media_player/services.py:96-160`):
  `turn_on`, `turn_off`, `media_play`, `media_pause`, `media_stop`,
  next and previous track, the toggles and volume steps.
- `volume_set` takes `volume_level`, a float from 0 to 1 (`:168-182`,
  `helpers/config_validation.py:179`). `select_source` takes any string
  (`:223-228`) and the base class passes it on unchecked
  (`components/media_player/entity.py:498-504`).
- `play_media` takes a content id, `join` takes other players
  (`:213-222`, `:236-250`).

Test instance

- `demo:` has locks, one with `open` (`components/demo/lock.py:22-25`),
  a panel with the code `1234` and arming that needs it
  (`components/demo/alarm_control_panel.py:21-29`) and media players
  with a source list (`components/demo/media_player.py:366`).

### Inferred, not measured

- A call such as `{"entity_id": "light.x", "code": "1234"}` to any tool
  is refused and leaves `1234` in the audit log (from the lines above;
  not run).
- `raw_config` of a script or automation written in YAML has the shape
  `content.Script` / `content.Automation` read. **Unverified**; where it
  has not, the check refuses and D2 applies.
- Scenes of other platforms (an integration's own scenes) state no
  `entity_id`. Read for the `homeassistant` platform only.
- `group/lock.py`, `group/media_player.py`, `template/lock.py`,
  `template/alarm_control_panel.py`, `template/media_player.py`,
  `switch_as_x/lock.py` and `universal/media_player.py` exist and forward
  (`universal/media_player.py:227-250` calls services). **Not read**: a
  sweep as in ADR 0010 decision 3 is part of PR 1 and PR 2.

## 2. Recommended slice

Three records, five pull requests. The order is by what is served today
and by size: the code leak and the promised lock and alarm first, the
plain media player second, the runs of configuration last, because they
bring the one new mechanism.

- **ADR 0024, "A lock and an alarm panel are controlled with an approval
  and without a code from the client".**
- **ADR 0025, "A media player is switched, played and set to a volume
  and a listed source".**
- **ADR 0026, "A scene, a script and an automation are run as what they
  do".** The run is decided for the entity and for every entity its
  running content names; what the server cannot read never runs without
  an approval.

Out of scope, each addable without a new decision unless noted:

- The content check learning the services of ADR 0009–0011 and this
  slice (`script.go:60-64`). It is the next slice worth taking: until
  then most of the owner's scripts are "not read whole" and wait.
- `script.turn_off`, cover tilt, `volume_mute`, track seek, shuffle,
  repeat, sound mode.
- `play_media`, `join`, browse and search: a URL, other entities, a
  response. Each needs its own record.
- Locking or arming from the remote profile (D8).

## 3. Decisions

| # | Question | Options | Choice | Made |
| --- | --- | --- | --- | --- |
| D1 | What decides a run of a scene, script or automation | (a) the rules over the entity alone; (b) the entity and every entity its content names, read at the call | (b). The entity is decided for `control`; each entity the content acts on for `control`, each it reads for `read`, with the floors of ADR 0023. One deny or no match denies. (a) would let a rule over `script` open a door around the lock minimum and the remote floor | by default (recommendation) |
| D2 | Content the check cannot read whole (template, blueprint residue, a call to another script, an unknown service, a scene of another platform, an unknown shape) | (a) refuse the run; (b) never `allow`: raised to `ask` for local, refused for remote; a `deny` stays | (b). It is the treatment of a lock: the owner decides on the page, which says that the server cannot read all the run does. The page shows a fixed sentence; place and reason go to the audit, redacted. (a) is stricter and makes the tools useless for most of an owner's scripts | owner chose (2026-12-12) |
| D3 | Content that names an entity under the lock minimum | (a) refuse as a write is; (b) raise to `ask`, refuse remote | (b): the run is the control of that lock, so it is decided as one. The refusal of ADR 0008 for what ha-airlock writes stays | by default (recommendation) |
| D4 | Where the content is read from | (a) the editor's file (`/api/config/…/config/{key}`); (b) what runs: `script/config`, `automation/config`, the scene's `entity_id` attribute | (b). The file can differ from what is loaded and does not hold YAML objects. A scene's attribute names the entities and that is all the decision needs | by default (recommendation) |
| D5 | Time of check to time of use | bind or not | The content is read at every call. Its hash is in `Facts.Binding`, so an approval for other content is another approval. The window between the gate's read and Core's run stays: Core has no call that runs a configuration by its hash. Closing it needs an administrator, or an R2 call that has its own approval, to change the object inside two round trips. Accepted and stated in the ADR | by default (recommendation) |
| D6 | Which service runs a script | (a) `script.turn_on`; (b) the script's own service | (a), without `variables`. (b) is a service name chosen at run time, which the static catalogue has no declaration for, and it returns free data of the script. Divergence from the frontend (`src/data/script.ts:299-303`) stated in the ADR | by default (recommendation) |
| D7 | Automations | services and fields | `automation_trigger` sends `skip_condition: false`, no `variables`: a condition is the owner's guard. Divergence from Core's default and the frontend (`services.py:74-76`, `automation.ts:404`) stated. `automation_turn_on` and `automation_turn_off` (Core's default `stop_actions`) are decided by the same content: enabling lets it act, disabling stops what may guard a door | by default (recommendation) |
| D8 | Class and remote for the runs | (a) class `control`; (b) a new class `run` | (a). No change to the rule format. Consequence to state in the CHANGELOG: a rule that allows `control` for all or for an area now matches the scenes, scripts and automations there, each still decided by its content | owner chose (2026-12-12); hard to reverse once rules rely on it |
| D9 | A code for a lock or a panel | (a) accepted, redacted; (b) never accepted | (b). The owner stores the default code in Home Assistant; Core adds it. A code in the arguments would be in the model's context, the approval and the hash's input. Where a code is needed and none is stored, Core refuses and the tool says so. A key `code`, `default_code` or `pin` in any tool's arguments is redacted in the audit, refused calls included | by default (recommendation) |
| D10 | Lock minimum for the new kinds | per entity or per service | Per entity, as built: `lock`, `unlock`, `open`, the four arm modes and `disarm` all wait; remote is refused all of them. `open` is no class of its own; it gets its own sentence ("Unlatch lock.x: the door opens"). `alarm_trigger` and `arm_custom_bypass` are not tools: one sounds the alarm, the other's meaning is the integration's | by default (recommendation) |
| D11 | Locking and arming from remote | (a) refused, ADR 0023 decision 9; (b) the securing direction opened | (a) kept. (b) reopens a decided record and is a product question for the owner, not this slice | kept; **owner's, if wanted** |
| D12 | Media player | scope, tier, class | R1, `control`, not under the lock minimum. `turn_on`, `turn_off`, `media_play`, `media_pause`, `media_stop`, `media_next_track`, `media_previous_track`; `volume_set` from a whole percent, sent as the exact decimal and said as percent; `select_source` only with a source the entity's `source_list` holds, read by the gate and bound. No toggle, no volume step: the sentence could not say the result (ADR 0010 decision 2) | by default (recommendation) |
| D13 | Scene fields | `transition`, `scene.apply` | Neither. `apply` is a control of any entity without its tool's checks | by default (recommendation) |
| D14 | Records and pull requests | one ADR or three | Three ADRs, five PRs (§4): each kind under its own record, as ADR 0009–0011 | by default (recommendation) |

No decision here touches the Never list, a dependency, CGo or the
Supervisor. Nothing is written to the owner's Home Assistant.

## 4. PRs

Guards are in `cmd/ha-airlock` unless named otherwise, each through the
composition root. Each PR updates `docs/tools.md` (generated),
`docs/rules.md`, the CHANGELOG, the what-if and in-force views where a
decision is new, and bumps `config.yaml`.

**PR 1: locks, alarm panels, no code (ADR 0024, 0.77.0-dev)**

- Files: `docs/adr/0024-*.md`, `internal/catalog/control.go` (eight
  tools: `lock_lock`, `lock_unlock`, `lock_open`,
  `alarm_control_panel_alarm_disarm`, `…_alarm_arm_home`, `_away`,
  `_night`, `_vacation`), `internal/phrase` (forms, English and German),
  `internal/gate/gate.go` (`redactedArguments`), `internal/resolve`
  (forwarding list after the sweep), `CONCEPT.md` §4, the CLAUDE.md
  state paragraph.
- Test first: the code in the audit record, red before the fix.
- Guards:
  - `TestACodeInTheArgumentsNeverReachesTheAuditLog`. A refused and an
    unknown-field call with `code`; the record holds the mark, and
    another key's value is still there (the control). Bite: the exact
    keys in `redactedArguments`.
  - `TestServedLockAndAlarmToolsWaitUnderARuleThatAllows`. Nothing sent
    before the approval; after it exactly the service, the entity and no
    `code`. Bite: the raise at `rules.go:558-561`.
  - `TestServedRemoteClientIsRefusedLockAndAlarm`. Bite: the guarded
    case at `gate.go:834`.
  - `TestNoToolTakesACode` (`internal/catalog`): no schema of any tool
    has the property. Bite: `code` out of `reservedFields`.
  - `TestServedLockOnAForwardingEntityIsRefused`. Bite: the list entry.
- Unverified until measured: what an integration does on disarm without
  a code; whether `changed_by` names a person.

**PR 2: media players (ADR 0025, 0.78.0-dev)**

- Files: `docs/adr/0025-*.md`, `control.go` (a field kind for the
  volume, a fact for the source list), `catalog.go` (`Fact`),
  `internal/gate` (reading the fact), `internal/resolve` (`universal`),
  `internal/phrase`.
- Guards:
  - `TestVolumeIsAWholePercentSentAsItsDecimalAndSaidAsPercent`
    (`internal/catalog`). Bite: the conversion.
  - `TestServedSourceOutsideTheListIsRefused`, and an approval for one
    list does not run under another. Bite: the membership check; the
    list out of `Binding`.
  - `TestServedUniversalPlayerIsRefused`. Bite: the list entry.
  - `TestControlToolsAreExactlyTheDeclaredServices` extended.

**PR 3: the run decided by content, scenes (ADR 0026, 0.79.0-dev)**

- Files: `docs/adr/0026-*.md`, `catalog.go` (a fact for running
  content, its endpoints), a new `internal/catalog/runs.go`
  (`scene_turn_on`), `internal/gate/content.go` and `gate.go` (the run's
  decision: target, then content, raise instead of refuse per D2 and
  D3), `internal/hacore/hacoretest`, `internal/panel` (what-if), page
  text for the approval.
- Guards:
  - `TestServedSceneRunIsDecidedOverEveryEntityItNames`. One member
    denied refuses and sends nothing; all allowed runs. Bite: the
    content decision for a tool that reads content.
  - `TestServedSceneNamingALockWaitsAndIsRefusedRemote`. Bite: the raise
    for guarded content.
  - `TestServedSceneThatCannotBeReadWaitsAndIsRefusedRemote`. Bite: the
    raise on a refusal.
  - `TestAnApprovedRunDoesNotRunChangedContent`. Bite: the hash out of
    `Binding`.
  - `TestEveryToolOfAnIndirectDomainReadsItsContent`
    (`internal/catalog`). Bite: the fact dropped from one tool.
  - `TestARunWithoutAContentReaderIsRefused`: fail closed. Bite: the
    nil check.
  - What-if agrees with the gate for the three outcomes.

**PR 4: scripts and automations (ADR 0026, 0.80.0-dev)**

- Files: `runs.go` (`script_turn_on`, `automation_trigger`,
  `automation_turn_on`, `automation_turn_off`), the stand-in's
  `script/config` and `automation/config`.
- Guards: the four of PR 3 per kind as table cases;
  `TestServedAutomationTriggerKeepsTheConditions` (bite: the field in
  the call); the existing confinement guard holds that only
  `script.turn_on` is sent.

**PR 5: measurement notes and close-out (docs(notes))**

- The served measurements of §5, `CONCEPT.md` §9, the plan's "as built"
  sections.

## 5. Measurement plan (172.18.4.36, `demo:`)

Each step names its control: the result that would show the claim false.

1. **Code in the audit.** Before PR 1: call any tool with `code:
   "1234"`; grep the audit for `1234`. Expected found (the leak), then
   absent after PR 1. Control: the entity id of the same record is found.
2. **Lock.** `lock_unlock` on `lock.front_door` under an `allow` rule:
   waits, state unchanged; approved and repeated: `unlocked`. `lock_open`
   on the openable lock runs; on a lock without the feature Core refuses.
   A remote grant with a rule naming it: refused, nothing sent.
3. **Panel.** `…_alarm_arm_away` with no default code: Core refuses
   (the control). Set the default code through the registry with the
   admin token; repeat: `arming`, then `armed_away`; disarm. The audit
   and the approval hold no `1234`.
4. **Media player.** Volume 40: state `0.4`. A source outside
   `source_list`: refused before Core. A listed one: set.
5. **Scene.** Three scenes written with the admin token: lights the rule
   allows (runs), one light the rule denies (refused, no state change),
   one with `lock.front_door` (waits; remote refused). Change the
   members after an approval: the repeat waits again.
6. **Script, automation.** One readable script (runs), one with a
   template (waits, the page says it is not read whole), one calling
   another script (waits). An automation with a false condition:
   triggered, no action (the control: the same with a true condition
   acts). Compare `raw_config` with the editor's file for a UI object
   and a YAML object; record the shapes.
7. **Screenshots** of the approval for a lock, an unread script and a
   scene with its entities.

Not measurable on the demo: a lock with `code_format`, an integration
scene, a universal player unless configured in YAML. Each is measured on
the stand-in only and said so.

## 6. Better than others, better than before, the right cut

- **Better than the comparison targets?** Core's own check does not
  apply: ha-airlock's user is an administrator, and an automation runs
  without a user (ADR 0008, *Context*). Core and the frontend hand the
  code to whoever calls. Here a run is decided over what it does, at the
  time it runs, and a code never enters the model's channel. ha-mcp:
  **not performable**, its tree is not on this machine; nothing is
  claimed about it.
- **Better than before?** `CONCEPT.md` §4 promises lock and alarm with
  approval and no tool delivered it. The lock minimum and the remote
  floor guard two kinds no tool reached. A code sent by a client stays
  in the audit log. After the slice each is a code path with a guard,
  and the forwarding rule's "until a record decides the members" has its
  record.
- **Right cut?** One mechanism is new, the content fact; everything else
  is the existing control pattern, the existing content check and the
  existing binding. No new class, no new approval channel, no change to
  the rule format. The cut leaves the content check's service table
  where it is, so that what a run accepts and what a write accepts stay
  one table.

## 7. As built (2026-12-12 to 2026-12-13, 0.77.0-dev to 0.80.0-dev)

| PR | Built | Measured served |
| --- | --- | --- |
| 1 | #273, ADR 0024: eight lock and alarm tools; `code`, `default_code` and `pin` redacted in every recorded argument, a non-object argument recorded as a fact only | #274; `lock_open` in #277 (deferred by the owner, `notes/decisions.md` 2026-12-12) |
| 2 | #275, ADR 0025: nine media player tools; volume in whole percent sent as its exact hundredth; `select_source` checked against the gate-read `source_list` (`catalog.SourceList`) and bound; `universal` and a player whose `group_members` names another refused `forwards` | #277, with the official VLC App |
| 3 | #278, ADR 0026: `scene_turn_on`; the gate reads the running content (`RunContent`) and decides every member (`internal/gate/run.go`, `decideRun`) | #279 |
| 4 | #280, ADR 0026 decisions 9–13: `script_turn_on`, `automation_trigger` (`skip_condition: false`), `automation_turn_on`, `automation_turn_off`; `script/config` and `automation/config` read by `readRun`, the SHA-256 of `raw_config` bound; a Never-list service anywhere in the content refused `never_service` | #281 |
| 5 | this close-out: the sections below, `CONCEPT.md` §9, step 7 | step 7 below |

Where the build left the plan:

- **D1–D14 stand as decided.** The default decisions taken while
  building are the 2026-12-12 and 2026-12-13 lines of
  `notes/decisions.md` (PR 1 to PR 4).
- **Beyond the plan:** a Never-list service in a run's content (template
  text included) is refused, not raised to `ask` (Fable's medium on PR
  4, taken test-first); an own-App member that forwards is refused, not
  asked (Fable's medium on PR 3); a player grouped with another is
  refused `forwards` (Fable's medium on PR 2).
- **Demo entities are unregistered.** Core's demo locks and media
  players are created without a unique id, so ha-airlock refuses them
  `unregistered` before a rule is read (ADR 0024 and ADR 0025
  *Measured*). The measurements used MQTT locks, the VLC App's player
  and scenes, scripts and automations written through the editors.

## 8. Measurement plan as performed

Every result is in the ADR named; this table only says where.

| Step | Result | Where |
| --- | --- | --- |
| 1 Code in the audit | absent after PR 1, entity id in clear beside it (the control); the leak before the fix **not measured served** (the App was updated before the first call) | ADR 0024 *Measured* |
| 2 Lock | waits under `allow`, runs once approved; remote refused, nothing parked; `lock_open` runs on a lock with the feature, Core refuses it on one without | ADR 0024 *Measured* |
| 3 Panel | Core refuses without a stored code; with the default code set in the registry: `arming`, `armed_away`, disarmed; no `1234` on the page | ADR 0024 *Measured* |
| 4 Media player | volume 40 → `0.4`; a source not listed refused before Core; a listed source **not measured served** (no registered player on the test instance lists one) | ADR 0025 *Measured* |
| 5 Scene | allowed runs, one denied member refuses, a lock member waits and is refused remote, changed content waits again | ADR 0026 *Measured* |
| 6 Script, automation | a readable script runs, a template and a call to another script wait, changed content waits again, a trigger keeps the conditions (Core's trace `failed_conditions`, the true condition acts), a YAML automation without `id` refused `unregistered`; `raw_config` shapes recorded | ADR 0026 *Measured* |
| 7 Screenshots | below | §9 |

## 9. Step 7 measured (2026-12-13, test instance, App 0.80.0-dev)

One rule for the local profile allowing `control` on
`lock.wohnzimmer_wandthermostat_wz`, `script.m26_template`,
`light.bed_light` and a scene `scene.m26_shot` written for this step
(the light on, the lock locked). `lock_unlock`, `script_turn_on` and
`scene_turn_on` were called once each and returned *not run yet*; the
approvals page was taken headless in English and German with the three
waiting, none was decided. Afterwards the rules were reset to the four
base rules and the scene deleted; the lock stayed `locked`.

- **Lock.** *Unlock lock.wohnzimmer_wandthermostat_wz* (*… entriegeln*),
  the entity with its name and state, the client, the tool and the
  arguments as sent. No code anywhere.
- **Unread script.** *Run script.m26_template. ha-airlock cannot read
  everything it does: it may act on entities that are not listed below*
  (*… ausführen. ha-airlock kann nicht alles lesen, was es tut: …*). The
  script is the only entity listed; the place and reason (a template)
  are in the audit record, not on the page (D2).
- **Scene.** *Activate scene.m26_shot, which sets each entity listed
  below*; the scene, then the light and the lock, each of the two with
  its state and *Decided by: to switch it: m-shot*. The scene's own row
  names no rule: the page names the deciding rule for the entities of
  the content only (`web/src/components/airlock-approvals.ts:214-221`,
  `e.rules`). ADR 0026 *Measured* said of the scene step that the page
  listed "the scene, the light and the lock with the rule that allowed
  each"; corrected there in this PR.

The screenshots are not committed (`notes/` holds text only); the
sentences above are what they show.

## 10. Open after the slice

Each goes to its own slice or record; none is a defect of this one.

- **The content check learning the services of ADR 0009–0011 and this
  slice** (§2, out of scope): until then most of an owner's scripts are
  not read whole and wait. The next slice worth taking.
- **The approval for `lock_open` on a lock without the feature** reads
  *the door opens* although Core will refuse it: the gate does not read
  `supported_features` before it asks (ADR 0024 *Measured*). A fact
  read like `source_list` would close it.
- **Not measured served, held by the guards:** a listed source on a real
  player, a `universal` or grouped player, a scene of another platform,
  a lock with `code_format`, disarm without a stored code, a lock's
  `changed_by`.
- **Inferred, not measured:** an edit of a YAML file that Core returns
  unchanged in `raw_config` does not ask again (ADR 0026 *Measured*).
- **D11** (locking and arming from remote) stays the owner's, if wanted.

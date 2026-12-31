# ADR 0026 — A scene, a script and an automation are run as what they do

Status: accepted, 2026-12-13, for scenes (0.79.0-dev) and for scripts
and automations (0.80.0-dev; R1 breadth slice,
[`notes/r1-breadth-plan.md`](../../notes/r1-breadth-plan.md) §4, PR 3
and PR 4). The reference facts were read by Fable for the plan at these
commits; paths without a prefix are relative to `homeassistant/`:

- Core `7cabde12812`;
- frontend `b92b7af8ab0`.

## Context

A scene, a script and an automation act on other entities. ADR 0008
refuses them where ha-airlock writes configuration: what they do was not
read (*Throughout the configuration*). Running one is the control of
everything it acts on: a rule that allows `control` on a scene would
otherwise open, around the lock minimum and the remote floor, a door the
scene unlocks. Reproducing a scene's state locks, unlocks or opens a lock
(`components/lock/reproduce_state.py:51-55`) and arms or disarms an alarm
panel (`components/alarm_control_panel/reproduce_state.py:52-64`).

A scene of Home Assistant's own platform reproduces the states it stores
(`components/homeassistant/scene.py:384-392`) and names their entities
in its state's attribute `entity_id` (`:373-382`). `scene.turn_on` takes a
transition only (`components/scene/services.py:12-21`); the frontend
sends the entity alone (`src/data/scene.ts:150`). `scene.apply` takes any
entities and states from its caller
(`components/homeassistant/scene.py:221-250`).

## Decision

1. **A run is decided for its entity and for every entity its content
   names** (plan D1). The entity is decided for `control` as any other.
   Then the gate reads the content at the call and decides each entity
   it names for `control`, as if it were controlled itself: one the rules
   deny or do not match refuses the run, and so does one ha-airlock never
   controls (an entity of its own App, of the `hassio` integration) or
   one Home Assistant does not know. The client is not told which: it
   may not be allowed to read the scene's entities; the audit record
   names the entity and the reason.
2. **What the gate cannot read whole never runs without the owner**
   (plan D2, owner chose 2026-12-12). For a scene that is: a scene of
   another platform (an integration's own scene states nothing of what
   it sets), a state that does not name its entities as a list of
   entity ids, an entity of `script`, `automation`, `scene` or `group`
   among them, an entity that forwards to others (ADR 0010, ADR 0025)
   and an entity without a registry entry. The run is raised to `ask`
   for the local profile, and the approval says that ha-airlock cannot
   read everything it does; a client of the remote profile is refused it
   (`remote_profile`). A `deny` stays a refusal.
3. **An entity under the lock minimum makes the run wait** (plan D3):
   the run is the control of that lock, so the rules raise an `allow` to
   `ask` (`rules.Guarded`) and the remote profile is refused it, as for
   the lock itself (ADR 0023, decision 9). ADR 0008's refusal of such an
   entity where ha-airlock writes configuration stays.
4. **The content is what runs** (plan D4): the scene's platform from its
   registry entry and its entities from its state, never the editor's
   file, which may differ from what is loaded and holds no scene written
   in YAML. The gate reads it (`catalog.RunContent`), never the tool.
5. **The approval is bound to the content as read** (plan D5): the
   scene, its platform, its entities and why it is not read whole are in
   `Facts.Binding`, so a scene that sets other entities after the
   approval waits again. The states a scene sets are not in Home
   Assistant's state of it, so a scene that sets the same entities to
   other states runs under the approval given; the owner approved the
   control of those entities. The window between the gate's read and
   Core's run stays: Core has no call that runs a scene by its content.
   *Amended 2026-12-31 (owner's decision):* the state a scene sets on a
   lock, a cover or an alarm panel is part of what is approved. The owner
   is shown it in the approval's sentence, a cover's position and tilt
   beside it, and the scene's entries are read from the editor's file and
   bind the approval (ADR 0032, decisions 6 and 7): changed from locked to
   unlocked, the scene waits again. The record of the decision states it
   too. Valves and lawn mowers would be shown for the same reason, but
   Core reproduces no state of theirs. Of every other entity the owner
   approves the control, as before.
6. **The tool** is `scene_turn_on`, R1, class `control` (plan D8),
   without `transition` and without `scene.apply` (plan D13): `apply`
   would control any entity without its tool's checks.
7. **Fail closed.** The gate refuses (`content_unchecked`) a control
   tool that names an entity of `scene`, `script` or `automation` and
   does not read its content, whatever the catalogue declares; the tool
   refuses to state an action without the content read.
8. **A scene without a registry entry** — written in YAML without an
   `id`, or created by `scene.create` — is refused before its content is
   read: an entity without an entry whose state lists members is an
   entity that forwards (`internal/resolve`, ADR 0010), refused
   `forwards`; one that lists none is refused `unregistered` (ADR 0011).
   Who provides it cannot be read.
9. **A script and an automation are read as they run** (plan D4).
   `script/config` and `automation/config` answer an administrator with
   `{"config": raw_config}` of the running entity
   (`components/script/__init__.py:192-215`,
   `components/automation/__init__.py:212-233`). `raw_config` is a copy
   taken before Core's schema runs (`components/script/config.py:122`,
   `components/automation/config.py:123`); of a blueprint it is the
   substituted configuration (`components/automation/config.py:229-231`).
   The gate reads it with the check ADR 0008 applies to what ha-airlock
   writes (`content.Script`; `content.RunningAutomation`, which passes
   the text `id` the editor writes into every automation,
   `components/config/automation.py:67`, and refuses it in a write as
   before). Every entity a step acts on is decided for `control`, every
   entity a trigger, a condition or a wait reads for `read`, with the
   floors of each class. What the check refuses — a template, a service
   it does not know, a call to another script, the old keys `trigger`,
   `condition` and `action`, which Core keeps in `raw_config` as written
   (`components/automation/config.py:80-82`) — makes the run unread
   (decision 2), as does a script or an automation of another platform
   than `script` or `automation`
   (`components/config/script.py:27-29`,
   `components/config/automation.py:31-33`). The check knows no service
   of a lock or a panel, so a script that locks waits as unread, and is
   refused to the remote profile. The editor finds a script or an
   automation by the platform of that name; that every entity of the
   domain is Core's own is read from those lines, not measured.
10. **The approval is bound to the configuration's text** (plan D5): the
    SHA-256 of `raw_config` as Core returned it is in `Facts.Binding`
    beside the entities, so any change after the approval — a step, a
    condition, an alias — waits again. The window between the read and
    the run stays, as for a scene.
11. **The tools** are R1, class `control` (plan D8), each reading the
    content (`catalog.RunContent`):
    - `script_turn_on` calls `script.turn_on` without `variables`, which
      starts the script and does not wait for it
      (`components/script/services.py:39-41`; `entity.py:374-383`). The
      frontend calls the script's own service
      (`src/data/script.ts:299-303`); that service is named at run time,
      which the static catalogue cannot declare, and it returns the
      script's response (plan D6).
    - `automation_trigger` calls `automation.trigger` with
      `skip_condition: false` and no `variables`: Core's default is true
      (`components/automation/services.py:66-75`) and the frontend sends
      true (`src/data/automation.ts:398-406`). A condition is the owner's
      guard, so it is checked (`components/automation/entity.py:526`); a
      manual run's trigger is `{"platform": None}` (`services.py:33-37`),
      so a `trigger` condition, which compares the trigger's id
      (`helpers/condition/__init__.py:562-568`), fails — inferred, not
      measured (plan D7).
    - `automation_turn_on` and `automation_turn_off`: turning on lets the
      automation act from then on; turning off sends Core's default,
      `stop_actions` true (`services.py:83-91`, `const.py:22`), which stops
      a run in progress. Both are decided by the content: an automation
      that keeps a door locked is a guard, and switching it off acts on
      that door.
12. **The Never list is no policy.** A script or an automation that
    names a service of the Never list (`content.NeverService`) anywhere
    in its configuration — as a step, in data, inside a template's text —
    is refused (`never_service`) before the profile and the rules, and no
    approval opens it; until Fable's read of the diff it waited as unread
    and ran once approved. A service a template puts together from pieces
    is not found: that template is unread, and the run waits for the
    owner.
    *Amended 2026-12-31:* the list is looked for behind a script or an
    automation that is not read whole too. Its configuration is searched for
    the scripts and automations it names in call position
    (`content.CalleesIn`: the service `script.<key>`, resolved to its entity
    by the registry's unique id, and the entities beside a service that
    starts one or a templated service), and each of those the same way,
    within the bound of ADR 0029 (`internal/gate/behind.go`). One found
    refuses the run `never_service`; none found, it waits as before. Not
    found is a name a template puts together, an entity selected by area,
    device or label, and one past the bound.
13. **An automation without an `id`** has no registry entry (its unique
    id is the `id`, `components/automation/util.py:101`) and is refused
    `unregistered` before its content is read, as decision 8 states for
    a scene. Inferred from the lines, not measured.

### Guards

- `TestServedSceneRunIsDecidedOverEveryEntityItNames` (`cmd/ha-airlock`):
  a scene whose entities are all allowed runs at once (the control); one
  with an entity denied, unmatched, of the own App, of `hassio` or
  unknown, or of the own App and forwarding as well, is refused with that
  decision, nothing is sent or parked, and the client is not told the
  entity. The last was red before its fix (Fable's read of the diff). Bite: the run's decision out of the
  preflight.
- `TestServedSceneNamingALockWaitsAndIsRefusedRemote` (`cmd/ha-airlock`):
  with a lock among its entities, under rules that allow everything, the
  run waits, the page lists the lock, it runs once approved; the remote
  profile is refused it, nothing parked. Without the lock it runs at
  once for both (the control). Bite: the raise of an entity that asks.
- `TestServedSceneThatCannotBeReadWaitsAndIsRefusedRemote`
  (`cmd/ha-airlock`): a script, a group, an entity without an entry, a
  state without entity ids, a scene of another platform: local waits and
  is told that not all is read, runs once approved; remote is refused.
  The scene read whole runs at once (the control). Bites: the raise for
  what is not read, and the remote refusal of unread content.
- `TestAnApprovedRunDoesNotRunChangedContent` (`cmd/ha-airlock`): after
  the approval the scene sets other entities: it waits again and nothing
  is sent; set back, it runs. Bite: the content out of the binding.
- `TestServedSceneRunWhatIfAgreesWithTheGate` (`cmd/ha-airlock`): the
  page's forecast says run, wait or refuse as the gate does, and sends
  nothing.
- `TestServedScriptAndAutomationRunsAreDecidedOverWhatTheyActOnAndRead`
  (`cmd/ha-airlock`), per tool of decision 11: a step on an entity denied,
  unmatched, of the own App or unknown, and a condition reading a denied
  entity, each refuse with that decision, nothing sent or parked, the
  client not told the entity; allowed content runs at once (the
  control). Bite: the read entities out of the run's decision.
- `TestServedScriptAndAutomationThatCannotBeReadWaitAndAreRefusedRemote`
  (`cmd/ha-airlock`), per tool: a template, a call to another script, a
  step that locks, another platform: local waits and is told that not
  all is read, runs once approved; remote is refused. Bite: the check's
  refusal not made unread.
- `TestAnApprovedScriptOrAutomationDoesNotRunChangedContent`
  (`cmd/ha-airlock`), per tool: only the alias changed after the
  approval, the run waits again; set back, it runs. Bite: the hash out
  of the binding.
- `TestServedAutomationTriggerKeepsTheConditions` (`cmd/ha-airlock`):
  `skip_condition: false` is sent, a client's own value is refused;
  `automation_turn_on` sends no data (the control). Bite: the fixed field.
- `TestServedScriptRunWhatIfAgreesWithTheGate` (`cmd/ha-airlock`): run,
  wait, refuse, nothing sent. Bite: `script/config` out of the
  forecast's reads; the forecast then refused every script as
  unresolved.
- `TestServedInForceSaysARunIsDecidedByItsContentToo`
  (`cmd/ha-airlock`): the control cell of a scene or script the rules
  let through is marked; a denied automation and an allowed light are
  not (the controls). Bite: the mark.
- The Never list's cases of
  `TestServedScriptAndAutomationRunsAreDecidedOverWhatTheyActOnAndRead`:
  `shell_command.wipe` as a step, and `hassio.host_shutdown` behind a
  template condition, are refused `never_service` and nothing waits;
  red before the fix. Bite: the find of `content.NeverIn` in `readRun`.
- `TestRunningAutomationPassesItsIDAndAWriteDoesNot`
  (`internal/content`). Bite: the `id` not taken out.
- `TestEveryToolOfAnIndirectDomainReadsItsContent` (`internal/catalog`).
  Bite: the read dropped from `scene_turn_on`.
- `TestARunWithoutAContentReaderIsRefused` (`internal/gate`): a scene
  tool without the read is refused before an approval is parked; the
  catalogue's tool passes that stop (the control). Bite: the gate's stop;
  without it the tool parked an approval for an unread scene.

## Consequences

- An application can activate a scene under the owner's rules, which
  decide every entity the scene sets.
- A rule that allows `control` on all, an area or a label now matches the
  scenes there (plan D8); each is still decided by its content, and a
  scene that sets a lock or cannot be read whole waits for the owner.
- The page's in-force view decides an entity by the rules alone; for a
  scene, a script or an automation the rules let through, its control
  cell says that the gate decides it at the call by what it does as
  well. The what-if shows that decision.
- The content check knows six services (ADR 0008). Until it learns more,
  most of an owner's scripts and automations are not read whole: they
  wait for the owner locally and are refused to the remote profile.
- An entity a run only reads is decided for `read`: the lock minimum
  raises control alone. Switching off an automation that reads an alarm
  panel and acts on a siren is decided by the siren's rules and the read
  of the panel; it does not wait for that reason. Not bound either, as
  for a scene: what an unread script calls in turn (searched for the Never
  list at each call since 2026-12-31, decision 12, and decided for nothing
  else), and the members of a forwarding entity.

## Better than others, better than before, the right cut

**Better than the comparison targets.** Home Assistant runs a scene for
any user allowed to call `scene.turn_on`, whatever it sets. ha-airlock
decides each entity the scene sets, as if the client had named it.
The same holds for a script or an automation, which Home Assistant runs
for any user allowed to call its service, and whose trigger skips the
conditions by default; ha-airlock keeps them. ha-mcp is not on this machine; that comparison is not performable here.

**Better than before.** A scene, a script and an automation had no tool
to run them; a client could reach one only through configuration
ha-airlock does not write.

**The right cut.** One fact the gate reads (`RunContent`), on the seam
ADR 0011, 0019 and 0025 built, the check ADR 0008 built for what
ha-airlock writes, and the per-entity decision the gate already takes,
with its floors. The tool says only what it calls; the
content is the gate's to read and decide.

**Is it the best architecture?** Yes, with the limits stated: the
window between read and run (decisions 5 and 10), a scene's states not
bound (decision 5), and the check's six services, which leave most
scripts unread until it learns more (Consequences). Each is narrower
than refusing runs outright, which would leave the owner to allow them
outside ha-airlock, undecided.

## Measured

On the test instance with 0.79.0-dev served, 2026-12-13 (Core 2026.12.0,
three scenes written through the editor's endpoint with the admin token,
one rule per profile allowing `control` on the scenes, `light.bed_light`,
`light.ceiling_lights` and the MQTT lock `lock.wohnzimmer_wandthermostat_wz`,
and a rule denying `light.kitchen_lights`):

- **The content is read as Home Assistant runs it.** Each scene's state
  named exactly the entities written, and the audit record's facts held
  them (`content=["scene.m26_allowed","homeassistant",[…],""]`).
- **All allowed runs.** `scene.m26_allowed` ran at once: `light.bed_light`
  turned on with ha-airlock's user in the context.
- **One denied refuses.** `scene.m26_denied` was refused `deny`, the
  record naming `light.kitchen_lights` and the rule, the client told no
  entity; `light.bed_light` stayed off and `light.kitchen_lights`
  unchanged (the control: the same light in the allowed scene changed).
- **A lock waits, remote is refused.** `scene.m26_lock` was refused to
  the remote client (`remote_profile`, nothing parked) while the same
  client ran `scene.m26_allowed` (the control). Locally it waited; the
  page listed the scene, the light and the lock, and the rule that
  allowed each of the two members (the scene's own row names none:
  the page names the rule for the content's entities only, as the
  screenshot below shows); approved and repeated, it ran.
- **Changed content waits again.** Approved once more, then rewritten
  to set `light.ceiling_lights` instead of `light.bed_light`: the repeat
  returned *not run yet* and nothing changed.

Not measured served: a scene ha-airlock cannot read whole (another
platform, a script or a group among its entities); the guards hold it.

On the test instance with 0.80.0-dev served, 2026-12-13 (Core 2026.12.0;
three scripts and two automations written through the editor's endpoint
with the admin token, one script and one automation without an `id`
added to `configuration.yaml` under `script m26yaml:` and
`automation m26yaml:`; one rule per profile allowing `control` on them,
`light.bed_light` and `light.ceiling_lights`, the rule *Read everything*
for the local profile):

- **A readable script runs.** `script.m26_plain` (`light.turn_on` on
  `light.bed_light`) ran at once; the light turned on with ha-airlock's
  user in the context, and the record's facts named the light as
  controlled.
- **A template waits and says why.** `script.m26_template` (the same
  call with `brightness: "{{ 100 + 20 }}"`) returned *not run yet*, the
  light unchanged. The record held `the script cannot be read whole:
  sequence[0].data["brightness"]: a template is not accepted`; the
  approval's sentence said ha-airlock cannot read everything it does and
  listed only the script. Approved and repeated, it ran (brightness
  120). The remote client was refused it (*not given what cannot be
  read*, nothing parked) while the same client ran `script.m26_plain`
  (the control).
- **A script calling another waits.** `script.m26_calls`
  (`action: script.m26_plain`, no target) waited, the record naming
  `sequence[0]: a service call names the entities it acts on`; the light
  stayed off.
- **Changed content waits again.** `script.m26_calls` approved, then
  rewritten to call `script.m26_template`: the content's hash in the
  record went from `f437eb…` to `63dd39…` and the repeat returned *not
  run yet*; nothing changed. The control is the template script above:
  approved and repeated unchanged, it ran.
- **A trigger keeps the conditions.** `automation_trigger` on
  `automation.m26_false` (condition: `light.kitchen_lights` is
  `unavailable`) was sent with `skip_condition: false`; the ceiling
  light stayed off and Core's trace ended `failed_conditions` at
  `condition/0/entity_id/0`. The control, `automation.m26_true` (the
  same with the state `on` or `off`), turned the light on, trace
  `finished` at `action/0`. Both records named the light as controlled
  and the helper and the kitchen light as read.
- **Switching.** `automation_turn_off` and `automation_turn_on` on
  `automation.m26_true` turned it `off` and `on` again, ha-airlock's
  user in the context.
- **YAML without an `id` is refused.** `automation.m26_yaml` has no
  entry in the entity registry and was refused `unregistered`. The
  YAML script `script.m26_yaml` has a registry entry: it was read
  whole and ran.

`raw_config` as `script/config` and `automation/config` return it
(measured, not read at Core's source): for an object written through
the editor it is the object as written, key for key. For the YAML
objects it is not the file's text: a step's `service:` came back as
`action:`, placed after `entity_id`; the automation kept its old
singular keys `trigger`, `platform`, `condition` and `action`. The
check read the YAML script's shape; the YAML automation was refused
before its content was read. Inferred, not measured: the binding hashes
what Core returns, so an edit of the file that Core returns unchanged
does not ask again.

**The approval page** (plan §5 step 7), taken headless in English and
German with 0.80.0-dev served, 2026-12-13, three calls waiting and none
decided: `script.m26_template` reads *Run script.m26_template.
ha-airlock cannot read everything it does: it may act on entities that
are not listed below*, the script the only entity listed, the template
named in the audit record and not on the page. A scene setting
`light.bed_light` and the MQTT lock reads *Activate scene.m26_shot,
which sets each entity listed below*, then lists the scene, the light
and the lock with their states, and for the light and the lock the rule
that decided each for `control`.

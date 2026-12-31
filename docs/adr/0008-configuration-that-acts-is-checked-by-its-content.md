# ADR 0008 — Configuration that acts is written only in a shape the server can read, and every entity it names is decided by the rules

Status: accepted, 2026-11-30. The owner decided eight points, named at
the end of *Context*. Supersedes ADR 0006's sections *Configuration that
acts* and *Dashboards*, and steps 3 to 5 of its *Order of building*. The
rest of ADR 0006 stands, its *Never* list included: the difference, the
binding to the state before, the journal and undo. Steps 1 to 6 are
built, each planned in `notes/adr0008-step<n>-plan.md` (step 4 with
step 3); step 6 also keeps changes that act, were made and are not
undone in the journal beyond its ring: of each object the one that stands,
the ten before it and the first. It kept all of them before, so an
application that changed one automation again and again made the journal
grow without end. Step 7 (delete, and forgetting
an object Home Assistant no longer holds) is built. The
decision brief is `notes/adr0008-acting-configuration-brief.md`. The
reference facts are in `notes/adr0008-fact-note.md`, read by Fable at
these commits:

- Core `78677c03648`; paths without a prefix are relative to
  `homeassistant/`;
- the frontend `9dd88a2`;
- the Supervisor `9fd4135`;
- this repository `56070af`.

## Context

ADR 0006 planned scenes, scripts and automations as configuration that
acts. It checked their content against a release label and a policy
file, and ADR 0007 superseded both. ADR 0007's rules decide a call by its
subjects. A scene, a script or an automation is a call that is not made
now: it runs later, as often as its triggers say, and nothing that
ha-airlock sees passes through ha-airlock when it runs.

Two facts make the content the whole of the protection.

**An automation runs without a user.**

- Every run starts in a new context without a user
  (`components/automation/entity.py:488-489`).
- `automation.trigger` passes through the same function, so a user who
  triggers it is dropped there too
  (`components/automation/services.py:30-40`).
- Core checks a service call's entities only when the call has a user and
  that user is not an administrator (`helpers/service.py:711-718`).
- A script keeps its caller's context (`components/script/services.py:32-40`,
  `helpers/script.py:1330`), so a script started by an automation runs
  unchecked as well.

**ha-airlock's own user is an administrator.**

- `internal/provision/provision.go:39` and `:180` create it in
  `system-admin`.
- `auth/models.py:92-96` makes that group administrators.
- The configuration endpoints require one: `components/config/view.py:90`,
  `:103`, `:147`.

So Core checks no entity, neither when ha-airlock writes nor later when
what it wrote runs. ha-airlock's rules, the approval and the audit
see only the write. What runs after that is fixed by the write.

ADR 0006's check had four gaps that the source shows at the pin
(`notes/adr0008-fact-note.md`, B4, B6 and B7).

- A literal service on a literal target of the same domain can still
  act somewhere else:
  - `script.turn_on`, `automation.trigger` and `scene.turn_on` run
    configuration the check never read;
  - a `group.*` entity reproduces its state on its members, in a scene as
    well (`components/group/reproduce_state.py:20-35`).
- A target can also be named in other ways:
  - as a template for the whole block
    (`helpers/config_validation.py:1605-1608`);
  - by an entity registry id (`:1409`) or as `all` (`helpers/service.py:307`);
  - inside `data`, because the target is merged into the service data
    (`core.py:2995-2996`) and an entity service reads it from there
    (`helpers/service.py:720`).
- Templates render with variables only, without context or user
  (`helpers/template/__init__.py:505-513`). A template, a trigger or a
  condition therefore reads every state, including the ones ADR 0007's
  filtered reads keep from the client.
- Triggers are an open set. The key names an integration whose `trigger`
  module is loaded (`helpers/trigger/__init__.py:477-501`), and 62
  integrations ship one at the pin. A `webhook` trigger opens an HTTP
  endpoint without authentication (`components/webhook/trigger.py:101-109`,
  `components/webhook/__init__.py:247`).

The owner decided, all eight points as recommended:

1. **Configuration that acts comes next**, under this ADR: scenes first,
   then scripts, then automations, all in R2. ADR 0007's steps 7 and 8
   stay open
   (`docs/adr/0007-access-is-decided-by-rules-over-home-assistant-selectors.md:420-421`).
2. **Dashboards get their own ADR.** No selector reaches a dashboard, and
   a card's action calls the service on the connection of whoever looks at
   the dashboard (`frontend/src/panels/lovelace/common/handle-action.ts:180-191`).
3. **A service call is allowed by its shape**:
   - the service and its targets are literals;
   - the service's domain is the domain of every target;
   - every target is decided for `control` by the client's rules, when the
     call is parked and again when it is repeated;
   - ADR 0006's list of refused services stays as a second floor.
4. **Configuration that acts never names an entity under the lock
   minimum**: locks, alarm panels, and garage, door and gate covers. The
   page lists what ha-airlock wrote that acts, flags every item that
   today's rules would no longer allow, and offers undo.
5. **The indirect domains are refused in the code**: `script`,
   `automation`, `scene` and `group`, as a target and as an entity of a
   scene.
6. **No template in the first cut.** Every entity that a trigger or a
   condition names is decided for `read`. Templates come later, under
   their own ADR, with an analysis of what they read.
7. **The trigger allow-list is Fable's core list**: `state`,
   `numeric_state`, `time`, `time_pattern`, `sun`, `zone` and
   `homeassistant`.
8. **Deleting comes later, after a measurement.** Core keeps a deleted
   registry entry for 30 days and gives labels, area and entity id back
   when the same unique id is created again
   (`helpers/entity_registry.py:1689-1712`, `:1826-1862`, `:97`). That is
   read from the source, not measured, so it is not yet a basis for undo.
   *Verdict, read at cb180946f06 and measured on the owner's instance on
   2026-12-02* (`notes/adr0008-delete-plan.md` §1, `notes/handover.md`):
   the sentence holds with three corrections. More comes back than it
   names: name, icon, the registry id, `disabled_by`, `hidden_by`,
   options, aliases, categories. Less is certain: the entity id only
   while it is free (`:1700-1702`), a label or an area only while it
   still exists (`:2702-2712`, `:2773-2781`). And whether an automation
   is on is state, not registry: it comes back from the restore store by
   the registry id (`helpers/restore_state.py:227-231`), which keeps a
   state older than 7 days only until Core restarts (`:33`, `:294-306`).
   The undo of step 7 is built on that and offered within the two
   windows less a day.

## Decision

### The rule this ADR adds

A write of configuration that acts is parked only when the server can
read everything the configuration will do. It is decided by the rules
for every entity it names, and it names nothing that acts indirectly.
What the check does not know, it refuses. A refusal names the place in
the configuration (`actions[2].target.entity_id[0]`) and the reason, and
is audited like every refusal.

The check is a pure package with no I/O. It takes the configuration and
gives back the entities named per class, or a refusal. The gate decides
those entities with the rules, as for any other call. The page asks the
same package when it flags what was written (*The page*).

### Throughout the configuration

- **No template.** A string that contains `{{`, `{%` or `{#` is refused
  wherever it stands: in a service's data, a target, a trigger, a
  condition, `enabled`, a scene's attributes or its metadata. This is the test Core
  itself makes for a template (`helpers/template/__init__.py:202-206`,
  `:432`).
- **No blueprint.** `use_blueprint` is refused. Its inputs are
  substituted when the configuration is validated
  (`components/automation/config.py:230`), so the difference the owner
  approves would not show what runs. ADR 0006 already says this.
- **Entities are entity ids, written as Core stores them.** Every value
  in an entity position is one entity id of the form `domain.object_id`,
  in lower case, with no comma and no space. Core lowercases an entity
  id and splits a string at its commas when it validates
  (`helpers/config_validation.py:343`, `:377`, `:633`), but stores the
  body as posted (*Writing*). A check that compared the stored form with
  case or commas would read one entity where Core reads another. A
  registry id, `all`, `none`, a device, an area, a floor or a label is
  refused.
- **The lock minimum.** An entity of the domain `lock` or
  `alarm_control_panel`, or a `cover` of the device class `garage`,
  `door` or `gate`, is refused in every position: as a target, in a
  scene, in a trigger and in a condition. This is the same set as ADR
  0007's minimum (`guarded`, `internal/rules/rules.go:517-534`), and the same
  resolver supplies the device class.
- **A bounded depth.** *Added 2026-12-31.* A configuration of any kind
  nested deeper than 254 levels is refused before it is taken apart. It
  is the deepest value Core gives out: its answers are encoded by orjson
  (`helpers/json.py:65-66` @`54d338d0c8d`), which refuses a deeper one
  (measured with 3.13.0, the version Core pins). A dashboard's
  configuration is composed before its size is held against what the owner
  can be shown (`approval.MaxDifferenceBytes`), so a client's is refused
  over six times that, the most JSON's escapes can make of it. The search
  for a service of the Never list has no bound of its own.
- **The indirect domains.** An entity of `script`, `automation`, `scene`
  or `group` is refused as a target and as an entity of a scene. Which
  entities such a call reaches depends on configuration the check did
  not read, and that configuration can change after the approval.

### A service call

ADR 0006 used Core's table of action kinds, `ACTIONS_MAP`. At the pin it
is `helpers/config_validation.py:2192-2214`, 21 keys for 16 kinds. A step
has exactly one key of that table. Core resolves a step with several keys
by the table's order (`:2219-2229`); the check refuses such a step
instead.

| Kind | Keys | First cut |
| --- | --- | --- |
| Service call | `action`, `service` | accepted, with the conditions below |
| Service call by template | `service_template` | refused |
| Condition | `condition`, `and`, `or`, `not` | accepted, *Conditions* |
| Flow | `choose`, `if`, `repeat`, `parallel`, `sequence` | accepted. Every nested step is checked the same way, and every condition inside them (`choose`, `if`, `repeat.while`, `repeat.until`, `helpers/config_validation.py:2056-2057`) goes through *Conditions*; `repeat` takes a literal `count` or a literal `for_each` list |
| Delay | `delay` | accepted, literal duration |
| Wait for a trigger | `wait_for_trigger` | accepted from step 5 (0.34.0), its triggers through *Triggers*; a literal `timeout` |
| Stop | `stop` | accepted |
| Wait for a template | `wait_template` | refused (template) |
| Variables | `variables` | refused: without templates it has nothing to feed |
| Firing an event | `event` | refused: any event, and a trigger elsewhere may listen (`helpers/script.py:1352-1372`) |
| Device action | `device_id` | refused: the integration's code with no entity to decide (`helpers/script.py:1345-1350`) |
| Scene by its key | `scene` | refused: an indirect domain (`helpers/script.py:1374-1384`) |
| Conversation response | `set_conversation_response` | refused: renders a template (`helpers/script.py:1622-1632`) |
| Any other key | — | refused |

A service call is accepted when all of these hold:

- `action` is `domain.service`, written out.
- Its targets are in `target.entity_id` or in a top-level `entity_id`,
  and nowhere else. `target` holds no other key. A top-level `entity_id`
  overrides `target.entity_id` in Core (`helpers/service.py:349-353`), so
  the check takes both and refuses a step that sets both.
- `data` holds none of the keys `entity_id`, `device_id`, `area_id`,
  `floor_id` and `label_id`, and `data_template` is refused: Core merges
  both into the service data (`helpers/service.py:331-341`).
- No string in `data`, at any depth, has the form of an entity id. Some
  services take entities in keys of their own, for example
  `media_player.join`'s `group_members`
  (`components/media_player/services.py:216`) and the media player of
  `tts` (`components/tts/const.py:65`). The check cannot tell which keys
  those are for every service, so it refuses the form wherever it stands
  in `data`.
- There is at least one target. A service without a target, such as
  `notify.*`, is refused.
- Every target's domain is the service's domain. This refuses
  `homeassistant.turn_on`, the generic call that reaches every domain
  (`components/homeassistant/services.py:117-125`).
- No target is of an indirect domain or under the lock minimum.
- The service is not on the list that is refused whatever the rules say:
  `shell_command.*` (it spawns a shell,
  `components/shell_command/services.py:74`), `python_script.*` (it
  executes code, `components/python_script/helpers.py:223`),
  `pyscript.*`, `command_line.*`, `hassio.*`, `backup.*`,
  `homeassistant.restart`, `homeassistant.stop` and
  `homeassistant.reload_*`. Most of them already fail the rules above:
  they have no target, or one of another domain.
  The list stays as a second floor, for a service from a custom
  integration whose domain matches.
- The service is on the table of services the check knows. Its first
  cut is `turn_on` and `turn_off` of `light`, `switch` and
  `input_boolean`, the services the control tools call (owner's decision
  of 2026-12-01). A rule's `control` then means inside a script what it
  means for a control tool, and what the check does not know it refuses
  for services too. Each further service is an entry with a read of its
  schema.
- Every target is decided for `control` by the client's rules (below).

### Triggers

A trigger is accepted when its platform is on the list and every entity
it names is a literal entity id:

| Platform | Why it is on the list |
| --- | --- |
| `state`, `numeric_state` | they watch the entities they name, and those entities are decided for `read`. `numeric_state`'s `above` and `below` take a literal number or an entity id (`helpers/config_validation.py:1617-1620`, `components/homeassistant/triggers/numeric_state.py:89-93`); that entity is decided for `read` too |
| `time`, `time_pattern` | they watch the clock. An entity that `time` names for `at` (`components/homeassistant/triggers/time.py:44-52`) is decided for `read` |
| `sun`, `zone` | under their old key, with their fields at the top as the frontend writes them (`frontend/src/data/automation.ts:159-163`, `:185-190` @baa067c); Core also takes them under `options` (`components/sun/trigger.py:589-598`, `components/zone/trigger.py:104-113`, `helpers/automation.py:80-101` @cb180946f06), which the check refuses, as it refuses `target`. A zone trigger's entity and zone (`components/zone/trigger.py:73-74`) are decided for `read`; the zone is any one entity id, whose state Core reads when the trigger fires (`:160`) |
| `homeassistant` | `start` and `shutdown` only (`components/homeassistant/triggers/homeassistant.py:16-19`) |

Every other platform is refused, among them:

- `webhook`, an endpoint without authentication;
- `event`, which listens to any event on the bus;
- `mqtt`, input from the broker;
- `conversation` and `tag`, input from whoever speaks or scans;
- `device`, the integration's code;
- `template`;
- `calendar`;
- the new keys of the form `domain.sub`, whose `target` takes areas and
  labels (`helpers/trigger/models.py:22-23`) and grows with each Core
  release;
- every key the check does not know.

A trigger names its platform under `trigger` or `platform`, never both
(`helpers/config_validation.py:1932-1955` @cb180946f06), and each
platform has a closed list of keys (the schemas at
`components/homeassistant/triggers/state.py:64-106`, `numeric_state.py:81-105`,
`time.py:44-91`, `time_pattern.py:53-63`, `homeassistant.py:16-21`,
`components/sun/trigger.py:576-587`, `components/zone/trigger.py:72-84`).
Three entity fields take registry ids in Core (`state`, `numeric_state`
and `zone`'s `entity_id`) and four platform fields take templates (`for` of
`state` and `numeric_state`, `value_template`, `time`'s `at`), beside the
common `enabled` (`helpers/config_validation.py:1964`) and
`wait_for_trigger`'s `timeout` (`:2086`); the check refuses all of them
by their form. A string of the entity-id form in `from`,
`to`, `id`, `alias` or `attribute` is refused: Core compares `from` and
`to` with the state as text (`helpers/event.py:1758-1769`), and the
check does not guess.

A trigger with `variables` is refused. A nested `triggers:` list is
checked item by item, one level deep, which is all Core takes
(`helpers/config_validation.py:1984-2002`). `wait_for_trigger` follows
the same rules, in a script and in an automation.

### Conditions

Written against `CONDITION_SCHEMA` (`helpers/config_validation.py:1903-1908`
@cb180946f06). Core has nine built-in kinds (`:1804-1814`): `and`, `or`,
`not`, `state`, `numeric_state`, `time`, `trigger`, `template`, `device`.
Every other key is an integration's condition platform (`:1819-1830`,
`helpers/condition/__init__.py:318-343`, `:617-626`); `sun` and `zone` are
such platforms (`components/sun/condition.py:506-519`,
`components/zone/condition.py:316-322`).

| Kind | Verdict | Entities, all decided for `read` |
| --- | --- | --- |
| `and`, `or`, `not` | accepted in the forms `condition: and` with `conditions`, the key `and:`, and `condition:` holding a list (`:1832-1849`) | those of their children |
| `state` | accepted: `entity_id`, `state`, `attribute`, `match`, `for` (a literal period) | `entity_id` (`:1650`), and a `state` of the entity-id form: Core reads an `input_*` id there as that entity's state (`:1643-1645`, `helpers/condition/conditions.py:265`) |
| `numeric_state` | accepted without `value_template` (`:1637`) | `entity_id`; `above`, `below` when not a number (`:1617-1620`) |
| `time` | accepted: `before`, `after`, `weekday` | `before`, `after` when of the entity-id form (`:1715-1722`) |
| `sun` | accepted in its form with the keys at the top (`components/sun/condition.py:66-80`) | none |
| `zone` | accepted in its form with the keys at the top (`components/zone/condition.py:48-52`) | `entity_id` and `zone` |
| `trigger` | accepted: `id` (`:1729-1735`) | none |
| the shorthand template (a string, `:1795-1802`), `template`, `device`, any other key | refused | — |

The rule behind the table: where Core takes an entity or a literal, a
string of the entity-id form is an entity. A registry id
(`entity_ids_or_uuids`, `:1633`, `:1650`) is refused. A string of the
entity-id form at any place the check does not read as an entity is
refused.

### Scenes

A scene's configuration is `id`, `name`, `icon`, `entities` and
`metadata` (`components/homeassistant/scene.py:97-105`). Each entry of
`entities` is an entity id with a state or a dict of state and
attributes (`:44-68`). Activating the scene reproduces those states
through the domains' `reproduce_state` platforms
(`helpers/state.py:27-68`), the lock's lock, unlock and open among them
(`components/lock/reproduce_state.py:51-57`).

The check therefore treats every entity of a scene as a target. It is a
literal entity id, it is not of an indirect domain, it is not under the
lock minimum, and it is decided for `control`. Attributes and metadata
hold no template.

An entity Home Assistant does not know — no registry entry and no
state — is refused in a scene (decided by the owner on 2026-12-01). Its
device class cannot be read, so a `cover.x` that appeared later as a
garage door would be opened by a scene that passed the lock minimum.
The client is told the same for this refusal as for a denied entity, so
that a refusal does not tell the two apart.

### Deciding

A write is the call of a tool of the class `configure:scene`,
`configure:script` or `configure:automation`. Its subject is the scene,
the script or the automation, and the rules decide it as ADR 0007
decides every configuration: `ask` or `deny`, never `allow`. The content
adds subjects:

- every target and every entity of a scene, decided for `control`;
- every entity a trigger or a condition names, decided for `read`, in
  the same order as for `control`: the lock minimum, an entity Home
  Assistant does not know, which is refused in a reading position too
  because its device class cannot be read (the reason the owner gave for
  scenes on 2026-12-01), then the rules. The page says for each entity
  whether the configuration switches or reads it.

The strictest effect wins over all of them (ADR 0007): one `deny` denies
the write, and no match denies it. `ask` and `allow` from the content are
absorbed by the approval the write needs anyway. The approval page shows
the difference (ADR 0006) and lists the entities, each with the rule
that decided it.

The whole decision, the content check included, is made when the call is
parked and made again when the approved call is repeated (ADR 0005).
Between the two, a rule may have been tightened or an entity moved into
an area that is denied.

### Writing

The tools write over Core's configuration endpoints:

- `GET` and `POST` on `/api/config/{scene,script,automation}/config/{key}`,
  administrators only (`components/config/view.py:49`, `:90`, `:103`);
- with the frontend as the caller to align with
  (`frontend/src/data/scene.ts:158-167`, `src/data/automation.ts:409-429`,
  `src/panels/config/script/ha-script-editor.ts:953`).

The keys:

- a scene's and an automation's key is any string
  (`components/config/scene.py:47`, `components/config/automation.py:45`);
- a script's key is a slug (`components/config/script.py:42`).

Core validates the body but stores it as posted
(`components/config/view.py:119-125`, `:136`). What the owner approved
is therefore what is stored. For an automation there are two exceptions
(`components/config/automation.py:67`, `:85`,
`components/automation/config.py:77-82`, `:409-410` @cb180946f06): an
`id` in the body overrides the key it is posted under, and the old
top-level keys `trigger`, `condition` and `action` are renamed to
`triggers`, `conditions` and `actions` in the dict Core stores. The check
refuses all four keys, so the sentence holds for everything ha-airlock
posts.

After a write, Core reloads:

- one automation by its id (`components/config/automation.py:24-26`);
- the whole `script` domain (`components/config/script.py:23`), which
  stops and recreates only the scripts whose configuration changed
  (`components/script/util.py:97-100`, `:135-158`). A script that is
  running when it is rewritten is stopped
  (`components/script/entity.py:482-485` @cb180946f06; `:470-473` at
  the earlier pin);
- every scene, through `scene.reload`
  (`components/homeassistant/scene.py:186-215`).

A deletion is `DELETE` on the same path, administrators only
(`components/config/view.py:147-165`), with no body, as the frontend
sends it (`src/data/automation.ts:408-409` @baa067c). A key the file does
not hold answers 400, not 404 (`:156-157`); the answer comes before the
hook that removes the registry entry (`:162-165`,
`components/config/automation.py:29-38`). There is no reload on a
deletion. The tools read the key first and wait for the entry to go; an
entry still there is a deletion made but unconfirmed.

These endpoints are not documented interface. ADR 0006 is the record
`CLAUDE.md` asks for, and this ADR keeps it.

`hacore` gets a second kind of call besides the WebSocket command: a
REST call. A tool declares each endpoint it uses in `Endpoints`, as it
declares a command today, and the gate hands the tool a connection
that refuses everything else. This closes ADR 0006's known weakness that
"the commands a tool sends are declared, not enforced" for every tool,
not only the new ones.

### The page

The page lists what ha-airlock has written that acts. The journal is the
source, and each entry shows its current configuration. The page runs
every item through the content check and the rules of today, for the
client that wrote it. An item they would no longer allow is flagged, with
the rule and the place. Undo is offered as for every change (ADR 0006).
The flag is the only answer to a rule tightened after a write: the
automation keeps running in Core until it is taken back.

### Not in this ADR

- **Templates**, the indirect domains, the other triggers and device
  actions. Each gets its own ADR, with a read of what it reaches.
- **Dashboards** (decision 2).

## Consequences

- Much of what the frontend's editor produces is refused: anything with
  a template, a device trigger or action, an area or label target, or a
  call to a script. The first cut writes simple, readable configuration
  only. The refusal says where and why, so that a client can propose the
  readable form.
- Configuration that ha-airlock did not write is not checked. A scene
  the owner wrote by hand can name a lock, and a script ha-airlock writes
  cannot call it (the indirect domains). Configuration that ha-airlock
  wrote and the owner edited later is shown flagged when it no longer
  passes.
- A write of a script stops that script's running instances, and a
  write of a scene reloads every scene. The approval page says so.
- The gate's decision for a write covers many subjects. The resolver
  already reads the registries for every decision about a write (ADR
  0007, *Consequences*).
- Every tool gets a connection confined to its declared endpoints. A
  declaration that was wrong so far, and that no test noticed, now
  refuses at run time. The confinement is introduced with a test that
  runs every tool's happy path through the composition root.

## Better than others, better than before, the right cut

**Better than the comparison targets.** Home Assistant's own editor
writes any automation an administrator composes, and the automation then
runs without any user (*Context*). Core has no notion of "what this
automation may reach". ha-mcp's handling of automations was not read:
its source is not on this machine (*Unverified*). No comparison target
known to this record decides every entity an automation names, refuses
indirection, or re-checks what was written when the rules change.

**Better than before.** ADR 0006's check decided a target by a label and
let templates, groups, scripts and the target inside `data` through. This
ADR decides by the owner's rules, closes those paths, puts the lock
minimum in front of configuration that acts, and turns "declared, not
enforced" into enforced. One respect is narrower: templates, which ADR
0006 allowed in data and conditions, are refused until their own ADR.

**The right cut.**

- The content check is pure and separate from the rules. The rules
  decide subjects; the check only says which subjects a configuration
  has, or that it cannot say. It can be tested by itself, one case per
  key, and the page reuses it.
- The refusals that do not depend on the owner are fixed in code:
  templates, blueprints, the indirect domains, the platforms not on the
  list and the Never services. Everything that does depend on the owner
  is a rule.
- The lock minimum is enforced in every position, triggers and
  conditions included. That is stricter than needed for a trigger that
  only reads a lock. It is the owner's wording, and loosening it for
  reading positions would be a later decision, not a correction.

## Order of building

Each step ships alone and is measured on an object the owner names
before the next begins.

| # | Step | Guard | Bite line |
| --- | --- | --- | --- |
| 1 | A REST call kind in `hacore`; the gate hands a tool a connection confined to its declared `Endpoints` | Built through the composition root: an undeclared command or path is refused, for every tool | the confinement check |
| 2 | Scenes: list and get (R0); create and update (R2) | A scene that names a denied entity, an entity under the lock minimum or a `group.*` is refused when parked and when repeated | the loop that decides each entity |
| 3 | The content check, a pure package: actions and conditions; triggers with step 5 | One case per `ACTIONS_MAP` key and per condition kind; an unknown key, a step with two keys and every template position are refused | the branch that refuses by default |
| 4 | Scripts (built with step 3 in one change, 0.33.0) | A `shell_command` step, a domain mismatch, a target inside `data`, a `script.turn_on` and a service off the table are refused and audited | the lookup of the Never list, of the indirect domains and of the table |
| 5 | Automations: the trigger check, `wait_for_trigger`, the refusal of blueprints (0.34.0) | One end-to-end test per refusal | the trigger check |
| 6 | The page: what ha-airlock wrote that acts, flagged against today's rules (0.35.0) | A written item shows as flagged after a rule is tightened; its decision and place are those of a repeated write | the call of the shared content decision |
| 7 | Deleting (0.42.0): `scene_delete`, `script_delete`, `automation_delete`; the stored state is decided as a write; undo under the key, compared with what Core kept, within 29 days (6 for an automation recorded off) | `TestServedDeleteDecidesWhatTheObjectNames`, `TestServedDeletionIsUndoneUnderItsKey`, `TestServedUndoSaysWhatHomeAssistantDidNotGiveBack`, `TestServedWrittenLeavesOutWhatHaAirlockDeleted`, `TestCutLetsAnObjectsChangesGoWithItsDeletion` | the decision of the state before; the age; the comparison; the skip of a deletion on the card; the cut of an object's changes |

## Unverified

- **How ha-mcp handles automations.** Not performable: its tree is not on
  this machine.
- **That these endpoints are documented.** That needs the developer
  documentation's source at a commit (fact note, B2).
- **That labels, area and entity id come back after a delete and a new
  creation.** Measured on the owner's instance on 2026-12-02 by hand
  (decision 8); through the tools of step 7 still to be measured.
  *Measured through the tools on the test instance, 2026-12-21, for a
  helper, a script and a scene: ADR 0006, "On a running system, through
  the tools and the page".*
- **The 30 days and the 7 days.** Read (`helpers/entity_registry.py:97`,
  `helpers/restore_state.py:33`); not performable on the instance, which
  would need the clock moved.
- **`search/related`** shows who names the object to the owner; that
  dashboards and templates are outside it is inferred from its five calls
  for an entity (`components/search/__init__.py:401-433`).
- **Services beyond the table.** None of their schemas read; that is the
  reason for the table.
- **The schemas of the new-style triggers** (`sun.*`, `zone.*`,
  `homeassistant.*`, `helpers/trigger/entity_trigger.py`): not read;
  refused by the dot.
- **That an automation switched off stays off over a rewrite.** Over a
  deletion and a creation under the same key it was measured on
  2026-12-02. Over a rewrite read to
  the removal (`helpers/restore_state.py:445-459`,
  `components/automation/entity.py:420-421`); the store between was not
  read. To be measured on the owner's instance.
  *Measured on the test instance (Core 2026.12.3), 2026-12-21: an
  automation switched off and rewritten by `automation_update` stayed
  `off`, the new description read back by `automation_get`; deleted
  while off and undone, it came back `off` (ADR 0006, "On a running
  system"). The owner's instance is not measured.*
- **That the inner scene schema refuses keys beyond the five.** Measured
  on `probatio` 0.13.0, Core's pin, in a copy outside Core's tree: an
  inner `Schema` under an outer `ALLOW_EXTRA` refuses an unknown key
  (`notes/adr0008-step2-plan.md`, *Unverified*). Not read in Core's tree.
  The content check refuses such a key anyway.
- **A scene key escaped through Core's own app.** The library routes an
  escaped key into one segment (`notes/adr0008-step2-plan.md` §2), and on
  the owner's instance `a%2Fb` reached the scene view's JSON 404 while
  `a/b` got aiohttp's (measured 2026-12-01); Core's other middlewares
  were not read. The new keys are 32 hexadecimal
  characters and need no escaping.
- **What `platform.async_reset()` does to a scene activation in
  flight.**
- **`async_validate_config_item`** for scripts, beyond the blueprint
  branch. For automations it is read
  (`components/automation/config.py:395-441` @cb180946f06): it raises
  on any error and the view answers 400 with nothing written
  (`components/config/view.py:118-130`).
- **Group-platform entities.** A light or cover group whose entity id is
  `light.*` or `cover.*` may forward a call to its members, and whether
  it does was not read. If it does, a lock cannot hide there, because a
  cover group is a cover, but a cover group of garage doors would need
  its device class. This concerns ADR 0007's control tools as much as
  this ADR.
- **A service that takes an entity by its registry id in a key of its
  own.** The check refuses the entity-id form in `data`; a registry id
  there has no form of its own and is not refused. Whether any service
  resolves one was not read.
- **Which events integrations fire from device input.** That would matter
  only for an `event` trigger, which is refused.

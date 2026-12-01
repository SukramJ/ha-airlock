# ADR 0008, step 5 — the check of a trigger, `wait_for_trigger`, and automations: list and get (R0), create and update (R2)

Plan from Fable (2026-12-01). Home Assistant at core `cb180946f06`,
frontend `baa067c`; repo at `109ea9d`, version `0.33.0-dev`. Core paths
are relative to `homeassistant/`; `cv.` is
`helpers/config_validation.py`. Every line below was read for this plan
unless it says "ADR", "step 3 plan" or "not read". ha-mcp: not
performable, its tree is not on this machine
(`../../GitHub-Ext/ha-mcp` does not exist). Nothing is decided yet: the
open decisions are in section 8.

This plan covers the ADR's step 5 whole: the check of **triggers**
(deferred here by the step 3 plan's decision 2), `wait_for_trigger` as a
step (so scripts get it too), the refusal of blueprints, and the four
automation tools. Where Core at this pin and the ADR's text disagree,
section 1 or 2 says so under **Verdict**.

## 1. What Core does with an automation (read)

- **Endpoint.** `GET`/`POST`/`DELETE /api/config/automation/config/{key}`,
  administrators only (`components/config/view.py:49`, `:90`, `:103`,
  `:147`). The key is any string (`components/config/automation.py:45`).
  The frontend takes the milliseconds of the clock as the key of a new
  automation (`src/panels/config/automation/ha-automation-editor.ts:1073`)
  and posts the config to `config/automation/config/<id>`
  (`src/data/automation.ts:425-429`).
- **The store is a list, found by `id`.** GET returns the item whose
  `id` equals the key (`view.py:218-222`): the config **with `id` in
  it**, as a scene's. A POST **replaces** the whole item
  (`config/automation.py:59-99`, `:95`), where the base view merges
  (`view.py:225-237`).
- **Two places where what is stored is not what was posted.**
  1. The item is built as `{id: key}`, then the ordered keys, then
     `updated_value.update(new_value)` (`config/automation.py:67`,
     `:85`): **an `id` in the body overrides the key.** A POST on key A
     with `id: B` stores an item B; if an item A existed, it is replaced
     by it.
  2. The validator renames the old top-level keys `trigger`,
     `condition`, `action` to `triggers`, `conditions`, `actions` **in
     the posted dict** (`components/automation/config.py:77-82`,
     `:409-410`; `cv.:1098-1110` pops and sets on the value itself), and
     the view stores that dict (`view.py:134-138`).
  **Verdict** against the ADR's *Writing* ("stores it as posted"): true
  for an automation only when the body holds no `id` and none of the
  three old keys. The check refuses both (section 2), so the sentence
  holds for everything ha-airlock posts; the ADR gets the two
  exceptions.
- **A write touches other automations' text.** Every item of
  `automations.yaml` without an `id` gets a random one
  (`config/automation.py:91-92`), and the file is dumped whole
  (`view.py:258-263`): comments are lost.
- **Validation before the write.** `async_validate_config_item`
  (`components/automation/config.py:395-441`) raises on any error and
  the view answers 400 with nothing written (`view.py:118-130`). It runs
  the schema (`:85-105`, `:253`), then the triggers, conditions and
  actions through their own validators (`:268-300`). A config with
  `use_blueprint` is replaced by the blueprint with its inputs
  substituted before any of that (`:210-231`): what is validated and
  later runs is not the text posted. This closes the ADR's *Unverified*
  item on `async_validate_config_item`.
- **Top-level keys** (`config.py:85-105`): `id`, `alias`, `description`,
  `trace`, `initial_state`, `hide_entity` (deprecated, `:87`),
  `triggers` (required), `conditions`, `variables`, `trigger_variables`,
  `actions` (required), and the script keys `mode` (default `single`,
  `:103`), `max`, `max_exceeded` (`helpers/script.py:306-326`, step 3
  plan). `variables` and `trigger_variables` are rendered as templates'
  input (`components/automation/entity.py:503-505`, `:835-841`).
- **Reload.** A task after the answer (`view.py:140-143`) calls
  `automation.reload` with the id (`config/automation.py:21-27`), which
  processes that one automation (`components/automation/services.py:44-54`,
  `util.py:52-65`, `:297-316`). Name and raw config unchanged: nothing
  happens (`util.py:285-294`, `:311-312`). Otherwise the old entity is
  removed and a new one added (`util.py:278-282`). Removal detaches the
  triggers and unloads the action script, which stops its runs
  (`entity.py:604-610`, `helpers/script.py:2280-2291`). Other
  automations are not touched.
- **A new automation is switched on at once.** Without a stored state
  the default is on (`entity.py:433-434`, `const.py:66`); a stored state
  is taken over (`:420-421`). `initial_state`, when set, overrides both
  at every load (`:441-442`): at every restart and every rewrite.
- **It runs without a user.** Every run starts in a new context without
  a user, also when `automation.trigger` calls it (`entity.py:487-489`,
  `services.py:30-41`). The ADR's *Context*, read again at this pin.
- **Entity.** `unique_id` is the key (`entity.py:305`); the platform is
  `automation` (`config/automation.py:31-33`). The name is the alias, or
  `automation <position>` without one (`util.py:85-89`). DELETE removes
  the item and the registry entry (`view.py:147-165`,
  `config/automation.py:29-38`); it calls no reload.
- **The frontend** waits 5 s for the registry entry of a new automation
  (`ha-automation-editor.ts:1091-1108`). It writes `triggers`,
  `conditions`, `actions` (`src/data/automation.ts:48-74`) and, in a
  trigger, the key `trigger`; `platform` is marked deprecated
  (`:98-108`).

**Triggers in Core.**

- **The list.** `TRIGGER_SCHEMA` (`cv.:2012`) takes a list or one item
  (`cv.:317-338`). An item is a trigger, or an object whose only key is
  `triggers` holding a list of triggers (`cv.:1984-2002`): **one level**,
  an item of a sublist must be a trigger. **Verdict** against the ADR's
  "a nested `triggers:` list is checked item by item": right, and one
  level deep is all Core takes.
- **The key.** A trigger names its platform under `trigger` or
  `platform`, never both (`cv.:1932-1955`). Common keys
  (`cv.:1958-1967`): `alias`, `id`, `variables`, `enabled` (boolean or
  template), `note`. `variables` are rendered when the trigger fires
  (`helpers/trigger/__init__.py:539-586`). A disabled trigger is skipped
  when the triggers are attached (`:707-718`); `id` is the trigger's
  name in the run's variables and defaults to its index (`:722`).
- **The platform.** The key up to the first dot names an integration
  whose `trigger` module is loaded; `state`, `numeric_state`, `time`,
  `time_pattern` and `event` are aliases of `homeassistant`
  (`helpers/trigger/__init__.py:164-171`, `:477-501`). A platform is
  read in the old way when it has no `async_get_triggers`, or when the
  key has no dot and its table holds no `_` (`:213-228`, `:518-536`).
- **`sun` and `zone` are no longer old-style at this pin.** Both tables
  hold `_` (`components/sun/trigger.py:610-627`,
  `components/zone/trigger.py:339-345`): the key `sun` is
  `LegacySunTrigger`, `zone` is `LegacyZoneTrigger`. Each takes its
  fields at the top **or** under `options`: the fields are moved into
  `options` unless `options` is there already
  (`sun/trigger.py:589-598`, `zone/trigger.py:104-113`,
  `helpers/automation.py:80-101`). Their base schema also knows
  `target` (`helpers/trigger/models.py:19-26`). **Verdict** against the
  ADR's "under their old key": the key stays, the check takes the form
  with the fields at the top, which the frontend's types write
  (`src/data/automation.ts:159-163`, `:185-190`), and refuses `options`
  and `target`. This closes the ADR's *Unverified* item on
  `move_top_level_schema_fields_to_options`.
- **The seven schemas.**

| Platform | Fields, beside the common ones | Where an entity or a template may stand |
| --- | --- | --- |
| `state` (`components/homeassistant/triggers/state.py:64-106`) | `entity_id` (required), `from`, `not_from`, `to`, `not_to`, `for`, `attribute` | `entity_id`: entity ids or registry ids (`:67`, resolved `:123-126`). `for`: a template too (`:68`, `cv.:808-810`, rendered `:246-247`). `from`/`to` are compared as text (`helpers/event.py:1758-1769`): no entity |
| `numeric_state` (`numeric_state.py:81-105`) | `entity_id` (required), `above`, `below` (one at least, `:101-103`), `for`, `attribute`, `value_template` | `entity_id` as above (`:85-87`, `:115-118`). `above`/`below`: a number or an entity (`:88-93`, `cv.:1617-1620`). `for` and `value_template` (`:94-97`): templates |
| `time` (`time.py:44-91`) | `at` (required, one or a list), `weekday` | `at`: a time, an entity of `input_datetime` or `sensor` (`:44`), an object of `entity_id` and `offset` (`:47-54`), or a template (`:57-64`) |
| `time_pattern` (`time_pattern.py:53-63`) | `hours`, `minutes`, `seconds` (one at least): an integer, `*` or `/n` (`:30-50`) | none |
| `sun` (`sun/trigger.py:576-587`) | `event` (`sunrise`, `sunset`, `cv.:189-191`), `offset` (a period, may be negative) | none; the sun's position comes from Core's location (`:207-216`) |
| `zone` (`zone/trigger.py:72-84`) | `entity_id` (required), `zone` (required), `event` (`enter`, `leave`) | `entity_id`: entity ids or registry ids (`:73`, `:122-125`). `zone`: **any** entity id (`:74`), whose state is read when the trigger fires (`:160`) |
| `homeassistant` (`homeassistant.py:16-21`) | `event`: `start` or `shutdown` | none |

  This closes the ADR's *Unverified* item on the listed triggers'
  schemas: three entity fields take registry ids, four fields take
  templates. The check refuses both by their form.
- **Beside the seven, under the same integrations**:
  `homeassistant.host_reboot_required`, `.restart_required`, `.updated`
  (`components/homeassistant/trigger.py:184-188`), sixteen `sun.*` keys,
  four `zone.*` keys. All carry a dot and are refused with the keys of
  the form `domain.sub` (ADR, *Triggers*).
- **`wait_for_trigger`** (`cv.:2082-2089`): the same `TRIGGER_SCHEMA`,
  `timeout` (a period or a template), `continue_on_timeout` (boolean).
  The step attaches the triggers with the run's variables and waits
  (`helpers/script.py:1516-1572`); without `timeout` it waits without
  end (`:1475-1479`). What fired lands in the variable `wait`
  (`:1544-1553`), which only a template reads.

## 2. The check of a trigger and of an automation (`internal/content`, pure)

`content.Automation(after) (Named, *Refusal)`, in a new
`automation.go`; the triggers in a new `trigger.go`, on the collector
`scriptCheck` already has (`internal/content/script.go:126-132`).
Entities of triggers go to `Named.Read`. Places are written
`triggers[0].entity_id[1]`, `triggers[1].triggers[0].at[0].entity_id`,
`actions[2].wait_for_trigger[0].above`, `conditions[0].entity_id`.

**Top level.** The template scan and the scan for stray entity ids run
over the whole config, as for a script (`script.go:110-120`).

| Key | Verdict |
| --- | --- |
| `alias`, `description` | accepted, text |
| `mode`, `max`, `max_exceeded` | accepted, as a script's (`script.go:34-38`) |
| `triggers` | required, a JSON list, *A trigger* |
| `conditions` | a JSON list, the conditions of step 3 (`script.go:793`) |
| `actions` | required, a JSON list, the steps of step 3 (`script.go:190`) |
| `use_blueprint` | refused (ADR; `config.py:210-231`) |
| `variables`, `trigger_variables` | refused: they feed templates only |
| `trigger`, `condition`, `action` | refused: Core renames them in what it stores (section 1), so the stored text would not be the approved one |
| `id` | refused: it overrides the key (section 1). The tools strip it from what they read; no state holds the key (step 3 plan, section 6) |
| `initial_state` | decision 4 |
| `trace`, `hide_entity`, any other | refused |

**A trigger** is a JSON object with exactly one of `trigger` and
`platform`, a string. An object whose only key is `triggers` is a
sublist: a JSON list of triggers, none of them a sublist. Common keys:
`alias`, `note` (text), `id` (text), `enabled` (a boolean). `variables`
is refused (ADR, *Triggers*), `options` and `target` are refused on
every platform. Each platform has a closed list of keys.

| Platform | Accepted keys | Entities, decided for `read` |
| --- | --- | --- |
| `state` | `entity_id`; `from`, `not_from`, `to`, `not_to`: a string, a list of strings or null, with `attribute` also a number or a boolean; `for`: a literal period (`period`, `script.go:708`); `attribute`: text | `entity_id` |
| `numeric_state` | `entity_id`; `above`, `below`: one at least, a number or an entity of the threshold domains (`thresholdDomains`, `script.go:1003`); `for`; `attribute` | `entity_id`; `above`, `below` when not a number |
| `time` | `at`: one item or a list, each a time `HH:MM` or `HH:MM:SS`, an entity id of `input_datetime` or `sensor`, or an object of `entity_id` and `offset` (a literal period, may be negative); `weekday`: one or a list of Core's weekdays | each entity of `at` |
| `time_pattern` | `hours`, `minutes`, `seconds`: one at least, a JSON integer or a string `*`, `/n` or digits | none |
| `sun` | `event`: `sunrise` or `sunset`, lower case; `offset`: a literal period, may be negative | none |
| `zone` | `entity_id`; `zone`: one entity id; `event`: `enter` or `leave` | `entity_id`; `zone` |
| `homeassistant` | `event`: `start` or `shutdown` | none |
| a key with a dot, `webhook`, `event`, `mqtt`, `conversation`, `tag`, `device`, `template`, `calendar`, `geo_location`, `persistent_notification`, any other | refused: **the default branch** | — |

- An entity position is a string or a list of strings, each one entity
  id of the check's form (`content.go:58`). A registry id is refused by
  that form; Core would take it (section 1).
- A zone trigger's `zone` is any one entity id, as in Core
  (`zone/trigger.py:74`): Core reads that entity's state when the
  trigger fires (`:160`), so it is decided for `read` whatever its
  domain, as the zone condition's is (`script.go:1153-1164`).
- A string of the entity-id form in `from`, `to`, `id`, `alias` or
  `attribute` is refused by the scan step 3 built
  (`strayEntity`, `script.go:624`): Core reads no entity there
  (`helpers/event.py:1758-1769`), and the check does not guess.
- A trigger with `enabled: false` is read and decided like any other:
  the owner can switch it on in the editor without ha-airlock.
- The lock minimum holds for a trigger's entities (ADR, *Throughout*);
  it is the gate's, as for conditions.

**`wait_for_trigger`** leaves `refusedSteps` (`script.go:205-214`) and
becomes a case of `step` (`:219`): the keys `wait_for_trigger` (a JSON
list, *A trigger*), `timeout` (a literal period), `continue_on_timeout`
(a boolean) and the step keys. Its entities go to `Read`. A script may
hold it from this step on; `script_create`'s schema text
(`internal/catalog/scripts.go:60`) says so.

## 3. The tools

| Tool | Tier | Class | Subjects | Endpoints |
| --- | --- | --- | --- | --- |
| `automation_list` | R0 | `read` | listed, entity | `Command("config/entity_registry/list")` |
| `automation_get` | R0 | `read` | named: the automation | `Command("config/entity_registry/get")`, `REST("GET", …/{key})` |
| `automation_create` | R2 | `configure:automation` | created, `Creates: "automation"` | REST GET, REST POST, `Command("config/entity_registry/list")`, `REST("DELETE", …).UndoOnly()` |
| `automation_update` | R2 | `configure:automation` | named: the automation | `Command("config/entity_registry/get")`, REST GET, REST POST |

The path is `/api/config/automation/config/{key}`. An automation is
named by its entity id; the key is the registry entry's `unique_id` and
the platform must be `automation`. New file
`internal/catalog/automations.go`, on the pattern of `scripts.go`; the
id handling (`withoutID`, `scenes.go:299`) is the scene's.
`configure:automation` joins `classNames` (`web/src/api.ts:139-147`),
`classesOf` (`internal/panel/inforce.go:90-102`) and the pages under
`docs/` that list the classes. `contentCheck`
(`internal/gate/content.go:25-34`) gets
`KindAutomation → content.Automation`; the note switch
(`internal/gate/gate.go:812-818`) gets `phrase.AutomationWrite`.

Not in this step: a tool that switches an automation on or off or
triggers it (`automation.turn_on`, `.turn_off`, `.trigger`). They are
control calls on an indirect domain and need their own decision.

## 4. The read side

- **`automation_list`**: registry entries of the domain and platform
  `automation`: `entity_id`, `name`. Filtered per entity for `read`, as
  `script_list`. An automation without an `id` has no registry entry
  and is not listed; it is in `entities_list` by its state.
- **`automation_get`**: the automation is decided for `read` as a named
  subject. The result is `alias`, `description`, `mode`, `max`,
  `triggers`, `conditions`, `actions` (never `id`). The gate passes it
  through `content.Automation` and decides every id in `Control` and
  `Read` for `read`, as for a script. Where the check refuses or one
  entity is not readable, what acts is withheld (decision 3).
- **The gate's withholding is cut for one key today.**
  `withholdUnreadable` (`internal/gate/content.go:108-150`) knows
  `sequence` and `sequence_withheld` by name. It gets a table per kind:
  the keys that act (`script`: `sequence`; `automation`: `triggers`,
  `conditions`, `actions`), the keys that must be there (`sequence`;
  `triggers` and `actions`), the flag. A kind that acts and is not in
  the table withholds everything: fail closed. `script_get`'s answer
  does not change.

## 5. The write side

**Arguments.** `automation_create`: `name`, `triggers`, `actions`,
optional `description`, `conditions`, `mode`, `max`.
`automation_update`: `entity_id` and any of those; a given `triggers`,
`conditions` or `actions` replaces that whole list. `name` is stored as
`alias`. `max_exceeded` is no argument, as for a script
(`scripts.go:63-65`); a stored one stays.

**Plan.** As a scene: an update reads the stored config without `id`
(the state before) and replaces the given fields; a create's state after
is the arguments. The body posted is the state after, byte for byte, and
holds no `id`: Core sets it from the path (`config/automation.py:67`).
The key is on the plan (`Change.Key`,
`internal/catalog/catalog.go:284`).

**The check and the loop** — `decideContent` and `decideNamed`
(`internal/gate/content.go:171-260`), unchanged. Triggers add ids to
`Read` only, so the order per entity is the one step 3 built: lock
minimum → unknown → `Decide` for `rules.Read`. `given`
(`content.go:55-85`) already reads a top-level key; a refusal under
`triggers` the arguments gave names its place, one in a stored list
does not.

**The approval.** Sentence: `phrase.Create`/`phrase.Change` with a noun
`automation` (German "Automation", feminine); a creation names no
entity id, as a scene's (decision 2). Note `phrase.AutomationWrite`,
every sentence of it from section 1: once written, the automation runs
by itself whenever a trigger fires, without a user and without
ha-airlock; a new one is switched on at once; on a change, runs in
progress are stopped; other automations keep running;
`automations.yaml` is written anew, loses its comments, and automations
without an id get one; each entity below is switched or read, with the
rule that allowed it.

**Apply.**

- Create: the key by decision 2. GET answers 404, else nothing is
  written; POST; wait for the registry entry `(automation, key)` with
  `editorEntityOf` (`scenes.go:400-421`); no entry in time is
  `Unconfirmed` (`catalog.go:314-323`), as for a scene and a script.
- Update: POST on the key.
- `Left` is the GET of the key, without `id`.

**Undo.** Of an update: POST of the state before on the recorded key.
Of a create: DELETE, undo-only. Both only while the GET, without `id`,
equals what the journal holds.

## 6. Guards

Served guards run through `startServerIn`
(`cmd/ha-airlock/serve_test.go:97`). The stand-in
(`internal/provision/provisiontest/home.go:73-116`) gets an automation
store that does what section 1 reads: a list found by `id`, a POST
replaces the item and lets a body's `id` override the key, GET returns
`id`, a registry entry `(automation, key)` appears and DELETE removes
it.

**G1 — `TestTriggerCheckKnowsEveryPlatform`** (`internal/content`). The
seven platforms, each with a fixture holding every accepted key, under
`trigger` and under `platform`. Refused rows, copied with their lines:
the eleven named platforms of section 2's last row, one key with a dot
per integration of the seven (`sun.sunrise`, `zone.entered`,
`homeassistant.updated`), an unknown key, both of `trigger` and
`platform`, neither, `variables`, `options`, `target`, a sublist in a
sublist, an unknown key inside each accepted platform.
Bite: the default branch of the platform switch.

**G2 — `TestAutomationCheckFindsEveryTemplateAndEveryEntity`**, the
script's G2 (`internal/content/script_test.go:370`) over automation
fixtures built from G1's and a `wait_for_trigger` step: each string
leaf in turn becomes `{{ x }}`: refused; becomes `lock.front_door`:
refused, or the id is in `Control` or `Read`. Bite: (a) the template
scan at the top of `Automation`; (b) the stray-entity scan there.

**G3 — `TestAutomationCheckRefusesWhatCoreWouldStoreOtherwise`**
(`internal/content`): `id`, `trigger`, `condition`, `action`,
`use_blueprint`, `variables`, `trigger_variables` at the top, each
refused with its reason. Bite: the lookup of the refused top-level
keys.

**G4 — `TestServedAutomationWriteRefusesWhatItCannotRead`** (the ADR's
row 5: one end-to-end test per refusal). Rows: a `webhook` trigger, an
`event` trigger, a `template` trigger, `sun.sunrise`, a trigger with
`variables`, a `wait_for_trigger` holding a `webhook` trigger, a
`shell_command` action, an `automation.trigger` action. Each as a
create and as an update that gives it. Rows from the store only, as an
update of the name alone: an automation with `use_blueprint`; one with
the old key `trigger`. Asserted: refused, the audit row names place and
reason, no POST; the store-only rows answer `storedRefused`. Bite, each
red by itself: the platform lookup; the refusal of `use_blueprint`; the
`wait_for_trigger` case's call of the trigger check.

**G5 — `TestServedAutomationWriteDecidesEveryEntityItNames`.** Read
rows: a trigger's entity a rule denies; one no rule matches; `lock.x`
in a trigger; an unknown entity in a trigger; an entity as `above`; an
entity in `at`; a `zone`; an entity inside `wait_for_trigger`. Control
rows as the script's. *Repeated:* parked, the rule tightened, approved,
repeated: refused, no POST. *Control:* an allowed automation is posted,
the body equals the approved state and holds no `id`, the store holds
one item under the key. Bite: the line that adds a trigger's entity to
`read`; for the control row, `withoutID` on the stored config (without
it the update is refused for its `id`).

**G6 — `TestServedAutomationGetWithholdsWhatItCannotShow`**: a readable
automation; one whose trigger names a denied entity; one with a
`device` trigger; one with a blueprint. Withheld means none of
`triggers`, `conditions`, `actions` in the answer. *Negative control:*
`script_get`'s guard (`cmd/ha-airlock/scripts_test.go:325`) stays
green, unchanged. Bite: the automation row of the gate's table.

**G7 — confinement**: the four tools in
`cmd/ha-airlock/confine_test.go`; a forward DELETE is refused.

**G8 — the shared path**: automation rows in
`TestServedCreationWrittenButNotLoadedIsUndone` and
`TestServedCreationWhoseReadBackFailsIsUndoneByItsKey`
(`cmd/ha-airlock/unconfirmed_test.go:72`, `:185`).

**G9 — `TestScriptCheckKnowsEveryActionKey`** (`script_test.go:133`):
the row `wait_for_trigger` turns to accepted, with a refused row for a
platform off the list inside it. Bite: G4's third line.

`TestEveryCatalogueToolOfAKindThatActsHasAContentCheck`
(`internal/gate/content_test.go:18`) covers `KindAutomation` once the
tools exist. `TestConfigurationThatActsWithoutAContentCheckIsRefused`
(`:38`) stands on `KindAutomation` as the kind without a check
(`:42-45`) and loses its footing in this PR: it gets a kind of the
test's own that acts and has no check, so that the fail-closed branch
of `decideContent` stays bitten. Bite: the `check == nil` branch
(`internal/gate/content.go:175-178`).

## 7. Cut, and the measurement

**One PR** (`0.34.0-dev`, decision 1), its commits in this order: the
trigger check with `wait_for_trigger` (G1, G9); `content.Automation`
(G2, G3); the gate's table for withholding and the kind's wiring; the
four tools, `phrase.AutomationWrite`, `configure:automation` on the
page (G4–G8).

The gate, the declarations, the stand-in's wiring in the composition
root's tests and the phrase are the coordinating session's work.
`trigger.go` and `automation.go` with G1–G3 can go to `impl` and
`guard`: they are pure, and Fable reads them before the merge. The PR
also carries: `docs/tools.md` regenerated, `CHANGELOG.md`, the tool
counts in `CLAUDE.md`, `docs/changing-configuration.md` and
`docs/rules.md`; ADR 0008's *Triggers* (the forms of section 2, one
level of sublist), *Writing* (the two exceptions of
section 1), *Order of building* and *Unverified*.

**Measured on the owner's instance** after the PR. Proposed object
(decision 5): a new automation "ha-airlock test automation",
`mode: single`:

- trigger: `state` of `input_boolean.ha_airlock_test`, `to: "on"`;
- actions: a `delay` of 10 s, then `input_boolean.turn_off` on
  `input_boolean.ha_airlock_test`.

It reads and switches the sanctioned helper only, fires only when that
helper goes `on`, and cannot loop: its own `off` matches no trigger.
Rules for every client: `configure:automation` (ask, subject
`domains: ["automation"]`), `control` (allow) and `read` (allow) on the
helper. `read` is new against the script measurement: the helper stands
in a trigger.

0. Read-only, before: all automation entity ids; the helper's state,
   switched `off` if it is `on`. The owner is told that
   `automations.yaml` loses its comments and that automations without
   an id get one, and agrees first.
1. Create: parked; the page shows the sentence, the difference, the
   helper with its rule once as read and once as switched, the note.
   Approved, repeated: the entity appears with the state `on`;
   `automation_get` equals the approved state.
2. Negative controls, each refused before it parks, with its place, and
   the automation list afterwards equals step 1's: a second trigger
   entity no rule opens; a `webhook` trigger; `{{ }}` in `for`; a
   trigger with `variables`; a `wait_for_trigger` holding an `event`
   trigger.
3. It runs: the helper is switched `on` with `input_boolean_turn_on`.
   `last_triggered` is that moment; the helper is `off` 10 s later.
   Read with the measurement token: the `off` state's `context.user_id`
   is null — the ADR's "runs without a user". *Control:* the `on`
   state of the same helper carries ha-airlock's user id.
4. A write stops the run: a rename is parked and approved; the helper
   is switched `on`; the call is repeated within the 10 s. The helper
   is still `on` after 10 s. *Control:* step 3. The helper is switched
   `off` again.
5. Off stays off over a write: the owner switches the automation off in
   Home Assistant's UI; the name is changed back, approved. The
   automation is still `off`; the helper, switched `on`, stays `on`.
   The owner switches the automation on again. This measures what
   section 1 reads only to the removal (*Unverified*).
6. `wait_for_trigger`: an update replaces the delay by
   `wait_for_trigger` on `time_pattern` with `seconds: "/10"`. Twice,
   at different seconds, the helper is switched `on`: both times it
   goes `off` at a second divisible by 10. *Control:* step 3's `off`
   came 10 s after its `on`, on no boundary.
7. Undo of the updates, then of the create: GET 404, the entity and its
   registry entry are gone; the helper, switched `on`, stays `on`.
8. After: the automation entity ids equal step 0; the helper as before
   step 0; the three measuring rules are removed.

Not performable on the instance: a write that Home Assistant stores and
does not load (G8 on the stand-in is its only proof); a body's `id`
overriding the key (it would need a write ha-airlock does not make).

## 8. Decisions for the owner

1. **The cut.**
   - *One PR* (`0.34.0-dev`), the commits in section 7's order
     (recommended). Unlike step 3 there is no change to the shared path
     to prove first; the trigger check alone ships one new step for
     scripts and nothing that shows what an automation does with it.
   - *Two PRs*: A the trigger check with `wait_for_trigger` in scripts
     (measurable on the test script), B automations. A smaller first
     read for the Fable review; one more round of deploy and measure.
2. **The key of a new automation.**
   - *32 random hexadecimal characters from the server*, as scenes
     (recommended). The key names nothing the owner sees: the entity id
     comes from the name, not from the key. A key the client chooses
     would be an input with no meaning and one more thing to bind.
   - *The clock's milliseconds*, as the frontend
     (`ha-automation-editor.ts:1073`): looks like an editor's
     automation; two creations in one millisecond collide.
   - *The client gives it*, as scripts: there the key is the entity id,
     here it is not.
3. **`automation_get` when it cannot be shown.**
   - *Withhold `triggers`, `conditions` and `actions` together and say
     `content_withheld: true`* (recommended). The check stops at its
     first refusal, so it cannot vouch for the parts it did not reach;
     and an update replaces whole lists, so a part shown would be a
     part written back.
   - *Withhold each list by itself*: more to see, but it needs three
     runs of the check and a verdict per list that today's check does
     not give.
   - *Refuse the automation.*
4. **`initial_state`.**
   - *Not accepted* (recommended). Set to `true` it switches the
     automation on again at every restart and every rewrite, over the
     owner's switch (`entity.py:441-442`): the owner's "off" would not
     hold for something the client wrote. Whether an automation is on
     is the owner's, in Home Assistant.
   - *`false` only*: a creation that starts switched off; it also
     switches off, at every restart, what the owner switched on.
   - *Both values*: Core's schema as it is.
5. **The object of the measurement, and what makes it safe.**
   - *The proposal of section 7, created switched on* (recommended): it
     is safe by what it holds, the sanctioned helper in the trigger and
     in the action and nothing else, and it shows the product's real
     path, an automation that runs from the moment it is approved.
   - *The same, created with `initial_state: false`* and switched on by
     the owner for the steps: needs decision 4's second option.
   - *Another object the owner names.*

Settled in this plan, with their reasons in sections 1 and 2, and not
asked again: `variables` in a trigger and at the top refused (ADR;
prior decision 6); `for`, `id`, `enabled` as a boolean and
`condition: trigger` accepted (literals; step 3 built the last);
`mode`, `max`, `max_exceeded` as a script's; both `trigger` and
`platform` read, the old top-level keys and `id` refused (Core's store);
`sun` and `zone` with their fields at the top; the lock minimum in
triggers (the owner's wording, ADR).

**Decided by the owner on 2026-12-01**, all five as recommended:
(1) **one PR** (`0.34.0-dev`), the commits in section 7's order;
(2) the key is **32 random hexadecimal characters from the server**;
(3) `automation_get` **withholds `triggers`, `conditions` and `actions`
together** and says `content_withheld: true`; (4) `initial_state` is
**not accepted**; (5) the measurement object of section 7, **created
switched on**.

## 9. Better than others, better than before, the right cut

- **Than the comparison targets.** Core's editor stores any automation
  an administrator posts, from 62 trigger integrations (ADR, *Context*;
  not counted again), and the automation then runs without a user
  (`entity.py:487-489`). Core has no line that asks what a trigger may
  watch. ha-mcp: not performable, its tree is not on this machine.
- **Than before.** ha-airlock wrote no automation, and a script could
  not wait for anything but a delay. The check now reads the last open
  set of the ADR: a trigger is one of seven platforms whose every field
  is known, and each entity it watches is decided like any read. Two
  properties come from reading Core's store instead of trusting the
  ADR's sentence about it: the body can never move an automation to
  another id, and what is approved is what is stored, also for the keys
  Core renames.
- **The right cut.** A trigger is checked in one place and used in two,
  the top of an automation and `wait_for_trigger`, so no step reads a
  weaker list. The automation's check is the script's steps and
  conditions with a trigger list in front: one collector, one loop in
  the gate, nothing new between check and rules. The gate's withholding
  becomes a table per kind in place of a key by name, which is the form
  the page's flagging (step 6) needs as well. Tools that switch or
  trigger an automation stay out: they are control of an indirect
  domain, a different question from writing one.
- **Is it the best architecture?** For the first cut, yes, with one
  cost stated: most automations the editor wrote hold a device trigger
  or a template and are withheld and not changeable. That is the ADR's
  decision 6, not this step's.

## Unverified

- **Which entity id Core gives an automation**: the entity platform was
  not read. Read: the name is the alias (`util.py:85-89`) and the
  unique id is the key. The create waits for the registry entry by the
  unique id and reports the entity id it finds.
- **That an automation switched off stays off over a rewrite.** Read:
  removal hands the last state to the restore store
  (`helpers/restore_state.py:445-459`), and the new entity takes a
  stored state over (`entity.py:420-421`). The store between the two
  was not read. Measured in step 5 of section 7.
- **That DELETE stops a loaded automation.** The hook removes the
  registry entry (`config/automation.py:29-38`); that this removes the
  running entity is the entity registry's, not read. Measured in step 7.
- **`er.async_validate_entity_ids`** (`state.py:123-126`): taken by its
  name to resolve registry ids; not read. The check refuses a registry
  id by its form either way.
- **That the legacy `sun` and `zone` triggers refuse `target`**: their
  own schemas list `options` only (`sun/trigger.py:585-587`,
  `zone/trigger.py:80-84`); that the schema refuses an extra key is the
  library's default, measured for the scene schema only
  (`notes/adr0008-step2-plan.md`). The check refuses `target` anyway.
- **`SCRIPT_VARIABLES_SCHEMA`, `TRACE_CONFIG_SCHEMA`,
  `blueprint.is_blueprint_instance_config`**: not read; all three keys
  are refused.
- **`cv.time`, `cv.time_period`, Core's weekdays**: the check passes
  these literals in the forms above to Core's validation, which refuses
  before it stores (`view.py:118-130`). A mismatch is a 400 with
  nothing written.
- **The new-style triggers** (`sun.*`, `zone.*`, `homeassistant.*`,
  `helpers/trigger/entity_trigger.py`): their schemas not read; refused
  by the dot.
- **Whether `Kind.Acts()` can hold for a kind a test makes up**
  (`internal/catalog/catalog.go:61-63`): it names the three kinds, so
  the new footing of the fail-closed guard may need a seam there. Not
  read beyond these lines.
- **The 62 trigger integrations** of the ADR: not counted at this pin.
- **`helpers/script.py:306-326`** and the conditions' lines: taken from
  the step 3 plan, read there at the same pin, not again.
- **How long the reload of one automation takes**, and whether the
  owner's `automations.yaml` holds items without an id: not measured;
  the owner is asked before step 1.
- **How ha-mcp writes automations**: not performable.

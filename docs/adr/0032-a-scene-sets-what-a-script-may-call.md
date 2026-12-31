# ADR 0032 — A scene sets what a script may call

Status: accepted, 2026-12-17 (0.86.0-dev tools, 0.87.0-dev write,
0.88.0-dev run; T10,
[`notes/scene-services-plan.md`](../../notes/scene-services-plan.md)).
Amends ADR 0008 (*Scenes*), ADR 0026 decisions 4–5, ADR 0027 decision 1
and ADR 0031 decisions 1, 4 and 6. The reference facts were read by
Fable at core `4bd327bcfb7` and frontend `8d1d3f08a2`; paths without a
prefix are relative to `homeassistant/`. Every Core fact is read from
source, not measured, unless the section *Measured* says otherwise.

## Context

ADR 0031 closed one domain: a scene's media player sets only what a
tool may set. Every other member was still decided as ADR 0008 decides
it, as an entity for `control`, whatever its entry held. A script is
decided by the services it calls (ADR 0027). The two doctrines
differed, and a scene reached by the rules alone what no script may
call.

How Core activates a scene:

- Each entry is reproduced through the `reproduce_state` platform of
  its entity's domain; a domain without one gets a warning and no call
  (`helpers/state.py:43-62`). Any integration may ship the platform, a
  custom one included (`:45-55`). 25 integrations under `components/`
  ship one; `valve`, `input_button`, `siren` and `button` do not.
- An entry is a state, a boolean read as on/off, or an object whose
  other keys are attributes (`components/homeassistant/scene.py:44-68`).
- **The state alone reaches services no tool called.** A counter's
  state calls `counter.set_value`
  (`components/counter/reproduce_state.py:38-45`), a panel's
  `triggered` calls `alarm_trigger`
  (`components/alarm_control_panel/reproduce_state.py:63-64`), a
  cover's open or close on a cover that states tilt features calls the
  tilt services too (`components/cover/reproduce_state.py:123-131`,
  `:151-158`), a timer's `active` calls `timer.start`
  (`components/timer/reproduce_state.py:52-61`).
- **Attributes call services of their own:** `options` on an
  `input_select` calls `set_options`, which replaces the helper's
  options (`components/input_select/reproduce_state.py:40-48`,
  `components/input_select/entity.py:95-119`); a climate device's
  presets, fan, swing and horizontal swing modes and its range pair, a
  fan's preset, direction and oscillation, a humidifier's mode, a
  cover's tilt position each have a service (the plan's §2 table, each
  line read).
- A select's state calls `select.select_option` only where the entity
  lists it among its live options, and nothing otherwise
  (`components/select/reproduce_state.py:29-39`).
- The frontend's scene editor stores every attribute of the captured
  state (frontend `src/panels/config/scene/ha-scene-editor.ts:1250-1255`)
  and brings every entity of an added device that has no entity
  category, is not hidden and is not of an ignored domain (`:742-756`,
  `src/data/scene.ts:12-32`). A scene made in the UI usually carries
  these attributes (inferred, not measured).

## Decision

1. **An entry is what Core calls for it** (T11, T14; amends ADR 0008
   *Scenes* and ADR 0031 decision 1). One table,
   `reproduceTable` (`internal/content/reproduce.go`), holds Core's 25
   reproduce platforms: per domain the literal states and the services
   they call, a state passed on as a value, and the attributes with
   their service, key and null rule, each with its Core line. The media
   player's six attributes of ADR 0031 are its row. `content.Scene`
   decides every call an entry makes by the known services of ADR 0027
   (`knownServices`): a call no tool makes, or a key no tool sends, is
   refused at its place in a write and makes a run not read whole —
   waiting locally, refused to the remote profile. A later tool opens a
   state or an attribute by joining `knownServices`, with no scene code.
2. **Eleven tools so that ordinary UI scenes run by the rules** (T12,
   owner chose (b); amends ADR 0027 decision 1, whose table grows from
   47 to 58 services). `climate_set_preset_mode`, `_set_fan_mode`,
   `_set_swing_mode`, `_set_swing_horizontal_mode`,
   `fan_set_preset_mode`, `fan_set_direction`, `fan_oscillate`,
   `humidifier_set_mode`, `cover_open_cover_tilt`,
   `cover_close_cover_tilt`, `cover_set_cover_tilt_position`. A mode or
   preset is text of the option shape, shown as sent; Core checks a
   climate device's and a fan's against the entity's lists
   (`components/climate/entity.py:446-466`,
   `components/fan/entity.py:114-136`), a humidifier's mode reaches its
   integration unchecked (`components/humidifier/entity.py:162-164`); a fan's
   direction is one of `forward` and `reverse` (T23).
   `alarm_trigger`, `alarm_arm_custom_bypass`, `set_options`,
   `play_media` and the domains without a tool (`number`, `select`,
   `text`, `input_text`, `input_datetime`, `timer`, `vacuum`,
   `water_heater`, `remote`, `counter.set_value`) get none.
3. **What depends on the live entity is answered by the gate** (T13,
   owner chose (b); T24). A dropdown helper's `options` are answered
   from the helper's own (`Named.Options`): equal, they change nothing
   in Core and run by the rules; different, they are refused in a
   write, wait at a run with the helper marked, and are refused to the
   remote profile. A select's state is answered from the entity's live
   `options` (`Named.Choices`): not listed, Core calls nothing and the
   entry runs by the rules; listed, it is the call no tool makes. A
   select whose options cannot be read fails closed, stricter than
   Core. For `counter`, `number` and `input_number`, `unknown` and
   `unavailable` call nothing, as Core's own parse refuses them
   (`components/counter/reproduce_state.py:28-32`,
   `components/number/reproduce_state.py:28-34`,
   `components/input_number/reproduce_state.py:30-36`). The answers are
   `ContentFact.Entries` (entity, what was answered, whether it holds),
   an additive field of the audit facts.
4. **A domain outside the table** (T15) passes only if it is in a
   pinned list of Core domains without the platform (`unreproduced`:
   the entity platforms without the file, `scene` left out and refused
   as indirect, plus `input_button`,
   `schedule`, `zone`, `person`, `sun`); any other domain is refused,
   since a custom integration may ship a reproduce the gate cannot
   read.
5. **Core's own reading, stated where it is departed from.** A null
   attribute is absent exactly where Core's line tests `is not None`,
   and otherwise counts as the call (T17). A state Core ignores calls
   nothing and passes (T18). *Amended 2026-12-31:* it is refused, and a run
   is not read whole: a state the table does not name may be one a later
   Core calls a service for. `unknown` and `unavailable`, which Core
   writes itself and calls nothing for, still pass, and so does an
   attribute the table does not name, since the scene editor captures
   every attribute of an entity. A fan's `percentage` and `preset_mode`,
   which Core sends inside `turn_on` when the fan is off
   (`components/fan/reproduce_state.py:62-75`), are decided as
   `set_percentage` and `set_preset_mode`, the tools of the same
   effect (T16). An attribute is checked whatever the state (T22, as
   ADR 0031 decision 2). A state Core passes as a value is decided
   whatever its form: Core's parse is not copied, except the static
   `unknown`/`unavailable` of decision 3.
6. **The run reads the editor's file where the table says it must**
   (T19; amends ADR 0026 decision 4 and ADR 0031 decision 4).
   `content.SceneEntryDecides` names the members whose domain can reach
   a service or key no tool has, an answer (source, options, a select's
   state), a value the tool could not send (`input_number`'s `"nan"`,
   which Core's `float()` takes), or a domain not read. A scene with
   such a member is read from the editor's file (`readSceneEntries`,
   `internal/gate/run.go`), under ADR 0031 decision 5 (a 404 or members
   that differ: not read whole). A scene of switches, lights and
   toggles makes no new read, and an included-YAML scene of them keeps
   running by the rules.
   *Amended 2026-12-31:* a scene with a lock or a cover is read from the
   file as well (`content.SceneEntryShown`), for the owner to be shown the
   state it sets (ADR 0026, decision 5). That read decides nothing: where
   the file holds no such scene or cannot be checked, a scene the rules
   allow runs as before, and one that waits for the owner is not read
   whole, since the owner cannot be shown what they approve.
7. **Binding** (T20; amends ADR 0026 decision 5 and ADR 0031
   decision 6). Where the file is read, the SHA-256 of its whole
   `entities` object is the scene's `ContentFact.Hash`; a changed state
   or attribute asks again. A scene callee's hash covers it, and its
   answers are the caller's.
8. **The table is pinned** (T21). `TestSceneReproduceTableIsCores`
   holds a copy; `internal/content/testdata/core-reproduce.pin` holds
   the 25 files' git blob hashes at the pin, and
   `TestCoreReproduceFilesAreThePinned` compares them and the file list
   with `../core` when `HA_CORE_DIR` is set (skipped in CI).

### Guards

- `TestControlToolsAreExactlyTheDeclaredServices`,
  `TestTheContentCheckKnowsExactlyTheControlToolsServices`
  (`internal/catalog`).
- `TestSceneRefusesWhatNoToolCalls`, `TestSceneReproduceTableIsCores`,
  `TestCoreReproduceFilesAreThePinned`,
  `TestSceneOfAnUnreadDomainIsRefused`,
  `TestSceneNullAttributeIsReadAsCoreReadsIt`,
  `TestSceneReturnsTheOptionsItSets`,
  `TestSceneReturnsTheSelectStateItSets`,
  `TestSceneEntryDecidesWhereTheRulesAloneCannot` (`internal/content`).
- `TestServedSceneWriteWithOtherOptionsIsRefused`,
  `TestServedWrittenSceneIsFlaggedForARefusedState`,
  `TestServedSceneThatTriggersAnAlarmIsUnread`,
  `TestServedSceneSettingOtherOptionsWaits`,
  `TestServedSceneSettingASelectStateItListsWaits`,
  `TestSceneOfSwitchesReadsNoFile`,
  `TestAnApprovedSceneDoesNotRunAChangedState`,
  `TestServedScriptCallingASceneThatSetsACounterWaits`
  (`cmd/ha-airlock`).

Each bit when its line was removed (PR #313, #315, #316).

## Consequences

- A scene that sets a counter, a timer, a text, a number, a vacuum, a
  water heater, a remote, a climate's range pair, other options on a
  dropdown, a select state its entity lists or `triggered` on a panel
  waits for the owner, and a client of the remote profile is refused
  it. Before, all of these but the panel ran by the rules for
  `control` of the member alone (measured for options and a counter,
  *Measured*); the panel, under the lock minimum, waited for an
  approval that did not say it triggers.
- A UI scene with thermostat presets and modes, fan presets, direction
  and oscillation, humidifier modes or tilting covers runs by the rules
  through the eleven tools (measured for a climate preset).
- Scenes ha-airlock wrote that hold a refused state or attribute are
  flagged; an update without `entities` is answered as stored-refused
  and a delete is refused until it is gone, as ADR 0030 and 0031
  accepted. A scene of such members in an included file or a package
  (404) becomes not read whole; before, only one with a media player
  did. Step 0 counted the owner's scenes before the run changed,
  read-only: three, two MQTT scenes without stored configuration or
  members, one UI scene of 12 lights and two Zigbee effect selects at
  `unknown`, which run by the rules under decision 3.
- **Limits.**
  - Core exposes no loaded scene states (ADR 0031 decision 5): a hand
    edit not yet reloaded is not seen.
  - The table is a copy; the drift check runs only beside a Core
    checkout. A custom integration that ships a reproduce for a domain
    in `unreproduced` is not detected (unverified).
  - Decision 5's fan equivalence is stated, not Core's literal call.
  - A value's form (a range, a type) is not checked at the run of a
    scene decided from its state alone; Core's schema refuses it.
  - A select or a dropdown's answer is read before the run; an entity
    that lists a state only later acts when Home Assistant itself runs
    the scene.
  - A bare fan `on` reaches `fan.set_direction` and `fan.oscillate`
    with None where the entry holds them null and they differ from the
    current (`components/fan/reproduce_state.py:93-97`); both are
    known, Core's schema refuses None (`components/fan/services.py:60`,
    `:66`). The `input_datetime` row lists the key
    `datetime` only; its service is unknown either way.
  - From PR 1 (T23): an MQTT fan whose integration states another
    direction (`components/mqtt/fan.py:426-432`) cannot have it set,
    failing closed; a script's `humidifier.set_mode` takes any JSON
    string, which the integration answers; a script's
    `fan.set_direction` without data reaches Core, where the field is
    optional (`components/fan/services.py:66`).
  - A media player's `media_content_type` and `media_content_id` are
    each refused alone, though Core calls `play_media` only with both
    (unchanged from ADR 0031).
- **Not closed here:** tools for the new domains of decision 2, a
  breadth slice of its own; each opens its scene entries by joining
  `knownServices`.

## Measured

On the test instance, 2026-12-17 (Core 2026.12.2). Objects created for
the measurement: `input_select.m33_sel` (options `["a","b"]`),
`counter.m33_c`, `timer.m33_t`; the demo's `climate.ecobee` (presets
`home`, `eco`, `away`), `select.speed` and
`alarm_control_panel.security` were used as they are. Rules added:
`control` allowed on those entities and the `m33_*` scenes and script
for every client, `control` and `read` on the same for the remote
profile, `configure:scene` asked. A client of each profile was approved
before and again after the update. Scenes, the script, the helpers and
the rules were removed afterwards (rule set back to `454b1481…`), the
climate's preset set back to `home`. The negative control ran on
0.85.0-dev, the rest on 0.88.0-dev.

The scene `m33_s` sets `input_select.m33_sel: {state: x, options: [x,
y]}` and `counter.m33_c: "7"`; the state `x` (plan §6 named `a`) is an
option of the new list, since Core selects it after `set_options`
(`components/input_select/reproduce_state.py:40-61`).

- **Negative control** (0.85.0-dev). `scene.m33_s`, written with the
  admin token, activated by the remote client and then the local one
  without an approval: both times the helper's options became
  `[x, y]`, its state `x`, the counter 7. `scene_create` with the same
  entries waited and was written once approved.
- **A write** (0.88.0-dev). `scene_create` with options `[x, y]` was
  refused at `entities["input_select.m33_sel"].options`; a counter
  state at `entities["counter.m33_c"]` ("no tool of ha-airlock calls
  counter.set_value"), a timer's `active` (`timer.start`) and the
  panel's `triggered` (`alarm_control_panel.alarm_trigger`) each at
  their entity; nothing waited. With the helper's own options
  `[a, b]` it waited and was written once approved. The written view
  flagged the scene written on 0.85.0-dev, `content_refused` at
  `entities["counter.m33_c"]`, and showed the new one `allowed`.
- **A run.** `scene.m33_s` was refused to the remote client
  (`remote_profile`, "cannot read everything"); locally it waited, the
  approval naming both members and saying ha-airlock cannot read
  everything it does; options and counter were untouched until the
  approval, and the repeated call set them.
- **Binding.** Approved, the scene changed to `counter.m33_c: "8"`
  waited again with nothing touched; changed back to `"7"`, the same
  approval ran it.
- **Options alone.** A scene with only the other options was refused
  remotely ("the scene sets other options on input_select.m33_sel than
  it holds"); locally it waited, the approval "Activate scene.m33_p,
  which sets each entity listed below" marking the helper; the facts
  hold `{input_select.m33_sel, options, Holds: false}`. With the
  helper's own options it ran at once for the remote client, facts
  `Holds: true`.
- **A select** (T24). `select.speed: unknown` ran at once for the
  remote client (`{select.speed, state, Holds: true}`), the entity
  untouched; `light_speed`, which it lists, was refused remotely
  ("… which Home Assistant selects through select.select_option, which
  no tool of ha-airlock calls") and waited locally with the entity
  marked, facts `Holds: false`.
- **A tool of decision 2.** `climate.ecobee: {state: heat_cool,
  preset_mode: eco}` ran at once for the remote client and set the
  preset to `eco`. The control: with `target_temp_high` and
  `target_temp_low` it was refused remotely, nothing set.
- **A callee.** `script.m33_k` activating `scene.m33_s` was refused
  remotely and waited locally, naming the scene's members, the helper
  and the counter untouched; activating the scene with the helper's own
  options, it ran at once for the remote client, its facts holding the
  scene's hash and `{input_select.m33_sel, options, Holds: true}`.
- **Not measured:** the 404 of ADR 0031 decision 5 for a non-player
  member (`TestServedSceneWhoseFileDiffersFromItsStateIsUnread` pins it
  for a player only; for other members it is the same read, not pinned
  on its own); the eleven
  tools other than a climate preset within a scene (pinned by the
  served tests of PR 1).

Had the claim been false, the run of `scene.m33_s` on 0.88.0-dev would
have changed the options and the counter without an approval, as the
negative control did.

## Better than others, better than before, the right cut

**Better than the comparison targets.** Core reproduces whatever an
entry holds (`helpers/state.py:27-68`). ha-mcp: not re-read,
unverified.

**Better than before.** A scene could rewrite a helper's options, set a
counter or drive a vacuum by the rules for `control` of the member
alone, and trigger a panel after an approval that did not say so. Now a state or an attribute means in a scene what
its service means in a script, and the doctrine difference between ADR
0008 and ADR 0027 is gone.

**The cut.** One table says what Core calls; `knownServices` says what
may be called; the gate answers what depends on the live entity (a
source, a helper's options, a select's state). A new tool opens a
script and a scene with one row. The file is read only where the table
says a member can reach more than a known service.

**Is it the best architecture?** For the check, yes. The limits that
stay come from Core, which exposes no loaded scene states, and from the
table being a copy, now with a drift check that runs beside a Core
checkout.

# Plan: a scene sets what a script may call (T10, ADR 0032)

Planned by Fable on 2026-12-17 at `9e2d9ec` (branch
`docs/scene-services-plan`), against Core `4bd327bcfb7` and frontend
`8d1d3f08a2`. Nothing was run or measured for this plan. Core paths are
relative to `homeassistant/`, frontend paths to `src/`. Follows
[scene-source-plan §2 and T10](./scene-source-plan.md) and ADR 0031,
*Consequences*, "Not closed here".

Two points went to the owner on 2026-12-17: **T12** (new tools, a
scope question) and **T13** (a new answered fact in the audit record).
The owner chose the recommendation for both. Everything else is decided
by default (recommendation).

## 1. Facts

**Read in Core (`4bd327bcfb7`):**

- A scene reproduces each entry through the `reproduce_state` platform
  of the entity id's domain; a domain whose integration has none gets a
  warning and no call (`helpers/state.py:43-62`). Any integration may
  ship the platform, a custom one included (`:45-55`).
- 25 integrations under `components/` have a `reproduce_state.py`
  (`ls`, at the pin): alarm_control_panel, alert, automation, climate,
  counter, cover, fan, group, humidifier, input_boolean, input_datetime,
  input_number, input_select, input_text, light, lock, media_player,
  number, remote, select, switch, text, timer, vacuum, water_heater.
  `valve`, `input_button`, `siren` and `button` have none.
- A scene entry's state is a string, a boolean read as on/off, or the
  entry is refused; every other key is an attribute
  (`components/homeassistant/scene.py:44-68`).
- The reproduce tables are in §2, each line read.
- **The state alone reaches services no tool calls.** A cover entry
  with only a state calls, on a cover that states tilt features,
  `close_cover_tilt` / `open_cover_tilt` or `set_cover_tilt_position`
  beside the open or close (`components/cover/reproduce_state.py:123-131`,
  `:151-158`; features from the live state, `:202-210`). A counter's
  state calls `set_value` (`components/counter/reproduce_state.py:38-45`),
  a panel's `triggered` calls `alarm_trigger`
  (`components/alarm_control_panel/reproduce_state.py:63-64`).
- **A fan's speed goes inside `turn_on` when the fan is off:**
  `percentage` and `preset_mode` become arguments of `fan.turn_on`
  (`components/fan/reproduce_state.py:62-75`); when the fan is on they
  are `set_percentage` / `set_preset_mode` (`:84-87`).
- **Null attributes.** Climate skips an attribute that is None
  (`components/climate/reproduce_state.py:48`, `:62-66`, `:78-79`,
  `:86-87`, `:94-96`, `:104-105`), light too
  (`components/light/reproduce_state.py:131`, `:155-156`), fan's speed
  and preset (`components/fan/reproduce_state.py:74`, `:85-86`), a water
  heater's two (`components/water_heater/reproduce_state.py:86-87`,
  `:105`). Climate's `humidity` (`:111`), humidifier's `mode` and
  `humidity` (`components/humidifier/reproduce_state.py:78`, `:86`), a
  fan's `direction` and `oscillating` (`:93-97`), `options`, `duration`
  and `fan_speed` are tested for presence or difference only.
- `input_select.set_options` replaces the entity's options in memory
  and, where the current option is not among them, selects the first
  (`components/input_select/entity.py:95-119`). An equal list changes
  nothing (`:109-119`). The stored helper configuration is applied by
  `async_update_config` (`:122-127`); that `set_options` does not write
  the store is inferred from `:95-119`, not read further.
- The reproduce calls `set_options` whenever the entry holds `options`
  and state or options differ from the current
  (`components/input_select/reproduce_state.py:31-48`).
- A climate's state holds `temperature`, `target_temp_high`,
  `target_temp_low`, `humidity`, `fan_mode`, `preset_mode`, `swing_mode`
  and `swing_horizontal_mode` where it has the feature, also when the
  value is None (`components/climate/entity.py:219-262`). A fan's state
  holds `direction`, `oscillating`, `percentage`, `preset_mode`
  (`components/fan/entity.py:249-262`).
- Climate's mode services are registered at
  `components/climate/services.py:216-249`.

**Read in the frontend (`8d1d3f08a2`):**

- The scene editor stores every attribute of the captured state beside
  the state (`panels/config/scene/ha-scene-editor.ts:1250-1255`).
- A device added to a scene brings every entity of it that has no
  entity category, is not hidden and is not of an ignored domain
  (`:742-756`; the list, `data/scene.ts:12-32`). `number`, `select`,
  `climate`, `fan`, `cover`, `input_select` are not ignored.

**Read in this repo (`9e2d9ec`):**

- `content.Scene` checks the state's kind, templates, the indirect
  domains, and a media player's six attributes
  (`internal/content/content.go:153-200`, `:210-262`, `:267-282`). No
  other domain's state or attribute is read.
- `knownServices`, 47 entries, is what a script may call
  (`internal/content/services.go:82-142`); a guard holds it equal to
  the control tools
  (`internal/catalog/contentservices_test.go:22`).
- `alarm_trigger` and `alarm_arm_custom_bypass` are deliberately not
  offered (`internal/catalog/control.go:535-545`).
- The run reads the scene file only where a member is a media player
  (`internal/gate/run.go:112-116`, `:120-122`, `readScenePlayers`
  `:138-173`) and hashes the players' entries only (`playersHash`,
  `:178-201`). A scene callee goes through the same read
  (`internal/gate/follow.go:178-193`).
- The write answers `named.Sources` for every kind
  (`internal/gate/content.go:286-309`; `answerSources`,
  `internal/gate/sources.go:103-110`); a refusal in the stored state is
  answered `storedRefused` (`content.go:129-132`, `:293-295`); the
  written view flags any check refusal
  (`internal/gate/written.go:556-559`).
- `RunContent` names the file read "for a scene that sets a media
  player" (`internal/catalog/catalog.go:664-668`); the scene tools'
  description names the media-player rule
  (`internal/catalog/scenes.go:53`).
- A lock or a panel in a scene: refused in a write, raised to `ask` at
  a run and refused to the remote profile (ADR 0008, *Scenes*; ADR
  0026, decision 3; not re-read in code for this plan).
- `config.yaml:10`: `version: "0.85.0-dev"`.

**Inferred, not measured:** a UI-made scene with a thermostat that has
presets or fan modes carries them, one with a dropdown helper carries
`options`, one with a tilting cover `current_tilt_position`.

**Unverified:** the media player's reproduce lines (taken from ADR
0031, not re-read); that Core checks a preset, fan, swing or humidifier
mode against the device's list; which attributes a humidifier's, a
cover's, a vacuum's and a water heater's state carries; the full list
of Core entity domains without a reproduce platform; which entities the
test instance has beyond `m32_player`; ha-mcp's behaviour.

## 2. The reproduce tables and what a script may call today

"Known" cites `internal/content/services.go`. Lines are in each
domain's `components/<domain>/reproduce_state.py`.

| Domain | State → service | Attribute → service (key) | A script may call it today |
| --- | --- | --- | --- |
| `alarm_control_panel` | `armed_away`, `armed_home`, `armed_night`, `armed_vacation`, `disarmed` → their service (`:51-62`); `armed_custom_bypass` → `alarm_arm_custom_bypass` (`:53-54`); `triggered` → `alarm_trigger` (`:63-64`); other states nothing (`:39-43`) | none | five yes (`:127-131`); bypass and trigger no (`control.go:544-545`) |
| `alert` | on/off → `turn_on`/`turn_off` (`:42-46`) | none | no |
| `automation`, `group` | (`automation :48-51`; group forwards to members, `group/reproduce_state.py:20-34`) | | refused already as indirect (`content.go:124`) |
| `climate` | a state among `HVAC_MODES` → `set_hvac_mode` (`:55-60`) | `temperature`, `target_temp_high`, `target_temp_low` → `set_temperature` (`:62-75`); `preset_mode` → `set_preset_mode` (`:77-83`); `swing_mode` (`:85-91`); `swing_horizontal_mode` (`:93-101`); `fan_mode` → `set_fan_mode` (`:103-109`); `humidity` → `set_humidity` (`:111-114`) | `set_hvac_mode`, `temperature`, `humidity` yes (`:115-117`); the range pair and the four modes no |
| `counter` | a digit state → `set_value` (`:28-45`) | none | no (`increment`, `decrement`, `reset` only, `:102-104`) |
| `cover` | open/opening, closed/closing (`:24-26`) → `open_cover`/`close_cover` or `set_cover_position` (`:115-122`, `:143-150`); on a tilting cover also the tilt services (`:123-131`, `:151-158`) | `current_position` → `set_cover_position` (`position`) or open/close (`:63-71`); `current_tilt_position` → `set_cover_tilt_position` or tilt open/close (`:89-99`) | position, open, close yes (`:105-108`); every tilt service no |
| `fan` | on → `turn_on`, with `percentage`/`preset_mode` as arguments when the fan is off (`:62-75`); off → `turn_off` (`:98-99`) | `percentage` → `set_percentage`, `preset_mode` → `set_preset_mode` when on (`:84-87`); `direction` → `set_direction`, `oscillating` → `oscillate` (`:30-39`, `:93-97`) | `turn_on`/`turn_off` without data, `set_percentage` yes (`:118-120`); the rest no, and `turn_on` with a key no |
| `humidifier` | off → `turn_off` (`:54-58`); on → `turn_on` (`:69-70`) | `mode` → `set_mode` (`:78-83`); `humidity` → `set_humidity` (`:86-91`) | all but `set_mode` (`:121-123`) |
| `input_boolean`, `switch` | on/off (`input_boolean :37-41`, `switch :42-45`) | none | yes (`:95-98`) |
| `input_datetime` | the state → `set_datetime` (`datetime`, `time` or `date`, `:69-84`) | none | no |
| `input_number` | a float state → `set_value` (`value`, the state's text, `:42-46`) | none | yes (`:99`) |
| `input_select` | the state → `select_option` (`:55-60`) | `options` → `set_options` (`:40-48`) | `select_option` yes (`:100`); `set_options` no |
| `input_text`, `text` | the state → `set_value` (`input_text :34-42`, `text :32-40`) | none | no |
| `light` | on → `turn_on`, off → `turn_off` (`:127-128`, `:160-161`) | `brightness`, `effect` (`:25-28`, `:129-132`); the colour of `color_mode` (`:50-73`, `:134-150`) or the first of six (`:30-40`, `:153-158`) | yes, every key (`:56-61`, `:93-94`) |
| `lock` | locked, unlocked, open and their -ing (`:50-55`) | none | yes (`:124-126`) |
| `media_player` | ADR 0031 (not re-read) | six attributes | as ADR 0031 |
| `number` | a float state → `set_value` (`:40-48`) | none | no |
| `remote` | on/off → `turn_on`/`turn_off` (`:42-45`) | none | no |
| `select` | a state among the options → `select_option` (`:33-53`) | none | no |
| `timer` | active → `start`, paused → `pause`, idle → `cancel` (`:52-61`) | `duration` → `start` (`:54-57`) | no |
| `vacuum` | cleaning → `start`, docked/returning → `return_to_base`, idle → `stop`, paused → `pause` (`:53-60`) | `fan_speed` → `set_fan_speed` (`:66-78`) | no |
| `water_heater` | on/off → `turn_on`/`turn_off`, another valid state → `set_operation_mode` (`:70-81`) | `temperature` → `set_temperature` (`:83-100`); `away_mode` → `set_away_mode` (`:102-118`) | no |

Scope of this slice: all 25 rows in one table; the two first named
(`set_options`, `alarm_trigger`) are closed by the same mechanism, not
by code of their own.

## 3. Decisions

| # | Question | Options | Choice | Made |
| --- | --- | --- | --- | --- |
| T11 | What an entry gets that reaches a service a script may not call | (a) refused at its place in a write, the run not read whole (asks locally, `remote_profile` remotely), as ADR 0031; (b) passed with a warning | (a). One meaning in a script and a scene; a later tool opens the state or attribute by joining `knownServices`, with no scene code. Best architecture: yes | by default (recommendation) |
| T12 | New tools so that ordinary UI scenes still run by the rules | (a) none; (b) 11 one-field tools in domains that already have tools: `climate_set_preset_mode`, `_set_fan_mode`, `_set_swing_mode`, `_set_swing_horizontal_mode`, `fan_set_preset_mode`, `fan_set_direction`, `fan_oscillate`, `humidifier_set_mode`, `cover_open_cover_tilt`, `cover_close_cover_tilt`, `cover_set_cover_tilt_position`; (c) also the new domains (`number`, `select`, `text`, `input_text`, `input_datetime`, `timer`, `vacuum`, `water_heater`, `remote`, `counter.set_value`) | (b). The editor stores these attributes for every device that has them, so (a) makes the common scene ask each time and teaches approving; with the tilt tools a cover's state alone reaches only known services and no feature read is needed. (c) is a breadth slice of its own. `alarm_trigger`, `alarm_arm_custom_bypass`, `set_options` and `play_media` get no tool. Best architecture: (b); step 0 may show (a) costs the owner nothing today, the reason stands | owner chose (b) |
| T13 | `input_select` `options` | (a) always refused / unread; (b) answered by the gate from the helper's live `options`, as a source is from the player's list: equal runs by the rules and is written, different is `content_refused` in a write, waits at a run with the helper marked, refused remotely | (b). Every UI scene with a dropdown holds `options`; an equal list changes nothing in Core (`entity.py:109-119`). Costs `Named.Options` and `ContentFact.Options` (entity, equal or not; the list is in the hash, not the record), an additive field of the audit facts | owner chose (b) |
| T14 | One table or per-domain code | (a) one table in `internal/content/reproduce.go`: per domain the literal states, a state-as-value rule, the attributes, each with service, key and whether Core skips null, with its Core line; `mediaAttributes` becomes the `media_player` row; (b) a function per domain | (a). `content.Scene` asks one function for the calls an entry makes and decides each by `knownServices` | by default (recommendation) |
| T15 | A domain outside the 25 | (a) passes, as today; (b) passes only if in a pinned list of Core domains without the platform, otherwise refused / unread | (b). A custom integration may ship its own reproduce (`helpers/state.py:45-55`); the gate does not run what it cannot read. The list is compiled in PR 2 with its source | by default (recommendation) |
| T16 | A fan's `percentage` and `preset_mode`, which Core sends inside `turn_on` when the fan is off | (a) decided as `set_percentage` / `set_preset_mode`; (b) `fan.turn_on` gains keys | (a), a divergence stated at the row with `:62-75`: the tool pair has the same effect, and (b) would break the guard that holds the table equal to the tools | by default (recommendation) |
| T17 | A null attribute | — | Read as absent exactly where the Core line tests `is not None` (§1); elsewhere the key counts as the call. Pinned per attribute | by default (recommendation) |
| T18 | A state Core ignores (`foo` on a switch) | (a) passes, calls nothing; (b) refused | (a). Unchanged behaviour; the table lists every state that calls | by default (recommendation) |
| T19 | Which scenes the run reads the file for | (a) every scene; (b) those with a member whose row can reach a call that is not a known service without data, computed from the table and `knownServices` | (b). A scene of switches, lights and toggles makes no new read, and an included-YAML scene of them keeps running by the rules; each new tool shrinks the set by itself. ADR 0031 decision 5 (404, differing members: unread) applies to the scenes read | by default (recommendation) |
| T20 | Binding | — | The hash is of the whole `entities` object where the file is read (it replaces `playersHash`): a changed state now asks again, amending ADR 0026 decision 5 for these scenes. Answers of T13 are bound as sources are | by default (recommendation) |
| T21 | How the table is pinned | (a) a copy in a test, as `TestSceneMediaAttributesAreCoresSix`; (b) the copy, plus a file of the 25 files' git blob hashes at the pin and a test that compares them and the file list with `../core` when `HA_CORE_DIR` is set (skipped in CI) | (b). A changed reproduce file or a 26th domain fails at the next pin bump instead of waiting to be noticed | by default (recommendation) |
| T22 | The rule and the entry's state | — | As ADR 0031 decision 2: an attribute is checked whatever the state | by default (recommendation) |
| T23 | The new tools' values (PR 1) | (a) a mode or preset as text of the option shape, shown as sent; a fan's direction one of Core's two (`components/fan/const.py:23-24`), `oscillating` a JSON boolean; (b) besides, each mode checked against the entity's list as the gate read it, as a source is (ADR 0025, decision 3) | (a). Core refuses a climate device's four modes and a fan's preset that the entity does not list (`components/climate/entity.py:446-466`, called at `:487-490`, `:515-518`, `:529-536`, `:549-552`; `components/fan/entity.py:114-136`); only a humidifier's mode reaches the integration unchecked (`components/humidifier/entity.py:162-164`), as an `input_select`'s option is Core's to check. (b) would add a fact read per tool and a script answer per service (ADR 0030's machinery) for one service whose value is shown as it is sent. The direction is closed because Core passes any text to the integration (`components/fan/entity.py:138-144`) and the sentence says only the two. Limits for ADR 0032 (Fable's read of PR 1): a fan whose integration states another direction (MQTT, `components/mqtt/fan.py:426-432`) cannot have it set, failing closed; a script's `humidifier.set_mode` takes any JSON string, which the integration answers; a script's `fan.set_direction` without data reaches Core, where the field is optional (`components/fan/services.py:66`) and every Core integration's `set_direction` takes an argument | by default (recommendation) |

| T24 | A select entity's state, and `unknown`/`unavailable` of a parsed state (decided after step 0, which found the owner's only UI scene holding two Zigbee effect selects at `unknown`) | (a) refused / unread, as PR 2; (b) a select's state answered from the entity's live `options`, as Core reads them (`components/select/reproduce_state.py:29-39`): not listed, nothing called; listed, the call no tool makes. For `counter`, `number`, `input_number` the states `unknown` and `unavailable` call nothing, Core's own parse refusing them statically (`counter/reproduce_state.py:28-32`, `number/reproduce_state.py:28-34`, `input_number/reproduce_state.py:30-36`); (c) a static rule for select too | (b). Each domain is decided where Core decides it: live where Core reads live, static where Core parses. (c) would be a convention, since options are arbitrary text. `input_datetime` waits for a read of `dt_util`'s parse; `text`, `input_text` send any state. The race of T13 applies; a state not listed today acts if the device lists it later and Home Assistant itself runs the scene. Best architecture: yes | by default (recommendation, Fable's verdict) |

## 4. Compatibility

- Scenes ha-airlock wrote that hold a refused state or attribute become
  flagged; an update without `entities` is answered `storedRefused`; a
  delete is refused until it is gone (as ADR 0030 and 0031 accepted).
- Owner-made scenes that reach a service still unknown stop running by
  the rules: they ask locally and are refused remotely. With T12 (b)
  that leaves the new-domain members, a climate range pair, counters set
  by state, `options` that differ, and the two alarm states.
- Scenes with such a member in an included file or a package (404)
  become unread; before, only those with a media player were.
- **Step 0, before PR 3, read-only on the owner's instance** (admin
  token in the untracked `.ha.cred`, `GET /api/states`,
  `GET /api/config/scene/config/{id}`): scenes by member domain, and for
  each the states and attributes of §2 it holds, null or not. The script
  is first checked on the test instance against a scene `m33_count`
  with known contents, and again after its deletion.

  **Measured 2026-12-17.** The script (`.measure/m33`, each member
  decided alone by `content.Scene` at PR 2, options and sources against
  the live state, GET only) was checked on the test instance against
  `m33_count` (an input_boolean, an input_select with equal and then
  other options, a climate preset, a fan direction, an alarm
  `triggered`, a counter `7`): every member as expected; after the
  deletion it counted no scene. The owner's instance holds three scenes:
  two MQTT scenes with no stored configuration and no members, and one
  UI scene of 12 lights (all by the rules) and two `select` effect
  entities at `unknown`, which PR 2 refused while Core calls nothing for
  them. Hence T24.

## 5. PRs and guards (bite: the named line removed)

**PR 1 (0.86.0-dev), only with T12 (b): the tools.** Eleven
`valueService` / `entityService` entries
(`internal/catalog/control.go`), their `knownServices` rows, phrases,
`docs/tools.md`.

- `TestControlToolsAreExactlyTheDeclaredServices`,
  `TestTheContentCheckKnowsExactlyTheControlToolsServices`: a row left
  out of either side.
- `TestServedScriptCallingAToolsServiceRunsByTheRulesAlone` gains a
  preset call: its table entry.

**PR 2 (0.87.0-dev): table, write, written view.**
`internal/content/reproduce.go`; `content.Scene` driven by it;
`Named.Options`; the gate's answer in the write and the written view;
the scene tools' description.

- `TestSceneRefusesWhatNoToolCalls` (table-driven: `options` unequal is
  T13's, `triggered`, a counter's state, `set_mode` without PR 1, a
  timer): the refusal line.
- `TestSceneReproduceTableIsCores` replaces
  `TestSceneMediaAttributesAreCoresSix`: one row or key removed.
- `TestCoreReproduceFilesAreThePinned` (T21): a hash changed.
- `TestSceneOfAnUnreadDomainIsRefused` (T15): the list check.
- `TestSceneNullAttributeIsReadAsCoreReadsIt` (T17): the flag.
- `TestServedSceneWriteWithOtherOptionsIsRefused`,
  `TestServedWrittenSceneIsFlaggedForARefusedState`: `Options` out of
  `Scene`; the state check.
- `TestSceneRefusesWhatAMediaPlayerHasNoToolFor`,
  `TestSceneReturnsTheSourceItSets` stay, now through the table.

**PR 3 (0.88.0-dev): run.** `readScenePlayers` becomes the file read for
every scene T19 names; whole-entities hash; `Options` answered in
`answerRun`; callee; `RunContent` wording.

- `TestServedSceneThatTriggersAnAlarmIsUnread`,
  `TestServedSceneSettingOtherOptionsWaits` (equal options run, as the
  control): the unread line; the answer.
- `TestSceneOfSwitchesReadsNoFile` replaces
  `TestSceneWithoutAPlayerReadsNoFile`: the T19 condition.
- `TestAnApprovedSceneDoesNotRunAChangedState`: the hash's scope.
- `TestServedScriptCallingASceneThatSetsACounterWaits`: the callee path.
- `TestServedSceneWhoseFileDiffersFromItsStateIsUnread` stays, with a
  non-player member.

**PR 4: ADR 0032**, index, measurement, `notes/decisions.md`,
hand-over. ADR 0032 amends ADR 0008 (*Scenes*: a member is decided by
what Core calls for it), ADR 0026 decisions 4–5, ADR 0027 decision 1
(the new rows) and ADR 0031 decisions 1, 4 and 6 (generalised).

## 6. Measurement (172.18.4.36, objects `m33_*`, removed afterwards)

0. Step 0 of §4.
1. **Negative control on 0.85.0-dev**, scenes written with the admin
   token, `control` allowed on the members: `scene.m33_s` with
   `input_select.m33_sel: {state: a, options: [x, y]}` and
   `counter.m33_c: "7"` runs for the remote client without approval;
   the helper's options become `[x, y]`, the counter 7. `scene_create`
   with `options` waits and is written once approved.
2. **0.87.0-dev or later, a write:** `scene_create` with other options
   is `content_refused` at `entities["input_select.m33_sel"].options`,
   with the helper's own options written after approval; a counter
   state, a timer, `triggered` each refused at their place.
3. **0.88.0-dev, a run:** the scene of step 1 is refused to the remote
   client and waits locally; options and counter untouched until the
   approval. With equal options and no counter it runs at once. Approved
   with one state, changed to another, it waits again. A script calling
   the scene behaves as the scene.
4. **With PR 1:** a scene with `preset_mode` on a climate entity runs by
   the rules on 0.88.0-dev; it is measured only if the test instance has
   such an entity (unverified); otherwise reported as not performable
   and pinned by the served test.

Had the claim been false, step 3's first case would change the options
and the counter without an approval, exactly as step 1 does.

**Measured 2026-12-17** (Core 2026.12.2; step 1 on 0.85.0-dev, steps
2–4 on 0.88.0-dev, step 4 on the demo's `climate.ecobee`): every case
as planned; the record is ADR 0032, *Measured*.

## 7. Better than others, better than before, the right cut

- **Others.** Core reproduces whatever the entry holds
  (`helpers/state.py:27-68`). ha-mcp: not re-read, unverified.
- **Before.** A scene could rewrite a helper's options, set a counter,
  trigger a panel after an approval that did not say so, or drive a
  vacuum, by the rules for `control` of the member alone. Now a state or
  an attribute means in a scene what its service means in a script.
- **The cut.** One table says what Core calls; `knownServices` says
  what may be called; the gate answers what depends on the live entity
  (a source, a helper's options). A new tool opens a script and a scene
  with one row. The file is read only where the table says a member can
  reach more than a known service without data.
- **Is it the best architecture?** For the check, yes: the doctrine
  difference of ADR 0008 and ADR 0027 is gone. Limits that stay: Core
  exposes no loaded scene states (ADR 0031 decision 5); the table is a
  copy, now with a drift check that runs only beside a Core checkout;
  T16 is an equivalence, stated, not Core's literal call.

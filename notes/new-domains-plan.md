# Plan: control tools for the new domains (ADR 0033)

Planned by Fable on 2026-12-18 at `46e25dd` (branch
`docs/new-domains-plan`), against Core `4bd327bcfb7` and frontend
`8d1d3f08a2`. Nothing was run or measured for this plan. Core paths are
relative to `homeassistant/`, frontend paths to `src/`. Follows ADR
0032, decision 2 and *Not closed here*, and
[scene-services-plan T12 (c)](./scene-services-plan.md).

Two points go to the owner: **O1** (the lock minimum covers a guarded
device's settings) and **O2** (a text entity that holds a secret).
Both extend a decided scope boundary. Everything else is decided by
default (recommendation).

## 1. Facts

**Read in Core (`4bd327bcfb7`), per domain:**

- **number.** `set_value` takes `Coerce(float)`
  (`components/number/services.py:47`); Core refuses a value outside
  the entity's range (`:19-29`) and clamps the native value (`:31-37`).
  The step is not checked. Python's `float()` takes `"nan"`, and both
  comparisons of `:19` are false for it, so it passes the range check
  (inferred from `:19`; not run). The reproduce sends the state as
  `value` where `float()` takes it (`reproduce_state.py:28-48`).
- **select.** `select_option` takes `cv.string` (`services.py:34-38`);
  Core refuses an option the entity does not list
  (`entity.py:87-106`). `select_first`, `_last`, `_next`, `_previous`
  are relative (`services.py:16-32`, `:40-44`). The reproduce calls
  only where the live `options` hold the state
  (`reproduce_state.py:33-54`).
- **text.** `set_value` takes `cv.string` (`services.py:58`); Core
  refuses a value shorter than `min`, longer than `max` or not matching
  `pattern` (`:20-49`). `max` is at most 255 (`entity.py:125-127`,
  `const.py:61`). An entity has a mode, `text` or `password`
  (`components/text/const.py:35-39`), a capability attribute
  (`entity.py:57-64`), kept in the registry entry's `capabilities`
  (`helpers/entity_registry.py:428-436`). The reproduce sends any state
  (`reproduce_state.py:32-40`).
- **input_text.** Is a `TextEntity` (`entity.py:31`) with a mode
  (`:47`), but has its own service, which calls `async_set_value`
  directly (`services.py:36-40`). A value out of length or pattern is
  **logged and ignored, no error** (`entity.py:109-125`). The reproduce
  sends any state (`reproduce_state.py:34-42`).
- **input_datetime.** `set_datetime` takes `date`, `time`, `datetime`
  or `timestamp` (`services.py:64-88`); `datetime` or `timestamp`
  beside another is refused (`:20-40`). The entity keeps only the part
  it has: a `datetime` sent to a date-only helper sets the date and
  drops the time without an error (`entity.py:241-268`); nothing to set
  is refused (`:256-257`). The value is combined with the instance's
  time zone; an offset in it is discarded (`:246-248`, `:265-267`). The
  state is `%Y-%m-%d %H:%M:%S`, `%Y-%m-%d` or `%H:%M:%S` by the
  helper's kind (`:163-174`, `const.py:24-26`); `has_date` and
  `has_time` are capability attributes (`:176-183`). The reproduce
  picks the key from the live helper's kind and calls only where the
  state parses as that kind (`reproduce_state.py:52-84`).
  `parse_date` is `strptime` of `%Y-%m-%d` (`util/dt.py:264-269`),
  `parse_time` takes `H:M` or `H:M:S` (`:301-316`), `parse_datetime`
  tries `ciso8601` first (`:222-261`).
- **timer.** `start` and `change` take an optional `duration` of
  `cv.time_period`, not the positive one (`services.py:43-63`):
  `HH:MM[:SS]` with an optional sign, seconds as a number, or a dict
  (`helpers/config_validation.py:561-593`, `:604-606`). The default is
  0 (`const.py:17`); a falsy duration keeps the remaining or the
  configured one, so `start` without it resumes a paused timer
  (`entity.py:184-187`). `change` adds a signed duration to a running
  timer (`:198-224`). `finish` ends it and fires the finished event
  (`:255-272`); `cancel` fires the cancelled one (`:240-252`). The
  state always holds `duration` as `H:MM:SS`, hours without a leading
  zero (`:36-40`, `:100-108`). The reproduce: `active` → `start` with
  `duration` where the entry holds it, `paused` → `pause`, `idle` →
  `cancel` (`reproduce_state.py:38-65`).
- **counter.** `set_value` takes `Coerce(int)` (`services.py:21-25`),
  so 5.7 would be set as 5. The entity refuses a value beyond its
  minimum or maximum or off its step with a `ValueError`
  (`entity.py:133-151`). The reproduce sends a state `isdigit()` takes
  (`reproduce_state.py:28-45`): no negative one.
- **vacuum.** Registered: `start`, `pause`, `return_to_base`,
  `clean_spot`, `locate`, `stop` without data, each with its feature;
  `set_fan_speed` (`fan_speed`, `cv.string`); `clean_area` (a list of
  area ids); `send_command` (`command`, and `params` of any dict or
  list) (`services.py:94-156`). No `turn_on`, `turn_off` or `toggle` is
  registered there. A fan speed reaches the integration unchecked
  (`entity.py:250-258`); the list is a capability attribute
  (`:63-67`). The reproduce: `cleaning` → `start`, `docked` and
  `returning` → `return_to_base`, `idle` → `stop`, `paused` → `pause`,
  then `set_fan_speed` where it differs (`reproduce_state.py:37-79`);
  an entry without `fan_speed` on a vacuum that states one raises a
  `KeyError` (`:66-72`).
- **water_heater.** `turn_on`, `turn_off`; `set_away_mode`
  (`away_mode`, `cv.boolean`); `set_temperature` (`temperature`, and an
  optional `operation_mode`); `set_operation_mode`, each with its
  feature (`services.py:25-40`, `:78-107`). The temperature is read in
  the instance's unit and converted (`:53-70`). **Core checks no
  range** (`:53-70`, `entity.py:285-289`); `min_temp` and `max_temp`
  are attributes only (`:110-113`). An operation mode the entity does
  not list is refused (`:316-338`). The state's `away_mode` is the text
  `"on"` or `"off"` (`:167-171`), which `cv.boolean` reads
  (`helpers/config_validation.py:213-226`). The reproduce: `on`/`off`,
  another of six modes → `set_operation_mode` with the state;
  `temperature` and `away_mode` where not None and different
  (`reproduce_state.py:52-118`).
- **remote.** `turn_on`, `turn_off`, `toggle` take an optional
  `activity` (`services.py:16-36`); `send_command` takes a list of
  commands, a device, repeats and delays (`:38-54`); `learn_command`,
  `delete_command` (`:56-79`). The reproduce: on/off, without data
  (`reproduce_state.py:30-49`).

**Read in the frontend (`8d1d3f08a2`):** none of the ten domains is in
the scene editor's ignored list (`data/scene.ts:12-32`), so a device
added to a scene brings its numbers, selects and texts unless they
carry an entity category (ADR 0032, *Context*).

**Read in this repo (`46e25dd`):**

- The field kinds (`internal/catalog/control.go:37-97`), the option
  shape (`:134-172`), the constructors (`:383-402`), the 64 tools
  (`:516-642`). A tool Reads one fact (`internal/catalog/catalog.go`,
  `Tool.Reads`).
- `knownServices`, 58 rows (`internal/content/services.go:102-173`).
- `reproduceTable`: `number` has no `decimal` rule
  (`internal/content/reproduce.go:277`), `counter` no digit rule
  (`:164`), `input_datetime` lists the key `datetime` only (`:215`),
  `select` is `listed` (`:284`).
- `rules.Guarded`: lock, alarm panel, garage/door/gate cover, gas
  valve (`internal/rules/rules.go:625-641`). It raises to ask
  (`:558-561`), is refused in acting configuration
  (`internal/gate/content.go:451-452`) and to the remote profile
  (`internal/gate/gate.go:853-855`).
- ha-airlock creates no text helper of mode `password`
  (`internal/catalog/helpers.go:276-285`).
- `resolve` reads the registry entry by `config/entity_registry/get`
  (`internal/resolve/resolve.go:147-162`) and every state
  (`:371-388`).
- `config.yaml:10`: `version: "0.88.0-dev"`.

**Inferred, not measured:** the demo integration's entity ids (§6);
that `"nan"` passes `number.set_value`.

**Unverified:** that `ciso8601` parses a date without a time (the
library is not in the checkout); which code a counter's `ValueError`
reaches the client as; whether `resolve` can tell which entities share
a device without a new read; that the capability attribute `mode`
stays in the state of an unavailable entity; what an integration does
with a water heater temperature beyond its range; whether `states_get`
returns a password text's state (a read finding of its own, not this
slice). ha-mcp is not at `../../GitHub-Ext/ha-mcp`: the comparison is
not performable.

## 2. The services

"Scene" says whether Core's reproduce calls the service.

| Domain | Tool (service) | Value | Core checks | Scene |
| --- | --- | --- | --- | --- |
| `number` | `set_value` | `number` | range yes (`services.py:19-29`), step no | state |
| `select` | `select_option` | `option` | the list (`entity.py:87-106`) | state |
| `text` | `set_value` | `text` (new) | length, pattern (`services.py:20-49`) | state |
| `input_text` | `set_value` | `text` | ignores silently (`entity.py:109-125`) | state |
| `input_datetime` | `set_datetime` | `moment` (new) | parse; keeps its part only | state |
| `timer` | `start` | `duration` (new), optional | none on sign | `active`, `duration` |
| `timer` | `pause`, `cancel` | none | | `paused`, `idle` |
| `timer` | `finish` | none | | script only |
| `counter` | `set_value` | `whole` (new) | min, max, step (`entity.py:133-151`) | state |
| `vacuum` | `start`, `pause`, `stop`, `return_to_base` | none | feature | states |
| `vacuum` | `set_fan_speed` | `option` | no (`entity.py:250-258`) | `fan_speed` |
| `vacuum` | `locate`, `clean_spot` | none | feature | script only |
| `water_heater` | `turn_on`, `turn_off` | none | feature | `on`, `off` |
| `water_heater` | `set_operation_mode` | `option` | the list (`entity.py:316-338`) | six states |
| `water_heater` | `set_temperature` | `temperature` | no range | `temperature` |
| `water_heater` | `set_away_mode` | `boolean` | `cv.boolean` | `away_mode` |
| `remote` | `turn_on`, `turn_off` | none | | states |

24 tools; the control tools go from 64 to 88, `knownServices` from 58
to 82.

**Left out, and why:**

- `remote.send_command`, `learn_command`, `delete_command`,
  `vacuum.send_command`: a list, a device and free parameters that the
  integration interprets. That is a pass-through to whatever stands
  behind the remote, which the static catalogue rules out
  (`CLAUDE.md`, *Static tool catalogue*). Not on the Never list; no
  tool.
- `vacuum.clean_area`: a list of areas, not one value.
- `timer.change`, `select_first`/`_last`/`_next`/`_previous`,
  `remote.toggle`: relative; the sentence could not say the result
  (ADR 0010, decision 2).
- A remote's `activity`: Core hands it on unchecked. It would need a
  list answer in scripts (ADR 0030's machinery). Not closed here.
- `input_datetime`'s `timestamp`: a second spelling of one meaning.
- `water_heater.set_temperature`'s `operation_mode`: a second value.

## 3. Decisions

| # | Question | Options | Choice | Made |
| --- | --- | --- | --- | --- |
| O1 | `number`, `select` and `text` are a device's settings: a lock's passage mode is a select, an alarm's entry delay a number, a lock's auto-relock a switch (controllable today) | (a) the rules alone, the owner selects on `entity_categories`; (b) an entity of category `config` on a device that holds a guarded entity joins `rules.Guarded`, in every domain; (c) every entity on such a device | (b). The minimum that guards a lock must guard the setting that unlocks it. The category is the integration's statement, as the device class is, which `Guarded` already trusts. (c) also takes a garage opener's light. Tightens today's `switch` on such a device. Best architecture: (b); (c) is stricter and coarser | **to the owner** |
| O2 | A text entity of mode `password` | (a) as any text; (b) the tool refuses it before the owner is asked; (c) (b), and it joins `rules.Guarded`: refused in a written scene or script, a run that sets it waits, never remote | (c). Its value would be a credential in the approval, the audit log and the journal, as a `code` would (ADR 0024, decision 3; `helpers.go:276-285`). `Guarded` gives the script and the scene the same answer with no new machinery. Best architecture: yes | **to the owner** |
| N1 | Which services | §2 | 24 tools; the rest left out as stated | by default (recommendation) |
| N2 | A text's value | (a) the option shape (`control.go:134-172`), or empty; (b) any text to 255 | (a). The value is model-written and stands in the owner's approval: the closed shape lets nothing look like the sentence's end and nothing be invisible. Empty has its own form (*Clear*), since empty quotation marks are not seen. Limit: a quotation mark, a line break or an edge space cannot be set, failing closed | by default (recommendation) |
| N3 | A text's length and pattern | the tool checks / Core checks | Core's (`text/services.py:20-49`); the pattern is a Python expression Go cannot evaluate alike. An `input_text` ignores a bad value silently: the result says called, not set, and the description says so | by default (recommendation) |
| N4 | A date and time | (a) one field `value` in one of the three forms the helper's state writes, sent under the key of its form; (b) three tools; (c) `datetime` always | (a), with the fact `DatetimeKind` (`has_date`, `has_time` from the state): a value of another form than the helper's kind is refused before the owner is asked (the ADR 0028 pattern), because Core would set a part and say nothing (`entity.py:246-254`). No offset, no `T`, no fraction; a real calendar date; one spelling. The time is the instance's local time, said in the description | by default (recommendation) |
| N5 | A timer's duration | (a) required; (b) optional, a new seam `optional` on `field`: absent, no data and the form *Start*; present, *StartFor* | (b). Without it no paused timer is resumed (`entity.py:184-187`). The shape is `H:MM:SS` as Core's state writes it (`:36-40`), hours without a leading zero, never all zero (Core reads zero as absent) and never signed (Core would end the timer at once) | by default (recommendation) |
| N6 | A counter's value | `number` / a new `whole` | `whole`: digits with an optional sign. Core coerces to an integer (`services.py:23`), so 5.7 would be shown and 5 set | by default (recommendation) |
| N7 | A number's range and step | the tool / Core | Core's range (`services.py:19-29`); the step is nobody's. The tool's plain decimal cannot carry `nan` | by default (recommendation) |
| N8 | A select's option, a vacuum's fan speed, a water heater's mode | (a) `option`, shown as sent; (b) checked against the live list by the gate | (a), as T23: Core checks the select and the water heater; the fan speed reaches the integration, as a humidifier's mode does | by default (recommendation) |
| N9 | A water heater's temperature | (a) `temperature` with the unit read, no range; (b) also checked against `min_temp`/`max_temp` | (a). Core checks none (`services.py:53-70`), stated as a limit. (b) would hold in the tool and not in a script, whose values no run shows (ADR 0027, decision 3). The sentence says the value with its unit; the owner's rule may ask | by default (recommendation) |
| N10 | Does a water heater or a vacuum join the lock minimum | yes / no | No. The minimum guards access and gas. A water heater is a thermostat as a climate device is; a vacuum moves and opens nothing | by default (recommendation) |
| N11 | The script check's kinds (`knownServices`) | — | `numberValue` for number, counter and temperature; `textValue` for text, option, fan speed and mode; `booleanValue` for `away_mode`; new `durationValue` (a string `H…:MM:SS`, leading zeros allowed, no sign) and `dateValue`, `timeValue`, `datetimeValue` for the three keys. Limits: a duration as seconds or a dict, and `timestamp`, are not read | by default (recommendation) |
| N12 | The table's rows (must land with the rows of `knownServices`) | — | `number` gains the plain-decimal rule `input_number` has (Core's `float()` takes `nan`, and the range check passes it); `counter` a digits rule; `input_datetime` the three forms with the key of each, stated as an equivalence: Core picks the key by the live helper, and a date on a helper with date and time is that date at midnight (unverified, §6 step 6); `away_mode` reads `"on"`/`"off"` as the tool's true/false and nothing else `cv.boolean` takes | by default (recommendation) |
| N13 | The select answer of T24 | keep / remove | Remove: with `select.select_option` known, the state is the call, decided by the rules, and Core checks the list twice. `Choice`, `Named.Choices`, `answerChoices` and the `listed` flag would be code nothing reaches. Old audit records keep their entries | by default (recommendation) |
| N14 | A scene of the new domains at a run (T19) | — | Falls out of `SceneEntryDecides` unchanged: `select`, `text`, `input_text`, `timer`, `vacuum`, `water_heater`, `remote` are decided by the rules alone, no file read; `number`, `counter`, `input_datetime` are read from the file for their form. A timer's `duration` of any form Core takes is a start, or a finish if negative; both are tools | by default (recommendation) |

## 4. Compatibility

- Scenes that set the new domains stop waiting: they run by the rules
  for `control` of each member (the reverse of ADR 0032's first
  consequence). A select state its entity lists no longer waits.
- With O1 (b): a `config` entity on a lock's, a panel's, a guarded
  cover's or a gas valve's device asks at every call, is refused to
  the remote profile and in a written scene or script; content
  ha-airlock wrote that names one becomes flagged. Today's `switch` on
  such a device is the visible case.
- With O2 (c): a scene or script that sets a password text waits at a
  run and is refused in a write.
- `ContentFact.Entries` no longer holds a select's answer; the field
  stays for options.
- **Step 0, read-only, before PR 1:** on the owner's instance (GET
  only), the count of entities per new domain, of `config` entities on
  a device with a guarded entity, and of texts of mode `password`. It
  sizes O1 and O2 for the wizard. The script is first checked on the
  test instance, whose demo has `text.password`, and against a domain
  it has no entity of.

  **Measured 2026-12-18** (`.measure/m34`, untracked; the classes of
  covers and valves read from the state, so an owner's override in the
  registry is not counted). Test instance: `text.password` found,
  `input_text`, `timer`, `counter`, `input_datetime` 0. Owner's
  instance, GET only: number 132, select 131, text 8, input_text 1,
  input_datetime 1, timer 14, counter 0, vacuum 1, water_heater 0,
  remote 2; no text in password mode; 18 devices hold a guarded entity,
  with 35 `config` entities beside: a door lock's auto-relock switch and
  eight permission switches, eleven wall thermostats' mode selects (each
  thermostat has a `lock` entity, its child lock) and fifteen `update`
  entities. The owner chose O1 (b) and O2 (c) on 2026-12-18.

## 5. PRs and guards (bite: the named line removed)

**PR 1 (0.89.0-dev), only with O1 (b) / O2 (c): the lock minimum.**
`rules.Target` gains what `Guarded` reads (the device holds a guarded
entity; the text mode); `resolve` fills it; the refusal texts of
`gate/content.go:452` and `gate/gate.go:854`; ADR 0010's list in the
docs. First step: read how `resolve` can know a device's entities.

- `TestAConfigEntityOfAGuardedDeviceIsGuarded`,
  `TestAPasswordTextIsGuarded` (`internal/rules`): the new case in
  `Guarded`.
- `TestServedSwitchOnALocksDeviceWaitsAndIsRefusedRemotely`
  (`cmd/ha-airlock`): the line in `resolve` that fills the field.
- `TestServedSceneNamingAGuardedSettingIsRefused`: the same, through
  `content.go:451`.

**PR 2 (0.90.0-dev): the tools.** Four kinds, the optional field, the
facts `TextMode` and `DatetimeKind`, 24 declarations, ten forms
(*Clear*, *Start*, *StartFor*, *Cancel*, *Finish*, *ReturnToBase*,
*Locate*, *CleanSpot*, *SetFanSpeed*, *SetAwayMode*) and two value
kinds (*Moment*, *Duration*) in en/de, 24 rows of `knownServices` with
N11's kinds, N12's table rules, `docs/tools.md`, the project
overview's count.

- `TestControlToolsAreExactlyTheDeclaredServices`,
  `TestTheContentCheckKnowsExactlyTheControlToolsServices`: a row left
  out of either side. The second gains one stated difference: an
  `input_datetime`'s value is sent under the key of its form.
- `TestServedToolsSendHomeAssistantOnlyWhatTheyDeclare`: a tool's
  `Endpoints`.
- `TestATextIsOfTheClosedShapeOrEmpty`,
  `TestAMomentIsOneOfThreeFormsAndARealDate`,
  `TestADurationIsNeverZeroOrSigned`, `TestACounterTakesDigitsOnly`:
  each kind's check in `field.read`.
- `TestServedPasswordTextIsRefusedBeforeTheOwnerIsAsked`,
  `TestServedDateSentToATimeHelperIsRefusedBeforeTheOwnerIsAsked`: the
  fact's check.
- `TestTimerStartWithoutADurationSendsNoData`: the optional branch.
- `TestSceneNumberStateIsAPlainDecimal` (`"nan"`),
  `TestSceneAwayModeIsOnOrOff`, `TestSceneDatetimeStateIsOneOfThreeForms`:
  the rule in the row.
- `TestSceneReproduceTableIsCores`: stays, with the new fields.

**PR 3 (0.91.0-dev): scenes and scripts.** N13's removal;
`RunContent`'s wording; the scene tools' description; the page's mark
text.

- `TestServedScriptCallingAToolsServiceRunsByTheRulesAlone` gains one
  call per new domain: its `knownServices` row.
- `TestServedSceneOfTheNewDomainsRunsByTheRules` (timer with duration,
  vacuum, water heater, remote, select, text): the row.
- `TestSceneOfSelectsReadsNoFile`: `SceneEntryDecides`' value branch.
- `TestServedSceneSettingASelectStateItListsWaits` and
  `TestSceneReturnsTheSelectStateItSets` are removed with what they
  guard; `TestSceneEntryDecidesWhereTheRulesAloneCannot` gets the new
  expectation.

**PR 4: ADR 0033**, index, measurement, `notes/decisions.md`,
hand-over. It amends ADR 0032 decisions 2 and 3 (T24 superseded), ADR
0027 decision 1 (82 rows), ADR 0009 (four kinds, an optional value)
and, with O1/O2, ADR 0010 and ADR 0024 (the minimum's members).

## 6. Measurement (172.18.4.36, objects `m34_*`, removed afterwards)

Needed from the demo, ids inferred from the names and confirmed first
by `GET /api/states`: `number.large_range` (1 to 1000),
`select.speed`, `text.text`, `text.password`,
`text.text_with_1_to_5_characters`,
`vacuum.demo_vacuum_0_ground_floor`,
`water_heater.demo_water_heater_celsius`, `remote.remote_one`
(`components/demo/number.py:23-75`, `select.py:22-31`,
`text.py:22-45`, `vacuum.py:60-78`, `water_heater.py:31-49`,
`remote.py:22-23`). Created: `timer.m34_t`, `counter.m34_c`,
`input_text.m34_x` (max 5), `input_datetime.m34_d` (date only) and
`m34_dt`.

1. **Negative control on 0.88.0-dev.** `tools/list` holds no
   `number_set_value`. The scene `m34_s` (admin token:
   `number.large_range: "600"`, `timer.m34_t` active with a duration,
   `select.speed: ludicrous_speed`) is refused to the remote client
   and waits locally.
2. **0.90.0-dev, each tool once**, the state read back with the admin
   token; the approval sentence in en and de for one of each form.
3. **Core's refusals as cited:** 1001 on `number.large_range`; an
   unlisted option; six characters on the 1-to-5 text.
   `input_text.m34_x` with six characters returns called and stays
   unchanged (N3). A water heater set to 999 is whatever the demo
   does: reported, it shows only that Core does not refuse (N9).
4. **The tool's own refusals, nothing asked:** `text.password`; a
   datetime on `m34_d`; a duration `0:00:00`; a counter 5.7; a text
   with a quotation mark. Control: `text.text` passes.
5. **0.91.0-dev:** the scene of step 1 runs for both clients without
   an approval, and number, timer and select hold the values. A script
   with one call per domain runs by the rules. `scene_create` with
   `number.large_range: "nan"` is refused at its place.
6. **Core's reading, with the admin token, no ha-airlock:**
   `scene.apply` with `input_datetime.m34_dt: "2026-12-20"` sets
   midnight of that date or nothing, which decides N12's equivalence;
   with a negative timer duration, whether the timer ends at once.
7. **With PR 1:** needs a device that holds a lock and a `config`
   entity. Whether the demo or `kitchen_sink` has one is unverified;
   without one the case is not performable and stays pinned by the
   served test. `text.password` in a written scene is refused.

Had the claim been false, step 5's scene would still wait, exactly as
in step 1; step 4's control tells a refusal of every text from one of
the password.

## 7. Better than others, better than before, the right cut

- **Others.** Core's `call_service` takes any service and any data.
  ha-mcp: not present, comparison not performable.
- **Before.** A scene with a number, a timer or a vacuum waited every
  time, which teaches approving. Now it runs by the rules, and what a
  rule cannot see is closed first: a lock's settings (O1), a secret
  text (O2), a `nan` Core would pass on.
- **The cut.** Still one tool per service, one value, shown as sent. A
  value Core would silently bend (a date to a time helper, 5.7 to a
  counter, a zero duration) is refused before the owner is asked. A
  new domain is rows in two tables and no scene code; T24's answer
  goes because its reason went.
- **Is it the best architecture?** For the tools and the table, yes.
  Limits that stay: an `input_text` does not say that it ignored a
  value; a water heater's range is the integration's; what the
  owner's own configuration does with a text or a number it reads is
  not read by anyone; O1 rests on the integration's category.

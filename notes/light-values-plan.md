# Plan: values for lights and the remaining one-value controls (ADR 0034)

Planned by Fable on 2026-12-18 at `d5baa64` (branch
`claude/adr0034-light-values`), against Core `4bd327bcfb7`, frontend
`8d1d3f08a2` and ha-mcp `aab8f38f` (`../ha-mcp`, functional reference
only). Nothing was run or measured for this plan. Core paths are
relative to `homeassistant/`, frontend paths to `src/`. Follows ADR
0033, *Consequences*, and
[r1-breadth-plan §2, out of scope](./r1-breadth-plan.md)
(`volume_mute`, shuffle, repeat, sound mode).

One point goes to the owner: **O1** (a button on a device that holds a
guarded entity joins the lock minimum). It extends a decided scope
boundary. Everything else is decided by default (recommendation); that
a siren and a lawn mower stay outside the lock minimum was decided by
default before this plan (S3 records it with its residual).

**PR 0 is not cut.** The four unverified notes of
`notes/handover.md:28-30` (`1e999` in a written scene, `trace_list`'s
free-text errors, a flow-style or upper-case key in a hand-written
file, history recorded before a text's mode changed) lie in the file
reads, the traces and the recorder, none on the control path; each
needs a constructed fixture and a run, none is settled by a read of a
few lines. They stay as they are.

## 1. Facts

**Read in Core (`4bd327bcfb7`), per domain:**

- **light, the schema.** `turn_on` takes sixteen keys
  (`components/light/const.py:193-238`). `brightness_pct` is
  `Coerce(float)` and a percentage (`:154`); `color_temp_kelvin` is
  `cv.positive_int` (`:209-211`), which is `Coerce(int)` and not
  negative (`helpers/config_validation.py:180`), so 0 passes;
  `rgb_color` is a sequence of exactly three bytes (`:221-223`,
  `helpers/config_validation.py:178`); `effect` is `cv.string` (`:237`).
  The colour keys, `profile` and `white` exclude each other, and the
  four brightness keys do (`probatio.Exclusive`, `:194-236`).
- **light, what Core does with a value.** `brightness_pct` becomes
  `brightness = round(255 * pct / 100)`
  (`components/light/helper.py:132-134`). **A brightness of 0 turns the
  light off** (`components/light/services.py:49-57`). An unknown
  `color_name` is logged and becomes white (`helper.py:123-131`).
  Before the entity is called, Core **drops without an error** what the
  light cannot do (`helper.py:170-200`, called at `services.py:57`):
  `effect` without the feature `EFFECT` (`:174-175`), `brightness`
  where no supported colour mode has one (`:184-185`), each colour key
  whose mode the light does not support (`:186-199`). The light is then
  turned on with what is left. Before that, Core converts: a
  `color_temp_kelvin` on a light without the mode `color_temp` becomes
  an `rgbww_color` or an `hs_color` where the light has colour, else it
  is dropped (`helper.py:254-277`, `:186-187`); an `rgb_color` on a
  light without the mode `rgb` becomes the light's own colour space,
  **and on a light with `color_temp` alone the nearest colour
  temperature** (`:308-338`).
- **light, what Core does not check.** No line of
  `components/light/` compares an `effect` with `effect_list`: the
  schema takes any text (`const.py:237`), the filter asks for the
  feature alone (`helper.py:174-175`), the entity gets the text
  (`services.py:57`). No line compares a `color_temp_kelvin` with
  `min_color_temp_kelvin` or `max_color_temp_kelvin`: both are
  attributes (`components/light/entity.py:167-175`) and arguments of
  the colour conversions (`helper.py:264-270`), nowhere a bound. **This
  settles the first open point: Core does not check an effect against
  the list.**
- **light, what the state says.** `supported_color_modes` is always a
  capability attribute, sorted (`entity.py:179-181`); `effect_list`
  only with the feature `EFFECT` (`:176-177`, the feature is 4,
  `const.py:52`); the two kelvin limits only with the mode `color_temp`
  (`:167-175`). The modes: `onoff`, `brightness`, `color_temp`, `hs`,
  `xy`, `rgb`, `rgbw`, `rgbww`, `white` (`const.py:57-72`); every mode
  but `onoff` has a brightness (`:87`); the colour modes are `hs`,
  `rgb`, `rgbw`, `rgbww`, `xy` (`:88-94`).
- **light, the owner's profile.** Where the call has no `transition`,
  or the light is off, Core applies the default profile of the light
  (`helper.py:246-249`; `components/light/__init__.py:332-344`): it
  adds the profile's colour where the call has none, and its
  brightness and transition where absent (`:346-370`). That is the
  owner's `light_profiles.csv`, applied to every caller, the frontend
  and today's `light_turn_on` included.
- **media_player.** `volume_mute` requires `is_volume_muted`,
  `cv.boolean`, feature `VOLUME_MUTE`
  (`components/media_player/services.py:183-197`); `shuffle_set`
  requires `shuffle`, `cv.boolean`, feature `SHUFFLE_SET` (`:278-283`);
  `repeat_set` requires `repeat`, coerced to `RepeatMode`, feature
  `REPEAT_SET` (`:291-300`), whose values are `all`, `off`, `one`
  (`components/media_player/const.py:146-151`); `select_sound_mode`
  requires `sound_mode`, `cv.string`, feature `SELECT_SOUND_MODE`
  (`services.py:229-234`). The features are 8, 32768, 262144 and 65536
  (`const.py:200`, `:212`, `:215`, `:213`). **A sound mode reaches the
  integration unchecked** (`components/media_player/entity.py:506-512`),
  exactly as a source does (`:498-504`). `sound_mode_list` is a
  capability attribute only where the list is not empty and the player
  has the feature (`:716-719`).
- **media_player, the reproduce.** A scene's `sound_mode` calls
  `select_sound_mode` and its `is_volume_muted` calls `volume_mute`,
  each where the live player has the feature
  (`components/media_player/reproduce_state.py:103-128`), the value
  under the service's own key (`:52-61`). No line of the reproduce
  reads `shuffle` or `repeat` (`:67-156`). **This settles the second
  open point from the source:** `sound_mode` in a scene needs the
  answer from the player's list, for the reason a source does;
  `is_volume_muted` is a boolean and needs none.
- **button.** `press` takes no data and requires no feature
  (`components/button/services.py:9-16`); it writes the time into the
  state and calls the integration
  (`components/button/entity.py:67-74`). The device classes are
  `identify`, `restart`, `update` (`components/button/const.py:24-29`).
  What a press does is the integration's alone.
- **siren.** `turn_on` takes an optional `tone`, `duration`
  (`cv.positive_int`) and `volume_level`
  (`components/siren/services.py:23-29`) and requires the feature
  `TURN_ON`; `turn_off` requires `TURN_OFF`; `toggle` both
  (`:106-120`). Core refuses a tone the siren does not list
  (`:50-66`) and **drops** a tone, a duration and a volume without
  their feature (`:48-49`, `:76-79`). The features are 1, 2, 4, 8, 16
  (`components/siren/const.py:30-37`).
- **lawn_mower.** `start_mowing`, `pause`, `dock`, `stop`, none with
  data, each with its feature, 1, 2, 4, 8
  (`components/lawn_mower/services.py:13-27`,
  `components/lawn_mower/const.py:39-45`). `stop` came with commit
  `f7a35f97c8f`, whose first release tag is `2026.10.0`
  (`git tag --contains`); the App's minimum is 2026.8.0.
- **A service on an entity without its feature is refused**, where the
  entity is named in the call: `ServiceNotSupported`
  (`helpers/service.py:779-789`). An entity writes
  `supported_features` into its state only where it is not None
  (`helpers/entity.py:1212-1213`).

**Read in the frontend (`8d1d3f08a2`), the callers that work:**

- Brightness: `light.turn_on` with `brightness_pct`
  (`state-control/light/ha-state-control-light-brightness.ts:54-57`),
  the slider from 1 to 100 (`:83-84`).
- Colour temperature: `color_temp_kelvin`
  (`panels/lovelace/card-features/hui-light-color-temp-card-feature.ts:153-156`).
- Colour: `rgb_color` or `hs_color`, and `rgbw_color`/`rgbww_color`
  for a light of those modes
  (`dialogs/more-info/components/lights/light-color-rgb-picker.ts:278-326`,
  `:388-389`).
- Effect: `effect`, one of the entity's list
  (`dialogs/more-info/controls/more-info-light.ts:357-367`).
- `volume_mute` with `is_volume_muted`, `shuffle_set` with `shuffle`,
  `repeat_set` with `repeat` of `off`, `one`, `all`
  (`panels/lovelace/card-features/hui-media-player-playback-card-feature.ts:175-197`);
  `select_sound_mode` with `sound_mode`
  (`util/hass-media-player-model.ts:238-240`).
- `button.press` with the entity alone
  (`panels/lovelace/entity-rows/hui-button-entity-row.ts:92-94`);
  a siren as a toggle, no data
  (`panels/lovelace/card-features/hui-toggle-card-feature.ts:45`);
  a lawn mower's service with the entity alone
  (`panels/lovelace/card-features/hui-lawn-mower-commands-card-feature.ts:165-167`).

**Read in ha-mcp (`aab8f38f`):** one generic `ha_call_service(domain,
service, entity_id, data)` (`src/ha_mcp/tools/tools_service.py:968-973`).

**Read in this repo (`d5baa64`):**

- `light_turn_on` has no field (`internal/catalog/control.go:723`); a
  tool's name is `domain + "_" + service` (`:610`); a field has one
  name, one kind, one key (`:134-150`); a tool Reads one fact
  (`internal/catalog/catalog.go:216-220`); a fact is read by the gate
  from the entity's state (`internal/gate/facts.go:24-100`) and a call
  bound to it (`internal/gate/gate.go:549`).
- `requiring` (`control.go:562-566`) is on the five tools that always
  wait; no media player and no vacuum tool has it (`:835-846`,
  `:883-890`).
- A script may send sixteen keys of `light.turn_on`, each of any value
  (`internal/content/services.go:116-120`, `:156`; `anyValue`,
  `:30-33`); a scene eight attributes of a light
  (`internal/content/reproduce.go:306-313`). The guard holds the light
  rows as a stated exception
  (`internal/catalog/contentservices_test.go:24-30`, `:60-61`).
- A scene's `sound_mode` and `is_volume_muted` are rows of the table
  whose services no tool calls (`reproduce.go:336-338`), so they are
  refused (`:488-490`, `knownKey` `:519-528`); ADR 0031, decision 1,
  says a later tool opens them (`docs/adr/0031-…md:62-65`).
- A source is `sourceValue` (`services.go:45-49`), returned by the
  check (`reproduce.go:501-505`, `script.go:418-429`) and answered by
  the gate from `source_list` (`internal/gate/sources.go:19-30`,
  `:47-83`; `internal/gate/facts.go:237-270`).
- `button`, `siren` and `lawn_mower` have no reproduce platform: a
  scene's entry of one calls nothing (`reproduce.go:406-412`).
- `rules.Guarded` (`internal/rules/rules.go:640-662`): a `config`
  entity on a guarded device is guarded (`:661`); `GuardedDevice` is
  read for an entity of the category `config` alone (`:360-363`);
  `Target` holds the device class (`:353-355`).
- `config.yaml:10`: `version: "0.91.2-dev"`.

**Inferred, not measured:** the demo's entity ids (§6); that the
frontend's JSON array for `rgb_color` is what `Coerce(tuple)` takes (the
frontend sends one, `light-color-rgb-picker.ts:319-323`).

**Unverified:** what an integration does with an effect it does not
list or a kelvin beyond its range; whether the capability attributes
stay in the state of an unavailable light; that every service of §2
exists in Core 2026.8.0, the App's minimum (only `lawn_mower.stop` was
dated; a service Core does not have fails closed); whether the page's
content security policy lets a colour swatch be styled (L6); whether a
light of the mode `onoff` can be made on the test instance without a
restart (§6); what buttons the owner's instance holds (step 0).

## 2. The services

"Scene" says whether Core's reproduce calls the service. The four
light tools call `light.turn_on`, each with one key.

| Domain | Tool (service, key) | Value | Core checks | The tool checks first | Scene |
| --- | --- | --- | --- | --- | --- |
| `light` | `light_turn_on_brightness_pct` (`turn_on`, `brightness_pct`) | `brightness` (new): 1 to 100 | drops it silently (`helper.py:184-185`); 0 turns off | a mode with a brightness | `brightness`, as today |
| `light` | `light_turn_on_color_temp_kelvin` (`turn_on`, `color_temp_kelvin`) | `kelvin` (new) | converts or drops (`:254-277`); no range | `color_temp` or a colour mode; the range where the light states one | as today |
| `light` | `light_turn_on_rgb_color` (`turn_on`, `rgb_color`) | `colour` (new): `#RRGGBB` | converts; to a white on a `color_temp` light (`:334-338`); drops | a colour mode | as today |
| `light` | `light_turn_on_effect` (`turn_on`, `effect`) | `effect` (new, listed) | drops it without the feature; no list | the light's `effect_list` | as today |
| `media_player` | `volume_mute` (`is_volume_muted`) | `boolean` | feature | — | `is_volume_muted`, opened |
| `media_player` | `shuffle_set` (`shuffle`) | `boolean` | feature | — | no |
| `media_player` | `repeat_set` (`repeat`) | `repeat` (new): off, one, all | feature, the enum | — | no |
| `media_player` | `select_sound_mode` (`sound_mode`) | `soundMode` (new, listed) | feature; no list | the player's `sound_mode_list` | `sound_mode`, opened, answered |
| `button` | `press` | none | — | — | no |
| `siren` | `turn_on`, `turn_off` | none | feature | — | no |
| `lawn_mower` | `start_mowing`, `pause`, `dock` | none | feature | — | no |

14 tools; the control tools go from 88 to 102, `knownServices` from 82
to 92 (the two light rows exist).

**Left out, and why:**

- `brightness`, `brightness_step`, `brightness_step_pct`: a second
  spelling, and relative (ADR 0010, decision 2). `hs_color`,
  `xy_color`, `color_name`: second spellings of a colour; an unknown
  name becomes white without an error (`helper.py:123-131`).
  `rgbw_color`, `rgbww_color`, `white`: a white channel beside the
  colour, not one value; Core converts an `rgb_color` for such a light
  (`:316-325`). `transition`, `flash`, `profile`: a second value, or
  the owner's file. A script still sends all sixteen keys (ADR 0027).
- `light.toggle`, `siren.toggle`: the sentence could not say the
  result.
- A siren's `tone`, `duration`, `volume_level`: three values of one
  service, two of which Core drops silently without their feature
  (`components/siren/services.py:76-79`). Each would need the feature
  read and a conditional refusal. Not closed here; a duration is the
  one worth a later tool, because a siren with one ends by itself.
- `lawn_mower.stop`: not in Core before 2026.10.0; the App's minimum
  is 2026.8.0. A tool that cannot work on a supported Core is not
  declared. It joins with the next raise of the minimum.
- `media_seek`, `volume_up`/`_down`, `play_media`, `join`,
  `clear_playlist`: as r1-breadth-plan §2 left them.

## 3. Decisions

| # | Question | Options | Choice | Made |
| --- | --- | --- | --- | --- |
| O1 | A button does whatever its integration says: restart a hub, open a door relay. Nothing in the domain says which | (a) the rules alone, as a switch: no rule, no press; (b) (a), and a button on a device that holds a guarded entity joins `rules.Guarded` whatever its category (today only `config` entities do, `rules.go:661`); (c) every button is guarded: always asked, never remote, refused in a written script | (b). A press on a lock's or a panel's device cannot be told from unlocking it, and its category is the integration's afterthought; elsewhere a button is what a switch already is, released by the owner's rule. (c) would refuse every written script that presses a button. Best architecture: (b); its limit is a door opener that is a device of its own with no lock entity, which only the owner's rule knows. Tightens nothing that exists (no button tool today) | owner chose (b), 2026-12-18 |
| L1 | How a value reaches a light | (a) optional fields on `light_turn_on`; (b) one tool per key, named `light_turn_on_<key>`; (c) tools named for the effect (`light_set_brightness`) | (b). One tool, one value, one sentence stays (ADR 0009). The name is derived, service then key, so the catalogue still says which service a tool calls; a seam `keyed` on the constructor appends the field's name. (a) would need combinations Core's `Exclusive` groups refuse | by default (recommendation) |
| L2 | The four sentences | — | Each says that the light is turned on: *TurnOnAt* (40 %), *TurnOnWithTemperature* (2700 K), *TurnOnInColour* (#FF8800), *TurnOnWithEffect* (“rainbow”). The service is `turn_on`; a sentence that said "set" would hide that a dark light goes on | by default (recommendation) |
| L3 | A value the light cannot take | (a) Core's: it drops it and turns the light on; (b) the tool reads the light's abilities and refuses before the owner is asked | (b), with the fact `LightAbilities` (`supported_color_modes`, `effect_list`, the kelvin limits, one read of the state). Core does not refuse here, it bends: the owner would approve "at 40 %" and get a light at full. The rule of the slice: where Core refuses, Core refuses; where Core drops or converts into something else, the tool refuses first (ADR 0033's cut). The approval is bound to the abilities as read | by default (recommendation) |
| L4 | Brightness | `percent` (0 to 100) / a new `brightness` (1 to 100) | 1 to 100, digits only, sent as `brightness_pct`, the frontend's key and range. 0 would turn the light off (`services.py:49-57`) under a sentence that says on; `light_turn_off` says that | by default (recommendation) |
| L5 | Colour temperature | — | `kelvin`: a whole number of four or five digits, shown with K. Allowed on a light with `color_temp`, and on one with a colour mode, where Core renders the same white in colour (`helper.py:254-277`). Where the light states its limits, a value outside them is refused: Core has no bound and the integration would clamp or fail, unseen. Limit: the refusal tells a client that may control the light whether a value is in range, one guess per call (as ADR 0025, decision 3) | by default (recommendation) |
| L6 | Colour | (a) `rgb_color` as `#RRGGBB`; (b) three fields; (c) `color_name` from a closed list; (d) `hs_color` | (a): one value, exact, the form every colour picker shows; upper-case digits only, so one colour has one approval; sent as the three bytes. Allowed only on a light with a colour mode: on a `color_temp` light Core would turn orange into a warm white. (c) is 147 names in two languages. Because a hex code is not read by an owner, the page shows a swatch beside it, drawn from the checked value, never from text; the audit log keeps the text | by default (recommendation) |
| L7 | Effect | (a) `option`, shown as sent; (b) one the light lists, as a source | (b), kind `effect`, answered from `LightAbilities`. Core checks no list and drops the effect without the feature; a light without a list refuses every effect. The refusal does not name the list. A script's `effect` stays any text, as ADR 0008 took the light's data: stated, not closed | by default (recommendation) |
| L8 | The light rows of `knownServices` and the scene table | narrow them to the tools' four keys / keep | Keep. Narrowing would refuse scripts that run today (transition, flash, the other colour spaces). The tool is narrower than a script, as it has been since ADR 0027; a script's values are approved at its write | by default (recommendation) |
| L9 | A light group (Fable's review of PR 1, medium) | (a) read each member; (b) refuse the value tools on a light whose state names members | (b): a group states the union of its members' modes and hands the call to each, which drops or converts what it cannot take (`components/group/light.py:150-152`, `:163-177`, `:245-256`, `:282-293`). (a) would need a read and a decision per member; a later change if groups are wanted. `light_turn_on` and `light_turn_off` stay | by default (recommendation) |
| L5a | Colour temperature, amended (Fable's review of PR 1, low) | keep L5 / only `color_temp` with both limits stated | The latter: a light of colour alone states no limits (`entity.py:167`), and Core clamps the white to limits it does not state (`helper.py:264-270`, `util/color.py:517-520`, `:542-544`), so "99999 K" would be approved and clamped unseen; null limits refuse too | by default (recommendation) |
| M1 | Mute, shuffle | — | `boolean`, forms *SetMuted* and *SetShuffle* with OnOff, the keys Core's (`is_volume_muted`, `shuffle`) | by default (recommendation) |
| M2 | Repeat | `option` / a closed kind | `repeat`: `off`, `one`, `all`, Core's enum, said in the server's words (as a fan's direction, ADR 0032); script kind `repeatValue` | by default (recommendation) |
| M3 | Sound mode, in the tool | as sent / listed | Listed, fact `SoundModeList`, as a source (ADR 0025, decision 3): Core hands it on unchecked (`entity.py:506-512`) | by default (recommendation) |
| M4 | Sound mode, in a script and a scene | (a) any text, as a humidifier's mode; (b) answered from the player's list by ADR 0030's machinery | (b). `content.Source` gains `Of` (source or sound mode); the gate's answerer reads `source_list` or `sound_mode_list` by it; one read of the states as before. A sound mode is never answered from the source list. Script kind `soundModeValue`; the scene attribute opens with the tool (ADR 0031, decision 1) | by default (recommendation) |
| M5 | A scene's `is_volume_muted` | — | Opens with the tool: a JSON true or false (`booleanValue`), as the state writes it. `media_content_*` stay refused | by default (recommendation) |
| S1 | The feature of the new tools without a list (mute, shuffle, repeat, siren, mower) | (a) Core refuses (`helpers/service.py:779-789`); (b) `requiring`, a read per call | (a), as the media player's and the vacuum's tools (ADR 0025, ADR 0033): Core refuses with an error, nothing is bent. ADR 0028's read stays for the tools that always wait. Under an `ask` rule the owner may approve a call Core then refuses; retrofitting `requiring` to every feature-bound tool is one later change, not a half of one here | by default (recommendation) |
| S2 | Which services of siren and mower | §2 | `turn_on`, `turn_off`; `start_mowing`, `pause`, `dock`. No `stop` (Core 2026.10.0), no tone, duration or volume | by default (recommendation) |
| S3 | Do a siren and a lawn mower join the lock minimum | yes / no | No (decided before this plan). Recorded residual: a rule that allows `control` of a siren allows silencing it; disarming the panel stays guarded. No rule, no call | by default (recommendation) |
| S4 | The remote profile | — | Unchanged in code: a remote client is decided only by rules that name it (ADR 0023); light and player values, a siren and a mower follow those rules; a guarded button (O1) is never remote. No new presence key, no new read | by default (recommendation) |
| S5 | Script kinds for the new rows | — | `booleanValue` (mute, shuffle), `repeatValue`, `soundModeValue`; `none` for button, siren, mower: a siren's tone or duration in a script is a key no tool sends and is refused | by default (recommendation) |

## 4. Compatibility

- Scripts and automations that call `volume_mute`, `shuffle_set`,
  `repeat_set`, `select_sound_mode`, `button.press`, `siren.turn_on`,
  `siren.turn_off` or the three mower services stop being "not read
  whole": they are written and run by the rules for each entity.
- A scene that holds `is_volume_muted` or `sound_mode` is no longer
  refused at its write; the sound mode is answered from the player's
  list at the write and at every run.
- Lights: nothing changes for scripts and scenes (L8).
- With O1 (b): a button on a lock's, a panel's, a guarded cover's or a
  gas valve's device asks at every press, is refused to the remote
  profile and in a written script.
- `content.Source` gains a field; `ContentFact`'s record gains it. A
  call that waited across the update waits again (the binding
  changed).
- The minimum of Core stays 2026.8.0.
- **Step 0, read-only, before PR 4** (GET only, on the owner's
  instance; first run on the test instance): lights by
  `supported_color_modes`, with and without `effect_list`; players
  with `sound_mode_list`; buttons by device class and category, and
  those on a device that holds a guarded entity; sirens; mowers. It
  sizes O1 for the wizard and says whether an `onoff` light exists to
  measure on.

## 5. PRs and guards (bite: the named line removed)

**PR 1 (0.92.0-dev): light values.** Kinds `brightness`, `kelvin`,
`colour`, `effect`; the seam `keyed`; the fact `LightAbilities` with
its read and its place in `Facts.Binding`; four tools; four forms and
two value kinds (*Kelvin*, *Colour*) in en/de; the page's swatch;
`docs/tools.md`; the overview's count.

- `TestControlToolsAreExactlyTheDeclaredServices`,
  `TestControlToolsCallTheirOneServiceOnTheOneEntity`: four cases; a
  declaration left out, or the key of one.
- `TestABrightnessIsAWholePercentFromOneToAHundred` (0, 101, 40.5),
  `TestAKelvinIsFourOrFiveDigits`,
  `TestAColourIsSixUpperCaseHexDigitsSentAsThreeBytes`: each kind's
  branch in `field.read`.
- `TestServedBrightnessOnALightThatCannotDimIsRefusedBeforeTheOwnerIsAsked`,
  `TestServedColourOnALightOfColourTemperatureAloneIsRefused`,
  `TestServedKelvinBeyondTheLightsRangeIsRefused`,
  `TestServedEffectTheLightDoesNotListIsRefused` (`cmd/ha-airlock`):
  the comparison with `facts.Light` in `called.action`, one line each.
  Control in each: the same call on a light that can passes.
- `TestServedLightValueWaitsAgainWhenTheAbilitiesChanged`: the line of
  `Facts.Binding` that adds the abilities.
- `TestALightWithoutAStateLeavesTheCallUndecided`: the error of the
  read in `readFacts`.
- `TestServedToolsSendHomeAssistantOnlyWhatTheyDeclare`: `Endpoints`.
- `TestWaitingCallShowsASwatchOfTheCheckedColour` (`internal/panel` or
  the web test): the swatch reads the structured value.

**PR 2 (0.93.0-dev): mute, shuffle, repeat.** Kind `repeat`, three
tools, three forms, three rows, `repeatValue`; ADR 0031's refusal of
`is_volume_muted` goes with its reason.

- `TestARepeatIsOneOfCoresThree`: the kind's branch.
- `TestTheContentCheckKnowsExactlyTheControlToolsServices`: a row left
  out of either side.
- `TestScriptRepeatIsOneOfCoresThree`: `repeatValue` in `dataValue`.
- `TestServedSceneThatMutesAPlayerRunsByTheRules`: the row
  `media_player.volume_mute`; `TestSceneMuteIsTrueOrFalse`: its kind.
- `TestServedScriptCallingAToolsServiceRunsByTheRulesAlone` gains the
  three calls.

**PR 3 (0.94.0-dev): sound mode, end to end.** Kind `soundMode`, fact
`SoundModeList`, the tool, the row, `content.Source.Of`, the answerer
by list, the scene attribute.

- `TestServedSoundModeThePlayerDoesNotListIsRefused`: the listed check
  in `called.action`.
- `TestASoundModeIsNeverAnsweredFromTheSourceList` (a player whose
  source list holds the word and whose sound mode list does not; tool,
  script and scene): the line that picks the attribute by `Of`.
- `TestServedScriptSelectingAnUnlistedSoundModeIsRefused`,
  `TestServedSceneSettingASoundModeIsAnsweredFromThePlayersList`: the
  place where the check returns the sound mode as a `Source`.
- `TestAReadThatReturnsNoSourcesRefusesASoundMode`: the service's
  entry beside `selectSource` in `script.go`.

**PR 4 (0.95.0-dev): button, siren, lawn mower.** Six tools, two
forms (*StartMowing*, *Dock*), six rows; with O1 (b) the case in
`Guarded`, `resolve` filling `GuardedDevice` for a button, the refusal
texts, ADR 0010's list in the docs.

- `TestAButtonOnAGuardedDeviceIsGuarded` (`internal/rules`): the case.
- `TestServedButtonOnALocksDeviceWaitsAndIsRefusedRemotely`: the line
  in `resolve`. `TestServedScriptPressingAGuardedButtonIsRefused`: the
  same, through the content check.
- `TestServedButtonSirenAndMowerAreDeniedWithoutARule`,
  `…RunByARuleThatAllows`, `…WaitWhereARuleAsks`: one per effect, per
  domain (the tier's end-to-end rule).
- `TestSceneEntryOfAButtonASirenOrAMowerCallsNothing`: `unreproduced`.
- `TestScriptSirenWithAToneIsRefusedAtItsKey`: the row's `none`.

**PR 5: ADR 0034**, index, measurement, `notes/decisions.md`,
hand-over. It amends ADR 0009 (four kinds, a keyed tool name), ADR
0025 (decision 3 for a sound mode; the out-of-scope list), ADR 0030 and
ADR 0031 decision 1 (two attributes opened), ADR 0027 decision 1 (92
rows) and, with O1, ADR 0010, ADR 0024 and ADR 0033 (the minimum's
members).

## 6. Measurement (172.18.4.36, objects `m35_*`, removed afterwards)

Needed from the demo, ids inferred from the names and confirmed first
by `GET /api/states`: `light.bed_light` (HS and colour temperature,
effects `rainbow` and off), `light.office_rgbw_lights` (RGBW alone),
`media_player.living_room` (sound modes `Music`, `Movie`), a player
with `REPEAT_SET`, `button.push`, `siren.siren`,
`siren.siren_with_all_features`, `lawn_mower.my_lawn_mower`
(`components/demo/light.py:24-83`, `media_player.py:52-96`,
`button.py:21-28`, `siren.py:19-29`, `lawn_mower.py:35`). Created:
`light.m35_plain`, a light of the mode `onoff` (a template light or a
switch as a light; which of them needs no restart is unverified, the
state is read before it is used); `script.m35_s`, `scene.m35_w`.

1. **Negative control on 0.91.2-dev.** `tools/list` holds no
   `light_turn_on_brightness_pct`. `script_create` of `m35_s` (mute,
   `button.press`, `siren.turn_on`) is refused as not read whole;
   `scene_create` with `is_volume_muted: true` is refused at its
   place.
2. **Core's own reading, admin token, no ha-airlock:** `light.turn_on`
   with `brightness_pct: 40` on `light.m35_plain` answers without an
   error and the light is on with no brightness (L3's reason); with
   `brightness_pct: 0` on a lit light it goes off (L4); with `effect:
   "nope"` and `color_temp_kelvin: 9000` on `light.bed_light`, what the
   state then holds (reported; it shows only that Core does not
   refuse).
3. **0.92.0-dev, each light tool once** on `light.bed_light`, the
   state read back; the sentence in en and de; the swatch on the page.
4. **The tool's own refusals, nothing asked:** brightness on
   `m35_plain`; brightness 0; effect `nope`; kelvin 9000; a colour
   `#ff8800`. Control: `rainbow`, 2700 and `#FF8800` pass on
   `light.bed_light`.
5. **0.93.0-dev and 0.94.0-dev:** mute, shuffle, repeat once each;
   sound mode `Movie` set, `Cinema` refused, and a word that is in the
   player's source list and not in its sound mode list refused. The
   scene `m35_w` with `is_volume_muted` and `sound_mode: Movie` is
   written and runs for both profiles; with `Cinema` it is refused.
6. **0.95.0-dev:** `m35_s` is written and runs by the rules; button,
   siren and mower once each with the state read back; without a rule
   each is denied. With O1 (b): needs a device that holds a lock and a
   button; whether the demo or `kitchen_sink` has one is unverified,
   without one the case is not performable and stays pinned by the
   served test.

Had the claim been false, step 5's scene and step 6's script would
still be refused, exactly as in step 1; step 4's controls tell a
refusal of every value from one of the value the light cannot take.

## 7. Better than others, better than before, the right cut

- **Others.** ha-mcp sends any service with any data
  (`tools_service.py:968-973`), as Core's `call_service` does; Core's
  own light service turns a light on at full when asked for 40 % on a
  light that cannot dim, and says nothing.
- **Before.** Dimming a light needed a script, an R2 write with an
  approval, for a value the owner's rule could have decided. Muting a
  player or pressing a button made a script "not read whole".
- **The cut.** One tool, one value, shown as sent, also where one
  service takes sixteen keys: the name carries the key. The line
  between Core's check and the tool's is one rule (L3): an error is
  Core's, a silent bend is refused first. Two lists join the one
  answerer that sources have; no second machinery.
- **Is it the best architecture?** For the light tools and the sound
  mode, yes. Limits that stay: a script's light data is wider than
  the tools' and its effect is not answered (L8); a hex code is exact
  and not readable, which the swatch mends on the page only; S1
  leaves an `ask` rule able to ask for a call Core refuses; a button's
  meaning is the integration's, and O1 reaches only the buttons on a
  guarded device.

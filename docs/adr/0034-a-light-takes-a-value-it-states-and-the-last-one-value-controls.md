# ADR 0034 — A light takes a value it states, and the last one-value controls

Status: accepted, 2026-12-18 (0.92.0-dev the light values, 0.93.0-dev
a media player's mute, shuffle and repeat, 0.94.0-dev its sound mode,
0.95.0-dev a button, a siren and a lawn mower;
[`notes/light-values-plan.md`](../../notes/light-values-plan.md)).
Amends ADR 0009 (four kinds of value, a tool named for its key), ADR
0010, ADR 0024 and ADR 0033 (a button joins the lock minimum's
members), ADR 0025 decision 3 (a sound mode answered as a source is),
ADR 0027 decision 1 (the services a script may call), ADR 0030 (the
answerer reads a second list) and ADR 0031 decision 1 (a scene's
`sound_mode` and `is_volume_muted` are opened). The reference facts
were read by Fable at core `4bd327bcfb7` and frontend `8d1d3f08a2`;
paths without a prefix are relative to `homeassistant/components/`.
Every Core fact is read from source, not measured, unless the section
*Measured* says otherwise.

## Context

`light_turn_on` turned a light on and nothing more: dimming it, warming
its white or colouring it needed a script, an R2 write with an approval,
for a value one rule could have decided. A media player's mute, shuffle,
repeat and sound mode, a button, a siren and a lawn mower had no tool,
and a script or a scene that used them was "not read whole" and waited
every time.

Core takes the light's values without asking whether the light can
take them:

- It **drops without an error** what the light cannot do before the
  entity is called: an effect without the feature `EFFECT`, a
  brightness where no supported colour mode has one, each colour key
  whose mode the light does not support (`light/helper.py:170-200`,
  called at `light/services.py:57`).
- It **converts**: a colour temperature on a light without
  `color_temp` becomes a colour, an RGB colour on a light of colour
  temperature alone the nearest white (`light/helper.py:254-277`,
  `:308-338`).
- It **checks no list and no range**: no line compares an `effect`
  with `effect_list` or a `color_temp_kelvin` with the light's limits
  (`light/const.py:237`, `light/helper.py:174-175`,
  `light/entity.py:167-175`).
- **A brightness of 0 turns the light off** (`light/services.py:49-57`).

A sound mode reaches the integration unchecked
(`media_player/entity.py:506-512`), exactly as a source does
(`:498-504`). What a button does is its integration's alone: `press`
takes no data and requires no feature (`button/services.py:11-15`).

## Decision

1. **Four light tools, one value each, named for the key**
   (`light_turn_on_brightness_pct`, `light_turn_on_color_temp_kelvin`,
   `light_turn_on_rgb_color`, `light_turn_on_effect`). Each says that
   the light is turned on: "Turn on light.x at 40% brightness", "… at a
   colour temperature of 2700 K", "… in the colour #FF8800", "… with
   the effect “rainbow”". A brightness is 1 to 100, digits only; a
   colour is `#` and six upper-case hex digits, so one colour has one
   approval, and the page shows a swatch drawn from the checked value;
   a colour temperature is a whole number in kelvin.
2. **A value the light cannot take is refused before the owner is
   asked** (the cut of ADR 0028 and ADR 0033: where Core refuses, Core
   refuses; where Core drops a value, or turns a colour into a white or
   a white into a colour, the tool refuses first). The
   fact `LightAbilities` is one read of the state (`supported_color_modes`,
   the features, `effect_list`, the kelvin limits), bound to the
   approval: a brightness only on a light with a mode that has one;
   a colour only on a light with a colour mode; a colour temperature
   only on a light with `color_temp` that states both limits, within
   them; an effect only one `effect_list` holds. A light of the `group`
   integration is refused by every control tool already, as an entity
   that acts on others (`internal/resolve/resolve.go`,
   `forwardingIntegrations`). The four tools also refuse any other light
   whose state names members, as a group's does
   (`group/light.py:150-152`): it states the union of its members' modes
   and hands the call to each, which drops what it cannot take. A colour
   that Core converts into the light's own colour space (`hs`, `xy`,
   `rgbw`, `rgbww`, `light/helper.py:316-333`) passes: it is the colour
   asked for, said otherwise.
3. **A media player's mute and shuffle** (`true` or `false`) and
   **repeat** (`off`, `one`, `all`, Core's `RepeatMode`,
   `media_player/const.py:146-151`), in the server's words.
4. **A sound mode is answered from the player's sound mode list, never
   from its source list**: the tool `media_player_select_sound_mode`
   reads `sound_mode_list` at every call, bound to the approval
   (ADR 0025 decision 3's pattern). In a script, an automation, a
   callee and a scene, `content.Source` names which list a value is
   answered from (`Of`); the gate reads both lists of a player in the
   one read of the states it already made, and answers each value from
   its own. A listed mode runs by the rules; another waits for the
   owner, is refused to the remote profile and is never written
   (ADR 0030).
5. **A scene's `sound_mode` and `is_volume_muted` are opened**
   (ADR 0031 decision 1): the first answered as above, the second a
   JSON true or false. Core reproduces them through `select_sound_mode`
   and `volume_mute` where the player has the feature
   (`media_player/reproduce_state.py:103-128`). `media_content_*` stay
   refused.
6. **A button, a siren and a lawn mower:** `button_press`,
   `siren_turn_on`, `siren_turn_off`, `lawn_mower_start_mowing`,
   `lawn_mower_pause`, `lawn_mower_dock`, each with the entity alone.
   A siren's tone, duration and volume are not sent, and a script that
   sets one is refused at its key. `lawn_mower.stop` is left out: Core
   has it from 2026.10.0 only, the App's minimum is 2026.8.0. A service
   without its feature is Core's to refuse
   (`homeassistant/helpers/service.py:779-789`). None of the three has a
   reproduce platform: a scene's entry of one calls nothing
   (`homeassistant/helpers/state.py:51-58`).
7. **A button on a device that holds a guarded entity is under the
   lock minimum, whatever its category** (the owner's choice,
   2026-12-18): every press asks, a client of the remote profile never
   presses it, a script that presses it is not written. A press on a
   lock's or a panel's device cannot be told from unlocking it, and the
   category is the integration's afterthought; on the owner's instance
   at least seven such buttons exist, counted on the same device (the
   resolver also follows the device's parents), among them a car's
   engine start and stop beside its door lock, of no category. Elsewhere a button is decided
   by the rules alone, as a switch is. A siren and a lawn mower stay
   outside the minimum: a rule that allows `control` of a siren allows
   silencing it; disarming the panel stays guarded.
8. **The script check knows 93 services** (ADR 0027 decision 1): the
   rows for mute, shuffle, repeat, sound mode, the button, the siren and
   the mower. The light rows stay as wide as they were: narrowing them
   would refuse scripts that run today, and a script's values are
   approved at its write.

### Guards

- The light: `TestALightValueTheLightCannotTakeIsRefused`
  (`internal/catalog`);
  `TestServedLightValueTheLightCannotTakeIsRefusedBeforeTheOwnerIsAsked`
  (a group among its cases),
  `TestServedLightValueWaitsAgainWhenTheAbilitiesChanged`,
  `TestALightWithoutAStateLeavesTheCallUndecided` (`cmd/ha-airlock`);
  `TestWaitingCallShowsASwatchOfTheCheckedColour` (`internal/panel`).
- The player: `TestServedSoundModeThePlayerDoesNotListIsRefused`,
  `TestServedRunSelectingASoundModeIsAnsweredFromTheSoundModeList`,
  `TestServedScriptSelectingAnUnlistedSoundModeIsRefused`,
  `TestServedSceneSettingASoundModeIsAnsweredFromThePlayersList`,
  `TestServedSceneThatMutesAPlayerRunsByTheRules` (`cmd/ha-airlock`);
  `TestASoundModeIsNeverAnsweredFromTheSourceList` (`internal/gate`);
  `TestASoundModeIsNamedForItsOwnList` (`internal/content`).
- The button: `TestLocksAlarmPanelsAndOpeningCoversAskAtLeast`
  (`internal/rules`), `TestASettingKnowsItsDeviceHoldsAGuardedEntity`,
  `TestASettingIsNotResolvedWithoutItsDevices` (`internal/resolve`),
  `TestServedButtonOnALocksDeviceWaitsAndIsRefusedRemotely`,
  `TestServedScriptPressingAGuardedButtonIsRefused`,
  `TestServedButtonSirenAndMowerAreDecidedByTheRules`
  (`cmd/ha-airlock`).

Each was observed red with its named production line removed; the
lines are in the pull requests #324 to #327.

## Consequences

- Dimming, warming, colouring a light and starting its effect is one
  call decided by the rules, and a value the light would not take is
  refused before anyone is asked, instead of approved and bent.
- Scripts and automations that mute, shuffle, repeat, select a sound
  mode, press a button, sound a siren or send a mower out are written
  and run by the rules for each entity. A call that waited across the
  update of 0.94.0-dev waits again: the binding of a run's answers
  gained the list.
- On the owner's instance (step 0, read only: the entity registry and
  the states, 2026-12-18): 14 lights whose state names members, each
  refused by the four tools (those of the `group` integration by every
  control tool, as before; the platform was not counted); no player
  with a sound mode list; at least seven buttons beside a guarded
  entity, which now ask.
- Limits that stay: a script's light data is wider than the tools' and
  its effect is not answered; a hex code is exact and not readable,
  which the swatch mends on the page only, and on a light of `hs` or
  `xy` Core takes hue and saturation of it; an `ask` rule can ask for a
  call Core then refuses for a missing feature; a malformed
  `sound_mode_list` makes the player's lists unread for a run or a
  write; a button's meaning is the integration's, and the minimum
  reaches only the buttons on a guarded device; no served test runs a
  script over a guarded setting or button (the run path decides them
  through the same resolver and `rules.Guarded`).

## Measured

On the test instance (172.18.4.36, Home Assistant 2026.12.2), with
rules that allow `control` of the demo's `light.bed_light`,
`button.push`, `lawn_mower.my_lawn_mower` and the measurement player
`media_player.m32_player` (source list `["m32_a","m32_b"]`, no sound
mode list), and `configure:script`/`configure:scene` under `ask`.

1. **Negative control, App 0.91.2-dev:** `light_turn_on_brightness_pct`,
   `button_press` and `media_player_select_sound_mode` answered "there
   is no such tool"; `script_create` of a script that mutes a player,
   presses `button.push` and turns on `siren.siren` was refused at
   `sequence[0].action` ("does not know this service"); `scene_create`
   with `is_volume_muted: true`, and one with `sound_mode: Movie`, was
   refused at that attribute ("no tool of ha-airlock calls …").
2. **Core, with the admin token, no ha-airlock:** `brightness_pct: 40`
   on a light of the mode `onoff` (a switch shown as a light) answered
   without an error and left it on with no brightness; `brightness_pct:
   0` turned it off. On `light.bed_light` (effects `rainbow`, `off`;
   limits 2000 to 6535 K) `effect: "nope"` and `color_temp_kelvin: 9000`
   each answered without an error, and the state then held `nope` and
   9000.
3. **App 0.95.0-dev, the light tools** (local client, allowed): 40 %
   gave brightness 102, 2700 K gave 2700, `#FF8800` gave
   `[255, 136, 0]`, `rainbow` gave `rainbow`, each read back with the
   admin token. Under an `ask` rule the page said "Turn on
   light.bed_light at 40% brightness" / "light.bed_light mit 40 %
   Helligkeit einschalten", "… at a colour temperature of 2700 K" /
   "… mit einer Farbtemperatur von 2700 K einschalten", "… in the colour
   #FF8800" with the colour `#FF8800` for the swatch / "… in der Farbe
   #FF8800 einschalten", "… with the effect “rainbow”" / "… mit dem
   Effekt „rainbow“ einschalten"; each denied.
4. **The light tools' own refusals, nothing parked:** a brightness of
   0, the effect `nope` ("does not list the effect"), 9000 K ("does not
   state the colour temperature in its range") and `#ff8800`. The
   switch shown as a light was refused as an entity that acts on
   another, so the refusal of a brightness on a light of `onoff` was
   not measured live; its served test pins it.
5. **The sound mode, App 0.95.0-dev:** `m32_a`, a word of
   `m32_player`'s source list, was refused as a sound mode by the tool
   ("not one media_player.m32_player lists"), by `script_create` at
   `sequence[0].data["sound_mode"]` and by `scene_create` at
   `entities["media_player.m32_player"].sound_mode`. The demo's
   players, which state sound modes, mute, shuffle and repeat, have no
   registry entry and were refused as unregistered: those tools, a
   listed sound mode and a scene that mutes were not measured live;
   their served tests pin them.
6. **The button and the mower, App 0.95.0-dev:** `button_press` set the
   button's state to the time of the press; `lawn_mower_start_mowing`,
   `pause` and `dock` gave `mowing`, `paused`, `returning`. A script
   `m35_s` pressing the button and docking the mower waited for its
   write, was approved and written, and ran by the rules; the button's
   time moved. With the rules set back, `button_press` and
   `lawn_mower_dock` were refused ("the owner's rules do not allow this
   call"). The demo's sirens have no registry entry: the siren tools
   were not measured live. **The minimum:** a reset button of an alarm
   panel's device, of no category, under a rule that allows `control`,
   waited for the local client ("Press button.…") and was denied, its
   state unchanged; a client of the remote profile, under a rule that
   names its profile, was refused ("what the lock minimum guards is
   controlled by a client of the local profile only") and pressed
   `button.push` under the same rule.

Had the claims been false, step 5's sound mode would have been answered
from the source list and passed, and the alarm panel's button would have
been pressed. Step 1 shows the new services refused in a script before
the update; it stopped at the script's first step, the mute, so a script
pressing a button alone was not tried on 0.91.2-dev. The test instance
was left with no `m35_*` object, rules `454b1481…` and `light.bed_light`
off; the switch shown as a light was removed. Two measurement clients
stay approved.

## Better than others, better than before, the right cut

- **Others.** ha-mcp sends any service with any data
  (`src/ha_mcp/tools/tools_service.py:968-973` @aab8f38f), as Core's
  `call_service`
  does; Core's own light service took an effect the light does not
  list and a colour temperature beyond its limits, and said nothing
  (*Measured*, step 2).
- **Before.** Dimming a light needed a script and an approval of a
  configuration change. Muting a player or pressing a button made a
  script "not read whole", which teaches approving. A car's engine
  start would have been a switch-like button released by any rule that
  opened its device.
- **The cut.** One tool, one value, shown as sent, also where one
  service takes sixteen keys: the name carries the key. The line
  between Core's check and the tool's is one rule: an error is Core's,
  a silent bend is refused first. The second list joins the one
  answerer sources have; no second machinery. The minimum's new member
  is one case in `rules.Guarded` and one in the resolver's predicate.
- **Is it the best architecture?** For the light tools and the sound
  mode, yes. The limits are under *Consequences*; the one the owner
  chose with open eyes is that a door opener that is a device of its
  own, with no lock entity, is known only to the owner's rule.

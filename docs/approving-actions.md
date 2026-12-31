# Letting an application switch something

ha-airlock can turn lights, switches and toggle helpers on and off, and
set the values of number, dropdown, button and counter helpers, and
control the other devices listed below, for an application you
approved. Nothing is switched until one of your rules
(`docs/rules.md`) allows the class `control` for the entity; with the
effect `ask`, you approve every single call.

## Open entities with a rule

A rule names the entities by Home Assistant's own means: a label, an area,
a floor, a device, a domain, the entities themselves. For example, to let
the `local` profile switch everything that carries the label `airlock`,
each time after your approval, add to the rules on the page:

```json
{
  "id": "control-airlock",
  "name": "Switch what carries the label airlock",
  "enabled": true,
  "clients": { "profile": "local" },
  "subject": { "labels": ["airlock"] },
  "except": {},
  "classes": ["control"],
  "effect": "ask"
}
```

A rule stores ids: the label's id, not its name. A label counts on the
entity, on its device and on its area. An entity no rule selects cannot be
switched. The application is told that the rules do not allow the call;
it is not told whether the entity exists.

ha-airlock's own App, the switch that stops it included, is never
switched, whatever a rule says. Nor is any other entity of the `hassio`
integration: an App's switch starts and stops the App, which is a
system action, never switching.

## Approve a call

When an application asks to switch an entity a rule opens with `ask`,
the call does not run. ha-airlock keeps it on the line for up to 45 seconds:
approve it in that time and it runs at once (ADR 0056). After that the
application is told to ask you, and to repeat the call after you approved.

Open ha-airlock in Home Assistant's sidebar. Its view **Approvals** (and
the overview, while a call waits; the navigation counts them) shows one
box per call, oldest first:

- the action in one line, for example "Turn on light.desk" or "Set
  input_number.target to 21.5" — written by ha-airlock from the call, in
  the page's language, not by the application. A value is shown with the
  digits that are sent, an option in quotation marks; the approval holds
  for that value only;
- the entity's id and the name Home Assistant shows for it;
- the state the entity is in when the list is read, or "not known" if
  Home Assistant did not say; the card reads the list again every ten
  seconds and after each decision. An App (a system action,
  `docs/system-actions.md`) is listed as an App, with its slug and name
  and no state; a text in password mode shows `[redacted]`, as its
  state is its password (ADR 0033);
- the application that asks, the tool and the arguments it sent, and
  how long the call has waited.

A call whose arguments give a name twice, or spell a name otherwise than the
tool declares it, upper and lower case included, never waits: it is refused, because the card could
show one thing and the call do another.

The card reads the list from `api/v1/approvals`; **Approve** and **Deny**
send the call's id and the decision to `api/v1/approvals/decide`. A call
that no longer waits (decided already, or expired) is answered with an
error, and nothing is decided. After a decision, and when the list changes
under the pointer, the buttons take no press for a second, so that a press
meant for one call never decides the next.

A character that is not seen, or that turns the direction of the text around
it, is shown as its escape, such as `\u202e`, in names, states, arguments and
configuration. An emoji is shown as one. The
changes, what ha-airlock wrote and the audit log are shown the same way.

**Approve** lets exactly this call run once: at once where the application is
still on the line, otherwise when it repeats the call within two minutes. An
application that has hung up gets nothing run until it calls again. **Deny** refuses it,
and ends the application's work session if one is open. A call you do not decide
within five minutes expires. Halting tool calls takes back every call that
waits and every approval not yet used, and revoking an application takes back
its own: after the release the application has to ask again.

While a call is waiting, Home Assistant shows a notification from
ha-airlock. It only says that something waits: you approve in the
ha-airlock page, never in the notification. It disappears when nothing
waits any more.

What can be controlled:

- `light`, `switch` and `input_boolean`: `turn_on` and `turn_off`. A
  light is also turned on with one value: a brightness from 1 to 100 %,
  a colour temperature in kelvin, a colour as `#RRGGBB` (shown beside a
  swatch) or an effect. What the light can take is read at every call:
  a value it would ignore or turn into something else (a colour on a
  light of white alone, an effect it does not list, a temperature
  outside the range it states) is refused, and so is any value for a
  group made in Home Assistant or a Hue room, which is only switched;
  your approval holds for the light's abilities as they were read
  (ADR 0034);
- `input_number`: `set_value`, with a plain decimal such as 21.5 (no
  exponent); Home Assistant refuses a value outside the helper's range;
- `input_select`: `select_option`, with one of the helper's options as
  letters, digits and common punctuation, without quotation marks;
- `input_button`: `press`; `counter`: `increment`, `decrement`, `reset`,
  and `set_value` with a whole number written with digits only;
- `number`: `set_value`, with a plain decimal, as for a number helper;
  `select`: `select_option`, with one of the entity's options;
- `text` and `input_text`: `set_value`, with a text of letters, digits
  and common punctuation, without quotation marks, or empty, which you
  are shown as clearing it. A text in password mode is never set: the
  call is refused before you are asked, and a client of the remote
  profile never controls it. Where a text is outside its length or
  pattern, Home Assistant refuses it for a `text` and keeps the old
  value of an `input_text` without an error;
- `input_datetime`: `set_datetime`, with a date such as `2026-12-20`, a
  time such as `08:30:00`, or both such as `2026-12-20 08:30:00`: the
  form the helper holds, read at every call. A value of another form is
  refused before you are asked: Home Assistant would set only the part
  the helper holds, without an error, or refuse the call;
- `timer`: `start`, with a duration such as `0:05:00` or without one,
  which resumes a paused timer, runs an idle one for its configured
  duration and starts a running one again; `pause`, `cancel`, and `finish`, which ends it as if it had
  run out;
- `vacuum`: `start`, `pause`, `stop`, `return_to_base`, `locate`,
  `clean_spot`, and `set_fan_speed` with a speed as the vacuum lists it;
- `water_heater`: `turn_on`, `turn_off`, `set_operation_mode` with a
  mode as the heater lists it, `set_temperature` in the unit of Home
  Assistant's unit system (Home Assistant checks no range for a water
  heater), and `set_away_mode` with `true` or `false`;
- `remote`: `turn_on` and `turn_off`; no command is sent;
- `button`: `press`. What a press does is the integration's alone: a
  button on a device that holds a lock, an alarm panel, a garage, door
  or gate cover or a gas valve asks at least at every press and is never
  pressed by a client of the remote profile, whatever its category
  (ADR 0034);
- `siren`: `turn_on` and `turn_off`; no tone, duration or volume is
  sent;
- `lawn_mower`: `start_mowing`, `pause` and `dock`;
- `cover` and `valve`: open, close, stop, and set a position from 0 to
  100 (how far it is open); a cover's tilt: open, close, and set a tilt
  position from 0 to 100;
- `climate`: `turn_on`, `turn_off`, `set_temperature` with one
  temperature, `set_hvac_mode` with one of Home Assistant's seven modes,
  `set_humidity`, and the preset, fan mode, swing mode and horizontal
  swing mode; `fan`: `turn_on`, `turn_off`, `set_percentage`, the
  preset, the direction (`forward` or `reverse`) and whether it
  oscillates (`true` or `false`); `humidifier`: `turn_on`, `turn_off`,
  `set_humidity`, `set_mode`. A preset or another mode is given as the
  device lists it, as letters, digits and common punctuation; Home
  Assistant refuses one a climate device or a fan does not list, and
  hands a humidifier's mode to its integration. A temperature is
  shown in the unit of Home Assistant's unit system, read at every call;
  your approval holds for that unit only, and a call repeated after the
  unit changed waits again;
- `lock`: `lock`, `unlock`, and `open`, which unlatches the door;
  `alarm_control_panel`: `alarm_disarm` and arming for home, away, the
  night or vacation. Each of these waits for you even where a rule
  allows it, and a client of the remote profile never controls them. No
  tool takes a code: store the default code in Home Assistant, in the
  entity's settings, and Home Assistant adds it. Where a lock needs one
  or a panel needs one to arm and none is stored, Home Assistant refuses
  the call; what disarming without a code does is the integration's. A
  code an application sends as an argument is refused and removed from
  the audit log; in a script it writes, it stands in the change you are
  shown;
- `media_player`: `turn_on`, `turn_off`, play, pause, stop, next and
  previous track; `volume_set` with a whole percent from 0 to 100, which
  you are shown and which is sent to Home Assistant as its hundredth;
  `volume_mute`, `shuffle_set` and `repeat_set` (off, the current
  track or all tracks; ADR 0034);
  `select_sound_mode` with a sound mode the player lists, read and bound
  as a source is (ADR 0034);
  `select_source` with a source the player lists. The list is read at
  every call: a source not on it is refused, and your approval holds for
  the list as it was read, so a call repeated after the list changed
  waits again. A universal media player, and a speaker grouped with
  another, are not controlled at all. A television that Home Assistant
  turns on (or, with Kodi, off) through an automation of yours runs that
  automation's actions; your rules do not decide them (ADR 0025).

Each call acts on one entity, and only on it: a call that would reach
another entity, an area or a device is refused before it leaves
ha-airlock. An entity without a registry entry (written in YAML without a
`unique_id`) is not controlled at all. There is no tool that triggers an
alarm or arms it in a custom mode, none that plays a media item or groups
players, none that sends a command to a remote or a vacuum, none that
sounds a siren with a tone or for a duration, and none
for a text in password mode. The full list is in
`docs/tools.md`.

## Without asking each time

A rule with the effect `allow` lets the application switch what it
selects without asking. A rule with `deny` keeps an entity dark even where
another rule allows it: the strictest effect wins.

A work session (`docs/changing-configuration.md`) approves what you tick for a
time: changes of configuration, and with a tick of its own the switching your
rules ask about. A lock, an alarm panel or a garage door, and running a scene, a
script or an automation, wait for you all the same.

## What is recorded

Every call, waiting, refused or run, is in the audit log; a call that
runs after the approval is announced there before anything is sent, and
its outcome follows. So is every
approval, denial and expiry, with the Home Assistant user who decided.
The kill switch on the same page stops approved calls as well.

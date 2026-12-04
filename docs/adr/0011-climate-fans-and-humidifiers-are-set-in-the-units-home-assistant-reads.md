# ADR 0011 — Climate devices, fans and humidifiers are set, a temperature in the unit Home Assistant reads it in; no entity without a registry entry is controlled

Status: accepted, 2026-12-04. The third kind of control tool in the form
ADR 0009 sets (*What every kind's record states*), step 8 of ADR 0007's
*Order of building* (0.45.0-dev). It supersedes ADR 0010's sentence that
a template entity without a registry entry "is not stopped as forwarding"
(`docs/adr/0010-…`, decision 3), and the two cases of ADR 0010's guard
that controlled an entity without a registry entry. The owner decided
the six points of the plan (`notes/adr0011-plan.md`, section 10), all as
recommended. The reference facts were read by Fable at these commits:

- Core `640ddbbc619`; paths without a prefix are relative to
  `homeassistant/`;
- probatio 0.13.0, the validator library Core pins (`pyproject.toml:85`),
  read from a copy of that version;
- the frontend `0a637a0d52a` (`F:` prefix);
- this repository `4b2f9a7`.

## Context

A thermostat, a fan and a humidifier are the first kind whose value has
a unit that is not the call's own.

- **The unit is the instance's.** `climate.set_temperature` reads
  `temperature` in the unit of the instance's unit system and converts
  it to the entity's own (`components/climate/services.py:140-144`). That
  unit is `°C` or `°F` and nothing else (`util/unit_system.py:64`,
  `const.py:606-611`), it is answered by `get_config`
  (`components/websocket_api/commands.py:752-762`, `core_config.py:716`,
  `util/unit_system.py:214-225`), and an administrator can change it
  while ha-airlock runs, without a restart (`components/config/core.py:63-96`,
  `core_config.py:772-782`). The frontend labels its control with exactly
  this value (`F:src/state-control/climate/ha-state-control-climate-temperature.ts:330`, `:358`).
- **An approval is bound to the arguments only.** Its key is the hash of
  client, tool and arguments (`internal/approval/approval.go`, `Key`), and
  a repeated call is matched by that key alone (`Resolve`). Without more,
  an approval given for "21 °C" runs as 21 °F after the unit changed.
- **Integrations of this kind forward.** A generic thermostat switches
  the heater or cooler the owner gave it
  (`components/generic_thermostat/climate.py:106`, `:455-483`, `:688-729`),
  a generic hygrostat its humidifier switch
  (`components/generic_hygrostat/humidifier.py:433-463`, `:636-646`),
  under a new context without the caller's user, or none, and both keep
  switching it later from sensor events and timers
  (`generic_thermostat/climate.py:557`, `:610`, `:711`). All of them, and
  template entities, take an optional `unique_id`
  (`generic_thermostat/climate.py:134`, `generic_hygrostat/__init__.py:72`,
  `group/fan.py:59`, `template/schemas.py:58`): without one they have no
  registry entry, and the forwarding list, which decides by the entry's
  integration, does not see them (ADR 0010, decision 3).

## Decision

1. **Services and fields.**

   | Tool | Field | Core |
   | --- | --- | --- |
   | `climate_turn_on`, `climate_turn_off` | — | `components/climate/services.py:188-199` |
   | `climate_set_temperature` | `temperature`, a number in the instance's unit | `:35-57` |
   | `climate_set_hvac_mode` | `hvac_mode`, one of Core's seven modes | `:206-214`; `components/climate/const.py:24-47` |
   | `climate_set_humidity` | `humidity`, a percentage | `:230-235` |
   | `fan_turn_on`, `fan_turn_off` | — | `components/fan/services.py:18-31` |
   | `fan_set_percentage` | `percentage`, a percentage | `:70-79` |
   | `humidifier_turn_on`, `humidifier_turn_off` | — | `components/humidifier/services.py:58-63` |
   | `humidifier_set_humidity` | `humidity`, a percentage | `:73-81` |

   **A temperature** is a number as ADR 0009 has it, sent with the
   client's digits and said with the unit the gate read for the call.
   **A mode** is one of `off`, `heat`, `cool`, `heat_cool`, `auto`, `dry`,
   `fan_only`, sent as Core names it and said in the server's words; Core's
   schema refuses any other (`Coerce(HVACMode)`, probatio
   `validators/coerce.py:80`), and the entity refuses a mode it does not
   have (`components/climate/entity.py:448-466`, `:501-504`). Checking the
   mode against the entity's own list when the call waits is left to the
   record of the free-string modes below (owner's decision 2): it would
   tell a client that may control but not read what the entity offers.
   **Humidity and speed** are percentages as ADR 0010 has them: Core
   coerces both to an integer (`Coerce(int)`), so digits only.

   What Core then does is its own, and the record says it: a
   temperature beyond the device's native range but inside the range as
   shown is **set to the limit**, not refused
   (`components/climate/services.py:134-138`, `:176`); a speed of 0 **turns
   the fan off** in Core's base class (`components/fan/entity.py:75-79`),
   which an integration may override; "turn on" a climate
   device picks a mode the sentence does not name
   (`components/climate/entity.py:566-588`). A device that lacks the
   feature is refused as `ServiceNotSupported` (`helpers/service.py:775`,
   `:789`), which the client reads as `service_validation_error`.

2. **The unit is a fact the gate reads at every call** (owner's
   decision 1). A tool declares what of Home Assistant its sentence needs
   (`catalog.Tool.Reads`); `climate_set_temperature` declares the
   temperature unit and no other tool declares anything. The gate reads
   it in the preflight, with `get_config`, through its own connection —
   never the tool's, which stays confined to its one service — decodes
   `unit_system.temperature` and nothing beside it, and maps it to one of
   two units the server knows. It hands the unit to `Act`, which says it
   in the sentence ("Set climate.x to 21.5 °C", "climate.x auf 21,5 °C
   stellen"); a unit it cannot read or does not know stops the call as
   `unresolved` before anything waits or is sent. The audit record holds
   it (`facts`), and **the approval is bound to it**
   (`approval.KeyBoundTo`): an approval of 21.5 °C is another approval
   than one of 21.5 °F, and a repeat after the unit changed waits again,
   stated in the new unit. The page's forecast reads it the same way.

3. **Refused.**
   - `set_temperature`'s `target_temp_low` and `target_temp_high` (two
     values; the tool has one) and its `hvac_mode` (two actions in one
     sentence).
   - `toggle` of all three: the sentence could not say what happens.
   - `fan.turn_on`'s `percentage` and `preset_mode`: the speed has its own
     tool.
   - `set_preset_mode`, `set_fan_mode`, `set_swing_mode`,
     `set_swing_horizontal_mode` of a climate device, `fan.set_preset_mode`,
     `fan.set_direction`, `humidifier.set_mode`: free strings
     (`components/climate/services.py:215-220`, `:236-253`), each checked by
     the entity against its own list. Not refused for security; they wait
     for a record that reads the entity's list.
   - `fan.increase_speed` and `decrease_speed`: the result depends on the
     present speed, which the sentence does not show. `fan.oscillate`: a
     boolean, no kind of value yet; addable on this record.

4. **Forwarding.** `generic_thermostat` and `generic_hygrostat` join the
   gate's forwarding list (`internal/resolve/resolve.go`,
   `forwardingIntegrations`). A fan group (`components/group/fan.py:226-245`),
   a switch shown as a fan (`components/switch_as_x/fan.py:43`) and a
   template fan or climate device (`components/template/fan.py:277-373`,
   `components/template/climate.py:158-164`) were stopped already. Fable's
   sweep: the platform files (153 `climate.py` and `overkiz/climate/`, 66
   `fan.py`, 17 `humidifier.py`), greps for a service call or script run
   and for a reference to other entities, every hit opened, and the
   manifests of the helper integrations among them. It is a grep: it
   does not find forwarding through a library, MQTT or a custom
   integration.

5. **No entity without a registry entry is controlled** (owner's decision
   3, the fix ADR 0010 left open). An entity the entity registry does not
   hold is known only by its state, which does not say who provides it,
   and its rules cannot place it by label, area or device
   (`internal/rules/rules.go`). In `gate.Decide`, a control call on such an
   entity is stopped as `unregistered` where the rules would let it go on
   — allow, or ask. Where the rules refuse, the refusal stays theirs: a
   stop before the rules would answer a client that may not control an
   entity whether the entity exists, which the gate does not tell
   (`TestOnlyEntitiesARuleSelectsAreControlled`). A group whose state lists
   members keeps its more exact `forwards`. Because the stop is in
   `Decide`, it holds for the tools, for a scene, script or automation
   that names such an entity, for the page's control cell and what-if,
   and for the watcher. Not for `read` and not for `configure:*`. The
   owner's remedy for an entity that should be controlled is a
   `unique_id` in its YAML.

   The plan placed the stop before the rules; it was moved behind them
   when the existing guard above turned red. Core does name the
   integration of an unregistered entity (`entity/source`,
   `components/websocket_api/commands.py:947-975`, called by the frontend
   `F:src/data/entity/entity_sources.ts:26`); applying the forwarding list
   to it would keep harmless YAML entities controllable. It is not used:
   the decision would rest on a command read no further than its handler,
   and on the list. It can come as an opening under its own record.

   Since 0.45.1-dev `forwards`, `own_app` and a move into an area that
   cannot be placed follow the same principle: each is told only where
   the rules would let the call go on (`Decide`'s comment;
   `TestOnlyEntitiesARuleSelectsAreControlled`,
   `TestAMoveThatCannotBePlacedIsRefusedByTheRulesFirst`).

6. **No lock minimum for this kind** (owner's decision 4). Climate
   devices and fans have no device class, so a minimum could only take a
   whole domain; a humidifier's two classes separate nothing dangerous.
   The worst case — heating turned off in frost — is the owner's rule to
   guard: `ask` for the domain `climate`.

7. **The sentences.** "Turn on climate.x" / "climate.x einschalten" (the
   same for fan and humidifier, and off), "Set climate.x to 21.5 °C" /
   "climate.x auf 21,5 °C stellen", "Set climate.x to the mode Heat" /
   "climate.x auf den Modus Heizen stellen", "Set fan.x to 40% speed" /
   "fan.x auf 40 % Geschwindigkeit stellen", "Set humidifier.x to 45%
   humidity" / "humidifier.x auf 45 % Luftfeuchtigkeit stellen". The
   English names of the modes are Core's (`components/climate/strings.json`);
   the German ones are the server's.

8. **The measurement** runs on the test instance (`CLAUDE.md`) on Core's
   demo (`components/demo/climate.py:31-85`, `fan.py:35-90`), under rules it
   sets and removes through the page's API: the unit switched by
   `config/core/update` to see an approval in °C not run in °F, a generic
   thermostat made by its config flow to see `forwards`, a template switch
   in YAML without `unique_id` to see the gap on 0.44.0-dev and
   `unregistered` after. The demo's humidifiers have no `unique_id` and so
   no registry entry: they are refused as `unregistered`. A humidifier
   call that runs is tried with one discovered over MQTT (owner's decision
   6); where that does not come up, this record says the humidifier ran
   on the stand-in only. Its result is entered under *Measured* below.

### Guards

- `TestControlToolsAreExactlyTheDeclaredServices`,
  `TestControlValuesAreClosed`, `TestTemperatureIsStatedInTheUnitTheGateRead`,
  `TestModeIsOneOfCoresSeven` (`internal/catalog`);
  `TestEveryFormIsSaidInEnglishAndGerman`, `TestEveryModeIsSaidInEnglishAndGerman`
  (`internal/phrase`).
- `TestServedTemperatureIsApprovedWithTheInstancesUnit`: the approval in
  °C does not run once the stand-in answers °F, the call waits again in
  °F; an unreadable unit and `K` stop it as `unresolved`. Bites: the unit
  in `KeyBoundTo`, the refusal of an unknown unit, the unit's place in
  `Act`.
- `TestServedToolWithoutAFactReadsNoConfiguration`: only the tool that
  declares the unit makes the gate read it. Bite: the gate's condition on
  the declaration.
- `TestServedWhatIfSaysWhatTheGateRecords`, case "a temperature asks".
  Bite: `get_config` in the forecast's read-only commands.
- `TestServedThermostatsAndFanGroupsAreRefusedAsForwarding`. Bites: each
  of the two new entries.
- `TestServedEntityWithoutARegistryEntryIsNotControlled` and the case
  `light.yaml` of `TestServedSceneWriteDecidesEveryEntityItNames`; observed
  red before the stop existed. Bite: the stop in `gate.Decide`.
- `TestServedValueIsShownAsItIsSent`, `TestServedValueToolsFollowEveryDecision`
  and `TestServedValueToolOnAForwardingEntityIsRefused` hold temperature,
  mode, speed and humidity as kinds of value;
  `TestServedToolsSendHomeAssistantOnlyWhatTheyDeclare` holds the eleven
  tools.

## Consequences

- The owner approves a temperature with its unit, and an approval never
  runs in another unit than it was given in.
- An entity written in YAML without a `unique_id` — a template entity,
  a generic thermostat, also a harmless one — is no longer controlled
  through ha-airlock, nor named by configuration that acts. Calls that
  ran before are refused as `unregistered`.
- Between the gate's read and Core's handler the unit can still change
  (milliseconds); Core's service takes no unit to send with the call.
  The window is accepted.

## Better than others, better than before, the right cut

**Better than the comparison targets.** ha-mcp was not read (not on this
machine); ADR 0009's comparison stands, unverified. Against the frontend,
a caller that works: it shows the unit beside the control and sends a
bare number, and nothing ties the two together across time. Here the
unit is part of what is approved.

**Better than before.** Thermostats, fans and humidifiers were reachable
only through configuration that acts. They are now controlled directly,
with the quantity and its unit in the owner's language. The forwarding
list no longer has a hole under it: an entity the registry does not hold
is not controlled, whoever provides it.

**The right cut.** `Act` stays pure: the gate reads, the tool declares
what its sentence needs, and a tool can neither forget the read (no unit,
no sentence) nor do it itself (confined). The approval binds everything
the sentence says. The gap is closed where every control decision
already passes, not in the resolver and not per tool.

**Is it the best architecture?** Not yet in four respects: the unit is
read by the gate and applied by Core in two steps; Core's clamp can set
a limit instead of the value shown; forwarding is still a list someone
read, since nothing in Core tells whether a provider acts on other
entities; and the unregistered stop is blunt — it takes harmless YAML
entities with it, and the owner pays with a `unique_id`.

## Measured

On the test instance (Home Assistant OS, Core 2026.12.0, 2026-12-04),
with Core's demo entities, by a driver that the page's API approved as a
client of the profile `local`, reaching the published port under the
configured public host. Rules were applied through the page's API and
put back at the end (`d7dde984…`).

- **The gap, before and after.** A template switch written in YAML
  without `unique_id`, whose `turn_on` switches an `input_boolean`, and
  its twin with a `unique_id`. On ha-airlock 0.44.0-dev, under a rule
  that allows the domain `switch`, `switch_turn_on` on the first ran and
  the helper turned on under the context of the user `ha-airlock`; the
  twin was refused as `forwards`. After the update to 0.45.0-dev the same
  call is refused as `unregistered` and the helper stays off; the twin is
  still `forwards`. `humidifier_turn_off` on the demo's
  `humidifier.humidifier`, which has no registry entry, is refused as
  `unregistered`.
- Before the measuring rules, `climate_turn_off` on `climate.heatpump` is
  refused: no rule allows it. This is the negative control of the steps
  below.
- Under `allow`: `climate.heatpump` set to 21 (shown 21 in the
  instance's °C; the entity's own unit is °F), modes `off` and `heat`,
  on and off; `fan.ceiling_fan` set to 33, off, on (Core chose 67) and
  set to 0, which turned it off. Each state carries the context of the
  user `ha-airlock`.
- Core refuses, and the client reads `service_validation_error`: 50 °C
  on `climate.heatpump`, a temperature on `climate.ecobee` (no single
  target), `heat_cool` on `climate.heatpump`, a speed on
  `fan.preset_only_limited_fan`.
- The server refuses, nothing sent: `target_temp_low`, `hvac_mode`
  beside `temperature`, the mode `warm`, a percentage of `40.5`,
  `preset_mode` on `fan_turn_on`, a humidity of `45.5`.
- Under `ask` for `climate.hvac`: the page shows "Set climate.hvac to
  22.5 °C" and "climate.hvac auf 22,5 °C stellen"; after approval the
  repeated call set 22.5; 22.6 waited again. A humidity of 50 showed
  "climate.hvac auf 50 % Luftfeuchtigkeit stellen" and ran after
  approval.
- **The unit.** A call of 23 waited as "… 23 °C"; repeated, it added no
  request. The unit system was switched to `us_customary` by
  `config/core/update`; the same call repeated waited a second time, as
  "… 23 °F". The 23 °C request was approved; the call repeated under °F
  did not run (the state kept 22.5). Back to `metric`, the same call ran
  under the approval in °C and set 23. The audit records hold
  `facts: temperature_unit=°C` and, for the two calls under °F,
  `temperature_unit=°F`.
- A generic thermostat made by its config flow, its heater the template
  switch: `climate_set_temperature` and `climate_set_hvac_mode` on it
  are refused as `forwards`; nothing changed.
- A humidifier discovered over MQTT, with a `unique_id` (owner's
  decision 6): `humidifier_turn_on`, `humidifier_set_humidity` 45 and
  `humidifier_turn_off` ran under the user `ha-airlock`.
- With the kill switch engaged, `fan_turn_on` is refused as `halted`;
  released, the next call runs.
- The page reports the audit log verified (87 of 87). The YAML, the
  thermostat, the MQTT humidifier and their registry entries were
  removed; the unit system is `metric` again.

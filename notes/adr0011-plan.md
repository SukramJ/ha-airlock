# ADR 0011 — climate, fan and humidifier; the unit in the sentence; no control without a registry entry

Plan and fact note for PR 3 of ADR 0007's step 8 (0.45.0-dev), in the form of `notes/adr0007-step8-plan.md`. Read by Fable on 2026-12-04 at:

- Core `640ddbbc619`; paths without a prefix are relative to `homeassistant/`;
- probatio 0.13.0 (`pyproject.toml:85`, `requirements.txt:42`), read from a copy of that version outside Core's tree;
- the frontend `0a637a0d52a` (`F:` prefix);
- this repository `4b2f9a7`.

Nothing was run, no instance was touched, no guard was observed. Everything not read is under *Unverified*.

## 1. What is there (read)

### This repository

- `Act` is `func(args) (Action, error)`, pure (`internal/catalog/catalog.go:129-132`); its one caller is the preflight (`internal/gate/gate.go:390`). `controlTool` derives schema, check, service data and sentence from one `field` (`internal/catalog/control.go:227-331`); three kinds exist: `number`, `option`, `percent` (`:41-58`).
- The preflight reads Home Assistant itself, through the `core` it is handed: the registries (`gate.go:540`), the names (`:1255-1268`). The tool's handler gets a connection confined to its endpoints (`gate.go:309`, `confine.go:97-128`). A forecast hands the preflight `readOnly`, which passes only the commands of `readsOnly` (`internal/gate/whatif.go:68`, `:109-114`); `get_config` is not among them.
- The approval key is the hash of client, tool and arguments (`internal/approval/approval.go:203-242`). A repeated call is found by its key alone: `Resolve` returns the stored status and never compares the sentence of the repeat with the one parked (`:249-261`). `KeyBoundTo` adds a state to the key; R2 uses it (`:211-213`).
- Every decision about control passes `gate.Decide`: a tool call (`gate.go:544`), the page's cells and the watcher (`DecideClass` → `DecideEntity`, `internal/gate/opened.go:67-75`, `gate.go:574-579`), configuration that acts (`judgeNamed`, `internal/gate/content.go:346`), what was written (`internal/gate/written.go:427`). The forwarding stop is one line there (`gate.go:639`).
- An entity without a registry entry is resolved from its state: id, device class, and whether the state lists members (`internal/resolve/resolve.go:166-192`, `:278-306`). `Forwards` answers for it from the members only (`:318-326`). Selectors over device, area, floor, label never match it (`internal/rules/rules.go:329-331`); entity, domain and device class do (`:321-328`).
- `forwardingIntegrations` is `group`, `switch_as_x`, `template` (`resolve.go:312`).

### Core: the services

**climate** (`components/climate/services.py`).

| Service | Schema | Handler, features |
| --- | --- | --- |
| `turn_on`, `turn_off` | none (`:188-199`) | need `TURN_ON` / `TURN_OFF`. Without an integration's own method, `turn_on` picks the one mode that is not off, else the first of heat_cool, heat, cool (`components/climate/entity.py:566-588`); `turn_off` sets mode off (`:594-605`) |
| `toggle` | none (`:200-205`) | |
| `set_hvac_mode` | `hvac_mode`: `Coerce(HVACMode)` (`:206-214`) | the mode must be in the entity's `hvac_modes`, else `ServiceValidationError` (`entity.py:448-466`, `:501-504`) |
| `set_temperature` | at least one of `temperature`, `target_temp_high`, `target_temp_low`; `temperature` exclusive of the pair, the pair inclusive; each `Coerce(float)`; optional `hvac_mode` (`:35-57`) | see section 2 |
| `set_humidity` | `humidity`: `Coerce(int)`, no `Percentage` (`:230-235`) | needs `TARGET_HUMIDITY`; refused outside the entity's `min_humidity`..`max_humidity` (`:60-84`), default 30..99 (`components/climate/const.py:20-21`) |
| `set_preset_mode`, `set_fan_mode`, `set_swing_mode`, `set_swing_horizontal_mode` | `cv.string` (`:215-220`, `:236-253`) | each checked against the entity's own list (`entity.py:448-466`, `:486-…`, `:514-518`) |

`HVACMode` is exactly `off`, `heat`, `cool`, `heat_cool`, `auto`, `dry`, `fan_only` (`components/climate/const.py:24-47`). `Coerce(HVACMode)` is `HVACMode(value)` (probatio `validators/coerce.py:80`): any other string is refused by the schema.

**fan** (`components/fan/services.py`).

| Service | Schema | Note |
| --- | --- | --- |
| `turn_on` | optional `percentage` `All(Coerce(int), Percentage())`, optional `preset_mode` `cv.string` (`:18-28`) | without either, the integration chooses the speed (`components/fan/entity.py:157-183`) |
| `turn_off` | none (`:29-31`) | |
| `set_percentage` | `percentage`: `All(Coerce(int), Percentage())`, needs `SET_SPEED` (`:70-79`) | **0 turns the fan off** before the value is set (`components/fan/entity.py:75-79`) |
| `toggle`, `increase_speed`, `decrease_speed` (`percentage_step`), `oscillate` (`oscillating`: boolean), `set_direction` (`direction`: `cv.string`, optional), `set_preset_mode` (`cv.string`) | `:32-69`, `:80-85` | |

**humidifier** (`components/humidifier/services.py`).

| Service | Schema | Note |
| --- | --- | --- |
| `turn_on`, `turn_off`, `toggle` | none, no feature needed (`:58-66`) | |
| `set_humidity` | `humidity`: `All(Coerce(int), Percentage())` (`:73-81`) | refused outside the entity's range (`:26-50`), default 0..100 (`components/humidifier/const.py:46-47`) |
| `set_mode` | `mode`: `cv.string`, needs `MODES` (`:67-72`) | |

**Coercion.** `Coerce(int)` is `int(value)` (probatio `validators/coerce.py:80`), `Percentage` returns the value unchanged (`validators/comparison.py:383-386`): `45.5` is set as `45`, as ADR 0010 found for positions. `Coerce(float)` keeps a decimal. An entity that lacks the feature a service needs is refused as `ServiceNotSupported`, a `ServiceValidationError` (`helpers/service.py:775`, `:789`, `exceptions.py:442-445`). Climate and fan have no device class (none in `components/climate/const.py`, `components/fan/const.py`); a humidifier is `humidifier` or `dehumidifier` (`components/humidifier/const.py:78-82`).

**A caller that works.** The frontend sends `temperature` alone, or the pair, to `climate.set_temperature` (`F:src/state-control/climate/ha-state-control-climate-temperature.ts:186-199`), `percentage` to `fan.set_percentage` (`F:src/state-control/fan/ha-state-control-fan-speed.ts:74-77`), `humidity` to `humidifier.set_humidity` (`F:src/state-control/humidifier/ha-state-control-humidifier-humidity.ts:124-129`).

## 2. The temperature unit — the record's design question

### What Core does

- `set_temperature` takes the value **in the instance's unit**. The handler converts it from `hass.config.units.temperature_unit` to the entity's `native_temperature_unit` (`components/climate/services.py:140-144`) and checks it against the entity's range (`:164-175`). A value outside the native range but inside the range as shown (converted and rounded) is **clamped to the native limit, not refused** (`:134-138`, `:176`): what is set can differ from what was sent by less than the rounding step.
- The instance's unit is `°C` or `°F` and nothing else (`util/unit_system.py:64`, `const.py:606-611`).
- It is exposed by the WebSocket command `get_config`, which answers `hass.config.as_dict()` (`components/websocket_api/commands.py:752-762`), whose `unit_system` (`core_config.py:716`) carries `temperature` (`util/unit_system.py:214-225`). The same dict holds latitude, longitude, the config directory and the URLs (`core_config.py:690-703`). The frontend labels its temperature control with exactly this value (`F:src/state-control/climate/ha-state-control-climate-temperature.ts:330`, `:358`).
- A climate entity's state repeats it as the attribute `temperature_unit` (`components/climate/entity.py:157-161`).
- **It can change while the server runs.** An administrator's `config/core/update` with `unit_system` takes effect at once, no restart (`components/config/core.py:63`, `:67-76`, `:79-96`; `core_config.py:772-776`, `:778-782`).

### The design

**Recommended (a): a declared fact, read by the gate at every call, said in the sentence, bound into the approval.**

1. The tool declares that its sentence needs the instance's temperature unit (a closed field of `catalog.Tool`, e.g. `Reads: TemperatureUnit`). `Act` becomes `func(args, facts Facts)`, `Facts` a closed struct, not a map. `Act` stays pure: it computes from what it is given.
2. The **gate** reads the fact in the preflight, beside the registries, with `get_config`, decoding `unit_system.temperature` and nothing else, and maps it to a closed set of two (`phrase.Celsius`, `phrase.Fahrenheit`). Any other answer, or none, stops the call as `unresolved` before anything is parked or sent. A tool that declares the fact and gets none refuses (`Act` errors on the zero unit): fail closed, no default of `°C`.
3. The unit is part of the value: "Set climate.x to 21.5 °C" / "climate.x auf 21,5 °C stellen". It is what is approved, shown and audited.
4. **The approval is bound to the unit**: the key is `KeyBoundTo(client, tool, args, "temperature_unit=…")`. Without this the design has a hole: the key holds client, tool and arguments, and `Resolve` does not compare sentences, so an approval of "21 °C" would run after the unit was switched as 21 °F. With the binding a changed unit is another key: the repeat parks again with the new sentence.
5. **Confinement.** The read is the gate's, like the registry reads; the handler's connection stays confined to `Service("climate", "set_temperature")` and cannot send `get_config`. `readsOnly` gains `get_config`, or the page's forecast of the tool is refused. `docs/tools.md` states the declared fact per tool, so that the catalogue still says everything a call makes the server read.
6. **Redaction.** Nothing of Home Assistant's text enters the sentence: the unit shown is the server's constant for one of two recognised values. The location fields of `get_config` are never decoded.

**Why not the others.** (b) Read once at start: wrong after `config/core/update`, silently. (c) No unit: the owner approves "21.5" of something, the one thing the sentence exists to prevent. (d) The client states the unit as an argument and the gate compares: it puts the unit into the key and the audit arguments for free, but the tool's arguments then are no longer Core's fields (one list, shown = sent), and a client that may control but not read has to guess. (e) The entity's `temperature_unit` attribute: the same value, through `get_states` (everything) instead of one small object; `get_config` is what the handler itself converts from.

**What (a) does not close.** Between the gate's read and Core's handler the unit can still change (milliseconds; Core's service takes no unit). And Core's clamp above. Both go into the record as limits.

**`hvac_mode` and plan §8 decision 4's "stronger, later".** Not now. The mode is Core's closed enum of seven; the tool takes exactly those, as a new kind of value (a choice of a list declared at compile time), said in the server's words in both languages. Whether the entity has the mode is Core's to refuse (`entity.py:501-504`), with no wrong action in between; a check at parking would only spare an approval that cannot run, and would tell a client without `read` the entity's list. The seam is the right one for it later: `Facts` can carry an entity's own list when preset, fan and swing modes get their record. Those are where the list is needed, because they are free strings.

## 3. The tools

Eleven, tier R1, class `control`, on the existing constructor.

| Tool | Field | Sentence (en / de) |
| --- | --- | --- |
| `climate_turn_on`, `climate_turn_off` | — | Turn on climate.x / climate.x einschalten |
| `climate_set_temperature` | `temperature`: number, with the instance's unit | Set climate.x to 21.5 °C / climate.x auf 21,5 °C stellen |
| `climate_set_hvac_mode` | `hvac_mode`: one of Core's seven | Set climate.x to the mode Heat / climate.x auf den Modus Heizen stellen |
| `climate_set_humidity` (decision 5) | `humidity`: percent | Set climate.x to 45% humidity / climate.x auf 45 % Luftfeuchtigkeit stellen |
| `fan_turn_on`, `fan_turn_off` | — | Turn on fan.x / fan.x einschalten |
| `fan_set_percentage` | `percentage`: percent | Set fan.x to 40% speed / fan.x auf 40 % Geschwindigkeit stellen |
| `humidifier_turn_on`, `humidifier_turn_off` | — | Turn on humidifier.x / humidifier.x einschalten |
| `humidifier_set_humidity` | `humidity`: percent | Set humidifier.x to 45% humidity / … |

New in `phrase`: a `Temperature` value (digits and unit), a `Mode` value (Core's identifier, said by a closed table of seven words per language), the forms `SetSpeed` and `SetHumidity`. New in `control.go`: the kinds `temperature` (a `number` whose sentence takes the unit from `Facts`) and `choice`. `percent` is reused: Core coerces both to int, so digits only.

**The record says of the sentences:** "Turn on climate.x" does not say which mode Core or the integration picks; "Set fan.x to 0% speed" turns the fan off.

**Refused.**

- `set_temperature`'s `target_temp_low`/`target_temp_high` (two values; the tool has one) and `hvac_mode` in the same call (two actions in one sentence). The closed arguments refuse them as unknown fields.
- `toggle` of all three: the sentence could not say what happens.
- `fan.turn_on`'s `percentage` and `preset_mode`: one service, one meaning; the speed has its own tool.
- `set_preset_mode`, `set_fan_mode`, `set_swing_mode`, `set_swing_horizontal_mode`, `humidifier.set_mode`, `fan.set_preset_mode`, `fan.set_direction`: free strings (plan §3). Not a security refusal: Core checks each against the entity's list. They wait for the entity-list fact.
- `fan.increase_speed`, `decrease_speed`: the result depends on the present speed, which the sentence does not show. `fan.oscillate`: a boolean, no such kind yet; addable on this record.

## 4. Forwarding

**Entries to add: `generic_thermostat`, `generic_hygrostat`.**

| Integration | Evidence | In the list |
| --- | --- | --- |
| `generic_thermostat` | the heater is any entity (`components/generic_thermostat/climate.py:106`); mode and temperature run the control (`:455-483`), which calls `homeassistant.turn_on`/`turn_off` on it (`:688-700`, `:717-729`) | **add** |
| `generic_hygrostat` | `turn_on`, `turn_off`, `set_humidity` run the control (`components/generic_hygrostat/humidifier.py:433-463`), which calls `homeassistant.turn_on`/`turn_off` on the switch (`:636-646`) | **add** |
| `group` (fan) | forwards every service to its members (`components/group/fan.py:226-245`) | there |
| `switch_as_x` (fan) | `FanSwitch` on `BaseToggleEntity` (`components/switch_as_x/fan.py:43`, `entity.py:141-160`) | there |
| `template` (fan, climate) | runs the owner's scripts (`components/template/fan.py:277-373`; `components/template/climate.py:158-164`, `:687-816`) | there |

**Two facts for the record and the comment at `resolve.go:308-311`.** The generic thermostat calls the heater under a **new child context without a user** (`climate.py:691-700`), the hygrostat without any context (`humidifier.py:639-646`): "under the caller's context" does not hold for them, and Core's own permission check does not see the caller. Both also keep switching the device **later**, from sensor events and timers (`climate.py:557`, `:610`, `:711`), long after the call that was approved.

**Method and limit.** `ls` of the platform files (153 `climate.py` and one `overkiz/climate/` directory, 66 `fan.py`, 17 `humidifier.py`), then two greps over them: for a service call or a script run (`services.async_call`, `async_run_script`, `Script(`), and for a reference to other entities (`cv.entity_id`, `EntitySelector`, `CONF_ENTITIES`, `hass.states.get`, `SERVICE_TURN_ON`); every hit opened; plus the manifests with `integration_type: helper` among those integrations (exactly the five above). Hits read and dismissed: `qbus` (a debouncer), `eq3btsmart` (reads a sensor), `lcn` (its own config key). It is a grep: it does not find forwarding through a base class in another file with other names, through a library, MQTT, or a custom integration. All three YAML platforms take an optional `unique_id` (`generic_thermostat/climate.py:134`, `generic_hygrostat/humidifier.py:91`, `group/fan.py:59`, `template/schemas.py:58`): without it the entry in the list decides nothing. Section 6 closes that.

## 5. Lock minimum

**Recommendation: none for this kind.** Climate and fan have no device class, so a minimum could only take the whole domain; a humidifier's two classes separate nothing dangerous. The harm of a wrong call is bounded by the entity's own range and is comfort and cost, not an opened house or gas. An owner who wants to be asked sets `ask` for the domain `climate`; that is a rule, as for water valves. One thing the record should say plainly: turning heating off in frost is the worst case here, and it is the owner's rule that guards it.

## 6. No control without a registry entry

**The gap (ADR 0010, decision 3).** `Forwards` knows an unregistered entity only by its state's members. A template entity, a generic thermostat or hygrostat, written in YAML without `unique_id`, has no entry and no members: it is controlled under a rule that allows its domain, and acts on entities nobody decided.

**How such an entity is handled today.**

| Path | Today |
| --- | --- |
| control tool | resolved from the state (`resolve.go:166-192`); stopped only if the state lists members; else the rules decide, by entity, domain, device class |
| configuration that acts (ADR 0008) | lock minimum, then `unknown_entity` if it has neither entry nor state (`content.go:342-345`), then `Decide` for `control`: same gap |
| page (what applies, what-if), watcher, written | the same `Decide` |
| read | decided by the rules; a list read from the entity registry denies an item whose entry is gone (`gate.go:590-597`) |

**The cut: one line, in `gate.Decide`, after the forwarding stop** (`gate.go:639-642`): for the class `control`, an entity target that is not `InRegistry` is stopped. Order: `forwards` first, so that an unregistered group keeps its more exact reason (`TestAGroupIsNotControlled`, `internal/gate/registry_test.go:384`).

- Decision **`unregistered`** (new). Audit: "refused: <id> has no entry in Home Assistant's entity registry, so what it acts on cannot be read". Client: "ha-airlock does not control an entity that Home Assistant's entity registry does not hold".
- A code of its own, not `unresolved`: `unresolved` means "could not be read", passes with the next call; this one stays until the owner gives the entity a `unique_id`.
- Because it is in `Decide`, it holds at once for the tools, for a scene, script or automation that names such an entity (refused when written; one written before is flagged as acting against the rules of today), for the page's `control` cell and for the watcher. No second place.
- Not for `read`, not for `configure:*` (an unregistered entity has no registry entry to configure; those tools fail in Core).

**What changes in existing tests.** `cmd/ha-airlock/covers_test.go:36` ("unregistered garage", waits) and `:43` ("unregistered blind", runs) both become refused as `unregistered`, nothing sent. ADR 0011 says that it supersedes ADR 0010's sentence on the unregistered template and those two cases of its guard; ADR 0010 is not edited. `rules.Guarded` over a state's device class stays live through `judgeNamed` (`content.go:342`) and the read filter.

**Touch beside the line.** `stop.unregistered` in `web/src/i18n/en.ts` and `de.ts`; `docs/rules.md:226`, `:243`; `resolve.go:158-160`, `:313-317` comments.

**What the owner loses.** Every entity that has only a state becomes uncontrollable through ha-airlock: YAML platforms without `unique_id`, harmless ones included. The remedy is the owner's: a `unique_id` in the YAML. The count on the owner's instance is a read (states without a registry entry) the coordinator can take before the wizard.

**Does Core say that such an entity is a template?** Yes — and step 8's plan did not know it. `entity/source` answers, for every live entity, the integration that provides it, unregistered ones included (`components/websocket_api/commands.py:947-975`; filled when the entity is added, `helpers/entity.py:1608-1614`); the frontend calls it (`F:src/data/entity/entity_sources.ts:26`). That makes a second shape possible: resolve an unregistered entity's integration from it and apply the forwarding list (decision 3).

**Guard.** `TestServedEntityWithoutARegistryEntryIsNotControlled` (composition root). The stand-in answers `not_found` for the registry entry and a state without members. Under a rule that allows control: `switch_turn_on` (the template shape), `cover_open_cover`, `climate_set_temperature` are refused, decision `unregistered`, the stand-in received no `call_service`; a scene that turns the entity on is refused with the same decision; the page's `control` cell says `stop: unregistered`; `states_get` still lists it. Control of the registered twin runs: that is the negative control. **Bite line:** the new stop in `gate.Decide`. Test-first: the reproducer is written and observed red on `4b2f9a7` (the call runs) before the line exists.

## 7. Measurement on the test instance

The demo (`components/demo/`), read at the pin; entity ids are derived from the names and **must be read from the instance first**.

| Entity (expected id) | What it has | Source |
| --- | --- | --- |
| `climate.heatpump` | native **°F**, target 68, modes heat/off, `TARGET_TEMPERATURE`, on/off | `climate.py:31-48`, `:122-141` |
| `climate.hvac` | °C, target 21, every mode but heat_cool, target humidity (step 5), fan and swing modes | `:49-67` |
| `climate.ecobee` | °C, **no single target** (range 21–24), every mode but heat, presets | `:68-85` |
| `fan.living_room_fan`, `fan.percentage_full_fan` | speed, oscillate, direction, presets | `fan.py:15-21`, `:35-46`, `:54-65` |
| `fan.ceiling_fan`, `fan.percentage_limited_fan` | speed only | `:22-24`, `:47-53`, `:66-77` |
| `fan.preset_only_limited_fan` | presets, **no speed** | `:78-90` |
| `humidifier.humidifier`, `.dehumidifier`, `.hygrostat` | range 0..100 (default) | `humidifier.py:26-49` |

Ranges: a climate without its own limits has 7..35 °C, converted to its unit (`components/climate/const.py:18-19`, `entity.py:631-640`). `fan.turn_on` without a speed sets 67 (`demo/fan.py:186-199`). None forwards (no service call in the three files).

**The demo humidifiers have no `unique_id`** (`demo/humidifier.py`: the word does not occur), so no registry entry: after section 6 none of them can be controlled. They are the ready-made target for the refusal, and there is no demo target for a humidifier call that runs (decision 6).

Steps, rules set and removed through the page's API as for ADR 0010 (allow `control` for the three domains; `ask` for `climate.hvac`):

0. Negative control: before the rules, `climate_turn_off` on `climate.heatpump` is refused (no rule).
1. Allow: `climate_set_temperature` 20 on `climate.heatpump` (attribute `temperature` 20; Core converted to the entity's °F), `climate_set_hvac_mode` `off` and `heat`, `climate_turn_on`/`off`; `fan_set_percentage` 33 on `fan.ceiling_fan`, `fan_turn_off`, `fan_turn_on` (expect 67), `fan_set_percentage` 0 (expect off); `climate_set_humidity` 50 on `climate.hvac`. Each state carries the context of the user `ha-airlock`.
2. Ask: `climate_set_temperature` 22.5 on `climate.hvac`: the page shows "… to 22.5 °C" and "… auf 22,5 °C stellen"; approved, repeated, runs; 22.6 waits again.
3. Core refuses: temperature 50 on `climate.hvac` (out of range); a temperature on `climate.ecobee` (no single target, `services.py:91-98`); `heat_cool` on `climate.hvac` (not its mode); a speed on `fan.preset_only_limited_fan`; humidity 20 on `climate.hvac` (below 30). The client reads the code only.
4. The server refuses: `target_temp_low`, `hvac_mode` beside `temperature`, mode `"warm"`, percentage `40.5`, `preset_mode` on `fan_turn_on`. Nothing sent.
5. **The unit.** With the call of step 2 waiting as "… 23 °C": `config/core/update` `{"unit_system": "us_customary"}` by the admin token; the same call repeated parks a **second** request, "… 23 °F" (positive control: the sentence follows the instance). Approve the °C request, repeat: it does not run (the binding's bite, live). Negative control: before the switch, the repeat adds no request. Then back to `metric`, `get_config` read to confirm. Cost: two WebSocket writes on the test instance, no restart; `update_units` is left out, so no sensor unit is rewritten (`components/config/core.py:72-76`).
6. Forwarding: a `generic_thermostat` made by its config flow (it has a registry entry) over a demo switch: `climate_set_temperature` on it is refused as `forwards`, the switch keeps its state.
7. **The gap.** On 0.44.0-dev, before the update: a template switch in YAML without `unique_id` (written through the SSH App, `template.reload`), whose `turn_on` switches an `input_boolean`; `switch_turn_on` on it under a rule that allows the domain `switch` runs and the helper flips — the gap, observed. After the update to 0.45.0-dev the same call is refused as `unregistered`, the helper does not flip. Control: the same template with a `unique_id` is refused as `forwards` in both versions. And `humidifier_turn_off` on `humidifier.humidifier` is refused as `unregistered`, after a read confirmed that the registry answers `not_found` for it.
8. Kill switch, audit log verified, rules back at `d7dde984…`, the YAML and the thermostat removed.

## 8. Guards

Through the composition root unless said.

| # | Guard | Bite line |
| --- | --- | --- |
| G1 | `TestControlToolsAreExactlyTheDeclaredServices`, eleven rows | an entry in `controlTools` without a case |
| G2 | `TestControlValuesAreClosed` (`internal/catalog`): `target_temp_low`, `hvac_mode` beside `temperature`, a mode outside the seven, `"Heat"`, percentage 101 and 40.5, `preset_mode` on `fan_turn_on` refused before anything is sent | the `choice` case of `field.read`; the strict decode |
| G3 | `TestServedTemperatureIsApprovedWithTheInstancesUnit`: the stand-in answers `°C`; the call parks, the page's API carries "21.5 °C"; the stand-in switched to `°F`, the approved call repeated does not run and a second request says "°F"; with `get_config` failing or answering `K` the call stops as `unresolved`, nothing parked or sent | the unit in the `KeyBoundTo` call; the refusal of an unknown unit; the unit's place in `Act`'s sentence |
| G4 | `TestServedForecastOfATemperatureSaysTheUnit`: the page's what-if of the tool answers, with the sentence | `get_config` in `readsOnly` |
| G5 | `TestServedToolsSendHomeAssistantOnlyWhatTheyDeclare` holds with the new tools: the handler sent `get_config` never; a tool that does not declare the fact never causes the read | the gate's condition on the tool's declaration |
| G6 | `TestServedValueToolOnAForwardingEntityIsRefused`, extended: a climate of `generic_thermostat`, a humidifier of `generic_hygrostat`, a fan of `group` | each of the two new entries in `forwardingIntegrations` |
| G7 | `TestServedEntityWithoutARegistryEntryIsNotControlled` (section 6) | the stop in `gate.Decide` |
| G8 | `TestServedValueIsShownAsItIsSent`, `TestServedValueToolsFollowEveryDecision`: temperature, mode, speed, humidity as kinds | table extension |
| G9 | `TestEveryFormIsSaidInEnglishAndGerman` (`internal/phrase`): both units, all seven modes, the two new forms; a mode without a word fails | a case of `german()`; an entry of the mode table |
| G10 | `docs/tools.md` equals the generator's output | — |

## 9. Cut and touch points

One PR, `feature/adr0011-climate`, commits in this order:

1. `fix(gate): no control of an entity without a registry entry` — reproducer first, observed red on `4b2f9a7`, then the stop; `covers_test.go` cases; the two i18n keys (`make web`); `docs/rules.md`. Coordinator (a security path).
2. `feat(phrase): temperature with its unit, the hvac modes, speed and humidity` — `impl`, on the existing pattern; G9.
3. `feat(gate): a tool's sentence can need a fact the gate reads` — `Tool.Reads`, `Act(args, facts)`, the read, `KeyBoundTo`, `readsOnly`; no tool uses it yet except through a test tool. Coordinator.
4. `feat(catalog): climate, fan and humidifier` — the eleven tools, the two kinds, the two forwarding entries with the corrected comment; G1–G8; `docs/tools.md` regenerated.
5. `docs: ADR 0011` — the record in ADR 0009's six points, `docs/adr/README.md`, `CHANGELOG.md` (*Added* the tools; *Changed* the unregistered refusal, which is user-visible and can take away something that worked), `config.yaml` 0.45.0-dev, `CLAUDE.md` state lines ("twenty control tools" → thirty-one, the ADR list) and the tree's `resolve/` line if the fact reader lives there, `CONCEPT.md` §4, ADR 0007 row 8.
6. After the merge and the measurement: *Measured* in ADR 0011 and the hand-over, as #174 did.

Fable reads before the merge: commit 1 and 3, `control.go`, the ADR's Core citations.

## 10. Decisions of the owner

1. **How the unit reaches the sentence.** *Recommended:* a fact the tool declares, read by the gate with `get_config` at every call, said in the sentence, bound into the approval key. It is the only option in which the owner approves the quantity Core will act on and a changed unit cannot ride on an old approval. *Alternatives:* the client states the unit and the gate compares; read once at start; no unit.
2. **`hvac_mode` against the entity's own list.** *Recommended:* Core's closed enum now, Core refuses a mode the entity lacks; the entity-list fact comes with the record for preset, fan and swing modes, on the same seam. The enum is already a closed, server-worded value; the list check would add a read and tell a control-only client the entity's modes. *Alternative:* build the entity read now.
3. **The unregistered gap.** *Recommended:* refuse control of every entity without a registry entry, in `gate.Decide`, as its own decision `unregistered`. One line that fails closed, covers every forwarding YAML platform at once and matches the rules, which cannot place such an entity by label, area or device. *Alternative:* read `entity/source` and apply the forwarding list to unregistered entities too: nothing harmless is lost, but the decision then rests on a command not read beyond its handler, and on the list. It can follow later as an opening under its own record; the tightening does not block it. *Alternative:* the recommended cut under the existing code `unresolved`.
4. **Lock minimum.** *Recommended:* none for climate, fan, humidifier; `ask` for a domain is the owner's rule. There is no class to hang it on and no harm of the kind the minimum exists for. *Alternative:* raise the whole domain `climate`.
5. **`climate_set_humidity` as an eleventh tool.** *Recommended:* yes. Same kind of value, one table row, and the only humidity call that can run on the test instance. *Alternative:* the ten of the plan.
6. **A humidifier call that runs, measured.** *Recommended:* try a humidifier discovered over MQTT on the test instance (Mosquitto App, a discovery message with a `unique_id`: a registry entry, integration `mqtt`); if that does not come up within a bounded effort, the record says that a humidifier ran on the stand-in only. A kind's record should not rest on the stand-in where the instance is free to use. *Alternative:* stand-in only, stated.

### Decided by the owner, 2026-12-04

All six as recommended (wizard): 1 the unit is a fact the tool declares,
read by the gate with `get_config` at every call, said in the sentence and
bound into the approval key; 2 `hvac_mode` is Core's closed enum of seven;
3 control of an entity without a registry entry is refused in
`gate.Decide` as its own decision `unregistered`; 4 no lock minimum for
this kind; 5 `climate_set_humidity` is the eleventh tool; 6 a humidifier
discovered over MQTT is tried for the positive measurement, else the
record says stand-in only. Read on the test instance before the wizard:
the demo's climates and fans have registry entries (platform `demo`), its
three humidifiers have none.

## 11. Better than others, better than before, the right cut

**Better than the comparison targets.** ha-mcp was not read (not on this machine); ADR 0009's comparison stands, unverified. Against the frontend, which is a caller that works: it shows the unit beside the control and sends a bare number; nothing ties the two together across time. Here the unit is part of what is approved.

**Better than before.** Thermostats, fans and humidifiers were reachable only through configuration that acts. They are now controlled directly, with the quantity and its unit in the owner's language. The forwarding list no longer has a hole under it: an entity the registry does not hold is not controlled, whoever provides it.

**The right cut.**

- `Act` stays pure; the gate reads; the tool declares what its sentence needs. The read cannot be forgotten by a tool (no unit, no sentence) and cannot be done by a handler (confined).
- The approval binds everything the sentence says: arguments, and the fact.
- The gap is closed where every control decision already passes, not in the resolver and not per tool.

**Is it the best architecture?** Not yet in four respects:

- The unit is read by the gate and applied by Core in two steps; Core offers no way to send it with the call.
- Core's clamp can set a limit instead of the value shown.
- Forwarding is still a list someone read; `entity/source` tells the provider of every entity, but nothing in Core tells whether a provider acts on other entities.
- The unregistered refusal is blunt: it takes harmless YAML entities with it, and the owner pays with a `unique_id`.

## Unverified

- ha-mcp: not read.
- The demo's entity ids; that the demo humidifiers have no registry entry on the instance (read from the source only: no `unique_id`).
- That `config/core/update` changes the unit when `unit_system` is set in `configuration.yaml`; whether it raises a repair issue; whether the test instance's unit is metric.
- The YAML schema of a template switch at the pin (`template/switch.py` not read): read it before writing the YAML of step 7.
- The MQTT route of decision 6: App install, the config flow by token, discovery — none read.
- `generic_thermostat` and `generic_hygrostat` config flows by token (step 6).
- That no test besides `covers_test.go:36`, `:43` controls an unregistered entity without members: found by grep for `not_found` only; `internal/gate/gate_test.go` and the stand-in's default were not read.
- How `TestServedToolsSendHomeAssistantOnlyWhatTheyDeclare` accounts for the gate's own reads (read only in part).
- Whether `entity/source` is documented as API; its handler and the frontend's call were read, nothing else.
- `overkiz/climate/` (a directory of platform files): covered by the second grep only.
- The fan and humidifier base classes beyond the lines cited; `climate/entity.py:486-500`, `:528-560` (cited by pattern, not opened).
- The German words for the seven modes and the two forms: a proposal, the owner's to correct.
- No guard was run and no bite proof observed.

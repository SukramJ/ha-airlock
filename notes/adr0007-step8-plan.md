# ADR 0007, step 8 — more control tools, each kind under its own record

Planned by Fable on 2026-12-04, from ADR 0007 (*Order of building* row 8, `docs/adr/0007-…:427`; the minimum for locks, `:201-210`). This repository is read at `ea39765`, Core at `640ddbbc619`, the frontend at `0a637a0d52a`. ha-mcp was **not read**: `../../GitHub-Ext/ha-mcp` does not exist on this machine. The owner's decisions are in section 8; the sections before describe the recommended options. Nothing here was run; section 4 is a specification.

## 1. What is there (read)

### This repository

- **"Record" means an ADR.** ADR 0007 uses the word for itself ("which this record does not follow", `:207`) and says of locks: "every control tool for them that a later record adds is tested against it" (`:208-210`). ADR 0008 says the same of its own extensions: "Each gets its own ADR, with a read of what it reaches" (`docs/adr/0008-…:437`). Row 8 therefore asks for one decision record per kind of control tool, not for a catalogue field.
- **Six control tools, one constructor.** `entityService(domain, service, title, form)` builds a tool that takes `entity_id` and nothing else, declares `Tier: R1`, `Class: rules.Control`, a named entity as subject and `Service(domain, service)` as its only endpoint (`internal/catalog/control.go:28-100`). `controlTools` lists light, switch and input_boolean, on and off (`:104-109`). ADR 0005 fixed that set and that there is "no service data" (`docs/adr/0005-…:65-68`).
- **The sentence.** `phrase.Sentence{Form, Noun, Object}`; the forms are Run, TurnOn, TurnOff, Create, Change, Delete (`internal/phrase/phrase.go:55-78`). There is no form that carries a value. `catalog.Action` says of the sentence: "nothing in it is text the client chose freely" (`control.go:16-19`).
- **What the gate already does for every tool of class `control`**, independent of the tool:
  - the entities the tool acts on must be exactly the decided subjects, else `undeclared_action` (`internal/gate/gate.go:389-401`);
  - an entity that forwards is refused (`gate.go:637-642`); forwarding is a list of integrations, `group`, `switch_as_x`, `template`, plus an unregistered entity whose state lists members (`internal/resolve/resolve.go:307-326`);
  - ha-airlock's own App is refused (`gate.go:643-647`);
  - the lock minimum raises `allow` to `ask` for `lock`, `alarm_control_panel` and a `cover` of class garage, door or gate (`internal/rules/rules.go:457-459`, `:521-534`).
- **An approval is bound to the exact arguments.** `approval.Key(client, tool, args)` hashes the canonical JSON; numbers keep their digits, so `1` and `1.0` are different arguments (`internal/approval/approval.go:199-221`).
- **The audit record holds the arguments** (`internal/audit/audit.go:59-60`).
- **Confinement checks the service, not the target.** `confined.Call` reads domain and service of a `call_service` and admits it against the declared endpoints (`internal/gate/confine.go:90-116`). The `target` and the `service_data` the tool sends are not compared with anything.
- **Guards in place:** `TestControlToolsAreExactlyTheDeclaredServices` (`internal/catalog/control_test.go:25`), `TestServedToolsSendHomeAssistantOnlyWhatTheyDeclare` and `TestSneakedRequestsReachAnUnconfinedCore` (`cmd/ha-airlock/confine_test.go:213`, `:120`), `TestActionRunsOnlyAfterApprovalInTheSidebar` (`cmd/ha-airlock/serve_test.go:740`), `TestEveryDeclaredNounIsSaidInEveryLanguage` (`internal/catalog/phrase_test.go:11`).

### Home Assistant Core (`640ddbbc619`, paths under `homeassistant/`)

- **The command.** `call_service` takes `domain`, `service`, optional `target` (`cv.ENTITY_SERVICE_FIELDS`) and optional `service_data` (`components/websocket_api/commands.py:347-352`). The target fields are `entity_id`, `device_id`, `area_id`, `floor_id`, `label_id` and an exclude block (`helpers/config_validation.py:1384-1403`). The frontend sends a cover position as `callService("cover", "set_cover_position", {entity_id, position})` (`src/panels/lovelace/card-features/hui-cover-position-card-feature.ts:158-161` @`0a637a0d52a`).
- **Service fields per domain** (all are entity services; schema as registered):

| Domain | Service: fields | Source |
| --- | --- | --- |
| `input_number` | `set_value`: `value` float, refused outside the entity's range; `increment`, `decrement`: none | `components/input_number/services.py:36-41`, `:61-71` |
| `input_select` | `select_option`: `option` string; `select_first`, `select_last`: none; `select_next`, `select_previous`: `cycle` bool; `set_options`: list (this changes configuration) | `components/input_select/services.py:42-70` |
| `input_button` | `press`: none | `components/input_button/services.py:35-37` |
| `input_text` | `set_value`: `value` string | `components/input_text/services.py:36-40` |
| `counter` | `increment`, `decrement`, `reset`: none; `set_value`: `value` int | `components/counter/services.py:14-25` |
| `timer` | `start`, `change`: `duration`; `pause`, `cancel`, `finish`: none | `components/timer/services.py:43-62` |
| `cover` | `open_cover`, `close_cover`: optional `speed` string; `set_cover_position`: `position` int 0-100, optional `speed`; `stop_cover`, `toggle`, the tilt services: none; `set_cover_tilt_position`: `tilt_position` int 0-100 | `components/cover/services.py:21-95` |
| `valve` | `open_valve`, `close_valve`, `stop_valve`, `toggle`: none; `set_valve_position`: `position` int 0-100 | `components/valve/services.py:20-54` |
| `fan` | `turn_on`: optional `percentage` int 0-100, optional `preset_mode` string; `turn_off`, `toggle`: none; `set_percentage`: `percentage`; `set_preset_mode`: string; `oscillate`: bool; `set_direction`: string; `increase_speed`, `decrease_speed`: optional `percentage_step` | `components/fan/services.py:18-85` |
| `climate` | `turn_on`, `turn_off`, `toggle`: none; `set_temperature`: at least one of `temperature`, `target_temp_high`, `target_temp_low` (floats), optional `hvac_mode`; `set_hvac_mode`: enum; `set_preset_mode`, `set_fan_mode`, `set_swing_mode`, `set_swing_horizontal_mode`: string; `set_humidity`: int | `components/climate/services.py:35-57`, `:188-253` |
| `humidifier` | `turn_on`, `turn_off`, `toggle`: none; `set_mode`: string; `set_humidity`: int 0-100 | `components/humidifier/services.py:58-80` |
| `number` | `set_value`: `value` float, refused outside the entity's range | `components/number/services.py:16-29`, `:45-49` |
| `select` | as `input_select` without `set_options` | `components/select/services.py:16-44` |
| `button` | `press`: none | `components/button/services.py:11-15` |
| `light` | `turn_on`: `transition`, `brightness`, `brightness_pct`, colour and effect fields | `components/light/const.py:193-206` (the rest of the schema not read) |
| `media_player` | thirty-odd services; `volume_set`: `volume_level` 0-1; `volume_mute`: bool; `play_media`, `browse_media`, `search_media`, `join` take content or other entities | `components/media_player/services.py:96-292` (fields read for `:168-197` only) |
| `vacuum` | `start`, `pause`, `stop`, `return_to_base`, `locate`, `clean_spot`: none; `set_fan_speed`: string; **`send_command`: `command` string and `params` dict or list** | `components/vacuum/services.py:94-153` |
| `lawn_mower` | `start_mowing`, `pause`, `dock`, `stop`: none | `components/lawn_mower/services.py:13-27` |
| `water_heater`, `siren` | registered; schemas not read | `components/water_heater/services.py:78-107`, `components/siren/services.py:106-120` |
| `lock` | `lock`, `unlock`, `open`: **optional `code` string** | `components/lock/services.py:10-12`, `:20-31` |
| `alarm_control_panel` | `alarm_disarm`, the arm services: **optional `code` string** | `components/alarm_control_panel/services.py:18-20`, `:28-57` |
| `scene` | `turn_on`: `transition` | `components/scene/services.py:13-20` |
| `script` | `turn_on`: `variables`, a dict of anything | `components/script/services.py:19` |

- **A climate temperature is in the instance's unit, not the entity's.** The handler converts every temperature from `hass.config.units.temperature_unit` to the entity's native unit (`components/climate/services.py:140-144`) and refuses a value outside the shown range (`:164-175`).
- **More integrations forward than the gate's list names.** `generic_thermostat` switches its heater entity through `homeassistant.turn_on` and `turn_off` under a new context (`components/generic_thermostat/climate.py:696-700`, `:725-729`); `generic_hygrostat` does the same for its switch (`components/generic_hygrostat/humidifier.py:639-646`). Neither is in `forwardingIntegrations`. Today that is not a hole, because no tool controls `climate` or `humidifier`. It becomes one the moment such a tool exists. The sweep behind this (which platform files of the candidate domains contain `services.async_call(`) found `group`, `switch_as_x`, `generic_thermostat`, `generic_hygrostat`. It is a grep, not a proof: an integration that forwards through a helper module is not found by it.
- **What the admin token can create without a device.**
  - The template helper's flow offers alarm_control_panel, button, climate, cover, fan, light, lock, media_player, number, select, switch, vacuum, water_heater and others (`components/template/config_flow.py:746-767`); a cover's device class can be chosen there (`:222-229`). It offers no valve, humidifier, siren or lawn_mower. **Every template entity is refused by the gate as `forwards`** (`resolve.go:312`), so a template entity can measure the refusal and nothing else.
  - `demo` and `kitchen_sink` have only an import step (`components/demo/config_flow.py:39-41`, `components/kitchen_sink/config_flow.py:58-60`); the REST flow endpoint sets the source to `user` or `reconfigure` (`components/config/config_entries.py:225-233`). Demo is set up from `configuration.yaml` (`components/demo/__init__.py:70-74`). Neither can be created by the admin token. Kitchen sink also inserts statistics and repair issues (`components/kitchen_sink/__init__.py:86-107`, `:172-237`) and has no cover or climate (`:55-67`).
  - The helpers are created by `<domain>/create` (as ha-airlock's own tools do, `internal/catalog/helpers.go:765`, `:918`); their integration is their own domain, so they do not forward.

## 2. What step 8 is

**A record per kind, and one mechanism under all of them.** ADR 0009 states the mechanism and what every later kind's record must contain; it holds the first kind. Each later kind is a short ADR in that form.

What a kind's record states:

1. the services and, per service, the closed list of fields with type and range, each cited at Core's pin;
2. the fields and services of the domain it refuses, and why;
3. the integrations that provide entities of the domain and forward, read at the pin, and the entries added to `forwardingIntegrations`;
4. whether the lock minimum reaches the domain;
5. the sentence of every tool, in both languages;
6. the entities its measurement ran on.

**The catalogue entry stays what it is:** tier R1, class `control`, one named entity as subject, one `Service(domain, service)` endpoint, a closed input schema, `Act`. One tool per pair of domain and service, named `<domain>_<service>` as today.

**No new rule class and no new selector** (decision 2). The owner's rules already tell kinds apart by the domain and device class selectors; the lock minimum is in the engine; the forwarding stop and the own-App stop are in the gate. A rule cannot tell `close` from `open` on the same cover: rules select on the target, not on the service. That stays so; a guarded cover asks for every service.

**The mechanism (ADR 0009).**

- **Typed fields.** `entityService` gains a closed list of fields. A field is one of three kinds: none, a number (integer or decimal, with fixed bounds where Core has them, such as 0-100), or an option (text of a closed shape, decision 4). The constructor derives from the one list the input schema, the check, the `service_data` and the sentence, so that no tool builds service data by hand and what is shown is what is sent.
- **Numbers are read as digits.** A number is accepted only as a plain JSON decimal within a fixed length (no exponent), sent to Core unchanged and shown with the same digits. `21.5` and `21.50` are different approvals, as the key already has it.
- **Range.** A fixed bound of Core's schema is checked by the tool. The entity's own range is Core's to refuse (`input_number/services.py:37-41`); the error is returned through redaction.
- **The target is confined** (decision 5). `confined.Call` admits a `call_service` only if its `target` holds `entity_id` and nothing else, and every id is one of the decided subjects. A tool that sends an area, a device or another entity is refused at the connection, not by review.
- **Never a credential as an argument.** No control tool has a field `code`. The audit log holds the arguments, so a lock's code would be written to it (`audit.go:59-60`).

## 3. The domains

**First cut — ADR 0009, "helper values" (0.43.0-dev).** Entities that the owner made to hold a value and that control no device by themselves.

| Tool | Fields | Sentence (en / de) |
| --- | --- | --- |
| `input_number_set_value` | `value`: decimal | Set input_number.x to 21.5 / input_number.x auf 21,5 setzen |
| `input_select_select_option` | `option`: text of the closed shape | Set input_select.x to “Eco” / input_select.x auf „Eco“ setzen |
| `input_button_press` | none | Press input_button.x / input_button.x drücken |
| `counter_increment`, `counter_decrement`, `counter_reset` | none | Increase / Decrease / Reset counter.x |

Six tools, three field kinds, three to five new sentence forms. This cut exercises the whole mechanism and is measurable on entities the measurement creates itself (section 5).

**Refused in the first cut:** `input_select.set_options` (it changes the helper's configuration; that is `input_select_update`, R2). `input_text.set_value` (free text; decision 4). `input_number.increment` and `decrement`, `select_next` and its siblings, `counter.set_value`, `timer.*`: not refused for security; left out to keep the cut small, added on the same record without a new decision.

**Second — ADR 0010, covers and valves.** `open_cover`, `close_cover`, `stop_cover`, `set_cover_position` (`position` 0-100, shown as "40 %"), the valve's four. Refused: `speed` (a free string, new in Core, not read further), `toggle` (the sentence could not say what will happen), tilt (later, same record). The lock minimum applies to garage, door and gate covers; this is the first tool it meets, and its served guard is built here. A cover without a registry entry has no device class the resolver can trust: the record must say what the gate does then (**open**: not read how the resolver sets `DeviceClass` for an unregistered entity beyond `resolve.go:302`).

**Third — ADR 0011, climate, fan and humidifier.** `turn_on`, `turn_off`, `set_temperature` (single `temperature` only), `set_hvac_mode` (Core's enum), `set_percentage`, `set_humidity`. `generic_thermostat` and `generic_hygrostat` enter `forwardingIntegrations` in the same commit as the first climate tool. The sentence needs the instance's temperature unit, which the server must read and not assume (section 1); how `Act` gets a read fact is that record's design question. Refused: preset, fan and swing modes as free strings until they are checked against the entity's own lists.

**Later, each its own record:** light with brightness; `number`, `select` and `button` of devices (many are configuration or diagnostic entities, such as a restart button: the record decides by entity category); media_player (transport and volume only; never `play_media`, `browse_media`, `join`); vacuum and lawn_mower (never `send_command`, which is a pass-through).

**Not in step 8 at all:**

- **`lock` and `alarm_control_panel`.** Their services take a code. Unlocking and disarming are the calls the lock minimum exists for; a record for them needs the owner's own decision on whether they are ever a tool (decision 7).
- **`script`, `scene`, `automation`, `group`.** Which entities such a call reaches depends on configuration that can change after the approval; ADR 0008 refuses them as targets for that reason (`docs/adr/0008-…:171-175`). `script.turn_on` also takes arbitrary variables. Running a scene could be decided by its content at call time with ADR 0008's reader; that is a record of its own, after step 8.

## 4. Guards (which, and the bite line)

Through the composition root unless said.

| # | Guard | Bite line |
| --- | --- | --- |
| G1 | The R1 tools are exactly the declared pairs (`TestControlToolsAreExactlyTheDeclaredServices`, table extended; every new tool has a case with its fields) | an entry added to `controlTools` without a case |
| G2 | Closed fields (`internal/catalog`). Per tool: an undeclared field, a wrong type, a number with exponent or beyond the length, a percentage of 101, an option outside the shape, a field named `code` are refused before anything is sent | the strict decode in the field check; each bound |
| G3 | What is shown is what is sent. Per field kind: a call parks under `ask`; the approval read from the page's API carries the value; after approval the stand-in received `service_data` equal to the arguments and a `target` of the one entity. The same call with another value waits again | the value's place in the `Sentence` built by `Act`; the field's place in `service_data` |
| G4 | The target is confined. A tool sneaked in as in `TestSneakedRequestsReachAnUnconfinedCore`, declaring `Service(d, s)` and sending `area_id`, `device_id`, a second entity, or no target, is refused by the confined connection; the stand-in received nothing | the target comparison in `confined.Call` |
| G5 | Every decision per new field kind: allow runs, ask parks, deny and no match refuse, each with its audit decision; the kill switch stops it | none new (the gate's lines are guarded); a table extension |
| G6 | Forwarding holds for the new tools: `input_number_set_value` on an entity whose integration is `template` is refused as `forwards` with nothing sent. With ADR 0011: the same for `generic_thermostat` and `generic_hygrostat` | the entry in `forwardingIntegrations` (0011); for 0009 the call of `reg.Forwards` in the gate, already guarded — table extension |
| G7 | With ADR 0010: under a rule that allows control, `cover_open_cover` on a cover of class garage parks (`Raised`), on a cover of class blind runs | `rules.go:457` |
| G8 | Every sentence form with every value kind is said in English and German and contains the object and the value (`internal/phrase`, `internal/catalog/phrase_test.go`) | a case of `german()` |
| G9 | `docs/tools.md` equals the generator's output (existing check) | — |

G6's first row is honest only as a table extension: no entity of the first cut's domains is provided by a forwarding integration, so on the stand-in the case is built by giving an `input_number` entity the integration `template`.

## 5. Measurement on the owner's instance

Run by the coordinator without the owner at the page: the admin token (Core REST and WebSocket, the Supervisor API, the page's JSON API) and the headless browser of earlier measurements (`notes/handover.md`, "Recipe", `playwright-core` in the scratchpad). The rule of CLAUDE.md stands: a write needs the owner's approval and the owner names the target. Decision 6 is that approval, given once for targets the measurement creates and removes itself.

**Targets (first cut).** Created by `<domain>/create` with the admin token, removed at the end:

- `input_number.ha_airlock_m8_a` (0-100), `input_number.ha_airlock_m8_b`;
- `input_select.ha_airlock_m8` (options `one`, `two`);
- `input_button.ha_airlock_m8`; `counter.ha_airlock_m8`;

No template entity is created: the first cut has no tool for a domain the template helper offers, so the forwarding refusal stays on the stand-in (G6).

None controls a device. The names are new; a deleted entity's registry entry is kept by Core for a time and restored under the same unique id (ADR 0008 cites `helpers/entity_registry.py`; not re-read at this pin), which is why the ids carry `m8` and are not reused by a later measurement.

**Rules, set through the page's API** in one application at the start: (r1) allow `control` for the entities `…_m8_a`, the select, the button and the counter; (r2) ask `control` for `…_m8_b`. Nothing else is loosened. Removed in one application at the end.

**Steps.**

0. Before the rules: `input_number_set_value` on `…_m8_a` is refused, no match. *Negative control of everything after.*
1. After r1: set `…_m8_a` to 21.5. State read with the admin token is 21.5; audit decision `allow`, arguments recorded; Core's logbook names ha-airlock's user.
2. Set it to 101: Core refuses, the tool returns the error, the state is still 21.5.
3. An argument `unit` beside `value`, sent as raw MCP: refused, nothing in the logbook.
4. `input_select_select_option` `two`; `input_button_press` (the state's timestamp moves); `counter_increment` (0 to 1).
5. `…_m8_b` under r2: the call parks. The page (headless, German and English) shows "input_number.ha_airlock_m8_b auf 7,5 setzen" and "Set … to 7.5". **Approve.** Repeat: runs, state 7.5. A repeat with 8.5 parks again.
6. The same tool on `input_number.ha_airlock_m8_a` with the kill switch engaged: refused. Release.
7. Remove the rules, delete the targets, confirm with `entities_list` and the registry that none is left.

**What needs the owner if auto mode refuses it as self-approval again** (as on 2026-12-01, `notes/handover.md:1144-1150`):

- applying r1 and r2 (one application; without it only step 0 and 3 can run);
- the approval in step 5 (one press);
- engaging and releasing the kill switch in step 6, if that is refused as well (not observed so far).

Creating and deleting the helpers, reading states, and removing the rules (a tightening) were not refused in earlier measurements. The App update to 0.43.0-dev by the admin token needs the owner's yes as before.

**Not measurable this way.** A positive control call on a cover, a climate or a fan: there is no device-free entity of those domains that the admin token can create and that does not forward (section 1). For ADR 0010 and 0011 the choice is decision 6b.

## 6. Cut and version

| PR | Version | Content |
| --- | --- | --- |
| 1 | 0.43.0-dev | ADR 0009 (mechanism, record form, helper values); typed fields in `entityService`; the sentence forms; target confinement; G1-G6, G8; the six tools |
| 2 | 0.44.0-dev | ADR 0010, covers and valves; G7 |
| 3 | 0.45.0-dev | ADR 0011, climate, fan, humidifier; the two forwarding entries; the unit read |

Each is measured before the next, as ADR 0007 orders (`:408`).

**Who writes what.** The coordinator: `internal/gate/confine.go`, the tier and class declarations in `control.go`, the composition-root tests. `impl`: `internal/phrase` forms on the existing pattern; the catalogue table tests. Fable reads `confine.go`, `control.go` and the ADR's Core citations before the merge.

**Touch points of PR 1.** `docs/adr/0009-….md` and `docs/adr/README.md`; `docs/tools.md` (regenerated); `CHANGELOG.md` *Added*; `config.yaml` version; `CONCEPT.md` §4 ("the tools cover `light`, `switch` and `input_boolean` only", `:79-80`); `CLAUDE.md` *State of the code* ("six control tools"); ADR 0007 row 8 and *Measured*; the comment at `control.go:102-103`; ADR 0005 is not edited (0009 says what it supersedes of `0005:65-68`). The page needs no change if the sentence stays one string; with decision 3's second option it does.

## 7. Not in this step

- A rule that tells services apart (allow close, ask open).
- The present value beside the approval ("now 19"): it is Home Assistant's data and would need its own redaction read.
- Several entities in one call.
- Deciding a template entity by the actions it holds, so that it need not be refused.

## 8. Decisions of the owner

1. **What a record is.** *Recommended:* ADR 0009 for the mechanism and the first kind, then one short ADR per kind in 0009's form. It is what ADR 0007 says, and it puts the reading of each domain's forwarding integrations and refused fields where a reviewer finds it. *Alternative:* one ADR for all of step 8, amended per kind.
2. **Rule class.** *Recommended:* `control` for every kind; no new class or selector. The engine's minimum and the domain and device-class selectors already separate the kinds, and a second control class would make "strictest effect wins" harder to read for no decision it enables. *Alternative:* a class `control:guarded` for lock-minimum targets.
3. **A value in the sentence.** *Recommended:* typed values in `phrase` (number, percentage, option), rendered by the server in the reader's language inside the one sentence. One string stays the thing that is approved, audited in English and shown. *Alternative:* the page shows the value as a separate labelled field.
4. **Text chosen by the client.** *Recommended:* an option is text of a closed shape (short, printable, no quotation marks or line breaks), shown in quotation marks; `input_text` gets no tool. ADR 0009 amends the sentence's rule to "identifiers and values of a checked shape". *Alternative:* only services without text in step 8 (`select_next`, `select_first`). *Stronger, later:* the option is checked against the entity's own list when the call parks, which needs a read in `Act`; it is the better architecture once ADR 0011 builds that read for the unit.
5. **Confining the target.** *Recommended:* in PR 1, at `confined.Call`. With service data arriving, the connection is the place that cannot be forgotten by the next tool. *Alternative:* review and G3 only.
6. **Test targets created by the measurement itself.** *Recommended:* yes for the first cut: the helpers of section 5, created and deleted with the admin token, rules r1 and r2 set and removed through the page's API, one approval. It measures the whole mechanism on entities that control nothing. *Alternative:* the owner names existing helpers.
   **6b, for covers and climate (PR 2, 3):** *Recommended:* the owner names one real cover (not garage, door or gate) and one real thermostat, as CLAUDE.md asks. *Alternative:* `demo:` in `configuration.yaml` and a restart of Core, which gives device-free covers, climates, fans and locks but costs a restart and puts some seventy demo entities on the instance. *Not possible:* template entities (refused as forwarding) or a flow by token.
7. **Locks and alarm panels.** *Recommended:* no tool in step 8; a later record at most for `lock.lock` and arming, never with a code. The calls that open the house are the ones an approval given in haste costs most. *Alternative:* a record for all lock services without code, always `ask`.
8. **The first cut.** *Recommended:* helper values first (PR 1), covers second. It is not the most useful cut, but the only one that proves the mechanism without a device. *Alternative:* covers first, on an owner-named cover.

### Decided by the owner, 2026-12-04

All recommended: 1 ADR 0009 plus one short ADR per kind; 2 `control` only;
3 typed values in `phrase`, one sentence; 4 options of a closed shape,
quoted, no `input_text`; 5 target confined at `confined.Call` in PR 1;
6 test targets created and removed by the measurement itself, rules r1/r2
set and removed through the page's API, run without the owner (owner:
"Umsetzung über Tests per api Token und headless Browser. Ohne
Benutzerinteraktion."); 7 no lock or alarm tool in step 8; 8 helper values
first. 6b (real cover and thermostat vs `demo:`) is decided before PR 2.

**6b, decided by the owner 2026-12-04:** `demo:` in `configuration.yaml`
and a restart of Core, against the recommendation (a real, owner-named
cover and thermostat). Device-free covers, climates, fans and locks; it
costs a restart and about seventy demo entities on the instance. Whether
the demo's entities forward, and their device classes, is read at the
pin by ADR 0010's record before they are used as targets; the demo is
removed after the measurement of PR 3 unless the owner keeps it.
Revised the same day: the owner gave a test instance
(`http://172.18.4.36:8123/`, CLAUDE.md); `demo:` goes there, not into the
owner's configuration.

## 9. Better than others, better than before, the right cut

**Better than the comparison targets.** ha-mcp was not read for this plan. ADR 0006 and `CONCEPT.md` §9 describe it as offering a generic service call; if so, the comparison is one tool that takes any domain, service and data against a list in which every service and field is declared, shown and confined. **Unverified here.** Core's own assistant exposure decides per entity, not per value (ADR 0007 cites `exposed_entities.py:54-66`; not re-read).

**Better than before.** A client could switch three domains on and off. It can now set values, and the owner sees the value in the sentence he approves, in his language, with the digits that are sent. The connection now also refuses a target the rules did not decide, which before was held by the constructor and a test.

**The right cut.**

- One constructor derives schema, check, sentence and service data from one field list: there is no second place where a field could be accepted but not shown.
- The kinds differ in records, not in machinery: a new kind adds table rows and an ADR, and cannot add a path around the gate.
- What separates dangerous from harmless stays where it is: the engine (lock minimum), the gate (forwarding, own App) and the owner's rules. The tool declares; it does not decide.

**Is it the best architecture?** In three respects not yet:

- Forwarding is a list of integrations that someone read. An integration that forwards and is not on the list passes. Each record re-reads its domain, but the complete answer is to decide by what Core reports about an entity, and Core reports nothing of the kind.
- An option is shown as the client wrote it, not as Home Assistant holds it (decision 4).
- Rules cannot tell services apart; a guarded cover asks even to close.

## Unverified

- ha-mcp: not on this machine, not read.
- The sweep for forwarding integrations is a grep over ten platform file names; it is not complete.
- `light` beyond `const.py:193-206`, `media_player` beyond `services.py:168-197`, `water_heater` and `siren` schemas, `timer`'s `cv.time_period`, `input_datetime`: registered services seen, fields not read.
- What `input_select.select_option` does with an option the entity does not have; what `counter` does at its limits.
- That a helper created by `<domain>/create` has its own domain as integration in the entity registry (read from this repo's use, not from Core at this pin).
- How long Core keeps a deleted entity's registry entry at this pin.
- How the resolver sets a device class for a cover without a registry entry.
- Whether auto mode refuses the rule application or the approval again; that the kill switch is not refused.
- Cover's `speed` argument: seen in the schema, meaning not read.
- No guard was run and no bite proof observed.

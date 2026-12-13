# Content services slice: plan (the content check learns the services the control tools call)

Planned by Fable on 2026-12-13. HA source read at core `7cabde12812`
(frontend `b92b7af8ab0`, not read for this plan). Nothing was measured on
172.18.4.36 and no code was run: every "measured" below is a read of the
named lines, and every line range still gets the coordinator's range
check. ha-mcp is **not on this machine** (`../../GitHub-Ext/ha-mcp` does
not exist), so the comparison with it is not performable (§6).

## 1. What exists

### Measured from the code (ha-airlock, branch `docs/r1-breadth-close-out`, `22a4649`)

- **One check, four consumers.** `content.Script` /
  `content.Automation` / `content.RunningAutomation` read a
  configuration and name its entities or refuse it. They are called by:
  the R2 write (`internal/gate/content.go:29-33`, then `judgeNamed`,
  `:354-390`), the R0 read of a script or an automation
  (`withholdUnreadable`, `content.go:188-239`, which also passes
  `judgeNamed` through `decideNamed`), the page's flag of what was
  written (`internal/gate/written.go:486`), and the R1 run (`readRun`,
  `internal/gate/run.go:153-156`). **A service added to the table is
  added to all four.**
- **The table is six services.** `knownServices`
  (`internal/content/script.go:60-64`): `turn_on` and `turn_off` of
  `light`, `switch`, `input_boolean`. A call of any other service is
  refused at `script.go:360-362` *after* its targets and data were read.
- **Data is open today.** `serviceData` (`script.go:425-441`) refuses
  only the keys of `dataTargets` (`script.go:321`: `entity_id`,
  `device_id`, `area_id`, `floor_id`, `label_id`); every other key of
  `data` passes for the six services, held only by the pass that refuses
  a string of the form of an entity id (`strayEntity`, `script.go:667`)
  and by the template refusal (`script.go:139`).
- **`exclude` is not in `dataTargets`.** `reservedFields`
  (`internal/catalog/control.go:112-115`) has it for the tools; the
  content check does not.
- **A run raises, a write and a read refuse.** In `decideRun` an entity
  of the content whose verdict is `ask` (the lock minimum raises `allow`
  to `ask`, `rules.Guarded`) makes the run wait (`run.go:276-277`); a
  remote client is refused it by the floor inside `Decide`
  (`subjectFloor`, `internal/gate/gate.go:826`). In `judgeNamed` a
  guarded entity is refused in every position (`content.go:374-375`,
  `lock_minimum`), which holds for the write, the read
  (`content.go:216-219`) and the page's flag.
- **Unread content shows no entity.** When the check refuses,
  `readRun` leaves `Members` and `Reads` empty and sets `Unread`
  (`run.go:157-162`): the approval for a script that locks says only
  that the server cannot read all it does. It does not name the lock.
- **Forwarding and unregistered members wait.** `run.go:255-274`: a
  member the rules would let in but that forwards or has no registry
  entry makes the run unread (ask for local, refused remote).
- **A tool reads one fact.** `Tool.Reads` is one `catalog.Fact`
  (`internal/catalog/catalog.go:208-211`, `:600-628`); `readFacts`
  (`internal/gate/facts.go:24-88`) reads it about the one decided
  entity. `supported_features` is already read from a state for an
  update entity (`facts.go:150`). The lock and alarm tools read no fact
  (`control.go:522-529`).
- **The catalogue's control services** (`control.go:459-543`): 48
  pairs of domain and service with at most one field each, plus the five
  runs (`internal/catalog/runs.go`). `catalog` imports `content`
  (`internal/catalog/dashboards.go:281`), so `content` cannot import
  `catalog`.
- `script.go:15` states that every Core line cited in the file is at
  `cb180946f06`. This plan read at `7cabde12812`.

### Read at core `7cabde12812`

- **An entity service's schema is closed.** A schema given as a dict or
  `None` becomes `cv.make_entity_service_schema(schema)`
  (`helpers/service.py:1177-1188`), whose default is `PREVENT_EXTRA`
  (`helpers/config_validation.py:1514-1523`, `:1490-1508`). It takes the
  service's keys, `ENTITY_SERVICE_FIELDS` and a removed `metadata`.
- **`ENTITY_SERVICE_FIELDS` holds `exclude`**
  (`helpers/config_validation.py:1384-1403`). An exclude block in the
  call's data removes the entities it resolves to from the entities
  named (`helpers/service.py:720-729`; `helpers/target.py:219-238`). It
  only removes.
- **A script's data is merged into the service data**
  (`helpers/service.py:329-347`); a top-level `entity_id` replaces
  `target.entity_id` (`:349-353`).
- **Services and their fields** (each registered by
  `async_register_entity_service`):

  | Service | Fields of Core's schema | Lines |
  | --- | --- | --- |
  | `input_number.set_value` | `value` (required, `Coerce(float)`) | `components/input_number/services.py:61-65` |
  | `input_select.select_option` | `option` (required, `cv.string`) | `components/input_select/services.py:53-57` |
  | `input_button.press` | none | `components/input_button/services.py:35-37` |
  | `counter.increment`, `decrement`, `reset` | none | `components/counter/services.py:14-20` |
  | `cover.open_cover`, `close_cover` | `speed` (optional, `cv.string`) | `components/cover/services.py:21-33` |
  | `cover.set_cover_position` | `position` (required), `speed` (optional) | `:35-45` |
  | `cover.stop_cover` | none | `:47-49` |
  | `valve.open_valve`, `close_valve`, `stop_valve` | none | `components/valve/services.py:20-32`, `:45-47` |
  | `valve.set_valve_position` | `position` (required) | `:34-43` |
  | `climate.turn_on`, `turn_off` | none | `components/climate/services.py:188-199` |
  | `climate.set_temperature` | `temperature`, `target_temp_high`, `target_temp_low`, `hvac_mode` | `:35-57`, `:221-229` |
  | `climate.set_hvac_mode` | `hvac_mode` (required, `Coerce(HVACMode)`) | `:206-214` |
  | `climate.set_humidity` | `humidity` (required, `Coerce(int)`) | `:230-235` |
  | `fan.turn_on` | `percentage`, `preset_mode` (both optional) | `components/fan/services.py:18-28` |
  | `fan.turn_off` | none | `:29-31` |
  | `fan.set_percentage` | `percentage` (required) | `:70-79` |
  | `humidifier.turn_on`, `turn_off` | none | `components/humidifier/services.py:58-63` |
  | `humidifier.set_humidity` | `humidity` (required) | `:73-81` |
  | `lock.lock`, `unlock`, `open` | `code` (optional, `cv.string`); `open` requires the feature `OPEN` | `components/lock/services.py:10-12`, `:20-31` |
  | `alarm_control_panel.alarm_disarm`, `alarm_arm_home`, `_away`, `_night`, `_vacation` | `code` (optional, `cv.string`); each arm mode requires its feature | `components/alarm_control_panel/services.py:19-21`, `:28-56` |
  | `media_player.turn_on`, `turn_off`, `media_play`, `media_pause`, `media_stop`, `media_next_track`, `media_previous_track` | none | `components/media_player/services.py:96-107`, `:132-161` |
  | `media_player.volume_set` | `volume_level` (required, `cv.small_float`) | `:168-182` |
  | `media_player.select_source` | `source` (required, `cv.string`) | `:223-228` |
  | `light.turn_on` | sixteen keys: `profile`, `transition`, `brightness`, `brightness_pct`, `brightness_step`, `brightness_step_pct`, `color_name`, `color_temp_kelvin`, `hs_color`, `rgb_color`, `rgbw_color`, `rgbww_color`, `xy_color`, `white`, `flash`, `effect` | `components/light/const.py:193-238`, `components/light/services.py:79-86` |
  | `light.turn_off` | `transition`, `flash` | `components/light/const.py:240-243`, `services.py:88-95` |
  | `switch.turn_on`, `turn_off`; `input_boolean.turn_on`, `turn_off` | none | `components/switch/services.py:13-18`; `components/input_boolean/services.py:36-41` |

- **A code given in a call replaces the stored one for that call.** A
  lock: `add_default_code` takes `code` from the data and uses the
  stored default only where none is given
  (`components/lock/entity.py:65-83`). A panel: `code_or_default_code`
  (`components/alarm_control_panel/entity.py:65-75`).
- **A required feature the named entity lacks raises
  `ServiceNotSupported`** (`helpers/service.py:779-789`;
  `exceptions.py:442`). `LockEntityFeature.OPEN` is 1
  (`components/lock/const.py:39-42`); the panel's features are
  `ARM_HOME` 1, `ARM_AWAY` 2, `ARM_NIGHT` 4, `ARM_VACATION` 32
  (`components/alarm_control_panel/const.py:52-60`). An entity states
  its features in `supported_features`
  (`components/lock/entity.py:42`, `:210-212`).
- **A source reaches the integration unchecked**
  (`components/media_player/entity.py:498-504`), as ADR 0025 has it.

### Inferred, not measured

- That `exclude` in the `data` of a script's `light.turn_on` passes the
  check of today and makes the script act on fewer entities than the
  page lists: read from `script.go:321`, `:425-441` and the Core lines
  above. Not run.
- That no key of `LIGHT_TURN_ON_SCHEMA` names an entity, an area or a
  file: the sixteen names were read, the validators of each only in
  part. `profile` names a profile of the light integration's own table;
  what the table is loaded from was not read.
- That `raw_config` of a script written in YAML holds a `code: 1234` as
  a JSON number: `cv.string` takes a number (not read at the pin), and
  ADR 0026 *Measured* found `raw_config` to be Core's migrated shape,
  not the file's text. Not measured for this key.
- How many of an owner's scripts become readable. No count was made;
  the owner's instance was not read.

### Range check (Opus, 2026-12-13, core `7cabde12812`, ha-airlock `fcf2888`)

Every range of this section read for the file, the lines and the
construct named. `internal/` is unchanged between `22a4649` and
`fcf2888`.

- **Core: every range holds.** Each service table row, the schema
  helpers, `exclude`, the merge, the default codes, the feature
  constants and `ServiceNotSupported`.
- **One precision on the merge.** `helpers/service.py:329-353` builds
  `service_data` and the target apart; Core joins them in
  `async_call`, the target winning: `service_data.update(target)`
  (`core.py:2995-2996`), called from `helpers/script.py:1296-1328`.
  `exclude` in `data` therefore reaches the call wherever the target
  holds none.
- **`cv.string` takes a number**, read now
  (`helpers/config_validation.py:691-706`: anything but `None`, a list
  or a dict becomes `str(value)`). The inferred item above stands as
  to `raw_config`'s shape; the check treats a `code` of any JSON type
  alike.
- **ha-airlock, three shifts.** The refusal of a denied member is
  `internal/gate/run.go:272-274`, not `:271-275`; `catalog.Fact` and
  its constants are `internal/catalog/catalog.go:596-629`, not
  `:600-628`; `gate.go:826` is `subjectFloor`'s head, its guarded case
  is `:843`. The rest holds, the count of 48 control pairs included.
- **Further required features, not cited above:** `cover.open_cover`,
  `close_cover`, `set_cover_position`, `stop_cover`, the four valve
  services, `climate.turn_on`/`turn_off`/`set_temperature`/
  `set_humidity`, `fan.turn_on`/`turn_off`/`set_percentage` and
  `media_player.volume_set` each require a feature too
  (`components/cover/services.py:21-49`, `valve/services.py:20-47`,
  `climate/services.py:188-235`, `fan/services.py:18-31`, `:70-79`,
  `media_player/services.py:168-182`). D8 keeps them out of ADR 0028.

## 2. Recommended slice

Both candidates, in two records and three pull requests. They do not
depend on each other; they share the lock and the test locks of the
measurement.

- **ADR 0027, "The content check knows the services the control tools
  call".** The table of ADR 0008 grows from six services to
  forty-seven: every pair a control tool of ADR 0009–0011, 0024 and
  0025 calls, except `media_player.select_source`. For each, `data`
  holds the tool's one field and nothing else. A script or an
  automation that calls them is read whole and decided per entity, in
  the run, the write, the read and the page's flag alike. It supersedes
  ADR 0008's sentence on the first cut and ADR 0026's sentence that a
  script that locks waits as unread; neither landed record is edited.
- **ADR 0028, "A lock or a panel that cannot do it is refused before
  the owner is asked".** `lock_open` and the four arm tools read the
  entity's `supported_features` and refuse where Core would. It
  supersedes the sentence of ADR 0024, decision 1, that leaves this to
  Core.

How a script that calls each service is decided, against calling the
tool directly:

| In a script | The tool | The script path |
| --- | --- | --- |
| Any of the 47 on an entity the rules allow | runs | **by the rules**: the entity is decided for `control`; the run needs no approval for it |
| On an entity the rules deny or do not match | refused | **refused** (existing, `run.go:271-275`) |
| `lock.*`, `alarm_control_panel.*`, a `garage`, `door` or `gate` cover, a gas valve | waits; remote refused | **asks** for the run, and the approval now names the entity; **remote refused**; a **write** naming it is **refused**; a **read** of it is **withheld** (all existing lines, new reach) |
| `code` in the data of a lock or panel service | no tool takes one | **run: read, never shown**, and the run asks anyway. **write and read: refused** at the key, whatever the entity (D4) |
| A key of `data` the tool does not send (`speed`, `target_temp_high`, `hvac_mode` beside a temperature, a fan's `percentage` in `turn_on`, `exclude`) | refused as an unknown argument | **unread**: asks for local, refused for remote; a write is refused (D2) |
| `media_player.select_source` | only a listed source | **unread**: asks, remote refused, write refused (D5) |
| `play_media`, `join`, a toggle, `alarm_trigger`, `scene.turn_on`, `script.turn_on` | no tool | **unread**, as today |
| A temperature | said with the unit, bound to it | **by the rules**; no unit is read (D6) |
| A service of the Never list | no tool | **refused**, no approval opens it (existing, ADR 0026 decision 12) |
| A member that forwards or has no registry entry | refused | **unread** (existing, ADR 0026 decision 2; kept, see D9) |

Out of scope, each with where it goes:

- `media_player.select_source` in a script: needs the gate to read one
  list per member (D5). Addable on ADR 0027.
- A script that calls a scene, a script or an automation: the indirect
  domains (`targetDomain`, `script.go:412-421`) stay. Reading the called
  content needs recursion with a bound and a cycle check; its own
  record.
- Core's further fields (`target_temp_high`, `speed`, a fan's
  `percentage` in `turn_on`) and the services no tool calls (toggles,
  tilt, `set_preset_mode`): a service or a field joins the content
  table when a tool has it (D1).
- Dashboards: their actions are written by the server in one shape
  (ADR 0017) and do not use this table.
- A feature check for the tools that do not always wait (D8).
- Locking or arming from remote (r1-breadth D11): unchanged, the
  owner's if wanted.

## 3. Decisions

| # | Question | Options | Choice | Made |
| --- | --- | --- | --- | --- |
| D1 | Which services the check knows | (a) the services a control tool calls; (b) every service of those domains; (c) run path only | (a), for all four consumers. ADR 0008 set the rule: "a rule's `control` then means inside a script what it means for a control tool", and "each further service is an entry with a read of its schema". (b) would let a script do unattended what no tool may (`alarm_trigger`, a toggle). (c) would make the check two tables, and a script the client may run it could then not read | by default (recommendation). It extends the first cut the owner set on 2026-12-01 through the clause that record provides; named in the status |
| D2 | What `data` may hold | (a) open, as today; (b) the tool's field only; (c) every key of Core's schema | (b) for the 41 new services and for `switch` and `input_boolean`, whose schema takes no key at all (a key there is refused by Core at the run). `light.turn_on` and `turn_off` keep Core's keys, now as a closed list of sixteen and two: ADR 0008 accepted them and a brightness is the common case. Closed lists also refuse `exclude`. (c) for all is addable per field with a read of its validator; it is not needed for the lock minimum or the floors, only for fewer approvals | by default (recommendation) |
| D3 | The shape of a value | the tool's shape, or Core's | A JSON number where the tool's field is a number, a percentage or a volume; a string for an option; one of Core's seven modes for `hvac_mode`. No range and no digit rule: the tool's stricter shape exists so that the sentence and the call are one value (ADR 0009, 0010), and a run shows no value. A number written as a string is unread. Core refuses what is out of range | by default (recommendation) |
| D4 | `code` in the data of a lock or panel service | (a) unread wherever it stands; (b) read in a run, refused in a write and a read; (c) the run refused | (b). The run asks in any case (lock minimum), sends nothing of the client's, and with (b) the approval names the lock instead of saying only that the server cannot read. The code is the owner's own text in the owner's script; refusing the run (c) protects nothing. In a write and a read the key is refused at its place: a second floor under the lock minimum, so that "never return a credential" does not rest on one line of `judgeNamed`. The value is never in a refusal, a fact, the audit record or the page | by default (recommendation) |
| D5 | `select_source` in a script | (a) known, any text; (b) known, the gate checks each member's list; (c) not known | (c). (a) is weaker than the tool: a client could have a script with an unlisted source approved as a difference and run it past the list. (b) is the right end state and needs a fact per member and a binding; it is one service and does not hold the slice. With (c) the script still runs, with an approval | by default (recommendation) |
| D6 | The unit of a temperature in a script | read and bind, or not | Not read. The unit is a fact of the tool's sentence (ADR 0011, decision 2); a script's number was written beside the instance's unit, means in a changed unit system what Home Assistant makes of it for every caller, and is shown by no approval of a run. The content hash binds the number | by default (recommendation) |
| D7 | Where the table lives and what keeps it equal to the catalogue | (a) derived from the catalogue; (b) in `content`, held equal by a guard | (b). `catalog` imports `content`, and the check stays pure. `content` exports the table read-only; a guard in `internal/catalog` holds that it is exactly the control tools' pairs and fields, with the three stated differences (no `select_source`; the light's keys; `code`) | by default (recommendation) |
| D8 | Which tools read `supported_features` before asking | (a) `lock_open`; (b) the lock and alarm tools with a required feature; (c) every control tool | (b): `lock_open` and the four arm tools. They always wait, so the owner is asked for a call Core will refuse, and `lock_open`'s sentence states a consequence. They read no other fact, so `Tool.Reads` stays one fact. (c) needs a set of facts per tool (`climate_set_temperature` reads the unit) and gains little where Core's refusal comes at once | by default (recommendation) |
| D9 | A member without a registry entry or that forwards | keep the raise to an approval, or refuse as the tool does | Kept (ADR 0026, decision 2, owner chose 2026-12-12). Stated because the new domains reach it more often: a `universal` player, a `generic_thermostat`, a demo lock. The run asks where the tool refuses; the approval says the server cannot read all | kept |
| D10 | What the feature refusal tells | Core's message, or a fixed one | A fixed sentence and the decision `unsupported`, after the rules let the call in and before anything waits. **The limit:** a client under `ask` learns one bit of the entity before the owner approved, which Core's refusal would tell it after. Same limit as ADR 0025, decision 3. A client the rules deny or do not match is told nothing new: the check runs after the verdict | by default (recommendation) |
| D11 | Records | amend 0008 and 0026, or new | Two new ADRs (0027, 0028). `docs/adr/README.md:4-5`: a landed ADR is not edited. The index notes what each supersedes | by default (recommendation) |
| D12 | The file's pin | re-cite `script.go` at `7cabde12812`, or cite the new lines with their commit | The new entries carry `@7cabde12812`; the header of `script.go:15` is narrowed to say which lines are at `cb180946f06`. A re-read of the whole file at the new pin is its own task | by default (recommendation) |

No decision touches the Never list, a dependency, CGo or the
Supervisor. Nothing is written to the owner's Home Assistant. None is
the owner's by the rules of `CLAUDE.md`; D1 is the one to name in the
status, since it widens what an R2 write may hold.

## 4. PRs

Guards are in `cmd/ha-airlock` unless named otherwise, each through the
composition root. The security paths (`internal/content`,
`internal/gate`, the tier declarations) are the coordinating session's,
not an agent's. Each PR updates the CHANGELOG and bumps `config.yaml`.

**PR 1: the content check knows the control tools' services (ADR 0027, 0.81.0-dev)**

- Files: `docs/adr/0027-*.md`, `docs/adr/README.md` (index, what it
  supersedes), `internal/content/script.go` (the table: service, data
  keys, kind of each; closed data; `exclude` refused; `RunningScript`
  beside `Script`), `internal/content/automation.go` (the running
  variant passes the same flag), `internal/gate/run.go` (`readRun` calls
  `content.RunningScript`), `internal/catalog/runs.go` and
  `scripts.go`/`automations.go` (descriptions: what is read whole),
  `docs/rules.md`, `docs/tools.md` (generated), `CONCEPT.md` §4 where
  it names the first cut, the `CLAUDE.md` state paragraph.
- Test first: `exclude` in a light's data, red before the closed list.
- Guards, `internal/content`:
  - `TestScriptCheckKnowsEveryServiceOfTheTableWithItsField`. Each of
    the 47 accepted with its field and named as `control`. Bite: one
    entry out of the table.
  - `TestScriptCheckTakesNoDataAServiceIsNotKnownWith`. Table: `speed`,
    `target_temp_high`, `hvac_mode` beside `temperature`, a fan's
    `percentage` in `turn_on`, `exclude`, a key on `switch.turn_on`, a
    number as a string, a mode outside the seven,
    `media_player.select_source`. Each refused at its place. Bite: the
    closed-key check.
  - `TestACodeIsReadOnlyInWhatRunsAndNeverRepeated`. `content.Script`
    and `content.Automation` refuse `data["code"]`;
    `content.RunningScript` and `RunningAutomation` accept it for a
    lock or panel service and refuse it for any other; no refusal and
    no `Named` holds the value (the control: the place is named). Bite:
    the running condition at the key.
- Guard, `internal/catalog`:
  - `TestTheContentCheckKnowsExactlyTheControlToolsServices`. The
    table's pairs and keys equal the control tools', but for the three
    stated differences, each listed in the test. Bite: a service added
    to the table that no tool calls; a tool added without an entry.
- Guards, served:
  - `TestServedScriptCallingAToolsServiceRunsByTheRulesAlone`. A script
    and an automation with `cover.set_cover_position` and
    `climate.set_temperature` on plain entities: allowed runs with no
    approval and sends `script.turn_on` only; one target denied refuses
    and sends nothing. Control: the same script with `speed` waits.
    Bite: the table entry.
  - `TestServedScriptThatUnlocksWaitsNamesTheLockAndIsRefusedRemote`.
    Table: `lock.unlock`, `alarm_disarm`, `cover.open_cover` on a
    garage door, `valve.open_valve` on a gas valve, and `lock.unlock`
    with a `code`. Under a rule that allows: the run waits, the
    approval lists the entity for `control` and is not the unread form;
    approved, it runs. Remote under a rule that names it: refused,
    nothing parked. The code's value is in no audit record, no
    approval and no answer. Bite: `ask = true` at `run.go:276-277`
    (the run then starts without an approval); the guarded case of
    `subjectFloor` for remote.
  - `TestServedScriptThatUnlocksIsNeitherWrittenNorShown`.
    `script_create` and `automation_create` with `lock.unlock`: refused
    `lock_minimum`, nothing parked or journalled. `script_get` and
    `automation_get` of a stored one: withheld, and a `code` in it is
    not in the result. Bite, one floor at a time: the guarded case at
    `content.go:374-375` with a script without a code; the key's
    refusal in `content.Script` with the guarded case removed.
  - `TestServedScriptWriteMayCallAToolsService`. `script_create` with
    `climate.set_temperature` parks, shows the difference, is posted
    when approved. Bite: the table entry.
  - `TestServedScriptRunWhatIfAgreesWithTheGate` extended by the lock
    case and the `select_source` case.
- CHANGELOG: `### Changed` — scripts and automations calling the
  listed services are read whole: run by the rules, readable, writable;
  a script that locks is asked for by name; data beyond the listed keys
  is no longer read (a light with `exclude`, a switch with data).
- Measured served 2026-12-13 (0.81.0-dev): §5 steps 1 to 5 hold, ADR
  0027 *Measured*.

**PR 2: a lock or a panel that cannot do it is refused before the owner is asked (ADR 0028, 0.81.1-dev)**

- Files: `docs/adr/0028-*.md`, `docs/adr/README.md`,
  `internal/catalog/catalog.go` (a fact for the entity's features, the
  tool's required feature), `internal/catalog/control.go` (`lock_open`,
  the four arm tools), `internal/gate/facts.go` (the read, from the
  state's `supported_features`), `internal/gate/gate.go` (the refusal
  after the verdict, before the approval), `internal/hacore/hacoretest`,
  `internal/phrase` (the refusal, English and German), `docs/tools.md`.
- Test first: `lock_open` on a lock without the feature parks an
  approval, red before the check.
- Guards:
  - `TestServedLockOrPanelWithoutTheFeatureIsRefusedBeforeItAsks`.
    Features 0: `unsupported`, nothing parked, nothing sent. Control:
    with the feature the call waits and sends the service once
    approved. A feature gone between approval and repeat refuses the
    repeat. Bite: the check.
  - `TestServedFeatureRefusalTellsNothingToAClientTheRulesRefuse`. No
    rule, a deny, and the remote profile: the same refusal for a lock
    with and without the feature. Bite: the check moved before the
    verdict.
  - `TestServedLockWhoseFeaturesCannotBeReadIsNotAskedFor`: no state,
    or an attribute that is no number, is `unresolved`. Bite: the error
    path.
  - `TestRequiredFeaturesAreCores` (`internal/catalog`): `lock_open` 1,
    `alarm_arm_home` 1, `_away` 2, `_night` 4, `_vacation` 32, and no
    other tool declares one. Bite: a value changed.
- CHANGELOG: `### Fixed`.

**PR 3: measurement notes and close-out (docs(notes))**

- §5 as performed, ADR 0027 and 0028 *Measured*, `CONCEPT.md` §9, this
  plan's "as built", `notes/handover.md`, the lines of
  `notes/decisions.md` (D1 to D12, one each).

**Open after PR 1 (Fable hunt, 2026-12-13; both before this slice, not in its diff):**

- *Low.* An update of a script or automation whose stored state holds a
  lock's `code` shows it in the approval's difference on the page and
  keeps it in `changes.json` (the state before is not checked,
  `internal/gate/gate.go:1332-1338`; `redact` covers arguments only).
  The client never sees it. Stated as ADR 0027's limit; a redaction of
  `code` in a difference and the journal is the candidate fix.
- *Medium, unverified.* A light of the platform `switch` (YAML
  `light: platform: switch`, `components/switch/light.py:45-53`,
  `:75-81` @7cabde12812) is not in the forwarding integrations
  (`internal/resolve/resolve.go:420`, `:427-434`): `light.turn_on`
  would switch the wrapped switch, which no rule decided. To read and
  measure on the test instance before a fix.

## 5. Measurement plan (172.18.4.36)

Each step names its control: the result that would show the claim
false. Scripts are created with the admin token as `m27_*` and removed
at the end; the `m26_*` objects of the last slice are still there.

1. **A script of the table runs by the rules.** `m27_cover`
   (`cover.set_cover_position` on a demo cover without a guarded class)
   under a rule that allows `control`: runs with no approval, the
   cover's state changes. Control: before PR 1 the same call waits as
   unread; after it, the same script with `speed` waits.
2. **A script that unlocks asks by name.** `m27_unlock` (`lock.unlock`
   on `lock.wohnzimmer_wandthermostat_wz`): waits, the page lists the
   lock; approved, the state turns `unlocked`. Control: the lock's
   state is unchanged while it waits; a remote client under a rule
   naming it is refused and nothing is parked.
3. **A code in a script is used and not shown.** `m27_arm`
   (`alarm_arm_away` on `alarm_control_panel.security` with `code:
   "1234"`, no default code stored): approved, the panel arms. Control:
   without the key Core refuses the approved run (ADR 0024 *Measured*).
   Then: `1234` is on no page, in no audit record, in no answer of
   `script_get`. Whether `raw_config` holds an unquoted code as a
   number is read here and entered.
4. **Not written, not shown.** `script_create` with `lock.unlock`:
   refused, no approval. `script_get` of `m27_unlock`: withheld.
   Control: `script_get` of `m27_cover` shows its sequence.
5. **A source in a script waits.** `m27_source`
   (`media_player.select_source`): waits as unread. Control: `m27_vol`
   (`volume_set`) on the same player runs by the rules.
6. **The feature.** `lock_open` on
   `lock.wohnzimmer_wandthermostat_wz` (no `open`): refused, no
   approval on the page. Control: on
   `lock.hausanschlussraum_turschloss_ne` it waits and opens once
   approved; before PR 2 the first lock parks an approval. An arm mode
   the demo panel lacks, if one exists there; else not performable and
   said so.
7. **The page.** Headless: the approval of step 2 in English and
   German, with the lock in the list.

## 6. Better than others, better than before, the right cut

**Better than the comparison targets.** Home Assistant runs a script
for any caller who may call `script.turn_on`; what the script does is
not part of that decision. Here the run is decided for every entity,
and after this slice for the ordinary scripts too, not only those that
switch a light. The comparison with ha-mcp is not performable: its
source is not on this machine.

**Better than before.** Most scripts waited as unread, with an approval
that named nothing; the owner approved blind or not at all. Now a
script within the table runs under the rules that already allow its
entities, and a script that unlocks is asked for with the lock named.
The floors are the same lines as before (`rules.Guarded`,
`subjectFloor`, `judgeNamed`); the slice adds reach, a second floor for
a code, and closes `data` where it was open. The approval for a lock
that cannot be unlatched is no longer asked.

**The right cut.** One table for the four consumers keeps "the client
may run it", "may read it", "may write it" and "the page flags it" the
same judgement. The table is the catalogue's, held equal by a guard, so
a new tool is the one way a service becomes readable. What needs a read
per member (`select_source`) or recursion (a script calling a script)
is left out with its reason instead of being admitted half-checked. The
feature check is cut to the tools that always wait, where it changes
what the owner is asked.

## 7. Measured and inferred, for this plan

**Measured (read at the named lines):** everything under "Measured from
the code" and "Read at core `7cabde12812`" in §1.

**Inferred, unverified:** the four points of §1 "Inferred, not
measured"; that a script naming a lock is withheld from `script_get`
today (read from `content.go:216-219` and `:374-375`, no test run);
that no service of the table but the lock's and the panel's takes a
credential; every line number of a guard's bite that is in code not
yet written. Not performable here: the comparison with ha-mcp; the
count of the owner's scripts that become readable.

## 8. As built

- **PR 1** (#283, 0.81.0-dev, ADR 0027) as §4, measured in #284.
- **PR 2** (#285, 0.81.1-dev, ADR 0028) as §4, with three shifts,
  decided by default and recorded in `notes/decisions.md`: the refusal's
  words are the page's catalogue (`stop.unsupported`, English and
  German), as for every decision of the gate, not `internal/phrase`;
  the record keeps the rules that let the call in; an absent or `null`
  `supported_features` is 0, Core's None, not unresolved. The fact is
  `catalog.Features`, the declaration `Tool.Requires`, the check one
  line in the gate's preflight after the verdict. Four guards with bite
  proofs as §4. Fable hunt: no defect; one low limit (`customize:`
  overwrites the state's attribute; fails closed), stated in the ADR.
  The same PR fixed a flaky test outside the slice:
  `internal/hafiles`'s stand-in helper is written by a child process
  (ETXTBSY under `-race`, 5 in 480 runs before, 0 in 480 after).
- **PR 3** (this one): the notes.

## 9. Measurement as performed

Steps 1–5: ADR 0027 *Measured* (0.81.0-dev). Step 6: ADR 0028
*Measured* (0.81.1-dev): `lock_open` on the lock without `open`
refused `unsupported`, nothing parked; the control waited and opened
once approved, and was locked again; the "before" is ADR 0024's
measurement with 0.78.0-dev. The arm part is not performable: every
panel on the test instance states all four modes. Step 7: headless,
the waiting run of `script.m27_unlock` in English and German lists the
lock with the rule that decided it (ADR 0027 *Measured*), and the audit
log names the refusal of step 6 in German.

Test instance left with: App 0.81.1-dev; the four base rules (hash
`454b1481…`, as before); the `m27_*` scripts deleted; both locks
`locked`.

## 10. Open after the slice

- *Medium, measured, fixed (0.81.2-dev).* A light of the platform
  `switch` is not seen as forwarding. Fable (Core @7cabde12812): the
  light takes the wrapped switch's `unique_id` and is registered under
  platform `switch` (`components/switch/light.py:43-46`,
  `helpers/entity_platform.py:1049`, `:1136-1139`), no member attribute,
  `turn_on` calls `switch.turn_on` in the caller's context (`:73-92`).
  The sweep found two more: `flux` (`components/flux/switch.py:247-260`,
  `:272`) and `wake_on_lan` (`components/wake_on_lan/switch.py:135-138`).
  **Measured before the fix** on the test instance (Core 2026.12, App
  0.81.1-dev, rule: control allow on the five entities only): the light
  is registered after the second start (the first start creates the
  wrapped switch's entry after the light was set up), platform
  `switch`; `light_turn_on` on it runs and `input_boolean.m29_flag_reg`
  flips through the template switch, while `switch_turn_on` on that
  switch is refused by the rules (control). The unregistered light is
  refused `unregistered`. `switch_turn_on` on a flux switch whose light
  is a template light always `on` flips that light's helper at once;
  `switch_turn_off` on a Wake on LAN switch runs its `turn_off` script
  (helper flips). Fix: the three integrations in
  `forwardingIntegrations`; guard
  `TestServedSwitchLightsFluxAndWakeOnLanAreRefusedAsForwarding`, bite
  proof per entry (#287). **Measured after the fix** (App 0.81.2-dev,
  same rule): the three calls are refused ("does not control groups or
  other entities that act on further entities"), no helper flips;
  control: `input_boolean_turn_on` on `input_boolean.ha_airlock_test`
  runs. Fable's review of #287: no high or medium finding; the flux
  citation corrected; `wake_on_lan` kept listed against ADR 0025's
  television case (`notes/decisions.md`). Test instance cleaned (YAML
  restored, `m29_*` helpers and entries removed, four base rules).
- *Low, fixed, measured (0.81.3-dev; ADR 0027 *Measured*).* A code in an update's state before was
  shown on the page's difference, kept in the journal and written back
  by the undo. Fable's decision note: refuse, not redact, in the gate
  (the journal must hold what the undo writes; a redacted journal would
  hold a change that cannot be undone, which `write` rules out); redact
  at the page as the second floor, for a code the owner adds after
  ha-airlock wrote the object and for entries journalled before. Built:
  `catalog.Kind.HoldsCodes` (script, automation); `refuseCodes`, after
  the content check in `decideActing`, refuses a state after or before
  holding a key of `redact.CodeKeys` (`content_refused`); `undoablePlan`
  refuses the undo of such a change once the object was read
  (`ErrCodeBefore`, recorded `change_not_undone`; a gone object stays
  gone; the written view and the forget read through `undoPlan`).
  Fable's hunt of the first cut: a client could write `effect.pin` in a
  light's data, which the page then hid from the owner (medium, fixed
  by the state-after check); a deletion was journalled with such a key
  (fixed); a gone legacy change was shown not undoable (fixed by the
  order); `panel.viewOf` shows the states
  through `redact.Keys`, `Changed` read on the raw states. Guards with
  bite proofs: `TestServedUpdateOfAScriptOrAutomationHoldingACodeIsRefused`,
  `TestServedPageShowsNoCodeAndUndoWritesNone` (undo, order and page
  lines), `TestServedScriptOrAutomationWithACodeKeyIsNeitherWrittenNorDeleted`,
  `TestKeysReplacesOnlyTheNamedKeys`. ADR 0027 decision 4 amended.
- *Low, fixed, measured (0.81.3-dev; ADR 0028 *Measured*).* The record of a call refused `unsupported`
  held no fact. The record now takes the facts as soon as they are read,
  before any check refuses on them; guard: the facts asserted in
  `TestServedLockOrPanelWithoutTheFeatureIsRefusedBeforeItAsks`, bite
  proof by removing the line.
- Out of scope, with their place in §2: `select_source` in a script, a
  script calling a script, the feature check for the other tools.

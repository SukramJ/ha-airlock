# Plan: the remainder of R0 diagnosis (ADR 0035)

Planned by Fable on 2026-12-18 at `61febb4` (`main`), against Core
`4bd327bcfb7`, frontend `8d1d3f08a2` and Supervisor `c8f29b7`
(`../supervisor`; `CONCEPT.md` §9 cites it at `98a2322`, the lines
below are read anew). Nothing was run or measured for this plan. Core
paths are relative to `homeassistant/`, Supervisor paths to
`supervisor/`. Follows `CONCEPT.md` §4 (the R0 row), ADR 0022 and
ADR 0023; the slice was chosen on 2026-12-18 (`notes/decisions.md`).

**Verdicts first.**

- **PR 1, no bypass found.** A script run over a button or a `config`
  entity on a guarded device is decided through the same `resolve` and
  `rules.Guarded` as the one-entity tools, the callee of a called
  script included (§1.1). Read, not run: the served tests of PR 1 are
  what proves it.
- **PR 2 is already built and measured.** The note
  `notes/decisions.md:150` (2026-12-09) predates ADR 0023 (2026-12-10),
  whose decisions 2 and 3 closed exactly this path; it was measured
  with a forced zone change on 2026-12-10 (§1.2). No floor is planned,
  no PR is cut; PR 6 closes the note.
- **PR 4, scope finding.** Core's Supervisor view passes none of
  `resolution/info`, `hardware/info`, `network/info`, to any user
  (§1.5). The agreed route does not exist. What exists instead goes to
  the owner (O3).
- **PR 3, Core's diagnostics redaction is not enough** (§1.4): it is a
  helper an integration may call with its own key list; the view adds
  none. Whether the integration's data leaves at all goes to the owner
  (O1).
- **PR 5, the event capture** can be built safely only as "state
  changes of named entities for some seconds", needs a new seam on a
  security path, and then says little that `history_read` does not
  (§1.6). Proposed: dropped (O2).

Three points go to the owner (§3a). Everything else is decided by
default (recommendation).

## 1. Facts

### 1.1 A script run over a guarded setting or button (this repo)

- `script_turn_on` decides every entity the script acts on
  (`fact.Members`, class `control`) and reads (`fact.Reads`, class
  `read`) in `decideRun` (`internal/gate/run.go:368-449`). It reads one
  snapshot of the registries over the union of both (`:385`).
- The snapshot reads the guarded devices where any of those entries is
  a setting (`internal/resolve/snapshot.go:59-75`); a setting is an
  entry on a device that is of the category `config` or a button
  (`internal/resolve/resolve.go:195-197`). The target gets
  `GuardedDevice` from the device chain (`resolve.go:395-404`); a
  setting resolved without the devices read is an error, never
  unguarded (`:399-401`).
- Each entity goes through `Decide` (`run.go:409`), which holds
  `subjectFloor` (`internal/gate/gate.go:1048`): a client of another
  profile than local is stopped as `remote_profile` where the class is
  `control` and `rules.Guarded` holds (`gate.go:873-876`).
- For the local profile `rules.Decide` raises an `allow` of `control`
  to `ask` where `Guarded` holds (`internal/rules/rules.go:568-571`);
  `Guarded` is true for a `config` entity or a button with
  `GuardedDevice` (`rules.go:665`). `decideRun` turns the entity's
  `ask` into the run's (`run.go:435-436`).
- A called script's entities are merged into the caller's before the
  decision: `fact.Members = union(fact.Members, c.named.Control)`
  (`internal/gate/follow.go:211`), bounded at depth 4 and 16 callees
  (`follow.go:28-31`); a callee past the bound makes the run "not read
  whole", which waits locally and is refused remotely (`run.go:378-381`).
- Not read: that `merge` runs before `decideRun` on every path of
  `script_turn_on` (the call site), and how the snapshot's `Entity`
  reaches `resolve.go:395`. PR 1's first test crosses both.
- Served tests exist for the one-entity tools
  (`TestServedSwitchOnALocksDeviceWaitsAndIsRefusedRemotely`,
  `TestServedButtonOnALocksDeviceWaitsAndIsRefusedRemotely`,
  `cmd/ha-airlock/guarded_test.go:37`, `:120`) and for a script
  *written* through ha-airlock (`:79`, `:161`, refused as
  `lock_minimum`, `internal/gate/content.go:443-444`). None runs a
  script the owner wrote by hand.

### 1.2 The logbook and presence for the remote profile (this repo)

- `logbook_events` is a Whole list that declares its rows: subjects
  `entity_id` and `context_entity_id`, eight kept keys
  (`internal/catalog/diagnostics.go:150-168`).
- For a client of another profile than local, `rows` leaves out an
  entry about no entity, one whose subject tells where someone is and
  one of an entity the registry does not hold, and rebuilds every other
  from the kept keys (`internal/gate/filter.go:346-412`; the test at
  `:394`). `presence` is the domains `device_tracker`, `person`, `zone`
  and the platform `proximity` (`gate.go:907-910`). The cut to `limit`
  comes after (`filter.go:320-327`).
- A list without declared rows never runs for a remote client
  (`gate.go:829-830`).
- Guard: `TestRemoteLogbookCarriesNoPresenceRow`
  (`cmd/ha-airlock/presence_test.go:156`), with a local control.
- Measured 2026-12-10 on the test instance, App 0.73.0-dev, with
  `device_tracker.see` into a created zone and out again: remote got
  the helper's entry only, rebuilt, `omitted 1`; local got the
  tracker's entry (`notes/remote-profile-plan.md:155-170`).
- A named presence subject is stopped for a remote client for every
  tool, `history_read` included (`gate.go:856-866`; ADR 0023,
  decision 2, which replaced ADR 0022's decision 6).

### 1.3 Traces (Core)

- `trace/get` takes `domain` (`automation` or `script`), `item_id` and
  `run_id`, all required, admin only
  (`components/trace/websocket_api.py:48-56`); the frontend sends
  exactly these (`src/data/trace.ts:177-183`). An unknown run answers
  `not_found` (`:67-73`).
- An automation's `item_id` is its `unique_id`
  (`components/automation/entity.py:491-493`), a script's its
  `_attr_unique_id` (`components/script/entity.py:403-405`). Neither is
  the entity id.
- The extended trace is the short one (`last_step`, `run_id`, `state`,
  `script_execution`, `timestamp.start`/`.finish`, `domain`, `item_id`,
  optional `not_triggered` and `error`,
  `components/trace/models.py:158-173`; an automation adds `trigger`,
  `components/automation/trace.py:48`) plus `trace`, `config`,
  `blueprint_inputs` and `context` (`models.py:132-138`).
- `trace` maps a path to a list of elements (`models.py:126-129`). An
  element holds `path`, `timestamp`, and optionally `child_id`
  (`domain`, `item_id`, `run_id`), `changed_variables`, `error`,
  `template_errors`, `result` (`helpers/trace.py:107-124`).
- **Core redacts nothing in a trace**: no line of
  `components/trace/*.py` or `helpers/trace.py` names a redaction
  (grep for `redact` and `secret`, no hit). What a trace holds:
  - `config`: the whole configuration as it ran, with resolved
    `!secret` values (unverified where the resolution happens; the
    trace gets `self.raw_config`, `automation/entity.py:493`).
  - `changed_variables`: every variable that changed at the step
    (`helpers/trace.py:86-98`), for an automation the `trigger`
    variable (unverified here: with the `to_state` and `from_state` of
    the triggering entity, attributes included).
  - `result` of a service step: `params`, the whole call with its data,
    and `running_script` (`helpers/script.py:1320-1323`).
  - `result` of a state condition: the entity's `state` and the
    `wanted_state` (`helpers/condition/conditions.py:277`, `:289`).
  - Other results read: `enabled` (`script.py:816`, `:931`), `choice`
    (`:1020`, `:1032`, `:1077`, `:1083`), `result` of a condition
    (`:1062`, `helpers/condition/__init__.py:312`), `stop` and `error`
    (`:1263`), `event` and `event_data` (`:1369`), `scene` (`:1377`),
    `delay` and `done` (`:1459-1471`), `wait` and `timeout` (`:1486`,
    `:1531`, `:1582`), `conversation_response` (`:1632`).
  - Not read: the results at `conditions.py:243`, `:336-387` and those
    of trigger and condition platforms of integrations.
- Five runs are kept per automation or script by default
  (`components/trace/const.py:19`, `util.py:93-94`).
- `trace_list` today passes Core's answer through
  (`internal/catalog/diagnostics.go:86-125`, `passThrough` `:247-256`),
  `LocalOnly`, `SourceNone`, class `diagnose`: its `error` and
  `trigger` are free text the handover lists as unverified
  (`notes/handover.md:28-35`).

### 1.4 Integration diagnostics (Core)

- `diagnostics/list` answers, per integration with a diagnostics
  platform, `domain` and `handlers` (`config_entry`, `device`, each a
  boolean), admin only (`components/diagnostics/__init__.py:123-141`).
- The download is `GET /api/diagnostics/{d_type}/{d_id}` and
  `…/{sub_type}/{sub_id}`, admin only (`:250-254`); `d_type` is
  `config_entry`, `sub_type` `device`
  (`components/diagnostics/const.py:10-19`). An unknown entry, an
  integration without a platform or handler, a device of another entry
  or a composite device answers 404 (`:280-285`, `:300`, `:315-322`,
  `:326-327`).
- **The view passes the integration's answer on as it is**: `data =
  await info.config_entry_diagnostics(hass, config_entry)` (`:301`),
  `…device_diagnostics(…)` (`:329`), set as `"data": data` (`:222`).
  Around it Core writes `home_assistant` (the system info without
  `user`, with `run_as_root`, `:204-206`; its keys
  `helpers/system_info.py:55-90`), `custom_components` (`:209-216`),
  `integration_manifest` (`:220`), `setup_times` (`:221`) and `issues`
  (the domain's issues as `to_json()`, `:291-295`;
  `helpers/issue_registry.py:81-97`, which for a persistent issue
  includes `data`). The answer is `application/json` with a
  `Content-Disposition: attachment` (`:240-244`).
- `async_redact_data` (`components/diagnostics/util.py:29-55`)
  replaces a value where its key is in the list the caller passes
  (`:48-49`). It matches whole keys only, at any depth, never a value;
  it skips `None` and the empty string (`:44-47`). **It is called by
  the integration, not by the view**: nothing in `__init__.py:194-332`
  calls it.
- Of Core's 472 `components/*/diagnostics.py`, 163 do not contain the
  word `redact` (grep at the pin). That is a count, not a finding
  about any of them: what each returns was not read. Custom
  integrations are outside the count.
- **Verdict: not enough.** What leaves is whatever an integration
  chose to return, cleaned by a key list it chose. No shape is
  declared, so ha-airlock cannot rebuild it, cannot tell an entity's
  state in it from other text (a text in password mode, an entity the
  owner's rules deny), and cannot decide any part of it per entity.
- This repo: a REST declaration takes at most one `{key}` segment
  (`internal/catalog/endpoint.go:175-180`); the device download has
  two. A JSON answer is read to 64 MiB (`internal/hacore/conn.go:27`,
  `rest.go:114`); no tool bounds a REST answer today.

### 1.5 Supervisor: resolution centre, hardware, network

- **Core's view passes none of them.** `HassIOView` matches an
  administrator's path against `PATHS_ADMIN`
  (`components/hassio/http.py:137-141`), which holds backups, the log
  paths and an App's changelog and documentation, nothing else
  (`:52-67`); a path that does not match answers 401 (`:156-158`).
  Any other user gets logos and icons only (`:70-74`, `:143-145`).
- The Supervisor has the three: `GET /resolution/info`
  (`api/__init__.py:522`, `:539`; `unsupported`, `unhealthy`,
  `suggestions`, `issues`, `checks`, `api/resolution.py:87-95`),
  `GET /hardware/info` (`api/__init__.py:491`; `devices` with `name`,
  `sysfs`, `dev_path`, `subsystem`, `by_id`, `attributes`, `children`,
  and `drives` with `vendor`, `model`, `serial` and more,
  `api/hardware.py:49-59`, `:82-93`, `:105-115`), `GET /network/info`
  (`api/__init__.py:346`, `:370`; an interface with `mac`
  (`api/network.py:447`), Wi-Fi with `ssid` (`:299`), addresses,
  gateway and name servers (`:212-230`)).
- **Routes that exist:**
  1. Core's `supervisor/api` command passes any endpoint and method on
     (`components/hassio/websocket_api.py:111-146`). It is on the Never
     floor of commands (`internal/catalog/endpoint.go:25-28`, `:39-42`;
     ADR 0018, decision 2).
  2. The Supervisor directly, with the App's own token. The App has
     `hassio_api: true` and the default role (`config.yaml:24-27`), and
     the default role's pattern is `/.+/info`
     (`api/middleware/security.py:123-128`, applied at `:483-485`): it
     matches all three paths. ha-airlock uses this way today outside
     every tool, for Core's address and its own slug
     (`internal/supervisor/supervisor.go:105`, `:129`). The same
     pattern matches `/addons/<slug>/info` of any App; what that
     answers was not read.
  3. Core's own commands. The resolution centre's issues and the
     unhealthy and unsupported reasons are repair issues
     (`components/hassio/coordinator.py:349-381`, `:432-441`, read from
     `resolution.info()` at `:493`), so `repairs_list_issues` serves
     them today. `hardware/info` answers what the hardware platforms
     state: `name`, `board` (`hassio_board_id`, `manufacturer`,
     `model`, `revision`), `config_entries`, `dongle` (`vid`, `pid`,
     `serial_number`, `manufacturer`, `description`), `url`
     (`components/hardware/websocket_api.py:25-43`,
     `models.py:31-59`); no admin decorator. `network` answers Core's
     adapters (`name`, `index`, `enabled`, `auto`, `default`, `ipv4`
     and `ipv6` addresses) and `configured_adapters`, admin only
     (`components/network/websocket.py:25-42`, `models.py:6-30`).
  4. `system_health/info` carries the Supervisor's summary (host OS,
     versions, disk, `healthy`, `supported`, connectivity, name
     servers, installed Apps, `components/hassio/system_health.py:99-137`)
     but answers as a subscription: a result, then events until
     `finish` (`components/system_health/__init__.py:184-268`).
     `catalog.Core` has no way to read one
     (`internal/catalog/catalog.go:101-115`).
- Not in route 3: the Supervisor's checks and suggestions as a list,
  the device and drive list, Wi-Fi (network name, signal, access
  points), connectivity. Which hardware platforms answer on a given
  installation was not read; on one without a platform the list is
  empty.

### 1.6 An event capture

- `subscribe_events` forwards every event of a type, the whole event,
  to an administrator (`components/websocket_api/commands.py:193-231`).
  `subscribe_entities` takes `entity_ids` and forwards the state
  changes of those alone (`:533-563`, the filter `:516-519`).
  `history/stream` and `logbook/event_stream` are subscriptions too
  (`components/history/websocket_api.py:424`,
  `components/logbook/websocket_api.py:249`).
- An event of an integration (`zha_event`, a `call_service` with its
  data) has no declared shape and no entity to decide on.
- This repo: a tool has `Call`, `Do` and `Text`
  (`internal/catalog/catalog.go:101-115`); `Conn.Call` holds the
  connection's lock for the whole call (`internal/hacore/conn.go:139-141`).
  The one subscriber, the watcher's `Listen`, hands on an event's type
  and never its payload (`internal/hacore/listen.go:24-25`). Whether
  the gate's tool calls share one connection was not read.
- The recorder commits every 5 s by default
  (`components/recorder/__init__.py:54`), so `history_read` over the
  seconds just passed shows the same state changes a little later,
  for every entity the recorder keeps.

## 2. Tools and endpoints

All R0. "local" is `LocalOnly: true` (ADR 0023, decision 5).

| PR | Tool | Class, subjects | Endpoint | Profile |
| --- | --- | --- | --- | --- |
| 3 | `trace_get` | `diagnose`, `SourceNone` | `Command("trace/get")` | local |
| 3 | `trace_list` (rebuilt, no new tool) | unchanged | `Command("trace/list")` | local |
| 3 | `diagnostics_list` | `diagnose`, `SourceNone` | `Command("diagnostics/list")` | by the rules |
| 3 | `diagnostics_get` (shape by O1) | `diagnose`, `SourceNone` | `REST("GET", "/api/diagnostics/config_entry/{key}")` | local |
| 4 | `hardware_info` (O3 (a)) | `diagnose`, `SourceNone` | `Command("hardware/info")` | local |
| 4 | `network_info` (O3 (a)) | `diagnose`, `SourceNone` | `Command("network")` | local |

Not built: the device download (two keys in the path, §1.4; under
O1 (b) it would add nothing); `trace/contexts` and the debugger
commands (`components/trace/websocket_api.py:105-309`), which stop and
step a running script and are no read; `system_health/info`
(a subscription); `network/configure` (a write).

`trace_get` returns

```
{run_id, domain, item_id, state, script_execution, timestamp{start, finish},
 last_step, not_triggered?, error?, trigger?,
 steps: [{path, timestamp, error?, child?{domain, item_id, run_id}, result?{…}}],
 omitted, truncated}
```

`steps` is `trace` flattened, ordered by `timestamp` then path. Of a
step's `result` only keys of a closed list survive, each only with the
type named: `result`, `enabled`, `done`, `timeout`, `running_script`
(boolean); `choice` (a whole number, or one of `default`, `then`,
`else`); `delay` (a number); and from `params` the strings `domain`
and `service` of the shape of a slug. Everything else is left out and
counted in `omitted`: `config`, `blueprint_inputs`, `context`,
`changed_variables`, `template_errors`, a call's data and target,
`state`, `wanted_state`, `stop`, `event_data`, `wait`,
`conversation_response`, and any key not on the list. `error` and
`trigger` leave through the log redactor (T3). At most 300 steps, then
`truncated`.

## 3. Decisions

| # | Question | Options | Choice | Made |
| --- | --- | --- | --- | --- |
| G1 | PR 1: what the guard covers | — | Served tests only, no production change: a hand-written script that presses a button, one that switches a `config` entity, and one that calls a script that presses the button; local waits, remote is refused, each with the control of the lock on another device (runs at once for both). If a test is red, that is a defect: stop, fix test-first in the coordinating session | by default (recommendation) |
| P1 | PR 2: the logbook and presence | build a floor / nothing | Nothing: built by ADR 0023 decisions 2 and 3, guarded and measured (§1.2). The stale note is closed in `notes/decisions.md` with PR 6 | by default (recommendation) |
| T1 | What a trace's subject is | (a) none, as `trace_list`: a rule over everything that allows `diagnose`; (b) the automation's or script's entity, mapped from `item_id` through the registry's `unique_id` | (a). Corrected after Fable's read of PR 2: what leaves can name an entity (the trigger) and one bit of a state (a condition's result), opened by a rule over everything and local only, a stated limit; (b) on `trace_get` alone, beside a `trace_list` that lists every run, would be half a rule. (b) for both is a later change of its own | by default (recommendation) |
| T2 | What of a trace leaves | (a) Core's answer, redacted by key; (b) rebuilt from a closed list of keys with their types (§2); (c) (b) plus the states and call data, each entity decided | (b). The trace holds the configuration with its secrets resolved, every changed variable and the state a condition read; a key list cannot close that, an allow-list can. The trace then says which path ran, where it stopped and with which error; what stands at a path is the configuration's read (`automation_get`, `script_get`), which the content rules already decide. Limit: why a condition was false (the value) is not shown. (c) needs the entities of the configuration *as it ran*, not as it is now: an ADR of its own | by default (recommendation) |
| T3 | The free text of a trace (`error`, `trigger`) | as it came / through `redact.LogText` | Through `redact.LogText`, cut at 2000 bytes, as every log text (ADR 0022, decision 1): a validation error quotes the value it refused. Which logger class `LogText` is given is read from `internal/redact/logtext.go:105` at the build; where in doubt, the stricter | by default (recommendation) |
| T4 | `trace_list` | leave / rebuild to its typed keys with T3 | Rebuild (`models.py:158-173`, `trigger`): the same redactor for the same text, and the handover's unverified note on its free text is closed by construction | by default (recommendation) |
| T5 | The remote profile for traces | — | Local only, as `trace_list` (ADR 0023, decision 5): the trigger text names who entered where | by default (recommendation) |
| D1 | `diagnostics_list` | local only / by the rules | By the rules, as `config_entries_list`: domains and two booleans, no text | by default (recommendation) |
| D2 | The integration's `data` | — | **O1**, §3a | owner |
| D3 | Core's part of a download | as it came / rebuilt | Rebuilt from typed keys: `home_assistant` (the keys of `system_info.py:55-90` and `run_as_root`), `custom_components` (`documentation`, `version`, `requirements`), `integration_manifest` (a closed key list taken from `loader.py`'s `Manifest` at the build; not read for this plan), `setup_times`, `issues` without `data` and without placeholders. Local only | by default (recommendation) |
| D4 | The bound of a download | — | The answer is read to at most 2 MiB; beyond it the tool refuses (`too_large`) instead of cutting JSON. A bound on a declared REST read is a seam in the confined connection, a security path: built in the coordinating session, as ADR 0022's text read was | by default (recommendation) |
| S1 | The Supervisor's resolution centre, hardware, network | — | **O3**, §3a | owner |
| S2 | What is blanked (under O3 (a)) | — | A dongle's `serial_number`, every `address` of an adapter (the count per family stays), a `url`'s user, path and query. Kept: adapter names and flags, board and dongle maker, model and ids. Typed rebuild, unknown keys left out and counted | by default (recommendation) |
| E1 | The event capture | — | **O2**, §3a | owner |
| R1 | The remote profile | — | Unchanged in code but for the `LocalOnly` declarations of §2; no new presence key, no new named read | by default (recommendation) |

## 3a. For the owner

**Decided by the owner on 2026-12-18:** O1 (b), O2 (a), O3 (a), each the recommendation.

- **O1, the integration's diagnostics data.** (a) Served, blanked by
  key (credentials, location) and by the shape of a value (hardware
  address, IP address, e-mail, a URL's parts, long tokens), every
  string equal to the state of a text in password mode blanked, local
  only, under a rule over everything: "cleaned, not provably clean",
  as a raw log. (b) Not served: the tool returns Core's part (D3) and
  says how many top-level keys were withheld. (c) No download tool.
  **Recommendation (b).** A raw log rarely holds a credential; a
  diagnostics download holds the config entry by design and relies on
  each integration's own key list (§1.4). (a) cannot hold two
  invariants: a credential under a key nobody listed leaves, and so
  does the state of an entity the owner's rules deny. (b) is thin and
  says so; it is the best architecture that keeps the invariants, not
  the most useful tool. (a) can be added later; taking it back could
  not undo what left. This narrows `CONCEPT.md` §4 ("integration state
  and diagnostics").
- **O2, the event capture.** (a) Dropped from `CONCEPT.md` §4;
  `history_read` and `logbook_events` over the last minutes are the
  answer. (b) Built narrow: `subscribe_entities` for up to 20 named
  entities, each decided as `history_read` decides them, at most 30 s
  and 200 rows, local only; needs a bounded subscription in `hacore`
  and the confined connection and a connection of its own for the
  wait. (c) Any event type: not buildable within the invariants (no
  shape, no subject, §1.6). **Recommendation (a).** (b) is safe and
  static, but its gain over `history_read` is the entities the
  recorder excludes and five seconds; the seam is worth an ADR only
  together with `system_health/info`, which needs the same.
- **O3, the Supervisor's resolution centre, hardware and network.**
  Core's view does not pass them (§1.5). (a) Core's own commands:
  `repairs_list_issues` as it is, plus `hardware_info` and
  `network_info`; one upstream, one identity, no new seam; no Wi-Fi,
  no drive list, no checks. (b) The Supervisor directly under the
  default role the App already has: a second upstream and identity in
  the confined connection, three fixed paths, an ADR of its own that
  amends ADR 0018 decision 1 and ADR 0022 decision 7 ("through Core").
  (c) Not built. **Recommendation (a)**: every tool call reaching Home
  Assistant under one identity through one connection is a property
  worth more than a drive list. (b) is the fuller diagnosis and a
  sound design if confined to an allow-list of paths; it reopens a
  decided boundary, so it is the owner's.

The PRs below are written for the recommendations. With O1 (a), PR 3
gains a value redactor in `internal/redact` and its guards and splits
in two; with O2 (b) or O3 (b), a plan of its own comes first.

## 4. Compatibility

- `trace_list` returns the keys of `models.py:158-173` and `trigger`
  only, its two texts redacted as log text; a client that read another
  key of Core's finds it gone (none is known to exist today).
- No tool is removed, no rule's meaning changes, no stored record
  changes shape. The catalogue grows from thirty-six to forty-one read
  tools (PR 3: three, PR 4: two); `CLAUDE.md`'s overview, `docs/tools.md`
  (regenerated) and the page's counts follow in the same PRs.
- `CONCEPT.md` §4's R0 row changes with O1 to O3 (PR 6).
- The minimum of Core stays.

## 5. PRs and guards (bite: the named line removed)

**PR 1 (no version change: tests only). A script run over a guarded
setting or button.** `cmd/ha-airlock/guarded_test.go`, on the fixtures
of `:20-30` and `:120-134`; a script the stand-in serves as written by
hand (not through `script_create`). Whether the stand-in serves two
script configurations for the nested case is unverified; if not, the
stand-in is extended, nothing else.

- `TestServedScriptPressingAGuardedButtonWaitsAndIsRefusedRemotely`:
  local `ask` with no `button.press` sent, remote `remote_profile`;
  control with the lock on another device: sent for both. Bites:
  `run.go:435-436` (the run would not wait); the loop
  `resolve.go:402-404` (the button would be unguarded);
  `gate.go:873-876` (remote would wait instead of being refused).
- `TestServedScriptSwitchingAGuardedSettingWaitsAndIsRefusedRemotely`:
  the same over `switch.relock`. Bite: `rules.go:665` with the
  category dropped.
- `TestServedScriptCallingAScriptThatPressesAGuardedButtonWaits`: the
  outer script calls the inner by `script.turn_on` and, in a second
  case, by `script.<name>`. Bite: `follow.go:211`.

**PR 2: not cut** (P1).

**PR 3 (0.96.0-dev). Trace content and diagnostics.**
`internal/catalog/diagnostics.go` (or a new `traces.go`),
`internal/catalog/catalog.go` (registration), the confined
connection's bound (D4, coordinating session), `docs/tools.md`,
`CHANGELOG.md`, the overview's count.

- `TestATraceLeavesOnlyItsDeclaredKeys` (`internal/catalog`): a trace
  with a secret in `config`, in `changed_variables`, in
  `params.service_data`, in a condition's `state` and under an unknown
  result key; none in the answer, `omitted` counts them. Bites: the
  key list given `params` whole; the type check of `choice` dropped
  (a text under `choice` passes).
- `TestServedTraceCarriesNoStateOfAPasswordText` (`cmd/ha-airlock`):
  the trace of an automation whose condition reads a text in password
  mode; the password is in Core's answer and not in the tool's. Bite:
  `state` added to the kept keys. This is the credential invariant's
  guard for the new read; it joins the list in `CLAUDE.md`.
- `TestATraceErrorLeavesAsLogText`: an error that quotes a value.
  Bite: the call of `redact.LogText` on `error`.
- `TestTraceListLeavesOnlyItsTypedKeys`: T4. Bite: `passThrough` put
  back.
- `TestEveryLocalOnlyToolIsRefusedToARemoteClient` covers `trace_get`
  and `diagnostics_get` by its loop; bite: `LocalOnly` removed from
  one.
- `TestServedDiagnosticsWithholdTheIntegrationsData`: a download whose
  `data` holds a password, a coordinate and an entity's state, and
  whose issue holds `data`; the answer holds Core's typed part and the
  count. Bite: `data` copied through.
- `TestADownloadBeyondTheBoundIsRefused` (`internal/gate`): D4. Bite:
  the bound's check.
- `TestServedToolsSendHomeAssistantOnlyWhatTheyDeclare`: `Endpoints`
  of the three tools.
- One served case per effect for the three (denied without a rule,
  allowed by a rule over everything with `diagnose`), in the tier's
  existing table test.

**PR 4 (0.97.0-dev). Hardware and network, by Core's commands**
(O3 (a)). A new `internal/catalog/hostinfo.go`.

- `TestHardwareInfoBlanksASerialNumber`,
  `TestNetworkInfoBlanksEveryAddress`: S2; a control key (`vid`,
  `name`) stays. Bites: the blanking of each key.
- `TestHostInfoLeavesOutWhatItDoesNotKnow`: an unknown key with an
  address in it. Bite: the rebuild replaced by a pass-through.
- The `LocalOnly` loop and the declared-endpoints test as in PR 3.
- A served test that the Supervisor's issues reach
  `repairs_list_issues` is not written: that is Core's behaviour
  (§1.5, route 3) and is measured (§6, step 6).

**PR 5: not cut** (O2).

**PR 6. ADR 0035**, *Measured*, the index, `CONCEPT.md` §4 (the R0
row: trace content rebuilt; diagnostics by O1; resolution, hardware
and network by O3; the capture by O2) and §9 where it names
`diagnostics` and `trace/get`, `notes/decisions.md` (every row of §3,
and the closing of line 150's note), the hand-over. It amends ADR 0022
(one redactor for a trace's text) and ADR 0023 decision 5 (two more
local-only reads).

## 6. Measurement (172.18.4.36, objects `m36_*`, removed afterwards)

Clients `m36-local` and `m36-remote`, approved anew. Created:
`input_boolean.m36_b`, `input_text.m36_pw` (mode password, state
`m36-secret-1`), `automation.m36_a` (trigger: `m36_b` turns on;
condition: state of `input_text.m36_pw`; action: `input_boolean.turn_off`
with a `data` key `note: m36-secret-2`, then a call that fails
validation), `script.m36_inner`, `script.m36_outer`.

1. **Negative control on 0.95.0-dev.** `tools/list` holds no
   `trace_get`, `diagnostics_get`, `hardware_info`. `trace/get` by the
   admin token, no ha-airlock, for a run of `m36_a`: the answer holds
   `m36-secret-1` and `m36-secret-2` (this is what shows the rebuild
   removes something).
2. **0.96.0-dev, `trace_get`** for the same run as `m36-local`:
   neither secret, the failing step's path and its error as log text,
   `omitted` above zero; as `m36-remote`: `remote_profile`.
   `trace_list` before and after the update: the same runs, typed
   keys only.
3. **Diagnostics.** `diagnostics_list`; then, by the admin token, the
   raw download of one demo config entry that states a handler, and
   the tool's answer for it: Core's part equal, `data` withheld.
   Which demo entry has a handler is read from `diagnostics_list`,
   not assumed.
4. **PR 1, live only where nothing real can be pressed.** Needed: a
   device that holds a lock and a button or a `config` entity, made of
   demo or `m36_*` objects. Whether the test instance has one is
   unverified (ADR 0034's measurement found none it could use; its
   other buttons may be real devices and are not touched). Without
   one: **not performable**, pinned by PR 1's served tests, and said
   so in the ADR.
5. **0.97.0-dev, `hardware_info` and `network_info`** against the raw
   commands by the admin token: every address and serial number of
   the raw answer absent from the tool's. If `hardware/info` is empty
   on the test host, the blanking of a dongle is not performable
   there and stays with the unit test.
6. **The resolution centre through repairs.** Read-only:
   `repairs_list_issues` against `supervisor/api` `/resolution/info`
   by `.measure/ws` (the admin token, outside ha-airlock). With no
   issue on the instance the comparison is empty and reported as
   such; no issue is provoked.
7. **The logbook floor is not measured again** (2026-12-10,
   `notes/remote-profile-plan.md:155-170`); the file and logbook paths
   did not change in this slice.

Had the rebuild not worked, step 2 would show the two secrets as step
1 does; step 5's raw answer is the control for the blanking. Nothing
is written to the owner's instance.

## 7. Better than others, better than before, the right cut

- **Others.** Core's trace view and the frontend hand an administrator
  the whole trace, configuration and variables included; the
  diagnostics download trusts each integration's key list. ha-mcp was
  not read for this plan (unverified what it does with either).
- **Before.** A failed automation could be listed, not read: the step
  and its error were out of reach. The catalogue named host facts it
  had no route for; this plan states which route exists.
- **The cut.** A trace says *which path ran*; the configuration read
  says *what stands there*; history says *what the entities did*.
  Each is decided where its subject is, and the trace carries none.
  One redactor for free text, one allow-list per shape; nothing of an
  undeclared shape leaves.
- **Is it the best architecture?** For traces, yes, with the stated
  limit (no value of a condition). For diagnostics and the Supervisor
  facts the recommendation is the safest shape, not the fullest:
  O1 (b) and O3 (a) leave out data a diagnosis could use, and the
  fuller options are named with what each costs. The capture is
  dropped rather than built thin.

## 8. Unverified

- That `merge` precedes `decideRun` on every path of `script_turn_on`,
  and the snapshot's way to `resolve.go:395` (§1.1); PR 1 proves or
  refutes it.
- The result keys of conditions and triggers beyond those listed
  (§1.3); the allow-list drops what it does not know, so an unknown
  key costs usefulness, not safety.
- What `changed_variables` holds for a trigger, and where `!secret` is
  resolved before `raw_config` (§1.3); both are dropped whole.
- Whether `Core.Do` decodes an answer sent as an attachment, and the
  size of a real download (§1.4, D4).
- `loader.py`'s manifest keys; the system info's keys on Home
  Assistant OS beyond `system_info.py:55-90`.
- Which hardware platforms answer `hardware/info`, and where
  `network`'s adapters come from on Home Assistant OS (§1.5).
- What the Supervisor answers for `/addons/<slug>/info` of another App
  under the default role (§1.5, route 2); it matters only for O3 (b).
- Whether the gate's tool calls share one connection (§1.6); it
  matters only for O2 (b).
- Which logger class `redact.LogText` should be given for a trace's
  text (T3).

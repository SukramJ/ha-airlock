# ADR 0035 — A trace and the host's facts leave rebuilt; an integration's diagnostics data never

Status: accepted, 2026-12-18 (0.96.0-dev the traces and diagnostics,
0.97.0-dev the hardware and network;
[`notes/r0-remainder-plan.md`](../../notes/r0-remainder-plan.md)).
Amends ADR 0022 (a trace's text leaves through the log redactor, an
error strictly) and ADR 0023 decision 5 (four more reads open to the
local profile only). Narrows `CONCEPT.md` §4's R0 row: integration
diagnostics by Core's part only, the resolution centre through
repairs only, no event capture. The reference facts were read by Fable
at core `4bd327bcfb7` and supervisor `0097bc7`; paths without a prefix
are relative to `homeassistant/components/`. Every Core fact is read
from source, not measured, unless the section *Measured* says
otherwise.

## Context

`CONCEPT.md` §4 promised, for R0, automation traces, integration
diagnostics, the Supervisor's resolution centre, hardware and network,
and a time-limited event capture. Built were the run summaries
(`trace_list`, passing Core's answer on) and none of the rest.

- **Core redacts nothing in a trace.** No line of `trace/*.py` or
  `helpers/trace.py` names a redaction. The extended trace holds the
  configuration as it ran, the blueprint inputs, the context
  (`trace/models.py:132-138`), every variable that changed at a step
  (`helpers/trace.py:86-99`, emitted at `:117-118`), a call's whole data
  (built at `helpers/service.py:355-360`, stored at
  `helpers/script.py:1320-1323`) and the state a condition read
  (`helpers/condition/conditions.py:277`, `:289`).
- **A diagnostics download is the integration's answer.** The view
  writes `"data": data` as the integration returned it
  (`diagnostics/__init__.py:222`, `:301`), typed only as
  `Mapping[str, Any]` (`:60`, `:99`, `:196`); `async_redact_data` is the
  integration's to call, with a key list of its own
  (`diagnostics/util.py:29-56`). No shape is declared for `data`.
- **Core's Supervisor view passes none of the Supervisor's hardware,
  network or resolution paths** (`hassio/http.py:52-67`; any other path
  answers 401, `:156-158`). Core has its own commands for the hardware
  its platforms state (`hardware/websocket_api.py:25-43`) and its
  network adapters (`network/websocket.py:25-41`).
- **An event capture** is a subscription (`subscribe_entities`, or
  `system_health/info`'s events, `system_health/__init__.py:184-268`);
  `catalog.Core` reads one answer per call.

## Decision

1. **`trace_get` returns one run rebuilt from a closed list of keys**,
   each only of its type (R0, `diagnose`, no subject, local only): the
   run's summary (a last step that is no path dropped), and of each step
   its path, time, the run it started, and of its result the flags
   `result` (whether a condition held), `enabled`, `done`, `timeout`
   and `running_script`, the branch chosen and which service it called
   (`params.domain`, `params.service`); a step whose path is no path is
   left out and counted. The
   configuration, blueprint inputs, context, changed variables,
   template errors, a call's data and target, the state a condition
   read, a delay (a template's rendered value,
   rendered at `helpers/script.py:1436-1438`, traced at `:1455-1462`), a null result and every key not
   listed are left out and counted in `omitted`. At most 300 steps.
2. **A trace's free text leaves through the log redactor**: the
   trigger as a log line (`redact.LogText`), an error strictly
   (`redact.StrictText`: a line of a known form is rebuilt, an
   exception line keeps its type, any other line is replaced; a
   traceback's frame lines pass and its code lines and a form that
   passes whole are cleaned as free text, where an unquoted value can
   stay), cut at 2000 bytes. An error can state a value unquoted: a
   text's tried value enters the message
   `Value {value} for {entity_id} is too long`
   (`text/strings.json:57-63`, `text/services.py:19-49`); that such an
   error reaches a trace's error is inferred, not measured. `trace_list` is rebuilt to the keys
   Core states for a run (`trace/models.py:158-173`,
   `automation/trace.py:48`) with the same redaction.
3. **`diagnostics_get` returns Core's part of a config entry's
   download and never the integration's data** (owner's choice): the
   system info without the time zone, the manifest's names, flags and
   dependency lists, the custom integrations with their versions, the
   setup times, and the integration's repair issues without their
   data, placeholders, link and config entry ids, the issue's id and
   translation key only where they are names (lower-case letters, digits,
   `_`, `-` and `.`, at most 128 characters), else as `[redacted]`; the count of the data's top-level
   keys. Local only. `diagnostics_list` returns the domains and their
   two handler flags and is decided by the rules. The device download
   is not built (two keys in the path; under this decision it would add
   nothing).
4. **The host's hardware and network are read through Core's own
   commands, never the Supervisor** (owner's choice): `hardware_info`
   without a serial number, a link reduced to its site and dropped
   where its host is an address; `network_info` with each adapter's
   name, flags and how many addresses of each family it holds, never
   an address, and a run of twelve or more hex digits in a name (a name
   made of a hardware address, such as `enx001122334455`; unverified
   that Home Assistant OS names an adapter so) replaced. Both
   local only. Both commands are declared reads of tier R0.
5. **No event capture is built** (owner's choice). `history_read` and
   `logbook_events` over the last minutes answer what it would; a
   bounded subscription seam is worth an ADR only together with
   `system_health/info`, which needs the same.
6. **No new bound on a REST read.** The download is read under the
   client's 64 MiB limit; what leaves is small and typed.

## Consequences

- A failed automation can be read: which path ran, where it stopped,
  that it failed. What stood at the path is the configuration's read
  (`automation_get`, `script_get`), which the content rules decide.
- What a trace still tells: the trigger names an entity, a zone or a
  topic (`homeassistant/triggers/state.py:225`, `zone/trigger.py:184`,
  `mqtt/trigger.py:101`); a condition's result is one bit of a state;
  a step's time says when. These reach a local client under a rule
  over everything that allows `diagnose`, as the trigger of
  `trace_list` did before. Deciding a trace per entity needs the
  configuration's entities as it ran, an ADR of its own.
- An error that is not of a known form leaves as `[redacted]`, or as
  its exception's type: the step that failed is named, the reason is
  in the logs. A traceback's code line and a form that passes whole are
  cleaned as free text only, a limit `redact` states for the log tools
  already.
- The resolution centre reaches a client only where Core files the
  Supervisor's issue as a repair: the keys of
  `ISSUE_KEYS_FOR_REPAIRS` (`hassio/coordinator.py:150-165`, checked at
  `:386-387`) and the unhealthy and unsupported reasons (`:349-381`).
  Another issue is not served (*Measured*, step 6); that a suggestion
  is not either is inferred from the same code, not measured.
- Left out by these decisions: an integration's own diagnostics data,
  the device and drive list, Wi-Fi, connectivity and the Supervisor's
  checks. An issue's id and translation key leave as names only, in
  `repairs_list_issues` as well, and of its link the site alone: Core's
  `sql` integration puts the rendered query into the id
  (`components/sql/util.py:149`, `:169` @cdb49efc161). A lower-case
  serial number written as a name cannot be told from one and stays.
  `trace_list` is bounded by the runs Core
  keeps only.
- A script run over a setting or a button of a guarded device waits
  locally and is refused remotely, in its own steps and in a called
  script's: now pinned by a served test
  (`TestServedRunOverAGuardedSettingOrButtonWaitsAndIsRefusedRemotely`),
  closing ADR 0034's open limit.

## Measured

On the test instance (172.18.4.36, Home Assistant 2026.12.2), with the
rule set of the first start (`read` and `diagnose` over everything),
clients `local` and `remote` approved anew after each update. Created
for the measurement and removed afterwards: `input_boolean.m36_b`,
`input_text.m36_pw` (mode password, state `m36-secret-1`),
`script.m36_inner`, `script.m36_outer` (calls the inner), and
`automation.m36_a` (on `m36_b` turning on; condition: the password
text's state; actions: `script.m36_outer` with `note: m36-secret-2`,
`input_text.set_value` with a 120-character `m36-secret-3…`, and
`input_boolean.turn_off` with `note: m36-secret-4`, which fails
validation).

1. **Negative control, App 0.95.0-dev.** `trace/get` by the admin
   token for the failed run held `m36-secret-1` 3 times (the
   condition's `state` and `wanted_state`, the configuration),
   `m36-secret-2` twice, `m36-secret-3` 20 times and `m36-secret-4`
   twice. `trace_get` and `hardware_info` answered "there is no such
   tool"; `trace_list` passed Core's answer on, its error
   `not a valid option at 'note'` as it came.
2. **0.97.0-dev, `trace_get`** for the same run, local: no secret;
   six steps with their paths, the child run of `script.m36_outer`,
   the condition's `result: true`, the services called, the failed
   step `action/2` with its error `[redacted]`; `omitted` 13,
   `redactions` 2. Remote: "this diagnosis is open to a client of the
   local profile only". `trace_list`: both runs, typed keys only, the
   error `[redacted]`, no secret.
3. **Diagnostics.** `diagnostics_list` named the 11 integrations Core
   lists. The MQTT entry's raw download had the keys `connected`,
   `devices`, `mqtt_config` and `mqtt_debug_info` under `data`; the
   tool's answer held Core's part, equal to the raw on every key kept,
   `data_keys_withheld` 4, `omitted` 6 (the time zone; the manifest's
   categories, code owners, connectivity, documentation and
   requirements); no string of the data. Remote: refused, local only.
4. **A script run over a guarded button or setting: not performable
   live.** The test instance holds no device with a lock and a button
   or a `config` entity made of demo or measurement objects (its other
   buttons may be real devices and are not touched). Pinned by the
   served test of *Consequences*.
5. **Hardware and network.** `hardware/info` answered an empty list on
   this host (a virtual machine): the blanking of a dongle's serial
   number is **not performable** here and is pinned by
   `TestHardwareInfoBlanksASerialNumber`. `network` answered 13
   adapters with 21 addresses; `network_info` the 13 names, flags and
   counts, none of the 21 addresses. Remote: refused.
6. **The resolution centre.** The Supervisor's `/resolution/info` (by
   the admin token, outside ha-airlock) held the issue
   `no_current_backup` and the suggestion `create_full_backup`;
   `repairs_list_issues` held no issue of `hassio`. Core files only
   the keys of `ISSUE_KEYS_FOR_REPAIRS`, and `no_current_backup` is
   not one: the reason for *Consequences*' limit.

Had the rebuild not worked, step 2 would have shown the secrets step 1
shows; the raw answers of steps 3 and 5 are the controls for the
withholding and the blanking.

## Better than others, better than before, the right cut

- **Others.** Core's trace view and the frontend hand an administrator
  the whole trace, configuration and variables included; the
  diagnostics download trusts each integration's key list. ha-mcp was
  not read for this ADR (unverified what it does with either).
- **Before.** A failed automation could be listed, not read: the step
  and its error were out of reach. The catalogue named host facts it
  had no route to; this ADR states which route exists and what it
  leaves out.
- **The cut.** A trace says which path ran; the configuration read says
  what stands there; history says what the entities did. Each is
  decided where its subject is. One redactor for free text, one
  allow-list per shape; nothing of an undeclared shape leaves. Every
  tool reaches Home Assistant under one identity through Core.
- **Is it the best architecture?** For traces, yes, with the limits
  stated. For diagnostics and the host facts it is the safest shape,
  not the fullest: an integration's data, the drive list, Wi-Fi and
  the Supervisor's checks are left out, each named with what it would
  cost. The capture is dropped rather than built thin.

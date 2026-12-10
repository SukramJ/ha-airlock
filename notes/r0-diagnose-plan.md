# Plan: R0 diagnosis breadth — log text, history and statistics, Supervisor / host / App logs

Fable, 2026-12-09 (the agent ran read-only; saved by the coordinator).
Read at core@`7cabde12812`, frontend@`b92b7af`, supervisor@`0097bc7`, ha-airlock@`1447ecb`. Nothing run or measured. `probatio` (Core's schema library) and the App sources are outside the three repositories: not read.

## 0. Verdict first

**`system_log_list` leaks today, by reading.** It serves the same value-quoting messages that R4 PR 4 decided must be rebuilt for `config_check`, and passes them only through `redact.String`. Fixed first, its own PR, no ADR.

**History and statistics** fit the existing rules (ADR 0007, step 5) on documented WebSocket commands.

**Supervisor / host / App logs** are a new class of data, over a route that is a Core view rather than a documented API, and need two new seams in the confined connection: an ADR, built after measurements.

**Cut:** one ADR 0022 for parts 2 and 3, five PRs, a clean stop after PR 3; PR 4–5 can be the next slice without loss.

## 1. Facts

**Part 1 — `system_log_list`**

- **F1** Core logs schema errors at ERROR with the formatted message: `config.py:336-345` (`async_log_schema_error`), `:349-362`, `:803-844`, `:970-974` (integration setup), `:584` (packages). Other callers: `bootstrap.py:578`, `components/template/config.py:487`, `:496`, `components/device_tracker/legacy.py:1078`.
- **F2** The message ends in `'<path>', got <repr of the value>` (`config.py:496-503`); a custom validator's text is free (`:555`). Core replaces the value only when `exc.secret` is set (`:493-494`); what sets it is in `probatio`, not read.
- **F3** system_log's handler sits on the root logger at WARNING (`components/system_log/__init__.py:294`, `:308`), stores the message (`:178`, up to five per entry, `:234-235`) and the formatted traceback (`:183-185`), returns both to an admin (`:202-213`, `:317-327`).
- **F4** The tool passes entries on raw (`internal/catalog/system_log.go:59-65`); the gate applies `redact.JSON` (`internal/gate/gate.go:997`), strings through `redact.String` (`internal/redact/redact.go:117-120`).
- **F5** The key pattern needs the key word directly before `=` or `:` (`redact.go:47`). `…for dictionary value 'mqtt->password', got 'hunter2'` passes. A whole-mapping repr is caught; a single value at a path, or a value under a key without a credential word, is not.
- **F6** Other warnings quote what the owner configured: `components/rest/data.py:182`, `:188-190`, `:217-221` log the resource URL, the last one the response body. A key in a URL path or under `appid=` / `key=` matches no pattern in `redact.go:36-48`.
- **F7** `exception` is traceback text whose last line is the exception's message (`system_log/__init__.py:185`, `:210`), the same free text as F2.

**Part 2 — history and statistics**

- **F8** `history/history_during_period` requires `start_time`, `entity_ids`; optional `end_time`, `include_start_time_state`, `significant_changes_only`, `minimal_response`, `no_attributes` (`components/history/websocket_api.py:97-107`). Frontend `src/data/history.ts:116-128` (omits `entity_ids` when empty, which the schema at the pin refuses).
- **F9** Core accepts any id of valid shape, even without a state (`history/websocket_api.py:137-140`), filters by the user's permission (`:142-144`); ha-airlock's user is an admin, so Core filters nothing.
- **F10** The result maps entity id to `{s, a?, lc?, lu}` (`src/data/history.ts:83-92`).
- **F11** `history/stream` is a subscription (`history/websocket_api.py:422-435`; frontend `history.ts:164-173`, `:282-297`).
- **F12** `recorder/statistics_during_period` requires `start_time`, non-empty `statistic_ids`, `period` (5minute … year); optional `end_time`, `units`, `types` (`components/recorder/websocket_api.py:287-311`). Frontend `src/data/recorder.ts:236-253`.
- **F13** `recorder/list_statistic_ids` takes optional `statistic_type` (`recorder/websocket_api.py:343-355`; frontend `src/data/recorder_statistic_ids.ts:15-18`); items carry `statistic_id`, `source`, `name`, unit, `has_sum`, `mean_type` (`recorder.ts:48-56`).
- **F14** No recorder read applies a permission filter (`recorder/websocket_api.py:248-311`, `:329-355`; contrast F9).
- **F15** A statistic id is an entity id or an external `domain:name` (`components/recorder/statistics.py:476-489`).
- **F16** Statistics writes are admin commands: `clear_statistics` (`:393`), `update_statistics_metadata` (`:472`), `change_statistics_unit` (`:523`), `adjust_sum_statistics` (`:549`), `import_statistics` (`:615`).
- **F17** `redact.JSON` removes `latitude`/`longitude` by key anywhere (`redact.go:28-32`), also inside `a`; not the state `s`, which for `device_tracker` and `person` is the zone over time.
- **F18** Pattern for a period read: `logbook_events`, 20 entities, limit 500, `truncated` (`internal/catalog/diagnostics.go:125-218`). WebSocket read limit 64 MiB (`internal/hacore/conn.go:27`).

**Part 3 — Supervisor, host and App logs**

- **F19** Core's view `/api/hassio/{path}` (`components/hassio/http.py:115-120`) lets an admin GET `core|supervisor|host|addons/<slug>/logs` and five plugin logs (`PATHS_ADMIN`, `:52-65`), adding Core's Supervisor token (`:157-158`). `hassio_role` stays `default`, `config.yaml` unchanged (as ADR 0018 D1).
- **F20** Core forwards the query (`params=request.query`, `_handle`, `http.py:126-205`) and `Range` only for log paths (`:172-173`). The Supervisor reads `?lines=`, default 100 (`supervisor/api/host.py:112`, `:367-381`), or Range (`:385`).
- **F21** Supervisor routes: `supervisor/api/__init__.py:189-240`, `:281-321` (host), `:653-665` (supervisor), `:692` (core).
- **F22** Frontend callers: `src/data/hassio/supervisor.ts:172-186` (Range), `:163-170` (legacy), `:227-237` (`?lines=`); `src/data/hassio/addon.ts:182`; provider `addons/<slug>` when it holds `_` (`supervisor.ts:180`).
- **F23** The answer is text. `REST.Do` decodes JSON only (`internal/hacore/rest.go:142-146`); a declared path refuses `?` (`internal/catalog/endpoint.go:357`); `AdmitsREST` compares the path exactly (`:342-350`).
- **F24** *(corrected by ADR 0022: a `SourceNone` call is decided by `rules.Decide` over no subject, `gate.go:668-669`, `:730`; `Unfiltered` serves lists only)* `rules.Unfiltered` allows an unfilterable read only where a rule allows the class for all with no exception and none denies (`internal/rules/rules.go:519-546`); `system_log_list` is `SourceNone` (`system_log.go:31`).
- **F25** Remote profile refused in code for R3 and R4 (`internal/gate/gate.go:496-506`).
- **F26** An App is `TargetApp`, ID the slug; the own App and `self` refused in `gate.Decide` (ADR 0019, decisions 5, 6).
- **F27** Core strips ANSI colour from its raw log (`components/system_log/stream.py:47`; frontend `src/data/error_log.ts:42`).

## 2. Decisions (all by default, recommendation)

- **D1 — fix for `system_log_list`.** Typed decode; serve only `name`, `level`, `source`, `timestamp`, `first_occurred`, `count`, `message[]`, `exception`. Every message through a new `redact.LogText`, line by line: a `checkconfig.go` form rebuilt by `checkLine`; a `, got …` tail replaced; a URL's userinfo, query and path replaced; the rest through `String`. For loggers that speak about the owner's files (`homeassistant.config`, `homeassistant.helpers.check_config`, `homeassistant.bootstrap`) a line of no known form is replaced whole (CheckConfig's rule). `exception` keeps frame lines and type; its message line through `LogText`. Rejected: one more pattern (R4 PR 4 found no single marker); dropping messages.
- **D2 — stated limit.** Free text from thousands of integrations cannot be proven clean; `docs/` says so, the result carries `redactions`; log reads stay `SourceNone`/`Unfiltered` and off remote (D9).
- **D3 — `history_read`** on `history/history_during_period`; no `history/stream` (belongs to event capture, later). `SourceNamed`, `TargetEntity`, class `Read`; an id the registry does not know is denied. Every parameter sent explicitly; `no_attributes: true` by default; `significant_changes_only` true. Reshaped to `{entities:[{entity_id, states}], truncated}`.
- **D4 — history limits.** 20 entities, window ≤ 7 days, 2000 states total, cut oldest first with `truncated`; end before start refused.
- **D5 — `statistics_list`, `statistics_read`.** List: `SourceListed`, `Shape{Items:"statistics", ID:"statistic_id"}`, external ids drop out. Read on `statistics_during_period`: `SourceNamed`, entity ids only, an id with `:` refused by name; external statistics left open in the ADR. Limits: 20 ids, `period` required, 2000 rows, `truncated`. Not built: `statistic_during_period`, `get_statistics_metadata`, `validate_statistics` (later); the writes of F16 never in R0.
- **D6 — location in time series.** Coordinates fall by key (F17). Local: the owner's entity rule decides. Remote: `history_read` refuses `device_tracker` and `person` in code.
- **D7 — log route.** `GET /api/hassio/<provider>/logs?lines=N` through Core as ha-airlock's user; role `default`; no `follow`, no `boots`.
- **D8 — two log tools.** `supervisor_log_read` (enum `core|supervisor|host`; class `Diagnose`, `SourceNone`); `app_log_read` (`SourceNamed`, `TargetApp`, `Diagnose`; own App and `self` refused in `Decide` and in `confined`). Plugin logs left out.
- **D9 — no raw logs to remote**, a floor in code. Whether `system_log_list` stays open to remote is decided with the remote profile slice.
- **D10 — one redactor for log text**, `redact.LogText`, after an ANSI strip. `lines` default 100, max 500; a line cut at 2000 bytes; answer capped at 256 KiB before redaction; result `{lines, redactions, truncated}`, marked untrusted.
- **D11 — two seams (security path).** `catalog.REST` gains a declared fixed query key (`lines`, integer, bounded by the gate); the confined connection gains a text read with its own byte limit. Rejected: Range header; JSON-wrapping in the tool.
- **D12 — ADR 0022**, "Log text and time series leave rebuilt and bounded; raw logs only for the local profile, through Core", D2–D11, with the better-than section. PR 1 does not wait for it.

**Better than others / before / right cut.** Others: ha-mcp hands logs to a trusted client; here the message is rebuilt, the list all-or-nothing by rule, remote floored. Before: a served leak closed; `config_check` and `system_log_list` share one rule. Cut: text redaction in one package; time series on the entity rules; logs on `Unfiltered`; no new role.

## 3. PR cut

| PR | Content | Who | Version |
| --- | --- | --- | --- |
| 1 | `redact.LogText`, `system_log_list` typed and rebuilt, G1–G3, docs, CHANGELOG `### Security` | coordinator | 0.69.1-dev |
| 2 | ADR 0022 (proposed), CONCEPT §4 / §9 | coordinator | — |
| 3 | `history_read`, `statistics_list`, `statistics_read`: handlers, limits, tests, docs by impl; declarations and D6 floor by coordinator | both | 0.70.0-dev |
| 4 | D11 seams, G6 | coordinator | 0.71.0-dev |
| 5 | `supervisor_log_read`, `app_log_read`: handlers by impl; own-App stop, remote floor, `LogText` wiring by coordinator | both | 0.72.0-dev |

Stop after PR 3 if M5–M7 are not done; PR 4–5 then form the next slice.

## 4. Guards

- **G1** `TestSystemLogMessagesLeaveRebuilt` (`cmd/ha-airlock`, real constructor): stand-in Core answers with M1's message; served result holds the path, not the value. Bite: remove the `LogText` call.
- **G2** `TestSystemLogServesOnlyKnownFields`. Bite: return the raw entries.
- **G3** `TestLogTextTable` (`internal/redact`): every form of F1, F2, F6, F7 and a harmless line unchanged. Bite: drop the `, got` rule.
- **G4** `TestHistoryIsDecidedPerNamedEntity` (a denied entity among allowed, an unknown id). Bite: empty the `Named` function.
- **G5** `TestRemoteClientReadsNoPresenceHistory`. Bite: remove the floor line.
- **G6** `TestConfinedRestQueryIsTheDeclaredKeyOnly`. Bite: skip the check.
- **G7** `TestOwnAppLogIsRefused`, `TestRawLogsAreRefusedForRemote`. Bite: each line removed.

## 5. Measurements (test instance)

- **M1** Invalid `template:` entry holding `hunter2-in-log`, `template.reload`, `system_log/list`. Control: valid entry, no record. Repeat under `!secret` (Core's own mark? F2).
- **M2** Served `system_log_list` before and after PR 1, same record.
- **M3** `history_during_period`: unknown id; `device_tracker` with attributes; byte size of 7 days of a chatty sensor (D4's numbers).
- **M4** `list_statistic_ids` fields; `statistics_during_period` with an external id.
- **M5** `GET /api/hassio/core/logs?lines=5` as ha-airlock's user: status, content type, five lines. Control: non-admin token 401.
- **M6** `addons/<slug>/logs` of another App and the own; what an App prints at start.
- **M7** `host/logs`: identifiers, SSIDs, MACs, addresses — decides whether `host` stays in D8.

## 6. Unverified

- The leak is read, not measured, until M1 (if false: the record carries Core's mark or no value).
- What sets `exc.secret` (`probatio`, not read).
- How `rules.Decide` treats a `Diagnose` read over `TargetApp`: ADR 0019 D12 says `diagnose`, `internal/catalog/apps.go:178` declares `Read`. Read before D8.
- How `states_get` treats `device_tracker`/`person` today; D6 matches it or states the difference.
- The history answer for a recorder-excluded entity; retention of 5-minute statistics.
- Whether Core's view passes `?lines=` unchanged (M5).
- What Apps and the host journal print (M6, M7).
- Whether aiohttp's response compression reaches `hacore`'s client transparently.
- `LogText` over multi-line values: the weakness left open in `checkconfig.go` carries over.

## 5a. Measured (test instance, Core 2026.12.0, 2026-12-09)

Admin token over the WebSocket (`.measure/ws`); nothing of ha-airlock involved.

- **M3a unknown id.** `history_during_period` for `sensor.does_not_exist_xyz`: `{}`. Control: `sun.sun` in the same form returns its states.
- **M3a' removed entity.** An `input_boolean` created, toggled and deleted: `config/entity_registry/get` answers `not_found`, `history_during_period` still returns its three states (`off`, `on`, `null`). The recorder outlives the entity: deciding a removed id on its id alone would escape every rule over its labels, device or area. Basis for decision 3's "an id the registry does not know is denied". Control: the unknown id above, `{}`.
- **M3b presence.** `device_tracker.demo_paulus` (7 days, attributes on, `significant_changes_only`): 25 states, `a` holds `latitude`, `longitude`, `gps_accuracy`, `battery`; with `no_attributes: true` one state. `person.*`: 15 states, `a` holds `latitude`, `longitude`, `gps_accuracy`, `in_zones`, `source`, `user_id`. The state is the zone (`home`, `not_home`). `person` measured: the state is a place, as decision 6 assumed.
- **M3c size.** 879 sensors × 7 days, `minimal_response`, `no_attributes`: 381 698 states, 14.7 MB in one frame. The chattiest sensor: 103 239 states, 4.2 MB (≈ 41 B a state). Twenty such entities would exceed `hacore`'s 64 MiB frame limit: the call then fails, it does not leak (fail-closed).
- **M4a list.** 787 statistic ids; every item carries exactly `statistic_id`, `display_unit_of_measurement`, `statistics_unit_of_measurement`, `has_mean`, `has_sum`, `mean_type`, `name`, `source`, `unit_class`. All `source: recorder`; no external statistic on the instance.
- **M4b external.** `recorder/import_statistics` of `airlockmeasure:m4_external` (two hours): listed with `source: airlockmeasure`; `statistics_during_period` returns its rows. Cleared afterwards (`clear_statistics`), the list holds 787 again.
- **M4c rows.** Without `types` Core returns every field (`mean`, `min`, `max`, `sum`, `state`, `change`, `last_reset`); `start`/`end` in milliseconds. Two ids, 7 days: `5minute` 2015 rows each (575 KB), `hour` 167, `day` 8. 5-minute statistics are kept at least 7 days here. Unknown id: `{}`.
- **M3d minimal response.** `device_tracker.demo_paulus`, 7 days, attributes on: `minimal_response: true` returns 1 state (attributes on it only), `false` returns 25, each with attributes; `significant_changes_only` changed neither. `history_read` asks for the minimal response only without attributes.
- **M5 route.** Admin token, Core 2026.12.1, Supervisor 2026.12.0: `GET /api/hassio/{core,supervisor,host}/logs?lines=5` → 200, `Content-Type: text/plain`, chunked, exactly 5 lines; without `lines` 100; `lines=600` gives 600 (Core passes the query on, the Supervisor sets no upper bound — ours is decision 10); `lines=abc` falls back to 100. Core and Supervisor lines carry ANSI colour (`ESC[33m` … `ESC[0m`), the host journal none. With `Accept-Encoding: gzip` the answer is `Content-Encoding: gzip`; `hacore` sets neither header nor `DisableCompression`, so Go's transport asks for gzip and decompresses itself: a byte limit on the body counts decompressed bytes. Controls: no token 401, a bad token 401, and a non-admin user made for the measurement (`system-users`, deleted afterwards) 401 on all three while its `/api/config` answers 200. ha-airlock's own user is in `system-admin` (`config/auth/list`); measured with the owner's admin token, not with ha-airlock's credential: that it answers alike is inferred from the group.
- **M6 Apps.** `addons/<slug>/logs?lines=500` → 200 `text/plain` for all five installed Apps, **the own App (`816cd011_ha_airlock`) included**; `addons/self/logs` → 400 `Self is not an App` (Core's token is not an App's). The own-App refusal of decision 8 is therefore the only thing that keeps the own log closed. Scanned for credential words, keys, addresses, mails, URL userinfo: no credential value in the five; what they print is identifiers — SSH key fingerprints (`SHA256:…`), LAN client addresses, a Samba user name (`Added user …`), ha-airlock's own page requests with HA user ids and paths; go-fabric masks its token (`token=<token>`). A sample of five Apps proves nothing for others: an App prints what it likes (decision 2's stated limit).
- **M7 host.** 5000 journal lines (688 KB) of the test VM: kernel, systemd, containerd, dockerd, NetworkManager, timesyncd, os-agent, rauc. It prints the host name, LAN and NTP addresses, the DHCP lease address, a NetworkManager connection UUID, interface names, kernel USB/PCI lines; `password` only in unit names (`systemd-ask-password-*`). No MAC address, no credential. The VM is wired: Wi-Fi network names are **not measurable** here; the owner's instance has no token in this checkout, so not measured there either.

## 5b. PR 4 built (0.71.0-dev, 2026-12-09)

- **Seams (D11).** `catalog.TextREST(path).WithQuery("lines", most)`;
  `catalog.Core.Text(ctx, path, key, Query) (Text, error)`;
  `catalog.TextLimit` 256 KiB. `Endpoint.Valid` opens the `/api/hassio/`
  floor for the four log paths only (`logPaths`), and only as text.
  `hacore.REST.Text` sends `?lines=N`, requires `text/plain`, reads to the
  limit (`limit+1` bytes, `truncated`); `provision.Core.Text` passes
  `catalog.TextLimit`; `confined.Text` checks `AdmitsText`, an App key
  against the decided targets, the own App and `self` (`decidedApp`), and
  cuts to the limit again. Wrappers: `readOnly` (plan), `answering`
  (undo check).
- **Guards (bite proofs run).** G6 `TestConfinedRestQueryIsTheDeclaredKeyOnly`
  (bite: `AdmitsText` query line → `true`); `TestConfinedAppLogTakesOnlyADecidedSlugNeverTheOwn`
  (bite: the `decidedApp` check); `TestConfinedTextIsHeldToTheLimit`;
  `TestOnlyTheLogPathsOfTheSupervisorViewAreDeclarableAndOnlyAsText`;
  `TestCoreTextReadsTheQueryToTheTextLimit` (bite: limit 1 GiB);
  `TestRESTTextRefusesAnotherContentTypeAndReportsTheStatus`.
- **Not yet through the composition root:** no served tool declares a
  text endpoint; PR 5's tools bring the crossing in `cmd/ha-airlock`
  (`TestServedToolsSendHomeAssistantOnlyWhatTheyDeclare` and G7).
  `provisiontest.Home.CoreText` serves canned `text/plain` for it.
- **Fable hunt (read only):** 0 high, 0 medium; lows taken (see
  `notes/decisions.md`). Open for PR 5: the remote floor of decision 9
  (a text endpoint is valid for R0–R3 on every profile until then; no
  tool declares one), the `readOnly`/`answering` text pass-through
  untested, aiohttp's gzip choice not read (the transport decodes it
  either way, `TestRESTTextCountsTheLimitInDecodedBytes`).

## 5c. PR 5 built (0.72.0-dev, 2026-12-10)

- **Tools.** `supervisor_log_read` (`core|supervisor|host`, `diagnose`,
  `SourceNone`) and `app_log_read` (`diagnose`, `SourceNamed` over
  `TargetApp`, slug shape as the App actions, `self` refused by shape),
  both `TextREST(...).WithQuery("lines", 500)`; `lines` 100 by default.
  Result `{lines, redactions, truncated}` (`internal/catalog/logs.go`).
- **Redaction.** `redact.LogLines` (`internal/redact/loglines.go`) over
  `redact.LogText`, see `notes/decisions.md` 2026-12-10.
- **Remote floor (decision 9).** `gate.preflight`: a tool declaring a
  text endpoint refuses a non-local client before the rules.
- **`app_list`** stays `read` (decided, `notes/decisions.md`).
- **Guards (bite proofs run).** G7 `TestRawLogsAreRefusedForRemote`
  (bite: the floor's condition → false: both reads served remote, Home
  Assistant received both); `TestOwnAppLogIsRefused` (bite: the gate's
  `own_app` stop → red with `unresolved` / `undeclared_endpoint`: the
  confined connection of PR 4 holds second). The served confinement
  guard now drives the text endpoints (`atRead` gets the Apps).
- **Fable hunt:** 1 high taken (lines before the first record cleaned
  strictly; bite: the `inRecords` branch → red), 2 low (thread names
  with parentheses taken; a record-shaped line inside a strict message
  left open). Unverified: Docker's 16 KiB line split.
- **Not measured served yet** on the test instance (after merge, as
  PR 3).

## 5d. PR 5 measured served (2026-12-10)

Test instance, App 0.72.0-dev (updated from 0.70.0-dev through the
store), Core's log over `system_log.write` with the admin token, the
tools over `.measure/m10` (OAuth client per profile), rules as found
("Read everything": `read`, `diagnose` over all).

- **Local profile, served.** `supervisor_log_read` `core`, `supervisor`,
  `host` and `app_log_read` for `core_mosquitto` and `a0d7b954_ssh`
  answer; `lines` 500 on `core` hits the 256 KiB limit (362 lines,
  `truncated: true`), `supervisor` and `host` 500 lines. `lines` 501:
  refused by the bounds (`allow`, then `error: lines must be between 1
  and 500`). Quoted and bracketed values replaced, as designed: also a
  PID (`systemd[redacted]`), a `msg="…"` of dockerd, the add-on name
  in the Supervisor's lines. LAN addresses (`172.18.4.26`, `.36`) stay
  in the host journal, as ADR 0022 decision 8 states (local only).
- **Own App and `self`.** `app_log_read` `816cd011_ha_airlock`:
  audit `own_app`; `self`: `invalid_arguments`.
- **Remote profile, served.** A client approved with profile `remote`:
  both tools refused before the rules (audit `remote_profile`, "a raw
  log is open to a client of the local profile only"); control:
  `app_list` on the same client served (`filtered`).
- **Docker's 16 KiB split: measured, and a leak.** A Core record with a
  20 KiB message (`note "x…xTAILSECRET" after`) reaches Core's view as
  two lines: the first exactly 16 384 bytes, counted with its colour
  prefix `ESC[33m`, the second the rest without a record head. The
  Supervisor formats each journal entry as a line and does not join
  Docker's partial entries (`supervisor/utils/systemd_journal.py:43-48`,
  `:98-132` @`0097bc7`). Served: neither half closes its quote, so
  `quoted` (`internal/redact/logtext.go:77`) matches neither; the first
  half is served up to the 2000-byte cut, the second whole with
  `TAILSECRET"`. Control: the same logger with `note "SHORTSECRET"`
  in one line is served as `note [redacted]`. A split inside a
  multi-byte character: the broken bytes reach the reader as U+FFFD,
  the first line is 16 386 bytes, the second starts with `��`; so a
  join keyed on the length must read "at least 16 384 raw bytes", not
  "exactly". Also measured: a single line with an unclosed quote
  (`note "y…yOPENSECRET after`, 1.6 KiB, no split) is served unchanged
  — the quote rule needs both quotes on one line. Not measured: the
  split in an App's log and in the host journal (verbose format, a
  prefix before the message); `gotTail` over a split.
- **Audit undercount, pre-existing.** The audit's `N redactions` is the
  gate's own pass (`internal/gate/gate.go:1069-1083`); the log tools'
  cleaning (`redactions` 50–552 in the result) is recorded as
  `0 redactions`. The same holds for every tool that cleans inside
  itself (`config_check.go`, `files.go`, `repairs.go`).
- **Measurement left behind:** four `m16.probe` warnings in Core's log
  of the test instance; two OAuth clients (local, remote) on its App.

Next (a fix slice, test-first, security path): join a line of at least
16 384 raw bytes with the next before cleaning (Core, Supervisor, App
logs), so the quote closes in one line; decide whether an unclosed
quote is cleaned to the end of its line (apostrophes in English text
would then cost the rest of a line); carry a tool's own redaction count
into the audit record.

## 5e. Log split fix (0.72.1-dev, 2026-12-10)

- **Join.** `redact.entries` (`internal/redact/loglines.go`) joins a
  line of at least `dockerSplit` (16 384) bytes as read with the next,
  repeatedly, before colour removal and record grouping.
- **Window start.** `readLog` asks `lines+1` (declared `lines` 1..501);
  `redact.LogTail` leaves out the first line and what is joined to it
  when the answer is truncated or holds more than `lines` lines.
- **Unclosed quote.** `quotes` (`internal/redact/logtext.go`) replaces
  the `quoted` regex in `freeText`: closed pairs as before, an unclosed
  quote to the end of the line, an apostrophe after a word opens none.
- **Audit.** `catalog.Tool.Cleans` on `config_check`,
  `repairs_list_issues`, `system_log_list` and both log tools;
  `gate.cleaned` adds the stated count, withholds where none is stated;
  R4 adds the files' counts.
- **Guards (bite proofs run):** `TestLogLinesJoinsWhatDockerSplit`
  (join off), `TestLogTailLeavesOut…` (drop off),
  `TestLogLinesCleansFromAnUnclosedQuote…` (Mark off; apostrophe rule
  off), `TestLogReadLeavesOutTheEntryBeforeAFullWindow` (LogTail off:
  `yyTAILSECRET` served), `TestLogReadsSendTheDeclaredPathAndLines`
  (`lines+1` off), `TestTheAuditCountsWhatAToolCleanedItself` (withhold
  off), `TestServedLogJoinsASplitRecordAndTheAuditCountsTheCleaning`
  (sum off: `0 redactions`), `TestTheToolsThatCleanThemselvesDeclareIt`
  (a declaration off).
- **Fable hunt:** 1 medium taken (`LogTail` left out a strict record's
  head and its rest went out as free text: the rest is strict when the
  line left out is a record's head; bite: red), 1 low taken (a quote
  with a word on both sides, `key'…'x`, was read as an apostrophe: an
  apostrophe now pairs when no space lies before the next quote, which
  also closes `can't open '/x'`; prefixes lower case only, "plan B's";
  bite: red). Recorded, not taken: Cleans enforced on the handler path
  only (the change paths pass 0: undercount, never open);
  `key'a b'x` (a value with a space after a word) leaves its text.
  Unverified: lone invalid bytes growing a line past 16 384 as U+FFFD
  join it with the next record; a journal vacuumed between two halves; a
  stdout line between two stderr partials; whether a line of exactly
  16 384 bytes has an empty final entry.
- **Left open:** a quoted value written over several lines (a template's
  source) has middle lines without a quote; the split in an App's log
  and in the host journal (verbose prefix) is not measured, the join
  holds for any line of at least 16 384 bytes.
- **Not measured served yet** on the test instance.

## 5f. Log split fix measured served (2026-12-10)

Test instance, App 0.72.1-dev (updated through the store; `network`
kept), rules as found ("Read everything"), a fresh OAuth client of the
local profile over `.measure/m10`. Five `m17.probe` warnings written
to Core's log over `system_log.write` with the admin token.

- **The splits reproduced (raw, admin token).** `split` (`note
  "x…xTAILSECRET" after`, 20 KiB): 16 384 + 4 191 bytes; `mb` (7000 ×
  `€`, `MBSECRET"`): 16 386 + 4 720 bytes, the second half starting
  with U+FFFD, as in §5d.
- **Served, `lines` 40.** 38 lines (41 asked, two joins, the first
  left out). Every probe in one line and cleaned: `short note
  [redacted] after` (control), `split note [redacted] after`, `mb note
  [redacted] after` — the `after` behind the closing quote shows the
  join (in §5d the halves were served apart and `TAILSECRET"` whole);
  `open note [redacted]` (unclosed quote to the line's end; §5d served
  it unchanged); `can't open [redacted] here` (apostrophe opens none,
  the quoted path replaced). No `SECRET` in the result.
- **Window start.** `lines` 4 asks 5 raw lines, whose first is the bare
  `x…xTAILSECRET" after` half: left out, 3 lines served, no `SECRET`.
  `lines` 1 and 2 start at the `mb` record's halves: left out, the
  `apos` line alone served. Control: the raw read with the same window
  holds the half with the secret.
- **Audit.** `ok: 20275 bytes, 38 redactions` for the 40-line call,
  equal to the result's `redactions` 38 (§5d: `0 redactions` for the
  same tool); 3, 2, 1, 1 for the window calls, each equal to its
  result. Chain verified, 321 of 321.
- **Not measured:** the split in an App's log and in the host journal;
  the unverified points of §5e.
- **Left behind:** five `m17.probe` warnings in Core's log; one more
  OAuth client (local) on the App.

R0 diagnosis breadth (ADR 0022) is built and measured; the slice is
done.

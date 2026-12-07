# Plan: R3 begins — system actions through Core, a backup first (ADR 0018)

Fable, 2026-12-06. Read at supervisor@`0097bc7`, core@`7cabde12812`.
Nothing run or measured yet.

## 1. The slice and why

**Candidate A, cut narrower in tools and wider in frame:** ADR 0018 sets
the R3 frame and builds `backup_list` (R0), `backup_create` (R3) and
`core_restart` (R3). App start/stop/configure and updates are left to
ADR 0019.

- **Better than the comparison targets.** A backup taken with the owner's
  stored settings has no argument a model can shape. Every call is
  approved out-of-band and recorded.
- **Better than before.** `CONCEPT.md` §5 promises "a backup before an R3
  update". No tool can make one today, so backup is the precondition for
  the rest of R3.
- **The right cut.** Both actions go over the existing confined Core
  connection: no second transport, no role change, no new dependency.
  Apps need a new target kind, an App read and the own-App floor on a
  slug, which is a slice of its own.
- **Why not the lows or more R0.** The lows are fail-closed and
  documented; none blocks R3. More R0 widens reads without opening the
  next tier `CONCEPT.md` §10 names.

One finding belongs beside it (PR 0): the pinned Supervisor deprecates
the TCP API that ha-airlock uses at every start.

## 2. Fact note

Supervisor @`0097bc7`:

- F1. Roles: `backup` opens `/backups.*` only; `manager` opens Apps,
  `/core/.+`, `/store.*`, `/docker/.+`, `/os/…`, `/security/.+`
  (`supervisor/api/middleware/security.py:136-171`). `manager` costs one
  rating point (`supervisor/apps/utils.py:76-77`).
- F2. An App reaches itself whatever its role:
  `/addons/self/(?!security|update)[^/]+` (`security.py:109`).
- F3. A request on the Unix socket is identified by the socket, no token
  read (`security.py:350-360`). An App gets `SUPERVISOR_SOCKET`
  (`supervisor/docker/app.py:242-245`).
- F4. An App token over TCP is reported; on a developer system it raises
  `DEPRECATED_TCP_API_REQUEST`, "support … will be removed"
  (`security.py:386-387`, `:416-435`). TCP is still the default
  (`supervisor/apps/const.py:91`).
- F5. ha-airlock calls `http://supervisor` over TCP
  (`cmd/ha-airlock/main.go:102`, `serve.go:348`, `:372`, `:390`).
- F6. Routes: `/core/restart` (`supervisor/api/__init__.py:684`), App
  start/stop/options (`:784-787`), `/backups/new/full` (`:917`).

Core @`7cabde12812`:

- F7. `backup/generate_with_automatic_settings`: admin-only, no argument;
  agents, contents, name and password from the stored config
  (`homeassistant/components/backup/websocket.py:265-294`).
- F8. Answers when the backup is initiated, with `backup_job_id`, not
  when finished (`websocket.py:291`, `manager.py:82-85`).
- F9. A busy manager refuses: "Backup manager busy"
  (`manager.py:1161-1162`; Fable's review: was `:1018-1019`, the upload path).
- F10. Stamps `last_attempted_automatic_backup` (`manager.py:1164-1165`),
  marks the backup automatic (`manager.py:1257`).
- F11. `backup/generate` takes a client-supplied `password`
  (`websocket.py:230-241`).
- F12. `backup/info`: admin-only; backups, agent errors as free text, the
  state (`websocket.py:66-100`).
- F13. `backup/config/info` returns `config.data.to_dict()`
  (`websocket.py:357-383`); the stored config holds
  `create_backup.password` (`config.py:119`).
- F14. `supervisor/api`: admin-only pass-through of any endpoint and
  method under Core's identity
  (`homeassistant/components/hassio/websocket_api.py:111-155`); the
  Supervisor does not restrict that identity (`security.py:455-458`).
- F15. `hassio` registers admin services for App start/restart/stop by
  slug, and stdin (`homeassistant/components/hassio/services.py:215-258`).

ha-airlock:

- F16. `Endpoint.Valid()` refuses any service of `hassio`, `backup`, and
  `homeassistant.restart`/`stop` (`internal/catalog/endpoint.go:140`,
  `internal/content/script.go:71-72`); the same list guards script
  content.
- F17. Only R2 always waits for an approval (`internal/gate/gate.go:357`);
  other tiers above R0 are announced (`gate.go:375`) and need `tool.Act`
  (`gate.go:502`).
- F18. ha-airlock's Core user is in `system-admin`
  (`internal/provision/provision.go:50`, `:307`).

Unverified:

- U1. Retention deletes older automatic backups after an automatic one;
  only the filter was read (`config.py:694-702`).
- U2. Where `homeassistant.restart` is registered, whether it checks the
  configuration first, whether its answer arrives before the socket drops.
- U3. Whether `create_backup.to_dict()` includes the password.
- U4. Whether the test instance's Supervisor carries F3/F4.
- U5. Whether the socket is mounted for an App of role `default`
  (`docker/app.py:478-483` seen, not read); whether `hacore`'s WebSocket
  dial can take a Unix socket for `/core/websocket`.
- U6. How R2 is blocked for the remote profile today: code floor or rules.
- U7. The `HassioService` names.

Settled by reading (Fable, second note, supervisor `0097bc7`, ha-airlock `880ad82`):

- U5 → socket bind-mounted read-only at `/run/supervisor/api` whatever
  the role (`supervisor/docker/app.py:478-486`, condition as `:242-245`);
  same aiohttp runner and routes as TCP (`supervisor/api/sockets.py:74`,
  `api/__init__.py:109`, `:1156`); no token read on the socket
  (`api/middleware/security.py:349-360`); `/core/websocket` checks the
  socket's App for `homeassistant_api` before the upgrade
  (`api/proxy.py:113-125`, `:347-349`) and awaits one auth frame whose
  content it ignores (`:377-381`); `SUPERVISOR_TOKEN` stays set while
  `supervisor_api_tcp` is default (`docker/app.py:246-248`).
  Open: `internal/hacore` dialing a Unix socket.
- U6 → the profile is set by the owner at client approval
  (`internal/oauth/store.go:240-242`, `:272`), carried as
  `Principal.Profile` (`internal/gate/gate.go:46-47`); no code floor by
  tier; remote R2 held by rules only (`internal/rules/rules.go:142`,
  `:156-157`). D4's floor is the first.
- U7 (tiers) → `catalog.R3`/`R4` already declared
  (`internal/catalog/catalog.go:34-37`); R3 touches `gate.go:357`,
  `whatif.go:75`, `gate.go:363`, `:463`, `:476`, `:502` (needs `Act`).

## 3. Decisions

- **D1. Route.** (a) through Core as ha-airlock's own user; (b) direct
  Supervisor API, `hassio_role: manager`; (c) role `backup` for backups
  only. Recommend (a): the existing confined connection, `hassio_role`
  stays `default`, attributable in Core; ha-airlock's admin user already
  reaches the Supervisor through F14, so the gate is the boundary either
  way. Departs from `CONCEPT.md` §9 ("`manager` is the smallest role for
  R3"); hard to reverse → **owner chose (a), 2026-12-06.**
- **D2. Never floor.** `neverCommands` gains `supervisor/`,
  `backup/config`, `backup/restore`, `backup/delete`,
  `backup/can_decrypt_on_download`, `backup/generate` (exact, not a
  prefix of F7). Restore replaces `.storage/auth*`; `backup/config` holds
  the encryption key; `backup/generate` takes a client password;
  `supervisor/api` is a pass-through. `CONCEPT.md` §4 Never row gains
  "restoring a backup, the backup encryption key". Never list → **owner chose all, 2026-12-06.**
- **D3. Class** `system:<kind>` (`system:backup`, `system:restart`),
  `ask` or `deny` only, no selector; no match denies. By default.
- **D4.** R3 always approved (joins R2 at `gate.go:357`); local profile
  only, a remote caller refused in code before the rules (U6 first). By
  default.
- **D5. `backup_create`:** F7, zero arguments; approval text by the
  server (owner's stored settings, retention may remove older automatic
  backups per U1, "started" not "finished"); `backup_list` (F12, class
  `diagnose`, redacted) shows the state; busy (F9) is an error result,
  not `unknown`. By default.
- **D6. `core_restart`:** declares `Service("homeassistant","restart")`;
  F16 split: `content.NeverService` stays for content, the catalogue gets
  its own floor plus an allow-list of exactly `homeassistant.restart`,
  declarable only by an R3 tool; a lost answer is `outcome_unknown`
  (ADR 0016); approval text names what stops; no `safe_mode`, no stop.
  By default.
- **D7.** No journal, no undo for R3; recorded by intent and outcome
  (ADR 0012/0016); the page says "cannot be undone"; no `backup_delete`.
  By default.
- **D8.** No tool here takes a slug; ADR 0019 refuses the own slug and
  `self` (F2) in code. By default.
- **D9. PR 0:** use `SUPERVISOR_SOCKET` when set, else TCP; do not set
  `supervisor_api_tcp: false`; standard library only. By default.

## 4. PR cut

| PR | Version | Contents | Files / packages |
| --- | --- | --- | --- |
| 0 | 0.56.4-dev | Socket first, after M0 | `internal/supervisor`, `cmd/ha-airlock/main.go`, `serve.go`, `internal/hacore` dial if U5 allows, `provisiontest/home.go` |
| 1 | — | ADR 0018, `CONCEPT.md` §4/§9, this plan, decisions | docs, notes |
| 2 | 0.57.0-dev | Frame: class, always-approval, remote floor, Never floor, service floor split, phrase forms | `internal/rules`, `internal/gate`, `internal/catalog/endpoint.go`, `internal/phrase`, `internal/rulestore`, panel API |
| 3 | 0.58.0-dev | `backup_list`, `backup_create` | `internal/catalog/system.go`, `provisiontest` backup stand-in, `docs/tools.md` |
| 4 | 0.59.0-dev | `core_restart` | `internal/catalog/system.go`, stand-in that drops the socket |
| 5 | 0.60.0-dev | Page (approval wording, "cannot be undone", rules editor), `docs/system-actions.md`, i18n, `CLAUDE.md` state | `internal/panel`, `web`, `docs` |

## 5. Guards

| Guard | Test, where | Bite |
| --- | --- | --- |
| G1 | `TestNoToolDeclaresASupervisorPassThroughOrABackupSecret`, `internal/catalog` | the new `neverCommands` entries |
| G2 | `TestOnlyAnR3ToolDeclaresRestartAndNoneDeclaresStop`, `internal/catalog` | the tier condition of the allow-list |
| G3 | `TestAScriptStillCannotRestart`, `internal/content` | `homeassistant.restart` in `neverServices` |
| G4 | `TestAnR3CallNeverRunsWithoutAnApproval`, `cmd/ha-airlock` | `|| Tier == R3` at `gate.go:357` |
| G5 | `TestASystemRuleCannotAllow`, `internal/rules` | the `system:` arm of `Accepts` |
| G6 | `TestARemoteClientIsRefusedR3WhateverTheRules`, `cmd/ha-airlock` | the profile floor |
| G7 | `TestBackupCreateSendsOnlyTheArgumentlessCommand`, `cmd/ha-airlock` | the declaration |
| G8 | `TestARestartWhoseAnswerIsLostIsUnknown`, `cmd/ha-airlock` | the unknown mapping on the R3 path |
| G9 | `TestBackupListCarriesNoPassword`, `internal/catalog` | the output field allow-list |
| G10 | `TestTheSocketIsUsedWhenGiven`, `internal/supervisor` | the socket branch |

## 6. Measurements (test instance)

- **M0** (before PR 0): `GET /resolution/info` for
  `deprecated_tcp_api_request` naming the App; `SUPERVISOR_SOCKET` in the
  container. After PR 0 gone after a restart. Control: 0.56.3-dev.
- **M1** (before PR 2): `backup/config/info` — password in the answer
  (U3)? Control: `backup/info` holds none.
- **M2**: `backup/generate_with_automatic_settings` — answer time,
  `backup_job_id`, `state` during the run, second call busy (F9), older
  automatic backup removed with retention copies 1 (U1). Control:
  retention off.
- **M3**: `homeassistant.restart` over WebSocket — result before close
  (U2)? With a broken `configuration.yaml` — refused? Control: valid
  configuration restarts.
- **M4** (after PR 3): `system:backup ask` parked, approved, run, intent
  and outcome logged. Controls: no rule → deny; remote client refused;
  `deny` beside `ask` → deny.
- **M5** (after PR 4): `core_restart` approved; audit `outcome_unknown` or
  success per M3; reconnect; `audit verify`. Control: App container not
  restarted (`/addons/self/info` start time).
- **M6** (after PR 5, headless): approval text, "cannot be undone", 0
  console errors.

## 6a. Measured (2026-12-06, test instance, Supervisor 2026.12.0 beta, Core 2026.12.0)

Admin token over Core's WebSocket (`.measure/ws`), before any code.

- **M0.** `/resolution/info` holds no `deprecated_tcp_api_request`
  (only `no_current_backup`). Consistent with F4: the issue is raised
  only where `user_is_developer` (a local App or a dev system,
  `supervisor/apps/model.py:300-309`); on this beta system the TCP call
  is logged at debug. The deprecation itself stands. `SUPERVISOR_SOCKET`
  in the App's container: **not measured** (the App's image has no
  shell; G10 carries the branch).
- **M1 → U3 settled.** With a canary password stored,
  `backup/config/info` returns it in clear in `create_backup.password`.
  Control: with none stored the field is `null`. `backup/config` on the
  Never floor (D2) is confirmed by measurement.
- **M2 → U1 settled, retention deletes.** `generate_with_automatic_settings`
  answered in 0.08 s with `{"backup_job_id"}`; a second call during the
  run: `home_assistant_error: Backup manager busy: create_backup`
  (F9); state `create_backup` during, `idle` after ~6 s (small backup).
  With retention `copies: 1` the second automatic backup removed the
  first (`15d5aa80` gone); the two manual backups stayed. Control:
  retention off, a further automatic backup removed nothing. With no
  agent configured (`agent_ids: []`, the instance's default) the call
  is refused: "At least one available backup agent must be selected,
  got []". The approval text must name the retention (D5).
- **M3 → U2 settled.** `homeassistant.restart` (`call_service`): no
  result frame; the WebSocket closed with 1000 after 0.09 s; Core back
  after ~15 s; the ha-airlock App stayed `started`. Control: a
  `check_config` call answers with a result frame. With a broken
  `configuration.yaml` the restart is refused in 0.7 s with
  `home_assistant_error: The system cannot restart because the
  configuration is not valid: …` and Core stays up, as read at
  `homeassistant/components/homeassistant/services.py:154-171`@`7cabde12812`
  (on a Supervisor system the restart is then handed to the Supervisor,
  `homeassistant/components/hassio/__init__.py:567-576`). So: no
  declared `check_config` is needed before the restart (§7, U2 risk
  closed); every restart that runs ends without an answer and is
  `outcome_unknown` under ADR 0016 — the approval and the docs say so.
  The refusal text carries a file path and parser output (untrusted
  input for the model, redaction as for any error).
- **Left on the instance:** backup config and backups as before (the
  test backups deleted, `last_completed_automatic_backup` now stamped);
  `configuration.yaml` restored; the config notification dismissed;
  SSH App key `ha-airlock-measure` renewed (private half in this
  session's scratchpad).

## 6b. Measured after PR 0 (2026-12-07, test instance, App 0.56.4-dev)

- **M0 after PR 0.** After the update the App logged `the supervisor is
  reached way=socket`, then `home assistant user is ready
  created=false` and no `own cannot be told apart`: the container has
  `SUPERVISOR_SOCKET` (U5's open half settled), and `/core/info` and
  `/addons/self/info` were answered over the socket. Control: the
  served tests' bite — with the socket branch removed the same requests
  go to the host and fail (`no such host`); the log line says `tcp`
  where no socket is named. Not exercised on the instance: the proxy's
  WebSocket over the socket (the credential existed, so provisioning
  did not dial it) — **unverified** there, carried by
  `TestProvisionReachesTheSupervisorOverItsSocket` against the stand-in
  only. Logs read through Core's `/api/hassio/addons/<slug>/logs` with
  the admin token (the `supervisor/api` pass-through answers text with
  `unknown_error`).

## 6c. Measured after PR 3 (2026-12-07, test instance, App 0.58.0-dev)

Driver `.measure/m10` (MCP through the published port, approval on the
page's API), admin token for Core's backup commands.

- **M4 passes.** No `system:` rule: `backup_create` denied ("no rule
  allows it", audit `deny`), `backup_list` allowed under `read-everything`
  (`diagnose`). With `system:backup ask` (agent `hassio.local` set for
  the measurement): the first call answers "waiting for approval" at
  once and parks with the server's `StartBackup` sentence; approved on
  the page, the repeated call ran: `{"backup_job_id":…,"started":true}`,
  audit intent (164) then outcome `ok` (165) naming the intent; backup
  `f01ef560` made with automatic settings. Controls: `deny` beside `ask`
  → `refused: denied by m4-deny`; a client approved with the remote
  profile → `remote_profile`, refused before the rules, while its
  `backup_list` runs.
- **Left as before:** rules back at `c4cf9cb8…`, `agent_ids: []`, backup
  `f01ef560` deleted; the remote-profile approval replaced the local
  one of the same client id (`m10 auth` approves it again).

## 6d. Measured after PR 4 (2026-12-07, test instance, App 0.59.0-dev)

- **M5 passes.** Rule `system:restart ask`; the first call parked with
  the `RestartCore` sentence, approved on the page; the repeated call
  answered in 0.17 s "home assistant did not answer; the action may have
  been carried out…" (`websocket: close 1000`); audit intent (177), then
  `outcome_unknown` (178) naming it. Core refused connections from
  09:29:34 (the watcher logged it and waited) and answered again at
  09:29:47, ~16 s after the call; the watcher compared the registries
  anew; `backup_list` after it ran (179). Control: the App's last start
  in its log is 09:29:13 (the update), none after the restart.
- **Not performed:** `audit verify` on the App's log (the App's `/data`
  is reachable from no shell on the instance); the chain is checked at
  the next App start.
- **Left as before:** rules `c4cf9cb8…`; the client approved local.

## 6e. Measured after PR 5 (2026-12-07, test instance, App 0.60.0-dev)

- **M6 passes**, headless (playwright-core, chromium headless shell
  1255), in German and English. A parked `backup_create` shows the
  server's `StartBackup` sentence and the warning "Eine Systemaktion …
  kann nicht rückgängig gemacht werden" / "A system action … cannot be
  undone". The rule editor offers "Backup starten" / "Start a backup" and
  "Home Assistant Core neu starten" / "Restart Home Assistant Core"; a
  new rule with `system:backup` and no subject shows the "whole" note,
  which goes once the subject is "alles" / "everything" (control: no
  note before the class is chosen). 0 page errors, 0 console errors.
- **Control of the warning** on a non-system call: only in tests
  (`TestAWaitingSystemActionIsMarkedAsOne`, the deletion assertion in
  `cmd/ha-airlock`); not measured on the instance.
- **Left:** the call denied; the measurement rule `m6-system` removed;
  the client re-authorized local (token in the old scratchpad path the
  driver names).

## 7. Risks and unverified

- U1 decides before PR 3: if retention deletes, the approval says so.
- U2: if Core restarts over a broken configuration, PR 4 adds a declared
  check (`homeassistant/check_config`, unread).
- U6 may move the profile floor into its own PR.
- D1 (a) leaves no Supervisor-side boundary under the gate; stated in the
  ADR.
- A Core restart cuts every waiting approval and parked call; ADR 0015
  covers a stop of the App, not of Core: read `internal/halt` before PR 4.
  Read for PR 4: approvals live in the App's process and survive; the
  gate dials Core per call (`internal/provision/core.go:30-40`), so the
  call after a restart connects anew; `internal/halt` is the kill switch
  and plays no part. Measured on the instance in M5.
- A backup holds `secrets.yaml` and `.storage/auth*`; no tool reads,
  downloads or restores one (D2).
- PR 0: provisioning through the proxy may have to stay on TCP (U5).

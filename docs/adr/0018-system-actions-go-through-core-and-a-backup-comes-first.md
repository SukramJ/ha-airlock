# ADR 0018 — System actions go through Core, always approved; a backup comes first

Status: accepted, 2026-12-06. Opens tier R3 (`CONCEPT.md` §4, §10 phase
4) with its frame and two actions: a backup with the owner's stored
settings and a restart of Core. Starting, stopping and configuring Apps
and updates are left to a later ADR. The owner chose the route through
Core (D1) and the Never floor (D2) on 2026-12-06; every other decision is
decided by default (recommendation) and listed in `notes/decisions.md`.
The plan with the options, the fact note and the measurements is
`notes/adr0018-system-actions-plan.md`, read by Fable at Core
`7cabde12812` and Supervisor `0097bc7`. Core paths are relative to
`homeassistant/`, Supervisor paths to the repository; ha-airlock lines
are of `880ad82`.

## Context

R3 acts on the system as a whole. Nothing of it can be taken back by
ha-airlock: a restart has happened, a backup exists. Two routes reach it.

- **The Supervisor directly**, under the App's token. `homeassistant`
  opens `/core/.+`; the smallest role that opens it and the Apps is
  `manager`, which also opens `/store.*`, `/docker/.+`, `/os/…` and
  `/security/.+` (`supervisor/api/middleware/security.py:129-171`) and costs one point of
  the App's rating (`supervisor/apps/utils.py:76-77`). `backup` opens
  `/backups.*` only.
- **Core**, as ha-airlock's own user, which is an administrator
  (`internal/provision/provision.go:50`, `:307`). That user already
  reaches every Supervisor endpoint through `supervisor/api`, an
  admin-only pass-through of any path and method under Core's identity
  (`components/hassio/websocket_api.py:111-155`), which the Supervisor
  does not narrow (`supervisor/api/middleware/security.py:454-456`).

What Core offers, as read and measured (plan §2, §6a):

- `backup/generate_with_automatic_settings` takes no argument; agents,
  contents, name and password come from the stored config
  (`components/backup/websocket.py:265-291`). It answers when the backup
  is started (`:291`), with a `backup_job_id`
  (`components/backup/manager.py:82-85`); a busy manager refuses
  (`components/backup/manager.py:1161-1162`). Measured: with retention
  set, the new automatic backup removes older automatic ones; with no
  agent configured the call is refused.
- `backup/generate` takes the password from the client
  (`components/backup/websocket.py:230-241`); `backup/config/info`
  returns the stored config (`:357-383`), measured to carry the backup
  password in clear.
- `homeassistant.restart` checks the configuration first and refuses
  over an invalid one
  (`components/homeassistant/services.py:154-171`); on a Supervisor
  system it then asks the Supervisor to restart Core
  (`components/hassio/__init__.py:567-576`). Measured: a restart that
  runs never answers — the connection closes — and Core is back after
  some seconds; the App keeps running.

ha-airlock today refuses every service of `hassio` and `backup` and
`homeassistant.restart`/`stop`, in a tool's declaration and in a
script's content alike (`internal/catalog/endpoint.go:140`,
`internal/content/script.go:70-71`). Only R2 always waits for an
approval (`internal/gate/gate.go:357`).

## Decision

1. **R3 goes through Core** as ha-airlock's own user, over the gate's
   confined connection. `hassio_role` stays `default`; no second
   transport. The gate is the boundary — the Supervisor's role would not
   be one, since the Core user reaches it through `supervisor/api`
   anyway. *(owner chose)*
2. **The Never floor grows.** No tool declares the WebSocket commands
   `supervisor/` (prefix: `supervisor/api` is a pass-through of any
   Supervisor endpoint, `components/hassio/const.py:78`), `backup/config` (prefix: holds the encryption key),
   `backup/restore`, `backup/delete`, `backup/can_decrypt_on_download`,
   and `backup/generate` matched exactly (it takes a client password;
   decision 5's command shares its prefix). A restore writes back the
   configuration directory a backup holds, `.storage/auth*` with it, and
   is user and token management by consequence (inferred: the restore
   path is not read). `hassio/` is not on the floor: it holds only the
   update commands (`components/hassio/websocket_api.py:252`, `:290`,
   `:306`, `:321`), which no tool declares and the update ADR decides.
   `CONCEPT.md` §4's Never row names restoring a backup and the backup
   encryption key. *(owner chose)* Beside `call_service`, no tool declares
   a command that does whatever the call holds either: `execute_script`,
   `fire_event`, `render_template`, `subscribe_trigger`, `test_condition`,
   `subscribe_condition` (`components/websocket_api/commands.py:829-1395`
   @cdb49efc161), `conversation/process` and `assist_pipeline/run`.
3. **A rule class per system action**, `system:backup` and
   `system:restart`, with no selector. A rule over it accepts `ask` or
   `deny` only; no match denies.
4. **R3 always waits for an approval**, as R2 does, whatever the rule
   says, and is open to the local profile only. The profile is the one
   the owner gives a client when approving it
   (`internal/oauth/store.go:240-242`); today no code compares it with a
   tier and R2 for a remote client is held by the rules alone
   (`internal/rules/rules.go:142`, `:156-157`). For R3 the gate refuses a
   remote caller in code, before the rules: the first such floor.
5. **`backup_create` (R3)** sends `backup/generate_with_automatic_settings`
   and nothing else. The approval sentence is the server's: a backup with
   the stored settings, which may remove older automatic backups under
   the stored retention, and is reported started, not finished. A busy
   manager and an unconfigured agent are error results.
   **`backup_list` (R0, class `diagnose`)** returns `backup/info` through
   a field allow-list: no password, no free-text agent error beyond the
   redacted result. It holds the newest 100, newest first, with
   `truncated` where there are more.
6. **`core_restart` (R3)** declares the service
   `homeassistant.restart` with no data. The catalogue's service floor is
   split from content's: `content.NeverService` keeps refusing the
   restart in a script; the catalogue refuses what it refuses today
   (`hassio.*`, `backup.*`, `shell_command`, `python_script`, `pyscript`,
   `command_line`, `homeassistant.stop` and every
   `homeassistant.reload_*`, `internal/content/script.go:70-85`) and
   allows exactly
   `homeassistant.restart` to a tool of tier R3. A restart that runs
   closes the connection before it answers and is recorded
   `outcome_unknown` (ADR 0016); the approval sentence says so and that
   every automation and ha-airlock's own connection stop for the
   restart. A refusal over an invalid configuration is an error result.
   No `safe_mode`, no stop.
7. **No journal, no undo.** An R3 action is recorded by its intent and
   its outcome (ADR 0012, ADR 0016). The page says it cannot be undone.
   No tool deletes, downloads, reads or restores a backup.
8. **No tool of this ADR takes an App's slug.** The ADR that adds Apps
   refuses ha-airlock's own slug and `self` in code.
9. **The Supervisor's Unix socket** is used where `SUPERVISOR_SOCKET` is
   set, TCP otherwise; the Supervisor deprecates an App's TCP calls
   (`supervisor/api/middleware/security.py:386-387`, `:416-435`).

## Order of building

PR 0 the socket; PR 1 this ADR; PR 2 the frame (class, approval, profile
floor, Never floor, service floor); PR 3 `backup_list` and
`backup_create`; PR 4 `core_restart`; PR 5 the page and the docs
(plan §4).

## Guards

Plan §5, G1–G10: the Never commands, restart declarable by R3 only, a
script still cannot restart, no R3 call without an approval, a system
rule cannot allow, a remote caller refused, the backup tool sends only
its command, a lost restart answer is unknown, the backup list carries
no password, the socket is used when given. Each with its bite.

## Consequences

- The first R3 tools reach the system with no new permission of the
  App and no new dependency.
- A successful restart is never recorded as success: the record says
  the outcome is unknown, which is what the connection knows.
- The owner configures the backup's agents, password and retention in
  Home Assistant; ha-airlock never sees or shapes them.

## Known weakness

Below the gate there is no Supervisor-side boundary: ha-airlock's Core
user could reach any Supervisor endpoint, and only the static catalogue
and the Never floor keep the tools from it. The `manager` route would not
remove that weakness while the Core user is an administrator.

## Better than others, better than before, the right cut

- **Better than others.** The backup has no argument a model can shape,
  and every call is approved out-of-band and recorded; a pass-through of
  the Supervisor API is refused by code.
- **Better than before.** `CONCEPT.md` §5's "backup before an R3 update"
  becomes possible; the Supervisor's deprecated TCP route is left.
- **The right cut.** Two actions over the existing connection carry the
  whole frame (class, approval, floors, unknown outcome). Apps need a
  target kind, an App read and the own-App floor: their own ADR.

## Measured

Plan §6a, on the test instance before any code: no TCP deprecation
issue on this beta system (read: it is raised only for a local App or on
the dev channel, `supervisor/apps/model.py:300-309`); `backup/config/info` returns
the password; retention removes older automatic backups (control:
retention off removes none); a busy manager and an empty agent list are
refused; a restart closes the connection without an answer (control:
`check_config` answers) and is refused over an invalid configuration.

## Unverified

Read, not run: the socket is bind-mounted into every App whose slug fits
(`supervisor/docker/app.py:478-486`), serves the same routes as TCP
(`supervisor/api/sockets.py:74`, `supervisor/api/__init__.py:1156`),
identifies the App by the socket and reads no token
(`supervisor/api/middleware/security.py:349-360`); the Core WebSocket
proxy still waits for one auth frame and ignores its content
(`supervisor/api/proxy.py:377-381`). Measured in the container: not yet
(the App's image has no shell); PR 0's guard carries the branch. Whether
`internal/hacore` can dial a Unix socket is read when PR 0 is built.

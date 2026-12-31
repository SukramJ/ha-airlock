# ADR 0019 — Apps are started, stopped and updated through Core, never the own App; configuring an App is not built

Status: accepted, 2026-12-07. Continues tier R3 inside the frame of
[ADR 0018](0018-system-actions-go-through-core-and-a-backup-comes-first.md):
an App is started, stopped and restarted by its slug, an App or Core is
updated with a backup first, and three reads go beside them. Configuring
an App, Supervisor updates and OS updates are not built. The owner chose
leaving configuration out (D2), the Never floor (D3) and updates of
third-party Apps (D8) on 2026-12-07; every other decision is decided by
default (recommendation) and listed in `notes/decisions.md`. The plan
with the options, the fact note (F1–F21) and the measurements is
`notes/adr0019-apps-updates-plan.md`, read by Fable at Core
`7cabde12812`, Supervisor `0097bc7` and frontend `b92b7af`. Core paths
are relative to `homeassistant/components/`; ha-airlock lines are of
`4a50962`.

## Context

`CONCEPT.md` §4 puts "start / stop / configure Apps, updates" in R3 and
§5 promises a backup before an R3 update. ADR 0018 decided that R3 goes
through Core as ha-airlock's own user (its decision 1) and left these
actions to this ADR, with one condition: a tool here refuses the own
App's slug and `self` in code (its plan, D8).

Core offers what the slice needs as documented services:

- `hassio.app_start`, `app_stop`, `app_restart` take exactly
  `{app: slug}` and are admin-only (`hassio/services.py:77`, `:97-99`,
  `:211-233`); legacy `addon_*` twins take `{addon: slug}` (`:264-293`).
- `hassio.app_stdin` and `addon_stdin` hand raw bytes to a running
  container's stdin (`hassio/services.py:235-261`, `:294-317`): input to
  a process of the caller's choice.
- The `hassio` integration creates an update entity for Core, the
  Supervisor, the OS on Home Assistant OS (`:74-80`) and every installed
  App (`hassio/update.py:63-90`).
  `update.install` takes an optional `version` and a `backup` flag
  (`update/services.py:95-104`). With `backup` an App's update backs up
  that App alone and then deletes its older update backups beyond the
  retained number (`hassio/backup.py:810-871`); Core's update takes the
  automatic backup when configured, else a manual backup of Core with
  its database, no Apps and no password (`hassio/backup.py:874-896`,
  `:883-894`).
- WebSocket `hassio/update/addon` updates an App by slug,
  `hassio/update/core` updates Core (`{backup}` only, `:286-300`), and `hassio/update/config/update` writes the backup-before-update
  options (`hassio/websocket_api.py:249-355`).
- No route sets an App's options except the `supervisor/api`
  pass-through, already on the Never floor; the frontend uses it
  (`src/data/hassio/addon.ts:189-199`@frontend `b92b7af`), and Core's
  own `set_addon_options` caller is a helper for other integrations
  (`hassio/addon_manager.py:210-212`).

In ha-airlock today, an enabled hassio App switch (disabled by default,
`hassio/switch.py:18-23`) can be turned off by the R1 tool
`switch_turn_off` (`internal/catalog/control.go:384-385`): an App can be
stopped at R1, by a remote client if a rule allows.

## Decision

1. **The route of ADR 0018 holds.** Every tool goes through Core over
   the gate's confined connection; `hassio_role` stays `default`.
2. **Configuring an App is not built.** There is no documented Core
   route beside the pass-through, App options often hold credentials, and
   the alternative (the Supervisor directly under `manager`) breaks
   decision 1. `CONCEPT.md` §4 says so. *(owner chose)*
3. **The Never floor grows.** `CONCEPT.md` §4's Never row names
   `hassio.app_stdin` and `addon_stdin` as code execution (already
   unreachable: the domain `hassio` is refused in content and declared by
   no tool). `neverCommands` gains the prefix `hassio/update/`: it updates
   by slug past the own-App stop of decision 6 and writes the backup
   options; the update goes through `update.install` instead. This
   decides what ADR 0018 decision 2 left to this ADR. `host_reboot`,
   `host_shutdown`, the `backup_*` and `restore_*` services,
   `mount_reload`, the legacy `addon_*` and `update.skip` /
   `clear_skipped` stay undeclarable. *(owner chose)*
4. **The service floor is a table of shapes.** `homeassistant.restart`
   bare; `hassio.app_start`, `app_stop`, `app_restart` with data exactly
   `{app: <decided slug>}` and no target; `update.install` aimed at the
   decided entity with data exactly `{backup: <bool>}`. Each is
   declarable by an R3 tool only, and `confined.Call` checks the shape.
   `content.NeverService` is unchanged.
5. **An App is a subject of its own.** A new target kind `TargetApp`, its
   ID the slug, read from the device registry (identifier
   `("hassio", slug)`, `hassio/entity.py:100-102`, and model
   `SupervisorEntityModel.ADDON`, `hassio/coordinator.py:1122`: the
   identifier alone also matches `core`, `supervisor`, `OS` and `host`,
   `hassio/entity.py:145`, `:174`, `:197`, `:214`). Update entities stay
   `TargetEntity`. Rules reach an App like a dashboard: no selector, a
   rule over all, classes `system:app` and `system:update`, ask or deny
   only.
6. **The own App is refused in `gate.Decide`.** A `TargetApp` whose ID is
   the own slug or `self`, and every App call while the slug is unknown,
   stops with the codes of today's own-App stop
   (`internal/gate/gate.go:814-826`), which already covers the own App's
   update entity. `confined.Call` refuses the own slug or `self` in the
   `app` value as a second line.
7. **Which updates.** `update_install` takes an update entity of the
   `hassio` integration on an App's device or Core's. The Supervisor, the
   OS and every other integration's update entity (HACS, firmware) are
   refused in code: the first replaces the Supervisor under ha-airlock,
   the second installs an OS that takes effect at the next host reboot
   (`hassio/update.py:50-52`; `supervisor/os/manager.py:400-412`@`0097bc7`).
8. **An App from a third-party repository may be updated.** The Never
   row is about installing new code from a new source. The approval names
   the repository and the installed and offered versions. *(owner chose)*
9. **The server sets backup and version.** No tool takes a `version`.
   `backup` is true where the entity offers it, read as a fact and bound
   into the approval, which says that older update backups of the App may
   be deleted.
10. **The answer.** An install whose answer does not come within the
    tool's bound is `outcome_unknown` (ADR 0016), and the result names
    `update_list`; a Core update always takes this path, without the
    `in_progress` read. Whether the tool confirms "started" by reading
    `in_progress` beside the pending call is decided after U5 and the
    measurement of plan §6 M2.
11. **hassio entities are not controlled at R1.** `gate.Decide` stops the
    class Control on an entity of the integration `hassio`: an App is
    started and stopped at R3 only. This tightens existing behaviour.
12. **Reads.** `app_list` (class `diagnose`; *corrected by ADR 0022,
    Open:* class `read`, as declared): slug, name, version,
    repository, update entity, and whether it runs only where the owner
    enabled the running sensor, else "not known". `update_list`: the
    hassio update entities with installed and latest version and
    `in_progress`. `update_release_notes`: the notes, marked as untrusted
    third-party text; Home Assistant is asked for them only once the
    entity is there and the rules allow it, and every other answer is
    `missing`, found by the same reads. No tool reads an App's options.
13. **No journal, no undo** for R3, as ADR 0018 decision 7.

## Order of building

PR 1 this ADR; measurement M1; PR 2 the frame (`TargetApp`, own-App stop,
classes, the service table, the `hassio/update/` floor, decision 11);
PR 3 the three reads; PR 4 `app_start`, `app_stop`, `app_restart`; M2
and M3; PR 5 `update_install`; PR 6 the page and the docs (plan §4).

## Guards

Plan §5, G1–G12: no stdin and no slug-typed update declared, App services
and install declarable by R3 only, a script still cannot start an App,
the own App and `self` refused whatever the rules, nothing runs while
the slug is unknown, an App service carries only the decided slug, an
install carries no version and only the decided entity, the Supervisor,
OS and foreign update entities refused, the own App not updated, a
hassio switch not controlled at R1, a lost install answer is unknown, the
App list carries no options. Each with its bite.

## Consequences

- Apps are started, stopped and updated with no new permission of the
  App and no new dependency; every such call is approved in the sidebar
  page.
- `CONCEPT.md` §5's backup before an update holds for Apps and Core.
- An owner who controlled an App through its switch at R1 loses that
  path; the R3 tools replace it.
- Configuring an App stays in Home Assistant's own UI.

## Known weakness

As ADR 0018: below the gate there is no Supervisor-side boundary. An App
stopped by `app_stop` may be one that ha-airlock or the owner's proxy
needs; the approval names the App, no dependency between Apps is read.

## Better than others, better than before, the right cut

- **Better than others.** No call carries a version or a backup choice
  of the model; the own App, the Supervisor, the OS and foreign update
  entities are refused by code; every call is approved out-of-band. The
  comparison with ha-mcp's App and update tools is unverified: its source
  was not on this machine.
- **Better than before.** No tool could update anything; an App could
  be stopped at R1 through its switch.
- **The right cut.** Everything uses Core's documented services on the
  existing connection. Configuration, which has no such route, and the
  Supervisor and OS updates, which replace what ha-airlock runs on, are
  left out instead of opening a second transport.

## Unverified

Plan §2 U1–U8, not read or not measured: whether Core finishes an install after
the caller's socket closes (decides decision 10), what the socket sees
during a Core update, whether anything below refuses an App updating
itself (if not, decision 6 is the only line), whether `internal/hacore`
can read beside a pending call, whether an App slug can be `core`,
`supervisor`, `OS` or `host`, and whether the entity registry list
carries `unique_id`. M1–M3 (plan §6) measure U2, U3, U7 and U8 on the test instance, each
with its negative control; U1, U4, U5 and U6 have no measurement.

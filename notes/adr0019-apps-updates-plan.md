# Plan: Apps and updates as system actions (ADR 0019)

Fable, 2026-12-07 (saved by the coordinator; the agent ran read-only).
Read at core@`7cabde12812`, supervisor@`0097bc7`,
frontend@`b92b7af`, ha-airlock@`02261ec`. Nothing run or measured.
`../../GitHub-Ext/ha-mcp/` is not on this machine: not read.

## 1. The slice and why

ADR 0019 builds, inside the R3 frame of ADR 0018: `app_start`,
`app_stop`, `app_restart` (by slug), `update_install` (Apps and Core,
backup first), and the R0 reads `app_list`, `update_list`,
`update_release_notes`. Configuring an App, Supervisor and OS updates
are left out (D2, D7).

- **Better than the comparison targets.** The server sets `backup`; no
  call carries a `version`; the own App is refused in code; a HACS or
  firmware update entity is refused in code; every call is approved
  out-of-band. ha-mcp: unverified (not read).
- **Better than before.** `CONCEPT.md` §5 promises "a backup before an R3
  update" and no tool updates anything. Today an App can be stopped at R1
  through an enabled hassio switch (F8); the slice closes that.
- **The right cut.** Everything goes over Core's documented services on
  the existing confined connection: D1 of ADR 0018 holds, no role change,
  no dependency. Configure has no Core route (F6) and would break D1, so
  it is not in the cut. OS and Supervisor updates restart the host or the
  Supervisor under ha-airlock; they wait for the measurements of M3.

## 2. Fact note

Core @`7cabde12812`, `homeassistant/components/`:

- F1. `hassio` registers admin services `app_start`, `app_restart`,
  `app_stop`, data exactly `{app: slug}`, slug `^[-_.A-Za-z0-9]+$`
  (`hassio/services.py:77`, `:97-99`, `:211-233`); legacy `addon_*`
  twins with `{addon: slug}` (`:264-293`). The handler awaits the
  Supervisor and raises `HomeAssistantError` on its error (`:222-229`).
- F2. `app_stdin`/`addon_stdin` hand raw bytes to the container's stdin
  (`services.py:235-261`, `:294-317`; comment `:243-244`); Supervisor:
  `supervisor/api/apps.py:536-543`@`0097bc7`. Input to a running process
  of the caller's choice: code execution.
- F3. Also registered: `host_reboot`, `host_shutdown`
  (`services.py:327-347`), `backup_full`/`backup_partial` with a client
  `password` (`:107-121`, `:356-398`), `restore_full`/`restore_partial`
  (`:400-441`), `mount_reload` (`:451-486`).
- F4. WS `hassio/update/addon` `{addon, backup}` and `hassio/update/core`
  `{backup}`, admin-only (`hassio/websocket_api.py:249-300`); the
  frontend updates an App with the first (`src/data/hassio/addon.ts:262-273`
  @`b92b7af`). `hassio/update/config/info|update` read and write the
  backup-before-update options (`websocket_api.py:303-355`).
- F5. `supervisor/…` WS constants (`hassio/const.py:78-83`); already on
  the floor (F17).
- F6. Configure: Core's only callers of `set_addon_options` are
  `hassio/addon_manager.py:210-212`, a Python helper for other
  integrations' config flows, no API. The frontend sets options through
  `supervisor/api` → `/addons/<slug>/options`
  (`src/data/hassio/addon.ts:189-199`). REST `/api/hassio/` admits no
  options path (`hassio/http.py:52-66`). No route beside the pass-through.
- F7. Update entities of `hassio`: Supervisor and Core always, OS on
  HAOS, one per installed App (`hassio/update.py:63-90`), enabled by
  default (`:45-48`). Features: App INSTALL|BACKUP|RELEASE_NOTES|PROGRESS
  (`:109-114`); OS INSTALL|SPECIFIC_VERSION|BACKUP|RELEASE_NOTES
  (`:250-255`); Supervisor INSTALL|PROGRESS, no backup (`:316-318`);
  Core INSTALL|SPECIFIC_VERSION|BACKUP|PROGRESS (`:429-433`).
- F8. Per App also a switch that starts and stops it, a running
  binary sensor and version sensors, all disabled by default
  (`hassio/switch.py:18-23`, `:67-82`; `binary_sensor.py:38-41`;
  `sensor.py:66-76`). So an App's running state is not readable through
  Core unless the owner enables the binary sensor.
- F9. Entity → slug: unique_id `<slug>_version_latest`, device identifier
  `("hassio", slug)` (`hassio/entity.py:100-102`, `const.py:138`); Core,
  Supervisor, OS: `home_assistant_{core,supervisor,os}_version_latest`,
  identifiers `core`, `supervisor`, `OS` (`entity.py:144-145`,
  `:196-197`, `:213-214`). App devices: model "Home Assistant App",
  `sw_version`, name, manufacturer = repository or URL
  (`hassio/coordinator.py:1114-1132`, `const.py:256`).
- F10. `update.install`: admin-only entity service, `version` optional,
  `backup` default false (`update/services.py:95-104`). Refused: no
  update available, `version` without SPECIFIC_VERSION, `backup` without
  BACKUP, install in progress (`:26-63`). `skip`, `clear_skipped`
  (`:106-117`).
- F11. `update/release_notes` `{entity_id}`: admin-only, needs
  RELEASE_NOTES, returns `{release_notes, messages}`
  (`update/__init__.py:125-174`); an App's notes are its changelog
  (`hassio/update.py:166-182`): third-party text.
- F12. `backup: true`, App: a backup of that App alone to the default
  agent, password of the automatic settings if agents are set, then the
  oldest update backups of that App beyond `add_on_backup_retain_copies`
  (default 1) are **deleted** (`hassio/backup.py:810-871`,
  `const.py:163-169`). Core and OS: the automatic backup if configured
  (ADR 0018 F7–F10 apply), else a full manual one without password
  (`backup.py:874-896`). The Supervisor is then called with
  `backup=False` (`hassio/update_helper.py:35`, `:55-57`, `:75`).
- F13. `call_service` is blocking (`websocket_api/commands.py:366`):
  the answer comes after backup and install. The Supervisor's Core
  update awaits the task unless `background`
  (`supervisor/api/homeassistant.py:177-193`@`0097bc7`); OS and
  Supervisor updates are awaited (`api/os.py:181-186`,
  `api/supervisor.py:248-269`).
- F14. Through Core, `self` is not an App: "Self is not an App"
  (`supervisor/api/apps.py:172-176`@`0097bc7`); F1's pattern admits the
  word.

ha-airlock @`02261ec`:

- F15. Own slug: read at start from `/addons/self/info`
  (`internal/supervisor/supervisor.go:123-140`, `cmd/ha-airlock/serve.go:390`),
  held by `resolve.Registries`; `OwnApp` matches a device identifier
  `("hassio", slug)` (`internal/resolve/resolve.go:472-484`).
- F16. `gate.Decide` stops every non-read on an entity of the own App,
  and every such call while the slug is unknown, after the rules
  (`internal/gate/gate.go:814-826`). It applies to any class, so an
  update entity of the own App is already covered for `TargetEntity`.
- F17. Floors: `neverCommands` incl. `supervisor/`, `neverExact`,
  `systemServices = homeassistant.restart`
  (`internal/catalog/endpoint.go:34-52`); REST `/api/hassio/`
  (`:177-189`); `ValidFor`/`SystemService` (`:196-211`);
  `content.NeverService` refuses the domain `hassio` whole
  (`internal/content/script.go:69-85`). `update.install` is on no floor.
- F18. `confined.Call`: a system service must be `bare`, any other
  service must `aimsAt` the decided entities
  (`internal/gate/confine.go:125-131`, `:274-320`).
- F19. A system class takes ask or deny, and a rule over one must be
  over all (`internal/rules/rules.go:141-143`, `:628-632`); R3 is local
  profile only and always approved (`gate.go:480`, `:1678`).
  `TargetDashboard` is the precedent of a kind no selector reaches
  (`rules.go:257-259`). A target carries `Integration` (`rules.go:293`,
  `resolve.go:247`).
- F20. R1 declares `switch.turn_on`/`turn_off`
  (`internal/catalog/control.go:384-385`): with F8, an enabled App switch
  stops an App at R1, from a remote client if a rule allows.
- F21. A tool's work is bounded at 30 s (`cmd/ha-airlock/serve.go:43`);
  a write left unanswered is `outcome_unknown`
  (`internal/gate/confine.go:250-253`).

Unverified:

- U1. ha-mcp's App and update tools (path missing).
- U2. Whether Core carries an install on after the caller's socket
  closes; only `async_response`'s background task was read
  (`websocket_api/decorators.py:45`).
- U3. What the Supervisor answers to Core for a Core update (Core is
  replaced under the call); read: only F13.
- U4. Whether `hassio/update.py` or the Supervisor refuses the update of
  the App that asks; the Supervisor side of `/store/addons/<slug>/update`
  was not read.
- U5. Whether `internal/hacore` can run a read beside a pending call
  (not read).
- U6. The 10 s default of Core's Supervisor client
  (`hassio/handler.py:84`) may belong to the legacy handler only.
- U7. Whether an App slug can equal `core`, `supervisor`, `OS`, `host`.
- U8. Whether `config/entity_registry/list` carries `unique_id`.

## 3. Decisions

- **D1. Route: keep ADR 0018 D1.** All tools go through Core;
  `hassio_role` stays `default`. Possible for everything in the slice
  (F1, F10). By default.
- **D2. Configure an App.** (a) leave out; (b) `supervisor/api` for one
  path, which is the pass-through on the Never floor; (c) direct
  Supervisor call, `hassio_role: manager`, departs from D1. Recommend
  (a): F6 leaves no documented Core route, options hold secrets, and
  (c) costs a rating point and a second transport for one tool.
  Departure from D1, `CONCEPT.md` §4 names "configure" →
  **owner chose (a), 2026-12-07.**
- **D3. Never floor.** `hassio.app_stdin`, `hassio.addon_stdin` named in
  `CONCEPT.md` §4 as code execution (F2; already refused by domain,
  F17). `neverCommands` gains `hassio/update/` (F4: slug-typed updates
  beside the own-App floor, and a write of the backup options).
  `host_reboot`, `host_shutdown`, `backup_*`, `restore_*`, `mount_reload`,
  the legacy `addon_*` and `update.skip`/`clear_skipped` stay
  undeclarable. Never list → **owner chose both, 2026-12-07.**
- **D4. Service floor.** `systemServices` becomes a table service →
  shape: `homeassistant.restart` bare; `hassio.app_start|app_stop|
  app_restart` with `service_data` exactly `{app: <decided slug>}` and no
  target; `update.install` aimed at the decided entity with
  `service_data` exactly `{backup: bool}`. `update.install` joins the
  catalogue floor, declarable by R3 only. `content.NeverService`
  unchanged. By default.
- **D5. Subjects.** Options: (a) a new kind `TargetApp`, ID the slug,
  resolved from the device registry (F9, model and identifier), for the
  App actions; update entities stay `TargetEntity`; (b) the App's update
  entity as the subject of everything; (c) slug everywhere, entity
  resolved by the server. Recommend (a): the service takes a slug, the
  update service takes an entity, and each uses checks that exist (F16,
  F18). `app_list` gives slug and update entity together. Rules: no
  selector, a rule over all (F19 unchanged), like `TargetDashboard`;
  `integrations: hassio` selectors stay possible later. By default.
- **D6. Own App.** Refused in `gate.Decide`, where every call passes:
  for `TargetApp` the ID equal to the own slug or `self`, and any call
  while the slug is unknown (same stop codes as F16); for update
  entities F16 as it is. Second line in `confined.Call`: an `app` value
  that is the own slug or `self` is refused. The tool's `Named` rejects
  `self` by shape. By default (ADR 0018 D8).
- **D7. Which updates.** `update_install` takes an entity of platform
  `hassio` on an App device or Core's; Supervisor, OS, and every other
  platform (HACS, firmware) are refused in code. Supervisor updates
  itself; an OS update takes effect at the next host reboot
  (`hassio/update.py:50-52`; `supervisor/os/manager.py:400-412`). Both wait for M3. By default.
- **D8. Third-party Apps.** Updating an App the owner installed from a
  third-party repository: (a) allowed, the approval names repository and
  versions; (b) official repositories only. Recommend (a): the Never row
  is about installing, ha-airlock is itself third-party, and the owner
  approves each call. Reading of the Never row → **owner chose (a),
  2026-12-07.**
- **D9. Backup and version.** No `version` argument, ever. `backup` is
  set by the server: true where the entity has BACKUP (F7), read as a
  fact and bound into the approval. The approval text says that older
  update backups of the App may be deleted (F12). By default.
- **D10. The answer.** (a) wait up to the tool timeout, a late answer is
  `outcome_unknown` (ADR 0016), the message names `update_list`;
  (b) confirm "started" by reading `in_progress` beside the pending
  call. Recommend (b) if U5 allows, else (a); a Core update is always
  (a). Decided after U5 and M2. By default.
- **D11. hassio entities at R1.** `gate.Decide` stops class Control on
  an entity of integration `hassio` (F20): an App is started and stopped
  at R3 only. Tightening of existing behaviour; **told to the owner**,
  by default.
- **D12. Reads.** `app_list` (class `diagnose`): slug, name, version,
  repository, update entity, running only where the binary sensor is
  enabled (F8), else "not known". `update_list`: the hassio update
  entities with installed and latest version, `in_progress`.
  `update_release_notes`: F11, marked as untrusted text. No options are
  read anywhere, so no secret can leave. By default.
- **D13. Classes** `system:app`, `system:update`; no journal, no undo
  (ADR 0018 D7). By default.

## 4. PR cut

| PR | Version | Contents | Files / packages |
| --- | --- | --- | --- |
| 1 | — | ADR 0019, `CONCEPT.md` §4, this plan, decisions | docs, notes |
| 2 | 0.61.0-dev | Frame: `TargetApp`, own-slug floor, classes, service table and confine shapes, `hassio/update/` floor, hassio control floor | `internal/rules`, `internal/resolve`, `internal/gate`, `internal/catalog/endpoint.go`, `internal/phrase` |
| 3 | 0.62.0-dev | `app_list`, `update_list`, `update_release_notes` | `internal/catalog/apps.go`, `provisiontest` hassio stand-in, `docs/tools.md` |
| 4 | 0.63.0-dev | `app_start`, `app_stop`, `app_restart` | `internal/catalog/apps.go`, stand-in |
| 5 | 0.64.0-dev | `update_install` (Apps, Core), D10 | `internal/catalog/updates.go`, stand-in that drops the socket |
| 6 | 0.65.0-dev | Page, `docs/system-actions.md`, i18n, `CLAUDE.md` state | `internal/panel`, `web`, `docs` |

## 5. Guards

| Guard | Test, where | Bite |
| --- | --- | --- |
| G1 | `TestNoToolDeclaresStdinOrASlugTypedUpdate`, `internal/catalog` | `hassio/update/` in `neverCommands`; stdin absent from the table |
| G2 | `TestOnlyAnR3ToolDeclaresAnAppServiceOrInstall`, `internal/catalog` | the tier condition of `ValidFor` |
| G3 | `TestAScriptStillCannotStartAnApp`, `internal/content` | `hassio` in `neverDomains` |
| G4 | `TestTheOwnAppAndSelfAreRefusedWhateverTheRules`, `internal/gate` | the `TargetApp` arm of the own-App stop |
| G5 | `TestAnAppCallWithTheSlugUnknownRunsNothing`, `cmd/ha-airlock` | the `ErrAppUnknown` stop for `TargetApp` |
| G6 | `TestAnAppServiceCarriesOnlyTheDecidedSlug`, `internal/gate` | the `{app}` shape check in `confined.Call` |
| G7 | `TestInstallCarriesNoVersionAndOnlyTheDecidedEntity`, `internal/gate` | the `{backup}` shape check |
| G8 | `TestInstallRefusesAnEntityThatIsNotAnAppOrCore`, `internal/catalog` | the platform and device check of D7 |
| G9 | `TestTheOwnAppIsNotUpdated`, `cmd/ha-airlock` | F16 on the update tool's class |
| G10 | `TestAHassioSwitchIsNotControlledAtR1`, `internal/gate` | the integration stop of D11 |
| G11 | `TestAnInstallWhoseAnswerIsLostIsUnknown`, `cmd/ha-airlock` | the unknown mapping |
| G12 | `TestAppListCarriesNoOptions`, `internal/catalog` | the output field allow-list |

## 6. Measurements (test instance)

- **M1** (before PR 2): the registries' entries of an App, Core,
  Supervisor, OS: identifiers, model, `unique_id` (U7, U8). Control: a
  non-hassio update entity carries neither.
- **M2** (before PR 5): `update.install` on an App with an update,
  `backup: true`: answer time, the backup made, an older one deleted
  with retain copies 1; the socket closed at 30 s, then whether the
  install finishes (U2). Control: an App without an update answers
  `no_update_available` at once and nothing changes.
- **M3**: `update.install` on Core: what the socket sees (U3), state
  after. Control: `hassio.app_restart` of an App answers normally.
  Supervisor and OS only observed in the UI, not sent.
- **M4** (PR 4): `hassio.app_stop`/`app_start`/`app_restart` on a test
  App: answer, time, state. Control: an unknown slug gives Core's error;
  `self` gives "Self is not an App" (F14).
- **M5** (PR 5): `update.install` on ha-airlock's own update entity is
  refused by the gate and nothing reaches Core (audit and Core log).
  Control: the same call on another App reaches Core.
- **M6** (PR 2): an enabled App switch, `switch.turn_off`: stopped
  with D11. Control: 0.60.0-dev stops the App.

## 6a. Measured (2026-12-07, test instance, App 0.60.0-dev)

- **M1** (`config/device_registry/list`, `config/entity_registry/list`,
  admin token, read only). Devices with a `hassio` identifier: `core`,
  `supervisor`, `host`, `OS` with models "Home Assistant Core",
  "… Supervisor", "… Host", "… Operating System"; every App with its
  slug as identifier and model "Home Assistant App", manufacturer the
  repository's name ("Official apps", "Home Assistant Community Apps",
  "go-fabric-server Add-ons", "ha-airlock"). The entity registry list
  carries `unique_id` (U8 closed). Update entities of platform `hassio`:
  one each for Core, Supervisor, OS and every App, unique_id
  `<slug>_version_latest` and `home_assistant_{core,supervisor,os}_version_latest`;
  the `host` device has none; ha-airlock's own is
  `update.ha_airlock_update` on `("hassio", "816cd011_ha_airlock")`.
  **Control:** the update entities of platforms `mqtt` and `demo` carry
  neither a `hassio` identifier nor the App model, so the D5/D7 check
  (identifier and model) separates them. U7 (an App slug equal to
  `core`, `supervisor`, `OS`, `host`) is not measurable here: no such App
  exists; the model check of D5 makes the answer irrelevant.

## 6b. Measured (2026-12-07, test instance)

- **M6** (`.measure/m10`, OAuth client of profile local, rule `m6-samba`:
  `switch.samba_share` class control allow; the switch enabled for the
  measurement and disabled again, rules restored, hash `c4cf9cb8…`).
  **Control**, App 0.60.0-dev: `switch_turn_off` on `switch.samba_share`
  answered `called switch.turn_off`, audit seq 188/189 `allow`, and the
  Supervisor reported `core_samba` `stopped` (started again by hand).
  **Measured**, App 0.61.0-dev (store reload, update; `network` kept):
  the same call answered "ha-airlock starts and stops an App only as a
  system action, never by controlling one of its entities", audit seq 191
  decision `hassio_entity`, result "refused: switch.samba_share belongs
  to the hassio integration, which starts and stops Apps", 23 ms, and
  `core_samba` stayed `started`. D11 holds on a real Home Assistant.

## 6c. Measured (2026-12-07, test instance)

- **M4, direct** (`.measure/ws` with the admin token, Samba
  `core_samba`, state read through `supervisor/api`
  `/addons/core_samba/info` before and after each call):
  `hassio.app_stop` answered `{"context":…}` after 3.9 s, state
  `started` → `stopped`; `app_start` after 3.8 s → `started`;
  `app_restart` after 7.9 s → `started`. Every answer came after the
  Supervisor was done, well inside the tool's 30 s. **Control:**
  `app_start` on `nowhere_app` answered `home_assistant_error` "Failed to
  start app nowhere_app: App nowhere_app does not exist"; `app_stop` on
  `self` answered "Failed to stop app self: Self is not an App" (F14
  confirmed on a real Supervisor). Neither changed Samba.
- **M4, through ha-airlock 0.63.0-dev** (store reload, update; `network`
  kept; `.measure/m10`, client of profile local, rule `m4-apps`
  `system:app` ask over all, rules restored afterwards, hash
  `c4cf9cb8…`). Each call parked, the approval named "Samba share" beside
  `core_samba` with the server's sentence; once approved: `app_restart`
  7.8 s (audit seq 224/225, intent then `ok`), `app_stop` 4.5 s → Samba
  `stopped` (229/230), `app_start` 3.9 s → `started` (233/234); result
  `{"app":"core_samba","done":…}`. **Controls:** denied on the page, the
  repeat was refused and Samba stayed `started` (204/205); own slug
  refused `own_app` without an approval (210); `self` refused
  `invalid_arguments` (211); `nowhere_app` refused `unresolved` (212). An
  approval not used in 2 min expired, not run (226). The page shows an
  App's state line as "state unknown": PR 6.

## 6d. Measured (2026-12-08, test instance, direct with the admin token)

- **M2** (`update.go_fabric_server_update`, 0.5.0 → 0.12.0, features 29,
  `add_on_backup_retain_copies` 1): `call_service update.install`
  `{backup: true}`, the client's socket closed 3 s after sending.
  `in_progress` true at +4 s, `update_percentage` 70 at +8 s, installed
  0.12.0 and state off by +15 s. A backup "go-fabric-server 0.5.0",
  partial, the App alone, at the moment of the call. **U2 closed:** Core
  carries the install on after the caller's socket is gone. Negative
  control: had Core cancelled, the installed version would have stayed
  0.5.0 with `in_progress` false. The deletion of an older update backup
  (F12) is **not measured**: the App had no earlier update backup;
  measurable at the second update of ha-airlock on the test instance
  (each with `backup: true`).
- **M2 control:** `update.samba_share_update` and Core's entity without
  an update answered `home_assistant_error` "No update available for …"
  in 20-40 ms; nothing changed.
- **Mishap, OS** (meant as a control, not in the plan): the OS entity,
  installed 19.0.dev20261022, latest 18.5.rc1, state **off**, was
  installed by `update.install {backup: true}` in 24.8 s: Core checks
  only installed != latest (update/services.py:24-33 @7cabde12812). A
  backup "Home Assistant Core 2026.12.0" was made and slot A got 18.5.rc1
  pending. Undone: `/os/boot-slot {boot_slot: B}` rebooted the host into
  19.0.dev20261022, `version_pending` null. It is why the tool takes only
  state `on` (decisions 2026-12-08).
- **M3** (Core): `update.install {backup: false, version: 2026.11.0}`:
  the socket was closed by Core with `close 1000 (normal)` after 59 s,
  no answer and no error code; Core came back as 2026.11.0. Then the
  tool's own call, `{backup: true}` and no version: closed 1000 after
  52 s, Core came back as 2026.12.1 (`in_progress` true for a moment
  after the start, then false). **U3 closed:** the socket sees a close,
  never an answer; through `hacore` that is a sent call without an
  answer, so `outcome_unknown`. The backup before it was "Home Assistant
  Core 2026.11.0", **partial** (`homeassistant` true, folder `ssl`, no
  Apps), 200 MB; no automatic backup is configured there. F12 corrected
  by Fable: without automatic settings Core requests a manual backup of
  Home Assistant with its database, no Apps, no folders, no password
  (hassio/backup.py:885-894); the writer adds `ssl` and sends it as
  partial (:310-312, :374-375). No older backup was removed.
- **Fable read of PR 5** (2026-12-08): medium taken as wording — the
  approved "to X" is Core's cached latest (coordinator 5 min Core, 15 min
  Apps), the Supervisor installs its own latest (update_helper.py:35,
  :55-57); App updates cannot be pinned, so the sentence says "its
  latest version, X as Home Assistant last read it". Pinning Core's
  version (SPECIFIC_VERSION) is open for later. Lows taken: the state
  "on" comment corrected (incomparable versions); the facts are redacted
  in the audit record. Unverified: device spoofing by another
  integration (platform is checked), whether the Supervisor pushes Core
  a refresh.
- **M5** (2026-12-08, through ha-airlock 0.64.0-dev; the App updated
  from 0.63.0-dev by `update.install {backup: true}` with the admin
  token, 44 s, `network` kept; `.measure/m10`, client of profile local,
  rule `m5-updates` `system:update` ask over all, rules restored
  afterwards, hash `c4cf9cb8…`). `update_install` on
  `update.ha_airlock_update`: refused "ha-airlock does not control or
  change its own App", audit seq 238 decision `own_app`, no facts read,
  no intent, nothing waiting; the entity stayed 0.64.0-dev, not in
  progress. **Control:** the same call on `update.samba_share_update`
  passed the rules (seq 239 `ask`), the gate read its facts and refused
  it as "no update available" (state off): a different stop, after the
  point where the own App is stopped. No App with an update was left on
  the test instance, so an install reaching Core through ha-airlock is
  **not measured** here; the served test carries it. Also refused before
  any approval: Supervisor (240), OS (241), `update.demo_add_on`
  (platform demo, 242), `update.nowhere_update` (`unresolved`, 243).
  The update of ha-airlock made the backup of its first update; the
  deletion of an older one (F12) is measurable at the next.

## 7. Risks and unverified

- U2 decides D10: if Core cancels an install when the socket closes,
  the tool must hold the connection (a longer bound for this tool) and
  PR 5 grows.
- U4: if nothing below refuses a self-update, D6 is the only line; G4,
  G9 and M5 carry it.
- D1 leaves no Supervisor-side boundary under the gate (as ADR 0018).
- A Core update with `backup` may delete older automatic backups
  (ADR 0018 U1, measured there).
- Release notes and App names are third-party text: marked as
  untrusted, never in an approval sentence beyond the registry name.
- F8: `app_list` cannot say whether an App runs unless the owner enables
  the binary sensor; the tool says "not known", never guesses.
- An App stopped by `app_stop` may be one ha-airlock needs (an MQTT
  broker, a proxy in front of it): the approval names the App; no
  dependency is read.
- ha-mcp not read (U1): the comparison in §1 is open until the path
  exists.

## 8. Fable's read of ADR 0019 (2026-12-07)

Nine corrections taken into the ADR: citations F1, F2, F16 moved
(above), D7's OS update leaves a pending reboot, `hassio/update/core`
takes no slug, the OS entity only on Home Assistant OS, Core's manual
backup when none is configured, `TargetApp` needs the App model beside
the identifier, the Unverified section's scope, ha-airlock pin
`4a50962` (lines identical to `02261ec`).

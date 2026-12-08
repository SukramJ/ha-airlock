# Plan: R4 Files / YAML — read below Home Assistant's configuration, write nothing (ADR 0020, proposed)

Fable, 2026-12-08 (the agent ran read-only; saved by the coordinator).
Read at core@`7cabde12812`, supervisor@`0097bc7`, frontend@`b92b7af`, ha-airlock@`99445d3`. Nothing run or measured.
`../../GitHub-Ext/ha-mcp/` is not on this machine: not read. The File editor and Studio Code Server Apps' sources are not on this machine: not read. `annotatedyaml` (Core's YAML loader library) is outside the three repositories: not read.

## 0. Verdict first

**R4 should not be built in the shape `CONCEPT.md` §4 states.** "Write below `/config` behind a path allowlist, approval with diff and config check" cannot be reconciled with the Never list:

- Every file Core loads as configuration can declare code execution or credentials (F9–F13). A path allowlist cannot separate them: `configuration.yaml` and any package file can hold `shell_command:`, `command_line:`, an `auth_providers` entry of type `command_line` or `trusted_networks`, `frontend: extra_module_url`, `panel_custom`, and automations and scripts in YAML that pass no check of ADR 0008.
- ADR 0008's rule is "what the server cannot read is refused". For open YAML that means the schema of every integration, the `!include` graph and Core's custom tags. No such reader exists here, and the module has no YAML parser at all (`go.mod:5-8`).
- An approval with a diff is not a way around the Never list (`CLAUDE.md`: "not policy-configurable").
- Core has no check of a file that is not in place (F6): write, then check, then revert leaves a window in which unchecked YAML is live on disk.
- A written file has no effect until a reload, and every `homeassistant.reload_*` is on the service floor (F17).

**The better cut:** R4 = **reads** of YAML configuration through a **read-only** mount, behind a fixed floor in code, plus the config check that `CONCEPT.md` §4 already lists under R0 and no tool performs yet. Writing stays with the documented APIs of R2. If a file write is ever wanted, it takes the form of ADR 0017: one file ha-airlock owns, in a shape whose every key the server writes, one ADR per domain. The owner decides (D1): this changes the "Write scope" decision of 2026-11-12 (`CONCEPT.md:42`).

## 1. The slice and why

Built, if D1 is taken as recommended: tools `config_file_list`, `config_file_read` (tier R4, local profile only) and `config_check` (R0); a package that is the only opener of the mount; a rule class `files`; a YAML redaction; optionally an AppArmor profile as a second boundary (D4).

- **Better than the comparison targets.**
  - ha-mcp: unverified (not read; `CONCEPT.md:212-213` records only that `tools_filesystem.py` exists).
  - Home Assistant's File editor and Studio Code Server Apps are the owner's alternative for writing. That they map the configuration read-write and show no diff, approval or audit: unverified (sources not here).
  - ha-airlock here: the kernel refuses a write (read-only mount, F2); `secrets.yaml` and `.storage/` are refused in code whatever the rules say; every read is decided, redacted and audited with the hash of what left.
- **Better than before.** Today a YAML-configured sensor, package or `!include` layout cannot be diagnosed: Core has no API that reads a configuration file (F4). The config check named in `CONCEPT.md` §4 R0 is not in the catalogue (grep over `internal/`, `cmd/`: no `check_config`).
- **The right cut.** One new package holds the one new transport. No tool gets a path API beyond it. No write path exists that the Never list would have to be defended on. The existing mount `addon_config:ro` is untouched.

## 2. Fact note

Supervisor @`0097bc7`:

- F1. Map types: `data`, `config`, `ssl`, `local_apps`, `backup`, `share`, `media`, `homeassistant_config`, `all_app_configs`, `app_config`, and the legacy `addons`, `all_addon_configs`, `addon_config` (`supervisor/apps/const.py:26-43`).
  - String form `type[:rw|ro]`, read-only unless `rw` (`apps/validate.py:139-141`, `:394-400`).
  - Dict form `{type, read_only (default true), path}` (`validate.py:502-510`).
  - There is no sub-path or file filter: a map is the whole folder.
- F2. `homeassistant_config` bind-mounts Core's whole configuration folder at `/homeassistant`, or at `path`, with the map's `read_only` (`supervisor/docker/app.py:519-530`, `docker/const.py:204`).
  - The deprecated `config` mounts the same folder at `/config` and makes `app_config`, `addon_config` and `homeassistant_config` ignored (`docker/app.py:489-498`, `validate.py:407-432`).
  - The App's own folder (`addon_config`/`app_config`) is at `/config` (`docker/app.py:500-516`, `const.py:205`).
  - So inside the App `/config` is not Home Assistant's configuration; `/homeassistant` is.
- F3. The security rating reads AppArmor, Ingress, signing, privileges, the role, host network, PID and UTS, Docker and full access (`supervisor/apps/utils.py:26-97`). It does not read `map`: a mount costs no rating point.
  - A custom AppArmor profile gives +1 (`utils.py:35-38`). It is `apparmor.txt` beside `config.yaml` (`apps/model.py:743-745`), installed by `install_apparmor` (`apps/app.py:1484-1494`); the state is `profile` once it exists (`model.py:463-469`).
- F5. `POST /core/check` runs `python3 -m homeassistant -c /config --script check_config` inside the Core container and fails with the log (`supervisor/homeassistant/core.py:870-900`, `api/homeassistant.py:231-236`, `api/__init__.py:687`).
  - The default role reaches only `/.+/info`; `/core/.+` needs the role `homeassistant` (`api/middleware/security.py:124-135`). It is not reachable with ha-airlock's role, and ADR 0018 D1 sends everything through Core.

ha-airlock @`99445d3`:

- F0. `config.yaml:34-35` maps `addon_config:ro` only. ha-airlock has no access to Core's configuration folder today. The repository has no `apparmor.txt`.

Core @`7cabde12812`, `homeassistant/`:

- F4. No generic file API.
  - `file.read_file` is an admin service, response only. It takes `file_name` and `file_encoding` (`json` or `yaml`), refuses a path outside `allowlist_external_dirs`, parses the file with `yaml.safe_load` and returns data, not text (`components/file/services.py:31-96`).
  - The allowlist is `www`, the media directories and what the owner adds (`core_config.py:443-445`; check at `:656-680`). The configuration folder is not in it.
  - The `file` notify platform appends to one configured path (`components/file/notify.py:46-65`).
  - The `config` integration writes only `automations.yaml`, `scripts.yaml`, `scenes.yaml`, through its typed views and atomically (`components/config/view.py:104-163`, `:258-263`; names at `config.py:45-47`). R2 already uses these.
- F6. The check: `POST /api/config/core/check_config`, admin, returns `{result: "valid"|"invalid", errors, warnings}` as strings or null (`components/config/core.py:26-47`). The frontend sends it without a body (`src/data/core.ts:19-23`, `:39-40` @`b92b7af`).
  - `async_check_ha_config_file(hass)` takes no path. It loads `configuration.yaml` from the configuration folder with the secrets, merges packages, and validates each domain with the integration's schema or config platform (`helpers/check_config.py:84-91`, `:150-175`, `:196-225`).
  - It gets each integration **with requirements** and imports its component (`check_config.py:132-148`, `:201`). A check can therefore install packages and imports whatever `custom_components/` holds for a domain named in the YAML (`loader.py:359-378`).
  - There is no staged check.
- F7. The service `homeassistant.check_config` is admin-only and shares a handler with `restart` (`components/homeassistant/services.py:372-380`). On errors it logs, creates a persistent notification and raises; a restart is refused over an invalid configuration (`services.py:154-177`). It returns nothing on success, so REST is the caller to copy.
- F8. Reloads.
  - `reload_core_config` re-reads the YAML and processes only the `homeassistant:` section; "auth only processed during startup" (`services.py:211-225`).
  - `reload_all` first runs the check, then calls every domain's `reload` service except `notify`, plus `reload_core_config`, `frontend.reload_themes` and `reload_custom_templates` (`services.py:292-331`).
  - A domain without a `reload` service takes a YAML change only at restart.
  - That Core has no file watcher: unverified (not searched).
- F9. Code execution reachable from YAML alone:
  - `shell_command` and `command_line` spawn processes (`components/command_line/utils.py:193-200`; `shell_command` per ADR 0008's citation `components/shell_command/services.py:74`, not re-read here).
  - `homeassistant: auth_providers` accepts a `command_line` provider that executes a configured command at login (`core_config.py:288`; `auth/providers/command_line.py:22`, `:73-74`).
  - `python_script` loads the folder `python_scripts/` (`components/python_script/__init__.py:25-31`).
  - `pyscript` is a custom integration: not in Core, unverified.
- F10. Code in every viewer's browser:
  - `frontend: extra_module_url` and `extra_js_url_es5` (`components/frontend/__init__.py:55-56`, `:99-102`);
  - `panel_custom` `js_url`/`module_url` (`components/panel_custom/__init__.py:20-23`);
  - `www/` is served as `/local` (`frontend/__init__.py:452-454`);
  - `lovelace: resources` in YAML mode and `ui-lovelace.yaml` (`components/lovelace/__init__.py:101`, `:122-131`; `const.py:32`).
  - All of this is ADR 0017's Never row.
- F11. Credentials and access control in YAML: `auth_providers` (`trusted_networks.py` exists in `auth/providers/`), `auth_mfa_modules`, `allowlist_external_dirs` and `allowlist_external_urls` (`core_config.py:278-305`), `packages` (`:287`), which merge any domain from any file (`check_config.py:172-175`).
- F12. Acting configuration in YAML: the default configuration includes `automations.yaml`, `scripts.yaml`, `scenes.yaml` (`config.py:54-64`). Core writes these three files itself (F4), so a second writer races Core's atomic replace.
- F13. `.storage/`: a `Store` keeps its data in memory and writes it out later (`helpers/storage.py:335`, `:408-420`, `:533-545`). A file changed under a running Core is overwritten by the next save. That every registry loads once at start: unverified beyond `Store`.
- F14. `secrets.yaml` is created beside `configuration.yaml` (`config.py:167-168`, `:182`). Loading passes a `Secrets` object over the configuration folder (`config.py:212-220`, `check_config.py:156-160`).
  - A raw read of a file returns the text `!secret name`, never the value; resolution happens in the loader (`util/yaml/loader.py:80-85`, delegating to `annotatedyaml`).
  - That a `secrets.yaml` in a sub-folder is also read, and the full tag list (`!include`, `!include_dir_*`, `!env_var`, `!input`): unverified (`annotatedyaml` not read).

ha-airlock @`99445d3`:

- F15. Tier `R4` is declared (`internal/catalog/catalog.go:37`). The gate runs R0–R3 only, anything else is `undeclared_action` (`internal/gate/gate.go:471`). R3 is local profile only, before the rules (`gate.go:480`).
- F16. Classes: `read`, `diagnose`, `control`, `configure:<kind>`, `system:<kind>` (`internal/rules/rules.go:63-121`). Reads take allow or deny, never ask (`:138-156`). `TargetDashboard` and `TargetApp` are kinds no selector reaches (`:263-268`).
- F17. Floors: `neverDomains`, and `NeverService` including every `homeassistant.reload_*` (`internal/content/script.go:72-88`); `neverCommands` (`internal/catalog/endpoint.go:38-42`). An endpoint is a command, a service or a REST path (`endpoint.go:196-215`). There is no file kind.
- F18. Redaction is by key name for JSON and by shape for strings (`internal/redact/redact.go:28-32`, `:36-48`, `:51`, `:69`).
  - The string pattern catches `password|passwd|secret|token|api_key|access_key|psk|network_key` followed by `:` or `=` (`:47`).
  - It does not catch `latitude:`/`longitude:` in text, a YAML block scalar under a sensitive key, or keys such as `code`, `pin`, `username`.
- F19. A difference is bounded at 64 KiB for both states together, refused, not cut (`internal/approval/approval.go:106-108`). The page lays a difference out field by field from JSON (`internal/panel/changes.go:91-94`). A journal entry's `Before`/`After` are JSON (`internal/changes/changes.go:100-103`). An undo reports what differs (`panel/changes.go:40`).
- F20. `internal/content` reads JSON only and refuses what it cannot read (`internal/content/content.go:4-12`). ADR 0008 rests on Core checking nothing when what was written runs (`docs/adr/0008-…md:31-58`).

Unverified:

- U1. ha-mcp's file tools.
- U2. The File editor and Studio Code Server Apps' `map` and behaviour.
- U3. `annotatedyaml`: tags, the secrets lookup upward through folders.
  **Read 2026-12-08 (Fable, annotatedyaml 1.0.2, measured in a scratch
  folder):** only `secrets.yaml` is opened (`const.py:3`, `loader.py:77`),
  upward from the tagged file's folder to the root, first definition wins
  (`loader.py:51-71`, `:360`); the stop is lexical (`:58`). `secrets.yaml`
  is loaded with the full loader (`:82`): `!include` inside it serves
  secrets from a file of any name (measured, with control). Tags:
  `!include`, four `!include_dir_*` (skip dot names and the basename
  `secrets.yaml`), `!env_var` (value of the environment; a default is in
  the raw text), `!secret`, `!input` (`:369-379`). Taken in ADR 0021.
- U4. Whether AppArmor `deny` rules on `/homeassistant/secrets.yaml` and `/homeassistant/.storage/**` mediate a bind mount as the path is seen in the container.
- U5. Go's `os.Root` behaviour for a symlink that stays inside the root (standard library documentation, not read here).
- U6. Whether the owner sees a changed `map` anywhere in the UI at update.
- U7. Whether `errors` of the check quote configuration values.
- U8. Whether Core watches files (F8).
- U9. The Supervisor developer documentation of `map` (only the source was read).

## 3. Decisions

Decided 2026-12-08: D1 (a) and D2 by the owner; D3–D13 by default (recommendation). `notes/decisions.md`.

- **D1. The cut.**
  - (a) Reads and the config check now; no file write is built; `CONCEPT.md` §4's R4 row becomes "Read YAML below Home Assistant's configuration behind a fixed floor; writing is not built (ADR 0020)", and §5's "snapshot before every R2 / R4 write" loses "/ R4".
  - (b) As (a), plus later writes to one file ha-airlock owns, in shapes the server writes, each domain under its own ADR.
  - (c) The shape of `CONCEPT.md`.
  - Recommend (a), with (b) recorded as the only form a write may later take. Why it is the best architecture: section 0. (c) needs the Never list reopened. Home Assistant is moving configuration out of YAML into config entries, so the need to write shrinks while reads keep their diagnostic value.
  - Changes the owner's write scope of 2026-11-12 → **to the owner.**
  - If the owner chooses (c) against this: section 7a sketches what it needs, so the answer is on record.
- **D2. The floor for files (Never list).** Refused whatever the rules say, for reads:
  - any file named `secrets.yaml` at any depth;
  - `.storage/` whole. It holds `auth*`, and also config entries with every integration's tokens; the registries are read through the API anyway;
  - every path with a component starting with `.` (`.cloud`, `.git`, `.ssh`, `.HA_VERSION`);
  - `custom_components/`, `python_scripts/`, `pyscript/`, `www/`, `deps/`, `tts/`, `image/`, `backups/`;
  - everything not matching the positive list of D7.
  - This extends the Never row (`.storage/auth*` becomes `.storage/`) → **to the owner**, recommendation: take all.
- **D3. Route.** `map: homeassistant_config:ro` beside `addon_config:ro`; target `/homeassistant` (F2).
  - Alternative: Core's `file.read_file` (F4). It needs the owner to put the configuration folder into `allowlist_external_dirs`, which opens it to every integration that takes a path, and it returns parsed data without comments or tags. Worse.
  - "Only documented APIs": the map type is the Supervisor's declared App interface (F1; its documentation U9), and the YAML files are Home Assistant's user-facing format. `.storage`'s format is internal and is on the floor. It needs an ADR as a third transport beside Core and the Supervisor: ADR 0020.
  - `:ro` makes "no write" a property of the container, not of the code.
  - By default if D1 is (a); **told to the owner** (the App can then read the folder).
- **D4. A second boundary: AppArmor.**
  - (a) Ship `apparmor.txt` that denies `secrets.yaml` and `.storage/**` under `/homeassistant` to the process;
  - (b) the code floor alone.
  - Recommend (a) if M6 shows it works: a boundary below the gate that a path bug cannot cross, and +1 rating (F3). It is its own PR, last, and is dropped without loss if M6 fails. By default.
- **D5. Confinement.** A new package `internal/hafiles` is the only code that opens the mount.
  - It holds one `os.Root`, the floor of D2, the limits of D8, and returns bytes or a refusal.
  - The catalogue gains an endpoint kind `File` (read only; no write mode exists to declare).
  - The gate hands a tool a confined file handle only if it declared one; without the mount attached every file tool refuses (fail closed).
  - By default.
- **D6. Rules.** A new class `files`, effects allow or deny (a read is never parked, F16), decided over all like `diagnose`: content is free text no rule can filter.
  - No path selector in the rule format now. The floor and the positive list are code; a selector can be added later without breaking stored rules, the reverse cannot.
  - Local profile only, as a floor before the rules (F15 extended to R4), as §4 says "remote blocked".
  - The own App needs no arm: nothing of ha-airlock lies under `/homeassistant` except its user's tokens in `.storage/auth` (floor).
  - By default.
- **D7. What is readable.** Regular files `*.yaml` anywhere below the root that pass D2, and `custom_templates/*.jinja`.
  - No `.json`, no logs (the log has its tool), no database.
  - `automations.yaml`, `scripts.yaml`, `scenes.yaml` are readable: comments and hand-written items the API does not show.
  - By default.
- **D8. Limits and shape.**
  - Every path component is checked without following links: a symlink anywhere is refused, and so is a file with more than one hard link (a link to `secrets.yaml` under another name).
  - Regular files only; valid UTF-8 without NUL; at most 256 KiB, larger is refused with its size. `config_file_read` takes `from_line` and `lines` so a long file is read in parts, never cut silently.
  - The path argument is relative, slash-separated, no `..`, no empty segment.
  - By default.
- **D9. Redaction.** `redact.YAML`, a line scanner without a parser.
  - A value under a sensitive key is replaced.
  - `!secret <name>` is kept: it is a reference, and the diagnosis needs it.
  - Where the value is empty or a block scalar, the deeper-indented lines that follow are replaced.
  - `redact.String` runs on every other line.
  - Keys added for files: `latitude`, `longitude`, `elevation`, `code`, `pin`, `username`, `auth`, `key`. Wider than for JSON, because a file holds what the owner typed.
  - No YAML dependency is taken: redaction by key name does not need a tree, and a parser without Home Assistant's tags would refuse real files.
  - Results are marked as untrusted text. By default.
- **D10. `config_check`.** R0, class `diagnose`, `POST /api/config/core/check_config` without a body (F6), result and both strings passed through `redact.String`.
  - It is a POST that can install requirements and imports integrations (F6): the same effect as the button in Home Assistant's developer tools.
  - Stated in the tool's description and in the ADR; rate-limited as every call. By default, **told to the owner**.
- **D11. Audit.** The record holds the path, the byte count, the SHA-256 of the bytes read and the number of redactions, never the content. A listing's record holds the folder. By default.
- **D12. Journal and undo.** Nothing is written, so nothing is recorded in `internal/changes`. By default (follows D1).
- **D13. The list.** `config_file_list` takes one folder and returns names, sizes and modification times of what D2 and D7 admit, plus the count of entries hidden by the floor without their names. No recursion beyond one level per call. By default.

## 4. PR cut

| PR | Version | Contents | Files / packages |
| --- | --- | --- | --- |
| 1 | — | ADR 0020, `CONCEPT.md` §3 write scope, §4 R4 and Never rows, §5 reversibility; this plan; `notes/decisions.md` | docs, notes |
| 2 | 0.66.0-dev | Frame: `map`, `internal/hafiles` (root, floor, limits), endpoint kind `File`, tier R4 in the gate with the local floor, class `files`, `redact.YAML`, composition root, start-up line when the mount is missing | `config.yaml`, `internal/hafiles`, `internal/catalog/endpoint.go`, `internal/gate`, `internal/rules`, `internal/redact`, `cmd/ha-airlock` |
| 3 | 0.67.0-dev | `config_file_list`, `config_file_read`, `docs/tools.md`, `docs/files.md` | `internal/catalog/files.go`, docs |
| 4 | 0.68.0-dev | `config_check` | `internal/catalog`, `provisiontest` stand-in |
| 5 | 0.69.0-dev | Page: class `files` in the rule editor, i18n, the audit view of a file read; `CLAUDE.md` state; `README`/`SECURITY.md` on what the App can read | `internal/panel`, `web`, docs |
| 6 | 0.70.0-dev | `apparmor.txt` (D4), only after M6 | repository root, `config.yaml` |

## 5. Guards

| Guard | Test, where | Bite |
| --- | --- | --- |
| G1 | `TestSecretsStorageAndCodeFoldersAreRefusedWhateverTheRules`, `internal/hafiles` | the floor check before the open |
| G2 | `TestAPathThatLeavesTheMountIsRefused` (`..`, absolute, symlink out), `internal/hafiles` | opening through the root instead of a joined path |
| G3 | `TestALinkToSecretsUnderAnotherNameIsRefused` (symlink inside, hard link), `internal/hafiles` | the link-count and no-follow check |
| G4 | `TestOnlyHafilesOpensHomeAssistantsFolder`, `internal/repoguard` | the single allowed importer of the root and its path constant |
| G5 | `TestTheAppMapsHomeAssistantsConfigurationReadOnly`, `internal/repoguard` | `:ro` in `config.yaml` |
| G6 | `TestNoEndpointDeclaresAFileWrite`, `internal/catalog` | the `File` arm of `Valid` |
| G7 | `TestAFileToolWithoutTheMountRefuses`, `cmd/ha-airlock` | the fail-closed refusal of an unattached handle |
| G8 | `TestAFileReadIsClosedToARemoteClientWhateverTheRules`, `internal/gate` | the R4 profile floor |
| G9 | `TestServedFileReadIsDecidedRedactedAndAudited`, `cmd/ha-airlock` (through the real constructor: no rule denies; a password line leaves redacted; the record holds a hash, no content) | the redaction call in the file tool's path |
| G10 | `TestYAMLRedactionRemovesAValueAndItsBlockAndKeepsASecretReference`, `internal/redact` | the block-scalar arm |
| G11 | `TestALargeOrBinaryFileIsRefusedNotCut`, `internal/hafiles` | the size and UTF-8 check |
| G12 | `TestConfigCheckResultIsRedacted`, `cmd/ha-airlock` | `redact.String` on `errors` |

The existing `TestServedToolsSendHomeAssistantOnlyWhatTheyDeclare` must cover the POST of `config_check`. Its file twin, a tool that reads a file it did not declare is refused, is part of G7's file.

## 6. Measurements (test instance, free to use)

- **M1** (before PR 2): a build with `homeassistant_config:ro`. Inside the container `/homeassistant` lists Core's folder, and a write fails with a read-only error. Control: the same write to `/data` succeeds. Also the owner and mode of `secrets.yaml` and `.storage/auth` as the App's process sees them.
- **M2**: the map takes effect only after a version bump (the comment at `config.yaml:3-6`); what the UI shows the owner about the new mount (U6). Control: a rebuild without a bump has no `/homeassistant`.
- **M3** (PR 2): `os.Root` with a symlink pointing outside (refused) and one staying inside (U5); a hard link to `secrets.yaml`. Control: a plain file opens.
- **M4** (PR 4): `check_config` on the valid configuration: answer and time. With a broken line that carries a password: `invalid`, and whether `errors` quotes the value (U7). With a not yet loaded integration that has requirements: whether an install shows in Core's log (F6). Control: the valid run shows no install.
- **M5** (PR 3): `config_file_read` through ha-airlock on a seeded file with an inline password, a block scalar under `token:`, `!secret x`, and coordinates. Control: the same file read with the admin shell shows the values.
- **M6** (before PR 6): an `apparmor.txt` with the two denies. Reading `secrets.yaml` from the container fails with permission denied while `configuration.yaml` reads; the App still serves Ingress, reaches Core and writes `/data` (U4). Control: without the profile `secrets.yaml` reads.
- **M7**: sizes of the YAML files on the test instance against the 256 KiB bound. The owner's instance is not read for this without asking.

## 6a. Measured (2026-12-08, test instance, a temporary App)

A temporary App (`measure/r4-m1` branch, slug `ha_airlock_m1`, alpine,
`map: homeassistant_config:ro, addon_config:ro`, root like ha-airlock's
distroless image) was installed from the store, run once and removed
with its repository and branch. It printed metadata only, never content.

- **M1.** `/proc/mounts`: `/homeassistant ro`, `/config ro`, `/data rw`.
  `/homeassistant` lists Core's folder (`configuration.yaml`,
  `.storage`, `deps`, `www`, `tts`, `blueprints`, `home-assistant_v2.db`,
  …). `touch /homeassistant/.m1_probe`: "Read-only file system".
  **Control:** `touch /data/m1_probe` succeeded. So `:ro` holds in the
  container (D3).
- **Owner and mode as the process sees them:** every file `uid=0 gid=0`;
  `secrets.yaml` 644, `.storage/auth` 600, `core.config_entries` 644.
  The process runs as root (`uid=0`), so mode 600 does not keep it out:
  only the code floor (and D4) does. Measured: `secrets.yaml` is
  readable (192 bytes counted, not read).
- **Finding for D2:** the folder holds `secrets.yaml.pre-m11` and
  `configuration.yaml.pre-demo`, copies under other names. D7 (`*.yaml`
  only) keeps the first out, but a copy named e.g. `secrets-old.yaml`
  would pass a floor by basename. PR 2 refuses every basename that
  starts with `secrets` (case ignored), decided by default.
- **M7 (part):** the largest YAML outside `.storage` is 2.6 KiB
  (a blueprint); `configuration.yaml` 488 bytes. Far below 256 KiB.
- **M2:** not measured here; see below.

Measured later the same day with 0.66.0-dev and two temporary Apps
(`measure/r4-m3`, `measure/r4-m4`, removed with their repositories and
branches; the configuration restored, hash checked):

- **M2.** Updating ha-airlock 0.64.0-dev → 0.66.0-dev: the start line
  "Home Assistant's configuration folder is mounted, read-only". The
  control was the opposite of the plan's expectation: a temporary App
  with `map` added at an **unchanged** version, after `store/reload` and
  `rebuild`, had `/homeassistant` mounted (before: none). Fable read why:
  rebuild replaces the installed copy with the store's
  (supervisor `apps/app.py:1443-1444`, `apps/data.py:57-61` @`0097bc7`);
  the old comment at `config.yaml:3-6` was wrong and is replaced.
- **M3** through ha-airlock's `os.Root` on seeded files: symlinks to a
  file inside, to `/etc/hostname` (absolute and relative), to
  `../secrets.yaml`, a link to `/etc` as a folder, hard links (also to
  `secrets.yaml`) and `..` are all refused; the listing hides the 8 links
  (`hidden: 8`). Control: `plain.yaml` and `sub/deep.yaml` read.
- **M5.** The seed read through `config_file_read`: `api_password`, the
  block under `token:`, latitude, longitude and the URL's credentials
  replaced (7 redactions); `!secret m5_x`, `plain` and the broker's
  address kept. Control: the probe App's `cat` showed every value. The
  audit record holds path, bytes, SHA-256 and the count; none of the
  values (grep over the audit page: 0).
- **M4.** Valid configuration: `{"result":"valid","errors":null,"warnings":null}`
  in 5 ms. Broken `http:` block: `invalid` in 3.1 s, and `errors`
  **quotes the values** (`got 'hunter2-in-error'`, `got 'pw-hunter3'`) —
  U7 answered yes. The `influxdb` block with a password list raised no
  message (unread why). No requirement install showed in Core's log
  (the install part of F6 is not measured). After restore: `valid` again.

Measured the same day for PR 6 (`measure/r4-m6`, Apps `ha_airlock_m6p`
with the profile, `_m6c`/`_m6n` without, `_m6s` a seeder; all removed
with their repository and branch, the seed `m6b/` deleted):

- **M6.** Docker's default profile plus three denies: label
  `<slug>_ha_airlock_m6p (enforce)`; `secrets.yaml`,
  `secrets.yaml.pre-m11`, `.storage/auth`, `.storage/core.config_entries`,
  `/proc/self/root/homeassistant/secrets.yaml` and a listing of
  `.storage` give EACCES; `configuration.yaml` reads, `/data` writes,
  Core through the Supervisor's proxy 200, Ingress 200 (control without
  session 401), stop 0.5 s; rating 8 against 7. **Control** (no
  `apparmor.txt`, label `docker-default`): every one of them reads.
- **Found:** ADR 0021's search reads every `secrets.yaml`, so under the
  profile every read would refuse (`ReasonSearch`). Fable (plan note in
  this session): privilege separation, a helper in a nested profile;
  alternatives (exempt `secrets.yaml` from the deny; drop D4) weaker.
- **M6b.** A child profile entered by `cx` on an exact path (it wins over
  the `ix` that `file,` implies): the helper read `secrets.yaml`, listed
  `/homeassistant` and `.storage`, and was refused `secrets.yaml.pre-m11`,
  `configuration.yaml`, `.storage/auth`, `/data/options.json` and a write
  to `/data`. A TCP connection from it to `172.30.32.2:80` **succeeded**
  despite `deny network`: this kernel does not enforce AppArmor's
  network rules (the parent's connection, 401, is the control).
- **M6b with the real code** (`internal/hafiles` and
  `cmd/ha-airlock-secrets` of the PR at `/app/ha-airlock-secrets`, a
  driver at `/app/ha-airlock`, `apparmor.txt` of the PR, distroless):
  the profile loads with `@{profile_name}`; direct opens of
  `secrets.yaml`, `.storage/auth`, `m6b/secrets/x.yaml`,
  `m6b/secrets.yaml` EACCES, `configuration.yaml` reads; the in-process
  search answers `search` (it cannot read), the helper `includes` with
  an `!include` seeded — the transition is the only way that answer can
  arise; with the include replaced, `configuration.yaml` (488 bytes) and
  `m6b/plain.yaml` read; listing the root shows 8, hides 16 (stat is not
  refused); SIGTERM reaches the driver, stop 0.6 s. **Control**
  (`apparmor: false`, label `unconfined`, rating 6): the same answers,
  and every direct open succeeds.
- **Fable review** of the commit: no high or medium finding; taken: a
  deny of writes to `/app` (the server could replace the helper), the
  helper's `dac_override`/`dac_read_search` (a non-root-owned folder
  would refuse every read), the ADR's "nothing else", Supervisor line
  numbers.
- **M6c** (the final `apparmor.txt`, real `hafiles`): opening
  `/app/ha-airlock-secrets` for writing EACCES, `secrets.yaml` EACCES,
  `configuration.yaml` read (488 bytes). A helper that ignores SIGTERM
  and sleeps: the read refused with `ReasonSearch` after 30 s, so the
  kill reaches the child profile. **Control** (`apparmor: false`): the
  write open succeeds, `secrets.yaml` reads; the timeout is the same.
- **After the merge (#246), the server itself** updated to 0.69.0-dev on
  the test instance: `apparmor: profile`, rating 8, started; the
  provisioned user found, the registries compared (Core reached),
  `config_file_read configuration.yaml` read (488 bytes, so the helper
  answered "none" under the profile), `secrets.yaml` refused by the
  floor, the listing hides 16, Ingress 200 (control without session
  401). Not measured: an exec from the helper.

## 7. Risks and unverified

- The mount gives the process the whole folder, `secrets.yaml` and `.storage/auth*` included; no narrower map exists (F1). Until D4 holds, the floor is code alone. G1–G4 carry it.
- Redaction by key name is not a proof (`redact.go:8-12`). An owner's YAML can hold a credential under any key, in a URL path or in a comment. The docs say so; the local-only floor and the rule class are the owner's switch.
- File content is untrusted text for the model: a comment can carry an injection.
- `config_check` can install requirements and imports custom integrations (F6). It is Core's behaviour behind an admin endpoint, stated, not prevented.
- U3: if `annotatedyaml` reads a secrets file under another name or path, the floor by basename misses it. Read the library before PR 2.
- A YAML file can `!include` a path the floor refuses. ha-airlock does not follow includes, so the model sees the reference and no content.
- A rule class added to the rule format is hard to take back once owners have stored it; `files` is a single word and matches the tier's name.
- ha-mcp and the two editor Apps are not read (U1, U2): the comparison in section 1 is open until the paths exist.

## 7a. If the owner chooses writes after all (D1 c): what it would need

Not recommended; recorded so the questions are answered.

- **Mount and scope.** `homeassistant_config:rw`. The floor of D2 plus, for writes: `automations.yaml`, `scripts.yaml`, `scenes.yaml` (Core writes them, F12), `ui-lovelace.yaml`, `blueprints/`, `custom_templates/`, and every file that is not already present and listed by the owner.
- **Content.** A YAML parser as a new dependency, with Home Assistant's tags. A table of top-level domains that are never written: F9–F11, `automation`, `script`, `scene`, `homeassistant`, `http`, `frontend`, `panel_custom`, `lovelace`, `packages`. Every tag except `!secret` refused.
- **Approval.** A text line diff rendered by the server. A new view: the page lays out JSON fields today (F19). Both states within 64 KiB (F19). Bound to the SHA-256 of the bytes before; a file that differs when the approval is used is refused.
- **Order.** Announce (ADR 0012), journal the bytes before as a JSON string, write to a temporary file in the same folder and rename, then `check_config` (F6). On `invalid`, restore the bytes before and record the change as failed. The file is live on disk between the write and the check; a restart in that window is refused by Core itself (F7), a reload is not.
- **Effect.** No reload is called (F17): the change takes effect at the owner's reload or restart, and the approval says so.
- **Undo.** Restores the bytes before only if the file still hashes to what the write left. A file the owner changed since is not overwritten; the page shows both.

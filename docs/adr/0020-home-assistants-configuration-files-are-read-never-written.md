# ADR 0020 — Home Assistant's configuration files are read through a read-only mount, never written

Status: accepted, 2026-12-08. Decides tier R4 of `CONCEPT.md` §4. R4 is
built as reads of YAML configuration through a read-only mount, behind a
floor in code, together with the configuration check that `CONCEPT.md`
§4 already lists under R0. No file is written. The owner chose the cut
(decision 1) and the file floor (decision 2) on 2026-12-08. Every other
decision was decided by default (recommendation) and is listed in
`notes/decisions.md`. The plan, with the options, the fact note (F0–F20)
and the measurements, is `notes/r4-files-plan.md`. Fable read it at Core
`7cabde12812`, Supervisor `0097bc7` and frontend `b92b7af`. Core paths
are relative to `homeassistant/`; ha-airlock lines are of `99445d3`.

## Context

`CONCEPT.md` §4 put "read and write below `/config` behind a path
allowlist, approval with diff and config check" in R4. The owner's write
scope of 2026-11-12 (`CONCEPT.md` §3) named files / YAML.

What the source says about that shape:

- **No file API in Core.** Core has no API that reads or writes a
  configuration file as text.
  - `file.read_file` refuses every path outside
    `allowlist_external_dirs`. The configuration folder is not in that
    list by default. The service returns parsed data without comments or
    tags (`components/file/services.py:31-96`, `core_config.py:443-445`).
  - The `config` integration writes only `automations.yaml`,
    `scripts.yaml` and `scenes.yaml`, through typed views. R2 already
    uses them (`components/config/view.py:104-163`).
- **The only route is a mount.** An App reaches Home Assistant's
  configuration folder only through a Supervisor `map`:
  `homeassistant_config` (`supervisor/docker/app.py:519-530`), or the
  deprecated `config`, which mounts the same folder at `/config`
  (`:489-498`).
  - `homeassistant_config` is mounted at `/homeassistant`
    (`supervisor/docker/const.py:204`), read-only unless the map says
    `rw` (`supervisor/apps/validate.py:139-141`, `:394-400`).
  - A map is always the whole folder. There is no sub-path or file
    filter (`supervisor/apps/const.py:26-43`, `validate.py:502-510`).
  - ha-airlock maps only `addon_config:ro` today (`config.yaml:34-35`).
- **YAML alone can open what the Never list closes.**
  - Code execution: `shell_command`
    (`components/shell_command/services.py:74`), `command_line`
    (`components/command_line/utils.py:193-200`), an `auth_providers`
    entry of type `command_line` (`auth/providers/command_line.py:73-74`)
    and `python_script` (`components/python_script/__init__.py:25-31`).
  - Code in every viewer's browser: `frontend: extra_module_url`
    (`components/frontend/__init__.py:99-102`), `panel_custom`
    (`components/panel_custom/__init__.py:20-23`) and `www/` served as
    `/local` (`components/frontend/__init__.py:452-454`).
  - Access control: `auth_providers`, `auth_mfa_modules` and the
    external allowlists (`core_config.py:278-305`).
  - Configuration from any file: `packages` merges any domain from any
    file (`helpers/check_config.py:172-175`).
- **Core cannot check a file before it is in place.**
  `POST /api/config/core/check_config` checks what is on disk, with no
  path and no staged file (`components/config/core.py:26-47`,
  `helpers/check_config.py:84-91`).
  - It loads each named integration with its requirements and imports
    its component (`check_config.py:132-148`, `:201`).
- **`.storage/` belongs to the running Core.** Core keeps it in memory
  and writes it back later (`helpers/storage.py:408-420`, `:533-545`).
  It holds `auth*` and the config entries with every integration's
  credentials.

So a path allowlist cannot separate a harmless YAML key from a Never
key in the same file. An approval with a difference does not reopen the
Never list, because the Never list cannot be opened by policy. Checking
after the write leaves unchecked YAML live on disk.

## Decision

1. **R4 reads; it does not write.** `config_file_list` and
   `config_file_read` read YAML below Home Assistant's configuration
   folder. A file write is not built.
   - If a write is wanted later, it takes the form of ADR 0017: one file
     ha-airlock owns, in a shape whose every key the server writes, one
     ADR per domain. It never writes the owner's files.
   - `CONCEPT.md` §3, §4 and §5 say so. *(owner chose)*
2. **A file floor, whatever the rules say.** The following are refused:
   - a file named `secrets.yaml` at any depth;
   - `.storage/` as a whole;
   - any path with a component that starts with `.`;
   - `custom_components/`, `python_scripts/`, `pyscript/`, `www/`,
     `deps/`, `tts/`, `image/` and `backups/`;
   - everything outside decision 7.

   This widens the Never row from `.storage/auth*` to `.storage/` for
   files. The registries are read through Core's API already, and the
   config entries hold credentials. *(owner chose)*
3. **The route.** The map is `homeassistant_config:ro`, mounted at
   `/homeassistant`, beside `addon_config:ro`.
   - It is a third transport beside Core and the Supervisor. The map is
     the Supervisor's declared App interface, and YAML is Home
     Assistant's user-facing format.
   - Because the mount is read-only, "no write" holds in the container,
     not only in ha-airlock's code.
   - Core's `file.read_file` is not used: it would need the folder
     opened to every integration that takes a path.
4. **AppArmor as a second boundary.** An `apparmor.txt` that denies
   `secrets.yaml` and `.storage/**` under `/homeassistant` is shipped
   only if measurement M6 shows that it holds on the bind mount. If M6
   fails, the code floor stands alone.
   - *Amended 2026-12-08, built (0.69.0-dev), M6 measured.* The profile
     is Docker's default profile plus the floor: no write below
     `/homeassistant`, no name containing "secret" at any depth (as a
     file or a folder), nothing under `.storage/`.
   - The search of ADR 0021 must read every `secrets.yaml`, which the
     profile denies the server. It moved into a helper,
     `/app/ha-airlock-secrets` (`cmd/ha-airlock-secrets`), that the
     server runs before every read, with no argument, no environment and
     nothing on its input. The profile moves that exec into a nested
     profile `secrets_scan`, which lists folders and reads files named
     `secrets.yaml`, and below `/homeassistant` nothing else (it keeps
     the system files of AppArmor's base abstraction). The server's
     profile denies every write to `/app`, so the server cannot replace
     the helper. The helper answers one word; any
     other answer, a failed helper and one that does not end within 30 s
     refuse the read. A path bug in the server that faces the network opens
     no secret; the code that may read one takes no input.
   - Hard links stay on the code floor alone: AppArmor decides by path.
   - Measured on the test instance (Home Assistant OS 19.0.dev,
     Supervisor 2026.12.0), with the real `internal/hafiles` and helper
     in a temporary App under this profile: `secrets.yaml`,
     `.storage/auth`, a file in a folder `secrets/` and a nested
     `secrets.yaml` are refused to the main process ("permission
     denied"), `configuration.yaml` reads, `/data` is written, Core,
     Ingress and a stop (0.6 s) work, the rating rises from 7 to 8. With
     an `!include` seeded in a `secrets.yaml` the helper answered
     `includes` while the main process could not read the file; without
     it, reads passed. A helper that does not end was killed and the read
     refused after 30 s; an open of the helper for writing was refused.
     Control: the same App with `apparmor: false` read every file
     directly and could open the helper for writing.
   - The network rules of the profile are not enforced by that kernel
     (measured: the helper's profile denies the network, and a TCP
     connection from it succeeded). They hold only where a kernel
     mediates the network; nothing in the floor depends on them.
5. **One opener.** A new package `internal/hafiles` is the only code that
   opens the mount.
   - It holds one `os.Root`, the floor and the limits, and returns bytes
     or a refusal.
   - The catalogue gains a read-only endpoint kind `File`. A tool
     without that declaration gets no handle.
   - Without the mount every file tool refuses.
6. **Rules.** A new class `files` takes allow or deny; a read is never
   parked.
   - It is decided over all, like `diagnose`. The rule format gets no
     path selector now: a selector can be added later without breaking
     stored rules, but not taken back.
   - R4 is local profile only, a floor before the rules, as R3 is.
7. **What is readable.** Regular files `*.yaml` below the root that pass
   decision 2, and `custom_templates/*.jinja`.
8. **Limits.**
   - A symbolic link anywhere in the path is refused.
   - A file with more than one hard link is refused.
   - Only valid UTF-8 without NUL is read, at most 256 KiB, read in line
     ranges. A larger file is refused, never cut.
   - A path is relative, has no `..` and no empty segment.
9. **Redaction.** `redact.YAML` is a line scanner, not a parser.
   - A value under a sensitive key is replaced, and so is the block
     beneath it.
   - `!secret <name>` is kept: it is a reference.
   - Files add these keys to the sensitive set: `latitude`, `longitude`,
     `elevation`, `code`, `pin`, `username`, `auth` and `key`.
   - No YAML dependency is taken.
   - *Amended 2026-12-31.* The lines are read as before, and beside them
     the text is read by YAML's tokens (`internal/redact/yamltree.go`): a
     value under a sensitive key is hidden whole in every notation, in a
     flow collection, in JSON's style, behind an anchor or a tag, in a
     list whose dash stands alone, under an explicit key. Hidden is what
     either reading finds, so a text that is no YAML loses no less than
     before. A fuzz test writes a known tree in these notations. The key
     `initial` is hidden too: a text helper's first value is its password
     in password mode (Core
     `components/input_text/__init__.py:88`, `:97-120` @`54d338d0c8d`), and
     an included file does not say which helper it defines.
     An anchor's value is hidden where a sensitive key takes it by an
     alias, over up to eight aliases; a deeper nesting hides every
     anchor's. The words of a key are one list for results, texts and
     files (`internal/redact/keys.go`), compared without case, `-` and
     `_`; `code` and `key` alone hide a value in a file only.
10. **`config_check`.** It is in tier R0, class `diagnose`, and sends
    `POST /api/config/core/check_config` without a body, as the frontend
    does (`src/data/core.ts:39-40` @`b92b7af`). Its strings pass
    `redact.String`.
    - Amended 2026-12-08 (measured, M4): Core's messages quote the
      configuration (`… for dictionary value 'http->ssl_profile', got
      'hunter2-in-error'`), in forms no single marker finds
      (`config.py:474-504`, `:555`, `helpers/check_config.py:108`, `:164`
      @`7cabde12812`). Each message is rebuilt by `redact.CheckConfig`
      from the integration, the file, the line and the path of keys; the
      rest, and a message of an unknown form, is replaced. The gate's
      connection for R0 admits this one POST as a read
      (`gate.restReadsOnly`); every other POST of a tool of R0 stays
      refused.
    - Like the button in Home Assistant, the check can install an
      integration's requirements and import its code. The tool's
      description says so.
11. **Audit.** A file read is recorded with the path, the byte count, the
    SHA-256 of the bytes read and the number of redactions. The content
    is never recorded. A listing's record holds the folder.
12. **No journal, no undo.** Nothing is written.
13. **The list.** `config_file_list` takes one folder and returns the
    names, sizes and modification times of what decisions 2 and 7 admit,
    plus the count of entries the floor hides, without their names. One
    level per call.

## Order of building

Plan §4:

1. This ADR.
2. The frame: map, `internal/hafiles`, endpoint kind `File`, R4 in the
   gate, class `files`, `redact.YAML`.
3. The two file tools.
4. `config_check`.
5. The page.
6. `apparmor.txt`, after M6.

## Guards

Plan §5, G1–G12. Among them:

- the floor is refused whatever the rules say;
- a path that leaves the mount, a link and a hard link are refused;
- `internal/hafiles` is the only opener of the mount;
- `config.yaml` maps the folder `:ro`;
- no endpoint declares a file write;
- a file tool without the mount refuses;
- a remote client is refused;
- a served file read is decided, redacted and audited without its
  content.

## Consequences

- The App's process can see the whole configuration folder,
  `secrets.yaml` and `.storage/` included (the map has no filter).
  The code floor keeps them out of a result, and the App's AppArmor
  profile keeps the server's process from opening them (decision 4);
  where the owner turns AppArmor off, the code floor stands alone.
- The owner writes YAML with Home Assistant's own editors, as before.
  ha-airlock can read what the owner wrote and check it.
- `CONCEPT.md` §5's snapshot before a write applies to R2 only.

## Known weakness

- Redaction by key name is not a proof. A credential under an unusual
  key, in a URL or in a comment leaves the server. The local-only floor
  and the class `files` are the owner's switch.
- A file's text is untrusted input for the model.
- An `!include` of a refused path shows the reference, never the
  content.

## Better than others, better than before, the right cut

- **Better than others.**
  - The kernel refuses a write.
  - `secrets.yaml` and `.storage/` are refused in code.
  - Every read is decided, redacted and audited with a hash.
  - ha-mcp's file tools and the File editor and Studio Code Server Apps
    are unverified: their sources were not on this machine.
- **Better than before.**
  - YAML configuration could not be diagnosed: Core has no API that
    reads it.
  - The configuration check `CONCEPT.md` §4 lists was in no tool.
- **The right cut.**
  - One package holds the one new transport.
  - No write path exists that the Never list would have to be defended
    on.
  - Writing stays with Core's typed APIs of R2.

## Unverified

Plan §2 U1–U9:

- ha-mcp and the two editor Apps;
- `annotatedyaml`'s tags, and whether it finds a secrets file under
  another name or path (read before the frame is built);
- AppArmor on a bind mount (M6; measured 2026-12-08, decision 4);
- `os.Root` with a link that stays inside;
- what the owner sees of a new map at update;
- whether the check's errors quote values (M4);
- whether Core watches files;
- the Supervisor's developer documentation of `map` (only the source
  was read).

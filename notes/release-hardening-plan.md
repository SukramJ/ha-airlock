# Release and hardening: the first tag, the frozen audit format, the AppArmor allow-list (plan)

Fable's fact note and plan, read at ha-airlock `946e69d`, supervisor
`6ebc26e`, core `4bd327bcfb7`. Slice chosen by the owner
(`notes/decisions.md:31`).

## 1. Facts (re-read before they enter code)

**Supervisor (`../supervisor` @6ebc26e)**

- Profile load: `apparmor.txt` beside `config.yaml`
  (`supervisor/apps/model.py:763-765`) is read at install and update, its
  profile line renamed to the slug, then loaded (`apps/app.py:1506-1541`,
  `utils/apparmor.py:57-85`). Only lines matching `^profile ` at column 0
  count, and exactly one must exist (`utils/apparmor.py:11`, `:33-42`);
  the indented child profile is not seen. A profile the parser rejects
  fails the install (`host/apparmor.py:83-125`).
- The container gets `apparmor=<slug>` only when the profile exists, and
  `apparmor=unconfined` when the host has no AppArmor
  (`docker/app.py:331-344`). `apparmor` defaults to true
  (`apps/validate.py:528`).
- **Every App runs with `seccomp=unconfined`**
  (`docker/interface.py:203-207`). Capabilities are Docker's default set:
  `privileged` only adds (`docker/app.py:392-407`), and drops happen only
  under two Supervisor feature flags (`:410-424`).
- No config key gives a user or a read-only root: the host config carries
  `Init`, `Privileged`, `SecurityOpt`, `CapAdd`, `CapDrop`
  (`docker/manager.py:355-410`, grep only).
- `init` defaults to true (`apps/validate.py:488`, passed at
  `docker/app.py:752`), so Docker's init is PID 1 today. The server
  handles SIGTERM itself (`cmd/ha-airlock/main.go:109`).
- Mounts: `/dev` read-only, `/data` read-write, the Supervisor socket
  folder `/run/supervisor/api`, and `/run/supervisor/core` with
  `homeassistant_api` (`docker/app.py:466-507`, `docker/const.py:180-186`,
  `:213-214`); `/run/cid` (`docker/manager.py:578-585`).
- Image versus build: without `image:` the Supervisor builds with
  `docker buildx build --platform …`, passing `BUILD_VERSION` and
  `BUILD_ARCH` and the `io.hass.*` labels (`apps/model.py:722-724`,
  `apps/build.py:216-260`). With `image:` it pulls `image:version` for the
  host's platform (`docker/app.py:839-845`, `docker/interface.py:286-301`).
- No signature is checked: `signed` returns False
  (`apps/model.py:890-892`) and `codenotary` is ignored
  (`apps/validate.py:261-265`).
- An update is offered when the store's version differs from the
  installed one (`apps/app.py:653-657`, `:795-797`). The store is the
  cloned branch, and `url#branch` selects one (`supervisor/validate.py:63`,
  `store/git.py:95-97`, `:233`).
- The repository's id is a hash of the string the user entered
  (`store/utils.py:12-15`, `store/repository.py:64-68`).
- The Supervisor shows `DOCS.md`, `CHANGELOG.md`, `icon.png`, `logo.png`
  (`apps/model.py:743-760`) and `translations/` (`store/data.py:51-59`).
  The repository has only `CHANGELOG.md`.

**ha-airlock @946e69d**

- `apparmor.txt:23-39` is `network, capability, file, umount,` plus the
  floor; one exec rule (`:83`). The image is distroless static with two
  binaries and runs as root (`Dockerfile:22-30`); base images are pinned
  by tag only (`:6`, `:27`).
- Audit: a line is `{"hash","entry"}`, hashed over the entry's bytes
  (`internal/audit/audit.go:5-10`, `:376-385`). The entry holds `seq`,
  `prev`, `time` and the `Entry` fields (`:160-165`, `:100-142`). No
  version field.
- The reader ignores unknown keys (`json.Unmarshal`, `:946-953`), so a
  field added later verifies; a line of another format would too, or
  would read as "broken".
- `facts` is the approval's binding string
  (`internal/gate/gate.go:2206-2207`).
- `docs/audit-log.md:23-26` lists the entry's fields without `rules` and
  `facts`.
- The audit lock is `flock` (`internal/audit/lock_unix.go:21-41`): the
  profile needs `k` on `/data`.
- Outbound: the Supervisor socket or token (`cmd/ha-airlock/serve.go:221`),
  Core, and HTTPS for client metadata with CA roots
  (`internal/oauth/clientmeta.go:57-78`). One exec
  (`internal/hafiles/hafiles.go:485`).
- CI flake: the test looks for `"1234"` in the whole audit text
  (`cmd/ha-airlock/newdomains_test.go:43`, `:64`). That text holds two
  hex hashes and a nanosecond time per line, and either can hold "1234".
  Not reproduced.
- Citation: the rename listener is
  `components/recorder/entity_registry.py:24-57`: callback `:24-38`,
  filter `:40-44`, listen `:52-56`. `internal/lineage/lineage.go:10` and
  `internal/catalog/cut.go:15` say `:39-56`; the hand-over's `:23-45` is
  not it either.
- An earlier decision placed the allow-list "after a release, measured in
  complain mode" (`notes/decisions.md:189`, `:191`). No tag exists.

**Unverified, to read or measure first**

- Whether the OS Agent's parser accepts `flags=(complain)`, and whether
  HAOS writes `apparmor="ALLOWED"`/`"DENIED"` lines to the kernel log the
  host-log API returns.
- The path of Docker's init, and whether runc's transition needs `mr` on
  the entry binary.
- What the Go 1.27 runtime opens at start (`/proc/self/…`,
  `/sys/fs/cgroup/…`, `/proc/sys/net/core/somaxconn`, hugepage size).
- Whether a pulled image without `io.hass.*` labels is accepted
  (`docker/interface.py:183-190` only reads them).
- What `stage: experimental` shows; whether AwesomeVersion orders
  `1.0.0-rc.1` below `1.0.0`.
- The test instance's architecture: aarch64 is unmeasured unless the
  owner's instance is one.
- Whether `sum(omitted_by) == omitted` always holds.
- Whether a `#` survives the my.home-assistant.io add-repository link.

## 2. Decisions

| # | Decision | Made |
| --- | --- | --- |
| H1 | **Audit format frozen as it is, with one rule: it only grows.** Frozen: the envelope, the hash, `seq`/`prev`/`time`, the pairing, every field's name and meaning. Free to grow: new optional fields, events, decisions, `omitted_by` keys. Never frozen: the text after a `result`'s prefix word. Alternative: rename or retype fields first (`facts` to an object, a typed `outcome`); both can be added later under the rule. | owner chose |
| H2 | Format marker: no `v` means 1 and nothing is written today, so existing logs stay valid without migration. The reader refuses a line with `v` above what it knows as `ErrNewer` ("written by a newer ha-airlock"), never as broken. Alternatives: `"v":1` on every line (existing logs lack it anyway); a header record (lost by truncation). | by default (recommendation); shown with H1 |
| H3 | `facts` stays the binding string, documented as opaque: it is the text the approval was bound to. | by default |
| H4 | **Version of the first tag: a 0.x version** (offered as `0.102.0`), against the recommendation `1.0.0` (a frozen format is the promise 1.0 states; under 0.x SemVer promises nothing, so the freeze of H1 is stated by ADR 0037 and `docs/audit-log.md`, not by the number). The tag is the version of the release commit with `-dev` dropped: `0.102.0` if PRs 2-5 bump only within `0.102.0-dev`, otherwise the last minor they reach. | owner chose (0.x); the exact number by default |
| H5 | **Release channel: branch `release` of this repository**, written only by the release workflow after the image exists; users add `…/ha-airlock#release`. `main` stays the development channel (local build, `-dev`, the version rule unchanged), named "ha-airlock (development)". Alternatives: a second repository (plain URL, but a cross-repository credential); `main` as the channel (every merge reaches every user, and a window where the version is offered before its image). The address is permanent: another one is another App with empty `/data` (repository-id fact). | owner chose |
| H6 | Prebuilt multi-arch image on `ghcr.io`, built by the tag with the runner's own `docker buildx`. The builder stage cross-compiles on `$BUILDPLATFORM`, so no QEMU; base images pinned by digest. Alternative: a local build on every user's device (minutes on a Pi, pulls a Go toolchain, nothing to attest). | by default |
| H7 | Provenance by GitHub's artifact attestation (first-party action, pinned by SHA, keyless). No cosign and no SBOM tool: the Supervisor verifies nothing, and the binary carries its module list (`go version -m`) with `vendor/modules.txt` in the tag. Limit stated in `DOCS.md`: the store names a tag, not a digest. | by default |
| H8 | **The allow-list ships before the tag.** With seccomp off and the full default capability set, the profile is the only kernel confinement below the namespaces. Breaking a start costs nothing while there are no users. This supersedes `decisions.md:191` ("after a release"). | by default; said in the status |
| H9 | Allow-list shape: no blanket `file,`, `capability,`, `network,`, `umount,`. Read: the binaries, `/config`, `/homeassistant` under the floor, resolver files, CA roots, what the runtime reads. Write and lock: `/data/**` only. Exec: the helper only. Capabilities: none unless measured. Network: inet/inet6 stream and dgram, unix stream, written although unenforced on the measured kernel. | by default |
| H10 | `init: false`: one binary less to allow, and the server is PID 1 with its own SIGTERM handling. Alternative: keep Docker's init and allow its path. | by default, if M3's stop time holds |
| H11 | No non-root user and no read-only root: the Supervisor has no key for either, and `/data` is root's. The profile gives the equivalent (no capability, writes only in `/data`). | by default |
| H12 | The server reads its own confinement label (`/proc/self/attr/apparmor/current`) at start, logs it, and the page's status shows it, with a warning when unconfined or not enforced. | by default |
| H13 | `probe confinement`: the attempts of M2, each reported allowed or denied. It is product code, since `probe` exists. | by default |
| H14 | ADR 0036 *Open* stays out: both items add fields or behaviour under H1 and change no format. `claude/script-run-guard` stays (owner: kept); `git cherry main claude/script-run-guard` once, reported. | by default |
| H15 | Installing the first release on the owner's instance (a write; also its architecture's only measurement). | **ask the owner**, at PR 6 |

## 3. PRs

1. **Open points** (no bump: tests and comments). The flake, test-first:
   the tried value becomes one no hex string, time or number can hold
   (`"pin-Zq!x"`); the reproducer is a forged audit text whose hash holds
   "1234". Both citations corrected to `:24-57`. CHANGELOG: none.
2. **Audit freeze** (0.102.0-dev; ADR 0037 "The audit log's format only
   grows"). `v` in `stored`; `ErrNewer`; `audit verify` gets an exit
   status of its own; the server refuses to start on a newer log with
   that message. `internal/audit/testdata/format-1.jsonl` covers every
   field and event. `docs/audit-log.md` gains the complete field list
   (`rules`, `facts`, `time`), the growth rule, the event and decision
   tables, and the `duration_ms` 0 note.
   - Guard `TestTheReleasedFormatVerifiesAndEncodesAsItDid`: the golden
     file verifies and a full `Entry` encodes to the golden bytes. Bite:
     rename the tag `omitted_by`.
   - Guard `TestALineOfANewerFormatIsRefusedNotCalledBroken`. Bite: drop
     the `v` check.
   - Guard `TestServedServerDoesNotStartOnANewerLog` (composition root).
3. **Confinement seen** (0.103.0-dev). H12 and H13.
   - Guard `TestServedStatusNamesTheConfinement`. Bite: drop the reader in
     `serve.go`.
   - Guard `TestTheAppAsksTheSupervisorForNoPrivilege`
     (`internal/repoguard`: no `privileged`, `full_access`,
     `host_network`, `host_pid`, `docker_api`, `auth_api`; default role;
     both maps `:ro`). Bite: add `host_network: true`.
4. **Allow-list** (0.104.0-dev; ADR 0038 "The process is given what it was
   measured to need"). `apparmor.txt` from M1; `init: false`; header,
   `README.md` and `SECURITY.md` updated.
   - Guard `TestAppArmorProfileHasNoBlanketRule`. Bite: restore `file,`.
   - Guard `TestAppArmorProfileGivesExecOnlyToTheHelper`. Bite: add an
     `ix` rule.
   - Guard `TestAppArmorProfileWritesOnlyTheDataFolder`.
5. **Release mechanics** (0.105.0-dev). `Dockerfile` (digests,
   `$BUILDPLATFORM`, `TARGETARCH`; the local build must still pass, M4
   control); `.github/workflows/release.yml` (tag equals `config.yaml`
   version or fail; `make ci`, `make race`, `make vuln` as gates; build,
   push, attest; then write `release`: `config.yaml` with `image:`,
   `apparmor.txt`, `DOCS.md`, `CHANGELOG.md`, `repository.yaml`, icon,
   `translations/en.yaml`). New `DOCS.md`: install, the reverse proxy and
   `public_url`, first client, what the App can reach, verifying the
   image and the log, update and downgrade. `SECURITY.md`: supported
   versions.
   - Guard `TestAReleasedVersionHasItsChangelogSection` (`repoguard`).
     Bite: remove the heading.
6. **The first release (H4).** The release commit (`config.yaml` without
   `-dev`, `[Unreleased]` becomes its section), tag `v0.<n>.0` (the
   session's call), then `main` to the next minor `-dev`. *Measured* into ADR 0037 and 0038, the `CONCEPT.md` §10
   row, the ADR index, `CLAUDE.md` (release rule, the state paragraph),
   the hand-over. Fable reads both ADRs once.

## 4. Measurement (test instance, `measure/…` branch Apps as in `notes/r4-files-plan.md:276-330`)

- **M1, harvest.** The real binary under the new profile with
  `flags=(complain)`, every tool class driven once
  (`../ha-airlock-transfer/measure`), reading `ALLOWED` lines from the
  kernel log. If complain mode or the log is unavailable (unverified):
  iterate in enforce mode with the probe's and the server's errors. The
  result is the rule list of PR 4.
- **M2, negative control.** A measurement App whose command is
  `probe confinement`, run under today's `apparmor.txt` (control: each
  attempt *allowed*) and the new one (each *denied*, EACCES or EPERM):
  write `/tmp/x` and `/app/x`; write then exec a file in `/data`; `chown`
  in `/data`; open a raw socket; read `/etc/passwd`; `mknod`. Beside it
  the label (`… (enforce)`) and, where the host logs them, the
  `apparmor="DENIED"` lines naming the profile. A TCP connection is
  recorded as still allowed: the stated limit. Third run with
  `apparmor: false`: label `unconfined`, and the page warns (H12).
- **M3, served.** The real App on the new profile: starts; own user found;
  Ingress 200 (without a session 401); an MCP call is audited (the lock on
  `/data`); `config_file_read` (the helper's transition); a
  client-metadata fetch (resolver, CA roots); stop under the 10 s timeout
  with `init: false`; rating unchanged at 8.
- **M4, release.** Tag `v0.<n>.0-rc.1`: the workflow publishes, and the
  instance adds `#release`. Expected: a pull, not a build, in the
  Supervisor log; the label; the version. `gh attestation verify` passes
  for the digest and **fails for a locally built image** (control). A tag
  that differs from `config.yaml` fails the workflow. `main` still builds
  locally.
- **M5, audit.** The instance's 0.101.0-dev log opens under the new build.
  A copy with one forged `"v":2` line of valid hash gives `ErrNewer` and
  the new exit status; a flipped byte gives broken (control).

## 5. Better than others, better than before, the right cut

- **Than others:** ha-mcp and Core's `mcp_server` ship no profile and no
  format promise (to be confirmed by the comparison read; unverified).
  Here the process holds no capability, executes one file and writes one
  folder, on a platform that switches seccomp off for every App, and it
  says on its own page whether that holds.
- **Than before:** today's profile is Docker's default plus a floor, so a
  compromised server keeps every default capability and may write and
  execute anywhere in its root. The log gains a rule under which it can
  change without ever being called broken, and a golden file that keeps
  the rule. Users get an attested image instead of a compile on their
  device.
- **The split:** the format marker costs no byte and no migration. The
  channel separates what is developed from what is installed without a
  second repository or credential. The allow-list is derived by
  measurement and guarded statically, with its proof in the negative
  control. What is not done (non-root, cosign, an SBOM tool) is replaced
  by something measured or already present, with the reason stated.
- **Not the best possible:** network rules stay unenforced on the
  measured kernel; the store cannot pin a digest; aarch64 is measured
  only if H15 is granted.

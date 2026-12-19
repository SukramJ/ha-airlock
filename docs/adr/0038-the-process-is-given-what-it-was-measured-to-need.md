# ADR 0038 — The process is given what it was measured to need

Status: accepted, 2026-12-19. The release and hardening slice
(`notes/release-hardening-plan.md`, decisions H8-H13), all decided by
default as recommended. Supervisor lines are of `6ebc26e`.

## Context

- The Supervisor starts every App with `seccomp=unconfined`
  (`supervisor/docker/interface.py:203-207`) and Docker's default
  capabilities: `privileged` only adds, and drops happen under two
  feature flags only (`docker/app.py:392-424`). No key of an App's
  configuration gives a non-root user or a read-only root
  (`docker/manager.py:355-410`).
- The App's `apparmor.txt` is loaded in place of Docker's default and
  named after the slug (`apps/app.py:1506-1541`,
  `utils/apparmor.py:57-85`); the container gets that profile only where
  the host has AppArmor (`docker/app.py:331-344`). Where the host's
  parser refuses the profile, an install fails and the App is removed
  again (`apps/app.py:1227-1236`, `:1508`); an update drops the profile
  (`host/apparmor.py:111-125`) and starts the App again under Docker's
  default (`apps/app.py:1401-1409`, `apps/model.py:467-473`), whose label
  is also "in enforce mode".
- Until now the profile was Docker's default, `network, capability,
  file, umount,`, plus the floor of `internal/hafiles` (ADR 0020,
  decision 4). A server taken over kept every default capability and
  could write and execute anywhere in its root but `/app`; measured
  below.
- An earlier decision placed the allow-list after a release, measured in
  complain mode (`notes/decisions.md`, 2026-12-08). No user runs a
  release yet: a start the profile breaks costs nothing now.

## Decision

1. **An allow-list before the first tag** (H8). No blanket `file,`,
   `capability,`, `network,` or `umount,`.
2. **What it grants** (H9): the binary; what the Go runtime and its
   resolver read (hosts, `resolv.conf`, `nsswitch.conf`, the zone
   files, the CA roots, the cgroup, `somaxconn` and huge-page-size
   files, its own `mountinfo` and label); `/data/**` read, write and lock, the one folder written;
   `/config` and `/homeassistant` read, under the floor; the
   Supervisor's two socket folders, `api` and `core`
   (`docker/app.py:467-487`); one capability, `dac_override`, so that the
   server reads past a file's mode as root did under Docker's default,
   whose set holds it and not `dac_read_search` (measured below), while
   the path rules keep its writes to `/data`; one program executed, the
   helper, in its own profile (ADR 0021); signals and `ptrace` read
   within its own profile. The network families TCP and UDP over IPv4 and
   IPv6 and Unix streams are written although the measured kernel does
   not enforce network rules.
3. **`init: false`** (H10): the server is PID 1 and handles SIGTERM
   itself (`cmd/ha-airlock/main.go`), so Docker's init is one program
   less to allow.
4. **No non-root user and no read-only root** (H11): the Supervisor has
   no key for either, and `/data` is root's. The profile gives the
   effect: writes only in `/data`. The one capability that passes a
   mode, `dac_override`, passes it for writes as well, but the path
   rules give it no other folder to write.
5. **The server says what confines it** (H12): it reads its label from
   `/proc/self/attr/apparmor/current` (then `/proc/self/attr/current`)
   at start, logs it, and the sidebar page shows it. Only the App's own
   profile, named after its slug, in enforce mode counts; any other label
   (Docker's default, complain mode, unconfined), none, or a slug the
   Supervisor did not tell is a warning on the page.
6. **`ha-airlock probe confinement`** (H13) prints the label, the
   effective capability set (so that a denial the container's set made
   is told from one the profile made), and tries what a confined server
   must not do, one JSON line each.
7. **Guards** in `internal/repoguard`
   (`TestAppArmorProfileHoldsOnlyRulesTheGuardsRead`: a closed grammar,
   so a rule of another form, an include beside the two, a rule over two
   lines or two on one fails before any other guard reads it;
   `TestAppArmorProfileHasNoBlanketRule`,
   `TestAppArmorProfileGivesExecOnlyToTheHelper`,
   `TestAppArmorProfileWritesOnlyTheDataFolder`,
   `TestAppArmorProfileHoldsOnlyTheCapabilitiesItWasMeasuredToNeed`,
   `TestTheAppAsksTheSupervisorForNoPrivilege`, which also refuses a key
   of `config.yaml` it does not know; bite proofs: `file,`,
   `/data/** ix,`, `/tmp/** rw,`, `capability net_raw,`,
   `host_network: true`, a quoted `"host_network"` and an unknown key
   added each turn one red, and so does each form Fable's read found
   passing the first cut — `allow file,`, `file /** rwlkmix,`,
   `rw /tmp/**,`, `allow /tmp/** rwix,`, a quoted path, a rule over two
   lines, two rules on one, `audit capability net_raw,`,
   `change_profile -> unconfined,`, `include <abstractions/user-tmp>`,
   `all,`; and, after the read of this text, `config.yaml` lines with an
   anchor, a tag, an explicit key or quotes, which the privilege guard
   now refuses as lines it does not read, and `file,`, which the
   blanket-rule guard now finds on its own reading of the file), and
   `TestServedStatusNamesTheConfinement` (`cmd/ha-airlock`; bites: the
   label not read; any enforce-mode label taken as the App's, which turns
   Docker's default red): no blanket rule, exec only of
   the helper, writes only in `/data` (and the Supervisor's socket
   folder a connect needs), only the capabilities listed (the server's
   one, measured; the helper's two of ADR 0021, of which
   `dac_read_search` is not in the container's set, measured below, and
   so grants nothing); the App asks
   the Supervisor for no privilege (`config.yaml` sets none of the keys
   that widen the container or the role, `apps/validate.py:509-548` and
   `:578`).

## Consequences

- A server taken over can no longer execute what it writes, change a
  file's owner, open a raw socket, make a device node, write outside
  `/data` or read files of the image it does not need.
- Anything new the server must read or write is a change of the
  profile, and of this ADR's list; a tool that needs it fails in the
  App, not in the tests, until the profile has it. The served tests do
  not run under AppArmor.
- An owner who turns the App's protection mode off, or whose host
  refused the profile at an update, sees a warning on the page.
- Reads are not guarded beyond the grammar: a rule that grants a read
  of more is caught by review, not by a test.
- The base abstraction is the host's file and is not read by a guard;
  what it grants was not read here (unverified).
- Network rules stay unenforced on the measured kernel: a connection
  out is not refused by the profile.

## Measured

On the test instance (Home Assistant OS 19.0.dev20261022, amd64),
2026-12-19, with Apps built from a measurement branch (removed with its
repository; their user removed):

- **M2, the negative control.** `probe confinement` as the App's
  command, `init: false`, label `…_m38p (enforce)` under the new profile
  and `…_m38c (enforce)` under the profile of before:

  | Attempt | Before | Allow-list |
  | --- | --- | --- |
  | write in `/data` | allowed | allowed |
  | execute a file written in `/data` | allowed | denied (EACCES) |
  | change a file's owner in `/data` | allowed | denied (EPERM) |
  | write in `/app` | denied (the floor) | denied |
  | write in `/tmp` | allowed | denied (EACCES) |
  | read `/etc/passwd` | allowed | denied (EACCES) |
  | open a raw socket | allowed | denied (EPERM) |
  | make a device node | allowed | denied (EPERM) |

- **M3, the server under the allow-list** (a measurement App with a user
  of its own): the Supervisor reached through its socket; its Home
  Assistant user created; the label read as enforced; the lineage record
  begun and the registries compared (2683 entities); an OAuth client
  approved, its metadata fetched over HTTPS (resolver and CA roots);
  `states_get`, `config_file_list`, `config_file_read
  configuration.yaml` (991 bytes, so the helper answered under its
  profile), `history_read` and `input_boolean_turn_on`/`_off` on the
  test helper ran, each audited (the log and its lock in `/data`, read
  back through the page); `secrets.yaml` refused by the floor; a stop
  in 0.28 s with `init: false`.
- **M1, the harvest in complain mode, was not performable as planned:**
  the host's log, read through Core's proxy after the runs, holds no
  AppArmor line, neither of the probe's denials nor of the server; the
  list was derived from what the server opens and checked by M3's
  calls. A read the runtime makes and does without (the hugepage size,
  `somaxconn`) would fail without a trace; both are granted.
- **After Fable's read**, the final profile (`dac_override`,
  `/run/supervisor/{api,core}`) measured again the same way: the
  probe's eight outcomes as above, the effective set `00000000a80425fb`
  (chown, dac_override, fowner, fsetid, kill, setgid, setuid, setpcap,
  net_bind_service, net_raw, sys_chroot, mknod, audit_write, setfcap: no
  dac_read_search, so the first cut's capability was inert; net_raw and
  mknod are in the set, so their denials are the profile's); the server
  started, reached the Supervisor through its socket, read
  `configuration.yaml`, refused `secrets.yaml`, switched the test helper
  on and off, and stopped in 0.30 s.
- **The release** (0.105.1, plan §4, M4): added from
  `https://github.com/SukramJ/ha-airlock#release`, the App reports
  `build: false`; the Supervisor pulled
  `ghcr.io/sukramj/ha-airlock-amd64` 0.105.1 (install 5 s, its log:
  "Starting Docker app ghcr.io/sukramj/ha-airlock-amd64 with version
  0.105.1") and started it under `b6a929d5_ha_airlock (enforce)`.
  `gh attestation verify` with `--signer-workflow …/release.yml`
  passes for both architectures' digests (`54d96eea…`, `9b8b0f4c…`)
  and fails for the same digest with `ci.yml` named and for an image
  this repository did not build (Distroless's digest: 404). On the
  development channel the Supervisor built the new Dockerfile itself
  (`$BUILDPLATFORM` set by its build) and the App ran under
  `816cd011_ha_airlock (enforce)`.
- **Not measured:** a read past a file's mode (no file of another owner
  on the test instance); aarch64 under a Supervisor (the image runs on
  arm64 Docker, see ADR 0037 *Measured*; the test instance is amd64); a
  host without AppArmor (the warning is held by
  `TestServedStatusNamesTheConfinement`).

## Better than others, better than before, the right cut

- **Than others:** ha-mcp and Core's `mcp_server` ship no profile of
  their own (unverified: the comparison read is not done); here the
  process holds one capability, executes one file and writes one
  folder, on a platform that turns seccomp off for every App, and it
  says on its own page whether that holds.
- **Than before:** the measured table above.
- **The split:** the profile holds what the code cannot hold against
  itself, a server taken over; the floor in code stays for the paths a
  profile cannot tell apart, and the guards keep the list from growing
  without a review.

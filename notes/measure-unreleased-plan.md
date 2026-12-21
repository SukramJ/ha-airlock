# Plan: measuring an unreleased build on the test instance

Fable's plan, 2026-12-21, at ha-airlock `23cba8b`. Not yet spot-checked by
the coordinator. The Supervisor was read at `../supervisor` @`f5fedf8`;
`git diff --stat 6ebc26e f5fedf8 -- supervisor` is empty (the eight
commits between touch no file below `supervisor/`), so every line below
is also that of `6ebc26e`, the commit ADR 0039 cites. Supervisor paths
are relative to `supervisor/`. Core was read at `../core` @`357c709e39a`.
No instance was touched; nothing here is measured.

## The problem

ADR 0039 made the repository the only channel. Its decision 5 keeps a
`measure/<x>` branch whose App folders copy the sources and build them.
That is another repository for the Supervisor, so another slug and a
fresh `/data`: it cannot put the new binary on the installed App's data
directory (audit log, rule store, lineage file, journal, credential,
OAuth clients), which is what a migration and ADR 0037's "the format
only grows" need. ADR 0040 and ADR 0042 were therefore measured only
after their release.

Wanted, on the test instance only: an unreleased build (a) fresh and
(b) on the installed App's data, and back to the release.

## Facts

### What the slug and the image are bound to

- A repository's id is the first eight hex digits of the SHA-1 of its
  address, lower-cased: `store/utils.py:12-15`, taken from the whole
  repository string at `store/repository.py:66`. *Inferred, not read
  here:* that `#branch` is part of that string (ADR 0039 *Context* states
  it and the instance showed `816cd011` for the address without branch).
- An installed App pulls or builds by one key: `need_build` is "`image`
  is not in the config" (`apps/model.py:722-724`); the image name is the
  config's `image` with `{arch}` filled, else
  `<repository>/<arch>-addon-<slug>` (`apps/model.py:983-997`).
- The installed version and image are the App's stored data:
  `apps/app.py:648-651` (`persist[ATTR_VERSION]`), `:943-946`. A start
  runs `image:version` (`docker/app.py:748`) and **does not pull**:
  `docker/interface.py:545-557` creates the container from the local
  image and reports a missing one as an error. No digest, signature or
  attestation is read on that path.
- On a Supervisor start, `load()` inspects `image:version` locally and
  only compares the architecture (`docker/interface.py:612-643`); it
  pulls only when the image is missing (`apps/app.py:528-556`). It then
  overwrites the stored image with the config's (`apps/app.py:567`): a
  stored image name cannot be overridden.
- An update is offered when the installed version **differs** from the
  store's (`apps/app.py:653-657`); it runs alone only with `auto_update`
  (`:705-707`).

### What the Supervisor's API offers for another version

- Install and update take the store's version and image and nothing
  else: `apps/app.py:1232-1234`, `:1367`. `grep -n
  "ATTR_IMAGE\|version\|force" api/store.py` finds no request body that
  names a version or an image.
- `POST /apps/{app}/rebuild` (`api/__init__.py:841`) refuses when the
  installed version is not the store's (`apps/manager.py:415-416`) and,
  without `force`, an image-based App (`:417-418`); with `force` it
  removes the image and pulls `image:version` again
  (`apps/app.py:1440-1450`). It is a way *back* to the registry's image,
  never a way to another one.
- The `/docker/*` API holds info, options, registries and a storage
  reset (`api/__init__.py:1141-1150`): no pull, tag or load. An App
  reaches the Docker socket only with `docker_api` **and** protection
  off (`docker/app.py:681-682`).
- A local App (`/addons`, repository `local`, `store/data.py:127-130`)
  has the slug `local_<slug>` (`<repository>_<slug>`,
  `store/data.py:243`): another App, fresh data, like a branch.

### What a backup carries, and what a restore does with it

- An App's part of a backup is one inner tar named by the slug
  (`backups/backup.py:697`), found again by that name
  (`:637-646`, `:744-750`) and restored into the App of that slug,
  installed or not (`apps/manager.py:431-454`). **A backup is tied to
  the slug**; it does not move to a measurement slug unless its tar is
  rewritten.
- Its `addon.json` holds the App's stored data, the **whole system
  config as installed**, the version and the state
  (`apps/app.py:1905-1910`), validated on restore by `SCHEMA_APP_BACKUP`
  (`apps/validate.py:684-692`); a version is any string
  (`validate.py:120-128`, `AwesomeVersion(value)`).
- A restore (`apps/app.py:1955-2096`):
  1. writes the backup's user and system config as the App's, the image
     computed from the backup's system config (`:2011-2014`,
     `apps/data.py:63-71`) — **neither is compared with the store**;
  2. if `image:version` is not present locally (`:2023`,
     `docker/interface.py:412-417`): **loads `image.tar` from the
     backup when the tar holds one** (`:2026-2029`), else pulls
     `image:version` (`:2031-2035`); a failed load or pull is suppressed
     (`with suppress(DockerError)`), and the start fails later;
  3. if present at another version, updates to the backup's (`:2036-2042`);
  4. replaces `/data` and the App's config folder by the backup's
     (`:2045-2061`), loads the backup's `apparmor.txt` as the App's
     profile (`:2072-2078`), and starts the App if the backup says it
     ran (`:2094-2095`).
- A backup *writes* `image.tar` only for a locally built App
  (`apps/app.py:1923-1924`); the restore *reads* it for any App.
  `import_image` expects exactly one image in the tar
  (`docker/manager.py:1318-1329`).
- An administrator creates, uploads, downloads and restores backups
  through Core: `components/hassio/http.py:54-55` @`357c709e39a`
  (`backups/<slug>/download`, `/restore/partial`, `backups/new/upload`),
  and `supervisor/api` over the WebSocket
  (`components/hassio/websocket_api.py:114-117`), which the measurement
  drivers already use (`.measure/m42b/main.go:282`). A partial restore
  names the Apps (`api/backups.py:145-151`).

So the Supervisor has exactly one documented path that puts a named
version of an App with a named `/data` on an existing slug without
asking the store or a registry: **the restore of a backup**.

### This repository

- `internal/build/version.go:10`: the binary reports `build.Version`,
  set by `-ldflags` from `BUILD_VERSION` (`Dockerfile:16`, `:21`), else
  `0.0.0-dev`. There is no commit field. It reaches the MCP server
  (`cmd/ha-airlock/serve.go:553`), the page's status (`:577`,
  `internal/panel/api.go:250`) and `ha-airlock version`
  (`cmd/ha-airlock/main.go:158`).
- `.github/workflows/release.yml`: runs on tags `v*` only (`:14`),
  refuses a version not `x.y.z`, runs the gate (`:75`), pushes
  `ghcr.io/sukramj/ha-airlock-<arch>:<version>` and attests it (`:119`).
  `ci.yml:148` builds the same `Dockerfile` for both platforms without
  pushing, cross-compiled (no emulation: the last stage only copies).
- `TestAReleasedVersionHasItsChangelogSection`
  (`internal/repoguard/release_test.go:23`) and CI's job `addon`
  (`ci.yml:156-176`) hold `addon/config.yaml` to a released version.
  `addon/DOCS.md:63-70` tells an owner to verify an image against
  `release.yml` as the signer.
- ADR 0041: an App that finds a user `ha-airlock` and no credential in
  `/data` stops. A fresh `/data` beside an existing user is that case,
  on any slug.

## Options

| | Same slug, installed data | Needs | Leaves in public | Verdict |
| --- | --- | --- | --- | --- |
| **1** measurement branch, built on the device (ADR 0039, 5) | no; a backup moves only if its tar is rewritten to the other slug | copied sources, a second repository, a user of another name (ADR 0038 *Measured*) | a branch | fresh only, and not the unmodified binary |
| **2** pre-release image in the registry, named by a measurement channel | no (another address, another slug) | a workflow with `packages: write` on unreviewed code | a pulled-by-anyone image of unreviewed code under the release package, or a second package | adds a public artefact and still gives fresh data only |
| **3** swap the image under the installed version's tag | yes | Docker on the host: an App with `docker_api` and protection off, or the developer SSH port | nothing | the Supervisor reports 0.109.0 while another binary runs; config and profile of the release stay; a third-party privileged App on the instance |
| **4** `rebuild`, a local App | no (`rebuild` refuses another version; `local_*` is another slug) | — | — | no way |
| **5** restore of a rewritten backup: the installed App's backup, its version renamed, the image carried as `image.tar` | **yes**, and fresh by emptying `data/` | the admin token; a local `docker buildx build` | **nothing**: no branch, no tag, no registry write | recommended |

Option 5 in one sentence: take a backup of the installed App, rewrite
`addon.json` to the measured version, add the locally built image as
`image.tar`, upload, restore; restoring the untouched backup is the way
back, and it brings the data of before with it.

## Decisions

**D1. The mechanism.** Options: 1, 2, 3, 5 above. **Chosen: 5** — *by
default (recommendation)*. It is the only one that gives both (a) and
(b) on the real slug, uses only the Supervisor's documented API, and
publishes nothing. It replaces ADR 0039's decision 5, which the owner
decided as part of that ADR: the replacement is named in ADR 0043 and in
the status so the owner can object. It reopens no scope boundary: the
store still offers releases only and nothing is built on a user's
device.

**D2. Where the image comes from.** (i) Built locally from a clean work
tree and carried in the backup; (ii) built and pushed by a workflow.
**Chosen: (i)** — *by default*. (ii) puts unreviewed code under
`ghcr.io/sukramj/` for anyone to pull and needs a new workflow with
write access to packages; it buys only "built by the release's runner",
which the measurement after a release covers anyway. With (i) a
pre-release **cannot** reach the store, a user or the registry, because
it is never pushed: the invariant holds by construction, not by a check.

**D3. The version string.** `0.0.0-m.<sha12>`, the commit of the clean
tree it was built from — *by default*. It is not `x.y.z` (so
`release.yml:46` and the guard would refuse it as a release), claims no
place in the order of releases, is a valid image tag, and continues
`0.0.0-dev` / `0.0.0-ci`. A dirty tree is refused, not marked. The
image's tag is `ghcr.io/sukramj/ha-airlock-<arch>:0.0.0-m.<sha12>`,
existing only in the instance's Docker; no attestation exists for it,
so `gh attestation verify` (DOCS.md) fails on it.

**D4. Tracked tool.** The rewrite is a pure package `internal/measure`
with tests; the driver is `tools/measure` (a `main` outside `cmd/`, so
the `Dockerfile`, which copies `cmd` and `internal`, never builds it) —
*by default*. Untracked drivers under `.measure/` are how the way got
lost once. Standard library and `internal/hacore` only; no dependency.

**D5. Which instance.** The tool takes address and token from
`.ha-test.cred` and has no flag for another — *by default*. A restore
replaces an App's data; on the owner's instance that is a write that
needs the owner (CLAUDE.md), and this tool is not the way to ask.

**D6. Fresh, and the way back from it.** Fresh is the same restore with
`data/` and `config/` emptied, after the Core user `ha-airlock` was
deleted (else ADR 0041 stops the App, which is itself a measurement
worth keeping as the control). The untouched backup then holds a
credential for a deleted user. Chosen — *by default*: the backup **B0**
is always taken as a partial backup with Home Assistant included, and
the way back from a *fresh* run restores Home Assistant too. *Unverified:*
that Core's part of a backup brings the user back (Core's backup
content was not read); M4 measures it. If it does not, the instance is
left fresh on the release (uninstall, delete the user, install) and the
hand-over says so.

**D7. A build that changes `addon/config.yaml` or `apparmor.txt`.** The
first cut carries the version, the image and the data and **refuses**
such a build (it compares both files with the installed release's tag),
saying what is not performable — *by default*. The second cut overlays
them: the system config from the branch's `config.yaml`, the profile
from `apparmor.txt` with the name the Supervisor gives it. *Not read:*
`supervisor/utils/apparmor.py` (how the profile is renamed at install);
Fable reads it before that cut is built. No convention is substituted.

No decision here needs the owner by the wizard's criteria (no scope
boundary, nothing hard to reverse, D1 not close). One is surfaced
because it amends an owner-decided ADR: **D1**.

## Design

`internal/measure` (pure, no I/O beyond the readers and writers given):

- `Rewrite(dst io.Writer, src io.Reader, plan Plan) error`. Reads the
  outer backup tar, copies every member but two unchanged, and rewrites
  `backup.json` (a new backup slug and name `measure <version>`, the
  App's listed version) and the inner `<app-slug>.tar.gz`:
  `addon.json` gets the version at its three places (top level,
  `user.version`, `system.version`), `user.auto_update: false` (the
  store offers the release as an "update", `apps/app.py:653-657`), state
  `started`; `image.tar` is added; with `Plan.Fresh` the members under
  `data/` and `config/` are dropped. Every other member is copied byte
  for byte.
- It refuses: a protected or uncompressed backup it does not read
  (`backup.json`'s `protected`, `compressed`); a version of the form
  `x.y.z`; an inner tar for another slug than the one asked; an
  `addon.json` whose `system.image` is missing (a locally built App); a
  key it expected and did not find. It never guesses a layout:
  *unverified* is that an unprotected inner tar is a plain gzip tar
  (securetar is a dependency, not in the tree read); the rewrite reads
  B0 first and stops with what it found if that is not so.

`tools/measure` (the driver; subcommands, each one step, each printing
what it read back):

1. `build`: refuses a dirty tree; `docker buildx build --platform
   linux/amd64 --build-arg BUILD_VERSION=<v> --build-arg
   BUILD_ARCH=amd64` with the labels of `release.yml:100-108`, `--tag
   ghcr.io/sukramj/ha-airlock-amd64:<v> --output type=docker,dest=…`
   (the parameters are `ci.yml:148`'s and `release.yml`'s, read, not
   composed). No `--push` exists in the tool.
2. `backup`: `POST /backups/new/partial` with the App and Home
   Assistant, unprotected; downloads B0; records the installed version,
   the audit head, the rule set's hash.
3. `put [--fresh]`: rewrites B0, uploads, restores partially with the
   App only; waits for the start; reads the three versions (M0).
4. `back [--with-core]`: restores B0; reads the three versions.
5. `clean`: deletes the uploaded backup and B0 on the instance, and the
   measured image is removed by the Supervisor's own cleanup at the
   restore (`apps/app.py:2035`, `docker/app.py:997-1028`; *unverified*
   for the update branch `:2036-2042`, which calls no cleanup — M3
   reads `/docker/info` or leaves it named).

## Guards

| Guard (package) | Holds | Bite line |
| --- | --- | --- |
| `TestRewriteNamesTheMeasuredVersionAtEveryPlace` (`internal/measure`) | top level, `user.version`, `system.version`, `backup.json` | the assignment of `user.version` removed: red, "user.version is 0.109.0" |
| `TestRewriteKeepsEveryOtherByte` | `data/` and all other members equal by hash; with `Fresh`, none under `data/` | the copy of one member skipped |
| `TestAMeasuredVersionIsNeverAReleaseVersion` | `Rewrite` and `build` refuse `x.y.z` | the check removed: `0.110.0` passes |
| `TestRewriteRefusesWhatItDoesNotRead` | protected, uncompressed, other slug, no `system.image` | each refusal removed in turn |
| `TestRewriteTurnsAutoUpdateOff` | `user.auto_update` false | the line removed |
| `TestTheServerDoesNotLinkTheMeasurementTool` (`internal/repoguard`, on the pattern of `watch_import_test.go:26`) | no package under `cmd/` imports `internal/measure` | an import added to `cmd/ha-airlock/serve.go` |
| `TestTheMeasurementToolPushesNothingAndNamesNoInstance` (`internal/repoguard`) | `tools/measure` holds no `--push`, no `docker push`, no address flag; reads `.ha-test.cred` only | `--push` added; a `-url` flag added |
| unchanged: `TestAReleasedVersionHasItsChangelogSection`, CI `addon` | `addon/` is not touched by a measurement | — |

No workflow is added, so there is no workflow guard to write.

## Measurement (test instance; nothing on the owner's)

- **M0, the mechanism.** After `put`: `/addons/<slug>/info` version, the
  page's status version and the MCP `serverInfo` version all read
  `0.0.0-m.<sha12>`; before, all read `0.109.0`. Two sources: the
  Supervisor's comes from `addon.json`, the binary's from the image's
  `-ldflags`. **Controls:** (1) the tag does not exist in the registry
  (`docker manifest inspect` not found), so the start can only come
  from the load; (2) the same rewritten backup **without** `image.tar`
  restored once: the App must not start (`apps/app.py:2031-2035`
  suppresses the failed pull). Were the image pulled or the old one
  kept, (2) would start and the binary would still say `0.109.0`.
  *Limit:* the binary says what the build was told; that the image is
  the tree at `<sha12>` rests on the tool's clean-tree check, not on a
  measurement.
- **M1, the installed data.** After `put`: the audit chain verifies and
  continues from the head recorded at `backup` (not from record 1); the
  rule set's hash is `d7dde98…` as recorded; the log says the
  provisioned user was found, not created; the slug is unchanged.
  **Control:** M2.
- **M2, fresh.** `put --fresh` with the user left in Core: the App stops
  with `ErrUserExists` and the notification (ADR 0041). With the user
  deleted: a chain from record 1, a user created, no rule set.
- **M3, back.** `back`: three versions `0.109.0`; the audit head is the
  one recorded at `backup`; the records the measured build wrote are
  absent (the data is B0's). `/store/apps/<slug>` reads
  `version_latest` `0.109.0` at every step. Images left on the host are
  read or named unread.
- **M4, back from fresh.** `back --with-core`: the user of B0 exists and
  the App starts with its stored credential. If not: D6's fall-back,
  recorded.
- **Not performable here:** aarch64 (the instance is amd64); a build
  that changes `config.yaml` or the profile (D7, first cut); a protected
  backup.

## Docs

- **ADR 0043** "An unreleased build is measured by a restore": replaces
  ADR 0039 decision 5; facts above with their lines; *Measured* M0–M4;
  the three-questions section. ADR 0039 gets a one-line pointer at
  decision 5.
- `CLAUDE.md`: the release paragraph names the tool in one sentence;
  `internal/measure` and `tools/` in the structure.
- `notes/measuring-unreleased.md`: the runbook (five commands, what each
  reads back). `notes/decisions.md`: D1–D7, one line each.
  `notes/handover.md`: the gap closed.
- No `CHANGELOG.md` entry (nothing user-visible), no `docs/` page beside
  the ADR.

## The coordinator's spot-check (2026-12-21, Opus)

Read at `f5fedf8`: `apps/app.py:2011-2042` (the restore writes the
backup's user and system config, then asks `instance.exists()`),
`docker/interface.py:412-417` (`exists` inspects `image:version`),
`docker/app.py:212-214` (the instance's version is the App's),
`apps/app.py:648-650` (the App's version is `persist[version]`, which
`data.restore` replaced with the backup's `user`), `apps/app.py:1905-1910`
(the backup writes `persist` as `user`). So the rewrite of `user.version`
decides whether the restore loads `image.tar` or updates by a pull; the
design rewrites it, and `TestRewriteNamesTheMeasuredVersionAtEveryPlace`
guards it. `apps/manager.py:415-418` (rebuild refuses another version)
and `docker/interface.py:545-557` (a start inspects nothing) read as
cited.

## PR cut

1. **This plan** (with the coordinator's spot-check of the restore
   lines, `apps/app.py:2011-2035`).
2. **The tool:** `internal/measure`, `tools/measure`, the guards with
   bite proofs. Opus implements (`impl` for the pure package; the
   driver in the coordinating session, it holds an admin token). No
   security path of the server is touched.
3. **Measured:** M0–M4 run by the coordinator; ADR 0043, the pointer,
   `CLAUDE.md`, the runbook, the hand-over. Fable reads the ADR once
   against this note.
4. **Later, when a build needs it:** D7's overlay, after the read of
   `supervisor/utils/apparmor.py`.

## Open risks

- **The backup layout is the Supervisor's, not an API contract.** A
  Supervisor update may move it; the rewrite then refuses (it reads
  before it writes) and the measurement is not performable until the
  tool follows. Accepted for a test-instance tool.
- **Unverified, measured in PR 3:** the inner tar's plain form; that
  Docker loads buildx's `type=docker` tar as one image
  (`docker/manager.py:1324`); that a restore over a running App with
  the same slug raises nothing else (`_validate_availability`,
  `apps/app.py:2007`, was not followed further); the upload of a backup
  whose slug is new; Core's users in Core's part of a backup (D6).
- **A measured build that grows a format** leaves data the release
  cannot read; the way back is B0, never the store's "update" — the
  runbook says so, and `auto_update` is off in the rewritten backup.
- **The store shows an update** while a measured build runs. It is
  true, and it is one more way back for a build that changed no format.
- **Decision 5's one use** (ADR 0038, two profiles side by side under
  different slugs) is not covered: Apps that must coexist still need
  slugs of their own. ADR 0043 keeps the branch for that case only.

## Better than others, better than before, the right cut

- **Than others:** ha-mcp ships a pre-release as a second App, slug
  `ha_mcp_dev`, with a pushed image of its own
  (`../ha-mcp/homeassistant-addon-dev/config.yaml:3-4, 23` @`aab8f38f`):
  an image anyone can pull, on a slug of its own, so with data of its
  own. Here nothing leaves the owner's machine and the instance, and the
  build meets the data it will meet at the update. The owner's other
  Apps were not read for this.
- **Than before:** decision 5 needed copied sources, a second
  repository, a binary changed to use another user, and still could not
  run on the installed data; two ADRs were measured only after their
  release. Now the unmodified binary runs on the real slug with the real
  data before the release, and the state of before comes back by one
  restore.
- **The cut:** the release path is untouched (no workflow, no tag form,
  no change under `addon/`): the store's invariants hold because a
  measured build is never published, not because a check tells it from
  a release. The Supervisor does what it documents (restore a backup);
  the only new thing is a pure function with tests, kept out of the
  image by where it lives and out of the server by a guard.

## Measured, and what changed against the plan (2026-12-21)

The results are in ADR 0043 *Measured*. What differed from the design:

- **The image is saved with `docker save`, not buildx's `type=docker`
  output.** Its archive (one `RepoTags` entry) was loaded by the restore.
  The unverified point about buildx's tar is moot.
- **The control uses a version whose image exists nowhere**
  (`0.0.0-m.000000000000`). After the first `put` the build's own image is
  on the host, so a control that drops `image.tar` from the same version's
  backup would start and prove nothing.
- **The rewritten backup holds the App alone.** `homeassistant` is null,
  and the other members are dropped and named. The upload is the App's
  size, not B0's.
- **A fresh run has the default rule set,** `read-everything`
  (`internal/rulestore/rulestore.go:115`), not "no rule set".
- **`back -core` races Core's restart.** The App started at once found
  no Core and stopped. The tool waits for Core and starts the App again.
- **Verified that were unverified:**
  - the inner tar is a plain gzip tar;
  - an uploaded backup with a new slug restores;
  - Core's part of B0 brings the user `ha-airlock` back.

## Fable's read of the tool's PR, and what changed

- **Citations:** all in the ADR hold. In the code, `release.yml:100-108`
  becomes `:108-115`.
- **High:** a failed restore was printed, and `status` returned nil. Now
  `put` and `back` fail unless the Supervisor and the binary read the
  expected version, and `control` fails if the App started.
- **Medium:**
  - `backup` overwrote B0. It now refuses while a B0 is recorded, or while
    a measured build is installed.
  - `back -core` started the App once Core answered. It now also waits
    for the Supervisor's backup jobs (`supervisor/backups/manager.py:751-779`).
- **Low:** the ADR's unbacked statements are removed or cited ("sorts
  below every release" dropped; the images left on the host "not read";
  the store's update is `version_latest`, measured; the profile is the
  backup's, `apps/app.py:2072-2078`).
- **Measured again:** see ADR 0043 *Measured*.


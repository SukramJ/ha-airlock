# ADR 0043: An unreleased build is measured by a restore

- **Status:** accepted, 2026-12-21 (the plan
  [`notes/measure-unreleased-plan.md`](../../notes/measure-unreleased-plan.md),
  the runbook [`notes/measuring-unreleased.md`](../../notes/measuring-unreleased.md))
- **Decided by:** default, as recommended (D1–D7 of the plan,
  `notes/decisions.md`, 2026-12-21)
- **Amends:** ADR 0039, decision 5 (kept only for Apps that must run
  side by side)

## Context

- Since ADR 0039 the store offers releases only. A merge to `main` reaches
  no installed App, so ADR 0040 and ADR 0042 could only be measured after
  their release.
- ADR 0039 decision 5 left a `measure/<x>` branch whose App folders build
  the sources. A branch is another repository, and the Supervisor knows a
  repository by a hash of its address
  (`supervisor/store/utils.py:12-15` @6ebc26e). So the branch gets another
  slug and a fresh `/data`, and a second Core user, which ADR 0041 stops
  beside the first. It cannot measure a build on the installed App's audit
  log, rule set, lineage file, journal and user. That is the case a
  migration and ADR 0037's "the format only grows" need.
- The Supervisor's restore of an App (`supervisor/apps/app.py:1955-2096`
  @f5fedf8; `git diff 6ebc26e f5fedf8 -- supervisor/` is empty):
  - It writes the backup's user and system configuration as the App's,
    without comparing them with the store (`:2011-2014`,
    `apps/data.py:63-71`).
  - It loads the backup's `image.tar` when `image:version` is not present
    (`:2023-2029`; the version is `persist[version]`, `apps/app.py:648-650`,
    `docker/app.py:212-214`, `docker/interface.py:412-417`). Otherwise it
    pulls (`:2031-2035`).
  - It replaces `/data` by the backup's (`:2045-2061`) and starts the App
    (`:2094-2095`).
  - A start inspects nothing about the image (`docker/interface.py:545-557`).
  - A rebuild refuses another version (`apps/manager.py:415-418`).
- An administrator downloads, uploads and restores backups through Core
  (`homeassistant/components/hassio/http.py:52-55` @357c709e39a).

## Decision

1. **An unreleased build is restored, not installed.** A backup of the
   installed App (B0) is rewritten:
   - the version at its three places in `addon.json` (`version`,
     `user.version`, `system.version`) and in `backup.json`;
   - `user.auto_update` off, the state `started`;
   - the build's image added as `image.tar`;
   - for a fresh run, `data/` and `config/` emptied.

   The rewritten backup is uploaded and restored for the App alone. B0
   restored is the way back. The slug is the installed App's, and so is
   the data unless the run is fresh.
2. **The version is `0.0.0-m.<sha12>`,** the commit of a clean tree. It is
   never of the form `x.y.z` that `release.yml` and
   `TestAReleasedVersionHasItsChangelogSection` take for a release.
3. **The image is built locally and never pushed.** It is built with
   `release.yml`'s build arguments and labels, saved with `docker save`
   and carried in the backup. No workflow, branch, tag or registry tag
   exists for it, and no attestation, so `gh attestation verify` fails on
   it. A pre-release cannot reach the store or a user because there is
   nothing to reach them with.
4. **The tool is tracked and bounded.**
   - `internal/measure` is the pure rewrite. It refuses what it was not
     built to read: a protected or uncompressed backup, another slug, a
     locally built App, versions that disagree, a version of another form.
   - `tools/measure` is the driver (`build`, `backup`, `put [-fresh]`,
     `control`, `back [-core]`, `status`, `clean`). It holds the test
     instance's address as a constant and reads `.ha-test.cred`. It has no
     flag for another instance: on the owner's instance a restore is a
     write the owner names.
   - `put` refuses a build whose `addon/config.yaml` or
     `addon/apparmor.txt` differs from the installed release's tag. The
     restore writes the backup's system configuration
     (`apps/app.py:2011-2014`) and loads the backup's `apparmor.txt`
     (`:2072-2078`), so the installed ones stay. That measurement is not
     performable this way.
5. **ADR 0039 decision 5 stays for one case:** Apps that must run side by
   side under slugs of their own (ADR 0038's two profiles).

Guards:
- `TestRewriteNamesTheMeasuredVersionAtEveryPlace`
- `TestRewriteKeepsEveryOtherByte`
- `TestAMeasuredVersionIsNeverAReleaseVersion`
- `TestRewriteRefusesWhatItDoesNotRead`
- `TestRewriteTurnsAutoUpdateOff`
- `TestTheNegativeControlCarriesNoImage`

The six above are in `internal/measure`. Two more are in
`internal/repoguard`:
- `TestTheServerDoesNotLinkTheMeasurementTool`: no package outside
  `tools/` imports `internal/measure`.
- `TestTheMeasurementToolPushesNothingAndNamesNoInstance`: no literal asks
  to push, the only flags are `fresh` and `core`, and the only address is
  the test instance's.

Each guard was seen red with its line removed, then green again.

## Measured

On the test instance (Home Assistant OS, amd64, Supervisor 2026.12.4,
Core 2026.12.3), 2026-12-21, installed 0.109.0, build
`0.0.0-m.567b4b26fa93`, first by hand and then with the tool:

- **Layout.** The backup is an outer tar holding `backup.json`,
  `homeassistant.tar.gz` and `<slug>.tar.gz`. The inner archive is a plain
  gzip tar holding `addon.json`, `apparmor.txt`, `data/` and `config/`.
  `addon.json` holds the version at the three places. `docker save`'s
  archive (one `RepoTags` entry) loads.
- **M0, the build runs.** After `put`, the Supervisor reads
  `0.0.0-m.567b4b26fa93`, and so does the binary's `/api/v1/status`, whose
  version comes from the image's `-ldflags`. Before and after `back`, both
  read `0.109.0`. The store's `version_latest` reads `0.109.0` throughout.
  - **Control:** a backup naming a version whose image exists nowhere
    (`0.0.0-m.000000000000`) and carrying no image does not start. The
    Supervisor logs "Image … does not exist" and raises `missing_image`,
    which `back` dismisses. So the start comes from the image carried, not
    from a pull and not from the image installed before.
- **M1, the installed data.** On the build:
  - the rule set's hash is `d7dde98…` as recorded at `backup`;
  - the audit log continues at its head (seq 39, 2026-12-20);
  - the user is the installed one (`27a6ad1a…`, `created=false`);
  - the watcher's baseline is current (`pending=0`).
  - **Control:** M2.
- **M2, fresh.** With the user left in Core, the build stops with ADR
  0041's error naming `27a6ad1a…`. So `data/` was really emptied. With the
  user deleted, a user is created (`created=true`) and the audit log
  starts again; the rule set is the default one
  (`internal/rulestore/rulestore.go:115`).
- **M3, M4, back.** `back` restores B0 and reads `0.109.0` twice.
  `back -core` brings Core's users back: `27a6ad1a…` exists again and the
  fresh run's user is gone. Core restarts during that restore, and the App
  the Supervisor starts at the same time stops because it finds no Core.
  `back -core` therefore waits for Core and starts the App again, which
  then starts with B0's credential (`created=false`).
- **Again, after Fable's read** (build `0.0.0-m.eff247a54383`): the tool
  now fails unless both versions read back as expected, and it does:
  - `put` exits 0;
  - `control` exits 0 because the control holds;
  - a second `backup` is refused while B0 is recorded;
  - `back -core` waits for Core and for the restore job, starts the App,
    and ends on `0.109.0` with the user `27a6ad1a…` (`created=false`) in
    one step.
- **Not measured:**
  - whether the measured image is removed from the host after `back`
    (no way to list the host's images was read);
  - aarch64;
  - a protected backup;
  - a build that changes `config.yaml` or the profile (refused).

## Consequences

- An unreleased build is measured before its release, on the installed
  App's data, and the release then needs only a check that the published
  image is the one measured.
- The backup's layout is the Supervisor's, not a contract. A Supervisor
  that changes it makes the rewrite refuse, and the measurement is not
  performable until the tool follows.
- While a build runs, the store's `version_latest` names the release
  (measured), so the App can be updated to it. That is safe only for a
  build that changed no format; the way back is `back`.

## Better than others, better than before, the right cut

- **Than others:** ADR 0039's comparison targets publish releases from
  the repository in the same way. How they measure a build before its
  release was not read. This ADR measures the build where it will run:
  the same slug, the same data and the same user, through the
  Supervisor's own restore.
- **Than before:** decision 5 gave a fresh App beside the installed one
  and a second user that ADR 0041 stops. Now one restore puts the build
  on, and another takes it off.
- **The cut:** the store stays releases only, and the measurement stays a
  test-instance tool. The rewrite is pure and guarded. The driver talks to
  one instance and pushes nothing.

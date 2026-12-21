# ADR 0039: The repository is the App's channel

- **Status:** accepted, 2026-12-19
- **Decided by:** the owner ("Release und deploy sollte doch wie bei
  meinen anderen HA-App-Projekten funktionieren. Unter
  https://github.com/SukramJ/ha-airlock sollte der Release Kanal sein")
- **Replaces:** decision H5 of `notes/release-hardening-plan.md` (the
  branch `release` as the channel) and the channel job of 0.105.0/0.105.1

## Context

- 0.105.0 and 0.105.1 were published on a branch `release`, written by
  the release workflow, which users added as
  `https://github.com/SukramJ/ha-airlock#release`; the repository without
  the branch was a development channel the Supervisor built from source.
- The owner's other App projects (go-ha2fabric, go-keba2mqtt, and their
  kin) are one channel: the repository itself, the App in `addon/`,
  `addon/config.yaml` naming `image: …-{arch}` and the newest release's
  version, the image built and attested on the tag
  (`go-ha2fabric/addon/config.yaml`, `.github/workflows/addon-image.yml`).
- The Supervisor takes every `config.*` below a repository, outside
  dot-folders and `rootfs`, for an App (`supervisor/store/data.py:153-166`
  @6ebc26e), the config's folder being the App's (`:280`), from which it
  reads the translations, `apparmor.txt`, `DOCS.md`, `README.md` and
  `CHANGELOG.md` (`:51-78`, `apps/model.py:753-765, 906`). That folder is
  the build context of a local build (`apps/build.py:220, 263-278`),
  which runs only where `image` is not set (`apps/model.py:721-724`);
  with `image` it pulls that image at the
  version (`apps/model.py:984-991`, `docker/app.py:842-845`). A
  repository is known by a hash of its address (`store/utils.py:12-15`),
  so the address without `#release` keeps the repository `816cd011` it
  had as the development channel, and with it the App's slug.

## Decision

1. **One channel, the repository.** Users add
   `https://github.com/SukramJ/ha-airlock`. The App is `addon/`:
   `config.yaml`, `apparmor.txt`, `DOCS.md`, `README.md`, a short
   `CHANGELOG.md` per release, `translations/`. `repository.yaml` and
   the `Dockerfile` stay at the root, which is the image's build context.
2. **The store offers releases only.** `addon/config.yaml` names `image:
   ghcr.io/sukramj/ha-airlock-{arch}` and the newest release's version;
   the version changes only in a release commit. The Supervisor pulls,
   it builds nothing; there is no development channel. Guard:
   `TestAReleasedVersionHasItsChangelogSection` (a version not of the
   form `x.y.z`, or one without its section in either changelog, fails;
   bites: `0.106.0-dev`, `0.105.9`).
3. **The tag publishes.** `release.yml` refuses a tag that is not on
   `main`, does not name `addon/config.yaml`'s version, is not newer than
   every earlier tag, is not the commit that set the version (its parent
   names it already), or whose changelog sections are missing; then the
   gate, then one attested image per architecture. A pull request that
   changes `addon/config.yaml`, `addon/apparmor.txt` or
   `addon/translations` without changing the version fails CI (the job
   `addon`): a new install reads those from `main`
   (`apps/app.py:1229`), so they move only with a release. Tags `v*` are held by
   a ruleset: only an administrator creates, moves or deletes one.
4. **The branch `release` is removed** once the first release of this
   layout is out and the test instance installs from the repository.
5. **Measuring an unreleased build** stays a `measure/<x>` branch whose
   App folders copy the sources and build them (ADR 0038 *Measured*).
   *Amended by ADR 0043:* a build is measured on the installed App by
   restoring a rewritten backup. The branch is kept only for Apps that
   must run side by side.

## Consequences

- Between the release commit's merge and the images' push (the gate and
  two builds, about ten minutes) the store offers a version it cannot
  pull yet; an update in that window fails and succeeds when tried again.
  The tag goes on the release commit at once.
- A merge to `main` changes no installed App until a release. The rule
  "every PR raises the version with `-dev`" ends (CLAUDE.md).
- An App installed from `#release` (only the test instance's) is another
  App: it is replaced by one from the repository, with fresh data.

## Better than others, better than before, the right cut

- **Than others:** the owner's other projects work this way, and so do
  ha-mcp's and OpenCCU's release Apps (`homeassistant-addon/config.yaml`
  with `image:`); one shape across the owner's repositories is the
  argument, not a novelty.
- **Than before:** one address for users instead of two; nothing the
  Supervisor builds on a user's device; no branch that a workflow writes
  and that a ruleset on a user's repository cannot reserve to it.
- **The cut:** the repository is the channel, the tag is the release,
  the image is the artefact. Development builds are a measurement
  branch's business, not the store's.

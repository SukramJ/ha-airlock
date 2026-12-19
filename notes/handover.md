# Hand-over

The state a fresh session starts from. Rewritten at each hand-over, never
appended to; the history is in git.

## 2026-12-19: ADR 0039, the repository is the channel; 0.106.0 released

- **Done:** #355 (ADR 0039: the App in `addon/`, `image:` and the newest
  release's version, which changes only in a release commit; the
  release job checks tag on `main`, newer than every tag, on the commit
  that set the version, tags fetched; CI job `addon` refuses a change of
  `addon/config.yaml`, `apparmor.txt` or `translations` at the released
  version), #356 + tag `v0.106.0` (release workflow green, both images
  attested and public). The branch `release` is deleted; the ruleset
  29977605 holds tags `v*` (administrators only). `DOCS.md` fixed: the
  App's user is in `system-admin`.
- **Measured on the test instance:** an install from the repository
  pulls 0.105.1 (no build, label enforced); the update to 0.106.0 pulls
  and keeps user and data (`created=false`). Test instance left with
  `816cd011_ha_airlock` 0.106.0, no `public_url`; `b6a929d5` repository
  and App removed.
- **Owner's instance** (read only by the session): the owner removed
  the development App (0.101.0-dev, 11:01) and installed 0.106.0 from
  the repository (11:40, pulled); its first start stopped on
  `ErrUserExists` (the old user `ha-airlock` without a credential), the
  old user was then deleted and the App runs (user `c2d17933…`, label
  enforced). The session wrote nothing there.
- **Open:** a fresh install beside a leftover user `ha-airlock` stops
  with `ErrUserExists`; the owner hit it. Candidate: `DOCS.md` names the
  recovery, or provisioning offers it on the page (a decision: it is the
  security path of provisioning).
- **Owner chose (2026-12-19): a rule's `clients` names a list of
  clients.** Today it is empty (every local client), one `profile`, or
  one `client` (`internal/rules/rules.go:219-250`, `docs/rules.md:142-149`);
  no ADR gives a reason for "one". The owner wants one rule for e.g. the
  local Claude Code and the remote Claude, instead of two copies. To
  keep: a remote client is opened to only by a rule that names it or its
  profile (ADR 0023); old rule sets (`client` as a string) are still read;
  the rule-set hash and the page's editor follow. A security path: Fable
  plans, the coordinating session implements, guards with bite proofs,
  measured on the test instance.
- **Owner's remote use:** the Claude desktop App's custom connector
  failed ("Keine Antwort von dieser URL"): `airlock.toonlan.de` resolves,
  in public DNS too (1.1.1.1), via `traefik-1.mm-jankowski.de` to the
  private `172.18.4.25`; from the LAN every endpoint answers correctly
  (discovery 200, `/mcp` 401 with `WWW-Authenticate`). Making it public
  is the owner's network decision. The public listener logs no request
  line (a request from here did not show): a diagnosis gap worth a look.
- **Also open:** ADR 0022 *Open*, `app_list` is class `read` in code
  (`internal/catalog/apps.go:178`), `diagnose` in ADR 0019 decision 12.
- **Next:** a fresh session: the client list (above), then
  `ErrUserExists`, then ADR 0036 *Open* (`modified_at`).
- **Lessons:** read a working caller in the owner's other repositories
  before designing distribution (H5 was the wrong shape); a filter that
  prints nothing is not "none found": print the count.

## 2026-12-19: the release and hardening slice closed; 0.105.1 released

- **Done** (plan `notes/release-hardening-plan.md`, PRs 1-6):
  #343 (CI flake: the tried value is `pin-Zq!x`, no hex string holds
  it; citation fix), #344 + #345 (ADR 0037: `entry.v`, format 1, a
  newer line refused with exit 4, the chain still checked through it;
  golden log), #346 (the AppArmor label on the page, `probe
  confinement`), #347 (ADR 0038: the allow-list profile, `init: false`,
  `dac_override`, a closed grammar for the profile and a closed key
  list for `config.yaml`), #348 (release workflow: an attested image
  per architecture, the branch `release`; forward-only, tag on `main`,
  no pre-release, `/app/LICENSES`; ci.yml builds the image), #349
  (0.105.0), #352 (0.105.1: the channel job fixed; 0.105.0's images
  exist, its channel never did), #353 (main 0.106.0-dev), and the
  *Measured* sections of ADR 0037 and 0038. The same PR (Fable's read of
  both ADRs) fixed the flake class of #339 once more: `90817` and the
  `4711xx` codes were all hex digits and turned up inside a log hash
  (CI of #353: `…f0179081738…`); each now holds a `q`, the one number
  is looked for after its colon (bite: `pin` out of the redaction).
- **Measured:** M2/M3 (profile old vs new, server under the
  allow-list, twice: after Fable's read again), M4 (install from
  `#release`: pulled, not built; label enforced; attestation verified
  both architectures with controls), M5 (0.101.0-dev's data opens
  under 0.105.1; the released binary exits 3/4/1 on intact / newer /
  broken). M1 not performable (no AppArmor lines in the host log).
- **Test instance left with:** the release App `b6a929d5_ha_airlock`
  0.105.1 (no `public_url`, rules at the default), the repositories
  `816cd011` (development) and `b6a929d5` (release); the development
  App uninstalled. No `m38*` App, user or branch is left.
- **Open for the owner:** (1) install 0.105.1 on the owner's own
  instance (H15: asked, never done by default); (2) a ruleset
  protecting `v*` tags and the branch `release` (a repository setting;
  the workflow refuses a tag off `main`, but a direct push to
  `release` is only held by review); (3) local branch
  `claude/script-run-guard`: its change is in `main` (`git cherry`
  `-`), PR #330 merged, but its tip `bb53d6a` is not the PR's head
  `500aba8`, so it was not deleted.
- **Next:** a fresh session; candidates are ADR 0036 *Open*
  (`modified_at` as the stopped-case signal) and whatever the owner
  names after the release.
- **Lessons:** simulate a workflow's git steps against a local bare
  remote before the tag (the channel job failed on the first tag); an
  uninstall takes `/data`, so measure a log before replacing its App.


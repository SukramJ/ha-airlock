# Hand-over

The state a fresh session starts from. Rewritten at each hand-over, never
appended to; the history is in git.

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


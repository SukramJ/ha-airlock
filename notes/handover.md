# Hand-over

The state a fresh session starts from. Rewritten at each hand-over, never
appended to; the history is in git.

## 2026-12-19: ADR 0040, a rule names a list of clients; 0.107.0 released

- **Done:** #359 (Fable's plan, `notes/client-list-plan.md`), #360
  (ADR 0040: `clients.client` / `clients.profile` take a string or a
  list, a union; one name stored as a string, so old sets keep bytes
  and hash; refused: an empty list, a name twice, an empty name, a
  profile beside a client; `null` leaves a name as before; the editor's
  check boxes, live, the last one disabled, a remote grant labelled).
  Guards with bite proofs in the plan; Fable's read taken (one medium,
  three lows).
- **Owner chose:** a client is named by its id, for every profile it
  holds a grant in (guarded by
  `TestServedRuleNamingAClientCountsForEachProfileItHoldsAGrantIn`).
- **Not measured:** since ADR 0039 there is no development channel to
  put an unreleased build on the test instance, so ADR 0040 *Measured*
  is open: after the next release, on the test instance, clients A
  (local), B, C (remote), rule `client: [A, B]`; control: without B.
  Also: the new binary on a 0.106.0 data directory keeps the hash. The
  page's check boxes were not tried in a browser.
- **Gap:** an unreleased build cannot be measured on the test instance
  any more (ADR 0039); a way to do it (an image tag for a branch, or a
  local App) is a decision for a coming slice.
- **Open, from before:** `ErrUserExists` beside a leftover user
  `ha-airlock` (the owner hit it); the owner's remote connector (public
  DNS points at a private address; the public listener logs no request
  line); ADR 0022 *Open* (`app_list` class); ADR 0036 *Open*
  (`modified_at`).
- **Released:** #362 + tag `v0.107.0` (release workflow green, both
  images built and attested). The test instance still runs 0.106.0.
- **Next:** update the test instance to 0.107.0 and measure ADR 0040
  (three clients of different ids need metadata documents the App can
  fetch); then `ErrUserExists`.
- **Lessons:** a local `make ci` exhausts ports in `cmd/ha-airlock`
  even in chunks of 1/8; chunks of 15 tests at `-test.parallel 4` pass.
  Capture "the bytes main stores" from a worktree of `main`, never by
  hand.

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

# Hand-over

The state a fresh session starts from. Rewritten at each hand-over, never
appended to; the history is in git.

## 2026-12-29: extended access, part 1 done (ADR 0056), part 2 begun (ADR 0057)

- **Done:** a waiting call is held for 45 s and runs when it is approved (#444);
  measured (ADR 0056, *Measured*). Unreleased.
- **Built, not wired:** the store of the work session, `internal/worksession`,
  and the audit log's field `session` (ADR 0057, *Build*, step 1).
- **Next:** step 2, the gate. A release of part 1 alone if the owner wants one.
- **What step 2 has to wire or decide:**
  - `serve` calls `worksession.Load`, and the three events go into
    `standingEvents` (`cmd/ha-airlock/backup.go`); without them `Load` is
    refused. `Sweep` runs beside the one of the approvals.
  - The gate asks `Take` where it asks for the approval, `Holds` directly before
    the send, `Created` after a creation, `Refused` for a refused write. The
    store decides by class, action and object only: a guarded entity, a move, a
    new name where control waits, content unread or with an `ask` or a message
    never reach `Take`.
  - The ends the store is told of: `EndAny` for the kill switch and the rules,
    `EndClient` for a denied call, a revocation and a change of profile.
  - The gate takes the store through an interface of its own without `Open`,
    `End` and `Acknowledge`, as it takes the rules, with a guard for it.
  - `docs/audit-log.md` names the field and the events once something writes
    them; the page's catalogue names the events (step 3).
  - An object the session created stays its own until a covered call deletes it.
    Undone on the page, or deleted or renamed in Home Assistant, another object
    can have its identifier; its deletion would then be covered without the tick
    (shown by a test of the review). Decide what tells them apart before `Take`.
  - The order of `Take` and the approval store's `Resolve`: a call denied before
    the session was opened must stay denied, and one approved by a click must
    not use up the session's numbers.
  - The intent and the outcome carry `Session` and, as approver, the `Cover`'s.
  - `Open` knows neither the kill switch nor a revocation: the page refuses to
    open a session while the switch is engaged or for a client without access
    (step 3).
- **How, for the next time:** `/tmp` has a quota that a full build can reach;
  then a linker error reads like a failed test. Set `GOTMPDIR` to a folder on
  the disk. `TestNoToolReachesTheRuleStore` is red in this working folder
  because of `.measure/m55` and `m56` (local only); in a clean checkout it is
  green. The probe is `.measure/m59/hold.sh`; the two reads behind ADR 0057
  are in `.measure/plans` (local only).
- **Test instance left:** 0.116.0 with B0's data, rule set `d7dde98…`, no
  approved client, nothing named m60, no measurement backup.

## 2026-12-29: 0.116.0, a message of fixed text (#437, ADR 0055)

- **Done:** `notify.send_message` in scripts and automations, `message` and
  `title` as fixed text, `notify` entities decided for `control`
  (`internal/content/services.go`, `shown.go`); the page says "to send it a
  message" and shows escaped letters as letters. No tool sends a message. The
  four points the issue left to decide are decided by default
  (`decisions.md`).
- **Measured** on the test instance the same day, 92a9501 by ADR 0043 against
  0.115.0: written, shown, approved, triggered, sent once with the approved
  text; a group refused (ADR 0055, *Measured*, and what is left in
  *Unverified*).
- **How, for the next time:** run `.measure/gate.sh` on a worktree of its
  own; in the main tree `TestNoToolReachesTheRuleStore` finds the probes
  under `.measure`. `put` needs the latest release installed: after a release
  commit, update the App on the instance first. The probes are
  `.measure/m59` (`send.js` listens for the message, `shot.js` takes pictures
  of the page).
- **Test instance left:** 0.115.0 with B0's data, rule set `d7dde98…`, no
  approved client, nothing named m59, no measurement backup. It takes 0.116.0
  from the store.
- **Next:** the owner chooses.

## 2026-12-24: 0.115.0, the open points of the 0.113.0 section settled

- **Done:** the public listener logs its requests
  (`cmd/ha-airlock/publiclog.go`, #435); the hook's profile measured
  (ADR 0047), refused connections compared with Core's starts (ADR 0048), the
  YAML default of older Cores read (ADR 0017), an update with the App stopped
  kept as a limit (ADR 0042).
- **Measured** on the test instance, 09fee1d by ADR 0043 against 0.114.2,
  the same requests to port 8443: 0.114.2 logs none. The build logs `/mcp`
  without a token (401), under another host (421), the metadata (200), the
  token endpoint (400) and an unknown path as `other`; markers in path, query,
  bearer, host, method and agent are not in the log. Of 22 refusals with 401
  within a minute 10 are logged, a 421 after them too, and the next minute
  says `count=12`. An approval leaves `/oauth/authorize` 303, the waiting page
  302 and `/oauth/token` 200; a tool call that succeeds leaves no line, nor
  does HTTPS spoken to the port.
- **Open:** the owner's remote connector alone: public DNS that leads to a
  public address, and the proxy. Then the App's log says what arrives
  (`docs/connecting-a-client.md`, *When a client cannot connect*).
- **Next:** the owner chooses.
- **How, for the next time:** a login shell of the SSH App prints a banner and
  waits; use `.measure/sup` for the Supervisor's API. The journal is read
  with `nsenter -t 1 -m` from a privileged container with `--pid=host`.
- **Test instance left:** 0.114.2 with B0's data, rule set `d7dde98…`, no
  approved client, no measurement backup. It takes 0.115.0 from the store.

## 2026-12-24: 0.114.2 released, #433 measured

- **Done:** `config_entries_list` replaces the values Core fills into a
  failure's text (#433, `cleanReason` in `internal/catalog/config_entries.go`);
  measured on the test instance against 0.114.1
  (`seam-hunt-reads-plan.md`, *Point 5*); then the release, tag `v0.114.2`.
- **Limit, as before:** Core also logs a failure's text, and a log line has no
  placeholders beside it: `system_log_list` replaces only what the line quotes.
- **Next:** the owner chooses; the points under *Open* of the 0.113.0 section
  stand.
- **How, for the next time:** the failing integration is kept as
  `.measure/m58` (`m58_fail`, a Core restart loads it; `entries.py` creates
  the entries, `cmp.py` compares both clients with Core). `back -core` takes it
  off again with Core's part of B0.
- **Test instance left:** 0.114.1 and Core with B0's data, rule set
  `d7dde98…`, no approved client, nothing named m58, no measurement backup.
  It takes 0.114.2 from the store.

## 2026-12-24: the measurements left from 0.113.0 done

- **Done** on the test instance, 0.114.1, no code changed: a switch renamed
  behind a wrap (ADR 0050), the ten seconds at a real Core start (ADR 0048),
  a restore with Core's part (ADR 0051), `config_entries_list` with failing
  entries and positions as titles (`seam-hunt-reads-plan.md`, *Point 5*).
- **Found, low, open:** a placeholder's value of a translated failure reaches
  a local client inside `reason`, against decision 5 of that plan
  ("placeholders never"); `internal/catalog/config_entries.go` says they stay
  out. The remote profile is not concerned.
- **Next:** recommended: replace the placeholders' values, and a reason that
  is only a key without a key's form, in `listConfigEntries`, test first
  (`TestServedConfigEntriesLeaveRebuilt` with the value in its reason). Then
  the points under *Open* of the 0.113.0 section.
- **How, for the next time:** `.measure/m57` holds the Core process at the
  moment its port listens, `.measure/m57r` renames a wrapped switch and calls
  at once. A template switch is refused as an entity that acts on others: use
  the demo's switches. More than about 30 calls in a row end the client (ADR
  0052).
- **Test instance left:** 0.114.1 and Core with B0's data, rule set
  `d7dde98…`, no approved client, nothing named m57, no measurement backup.

## 2026-12-24: the open measurements of ADR 0047 and 0054 done, #429 taken back

- **Done:** measured on the test instance: a kill at each step of a rotation,
  a restore whose boundary is in a later segment, how long the background
  check takes (ADR 0054, *Measured* 10 to 12), and a listener that fails
  during a backup (ADR 0047, *Measured*, second run).
- **#429 is taken back, the owner's choice:** a backup under way when a
  listener fails loses the App whether the snapshot stays or not, and one
  left goes into the next backup of the stopped App. The server behaves as in
  0.114.1, now with a test. `main` holds nothing unreleased that a user sees,
  so there is no 0.114.2.
- **Next:** the owner chooses. Recommended: the measurements left from
  0.113.0 (`config_entries_list` with a failing entry, the dashboards at a
  Core start, a renamed switch behind a wrap); then the points under *Open* of
  the 0.113.0 section.
- **How, for the next time:** `.measure/m56` runs on the instance's host
  (`docker run --pid=host --privileged`): `kill` at a step of a rotation,
  `shut` a listening socket, `steal` a port at a start, `grow` a log on a
  tmpfs. A stopped App has no container, so take the image's name from
  `docker images`. Filler goes into a subfolder, which the hook does not
  copy; for it to be archived before `audit/`, choose a name that comes first
  in `os.listdir`.
- **Test instance left:** 0.114.1 with B0's data, rule set `d7dde98…`, no
  approved client, nothing named m56, no measurement backup.

## 2026-12-24: 0.114.1 released, #427 measured

- **Done:** the two lows on ADR 0054 (#427) measured on the test instance
  against 0.114.0 (ADR 0054, *Measured* 7 to 9); then the
  release: #428 merged as 8182c48, tag `v0.114.1` on it, the release workflow
  green, both images can be pulled from ghcr.io.
- **Done since, and taken back** (the section above): #429.
- **The two Supervisor questions are answered** (Fable @7d0abca44f, and
  measured on 2026.12.4): the Supervisor starts no App while it copies it, so
  no start of its own falls into the backup of a stopped App.
- **Next:** the owner chooses; the points under *Open* of the 0.113.0 section
  stand.
- **How, for the next time:** `.measure/m55` grows a stopped App's log offline
  into several segments. Filler in the data folder is copied by the snapshot
  hook too: wait for "Building backup" in the Supervisor's log before
  acting "during the copy".
- **Test instance left:** 0.114.0 with B0's data, rule set `d7dde98…`, no
  approved client, nothing named m55, no measurement backup.
- `../supervisor` is cloned on todd now.

## 2026-12-23: 0.114.0 released (ADR 0053 and 0054), measured before it

- **Done:** both ADRs measured on the test instance on an unreleased build
  (each one's *Measured*), 0.113.0 built from its tag as the control; then the
  release. Every point of `audit-rotation-plan.md`, *Measurement*, held.
- **Not measured:** a kill between the steps of a rotation; a backup whose
  boundary is in a later segment (manifest of format 2); how long the
  background check takes on a large log.
- **How, for the next time:** the images were built by `.measure/image.py`
  without Docker and run on the instance. `.measure/m54` is the current driver:
  as `m42b`, with `refresh` (an access token does not outlive a restart, so a
  refusal after one says nothing; the refresh token does) and `many:<n>`
  (refused calls of 16,000 bytes; more than about 120 in a burst end the
  client, ADR 0052). `put -grow 14` leaves the log about 0.3 MiB before the
  limit. The SSH App reaches the App's data folder through
  `docker exec hassio_supervisor`, `/data/apps/data/<slug>`. The rules are
  accepted with `{"shown": <hash>}`. The page renders with `geckodriver`.
- **Test instance left:** 0.113.0 with B0's data, rule set `d7dde98…`, no
  approved client, nothing named m54, no measurement backup. It takes 0.114.0
  from the store.
- **Fable's last read before the release** (2a25f46, `internal/audit`,
  `internal/snapshot`): nothing high or medium, two lows, both now under
  *Limits* of ADR 0054 (fixed since, the section above): list the segments again
  after the lock and refuse a next file that exists
  (`internal/audit/audit.go:399`, `:417`, `:460`); `Open` leaves a removal
  put off while a snapshot stands (`internal/audit/remove.go:131`,
  `internal/audit/audit.go:454`).

## 2026-12-23: ADR 0054 built and merged

- **Done:** the audit log is kept in segments: #420 (rotation, carried
  records, `audit verify` of a folder), #421 (snapshot and restore), #422
  (the page), #423 (removal by an administrator, on record), #424 (ADR 0054,
  documentation, `tools/measure put -grow` and `-of`). Fable read the rotation,
  then the rest; eleven findings, two of them medium in the first read
  and one in the second, are fixed. The fixes to the second read were not
  read by Fable again.
- **Checked:** the full gate and the whole race run on `main` @503e02f green
  (397 server tests in shards). Each guard has its bite proof but one:
  the sync of the parent directory at a rotation has no test.
- **Not measured:** ADR 0054 and ADR 0053. The test instance 172.18.4.36
  did not answer on the network (no ARP reply) on 2026-12-23, evening.
- **Next, in this order:** the six points of `audit-rotation-plan.md`,
  *Measurement*, and ADR 0053; the results into both ADRs (*Measured*);
  then the release, a minor one: format 2 is new.
- **How to measure without Docker:** `.measure/image.py <clean worktree>
  .measure/unreleased/image-0.0.0-m.f8b8139075c5.tar .measure/unreleased`
  puts our two binaries into a saved image (not yet run on an instance).
  The control for the grown log is 0.113.0 built the same way from a
  worktree at `v0.113.0`: `put -grow 200 -of 0.0.0-m.<sha12>`.
- **Decided by default** (`notes/decisions.md`): a log begun anew beside
  older segments refuses the start; each segment names the events before it;
  the active segment is locked; the last 10,000 unknown outcomes are kept.
- **Lessons:** a stack of pull requests merged by squash is rebased with
  `git rebase --onto origin/main <old base tip>`, and the tree must not change
  by it. `TestServedWhatIfRunsNothing` was flaky on `main` (1 of 36) and is
  fixed.

## 2026-12-23: the audit log's rotation planned (ADR 0054), ADR 0053 built, moved to todd

- **Where:** the machine `todd` (172.18.4.6, same paths as before); ADR
  0053 is the pull request of branch `feature/audit-log-rotation`.
- **Planned:** `notes/audit-rotation-plan.md` (Fable). The owner chose D1
  (a), D2 (a), D8 (b), D9 (a) (`notes/decisions.md`). Nothing of ADR 0054
  is built.
- **Built (PR 0, ADR 0053):** an audit log begun anew beside the stores is
  settled as a restore; each guard with its bite proof.
- **Fable's read of ADR 0053's diff, worked in:** a snapshot without a
  record is settled as a log begun anew; a settling cut short runs again as
  one; the sentences on history are true to what is cut. Left as limits in
  the ADR: a kill switch known to the old log alone, an owner's file in a
  fresh folder.
- **Next:** PR 1 of the plan (segments in `internal/audit`), in the
  coordinating session.
- **Not measured:** ADR 0053 on the test instance.

## 2026-12-23: 0.113.0 released (ADR 0049 to 0052), a hunt over the seams

- **Done:** a defect hunt over the seams between the slices since 0.105
  (`notes/seam-hunt-findings.md`, plans `seam-hunt-reads-plan.md` and
  `seam-hunt-state-plan.md`); every finding is fixed or a recorded limit.
  #412 texts in password mode (ADR 0049), #413 config entries rebuilt and
  the lock minimum follows the registry's link (ADR 0050), #414 scene names
  against the file and the dashboards' window, #415 a restore ends the
  approvals (ADR 0051), #416 a client that calls on is ended (ADR 0052),
  #417 + tag `v0.113.0` (release workflow green, both images).
- **Checked:** `make race`'s set green (380 server tests in shards, the
  rest whole), `govulncheck` clean, all checks of every pull request green,
  CodeQL included.
- **Measured** (each ADR's *Measured*): four ways round the rules were open
  on 0.112.3 and are closed: the logbook's removed password values, the
  switch behind a lock, a scene with a forged state, a cover classed as a
  garage door by `customize:`. A switching call takes about 60 ms longer
  with 2424 entities (one `get_states` a decision).
- **Not measured then**, measured 2026-12-24: the section on top.
- **Decided by default** (`notes/decisions.md`, 2026-12-23): approvals end
  at every restore, once at an update from before 0.112.0; a runaway client
  loses its access; the new answer shape of `config_entries_list`; a text's
  history from before 0.113.0 is withheld for good.
- **Test instance left:** 0.113.0 from the store, rule set
  `read-everything` (hash `d7dde98…`), `configuration.yaml` by its hash,
  nothing named m50, no measurement backup, 29 approved local and remote
  clients of the measurements.
- **Lessons:** `tools/measure put` and `back` end or replace the approvals:
  `auth2` again after each. An App restored from a backup taken while it was
  stopped stays stopped. The page's API answers "no page token" until the
  App runs. Two lists of grants with one time have no common order (a test
  that asked twice failed in one run of five).
- **Next:** the owner chooses; candidates are the points under *Open* and
  the log's rotation (ADR 0052 *Limits*: it grows with use).
- **Open:** the owner's remote connector; the hook's confinement (host
  access, ADR 0047 step 6); ADR 0042: an update with the App stopped (cut
  like a restore by design); ADR 0017: how a Core before 2026.12.0 lists the
  default in YAML mode; ADR 0048: whether a connection is ever refused while
  Core runs.

## 2026-12-21: 0.112.2 released (ADR 0048), built and measured

- **Built:** a YAML dashboard Core lists as stored stays closed.
  `internal/dashmodes` keeps the YAML url_paths
  (`dashboard-modes.json`), the watcher learns them at every
  subscription (`internal/watch/modes.go`), only the first reading in
  the subscription after a refused connection replaces the record, the
  gate applies it to every dashboard list (`internal/gate/modes.go`).
  New audit event `dashboard_modes`.
- **Measured** (ADR 0048 *Measured*): the case of #400 refused for every
  dashboard tool after the hidden update, after an App restart and after
  the hidden delete; controls read or waited for approval; the path
  leaves the record after a Core restart without the declaration.
- **Released:** #402 (fix), #403 (CodeQL's allocation sum; a race in
  the new watcher test, 128 of 9000 runs red, now 0), #404 + tag
  `v0.112.2`, both images. The release workflow's first run was red on
  `TestServedUndoDoesNotWaitBehindAnotherBeyondOneTimeout`
  (`cmd/ha-airlock/forget_test.go:334`), the rerun green.
- **Test instance left:** 0.112.2 from the store, rule set
  `read-everything` (hash `d7dde98…`), `configuration.yaml` as before,
  nothing named m48; B0 and the measurement backup deleted.
- **Lesson:** under `read-everything` the dashboard writes are refused
  by the rules before the dashboard's mode is read; a measurement of
  them needs a rule for `configure:dashboard`.
- **That timing test, fixed:** the 400 ms bounded its setup writes and
  the parking of the waiting undos. Now a server with its own timeout
  writes, and the first undo is held in its turn by the server's clock,
  not by a timeout. Under load (140 busy loops, `nice 20`, one CPU,
  `-race`) 9 of 15 runs red before, 0 of 30 after.
- **Measured 2026-12-22:** ADR 0045 without the recorder: all nine reads
  of recorder, history and logbook answer an error, none an empty list.
  The test instance is as before (`configuration.yaml` by its hash, the
  series cleared). An App restart ends the clients' access tokens:
  `auth` again.
- **Lesson:** CodeQL is no required check: auto-merge took #402 with it
  red. Read every check, and main's `ci`, before a release.
- **Fixed 2026-12-22, in 0.112.3:** without the recorder the
  page's `names?kind=statistics` answered 502 (#408); a dashboard
  configuration refused as a whole reads `config: …`, and `undo_empties`
  is read from what the change left (#409, a commit left out of #213).
  Guards with bites proved, and both measured on the test instance
  against 0.112.2 (ADR 0045 *Measured*; the ADR 0017 plan's end).
- **Test instance left:** 0.112.2, rule set `read-everything` (hash
  `d7dde98…`), `configuration.yaml` by its hash, nothing named m49, B0
  and the rewritten backup deleted; further approved local clients.
- **Open:** the owner's remote connector; the hook's confinement (host access, ADR 0047 step 6);
  ADR 0042: an update with the App stopped (cut like a restore by
  design); ADR 0017: how a Core before 2026.12.0 lists the default in
  YAML mode (no such Core in use); ADR 0048: whether a connection is
  ever refused while Core runs.

## 2026-12-21: ADR 0017's YAML-mode answers and ADR 0045's converted unit measured

- **Measured** (test instance, Core 2026.12.3, App 0.112.1), written into
  the ADRs' *Measured* sections, no code changed:
  ADR 0017: the default cannot be a YAML dashboard from Core 2026.12.0
  on (`lovelace: mode: yaml` logged as removed, the default stays
  storage; control: a YAML dashboard on the same file returns the
  canary); a YAML dashboard does not come or go without a restart
  (`homeassistant.reload_all` leaves the list; control: the restart
  changes it); M2/M3 of 2026-12-06 moved from *Unverified* into
  *Measured*. ADR 0045: a summary after a unit change (°C → °F,
  kWh → Wh by the entity registry's sensor option) equals Core's
  converted answer, `statistics_list` names the new display unit;
  control: before the change, °C and kWh.
- **Test instance left:** `configuration.yaml` as before (only
  `airlock-yaml`), no `ui-lovelace.yaml`; the two demo sensors' options
  set back; SSH App holds a fourth key `ha-airlock-measure` (private half
  in this session's scratchpad, `k`); a new approved local client (token
  in the scratchpad, `tok-local`).
- **Found (Fable's read, then measured):** decision 8 of ADR 0017 trusts
  a mode a third party can overwrite. A stored dashboard hidden by a
  YAML dashboard of the same url_path, renamed by an administrator's
  `lovelace/dashboards/update` on its id, makes Core list the YAML one
  as `storage`; `dashboard_get` then returned the resolved `!secret`
  (`canary-secret-4b7e`). ADR 0017 *Measured* and *Known weakness*. The
  owner chose (2026-12-21): **the mode learned per Core run**: the
  watcher reads `lovelace/dashboards/list` after each Core start, keeps
  the YAML url_paths in the data directory until the next start;
  decision 8 refuses a url_path in that set even when listed `storage`.
- **Next slice (a fresh session):** plan by Fable (where the set lives —
  `internal/watch` writes, the catalog's `storedDashboard` reads through
  a seam the composition root attaches, failing closed when absent; how
  a Core start is recognised; the guard and its bite line), then build,
  an ADR 0017 amendment (or a new ADR), and measure the case of #400
  again on the test instance: refused after the hidden update; control,
  a storage dashboard without a YAML twin reads.
- **Lesson:** the SSH App's options are posted as `{"options": {...}}`;
  as user `hassio` the config folder needs `sudo`.
- **Open:** the owner's remote connector; ADR 0045: a Home Assistant
  without the recorder (needs `default_config` replaced on the test
  instance); the hook's confinement (host access, ADR 0047 step 6);
  ADR 0042: an update with the App stopped (cut like a restore by
  design); ADR 0017: how a Core before 2026.12.0 lists the default in
  YAML mode (no such Core in use).

## 2026-12-21: 0.112.1 released (ADR 0042, a Core update); reconnect fixed

- **Released:** #396 (fix, ADR 0042 *Measured*), #397 + tag `v0.112.1`
  (release workflow green, both images). `make race` green before, with
  `cmd/ha-airlock` in chunks. Installed on the test instance from the
  store (`POST /store/reload`, then `/store/addons/<slug>/update`): the
  data, the rule set (hash `d7dde98…`) and the Core user kept
  (`created=false`), no cut at start. Control on the release, a Core restart: subscribed within about
  a second of Core taking connections, the refusal logged once, no cut.
- **Measured** (ADR 0042 *Measured*, a Core update): a patch update
  (2026.12.3 ↔ 2026.12.2) rewrites no entry; a month (2026.12.3 ↔
  2026.11.3) rewrites 27 (capabilities gain units, covers a device
  class) and 0.112.0 cut 10–26 of them: the watcher's doubling wait
  reached Core ~15 s after Core took connections, Core rewrites ~9 s
  after. Control: a Core restart, 0.
- **Fixed** (#396): a refused connection
  is tried again at `RetryMin`, the same failure logged once
  (`internal/watch/watch.go`, `Run`); guards
  `TestARefusedConnectionIsTriedAgainAtTheShortestWait` (bite: 7 tries)
  and `TestListenToACoreThatRefusesSaysRefused` (`internal/provision`,
  bite: `%v` in `coreauth.do`). Measured with `tools/measure put`: 0 cut
  both ways; control, an edit while stopped, 1.
- **Test instance left:** 0.112.1 (from the store), Core 2026.12.3,
  `read-everything`, no measurement backup; restoring B0 cut 28 ids (the
  restore case). One Core backup `dc25ffc6` (`core_2026.12.3`, from
  `core/update backup:true` before the first downgrade) is on the
  instance. Helper `.measure/poll`
  (WebSocket up/state every 250 ms); `cycle.sh` was in the scratchpad.
- **Next:** the remaining open points below.
- **Open (unchanged otherwise):** the owner's remote connector; ADR
  0017's YAML-mode answers; ADR 0045: a converted unit, a Home Assistant
  without the recorder; the hook's confinement (host access); ADR 0042:
  an update with the App stopped (cut like a restore by design).

## 2026-12-21: 0.112.0 released (ADR 0047, hot backup) and measured

- **Released:** #394 + tag `v0.112.0` (release workflow green, both
  images). `addon/config.yaml`: `backup: hot`, `backup_pre`/`backup_post`
  `/app/ha-airlock backup snapshot [--remove]`, `backup_exclude:
  [not-in-a-backup]`; repoguard
  `TestTheAppIsBackedUpRunningThroughItsSnapshot` (bite proved). Local
  gate: `cmd/ha-airlock` in chunks, also with `-race` (port exhaustion);
  everything else whole.
- **Measured** (ADR 0047 *Measured*): steps 1–5 as planned, the
  negative control "line 1061: last line is incomplete" without the
  snapshot; step 6 (the hook's AppArmor label) not performable through
  the API. `backup_create`'s outcome lies inside its own backup (record
  1069 = the manifest's boundary), which answers ADR 0046's open point.
  Not measured: a line torn by the copy itself (the log did not grow
  during the copy; the tear was written by hand).
- **Test instance left:** 0.112.0 running, rule set `read-everything`
  (hash `d7dde98…`), the stored backup settings as before (no agent),
  no measurement backup. The data folder holds `set-aside-after-1060/`
  from step 2. Helpers: `.measure/sup` (Supervisor API by WebSocket),
  `.measure/m42b` (OAuth, MCP, page; `TOK` to a token file); the
  rewrite script was `rw.py` in the session's scratchpad.
- **Lesson:** access tokens live in memory; after a restore a measuring
  client is approved again (`m42b auth`). The App's log is read over
  REST `/api/hassio/addons/<slug>/logs`, not the WebSocket proxy (text,
  not JSON).
- **Open (unchanged):** the owner's remote connector; a Core update's
  false-cut rate (ADR 0042); ADR 0017's YAML-mode answers; ADR 0045: a
  converted unit, a Home Assistant without the recorder; the hook's
  confinement (host access).

## 2026-12-21: ADR 0047 built (hot backup through a snapshot), unreleased

- **Decided (owner chose):** the App is backed up running, its hooks
  write a snapshot of the data folder (ADR 0047, replaces ADR 0046
  decisions 1–2); only a marker `not-in-a-backup` is excluded, the live
  files stay in the archive beside the snapshot, because the Supervisor
  applies `backup_exclude` also to a stopped App but runs the hooks only
  for a running one (`supervisor/apps/app.py:1787-1788`, `:1822-1832`
  @e56442f). D2–D8 by default (`notes/decisions.md`,
  `notes/hot-backup-plan.md`).
- **Merged:** #391 (ADR 0047, notes, `tools/measure put -hot-backup`),
  #392 (`internal/snapshot`, `ha-airlock backup snapshot [--remove]`,
  the restore at server start and `provision` through
  `audit.WithRestore`, event `data_restored`). Review fixes: a start
  that dies between the record and the marker no longer replaces the
  set-aside tail (free names `.2`…); a store rewritten after the
  snapshot is set aside, not lost; a failed start leaves the snapshot.
- **Still cold:** `addon/config.yaml` keeps `backup: cold` until the
  release commit (ADR 0039 guard `addon`).
- **Next step — the release commit:** in `addon/config.yaml` the four
  keys `backup: hot`, `backup_pre: /app/ha-airlock backup snapshot`,
  `backup_post: /app/ha-airlock backup snapshot --remove`,
  `backup_exclude: [not-in-a-backup]` and the version; repoguard
  `TestTheAppIsBackedUpRunningThroughItsSnapshot` in place of
  `TestTheAppIsBackedUpStopped`, the three keys known in
  `privilege_test.go`; apply `notes/hot-backup-release.patch`
  (`addon/DOCS.md`, `docs/system-actions.md`); `backup_create`'s
  description (`internal/catalog/system.go:145`) and `docs/tools.md`
  regenerated; `CHANGELOG.md` and `addon/CHANGELOG.md`; `make race`;
  tag. A pre-release measurement is possible with
  `go run ./tools/measure put -hot-backup`.
- **Then measure** on the test instance per `notes/hot-backup-plan.md`
  (six steps, negative control "last line is incomplete"), and write
  ADR 0047 *Measured*.
- **Lesson:** two PRs with auto-merge each need `gh pr update-branch`
  after the other lands (branch protection requires up to date).
- **Open (unchanged):** the owner's remote connector; a Core update's
  false-cut rate (ADR 0042); ADR 0017's YAML-mode answers; ADR 0045: a
  converted unit, a Home Assistant without the recorder.

## 2026-12-21: 0.111.0 released (ADR 0046, cold backup) and measured

- **Released:** #388 + tag `v0.111.0` (release workflow green, both
  images). It is the release commit itself: the CI guard `addon` (ADR
  0039) lets `addon/config.yaml` change only with the version, so a key
  like `backup:` ships in a release, never in a PR between releases.
- **ADR 0046:** `backup: cold`. Found: a hot backup copies `/data` file
  by file (securetar, `tarfile.add` copies the length at `lstat`) while
  the server writes; a cut last audit line refuses the restored App's
  start (measured: `line 908: last line is incomplete`). Measured on
  0.110.0 by a hand-rewritten backup (`system.backup` in `addon.json`)
  and on the release after the update: the App restarts for each backup.
  Closes ADR 0013/0014's restart and restore points (three restarts in
  1.6 s, no `ErrInUse`).
- **Fixed:** a cut's refusal named its command twice (gate wrap removed,
  `internal/gate/confine.go`).
- **Decided by default:** cold, not `backup_pre`/`post`, not
  `backup_exclude`, no tail repair at start (`notes/decisions.md`).
- **Test instance left:** 0.111.0, rule set `read-everything`, no
  measurement backup. The rewrite script was `rw.py` in the session's
  scratchpad (Python `tarfile`, uncompressed backups, new 8-hex slug in
  `backup.json`); upload `POST /api/hassio/backups/new/upload`, restore
  `/backups/<slug>/restore/partial {"addons":[slug]}`.
- **Lesson:** `TestTheWrittenCardWaitsOnceForHomeAssistant`
  (`internal/gate`) fails on timing when all packages run beside each
  other locally; green alone.
- **Open:** whether `backup_create`'s answer is recorded before the
  cold stop (ADR 0046 *Consequences*); the owner's remote connector; a
  Core update's false-cut rate (ADR 0042); ADR 0017's YAML-mode answers;
  ADR 0045: a converted unit, a Home Assistant without the recorder.

## 2026-12-21: 0.110.0 released and measured

- **Released:** #386 + tag `v0.110.0` (release workflow green, both
  images). Holds ADR 0044 and ADR 0045. Local gate: `cmd/ha-airlock`
  chunked (port exhaustion), the rest of `make ci` whole.
- **Measured** (ADR 0045 *Measured*, on the release): the refusal of a
  summary before an id's cut, with a template sensor removed and created
  again under the same id; the control before the removal answers as
  Core does; the boundary second is named and let through.
- **Found:** a cut's refusal carries the command's name twice
  (`internal/gate/confine.go:206` and the tool's own wrap,
  `internal/catalog/statistics_summary.go:203`; the other cut reads,
  `history.go:608`, wrap the same way). Cosmetic, not fixed.
- **Test instance left:** 0.110.0, rule set `read-everything`
  (`d7dde984…`), no `m110` sensor or statistic. Driver `.measure/m06`;
  the template flow is `tpl.sh` in the session's scratchpad (POST
  `/api/config/config_entries/flow` with `handler: template`, step
  `sensor`, then `name` and `state`).
- **Open:** the doubled prefix; the owner's remote connector; a Core
  update's false-cut rate (ADR 0042, at the next Core release); ADR
  0013/0014's lock and start measurements and ADR 0017's YAML-mode
  answers on the test instance; ADR 0045: a converted unit, a Home
  Assistant without the recorder.

## 2026-12-21: ADR 0044 *Left open* closed, ADR 0045 built and measured

- **Done:** #383 (the rule editor offers the sources of external
  statistics under `integrations`, counted apart as `series`; ADR 0044
  decision 9, no watcher, stands and is recorded), #384 (ADR 0045:
  `statistics_summary`, `external_statistics_summary`, `statistics_validate`;
  the cutter `cutSummary`; no metadata tool). Plan:
  `notes/adr0044-open-plan.md`.
- **Owner chose:** D7, the single-statistic read is built. Everything
  else by default (`notes/decisions.md`, 2026-12-21).
- **Reviews:** Opus (one medium: the integrations picker failed without
  the recorder; `unknown_command` now tolerated) and Fable (units: Core
  converts to the entity's current unit; the cut's limit names max,
  mean and min; citations), all fixed in #384.
- **Measured** (ADR 0045 *Measured*): build `0.0.0-m.c562750b5f8b` by
  `tools/measure`, control on 0.109.0. Not measured: the served refusal
  before a cut on a real instance, a converted unit, a Home Assistant
  without the recorder.
- **Test instance left:** 0.109.0, rule set `read-everything`
  (`d7dde984…`), no measurement backup, no `m45` series, no template
  sensor `m45 probe`. Driver `.measure/m06` (build with
  `go build -o <scratch>/m06 ./.measure/m06`; `TOK`/`TOK2` name the token
  files; `auth2` leaves the local token in force, call the remote one with
  `TOK=<tok-remote>`).
- **Lessons:** a selector's lists are joined by *and*
  (`internal/rules/rules.go:457-465`): one deny over an entity and an
  integration matches neither; write one rule per list.
  `TestServedToolsSendHomeAssistantOnlyWhatTheyDeclare` needs arguments
  for every new named tool (`cmd/ha-airlock/confine_test.go`).
- **Release:** `[Unreleased]` holds ADR 0044 and ADR 0045; not released.
  Next is a release (0.110.0) and its measurement after the tag.
- **Open:** the owner's remote connector; a Core update's false-cut rate
  (ADR 0042, at the next Core release); ADR 0013/0014's lock and start
  measurements and ADR 0017's YAML-mode answers on the test instance.

## 2026-12-21: ADR 0006/0008 measured, ADR 0044 built and measured

- **Done:** #379 (ADR 0006 *On a running system*, ADR 0008 pointers:
  undo of a deletion for a helper, script, scene and automation, an undo
  refused as `changed_since`, an approval bound to the state shown, a
  re-creation kept or taken back, a registry tool refused by a rule).
  #380 (ADR 0044: `rules.TargetStatistic`, matched by all and by
  `integrations` over the source; `external_statistics_list` and
  `external_statistics_read`). #381 (the selector list `statistics`, the
  page's form and picker). ADR 0022 *Open* is closed.
- **Owner chose:** D3, a remote client reads an external statistic where
  a rule naming it selects one. Everything else by default
  (`notes/decisions.md`, 2026-12-21).
- **Measured** (ADR 0044 *Measured*): on builds of main after #380 and
  #381 with two series imported through `recorder/import_statistics`
  (`m44a:energy`, `m44b:price`, cleared afterwards); the release as the
  control.
- **Not measured:** a series of a real importing integration
  (`kitchen_sink` needs YAML and a restart on the test instance); the
  form in a browser; a set with `statistics` read by an older binary
  (read: it is broken there and only a reset helps, ADR 0044
  *Consequences*).
- **Test instance left:** 0.109.0, rule set `read-everything`
  (`d7dde984…`), no measurement backup, no `m44` series, no `m06`
  object. Driver `.measure/m06` (untracked; `schema:`, `FULL=1` for
  long `ws:` answers).
- **Release:** `[Unreleased]` holds ADR 0044's Added and Changed
  entries; not released yet.
- **Lessons:** the access token of a measurement client lapses within
  the hour (re-run `auth`); `TestServedUndoDoesNotWaitBehindAnotherBeyondOneTimeout`
  failed once under `-race` in CI on a docs-only PR (rerun green).
- **Open:** the owner's remote connector; a Core update's false-cut rate
  (ADR 0042); ADR 0044 *Open*: the watcher does not report a newly
  imported statistic, the editor offers no source that imports series
  only. The ADR inventory of this session (173 items, 41 measurable on
  the test instance) is not kept in the repo; ADR 0013/0014's lock and
  start measurements and ADR 0017's YAML-mode answers are the next
  test-instance candidates.

## 2026-12-21: ADR 0022 *Open* `app_list` closed

- **Done:** the `app_list` point of ADR 0022 *Open* marked decided
  (class `read`, decided 2026-12-10, `notes/decisions.md`); ADR 0019
  decision 12 carries a correction note. Docs only, no code.
- **Not performable today:** a Core update's false-cut rate (ADR 0042):
  the test instance's Core is 2026.12.3 and no newer one is offered
  (`update.home_assistant_core_update`, 2026-12-21). Measure at the next
  Core release.
- **Open:** the owner's remote connector (the owner's network); a Core
  update's false-cut rate (ADR 0042); ADR 0022 *Open*: how a rule could
  select an external statistic (`domain:name`).

## 2026-12-21: ADR 0040 measured on an unreleased build

- **Done:** ADR 0040 *Measured*, its new subsection: the build
  `0.0.0-m.d0e69f603054` put on 0.109.0's data holding a set with
  `client` as a string and `profile` as a list reads it under the same
  hash (`4f3b8613…`), byte for byte, with the same decisions; a list of
  one is stored as the string; the control (`profile: [local]`) changes
  the hash and refuses A remote. First use of `tools/measure` for a
  slice; every step ran as the runbook says.
- **Not performable:** a 0.106.0 set read by a newer server; `put`
  refuses a tree whose `addon/config.yaml` differs from the installed
  tag, and the rewrite takes only `0.0.0-m.*`. Not measured: the page's
  check boxes in a browser.
- **Test instance left:** 0.109.0, rule set `read-everything`
  (`d7dde984…`), no measurement backup. The driver is `.measure/m40`
  (untracked; build it from the root, it reads `.ha-test.cred` there).
- **Next / open:** as below.

## 2026-12-21: ADR 0043, an unreleased build is measured by a restore

- **Done:** #375 (Fable's plan, `notes/measure-unreleased-plan.md`) and
  the PR of the tool (`internal/measure`, `tools/measure`, ADR 0043, the
  runbook `notes/measuring-unreleased.md`). D1–D7 were decided by default
  (`notes/decisions.md`, 2026-12-21). D1 amends ADR 0039 decision 5.
- **Measured** (ADR 0043 *Measured*): `put` runs
  `0.0.0-m.567b4b26fa93` on the installed App's data (the rule set's hash,
  the audit head and the user are kept). The control without an image
  does not start. A fresh run without the user stops with ADR 0041's
  error. `back` and `back -core` return to 0.109.0, and the user comes
  back.
- **Not measured:** whether the measured images stay in the instance's
  Docker; aarch64.
- **Test instance left:** 0.109.0 running on B0's data, the user
  `27a6ad1a…`, rule set `read-everything`. No measurement backup is left
  (`clean`).
- **Next:** ADR 0040 *Measured* can now be done before a release, and
  so can every later slice: `notes/measuring-unreleased.md`.
- **Open, from before:** the owner's remote connector; ADR 0022 *Open*
  (`app_list` class); a Core update's false-cut rate (ADR 0042).

## 2026-12-20: ADR 0042 built, 0.109.0 released and measured

- **Done:** #369 (plan, `notes/adr0036-open-plan.md`), #370 (point 1:
  an entry whose `modified_at` changed with no event naming it is cut,
  for every profile; lineage file at version 2), #371 (point 2:
  `history_read` looks back up to 7 days for the state at the start),
  #372 + tag `v0.109.0` (release workflow green, both images). ADR 0036
  *Open* is closed by ADR 0042.
- **Owner chose:** D3 (every profile), D4 (version 2). Everything else
  was decided by default (`notes/decisions.md`, 2026-12-20).
- **Measured** (ADR 0042 *Measured*, after the release): the leak on
  0.108.0 and the cut on 0.109.0 (one record, count 1); no false cut
  after a stop/start or a Core restart; a name edited while stopped is
  cut (the price); the start state comes back with its real time.
- **Not measured:** statistics in the restore case (a template sensor
  gets a new entry); a Core *update* (the false-cut rate is unknown);
  the owner's instance.
- **2632/2663 analysed (2026-12-20, `.measure/m43`, untracked):** a
  Core restart polled once a second, 108 reads: `config/entity_registry/list`
  held all 2623 entries from Core's first answer on, none missing; only
  `get_states` grew (1 → 2427). The watcher's passes read 2630, then 2662
  (App log 19:12:21/19:12:30). The difference is 39 ids with a state only
  (demo, YAML, `conversation.*`, `device_tracker.*`), which the lineage
  never cuts when absent (`internal/lineage/lineage.go:305-307`). Core
  loads the entity registry before any integration
  (`homeassistant/bootstrap.py:478-510` @357c709e39a, read by Opus, not
  Fable). No false cut from a partial read. **Closed.** Not measured: a
  Core update, the owner's instance.
- **Test instance left:** 0.109.0 running, `public_url`
  `https://airlock-test.invalid` with port 8443 published, rule set
  `read-everything` (hash `d7dde98…`), the clients' tokens lost at the
  last start. `m42_x` deleted. Drivers: `.measure/m42` (M0) and
  `.measure/m42b` (page, OAuth, MCP, Supervisor), both untracked.
- **Lessons:** in zsh, `set -- $var` does not split words; run chunked
  test loops in `bash -c` and count the passes, or a chunk that matched
  nothing reads as green. `make race` fails on `cmd/ha-airlock` from
  port exhaustion; run that package chunked with `-race`.
- **Open, from before:** the gap of measuring an unreleased build
  (ADR 0039); the owner's remote connector; ADR 0022 *Open*
  (`app_list` class).

## 2026-12-20: 0.108.0 released, ADR 0041 measured

- **Released:** #367 + tag `v0.108.0`. The release workflow is green,
  both images are attested, and the release commit carries the comment
  at `addon/config.yaml:27-29`.
- **Measured** (ADR 0041 *Measured*): a reinstall beside the old user
  stops; the notification, the App's log and the new audit log's first
  record name its id; the user list is unchanged. Deleting the user
  lets the next start through (`created=true`), and the notification is
  gone. Negative control: a reinstall with the user deleted first shows
  no notification in 292 polls. Restoring the App's backup is a remedy
  too (`created=false`, the same user, the notification gone).
- **Found:** after a partial restore the Supervisor serves the App's
  Ingress 503 for up to 930 s. It reloads the tokens only when
  `ingress_panel` changed (`supervisor/apps/manager.py:459-462`
  @6ebc26e). Measured at about 12 minutes; documented in
  `docs/own-user.md`. This is the Supervisor's behaviour; an issue
  upstream is the owner's call.
- **Test instance left:** 0.108.0 running, a fresh data directory (from
  the reinstall, restored). Rule set `read-everything`, no client, no
  `public_url`. The user `ha-airlock` is `27a6ad1a…`. The measurement
  backup is deleted. Driver: `.measure/m41`, untracked.
- **Next:** ADR 0036 *Open* (`modified_at`); the gap of measuring an
  unreleased build (ADR 0039).
- **Open, from before:** the owner's remote connector; ADR 0022 *Open*
  (`app_list` class).

## 2026-12-19: ADR 0041, a leftover user is named, not replaced

- **Done:** #365 (Fable's plan, `notes/err-user-exists-plan.md`). The
  implementation PR (ADR 0041):
  - At a user `ha-airlock` without a stored credential, the App still
    stops.
  - The error and the audit record now name the user's id.
  - After the record, a notification `ha_airlock_user_exists` through the
    proxy names the user's id, checked to be in Core's hex form, and the
    remedy: delete the user or restore the App's backup; for the owner,
    another username.
  - Every start of the server dismisses it.
  - Fable's read of the diff was taken: two mediums (no deadline; the
    notice stayed after a backup restore) and four lows, all fixed. The
    bite proofs are in the plan.
- **Owner chose:** D1, no deletion or adoption (no `replace_user`); D2,
  a second use of the proxy for the notification (amends ADR 0003).
- **Not measured:** the notification on the test instance. It needs a
  release (ADR 0039). How: uninstall and reinstall the App, start it, and
  look at the notification and the user list; then delete the user,
  start, and see the notification gone. Negative control: reinstall with
  the user deleted first, which shows no notification.
- **Next:** release. The release commit also amends the comment at
  `addon/config.yaml:27-29`: the proxy is used for creating the user and
  the notification of ADR 0041. CI's `addon` job refuses `addon/` outside
  a release commit, comments included. Then measure ADR 0041; ADR 0036 *Open*
  (`modified_at`); the gap of measuring an unreleased build (ADR 0039).
- **Open, from before:** the owner's remote connector; ADR 0022 *Open*
  (`app_list` class).
- **Lesson:** `make lint`'s gofumpt check also reads the untracked
  `.measure/`. Move it aside for the gate.

## 2026-12-19: ADR 0040 measured on the test instance

- **Done:** the test instance's App updated 0.106.0 → 0.107.0 through
  the Supervisor (pulled, `created=false`); ADR 0040 *Measured* filled
  in: clients A (Claude Code, local), B (Claude, remote), C (VS Code,
  remote), each a public metadata document; `client: [A, B]` allows A
  and B and refuses C; the control `[A]` refuses B and the page marks it
  Unopened; `[A]` is stored as a string; the rule set of the first
  install keeps its hash under 0.107.0.
- **Not measured:** the page's check boxes in a browser; the hash of a
  0.106.0 set holding `client` as a string across the update (no such
  set was on the instance; pinned by tests).
- **Test instance left as found:** rule set `read-everything`, no
  client (the three grants revoked), no `public_url`, port 8443 closed.
- **How to measure** (driver `.measure/m40`, untracked): set the App's
  options `public_url: https://airlock-test.invalid` and network
  `8443/tcp: 8443` through `supervisor/api`, restart; `auth` with
  `CLIENT`, `REDIRECT`, `PROFILE`, `TOK` per client. A client whose
  redirect is not a loopback (claude.ai's) works too: the driver reads
  the code from the `Location` and never follows it.
- **Next:** `ErrUserExists` beside a leftover user `ha-airlock` (a
  security path of provisioning: Fable plans); then ADR 0036 *Open*
  (`modified_at`); the gap of measuring an unreleased build (ADR 0039).
- **Open, from before:** the owner's remote connector (public DNS points
  at a private address; the public listener logs no request line);
  ADR 0022 *Open* (`app_list` class).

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

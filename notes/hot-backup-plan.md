# Plan: the App is backed up running, through a snapshot (ADR 0047)

Owner chose on 2026-12-21: a hot backup with a consistent snapshot of
`/data`, the pattern of openccu-loom
(`packaging/ha-addon/openccu-loom/config.yaml:39-54` @0a386c9e), in place
of ADR 0046's `backup: cold`. Plan and fact note by Fable; the coordinator
verified the hooks' condition itself (below).

## Fact note

Supervisor @e56442f; `git diff f5fedf8 e56442f` touches only `Dockerfile`,
`.pre-commit-config.yaml` and `requirements_tests.txt`, so ADR 0046's
lines stand. Paths relative to `supervisor/`.

- **The hooks run only for a running App.** `begin_backup` returns before
  any hook when the App is not running (`apps/app.py:1787-1788`, read by
  the coordinator); otherwise `backup_pre` (`:1794-1795`). The tar of
  `/data` follows (`:1883-1890`); `backup_post` runs in `finally`, only if
  the App was running (`:1944-1946`, `:1814-1815`).
- **`backup_exclude` applies always** (`:1827-1832`, read by the
  coordinator): `full_path.match(exclude)` on `<apps_data>/<slug>/<rel>`
  (`:976-978`), per entry, directories included (securetar 2026.10.0
  `__init__.py:1845`, `:1877-1879`). A bare name matches at any depth, so
  `audit.jsonl` would also exclude `snapshot/audit.jsonl` (measured by
  Fable on CPython 3.14.10).
- **Execution.** Docker exec of the string (`docker/manager.py:1205-1216`);
  aiodocker 0.27.0 (`requirements.txt:2`) splits it with `shlex.split`, no
  shell, `User ""`, `Env None` (`containers.py:571-603`). No timeout of the
  Supervisor's own; the client's is 900 s (`manager.py:281`), whether it
  bounds an exec: unverified.
- **Failure.** Exit ≠ 0 raises, output at debug only (`apps/app.py:1763-1770`);
  the backup goes on without the App (`backups/backup.py:737-739`). A
  failing pre hook means no tar of the App.
- **Restore.** Stop (`apps/app.py:2018-2019`), remove `/data` (`:2049`),
  copytree (`:2055`), as ADR 0046 states.
- **ha-airlock's log.** One `Write` per line, then `Sync`
  (`internal/audit/audit.go:404`, `:410`). The flock binds only flock
  callers (`internal/audit/lock_unix.go:16-21`); readers take none (ADR
  0013 decision 4).
- **ha-airlock's stores.** All replaced by rename
  (`internal/datafile/datafile.go:42-74`), temp names dot-prefixed;
  `Sweep` lists the root only and skips directories (`:93-106`).
  `options.json` is the Supervisor's, rewritten at start
  (`apps/app.py:1653`).
- **Cross-file.** Rules: record first, then file; a mismatch either way is
  a broken store (`internal/rulestore/rulestore.go:199-205`, `:384-390`).
  The kill switch heals itself (`internal/halt/halt.go:75-81`). R2 is
  intent, send, mark, outcome (ADR 0012 decision 7).
- **Image and profile.** The binary is `/app/ha-airlock`, no `USER`
  (`Dockerfile`); the profile already has `/app/ha-airlock mr` and
  `/data/** rwk` (`addon/apparmor.txt:33`, `:49`).

Unverified: that Docker gives an exec the container's user, env and
AppArmor profile (moby is not in the tree); that a reader never sees part
of a write in flight (settled in code by hash-checking the last line);
that a store shrunk between the tar's `lstat` and its read fails the tar
(taken from ADR 0046).

**What makes the pattern unsafe as openccu-loom has it:** a stopped,
crashed or start-refused App gets no snapshot, but its live files are
still excluded: an empty backup, silently. openccu-loom has the same hole
(the snapshot is written only at `cmd/openccu-loom/backup.go:118`, adopted
at `main.go:144` @0a386c9e).

## Decisions

- **D1, what the archive holds** (owner chose (b), the recommendation, 2026-12-21):
  (a) live files excluded plus a snapshot, written also at a clean stop:
  a crashed or refused App still backs up empty;
  (b) *recommended*: exclude only a marker file the server writes
  (`/data/not-in-a-backup`); the live files stay in the archive, the
  snapshot lies beside them; a folder without the marker came from a
  restore; a stopped App's archive is its files at rest.
- **D2, the log in the snapshot**: a boundary (bytes, records, the head
  hash of the last whole line), not a copy. The chain authenticates the
  prefix; the inode and its lock stay (ADR 0013 decision 7); the hook
  copies only the stores. By default (recommendation).
- **D3, the tail after the boundary**: set aside in
  `audit.cut-after-<n>.jsonl` plus a `data_restored` record (ADR 0037
  lets events grow), never dropped. The cut happens only without the
  marker and only to an attested boundary. By default.
- **D4, one instant**: read the stores, then the boundary, then the
  stores again (identity, mtime, bytes); retry up to 5 times. The result
  equals a crash at that instant, so the server's own recovery applies
  (ADR 0016 `outcome_unknown`, a broken rule store the page asks about).
  By default.
- **D5, failure**: pre exits ≠ 0 when no complete snapshot exists; post
  exits 0 with nothing to remove; the hook prints no file content, the
  credential is copied 0600. By default.
- **D6, a stale snapshot**: the start leaves it; a clean stop removes it
  under the lock; pre replaces it, manifest last. By default.
- **D7, the seam**: one option on `audit.Open`, run under the lock before
  verification: marker present → nothing; absent with a manifest → cut,
  adopt the stores, check the head; then write the marker, last. The hook
  writes only `/data/backup-snapshot/`. ADR 0047 amends ADR 0014 and
  datafile's doc. By default.
- **D8, measuring**: `tools/measure put` refuses a differing
  `config.yaml` (`notes/measuring-unreleased.md:24-27`); extend it to
  write the four keys into `addon.json`'s system configuration, as ADR
  0046's hand measurement did. By default.

## Slices

All on security paths: the coordinating session implements.

1. **PR 1**: `internal/snapshot` (take, remove, restore), the
   `audit.Open` option, `ha-airlock backup snapshot [--remove]`, `newApp`
   and `close()`. Inert without the keys.
2. **PR 2**: ADR 0047; ADR 0046 decisions 1–2 marked superseded; notes in
   ADR 0013/0014; `docs/system-actions.md`, `addon/DOCS.md`, CHANGELOG;
   `tools/measure` (D8).
3. **Release commit** (with `notes/hot-backup-release.patch`, the pages a
   user reads in the store and in `docs/`, which describe the hot backup
   only once it ships; also `backup_create`'s description in
   `internal/catalog/system.go`, which says a backup stops the App, and
   `docs/tools.md` regenerated from it): `addon/config.yaml` gets `backup: hot`,
   `backup_pre: /app/ha-airlock backup snapshot`, `backup_post: …
   --remove`, `backup_exclude: [not-in-a-backup]`, with the repoguard
   change (ADR 0039: the keys ship with the binary). Then the measurement.

## Guards

`cmd/ha-airlock`, through `newApp`:

- `TestAHotCopyWithATornTailRestoresToItsSnapshot`. Bite: drop the
  option; "last line is incomplete".
- `TestAStartInPlaceWithAStaleSnapshotKeepsEveryRecord`. Bite: the marker
  check.
- `TestASnapshotBesideTheServerLeavesItTheLock` (appends go on, a second
  open is still `ErrInUse`).
- `TestTheSnapshotHoldsEveryFileTheServerWrites` (exceptions: the log,
  the marker, `options.json`).
- `TestAStopRemovesTheSnapshot`.

`internal/snapshot`: `TestASnapshotCutByAStoreWriteIsTakenAgain`. Bite:
the re-read.

`internal/repoguard`: `TestTheAppIsBackedUpRunningThroughItsSnapshot`
replaces `TestTheAppIsBackedUpStopped` (the four keys, the hook's path
equal to the Dockerfile's binary, the exclude only the marker; bite: add
`audit.jsonl`); `privilege_test.go`'s `known` list gains three keys.

## Measurement (test instance)

1. Calls looping, partial backup: no new start in the App's log; the
   archive holds `backup-snapshot/manifest.json` and no marker.
2. That archive, its log's tail cut in half after the boundary, restored:
   starts, `audit verify` ok.
3. Negative control: the same archive without `backup-snapshot/`: "last
   line is incomplete", as ADR 0046 measured.
4. App stopped, backup, restore: every record is there (under D1 (a) it
   would be empty).
5. `backup_create` through the gate: the outcome recorded, no restart.
6. The hook's confinement: not performable through the API; host
   `docker exec` and `attr/current`.

## Better than

- Others: openccu-loom's cut loses a stopped App; `cold` stops the server
  for every backup.
- Before: no stop, no approval lost, `backup_create` no longer cuts
  itself.
- The cut: the Supervisor copies, the hook states one instant, the server
  cuts only what a restore brought, and keeps it.

## Risks of D1 (b)

- A store replaced by a shorter one between the tar's `lstat` and its
  read fails the App's part (loud).
- A stale manifest is adopted only if post never ran, the server died
  uncleanly, the backup was taken while it was down, and that backup is
  restored.
- A marker lost in place together with a stale manifest cuts the live
  log; the tail is kept aside.

# ADR 0047: The App is backed up running, through a snapshot

- **Status:** accepted, 2026-12-21; released in 0.112.0 and measured
- **Decided by:** the owner (the pattern, and decision 1), as
  recommended; the rest by default (`notes/decisions.md`, 2026-12-21;
  `notes/hot-backup-plan.md`)
- **Supersedes:** ADR 0046, decisions 1 and 2 and its guard. ADR 0046's
  *Context* and *Measured* stand, and so does its decision 4: a torn last
  line without a snapshot still refuses the start.
- **Amends:** ADR 0014 (a second writer below the data directory, in its
  own folder) and ADR 0013 (a restore may cut the log back, under the
  lock)

The reference facts were read by Fable at supervisor `e56442f`;
`git diff f5fedf8 e56442f` touches only `Dockerfile`,
`.pre-commit-config.yaml` and `requirements_tests.txt`, so ADR 0046's
lines stand. aiodocker 0.27.0 and securetar 2026.10.0 are the versions
the Supervisor pins (`requirements.txt`). Paths without a prefix are
relative to the Supervisor's `supervisor/`.

## Context

ADR 0046 stops the App for every backup, so that the Supervisor copies a
data folder no process writes. That costs every backup, the nightly
automatic one included, a stop of the server: calls in flight end, an
approval waiting is gone, and `backup_create` stops the server that
records its outcome. openccu-loom, the owner's other App, keeps its
backup hot and has its `backup_pre` hook write a consistent copy of its
database beside the live files (`packaging/ha-addon/openccu-loom/config.yaml:39-54`
@0a386c9e). ADR 0046 decision 2 weighed only a hook that holds the
server's writes; a hook that copies needs no hold.

What the Supervisor does with the hooks and the exclusions:

- **The hooks run only for a running App.** `begin_backup` returns before
  any hook when the App is not running (`apps/app.py:1787-1788`);
  otherwise it runs `backup_pre` (`:1794-1795`), then the folder is put
  into the archive (`:1883-1890`), and `backup_post` runs in `finally`,
  only if the App was running (`:1944-1946`, `:1814-1815`).
- **A hook is a command in the App's container.** Docker exec of the
  string (`docker/manager.py:1205-1216`), split by `shlex.split`, no
  shell, `User ""`, `Env None` (aiodocker `containers.py:571-603`). A
  hook that exits non-zero raises (`apps/app.py:1763-1770`): the backup
  goes on without the App (`backups/backup.py:737-739`).
- **`backup_exclude` applies always**, hook or no hook: each entry's path
  under the App's data folder on the host is matched by `PurePath.match`
  (`apps/app.py:1822-1832`, `:976-978`), directories included (securetar
  `__init__.py:1845`, `:1877-1879`). A bare name matches at any depth.

So the pattern as openccu-loom has it, the live files excluded and the
copy archived in their place, archives a stopped, crashed or
start-refused App with neither: an empty backup, without an error
(openccu-loom writes its copy only in the hook, `cmd/openccu-loom/backup.go:118`,
and adopts it at start, `main.go:144`, @0a386c9e).

What ha-airlock writes in `/data`: the audit log, appended one line per
`Write` and then synced (`internal/audit/audit.go`, `Append`), whose
flock binds only flock callers (`internal/audit/lock_unix.go:16-21`); and
the stores, each replaced by a rename (`internal/datafile/datafile.go`,
`Write`) with dot-prefixed temp names. `options.json` is the Supervisor's,
written at every start (`apps/app.py:1653`).

## Decision

1. **Only the marker is excluded** (owner chose, as recommended).
   `backup: hot`, `backup_pre: /app/ha-airlock backup snapshot`,
   `backup_post: /app/ha-airlock backup snapshot --remove`,
   `backup_exclude: [not-in-a-backup]`. The server writes the marker
   `/data/not-in-a-backup` once it has opened the folder; no archive
   holds it, so a folder without it came from a restore (or was never
   opened). The live files stay in the archive and the snapshot lies
   beside them: a stopped App is archived with its files at rest, never
   empty.
2. **The snapshot holds the stores and the log's boundary.** The hook
   (`internal/snapshot`, `ha-airlock backup snapshot`) copies every
   regular file at the top of `/data` but the audit log, the marker,
   `options.json` and temp files into `/data/backup-snapshot/`, and
   writes `manifest.json` last: each file's size and SHA-256, and the
   audit log's boundary, its length up to the last whole line, the
   records in it and the hash of the last one. The log itself is not
   copied: the chain authenticates the prefix, and the log keeps its one
   file and its lock (ADR 0013).
3. **One instant.** The hook reads the stores, then the boundary, then
   the stores again, and writes only two reads that agree, in their bytes
   and in the file each was read from (the same file, size and
   modification time, so a store written again to its old bytes counts
   as written), at most five attempts; otherwise it exits non-zero, and so does a folder without
   the marker. The snapshot equals the folder at the boundary's instant
   with an append in flight not yet written: a state a crash leaves, from
   which the start already recovers (ADR 0016 closes an open intent as
   unknown; the rule store reports a record without its file).
4. **The restore puts the instant back, and sets aside, never drops.** In
   `audit.Open`, under the lock and before the log is verified
   (`audit.WithRestore`): with the marker, nothing; without it and with a
   manifest, every file is checked against the manifest and the log
   against the boundary (refused as a mismatch otherwise, nothing
   changed); the log's bytes after the boundary, a cut line among them,
   go to `set-aside-after-<records>/audit.jsonl`, every live store the
   snapshot does not hold as it is, absent from it or with other bytes,
   to the same folder, the snapshot's stores take their places, and the
   log is cut back to the boundary. Nothing set aside is replaced: a name
   already taken gets `.2`, `.3` and so on, so an attempt after a start
   cut short sets the first attempt's record aside beside its tail.
   Every step can run again. The restore runs wherever the log is opened
   to be written: the server's start and `provision`.
5. **The restore is recorded, then marked.** The start appends a
   `data_restored` record naming the boundary and what was set aside,
   then writes the marker, then removes the snapshot. A start cut short
   between the record and the marker records it twice, never not at all.
6. **A snapshot left is removed when a built server ends**, by a stop or by
   a listener that fails or cannot be opened, under the lock: a backup of
   the stopped App runs no hook, and its restore would put back an instant
   older than the files. A backup that still copies when the container
   is gone loses the App either way (*Measured*, second run, 2). A start, and a start that
   fails before the server is built, leave a snapshot in place alone: a hook
   may run while the server starts. Leftover temp files at the top of `/data`
   are swept at every open, under the lock.
7. **The keys ship in a release commit** (ADR 0039): the hook must be in
   the binary the store installs, so `addon/config.yaml` changes with the
   version. Until then the code is inert: without the keys no hook runs,
   and a folder with the marker is never restored.

## Consequences

- No backup stops the server; `backup_create` records its outcome as any
  call does.
- A restored App starts at the snapshot's instant. What the server wrote
  after it, during the copy, is in the set-aside folder; its lines
  continue the chain from the boundary, so `ha-airlock audit verify`,
  which reads a log from its first record, does not read them alone. The
  page shows the `data_restored` record.
- The hook writes below the data directory without the lock, in its own
  folder only, which nothing else writes while the server runs and which
  `datafile.Sweep` does not enter (`internal/datafile/datafile.go`,
  `Sweep`). The Supervisor's job group lock keeps a stop and a backup of
  the App apart (`apps/app.py:1689-1694`, `:1836-1841`, ADR 0046); a hook still writing when the
  server is killed and started again is not excluded.
- A store replaced by a shorter one between the archive's `lstat` and its
  read fails the App's part of the backup (ADR 0046): loud, not silent.
- A stale manifest is put back only if the post hook did not run, the
  server then ended without a clean stop, a backup was taken while it was
  down, and that backup is restored. The records after its boundary and
  the stores written after it are set aside, not lost.
- The audit log's format does not change; `data_restored` is a new event,
  which ADR 0037 allows.

## Better than others, better than before, the right cut

- **Better than others.** openccu-loom's cut archives a stopped App
  empty; ADR 0046's `cold` stops the server for every backup; a hook that
  holds the server's writes needs a release the Supervisor may never
  send. Here the archive is never empty and the server never stops.
- **Better than before.** No stop, no approval lost, and `backup_create`
  no longer cuts its own record. A torn line in a hot copy no longer
  refuses the restored start: it is set aside with its proof.
- **The right cut.** The Supervisor copies; the hook states one instant
  and changes nothing live; the server, the one writer, cuts only what a
  restore brought, under its lock, and keeps it.

## Guards

- `TestAHotCopyWithATornTailRestoresToItsSnapshot` (`cmd/ha-airlock`):
  hook beside the running server, a record after it, the folder copied
  without the marker, half a line appended; the restored server starts,
  its log verifies, the restore's record follows the boundary, the tail
  and the store written after the snapshot are set aside. Bite: without
  the restore in `openAudit`, "audit log is broken: line 6: last line is
  incomplete".
- `TestAStartInPlaceWithAStaleSnapshotKeepsEveryRecord`: a snapshot left
  by a kill is not put back on a start with the marker. Bite: the marker
  read under another name, the snapshot's stores replace the live ones.
- `TestASnapshotBesideTheServerLeavesItTheLock`,
  `TestThePostHookRemovesTheSnapshot`.
- `TestTheSnapshotHoldsEveryFileTheServerWrites`: every file at the top
  of the data folder is in the snapshot byte for byte, but the log, the
  marker and `options.json`; the server keeps no store in a folder. Bite:
  `halted` left out of the snapshot.
- `TestAStopRemovesTheSnapshot`. Bite: the stop's removal on another
  folder.
- `TestAServerEndedByAListenerRemovesTheSnapshot`: a listener that cannot
  be opened, the first or the second, and one that fails later; the control
  is a start that fails before the server is built. Bite: `started` set once
  the listeners are open, or only for a stop that was asked for, the snapshot
  is left; the removal on the failing start too, the control's is gone.
- `TestASnapshotCutByAStoreWriteIsTakenAgain` (`internal/snapshot`). Bite:
  without the comparison, the store before the change.
- `TestARestoreCutShortAfterItsRecordKeepsTheTail` (`internal/snapshot`):
  a start killed between the restore's record and the marker; the second
  attempt keeps the first tail and sets the record aside beside it. Bite:
  a free name that is always taken, the tail is replaced by the record.
- `TestAStoreChangedAfterTheSnapshotIsSetAside`. Bite: without the bytes'
  comparison, the later store is overwritten.
- `TestASnapshotCutByAStoreRewrittenToItsBytesIsTakenAgain`. Bite:
  without the file comparison, one attempt.
- `internal/snapshot`: the boundary ends at the last whole line; a
  snapshot that is not its manifest, and a log without the boundary, are
  refused with the log unchanged; a restore cut short runs again and
  keeps the tail it set aside.
- `TestTheAppIsBackedUpRunningThroughItsSnapshot` (`internal/repoguard`)
  replaced `TestTheAppIsBackedUpStopped` in the release commit of
  0.112.0: the four keys, the hooks' binary equal to the Dockerfile's
  `ENTRYPOINT`, the exclude only `snapshot.Marker`. Bite: an added
  `audit.jsonl` exclude, and a `backup_post` without `--remove`, each red.

## Limits

- A backup can begin while the server still starts: the Supervisor lets go
  of the App's lock before the start-up is awaited
  (`supervisor/apps/app.py:1677`, `:1687-1688`,
  `supervisor/jobs/decorator.py:386-391` @7d0abca44f) and asks only whether
  the container runs (`supervisor/apps/app.py:1788`). An App whose
  container ends during the copy, then or later, is missing from the
  backup's list, though the backup itself completes: its post hook finds no
  container (`supervisor/backups/backup.py:707-711`; *Measured*, second run,
  2).
- After a kill, or a start that fails before the server is built, the
  snapshot stands until a built server ends or a later backup does. A backup
  of the App taken while it is down holds it, and its restore puts back that
  instant and sets the later records and stores aside.

## Unverified

- That Docker gives an exec the container's user, environment and
  AppArmor profile: moby is not in the tree. The profile already allows
  `/app/ha-airlock mr` and `/data/** rwk` (`addon/apparmor.txt`).
- Whether aiodocker's client timeout of 900 s (`docker/manager.py:281`)
  bounds a hook.
- That a reader never sees part of a write in flight: the boundary is
  verified line by line, so a part would end the prefix, not enter it.

## Measured

On the test instance (Supervisor 2026.12.4, Core 2026.12.3), ha-airlock
0.112.0, installed by the Supervisor's update from 0.111.0 after a store
reload, on 2026-12-21. Times UTC; the App logs local time (UTC+1).

1. **A backup leaves the App running.** A partial backup of the App
   (15:25:55.8) during a client's 150 calls of `area_list` (63 answered,
   87 refused as too many calls): the App's last start in its log is the
   update's (15:25:38.7), none after. The archive holds
   `data/backup-snapshot/` with `manifest.json` and a copy of every store,
   beside the live files, and no `not-in-a-backup`. The manifest's
   boundary, 1060 records and 467 244 bytes, equals the archive's log,
   which `ha-airlock audit verify` reads whole with the manifest's head
   (`ok: 1060 records`): no line was written during the copy.
2. **A torn tail is put back.** That archive with half of its last line
   appended after the boundary (186 bytes, no line end), restored: the
   App starts and logs `restored from a backup: the data directory is
   put back to its snapshot at record 1060; set aside in
   set-aside-after-1060: 186 bytes of the audit log written after it`.
   A hot backup taken after it: `ok: 1061 records`, record 1061 is
   `data_restored` with the manifest's head as its `prev`, and
   `set-aside-after-1060/audit.jsonl` holds the 186 bytes.
3. **Negative control.** The same archive without `backup-snapshot/`,
   restored: `cannot start … audit log is broken: line 1061: last line
   is incomplete`, the App in state `error`, as ADR 0046 measured.
4. **A stopped App's backup holds every record.** The App stopped, a
   partial backup, the App still stopped after it: the archive holds the
   live files, no `backup-snapshot/` (the clean stop removed the one the
   restore of step 2's backup had brought), no marker, and
   `ok: 1062 records`. Restored and started: no `data_restored`; a hot
   backup after it holds that log byte for byte as its prefix, followed
   only by the client's approval and its call (1064 records). Under
   decision 1 (a) the archive would have held no log.
5. **`backup_create` through the gate.** With the stored settings set to
   the local agent and the App, a rule `system:backup` `ask`, the call
   approved on the page and repeated (15:29:30.67): Core's backup holds
   the App, its manifest's boundary is record 1069, which is the call's
   outcome (`tool_call backup_create ok`, 15:29:30.958) after its intent
   (1068, 15:29:30.946); the App was not restarted. The outcome is
   recorded before the snapshot, so a restore of this backup keeps it.
6. **The hook's confinement:** not performable through the Supervisor's
   API; it needs the host's `docker exec` and the hook's
   `/proc/<pid>/attr/current`. That the hook ran is shown by the
   snapshot; under which profile, measured on 2026-12-24 (third run).

Not measured: a line cut by the copy itself; in step 1 the log did not
grow during the copy, so the tear of step 2 was written by hand.
Access tokens are kept in memory (`internal/oauth/store.go:464`): after
a restore the measuring client, which does not refresh, was approved
again.

Second run, 2026-12-24, Supervisor 2026.12.4, by ADR 0043: 0.114.1, whose
server removes the snapshot when a listener ends it, against a build of
commit 0250b6d, which left it. The listener was failed from the host, by
shutting down the server's listening socket or by taking its port in the
new container's network before it did.

1. **A listener that fails, running or at the start.** 0.114.1: the server
   ends, exit 1, and the snapshot is gone. The build: it stands, also beside
   the next start, until a stop.
2. **A backup under way is lost either way.** The listener failed while the
   Supervisor copied 1.5 GB of filler: with both, the post hook failed ("Can't
   run command in container", 409), the backup completed and its list of
   Apps was empty. Control, the same backup without the failure: the App is
   listed. So the snapshot left helped no backup, and the build's next
   backup, of the App stopped, was listed with the old snapshot in the
   folder it copied. For this the change that left it was dropped.

Third run, 2026-12-24, Supervisor 2026.12.4, 0.114.1: the hook's
confinement. A process on the host, in its process namespace, read
`/proc/<pid>/attr/current` of every ha-airlock process during a partial
backup of the App. Both hooks, `ha-airlock backup snapshot` and
`ha-airlock backup snapshot --remove`, ran under
`816cd011_ha_airlock (enforce)`, the profile of the server beside them.
*Control:* the reading process itself, started without a profile, read
`unconfined`.

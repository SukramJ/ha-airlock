# ADR 0046: The App is backed up stopped

- **Status:** accepted, 2026-12-21; decisions 1 and 2 and the guard
  superseded by ADR 0047 (the App is backed up running, through a
  snapshot); the *Context*, *Measured* and decision 4 stand
- **Decided by:** default, as recommended (`notes/decisions.md`,
  2026-12-21)
- **Closes:** ADR 0013 *Unverified*, "a backup or restore of `/data`
  while the server runs" and "that the Supervisor's restart waits until
  the old container has ended"; ADR 0014 *Unverified*, "whether the
  Supervisor restores `/data` under a running App"

The reference facts were read by Fable at supervisor `f5fedf8` and core
`357c709e39a`. securetar and `tarfile` are not in the Supervisor's tree:
they were read in securetar 2026.10.0, the version
`requirements.txt:23` pins, and in CPython 3.14.10's `tarfile.py`; the
Supervisor's image runs Python 3.14 (`Dockerfile:1`), its exact patch
version is unverified. Paths without a prefix are relative to the
Supervisor's `supervisor/`.

## Context

ha-airlock's state is its data folder, `/data`: the audit log, a
hash-chained file it appends to, and the stores it replaces whole by a
rename (ADR 0014). `audit.Open` walks the whole log before the server
starts and refuses a log whose last line has no line end
(`internal/audit/audit.go:283-287`, `:975-976`): a line cut in the middle
is not told apart from a broken chain.

What the Supervisor does with `/data`:

- **A restart stops, then starts.** `App.restart` awaits `stop()` and
  then `start()` (`apps/app.py:1709-1716`). `stop()` awaits Docker's
  stop with the App's timeout, ten seconds by default
  (`docker/manager.py:999`; `apps/validate.py:575-577`), and then asks
  for the container's removal, whose failure it does not report
  (`docker/manager.py:1014-1025`). Every lifecycle job of an App holds
  one group lock that refuses a second chain: start, stop, restart,
  update, backup and restore (`apps/app.py:1618-1623`, `:1689-1709`,
  `:1343-1348`, `:1837-1842`, `:1950-1955`; `jobs/job_group.py:62-76`). An update stops
  the App the same way (`apps/app.py:1389-1390`).
- **A restore stops the App first** (`apps/app.py:2018-2019`), removes
  `/data` (`:2048-2049`, `apps/utils.py:100-112`) and copies the
  backup's in (`:2053-2056`): every file is new, unless the removal
  failed, which is logged and not raised (`apps/utils.py:114-121`).
- **A backup is hot unless the App says otherwise.** Only
  `backup: cold` stops the App before the copy and starts it after
  (`apps/app.py:1790-1792`, `:1810-1812`). Otherwise `/data` is put into
  the archive while the App runs: one pass over the folder in the
  order the filesystem lists it (securetar `__init__.py:1869-1891`), each
  file taken by `tarfile`'s `add`, which reads its length at its `lstat`
  and copies that many bytes (`tarfile.py:2252-2254`, `:2297`,
  `:2408-2410`, `:2443`). A file that grows during the copy is taken as
  its prefix at the `lstat`; one that is shorter when read fails the
  App's part of the backup (`tarfile.py:249-257`, securetar
  `:1892-1899`, `apps/app.py:1940-1942`), and the backup goes on without
  it (`backups/backup.py:706-707`, `:738-739`).
- **Core's backups take the same path.** A backup that includes all
  Apps asks the Supervisor for a partial backup
  (core `homeassistant/components/hassio/backup.py:302-304`, `:374-376`),
  which backs up each App by the same `backup()`
  (`api/backups.py:434`, `backups/manager.py:557`,
  `backups/backup.py:705`). ha-airlock's `backup_create` starts one of
  these (ADR 0018).

ha-airlock set no `backup:` key, so every backup of it was hot. Inferred
from the lines above, not observed: an append whose bytes are partly in
the file at the `lstat` leaves a cut line in the archive; a store
replaced between the `lstat` and the read is taken as a prefix of the
new file, or fails the App's part of the backup; and the files are taken
at different instants, so the journal and the audit log in one archive
need not agree.

## Decision

1. **`backup: cold`** in `addon/config.yaml`. The Supervisor stops the
   App before it copies `/data` and starts it after; the copy is of a
   folder no process writes.
2. **No `backup_pre` or `backup_post`.** They run a command in the
   running container (`apps/app.py:1760-1770`), which in ha-airlock's
   image, without a shell, would be a second process of the binary
   asking the first to hold its writes; a hold whose release the
   Supervisor may never send needs a timeout, after which the copy is
   hot again. `cold` ignores them (`apps/app.py:1790-1795`, `:1810-1812`; a
   warning says so, `apps/validate.py:233-239`).
3. **No `backup_exclude`.** Leaving the audit log out of the backup
   leaves out what the backup is for.
4. **A torn last line still refuses the start.** The open does not cut
   a log's tail back to its last whole line: the backup no longer makes
   one, and a server that shortens its own audit log at start is one
   more path by which records disappear.
   - *Extended 2026-12-31 (owner chose).* The process whose write failed,
     as on a full disk, takes back exactly what it wrote of that line: it
     knows the file's size before the write and the bytes, and gave no
     receipt for them. It cuts only where the file ends in exactly these
     bytes, syncs, and takes no more entries until a restart, as before.
     Where that fails the torn line is left. The check at a start stays as
     strict as it was: a start knows neither who tore a line nor whether
     it was confirmed. Without this, a disk that was full once kept the
     server from starting after space was free again.
     Guards: `TestATornWriteIsTakenBackAndTheNextStartOpensTheLog`,
     `TestATornWriteIsLeftWhereTheFileEndsInAnothersBytes`,
     `TestATornWriteRefusesEveryLaterAppendAndLeavesTheTailForTheOperator`
     (`internal/audit`).

## Consequences

- A backup of the App, an automatic one included, stops ha-airlock for
  the seconds its data folder takes to copy. Tool calls in flight end as
  a stop ends them (ADR 0015), an approval waiting is gone, and the
  sidebar page is away for that time.
- `backup_create` starts a backup that may include ha-airlock itself.
  Core answers it once the backup has started (ADR 0018); the stop
  comes when the Supervisor reaches the App. Whether the answer is
  recorded before the stop was not measured; if the stop comes first,
  the call is closed as `outcome_unknown` at the next start (ADR 0016).
- The key comes with the App's configuration from the repository, which
  changes only in a release commit (ADR 0039): it is released with
  0.111.0. An installed App takes it at the update to that release
  (measured, *On the release*; the Supervisor's lines not read).

## Better than others, better than before, the right cut

- **Better than others.** The comparison targets are the other ways the
  Supervisor offers (decisions 2 and 3) and a server that repairs a torn
  tail at start (decision 4): `cold` is the only one that gives a
  consistent copy by itself, of every file at one instant. Whether
  ha-mcp keeps state a torn copy would break was not read.
- **Better than before.** Before, a backup taken while ha-airlock wrote
  could restore to an App that does not start; now every backup is of a
  folder at rest, which no reading of the stores needed to be safe.
- **The right cut.** The consistency comes from the one party that
  copies the folder, by a declaration the Supervisor enforces, not from
  code in the server; the server's strict open stays as it is.

## Guards

- `TestTheAppIsBackedUpStopped` (`internal/repoguard`): `addon/config.yaml`
  sets `backup: cold` once and none of `backup_pre`, `backup_post`,
  `backup_exclude`. Bite: without the line, "sets backup 0 times"; with
  `backup: hot`, "sets \"backup: hot\"".

## Measured

On the test instance (Supervisor 2026.12.4, Home Assistant OS
19.0.dev20261022 on amd64, Core 2026.12.3), ha-airlock 0.110.0, on
2026-12-21:

- **Three restarts in 1.6 s.** Each new process logs its first line
  after the last line of the one before; none was refused with "audit
  log is in use". Had the containers overlapped, the later start would
  have stopped with that refusal (ADR 0013, point 5).
- **Hot backups during calls.** Two partial backups of the App while a
  client called `area_list` (and was refused as too many calls, which is
  recorded as well): the App kept running, no start in its log. The
  archive's log ended with a line end and `ha-airlock audit verify`
  read it whole (`ok: 355 records`); every store was valid JSON. A cut
  line was not caught: the window is a part of one append.
- **A cut line refuses the restored App.** The same backup with the
  last line of `audit.jsonl` cut in half, restored: `cannot start …
  audit log is broken: line 908: last line is incomplete`. The control,
  the backup as taken, restored: the App started.
- **`backup: cold` stops the App for the backup.** That backup with
  `"backup": "cold"` written into the App's system configuration in
  `addon.json` and restored; the restore stores it as the App's
  (`apps/app.py:2012-2014`, `apps/data.py:63-68`), and the backup mode
  is read from the App's data (`apps/model.py:548-550`); that this data
  is the stored system configuration was shown by the stop, not read. A partial backup of the App asked at 09:16:41.8 UTC, the App's
  next start logged at 09:16:42.330 UTC. Restored as taken again, a
  backup left the App running.

### On the release

ha-airlock 0.111.0, installed on the test instance by the Supervisor's
update from 0.110.0 after a store reload, on 2026-12-21: a partial
backup of the App asked at 09:55:58.446 UTC, the App's next start logged
at 09:55:58.935 UTC; the archive's log read whole by `ha-airlock audit
verify` (`ok: 908 records`). The update installs the key; before it,
on 0.110.0, a backup left the App running (above).

## Unverified

- That Docker kills the container when the stop's timeout elapses: only
  aiodocker's docstring says so.
- A race between the Supervisor's watchdog restart and a manual one
  beyond the group lock (`apps/app.py:2147`, `:2206-2207`).
- A cut line in a hot backup in practice: inferred from the copy's
  lines, not observed.

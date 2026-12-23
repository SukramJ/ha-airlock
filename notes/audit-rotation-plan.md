# Plan: the audit log is kept in segments (ADR 0054)

ADR 0052 *Limits* and F15 (`notes/seam-hunt-findings.md:74-77`): the log
grows for good and is read whole at every start, page view and snapshot.
Plan and fact note by Fable, 2026-12-23. Nothing here is built or
measured. The owner chose D1 (a), D2 (a), D8 (b) and D9 (a) on 2026-12-23;
the rest is decided by default (recommendation).

## Fact note

This repository @e07df00. "Read" means read at that commit; nothing was
run.

- **Every read is the whole file.** `Open` verifies from line 1
  (`internal/audit/audit.go:305`); `Read` and `Each` walk it whole and
  compare with the head in memory (`:862`, `:933`, `:967`, `:983`); `Last`
  is `Each` (`:944`). `walk` starts at seq 1 and the genesis hash
  (`:488`, `:502-506`, `:1030-1035`).
- **Pairing is over the whole walk** (`:489`, `:519-522`): an outcome
  naming an intent that is not open is a break (`:555-557`). `Open` keeps
  the open intents (`:310-315`); `CloseLeftOpen` closes them (`:347`).
  `pairs.unknown` holds every intent ever closed as unknown (`:537`,
  `:570-572`); the start hands them all to the journal
  (`cmd/ha-airlock/serve.go:455`), which matches by number only
  (`internal/changes/changes.go:296`).
- **Every write is announced** (`internal/gate/gate.go:393-396`; callers
  `:507`, `:1703`, `:2020`, `forget.go:89`; `internal/provision/provision.go:175`).
  An intent is announced after the approval, just before the write
  (`gate.go:502-507`, `:1696-1703`), so a waiting approval holds none open.
- **State read from the log at start** (`serve.go:353-371`): restores and
  their acknowledgement (`internal/restored/restored.go:63`, `:73`),
  revocations (`internal/oauth/store.go:270`), the kill switch's last
  record (`internal/halt/halt.go:71`), the last rule set
  (`internal/rulestore/rulestore.go:178`); the restores' times go on to
  the lineage (`serve.go:371`, `internal/lineage/lineage.go:216-226`,
  used at `gate.go:888`).
- **An older server on a line of a higher `v`**: chain checked through,
  then `ErrNewer` (`audit.go:494-495`, `:510-517`); `Open` refuses
  (`:305-309`), `audit verify` exits 4 (`cmd/ha-airlock/main.go:251-256`).
  Measured for 0.105.1 on a log ending in one `"v":2` line (ADR 0037
  *Measured*). A file whose first line is not seq 1 is `ErrBroken`,
  "line 1: sequence number is N", checked before the format
  (`:1030-1031`): read, not measured.
- **The lock** is a flock on the descriptor of `audit.jsonl`
  (`audit.go:322-335`, `lock_unix.go:21-41`), on an inode (ADR 0013
  decision 7); readers take none (decision 4).
- **The snapshot** holds every regular, undotted file at the top of the
  data directory except the log, the marker and `options.json`, read
  whole into memory (`internal/snapshot/snapshot.go:152-174`, `:205-209`);
  directories are not entered. The boundary verifies the whole log
  (`:214-234`); the restore verifies up to the boundary, reads the tail
  into memory, truncates (`:549-553`, `:437`, `:470`). A manifest of
  another format refuses the start (`:378-380`). With the marker present
  `Restore` changes nothing (`:404-408`). An empty log and no store is the
  first start (`:425-426`).
- **`datafile.Write`**: temp, sync, rename, directory sync
  (`internal/datafile/datafile.go:42-74`); `Sweep` works on any directory
  by pattern (`:93-106`).
- **AppArmor**: `/data/** rwk` (`addon/apparmor.txt:48-49`) covers a
  subdirectory and its locks; `tools/measure put` refuses a build whose
  `config.yaml` or `apparmor.txt` differs (`notes/measuring-unreleased.md:24-27`),
  and this slice changes neither.
- That the Supervisor removes `/data` before a restore: taken from ADR
  0046 and `notes/hot-backup-plan.md:38`, not read again.

### Question 1: the owner moves `audit.jsonl` aside and restarts

ADR 0037 names this as the way on (`docs/adr/0037-the-audit-logs-format-only-grows.md:73`). `Open`
creates an empty file (`audit.go:323`); the marker stands, so nothing is
recorded about it (`snapshot.go:404-408`).

| Reader | What happens | |
| --- | --- | --- |
| Rules | file without a record: broken store, every call refused until an administrator accepts or resets (`rulestore.go:199-201`) | closed |
| Kill switch | the flag file alone keeps it engaged (`halt.go:47-52`, `:76`); released only if the flag is gone too | closed |
| Revocations | `revokeLocked` records, then saves (`store.go:563-564`). A grant revives only where that save failed or an older `grants.json` stands: the cases `Open` reads the log for (`store.go:189-191`) | open, narrow |
| Restores | times and the pending acknowledgement vanish (`restored.go:61-80`): the page's notice goes, and `Cut.Forgotten` is zero, so `gate.go:888` no longer cuts history at a restore | open, narrow |
| Journal | seq starts at 1 again; a later `outcome_unknown` for intent *n* marks an old, made change with `Intent` *n* unconfirmed (`changes.go:296`). Intents the old log left open are never closed | wrong, not open |

A defect on its own, low: a log begun anew beside opened stores is silent
and loses what only the log held. Fix in PR 0 (D12), whatever D1 says.

## Design

**A segment is closed by its last line. No file is renamed, rewritten or
truncated by a rotation.**

- `audit.jsonl` is the first segment and keeps its name, its inode and the
  lock for the life of the data directory (ADR 0013 unchanged). Later
  segments are `audit/<first seq, 20 digits>.jsonl`. The name is checked
  against the first line's `seq`, never trusted for it. The active segment
  is the last one; it alone has no closing line.
- `seq` and `prev` run on over the boundary: one chain, one numbering.
  Every reference by number (journal `Intent`, `before=`, "line n" in a
  message, a restore's record) stays unique.
- Three lines of format 2 (`entry.v: 2`); every other line stays format 1,
  so a log never rotated is one an older server still opens.
  - `segment_closed`, the last line of a segment, `arguments: {"next": K+1}`.
    An older server finds its chain whole and a newer line: `ErrNewer`,
    exit 4, no start, the file untouched, which is ADR 0037 decision 4. A
    segment cut short lacks it, which the chain alone never showed
    (`audit.go:12-14`).
  - `segment_opened`, the first line of a later segment: `seq` K+1, `prev`
    the closing line's hash, `arguments`: the standing events with their
    kind (`last` or `all`), the number of `carried` lines that follow, and
    the intents closed as unknown, by number.
  - `carried`, one per record still in force: a new optional field
    `carried` holding the earlier line verbatim (`hash` and `entry` bytes),
    so each checks against its own hash, and against the earlier segment
    while that is there.
- **Standing events are declared** to `audit.Open` by the composition
  root: `kill_switch`, the rule set, `restore_acknowledged` and
  `segments_removed` as *last*; `grant_revoked` and `data_restored` as
  *all*. `Each` and `Last` answer from the active segment (its carried
  lines, then its records) and **refuse an event that is not declared**:
  a state reader added later cannot lose its state at a boundary
  silently. Their callers do not change. A segment opened before an event
  was declared says so in its first line; with the earlier segment gone,
  the read fails and the start with it.
- **Rotation** runs in `Append`, under its mutex, before the line is
  written, and so also at the first append of a start: the active segment
  holds 16 MiB or more and no intent is open. Steps: (1) append and sync
  `segment_closed`; (2) write the next segment whole, its first line and
  the carried lines, with `datafile.Write` in `audit/` (temp
  `.segment-*`); (3) append to it. Killed after (1): `Open` finds the last
  segment closed with no successor, folds the standing set from it and
  does (2). Killed in (2): the temp file is swept under the lock. (1) or
  (2) failing is `ErrFailed`: every call is refused until a restart, as
  for any append.
- **No write crosses a boundary**: pairing, `CloseLeftOpen` and the
  page's pairs stay inside one segment. The price is a soft limit: a
  segment grows past 16 MiB while intents overlap without a gap, and is
  closed at the latest by the next start (after `CloseLeftOpen` none is
  open).
- **Readers** take, under the mutex, the active segment's path, size, seq
  and head; a rotation after that only adds beyond the size they read to.
- **Start** verifies the active segment and that its first line continues
  the last line of the segment before (one read of that file's end). A
  goroutine, ended with the serve context, then verifies the closed
  segments once and the page shows what it found. A break in a closed
  segment no longer stops the start: it cannot be buried, the segment
  takes no more lines.
- **A closed segment that is missing with no record of its removal**: the
  server starts (what is in force is carried), records `segments_missing`
  once, the page lists it. With no record at all beside opened stores:
  PR 0.
- **Snapshot**: `Boundary` gains `segment` (its first seq); `bytes` is the
  offset in that file, `records` and `head` as now. The manifest stays
  format 1 while the active segment is `audit.jsonl`, so a backup of a log
  never rotated restores on an older release; otherwise format 2, which
  an older server refuses (`snapshot.go:378-380`). `Take` lists `audit/`
  before and after the boundary and takes the instant again if the active
  segment changed. `Restore` sets aside whole every segment that begins
  after the boundary, and cuts the boundary's segment as today: the cut
  takes its closing line away, so it is the active one again. A backup
  taken across a rotation needs nothing more. A manifest of an older
  release names no segment: `audit.jsonl`, as today. Closed segments are
  in the archive as files at rest; the hook reads none of them.
- **`audit verify PATH`**: a file is one segment, and the output says
  when it is closed and where the log goes on, or that it begins at
  record K "anchored by its own first line"; a directory is the whole
  log: order, links, carried lines against their originals, removals
  against what is absent. Exit codes unchanged; a missing segment no
  record removed is status 1.
- **The page**: totals, filters and search speak of the records read, by
  default the active segment; "Older" goes on into the segment before,
  which is verified as it is read, at most a fixed number of segments a
  request. A list of segments: records, times, size, present, removed
  (by whom, which record) or missing.
- **Retention (D8 b)**: an administrator removes the oldest closed
  segments on the page. First the record `segments_removed` (through
  which seq, the hash of the last line removed, bytes, `approver`), then
  the files, then the directory sync; a start that finds the record and
  the files ends the removal. Refused while a snapshot's manifest stands.

### What the design does not meet

- An older `audit verify` given a later segment says "broken, line 1:
  sequence number is K", not "newer". With one numbering this cannot be
  had; ADR 0037's promise holds for `audit.jsonl`, and ADR 0054 says so.
- A start no longer proves every record before it serves.
- After a removal a verifier proves: the chain from the oldest segment
  present, and that the record of the removal names the hash that segment
  continues. Not what the removed records said, unless the owner kept
  them: a kept segment still verifies alone and ends in that hash.
- Removing the active segment by hand is a cut at the end, as before, now
  a segment long.
- The carried set grows with every revocation, restore and unknown
  outcome ever recorded. All are acts of a person or failures; no lapse
  is planned.

### Rejected

- **The active file keeps the name, closed ones are renamed**: an older
  server calls a sound log broken, and the locked inode changes at every
  rotation.
- **Numbering from 1 in each segment**: the numbers in the journal and on
  the page name two records.
- **State read from old segments**: the start is unbounded again and a
  deletion changes what is in force.
- **State only in the stores**: the log stops being the check on them.
- **One state object in the first line**: bounded by one line, and not
  checkable record by record.
- **Carrying open intents over the boundary**: pairing then spans files
  and a segment no longer verifies alone.
- **Rotation by time**: many small segments on a quiet system, no bound
  on a busy one.
- **An index of closed segments**: a second store to keep true.
- **Compressing closed segments**: a second representation of hashed
  bytes, and a dependency question.

## Decisions

**Owner** marks what is hard to reverse once released.

| | Decision | Options | Recommendation |
| --- | --- | --- | --- |
| D1 **owner** | Names on disk | (a) `audit.jsonl` stays the first segment, later ones in `audit/`; (b) `audit.jsonl` stays the active file, closed ones renamed into `audit/`; (c) `audit.jsonl` becomes a one-line signpost at the first rotation, every segment in `audit/` | (a): nothing moves, the lock stays, an older server says "newer". (b) keeps the live path for whoever tails it, at the cost above. (c) is one shape but moves every owner's log once |
| D2 **owner** | Format 2 | (a) the three lines and the field `carried` as above; (b) the state as one object in `arguments`; (c) no closing line | (a). (c) lets an older server append to a closed segment |
| D3 | Standing events | the six above, declared; undeclared reads refused | by default |
| D4 | Writes open at the boundary | wait for no open intent; carry them; rotate at start only | wait, by default |
| D5 | When | 16 MiB, at start and running, a constant; a setting; by time | constant, by default; the measurement may move the number |
| D6 | Start | active segment and link, the rest in the background; everything; active only | first, by default |
| D7 | Missing segment, no record | start, record, show, verify 1; refuse the start | first, by default |
| D8 **owner** | Retention | (a) keep all; (b) an administrator removes the oldest, on record; (c) automatic by size or age | (b). (c) lets a loud client push evidence out with nobody looking |
| D9 **owner** | Removing the first segment (only with D8 b) | (a) `audit.jsonl` is replaced by a one-line signpost of format 2 (new file locked before the rename onto it), so an older server still says "newer"; (b) the first segment is never removed | (a). Removing it bare is not offered: an older server would begin a new chain in silence |
| D10 | The page | the active segment, older on request, a bound per request; the whole log each view | first, by default |
| D11 | `audit verify` | file or directory, no new exit code | by default |
| D12 | Log begun anew beside opened stores | treat as a restore at rest: `data_restored` saying so, every grant ended (ADR 0051), lineage `Lost` now, the journal's intent numbers cleared; leave it | fix, by default |
| D13 | Manifest | format 2 only once rotated | by default |

## Slices

All but the page's application are security paths: the coordinating
session implements; Fable reads each before it merges.

0. **PR 0, fix (D12)**: `internal/snapshot` (a further origin),
   `cmd/ha-airlock/backup.go` (`settle`), `internal/lineage`,
   `internal/changes`; ADR 0053, `docs/audit-log.md`, CHANGELOG. The
   journal's numbers are cleared, the rest is read from the record.
1. **PR 1, segments read and written**: `internal/audit` (anchor for
   `walk`, format 2, the three lines, standing events, rotation, recovery
   at `Open`, `testdata/format-2.jsonl`), `cmd/ha-airlock/serve.go`
   (declaration, background check), `main.go` (`audit verify`). The limit
   is a field the tests set.
2. **PR 2, snapshot and restore**: `internal/snapshot`,
   `cmd/ha-airlock/backup.go`; the `WithRestore` seam hands over the
   segments, not one file.
3. **PR 3, the page**: `internal/audit` (`Read` over segments),
   `internal/panel/api.go`, `web/` (delegable: `impl`), `make web`.
4. **PR 4, retention (D8, D9)**: `internal/audit` (removal, signpost),
   `internal/panel`, `web/`.
5. **PR 5**: ADR 0054, which names what it amends in ADR 0013, 0037, 0047, 0052;
   `docs/audit-log.md`, `addon/DOCS.md`, CHANGELOG; `tools/measure put
   -grow N` (appends filler records to the backup's own log through
   `audit.Open`, so the stores still match it). Then the measurement,
   then the release. PR 1 to 4 may ship together; none is released alone
   before PR 2 (a rotated log needs its restore).

## Guards

Bite lines are named by what they do; they do not exist yet.

`internal/audit`:

- `TestAClosedFirstSegmentIsNewerToFormatOne`: the released `walk` (a copy
  kept in the test) gives `ErrNewer` on a closed `audit.jsonl`. Bite: `v`
  on `segment_closed`.
- `TestTheChainRunsOnOverASegment`. Bite: `prev` of the first line taken
  from the head.
- `TestASegmentIsNotClosedWhileAWriteIsOpen`. Bite: the open-intent
  condition.
- `TestAStartAfterAKillAtEachStepOfARotationOpens` (after the closing
  line; with a temp file). Bite: the recovery in `Open`.
- `TestALineAfterAClosingLineIsABreak`,
  `TestACarriedLineThatIsNotItsOriginalIsABreak`,
  `TestAnAppendOfASegmentLineByACallerIsRefused`.
- `TestAReadOfAnEventThatIsNotStandingIsRefused`. Bite: the check in
  `Each`.
- `TestAReaderBesideARotationSeesItsInstant`.
- `TestTheSecondFormatVerifiesAndEncodesAsItDid`;
  `TestTheReleasedFormatVerifiesAndEncodesAsItDid` stays green untouched.
- `TestASecondOpenOfARotatedLogIsRefused` (ADR 0013 after a rotation).

`cmd/ha-airlock`, through `newApp`, each on a log rotated and its old
segments deleted:

- `TestServedRevocationHoldsOverASegment` (grants file put back). Bite:
  `grant_revoked` in the declaration.
- `TestServedKillSwitchHoldsOverASegment` (flag removed),
  `TestServedRulesLoadOverASegment`,
  `TestServedRestoreWaitsOverASegment`,
  `TestServedUnknownWriteIsNotedOverASegment`. Bite: each one's
  declaration.
- `TestEveryEventReadAtStartIsStanding`: a start with one declaration
  removed fails. Bite: the refusal.
- `TestServedCallsAreRecordedAcrossARotation`: calls in parallel over a
  limit of a few lines; every call has its record, the directory
  verifies. Bite: the switch to the new file after the closing line.
- `TestAHotCopyAcrossARotationRestoresToItsSnapshot`,
  `TestASnapshotOfAnEarlierReleaseRestores`,
  `TestAStartCostsOneSegment` (counts bytes read through the opener).
- `TestAuditVerifyReadsADirectoryAndNamesAGap`.
- `TestServedRemovalIsOnRecordBeforeAFileIsGone`,
  `TestARemovalCutShortIsEnded` (PR 4). Bite: the append before the
  unlink.
- PR 0: `TestALogBegunAnewBesideStoresEndsEveryGrant`. Bite: the new
  origin.

`internal/snapshot`: `TestASnapshotCutByARotationIsTakenAgain`. Bite: the
second listing.

## Measurement (test instance, ADR 0043)

1. **Large log.** B0 grown by 200 MiB (`put -grow`). Release 0.113.0 on
   it: time to listen, time of one page view, time of the hook. The
   build on the same backup: the same three, the files under `audit/`,
   `audit verify /data` exit 0. The release is the control: its times
   grow with the size, the build's do not. If the release's do not
   either, the slice bounds nothing measured and the plan is wrong.
2. **State over a boundary.** Kill switch engaged, one grant revoked, a
   restore not acknowledged; rotate; delete the closed segments and the
   flag by hand; restart. Engaged, ended, still waiting. Control: the
   same deletion of `audit.jsonl` on 0.113.0 (question 1's table).
3. **Downgrade.** `back` to 0.113.0 on a rotated data folder kept aside:
   the App does not start, "written by a newer ha-airlock"; its `audit
   verify` exits 4 on `audit.jsonl` and 1 on a later segment. Control: a
   folder never rotated starts.
4. **Backup across a rotation.** Calls looping at the limit, partial
   backup, restore: starts, verifies, the tail and later segments set
   aside. Control: the archive without `backup-snapshot/`.
5. **A segment changed.** One byte in a closed segment: the server
   starts, the page names the segment, `audit verify` exits 1. Control:
   unchanged, exit 0.
6. **Removal** (PR 4): removed on the page, the record precedes, `audit
   verify` exit 0 naming the range; a segment deleted by hand: exit 1.

Not performable on the instance: a kill between the steps of a rotation
(the tests do it).

## Better than

- **Others:** ha-mcp and Core's `mcp_server` keep no chained log
  (unverified, as in ADR 0037). Against rotation as logrotate does it:
  no rename, no copy-truncate, no line outside the chain, and a closed
  file says that it is whole.
- **Before:** start, page and snapshot cost one segment; a file cut short
  shows; deleting old records no longer changes what is in force; the
  disk can be freed on record.
- **The cut:** `internal/audit` owns files, chain and carrying and knows
  no event's meaning; each reader keeps its fold and declares its event
  at the composition root; `internal/snapshot` still states one instant;
  the page decides nothing.

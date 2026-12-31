# ADR 0054 — The audit log is kept in segments

- **Status:** accepted, 2026-12-23
- **Amends:** ADR 0013 (what is locked), ADR 0037 (format 2, and what an
  older `audit verify` says), ADR 0047 (what a snapshot states and a restore
  sets aside), ADR 0052 (*Limits*: a log that only grows)
- **Plan:** `notes/audit-rotation-plan.md`, decisions D1 to D13

## Context

The audit log was one file, and it is never shortened. Every start, every
view of the page and every backup's hook read all of it, so each got slower
for good, and a full disk stops every write. Nothing old could be given up
either: the start reads from the log what no store may answer alone, namely
the kill switch, the hash of the rules, the ended approvals and the
restores.

## Decision

1. **`audit.jsonl` is the first segment; later ones are `audit/<first
   record's number, 20 digits>.jsonl`.** Numbers and the hash chain run on
   over the files. The first file keeps its name, its inode and with it the
   lock.
2. **A segment is closed at 16 MiB of its own lines, before the next
   record**, and only while no announced write is open: a write and its
   outcome stand in one file, and each file verifies alone.
3. **Format 2 is three lines.** `segment_closed` ends a file,
   `segment_opened` begins the next, `carried` repeats a record that is
   still in force, byte for byte with its hash. Every other line stays
   format 1. An older server on a closed `audit.jsonl` says that a newer
   one wrote it, and does not start.
4. **What is in force is carried.** The composition root declares the events
   a start reads, and whether the last record or all are carried. A
   read of an event not declared is refused, so a store that begins to read
   one cannot get an answer from the newest file alone.
5. **A segment's first line names the events all segments before it hold.**
   A later release that declares one more event reads it from the old files;
   where one is gone, an event never written is known to have no record, and
   an event that was written stops the start.
6. **A start checks the newest segment and its link to the one before**; all
   of them are checked once in the background. A finding there is
   logged and shown and stops nothing: no line is appended to a closed file.
   A start refuses an `audit.jsonl` that was begun anew beside the segments
   of an older log: which of the two holds what is in force is not for it to
   guess.
7. **Segments that are gone are recorded** as `segments_missing`, once for
   the same ones, and `audit verify` exits 1.
8. **An administrator removes the oldest segments, on the page.** First the
   record `segments_removed` (up to which record, the hash the log goes on
   from, bytes, who, and which records were gone before), then the files,
   the oldest first. A start ends a removal cut short, but leaves an
   `audit.jsonl` that is not whole. It is refused while a backup is under
   way; one that begins between the question and the record keeps the files
   until the next start that finds no backup under way. What only the old files hold in force is carried
   into a new segment first. Nothing is removed without a person, so the
   server says when it is time: a notice on the page and in the App's log once
   the segments take more than 1 GiB or less than 1 GiB is free on their disk,
   looked at when it starts and every 15 minutes, not with every record.
9. **A line of format 2 stands in the first segment's place once that is
   gone** (`log_moved`), locked before it takes the name. An older server
   would otherwise begin a new chain there without a word.
10. **The active segment is locked beside `audit.jsonl`** (ADR 0013): with
    the first file moved away by hand, a second process could lock a new one
    in its place and append to the same segment. A new segment is locked
    before it has its name. A start lists the segments
    again once it holds the lock, and refuses a log that went on meanwhile;
    no rotation replaces a file that has the next segment's name.
11. **The page reads the newest segment, and older ones as far as a page
    needs, at most four a request**, and none across a gap. Counts and filters say which records
    they speak of. It lists the segments with their state.
12. **A snapshot names the segment its boundary is in**, by a manifest of
    format 2 only where that is a later one. A restore sets every segment
    behind the boundary aside.
13. **The writes of unknown outcome the log remembers are the last 10,000**:
    each segment's first line names them, and a line has a limit.

## Limits

- An older `audit verify` given a later segment says "broken, line 1", not
  "newer". With numbers that run on this cannot be had. ADR 0037's promise
  holds for `audit.jsonl`.
- A start no longer proves every record before it serves; the background
  check does, some time later.
- After a removal the chain is proved from the oldest segment left, and that
  this one goes on from the hash the removal names. What the removed records
  said is not, unless a copy was kept: it verifies alone and ends in that
  hash.
- The hash has no key, as before: whoever can write the files can write a
  removal too.
- Removing the newest segment by hand is a cut at the end, as before, and
  now up to a segment long. The start goes on in a new one and says so in
  its first line (`after_stop`).
- An `audit.jsonl` damaged so that it reads well and lacks its closing line
  stops the start (decision 6).
- What is carried grows with every ended approval and every restore. All are
  acts of a person, or an end after abuse.
- A segment grows past 16 MiB while an announced write is open.
- With `audit.jsonl` moved away by hand under a running server before the
  first rotation, no other file says that the log is in use: a second process
  begins a log of its own there, as one that finds no log does.
- A snapshot whose backup never removed it puts a removal off for one more
  start: a server that stops cleanly removes the snapshot. After a kill it
  stands until a clean stop or the end of a later backup, and the removal
  waits for the start after that.
- While a removal is put off, a shorter one is refused: a start ends the last
  on record only.
- A later release that makes a record of a newer format standing must raise the
  format of the `carried` line too: this one calls such a line broken, not
  newer.

## Alternatives

- **The newest file keeps the name, closed ones are renamed.** An older
  server calls a sound log broken, and the locked inode changes at every
  rotation.
- **Numbers from 1 in each segment.** The numbers in the journal and on the
  page would name two records.
- **What is in force read from old segments, or kept in the stores alone.**
  The first ties the start to every old file; the second takes the log away
  as the check on the stores.
- **One object with the state in the first line.** It cannot be compared
  record by record with the originals.
- **Rotation by time, compressed segments, an index of them.** Many small
  files or no bound; a second form of hashed bytes; a second store to keep
  true.
- **Removal by age or size without a person.** A loud client could push the
  records of what it did out, with nobody looking.

## The three questions

- **Better than the comparison targets?** ha-mcp and Core's `mcp_server`
  were not read for this: unverified. Against rotation as logrotate does it:
  nothing is renamed or copied and cut, no line is outside the chain, and a
  closed file says that it is whole.
- **Better than before?** Start, page and hook cost one segment, not the
  log. A file that is gone shows. Giving up old records changes nothing
  that is in force, and is on record.
- **The right cut?** `internal/audit` has the files, the chain and the
  carrying, and knows no event's meaning; each reader keeps its fold, and the
  composition root declares what is standing; `internal/snapshot` still
  states one instant; the page decides nothing.

## Measured

Test instance, Core 2026.12.3, 2026-12-23, by ADR 0043: a build of commit
2a25f46, the code that became 0.114.0, against 0.113.0 built from its tag.
Both were restored from the same backup, its log grown to 217 MiB of disk by
51,200 records.

1. **What grew with the log no longer does.**

   | | 0.113.0, 217 MiB | build, 217 MiB closed | build, 15.7 MiB in the active segment |
   | --- | --- | --- | --- |
   | container start to `listening` (3 starts) | 11.8 to 12.6 s | 0.20 to 0.22 s | not measured |
   | the page's audit view (5) | 2.0 to 2.3 s | 5 to 28 ms | 0.15 to 0.21 s |
   | the backup's hook (3) | 2.1 to 2.3 s | 0.11 to 0.14 s | 0.26 to 0.29 s |

   The first start of the build closed the 217 MiB file and began a segment of
   17 KiB. The background check of all 52,553 records found them whole; how
   long it takes was not measured. `audit verify /data` exits 0.
2. **What is in force outlives the files.** Kill switch engaged, one of two
   approvals ended, a restore not acknowledged; then calls until the log
   rotated. `audit.jsonl` and the flag file were deleted and an older
   `grants.json` with both approvals put back. After the start: still halted,
   the restore still waiting, the ended client's refresh token refused, the
   other's accepted. Control, the same deletion on 0.113.0: not halted, no
   restore shown, both refresh tokens accepted.
3. **0.113.0 does not start on a rotated folder**: "the audit log was written
   by a newer ha-airlock", and the files were unchanged by their hash. Its
   `audit verify` exits 4 on `audit.jsonl` and on the line that stands in a
   removed one's place, 1 on a later segment. Control: on a folder the build
   had opened and never rotated, 0.113.0 starts.
4. **A backup copied while the log rotated is restored to its snapshot.** The
   archive held 49,471 bytes behind the boundary and the next segment; both
   were set aside, the first record of the rest follows the boundary's hash,
   and the log verified. Control, the same archive without
   `backup-snapshot/`: nothing was set aside. The copy was stretched by
   300 MiB of filler so that the rotation fell into it.
5. **One byte changed in the closed segment:** the server starts and logs the
   file and line, the page shows both as an error, `audit verify` exits 1.
   Control: with the byte put back, exit 0.
6. **Removal on the page:** a number that ends no closed file was refused. The
   record `segments_removed` names the administrator, the range, its last
   hash and the bytes; the signpost was written after it; `audit verify`
   exits 0 and names the range, also after a restart. Control: the same file
   deleted by hand, exit 1, and the start records `segments_missing`.

All of it ran under the App's enforced AppArmor profile. Not measured then: a
kill between the steps of a rotation and a backup whose boundary is in a
later segment (10 and 11).

The fixes of 0.114.1 were measured the same way on 2026-12-24, Supervisor
2026.12.4: a build of commit 8a97470 against 0.114.0, on a log of four
segments.

7. **A start removes nothing beside a snapshot.** Up to record 1478 was removed
   on the page, a snapshot written by the App's own hook, the container killed
   and the two removed files put back. The start left both and logged that the
   removal is on record and not ended; a removal up to record 1373 was refused
   as shorter. After a clean stop, which removed the snapshot, the next
   start ended the removal and `audit verify` exits 0. Control, the same on
   0.114.0: the first start removed both files with the snapshot standing.
8. **A rotation in service under the enforced profile:** 25 refused calls
   closed a segment and began the next, and the log verified. A second
   `serve` in the container was refused, also with `audit.jsonl` moved away.
   Not measured: a second start that falls into the rotation itself (tests
   only).
9. **The Supervisor starts no App during its backup.** A start asked for
   through its API while the data was copied was refused ("not ready to
   perform this operation"), for an App stopped before the backup and for one
   killed during the copy. Control: the same start after the backup ran. So no
   start through it falls into the backup of a stopped App, which writes no
   snapshot. What starts the container past the Supervisor is not
   held back: `docker start` during the copy ran the server, and the snapshot
   was left standing.

   From the source (@7d0abca44f): the backup holds the App's lock over the
   copy (`supervisor/apps/app.py:1838-1949`), a start needs it
   (`:1619-1623`), and the watchdog waits while it is held (`:2156-2166`).

Measured the same way later on 2026-12-24, a build of commit 0250b6d, whose
code for the log is that of 0.114.1:

10. **A kill between the steps of a rotation.** The server was sent SIGKILL
    from the host once a step was seen on the disk: after the closing line
    (twice), with the next segment's temp file there (once), after its rename
    (twice). In the first three the next start went on in a new segment that
    says `after_stop`, the temp file was gone; after the rename it went on in
    the one that was there. `audit verify` exits 0 each time. Control, a
    rotation without a kill: no `after_stop`. The call that began the
    rotation is on no record, and its client got no answer.
11. **A backup whose boundary is in a later segment** (manifest of format 2,
    segment 16045, record 16152): five calls were recorded while the
    Supervisor copied. After the restore those five records, 82,660 bytes,
    lie in `set-aside-after-16152/` under the segment's name, the log goes on
    from record 16152 and verifies, and the old refresh token is refused.
    Control, two backups whose archive held nothing behind the boundary:
    nothing was set aside.
12. **The background check:** 1.9 to 2.2 s from `listening` for 16,148
    records in 15 segments, 220 MB (4 starts).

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
   until the next start. What only the old files hold in force is carried
   into a new segment first.
9. **A line of format 2 stands in the first segment's place once that is
   gone** (`log_moved`), locked before it takes the name. An older server
   would otherwise begin a new chain there without a word.
10. **The active segment is locked beside `audit.jsonl`** (ADR 0013): with
    the first file moved away by hand, a second process could lock a new one
    in its place and append to the same segment.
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

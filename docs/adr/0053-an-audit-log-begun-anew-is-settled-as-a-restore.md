# ADR 0053 — An audit log begun anew beside the stores is settled as a restore

- **Status:** accepted, 2026-12-23
- **Amends:** ADR 0051 (decision 3: which folder is settled), ADR 0037
  (*Consequences*: what moving the log aside costs)
- **Plan:** `notes/audit-rotation-plan.md`, question 1 and PR 0

## Context

ADR 0037 and the App's documentation name moving `audit.jsonl` aside as a
way on after a downgrade. The start then created an empty log, and the
marker (ADR 0047) said that the folder was opened before, so nothing
recorded that the log was gone. The rules failed closed: a set no log records
is refused. The kill switch stayed as its flag file says. Three things were
known to the old log alone:

- which grants were revoked where the write to the grants' file had failed
  (ADR 0051, decision 2): such a grant came back;
- when the folder was restored, and whether that was acknowledged (ADR 0051,
  decisions 4 and 6): the history of an id's earlier holder was no longer
  cut, and the page's notice was gone;
- what the numbers in the journal of changes name: the new log numbers from
  one again, so an unknown outcome in it marked an old change unconfirmed.

## Decision

1. **Stores beside an empty audit log mean that a log was taken away.** Every
   store is written after a record, so the first start has neither. The
   same holds for a backup whose snapshot is stores without a record: the log
   was gone when it was taken.
2. **It is settled as a restore is**: recorded as `data_restored`, with
   `"log_begun": true` in its arguments, every approval ended on record, the
   page's notice until an administrator acknowledges it. The notice says what
   happened, not that there was a backup.
3. **No history of an entity from before the new log is given out**, for
   every profile and every id: a restore the old log held would have cut some of it, and which
   is not known. The record in the log is the state; no store holds it.
4. **The journal lets go of the record numbers it holds**, before the new log
   takes its first record. What was noted of a change stays.
5. **The marker is removed first and written last**, as after a restore. A
   start cut short finds the folder unmarked and does all of it again, as a
   log begun anew and not as a backup, also where its record was already
   written: nothing but the ends of grants follows that record.

## Limits

- External statistics are not cut, nor for a local client a logbook row
  that names no entity of its own: the cut goes by the row's entity id.
- A kill switch engaged by its record alone, its flag file gone, is released
  with the log. Every tool call is still refused until an administrator
  accepts or resets the rules, unless `rules.json` is gone too: the preset
  of a first start is then in force, which allows reading only.
- A log begun anew under an earlier version is not recognised: it already
  holds records.
- A file an owner puts at the top of the data folder before the first start
  counts as a store: that start is settled as a log begun anew. No approval
  exists then; the entities' earlier history is withheld.
- A log removed beside a snapshot that names records, in a folder without
  the marker, refuses the start (ADR 0047), as before.
- A write the old log left open, or closed as unknown and not yet noted in
  the journal, is not noted: the journal shows that change as made.
- A log replaced by another log, or cut at its end by hand, is not
  recognised; `rules.json` that does not match its last record is refused, as
  before.
- History from before the new log stays withheld for good, though no restore
  may have happened.

## Alternatives

- **Refuse the start**: takes away the one way on after a downgrade.
- **Record it and end nothing**: a revoked client could still be back.
- **Keep the restores and revocations in a store of their own**: two places
  that can disagree, where ADR 0051 made the log the one.

## The three questions

- **Better than the comparison targets?** ha-mcp was not read for this:
  unverified.
- **Better than before?** A log taken away was silent and could loosen what
  it had recorded. Now it is on record and shown, and loosens nothing.
- **The right cut?** `internal/snapshot` already says where a folder came
  from, and the composition root already settles it; this is one more origin.

## Measured

Test instance, Core 2026.12.3, 2026-12-23: an unreleased build (ADR 0043) of
commit 2a25f46, the code that became 0.114.0. `audit.jsonl` was moved aside or
removed with the App stopped, and the App started. The same steps on 0.113.0
are the control.

- **The build** recorded `data_restored` with `"log_begun": true` as record 1
  and the approval's end as record 2; the client's refresh token was refused.
  The page's interface named the restore with `log_begun` until it was
  acknowledged. Every call was refused until the rules were accepted.
- **0.113.0** recorded nothing and showed nothing: the client's refresh token
  was accepted.
- **History:** with the rules accepted, the build gave a new client only the
  helper's change after the new log. 0.113.0 gave the changes before it too.
- **Journal:** the 28 record numbers it held were gone, nothing else in the
  file differed; 0.113.0 kept them.
- A second start recorded no further `data_restored`, and the approval given
  since stood.

Guards:
`TestServedLogBegunAnewBesideStoresEndsEveryGrant`,
`TestServedHistoryBeforeALogBegunAnewIsWithheld`,
`TestASettlingOfALogBegunAnewCutShortRunsAgain`,
`TestARestoredSnapshotWithoutARecordIsSettledAsALogBegunAnew`,
`TestASettlingCutShortBesideAHooksSnapshotRunsAgain`,
`TestARestoreAfterALogBegunAnewWasSettledIsAnOrdinaryOne` (`cmd/ha-airlock`),
`TestForgetIntentsLetsGoOfTheNumbersOnly` (`internal/changes`).

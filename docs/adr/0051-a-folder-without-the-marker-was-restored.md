# ADR 0051 — A folder without the marker was restored: its approvals end, and a revocation stands by its record

- **Status:** accepted, 2026-12-23
- **Amends:** ADR 0047 (decision 5: the order of marker and removal; a
  folder with neither marker nor manifest), ADR 0036 (what a restore takes
  from the lineage), ADR 0048 (a limit named), ADR 0043 (a measurement ends
  the approvals)
- **Plan:** `notes/seam-hunt-state-plan.md`, sections 3 to 6

## Context

The data folder comes back from a backup as it was then. Supervisor lines
@4774881.

- A restore removes `/data` and copies the archive's in
  (`supervisor/apps/app.py:2048-2055`): what the server learned between the
  backup and the restore exists nowhere.
- So a client revoked after the backup was approved again after the restore,
  the kill switch was as it had been then, and older rules were in force. Of
  this the server recorded the restore of a snapshot (ADR 0047) and showed
  nothing. A folder from a backup of the stopped App holds no snapshot, and
  its restore was not even recorded.
- The record of entity ids forgot who held an id between the backup and the
  restore, and a local client read a removed predecessor's rows.
- A revocation whose write to the grants' file failed was dropped silently;
  the next start loaded the grant again.
- The start wrote the marker before it removed the backup's snapshot. A
  backup starting in between had its own snapshot removed.

## Decision

1. **The audit log holds the fact, and the stores are brought to it at the
   start**, as the kill switch's flag is.
2. **A revocation stands by its record.** `grant_revoked` names the approval
   in `arguments`, `{"grant": …}`. The start drops every stored approval such
   a record names. A revocation that could not be recorded or stored ends the
   access at once and says so on the page. Records written before name none
   and end nothing.
3. **A folder without the marker that is not empty was restored.** The start
   records `data_restored` and ends every approval in it, each on record. A
   folder last opened by a version before 0.112.0 has no marker either and
   nothing in it tells the two apart, so it is treated the same, once, and
   the record says both.
4. **The page says so until an administrator acknowledges it**
   (`restore_acknowledged`, naming the restore's record): the rules, the
   audit log and whether calls are halted are the backup's.
5. **The marker is written last**, after the backup's snapshot is removed.
   Until it stands a backup's hook is refused, which fails the App's part of
   that backup instead of archiving a folder no instant stands behind. A
   start cut short before the marker finds the folder unmarked and does all
   of it again.
6. **An id first seen after a restore is read from that restore on**, for a
   local client too. The restores are read from the audit log at every
   start; the lineage's file does not hold them. An id the restored record
   holds is compared by the first read, as after any stop (ADR 0042). For an
   id seen after one restore and before a second, the first stands.
7. **A record of entity ids set aside by a start that wrote no other** is
   begun as lost, not as the first.

## Limits

- An entity created between the backup and the restore, or after it, loses
  its rows from before the restore for a local client, for good. So does one
  whose id is changed after any restore: the new id is first seen then.
- A restore recorded by 0.112.0 to 0.112.3 ended no approval. It is not
  shown, and a client it brought back stays until it is revoked: its record
  lacks `{"ends_grants": true}`, and ending the approvals at the update would
  also end those given since.
- A dashboard declared in YAML after the backup is unlearned by a restore of
  the App alone, until Core starts (ADR 0048 accepts what Core lists before a
  learned reading).
- After a restore of the App alone, the journal ends at the backup: changes
  made since stand in Home Assistant and in no undo.
- A client that is active after the backup is usually refused already,
  because its refresh token is replaced at every use. The rule ends the idle
  ones and the revoked ones with it.

## Alternatives

- **Engage the kill switch** until an administrator looks: ends at one
  click, and the revived approval works after it.
- **A notice only**: leaves the revoked client working.
- **A record that marks a folder as opened**, to tell an update from a
  restore: lets a revoked client back in from every backup made so far.
- **Cut every id at the restore**: withholds all history from before it.

## The three questions

- **Better than the comparison targets?** Home Assistant's own refresh tokens
  come back with its backup. Here an approval ended is not revived by one.
- **Better than before?** Three silent losses are records, and one of them a
  sentence on the page.
- **The right cut?** `internal/snapshot` says where a folder came from,
  `internal/oauth` ends the approvals, `internal/restored` holds what waits
  to be acknowledged; the composition root orders them.

## Measured

Test instance, Core 2026.12.3, 2026-12-23: an unreleased build of the tree
that became 0.113.0 (ADR 0043), against 0.112.3 on the same objects.

- **A backup of the running App** (from 0.112.3) restored: 27 approvals
  ended, each on record, `data_restored` before them, no client listed, an
  earlier access token refused, the notice on the page until it was
  acknowledged.
- **A backup of the stopped App** restored: the same. The Supervisor leaves
  the App stopped after it; the start is the owner's.
- **An entity created after the backup**, with recorded states before the
  restore: a local client reads only the states after the restore, though
  Core holds the five before. Control: an entity the restored record holds
  is read back further.
- **The way back**, 0.112.3 on its own data, starts.
- **An update in place**, 0.112.3 to 0.113.0 from the store, keeps every
  approval and shows no notice.

2026-12-24, 0.114.1, Core 2026.12.3, a restore of the App together with
Home Assistant's part of the same backup:

- **The restore is settled as one of the App alone**: `data_restored`, no
  client listed, the rule set of the backup.
- **The record of dashboards is the backup's.** The App that the restore
  started stopped while Core restarted, and `tools/measure back -core` started it
  again once Core answered. That start's reading was not one after Core's start (ADR 0048,
  decision 3): the time of the last such reading in the file stayed the
  backup's. An App started that way only adds to the record: a YAML dashboard
  no longer declared stays refused until a reading within ten seconds of a
  refused connection. Not measured: an App that sees Core refuse and
  subscribes in the same run.

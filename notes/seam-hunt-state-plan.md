# Seam hunt, state and restore (F9–F15): plan

Plan for [`seam-hunt-findings.md`](./seam-hunt-findings.md), section *State and restore*. Read at `main` 94d008d, Core
@357c709e39a, Supervisor @4774881. Everything below is **read from the source, nothing measured**; what was not read
is marked *unverified*. Lines are those of 94d008d; `internal/lineage/lineage.go` is being changed in the working tree by the reads slice, so §5 is rebased on it. Decisions are *by default (recommendation)* unless marked otherwise.

## 1. Verdicts

| | Verdict | Read at |
| --- | --- | --- |
| F9 | **confirmed** | `snapshot.Restore` returns the zero value without a manifest (`internal/snapshot/snapshot.go:367-370`) and puts the snapshot's stores back otherwise (`:407-411`); `openAudit` then only records and marks (`cmd/ha-airlock/backup.go:37-54`). Nothing ends a grant, engages the switch or shows a notice |
| F10 | **confirmed, narrower than stated** | only an id the restored record does not hold is affected: `Cut` gives `Known=false`, `Lost` zero (`internal/lineage/lineage.go:173-178`), a local client gets no cut (`internal/gate/gate.go:793-804`). An id the record holds is caught by the next read as after any downtime (`lineage.go:291-296`, ADR 0042) |
| F11 | **confirmed; already a consequence ADR 0048 accepts** | a reading that is not fresh only adds to the file's set (`internal/dashmodes/dashmodes.go:111-123`), and the file is the backup's |
| F12 | **confirmed** | rename at `lineage.go:161`, save at `:166`; a failure between leaves no file, and the next `Open` takes `case err == nil` (`:156-158`): `Lost` zero |
| F13 | **confirmed** | both errors dropped (`internal/oauth/store.go:448-451`); `Open` reads the file only (`:171-199`), never the log |
| F14 | **the interleaving is real, the harm is not F14's** | see §6 |
| F15 | **confirmed, and wider** | the refusal is appended whatever `take` said (`gate.go:302`). A **halted** call returns before `take` (`gate.go:360-369`), so it spends nothing either: the same growth while the switch is engaged |
| hook between marker and removal | **confirmed by reading, not measured** | the Supervisor runs `backup_pre` whenever the container runs (`supervisor/apps/app.py:1787-1795`), `Take` needs only the marker (`snapshot.go:223`), and the start writes the marker (`backup.go:45`) before it removes the snapshot (`:50`). A hook there has its manifest removed by the server (`snapshot.go:295-307`) while the Supervisor archives on: an archive without manifest and without marker, copied under a running server |

Supervisor facts the plan rests on, all @4774881:

- A restore removes `/data` and copies the archive's in (`supervisor/apps/app.py:2048-2055`): nothing of the folder's
  life before the restore survives. What the server learned between the backup and the restore exists nowhere.
- A backup archives Home Assistant first, the Apps after (`supervisor/backups/manager.py:548`, `:557`); a restore puts
  back Home Assistant, then the Apps (`:751`, `:764`).
- The marker exists since 0.112.0 (`CHANGELOG.md:56-77`); 0.111 and older wrote none and were backed up stopped (ADR
  0046), so their archives hold no manifest either.

## 2. One shape

**The audit log holds the fact, every store reconciles to it at `Open`, as `internal/halt` does**
(`internal/halt/halt.go:57-84`). The log is in every archive, has one writer and is verified at start; a store's file
can be lost, a record cannot be lost without the start failing. Three uses:

- a revocation stands by its record (F13);
- a restore is one `data_restored` record; the grants are ended by records, the lineage's floor and the page's notice
  are read from the log at every start (F9, F10);
- nothing is stamped into a store before the marker, so no order of writes has to hold across a kill (F12's class).

No audit field is added. A structured value of an event that is not a tool call goes into `arguments` as typed JSON,
as `registry_acknowledged` already does (`internal/watch/opened.go:142-143`). New events are allowed by ADR 0037.

## 3. F13: a revocation stands by its record

**Fix.** `internal/oauth/store.go`:

- `revokeLocked` (`:435-452`): the record carries `Arguments: {"grant":"<Grant.ID>"}` (a type `revoked` in the
  package). It returns `errors.Join(appendErr, saveErr)`; `Revoke` returns it, so the page says "ended for this run,
  not recorded or not stored"; the refresh path (`:366-369`) logs it through the store's logger. Memory wins in every
  case: the grant is gone at once (comment `:445-446` stays true).
- `Open(path, log)` takes the log as `halt.Log` does (`Append` and a read). After loading the file it reads every
  `grant_revoked` record (`audit.Log.Read` with `Filter.Event`, paged) and drops each stored grant whose id a record
  names; if it dropped one, it saves. A save that fails fails the start (as `halt.go:78-80`).
- `expire` (`:489-500`) keeps dropping its error: an idle grant revived by a lost write is dropped again by the next
  `expire`.

Which side wins on a failed write: **the record**. Record written, file not: the next `Open` drops the grant. Neither
written: the grant is gone for this run and the administrator was told; a kill then revives it. That remainder needs
both the log and the folder to refuse a write; a log that cannot append already refuses every tool call
(`gate.go:302`).

Options: (a) a new audit field `grant`; (b) match by client and sequence; (c) `arguments`. **(c) by default**: no
format change, an existing pattern. (b) ends a sibling grant of the same client id in another profile (ADR 0040) and
needs a clock or a stored sequence. Records written before this change name no grant and match nothing.

**Guards.**

- `TestAGrantRevokedOnRecordIsNotLoadedAgain` (`internal/oauth`): two grants, one revoked, the file put back to its
  bytes before the revocation, `Open`: the revoked one is absent, the file rewritten. Negative control: the other
  grant, with no record, is loaded. Bite: the drop loop in `Open`.
- `TestServedRevocationHoldsThoughTheGrantsFileWasNotWritten` (`cmd/ha-airlock`): through the real server: approve,
  revoke on the page, stop, restore `grants.json`'s earlier bytes, start; the refresh token is refused, the page lists
  no client. Control: the same without the revocation refreshes. Bite: the same loop (wiring: `openState` hands
  `oauth.Open` the log, `serve.go:351`).
- `TestARevocationThatCannotBeStoredSaysSo` (`internal/oauth`): the folder made unwritable; `Revoke` returns an error
  and `Verify` refuses the token. Bite: the returned `saveErr`.

## 4. F9 and the hook: a folder without the marker is restored

### What separates the cases

| Folder at `Open` | Is |
| --- | --- |
| marker | opened before: nothing |
| no marker, manifest | restored from a backup of the running App (ADR 0047) |
| no marker, no manifest, no audit record, no store | first start |
| no marker, no manifest, a record or a store | restored from a backup of the stopped App **or** last opened by 0.111 or older |

The last row cannot be split by anything in the folder: both are a complete folder at rest without marker and
manifest, and the log names no version. A record written from now on ("this folder was marked") would split it only
for archives made after this change and would read every older archive, all of them made stopped, as an update.
Options: (a) treat the row as restored; (b) add that record and treat a folder without it as an update. **(a) by
default**: the wrong fire is one re-approval, once, for a folder that goes from ≤ 0.111 straight to this version; (b)
lets a revoked client back in from exactly the archives the owner holds today. The record says both possibilities in
words.

### What a restore does

Options weighed: (a) end every grant; (b) engage the kill switch until an administrator has looked; (c) a notice only.

- (c) alone leaves a revoked client working: refused.
- (b) alone ends at one click and the revived grant works after it; the switch would also be engaged by nobody, while
  `Set` requires the user (`halt.go:102-104`): a second meaning on one flag.
- (a) costs little that is not already lost: a refresh token is replaced at every use (`store.go:376-389`), so a
  client active after the backup holds a token the restored file does not know, and is refused or ends its grant
  itself (`:366-369`). Only idle clients keep working, and so does a revoked one that did not refresh between backup
  and revocation, or a copied token.

**By default: (a) + (c).** Every grant is ended, on record; the page carries a notice until an administrator
acknowledges it. The switch is left as restored: with no grant no call arrives, and the first thing that can make one
arrive is an approval on the page that shows the notice. Recovery is one approval per client, the path the owner
knows. Older rules stay in force as restored (file and log agree, so `rulestore` accepts them); the notice names the
set's hash and says the rules are the backup's.

### Changes

`internal/snapshot/snapshot.go`

- `Restored` gets `Origin` (`Opened`, `First`, `Snapshot`, `AtRest`); `Adopted` goes. `Restore` (`:353-413`): after
  the manifest is found absent (`:367-370`) it returns `First` when the log read is empty and `stores(dataDir)` is
  empty, else `AtRest`.
- `Result()` (`:535-555`) gets the at-rest sentence: "the data directory holds no marker: it came from a backup of the
  stopped App, or was last opened by a version before 0.112.0; nothing is put back".

`cmd/ha-airlock/backup.go`, `openAudit` (`:26-56`), the one opener for `serve` (`serve.go:473`) and `provision`
(`main.go:306`):

1. `audit.Open` with the restore, as now.
2. `Snapshot` or `AtRest`: append `data_restored`.
3. `oauth.EndAll(ctx, grantsPath, log, reason)`: new, in `internal/oauth/store.go`: opens the file, appends one
   `grant_revoked` per grant with its id (§3) and the reason "ended: the data directory was restored", writes the
   empty set. Idempotent; a kill after a record and before the file is made good by §3's reconciliation, a kill before
   a record by the next start, which is still unmarked.
4. `snapshot.Remove`, **then** `snapshot.Mark`. This order closes the hook window: until the marker, `Take` refuses
   (`ErrNotOpened`, `backup.go:73-76`, the backup of the App fails loudly); after it, no server step touches the
   snapshot folder. It supersedes the order of ADR 0047 decision 5, whose reason (a kill must not lose the record) now
   holds without it: a kill between removal and marker leaves an unmarked folder that is not empty, which is `AtRest`
   and recorded again.
5. `First` and `Opened`: `Mark` only.

`cmd/ha-airlock/serve.go`

- `openLineage` (`:399-414`) reads `auditLog.Last(ctx, snapshot.Event)` and hands its time to `lineage.Open` (§5).
- A notice `panel.KeyNoticeRestored` (time of the record, the rule set's hash) while the last `data_restored` is newer
  than the last `restore_acknowledged`. It is read from the log per status request or held by a small type beside
  `halt` in the panel's config, not in the static `notices` (`serve.go:510-515`), since it must go at the
  acknowledgement without a restart.

`internal/panel`, `web/`: `POST` acknowledge (administrator, as the kill switch's route): appends
`restore_acknowledged` with `Arguments: {"record": <seq>}` and `Approver`. The notice text, English and the page's
languages in `messages.go`; bundle by `make web`.

`tools/measure`, `notes/measuring-unreleased.md`: `put` and `back` are restores, so every grant on the test instance
ends with each. The tool does **not** work around it: `internal/measure` never writes the marker into an archive.
`put` and `back` read back, beside the versions, the `data_restored` record and the number of grants (zero); the
runbook says a client is approved again after each (headless, with the admin token, as the measurements already do).

A `data_restored` record written by 0.112.x shows the notice once after the update, and sets §5's floor: both true of
that folder.

### Guards (`cmd/ha-airlock` unless named)

- `TestServedRestoreEndsEveryGrant`: table over `Snapshot` (marker removed, a snapshot taken by `runBackup`) and
  `AtRest` (marker removed): a client approved and working before; after the start its access and refresh tokens are
  refused, the page lists no client, the log holds `data_restored` and one `grant_revoked` naming the grant. Negative
  control, same table: the marker left in place, the refresh works and no record is added. Bite: the `oauth.EndAll`
  line in `openAudit`.
- `TestAFirstStartIsNotARestore`: an empty folder (and one holding only `options.json`): no `data_restored`, marker
  written. Control: one store added makes it `AtRest`. Bite: the emptiness test in `Restore`.
- `TestProvisionOnARestoredFolderEndsEveryGrant`: `runProvision` on an unmarked folder with a grant. Bite:
  `main.go:306` calling a variant that skips step 3.
- `TestAHookDuringTheStartAfterARestoreIsRefusedOrKept`: `openAudit` with a test seam run before each of steps 3–5 (as
  `snapshot.take`'s `between`, `snapshot.go:222`): `Take` there returns `ErrNotOpened`; `Take` after `openAudit`
  returned leaves a manifest that is still there. Bite: `Remove` moved back behind `Mark`: the seam before the removal
  takes a snapshot the server then deletes.
- `TestServedRestoreIsShownUntilAnAdministratorAcknowledgesIt`: status carries the notice, also after a second start;
  after the acknowledge it does not, and the log holds `restore_acknowledged` with the user. Control: a start with the
  marker shows none. Bite: the comparison of the two records.
- `TestARewrittenBackupHoldsNoMarker` (`internal/measure`): bite: a line adding `snapshot.Marker` to the archive.

## 5. F10, F11, F12: what the records take from a restore

**F10. Fix: a floor for the ids the restored record does not hold.** `lineage.Open(path, now, forgotten time.Time)`
keeps `forgotten` in memory (not in the file: it is read from the log at every start, so no file version changes and
an older binary loses nothing it had). `Cut` gets `Forgotten`: set when the id is unknown or its `FirstObserved` is
not before `forgotten`. `gate.cutsOf` (`gate.go:793`) takes it into `at` for every profile.

Why this is enough: an id the record holds is compared by the first read after the restore exactly as after a stop:
gone, under another entry, or under the same entry with another `modified_at` and no event heard
(`lineage.go:291-296`; Core gives a deleted entry back with a new `modified_at`,
`helpers/entity_registry.py:290,1778-1810` @357c709e39a, cited there). Only an id the record never held has nothing to
compare.

Options: (a) `Lost` = the restore's time: cuts every id; (b) the floor above; (c) merge the set-aside live file. **(b)
by default.** (a) withholds all history before the restore from a local client, for every entity, for good. (c) adds
nothing: the set-aside file comes from the same archive and covers the seconds of the copy, which the floor covers
too, and a backup of the stopped App has none; the set-aside folder stays what it is, evidence for a reader. **Cost of
(b) for a local client:** an entity first seen after the restore, which includes every entity created between the
backup and the restore, is read from the restore on; its own rows from before are withheld for good. Other profiles
are unchanged (they already read from `FirstObserved`).

Guard: `TestServedIdTheRestoredRecordDoesNotHoldIsReadFromTheRestore`: a restored folder whose record lacks an id that
has rows before the start; a local client's `history_read` returns none of them, the audit record counts the cut.
Negative control: an id the record holds reads its rows from before. Bite: `Forgotten` in `cutsOf`. Through the real
start: the time comes from the `data_restored` record `openAudit` wrote.

**F11. No code: a limit, stated.** ADR 0048's consequence "what Core's list says before a learned reading is taken on
trust" already covers a YAML dashboard declared at a Core start the record did not see; a restored record is that
case, and still knows more than the empty record an unreadable file begins (`dashmodes.go:90-98`). Refusing until a
fresh reading (alternative) would close every dashboard tool after a restore of the App alone until Core restarts, and
would be stricter than the first start: one rule for all three or none; reopening ADR 0048 for a low is not
proportionate. Merging the set-aside record: refused as for F10. ADR 0050 names the limit; the notice does not.
*Unverified:* whether a full restore, where Core is put back before the Apps (`backups/manager.py:751`, `:764`), gives
the App a refused connection and so a fresh reading.

**F12. Fix: the set-aside file is evidence.** In `lineage.Open`'s missing-file case (`lineage.go:156-158`): if
`path+".unreadable"` exists, the new record's `Lost` is now and the reason says so. A hard link (no moment without a
record) is not available: the profile grants `/data/** rwk`, no `l` (`addon/apparmor.txt:49`). Writing the successor
first cannot help either: its place is taken until the rename. `dashmodes.Open` (`dashmodes.go:90-98`) gets the same
reason text only; its empty record is already the fail-closed one.

Guard: `TestALineageSetAsideWithoutASuccessorIsBegunAsLost` (`internal/lineage`): only the `.unreadable` file present:
`Cut` of any id has `Lost`. Control: neither file: `Lost` zero. Bite: the existence check. Wiring is `openLineage`'s
existing `entity_lineage` record (`serve.go:409`), asserted once in `cmd/ha-airlock` with the reason.

## 6. F14: recorded as a limit

The interleaving exists: `announce` appends the intent (`gate.go:1592`), `journal.Record` follows (`:1596`); `Take`'s
two reads of the stores can both precede the journal's rename while its boundary holds the intent. After a restore the
start closes the intent as `outcome_unknown` (`serve.go:432-441`) and no journal entry exists.

But the harm named, "the change stands without an undo", is not this window's:

- In a **full** backup Home Assistant is archived before the App (`backups/manager.py:548`, `:557`), so the change is
  not in the restored configuration; the open intent closed as unknown is the truth.
- In a restore of the **App alone**, every change made since the backup stands in Home Assistant without a journal
  entry. That is what restoring a journal to an earlier instant means; F14 adds one change to it, and marks that one
  in the log, which the others are not.

Options: (a) `Take` refuses an instant with an open intent (`audit.Summary.Open`, `internal/audit/audit.go:211-213`):
a slow write then delays or fails the backup, for no case the list above leaves; (b) journal before intent: against
ADR 0012 and a third journal write per change; (c) a limit. **(c) by default.** ADR 0050 states the general
consequence: after a restore of the App alone the journal ends at the backup; later changes are in Home Assistant and
in no undo.

## 7. F15: a client that calls on is ended

Options:

- (a) coalesce refusals into one record with a count: changes the invariant "audit for every call, refusals included"
  (`CLAUDE.md`, `gate.go:286-289`) and wants a count in the released format. Both are hard to reverse. **Not
  recommended.**
- (b) refuse at the transport before the gate: a refused tool call with no record; the same change, hidden.
- (c) correct the comment and record the limit: leaves an approved client, or a stolen token, able to fill the host's
  disk, which fails every append and with it every call.
- (d) **by default:** the refusals have an allowance of their own, the profile's calls per minute again. A client that
  spends it is ended: one `grant_revoked` ("ended: it kept calling after its allowance was spent") for every grant of
  the client id, through §3. Its token is then refused by the transport, as a stranger's. Format and invariant
  unchanged; the comment at `gate.go:364-365` becomes true: at most twice the limit per minute per approval. A client
  that backs off after a refusal never comes near it. The server already ends a grant by itself (`store.go:366-369`,
  `:489-494`).

Changes: `gate.go`: `take` moves above the `halted` check (`:360-369`), so a halted call spends allowance; `bucket`
gets the second count; `gate.Config.End func(ctx, client, reason) error`, attached in `serve.go` to
`oauth.Store.RevokeClient` (new). Without `End` the gate refuses every call, as it does without rules (`noRules`,
`gate.go:240-243`). The default changes behaviour for a runaway assistant: named in the slice's status.

Also here, no decision: `snapshot.boundary` (`snapshot.go:198`) and `Restore` (`:375`) read the log by stream
(`audit.Verify` over an `io.LimitReader` to the last newline; only the tail past the boundary in memory). The log
still has no rotation: open, not this slice.

Guards (`cmd/ha-airlock`): `TestServedClientThatCallsOnAfterItsAllowanceIsEnded`: the client's records stop at
allowance + refusals + one `grant_revoked`; the next request is refused by the transport and adds no record. Control:
a client that stops at its first refusal keeps its grant and calls again after the refill. Bite: the `End` call.
`TestServedHaltedCallsSpendTheAllowance`: bite: `take` back below `halted`. `TestAGateWithoutAnEndRefusesEveryCall`
(`internal/gate`). How the existing tests reach the limit in `cmd/ha-airlock` was not read: the implementer follows
the test that asserts `rate_limited`.

## 8. Documents

- **ADR 0050, "A folder without the marker was restored: its grants end, and a revocation stands by its record"**:
  decisions of §3–§6; the three questions section; *amends* 0047 (decision 5's order; "a folder without marker and
  manifest is nothing"), 0036 (the floor), 0048 (the limit named), 0043 (a measurement ends the grants). Index line in
  `docs/adr/README.md`; no landed ADR is edited.
- **ADR 0051** (number to be confirmed free; 0049 is the reads plan's): "A client that calls on after its allowance is
  ended", §7.
- `CLAUDE.md`: the invariant line on audit names `TestServedRevocation…` and `TestServedRestoreEndsEveryGrant`;
  `addon/DOCS.md` and `docs/`: restoring a backup means approving the clients again.
- `CHANGELOG.md`, `[Unreleased]`:
  - Fixed: "A revoked client stays revoked when the grants file could not be written: the start reads the revocations
    from the audit log."
  - Changed: "After a restore of the App's data every client must be approved again, and the page says that rules and
    kill switch are the backup's until an administrator acknowledges it. The same happens once on an update from 0.111
    or older."
  - Fixed: "A backup started while the App starts after a restore fails instead of archiving a folder without its
    snapshot."
  - Fixed: "History of an entity id first seen after a restore is read from the restore on" and the lineage's lost
    record.
  - Changed: "A client that keeps calling after its rate limit is ended; calls refused while the kill switch is
    engaged count against the limit."

## 9. Measured on the test instance (after the code; `m*_` and demo objects only)

1. Hot: approve a client, partial backup of the App, revoke the client, restore. Reads back: refresh refused, no
   client listed, `data_restored` and `grant_revoked`, the notice, gone after the acknowledge. **Negative control:** a
   restart of the App without a restore: the client works, no notice.
2. At rest: the same with the App stopped for the backup.
3. F10: an `input_boolean.m_…` created after the backup with rows before the restore: a local `history_read` starts at
   the restore; one that existed at the backup reads back further.
4. `tools/measure put` and `back`: zero grants and the record read back.
5. `back -core`: whether the `dashboard_modes` record after a full restore says "after Core's start" (§5, unverified
   point).
6. F15: a script calling on past the limit: the count of records, the grant ended.

Not performable: the update from 0.111 as an update (the store offers releases only; step 2 is its equivalent in the
folder, not in the Supervisor's path), and the hook window by timing (guarded by the seam test only).

## 10. Pull requests, in order

1. `fix/revocation-by-record`: §3, F12, the stream read. Security path (auth): the coordinating session, Fable reads
   before merge.
2. `feature/restored-folder`: ADR 0050, §4 (origin, `EndAll`, the order, the two records), §5's floor, the measure
   tool and runbook.
3. `feature/restored-notice`: the notice, the acknowledgement, `web/`. May ride in 2 if the diff allows.
4. `fix/rate-limit-ends-client`: ADR 0051, §7.
5. `docs(adr)`: §9 measured, into ADR 0050 and 0051.

## 11. Lines for `notes/decisions.md`

| Date | Slice | Decision | How | Where |
| --- | --- | --- | --- | --- |
| 2026-12-23 | seam hunt, state | F13: a revocation stands by its audit record, the grant id in `arguments`; no audit field added | by default (recommendation) | this plan §3 |
| 2026-12-23 | seam hunt, state | F9: an unmarked folder that is not empty is restored; an update from ≤ 0.111 is taken for one | by default (recommendation) | §4 |
| 2026-12-23 | seam hunt, state | F9: a restore ends every grant and shows a notice until acknowledged; the kill switch is not engaged | by default (recommendation) | §4 |
| 2026-12-23 | seam hunt, state | The snapshot is removed before the marker is written (amends ADR 0047 decision 5) | by default (recommendation) | §4 |
| 2026-12-23 | seam hunt, state | `tools/measure` never carries the marker; a measurement ends the grants | by default (recommendation) | §4 |
| 2026-12-23 | seam hunt, state | F10: a floor at the restore for ids the record does not hold, read from the log, not `Lost`, no merge of set-aside files | by default (recommendation) | §5 |
| 2026-12-23 | seam hunt, state | F11: a limit under ADR 0048's consequence, no code | by default (recommendation) | §5 |
| 2026-12-23 | seam hunt, state | F12: a set-aside lineage without a successor is begun as lost | by default (recommendation) | §5 |
| 2026-12-23 | seam hunt, state | F14: a limit; `Take` does not wait for open intents | by default (recommendation) | §6 |
| 2026-12-23 | seam hunt, state | F15: refusals get their own allowance, a client past it is ended; halted calls spend allowance; no coalesced record | by default (recommendation) | §7 |

## 12. For the owner

**None under the hard limits.** The audit format does not grow by a field, the invariant "audit for every call" is
kept as written, the Never list and CGo are untouched, and every measurement is on the test instance. Two defaults
change what the owner sees and belong in the slice's status: every client is approved again after a restore (and once
after an update from ≤ 0.111), and a client that keeps calling past its limit is ended. If the owner prefers F15's
option (a), that one is a wizard step: it changes the invariant and the released format.
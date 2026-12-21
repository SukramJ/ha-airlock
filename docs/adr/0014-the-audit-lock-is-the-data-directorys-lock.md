# ADR 0014 — The audit log's lock is the data directory's lock; every store is written durably

Status: accepted, 2026-12-06; amended by ADR 0015 and ADR 0047 (the
backup hook writes below the data directory without the lock, in its own
folder `backup-snapshot/` only). Amends ADR 0013: its open point on the
other stores in the data directory is answered here, and the lock it
introduced is declared the lock of the whole directory. The owner
decided the four points on 2026-12-05, all as recommended, and the form
of this ADR, the in-flight wait and the version on the build plan the
same day (`notes/data-dir-lock-plan.md`, sections 5 and 7). The stores
were read by Fable at `368795b`; line numbers in the context below are
of that commit, as the plan records them (section 1). No Home Assistant
fact is used.

## Context

ADR 0013 made one process the writer of the audit log and left open
what a second process would do to the other files of the data directory
(`docs/adr/0013-one-process-appends-to-an-audit-log.md`, *Unverified*).
The read (`notes/data-dir-lock-plan.md`, section 1) found:

- **No command reaches a store without the audit lock.** `serve` opens
  the audit log before it provisions and before it opens the grants,
  the kill switch, the journal, the rules, the preferences and the
  registry baseline; `provision` opens it before it touches the
  credential; `audit verify` opens no store and `probe` no data
  directory. That was a property of the order in the composition root,
  held by no test.
- **The stores' writes were not durable as a whole.** The grants, the
  journal, the rules, the preferences, the baseline and the credential
  wrote a temp file, synced it and renamed it, but no store synced the
  directory after the rename. The kill switch's flag was written without
  a temp file and without a sync, and `halt.Open` read only that flag,
  not the audit log, which is synced. A flag lost to a power loss would
  let the server come back released, against the package's promise that
  a server stopped in an emergency does not come back open; so would a
  flag deleted by hand.
- **Temp files a killed write left were never removed.** The
  credential's temp file holds the refresh token.
- **A failing listener did not end the server.** Its error did not
  cancel the serve context, so the wait for the watcher and the sweeper
  blocked, the lock held, until a signal.
- **A request could outlive the shutdown.** After the shutdown's 10
  seconds the lock was released, and a handler still running could then
  write the grants, the preferences or the journal.

A second lock on the data directory would add nothing against a second
ha-airlock process, since the audit lock already comes first in every
command that opens a store (section 3).

## Decision

1. **The audit log's lock is the data directory's lock (D1).** No second
   lock is taken. Nothing in the data directory is opened, written or
   swept above `audit.Open`: in `serve` (the comment on `newApp`,
   `cmd/ha-airlock/serve.go`) and in `provision` (the comment on
   `runProvision`, `cmd/ha-airlock/main.go`). A second process on the
   same directory stops at `audit.Open` and touches nothing. This is an
   order, not a type; guard G1 pins it.

2. **One atomic write for every store, the kill switch included (D2).**
   A new leaf package, `internal/datafile`, standard library only:
   `Write` creates a temp file from the store's pattern in the target's
   directory, makes it `0600`, writes, syncs, closes, renames it onto the
   target and then syncs the directory; on an error before the rename the
   target is unchanged and the temp file removed. `Remove` removes a file,
   an absent one included, and syncs the directory. Every store writes
   through it, each with its own error wording; the kill switch's flag is
   written with `Write` and released with `Remove`.

   **`halt.Open` also reads the audit log.** The switch is engaged when
   its flag file exists or when the last `kill_switch` record of the
   audit log says `engaged`. A record that says engaged with the flag
   absent writes the flag again; if that write fails, `Open` fails and
   the server does not start. A flag beside a last record that says
   `released` stays engaged. An error reading the log fails `Open`.
   Engaged therefore needs only one of the two; a release needs both,
   its record and the flag gone. Neither a lost flag nor a record that
   could not be written releases the switch.

3. **Each store removes its own leftovers at Open (D3).** `datafile.Sweep`
   removes the names in the store's directory that are its pattern's
   prefix followed by decimal digits only, the suffix `os.CreateTemp`
   appends; any other name, such as a backup the owner named, is kept. A
   failed sweep fails the Open. The patterns:

   | Store | Pattern | Swept in |
   |---|---|---|
   | grants | `.grants-*` | `oauth.Open` |
   | journal of changes | `.changes-*` | `changes.Open` |
   | rule set | `.rules-*` | `rulestore.Open` |
   | preferences | `.preferences-*` | `prefs.Open` |
   | registry baseline | `.registry-baseline-*` | `watch.Open` |
   | own credential | `.credential-*` | `provision.Ensure` |
   | kill switch | `.halted-*` | `halt.Open` |

   The sweep is safe only under the lock: run by a second process, it
   would remove the first one's temp file between its creation and its
   rename. Point 1 is what makes it run there.

4. **A stop releases the lock only after the last handler (D4).** A
   listener's error ends the server: it cancels the serve context, so
   the watcher and the sweeper end, and the error is logged and
   returned. On every stop the servers are first shut down gracefully
   for one grace (4 seconds: both graces fit into the 10 seconds the
   Supervisor gives an App without a `timeout` of its own before it kills
   it, supervisor@0097bc7 `supervisor/apps/validate.py:558`,
   `supervisor/docker/interface.py:573-574`). If requests still run after it, every
   connection is closed, the requests' context is cancelled, and the
   server waits one more grace for the handlers so cut; every handler is
   counted, and one that reaches its handler after the stop began is
   answered 503 and not run. A handler that outlives the second grace is
   logged. The serve function returns, and its caller releases the lock,
   only after that. An MCP tool call is such a handler when it ignores
   its context: the SDK runs it on a context detached from its request,
   which neither the closed connection nor the cancelled request context
   ends. The caller closes the audit log before the process exits, so
   it can append nothing; a Home Assistant write it announced stays open
   and is closed as unknown at the next start (ADR 0012).

## Guards

Each red first where the plan says so, with its bite line
(`notes/data-dir-lock-plan.md`, section 6.2).

- **G1** `TestNothingInTheDataDirectoryIsTouchedWithoutTheAuditLock`
  (`cmd/ha-airlock`): a data directory with one leftover per pattern
  and the audit log held by the test; `serve` and `provision` exit 1 and
  the directory's listing and the log's bytes are unchanged. Control:
  the holder closed, a launch removes the leftovers and writes the rule
  set and the credential. Bite: a store opened above `audit.Open`.
- **G2** `TestTheKillSwitchStaysEngagedWhenItsFlagIsLost`
  (`cmd/ha-airlock`): engaged, stopped, the flag removed, started again —
  the switch is engaged, a tool call is refused and the flag is back.
  Control: a release before the stop starts released. Bite: the record
  branch in `halt.Open`. In `internal/halt` its twin
  `TestTheSwitchStaysEngagedWhenItsFlagIsLost`, beside
  `TestAFlagOutweighsARecordedRelease` (a flag present, the last record
  `released`: engaged).
- **G3** `TestAStoreWriteIsSyncedAndLeavesNoTempFile`
  (`internal/datafile`): content and mode `0600`, no temp file left, the
  old content intact when the rename fails. Bite: the rename. The
  directory sync after the rename is held by its own tests in the same
  package, through an unexported seam.
- **G4** `TestALeftoverTempFileIsRemovedAtOpen`, one in each store
  package (`oauth`, `changes`, `rulestore`, `prefs`, `watch`,
  `provision`, `halt`). Bite: that store's `Sweep`.
- **G5** `TestAListenerThatFailsEndsTheServer` (`cmd/ha-airlock`): a
  listener whose `Accept` fails ends the server, and the audit log can
  be opened afterwards. Control: without the failure it serves. Bite:
  the cancellation of the serve context.
- **G6** `TestARequestThatOutlivesTheShutdownIsCutBeforeTheServerReturns`
  (`cmd/ha-airlock`): a request still reading its body when the stop's
  grace ends has its connection closed before the server returns.
  Control: an idle connection is closed by the graceful shutdown on
  either version. Bite: the closing of the servers.
- **G7** `TestAToolCallThatOutlivesTheCutIsLogged` (`cmd/ha-airlock`): a
  tool handler that ignores its context outlives the cut; the server
  waits the second grace, logs it and returns. Control: the same call
  let go before the stop logs nothing. Bite: the wait and its log line.

## Consequences

- The kill switch behaves differently at start: deleting its flag file
  (`/data/halted` in the App) by hand no longer releases it while the
  audit log records it engaged. It is released on the sidebar page.
- A store whose leftovers cannot be removed, and a kill switch whose
  flag the log says is missing and that cannot be written again, stop
  the start.
- Every store write costs a directory sync more; the kill switch's
  start costs a second walk of the audit log.
- A stop can take up to two graces when a request does not end.
- An MCP tool call that ignores its context outlives both graces; it is
  logged, and it ends at the latest with the tool timeout. Ending it at
  the hard cut is a follow-up decided by the owner on 2026-12-06: a
  server-wide stop context merged into every tool call's context.
  Built by ADR 0015, which reverses this consequence for every call
  that honours its context.
- Accepted, each needing two faults or an unusual name: an engage whose
  record failed, followed by the loss of its flag, starts released (the
  record that would keep it engaged does not exist); `Sweep` also removes
  a file of the owner's named with the store's prefix and digits only,
  such as `.rules-20261205`, because that is the suffix `os.CreateTemp`
  appends.
- No new dependency.

## Better than others, better than before, the right cut

**Better than the comparison targets.** ha-mcp was not read for this
ADR; how it writes its own files is unverified. ADR 0013 found no audit
log there to lock, so no shared lock exists to compare with.

**Better than before.** Before, the order that kept a second process
out of the stores was unguarded, the kill switch could come back
released after a lost flag, temp files with a refresh token stayed on
disk, a failed listener hung the App with the lock held, and the lock
could be released under a running handler. After, the order is guarded,
the kill switch fails closed on either source, every store write goes
through one path that syncs the file and its directory, each store
cleans its own leftovers under the lock, and the lock is released only
when no handler runs.

**The right cut.** The lock stays where ADR 0013 put it, in the one
constructor of the audit log, and is not doubled by a lock file the
composition root would have to remember: a restore that replaced
`audit.jsonl` would likely replace a lock file beside it too (inferred,
`notes/data-dir-lock-plan.md`, section 3). The write is one leaf
package that knows nothing of the stores; each store keeps its format,
its pattern and its error wording, and sweeps only its own pattern. The
kill switch reads the audit log the way `rulestore.Open` already does,
through `Log.Last`, which takes no lock (ADR 0013, point 4). The
shutdown is in the composition root, which owns the listeners and the
lock.

**Is it the best architecture?** Yes for the stated threats — a second
ha-airlock process, a write cut by a kill, a lost flag, and a stop with
work still running: no second mechanism, no dependency, and every rule
fails closed. A lock file in `cmd/ha-airlock` (option D1 b) was weighed
and not taken: it would only help against a log replaced under a running
server, and there only if the lock file survived the replacement.

## Unverified

- That a write survives a power loss. It rests on fsync(2) and on the
  filesystem under the App's `/data`, neither measured; the guards prove
  the order of the calls and the recovery of the kill switch, not
  durability.
- The filesystem under `/data` on the test instance and on the owner's
  instance.
- Read in Go 1.27.4's `net/http/server.go`, no longer unverified:
  `Server.Close` waits only for its listeners, not for handlers
  (:3226-3245); an `Accept` error that is not temporary makes `Serve`
  return at once (:3578-3596); a `Shutdown` that returns nil leaves no
  handler running, because a connection turns idle only after its
  handler (:2161, :2176) and `Shutdown` waits for `Serve` to end (:3288).
- The cost of the second walk of a large audit log at the kill switch's
  start: not measured.
- A crash between the two writes of the registry baseline leaves no
  baseline, and the next start takes the present as the baseline; no
  decision covers it, and it gains only the directory sync.
- ~~Whether the Supervisor restores `/data` under a running App.~~ It
  does not: it stops the App first (ADR 0046).

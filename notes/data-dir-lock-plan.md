# The other stores in the data directory — read and decision brief

Working document. Answers ADR 0013's open point "the other stores in the
data directory … not read" and puts the decisions for the next slice.
"R" = read at `368795b` (Fable, 2026-12-05; spot-checked by the
coordinator: `halt.go:33-80`, `serve.go:191-213`, `:290-300`, `:335-340`,
`:440-490`). "I" = inferred, not read. Nothing here was run.

## 1. Fact note

**Startup order (R).** `serve`: Core's address (network only,
`serve.go:294`) → `audit.Open` `:298` → `CloseLeftOpen` `:310` →
`provision.Ensure` `:314` → `openState` (grants, kill switch, journal,
rules, preferences; `:244-256`) `:337` → notice to Home Assistant `:346`
→ `watch.Open` `:355` → `options.json` read `:376` → listen `:442`.
`provision`: `audit.Open` `main.go:229` before `Ensure` `:241`.
`audit verify` opens the log read-only (`audit.go:385-392`) and no store;
`probe` touches no data directory (`main.go:149-166`). The only non-test
file writes in `cmd/` and `internal/` are the store writes below and
`audit.go:254`.

**So: no ha-airlock command reaches a store without holding the audit
lock (R).** That is a property of the order in the composition root, not
guarded by a test.

| Store | Loaded | Written | Two processes would… |
|---|---|---|---|
| grants | once, `oauth/store.go:168-190` | whole map, temp+fsync+rename `:493-527`; also on expiry from `Verify` `:389,488` | resurrect a grant revoked in the other (`:415-422`, `Verify` reads memory `:386-399`) |
| journal | once, `changes/changes.go:197-211` | whole list `:423-451` | drop the other's recorded change: undo lost |
| rules | once, `rulestore.go:169-211`; decisions from memory `:213-221` | audit, then file `:377-388` | decide on a stale set until restart; then hash ≠ record → fails closed `:195-197` |
| kill switch | `os.Stat` once, `halt.go:33-44`; `Engaged` from memory | `os.WriteFile`, no temp, no fsync `:68`; `os.Remove` `:77` | engaging in A does not halt B; a release in B removes A's flag |
| preferences | once, `prefs.go:85-112` | whole map `:123-178` | lose a language choice |
| registry baseline | at Open, `watch.go:203` | whole file `watch.go:479,515`, `opened.go:156` | flag twice or re-flag (I) |
| own credential | `provision.go:110-120` | only when absent, temp+fsync+rename `:401-430` | nothing while the file exists |
| approvals | memory only (`approval.go:164`, no `os.` in the package) | — | nothing |

No store fsyncs the directory after the rename (only the six `tmp.Sync`
and `audit.go:354`).

## 2. What is left, ranked

1. **The lock is not real or held on another inode**: `audit.jsonl`
   replaced by a restore under a running server; NFS/SMB. Then the table
   applies. Limiter (R): a second `serve` fails at Listen (`serve.go:442`)
   before the watcher starts; until then it has appended via
   `CloseLeftOpen`, may have written the preset rules and sent a notice.
   Whether the Supervisor restores `/data` under a running App: not read.
2. **Power loss, one process (I, not measured):** the kill-switch flag is
   never synced (`halt.go:68`) and `halt.Open` does not consult the audit
   log (which is synced) → the server can come back **released**, against
   the package's promise (`halt.go:4-6`). A rename that is not durable:
   a revoked grant returns; the rule file lags its record (fails closed);
   a journal entry is lost (`changes.go:212-214`).
3. **Shutdown window (I for net/http):** `Shutdown` has 10 s
   (`serve.go:483-488`); a handler outliving it can still write grants,
   preferences or the journal after `app.close()` released the lock.
4. **Temp files left by a kill** between `CreateTemp` and `Rename` are
   never removed (no Glob/ReadDir in non-test code). `.credential-*`
   holds the refresh token (`provision.go:402-426`).
5. `watch.go:513` then `:515`: a crash between leaves no baseline; the
   next start takes the present as baseline (`watch.go:210-211`).
6. **Aside, a defect (R):** a listener error (`serve.go:481`) does not
   cancel `ctx`; `wg.Wait` `:488` blocks on the watcher and the sweeper,
   lock held, until a signal. The App hangs instead of exiting.

## 3. Assessment

A separate lock on the data directory adds nothing against a second
ha-airlock process: the audit lock already comes first in every command
that opens a store. It would help only in path 1, and there only if the
lock file itself survives the restore — a restore that replaces
`audit.jsonl` likely replaces a lock file beside it too (I). The real
gaps are durability (2, 5), hygiene (4), the order being unguarded, and
two shutdown defects (3, 6).

## 4. Decisions (owner's wizard)

- **D1 Scope.** (a, recommended) No second lock: the audit lock is
  declared the data directory's lock (ADR 0013 amended), and a wiring
  guard pins that no store opens before it. (b) An additional lock file
  in `cmd/ha-airlock`. (c) Close the candidate with the note only.
- **D2 Durability.** (a, recommended) One atomic-write helper (temp,
  fsync file, rename, fsync directory) used by every store, the kill
  switch included; `halt.Open` also reads the last `kill_switch` record
  and stays engaged if it says engaged (fails closed). (b) The helper
  only. (c) Nothing now.
- **D3 Temp files.** (a, recommended) Each store's Open removes its own
  leftover temp files. (b) Leave them.
- **D4 Shutdown.** (a, recommended) In this slice, test-first: a listener
  error cancels the serve context; after the shutdown timeout the
  servers are closed hard before the lock is released. (b) As a separate
  fix PR. (c) Not now.

After the decisions: Fable writes the build plan (guards, bite lines),
Opus builds, Fable reads the diff.

## 5. Owner's decisions (2026-12-05, wizard)

D1 (a): the audit lock is the data directory's lock; ADR 0013 amended; a
wiring guard pins that no store opens before it. D2 (a): one atomic-write
helper with directory fsync for every store, the kill switch included;
`halt.Open` stays engaged when the last `kill_switch` record says
engaged. D3 (a): each store's Open removes its own leftover temp files.
D4 (a): in this slice, test-first: a listener error cancels the serve
context; after the shutdown timeout the servers are closed hard before
the lock is released.

## 6. Build plan

Written by Fable at `92f2d37` (`cmd/`, `internal/` unchanged from
`368795b`); spot-checked by the coordinator: `docs/adr/README.md:3-5`,
`audit.go:840-848`, `rulestore.go:169-173`. "R" = read, "I" = inferred.
Nothing was run. No Home Assistant fact is used. Two points went back to
the owner (§7): the ADR's form, and the in-flight wait of D4.

### 6.1 The change

**D1. No second lock.** No production change beyond a comment on `newApp`
(`serve.go:290`) and on `runProvision` (`main.go:229`): nothing in the
data directory is opened above `audit.Open`. Pinned by G1.

**D2. New leaf package `internal/datafile`** (standard library only):

```go
// Write replaces path with data: temp file from pattern in path's
// directory, chmod 0600, write, fsync, close, rename, fsync the directory.
func Write(path, pattern string, data []byte) error
// Remove removes path (absent is no error) and fsyncs the directory.
func Remove(path string) error
// Sweep removes what a killed Write left: names in path's directory
// that are pattern's prefix followed by decimal digits only.
func Sweep(path, pattern string) error
```

- Import guards (R): `repoguard/rulestore_import_test.go:24-31` restricts
  only importers of `rulestore` and `panel`; `watch_import_test.go:21`
  only importers of `watch`. A leaf touches neither, no cycle.
- The digits rule matches `os.CreateTemp`'s suffix (`os/tempfile.go:22-24`,
  R): `.rules-backup` is never swept.
- Call sites, each keeping its own error prefix: `oauth/store.go:503-525`,
  `changes/changes.go:428-450`, `rulestore/rulestore.go:461-483`,
  `prefs/prefs.go:155-177`, `watch/store.go:154-176`,
  `provision/provision.go:406-428`; `halt.go:68` → `datafile.Write(s.path,
  ".halted-*", …)`, `:77` → `datafile.Remove`.
- `CLAUDE.md` repository tree gains the package.

**`halt.Open` reads the last record** with `(*audit.Log).Last(ctx, event)`
(`audit.go:844`, R), as `rulestore.Open` does (`rulestore.go:171`, R).
`Last` opens read-only without a lock (ADR 0013 point 4) and verifies the
chain (`:871-877`).

- Signature: `Open(ctx, path string, log Log) (*Switch, error)`, `Log` =
  `Appender` + `Last`.
- Engaged = flag file exists **or** last `kill_switch` record is
  `engaged` (`Record` embeds `Entry`, `audit.go:497-502`).
- Record engaged, file absent: engaged, flag rewritten; a failed rewrite
  does not release (`halt.go:56-58`). An error from `Last` fails Open.
- File present, record `released`: engaged.
- Caller `serve.go:249` passes `ctx`. Cost: a second walk of the log at
  start (I, not measured).

**D3. Sweep at each Open**, today's patterns: grants `.grants-*`
(`oauth.Open`), journal `.changes-*`, rules `.rules-*`, preferences
`.preferences-*`, baseline `.registry-baseline-*` (`watch.Open`),
credential `.credential-*` (top of `provision.Ensure`), kill switch
`.halted-*` (new). A failed sweep fails the Open. Runs only under the
lock because every Open sits below `audit.Open` (`serve.go:244-256,
:314, :337, :355` vs `:298`; `main.go:241` vs `:229`) — order, not type;
G1 pins it. A sweep by a second process would remove the running one's
temp file between `CreateTemp` and `Rename`.

**D4. `(*app).serve` (`serve.go:430-490`).**

- `ctx, cancel := context.WithCancel(ctx)` at the top; `cancel()` after
  the `select` (`:477-480`): watcher and sweeper end, `wg.Wait` returns.
- `Shutdown` error (timeout) → `srv.Close()` each, then `wg.Wait()`.
- `Server.Close` does not wait for handler goroutines (I, from memory of
  net/http). Hence an in-flight `sync.WaitGroup` around each handler,
  waited after `Close`, bounded by a second grace, logged if exceeded
  (§7).
- Seams in `environment` (`main.go:52-75`): `shutdownGrace` (default
  10 s); `listen func(ctx, network, addr) (net.Listener, error)`
  replacing `serve.go:442`.

### 6.2 Guards

- **G1 `TestNothingInTheDataDirectoryIsTouchedWithoutTheAuditLock`**
  (`cmd/ha-airlock`, `datadir_test.go`). A data directory with one
  leftover per pattern, no store file; the test holds `audit.Open` on
  `audit.jsonl`. `serve` and `provision` exit 1, the listing (names,
  sizes, mtimes, bytes of `audit.jsonl`) is unchanged. Control: holder
  closed, launch again → leftovers gone, `rules.json` and
  `core-credential.json` exist. Today: first half green, second red.
  Bite by mutation: a `prefs.Open` above `serve.go:298` → red with
  `.preferences-1` gone; `provision.Ensure` above `main.go:229` likewise.
- **G2 `TestTheKillSwitchStaysEngagedWhenItsFlagIsLost`**
  (`cmd/ha-airlock`), red first. Launch, `setHalt(true)`
  (`serve_test.go:665`), stop, remove `halted`, launch → `"halted":true`,
  a tool call refused, the flag back. Today `"halted":false`. Control: a
  release before the stop starts released. Bite: the record branch in
  `halt.Open`. Package twin in `internal/halt`: file present, last record
  `released` → engaged.
- **G3 `TestAStoreWriteIsSyncedAndLeavesNoTempFile`** (`internal/datafile`):
  content and `0600`, no temp left, old content intact when the rename
  fails; `Sweep` removes `.x-123`, keeps `.x-backup` and `x.json`. Bite:
  the rename; the digits check.
- **G4 `TestALeftoverTempFileIsRemovedAtOpen`**, one per store package;
  bite: that store's `Sweep`.
- **G5 `TestAListenerThatFailsEndsTheServer`** (`cmd/ha-airlock`), red
  first: `env.listen` wraps the listener, `Accept` errors on a signal →
  `run` returns `exitFailed` within 5 s, the log names the listener,
  `audit.Open` then succeeds. Today: no return. Control: no signal →
  serves. Bite: the `cancel()`.
- **G6 `TestARequestThatOutlivesTheShutdownIsCutBeforeTheServerReturns`**
  (`cmd/ha-airlock`), red first: `shutdownGrace` 50 ms, a raw connection
  sends a POST's headers and half the body, stop → after `run` returned a
  read gives EOF/reset. Today: timeout. Control: an idle connection is
  closed by `Shutdown` on both versions. Bite: `srv.Close()`.
- Existing `halt_test.go` and the page's fakes follow the new signature.

### 6.3 Durability

Testable: the call order via an unexported `syncDir` seam in `datafile`
(once, after the rename, on the parent, its error returned; bite: the
call). Not measurable here: survival of a power loss — rests on fsync(2)
and the filesystem under `/data`; stated unverified. G2 proves recovery,
not durability.

### 6.4 ADR, 6.5 version and docs

- New ADR 0014 (§7), README index, 0013 marked "amended by 0014".
- `CHANGELOG.md` Fixed: kill switch after a lost flag; hang after a
  listener error; shutdown cut. Changed: durable writes; leftover temp
  files removed. Version: §7.
- `docs/connecting-a-client.md:120-126`: the switch also comes back
  engaged when its flag was lost and the log records it engaged;
  deleting `/data/halted` by hand no longer releases it.
  `docs/audit-log.md`: the `kill_switch` record is read at start.

### 6.6 Unverified

- Power-loss durability; the filesystem under `/data`.
- `Server.Close` not waiting for handlers; a request context ending with
  its connection: from memory, not read at a line.
- Which ingress POST blocks reading its body for G6 (alternative: the
  stand-in holding a Core answer; `provisiontest` not read).
- That an `Accept` error makes `Serve` return at once (only temporary
  errors are retried): I.
- The cost of the second `Last` walk on a large log.
- `policyFiles` (`serve.go:325`): body not read; below the lock anyway.
- `watch.go:513-515`: no decision covers it; it gains only the directory
  fsync.
- Supervisor restore under a running App: not read.

## 7. Owner's decisions on the plan (2026-12-05, wizard)

- ADR: a new ADR 0014; 0013 is marked "amended by 0014" in the index.
- D4: the in-flight wait group around every handler, waited after
  `Close` with a second grace, logged if exceeded; the lock is released
  only after it.
- Version: `0.52.0-dev` (minor: the kill switch behaves differently at
  start; deleting `/data/halted` no longer releases it).

## 8. After the build (2026-12-06)

Built as ADR 0014, PR #204. Fable read the diff: no high findings. The
three medium ones are fixed in the PR (the grace now fits the
Supervisor's stop timeout, G7 guards the in-flight wait, the comment on
detached MCP tool calls is corrected).

Owner's decisions (wizard, 2026-12-06):

- **Follow-up slice:** end MCP tool calls at the hard cut. A server-wide
  stop context is merged into every tool call's context in `mcpserver`
  and cancelled in `(*app).shutdown` after `Close`. Guard: G7 turns
  around, so the tool call ends and nothing is logged. A write cut this
  way stays an open intent and is closed as unknown at the next start
  (ADR 0012).
- **Low findings accepted:** written into ADR 0014 under Consequences
  (an engage without a record plus a lost flag; `Sweep` on an
  all-digit name of the owner's).
- Still open, low: a `Listen` error on the second listener closes the
  first server without the in-flight wait (`serve.go`, listen loop).

## 9. Measured on the test instance (2026-12-06)

Admin token, `.measure/ws` and `m10`, the App's `/data` reached through
the SSH App (`docker exec hassio_supervisor`, `/data/apps/data/<slug>`).

- **Control, 0.51.0-dev:** kill switch engaged on the page (seq 8,
  `engaged`), `halted` deleted, `.halted-123`, `.rules-456`, `.rules-abc`
  planted, restart → `halted:false`, all three files still there.
- **0.52.0-dev** (store reload, update 50 s): the update's start already
  wrote `halted` from record seq 8 and removed `.halted-123` and
  `.rules-456`; `.rules-abc` stayed (not all digits). Then `halted`
  deleted, seven leftovers planted (`.halted-`, `.changes-`,
  `.preferences-`, `.grants-`, `.credential-`, `.registry-baseline-`,
  `.rules-` with digits), restart → `halted:true`, all seven gone.
  Negative control: released on the page (seq 9), restart →
  `halted:false`. `audit verify` on a copy: ok, 9 records. No restart
  loop.
- Follow-up planned in `notes/tool-call-cut-plan.md`.

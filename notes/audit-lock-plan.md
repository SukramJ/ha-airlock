# One writer per audit log — build plan and decision brief (a lock taken in `audit.Open`)

Fable's plan, 2026-12-05, read at `e5d0eef`. Supervisor at `0097bc7`. Core
and the frontend were not read: nothing here depends on them. Go 1.27.4,
linux/amd64, kernel 7.0.0-44. What was **measured** is in section 0.3 and
is a scratch program outside the repo, on this development machine; all
other statements are from reading. What was not read or not measured is in
section 8.

Scope: option D4c of `notes/adr0012-step5-plan.md:292-294`, chosen by the
owner as the next slice (`notes/handover.md:51-54`). Standard library only
(`syscall`, already imported by `cmd/ha-airlock/main.go:25` and
`internal/oauth/clientmeta.go:19`); no CGo; no new dependency. **No stop
condition is met.** The recommended options need **a new ADR, 0013**
(section 6.1): `docs/adr/README.md:3-5` says a landed ADR is not edited, so
amending 0012 in place is not an option.

## 0. What is there today

### 0.1 The log

- `audit.Open` verifies the file by path, then opens it a second time for
  appending (`internal/audit/audit.go:209-217`): two opens of a path, no
  lock between or after them. Flags `O_APPEND|O_CREATE|O_WRONLY`, mode
  `0o600` (`:217`).
- The number of the last line and its hash live in memory (`:176-177`,
  set at `:224`), advanced by `Append` after write and sync (`:318-326`).
  Nothing re-reads the file before an append. Two processes that both
  opened the file at line n both write a line n+1; the next `Open` or
  `verify` refuses the file (`checkLine`, `:873`; `walk`, `:387-394`).
- The intents open at `Open` are kept as "what a process before this one
  left" (`:183-186`); `CloseLeftOpen` closes them as `outcome_unknown`
  (`:237-266`). That a process *before* this one left them is an
  assumption: nothing excludes a live process beside this one.
- `Close` closes the file (`:342-349`).
- Readers take no part in the writer's descriptor: `VerifyFile` opens the
  path read-only (`:352-359`); `Log.Read` and `Log.Last` take the anchor
  (seq, head, size) under the mutex and then open the path read-only
  themselves (`:702-717`, `:811-823`).
- Options are applied to the finished `Log` (`:228-230`); the file is an
  interface so that tests can put a failing file in its place
  (`:190-195`, `internal/audit/export_test.go:47-58`).

### 0.2 Who opens it

Production callers of `audit.Open` (grepped `audit\.Open(` over `cmd`,
`internal`): two.

- `serve`: `newApp`, `cmd/ha-airlock/serve.go:293`, after the read of
  Core's address (`:289`); closed by `app.close` (`:222`) on a failed
  build (`:299-303`) and when `runServe` returns (`:201`). Every other
  collaborator gets this one `*audit.Log` (`:305`, `:314`, `:332`,
  `:342-359`); the page reads through it (`:405`,
  `internal/panel/api.go:371`). The page never reopens the log for
  writing.
- `provision`: `runProvision`, `cmd/ha-airlock/main.go:227`, closed by
  `defer` (`:232`). With a stored credential it appends nothing
  (`internal/provision/provision.go:110-116`); without one it appends at
  least a refusal or the pair.
- `audit verify FILE` reads only: `audit.VerifyFile`, `main.go:178`.
  `docs/audit-log.md:149-159` documents it beside a running server ("On a
  running server an announcement may still be open because its write is
  under way").
- No production code imports `os/exec` (grepped `cmd`, `internal`): no
  child process can inherit a descriptor.

### 0.3 Build targets, and what was measured

- The App's binary is linux only: `Dockerfile:6-26` (`CGO_ENABLED=0`,
  `:13`; distroless, `CMD ["serve"]`), `config.yaml:12-14` (`aarch64`,
  `amd64`). CI runs on `ubuntu-latest` only
  (`.github/workflows/ci.yml:34-118`). The repo has no build-constrained
  Go file today (grepped `go:build` over `cmd`, `internal`: only a comment
  in `internal/repoguard/license_header_test.go:27`, which says a file may
  open with a constraint).
- `syscall.Flock`, `LOCK_EX`, `LOCK_NB` are in the standard library for
  both targets (`$GOROOT/src/syscall/zsyscall_linux_{amd64,arm64}.go:452`,
  `zerrors_linux_amd64.go:482-485`, `zerrors_linux_arm64.go:619-622`).
  Go's own file lock uses exactly this call with an `EINTR` loop
  (`$GOROOT/src/cmd/go/internal/lockedfile/internal/filelock/filelock_unix.go:21-27`;
  that package is internal and cannot be imported).
- `golang.org/x/sys` is vendored only as `cpu`, indirect
  (`go.mod:18`, `vendor/modules.txt:49-51`). `x/sys/unix` would be a new
  direct dependency. Not needed.
- `/data` is a bind mount of the Supervisor's `apps/data/<slug>` on the
  host (`supervisor/docker/app.py:466-473`, `supervisor/config.py:44`,
  `:288-295`, `supervisor/apps/app.py:973-980` at `0097bc7`). A restart is
  stop, then start (`supervisor/apps/app.py:1682-1690`).

**Measured** (scratch program, `syscall.Flock(fd, LOCK_EX|LOCK_NB)` through
`(*os.File).SyscallConn().Control`, on tmpfs, kernel 7.0.0-44, amd64;
`CGO_ENABLED=0`):

| Case | Result |
| --- | --- |
| second open-and-lock of the path in the **same** process | `EWOULDBLOCK` (`errors.Is` true) |
| a read-only open and close of the path by the holder, then a second lock | still `EWOULDBLOCK` |
| after the holder closed its file | lock taken |
| second **process** while the first holds | `EWOULDBLOCK` |
| after the holder was killed with `SIGKILL` | lock taken, write succeeds |
| a plain read of the file beside the holder | succeeds |
| build for linux/arm64, darwin | compiles |
| build for windows | `undefined: syscall.Flock` |

Negative control of the table: rows 1 and 4 refuse, rows 3 and 5 do not,
with the same program and path; a mechanism that always refused or never
refused would not produce both. The repo itself builds for windows and
darwin today (`GOOS=… go build ./cmd/ha-airlock`, exit 0 each).

**Stated, not measured:** the lock belongs to the open file description;
descriptors opened separately are independent, also inside one process; it
is released when the last descriptor of that description is closed; it is
kept across `execve` (flock(2), Linux man-pages 6.17). Go opens every file
with `O_CLOEXEC` (`$GOROOT/src/os/file_unix.go:261`), so an exec would not
carry it; ha-airlock execs nothing anyway.

### 0.4 The defect, as read

`provision` beside a running `serve`, with the credential file gone:
`provision` opens the log at line n, appends n+1; `serve` still holds n in
memory and writes its own n+1 at the next call. The file then does not
verify, `serve`'s page reports the break (`audit.go:696-700`), and the
next start refuses the log (`:210-213`). Read, **not measured**; guard G4
below is its reproducer and is written first.

## 1. The change, per file

### 1.1 `internal/audit/audit.go`

- **One descriptor, locked, then verified.** `Open` opens the path once
  (`O_RDWR|O_APPEND|O_CREATE`, `0o600`), takes the lock on that
  descriptor, and only then verifies **that descriptor** (`Verify(file)`,
  `:363`) instead of the path. The inode that was verified is the inode
  that is locked is the inode that is written. Today's pair of opens
  (`:210`, `:217`) goes, and with it the `os.ErrNotExist` branch
  (`:211-216`): a file just created is empty and verifies as the empty
  log (`TestVerifyOfAnEmptyLogReportsNoRecords`,
  `internal/audit/audit_test.go:289`). `O_APPEND` writes go to the end
  whatever the read position is.
- **The order is structural, not a convention:** an unexported
  `openLocked(path) (*os.File, error)` is the only place that opens for
  appending, and it returns a file only with the lock held. Every error
  path after it closes the file (which releases the lock).
- **The lock:** `syscall.Flock(fd, LOCK_EX|LOCK_NB)` inside
  `file.SyscallConn().Control(…)`, with the `EINTR` loop of Go's own file
  lock (0.3). `EWOULDBLOCK` becomes the new sentinel; any other error is
  returned wrapped (`lock audit log: %w`) and `Open` fails (D4).
- **`ErrInUse`:** `var ErrInUse = errors.New("audit log is in use by
  another ha-airlock process")`, documented beside `ErrBroken` (`:59`).
  `Open` returns `fmt.Errorf("%w: %s", ErrInUse, path)`.
- **`Close` is the release.** No `LOCK_UN`: closing the one descriptor
  releases the lock (`:342-349` unchanged). The comment says so.
- **Comments that change:** `Log` (`:166`) says one process appends to a
  file and why (`seq`, `head` in memory); `left` (`:183-186`) and
  `CloseLeftOpen` (`:237-244`) may now say "a process that has ended"
  as a fact the lock gives, not as an expectation.
- **Readers stay as they are:** `VerifyFile`, `Read`, `Last` take no lock
  (D3).
- **Seam for the fail-closed guard (G3):** the lock function is a field
  of `Log` set before the file is opened, replaceable by an option that
  only `export_test.go` exports. This needs the options applied before
  the open instead of after (`:228-230`). No package-level variable.

### 1.2 `internal/audit/lock_unix.go`, `lock_other.go` (new, D5)

- `lock_unix.go` (`//go:build unix`): the `Flock` call.
- `lock_other.go` (`//go:build !unix`): returns an error wrapping
  `errors.ErrUnsupported`; `Open` therefore fails closed on a platform
  without the lock. The repo keeps building there, and no unlocked writer
  exists anywhere.
- Both carry the licence header under the constraint line (the guard
  allows it, `internal/repoguard/license_header_test.go:27`).

### 1.3 `cmd/ha-airlock/main.go`, `serve.go`

- No new wiring: both callers already stop on an `Open` error
  (`main.go:228-231`, `serve.go:294-296`) and both close
  (`main.go:232`, `serve.go:201`, `:299-303`). The lock is in the
  constructor, so a composition that forgets it cannot exist: there is no
  setter to forget.
- **Messages (D2):** both branch on `errors.Is(err, audit.ErrInUse)`.
  `provision`: "the audit log is in use: a ha-airlock server is running
  on this data directory. Provisioning is that server's own first step;
  stop the server to run it by hand." `serve`: "cannot start: the audit
  log is in use by another ha-airlock process on this data directory."
  Exit status `exitFailed` for both (`main.go:81-88`); no new status.
- **The comment on `runProvision`** (`main.go:215-219`) gives a reason
  that stops being true ("beside a running server it would close that
  server's writes in flight"): it is rewritten per D6.
- `closeLeftOpen` (`serve.go:274-284`) and its call (`:305`) stay.

### 1.4 What does not change

`internal/gate`, `internal/panel`, `internal/provision`, the page, the
record format, `audit verify`'s output and exit statuses.

## 2. Failure paths

| Situation | Result |
| --- | --- |
| second `serve` on the data directory | `Open` → `ErrInUse`; exit 1; nothing appended; the first server unaffected |
| `provision` beside a `serve` | the same, **also when a credential exists** and nothing would have been appended (behaviour change: today that run ends 0) |
| the holder crashed or was killed | the kernel released the lock with the process; the next `Open` succeeds and `closeLeftOpen` closes its intents |
| `audit verify` beside a `serve` | unchanged: reads, no lock |
| the filesystem refuses `flock` (`ENOLCK`, `EOPNOTSUPP`) | `Open` fails; the server does not start (D4) |
| the file is replaced or removed under a running `serve` | not covered by the lock (the lock is on the inode): a second process would lock the new file. `serve`'s `Read` then meets a file that does not end at its anchor and reports it (`audit.go:696-700`). Outside the slice: the lock is against a second ha-airlock, not against someone with write access to `/data` |
| `Open` refuses a broken log | the lock is released with the close on the error path |

## 3. Guards (each red first, with its bite line)

Order: **G4 first**, on today's code, as the reproducer of 0.4 (bug fixing
is test-first); it is expected red with `ErrBroken`.

**G1. `TestASecondOpenOfALogInUseIsRefused`** (`internal/audit`). Open a
log, append one line; a second `Open` of the path is `ErrInUse`; the first
appends again; `VerifyFile` holds with two records. Then `Close` the
first: `Open` succeeds. Bite: the `Flock` call in `lock_unix.go` (removed:
the second `Open` succeeds). Negative control inside the test: the same
`Open` succeeds after `Close`, so the refusal came from the holder. It
also turns red if the mechanism is swapped for a per-process lock
(`fcntl`), which does not refuse inside one process.

**G2. `TestALogWhoseWriterWasKilledOpens`** (`internal/audit`). The test
binary re-executes itself as a helper that opens the log, appends an
intent, reports "locked" and sleeps. Parent: `Open` → `ErrInUse`; kill the
helper with `SIGKILL`; `Open` succeeds, one intent is left open and
`CloseLeftOpen` closes it. Bite: none of its own on the lock line (G1 has
it); it is the guard against a mechanism that survives its holder (a pid
file, `O_EXCL`): with such a mechanism the last `Open` is red. `os/exec`
in a `_test.go` file only.

**G3. `TestALogThatCannotBeLockedIsNotOpened`** (`internal/audit`). With
the lock function replaced by one that returns an error other than
`EWOULDBLOCK`: `Open` fails, the error is not `ErrInUse`, and nothing is
appended. Bite: the `return` of the lock error in `openLocked` (removed:
`Open` returns a log). Negative control: the same test with the real lock
opens.

**G4. Through the composition root: `TestProvisionBesideARunningServerIsRefusedAndTheChainHolds`**
(`cmd/ha-airlock`). `launch` a server (`serve_test.go:134`); count the
records; remove `core-credential.json` from its data directory; run
`run(ctx, []string{"provision"}, env, …)` on the same directory (the
pattern of `main_test.go:229-241`); then make the server append once more
(one served call). Assert: `provision` exits `exitFailed` and its log
names the log in use; the record count is unchanged by it; after the
served call `audit.VerifyFile` holds. Bite: the `Flock` call (removed:
`provision` appends a refusal, the served call writes the same number
again, `VerifyFile` is `ErrBroken`). Negative control: after `r.stop()`
the same `provision` run is not refused for the log (it ends on the user
it did not create, with one more record).

**G5. `TestASecondServerOnTheDataDirectoryDoesNotStart`** (`cmd/ha-airlock`).
`launch` a second server on the first one's `dataDir` with
`launchSpec.exited` (`serve_test.go:125-128`): status `exitFailed`, the
log names the cause, the first still serves a call, the file verifies.
Bite: the same line. Negative control: the existing restart
(`opened_test.go:293-296`), where the first is stopped and the second
starts.

**Existing guards that hold the readers' side (D3), unchanged:**
`VerifyFile` beside an open `Log` (`failure_test.go:115`), `Read` on an
open `Log` (`audit_test.go:347-480`). A lock added to a reader turns them
red.

**Not guarded, reviewed:** that the verification runs on the locked
descriptor. It is structural (1.1); a test would need a pause injected
between two steps that no longer exist as two.

## 4. Tests that change / must not

Read: every test file that calls `audit.Open` (grep in section 0.2's
form over `*_test.go`).

- **Change:** `internal/audit/failure_test.go:122` reopens the path while
  `log` of `:95` is open (closed only in `Cleanup`, `:99`) and expects
  `ErrBroken`; under the lock it gets `ErrInUse`. Close `log` first. The
  assertion stays.
- **Change:** `internal/provision/announce_test.go:271` reopens the
  setup's path while the setup's log is open
  (`provision_test.go:41-45`). Close the first before "the next start".
- **Must not change:** every other test opens a path once, or closes
  before reopening (`audit_test.go:46`, `:183`; `failure_test.go:58`;
  `pairing_test.go:93`; `main_test.go:120`; `intents_test.go:37`); the
  restart test stops the first server and waits for its exit
  (`serve_test.go:178-187`, `opened_test.go:293`).
- Whether a further test fails is known when the suite runs: this list is
  from grep and reading, not from a run.

## 5. Measurement on the test instance (`http://172.18.4.36:8123/`)

No exec into the container; the Supervisor runs one container per App.

**Measurable** (admin token, `.measure/ws`, as in
`notes/handover.md:27-45`):

1. The App at the new version starts and serves: seq continues, the page
   shows the log verified. With D4 this *is* the evidence that the real
   `/data` takes the lock: had `flock` failed there, the App would be in
   `state: error` with `lock audit log` in its log. Control before:
   the App's state and last seq at 0.50.0-dev.
2. Restart through the Supervisor, several times in a row
   (`/addons/<slug>/restart`), and stop/start: every start must come up.
   A start refused with `ErrInUse` would show that the old container
   still held the file when the new one started; then D1's "refuse at
   once" is revisited. Each restart: state, last seq, no
   `outcome_unknown` added by a clean stop.
3. The page's audit view and `announcements=hide` beside the writer:
   rows as before (readers unchanged).

**Not performable** on the instance: a second writer (`provision` or a
second `serve` beside the running one), a `SIGKILL` of the server, the
filesystem type under `/data`, `audit verify` in the container. The
refusal itself is shown by G1, G2, G4, G5, not on the instance.

The owner's instance: nothing to write. The App update is the owner's
own step; point 1 is read there once (state and page), since its
filesystem is the one that counts.

## 6. Housekeeping

### 6.1 ADR 0013 (new) — outline for Opus

Title: *One process appends to an audit log; the log takes the lock
itself.* README line: "— makes the premise of 0012's point 9 hold".

- **Context.** Number and head in memory (`audit.go:176-177`); two
  callers of `Open` (0.2); ADR 0012 point 9 reads an open intent at start
  as "this process did not finish"
  (`docs/adr/0012-…md:106-109`), which is true only if no other process
  is writing; D4 of step 5 (`notes/adr0012-step5-plan.md:283-303`).
- **Decision.** (1) One writer per log file, enforced in `audit.Open`,
  not at a caller. (2) An exclusive, non-blocking `flock` on the log's
  own descriptor; verified through the same descriptor. (3) A second
  writer gets `ErrInUse` at once and appends nothing. (4) Readers take no
  lock: a reader can never refuse or delay the writer. (5) A lock that
  cannot be taken refuses the open. (6) The lock ends with the process;
  no file is left behind, nothing to clean after a crash. (7) What it
  does not cover: a file replaced under the writer; a process that is
  not ha-airlock.
- **Guards:** G1–G5 with their bite lines.
- **Consequences:** `provision` beside a server is refused, also where it
  appended nothing before; a platform without `flock` cannot run the
  server; two tests reopen after closing.
- **Better than others / before / the right cut:** section 7.1.
- **Unverified:** section 8.

### 6.2 Docs, CHANGELOG, version

- `docs/audit-log.md`: a short section "One writer" after the paragraph
  on the file (`:140-141`): one ha-airlock process appends; a second is
  refused with the message; `audit verify` reads beside it; after a crash
  nothing has to be removed. The sentence at `:158-159` stays.
- `docs/adr/README.md`: the line for 0013.
- `CLAUDE.md`: the invariant "The audit log is append-only and
  hash-chained" gets "and has one writer", with the guards named; the
  `audit/` line of the structure. The coordinator's edit.
- `CHANGELOG.md`, `[Unreleased]`: `### Security` (the section exists,
  `:602`): the lock and what a second process gets. `### Changed`:
  `provision` beside a running server is refused.
- `config.yaml` `version`: **0.51.0-dev** (minor: a behaviour the App did
  not have, the refusal; not a fix of something that failed in use).
- No dependency change; `THIRD-PARTY-NOTICES.md` untouched.

## 7. Decisions for the owner

**D1. What is locked, and how a second writer is treated.**
- (a) **Recommended:** `flock`, exclusive and non-blocking, on the log
  file's own descriptor; the second writer is refused at once with
  `ErrInUse`. Best architecture: the lock sits on the thing that is
  written, lives exactly as long as the writer and leaves nothing to
  clean up after a crash; refusing at once makes a second writer a
  visible error instead of a start that hangs. Needs ADR 0013.
- (b) The same lock, but `Open` waits a bounded time (a few seconds)
  before it refuses, to ride out a restart whose old container is still
  ending. Only worth it if measurement 5.2 shows such an overlap; it is
  unverified that one exists. Needs ADR 0013.
- (c) A sidecar `audit.jsonl.lock`. A second file in `/data` that says
  nothing when it is there, and the lock is no longer on what is written.
- (d) A pid file with `O_EXCL`. Survives a crash; needs a rule for a
  stale file, which is where such schemes go wrong. Not recommended.
- (e) A lock on the data directory, taken in `cmd/ha-airlock`. It would
  cover every store, but a caller has to remember it: the log would no
  longer protect itself. A possible later addition, not a replacement
  (section 8, the other stores).

**D2. `provision` beside a running server.**
- (a) **Recommended:** refused always, with the message of 1.3, exit 1.
  One rule: who cannot hold the log does not run. Best architecture: no
  second path "opens without the lock when it will probably not write".
- (b) `provision` checks the credential first and opens the log only when
  it has to write. Keeps today's exit 0 beside a server, at the price of
  a second order of steps in `provision` and a check before the audit
  log exists.
- (c) Remove the `provision` command (D4d of step 5). Its own decision;
  not needed for the lock.

**D3. Readers.**
- (a) **Recommended:** no lock for `audit verify`, `Read`, `Last`. Best
  architecture: a reader that takes even a shared lock can make a
  starting server fail with `ErrInUse`; with none, verifying beside a
  running server keeps working as `docs/audit-log.md:158-159` says.
- (b) `verify` probes with a shared non-blocking lock only to *say* "a
  server is writing". Informative, but for the moment of the probe it
  can refuse a starting server.
- (c) `verify` takes a shared lock and waits. It would never finish
  beside a server.

**D4. A filesystem that does not take the lock.**
- (a) **Recommended:** `Open` fails, the server does not start. Best
  architecture: a half-wired server fails closed (`CLAUDE.md`, Wiring);
  an invariant that is silently off on some systems is not one.
  Measurement 5.1 shows the instance's `/data` takes it.
- (b) Warn and run without the lock. The owner whose system is odd gets
  the old behaviour and a line in a log nobody reads.

**D5. Platforms without `flock` (windows).**
- (a) **Recommended:** a build-constrained pair; elsewhere `Open` returns
  an unsupported error. The repo keeps building everywhere it builds
  today, and nowhere does an unlocked writer exist.
- (b) One file, no constraint: the package stops compiling for windows.
  Simpler, but breaks a build that works today for no gain.
- (c) A second implementation for windows (`LockFileEx`). Code for a
  target the App does not have.

**D6. Left-open intents, now that the writer is alone.**
- (a) **Recommended:** unchanged: `serve` closes them at start,
  `provision` does not. `CloseLeftOpen` is still needed (a crash leaves
  intents); what changes is that its premise is now guaranteed. The
  reason given in D4(a) of step 5 and in `main.go:215-219` ("it would
  close a running server's writes in flight") no longer applies, so the
  comment is rewritten to the reason that remains: ADR 0012 point 9
  gives the closing to the server's start. No change to ADR 0012.
- (b) `provision` closes them too: "whoever opens for writing closes
  what was left". Sound under the lock, but it moves point 9 of ADR 0012
  and needs that stated in ADR 0013 as a supersession.
- (c) `Open` itself closes them. `Open` would write before its caller
  has a logger or a context for it, and the tests that read a log with
  an open intent after `Open` (`pairing_test.go:63-93`) would lose their
  subject. Not recommended.

**D7. The ADR.**
- (a) **Recommended:** new ADR 0013 (6.1). "One writer" is an invariant
  of the log on its own, older than the intents; 0012 only leans on it.
- (b) No ADR, a paragraph in `docs/audit-log.md`. The decision would
  have no record of its reasons and its limits.
- (c) Edit ADR 0012. Against `docs/adr/README.md:3-5`.

**Decided by the owner (wizard, 2026-12-05), all as recommended:** D1 (a),
D2 (a), D3 (a), D4 (a), D5 (a), D6 (a), D7 (a).

### 7.1 Better than the comparison targets, than before, and the cut

**Better than the comparison targets.** ha-mcp keeps no audit log that
was found (ADR 0012's read of its 9.2.0 package,
`docs/adr/0012-…md:172-176`); there is nothing to lock there. Not read
again for this plan: unverified beyond that citation.

**Better than before.** Before, "one writer" was true because of how the
App is started and because `provision` happens not to write once a
credential exists (`notes/adr0012-step5-plan.md:283-289`): a property of
the callers. After, it is a property of the log: a second writer is
refused before it has appended a byte, and "a process before this one"
in `CloseLeftOpen` is a fact.

**The right cut.** The lock is where the number and the head are, in
`internal/audit`, behind the only constructor; the commands only word the
refusal. Readers are outside it on purpose. The cut that was weighed and
not taken is the data-directory lock (D1e): wider, but enforced by a
caller.

**Is it the best architecture?** Yes for the stated threat, a second
ha-airlock process: kernel-held, crash-safe, no dependency, no state on
disk, enforced in the constructor. It is not a defence against a party
that can write to `/data`; the hash chain and `Read`'s anchor are what
report that, and nothing prevents it. A stronger form, one that also
re-reads the tail before every append, was not proposed: it would cost a
read per append and still not bind a party that ignores the lock.

## 8. Unverified

- **Nothing in the repo was run.** No test, no build of the change. The
  only measurements are the table in 0.3: a scratch program, on tmpfs,
  on the development machine.
- **The filesystem under the App's `/data`** on the test instance and on
  the owner's instance (ext4, overlay, a network mount): not readable
  from here. Whether `flock` works there is shown only by measurement
  5.1 after the build. flock(2) says NFS emulates it with byte-range
  locks and SMB behaves differently; neither was tested.
- **`flock` on linux/arm64**: compiled, not run.
- **That the Supervisor's restart waits until the old container is gone**
  before it starts the new one: `apps/app.py:1682-1690` read,
  `instance.stop()` beneath it not. Measurement 5.2 answers it.
- **The defect of 0.4** is read, not reproduced; G4 on today's code is
  the reproduction.
- **Which further tests fail under the lock**: grep and reading only
  (section 4).
- **G4's steps against the stand-in**: that removing the credential file
  makes `provision` append a refusal, and which served call is the
  simplest second append, were read from `main_test.go:229-241` and
  `provision.go:110-120` only; the guard's author confirms against
  `provisiontest`.
- **The other stores in the data directory** (grants, kill switch,
  journal, rule set, preferences): whether a second process would damage
  them was not read. `provision` touches only the log and the
  credential. This is what D1(e) would be about.
- **A backup or restore of `/data` while the server runs**: the lock is
  advisory and does not stop a reader; what a restore does to the file
  under a running server (a new inode) was not read in the Supervisor.
- **An incomplete last line seen by `audit verify` beside a writer**
  (`audit.go:866-867`): existing behaviour, not changed here; whether it
  can be observed in practice was not measured.
- **`(*os.File).Fd` versus `SyscallConn`**: the plan uses `SyscallConn`,
  which is what was measured; `Fd`'s side effects in Go 1.27 were not
  read.
- ha-mcp, Core, the frontend: not read for this plan.

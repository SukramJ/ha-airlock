# ADR 0013 — One process appends to an audit log; the log takes the lock itself

Status: accepted, 2026-12-05. Option D4(c) of ADR 0012's step 5
(`notes/adr0012-step5-plan.md:296-298`), taken as its own slice. The
owner decided its seven points on 2026-12-05, all as recommended
(`notes/audit-lock-plan.md`, section 7). The facts of this repository
were read by Fable at `e5d0eef`; line numbers below are of that commit,
and `internal/` and `cmd/` are unchanged from it to `f79eb49`.

## Context

The log keeps the number of its last line and that line's hash in
memory (`internal/audit/audit.go:177-178`, set at `:226`); `Append`
advances them after it has written and synced (`:318-326`). Nothing
re-reads the file before an append. Two processes that both opened the
file at line n both write a line n+1, and the next `Open` or `audit
verify` refuses the file (`checkLine`, `:873`; `walk`, `:387-394`).

`audit.Open` verifies the file by its path and then opens the path a
second time for appending (`:209-217`): two opens, no lock between or
after them. Two production commands call it:

- `serve` (`cmd/ha-airlock/serve.go:293`), which hands its one
  `*audit.Log` to every collaborator (`:305`, `:314`, `:332`,
  `:342-359`);
- `provision` (`cmd/ha-airlock/main.go:227`), which appends nothing when
  a credential is stored (`internal/provision/provision.go:110-116`) and
  a refusal or an intent and its outcome when none is.

`audit verify` only reads (`main.go:178`), and `docs/audit-log.md:149-160`
documents it beside a running server.

So "one writer" holds today because of how the App is started and
because `provision` happens not to write once a credential exists — a
property of the callers, not of the log. `provision` beside a running
`serve` with the credential file gone would append line n+1 while
`serve` still holds n; `serve`'s next record breaks the chain, its page
reports the break (`audit.go:696-700`) and the next start refuses the
log (`:210-213`). Guard G4 below is its reproducer: on the code before
this ADR it is red with `audit log is broken: line 5: sequence number is
4` (measured on the development machine, the stand-in Home Assistant).

ADR 0012 leans on the same premise. Its point 9 has the server close, at
start, every intent without an outcome as `outcome_unknown`
(`docs/adr/0012-a-write-is-announced-to-the-audit-log-before-it-is-made.md:106-109`),
and `CloseLeftOpen` calls those intents what "a process before this one
left" (`audit.go:183-185`, `:237-266`). That is true only if no process
beside this one is writing; nothing excludes one.

## Decision

1. **One writer per log file, enforced in `audit.Open`.** Not at a
   caller: the lock is taken in the only constructor, so a composition
   that forgets it cannot exist — there is no setter to forget.

2. **An exclusive, non-blocking `flock` on the log's own descriptor.**
   `Open` opens the path once (`O_RDWR|O_APPEND|O_CREATE`, `0o600`),
   takes the lock on that descriptor and only then verifies the file
   through the same descriptor. The inode that is verified is the inode
   that is locked is the inode that is written. One unexported function
   opens for appending, and it returns a file only with the lock held;
   every error path after it closes the file, which releases the lock.

3. **A second writer is refused at once and appends nothing.** It gets
   `audit.ErrInUse`. It does not wait: a second writer is a visible
   error, not a start that hangs. Both commands word the refusal and end
   with status 1; `provision` beside a running server is refused also
   when it would have appended nothing.

4. **Readers take no lock.** `audit verify`, `Log.Read` and `Log.Last`
   open the path read-only as before. A reader can never refuse or delay
   the writer, and verifying beside a running server keeps working.

5. **A lock that cannot be taken refuses the open.** A filesystem that
   does not take `flock`, and a platform without it, make `Open` fail;
   the server does not start. The call lives in a build-constrained pair
   (`lock_unix.go`, `lock_other.go`); on a platform outside `unix` the
   repository still builds and `Open` returns an error wrapping
   `errors.ErrUnsupported`. Nowhere is there an unlocked writer.

6. **The lock ends with the process.** The kernel releases it when the
   last descriptor of the open file is closed, also when the process is
   killed. `Close` is the release; there is no `LOCK_UN`. No file is
   left behind, and nothing has to be cleaned after a crash. The intents
   a crashed process left are closed by the next `serve` as ADR 0012
   point 9 says, and `provision` does not close them; that point is
   unchanged, and its premise — a process before this one — is now a
   fact the lock gives. The reason `provision` leaves them is that point
   9 gives the closing to the server's start, no longer that it would
   close a running server's writes in flight: under the lock it cannot
   run beside one.

7. **What it does not cover.** The lock is advisory and sits on an
   inode. A file replaced or removed under a running writer is a new
   inode that a second process could lock; `serve`'s `Read` then meets a
   file that does not end at its anchor and reports it
   (`audit.go:696-700`). A process that is not ha-airlock is not bound
   by the lock at all. The lock is against a second ha-airlock, not
   against a party with write access to `/data`; against that party the
   hash chain and `Read`'s anchor report, and nothing prevents.

## Guards

Each red first, with its bite line.

- **G1** `TestASecondOpenOfALogInUseIsRefused` (`internal/audit`): a
  second `Open` of an open log is `ErrInUse`, the first still appends,
  the file verifies; after `Close` the same `Open` succeeds. Bite: the
  `Flock` call in `lock_unix.go`. It also turns red under a per-process
  lock (`fcntl`), which does not refuse inside one process.
- **G2** `TestALogWhoseWriterWasKilledOpens` (`internal/audit`): a helper
  process holds the log with an open intent; `Open` is `ErrInUse`; after
  `SIGKILL` of the helper, `Open` succeeds and `CloseLeftOpen` closes the
  intent. It is the guard against a mechanism that survives its holder
  (a pid file, `O_EXCL`).
- **G3** `TestALogThatCannotBeLockedIsNotOpened` (`internal/audit`): a
  lock that fails with an error other than `EWOULDBLOCK` makes `Open`
  fail with an error that is not `ErrInUse`, and nothing is appended.
  Bite: the `return` of the lock error.
- **G4** `TestProvisionBesideARunningServerIsRefusedAndTheChainHolds`
  (`cmd/ha-airlock`), through the composition root and written first, on
  the code before this ADR, as the reproducer: `provision` beside a
  running server with its credential removed exits 1, appends nothing,
  and after a further served call the file verifies. Bite: the `Flock`
  call.
- **G5** `TestASecondServerOnTheDataDirectoryDoesNotStart`
  (`cmd/ha-airlock`): a second `serve` on the first one's data directory
  exits 1, the first still serves, the file verifies. Bite: the same
  line.

The readers' side (point 4) is held by the existing tests that verify
and read beside an open `Log`; a lock added to a reader turns them red.
That the verification runs on the locked descriptor is structural
(point 2) and reviewed, not guarded.

## Consequences

- `provision` beside a running server ends with status 1, also where it
  ended 0 before because a credential was stored.
- A platform or a filesystem without `flock` cannot run the server.
- Tests that reopened a log while the first was still open close it
  first (which ones: found by grep and by the suite's run).
- `audit verify`'s output and exit statuses, the page's audit view and
  the record format are unchanged; the commands get no new exit status.

## Better than others, better than before, the right cut

**Better than the comparison targets.** ha-mcp keeps no audit log that
was found (ADR 0012's read of its 9.2.0 package); there is nothing to
lock there. Not read again for this ADR: unverified beyond that
citation.

**Better than before.** Before, one writer was a property of the
callers. After, it is a property of the log: a second writer is refused
before it has appended a byte, and "a process before this one" in
`CloseLeftOpen` is a fact.

**The right cut.** The lock is where the number and the head are, in
`internal/audit`, behind the only constructor; the commands only word
the refusal. Readers are outside it on purpose. The cut weighed and not
taken is a lock on the data directory, taken in `cmd/ha-airlock`: wider,
since it would cover every store, but enforced by a caller — the log
would no longer protect itself. It stays a possible later addition, not
a replacement.

**Is it the best architecture?** Yes for the stated threat, a second
ha-airlock process: held by the kernel, safe across a crash, no
dependency, no state on disk, enforced in the constructor. A stronger
form that also re-reads the tail before every append was not proposed: it
would cost a read per append and still not bind a party that ignores the
lock.

## Unverified

- The filesystem under the App's `/data` on the test instance and on the
  owner's instance. Whether `flock` works there is shown only by the App
  starting at the new version (point 5 refuses the start otherwise).
  flock(2) says NFS emulates it with byte-range locks; neither NFS nor
  SMB was tested.
- `flock` on linux/arm64: compiled, not run.
- ~~That the Supervisor's restart waits until the old container has ended
  before it starts the new one.~~ Read and measured in ADR 0046: the stop
  removes the container before the start; three restarts in 1.6 s on
  the test instance, none refused with `ErrInUse`.
- The other stores in the data directory (grants, kill switch, journal,
  rule set, preferences): whether a second process would damage them was
  not read. That is what a lock on the data directory would be about.
- The semantics of `flock` stated in point 6 (the lock belongs to the
  open file description and is released with its last descriptor) are
  from flock(2), not measured. Measured, on this development machine on
  tmpfs only (`notes/audit-lock-plan.md`, section 0.3): a second lock is
  refused in the same process and in another; it is taken after the
  holder closed its file and after the holder was killed with `SIGKILL`.
- ~~A backup or restore of `/data` while the server runs.~~ Read and
  measured in ADR 0046: a restore stops the App first and writes a new
  `/data`; a backup was hot and could take a cut line, and is now cold.
  ADR 0047 makes it hot again with a snapshot: a restore without the
  server's marker cuts the log back to the snapshot's boundary, under
  the lock and before the log is verified, and sets the rest aside.
- An incomplete last line seen by `audit verify` beside a writer
  (`audit.go:866-867`): existing behaviour, unchanged here; whether it
  can be observed in practice was not measured.

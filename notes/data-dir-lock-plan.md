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

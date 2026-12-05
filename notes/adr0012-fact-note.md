# ADR 0012 — fact note (Fable, read at `a75db9a`, 2026-12-04)

A write is announced to the audit log before it is made. Fable's read;
nothing was run. The ADR is written from this note after the owner's
wizard. Line numbers in `journal-lows-plan.md` "Out A" are stale; these
are current.

## 1. Today's order and the gap, per act

- **R1 action:** handler sends at `internal/gate/gate.go:324`; the call's
  one record is appended at `:264`. Death between: the action ran, no
  record. Failed append: the result of a done action is withheld (`:265`).
- **R2 change:** `journal.Record` `:990`, `plan.Apply` `:1000`,
  `journal.Settle` `:1040`, audit `:264`. Death after `:990`: the change
  is in the journal only.
- **Take-back:** `undoCreation` `:1145` sends at `:1178`, `MarkUndone`
  `:1157`; no record of its own, only the call's `entry.Result` (`:1160`)
  appended at `:264`.
- **Undo:** `plan.Apply` `:1260`, `MarkUndone` `:1274`, append `:1281`.
- **Forget:** `journal.Forget` `internal/gate/forget.go:79`, append `:84`;
  nothing sent to Home Assistant (core `readOnly`, `:70`).
- **Sequence number:** `stored.Seq`, line count from 1
  (`internal/audit/audit.go:86`, `:151`), checked against position
  (`:562`), returned as `Receipt.Seq` (`:179`); every gate caller discards
  the receipt.

## 2. Inventory

- In scope: R1, R2, take-back, undo, forget.
- Already record-first (precedent): rule store
  (`internal/rulestore/rulestore.go:379` then `:382`, start detects the
  mismatch `:171`); approval decision (`internal/approval/approval.go:344`
  then `:347`); client approval (`internal/oauth/store.go:259`); kill-switch
  release (`internal/halt/halt.go:74`); watch (`internal/watch/watch.go:471`,
  `internal/watch/opened.go:143`).
- Effect-first by design (named exceptions): kill-switch engage
  (`internal/halt/halt.go:66-67`), grant revocation
  (`internal/oauth/store.go:439`), expiry (`internal/approval/approval.go:373`).
- Writes to Home Assistant outside the statement: provisioning creates the
  user (`internal/provision/provision.go:119`), records after (`:93`); the
  server's own notifications (`provision.go:242`, `cmd/ha-airlock/serve.go:117`).

## 3. Decisions (Fable's recommendation first)

- (a) Reads: one record, as now. / Two per call.
- (b) Outcome: new `Entry` fields, event unchanged — intent
  `phase:"intent"` with arguments, client, tool, decision, rules, hash,
  approver; outcome `intent:<seq>`, the identifying fields again without
  arguments, plus result and duration; each record readable alone because
  filters work per record (`audit.go:373`), arguments (≤ 4 MB, `:42`)
  stated once. / Outcome only `intent` + result. / Outcome repeats all.
- (c) Old single records: valid forever ("recorded after the act"),
  fields `omitempty`, pairing enforced only where `phase`/`intent` occur.
  / A marker record at upgrade.
- (d) Open intent: a finding, never `ErrBroken` (`Open` refuses a broken
  log, `:128-131`, a crash would stop the server). At start the server
  closes each open intent with `outcome_unknown` naming it — the source
  extension that makes "dangling" decidable (no start record today:
  grepped `server_start`, `Event: "start`). `verify` lists open intents and
  exits with a new status (today 0/1/2, `cmd/ha-airlock/main.go:81-83`);
  `Read` walks the whole log (`:449`) and returns the open set; the page
  warns beside the chain line. An outcome naming a non-intent, a later seq
  or a closed intent breaks the chain. / Exit 0 with a warning. / Dangling
  by clock.
- (e) Journal mark before the outcome: yes (intent, send, mark, outcome).
- (f) Approval: intent after the approval resolves, just before the first
  send or mark (between `:310` and `:316`/`:324`); refusals and "waiting"
  stay one record; a failed intent uses up the approval
  (`approval.go:258`) and nothing runs. / Intent before the wait.
- (g1) Provisioning joins in a later PR; notifications and the three
  effect-first acts are named exceptions. / Gate only.
- (g2) Take-back: its own nested pair; a failed intent sends nothing and
  the "NOT taken back" branch (`:1146-1153`) applies. / Covered by the call.
- (g3) "Writes" = tier above R0 (such a tool must state its action,
  `TestToolAboveR0ThatDoesNotStateItsActionIsRefused`). / Per endpoint.
- (g4) `changes.Change` stores the intent's seq. / Outcome names the
  change id only, as now.
- (g5) Undo/forget refused after reading stay single records
  (`change_not_undone`, `change_not_forgotten`); intent before `:1260` and
  `forget.go:79`.

## 4. Better than others / before / the cut

- Others: ha-mcp 9.2.0 wheel (the checkout `../../GitHub-Ext/ha-mcp` does
  not exist) — no audit file found; logger lines only
  (`tools/tools_code.py:806`, `policy/middleware.py:656`); grepped `audit`,
  `jsonl`, `usage_log`.
- Before: "audit for every call" held only if the process survived; after,
  a write without a record is impossible and an intent without outcome is
  visible.
- Cut: pairing is the log's structure (`internal/audit`, beside `prev`);
  when to announce is the gate's. Generalises rule store and approvals.

## 5. Slice plan (after acceptance)

1. `internal/audit`, `cmd/ha-airlock/main.go`, `docs/audit-log.md`:
   fields, pairing in `walk`, `Summary.Open`, `Page.Open`, exit status,
   closing record at start (`cmd/ha-airlock/serve.go:279`). Guards: open
   intent reported and `Open` succeeds; outcome naming a non-intent breaks
   the chain. Bite: the pairing branch in `walk`.
2. `internal/gate/gate.go` (R1, R2, take-back). Guards: a log failing the
   first append → the fake saw no service call, journal empty; bite: the
   intent appends before `:324` and `:990`. Outcome's `intent` = intent seq.
3. Undo, forget (`gate.go:1260`, `forget.go:79`): failing log → journal
   unmarked.
4. Page and API: `internal/panel/api.go:297-362`, `web/src/api.ts:363`,
   `web/src/components/airlock-audit.ts:190-200`, i18n.
5. Provisioning, if (g1).

Record-counting guards that change: `internal/gate/gate_test.go:1020`
(4 → 5, inferred), `:554`, `internal/gate/whatif_test.go:71`,
`cmd/ha-airlock/main_test.go:200` (PR 5 only). Unchanged: `gate_test.go:505`,
`:725`, `:777`, `:849`; `change_test.go:252`, `:350`, `:493`;
`cmd/ha-airlock/auditlist_test.go:69`.

## Unverified

ha-mcp read from a wheel and grepped only; that exactly tiers above R0
write (one literal read, `internal/catalog/control.go:323`); record-order
asserts in `cmd` beyond the greps; `:1020` → 5 inferred; no start record
(one grep); i18n keys and the view's CSS not read; the closing record at
start is a proposal.

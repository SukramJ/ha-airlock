# ADR 0012, PR 2 — build plan (the gate announces R1, R2 and the take-back)

Fable's plan, read at `0711c61` (2026-12-05). Nothing was built or run;
every test claim is from reading the test. Owner's decisions in section 6.

## 1. API and placement

**Helper** (`internal/gate/gate.go`, beside `Call` :254):
`func (g *Gate) announce(ctx context.Context, entry *audit.Entry) error`.
- Appends a copy of `*entry` with `Phase: audit.PhaseIntent`, no `Result`
  or `DurationMS`.
- On success sets `entry.Intent = receipt.Seq` (`audit.go:128-131`) and
  `entry.Arguments = nil`; the outcome is the same entry appended where it
  is today (:264), so it carries `intent` and everything but the arguments
  (decision b). PR 3 reuses it for undo and forget.

**Intent fields:** event `tool_call`, arguments (redacted :257), client
(:275), tool, decision and rules (:512), rules hash (:297), approver
(:1352), facts (:413, decision A).

**R1.** In `decideAndRun`, after the approval resolves (:310-313), directly
before `confine` and `tool.Handler` (:323-324), under
`if tool.Tier != catalog.R0` (R0 shares the path and must not announce;
R3/R4 never reach it, preflight refuses them, `gate_test.go:551`).

**R2.** First statement of `write` (:987), before `journal.Record` (:990).
Order: intent, `Record` :990, `Apply` :1000, `Settle`
:1014/:1017/:1026/:1040/:1081, outcome :264.

**g4, now.** `changes.Change` gains `Intent uint64 \`json:"intent,omitempty"\``
(`internal/changes/changes.go:71`), set in the literal at `gate.go:990-993`
from `entry.Intent`. An undo's or forget's intent is not stored (PR 3).

**Take-back (g2).** In `undoCreation`, after `undoPlan` (:1173), before
`confine`/`Apply` (:1177-1178). Its entry copies `UndoReport`'s (:1243):
`Event: "change_undone"`, the change's client and tool, `Decision: "undo"`,
`Approver: TakenBackBy`, the rules hash `undoPlan` returns (discarded today
at :1173). `undoCreation` returns the entry with the error; `readBack`
marks the journal (:1148/:1157), then appends the take-back's outcome with
`context.WithoutCancel(ctx)` — `change_undone` (`ok: change <id> taken
back`) or `change_undo_failed`. Records: call intent n, take-back intent m,
take-back outcome (`intent: m`), call outcome (`intent: n`); `pairing.open`
is a map, nesting is accepted (`audit.go:340-366`). `undoPlan` refusing:
no pair, the call's outcome says so (:1150).

**One record stays one:** refusals before :310 (:272-292, preflight
:384-427, :895-902); non-approved endings of `approval` (:1341-1365); R0;
`WhatIf` (`whatif.go:61-69`).

**Caller gone.** Outcome keeps :264's `WithoutCancel`; take-back runs under
`backCtx` (:1143).

## 2. Failure paths

**Intent append fails (R1, R2).** Nothing sent, `journal.Record` not
reached. Approval already spent (`approval.go:256-259`), next call waits
again (f). Entry keeps decision and approver; `Result = "refused: the
write could not be announced in the audit log"`; caller gets "the call
could not be recorded before it ran, so it did not run"; `Call` appends
that single record at :264. If that append fails too, `Call` returns the
error (:265); the failed append is never recorded.

**Take-back intent fails.** "the take-back could not be announced"; the
branch :1145-1155 applies (`MarkRestored`, "NOT taken back"); no take-back
record.

**Outcome append fails.** Call: as today (:265), result withheld, intent
open, next start closes it (`audit.go:199-223`). Take-back: the call's
result gains "; the take-back's outcome could not be recorded".

**`maxEntry` (`audit.go:44`, :246).** An outcome can exceed it today:
`Result` takes Core's error text (:1027, R1 error branch), one Core message
may be 64 MiB (`internal/hacore/conn.go:27`). A closing record is its
intent minus arguments plus ~100 bytes (`audit.go:205-215`): an intent
with large non-argument fields could not be closed and every start would
fail. Bound (decision D): `audit.Append` refuses an intent (`ErrTooLarge`)
whose entry without arguments encodes above `maxIdentity = 1 << 20`,
sharing one constructor with `CloseLeftOpen`; the gate cuts an outcome's
`Result` to 64 KiB with a marker. Rules are ≤ 256 KiB
(`internal/rulestore/rulestore.go:56`).

## 3. Guards

Seam: `gate.Appender` (`gate.go:50-52`, `Config.Audit` :115), existing
production interface. `failingLog` (`gate_test.go:691-696`); new test-only
`refusing{gate.Appender; when func(*audit.Entry) bool}`; `newFixture`
(`gate_test.go:400`) gains a variant taking a wrapper.

| Test | Asserts | Negative control | Bite |
|---|---|---|---|
| `TestActionIsNotSentWhenItsIntentCannotBeAppended` (gate) | R1 under allow, intents refused: no service call, one record with the refusal; under ask: approval spent, next call waits | unwrapped: one service call | `announce` before :324 |
| `TestChangeIsNotMadeOrJournalledWhenItsIntentCannotBeAppended` (gate) | approved `helper_set`: journal empty, state unchanged, approval spent | `change_test.go:211` | `announce` before :990 |
| `TestNothingIsSentWhenTheLogRefusesEveryAppend` (gate) | `failingLog`, R1 probe: `Call` errors, runs = 0 | `:698` stays | same |
| `TestOutcomeNamesItsIntentAndTheChangeCarriesIt` (gate) | R1, R2: intent with arguments, outcome `intent` = its seq, no arguments; `journal[0].Intent` equal | R0: one record, neither field | `entry.Intent = receipt.Seq`; `Intent:` in the literal |
| `TestTakeBackIsItsOwnPairInsideTheCalls` (cmd, `restored_test.go`) | four records in section 1's order | creation not restored (:160): one pair | `announce` in `undoCreation` |
| `TestTakeBackThatCannotBeAnnouncedSendsNothing` (gate) | no delete sent, "NOT taken back", `Restored` set | unwrapped: taken back | same |
| `TestServedWriteLeavesItsIntentBeforeItsOutcome` (cmd, `intents_test.go`) | approved `light_turn_on` through the root: intent, then outcome naming it | a read: one line | both sites |
| `TestAnIntentTheLogCouldNotCloseIsRefused` (audit) | 2 MiB client: `ErrTooLarge`; 64 MiB error result recorded cut | 3 MiB arguments accepted | identity check |
| `TestStartFailsClosedWhenAnOpenIntentCannotBeClosed` (cmd) | hand-chained seed whose closing record exceeds `maxEntry`: `serve` exits non-zero, "close the intents left open" (`serve.go:277`), file unchanged | `intents_test.go:43` | `serve.go:305-307` |

The last guard fits only by the oversized seed; the root has no log seam
(`serve.go:293`). Fable recommends against adding one.

## 4. Tests that change / must not

Change: `gate_test.go:1020` 4 → 5; `records[2]` is the intent (the
`.(string)` at :1029 would panic), outcome `records[3]`, assert its
`intent` = `records[2]["seq"]`.

Unchanged, contrary to the fact note: `gate_test.go:554` (no R1/R2 run),
`whatif_test.go:71` (last record). Unchanged, read: `gate_test.go:505`,
:623, :641, :667, :725, :777, :849; :604, :1134 read the intent (same
decision, rules); `change_test.go:252`, :350, `lastRecord` :490,
`registry_test.go`, `filter_test.go`; cmd `inforce_test.go:64`,
`whatif_test.go:214`, `scenes_test.go:409`, `values_test.go:463` (holds
with decision A1); `restored_test.go:139,191,343` (take-back is
`change_undone`); `main_test.go:200`, `auditlist_test.go`, `internal/audit`.

## 5. Housekeeping

`config.yaml:8` 0.46.0-dev → 0.47.0-dev; CHANGELOG `### Changed`;
`docs/audit-log.md:27-35` (drop "does not announce its writes yet"; which
acts announce, the take-back pair, the cut result, facts on both);
`docs/changing-configuration.md:250`, `docs/approving-actions.md:106`,
`docs/connecting-a-client.md:99` ("every call is a record" → two for a
write).

## 6. Decisions

Owner's decisions (wizard, 2026-12-05), all as recommended:

- A. The outcome is the whole entry minus arguments; `facts` are on the
  intent too. Every record readable alone, one code path.
- B. The take-back's pair is the undo family (`change_undone` /
  `change_undo_failed`, approver `ha-airlock`), as the journal already
  records it (:1157) and PR 3 shares.
- C. The intent is appended under the call's `runCtx`: a caller gone
  before the announcement means nothing is announced or sent.
- D. The bound lives in the log (`ErrTooLarge` for an intent whose
  identity exceeds 1 MiB, one constructor with `CloseLeftOpen`) and in
  the gate (the outcome's result cut to 64 KiB).
- E. 0.47.0-dev (a `feat` bumps the minor; not asked).

## 7. Unverified

No test run; counts from reading `internal/gate/*_test.go`; cmd tests
grepped, not read whole (`forget_test.go:332-373`, `rules_test.go`,
`written_test.go:548-569`). `gate_test.go:755`, :874 loop over all
records, assumed fine. No bound found on client id or MCP argument size.
Whether anything asserts the journal's exact JSON; whether `launch`'s
environment works for a failing start (`launch` fatals); whether the
panel reads `arguments` off a write's outcome (PR 4); the probe R2 tool's
support for a forced restored read-back. Wordings are proposals.

# Plan: a write whose answer is lost is recorded as unknown (ADR 0016, 0.54.0-dev)

Planned by Fable (read-only, text saved by the coordinator); §8 from the
`hunt` agent over the R2 tail at the cut. Read at `62c168a`. R = read at
the line, I = inferred, not measured. Nothing was run for this plan.
Owner's decision 2026-12-06: close ADR 0015 with this ADR
(`notes/tool-call-cut-plan.md` §5, D-A option 2).

## 0. Measured vs inferred

- R1: a handler error becomes `error: <text>` whatever the cause
  (`internal/gate/gate.go:392-397`). R.
- R2: an `Apply` error that is not `*catalog.Unconfirmed` is settled
  **failed** and recorded `error:` (`gate.go:1093-1101`). `Failed` means
  "the write did not happen" (`internal/changes/changes.go:109-111`); a
  failed change is not standing (`changes.go:158`). R.
- The editors, deletions and the helper create already turn a lost
  answer into `Unconfirmed` (`internal/catalog/scenes.go:351-357`; used
  at `scenes.go:338`, `scripts.go:260`, `automations.go:275`,
  `deletions.go:217`, `helpers.go:919`, `:954-992`). R.
- The registry writes and the helper update/delete do not:
  `registries.go:458` (create), `:489` (delete), `:610` (update), `:883`
  (entity registry update), `helpers.go:830`, `:866`, `:1041` return a
  plain error. R. **Hence such a write cut or timed out after send is
  journalled `failed` and cannot be undone, though it may have landed.**
  I (composition of R lines; G2's red run measures it). Hunt: HIGH.
- R1 `call_service` (`internal/catalog/control.go:354`): a lost answer is
  a plain error, recorded `error:`. R.
- WebSocket "sent" point: everything before `WriteJSON` is `ErrNotSent`
  (`internal/hacore/conn.go:36-39`, `:139`, `:142`, `:155`), as are token
  and dial failures (`internal/provision/core.go:31-38`). From
  `conn.go:162` on an error leaves it open. A Core refusal is
  `*CommandError` (`conn.go:174-180`). R.
- REST has no such mark: token failure (`provision/core.go:61-64`),
  encode/build errors (`internal/hacore/rest.go:87-95`) and a refused
  connection (`rest.go:101-108`) all look like a lost answer. R. Hunt:
  a REST token failure is therefore recorded `unconfirmed` although
  nothing was sent (`scenes.go:351-356`).
- `ctxErr` returns `ctx.Err()`, not the cause (`conn.go:212-218`), so
  `mcpserver.ErrStopped` (`internal/mcpserver/server.go:52`, set at
  `:99-101`) never reaches the record. R.
- The gate's confined connection sees every request, knows read from
  write (`internal/gate/confine.go:123`, `:138`, `open` at `:146-163`)
  and keeps `passed` (`:66`, `:191`). R.
- `outcome_unknown` is an event with result `unknown: the server stopped
  before the outcome was recorded` (`internal/audit/audit.go:91-94`),
  appended only at start (`:278-301`). Pairing accepts it from anyone
  that names an open intent (`audit.go:458-459`, `:478-483`); **no
  vocabulary check on `Result` exists.** The page keys on the event only
  (`web/src/labels.ts:63`, `:86-97`); the warning says "the server
  stopped" (`web/src/i18n/en.ts:149-152`, `de.ts:150-153`). R.
- Undo failure: `change_undo_failed` with `error: …` (`gate.go:1414-1417`);
  the take-back's at `:1225`, `:1229`, `:1234`. R.
- **Unverified:** that Core carries out a `call_service` or registry
  command whose socket closed before the answer (`../core` HEAD
  `7cabde12812` not read). The design does not depend on it: "unknown"
  claims only that no answer came.

## 1. The sites

| Site | Today | After |
| --- | --- | --- |
| R1 handler error, `gate.go:392-397` | `error:` | `unknown:` if a write went unanswered |
| R2 Apply plain error, `gate.go:1097-1101` | journal `failed`, `error:` | journal `unconfirmed`, `unknown:` |
| R2 `Unconfirmed` from a lost answer, `gate.go:1185` | `<ok>; unconfirmed: no answer…` | `unknown: …; change <id>` |
| R2 `Unconfirmed` after an answered write (`helpers.go:926`, `scenes.go:488`) | `unconfirmed` | unchanged |
| Undo `gate.go:1414-1417`; take-back `:1229` | `error:` / `not undone` | `unknown:` under the same rule (D-7) |
| Before the intent (`:376-378`, `:1057-1059`) | `notAnnounced` | unchanged |
| Preflight and plan errors (`:482`, `:947`) | `error:` | unchanged: reads only |
| Tail that outlives the process | `outcome_unknown` at start | unchanged (journal: §8 M2) |

## 2. Design

**D1. Unknown is a property of a request, not of the context.** A write
is unknown iff a non-read request was passed to Core and returned neither
success, nor Core's refusal (`*hacore.CommandError`,
`*hacore.StatusError`), nor `hacore.ErrNotSent`. Cut, timeout and a
broken connection are one class; the reason text tells them apart.
Before send: `error:` or `notAnnounced` as today.

**D2. One seam: `confined`.** `confined.Call`/`Do` set `unanswered` when
a non-read request returns such an error; `conn.unanswered()` reads it
beside `sentAny` (`confine.go:191`). A tool can only narrow the verdict:
`*catalog.NotWritten{Err}` (new; the tool looked and nothing was stored,
`helpers.go:984`), or `*catalog.Unconfirmed` with a `Key` the tool found
(`helpers.go:991`). A tool that does nothing is unknown, never `error`:
the half-wired case fails to the safe side.

**D3. R1.** `entry.Event = audit.EventOutcomeUnknown`, `entry.Result =
"unknown: " + message`; the client gets D-5's message. No journal.

**D4. R2.** A plain error with `conn.unanswered()` and no `NotWritten` is
treated as `&catalog.Unconfirmed{Err: err}` through `g.unconfirmed`
(`gate.go:1138`): kept as made and undoable. An undo of a write that did
not land finds the object other than left and is refused (`gate.go:98`,
the argument at `scenes.go:347-349`). Record: `unknown: <reason><notes>;
change <id>`, event `outcome_unknown`. The registry sites need no edit;
D2 covers them. (Unverified: `g.unconfirmed` with an empty object and key
for a registry creation.)

**D5. The cause is named.** `hacore.ctxErr` wraps `ctx.Err()` with
`context.Cause(ctx)` when they differ: `… context canceled: the server is
stopping`. The gate does not import `mcpserver`.

**D6. REST sent-point.** `ErrNotSent` on the token error
(`provision/core.go:63`), on encode/build errors, and on a `client.Do`
error when `httptrace.GotConn` never fired (unverified: behaviour on a
reused connection).

**D7. The log.** `EventOutcomeUnknown`'s doc widens to "appended by the
gate when no answer came, or by the server at start". No change to
pairing or verify. `audit verify` exits 3 on such a log
(`docs/audit-log.md:176-181`), which is truthful.

**D8. The page.** No logic change. Wording:
- en `audit.unknown.one`: "{count} write was announced and its outcome is
  not known: Home Assistant did not answer, or the server stopped before
  it could record it. Check in Home Assistant whether it was made."
- de: "{count} Schreibvorgang wurde angekündigt, sein Ausgang ist
  unbekannt: Home Assistant hat nicht geantwortet, oder der Server hat
  angehalten, bevor er ihn festhalten konnte. Prüfe in Home Assistant, ob
  er ausgeführt wurde."
- `.other` likewise. The changes list keeps `unconfirmed` / "nicht
  bestätigt"; the reason line carries "no answer, it may have been
  written".

## 3. Guards

- **G1** `internal/gate` `TestAWriteWhoseAnswerIsLostIsRecordedUnknown`
  (R1; the fake Core lets the deadline pass on `call_service`). Red
  before: `error: … deadline exceeded`. Bite: drop the mark in
  `confined.Call`. Controls in the same table, each stays `error:`:
  `CommandError`; `ErrNotSent`; a read fails before the write.
- **G2** `internal/gate` `TestAChangeWhoseAnswerIsLostIsKeptForUndoNotFailed`
  (registry update). Red before: journal `Failed` set. Then undo succeeds
  when Core holds After, refused `ErrChangedSince` when it holds Before.
  Control: `CommandError` gives `failed`.
- **G3** `cmd/ha-airlock` `TestEveryWritingToolRecordsALostAnswerAsUnknown`:
  through `launch`, every catalogue tool above R0, `hacoretest` holding
  each non-read answer. A tool not exercised fails the test. Control: the
  same loop with answers produces no `outcome_unknown`.
- **G4** `internal/catalog` `TestAHelperCreateThatStoredNothingIsNotWritten`.
  Bite: return the plain error; the gate test then shows `unknown`.
- **G5** `cmd/ha-airlock/datadir_test.go:443`: variant `sent` (handler
  sends, answer held, stop comes) → event `outcome_unknown`, result
  contains "the server is stopping". The `honours` variant (nothing sent)
  stays `error:`: the negative control.
- **G6** `internal/hacore` `TestARESTRequestThatNeverLeftIsMarkedNotSent`
  (refused port → `ErrNotSent`; held answer → not) and
  `TestAnEndedContextNamesItsCause`.
- **G7** `internal/audit` `TestAnUnknownOutcomeAppendedWhileRunningIsCounted`:
  a pin, green before; said so, not red-first.
- **G8** `web/test/audit-pair.test.ts`: an `outcome_unknown` with
  `duration_ms` is `unknown`; i18n parity covers the keys.
- **G9** `internal/gate` `TestTheClientIsToldAnUnknownWriteMayHaveBeenMade`.
- Guards for §8 M1/M2 follow the owner's decision on them.

## 4. ADR 0016 outline: "A write whose answer is lost is recorded as unknown"

- **Status:** amends 0012 (who writes `outcome_unknown`), closes 0015's
  open point.
- **Context:** §0, §1, §8.
- **Decision:** D1–D8 (+ §8 as decided).
- **Consequences:** `audit verify` exits 3 after one timeout; a registry
  change may be listed as made though it did not land, its undo is
  refused; `error:` now means "Core refused or nothing was sent".
- **Better than others:** ha-mcp not read: unverified. MCP itself gives a
  tool error only.
- **Better than before:** no write that may have landed is called an
  error or journalled failed; one notion of unknown in log, page, verify.
- **The right cut:** hacore says what was sent, the gate's seam what was
  answered, the catalogue may only narrow; audit and web unchanged in
  logic. Per-tool marking was rejected: it fails to the unsafe side.

## 5. Decisions for the owner

- **D-1 Record form.** (1, rec.) event `outcome_unknown` + `unknown: …`;
  (2) keep `tool_call`, parse the prefix.
- **D-2 Seam.** (1, rec.) `confined`, tools narrow; (2) typed error at
  every catalogue write site, held together by G3 only.
- **D-3 Journal.** (1, rec.) reuse `unconfirmed`; (2) new `unknown` state.
- **D-4 REST `ErrNotSent`.** (1, rec.) yes, via `httptrace`; (2) all
  unanswered.
- **D-5 Client message.** (1, rec.) "Home Assistant did not answer; the
  action may have been carried out — read the state before repeating
  it"; (2) the raw error.
- **D-6 Resolve by read-back.** (1, rec.) not now; (2) made-side only.
- **D-7 Undo and take-back.** (1, rec.) same rule, this slice; (2) later.

## 6. Test-instance measurement

Not performable: no call is known that reliably loses its answer after
send on the test instance. G3 and G5 against `hacoretest` stand in.

## 7. Version and files

`0.54.0-dev` (`config.yaml:8`). `internal/gate/confine.go`, `gate.go`;
`internal/catalog/catalog.go`, `helpers.go`; `internal/hacore/conn.go`,
`rest.go`; `internal/provision/core.go`; `internal/audit/audit.go` (doc
comment); `web/src/i18n/en.ts`, `de.ts`; `docs/audit-log.md`
(`:53-62`, `:176-181`, `:221-222`), `docs/changing-configuration.md`;
`docs/adr/0016-…md`, `docs/adr/README.md`, a pointer in 0015;
`CHANGELOG.md`; tests per §3. Gate and composition root in the
coordinating session; `guard` builds the guards.

## 8. Hunt findings (R2 tail at the cut)

- **HIGH** — folded into §0/D2: a WebSocket R2 write cut after send is
  journalled `Failed`, undo refused for good (`gate.go:1072`,
  `:1096-1099`; `undocheck.go:167`; `panel/changes.go:227`).
- **M1 (MEDIUM)** — a cut or deadline between `Apply`'s return and the
  read-back takes back a correct creation, or leaves it unread. `Left`
  and `Restored` run on `runCtx` (`gate.go:1107`, `:1116`), while the
  unconfirmed path gives both fresh contexts (`:1145`, `:1163`): `Left`
  fails → `Held() = After` → `Restored` fails → take-back, detached 30 s
  (`:1202`, `:1215-1218`). Either the creation is deleted, or `undoPlan`
  answers `ErrChangedSince` (`undocheck.go:206`) → "NOT taken back". Not
  after a successful read-back (no context used after `:1116`). R; that
  Core stores other than asked: I. Candidate fix: the read-back on a
  detached, bounded context like `:1145`; a failed read-back after a
  successful `Apply` becomes `unknown`, not a take-back.
- **M2 (MEDIUM)** — a tail that outlives the 4 s grace leaves a journal
  record never settled, read as "made". Detached tail up to 10+30+30+30 s
  (`helpers.go:960`; `gate.go:1145`, `:1163`, `:1215`) → exit →
  `writing` is memory only (`changes.go:193`) → restart closes the intent
  as unknown (`serve.go:313`), nothing tells the journal → `Failed == ""`
  → "made" (`panel/changes.go:238`). A creation has no Object/Key yet,
  so undo cannot name it: I. Candidate fix: at start, a journal record
  whose intent `CloseLeftOpen` closes is settled `unconfirmed`.
- **L1** writes after `audit.Close` (`serve.go:257-260`,
  `audit.go:352`, `:365`): append fails without damage; the journal has
  no Close and may still write until `os.Exit`. No HA write starts then
  (take-back's announce fails first, `gate.go:1311`).
- **L2** undo of a deleted, switched-off automation: the compensating
  DELETE runs on the cut context (`deletions.go:388`, `:411`;
  `gate.go:1417`) → `change_undo_failed`, journal still says deleted.
- **L3** helper create's look is one read, not a poll
  (`helpers.go:962`, `:985-986`).
- **Unverified (hunt):** whether Core runs a command whose socket closes
  right after send; whether a peer's `notifications/cancelled` reaches a
  call in stateless mode.

## 9. Owner's decisions (wizard, 2026-12-06)

All as recommended: **D-1** event `outcome_unknown` with `unknown: …`;
**D-2** the seam in `confined`, tools only narrow; **D-3** the journal
reuses `unconfirmed`; **D-4** REST `ErrNotSent` via `httptrace`; **D-5**
the client is told the action may have been carried out; **D-6** no
resolving by read-back; **D-7** undo and take-back under the same rule,
in this slice; **§8 M1 and M2** folded into ADR 0016 and this slice
(guards for them to be specified with the build).

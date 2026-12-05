# ADR 0012, PR 1 — build plan (the log only)

Fable's plan, read at `543453e` (2026-12-05); `go build ./...` green, no
tests run. Owner's decisions in section 6.

## 1. API

`internal/audit/audit.go`
- `Entry` after `RulesHash` (:81): `Phase string` (`phase,omitempty`, only
  value `PhaseIntent = "intent"`); `Intent uint64` (`intent,omitempty`;
  `Seq` starts at 1, :151, so 0 is absent).
- Closing record: `Event: EventOutcomeUnknown = "outcome_unknown"`,
  `Intent: <seq>`, the intent's `Client`, `Tool`, `Decision`, `Rules`,
  `RulesHash`, `Approver` copied, no arguments; `Result: "unknown: the
  server stopped before the outcome was recorded"`.
- `Summary` (:106-112): `Open []Record` (intents without outcome,
  ascending, arguments dropped), `Unknown []uint64` (seqs closed by
  `outcome_unknown`, ascending).
- `Page` (:244-261): the same two, filled at :473 from the walk, whatever
  the filter.
- `Log` (:115-122): `left []Record`, set in `Open` (:139) from
  `summary.Open`.
- `func (l *Log) CloseLeftOpen(ctx context.Context) ([]uint64, error)`:
  one closing record per `l.left`, clears it, returns the seqs. Works on
  the snapshot taken at `Open`: never closes an intent of this process.

`cmd/ha-airlock/serve.go`: `CloseLeftOpen` after the deferred close
(:284-289), before `provision.Ensure` (:291, the first append); error
`close the intents left open: %w`; one `WarnContext` per closed seq.

`cmd/ha-airlock/main.go`: `exitUnfinished` after `exitUsage` (:83) = 3.
`runAudit` (:172-181): when there are writes without a known outcome,
print `chain holds: N records, head H; writes without a known outcome:
closed as unknown 4, 9; still open 12`, return 3.

Panel JSON: nothing new in PR 1 (`out` built field by field,
`internal/panel/api.go:337-341`; `record` embeds `audit.Entry`, :299-304,
so `phase`/`intent` appear automatically once written, PR 2).

## 2. Pairing in `walk`

State `open map[uint64]Record`, local to `walk` (:211), arguments
stripped. After `checkLine` (:223), before `summary.Records = number`
(:227).
- `Phase` and `Intent` empty: pass (pre-ADR, Decision 10).
- `Phase` set: other than `"intent"`, or `Intent` also set → `ErrBroken`;
  else `open[seq] = record`.
- `Intent = m`: `m >= number` → `ErrBroken` (a later record); `m` not in
  `open` → `ErrBroken` (not an open intent); else delete, and on
  `outcome_unknown` append `m` to `Unknown`.
- EOF: `Open` = the map's values, sorted.

Memory: the map holds only unclosed intents (writes in flight at a
crash). No set of closed intents is kept, so "non-intent" and "already
closed" share one message. From PR 2 on, `Read` on a running server
reports in-flight intents as open; PR 4 words it accordingly.

## 3. Guards

| Test | Asserts | Negative control | Bite |
|---|---|---|---|
| `TestAnIntentWithoutAnOutcomeIsReportedAndTheLogStillOpens` (audit) | intent + close: `VerifyFile` nil, `Open` = [1]; `audit.Open` succeeds | plus an outcome `Intent: 1` → `Open` empty | `open[seq] = record` |
| `TestAnOutcomeNamingARecordThatIsNotAnOpenIntentBreaksTheChain` (audit) | plain record, later seq, closed intent: each `ErrBroken` with its line | pre-ADR log verifies | the pairing branch |
| `TestClosingWhatWasLeftOpenNamesEachIntentOnce` (audit) | one `outcome_unknown`, `Intent` 1, client and tool; second call appends nothing; `Unknown` = [1] | intent appended after `Open` not closed | the append loop |
| `TestReadReturnsTheOpenIntentsWhateverTheFilter` (audit) | `Page.Open` filled under an empty filter | — | the :473 fill |
| `TestStartClosesAnIntentLeftOpenBeforeItServes` (cmd, serve_test) | seeded intent via `launchSpec.prepare` (:119-121): line 2 is `outcome_unknown` `"intent":1`, before provisioning's record | seeded closed pair → no `outcome_unknown` | the `CloseLeftOpen` call |
| `TestAuditVerifyCommandReportsWritesWithoutAKnownOutcomeWithItsOwnStatus` (cmd, main_test) | exit 3, names the seq | `TestAuditVerifyCommandAcceptsAnUntouchedLog` (:126) stays 0 | `return exitUnfinished` |

## 4. Tests that must not change

All of `internal/audit/audit_test.go`, `main_test.go:126-174`,
`cmd/ha-airlock/auditlist_test.go`, every gate record count (PR 2, 3).

## 5. Housekeeping

`config.yaml:8` 0.45.4-dev → 0.46.0-dev; CHANGELOG `### Added`;
`docs/audit-log.md`: fields (:23-25), pairing and `outcome_unknown`,
"Checking a log" (:97-101) statuses, "What the check shows" (:150-162).

## 6. Decisions

Owner's decisions (wizard, 2026-12-05), both as recommended:

- A. Status 3 fires for intents closed as unknown *and* for those still
  open (the App restarts itself; open-only would almost never fire).
- B. `Append` refuses an entry that would break the pairing: a live open
  set in `Log`, error `ErrNotOpen`; every line the log writes is one it
  can read back (the `maxEntry` precedent, `audit.go:39-42`).

## 7. Unverified

Nothing asserts `Entry`'s exact field set (grepped `duration_ms` only);
`ha-airlock provision` leaves open intents for the next `serve` (reading
of "the server"); no outside script reads the `ok:` prefix; wordings are
proposals.

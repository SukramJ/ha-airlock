# ADR 0012, PR 3 — build plan (undo and forget announce before they act)

Fable's plan, read at `01d71f8` (2026-12-05). Nothing was built or run;
every test claim is from reading the test. "Read" = the cited line says
it; "inferred" is marked. Open decisions in section 6.

## 1. API and placement

**The cut: one send path for every undo, two endings.** Today the
take-back (`undoCreation`, `internal/gate/gate.go:1254-1283`) and the
administrator's undo (`UndoReport`, :1316-1384) each build the entry
(:1269-1272, :1342), confine and apply (:1276-1281, :1358-1363). New, in
`gate.go` beside `undoCreation`:

- `func undoEntry(change *changes.Change, approver, rulesHash string) audit.Entry`
  — `Event: "change_undone"`, the change's client and tool, `Decision:
  "undo"`, approver, hash; no arguments (the single refusal records keep
  today's form, :1342).
- `func (g *Gate) sendUndo(ctx, change *changes.Change, plan *catalog.Change, entry *audit.Entry) (object string, err error)`
  — sets `entry.Arguments` to `{"change": id}` (the literal of
  :1263-1268, moved), `g.announce(ctx, entry)` (:283; it clears the
  arguments and sets `entry.Intent`, :290), then `confine(g.core, &tool,
  back, writes)` with `g.tools[change.Tool]`, `plan.Apply`, `conn.end()`,
  the violation as the error. An intent that is not appended returns the
  new sentinel `ErrNotAnnounced` with `entry.Arguments` reset: nothing
  was confined or sent.
- `undoCreation` shrinks to `Get`, `undoPlan`, `undoEntry(…, TakenBackBy,
  hash)`, `sendUndo`; it maps `ErrNotAnnounced` to its present sentence
  (:1274, asserted at `announce_test.go:268`, `docs/audit-log.md:96-98`)
  and loses its `tool` parameter (inferred equal: the change stores
  `tool.Name`, :1057, and :1357 already looks it up).
- `UndoReport`: `entry := undoEntry(&change, by.ID, hash)` at :1342;
  :1357-1363 become `object, err := g.sendUndo(runCtx, &change, &plan,
  &entry)`. `fail` (:1343-1349) is unchanged in shape: after the intent
  `entry.Intent` is set, so what it appends is the outcome.

**Undo, order (decision e, ADR :98-100).** `turn` :1320, `Get` :1325,
`undoPlan` :1332; refusals known from the journal alone return without a
record (:1333-1337); refusals after reading are the single record
`change_not_undone` (:1350-1356, g5, ADR :70-74). Then: **intent**
(in `sendUndo`, under `runCtx` :1329, as PR 2's decision C), send
(`Apply`), `MarkUndone` (:1373), outcome (:1380, `WithoutCancel`).
Outcome events as today: `change_undone`, or `change_undo_failed` for a
violation (:1362) or Core's error (:1370), each now naming the intent.

**Undo's intent fields:** event `change_undone`, `phase: intent`, client
and tool of the change, arguments `{"change": id}`, decision `undo`,
approver `by.ID`, rules hash. The hash is non-empty only for a label
tool (`undocheck.go:182-191`): an undo asks no rules otherwise (:1286).

**Forget announces, though it sends nothing** (ADR :55-60: the acts
include a forget; "before anything is … marked in the journal").
`forget.go`: `forgetStanding` refusals return without a record (:55-59);
the reading's refusals are the single record `change_not_forgotten`
(:76-78, g5). Then: **intent** — `entry.Arguments = {"change": id}`,
`g.announce(runCtx, &entry)` — then `journal.Forget` (:79,
`WithoutCancel` kept), outcome (:84). `cancel()` at :75 becomes
`defer cancel()` so the intent runs under `runCtx` (:69). A journal
refusal after the intent (`ErrNotStanding`, `ErrWriting`, a failed save:
`changes.go:378-395`, :407) goes through `fail` (:61-68) and is the
outcome `change_not_forgotten` naming the intent — the ADR's wording
(:74-77).

**Forget's intent fields:** event `change_forgotten`, `phase: intent`,
client and tool of the change, arguments `{"change": id}`, decision
`forget`, approver `by.ID` (:60). No rules hash: forget is for kinds
that act (:99), `undoPlan` returns a hash for labels only (inferred from
`undocheck.go:182`; the hash is discarded at `forget.go:71`).

**Both:** the outcome carries `DurationMS` from before the intent, as
the take-back's does (:1212-1216, ADR :87-88); every result that takes
Core's or the journal's text goes through `bounded` (:301) — :1353,
:1355, :1362, :1370, :1379, `forget.go:63` — as :1224 does. Single
refusal records are unchanged (no arguments, no duration).

**g4 for the marks (decision 6A).** `changes.Undo` (`changes.go:58-62`)
gains `Intent uint64 \`json:"intent,omitempty"\``; `MarkUndone` (:335)
and `Forget` (:367) take `intent uint64` and set it in the mark (:349,
:398); `gate.Journal` (:89-90) follows. Callers: `gate.go:1235`
(take-back: `takeBack.Intent`), :1373, `forget.go:79`.

## 2. Failure paths

**Intent append fails — undo.** `sendUndo` returns `ErrNotAnnounced`
("the write could not be announced in the audit log; nothing was
written"): nothing confined or sent, `MarkUndone` not reached.
`UndoReport` calls `fail("change_not_undone", "not undone: change <id>:
the undo could not be announced in the audit log", ErrNotAnnounced)`:
one record without `phase` or `intent`, as R1/R2 leave one (`gate.go:
372`, :267). If that append fails too: "…; and the attempt could not be
recorded" (:1346). The page: `internal/panel/changes.go:388-389`, 500
`error.changes.failed`, "The undo reported a problem. Cause: …"
(`messages.go:147`, :244-247) — decision 6B.

**Intent append fails — forget.** Same: `fail(ErrNotAnnounced)` →
single `change_not_forgotten`, `journal.Forget` not reached, journal
unmarked; the page 500 `error.forget.failed` (`changes.go:435-436`).

**Caller gone before the intent.** `runCtx` is cancelled, `Append`
refuses (`audit.go:234-236`): the same path, nothing done. For forget
this is new: today a request gone after the reading still marks (:79).

**Act fails after the intent.** Undo: `change_undo_failed` naming the
intent, journal unmarked (:1361-1371). Forget: `change_not_forgotten`
naming it; the page answers 409 as today (`changes.go:427-434`).

**Outcome append fails after the act.** As today: undo returns "the
change was undone, but that could not be recorded" (:1381), forget
:85; the journal is marked, the intent stays open, the next start
closes it `outcome_unknown` (`audit.go:206-230`). `MarkUndone` failing:
the outcome's note (:1374).

**Size.** Identity is client, tool and the administrator's id; an
intent above `maxIdentity` is refused (`audit.go:250`) and falls under
"intent append fails".

## 3. Guards

Seams, all existing: `refuse`/`intents`/`none` (`announce_test.go:
23-49`), `changingLogged` (`change_test.go:218`), `made` (:502),
`h.failBack` (:45); for forget `standingAutomations` and `editorGone`
with the entity gone (`forget_test.go:50`, :134, :157 — it yields
`Forgettable`; that `Forget` then succeeds is inferred), `gate.New` with
`Audit: wrap(log)`. New test-only `failingForget{gate.Journal}`.

| Test | Asserts | Negative control | Bite |
|---|---|---|---|
| `TestUndoIsNotSentOrMarkedWhenItsIntentCannotBeAppended` (gate, `announce_test.go`) | intents refused: state stays `Visitors`, `Undone == nil`, `errors.Is(err, gate.ErrNotAnnounced)`, last record `change_not_undone` without `phase`/`intent` | `none`: undone, marked | `g.announce` in `sendUndo` |
| `TestForgetMarksNothingWhenItsIntentCannotBeAppended` (gate, `forget_test.go`) | no change `Forgotten`, `ErrNotAnnounced`, last record `change_not_forgotten` | `none`: both ids returned, marked | `g.announce` in `Forget` |
| `TestUndoAndForgetAreAPairThatNamesTheChange` (gate) | records `…/intent` then outcome; intent: arguments `{"change": id}`, approver; outcome: `intent` = its seq, no arguments; the journal's mark carries the seq (6A) | an undo refused as changed since (`change_test.go:550`) and a forget refused as not gone: one record, neither field | `entry.Arguments =` in each; `Intent:` in the marks |
| `TestActThatFailsAfterItsIntentClosesIt` (gate) | `failBack`: `change_undone/intent`, `change_undo_failed` naming it, unmarked; `failingForget`: `change_forgotten/intent`, `change_not_forgotten` naming it | the pair test | none new (states ADR :74-77; red only if `fail` stops carrying `entry.Intent`) |
| `TestServedUndoLeavesItsIntentBeforeItsOutcome` (cmd, `intents_test.go`) | automation written, undone on the page: in the file the intent (administrator, change id) precedes the outcome naming it | an undo refused as gone (`undocheck_test.go:65`): one line | `sendUndo` call in `UndoReport` |
| forget through the root: `TestServedForgetLetsGoOnlyAnObjectThatIsGone` (cmd, `forget_test.go:136`) | two `change_forgotten`, the first `phase: intent`, the second naming it | :117: three single `change_not_forgotten`, assert none has `phase` | `g.announce` in `Forget` |

The take-back's guard (`announce_test.go:203`) keeps biting `sendUndo`.
No guard refuses an append through the root: it has no log seam (PR 2
plan, section 3), unchanged.

## 4. Tests that change / must not

Change: `cmd/ha-airlock/forget_test.go:136` 1 → 2 (row above). With 6A:
the calls of `MarkUndone`/`Forget` in `internal/changes/changes_test.go`
(six lines by grep, :534-642) gain the argument.

Unchanged, read: `change_test.go:533` (last record is the outcome, which
keeps event, approver, tool, client, result), :564, :540;
`registry_test.go:230` (`ErrRuleLabel` is before the intent);
`announce_test.go:213-216`; cmd `undocheck_test.go:69` (gone: no
`"change_undone"` at all — refused in the reading), `confine_test.go:
335-337` (`Contains`), `serve_test.go:1010` (takes the last
`change_undone` line: the outcome, with the approver),
`restored_test.go:146-148` (no administrator's undo in it),
`forget_test.go:117`, :332/:358/:373 (count the third change's id; a
busy undo announces nothing), `deletions_test.go:384`, :502,
`registries_test.go:204` (`Contains`); cmd `lastRecord`
(`inforce_test.go:77`) reads `tool_call` only; `internal/panel` tests
use a fake of the page's interface (`changes_test.go:279-301`).

## 5. Housekeeping

`config.yaml:8` 0.47.0-dev → 0.48.0-dev; CHANGELOG `### Changed`;
`docs/audit-log.md`: :36-51 (undo and forget are announced; what a
failed announcement leaves), :72-77 (`change_undo_failed` is an
outcome), :78-85 (forget is a pair; `change_not_forgotten` single when
refused after reading, an outcome when the journal refuses);
`docs/changing-configuration.md:307-311`, :403-405. With 6A:
`changes.Undo`'s comment. Not touched: ADR 0012 (its lines are of
`a75db9a`), i18n (events unchanged, `web/src/i18n/en.ts:568-572`).

## 6. Decisions

Owner's decisions (wizard, 2026-12-05), both as recommended: A1 (the
marks store their intent), B1 (`gate.ErrNotAnnounced` through the
existing 500; a key of its own in PR 4). C–F stand.

For the owner:

- **A. Do the journal's marks store their intent?** ADR decision 8
  (:102-104) names only the change's own intent; PR 2 left this open.
  1. *Recommended:* `changes.Undo.Intent`, set by `MarkUndone` and
     `Forget`, the take-back's included. The journal and the log then
     name each other for every write, and after a crash a mark carrying
     the seq of an `outcome_unknown` says the act was marked.
  2. Not stored: the intent's arguments name the change; from the
     journal the record is found by searching the id. No signature
     change. Best architecture: 1.
- **B. What the administrator sees when the announcement fails.**
  1. *Recommended:* the sentinel `gate.ErrNotAnnounced` now, shown
     through the existing 500 (`error.changes.failed` /
     `error.forget.failed`) with the gate's sentence as cause; a key of
     its own with PR 4, which rewrites the page's words for pairs once.
  2. The key, both languages and the bundle in this PR. The best
     architecture is the page saying "nothing was changed" in the
     reader's language; 1 only defers it one PR, and keeps this PR in
     the gate.

Applied from earlier decisions, not asked — say so if wrong:

- C. Intents under the request's bounded context (PR 2, C): a request
  gone after a forget's reading no longer marks.
- D. A failed announcement leaves one refusal record
  (`change_not_undone`, `change_not_forgotten`), as R1/R2 do; the
  take-back leaves none because its call's outcome says it.
- E. Arguments are `{"change": id}` only, the take-back's shape (PR 2);
  the object is not repeated in the intent.
- F. 0.48.0-dev.

## 7. Unverified

No test run. cmd tests located by grep (`r.undo(`, `r.forget(`,
`auditEvents`, `strings.Count`) and read at the cited lines only; no
`lastRecord` after an undo was looked for beyond `tool_call` filtering.
That `Forget` succeeds on the `editorGone` fixture; that
`g.tools[change.Tool]` is the tool `readBack` passes; that no test
asserts the journal's or the page's exact JSON of a mark (`panel/
changes.go:203`, :206 pass `changes.Undo` to the page, which would gain
`intent`); how the page renders `detail`; a bound on the administrator's
id header. The Sync-fails-after-Write flaw (`audit.go:276-281`,
hand-over) now also reaches undo and forget: an intent on file reported
as not announced leaves the refusal record beside an open intent; own
fix, not this PR. The overview counts an undo's event twice (PR 4).
Wordings are proposals.

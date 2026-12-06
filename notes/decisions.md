# Decisions

One line per decision, newest first: date, slice, the decision, how it
was made (*owner chose* or *by default (recommendation)*, `CLAUDE.md`,
"The recommendation is the default"), and the plan that carries the
options and the reason. Started 2026-12-06; earlier decisions are in the
plans' own decision sections.

| Date | Slice | Decision | Made | Plan |
| --- | --- | --- | --- | --- |
| 2026-12-06 | ADR 0016 | Fable's low: an undeclared request after a lost write stays journalled failed (a defect of ha-airlock, its refusal wins); not changed | by default (recommendation) | ADR 0016, Consequences |
| 2026-12-06 | ADR 0016 | Fable's medium: a creation whose answer was lost and that is read back as restored is `outcome_unknown`, whatever the take-back does | by default (recommendation) | ADR 0016, decision 5 |
| 2026-12-06 | ADR 0016 | Guard's finding: an undo of a lost write that did not land and was read back writes the state before over itself, not refused; accepted and the ADR corrected | by default (recommendation) | ADR 0016, decision 4 |
| 2026-12-06 | ADR 0016 | The pointer to 0016 is in the ADR index, not in the landed 0015 (`docs/adr/README.md`: a landed ADR is not edited) | by default (recommendation) | [ADR 0016](../docs/adr/0016-a-write-whose-answer-is-lost-is-recorded-as-unknown.md) |
| 2026-12-06 | ADR 0016 | An undo or take-back whose answer is lost is `outcome_unknown`, the journal does not mark it undone | by default (recommendation) | ADR 0016, decision 5 |
| 2026-12-06 | ADR 0016 | An answer that came but could not be decoded counts as unknown (claims less) | by default (recommendation) | ADR 0016, decision 1 |
| 2026-12-06 | ADR 0016 | REST sent-point is `httptrace` `WroteHeaders` (tighter than `GotConn`, equally safe); the editors' `unanswered` passes `ErrNotSent` through | by default (recommendation) | ADR 0016, decision 7 |
| 2026-12-06 | ADR 0016 | M1: read-back after a successful Apply on detached bounded contexts; a read-back that fails on its own context still takes back (ADR 0007 fail-closed kept), the hunt's "unknown instead of take-back" not taken | by default (recommendation) | ADR 0016, decision 8 |
| 2026-12-06 | ADR 0016 | M2: at start, every journal change whose intent the log holds closed as unknown (all such intents, so idempotent; Fable's medium) and that is not failed, unconfirmed, undone or forgotten is noted unconfirmed | by default (recommendation) | ADR 0016, decision 9 |
| 2026-12-06 | ADR 0016 | §8 M1 and M2 of the hunt folded into ADR 0016 and this slice | owner chose | [unknown-outcome-plan §9](./unknown-outcome-plan.md) |
| 2026-12-06 | ADR 0016 | D-7: undo and take-back under the same rule, in this slice | owner chose | [unknown-outcome-plan §9](./unknown-outcome-plan.md) |
| 2026-12-06 | ADR 0016 | D-6: no resolving of an unknown write by read-back | owner chose | [unknown-outcome-plan §9](./unknown-outcome-plan.md) |
| 2026-12-06 | ADR 0016 | D-5: the client is told the action may have been carried out | owner chose | [unknown-outcome-plan §9](./unknown-outcome-plan.md) |
| 2026-12-06 | ADR 0016 | D-4: REST marks `ErrNotSent` through `httptrace` | owner chose | [unknown-outcome-plan §9](./unknown-outcome-plan.md) |
| 2026-12-06 | ADR 0016 | D-3: the journal reuses `unconfirmed` | owner chose | [unknown-outcome-plan §9](./unknown-outcome-plan.md) |
| 2026-12-06 | ADR 0016 | D-2: the seam is the gate's confined connection; tools only narrow | owner chose | [unknown-outcome-plan §9](./unknown-outcome-plan.md) |
| 2026-12-06 | ADR 0016 | D-1: event `outcome_unknown` with result `unknown: …` | owner chose | [unknown-outcome-plan §9](./unknown-outcome-plan.md) |
| 2026-12-06 | process | The recommendation is the default; decisions documented here | owner chose | `CLAUDE.md`, the architecture standard |

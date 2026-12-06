# Decisions

One line per decision, newest first: date, slice, the decision, how it
was made (*owner chose* or *by default (recommendation)*, `CLAUDE.md`,
"The recommendation is the default"), and the plan that carries the
options and the reason. Started 2026-12-06; earlier decisions are in the
plans' own decision sections.

| Date | Slice | Decision | Made | Plan |
| --- | --- | --- | --- | --- |
| 2026-12-06 | ADR 0017 | The card table composes as well as checks, in `internal/content` (`DashboardConfig` / `Dashboard`), not composed in `catalog`: one table for write, read, undo and the page; a stored form is read only when it is exactly what is composed. G3 moves to `internal/content` | by default (recommendation) | [adr0017-dashboards-plan](./adr0017-dashboards-plan.md) D2, §4 G3 |
| 2026-12-06 | ADR 0017 | Bounds of a dashboard (20 views, 20 sections, 50 cards, 50 rows, texts of 255, `mdi:` icons only, view paths as hyphenated words) are ha-airlock's, not Core's | by default (recommendation) | `internal/content/dashboard.go` |
| 2026-12-06 | ADR 0017 | D4b: `CONCEPT.md` §4 names dashboard resources in the Never row (code every viewer's browser runs) | owner chose | [adr0017-dashboards-plan](./adr0017-dashboards-plan.md) D4 |
| 2026-12-06 | ADR 0017 | D1: six tools (R0 list/get; R2 create, update, save, delete), `rules.TargetDashboard` matched only by a rule over `all`; reverses ADR 0006's no create/delete | by default (recommendation) | [adr0017-dashboards-plan](./adr0017-dashboards-plan.md) D1 |
| 2026-12-06 | ADR 0017 | D2: closed card table (heading, tile, entities), the server writes every action key; display entities decided for `read`, `toggle` on light/switch/input_boolean for `control`; everything else refused | by default (recommendation) | [adr0017-dashboards-plan](./adr0017-dashboards-plan.md) D2 |
| 2026-12-06 | ADR 0017 | D3: a config is returned only when read whole; no write over a state before that cannot be read | by default (recommendation) | [adr0017-dashboards-plan](./adr0017-dashboards-plan.md) D3 |
| 2026-12-06 | ADR 0017 | D4a: `lovelace/resources` (list included) on the code floor `neverCommands` | by default (recommendation) | [adr0017-dashboards-plan](./adr0017-dashboards-plan.md) D4 |
| 2026-12-06 | ADR 0017 | D5: YAML dashboards listed only, `lovelace/config` never sent for them; D6: the default dashboard (`url_path` null) not addressable | by default (recommendation) | [adr0017-dashboards-plan](./adr0017-dashboards-plan.md) D5, D6 |
| 2026-12-06 | ADR 0017 | D7: read-compare-write, the one-round-trip window stated as a known weakness (Core's save has no hash) | by default (recommendation) | [adr0017-dashboards-plan](./adr0017-dashboards-plan.md) D7 |
| 2026-12-06 | ADR 0017 | D8: undo per tool, an absent before restored as `{"views": []}`; D9: page flag in this slice (PR 4); D10: watcher out | by default (recommendation) | [adr0017-dashboards-plan](./adr0017-dashboards-plan.md) D8-D10 |
| 2026-12-06 | ADR 0017 | Next slice: dashboards in R2 (own ADR per ADR 0008 decision 2), before R3 and before the ADR 0016 lows; the test instance updated to 0.54.0-dev first | by default (recommendation), owner agreed | notes/adr0017-dashboards-fact-note.md |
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

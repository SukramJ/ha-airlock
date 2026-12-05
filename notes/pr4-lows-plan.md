# PR 4 lows 3 and 2 — plan

Fable's plan, 2026-12-05. One PR, two fixes. Version: `config.yaml:8`
`0.49.1-dev` → **`0.49.2-dev`** (patch). Nothing was run or measured;
everything below is from reading.

## Owner questions (recommendation first)

Owner's decisions (wizard, 2026-12-05): 1a, 2a, 3a — all as recommended.

1. **What does a gone request get?**
   - (a) **Recommended:** status 499, no body, no key. No handler in `internal/panel` treats a gone request today (the only context check is `draft.go:468`), so this sets the convention. A 500 "not announced" for nobody is a false alarm in the log.
   - (b) Keep the 500.
2. **Does the MCP path tell a refusing log apart, in this PR?**
   - (a) **Recommended:** yes. It does not have it today (see Low 3, step 4), and a model that reads "restart needed" stops retrying.
   - (b) Later.
3. **Is `announcements=hide` kept out of saved filters?**
   - (a) **Recommended:** no, keep it. Once it has a chip it is a visible filter like any other. Stripping it would make a saved filter return other totals than the view it was saved from (`save` stores `queryText()`, `airlock-list.ts:571`).
   - (b) Strip it on save.

## Low 3 — the gone request and the refusing log

**Decision.** The gate keeps `ErrNotAnnounced` for all three cases, because "nothing sent, nothing marked" is true for each. The panel classifies by the cause, which is already wrapped all the way up:
- `audit.go:273-275` wraps the context error; `audit.go:279-281` returns `ErrFailed` unchanged.
- `gate.go:293`, `gate.go:1308-1312` and `forget.go:93` all wrap with `%w`.

One sentinel for the invariant, the cause as the discriminator, no second vocabulary in the gate.

**Changes.**
1. `internal/panel/changes.go`, `undo` (switch at :350) and `forget` (:414): add two cases directly after `err == nil`, in this order.
   - `case r.Context().Err() != nil:` → `writeGone(w)`, a new helper in `messages.go` with a named const `statusClientClosedRequest = 499` and no body. Test the request's context, not `errors.Is(err, context.Canceled)`: the gate's own timeout (`forget.go` `runCtx`; `gate.go:1345`) also yields context errors while the client still waits and must be answered. It sits first so it covers every error, including `ErrBusy` (409 today, `changes.go:360`).
   - `case errors.Is(err, audit.ErrFailed):` → 503 (as `KeyRulesBroken`, `draft.go:258`), key `KeyAuditFailed`, detail `beyond(err, gate.ErrNotAnnounced)`. One key for both handlers, since the state is the log's. Before the 409 cases on purpose: `fail` joins "the attempt could not be recorded" with `%w` (`gate.go:1391-1397`), and a dead log outranks any single refusal.
2. `internal/panel/messages.go`: add `KeyAuditFailed Key = "error.audit.failed"` beside :35, and its English text beside :133.
3. `web/src/i18n/en.ts` and `de.ts`, beside `error.audit.unread`:
   - en: "Nothing was changed: the audit log takes no more records after a failed write. Restart ha-airlock; until then every write is refused."
   - de: "Nichts wurde geändert: Das Audit-Log nimmt nach einem fehlgeschlagenen Schreiben keine Einträge mehr an. Starte ha-airlock neu; bis dahin wird jeder Schreibvorgang abgelehnt."
   - The existing `not_announced` texts stay for the rest (`ErrNotOpen`, `ErrTooLarge`, the gate's timeout).
4. MCP path (question 2a): `internal/mcpserver/server.go:84-88` flattens every `Call` error to one sentence. `gate.go:376-379` and `:1057-1060` drop the announce cause, and the closing `Append` (`gate.go:267-269`) then fails wrapping `ErrFailed`. Add before the generic failure: `errors.Is(err, audit.ErrFailed)` → "ha-airlock's audit log takes no more records until ha-airlock is restarted. No call runs until then; do not retry, tell the administrator." New import of `internal/audit` in `mcpserver`; whether an import guard forbids it is unverified.
5. Fix the comment at `gate.go:1303-1304` to say who reads the cause.

Left out: on the tool path a gone caller's record says `notAnnounced` without the cause (the text is pinned at `announce_test.go:83`).

**Guards.**
- `TestUndoAndForgetNameTheirCauseWhenNotAnnounced` (`internal/gate/announceundo_test.go`, first, as it crosses the seam). The audit fake returns `audit.ErrFailed`, then a cancelled context. Asserts `errors.Is` holds for `ErrNotAnnounced` and for the cause. Bite: the second `%w` at `gate.go:1312` and `forget.go:93`.
- `TestUndoAndForgetAnswerNothingToARequestThatIsGone` (`internal/panel/changes_test.go`). Request context cancelled, fake returns `ErrNotAnnounced` wrapping `context.Canceled`. Asserts 499 and an empty body. Negative control with the same error and a live context: 500 and `KeyUndoNotAnnounced`. Bite: the `r.Context().Err()` case. The fixture's `f.do` (:194) may need a way to cancel the request's context.
- Table rows "the log refuses" in `TestUndoAnswersWhatTheJournalSays` (:189) and the forget table (:289): 503, `KeyAuditFailed`. One row with `ErrGone` joined to `ErrFailed`, expecting 503. Bite: the `ErrFailed` case.
- `TestACallSaysWhenTheAuditLogRefuses` (`internal/mcpserver`). Bite: the new branch.

**CHANGELOG (`### Fixed`).** "An undo or a forget whose request has gone away is no longer answered and logged as a failed announcement. When the audit log takes no more records after a failed write, the panel says so and asks for a restart (503, `error.audit.failed`) instead of 'could not be recorded'; an MCP client is told the same."

**Docs.** `docs/audit-log.md` (the refusing-log passage; :46 names the tool-path result) and `docs/changing-configuration.md:312-314` each get one sentence.

## Low 2 — a chip for every filter the list holds

**Decision.** The defect is structural, not specific to `hide`: `setQuery` takes every non-own parameter as a selection (`airlock-list.ts:386-398`), `filtered()` counts it (:437-439), `renderSelection` draws chips only for `this.facets` (:684-697). So any parameter without a facet filters invisibly. Fix the invariant: every selected value has a chip; the host names the ones that are not facets. The list stays ignorant of the audit log and no key can go chipless again. The chip is remove-only; the overview's link stays the way in (`airlock-overview.ts:32`).

**Changes.**
1. New `web/src/list-filters.ts`, DOM-free like `labels.ts` so `node --test` can load it (`web/package.json:9`). Exports `interface Choice { name; value; label }` and `shownFilters(selected, facets, choices)`: one entry per selected value in `selected` order; label from the facet, else the matching `Choice`, else raw `name: value`.
2. `web/src/components/airlock-list.ts`: property `choices: Choice[]` (default `[]`, beside `facets` at :220, :249, :296). `renderSelection` (:679-703) maps `shownFilters(...)`; the remove button calls `toggle(name, value)` (:514) unchanged.
3. `web/src/components/airlock-audit.ts:189-200`: pass `.choices=${[{ name: "announcements", value: "hide", label: t("audit.filter.writes_once") }]}`.
4. i18n: en "Each write once", de "Jeder Schreibvorgang einmal". Check against the word guard at `web/test/i18n.test.ts:50`.

**Guard.** `web/test/list-filters.test.ts`: "every filter the list holds has a chip, a facet's or not". With `decision=deny`, `announcements=hide` and `foo=bar` selected: three entries — the facet's label, the choice's label, raw `foo: bar`. Bite: the non-facet branch in `shownFilters`. The wiring in `renderSelection` has no test (same gap as low 5, reviewed).

**CHANGELOG (`### Fixed`).** "The audit list shows a chip for 'each write once' (the overview's links set it), so that filter can be removed alone; any filter in the address the list has no facet for now gets a chip too."

**Docs.** `docs/audit-log.md:226-234` gets one clause: the list shows the choice as a removable filter.

# A password text is never read — plan

Fable's fact note and plan, 2026-12-18, written down verbatim in content
by the coordinator (the Plan agent cannot write). Origin: Fable's read of
ADR 0033 PR 2 found, HIGH, that a `text`/`input_text` in password mode
has the secret as its state (Core `components/text/entity.py:66-88`,
`input_text/entity.py:31,126-127` @4bd327bcfb7) and that the R0 reads
return it. CLAUDE.md's invariant "Never log or return a credential" is
the reason; the cut is decided by default (recommendation), see
`notes/decisions.md`.

Nothing was run; every "leaks" is read from code, not observed.

## Where a password text's state goes today

| Path | Where | Today |
| --- | --- | --- |
| `states_get` | `internal/catalog/entities.go:205-218`; items via `itemDecision`, `internal/gate/gate.go:922-931` | leaks, every profile (verified) |
| `history_read` | `internal/catalog/history.go:50-64`; `Decide`, `gate.go:999-1069` | leaks, old values too (verified) |
| `logbook_events`, local | `internal/gate/filter.go:317` skips `rows` | leaks `state`, `context_state` (Core `logbook/processor.py:382-385`, `:507-509`) (verified) |
| `logbook_events`, remote | `filter.go:385` | leaks: both keys in `Keep` (`diagnostics.go:163-166`) (verified) |
| `scene_get` | `internal/catalog/scenes.go:223-260` | leaks a captured state (verified) |
| `config_file_read` | `internal/gate/files.go:84` (`redact.YAML`, key names only) | leaks `state:` under the entity id in `scenes.yaml` (verified by reading; no test) |
| approvals page | `internal/panel/approvals.go:141-171` | shows a waiting call's entity states unmasked to the admin (verified) |
| `input_text_list` | `internal/catalog/helpers.go:735-738` | no leak: configuration withheld (verified) |
| `automation_get`, `script_get` | `internal/gate/content.go:451` | no leak: content withheld (verified) |
| `entities_list`, `statistics_*` | registry rows; a text has no statistics | no state (verified) |
| `trace_list` | `diagnostics.go:121`; Core `trace/models.py:158-173` | no state field; free-text `error` unverified; `trace/get` not served |
| run-content reads | `internal/gate/run.go:138`; `EntryAnswer.Value` is `json:"-"` | unverified for the approval text |
| audit log | `gate.go:1219` | bytes, redactions, SHA-256 only (confirmed); a small result's hash is a guess oracle until the fix |
| watch/opened, what-if | `internal/gate/opened.go:69`, `whatif.go:57` | decisions, no states (verified) |

## Cut: a floor, with one keyed redaction for files

One predicate beside `presence` in `gate.go`: `secretState(t)`, an
entity target with `t.Password`. Three gate sites, every profile:

1. `Decide`: `if reads && secretState(before) { hold(stop("secret_state", …)) }`,
   held behind the rules' deny like `own_app` — `history_read`,
   `statistics_read`.
2. `itemDecision`: deny where the shape carries state — a new
   `Shape.States`, set on `states_get` and `scene_get`, so that
   `entities_list` and `input_text_list` still show the entity exists.
   `DecideItem` then shows it on the opened page and in what-if.
3. `whole`/`rows`: the subject pass always runs; for the local profile
   only rows whose `entity_id` or `context_entity_id` is secret are
   dropped, the rest kept as they came; for remote `|| secretState(t)`
   at `filter.go:385`.

Edges: `confinedFiles.Read` passes the password texts' entity ids to
`redact.YAML` as extra sensitive keys (hides the block beneath); the
approvals page's `statesOf` reads `attributes.mode` and blanks a
password state.

Not (b) redaction of the state by key: it needs the key per shape (flat,
nested `states[].state`, two logbook pairs), and a missed key fails
open; a dropped row fails closed and reuses ADR 0023's machinery.
Scrubbing by value misses old values and lets a client confirm guesses.

## Guards and the line each bites

- `TestAPasswordTextIsMissingFromStatesForEveryProfile`,
  `TestASceneReadLeavesOutAPasswordText`: `itemDecision`.
- `TestHistoryOfAPasswordTextIsRefusedBehindTheRulesDeny`: the `hold` in `Decide`.
- `TestLocalLogbookDropsOnlyPasswordRowsAndKeepsFreeText`,
  `TestRemoteLogbookCarriesNoPasswordRow`: `whole`/`rows`.
- `TestEveryEntityListSaysWhetherItCarriesState`: `Shape.States`.
- `TestAFileReadHidesWhatASceneCapturedOfAPasswordText`: `files.go:84`.
- `TestWaitingCallShowsNoStateOfAPasswordText`: `approvals.go:166`.
- `TestOpenedSaysWhatTheGateDecidesNow` extended.

## Docs

`docs/rules.md` ("What no rule opens"), `docs/tools.md` (four rows,
`WholeNote`/`RowsNote` in `catalog.go`), `docs/files.md`,
`docs/approving-actions.md`, CLAUDE.md's invariant line with the guards,
and ADR 0033 amending ADR 0023 decision 3 (the local logbook is no
longer "as it came").

## Out of scope

- A literal `value:` in `automations.yaml` or a script is the owner's
  text; ADR 0020 disclaims it.
- Core logs a rejected value (`input_text/entity.py:108-122`,
  `text/entity.py:72-88`): log redaction's.
- History recorded before a mode change, rows of a deleted password
  text: the mode is unreadable. A follow-up could treat an unresolvable
  `text.*`/`input_text.*` as secret.

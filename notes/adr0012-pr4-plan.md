# ADR 0012, PR 4 — build plan (the page and its JSON show the pair)

Fable's plan, read at `df0c6d7` (2026-12-05). Nothing was built or run;
every claim about a test is from reading it. "Read" = the cited line says
it; "inferred" is marked. Open decisions in section 6.

What is there today (read). The list already carries `phase` and
`intent`: the API's `record` embeds `audit.Entry` (`internal/panel/
api.go:299-304`; fields `internal/audit/audit.go:110-116`). `Read`
already fills `Page.Open` and `Page.Unknown` for the whole log, whatever
the filter (`audit.go:436-440`, :655); the API drops both (`api.go:
337-341`), and the page's types know neither field (`web/src/api.ts:
363-388`). An intent carries its outcome's event, client, tool, decision
and the arguments, without result (`internal/gate/gate.go:288-297`), so
the page draws it with the outcome's words: "Change undone" for an undo
not yet made (`web/src/components/airlock-audit.ts:200`,
`airlock-overview.ts:199`, `web/src/i18n/en.ts:568`). `outcome_unknown`
has no label (`en.ts:556-572`). The outcome has no arguments (`gate.go:
296`), so its row's detail shows none (`airlock-audit.ts:209-215`).

## 1. API and placement

**The cut: the record stays the list's unit; the log's walk states each
record's counterpart; the page only draws.** Pairing is server-side, in
`internal/audit` where the chain is checked (ADR 0012, "The right cut").
A client-side pairing cannot be right: the list is paged and filtered by
the server (`audit.go:637-651`), so an intent's outcome may lie on
another page or outside the filter, and `q` finds only the intent,
which alone holds the arguments (`audit.go:493-496`, `gate.go:296`).

- `internal/audit/audit.go`, beside `Page` (:419): `type Counterpart
  struct { Seq uint64; Time time.Time; Event string; Arguments
  json.RawMessage }` and `Page.Pairs map[uint64]Counterpart`, keyed by
  the `Seq` of a record in `Page.Records`. For an outcome: its intent
  (`Seq`, `Time`, `Arguments`). For an intent: its outcome (`Seq`,
  `Time`, `Event`); no entry while it is open. A record without `phase`
  and `intent` has none.
- `Read` (:603-667), in the visit, **before** `filter.count` (:637) and
  the `before` cut (:641): an intent is held with its arguments in a map
  local to the Read (the walk's own `pairing.open` drops them,
  :389-391); an outcome takes its intent out of that map, and (a) if the
  intent is in the ring, sets `Pairs[intent]`, (b) if the outcome then
  enters the ring, sets `Pairs[outcome]`. A record leaving the ring
  (:649) takes its entry with it. Memory stays O(limit + open intents).
- `internal/panel/api.go`: `record` gains `Pair *pair` (`json:"pair,
  omitempty"`: `seq`, `time`, `event`, `arguments`); the answer gains
  `open` (seq, time, event, client, tool of `page.Open`) and `unknown`
  (`page.Unknown`), both omitted when empty. On a broken chain neither
  is sent: the walk returns before it sets them (`audit.go:329-342`).
- `internal/panel/changes.go`: a case `errors.Is(err, gate.
  ErrNotAnnounced)` before each `default` (:388, :435) answering 500
  with `KeyUndoNotAnnounced` (`error.changes.not_announced`) and
  `KeyForgetNotAnnounced` (`error.forget.not_announced`), detail
  `beyond(err, gate.ErrNotAnnounced)` (`messages.go:262-267`). Keys and
  English in `messages.go` (:52, :61, :147, :156).
- `web/src/api.ts:363-388`: `phase?`, `intent?`, `pair?` on
  `AuditRecord`; `open?`, `unknown?` on `AuditList`.
- `web/src/labels.ts` (beside `eventLabel`, :55-58): `recordLabel(r)`,
  pure: an intent → `label.announced.<event>`, else `eventLabel`. Used
  by `airlock-audit.ts:200` and `airlock-overview.ts:199`. A second
  pure function `pairState(r)`: `alone`, `announced` (intent with
  pair), `open` (intent without), `unknown` (event `outcome_unknown`,
  or an intent whose pair's event is it), `outcome`.
- `airlock-audit.ts`: `onAnswer` (:136-142) keeps `open` and `unknown`;
  `renderChain` (:190-194) adds, below the chain's line, a warning for
  `unknown` and a note for `open` (decision C); `renderRecord` marks a
  row by `pairState`; `renderDetail` (:208-242) names the counterpart
  ("Announced as record 5" / "Outcome: record 7") and, on an outcome,
  shows `pair.arguments` through the same `shorten` (:209).
- i18n, `en.ts` and `de.ts`: `label.event.outcome_unknown`,
  `label.announced.tool_call|change_undone|change_forgotten`,
  `audit.pair.*`, `audit.unknown.*`, `audit.open.*`, the two error keys.

No new output path: the pair's arguments are the bytes the intent's own
row already returns, redacted before they were written (`audit.go:
493-496`).

## 2. Failure paths and edge cases

**Open intent.** No `pair`; listed in `open`. On a running server it is
a write in flight or one whose outcome append failed after the act
(`audit.go:436-438`; PR 3 plan §2); what a process before left open is
closed before serving (`audit.go:196-230`). The row says "announced, no
outcome yet"; never drawn as done.

**`outcome_unknown`.** Its row is marked as a warning and labelled; its
`pair` is the intent with the arguments. The intent's row, where shown,
is marked through `pair.event`. Its seq is in `unknown`. It carries
client, tool, decision and approver of the intent (`audit.go:214-222`),
so the client and tool filters find it; the event filter finds it under
`outcome_unknown` only.

**Intent on a page boundary, or outside the filter.** The outcome on
page 1 carries the intent's seq, time and arguments although the intent
is on page 2; the intent on page 2 carries its outcome's seq although
that record is not older than `after`. This holds only because pairing
runs before :637 and :641 — guard 1's bite line. A search matching the
arguments returns the intent alone, with its outcome named.

**A refusal record without phase.** `change_not_undone`,
`change_not_forgotten` after a failed announcement, every refusal and
every read (`docs/audit-log.md:95-99`): no `pair`, state `alone`, drawn
as today. The page keys on `phase === "intent"` and `intent`, never on
the event name.

**Broken chain.** Only the broken alert, as today (`airlock-audit.ts:
191-192`); no `open`/`unknown` (section 1). Rows before the break keep
their marks; an intent closed after the break shows as open (inferred:
the walk stops there).

**Announcement fails (undo, forget).** 500, the new key, the cause as
detail (`web/src/api.ts:62-63`). Text says nothing was changed. If the
refusal record failed too, the cause carries "and the attempt could not
be recorded" (`gate.go:1391-1393`). R1/R2 and the take-back answer the
MCP client, not the page (`gate.go:280`, :1270-1272): no page word.

## 3. Guards (each red first, with its bite line)

1. `internal/audit/pairing_test.go`,
   `TestReadNamesARecordsCounterpartAcrossThePageAndTheFilter`: log =
   intent 1, plain 2, outcome 3 naming 1, intent 4. `Read(0, 1, {})`
   holds 4 and has no pair (control: open). `Read(4, 1, {})` holds 3:
   `Pairs[3]` = seq 1 with the intent's arguments. `Read(2, 1, {})`
   holds 1: `Pairs[1]` = seq 3, event of 3. Record 2 never has one
   (control). With `Filter{Query: <a word of the arguments>}`: 1 alone,
   pair named. Bite: move the pairing below the `before` cut (:641) →
   `Pairs[1]` missing; remove (b) → `Pairs[3]` missing.
2. `internal/panel/panel_test.go`, beside :383,
   `TestAuditStatesThePairAndTheWritesWithoutAnOutcome`: `fakeAudit`
   (:129-137) with `Pairs`, `Open`, `Unknown` → items' `pair`, `open`,
   `unknown`; a page with none → the keys absent (control). Bite: the
   line that sets `Pair`; the line that sets `open`.
3. `cmd/ha-airlock`, on the rig of
   `TestServedWriteLeavesItsIntentBeforeItsOutcome` (`intents_test.go:
   196`) and the reader of `auditlist_test.go:39-70`,
   `TestServedAuditListShowsAWriteAsOnePair`: one served write, then
   `GET api/v1/audit?limit=1` through the real page: the outcome's
   `intent` and `pair.seq` name the same record and `pair.arguments`
   are the call's; a served read's record has no `pair` (control).
   Bite: guard 2's line. This is the wiring proof.
4. `internal/panel/changes_test.go`, rows in the tables at :188 and
   :287: `fmt.Errorf("%w: %w", gate.ErrNotAnnounced, errors.New("disk
   full"))` → 500, the new key, detail "disk full". The rows "core
   failed" / "failed" stay on the old key (control). Bite: each case.
5. `web/test/audit-pair.test.ts` (node:test, `make web`,
   `Makefile:84`): `pairState` and `recordLabel` over an intent with
   pair, an open intent, an `outcome_unknown`, an outcome, a refusal
   without phase (control: `alone`, `eventLabel`). Bite: the
   `phase === "intent"` branch of `recordLabel` → an intent reads
   "Change undone".
6. Already there, covers the new keys unchanged:
   `TestServerKeysAreInThePagesCatalogue` (`internal/repoguard/
   page_text_test.go:112`); the singular/plural test (`web/test/
   i18n.test.ts:27`) for the counted warning texts.

## 4. Tests that change / must not

Change: none by count. `changes_test.go` tables gain rows; `bundle_test`
needs the rebuilt bundle.

Must not change: `TestAuditCarriesTheRecordsAsLogged` (`panel_test.go:
383-418`; new fields are omitted when empty);
`cmd/ha-airlock/auditlist_test.go:69` (total 3 of `entities_list`, a
read: no intent) — under decision B1 still, since the default stays
"every record"; `pairing_test.go:207-233` (`Open`, `Unknown` of Read);
all of PR 1–3's counting guards. `web/test/i18n.test.ts:45` forbids
"client", "hash", "journal" in English page text: the new texts say
"application", "record", "announced".

## 5. Housekeeping

- `config.yaml:8` → `0.49.0-dev`. `make web`, the bundle committed
  (`web-check`). `CHANGELOG.md` `[Unreleased]`: Added (the pair on the
  page and in `api/v1/audit`; the warning; the two error texts).
- `docs/audit-log.md`: "Reading the log in Home Assistant" (:163-180)
  gains the pair, the marks, the warning and the JSON fields `pair`,
  `open`, `unknown`; :95-97 "the page reports the failure" names what it
  says. `docs/changing-configuration.md:312-314` likewise.
- Who builds: `internal/audit` and `internal/panel` are on the audit
  path — the coordinating session; `web/` and the i18n — one `impl`
  agent with the JSON shape of section 1 as its contract. No ADR: this
  is ADR 0012's step 4.

## 6. Decisions for the owner

Owner's decisions (wizard, 2026-12-05), all as recommended: A1 (server
names the counterpart, the record stays the row), B1 (`announcements=hide`,
used by the overview), C1 (`unknown` warns, `open` a note), D1 (two keys,
500).

- **A. Where the pair is made, and what a row is.**
  1. *Recommended:* the record stays the row; the server names each
     record's counterpart (section 1). *Better than others:* nothing
     found to compare (ADR 0012). *Than before:* an intent is no longer
     drawn as done, an outcome shows its arguments. *The cut:* the log
     pairs, the page draws; one row = one hashed line, so the page and
     `audit verify` speak of the same records.
  2. One row per write (the server folds the pair): fewer rows, counts
     once — but `seq`, `hash`, `total`, paging and facets no longer
     speak of records, and an open intent needs a place in the order.
  3. The page pairs what it holds: no server change, wrong at every
     page boundary and under every filter. Not the best architecture.
- **B. A write is counted twice** — the overview's "calls" tile reads
  `total` of `event=tool_call` (`airlock-overview.ts:139`, :152, :184),
  which now holds intent and outcome of every R1/R2 call; "latest"
  (:140) shows both records of one undo. Denied calls are single
  records: that tile is right.
  1. *Recommended:* a filter `announcements=hide` (`audit.Filter`, one
     check in `count`, :568): every write counted by its outcome. The
     overview uses it for the tile, its link and "latest"; the audit
     view keeps every record by default. The best architecture: the
     count is the log's, stated once, and the tile's link shows what
     it counted. Adds a guard in `pairing_test.go` (bite: the check)
     and a row in `auditlist_test.go`.
  2. The answer carries `announced: n`, the overview subtracts: no
     filter, but the tile's link lists more rows than its number.
  3. Leave it, own PR. The tile then stays wrong for one more version.
- **C. The warning beside the chain's state** (ADR decision 9).
  1. *Recommended:* `unknown` → a warning that stays as long as the log
     holds such a record ("3 writes were announced and their outcome
     is not known", linking to `event=outcome_unknown`); `open` → a
     plain note naming the records, no age threshold. As `audit verify`
     keeps its own exit status for both (`cmd/ha-airlock/main.go:
     183-194`): the page and the command say the same.
  2. Warn for `open` too. Every write in flight then flashes a warning.
  3. An acknowledgement that silences the warning: new stored state
     about the log outside the log; not recommended.
- **D. Words and status of a failed announcement.**
  1. *Recommended:* two keys on the existing pattern, status 500:
     "Not undone: the undo could not be recorded in the audit log
     first, so nothing was changed." / "Not forgotten: …" (de: "Nicht
     rückgängig gemacht: … konnte nicht vorab im Audit-Log festgehalten
     werden; es wurde nichts geändert.").
  2. One shared key for both. Fewer texts, breaks the per-action
     pattern of `messages.go:137-156`.

Applied, not asked — say so if wrong: `pair` carries no `result` (an
outcome's result may be 64 KiB, `docs/audit-log.md:49`); intents get
labels of their own per event; nothing is sent on a broken chain beyond
today; 0.49.0-dev.

## 7. Unverified

No test or build run. Whether `airlock-list` keeps a parameter it does
not know (`announcements`) in the address and passes it to `fetch`
(`airlock-list.ts:29`, :252-255, :387-410 read only by grep) — B1's
link depends on it; else through `extra`. A bound on an intent's
arguments held during a Read (identity is bounded, `audit.go:250-251`;
arguments not read). That the intent of a forget has the event
`change_forgotten`: from `docs/audit-log.md:87-88`, not from
`forget.go`. The rig of `intents_test.go:196` reaching the page's
route: inferred from `auditlist_test.go`. The German word list of
`i18n.test.ts` not read. The CSS for the marks and the warning's look:
not designed here; measure headless on the test instance
(172.18.4.36), with a log forged to hold an open intent and an
`outcome_unknown`. Whether the "Written" card or the changes list show
`changes.Undo.Intent` (PR 3 plan §7): not read, not in this PR. The
Sync-fails-after-Write flaw (`audit.go:276-281`) stays its own fix.
Wordings are proposals.

# ADR 0016 — A write whose answer is lost is recorded as unknown

Status: accepted, 2026-12-06. Amends ADR 0012: `outcome_unknown` is no
longer appended only at a start; the gate appends it too, for a write
that went to Home Assistant and got no answer. Closes the open point of
ADR 0015 (a cut or timed-out write recorded `error: …`). The owner
decided the plan's seven points and the hunt's M1 and M2 on 2026-12-06,
all as recommended (`notes/unknown-outcome-plan.md`, section 9); what
this ADR decides beyond them is decided by default and listed in
`notes/decisions.md`. The facts below were read by Fable at `62c168a`
(`notes/unknown-outcome-plan.md`, sections 0 and 8); line numbers are of
that commit. One Home Assistant fact is taken over, not read again: that
an editor's write answered with a status stored nothing, because Core
validates before it stores (`internal/catalog/scenes.go:343-346`, citing
`components/config/view.py:118-130` @`cb180946f06`). Otherwise
"unknown" claims only that no answer came, never what Core did.

## Context

A write has three endings, and the record had words for two:

- **Done**: Home Assistant answered with success.
- **Refused or not sent**: Core answered with its refusal
  (`*hacore.CommandError`, `internal/hacore/conn.go:174-180`;
  `*hacore.StatusError` for REST), or the request never left: every
  error before the WebSocket `WriteJSON` is marked `hacore.ErrNotSent`
  (`conn.go:36-39`, `:139`, `:142`, `:155`), as are the token and the
  dial (`internal/provision/core.go:31-38`).
- **Unanswered**: the request was sent and no answer came — the call's
  deadline, a stop that cut it (ADR 0015), a broken connection. Home
  Assistant may have carried it out.

The third was recorded as the second:

- An R1 handler error becomes `error: <text>` whatever its cause
  (`internal/gate/gate.go:394-398`).
- An R2 `Apply` error that is not `*catalog.Unconfirmed` is journalled
  **failed** and recorded `error:` (`gate.go:1093-1101`). A failed change
  is "the write did not happen" (`internal/changes/changes.go:109-111`),
  not standing (`:158`), and cannot be undone. The editors, the
  deletions and the helper create already turn a lost answer into
  `Unconfirmed` (`internal/catalog/scenes.go:351-357`, `helpers.go:919`,
  `:954-992`); the registry writes (`registries.go:458`, `:489`, `:610`,
  `:883`) and the helper update and delete (`helpers.go:830`, `:866`,
  `:1041`) do not. Such a write, cut or timed out after it was sent, is
  journalled failed and beyond undo, and may have landed (inferred from
  these lines, not measured; the `hunt` over the R2 tail rated it high,
  plan section 8).
- REST had no sent-point: a token failure (`provision/core.go:63-66`),
  an encode or build error (`internal/hacore/rest.go:87-95`) and every
  error of `client.Do`, a refused connection among them (`:101-108`),
  look like a lost answer, so a scene
  write whose token could not be had is recorded `unconfirmed` though
  nothing was sent (`scenes.go:351-356`).
- `ctxErr` returns `ctx.Err()`, not its cause (`conn.go:211-217`): the
  `mcpserver.ErrStopped` of ADR 0015 never reaches a record.
- The tail after a successful `Apply` reads back on the call's own
  context (`gate.go:1107`, `:1116`). A cut or a deadline there makes the
  read-back fail, and a creation whose entry cannot be read back is
  taken back (`:1199-1218`): a stop can delete a creation that is
  correct (hunt M1). The tail after an unconfirmed `Apply` already uses
  fresh contexts (`:1145`, `:1163`).
- A tail that outlives the second grace of a stop leaves the journal's
  record unsettled; `writing` is memory only (`changes.go:193`), the
  next start closes the intent as `outcome_unknown`
  (`cmd/ha-airlock/serve.go:313`), and the journal still reads the change
  as made (hunt M2).

## Decision

1. **Unknown is a property of a request.** A write is unknown when a
   request that is not a read went to Core and returned neither success,
   nor Core's refusal (`CommandError`, `StatusError`), nor `ErrNotSent`.
   A cut, a deadline and a broken connection are one class; the reason
   text tells them apart. A success answer that could not be decoded
   (`internal/hacore/conn.go:184-186`) counts as unknown too: it is not
   true that Core did not answer, but the caller cannot read what it
   did, and unknown claims less than an error.
   *Amended 2026-12-31:* an error of Core's is its refusal only where the
   code says that nothing ran. The basis above, that Core validates before
   it stores, is a fact of the editors and the registries, not of a
   service. Read at core `cdb49efc161`:
   - A refusal, for every command: `id_reuse`, `unknown_command`,
     `unauthorized` (`components/websocket_api/connection.py:315-356`,
     `:375-377`), `not_found`, `config_not_found`. For a service,
     `not_found` is answered only where the service called does not exist
     itself; one that a service calls and that does not exist is
     `home_assistant_error` (`components/websocket_api/commands.py:353-378`).
   - A refusal for every command but `call_service`: `invalid_format` and
     `invalid_info`, which the registries and the helpers' collections
     answer before they store (`components/config/area_registry.py:78-81`,
     `helpers/collection.py:679-686`, `:756-763`).
   - Unknown: everything else. `home_assistant_error`, `timeout` and
     `unknown_error` come from the work itself (`commands.py:392-422`).
     `service_validation_error`, and `invalid_format` of a service, come
     before the service runs (`core.py:3010-3050`) and also from inside it:
     a scene, a group, an automation's actions or a template entity call
     further services, and what one of them raises is handed on after
     others ran (`helpers/script.py:1373`, `commands.py:379-391`). The code
     does not tell the two apart, so it is unknown.
   - Of REST, a status below 500 is a refusal
     (`components/config/view.py:42-57`); 5xx is unknown.

   The client is then told that Home Assistant reported an error while it
   ran, not that it did not answer. The cost: a value Core refuses, such as
   a temperature out of range, and a restart Core refuses because its
   configuration is not valid, are recorded as unknown too, with Core's
   error beside it.
2. **One seam: the gate's confined connection.** `confined.Call` and
   `confined.Do` note when a request that is not a read ends in such an
   error; `conn.unanswered()` reads it beside `sentAny`. A tool can only
   narrow the verdict: `*catalog.NotWritten` says it looked and nothing
   was stored (the helper create, which reads the list after a lost
   answer); `*catalog.Unconfirmed` with a `Key` names what it found. A
   tool that says nothing is unknown, never `error`: a tool that forgets
   to classify fails to the safe side, and no catalogue write site needs
   an edit to be covered. Two sites are edited to narrow: the helper
   create (`NotWritten`) and the editors' `unanswered` (decision 7).
3. **R1.** An unknown handler error is recorded with the event
   `outcome_unknown` and the result `unknown: <reason>`, closing the
   intent like any outcome. The client is told that Home Assistant did
   not answer and the action may have been carried out, to read the state
   before repeating it.
4. **R2.** A plain `Apply` error with an unanswered write is kept as an
   `Unconfirmed` change: journalled `unconfirmed`, standing, and
   undoable. The state after is read back on a context of its own; an
   undo compares against what was read. Where the write did not land and
   the read-back succeeded, the journal holds the state before as the
   state left, and the undo writes it over itself, harmless. Where the
   read-back failed too, the undo finds the object other than the change
   asked for and is refused (`gate.go:98`). An
   `Unconfirmed` that comes from an unanswered write is recorded the same
   way: event `outcome_unknown`, result `unknown: <reason><notes>; change
   <id>`. An `Unconfirmed` after an answered write (an entity that has not
   appeared) keeps `tool_call` and `…; unconfirmed: …`. The journal keeps
   its one word, `unconfirmed`, for both.
5. **Undo and take-back follow the same rule.** An undo or a take-back
   whose write went unanswered is recorded `outcome_unknown` with
   `unknown: change <id>: <reason>`, not `change_undo_failed` with
   `error:`. The journal does not mark the change undone. The creation's
   own record and the client's message then say that the take-back got
   no answer and may have been made, not that it was not made. A
   creation whose own answer was lost and that is read back as a
   restored entry is `outcome_unknown` too, whatever its take-back does.
6. **The cause is named.** `hacore`'s `ctxErr` wraps the context's error
   with `context.Cause` when the two differ: `… context canceled: the
   server is stopping`. The gate does not import `mcpserver` and does
   not read the cause; it only carries the text.
7. **REST gets a sent-point.** `ErrNotSent` marks the token failure, an
   encode or build error, and a `client.Do` error before
   `httptrace.ClientTrace.WroteHeaders` fired: the hook fires before any
   flush, so until it has, Core has nothing to act on
   (`net/http/request.go:742-749`, go1.27.4). The flag is never reset: a
   transport retry after a first attempt that wrote nothing
   (`net/http/transport.go:868-871`) only over-reports unknown. Every
   other error leaves open whether Core acted. The editors' own `unanswered`
   (`scenes.go:351`) passes an `ErrNotSent` through as a write that was
   not made.
8. **The tail after a successful `Apply` reads back on contexts of its
   own** (hunt M1), detached from the call and bounded by the gate's
   timeout, as the unconfirmed tail does: a stop or the call's deadline
   no longer turns a correct creation into a take-back. A read-back that
   fails on its own context still takes the creation back. That keeps
   ADR 0007's fail-closed check of a restored registry entry: an entry
   that could not be read may carry what the approval never showed. The
   hunt's further candidate, an unknown record instead of the take-back,
   is not taken for that reason.
9. **At start, an unsettled change of a closed intent is unconfirmed**
   (hunt M2). Once the journal is open, every change whose intent the
   audit log holds closed as `outcome_unknown` (`audit.Log.ClosedUnknown`:
   those found at open, those `CloseLeftOpen` closed, those appended
   since), and that is neither failed, nor already unconfirmed, nor undone
   or forgotten, is noted unconfirmed with the reason `the server stopped
   before the outcome was recorded`. It stays standing and undoable by
   what the journal holds. Reading every closed intent, not only those
   closed at this start, makes it idempotent: `CloseLeftOpen` runs before
   the journal opens (`cmd/ha-airlock/serve.go:350`, `:283`), and a start
   that fails in between is made good by the next. An undo's own intent
   is not the change's (`internal/changes/changes.go:66`, `:136`) and is
   not covered.
10. **The log's vocabulary.** `audit.EventOutcomeUnknown` is appended by
    the gate when no answer came, and by the server at start for what a
    process before it left open. Pairing and verification are unchanged:
    pairing already takes an `outcome_unknown` from any writer that names
    an open intent (`internal/audit/audit.go:465-467`, `:478-483`).
11. **The page.** No logic change; it already keys on the event
    (`web/src/labels.ts:63`, `:86-97`). The warning says that Home
    Assistant did not answer or the server stopped, and asks the reader
    to check in Home Assistant whether the write was made.

## Guards

- `TestAWriteWhoseAnswerIsLostIsRecordedUnknown` (`internal/gate`, R1):
  a deadline after `call_service` was sent is `outcome_unknown`; a
  `CommandError`, an `ErrNotSent` and a failed read before the write stay
  `error:`. Bite line: the mark in `confined.Call`.
- `TestAChangeWhoseAnswerIsLostIsKeptForUndoNotFailed` (`internal/gate`,
  R2 registry update): journalled unconfirmed, not failed; its undo
  succeeds where Core holds what the change asked for and is refused
  where Core holds what was before. A `CommandError` stays failed.
- `TestEveryWritingToolRecordsALostAnswerAsUnknown` (`cmd/ha-airlock`,
  through `launch`): every catalogue tool above R0, its write's answer
  held; a tool not exercised fails the test; the same loop with answers
  records no `outcome_unknown`.
- `TestAHelperCreateThatStoredNothingIsNotWritten` (`internal/catalog`).
- The cut variant of `cmd/ha-airlock`'s stop test: a handler that sent
  and whose answer is held at the stop is `outcome_unknown` naming "the
  server is stopping"; the variant that sent nothing stays `error:`.
- `TestARESTRequestThatNeverLeftIsMarkedNotSent` and
  `TestAnEndedContextNamesItsCause` (`internal/hacore`).
- `TestAnUnknownOutcomeAppendedWhileRunningIsCounted` (`internal/audit`):
  a pin, green before.
- The page's pairing test: an `outcome_unknown` with a duration is
  unknown.
- `TestTheClientIsToldAnUnknownWriteMayHaveBeenMade` (`internal/gate`).
- For decision 8, a creation whose `Apply` succeeds and whose call
  context ends before the read-back is not taken back; for decision 9,
  a journal change whose intent is closed at start is unconfirmed, one
  that failed is not.

## Consequences

- `error:` now means "Core refused before anything ran, or nothing was sent". A write that
  may have landed is never called an error and never journalled failed.
- `audit verify` exits 3 on a log with one timed-out write
  (`docs/audit-log.md`, "Checking a log"): it is true that its outcome is
  not known.
- A change whose answer was lost is listed as made, unconfirmed. If it
  did not land, its undo writes back what Home Assistant already holds,
  or, where nothing could be read back, is refused; the owner sees both
  on the page. A registry
  creation whose answer was lost has no object and no key on record, so
  its undo cannot name it (unverified; the plan names it).
- An undo whose answer was lost leaves the change not undone in the
  journal while Home Assistant may hold its state before; a further undo
  is then refused. The record says unknown.
- A tool that sends an undeclared request after a lost write is still
  journalled failed: the undeclared request is a defect of ha-airlock and
  its refusal wins (`gate.go`, the violation branch of `write`).
- The read-back after a successful creation can keep the gate's tail up
  to three more timeouts after a stop (the state read back, the registry
  entry read back, a take-back); such a tail ends at the next start in
  decision 9.

## Better than others, better than before, the right cut

**Better than the comparison targets.** ha-mcp was not read for this
ADR: unverified. MCP itself has a tool error only; it has no word for a
write whose outcome is not known.

**Better than before.** No write that may have landed is called an
error or journalled failed beyond undo; a stop no longer takes back a
correct creation; a change left unsettled by a stop is unconfirmed, not
made. One notion of unknown, in the log, the journal, the page and
`audit verify`.

**The right cut.** `hacore` says what was sent; the gate's confined
connection, which already sees every request and knows read from write
(`internal/gate/confine.go:123`, `:138`, `:146-163`), says what was
answered; the catalogue may only narrow. The audit log and the page keep
their logic. Per-tool marking was rejected: a write site that forgets it
records an error, the unsafe side.

**Is it the best architecture?** Yes, for the record. Resolving an
unknown write by reading Home Assistant's state back (D-6) would be
better still and is not built: what a read after a lost answer shows is
not bound to the write, and it adds a read on every failure path.

## Unverified

- Whether Core carries out a `call_service` or a registry command whose
  socket closed before its answer (`../core` not read): not needed,
  "unknown" claims only that no answer came.
- Whether a peer's `notifications/cancelled` reaches a call in
  stateless mode.
- A measurement on the test instance needs a call that reliably loses
  its answer after it was sent; none is known: not performable.
  `hacoretest` stands in.

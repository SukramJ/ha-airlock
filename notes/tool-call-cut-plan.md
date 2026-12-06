# End MCP tool calls at the hard cut — fact note and build plan

Working document for the follow-up slice the owner decided on 2026-12-06
(`notes/data-dir-lock-plan.md` §8). Written by Fable at `70e3580`. "R" =
read at that commit, "M" = measured (a test run here), "I" = inferred,
not read or run. Vendor lines are `github.com/modelcontextprotocol/go-sdk`
v1.9.0 (`go.mod:7`) under `vendor/`, shortened to `sdk/`. No Home
Assistant fact is used. No production code was changed.

## 1. Fact note

### 1.1 Where a tool call's context comes from, and why it survives Close

- `mcpserver.Handler` runs the SDK stateless (`internal/mcpserver/server.go:116-126`,
  R). Per POST the SDK makes a session with the request's context
  (`sdk/mcp/streamable.go:460`) and closes it when the transport's
  `ServeHTTP` returns (`:466-468`).
- That context becomes the root of a jsonrpc2 connection
  (`sdk/mcp/transport.go:224`). Unless the transport asks for propagation,
  `NewConnection` wraps it in `notDone` (`sdk/internal/jsonrpc2/conn.go:231-233`),
  whose `Done` is nil (`:835-844`): values pass, cancellation does not.
  Each request's context is derived from that wrapped root (`:598`). R.
- Propagation is on only for `usesNewProtocol && (subscriptions/listen ||
  PropagateRequestCancellation)` (`sdk/mcp/streamable.go:458`); the option
  is documented as applying to protocol >= 2026-07-28 only (`:227-235`).
  `Handler` does not set it. So for every client of today the context the
  tool handler gets (`server.go:64-66`, `:75`) never ends with its HTTP
  request, its connection or `requestCtx` (`cmd/ha-airlock/serve.go:470`). R.
- The HTTP handler still stays in flight: when the request context ends,
  `hangResponse` returns (`sdk/mcp/streamable.go:1429-1435`, `:1946`), the
  deferred `session.Close()` runs, and `Connection.Close` waits for the
  requests in flight (`sdk/internal/jsonrpc2/conn.go:527-541`;
  `ServerSession.Close` cancels only listen ids, `sdk/mcp/server.go:2462-2473`).
  R. That is why `inFlight` sees the call and the second grace runs out.
- M: `go test ./cmd/ha-airlock -run 'TestAToolCallThatOutlivesTheCutIsLogged|TestARequestThatOutlivesTheShutdown'`
  is green at `70e3580`: a handler that ignores its context is logged as
  outliving, the same call let go is not (the test's own control,
  `datadir_test.go:290-345`). Not measured: a handler that *honours* its
  context — by the lines above it outlives the cut too, until the tool
  timeout (30 s, `serve.go:43`, applied at `gate.go:347`). I.
- The only other end of a tool call's context: the peer's
  `notifications/cancelled` (`conn.go:214-219`). Whether it can reach a
  call in stateless mode, where every POST has its own session:
  unverified.

### 1.2 What a write does when its context is cancelled mid-call

The decision says "a write cut this way stays an open intent and is
closed as unknown at the next start". Read against the gate, that holds
only for part of the cases:

- **The outcome is appended on a detached context.** `Gate.Call` appends
  the call's record with `context.WithoutCancel(ctx)` (`internal/gate/gate.go:260-267`);
  for a write that record is the outcome naming the intent (`:288-295`). R.
- **R1.** Intent on `runCtx` (`:375`), handler on `runCtx` (`:387`). A
  handler waiting on Core is released by the cancel: `hacore` closes the
  socket when the context ends (`internal/hacore/conn.go:203-209`). It
  returns an error, the gate records `error: <text>` (`:392-394`) as the
  outcome. The audit log is still open: it is closed by `run` after
  `serve` returned (`serve.go:231-232`, `:252`), and `serve` waits for the
  handler, which waits for the gate (1.1). **So a cut R1 write that
  honours its context is closed at once with `error: …`, not left open.**
  R for each line, I for the composed timing (G8 measures it).
- **A cut before the intent** (`announce` on `runCtx`, `:375`, `:1057`):
  the append may fail on the cancelled context, nothing is sent, the
  record says `notAnnounced`. R; whether `audit.Append` checks its
  context was not read: unverified.
- **R2.** Journal record, settle, unconfirm and marks are all detached
  (`:1061`, `:1086-1112`, `:1153-1156`). After a cut `Apply` (`:1071`):
  an `Unconfirmed` error leads to a read-back on a fresh detached
  timeout of 30 s (`:1145`), a helper's create looks for up to 10 s more
  (`internal/catalog/helpers.go:935`, `:960`). A cut between `Apply` and
  the registry read-back makes the read-back fail on `runCtx`
  (`:1195-1196`), and a creation whose entry cannot be read back is
  **taken back** — a second write to Home Assistant, with its own intent,
  on a detached 30 s context (`:1205-1216`). R.
- **Hence two endings for a cut write**, both already designed:
  (a) the gate finishes inside the second grace: outcome on record
  (`error: …`, `unconfirmed: …`, or the take-back's pair); (b) the gate's
  detached tail, or a handler that ignores its context, outlives the
  second grace (4 s, `serve.go:58`): `serve` returns, the log is closed,
  the process exits, the intent stays open and `CloseLeftOpen`
  (`serve.go:305`, `internal/audit/audit.go:278-301`) closes it as
  `outcome_unknown` at the next start. R for the lines; I that an append
  after `Close` fails without damage to the file (a write on a closed
  descriptor; not read at a line).
- A timed-out write is recorded the same way today (`error: … deadline
  exceeded`, same lines): the slice adds no new kind of record. I.

## 2. Design

**D1. One cut, one context, owned by the composition root.** The
context `serve` makes at `serve.go:470` (`requestCtx`/`cancelRequests`)
already *is* "what the hard cut ends". It moves into `app`, made in
`newApp` beside the handlers that need it:

```go
// requests is the context of everything a client started: the HTTP
// requests' base context and, through mcpserver, every tool call. cut
// ends it; shutdown calls cut when it closes the connections.
requests context.Context
cut      context.CancelFunc
```

`newApp`: `requests, cut := context.WithCancel(context.WithoutCancel(ctx))`,
`cut()` on the not-built path (`serve.go:332-336`) and in `(*app).close`.
`serve`: `BaseContext` returns `a.requests` (`:499`); line `:470` and the
`cancelRequests` parameter of `shutdown` go; `shutdown` calls `a.cut()`
where `cancelRequests()` stands (`:563`).

**Better cut than a second context:** a separate stop context would be
cancelled on the line next to `cancelRequests()`, at the same instant,
for the same reason — two names for one event, and a place where a
later edit cancels one and not the other. With one context the
existing line is the bite line of both G6's tail and G7.

**D2. It reaches `mcpserver` as a constructor argument.**
`mcpserver.New(g, tools, version, stop context.Context) (*mcp.Server, error)`;
a nil `stop` is an error (a half-wired server does not start). Two
callers: `serve.go:420`, `internal/mcpserver/server_test.go:121`. No
package-level variable, no value smuggled through the request context
(weighed: the request context's *values* do pass `notDone`, so `Handler`
could stash the request context as a value and `callGate` could merge
it. Rejected: a seam nobody can see at the composition root, and it
would also end a write when the client drops its connection — a
behaviour the owner did not decide, and one an untrusted client could
trigger at will to make outcomes ambiguous).

**D3. Merged in `callGate`, the one place `g.Call` is called**
(`server.go:86-87`; both the declared path `:65` and the undeclared path
`:75` end there):

```go
ctx, cancel := context.WithCancelCause(ctx)
defer cancel(nil)
defer context.AfterFunc(stop, func() { cancel(ErrStopped) })()   // bite line
```

`ErrStopped` is an exported sentinel of `mcpserver` ("the server is
stopping"), readable with `context.Cause`; the gate does not use it in
this slice (§5 D-A). Values, the SDK's own cancel and the gate's timeout
stay as they are. No goroutine: `AfterFunc` registers and is released by
the deferred stop.

**D4. Order in `shutdown`** (unchanged in shape, `serve.go:543-568`):
graceful `Shutdown` for one grace — tool calls are *not* cancelled here,
they may finish; then `Close` on every server; then `a.cut()`; then
`flight.close()`; then `flight.wait(grace)`. `cut` after `Close` as
decided: a call's error answer then has no connection to go out on, so
the client sees a dropped connection, never a half-true tool error.
The message `a request outlived its closed connection` stays for what
ignores its context or sits in the gate's detached tail.

**D5. Not taken:** `StreamableHTTPOptions.PropagateRequestCancellation`
(1.1): only for the protocol of 2026-07-28 on, and it ties the call to
the client's connection (D2's objection). Named in the ADR so that a
later SDK bump does not rediscover it.

**D6. Comments.** `serve`'s doc (`serve.go:455-463`) and
`TestAToolCallThatOutlivesTheCutIsLogged`'s (`datadir_test.go:290-293`)
are rewritten from the facts of §1; Opus writes, Fable reads once.

## 3. Guards

All in `cmd/ha-airlock`, through `launch` (the real `run`/`newApp`/`serve`).

- **G7 turned: `TestAToolCallIsEndedAtTheCut`** (replaces
  `TestAToolCallThatOutlivesTheCutIsLogged`, `datadir_test.go:294`).
  Same harness, `system_log_list` replaced in `env.tools`, two cases:
  - *honours*: handler `close(entered); <-ctx.Done(); return nil, ctx.Err()`.
    After `r.stop()`: the log holds `requests still ran after the
    shutdown grace`, does **not** hold `a request outlived its closed
    connection`; `audit.jsonl` holds one `tool_call` record for
    `system_log_list` whose result starts `error:` (audit for every
    call, also at the cut). Red today (I, by §1.1: it would log
    `outlived`; the implementer observes it red first).
  - *ignores* (the negative control, today's `outlives=true` case): the
    handler waits on `release` only → `outlived` **is** logged. This
    shows the assertion can fail and keeps the guard of the in-flight
    wait (`flight.wait`, `serve.go:565`).
  - Bite 1: the `context.AfterFunc(stop, …)` line in `callGate` removed →
    *honours* red with "outlived … logged". Bite 2: `a.cut()` in
    `shutdown` removed → the same red.
- **G8 `TestAWriteCutAtTheStopHasItsOutcome`**, new. An R1 tool of the
  catalogue (the implementer names it; a rule allows it) with its
  handler replaced in `env.tools`, two cases, each ending with the data
  directory's log verified:
  - *honours* (`<-ctx.Done(); return nil, ctx.Err()`): after the stop the
    log holds the intent and an outcome naming it with `error:`;
    `audit.VerifyFile` reports no open intent. Bite: the `AfterFunc`
    line (without it the handler runs past the second grace, the log is
    closed, the intent is open → red).
  - *ignores*: after the stop the intent is open; a second `launch` on
    the same `dataDir` (`serve_test.go:119-121`) appends
    `outcome_unknown` naming it. This is the owner's sentence, crossed
    once through the stop. Its bite line is the existing
    `auditLog.CloseLeftOpen` (`serve.go:305`), already guarded by ADR
    0012's tests: this case is a first crossing of the seam, not a new
    guard — stated so.
  - Preferred variant if the stand-in allows it: the real handler, with
    `hacoretest`'s `Responder` (`internal/hacore/hacoretest`, a callback,
    R) holding the answer to `call_service`; then `hacore.bind`
    (`conn.go:203-209`) is in the path. Whether `launch` lets a test set
    the responder: unverified.
- **G9 `TestMCPServerWithoutAStopContextIsNotBuilt`** (`internal/mcpserver`):
  `New(g, tools, "test", nil)` returns an error. Bite: the nil check.
- **G10** only with §4: see there.
- Not guarded, said so: the R2 tail (take-back at the cut, §1.2). It is
  existing behaviour reached by a new trigger; a deterministic test needs
  a stand-in that answers `Apply` and then holds the read-back. Candidate
  for the `hunt` agent, not for this slice.

## 4. The open low: a `Listen` error on the second listener

`serve.go:487-507` (R): the loop listens **and** starts `srv.Serve` per
listener. If the second `Listen` fails, the first server is already
accepting; it gets `Close` (`:490-492`) and `serve` returns without
`flight.close()`/`flight.wait` and without `wg.Wait()`. A request
accepted in that window can still run when `run` closes the audit log.

**Recommendation: fold it in — as a re-ordering, not as a second wait.**
Open every listener first; start no server until all are open; on a
`Listen` error close the listeners already opened and return. Then no
handler can exist on that path, and nothing needs to be waited for. It
is the same function, the same invariant ("`serve` returns once no
handler runs", `serve.go:451-453`) and the same reviewer; a separate
slice would cost a round for ten lines.

- **G10 `TestAListenerThatCannotBeOpenedStartsNoServer`**: `env.listen`
  (`datadir_test.go:205` is the pattern) wraps the first listener and
  counts `Accept`; for the second it waits until the first's `Accept`
  was called or 200 ms passed, then fails. `run` returns `exitFailed`,
  `Accept` was never called, the first listener is closed, `audit.Open`
  then succeeds. Red today (the first server accepts). Control: no
  failure → both serve. Bite: starting `Serve` inside the listen loop
  again → red with "accepted before every listener was open"; dropping
  the `ln.Close()` of the opened listeners → red on "still open".

## 5. Decisions for the owner

- **D-A. What the record of a write cut at the stop says** (§1.2: the
  decision's sentence holds only for the tail).
  1. *Recommended:* as the gate works today — an outcome `error: …`
     naming the intent when the call ends inside the second grace,
     `outcome_unknown` at the next start otherwise. No change to the
     gate; the ADR states both endings. Right cut for this slice: the
     record of an ambiguous write is one question for a timeout and for
     a cut, and belongs to one decision, not to the shutdown.
  2. The gate records a cut or timed-out write as `unknown: …` (it reads
     `context.Cause`), the page marks it like `outcome_unknown`. The
     more truthful record and, in my judgement, the best architecture
     in the end — but a change of the gate's result vocabulary, the
     page and `audit verify`: its own slice and ADR.
  3. The literal reading: the gate appends no outcome after a cut, so
     every cut write is closed at the next start. Not recommended: it
     throws away what the gate knows (`unconfirmed`, a take-back) and
     leaves the log without a record until a start that may not come.
- **D-B. Fold in the `Listen` low** (§4): yes (recommended) / own slice /
  accept as low.
- **D-C. ADR:** a new, short ADR 0015 "A stop ends the tool calls it
  cuts", 0014 marked "amended by 0015" (recommended: 0014 is accepted,
  the repository's pattern is 0013 → 0014, and the slice reverses one of
  0014's Consequences and adds the facts of §1.2) / an edit of 0014's
  Consequences only.
- **D-D. Version:** `0.53.0-dev` (recommended: a new behaviour by
  `CLAUDE.md`'s rule — a call running at a stop now ends with an error
  and a record, where it ran on) / `0.52.1-dev` as a fix.

## 6. Docs, CHANGELOG, version

- ADR 0015 (D-C): Context = §1, Decision = D1–D5, Consequences = the two
  endings of a cut write, the take-back that can start at the cut, the
  message that stays for a call ignoring its context, `ErrStopped`;
  the three-question section (§7); Unverified (§8). `docs/adr/README.md`
  index; 0014's Consequences line `:171-174` points to 0015.
- `CHANGELOG.md` `[Unreleased]` → Changed: a tool call still running when
  a stop closes the connections is ended; its record is written before
  the server returns. Fixed (with §4): a public address that cannot be
  listened on no longer lets the sidebar listener accept first.
- `config.yaml:8` per D-D. `docs/audit-log.md`: one sentence where
  `outcome_unknown` is explained — a stop is a second way to it, and a
  write cut at a stop is usually closed with `error:` instead. No other
  page under `docs/` names the shutdown (I: not grepped; the implementer
  greps `grace` and `shutdown`).
- `CLAUDE.md`: no change (no new package, no new invariant).
- Who builds: `cmd/ha-airlock` is the composition root and
  `internal/mcpserver` hands calls to the gate — the coordinating
  session, not an `impl` agent; `guard` may build G7–G10 from §3.
- Measurement on the test instance (`172.18.4.36`): stop the App during
  a held call and read `audit.jsonl`. Needs a call that reliably runs
  longer than 4 s; none is known: not performable until one is named.

## 7. Better than others, better than before, the right cut

**Better than the comparison targets.** ha-mcp was not read for this
slice: unverified. The SDK itself offers only request-bound cancellation
for the newest protocol (§2 D5); the stop-bound merge works for every
protocol version and does not hand the cut to the client.

**Better than before.** Before, a tool call outlived both graces by up
to the tool timeout; the server logged it and released the data
directory's lock beside it, and a write in it lost its outcome although
the gate could have written one. After, every call that honours its
context ends inside the second grace with its record, the lock is
released with no handler running, and what still outlives is the
bounded, named tail of §1.2.

**The right cut.** The stop belongs to the composition root, which owns
the listeners and the lock; the merge belongs to `mcpserver`, the only
package that sees the SDK's detached context; the gate is not touched
and does not learn why its context ended. One context, one cancel, one
bite line in each package.

**Is it the best architecture?** For the decided scope, yes. The best
record for an ambiguous write is D-A option 2; it is kept out because
it is a decision about the audit vocabulary, not about the shutdown.

## 8. Unverified

- That a context-honouring call outlives the cut today (I from §1.1;
  G7's red-first run measures it).
- That the gate finishes a cut R1 write inside 4 s (G8 measures it); the
  R2 tail's real durations.
- `audit.Append` on a cancelled context, and on a closed log.
- `notifications/cancelled` in stateless mode (§1.1).
- Whether `launch` can set `hacoretest`'s responder (G8's variant); the
  R1 tool's name for G8.
- That no page under `docs/` besides `audit-log.md` describes the stop.
- The Supervisor's stop timeout is taken from the comment at
  `serve.go:53-57`, not re-read.

## 9. Owner's decisions (2026-12-06, wizard)

All as recommended: **D-A 1** (the gate stays as it is; ADR 0015 states
both endings of a cut write; an `unknown:` vocabulary is a later slice
with its own ADR), **D-B yes** (the `Listen` low is folded in: every
listener is opened before any is served, guard G10), **D-C** new ADR
0015 amending 0014, **D-D** `0.53.0-dev`.

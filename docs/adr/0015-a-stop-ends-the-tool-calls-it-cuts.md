# ADR 0015 — A stop ends the tool calls it cuts

Status: accepted, 2026-12-06; amended by ADR 0056 (a second context ends
the held calls when a stop begins, and the request context carries what a held
call needs of its request). Amends ADR 0014: its consequence that an
MCP tool call outlives both graces of a stop is reversed for every call
that honours its context. The owner decided the follow-up on 2026-12-06
(`notes/data-dir-lock-plan.md`, section 8) and the four points of the
build plan the same day, all as recommended
(`notes/tool-call-cut-plan.md`, section 9). The facts below were read by
Fable at `70e3580` (`notes/tool-call-cut-plan.md`, section 1); SDK lines
are `github.com/modelcontextprotocol/go-sdk` v1.9.0 under `vendor/`,
shortened to `sdk/`. No Home Assistant fact is used.

## Context

ADR 0014 made `serve` return only once no handler runs, because its
caller then releases the data directory's lock. A stop lets the requests
in flight finish for one grace, closes every connection, cancels the
requests' context and waits one grace more. An MCP tool call was not
ended by that cancel:

- `mcpserver.Handler` runs the SDK stateless. Per POST the SDK makes a
  session with the request's context (`sdk/mcp/streamable.go:460`), and
  that context becomes the root of a jsonrpc2 connection
  (`sdk/mcp/transport.go:224`). Unless the transport asks for
  propagation, the connection wraps it in `notDone`
  (`sdk/internal/jsonrpc2/conn.go:231-233`), whose `Done` is nil
  (`:845-853`): values pass, cancellation does not. Each request's
  context derives from that root (`:598`).
- Propagation is on only for the protocol of 2026-07-28 and later
  (`sdk/mcp/streamable.go:227-235`, `:458`). So for every client of
  today a tool handler's context does not end with its HTTP request, its
  connection or the server's request context.
- The HTTP handler still waits for the call: when its request ends, the
  transport's `ServeHTTP` returns (`sdk/mcp/streamable.go:1429-1435`,
  `:1946`), the handler's deferred close of the session runs (`:466`),
  and `Connection.Close` waits for the requests in flight
  (`sdk/internal/jsonrpc2/conn.go:527-541`). A stop therefore logged
  such a call as outliving the second grace and released the lock beside
  it, while the call ran on until the tool timeout (30 s). For a call
  that honours its context this was inferred from those lines and is now
  measured: with the merge of decision 3 removed, the guard G7 below
  sees such a call logged as outliving the cut.

What a write does when its context ends mid-call
(`notes/tool-call-cut-plan.md`, section 1.2): the gate announces a
write on the call's own context (`internal/gate/gate.go:288-295`,
`:374-378`, `:1057-1060`), and the audit log refuses an entry on a
context that has ended (`internal/audit/audit.go:304-308`): a cut
before the intent records `not announced`, and nothing is sent. The gate
appends the call's record, for a write the outcome naming its intent, on
a context detached from the call (`internal/gate/gate.go:260-267`), and
`hacore` closes its socket when the call's context ends
(`internal/hacore/conn.go:203-209`). A cut R1 write that honours its
context returns an error, and the gate records `error: …` as its
outcome. An R2 change has a detached tail: a read-back after an
unconfirmed `Apply` on a fresh 30 s timeout
(`internal/gate/gate.go:1145`), and, when a creation's registry entry
cannot be read back, a take-back with its own intent
(`:1116-1118`, `:1161-1163`, `:1199-1218`). An append after the audit
log was closed fails at the write, and the log takes no more entries
(`internal/audit/audit.go:351-352`).

## Decision

1. **One cut, one context, owned by the composition root.** `newApp`
   makes the requests' context (`app.requests`, `app.cut`), detached
   from the serve context so that a stop lets requests finish. It is the
   base context of every HTTP request and the stop context of the MCP
   server. `shutdown` calls `cut` after it has closed the connections;
   `(*app).close` calls it too. A second, separate stop context would be
   cancelled on the same line for the same reason: two names for one
   event, and a place where a later edit ends one and not the other.
2. **It reaches `mcpserver` as a constructor argument.**
   `mcpserver.New(stop, g, tools, version)`; a nil `stop` is an error,
   so a server whose calls nothing can end does not start. No value is
   carried in the request context and no package-level state is kept.
3. **It is merged in `callGate`,** the one place a call goes to the
   gate, for a declared tool and for an undeclared one: the call's
   context gets a cancel with cause `mcpserver.ErrStopped` that
   `context.AfterFunc(stop, …)` fires. The context's values, the SDK's
   own cancellation and the gate's timeout are unchanged. No goroutine
   waits for the stop: `AfterFunc` runs the cancel on a goroutine of its
   own only when the stop ends, and the registration is released when
   the call returns. The gate is not changed and does not read the
   cause.
4. **Order of a stop** (unchanged in shape): graceful shutdown for one
   grace, in which tool calls are not cancelled and may finish; when
   requests still run after it, every server is closed; then `cut`;
   then the in-flight wait for one grace more. `cut` after `Close`, so that a cut call's error answer has
   no connection to go out on: the client sees a dropped connection,
   never a tool error that reads like Home Assistant's answer.
5. **Not taken:** `StreamableHTTPOptions.PropagateRequestCancellation`.
   It applies to the protocol of 2026-07-28 and later only, and it ties
   a call to its client's connection: an untrusted client could end a
   write at will by dropping the connection and make its outcome
   ambiguous. Named here so that an SDK bump does not rediscover it.
6. **Every listener is opened before any is served.** When the second
   `Listen` failed, the first server was already accepting; it was closed
   and `serve` returned without waiting for a handler it might have
   started. Now a failed `Listen` closes the listeners already opened,
   no server has run, and nothing needs to be waited for.
7. *Amended 2026-12-31:* **a request has 30 seconds to arrive**, on both
   listeners (`readTimeout`). Without that limit a request whose body never
   came kept its handler for as long as its sender liked, and a stop waited for
   it. The limit covers headers and body and nothing after them: `net/http`
   (Go 1.27.5, `server.go`, `startBackgroundRead`) takes the deadline off the
   connection once the body is read, so it ends neither a call held for the
   owner (ADR 0056) nor one that runs. There is no limit on writing an answer: it
   would count the hold and the call. The sidebar's listener closes the
   connection of a peer that is not the Supervisor as it accepts it, before
   anything is read; the handler still looks at the peer (`peers.go`).

## Guards

All in `cmd/ha-airlock` through the real `run`, `newApp` and `serve`,
except G9.

- `TestAToolCallIsEndedAtTheCut` (G7, replaces
  `TestAToolCallThatOutlivesTheCutIsLogged`): a tool handler that
  honours its context ends at the cut, nothing is logged as outliving,
  and its call is in the audit log with `error:`; a handler that ignores
  its context is still logged (the negative control). Bite lines: the
  `AfterFunc` line in `callGate`, `a.cut()` in `shutdown`.
- `TestAWriteCutAtTheStopHasItsOutcome` (G8): an R1 write cut at the
  stop has an outcome naming its intent; one that ignores its context is
  left open and closed as `outcome_unknown` at the next start. The
  second case is a first crossing of the `CloseLeftOpen` seam through a
  stop, guarded since ADR 0012, not a new guard.
- `TestMCPServerWithoutAStopContextIsNotBuilt` (G9,
  `internal/mcpserver`): bite line the nil check.
- `TestAListenerThatCannotBeOpenedStartsNoServer` (G10): the first
  listener never accepts and is closed when the second cannot be opened.

Not guarded: the R2 tail at the cut (a take-back started by it). It is
existing behaviour reached by a new trigger; a deterministic test needs
a stand-in that answers `Apply` and then holds the read-back.

## Consequences

- A write cut at a stop before its intent was recorded is not made and
  ends `not announced`. One cut after it has two endings, both already
  designed: the gate finishes inside the second grace, and the outcome is on record
  (`error: …`, `unconfirmed: …`, or a take-back's pair); or the gate's
  detached tail, or a handler that ignores its context, outlives the
  second grace, the intent stays open and is closed as `outcome_unknown`
  at the next start (ADR 0012). The record of a cut write is the record
  of a timed-out one; a vocabulary that marks both as unknown is a later
  decision with its own ADR.
- A cut R2 creation whose registry entry cannot be read back is taken
  back: the stop can start a second write to Home Assistant, with its
  own intent.
- The message `a request outlived its closed connection` stays, for what
  ignores its context or sits in the gate's detached tail.
- `mcpserver.ErrStopped` is the cause of a cut call's context; nothing
  reads it yet.
- A public address that cannot be listened on no longer lets the
  sidebar's listener accept first.

## Better than others, better than before, the right cut

**Better than the comparison targets.** ha-mcp was not read for this
ADR: unverified. The SDK itself offers only request-bound cancellation,
for the newest protocol; the stop-bound merge works for every protocol
version and does not hand the cut to the client.

**Better than before.** Before, a tool call outlived both graces by up
to the tool timeout; the server logged it and released the data
directory's lock beside it, and a write in it lost its outcome although
the gate could have written one. After, every call that honours its
context ends inside the second grace with its record, the lock is
released with no handler running, and what still outlives is the
bounded, named tail above.

**The right cut.** The stop belongs to the composition root, which owns
the listeners and the lock; the merge belongs to `mcpserver`, the only
package that sees the SDK's detached context; the gate is not touched
and does not learn why its context ended. One context, one cancel, one
bite line in each package.

**Is it the best architecture?** For the decided scope, yes. The best
record for an ambiguous write is one the gate marks as unknown itself
(`notes/tool-call-cut-plan.md`, D-A option 2); it is kept out because it
is a decision about the audit vocabulary, not about the shutdown.

## Unverified

- That the gate finishes a cut R1 write inside the second grace on a
  real Home Assistant; G8 measures it against the stand-in. The R2
  tail's real durations.
- Whether a peer's `notifications/cancelled` can reach a call in
  stateless mode, where every POST has its own session.
- The Supervisor's stop timeout, taken from the comment beside the grace
  in `cmd/ha-airlock/serve.go`, not re-read.
- That a request on a slow line fits into the 30 seconds: 1 MiB then needs
  35 KB a second. Chosen, not measured.
- A measurement on the test instance needs a call that reliably runs
  longer than the first grace; none is known: not performable until one
  is named.

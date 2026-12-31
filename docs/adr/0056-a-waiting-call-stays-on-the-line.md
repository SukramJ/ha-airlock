# ADR 0056 — A waiting call stays on the line

- **Status:** accepted, 2026-12-29 (owner decision)
- **Amends:** ADR 0005 ("A call that needs approval is parked and answered
  at once"; "Blocking until the decision … was rejected by the owner because
  the clients' time limits for a tool call are unmeasured"), ADR 0015
  (decision 1: one context for a stop; decision 2: no value in the request
  context)
- **First of two:** the second is the work session (ADR 0057)

## Context

A call that waited for the owner was answered at once with `NOT RUN YET`.
The owner approved on the page, went back to the application and said so, and
the application repeated the call within two minutes. Each approval cost one
click, two changes of window and one message in the chat.

ADR 0005 rejected holding the call because no client's time limit was
measured. Measured on 2026-12-29 with a stand-in MCP server whose tool
answers after a given time: Claude Code 2.1.358 takes an answer after 45 s
and leaves after 60 s. 60 s is also the default of the TypeScript SDK
(`DEFAULT_REQUEST_TIMEOUT_MSEC = 60000`, `@modelcontextprotocol/sdk` 1.32.3).

## Decision

1. **A waiting call is held for up to 45 seconds** (`holdFor`,
   `cmd/ha-airlock/serve.go`). What is left of a client's 60 s is for the call
   to run after the approval. It is parked, recorded and shown to the owner
   first, exactly as before.
2. **After the decision the server makes the call again, as the client
   would.** The access token is verified anew and the gate decides the call
   from the start (`held`, `internal/mcpserver`). The gate itself does not
   know of the hold: a kill switch, a tightened rule, a revoked client or a
   changed object stops the call as it stops a repetition, and the audit log
   has the two records it has always had.
3. **Without a decision in that time the answer is the old one.** The request
   waits on, and the repetition finds the approval.
4. **Nothing runs that nobody listens to.** Where the client is gone, the
   hold ends and an approval is left for the repetition. The SDK's context
   does not end with the request (ADR 0015), so the hold watches the HTTP
   request's own. Only the hold is tied to the connection, never a call that
   runs: ADR 0015, decision 5 stands.
5. **One call waits for a request: the newest.** The same call made again
   takes the wait over, and the older one is answered as waiting. A decision
   is told to one call.
6. **A stop ends every hold first.** A held call runs nothing that would need
   the grace. Its context (`app.serving`) ends when the stop begins, the one
   of ADR 0015 only when the grace is over: two events, so two contexts.

7. *Amended 2026-12-31:* **A halt and the end of a client's access take back
   what waits and what is approved and not yet used** (`WithdrawAll`,
   `WithdrawClient`, `internal/approval`): of every client for the kill
   switch, of that client for a revocation. Before, an approval given before
   a halt was used by the first repetition after the release. Each is
   recorded as `action_withdrawn` with the reason, beside `action_expired`.
   The call on the line is made again as in decision 2 and answered as
   halted; one whose access was revoked is answered that its access has
   ended. The switch is on and the grant is gone before the store is asked,
   and a call that parks its request later looks at both again
   (`Gate.shut`), so none is left between the two. What was denied stays
   denied. The notice in Home Assistant goes with the next sweep, within
   20 seconds.
8. *Amended 2026-12-31:* **What waits can be decided on record.** A request
   whose arguments, encoded, exceed 512 KiB is not parked (`too_large`): the
   record of its decision would not fit the log. The decision's `result`, the
   sentence the owner was shown, is redacted as the arguments are, and cut.

What an approval is does not change: given on the page by an administrator,
bound to client, tool, arguments and the state shown, used up by one call,
usable for two minutes.

## Limits

- **A proxy or a client with a shorter limit** ends the connection first. The
  call then stays parked, as in decision 4, where the proxy closes its side
  too; a proxy that keeps it open hides that the client left, and an approved
  call then runs without its answer being read. It is the call the owner
  approved, once, and it is on record.
- **A client that gives up without closing its connection** is the same case.
  Claude Code closes it (measured).
- **A client at its limit of calls** gets the approved call refused, because
  the second pass counts as the repetition did. The approval stays.
- **A client that calls serially** makes no other call while one is held.
- **An approval in the last moment** can leave less time to run than the call
  takes. The call then ends on record, with its answer lost.

## Better than others, better than before, the right cut

**Better than the comparison targets?** ADR 0005 states what they offer: no
approval in another channel. That was not read again.

**Better than before?** One click instead of a click, two changes of window
and a message. No check is left out: the call goes through the whole chain
after the approval, as it did.

**Is the cut right?** The transport holds, the store tells, the gate decides.
A hold inside the gate would have needed a second way through its checks.

## Guards

`cmd/ha-airlock`, through the composition root:
`TestServedHeldCallIsAnsweredWhenTheOwnerDecides`,
`TestServedHeldCallIsDecidedAfreshAfterTheApproval`,
`TestServedHeldCallIsAnsweredAsWaitingWhenItsTimeIsUp`,
`TestServedHeldCallOfAClientThatLeftDoesNotRun`,
`TestServedHeldCallMadeAgainRunsOnce`, `TestAStopEndsTheHeldCalls`;
`internal/approval`: `TestADecisionIsToldToOneCall`. Each was seen to fail
with its line removed. For decisions 7 and 8:
`TestServedApprovalDoesNotOutliveAHalt`,
`TestACallParkedAfterAHaltOrTheEndOfItsAccessDoesNotWait` (`internal/gate`),
`TestWhatWaitsAndWhatIsApprovedCanBeWithdrawn`,
`TestADecisionsRecordIsRedactedAndBounded` and
`TestArgumentsTooLargeForARecordAreNotParked` (`internal/approval`).

## Measured

On the test instance, 2026-12-29, Core 2026.12.3, adb28de by ADR 0043 against
0.116.0, a helper created by a client of the local profile:

- **0.116.0** answers `NOT RUN YET` after 0.03 s.
- **The build:** approved after 6 s, the call answered with the created helper
  0.08 s after the approval. Denied, it was answered at once. Undecided, it was
  answered as waiting after 45.06 s.
- The client gone after 4 s and the call approved after 7 s: nothing written.
- The App restarted during a hold: the call was answered as waiting at once.

## Unverified

- Other clients' limits: Claude Desktop, claude.ai and other applications.
- The hold through the owner's reverse proxy.

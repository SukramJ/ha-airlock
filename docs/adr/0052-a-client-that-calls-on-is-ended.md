# ADR 0052 — A client that calls on after its allowance is ended

- **Status:** accepted, 2026-12-23
- **Amends:** nothing; it states what the limit of calls per minute is for
- **Plan:** `notes/seam-hunt-state-plan.md`, section 7

## Context

Every tool call is on record, refusals included, and the audit log has no
rotation. An approved client has an allowance of calls per minute, so that
it cannot fill the log faster. But a call refused because the allowance was
spent was recorded and cost nothing, and a call refused while the kill
switch was engaged did not count at all. A client in a loop, or whoever
holds a stolen token, could fill the host's disk. A log that cannot be
written refuses every call of every client.

## Decision

1. **Every call counts**, those of a halted server too.
2. **Refusals have an allowance of their own**, as many again per minute as
   the profile has calls.
3. **A client that spends both is ended**: every approval of its client id,
   each with a `grant_revoked` record that says why. Its token is refused by
   the transport from then on, as a stranger's is, without a record.
4. **A gate that cannot end a client refuses every call**, as one without
   rules does.

The refusal says to wait a minute and that a client which keeps calling is
disconnected; the last one says that an administrator has to approve it
again.

## Alternatives

- **One record with a count for many refusals**: changes "every call is on
  record" and the log's released format, and neither is taken back easily.
- **Refuse before the gate, without a record**: the same, hidden.
- **State the limit and leave it**: a client the owner approved for reading
  could stop the server.

## The three questions

- **Better than the comparison targets?** ha-mcp was not read for this:
  unverified.
- **Better than before?** The log grows by at most twice the allowance per
  minute and client.
- **The right cut?** The gate counts, `internal/oauth` ends; neither knows
  the other but through one function the composition root attaches.

## Measured

Not yet, on a Home Assistant.

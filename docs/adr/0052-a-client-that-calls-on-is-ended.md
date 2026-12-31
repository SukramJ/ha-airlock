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
   *Amended 2026-12-31:* so does every request for a list of what the server
   offers (`tools/list` and the like), against the same allowance: its answer is
   the whole catalogue. A list leaves no record, granted or refused; a client
   ended by its lists has the record of 3. One request to the MCP endpoint
   carries one message of at most 1 MiB. A JSON-RPC batch is refused in every
   protocol version, because its messages would run on one check of the token;
   the SDK by itself refuses one from protocol 2025-06-18 on
   (`mcp/streamable.go:1615`, v1.9.1).
2. **Refusals have an allowance of their own**, as many again per minute as
   the profile has calls.
3. **A client that spends both is ended**: every approval of its client id,
   each with a `grant_revoked` record that says why. Its token is refused by
   the transport from then on, as a stranger's is, without a record. What
   an administrator approved and the client has not collected yet ends too.
4. **A call's own record holds at most 16 KiB of its arguments**, then their
   size and hash (`omitted_bytes`, `sha256`), and none beyond the allowance.
   They stand whole on a write's intent and on the records of an approval
   that was asked for, of which few can wait at a time.
   *Amended 2026-12-31:* nothing else in a refused call's record grows with
   what the client sent. The bounds are held in one place, before the record is
   appended (`internal/gate/record.go`), and measured on the encoded form, where
   one character can take six bytes: 128 bytes for the name of a tool that does
   not exist and 512 for the client's id, then their size and hash; 4 KiB for
   the result of a call that announced no write. A field's name is quoted with
   its first 64 bytes. The authorization server takes no client id longer than
   512 bytes.
5. **A gate that cannot end a client refuses every call**, as one without
   rules does.

The refusal says to wait a minute and that a client which keeps calling is
disconnected; the last one says that an administrator has to approve it
again. That holds for every device that uses the same client id.

## Limits

- The log still grows with use: per client and minute at most as many
  records as the allowance and the refusals have together, refilled both,
  each of a bounded size, and a second one for a write. The owner removes
  what is old; nothing rotates it.
- Calls whose token was checked before the client was ended are still
  recorded, a short line each.

## Alternatives

- **One record with a count for many refusals**: changes "every call is on
  record" and the log's released format, and neither is taken back easily.
- **Refuse before the gate, without a record**: the same, hidden.
- **State the limit and leave it**: a client the owner approved for reading
  could stop the server.

## The three questions

- **Better than the comparison targets?** ha-mcp was not read for this:
  unverified.
- **Better than before?** A client could add 4 MiB with every refusal, and
  as many refusals as it could send. Now a refusal is short and a client that
  goes on is ended.
- **The right cut?** The gate counts, `internal/oauth` ends; neither knows
  the other but through one function the composition root attaches.

## Measured

Test instance, Core 2026.12.3, 2026-12-23: an unreleased build of the tree
that became 0.113.0 (ADR 0043), against 0.112.3 on the same objects.

- **75 calls at once by a client of the remote profile.** 0.112.3 answered
  all 75, 51 of them refused for the limit. The
  build answered 30, refused 30, ended the client with the 61st and turned
  the other 14 away at the transport, without a record. Both approvals of
  the client id ended, the local one too, each on record.
- The records beyond the allowance hold no arguments.

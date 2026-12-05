# ADR 0012 — A write is announced to the audit log before it is made; an announcement without an outcome is a finding

Status: accepted, 2026-12-05. Out A of the journal's lows
(`notes/journal-lows-plan.md`, "Out A" and section 7, slice 2). The owner
decided its scope on 2026-12-04 (every act that writes, R1 included) and
its eleven points on 2026-12-05, all as recommended
(`notes/adr0012-fact-note.md`, section 3). The facts of this repository
were read by Fable at `a75db9a`; line numbers below are of that commit.

## Context

The security invariant "audit for every call" (`CLAUDE.md`) holds today
only if the process survives the call. Every act that writes appends its
one audit record *after* the write:

- **An action (R1)** is sent by the tool's handler
  (`internal/gate/gate.go:324`); the call's record is appended at `:264`.
  A process that dies between the two leaves an action that ran with no
  record. An append that fails withholds the result of an action that is
  done (`:265`).
- **A configuration change (R2)** is recorded in the journal (`:990`),
  applied (`:1000`) and settled (`:1040`), then audited (`:264`). A death
  after `:990` leaves the change in the journal only.
- **A take-back** — the server removing an object it has just created
  because Home Assistant gave it a deleted entity's registry entry back,
  or because that entry could not be read back (`:1127-1141`;
  `undoCreation`, `:1145`) — sends at
  `:1178` and marks the journal at `:1157`. It has no record of its own;
  it is a line of the call's result (`:1160`).
- **An undo** applies (`:1260`), marks (`:1274`), then appends (`:1281`).
- **A forget** changes the journal (`internal/gate/forget.go:79`), then
  appends (`:84`); it sends nothing to Home Assistant (`:70`).

In each case a write can exist without a trace, and the log cannot say
so. The sequence number that would let two records name each other
exists — `Seq` is the line's number from 1 (`internal/audit/audit.go:86`,
`:151`), checked against its position (`:562`) and returned in the
receipt (`:179`) — but every gate caller discards the receipt.

Other parts of the server already record first: the rule store
(`internal/rulestore/rulestore.go:379` before `:382`, a mismatch found at
start, `:171`), an administrator's decision on an approval
(`internal/approval/approval.go:344` before `:347`), a client's approval
(`internal/oauth/store.go:259`), the release of the kill switch
(`internal/halt/halt.go:74`) and the watch (`internal/watch/watch.go:471`,
`internal/watch/opened.go:143`). This ADR makes the gate's writes follow
them.

The log has no record of a server start, so from the file alone an
announcement whose outcome is still coming cannot be told from one whose
process died. The decision below extends the log until it carries that.

## Decision

1. **Every act that writes gets two records: an intent, then an
   outcome.** The acts are an action (R1), a configuration change (R2),
   a take-back, an undo and a forget. The intent is appended before
   anything is sent to Home Assistant or marked in the journal; **if that
   append fails, nothing is sent and nothing is marked.** The outcome is
   appended after, and names the intent by its sequence number.

2. **A tool writes when its tier is above R0.** That is already declared
   and guarded (a tool above R0 states its action,
   `TestToolAboveR0ThatDoesNotStateItsActionIsRefused`); no second
   property is introduced that could disagree with the tier.

3. **A read keeps its one record.** It changes nothing, so it has
   nothing to announce.

4. **The intent comes after every decision and every wait, immediately
   before the first send or mark.** A refusal, a call left waiting for
   approval, and an undo or forget refused after reading Home Assistant,
   before anything is sent or marked (`change_not_undone`,
   `change_not_forgotten`), stay one record: nothing was written. A
   forget whose journal step fails after its intent
   (`internal/gate/forget.go:79-82`) ends with the outcome
   `change_not_forgotten` naming it. An approved action whose intent cannot be
   appended does not run; its approval is spent
   (`internal/approval/approval.go:258`) — the failure goes toward doing
   nothing.

5. **What each record carries.** Both are ordinary lines of the chain;
   the event names are unchanged. New fields, all left out when empty:
   - the intent: `phase: "intent"`, with the arguments (redacted, as
     today), the client, the tool, the decision, the rules that decided
     and their hash, the approver;
   - the outcome: `intent: <seq>`, the same identifying fields *without*
     the arguments, the result and the duration.
   Every record is readable on its own, because the log's filters and
   counts work per record (`internal/audit/audit.go:373`); the arguments,
   up to 4 MB (`:42`), are stated once.

6. **A take-back is its own pair,** nested in the call's: it is a second
   write to Home Assistant. If its intent cannot be appended, nothing is
   sent and the call reports the object as not taken back, as it does
   today when the take-back fails (`internal/gate/gate.go:1145-1155`).

7. **The order with the journal is intent, send, mark, outcome.** The
   journal's mark may precede the outcome: the intent is on record, and
   the outcome states what the mark did.

8. **The journal and the log name each other.** A change in the journal
   stores the sequence number of its intent; the outcome names the
   change, as today.

9. **An intent without an outcome is a finding, not a broken chain.**
   - At start, before it serves, the server appends for every intent
     without an outcome a record `outcome_unknown` that names it. This
     is the record that lets the file say "this process did not finish".
   - `audit verify` reports the intents closed as unknown and the intents
     still open, each by its sequence number, and exits with a status of
     its own, distinct from success and from a broken chain (today 0, 1,
     2: `cmd/ha-airlock/main.go:81-83`).
   - The page's audit view warns beside the chain's state and marks those
     rows.
   - An open intent never makes the log unreadable: `Open` refuses a
     broken log (`internal/audit/audit.go:128-131`), and a crash must not
     stop the server. What *does* break the chain: an outcome naming a
     record that is not an intent, a later record, or an intent already
     closed.

10. **Records written before this ADR stay valid,** read as "recorded
    after the act". Pairing is checked only where `phase` or `intent`
    occurs; no format version, no marker record.

11. **Provisioning joins in a later step:** the intent before the App's
    user is created in Home Assistant (`internal/provision/provision.go:119`;
    recorded after today, `:93`). Named exceptions, each kept effect-first
    or unannounced because the effect is the safe direction or is the
    server's own: the server's notifications
    (`internal/provision/provision.go:242`, `cmd/ha-airlock/serve.go:117`),
    engaging the kill switch (`internal/halt/halt.go:66-67`), revoking a
    grant (`internal/oauth/store.go:439`) and an approval's expiry
    (`internal/approval/approval.go:373`).

### Guards

Each is built with the code it protects, red first, with its bite line.

- **The log pairs.** An open intent is reported and the log still
  opens; an outcome naming a non-intent breaks the chain. Bite: the
  pairing branch of the log's walk.
- **No write without its intent.** At the gate, with a log that refuses
  the append (the pattern of `failingLog`,
  `internal/gate/gate_test.go:691-703`): an action sends no service call;
  a change leaves the journal empty and sends nothing; an undo and a
  forget leave the journal unmarked. Bite: each intent append. Through
  the composition root: a served writing call leaves its intent before
  its outcome in the file.
- **The outcome names its intent.** The outcome's `intent` equals the
  intent's sequence number, and the journal's change carries it. Bite:
  the line that sets it.
- **A start closes what was left open.** A log ending in an intent, the
  server started on it: one `outcome_unknown` naming it, before the first
  call is served. Bite: the closing step at start.

## Consequences

- A writing call costs two appends instead of one; a read is unchanged.
- The tests that count a writing call's records change (from one to two
  per write); those for reads and refusals do not.
- `audit verify` gets a fourth exit status; a script that treats any
  non-zero status as a broken chain must read it.
- The page's audit view and its JSON interface show the pairing and the
  open intents.
- Order of building: the log (fields, pairing, verify, the closing record
  at start); the gate's action, change and take-back; undo and forget;
  the page; provisioning.

## Better than others, better than before, the right cut

**Better than the comparison targets.** ha-mcp keeps no audit log that
was found: in its 9.2.0 package there are logger lines only (for example
`tools/tools_code.py:806`, `policy/middleware.py:656`); grepped for
`audit`, `jsonl`, `usage_log`. Read from the published package, not the
source checkout: unverified beyond that grep.

**Better than before.** Before, "audit for every call" held only for a
process that survived the call. After, a write without a record cannot
happen, and a write whose outcome is unknown is visible in the log, in
`verify` and on the page.

**The right cut.** The pairing is the log's structure and is checked
where the chain is, in `internal/audit`; when a write is announced is the
gate's decision. The form is the one the rule store and the approvals
already follow, now for every write.

**Is it the best architecture?** Yes for the gap it closes: the order is
the only one under which no write escapes the log, and the closing record
at start is the smallest extension that makes "did not finish" a fact of
the file instead of a guess from the clock. It leaves open what an
`outcome_unknown` write *did*: the log can say that it is unknown, not
resolve it; the journal's undo check reads Home Assistant for a change,
nothing does for an action.

## Unverified

- ha-mcp read from its published package and grepped only.
- That exactly the tools above R0 write: one declaration read
  (`internal/catalog/control.go:323`), not the constructors.
- That no record of a server start exists: one grep.

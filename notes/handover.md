# Hand-over

The state a fresh session starts from. Rewritten at each hand-over, never
appended to; the history is in git.

## 2026-11-29 — step 5 measured on the instance (0.12.0-dev)

**State.** Steps 1–5 of ADR 0007 are built and step 5 is measured on the
instance (ADR 0007 *Measured*): lists lack a denied entity and area,
`states_get` lists them under `missing`, `logbook_events` is refused,
the records say `filtered`; the negative control (denying rules
disabled) brings everything back. 4 entities with a state have no
registry entry. The owner's rule set is now `allow-read-all` plus the
two disabled `measure-*` rules: control, diagnose and configure are
denied until the owner adds rules for them.

**Found while measuring.**

- The sidebar page still says "This version does not decide tool calls
  by them yet: the policy still does" (`internal/oauth/consent.go:636`).
  Stale since step 3.
- The page does not show `omitted`; only the decision `filtered`.
- With no rule allowing read, a list call was not refused (fixed in
  0.13.0-dev, below): it returned an empty list with the decision `filtered` (audit #89–92). The owner
  decided (2026-11-29, recommended option): a list call is refused
  (`deny`) when no enabled rule allows read for the caller; with such
  a rule it is filtered as now. The test is over the rules only, never
  over data, so it reveals nothing.

**Next steps, in order.**

1. The gate slice "a list call without an allowing read rule is
   refused" (`notes/adr0007-list-refusal-plan.md`) is built, 0.13.0-dev;
   not yet measured on the instance (with the owner's rule set as it is,
   `allow-read-all` keeps lists running: the measurement needs it
   disabled for a moment). Then step 6, planned with the frontend read and the owner's decisions
   (`notes/adr0007-step6-plan.md`), slice 1 (JSON interface; the stale
   sentence and `omitted` go with it). Before slice 2: a Fable read of
   the same-origin limit the plan records under *Inferred*.
2. Owner to judge: the reworded ADR 0007 bullet "For a write, the
   decision is not taken from a cache"; whether each tool_call record
   carries the rules hash.
3. Later: decide the members of groups / switch_as_x / template
   entities instead of refusing them (ADR 0007 amendment, Fable read of
   Core first).

**This machine.** The lint tools are in `$(go env GOPATH)/bin`, which is
not on `PATH`; `export PATH="$(go env GOPATH)/bin:$PATH"` before `make ci`.

**Other open points.** ADR 0006 *Unverified*: undo of a deletion and a
refused undo on a running system; the state of an
`input_text` in the password mode is still readable through the
state-reading tools. Not built: the sidebar page showing the rules in
force; `remote` profile redaction; audit log rotation; repair of a torn
audit line; moving the sidebar page out of `internal/oauth`. The owner:
revoke the two tokens pasted in chat (2026-11-15 and 2026-11-29; not
confirmed).

**How to work with the instance.** Writes need the owner's approval and a
target the owner names (`CLAUDE.md`). A parked call waits five minutes; the
owner sees messages only after a turn ends, so: park the call, end the
turn, the owner approves and answers, repeat within two minutes. The
tools reach the server through `claude mcp` (`ha-airlock` at
`https://airlock.toonlan.de/mcp`). Reads beside ha-airlock use an admin
token kept outside the repository, on the machine of the earlier sessions
(Core at `172.18.4.22:8123`; the App log through Core's proxy
`/api/hassio/addons/816cd011_ha_airlock/logs`). **On another machine
that token is not there**: the owner provides one, kept outside the
repository.

**Lessons.**

- The rules page replaces the whole set: give the owner the full file,
  `{"version": 1, "rules": [...]}`, never a fragment. A rule's selector
  lists must all match, so one denial per kind of subject.
- A list without a rule allowing read is refused (`deny`, "no rule
  allows it"); an empty list means everything is denied or nothing is
  there. A refused read during a measurement means "check the rule set"
  first.
- After a reconnect the MCP client knows a new catalogue only through
  `/mcp` → Reconnect; a server added mid-session needs a new session.
- Read the tool list as the check that the App runs the merged code;
  the version string does not change between merges.

- Check the instance before trusting a reported action: the first "Undo
  pressed" had not reached it; the App log (a refused undo logs `WARN
  undo`) and a registry read told the difference.
- A bite script that replaces a line can leave a variable unused and fail
  to compile; read the output, a "RED" without a test message is not a
  bite.
- In zsh a `$LIST` does not split into words in a `for` loop; use an
  explicit list or an array.
- Check `make ci`'s exit status directly; `gofumpt -w` before the gate.
- A bite that removes a line can fail to compile; replace it with a
  compiling negation (`[:0]`, `&& false`) and read the test message.
- A green guard written test-first can still have a hole the hunt
  finds: Go decodes a JSON key into a struct field whatever its case, so
  a gate that reads an argument by its exact key can disagree with the
  tool that decoded it.
- PRs go out with auto-merge (`gh pr merge --auto --squash`) and are
  watched until merged (owner, 2026-11-29).
- Core's type hints are not checked when it runs: an integration can
  put a number where Core declares a string. Decode a whole registry list
  tolerantly, because one odd entry must not refuse every call.
- When a call is refused, the reason is in the audit record on the
  sidebar page. Ask the owner for that line instead of guessing from the
  code.
- Home Assistant stores a validated configuration (defaults, coerced
  numbers, sets without order): compare against what was read back, never
  against what was sent.

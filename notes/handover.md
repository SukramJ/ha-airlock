# Hand-over

The state a fresh session starts from. Rewritten at each hand-over, never
appended to; the history is in git.

## 2026-11-29 — step 5 slice C merged (0.12.0-dev)

**State.** Steps 1–5 of ADR 0007 are built. Slice C merged (#59): the gate
filters every listed read (`internal/gate/filter.go`) between the tool
and redaction; `states_get` lists a denied entity under `missing`; the
gate cuts `entities_list` to its limit after the filter; helpers without
a registered entity and `logbook_events` need `rules.Unfiltered`; an
entity read from the registry that has no entry when decided is left out
(`Shape.Registered`); the audit record carries `omitted` and the
decision `filtered`. A Fable hunt found no bypass; its three findings are
fixed in #59. The owner decided: references to a denied entity inside an
allowed item stay (ADR 0007, *Deciding a call*).

**Next steps, in order.**

1. Measure step 5 on the instance, once the App runs 0.12.0-dev (check
   the tool list: the list descriptions end with "The owner's rules
   decide what this list holds"). Plan, *Measure on the instance*: the
   owner denies read for one named entity and one area; `entities_list`
   and `area_list` lack them; `states_get` with that entity and an
   invented id lists both in `missing`; `logbook_events` is refused; the
   audit record carries `omitted`. Negative control: the rule disabled,
   the entity is back and `omitted` absent. Compare `duration_ms` of
   `entities_list` before and after; count the entities without a
   registry entry (ADR *Unverified*). Record the result in ADR 0007
   *Measured*.
2. Owner to judge: the reworded ADR 0007 bullet "For a write, the
   decision is not taken from a cache"; whether each tool_call record
   carries the rules hash.
3. Step 6 of ADR 0007 (the page as a Lit application) needs the
   frontend's source read first.
4. Later: decide the members of groups / switch_as_x / template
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
revoke the first token pasted in chat (not confirmed).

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

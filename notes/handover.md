# Hand-over

The state a fresh session starts from. Rewritten at each hand-over, never
appended to; the history is in git.

## 2026-11-29 — ADR 0007 step 4 merged: the rules decide (#51)

**State.** Steps 1–4 merged (#48–#51). The gate decides every call by the
owner's rules over Core's registries (`internal/resolve`), the policy file
is gone, ha-airlock's own App is opened by no rule (slug from
`/addons/self/info`), groups and other forwarding entities are not
controlled. Plan, owner decisions and the hunt's outcome:
`notes/adr0007-step4-plan.md`. Supervisor source is at `../supervisor`
(@9fd4135).

**Next steps, in order.**

1. Measure on the instance after the App update (the owner reloads the App
   store and rebuilds, version 0.11.0-dev): the owner writes rules (control
   is off until then); a `switch_turn_off` on the App's own switch must be
   refused with `own_app` in the audit log (a refusal, nothing switches;
   still ask before calling). Confirms ADR 0007 *Unverified* "(hassio,
   slug)".
2. Owner to judge: the reworded ADR 0007 bullet "For a write, the decision
   is not taken from a cache" (a parked call is decided afresh when
   repeated); whether each tool_call record should carry the rules hash.
3. Step 5: reads filtered by the rules (carried items below).
4. Later step: decide the members of groups / switch_as_x / template
   entities (ADR 0007 amendment, Fable read of Core first) instead of
   refusing them.

**Carried to step 5** (Fable's read of step 2, `../core` @ 78677c03648):
logbook entries are not one entity each (`logbook/processor.py:404-417`,
`:508-509`, `:537-546`); helper list items with an empty `entity_id`
(`internal/catalog/helpers.go`) and `states_get`'s `missing` are subjects
of none (only `all` matches). Until step 5, `rules.Unfiltered` decides
lists.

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
- PRs go out with auto-merge (`gh pr merge --auto --squash`) and are
  watched until merged (owner, 2026-11-29).
- Home Assistant stores a validated configuration (defaults, coerced
  numbers, sets without order): compare against what was read back, never
  against what was sent.

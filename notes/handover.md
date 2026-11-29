# Hand-over

The state a fresh session starts from. Rewritten at each hand-over, never
appended to; the history is in git.

## 2026-11-29 — permissions re-cut: rules instead of labels (ADR 0007)

**State.** `main` at #44; #43 (refused sidebar forms logged, 0.9.1-dev)
merged. Whether the owner's instance runs 0.9.1-dev is not checked. The
owner rejected the release by label as too fine-grained; ADR 0007
(branch `docs/adr-0007-permission-rules`) decides rules over Home
Assistant's selectors, strictest wins, a denial cannot be lifted, no
match denies with a first-start "read everything" rule, configure only
ask/deny, locks/alarms/garage-door-gate covers at least ask, no file,
ha-airlock's own App never controlled or configured. Fable's brief:
`notes/adr0007-permission-rules-brief.md`; Fable read the finished ADR
and its findings were worked in.

**Next steps, in order.** ADR 0007 *Order of building*: step 1, the rule
engine (`internal/rules`, pure, no I/O) with the owner's example, the
permutation/added-allow properties, the effects per class and the lock
minimum. D6 (declared endpoints enforced) moves behind ADR 0007.

**Decided without asking (recommendations taken):** rules apply to all
clients, a profile or one client. The owner: the old policy file is not
migrated (2026-11-29). The sidebar page becomes a Lit application
that fits into Home Assistant, German and English (owner, 2026-11-29;
ADR 0007 *How the page is built*); `../frontend` must be checked out and
read by Fable before that step. The owner will judge ADR 0007 against the
implementation and may adjust it.

**This machine.** The lint tools are in `$(go env GOPATH)/bin`, which is
not on `PATH`; `export PATH="$(go env GOPATH)/bin:$PATH"` before `make ci`.

**Other open points.** ADR 0006 *Unverified*: undo of a deletion and a
refused undo on a running system; the state of an
`input_text` in the password mode is still readable through the
state-reading tools. Not built: the sidebar page showing the policy in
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
- Home Assistant stores a validated configuration (defaults, coerced
  numbers, sets without order): compare against what was read back, never
  against what was sent.

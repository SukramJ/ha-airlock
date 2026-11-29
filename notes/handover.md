# Hand-over

The state a fresh session starts from. Rewritten at each hand-over, never
appended to; the history is in git.

## 2026-11-29 — step 5 slice B merged

**State.** Steps 1–4 of ADR 0007 merged (#48–#51). The App boundary was
measured on the instance (Core 2026.11.3, 0.11.1-dev): `switch_turn_off`
on `switch.ha_airlock` is refused as `own_app` (ADR 0007, *Measured*).
The first attempt failed as `unresolved`: one device on the instance has
a number inside an identifier, and decoding the device list failed for
every entity call. Fixed in #53. The owner has written rules (audit
#81). Step 5 slice A merged (#55): `Tool.Result` (`catalog.Shape`) on
the fourteen listed reads, `Shape.Check`, three catalogue tests with
bite proofs. Slice B merged (#57): `resolve.ReadSnapshot` reads the
registries, the entries of all of a result's entities in one
`config/entity_registry/get_entries`, and `get_states` only where an
entity has no entry; `Snapshot.Entity` resolves as `Registries.Entity`
(`TestSnapshotResolvesLikeEntity`, bite proofs). Nothing calls `Check`
or the snapshot in production yet.

**Next steps, in order.**

1. Step 5, reads filtered by the rules. The plan and the owner's seven
   decisions are in `notes/adr0007-step5-plan.md`. A and B are done;
   next C (the filter in the gate, ships as 0.12.0-dev). C builds on
   `resolve.ReadSnapshot(ctx, core, app, ids)` → `Entity`, `Area`,
   `OwnApp`. Open for C: an id not in lower case or not valid refuses
   the whole snapshot (Core validates with `cv.entity_ids`,
   `helpers/config_validation.py:343,382` @78677c03648; fail closed);
   whether Core's own results can carry such ids is unverified. C uses `Shape.Check` for `shape_mismatch` and
   `Shape.Limit` (arg, default, flag) for the cut after the filter;
   the logbook's own limit stays in its handler, because it is `Whole`.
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
- Core's type hints are not checked when it runs: an integration can
  put a number where Core declares a string. Decode a whole registry list
  tolerantly, because one odd entry must not refuse every call.
- When a call is refused, the reason is in the audit record on the
  sidebar page. Ask the owner for that line instead of guessing from the
  code.
- Home Assistant stores a validated configuration (defaults, coerced
  numbers, sets without order): compare against what was read back, never
  against what was sent.

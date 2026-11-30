# Hand-over

The state a fresh session starts from. Rewritten at each hand-over, never
appended to; the history is in git.

## 2026-11-30 — step 6, slice 1 merged and measured (0.14.0-dev)

**State.** Step 6 slice 1 of ADR 0007 (`notes/adr0007-step6-plan.md`)
is merged (#65): `internal/panel` holds the guard
(administrator from the Supervisor's headers, one token per process) and
the JSON routes `GET api/v1/status` (version, halted, rules hash, rules
broken), `api/v1/rules`, `api/v1/audit?before=` (records as the file
holds them, `omitted` included). The routes come from one table, each
behind `Guard.Protect`; a non-GET must be JSON ≤ 64 KiB. The forms carry
the same token (`newSidebar` in `cmd/ha-airlock/serve.go`). The stale
"policy still does" sentence is replaced; the audit page shows
"filtered · N omitted". The bundle hash in the status comes with slice 2,
when there is a bundle.

**Measured on the instance (2026-11-30, App 0.14.0-dev).** Through an
ingress session opened over Core's WebSocket (`supervisor/ingress/info`,
`supervisor/api` `/ingress/session`): `GET api/v1/status` with the
page's token 200 (version, `halted:false`, rules hash); without the
header and with a wrong token 403 — the control. `api/v1/rules` and
`api/v1/audit` 200. List refusal: `input_boolean_list` returned three
helpers with `allow-read-all` on (control, audit seq 104 `allow`); with
the rule disabled through the rules form it was refused (seq 106,
`deny`, "refused: no rule allows it"); restored, the hash is back at
`d1074aa8…` and the list returns the three helpers again.

**Next steps, in order.**

1. Slice 2 (bundle and pipeline), per the plan. The same-origin limit
   is read (Fable, source only) and recorded in ADR 0007 as a limit
   (owner, 2026-11-30): no check is built against it.
2. Owner to judge: the reworded ADR 0007 bullet "For a write, the
   decision is not taken from a cache"; whether each tool_call record
   carries the rules hash.
3. Later: decide the members of groups / switch_as_x / template
   entities instead of refusing them (ADR 0007 amendment, Fable read of
   Core first).

**This machine.** The lint tools are in `$(go env GOPATH)/bin`, which is
not on `PATH`; `export PATH="$(go env GOPATH)/bin:$PATH"` before `make ci`.

**Other open points.** The hunt of slice 1 (2026-11-30), unverified:
`internal/provision/provision.go:209` may record an unredacted error in
the audit log; trace the wrapped errors of `provision.Ensure`. Typed-nil
collaborators pass `panel.New`'s nil checks (only `serve.go` builds it). ADR 0006 *Unverified*: undo of a deletion and a
refused undo on a running system; the state of an
`input_text` in the password mode is still readable through the
state-reading tools. Not built: the sidebar page showing the rules in
force; `remote` profile redaction; audit log rotation; repair of a torn
audit line; moving the forms out of `internal/oauth` (step 6, slice 4). The owner:
revoke the three tokens pasted in chat (2026-11-15, 2026-11-29 and
2026-11-30; not confirmed).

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

- The panel can be measured without a browser: with an admin token, open
  an ingress session over Core's WebSocket and call
  `/api/hassio_ingress/<entry>/` with the cookie `ingress_session`; the
  page's `csrf` field is the API token. The App's `info` is not on Core's
  REST proxy; `supervisor/ingress/info` gives the version.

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
- A bite script restores from a copy, never with `git checkout --`: the
  file carries the slice's uncommitted changes.
- The rulestore import guard (`internal/repoguard`) names every package
  allowed to import the rule store; a new page package joins it with a
  reason.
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

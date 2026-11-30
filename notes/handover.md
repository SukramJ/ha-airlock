# Hand-over

The state a fresh session starts from. Rewritten at each hand-over, never
appended to; the history is in git.

## 2026-11-30 — step 6, slice 2 measured without a browser; slice 3a-1 merged

**State.** Slice 2 of step 6 (#68, 0.15.0-dev) was measured through an
ingress session on 2026-11-30:
- The App runs 0.15.0-dev.
- `GET app` returns 200 with `no-store` and the plan's CSP. Its HTML has
  no inline script and no `<style>`.
- `GET app/app.js` returns 200 with `no-cache` and the same CSP. Its ETag
  is the file's sha256.
- The served `app.js` is byte-identical to `internal/panel/dist/app.js`.
- `bundle_hash` in the status is `6780d05a…`, the same as `make web-hash`.
- `api/v1/status` without the token returns 403.

Slice 3a is planned (#70): the fact note, the plan and the owner's four
decisions are under "Slice 3a" in `notes/adr0007-step6-plan.md`.

Slice 3a-1 is merged (#72), with no change in behaviour:
- `gate.Decide(set, caller, class, of, reg Registry, ids, locate Resolver)`
  is the decision of a named call. `(*Gate).decide` calls it. It returns
  the exported `Verdict`, which carries `NoMatch` and `Raised`; a stop
  before the rules is `Decision` != `Effect`.
- `resolve.Snapshot` gained `Forwards`, so it satisfies `gate.Registry`.
- Fable read it before the merge and found no defect.
- Not covered by `Decide`: an unknown slug for non-reads (`gate.go`
  before the switch), a call that names no subject, and R2, which always
  asks. The locator must resolve through the same `reg`; otherwise a
  YAML group without a registry entry reads as an entity that does not
  forward.

**Next steps, in order.**

1. The owner measures slice 2 in the browser, on desktop (light and dark)
   and in the companion app. The open question is CSP errors in the
   console. Lit uses `adoptedStyleSheets`. Its `<style>` fallback is in the
   bundle and would be blocked, so whether the fallback runs is inferred,
   not measured. If there are errors, fix slice 2 before 3a-2.
2. (Done: slice 3a-1, #72.)
3. Slice 3a-2: the `in-force` and `explain` routes, the guards with their
   bite proofs, and the view.
4. The owner judges two points: the reworded ADR 0007 bullet "For a write,
   the decision is not taken from a cache", and whether each tool_call
   record carries the rules hash.
5. Later: decide the members of groups, switch_as_x and template entities
   instead of refusing them. This needs an ADR 0007 amendment, with a
   Fable read of Core first.

**Measuring the panel without a browser.** Use a throwaway `main` under
`cmd/` (deleted afterwards) that dials Core with `hacore.Dial`:
- `supervisor/api` with `/addons/816cd011_ha_airlock/info` (GET) gives
  `version` and `ingress_entry`.
- `supervisor/api` with `/ingress/session` (POST) gives the cookie value.

Then `curl -b ingress_session=…` the `<entry>/app` URL; the page's
`airlock-token` meta is the `X-Airlock-Token`. Python has no WebSocket
module on this machine.

**Open from slice 2.** `THIRD-PARTY-NOTICES.md` lists only Lit; the Go
dependencies under BSD (`golang.org/x/net`, see CHANGELOG) are not in it
yet, though CLAUDE.md asks for them. The ADR 0007 text changes the plan
lists ("ADR 0007 text that the facts change") are not made yet.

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
2026-11-30, twice that day; not confirmed).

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
- A Makefile recipe quoted inside a Bash heredoc trips Claude Code's
  removal check; edit the Makefile with the Edit tool and run bite
  scripts from a file in the scratchpad.
- A guard that compares two sets the build produces (dist vs. embed)
  misses a file committed by hand: pin the set to what the build writes.
- A new CI job is not on the merge path until it is a required check;
  auto-merge waits only for those.

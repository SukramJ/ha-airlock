# Hand-over

The state a fresh session starts from. Rewritten at each hand-over, never
appended to; the history is in git.

## 2026-11-30 — step 6, slice 2 merged, not yet measured (0.15.0-dev)

**State.** Step 6 slice 2 of ADR 0007 (`notes/adr0007-step6-plan.md`)
is merged (#68). `GET app` serves the Lit application's shell (token in
`<meta name="airlock-token">`, `no-store`), `GET app/{file}` the bundle
embedded from `internal/panel/dist` (ETag, `no-cache`), both behind
`Guard.Page` (administrator only, no token) with the plan's CSP on every
answer, 403 included. The first view is the status; the forms link to it
as "New page (preview)". `api/v1/status` reports `bundle_hash`;
`make web-hash` prints it for a checkout (`6780d05a…` at #68).
`web/`: Lit 3.3.3, esbuild 0.28.2, TypeScript 7.0.2 (exact),
`npm ci --ignore-scripts`, Node 24.22.3 in `.nvmrc`. `make web-check` is
part of `make ci`; the CI job `web` is a required check since
2026-11-30 (owner). Measured in CI: Node 24 builds the bundle
byte-identical to Node 22 locally (the `web` job passed on #68).

**Next steps, in order.**

1. Measure slice 2 on the instance (App 0.15.0-dev, after "Rebuild"):
   desktop, companion app, dark mode; the browser console without CSP
   errors — the open question is whether Lit's constructable stylesheets
   pass `style-src 'self'` (Lit's fallback `<style>` would be blocked);
   `bundle_hash` from the status against `make web-hash`. Without a
   browser: the shell and `app/app.js` through an ingress session (see
   Lessons) give status, headers and the hash; the console needs the
   owner's browser.
2. Slice 3a (in force and explain), per the plan.
3. Owner to judge: the reworded ADR 0007 bullet "For a write, the
   decision is not taken from a cache"; whether each tool_call record
   carries the rules hash.
4. Later: decide the members of groups / switch_as_x / template
   entities instead of refusing them (ADR 0007 amendment, Fable read of
   Core first).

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
- A Makefile recipe quoted inside a Bash heredoc trips Claude Code's
  removal check; edit the Makefile with the Edit tool and run bite
  scripts from a file in the scratchpad.
- A guard that compares two sets the build produces (dist vs. embed)
  misses a file committed by hand: pin the set to what the build writes.
- A new CI job is not on the merge path until it is a required check;
  auto-merge waits only for those.

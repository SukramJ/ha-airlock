# Hand-over

The state a fresh session starts from. Rewritten at each hand-over, never
appended to; the history is in git.

## 2026-11-29 — permissions re-cut: rules instead of labels (ADR 0007)

**State.** Step 1 (`internal/rules`) merged (#48). Step 2 built on
`feature/catalog-classes`: every tool declares `Class rules.Class` and
`Subjects` (`SourceNone` for the four diagnose tools, `SourceListed` for
every read, `SourceNamed` with a `Named` func sharing the tool's own
argument check for control and for R2 updates/deletions, `SourceCreated`
with the created domain for helper creations). Guards in
`internal/catalog/subjects_test.go`; bite proofs (each red with its
message, restored green): no class, logbook as diagnose, creation without
subjects, control naming another entity than it acts on, wrong created
domain, area declared as label, floor_list listing areas. `docs/tools.md`
has a class column. The gate does not read the declaration yet.
Owner decisions (2026-11-29): `catalog.Carrier` goes in step 4, when the
gate decides by the rules; all reads are `SourceListed`.

**Next steps, in order.** Step 3: the store, its audit records and hash,
a minimal editor (ADR 0007 *Where the rules live*). D6 (declared
endpoints enforced) moves behind ADR 0007.

**Carried to later steps** (Fable's read of step 2, `../core` @ 78677c03648):

- Step 5: logbook entries are not one entity each. Entries with no
  `entity_id` carry free text (`logbook/processor.py:404-417`), and an
  entry names a second entity in `context_entity_id`/`context_name`/
  `context_message` (`:508-509`, `:537-546`). The result shape must name
  both entity fields, and an entry without an entity is a subject of none
  (only `all` matches). Also without an entity: helper list items with an
  empty `entity_id` (`internal/catalog/helpers.go:707-711`) and
  `states_get`'s `missing` (`entities.go:205-210`).
- Step 4: the gate checks at run time that a plan's `Object` is the
  subject `Named` gave, failing closed. The catalogue test compares
  `Named` only with `Act`, not with `Plan`.
- Step 4: `area_create` with a `floor_id` is `SourceCreated` with no
  domain, so only `all` matches it; a floor rule never sees it. The
  declaration needs a way to say that a creation or change sets what a
  selector reads (with the moved-entity rule).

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

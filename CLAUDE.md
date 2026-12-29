# CLAUDE.md — AI Assistant Guide for ha-airlock

The entry point for AI assistants working on **ha-airlock**. It is
deliberately short: it states each rule once and names the guard that
enforces it, or says "reviewed" where no guard exists yet. Design intent
lives in [`CONCEPT.md`](./CONCEPT.md) until a `SPECIFICATION.md` and ADRs
replace it; implementation detail lives in the code.

The rules below are taken over from
[go-fabric](https://github.com/SukramJ/go-fabric/blob/main/CLAUDE.md) and
[openccu-loom](https://github.com/SukramJ/openccu-loom/blob/main/CLAUDE.md)
on 2026-11-12 and cut to what applies here. This repository is a skeleton:
where a rule names a guard that is not built yet, it says so, and the guard
is built with the first code it protects.

---

## Project Overview

**ha-airlock** is an MCP server that makes Home Assistant — Core, the
Supervisor and the installed Apps — available to an AI assistant, with
transparency and security ahead of feature breadth. It runs as a Home
Assistant App: one container beside Core.

- **Language**: Go 1.27+ · module `github.com/SukramJ/ha-airlock`
- **License**: Apache-2.0; contributions come under [`CLA.md`](./CLA.md).
- **Deployment**: one static binary (`CGO_ENABLED=0`). No CGo.
- **State of the code**: `ha-airlock serve` is the server and what the
  App's container runs: it provisions its own Home Assistant user, serves
  the sidebar page through Ingress and, behind the owner's HTTPS reverse
  proxy, the OAuth 2.1 authorization server and the MCP endpoint. Every
  tool call passes `internal/gate`. The catalogue holds forty-six read-only
  tools (R0, among them the reads of Apps and updates of ADR 0019,
  Core's check of the configuration, whose messages leave rebuilt to where
  an error stands, ADR 0020, and history and statistics, decided per
  named entity, external statistics decided by their source, ADR 0044, a statistic's summary, refused before an id's cut, and the sensors' statistics validated, ADR 0045, and the raw logs of Core, the Supervisor, the host and
  an App, never the own and never for the remote profile, ADR 0022, and a run's trace and a config entry's diagnostics, rebuilt from typed keys, never a trace's configuration, variables, states or call data and never an integration's own data, and the host's hardware and network adapters through Core's own commands, no serial number and no address, local profile only, ADR 0035), one hundred and two control tools (R1: switching, the helpers' values of ADR 0009, covers and valves of ADR 0010, climate devices, fans and humidifiers of ADR 0011, a temperature stated in the unit the gate reads, their presets, modes, direction, oscillation and a cover's tilt of ADR 0032, locks and alarm panels of ADR 0024, each call approved and none with a code, one without the feature its service needs refused before it is asked, ADR 0028, media players of ADR 0025, a source only one the player lists, and activating a scene, running a script, triggering and switching an automation, each decided for every entity it acts on or reads, ADR 0026, a script read whole where it calls the control tools' services with their data, ADR 0027, and numbers, selects, texts, dates, timers, a counter's value, vacuums, water heaters and remotes of ADR 0033, a text in password mode refused, a date only in the form its helper holds, and a light's brightness, colour temperature, colour and effect of ADR 0034, each refused before the owner is asked where the light cannot take it, and a media player's mute, shuffle, repeat and sound mode, a sound mode only one the player lists, and pressing a button, a siren on and off, a lawn mower's start, pause and dock, a button on a device that holds a guarded entity under the lock minimum) and forty-two tools that change
  configuration (R2: the eight helper domains, areas, labels, the
  entity registry, scenes, scripts and automations, whose every entity is
  decided by the rules and which may call the control tools' services,
  never with a code, ADR 0008 and ADR 0027, and which can be deleted and the
  deletion undone, and dashboards in the one shape whose every action the
  server writes, ADR 0017) and six system actions (R3: a backup with
  the settings stored in Home Assistant and a restart of Core, ADR 0018;
  starting, stopping and restarting an App, never the own, and installing
  an App's or Core's update, ADR 0019) and two reads of Home Assistant's
  configuration files (R4: through a read-only mount, behind a floor in
  `internal/hafiles`, local profile only, ADR 0020 and ADR 0021; no file
  is written); `docs/tools.md` is generated
  from it. Every call is decided by the owner's rules over Home
  Assistant's selectors (ADR 0007): the strictest effect wins, no match
  denies, ha-airlock's own App is opened by no rule. A client of the
  remote profile is decided only by rules that name it, and never
  reaches R2, R3, R4, a raw log, presence (nor, in any result, the keys
  that state it) or the control of what the
  lock minimum guards (ADR 0023). R1 waits for an
  approval in the sidebar page where a rule says `ask` (ADR 0005). R2
  never runs without an approval, of the call or by a work session
  (ADR 0057), and is recorded in the journal of
  changes first (ADR 0006). A list holds only what the rules allow (ADR 0007, step 5). The sidebar page
  shows the audit log and the changes, with undo, and flags what
  ha-airlock wrote that acts against the rules of today (ADR 0008,
  step 6), and what a change in Home Assistant's registries opened
  under the rules (ADR 0007, step 7). The App's
  AppArmor profile (`apparmor.txt`) holds the file floor a second time
  under the process; only the helper `ha-airlock-secrets` may read a
  `secrets.yaml` (ADR 0020, decision 4). Other
  commands: `probe`, `provision`, `audit verify`.

Every tool call passes one chain, in this order:

```
Auth → Profile → Rules → (Approval) → Execution → Redaction → Audit
```

---

## Commands

`make help` lists everything.

```sh
make build     # go build ./...
make test      # go test -count=1 ./...
make race      # go test -race (needs CGO_ENABLED=1)
make lint      # gofumpt check + golangci-lint + go mod tidy -diff + go mod verify
make fmt       # gofumpt -w .
make vuln      # govulncheck ./...
make web       # npm ci --ignore-scripts, tsc --noEmit, esbuild → internal/panel/dist
make web-check # make web, then fail if the committed bundle differs (part of make ci)
make ci        # build vet test lint web-check — everything the pipeline's merge path runs
make setup     # install the pinned gofumpt / golangci-lint, plus govulncheck
```

`golangci-lint` is **v2**; a v1 binary rejects this repo's config. The lint
tools are pinned to the same versions in the `Makefile` and in
`.github/workflows/ci.yml` — bump both in one commit, with the findings
fixed in it.

---

## Critical Rules

Non-negotiable. Each is followed by its guard, or by "reviewed".

### Licensing and build

- **License header** on every Go file:
  `// SPDX-License-Identifier: Apache-2.0` + `// Copyright (C) 2026 SukramJ.`
  Guard: `TestLicenseHeaderOnEveryGoFile` (`internal/repoguard`).
- **No CGo.** `CGO_ENABLED=0` at all times; only the race-enabled test run
  turns it on. If you think you need it, raise an ADR.
- **Every dependency is a decision, not a convenience.** The target is the
  Go standard library plus an MCP SDK (`CONCEPT.md` §7) — a small, readable
  dependency set is a security property of this project, not a preference.
  A new direct dependency, and a direct-dependency version bump (dependabot's
  included), gets a `CHANGELOG.md` entry under `### Changed`. MIT /
  Apache-2.0 / BSD are fine; **GPL / LGPL / MPL / AGPL — stop and discuss.**
  A dependency whose licence must travel with the binary or the bundle
  (BSD, an Apache `NOTICE`) gets its text into `THIRD-PARTY-NOTICES.md` in
  the same commit; the file is created with the first such dependency.
  Reviewed.
- **No code loaded at run time.** No plugin loading, no self-update that
  fetches code, no `pip`/`npm`-style install on start. Reviewed.

### Security invariants

These are the product. A change that weakens one is not a refactoring.
All are "reviewed" until the code exists; each gets a guard with the code
that implements it.

- **One enforcement point.** Every tool call passes the whole chain above.
  No tool reaches Home Assistant around the policy, and no result leaves
  around redaction and audit.
- **The MCP client is untrusted.** Never rely on the client to confirm,
  refuse or filter. A check that only works when the model cooperates is not
  a check.
- **Static tool catalogue.** Every tool is declared at compile time with its
  risk tier and the Home Assistant endpoints it touches. No dynamic tools,
  no generic pass-through to an arbitrary API path or service. The gate
  hands a tool a connection confined to its declared endpoints. Guard:
  `TestServedToolsSendHomeAssistantOnlyWhatTheyDeclare` and
  `TestServedChangeSendsHomeAssistantOnlyWhatItDeclaresWhenWrittenAndUndone`
  (`cmd/ha-airlock`); every declaration matched by code that sends it:
  `TestMain` of `internal/catalog`.
- **The Never list is not policy-configurable** (`CONCEPT.md` §4): shell or
  code execution, user and token management, `secrets.yaml`,
  `.storage/auth*`, installing Apps from third-party sources.
- **Approval is out-of-band**: given on the page by an administrator, never
  through the client. The approval text is rendered by the server from the
  structured arguments, never from text the model supplied. An approval of
  a call is bound to the hash of its exact arguments and expires. A work
  session (ADR 0057) approves a scope the server states, for one client, and
  expires; it covers only what the server checks whole. The gate asks for
  it, and only the page opens, ends and acknowledges one. Guard:
  `TestNoToolReachesTheOpeningOfAWorkSession` (`internal/repoguard`),
  `TestASessionBarredWhileItOpensDoesNotStand` (`internal/panel`),
  `TestEveryToolStatesWhetherAWorkSessionCoversIt` (`internal/catalog`),
  `TestServedSessionLeavesToTheOwnerWhatOnlyTheyCanAnswer`
  (`cmd/ha-airlock`).
- **Redaction before output, audit for every call** — refusals included.
  The audit log is append-only and hash-chained, and has one writer
  (ADR 0013). Guard: `TestASecondOpenOfALogInUseIsRefused`,
  `TestALogWhoseWriterWasKilledOpens`,
  `TestALogThatCannotBeLockedIsNotOpened` (`internal/audit`);
  `TestProvisionBesideARunningServerIsRefusedAndTheChainHolds`,
  `TestASecondServerOnTheDataDirectoryDoesNotStart` (`cmd/ha-airlock`);
  the log is in segments, and what a start reads from it is carried into
  each (ADR 0054): `TestEveryEventReadAtStartIsStanding`,
  `TestServedKillSwitchHoldsOverASegment`,
  `TestServedRemovalIsOnRecordAndChangesNothingInForce` (`cmd/ha-airlock`),
  `TestARemovalNotOnRecordRemovesNothing` (`internal/audit`);
  a revocation and a restore stand by their records (ADR 0051):
  `TestServedRevocationHoldsThoughTheGrantsFileWasNotWritten`,
  `TestServedRestoreEndsEveryGrant` (`cmd/ha-airlock`).
- **Data from Home Assistant is untrusted input** for the model: entity
  names, log lines and notification texts can carry injection payloads.
- **Never log or return a credential.** Tokens, passwords and config-entry
  secrets are redacted at the boundary, and never written to the audit log.
  A text in password mode, whose state is its password, is read by no
  client and its value tried is not recorded (ADR 0033). Guard:
  `TestServedPasswordTextIsMissingFromStatesForEveryProfile`,
  `TestServedLogbookCarriesNoRowOfATextThatIsGone`,
  `TestServedRowsOfATextThatWasAPasswordAreCutWhereItBecameReadable`,
  `TestServedSceneReadLeavesOutATextNotKnownToBeReadable`,
  `TestServedHistoryOfAPasswordTextIsRefusedBehindTheRulesDeny`,
  `TestServedLogbookCarriesNoPasswordRow`,
  `TestServedFileReadHidesEveryCapturedText`,
  `TestServedSceneReadLeavesOutAPasswordText`,
  `TestServedPasswordTextIsRefusedBeforeTheOwnerIsAsked`,
  `TestServedTraceCarriesNoStateOfAPasswordText`
  (`cmd/ha-airlock`); `TestWaitingCallShowsNoStateOfAPasswordText`
  (`internal/panel`).

### Home Assistant source is the authority

How Home Assistant behaves is read from its source, not recalled and not
inferred from a response.

| Source | Local path | Role |
| --- | --- | --- |
| [home-assistant/core](https://github.com/home-assistant/core) | `../core/` | WebSocket and REST API, auth, context, registries |
| [home-assistant/frontend](https://github.com/home-assistant/frontend) | `../frontend/` | how the UI calls the API — a caller that works |
| [home-assistant/supervisor](https://github.com/home-assistant/supervisor) | `../supervisor/` | App permissions, Ingress, the Supervisor API |
| [ha-mcp](https://github.com/homeassistant-ai/ha-mcp) | `../ha-mcp/` | functional reference for *what* is useful. MIT. Not a gold standard, not a dependency, and its trust model is the one this project rejects |

- **Cite `path:line` and the commit** for every Home Assistant fact that
  enters a comment, the concept, an ADR or a brief.
- **A deliberate divergence from Core is stated where it is made**: the
  comment or the ADR names the Core line it departs from and why (ADR
  0007's selectors, which also match the entities Core's target expansion
  hides, are the pattern). Going beyond Core where security needs it is
  allowed and recorded; copying a limitation of Core is not required.
- **Only documented APIs.** A tool built on an internal that Home Assistant
  may change silently needs an ADR.
- **An existing caller is the specification.** Before composing a WebSocket
  command or a REST call, read how Core's own tests or the frontend send it —
  field names, required keys, auth — and align every parameter at once.

### A verification without a negative control measures nothing

A check meant to *confirm* something is only sound once it produces a
**different** result when the cause is absent. Before reporting something as
verified, state what result the check would have produced had the claim been
false. If you cannot name that result, the finding is **unverified** — say so
in those words. It is a legitimate outcome; a false "verified" is not.

The limit of that rule: **a negative control validates the mechanism, never
the inputs.** When a check needs a value the source does not explicitly
carry — a field's meaning, a unit, an order, an ID mapping — extend the
source until it carries the value, or report the measurement as **not
performable** and name what is missing. Substituting a plausible convention
is guessing.

**Report what is measured separately from what is inferred.** `CONCEPT.md`
§9 is the pattern: source for every claim, everything else labelled
unverified.

### Wiring

A test that constructs the collaboration itself proves only that the
collaboration *can* happen, never that the running server *makes* it happen.

- **Wiring is pinned through the composition root** (`cmd/ha-airlock`),
  never at the setter: a test builds through the real constructor and
  asserts the *effect*. For this project that means above all: a test proves
  that a tool registered the production way cannot be called without the
  policy, the redaction and the audit step running.
- **Declared and enforced must be the same set.** Every tool in the
  catalogue has a policy tier, and every tier the policy knows is exercised
  by a test — an undeclared tool or an unexercised tier is a defect.
- **A half-wired server fails closed.** A collaborator the composition
  root does not attach refuses the call; it never defaults to a no-op that
  lets the call pass. A skipped step that is silent is a defect. Reviewed.
- **An event nobody consumes is a dead feature that looks identical to a
  live one.** A comment naming a consumer is a hypothesis; write the check.

### Writes to the owner's Home Assistant need explicit approval

The owner's Home Assistant instance runs real, in-use devices. **Reads are
free. Writes need explicit approval, and the owner names the target** — a
self-chosen "just another switch" can be a device that must not be cycled.
The sanctioned test target, named by the owner on 2026-11-13, is the
helper `input_boolean.ha_airlock_test`: it controls no device and carries
the label `airlock`. Switching it is approved; every other write still
needs to be asked for.

**The test instance is free to use.** Given by the owner on 2026-12-04:
the Home Assistant at `http://172.18.4.36:8123/` belongs to the
measurements. On it every write, restart, configuration change, App
install and `demo:` needs no question; its admin token is in
`.ha-test.cred` (untracked, never committed). It does not replace the
owner's instance: a behaviour that depends on real devices, the
owner's registry or the owner's version is checked there once more,
under the rule above.

---

## Repository Structure

```
ha-airlock/
├── CONCEPT.md  CLAUDE.md  CHANGELOG.md  Makefile
├── repository.yaml  Dockerfile  — the App repository (this repository is the channel), the image
├── addon/               — the Home Assistant App: config.yaml (the released version, image), apparmor.txt, DOCS.md, translations, icon and logo (the PNGs rendered from the SVGs)
├── cmd/ha-airlock/      — the server (composition root)
├── cmd/ha-airlock-secrets/ — the helper that alone may read a secrets.yaml (apparmor.txt): one word back
├── tools/measure/       — puts an unreleased build on the test instance by a rewritten backup (ADR 0043); never in the image
├── internal/
│   ├── approval/        — tool calls waiting for an administrator: bound to client, tool and arguments, single use
│   ├── audit/           — the audit log: hash-chained JSON lines in segments (ADR 0054), verification, removal on record, one writer by a lock
│   ├── build/           — version
│   ├── catalog/         — the static tool catalogue: every tool, its tier, its endpoints
│   ├── dashmodes/       — the url_paths Core listed in YAML, learned per Core run by the watcher, applied by the gate to every dashboard list (ADR 0048)
│   ├── content/         — reads configuration that acts (a scene) and names its entities, or refuses it (ADR 0008); pure, no I/O
│   ├── changes/         — the journal of configuration changes: the state before and after, kept for undo (ADR 0006)
│   ├── datafile/        — writes a data-directory file complete or not at all, synced with its directory; removes what a killed write left (ADR 0014)
│   ├── gate/            — the one enforcement point: identity, rules, tool, redaction, audit
│   ├── hafiles/         — the only opener of Home Assistant's configuration folder (read-only mount): the floor, the limits (ADR 0020, 0021)
│   ├── halt/            — the kill switch: one persistent flag the gate obeys
│   ├── measure/         — rewrites a backup of the installed App to restore an unreleased build (ADR 0043); pure, linked by tools/measure only
│   ├── lineage/         — each entity id's first observation and last removal (ADR 0036): the watcher writes it, the gate cuts history by it
│   ├── hacore/          — client for Core's WebSocket and REST API (hacoretest: its stand-in for tests)
│   ├── mcpserver/       — the catalogue over MCP; every call goes to the gate
│   ├── oauth/           — the authorization server (ADR 0004) and its public wait and error pages
│   ├── phrase/          — the server's words: the approval sentence (a form, a declared noun and an identifier) and the authorization pages, rendered in English (audit) or the reader's language (page); the one Accept-Language match
│   ├── panel/           — the sidebar page: its guard (administrator, token), its JSON interface, the application's shell and embedded bundle (dist/, written by `make web` only)
│   ├── prefs/           — what each administrator chose for the page (its language), one file in the data directory
│   ├── probe/           — reachability probe (Supervisor proxy and its identity, Core directly)
│   ├── provision/       — the App's own Core user: creation, credential, access to Core (provisiontest: stand-in Home Assistant)
│   ├── redact/          — removes credentials and locations before anything leaves
│   ├── restored/        — the restores the audit log holds, and whether an administrator acknowledged the last (ADR 0051)
│   ├── resolve/         — reads from Core's registries what a rule selects on, per decision
│   ├── rules/           — the owner's rules (ADR 0007): strictest effect wins, no match denies; pure, no I/O
│   ├── rulestore/       — the owner's rule set: stored, recorded with its hash, edited on the page
│   ├── supervisor/      — what the Supervisor tells the App (Core's address)
│   ├── worksession/     — the work session: a scope approved for one client and a time, its numbers, its end and its review (ADR 0057); asked by the gate, opened by the page only
│   ├── watch/           — watches the registries and says what a change there opened (ADR 0007, step 7); the gate never reads it
│   └── repoguard/       — repository-wide guards (licence header, rule-store imports, the page's npm allow-list)
├── docs/                — PUBLISHED documentation only
├── notes/               — engineering working docs, NEVER published
├── vendor/              — third-party code, written by `go mod vendor` only, never edited
└── web/                 — the sidebar page's application: Lit + TypeScript, built by esbuild into internal/panel/dist
```

**`docs/` vs `notes/` is a hard boundary.** `docs/` is for whoever installs
or evaluates the server, every behavioural claim checkable against the code;
ADRs go under `docs/adr/`. Briefs, audits and test plans go under `notes/`.
Repository documents are English. A change that alters behaviour a page
under `docs/` describes updates the page in the same pull request.

---

## Code Quality & Standards

- **Formatting**: `gofumpt`; `goimports` grouping stdlib → third-party →
  this module.
- **Context**: `ctx context.Context` first on every I/O method; never ignore
  `ctx.Done()`.
- **Errors**: wrap with `fmt.Errorf("…: %w", err)`; match with `errors.Is` /
  `errors.As`. No bare `panic` outside `main()` and test helpers.
- **Concurrency**: every goroutine has a documented lifecycle and a way to
  stop. No package-level mutable state.
- **`any` needs a justifying comment** (usually "wire-decoded JSON before
  type-dispatch").
- **Logging**: `log/slog`, through the component's logger — never
  `slog.Default().<method>` inline.
- **Comments** offer durable value to a future reader — the *why*, not the
  task that requested the change. No phase tags, audit IDs or date stamps in
  `//` comments. Markdown is where that metadata belongs.

---

## Testing

- **Test names describe what is tested**, never a coverage push or a phase.
- **Bug fixing is test-first** — failing reproducer, then fix, then verify.
- **Behaviour-governing config needs one end-to-end test per value**, driven
  through the real path the value governs. For this project: every policy
  decision (allow, deny, approval) per tier.
- **A guard is accepted by its bite proof**, not by a green run: the named
  production line removed, the test observed red with its message, the line
  restored, green again.
- **Never cite your own unverified wiring.** When a slice depends on an
  earlier slice's seam, its first test crosses that seam.

---

## Git Workflow

- `main` is protected. Branches: `feature/<desc>`, `fix/<desc>`,
  `claude/<desc>`.
- Conventional commits, scopes along package boundaries.
- Every PR passes `make ci`; `make race` before a release.
- Commits are signed off (`git commit -s`).
- User-visible changes get a `CHANGELOG.md` entry under `[Unreleased]`.
- **The repository is the App's channel** (ADR 0039, as in the owner's
  other App projects): users add `https://github.com/SukramJ/ha-airlock`,
  the Supervisor reads the App from `addon/` and pulls the released image
  `addon/config.yaml` names; it builds nothing. So `version` in
  `addon/config.yaml` is always a released one and **changes only in a
  release commit**; a PR between releases leaves it alone.
- **A release** (ADR 0037, 0038, 0039) is one commit on `main` that sets
  `addon/config.yaml`'s version, turns `[Unreleased]` into the version's
  section and adds the version's short section to `addon/CHANGELOG.md`;
  then the tag `v<version>` on it, at once (until the images are pushed,
  the store offers a version it cannot pull yet). The tag runs
  `.github/workflows/release.yml`: the tag on `main`, newer than every
  earlier tag, the gate, and an attested image per architecture. Tags
  `v*` are protected by a ruleset (admins only). From the first release
  on, the audit log's format only grows (ADR 0037). Guards:
  `TestAReleasedVersionHasItsChangelogSection`,
  `TestTheReleasedFormatVerifiesAndEncodesAsItDid`.
- **An unreleased build is measured by a restore** (ADR 0043):
  `go run ./tools/measure` puts the clean tree's build on the test
  instance's installed App and takes it off again
  (`notes/measuring-unreleased.md`); it pushes nothing.
- Never push `--force` to `main`.
- **Push, pull request and tag are the session's own calls.** An
  implementing agent works locally and reports; the owner's session reads
  the diff, runs the gate, pushes and opens the pull request; the owner
  merges.

---

## The architecture standard

Set by the owner for the go-fabric family on 2026-10-20 (in the owner's
words: "hervorragende Architektur, zukunftsweisend, innovativ,
herausragend"). Taken over here on 2026-11-12.

- **Outstanding, not adequate.** Every layer is the best design we can
  state, coherent with the others: one shape, no convenience seam.
- **Forward-looking and innovative.** A decision is weighed against where
  Home Assistant and MCP are going, not only against today's need.
- **Better than others, better than before, the right cut.** Every concept
  and architectural ADR carries an explicit section answering three
  questions: better than the comparison targets? better than the state
  before? is the split right? A concept without that section is not
  finished. (`CONCEPT.md` §8.)
- **The check is stated, not assumed.** A recommendation says whether it is
  the best architecture and why. When the owner's choice is not the best
  architecture in the assistant's judgement, the assistant says so with its
  reasons before implementing; the owner decides, the reasons are on record.
  A scope boundary that is a decision (no CGo, the Never list, Supervisor
  required) is kept unless the owner reopens it.
- **Questions to the owner are a wizard, never a list.** Every open decision
  is put one step at a time (`AskUserQuestion`, one decision per step, the
  independent ones in one call): the options, the recommendation first and
  marked as such, and in one or two sentences why it is the best
  architecture — or, when the best architecture is not an option the owner
  would want, that too. A report never ends with a bare list of questions.
  Agents' reports may list questions; the coordinator turns them into the
  wizard before it ends its turn.
- **The recommendation is the default.** Set by the owner on 2026-12-06
  ("Fast immer stimme ich deinen Empfehlungen zu … dokumentierst alle
  Entscheidungen … schneide die slices grösser"). The assistant decides
  as it recommends and documents the decision instead of asking: in the
  plan's decision section (the options, the choice, the reason, marked
  *by default (recommendation)* or *owner chose*) and as one line in
  [`notes/decisions.md`](./notes/decisions.md). The status at the end of
  a slice names what was decided by default. The wizard above is kept
  for what is still asked: a decided scope boundary (the Never list, CGo,
  a copyleft dependency, the Supervisor required); any write to the
  owner's Home Assistant (the test instance stays free); and a decision
  where the assistant is unsure, the options weigh about the same, the
  best architecture is not what the owner would likely want, or the
  choice is hard to reverse (the audit log's format once released).
  Slices are cut larger: a whole ADR with what it needs, or several
  related open points, in several pull requests where one diff would be
  too big. Reviewed.

---

## Which model does which work

Re-cut by the owner on 2026-11-15, mirrored from go-fabric #529 and
openccu-loom #1108 (in the owner's words: "Wichtig ist, dass die Qualität
hoch ist, aber Fable gezielt für die Dinge eingesetzt wird, die es wirklich
besser kann"). The bar is unchanged: a statement that lands in this repo is
cited later as fact, so it comes from the strongest model. But the strongest
model does only the part that needs it: reading the reference and judging.
The writing, the mechanics and the code review are Opus.

| Work | Model |
| --- | --- |
| **Coordination** of a slice: starting agents, integrating, guards, pull requests, status. Every write to the owner's Home Assistant is the coordinating session's own call, never an agent's ([Writes to the owner's Home Assistant need explicit approval](#writes-to-the-owners-home-assistant-need-explicit-approval)) | **Opus**, in a fresh session per slice (the state is in the notes and the memory, never in a long context) |
| **Planning and decisions:** the slice plan; the decision briefs behind the owner's wizard, with the architecture reasoning ([the architecture standard](#the-architecture-standard)); *which* guard gets built and its bite line; the verdict where Core, the frontend, the Supervisor and ha-mcp contradict each other | **Fable**, as a targeted agent |
| **Reading the reference and judging:** what Home Assistant Core, the frontend or the Supervisor do at the pinned source, and what this repo's own wiring does (who consumes an event, who calls a seam) — for `CONCEPT.md`, an ADR and every comment that names a consumer, a caller or a Home Assistant behaviour; the adversarial read of the `hunt` agent | **Fable** gives the verdict with the lines as a short fact note; **Opus** writes the entry or the comment in the file's form; **Fable** reads the finished text once against its note. Every reference statement comes from Fable |
| **Implementation**, also on the security paths — auth, policy, approval, redaction, audit, the tool catalogue's tier declarations, the composition root; test ports; CHANGELOG and docs; rebases and merge conflicts | **Opus** (the `impl` default; also what fast mode runs on) — with the Fable read of the next row before it merges where it touches a security path or mirrors a reference |
| **Review** of a slice's pull request | **Opus** does the code review — correctness, concurrency, error paths, tests. **Fable** reads on top, bounded: behaviour against Core, the frontend and the Supervisor at the pin, the security paths of the row above, and every finding of high or medium severity for confirmation before it reaches an implementer |
| **Citations** | **Opus** checks every range (the file, the lines, the construct the sentence names). **Fable** reads every citation that is the reason for behaviour ("as Core does", "the frontend sends"), every doubtful one and a sample of the rest |
| Work a test or generator checks immediately: `gofumpt`, table cases on an existing pattern, a version bump, regenerating `docs/tools.md`; search and first reading of a source tree whose result a stronger model reads again | **Sonnet** |
| Mechanical inventories whose answer is a list the caller can re-grep | **Haiku** |

Sonnet never writes a claim about wiring or Home Assistant behaviour into
the repo. Opus does not either: it writes what Fable's fact note states.
Haiku returns lists, never verdicts. When in doubt whether a statement is a
reference fact, it is one.

## Sub-Agent Delegation

The main conversation coordinates: integration, guards, sub-agent steering,
final verification, and push / pull request / tag. Planning, guard
specifications and the reading of Home Assistant's source come from Fable
(the planning and reading rows of
[Which model does which work](#which-model-does-which-work)) and reach the
coordinator as a plan or a fact note.

**Delegate what a gate can prove; keep what only a reader can accept.**
Locating is delegable; reading is not. Never delegate to an agent the
security paths of the table above: those are implemented in the
coordinating session, and the agents' stop conditions under
`.claude/agents/` keep them out. *Which* guard gets built is Fable's.

- No sub-agent runs `make ci` or a repo-wide lint; the full gate runs once,
  in the main conversation, at the end of the slice.
- No two writing agents in the same package.
- Every brief carries: the files and one style reference; the acceptance
  command the agent runs itself; the invariants it touches; **stop
  conditions** (new dependency, a security path, an ADR-shaped decision — a
  stop is a successful outcome); a report format of ≤ 250 words.
- **A report is a claim.** Read the diff, run the gate yourself.

The agent definitions are under `.claude/agents/`: `impl` (Opus,
implementation of a finished plan), `guard` (Opus, tests from a guard
specification, with bite proof), `sweep` (Haiku, read-only inventories)
and `hunt` (Fable, read-only defect hunt). Their stop conditions are the
security paths of the table above.

## Token use

Set by the owner on 2026-10-14 ("Wichtig ist mir eine effiziente Nutzung der
Token"), taken over from go-fabric.

- **Read slices, not files.** `sed -n a,bp`, `grep -n` with a tight pattern;
  a whole file only when the task is the file. Never re-read what is already
  in context; cite the earlier read.
- **Delegate first reads.** A source tree's inventory (Core, the frontend,
  the Supervisor, ha-mcp) is a cheap read with `file:line` for every fact;
  every load-bearing fact is verified before it enters the repo — the
  agent's result is a map, never a citation.
- **Logs by their summary.** A long gate runs in the background with a
  summary log (one exit line per step); open a log only on failure, with
  `grep` for `FAIL`, `DATA RACE`, `_test.go:` and the error strings — never
  `cat`. A CI job log is fetched once to a file and grepped.
- **One turn, every independent call.**
- **Short artefacts.** Status messages to the owner are short, outcome
  first, in German.
- **Skip what cannot have changed** — and say what was skipped and why.
- **Edit by script** when several replacements hit several files, with
  every anchor asserted to occur once; a
  generated file is regenerated, never patched.
- **The strongest model for the part that needs it.** Set by the owner on
  2026-11-15. Fable reads references, judges and plans (the table above);
  it does not coordinate, format, write prose or run mechanics. A Fable
  agent's brief is bounded: the lines to read, the question to answer, a
  fact note back.
- **Few turns in a long session.** A coordinator waits for several agents
  at once and integrates them together; a status message carries new
  information or is not sent; a slice starts in a fresh session.
- **The assistant says when to clear the context.** Set by the owner on
  2026-11-15. It does not wait to be asked: it proposes a fresh session
  when a slice or a pull request is merged; when the context has been
  summarised once and the work that remains is of another kind; or when
  what it still needs fits in a short hand-over and the turns are mostly
  waiting for agents or pipelines. It does NOT propose one while agents of
  the session are running or a decision of the owner is open. The proposal
  comes with the hand-over already written — the state, the open points
  with where each goes, the next step, the lessons — into the memory file
  and the notes (never only into the chat), and with the exact way to go
  on: `/clear`, the model to switch to (`/model`), and the first message
  to send, which names the files to read.
- **Agents read what the brief names.** An implementing agent gets the
  file list and the source lines in the brief, reads those and reports in
  the brief's shape; it does not survey the tree.
- **The pipeline's guards before the pull request, not after.** The local
  guard set is `make ci`, which runs what CI's merge path runs
  (`.github/workflows/ci.yml`). A red pipeline costs a round of
  coordinator turns.

## Interaction Protocol

1. **Describe the approach before coding** — files, approach, trade-offs;
   wait for approval. Trivial edits may proceed directly.
2. **Clarify ambiguous requirements** — decided by default and documented
   where the recommendation is clear, as a wizard where it is not
   ([the architecture standard](#the-architecture-standard)).
3. **Suggest edge cases and tests after implementation.**
4. **Learn from corrections** — find the root cause.

---

## Implementation Policy

Completion checklist per change:

- [ ] `make ci` passes.
- [ ] Tests updated; a new guard has its bite proof.
- [ ] `CHANGELOG.md` entry for user-visible changes.
- [ ] `CONCEPT.md` (later `SPECIFICATION.md`) updated if a goal, a non-goal
      or a decision moved; ADR written for any architectural shift.
- [ ] Every Home Assistant fact cited with `path:line` and commit.
- [ ] No CGo, no copyleft dependency, licence header on every new `.go` file.
- [ ] No security invariant weakened — or the change says which, and why.

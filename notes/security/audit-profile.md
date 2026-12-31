# Security audit profile

What a security audit of ha-airlock starts from. It is the input of the owner's
`security-audit` method, which is kept outside this repository. The page
describes structure, assumptions and decisions. It never names an open finding;
report a vulnerability as [`SECURITY.md`](../../SECURITY.md) says.

ha-airlock is an MCP server that runs as a Home Assistant App beside Core. It
treats its MCP client as untrusted: every call passes
`Auth → Profile → Rules → (Approval) → Execution → Redaction → Audit`. The
premise is in [`CONCEPT.md`](../../CONCEPT.md) §2 and §5, the invariants and
their guards in [`CLAUDE.md`](../../CLAUDE.md) (*Security invariants*), the
decisions in [`docs/adr/`](../../docs/adr/README.md).

## What is worth protecting

1. **The home**: locks, alarm panels, covers, configuration, Apps. An action the owner did not allow or approve is the worst case.
2. **The approval channel and the rules.** Whoever controls them controls the rest.
3. **The Core credential** (`core-credential.json`): the refresh token of an administrator in Home Assistant.
4. **Secrets and whereabouts in Home Assistant**: `secrets.yaml`, `.storage/`, passwords, codes, presence.
5. **The audit log and the journal of changes**: the owner's evidence and the way back.
6. **Clients' tokens and grants** (`grants.json`, hashes only).
7. **Availability**: a server that cannot record refuses every call.

## Attackers

| Attacker | Has | In scope |
| --- | --- | --- |
| Approved MCP client, its model steered by prompt injection | an access token, every tool call, a profile (`local` or `remote`) | yes, the reference attacker |
| Anyone who reaches the public URL | the OAuth endpoints and `/mcp` without a token; a client metadata document of their own | yes |
| Author of text in Home Assistant (entity names, log lines, notifications) | text that reaches the model, the approval page and the audit log | yes |
| Web page in the administrator's browser | cross-site requests, framing, DNS rebinding | yes |
| Home Assistant user who is not an administrator | an Ingress session | yes |
| Other App on the host's App network | the container's ports; it may be able to take the Supervisor's address, because an App keeps a capability that "allows ARP and MAC spoofing on the shared internal network" (`supervisor/docker/app.py:413-415`, Supervisor `2a4af0b`; not measured) | yes, up to what ADR 0002 says stays |
| App with an Ingress page, or other code on Home Assistant's origin | the administrator's browser session | no, trusted as an administrator (ADR 0007) |
| Reader of a backup of the App | the data directory at rest | yes, for what is stored there and how |
| Home Assistant administrator, Core, the Supervisor | everything above | no |

## Entry points

| Entry point | Default | Protection | Code |
| --- | --- | --- | --- |
| Public listener `:8443`, plain HTTP for the owner's HTTPS proxy | port unpublished; listener closed without an HTTPS `public_url` | `Host` must be the public host | `publicHandler`, `onlyHost` in `cmd/ha-airlock/serve.go` |
| `GET /oauth/authorize`, `/oauth/authorize/wait` | with the listener | no login: the request is parked, at most 50, for 10 minutes, and an administrator decides on the page | `authorize`, `wait` in `internal/oauth/http.go`; `Park` in `store.go` |
| `POST /oauth/token` | with the listener | PKCE S256, single-use code, rotating refresh token, 16 KiB body | `token` in `internal/oauth/http.go` |
| `/.well-known/…` metadata | with the listener | public by design | `Register` in `internal/oauth/http.go` |
| `/mcp` (Streamable HTTP, stateless) | with the listener | bearer token, 15 minutes; body limited by the SDK's default of 4 MiB | `Handler` in `internal/mcpserver/server.go` |
| Tool calls | rules of a first start: `read` and `diagnose` for `local`, nothing for `remote` | the gate; 60 calls a minute `local`, 30 `remote`, then the client is ended | `Call`, `callsPerMinute` in `internal/gate/gate.go`; `Preset` in `internal/rulestore` |
| Client metadata document, fetched from a URL the client names | with `/oauth/authorize` | HTTPS, public addresses only, no redirect, 64 KiB, 5 s | `Fetcher` in `internal/oauth/clientmeta.go` |
| Sidebar page and `/api/v1/…` on `:8099` | on, all interfaces of the container | peer must be the Supervisor; administrator by the Ingress headers; per-process token and JSON body on the API | `onlyFrom` in `serve.go`; `Guard` in `internal/panel/guard.go`; `table` in `api.go` |
| Answers and events of Core | on | 64 MiB a message; rebuilt or redacted before they leave | `internal/hacore/`, `internal/redact/`, `filterList` in the gate |
| Home Assistant's configuration folder, read-only | mounted; no rule opens it by default | floor in code, helper process, AppArmor | `internal/hafiles/`, `cmd/ha-airlock-secrets/`, `addon/apparmor.txt` |
| Data directory at start, restored backups included | on | log lock and hash chain; the rules must match their record; a restore ends every grant | `openAudit` in `cmd/ha-airlock/backup.go`, `internal/snapshot/`, `internal/rulestore/` |
| Command line: `audit verify`, `backup`, `provision`, `probe`, `tools` | in the container | none; the Supervisor runs `backup` | `run` in `cmd/ha-airlock/main.go` |

## Outbound connections

| To | Trust | Code |
| --- | --- | --- |
| Core, WebSocket and REST, as ha-airlock's own administrator user | address from the Supervisor; `http` or `https` as it reports; no redirect | `internal/provision/`, `internal/hacore/`, `CoreURL` in `internal/supervisor` |
| Supervisor API and its Core proxy (to create the user and to name a leftover one) | the Unix socket where named, else TCP with the App's token; role `default` | `internal/supervisor/`, `provisionUser` in `internal/provision` |
| The host of a client's metadata document | see above; certificate verified | `internal/oauth/clientmeta.go` |

## Expected from libraries

| Module | Expectation |
| --- | --- |
| `modelcontextprotocol/go-sdk` | no request reaches a tool without the verified token; the request body is limited; a malformed message does not end the process |
| `gorilla/websocket` | the read limit holds before memory is allocated |
| Go's `encoding/json`, `html/template`, `os.Root` | documented behaviour |
| Lit (the page) | values are rendered as text |

Dependencies are vendored; the image build fetches no module.

## Checks that already run

| Check | Covers | Does not cover |
| --- | --- | --- |
| gosec through golangci-lint, CodeQL for Go, govulncheck | Go data flow, advisories | TypeScript, workflows |
| `internal/repoguard` | who may import the rule store and the session, who opens Home Assistant's folder, AppArmor and `config.yaml` privileges, npm allow-list | behaviour |
| Tests through the composition root, `cmd/ha-airlock` | the invariants whose guards `CLAUDE.md` names, against a stand-in Home Assistant | a real Core or Supervisor |
| `make web-check`, `go mod vendor` compared | the committed bundle and `vendor/` are what the sources give | the sources themselves |
| Fuzz test of the YAML redaction, `FuzzYAMLRedactionHidesEveryValueUnderASensitiveKey` | that no value under a sensitive key stays readable, in any notation; its seeds run with the tests | the other parsers |

## Accepted by decision

| Decision | Where it is recorded |
| --- | --- |
| Approval of a client by code comparison can be phished | ADR 0004, *Known weakness* |
| ha-airlock's user is an administrator; below the gate nothing in Home Assistant limits it | ADR 0003, ADR 0018 *Known weakness*, `docs/own-user.md` |
| Every App with an Ingress page is trusted like an administrator | ADR 0007 |
| Redaction is by key name and shape and is no proof; raw logs and files are for `local` only | ADR 0020, ADR 0022, `docs/files.md` |
| Whoever can write the data directory can rewrite the log and the journal; a cut end is visible only against a head noted elsewhere | ADR 0006, `docs/audit-log.md` |
| The process runs as root in the container, confined by AppArmor; its network rules are not enforced by every kernel | `Dockerfile`, ADR 0038 |
| The refresh token is in backups of the App | `docs/own-user.md` |
| A work session approves a scope for a time; a scene, script or automation runs as what it does | ADR 0057, ADR 0026 to 0032 |
| A call may tell that an entity does not exist where *everything* is allowed | ADR 0049, *Known weakness* |
| An App that can take the Supervisor's address or read the internal network's traffic is not kept out; the Ingress path is no second proof, because other Apps can read it | ADR 0002, *What the page knows the Supervisor by*, `SECURITY.md` |
| The running process takes back the incomplete line of its own failed write; a start cuts nothing and refuses a log whose last line is incomplete | ADR 0046, `docs/audit-log.md` |
| `config_file_read` hides every `initial`, a number's included | ADR 0020, `docs/files.md` |
| The undo of a helper's deletion keeps no helper under another entity id than it had | ADR 0006 |
| The Supervisor checks no image signature; the attestation is for the owner to check | `addon/DOCS.md`, ADR 0039 |

Each ADR lists what it leaves *Unverified*. Older pages lag behind the code:
the opening and the last section of `docs/connecting-a-client.md` and
`CONCEPT.md` §4 and §7 describe fewer tools than `docs/tools.md`, which is
generated; `CONCEPT.md` §6 names an `explain_policy` tool the catalogue does not
have. `SECURITY.md` and `docs/files.md` say `apparmor.txt` for
`addon/apparmor.txt`.

## Slices

Topic letters are those of the method's catalogue: A authentication, B
authorization, C sessions and browsers, D network position, E parsers, F
injection, G files, H outbound requests, I secrets, J concurrency, K delivery.
Paths are below `internal/` unless they start with `cmd/`, `web/` or `addon/`;
lines are without tests, counted at `30323e1`.

| # | Slice | Files | Lines | Topics | Last audit |
| --- | --- | --- | --- | --- | --- |
| 1 | OAuth, tokens, MCP endpoint | `oauth/`, `mcpserver/`, `phrase/authorize.go`, `phrase/language.go`, `cmd/ha-airlock/publiclog.go` | 1,830 | A, C, D, E, H, J | 2026-12-31, 30323e1 |
| 2 | Gate: the chain, floors, confined connection | `gate/gate.go`, `confine.go`, `facts.go` | 3,350 | B, E, I, J | 2026-12-31, 30323e1 |
| 3 | Approval, work session, kill switch, page's server side | `approval/`, `worksession/`, `halt/`, `gate/session.go`, `cmd/ha-airlock/sessions.go`, `panel/`: `guard`, `api`, `bundle`, `approvals`, `clients`, `session`, `halt`, `restored`, `prefs`, `filters`, `lang` | 3,860 | A, B, C, D, J | 2026-12-31, 30323e1 |
| 4 | Rules, subjects, watch over the registries | `rules/`, `rulestore/`, `resolve/`, `watch/` | 4,010 | B, E, J | 2026-12-31, 30323e1 |
| 5 | Redaction, list filter, history cuts | `redact/`, `gate/filter.go`, `catalog/cut.go`, `lineage/` | 2,250 | B, E, I | 2026-12-31, 30323e1 |
| 6 | Configuration files and secrets helper | `hafiles/`, `cmd/ha-airlock-secrets/`, `gate/files.go`, `catalog/files.go`, `addon/apparmor.txt` | 960 | E, G, I, J | 2026-12-31, 30323e1 |
| 7 | Tool declarations, control, system actions | `catalog/`: `catalog`, `endpoint`, `control`, `runs`, `app_actions`, `system`, `updates` | 3,350 | B, E, F | 2026-12-31, 30323e1 |
| 8 | Content check of acting configuration | `content/` without `dashboard*.go` | 3,430 | B, E, F | 2026-12-31, 30323e1 |
| 9 | Runs, scenes, scripts, automations | `gate/`: `run`, `content`, `follow`, `sources`; `catalog/`: `scenes`, `scripts`, `automations`, `deletions`, `restored` | 3,830 | B, E, F, J | 2026-12-31, 30323e1 |
| 10 | Dashboards, helpers, registries | `catalog/`: `dashboards`, `helpers`, `registries`; `content/dashboard.go`, `dashboardstate.go`; `dashmodes/`, `gate/modes.go` | 4,030 | B, E, F | 2026-12-31, 30323e1 |
| 11 | Reading and diagnosing | `catalog/`: `apps`, `config_check`, `config_entries`, `diagnostics`, `entities`, `external_statistics`, `history`, `hostinfo`, `integrationdiag`, `logs`, `repairs`, `statistics_summary`, `statistics_validate`, `system_log`, `traces` | 3,810 | B, E, F, I | 2026-12-31, 30323e1 |
| 12 | Audit log | `audit/`, `datafile/` | 3,320 | E, G, I, J | 2026-12-31, 30323e1 |
| 13 | Core client, provisioning, Supervisor | `hacore/`, `provision/`, `supervisor/`, `probe/` | 1,870 | A, E, H, I | 2026-12-31, 30323e1 |
| 14 | Start, listeners, data directory, backup | `cmd/ha-airlock/`: `main`, `serve`, `tools`, `backup`; `snapshot/`, `restored/`, `confinement/` | 3,000 | A, D, G, J | 2026-12-31, 30323e1 |
| 15 | Journal, undo, what was written or opened | `changes/`; `gate/`: `undocheck`, `forget`, `whatif`, `written`, `opened`; `panel/`: `changes`, `segments`, `written`, `opened`, `whatif` | 3,280 | B, E, I, J | 2026-12-31, 30323e1 |
| 16 | Wording of approvals, views of the rules | `phrase/phrase.go`, `panel/`: `draft`, `inforce`, `lists`, `messages`, `names`; `prefs/` | 2,750 | B, F, I | 2026-12-31, 30323e1 |
| 17 | Page: shell, API client, approvals, clients, session | `web/src/*.ts`, `i18n/index.ts`, `i18n/plural.ts`, `components/airlock-`: `approvals`, `session`, `clients`, `card` | 3,690 | C, F | 2026-12-31, 30323e1 |
| 18 | Page: rules | `web/src/rules/`, `components/airlock-`: `rules`, `rule-form`, `name-picker`, `in-force`, `what-if`, `overview` | 2,890 | C, F | 2026-12-31, 30323e1 |
| 19 | Page: records | `web/src/components/`: `cell`, `airlock-`: `changes`, `written`, `opened`, `audit`, `list` | 2,550 | C, F | 2026-12-31, 30323e1 |
| 20 | Delivery | `.github/`, `Dockerfile`, `.dockerignore`, `Makefile`, `repository.yaml`, `addon/`, `web/package*.json`, `go.mod`, the origin of `vendor/` and of `panel/dist/` | n/a | K | 2026-12-31, 30323e1 |

In no slice: `hacore/hacoretest`, `provision/provisiontest` (stand-ins for
tests), `measure/` and `tools/measure/` (a developer's tool that a guard keeps
out of the binary), `build/` (the version), `repoguard/` (guards, no product
code), `web/src/i18n/de.ts` and `en.ts` (constant texts). Third-party code in
`vendor/` is read where a slice relies on it.

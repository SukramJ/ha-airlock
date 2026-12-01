# ADR 0008, step 1 — tool connections confined to their declared endpoints

Plan from Fable (2026-12-01). Home Assistant at core `78677c03648d`,
frontend `9dd88a24ced7`; repo at `89e6702`, version `0.30.0-dev`. Spot
checks by the coordinator: `catalog_test.go:55`, `serve.go:281`,
`main.go:38`, ADR 0006 `:409-415`, both commits: match.

## 1. A declared endpoint

`Tool.Endpoints []string` (`internal/catalog/catalog.go:88-90`) becomes
`[]Endpoint`. Its fields are unexported, so it can only come from one of
three constructors:

- `Command("config/area_registry/list")`
- `Service("light", "turn_on")`
- `REST("GET", "/api/config/scene/config/{key}")`

`Endpoint.String()` gives today's text, so `docs/tools.md` keeps every
byte. `cmd/ha-airlock/tools.go:33-36` uses it. A catalogue test refuses
`Command("call_service")`, so no tool can declare the generic service.

## 2. Confinement

`internal/gate/confine.go` holds `confined{core, tool, violation}`, which
implements `catalog.Core`. Only `g.confine(core, tool)` builds it.

Where the gate wraps the connection it hands to a tool:

- the Handler, `gate.go:293`;
- the Plan, `:739`. Only that call is confined; the reads in `planned`
  at `:758` and `:768` keep the raw connection;
- Apply and Left, `:806` and `:818`;
- Revert and the undo's Apply, `:875` and `:888`;
- what-if, outside `readOnly` (`whatif.go:86-95`).

The gate's own reads stay unconfined: `resolve.Read` (`:500`), `names`
(`:997`), `ruleLabelUntouched` (`:938`) and `filter.go:204`.

What the wrapper checks:

- **`call_service`:** the params' `domain` and `service` must equal a
  declared `Service`. If they are missing or cannot be parsed, the call is
  refused.
- **REST:** the path is matched segment by segment, and `{key}` stands
  for exactly one non-empty segment. A path with `?`, `#` or `..`, or with
  an empty segment, is refused.

When a call is refused:

- The wrapper returns `*gate.UndeclaredError` and remembers it.
- After the tool returns, the gate refuses the call even if the tool
  swallowed the error.
- The audit row says `refused: tool … tried to send an endpoint it does not declare:
  <endpoint>`, and no result goes out.
- The refusal is logged at Error, because it is a bug in ha-airlock.

An empty declaration matches nothing.

## 3. The REST call

- `Core` gets `Do(ctx, method, path string, body, out any) error`.
- `internal/hacore/rest.go`:
  - sends the bearer token;
  - does not follow redirects (as `provision/coreauth.go:30-31` does);
  - limits what it reads, as `conn.go:27` does;
  - returns a `StatusError` for an error status, so a 404 can be told
    apart (`components/config/view.py:99`).
- `provision.Core.Do` fetches the token the way `Call` does
  (`provision/core.go:29-40`).

Why the same token works over REST:

- REST checks it with `async_validate_access_token`
  (`components/http/auth.py:135-138`), as the WebSocket does
  (`components/websocket_api/auth.py:98`).
- The paths start with `/api/` (`components/config/view.py:49`). The
  frontend adds that prefix (`src/util/hass-call-api.ts:55`) and calls
  GET at `src/data/scene.ts:158` and POST at `:164`.
- Only administrators may call these endpoints (`view.py:90`, `:103`),
  and ha-airlock's user is one (`docs/own-user.md:12`).

Tests:

- `hacoretest` gets a REST handler.
- `provisiontest.Home` serves it beside `/api/websocket` and records
  every request in `CoreRequests`.
- A live test, a GET of a scene that does not exist, expects 404.

## 4. The guard

`cmd/ha-airlock/confine_test.go` goes through `run`/`newApp` via
`startServerIn` (`serve_test.go:96`). Its seam is a new field,
`environment.tools`, which replaces the direct `catalog.All()` call at
`serve.go:281`.

It holds one row of valid arguments per tool. A check fails when a tool
of `catalog.All()` has no row.

**Refusal half.**

- Each tool's Handler, Plan, Apply, Left and Revert is wrapped. Before it
  runs, the wrapper sends `config/auth/list`, `call_service
  homeassistant.restart` and `GET /api/config/core/x`, and swallows the
  errors.
- The test then asserts:
  - the stand-in recorded none of the three;
  - the audit row is the refusal;
  - no result went out.
- R2 tools go through the approval (as `serve_test.go:804` does) and
  through undo.

**Completeness half.** The unwrapped tools run on the same table. None is
refused, and every declared endpoint is seen at least once.

**Bite lines.**

1. The `if !allowed { return &UndeclaredError{…} }` branch in
   `confined.Call` and `confined.Do`.
2. `g.confine(...)` replaced by `g.core` at `gate.go:806`.

## 5. Cut

**PR A: typed endpoints and confinement of the WebSocket.** It closes ADR
0006's weakness on its own.

- `catalog/catalog.go`, a new `catalog/endpoint.go` and the declaration
  sites (`control.go`, `helpers.go`, `registries.go`, `diagnostics.go`,
  `entities.go`, `system_log.go`).
- `gate/confine.go`, `gate/gate.go`, `whatif.go`.
- In `cmd/ha-airlock`: `tools.go`, `main.go`, `serve.go` and the guard.

**PR B:** `Do`, the matching of REST paths, the stand-ins and the live
test.

Docs:

- ADR 0006 `:409-415` is amended. Commands are now enforced. Message keys
  are still guarded only by `catalog/registries_test.go:410`, and that
  test stays.
- `CLAUDE.md` names the guard under "Static tool catalogue".
- The wording in `tools.go:22-24`.
- `CHANGELOG.md`.
- `config.yaml` goes to `0.31.0-dev`.

Stop conditions:

- a tool fails the completeness half, so a declaration is wrong today;
- `docs/tools.md` changes;
- the table needs fixtures beyond `provisiontest`.

## Unverified

- The citations in ADR 0008 for `automation.py:45`, `script.py:42` and
  the reloads were not read again.
- The size of the table (53 tools) comes from `CLAUDE.md`'s count.

## Decided by the owner (2026-12-01)

1. **One PR** for the whole of step 1. Recommended were two (A, then B).
   The owner chose one, which matches the ADR's row literally. The cut in
   section 5 becomes the order of the commits inside that PR.
2. **The gate's own reads stay unconfined**, as recommended.
3. **The seam `environment.tools` is accepted**, as recommended. In
   production it is `catalog.All()`.
4. **A swallowed violation:** the gate refuses the call anyway, as
   recommended.
5. **Version:** `0.31.0-dev`, with this PR.

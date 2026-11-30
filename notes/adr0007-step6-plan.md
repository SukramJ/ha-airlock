# ADR 0007 step 6 — the page as a Lit application: fact note and plan

Fable's draft, 2026-11-29. Sources:

- Frontend: `../frontend` @9dd88a24ced7b792daaa640842a65999561e65a5
- Supervisor: `../supervisor` @9fd4135c9e7d8b84a90f749e88f94b302b9691fb
- Core: `../core` @78677c03648

The coordinator re-read the lines that carry the decisions: the iframe's attributes, the properties message, the comment on CSS variables, the cookie, and the Supervisor's response filter and user headers.

## The owner's decisions (2026-11-29, each the recommended option)

1. **Look.** The page uses its own small Lit components, built on Home Assistant's token names. The default values are copied from the frontend at the commit above. Lit is the only runtime dependency.
2. **Theme.** The page follows `prefers-color-scheme` only. Reading the parent frontend's DOM is not done, because it is an internal of the frontend.
3. **Build.** esbuild and TypeScript (`tsc --noEmit`), with no decorators. Node 24 is pinned exactly in `.nvmrc`.
4. **Language.** The page takes `navigator.language`, falls back to English, and offers a switch whose setting the server stores.
5. **Package.** A new package, `internal/panel`. This also closes the open point "move the sidebar page out of `internal/oauth`".
6. **Version.** `config.yaml` is bumped in every slice.

## Fact note

### Framing

One component, `ha-panel-app`, serves both the sidebar panel and the "Open web UI" button (`frontend/src/layouts/partial-panel-resolver.ts:26`).

- The iframe has no `sandbox` and no `allow` attribute (`frontend/src/panels/app/ha-panel-app.ts:148-159`).
- Its URL is `/api/hassio_ingress/<App ingress token>/` (`supervisor/supervisor/apps/app.py:850-854`).
- **The page has the same origin as the frontend.** The frontend reads the iframe's `contentDocument` (`ha-panel-app.ts:404`). Core sends `X-Frame-Options: SAMEORIGIN` (`core/homeassistant/components/http/headers.py:30-31`).
- **One session cookie serves every App.** The `ingress_session` cookie has path `/api/hassio_ingress/` and `SameSite=Strict` (`frontend/src/data/hassio/ingress.ts:6-9`).
- **Header bar.** The frontend draws a 40 px header with the menu button and the App's name, but only when the screen is narrow and not in kiosk mode (`ha-panel-app.ts:133-146`, `:595-617`). So the page must not draw a second title bar on a narrow screen.
- **Safe area.** The frontend pads the iframe by the safe-area insets (`:564-577`).
- **Messages.** The page may post `home-assistant/navigate`, `toggle-menu` and `subscribe-properties` (`:471-499`). The answer carries only `narrow`, `route` and `safeAreaInsets` (`:517-535`).

### Theme and language

**Theme.**

- No theme reaches the iframe: "CSS variables don't cross the iframe boundary" (`ha-panel-app.ts:559-560`).
- The frontend's dark mode is the user's setting, otherwise `prefers-color-scheme` (`frontend/src/state/themes-mixin.ts:25`, `:115-116`).

**Language.**

- Core copies the request headers to the App, so the page receives `Accept-Language` (`core/homeassistant/components/hassio/ingress.py:263-267`).
- Home Assistant's own language is visible only as the parent's `<html lang>` (`frontend/src/state/translations-mixin.ts:284`), which is an internal.

### Tokens

All token files are under `frontend/src/resources/theme/`.

| Token | Light | Dark | Source |
|---|---|---|---|
| `--primary-color` | `#009ac7` (via `--ha-color-primary-40`) | not looked up | `color/color.globals.ts:15`, `color/core.globals.ts:22` |
| `--primary-background-color` | `#fafafa` | `#111111` | `color/color.globals.ts:47`, `:343` |
| `--card-background-color` | `#ffffff` | `#1c1c1c` | `color/color.globals.ts:46`, `:344` |
| `--secondary-background-color` | `#e5e5e5` | `#282828` | `color/color.globals.ts:48`, `:345` |
| `--primary-text-color` | `#141414` | `#e1e1e1` | `color/color.globals.ts:8`, `:347` |
| `--secondary-text-color` | `#5e5e5e` | `#9b9b9b` | `color/color.globals.ts:9`, `:348` |
| `--divider-color` | `rgba(0,0,0,.12)` | `rgba(225,225,225,.12)` | `color/color.globals.ts:20`, `:350` |
| `--error-color` | `#db4437` | not looked up | `color/color.globals.ts:40` |
| `--warning-color` | `#ffa600` | not looked up | `color/color.globals.ts:41` |
| `--success-color` | `#43a047` | not looked up | `color/color.globals.ts:42` |
| `--info-color` | `#039be5` | not looked up | `color/color.globals.ts:43` |

- **Card.** Radius 12 px, a 1 px border in the divider colour, no shadow (`frontend/src/components/ha-card.ts:12-22`).
- **Spacing.** `--ha-space-N` is N × 4 px (`core.globals.ts:26-40`).
- **Font.** Roboto, Noto, sans-serif at 14 px, with sizes 10, 12, 14, 16, 20 and 24 and weights 400, 500 and 700 (`typography.globals.ts:6-25`).
- **Unverified:** which of these names are a documented, stable theme surface. The frontend repository contains no theme documentation.

### Components

- The frontend uses Lit 3.3.3 (`frontend/package.json:109`) and Home Assistant's fork of Web Awesome (`:66`). It has no `@material/*` packages.
- The `ha-*` components are not published as a package. `packages/components` (`hac-*`) has version 0.0.0; whether it is published is unverified.

The styles to copy for a faithful look:

| Component | Style | Source |
|---|---|---|
| Card | as above | `ha-card.ts:10-27` |
| Button | pill shape, 40 px high, weight 500 | `ha-button.ts:~59-81` |
| Switch | 48 px wide, 18 px thumb | `ha-switch.ts:~78-109` |
| Alert | | `ha-alert.ts:95-160` |
| Table | 52 px rows, 56 px header | `ha-data-table.ts:1647-1711` |
| Dialog | 580 px wide, 24 px radius | `ha-dialog.ts:380-392` |

### Ingress

**Headers.**

- Core sets `X-Ingress-Path`, `X-Forwarded-Prefix` and `X-Hass-Source` (`core/.../hassio/ingress.py:269-272`).
- The Supervisor removes any `X-Remote-User-*` header the client sent (`supervisor/supervisor/api/ingress.py:47-64`) and sets its own (`:412-419`).
- A non-administrator gets 403 when the App sets `panel_admin` (`:191-197`). Its default is true (`supervisor/apps/validate.py:492`).

**Responses.**

- The proxies drop only Transfer-Encoding, Content-Length, Content-Type and Content-Encoding from the App's response (`supervisor/.../ingress.py:65-73`). So the Content-Security-Policy and Cache-Control headers reach the browser.
- WebSocket connections are passed through (`:211-232`).

**Paths.** Relative URLs are enough for the page's own files and calls.

### Inferred, not measured

**The page's token protects against cross-site requests, not against code on the same origin.**

1. The ADR's "scripts from the page's own origin only" (`0007:299-300`) allows any script that Home Assistant's origin serves. That origin serves the frontend and the Ingress pages of every other App.
2. Code on that origin, for example another App's page in the administrator's browser, sends the shared cookie. It could load this page and read the token from it.

This applies to the server-rendered forms of today as much as to the Lit application.

**Read by Fable, 2026-11-30 (source only, not measured in a browser).** Confirmed. The ingress session is per user, not per App (`supervisor/supervisor/ingress.py:134-143`, `supervisor/supervisor/api/ingress.py:181-190`); the cookie is set by script, so not HttpOnly (`frontend/src/data/hassio/ingress.ts:6-9`); the frontend keeps the administrator's access token on `window.__tokenCache` and, when the login is stored, in `localStorage.hassTokens` (`frontend/src/common/auth/token_storage.ts:17-19, 31, 41-44`). `Sec-Fetch-*`, `Referer` and `Origin` reach the App through both proxies, but none tells our page from another App's: `Sec-Fetch-Site` is `same-origin` for both, Core sets `Referrer-Policy: no-referrer` (`core/homeassistant/components/http/headers.py:22-31`), and `frame-ancestors` names origins, not paths. `Sec-Fetch-Dest` is friction only: the other page frames ours and reads the DOM. The owner chose to record it as a limit (2026-11-30); the sentence is in ADR 0007 after the CSP sentence. No check is built against it.

## Slices

Each slice ships alone, is measured on the instance, and bumps the version.

**1. JSON interface, no JS.**

- `internal/panel.Guard` takes over the administrator check and the token (`internal/oauth/consent.go:135-146`, `:439-468`). It is built in `serve.go` and shared with the consent page, so there is one token.
- Every route, GET included, requires the administrator check and `X-Airlock-Token`. A POST also requires a JSON body and has a size limit.
- Routes:
  - `GET api/v1/status`: version, halt, rules hash, bundle hash
  - `GET api/v1/rules`
  - `GET api/v1/audit?before=`: includes `omitted`
- This slice also replaces the stale sentence at `consent.go:636` and shows `omitted` in today's audit row ("filtered · N omitted").
- **Guards**, through `cmd/ha-airlock`:
  - Every route without the token, or without the administrator, gets 403. Bite: negate the comparison.
  - A table test walks the router's routes, so a new route without the guard is caught.

**2. Bundle and pipeline.**

- Layout:
  - `web/` holds `package.json`, `package-lock.json`, `.nvmrc` and `src/`.
  - The built bundle goes to `internal/panel/dist/`, is embedded with `go:embed`, and is copied by the existing `Dockerfile:11`. The image build needs no Node.
- The app shell is served at `GET /app`, starting with a status view.
- The token is in `<meta>`, so no inline script is needed.
- Content-Security-Policy: `default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; img-src 'self' data:; base-uri 'none'; form-action 'self'`.
- Dependency notices: Lit (BSD-3-Clause) goes into `THIRD-PARTY-NOTICES.md`, and the dependency gets a CHANGELOG entry.
- **Pipeline.**
  - A new CI job `web` and a `make web-check` target run `npm ci --ignore-scripts`, `tsc --noEmit` and the build, then `git diff --exit-code internal/panel/dist`.
  - Bite: change `web/src` without rebuilding.
- **Guards.**
  - The CSP has no `unsafe-inline`.
  - `dist` holds exactly the embedded files.
  - A repoguard checks the dependencies in `web/package.json` against an allow-list.
- **Measured:**
  - desktop, companion app and dark mode
  - no CSP errors in the console (unverified so far: whether Lit's constructable stylesheets pass `style-src 'self'`)
  - the bundle hash in the status equals the commit's
- **Unverified:** that esbuild builds with `--ignore-scripts`.

**3a. In force and explain.**

- Routes: `GET api/v1/in-force?area=&domain=&client=` and `GET api/v1/explain?entity=&client=`.
- The server decides everything with the rules package and `resolve`. The browser only filters what is displayed.
- Guard: the endpoint's decision equals the gate's decision for a real call, through the composition root. Bite: a constant allow.

**3b. What if.**

- Route: `POST api/v1/what-if {client, tool, target}`.
- It uses the gate's own decision function. Nothing is executed and no call record is written.
- Guards: the endpoint equals the gate, and no call reaches Core.

**3c. Draft, difference, presets.**

- Routes: `POST api/v1/rules/check`, `POST api/v1/rules {base, rules}`, `accept`, `reset`, `GET api/v1/presets`.
- A stale base hash gets 409. When a draft removes a deny, the difference shows that before **Apply**.
- The textarea form is retired in this slice.

**4. Today's pages, one PR each.**

- Order: audit, changes and undo, approvals, clients, halt.
- The approval text is still rendered by the server.
- Each PR removes its form route and template. The last one removes `'unsafe-inline'` and `form-action`, and `/` then serves the app.
- Guard: the old route answers 404.

**5. German and English.**

- `web/src/i18n/{en,de}.ts`. The server's messages are keys.
- Guards:
  - the key sets are equal, enforced by the TypeScript type
  - a Go test checks that every key the server sends exists in `en`

## ADR 0007 text that the facts change

- "not checked out on this machine" (`:281-283`, `:421-423`): replace with this fact note.
- "the components" of Home Assistant (`:278-280`): the page uses its own components on copied tokens (decision 1).
- "whether the page can follow the theme": it cannot through any sanctioned path, so it follows `prefers-color-scheme` (decision 2).
- The same-origin limit: done (2026-11-30).
- On a phone, the frontend draws the header bar, not the page.

## Slice 3a — fact note and plan (Fable, 2026-11-30)

Read at origin/main 12c64f3; the coordinator re-read gate.go:402-410, :462-491, rules.go:145-161 and cmd/ha-airlock/panel_test.go:66-80.

**The decision has no shared seam yet.**
- The gate decides in `(*Gate).decide` (`internal/gate/gate.go:402`), which is unexported and takes a tool and its arguments.
- It stops before `rules.Decide` (`internal/rules/rules.go:417`) in three cases: the App slug is unknown for a non-read (`gate.go:408`), the target forwards to other entities (`:468`), or the target is ha-airlock's own App (`:475-484`).
- A page that called `rules.Decide` directly would therefore show "allow" where the gate refuses.

**Extraction (3a-1, no change in behaviour).**
- `gate.go:465-484` and the final `judged(rules.Decide(...))` (`:491`) become one exported function in `internal/gate`. `decide` and the panel both call it.
- `resolve.Snapshot` gets `Forwards`, passed through to `Registries.Forwards` (`internal/resolve/resolve.go:292`). It already has `OwnApp` (`snapshot.go:91`).

**Routes (3a-2).**
- The server reads `ReadSnapshot` once per request (`snapshot.go:37`), with no cache.
- The caller is `rules.Caller{Profile, Client}` (`rules.go:147`). The server takes the profile from the grant (`internal/oauth/store.go:400`), never from the browser.
- `in-force`: `{rules_hash, client{id,profile}, rows[{entity_id, area, domain, classes{read, control, configure:entity, configure:helper: {effect, rules[ids], no_match, raised, stop}}}]}`.
- `explain`: the same row, plus `matches` per class from `rules.Explain` (`rules.go:404`), plus `target`.
- The rows carry ids only. Error text passes `redact.String`. Rows are not logged.
- A failed Core read or rule read answers with an error and no rows, so the page fails closed.

**Guards** (`cmd/ha-airlock`, through `startServer`).
- `TestServedInForceDecidesAsTheGateDoes` covers allow, ask, deny, no match, raised and the own App. For each case, the endpoint's cell equals the gate's audit record (`decision`, `rules`).
- Bite: in the extracted function, put `rules.Decision{Effect: rules.Allow}` in place of the `rules.Decide` result.
- `TestServedInForceFailsClosedWhenCoreDoesNotAnswer`.
- `TestServedPanelRoutesNeedTheAdministratorAndTheToken` (`panel_test.go:66`) walks `panel.Routes()` automatically. Its control case expects 200 without a query (`:76`), so it needs a query and canned Core results per route.

**Files.**
1. `resolve/snapshot.go`
2. `gate/gate.go` and its tests
3. `panel/api.go`: Config gains Core, App and Clients
4. `cmd/ha-airlock/serve.go:341-357`
5. the cmd tests
6. `web/src` and `dist`
7. `config.yaml` and `CHANGELOG`

Roughly 450-600 lines of Go (unverified). Split into 3a-1 (the extraction) and 3a-2 (the routes and the view).

**The owner's decisions (2026-11-30, each the recommended option).**
1. The shared decision function is exported from `internal/gate`, and `panel` imports `gate`.
2. `client` is required. Without it the route answers 400. The profile is taken from the grant.
3. The rows carry ids only in 3a. Names come in a later slice.
4. For list tools, the read cell shows the filter's per-item decision, including the deny for unregistered entities (`filter.go:107-109`). A top-level `list_runs` field from `rules.Readable` (`rules.go:503`) says whether the list runs at all.

**Decision 4, made precise (owner, 2026-11-30).** The read cell shows the
`states_get` decision for an entity (`gate.DecideItem` with
`registered=false`). The deny for unregistered entities (`filter.go`)
applies to `entities_list` only, and that list never contains such an
entity.

## Slice 3b — fact note and plan (Fable, 2026-11-30)

Read at 7787b63; the coordinator re-read ADR 0007:277, gate.go:300-333,
:679-742, approval.go:231-236 and panel_test.go:29-31, :76-83.

**Facts.**
- Everything after `decide` is inline in `decideAndRun`
  (`internal/gate/gate.go:288-333`) and `change` (`:679-748`), interleaved
  with the approval and the run. No seam stops before the approval.
- `decide` already takes the arguments (`:407`); `Named` and `Places`
  errors become `invalid_arguments` (`:437-448`, `:612-615`).
- Refusals after `decide`, not R2: `Act` error (`:295-299`),
  `undeclared_action` (`:302-309`), approval key (`:313-316`), approval
  (`:318`), `Handler` error (`:323-327`), filter (`:329-332`), `finish`.
- Refusals after `decide`, R2: no journal (`:680-682`), `Plan` error
  (`:685-689`; e.g. a YAML helper, `catalog/helpers.go:626-627`),
  `undeclared_change` and `too_large` (`:692-702`), `rule_label`
  (`:704-706`), hashes and key (`:723-738`), approval (`:740`), journal and
  `Apply`.
- `approval.Resolve` parks a request or uses an approval up
  (`internal/approval/approval.go:231`): what-if never calls it.
- Every Core write found sits in an `Apply` closure or a `Handler`
  (`registries.go:456,487,608,871`, `helpers.go:823,859,880`,
  `control.go:86`). `Plan` only reads, by convention; nothing enforces it.
- The panel holds Core, rules and App, not the gate (`panel/api.go:55-66`);
  `newSidebar` is built after `g` (`serve.go:302-306`, `:354-357`).

**Plan.**
- Input `{client, tool, arguments}`. A target alone cannot express
  `area_id`, a wrong domain or a YAML helper — the cases 3a misses.
- 3b-1 (no change in behaviour): one unexported preflight extracted from
  `:264-310` and `:680-738`, ending before `g.approval`; `decideAndRun` and
  `change` call it, then approve and run. New
  `(*Gate).WhatIf(ctx, set, caller, tool, args) Forecast` calls the same
  preflight with a scratch `audit.Entry` that is never appended.
  - Included: unknown tool, undeclared change, `decide`, `Act` and
    `sameSet`, no journal, `Plan` and its checks, `too_large`,
    `ruleLabelUntouched`, hashes, key.
  - Skipped: halt (shown as a flag), `take` (no rate limit), the rules read
    (the panel passes the set it hashed; a broken set answers 503 as in
    3a), approval, `Handler`, filter, `finish`, `write`.
  - Not reported: a waiting approval; `Handler`, `Apply` and journal
    failures; what a list's filter leaves out ("runs; items decided one by
    one").
  - `WhatIf` hands the preflight a Core wrapper that passes only
    `get_states` and commands ending in `/list`, `/get`,
    `/list_composite_splits`, so "nothing executed" does not rest on `Plan`
    discipline. Core becomes a parameter at `:450`, `:685`, `:893`, `:952`.
- 3b-2: `POST api/v1/what-if`, `GET api/v1/tools`
  (`name, title, tier, class, input_schema`), view
  `web/src/components/airlock-what-if.ts` after the in-force card
  (`web/src/app.ts:95`), `postJSON` in `web/src/api.ts`. Arguments as a JSON
  textarea pre-filled from the schema's required properties.
- Output: `{rules_hash, client{id,profile}, tool{name,tier,class}, halted,
  effect, rules[], no_match, raised, stop, refusal, needs_approval,
  object}`. `stop` as in `cellOf` (`inforce.go:97-106`); `refusal` is the
  record's result text, already redacted; `needs_approval` for ask or any
  R2 that passes. Ids only, nothing logged but path and user.
- Body: unknown fields and non-object arguments answer 400; 64 KiB limit
  is the guard's (`guard.go:31`, `:105`).

**Guards** (`cmd/ha-airlock`, through `startRegistryServer`).
- `TestServedWhatIfSaysWhatTheGateRecords`: what-if, then the real call;
  `lastCall` (`inforce_test.go:56`) returns the result too; decision, rules
  and refusal compared. Cases: allow, ask, deny, no match, group, own App,
  `switch_turn_on` on `light.x` (`invalid_arguments`), `entity_update` with
  `area_id` into a denied area, R2 ask, helper update on a YAML entity,
  `rule_label`. Bite: return before the `Plan` step; a constant allow.
  Raised stays covered by 3a's lock test (no tool controls a lock).
- `TestServedWhatIfRunsNothing`: audit text unchanged, `Services` empty,
  no write command in `CoreCommands`, after 61 what-ifs a real call still
  passes (limit 60, `gate.go:132`). Bites: `g.take`, `g.approval` or
  `Handler` in `WhatIf`; append the entry. Unverified: that a parked
  approval shows in the audit text.
- Gate unit test: a tool whose `Plan` writes is refused by the wrapper.
  Bite: drop the allow-list.
- Route walk: `apiRequest` sends `{}` for a POST and expects 200
  (`panel_test.go:29-31`, `:76-83`); needs a body per route.

**Files.** `gate/gate.go` + tests; `panel/whatif.go`, `api.go`;
`serve.go:344-357`; `cmd/ha-airlock/whatif_test.go`, `panel_test.go`;
`web/src`, `dist`; ADR 0007 `:277`, `CHANGELOG`, `config.yaml`. Roughly
500-700 lines of Go with tests (unverified).

**The owner's decisions (2026-11-30, each the recommended option).**
1. Input is `{client, tool, arguments}`; ADR 0007 `:277` is amended in 3b-2.
2. What-if runs `Plan` behind the read-only Core wrapper.
3. What-if writes no audit record.
4. While halted, the answer carries `halted: true` and still the decision.

Split: 3b-1 (preflight extraction, `WhatIf`, wrapper, gate tests; no
route) and 3b-2 (routes, view, cmd guards, ADR text).

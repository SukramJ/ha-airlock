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

**4. Today's pages, one PR each.** Planned in detail in "Slice 4 — fact note and plan" below; the closing PR (4-6) waits for 3c.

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

## Slice 4 — fact note and plan (Fable, 2026-11-30)

Read at 13932c7 (same tree as main 23654bb). Nothing was run; everything
under "Plan" is inferred. The coordinator re-read `bundle.go:36-37`,
`guard.go:83-90`, `http.go:147-156` and `:266-268`.

### Facts (read)

- Routes: `internal/oauth/consent.go:114-123`. One template draws all
  sections (`:589-667`); the audit has its own (`:669-685`).
- Handler → domain function → audit event:
  - `/halt` (`:510`) → `halt.Switch.Set` → `kill_switch` (`internal/halt/halt.go:59-74`)
  - `/action` (`:474`) → `approval.Store.Decide` → `action_approved`/`action_denied` (`internal/approval/approval.go:301-323`)
  - `/undo` (`:497`) → `gate.Undo` via `changeLog` → `change_undone` (`cmd/ha-airlock/serve.go:81`, `internal/gate/gate.go:835-858`)
  - `/decide` (`:453`) → `oauth.Store.Decide` → `client_approved`/`client_denied` (`internal/oauth/store.go:229-262`)
  - `/revoke` (`:577`) → `Store.Revoke(…, "user "+id)` → `grant_revoked` (`store.go:413-439`)
- The approver is always the guard's header user (`consent.go:424`), never a form value.
- The approval summary is made in the gate (`gate.go:354`, `:368`, `:763`);
  the before/after rows by `viewOf` (`consent.go:254-306`), entity states by
  `statesOf` (`:312-330`).
- `Protect` gives administrator, token, JSON content type, 64 KiB limit and
  a log line (`internal/panel/guard.go:83-108`).
- The API already has `GET audit` and `GET clients` (`internal/panel/api.go:128-129`).
  `Client` lacks grant id, created and last used (`internal/panel/inforce.go:31-35`).
  The app has no audit view (`web/src/app.ts:92-98`).
- The route walk expects 200 from every route (`cmd/ha-airlock/panel_test.go:25-27`, `:76-83`).
- Test helpers read the token from the form page and post forms:
  `serve_test.go:228`, `:252-259` (`authorize`, used by nearly every test),
  `:539`, `:665`; `pageToken` at `panel_test.go:63`.
- `/decide` is the client-grant consent. `authorize` parks and redirects to
  the wait page on the public listener (`internal/oauth/http.go:147-156`);
  `wait` polls `Collect` and redirects (`:160-173`). `Decide` only sets the
  status, so moving it to JSON changes no redirect. It belongs to
  "clients"; "approvals" is `/action` only.
- After the last form leaves, `internal/oauth` needs no `panel` import
  (`consent.go:22`, `:45` are the only uses); `consent.go` can be deleted
  whole; `colours` and `hostOf` stay (`http.go:305`, `store.go:572`).

### The owner's decisions (2026-11-30, each the recommended option)

1. **Order.** 4-1 to 4-5 now; the closing PR 4-6 after 3c.
2. **Before/after rows** are computed by the server: `viewOf`/`fieldsOf`
   move to `internal/panel`, the rows reach the page ready-made.
3. **The public wait and error pages** keep `style-src 'unsafe-inline'`
   (`http.go:268`, another listener, no script); the 4-6 guard covers
   Ingress answers only.
4. **Address.** After 4-6 the shell is served at `/` only; its files stay
   under `/app/`.

### Plan

`panel.Config` gains the collaborators as interfaces; `serve.go` passes
them; a nil one is an error in `New` (`api.go:78-98`). Every POST body
refuses unknown fields. Errors are JSON: unknown or expired answers 404, an
undo conflict 409. Each PR bumps `config.yaml`.

- **4-1 audit.** A view only (the route exists). Removes `GET /audit`,
  `auditPage` and its template.
- **4-2 changes.** `GET api/v1/changes`; `POST api/v1/changes/undo {id}` →
  `Changes.Undo`. Removes `/undo`.
- **4-3 approvals.** `GET api/v1/approvals` (summary, entities with
  states, rows, note, arguments, age); `POST api/v1/approvals/decide {id,
  approve}` → `Actions.Decide`. Removes `/action`.
- **4-4 clients.** `GET api/v1/clients/waiting`; `POST
  api/v1/clients/decide {code, approve, profile}`; `POST
  api/v1/clients/revoke {grant}`; `Client` gains grant id, created, last
  used. Removes `/decide`, `/revoke`.
- **4-5 halt.** `POST api/v1/halt {engage}` → `Set`. Removes `/halt`.
- **4-6 closing (after 3c).** `/` serves the shell; `consent.go` deleted;
  `form-action 'self'` dropped (`bundle.go:36-37`); `newSidebar` loses
  `NewConsent`.

### Guards (`cmd/ha-airlock`), each porting the existing form test

- `serve_test.go:610`, `:772`: approve by JSON, the call runs, the audit
  has `action_approved` with the approver. Bite: the `Decide` line.
- `:851`, `registries_test.go:194`: `change_undone`. Bite: the `Undo` line.
- `:535`: a halted client is refused. Bite: the `Set` line.
- New for revoke (none exists at this level): the token stops working,
  `grant_revoked` says `revoked by user <id>`. Bite: the `Revoke` line.
- `authorize` (`:252`) decides by JSON. Bite: the `Decide` line; every
  test goes red.
- Per PR: the old route answers 404. Bite: re-register it.
- Route walk: a body and an expected status per route (404 for an unknown
  id; halt with `engage:false`).
- 4-6: no `unsafe-inline` on any Ingress answer.

### Measured on the instance

One real approval, an undo on `input_boolean.ha_airlock_test`, halt and
release, a client approved from the wait page, a revoke; no CSP error.
**Unverified:** that Ingress serves `/` so that `app/<file>`
(`bundle.go:158`) and `api/v1/…` resolve as from `/app`; the Supervisor
source is not checked out. Measured in 4-6.

## Slice 3c — fact note and plan (Fable, 2026-11-30)

Read at c8e20b6; nothing built or run. The coordinator re-read ADR 0007
:252-256, :284-287, :303-307, `rulestore.go:107-116`, `guard.go:100-106`.

### Facts (read)

- **Store** (`internal/rulestore/rulestore.go`): `View()` (`:189-224`;
  a broken file is shown re-encoded, Hash stays the file's, `:211-222`).
  `Apply(ctx, base, text, by)` (`:232-256`): empty `by` refused (`:233`);
  over `maxFile` (256 KiB, `:56`) a *plain* error (`:236-237`); strict
  `decode` (`:331-354`); `encode` bound as `ErrInvalid` (`:370-371`);
  `ErrBroken` (`:249-250`); `ErrStale` (`:252-253`); record first, file
  second, a failed file write leaves the store broken (`:315-326`).
  `Accept` only while broken, else `ErrInOrder` (`:269-270`); re-reads the
  file, mismatch → `ErrStale` (`:276-279`); records `accepted` (`:285`).
  `Reset` only while broken (`:304-305`), records `reset` (`:307`). Event
  `rules`, decisions `created/applied/accepted/reset` (`:36-49`).
  `decode/encode/hashOf` unexported; no pure check exists. `Preset()` is
  one set, `read-everything` (`:107-116`).
- **Import guard** (`internal/repoguard/rulestore_import_test.go:29`):
  cmd/ha-airlock, internal/oauth, internal/panel. `:27-28`: when panel's
  `Rules` gains a write method, panel joins the map as a package only the
  composition root may import.
- **Rules** (`internal/rules/rules.go`): shape `:359-370`; strictest wins
  `:39-58`; an exception narrows its own rule only (`:364-366`);
  `Validate` errors name `rule %d (%q)`, no byte position (`:550-563`).
- **Form** (`internal/oauth/consent.go`): routes `:87-89`; 1 MiB bound
  `:171`; error mapping `:202-216`; template `:234-246`.
- **Panel**: `Rules` is read-only (`View`, `InForce`, `api.go:27-30`);
  routes `:138-157`; nil checks `:89-112`. `Protect` sets the 64 KiB
  `MaxBytesReader` before the handler (`guard.go:105`); a handler cannot
  raise it. `readBody` strict, 413/400 (`changes.go:192-210`). The page
  decides through the gate in `decideRow` (`inforce.go:99-115`); a broken
  set answers 503 on reads (`inforce.go:257-265`).
- **Web**: no rules view; `app.ts:181-185` shows hash and broken text only.
- **ADR 0007**: the draft shows what it changes in effect, Apply is the
  recorded act (`:254-256`); three presets (`:284-287`); a destructive act
  (a deny removed, a set applied) shows what it will do first
  (`:305-307`); every check is the server's (`:308-312`); editor as a
  sentence with pickers (`:270-272`).
- **Tests to port**: `setRules` (`serve_test.go:1004-1015`, 10 call
  sites), `baseRulesRE`/`shownRulesRE` (`:1019-1022`), accept test
  (`:1026-1062`), created/applied (`:1070-1099`), request log on
  `/rules/reset` (`:473`, `:492-493`); `pageToken` scrapes `name="csrf"`
  from the form page (`panel_test.go:158-166`, 25 uses) → must read the
  `airlock-token` meta from `/app` (`bundle.go:135`);
  `internal/oauth/http_test.go:426-705`; `routeBody`/`routeStatus`
  (`panel_test.go:27-41`).

### Plan (inferred; decisions below)

- Store: `Check(text) (set, hash, error)` pure; `ErrTooLarge`; `Presets()`
  named sets, `Preset()` stays the reset target.
- Per-route body limit in the route table; the three text routes 1 MiB,
  the rest 64 KiB. `rules` travels as a string; the server is the only
  parser.
- Routes: `POST api/v1/rules/check {base, rules}` → `{valid, error?, hash,
  stale, rules:{added, removed, changed}, loosens, effects, unread?}`;
  `POST api/v1/rules {base, rules, shown}` → `{hash, count}` (400 invalid,
  409 stale / loosening without `shown`, 413, 503 broken, 500);
  `POST api/v1/rules/accept {shown}` (409 stale/in order, 400, 500);
  `POST api/v1/rules/reset {}` (409 in order, 500); `GET api/v1/presets`.
- Difference in `internal/panel/draft.go`: rule level by id (added,
  removed, changed; `loosens` when a deny/ask is removed, disabled,
  loosened or its selectors/except/classes changed — conservative); effect
  level: `decideRow` on base and draft over one snapshot, grouped
  `{from, to, count, examples≤10}`; Core unreadable → `unread`, rule level
  still shown.
- Page `web/src/components/airlock-rules.ts`: textarea, Check, the
  difference with loosening marked, Apply only for a checked, unchanged
  draft; broken: Accept/Reset on a second press; presets "add to draft".
- Removal: form routes and handlers, template → link to `app`,
  `oauth.Rules` → `View()` only; repoguard map updated.
- `config.yaml` 0.24.0-dev; CHANGELOG; `docs/rules.md:23-58`, `:136-150`.
- Left for 4-6: the policy-file notice lives only on the form page
  (`serve.go:135-142`, `:326`) and must move to the app; `form-action`,
  `'unsafe-inline'`; the oauth entry in the repoguard map.

### Guards (`cmd/ha-airlock`; bite in brackets)

1. Apply by JSON → next real call decided by the new set; `applied`
   record names `check`'s hash. [Apply answers 200 without the store.]
2. Stale base → 409; hash, file, audit count unchanged. [Base check dropped.]
3. `check` writes nothing, valid or invalid. [`check` calls Apply.]
4. Removed / disabled / excepted deny → `removed`, `loosens:true`.
   [`loosens` constant false.]
5. Loosening apply without matching `shown` → 409. [Comparison dropped.]
6. Broken: accept by JSON runs calls again, `accepted` record; wrong
   `shown` 409; reset in order 409. [Accept ignores `shown`.]
7. `/rules`, `/rules/accept`, `/rules/reset` 404.
8. Rules body >64 KiB applied, >1 MiB 413, halt still 64 KiB.
   [Per-route limit removed.]
9. 403 without admin/token on all five (route walk).
10. Bundle: `app.js` posts check and apply, draws Apply/Accept/Reset.
11. (effect level) the cell equals the gate after Apply. [Draft/base swapped.]

### Unverified

Cost of N clients × two decisions per snapshot (ADR :443: 99/109 ms for
one list); the effect level covers entities only (tools without entity
target appear at rule level only); whether oauth can drop its rulestore
import; `ErrBroken` on apply → 503 (form said "Nothing changed").

### The owner's decisions

(2026-11-30)

1. **Difference:** rule level plus effect level (recommended).
2. **Loosening:** apply of a loosening draft carries `shown`, the
   checked draft's hash; else 409 (recommended).
3. **Editor:** JSON textarea now; the sentence editor is a later slice
   (recommended).
4. **Split:** one PR — *not* the recommendation. The coordinator
   recommended 3c-1 (store, routes, rule level, page, forms out) and 3c-2
   (effect level, new presets) for a smaller review on a security path;
   the owner chose one PR.
5. **Preset "control lights and switches":** `allow` for all clients
   (recommended, the ADR's wording).
6. **Preset insertion:** added to the draft, then check and apply
   (recommended; one write path).
7. **Clients in the effect difference:** approved clients only
   (recommended; as In force).

## Slice 5 — fact note and plan (Fable, 2026-11-30)

Read at d914580; nothing run; the plan is inferred.

### Facts (read)

- ~145 literal page strings in `web/src/app.ts` and `web/src/components/*.ts` (regex count).
- Server errors: `{"error": "<English>"}` (`internal/panel/api.go:289-296`), shown verbatim (`web/src/api.ts:53-62`). 51 `writeError`/`refuse` sites; ~12 append a wrapped error from `rules`, `rulestore`, `changes` or Core (`draft.go:109-248`, `changes.go:182-184`, `inforce.go:269`, `api.go:260`).
- Plain-text refusals: `guard.go:135`, `bundle.go:168`.
- Notices: English sentences built in `cmd/ha-airlock/serve.go:135-142`, `panel.Config.Notices []string` (`api.go:72`, `:213`), drawn at `app.ts:172`.
- Approval sentence: English, built in the catalogue (`catalog/control.go:73`, `helpers.go:811/856/874`, `registries.go:453/485/603/860`, `gate.go:354`); written to the audit log as `Result` (`approval/approval.go:318`).
- `stop` in what-if/in-force is the gate's closed decision token (`inforce.go:70`, `whatif.go:114`, `gate.go:241-402`).
- Audit rows show `event`, `decision`, `result` as recorded (`airlock-audit.ts:212-229`).
- Shell: fixed `<html lang="en">` (`bundle.go:137`), rendered per request.
- Three `time()` helpers print UTC ISO (`airlock-audit.ts:24`, `airlock-changes.ts:9`, `airlock-clients.ts:23`).
- Core forwards `Accept-Language` to the App (`core/homeassistant/components/hassio/ingress.py:28-37`, `:263-267`).
- Frontend order: stored language, `navigator.languages`, `navigator.language`, `en`, base-tag fallback (`frontend/src/util/common-translation.ts:59`, `:102-130`).
- Ingress user id: `X-Remote-User-Id` (`guard.go:22`, `:73`).
- Stores are single files under `dataDir` (`serve.go:193-212`); smallest pattern `internal/halt/halt.go:59-74`.
- OAuth wait/error pages: Go templates, `lang="en"` (`internal/oauth/http.go:312-323`), five English errors (`:110-163`); no Ingress, no user id, no script.

### Plan (inferred)

- `web/src/i18n/en.ts` (`as const`, flat dotted keys, `{name}` placeholders), `de.ts` typed `Record<keyof typeof en, string>`, `i18n/index.ts` with `t()`, language, one `formatTime`.
- `internal/panel/messages.go`: `type Key string`, one constant per message; errors `{key, params, error: <English>, detail}`; `Notices` → `[]panel.Notice{Key, Params}`; page falls back to `error`.
- Language: `internal/prefs` (`dataDir/preferences.json`), `GET`/`POST api/v1/preferences`; shell writes `<html lang>`.
- Sub-PRs, each bumps `config.yaml`: 5-1 page strings + TS guard; 5-2 server keys + Go guards; 5-3 prefs, switch, resolution; 5-4 approval sentence; 5-5 OAuth pages.

### Guards (bite in brackets)

- `tsc` in `make web-check`: key sets equal [delete a key from `de.ts`].
- repoguard: every `panel.Key` constant is in `en.ts` [delete it from `en.ts`].
- repoguard: `writeError`/`Notice` take only `Key` constants [a literal at one site].
- `cmd/ha-airlock` route walk: every error answer carries a known `key` [drop `key` in `writeError`].
- `cmd/ha-airlock`: stored `de` for user A → `lang="de"` for A, `en` for B [remove the `Prefs` line in `newSidebar`; nil `Prefs` errors in `panel.New`].
- `cmd/ha-airlock` (5-4): parked call under `de` shows German, audit `Result` stays English, argument text never changes the sentence [render the stored `Summary`].

### Unverified

- Companion app webview's `Accept-Language` / `navigator.language`; `Accept-Language` through the Supervisor hop; exact string count; German noun forms for `d.noun`/`r.noun`; UTC → local time (a behaviour change, undecided).

### The owner's decisions (2026-11-30, each the recommended option)

1. **Approval sentence.** The server renders it: the catalogue declares a form plus nouns; Go renders `en` (audit, MCP) and `de` (page).
2. **Language.** The server resolves it per Home Assistant user: stored setting, then `Accept-Language`, then `en`. This replaces decision 4's `navigator.language`.
3. **Errors.** ha-airlock's own sentences become keys; wrapped causes stay English as `detail`.
4. **OAuth pages.** In scope as 5-5, by `Accept-Language` matched against `{de, en}` only, never reflected; rendered in Go from the catalogue of decision 1.
5. **Times.** One `formatTime` via `Intl.DateTimeFormat` in the resolved language and the browser's time zone; UTC in the tooltip. A visible behaviour change, so it gets a CHANGELOG entry.

# Remote profile slice: plan (phase 5, `CONCEPT.md` §10)

Planned by Fable on 2026-12-10. The coordinator checked the plan's
load-bearing code claims at `rulestore.go:110-118`, `rules.go:196-204`
and `gate.go:503-525`. HA source read at core `7cabde12812`. Nothing has
been measured on 172.18.4.36 yet.

## 1. What the remote profile lacks today

### Measured from the code

- **Transport and assignment are built.** There is one listener behind the owner's proxy (ADR 0004). The profile belongs to the grant (`internal/oauth/store.go:240-242`, `:407`) and reaches the gate through `internal/mcpserver/server.go:46-47` and `internal/gate/gate.go:367`. No separate remote listener is needed. The bullet at `CONCEPT.md:405` is stale.
- **Four code floors exist for remote, all before the rules:**
  - R3: `gate.go:506`
  - R4: `gate.go:512`
  - text endpoints (raw logs): `gate.go:518`
  - recorded reads of `device_tracker` / `person`: `gate.go:152`, `:781-800`. Only `history_read` and `statistics_read` declare `Recorded` (`internal/catalog/history.go:58`, `:382`).
- **Rate limit:** 30/min for remote, 60 for local (`gate.go:154`).
- **The first-start preset opens R0 to remote.** "Read everything" has no client selector (`internal/rulestore/rulestore.go:110-118`), and an empty selector applies to every caller (`internal/rules/rules.go:196-204`). The named presets "Control lights and switches" and "Configure helpers" (`rulestore.go:141-160`) apply to remote too.
- **R2 "blocked" (§4) is not in code.** ADR 0018 decision 4: "R2 for a remote client is held by the rules alone".
- **R1 "allowlist only, sensitive domains blocked" is not in code.**
- **"Redacted harder" is not built.** `redact.JSON` takes no profile (`internal/redact/redact.go:51`, called at `gate.go:1099`). Only `latitude` and `longitude` are removed (`redact.go:28-32`).
- **`states_get` has no presence floor** (`internal/catalog/entities.go:147-166`).
- **`logbook_events` has none either** (`internal/catalog/diagnostics.go:133-145`).
- **Page and docs:** `stop.remote_profile` names only system actions (`web/src/i18n/en.ts:513`). `docs/connecting-a-client.md:66-68` understates the floors.

### Read at core `7cabde12812`

- A tracker's state is the zone name, `home` or `not_home` (`homeassistant/components/device_tracker/entity.py:340-354`), with an `in_zones` attribute (`:362-366`).
- A zone's state is the number of persons in it (`components/zone/__init__.py:562-564`). Its attributes are `persons` and `device_trackers` (`:638-646`).
- The logbook treats only `counter`, `image` and `proximity` as continuous (`components/logbook/const.py:15`, `helpers.py:301-311`). So tracker, person and zone changes are logbook rows.

### Inferred, not measured

- `logbook_events` serves a remote client the zone changes of trackers and persons.
- Under the preset, a remote client reads `system_log_list`, `repairs_list_issues`, `config_entries_list`, `trace_list` and `app_list`.

## 2. Recommended slice

**ADR 0023, "The remote profile is closed in code and opened by rules that name it".** The presence floor is PR 1 because it is served today under the first-start rule set.

- **Better than the comparison targets?** ha-mcp and Core's `mcp_server` have no notion of where a client is used. Here a `remote` client can never reach system actions, files, raw logs, configuration or presence, and it reads nothing until a rule names it.
- **Better than before?** Today `remote` differs from `local` by four floors and a rate limit. After this slice each remote promise in §4 is a code path with a guard, or is struck from §4.
- **Right cut?** One ADR and four PRs. The profile floors move into one function over one declaration. There is no new listener, no new auth and no new approval channel. Out of scope:
  - quantity limits
  - push approval
  - the AppArmor allowlist
  - `check_config` F6
  - the ADR 0016 lows
  - the `redact.LogLines` low

## 3. Decisions

| # | Question | Options | Choice | Made |
| --- | --- | --- | --- | --- |
| D1 | Does a rule without a client selector apply to remote? | (a) yes, as today; (b) preset scoped to `local`; (c) remote only by rules naming `profile: remote` or the client | (c) | **owner chose** (2026-12-10) |
| D2 | R2 for remote | (a) rules alone; (b) code floor | (b) | by default (recommendation) |
| D3 | Presence domains | (a) tracker, person; (b) + `zone`; (c) + `proximity` | (c) | by default (recommendation) |
| D4 | Tools bound by the presence floor | (a) `Recorded` only; (b) every read naming or returning those domains, by declaration | (b): named ids are refused, listed rows are left out and counted | by default (recommendation) |
| D5 | `logbook_events` for remote | (a) refuse whole; (b) require `entity_ids`, refuse presence ids, drop presence rows (entity or context entity) | (b), or (a) if the row fields are not cleanly readable | by default (recommendation) |
| D6 | Presence outside those domains (occupancy/presence `binary_sensor`, geocoded sensors) | (a) owner's rules; (b) device-class floor | (a) | **owner chose** (2026-12-10) |
| D7 | "Redacted harder" | (a) strike from §4; (b) drop presence keys for remote; free-text diagnosis tools local only | (b) | by default (recommendation) |
| D8 | R1 sensitive domains for remote | (a) rules; (b) what waits for approval locally (garage/door/gate covers, gas valves, ADR 0010) is refused for remote | (b) | by default (recommendation) |
| D9 | Removed predecessor's rows under a registered id | (a) leave; (b) cut at the registry's `created_at` | (b) if `created_at` is readable, otherwise documented as open | by default (recommendation) |
| D10 | Page | form states what remote can never do; one stop key per floor; notice for a remote grant no rule names | as stated | by default (recommendation) |
| D11 | Zone change on the test instance for measuring | `device_tracker.see` on 172.18.4.36 | allowed | test instance free |

## 4. PRs

**PR 1: presence floor and ADR 0023 (0.73.0-dev)**

- Files:
  - `docs/adr/0023-*.md`
  - `internal/catalog/catalog.go` (declaration), `entities.go`, `diagnostics.go`
  - `internal/gate/gate.go` (one `profileFloor` instead of `:503-525`, `:781`), `filter.go`
  - `docs/rules.md`, `docs/tools.md` (generated), CHANGELOG
- Guards (in `cmd/ha-airlock`):
  - `TestRemoteClientReadsNoPresenceNow`. Bite: drop `zone` from the domain list or from the declaration.
  - `TestRemoteLogbookCarriesNoPresenceRow`. Bite: let a row through by `context_entity_id`.
  - Catalogue guard: every tool that returns entity states declares the floor. Bite: a new tool without it.
- Measure: move a tracker between two zones. As a remote client, before and after: `logbook_events`, and `states_get` on `zone.home`, the person and the tracker. Controls: a local client gets the rows, and a `light` is served to remote.
- Unverified: the logbook row field names (`processor.py`), the `proximity` shape.

**PR 2: remote decided only by rules that name it; R2 and sensitive-R1 floors (D1, D2, D8). D1 decided (c).**

- Files:
  - `internal/rules/rules.go` (`applies`), `rulestore.go`, `gate.go`
  - `internal/panel/draft.go`, `inforce.go`, `whatif.go`
  - `web/src` (rule form, i18n)
  - `docs/rules.md`, `docs/connecting-a-client.md`, CONCEPT §4, the CLAUDE.md state paragraph
- Guards:
  - The preset decided for both profiles. Bite: remote R0 under the preset.
  - `TestARemoteClientIsRefusedR2WhateverTheRules`.
  - `TestRemoteControlOfAGarageIsRefused`.
  - What-if and in-force views agree with the gate.
- Measure:
  - Under the preset, a remote grant is refused every tool, with a `deny` audit record each.
  - With a `profile: remote` rule for `light`, `states_get` on the light is served.
  - `input_boolean.ha_airlock_test` toggles under `ask`.
- Unverified: how existing remote grants are presented on upgrade.

**PR 3: harder redaction and local-only diagnosis text (D7)**

- Files: `internal/redact` (a profile-aware key set from `gate.go:1099`), the declarations for `system_log_list`, `repairs_list_issues` and `trace_list`, docs.
- Guards:
  - A remote result has no presence keys. Bite: remove one key.
  - Declared local-only equals refused, as an exhaustive loop over the catalogue.
- Measure: the remote and local result for one entity, side by side.

**PR 4: page, D9, close-out**

- Files: `web/src/components/airlock-clients.ts`, i18n, `history.go` (D9), notes, CONCEPT §9 (stale bullet), §10 phase 5 marked built.
- Measure:
  - Screenshots of the approval form.
  - For D9, a deleted and recreated helper with the same id.
- Unverified: `created_at` in the registry answer.

## 5. Home Assistant behaviour the plan depends on

| Behaviour | Status |
| --- | --- |
| Tracker state, `in_zones` | read, `device_tracker/entity.py:340-366` @ `7cabde12812` |
| Zone head count, `persons` / `device_trackers` | read, `zone/__init__.py:562-564`, `:638-646` |
| Logbook does not exclude presence | read, `logbook/const.py:15`, `helpers.py:301-311`; served **unverified** |
| Logbook row fields for entity and context entity | **unverified** |
| Person `source`, `gps_accuracy` | **unverified** |
| Registry `created_at` in get | **unverified** |
| Geocoded sensor, proximity shapes | **unverified** |

## 6. PR 1 as built (2026-12-10)

- **Fable read the logbook rows** at core `7cabde12812`
  (`processor.py:382-417`, `:503-548`; `automation/logbook.py:38-49`;
  `zone/trigger.py:184`; `logbook/services.py:29-36`): free text in
  `message`, `source`, `name` and `context_message` / `context_source` /
  `context_name` can name a zone; `context_entity_id` + `context_state`
  carry a person's zone under a light's row. With `entity_ids`, Core
  emits only those entities' rows and context rows feed `context_*`
  only (`queries/entities.py:76-138`). Proximity has no entity domain,
  only sensors of its platform (`proximity/__init__.py:121`,
  `sensor.py:29-61`). Person: `person/entity.py:229`, `:257-273`.
- **Built:** `profileFloor` (R3, R4, text, Whole without `Rows`);
  `presence` (domains + platform `proximity`); the floor in `Decide`
  (named, every class) and `itemDecision` (lists); `Shape.Rows` and the
  gate's `rows` rebuild for the logbook. ADR 0023. Decisions in
  `notes/decisions.md`.
- **Fable hunt (7bf55e7):** high `trace_list` zone text → `LocalOnly`
  with `system_log_list`, `repairs_list_issues`; medium the logbook cut
  before the floor → the gate cuts after it; lows: unregistered entry
  kept → left out, audit count for a Whole list → set; the in-force
  view's bare deny → PR 4. Citations ok. All with bite proofs.
- **Still unverified:** the measurement of §4 PR 1 on the test
  instance. PR 3 shrinks to the presence keys of a remote result.

## 7. PR 1 measured served (2026-12-10, test instance, App 0.73.0-dev)

Rule set in force: "Read everything" (read, diagnose) for every client,
as the first start's. Two OAuth clients, `local` and `remote`. Set-up:
zone `zone.airlock_work` created (`zone/create`), a legacy tracker
`device_tracker.airlock_probe` moved into it and out again with
`device_tracker.see` (state `Airlock Work`, then `not_home`), and
`input_boolean.ha_airlock_test` toggled.

| Call | remote | local (control) |
| --- | --- | --- |
| `states_get` light, `zone.home`, `zone.airlock_work`, person, two trackers | the light only; five listed `missing`; audit `filtered`, omitted 5 | all six, with zone names, `persons`, `source` |
| `logbook_events` tracker, zone, test helper | the helper's entry only, rebuilt (`context_*` of the call kept, no text); omitted 1 | the tracker's `not_home` entry and the helper's |
| `logbook_events`, limit 50, no ids | 23 entries, none of a presence entity, no `message`/`source`; omitted 1 | 24, the tracker's among them |
| `history_read` tracker | `remote_profile` ("tells where someone is") | `unregistered` (a legacy tracker has no registry entry, ADR 0022) |
| `trace_list`, `system_log_list` | `remote_profile` | allowed |

- **Negative control:** the same rule set and the same Home Assistant
  give the local client every presence entity; only the profile
  differs, so the floor is what leaves them out.
- **Not performed:** the audit chain's verification. The page's audit
  interface re-encodes the records, so their hashes cannot be
  recomputed from it; `ha-airlock audit verify` needs the file in the
  App's data directory.
- **Left on the test instance:** `zone.airlock_work`,
  `device_tracker.airlock_probe`, two OAuth clients of this run.
- **Next:** PR 2 (D1, D2, D8).

## 8. PR 2 as built (2026-12-10, 0.74.0-dev)

- **D1:** `rules.Clients.applies` returns `to.Profile == ProfileLocal`
  for empty clients. Tests that read as remote under "Read everything"
  now add `readEverythingRemote` (`cmd/ha-airlock/serve_test.go`).
- **D2:** `profileFloor` case `tool.Tier == catalog.R2`; `classFloor`
  at the head of `gate.Decide` (configure, system, files classes).
- **D8:** `Decide` holds `remote_profile` for a non-local control of a
  `rules.Guarded` entity, behind the rules' deny.
- **Page:** "every local application", both profiles offered in the
  rule form, presets' descriptions, generic `stop.remote_profile`.
- **Docs:** `docs/rules.md` (Whom a rule applies to; What no rule
  opens), `docs/connecting-a-client.md`, `CONCEPT.md` §4, ADR 0023
  decisions 7–9, `CLAUDE.md` state.
- **Guards** (four bites run, each red, restored green):
  `TestThePresetOpensNothingToARemoteClient`,
  `TestARemoteClientIsRefusedR2WhateverTheRules`,
  `TestRemoteControlOfAGarageIsRefused`, the remote cases of
  `TestServedInForceDecidesAsTheGateDoes`.
- **Fable hunt:** high — D1 as first built kept a `deny` without
  clients from remote, so a stored "deny for all" stopped holding a
  remote client opened by its own rule; fixed test-first (`applies`
  takes the bound effect; deny binds every caller). Medium —
  `classFloor`'s system and files cases dead: cut to `configure:*`.
  Lows: hold behind the rules' deny now pinned; order before
  `forwards` left. Stale "every client" in older tests' names and
  ADR 0007:62 (landed, amended by ADR 0023 decision 7) left.
- **Decided by default:** eight lines in `notes/decisions.md`.
- **Still to measure** (§4 PR 2): under the preset a remote grant is
  refused every tool with a `deny` record; with a `profile: remote`
  rule for `light`, `states_get` on the light is served;
  `input_boolean.ha_airlock_test` toggles under `ask` for remote.

## 9. PR 2 measured served (2026-12-10, test instance, App 0.74.0-dev)

App updated from 0.73.0-dev in the store. Two OAuth clients approved,
`local` and `remote`. Audit sequence numbers from the page's audit
interface.

**Rules without `clients`** (the four of the test instance: "Read
everything", the test helper's control, dashboards `ask`, files):

| Call | remote | local (control) |
| --- | --- | --- |
| `states_get` light, `entities_list`, `logbook_events`, `input_boolean_turn_on` test helper, `dashboard_list`, `cover_open_cover` garage | refused, `deny` "no rule allows it", no rule named (338–342, 344) | served under `read-everything` / `ctrl-test` (345–351); the garage `deny`, no rule (352) |
| `config_file_list` | `remote_profile` (343) | served under `files-m5` (351) |

**Five rules added** (applied through the page, removed afterwards; the
hash back to `454b1481…`): `profile: remote` read of domain `light`
`allow`; `profile: remote` control of the test helper `ask`; `profile:
remote` control of `cover.garage_door` `ask`; `profile: remote`
`configure:helper` `ask`; read of `light.kitchen_lights` `deny` without
clients.

| Call (remote) | Result | Audit |
| --- | --- | --- |
| `states_get` `light.bed_light` | served | 354 `allow`, `m-remote-light` |
| `states_get` `light.kitchen_lights` | `missing` | 355 `filtered`, `m-deny-kitchen` |
| `states_get` the test helper | `missing` (no remote read rule) | 356 `filtered` |
| `cover_open_cover` `cover.garage_door` (class `garage`) | refused, lock minimum | 357 `remote_profile` |
| `input_boolean_create` | refused, local only | 358 `remote_profile` |
| `input_boolean_turn_off` the test helper | parked, approved on the page, run: `on` → `off` read in Core | 359 `ask`, 360 `action_approved`, 362 `ask` ok |

- **Negative controls:** the local client under the same rules is
  served what the remote one is refused (D1); the garage and the
  helper-creating rules have the same shape (`profile: remote`, `ask`)
  as the test helper's, which parked, so the floor and not a missing
  match refuses them (D2, D8); the local client also misses
  `light.kitchen_lights` (363, `m-deny-kitchen`), so the deny without
  clients binds both profiles.
- **Not performed:** the audit chain's verification (as §7).
- **Left on the test instance:** the test helper `off`; two OAuth
  clients of this run.
- **Next:** PR 3 (presence keys of a remote result, D7).

## 10. PR 3 as built (2026-12-10, 0.75.0-dev)

- **Fable read** at core `7cabde12812` (lines in ADR 0023 decision 10):
  the presence attributes of person, tracker, companion-app tracker and
  zone, and travel-time sensors' `origin` / `destination` as `"lat,lon"`
  of a tracker. Inferred, not in Core: the companion app's geocoded
  sensor's `Location`.
- **Built:** `redact.JSON(raw, keys...)` replaces whole-named keys
  besides its own set; `redact.PresenceKeys`; the gate's
  `withheldKeys(caller)` passes them for every profile but `local`, at
  the one `finishCleaned` that serves Home Assistant data (R2's and R4's
  `finish` calls are floored for remote).
- **Guard:** `TestRemoteResultCarriesNoPresenceKey`; bites `speed`
  dropped and the keys not passed, each red, restored green. The second
  PR 3 guard stands from PR 1 (`TestEveryLocalOnlyToolIsRefusedToARemoteClient`).
- **To measure** (test instance, 0.75.0-dev): one sensor carrying
  `origin`/`in_zones` (a template with attributes, or `states` set over
  REST), `states_get` as remote and as local side by side; the audit's
  redaction count.
- **Fable read of the diff:** no path around the keys (approvals keep
  no profile and rerun through the gate; errors pass `redact.String`).
  Lows taken: `finish` takes the keys as a parameter of its own, R2's
  and R4's callers pass `nil` with the floor named; the reason for
  leaving `source` corrected to a stated gap (a media player's input);
  citations narrowed (`mobile_app/device_tracker.py:53`,
  `const.py:70-73`; `location_name` is a property). The empty profile
  pinned by `TestOnlyALocalCallerKeepsPresenceKeys` (`internal/gate`).

## 11. PR 3 measured served (2026-12-10, test instance, App 0.75.0-dev)

App updated from 0.74.0-dev in the store. Two OAuth clients approved,
`local` and `remote`. One rule added through the page and removed
afterwards (the hash back to `454b1481…`): `profile: remote` read of
`sensor.ha_airlock_presence_probe` `allow`. The sensor was set over
`POST /api/states` with seven presence keys and two others, and
deleted afterwards.

`states_get` on the sensor:

| Attribute | remote (audit 368, `m-remote-probe`) | local (audit 369, `read-everything`) |
| --- | --- | --- |
| `origin`, `destination` | `[redacted]` | `"52.5200,13.4050"`, `"48.1371,11.5754"` |
| `in_zones`, `location_name` | `[redacted]` | `["zone.home"]`, `"home"` |
| `gps_accuracy`, `speed` | `[redacted]` | `5`, `3` |
| `time_zone`, `unit_of_measurement`, `friendly_name`, state | kept | kept |
| Audit result | `ok: 450 bytes, 6 redactions` | `ok: 433 bytes, 0 redactions` |

- **Negative controls:** the local client reads the same entity under
  the same Home Assistant state with every value and zero redactions,
  so the profile and not the state removes the keys; `time_zone` keeps
  its value for remote, so a key holding `zone` in part is not taken.
  The audit count equals the six keys shown removed.
- **Not performed:** `history_read` on the sensor; a state set over
  REST has no registry entry, and the tool refuses it for both
  profiles as `unregistered` (370, 371). The keys are removed at the
  same `finishCleaned` for every tool that serves Home Assistant data
  (§10); served, that is measured for `states_get` only. The audit
  chain's verification (as §7).
- **Left on the test instance:** two OAuth clients of this run.
- **Next:** PR 4 (page D10, D9, close-out).

## 12. PR 4 as built (2026-12-10, 0.76.0-dev)

- **D10 built:** the approval form states what remote never reaches when
  `remote` is chosen; the list of approved applications marks a remote
  grant no rule in force opens (`unopened`, from `rules.Opens` over the
  rule set in force); the rule form notes a rule naming `remote` with a
  class closed to it (`local_only` from `rules.Class.LocalOnly`). The
  profile floor's audit result names the floor; the decision stays
  `remote_profile` (`notes/decisions.md`).
- **Guards:** `TestThePageMarksARemoteGrantNoRuleOpensTo`
  (`cmd/ha-airlock`), bite the mark set false: red ("under rules for
  every client: map[local:false remote:false]"), restored green.
  `TestOpensCounts…` (`internal/rules`); the floors' results asserted in
  the existing remote tests.
- **D9 not built** (Fable read at core `7cabde12812`, lines in ADR 0023
  Open): `config/entity_registry/get` carries `created_at` as float
  seconds, but a helper deleted and created again under the same name
  gets its deleted entry back with the old `created_at`; migrated
  entries have the epoch; the history's start state and the statistics'
  realigned periods, `change` and `sum` reach before a cut start. A
  sound cut needs ha-airlock's own record of removals: an ADR of its
  own. Measurement for D9 dropped.
- **Close-out:** CONCEPT §9's stale bullet on the remote listener
  removed; §10 phase 5 marked built.
- **Fable read of the diff:** no high, no medium; gate decisions
  unchanged, `LocalOnly` equals the classes the gate floors. Two lows
  kept as stated: the mark is one-directional (marked ⇒ refused every
  call; unmarked does not prove a call is served, as a named rule's
  subject or an unnamed deny may still refuse), and the rule form's note
  covers a rule naming the profile, not one naming a client.
- **To measure** (test instance, 0.76.0-dev): headless page — the
  approval form's note with `remote` chosen; a remote grant marked under
  the test instance's rules and unmarked under a `profile: remote` rule;
  the rule form's note. A floor's audit result named.

## 13. PR 4 measured served (2026-12-11, test instance, App 0.76.0-dev)

App updated from 0.75.0-dev in the store. The page read headless
(Chromium headless shell, `playwright-core`, German, cookie
`ingress_session` from the Supervisor's `/ingress/session`); nothing
on it was pressed but selects, a rule-row link and a draft checkbox,
and the draft was dropped with the browser.

| Point | Measured | Negative control |
| --- | --- | --- |
| Approval form, a waiting client (code `WSUP-MUM7`), `remote` chosen | `clients.note.remote` shown below the approve-only note | `local` chosen: only the approve-only note |
| Approved applications under the test instance's four rules (no `clients`) | 5 of 30 grants marked `clients.unopened`; the API says `unopened: true` for exactly the 5 remote grants | the 25 local grants unmarked |
| Same list with `profile: remote` read of domain `light` `allow` added (hash `c82bd30b…`) | 0 marked | — (the rule is the only difference) |
| Rule form, that rule (`remote`, `read`) | no `rules.form.remote_closed` | — |
| Same form, `Helfer ändern` (`configure:helper`) ticked | note shown | profile switched to `local`, same classes: note gone |

Remote calls with a new `remote` client, audit result (decision
`remote_profile` for each):

| Tool | Audit | Result |
| --- | --- | --- |
| `config_file_list` | 376 | `refused: a read of configuration files` |
| `input_boolean_create` | 377 | `refused: a change of configuration` |
| `backup_create` | 379 | `refused: a system action` |
| `supervisor_log_read` | 381 | `refused: a raw log` |
| `system_log_list` | 382 | `refused: a diagnosis whose text can name where someone is` |

- **Negative control:** a `local` client's `config_file_list` under
  the same rules is served (380, `allow`, `files-m5`), so the profile
  and not the rules refuses the remote call.
- **Not performed:** the floor named for "a list whose items cannot be
  told apart" (no call made); the audit chain's verification (as §7).
- **Left on the test instance:** rules back at `454b1481…`; two OAuth
  clients of this run; the waiting request expired unanswered.
- **The remote profile slice is done.** Open: D9 (its own ADR, §12),
  the in-force cause for a presence item (`notes/decisions.md`).

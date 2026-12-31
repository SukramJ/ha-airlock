# ADR 0023 — The remote profile is closed in code and opened by rules that name it

Status: accepted, 2026-12-10. Phase 5 of `CONCEPT.md` §10, the remote
profile. The plan with the options is
[`notes/remote-profile-plan.md`](../../notes/remote-profile-plan.md) §3,
D1–D11; the owner chose D1 and D6, the rest is decided by default
(recommendation), `notes/decisions.md`. Home Assistant's behaviour was
read by Fable at core@`7cabde12812`; paths under `components/` are below
`homeassistant/` of Core. Nothing of it was measured on a live instance
before this ADR; the measurements are the plan's, per PR.

## Context

- **The profile is the grant's** (`internal/oauth/store.go:240-242`,
  `:407`) and reaches the gate with every call; there is one listener
  behind the owner's proxy (ADR 0004). No new transport is needed.
- **Four floors held a remote client before this ADR**, each in its own
  branch of the gate: system actions (ADR 0018), configuration files
  (ADR 0020), raw logs (ADR 0022, decision 9), and the history of a
  `device_tracker` or `person` (ADR 0022, decision 6). Everything else
  was the rules', and the first-start rule set reads everything for
  every client, remote included.
- **Where someone is lives in four kinds of entity.** A device tracker's
  state is its location name, `home`, `not_home` or a zone's name, with
  `in_zones` and, for a GPS tracker, coordinates and `gps_accuracy`
  (`components/device_tracker/entity.py:340-372`, `:505-547`). A
  person's state is its source tracker's (`components/person/entity.py:229`),
  with `in_zones`, `source`, `user_id` and coordinates (`:257-273`). A
  zone's state is how many persons are in it, and its attributes name
  them as `persons` and `device_trackers`
  (`components/zone/__init__.py:562-564`, `:638-647`). The proximity
  integration sets up only its sensor platform
  (`components/proximity/__init__.py:121`): a nearest sensor whose
  state is the nearest tracked entity's name
  (`components/proximity/coordinator.py:424-440`), and distance and
  direction sensors (`components/proximity/sensor.py:29-61`). There is
  no entity of a `proximity` domain, although the logbook names one
  (`components/logbook/const.py:15`).
- **The logbook carries presence beyond its row's entity.** A row of
  `logbook/get_events` is about `entity_id` with its `state`
  (`components/logbook/processor.py:382-391`); its cause is added as
  `context_entity_id` and `context_state` (`:507-509`), as
  `context_domain`, `context_service` and `context_event_type` for a
  service call (`:520-522`), and for an event of a logbook platform as
  `context_name`, `context_message` and `context_source` too
  (`:529-546`). A platform's row is the dictionary the platform returns
  (`:396-402`): an automation's carries `message` and `source`, its
  trigger (`components/automation/logbook.py:38-49`), which for a zone
  trigger reads "*person* entered *zone*"
  (`components/zone/trigger.py:184`). `logbook.log` writes any name and
  message under any entity id (`components/logbook/services.py:29-36`).
  So a light's row can say that a person arrived at work, by its
  context or in free text.

## Decision

1. **The floors by profile are one function, before the rules.**
   `profileFloor` (`internal/gate/gate.go`) refuses a client of a profile
   other than local, as `remote_profile`, what only the local profile
   reaches: R3, R4, a tool declaring a text endpoint, a tool declared
   `LocalOnly` (decision 5), and a list whose items are not one subject
   each and that does not declare its rows (decision 3). A new floor is a case there, not a new branch.
2. **Presence is closed to the remote profile, whatever the rules say**
   (D3 (c), D4 (b)). An entity tells where someone is when its domain is
   `device_tracker`, `person` or `zone`, or its platform is `proximity`
   (`presence`, `internal/gate/gate.go`). For a remote client:
   - a named subject that tells where someone is stops the call as
     `remote_profile`, held as the gate's other stops behind the rules'
     deny (`Decide`), for every tool and every class — `history_read`
     and `statistics_read` among them, which replaces ADR 0022's
     floor of decision 6 for tracker and person;
   - an item of a filtered list about such an entity is left out, as an
     item the rules deny is (`itemDecision`): `states_get` lists it as
     missing, like one that does not exist, and the audit counts it.
   The pages that show what a call would meet decide through the same
   two functions, so they show the floor.
3. **A list whose entries are not one subject each is rebuilt for a
   remote client** (D5 (b)). The tool declares `Shape.Rows`: the keys
   holding entity ids, the entry's own first, and the keys kept. The
   gate leaves out an entry about no entity, one whose ids name an
   entity that tells where someone is, and one whose ids name an entity
   the entity registry does not hold — the recorder keeps a removed
   proximity sensor's entries, and without its entry its platform cannot
   be read — and rebuilds every other from the kept keys alone. Only
   then is the list cut to the call's `limit` (`Shape.Limit`): a cut
   before would let `truncated` tell that a left-out entry came first,
   and a window bisected on it would give every arrival. The audit
   counts what was left out. The logbook keeps `when`, `entity_id`, `state`,
   `context_entity_id`, `context_state`, `context_event_type`,
   `context_domain` and `context_service`; free text — `name`,
   `message`, `source`, the `context_*` texts and whatever a platform
   adds — never reaches a remote client, because it cannot be read
   cleanly. A Whole list without `Rows` is refused to a remote client
   before it runs, and the filter refuses it again should it come. The
   plan's requirement that a remote logbook call name `entity_ids` is
   dropped: an entry about no entity is left out instead, which bounds
   the answer the same way without a refusal.
4. **Presence outside those kinds is the owner's rules'** (D6 (a), owner
   chose): an occupancy `binary_sensor`, a geocoded sensor, a template
   that copies a zone. The gap is stated in `docs/rules.md`.
5. **A diagnosis whose text can name where someone is, is local only**
   (part of D7 (b), brought forward from PR 3). `trace_list` returns
   each run's trigger description, for a zone trigger "*person* entered
   *zone*" (`components/automation/trace.py:48`,
   `components/zone/trigger.py:184`); `system_log_list` and
   `repairs_list_issues` return free text of every integration. They
   are declared `LocalOnly` and refused to a remote client before the
   rules.
6. **Further decisions of this slice**, built in the PRs named under
   Order of building: a remote client is decided only by rules that name
   `profile: remote` or the client (D1 (c), owner chose); R2 is closed to
   remote in code (D2 (b)); a control that waits for an approval locally
   because of its device class (garage, door and gate covers, gas
   valves, ADR 0010) is refused to remote (D8 (b)); a remote result
   loses presence keys (D7 (b)); the page states what remote can never do (D10).
7. **Whom a rule applies to** (D1 (c), built in PR 2). A rule whose
   `clients` names neither a profile nor a client opens to a caller of
   the local profile only: its `allow` and its `ask` count for no other
   (`rules.Clients`). Its `deny` binds every caller, so that "deny this
   for every client" still holds a remote client that a rule naming it
   opened. A caller of any other profile, and one without a profile, is
   opened to only by rules that name its profile or the client. The
   first start's rule set and the page's presets therefore open nothing
   to a remote client: until a rule names it, every call it makes is
   refused by no rule and recorded as `deny`. A stored rule set is not
   migrated: its openings without clients stop reaching remote clients
   when the version is installed, and its denials keep binding them, so
   the change closes and never opens.
8. **R2 is closed to the remote profile twice** (D2 (b), built in PR 2).
   `profileFloor` refuses a tool of R2 by its tier before the rules, as
   it refuses R3 and R4; `classFloor`, at the head of `Decide`, refuses a
   `configure:*` class to a non-local caller, so that the in-force view
   and the openings of step 7, which decide a class over an entity
   through `Decide`, show the floor the gate holds. No rule is refused for naming the remote profile with one
   of those classes: it decides nothing, and the page says so (D10).
9. **What asks by the lock minimum is not controlled remotely** (D8 (b),
   built in PR 2). The set is the lock minimum's own, `rules.Guarded`:
   locks and alarm panels with the covers and valves of ADR 0010, so
   that the two never drift apart; no tool controlled a lock or an alarm
   panel when this was decided (ADR 0024 brought them, under this stop). `Decide` holds the stop for a non-local caller's
   control, as `remote_profile`, behind the rules' deny, as it holds the
   presence floor: a remote client the rules refuse learns nothing about
   the entity's device class.
10. **A remote result loses the keys that tell where someone is** (D7
    (b), built in PR 3). A person's attributes `in_zones`,
    `device_trackers`, `gps_accuracy` and `source`
    (`components/person/entity.py:257-273` @ `7cabde12812`), a
    tracker's `in_zones` and `gps_accuracy`
    (`components/device_tracker/entity.py:364-372`) and the name it
    reports for where it is (`location_name`, a property, `:186-192`),
    the companion app's `altitude`, `course`, `speed` and
    `vertical_accuracy` (`components/mobile_app/device_tracker.py:53`,
    `mobile_app/const.py:70-73`) and a zone's
    `persons` and `device_trackers` (`components/zone/__init__.py:638-646`)
    stand on kinds decision 2 holds back, but a template or an
    integration copies them under the same names, and a travel-time
    sensor holds a tracker's position as `"lat,lon"` under `origin` and
    `destination` (`components/waze_travel_time/sensor.py:80-81`,
    `components/google_travel_time/sensor.py:168-182`, resolved by
    `helpers/location.py:91-103`). For a caller of any profile but the
    local one, `redact.JSON` replaces the value of a key named exactly
    `in_zones`, `persons`, `device_trackers`, `gps_accuracy`,
    `vertical_accuracy`, `altitude`, `course`, `speed`, `location`,
    `location_name`, `origin` or `destination` (`redact.PresenceKeys`),
    at any depth of the result (*amended 2026-12-31, the owner's
    decision:* a pair of coordinates is replaced for every profile, the
    local one included, whichever key it stands under), as it replaces `latitude` for every
    caller, and the audit counts it. The names are whole, compared
    without case, `-` and `_`: a part such as `zone` would take `time_zone`. `source`,
    `zone` and `distance` are left, because they are too common to mean
    a place: a media player's input is `source`
    (`components/media_player/const.py:32`). That is a stated gap: a
    person's `source` names the tracker that decided its state, a
    scanner in a zone first (`components/person/entity.py:167-187`,
    `:230`), so a copy of it tells which tracker places the person; the
    person itself is held by decision 2. An
    event's `origin` (`LOCAL` or `REMOTE`) is redacted with them, which
    costs a remote client nothing it needs. The arguments the audit
    stores are not reduced: the client sent them. The companion app's
    geocoded sensor is said to hold `Location` (inferred, not in Core);
    its lower-cased name is caught. A position under a name of no list
    is not, and is the owner's rules' (decision 4).

## Better than others, better than before, the right cut

- **Better than others.** Neither ha-mcp nor Core's `mcp_server` knows
  where a client is used. Here a remote client can never learn where
  someone is: not by name, not in a list, not through the cause of
  another entity's change and not in a log line's text — and no rule
  can open it.
- **Better than before.** Before, `states_get` served a person's zone to
  a remote client under the first rule set, and the logbook served every
  arrival and departure. Now the floor that held only the history holds
  every read, and the four floors that stood apart stand in one place.
- **The right cut.** The floor sits on the two functions every decision
  already passes — a named subject in `Decide`, an item in
  `itemDecision` — so a new tool is floored by the subjects it declares,
  not by remembering to. The one shape that is not one subject per item
  declares its rows, and the absence of a declaration closes it. No new
  listener, auth or approval channel.

## Order of building

PR 1 (0.73.0-dev): decisions 1–5. PR 2 (0.74.0-dev): decisions 7–9
(D1, D2, D8). PR 3: the
rest of D7 (presence keys, decision 10, 0.75.0-dev). PR 4 (0.76.0-dev):
the page (D10) and the close-out of `CONCEPT.md`; D9 is left open (Open).

## Guards

`TestRemoteClientReadsNoPresenceNow` and
`TestRemoteLogbookCarriesNoPresenceRow`,
`TestEveryLocalOnlyToolIsRefusedToARemoteClient` (`cmd/ha-airlock`);
`TestAWholeListWithoutRowsIsRefusedToARemoteClientBeforeItRuns`
(`internal/gate`); `TestEveryListedToolDeclaresItsResultShape`
(`internal/catalog`) for the declared rows. Each with its bite proof:
`zone` dropped from the domains, the proximity platform dropped, the item
floor removed, the named floor removed, an entry let through by its
`context_entity_id`, `message` kept, the profile floor's case for an
undeclared list removed, the logbook's subjects reordered, the
`LocalOnly` case removed, an unregistered entry kept, the logbook cut
before the floor, the audit's count left out for a Whole list.

PR 2: `TestThePresetOpensNothingToARemoteClient`,
`TestARemoteClientIsRefusedR2WhateverTheRules`,
`TestRemoteControlOfAGarageIsRefused` (`cmd/ha-airlock`), the remote
cases of `TestServedInForceDecidesAsTheGateDoes` (the view says what the
gate records), and `TestRulesApplyToTheirClientsAndOnlyWhenEnabled`
(`internal/rules`). Bites: a rule without clients applied to every
caller; the R2 case of `profileFloor` removed; `classFloor` removed from
`Decide`; the lock minimum's hold for a remote control removed. And
`TestADenialWithoutClientsBindsARemoteClient` (`internal/rules`): a
denial without clients kept from a remote caller (the hunt's high,
red before the fix).

PR 3: `TestRemoteResultCarriesNoPresenceKey` (`cmd/ha-airlock`): every
key of decision 10, and every key of `redact.PresenceKeys`, redacted in
a sensor's attributes for a remote client and counted in the audit, the
same values served to a local client, `time_zone` kept. Bites: `speed`
dropped from the set; the gate's call passing no keys for the caller.
`TestEveryLocalOnlyToolIsRefusedToARemoteClient` is the exhaustive loop
the plan asked of PR 3 and stands from PR 1.

PR 4: `TestThePageMarksARemoteGrantNoRuleOpensTo` (`cmd/ha-airlock`),
through the rule store the server runs on; bite: the mark set false.
`TestOpensCountsOnlyARuleNamingTheCallerThatOpensAClassItsProfileReaches`
(`internal/rules`). The floors' named results are pinned by the remote
cases of the tier, file, log, system, configuration and local-only
tests.

## Open

- **Closed by [ADR 0036](0036-a-removed-predecessors-rows-stay-behind-and-a-left-out-item-says-why.md)** (decisions 4 and 5): the audit counts a list's
  left-out items per cause, and the cell names the floor. Was: the
  sidebar page's in-force view shows the item floor as a deny
  without its cause (`DecideItem` returns a bare deny). It shows what
  the audit records, and the audit records a list's left-out item as
  `filtered` without a cause per item; showing the cause needs that
  first.
- **Closed by [ADR 0036](0036-a-removed-predecessors-rows-stay-behind-and-a-left-out-item-says-why.md)** (decisions 1 to 3, with the limits it states):
  ha-airlock records removals itself and cuts at them. Was: D9: a registered id answers `history_read` and `statistics_read` with
  the rows of a removed predecessor of the same id. Cutting the period
  at the registry entry's `created_at` (`helpers/entity_registry.py:408`
  @7cabde12812) misses the case D9 names: a helper deleted and created
  again under the same name gets, within 30 days of the deletion (`:97,2768`), its deleted entry back with the old
  `created_at` (`:1689-1703`, `helpers/collection.py:92-106,483-485`; the unique id is the item's id, read for `input_boolean`, `components/input_boolean/entity.py:26`),
  and an entry migrated from before storage 1.15 has the epoch
  (`:969-975`). The history's start state and the statistics' longer
  periods and `change` reach before a cut start as well
  (`components/history/websocket_api.py:103`,
  `components/recorder/statistics.py:2166-2192`, `:2095-2105`). A sound
  cut needs ha-airlock to record removals itself; that is an ADR of
  its own. Stated in `docs/rules.md`.

## Unverified

- Free text in a logbook platform's keys: read, none of the sixteen
  `components/*/logbook.py` returns `state` or a `context_*` key; their
  other keys are not kept.
- Whether Core's logbook lists the proximity sensors at all (the nearest
  sensor has no unit); they are left out either way.
- Every behaviour above on a live instance: the measurement is the
  plan's for PR 1 (a tracker moved between two zones, read as a remote
  and a local client).

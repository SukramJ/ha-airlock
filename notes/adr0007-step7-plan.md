# ADR 0007, step 7 — the registries are watched, and the page says what a change in Home Assistant opened

Planned by Fable on 2026-12-02, from ADR 0007 (*Consequences*, `docs/adr/0007-…:370-376`; *Order of building* row 7, `:420`). Wiring facts are read in this repository at `dced89e`, Core at `cb180946f06`, the frontend at `baa067caf0d`. The owner's decisions are in section 8; the sections before describe the recommended options.

## 1. What is there (read)

- **Nothing is cached, and nothing subscribes.**
  - `provision.Core.Call` dials and authenticates one connection per command (`internal/provision/core.go:29-40`).
  - `hacore.Conn.Call` holds a mutex, writes, and reads until its own result; it drops every other message, events included (`internal/hacore/conn.go:124-181`, the skip at `:162-165`).
  - There is no reader goroutine, no reconnect and no ping.
- **A decision reads the registries itself.**
  - A write: `resolve.Read` (device and area registries, composite splits; `internal/resolve/resolve.go:87-121`), called from the gate's named branch (`internal/gate/gate.go:530`).
  - A list: `resolve.ReadSnapshot` (`internal/resolve/snapshot.go:39-74`).
  - "A moved entity asks" is that branch: the subject is placed before and after and both go to `Decide` (`internal/gate/gate.go:524-541`, `:613-627`).
- **The page already decides every entity against a full read.** `placeAll` runs `resolve.Entities`, then `ReadSnapshot` over all ids, then `gate.DecideItem` or `gate.DecideEntity` per entity (`internal/panel/inforce.go:393-427`, `:143-150`). A pass of the watcher is this read.
- **`gate.Decide` reads two facts besides the target:** `Registry.Forwards` and `Registry.OwnApp` (`internal/gate/gate.go:594-597`, `:628-645`).
- **The closest patterns.**
  - The written card: decided when loaded, attached in `serve.go`, refused by `panel.New` when missing (`cmd/ha-airlock/serve.go:296`, `:338-341`).
  - `approvalNotice`: one persistent notification with a fixed id that names nothing (`cmd/ha-airlock/serve.go:66-93`).
  - `status` carries static `Notices` (`internal/panel/api.go:236-240`).
- **ha-airlock's Core user is an administrator** (`internal/provision/provision.go:37-39`, `:180`).
- **The server's goroutines** are the listeners and the sweeper, in one `WaitGroup` ending with `ctx` (`cmd/ha-airlock/serve.go:383-401`).
- **The stand-in answers commands only**; it cannot send an event (`internal/hacore/hacoretest/fake.go:45-82`).

### Home Assistant (Core `cb180946f06`)

- **Subscribing.**
  - `subscribe_events` takes an optional `event_type`: `components/websocket_api/commands.py:194-199`.
  - A non-administrator is refused outside `SUBSCRIBE_ALLOWLIST`: `:206-212`.
  - The allowlist holds the area, device, entity, label, category and floor registry events: `auth/permissions/events.py:30-50`.
  - The result is sent after the listener is attached: `commands.py:228-232`.
- **An event message** is `{"type":"event","event":…,"id":<subscription id>}`: `components/websocket_api/messages.py:125-155`. Core's test caller reads `event_type`, `data` and `origin`: `tests/components/websocket_api/test_commands.py:955-986`.
- **Event names.**
  - `entity_registry_updated`: `helpers/entity_registry.py:86-88`.
  - `device_registry_updated`: `helpers/device_registry.py:79-81`.
  - `area_registry_updated`: `helpers/area_registry.py:36-38`.
  - `floor_registry_updated`: `helpers/floor_registry.py:27-29`.
  - `label_registry_updated`: `helpers/label_registry.py:24-26`.
- **Payloads.**
  - Entity: create and remove carry `action` and `entity_id`; update adds `changes` and optionally `old_entity_id` (`entity_registry.py:196-214`). `changes` holds the old values (`:2246-2260`).
  - Device: create carries `device_id`; update adds `changes`; remove adds `device` (`device_registry.py:402-429`, `:3837-3843`).
  - Area: only `action` (create, remove, update, reorder) and `area_id`, with no changes (`area_registry.py:66-70`). An update fires even when nothing changed (`:369-376`).
  - Floor and label: `action` and the id only (`floor_registry.py:53-69`, `label_registry.py:50-54`).
  - **So an area moved to another floor cannot be read from its event.** Only a re-read tells.
- **Cascades.**
  - A removed label is cleared from entities and areas, each firing its own update (`entity_registry.py:2926-2934`, `area_registry.py:543-553`).
  - A removed floor clears its areas (`area_registry.py:528-540`).
- **Liveness.**
  - `ping` answers `pong`: `commands.py:824-829`.
  - Core closes a connection with 4096 pending messages: `components/websocket_api/const.py:29`, `http.py:223-236`.
- **Identity.**
  - An entry carries `id`: `entity_registry.py:415`.
  - A re-created entity gets the deleted entry's id back within 30 days: `:97`, `:1703`.
  - `config/entity_registry/get_entries` answers `extended_dict`: `components/config/entity_registry.py:153`, `:173`.
- **A caller that works** (frontend `baa067caf0d`): the event is a trigger only, and the whole registry is fetched again, debounced by 500.
  - Entity registry: `src/data/entity/entity_registry.ts:317-330`.
  - Area registry: `src/data/ws-area_registry.ts:12-27`.
  - The same pattern for devices, floors and labels: `ws-device_registry.ts:100`, `ws-floor_registry.ts:25`, `label/label_registry.ts:48`.
  - `list_for_display` is the frontend's compact form on the same event (`ws-entity_registry_display.ts:21`). It is not needed here.

## 2. What a notice is

**A notice is one entity that a change in Home Assistant's registries opened under today's rules.** It is not an event and not a rule change. A rule change is the owner's own act and is shown before it is applied.

- **The baseline** is, per entity, what the selectors read when the owner last accepted it:
  - its `rules.Target`;
  - the two facts `Decide` reads besides it (forwards, own App);
  - the registry entry `id`.
- **Changed** means the present target differs from the baseline, or the entry id differs (a new entity under an old id), or there is no baseline entry (a new entity).
- **Opened** means: for some approved client and some class that can name the entity, the effect for the present target is looser than for the baseline target, both decided under the rules in force now.
  - Clients are the approved ones, each with its grant's profile.
  - Classes are `classesOf`, moved from `internal/panel/inforce.go:100-114` to where both callers reach it.
  - The order is allow, then ask, then deny.
  - A new entity's "before" is deny.
- **What this covers:**
  - an entity created where a rule reaches;
  - an entity or its device moved into an area;
  - an area moved to a floor;
  - a label added to an entity, device or area;
  - a changed device class, category or device;
  - a restored entity.
- **A change that opens nothing** (a rename, a tightening, a neutral move) advances the baseline silently.
- **An opened entity stays** until acknowledged, or until it is no longer opened (moved back, or a deny added). Then it leaves the list by itself, as a written item turns allowed again.
- **Entities without a registry entry** fire no registry event. They are compared in every pass and kept in the baseline while absent, so a restart of Core, where their state vanishes and returns, raises nothing.

## 3. The decision per pass and per listing

- **One function for both.** `gate.Opened` is pure: rules, callers, app, the held facts, a snapshot and an id go in; the openings come out. Each opening is a client, a class, the effect before and now, and the rules that decided.
  - The before side goes through `gate.Decide` with a `Registry` backed by the held facts.
  - The now side goes as `decideClass` does today.
- **A pass** (the watcher):
  1. `resolve.Entities` and `ReadSnapshot` through `provision.Core`, the reads the page uses.
  2. Every changed entity goes through `Opened`.
  3. None opened: the baseline advances.
  4. Opened and not yet recorded for this present target: one audit record `registry_opened`, with the entity and the rules. The baseline does not advance.
- **The listing** (the page) reads the present afresh for the pending entities and calls `Opened` again. It never shows the watcher's memory.
- **Three outcomes, never two:** opened, cleared, undecided (unreadable, or a client with two profiles).
- **Acknowledging** is `POST` with the entity and the hash of the present target that was shown.
  - The server re-reads. A different hash answers 409.
  - Otherwise the baseline advances and `registry_acknowledged` is audited with the administrator.
- **The gate keeps reading per decision.** The watcher is given nothing the gate reads and offers no getter of targets.

## 4. The seams

- **`internal/hacore`**: `func (c *Conn) Listen(ctx, eventTypes []string, on func(eventType string)) error`.
  - It subscribes each type and checks each result.
  - It then owns the read loop: a `ping` every 30 s, and a read deadline that a message extends.
  - It returns on error or when `ctx` ends.
  - A listening connection is not used for `Call`.
  - The payload is not handed on. The callback gets the type only, so no consumer can decide from it.
- **`internal/provision`**: `Core.Listen` obtains a token, dials and calls `Listen`.
- **`internal/watch`** (new):
  - `Store`: the baseline file `registry-baseline.json`, written atomically as `prefs` does.
  - `Watcher.Run(ctx)`: one goroutine in `serve`'s `WaitGroup`, ending with `ctx`.
    - Loop: connect, subscribe, **then** a full pass. Subscribing before reading means nothing falls between.
    - Then on each trigger a pass, after 2 s of quiet and at most 30 s late.
    - Every hour a pass regardless.
    - On a lost connection: state `behind`, backoff from 1 s to 60 s, reconnect, full pass. That pass is the resync.
  - `State()`: watching, behind (since when), or unreadable (the last pass failed, with the redacted error), plus the count of pending entities from the last pass.
- **`internal/gate/opened.go`** (security path, the coordinator's): `Opened` and the held-facts `Registry`.
- **`internal/panel`**:
  - Interface `Watcher`; `New` refuses a configuration without it.
  - `GET /api/v1/opened` and `POST /api/v1/opened/acknowledge`.
  - `status` gains `watch` (state, since, pending), read from memory, with no Core read per poll.
- **`cmd/ha-airlock/serve.go`**: builds the watcher, runs it in `serve` and attaches it to the sidebar. If decision 3 goes as recommended, also a second notification id `ha_airlock_opened` on the pattern of `approvalNotice`.
- **`web/`**: card `airlock-opened` above the written card, with strings in `en.ts` and `de.ts`.
  - A state other than watching shows as an alert. The page never says "nothing new" while behind.
- **`hacoretest`**: the stand-in learns to answer `subscribe_events` and to push an event.
- **Docs**: sidebar page, `CHANGELOG.md`, ADR 0007 row 7 and the `:370-376` paragraph, `CLAUDE.md` state of the code, `config.yaml` 0.41.0-dev.

**Fail closed here means:**
- no state is shown as "nothing opened" unless the last pass succeeded on a live subscription;
- a failed read advances nothing;
- an unreadable baseline is never taken for an empty one (decision 4).

## 5. Guards (which, and the bite line)

All through the composition root (`cmd/ha-airlock/opened_test.go`) unless said.

| # | Guard | Bite line |
| --- | --- | --- |
| G1 | Row 7. The server runs against the stand-in with a rule allowing control for an area. The stand-in moves an entity into it and fires `entity_registry_updated`. `GET /opened` lists it with client, class, deny to allow and the rule; the audit log holds `registry_opened`. Control: an entity renamed in the same way is not listed | the `wg.Go` of `Watcher.Run` in `serve` |
| G2 | The event is only a trigger. The stand-in changes an area's floor and fires `area_registry_updated` with no changes: listed. An event whose payload lies about `changes`: the listing follows the registry | the pass's full read |
| G3 | Missed events. The stand-in drops the connection, moves an entity and fires nothing; after reconnect it is listed. While down, `status.watch` is behind | the pass after reconnect |
| G4 | Restart. A server is built, stopped, the stand-in changed, and a second server is built on the same data directory: listed. First start with no file: nothing listed, baseline written, `registry_baseline` audited | the load of the baseline in `watch.Open` |
| G5 | One verdict. For each case (new entity, moved entity, device moved, label on area, own App, forwarding group, lock minimum), the now side of `Opened` equals the in-force row's cell and the audit decision of a served call | per case, its branch in `Opened` |
| G6 | The gate does not read the watcher. `internal/repoguard`: `gate`, `resolve`, `rules`, `catalog` and `mcpserver` do not import `internal/watch`. Served: with the watcher's baseline stale, a tool call is decided by the registry of now | the import; `resolve.Read` in the gate |
| G7 | Fail closed. The entity registry answers 500: state unreadable, baseline unchanged, nothing acknowledged. A corrupt baseline file: decision 4's state, never an empty list. `panel.New` without a `Watcher`: error | the error return of the pass; the nil check |
| G8 | Acknowledgment is bound. Acknowledge with the shown hash: gone, audited with the administrator. The entity moved again in between: 409, still listed. A tool cannot reach the route (the existing guard of routes) | the hash comparison |
| G9 | Rules do not fake a notice. A rule loosened through `POST /rules`, with no registry change: nothing listed. A deny added: an open notice clears | deciding both sides under today's set |
| G10 | `internal/hacore`: `Listen` refuses when a subscription's result fails; it returns when no message arrives within the deadline; it ends with `ctx` | the result check; the read deadline |
| G11 | The pass only reads (the stand-in saw only reading commands and `subscribe_events`). The card is mounted and both languages hold its strings | the confinement of the watcher's Core; the import in `app.ts` |

## 6. Cut, and the measurement

One pull request, 0.41.0-dev (decision 6). The coordinator implements `gate/opened.go` and the composition root. `hacore.Listen`, the `watch` store and the card may go to `impl`. Fable reads the gate part and `Listen` against section 1 before the merge.

Measurement on the owner's instance, with the owner at the page.

**Writes that need the owner beyond the sanctioned switch:**
- (a) a measuring rule (control for one test area);
- (b) setting the `area_id` of `input_boolean.ha_airlock_test` to that area and back, an entity-registry write;
- (c) one restart of the App;
- (d) creating and deleting one helper through `input_boolean_create`, an approved R2 write.

**Steps:**
0. The card before: watching, nothing listed. *Control for everything after.*
1. Rename the helper's friendly name (the owner): nothing listed. *Negative control of the mechanism.*
2. (b) Move it into the test area: listed within seconds, with the measuring rule; audit `registry_opened`; if decision 3 goes as recommended, the notification.
3. Disable the measuring rule: the entry clears. Enable it: listed again.
4. Acknowledge: gone; audit names the owner. Move it back: nothing (a tightening).
5. Stop the App, move the entity into the area, start the App: listed. This measures the baseline across a restart.
6. (d) Create a helper where a domain rule allows: listed as new. Delete it.
7. Record the time of one pass (log line) against the instance's 6,953 entries.
8. Remove the measuring rule; the entity is back in its place.

**Not measured:** a restart of Core (it costs the owner's running house). Reconnect is on the stand-in only.

## 7. Not in this step

- A notice for newly closed entities (decision 1).
- Registry objects as subjects (an area newly readable).
- Dismissing gone written items (the step-6 plan's leftover; a separate small change).
- Push to the page: the card reads on load and with the status poll's count.
- `state_changed`: entities without an entry are caught by the hourly pass only.

## 8. Decisions of the owner

Decided by the owner on 2026-12-02: all seven as recommended (the first option of each).

1. **What is noticed.** *Recommended:* loosened only. *Alternative:* both directions, in two groups.
2. **A change made through ha-airlock with the owner's approval.** *Recommended:* noticed like any other. *Alternative:* the gate advances the baseline after an approved change (a second writer of the baseline, from the gate).
3. **Telling the owner outside the page.** *Recommended:* one persistent notification, fixed id, naming no entity, dismissed when none is pending. *Alternative:* the page only.
4. **A baseline that is missing or unreadable.** *Recommended:* take the present as the baseline, audit `registry_baseline` with the reason, show since when changes are watched. *Alternative:* hash-bound, the owner accepts a new baseline.
5. **Acknowledging.** *Recommended:* per entity and "all shown", each bound to the state shown. *Alternative:* per entity only.
6. **The cut.** *Recommended:* one pull request. *Alternative:* two, acknowledgment and notification second.
7. **Pace.** *Recommended:* 2 s of quiet, at most 30 s, plus hourly. *Alternative:* the frontend's 500 ms.

## 9. Better than others, better than before, the right cut

**Better than the comparison targets.** Home Assistant's exposure to assistants exposes new entities by a default per domain and tells nobody (ADR 0007 cites `exposed_entities.py:370-393`; not re-read here). The frontend refetches on the same events but decides nothing. ha-mcp was not read.

**Better than before.** Until now a rule over an area silently grew with every device the owner or an integration put there. The owner saw it only by opening in-force and remembering what was there before. Now the page says which entity, which client, which class and which rule, and the audit log holds when it happened and who accepted it.

**The right cut.**
- The subscription is a trigger and nothing else. Events and missed events share one path (the full pass), so there is no payload interpretation to get wrong and no second source of truth for the gate.
- The baseline is Home Assistant's state alone, so a rule change or a new client needs no rebase and cannot fake or hide a notice.
- Pending notices are not a second store: they are the entities whose baseline was not advanced.

**Is it the best architecture?** Two respects are not:
- Entities without a registry entry are seen hourly, not at once. `state_changed` would fix that at the price of the busiest event on the bus.
- A pass re-reads everything for one changed entity. Reading only what the event names would be cheaper but would trust the payload; this plan chooses the read.

## Unverified

- Whether an open WebSocket connection outlives its access token's expiry. Only the revocation path was seen (`components/websocket_api/connection.py:148-157`). The design does not depend on it: a closed connection reconnects and resyncs.
- What aiohttp's `heartbeat=55` does (`components/websocket_api/http.py:103`). The plan uses Core's `ping` command instead.
- The frontend's `debounce(fn, 500, true)` helper was not read. The arguments are as cited; their meaning is not.
- ADR 0008's lines on restoring a deleted entity's labels and area (`helpers/entity_registry.py:1689-1712`, `:1826-1862`) are not re-read at `cb180946f06`. Only `:97` and `:1703` were.
- That `extended_dict` contains `id`. `:415` lies in the partial dict's block; the inheritance was not read.
- That an entity id's domain cannot change on a rename.
- The cost of a pass on the owner's instance (measurement step 7).
- No guard was run and no bite proof observed; section 5 is a specification.

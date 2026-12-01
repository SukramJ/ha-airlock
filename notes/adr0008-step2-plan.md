# ADR 0008, step 2 — scenes: list and get (R0), create and update (R2)

Plan from Fable (2026-12-01). Home Assistant at core `78677c03648`
(2026-11-26), frontend `9dd88a2`; repo at `8a8cf27`, version
`0.31.0-dev`. Core paths are relative to `homeassistant/`. Every line
below was read for this plan unless it says "ADR" or "fact note".
Nothing is decided yet: the open decisions are in section 8.

## 1. What Core does with a scene (read)

- **The endpoint.** `/api/config/scene/config/{config_key}`
  (`components/config/view.py:49`, registered at
  `components/config/scene.py:42-51`, routed by `helpers/http.py:207`).
  GET `:90-101` (404 "Resource not found" at `:99`), POST `:103-145`,
  DELETE `:147-165`; all three need an administrator.
- **The frontend is the caller.** `src/data/scene.ts:154-167`: GET, POST
  and DELETE on `config/scene/config/${id}`, the body is the config.
- **A POST replaces the scene.** `components/config/scene.py:67-89`
  builds a new value and puts it in place of the old one (`:85`) or
  appends it (`:89`). The generic view merges (`view.py:233-237`); the
  scene view does not. A key the body leaves out is gone.
- **A body's `id` wins over the key.** `scene.py:67` sets `id` to the
  key, `:75` then updates with the body. A body with another `id`
  stores a scene under that id. The tools never send `id`.
- **A write touches other scenes.** Every scene without an `id` gets a
  random one (`:79-82`), and the whole file is dumped again
  (`view.py:258-263`), so comments in `scenes.yaml` are lost. The UI
  editor does the same.
- **The body is validated, then stored as posted** (`view.py:118-125`,
  `:136`). The schema is `components/scene/__init__.py:54-63` over
  `components/homeassistant/scene.py:91-110`: `id`, `name` (required),
  `icon`, `entities` (required), `metadata`. A state is a string or a
  boolean (`:61-64`).
- **The reload is a task, not awaited.** `view.py:140-143` starts the
  hook and answers `{"result":"ok"}`. The hook calls `scene.reload`
  without `blocking` (`components/config/scene.py:27-29`, the default
  at `core.py:2934`), which resets the platform
  and adds every scene again (`components/homeassistant/scene.py:206-213`).
  The entity of a new scene exists some time after the answer. The
  frontend waits for a state whose `id` attribute is the new id
  (`src/panels/config/scene/ha-scene-editor.ts:670`).
- **A DELETE does not reload.** It removes the registry entry of
  `(scene, homeassistant, key)` (`config/scene.py:31-40`).
- **Which scenes have a config.** A scene's unique id is its config `id`
  (`components/homeassistant/scene.py:369-371`), also shown as the state
  attribute `id` (`:380-381`). The frontend edits a scene only when that
  attribute is set (`src/panels/config/scene/ha-scene-dashboard.ts:281`).
  A scene without an id, one made by `scene.create`
  (`components/homeassistant/scene.py:270-279`, id `None`) and a scene of another integration have no config behind the
  endpoint.
- **The id of a new scene** is `String(Date.now())` in the frontend
  (`ha-scene-editor.ts:1296`). Core takes any string
  (`config/scene.py:47`).

## 2. The escaped key (answered for the library, open for Core's app)

Read at aiohttp 3.14.5 and yarl 1.25.1, Core's pins
(`pyproject.toml:31`, `:86`), in the copy under
`../homematicip_local/venv` (same versions, not Core's own tree):

- `{config_key}` matches `[^{}/]+` on the path with `%2F` and `%25`
  kept escaped (`aiohttp/web_urldispatcher.py:435`, `:372`).
- The match is then unescaped: `%2F` to `/`, `%25` to `%` (`:482-488`,
  `:1278-1281`).

Measured on that library with a route of the same pattern and raw
requests: `a%2Fb` gives the key `a/b`; `a%20b`, `a%25b`, `a%3Fb`,
`a%23b`, `a%3Bb`, `K%C3%BCche`, `..%2Fx` and `a%252Fb` each give the key
that was escaped, in one segment. Negative control: `a/b` unescaped gives
404. A key with `{` or `}` gives 404 and cannot be addressed.

Core puts a filter before the router
(`components/http/security_filter.py:82`): a path that holds `../`, a
`<script>` form or an SQL form after repeated unescaping is answered 400
(`:19-37`). Such a key is refused by Core, which is fail-closed.

So `hacore.ExpandPath` (`internal/hacore/rest.go`) is right as it is:
an escaped key cannot reach another path. **Unverified through Core's
own app** (its other middlewares were not read). The live check is
read-only: GET of the key `a%2Fb` answers the view's JSON 404
(`view.py:99`); the control, `a/b`, answers aiohttp's plain 404.

## 3. The tools

| Tool | Tier | Class | Subjects | Endpoints |
| --- | --- | --- | --- | --- |
| `scene_list` | R0 | `read` | listed, entity | `Command("config/entity_registry/list")` |
| `scene_get` | R0 | `read` | named: the scene | `Command("config/entity_registry/get")`, `REST("GET", …/{key})` |
| `scene_create` | R2 | `configure:scene` | created, `Creates: "scene"` | REST GET, REST POST, `Command("config/entity_registry/list")`, `REST("DELETE", …).UndoOnly()` |
| `scene_update` | R2 | `configure:scene` | named: the scene | `Command("config/entity_registry/get")`, REST GET, REST POST |

The path is `/api/config/scene/config/{key}`. `catalog.KindScene`
exists (`internal/catalog/catalog.go:52`); the class is
`rules.Configure("scene")`, bound to `ask` or `deny` like every
configuration (ADR 0008, *Deciding*). The page's list of classes
(`web/src/api.ts:140`) gets `configure:scene`; whether `rules.Validate`
needs it too is read by the implementer.

A scene is named by its entity id, as a helper is. The key is the
registry entry's `unique_id`, and the entry's platform must be
`homeassistant`; anything else is "not a scene ha-airlock can read".

## 4. The read side

- **`scene_list`**: registry entries of the domain `scene` and the
  platform `homeassistant`: `entity_id`, `id`, `name`. Filtered per
  scene entity for `read`, as every list (`Shape{Registered: true}`).
  Scenes without a config stay visible in `entities_list` and
  `states_get`, as today.
- **`scene_get`**: the scene is decided for `read` as a named subject.
  Its result is `id`, `name`, `icon` and `entities` as a list of
  `{entity_id, state, attributes}`. A stored scene holds states and
  attributes of other entities, so each entry is a read of that entity:
  it is decided for `read` (decision 1).
- **The gate change.** Today only a listed read has a `Shape`
  (`catalog.go:91-94`). A named read may declare one too: the gate
  decides the named subject (`gate.go:491-516`), then runs the existing
  filter (`filter.go:47`) over the items. `Shape` gets `Fields`, the
  top-level keys passed through (`id`, `name`, `icon`). No new filter
  code.
- `metadata` is not returned in the first cut. It is kept on update
  (section 5).

## 5. The write side

**Arguments.** `scene_create`: `name`, `entities`, optional `icon`.
`scene_update`: `entity_id` and any of `name`, `icon`, `entities`.
`entities` is Core's map of entity id to a state or to
`{state, …attributes}`. No `id`, no `metadata`.

**Plan.**

- Update: GET the config (the state before, as Core holds it, `id`
  included); the state after is that config with the given fields
  replaced. `metadata` entries of entities that are no longer in
  `entities` are dropped, as the frontend does
  (`ha-scene-editor.ts:1065-1066`).
- Create: the state after is the arguments. No state before.
- The body posted is the state after without `id`. Apply posts exactly
  those bytes.

**The check, on the state after — never on the arguments.** An update
of the name alone still posts the whole scene, so the whole scene is
what ha-airlock writes. A new pure package `internal/content` gets
`Scene(after) (Named, *Refusal)`; step 3 adds actions, triggers and
conditions to the same package. It refuses, with the place
(`entities["light.x"]`) and the reason:

- a key beyond `id`, `name`, `icon`, `entities`, `metadata`;
- an entity id that is not `domain.object_id` in lower case;
- an entity of `script`, `automation`, `scene` or `group`;
- a state that is not a string or a boolean;
- a string with `{{`, `{%` or `{#`, anywhere.

It returns the entity ids, for `control`.

**The loop, in `gate.planned`** (`internal/gate/gate.go:735-803`), after
`Plan` and before the request is built. For a tool whose `Kind` acts
(scene; later script, automation):

1. `content.Scene(plan.After)`; a refusal ends the call, audited as
   `content_refused` with place and reason.
2. The registries are read once (`resolve.Read`, the gate's own read).
3. For each entity, in order:
   - under the lock minimum (`rules.guarded`, `rules.go:517-534`,
     exported for this): refused, `lock_minimum`. The rules would turn
     it into `ask` (`rules.go:457`); a scene refuses it;
   - unknown to Home Assistant: refused (decision 3);
   - `Decide(set, caller, rules.Control, …, []string{id}, locate)`
     (`gate.go:588-623`). This also refuses an entity that forwards
     (`:604`, a light group is a `light.*`) and ha-airlock's own App
     (`:610-619`). `deny` or no match ends the call.
4. `ask` and `allow` are absorbed. The request lists every entity with
   the rule that decided it (`approval.Entity` gets the rule), and
   carries the note of section 1: every scene reloads, scenes without an
   id get one, `scenes.yaml` is written anew (`phrase` gets the note).

A kind that acts and has no check wired is refused: fail closed.

**Parked and repeated.** `planned` is part of `preflight`
(`gate.go:352-357`), which runs when the call is parked, when it is
repeated after the approval, and for a what-if. The loop is therefore
run each time, with the rules and registries of that moment. No second
call site is needed, and none may be added.

**Apply.**

- Create: the key is 32 hex characters from `crypto/rand`, the form
  Core itself gives a scene without an id (`config/scene.py:82`). It
  needs no escaping and cannot repeat within a millisecond as the
  frontend's timestamp can. GET must answer 404 first, because a POST
  on a taken id replaces that scene. Then POST, then wait for the
  registry entry `(homeassistant, key)`, as `helperDomain.entityOf`
  does (`internal/catalog/helpers.go:656-680`), with a longer bound:
  the reload is a task (section 1).
- Update: POST on the key.
- `Left` is the GET of the key: what Core holds, `id` included.

**Undo** (ADR 0006: the state before is written back; no rule is
asked, `gate.go:873-950`).

- Of an update: POST of the state before, without `id`. The key comes
  from the recorded state's `id`, not from the entity, which the owner
  may have renamed.
- Of a create: DELETE of the key, declared undo-only (decision 2).
- Both only while the GET equals what the journal holds (`gate.go:923-930`).

## 6. Guards

All through `startServerIn` (`cmd/ha-airlock/serve_test.go:96`); the
stand-in gets a scene store behind `CoreREST`
(`internal/provision/provisiontest`) that replaces on POST as Core does.

**G1 — `TestServedSceneWriteDecidesEveryEntityItNames`** (the ADR's
row). Rows: an entity a rule denies; one no rule matches; `lock.x`; a
`cover` of the class `garage`; `script.x`; `scene.x`; `group.x`; a light
group; an entity of the own App. Each row runs as a create, as an
update that names it, and as an update of the name alone on a stored
scene that holds it. Asserted: refused, the audit row names place and
reason, the stand-in recorded no POST.
*Repeated:* an allowed scene is parked; then the rule is tightened, or
the entity moved to a denied area in the stand-in; approved, repeated:
refused, no POST.
*Control:* an allowed row is posted, and the body equals the approved
state after, byte for byte, without `id`.
Bite lines, each observed red by itself:

1. the per-entity `Decide` call in the loop (denied, unmatched, light
   group and own-App rows);
2. the lock-minimum branch (lock and garage rows);
3. the indirect-domain lookup in `content.Scene` (`script.x`, `scene.x`).

**G2 — `scene_get` leaves out what the client may not read**: one
readable and one denied entry; one comes back. Bite: the filter call
for a named read.

**G3 — confinement.** The four tools get rows in
`cmd/ha-airlock/confine_test.go`; a forward DELETE by `scene_create` is
refused (the pattern of `TestUndoOnlyEndpointPassesOnTheWayBackOnly`).
This is the first REST declaration that `catalog`'s `TestMain` counts.

**G4 — a kind that acts has a check.** A catalogue test fails for a
tool of `KindScene`, `KindScript` or `KindAutomation` without one; a
gate test shows the refusal. Bite: the fail-closed branch.

## 7. Cut, and the measurement

**PR A — the read side** (`0.32.0-dev`): `scene_list`, `scene_get`, the
shape on a named read, the stand-in's scene store, G2, G3's read rows,
the live escaped-key check of section 2.
**PR B — the write side** (`0.33.0-dev`): `internal/content`, the loop,
`scene_create`, `scene_update`, undo, the request's entity list and
note, `configure:scene` on the page, G1, G3's write rows, G4.

The gate, the catalogue's declarations and the composition root are the
coordinating session's own work; `content.Scene` with its table test
can go to `impl`, the guards to `guard`. Each PR: `docs/tools.md`
regenerated, `CHANGELOG.md`, the tool counts in `CLAUDE.md`, ADR 0008's
status line and its *Unverified*.

**Measured on the owner's instance** after PR B. The owner names the
object; proposed is a new scene "ha-airlock test scene" whose only
entity is `input_boolean.ha_airlock_test: on`.

0. Read-only, before: the scenes of the platform `homeassistant`
   without an `id` attribute (they would get an id), and all scene
   entity ids. The owner is told that `scenes.yaml` loses its comments.
1. Create: parked; the page shows the sentence, the difference, the
   entity with its rule and the note. Approved, repeated: the entity
   appears; the time from the answer to the entity is noted; GET equals
   the approved state.
2. Negative control: the same create with one more entity that no rule
   opens: refused, and no scene with that name exists afterwards.
3. Update of the name, approved; undo: the name is back.
4. Undo of the create: GET answers 404, the entity is gone.
5. After: the other scenes' entity ids and `id` attributes equal step 0.

## 8. Decisions for the owner

1. **`scene_get` on a scene with an entity the client may not read.**
   - *Leave the entry out and count it* (recommended). It is the rule of
     every list (ADR 0007, step 5) and reuses the filter; the scene
     stays readable. A later update that replaces `entities` drops the
     entry the client never saw, and the approval's difference shows
     that to the owner.
   - *Refuse the scene.* Simpler, but the refusal itself tells the
     client that the scene holds something denied, and one such entity
     makes the scene unreadable.
2. **The undo of a create.**
   - *DELETE, declared undo-only* (recommended). ADR 0006 undoes every
     creation by deleting it, and ADR 0008's page offers undo for every
     change. Decision 8 of ADR 0008 defers the delete *tool*, whose own
     undo is unmeasured; an undo has no undo. The client cannot reach
     the endpoint.
   - *No undo of a create until step 7.* Reads decision 8 literally, and
     leaves a written scene that only the owner's hand removes.
3. **An entity Home Assistant does not know** (no registry entry, no
   state).
   - *Refused in a scene* (recommended). Its device class cannot be
     read, so a `cover.x` that later appears as a garage door would be
     opened by a scene that passed the lock minimum. This goes beyond
     ADR 0008's text; the ADR gets the sentence.
   - *Decided by its id alone*, as the ADR reads today.
4. **One PR or two.** *Two* (recommended): A is R0 and takes REST
   through the whole chain before a write depends on it; B is the
   security path and is read by itself. *One* is what step 1 took.
5. **The object of the measurement**: the proposal in section 7, or
   another the owner names.

**Decided by the owner, 2026-12-01:** 1 leave the entry out and count
it; 2 DELETE, undo-only; 3 an unknown entity is refused (ADR 0008 gets
the sentence); 4 **one PR** (A and B together, `0.32.0-dev`), against
the recommendation of two: the reasons above are on record. 5 stays the
proposal of section 7 until the owner names the object at the
measurement.

## 9. Better than others, better than before, the right cut

- **Than the comparison targets.** Core's editor stores any scene an
  administrator posts, a lock included
  (`components/lock/reproduce_state.py:51-57`, ADR), and asks about no
  entity. ha-mcp: not read, its tree is not on this machine.
- **Than before.** ha-airlock wrote no scene. ADR 0006's plan checked a
  label; this decides every entity by the owner's rules and refuses
  what the rules cannot see through.
- **The right cut.** The check reads the state after, the same bytes
  the owner approves and Apply posts, so a tool cannot name fewer
  entities than it writes. The loop sits in `preflight`, so parked,
  repeated and what-if cannot differ. The pure part (`content`) holds
  what needs no registry; the gate holds what does. A named read with a
  shape composes two mechanisms that exist.

## Unverified

- **The escaped key through Core's app**: measured on the owner's
  instance on 2026-12-01 (0.32.0-dev): GET of the key `a%2Fb` answered
  `404 application/json` `{"message":"Resource not found"}`, the view's
  answer; the control `a/b` answered `404 text/plain`, aiohttp's. The
  escaped key reaches the scene view in one segment. Core's other
  middlewares are still not read.
- **`probatio`'s default for unknown keys**: measured, not read in
  Core's tree: at 0.13.0 (`pyproject.toml:85`, the copy under
  `../homematicip_local/venv`) an inner `Schema` under an outer
  `ALLOW_EXTRA` refuses an unknown key, and `metadata: dict` takes any
  content. This settles ADR 0008's item for the library version.
- **What `platform.async_reset()` does** to a scene's state and to an
  activation in flight: not read. Step 5 of the measurement shows the
  ids only.
- **How long the reload takes**: measured on 2026-12-01 with one
  editor scene and two MQTT scenes, from the owner's answer to the
  repeated call's return (the entity is there): under one second
  (08:45:40.31 to 08:45:41.26 local, the MCP round trip included). One
  instance, one measurement.
- **An instance whose `scene:` does not include `scenes.yaml`**: the
  POST succeeds and no entity appears. Apply then fails after it wrote.
  Not solved here; the error names the key.
- **Attributes that name another entity.** By grep, the 25
  `reproduce_state.py` files use `ATTR_ENTITY_ID` only as the target;
  they were not read one by one.
- **The registry entry's fields** (`unique_id`, `platform`) in the
  answer of `config/entity_registry/get`: taken from this repo's helper
  tools, which read them; Core's line was not read again.
- ADR 0008's own citations were not read again where this plan says
  "ADR".

# ADR 0008, steps 3 and 4 — the check of a sequence, and scripts: list and get (R0), create and update (R2)

Plan from Fable (2026-12-01). Home Assistant at core `cb180946f06`,
frontend `baa067c`; repo at `5d0ea15`, version `0.32.0-dev`. Core paths
are relative to `homeassistant/`. Every line below was read for this plan
unless it says "ADR" or "not read". ADR 0008 and the step-2 plan cite
core `78677c03648`; where a line moved, this plan says so. Nothing is
decided yet: the open decisions are in section 9.

The hand-over calls this "step 3 (scripts)"; the ADR's table has step 3
(the pure check: actions, triggers, conditions) and step 4 (scripts).
This plan covers the check of **actions and conditions** and the script
tools; the check of **triggers** goes to step 5 (decisions 1 and 2).

## 1. What Core does with a script (read)

- **Endpoint.** `GET`/`POST`/`DELETE /api/config/script/config/{key}`,
  administrators only (`components/config/view.py:49`, `:90`, `:103`,
  `:147`). The key must be a slug (`components/config/script.py:42`,
  `view.py:112`, `helpers/config_validation.py:640-648`) and none of
  `reload`, `turn_on`, `turn_off`, `toggle`
  (`components/script/config.py:68-84`, `:235-239`).
- **POST.** The body is validated and refused with 400 before anything
  is written (`view.py:118-130`); then stored as posted (`:136`). A
  script's POST **replaces** the whole config under the key
  (`config/script.py:56-64`), where the base view merges
  (`view.py:199`). Existing key or new key: the same code path, no
  difference in the answer (`view.py:134-145`). `scripts.yaml` is dumped
  whole (`view.py:258-263`): comments are lost.
- **GET** returns `data.get(key)` (`view.py:184-188`): the config as
  stored, **without the key in it**. A scene's GET carries `id`; a
  script's carries nothing that names it.
- **Reload.** A task after the answer (`view.py:140-143`) calls
  `script.reload` (`config/script.py:20-24`,
  `components/script/services.py:24-29`). Scripts whose key and raw
  config are unchanged are kept (`components/script/util.py:97-100`,
  `:133-137`); the others are removed and created anew (`:149-158`).
  Removal unloads the script, which stops its runs
  (`components/script/entity.py:482-485`,
  `helpers/script.py:2280-2290`; the ADR cites `entity.py:470-473` at
  the old pin). Other scripts keep running.
- **Entity.** `unique_id` is the key and the entity id is
  `script.<key>` (`entity.py:256-258`); the platform is `script`
  (`config/script.py:28-30`). Each script is also the service
  `script.<key>` (`entity.py:458-464`). DELETE removes the registry
  entry (`config/script.py:26-35`).
- **Top-level keys** (`components/script/config.py:86-107`,
  `helpers/script.py:306-326`, no extra keys): `alias`, `icon`,
  `description`, `sequence` (required), `mode` (`single`, `restart`,
  `queued`, `parallel`, `helpers/script.py:124-133`), `max` (integer
  ≥ 2), `max_exceeded`, `variables`, `fields`, `trace`; and
  `use_blueprint` (`config.py:198`).
- **A caller's data becomes variables** (`entity.py:438-442`). Only a
  template reads a variable.
- **The frontend** posts the config to `config/script/config/<id>`
  (`src/panels/config/script/ha-script-editor.ts:953`), the id slugified
  from the alias with `_2`, `_3` while `script.<id>` has a state or a
  registry entry has that unique id (`:674-690`), and waits 5 s for the
  registry entry (`:961`).

## 2. The check of a sequence (`internal/content`, pure)

`content.Script(after) (Named, *Refusal)`. `Named` gets `Read []string`
beside `Control`; `Places` holds the first place of each id. Places are
written `sequence[2].target.entity_id[0]`,
`sequence[1].if[0].entity_id`, `sequence[3].choose[0].sequence[0].data["x"]`.

**Top level.** Accepted: `alias`, `icon`, `description`, `mode`, `max`,
`max_exceeded`, `sequence`. Refused: `use_blueprint` (ADR), `variables`
and `fields` (they feed templates only), `trace`, every other key.
`noTemplate` runs over the whole config first, as for a scene
(`content.go`, `Scene`).

**A step** is an object with exactly one key of `ACTIONS_MAP`
(`helpers/config_validation.py:2192-2214`, 21 keys). Each kind has a
closed list of keys; a key outside it is refused. Common to all:
`alias`, `note` (`:1553`, frontend only), `enabled` and
`continue_on_error` as booleans (`:1551-1556`; Core also takes a
template for `enabled`). A list where Core takes a list is a JSON list:
Core also wraps a single item (`:317-338`), the check does not.

| Key | Verdict | Keys beside the common ones |
| --- | --- | --- |
| `action`, `service` | accepted (below) | `target`, `entity_id`, `data` |
| `service_template` | refused | — |
| `condition`, `and`, `or`, `not` | accepted, *Conditions* | per kind |
| `if` | accepted | `then`, `else` (`:2091-2098`) |
| `choose` | accepted | `default`; each option `alias`, `note`, `conditions`, `sequence` (`:2065-2080`) |
| `repeat` | accepted | inside: `sequence` and one of `count` (a JSON integer), `for_each` (a list of strings and numbers), `while`, `until` (`:2045-2063`) |
| `parallel` | accepted | each branch a step or a list of steps (`:2159-2163`) |
| `sequence` | accepted | — (`metadata` refused, `:2140`) |
| `delay` | accepted | a number, a string, or an object of `days`, `hours`, `minutes`, `seconds`, `milliseconds` with numbers (`:513-526`, `:808-810`) |
| `stop` | accepted | `error` (boolean); `response_variable` refused (`:2128-2130`) |
| `wait_for_trigger` | refused until step 5 (decision 2) | — |
| `wait_template`, `variables`, `event`, `device_id`, `scene`, `set_conversation_response` | refused (ADR, *A service call*) | — |
| no key of the table, or two | refused: **the default branch** | — |

**A service call.** As ADR 0008 *A service call*, with these additions
from the read:

- `action` is `domain.service` in lower case as written: Core lowers it
  when it validates (`:630-637`) and stores what was posted.
- `response_variable` and `metadata` are refused (`:1609-1611`; Core
  drops `metadata` when it validates, but stores it).
- An entity position is a string or a list of strings, each one entity
  id; Core also takes a registry id there (`:390`, `:1412-1423`), which
  the check refuses by its form.
- The service is on the table of services the check knows
  (decision 3). The Never list (`shell_command.*`, `python_script.*`,
  `pyscript.*`, `command_line.*`, `hassio.*`, `backup.*`,
  `homeassistant.restart`, `.stop`, `.reload_*`) stays as a second
  floor in one exported function, `content.NeverService`.

**Conditions** — `CONDITION_SCHEMA` (`:1903-1908`) read; this replaces
the ADR's intention. The built-in kinds are nine (`:1804-1814`): `and`,
`or`, `not`, `state`, `numeric_state`, `time`, `trigger`, `template`,
`device`. Every other key is an integration's condition platform
(`:1819-1830`, `helpers/condition/__init__.py:320-345`, `:617-626`);
`sun` and `zone` are such platforms, each with further keys
(`sun.is_up`, `zone.in_zone`, …: `components/sun/condition.py:506-519`,
`components/zone/condition.py:316-322`).

| Kind | Verdict | Entities, all decided for `read` |
| --- | --- | --- |
| `and`, `or`, `not` | accepted in three written forms: `condition: and` with `conditions`; the key `and:`; `condition:` holding a list (`:1832-1849`) | of their children |
| `state` | accepted: `entity_id`, `state`, `attribute`, `match`, `for` (a literal period) | `entity_id` (`:1650`); **a `state` string of the entity-id form**: Core reads an `input_*` id there as that entity's state (`:1643-1645`, `helpers/condition/conditions.py:265`) |
| `numeric_state` | accepted without `value_template` (`:1637`) | `entity_id`; `above`, `below` when not a number (`:1617-1620`) |
| `time` | accepted: `before`, `after`, `weekday` | `before`, `after` when of the entity-id form (`:1715-1722`) |
| `sun` | accepted in the old form: `before`, `after`, `before_offset`, `after_offset` at the top (`components/sun/condition.py:66-80`) | none |
| `zone` | accepted in the old form: `entity_id`, `zone` (`components/zone/condition.py:48-52`) | both |
| `trigger` | accepted: `id` (`:1729-1735`) | none |
| a string (shorthand template, `:1795-1802`), `template`, `device`, `options`, `target`, a key `domain.sub`, any other | refused | — |

The rule behind the table: **where Core takes an entity or a literal, a
string of the entity-id form is an entity.** A registry id
(`entity_ids_or_uuids`, `:1633`, `:1650`) is refused.

## 3. The tools

| Tool | Tier | Class | Subjects | Endpoints |
| --- | --- | --- | --- | --- |
| `script_list` | R0 | `read` | listed, entity | `Command("config/entity_registry/list")` |
| `script_get` | R0 | `read` | named: the script | `Command("config/entity_registry/get")`, `REST("GET", …/{key})` |
| `script_create` | R2 | `configure:script` | created, `Creates: "script"` | REST GET, REST POST, `Command("config/entity_registry/list")`, `REST("DELETE", …).UndoOnly()` |
| `script_update` | R2 | `configure:script` | named: the script | `Command("config/entity_registry/get")`, REST GET, REST POST |

The path is `/api/config/script/config/{key}`. A script is named by its
entity id; the key is the registry entry's `unique_id` and the platform
must be `script`. `configure:script` joins `classNames`
(`web/src/api.ts:140`) and the pages under `docs/` that list the
classes. `contentCheck` (`internal/gate/content.go:25-32`) gets
`KindScript → content.Script`.

## 4. The read side

- **`script_list`**: registry entries of the domain and platform
  `script`: `entity_id`, `name`. Filtered per entity for `read`
  (`Shape{Registered: true}`), as `scene_list`.
- **`script_get`**: the script is decided for `read` as a named subject.
  The result is `alias`, `icon`, `description`, `mode`, `max` and
  `sequence`. A sequence is not a list of items the filter can drop, so
  the gate asks the same check as the write: `content.Script` over the
  stored config, then every id in `Control` and `Read` decided for
  `read`. If the check refuses the config (a template, a device action:
  most scripts from the editor) or one entity is not readable, the
  `sequence` is withheld and the result says `sequence_withheld: true`
  (decision 5). The reason goes to the audit record only.
- The gate holds this, not the tool: a named read of a kind that acts
  passes its result through `contentCheck`. A kind that acts without a
  check withholds: fail closed.

## 5. The write side

**Arguments.** `script_create`: `object_id` (decision 4), `name`,
`sequence`, optional `icon`, `description`, `mode`, `max`.
`script_update`: `entity_id` and any of those but `object_id`; a given
`sequence` replaces the whole sequence. `name` is stored as `alias`.

**Plan.** As scenes: an update reads the stored config (the state
before) and replaces the given fields; a create's state after is the
arguments. The body posted is the state after, byte for byte. A script's
state holds no key (section 1), so the plan carries it: `Change.Key`
(section 6).

**The check and the loop** — `decideContent`
(`internal/gate/content.go:93-156`), unchanged in place and order, in
`planned` and therefore when parked, repeated and forecast
(`gate.go:785-790`). What changes:

1. `content.Script(plan.After)`; a refusal is `content_refused`, with
   `given` (`content.go:52-79`) extended to paths under `sequence`: a
   refusal inside a sequence the arguments gave names its place, one in
   a stored sequence does not.
2. One snapshot over `Control ∪ Read`.
3. `Control`, as today: lock minimum → unknown → `Decide` for
   `rules.Control` (forwarding entity and own App included).
4. `Read`, new, the same three in the same order with `rules.Read`.
   The lock minimum holds in a reading position (ADR, *Throughout*). An
   unknown entity is refused there too: its device class cannot be
   read, the reason the owner gave for scenes on 2026-12-01; ADR 0008
   gets the sentence.
5. An id in both lists is decided for both. `approval.Entity` gets
   `Use` (`control` or `read`) so the page says which.

Pure, in `content`: the indirect domains (targets only), the domain
match, the Never list, the table of services, the entity-id form in
`data`. In the gate: everything that needs a registry or a rule.

**The approval.** Sentence: `phrase.Create`/`phrase.Change` with a noun
`script` (German "Skript", neuter) and the entity id. Note
`phrase.ScriptWrite`, for every write: Home Assistant reloads its
scripts; **runs of this script in progress are stopped** (on a change);
other scripts keep running; `scripts.yaml` is written anew and loses its
comments; once written, anyone who may run scripts in Home Assistant
runs it without ha-airlock; each entity below is switched or read, with
the rule that allowed it.

**Apply.**

- Create: the key is `object_id`. First: GET answers 404, and
  `config/entity_registry/list` holds neither a `script` entry with
  that unique id nor the entity `script.<key>` (the frontend's test,
  `ha-script-editor.ts:685-690`, without the state machine, which the
  tool does not declare). Then POST; then wait for the registry entry
  `(script, key)`, as `sceneEntityOf` (`scenes.go:342-362`).
- Update: POST on the key.
- `Left` is the GET of the key.

**Undo.** Of an update: POST of the state before on the recorded key.
Of a create: DELETE, undo-only, as the owner decided for scenes. Both
only while the GET equals what the journal holds.

## 6. The two open points of step 2, fixed on the shared path

**What happens today** (read):

1. `sceneCreate`'s Apply returns an error after its POST succeeded when
   the entity does not appear (`scenes.go:417-423`, `:353-358`).
   `write` settles every Apply error as failed (`gate.go:860-865`), and
   `Undo` refuses a failed change (`gate.go:903-904`).
2. `sceneCreate`'s Revert takes the key from the held state
   (`scenes.go:430-433`, `keyOf` `:303-312`). When `Left` fails, or the
   write is settled as undeclared with no state read back
   (`gate.go:856`), the held state is `After`, which has no `id`.
   Past that, the present state (GET, with `id`) would never equal an
   `After` without one (`gate.go:949-950`). A script makes this the
   normal case: its GET never holds the key.

**The fix, one shape for both kinds.**

- **The key is on record before the write.** `catalog.Change.Key` is
  set by `Plan`; `write` passes it to `journal.Record`
  (`gate.go:831-833`); `changes.Change` gets `Key`. `Revert` takes the
  recorded change as one value, `Recorded{Object, Key, Before, Held}`,
  in place of three arguments (8 implementations; the helpers ignore
  `Key`).
- **A state never holds the key.** With the key on record, a scene's
  `Before`, `After`, `Left` and the present state of an undo are the
  config without `id` (`withoutID`), the form that is posted. A journal
  entry without `Key` (written by 0.32.0) keeps today's path: the key
  from the held `id`, the present state with it.
- **Written, but not confirmed, is not failed.** Apply returns
  `&catalog.Unconfirmed{Err}` when its write was answered `ok` and only
  the confirmation is missing. `write` then settles the change as made
  (object empty, `Left` read by the key with a context that outlives
  the caller's, as `Settle` already has), sets `Change.Unconfirmed` to
  the reason, and answers: written under this key, no entity yet,
  change *id* is on record. The page shows it and offers undo. An error
  before or from the POST stays failed.
- Test-first: G7 and G8 red on `main`, then the fix.

## 7. Guards

Served guards run through `startServerIn`
(`cmd/ha-airlock/serve_test.go:97`); the stand-in gets a script store
beside `Home.Scenes` that replaces on POST, creates the registry entry
`(script, key)` and removes it on DELETE, as Core does.

**G1 — `TestScriptCheckKnowsEveryActionKey`** (`internal/content`, the
ADR's row 3). The 21 keys of `ACTIONS_MAP` and the nine built-in
condition kinds plus `sun`, `zone`, copied with their lines; each has a
case with its verdict. Rows beyond: a step with no key, with an unknown
key, with two; an unknown key inside each accepted kind.
Bite: the default branch of the step switch.

**G2 — `TestScriptCheckFindsEveryTemplateAndEveryEntity`**. Over every
accepted fixture of G1, each string leaf in turn is replaced (a) by
`{{ x }}`: refused; (b) by `lock.front_door`: refused, or the id is in
`Control` or `Read`. No position is listed by hand, so a key added
later is covered. Bite: (a) the `noTemplate` call at the top of
`Script`; (b) the refusal of the entity-id form in `data`.

**G3 — `TestServedScriptWriteRefusesWhatActsIndirectly`** (the ADR's
row 4). Rows: a `shell_command` step, a domain mismatch
(`homeassistant.turn_on` on a light), a target inside `data`,
`script.turn_on`, a service not on the table. Each as a create, as an
update that gives it, and as an update of the name alone on a stored
script that holds it. Asserted: refused, the audit row names place and
reason, no POST. Bite, each red by itself: the Never lookup; the
indirect-domain lookup; the table lookup.

**G4 — `TestServedScriptWriteDecidesEveryEntityItNames`.** Control rows
as the scene's G1. Read rows: a condition's entity a rule denies; one
no rule matches; `lock.x` in a condition; an unknown entity in a
condition; an `input_select.x` as a `state`. *Repeated:* parked, the
rule tightened, approved, repeated: refused, no POST. *Control:* an
allowed script is posted and the body equals the approved state.
Bite: the `Decide` call of the read loop; the lock-minimum branch of
the read loop.

**G5 — `script_get` withholds the sequence**: a readable script, one
with a denied entity, one with a template. Bite: the withholding branch.

**G6 — confinement**: the four tools in
`cmd/ha-airlock/confine_test.go`; a forward DELETE is refused.

**G7 — `TestServedCreationWrittenButNotLoadedIsUndone`** (open point
1), a row per kind. The stand-in stores the POST and creates no entity.
Asserted: the answer names the key; the journal entry is not failed and
holds the key; undo from the page empties the store. *Negative control:*
a POST the stand-in answers 400 is journalled failed, undo answers
"not made", the store was never written. Bite: the `Unconfirmed` branch
of `write`.

**G8 — `TestServedCreationWhoseReadBackFailsIsUndoneByItsKey`** (open
point 2), a row per kind. The stand-in fails the first GET after the
POST. Asserted: undo deletes the object. Row: an entry without `Key`
and with `id` in its held state is still undone. Bite: `Key: plan.Key`
in `write`'s `Record`.

**G9 — the Never list on declarations** (open since step 1, assigned to
this step in `notes/handover.md`). `Endpoint.Valid`
(`internal/catalog/endpoint.go:113-127`) refuses a command under
`auth/`, `config/auth/` or `config/auth_provider/` (user and token
management: `components/config/auth.py:23-112`,
`components/config/auth_provider_homeassistant.py:33-131`,
`components/auth/__init__.py:599-801`) and a service for which
`content.NeverService` holds. Bite: each of the two lines. The rest of
the Never list as commands and paths is not read (*Unverified*).

The existing fail-closed guard for a kind without a check covers
`KindScript` once the tools exist.

## 8. Cut, and the measurement

**PR A — the shared path** (`0.32.1-dev`, a fix): section 6 for scenes,
G7 and G8 with their scene rows.
**PR B — scripts** (`0.33.0-dev`): `content.Script`, the read loop,
the four tools, `phrase.ScriptWrite`, `approval.Entity.Use`,
`configure:script` on the page, G1–G6, G9, the script rows of G7 and
G8.

The gate, the journal, the declarations and the composition root are
the coordinating session's work. `content.Script` with G1 and G2 can go
to `impl` and `guard`: it is pure, and Fable reads it before the merge.
Each PR: `docs/tools.md` regenerated, `CHANGELOG.md`, the tool counts in
`CLAUDE.md`; PR B also ADR 0008's *Conditions*, *Order of building* and
*Unverified*.

**Measured on the owner's instance** after PR B. Proposed object: a new
script `script.ha_airlock_test_script`, "ha-airlock test script",
`mode: single`, whose sequence is `input_boolean.turn_on` on
`input_boolean.ha_airlock_test` and then a `delay` of 60 s. Rules: the
ones of the scene measurement plus `configure:script` (ask).

0. Read-only, before: all script entity ids; the helper's state. The
   owner is told that `scripts.yaml` loses its comments.
1. Create: parked; the page shows the sentence, the difference, the
   entity with its rule and use, the note. Approved, repeated: the
   entity appears; `script_get` equals the approved state.
2. Negative controls, each refused with its place, and no script of
   that key afterwards: one more target no rule opens; a `{{ }}` in
   `data`; a `script.turn_on` step; a `shell_command` step.
3. The owner runs the script in Home Assistant's UI (ha-airlock has no
   tool that runs one): the helper goes `on`, the script is `on`.
4. While it runs, an update of the name, approved: the script's state
   goes `off` before the 60 s end. *Control:* a run without an update
   stays `on` for the 60 s. This measures the ADR's "a write stops the
   running instances".
5. Undo of the update: the name is back. Undo of the create: GET 404,
   the entity and its registry entry are gone.
6. After: the other scripts' entity ids equal step 0.

Not performable on the instance: open point 1 (it needs a Home
Assistant that does not load `scripts.yaml`). G7 on the stand-in is its
only proof.

## 9. Decisions for the owner

1. **The cut.**
   - *Two PRs: A the shared path with scenes, B the check and the
     script tools* (recommended). A is a change to the journal and to
     every `Revert`; it is proved on the kind that exists before a
     second kind depends on it. The ADR's step 3 alone ships a package
     the App does not run and nothing to measure, so it goes with the
     tools.
   - *One PR* (`0.33.0-dev`), as step 2 took.
   - *Three PRs*: A, the pure check, the tools — the ADR's table to the
     letter.
2. **`wait_for_trigger`, and the check of triggers.**
   - *Refused in this step; triggers are read and built with
     automations* (recommended). The listed triggers' schemas are
     unread (ADR, *Unverified*); a script needs none of them, an
     automation needs all. The ADR's table of building gets the cut.
   - *Triggers now*: the ADR's step 3 complete, a larger read first.
3. **Which services a script may call.**
   - *A closed table, first cut `turn_on` and `turn_off` of `light`,
     `switch`, `input_boolean`* (recommended). Today a rule's `control`
     opens what the six control tools do. Under the ADR's text it would
     open, inside a script, every service of the entity's domain with
     any literal data. "What the check does not know, it refuses" then
     holds for services too, and `control` means one thing. Each
     further service is an entry with a read of its schema. ADR 0008
     *A service call* gets the sentence.
   - *Any service of the target's domain*, the Never list as the floor:
     the ADR as written, broader from the first day.
4. **The key of a new script.**
   - *The client gives `object_id`*, pattern `^[a-z0-9]+(_[a-z0-9]+)*$`,
     not one of Core's four reserved names (recommended). The key is
     the entity id and the service name; the approval names
     `script.<object_id>` before anything is written.
   - *Slugified from the name*, as the frontend: needs Core's slugify
     rebuilt in Go.
   - *32 random hexadecimal characters*, as scenes: an unreadable
     entity id.
5. **`script_get` when the sequence cannot be shown.**
   - *Withhold the sequence and say so* (recommended): one mechanism for
     "one entity is not readable" and "the check cannot read this
     script"; nothing half-shown that a later update would write back.
   - *Replace each unreadable entity by a placeholder and count them*:
     nearer to step 2's decision 1, but an update of that sequence
     would post the placeholders.
   - *Refuse the script.*
6. **The object of the measurement**: the proposal of section 8, or
   another the owner names.

**Decided by the owner on 2026-12-01:** (1) **one PR** (`0.33.0-dev`),
not the recommended two: section 8's A and B ship together, A's
commits first; (2) `wait_for_trigger` refused, triggers built with
automations; (3) the closed table of services; (4) the client gives
`object_id`; (5) `script_get` withholds the sequence and says so;
(6) the proposed measurement object.

## 10. Better than others, better than before, the right cut

- **Than the comparison targets.** Core's editor stores any sequence an
  administrator posts and asks about no entity; the script then runs
  for whoever calls it. ha-mcp: not read, its tree is not on this
  machine.
- **Than before.** ha-airlock wrote no script. The refusal of templates
  gives a property Core does not have: a caller's variables
  (`entity.py:438-442`) reach nothing, so what the owner approved is
  what runs, whoever calls it and with whatever data. The journal no
  longer loses a write that Core accepted.
- **The right cut.** One check serves the write, the read and later the
  page; the gate maps the kind to it, so no tool chooses a weaker one.
  The key lives beside the state, not in it, which is the only shape
  that fits a scene and a script alike. Triggers wait for the kind that
  needs them. The service table and the Never list are code, the
  entities are the owner's rules.

## Unverified

- **Triggers**: none of their schemas read; `wait_for_trigger` is
  refused.
- **`move_top_level_schema_fields_to_options`**
  (`helpers/automation.py:80`): seen called for `sun` and `zone`
  (`sun/condition.py:172`, `zone/condition.py:141`), not read. Which
  form the frontend writes for them: not read.
- **That the pattern of decision 4 always passes Core's slug test**:
  `util.slugify` not read. A mismatch is a 400 with nothing written.
- **Which entity id Core gives a script whose `script.<key>` is taken**
  by a registry entry of another unique id: the entity platform was not
  read. The create refuses that case before it posts.
- **Services beyond the table of decision 3**: none of their schemas
  read; that is the reason for the table.
- **The Never list as WebSocket commands and REST paths** beyond the
  three auth prefixes (Supervisor commands, `.storage`): not read; G9
  is a floor, not the list.
- **`weekdays`, `time`, `sun_event`, `cv.icon`, `TRACE_CONFIG_SCHEMA`**:
  the check passes these literals to Core's validation, which refuses
  before it stores (`view.py:118-130`).
- **That no accepted action reads an entity from a literal the check
  takes as one** beyond the positions of section 2: G2 proves the
  check's own consistency, not Core's reading. `repeat.for_each` and
  `stop` were read in the schema only, not in `helpers/script.py`.
- **`numeric_state`'s line range** in the ADR (`:1617-1620`) fits this
  pin; the ADR's other citations were not read again, except
  `entity.py:470-473`, which moved to `:482-485`.
- **The frontend's `ScriptConfig` type** (`src/data/script.ts`): not
  read; Core's schema is the authority here.
- **How long the script reload takes** and what an entry written by
  0.32.0 looks like in the owner's journal: not measured.
- **Open point 1 on a real Home Assistant**: not performable without
  changing the owner's configuration.

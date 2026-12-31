# ADR 0007 — Access is decided by rules over Home Assistant's own selectors; a denial cannot be lifted

Status: accepted, 2026-11-29. The owner set the requirement and decided
seven points, named at the end of *Context*; the rest is accepted as
proposed. Supersedes the release by label of ADR 0005 and the policy file
of `CONCEPT.md` §5. Built up to step 5 of *Order of building*. The decision brief with every reference
fact is `notes/adr0007-permission-rules-brief.md`; Home Assistant facts
below are cited at Core `78677c03648`, this repository at `d786fce`.

## Context

ADR 0005 releases an entity for control by a label: the owner puts
`airlock` on every entity a client may switch. The policy file
(`internal/policy/policy.go`) opens tiers and kinds of configuration per
profile and lives on a read-only mount (`config.yaml:29-35`). Both are
correct and both are the wrong unit for a person: a house has hundreds
of entities, and the owner thinks in areas, devices and kinds of thing
("the switches in the hallway", "not the lamp", "never the locks"). The
owner, on 2026-11-29: release entity by entity will not be accepted; the
interface reaches every Home Assistant element in principle, everything
it does is logged, and the owner allows and forbids with several rules
over entities, devices, areas, domains, device classes and everything,
sees the rule set in force across all rules, and needs no file.

The owner decided:

1. **The strictest matching rule wins; a denial cannot be lifted
   anywhere.** No order among rules decides.
2. **Nothing matches: denied.** "Read everything" is a rule the first
   start creates, visible and switchable, not a built-in default.
3. **Configuration is `ask` or `deny`, never `allow`.** ADR 0006's
   difference and undo stay the protection.
4. **Locks, alarm panels and garage, door and gate covers ask at
   least,** whatever a rule says.
5. **The policy file is not migrated.** The rules start from the
   first-start rule.
6. **The sidebar page is built with Lit web components, as Home
   Assistant's frontend is,** and fits into Home Assistant seamlessly,
   with an appealing look and excellent usability. The assistant
   recommended server-rendered templates with a little embedded script,
   for the smaller dependency set and the single toolchain; the owner
   chose Lit for the closer fit. The reasons are on record here.
7. **The page speaks German and English,** following the browser's
   language, English otherwise. Amended by the owner on 2026-11-30: the
   server resolves the language per Home Assistant user — what the
   administrator chose on the page, then the browser's `Accept-Language`,
   then English — and the authorization server's waiting and refusal
   pages follow the browser's `Accept-Language` the same way.

The Never list of `CONCEPT.md` §4 stands; the owner confirmed it. The
owner added one boundary: the only App ha-airlock may not change or
configure is ha-airlock itself.

## Decision

### A rule

A rule has a name, an on/off switch, the clients it applies to, a
subject, an optional `except`, the action classes it governs and one
effect: `allow`, `ask` or `deny`.

**Clients.** All clients, a profile (`local`, `remote`), or one approved
client; since ADR 0040 a list of profiles or a list of clients. The profiles of ADR 0004 stay as a value a rule names, not as a
second rule set.

**Subject.** A set of selectors. Within one selector a list is OR; the
selectors of a subject are AND. A rule stores ids, never names: a name is
mutable text from Home Assistant and untrusted.

| Selector | Matches an entity when | Source |
| --- | --- | --- |
| all | always | — |
| entity | its id is listed | — |
| domain | the part of its id before the dot | `homeassistant/helpers/entity_registry.py:314-317` |
| device | its `device_id` is listed | `entity_registry.py:279` |
| area | its own `area_id`, else its device's, is listed | `homeassistant/helpers/target.py:382`, `:392`; `device_registry.py:633` |
| floor | that area lies on a listed floor | `target.py:341-346`; `area_registry.py:78` |
| label | the entity, its device or its area carries the label | `target.py:329-338` |
| device class | `device_class`, else `original_device_class` | `entity_registry.py:507` |
| integration | its `platform` | `entity_registry.py:269` |
| entity category | its `entity_category` | `entity_registry.py:282` |

A selector matches at least what Core's expansion of the same target
reaches, the child devices of a selected device included
(`target.py:168-176`, `:334-335`), and in addition the hidden and the
configuration/diagnostic entities that Core leaves out of an area,
floor or device expansion (`target.py:353-357`). A rule that keeps a
client away must not miss what the UI hides.

**`except`** is a second subject taken out of the first, as Core's
target has an exclude block (`target.py:101-107`). It narrows the rule it
stands in and nothing else: "deny control of locks, except the shed lock"
is a narrower denial, not a later allowance. No other rule can reach
into a denial.

**Entities without a registry entry** (no `unique_id`:
`helpers/entity_platform.py:1171-1173`) have no device, area or label to
select on; inferred from Core's source, not measured, they can be matched
by `all`, entity, domain and device class (the state attribute,
`helpers/entity.py:198-199`) only. The page marks them "not in the
registry", so the owner sees that an area rule cannot reach them.

**A registry object as subject.** A tool that reads or changes an area,
a floor or a label has that object as its subject, not entities. An
area is matched by `all`, the area selector (its id), the floor
selector (its floor) and the label selector (its labels); a floor by
`all` and the floor selector; a label by `all` and the label selector.
Domain, device, device class, integration and entity category never
match a registry object. A change to the entity registry has the entity
as its subject. This declaration replaces `catalog.Carrier`.

**An area Home Assistant does not hold** (added 2026-12-04, 0.45.2-dev).
An area id the area registry does not hold, named by a call as its
subject (`area_update`) or as where it moves an entity (`entity_update`),
is to the rules an area with nothing but its id, as an entity without a
registry entry is an entity with nothing but its id and device class:
`all` and an area selector naming it match, a floor or a label selector
does not. An entity moved into it is placed there by the id, with no
floor and no labels of the area. The rules decide it first; where they
would let the call go on, it is refused as `unresolved`, so a client
learns that an area is absent only where a rule reaches its id. The
area an entity or its device lies in *now* is not chosen by the call:
where the registry does not hold it, the call is refused before the
rules, for a target without that area's floor and labels would slip past
a rule over them. Core clears the area of every device and entity when
it deletes an area (`helpers/area_registry.py:323-341`,
`helpers/device_registry.py:4901-4913`, `helpers/entity_registry.py:2773-2781`
@640ddbbc619) but
does not check a stored `area_id` when it loads the registries
(`helpers/entity_registry.py:2512`, `helpers/device_registry.py:4579`),
so such an entry can exist.

**Action classes.**

| Class | Tools |
| --- | --- |
| `read` | the tier R0 tools about entities, their history, and the areas, floors and labels |
| `diagnose` | the tier R0 tools about the system: `system_log_list`, `repairs_list_issues`, `config_entries_list`, `trace_list` |
| `control` | the tier R1 tools |
| `configure:<kind>` | the tier R2 tools, one class per kind of ADR 0006 (helper, area, label, entity, …) |

Later tiers get classes with their tools. A rule may govern several
classes and has one effect. The effects a class accepts are part of the
engine, not of the editor: `read` and `diagnose` take `allow` or `deny`
(a read is filtered, not parked for approval); `control` takes all
three; a `configure` class takes `ask` or `deny`. A rule whose effect a
class it governs does not accept is refused when it is saved, and a
stored rule set holding one is refused when it is loaded, as ADR 0006
refuses a policy file that allows a configuration kind (ADR 0006,
*Decision*).

### Deciding a call

Every tool declares its action class and how its subjects follow from its
arguments: the entities it acts on, the registry objects (area, label,
floor) it changes, or none. This generalises what the catalogue declares
today (`internal/catalog/control.go:16-23`, `catalog.go:140-144`). A tool
without the declaration is a defect the catalogue test refuses.

The gate collects every enabled rule that applies to the client, governs
the class and matches a subject, and takes the strictest effect:
**`deny` over `ask` over `allow`**. No match is `deny`. The result does
not depend on the order of the rules, and adding an `allow` never
loosens a result; both are properties a test checks over permutations.
For a list, an added `allow` can turn a refusal into a list, possibly an
empty one: the filter still leaves out every item another rule denies.

- **A write over several subjects** takes the strictest effect over all
  of them: one denied subject refuses the call.
- **A subject that is none** (a list of the system's log, the creation of
  a helper) is matched by `all`, and a creation also by the domain it
  creates.
- **A read over many entities** is filtered, not refused, once a rule
  allows the client to read: a denied entity
  or registry object is absent from the answer, and the audit record
  counts what was left out. The gate filters on a result shape the
  tool declares; a tool does not filter itself. As built (step 5):
  - A list runs only where an enabled rule that applies to the client
    allows the tool's class (`read`) for some subject; without one it is
    refused before anything is read, with the decision `deny`. Only the
    rules are looked at, never a subject or an exception, so the refusal
    tells nothing about Home Assistant's data. A rule that denies `all`
    beside such an `allow` does not refuse the call: the list runs and
    comes back empty, recorded as `filtered` by the denying rule where it
    left something out (owner, 2026-11-29). `states_get` follows the same rule.
  - Each item is decided over its own subject; anything that is not
    `allow` is left out. The registries are read fresh for every call,
    the entries of all of a result's entities in one
    `config/entity_registry/get_entries`
    (`components/config/entity_registry.py:151-175`); nothing is cached.
  - `states_get` lists a denied entity under `missing`, with the ones
    that do not exist: the client cannot tell the two apart.
  - Where a list has a limit (`entities_list`), the gate applies it after
    the filter; a cut before it would let `truncated` tell of a denied
    entity.
  - An entity that `entities_list` or a helper list read from the entity
    registry and that has no entry by the time it is decided was removed
    in between; it is left out, because without its entry no rule over
    its labels, device or area could reach it.
  - A helper whose entity is not registered is about no subject a rule
    could select; it is listed only where nothing could be left out (the
    rule for lists that cannot be filtered, below).
  - `logbook_events` is not one entity per entry
    (`components/logbook/processor.py:404-417`, `:508-509`, `:537-546`):
    it runs only where a rule allows reading everything and no rule
    denies a read.
  - An allowed item can still name a denied area, label or floor, such
    as the `area_id` of an entity whose own rule allows it, and a denied
    entity: an area's `temperature_entity_id` or `humidity_entity_id`,
    a group's members in `attributes.entity_id` (owner, 2026-11-29). The
    filter decides subjects, not the references inside them; what a
    denied entity is, `states_get` does not tell, it lists it as missing.
  - The audit record counts the omitted items (`omitted`) and names the
    rules that decided the items; it does not name what was left out.
    The client is not told the count; each list's description says that
    the owner's rules decide what it holds.
  - A result outside its declared shape is withheld (`shape_mismatch`),
    and so is a list whose subjects cannot be read (`unresolved`). An
    entity whose registry entry names an area or a device the registries
    do not hold is left out alone (`unplaced`), as is a logbook entry
    about one; a call that names it stays refused.
- **Free text** cannot be filtered: a denied entity's name can appear in
  a log line. `diagnose` is its own class for that reason, and the page
  says so where it is set.
- **The minimum for locks and the like.** After the rules, an entity of
  domain `lock` or `alarm_control_panel`, or a `cover` of class
  `garage`, `door` or `gate`, is raised to `ask` for `control` if a rule
  allowed it. No rule lowers this. Core's default exposure to voice
  assistants also leaves locks and alarm panels out
  (`homeassistant/components/homeassistant/exposed_entities.py:54-66`);
  it exposes covers, which this record does not follow for these three
  classes. No tool controls these domains yet (ADR 0005); the minimum
  is part of the engine from step 1 and tested there, and every control
  tool for them that a later record adds is tested against it.
- **A change of what a selector reads** — an entity moved to another
  area, an area to another floor (`internal/catalog/registries.go:659`,
  `:106`) — is decided against the state before and after, and asks at
  least. A client cannot move an entity into an area it may control
  without the owner's approval. A change of an area's floor is decided
  over the area before and after.
  ADR 0006's ban on writing labels stays and now protects every label a
  rule names.
  *Amended 2026-12-31:* an area gets its id from its name too
  (`helpers/area_registry.py:286` @cdb49efc161), so no area is created
  while an area a rule names is missing, as for a label. Which name gives
  which id is not foreseen: Core's `slugify` transliterates
  (`util/__init__.py:39-44`), which this server cannot repeat. The refusal
  tells the client that something the rules name is missing, not what; the
  audit log names it.
- **A creation lands fresh.** A creation is decided without registry
  state, so what Home Assistant gives it is read back after the write:
  where Core gave it a deleted entity's entry back
  (`helpers/entity_registry.py:1689-1712` @cb180946f06) — labels, area,
  device class or entity id a rule selects on — it is taken back
  (0.42.1-dev, `notes/key-restore-fix-plan.md`).
- **For a write, the decision is not taken from a cache.** The gate
  reads the subject's entity, device and area entries when it decides
  (`internal/resolve`); a call parked for approval is decided again, from
  fresh reads and the rules then in force, when it is repeated, before the
  approval is used. A snapshot serves lists and the page.

`ask` is ADR 0005's approval for `control`: out of band, bound to
client, tool and arguments, single use, expiring. For a `configure`
class it is ADR 0006's approval with the difference, bound in addition
to the state it was shown against.

### What no rule opens

- The Never list (`CONCEPT.md` §4).
- **ha-airlock itself.** Its entities belong to the device Home
  Assistant registers for the App, with the identifier
  `(hassio, <the App's slug>)`
  (`homeassistant/components/hassio/entity.py:101-102`); `control` and
  every `configure` class are refused for it under every rule, reading is
  not. Its own Core user, its rule store and its kill switch are reached
  by no tool. Since 0.45.1-dev the refusal names the App only where a rule
  would let the call go on; where the rules refuse, the refusal is theirs,
  so that it does not tell a client which entities are the App's
  (`TestOnlyEntitiesARuleSelectsAreControlled`). The decision does not
  move.
- The kill switch, checked before the rules
  (`internal/gate/gate.go:244`), and rate limit, redaction and audit.
- The catalogue. "Allow everything" allows what the catalogue has; there
  is no generic service call. Control today is lights, switches and
  `input_boolean`; a rule for climate has an effect when its tools exist.

### Where the rules live

The rules are kept in the App's data directory beside the grants, the
kill switch and the journal (`cmd/ha-airlock/serve.go:190-221`), written
atomically, and edited only on the sidebar page, behind the
administrator check and the page's token
(`internal/panel/api.go:159-161`, `internal/panel/guard.go:97-123`). No
file is needed and none is read.

Every change is an audit record: the administrator, and the hash of the
rule set after it. At start the stored set must hash to the last
recorded value; if it does not, every call is denied and the page says
why. An edit is made in a draft; the page shows what it changes in
effect ("14 entities become controllable, among them …") and **Apply**
is the recorded act.

A draft is held to more than the stored set: a key written twice in one
object or in another case, which the form would show only in part, and a
class whose kind does not exist, which would deny nothing, are refused
when it is checked and applied. A stored set that holds one is read as
before, because refusing it would refuse every call.

The policy file of today is not migrated (the owner, 2026-11-29). This
version does not read it; the first start creates the rule "read
everything" and nothing else, and the page says once that a policy file
found in the App's configuration folder is no longer read. The label
`airlock` has no meaning of its own any more; a rule can name it like
any other label.

### The page

- **Rules**, grouped Deny / Ask / Allow, each with its switch, its
  clients and a count of what it matches; no dragging, since order
  decides nothing.
- **The editor** reads as a sentence: *for* clients, *these* subjects,
  *except* these, *may* these classes, *effect*. Pickers show the name
  and the id and store the id; names are escaped text.
- **In force**: one row per entity, filtered by area, domain and client,
  with what `read`, `control` and `configure` resolve to and the rule
  that decided; **Explain** lists every matching rule. A rule naming an
  object that no longer exists is marked.
- **What if**: a client, a tool and its arguments give the decision and
  its explanation, from the steps the gate takes for that call up to the
  approval. The arguments, not a target alone: only they carry an
  `area_id` that moves an entity, a tool of the wrong domain, or a
  helper kept in YAML. A change's plan runs against a Home Assistant that
  answers reads only; nothing runs, and nothing is written to the audit
  log.
- **Presets**: read everything — `read` and `diagnose` for all, created
  at the first start; control lights and switches; configure helpers
  (ask). Where `diagnose` is set the page says that a denial of reading
  an entity does not reach its name in free text.

### How the page is built

The whole sidebar page — approvals, the audit log, the changes with
undo, the kill switch, the clients and the rules — becomes one
application of Lit web components. The server-rendered pages stayed
until their part was replaced; the last of them went in step 6.

- **Like Home Assistant.** The look, the components and the design
  tokens (colours, card, spacing, typography, light and dark) follow
  Home Assistant's frontend. Which of them, whether the page can follow
  the theme the owner chose in Home Assistant, and how the frontend
  frames an Ingress panel are read from the frontend's source before
  this step is planned (not checked out on this machine; nothing here
  rests on it yet).
- **Usability is a requirement with a check.** It works with the
  keyboard and a screen reader, on a phone in the companion app, and in
  light and dark; every action answers visibly; a destructive action
  (a deny removed, a rule set applied, an undo) shows what it will do
  before it does it. The owner judges it on the instance.
- **The browser is a client of the server, never an enforcement
  point.** The page talks to a JSON interface on the Ingress listener
  behind the same administrator check and a token the page sends in a
  header; every decision, every check of a rule and every count is the
  server's. Names from Home Assistant are rendered as text, never as
  markup.
- **No code loaded at run time, and no fetch at build time on the
  owner's machine.** The Supervisor builds the image from the
  repository, and the build fetches nothing today (`Dockerfile:13-14`).
  The page's bundle is built from a committed lock file and committed
  itself, embedded into the binary and served by it; the pipeline
  rebuilds it and fails when the result differs. The Content Security
  Policy allows scripts from the page's own origin only.
- **The page's token stops other sites, not Home Assistant's own
  origin.** That origin is Home Assistant's: the frontend and every
  App's Ingress page are paths on it
  (`supervisor/supervisor/apps/app.py:850-855`, `9fd4135`), one session
  cookie opens all of them (`supervisor/supervisor/api/ingress.py:181-190`,
  `9fd4135`; `frontend/src/data/hassio/ingress.ts:6-9`, `9dd88a2`), and
  the frame has no sandbox
  (`frontend/src/panels/app/ha-panel-app.ts:148-159`, `9dd88a2`). The
  page's token therefore stops requests from other sites, not code on
  that origin. Such code needs no token of ours: the frontend keeps the
  administrator's access token on its `window` and, when the login is
  stored, in the origin's storage
  (`frontend/src/common/auth/token_storage.ts:17-19, 31, 41-44`,
  `9dd88a2`).
  ha-airlock treats every App with Ingress as trusted to the level of a
  Home Assistant administrator and adds no check against it. That a page
  on the origin can read this window or storage is the browser's
  same-origin rule, not measured.
- **Every JavaScript dependency is a decision**, as every Go one
  (`CLAUDE.md`): its licence checked, a `CHANGELOG.md` entry, as few as
  the page needs. Lit is BSD-3-Clause.
- **Texts in German and English** live in the bundle; the server's
  messages that the page shows are keys, not sentences. The approval
  sentence and the authorization server's pages are rendered by the server
  from one catalogue (`internal/phrase`): English in the audit log, the
  reader's language on a page.

## Consequences

- ADR 0005's release by label and the policy file are superseded:
  `policy.go`'s tiers, kinds and control label, `catalog.Carrier`, the
  gate's `released`, `holds` and the labelling of created objects, and
  the `addon_config` mount. The approval of ADR 0005 and the difference
  and undo of ADR 0006 stay.
- A second toolchain: Node and npm build the page's bundle on the
  developer's machine and in the pipeline, never on the owner's. A
  JavaScript dependency is a new kind of supply-chain risk, kept small
  by the committed lock file and bundle.
- The rule store is writable by the App, where the policy file was not.
  A defect in ha-airlock could change its own rules; the hash bound to
  the audit log makes such a change visible at the next start, and from
  then on every call is denied. ADR
  0006 records the same for the journal.
- The gate needs the entity, device and area registries for every
  decision about a write, and a snapshot for reads and the page.
- A notice that an applied rule now matches a new entity needs a
  subscription to the registries (Core lets a non-administrator
  subscribe to their events, `homeassistant/auth/permissions/events.py:30-50`
  @cb180946f06). Step 7 built it (`internal/watch`, plan
  `notes/adr0007-step7-plan.md`): an event is a trigger only, a full read
  is compared with a persisted baseline, and the gate keeps reading Home
  Assistant per decision and never reads the watcher.

## Better than others, better than before, the right cut

**Better than the comparison targets.** Home Assistant's exposure to
voice assistants is one switch per entity and assistant with defaults by
domain (`exposed_entities.py:370-393`, `:452-483`): no action classes, no
denial, no explanation. ha-mcp switches tools on and off, not subjects
(`CONCEPT.md` §9; its source was not read for this record). Rules over
subject, action and effect, with the deciding rule shown for every
entity, are in neither.

**Better than before.** The owner names areas, devices and kinds instead
of labelling entities; denials exist; the page shows the result instead
of leaving it to be worked out from a file and labels. One respect is
weaker: the read-only mount (*Consequences*).

**The right cut.** The rules are a pure package with no I/O that
evaluates a call against a resolved subject; a resolver reads the
registries; the gate is the only caller that enforces, and the page calls
the same evaluation to explain. Order was the owner's first wording; it
is not in the decision because an order lets a moved rule open what a
denial closed — the owner chose that a denial cannot be lifted.

## Order of building

Each step ships alone and is measured before the next.

1. The rule engine: the owner's example (read everything; control the
   switches of the hallway; deny the lamp) as a table test, the
   permutation and added-allow properties, the effects each class
   accepts, and the minimum for locks.
2. The catalogue declares class and subjects for every tool; a tool
   without them fails the catalogue test.
3. The store, its audit records and hash, and a minimal editor; no tool
   reaches the store; an edit without administrator or token is refused;
   a hash that does not match denies everything.
4. The gate decides by the rules: the policy file no longer read, the
   boundary of ha-airlock's own App, and a moved entity asks.
5. Reads filtered by the rules.
6. The page as a Lit application, after a read of the frontend's
   source: the JSON interface, the bundle and its pipeline check, then
   the rules (in force, explain, what if, draft and difference,
   presets), then the pages of today moved over; German and English.
7. Registry subscription and the notice of a new match (0.41.0-dev).
8. More control tools, each kind under its own record. The mechanism
   and the first kind, the helpers' values, are ADR 0009 (0.43.0-dev);
   covers and valves are ADR 0010 (0.44.0-dev), which adds gas valves to
   the minimum for locks above; climate devices, fans and humidifiers are
   ADR 0011 (0.45.0-dev), which also stops the control of an entity
   without a registry entry.

## Measured

- The boundary of the App holds on the owner's instance (Core 2026.11.3,
  ha-airlock 0.11.1-dev, 2026-11-29). `switch_turn_off` on
  `switch.ha_airlock`, the App's own switch, is refused as `own_app`.
  If its device did not carry `(hassio, <slug>)`, the rules would have
  decided the call instead.
- That measurement first failed because one device on that instance has
  a number inside an identifier: Core types identifiers as pairs of
  strings (`helpers/device_registry.py:638` @78677c03648) but does not
  check it. Fixed in #53.
- Lists hold only what the rules allow (step 5) on the owner's instance
  (Core 2026.11.3, ha-airlock 0.12.0-dev, 2026-11-29). With a rule
  allowing every read and two denying read for
  `input_boolean.ha_airlock_test` and the area *Schuppen*:
  `entities_list` lacked the entity, `area_list` the area; `states_get`
  listed the entity, an invented id and a sensor in that area under
  `missing` and returned the allowed one; `logbook_events` was refused.
  The audit records of the shortened lists carry the decision
  `filtered`, which the gate sets only when it left an item out; an
  unshortened list (`light`) stayed `allow`, byte for byte the result
  from before the rules. Negative control: the two denying rules
  disabled, the entity, the sensor and the area came back,
  `logbook_events` ran, and the decisions were `allow` again. Not
  measured: the count `omitted` itself, which the sidebar page does not
  show.
- The filter's time, one call each: `entities_list` (`light`, 108
  entities) took 99 ms without denying rules and 109 ms with them,
  `input_boolean` 116 and 133 ms, `area_list` 13 and 38 ms. Whether the
  difference is the filter or the variation between calls is not
  separated: unverified. No comparable call before 0.12.0-dev was
  recorded.
- 4 of the instance's 4,789 entities with a state have no registry
  entry (one each of `conversation`, `group`, `sun`, `zone`), against
  6,953 registry entries (Core's `get_states` and
  `config/entity_registry/list`, read with an administrator's token).

## Unverified

- ha-mcp's access model; its source is not on this machine.
- Everything about Home Assistant's frontend: its components, design
  tokens, theming of an Ingress panel; it is not on this machine.

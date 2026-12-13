# ADR 0026 — A scene, a script and an automation are run as what they do

Status: accepted, 2026-12-13, for scenes (0.79.0-dev). Scripts and
automations follow under this record (R1 breadth slice,
[`notes/r1-breadth-plan.md`](../../notes/r1-breadth-plan.md) §4, PR 3
and PR 4). The reference facts were read by Fable for the plan at these
commits; paths without a prefix are relative to `homeassistant/`:

- Core `7cabde12812`;
- frontend `b92b7af8ab0`.

## Context

A scene, a script and an automation act on other entities. ADR 0008
refuses them where ha-airlock writes configuration: what they do was not
read (*Throughout the configuration*). Running one is the control of
everything it acts on: a rule that allows `control` on a scene would
otherwise open, around the lock minimum and the remote floor, a door the
scene unlocks. Reproducing a scene's state locks, unlocks or opens a lock
(`components/lock/reproduce_state.py:51-55`) and arms or disarms an alarm
panel (`components/alarm_control_panel/reproduce_state.py:52-64`).

A scene of Home Assistant's own platform reproduces the states it stores
(`components/homeassistant/scene.py:384-392`) and names their entities
in its state's attribute `entity_id` (`:373-382`). `scene.turn_on` takes a
transition only (`components/scene/services.py:12-21`); the frontend
sends the entity alone (`src/data/scene.ts:150`). `scene.apply` takes any
entities and states from its caller
(`components/homeassistant/scene.py:221-250`).

## Decision

1. **A run is decided for its entity and for every entity its content
   names** (plan D1). The entity is decided for `control` as any other.
   Then the gate reads the content at the call and decides each entity
   it names for `control`, as if it were controlled itself: one the rules
   deny or do not match refuses the run, and so does one ha-airlock never
   controls (an entity of its own App, of the `hassio` integration) or
   one Home Assistant does not know. The client is not told which: it
   may not be allowed to read the scene's entities; the audit record
   names the entity and the reason.
2. **What the gate cannot read whole never runs without the owner**
   (plan D2, owner chose 2026-12-12). For a scene that is: a scene of
   another platform (an integration's own scene states nothing of what
   it sets), a state that does not name its entities as a list of
   entity ids, an entity of `script`, `automation`, `scene` or `group`
   among them, an entity that forwards to others (ADR 0010, ADR 0025)
   and an entity without a registry entry. The run is raised to `ask`
   for the local profile, and the approval says that ha-airlock cannot
   read everything it does; a client of the remote profile is refused it
   (`remote_profile`). A `deny` stays a refusal.
3. **An entity under the lock minimum makes the run wait** (plan D3):
   the run is the control of that lock, so the rules raise an `allow` to
   `ask` (`rules.Guarded`) and the remote profile is refused it, as for
   the lock itself (ADR 0023, decision 9). ADR 0008's refusal of such an
   entity where ha-airlock writes configuration stays.
4. **The content is what runs** (plan D4): the scene's platform from its
   registry entry and its entities from its state, never the editor's
   file, which may differ from what is loaded and holds no scene written
   in YAML. The gate reads it (`catalog.RunContent`), never the tool.
5. **The approval is bound to the content as read** (plan D5): the
   scene, its platform, its entities and why it is not read whole are in
   `Facts.Binding`, so a scene that sets other entities after the
   approval waits again. The states a scene sets are not in Home
   Assistant's state of it, so a scene that sets the same entities to
   other states runs under the approval given; the owner approved the
   control of those entities. The window between the gate's read and
   Core's run stays: Core has no call that runs a scene by its content.
6. **The tool** is `scene_turn_on`, R1, class `control` (plan D8),
   without `transition` and without `scene.apply` (plan D13): `apply`
   would control any entity without its tool's checks.
7. **Fail closed.** The gate refuses (`content_unchecked`) a control
   tool that names an entity of `scene`, `script` or `automation` and
   does not read its content, whatever the catalogue declares; the tool
   refuses to state an action without the content read.
8. **A scene without a registry entry** — written in YAML without an
   `id`, or created by `scene.create` — is refused before its content is
   read: an entity without an entry whose state lists members is an
   entity that forwards (`internal/resolve`, ADR 0010), refused
   `forwards`; one that lists none is refused `unregistered` (ADR 0011).
   Who provides it cannot be read.

### Guards

- `TestServedSceneRunIsDecidedOverEveryEntityItNames` (`cmd/ha-airlock`):
  a scene whose entities are all allowed runs at once (the control); one
  with an entity denied, unmatched, of the own App, of `hassio` or
  unknown, or of the own App and forwarding as well, is refused with that
  decision, nothing is sent or parked, and the client is not told the
  entity. The last was red before its fix (Fable's read of the diff). Bite: the run's decision out of the
  preflight.
- `TestServedSceneNamingALockWaitsAndIsRefusedRemote` (`cmd/ha-airlock`):
  with a lock among its entities, under rules that allow everything, the
  run waits, the page lists the lock, it runs once approved; the remote
  profile is refused it, nothing parked. Without the lock it runs at
  once for both (the control). Bite: the raise of an entity that asks.
- `TestServedSceneThatCannotBeReadWaitsAndIsRefusedRemote`
  (`cmd/ha-airlock`): a script, a group, an entity without an entry, a
  state without entity ids, a scene of another platform: local waits and
  is told that not all is read, runs once approved; remote is refused.
  The scene read whole runs at once (the control). Bites: the raise for
  what is not read, and the remote refusal of unread content.
- `TestAnApprovedRunDoesNotRunChangedContent` (`cmd/ha-airlock`): after
  the approval the scene sets other entities: it waits again and nothing
  is sent; set back, it runs. Bite: the content out of the binding.
- `TestServedSceneRunWhatIfAgreesWithTheGate` (`cmd/ha-airlock`): the
  page's forecast says run, wait or refuse as the gate does, and sends
  nothing.
- `TestEveryToolOfAnIndirectDomainReadsItsContent` (`internal/catalog`).
  Bite: the read dropped from `scene_turn_on`.
- `TestARunWithoutAContentReaderIsRefused` (`internal/gate`): a scene
  tool without the read is refused before an approval is parked; the
  catalogue's tool passes that stop (the control). Bite: the gate's stop;
  without it the tool parked an approval for an unread scene.

## Consequences

- An application can activate a scene under the owner's rules, which
  decide every entity the scene sets.
- A rule that allows `control` on all, an area or a label now matches the
  scenes there (plan D8); each is still decided by its content, and a
  scene that sets a lock or cannot be read whole waits for the owner.
- The page's in-force view decides an entity by the rules alone: for a
  scene it does not show what its content would decide. The what-if
  does. Taken up with scripts and automations.

## Better than others, better than before, the right cut

**Better than the comparison targets.** Home Assistant runs a scene for
any user allowed to call `scene.turn_on`, whatever it sets. ha-airlock
decides each entity the scene sets, as if the client had named it.
ha-mcp is not on this machine; that comparison is not performable here.

**Better than before.** A scene had no tool; a client could reach one
only through configuration ha-airlock does not write.

**The right cut.** One fact the gate reads (`RunContent`), on the seam
ADR 0011, 0019 and 0025 built, and the per-entity decision the gate
already takes, with its floors. The tool says only what it calls; the
content is the gate's to read and decide.

**Is it the best architecture?** Yes, with the limits stated: the
window between read and run (decision 5), the states not bound
(decision 5), and the in-force view (Consequences). Each is narrower than
refusing scenes outright, which would leave the owner to allow a script
that runs them undecided.

## Measured

On the test instance with 0.79.0-dev served, 2026-12-13 (Core 2026.12.0,
three scenes written through the editor's endpoint with the admin token,
one rule per profile allowing `control` on the scenes, `light.bed_light`,
`light.ceiling_lights` and the MQTT lock `lock.wohnzimmer_wandthermostat_wz`,
and a rule denying `light.kitchen_lights`):

- **The content is read as Home Assistant runs it.** Each scene's state
  named exactly the entities written, and the audit record's facts held
  them (`content=["scene.m26_allowed","homeassistant",[…],""]`).
- **All allowed runs.** `scene.m26_allowed` ran at once: `light.bed_light`
  turned on with ha-airlock's user in the context.
- **One denied refuses.** `scene.m26_denied` was refused `deny`, the
  record naming `light.kitchen_lights` and the rule, the client told no
  entity; `light.bed_light` stayed off and `light.kitchen_lights`
  unchanged (the control: the same light in the allowed scene changed).
- **A lock waits, remote is refused.** `scene.m26_lock` was refused to
  the remote client (`remote_profile`, nothing parked) while the same
  client ran `scene.m26_allowed` (the control). Locally it waited; the
  page listed the scene, the light and the lock with the rule that
  allowed each; approved and repeated, it ran.
- **Changed content waits again.** Approved once more, then rewritten
  to set `light.ceiling_lights` instead of `light.bed_light`: the repeat
  returned *not run yet* and nothing changed.

Not measured served: a scene ha-airlock cannot read whole (another
platform, a script or a group among its entities); the guards hold it.

# ADR 0050 — The lock minimum follows the link the registry states

- **Status:** accepted, 2026-12-23
- **Amends:** ADR 0010 (which covers and valves are guarded), ADR 0024
  (what the minimum covers), ADR 0033 (the reading of a device's guarded
  entities), ADR 0007 (what `device_classes` matches)
- **Plan:** `notes/seam-hunt-reads-plan.md`, decisions 6 and 7

## Context

The lock minimum makes a lock, an alarm panel, a garage, door or gate
cover and a gas valve ask, whatever a rule allows, and refuses them to a
client of the remote profile. Two ways led round it. Core lines
@357c709e39a.

- **The switch behind the lock.** Home Assistant's "Change device type of a
  switch" (`switch_as_x`) shows a switch as a lock, a cover or a valve. The
  new entity calls the switch's own service
  (`components/switch_as_x/lock.py:45-65`, `cover.py:49-72`,
  `valve.py:50-73`), and the switch stays registered and controllable. A
  rule that allows switches opened the door without asking.
- **The class in the state.** Core writes `device_class` from the registry
  entry or the integration (`helpers/entity.py:1178-1182`) and then lets the
  owner's `customize:` overwrite any attribute (`:1321-1327`). A registered
  entity was resolved from its entry alone, so a garage door by
  `customize:` was guarded by nothing.

## Decision

1. **The switch a guarded entity is made of is guarded as it is.** The
   integration writes the switch's id into the entity's registry options at
   every add (`components/switch_as_x/entity.py:90-97, 132-134`), and the
   registry's list carries them (`helpers/entity_registry.py:420`), which a
   decision over a setting already reads. A switch so named by a lock, or by
   a cover or valve of a guarded class, is under the minimum. One behind a
   light, a fan, a siren or a cover without such a class is not.
2. **`Target.DeviceClass` is the class Home Assistant shows**: the state's,
   else the entry's. `device_classes` matches it; ADR 0007 took the
   entry's alone.
3. **The minimum asks both classes.** Where the state shows another class
   than the registry holds, either one guards: a `customize:` that takes
   `garage` away does not open the door, one that gives it guards. The
   owner's choice in the registry itself still replaces the integration's.
4. **A reading that fails refuses.** Without the states, or without the
   registry's list for a switch, nothing is decided.

## Limits

- Only a link the *registry* states is followed. A template lock or cover, a
  script behind a helper, or an integration that offers a lock and a plain
  switch on one device names what it drives in its own configuration, which
  no registry command carries. Put `ask` or `deny` on the driven switch.
- An entity of `switch_as_x` that Home Assistant never added names no
  switch. One that is disabled keeps the name it was last added with: a
  switch renamed since is not guarded by it until it is enabled again.
- The states are read once per decision over a registered entity. The time
  this takes on a real instance is not yet measured.

## Alternatives

- **Every hidden switch**: the integration hides the switch, but the owner
  can show it again, and other things hide one: a hint, not a link.
- **Every switch on the device of a guarded entity**: guards relays that
  open nothing; ADR 0033 drew that line at settings and buttons.
- **`device_classes` matches either class**: an `allow` over `window` would
  open what the owner sees as a garage door.

## The three questions

- **Better than the comparison targets?** Core has no such minimum. This
  one follows what Core itself records about the link.
- **Better than before?** Two calls that opened a door without asking wait.
- **The right cut?** `resolve` reads the link and the class, `rules` alone
  says what is guarded, and the gate, the lists, the rule page and the
  watcher ask that one function.

## Measured

Test instance, Core 2026.12.3, 2026-12-23: an unreleased build of the tree
that became 0.113.0 (ADR 0043), against 0.112.3 on the same objects.

- **The link is in the list.** `config/entity_registry/list` carries
  `options.switch_as_x.entity_id` for a lock made of a demo switch by the
  "Change device type of a switch" dialog.
- **The switch behind that lock.** On 0.112.3 a remote client switched it and
  a local one needed no approval. The build refuses the remote client, by the
  lock minimum, and the local one waits. Control: a switch behind nothing is
  switched by the remote client on both.
- **Cost.** `switch_turn_on` and `switch_turn_off` took 24 to 35 ms on
  0.112.3 and 69 to 98 ms on the build, with 2424 entities.

- **`customize:`**, on demo covers, 0.113.0 from the store against 0.112.3. A
  window given the class `garage` was opened by a remote client on 0.112.3
  and is refused on 0.113.0. The garage door whose class is set to `null` is
  refused on both. Control: a blind is opened on both.

Not measured: a rename of the switch behind a wrap.

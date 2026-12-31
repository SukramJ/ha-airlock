# ADR 0058 — A group is controlled as every member of it

- **Status:** accepted, 2026-12-31 (owner decisions), decision 1 changed the
  same day after 0.118.0 (owner's decision); built, held by the
  guards, not measured on an instance
- **Amends:** ADR 0009, 0010, 0011, 0024 and 0025 (an entity of the
  integration `group` was refused as forwarding; a group another
  integration provides was decided as one entity), ADR 0007 (what the
  watcher keeps of an entity), ADR 0026 (what a run acts on)
- **Leaves:** ADR 0034 (the four tools that give a light a value refuse a
  light whose state names members in `entity_id`), ADR 0055 (a group of
  recipients is refused)

## Context

A call names one entity, and the rules decided that one. Where the entity
is a group, the call switches others:

- A group made in Home Assistant (integration `group`) was refused, as
  every entity that acts on others is.
- A room or a zone of a Hue bridge, a ZHA group and an MQTT entity that
  states a `group` are provided by the integration of their members. They
  were decided as a lamp is: a rule that allowed the room switched a lamp
  another rule denied.

Core states the members of all four. Read in Core @54d338d0c8d:

| Group | Where its members stand | While it is unavailable |
| --- | --- | --- |
| Hue room or zone | state attribute `entity_id`, beside `is_hue_group` (`components/hue/v2/group.py:143-162`) | absent; the registry entry keeps the translation key `hue_grouped_light` (`:87-92`) |
| ZHA group | `group_entities` (`components/zha/entity.py:62-72`) | in the state and in the entry's capabilities |
| MQTT entity with `group` | `group_entities` (`components/mqtt/entity.py:586-587`) | the same |
| Integration `group` | state attribute `entity_id` (`components/group/light.py:150-152`; every platform alike) | absent; the entry's platform is `group` |

`group_entities` is a capability (`helpers/entity.py:1152-1159`): written
while the entity is unavailable too, and kept in its registry entry
(`:1260-1299`, `helpers/entity_registry.py:436`).

## Decision

1. **The control of a group is the control of every member of it** (owner's
   decision). The rules decide the group itself and each member; the
   strictest effect wins: one `deny` refuses the group, one `ask` makes it
   wait. A member no rule matches takes the effect of the group the call
   names (`rules.DecideMember`), and stays denied where a call names it
   alone. An exception of a rule that lets the group in is a denial of the
   member it takes out, unless another rule matches that member; an
   exception of any other rule says nothing about the group. 0.118.0 refused
   a group with a member no rule allows. The owner changed it: who allows a
   room means its lamps, and listing each of them is work that protects
   nothing a `deny` does not. It holds for groups an integration
   provides and for the integration `group`, which leaves the forwarding
   list. The other forwarding integrations stay refused.
2. **Members are read, never inferred.** They are what `entity_id` and
   `group_entities` of the state and `group_entities` of the registry
   entry's capabilities state together, for every registered entity
   whoever provides it, and theirs in turn, down to the leaves
   (`internal/resolve/members.go`). They are read afresh for each decision.
3. **What cannot be read whole is refused** as `forwards`, whatever a rule
   says: an attribute that is there and is no list of entity ids; an entity
   known for a group that states no member; a member Home Assistant does
   not know, that has no registry entry, that cannot be placed, that is a
   scene, a script or an automation, or that acts on others itself; a group
   that holds itself; more than 4 levels or 200 members. An entity is known
   for a group by one of the attributes, by the platform `group`, or by
   Hue's translation key or `is_hue_group`. A room of the first bridge
   generation has no translation key and names no members: it is known by
   `is_hue_group` (`components/hue/v1/light.py:636-641`) or, unavailable, by
   having no device, which a lamp always has (`:515-526`), and is refused. The members that can be read
   are decided all the same, so that a member's `deny` stays a `deny`.
4. **What stops a member stops the group.** A group that holds a lock, an
   alarm panel or a guarded cover is under the lock minimum: it waits
   under an `allow`, and a client of the profile `remote` is refused it. A
   member on ha-airlock's own App or of the integration `hassio` refuses
   it. No work session covers what the lock minimum guards, nor a group
   not read whole.
5. **A gradient light and its segments are one lamp.** A Hue gradient light
   names its segments in `group_entities` (`components/hue/v2/light.py:150-157`),
   and turning a segment on or off, or its brightness, is the whole light's
   (`HueGradientSegmentLight`, `:367-446`). So the light is decided with its
   segments, and a segment with its light and the other segments. That the
   two name each other is no ring. A rule that denies one segment refuses
   the lamp.
6. **An approval is for the members the owner saw.** The page lists each
   member with the group, the audit record holds them (`facts`), and the
   approval is bound to the sorted list: a group that holds another member
   when the approval is used waits again.
7. **Scenes, scripts, automations and dashboards** that name a group are
   decided by its members, as they are at the write and, for a run, again
   at the run (ADR 0026), where the approval is bound to them. Not kept
   refused: the same reading decides both, and a second rule for the same
   group would be one more thing to explain. A group that holds what the
   lock minimum guards is not named by configuration, as the member itself
   is not. A run over a group not read whole asks the owner and is refused
   to the profile `remote`, as every entity a run cannot read is.
8. **One verdict everywhere.** The members are part of what `gate.Decide`
   asks its registry, so the view of the rules in force, the forecast, the
   difference of a draft, the list of what was written and the watcher say
   what the gate does. The watcher keeps the members it saw; a group that
   states none for a while, as after every start of Home Assistant, keeps
   the ones on record, or it would be listed as opened each time.
9. **A client is not told a member.** It may not be allowed to read it; the
   audit record names the member that refused.

Lists filtered for reading are as they were: a member is read by its own
rules, and a group's state is redacted as before.

### Better than widening the forwarding list

Refusing Hue rooms and ZHA groups as `group` was refused would have closed
the same gap and taken away what people use most. Asking for each group
instead of deciding it would have left the owner to know its members by
heart.

### Guards

- `TestServedGroupIsDecidedByEveryMember`: for each of the four providers a
  group of allowed lamps is switched by one call, and refused by the rule
  that denies one; the record names it, the client does not hear it, and
  the forecast and the view in force agree. Red before the change.
- `TestAMemberWithoutARuleGoesWithItsGroup` (`internal/rules`) and
  `TestServedGroupTakesMembersWithoutARuleAlong`, red before decision 1 was
  changed.
- `TestServedGroupApprovalIsForItsMembers`, red before the change. Bite:
  the members out of the binding.
- `TestServedGroupWithoutReadableMembersIsRefused` and, in
  `internal/resolve`, `TestAGroupThatCannotBeReadWholeSaysWhy`,
  `TestMembersAreReadDownToTheLeaves`, `TestMembersThatWereNotReadAreNotNone`,
  `TestAMemberIsResolvedAsItIsNamed`.
- `TestServedGroupOfAGuardedMemberIsUnderTheLockMinimum`,
  `TestServedSessionCoversAGroupAsItsMembers`. Bites: the members out of
  what a session is asked.
- `TestServedSceneWriteDecidesTheMembersOfAGroup`,
  `TestServedRunsAreDecidedByTheMembersOfAGroup`. Bite: the lock minimum of
  a member in `judgeNamed`.
- `TestServedGroupThatComesBackOpensNothing`. Bite: the baseline kept.

## Consequences

- Groups made in Home Assistant can be controlled where the rules allow the
  group and every member. After the update the watcher lists those the
  rules let in as opened, once.
- A rule that allows only the group switches it with every member no rule is
  about. So a device put into an allowed group later is switched with it, and
  the watcher does not list that: the group was open before and after. What
  must never be switched needs a `deny`.
- An unavailable Hue room or group of Home Assistant is refused where it
  was sent before.
- **What stays open.** A group is known only where Home Assistant states
  it. An integration that groups without stating members is decided as one
  entity, as ADR 0009 says. A Hue room, a ZHA group and an MQTT entity
  leave out a member that has no registry entry
  (`helpers/group.py:92-108`), so ha-airlock does not see it. A group may
  change between the decision and the call, as any entity may be moved. A
  change of members fires no registry event for a Hue room and a group of
  Home Assistant: the watcher sees it at its next pass.
- A group written in YAML without a `unique_id` has no registry entry and
  stays refused (ADR 0011).

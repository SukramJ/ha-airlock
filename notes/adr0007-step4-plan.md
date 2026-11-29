# ADR 0007 step 4 — the gate decides by the rules: plan

Branch `feature/rules-decide` from `main` after #50. Plan judged by Fable
(2026-11-29); Core @78677c03648, Supervisor @9fd4135.

## Items

1. `internal/resolve`: builds `rules.Target` from Core's registries at
   decision time. `entity_registry/get` — `not_found`
   (`components/config/entity_registry.py:140-143`) means no registry
   entry; device class then from `get_states`. Any other error refuses.
   Device chain: `device_id`, then `parent_device_id` as Core's target
   expansion does (`helpers/target.py:167-176`), NOT `via_device_id`
   (owner, 2026-11-29). Composite device ids in rules are expanded as Core
   does (`target.py:189-198`, `list_composite_splits`,
   `components/config/device_registry.py:38`) (owner, 2026-11-29).
   Writes read fresh at decision and again before run.
2. Gate decides with `rules.Decide`: allow runs; ask → ADR 0005/0006
   approval; deny/no match refuses. After an approval, `Current()` is
   read again and the call decided again. Audit: effect, deciding rule
   ids, rules hash.
3. Listed reads until step 5: run only if an applying allow has `all`
   with an empty `except` and no applying deny governs the class. A pure
   function in `rules`. Step 4 ships alone (recommendation taken).
4. R2 SourceNamed: `plan.Object` must be among `Named(args)`, else refuse.
5. Moves: catalogue declares fields a call sets that a selector reads
   (`area_id` of entity_update, `floor_id` of area create/update). Decide
   over target before and after; `area_id: null` = the device's area.
   Area to another floor: decided over the area only, the approval says
   its entities move along (recommendation taken). Catalogue test: a tool
   sending `area_id`, `floor_id` or `labels` without a move declaration
   fails.
6. ha-airlock's own App: control and every configure class refused for
   entities on any device carrying `["hassio", slug]`
   (`components/hassio/entity.py:100-102`); slug from Supervisor
   `GET /addons/self/info` (`api/apps.py:172-176`, `:245`), built as
   `<repo hash>_<slug>` (`store/data.py:243`). Unknown slug → control and
   configure refused entirely. Own audit decision, before the rules,
   repeated before the run. Today `switch_turn_off` reaches the App's
   stop switch (`hassio/switch.py:78-82`).
7. Control-label machinery goes (`catalog.Carrier`, `ControlLabel`,
   `release()`, labelling of creations). Journal's `Released` stays
   readable. No tool changes a label any rule names (disabled rules and
   `except` count); label creation refused while a rule-named label is
   missing (Core generates the id, `helpers/label_registry.py:154`).
8. `internal/policy` deleted; profiles to `rules`; call limits gate
   constants. `/config/policy.json` present → logged and shown once on the
   page as no longer read (not a start error, `serve.go:158-175`).
9. Preset = read only: control and configure denied until the owner adds
   rules, `input_boolean.ha_airlock_test` included.
10. Bite proofs, docs, CHANGELOG, `config.yaml` minor bump; fix stale ADR
    0007 citations (registries.go:635→:665, :101→:105; gate.go:700-716 →
    :731-760) and the false via-chain comment at `rules.go:242-245`.

## After the hunt (2026-11-29)

- Fixed: a child device without an area lies in its parent's area and
  carries the labels of the devices above it (Core
  `helpers/device_registry.py:5059-5080`, `helpers/target.py:332-335`).
- Fixed: without the App's slug no call controls or configures anything.
- Owner (2026-11-29): groups and other forwarding entities (`group`,
  `switch_as_x`, `template`, unregistered with an `entity_id` attribute)
  are refused for control now; **deciding their members is a later step
  with an ADR 0007 amendment**, after a Fable read of Core's group,
  switch_as_x and template integrations.
- Not done: the rules hash in each tool_call record (plan item 2); the
  set in force is the last `rules` record before the call. Open for the
  owner.

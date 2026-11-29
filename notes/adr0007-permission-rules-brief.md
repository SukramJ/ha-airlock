# Decision brief: rule-based permissions replacing label release

Fable's fact note and plan of 2026-11-29, the source ADR 0007 is written
from. Pins: ha-airlock `d786fce`, Core `78677c03648`. ha-mcp was not read
(not checked out on this machine); statements about it rest on
`CONCEPT.md:193-207`. M = measured at the cited line, I = inferred.

## The owner's requirement (2026-11-29, translated)

Releasing entity by entity (label `airlock`, ADR 0005) is too fine-grained
to be accepted. Access to all Home Assistant elements in principle, every
MCP activity logged. Allow and forbid specifically by entity, device,
area, everything, domain, device_class, … Several rules with an order /
priority; a view of the effective rule set across all rules. Deny before
allow. The only App ha-airlock may not change is ha-airlock itself. No
configuration file needed.

## 1. Rule model

Rule = `{id, name, enabled, applies-to (all clients | profile | one
grant), subject, except, action classes, effect}`.

Selectors, AND across dimensions, OR within a list, ids only:

- `all`; entity id; `domain` (from the entity id, M
  `core/homeassistant/helpers/entity_registry.py:314-317`).
- device (`device_id`, M `entity_registry.py:279`).
- area: the entity's own `area_id`, else its device's (M
  `helpers/target.py:382`, `:392`; device `area_id` at
  `helpers/device_registry.py:633`).
- floor: the areas of the floor (M `target.py:341-346`;
  `helpers/area_registry.py:78`).
- label: on the entity, its device or its area, as Core expands a label
  target (M `target.py:329-338`).
- device_class: `device_class or original_device_class` (M
  `entity_registry.py:507`).
- integration: `platform` (M `entity_registry.py:269`); `entity_category`
  (M `:282`).
- Not offered: name patterns, manufacturer/model (mutable, untrusted).
- Unlike Core's target expansion, a selector also matches hidden and
  config/diagnostic entities; Core skips them (M `target.py:353-357`) but
  includes them for `exclude` (M `target.py:261-272`).

`except` is a second selector set subtracted from the subject; Core has
the same construct (M `target.py:101-107`).

Entities without a registry entry (M `helpers/entity_platform.py:1171-1173`)
match only `all`, entity id, domain, and device_class from the state
attribute (M `helpers/entity.py:198-199`). Area, device, label and
integration never match them (I); the UI shows them as "not in registry".

Action classes on the catalogue (M `internal/catalog/catalog.go:19-30`,
`:40-48`): `read` (R0 about entities), `diagnose` (R0 about the system:
`system_log_list`, `repairs_list_issues`, `config_entries_list`,
`trace_list`), `control` (R1), `configure:<kind>` (R2, one per
`catalog.Kind`); R3/R4 get classes when tools exist.

Matching a call: each tool declares its class and `Subjects(args)`,
generalising `Action.Entities` (M `internal/catalog/control.go:16-23`) and
`Change.Holder` (M `catalog.go:140-144`). Subject types: entities;
registry objects (area, label, floor by id); none (diagnose, creations —
only `all`, or domain for a helper creation, matches).

## 2. Evaluation

Recommended: strictest-wins over all matching rules, `deny > ask >
allow`, no semantic order, exceptions through `except`. The owner's
example gives the intended result without order (I). First-match makes a
drag a security change. Strictest-wins is permutation-invariant and an
added allow never loosens a deny — testable properties.

`ask` is ADR 0005's bound approval (M `docs/adr/0005…:38-44`). For
`configure:*` only `ask` and `deny`, ADR 0006 (M `0006…:85-87`).

No match: deny (M CONCEPT.md §5); "Read everything" is the first-run
preset.

Calls over many entities: writes take the strictest effect over all
targets. Lists and reads filter; a denied entity looks absent (M ADR
0005:61-62); the audit record carries the number filtered; filtering in
the gate on a declared result shape. Limit: `system_log_list` is free
text; only `diagnose` governs it (I).

## 3. Fixed boundaries

Never list (M CONCEPT.md §4); halt switch before policy (M
`internal/gate/gate.go:202`); rate limit, redaction, audit. Own App: its
entities hang on the device `(hassio, <own slug>)` (M
`core/homeassistant/components/hassio/entity.py:101-102`); control and
configure refused, reading stays. Own Core user: no user tool. Rule store:
no catalogue tool touches it.

Self-widening path: `entity_update` sets `area_id` (M
`internal/catalog/registries.go:635`), `area_update` sets `floor_id` (M
`:101`). A change of a selector attribute is evaluated before and after
and is always at least `ask`. ADR 0006's ban on writing `labels` (M
`0006:198-200`) stays, protecting every label a rule names;
`controlLabelUntouched` (M `gate.go:642`) generalises.

Static catalogue: "allow everything" is everything the catalogue has;
R1 today is light, switch, input_boolean (M ADR 0005:65-68).

## 4. Storage and editing

`/data/rules.json` beside `grants.json`, `halted`, `changes.json` (M
`cmd/ha-airlock/serve.go:245-260`), written atomically. Every change an
audit record with the administrator and the hash of the new set; at start
the store's hash equals the last recorded one or everything is denied
with a banner. Edited only on the Ingress page behind admin header and
CSRF (M `internal/oauth/consent.go:114-125`, `:413-435`).

Trade-off: today the policy is on a read-only mount so the App cannot
change its own policy (M `config.yaml:29-34`); the store is writable by
the process. The hash binding compensates; ADR 0006:420-422 records the
same weakness for the journal.

Migration (overruled by the owner on 2026-11-29: no migration): `policy.json` converted once at start (M
`internal/policy/policy.go:86-92`), the control label into a rule
"label = airlock", recorded in the audit log, then ignored (precedent
`serve.go:158-159`).

## 5. UX

Server-rendered; pickers show name and id, store the id. Rule list grouped
by effect, enable toggle, no drag. Editor "who / what / except / may do /
effect" with live count. Draft and apply with the difference of the
effective set. Effective view per entity with the deciding rule and
"explain". What-if from the same function the gate calls. Presets: read
everything; control lights and switches; configure helpers; ask for
locks, alarms, garage doors.

## 6. Risks

An area gains a lock: pinned "ask" for lock, alarm_control_panel, cover
garage/door/gate, notice on a new match; Core's default exposure leaves
lock and alarm out (M `components/homeassistant/exposed_entities.py:54-66`).
TOCTOU: writes decided from fresh registry reads, twice (M ADR 0005:57-59;
`gate.go:700-716`). Registry events subscribable (M
`core/homeassistant/auth/permissions/events.py:30-50`,
`entity_registry.py:197-208`); `hacore.Conn` has no subscription (M
`internal/hacore/conn.go:153-159`). Names only as escaped text. Dangling
ids flagged.

## 7. Architecture standard

Core's exposure: one boolean per entity per assistant (M
`exposed_entities.py:370-393`, `:452-482`), no actions, no deny, no
explanation. ha-mcp switches tools, not subjects (documentation only).
Better than before for reach and UX, weaker in the lost read-only mount.
Cut: pure `internal/rules` engine, registry resolver, gate the only
caller, UI calls the same `Evaluate`.

## 8. Superseded and slices

Superseded: ADR 0005 label release (`:57-63`); `policy.go` tiers, kinds,
`ControlLabel`; `catalog.Carrier` (`catalog.go:56-87`); `gate.released`,
`holds`, `label` (`gate.go:532`, `:618`, `:700`); `addon_config` map;
CONCEPT.md §4 profile columns and §5 "one readable file". Kept:
approvals, diff and undo, profiles as applies-to.

| # | Slice | Guard |
| --- | --- | --- |
| 1 | ADR 0007 | — |
| 2 | `internal/rules` engine | owner's example as table test; permutation and added-allow properties |
| 3 | catalogue declares class and subjects | stub tool without them fails |
| 4 | store, audit, minimal editor | no tool touches the store; admin/CSRF; hash mismatch denies all |
| 5 | gate uses rules; migration; own App; selector changes ask | step order; own App refused under allow-all; moving into an allowed area asks |
| 6 | read filtering | denied entity absent from lists and states |
| 7 | effective view, what-if, draft diff, presets | UI and gate agree on a fixture |
| 8 | registry subscription, new-match notices | — |
| 9 | wider R1 catalogue | own ADR |

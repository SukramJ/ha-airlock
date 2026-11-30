# ADR 0008 — configuration that acts: decision brief

Planned by Fable on 2026-11-30 and decided by the owner the same day. No
ADR yet: this brief is the input for writing it. Every Home Assistant fact
below is Fable's read. Before it enters ADR 0008 it is re-read at the pin,
as `CLAUDE.md` requires ("Which model does which work").

## Premise

ADR 0007 is not fully built. Its order of building
(`docs/adr/0007-access-is-decided-by-rules-over-home-assistant-selectors.md:420-421`)
still lists two steps:

- step 7: registry subscription and the notice of a new match;
- step 8: more control tools.

The owner chose to build configuration that acts first. Steps 7 and 8 stay
open in ADR 0007.

## The owner's decisions (2026-11-30, all as recommended)

1. **Next step: configuration that acts.** Scenes come first, then
   scripts, then automations, all in R2. They are decided under a new
   ADR 0008, which re-bases ADR 0006's section "Configuration that acts"
   on ADR 0007's rules. That section still speaks of the release label and
   the policy file, both of which ADR 0007 superseded.
   - Why this is the best architecture: it is the next phase in
     `CONCEPT.md` §10 (R2 before R3) and keeps ADR 0006's order
     (`:331-339`).
   - It also removes ADR 0006's known weakness "commands are declared,
     not enforced" (`:411-418`), because a REST call kind is added anyway.
2. **Dashboards are deferred to their own ADR.** No ADR 0007 selector
   reaches a dashboard, because a dashboard has no entity. A card action
   also runs with the rights of the person viewing the dashboard
   (`frontend/src/panels/lovelace/common/handle-action.ts:180-191`).
3. **A service call inside a script or an automation is allowed by its
   shape.**
   - The service is a literal, and so are its target entities.
   - The service's domain is the domain of every target.
   - Every target is decided for `control` by the client's rules: when the
     call is parked, and again when it is repeated.
   - ADR 0006's fixed list of refused services stays as a second floor.
   - This refuses indirection such as `homeassistant.turn_on`,
     `scene.apply`, `script.turn_on` and `automation.trigger`. It also
     refuses services without a target, such as `notify.*`.
4. **Configuration that acts never names a lock-minimum entity.**
   Lock-minimum entities are locks, alarm panels and garage, door and gate
   covers.
   - The page lists what ha-airlock has written that acts.
   - It flags every item that today's rules would no longer allow, with
     undo.

## Why the content check is the security core

An automation runs without a user, and Core checks entity permissions
only for a call that has a user:

- the automation runs without a user: `components/automation/entity.py:489`;
- the permission check needs one: `helpers/service.py:711-718`.

Every later run of an automation therefore passes around rules, approval
and audit. The closure has three parts:

- a content check before the call is parked;
- the decision repeated when the call is executed;
- decision 4.

Further points from the brief:

- **The Never list.**
  - `shell_command` spawns a shell: `shell_command/services.py:74`.
  - `python_script` executes code: `python_script/helpers.py:223`.
  - Both stay fixed in code, as do `hassio.*` and `backup.*`.
- **Scenes act.** Activating a scene reproduces states, locks included:
  `homeassistant/scene.py:221-234` and `:385-391`;
  `lock/reproduce_state.py` exists.
- **Blueprints.** Blueprint inputs are substituted when the configuration
  is validated, so the difference shown to the owner would not show what
  runs (`blueprint/schemas.py:83-85`, `automation/config.py:210-230`).
  Blueprints stay refused.
- **Triggers need an allow-list.** A webhook trigger opens an HTTP
  endpoint (`webhook/trigger.py:93-94`). ADR 0006 does not restrict
  triggers.
- **Deleting is not in the first cut.** The delete hook removes the
  entity's registry entry (`config/automation.py:29-38`), so an undo
  cannot restore its labels or its area.

## Facts (Core 78677c03648, Fable's read)

| Fact | Where |
| --- | --- |
| Writes go to `POST /api/config/{automation,script,scene}/config/{key}`, administrators only | `components/config/view.py:49`, `:103-104` |
| The frontend is a caller for writes | `frontend/src/data/automation.ts:429`, `scene.ts:164` |
| For scripts, only GET and DELETE were seen | `frontend/src/data/script.ts:320-325` |
| Scene and automation keys are `cv.string`; script keys are `cv.slug` | `config/scene.py:47`, `config/automation.py:45`, `config/script.py:42` |
| A write reloads one automation by id, or the whole scene or script domain | `config/automation.py:24-26`, `config/scene.py:28`, `config/script.py:23` |
| `ACTIONS_MAP` | `helpers/config_validation.py:2192-2214`; ADR 0006 cites `:2125-2147` at an older commit |
| Generic turn service | `homeassistant/services.py:74-100` |
| The App runs with the default Supervisor role | `config.yaml:16-19`; role table at `supervisor/api/middleware/security.py:124-172` |

The frontend and the Supervisor were read at their checked-out heads; the
commits were not noted in the brief.

## Unverified

- That the App's Core user is an administrator: `internal/provision` was
  not read for the brief.
- Whether these REST endpoints count as documented. ADR 0006 `:536-540`
  already records this.
- What a reload of the whole domain does to running scripts.
- Which trigger platforms belong on the allow-list. This needs a Fable
  read of Core's trigger schemas.
- How ha-mcp handles automations.
- Whether deleting a helper today loses labels a rule depends on, in the
  same way as deleting an automation.

## Slice cut (draft; finalised with ADR 0008)

| # | Slice | Guard | Bite line |
| --- | --- | --- | --- |
| 1 | A REST call kind in `hacore`; the gate hands a tool a connection confined to the tool's declared `Endpoints` | Built through the composition root: an undeclared command or path is refused | The confinement check |
| 2 | Scenes: list and get (R0); create and update (R2) | A scene naming a denied or lock-minimum entity is refused before it is parked and again when the call is repeated | The loop that decides each entity |
| 3 | A pure content-check package | One case per `ACTIONS_MAP` key; an unknown key and a step with two keys are refused | The branch that refuses by default |
| 4 | Scripts | A `shell_command` step and a domain mismatch are refused and audited | The Never lookup |
| 5 | Automations: the trigger allow-list and the refusal of blueprints | One end-to-end test per refusal | The trigger check |
| 6 | Page: "what ha-airlock wrote that acts", flagged against today's rules | A written item shows as flagged after a rule is tightened | The flag computation |

Each slice is measured on an object the owner names.

**Next:** ADR 0008. Fable writes the fact note: the open reads above, and
the citations re-read at the pin. Opus writes the ADR in its form. Fable
reads the finished ADR once against its note.

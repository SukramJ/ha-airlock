# ADR 0008 — fact note

Read by Fable on 2026-11-30, for `notes/adr0008-acting-configuration-brief.md`.
Input for whoever writes ADR 0008; not the ADR.

| Tree | Commit read | At its pin |
| --- | --- | --- |
| Core (`../core`, paths relative to `homeassistant/`) | `78677c03648` | yes |
| Frontend (`../frontend`) | `9dd88a2` | yes — the brief left this commit unnoted |
| Supervisor (`../supervisor`) | `9fd4135` | yes — the brief left this commit unnoted |
| ha-mcp | not checked out (`../../GitHub-Ext/ha-mcp` does not exist) | — |
| ha-airlock | `56070af` (branch `docs/adr0008-decided`) | — |

Method: every line below was opened at the commit named. "Confirmed" means
the cited lines hold the construct the sentence names; a false citation
shows as a different construct at those lines, which is what the
"corrected" rows are. Nothing was run and no Home Assistant was touched:
every statement about run-time behaviour is a reading of the source, not a
measurement. **inferred** marks what no single line says.

## Citations of the brief

| Citation (brief) | Verdict | Correction |
| --- | --- | --- |
| ADR 0007 `:420-421` steps 7 and 8 | confirmed | — |
| ADR 0006 `:331-339` order of building | confirmed | — |
| ADR 0006 `:411-418` "commands are declared, not enforced" | corrected | the bullet is `:409-415`; `:416-418` is the next bullet (undo does not ask again) |
| ADR 0006 `:536-540` endpoints not documented | wrong | `:536-540` is the tail of the sidebar-logging item; the endpoints bullet is `:542-546` |
| ADR 0006 `:275` `config_validation.py:2125-2147` (older commit) | confirmed as stale | at the pin `ACTIONS_MAP` is `:2192-2214`; ADR 0006 `:282` `:2152-2162` is now `determine_script_action` `:2219-2229` |
| `frontend/src/panels/lovelace/common/handle-action.ts:180-191` | confirmed | `:191` is `hass.callService(` on the viewer's connection (**inferred**: "with the viewer's rights" follows from the connection, no line states it) |
| `components/automation/entity.py:489` | confirmed | `trigger_context = Context(parent_id=parent_id)`; no `user_id` |
| `helpers/service.py:711-718` | confirmed | — |
| `shell_command/services.py:74` | confirmed | `asyncio.create_subprocess_shell(` |
| `python_script/helpers.py:223` | confirmed | `exec(compiled.code, restricted_globals)` |
| `homeassistant/scene.py:221-234`, `:385-391` | corrected (path) | the file is `components/homeassistant/scene.py`; `apply_service` is `:221-235`, `async_activate` `:385-392` |
| `lock/reproduce_state.py` exists | confirmed | lock / unlock / open at `:51-57` |
| `blueprint/schemas.py:83-85` | corrected | those lines are only the predicate `is_blueprint_instance_config`; the substitution is `automation/config.py:210-230` (`async_substitute()` at `:230`) |
| `automation/config.py:210-230` | confirmed | — |
| `webhook/trigger.py:93-94` | corrected | `:93-94` read `local_only` (default `True`) and the allowed methods; the endpoint is registered at `:101-109` (`async_register`) |
| `config/automation.py:29-38` delete hook | confirmed | but see B5: the conclusion drawn from it is wrong |
| `components/config/view.py:49`, `:103-104` | confirmed | `get` `:90` and `delete` `:147` carry `@require_admin` too |
| `frontend/src/data/automation.ts:429`, `scene.ts:164` | confirmed | — |
| `frontend/src/data/script.ts:320-325` "only GET and DELETE were seen" | corrected | the lines are right, the sentence is not: the script POST is `frontend/src/panels/config/script/ha-script-editor.ts:953` |
| `config/scene.py:47`, `config/automation.py:45`, `config/script.py:42` | confirmed | — |
| `config/automation.py:24-26`, `config/scene.py:28`, `config/script.py:23` | confirmed | — |
| `helpers/config_validation.py:2192-2214` | confirmed | — |
| `homeassistant/services.py:74-100` | corrected (path, range) | `components/homeassistant/services.py`; the handler is `:74-137`, the per-domain call that makes it generic is `:117-125` |
| `config.yaml:16-19` | confirmed | no `hassio_role` key in the file; the default comes from `supervisor/apps/validate.py:524` (`default=ROLE_DEFAULT`) |
| `supervisor/api/middleware/security.py:124-172` | confirmed | — |
| `CONCEPT.md` §10 R2 before R3 | confirmed | `CONCEPT.md:402-412` |

## B1 — the App's Core user is an administrator

**Verdict: yes; the user is created in `system-admin`, and the configuration view requires an administrator.**

- `internal/provision/provision.go:39` `adminGroup = "system-admin"`; `:180`
  sends `group_ids: [adminGroup]`, `local_only: true` with
  `config/auth/create` (`:186`).
- Core takes `group_ids` and passes them to `async_create_user`:
  `components/config/auth.py:84-102`@78677c03648.
- `auth/const.py:9` `GROUP_ID_ADMIN = "system-admin"`; `auth/models.py:92-96`
  `is_admin` is owner, or active and in that group.
- `components/config/view.py:90`, `:103`, `:147`: `@require_admin` on get,
  post, delete; the decorator refuses with `Unauthorized` when
  `not user.is_admin` (`components/http/decorators.py:77-78`).
- inferred: because the user is an administrator, Core's entity permission
  check (`helpers/service.py:716-718`) never applies to ha-airlock's own
  calls either. ha-airlock's rules are the only check on that path.

## B2 — are the configuration endpoints documented API

**Verdict: not performable from these trees; what they show is an interface with two callers and no stated contract.**

- Registered by the `config` integration: `components/config/view.py:49`
  (`/api/config/{component}/{config_type}/{config_key}`), instances at
  `config/automation.py:40-49`, `config/scene.py:42-51`,
  `config/script.py:37-46`.
- Callers: frontend `src/data/automation.ts:409-429`, `src/data/scene.ts:158-167`,
  `src/data/script.ts:320-325`, `src/panels/config/script/ha-script-editor.ts:953`
  @9dd88a2; Core's tests `tests/components/config/test_automation.py`,
  `test_scene.py`, `test_script.py` (existence checked, not read).
- Missing to settle "documented": the developer documentation
  (home-assistant/developers.home-assistant) at a commit. It is not on this
  machine.
- ADR 0006 `:542-546` already records the endpoints as undocumented and
  names itself the ADR `CLAUDE.md` asks for. Nothing read here contradicts it.
- Fact relevant to the write: the view validates the posted body but
  stores the body as posted, not the validated result
  (`view.py:119-125`, `:136`).

## B3 — what a reload of the whole domain does

**Verdict: a script reload stops and re-creates only the scripts whose configuration changed; a scene reload removes and re-adds every scene entity of the platform.**

- Script: the hook calls `script.reload` without data (`config/script.py:23`);
  the service is `components/script/services.py:24-29`
  (`async_prepare_reload(skip_reset=True)`, then `async_process_config`).
- `components/script/util.py:97-100`: a script matches when unique id and
  raw configuration are equal; `:135-137`, `:149` remove only the
  non-matching ones; `:152-158` create only the changed or new ones.
- Removal stops runs: `components/script/entity.py:470-473`
  (`async_will_remove_from_hass` removes the service `script.<key>` and
  calls `script.async_unload()`); `helpers/script.py:2280-2290` sets the
  unloaded flag and awaits `async_stop()`.
- inferred: a write to script A does not interrupt a running script B; a
  write to A stops A's running instances.
- Scene: the hook calls `scene.reload` (`config/scene.py:28`);
  `components/homeassistant/scene.py:186-215` re-reads the YAML, calls
  `platform.async_reset()` (`:206`) and re-adds all scenes (`:209-213`).
  `scene.reload` is an admin service (`:219`); the hook's call carries no
  user.
- inferred: a scene has no run in progress to interrupt (`async_activate`
  awaits `async_reproduce_state`, `:385-392`); what a reset does to a
  reproduce call in flight was not read (see Unverified).
- Automation: reload by id only (`config/automation.py:24-26`).

## B4 — triggers, conditions, templates and targets

**Verdict: the trigger platform is an open set (any integration with a `trigger` module); the allow-list must be closed and by exact key. `target`, `data` and the service name can all be templates, so "literals" has to be enforced by the content check, not assumed.**

Facts — resolution:

- `helpers/trigger/__init__.py:477-501`: the key is split on `.`; the first
  part is an integration domain, loaded with `async_get_platform("trigger")`.
  Aliases for keys without a sub-type: `device`→`device_automation`,
  `event`, `numeric_state`, `state`, `time_pattern`, `time`→`homeassistant`
  (`:164-171`).
- 62 integrations ship `components/*/trigger.py` at the pin. Old style
  (`async_attach_trigger`): conversation, device_automation, geo_location,
  homeassistant, lg_netcast, litejet, mqtt, persistent_notification,
  samsungtv, tag, template, webhook. All others are new style
  (`async_get_triggers`, keys `domain.sub`), e.g. `light.turned_on`
  (`components/light/trigger.py:51-56`); `sun`, `zone`, `calendar` keep the
  old key under `"_"` (`sun/trigger.py:610-611`, `zone/trigger.py:339-340`,
  `calendar/trigger.py:534-535`).
- Every trigger may carry `variables` and a templated `enabled`
  (`helpers/config_validation.py:1958-1967`); a list item may be a
  `triggers:` sub-list (`:1984-2002`). `wait_for_trigger` inside actions
  uses the same `TRIGGER_SCHEMA` (`:2085`).
- New-style entity triggers take a `target` of `TARGET_FIELDS`
  (`helpers/trigger/models.py:22-23`): entity, device, area, floor, label
  and `exclude` (`config_validation.py:1356-1371`).

Facts — per class:

| Platform | What it opens or reaches | Lines @78677c03648 |
| --- | --- | --- |
| `webhook` | an HTTP endpoint without authentication (`requires_auth = False`); `local_only` defaults to `True` and is settable per trigger | `webhook/trigger.py:93`, `:101-109`; `webhook/__init__.py:205-220`, `:245-247` |
| `event` | a bus listener on any event type (templated), filtered by data and context; only `state_reported` is refused. Firing over the API needs an administrator | `homeassistant/triggers/event.py:50-53`, `:57-70`, `:263`; `api/__init__.py:337-341`; `websocket_api/commands.py:1408-1414` |
| `template` | a tracked template; rendering takes no user | `template/trigger.py:32-34`, `:153-155`; `helpers/template/__init__.py:505-513` |
| `mqtt` | a subscription to a (templated) topic on the broker | `mqtt/trigger.py:43-46`, `:113` |
| `conversation` | sentences registered with the conversation agent | `conversation/trigger.py:77-80`, `:163` |
| `tag` | a listener on `tag_scanned` | `tag/trigger.py:13`, `:72` |
| `device` | dispatch into the integration's device trigger | alias `helpers/trigger/__init__.py:165`; `device_automation/trigger.py:19` |
| `homeassistant` | `start` / `shutdown` only | `homeassistant/triggers/homeassistant.py:16-19` |
| `state`, `numeric_state`, `time`, `time_pattern` | dispatcher into `homeassistant/triggers/<name>.py`; `time` accepts an entity for `at` | `homeassistant/trigger.py:33-51`; `triggers/time.py:49`, `:80-83` |
| `persistent_notification`, `geo_location`, `litejet`, `lg_netcast`, `samsungtv`, `webostv`, `knx`, `zwave_js` | integration-specific; not read | schema lines `persistent_notification/trigger.py:22`, `geo_location/trigger.py:33`, `litejet/trigger.py:23` |

- inferred: an `event` trigger also fires on events an integration emits
  from device input (button presses and the like); nobody needs API rights
  for those. No line read here enumerates them.
- inferred: a trigger, a condition or a template reads the state of any
  entity, whatever the client's rules say about reading it; combined with
  an action on an entity the client may read, that is a read channel
  around ADR 0007's filtered reads. ADR 0006 `:404-406` names the same for
  notifications.

Facts — templates and targets in a service call (`helpers/service.py:260-360`):

- The service name may be a template (`config_validation.py:1592-1597`;
  rendered at `service.py:280-283`).
- `target` may be one template for the whole block
  (`config_validation.py:1605-1608`; `service.py:299-300`), or a dict whose
  values are templates (`:302`).
- `target.entity_id` accepts entity registry ids as well as entity ids
  (`config_validation.py:1409`; resolved at `service.py:306-310`), and
  `all` / `none` (`service.py:307`).
- `data` / `data_template` may be one template for the whole dict
  (`config_validation.py:1598-1603`; `service.py:335-341`).
- Top-level `entity_id` overrides `target.entity_id` (`service.py:349-353`).
- The target is merged into the service data before the handler runs
  (`core.py:2995-2996`), and an entity service reads its target from the
  service data (`service.py:721`). inferred: `entity_id`, `device_id`,
  `area_id`, `floor_id` or `label_id` written into `data` is a target; a
  check that reads only `target` and `entity_id` misses it.
- Rendering takes variables only, no context and no user
  (`helpers/template/__init__.py:505-513`; `service.py:282`, `:300`, `:335`).

**Recommendation** (not a fact; the decision is the owner's):

- Allow, with literal entity ids only and no `variables`: `state`,
  `numeric_state`, `time`, `time_pattern`, `sun` (old key), `zone` (old
  key), `homeassistant`. They open nothing and their entities can be
  decided by the rules.
- Refuse: `webhook` (unauthenticated endpoint), `event` (any bus event),
  `mqtt` (broker input), `conversation` and `tag` (input from whoever
  speaks or scans), `device` (integration code, no entity to decide),
  `persistent_notification`, `geo_location`, every integration-specific
  platform, and every key the check does not know.
- Decide separately: `template` (reads everything; ADR 0006 `:296-297`
  already lets conditions and data hold templates), `calendar`, and the
  new-style `domain.sub` keys (their `target` takes areas and labels, and
  the set grows with each Core release).
- In a service call: refuse a templated service name, a templated or
  non-entity `target`, a registry id, `all`/`none`, a whole-`data`
  template, and any target key inside `data`.

## B5 — deleting a helper and the labels a rule depends on

**Verdict: the delete removes the registry entry, but Core keeps it as a deleted entry and gives labels, area and entity id back when the same unique id is created again — for helpers and for automations alike. The brief's "an undo cannot restore its labels or its area" does not hold at the pin.**

- Helper delete: `helpers/collection.py:356-364` (`async_delete_item`) →
  `:479-490` (`_remove_entity` → `ent_reg.async_remove`).
- `helpers/entity_registry.py:1826-1862`: `async_remove` stores a
  `DeletedRegistryEntry` under `(domain, platform, unique_id)` with
  `labels`, `area_id`, `entity_id`, `name`, `icon`, `aliases`,
  `categories`, `options`, `hidden_by`, `disabled_by`.
- `:1689-1712`: creating an entity with the same key takes those values
  back, including the entity id if it is free (`:1701-1702`).
- Kept 30 days for entries without a config entry: `:1840`
  (`orphaned_timestamp`), `:97` (`ORPHANED_ENTITY_KEEP_SECONDS`), `:2768`.
- Helper item id on create: slug of the name, with a counter if taken
  (`helpers/collection.py:96-102`, `:312`; `input_boolean/__init__.py:79-81`).
- This repo: `internal/catalog/helpers.go:847-866` records only the item's
  fields as the state before; the delete's `Revert` (`:958-976`) creates
  the helper again and states "the entity it gets is Home Assistant's
  choice". It writes no labels and no area.
- inferred: undo of a helper delete gets its labels and area back when the
  new item id equals the old one — that is, when the helper's name still
  slugs to its original id. A helper renamed after creation gets a new id
  on undo and comes back without labels. For an automation or a scene the
  key is the configuration id, which an undo can post unchanged
  (`config/automation.py:31-33`, `config/scene.py:33-35`), so the entry
  comes back. None of this is measured; ADR 0006 `:549-552` lists it as
  unmeasured.

## B6 — `ACTIONS_MAP` at the pin

**Verdict: 21 keys, 16 action kinds; four kinds act outside a service call the check can read (`event`, `device_id`, `scene`, and `wait_for_trigger` through its triggers).**

`helpers/config_validation.py:2192-2214`; schemas `:2232-2249`; handlers in `helpers/script.py`.

| Key(s) | Kind | Acts? | Lines |
| --- | --- | --- | --- |
| `action`, `service`, `service_template` | call_service | calls a service; see B4 for what may be templated. `service` is renamed to `action` (`:1576-1582`) | schema `:1587-1615`; `script.py:1292-1343` |
| `event` | event | fires any event type on the bus with templated data; an event trigger elsewhere may listen | `:1558-1567`; `script.py:1352-1372` |
| `device_id` | device | hands the step to the integration's device action; schema allows extra keys | `:2030-2039`; `script.py:1345-1350` |
| `scene` | scene | calls `scene.turn_on` on the named scene | `:2041-2043`; `script.py:1374-1384` |
| `delay` | delay | no | `:2014` |
| `wait_template` | wait_template | no; reads through a template | `:2021` |
| `wait_for_trigger` | wait_for_trigger | attaches triggers (B4's allow-list applies) | `:2082-2089`; `script.py:1516` |
| `condition`, `and`, `or`, `not` | condition | no; reads | `:2195-2198` |
| `variables` | variables | no; templates, feeds later steps | `:2100-2105`; `script.py:1283-1288` |
| `stop` | stop | no; may return a response variable | `:2124-2134` |
| `set_conversation_response` | set_conversation_response | no call; renders a template into the conversation reply | `:2107-2114`; `script.py:1622-1632` |
| `choose` | choose | nests: `choose[].sequence`, `default` | `:2065-2080` |
| `if` | if | nests: `then`, `else` | `:2091-2098` |
| `repeat` | repeat | nests: `repeat.sequence`; `for_each` may be a template | `:2045-2063` |
| `parallel` | parallel | nests: each branch is a sequence or a list of shorthand actions | `:2159-2171` |
| `sequence` | sequence | nests: `sequence` | `:2136-2143` |

- A step with several keys is resolved by the map's order (`:2219-2229`).
- Every step may carry a templated `enabled` (`:1551-1556`).
- Core marks `automation.trigger` and every `python_script.*` / `script.*`
  call as "running script" (`script.py:1320-1322`).

## B7 — scenes

**Verdict: a scene's configuration is `id`, `name`, `icon`, `entities` and a free `metadata` dict; `entities` holds a state and arbitrary attributes per entity. 25 domains reproduce state; two of them reach other entities.**

- The view validates with `components/scene/__init__.py:54-63`, which wraps
  the body as `{platform: homeassistant, states: body}` (`:30-35`) and
  applies `components/homeassistant/scene.py:91-110`: `id` (`:99`), `name`
  required (`:100`), `icon` (`:101`), `entities` required (`:102`),
  `metadata: dict` (`:103`).
- `_convert_states` (`:44-68`): each key must be an entity id; the value is
  a state or a dict whose `state` is taken out and whose other keys become
  attributes.
- Activation: `:385-392` → `helpers/state.py:27-68`: states are grouped by
  domain; a domain without a `reproduce_state` platform logs a warning and
  does nothing (`:52-58`).
- Domains with `reproduce_state.py` at the pin (25): alarm_control_panel,
  alert, automation, climate, counter, cover, fan, group, humidifier,
  input_boolean, input_datetime, input_number, input_select, input_text,
  light, lock, media_player, number, remote, select, switch, text, timer,
  vacuum, water_heater.
- `group/reproduce_state.py:20-35`: a `group.*` entity in a scene is
  replaced by its members, and the state is reproduced on them.
- `automation/reproduce_state.py:49-53`: a scene can turn an automation on
  or off.
- Lock-minimum domains: `lock/reproduce_state.py:51-57` (lock, unlock,
  open), `alarm_control_panel/reproduce_state.py:52-66` (arm, disarm,
  trigger), `cover/reproduce_state.py:213`.
- inferred: a scene check that decides each named entity misses the
  members of a named `group.*`; and `valve`, `siren`, `button`, `script`,
  `scene` in a scene do nothing at the pin (no platform file).
- A scene's state attributes list its entities (`:377-379`).

## B8 — runs without a user

**Verdict: every automation run is without a user, also when a user triggers it; a script keeps the caller's context, so the bypass reaches a script exactly when an automation (or anything without a user) starts it.**

- `components/automation/entity.py:488-489`: a new
  `Context(parent_id=parent_id)`; `core.py:1355` `user_id` defaults to
  `None`. `automation.trigger` passes the caller's context into the same
  function (`components/automation/services.py:30-40`), so the user is
  dropped there too.
- `helpers/service.py:711-718`: the entity permission check runs only when
  `call.context.user_id` is set and the user is not an administrator.
- Script: `components/script/services.py:32-40` passes `service.context`;
  `components/script/entity.py:388-416` runs with it; each step calls with
  `context=self._context` (`helpers/script.py:1330`, `:1349`, `:1371`,
  `:1383`).
- `components/homeassistant/services.py:117-125` and
  `components/homeassistant/scene.py:230-235`, `:387-391` pass the context on.
- inferred: Core's permission check protects a script only against a
  non-administrator who starts it directly. Started by an automation, by
  an administrator or by ha-airlock's own user (B1), nothing in Core checks
  the entities.

## Points that touch the owner's decisions (not decided here)

- **Decision 3, "refused by its shape".** The shape (literal service, literal
  targets, service domain = target domain) does not refuse
  `script.turn_on` on `script.x`, `automation.trigger` / `automation.turn_on`
  on `automation.x`, `scene.turn_on` on `scene.x`, or a service on a
  `group.*` / group-platform entity: in each the domains are equal. It does
  refuse `homeassistant.turn_on` (domains differ), `scene.apply`,
  `notify.*` and `script.<key>` (no target). The brief lists
  `script.turn_on` and `automation.trigger` as refused by the shape; at the
  pin they need their own rule.
- **Decision 3, "targets are literals".** See B4: target keys inside `data`,
  whole-block templates, registry ids, `all`.
- **Decision 4 and scenes.** A `group.*` in a scene reaches its members
  (B7); a lock inside a group is not named by the scene.
- **"Deleting is not in the first cut".** Its stated reason does not hold
  at the pin (B5).
- **Trigger allow-list.** Triggers, conditions and templates read around
  the rules' read decision (B4, inferred).

## Unverified

- **How ha-mcp handles automations** — not performable: the tree is not on
  this machine (`../../GitHub-Ext/ha-mcp` missing). Needed: the checkout
  and its commit.
- **Whether the endpoints are documented** — needs the developer
  documentation's source at a commit (B2).
- **That labels and area come back after delete and re-create** — read, not
  measured. Needed: a delete and undo on an object the owner names, for a
  helper with unchanged name, a renamed helper, and a scene.
- **What `platform.async_reset()` does to a scene activation in flight** —
  `helpers/entity_platform.py` was not read.
- **`probatio`'s default for unknown keys** — that the inner scene schema
  (`scene.py:97-105`) refuses keys beyond the five is assumed from the
  absence of `extra=`; the library's default was not read.
- **The state, numeric_state, sun, zone and calendar trigger schemas in
  full** — whether their entity fields accept registry ids or templates
  (`homeassistant/triggers/state.py`, `numeric_state.py:81`). Needed before
  the allow-list is written as code.
- **Device triggers and device actions** — what an integration's
  `device_trigger` / `device_action` may do was not read; it is per
  integration.
- **Which events integrations fire from device input** — no enumeration
  exists in one place.
- **Conditions** — `CONDITION_SCHEMA` (`config_validation.py:1903`) and the
  new-style condition platforms were not read; that a condition only reads
  is ADR 0006's statement (`:296-297`), not re-read here.
- **`async_validate_config_item`** for automations and scripts
  (`automation/config.py`, `script/config.py`) beyond the blueprint branch:
  still unread, as ADR 0006 `:547-548` says.
- **Group-platform entities** (a light group, a cover group) forwarding a
  service to their members — not read; it concerns the existing R1 tools
  as much as ADR 0008.
- **Core's tests for the configuration views** — their existence was
  checked, their content not.

# ADR 0017 — dashboards: fact note

Read by Fable on 2026-12-06. Input for whoever writes ADR 0017 (dashboards
in R2); not the ADR, and no recommendation beyond the last section.

| Tree | Commit read | At its pin |
| --- | --- | --- |
| Core (`../core`, paths relative to `homeassistant/`) | `7cabde12812` | yes |
| Frontend (`../frontend`, paths relative to `src/`) | `eb666715ed2` | yes |
| Supervisor, ha-mcp | not read | — |
| ha-airlock | `a8789ce` (`main`) | — |

Method: every line below was opened at the commit named. A false citation
would show as a different construct at those lines. Nothing was run and no
Home Assistant was touched: every statement about run-time behaviour is a
reading of the source, not a measurement. **inferred** marks what no
single line says. What was looked for and not found is under
[Unverified](#unverified), in those words.

Context in this repo: ADR 0008 decision 2 and `:439` (dashboards get their
own ADR; a card's action runs on the viewer's connection); ADR 0006
`:65-66`, `:209-210`, `:317-323` (content replaced whole, no resource
tool, no create/delete of a dashboard); `CONCEPT.md:76` (the Never row).

## 1 — The commands

Two different objects: the **dashboard** (the panel: `url_path`, title,
icon, `require_admin`, `show_in_sidebar`) and its **config** (views,
cards). They are stored and written separately.

### Dashboards (`lovelace/dashboards/*`)

- Registered through the generic collection WebSocket with prefix
  `lovelace/dashboards`, model `dashboard`
  (`components/lovelace/__init__.py:250-256`). `admin_only` is not passed.
- `…/create`, `…/update`, `…/delete` are wrapped in `require_admin`
  (`helpers/collection.py:609-621`, `:632-645`, `:647-659`); `…/list` and
  `…/subscribe` are not unless `admin_only` (`:596-598`, `:600-607`,
  `:623-630`).
- Create schema (`components/lovelace/const.py:72-77`, `:88-96`):
  required `title`, `url_path`; optional `require_admin` (default
  `False`), `icon`, `show_in_sidebar` (default `True`), `mode` (only
  `"storage"`), `allow_single_word`.
- Create refuses a `url_path` without a hyphen unless `allow_single_word`
  (`components/lovelace/dashboard.py:291-294`) and one that is already a
  panel (`:296-301`). The item id is suggested from `url_path` (`:305-309`).
- Update schema (`const.py:80-85`, `:98`): `require_admin`, `icon` (or
  `None`), `title`, `show_in_sidebar`; **no `url_path`**. Keyed by
  `dashboard_id` (`helpers/collection.py:642`). Merged into the item
  (`dashboard.py:312-320`): update is a patch.
- `…/list` is overridden and returns every dashboard that has a `config`,
  YAML ones included (`dashboard.py:326-342`); the default storage entry
  `dashboards[None]` has `config = None` (`dashboard.py:50-53`,
  `__init__.py:128`, `:177`) and is not listed.
- **Deleting a dashboard deletes its config**: on `CHANGE_REMOVED` the
  panel is removed and `async_delete()` of the config store is awaited
  (`__init__.py:193-195`).
- Frontend callers: `data/lovelace/dashboard.ts:42-47` (list), `:49-56`
  (create, values spread), `:58-67` (update, `dashboard_id`), `:69-73`
  (delete, `dashboard_id`).

### Config (`lovelace/config`, `…/save`, `…/delete`)

- `lovelace/config`: optional `force` (default `False`), optional
  `url_path` (`None` or string); **no `require_admin`**
  (`components/lovelace/websocket.py:130-146`).
- `lovelace/config/save`: `require_admin`; `config` is `Any(str, dict)`,
  optional `url_path` (`websocket.py:149-166`). **No content validation**
  beyond "string or dict" (`:153`).
- `lovelace/config/delete`: `require_admin`; optional `url_path`
  (`websocket.py:169-185`).
- `url_path` absent or `None` selects the dashboard `"lovelace"` if one
  exists, else `dashboards[None]`; an unknown path answers
  `config_not_found` (`websocket.py:44-60`).
- **Save replaces the whole config**: `self._data["config"] = config`
  (`dashboard.py:156`), then the event, then the store write
  (`:158-159`). No merge, no patch.
- **No optimistic concurrency**: the save schema carries `type`, `config`,
  `url_path` and nothing else (`websocket.py:150-155`); `async_save` reads
  no version or hash (`dashboard.py:146-159`). The frontend sends none
  (`data/lovelace/config/types.ts:45-54`).
- Config delete removes the store file and fires the event
  (`dashboard.py:161-170`); a later read raises `ConfigNotFound`
  (`:131-133`) → `config_not_found` (`websocket.py:65-66`). The frontend
  treats that as "generate the default" (`panels/lovelace/ha-panel-lovelace.ts:355`).
- The frontend's own "delete config" does not call `lovelace/config/delete`:
  it saves a generated default (`ha-panel-lovelace.ts:479-496`).
- Storage: `.storage/lovelace.<id>` per dashboard, `.storage/lovelace`
  for the default (`dashboard.py:34-35`, `:96-107`); the dashboards list
  is `.storage/lovelace_dashboards` (`:37`, `:282-284`).
- Recovery mode: load raises `ConfigNotFound`, save and delete raise
  (`dashboard.py:128-129`, `:149-150`, `:164-165`).
- Frontend callers: `data/lovelace/config/types.ts:34-43` (fetch:
  `url_path`, `force`), `:45-54` (save: `url_path`, `config`), `:56-63`
  (delete: `url_path`).

### Storage against YAML mode

- A YAML dashboard is declared in `configuration.yaml` under
  `lovelace: dashboards:` with `mode: yaml` and `filename`
  (`__init__.py:77-83`, `:97-100`) and built as `LovelaceYAML`
  (`:227-230`).
- **A save or delete on a YAML dashboard is refused**: `LovelaceYAML`
  overrides neither, the base raises `HomeAssistantError("Not supported")`
  (`dashboard.py:73-79`, `:187-263`), answered as code `error`
  (`websocket.py:67-68`).
- A YAML dashboard is not in the storage collection (`__init__.py:227-241`),
  so `lovelace/dashboards/update|delete` cannot address it (**inferred**
  from the collection being loaded only from `lovelace_dashboards`;
  the not-found answer is at `helpers/collection.py:737-775`).
- The mode is in the list item (`mode`: `data/lovelace/dashboard.ts:15-22`)
  and in the panel's config (`__init__.py:286`).
- **A YAML dashboard is loaded with `!secret` resolved**:
  `load_yaml_dict(self.path, Secrets(...))` (`dashboard.py:254-257`), and
  `lovelace/config` returns the result (`:226-230`).
- **Reading a YAML dashboard can fire the update event**: with `force`,
  or when the file is newer than the cache, `is_updated` is true once a
  cache exists and `_config_updated()` runs (`dashboard.py:232-241`,
  `:246-252`).

## 2 — Events

- One event: `lovelace_updated`, data `{"url_path": <path or None>}`
  (`dashboard.py:85-88`; `const.py:290`). **Nothing else in the payload**:
  no mode, no user, no hash, no content. The frontend's type declares a
  `mode` field (`data/lovelace.ts:46-52`) that Core does not send.
- Fired on storage save (`dashboard.py:158`, **before** the store write at
  `:159`), on storage delete (`:170`), and on a YAML reload (`:239-240`).
- It is on the subscribe allow-list: any authenticated user may subscribe
  (`auth/permissions/events.py:30`, `:37`;
  `components/websocket_api/commands.py:206-212`).
- The frontend refetches on it, filtered by `url_path`
  (`data/lovelace.ts:54-63`; `ha-panel-lovelace.ts:246`).
- Dashboards (the panel objects) change through the collection:
  `lovelace/dashboards/subscribe` sends `change_type`, `dashboard_id`,
  `item` (`helpers/collection.py:693-705`).
- Usable for external-change detection as a **trigger only**: it says
  which dashboard, not what or who; ha-airlock's own save fires the same
  event; the content must be read back with `lovelace/config`.

## 3 — Resources

- **A resource is code the browser of every viewer runs.** The frontend
  appends a `<script>` (or `<script type="module">`, or a stylesheet
  `<link>`) with the resource's URL to the document
  (`common/dom/load_resource.ts:4-36`;
  `panels/lovelace/common/load-resources.ts:26-49`). No sandbox, no
  origin restriction: the URL is resolved against the instance URL and
  any absolute URL is taken (`load-resources.ts:13-16`). The script runs
  in the frontend's page (**inferred**: same document, so with the
  viewer's session and connection).
- Loaded once per page load, for every dashboard, not per dashboard
  (`ha-panel-lovelace.ts:323-329`; preloaded at boot,
  `entrypoints/core.ts:208-210`).
- Types accepted: `js`, `css`, `module`, `html` (`const.py:37-49`); the
  frontend loads `css`, `js`, `module` and warns on anything else
  (`load-resources.ts:26-54`).
- Storage mode (`resource_mode`, default): `lovelace/resources/create`
  (required `res_type`, `url`), `…/update` (`resource_id`), `…/delete`
  are admin-only through the collection (`__init__.py:155-163`;
  `const.py:46-54`; `helpers/collection.py:609-659`). The list
  (`lovelace/resources`, `…/list`) is open to every user
  (`resources.py:160-184`; `websocket.py:92-113`).
- YAML resource mode: only the list commands are registered
  (`__init__.py:131-146`); resources come from `configuration.yaml`
  (`:101`, `:122`) and are re-read by the admin service
  `lovelace.reload_resources` (`services.py:23-50`, `:53-61`).
- Safe mode returns no resources (`websocket.py:105-107`).
- Frontend callers: `data/lovelace/resource.ts:19-22` (list:
  `lovelace/resources`), `:24-31` (create: `res_type`, `url`), `:33-42`
  (update: `resource_id`), `:44-48` (delete: `resource_id`).
- **A config save can become a resource write.** On the first load of the
  resource collection in a run, when `.storage/lovelace_resources` does
  not exist, Core imports the key `resources` from the **default**
  dashboard's config, stores it as resources and saves the config without
  it (`resources.py:97-130`; first load at `websocket.py:109-111`,
  `resources.py:67-71`). The default is `LovelaceStorage(hass, None)`
  (`__init__.py:128`, `:155`), the object a save with `url_path` absent
  or `None` reaches when no dashboard `"lovelace"` exists
  (`websocket.py:49-52`). An empty load writes no file
  (`helpers/collection.py:264-267`), so an instance that never had a
  resource stays in that state. At start, a default store with content is
  migrated to the dashboard `"lovelace"` (`__init__.py:244-245`,
  `:330-374`), which closes the path across a restart; within one run,
  before the first resource list, it is open (**inferred** from these
  lines together; not run).
- The frontend's raw editor only warns about a `resources` key
  (`panels/lovelace/hui-editor.ts:289-295`); the type calls it legacy
  (`data/lovelace/config/types.ts:21-23`).

## 4 — What makes the viewer's browser act

All of the below runs in the viewer's page. A service call goes out on
the viewer's connection: `hass.callService` wraps `callService(conn, …)`
(`state/connection-mixin.ts:113`, `:132-133`). "With the viewer's rights"
is **inferred** from the connection; no line states it.

### Action keys (`tap_action`, `hold_action`, `double_tap_action`)

- Dispatch: `panels/lovelace/common/handle-action.ts:42-48`. **With no
  action configured the default is `more-info`** (`:50-54`).
- Types (`data/lovelace/config/action.ts:65-73`):
  - `call-service` / `perform-action`: `hass.callService(domain, service,
    data ?? service_data, target)` (`handle-action.ts:180-199`); config
    keys `perform_action`, legacy `service`, `target`, `data`, legacy
    `service_data` (`action.ts:7-16`). Any service, any data.
  - `toggle`: `<domain>.toggle` on the card's `entity`, else turn on/off
    (`handle-action.ts:166-178`; `common/entity/toggle-entity.ts:6-18`).
  - `more-info`: opens the dialog for `action.entity`, else the card's
    `entity`, `camera_image`, `image_entity` (`handle-action.ts:109-126`).
    The dialog itself controls the entity, e.g. a lock
    (`dialogs/more-info/controls/more-info-lock.ts:66`, `:88`, `:99`).
  - `navigate`: in-app navigation to `navigation_path`
    (`handle-action.ts:127-154`).
  - `url`: `window.open(sanitizeUrl(url_path))` (`:155-165`).
  - `assist`: opens the voice dialog, `pipeline_id`, `start_listening`
    (`:200-206`).
  - `fire-dom-event`: fires `ll-custom` with the whole action config
    (`:207-209`); consumers are custom code and
    `panels/home/ha-panel-home.ts:345`.
  - `none` (`action.ts:40-42`).
- `confirmation` is a dialog in the browser, skipped for user ids under
  `exemptions`, with text from the config (`handle-action.ts:56-106`;
  `action.ts:53-63`). It is the config's own, not a control.
- Further keys of the same shape exist per card, e.g. the tile card's
  `icon_tap_action`, `icon_double_tap_action`
  (`panels/lovelace/cards/hui-tile-card.ts:162`, `:324`).

### Cards and rows that act without an action key

- Button card: default `tap_action` is `toggle` for a toggle domain, else
  `more-info`; default `hold_action` `more-info`
  (`panels/lovelace/cards/hui-button-card.ts:71-74`, `:166-171`).
- Entities card: the row type follows the entity's **domain** —
  `toggle` for `automation`, `input_boolean`, `light`, `remote`, `siren`,
  `switch`, `vacuum` and others; `lock`, `scene`, `script`, `button`,
  `input-button` rows
  (`panels/lovelace/create-element/create-row-element.ts:64-98`). The
  toggle row renders `ha-entity-toggle`
  (`entity-rows/hui-toggle-entity-row.ts:86`), which calls the service
  (`components/entity/ha-entity-toggle.ts:135-152`). Lock row:
  `entity-rows/hui-lock-entity-row.ts:64`, `:86-103`. Scene row:
  `hui-scene-entity-row.ts:96`. Script row: `hui-script-entity-row.ts:140-141`.
- Entities card header toggle switches **all** listed entities; on by
  default rule at `cards/hui-entities-card.ts:37-51`, element `:239-245`,
  call `components/hui-entities-toggle.ts:74-81`.
- Special rows: `call-service` and `button` rows build a `tap_action`
  (`special-rows/hui-call-service-row.ts:23-25`,
  `hui-button-row.ts:70`, `:142`); `weblink` is an `href`
  (`hui-weblink-row.ts:36`).
- Tile card and others take `features`; 30 feature files call
  `callService` directly,
  e.g. toggle (`card-features/hui-toggle-card-feature.ts:125-134`), lock
  commands (`hui-lock-commands-card-feature.ts:92`), button
  (`hui-button-card-feature.ts:106`).
- Alarm panel card: `callAlarmAction` (`cards/hui-alarm-panel-card.ts:396-397`
  → `data/alarm_control_panel.ts:42-53`). Thermostat card: the climate /
  water-heater temperature control (`cards/hui-thermostat-card.ts:195-203`).
  Light card: `light.turn_on` (`cards/hui-light-card.ts:277`). Toggle
  group card: `cards/hui-toggle-group-card.ts:137`.
- Picture elements: `service-button` element with `service` and `data`
  (`elements/hui-service-button-element.ts:59-76`).
- Badges and heading badges handle actions too
  (`badges/hui-entity-badge.ts:233`, `:262`;
  `heading-badges/hui-button-heading-badge.ts:63`, `:83`).
- The built-in card types are a closed set: 13 always loaded and the lazy
  map (`create-element/create-card-element.ts:20-34`, `:36-116`); an
  unknown type throws (`create-element-base.ts:315`).

### `custom:` cards and strategies

- A type starting `custom:` (`data/lovelace_custom_cards.ts:67`, `:98-101`)
  is created as the custom element of that name
  (`create-element/create-element-base.ts:228-229`, `:282-285`,
  `:326-350`). The element is defined by a resource (§3) or other loaded
  code; the frontend waits 2 s for it (`:39`, `:340-344`). **The config
  it receives is opaque to the frontend**: what it reads, calls or names
  is the custom code's.
- `strategy:` at dashboard, view or section level replaces config by
  generated config **at view time, in the browser**: built-in types are a
  closed map (`strategies/get-strategy.ts:41-82`), `custom:` names a
  custom element (`:110-117`, `:136-153`); `generate(config, hass)` is
  called with the viewer's `hass` (`:188-190`). The stored config is only
  `{strategy: {type, …}}` (`data/lovelace/config/types.ts:17-19`,
  `config/strategy.ts:1-4`, `config/view.ts:87-89`); generation happens
  after fetch (`ha-panel-lovelace.ts:346-351`). Built-in strategies read
  the registries and states of the viewer
  (`strategies/areas/areas-dashboard-strategy.ts:68`,
  `strategies/original-states/original-states-view-strategy.ts:67`) and
  emit cards with actions
  (`strategies/home/home-overview-view-strategy.ts:107`, `:248`).
  Core itself writes a strategy config: `{"strategy": {"type": "map"}}`
  (`components/lovelace/__init__.py:311-312`).

### Conditional, filter, template

- Conditions (`conditional` card, `visibility`, entity-filter) are
  evaluated in the browser: types `state`, `numeric_state`, `screen`,
  `time`, `user`, `location`, `view_columns`, `and`/`or`/`not`
  (`panels/lovelace/common/validate-condition.ts:57-127`); the `user`
  condition compares `hass.user.id` (`:479-483`). They hide; they do not
  restrict.
- Markdown card: `content` is sent as a template to Core over
  `render_template`, with `entity_ids`, the whole card config and the
  viewer's name as variables, `strict: true`
  (`panels/lovelace/cards/hui-markdown-card.ts:283-306`;
  `data/ws-templates.ts:34-52`). **`render_template` has no admin
  requirement** (`components/websocket_api/commands.py:849-861`) and the
  template is built from the string and `hass` alone, with no user
  (`:868`). So the viewer's connection asks, and Core renders with no
  per-user limit (**inferred** from the absence of a user argument at
  `:868`; `helpers/template` was not read). The result is HTML-filtered
  in the browser (`resources/markdown-worker.ts:9`, `:152-193`).
- Iframe card: loads `url` in an iframe; `disable_sandbox` removes the
  sandbox attribute (`panels/lovelace/cards/hui-iframe-card.ts:55-61`,
  `:102-108`, `:123-124`).

## 5 — Which entities a config names

Statically present in the stored JSON:

- `entity` on a card, `entities` lists (strings or objects with `entity`),
  `camera_image`, `image_entity` (`handle-action.ts:25-32`, `:110-114`).
- Inside an action: `entity` of `more-info` (`action.ts:29-32`), `target`
  and `data` / `service_data` of a service call (`action.ts:7-16`).
- Conditions: `entity` of `state` / `numeric_state`
  (`validate-condition.ts:84-99`); the markdown card's `entity_id`
  (`hui-markdown-card.ts:298`).

Not statically extractable:

- **A `target` or `data` that selects by area, device, label or floor**:
  the frontend passes `target` and `data` through unread
  (`handle-action.ts:191-196`); the expansion is Core's, at call time.
- **Area-based cards**: the area card takes `area` and resolves its
  entities from the viewer's registries at render
  (`cards/hui-area-card.ts:154-155`, `:185-188`, `:290-295`).
- **Strategies**: nothing but a type and options is stored (§4).
- **`custom:` cards and custom strategies**: any key, any meaning (§4).
- **Templates** in a markdown card: the entities are whatever the
  template reads at render (`ws-templates.ts:14-19` reports listeners
  only after rendering).
- **Domain-driven behaviour**: whether an entity in an entities card can
  be switched depends on its domain, not on a key
  (`create-row-element.ts:64-98`); the default action of a button card
  likewise (`hui-button-card.ts:71-74`).
- **The more-info dialog**: every card that shows an entity opens it by
  default (`handle-action.ts:50-54`), and it controls the entity.

## 6 — Visibility

- `require_admin` (dashboard): `get_panels` leaves the panel out for a
  non-admin (`components/frontend/__init__.py:761-772`). **The config is
  not protected**: `lovelace/config` has no admin check and no check
  against the panel (`components/lovelace/websocket.py:130-146`);
  `lovelace/dashboards/list` is open to every user
  (`helpers/collection.py:596-607`). A second admin command,
  `frontend/update_panel`, overrides `require_admin` and
  `show_in_sidebar` per panel (`components/frontend/__init__.py:873-901`).
- `show_in_sidebar`: a panel property passed on registration
  (`components/lovelace/__init__.py:280-290`); no access meaning in Core.
- Per-view `visible` (`true`/`false` or a list of `{user}`,
  `data/lovelace/config/view.ts:12-14`, `:67`): evaluated in the browser
  only (`panels/lovelace/hui-root.ts:481-485`, `:740-747`); edit mode
  shows everything (`:742`). The full config is delivered regardless.
- `visibility` conditions with `user`: browser only (§4).
- `confirmation.exemptions`: browser only (§4).

## 7 — The Never list

- **Code execution**: resources (§3) and, through the import path, a
  `resources` key in the default dashboard's config (§3). `custom:` cards
  and custom strategies execute code that is already loaded; a config
  chooses which and with what input (§4). An iframe card with
  `disable_sandbox` loads a page unsandboxed (§4). A `call-service`
  action can name any service (`handle-action.ts:189-196`), including
  those ADR 0006 refuses, run when a viewer taps.
- **`secrets.yaml`**: a read of a YAML dashboard returns `!secret` values
  resolved (`components/lovelace/dashboard.py:254-257`).
- **User and token management**: none of the lovelace commands creates or
  changes a user or token (the handlers are `websocket.py:116-185`,
  `dashboard.py:274-342`, `resources.py:53-184`). User **ids** appear in
  configs (`view.ts:12-14`; `action.ts:61-63`).
- **`.storage/auth*`**: not touched; the stores are `lovelace`,
  `lovelace.<id>`, `lovelace_dashboards`, `lovelace_resources`
  (`dashboard.py:34-37`; `resources.py:29`).

## Unverified

- That a service call from a card runs "with the viewer's rights": the
  connection is the viewer's (`connection-mixin.ts:132-133`); Core's
  permission check on that call was not read.
- That `render_template` renders without any per-user restriction:
  `helpers/template` was not read.
- The fields of `HassServiceTarget` (`area_id`, `device_id`, `label_id`,
  `floor_id`): the type comes from `home-assistant-js-websocket`
  (`data/lovelace/config/action.ts:1`), which is not in the tree read.
- How the frontend routes a non-admin to a `require_admin` dashboard's
  URL: no line was found in `src/` beyond the panel type (`types.ts:143`).
- The resource-import path of §3 as behaviour: read, not run. The check
  that would settle it: on the test instance, with no
  `.storage/lovelace_resources` and no dashboard `lovelace`, save a
  config with a `resources` key to `url_path: null` before any resource
  list, then list; the control is the same save after a list, which must
  import nothing.
- The answer of `lovelace/dashboards/update|delete` for a YAML
  dashboard's id.
- The complete list of built-in cards, rows, features and badges that
  call a service: the files under `panels/lovelace` that call
  `callService` directly were counted by grep (30 feature files, 10 row
  and card files), but cards acting through `data/*` helpers or `state-control`
  elements (alarm panel, thermostat) are outside that grep. No
  "display-only" card set was established.
- Who sends `config` as a string (`websocket.py:153` allows it).
- Whether `lovelace_updated` carries a user in its event context: it is
  fired without one (`dashboard.py:88`); what the bus fills in was not
  read.

## Consequences for the design

- **Two objects, two writes.** A dashboard's content is one whole-config
  replace (`dashboard.py:156`); its panel properties are a patch
  (`:312-320`). Deleting the dashboard deletes the content
  (`__init__.py:193-195`), so an undo of a delete needs both states.
- **No concurrency token.** Nothing ties a save to the state read before
  (`websocket.py:150-155`); a state-before can only be read, saved over,
  and read back.
- **The event is a trigger, not a record.** `lovelace_updated` names the
  `url_path` only (`dashboard.py:88`) and fires for ha-airlock's own
  writes too; a forced read of a YAML dashboard can fire it (`:239-240`).
- **Resources are code execution** in every viewer's browser
  (`load_resource.ts:4-36`), and a `resources` key saved to the default
  dashboard can become resources (`resources.py:97-130`). A save with
  `url_path` absent or `None`, and a top-level `resources` key, reach
  that path.
- **YAML dashboards cannot be written** (`dashboard.py:73-79`) and their
  read returns resolved secrets (`:254-257`).
- **The set of entities is not statically extractable in general**:
  strategies, `custom:` types, templates, area cards and targets by area,
  device or label expand at view or call time (§5). It is extractable
  only for a config restricted to built-in types with literal entity ids
  and literal entity targets.
- **Naming an entity is already offering control over it**: the default
  action is `more-info` (`handle-action.ts:50-54`), toggle rows and the
  button card's default follow the entity's domain
  (`create-row-element.ts:64-98`; `hui-button-card.ts:71-74`). A
  "display-only" subset needs every action key set and is not established
  here.
- **Nothing in a config restricts**: `visible`, `visibility`,
  `confirmation` and `exemptions` are evaluated in the browser, and
  `lovelace/config` serves any dashboard to any authenticated user
  (`websocket.py:130-146`). Everything acts on the viewer's connection,
  never on ha-airlock's.

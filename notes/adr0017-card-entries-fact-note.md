# ADR 0017 — the card table's entries: fact note

Read by Fable on 2026-12-06. Input for whoever lands the closed table of
ADR 0017 (decisions 3–4; plan `notes/adr0017-dashboards-plan.md` D2) in
`internal/content`; not the ADR, and no recommendation beyond the last
section.

| Tree | Commit read | At its pin |
| --- | --- | --- |
| Frontend (`../frontend`, paths relative to `src/`) | `eb666715ed2` | yes |
| Core, Supervisor, ha-mcp | not read | — |

Method: every line below was opened at the commit named
(`git -C ../frontend show eb666715ed2:src/<path>`). A false citation would
show as a different construct at those lines. Nothing was run and no Home
Assistant was touched: every statement about what a gesture does is a
reading of the source, not a measurement (the plan's M5 is the
measurement). **R** read, **I** inferred (no single line says it),
**U** unverified. What was looked for and not found is under
[Unverified](#unverified).

## 0 — The gesture mechanism all three cards share

- `handleAction` picks the config for the gesture and falls back to
  `more-info` when the key is absent
  (`panels/lovelace/common/handle-action.ts:42-54`). Its `switch` has the
  cases `more-info`, `navigate`, `url`, `toggle`, `perform-action` /
  `call-service`, `assist`, `fire-dom-event` (`:108-210`) and none for
  `none`: `{action: "none"}` runs nothing. R.
- A `confirmation` key inside an action opens a dialog first (`:56-106`).
  The server's `{action: "none"}` / `{action: "toggle"}` carry none. R.
- Which gesture is reported is decided by the options the element binds:
  `hold` only with `hasHold` (`panels/lovelace/common/directives/action-handler-directive.ts:218-224`,
  `:286-287`), `double_tap` only with `hasDoubleClick` (`:288-312`),
  otherwise every click, touch end and Enter/Space is a `tap` (`:313-314`,
  `:318-323`). Options default to `{}` (`:138-141`). R. Hence with
  `hold_action` and `double_tap_action` set to `none` (so `hasAction` is
  false, `common/has-action.ts:4-6`) those gestures arrive as `tap`. I.
- Cards that fire `hass-action` are handled by one listener that calls
  `handleAction` with the fired config (`state/action-mixin.ts:19`,
  `:22-30`). R.

## 1 — tile

- **Defaults.** `setConfig` spreads `getTileActionDefaults(config.entity)`
  under the config (`panels/lovelace/cards/hui-tile-card.ts:122-125`). The
  defaults are `tap_action: more-info` and `icon_tap_action:` `toggle` for
  a domain in `DOMAINS_TOGGLE` or `button`, `input_button`, `scene`, else
  `none` (`panels/lovelace/cards/tile/tile-card-helpers.ts:10-25`).
  `DOMAINS_TOGGLE` is `fan`, `input_boolean`, `light`, `switch`, `group`,
  `automation`, `humidifier`, `valve` (`common/const.ts:102-111`). R.
  Only these two keys have a default; `hold_action`, `double_tap_action`,
  `icon_hold_action`, `icon_double_tap_action` absent are `hasAction`
  false, so they never fire (§0). I.
- **Action keys.** Exactly six: `tap_action`, `hold_action`,
  `double_tap_action`, `icon_tap_action`, `icon_hold_action`,
  `icon_double_tap_action` (`panels/lovelace/cards/types.ts:742-749`;
  read at `hui-tile-card.ts:174`, `:183`, `:193`, `:312-316`, `:322-326`
  and `tile-card-helpers.ts:39-47`). R. No seventh was found in the card.
- **Card gestures.** The card's background reports to `_handleAction`,
  which calls `handleAction` with the whole config
  (`hui-tile-card.ts:173-175`, `:317`; bound at
  `components/tile/ha-tile-container.ts:63`). With the three card keys
  `none` nothing runs (§0). I.
- **Icon gestures.** `_handleIconAction` hands a tap to the card when
  `icon_tap_action` has no action (`hui-tile-card.ts:180-188`), otherwise
  calls `handleAction` with `{entity, tap_action: icon_tap_action, …}`
  (`:190-195`, `tile-card-helpers.ts:39-47`). R. With all six `none`: the
  icon tap becomes the card's tap, which is `none`. I.
- **Control.** `icon_tap_action: {action: "toggle"}` reaches the `toggle`
  case, which calls `toggleEntity(hass, config.entity)` and nothing else
  (`handle-action.ts:166-178`); the entity is the card's own
  (`hui-tile-card.ts:193`). `toggleEntity` calls `<domain>.toggle` with
  `{entity_id}` when `hass.services[domain].toggle` exists, otherwise
  `turn_on` / `turn_off` by the current state
  (`panels/lovelace/common/entity/toggle-entity.ts:10-17`,
  `turn-on-off-entity.ts:10-15`). R. That exactly one service call on
  exactly that entity results, with the other five keys `none`: I. That
  Core registers `toggle` for `light`, `switch`, `input_boolean`: U here
  (Core not read; ADR 0008's service table is the place).
- **Features.** `features` absent gives empty `inline` and `below`
  (`panels/lovelace/card-features/common/feature-layout.ts:19-24`), and
  `hui-card-features` is rendered only when one is non-empty
  (`hui-tile-card.ts:359`, `:372`). `features_position` only places
  existing features (`:237-246`). `getDefaultConfig` (`:78-82`) is called
  from the editor only (`panels/lovelace/editor/get-card-default-config.ts:9`).
  R. No control renders without `features`. I.
- **Other keys that load or change content.** `show_entity_picture` puts
  the entity's `entity_picture_local` / `entity_picture` into an `<img>`
  (`hui-tile-card.ts:288-290`, `tile-card-helpers.ts:49-66`,
  `components/tile/ha-tile-icon.ts:47-48`); absent, no image. R.
  `state_content`, `hide_state`, `time_format` only feed `state-display`
  (`hui-tile-card.ts:273-282`). R.
- **`name`** is typed `string | EntityNameItem | EntityNameItem[]`
  (`cards/types.ts:753`): the table must take a string only. R.
- **`color`**: a name of the theme set becomes `var(--<name>-color)`,
  anything else is passed through verbatim (`common/color/compute-color.ts:41-46`,
  `:54-60`) into the custom property `--tile-color`
  (`hui-tile-card.ts:284-286`, `:303`). R. What an arbitrary string does
  in every place that consumes `--tile-color`: U. A closed set of colour
  names (or a hex pattern) in the table removes the question.
- **Badge on the icon** (`renderTileBadge`, `hui-tile-card.ts:348`):
  rendered for `unavailable`, `person`, `device_tracker`, `climate`,
  `humidifier` (`cards/tile/badges/tile-badge.ts:20-47`). R. That it
  takes no gesture: I (see Unverified).

## 2 — entities card, rows of `type: simple-entity`

- **Row type.** `config.type` has priority over the domain: the domain
  table is consulted only when `type` is absent
  (`panels/lovelace/create-element/create-element-base.ts:290-298`). The
  tag is `hui-${type}-row`; `simple-entity` is in the always-loaded set
  (`:304`, `:311-313`; `create-element/create-row-element.ts:17-26`,
  `:106-114`). The card passes an object row with a `type` through
  unchanged (`panels/lovelace/common/process-config-entities.ts:20-26`)
  and only adds a default `color`
  (`cards/hui-entities-card.ts:349-357`, `:158`). R. Without `type`,
  `light`, `switch`, `input_boolean` get the toggle row
  (`create-row-element.ts:77`, `:83`, `:93`). R.
- **The row renders no control.** `hui-simple-entity-row` puts the
  formatted state (or a timestamp) as text into `hui-generic-entity-row`
  (`panels/lovelace/entity-rows/hui-simple-entity-row.ts:74-90`). For a
  domain of `DOMAINS_INPUT_ROW` the generic row renders a bare slot whose
  events it stops, otherwise a text wrapper
  (`panels/lovelace/components/hui-generic-entity-row.ts:171-185`); the
  slot's content is that text in both cases. R.
- **Row gestures.** The row binds `hasHold` / `hasDoubleClick` from the
  two keys and fires `hass-action` with the row config
  (`hui-generic-entity-row.ts:124-128`, `:242-247`). With the three keys
  `none` nothing runs (§0) and the row is not focusable (`:129-133`). I.
- **Header toggle.** With a `title` and `show_header_toggle` absent, the
  card shows a toggle for all rows' entities when two of them are in
  `DOMAINS_TOGGLE` (`cards/hui-entities-card.ts:37-50`, `:235-247`).
  `show_header_toggle: false` gives `!!false` (`:51`). R. The key must
  be written; it is not a default the table may rely on.
- **Title, card `icon`.** Rendered as text and an icon, no handler
  (`:210-212`, `:227-234`). R.
- **Other card keys.** `header` and `footer` create elements
  (`:161-183`); `theme` restyles (`:195-202`); `state_color` is migrated
  to `color` (`cards/migrate-card-config.ts:39-58`,
  `panels/lovelace/common/entity-color-config.ts:9-24`). R. None is in
  the table; `header` / `footer` must stay refused.
- **Other row keys.** `image`, `secondary_info`, `color`, `state_color`,
  `action_name` and the service keys exist on the row type
  (`cards/types.ts:105-124`, `entity-rows/types.ts:14-21`);
  `confirmation` is in the editor's row struct
  (`panels/lovelace/editor/structs/entities-struct.ts:21`). R. None
  is in the table.
- **Content loaded without a key.** The row's `state-badge` shows the
  entity's `entity_picture_local` / `entity_picture` as a background
  image when the row has no `icon`
  (`components/entity/state-badge.ts:170-185`). R. This is the entity's
  own attribute, not a value of the client.

## 3 — heading

- **Keys.** `heading_style`, `heading`, `icon`, `tap_action`, `badges`,
  and the deprecated `entities`, which is merged into `badges`
  (`cards/types.ts:765-773`, `cards/hui-heading-card.ts:29-38`). R.
- **Default.** `tap_action: none` is spread under the config (`:68-75`). R.
- **Badges.** Rendered only for a non-empty `badges` (`:113`, `:141`);
  absent and with no `entities`, none. R.
- **Gestures.** The content binds `actionHandler()` with no options
  (`:121-122`), so only `tap` is ever reported (§0), and it fires
  `hass-action` with the config (`:97-102`). With `tap_action: none`
  nothing runs; no button role, no chevron (`:109`, `:123-124`, `:138`).
  I. A `hold_action` / `double_tap_action` on a heading can never fire.

## 4 — views and sections

- **View layout.** `sections` and `masonry` are known types
  (`panels/lovelace/create-element/create-view-element.ts:7-13`). R.
- **Sections view.** Always renders `hui-view-header` and
  `hui-view-footer` (`panels/lovelace/views/hui-sections-view.ts:245-251`,
  `:390-395`). Without `header.card` and without badges and outside edit
  mode the header renders an empty layout
  (`panels/lovelace/views/hui-view-header.ts:93-97`, `:181-195`,
  `:206-237`, `:238-263`); the footer renders nothing
  (`panels/lovelace/views/hui-view-footer.ts:153-158`). Badges come only
  from the view's `badges` (`panels/lovelace/views/hui-view.ts:629-636`).
  The sidebar needs `sidebar` (`hui-sections-view.ts:203`, `:369`). R.
- **A sections view shows the view's `cards` only in edit mode**
  ("imported cards", `hui-sections-view.ts:396-400`). R. For
  `type: sections` the table should refuse `cards` on the view: they are
  stored and decided but no viewer sees them.
- **Grid section.** Renders its cards; the add button, the sortable and
  the edit wrapper only in edit mode
  (`panels/lovelace/sections/hui-grid-section.ts:81`, `:89`, `:131-145`,
  `:150-168`). `column_span` is a CSS value
  (`hui-sections-view.ts:293-305`). R.
- **Masonry view.** Renders `hui-view-badges`, the columns and, in edit
  mode, an add button (`panels/lovelace/views/hui-masonry-view.ts:86-108`);
  `hui-view-badges` renders nothing with no badges outside edit mode
  (`panels/lovelace/badges/hui-view-badges.ts:128-135`). R. The file
  does not reference `sections`: a masonry view with `sections` shows
  none of them. I.
- **Edit mode** is offered to administrators only
  (`panels/lovelace/hui-root.ts:279`, `:365`, `:805-808`). R. That no
  other path sets `lovelace.editMode` for a non-admin: U.
- Nothing acting was found for a view with only `title`, `path`, `icon`,
  `type`, `max_columns`, `cards`, `sections`, or a section with only
  `type`, `column_span`, `cards`. I. `title`, `path`, `icon` are the tab
  (navigation inside the dashboard); the tab's rendering in `hui-root`
  was not read: U.

## Unverified

- Nothing was measured; M5 of the plan stands for every row below.
- `state-display`, the three tile badge files, `ha-tile-badge`,
  `ha-state-icon` and `hui-card` were searched for `@click`, `@action`,
  `href`, `src=`, `actionHandler` and none was found (the same search
  finds them in `hui-view-header.ts` and `hui-grid-section.ts`). They
  were not read line by line: "takes no gesture, loads no picture" is I.
- What the cards render for an entity that no longer exists
  (`hui-warning`): not read.
- Whether a view without `type` renders (`create-element-base.ts:273-280`
  throws without a type; `hui-view`'s handling before that not followed).
  The server writes `type` always.
- The visual editor's struct for an entities row has no `type` key
  (`panels/lovelace/editor/structs/entities-struct.ts:9-26`) and the
  heading's has no `hold_action` / `double_tap_action`
  (`panels/lovelace/editor/config-elements/hui-heading-card-editor.ts:43-52`);
  the tile's has all six (`…/hui-tile-card-editor.ts:59-64`). R. That
  the owner then gets the YAML editor for such an entities card: I
  (the assert was not read). Not a security question.
- A later frontend: the plan's Known weakness, unchanged.

## The table

| Card | Keys the server writes (display) | Keys for control | Entry safe to land? |
| --- | --- | --- | --- |
| `heading` | `type: heading`; `tap_action: {action: none}`. Not `hold_action` / `double_tap_action`: they cannot fire (§3) and are outside the editor's struct. `badges` and `entities` never written | none | **yes** — the default is `none` and badges need the key (`hui-heading-card.ts:68-75`, `:141`) |
| `tile` | `type: tile`; `tap_action`, `hold_action`, `double_tap_action`, `icon_tap_action`, `icon_hold_action`, `icon_double_tap_action`, each `{action: none}`. `features`, `features_position`, `show_entity_picture`, `state_content`, `hide_state` never written | as display, with `icon_tap_action: {action: toggle}`; `light`, `switch`, `input_boolean` only | **yes with condition** — `name` a string only (`types.ts:753`); `color` from a closed set (`compute-color.ts:54-60`). Hinges on `tile-card-helpers.ts:20-25`: only `tap_action` and `icon_tap_action` have a default, and both are overwritten |
| `entities` | `type: entities`; `show_header_toggle: false`; per row `type: simple-entity`, `tap_action`, `hold_action`, `double_tap_action`, each `{action: none}`. `header`, `footer`, `theme`, `state_color`, row `image`, `secondary_info`, `confirmation` never written | none in the first cut | **yes with condition** — `show_header_toggle: false` is written even without a `title` (`hui-entities-card.ts:37-51`); row `name` a string only. Hinges on `create-element-base.ts:290-298`: `type` beats the domain |
| view `sections` | `type: sections`, `title`, `path`, `icon`, `max_columns`, `sections` | — | **yes with condition** — refuse `cards` on the view (`hui-sections-view.ts:396-400`) |
| view `masonry` | `type: masonry`, `title`, `path`, `icon`, `cards` | — | **yes with condition** — refuse `sections` (not rendered, I) |
| section `grid` | `type: grid`, `column_span`, `cards` | — | **yes** (`hui-grid-section.ts:81`, `:150-168`: everything else is edit mode) |

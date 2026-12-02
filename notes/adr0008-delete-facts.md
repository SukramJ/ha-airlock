# ADR 0008 delete — Fable's fact note for PR A (2026-12-02)

Core at `cb180946f06`, frontend at `baa067c`. Read from source, nothing run.

1. `search/related` (`components/search/__init__.py`): no admin decorator
   (:61-69). Message `item_type` (`ItemType`, :39-52), `item_id`,
   optional `include_disabled_entities` (:63-66). Result: dict by item
   type, values lists of ids, empty keys omitted (:105, :120). Automation,
   script, scene and group values are entity ids. With `item_type:
   "entity"` (:401-433) the result holds who names the entity —
   `automation` (:417-420), `script` (:423), `group` (:426), `person`
   (:429), `scene` (:432) — and the entity's parents (`area`, `device`,
   `config_entry`, `integration`, :663-695; `label`, :406-408); nothing
   the entity itself references. Unavailable automations report no
   references (`automation/entity.py:208-210`). `scenes_with_entity` sees
   only the `homeassistant` platform (`homeassistant/scene.py:143-152`).
   Frontend: `{type: "search/related", item_type, item_id}`
   (`src/data/search.ts:49-54`).
2. `GET /api/states/{entity_id}` (`components/api/__init__.py`): no
   admin, entity read policy (:251-252); answers the state JSON
   (:254-258), 404 for an absent entity (:259). An automation's state is
   `on`/`off` from `is_on` = enabled (`automation/entity.py:324-326`).
3. `config/entity_registry/get`: no admin decorator
   (`components/config/entity_registry.py:122-128`); answers
   `extended_dict` (:147) holding `area_id`, `categories`, `disabled_by`,
   `entity_id`, `hidden_by`, `icon`, `id`, `labels`, `name`, `options`
   (`helpers/entity_registry.py:404-420`) and `aliases` (:435).

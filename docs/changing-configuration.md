# Letting an application change configuration

An approved application can ask to create, change or delete helpers:
toggles (`input_boolean`), buttons (`input_button`), numbers
(`input_number`), texts (`input_text`), dropdowns (`input_select`), dates
and times (`input_datetime`), counters (`counter`) and timers (`timer`);
areas, labels and entities in the registries; and scenes made in Home
Assistant's scene editor (*Scenes*, below). Nothing else of Home
Assistant's configuration can be changed through ha-airlock today. A text helper in the password mode holds a secret: its
configuration is not shown to an application, it is neither changed nor
deleted, and none is created. A change never runs without your
approval, and you approve it looking at what is there now beside what is
asked for.

This is off until you switch it on.

## Switch it on

A rule with the class `configure:<kind>` opens a kind of configuration
(`docs/rules.md`): `configure:helper` for the helpers, `configure:area`,
`configure:label` and `configure:entity` for the registries,
`configure:scene` for scenes. Its effect is
`ask` or `deny`; `allow` is refused when the rules are applied, because
configuration is never changed without your approval. For example, to let
the `local` profile change and create toggle helpers:

```json
{
  "id": "toggles",
  "name": "Change toggle helpers",
  "enabled": true,
  "clients": { "profile": "local" },
  "subject": { "domains": ["input_boolean"] },
  "except": {},
  "classes": ["configure:helper"],
  "effect": "ask"
}
```

## Which helpers can be changed

An existing helper can be changed or deleted if a rule selects its entity,
as for switching. A creation is selected by a rule for `all` or for the
domain it creates. Nothing is labelled by ha-airlock: what an application
may change later is what your rules select, nothing else.

Moving an entity to another area, or an area to another floor, is decided
where it is and where it would be (`docs/rules.md`, *How a call is
decided*).

Helpers written in YAML cannot be changed.

## Scenes

`scene_create` creates a scene in Home Assistant's scene editor and
`scene_update` changes one: its name, its icon, or the state each entity
is set to when the scene is activated. A scene of another integration, or
one written in YAML without an `id`, is not changed. `scene_list` and
`scene_get` read them; `scene_get` leaves out every entity of the scene
your rules do not let the application read.

A scene acts later, when it is activated, and nothing then passes
through ha-airlock. So the whole scene, as the write would leave it, is
checked before you are asked, and again when the approved call is
repeated:

- it holds no template, no key beyond `name`, `icon`, `entities`,
  `metadata` and the `id` Home Assistant keeps, and every state is a
  string or `true`/`false`;
- it names no entity of `script`, `automation`, `scene` or `group`, no
  lock, no alarm panel and no garage, door or gate cover, and no entity
  Home Assistant does not know;
- every entity it names is decided for `control` by your rules, as if the
  application switched it now. One that is denied, that no rule allows,
  that passes control on to others (a group) or that belongs to
  ha-airlock's own App refuses the whole scene.

Even a change of the name alone is checked over every entity of the
scene, because Home Assistant stores the scene whole. The application is
told where its scene was refused, not why; the audit log says why.

The approval card lists every entity with the rules that decided it. Home
Assistant reloads every scene when one is written, gives an `id` to
scenes in `scenes.yaml` that lack one, and writes the file anew, so
comments in it are lost; the card says so. Undo of a creation deletes the
scene, undo of a change writes the earlier scene back.

## Approve a change

The call returns at once, saying that nothing ran. Open ha-airlock in Home
Assistant's sidebar. The card **Waiting for your approval** shows
the change with a table (see `docs/approving-actions.md`):

| Field | Now | After |
| --- | --- | --- |
| icon | `"mdi:account"` | |
| name | `"Guest mode"` | `"Visitors"` |

- **Now** was read from Home Assistant by ha-airlock, not sent by the
  application. For a creation the column is empty, and every value under
  **After** is the application's.
- A change replaces the helper's stored configuration: a field with
  nothing under **After** is removed.
- Rows that differ are marked.
- The line in bold names the kind of change and the entity. It never
  contains a name the application chose.

The approval is for replacing exactly what **Now** shows. If the helper is
changed by someone else before the application repeats its call, the
change does not run: the application's next call waits again, and you are
shown the new difference.

## What is recorded

- Every call is in the audit log. For a change that ran, the record names
  the entry in the journal of changes and carries the hashes of the
  configuration before and after, not the configuration.
- The journal of changes, `/data/changes.json`, holds the configuration
  before and after for the last 200 changes, unredacted, so that a change
  can be taken back. A change is written there before it is sent to Home
  Assistant; if that fails, the change is not made.

## Take a change back

The ha-airlock page in Home Assistant has a card **Configuration changes**.
It lists every change the journal holds,
newest first, each with what was there before and after, field by field.
The page reads them from `api/v1/changes`; **Undo** sends the change's id
to `api/v1/changes/undo`.
**Undo** writes "Before" back:

- a created helper is deleted;
- a changed helper gets its earlier configuration;
- a deleted helper is created again. Home Assistant gives it an entity
  anew; a name, an area or labels you had given the entity in Home
  Assistant are not restored.

Undo works only if the helper is still as "After" shows it. "After" in
this list is what Home Assistant held once the change was made, read
back by ha-airlock; where Home Assistant fills in a default, it shows
more than was asked for. If someone
has changed it since, nothing is written and the page says so. Whether
that is the case is checked when you press the button.

Only an administrator can undo, on this page. An application cannot: if
it wants a change back, it asks for the opposite change and waits for your
approval. Undo also works while the kill switch is engaged. Every undo
that reached Home Assistant, and every one refused because the object
has changed since or is a label the rules name, is in the audit log with
your user. An undo of a change the journal does not hold, that was not
made or was undone already is refused without an audit record; the App's
log notes it with your user.

A change whose write failed is listed as "not made" and has nothing to
undo.

## Not there yet

- Every other kind of configuration, and the other helper domains.
- Deleting a scene; scripts and automations (ADR 0008).
- ADR 0006 describes the whole design and what is still unverified;
  ADR 0008 the check of configuration that acts.

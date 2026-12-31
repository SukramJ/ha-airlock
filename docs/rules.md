# The rules

The owner's rules decide what a client may do (ADR 0007): every tool call
is decided by them, and a call no rule allows is refused. They are stored,
every change is recorded, and every tool call is refused while the stored
rules are not the ones last recorded.

The policy file `policy.json` of earlier versions is not read any more and
not carried over. If one is still in the App's configuration folder or in
its data directory, the page (above every view) and the App's log say so until
it is removed.

## Where they are kept

The rules are the file `rules.json` in the App's data directory. No tool
reaches it. They are changed only on the ha-airlock page in Home
Assistant's sidebar, by an administrator, through requests that
carry the page's token.

The first start creates one rule, "Read everything" (`read` and `diagnose`
for every local client), and records it. It opens nothing to a client of
the remote profile: see [Whom a rule applies to](#whom-a-rule-applies-to).

## Changing them

The view **Rules** of the page shows the rules as a table: each rule
with its name, whom it is for, what it applies to, its classes and its
effect, switched on or off. Effects and classes are shown in the page's
language ("Allow", "Ask first", "Deny"; "Read", "Control", "Change
helpers"); the rules store `allow`, `ask`, `deny` and the class ids
unchanged, and **Text** shows them so. A search and filters by effect,
type of access and "Only what is not applied" narrow the table; they
change nothing.
Choosing a rule opens it in a form beside the table: its name, whether
it is switched on, whom it is for (every local application, a profile or
one application), what it applies to and what it leaves out, its classes and
its effect. In what it applies to, every kind of condition given must apply,
and one value of a kind is enough: the areas *bedroom* and *hall* with the
domain `cover` select the covers of the two rooms, not the rooms and every
cover. What it leaves out is read the same way. Where a rule gives several
kinds, the form says that it covers only what meets them all; to cover what
meets any one of them, make a rule for each. Areas, floors, labels, devices, entities, domains,
integrations, device classes, categories and external statistics are
picked by what Home Assistant calls them, each but a statistic with the
number of entities it would match, and an integration also with the
number of external statistics it is the source of; an integration that
imports series only is offered too;
the rule stores their ids. A value Home Assistant does not know is
marked, and one can be typed as an id. An effect a chosen class does not
take is marked, and the check refuses it. **New rule** adds a rule that
is switched off and denies, so an unfinished rule opens nothing.

Every edit in the form is an edit of one draft, the rule set as JSON,
which **Text** shows and edits directly; the form keeps every field it
does not know, so the server refuses it instead of the form dropping
it. The draft lives in the page while it is open, is marked "not
applied" in the navigation and is never stored; a bar below the table,
"Changes not applied", says what it changes and offers **Discard
changes**, **Check** and **Apply**. **Delete rule** in the form takes
a rule out of the draft; like every edit it takes effect only on
**Apply**. The draft as
text:

```json
{
  "version": 1,
  "rules": [
    {
      "id": "read-everything",
      "name": "Read everything",
      "enabled": true,
      "clients": {},
      "subject": { "all": true },
      "except": {},
      "classes": ["read", "diagnose"],
      "effect": "allow"
    }
  ]
}
```

**Check** sends the draft to the server, which writes nothing and answers
what the draft would change:

- the rules added, removed and changed, by `id`, each with what it selects
  and excepts, a changed one as it was and as it would be. A change is marked as
  loosening unless it provably opens nothing: a rule that allows or asks
  added or switched on, a rule that denies or asks removed or switched off,
  an effect made less strict, and every change to whom or what a rule that
  allows, asks or denies matches. A label that no rule of the draft names
  any more loosens as well: ha-airlock refuses to change a label a rule
  names, switched on or not, and the draft takes that away;
- for every approved client, the entities whose decision moves from one
  effect to another, per class of call, counted, with up to ten of them
  named. This is decided as the page's "What an application may do" decides, over one
  reading of Home Assistant; when Home Assistant cannot be read the page
  says so and shows the rules' difference alone. Tools that name no entity
  appear in the rules' difference only;
- of the scenes, scripts, automations and dashboards ha-airlock wrote that still
  stand (`docs/changing-configuration.md`, *Written to Home Assistant*),
  each one the draft would decide otherwise than the rules in
  force: from allowed to no longer allowed or back, with the draft's rule and the
  place in the configuration. Both sets are decided over one reading of
  Home Assistant; when it cannot be read the page says so rather than
  list nothing, and an item it could not decide is listed with why. This is shown only: it asks for no second press, and
  Apply does not read Home Assistant for it.

**Apply** is offered only for the text that was checked, unchanged. A
draft that loosens the rules takes a second press, and the server applies
it only with what its check answered for exactly that text against exactly
the rules in force: a check made before the rules changed does not count.

**Presets** add rules to the draft, which is then checked and applied like
any other. The page shows each in its own language by the preset's id: "Read everything" (`read` and `diagnose` for every local client),
"Control lights and switches" (`control` of the domains `light` and
`switch`, `allow`, every local client) and "Configure helpers" (`configure:helper`,
`ask`, every local client).

Apply is refused, and nothing changes, when

- it is not this shape: unknown fields, a key written twice in one object
  or in another case (`Except`), another `version` or text after the set
  are refused;
- a rule is one the engine does not run: no or a repeated `id`, an empty
  `name`, an effect a class does not accept (`read`, `diagnose` and `files` take
  `allow` or `deny`, `control` all three, `configure:<kind>` and
  `system:<kind>` `ask` or `deny`), a subject that names nothing, an
  `except` of `all`, a rule over a `system:<kind>` class whose subject is
  not `all` or that has an `except`, a `configure:<kind>` or
  `system:<kind>` whose kind does not exist, or clients that name both a
  profile and a client or hold an empty name;
- the rules changed since the page read them, for example on another page;
- the draft loosens the rules and does not carry what its check answered
  against the rules in force, or carries another value;
- the text is longer than 256 KiB, or, stored in ha-airlock's layout, the
  set would be.

ha-airlock stores the set in a fixed layout of its own; the text you
applied is not kept as typed.

## How a call is decided

Every tool has an action class: `read`, `diagnose`, `files` (reading
Home Assistant's configuration files, `docs/files.md`), `control`,
`configure:<kind>` or, for a system action, `system:<kind>`
(`system:backup`, `system:restart`; `docs/tools.md` lists the tools). A rule counts for a call
when it is enabled, applies to the client (every local client, a list of
profiles, or a list of clients), governs the tool's class, and its `subject` selects what
the call is about while its `except` does not.

### Whom a rule applies to

A rule's `clients` is empty, names a `profile` (`local` or `remote`), or
names a `client` by its id; each takes one name as a string or several
as a list (ADR 0040), as in `{"client": ["id-a", "id-b"]}`. A list
counts for each caller it names and no other, whatever the rule's
effect. An empty list, a name twice and a profile beside a client are
refused. A client is named by its id, so a rule that names it counts for
every profile it holds a grant in; the page labels an id with a remote
grant. A set holding a list is not read by a version released before ADR 0040:
remove the lists before going back. An empty one opens to every client of the local
profile, and to no other: its `allow` and `ask` count for local clients
only, its `deny` for every client. A client of the remote profile is
opened to only by rules that name the profile `remote` or name the client
(ADR 0023): a rule written for every client never opens anything to a
client used away from home, a denial for every client still holds it,
and the rule set the first start creates opens nothing to it.
Until such a rule exists, a remote client is refused every call, each
recorded as `deny`. What no rule opens to a remote client at all is listed
under [What no rule opens](#what-no-rule-opens).

- Of all rules that count, the strictest effect wins: `deny` over `ask`
  over `allow`. The order of the rules does not matter. No rule that
  counts means the call is refused.
- `allow` runs the call. `ask` parks it for your approval on the page
  (`docs/approving-actions.md`). `deny` refuses it. A change of
  configuration is always approved by you, whatever the rule says: the
  change itself, or a work session that covers it
  (`docs/changing-configuration.md`).
- A call about several entities takes the strictest effect over all of
  them.
- What the call is about is read from Home Assistant's registries when it
  is decided, never from a cache: the entity, its device and the devices
  that device lies under (`parent_device_id`, as Home Assistant's own
  targets go), its area (its own, else its device's), that area's floor,
  and the labels of the entity, its device and its area. A call repeated
  after your approval is decided again: if an entity was moved or a rule
  changed while it waited, the new state decides.
- A call that moves something is decided where it is and where it would
  be: changing an entity's area, or an area's floor, needs a rule that
  allows both. A new area is decided on the floor it is given. When an
  area moves to another floor, its entities move with it; the approval
  says so, and they are not decided one by one.
- An area id Home Assistant does not hold, named by a call as the area
  it changes or as where it moves an entity, is decided by its id alone:
  only *everything* and an area selector naming it match, never a floor
  or a label selector. Where your rules would let the call go on, it is
  refused as `unresolved`.
- Activating a scene (`scene_turn_on`, ADR 0026) is decided for the
  scene, and then for every entity the scene sets, as Home Assistant
  names them in the scene's state when the call comes: each for
  `control`, as if the call named it. One your rules deny or do not
  match, one Home Assistant does not know, and one no rule opens (below)
  refuses the run; the client is not told which, the audit record is.
  A scene that sets a lock, an alarm panel, a garage, door or gate cover,
  a gas valve, a setting or a button of a device that holds one, the switch one is made of or a text in password
  mode waits for your approval, and one ha-airlock cannot read
  whole (a scene of another integration; one whose configuration in the
  scene editor names other entities than its state does; one that sets a script, an
  automation, another scene, a group whose members cannot all be read or an entity
  without a registry entry) waits too, and the approval says so. A client of the remote
  profile is refused both. An approval holds while the scene sets the
  same entities. What the scene sets a lock, a cover or an alarm panel to
  stands in the approval (*It sets lock.front to: unlocked*), and the
  approval is for that state: after a change of the scene you are asked
  again. Where that state cannot be read, a scene in an included YAML file
  for one, the approval says that not everything could be read.
  A scene that sets an entity whose state or attributes Home Assistant
  may reproduce through a service no tool calls, or in a form no tool
  sends — a media player, a dropdown helper, a counter, an alarm panel,
  a climate device, a date, a number, a water heater — is read from
  the scene editor's configuration as well (ADR 0031, ADR 0032, ADR
  0033), as a write is checked; a scene of switches, lights, locks,
  covers, fans, humidifiers, selects, texts, timers, vacuums and
  remotes alone is not decided by it: what Home Assistant reproduces of
  them is a tool's call in any form it takes. A `source` the player's
  `source_list` holds runs by your rules; one it does not list waits
  for your approval, which marks the player and does not show the
  source. A dropdown helper's `options` equal to its own run by your
  rules; other ones wait, the helper marked. A counter's state of
  `unknown` or `unavailable`, and a number's, sets nothing; a counter's
  other state is whole digits, a number's a plain decimal and a date
  one of the helper's three forms, and a water heater's `temperature` a
  number, as the tools send them. Any other
  state or attribute that no tool sets (`media_content_*`, an alarm
  `triggered`) makes the
  scene not read whole,
  and so does a configuration that names other entities than the
  scene's state, or none under the scene's id (a scene in an included
  YAML file). The approval holds while the scene's entries stay the
  same. A change of the editor's file that Home Assistant has not
  reloaded is not seen: Home Assistant shows the loaded attributes
  nowhere. A script or an automation that calls the scene is decided
  the same way.
- Running a script (`script_turn_on`), triggering an automation
  (`automation_trigger`, its conditions checked) and turning one on or
  off (`automation_turn_on`, `automation_turn_off`) are decided the same
  way (ADR 0026), over the configuration Home Assistant runs when the
  call comes: every entity a step acts on for `control`, every entity a
  trigger, a condition or a wait reads for `read`. What ha-airlock
  cannot read whole — a template, a service its check does not know (it
  knows the services the control tools call, each with the data its tool
  sends, and `notify.send_message` with a fixed text), a key of data no tool sends
  (a light's `exclude`, a cover's speed), a call of a script's own
  service `script.<name>` or a call of a scene, a script or an
  automation with data, the old keys `trigger`, `condition` and
  `action` — waits for your approval, which says so; a client of the
  remote profile is refused it. A scene, a script or an automation it
  calls through `scene.turn_on`, the `scene:` step, `script.turn_on`,
  `automation.trigger`, `automation.turn_on` or `automation.turn_off`,
  without data, is read through the call (ADR 0029): the callee is
  decided for `control`, and what it does is decided as if the run did
  it itself, to four calls deep and sixteen callees; a callee that calls
  back into the run is a cycle and is not read whole. A script or an
  automation ha-airlock writes, and what it wrote on the page, is
  decided through its calls the same way, and one whose callee cannot be
  read whole is refused. An approval, of a run and of a write, holds while
  every callee is the same text too.
  A source a step selects on a media player (`media_player.select_source`),
  in the run or in a callee, is answered from the player's list when the
  call comes (ADR 0030), and a sound mode (`media_player.select_sound_mode`)
  from its sound mode list, never from the source list (ADR 0034): a
  source the player lists is decided by your
  rules for the player, as the tool's is; one it does not list, or whose
  list cannot be read, waits for your approval, which marks the player
  without showing the source, and a client of the remote profile is
  refused it. An approval holds while each source is listed, or not, as
  it was. A script or an automation ha-airlock writes is refused where
  it, or what it calls, selects a source the player does not list, and
  the page flags one it wrote once the player no longer lists its source.
  A step that locks, unlocks, arms or disarms is read (ADR 0027): the
  run waits for your approval, which names the lock, and a client of the
  remote profile is refused it. A code written into such a step is read
  for the run and shown nowhere; ha-airlock never writes one into a
  script and never shows a script that holds one. One that names a service
  ha-airlock never calls (a shell command, the Supervisor, a backup, a
  stop of Home Assistant …) anywhere, a template's text included, is
  refused, and no approval opens it; so is one that calls such a script,
  also where it cannot be read whole itself. An approval holds while
  the configuration is the same text: any edit, even of the alias, asks
  again. The in-force view marks the control cell of a scene, script or
  automation your rules let through: the gate decides it at the call by
  what it does as well.
- A dashboard is selected by a rule over *everything* only: no selector
  list reaches it. `dashboard_list` holds the dashboards such a rule lets
  the client read; a rule over a domain, an area or a label lets it read
  none. A change of a dashboard is decided by `configure:dashboard` over
  *everything*, and every entity the dashboard shows or toggles by your
  rules (`docs/changing-configuration.md`, *Dashboards*).
- An external statistic, a series an integration imported that belongs
  to no entity (an id such as `tibber:energy_consumption_home`), is
  selected by a rule over *everything*, over `integrations` naming its
  source, the part of the id before the colon, or over `statistics`
  naming its id (ADR 0044). No other list reaches it, and `statistics`
  reaches nothing else: Home Assistant records no entity, device, area or label for
  it. So a rule over an integration decides its entities and the series
  it imported alike, and a `deny` over the integration closes both. Its
  source is what the integration declares, unchecked by Home Assistant;
  only an administrator or code inside Home Assistant can write one. An
  id can hold what the integration put in it, for example an account or
  meter number (`opower`, `elvia`, `suez_water`): a rule that opens the
  series to a client opens its id too. `external_statistics_list`,
  `external_statistics_read` and `external_statistics_summary` serve
  them; a client of the remote profile
  reads one where a rule naming it selects it, as it reads an entity's.
- A list (`entities_list`, `states_get`, the helper lists, `area_list`,
  `floor_list`, `label_list`, `statistics_list`, `statistics_validate`, `external_statistics_list`) is refused when no enabled rule that
  applies to the client allows `read`, whatever its subject; with such a
  rule it runs. A refused list therefore means "no rule allows reading",
  and an empty list means "everything is denied, or nothing is there". It
  holds only what your rules allow the client to read: each entity, area, floor or label in it is decided on its own,
  and one that is not allowed is left out without notice. `states_get`
  lists a denied entity under `missing`, as if it did not exist. An
  allowed item still shows the ids it refers to, even where a rule denies
  reading them: an entity its area, an area its temperature sensor, a
  group its members. The audit record counts what was left out
  (`omitted`), not which. An entity whose area or device Home Assistant's
  registries do not hold is left out as well, whatever the rules say of
  it: no rule over where it lies can be decided. A call that names it is
  refused.
- A list that cannot be decided item by item runs only where nothing
  would have to be left out: a rule allows its class for `all` with an
  empty `except`, and no rule that applies to the client denies that
  class for anything. That is `logbook_events`, whose entries are not
  one entity each, and, within a helper list, a helper whose entity is
  not registered.
- A tool about no particular object, such as the system log, is selected
  by a rule for `all` only. Creating a helper is selected by `all` and by
  the domain it creates.

## Groups

A call on a group switches its members, so your rules decide the group and
every member of it, and the strictest answer wins (ADR 0058). This holds for a
room or a zone of a Hue bridge, a ZHA group, an MQTT entity that states a
`group`, a group made in Home Assistant, and a group within a group.

- A member that **no rule is about** goes with the group: a rule that allows the
  room is enough to switch the room. Alone the member stays closed.
- A member that a rule **denies** refuses the group.
- A member under the **exceptions** of the rule that lets the group in refuses
  the group too, unless another rule allows that member.
- A member you want to be **asked** about makes the group wait.
- A device that is put into an allowed group later can be switched with it, and
  nothing on the page announces that. Deny what must never be switched.
- The page shows you each member before you approve, and your approval is for
  those: if the group holds another by the time the call runs, it waits again.
- A group that holds a lock, an alarm panel, a garage, door or gate cover or a
  gas valve is held as strictly as that member.
- A Hue gradient light and its segments are one lamp: Home Assistant switches
  all of it with any of them.
- A group is refused where Home Assistant does not state all its members, or
  states one ha-airlock does not control: a group made in Home Assistant or a
  Hue room while it is unavailable, a room of a Hue bridge of the first
  generation, and a group of more than 4 levels or 200 members.
- A light group whose state names its members in `entity_id` is switched on
  and off, and takes no brightness, colour or effect (ADR 0034).
- Some integrations group devices without telling Home Assistant. ha-airlock
  cannot know such a group and decides it as one entity.

## What no rule opens

- ha-airlock's own App. No call controls or changes an entity that lies
  on a device carrying the identifier of ha-airlock's App, whatever a rule
  says; reading it is decided like anything else. ha-airlock asks the
  Supervisor for its App's slug at start. If it cannot, it controls and
  changes nothing at all, and the log says why. Where the rules refuse
  anyway, the refusal is theirs: it does not tell a client that the entity
  belongs to the App.
- An entity of the `hassio` integration, such as an App's switch, which
  starts and stops the App. No call controls one, whatever a rule says,
  and configuration that acts cannot name one for control. Where the
  rules refuse anyway, the refusal is theirs.
- A group whose members cannot all be read (*Groups*, below).
- Entities that act on further entities when they are
  switched: the integrations `flux` (it sets the lights named to it),
  `generic_hygrostat` and `generic_thermostat` (ADR 0011),
  `switch` (a light that wraps a switch, YAML `platform: switch`),
  `switch_as_x`, `template`, `universal` (a universal media player,
  ADR 0025) and `wake_on_lan` (its turn-off runs the owner's script,
  which may act on anything, as a template entity's does; unlike a
  television's turn-on automation, ADR 0025, it is part of the entity
  itself), a group of recipients of messages (ADR 0055), a media player
  grouped with another, and an entity without a registry entry whose
  state lists members. The entities
  they would act on are not decided, so none of them is controlled, whatever
  a rule says. Where the rules refuse anyway, the refusal is theirs.
- The state of a text or a text helper in password mode, which is its
  password (ADR 0033), and of one not known to be in text mode: Home
  Assistant no longer holds it, or states no mode for it (ADR 0049). No client of any profile reads it: `states_get`
  lists it as missing, a scene read leaves it out, its history is
  refused (`secret_state`), the logbook leaves out its entries and those
  its change caused, a file read hides what a scene captured under the
  id of any text, a scene read leaves out a capture that does not itself
  state the mode `text`, and the page shows no state of it in a waiting call. A scene whose
  stored state holds a text's state without the mode `text` is not
  updated or deleted through ha-airlock, as the change journal would
  keep it. A list that
  only names it, such as `entities_list`, still names it. Where the rules
  refuse anyway, the refusal is theirs. A text switched from password mode
  to text mode keeps its old states in the recorder: its history and its
  logbook entries are read only from when ha-airlock saw it in text mode,
  and those of any text only from when it first saw the text.
- A logbook entry from before the entity that holds its id now: one from
  before a removal, another registry entry or a change ha-airlock did not
  hear of is left out, as its history is (ADR 0036, ADR 0042, ADR 0049).
  The state of the entity that caused an entry is taken out where that
  entity has such a time; a remote client is never given it.
- An entity without a registry entry, such as a template switch or a
  generic thermostat written in YAML without a `unique_id`. Home Assistant
  does not say who provides it, so whether it acts on further entities
  cannot be read; where a rule would allow or ask, the call is refused
  (`unregistered`). Give it a `unique_id` and it is decided like any other
  entity. Where the rules refuse anyway, the refusal is theirs.
- A label a rule names, in its `subject` or its `except`, enabled or not:
  no tool changes it, and no label is created while such a label is
  missing in Home Assistant, because Home Assistant gives a new label its
  id from its name. An undo of a change to such a label is refused too.
- An area gets its id from its name as well: no area is created while an
  area a rule names, in its `subject` or its `except`, enabled or not, is
  missing in Home Assistant. Create it there, or take it out of the rule.
  The application is told only that something is missing; the audit log
  names the area or the label.
- Locks, alarm panels, covers of the classes garage, door and gate, and
  valves of the class gas ask at least, even where a rule allows. The
  class is the one Home Assistant shows or the one its entity registry
  holds, either of them, so a class you take away under `customize:` does
  not take the minimum away; a cover or a valve without a class in both is
  decided by your rules alone. The same lock minimum holds for the switch
  behind one of them that you made with "Change device type of a switch"
  (ADR 0050), for
  a setting (an entity of the category `config`) of a device that holds
  one of them, such as a lock's auto-relock switch or its users'
  permissions, for a button on such a device whatever its category, such
  as a car's engine start beside its door lock (ADR 0034), and for a text
  in password mode, whose value would stand in the approval and the
  audit log (ADR 0033). Locking and arming wait as
  unlocking and disarming do (ADR 0024). A client of the remote profile does not control them at
  all, whatever a rule says (`remote_profile`, ADR 0023): the approval is
  given on a page the owner away from home does not see, for a door no
  one is there to watch. Where the rules refuse anyway, the refusal is
  theirs.
- A change of configuration (tier R2, a `configure:<kind>` class) for a
  client of the remote profile, whatever a rule says (`remote_profile`,
  ADR 0023): it is refused before the rules, and nothing waits for an
  approval.
- A system action (tier R3, a `system:<kind>` class, ADR 0018) for a
  client of the remote profile, whatever a rule says; for a local client
  it always waits for an approval, of the call or, for a backup and an App's
  start and stop, by a work session. A
  rule over it is about the whole system: its subject is `all`. See
  `docs/system-actions.md`.
- The title of an integration's entry and the text of its failure
  (`config_entries_list`), for a client of the remote profile: both are
  free text of an integration. It is given the entry's domain, its state
  and the key of the failure's reason. For every client a title that is a
  position is replaced, and a reason's text loses what it quotes and the
  values the integration filled into it; where such a value cannot be
  told apart in the text, the text is replaced whole.
- An entity that tells where someone is, for a client of the remote
  profile, whatever a rule says (ADR 0023): a device tracker, a person, a
  zone (its state counts the persons in it, its attributes name them),
  and a sensor of the proximity integration. A call that names one is
  refused (`remote_profile`), its history and statistics included; a
  list leaves it out, and `states_get` lists it as missing. The logbook
  gives a remote client each entry rebuilt to the time, the entity, its
  state and what caused it, not the cause's state — no message, no name, no trigger text —
  and leaves out an entry about no entity and one whose entity or cause
  is such an entity. A pair of coordinates leaves no result, for any
  client, whichever key it stands under: any pair under a key that names
  a place (`location`, `coordinates`, `origin`, `destination`, `position`,
  `gps` and the like), as text or as a list of numbers, `latitude`,
  `longitude`, and `lat` with `lon`; anywhere else, an entity's state
  included, a pair of which one number has three decimals or more. An
  ordinary pair of numbers, a version, an address and a range stay. Every
  other result loses, for a remote client, the values of the keys under
  which Home Assistant states where someone is — `in_zones`, `persons`,
  `device_trackers`, `gps_accuracy`, `vertical_accuracy`, `altitude`,
  `course`, `speed`, `location`, `location_name`, `origin` and
  `destination` — wherever they stand: a template that copies a
  tracker's attributes, and a travel-time sensor whose origin is a
  person, give the key, never the value. The names are matched whole,
  so `time_zone` stays; a place under another name, unless it is a pair
  of coordinates, is not caught.
  For a local client your rules decide. Presence that other entities
  carry in their state — an occupancy sensor, a geocoded sensor, a
  template that copies a zone — is your rules' to hold back.
- A diagnosis whose text can name where someone is (`trace_list`,
  `trace_get`, `system_log_list`, `repairs_list_issues`) and a config
  entry's diagnostics (`diagnostics_get`) for a client of the remote
  profile, whatever a rule says: an automation's trace says "*person*
  entered *zone*", and the logs carry free text of every integration.
- A raw log (`supervisor_log_read`, `app_log_read`) for a client of the
  remote profile, whatever a rule says: its lines are cleaned, but free
  text from every integration, App and the host cannot be proven clean.
  For a local client it is decided as every diagnosis, by a rule over
  *everything* that allows `diagnose`, which the first rule set has. An
  App is selected by such a rule only.
- The host's hardware and network adapters (`hardware_info`,
  `network_info`) for a client of the remote profile, whatever a rule
  says: they describe the home's installation. Neither returns a serial
  number or an address.
- The log of ha-airlock's own App, by its slug in any case or as `self`,
  whatever a rule says (`own_app`): Home Assistant would serve it.
- The history or statistics of an entity that Home Assistant's entity
  registry does not hold (`history_read`, `statistics_read`,
  `statistics_summary`), refused as
  `unregistered`: the recorder keeps what an entity was after it is
  removed, and with its entry gone no rule over its labels, device or
  area would still match it. Where the rules refuse anyway, the refusal
  is theirs. `statistics_list` and `statistics_validate` leave such
  statistics out, and external
  statistics (an id such as `domain:name`), which
  `external_statistics_list` lists.
  An entity that is registered now is read from the last time
  ha-airlock saw the entity holding its id change (ADR 0036): removed
  (as Home Assistant's event says, or as a read of the registry finds
  it gone), registered under another entry, or registered where it had
  none. The recorder keeps a removed entity's rows under its id, and the
  registry entry gives no sign that tells the two apart: a helper deleted
  and created again under the same name gets, within 30 days, its old
  registry entry back, with the old time of creation. From that time a
  history holds no state before it; where the period starts after it,
  the first state is the last one after it and before the start, at its
  own time, looked for up to 7 days back (ADR 0042); statistics hold the rows that start at or after it, with no
  `sum` (a sensor's sum goes on from its predecessor's) and no `change`
  in the first row; a summary (`statistics_summary`) whose period starts
  before that time is refused, naming the time to start from, and one
  that starts after it has no `change` (ADR 0045). A client of the remote profile reads every entity
  only from when ha-airlock first saw it, and nothing of one it never
  saw, so it never receives a `sum`. A renamed entity keeps the cut of
  the id it left: Home Assistant moves the rows with it. A removal and
  a creation under the same registry entry while ha-airlock was stopped,
  or not connected to Home Assistant's events, leave one trace: the
  entry given back has a new `modified_at`. A read of the registry cuts
  each entity whose entry carries another `modified_at` than ha-airlock
  last read, and that no event of Home Assistant named since, from that
  read on, for every profile (ADR 0042). Until that read, a few seconds
  after a start or after the connection to the events is back, the
  rows are read as they were. An entry edited,
  repaired or described anew by its integration while ha-airlock was
  not listening looks the same and is cut too; the audit log records how
  many were cut (`entity_lineage`), never which. Not held: such a
  restore during the stop for the update to the first version that
  keeps `modified_at`. The states the successor had until ha-airlock next read the
  registry, a few seconds after its creation, are cut with the
  predecessor's. The cut is ha-airlock's clock when it heard or read the change,
  so a clock behind Home Assistant's, or an integration that is slow to
  take its entity's state away, can leave the removal's own row, and in
  the first five-minute row of statistics the predecessor's last value,
  after the cut. The record is
  `entity-lineage.json` in the App's data directory; one that could not
  be read is set aside, and every entity is then read only from the time
  it was begun anew. Without it no history or statistics are read
  (`lineage_unknown`).
- What the catalogue does not have: "allow everything" allows the tools
  in `docs/tools.md`, nothing more.

A refusal of a floor for the remote profile is recorded as
`remote_profile`; its result names the floor — `refused: a change of
configuration`, `a system action`, `a read of configuration files`, `a
raw log`, `a diagnosis whose text can name where someone is`, `a list
whose items cannot be told apart from where someone is` — or the entity
and why. The rule form says when a rule names the profile `remote` with
a change of configuration, a system action or the files: for those it
decides nothing.

## The record

Every change is written to the audit log before the file: an entry with
`event` `rules`, the administrator, and `rules_hash`, the SHA-256 of the file
after the change (`docs/audit-log.md`). A change that cannot be recorded is
not made.

At start the file must hash to the last recorded `rules_hash`. If it does
not — the file was changed or removed outside the page, or there is a file
and no record — or the recorded file is one this version refuses, every
tool call is refused, the refusal is recorded with
the decision `rules_broken`, and the page says why. An administrator then
either, on the page and with a second press,

- **accepts** the stored rules: the page shows them as they would be in
  force, which can differ from the file's text (JSON field names match
  regardless of case, and the last one wins), and the acceptance holds
  only for exactly that file. A file that cannot be used is shown as it
  is and cannot be accepted; or
- **resets** them to "Read everything".

Both are recorded like a change.

The audit record of every tool call names its `decision` — `allow`, `ask`,
`deny`, or the check that refused it besides the rules — before them,
whatever the call names (`halted`, `rate_limited`, `rules_broken`,
`own_app_unknown`, `invalid_arguments`, …); where the rules would let the
call go on (`own_app`, `forwards`, `unregistered`, `lineage_unknown`, and `unresolved` for an
area that does not exist, as the subject or where an entity moves, and
for a move of an entity without a registry entry); or in the plan of a change
(`rule_label`, …) — and under
`rules` the ids of the rules that set the effect. A refusal by the rules
does not tell a client what Home Assistant holds about what it named: a
group, an entity of the App, one without a registry entry, one that does
not exist and an area that does not exist are refused alike. The reverse does
not hold: under a rule that allows *everything* beside one that denies a
label, an area, a device or an integration, a call that names a denied
entity is refused by the rules, and one that names an entity Home
Assistant does not hold is told so. A deny keeps an entity out of lists,
not from a client that guesses its id; to hide that it exists, allow by
label or area instead of everything. A registry
that cannot be read refuses the call as `unresolved` before the rules. Which rule set was in force is the last `rules` record before it.

## Seeing what is in force

The view **Access → What applies** shows, for one approved client,
what the gate decides for every entity Home Assistant knows: those with a
registry entry, disabled ones included, and those that have only a state.
The client's profile is the one its grant was approved with; a client
whose grants differ in profile is not shown. Each entity has one cell per
class of call that can name it: `read`, `control`, `configure:entity`,
`configure:helper` for the entities of the helper domains,
`configure:scene` for scenes, `configure:script` for scripts and
`configure:automation` for automations. A cell gives
the effect, the rules that set it, whether no rule matched, whether the
minimum for locks raised it, and the check that stops the call besides the
rules: `own_app_unknown` before them, `own_app`, `forwards` and
`unregistered` only where the rules would let the call go on — under no
rule, a group or an entity of the App shows the rules' `deny`. Above the table,
`list_runs` says whether a list that is filtered item by item, such as
`states_get` or `entities_list`, runs for the client at all; a list that
cannot be filtered, such as `logbook_events`, runs only where no rule
denies anything to the client, which this field does not show.

The cells are decided by the gate's own decision for a call that names
the entity, from the rules in force and Home Assistant's registries read
for the request; nothing is cached. The `read` cell is the decision for
an item of `states_get`; where a floor no rule opens leaves the item out,
the cell names it instead of a bare `deny`: `secret_state` for a text in
password mode, `presence` for what tells where someone is, for the
remote profile (ADR 0036). What a cell cannot show: a call refused for its
other arguments, a client over its rate limit, and the kill switch, which
the status shows. A change of configuration that a cell shows as `ask`
still needs your approval. Clicking an entity shows every rule that
counts for it per class, and what the rules select on: its devices, area,
floor, labels, device class, integration and category.

The page reads it as JSON from `api/v1/clients` (every grant; the view
offers each client and profile once),
`api/v1/in-force?client=&profile=&class=&effect=&area=&floor=&domain=&label=&q=&group=&after=&limit=`
and `api/v1/explain?client=&profile=&entity=`. `profile` names the
grant the view is decided for, one the client holds (another is refused
as an unknown application, 404); where it names none,
the client's grants must all be of one profile, and a client that holds
both is refused (409) until one is named. The in-force view answers in the
shape every list of the page answers in: `items` (the rows), `total`,
`next` and `facets`. Every entity is decided for `class` (`control` when
it names none; `read`, `control` or `configure:<kind>`), so the `effect`
facet counts allow, ask and deny over the whole list; an entity the class
cannot name has no effect there. `effect`, `area`, `floor`, `domain` and
`label` select rows, each repeatable (any value of one selects, all of
them must); `q` searches the entity id and its name; `group` (`area` or
`domain`) orders the list by that value first, entities without an area
last. `limit` rows (50 when it names none, at most 200) follow the entity
`after`, with `next` naming the cursor of the next page. The facets name
areas, floors and labels beside their ids. Each row carries the entity's
name, area with its name, floor, labels and the decision for every class
that can name it; `areas` lists every area by id and name. Rules decide
on ids only. When Home Assistant or the rules cannot be read, or one entity
cannot be placed, the answer is an error and no rows.

The rule editor names the values of a selector by what Home Assistant
calls them, read from `api/v1/names?kind=&q=&ids=&limit=`. `kind` is one
list of a selector (`entities`, `domains`, `devices`, `areas`, `floors`,
`labels`, `device_classes`, `integrations`, `entity_categories`,
`statistics`); each value comes with its name and the number of entities
a selector holding only that value would match, counted as a decision
resolves an entity. An external statistic is no entity: each counts
none, and the form shows no count for them. An integration also carries
`series`, the number of external statistics whose source it is (absent
where there are none), so a source that imports series and no entity is
offered and known.
`q` keeps the values whose id or name contains it; `ids` returns exactly
those values, each marked `known` or not, so a rule that names something
Home Assistant no longer has shows it. Enter in the field takes the text as
typed; an offered value is taken by a click, or with the arrow keys and
Enter, and the form says when more match than it offers. Floors and labels are read from
their registries, so one that nothing carries yet is offered too. The
names are shown only: a rule holds ids, and the decision reads ids.

## What a change in Home Assistant opened

A rule over an area, a floor, a label or a domain reaches what Home
Assistant puts there later. ha-airlock watches the entity, device, area,
floor and label registries and says which entity such a change opened.

- **When it reads.** ha-airlock subscribes to the registries' events. An
  event is only a trigger: two seconds after the last one of a burst, and
  at most thirty seconds after the first, it reads every entity afresh,
  as **What applies** does. It also reads every hour, which sees entities
  without a registry entry (they fire no registry event). After a lost
  connection it subscribes again and reads everything: what changed
  meanwhile is seen then.
- **What it compares.** Each entity as it is now with the baseline: what
  the selectors read of it and what the gate reads besides (whether it
  forwards to other entities, whether it is ha-airlock's own App), as an
  administrator last accepted it, and the id of its registry entry. Both
  are decided under the rules in force now, for every approved client and
  every class that can name the entity. An entity is **opened** where the
  effect now is looser than before: allow over ask, ask over deny. A new
  entity, or another object under an old entity id, was denied
  everything before; it is noticed for control and configuration, not
  for reading, which a rule such as "read everything" grants every new
  entity on purpose. A move, a label or an area moved to a floor is
  noticed for reading too. A change that opens nothing (a rename, a tightening)
  moves the baseline silently. A change of the rules opens nothing by
  itself: both sides are decided under the same rules. While no client is
  approved, as after a restore, the baseline stays where it is: what
  changed meanwhile is compared, and listed, once a client is approved.
- **What it shows.** A card on the page's start view, above the card of
  what ha-airlock wrote, lists each opened entity with the
  client, its profile, the class, the effect before and now and the
  rules that decide it now, read afresh when the card loads. An entity
  moved back to where it was leaves the list by itself. One the rules
  open nothing of any more (a deny added, a rule switched off) is hidden
  while they do, and comes back with a rule that opens it again: a
  change in Home Assistant is accepted only by an acknowledgment. The first time an entity is found opened, the audit log
  records `registry_opened`, and Home Assistant shows one notification,
  *ha-airlock*, that names nothing and goes away when nothing is pending.
- **Acknowledging.** Per entity or all shown. Each names the state it was
  shown in; if the entity changed again meanwhile, nothing is
  acknowledged and the card reads the list again. An acknowledgment moves
  the baseline and is recorded as `registry_acknowledged` with the
  administrator.
- **When it cannot tell.** The card says "nothing opened" only while the
  subscription holds and the last read succeeded. While ha-airlock cannot
  tell its own App's entities apart (the Supervisor did not name its
  slug), nothing is compared and nothing accepted: the card says so. Otherwise it shows
  whether the connection is lost (since when) or the registries could not
  be read, with the reason. An entity whose area or device the registries
  do not hold cannot be compared: it is skipped, keeps its baseline and is
  counted (`skipped` in the watch's state), and the others are compared. A
  first start, or a baseline file that cannot
  be read, takes Home Assistant as it is as the baseline and records
  `registry_baseline` with the reason; an unreadable file is kept beside
  it as `registry-baseline.json.unreadable`.

The baseline is `registry-baseline.json` in the App's data directory. The
gate never reads it: every call is decided by Home Assistant as it is at
that moment. The page reads it as JSON from `api/v1/opened` and
acknowledges with `api/v1/opened/acknowledge`; the status carries the
watch's state and the number pending, from memory.

## Testing a call

The view **Access → Test a call** takes an approved client, a tool of the
catalogue and its arguments as JSON, and says what the gate would do with
that call now. The gate passes the call's own steps up to the approval:
the tool, the rules over the subjects as Home Assistant's registries
place them, the checks of the arguments, and for a change of
configuration its plan, which reads what is there now, and the checks on
the plan. So the answer covers what a cell of "What an application may do" cannot: an
`area_id` that moves an entity into an area a rule denies, a tool of the
wrong domain, a helper kept in YAML, a label a rule names.

The answer gives the effect and the rules that set it, the check that
stops the call (`stop`), the refusal its audit record would hold
(`refusal`), whether it would wait for your approval
(`needs_approval`; every change of configuration that is not refused
does), whether the open work session gives that approval, so that the
call would run (`in_session`), and the object a change would change. For a list, `filtered`
says that the filter decides its items after it runs: the effect then
says only whether the list runs, and the record will name the rules that
decided the items, or `filtered` where items were left out. Nothing runs: no service
is called, Home Assistant is sent reading commands only, no approval is
parked, the client's rate limit and the work session's numbers are not used and nothing is written to the
audit log. Not foreseen: the client's rate limit and the number of its calls
already waiting, whether you approve or denied this very call before, whether the tool or the write then
fails, and what a list's filter leaves out. While the kill
switch is engaged, `halted` says so; the rest is what the call meets once
it is released.

The page reads the tools from `api/v1/tools` and sends
`{"client", "profile", "tool", "arguments"}` to `POST api/v1/what-if`, the
profile as for the in-force view; the arguments
must be a JSON object, and a field the page does not send is refused. They
are sent as typed, so a number keeps all its digits. This view and "What an
application may do" are read again when the rules in force change and when
they are shown again: the application, the tool and the arguments entered
stay, and an answer goes or is asked for again.

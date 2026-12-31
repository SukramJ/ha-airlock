# Letting an application change configuration

An approved application can ask to create, change or delete helpers:
toggles (`input_boolean`), buttons (`input_button`), numbers
(`input_number`), texts (`input_text`), dropdowns (`input_select`), dates
and times (`input_datetime`), counters (`counter`) and timers (`timer`);
areas, labels and entities in the registries; scenes made in Home
Assistant's scene editor (*Scenes*, below); scripts made in its
script editor (*Scripts*, below); automations made in its automation
editor (*Automations*, below); and dashboards (*Dashboards*, below).
Nothing else of Home
Assistant's configuration can be changed through ha-airlock today. A text helper in the password mode holds a secret: its
configuration is not shown to an application, it is neither changed nor
deleted, and none is created. A change never runs without your
approval: you approve it looking at what is there now beside what is
asked for, or you open a work session and look at what it changed
afterwards (*A work session*, below).

This is off until you switch it on.

## Switch it on

A rule with the class `configure:<kind>` opens a kind of configuration
(`docs/rules.md`): `configure:helper` for the helpers, `configure:area`,
`configure:label` and `configure:entity` for the registries,
`configure:scene` for scenes, `configure:script` for scripts,
`configure:automation` for automations, `configure:dashboard` for
dashboards. Its effect is
`ask` or `deny`; `allow` is refused when the rules are applied, because
configuration is never changed without your approval, of the change itself
or by a work session. For example, to let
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

The approval of a creation names the entity id Home Assistant will give
the helper, which it makes from the name: an automation can name an id
nothing has yet, and acts on the new helper from the moment it is there.
For a name ha-airlock cannot turn into the id as Home Assistant does, one
in another script than the Latin one for example, the card says so
instead. If another helper takes that id between the approval and
the creation, the result names the one it got. The approval of a
change says when it can move the helper's present value: an option that
goes, a narrower limit, another pattern, a date or a time that is dropped
or added. The approval of a deletion lists the automations, scripts,
scenes, groups and persons that refer to the helper.

A name or a text an application writes holds only characters that are
seen where they are shown; an emoji is one. What an object holds already
may stay. An area's picture is an uploaded image or a file under
`/local/`, or the one the area has.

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
  lock, no alarm panel, no garage, door or gate cover, no gas valve, no
  setting of a device that holds one, no text in password mode, and no entity
  Home Assistant does not know;
- every entity it names is decided for `control` by your rules, as if the
  application switched it now, and a group with each of its members
  (`docs/rules.md`, *Groups*). One that is denied, that no rule allows
  (a member goes with its group there), that passes control on to others or that belongs to
  ha-airlock's own App refuses the whole scene;
- a media player is set only to what a tool may set: a `source` the
  player's `source_list` holds now, as `media_player_select_source`
  allows, a `sound_mode` its `sound_mode_list` holds now, a
  `volume_level` that is a number and an `is_volume_muted` that is true
  or false (ADR 0034). `media_content_type` and `media_content_id`, which
  Home Assistant reproduces through services no tool calls, are refused,
  whatever state the player is set to. A player's other attributes are
  kept as written; Home Assistant does not apply them;
- every other entity too is set only to what a tool may set (ADR 0032):
  a state or an attribute counts as the service Home Assistant calls
  for it when it activates the scene, and is refused at its place where
  no control tool calls that service, or sends that key with it. So a
  thermostat's `preset_mode`, `fan_mode` or `swing_mode`, a fan's
  `direction` or `oscillating` and a cover's `current_tilt_position`
  are accepted, and so are a counter's, a timer's, a text's, a date's,
  a `number`'s, a `select`'s, a remote's, a vacuum's and a water
  heater's state with a timer's `duration`, a vacuum's `fan_speed` and a
  water heater's `temperature` and `away_mode` (ADR 0033); but no alarm
  panel `triggered` or `armed_custom_bypass`, and no thermostat
  `target_temp_high` or `target_temp_low`. A number helper's and a
  `number`'s state is a plain decimal, a counter's whole digits, a
  date's one of the helper's three forms (`2026-12-20`, `08:30:00`,
  `2026-12-20 08:30:00`), a timer's `duration` hours, minutes and
  seconds such as `0:05:00`, and an `away_mode` `on`, `off`, `true` or
  `false`, as the tools send them. An attribute is checked whatever the state; a
  `null` is read as Home Assistant reads it. An entity of a domain whose
  integration ha-airlock has not read (a custom integration's) is
  refused, and so is a state Home Assistant's code for the domain does
  not name, such as a vacuum's `error`: ha-airlock cannot say what a
  version that knows it would do. `unknown` and `unavailable` are kept.
  A scene that holds such a state waits for you when it is run, where its
  content is read;
- a dropdown helper's `options` are accepted only where they equal the
  helper's own, in their order: Home Assistant would replace the
  helper's list with them.

Even a change of the name alone is checked over every entity of the
scene, because Home Assistant stores the scene whole. The application is
told where its scene was refused, not why; the audit log says why.

The approval card lists every entity with the rules that decided it. Home
Assistant reloads every scene when one is written, gives an `id` to
scenes in `scenes.yaml` that lack one, and writes the file anew, so
comments in it are lost; the card says so. Undo of a creation deletes the
scene, undo of a change writes the earlier scene back.

## Scripts

`script_create` creates a script in Home Assistant's script editor under
the `object_id` the application gives, so the card names its entity
`script.<object_id>` before anything is written; `script_update` changes
one: its name, icon, description, mode or its whole sequence. A script of
another integration is not changed, and ha-airlock has no tool that runs
a script. `script_list` and `script_get` read them.

Once written, a script runs for anyone who may run scripts in Home
Assistant, with whatever data the caller passes. So the whole script, as
the write would leave it, is checked before you are asked, and again when
the approved call is repeated:

- it holds no template anywhere, so the data a caller passes reaches
  nothing, and no key at the top beyond `alias`, `icon`, `description`,
  `mode`, `max`, `max_exceeded` and `sequence`;
- each step is one of: a service call, a condition (`state`,
  `numeric_state`, `time`, `sun`, `zone`, `trigger`, `and`, `or`, `not`),
  `if`, `choose`, `repeat`, `parallel`, `sequence`, `delay`, `stop`, and
  `wait_for_trigger` with the triggers of *Automations* below. Events,
  devices, variables, scenes and `wait_template` are refused;
- a service call is one the control tools make (`docs/tools.md`), with the
  data they send, or `notify.send_message` (*Messages*, below); its entities are in `target.entity_id` or in an
  `entity_id` beside `action` (not both) and of the service's domain, and its `data` names no entity. A service ha-airlock
  never calls (a shell command, a Python script, the Supervisor, backups,
  restarting Home Assistant) is refused whatever the rules say;
- it names no entity of `script`, `automation`, `scene` or `group`, no
  lock, no alarm panel, no garage, door or gate cover, no gas valve, no
  setting of a device that holds one, no text in password mode, and no entity
  Home Assistant does not know, also not in a condition;
- every entity a service call switches is decided for `control`, every
  entity a condition or a `wait_for_trigger` reads for `read`, by your
  rules. One refusal refuses the whole script.

The approval card lists every entity with what the script does with it
(switch or read) and the rules that decided it. Home Assistant reloads
its scripts when one is written: runs of that script in progress are
stopped, others keep running; `scripts.yaml` is written anew and loses
its comments. The card says so. Undo of a creation deletes the script,
undo of a change writes the earlier script back.

A code for a lock or an alarm panel is never written through ha-airlock
(ADR 0027). Where you wrote one into a script or an automation in Home
Assistant, a change that would replace the step holding it is refused,
and so is its deletion: the journal would keep the code and the change's
undo would write it back. A code under a key such as `code` or `pin`
anywhere in what an application writes is refused as well, so that you
never approve what the page hides. On the page, in an approval, the list of
changes and the written view, a code in a script or an automation shows
as `[redacted]`.

The mark `[redacted]` is no value. An application that reads an object with
a removed value and writes it back would put the mark in the value's place,
so a change that brings the mark in is refused. A text that holds it in Home
Assistant already may stay.

`script_get` shows the sequence only where the check reads it and every
entity it names is one your rules let the application read and none is
under the lock minimum (a lock, an alarm panel, a garage, door or gate
cover, a gas valve, a setting or a button of a device that holds one, the switch one is made of, a text in
password mode); otherwise the sequence is left out whole and the answer
says `sequence_withheld`.
Most scripts made in the editor use templates or devices and are read
without their sequence.

### Messages

A script or an automation may send a message with `notify.send_message`
(ADR 0055). ha-airlock has no tool that sends one directly.

- The recipients are `notify` entities, each decided for `control` by your
  rules. A group of recipients is refused; name its members.
- The data is `message`, which is required, and `title`. Both are fixed text:
  a template is refused, and so is a character you would not see, such as
  one that turns the direction of the text around, anywhere in the script or
  the automation.
- The approval card names every recipient, "to send it a message", and shows
  the whole text.
- Services named after a recipient (`notify.mobile_app_…`),
  `notify.notify` and `notify.persistent_notification` are refused.

A message can leave your house, by e-mail for example. A script you wrote
that sends one runs without asking where your rules allow everything in it,
recipients included. To be asked each time, set a rule with `ask` for
`control` over the domain `notify`; for applications of the remote profile it
must name that profile.

## Automations

`automation_create` creates an automation in Home Assistant's automation
editor; ha-airlock chooses its key, 32 random hexadecimal characters, and
Home Assistant names its entity after the name. `automation_update`
changes one: its name, description, mode, or its whole list of triggers,
conditions or actions. An automation without an id in
`automations.yaml` is not changed, and ha-airlock has no tool that
switches an automation on or off or triggers it. `automation_list` and
`automation_get` read them.

Once written, an automation runs by itself whenever one of its triggers
fires, without a user and without ha-airlock, and a new one is switched
on at once. So the whole automation, as the write would leave it, is
checked before you are asked, and again when the approved call is
repeated:

- no key at the top beyond `alias`, `description`, `mode`, `max`,
  `max_exceeded`, `triggers`, `conditions` and `actions`. `id` (it would
  store the automation under another key), the old keys `trigger`,
  `condition` and `action` (Home Assistant renames them in what it
  stores), `use_blueprint`, `variables`, `trigger_variables` and
  `initial_state` (whether an automation is on is yours) are refused;
- each trigger is one of `state`, `numeric_state`, `time`,
  `time_pattern`, `sun`, `zone` and `homeassistant`, with the keys Home
  Assistant gives that platform, its platform under `trigger` or
  `platform`; an object `{"triggers": [...]}` groups triggers one level
  deep. Every other trigger — webhook, event, MQTT, device, template,
  conversation, tag, calendar and every key with a dot such as
  `sun.sunrise` — is refused, and so are `variables`, `options` and
  `target` in a trigger. An entity is given by its entity id, never by
  its registry id;
- its conditions and actions are checked as a script's (*Scripts*,
  above), templates refused anywhere;
- every entity a trigger watches — `entity_id`, an entity as `above` or
  `below`, an entity in `at`, a zone — is decided for `read`, with the
  lock minimum; every entity an action switches for `control`. One
  refusal refuses the whole automation.

The approval card lists every entity with what the automation does with
it and the rules that decided it, and notes that the automation runs by
itself, that a new one is on at once, that a change stops its runs in
progress while other automations keep running, and that
`automations.yaml` is written anew, loses its comments and gives an id
to every automation without one. Undo of a creation deletes the
automation, undo of a change writes the earlier automation back.

### Deleting a scene, a script or an automation

`scene_delete`, `script_delete` and `automation_delete` take the entity
alone. A rule that opens the kind (`configure:scene`, `configure:script`,
`configure:automation`) for the object decides the call, and the stored
configuration is decided as a write of it would be: every entity it
names, with the lock minimum, by your rules. An application deletes only
what it could have written; an object the check cannot read — a template,
a device trigger, a blueprint — is yours to delete in Home Assistant. A
refusal does not tell the application where the reason lies; the audit
log does.

The approval card shows the stored configuration as rows that go, each
entity it names with the rule that decided it, what Home Assistant keeps
beside the object (its entity id, registry id, labels, area, name, icon
and, for an automation, whether it is on) and what refers to it: the
automations, scripts, scenes, groups and persons Home Assistant's search
finds for the entity. Nothing that refers to it is changed; a script's
callers fail once it is gone.

Undo creates the object again under its key with the recorded
configuration. Home Assistant gives the rest back by itself for 30 days:
the entity id while it is free, the labels and the area while they still
exist, the name and the icon, and for 7 days whether an automation was
on. ha-airlock writes none of it: it reads what came back, and the page
and the audit log name each field that differs. Undo is offered for 29
days, and for 6 for an automation that was switched off, so that it
cannot come back on; later the list says `expired` and shows the
recorded configuration, which you can create again by hand. It is
refused while the key is taken again or another object holds the entity
id.

`automation_get` shows triggers, conditions and actions only where the
check reads them and every entity they name is one your rules let the
application read and none is under the lock minimum; otherwise all three
are left out together and the
answer says `content_withheld`. An automation that uses a device
trigger, a template or a blueprint is read without them.

## Dashboards

`dashboard_create` creates a dashboard in the sidebar under a new URL
path, with its title and its views; `dashboard_update` changes its
title, icon, and whether it is shown in the sidebar and to
administrators only; `dashboard_save` replaces all of its views;
`dashboard_delete` deletes it with its views. `dashboard_list` and
`dashboard_get` read them. A dashboard is named by its URL path as
`dashboard_list` gives it, such as `airlock-energy`; a new one needs a
hyphen in it. The default dashboard is reached only where Home Assistant
lists it as `lovelace`, never by leaving the path out. A dashboard is selected only by a rule for `all`
(`docs/rules.md`): open them with `configure:dashboard` over
`{"all": true}`.

A dashboard acts later, when someone opens it and taps a card, on that
person's connection and without ha-airlock. So ha-airlock writes
dashboards in one shape only, and writes every action of every card
itself:

- views of the type `sections` (grid sections of cards) or `masonry`
  (cards); a title, a path, an `mdi:` icon;
- three cards: `heading` (a text, `title` or `subtitle`, an icon),
  `tile` (one entity, a name, an icon, a theme colour, vertical or not)
  and `entities` (a title and rows of entity, name and icon);
- no action, no feature, no custom card, no `visibility`, no badge, no
  background, no strategy, no resource and no template mark anywhere.
  Every tap, hold and double tap does nothing, except where a tile asks
  for `"control": "toggle"`: then a tap on its icon toggles its own
  entity, which must be a light, a switch or an `input_boolean`. Home
  Assistant's frontend takes a hold on that icon as a tap and a double
  tap as two taps, so they toggle the same entity too.

Every entity a dashboard shows is decided for `read`, and an entity a
tile toggles also for `control`, for the application that writes it,
with the lock minimum; one refusal refuses the whole dashboard. The
approval card lists every entity with the rule that decided it, and
notes that everyone who opens the dashboard sees it and that "for
administrators only" hides it from the sidebar only: any user of Home
Assistant can read a dashboard's configuration.

What ha-airlock cannot read it neither shows nor writes over:

- `dashboard_get` returns the views, in the form `dashboard_save`
  takes, only where they are exactly what ha-airlock would write and
  every entity in them is one your rules let the application read;
  otherwise it returns the dashboard's fields with `content_withheld`.
- A dashboard whose stored views ha-airlock cannot read — one you
  built with other cards in the editor, a map dashboard — is neither
  saved over, changed nor deleted; the application is not told why, the
  audit log says why.
- A dashboard defined in Home Assistant's files (`mode: yaml`) is
  listed and never read or written: Home Assistant fills in `!secret`
  values when it reads one.
- Dashboard resources — the code a custom card loads into every
  viewer's browser — are not reachable by any tool, whatever the rules
  say.

Home Assistant keeps no version of a dashboard: ha-airlock reads the
views again immediately before it saves and writes nothing when they
changed since you approved, but an edit in the dashboard editor in the
moment between that read and the save is overwritten (ADR 0017, *Known
weakness*).

Undo of a save writes the earlier views back; where the dashboard had
none, it saves empty views: Home Assistant's own dashboard editor also
removes a configuration by saving one (the default it generates), not
by deleting it; the page says so before the
undo's second press. An earlier change of the same dashboard can still
be undone after it, as long as no later change of the dashboard stands. Undo of a change of the fields sends the
earlier fields, undo of a creation deletes the dashboard, and undo of a
deletion creates it again under its URL path with its views; it is
refused while another dashboard holds that path. Each undo is refused
when the dashboard has changed since.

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

## A work session

Several changes in a row need not be approved one by one. In a work session
one application does what you tick without asking you each time (ADR 0057). You open it on the page, in the view **Approvals**; no
application can open, extend or ask for one.

You choose the application, which has to be approved with the profile
`local`, how long the session lasts (30 minutes, at most 120), how many
calls it covers (30, at most 60), and what it covers. Nothing is ticked
beforehand:

| Ticked | Runs without a click of its own |
| --- | --- |
| Helpers, areas, labels and names | creating and changing them; deleting what the session created and nobody changed since |
| Dashboards | creating and changing them; deleting what the session created and nobody changed since |
| Scenes, scripts and automations | creating them (5 automations, at most 10); changing and deleting what the session created and nobody changed since |
| Existing scenes, scripts and automations too | changing and deleting those that were there before (10 objects, at most 20) |
| One backup | `backup_create`, once |
| Apps, each named | starting, stopping and restarting the Apps you chose, ten times in all; never ha-airlock itself |
| Switching what your rules ask about | controlling an entity directly where a rule asks |

What a session writes goes on working after it ends. With **Existing … too** an
application that was misled can take the point out of an automation that
protects your home, and you see it only in the review. App actions, the backup
and direct control cannot be undone.

What somebody changed only in Home Assistant's entity registry (a helper's
name there, its area, its labels) does not count as changed. Your rules stay in force and are asked first: a session opens nothing a rule
denies or no rule matches, and every change is checked and recorded as always.
These still wait for you, whatever is ticked:

- installing an update and restarting Home Assistant;
- running a scene or a script, and triggering or switching an automation;
- a scene, a script or an automation that acts on an entity a rule asks about,
  also where **Switching what your rules ask about** is ticked, because it goes
  on after the session;
- a script or an automation that sends a message;
- creating something whose entity id your configuration already names, because
  that configuration uses it from then on;
- deleting a helper, an area, a label or a dashboard that was there before the
  session;
- the control and any change of a lock, an alarm panel or another entity that always asks;
- giving an entity an area, or an area a floor;
- a new name for an entity whose control waits for you under any rule, a new
  name in the entity registry for a scene, a script or an automation, and for an area your rules name;
- the settings of a helper whose control your rules do not allow the
  application, unless the session created it;
- a dashboard that acts on an entity a rule asks about.

While it is open, every view of the page shows a bar with the application, what
it covers, the time and the calls left, and **End now**, and Home Assistant
shows a notification. The view **Approvals** lists what it does as it comes.

It ends when its time or 15 minutes without a covered call are up, when you end it or
deny a call of that application, after five refused writes, when ha-airlock is
halted or restarted, when the rules are changed, and when the application's
access is revoked or given another profile. Once it has covered as many
calls as you allowed, one that failed included, the next one waits for you.

Then look at what it did: the view **Approvals** lists every change with
its difference and an undo, scenes, scripts and automations first, and below
them the calls no undo takes back, as the audit log holds them. **Undo everything** undoes every change, newest
first. What was changed since then is not undone and stays on the list; an
object that was created and deleted again is gone already and stays so. The
notification stays until you press **I have looked at it** (a restart of Home
Assistant removes it), and no other session opens before that.

The page reads the session from `api/v1/session` and sends
`{"client", "scope", "numbers"}` to `POST api/v1/session/open`: `scope` holds
`registries`, `dashboards`, `acting`, `existing`, `backup` and `control`, each
true or false, and `apps`, a list of slugs; `numbers` holds `minutes`, `writes`,
`automations` and `existing`. `GET api/v1/session/apps` lists the Apps there are,
and `GET api/v1/session/acts?session=…` the calls no undo takes back. It sends `{"session"}` to `api/v1/session/end`,
`api/v1/session/undo` and `api/v1/session/acknowledge`. "Undo everything"
answers with the number of changes undone (`undone`), not undone (`left`), and
undone with something Home Assistant did not give back (`differs`); after two
minutes it starts no further undo and counts the rest as `left`.

## What is recorded

- Every call is in the audit log; a change is announced there before it
  is made, and its outcome names the announcement (`docs/audit-log.md`).
  For a change that ran, the outcome names
  the entry in the journal of changes and carries the hashes of the
  configuration before and after, not the configuration.
- The journal of changes, `/data/changes.json`, holds the configuration
  before and after, unredacted, so that a change can be taken back. It has
  200 places, and 100 more for deletions that were made and not undone, so
  that other changes push no deletion out; in both the oldest go first. Of a
  scene, a script or an automation it keeps the change that stands, the ten
  made before it and the first, however old they are. The changes of the
  newest work session are kept whole, beyond the places if need be. A change is written there before it is sent to Home
  Assistant; if that fails, the change is not made.

## Take a change back

The ha-airlock page in Home Assistant shows the changes under
**Activity → Changes**, with a search, filters by kind, client, tool and
state, and saved filters.
It lists every change the journal holds,
newest first, each with what was there before and after, field by field,
titled by the object's name before and after where the recorded states
carry one. The page reads them from `api/v1/changes` in the shape every
list of the page answers in (`items`, `total`, `next`, `facets`), 25 at
a time (`limit`, at most 200); `after` names the change after which a
page starts and `next` the cursor of the next page (absent on the last).
`session` holds the work session a change was made in.
`kind`, `client`, `tool`, `session` and `state` (`made`, `failed`, `undone`,
`unconfirmed`, `restored`) select changes, each repeatable, and `q` searches the
tool, the client and the object with its names; `total` and `facets`
count the whole journal, each facet leaving out its own selection.
`cut` says how many changes that could have been undone the journal let go
to keep to its places, and when the last went; the page says so above the
list.
**Undo** sends the change's id
to `api/v1/changes/undo`. It takes a second press: the first says what
the undo does in Home Assistant (deletes what the change created, or
restores what it changed), the second sends it.
**Undo** writes "Before" back:

- a created helper is deleted;
- a changed helper gets its earlier configuration;
- a deleted helper is created again under the id it had, so that Home
  Assistant gives its entity back: the entity id, the labels, the area,
  the name and the rest, which your rules select by. The page shows them
  with the deletion, and names after the undo what did not come back. A
  helper that would get another entity id, or that cannot be given its
  configuration, is deleted again and the undo fails. From 29 days after
  the deletion on, the undo is not offered: Home Assistant keeps a deleted
  entity for 30. For a helper deleted by a version that did not record
  what belonged to it, the page says so; the undo creates it under its
  name and keeps it only if it gets the entity id it had.

An undo of a helper's or an entity's change also compares which object it
is: where the entity id stands for another one by now, nothing is written.
Changes recorded by earlier versions do not carry this and are undone as
before.

Undo works only if the helper is still as "After" shows it. "After" in
this list is what Home Assistant held once the change was made, read
back by ha-airlock; where Home Assistant fills in a default, it shows
more than was asked for. If someone
has changed it since, nothing is written and the page says so.

The list checks this for the changes it shows, made and not undone, by
the same reading the undo makes, and it only reads. It offers the undo
where the object is as the change left it, and names why it does not
otherwise: the object has changed since, Home Assistant does not find
it any more, it is still in use, it is a label the rules name, the rules
cannot be read, or the change cannot be taken back as the object is now
(also where its "Before" holds a code, which an undo would write: a
version before 0.81.3-dev did not refuse such a change; the refused undo
is `change_not_undone`). Where Home Assistant could not be read,
the undo is offered and the list says the check failed. The undo reads
again when you press it, so it never writes what it has not just
compared. Every write, of a change and of an undo, reads the object once
more directly before it is sent: if someone edited it since, nothing is
written.

Only an administrator can undo, on this page. An application cannot: if
it wants a change back, it asks for the opposite change and waits for your
approval. Undo also works while the kill switch is engaged. Every undo
that reached Home Assistant, and every one refused after the rules or
Home Assistant were read, is in the audit log with your user: an undo
made as `change_undone`, one refused before it wrote as
`change_not_undone`, and one whose write failed as `change_undo_failed`.
An undo that writes is announced in the audit log before it is sent; one
the log cannot take is not sent, and the page says that nothing was
changed (`docs/audit-log.md`); once the log takes no more records after
a failed write, the page says instead that ha-airlock must be restarted. An undo of a change the journal does not hold, that was not
made or was undone already is refused without an audit record, and so
is one pressed while another undo or forget is still running: it waits
for that one up to the server's timeout (30 seconds), then says another
is running; the App's log notes it with your user. The journal records an undo with your user
id and the name Home Assistant shows for you, and the card names you by
that name.

A change whose write failed is listed as "not made" and has nothing to
undo. A creation Home Assistant accepted whose entity has not appeared,
for example because it does not load `scenes.yaml`, `scripts.yaml` or
`automations.yaml`, is
listed as "written, but not confirmed": it was made, and undo deletes it
by its key. So is a helper creation whose answer from Home Assistant was
lost, or an error, where Home Assistant stored the helper all the same:
ha-airlock reads the helper list before the creation and takes the one
helper added since that holds every field asked for as the one it
created; it is read back like any creation. Where it cannot tell that
helper (the list cannot be read, several new helpers match, or a new one
matches none, as a timer whose duration Home Assistant stores
reformatted), the change is listed as not confirmed without a key, and
undo cannot find it: check the helpers in Home Assistant and delete the
one that was created by hand. A creation that never reached Home
Assistant is listed as not made.

A change that went to Home Assistant and got no answer — the call timed
out, the connection broke, or the server stopped while it ran — or one
answered with an error that does not say that nothing was stored, may have
been made. It is listed as not confirmed, with "it may have been
written", never as not made, and the audit log closes it as
`outcome_unknown` (ADR 0016). Undo takes it back if Home Assistant holds
what the change asked for. If the write did not land, the undo writes
back what Home Assistant already holds, or, where the state after could
not be read, is refused. A creation whose answer
was lost, of an area, a label or another registry object, has no key on
record: check it in Home Assistant. The same holds for a change left
running when the server stopped: at the next start it is listed as not
confirmed. An undo whose answer was lost is recorded the same way, and
the change stays listed as made.

Home Assistant keeps a deleted entity's registry entry for 30 days, and
a creation under the same key gets it back: its labels, area, device
class, entity id, name, icon and the rest. The key of a script is its
`object_id`, that of a helper the slug of its name; both are the
application's choice. So every creation is read back once it is made.
Where the entity's entry is not what a fresh one holds, or cannot be
read, the creation is taken back at once: the application gets an
error, the change is listed as undone by `ha-airlock`, and the audit
record's `decision` is `restored_entry`. Until Home Assistant forgets the
deleted entry, a creation under that key is taken back again; choose
another key or name. A helper's entity id is expected to be
`<domain>.<id>`; a helper whose name gives another one is taken back too.
Where the take-back fails, the change stays made and is listed as
"deleted entry given back", with its undo.

## Written to Home Assistant

Beside the changes, **Activity → Written to Home Assistant** lists
each scene, script, automation and dashboard whose newest change through
ha-airlock was made and not undone. It reads what Home Assistant holds of each now,
as an undo would, and decides it as a repeated write of that state would
be decided, up to the approval: under the rules in force, for the
application that wrote it, the object itself (`configure:scene`,
`configure:script`, `configure:automation`, `configure:dashboard`) and then every entity it
names, by the same check a write passes. Each item is one of:

- **allowed**, with the entities it names, what it does with each, and
  the rules that allowed them;
- **no longer allowed** (`flagged` in the API): the rules in force would refuse it, with the rule or the
  reason and the place in the configuration. The place is that of the
  use the rule refuses: an automation that triggers on a helper and
  switches it is flagged at the action once control of the helper is
  denied, and at the trigger once reading it is. An application that is
  no longer approved has its items flagged;
- **not decided**: Home Assistant or its registries could not be read,
  or the entity it was written as is no longer there (for example
  renamed). Such an item is never shown as allowed.

An item is decided as the application writing it again would be. A
change of configuration is open to the local profile only (ADR 0023):
an application that holds a local and a remote approval is decided as
local, since it could write again through its local one; an application
left with only a remote approval has its items flagged
(`remote_profile`) wherever Home Assistant could be read.

A scene, script or automation is found by its key in the editor, which
is its entity's unique id in Home Assistant's entity registry, not by the
entity id its change recorded: an entity the owner renamed is found under
its new id, and an entity that has since taken the old id is another
object. An object deleted in Home Assistant (no longer in the editor's
file and no entity holds its key) is not listed: it acts no more. One the
editor's file no longer holds while an entity still holds its key (moved
into a package, for example) may still run and is **not decided**;
neither is one the editor holds while no entity holds its key. A scene
changed by ha-airlock 0.32.0, whose change recorded no key, is still
found by the entity id it recorded. The change stays in the
journal either way, so an object that comes back, for example from a
restored backup, is listed and decided again.

Such a change stays in the journal for good, and every load of the card
reads Home Assistant for it once. The list of changes therefore offers
**Forget** at the standing change of an object the card leaves out as
deleted: no longer in the editor's file and no entity holding its key.
The first press says what forgetting does, the second sends it; the
server checks again, by the same test, and refuses where Home Assistant
still holds the object, where it cannot be read, while a write of the
object is still running, or while another undo or forget is still
running (after waiting for it up to the server's timeout, without an
audit record). Forgetting writes
nothing to Home Assistant. The object's made changes are marked
forgotten with who and when: they no longer stand, they are kept and
dropped from the journal like any other change, and none of them can be
undone. An object that comes back after it was forgotten is not listed
again. The audit log records `change_forgotten`, naming the changes, or
`change_not_forgotten` with the reason where the server read Home
Assistant and refused. A forget is announced in the audit log before the
journal is marked; one the log cannot take forgets nothing.

Items no longer allowed come first; the navigation, the overview, the tab and a
notice above every view say how many there are. "No longer allowed" changes nothing in Home Assistant: such an
automation keeps running until you undo it or change it. Where
the object was changed in Home Assistant since ha-airlock wrote it, the
card says so, names the fields that differ and shows them as written and
as they are now; undo is not offered, because it would be refused. Home
Assistant's editor, for example, saves an empty `description` where none
was set, so a rename there and back still counts as changed. Otherwise
**Undo** takes back the standing change, as in the changes card: the
first press says what the undo does in Home Assistant (deletes the
object, or restores it as it was), naming the object by its kind and
name, the second does it.

The card is read when the page opens, with **Check again**, when the
rules in force change and after an undo in this card or the changes
card, from `api/v1/written`, in the same list shape: `state`, `kind` and
`client` select items, `q` searches the object, its entities and the
client, and `flagged` counts the flagged items of the whole list whatever
the filter. The rules check lists what a draft would
flag here before it is applied (`docs/rules.md`). Listing reads only: nothing is written to Home
Assistant or to the audit log, and nothing waits for approval. While a
change of a scene, a script or an automation stands, the journal keeps
it, the ten made before it, which stand again one by one as the later ones
are undone, and the object's first; between these, the oldest go when its
places are taken. What ha-airlock deleted is not on the card; its deletion is in
the changes card, with its undo, and after the undo the object is on the
card again. The journal keeps the last 100 deletions, and when one
goes, the earlier changes of its object go with it.

## Not there yet

- Every other kind of configuration, and the other helper domains.
- Switching an automation on or off or triggering it (ADR 0008).
- Further cards, rows and actions on a dashboard, and a rule that
  selects a dashboard by its URL path (ADR 0017).
- ADR 0006 describes the whole design and what is still unverified;
  ADR 0008 the check of configuration that acts; ADR 0017 dashboards.

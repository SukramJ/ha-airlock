# ADR 0006 — A configuration change is shown as a difference, bound to the state it was shown against, and can be undone

Status: accepted, 2026-11-13. The owner decided five points, named at the
end of *Context*, and accepted the rest as proposed by the assistant.
Built so far: step 1 of the order of building — the journal, the policy's
part, the difference on the approval page, the gate's step for a change,
the tools for `input_boolean` helpers, and undo in the sidebar page; of
step 2 the other helper domains. Not built: areas, labels, the entity
registry, and everything from step 3 on. What was measured on
a running Home Assistant is under *Measured*. Every part is to be measured on a running Home Assistant before
the next part is built on it; a measurement that contradicts this record
amends it.

## Context

`CONCEPT.md` §4 names tier R2: automations, scripts, scenes, helpers,
dashboards, areas and labels, in the local profile with "approval with
diff", blocked in the remote profile. §5 asks for a snapshot before every
R2 write, with undo. ADR 0005 built the approval for a single service
call. A configuration change differs from that in four ways.

**It replaces something.** The owner has to see what is there now and
what will be there, not one line.

**What is there can change between the approval and the run.** An
approval for "replace A by B" is not an approval for "replace A′ by B".

**Some configuration acts.** An automation, a script or a scene is a
service call that happens later, without a call through ha-airlock and
without an approval. The action name and the target of such a call can
each be a template (`homeassistant/helpers/config_validation.py:1527-1543`
and `:1360-1364`, Core `3f8160ce7ff`), so what it will call cannot always
be read from the configuration. A helper or an area calls nothing.

**Some configuration decides what ha-airlock itself allows.** An entity
is released for control by a label (ADR 0005), and
`config/entity_registry/update` sets `labels`, `name`, `new_entity_id`,
`disabled_by` and `hidden_by`
(`homeassistant/components/config/entity_registry.py:153-193`). A tool
that passes these on would let a client release entities for itself, or
give a lock the name of a lamp before asking the owner to switch "the
lamp".

How Core takes configuration, all read at Core `3f8160ce7ff`:

- Automations, scripts and scenes are written over HTTP only:
  `/api/config/{automation|script|scene}/config/{key}` with GET, POST and
  DELETE, each for an administrator
  (`homeassistant/components/config/view.py:44`, `:85-157`). POST
  validates, writes the whole item into `automations.yaml`,
  `scripts.yaml` or `scenes.yaml`, and reloads
  (`components/config/automation.py:19-49`, `script.py:23-44`,
  `scene.py:28-48`). DELETE removes the item and its registry entry. Only
  items in those files are reachable; an automation written by hand in
  another file is not.
- Helpers are written over the WebSocket API:
  `{domain}/create`, `/update`, `/delete`, each for an administrator,
  `/list` for any user (`homeassistant/helpers/collection.py:600-659`).
  An update of an `input_boolean` replaces the whole item
  (`components/input_boolean/__init__.py:84-87`).
- Areas and labels: `config/area_registry/…` and
  `config/label_registry/…`, create, update and delete for an
  administrator (`components/config/area_registry.py:42-123`,
  `label_registry.py:72-135`).
- A dashboard's content is replaced as a whole by `lovelace/config/save`
  (`components/lovelace/websocket.py:149-155`).
- The frontend is the caller of record for each of these
  (`src/data/automation.ts:408-429`, `scene.ts:158-167`,
  `script.ts:319-331`, `input_boolean.ts:19-43`,
  `area/area_registry.ts:41-65`, `label/label_registry.ts:63-90`,
  frontend `0eec83448a`).

The owner decided on 2026-11-13: one record for all of R2; undo by a
button in the sidebar page; deleting from the start, with approval; a
kind of configuration can be switched off as a whole and can be released
as a whole; these switches are set in the policy file first. The
assistant had recommended a first record for configuration that does not
act, and a second one for automations after that was measured. The
recommendation survives as the order of building, below.

## Decision

### Every change

**R2 never runs without an approval.** The policy can deny R2 or ask for
approval. A policy file that allows R2 outright is refused when it is
loaded. The remote profile's default stays deny.

**A tool of tier R2 states its change.** Beside the action of ADR 0005 it
declares a function that, from the arguments and from what Home Assistant
holds now, returns: the kind of object, its identifier, the state before
(absent for a creation) and the state after (absent for a deletion). The
server reads the state before; the client never supplies it. A tool of
tier R2 without this function is refused by the gate, and a test fails for
the catalogue.

**The owner is shown the difference.** The approval page shows the kind,
the identifier, the name Home Assistant has for the object now, and
before and after, field by field for flat objects and line by line for
nested ones. All of it is rendered as text. For a creation every value is
the client's; the page says so. The one-line summary names kind and
identifier and never a name the client chose.

**The approval is bound to the state before.** The key of ADR 0005 —
client, tool, arguments — is extended by the SHA-256 of the state before.
On every call the gate reads the object and builds the key from what it
read. A repetition that finds the object as the owner was shown it has the
approved key and runs. One that finds it changed has another key: nothing
runs, the call is parked as a new request with the new difference, and
the approval that was given expires unused.

*Amended 2026-12-31:* the write itself reads the object once more,
directly before it is sent, and compares it with the state the change was
planned on; the undo does the same. A difference writes nothing and is
recorded as not written (`unchangedSince`, `internal/catalog`). Core's
writes take no expected state, so the time between that read and Core's
write stays open; it is a round trip, no longer the time from the plan.

**A change is recorded with both states, and an administrator can undo
it.** Before the write the gate stores before and after in a journal of
changes in the App's data directory; without that record the write does
not happen. The audit record of the call carries the hashes of both
states, not the states. The sidebar page lists the changes, newest first,
each with **Undo**. An undo writes the state before back, through the
gate: the tool that made the change plans the way back, the gate reads
the object, and writes only if it still equals the state after. The
state after is the one the gate read back from Home Assistant once the
write was made, not the one that was asked for: Home Assistant replaces a
helper's stored configuration by the validated one, which carries the
schema's defaults and coerced values
(`homeassistant/components/input_number/__init__.py:103-118` and
`:226-229`, `components/timer/__init__.py:157-163`, Core 3f8160ce7ff), so
the two differ for every helper domain whose schema has a default. The
journal keeps both. If the state cannot be read back, the change stands,
the audit record says so, and the undo compares against the state asked
for. That is
checked when the undo is asked for; if the
object has changed since, nothing is written and the page says so.
*Amended 2026-12-02 (0.39.1-dev):* the list also runs that same check,
read-only and only for the changes it shows, and offers the undo only
where it finds the object as left or cannot read Home Assistant; the
undo checks again when it is asked for. The list had offered undos the
server refused, for an object Home Assistant no longer held. An undo
refused before it wrote is the audit event `change_not_undone`, one
whose write failed `change_undo_failed`. The
undo asks neither the policy nor for an approval, and works while the
kill switch is engaged. An undo is an audit
record with the administrator's user id. A write that failed after it was
recorded stays in the journal, marked as failed. No tool undoes anything: a
client that wants a change back asks for the opposite change and waits
for an approval like for any other. The journal has 200
places for changes, and 100 of their own for deletions that were made and not
undone: what a deletion removed is only there, and trivial changes must not
push it out. It counts what it let go of changes that could have been taken
back, and the page says so.

**The journal holds the states as they are.** A restored state has to be
the real one, so it is not redacted on disk. It stays in the App's data
directory, is shown to administrators only, and does not enter the audit
log. What a client reads of a configuration passes redaction like every
result.

**A deletion is offered only where an undo can restore what was
deleted.** Where deleting takes away more than the object itself, and the
journal could not put that back, there is no tool for it.

**Objects are released the way entities are.** An existing object can be
changed or deleted only if it carries the label of ADR 0005: on its
registry entry for helpers, automations, scripts and scenes, on the area
for an area. The gate checks it before a change is parked and again
before it runs.

**The policy has two switches per kind.** The kinds are: helpers, areas,
labels, the entity registry, scenes, scripts, automations, dashboards.
For each kind and profile the policy file says

- whether the kind can be changed at all: `deny` or `approval`. A kind
  set to `deny` has no tool that runs, whatever the tier says;
- which existing objects of the kind are released: `label`, the rule
  above and the default, or `all`. With `all`, a change to any object of
  the kind can be put before the owner; it still needs the approval, and
  the journal still records it.

`all` releases the objects of a kind, never what they act on. The
entities an automation, a script or a scene targets are released one by
one, by the label, whatever the switch says; otherwise an automation
would be the way to switch a lock that carries no label. For the same
reason the entity registry has no `all`: its objects are the entities.

In the file this is a `configuration` object beside `profiles`: per
profile and kind — `helper`, `area`, `label`, `entity`, `scene`, `script`,
`automation`, `dashboard` — a `change`, an optional `release`, and for
dashboards the `objects`. A kind the file does not mention is denied, and
so is every kind while the profile's tier R2 is. `entity` takes no
`release` other than `label`; `label` takes none, since a label cannot
carry one.

The switches live in the policy file. The sidebar page shows what is in
force and does not change it; a page that writes the policy is a later
decision.

**What ha-airlock created, it labels.** After a creation ran, the server
puts the release label on the new object, so that the client can correct
its own work — with an approval each time. The approval page for a
creation says that the object will carry the label and what that allows.
This is the only place where a label is written, and the client has no
say in it.

**Reading is R0.** Tools that read one automation, script, scene or the
helpers of a domain are read-only tools like the others and redacted like
them. They are not limited to released objects.

### Never, whatever the policy says

- No tool takes a label from the client or changes the `labels` of an
  entity, a device or an area.
- No tool changes, renames or deletes the release label itself.
- No tool sets `new_entity_id`, `disabled_by` or `hidden_by`.
- No tool adds, changes or removes a dashboard resource: that is code
  the browser loads.
- No tool writes an automation or script that uses a blueprint: what it
  does is not in the difference the owner sees.

### Configuration that does not act

- **Helpers** — `input_boolean`, `input_number`, `input_text`,
  `input_select`, `input_datetime`, `input_button`, `counter`, `timer`:
  create, update, delete, with the fields of each domain's storage schema.
  A deletion records what Home Assistant keeps beside the helper's entity
  (entity id, labels, area, name, icon and the rest) and the id the helper
  is filed under. The undo creates the helper under that id, by way of its
  name, and then writes its configuration, because Core gives a deleted
  registry entry back by that id alone
  (`homeassistant/helpers/entity_registry.py:1689-1712`, Core cb180946f06)
  and takes the id from the name at creation
  (`homeassistant/helpers/collection.py:96-107`, Core 54d338d0c8d). The
  server writes no label itself. A helper that gets another entity id is
  deleted again, since the owner's rules select by it; other differences
  are named. The undo is refused from 29 days on, as for the kinds of
  ADR 0008.
- **Areas**: create and update of name, icon, floor, aliases and picture;
  an update changes only the fields the client names. An area carries the
  release label itself, in the area registry; its labels and its
  temperature and humidity sensors are shown and bound, never written.
  The floor must be one `floor_list` names: Core stores any floor id it
  is given (`homeassistant/helpers/area_registry.py:302-312`, `:398-410`,
  Core 3f8160ce7ff). The picture is `null`, an uploaded image as the
  frontend's picker writes it (`/api/image/serve/<id>/` and `original`,
  `256x256` or `512x512`; frontend `src/data/image_upload.ts`, 3bbd1b2534)
  or a file under `/local/`, without a percent sign and without a segment
  that begins with a dot; a picture the area has already may be repeated
  (amended 2026-12-31, before: any path on this Home Assistant). Core takes
  any string (`homeassistant/components/config/area_registry.py:49`,
  `:119`), and every browser that shows the area requests the path. **No
  delete** (amended 2026-11-15): an area that is created again gets the
  slug of its present name as its id, and the old id only if that slug
  is the old one and free (`homeassistant/helpers/area_registry.py:271-273`,
  `homeassistant/helpers/normalized_name_base_registry.py:70-77`);
  automations and dashboards that name the area by its id are in no
  registry; and Home Assistant clears the area from deleted devices and
  entities too (`homeassistant/helpers/device_registry.py:4810-4816`,
  `homeassistant/helpers/entity_registry.py:2756-2760`), which neither
  `config/device_registry/list` nor `config/entity_registry/list` shows. The rule above,
  that a deletion is offered only where an undo can restore it, is not
  met. The undo of an area's creation deletes it, and only while no
  entity and no device names it.
- **Labels**: create and update of name, colour, icon and description,
  except for the release label. No delete: every assignment of the label
  goes with it and cannot be restored from the journal. This is narrower
  than the owner's "deleting from the start", for this reason. The undo
  of a label's creation deletes it, and only while no entity, device or
  area carries it. Two rules sit in the gate, which alone knows the
  release label: a change whose object is the release label is refused,
  also as an undo; and no label is created while the release label does
  not exist in Home Assistant, because a new label whose name leads to
  the release label's id would get that id
  (`homeassistant/helpers/label_registry.py:130-132`, Core 3f8160ce7ff).
- **Entity registry**: name, icon and area of a released entity. Nothing
  else. The area must be one `area_list` names: Core does not check it
  (`homeassistant/helpers/entity_registry.py:2085-2132`). A client clears
  the name with `null`; an empty name is a value of its own in Core
  (`homeassistant/helpers/entity_registry.py:330-336`) and is refused.
  Core refuses an update of the name or the area that would leave an
  entity of a device with an area of its own and no name of its own
  (`homeassistant/helpers/entity_registry.py:1347-1353`, `:2197-2215`);
  that refusal is passed on, also to an undo.

What carries the release label is declared per kind: the entity for a
helper and for the entity registry, the area itself for an area, nothing
for a label. The gate checks the release, and labels what it created,
on that carrier. Core drops a label id it does not know and answers
success (`homeassistant/components/config/area_registry.py:143-145`,
`homeassistant/components/config/entity_registry.py:242-244`,
`homeassistant/helpers/label_registry.py:274-281`); the gate reads Home
Assistant's answer and reports a label that was not kept.

### Configuration that acts

For automations, scripts and scenes the approval is necessary and not
sufficient. Before a change is parked, the server checks its content, and
refuses what it cannot read:

- **Only the action types the check knows.** Core's table of action types
  is `ACTIONS_MAP` (`homeassistant/helpers/config_validation.py:2125-2147`).
  Accepted are: a service call, delay, wait for a template, wait for a
  trigger, condition, choose, if, repeat, parallel, sequence, variables,
  stop. Refused are: firing an event, a device action, activating a scene
  by its own key, setting a conversation response, and every key the check
  does not know.
- **One action key per step.** Core resolves a step with several action
  keys by the table's order (`config_validation.py:2152-2162`). The check
  refuses such a step instead of resolving it a second way.
- **The action name is written out.** `domain.service` as a literal; no
  template, no `service_template`.
- **The target is entities, written out.** Literal entity ids, in
  `target.entity_id` or `entity_id`; no template, no `all`, no device,
  area, floor or label as target.
- **Every targeted entity is released.** The same label check as for a
  direct call, when the change is parked and when it runs.
- **Some services are never written.** Fixed in the code, not in the
  policy: `shell_command.*`, `python_script.*`, `pyscript.*`,
  `command_line.*`, `hassio.*`, `backup.*`, and `homeassistant.restart`,
  `homeassistant.stop` and the `homeassistant.reload_*` services. These
  are code execution or tier R3.
- **Service data, conditions and triggers may hold templates.** A
  template reads; it does not call.
- **A scene** names only released entities.

The check is a floor under the owner's decision, not a replacement for
it: an automation that passes can still do something the owner does not
want.

Automations, scripts and scenes are written with their whole
configuration, over the HTTP endpoints named above, as the App's own
user. The connection to Core therefore gets a second kind of call beside
WebSocket commands, and a tool declares such an endpoint the way it
declares a command.

### Dashboards

One dashboard's content is replaced as a whole, with the difference shown
line by line. A dashboard has no label; where the other kinds say
`label`, the policy file names the dashboards that can be changed, by
their URL path, and names none by default. `all` releases every
dashboard. No tool creates or deletes a dashboard.

### A helper that holds a secret

An `input_text` helper has a mode, `text` or `password`
(`homeassistant/components/input_text/__init__.py:52-67`, Core
3f8160ce7ff). In the password mode its text, and the initial text in its
stored configuration, are meant to be a secret. No tool creates such a
helper or sets that mode; `input_text_list` returns its entity without
the configuration; a change or a deletion of it is refused before
anything is put before the owner. A stored text helper without a
readable mode counts as one in the password mode. This closes the stored
configuration only: the state of such an entity is as readable through
the tools that read states as any other state.

### Order of building

1. The change itself — declaration, difference, binding to the state
   before, journal, undo — with the helpers of one domain.
2. The other helper domains; areas, labels, the entity registry.
3. Scenes.
4. Automations and scripts, with the content check.
5. Dashboards.

Each step is measured on the owner's instance with an object the owner
names, before the next begins.

## Consequences

- The gate grows a step between release and approval: read the state
  before, build the difference. It grows a second one before the run:
  read again, compare, write the journal.
- The approval store carries a difference beside the summary. A
  difference can be large; the page and the store bound it, and a change
  above the bound is refused, not cut.
- A new store, the journal of changes, holds unredacted configuration on
  disk.
- The sidebar page gains a list of changes and one more form that writes.
- The catalogue grows by several tools per kind of object. The tools of
  one kind differ in data, not in code.
- A client cannot write an automation that targets an area or uses a
  template for its target. Such automations are common in hand-written
  configuration; here they are refused, and the refusal says why.
- An automation keeps running after its entities lost the label. The
  check is made when the automation is written, not when it fires.

## Better than others, better than before, the right cut

**Better than the comparison targets?** `CONCEPT.md` §8 records that
ha-mcp treats the client as trusted and that Core's `mcp_server` has no
approval step. ha-mcp's documentation, read for this record at `aab8f38f`,
describes switches for single tools and for groups of tools, and an
optional approval of held calls that is off by default
(`homeassistant-addon/DOCS.md:313-336`, `:366-380`); its code was not
read, and what either does with configuration is unverified here. The
two switches per kind above take up what ha-mcp's group switches give the
owner, and add the release of single objects, which its documentation
does not describe. What can be said without the comparison: a
difference rendered by the server, an approval that does not survive a
change of the object, and an undo the client cannot reach are each a
property of this design, and none depends on the model behaving.

**Better than before?** Before this, ha-airlock cannot change
configuration. ADR 0005's approval would not carry it: its key does not
know the state before, and its page has one line.

**Is the cut right?** The change — before, after, binding, journal — is
one mechanism in the gate, and a kind of object is a declaration, so a new
kind cannot skip a step. The content check for acting configuration is
its own unit with Core's table of action types as its specification; it
is the part most likely to be wrong, and the part a test can pin action
type by action type. Undo sits with the page and not in the catalogue,
which keeps the rule that a client changes nothing without an approval
free of exceptions. Whether one record for all of R2 was the right cut is
open: the sections on acting configuration and on dashboards are decided
before anything below them was measured.

## Known weakness

- **An area and a label have no identity but their id** (added
  2026-12-31). The journal records, with an update of an entity or a
  helper, the id of its registry entry, and the undo refuses another
  object under the same entity id. The area and label registries give
  nothing of the kind, and what a creation made is known only after the
  journal entry is written: there the state alone is compared. An entry
  written before has no identity and is taken back as it was.
- **The difference is only as good as its reader.** A long automation is
  approved by an owner who reads it or does not.
- **A released name can be changed.** The entity registry tool lets a
  client propose a new name for a released entity. The approval page of a
  later call shows that name beside the entity id. The id does not change,
  and the rename itself needed an approval that showed both names.
- **The refused services are a list.** A service that executes code and
  is not on it — from a custom integration, for example — passes the
  check, and only the owner's reading stands against it.
- **Templates in service data can carry information out**: a
  notification whose text is a template can send any state to wherever the
  notification goes.
- **Undo restores configuration, not history.** What an automation did
  while it existed is done.
- **The commands a tool sends are declared, not enforced.** A tool
  names the Home Assistant commands it uses, but the gate hands it a
  connection that can send any. The area and entity tools are the first
  where one wrong key (`labels`) would release an object; until the gate
  enforces the declaration, a test applies every registry tool and its
  undo against a recording stand-in and refuses any message that carries
  `labels`, `new_entity_id`, `disabled_by` or `hidden_by`.
  *Amended by ADR 0008, step 1:* the gate now enforces the declaration.
  It hands a tool a connection that refuses every command, service and
  REST path the tool does not declare, and refuses the call. What it does
  not check is a message's keys: the test against `labels` and the other
  keys stays, and remains the only guard of them.
- **An undo does not ask for the release again.** The administrator
  who takes a change back in the sidebar page can write an entity whose
  label the owner removed since; an area's labels are part of its state,
  so an area changed since is not written.
- **The journal is a file.** Whoever can write the App's data directory
  can change what an undo would restore; the same holds for the policy
  file.

## Measured

On the owner's instance (Core 2026.11.1, Supervisor 2026.11.0),
2026-11-13, through ha-airlock 0.7.0-dev with Claude Code as the MCP
client:

- The Supervisor accepted `map: addon_config:ro`, and the App started. With
  no file in the folder the log said `from_file=false`; after the owner
  put `policy.json` there and restarted, `from_file=true`.
- Without the policy file `input_boolean_create` was refused with "the
  policy does not allow tier R2"; with it, the call was parked.
- A creation that was not approved within five minutes created nothing:
  the registry held the same helpers before and after.
- After the approval the creation returned
  `"created":"input_boolean.ha_airlock_change_test"` for the name
  "ha-airlock change test". The entity was in the registry at the first
  look, with the unique id `ha_airlock_change_test` and the label
  `airlock`, which only ha-airlock can have set. The owner's other helpers
  carried no label before and none after.
- After its approval `input_boolean_update` left the stored item with the
  new name and icon; entity id and label stayed.
- After its approval `input_boolean_delete` removed the stored item and the
  registry entry.
- `input_boolean_list` returned the helpers with their entities.
- Through 0.7.1-dev: a helper "ha-airlock undo test" was created after an
  approval and was in `input_boolean/list` and in the registry with the
  label. The owner then pressed **Undo** on that change in the sidebar
  page. Afterwards `input_boolean/list` no longer held the item, the
  registry answered `not_found` for the entity and the state was gone
  (HTTP 404). The owner's other helpers were unchanged.
- The owner reported the table of a change request as readable.
- Through 0.8.0-dev (the version as the hand-over records it; not read
  from the instance), 2026-11-13: `input_number_create` with the name
  "ha-airlock number test", `min` 0 and `max` 10 and nothing else
  created, after the owner's approval, an item that
  `input_number/list` returned as `"min":0.0,"max":10.0,"step":1.0,
  "mode":"slider"`: Home Assistant stored two keys the request did not
  name. The registry held the entity with the label `airlock`.
- 2026-11-15, Core 2026.11.1: the same item was still unchanged in
  `input_number/list` and in the registry, and the state answered HTTP
  200, before the owner pressed **Undo** on that change in the sidebar
  page. Afterwards `input_number/list` no longer held the item, the
  registry answered `not_found` for the entity and the state answered
  HTTP 404. The owner's four other `input_number` helpers were identical
  before and after.

Read beside ha-airlock with an administrator's token: the registry and
`input_boolean/list` or `input_number/list` after each step.

Inferred, not observed: an undo writes only when the object's present
state hashes equal to the state the journal holds for it
(`internal/gate/gate.go:458-465`): the state read back after the
change, or the request where none was stored
(`internal/changes/changes.go:75-80`). This rests on the running App
being built from these lines; its version was not read from the
instance. That this undo went through although
the stored item carried `step` and `mode` suggests the journal held the
state read back after the creation, not the request; the journal itself
was not read.

Areas, labels and the entity registry, 2026-11-15, Core 2026.11.1,
through 0.8.0-dev rebuilt after #40, with the policy file opening
`area`, `label` and `entity` with `change: approval`. That the App ran
#40's code is read from its tool list: 53 tools, among them
`area_create`, `label_create` and `entity_update`; after a first
rebuild that did not pull the repository again, the list held the 45
tools from before and none of them. Every step below was parked,
approved by the owner in the sidebar page and repeated; every undo was
pressed by the owner there.

- `entity_update` on `input_boolean.ha_airlock_test` with a new name
  left the registry entry with that `name`, `original_name` "ha-airlock
  test", and area, icon and the label `airlock` as before. After the
  undo `name` was `null` again, the rest unchanged. The entry's `name`
  before the change was not read beside ha-airlock; `null` is what the
  undo restored.
- `area_create` with the name "ha-airlock Test" created the area
  `ha_airlock_test`, without a floor, carrying the label `airlock`.
  `area_update` with a new name changed only the name. The first press
  of **Undo** on that update changed nothing and left no line in the
  App's log; the owner pressed again, and the name was "ha-airlock Test"
  again, label, floor, icon, picture and aliases unchanged.
- `label_create` with the name "ha-airlock Test-Label" created the label
  `ha_airlock_test_label` without colour, icon or description.
  `label_update` with the colour `indigo` changed only the colour; after
  the undo it was `null` again, the rest unchanged.
- The undo of both creations removed the area and the label: 21 areas
  and the four labels from before were left, `airlock` with the same
  `modified_at` as before the measurement.

Read beside ha-airlock through ha-mcp with an administrator's token:
the registry entry, the area registry and the label registry after each
step, and the App's log after each undo.

### On a running system, through the tools and the page

On the test instance (Core 2026.12.3), 2026-12-21, through the released
ha-airlock 0.109.0: the MCP calls by a local client, every approval and
undo through the page's API (`/api/v1/approvals/decide`,
`/api/v1/changes/undo`), as the sidebar page sends them. Read beside it
with the instance's administrator token: `config/entity_registry/get`,
`input_boolean/list` and the states. The rule set asked for every
`configure:*` class over `all`; the objects were named `m06 …` and are
deleted again. Several points of *Unverified* below are answered here;
the bullets there are left as they were written.

- **Undo of a deletion, helper:** `input_boolean.m06_a`, given an area,
  an icon and a name by `entity_update`, then deleted by
  `input_boolean_delete`. Before the undo Core answered `not_found`. The
  undo answered `undone: true`, and the entry was back with the same
  entity id, registry id (`fb66f0de…`), `created_at`, area, icon and
  name. The change `entity_update` of the same entity, offered as
  `gone` while it was deleted, was offered again as `as_left`.
- **Undo of a deletion, script and scene:** each given an area and an
  icon, deleted by its tool and undone: the same registry id
  (`9a3e88bb…`, `4f56b506…`), unique id, area and icon.
- **Undo of a deletion, automation:** switched off, deleted while off and
  undone: it came back `off`, with the description it had.
- **Undo of a helper's update:** `input_boolean_update` set a name and an
  icon; the undo gave back the name and removed the icon
  (`input_boolean/list` before and after).
- **An undo refused because the object was altered in between:** the
  entity's icon changed with the administrator's token after
  `entity_update`. The page offered the change as `changed_since`; the
  undo answered 409 `error.changes.changed_since`, and the entry kept
  what it held (the area and the icon set from outside). The control is
  the undo of the deletion above, accepted while the check read
  `as_left`.
- **A change against an object altered after the call was parked:**
  `input_boolean_update` parked, the helper renamed with the
  administrator's token, the approval granted, the call repeated. It did
  not run: it parked again, and the new approval showed the name set
  from outside as the state before. The approval is bound to the state
  the owner was shown (`approval.KeyBoundTo`,
  `internal/approval/approval.go:217-223`; the gate's binding,
  `internal/gate/gate.go:1418`).
- **The identifier of a helper created again after a deletion:**
  `m06 b` created, deleted and created again under the same name: the
  same entity id, registry id and `created_at`, and the creation was
  kept, since the entry Core gave back held nothing a rule selects on.
  `m06 c`, given an area before its deletion, was taken back on the
  second creation ("the creation was taken back"), and Core then had no
  entry. That is ADR 0007's "A creation lands fresh" on a running
  system, both ways.
- **A registry tool refused by a rule:** with a `deny` for
  `configure:entity` over the domain `light`, `entity_update` of
  `light.bed_light` was refused ("the owner's rules do not allow this
  call") and nothing was parked. The same call for an `input_boolean`
  was parked. Without the rule, the light's call was parked too.

Not measured here: the journal file itself (it is in the App's private
data), a failed write, an entity of a device, an area on a floor, the
page as drawn in a browser.

## Unverified

Not measured:

- The list of changes in the sidebar page as the owner saw it, and the
  audit record `change_undone` of the undo above; neither was read back.
- The journal file on the instance; it is in the App's private data.
- Undo of a deletion on a running system through the tools, and an undo
  refused because the object was altered in between. For a scene, a
  script and an automation, the Core behaviour the undo rests on was
  measured by hand on 2026-12-02 (ADR 0008, decision 8): a POST of the
  configuration under the same key gave back the entity id, the registry
  id, labels, area, name and icon, and an automation deleted while off
  came back off. The undo (0.42.0-dev) posts and compares, writes no
  registry field, and is offered within Core's windows less a day. The
  same restore makes a forward creation under a deleted key land with
  the old entry; the gate reads every creation back and takes such one
  back (ADR 0007, "A creation lands fresh"). The undo of a creation (helpers,
  an area, a label) and of an update (an entity, an area, a label) was
  measured; the undo of a helper's update was not.
- Why the first press of **Undo** on the area's update had no effect.
  The cause is still not established. Since 0.9.1-dev the log tells
  the cases apart: a form the page refuses logs `form refused` with its
  reason (`not administrator`, `unreadable form`, `csrf mismatch`; the
  token is made once per process, so a page drawn before a restart
  sends a stale one, and a missing or forged token reads the same),
  every request to the page that is not a read logs `sidebar request`
  with its status once its handler returns, and a peer other than the
  Supervisor is logged. A press that leaves no line at all did not reach
  the App, or its handler did not return. The same was seen once before, with a helper.
- A change against an object that was altered after the approval, and a
  failed write, on a running system.

- That the HTTP configuration endpoints are a documented interface. The
  frontend uses them; `CLAUDE.md` asks for an ADR where a tool rests on an
  interface Home Assistant may change without notice, and this record is
  that ADR. Their request and response shapes are read from
  `components/config/view.py`, not observed.
- What `async_validate_config_item` accepts and refuses for automations
  and scripts; it was not read.
- Which identifier a helper or an automation gets when it is created
  again after a deletion, and so whether an undo of a deletion gives back
  the same entity id. For a new helper the id was the slug of its name; a
  second creation with the same name was not tried. For an area it is
  read from source (above), not observed.
- An entity of a device, an area on a floor, and a refusal of a
  registry tool (a kind the policy denies, an unreleased object) on a
  running system; the measurement above used a helper's entity, an area
  without a floor, and approvals only. Whether the owner's Core 2026.11.1 has
  the rule on entities of a device without a name of their own is not
  established; it was read at 3f8160ce7ff.
- What a reload after a write does to automations that are running.
- That the check's reading of an action is the reading Core makes, for
  every action type. The check is to be written against Core's schemas
  and tested per type; until then this is an intention.
- That the state read back differs from the state asked for in every
  helper domain. It was observed for `input_number` (above); for the
  other domains it is read from their schemas.
- The size of real configurations and of their differences on the
  owner's instance.

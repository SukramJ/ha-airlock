# ADR 0008, step 7 — deleting a scene, a script and an automation (R2), and the undo of a deletion

Plan from Fable (2026-12-02). Home Assistant at core `cb180946f06`
(`cb180946f061182f3baf7211813b0cf3fda74e8f`), frontend `baa067c`; repo
at `5db4ec5`, version `0.41.1-dev`. Core paths are relative to
`homeassistant/`. Every line below was read for this plan unless it
says "ADR", "step 5 plan", "step 6 plan" or "not read". ha-mcp: not
performable, its tree is not on this machine
(`../../GitHub-Ext/ha-mcp` does not exist). The owner decided section 9
on 2026-12-02, each as recommended.

This plan covers the ADR's step 7: `scene_delete`, `script_delete`,
`automation_delete`, the undo of each, what the page does with a
deleted object, and the point the step 6 plan left here (§7,
"dismissing a gone item"). Where Core at this pin and the ADR's text
disagree, section 1 says so under **Verdict**.

## 1. What Core does on DELETE, and on a creation under the same key (read)

**The request.** `DELETE /api/config/{scene,script,automation}/config/{key}`,
administrators only (`components/config/view.py:147-148`). The frontend
sends exactly that and no body (`src/data/scene.ts:166-167`,
`src/data/script.ts:319-320`, `src/data/automation.ts:408-409`
@`baa067c`), after a confirmation dialog of its own
(`src/panels/config/automation/ha-automation-editor.ts:1000-1021`,
`src/panels/config/script/ha-script-editor.ts:855-869`). The frontend
asks nobody who refers to the object.

**What the view does** (`components/config/view.py:147-165`):

- it reads the YAML file under the view's lock and looks the key up. A
  key the file does not hold answers **400**, "Resource not found"
  (`:156-157`) — not the 404 a GET gives (`:98-99`);
- it removes the item — a scene and an automation by `id` from the list
  (`:239-247`), a script by its key from the mapping (`:201-206`) — and
  writes the whole file anew (`:160`, `:258-262`);
- it answers `{"result": "ok"}` (`:165`) and starts the hook as a task
  (`:162-163`): the answer does not wait for it.

**What the hook does on a deletion** — the same three lines in each
file (`components/config/automation.py:29-38`, `config/scene.py:31-40`,
`config/script.py:26-35`): it finds the entity whose unique id is the
key, on the platform `automation`, `homeassistant` (scenes) and `script`,
and removes its registry entry. There is **no reload** on a deletion
(`config/automation.py:23-27`, `config/scene.py:27-29`,
`config/script.py:22-24`). Where no entity holds the key the hook
returns and nothing else happens (`config/automation.py:35-36`).

**How the entity stops.** Removing the registry entry fires
`entity_registry_updated` with `action: remove`
(`helpers/entity_registry.py:1866-1871`). The entity listens to its own
entry (`helpers/entity.py:1825-1834`), and on `remove` it removes itself
(`:1717-1738`): its state is removed, not set to unavailable
(`:1531-1552`, by `_removed_from_registry`). On the way out:

- an automation switches itself off and unloads its script, which stops
  runs in flight (`components/automation/entity.py:603-610`,
  `helpers/script.py:2280-2291`);
- a script removes its service `script.<key>` and unloads, which stops
  runs in flight (`components/script/entity.py:481-485`);
- a scene: its `async_will_remove_from_hass` was not read.

**What Core keeps of the registry entry.** `async_remove` moves the
entry into `deleted_entities` under `(domain, platform, unique_id)`
(`helpers/entity_registry.py:1826-1862`) with: `entity_id`, the registry
`id`, `labels`, `area_id`, `name`, `icon`, `aliases`, `categories`,
`disabled_by`, `hidden_by`, `options`, `device_class`, `created_at`. An
entry without a config entry — every scene, script and automation — is
stamped orphaned (`:1839-1840`) and purged 30 days later, by a cleanup
that runs once a day (`:96-97`, `:2757-2770`, `:2949-2958`). While it is
kept, Core edits it: removing a label takes the label out of deleted
entries too (`:2702-2712`), removing an area clears it there (`:2773-2781`),
removing a category likewise (`:2690-2699`). No WebSocket command lists
deleted entries: `components/config/entity_registry.py` does not hold the
word.

**What comes back on a POST under the same key.** The POST writes the
item and reloads (`components/config/view.py:132-143`; one automation by
id, the `script` domain, every scene: ADR, *Writing*). The new entity
registers with the same unique id; `async_get_or_create` pops the
deleted entry and takes from it aliases, area, categories, device
class, `disabled_by`, `hidden_by`, the registry `id`, icon, labels, name
and options (`helpers/entity_registry.py:1689-1712`). The **entity id**
comes back only if it is still free (`:1700-1702`); otherwise Core
generates one (`:1739-1751`).

**What the registry does not hold.** Whether an automation is on, and
`last_triggered` of an automation and a script, are state. On removal a
`RestoreEntity` hands its last state to the restore store, indexed by
the registry id it was added with (`helpers/restore_state.py:445-459`,
`:376-400`); automations, scripts and scenes are such entities
(`components/automation/entity.py:271`, `components/script/entity.py:235`,
`components/scene/entity.py:13`). A new entity reads the stored state by
its registry id (`helpers/restore_state.py:227-231`), and the re-created
entry has the old id (`helpers/entity_registry.py:1703`). So:

- an automation deleted while off comes back **off**, with its
  `last_triggered` (`components/automation/entity.py:420-426`);
- a stored state older than 7 days is not written to disk
  (`helpers/restore_state.py:33`, `:294-306`): after a restart of Core
  it is gone, and an automation without one is switched **on**
  (`components/automation/entity.py:433-434`,
  `components/automation/const.py:66`);
- after the 30 days the registry id is new, so the stored state is not
  found either way.

**What never comes back:** runs in flight (stopped above). Traces and
the recorder's history were not read.

**Verdict against the ADR's decision 8.** Its sentence "gives labels,
area and entity id back" (`helpers/entity_registry.py:1689-1712`,
`:1826-1862`, `:97`) holds at this pin with three corrections. (1) More
comes back than it names: name, icon, the registry id, `disabled_by`,
`hidden_by`, options, aliases, categories. (2) Less is certain than it
says: the entity id only while free, a label or an area only while it
still exists. (3) It does not name the state: an automation the owner
switched off comes back off only through the restore store, for 7 days
across a restart, and never after the 30. An undo after that would
**switch on** what the owner had switched off. Section 3 is built on
this.

**Inferred, not read to the end:** an object of the file that has no
registry entry (its entity failed to load) loses its YAML item on DELETE
and keeps whatever Core holds of it until the next reload, because the
hook returns (`config/automation.py:35-36`). An automation ha-airlock
wrote always has an id, hence a unique id.

## 2. The gate's decision for a deletion

Three questions, each a decision of section 9.

**The object** is decided as an update of it is: the class
`configure:scene`, `configure:script`, `configure:automation`,
`SourceNamed` over the entity, with the registries of now
(`internal/gate/gate.go:514-539`). No match denies. R2: an `allow` is
parked like an `ask`; a deletion never runs without an approval.

**The content** (decision 2). Today `planned` hands `plan.After` to
`decideContent` for every kind that acts
(`internal/gate/gate.go:802-807`). A deletion has no state after, so as
the code stands every deletion would be refused. The plan: for a
deletion the gate decides the state **before**, by the same call. A
client may delete what it could have written: the check must be able to
read the stored object, and every entity it names is decided, in the
order lock minimum, unknown entity, rules. The reasons:

- deleting an automation changes what happens to the entities it names:
  they are no longer switched. That is a decision about those entities,
  and the rules are where the owner makes it;
- the lock minimum then also holds here: an automation or a script that
  names a lock, an alarm panel or a garage, door or gate cover is never
  deleted by a client, as it is never written by one;
- an object the check cannot read (a template, a device trigger, a
  blueprint) cannot be deleted by a client, exactly as it cannot be
  changed by one today (`storedRefused`);
- one function decides a write, its repetition, a forecast, the page's
  list and a deletion. There is no second reading of content.

A refusal from the content answers `storedRefused`: the arguments hold
only `entity_id`, so `given` (`internal/gate/content.go:103`) is false
for every place and the client learns nothing of what the object names.

**Whose object** (decision 2, option C). The plan does not ask whether
ha-airlock wrote the object. The rules are how the owner opens his own
objects, for an update today; a second model for deletions would be a
convenience seam. The cost is stated in section 9.

**Is deleting ever more dangerous than keeping?** Yes: an automation
that is a safety function (a valve that closes on a leak) acts by
existing. The server cannot tell such an automation from another. What
stands against a wrong deletion: the rule on the object, the decision
of every entity it names, the approval with the stored configuration in
front of the owner, the note below, who else names it (decision 4), and
the undo.

**The undo's own decision.** An undo asks neither the rules nor for an
approval, is no tool, and works while the kill switch is engaged (ADR
0006, `docs/adr/0006-…md:139-143`; `internal/gate/gate.go:963-967`).
That stays. The undo of a deletion creates configuration that acts
again, on an administrator's word, in the state the owner last had. What
answers a rule tightened since is the page's flag (ADR 0008, *The
page*): after the undo the object's earlier change stands again
(`internal/changes/changes.go:114-130`), so it is listed and decided for
its client against the rules of today. An object ha-airlock deleted but
never wrote is the owner's own again and is not listed, as before the
deletion.

## 3. The undo of a deletion

**What the journal holds.** `Before` is the stored configuration
without `id` (`automationHeld`, `internal/catalog/automations.go:104-110`;
scenes and scripts alike), `Key` the editor's key. New: `Attached`
(`changes.Change`, `catalog.Change`, `catalog.Recorded`;
`json:"attached,omitempty"`): what Home Assistant keeps beside the
object and gives back by itself — from `config/entity_registry/get` the
entry's `entity_id`, `id`, `labels`, `area_id`, `name`, `icon`,
`disabled_by`, `hidden_by`, `aliases`, `categories`, `options`; for an
automation also whether it is on. `Attached` is read by the plan, shown
to the owner, **recorded and compared, never written**.

**The way back** (decision 3): `POST` of `Before` under the recorded
key, then the wait for the registry entry `(domain, platform, key)` with
`editorEntityOf` (`internal/catalog/scenes.go:400-421`), then one read of
the entry and, for an automation, its state, compared with `Attached`.
The undo relies on Core's restore and proves it each time. It does not
write the registry: `labels`, `new_entity_id`, `disabled_by` and
`hidden_by` are the four keys no tool and no undo of ha-airlock sends
(ADR 0006, `docs/adr/0006-…md:416-427`), because a label is what the
owner's rules select on. An undo that set labels would be a writer of
rule subjects on an administrator's click, with a recorded label id as
its only authority.

**When it is offered.** The Revert plans the way back only where what
section 1 reads says it is faithful:

1. the editor does not hold the key (GET answers 404). A key that is
   there again is the state "changed since", with the present state in
   the plan, as for every undo (`internal/gate/undocheck.go:178-182`);
2. no entity holds `(domain, platform, key)`, and the recorded entity
   id is free (`config/entity_registry/list`), as the helper's undo
   checks today (`internal/catalog/helpers.go:968-978`). Otherwise Core
   would give another id (`helpers/entity_registry.py:1700-1702`);
3. the deletion is younger than **29 days**; for an automation recorded
   as switched off, younger than **6 days**. Both are Core's constants
   less one day (`helpers/entity_registry.py:97`,
   `helpers/restore_state.py:33`). The gate hands the Revert the age of
   the change (`Recorded.Age`); past it the undo is the new state
   `expired`, nothing is sent, and the page says that Home Assistant no
   longer keeps what belonged to the object. The owner can still create
   it again by hand from the recorded state, which the page shows.

Point 3 is ADR 0006's rule applied: "a deletion is offered only where an
undo can restore what was deleted" (`docs/adr/0006-…md:153-155`).

**When Core gave back less.** After the POST the comparison may differ:
a label or the area was removed in between, or Core's behaviour is not
what was read. The change is undone — the object exists again — and the
way back returns `*catalog.Differs` with the fields that differ, the
counterpart of `Unconfirmed` (`internal/catalog/catalog.go:314-323`).
The gate marks the change undone, writes `change_undone` with the field
names in the result, and the page shows them. Never silent. One case is
not left to a report: an automation recorded off that stands **on**
after the POST. Inside the window this is not expected; if it happens
the way back deletes the automation again at once and the undo fails as
`change_undo_failed`, saying so.

**Is that a faithful undo?** For the configuration, yes, byte for byte:
Core stores what is posted (ADR, *Writing*), and the body is the
recorded state. For what hangs on the entity, as far as Core restores
it, and the undo says where it did not. Not restored, by nobody: runs in
flight, and history ("undo restores configuration, not history", ADR
0006).

## 4. The tools

| Tool | Tier | Class | Subjects | Endpoints |
| --- | --- | --- | --- | --- |
| `scene_delete` | R2 | `configure:scene` | named: the scene | `Command("config/entity_registry/get")`, `REST("GET", scenePath)`, `REST("DELETE", scenePath)`, `Command("search/related")` (decision 4); undo only: `REST("POST", scenePath)`, `Command("config/entity_registry/list")` |
| `script_delete` | R2 | `configure:script` | named: the script | the same over `scriptPath` |
| `automation_delete` | R2 | `configure:automation` | named: the automation | the same over `automationPath`, and `REST("GET", "/api/states/{key}")` (`components/api/__init__.py:243-257`) for on or off |

The forward DELETE is declared plainly here and stays `.UndoOnly()` on
the three create tools (`automations.go:296`, `scenes.go:439`,
`scripts.go:307`). The POST is `.UndoOnly()` here. So a delete tool
cannot write configuration forward and a create tool cannot delete
forward; the gate's confinement enforces both
(`internal/gate/confine.go:63-70`).

**Arguments:** `entity_id` only, with the kind's pattern; any other key
is refused, as for a helper (`helpers.go:956-958`).

**Plan.** The key and the name from the registry entry (`automationKey`,
`automations.go:79-90`, and its siblings); `Before` is the GET without
`id`; `Attached` from the same entry, for an automation with its state;
`Key` on the plan, so that the deletion groups with the object's other
changes (`changes.Change.Of`, `changes.go:103-108`). No `After`, no
`Left`.

**Apply.** GET first: 404 refuses with nothing sent, because Core's
DELETE answers 400 for a key that is gone (section 1) and a 400 says
nothing. Then DELETE. Then the wait until `config/entity_registry/get`
answers `not_found` for the entity: the view's answer comes before the
hook runs (section 1). No removal in time is `Unconfirmed`: the YAML
item is gone, the change is on record and can be undone.

**The sentence** is `phrase.Sentence{Form: phrase.Delete, Noun, Object:
entity}`, the form the undo of a creation already renders
(`automations.go:364`; `internal/phrase/phrase.go:102-103`). The undo's
is `phrase.Create` with the entity as object (`phrase.go:95-97`).

**The note**, one per kind (`phrase.SceneDelete`, `ScriptDelete`,
`AutomationDelete`, joined into `Notes()`, `phrase.go:186`), every
sentence from section 1:

- automation: once deleted it no longer runs, so what it did by itself
  no longer happens; runs in progress are stopped; `automations.yaml`
  is written anew and loses its comments; whatever names this
  automation is not changed; an undo is offered for 29 days (6 if it is
  switched off) and creates it again with what Home Assistant kept:
  entity id, labels, area, name;
- script: the same, and its action `script.<key>` is gone, so every
  automation, script or dashboard that calls it fails;
- scene: the same without the runs.

**The approval shows**, besides the difference (the stored
configuration as rows that go): the entities the object names, each
with its use and the rules that decided it (as a write shows them);
`Attached` as rows; and who names the object (decision 4).

`docs/tools.md` is regenerated; the catalogue then holds 38 tools of R2.

## 5. The seams

All on security paths; the coordinating session's.

- **`internal/gate/gate.go`, `planned`:** for a kind that acts, a
  deletion (`len(plan.After) == 0`) calls `decideContent` with
  `plan.Before`, in a branch of its own. The switch that sets the note
  (`:817-825`) takes the deletion's note for a deletion.
- **`internal/gate`, undo:** `undoPlan` hands the Revert the change's
  age and `Attached`; `Undo` treats `*catalog.Differs` from the way back
  as made; `UndoState` gets `expired`.
- **`internal/changes`:** `Attached`. And the cut. Today `cut` keeps
  every change that acts, was made and is not undone
  (`changes.go:336-352`) — every such change, not only the newest of
  its object as the step 6 plan's §4 says. A deletion must not be kept
  that way, or it never leaves; and the changes before it must stay
  while the deletion can still be undone, because its undo makes them
  stand again. So: a deletion is not pinned and leaves in the ring's
  order; **when a deletion that was made and is not undone leaves, the
  older changes of its object (`Of`) leave with it**. Once the deletion
  is gone it cannot be undone, so they can never stand again.
- **`internal/gate/written.go`, `readWritten`:** a standing change that
  is a deletion (no `Held`) is no item and is skipped before anything is
  read. Without that line the deletion's Revert answers an absent state
  and the item would be handed to the content check with nothing
  (`:300-302`). What ha-airlock deleted is found in the list of changes,
  with its undo, not on the card.
- **The stand-in** (`internal/provision/provisiontest/home.go`) gets what
  section 1 reads: DELETE answers 400 for an absent key, removes the
  registry entry after the answer, keeps the deleted entry with its
  labels, area, name, icon, entity id and registry id, and gives them
  back on a POST under the same key; a switch per test for "the entry
  stays" and for "a label was removed in between".

## 6. The page

- **A deleted object** is on the card of what ha-airlock wrote until it
  is deleted, and not after (section 5). The list of changes shows the
  deletion like a helper's, with **Undo** while `CheckUndo` finds the key
  absent, and with the new state `expired` after the window. After an
  undo the object is on the card again, under the change that stands
  again.
- **A gone item.** The owner decided after step 6 that an object gone
  from the editor and the registry is left out of the card
  (`internal/gate/written.go:348-375`, `notes/handover.md`, 0.35.1-dev).
  What is left of the step 6 plan's "dismissing": its changes stay
  pinned in the journal for ever, and every load of the card reads the
  editor once for each. Two cases:
  - gone because ha-airlock deleted it: solved by the cut of section 5;
  - gone because the owner deleted it in Home Assistant: decision 5.
    The plan: **Forget** on such a change in the list of changes, an
    administrator's act with an audit record (`change_forgotten`),
    offered only where the server finds the object gone by the card's
    own test. A forgotten change is no longer pinned and no longer
    stands. Nothing is forgotten by observation alone: an object can
    come back with a restored backup, and then it must be listed.

## 7. Guards (which, and the bite line)

Served guards run through `startServerIn`
(`cmd/ha-airlock/serve_test.go`). Each bite proof: the line removed,
the test red with its message, restored, green.

**G1 — `TestServedDeleteDecidesWhatTheObjectNames`**, per kind. Rows,
each refused, audited with place and reason, answered `storedRefused`,
and **no DELETE sent**: the stored object names an entity a rule denies;
one no rule matches; a lock; an unknown entity; a template; for an
automation a `device` trigger and a blueprint. *Repeated:* parked, the
rule on a named entity tightened, approved, repeated: refused.
*Control:* an allowed deletion is parked, approved, and sends one DELETE
on the key; the store no longer holds the item, the registry entry is
gone. Bite: the call of `decideContent` for a deletion in `planned`.

**G2 — `TestServedDeleteIsDecidedByTheRuleOnTheObject`**, per kind, one
row per decision: `deny` and no match refuse; `ask` and `allow` both
park, and nothing is sent before the approval. An approval for one
entity does not run for another; an approval given before the owner
edited the object does not run after (the key binds the state before,
`gate.go:840-842`). Bite: none of its own; it is the tier's guard with
three more rows, and the negative control of G1.

**G3 — confinement**: the three tools in
`TestServedToolsSendHomeAssistantOnlyWhatTheyDeclare` and
`TestServedChangeSendsHomeAssistantOnlyWhatItDeclaresWhenWrittenAndUndone`
(`cmd/ha-airlock/confine_test.go:213`, `:260`). New rows: a delete tool
that posts forward is refused; a create tool that deletes forward still
is. Bite: `.UndoOnly()` on the delete tool's POST.

**G4 — `TestServedDeletionIsUndoneUnderItsKey`**, per kind: delete, undo.
The store holds the item under the same key with a body equal to the
journal's `Before` and no `id`; the entry has its labels, area, name,
entity id and registry id. Refused rows, nothing sent: the key is held
again (`changed_since`); the entity id is taken; the deletion is 30
days old (`expired`); an automation recorded off, 7 days old
(`expired`). *Control:* the same automation recorded on, 7 days old, is
undone. Bite, each red by itself: the comparison of the age; the test
of the entity id.

**G5 — `TestServedUndoSaysWhatHomeAssistantDidNotGiveBack`**: the
stand-in drops a label from the deleted entry. The undo is made,
`change_undone` names `labels`, the page's answer carries it. Second
row: an automation recorded off comes back on: deleted again,
`change_undo_failed`. *Control:* G4's first row names nothing. Bite: the
comparison of the entry with `Attached`.

**G6 — no registry write**: the existing guard that no message of a
tool or its undo carries `labels`, `new_entity_id`, `disabled_by` or
`hidden_by` (ADR 0006) gets the three tools and their undo.

**G7 — `TestServedWrittenLeavesOutWhatHaAirlockDeleted`**: created,
listed; deleted, not listed and not flagged; the deletion undone,
listed again under the creation's client. Bite: the skip of a standing
deletion in `readWritten`.

**G8 — `TestCutLetsAnObjectsChangesGoWithItsDeletion`**
(`internal/changes`): a creation, a deletion, 200 newer changes: both
are gone. The deletion undone: the creation stays. The deletion still
inside the ring: the creation stays. A deletion alone is not kept
beyond the ring. Bite: the line that lets the older changes go.

**G9 — `TestServedDeletionWhoseEntityStaysIsUndoable`**: the stand-in
keeps the registry entry. The call answers unconfirmed, the change is
made, the undo posts. Bite: the wait for the entry's removal.

Covered once the tools exist, unchanged: `TestMain` of
`internal/catalog` (every declaration sent by code),
`TestEveryCatalogueToolOfAKindThatActsHasAContentCheck`, the phrase
tests over `Notes()`.

## 8. Cut, and the measurement

**The order** (decision 1). ADR decision 8 and *Not in this ADR* put the
measurement before the tools: section 3 stands on Core's restore, and
that is read. The plan keeps that order, and it is cheap: ha-airlock can
already create the three objects and delete them (the undo of a
creation). The one thing it cannot do is create under a key again, and
that is one REST POST by the coordinator with the measurement token.

**Objects** (decision 6; the owner names them). Proposed, each made by
ha-airlock's create tool and touching only the sanctioned helper:

- scene "ha-airlock test scene": `input_boolean.ha_airlock_test: "on"`;
- script `ha_airlock_test_script`: `input_boolean.turn_on` on the helper;
- automation "ha-airlock test automation": the step 5 plan's object
  (trigger: the helper goes `on`; a delay of 10 s; the helper off).

Beside them: a label `ha_airlock_measure` (made with `label_create`,
named by no rule) and the empty test area `wohnzimmer_2`. Rules for the
measuring client as in the step 5 measurement, with
`configure:scene|script|automation` on `ask`.

**M — before the build.** Per kind; reads with the measurement token.

0. Before: all entity ids of the three domains; the helper `off`.
1. Created through ha-airlock, approved. Read: the key K, the entity
   id, the registry id.
2. Attached, by the owner in Home Assistant (or by the coordinator with
   the owner's yes for each): the label, the area, a name, an icon, a
   new entity id that the name does not produce
   (`…_measured_x7`); the automation switched **off**. Read back: the
   baseline entry.
3. Deleted: **Undo** of the creation on the page — ha-airlock's own
   DELETE, a path already measured. Read: GET K is 404; the entry is
   `not_found`; the state is 404; for the script, `script.<key>` is not
   among the services. The automation is switched on first in a second
   pass: the helper, switched `on`, stays `on` after 10 s. *Control:*
   before the deletion it went `off`.
4. The one write by hand: `POST` of the recorded configuration under K.
5. Read: the entry under the unique id K. **Claim:** entity id,
   registry id, label, area, name and icon equal the baseline; the
   automation is `off`.
   *Negative control, the same for every field:* the same configuration
   created once more through ha-airlock gets a fresh key. Its entry has
   no label, no area, no name, no icon, an entity id from the alias,
   another registry id, and the automation is `on`. If step 5 reads
   like the control, Core restored nothing and section 3 falls. If only
   the entity id is the alias's, the id is not restored.
6. A label removed in between: K deleted by hand (second write by
   hand), the owner deletes the label, POST again. **Claim:** the entry
   comes back without the label. *Control:* step 5 had it.
7. After: both objects deleted, the label gone, the entity ids equal
   step 0. Core keeps the deleted entries of the test objects for 30
   days; nothing reads them.

Not performable on the instance: the purge after 30 days and the loss
of the stored state after 7 days and a restart. Both would need the
clock moved. The two windows therefore stand on read constants only;
they are the conservative side (an undo refused that would have
worked).

If M contradicts section 1, the build does not start: Fable gets the
result and section 3 is planned again.

**PR A — `0.42.0-dev`** (decision 7): sections 2 to 5, the page's
strings for the notes, `expired` and "differs", G1–G9; `docs/tools.md`,
`CHANGELOG.md`, the tool counts in `CLAUDE.md`,
`docs/changing-configuration.md`; ADR 0008: decision 8 with the
verdict of section 1, *Writing*, *Not in this ADR*, row 7 and
*Unverified*; ADR 0006: the measured undo of a deletion. Gate,
declarations, journal and the composition root's tests are the
coordinating session's; the stand-in's deleted entries and the page's
strings can go to `impl`; Fable reads before the merge.

**Measured after PR A**, through the tools, on new objects of the same
shape:

1. Created and attached as in M 1–2.
2. Refused before parking, the lists unchanged: a deletion while no
   rule matches the object; a deletion after the `control` rule on the
   helper is removed (the content names an entity no rule opens; answer
   `storedRefused`). The rule is restored.
3. Parked: the page shows the sentence, the stored configuration, the
   helper with its rule, the label and the area, the note. Approved,
   repeated: as M 3. The card no longer lists the object; the list of
   changes offers the undo.
4. **Undo** on the page: as M 5, with its control. The card lists the
   object again; the audit holds `change_undone` and names no field.
5. Deleted again; the owner removes the label; undo: the page and the
   audit name `labels`. *Control:* step 4.
6. Deleted again; a script with the same key is created
   (`script_create`): the undo is `changed_since`, nothing written.
   Read on that script's entry whether it took the deleted script's
   label and area (*Unverified*, last point).
7. After: as M 7; the measuring rules removed.

**PR B — `0.42.1-dev`**, only with decision 5: **Forget**
(`changes.Journal.Forget`, the route, the audit event, the button), its
guard: a forgotten change is not pinned, not standing and not offered
again; an object that is not gone cannot be forgotten. Bite: the
server's own test that the object is gone.

## 9. Decisions for the owner

Decided by the owner on 2026-12-02, all seven as recommended: measure
M first, then PR A (`0.42.0-dev`), measured, then PR B.

1. **Measure first, or build first.**
   - *Measure first, by hand: M of section 8, then PR A* (recommended).
     The whole undo rests on Core's restore, and ADR decision 8 says it
     is no basis until measured. M costs two REST calls by hand per
     kind; a wrong reading found after the build costs the build. It is
     also the better architecture: the design is fixed by a measurement,
     not confirmed by one.
   - *Build PR A, then measure through the tools.* One round less; the
     tools exist on the instance before their undo is known to work,
     against the ADR's wording.
   - *Measure on a throwaway Core.* Would also measure the 30 and the 7
     days with a moved clock; it is not the owner's instance, and none
     is set up.
2. **What a client may delete.**
   - *What the rule on the object allows and whose content the rules
     allow — the stored state is decided like a write* (recommended).
     One decision function for writing and deleting; the lock minimum
     holds; a client's reach is the same in both directions. Cost: an
     object with a template or a device trigger, and an item the page
     flags, is deleted by the owner, not by a client.
   - *The rule on the object only.* Every object the rule opens can go,
     whatever it names. Deleting never switches anything; but it ends
     what an automation did for entities the client may not touch.
   - *Only what ha-airlock wrote.* The owner's own objects are safe by
     construction. It makes the journal a second policy beside the
     rules, and an update may already change the owner's objects.
   - *Both conditions.* The narrowest; the same second policy.
3. **How a deletion is undone.**
   - *Post the recorded configuration under the recorded key, let Core
     restore the entry, compare it with what was recorded, and offer
     the undo for 29 days — 6 for an automation that is switched off*
     (recommended). The undo writes no label and no entity id, and
     says where Core gave back less. The windows are Core's own
     periods; inside them an undo cannot switch on what was off.
   - *The same, and write the differing registry fields back.* More is
     restored after the 30 days. The undo becomes a writer of labels,
     the thing the rules select on, and of `disabled_by`.
   - *The configuration only, nothing recorded or compared, no window.*
     The smallest build. An undo after 30 days returns an object
     without its labels, and an automation the owner switched off comes
     back on, with no word.
4. **Who names the object, in the approval.**
   - *Shown to the owner: the automations, scripts, scenes and groups
     that Core's search finds for the entity* (recommended;
     `components/search/__init__.py:61-82`, `:401-432`). The deletion of
     a script breaks its callers silently, and the frontend does not
     ask either. The owner decides with the fact in front of him; the
     client is told nothing.
   - *Refused while anything names it*, as a label's undo is
     (`registries.go:232`). Safe, and it takes the decision from the
     owner where the reference is one he is about to remove as well.
   - *Not in this step.* The note says it in general words only.
5. **A gone item** (the step 6 plan's open point).
   - *Forget, an administrator's act in the list of changes, as PR B*
     (recommended). The journal stays bounded and the card stops
     reading objects that are gone; nothing is dropped on an
     observation.
   - *Nothing.* One pinned change and one read per load for each object
     the owner deletes in Home Assistant. Small today.
   - *Dropped automatically once found gone.* No click; an object that
     comes back with a backup would run unlisted.
6. **The objects of the measurement.**
   - *The three of section 8, new, with the label `ha_airlock_measure`
     and the area `wohnzimmer_2`* (recommended): each touches the
     sanctioned helper only, and no rule names the label.
   - *Other objects the owner names.*
7. **The cut.**
   - *PR A (`0.42.0-dev`), measured, then PR B* (recommended). A is the
     ADR's step and is measurable alone; B is the page's housekeeping
     and touches the journal a second time, after the cut rule is
     proven.
   - *One PR.* One deploy; the measurement then covers two things.

Settled in this plan and not asked: a deletion always waits for an
approval (R2); an undo asks neither the rules nor for an approval (ADR
0006); the arguments are the entity id alone; the forward DELETE is
declared, the POST is undo-only; a deletion ha-airlock made is no item
of the card; a deletion is not pinned in the journal.

## 10. Better than others, better than before, the right cut

- **Than the comparison targets.** Core's editor deletes on one request
  of an administrator, tells nobody what the object did or who calls
  it, and has no undo: the configuration is gone from the file, and
  that the entry returns is a side effect nobody is shown
  (`components/config/view.py:147-165`). Here the owner sees the stored
  configuration, each entity it names with its rule, what hangs on the
  entity and who names it, and can take the deletion back with a
  statement of what came back. ha-mcp: not performable, its tree is not
  on this machine.
- **Than before.** ha-airlock could write what acts but remove it only
  by undoing its own creation. A client now can ask for a deletion, of
  what it could have written and nothing else. The reading of Core
  found what the ADR's sentence did not carry: the state of an
  automation is not in the registry, and an undo after Core's periods
  would switch on what the owner had switched off. The windows close
  that before the first tool exists.
- **The right cut.** The deletion passes the chain every write passes
  and adds one branch to it: the state decided is the one before. The
  undo adds no power: it posts through the endpoint the create tools
  use and reads. What Core restores stays Core's; ha-airlock records it
  and checks it. The journal learns one thing, that a deletion ends an
  object's changes. The page's Forget is apart because it is the only
  piece that is not about deleting in Home Assistant.
- **Is it the best architecture?** Yes, with two costs stated. A client
  cannot delete what the check cannot read, so most of the editor's own
  automations stay the owner's to remove. And the undo of a deletion
  ends after 29 days, or 6, although the journal still holds the
  configuration: the server refuses what it cannot do faithfully and
  shows the state for a creation by hand.

## Unverified

- **That labels, area, name, icon, entity id and registry id come back
  on a POST under the same key**, for each of the three platforms. Read
  (`helpers/entity_registry.py:1689-1712`); measured in M, step 5.
- **That an automation deleted while off comes back off.** Read through
  the restore store (`helpers/restore_state.py:227-231`, `:376-400`,
  `:445-459`); measured in M, step 5.
- **The 30 days and the 7 days.** Read (`helpers/entity_registry.py:97`,
  `:2757-2770`; `helpers/restore_state.py:33`, `:294-306`). Not
  performable on the instance. That a restart is what drops a stored
  state older than 7 days is inferred from the dump skipping it; the
  load was not read.
- **Which entity id a script gets back.** The script sets
  `script.<key>` itself (`components/script/entity.py:258`); how that
  meets a restored, renamed id in the entity platform was not read.
  Measured in M.
- **That the entity is gone when the registry entry is.** Read to
  `helpers/entity.py:1717-1738`; the scene's own removal was not read.
  Measured in M, step 3.
- **How long after the answer the hook runs** (`view.py:162-163`). Not
  measured; the Apply waits and reports unconfirmed.
- **`search/related`**: read to its schema and the four calls for an
  entity (`components/search/__init__.py:61-82`, `:401-432`). Not read:
  whether it needs an administrator, the exact keys of its result, what
  `automations_with_entity` extracts, and that dashboards and templates
  are outside it (inferred from the four calls).
- **`GET /api/states/{entity_id}`** for the automation's state: read to
  `components/api/__init__.py:243-257`; that ha-airlock's user may read
  it is taken from the tools that read states today. Whether the
  endpoint form admits an entity id as `{key}`
  (`internal/catalog/endpoint.go:73-74`) is the implementer's first
  read; `get_states` (`entities.go:156`) is the fallback.
- **Traces and the recorder's history** after a deletion and an undo:
  not read.
- **A YAML item without a registry entry** keeps running after DELETE
  until a reload: inferred from `config/automation.py:35-36`.
- **That the way back may send a forward endpoint** (the registry read
  after the POST): taken from the helper's undo, which reads through
  `find`; `internal/gate/confine.go` was read at `:47-70` only.
- **How ha-mcp deletes**: not performable.
- **A script created under the key of a script deleted within 30 days
  takes that script's labels, area and name.** Inferred from
  `helpers/entity_registry.py:1689-1712`: the key is the client's
  (`components/config/script.py:42`; `script_create` takes it), so a
  client could choose it. This is so today, without this step, where
  the owner deleted the script in Home Assistant. A label is what a
  rule selects on. Not measured; step 6 of the second measurement reads
  it. If it holds it is a finding for `hunt`, apart from this slice:
  scenes and automations get a random key from the server and are not
  affected.
  *Measured 2026-12-03 (second measurement, step 6): holds* — registry
  id, entity id, area, name and icon came back; labels per M step 5.

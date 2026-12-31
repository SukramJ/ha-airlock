# ADR 0057 — A work session approves a scope for a time

- **Status:** accepted, 2026-12-29 (owner decisions); built and
  measured (*Measured*)
- **Amends:** ADR 0005 and `CLAUDE.md` (an approval is bound to exact
  arguments), ADR 0006 (every change of configuration is approved by its
  difference), ADR 0008 (*Deciding*: an `ask` on an entity in content is
  absorbed by the write's approval), ADR 0018 and 0019 (every system action
  has its own approval)
- **Follows:** ADR 0056, which made a single approval one click

## Context

No rule can release a change of configuration or a system action
(`Class.Accepts`, `internal/rules/rules.go`): a dashboard, three helpers and
two automations are six approvals. The owner finds that safe and tedious, and
wants wider access for a limited time, with a few absolute limits.

The threat is an application that was harmless when the session was opened and
then reads text written to steer it: an entity's name, a log line, release
notes. It may call every tool with every argument the checks allow, and the
owner may have walked away. Two reads of the code prepared this decision, one
designing the session, one deriving from the attacker's side what none may
open. Three ways through were found that today only the click closes:

- **An `ask` washed away.** An automation that acts on an entity the owner set
  to `ask` passes the content check, because `ask` is no refusal
  (`judgeNamed`, `internal/gate/content.go`). Written without a click it would
  act on that entity for ever, unasked.
- **Move, then control.** An entity moved into an area whose control is
  allowed can be controlled. The move is decided at both places, but as a
  change of the entity only.
- **The undo buried.** The journal keeps 200 changes (`changes.Keep`). A
  deletion followed by 200 trivial changes could no longer be undone.
  Deletions now have 100 places of their own (ADR 0006).

## Decision

1. **A work session is a second kind of approval, not a rule.** The rules stay
   as they are and are asked first: `deny` wins, no match denies, and no class
   of configuration takes `allow`. A session turns one outcome, "waits for the
   owner", into "runs", and only for what decision 4 covers. Everything else
   waits for its click; a session refuses nothing by itself.
2. **An administrator opens it on the page**, for one client of the local
   profile, with the scope ticked and a time. No tool opens, widens, extends,
   lists or ends one, and an application cannot ask for one.
3. **It is decided for each call, where the gate asks for the approval**, after
   the profile, the rules, the content check and the state were read. The
   journal and the announcement in the audit log come before the write, as
   today. The session is asked once more directly before the write is sent. A
   gate without a session store covers nothing.
4. **What it covers** is an allow-list in code. A tool that is not on it waits.

   | Ticked | Runs in the session |
   | --- | --- |
   | Helpers, areas, labels, names | creating; changing name, icon and settings; changing and deleting what the session created |
   | Dashboards | creating, changing; deleting what the session created |
   | Scenes, scripts, automations | creating; changing and deleting what the session created |
   | *Also existing ones* (off by default) | changing and deleting scenes, scripts and automations that were there before |
   | A backup | one |
   | Apps, each named (none by default) | starting, stopping and restarting the named ones |
   | *Control I am asked about* (off by default) | direct control of an entity a rule sets to `ask` |

5. **What no session covers.** Beside the Never list of `CONCEPT.md` §4, which
   no click opens either, these keep their own approval:
   - control of what the lock minimum guards (`rules.Guarded`), and any change
     to such an entity, its name included: one call is the harm;
   - `update_install` and `core_restart`: neither can be taken back, an update
     runs code nobody here has read, and a restart stops every automation and
     takes the page with the kill switch away;
   - a script or an automation that sends a message: only a reader can judge its
     text (ADR 0055, decision 2);
   - content that is not read whole, or marked unlisted: there the approval
     stands in for a check the server cannot make;
   - content that acts on an entity the rules set to `ask`: the session absorbs
     no `ask`, also where the control of it is ticked, because the automation
     outlives the session;
   - a creation whose entity id configuration already names *(added
     2026-12-31)*: that configuration reads the new object, or acts on it, from
     then on, and the card lists it (`Change.Referrers`);
   - an entity moved to another area, an area to another floor, and the deletion
     of an area, a label, a helper or a dashboard that was there before;
   - a new name for an entity whose control waits for the owner: the next card
     would show a name the application chose;
   - a new name for an area a rule names: the rules hold its id, and the page
     shows the name beside it, so the owner would read a rule as one for
     another room;
   - the settings of a helper whose control the rules do not allow this client,
     unless the session created it: Home Assistant cuts a number to its new
     minimum and maximum, so the settings move the value
     (`components/input_number/entity.py:130-135` @357c709e39a).
6. **Numbers.** The maxima are constants in code.

   | | Default | At most |
   | --- | --- | --- |
   | Duration | 30 min | 120 min, not extended |
   | Ends without a covered call | 15 min | fixed |
   | Writes | 30 | 60 |
   | Automations created | 5 | 10 |
   | Existing objects changed or deleted under the tick | 10 | 20 |
   | App actions | 10 | fixed |
   | Refused writes before it ends | 5 | fixed |
   | Sessions open | 1 | fixed |

   Beyond a number a call waits, except the refusals, which end the session.
7. **It ends** when its time is up, when the administrator ends it or denies any
   call of that client, with the kill switch, a change of the rules, the
   client's revocation or change of profile, and with a restart: it lives in
   memory. It does not come back. An end is on record with its reason; one that
   a restart left without is closed at the start.
   The record `registry_opened` does not end it: creating a helper leaves one
   (measured, ADR 0056).
8. **The owner sees it.** While it is open the page shows client, scope, time
   and writes left, the changes as they come, and "End"; Home Assistant shows a
   notification. Afterwards a review lists every change with its difference,
   what acts first, and what cannot be undone, with an undo for each and one for
   all. The next session opens only once an administrator acknowledged it. The
   review and 60 writes together keep the journal's 200 from dropping a
   session's change unseen.
9. **On record.** Each call keeps its records; the decision stays the rules'
   `ask`, the approver is the administrator who opened the session, and a new
   optional field names the session (ADR 0037 allows added fields and events).

## What is given up

Inside a session the owner sees a change **after** it took effect. That
weakens an invariant, and `CLAUDE.md` will say so with the first code:

> An approval is out-of-band: given on the page by an administrator, never
> through the client. An approval of a call is bound to the hash of its exact
> arguments and expires. A work session approves a scope the server states, for
> one client, and expires; it covers only what the server checks whole.

- **With "also existing ones"** an application that was steered can hollow out
  an automation that protects the house, and nobody notices before the review.
  The owner chose the tick, off by default; the page says so beside it. The
  design had proposed new objects only.
- **App actions and direct control have no undo.** The review lists them as such.
- **What a session wrote stays.** An automation runs on after the end. The flag
  on what ha-airlock wrote against the rules of today (ADR 0008) watches it, and
  "undo all" takes it back.
- **Text the application chose** (names, dashboard headings) is shown to the
  household. No link and no template can stand in it; the review shows all of it.

## Rejected

- **A permanent `allow` for configuration:** the opposite of a limit; it holds
  at three in the morning too.
- **A scope the application proposes:** its text would steer the owner, and a
  steered application would ask each time for the widest.
- **Approving in a notification:** ADR 0002's reason stands.
- **"Approve all" over waiting calls:** it trains the click the approval exists
  to prevent, and an application waiting for one call seldom has a second.

## Better than others, better than before, the right cut

**Better than the comparison targets?** ADR 0005 states what they offer: no
approval in another channel, so nothing to open for a time. Not read again.

**Better than before?** The six approvals above become three to five clicks in
two visits, and further corrections cost none. The approvals that remain are the
ones where the owner's eye is the control.

**Is the cut right?** The rules stay the one policy language. The session is a
sibling of the approval store, asked at the one place that asks for approvals,
and only the page writes it.

## Build

Each step is a pull request with its guards; every "never" of decision 5 gets a
test that is seen to fail with its line removed.

1. The store: open, take, end, numbers, clock, events, the start's settling. Not
   wired.
2. The gate, for what does not act: helpers, areas, labels, names, dashboards; a
   test that every tool of the catalogue states its coverage.
3. The page: opening, the bar, the review, undo all, the notification.
4. Scenes, scripts, automations: new ones, then the tick for existing ones.
5. The backup, the named Apps, the control a rule asks about.
6. The measurement on the test instance, with a client that tries every row of
   decision 5 in an open session.

Planned as two releases, steps 1 to 3 and then 4 and 5; built before either.

Settled with step 1 (`internal/worksession`), by default as recommended:

- **A clock set back to before the opening ends the session**, with its own
  reason. Time is told by the time of day and by a running time; the first to
  say so ends it.
- **A call that shows another profile or another rule set ends the session**,
  also where nobody told the store of the change.
- **The review is on record** (`session_reviewed`) and kept by the store, so a
  restart does not open the way for the next session.
- **"Writes" counts every covered call**, the backup, App actions and control
  included. "Existing" counts objects: a second change of the same one is free.
  What was counted is not given back.
- **An object the session created and deleted is no longer its own**: one that
  has the identifier later may be the owner's.
- **A number out of range is refused, not cut.**
- **An end takes effect though it cannot be recorded**; the next start records
  it, as the end by a restart.

Settled with step 2 (`internal/gate/session.go`, `cmd/ha-airlock/sessions.go`),
by default as recommended:

- **A tool states that a session covers it** (`InSession`); one that does not
  waits. A test lists the covered tools by name, so a new one has to be decided.
- **What is the session's own is told by its state.** The journal's hash of the
  state the session left is compared with the one found. Undone, changed by
  someone else, or another object under the identifier: its deletion waits. An
  undo on the page ends it whatever the state. A state that could not be read
  back waits too.
- **A decision on the very call comes first**: denied stays denied, and one
  approved by a click uses up no number. Only then the session is asked, with
  the approval store locked. A request that waits for a call the session now
  covers is withdrawn, and an earlier call held for it is told that it waits.
- **The session is asked again before the first request that writes**, at the
  connection. Not before the later ones: a dashboard is created and then
  filled, and half a write is worse than one finished a moment late. The kill
  switch stops every request, as before.
  *Amended 2026-12-31:* until then the kill switch was read once, when a call
  came in, and a call already let in still wrote. Now every call that writes,
  in a session or not, is asked at the same place whether what let it in still
  holds (`internal/gate/still.go`): the kill switch, the client's approval, the
  rule set it was decided under, by its hash, and the session. The first that
  does not stops it: nothing is sent, and the outcome names the reason
  (`halted`, `unauthenticated`, `rules_broken`, or the rules' own decision with
  a result that says the rules changed or the session ended). A write that has
  sent its first request is finished, the kill switch included, for the reason
  above. An administrator's undo is not asked: it works while halted.
- **Any call that sets a place waits**, also the place the object has: it may
  have moved since it was read. Creating an area on a floor is covered.
- **A new name waits where any client's rule asks** for the control of the
  entity, not only the caller's, and also as a helper's name.
- **A refused write counts** where the rules or a check refused it. Arguments
  that are none, Home Assistant not read and a tool's own error do not count,
  nor does a denied call sent again.
- **The rules of the page end the session** as soon as another set is in force;
  a grant of the remote profile and a revocation, by the owner or by a token
  used twice, end the client's.

Settled with step 3 (`internal/panel/session.go`, `cmd/ha-airlock/serve.go`),
by default as recommended:

- **The page offers only what a tool declares**: helpers, areas, labels and
  names, and dashboards. The other ticks come with steps 4 and 5; a request that
  names one is refused.
- **What would end a session keeps it from being opened**: the kill switch, a
  broken rule set, a client without a local grant. It is looked at before the
  opening and once more after it, because what happened in between found no
  session to end.
- **"Undo all" is for the ended session.** While one is open the application
  could change again what was just undone. It undoes newest first, goes past
  what it cannot undo, and says how many are left; an object created and deleted
  again is left out, because one that was renamed would come back under another
  identifier; it works while halted, as a
  single undo does. After two minutes it starts no further undo.
- **The journal keeps the changes of the newest session whole**, whatever else
  fills it: 60 writes and 200 places leave a gap when standing changes that act
  fill the journal. A deletion of an object the session changed stays with them.
- **The notification stays until the review is acknowledged**, and names neither
  the application nor the scope. It is sent from one place that reads the
  store's state, so the last one sent is of the last state, and sent again while
  Home Assistant does not take it. A restart of Core removes it, and it is not
  sent again for that.
- **The forecast of a call asks the store without counting.** A decision taken
  on the very call is not foreseen.

Settled with steps 4 and 5 (`internal/gate/session.go`,
`internal/panel/session.go`, `internal/resolve/apps.go`), by default as
recommended:

- **An update is decided by the state it leaves, a deletion by the state it
  removes.** An existing automation whose content uses an asked entity can be
  changed to one that does not; deleting it as it is waits. An `ask` counts for
  what the content acts on, not for what it only reads.
- **Content not read whole or marked unlisted needs no check here**: a write of
  it is refused before anybody is asked.
- **A script's and an automation's alias is a name**: a new one waits where the
  control of it waits.
- **A new name in the entity registry waits for every scene, script and
  automation**: whether a run of it waits is known only once its content is read,
  and the card would show that name.
- **Running waits, also under the tick for control**: a scene, a script and an
  automation act on other entities than the one the call names. Switching an
  automation waits with them.
- **An App is covered by its slug.** The page lists the Apps of the device
  registry without ha-airlock's own; the rules still decide each call.
- **A call that is no change asks the session once more before it is sent**, as
  a change does, and is refused where it has ended.
- **A number without the tick that uses it goes on record as zero.**
- **The review reads what has no undo from the audit log**, back to the record
  of the opening: the journal holds changes of configuration only. A call still
  under way is listed without an outcome. Segments of the log an administrator
  removed are not. It lists
  what acts first, then the other changes, then these.
- **The opening request nests scope and numbers**: both have a field `existing`.

Not covered by a check: an object the session created, deleted in Home
Assistant and made there again exactly as it was, is still taken for the
session's; the journal undoes its deletion. The session is the client's, by its
id: another local grant of the same client shares it. A helper's name, area and
labels in the entity registry are not part of the state compared, so one the
owner only moved is still the session's to delete, and undo brings it back
without them.

## Measured

On the test instance (Home Assistant 2026.12.4), 2026-12-29, by ADR 0043's
restore from 0.116.0: steps 1 to 3 as `21721b3`, all of it as `8023519`. One
client, called by a script. The control of each covered call is the same call
without a session, or without its tick, which waits.

- **What does not act:** 16 calls ran in one session; "undo everything" took
  back 12 changes in under 0.4 s, left out what was created and deleted again,
  and Home Assistant's registries were as before.
- **What acts:** a scene, a script and an automation created, changed and
  deleted under their tick; existing ones waited without theirs and ran with it;
  the number of new automations and of existing objects held; undone, the stored
  configurations were as before.
- **Acts:** control a rule asks about, the restart of a named App (3.5 s) and one
  backup ran; the review listed them. A backup Home Assistant refused, because no
  location was set, had used up the one the session covers.
- **What waits (decision 5), everything of it asked for:** the guarded alarm
  panel's icon and a garage door; places; the names; an asked, a denied and an
  unruled helper's settings; a dashboard, a script on an asked entity; a script
  with a message; a script's run; deletions; an App not named; a second backup;
  a restart of Core. None was counted.
- **Ends:** time (61 s for one minute), idle (901 s), administrator, denied,
  refused, kill switch, rules, revoked, profile and restart, each on record with
  its reason and followed by the notification's text for the review.
- **The page** in German at 1000 px and English at 390 px: no overflow; a change
  was shown within 9 s.

Home Assistant gives a helper that is deleted and created again its earlier name
back; setting that name is then no new name, and is covered.

Not measured: a clock set back, `update_install` in an open session, a second
client beside the session's, an assistant instead of a script. What came after
`8023519` was measured as `75d31ca`: the registry's name of a scene, a script and
an automation waits and its icon does not; a restart of an App under way at the
session's end is in the review, first without an outcome and then with it.

## Unverified

- Whether the page can be reached while Core is down.
- Whether an unusual client sends several calls at once.

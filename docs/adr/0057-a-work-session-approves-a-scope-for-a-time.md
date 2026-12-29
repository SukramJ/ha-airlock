# ADR 0057 — A work session approves a scope for a time

- **Status:** accepted, 2026-12-29 (owner decisions); **being built**: step 1 of
  *Build* is done, nothing is wired yet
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
  deletion followed by 200 trivial changes can no longer be undone.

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
   - an entity moved to another area, an area to another floor, and the deletion
     of an area, a label, a helper or a dashboard that was there before;
   - a new name for an entity whose control waits for the owner: the next card
     would show a name the application chose.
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

Steps 1 to 3 make the first release, 4 and 5 a later one.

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

## Unverified

- Whether the page can be reached while Core is down.
- Whether an unusual client sends several calls at once.

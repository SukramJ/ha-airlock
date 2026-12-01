# ADR 0008, step 6 — the page lists what ha-airlock wrote that acts, and flags it against today's rules

Planned by Fable on 2026-12-01, from ADR 0008 (*The page*, *Order of
building* row 6) and the hand-over of the 0.34.0-dev measurement. The
wiring facts below are read in this repository at `20ba86c`. **No new
Home Assistant fact enters with this step**: the page reads Core only
through the readers the tools' undo already uses, whose Core facts are
cited in the plans of steps 2, 3 and 5.

The owner decided the five points of section 8 on 2026-12-01, all as
recommended; the sections before describe what was decided.

## 1. What is there (read)

- **The journal is a ring of 200.** `Record` cuts the oldest entries
  once there are more than `Keep` (`internal/changes/changes.go:27`,
  `:139-141`). It keeps no entry for a reason; a change of a scene
  written 201 changes ago is gone, and its undo with it.
- **A change names its client, tool, kind, object and key**, and what it
  left: `Held` is the state read back, or the one asked for
  (`internal/changes/changes.go:45-80`, `:85-90`). It does not hold the
  client's profile.
- **Undo already reads the present state of every kind that acts.** A
  tool's `Revert` reads what Core holds under the recorded key and
  returns it as the plan's `Before`
  (`internal/catalog/automations.go:350-357`, `:431-439`,
  `internal/catalog/scenes.go:383-393`; scripts alike,
  `internal/catalog/scripts.go:359`, `:438`). `Gate.Undo` runs it on a
  connection confined to the tool's reading endpoints and compares the
  hash of that state with the hash of `Held`
  (`internal/gate/gate.go:1005-1022`). The state has the form the
  content check read when the change was written: it is what
  `plan.After` was compared with.
- **The content decision is the gate's, in two parts.** `g.check(kind)`
  gives the check of the kind or nil (`internal/gate/content.go:25-48`);
  `decideNamed` reads one snapshot of the registries and decides every
  named entity, in the order lock minimum, unknown entity, rules
  (`:273-325`). `decideContent` wraps both with the audit entry and the
  client's message (`:229-266`). It is called from `planned`, which a
  call, its repetition and a forecast all pass
  (`internal/gate/gate.go:800-805`).
- **The decision about the object itself** is `g.decide`, for an update
  the branch `SourceNamed`: `Decide` over the entity with the
  registries of now (`internal/gate/gate.go:514-539`).
- **A forecast reads Home Assistant through `readOnly`**, which passes
  reading commands and REST GETs and refuses every other
  (`internal/gate/whatif.go:86-114`).
- **The page lists the journal change by change**
  (`internal/panel/changes.go:135-160`) and lays a difference out with
  `viewOf` (`:59-93`). It decides nothing about them. A view's caller is
  the client with the profile of its grant; an unknown client and a
  client whose grants differ in profile have none
  (`internal/panel/inforce.go:31-51`).
- **Which kinds act** is `catalog.Kind.Acts()`: scene, script,
  automation (`internal/catalog/catalog.go:61-63`).

## 2. What an item is

An item is **one object** of a kind that acts, not one change.

- The objects are found in the journal: the changes whose tool's kind
  acts, grouped by kind and key (by object for a scene change of 0.32.0,
  which holds no key; `sceneRecorded` reads its key from the state).
- An object's **standing change** is its newest change that was made
  (`Failed` empty) and not undone. An object without one is no item:
  everything ha-airlock wrote of it was taken back. Undo only ever takes
  the newest standing change back (the hash comparison of section 1), so
  after an undo the standing change is the one before, and its client is
  the one whose approval covers the state that is there again.
- The item's **client** is the standing change's. The whole state after
  a write is checked for the writing client (`decideContent` reads
  `plan.After`), so that client is the one "that wrote it" in the ADR's
  sense, also where another client created the object.
- The item's **present state** is what the standing change's tool's
  `Revert` reads, on a connection confined to the tool's reading
  endpoints over `readOnly`. This is the one mechanism: what the page
  shows as present is what an undo would compare. Three outcomes:
  - the state, with `changed_since` true where its hash is not `Held`'s
    (the owner or the editor changed it; the undo would be refused, and
    the page says so instead of offering it);
  - Core answers 404 (`hacore.StatusError`): the item is **gone**;
  - any other error: the item is **undecided**, with the redacted error.

## 3. The decision per item

Three outcomes, never two: **allowed**, **flagged**, **undecided**. An
item that could not be decided is never shown as allowed.

For an item with a present state, with the rule set in force (one read,
its hash in the answer) and the caller of today:

1. **The client.** No approved grant: flagged, `client_unknown`. Grants
   that differ in profile: undecided (as `caller` answers 409 today).
2. **The object** (decision 2): the decision an update of the object
   gets, `Decide` for the kind's class over the entity. A refusal flags,
   with the verdict's decision and rules. Where the standing change
   never learned its entity (`Object` empty, an unconfirmed creation):
   skipped, and the item says the entity is unknown.
3. **The content**, by the very functions the write passes:
   `g.check(kind)` — nil flags `content_unchecked`, a refusal flags
   `content_refused` with place and reason — then `decideNamed`; its
   refusal flags with the place, the verdict's decision (`lock_minimum`,
   `unknown_entity`, `deny`, `no_match`) and the rules; its error makes
   the item undecided.
4. Otherwise allowed, with the entities, each with its use and the rules
   that decided it — the list the approval page shows.

`decideContent` and the item's decision share one function for step 3
(the check, then `decideNamed`, returning entities or place and
verdict); `decideContent` keeps what is the call's alone: the audit
entry, `given`, the client's message. Two implementations over the same
input are what defeated a bite proof in step 3; there is one.

`decideNamed` is split so that a listing reads the registries once: the
snapshot over the union of all items' entities is read outside, the
deciding takes it.

Nothing is audited, no approval is asked for, nothing counts against a
client's allowance, the kill switch is neither obeyed nor reported: the
listing is a view, as in-force and what-if are.

## 4. The seams

- **`internal/changes`**: `Change.Acts bool` (`json:"acts,omitempty"`),
  set by the gate when it records a change of a kind that acts. `Record`
  cuts the oldest change that is not (acts, made, not undone, and the
  newest such of its kind and key) — decision 1. The journal still knows
  neither tools nor Home Assistant: it is told that a change is to be
  kept while it stands. Entries recorded before the field are not
  pinned; on the owner's instance every measured one is undone.
- **`internal/gate/written.go`** (security path, the coordinator's):
  `func (g *Gate) Written(ctx, set []rules.Rule, callerOf func(client
  string) (rules.Caller, error)) []Written`. `Journal` gets `List`. The
  result per item: kind, object, key, the standing change's id, time,
  client and tool; `State` (allowed, flagged, undecided, gone);
  `Decision`, `Place`, `Reason` (redacted), `Rules`; `Entities`;
  `Present` and `Held` (raw, for the page's rows); `ChangedSince`.
- **`internal/panel`**: `GET /api/v1/written` behind the same guard as
  every route; the interface `Writer` with `Written`, attached in
  `cmd/ha-airlock/serve.go` beside `Forecaster`; `New` refuses a
  configuration without it (fail closed). Each item carries a
  `ChangeView` from `viewOf` with `Held` as before and the present state
  as after, so an edit made outside ha-airlock shows as its rows. States
  are shown as the changes view shows them (unredacted, to an
  administrator). Undo is the existing `POST /api/v1/changes/undo` with
  the standing change's id.
- **`web/`**: the card `airlock-written` (decision 4), strings in
  `en.ts` and `de.ts`, the reasons through the server's message keys.
  Flagged items first, then undecided, allowed, gone.
- **Docs**: `docs/` page of the sidebar, `CHANGELOG.md`, ADR 0008's
  status line and row 6, `CLAUDE.md`'s state of the code;
  `config.yaml` 0.35.0-dev.

## 5. Guards (which, and the bite line)

All through the composition root (`cmd/ha-airlock/written_test.go`)
unless said.

| # | Guard | Bite line |
| --- | --- | --- |
| G1 | ADR row 6. An automation written the served way is listed allowed, with its entities and their rules (*control*); the rule that allowed its target is replaced by a deny through `POST /api/v1/rules`; the same GET lists it flagged, with that rule and `actions[0].target.entity_id[0]` | the call of the shared content decision in `Written` |
| G2 | One verdict, two ways. For each kind that acts (the test fails for a kind of `catalog.Kinds()` that acts and has no case) and each reason — denied target, read-denied trigger or condition entity, lock minimum, unknown entity, a template the stand-in's owner edited in — the item's decision and place equal those in the audit record of a repeated update of the same state | per reason, its branch in the shared function |
| G3 | Fail closed. The registries unreadable, Core answering 500 on the read, a client with two profiles: undecided. A revoked client, a kind whose check is taken away (`g.unchecked`): flagged. None allowed | the error branch; the `client_unknown` branch; the nil check |
| G4 | The object's own decision: `configure:automation` denied for the client flags an item whose content is allowed | step 2 of section 3 |
| G5 | The item set: a failed change, an undone change and a helper's change make no item; two changes of one object make one item with the newer client; after the newer is undone the item is the older client's; 404 makes it gone; an edit in the stand-in sets `changed_since` and the rows | the selection of the standing change |
| G6 | The listing only reads: the stand-in saw nothing but GETs and reading commands, the audit log has no new record, no approval waits. In `internal/gate`: a tool whose `Revert` posts is refused and its item undecided | the `readOnly` wrapping in `Written` |
| G7 | `internal/changes`: 200 later changes do not cut a standing change that acts; once undone, or once a newer change of the object stands, it is cut like any other | the skip in `Record` |
| G8 | The page mounts the card and both languages hold its strings (the existing guards of the bundle and of `page_text_test.go` extended) | the import in `app.ts` |

## 6. Cut, and the measurement

One pull request, 0.35.0-dev (decision 5). The coordinator implements
sections 3 and 4's gate and journal parts itself; the route's layout and
the card may go to `impl` once the gate's result type stands. Fable
reads the gate part before the merge.

Measurement on the owner's instance, with the owner at the sidebar, on
`automation.ha_airlock_test_automation` and the helper
`input_boolean.ha_airlock_test` (the creation is a write the owner
approves; the four measuring rules of step 5 are needed again):

0. The card before: no item. *Control for everything after.*
1. Create the test automation (parked, approved, repeated). The card
   lists it allowed, the helper once for control and once for read, each
   with its measuring rule.
2. The owner adds a deny for control on the helper. Reload: flagged,
   with that rule and the target's place. The automation still runs in
   Core (the helper switched on is switched off after 10 s): the flag
   changes nothing by itself — measured, as the ADR says.
3. The owner removes the deny: allowed again.
4. The owner renames the automation in Home Assistant's editor: the card
   shows `changed_since` and the alias row; an undo of that change in
   the changes card is refused (409). The owner renames it back: plain
   again — if Core stores the same state; else it stays `changed_since`
   and that is recorded.
5. The owner revokes nothing. `client_unknown` is not measured on the
   instance: it would cost the session its grant. On the stand-in only.
6. Undo from the card: the item is gone from the list, the entity from
   Home Assistant. The owner removes the measuring rules.

## 7. Not in this step

- A count of flagged items in `status` or a badge: it would read Core on
  every poll of the status. With the UX block, which also places the
  card.
- Dismissing a gone item, and deleting: step 7. Until then a gone item
  stays listed, last.
- A push when a rule is tightened: the card decides when it is loaded.
- Configuration ha-airlock did not write (ADR 0008, *Consequences*).

## 8. Decisions of the owner

Decided on 2026-12-01, each as recommended.

1. **The journal's ring.** *Recommended:* a standing change that acts is
   not cut (section 4). Otherwise the flag, which the ADR calls the only
   answer to a tightened rule, disappears silently after 200 changes
   while the automation runs on. *Alternative:* the journal as it is;
   the card says it covers the last 200 changes.
2. **What flags.** *Recommended:* the whole decision a repeated write
   would get up to the approval — the object's own (`configure:<kind>`)
   and the content. It is the ADR's sentence literally and it can be
   pinned against a real call (G2). *Alternative:* the content only; a
   client that may no longer configure automations then leaves its
   automations unflagged.
3. **A client that is no longer approved.** *Recommended:* its items are
   flagged, `client_unknown`: no rules of today allow it anything, and
   what it wrote still runs. *Alternative:* undecided.
4. **Where on the page.** *Recommended:* a card of its own, above the
   changes: an item is an object and its present state, a change is an
   event; one list for both would mix the two. *Alternative:* a flag on
   the rows of the changes card.
5. **The cut.** *Recommended:* one pull request, 0.35.0-dev: the journal
   field, one gate function, one route, one card; no part is useful
   alone.

## 9. Better than others, better than before, the right cut

**Better than the comparison targets.** Home Assistant has no notion of
who wrote an automation or of what it may reach, so it cannot say that
one no longer fits a permission. ha-mcp was not read for this
(*Unverified*).

**Better than before.** Until now a rule tightened after a write changed
nothing the owner could see: the gate re-decides a call, never what a
call left behind. After this step the owner sees it where the rules are
edited, with the rule, the place and the undo.

**The right cut.** The decision stays in the gate and is the write's own
function, so the page cannot drift from what a call would be told. The
present state comes from the undo's reader, so "flagged" and "can be
undone" speak of the same state. The journal learns one bit, not kinds.
Is it the best architecture? One respect is not: the flag is computed
when the card loads, not when a rule changes. A decision at the moment
the rules are applied (the draft's check listing what it would flag)
is the better shape and fits the rules card's check; it is left for the
UX block because it changes that card's flow.

## Unverified

- **How ha-mcp handles this.** Not performable: its tree is not on this
  machine.
- **That Core stores the same state after a rename and a rename back in
  its editor** (measurement step 4): the frontend's write was not read.
- **The cost of the listing with many items** on the owner's instance:
  one REST GET per item and one read of the registries; not measured.
- **Journal entries of 0.32.0 without a key** exist only undone on the
  owner's instance (hand-over of the 0.32.0 measurement); grouping by
  object for them is covered on the stand-in only.

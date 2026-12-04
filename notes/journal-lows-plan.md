# 0.45.3-dev — the administrator's turn, one check for the list, one read for a move; two slices planned behind it

Planner's note (Fable), 2026-12-04, on `main` at 0e116f8 (0.45.2-dev).
Home Assistant Core read at `../core` @640ddbbc619. Nothing was run and
nothing but this file was written. The five items are lows 3 and 4 and
the two "out" items of `notes/existence-leak-plan.md` §4, and the
pre-existing low of `notes/handover.md` (an entity registered between the
two reads of a move).

## 1. What is there (read)

### Low 3 — the administrator's lock does not hear the request

- `internal/gate/gate.go:175-180`: `admin sync.Mutex`, "held across Home
  Assistant's answers, up to the gate's timeout".
- `gate.go:1191-1192` (`UndoReport`) and `internal/gate/forget.go:46-47`
  (`Forget`) take it with `Lock()`; the work's own timeout starts after
  it (`gate.go:1197`, `forget.go:66`).
- The timeout is 30 s (`cmd/ha-airlock/serve.go:43`, `:325`). The page's
  server has no write timeout (`serve.go:422`): a request is bounded by
  its client only.
- Failure path: Home Assistant accepts and does not answer; n clicks on
  **Undo** or **Forget** queue; click k answers after k timeouts; a click
  whose browser has gone still takes its turn and asks Home Assistant.

### Low 4 — the list of changes asks twice

- `internal/gate/undocheck.go:80-109` (`CheckUndo`): one timeout per
  change, `late` set at `:102-104`, the rest unchecked (`:95-97`).
- `forget.go:89-106` (`CheckForget`): its own `late` (`:95`, `:103`).
- `internal/panel/changes.go:322` calls the first, `:341` the second for
  the changes found gone. `late` does not cross: Home Assistant silent
  from the start, with one gone object checked before, is two timeouts.
- `forgetGone` (`forget.go:134-162`) runs `undoPlan` a second time for
  every gone object (`:135`): the list reads each of them twice even when
  Home Assistant answers.
- Only the page asks `CheckForget`: `panel/changes.go:43`,
  `cmd/ha-airlock/serve.go:75-77`; tests in `gate/forget_test.go` and
  `panel/changes_test.go`.

### The pre-existing low — a move is decided over two reads of one entry

- `resolve.Read` builds one `Registries` per decision
  (`internal/resolve/resolve.go:88-91`; its only caller is
  `gate.go:562`). Devices and areas are read once in it; an entity's entry
  is read by every `EntityPlaced` (`resolve.go:184`).
- The gate's closure (`gate.go:566-587`) places the subject twice: as it
  is (`:568`) and as the call leaves it (`:572`). Two sendings of
  `config/entity_registry/get`.
- Core answers an id the registry does not hold `not_found`
  (`homeassistant/components/config/entity_registry.py:140-144`,
  `websocket_api/const.py:38` @640ddbbc619).
- Registered between the two: `now` is the entity without an entry (id
  and device class, `resolve.go:204-207`), `moved` is the registered
  entity in the destination. `Decide` decides over both
  (`gate.go:688-699`). What only `now` would carry is the area the entity
  lies in before the move; labels, devices and integration are on
  `moved`. A rule that denies that area does not match.
- **Verdict: observable, not exploitable.** The call is parked with an
  approval request where the rules deny it. Nothing is written: a change
  of configuration always asks, and the repeat after the approval is
  decided afresh (`gate.go:383-388`), by then over a registered entity on
  both reads. The window is between two commands of one decision and the
  client cannot place a registration in it. A helper the client creates
  itself has no device and no area, so nothing is lost for it.
- The other order (entry gone before the second read) is the
  `moved.ID == ""` branch (`gate.go:580-581`), which the hand-over lists
  as unguarded and defensive.

### Out A — the journal is marked before the outcome is on record

- `gate.go:1241` marks the undo, `:1248` appends `change_undone`;
  `forget.go:72` marks, `:77` appends; the take-back marks at
  `gate.go:1145`. An append that fails after the mark leaves the act in
  the journal and not in the audit log; the caller gets the error.
- The R2 write has the same order on purpose: journal `gate.go:978`,
  Home Assistant `:988`, the one audit record of the call last
  (`gate.go:256`); ADR 0006 states only "before the write the gate stores
  before and after in a journal" (`docs/adr/0006-…md:112-115`).
- An R1 action has it too: it runs, then `gate.go:256` appends; a failed
  append withholds the result of an action that happened.
- So the gap is not the undo's: for every call that writes, the audit log
  learns of it only after it. CLAUDE.md's invariant is "audit for every
  call".

### Out B — an unconfirmed deletion that landed stays pinned

- A deletion is unconfirmed where the DELETE got no answer
  (`internal/catalog/deletions.go:217`, `scenes.go:351-356`) or where the
  registry entry had not gone in time (`deletions.go:224-226`). Core
  answers before its hook removes the entry
  (`homeassistant/components/config/view.py:162-165` @640ddbbc619).
- `internal/changes/changes.go:467`: `cut` keeps an unconfirmed deletion
  like a write; the loop at `:473-482` takes a deletion's older changes
  only when the deletion itself is dropped.
- `changes.go:379` and `forget.go:118`: a deletion is not forgettable.
  For it, "landed" is the undo's "as left" (`undoPlan` nil), not
  `ErrGone`; the card leaves it out (`gate/written.go:261-267`).
- Result: the deletion and every older change of its object stay for
  good, shown nowhere as open. It fails toward keeping; nothing runs
  unseen.

### Found beside the items (read, not in the cut)

- The card of what ha-airlock wrote has the pattern of low 4:
  `gate/written.go:262` and `:279` open one timeout per standing change,
  with no `late`; `locate` (`:270`) and `ReadSnapshot` (`:324`) run under
  the request's context alone.

## 2. The cut

| Slice | Items | Why here |
| --- | --- | --- |
| **PR 1, now, 0.45.3-dev** | low 3, low 4, the move's one read | three small fixes, none changes a decision the owner made, each with one guard; about 120 lines of production code in `gate`, `resolve`, `panel` |
| **Slice 2, own session** | Out A as **ADR 0012** (planned in §7, not written) | it changes what the audit log holds for every write; an ADR and a wizard first |
| **Slice 3, after slice 2** | Out B, an administrator's **Confirm** | a new administrator's act; it is born in ADR 0012's order instead of being moved into it later |

Order inside PR 1: low 4 first (it removes `CheckForget`, which low 3
would otherwise touch), then low 3, then the move. PR 1 does not wait for
slice 2: the turn and the single check are what ADR 0012's records are
later written around.

## 3. Changes of PR 1

### 3.1 Low 4 — the list asks once

- `gate/undocheck.go`: `UndoCheck` gains `Forgettable bool`. In
  `CheckUndo`'s loop, under the change's one `runCtx`: where `undoPlan`
  gave `ErrGone` and `forgetStanding` is nil, `Forgettable` is whether
  the entity is gone too. `late` is read after both. A change not asked
  because Home Assistant was late is unchecked and not forgettable.
- `gate/forget.go`: `forgetGone` is split where it already has two halves:
  `goneBy(err error) error` (the switch at `:136-144` over `undoPlan`'s
  error) and `entityHalf(ctx, core, change) error` (`:145-161`). `Forget`
  runs `undoPlan`, `goneBy`, `entityHalf` as today. `CheckForget` goes.
- `panel/changes.go:40-43` (interface), `:337-345` (the second call):
  `m.Forgettable = c.Forgettable` in the loop at `:324-336`.
  `cmd/ha-airlock/serve.go:75-77` goes.
- The JSON the page reads is unchanged (`web/src/api.ts:446`): no bundle.

### 3.2 Low 3 — the turn is waited for with the request, for one timeout

- `gate.go:180`: `admin chan struct{}`, capacity 1, made in `New`
  (`gate.go:194`). `func (g *Gate) turn(ctx) (release func(), err error)`
  selects on the send, `ctx.Done()` and a timer of `g.timeout`.
- `ErrBusy`: "another undo or forget is still running; nothing was done".
  Returned for the timer and for a request that has gone. Known without
  asking Home Assistant, so it is no audit record, as the journal-only
  refusals are (`gate.go:1201-1205`, `forget.go:52-56`).
- The work keeps its own timeout after the turn: a write is never started
  on the rest of a wait. A click answers within two timeouts whatever is
  queued; today it is one per click before it.
- A `Gate` not built by `New` has a nil channel: the send never happens,
  the turn times out, nothing is undone. Fails closed; say so in the
  field's comment.
- `panel/messages.go` (`:59`, `:153`): one key `error.change.busy`, 409,
  mapped in `undo` and `forget` (`panel/changes.go:375-402`, `:428-449`).
  `web/src/i18n/en.ts`, `de.ts` (beside `:417`/`:418`); `make web`.

### 3.3 The move — one read of the entry per decision

- `resolve/resolve.go:73-86`: `Registries` keeps what
  `config/entity_registry/get` answered per id, the entry or `not_found`;
  an error other than `not_found` is not kept. `EntityPlaced` (`:182-200`)
  reads through it. The comment at `:88-90` then holds for entries too:
  the registries of one decision are one state.
- `gate.go:566-587`: unchanged in shape. The comment at `:580` loses
  "vanished between the two reads": the branch is then exactly an entity
  without an entry that the call moves.
- `gate/registry_test.go:527-545`
  (`TestAMoveWhoseSecondReadFailsIsUnresolvedBeforeTheRules`): there is no
  second read. It becomes the read failing from 1 (`unresolved`) with the
  control from 2 (`deny`), renamed to what it then tests.

## 4. Guards, each red first, with its bite line

| Guard | Asserts | Bite: remove, expect red |
| --- | --- | --- |
| G1 `TestTheListOfChangesWaitsOnceForHomeAssistant` (`gate/forget_test.go`, replaces `TestCheckForgetAsksNothingMoreOnceHomeAssistantIsLate`; `silentCore` at `:20-45`) | two gone-looking changes, Home Assistant silent: `CheckUndo` returns within two test timeouts, asks for the first object only, offers no forget | the `late` case in `CheckUndo` (`undocheck.go:95-97`): the second object is asked |
| G2 `TestAGoneObjectIsReadOnceForTheList` (`gate`, the fixture that answers) | one gone standing change: `Forgettable` true, and the editor is asked for its key once; control: the entity still registered → `Forgettable` false | the `entityHalf` call in `CheckUndo`: `Forgettable` false for the gone object |
| G3 `TestServedUndoDoesNotWaitBehindAnotherBeyondOneTimeout` (`cmd/ha-airlock/forget_test.go`, with `provisiontest`'s `Hold`, as `:164-215`) | an undo held in Home Assistant; a second undo of another change returns `ErrBusy` (409, `error.change.busy`) after one timeout, has sent nothing, and left no audit record; a third whose request is cancelled returns at once. Control: without the hold both are undone | the timer case of `turn`: the second undo waits for the hold and is undone |
| G4 `TestAMoveIsDecidedOnOneReadOfTheEntity` (`gate/registry_test.go`) | entity not found on its first read, registered from the second; a rule asks `configure:entity` over everything, one denies the area its device lies in: the record is `unresolved`, nothing waits, `config/entity_registry/get` was sent once. Control: registered from the first read → `deny` | the kept answer in `EntityPlaced`: the call waits for an approval |

`TestServedUndoAndForgetOfOneObjectDoNotInterleave` stays as it is and
must stay green: the turn still serialises.

Fixture: `home` in `gate/gate_test.go:110-127` gets `appearsFrom
map[string]int` beside `failFrom` (an entity answers `not_found` before
its nth read).

Stop conditions for the implementer (each is a successful outcome):
`Hold` cannot keep one undo while a second request is served; the panel's
tests need more than the one interface method removed; `EntityPlaced` has
a caller that needs a fresh read (none found: `resolve.Read` has one
caller); any existing guard of ADR 0007 or 0008 turns red for a reason
other than the renamed test; a new dependency.

## 5. Measurement on the test instance

- **Low 3, low 4 as timeouts: not performable there.** They need a Home
  Assistant that accepts a request and does not answer. The instance
  offers stop and restart; what the checks do against a stopped Core is
  not read, and it is not the same cause. The guards' `silentCore` and
  `Hold` are the measurement.
- **The move: not performable there.** The window is between two commands
  of one decision.
- **What is measured: low 4's merged check still offers what it offered.**
  Client `m10`, 0.45.3-dev: create two automations through ha-airlock
  (approved on the page), delete one in Home Assistant with the admin
  token, read the list of changes through the page's interface. Expect:
  the deleted one `gone` and `forgettable: true`; press **Forget**, audit
  `change_forgotten`.
- **Negative control:** the automation that was not deleted is
  `forgettable: false` and `undoable: true`. A merged check that offered
  forget for everything gone-or-not would show `true` there. Control
  before the update, on 0.45.2-dev: the same two values, so the change is
  shown to move nothing.
- Restore: undo the second creation, rules back to `d7dde984…`.

### Measured (2026-12-04, test instance, client `m10`)

Rules for the measurement: `read-everything` plus `m10-automation`
(`configure:automation` ask, `domains: [automation]`), hash `e4739306…`.
Objects: `automation.m10_lows_a` (change `c339c5df`) and
`automation.m10_lows_b` (change `876808b1`), each a time trigger at
03:00 and a one-second delay, created by `automation_create`, parked,
approved through the page's interface, repeated: `created` (audit
134–139). `m10_lows_a` deleted in Home Assistant with the admin token
(`DELETE /api/config/automation/config/84e84d30…`, 200).

| Version | `m10_lows_a` (deleted in HA) | `m10_lows_b` (standing) |
| --- | --- | --- |
| 0.45.2-dev, control | `gone`, `forgettable: true`, `undoable: false` | `as_left`, `forgettable: false`, `undoable: true` |
| 0.45.3-dev (App update by `/store/reload` and `/store/addons/…/update`, 41 s; status `0.45.3-dev`, bundle `e9dcc7e8…`) | `gone`, `forgettable: true`, `undoable: false` | `as_left`, `forgettable: false`, `undoable: true` |

Forget of `c339c5df` on 0.45.3-dev: 200, `forgotten: [c339c5df…]`, audit
142 `change_forgotten` ("object automation.m10_lows_a forgotten"); the
change then carries `forgotten` and is neither forgettable nor undoable.

The merged check offers what the two checks offered: forget for the gone
object only, undo for the standing one, on both versions alike. What
would have shown it wrong: `forgettable: true` on `m10_lows_b`, or
`false` on `m10_lows_a`, on 0.45.3-dev. The timeouts of low 3 and low 4
and the move stay not performable here, as stated above; their guards
G1–G4 are the measurement.

Restored: `m10_lows_b` undone (audit 143 `change_undone`; both entities
answer `not_found` in the registry), rules back to `d7dde984…`, no
approval and no opened notice left. Audit chain verified to seq 143.

## 6. CHANGELOG, version, docs, ADR

- `config.yaml:8`: `0.45.3-dev`. Patch.
- `CHANGELOG.md`, `[Unreleased]` → *Fixed*: the list of changes waits for
  Home Assistant once; an undo or forget behind another answers after one
  timeout instead of queueing, and not at all for a request that has
  gone; a move is decided over one read of the entity.
- `docs/changing-configuration.md:389-392`: add "or while another undo
  or forget is still running" to where the server refuses a forget; the
  same half-sentence where the undo's refusals are listed.
- No ADR for PR 1. ADR 0006's amendment of 0.39.1-dev ("the list also
  runs that same check", `0006-…md:132-136`) still holds as written.
- `notes/handover.md`: lows 3 and 4 and the move closed; Out A, Out B and
  the written card's timeouts open, with their slices.

## 7. Slices 2 and 3, planned

### Slice 2 — ADR 0012: a write is announced to the audit log before it is made

Not written here. The brief for it:

- **Statement to decide:** every act that writes — an R1 action, an R2
  change, an undo, a forget, a take-back — appends an intent record
  before anything is sent or marked; if that append fails, nothing
  happens. The outcome is a second record that names the first by its
  sequence number. An intent without an outcome is itself the finding:
  `audit verify` and the page's audit view name it.
- **To read first (Fable, fact note):** `internal/audit` (entry shape,
  what verify checks, what a sequence number is), `gate.go:244-260`,
  `:975-1050`, `:1115-1171`, `:1187-1252`, `forget.go:42-81`, the page's
  audit view and `docs/audit-log.md`; ha-mcp for what it records.
- **Questions the ADR answers:** which acts get two records (decision 3
  below); whether a read keeps one; what the outcome record repeats;
  what the log's reader sees for the old single records; whether the
  journal's mark may still precede the outcome record (it may: the intent
  is on record).
- Size: every write path and every guard that counts audit records. Its
  own plan after the ADR is accepted.

### Slice 3 — Out B: Confirm

- An administrator's act, `Gate.Confirm`, under the turn: reads by the
  undo's check that the deletion is as left and by the card's second half
  that the entity is gone; then the journal notes `Confirmed` (who, when)
  on the change. `cut` keeps an unconfirmed deletion only while it is not
  confirmed (`changes.go:467`). The deletion keeps its undo, exactly as a
  deletion whose answer arrived.
- The list offers it through the same single check (`UndoCheck`), so
  PR 1's shape carries it.
- Guard, sketched: an unconfirmed deletion, confirmed, is cut with its
  object's older changes once over `Keep`; control: unconfirmed and not
  confirmed stays. Bite: the `Confirmed == nil` term in `cut`.

## 8. Commits of PR 1, each green

1. `test(gate,cmd)`: G1–G4 and the fixture, red.
2. `fix(gate,panel)`: one check for the list; G1, G2 green; bites.
3. `fix(gate,panel,web)`: the turn, `ErrBusy`, the key, the bundle; G3
   green; bite.
4. `fix(resolve)`: one read per decision; G4 green; bite; the renamed
   test.
5. `docs`: comments, `changing-configuration.md`, `CHANGELOG.md`,
   `config.yaml`, hand-over.

`make ci` once at the end. No agent: `gate`, `resolve` and the
composition root's tests are the coordinating session's; Fable reads the
diff before the merge (security path).

## 9. Open decisions for the owner

1. **The move: code or a stated reason?**
   - *Recommended:* one read per decision (§3.3). A decision that reads
     one state cannot disagree with itself; it removes the cause instead
     of arguing that the effect is harmless, and it makes the
     `moved.ID == ""` branch mean one thing.
   - A comment only: nothing is written either way; the race stays and
     stays unguarded.
2. **What a click behind another gets.**
   - *Recommended:* it waits one timeout for its turn, then "still
     running; nothing was done", no audit record. Bounded, and nothing is
     started on the rest of a wait.
   - It waits as long as its request lives: simpler, but the page hangs
     for as many timeouts as clicks are queued.
   - It is refused at once: shortest, but two administrators undoing two
     things get a refusal for no fault.
3. **Out A's scope, for the ADR's brief.**
   - *Recommended:* every act that writes, R1 included. The gap is the
     same line for all of them; an order that holds for undo and not for
     the action it undoes is two shapes.
   - R2 and the administrator's acts only: fewer records, R1 keeps the
     gap.
   - Leave it and state the reason in ADR 0006: the journal carries the
     trace for R2; for R1 nothing does.
4. **Out B: how the pinned deletion is released.**
   - *Recommended:* **Confirm**, slice 3. It gives the deletion the state
     it would have had with its answer, undo included.
   - Extend **Forget** to it: one offer fewer on the page, the undo of
     the deletion is given up.
   - Leave it: it fails toward keeping; the journal grows by such changes
     for good.
5. **The written card's timeouts (found beside the items).**
   - *Recommended:* its own small PR after this one, read first: it also
     needs `locate` and `ReadSnapshot` bounded, which is not read.
   - Into PR 1: the same pattern, but a third page path in a PR whose
     guards are about the list.

**Decided by the owner (wizard, 2026-12-04), all as recommended:** the
move reads the entry once per decision (§3.3); a click behind another
waits one timeout for its turn, then "still running", `ErrBusy` (§3.2);
ADR 0012 (slice 2) covers every act that writes, R1 included; Out B is
released by an administrator's Confirm (slice 3); the written card's
timeouts get their own small PR after PR 1, read first.

## 10. Better than others, better than before, the right cut

- **Than others:** ha-mcp has no journal, no undo and no administrator's
  act to serialise or to record; there is nothing to compare the turn or
  the single check with. Its audit trail was not read for slice 2:
  unverified, in the ADR's brief.
- **Than before:** the list asks Home Assistant once per change instead
  of up to twice and waits one timeout instead of two; a queued click is
  bounded by two timeouts instead of one per click before it, and a
  request that has gone asks nothing; a move is decided over one state of
  the entity. No decision of an allowed or refused call changes except in
  the race of §1.
- **The cut:** PR 1 holds what a guard can prove and no owner's decision
  moves. Out A is cut off because its sound form reaches every write and
  the audit log's meaning: an ADR. Out B is behind it because it adds an
  administrator's act, and adding it first would add one more path to
  convert. The page asks one question of the gate (`CheckUndo`) instead
  of two that must agree; the gate keeps the two halves of "gone" as two
  functions because `Forget` needs both again, read now.

## Unverified

- Nothing was run. Every failure path is read, none measured; G1–G4 red
  before the change is the first measurement.
- That `provisiontest`'s `Hold` can hold one undo while another request
  is served (G3); read only as far as `home.go:86-89`, `:398-400`.
- What `CheckUndo` and the list do against a stopped Core (§5), and
  whether `internal/hacore` bounds a command by itself.
- The written card's `locate` and `ReadSnapshot` under a silent Home
  Assistant (`written.go:270`, `:324`): not read beyond their calls.
- Whether the take-back (`gate.go:1115-1171`, mark at `:1145`) needs the
  turn: not read; it runs inside the write, which the journal's
  `writing` covers only until `Settle`.
- `internal/audit`'s entry and verify were not read for slice 2; "names
  the first by its sequence number" assumes the log has one.
- The panel tests' doubles of `Changes` (`panel/changes_test.go`, four
  mentions): counted, not read.
- The line of `docs/changing-configuration.md` that lists the undo's
  refusals: not located; `:389-392` is the forget's.
- The Core lines were read at @640ddbbc619; the comments in the repo cite
  the same lines at @78677c03648 and @cb180946f06, which were not
  compared.

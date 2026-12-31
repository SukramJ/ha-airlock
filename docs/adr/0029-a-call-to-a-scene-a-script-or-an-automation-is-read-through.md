# ADR 0029 — A call to a scene, a script or an automation is read through

Status: accepted, 2026-12-16 (0.82.0-dev; called content slice,
[`notes/called-content-plan.md`](../../notes/called-content-plan.md)).
Supersedes ADR 0026 decision 9's "a call to another script" among what
makes a run unread, and ADR 0027's consequence that a script that calls
another script, a scene or an automation is not changed. The reference
facts were read by Fable at core `4bd327bcfb7`; paths without a prefix
are relative to `homeassistant/`. Every Core fact is read from source,
not measured, unless the section *Measured* says otherwise.

## Context

ADR 0026 runs a scene, a script and an automation as what they do: the
gate reads the content at the call, decides every entity it names and
binds the approval to its text. ADR 0027 widened the services the check
reads to the 47 the control tools call. A step that calls another scene,
script or automation was still `indirect`: the run waited as unread, the
remote profile was refused it, a write was refused, and the approval
said only that ha-airlock could not read everything the script does.
That is the common shape of a script that composes others, and an
approval of an opaque sentence trains the owner to approve opaque
sentences.

How Core runs such a call:

- A step's service call runs blocking in the script's context
  (`helpers/script.py:1326-1331`); a `scene:` step is `scene.turn_on` on
  that entity (`:1374-1384`).
- `script.turn_on` starts each script with `wait=False`
  (`components/script/services.py:33-40`); that run gets a new, empty
  script stack, since "scripts are allowed to recursively turn
  themselves on when not waiting" (`components/script/entity.py:375-378`).
  Core stops recursion only for the `restart` and `queued` modes within
  one stack (`helpers/script.py:2207-2228`): a cycle through
  `script.turn_on` is legal and unbounded.
- `script.<unique_id>` is a service of its own, registered under the
  script's unique id, not its entity id, with `wait=True`
  (`components/script/entity.py:438-441`, `:454-461`).
- `automation.trigger` passes the caller's context on
  (`components/automation/services.py:30-41`), with `skip_condition`
  defaulting to true (`:71-76`); the actions run under a new context
  whose parent it is (`components/automation/entity.py:487-489`), on an
  empty script stack, since "automations are allowed to recursively
  trigger themselves" (`:574-580`): a cycle through it is as legal as
  one through `script.turn_on`.
- `automation.turn_on` arms the triggers and runs no action
  (`components/automation/entity.py:453-456`, `:725-744`); a trigger
  armed may fire at once, for example on an MQTT message the broker
  retained (`components/mqtt/client.py:1134-1135`, `:1412-1419`).
  `automation.turn_off` detaches the triggers and, with `stop_actions`
  (default true, `components/automation/const.py:22`), stops runs in
  progress; it runs nothing (`components/automation/entity.py:746-762`).

## Decision

1. **The calls followed are the services the run tools call** (plan N1):
   `script.turn_on`, `scene.turn_on` and the `scene:` step,
   `automation.trigger`, `automation.turn_on`, `automation.turn_off`, by
   ADR 0027's rule that a service joins when a tool calls it. A call to
   `script.<id>` stays unread: it names the script by its unique id,
   which the entity id need not equal. A toggle and `scene.apply` stay
   unknown services.
2. **A followed call takes no data** (plan N2): `variables`,
   `transition`, `skip_condition` or `stop_actions` make it unread. A
   callee read whole holds no template, so variables would change
   nothing it does; the set of entities is the same whether conditions
   are skipped or not. `data: {}`, which the frontend writes, is
   accepted.
3. **`content` returns the calls, the gate follows them** (plan N3).
   `content.Named.Calls` lists each call with its entity, its service
   and its place; four `…Calling` reads return them, and the four reads
   before them keep refusing a call, so a caller that does not follow
   cannot let one through. `internal/gate/follow.go` reads each callee
   as its own run tool reads it (`readScene`, `readOwnRun`), never the
   editor's file: `content` stays pure and only the gate reads Home
   Assistant (ADR 0026, decision 4).
4. **The reading is bounded** (plan N4): depth 4 and 16 callees per
   decision; past either, what calls it is unread.
5. **A cycle is unread** (plan N5). A call back to a configuration on the
   path that reaches it is not read; the run waits, the remote profile
   is refused, a write is refused. Core runs a cycle through
   `script.turn_on` or `automation.trigger` without bound. The rule is
   stricter than Core where the call back is `automation.turn_on` or
   `turn_off`, which run no action: an automation that turns itself off
   is refused as a cycle. That is an
   over-refusal, not a hole; reading the closure is the easy direction
   to move later.
6. **A callee is decided as its own tool decides it** (plan N6): first
   for `control` on its own entity, then every entity its content
   names, each with the floors of its class. A lock in a callee makes
   the run ask and refuses the write (`judgeNamed`, ADR 0027). A service
   of the Never list in any callee read refuses the whole; it is looked
   for in the callee's whole configuration, before anything else, so a
   callee that cannot be read whole is searched for it too. Such a
   callee does not stop the reading of the others, so it hides neither a
   Never service nor a denied entity of a later callee; what it calls in
   turn is not known, and the run waits as unread. *Amended 2026-12-31:*
   what it names in call position is searched for the Never list, at most
   sixteen more within the same depth (ADR 0026, decision 12).
7. **The run, the write and the written view follow** (plan N7). A write
   that calls a callee that cannot be read whole, or that holds a Never
   service, is refused `content_refused` at the call's place, with a
   fixed reason; the client is never told what the callee holds. The
   page's flag of what ha-airlock wrote decides the callees' entities
   after the object's own. A read names the callee as one more entity
   read. A written script that calls another runs, later, whatever the
   owner makes of the callee without the gate; that is the owner's act,
   as with any content the owner edits.
8. **Every callee binds the approval** (plan N8). `ContentFact.Called`
   holds each callee's entity and the SHA-256 of its text (of a scene,
   of its entities), sorted, in `Facts.Binding`; a callee changed after
   the approval makes the run wait again (ADR 0026, decision 10). A run
   that calls nothing is bound as before. *Amended 2026-12-31:* so does the
   approval of a write whose configuration calls something: the key holds
   the callees beside the state before (`planned`, `internal/gate/gate.go`),
   so the entities the owner was shown are the ones judged at the write. A
   work session needs no such binding: a call it covers is decided and
   written in one pass, nothing waits in between.
9. **A scene whose members are scripts, automations or scenes stays
   unread** (plan N9): the scene's state names no state per member, and
   Core's reproduce of such a member would need its own read. `group`
   stays indirect: it forwards (ADR 0010).
10. **The approval sentence is unchanged**: the callee and every entity
    it acts on or reads are among the listed entities, so "acts on or
    reads the entities listed below" holds.

### Guards

- `TestScriptWithoutCallsOptionStillRefusesIndirectTargets` (the
  indirect line of `targetDomain`, the calling switch before the scene
  step and before a followed service),
  `TestCallingReadsRefuseWhatACallCannotBeFollowedThrough` (the data
  refusal)
  (`internal/content`); `TestCalledServicesAreTheRunToolsServices`
  (`internal/catalog`, an entry of the table).
- `TestFollowStopsAtACycleAndAtTheBound` (`internal/gate`): the path,
  depth and count checks, one bite each.
- `TestServedRunOfAScriptCallingAScriptIsDecidedByTheCalledContent`
  (the merge line; the remote cases),
  `TestServedCalledContentChangedAfterApprovalWaitsAgain` (`Called` in
  the binding), `TestServedWriteCallingAnUnreadScriptIsRefused` (the
  refusal line and the follow line of `decideContent`),
  `TestServedWrittenScriptIsFlaggedByWhatItCalls` (the callee judge
  line of `judgeWritten`) (`cmd/ha-airlock`).

Each bit when its line was removed (PR #295, PR #297).

## Consequences

- A script that starts other scripts, activates scenes or triggers
  automations on entities the rules allow runs without an approval, and
  for the remote profile where a rule names it; before, it waited as
  unread and was refused remote.
- One denied entity anywhere in the called content refuses the run, and
  the record names it; before, the owner was asked to approve a run whose
  effect was hidden.
- R2 may write a script or an automation that calls a scene, a script or
  an automation the server reads whole.
- A cycle, a call to `script.<id>`, a followed call with data, a scene
  of scripts, a callee past the bound: unread as before.
- `content.Script`, `Automation`, `RunningScript` and
  `RunningAutomation` have no caller outside `internal/content` now;
  they stay as the refusing form of the check.

## Better than others, better than before, the right cut

**Better than the comparison targets.** `script.turn_on` itself checks
no permission (`components/script/services.py:36`,
`helpers/service.py:375-418`); the entity services a script calls carry
the caller's context and are checked for a user who is not an
administrator (`helpers/service.py:711-718`). Core's check follows the
call as a user's rights, not as a decision of what the content does. Here every entity at every depth is decided by
the owner's rules for this client, before the run, and bound to the
approval. ha-mcp runs a script by name and reads
nothing (Fable's account for the plan; ha-mcp is not on this machine,
so the comparison is not re-read).

**Better than before.** Nested content was unread, which asked the owner
to approve an opaque sentence, or was refused in a write. Now it is
decided per entity and bound to every text involved.

**The cut.** `content` stays pure and returns questions (`Calls`); the
gate, which alone reads Home Assistant, answers them. The same seam can
carry `select_source` in a script (a question "player, source" answered
from the `source_list` the gate reads), so that becomes an entry, not a
mechanism.

## Measured

On the test instance, 2026-12-16 (Core 2026.12.0; helpers
`input_boolean.m31_ok`, `m31_no`, `m31_ask` and scripts `script.m31_a`
… `m31_j` written with the admin token; rules: `control` allowed on the
scripts and `m31_ok`, denied on `m31_no`, asked on `m31_ask`,
`configure:script` asked, and a rule for the remote profile allowing
`control` and `read` on the scripts and `m31_ok`; all removed afterwards,
the rule set back to `454b1481…`). The negative control ran first on
0.81.4-dev, the rest on 0.82.0-dev:

- **A calls B, B acts on an allowed helper.** 0.81.4-dev: the run waited
  as unread (record: "an entity of the domain script acts on
  configuration the check does not read"), and the remote client was
  refused. 0.82.0-dev: it ran at once, `m31_ok` turned on; the record's
  facts hold `script.m31_b` with its hash; the remote client ran it too.
- **B acts on a denied helper.** 0.81.4-dev: the run waited as unread.
  0.82.0-dev: refused `deny`, the record naming `input_boolean.m31_no`
  and the rule, the client told no entity; `m31_no` stayed off.
- **B changed after the approval.** Approved and repeated unchanged, the
  run of `m31_f` (calling `m31_e`, which acts on the asked helper) ran
  (the control). Approved again, then `m31_e`'s alias changed: the
  repeat returned *not run yet*, a new approval was parked, `m31_ask`
  stayed off.
- **A cycle.** `m31_g` calling `m31_h` calling `m31_g` waited as unread
  locally (record: "script.m31_g calls script.m31_h calls script.m31_g,
  a cycle") and was refused `remote_profile` to the remote client.
- **A script's own service.** `m31_i` calling `script.m31_b` as a
  service waited as unread and was refused `remote_profile`.
- **A write.** 0.81.4-dev refused `script_create` of a script calling
  `m31_b` and one calling `m31_j` (a template) alike. 0.82.0-dev: the
  first waited for the approval (denied), the second was refused
  `content_refused`, the record naming `script.m31_j` and the template,
  the client the place and a fixed reason.

# Called content slice: plan (ADR 0029, a script or an automation that calls a scene, a script or an automation is read through the call)

Planned by Fable on 2026-12-16. Core read at `4bd327bcfb7` (2026-12-10);
earlier plans cite `7cabde12812` and `cb180946f06`, so the citations of
this slice carry `@4bd327bcfb7`. Every Core fact below is read from
source and is **inferred**, none measured; the coordinator checked every
range below against the named lines. Nothing was run on 172.18.4.36.

## 1. The slice and why

Out of scope in [content-services-plan §2](./content-services-plan.md):
`select_source` in a script (A1), a script calling a scene, a script or
an automation (A2), a feature check for the tools that do not always wait
(A3), Core's further fields (A4). Plus three lows from the hand-over of
2026-12-13 (B).

**Chosen: A2 as ADR 0029, with B as a small first PR.**

- A2 before A1: a call to a script or a scene is the common shape that
  today makes a run wait as unread and refuses a write. A1 is one service,
  and it has no stable answer for a write (`source_list` is live state).
  A1 becomes an entry on A2's seam (§6).
- A3 was decided against (D8), and nothing new argues for it. A4 is not a
  slice (D1).

## 2. Core facts (`homeassistant/`, `@4bd327bcfb7`, read, not measured)

- A step's service call runs blocking in the script's context:
  `helpers/script.py:1326-1331`.
- The `scene:` step is `scene.turn_on` on that entity:
  `helpers/script.py:1374-1384`.
- `script.turn_on` starts each script with `wait=False`:
  `components/script/services.py:33-40`; that run gets a new, empty
  script stack, "scripts are allowed to recursively turn themselves on
  when not waiting": `components/script/entity.py:375-378`.
- Core stops recursion only for `restart` and `queued` modes within one
  stack: `helpers/script.py:2207-2227`. A cycle is legal and unbounded.
- `script.<unique_id>` is a service of its own, registered under the
  unique id, with `wait=True`: `components/script/entity.py:438-441`,
  `:454-461`.
- `automation.trigger` runs in the caller's context
  (`components/automation/services.py:30-39`), with `skip_condition`
  defaulting to true (`:71-76`).

## 3. Decisions (all by default (recommendation); none hits a hard limit)

| # | Question | Options | Choice | Reason |
| --- | --- | --- | --- | --- |
| N1 | Which calls are followed | (a) the services the run tools call; (b) also `script.<id>`, toggle, `scene.apply` | (a): `script.turn_on`, `scene.turn_on`, the `scene:` step, `automation.trigger`, `automation.turn_on`, `automation.turn_off` | ADR 0027 D1's rule: a service joins when a tool has it. `script.<id>` is named by the unique id, not the entity id; it stays unread and is named in the ADR |
| N2 | Data of such a call | open, or none | None: `variables`, `transition`, `skip_condition`, `stop_actions` make the call unread | The tools send none. A callee read whole holds no template, so variables change nothing; the entity set is a superset whether conditions are skipped or not |
| N3 | Where the recursion lives | (a) in `content`, with a reader passed in; (b) `content` returns the calls, the gate follows them | (b): `Named.Calls []Call{Entity, Service, Place}`, followed in a new `internal/gate/follow.go` | `content` stays pure (D7); running content is read only by the gate (ADR 0026, decision 4) |
| N4 | Bound | — | Depth 4 and 16 objects per decision; beyond that, unread | Bounded Core reads per call; can be relaxed later |
| N5 | A cycle | (a) read the finite closure; (b) unread | (b): the run waits, a write is refused | A cycle runs unbounded in Core (§2); moving from asking to reading later is the easy direction |
| N6 | The callee itself | — | Decided for `control` first, then its content, as its own tool does | One meaning of `control` (ADR 0008) |
| N7 | Which consumers follow | (a) the run only; (b) the run, the write and the written view; a read names the callee for `read` only | (b) | One shape. A write calling an unread callee stays `content_refused`; a lock in a callee makes the run ask and refuses the write (`judgeNamed`, existing) |
| N8 | Binding of an approval | the top hash only, or every callee | `ContentFact.Called []{Entity, Hash}`, sorted, in `Facts.Binding`; a scene callee is bound by its members | A changed callee waits again (ADR 0026, decision 10) |
| N9 | A scene whose members are scripts, automations or scenes | follow, or keep unread | Keep unread (`run.go:103`, `content.go:136`) | The scene's state names no per-entity state; the reproduce semantics would need their own read |
| N10 | `group` | — | Stays indirect | It forwards (ADR 0010) and is not content |
| N11 | Record | amend, or new | New ADR 0029; the index notes that it supersedes ADR 0026 decision 9's "a call to another script" and ADR 0027's consequence | A landed ADR is not edited (`docs/adr/README.md:4-5`) |

The two least certain defaults, both reversible towards looser: N5 (a
cycle unread rather than its closure read) and N7 (a write follows calls;
a written automation later runs a callee the owner may change without
the gate, which is the owner's act, as with direct content).

## 4. PRs

- **PR 0, the lows.** `web/…/airlock-what-if.ts`: bump the request in
  `onClient` and clear the answer; the written view's facet shows the
  translated state label; `TestServedUndoDoesNotWaitBehindAnotherBeyondOneTimeout`
  without a wall-clock margin (a synchronising channel).
- **PR 1, `internal/content`.** `Named.Calls`; `serviceCall` and the
  `scene` step record a call for the N1 services instead of refusing;
  the N1 services in a small table beside `knownServices`, data `none`.
  Fail closed by construction: the existing `Script`/`Automation` keep
  refusing; a new `…Calling` variant returns the calls, so an old caller
  cannot let a call through.
- **PR 2, `internal/gate`, `internal/catalog`** (security path,
  coordinator's own). `follow.go` with a visited set and the N4 bound;
  `readRun` merges members and reads; `ContentFact.Called` in the
  binding; `decideContent` and the written view follow; the approval
  sentence names "and what script X does".
- **PR 3.** ADR 0029, CHANGELOG, `config.yaml` minor bump (in PR 2),
  the measurement, the hand-over.

## 5. Guards (each bite proven by removing the named line)

| Guard | Bites on |
| --- | --- |
| `TestServedRunOfAScriptCallingAScriptIsDecidedByTheCalledContent` (a denied entity in the callee refuses; a lock in the callee asks) | the merge line in `follow` |
| `TestServedCalledContentChangedAfterApprovalWaitsAgain` | `Called` in the binding |
| `TestFollowStopsAtACycleAndAtTheBound` | the visited check and the depth check, one bite each |
| `TestServedWriteCallingAnUnreadScriptIsRefused` | the unread-to-refusal line in `decideContent` |
| `TestScriptWithoutCallsOptionStillRefusesIndirectTargets` | the indirect line of `targetDomain` |
| `TestCalledServicesAreTheRunToolsServices` (`internal/catalog`) | the N1 table |
| the remote-profile test, extended | a followed but unread run stays refused remotely |

## 6. Measurement plan (172.18.4.36, objects `m31_*`, removed afterwards)

1. Script A calls script B, which acts on an allowed helper: A runs
   without approval. Negative control: before the build, the same call
   waits as unread.
2. B acts on an entity under a deny: A is refused; the record names B's
   entity.
3. Under an approval, B is edited: A waits again.
4. A calls B, B calls A: A waits as unread.
5. A calls `script.m31_b` as a service: unread.
6. `script_create` of a script calling B, with B holding a template:
   `content_refused`.
7. Remote profile: cases 4 and 5 are refused `remote_profile`.

## 7. Better than others, better than before, the right cut

- **Others.** ha-mcp runs a script by name and reads nothing (Fable's
  account; ha-mcp is not on this machine, so the comparison is not
  re-read). Core's permission check for `script.turn_on` sees only the
  outer entity. Here `control` means the same at every depth.
- **Before.** Nested content was unread, which trains the owner to
  approve an opaque sentence, or refused in a write. Now it is decided
  per entity and bound to every text involved.
- **The cut.** `content` stays pure and returns questions (`Calls`); the
  gate, which alone reads Home Assistant, answers them. The same seam
  later carries `select_source` (a question "player, source" answered
  from `source_list`), so A1 becomes an entry, not a mechanism.

## 8. PR 2 as built (2026-12-16, 0.82.0-dev)

- `internal/gate/follow.go`: `follow` reads depth first, each callee once
  (`seen`), a call back to one on the path a cycle (unread), depth 4 and
  16 callees (unread past them). A callee with a service of the Never
  list stops the reading and refuses; one that cannot be read whole is
  noted (the first reason) and the reading goes on, so that it hides
  neither a Never service nor a refused entity of a later callee
  (Fable's hunt of the first cut, medium-low, fixed; guard: the case
  "never behind unread"). `readCallee` reads a scene by
  `readScene` (its entities hashed into `Called.Hash`), a script or an
  automation by `readOwnRun`.
- `readRun` = `readOwnRun` + `follow` + `merge`: the callees' entities
  join `Members`/`Reads`, `ContentFact.Called` joins the binding (only
  where the run calls something, so every other run's binding is as
  before).
- Writes: `contentCheck` returns the `…Calling` reads; `decideContent`
  decides the configuration's own entities (the callee for control
  among them), then `decideCalled` (`content_refused` for an unread or
  never callee, then `judgeNamed` at the call's place). The root is
  `plan.Object`, or the entity a creation names.
- Written view: `readWritten` follows with the reading's read-only Core,
  `judgeWritten` decides the callees' entities after the own ones.
- A read (`withholdUnreadable`) names the callee as one more entity read.
- Guards with bite proofs: `TestServedRunOfAScriptCallingAScriptIsDecidedByTheCalledContent`
  (merge line; also the remote cases), `TestServedCalledContentChangedAfterApprovalWaitsAgain`
  (`Called` in the binding), `TestFollowStopsAtACycleAndAtTheBound`
  (path, depth and count checks, one bite each),
  `TestServedWriteCallingAnUnreadScriptIsRefused` (the refusal line and
  the follow line of `decideContent`), `TestServedWrittenScriptIsFlaggedByWhatItCalls`
  (the callee judge line of `judgeWritten`).
- Three older test rows that asserted a call is refused now assert a
  call with data, or a script's own service, is.
- Fable's hunt, lows kept as they are (fail closed or bounded): a
  callee's configuration is read before the callee is decided for
  control (the run is refused either way, the messages are generic); an
  automation that turns itself off is a cycle; the depth bound depends on
  the order of reading (the 16-callee bound holds); `content.Script`,
  `Automation`, `RunningScript`, `RunningAutomation` have no caller
  outside `internal/content` now. Unverified there and to read with PR 3:
  whether Core runs actions on `automation.turn_on`/`turn_off`.

## 9. PR 3: the record and the measurement (2026-12-16)

- **ADR 0029** written
  ([`docs/adr/0029-…`](../docs/adr/0029-a-call-to-a-scene-a-script-or-an-automation-is-read-through.md)),
  the index entry beside it.
- **Core read (Fable, `4bd327bcfb7`):** `automation.turn_on` arms the
  triggers and runs no action (`components/automation/entity.py:453-456`,
  `:725-744`), though an armed trigger may fire at once (an MQTT message
  the broker retained, `components/mqtt/client.py:1134-1135`,
  `:1412-1419`); `turn_off` detaches and, with `stop_actions`, stops runs
  in progress, running nothing (`entity.py:746-762`). Reading their
  content is a superset. The cycle rule is stricter than Core for
  `turn_on`/`turn_off` only: `automation.trigger` starts the actions on
  an empty script stack (`entity.py:574-580`), so a cycle through it is
  unbounded in Core too (Fable's first note said otherwise; its read of
  the finished text corrected it). An automation that turns itself off is refused as a cycle: an
  over-refusal, kept (decision line of today), named in ADR 0029
  decision 5. The comment in `follow.go` said the cycle reason held for
  every call; it now names the scope.
- **Measured** on 172.18.4.36 (ADR 0029 *Measured*): cases 1–7 of §6,
  the negative control on 0.81.4-dev before the update to 0.82.0-dev.
  Case 5's record reads "a service call names the entities it acts on",
  the check's reason for a service it does not know without a target:
  unread, as planned; the wording is the check's, not a defect.
  All `m31_*` objects removed, the rule set back to `454b1481…`.
- **PR 0's page fixes, headless** (0.82.0-dev, which carries 0.81.5-dev's
  fixes): the written view's state facet reads *erlaubt* on the German
  page and *allowed* on the English one; the what-if, with its answer
  delayed 3 s by the browser, showed the answer when nothing changed
  (the control) and none when the client was switched while the
  question was in flight. Not run against 0.81.4-dev, so the before is
  the code's, not measured.


# ADR 0012, step 5 — build plan (provisioning announces before it creates the user)

Fable's plan, 2026-12-05, read at `608eb96`. Core at `7cabde1281`,
Supervisor at `0097bc7b2f`. Nothing was run or measured; everything below
is from reading. What was not read is in section 8.

Scope: ADR 0012 point 11
(`docs/adr/0012-a-write-is-announced-to-the-audit-log-before-it-is-made.md:126-135`),
fact note decision g1 and slice item 5 (`notes/adr0012-fact-note.md:70`,
`:108`). No new dependency. No ADR change is needed for the recommended
options; two options in section 7 (D3b, D4c) would need one and are
marked.

## 0. What is there today

- `Ensure` (`internal/provision/provision.go:78-103`): stored credential →
  check, no audit record (`:83-87`). Otherwise `create` (`:92`), then one
  record (`:93`, `record` at `:206-217`), success or failure alike.
- `create` (`:108-132`): dial the proxy, `refuseExistingUser` (`:115`, a
  read), `createUser` (`:119`, the first write), `finish` (`:123`: login
  for the user `:145`, log in `:149`, store the credential `:154`), and on
  a failure of `finish` `deleteUser` (`:125`); a failed removal is in
  `slog` only (`:126-127`), **not in the audit record**.
- Callers: `newApp` (`cmd/ha-airlock/serve.go:309`), after
  `closeLeftOpen` (`:305`); `runProvision` (`cmd/ha-airlock/main.go:232`),
  which opens the same file (`:225`) and does not close what was left
  open.
- The seam the gate uses: `audit.Entry.Phase = audit.PhaseIntent`, then an
  entry with `Intent: <seq>` (`internal/audit/audit.go:77-80`, `:121-127`);
  `gate.announce` (`internal/gate/gate.go:288-297`); the gate takes the log
  as `Appender` (`gate.go:51-53`, `:116`). `Config.Audit` here is the
  concrete `*audit.Log` (`provision.go:72`).

## 1. The change, per file

### `internal/provision/provision.go`

1. `Config.Audit` becomes a consumer-side interface, as in the gate and
   the rule store (`internal/rulestore/rulestore.go:82`):
   `type Appender interface { Append(context.Context, audit.Entry) (audit.Receipt, error) }`.
   `*audit.Log` satisfies it; both composition roots stay as they are.
   `Ensure` refuses a nil `Audit` before it dials (half-wired fails
   closed; today a nil log would panic at `:213`).
2. The user's parameters are built once (`newUser()`, the struct of
   `:176-180`) and used twice: marshalled, with the username, as the
   intent's arguments, and sent by `createUser`. What is announced is what
   is sent. No secret is among them (name, username, group, local only).
3. `create` is re-cut so that the audit steps stand in the order of the
   acts. Order inside `Ensure`, no stored credential:
   1. dial the proxy; `refuseExistingUser`. A failure here is a refusal
      before anything is sent: **one** record, as today (`record`,
      unchanged text `failed: …`). ADR point 4.
   2. **intent**: `Entry{Event: "provisioning", Decision: "bootstrap",
      Phase: audit.PhaseIntent, Arguments: <newUser>}`. If the append
      fails: return the error wrapped (`provision: announce the user: %w`),
      send nothing, write no further record (the log refused).
   3. `createUser`, `finish`, and on a failure of `finish` `deleteUser`.
   4. **outcome**: `Entry{Event: "provisioning", Decision: "bootstrap",
      Intent: <seq>, Result: …, DurationMS: …}`, no arguments (ADR point
      5), appended with `context.WithoutCancel(ctx)` as the gate does
      (`gate.go:267`): a start interrupted after the user exists must
      still say so.
   5. `announce` (the notification, `:222-253`) stays unannounced and
      after: named exception of point 11. Rename it `notify`, so that
      "announce" means one thing in the repository (the intent).
4. Outcome results (each one a sentence a guard pins):
   - `created home assistant user <id>` (unchanged);
   - `failed: <err>` — `createUser` failed, no id known;
   - `failed: <err>; the user <id> it created was removed`;
   - `failed: <err>; the user <id> it created was NOT removed: <delErr>`
     — today's silent case (`:126-127`).
5. Package comment (`:4-14`) and `record`'s comment: say the order.

### `cmd/ha-airlock/main.go`, `serve.go`

No change to the wiring. `runProvision`'s comment (`main.go:212-214`)
says "announces and records". Whether `runProvision` also closes what was
left open is decision D4; the recommendation is that it does not.

### `internal/provision/provisiontest/home.go`

- `proxyCommand` (`:268-300`) keeps the raw parameters of
  `config/auth/create` (`CreatedParams`), and gets `ProxyFail
  map[string]string` on the pattern of `CoreFail` (`:64-66`, `:348`), so a
  failing `config/auth/delete` can be shown.
- `OnProxy func(command string)`, called before a command is answered, on
  the pattern of `Hold` (`:86-89`, `:398-403`): the test reads the audit
  file at the moment the user is created.
- Only with D2a: `ExistingNames []string` — users listed with a `name`
  and `"username": null`.

### `web/src/i18n/en.ts`, `de.ts`

There is no `label.event.provisioning`, so the page prints the raw event
(`web/src/labels.ts:57-59`), and an intent would read "Announced:
provisioning" (`labels.ts:68-71`, `en.ts:601`). `label.decision.bootstrap`
is "first rules" / "erste Regeln" (`en.ts:610`, `de.ts:610`), while the
only Go code that writes `bootstrap` is `provision.go:207` (grepped
`internal`, `cmd`): today's provisioning record is mislabelled.

- `label.event.provisioning`: "Own user created" / "Eigener Benutzer angelegt"
- `label.announced.provisioning`: "Own user announced" / "Eigener Benutzer angekündigt"
- `label.decision.bootstrap`: "first start" / "erster Start"

No change to `internal/panel` or `internal/audit`: `Read` pairs by
`Phase`/`Intent` whatever the event (`audit.go:742-748`), and `asWrite`
gives an outcome its intent's arguments and an `outcome_unknown` its
intent's event (`:648-657`), so `announcements=hide` shows one
`provisioning` row with the arguments. `CloseLeftOpen` copies the
decision (`:253-262`).

## 2. Failure paths

| Where it fails | Sent to Home Assistant | Audit log | `Ensure` returns | Next start |
| --- | --- | --- | --- | --- |
| dial, list, a user exists | nothing written | one `failed:` record, no phase | the error | same |
| that record refused | nothing | nothing | both errors joined (as `:96`) | same |
| **intent refused** (poisoned log, cancelled context, `ErrTooLarge`) | **nothing** | nothing | wrapped error; `errors.Is(err, audit.ErrFailed)` holds when poisoned | starts over |
| `createUser` fails | the command, outcome unknown to us | intent + `failed: <err>` | the error | a fresh create, or see case B |
| `finish` fails, user removed | create, (login), delete | intent + `failed …; removed` | the error | a fresh create |
| `finish` fails, user not removed | create, (login) | intent + `failed …; NOT removed` | the error | case B or C |
| **outcome refused** | user and credential exist | intent, left open | error; `created` false; start ends | case D |
| process dies after the intent | unknown | intent, left open | — | cases A–D |

"Outcome refused" keeps the user and the credential: the gate does the
same with a write that is done (`gate.go:267-269`, result withheld, write
stays). Removing the user then would be a second write that cannot be
recorded either.

### What the next start finds after an open intent

`serve` closes it as `outcome_unknown` before `Ensure` runs
(`serve.go:305`, `audit.go:245-268`). Then, by how far the dead process
got:

- **A. No user yet.** A fresh pair. Fine.
- **B. User created, no login yet** (died between `:119` and `:145`).
  Core lists a user's `username` from its `homeassistant` credential and
  `None` without one
  (`homeassistant/components/config/auth.py:169-183`, `7cabde1281`); the
  credential is only linked by `config/auth_provider/homeassistant/create`
  (`homeassistant/components/config/auth_provider_homeassistant.py:77-82`).
  `refuseExistingUser` compares the username only (`provision.go:167-171`),
  so it **does not see that user and creates a second one**. The first
  stays: an administrator named `ha-airlock` without a login. Decision D2.
- **C. User and login, no credential file.** `ErrUserExists`, one
  `failed:` record, the start ends. The owner deletes the user
  (`docs/own-user.md:35-37`). Correct; the log now also says why (the
  `outcome_unknown` before it).
- **D. Credential stored.** The credential is used (`:83-87`); the log
  says "announced, outcome unknown" and never names the user. Decision D3.

## 3. Guards (each red first, with its bite line)

1. `TestStartAnnouncesItsOwnUserBeforeItCreatesIt`
   (`cmd/ha-airlock`, first: it crosses the seam through `newApp`).
   `home.OnProxy` reads `audit.jsonl` when `config/auth/create` arrives:
   the last line is the `provisioning` intent, and its arguments equal
   `home.CreatedParams` plus the username. After the start: the next
   `provisioning` record names it by `Intent`, `VerifyFile` reports no
   open intent. **Bite:** the intent append in `Ensure` (removed: the file
   is empty at the create).
2. `TestEnsureCreatesNoUserWhenTheAnnouncementIsRefused`
   (`internal/provision`). An `Appender` that refuses: proxy commands are
   `config/auth/list` only, no credential file, error. Control in the same
   test with a real log: the user is created. **Bite:** the `return` after
   the failed intent.
3. `TestEnsureRecordsWhatBecameOfTheUserAsTheOutcome` (table):
   `LoginFails` → outcome with `Intent`, `…was removed`; `LoginFails` +
   `ProxyFail["config/auth/delete"]` → `…was NOT removed`; success →
   `created home assistant user`. No outcome carries arguments. **Bite:**
   the `Intent:` field of the outcome (pairing gone: `VerifyFile` reports
   the intent open), and the "NOT removed" clause.
4. `TestEnsureEndsTheStartWhenTheOutcomeIsRefused`. A wrapper over a real
   log that refuses the second append: `Ensure` errors, `created` false;
   `VerifyFile` lists the intent as open; a second `Open` +
   `CloseLeftOpen` closes it. **Bite:** the `if auditErr != nil` return
   (today `:93-97`).
5. `TestEnsureRefusesWithoutAnAuditLog`: nil `Audit` → error, no proxy
   command. **Bite:** the nil check.
6. `TestARefusalBeforeTheUserIsCreatedStaysOneRecord`: `ExistingUsers` →
   one record, no `phase`. **Bite:** the position of the intent (moved
   before `refuseExistingUser`, the hand-over's `:92`: two records).
7. Only with D2a: `TestEnsureRefusesAUserOfItsNameWithoutALogin`
   (`ExistingNames`). **Bite:** the name clause in `refuseExistingUser`.
8. `web`: a case in the labels' node test for `recordLabel` of a
   `provisioning` intent (whether such a test file exists: unverified).

## 4. Tests that change / must not

- `cmd/ha-airlock/main_test.go:200`: `Records != 1` → `2`, plus: record 1
  is the intent, record 2 names it.
- `internal/provision/provision_test.go:147-161`: `"seq":1` is the
  intent; the creation is record 2. `:239` (`"result":"failed: `) holds.
- `newSetup` (`:37-59`) compiles unchanged.
- Must not change: `cmd/ha-airlock/serve_test.go:494`, `:726`
  (`"event":"provisioning"` still occurs); the filtered totals
  (`auditlist_test.go:69-85`, `intents_test.go:341-352`,
  `inforcefacets_test.go:65-84`) — every one filters by event or tool;
  `intents_test.go:59`, `:91-92` (seeded `Intent: 1` is before the start).
  A test asserting an absolute `seq` after a served start was not found
  (grepped `Seq == `, `"seq":`, `Records`), but every served log grows by
  one record: the full run decides.

## 5. Measurement on the test instance

A fresh provisioning needs an empty data directory and no user
`ha-airlock`. Removing only the credential is **not performable** with
the admin token: `/data` is inside the App (host access: unverified). So:

1. Before: read the instance's `provisioning` record through the page's
   audit list — one record, no `phase` (the control: today's shape).
2. Uninstall the App. The Supervisor removes its data folder
   (`supervisor/apps/app.py:1162-1178`, called from `uninstall` `:1272`,
   `0097bc7b2f`). **Cost:** the instance's audit log, rules
   (`fedcf8c3…`), grants, journal and the measuring client's token are
   gone and are set up again (the `.measure/m10` flow of
   `notes/handover.md:114-118`).
3. Delete the user with the admin token (`config/auth/delete`,
   `config/auth.py:34-41`).
4. Install the PR's build, start. Expect: record 1 `provisioning`,
   `phase: intent`, the arguments; record 2 `intent: 1`, `created home
   assistant user <id>`, and `<id>` is the user `config/auth/list` shows.
   Page headless (de): "Eigener Benutzer angekündigt / Ausgang in Eintrag
   2"; `announcements=hide` shows one row; `audit verify` exits 0.
5. With D2a: uninstall, delete the user, create a user named `ha-airlock`
   **without** a login (admin token, `config/auth/create` only), install.
   Expect: the start stops, one `failed:` record, no second user. Control:
   step 4, where no such user existed and the start went through.

**Not performable there:** an `outcome_unknown` for provisioning (the
process must die in the milliseconds between two commands), a refused
intent, a refused outcome. Guards 2-4 cover them; report them as not
measured.

## 6. Housekeeping

- **Version:** `config.yaml:8` `0.49.2-dev` → **`0.50.0-dev`**. The audit
  log gains records and the start a new refusal: behaviour, not a fix.
- **CHANGELOG `### Changed`:** "Creating ha-airlock's own Home Assistant
  user is announced in the audit log before the user is created; the
  record after it is its outcome and says whether a user left by a failed
  start was removed (ADR 0012)." `### Fixed`: the page names the
  provisioning record and its decision (was "first rules").
- **Docs:** `docs/own-user.md:8-25` (the announcement before step 2, two
  records, what a failed start records), `:33-40` (a start after an
  unknown outcome; D2a's case). `docs/audit-log.md`: provisioning among
  the announced writes (the passage was not read: unverified where).
  ADR 0012 point 11: no change of decision; whether accepted ADRs here
  get a "built" note was not read.
- Left out, named: `deleteUser` runs under the start's context
  (`provision.go:125`), so an interrupted start leaves the user; the
  outcome now says so.

## 7. Decisions for the owner

**D1. What does the intent carry?**
- (a) **Recommended:** the parameters of the user as arguments (name,
  username, group `system-admin`, local only), built once and sent as
  announced. Best architecture: the announcement of the one write that
  creates an administrator says what it creates, and guard 1 pins
  announced = sent.
- (b) Event and decision only.

**D2. A user named `ha-airlock` without a login (case B).**
- (a) **Recommended:** refuse it too, in this slice: `refuseExistingUser`
  matches the username or, where a user has no `homeassistant`
  credential, the name. Best architecture: the step that makes a dead
  provisioning visible must not be followed by a silent second
  administrator; stopping is the safe direction and the doc already tells
  the owner what to do.
- (b) Own slice. (c) Leave it; document the leftover.

**D3. A start that finds the credential after an unknown outcome (case D).**
- (a) **Recommended:** nothing more. `outcome_unknown` is the record
  (ADR point 9); `docs/own-user.md` says how to read it. Best
  architecture: one meaning for "unknown", no record that reinterprets an
  earlier one.
- (b) A further record "user `<id>` in use; created under intent N".
  **Needs an ADR amendment** (a record that resolves an unknown outcome
  is not in point 9).

**D4. The `provision` command and what was left open.**
`provision` beside a running `serve`: there is no lock (`audit.go:217`;
number and head are in memory, `:224-226`; grepped `flock`, `Lock`), so
two appending processes would write the same number twice and the next
`Open` refuses the log. Today that cannot happen in practice once `serve`
serves: a credential exists and `provision` appends nothing
(`provision.go:83-87`). Read, not measured.
- (a) **Recommended:** `provision` does not close left-open intents;
  the next `serve` start does. Closing them in `provision` (the
  hand-over's item, `notes/handover.md:195`) would make the harmless case
  harmful: beside `serve` it would close `serve`'s writes in flight as
  unknown, and `serve`'s own outcome would then break the chain.
- (b) Close in `provision`, as the hand-over says.
- (c) One writer enforced by the log (an exclusive lock in `audit.Open`,
  standard library). The best architecture, but its own slice and an
  ADR-shaped decision; not step 5.
- (d) Remove the command.

**Decided by the owner (wizard, 2026-12-05), all as recommended:** D1 (a),
D2 (a), D3 (a), D4 (a). The lock in `audit.Open` (D4 c) stays a candidate
for its own slice.

## 8. Unverified

- Whether a `hacore` call error can echo the parameters it sent (the
  password of `:144` in a `failed:` result). Today's record has the same
  exposure; read `internal/hacore` before merging.
- How the page renders arguments on a record without a tool.
- `docs/audit-log.md`, `CONCEPT.md`, ADR 0003: not read for sentences
  this slice changes.
- Whether the App's config folder survives the uninstall (default
  `remove_config`: not read) and what ha-airlock keeps there.
- `web`: the labels' test file; whether another reader of
  `label.decision.bootstrap` exists outside `web/src/i18n`
  (grepped `web/src`: none).
- Core's `async_create_user` failing after the user is stored (what a
  `failed:` from `createUser` leaves): not read.

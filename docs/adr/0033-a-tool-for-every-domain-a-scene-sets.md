# ADR 0033 — A tool for every domain a scene sets

Status: accepted, 2026-12-18 (0.89.0-dev the lock minimum, 0.90.0-dev
the tools, 0.91.0-dev the read floor of a password, 0.91.1-dev the
scene; [`notes/new-domains-plan.md`](../../notes/new-domains-plan.md),
[`notes/password-read-floor-plan.md`](../../notes/password-read-floor-plan.md)).
Amends ADR 0009 (the helpers' values), ADR 0010 and ADR 0024 (the
lock minimum's members), ADR 0023 decision 3 (the local logbook),
ADR 0027 decision 1 (the services a script may call) and ADR 0032
decisions 2 and 3 (the select's answer, T24). The reference facts
were read by Fable at core `4bd327bcfb7` and frontend `8d1d3f08a2`;
paths without a prefix are relative to `homeassistant/components/`.
Every Core fact is read from source, not measured, unless the section
*Measured* says otherwise.

## Context

ADR 0032 decided a scene entry by what Core's reproduce calls for it,
and named what no tool called: a number's, a select's, a text's, a
date helper's, a timer's, a counter's value, a vacuum, a water heater
and a remote. A scene that set one waited for the owner every time,
and the scene editor brings them along: none of the ten domains is in
its ignored list (frontend `src/data/scene.ts:12-32`), so a device
added to a scene brings its numbers, selects and texts unless they
carry an entity category.

Three of the domains are also a device's settings, and one is a
secret:

- A lock's auto-relock is a switch, its passage mode can be a select,
  an alarm panel's entry delay a number. The lock minimum guarded the
  lock, never the setting that unlocks it.
- A text's mode is `text` or `password` (`text/const.py:35-39`), a
  capability kept in the registry entry (`text/entity.py:57-64`,
  `homeassistant/helpers/entity_registry.py:428-436`). Its state is its value
  (`text/entity.py:66-88`): for a text in password mode, the password.
  From 2026.8.0 an `input_text` is a `TextEntity` and states its mode
  the same way (core `1ba9b9c1a1a`, "Migrate InputText entity to
  inherit TextEntity"); before, the mode stood only in the state's
  attributes (`input_text/__init__.py:190`, `:265-272` before that
  commit).

Core gives that state to every user who may read the entity
(`websocket_api/commands.py:448-459` filters `get_states` by read
permission, and an administrator reads all): `get_states`, history and
the logbook carry it.

## Decision

1. **Twenty-four control tools (R1),** one per service, one value,
   shown in the approval as sent (`internal/catalog/control.go`):
   `number_set_value`, `select_select_option`, `text_set_value`,
   `input_text_set_value`, `input_datetime_set_datetime`, `timer_start`,
   `timer_pause`, `timer_cancel`, `timer_finish`, `counter_set_value`,
   six of a vacuum, `vacuum_set_fan_speed`, five of a water heater and
   two of a remote. Left out: what is relative (`select_next`), takes
   a list or a command (`vacuum.send_command`, `remote.send_command`,
   `clean_area`) or learns (`remote.learn_command`).
2. **What Core would silently bend is refused before the owner is
   asked** (the pattern of ADR 0028):
   - a text is of the option shape or empty, which has its own form
     (*Clear*); a quotation mark, a line break or an edge space cannot
     be set;
   - a date helper's value is one of the three forms its state writes,
     the one of the helper's kind, read as the fact `DatetimeKind`:
     Core would keep a part and say nothing
     (`input_datetime/entity.py:241-268`);
   - a timer's duration is `H:MM:SS`, never all zero (Core reads zero
     as absent) and never signed; without it the timer resumes or
     starts (`timer/entity.py:184-187`);
   - a counter's value is a whole number, digits with an optional
     sign: Core coerces 5.7 to 5
     (`counter/services.py:21-25`).
   Core's own checks stay Core's: a number's range
   (`number/services.py:19-29`), a select's and a water heater's list,
   a text's length and pattern. An `input_text` ignores a bad value
   without an error (`input_text/entity.py:109-125`); its result says
   called, not set. A water heater's temperature has no range in Core
   (`water_heater/services.py:53-70`); the sentence says it with its
   unit.
3. **The lock minimum guards a guarded device's settings and a
   password** (`rules.Guarded`; owner chose 2026-12-18):
   - an entity of category `config` on a device that holds a lock, an
     alarm panel, a garage, door or gate cover or a gas valve, the
     device's parents and the devices it is split over included (O1
     (b));
   - a text or a text helper in password mode (O2 (c)). Its tool
     refuses it before the owner is asked, with no value recorded.
     *Amended 2026-12-31:* the record of a call to a text's tool starts
     without the value and holds it only once the mode is known to be
     text; a call stopped before that (halted, arguments refused, rules or
     registries not readable) leaves the entity and no value.
   Both ask at every call, are refused to the remote profile and are
   never named by configuration that acts.
4. **A password is read by no client** (the invariant "never return a
   credential"; by default, recommendation). `states_get` lists a text
   in password mode as missing, `scene_get` leaves it out, its history
   is refused as `secret_state` behind the rules' deny, the logbook
   leaves out its entries and those its change caused, for every
   profile. A file read hides what a scene captured under the id of
   any text not known to be in text mode, a removed one included.
   The page shows no state of it. A scene whose stored state holds a
   text's state without the mode `text` is not changed, as the journal
   would keep it. Amends ADR 0023 decision 3: the local logbook is no
   longer the list as it came, and a list whose items are not one
   entity each must declare its rows to run for any profile. The App
   requires Home Assistant 2026.8.0 (`homeassistant:` in
   `config.yaml`; `supervisor/apps/model.py:965-972` at `c8f29b7`).
5. **A scene of the new domains runs by the rules.** Each domain is a
   row in `knownServices` and in the reproduce table, with four new
   kinds of a row's rule (`digits`, `moment`, `onOff`, `unbounded`);
   the scene's decision itself did not change. A number's state must
   be a plain decimal: `float()` takes `nan`, and that Core's range
   check then passes it is inferred from `number/services.py:19`, not
   run. A counter's state is whole digits, a date helper's one of the
   three forms, a water heater's away mode `on` or `off`. A date on a
   helper with date and time is that date at midnight (measured,
   step 2). A number, a counter and a date helper are read from the
   scene editor's file for their form, a water heater for its
   temperature, whose range nothing checks; the others from the state
   alone (ADR 0032, T19).
6. **The select's answer from its options (ADR 0032, T24) is
   removed.** Since `select.select_option` is a tool's service, a
   select's state in a scene is that call, decided by the rules; Core
   checks the option against the list (`select/reproduce_state.py:33-39`,
   `select/entity.py:87-106`).

### Guards

- The tools: `TestATextIsOfTheClosedShapeOrEmpty`,
  `TestAMomentIsOneOfThreeFormsAndARealDate`,
  `TestADurationIsNeverZeroOrSigned`, `TestACounterTakesDigitsOnly`,
  `TestTimerStartWithoutADurationSendsNoData`,
  `TestAPasswordTextIsNeverStated` (`internal/catalog`);
  `TestServedPasswordTextIsRefusedBeforeTheOwnerIsAsked`,
  `TestServedDateSentToATimeHelperIsRefusedBeforeTheOwnerIsAsked`
  (`cmd/ha-airlock`).
- The minimum: `internal/resolve` (`guarded_test.go`, the settings of
  a device, its parent and a split device),
  `TestTheRecordHoldsWhatTheLockMinimumReads` (`internal/watch`).
- The read floor: `TestServedPasswordTextIsMissingFromStatesForEveryProfile`,
  `TestServedHistoryOfAPasswordTextIsRefusedBehindTheRulesDeny`,
  `TestServedLogbookCarriesNoPasswordRow`,
  `TestServedSceneReadLeavesOutAPasswordText`,
  `TestServedFileReadHidesWhatASceneCapturedOfAPasswordText`,
  `TestServedFileReadHidesWhatASceneCapturedOfARemovedText`,
  `TestServedSceneUpdateKeepingNoPasswordInTheJournal`
  (`cmd/ha-airlock`); `TestWaitingCallShowsNoStateOfAPasswordText`
  (`internal/panel`).
- The scene and the script: `TestServedScriptCallingAToolsServiceRunsByTheRulesAlone`,
  `TestServedSceneOfTheNewDomainsRunsByTheRules`,
  `TestSceneOfSelectsReadsNoFile` (`cmd/ha-airlock`).

Each was observed red with its named production line removed; the
lines are in the pull requests #318 to #321.

## Consequences

- A scene that sets a number, a timer, a select or a vacuum no longer
  waits every time: it runs by the rules for `control` of each member.
  The reverse of ADR 0032's first consequence.
- A `config` entity on a lock's, a panel's, a guarded cover's or a gas
  valve's device asks at every call. On the owner's instance that is
  35 entities on 18 devices (measured 2026-12-18, GET only, counted
  again for this ADR): a door lock's auto-relock and eight permission
  switches, eleven wall
  thermostats' mode selects (each thermostat has a child lock, a
  `lock` entity) and fifteen `update` entities. Content ha-airlock
  wrote that names one is flagged.
- No client, of any profile, reads a password through ha-airlock. Out
  of scope and stated: Core's own log of a rejected value, the history
  of a text recorded before its mode changed, an upper-case key in a
  hand-written file, a file's hash as a guess oracle (local profile,
  files behind their own rule).
- An `input_text` value Core ignores is reported as called, not as
  set. A water heater's range is the integration's.
- The App no longer installs on Home Assistant before 2026.8.0.

## Measured

On the test instance (172.18.4.36, Home Assistant 2026.12.2), with
helpers `timer.m34_t`, `counter.m34_c`, `input_text.m34_x` (max 5),
`input_datetime.m34_d` (date only), `input_datetime.m34_dt` (date and
time), the scene `scene.m34_s` (`number.large_range: "600"`,
`timer.m34_t` active for `0:05:00`, `select.speed: ludicrous_speed`)
and rules `9a275c42…` that allow `control` of them to both profiles.

1. **Negative control, App 0.88.0-dev:** `number_set_value` answered
   "there is no such tool"; `scene_turn_on` of `scene.m34_s` was
   refused to the remote client ("cannot read everything this would
   do") and waited for the local one, the page naming the three
   members ("ha-airlock cannot read everything it does"); denied.
2. **Core, with the admin token, no ha-airlock:** `scene.apply` of
   `input_datetime.m34_dt: "2026-12-20"` set `2026-12-20 00:00:00`, a
   date at midnight, the equivalence decision 5 rests on;
   `"2026-12-21 08:15:00"` set that. `timer.m34_t` with `duration:
   "-0:01:00"` became `active` with duration `-1:59:00` and at once
   `idle` with `last_transition: finished`: a signed duration ends the
   timer and fires its finished event, so the tool's refusal of a sign
   (decision 2) stands.
3. **App 0.91.1-dev, each tool once** (local client, rules allow): the
   state read back with the admin token was the value sent, for
   `number.large_range` (700), `select.speed`, `text.text` (a text,
   then empty), `input_text.m34_x`, both date helpers, `counter.m34_c`
   (7), the timer (start for a duration, pause, resume, finish, start,
   cancel), the vacuum (six services, fan speed `high`) and the water
   heater (mode, 50 °C, away mode on, off, on). `remote.remote_one`
   was refused as unregistered: the demo's remote has no registry
   entry, so the remote tools were not measured. With the rule set to
   `ask`, the page said "Start timer.m34_t for 0:03:00 (h:mm:ss)" /
   "timer.m34_t für 0:03:00 (h:mm:ss) starten", "Set
   input_datetime.m34_d to 2026-12-25", "Clear text.text" / "text.text
   leeren", "Turn off the away mode of
   water_heater.demo_water_heater_celsius" / "Den Abwesenheitsmodus
   von … ausschalten"; each denied.
4. **Core's own refusals:** 1001 on `number.large_range`, the option
   `warp` and six characters on the 1-to-5 text each came back as
   `service_validation_error`, the state unchanged. Six characters on
   `input_text.m34_x` (max 5) came back called, the state unchanged:
   Core ignored it without an error. A water heater set to 999 became
   999: neither Core nor the demo checks a range.
5. **The tools' own refusals, nothing parked:** `text.password` ("in
   password mode: ha-airlock does not set a secret"; to the remote
   client, "the lock minimum … local profile only"), a date and time
   on the date-only helper, a duration `0:00:00`, a counter 5.7 and a
   text with quotation marks. The control, `text.text` set to
   `control`, passed.
6. **The scene and the script, App 0.91.1-dev:** `scene.m34_s` of step
   1 ran at once for the remote and the local client, no approval
   parked; number 600, `ludicrous_speed`, timer active for 0:05:00. A
   script `m34_r` with one call per domain (nine services) ran at once
   for both clients and each value held. `scene_create` with
   `number.large_range: "nan"` was refused at its place, and so was one
   naming `text.password`.
7. **The read floor:** Core's `GET /api/states` gave the admin
   `text.password` = `Hello world`, the control. Through ha-airlock,
   for both profiles: `states_get` listed it as missing and served
   `text.text`; `history_read` was refused ("the state of a text in
   password mode is read by no client"); `scene_get` of a scene
   `m34_w` holding the captured password left it out. `config_file_read`
   of `scenes.yaml` hid its block, `text.text` beside it shown, and
   held no `Hello world`. `scene_update` of `m34_w` was refused, as its
   state before holds the password. No logbook entry of the text fell
   in the window, so the logbook was not measured here; its served
   test pins it.

Had the claims been false, step 6's scene would have waited and been
refused to the remote client exactly as in step 1, and step 7's reads
would have carried `Hello world` as Core's own read did. The test
instance was left with no `m34_*` object and rules `454b1481…`; the
demo's number, text, water heater and vacuum were set back.

## Better than others, better than before, the right cut

- **Others.** Core's `call_service` takes any service with any data,
  and its state API gives a password to every user. ha-mcp is not at
  `../../GitHub-Ext/ha-mcp`: the comparison is not performable.
- **Before.** A scene with a number, a timer or a vacuum waited every
  time, which teaches approving. Now it runs by the rules, and what a
  rule cannot see is closed first: a lock's settings, a password, a
  `nan` Core's range check would likely pass on (inferred). A password no longer leaves through a read.
- **The cut.** One tool per service, one value, shown as sent; a value
  Core would bend is refused before the owner is asked. A new domain
  is rows in two tables, and the scene's decision is unchanged; T24's answer went because
  its reason went. The read floor sits in the gate, the one
  enforcement point, beside presence (ADR 0023): a list, a named read
  and a file decide the same fact, read by the resolver.
- **Is it the best architecture?** For the tools, the tables and the
  floor, yes. Limits that stay: an `input_text` does not say that it
  ignored a value; a water heater's range is the integration's; what
  the owner's own configuration does with a text it reads is read by
  no one; the minimum's settings rest on the integration's category,
  as the device class already does.

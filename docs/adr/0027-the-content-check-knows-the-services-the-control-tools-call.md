# ADR 0027 — The content check knows the services the control tools call

Status: accepted, 2026-12-13 (0.81.0-dev; content services slice,
[`notes/content-services-plan.md`](../../notes/content-services-plan.md)
§4, PR 1). Supersedes ADR 0008's sentence on the first cut of the table
of services, and ADR 0026's consequence that a script that locks waits
as unread. The reference facts were read by Fable for the plan at core
`7cabde12812`; paths without a prefix are relative to `homeassistant/`.

## Context

ADR 0008 lets a script or an automation call a service only where the
check knows its data. Its first cut was six services, the switching of
lights, switches and toggle helpers, "the services the control tools
call"; "each further service is an entry with a read of its schema".
Since then ADR 0009–0011, 0024 and 0025 gave the control tools 42 more
pairs of domain and service. A script that calls one of them is not read
whole: the run waits for the owner, the remote profile is refused it
(ADR 0026, decision 2), a write is refused, a read is withheld, and the
approval of a script that unlocks says only that ha-airlock cannot read
it, not which lock it opens.

The data of the six services was open: the check refused only the keys
by which Core finds entities. Core's schema of an entity service is
closed (`helpers/config_validation.py:1514-1523`, `:1490-1508`) and
holds `exclude` beside the keys of a target (`:1384-1403`): what an
exclude block resolves to is removed from the entities named
(`helpers/target.py:219-238`). A script's `data` reaches the call beside
its target (`helpers/service.py:329-353`, `core.py:2995-2996`), so an
`exclude` in the data of a light's call passed the check and made the
script act on fewer entities than the page listed.

A lock's and an alarm panel's services take an optional `code`
(`components/lock/services.py:10-12`,
`components/alarm_control_panel/services.py:18-20`); a code given
replaces the default the owner stored for that call
(`components/lock/entity.py:65-83`,
`components/alarm_control_panel/entity.py:65-75`). No tool takes one
(ADR 0024, decision 3). `cv.string` turns a number into text
(`helpers/config_validation.py:691-706`).

## Decision

1. **The check knows the services the control tools call** (plan D1).
   The table holds 47 services: every pair a control tool of ADR 0005,
   0009–0011, 0024 and 0025 calls, but
   `media_player.select_source`. A script or an automation that calls
   them is read whole and every entity it names is decided by the
   rules, in the four places that use the check alike: the run (ADR
   0026), the write and the read (ADR 0008), and the page's flag of
   what ha-airlock wrote. A service joins the table when a tool calls
   it; a service no tool calls (a toggle, `alarm_trigger`,
   `play_media`) is not read.
2. **Data holds the tool's one field and nothing else** (plan D2).
   `input_number.set_value` takes `value`, `input_select.select_option`
   `option`, a position `position`, `climate.set_temperature`
   `temperature`, `set_hvac_mode` `hvac_mode`, a humidity `humidity`, a
   fan's speed `percentage`, `media_player.volume_set` `volume_level`;
   the other services take no key. `light.turn_on` and `turn_off` keep
   the keys ADR 0008 accepted, now as Core's closed lists of sixteen
   and two (`components/light/const.py:193-243`). Any other key is not
   read: `exclude`, a cover's `speed`, the pair of target temperatures,
   a mode beside a temperature, a fan's percentage in `turn_on`, a key
   on a switch.
3. **A value has the tool's shape, without its range** (plan D3). A
   JSON number where the tool takes a number, a percent or a volume; a
   JSON string for an option; one of Core's seven climate modes
   (`components/climate/const.py:24-50`). A number written as a string
   is not read. No range or digit rule: a run shows no value, and Core
   refuses what is out of range.
4. **A code is read only in what runs** (plan D4). In the data of a
   lock's or a panel's service the run's check reads `code`, a text or
   a number: the owner wrote it into the owner's script, the run asks
   for the lock in any case, and the approval then names the lock. A
   write and a read refuse the key wherever it stands, beside the lock
   minimum's refusal of the lock: two floors, so that "never return a
   credential" does not rest on one line. No refusal, no fact, no
   approval of a run and no audit record holds the value; a refusal
   names its place. **The limit:** an update of a stored script or
   automation is checked in the state after only (`checksBefore`,
   `internal/gate/gate.go:1332-1338`); a code the owner wrote into the
   state before is shown to the owner in the approval's difference and
   kept in the journal of changes for undo. No client reads it there.
   *Amended 2026-12-13 (0.81.3-dev):* the limit is closed. A change of
   a script or an automation is refused `content_refused` where a state
   of it holds a key of `redact.CodeKeys` at any depth: in the state
   after, the owner would approve what the page hides (the content
   check reads the data of a lock's or a panel's service only); in the
   state before, of an update or a deletion, the journal would keep the
   code and the undo would write it back. An undo of a change a version
   before journalled with such a state before is refused
   (`change_not_undone`) once the object was read. The page shows
   a code in a script's or an automation's state as `[redacted]` in the
   approval, the list of changes and the written view, the third floor
   for a code the owner adds after ha-airlock wrote the object.
   *Amended 2026-12-31:* the written view judges with this check too, on
   the state Home Assistant holds: an object whose repeated write would be
   refused for a code, or for a captured state of a text that does not
   state the mode text (ADR 0049), is flagged `content_refused`.
5. **A source is not read** (plan D5). Its tool checks a source against
   the list the gate read for the call (ADR 0025, decision 3); a script
   would bind no list. It runs with an approval, as before.
6. **A temperature is not bound to a unit** (plan D6). The number is
   bound by the content's hash (ADR 0026, decision 5); the unit is a
   fact of the tool's sentence, and a run shows no sentence.
7. **The table lives in the check and is held equal to the catalogue**
   (plan D7). `internal/catalog` imports `internal/content`, so the
   table cannot be derived from the tools; `content.KnownServices`
   gives a copy, and a guard of the catalogue compares it with what
   each tool sends Home Assistant, the three differences above stated
   in the guard.

### Guards

- `TestScriptCheckKnowsEveryServiceOfTheTableWithItsField`,
  `TestScriptCheckTakesNoDataAServiceIsNotKnownWith`,
  `TestACodeIsReadOnlyInWhatRunsAndNeverRepeated` (`internal/content`).
- `TestTheContentCheckKnowsExactlyTheControlToolsServices`
  (`internal/catalog`).
- `TestServedScriptCallingAToolsServiceRunsByTheRulesAlone`,
  `TestServedScriptThatUnlocksWaitsNamesTheLockAndIsRefusedRemote`,
  `TestServedScriptThatUnlocksIsNeitherWrittenNorShown`,
  `TestServedScriptWriteMayCallAToolsService` (`cmd/ha-airlock`), and
  `TestServedScriptRunWhatIfAgreesWithTheGate` with a lock and a
  source.

Each bit when its line was removed: a table entry, the closed-key
check, the running condition at the key, the run's raise to `ask`, the
remote floor's guarded case, the lock minimum in `judgeNamed`, and that
line with the key's refusal.

## Consequences

- A script that sets a cover's position or a thermostat on entities the
  rules allow runs without an approval; before, it waited as unread.
- A script that unlocks, disarms, opens a garage or a gas valve still
  waits and is still refused to the remote profile; the approval now
  lists the lock for `control` and the rule that decided it.
- A script or an automation with a light's `exclude`, or with data on a
  switch, is no longer read whole: it waits for the owner, the remote
  profile is refused it, a write is refused. Core refuses data on a
  switch at the run in any case.
- R2 may now write a script that controls covers, valves, climate
  devices, fans, humidifiers and media players, each decided by the
  rules and approved as every write; a lock or a panel is still never
  written (ADR 0008, the lock minimum).
- Not changed: a script that calls another script, a scene or an
  automation (`indirect`), a member without a registry entry or that
  forwards (ADR 0026, decision 2), and the Never list.

## Better than others, better than before, the right cut

**Better than the comparison targets.** ha-mcp is not on this machine;
the comparison is not performable here. Home Assistant's own script
editor checks a script by Core's schema and runs it as its author; it
decides nothing per entity.

**Better than before.** Most scripts that act on the kinds of entity the
tools control were unread and waited; they are now decided by the rules
as the tools are. The light's data was open and passed `exclude`; it is
closed. The approval of a script that unlocks names the lock.

**The right cut.** One table, in the check that its four consumers
already share, held equal to the catalogue by a guard that measures what
the tools send. A script's `control` means what it means for a tool: the
same services, the same keys. Reading every key Core takes would need a
read of every validator and gain only fewer approvals; reading
`select_source` needs a fact per member and a binding, its own step on
this record.

**Is it the best architecture?** Yes, with two stated limits: the light
keeps Core's keys, whose validators were read only in part (no key of
the sixteen names an entity, an area or a file as far as read; `profile`
names a profile of the light integration's own table, not read further);
and a code in a running script is read and held by the hash only, never
shown, so the owner approves a run without seeing which code it sends.

## Measured

On the test instance with 0.81.0-dev served, 2026-12-13 (Core 2026.12.0;
eight scripts `m27_*` written through the editor's endpoint with the
admin token; a rule for every local client allowing `control` on them,
`cover.office_blind`, the MQTT lock `lock.wohnzimmer_wandthermostat_wz`,
`alarm_control_panel.security` and `media_player.vlc_telnet`; a rule
naming the profile `remote` allowing `read` and `control` on
`script.m27_unlock`, the lock, `script.m27_cover` and the cover; for
step 4 a rule asking for `configure:script`; the four base rules
restored at the end):

- **A script of the table runs by the rules.** `script.m27_cover`
  (`cover.set_cover_position`, `position` 40) ran at once, decision
  `allow`; the cover went from 100 to 40. The control: `m27_cover_speed`,
  the same step with `speed`, waited, and the page showed the unread
  form ("ha-airlock cannot read everything it does"), listing the script
  alone.
- **A script that unlocks asks by name.** `script.m27_unlock` waited;
  the page listed the script and the lock for `control` with the rule
  `m27-ctrl`, in the read form ("which acts on or reads the entities
  listed below"). The lock stayed `locked` while it waited; approved and
  repeated, it turned `unlocked`. The remote client was refused
  (`remote_profile`, the record naming the lock), nothing parked, while
  the same client ran `script.m27_cover` (the control).
- **A code in a script is used and not shown.** `m27_arm`
  (`alarm_arm_away` with `code: "1234"`) and `m27_arm_num` (the same with
  the number `1234`) each waited, were approved, ran, and the panel went
  to `arming`. The control: `m27_arm_nocode`, approved and run, left the
  panel `disarmed`, the script's trace stopped with Core's error "Arming
  requires a code but none was given". Core keeps an unquoted code a
  number: `script/config` returns `"code":1234` for `m27_arm_num` and
  `"code":"1234"` for `m27_arm`; the check takes both. `1234` is in none
  of the audit records 505 to 542, in no parked approval and in no
  answer; `script_get` of either withheld the sequence
  (`sequence_withheld`).
- **Not written, not shown.** `script_create` with `lock.unlock` was
  refused `lock_minimum` at `sequence[0].target.entity_id`, nothing
  parked; the same with `cover.set_cover_position` waited with the
  difference and the cover listed for `control` (the control).
  `script_get` of `m27_unlock` withheld the sequence; of `m27_cover` it
  returned it.
- **A source in a script waits.** `m27_source`
  (`media_player.select_source`) waited in the unread form; `m27_vol`
  (`volume_set` 0.3) on the same player ran by the rules and the volume
  went from 0.15 to 0.3 (the control).

- **The page** (plan §5 step 7, 0.81.1-dev, headless): the waiting run
  of `script.m27_unlock` reads *Run script.m27_unlock, which acts on or
  reads the entities listed below* (German *script.m27_unlock
  ausführen; es wirkt auf die unten aufgeführten Entitäten oder liest
  sie*), lists `lock.wohnzimmer_wandthermostat_wz` with its name and
  state, and *Decided by: to switch it: m28-locks*: the lock named, not
  the unread form.

Not measured served: the same calls before this change (0.80.0-dev is
no longer installed); the guards hold that a step of the table was
unread before. An automation calling a service of the table; the guards
hold it with the script.

**A code in the state before, and on the page** (decision 4 as
amended), on the test instance with 0.81.3-dev served, 2026-12-13
(Core 2026.12.0; scripts `m30_*` written with the admin token through
the editor's endpoint; a rule allowing `control` on the entities below
and one asking for `configure:script`; the four base rules restored at
the end, hash `454b1481…`):

- **Not changed, not deleted.** `script_update` of `script.m30_code`
  (`lock.unlock` with `data.code` `"4711"`), replacing `sequence` with a
  cover step, was refused *what Home Assistant holds of it already
  cannot be written by ha-airlock*, record `content_refused`, *the state
  before holds a code*; nothing parked. The same for
  `script.m30_cov_code` (`cover.set_cover_position` with a code), so
  the refusal is the code's and not the lock minimum's. `script_delete`
  of either was refused `content_refused` at `sequence[0].data["code"]`.
  The control: `script_update` of `script.m30_nocode` (the lock step
  without the code) waited, the difference listing the cover for
  `control`; `script_update` and `script_delete` of `script.m30_cov`
  (the cover step without the code) each waited; all were denied.
  (`script_delete` of `script.m30_nocode` is refused `lock_minimum`:
  the deletion's state before names the lock.)
- **Not created with a pin.** `script_create` with `light.turn_on` and
  `data.effect.pin` was refused *it holds a code*, record
  `content_refused`, *the state after holds a code*, the pin
  `[redacted]` in the record's arguments; nothing parked. The control:
  the same with `effect.name` waited.
- **Not shown.** `script.m30_view`, written by `script_create`
  (approved), was then given `data.code` `"4711"` with the admin token.
  The page's *Written to Home Assistant* (headless, English and German)
  shows the sequence *as written* without the key and *now* with
  `"code":"[redacted]"`, flagged changed in `sequence`, an undo
  refused. Home Assistant's `script/config` holds `"4711"` (the
  control). `4711` is in none of the audit records 585 to 609, in no
  change, approval or written item the page's interface returns.

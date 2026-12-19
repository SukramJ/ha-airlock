# Hand-over

The state a fresh session starts from. Rewritten at each hand-over, never
appended to; the history is in git.

## 2026-12-19: ADR 0036 closed (PR 5: measurement, ADR)

- **Done:** PRs 1-4 (#336-#339, 0.98.0-dev to 0.101.0-dev) and PR 5:
  ADR 0036 with *Measured* (seven steps on the test instance, 0.97.0-dev
  as the negative control), `docs/rules.md` (the stopped-App limit holds
  for both profiles, and while not listening; the successor's first
  seconds are cut), `CONCEPT.md` R0 row, ADR index, ADR 0023 *Open*
  marked closed. Fable read the ADR; all 16 findings applied (amends
  ADR 0007 step 5, not 0013; the 30 days run from the orphaned time).
- **Measured:** the recorder keeps a removed entity's rows and a
  successor's `sum` goes on from the predecessor's (0.97.0-dev); on
  0.101.0-dev both profiles lose the predecessor's rows when the App
  runs, when the integration was unloaded and when only the deletion
  fell into a stop. Not seen: removal plus creation under the same
  entry while stopped (both profiles read the predecessor). Causes per
  item (decisions 4-5) not measured live.
- **Open, in ADR 0036 *Open*:** Core's new `modified_at` on a restored
  entry as the signal for the stopped case (a cut on it would also cut
  every entry edited while stopped): a decision of its own. The start
  state of a cut id (bounded look-back). Fable's aside: `lineage.go:10`
  and `catalog/cut.go:15` cite `recorder/entity_registry.py:39-56` for
  the rename fact; the rename handling is `:23-45` (comment fix, any
  next code PR).
- **CI flake** of #339 still open (see below, unchanged).
- **Test instance left with:** App 0.101.0-dev, rules `454b1481…`, no
  `m37_*` object. Clients need approving anew (tokens die with a
  restart of the App).
- **Next:** the release and hardening slice (R3, owner chose: first
  tag, which freezes the audit format; AppArmor allow-list). Fresh
  session, Fable plans it.

## 2026-12-19: ADR 0036 PRs 1-4 merged; PR 5 next (measurement, ADR)

- **Done:** PR 1 #336 (`internal/lineage`: first observation, last
  removal, entry id per entity id; the watcher writes it from
  `entity_registry_updated` and from each pass, a rename carries the
  cut; audit `entity_lineage`; 0.98.0-dev), PR 2 #337 (the confined
  connection cuts `history/history_during_period` and
  `recorder/statistics_during_period` by the catalogue's cutter:
  rows at or after max(removed, lost, start sent), remote also first
  observed and never-seen ids at now; statistics: no row before the
  cut, `sum` null always, the first `change` null, an old
  `last_reset` null; a read without lineage or cutter refused,
  `lineage_unknown`; 0.99.0-dev), PR 3 #338 (`omitted_by` per cause,
  seven constants, never an id; 0.100.0-dev), PR 4 #339 (`DecideItem`
  carries `secret_state`/`presence` as the in-force cell's stop; the
  audit view shows the causes; 0.101.0-dev). Owner chose: the start
  state of a cut id left out for now (bounded look-back later), never
  `sum` for any client. All else by default, in `notes/decisions.md`.
- **Fable reviews:** PR 1 four medium defects, PR 2 one (a rename
  moves the rows), all fixed test-first with bite proofs; PR 3 none.
  Limits kept in `notes/decisions.md`: clock skew between Core and the
  App; a failed lineage write followed by a crash; a slow
  integration's null row; the first 5-minute statistics row.
- **Next, PR 5** (plan §3.5 and §5): install 0.101.0-dev on the test
  instance; first, on 0.97.0-dev as the negative control, create
  `input_boolean.m37_x`, switch it, delete and re-create it, read
  `history_read`/`statistics_read` local and remote (the
  predecessor's rows leave); then the same on 0.101.0-dev (they do
  not; remote starts at first observed); repeat with the App stopped
  during the deletion; also a removal with the integration unloaded
  and an energy sensor's `sum` after re-creation (Fable's extra
  points). Then ADR 0036 with *Measured* (better/before/split
  section), `docs/rules.md`, `CONCEPT.md`, the ADR index, ADR 0023
  *Open* closed where it is. Fable reads the ADR once.
- **Open:** a CI flake on #339, unrelated to the diff:
  `TestServedPasswordTextIsRefusedBeforeTheOwnerIsAsked/password`
  failed once under race with "the value tried is on record"; green
  on rerun; 90 local runs with a probe showed no "1234" in the audit
  text. Unverified hypothesis: "1234" occurs by chance in a hex hash
  of the log; a value no hex string can hold would fix it, test-first.
- Local branch `claude/script-run-guard` still kept.

## 2026-12-18: ADR 0036 planned (remote-profile closure)

- **Plan:** `notes/removal-record-plan.md` (Fable's fact note, PRs 1-5,
  guards, measurement). Owner chose R2 (remote cut at first observed,
  local uncut) and R3 (release slice next); R1, R4-R7 by default.
- **Next:** fresh session, Opus: read the plan's *Unverified* lines
  (Fable), then PR 1. Local branch `claude/script-run-guard` kept
  (PR #330 merged, tip differs from its head).

## 2026-12-18: ADR 0035, the R0 diagnosis remainder: slice closed

- **Done:** PR 1 #330 (served guard: a script or automation run over a
  guarded button or `config` setting, directly or through a called
  script, waits locally and is refused remotely; tests only), PR 2 #331
  (`trace_get`, `trace_list` rebuilt, `diagnostics_list`,
  `diagnostics_get`; `redact.StrictText` for a trace's error;
  0.96.0-dev), PR 3 #332 (`hardware_info`, `network_info` through Core;
  `readsOnly` gained `hardware/info` and `network`; 0.97.0-dev), PR 4
  (ADR 0035 with *Measured*, index, `CONCEPT.md` §4). Owner chose O1
  (diagnostics: Core's part only), O2 (no event capture), O3 (host
  facts through Core). Plan: `notes/r0-remainder-plan.md`.
- **Measured** (ADR 0035 *Measured*): every step as planned but two
  not performable live (a run over a guarded button: no such demo
  device; a dongle's serial: empty hardware list on the VM). Found: of
  the resolution centre only `ISSUE_KEYS_FOR_REPAIRS` reaches repairs
  (`no_current_backup` does not) — the ADR and CHANGELOG say so.
- **Test instance left with:** App 0.97.0-dev, rules `454b1481…`, no
  `m36_*` object. Clients `local`/`remote` approved on 0.97.0-dev
  (tokens in this session's scratchpad, gone with it). Drivers built
  from `.measure/m10` and `.measure/ws` (untracked).
- **Open, recorded in `notes/decisions.md` and ADR 0035
  *Consequences*:** a trace tells about entities the rules may deny
  (trigger, a condition's bit) — deciding it per entity is an ADR of
  its own; a trace error of no known form leaves as `[redacted]`;
  `issue_id` unshaped; `trace_list` bounded by Core's stored runs only;
  "enx<MAC>" adapter names on HAOS unverified.
- **Next:** a slice to plan with Fable. Candidates: the remote-profile
  closure (D9 removal record, in-force cause per item; ADR 0023 Open),
  the release and hardening pass (first tag, AppArmor allow-list), a
  per-entity trace decision. Fresh session.

## 2026-12-18: ADR 0034, light values and the last one-value controls: slice closed

- **Done:** PR 1 #324 (light brightness, colour temperature, colour,
  effect; a group refused; 0.92.0-dev), PR 2 #325 (mute, shuffle,
  repeat; 0.93.0-dev), PR 3 #326 (sound mode in tool, script and scene,
  answered from `sound_mode_list`; 0.94.0-dev), PR 4 #327 (button,
  siren, lawn mower; O1: a button on a guarded device under the lock
  minimum, the owner's choice; 0.95.0-dev), PR 5 (ADR 0034 with
  *Measured*, index). Step 0 on the owner's instance (GET only,
  `.measure/m35`, untracked): 14 lights whose state names members, no player with a sound
  mode list, at least 7 buttons beside a guarded entity (a car's engine
  start/stop beside its door lock).
- **Not measured live** (served tests pin them): a brightness on an
  `onoff` light (a switch shown as a light is refused as forwarding),
  the player tools and a listed sound mode (demo players unregistered),
  the sirens (demo unregistered; the instance's other sirens are
  openccu devices, not touched).
- **Test instance left with:** App 0.95.0-dev, rules `454b1481…`, no
  `m35_*` object, the switch_as_x entry removed, `light.bed_light` off,
  `lawn_mower.my_lawn_mower` returning. Clients `m35-local` and
  `m35-remote` approved on 0.95.0-dev (tokens in this session's
  scratchpad, gone with it): approve anew. The App is updated there by
  `.measure/ws supervisor/api` `/store/reload`, then
  `/store/addons/816cd011_ha_airlock/update` (`timeout: null`).
- **Open, recorded in `notes/decisions.md`:** no served test runs a
  script (`script_turn_on`) over a guarded setting or button; a
  malformed `sound_mode_list` makes a player's lists unread for runs
  and writes; `lawn_mower.stop` waits for a Core minimum of 2026.10.0;
  the unverified notes of ADR 0033's hand-over (`1e999`, trace_list,
  flow-style keys, history before a mode change) stay.
- **Next:** a slice to plan with Fable (candidates: the run-path guard
  above, ADR 0034 *Consequences*, `notes/decisions.md`). Fresh session.

## 2026-12-18: ADR 0033, the new domains: slice closed

- **Done:** PR 1 #318 (lock minimum: a guarded device's `config`
  entities, a password text), PR 2 #319 (24 control tools, 0.90.0-dev),
  PR 2b #320 (a password is read by no client, 0.91.0-dev, Core
  2026.8.0 required; 0.91.2-dev corrects the 2026.10.0 of 0.91.0-dev), PR 3 #321 (T24 removed, scenes and scripts of
  the new domains, 0.91.1-dev), PR 4 (ADR 0033 with *Measured*, index).
  Every case of plan §6 measured as planned; not measured: the remote
  tools (the demo remote has no registry entry), the logbook floor
  live (no entry in the window), O1 live (no device with a lock and a
  `config` entity on the test instance); served tests pin them.
- **Test instance left with:** App 0.91.2-dev (`homeassistant:
  "2026.8.0"` accepted by the Supervisor), rules `454b1481…`, no
  `m34_*` object; demo number 500, text "Hello world", water heater
  45 °C (away mode off), vacuum returning to base. Clients of both
  profiles were approved for 0.91.1-dev; after the update approve
  them anew.
- **CodeQL alert 9** (`go/weak-sensitive-data-hashing`,
  `internal/approval/approval.go:249`, since #320) dismissed as a
  false positive on the owner's choice (2026-12-18): its source is the
  word "password" in `secretStop`'s message; the SHA-256 binds an
  approval to the arguments and stores no password.
- **Unverified notes kept:** `1e999` in a written scene; trace_list's
  free-text errors; a flow-style or upper-case key in a hand-written
  file; history recorded before a text's mode changed.
- **Next:** a breadth slice to plan with Fable (open candidates in
  `notes/decisions.md` and ADR 0033 *Consequences*). Fresh session.

## 2026-12-17: ADR 0032, PR 4: slice closed

- **Done:** ADR 0032 written with its index entry; the measurement of
  plan §6 ran on the test instance (ADR 0032 *Measured*): the negative
  control on 0.85.0-dev, writes, runs, binding, options, a select
  (T24), a climate preset and a callee on 0.88.0-dev; every case as
  planned. Not measured: the 404 for a non-player member, the other ten
  new tools inside a scene (served tests of PR 1; the 404 is pinned for
  a player only).
- **Test instance left with:** App 0.88.0-dev, rules `454b1481…`, no
  `m33_*` object, `climate.ecobee` preset `home`; the two journal
  entries of `scene.m33_w0`/`m33_w5` stay (deleted outside ha-airlock).
  Clients of both profiles approved for 0.88.0-dev (tokens in this
  session's scratchpad, gone with it).
- **Driver:** `.measure/m10` gained `states:<id,id>` (admin read of
  state and options) and `decide:<approve|deny>` (every waiting
  approval).
- **Next:** T10 is closed. Open candidates: tools for the new domains
  (ADR 0032, *Not closed here*), a breadth slice to plan with Fable.
  Fresh session.

## 2026-12-17: ADR 0032, step 0 and PR 3 (0.88.0-dev): the run

- **Step 0 measured** (plan §4, `.measure/m33`, untracked): checked on
  the test instance against `m33_count` and after its deletion (removed,
  with `input_select.m33_sel`); the owner's instance, GET only: three
  scenes, two MQTT ones without config or members, one UI scene of 12
  lights and two Zigbee effect `select`s at `unknown`, which PR 2
  refused while Core calls nothing (`select/reproduce_state.py:33-39`).
- **Decided by default (T24, Fable's verdict):** a select's state is
  answered from the entity's live `options`; `unknown`/`unavailable`
  call nothing for counter, number, input_number. Three lines in
  `notes/decisions.md`, T24 in plan §3.
- **Done:** `content.SceneEntryDecides` (T19; input_number included,
  Core takes `"nan"`), `Named.Choices`; gate: `readSceneEntries`
  (whole-entities hash, T20), `ContentFact.Entries` answered in
  `answerRun`, callees (`follow`), the write (`answerSources(Named)`,
  `ownAsked`) and the written view; page mark text widened (en/de,
  bundle). Bite proofs of every guard in the PR body.
- **Fable read:** no high or medium finding; the lows fixed.
- **Local tests:** `cmd/ha-airlock` exhausts the Mac's ephemeral ports
  (16k TIME_WAIT; `main` fails the same way): run it in chunks with
  `scratchpad/chunked.sh` or rely on CI.
- **Next:** PR 4 (ADR 0032, index, measurement `m33_*` of plan §6 on
  the test instance with the App at 0.88.0-dev, which now includes T24
  cases, and amendments to ADR 0008, 0026, 0027, 0031). Fresh session.

## 2026-12-17: ADR 0032, PR 2 (0.87.0-dev): table, write, written view

- **Done:** `internal/content/reproduce.go`: Core's 25 reproduce
  platforms as one table (states, state-as-value, attributes with
  service, key, null rule); `content.Scene` decides every call by
  `knownServices`; a domain outside the table and `unreproduced` is
  refused. `Named.Options`: the write and the written view answer a
  dropdown's `options` from the helper's own (same `get_states` read as
  sources). Pin file `internal/content/testdata/core-reproduce.pin`;
  `TestCoreReproduceFilesAreThePinned` runs with `HA_CORE_DIR=../core`.
  Bite proofs of every plan §5 PR 2 guard in the PR body.
- **Stopgap until PR 3:** `readScenePlayers` marks a scene with
  `options` unread (the run does not answer them yet).
- **Fable read:** no high or medium finding. Fixed: `input_number`
  state only a plain decimal (`"nan"` passed Core's `float()`);
  citations. Limits for ADR 0032: a bare fan `on` reaches
  `fan.set_direction`/`fan.oscillate` with None (both known, Core's
  schema refuses None); `input_datetime` row lists the key `datetime`
  only (the service is unknown anyway); a custom integration shadowing
  an `unreproduced` domain is unverified.
- **Decided by default:** four lines in `notes/decisions.md` (PR 2).
- **Next:** step 0 (read-only count on the owner's instance,
  `.ha.cred`, plan §4), then PR 3 (0.88.0-dev, the run). Fresh session.

## 2026-12-17: ADR 0032, PR 1 (#313) merged

- **Done:** 0.86.0-dev, the eleven control tools of T12 (b) with their
  `knownServices` rows, phrases (forms `SetPreset` … `SetTiltOpen`, value
  kinds `Direction`, `OnOff`), `docs/tools.md`. Field kinds `direction`
  (`forward`/`reverse`) and `boolean` (JSON only). Bite proofs in the
  PR body. `TestServedToolsSendHomeAssistantOnlyWhatTheyDeclare` drives
  the handler stage on two servers (sixty calls a minute per client).
- **Decided by default:** T23 (plan §3, `notes/decisions.md`): modes and
  presets are option text, no list read.
- **Fable read:** no security finding. Limits recorded in plan §3 T23
  for ADR 0032: an MQTT fan's other direction cannot be set (fails
  closed); a script's `humidifier.set_mode` takes any JSON string; a
  script's `fan.set_direction` without data reaches Core.
- **Next:** PR 2 (0.87.0-dev): `internal/content/reproduce.go`, the
  table, write and written view, `Named.Options` (plan §5). Then step 0
  (read-only count on the owner's instance) before PR 3. Fresh session.

## 2026-12-17: T10 planned (ADR 0032)

- **Done:** Fable planned T10, `notes/scene-services-plan.md`: one
  reproduce table for all 25 Core domains with the platform; a scene's
  state or attribute counts as the service Core calls for it and is
  decided as a script's call (refused in a write, unread at a run).
  Owner chose T12 (b), eleven new control tools, and T13 (b),
  `input_select` `options` answered from the helper's live list. The
  rest by default (`notes/decisions.md`).
- **Next:** PR 1 (0.86.0-dev), the eleven tools (plan §5). Then PR 2
  (table, write), step 0 (read-only count on the owner's instance,
  `.ha.cred`) before PR 3 (run), PR 4 ADR 0032 and the measurement
  (`m33_*`). Fresh session.

## 2026-12-17: ADR 0031, PR 3: slice closed

- **Done:** ADR 0031 written, with its index entry. The measurement of
  plan §6 ran on the test instance (ADR 0031 *Measured*): the negative
  control on 0.83.0-dev, writes and runs on 0.85.0-dev; every case
  behaved as planned. The 404 case was not measured (it needs an edit
  of the configuration files); a served test pins it.
- **Test instance left with:** App 0.85.0-dev, rules `454b1481…`, no
  `m32_*` scene or script, the player `m32_player` installed (list
  `["m32_a","m32_b"]`, source `m32_b`). After an App update the
  clients' tokens no longer work: approve the clients anew.
- **How the App is updated there:** `.measure/ws supervisor/api` with
  `/store/reload` (answers an error, but reloads within about a minute)
  and `/store/addons/<slug>/update` with `timeout: null`. Core's
  `/api/hassio/store/...` REST proxy does not pass the update.
- **Next:** T10, "a scene sets what a script may call", one reproduce
  table per domain, `input_select.set_options` and `alarm_trigger`
  first (ADR 0031 *Consequences*). Plan it with Fable first. Fresh
  session.

## 2026-12-17: ADR 0031, PR 1 (#307) and PR 2 (#308) merged

- **Done:** §6 step 0 measured on the owner's instance (read-only, an
  admin token the owner put in the untracked `.ha.cred`): 3 scenes, none
  with a `media_player` member, so T6 is (a), no mute tool. PR 1
  (0.84.0-dev): `content.Scene` checks a media player's six reproduce
  attributes, `source` in `Named.Sources`. PR 2 (0.85.0-dev):
  `readScene` reads the scene editor's file where a member is a player
  (`readScenePlayers`), hashes the players' entries before the check,
  and a callee scene's hash includes it. Guards with bite proofs in the
  PR bodies. CI green on both.
- **Fable reads:** PR 1: `scene_get` declares no `Kind`, so it does not
  withhold a scene (a claim corrected; behaviour unchanged). PR 2: an
  unread scene's approval is now bound to the file (fixed); a stale
  `scenes.yaml` entry with the id of an included scene is checked in
  its place (plan §1, a limit for ADR 0031).
- **Decided by default** (`notes/decisions.md`): an attribute is read as
  the same-named key of its service in `knownServices`; no endpoint is
  declared for the file read, the gate reads facts on `g.core`.
- **Local gate:** `go test ./...` exhausts the ephemeral ports at the
  default parallelism on this Mac; run it with `-p 2 -parallel 4`.
- **Next: PR 3.** ADR 0031 with its index entry (amends ADR 0008 scenes,
  ADR 0026 decisions 4–5, ADR 0030 decision 4; limits: hand edit not
  reloaded, stale `scenes.yaml` entry, the six-attribute pin is a copy;
  T10 open: other domains, `input_select.set_options` and
  `alarm_trigger` first). The measurement of plan §6 on the test
  instance: step 1 (negative control) on the App as it is there now
  (0.83.0-dev), then update the App to 0.85.0-dev and run steps 2 and 3
  there (0.84.0-dev is not installed on its own: its write behaviour is
  in 0.85.0-dev unchanged). Objects `m32_*`, player `m32_player`
  (list `["m32_a","m32_b"]`, `m32_player.set_sources`). Fresh session.

## 2026-12-17: scene slice S11 planned (ADR 0031)

- **Done:** Fable planned S11, `notes/scene-source-plan.md`. A scene's
  `source` is answered from the player's list, as for a tool and a
  script (T1, owner chose, superseding S11 (a)). `sound_mode`,
  `is_volume_muted` and `media_content_*` on a media-player member are
  refused in a write and unread at a run. The run reads the stored
  scene file only when a member is a media player (T4, T5).
- **Open first (T6, owner chose "count first"):** plan §6 step 0, a
  read-only count of the owner's scenes with a `media_player` member
  and the attributes each sets. There is no `.ha.cred` for the owner's
  instance in the repo, so the count needs an admin token from the
  owner, or ha-airlock's `scene_get` on the owner's instance. If such
  scenes carry `is_volume_muted`, PR 1 adds `media_player_volume_mute`.
- **Next:** PR 1 (0.84.0-dev): `content.Scene` and the write, guards in
  plan §5. Then PR 2 (0.85.0-dev): the run. Then PR 3: ADR 0031 and the
  measurement. Fresh session.

## 2026-12-17: ADR 0030, PR 3: slice closed

- **Done:** ADR 0030 written, with its index entry. The measurement of
  plan §6 ran on the test instance (ADR 0030 *Measured*, plan §9):
  cases 1–8, the negative control on 0.82.0-dev before the update to
  0.83.0-dev. Every case behaved as planned.
- **Measurement player:** `media_player.vlc_telnet` lists no source, so
  a custom integration `m32_player` was installed on the test instance
  (registered, list `["m32_a","m32_b"]`, service
  `m32_player.set_sources`). It stays for S11 (decisions.md).
- **Case 8 confirmed the scene gap:** a scene with
  `source: m32_not_listed` ran by the rules, without approval, and set
  the unlisted source, on both versions.
- **Plan §2's question:** Core keeps `source_list` while off (capability
  attribute); a real integration emptying it is still not measured.
- **Test instance left with:** App 0.83.0-dev, rules `454b1481…`, no
  `m32_*` script or scene, the player installed, two clients approved
  anew (local, remote).
- **Next:** the scene slice (plan S11): `content.Scene` refuses
  `source`, `sound_mode`, `media_content_*` and `is_volume_muted` on a
  media-player member in a write; the run side after it. Plan it with
  Fable first. Fresh session.

## 2026-12-17: ADR 0030, PR 2 (#303, 0.83.0-dev) merged

- **Done:** `internal/gate/sources.go` answers each source a script or
  an automation selects (own and callees') from the player's
  `source_list`: at a run (`answerRun`, players let in only), a write
  (`decideContent`, `content_refused`) and the written view
  (`judgeSources`). Unlisted at a run: asks locally with the player
  marked (`approval.Entity.Unlisted`), `remote_profile` remotely. The
  answers bind the approval (`ContentFact.Sources`). Seven guards with
  bite proofs (plan §8). CI green.
- **Open point answered:** a write is decided again when its approval is
  used (`preflight` → `planned` → `decideContent`); pinned by
  `TestServedWriteSelectingAnUnlistedSourceIsRefused`.
- **Decided by default** (`notes/decisions.md`): unlisted does not set
  `Unread` (the sentence stays, the player is marked); no answers in the
  write's key; S4 as a unit guard (the snapshot reads `get_states` for
  every media player before the rules).
- **Fable hunt:** nothing high; medium-low fixed (written view's reason
  redacted). Lows in plan §8 (no served test for a callee's source in a
  write or the written view; `Listed: false` recorded for a run refused
  before the answers).
- **Next: PR 3.** ADR 0030 with its index entry, the measurement of plan
  §6 on the test instance (`m32_*`, `media_player.vlc_telnet`; negative
  control on 0.82.1-dev first, then update the App to 0.83.0-dev), case 8
  (the scene gap, S11), and the plan §2 question whether VLC drops
  `source_list` while off. Fresh session.

## 2026-12-17: ADR 0030, PR 1 (#301, 0.82.1-dev)

- **Done:** in `internal/content`, `media_player.select_source` is a
  known service (`sourceValue`). The `…Calling` reads return
  `Named.Sources` (`Entity`, `Source`, `Place`), and the plain reads
  refuse the service at its action. The exception in the catalog guard
  is gone. Six guards have bite proofs (PR #301 lists them).
- **Decided by default** (`notes/decisions.md`): the gate already used
  the `…Calling` reads, so `sourcesUnread` (`internal/gate/content.go`)
  wraps them fail closed. Until PR 2, a configuration with a source is
  unread at a run and refused in a write, as before. No CHANGELOG
  entry. Fable's read of the diff found nothing high: every caller
  passes through the wrapper.
- **Next: PR 2** in `internal/gate` and `internal/catalog`, written by
  the coordinator. Remove `sourcesUnread` (its call sites are
  `content.go` `contentCheck` and `run.go` `readOwnRun`) and replace it
  with `answerSources`. The served tests that use `select_source` as
  their "unread" example (`runscripts_test.go:178`, `:232`, `:301`) and
  the "source" rows in `scripts_test.go`/`automations_test.go` then need
  another example or the new expectation. Also open: is a write's
  approval decided again when the write runs (`gate.go:1332`)? Version
  0.83.0-dev. Fresh session.

## 2026-12-17: ADR 0030 planned (`select_source` in a script)

- **Done:** Fable planned the slice in
  [`source-in-script-plan.md`](./source-in-script-plan.md), PR #300.
  `Named.Sources` sits beside the calls of ADR 0029. The gate answers
  each source from `source_list`, and the answers are bound to the
  approval. A write is decided against today's list, and every run
  checks the source again.
- **Owner chose:** an unlisted source at a run asks (S3). The scene gap
  (§0, not yet measured) is measured first, as case 8, and then gets its
  own slice (S11).
- **Open in PR 2:** is a write's approval decided again when the write
  runs? `gate.go:1332` is the only caller of `decideContent`.
- **Next:** PR 1 in `internal/content` (`impl` agent). After it, PR 2 in
  `internal/gate`, a security path the coordinator writes. Fresh
  session.

## 2026-12-16 — ADR 0029: PR 3, slice closed

- **Done:** ADR 0029 written, with the index entry. The measurement of
  plan §6 ran on the test instance: cases 1–7, the negative control on
  0.81.4-dev before the update to 0.82.0-dev (ADR 0029 *Measured*, plan
  §9). PR 0's two page fixes were checked headless: the state facet in
  German, and the what-if dropping an answer when the client changes.
- **Core read (Fable):** `automation.turn_on` and `turn_off` run no
  action. Reading their content is a superset. The cycle rule is
  stricter than Core for those two, so an automation
  that turns itself off is refused as a cycle. That over-refusal is
  kept (decided by default, `notes/decisions.md`). The comment in
  `follow.go` now names the scope.
- **Test instance left with:** App 0.82.0-dev, the four base rules
  (`454b1481…`), no `m31_*` object. Two clients were approved anew (a
  local one and a remote one); the remote one is opened by no rule now.
- **Open, low:** an automation that turns itself off could be read
  instead of refused as a cycle (plan §9).
- **Next:** the next slice. `select_source` in a script (A1) is an entry
  on ADR 0029's seam (plan §7). Fresh session.

## 2026-12-16 — ADR 0029: PR 2 (#297, 0.82.0-dev) merged

- **Done:** `internal/gate/follow.go`. A run, a write and the written
  view read a scene, a script or an automation through the call. Each
  callee is decided for `control`, then its entities as the run's own.
  Each callee's hash binds the approval (`ContentFact.Called`). The
  bounds are depth 4 and 16 callees. A cycle is unread. A Never service
  in any callee refuses. An unread callee no longer stops the reading.
  The five guards have bite proofs (PR #297 lists them, plan §8 too).
  CI was green, race included.
- **Fable hunt:** nothing high. One medium-low is fixed: an unread
  callee hid a later Never service. The lows are kept and listed in
  plan §8.
- **Decided by default** (`notes/decisions.md`): the approval sentence
  stays as it is, since the callee and its entities are listed. A
  callee read error is `unresolved`. The client of a refused write is
  told the call's place and a fixed reason. The CHANGELOG entry went in
  with PR 2.
- **Next: PR 3.** The ADR 0029 text, then the measurement of plan §6 on
  the test instance (`m31_*` objects, App update to 0.82.0-dev), then
  PR 0's two page fixes, checked headless. Also read in Core whether
  `automation.turn_on`/`turn_off` run actions; the cycle comment in
  `follow.go` depends on it (plan §8). Fresh session.

## 2026-12-16 — ADR 0029: PR 0 (#294, 0.81.5-dev) and PR 1 (#295) merged

- **Done:** PR 0 contained the three lows. The what-if drops an answer in
  flight when the client or the tool changes. The written view's state
  facet now shows the page's words. The undo-turn test orders its undos
  by the goroutines parked in `gate.turn` (`runtime.Stack`), not by a
  sleep, and runs alone. The Makefile vets solaris as amd64. PR 1 is in
  `internal/content`: `Named.Calls`, the four `…Calling` reads,
  `CalledServices()` and the catalog guard
  `TestCalledServicesAreTheRunToolsServices`, each guard with its bite
  proof (PR #295 lists them). CI was green, the race job included.
- **Decided by default:** the test orders its undos without a seam in
  the gate; `data: {}` is accepted in a followed call; the scene step
  takes one entity id; the callee also stands in `Control`
  (`notes/decisions.md`).
- **Not measured:** the two page fixes of PR 0 are not yet checked
  headless on the test instance. That check goes with PR 3's
  measurement.
- **Local host:** a Mac now. `cmd/ha-airlock`'s tests run out of
  ephemeral ports under `make ci`; run that package with `-parallel 3`.
- **Next:** PR 2 (`internal/gate/follow.go`, `readRun`, the binding
  `ContentFact.Called`, `decideContent`, the written view, the approval
  sentence, the `config.yaml` minor bump; plan §4–§5). It is a security
  path, so the coordinator writes it. Fresh session.

## 2026-12-16 — next slice planned: ADR 0029 (called content)

- **Done:** Fable chose and planned the next slice:
  [`called-content-plan.md`](./called-content-plan.md). A script or an
  automation that calls a scene, a script or an automation is read
  through the call (A2 of content-services-plan §2); `select_source` in a
  script (A1) later becomes an entry on the same seam. Core citations
  range-checked at `4bd327bcfb7`. Decisions N1–N11 by default
  (`notes/decisions.md`); the least certain are N5 (a cycle unread) and
  N7 (a write follows calls), both reversible towards looser.
- **Next:** PR 0 (the three lows of 2026-12-13), then PR 1
  (`internal/content`, `Calls`, agent `impl` possible), PR 2
  (`internal/gate` `follow.go`, binding, written view: security path,
  the coordinator's own), PR 3 (ADR 0029, measurement on the test
  instance per plan §6). Fresh session.

## 2026-12-13 — written view of a client of two profiles (#291, 0.81.4-dev)

- **Done:** Fable read the observation of #289's measurement: a defect
  (medium). The written view now decides a client holding a local and a
  remote grant as local (a write passes only local, `classFloor`); a
  client left with remote grants only is flagged `remote_profile`, the
  floor now first in `judgeWritten` (Fable's review of the first cut:
  it was skipped for an item without a learned entity and left a
  renamed one undecided). In-force, explain and what-if take `profile`;
  the page sends the chosen grant's. Guards with bite proofs:
  `TestServedWrittenByAClientOfTwoProfilesIsDecidedAsItsLocalGrant`
  (listing, rules check, floor), `TestServedViewsOfAClientOfTwoProfilesAreDecidedForTheNamedOne`.
  Merged as #291.
- **Measured** on the test instance (App 0.81.4-dev, Claude Code client
  with local and remote grants, base rules `454b1481…`): the three
  written dashboards read `allowed` (before: *not decided*, English
  reason); the rules check of a draft adding a deny of
  `configure:dashboard` lists all three `allowed → flagged` by it, the
  set itself lists none (control); `api/v1/in-force` without a profile
  409, `local` and `remote` 200 with that profile, `elsewhere` 404;
  headless EN and DE: no profile reason in the written view, the
  in-force select offers both grants and `remote` answers without an
  error. Nothing was written to the instance.
- **Decided by default:** local if any grant is local (line in
  `notes/decisions.md`).
- **Open, low:** the what-if keeps an answer in flight when the grant
  is switched (`airlock-what-if.ts`, no request bump in `onClient`,
  pre-existing); the written view's facet shows the raw state value
  (`allowed`) on the German page; `TestServedUndoDoesNotWaitBehindAnotherBeyondOneTimeout`
  failed once under `-race` on CI (#291, timing; green on rerun).
- **Next:** plan §10 "Out of scope" (`notes/content-services-plan.md`
  §2 names where each goes) or the next slice. Fresh session.

## 2026-12-13 — #289 measured on the test instance (0.81.3-dev)

- **Done:** handover steps 1–4 of #289 measured served (ADR 0027
  *Measured*, last block; ADR 0028 *Measured*, last paragraph): update
  and delete of a script holding a code refused `content_refused`,
  nothing parked, controls waited and were denied; `script_create` with
  `effect.pin` refused, `effect.name` waited; the page's *Written to
  Home Assistant* shows a code added later as `[redacted]` (headless,
  EN and DE); `lock_open` without the feature records
  `supported_features=0`, the control `=1`. `4711` in no record 585–609.
- **Test instance left with:** App 0.81.3-dev; the four base rules
  (`454b1481…`); `m30_*` scripts deleted; both locks `locked`. Five
  registry items `script.m30_*` stay unacknowledged on the page.
- **Observed, not judged:** every written item reads *not decided — the
  client holds grants of different profiles* (the Claude Code client
  holds a local and an older remote grant), and that reason stays
  English on the German page. To read with Fable whether it is a
  defect or intended.
- **Next:** plan §10 "Out of scope" or the next slice. Fresh session.

## 2026-12-13 — a code kept out of journal, undo and page; facts in `unsupported` (#289, 0.81.3-dev)

- **Done:** plan §10's two low points (plan §10 has the as-built).
  Fable's decision note (refuse in the gate, redact at the page) and
  Fable's hunt of the first cut (one medium: a client's `effect.pin`
  hidden from the approving owner; two lows) — all fixed in #289.
  Merged, CI green.
- **Decided by default:** the check takes `redact.CodeKeys` only, not
  every sensitive key (line in `notes/decisions.md`).
- **Not done:** the measurement on the test instance (App 0.81.3-dev):
  1. a script written with the admin token holding `lock.unlock` with
     `data.code`: `script_update` replacing `sequence` and
     `script_delete` refused `content_refused`, nothing waits;
     control: the same without the code waits;
  2. `script_create` with `light.turn_on` and `data.effect.pin`
     refused; control `effect.name` waits;
  3. the page's written view of a script ha-airlock wrote, then given a
     code by the admin token: shows `[redacted]` (headless page);
  4. `lock_open` on a lock with `supported_features` 0: the record's
     `facts` is `supported_features=0`.
  Then clean up (`m30_*`), ADR 0027 *Measured* line, this hand-over.
- **Next:** measure as above on branch `docs/code-before-measured`;
  then plan §10's "Out of scope" or the next slice. Fresh session.

## 2026-12-13 — forwarding: switch-platform light, flux, wake_on_lan (#287, 0.81.2-dev)

- **Done:** plan §10's first point. Fable read and swept Core; measured
  before (each call acted on an undecided entity) and after (refused
  `forwards`, control runs) on the test instance; fix in
  `forwardingIntegrations` with a served guard and bite proof per
  entry. Merged as #287.
- **Decided by default:** the three listed per integration; WoL listed
  despite ADR 0025's televisions (line in `notes/decisions.md`).
- **Test instance left with:** App 0.81.2-dev, four base rules, no
  `m29_*`; SSH App key `/tmp/claude-1000/s/009143257792/scratchpad/sshkey`
  (user `hassio`, `sudo` for `/config`).
- **Open, unverified (Fable sweep):** PluggableAction turn-on of
  webostv, lg_netcast, philips_js, samsungtv, panasonic_viera is ADR
  0025's accepted limit; forwarding by direct method calls or events
  was not swept.
- **Next:** plan §10: the redaction of `code` in a difference and the
  journal; the facts in an `unsupported` record. Fresh session.

## 2026-12-13 — content services slice closed (ADR 0027, 0028; 0.81.1-dev)

- **Done:** PR 2 (#285, ADR 0028): `lock_open` and the four arm tools
  read `supported_features` and refuse `unsupported` after the verdict,
  before the approval; four guards with bite proofs; plus a fix of the
  flaky `internal/hafiles` helper test (ETXTBSY). Measured served (plan
  §5 steps 6–7, ADR 0028 *Measured*, step 7 in ADR 0027 *Measured*).
  PR 3: plan §8–§10, `CONCEPT.md` §9.
- **Decided by default:** the refusal's words in the page catalogue,
  the record keeps the rules, an absent attribute is 0 (one line in
  `notes/decisions.md`).
- **Test instance left with:** App 0.81.1-dev; the four base rules;
  the `m27_*` scripts deleted; locks `locked`.
- **Not performable:** an arm mode a panel lacks (every panel states
  63).
- **Next:** plan §10: the switch-platform light (read with Fable,
  measure, fix PR if it holds); the redaction of `code` in a
  difference and the journal; the facts in an `unsupported` record.
  Fresh session.

## 2026-12-13 — content services PR 1 measured (0.81.0-dev)

- **Measured (plan §5 steps 1–5, ADR 0027 *Measured*):** a cover script
  runs by the rules, with `speed` it waits unread; an unlock script
  waits naming the lock, runs once approved, remote refused with nothing
  parked; a code (text or number, Core keeps an unquoted one a number)
  arms the panel and is in no record, approval or answer, without it
  Core refuses; `script_create` with `lock.unlock` refused
  `lock_minimum`; `select_source` waits unread, `volume_set` runs.
- **Test instance left with:** App 0.81.0-dev; scripts `m27_cover`,
  `m27_cover_speed`, `m27_unlock`, `m27_source`, `m27_vol`, `m27_arm`,
  `m27_arm_num`, `m27_arm_nocode` (kept for §5 step 7, removed at the
  slice's end); the four base rules; lock, cover and volume restored.
- **Not done:** the "before" control of step 1 (0.80.0-dev is gone;
  the guards hold it); an automation of the table served.
- **Next:** PR 2 (ADR 0028, 0.81.1-dev) per plan §4, then §5 steps 6–7;
  the switch-platform light (plan §4 "Open after PR 1"). Fresh session.

## 2026-12-13 — content services PR 1 merged (#283, ADR 0027, 0.81.0-dev)

- **Done:** the range check of the plan (plan §1 "Range check": Core
  holds, three small shifts on this side); PR 1 as plan §4: table of
  47 services (`internal/content/services.go`), data closed to the
  tool's field, `exclude` refused, `code` read only by
  `RunningScript`/`RunningAutomation` (`readRun`), refused in write and
  read; ADR 0027; 8 guards with bite proofs. Squash-merged in #283
  together with the plan (its title is the plan's).
- **Fable hunt:** no defect in the diff. Two older findings in plan §4
  "Open after PR 1": a code in an update's state before is shown to the
  owner and journalled (stated as ADR 0027's limit; fix candidate:
  redact `code` in a difference and the journal); a light of platform
  `switch` is not seen as forwarding (medium, unverified; measure).
- **Not done:** plan §5 steps 1–5 on the test instance (ADR 0027
  *Measured*).
- **Next:** measure PR 1 (§5 steps 1–5), then PR 2 (ADR 0028,
  0.81.1-dev). The switch-platform light: read and measure, then a fix
  PR if it holds. Fresh session.

## 2026-12-13 — content services slice planned (Fable)

- **Done:** `notes/content-services-plan.md` (Fable, Core read at
  `7cabde12812`): both §10 candidates. ADR 0027 — the content check
  knows the 47 services the control tools call (`data` closed to the
  tool's field, `code` read in a run only, `select_source` stays
  unknown); ADR 0028 — `lock_open` and the arm tools refuse
  `unsupported` before asking. D1–D12 in `notes/decisions.md`, all by
  default; D1 widens what an R2 write may hold (named to the owner).
- **Not done:** the range check of the plan's citations (Opus) — first
  task of PR 1; the light keys' validators read only in part; whether a
  YAML `code: 1234` arrives as a number (measurement step 3).
- **Next:** PR 1 (ADR 0027, 0.81.0-dev) per plan §4, test-first with the
  `exclude` case. `internal/content` and `internal/gate` are security
  paths: the coordinating session implements them. Fresh session.

## 2026-12-13 — R1 breadth slice closed (PR 5, docs only)

- **Done:** plan §7–§10 (as built, measurement as performed, step 7,
  open after the slice), `CONCEPT.md` §9 (measured and unverified of
  the slice), step 7 measured headless (lock, unread script, scene
  approvals; ADR 0024 and 0026 *Measured*). ADR 0026's scene line
  corrected: the page names a deciding rule for the content's entities
  only, not for the scene's own row.
- **Test instance left with:** rules reset to the four base rules; the
  step 7 scene deleted; the `m26_*` scripts and automations and the
  `m26yaml` blocks of the previous entry still there.
- **Not done:** the Fable read of the new notes text (summaries of the
  ADRs' *Measured*, one citation of this repo's page code read by the
  coordinator); auto-merge is refused by the session's permission
  check, the owner merges #281 and this PR.
- **Next:** the slice is done. Candidates (plan §10): the content check
  learning the services of ADR 0009–0011 and ADR 0024–0026 (most
  scripts wait until then), `lock_open` asking only for a lock with the
  feature. Plan the next slice with Fable in a fresh session.

## 2026-12-13 — ADR 0026 scripts and automations measured (0.80.0-dev)

- **Measured (plan §5 step 6, ADR 0026 *Measured*):** a readable script
  runs; a template waits (reason names the place), runs once approved,
  remote refused; a script calling another waits; changed content
  waits again (hash in the record changed); `automation_trigger` keeps
  the conditions (trace `failed_conditions`), the true-condition
  control acts; turn off/on work; a YAML automation without `id` is
  refused `unregistered`. `raw_config` of YAML objects is Core's
  migrated shape (`service:` → `action:`), not the file's text.
- **Test instance left with:** scripts `m26_plain|template|calls|yaml`,
  automations `m26_false|true|yaml`; `configuration.yaml` has the
  `m26yaml` blocks (original in `configuration.yaml.pre-m26`); the
  SSH App holds an extra measurement key (scratchpad of this session);
  rules reset to the four base rules.
- **Not done:** plan §5 step 7 screenshot of an unread script.
- **Next:** PR 5 — plan §5 close-out, `CONCEPT.md` §9, the plan's
  "as built". Fresh session.

## 2026-12-13 — R1 breadth PR 4 built (#280, 0.80.0-dev)

- **Built:** ADR 0026 decisions 9–13 — `script_turn_on`,
  `automation_trigger` (`skip_condition: false`), `automation_turn_on`,
  `automation_turn_off`; the gate reads `script/config` /
  `automation/config` (`readRun`, `internal/gate/run.go`), decides
  control members and read entities, binds the SHA-256 of `raw_config`;
  `content.RunningAutomation` passes the text `id`; the forecast reads
  both commands; the in-force view marks run cells `by_content`.
- **Fable's medium taken test-first:** a Never-list service anywhere in
  the configuration (template text included) refuses `never_service`;
  before, it waited as unread and ran once approved.
- **Decided by default:** seven lines in `notes/decisions.md`.
- **Not done:** auto-merge of #280 was refused by the session's
  permission check; the owner merges. CI green.
- **Next:** after the merge, plan §5 step 6 on the test instance (a
  readable script runs, a template waits, a script calling another
  waits, an automation with a false condition triggered does nothing,
  control with a true one acts; `raw_config` of a UI and a YAML object
  recorded) → ADR 0026 *Measured*. Then PR 5 (plan §5 close-out,
  `CONCEPT.md` §9). Fresh session.

## 2026-12-13 — R1 breadth PR 3 merged and measured (0.79.0-dev)

- **Measured:** `lock_open` (ADR 0024 *Measured*, #277): waits, runs,
  `unlocked` from the device; without the feature Core refuses. ADR
  0025 with a registered player: the official VLC App (`core_vlc`, left
  installed on the test instance, `media_player.vlc_telnet`, lists no
  sources) — volume, unlisted source, group refused. ADR 0026 scenes
  served (#279): allowed runs, denied refuses, lock waits / remote
  refused, changed content waits again.
- **Built (#278):** `scene_turn_on`; the gate reads `RunContent` and
  decides every member (`internal/gate/run.go`); unread content or a
  forwarding/unregistered member asks, remote refused; binding holds
  the members; `content_unchecked` fail-closed. Fable's medium (own-App
  member that forwards was asked) fixed test-first.
- **Decided by default:** six lines in `notes/decisions.md` (2026-12-13).
- **Next:** PR 4 (plan §4): `script_turn_on`, `automation_trigger`
  (`skip_condition: false`), `automation_turn_on`/`_turn_off`, decided by
  `content.Script`/`content.Automation` over `script/config` and
  `automation/config` (plan D4); reuse `decideRun` (take members from
  `content.Named`, `Control` and `Read`); take up the in-force view
  showing that a run is decided by content. Fresh session.

## 2026-12-12 — R1 breadth PR 2 built (0.78.0-dev)

- **Built:** ADR 0025 — nine media player tools; `volume` in whole
  percent sent as its exact hundredth (`volume_level`); `select_source`
  checked against `source_list`, read by the gate (`catalog.SourceList`,
  `readSources`) and bound to the approval; `universal` on the
  forwarding list; a player grouped with another refused `forwards`
  (Fable's medium, fixed test-first). Guards with bites (ADR 0025
  *Guards*).
- **Decided by default:** three lines in `notes/decisions.md`, among
  them: televisions whose turn-on runs the owner's turn-on automations
  stay offered (limit stated). `lock_open` deferred recorded as owner
  chose.
- **Measurement blocked on the demo:** every demo player has no
  unique id, so no registry entry (refused `unregistered`); the test
  instance has no other player. Needs a registered player (an App or
  integration that provides one) before plan §5 step 4.
- **Next:** after the merge, measure served with a registered player
  (enter under ADR 0025 *Measured*). Then PR 3, scenes (ADR 0026).
  Fresh session.

## 2026-12-12 — R1 breadth PR 1 measured served (0.77.0-dev)

- **Measured (test instance, plan §5 steps 1–3; ADR 0024 *Measured*):**
  a `code` in the arguments is recorded `[redacted]`, the entity id in
  clear; a lock waits under `allow` and runs after the approval; remote
  refused with nothing parked (control: the same rule switches the test
  helper); the panel refuses arming without a default code (Core) and
  arms/disarms with one set in the registry; no `1234` in audit or
  approvals.
- **Found:** Core's demo locks have no unique id, hence no registry
  entry: ha-airlock refuses them `unregistered`. Measured on an MQTT lock
  of the test instance instead. The plan's §5 step 5 (a scene with
  `lock.front_door`) needs another lock for the same reason.
- **Open:** `lock_open` not measured (the session's auto-mode check
  stopped the call on `lock.hausanschlussraum_turschloss_ne`); the owner
  can run it or allow it. Test instance restored (rules hash `454b14…`).
- **Next:** PR 2, media players (ADR 0025). Fresh session.

## 2026-12-12 — R1 breadth PR 1 built (0.77.0-dev)

- **Built:** ADR 0024 — eight tools for locks and alarm panels (every
  call waits, remote refused, no code taken); the code leak fixed
  test-first (`redact.CodeKeys` in `redactedArguments`, `default_code`
  a credential key, non-object arguments kept as a fact only). Five
  guards with bites (ADR 0024 *Guards*). Fable read the diff: no bypass;
  the medium (double-encoded arguments) and both lows taken, citations
  corrected.
- **Decided by default:** three lines in `notes/decisions.md`.
- **Next:** after the merge, measure served (plan §5 steps 1–3 on the
  test instance; enter under ADR 0024 *Measured*). Then PR 2, media
  players (ADR 0025). Fresh session.

## 2026-12-12 — R1 breadth slice planned

- **Planned (#271):** [r1-breadth-plan](./r1-breadth-plan.md), by Fable at
  core `7cabde12812`: ADR 0024 locks and alarm panels (approval, no code
  from the client), ADR 0025 media players, ADR 0026 runs of scenes,
  scripts and automations decided over every entity their content names.
  Five PRs (plan §4), 0.77.0-dev onward.
- **Owner chose:** the slice; D2 (content not read whole waits for
  approval, remote refused); D8 (class `control`, no new class).
  The rest by default (`notes/decisions.md`).
- **Found, served today:** a `code` key in any tool's arguments reaches
  the audit log unredacted (`gate.go:272`, `redact.go:28-32`). PR 1
  fixes it test-first.
- **Next:** PR 1 (plan §4): code redaction test-first, then ADR 0024 and
  the lock/alarm tools. Security path (redaction, tiers): the
  coordinator implements; Fable reads the diff before merge. Fresh
  session.

## 2026-12-11 — Remote profile PR 4 measured served (0.76.0-dev)

- **Measured (test instance, headless page, plan §13):** the approval
  form's remote note (gone for `local`); 5 remote grants marked
  unopened under rules without `clients`, 0 once a `profile: remote`
  rule is added, local never; the rule form's note for `remote` with
  `configure:helper`, gone for `local` or `read`. Five floors named in
  the audit result; a local `config_file_list` served as control.
- **The remote profile slice is done.** Open: D9 (an ADR of its own:
  ha-airlock's record of removals, plan §12), the in-force cause for a
  presence item (`notes/decisions.md`).
- **Next:** the owner picks the next slice. Fresh session.

## 2026-12-10 — Remote profile PR 4 built (0.76.0-dev)

- **Built:** D10 — the page states what remote never reaches (approval
  form, unopened remote grant marked, rule-form note on closed classes);
  the floor's audit result names the floor. Close-out of CONCEPT
  ([plan §12](./remote-profile-plan.md)).
- **Decided by default:** four lines in `notes/decisions.md`, among them
  D9 left open (a `created_at` cut misses a recreated helper; needs an
  ADR of its own) and the in-force cause for a presence item.
- **Next:** measure PR 4 served (plan §12, headless page). Then the
  remote profile slice is done; open: D9 ADR, item cause. Fresh session.

## 2026-12-10 — Remote profile PR 3 measured served (0.75.0-dev)

- **Measured (test instance, plan §11):** `states_get` on one sensor
  carrying presence keys: remote gets six keys `[redacted]` and the
  audit says `6 redactions`; local gets every value, `0 redactions`;
  `time_zone` kept for both. `history_read` not performed (a REST
  state has no registry entry; refused `unregistered` for both).
- **Next:** PR 4 (page D10, D9, close-out; plan §4). Fresh session.

## 2026-12-10 — Remote profile PR 3 built (0.75.0-dev)

- **Built (#267):** ADR 0023 decision 10 — a result for every profile
  but `local` loses twelve whole-named presence keys
  (`redact.PresenceKeys`, `withheldKeys` in the gate). Guard
  `TestRemoteResultCarriesNoPresenceKey`, two bites. Fable plan and
  diff read: no bypass, three lows taken ([plan §10](./remote-profile-plan.md)).
- **Decided by default:** one line in `notes/decisions.md`.
- **Next:** after the merge, measure served (plan §10): one sensor with
  `origin`/`in_zones` attributes on the test instance (`POST
  /api/states`), `states_get` as remote and local side by side, the
  audit's count. Then PR 4 (page D10, D9, close-out). Fresh session.

## 2026-12-10 — Remote profile PR 2 measured served (0.74.0-dev)

- **Measured (test instance, plan §9):** under rules without `clients`
  a remote client is refused every tool (`deny`, R4 `remote_profile`)
  while the local one is served; with `profile: remote` rules a light
  is served, the test helper toggles after an approval, a garage cover
  and a helper creation are refused `remote_profile`, and a deny
  without clients holds both profiles. Chain verification not
  performed.
- **Next:** PR 3 (D7: presence keys of a remote result, local-only
  declared equals refused; plan §4). Security path, coordinator
  implements. Fresh session.

## 2026-12-10 — Remote profile PR 2 merged (0.74.0-dev)

- **Built (#264):** D1 — a rule without clients allows/asks for the
  local profile only and denies for every client (`rules.Clients`); D2
  — R2 refused to remote by `profileFloor` (tier) and `classFloor`
  (`configure:*`, in `Decide`, for the in-force view); D8 — control of
  a `rules.Guarded` entity refused to remote, held behind the rules'
  deny. Page: "every local application", both profiles in the form.
  ADR 0023 decisions 7–9. Five guards, six bites
  ([plan §8](./remote-profile-plan.md)).
- **Fable hunt:** high (a deny without clients no longer bound remote)
  fixed test-first; medium (dead `classFloor` cases) cut.
- **Decided by default:** eight lines in `notes/decisions.md`.
- **Next:** measure served on the test instance (plan §4 PR 2): under
  the preset a remote grant is refused every tool with `deny`; with a
  `profile: remote` rule for `light`, `states_get` on a light served;
  the test helper toggles under `ask` for remote; R2 and a garage
  cover refused as `remote_profile`; a deny for every client holds the
  remote client. Then PR 3 (presence keys of a remote result). Fresh
  session.

## 2026-12-10 — Remote profile PR 1 merged and measured (0.73.0-dev)

- **Built (#262):** ADR 0023; `profileFloor` (R3, R4, raw logs,
  `LocalOnly`, a Whole list without `Rows`); presence (tracker, person,
  zone, proximity platform) refused when named, left out of lists; the
  logbook rebuilt for remote and cut after the floor; `trace_list`,
  `system_log_list`, `repairs_list_issues` local only. Fable read and
  hunt; twelve bites.
- **Measured served** (plan §7): remote gets no presence and no text;
  local control gets it. Chain verification not performed (the page's
  API re-encodes records).
- **Decided by default:** six lines in `notes/decisions.md`.
- **Next:** PR 2 (D1 remote only by naming rules, D2 R2 floor, D8
  sensitive R1 floor; plan §4), security path, coordinator implements.
  PR 3 shrinks to the presence keys of a remote result. Fresh session.

## 2026-12-10 — Remote profile slice planned

- **Planned (Fable):** ADR 0023, the remote profile closed in code and
  opened by rules that name it; four PRs, presence floor first
  ([remote-profile-plan](./remote-profile-plan.md)).
- **Owner chose:** D1 (c) remote only by rules naming it; D6 (a)
  presence outside the floored domains left to the rules. The rest by
  default (`notes/decisions.md`).
- **Next:** PR 1 (ADR 0023 + presence floor, 0.73.0-dev): first read
  the logbook row fields at `../core` `components/logbook/processor.py`
  (Fable), then implement on a branch; security path, coordinator
  implements. Fresh session.

## 2026-12-10 — Log split fix measured served (0.72.1-dev)

- **Measured (test instance, plan §5f):** a 20 KiB quoted value split
  by Docker, a split inside a multi-byte character, an unclosed quote
  and a quoted path after an apostrophe are each served in one line and
  cleaned; no secret in the result. A window starting at a record's
  second half leaves it out. The audit's `N redactions` equals the
  result's (38; was 0). Chain verified.
- **Slice done:** R0 diagnosis breadth (ADR 0022) built and measured.
- **Next:** the next slice from `CONCEPT.md` §10 (R0 to R4 built; the
  remote profile last): plan it with Fable from `CONCEPT.md` §10 and
  the open points in `notes/decisions.md`. Fresh session.

## 2026-12-10 — Log split fix (0.72.1-dev)

- **Built (plan §5e):** a line of at least 16 384 bytes is joined with
  the next before cleaning (`redact.entries`); the log tools ask
  `lines+1` and `redact.LogTail` leaves out the window's first line
  (its rest strict where it was a record head); an unclosed quote is
  replaced to the line's end, an apostrophe opens none;
  `catalog.Tool.Cleans` carries a tool's own count into the audit (R4:
  the files' counts). Bite proofs run; Fable hunt: 1 medium, 1 low
  taken, rest recorded.
- **Decided by default:** four lines in `notes/decisions.md`.
- **Next:** after merge, measure served on the test instance (the 20 KiB
  `m16.probe` record of §5d: no `TAILSECRET`; audit `N redactions`
  equals the result's); then the next slice from `CONCEPT.md` §10.
  Fresh session.

## 2026-12-10 — R0 diagnose PR 5 measured served; a leak found

- **Measured (test instance, App 0.72.0-dev, plan §5d):** both log tools
  served to a local client; the own App (`own_app`) and `self`
  refused; a remote client refused before the rules (`remote_profile`),
  `app_list` served to it as control.
- **Found:** Docker splits a log line at 16 384 raw bytes into two
  entries, the Supervisor serves them as two lines, and a quoted value
  over the split escapes the quote rule in both halves (control: the
  same value in one line is replaced). A split inside a character comes
  as U+FFFD (first line 16 386 bytes). An unclosed quote in one line
  escapes too. The audit records `0 redactions` for a tool's own
  cleaning (pre-existing, every self-cleaning tool).
- **Decided by default:** fix before the next feature slice
  (`notes/decisions.md`).
- **Next:** fix slice, test-first, security path (`internal/redact`
  `LogLines`, the gate's audit count): join a line of at least 16 384
  raw bytes with the next before cleaning; decide the unclosed quote;
  carry a tool's redaction count into the audit. Fable reads the fix.
  Then the next slice from `CONCEPT.md` §10. Fresh session.

## 2026-12-10 — R0 diagnose PR 5 (0.72.0-dev): the raw log tools

- **Built:** `supervisor_log_read` (`core|supervisor|host`) and
  `app_log_read` (one App, never the own, `self` refused by shape), both
  `diagnose`, `lines` 100/500, through `redact.LogLines` (record heads
  kept, cleaned under their logger; lines before the first record
  strict; line cut 2000 bytes after cleaning; a line the 256 KiB limit
  cut dropped). Remote floor: every tool declaring a text endpoint is
  local only. G7 with bites (plan §5c). Fable hunt: 1 high taken, lows
  taken or recorded.
- **Decided by default:** six lines in `notes/decisions.md`
  (`app_list` stays `read`).
- **Next:** after merge, measure served on the test instance (both
  tools, own App refused, remote refused) and the unverified Docker
  16 KiB line split; then the slice is done (ADR 0022 built whole). Next
  slice from `CONCEPT.md` §10 (remote profile last). Fresh session.

## 2026-12-09 — R0 diagnose PR 4 (0.71.0-dev): the two seams of D11

- **Built:** `catalog.TextREST(path).WithQuery("lines", most)`,
  `catalog.Core.Text` with `catalog.TextLimit` (256 KiB, head kept,
  `truncated`); the `/api/hassio/` floor opens for the four log paths
  only, only as text; `confined.Text` checks path, key, query, an App key
  against the decided targets (never own, never `self`, Supervisor
  `RE_SLUG` characters) and cuts to the limit again; `hacore.REST.Text`
  requires `text/plain`. G6 and five more guards, bite proofs run
  (plan §5b). Fable hunt: 0 high/medium, lows taken.
- **Decided by default:** five lines in `notes/decisions.md`.
- **Next:** PR 5 — `supervisor_log_read`, `app_log_read` on these
  seams through `redact.LogText` (ADR 0022 decisions 7–10), the remote
  floor (decision 9), G7 through the composition root
  (`provisiontest.Home.CoreText` serves text); decide `app_list`
  `read` vs `diagnose` first. Fresh slice.

## 2026-12-09 — R0 diagnose M5–M7 measured (plan §5a)

- **Measured (test instance, Core 2026.12.1, admin token, curl):** M5 —
  `/api/hassio/{core,supervisor,host}/logs?lines=N` 200 `text/plain`,
  `lines` passed on, no Supervisor upper bound (600 → 600), ANSI in
  Core/Supervisor lines, gzip on request (Go's transport decompresses:
  the byte limit counts decompressed bytes); controls: no/bad token and
  a temporary non-admin user 401 (user deleted). M6 — every App's log
  200, **the own App's too**; `self` 400. No credential in five Apps;
  fingerprints, LAN addresses, user names. M7 — host journal: host
  name, addresses, connection UUID, no MAC, no credential; Wi-Fi not
  measurable (wired VM, no owner token in the checkout).
- **Decided by default:** `host` stays in `supervisor_log_read`
  (ADR 0022 decision 8 updated, `notes/decisions.md`).
- **Not measured:** the call with ha-airlock's own credential (inferred
  from its `system-admin` group).
- **Next:** PR 4 — D11 seams (declared `lines` query key, confined text
  read with byte limit, own-App log path refused) and G6; then PR 5 —
  `supervisor_log_read`, `app_log_read` (decide `app_list` `read` vs
  `diagnose` first). Fresh slice.

## 2026-12-09 — R0 diagnose PR 3 (#251, 0.70.0-dev): history and statistics

- **Measured before (test instance, Core 2026.12.0, plan §5a):** M3 —
  unknown id `{}`; a removed entity's history is still served
  (registry `not_found`); presence state is the zone, attributes carry
  coordinates and `user_id`; 7 days of the chattiest sensor 103k
  states / 4.2 MB. M3d — `minimal_response` keeps attributes on the
  first state only. M4 — list fields (9, exact), external id readable,
  rows with every type when `types` is left out.
- **Built:** `history_read`, `statistics_list`, `statistics_read`;
  declaration `Subjects.Recorded` → gate stop `unregistered` after the
  rules, remote floor (`device_tracker`, `person`) before them, failing
  closed on unreadable arguments (`presenceFloor`). `readsOnly` admits
  the three commands. G4/G5 with bites. Fable hunt taken whole.
- **Measured after merge (served, App 0.70.0-dev, local profile):**
  sensor history runs; the removed `input_boolean.airlock_m3_removed`
  and the YAML `device_tracker.demo_paulus` are refused as
  unregistered; `person` with attributes: coordinates `[redacted]`;
  `statistics_list` filtered, 24 of 787 omitted; `statistics_read` by
  day runs; an external id refused by name. Remote not measured served
  (G5 covers it).
- **Open (remote-profile slice):** `states_get` and possibly
  `logbook_events` (unverified) carry presence to remote; `zone`
  state is a head count over time; a registered id answers with a
  removed predecessor's rows. External statistics.
- **Next:** M5–M7 (Supervisor/host/App logs through Core's view), then
  PR 4 (D11 seams, G6) and PR 5 (log tools; decide `app_list`
  `read` vs `diagnose` first). Probably a fresh slice.

## 2026-12-09 — R0 diagnose PR 2: ADR 0022

- **Written:** ADR 0022 (accepted, by default) — log text through
  `redact.LogText`; `history_read`, `statistics_list`, `statistics_read`
  with limits; remote presence floor; Supervisor/host/App logs through
  Core's view, two confined seams; built after M5–M7. CONCEPT §4/§9,
  ADR index. Fable fact note and read taken whole
  (`notes/decisions.md`).
- **Corrected from the plan:** a `SourceNone` read is decided by
  `rules.Decide` over no subject, not `rules.Unfiltered` (F24/D2);
  the confined connection checks the own App only for service calls
  today — the log path gets it with decision 11.
- **Open:** `app_list` declares `read`, ADR 0019 says `diagnose` —
  decided with PR 5; `states_get` remote floor for presence — remote
  profile slice; external statistics.
- **Next:** PR 3 — `history_read`, `statistics_list`,
  `statistics_read` (decisions 3–6, G4, G5); measure M3/M4 on the test
  instance first (unknown id, `device_tracker` attributes, 7-day size,
  statistic ids fields).

## 2026-12-09 — R0 diagnose PR 1 (#248, 0.69.1-dev): log text rebuilt

- **Measured (test instance, Core 2026.12.0):** M1 — an invalid
  `template:` entry is logged by `homeassistant.config` with its value,
  a `!secret` value too, unmarked (`secrets.yaml, line 7 … got
  'hunter2-from-secret'`); control: valid entry, empty log. M2 — the
  served `system_log_list` of 0.69.0-dev passed both; 0.69.1-dev on the
  same record keeps file, line and key path, `redactions: 2`, no value.
- **Built:** `redact.LogText` (CheckConfig's forms, traceback frames,
  strict loggers `homeassistant.config`/`.helpers.check_config`/
  `.bootstrap`/`command_line`/`shell_command`/`helpers.template`/
  `annotatedyaml*` with known forms; free text loses mappings, lists,
  quoted texts other than entity ids, `got` tails, URL user/path/query);
  `system_log_list` and `repairs_list_issues` typed, known fields only,
  `redactions`. Fable hunt taken whole. Guards with bites (served ×2,
  catalog, redact ×2). `SECURITY.md` states the limit.
- **Test instance as left:** App 0.69.1-dev; configuration and secrets
  restored, Core restarted, log clean; SSH App key `ha-airlock-measure`,
  private half in this session's scratchpad (set a new one if gone:
  `/addons/a0d7b954_ssh/options`, then restart; `sudo` for `/config`).
- **Next:** PR 2 — ADR 0022 (plan D2–D12) written by Opus from the
  plan, read by Fable; then PR 3 history/statistics (read first: how
  `states_get` treats `device_tracker`/`person`, plan §6). PR 4–5 (log
  seams, Supervisor/App logs) after M5–M7, possibly their own slice;
  before D8 read `apps.go:178` `Read` vs ADR 0019 D12 `diagnose`.

## 2026-12-09 — next slice chosen: R0 diagnosis breadth

- **State:** R4 complete with PR 6 (#246, 0.69.0-dev: `apparmor.txt`,
  helper `ha-airlock-secrets`), measured on the test instance under the
  profile; HAOS does not enforce AppArmor network rules (measured).
- **Slice (by default):** R0 breadth from `CONCEPT.md` §4 — first the
  read whether `system_log_list` passes value-quoting messages (as
  `check_config` did, M4), then history/statistics, then Supervisor,
  host and App logs, under one redaction for log text.
- **Open (carried):** allowlist AppArmor profile (complain mode after a
  release); `check_config` F6; influxdb block; F12 retention deletion;
  device spoofing; pinning Core's version.
- **Next:** Fable plan `notes/r0-diagnose-plan.md`, then build.

## 2026-12-08 — R4 PR 6 (#246, 0.69.0-dev): AppArmor, the helper

- **Built:** `apparmor.txt` (Docker's default plus the floor: no write
  below `/homeassistant` or to `/app`, no "secret" name, no `.storage/`);
  ADR 0021's search moved into `cmd/ha-airlock-secrets`
  (`/app/ha-airlock-secrets`, nested profile `secrets_scan`), run by
  `hafiles.Helper` (empty env, 30 s, one word). `hafiles.Open(dir,
  Scanner)`, `Read(ctx, p)`; nil scanner refuses. Guards with bites
  (repoguard ×3, hafiles ×3); the server tests run the built helper.
- **Measured** (§6a M6, M6b, M6c, after merge): denies hold on the bind
  mount, helper transition/confinement/timeout kill work, the server
  runs under the profile on the test instance (rating 8, file read,
  Ingress, Core). **The kernel does not enforce AppArmor network
  rules.** Not measured: exec from the helper.
- **Decided by default:** privilege separation; Docker-default parity
  instead of an allowlist; 0.69.0-dev (`notes/decisions.md`).
- **R4 is complete** (plan §4 PR 1–6).
- **Open (carried):** a least-privilege allowlist profile (complain mode
  with the real binary on the test instance, journal of the host);
  `check_config` requirement install (F6); `system_log_list` and Core's
  value-quoting messages; the influxdb block.
- **Next:** choose the next slice (`CONCEPT.md` §4 / the open points).

## 2026-12-08 — R4 PR 5 (#244, 0.68.0-dev): the page and the docs

- **Built:** `audit.Entry.Files` (op, path, shown/hidden, bytes,
  SHA-256, redactions) instead of text appended to `result`; the search
  finds a read by path or hash; the page's record detail shows
  "Configuration files" (en/de). `README.md` (status, what the App can
  reach), `SECURITY.md` (what it can read, the floor the only line until
  AppArmor), `docs/audit-log.md`, `docs/files.md`, `config.yaml`
  description. Guards with bites (gate, served, audit search).
- **Decided by default:** the structured field (`notes/decisions.md`).
- **Measured (test instance):** 0.66.0-dev recorded the read in
  `result`, no `files` (control); 0.68.0-dev records `files` for a read
  and a listing (`get:/api/v1/audit?tool=config_file_read`). The page's
  rendering itself is not measured (no admin browser session); the
  search on the instance is not a clean control (old records hold the
  path in `result`), the unit test covers it.
- **Open (carried):** `check_config` requirement install (F6);
  `system_log_list` and Core's value-quoting messages; the influxdb block.
- **Next:** PR 6 AppArmor (`apparmor.txt`, D4) after M6 — measure first
  whether a profile can deny `secrets.yaml` and `.storage/` under the
  `homeassistant_config` map while the rest stays readable.

## 2026-12-08 — R4 measured (M2–M5); PR 4 `config_check` (0.67.0-dev)

- **Measured on the test instance** (`notes/r4-files-plan.md` §6a): M2,
  M3, M5 with 0.66.0-dev; M4 directly. U7: `check_config` quotes values.
  M2's control showed `config.yaml:3-6` wrong: a rebuild at an unchanged
  version takes the store copy after a store reload (Fable, supervisor
  `apps/app.py:1443-1444`); comment and `CLAUDE.md` fixed.
- **Built:** `config_check` (R0, `diagnose`); `redact.CheckConfig`
  rebuilds each message from a recognised skeleton; the R0 connection
  admits exactly that POST (`gate.restReadsOnly`, R0 only). ADR 0020
  D10 amended. Guards with bites: G12 served, redactor table, gate
  both directions, catalog single declarer.
- **Test instance state:** rule `files-m5` (allow `files`) left in the
  rule set; `.measure/m10` token path points at this session's scratchpad
  and prints up to 6000 characters.
- **Open:** requirement install of `check_config` unmeasured (F6);
  whether Core's log lines (system_log_list) carry the same value-quoting
  messages — unread, a candidate for the same redactor; the influxdb
  block raised no message (unread why).
- **Next:** PR 5 page/docs (`README`/`SECURITY.md` on what the App reads,
  the audit view of a file read); PR 6 AppArmor after M6.

## 2026-12-08 — R4 PR 2 (#242, 0.66.0-dev): the frame and both file tools

- **Built:** `homeassistant_config:ro`; `internal/hafiles` (sole opener,
  floor, links, hard links, 256 KiB, UTF-8, the `secrets.yaml` scan);
  endpoint kind `File` (R4 only); `Tool.ReadFiles` over `catalog.Files`
  (no Core); gate R4 ⇔ class `files`, local floor, not announced,
  redaction in the handle, audit hash; `redact.YAML`; class `files` in
  the rule editor; `config_file_list`, `config_file_read`; `docs/files.md`.
  Plan's PR 2 and 3 merged into one (by default).
- **U3 read (Fable):** `secrets.yaml` can `!include` any file →
  ADR 0021: no read while any `secrets.yaml` holds a tag (also escaped,
  `%TAG`) or is a link/no regular file; names *containing* `secret`.
- **Fable review taken whole** (1 high: symlinked `secrets.yaml`;
  medium: comments ending a block, multi-line values). Every guard has a
  bite proof (G1–G11, the served confinement test now drives R4).
- **Not measured:** M2 (map after the bump), M3/M5 with the built App on
  the test instance; owner's instance not touched.
- **Next:** measure M2/M3/M5 on the test instance after #242 merges
  (install 0.66.0-dev, a rule for `files`, read through `.measure/m10`);
  then PR 4 `config_check` (0.67.0-dev, M4); PR 5 page/docs
  (`CLAUDE.md`, README/SECURITY on what the App reads); PR 6 AppArmor
  after M6.

## 2026-12-08 — R4 planned, ADR 0020 (PR 1, #241); M1 measured

- **Plan:** `notes/r4-files-plan.md` (Fable). Owner chose D1 (a): R4 is
  reads of YAML through `homeassistant_config:ro` plus `config_check`;
  no file is written; and D2: the file floor (`secrets*`, `.storage/`
  whole, dot components, code and served folders). D3–D13 by default.
  ADR 0020 written by Opus, read by Fable (six findings taken).
- **M1** (plan §6a): `:ro` holds (control: `/data` writable); the
  process is root and can read `secrets.yaml` and `.storage/auth`, so
  the code floor is the only line until AppArmor (D4, M6). Copies such
  as `secrets.yaml.pre-m11` exist: the floor refuses every basename
  starting with `secrets` (by default).
- **How to measure the mount:** a temporary App on an orphan branch
  `measure/<name>` of this repo, added to the test instance's store as
  `https://github.com/SukramJ/ha-airlock#measure/<name>` via
  `.measure/ws supervisor/api` (`/store/repositories`, install, start,
  logs over `/api/hassio/addons/<slug>/logs`), then uninstalled, the
  repository deleted (`/store/repositories/<hash>`) and the branch
  removed. Using the Samba credentials was refused by auto mode.
- **Open:** U3 `annotatedyaml` (secrets lookup, tags) before PR 2; M2
  (map after a version bump), M3 (`os.Root` and links), M6 (AppArmor).
- **Next:** PR 2 (0.66.0-dev): the frame (map, `internal/hafiles`,
  endpoint kind `File`, R4 in the gate, class `files`, `redact.YAML`).
  Security paths: implemented in the coordinating session.

## 2026-12-08 — ADR 0019 PR 6 (#239) merged: the page — ADR 0019 done

- **PR 6 (#239, 0.65.0-dev):** `approval.Entity.App`, set in
  `gate.appNames`; `api/v1/approvals` lists an App with `kind: "app"`,
  no state, and reads no states for it; the page labels it "App" with
  no state line (was "not known"). `common.label.app` en/de;
  `docs/approving-actions.md`, `docs/system-actions.md`. The class
  labels `system:app`/`system:update` and the docs of the App actions
  and `update_install` were already in PR 4/5; `CLAUDE.md` state needed
  no change.
- **Guards with bites:** `TestAWaitingAppIsListedAsAnAppWithoutAState`
  (panel), `TestServedAppActionsWaitForTheOwnerAndSendTheSlugAlone`
  extended (composition root).
- **Decided by default:** no running state for an App on the page
  (`notes/decisions.md`).
- **Not measured:** the page on the test instance (0.65.0-dev not
  installed there; no admin browser session). The served test covers
  the list.
- **Open (carried):** F12's retention deletion unmeasured; device
  spoofing by another integration unverified; pinning Core's version.
- **Next:** R4 (no ADR yet): plan with Fable first.

## 2026-12-08 — ADR 0019 PR 5 (#237) merged: update_install; M2, M3, M5

- **PR 5 (#237, 0.64.0-dev):** `update_install` (`internal/catalog/updates.go`):
  R3, `system:update`, `SourceNamed` over `TargetEntity`; the gate reads
  the entity as fact `catalog.Update` (`gate/facts.go` `readUpdate`:
  registry entry, device model and hassio identifier, state) and binds
  the approval to it; `Act` refuses non-hassio, Supervisor, OS, state
  not `on`, in progress, no BACKUP, a version of no safe shape. Sent:
  `{backup: true}`, no version. Facts redacted in the audit record.
  Phrase forms `UpdateApp`, `UpdateCore` (From/To). Stand-in: update
  states carry `supported_features`, `config/entity_registry/get`.
- **Measured (plan §6d):** M2 (App install carries on after the socket
  closes, ~15 s), M3 (Core closes the socket 1000 after ~55 s: unknown;
  backup partial = Core+DB+ssl), M5 (own App refused `own_app`).
  **Mishap:** the OS entity (latest older than installed, state off) was
  installed by a direct call meant as a control; undone by boot slot B.
- **Fable read:** medium taken as wording (the Supervisor installs its
  own latest; approval says "X as Home Assistant last read it").
  Open: pinning Core's version (SPECIFIC_VERSION), would change D9.
- **Open:** F12's retention deletion unmeasured (next ha-airlock update
  on the test instance with `backup: true` deletes the first update
  backup); device spoofing by another integration unverified.
- **Next:** PR 6 (0.65.0-dev): the page — an App in the approval shows
  "state unknown" (`internal/panel/approvals.go`), i18n, `docs`,
  `CLAUDE.md` state; then R4.

## 2026-12-07 — ADR 0019 PR 4 (#235) merged: App actions; M4 measured

- **PR 4 (#235, 0.63.0-dev):** `app_start`, `app_stop`, `app_restart`
  (`internal/catalog/app_actions.go`): R3, `system:app`, `SourceNamed`
  over `TargetApp`; `self` refused by shape; data exactly `{app: slug}`;
  a refusal passes Core's error code only. Approval names the App by
  the device registry (`gate.appNames`). Rule editor label of
  `system:app` (en/de). Served guards: confinement (`atSystem` with a
  Hassio stand-in), unknown outcome (device list canned), and
  `TestServedAppActions*` in `cmd/ha-airlock/apps_test.go`.
- **Fable read:** medium taken — the Supervisor's options-refusal text
  reaches Core's log and `system_log_list`; `redact` key pattern now
  matches `mqtt_password`, `wpa_psk`, `network_key`. Unverified:
  voluptuous at the Supervisor's pin; aiohasupervisor's message passing.
- **M4 measured** (plan §6c): directly and through the App; controls
  hold (own App, `self`, unknown slug, denial).
- **Open for PR 6 (page):** an App in the approval shows "state unknown"
  (`internal/panel/approvals.go` reads entity states); `docs/system-actions.md`
  already describes the App actions.
- **Next:** PR 5 (0.64.0-dev): `update_install` (Apps, Core), D7, D9,
  D10; M2, M3, M5 first where they decide the shape (U2, U3, U5).

## 2026-12-07 — ADR 0019 PR 3 (#233) merged: the reads; M6 measured

- **M6** (plan §6b): 0.60.0-dev stopped Samba through `switch.samba_share`
  (control); 0.61.0-dev refused the same call as `hassio_entity`, Samba
  stayed started. Switch disabled again, rules restored.
- **PR 3 (#233, 0.62.0-dev):** `app_list`, `update_list`,
  `update_release_notes`, class `read` (not `diagnose` as D12 said:
  `diagnose` is about no subject here). Gate filter decides an App by
  slug: never the own App, no App while the slug is unknown, an App only
  under `rules.Unfiltered` (its item names entities on its device; Fable's
  medium). `update/release_notes` in `readsOnly`; release notes are a
  one-item list with `missing`. `provisiontest.Hassio` stand-in. The
  served confinement guard drives R0 in its own server (`atRead`): R0+R1
  outgrew 60 calls/min. Decisions in `notes/decisions.md`.
- **Measured on the test instance (0.62.0-dev):** all three reads answer
  real data; own App absent from `app_list`; Samba's changelog returned;
  `update.nowhere` missing. Found `"missing": null` when nothing is
  missing (gate `join`, also `states_get`): fixed in 0.62.1-dev
  (`fix/absent-list-empty`).
- **Unverified:** whether a hidden entity's release-notes read is told
  by its timing (Fable).
- **Next:** PR 4 (0.63.0-dev): `app_start`, `app_stop`, `app_restart`
  (R3, `system:app`, `ShapeApp`), stand-in services, M4 on the test
  instance (Samba as the test App). The approval/page must name an App by
  its registry name (today `names()` reads states only).

## 2026-12-07 — ADR 0019 PR 2 (#231) merged: the frame

- **PR 2 (#231, 0.61.0-dev):** `rules.TargetApp` (slug; `resolve.Registries.App`
  by identifier `("hassio", slug)` and model "Home Assistant App"),
  `system:app`/`system:update`; own App (slug or `self`, any case) stopped
  in `gate.Decide` for every class before placement, and in
  `confined.Call` (`forApp`, own slug passed to `confine` at every site);
  `catalog.systemServices` a table of shapes (`ShapeBare`, `ShapeApp`,
  `ShapeInstall`), R3 only, shape chosen case-insensitively;
  `hassio/update/` on `neverCommands`; `update.install|skip|clear_skipped`
  on `content.NeverService` (departs from plan D4 "unchanged", logged);
  D11 stop `hassio_entity` (after `own_app`), also in configuration that
  acts; i18n `stop.hassio_entity`; `docs/rules.md`,
  `docs/approving-actions.md`.
- **Guards with bites:** G1, G2 (whole table), G3 (catalog/content), G4,
  G5, `TestAnAppToolThatSendsAnotherSlugIsRefused` (gate,
  `apps_test.go`), G6, G7 (`confine_test.go`), G10 served
  `TestNoAppsSwitchIsControlledWhateverTheRules` + scene case.
- **Fable read:** no bypass; lows taken; unverified: a slug with a
  trailing newline passes Core's pattern (moot: the decided slug must
  equal a registry identifier).
- **Not done:** M6 (plan §6: enabled App switch, `switch.turn_off`
  stopped as `hassio_entity` on the test instance, App 0.61.0-dev;
  control: 0.60.0-dev stopped the App) — needs the App updated there
  first (store reload, see memory gotchas).
- **Next:** M6, then PR 3 (0.62.0-dev): `app_list`, `update_list`,
  `update_release_notes`, `provisiontest` hassio stand-in, G12. The
  approval/page must name an App by its registry name (today
  `names()` reads states only): PR 4/PR 6.

## 2026-12-07 — ADR 0019 merged (#229), M1 measured

- **ADR 0019** (`docs/adr/0019-…`), plan with fact note F1–F21, decisions
  D1–D13, guards G1–G12, measurements M1–M6
  (`notes/adr0019-apps-updates-plan.md`); `CONCEPT.md` §4 rows R3 and
  Never. Owner chose D2 (configure not built), D3 (stdin as code
  execution, `hassio/update/` on `neverCommands`), D8 (third-party Apps
  may be updated, approval names repository and versions); the rest by
  default. Fable read the ADR: nine corrections taken (plan §8).
- **D11 tightens existing behaviour:** class Control on a `hassio`
  entity is stopped in `gate.Decide` (today an enabled App switch stops
  an App at R1).
- **Measured:** M1 (plan §6a): App devices carry identifier
  `("hassio", slug)` and model "Home Assistant App"; the entity registry
  carries `unique_id`; mqtt/demo update entities carry neither (control).
- **Not on this machine:** `../../GitHub-Ext/ha-mcp/` (U1, the ha-mcp
  comparison is unverified).
- **Next:** PR 2 (0.61.0-dev), the frame, security paths, built in the
  coordinating session: `TargetApp` (identifier and model, D5), own-App
  and `self` stop in `gate.Decide` and `confined.Call` (D6), classes
  `system:app`/`system:update`, `systemServices` as a table of shapes
  (D4), `hassio/update/` floor (D3), the hassio Control stop (D11);
  guards G1–G7, G10 with bites; M6 after. Then PR 3 reads, PR 4 App
  actions, M2/M3, PR 5 `update_install`, PR 6 page.

## 2026-12-07 — ADR 0018 PR 5 (#227) merged: the page; M6 measured — ADR 0018 done

- **PR 5 (#227, 0.60.0-dev):** rule editor offers `system:backup` /
  `system:restart` (from the served catalogue, `classes[].whole`, a note
  where the subject is not all); `api/v1/approvals` `system` flag, the
  page's warning "cannot be undone"; en/de; `docs/system-actions.md`.
  Guards with bites: `TestTheRuleEditorOffersEverySystemActionAsAWhole`
  (cmd), `TestAWaitingSystemActionIsMarkedAsOne` (panel), backup marked
  and deletion not (cmd). No Fable read: display only, no security path.
- **Measured:** M6 (plan §6e) passes headless in de and en, 0 errors.
- **Next:** ADR 0019 (App start/stop/configure, updates; refuses the own
  slug and `self`, decision D8): a Fable plan first, fresh session.

## 2026-12-07 — ADR 0018 PR 4 (#225) merged: core_restart; M4, M5 measured

- **PR 4 (#225, 0.59.0-dev):** `core_restart` (R3, `system:restart`,
  `homeassistant.restart` bare, phrase form `RestartCore`); a lost
  answer is `outcome_unknown` through `handlerError`; Core's refusal
  passes on the error code only (its text quotes the invalid option's
  value). Guards G8 `TestARestartWhoseAnswerIsLostIsUnknown` (control:
  the refusal), `TestARefusedRestartCarriesNotCoresText`, deny without
  ask; all with bites. The served confinement guard drives R3 in its own
  stage `atSystem` (60 calls/min per client) and sneaks
  `homeassistant.stop` for the restarting tool.
- **Fable read:** no bypass; low-medium (refusal text) and lows taken;
  unverified: a Supervisor-client timeout in Core while the restart goes
  on (`notes/decisions.md`, rows "ADR 0018 PR 4").
- **Measured:** M4 (plan §6c) and M5 (§6d) pass on the test instance
  (App 0.59.0-dev). `audit verify` there not performed.
- **Driver:** `.measure/m10` gains `callask:<approve|deny> <tool> <json>`
  and `PROFILE=remote` for `auth`; token in this session's scratchpad.
- **Next:** PR 5 (0.60.0-dev): the page (approval wording, "cannot be
  undone", `classesOffered` offers `system:backup`/`system:restart`,
  labels), `docs/system-actions.md`, i18n; then M6 headless.

## 2026-12-07 — ADR 0018 PR 3 (#223) merged: backup_list, backup_create

- **PR 3 (#223, 0.58.0-dev):** `backup_create` (R3, `system:backup`,
  `backup/generate_with_automatic_settings` without parameters, phrase
  form `StartBackup` naming retention and "reported when it starts");
  `backup_list` (R0 `diagnose`, `backup/info` through a typed allow-list,
  `agents_with_errors` ids only); `backup/info` in `readsOnly`;
  `provisiontest.Backup` stand-in. Guards G7, G9 + refusal-is-error,
  deny without ask, list on the read connection: all with bites. The
  cross-cutting tests (`TestServedToolsSendHomeAssistantOnlyWhatTheyDeclare`,
  `TestEveryWritingToolRecordsALostAnswerAsUnknown`) now drive R3 too.
- **Fable read:** no bypass. Medium (a Core error may come while a
  backup runs, Supervisor timeout, unpinned: unverified) and lows
  documented in `notes/decisions.md`, rows "ADR 0018 PR 3".
- **Not measured:** M4 on the test instance (App still 0.56.4-dev there;
  update to 0.58.0-dev first, `system:` rules only via the API, the page
  offers no `system:` class until PR 5).
- **Next:** M4, then PR 4 (`core_restart`, G8, read `internal/halt`
  first), PR 5 (page, `docs/system-actions.md`, i18n).

## 2026-12-07 — ADR 0018 PR 0 (#220) and PR 2 (#221) merged

- **PR 0 (#220, 0.56.4-dev):** `supervisor.API` (URL, token, socket from
  `SUPERVISOR_SOCKET`); probe, provision, serve over the socket, no token
  there; `hacore.DialVia`. Measured on the test instance (plan §6b):
  `way=socket`, slug and Core address read over it. Unverified there:
  the proxy WebSocket over the socket (stand-in only).
- **PR 2 (#221, 0.57.0-dev):** `system:<kind>` class (ask/deny, subject
  `all` only); `alwaysApproved` (R2, R3); remote profile refused R3
  before the rules (`remote_profile`); Never floor + `supervisor/`,
  backup key/delete/restore/can_decrypt, `backup/generate` exact, REST
  `/api/hassio/`, `/api/backup/`; `Endpoint.ValidFor(tier)` admits
  `homeassistant.restart` to R3 only, sent bare (`confine.bare`); the
  gate runs R0–R3 only, `system:` only on R3. Guards G1–G6 + confined
  restart, all with bites. Fable read: no high/medium; lows taken.
- **Decided by default:** seven rows "ADR 0018 PR 0/2" in
  `notes/decisions.md`.
- **Open for PR 5:** `internal/panel/api.go` `classesOffered` offers no
  `system:` class (fails closed); labels for the classes on the page.
- **Test instance:** App 0.56.4-dev (update to 0.57.0-dev with PR 3);
  logs via `/api/hassio/addons/816cd011_ha_airlock/logs` and the admin
  token.
- **Next:** PR 3 (`backup_list` R0 diagnose with a field allow-list,
  G9; `backup_create` R3 `system:backup`, G7; `provisiontest` backup
  stand-in; approval sentence names retention and "started"; busy and
  no-agent as error results), then PR 4 (`core_restart`, G8, read
  `internal/halt` first), PR 5 (page, docs, i18n).

## 2026-12-07 — ADR 0018 merged (#218): R3 frame, measurements M0–M3

- **Merged:** ADR 0018 (`docs/adr/0018-…`), plan with fact note and
  §6a measurements (`notes/adr0018-system-actions-plan.md`), `CONCEPT.md`
  §4 Never row, §9 role note. Fable read the ADR: seven corrections
  taken (citations; `hassio/` dropped from the Never floor, owner chose).
- **Measured** (plan §6a): `backup/config/info` returns the password in
  clear; retention removes older automatic backups (control: off removes
  none); busy and empty-agent refusals; `homeassistant.restart` closes
  the WebSocket without an answer (→ `outcome_unknown`), refused over an
  invalid configuration. Socket in the App container not measured.
- **Decided:** D1, D2 (narrowed) owner; D3–D9 and the M3 row by default
  (`notes/decisions.md`).
- **Test instance:** unchanged config and backups (test backups
  deleted); SSH App key `ha-airlock-measure` renewed, private half in
  this session's scratchpad (`measure_key`, gone after a reboot); admin
  WS helper `.measure/ws` (build to the scratchpad).
- **Next:** PR 0 (Supervisor socket, 0.56.4-dev: read first whether
  `internal/hacore` can dial a Unix socket; the proxy wants one auth
  frame, content ignored), then PR 2 (frame: `system:` class with
  ask/deny only, R3 always approved at `gate.go:357` and
  `whatif.go:75`, the first profile floor, `neverCommands` + an exact
  list for `backup/generate`, the catalogue's service floor split from
  `content.NeverService`), guards G1–G6/G10 with bites. Security paths:
  built in the coordinating session, not by an agent.

## 2026-12-06 — ADR 0017 follow-up: undo fix merged (#216), M5–M7, M14, M15 measured

- **PR A (#216, 0.56.2-dev, merged):** the journal keeps what each undo
  left (`changes.Undo.Left`, read back in `sendUndo`); `undoPlan`
  accepts a state ha-airlock's own undo of a later change left
  (`undoneSince`, transitive, only while no later change of the object
  stands — Fable's medium). Guards G1–G6 plus a standing-no-op case,
  each with its bite; the empty-`Left` skip has no bite (defence, in
  `notes/decisions.md`). ADR 0017 decisions 1/11 corrected to the pin.
- **Measured** (`notes/adr0017-dashboards-plan.md` §10): M5 (all inert
  except the control icon, whose **hold and double tap act as one and
  two taps** — contrary to the ADR's words), M6 (three user ids), M7
  (non-admin reads a `require_admin` config, save `unauthorized`), M7b
  (listed, not in the sidebar, URL sends to `/home/overview`), M14 (fix
  on 0.56.2-dev; control 409 on 0.56.1-dev; F3 old entry still 409),
  M15 (no config renders one heading card, no entity). M7b's admin
  control and M15 as admin not run: no admin password for the login
  page.
- **PR B (docs/adr0017-measured, 0.56.3-dev):** ADR 0017 *Measured*,
  decision 4 and Consequences; docs page; the approval note names hold
  and double tap.
- **Test instance as left:** App 0.56.2-dev (0.56.3-dev after PR B:
  reload the store, update, check `network` 8443); rules as before
  (hash `c4cf9cb8…`); the measurement objects removed; the earlier
  dashboards (`airlock-m10`, `-m11c`, `-m12d`, `-m12e`, `-m13e`,
  `airlock-yaml`) and the M4 lines in `configuration.yaml` stay.
  Drivers (untracked): `.measure/m10` (token file in this session's
  scratchpad), `.measure/ws`, `.measure/viewer` (login flow as a
  non-admin). Headless scripts in this session's scratchpad (`pw/m5.mjs`;
  gone after a reboot; playwright-core 1.58.2 with the cached
  `chromium_headless_shell-1255`).
- **Open:** nothing from ADR 0017. Unverified stays: Core's permission
  check on a card's service call; a later frontend.
- **Next:** a fresh session; Fable plans the next slice (an ADR beyond
  R2, or what the owner names).

## 2026-12-06 — ADR 0017 finished: PR 4 merged (#213), M2–M4, M10–M13 measured

- **Measured** on the test instance (plan §9): M10 (six tools under ask,
  deny, no rule, domain-only rule; every call recorded), M11 (custom
  card and YAML dashboard with a `!secret` canary: withheld / refused,
  canary in no result and no record), M12 (binding to the state before;
  undo of all four tools; refused after an outside edit and over a new
  panel), M2–M4 (YAML dashboard: not addressable by id, save "Not
  supported", `!secret` resolved for the admin). M13 on 0.56.0-dev,
  headless (de): the undo note "lässt … ohne Ansichten zurück" with the
  title; a dashboard with a control flagged "nicht mehr erlaubt … bei
  config.views[0].cards[0].control" after the control rule went
  (control: "erlaubt" before); undo from the card deleted it; 0 console
  errors. Control for the note: on 0.55.0-dev the confirmation said
  "stellt … wieder her: Dashboard airlock-m13e".
- **PR 4 (#213, 0.56.0-dev):** dashboards named by title; `undo_empties`
  (`catalog.UndoEmpties`) on changes and written items, worded in the
  undo's confirmation; fix found by M11: the withheld `dashboard_get`
  records the real reason and place; Fable's lows taken.
- **Fix PR (0.56.1-dev):** the "what acts" card's note and two docs pages
  name dashboards (found by M13).
- **Open (medium, from PR 3, Fable):** after an emptying undo of a save,
  an earlier `dashboard_update` over a dashboard without views cannot be
  undone (held `null` vs `{"views":[]}`, `internal/gate/undocheck.go:203-207`).
  Fail closed. Plan §9, last paragraph. Also still open from plan §5:
  M5–M7 (non-admin viewer taps, the viewer's user in the context,
  `require_admin` read) — need a second Home Assistant user.
- **Test instance as left:** App 0.56.x-dev, port 8443 published (the
  update had reset `network` to null: publish again via
  `/addons/<slug>/options` `{"network":{"8443/tcp":8443}}`), rules
  read + control on the test helper + `configure:dashboard ask`;
  dashboards `airlock-m10`, `-m11c`, `-m12d`, `-m12e`, `-m13e`,
  `airlock-yaml`; M4 lines in `configuration.yaml`/`secrets.yaml`
  (backups `*.pre-m11`); SSH App key `ha-airlock-measure`, private half
  in this session's scratchpad (gone after a reboot: set a new one).
  Headless script: `<scratchpad>/pw/page.mjs` (playwright-core 1.58.2,
  `chromium_headless_shell-1255/chrome-headless-shell-linux64`).
- **Next:** a fresh session; Fable plans the next slice (the open medium
  above, M5–M7, or what the owner names).

## 2026-12-06 — ADR 0017 PR 3 built (dashboard tools, 0.55.0-dev)

- **Built** on `feature/adr0017-dashboard-tools`: six tools
  (`internal/catalog/dashboards.go`), one recorded state
  `{dashboard, config}` for all four writes (`content.DashboardState`),
  read in client form checked by `content.DashboardView` (gate
  `viewCheck`), `checksBefore` (D3) in the gate, `lovelace/config` in
  `readsOnly`, `TargetDashboard` in `target`/`subjects`, phrase notes
  `DashboardWrite`/`DashboardDelete`, the lovelace stand-in
  (`provisiontest/lovelace.go`), and the gate half of D9 (`written.go`,
  `forget.go`) moved in from PR 4. Decisions: `notes/decisions.md`
  (seven rows "ADR 0017 PR 3").
- **Guards** G4–G12 in `cmd/ha-airlock/dashboards_test.go`,
  `internal/catalog/dashboards_test.go`, the written case and the loops of
  `confine_test.go`/`unknown_test.go`; each bite proven red and restored
  (script in the session scratchpad, not kept). G5 needed the YAML
  fixture to carry an id; G12's two-write bite is in `internal/catalog`.
- **Next:** M10–M12 on the test instance once 0.55.0-dev is there
  (plan §5); then PR 4 = the page only (web, i18n, the absent-before
  note on undo), 0.56.0-dev.

## 2026-12-06 — ADR 0017 (dashboards) written; PR 2 of 4 open

- **Slice:** dashboards in R2, `notes/adr0017-dashboards-plan.md` (Fable),
  cut into four PRs (§3). Decisions in `notes/decisions.md`; the owner
  decided D4b (the Never row names dashboard resources), the rest by
  default.
- **PR 1 merged (#210):** ADR 0017, `CONCEPT.md` §4, fact notes
  (`adr0017-dashboards-fact-note.md`, `adr0017-card-entries-fact-note.md`),
  the plan. Fable read the ADR: nine corrections taken.
- **PR 2 open (#211, auto-merge):** `content.DashboardConfig` /
  `content.Dashboard` (the table composes and checks; a stored form is
  read only when it equals the composed one), `lovelace/resources` on
  `neverCommands`, `rules.TargetDashboard` + `resolve.Dashboard`. Guards
  G1, G2, G3 (G3 now in `internal/content`) with bite proofs.
- **Measured (plan §8):** the dashboard id is `slugify(url_path)`, not
  the `url_path` (`airlock-m9` → `airlock_m9`): the journal key is the
  `url_path`, update/delete take the id from the list in the same call.
  No concurrency check on save; `lovelace_updated` = `{url_path}`,
  `context.user_id` null. The test instance lists no `lovelace`
  dashboard. Test instance on 0.54.0-dev, started clean.
- **Next: PR 3** (plan §3 row 3, guards G4–G12 of §4): the six tools in
  `internal/catalog/dashboards.go` (compose through
  `content.DashboardConfig`), `KindDashboard.Acts()` true, the gate's
  `contentCheck`/`actingOf` case and target resolution for
  `TargetDashboard` (`gate.go` `target`, `filter.go` `subjects`: both
  fail closed today), journal and undo (D8, absent before →
  `{"views": []}`), `hacoretest` lovelace stand-in, phrase nouns,
  `docs/tools.md` regenerated, CHANGELOG (Added + Security: the floor),
  `CLAUDE.md` state paragraph, `config.yaml` 0.55.0-dev. Then M10–M12
  on the test instance; M1, M2, M4–M7 (YAML dashboard, secrets canary,
  non-admin viewer, headless taps) still open, plan §5.
- **Then PR 4:** the page (D9), 0.56.0-dev.
- **Tooling:** `make ci` needs `$(go env GOPATH)/bin` on `PATH`
  (gofumpt, golangci-lint). Lovelace measurement script: aiohttp over
  the admin token (python3 has aiohttp, not websockets).

## 2026-12-06 — ADR 0016 built (unknown outcome, 0.54.0-dev)

- Built per `notes/unknown-outcome-plan.md` with M1/M2, one PR, three
  commits: the rule "the recommendation is the default" (`CLAUDE.md`,
  `notes/decisions.md`), ADR 0016, the code.
- Seam: `confined.answered` marks a write sent and unanswered; `unknown`
  in the gate; `catalog.NotWritten` narrows; R1 `handlerError`, R2 via
  `g.unconfirmed`, undo/take-back via `unansweredError`, `readBack`
  records `unknown:` for a lost creation. hacore: `ctxErr` names the
  cause, REST `ErrNotSent` before `WroteHeaders`. M1: read-back on
  detached contexts. M2: `unconfirmLeftOpen` over `audit.ClosedUnknown`.
- Guards by `guard` (three agents), each bite reported red and restored;
  the coordinator re-ran the readBack bite. G3 runs all 69 tools above
  R0 through a test relay that withholds answers.
- Defect found by the M2 guard and by Fable: `audit.Open` did not seed
  `pairs.unknown` from the summary; fixed (`audit.go:243`).
- Decided by default: see `notes/decisions.md` (M1 keeps the fail-closed
  take-back, M2 idempotent over every closed intent, WroteHeaders, undo
  of a lost write that did not land writes Before over itself).
- **Not measured on the test instance:** no call is known that loses its
  answer after send (ADR 0016, Unverified).
- **Open (lows, not taken):** an undeclared request after a lost write
  stays failed; Fable's unverified: a helper update answered with an
  error after the store; NotWritten when the list is read before Core
  processed the create.

## 2026-12-06 — next slice chosen (owner's wizard)

- **Slice:** close ADR 0015. (1) A `hunt` over the R2 tail at the cut
  (take-back after a cut write, plan §1.2, not guarded); (2) its own ADR
  for an `unknown:` vocabulary of cut and timed-out writes
  (`notes/tool-call-cut-plan.md` §5 D-A option 2): today such a write is
  recorded `error: …` although its outcome is not known.
- **Folded in, own PR:** the race flake `forget_test.go:384`; a cross
  `go vet` that compiles `internal/audit/lock_other.go` in `make ci` and
  `.github/workflows/ci.yml`.
- **Planned:** `notes/unknown-outcome-plan.md` (Fable plan + hunt §8);
  owner's decisions §9, all as recommended, M1/M2 of the hunt folded in.
- **Built here, own PR:** the flake fix (the test waits for the server's
  "undo: the request went away" before freeing the turn; mechanism
  proved by delaying only `turn`'s ctx.Done: old test 6/6 red at :384,
  new 6/6 green) and `make vet` for windows and solaris (bite: an
  undefined name in `lock_other.go` red in both).
- **Next:** build ADR 0016 per the plan in a fresh Opus session: write
  the ADR first (Fable reads it against the plan), then gate/hacore in
  the coordinating session, `guard` for G1–G9 and the guards of M1/M2.

## 2026-12-06 — tool-call cut built (ADR 0015, 0.53.0-dev)

- Built per `notes/tool-call-cut-plan.md` (owner's decisions §9):
  `app.requests`/`app.cut` in `newApp`; `mcpserver.New(stop, g, tools,
  version)`, nil stop refused; `callGate` merges the stop
  (`context.AfterFunc`, cause `mcpserver.ErrStopped`); `shutdown` calls
  `a.cut()` after `Close`; `serve` opens every listener before serving
  any. The public listener's build moved to `(*app).publicHandler`
  (funlen); `//nolint:contextcheck` on the detached stop context, with
  its reason.
- Guards by `guard`, bite proofs reported for each (G7 honours red on
  the `AfterFunc` line and on `a.cut()`; G8 red on `AfterFunc`; G9 on
  the nil check; G10 on serving inside the listen loop and on the
  dropped close). The coordinator re-ran the `AfterFunc` bite on G7: red
  with "outlived the cut", green restored. G8 replaces the
  `switch_turn_on` handler: `provisiontest.Home` gives a test no hold on
  `call_service`.
- Fable read the diff and ADR 0015: no high/medium; lows taken
  (citations, the `not announced` ending of a cut before the intent,
  `AfterFunc`'s own goroutine, close-then-cut only when the first grace
  runs out).
- **Not measured on the test instance:** needs a call that runs longer
  than the first grace (plan §6); none known.
- **Open:** `forget_test.go:384` flake under race; the `unknown:`
  vocabulary for cut and timed-out writes (D-A option 2, own ADR); the
  R2 tail at the cut (hunt candidate).

## 2026-12-06 — 0.52.0-dev measured; tool-call cut planned

- **Measured on the test instance** (`notes/data-dir-lock-plan.md` §9):
  control on 0.51.0-dev starts released after the flag is deleted and
  leaves the leftovers; 0.52.0-dev starts engaged from the last
  `kill_switch` record and removes every `<prefix><digits>` leftover,
  keeps `.rules-abc`; released and restarted it stays released. Chain
  ok, 9 records.
- **The test instance as it is left:** App 0.52.0-dev, kill switch
  released, rules `d7dde984…`, no planted file. The SSH App
  `a0d7b954_ssh` has a new key `ha-airlock-measure`, private half in the
  session scratchpad (`measure_key`); if gone, set a new one through
  `/addons/a0d7b954_ssh/options`. The App's `/data` is
  `/data/apps/data/816cd011_ha_airlock` inside `hassio_supervisor`
  (the App's image has no shell).
- **Planned:** `notes/tool-call-cut-plan.md` (Fable), owner's decisions
  §9: gate unchanged (a cut write ends `error: …` inside the grace,
  `outcome_unknown` at the next start otherwise), the `Listen` low folded
  in, ADR 0015, `0.53.0-dev`.
- **Next:** build per the plan in a fresh Opus session; `cmd/ha-airlock`
  and `internal/mcpserver` in the coordinating session, `guard` may build
  G7–G10 from §3. Flake candidate still open: `forget_test.go:384` under
  race.

## 2026-12-05 — one writer per audit log built (#201, 0.51.0-dev) and measured

- ADR 0013 written from `notes/audit-lock-plan.md` §6.1; Fable read it
  against the plan (nine corrections, all taken: citations
  `audit.go:177-178`/`:226`, step-5 plan `:296-298`, flock(2) semantics
  stated not measured, D6's "provision does not close" kept, three
  limits of §8 added).
- Built per the plan: `audit.Open` opens once (`O_RDWR|O_APPEND|O_CREATE`),
  `flock(LOCK_EX|LOCK_NB)` on that descriptor (`openLocked`), verifies
  through it; `ErrInUse`; `lock_unix.go` (`unix && !solaris && !aix`) /
  `lock_other.go` (`ErrUnsupported`); `serve` and `provision` word the
  refusal, exit 1. Test seam `WithLock` in `export_test.go` only.
- **Measured:** G4 red on the old code first (`line 5: sequence number is
  4`, the defect of plan §0.4 reproduced). Bite proofs: Flock call →
  G1, G2, G4, G5 red; lock-error return → G3 red; the `ErrInUse`
  branches → the wording assertions of G4/G5 red; the close after a
  failed verify → the second reopen in the torn-write test red.
- **Finding during the build:** G2 forks the test binary; between fork and
  exec the child holds copies of every descriptor, the other tests'
  locks with them, and a parallel close-then-reopen flaked with
  `ErrInUse`. G2 is not parallel (comment says why). Production forks
  nothing (no `os/exec`; Fable confirmed, also `ForkLock` is not taken by
  open/close).
- Fable's diff read: no finding on the lock; four lows fixed in #201
  (solaris/aix did not compile; wording branches had no bite; the close
  after a failed verify unguarded; provision's message named a server
  when the holder may be another `provision`).
- **Measured on the test instance** (admin token, `.measure/ws`, `m10`):
  control 0.50.0-dev `started`, 5 records verified. `/store/reload`,
  update (40 s) → 0.51.0-dev `started`, page answers, 5/5 verified: the
  real `/data` takes `flock` (D4 would have refused the start). Three
  `/addons/<slug>/restart` and one stop/start: each `started`, each start
  `listening` in the App log, no `ErrInUse`, no record added by a clean
  stop (5 throughout). Kill switch engaged/released: seq 6, 7, 7/7
  verified; `announcements=hide` 6 rows. The page itself was read
  through its API, not headless.
- **Not performable** there (plan §5): a second writer, a SIGKILL, the
  filesystem type, `audit verify` in the container.
- **Open:** `lock_other.go` is compiled by no CI job (a cross `go vet` in
  `make ci` and the workflow would cover it; a pipeline change, owner's
  call). The owner's instance: App update is the owner's step; read state
  and page there once (plan §5, last paragraph). Further candidates: a
  lock on the data directory for the other stores (ADR 0013, "the right
  cut"; plan §8 says they were not read).

## 2026-12-05 — ADR 0012 step 5 built (#198, 0.50.0-dev) and measured

- Built per `notes/adr0012-step5-plan.md` (D1a–D4a): `provision.Ensure`
  appends an intent `provisioning` (arguments: name, group_ids,
  local_only, username) after the existing-user check and before
  `config/auth/create`; the outcome names it (`context.WithoutCancel`)
  and says `…was removed` / `…was NOT removed: …`. Refusals before the
  create stay one record. `Config.Audit` is `provision.Appender`; nil →
  `ErrNoAuditLog`. D2a: a user named `ha-airlock` with `username: null`
  is `ErrUserExists` with its id. `announce` → `notify`. Page labels
  "Creation of own user" / "Anlegen des eigenen Benutzers" (deviation
  from the plan's "Own user created": that read wrong on a `failed:`
  record); `bootstrap` → "first start" / "erster Start".
- Guards with bite proofs: `internal/provision/announce_test.go` (seven),
  `cmd/ha-airlock/provisioning_test.go` (through `serve`), main_test's
  `provision` command (2 records), `web/test/audit-pair.test.ts`.
- Fable read: no high/medium; low fixed (`t.Fatalf` off the test
  goroutine). **Lows left:** a lost answer to `config/auth/create` is
  recorded `failed:` with nothing removed (the next start refuses by
  username/name); `deleteUser` runs under the start's context, so a stop
  mid-`finish` ends "NOT removed" — no guard cancels the start. §8 item 1
  read by Fable: hacore errors carry Core's code and message, not the
  parameters; Core redacts `password`.
- **Measured** on the test instance (admin token, `.measure/ws`, `m10`):
  control before: one `provisioning` record, no phase (seq 1, user
  `cb595f8c…`). Uninstall (`/addons/<slug>/uninstall`, data removed),
  user deleted, `/store/addons/<slug>/install`, options set, start: seq 1
  intent with the arguments, seq 2 `intent: 1`, `created home assistant
  user 3eb28009…` = the user `config/auth/list` shows (local_only, admin).
  `announcements=hide`: 1 row; without: 2 (control). Page headless (de):
  "Anlegen des eigenen Benutzers angekündigt / Ausgang in Eintrag 2",
  "angekündigt als Eintrag 1", "erster Start"; 0 console errors. D2a:
  uninstall, user deleted, a user `ha-airlock` created without a login:
  the start stops (`state: error`, log names the user `ed4c8848…`), no
  second user (control: the start before, without such a user, went
  through). After deleting it and starting again: seq 1 `failed: … has
  no login …` without phase, seq 2/3 the new pair (user `bb9a3b2c…`).
  **Not performable:** `audit verify` in the container (no exec; the
  page's `verified` covered every record); `outcome_unknown`, a refused
  intent or outcome (guards cover them).
- **The test instance as it is left**: App 0.50.0-dev, fresh data: the
  rules are the default set (the earlier `fedcf8c3…` and the `m10`
  client are gone; `m10 auth` approves a new client; loosening rules from
  this session was refused by auto mode before). Options
  `public_url: https://airlock-test.invalid`.
- **Next (owner's choice, wizard 2026-12-05):** one writer per audit log,
  an exclusive lock in `audit.Open` (plan D4c, ADR-shaped: Fable plans
  and writes the decision brief first). Later: PR 4 lows 1, 4, 5 and the
  two lows above.

## 2026-12-05 — ADR 0012 step 5 planned

- Fable's plan `notes/adr0012-step5-plan.md` (read at 608eb96). Owner's
  decisions (wizard), all as recommended: D1 the intent carries the
  user's parameters, sent as announced; D2 a `ha-airlock` user without a
  login is refused by name too, in this slice; D3 nothing more after an
  unknown outcome; D4 `provision` does not close open intents (a lock in
  `audit.Open` is a candidate for its own slice).
- The intent goes after the existing-user check (`provision.go:119`, ADR
  points 4 and 11), not before `:92` as the earlier hand-over said.
- **Next:** build step 5 per the plan (0.50.0-dev) in a fresh session;
  measure on the test instance per plan §5 (uninstall the App, delete the
  user, reinstall).

## 2026-12-05 — PR 4 lows 3 and 2 (0.49.2-dev)

- Fable's plan `notes/pr4-lows-plan.md`; owner's decisions (wizard):
  1a (a gone request gets 499, no body), 2a (the MCP path names
  `audit.ErrFailed`), 3a (`announcements=hide` stays in saved filters).
- Built: `internal/panel/changes.go` undo/forget answer a request whose
  context is done with 499 first (Info log with change and user), then
  `audit.ErrFailed` with 503 `error.audit.failed` and the gate's whole
  text as detail (it alone says whether the write was made: "nothing was
  written" / "was undone, but"). Deviation from the plan: no "Nothing was
  changed" text, since `gate.go:1429` and `forget.go:103` wrap ErrFailed
  after the write. `mcpserver.callGate` tells the client not to retry.
  Web: `web/src/list-filters.ts` `shownFilters`; every selected value
  gets a chip, `announcements=hide` as "each write once".
- Guards with bite proofs: `TestUndoAndForgetNameTheirCauseWhenNotAnnounced`
  (gate), `TestUndoAndForgetAnswerNothingToARequestThatIsGone` (the case
  order pinned with ErrFailed and ErrBusy rows), the "the log refuses"
  and "undone, unrecorded" rows (panel), `TestACallSaysWhenTheAuditLogRefuses`
  (mcpserver), `web/test/list-filters.test.ts`.
- Fable read: one medium (detail stripped "nothing was written") fixed;
  lows fixed: comment, MCP wording, guards. Left: R0 still reads Home
  Assistant and `ask` calls still park while the log is poisoned (result
  withheld, Decide cannot record); after a failed Apply the detail is
  Home Assistant's error, a partial write is not ruled out; a client that
  half-closes would get the 499 while waiting (unverified whether Ingress
  ever does); `renderSelection` itself untested (low 5).
- PR #196 merged. **Measured** on the test instance, 0.49.2-dev (App
  updated by the admin token: `/store/reload`, then
  `/store/addons/816cd011_ha_airlock/update`, 42 s). Page headless (de):
  `#/activity/audit` without a filter: no chip, request `?limit=25`
  (control); with `?announcements=hide`: chip "Jeder Schreibvorgang
  einmal" with one remove button, request `?announcements=hide&limit=25`;
  its × removes the filter from the address and the request
  (`?limit=25`), chip gone; with `decision=allow` beside it both chips
  show. 0 console errors. **Not measured:** the 499 for a gone request
  and the 503 for a refusing log (a real fsync failure cannot be
  provoked); `hide` in a saved filter. Headless script
  `/tmp/claude-1000/s/048325273115/scratchpad/pw/chip.mjs` (playwright-core
  1.58.2, `chromium_headless_shell-1255`).
- **Next:** ADR 0012 step 5 (provisioning): one intent before
  `provision.go:92`, its record as the outcome;
  `cmd/ha-airlock/main_test.go:200` changes. Cheap follow-ups: lows 1, 4, 5
  of PR 4.

## 2026-12-05 — the audit log refuses after a failed write or sync (#194, 0.49.1-dev)

- Fable's order (fact note in this session, owner accepted in the
  wizard): (1) the Sync-fails-after-Write flaw, (2) PR 4 lows 3 and 2,
  (3) ADR 0012 step 5 (provisioning; g1 says it joins). Lows 1, 4, 5 are
  cheap follow-ups, not bundled.
- The flaw: a failed sync after a written line left `seq`/`head` behind
  the file; the next record repeated the number with a stale `prev`
  (`checkLine`), and `Open` refused the log at the next start.
- Built: the first failed write or sync sets `Log.failed`; every later
  `Append` returns `audit.ErrFailed`; `Read`/`Last` return `ErrBroken`
  naming it (before the walk's own error, so a torn line names the
  failed write); `audit.WithLogger` (given by `serve`) logs it once.
  Owner's decisions (wizard): a torn last line stays `ErrBroken` at start,
  no truncation (it would be a tamper surface); the server stays up while
  poisoned. Guards in `internal/audit/failure_test.go`, seam in
  `export_test.go`; bite proofs run for the `failed` check, the order in
  `Read`, and the log call.
- Review: Fable read, no high; the medium (no log line) and two lows
  fixed. Left: R0 tools still read Home Assistant while poisoned (result
  withheld); the `provision` command opens the same file
  (`cmd/ha-airlock/main.go:225`), whether beside `serve` is unverified.
- Not measured on the test instance: a real fsync failure cannot be
  provoked there. Flake seen once under the full run:
  `TestTheListOfChangesWaitsOnceForHomeAssistant` (437 ms vs 200 ms),
  10/10 green alone.
- **Next:** PR 4 lows 3 (a request that is gone becomes
  `ErrNotAnnounced`, 500, `gate.go:1303-1312`; now also distinguish
  `audit.ErrFailed`) and 2 (no chip for `announcements=hide` in
  `airlock-list`) as one small PR; then step 5: one intent before
  `provision.go:92`, its record as the outcome; `cmd/ha-airlock/main_test.go:200`
  changes.

## 2026-12-05 — ADR 0012, PR 4 merged (#192, 0.49.0-dev) and measured

- Fable's plan `notes/adr0012-pr4-plan.md`; owner's decisions (wizard,
  2026-12-05), all as recommended: A1 (the server pairs, the record stays
  the row), B1 (`announcements=hide`, used by the overview), C1
  (`unknown` warns, `open` is a note), D1 (`error.changes.not_announced`,
  `error.forget.not_announced`, 500).
- Built: `audit.Read` fills `Page.Pairs` before the filter and the page
  cut. Under hide, an outcome is read as its whole write (`asWrite`: the
  intent's arguments; for `outcome_unknown`, the intent's event; fix of
  the two review mediums). The API sends `pair`/`open`/`unknown`. The page
  draws marks, a warning and a note; the overview uses hide.
- Review: Opus and Fable, no high findings; both mediums fixed. Lows
  left: (1) on a broken chain, an intent whose outcome lies after the
  break shows "no outcome yet" (`labels.ts` pairState); (2)
  `announcements=hide` has no chip in `airlock-list` (no visible way to
  remove that filter alone, and it can end up in a saved filter); (3) a
  request that is gone becomes `ErrNotAnnounced`, a 500 with the "not
  announced" text that nobody reads (`gate.go:1303`); (4)
  `Filter.Matches` has no production caller; (5) `renderMark`,
  `renderPair` and `renderChain` have no tests.
- **Measured** on the test instance, 0.49.0-dev: a served
  `input_boolean_turn_on`: 148 intent and 149 outcome, `pair` on both,
  149 carries the arguments. `announcements=hide` leaves 148 out;
  tool-call total 101 with hide, 102 without (control). `announcements=x`
  gives 400. Page headless (de): "Tool-Aufruf angekündigt / Ausgang in
  Eintrag 149", "angekündigt als Eintrag 148"; overview tile 101; 0
  console errors. **Not measured:** the `unknown` warning and the `open`
  note (an `outcome_unknown` needs a crash mid-write; forging the file
  breaks the chain); the "not announced" texts (need a log that refuses
  to append). Guards and pure-function tests cover them.
- **The test instance as it is left**: App 0.49.0-dev; rules
  `fedcf8c3…` (read everything + `pr4-measure`: control on
  `input_boolean.ha_airlock_test`, created for this measurement, now on);
  client token in `/tmp/claude-1000/s/810055568765/scratchpad/m10-access`
  (`.measure/m10`'s `tokFile`; new `session` command prints the Ingress
  URL and session). Headless script `…/scratchpad/pw/shot.mjs`.
- **Next:** ADR 0012 step 5 (provisioning, only if decision g1 says so;
  fact note §5), or the lows above / the Sync-fails-after-Write flaw
  (`audit.go:276-281`) as their own small PR. Fable decides the order.

## 2026-12-05 — ADR 0012, PR 3 built (undo and forget announce)

- Branch `feature/adr0012-undo-forget-announce`, 0.48.0-dev. Fable's plan
  `notes/adr0012-pr3-plan.md`; owner's decisions (wizard, 2026-12-05),
  both as recommended: the journal's undo/forget marks store their
  intent (`changes.Undo.Intent`, take-back included); a failed
  announcement is `gate.ErrNotAnnounced` through the page's existing 500,
  a key of its own in PR 4.
- Built: one send path `sendUndo` (announce, confine, apply) for the
  administrator's undo and the take-back; forget announces before
  `journal.Forget` under the request's context; single refusals keep no
  phase/intent and now name the cause. Guards with bite proofs in
  `internal/gate/announceundo_test.go`, the take-back mark in
  `announce_test.go`, `cmd/ha-airlock/intents_test.go`
  (`TestServedUndoLeavesItsIntentBeforeItsOutcome`), `forget_test.go`.
- Opus review and Fable read: no high, no medium; lows fixed (cause kept,
  duration from the reading on, forget's result bounded, a test's index).
- Left for later: the page shows an undo/forget intent as "undone" /
  "forgotten" (`web/src/components/airlock-audit.ts:200`, PR 4, with the
  key for `ErrNotAnnounced`); no served test of an undo refused after
  reading staying one record (gate-level only); the Sync-fails-after-Write
  flaw now also reaches undo and forget (own fix).
- **Next:** PR 4, the page (fact note §5 item 4); Fable plans in a fresh
  session.

## 2026-12-05 — ADR 0012, PR 2 built (the gate announces R1, R2, take-back)

- Branch `feature/adr0012-gate-announces`, 0.47.0-dev. Fable's plan
  `notes/adr0012-pr2-plan.md`; owner's decisions (wizard, 2026-12-05),
  all as recommended: outcome = whole entry minus arguments; take-back
  pair as the undo family by `ha-airlock`; intent under the call's
  `runCtx`; bound in the log (`maxIdentity` 1 MiB) and the gate (result
  cut at 64 KiB).
- Built: `Gate.announce`, intents before R1's send and R2's journal
  record, the take-back's own pair (names its change), `changes.Change.
  Intent`, `bounded`, `audit.Append` refuses an intent it could not
  close. From the review: R0 gets a read-only connection (`readsOnly`
  gained `repairs/list_issues`, `logbook/get_events`, cited at core
  640ddbbc619). Guards with bite proofs in `internal/gate/announce_test.go`,
  `internal/audit/pairing_test.go`, `cmd/ha-airlock/intents_test.go`
  (start fails closed on an unclosable intent, served R1 and R2 pairs),
  `restored_test.go` (take-back pair through the root).
- Opus review and Fable read: no high; mediums (R0 unenforced, take-back
  unnamed, `change_undo_failed` untested) fixed in the PR.
- Left for later: the Sync-fails-after-Write flaw (pre-existing, now also
  reports an intent on file as not announced; own fix); the page shows a
  write as two unlinked rows and the overview's `tool_call` count doubles
  (PR 4); whether the MCP transport bounds arguments (above ~4 MiB both
  intent and refusal fail: nothing sent, approval spent, no record —
  unverified).
- **Next:** PR 3, undo and forget announce first (fact note §5 item 3);
  Fable plans in a fresh session.

## 2026-12-05 — ADR 0012, PR 1 built (the log pairs intents and outcomes)

- Branch `feature/adr0012-audit-pairing`, 0.46.0-dev. Fable's plan
  `notes/adr0012-pr1-plan.md`; owner's decisions (wizard, 2026-12-05),
  both as recommended: status 3 also for intents closed as unknown;
  `Append` refuses an entry that would break the pairing (`ErrNotOpen`).
- Built: `Entry.Phase`/`Intent`, pairing in `walk` and `Append` (one
  `check`), `Summary`/`Page` `Open` and `Unknown`, `Log.CloseLeftOpen`
  called in `newApp` before provisioning, `audit verify` exit 3. Nine
  guards with bite proofs (`internal/audit/pairing_test.go`,
  `cmd/ha-airlock/intents_test.go`).
- Opus review and Fable read: no high; Fable's medium (status 3 for
  "still open" alone unexercised) and the lows fixed in the PR.
- Left for later, with where each goes: a start failing closed on a
  `CloseLeftOpen` error has no composition-root test (PR 2, with a
  failing log); an old flaw — `Write` succeeds, `Sync` fails, the next
  `Append` repeats the seq — predates this PR (own fix, needs a plan);
  a closing record near `maxEntry` (PR 2's bound on client and rules);
  `ha-airlock provision` appends without closing open intents (PR 5).
- **Next:** PR 2, the gate's R1, R2 and take-back announce first. Fable
  plans it in a fresh session (fact note §5 item 2).

## 2026-12-05 — ADR 0012 accepted (a write is announced before it is made)

- Fable read and planned (`notes/adr0012-fact-note.md`); the owner took
  all eleven points as recommended (wizard, 2026-12-05); Opus wrote
  `docs/adr/0012-…`; Fable read it back, four findings fixed (take-back
  cause, forget's refusal wording, a cite, the failing-log guard is at
  the gate, not the composition root).
- **Next:** the build plan, PR by PR, from the ADR's *Order of building*
  and the note's section 5: (1) `internal/audit` — fields `phase`,
  `intent`, pairing in the walk, open intents in `Summary`/`Page`, the
  new `verify` exit status, `outcome_unknown` at start
  (`cmd/ha-airlock/serve.go:279`); (2) the gate's R1, R2, take-back;
  (3) undo, forget; (4) the page; (5) provisioning. Fable writes the
  build plan for PR (1) first (guards with bite lines), Opus implements.
- Then slice 3 (Confirm). Still open, later: `rules/check` 60 s worst case.

## 2026-12-04 — 0.45.4-dev built (the written card's one timeout)

- Branch `fix/written-card-timeout`. Fable's read: the card was already
  bounded in production by the page's `readTimeout` of 30 s
  (`panel/written.go:152`, `:191`; `panel/inforce.go:27`), equal to the
  gate's timeout, so the per-change timeouts never fired; `hacore` bounds
  a WebSocket command only by its ctx (`hacore/conn.go:203-206`). The PR
  makes the gate bound itself.
- Owner's decisions (wizard, 2026-12-04), all as recommended: one budget
  for the whole reading (`locate`, `undoPlan`, `ReadSnapshot`); its own
  reason, `errWrittenLate` ("home assistant did not answer in time; not
  read"); `POST /rules/check`'s two 30 s (`diffEffects`, `draft.go:451`,
  then the card) stay for later.
- Guard `TestTheWrittenCardWaitsOnceForHomeAssistant`
  (`gate/written_test.go`), four cases (entity registry, editor,
  snapshot silent; editor silent on a deletion), red before the change.
  Bite: without the `WithTimeout` line all four red ("took 2s"); without
  the late stop both editor cases red (asked twice); without the
  deletion's `late = ctx.Err() != nil` the deletion case red (left out);
  without `judge`'s `read.err` case `snapshot silent` red.
- Fable read the diff: no high. Medium fixed: a late deletion was left
  out (as on main), now undecided. Lows fixed: `snapshot silent` now
  locates its items so the snapshot decides them; timeout 400 ms for
  margin under `-race`. Low left: `nameEntities` (`written.go:105`)
  keeps the caller's ctx, reached only for allowed items after a
  complete read.
- **Not measured on an instance:** a silent Home Assistant is not
  producible there without stopping Core; the guard measures it.
- **Open, later:** `rules/check` 60 s worst case (one budget for the
  whole check). Then slice 2 (ADR 0012), slice 3 (Confirm).

## 2026-12-04 — 0.45.3-dev merged (#185) and measured

- **Measured** on the test instance (plan §5, *Measured* in
  `notes/journal-lows-plan.md`): on 0.45.2-dev and on 0.45.3-dev alike
  the automation deleted in Home Assistant is `gone`, forgettable, not
  undoable; the standing one `as_left`, not forgettable, undoable.
  Forget on 0.45.3-dev: audit 142 `change_forgotten`. The timeouts and
  the move are not performable there (plan §5); the guards measure them.
  Audit chain verified to seq 143.
- **The test instance as it is left**: App 0.45.3-dev; rules
  `d7dde984…` (read everything); both measuring automations gone. The
  client token `m10-access` and the driver `m10` are in
  `/tmp/claude-1000/s/070076314501/scratchpad/` (an expired token:
  `m10 auth` approves a new client). Admin WS helper `.measure/ws`.
- **Next**: the written card's timeouts (`gate/written.go:262`, `:279`)
  in their own small PR; then slice 2 (ADR 0012), slice 3 (Confirm),
  plan §7.

## 2026-12-04 — 0.45.3-dev built (PR 1: lows 3, 4, the move's one read)

- Branch `fix/journal-lows`, plan `notes/journal-lows-plan.md` §3–§8.
  Low 4: `CheckForget` folded into `CheckUndo` (`UndoCheck.Forgettable`,
  one timeout for both halves; `goneBy` + `entityHalf`). Low 3: the
  `admin` mutex is a turn (`gate.turn`, request ctx + one timeout),
  `ErrBusy` → 409 `error.changes.busy`. The move: `resolve.Registries`
  keeps each `config/entity_registry/get` answer for the decision.
- Guards G1–G4 green, each bite-proven: G1 (the `late` case), G2 (the
  `entityHalf` call), G3 (the timer case and the `ctx.Done` case, each
  separately), G4 (the kept answer: without it the call parks for an
  approval, the failure the plan named).
- **Deviation from the plan, G3:** one held undo cannot make a second one
  busy — the holder's own work timeout frees the turn before a later
  waiter's timer runs out. Busy needs a queue: G3 holds the first undo,
  the second gets the turn and is held in turn, the third answers busy.
  "Sent nothing" is asserted as no further read of the object and no
  audit record naming the third change. The composition root gained
  `environment.toolTimeout` (zero = the 30 s const) for that test.
- Key named `error.changes.busy` (the plan wrote `error.change.busy`;
  every other key of the list is `error.changes.*`).
- `make ci` green; `-race` over gate, resolve, panel, cmd green.
- Fable read the diff: no high or medium. Three lows fixed: the
  `Forgettable` comment no longer claims Forget's every check (the
  journal's "write still running" is checked only when it forgets, as
  before); G1 now bites on a separate timeout for the second half; G3's
  first read is held a quarter timeout so the second undo surely gets the
  turn. **Unverified:** whether the Supervisor's Ingress ends the
  upstream request when the browser leaves (only `ingress.py:305`
  `ClientTimeout(total=None)` @cc0caf4 read); the server side holds for a
  request that ends, so the CHANGELOG says "request", not "page".
- **Next**: after merge, measure plan §5 on the test instance (control on
  0.45.2-dev first); then the written card's timeouts
  (`gate/written.go:262`, `:279`) in their own small PR; then slice 2
  (ADR 0012), slice 3 (Confirm).

## 2026-12-04 — 0.45.3-dev planned (the administrator's turn, one check, one read)

- Fable's plan: `notes/journal-lows-plan.md`. PR 1 (0.45.3-dev): low 4
  (`CheckForget` folded into `CheckUndo`, one `late`), low 3 (`admin` a
  turn waited for with ctx and one timeout, `ErrBusy`), the move (the
  entity's entry read once per decision). Guards G1–G4, §4.
- Owner's decisions (§9), all as recommended: one read; one timeout then
  busy; ADR 0012 for every act that writes, R1 included (slice 2);
  Confirm for the pinned deletion (slice 3); the written card's timeouts
  (`gate/written.go:262`, `:279`) in their own small PR after PR 1.
- Not measurable on the test instance: the timeouts and the race; only
  low 4's unchanged offers (§5).
- **Next**: PR 1 per plan §8, in a fresh session (Opus coordinates;
  low 3 and the move are security paths, built in the session itself).

## 2026-12-04 — 0.45.2-dev merged (#182) and measured

- **Measured** on the test instance (plan §4, *Measured* in
  `notes/area-leak-plan.md`): controls on 0.45.1-dev showed the leak;
  on 0.45.2-dev the four calls got one sentence, `deny`; the negative
  control kept `unresolved` for `m10_nowhere` with no approval and opened
  one for `wohnzimmer` (declined). Audit chain verified to seq 130.
- **The test instance as it is left**: App 0.45.2-dev; rules
  `d7dde984…` (read everything); `m10_other` deleted; the demo device's
  area back to null. The client token `m10-access` is in
  `/tmp/claude-1000/s/070076314501/scratchpad/` (the driver's path).
  Admin WS helper `.measure/ws` (ignored): `ws <command> <json>`; App
  update: `supervisor/api` `/store/reload`, then
  `/store/addons/816cd011_ha_airlock/update` (41 s).
- **Next**: open — lows 3 and 4 and the two "out" items of
  `notes/existence-leak-plan.md` §4, and the pre-existing low below (an
  entity registered between the two reads). Fable plans the next cut in
  a fresh session.

## 2026-12-04 — 0.45.2-dev built (L-d, lows 1 and 2); controls measured

- Branch `fix/area-leak`, plan `notes/area-leak-plan.md`, built
  test-first in its §7 commits: `resolve.NotHeld` (an area id the
  registry does not hold, as subject or destination, and the move of an
  entity without an entry) resolves to the id alone; the gate's closure
  holds it behind the rules; any other error of the second placement
  returns bare (`unresolved` in front, low 2); `unplaced` removed.
  ADR 0007 paragraph, `rules.md`, CHANGELOG, 0.45.2-dev.
- Guards G1–G5 red first, then green; bite proofs for every line of
  plan §5. The first bite (the closure's first-placement NotHeld branch)
  did not bite as planned — `Decide` holds the error anyway; G1 gained
  the case that bites it: an absent area moved onto a floor a rule
  denies must be `deny`. G4's stop condition did not apply: the gate
  fixture got `failFrom` (a command fails from its nth sending on), with
  the control `from 3 → deny`.
- **Unguarded, defensive:** the closure's `moved.ID == ""` branch (an
  entity without an entry moved, or vanished between the two reads):
  every rule that matches the zero target matches `now` too, so it is not
  observable from outside. Fable: returning nil there is correct.
- **Unverified list checked.** Fable read Core @640ddbbc619: deletion
  clears every device and entity (`area_registry.py:323-341`,
  `device_registry.py:4901-4913`, `entity_registry.py:2773-2781`), but
  loading does not check a stored `area_id`
  (`entity_registry.py:2512`, `device_registry.py:4579`). The plan's §1
  sentence was wrong and is corrected; the cut is unchanged (the present
  area is not the client's choice and stays a stop in front). No other
  test expected `unresolved` for an absent area under no rule.
  `docs/audit-log.md` names no decisions: unchanged. The web text
  `stop.unresolved` ("the subjects could not be read") now also covers an
  absent area; kept as decided (no new texts).
- **Fable read the diff** (security path): nothing new. Low,
  pre-existing on main: an entity registered between the two reads
  leaves `now` without its place (first read `not_found`, second
  registered, no hold). Low, fixed: `Area` and `Snapshot.Area` comments
  now say what they return beside the error.
- **Measured, controls on 0.45.1-dev (plan §4 steps 1–2), audit seq
  116–120:** `area_update` `wohnzimmer` → rules' sentence, `deny`;
  `m10_nowhere` → "could not be read …", `unresolved`. With
  `configure:entity` asked over `areas: [wohnzimmer]`: `entity_update`
  `switch.decorative_lights` to `m10_other` → `deny`, to `m10_nowhere` →
  `unresolved`. No approval waited.
- **The test instance as it is left (for steps 3–4)**: App 0.45.1-dev;
  rules `81a6d3d7…` (read everything + `m10-wz`, configure:entity asked
  over `areas: [wohnzimmer]`); area `m10_other` created; the demo device
  `a9d0a6deeba46692ae66e3fcf57055f6` (of `switch.decorative_lights`) put
  into `wohnzimmer` — Core refuses an own area for an entity without a
  name of its own (`invalid_info`), so the device carries it. Restore:
  device `area_id` null, delete `m10_other`, rules back to `d7dde984…`
  (`read-everything` only). Admin WS helper: `.measure/ws` (ignored),
  `ws <command> <json>`.
- **Next**: after merge, update the App on the test instance to
  0.45.2-dev, `m10 auth`, measure plan §4 steps 3–4, restore, write the
  result into ADR 0007 or the hand-over. Lows 3 and 4, the two "out"
  items of the existence-leak plan §4, and the pre-existing low above
  stay open.

## 2026-12-04 — 0.45.1-dev merged and measured

- PR #179 merged. **Measured on the test instance** (plan §5,
  *Measured*): control on 0.45.0-dev first — `forwards`, `own_app`,
  `deny` and L-c's `unresolved` were told to a client under no rule;
  on 0.45.1-dev the same seven calls got the rules' sentence and `deny`;
  negative control (control allowed, `configure:entity` asked for the
  same ids): `forwards`, `own_app`, `unregistered`, `unresolved` again,
  nothing ran, no approval opened. Audit chain verified to seq 114.
- **The test instance as it is left**: App 0.45.1-dev; rules
  `d7dde984…` (read and diagnose only); the measurement's switch group
  removed; client token and driver as in the section below.
- **Next**: L-d with low 1 (an area id probeable through `unresolved`),
  in a fresh session, Fable plans first. Lows 2–4 and the two "out"
  items of plan §4 stay open.

## 2026-12-04 — 0.45.1-dev built (existence leak, two lows)

- Branch `fix/existence-leak`, plan `notes/existence-leak-plan.md`, built
  test-first in its §8 commits. `Decide` holds `forwards`, `own_app` and
  a move that cannot be placed (`*unplaced` from the tool path's
  Resolver) and tells them only where the rules do not deny;
  `own_app_unknown` and an unreadable subject stay in front.
  `CheckForget` stops after the first timeout; `Gate.admin` serialises
  `UndoReport` and `Forget`.
- Guards, each red first and bite-proven: G1 (gate_test.go, extended),
  G2 `TestAMoveThatCannotBePlacedIsRefusedByTheRulesFirst`, the
  composition-root case `TestServedRefusalByTheRulesDoesNotTellWhatAnEntityIs`
  (unregistered_test.go), G3 re-bitten, G5
  `TestCheckForgetAsksNothingMoreOnceHomeAssistantIsLate`
  (gate/forget_test.go), G4 `TestServedUndoAndForgetOfOneObjectDoNotInterleave`
  (new `Hold` hook in provisiontest).
- Unverified list resolved: in the content tests `light.g` was under no
  rule (now `deny`; `light.g` under the new `allow-group` rule keeps
  `forwards`, `light.g_free` is the no-rule group); the App's switch is
  under an asking rule (stays `own_app`); `whatif_test.go:127`'s
  `switch.ha_airlock` carries the label airlock (stays).
- Fable read the diff: no high, no medium. Lows, open:
  1. An area id stays probeable by a client whose rule covers the
     entity's present place but not the destination (destination exists
     → rules deny; absent → `unresolved`). Goes with L-d (next cut).
  2. A transport error on the second placement is held as `unplaced`
     (under no rule recorded `deny`, never passes).
  3. `admin.Lock` ignores ctx; queued clicks wait up to the timeout each.
  4. The list of changes can wait two timeouts (CheckUndo's `late` is not
     carried into CheckForget).
  Still out: journal-before-audit, pinned unconfirmed deletion (plan §4).
- **Next**: after merge, update the App on the test instance and measure
  plan §5 (control first, on 0.45.0-dev: three different sentences);
  then L-d with low 1 in a fresh session, Fable plans first.

## 2026-12-04 — 0.45.1-dev planned (existence leak, two lows)

- Fable's plan: `notes/existence-leak-plan.md`. `forwards`, `own_app` and
  the unplaceable move (`entity_update` with `area_id`, `unresolved`) go
  behind the rules; `own_app_unknown` stays before them (it says nothing
  about an id). Lows in: CheckForget `late` short-circuit, Undo/Forget
  mutex. Out: journal-before-audit, pinned unconfirmed deletion.
- Owner decided (wizard) all three as recommended: L-c in, L-d (absent
  area as subject) next cut, mutex in.
- **Next**: build in a fresh session, test-first (guards G1–G5, plan §6);
  first check the plan's *Unverified* list (which rules the scene/script/
  automation tests expecting `forwards`/`own_app` use).

## 2026-12-04 — 0.45.0-dev (ADR 0011, climate, fan, humidifier) merged and measured

- PR #176 merged: eleven R1 tools (climate on/off/temperature/mode/
  humidity, fan on/off/speed, humidifier on/off/humidity), plan
  `notes/adr0011-plan.md` (Fable), owner's six decisions all as
  recommended. A tool declares a fact (`catalog.Tool.Reads`); the gate
  reads the temperature unit with `get_config` at every call, says it in
  the sentence, records it (`audit.facts`) and binds the approval to it
  (`KeyBoundTo`). `generic_thermostat`, `generic_hygrostat` forward.
- **The unregistered gap is closed** (test-first): control of an entity
  without a registry entry is stopped in `gate.Decide` as `unregistered`
  — after the rules, only where they allow or ask, so that a refusal by
  the rules does not reveal existence (`TestOnlyEntitiesARuleSelectsAreControlled`
  turned red on the plan's cut before the rules).
- Reviews: Opus and Fable no high/medium; lows fixed in the PR.
- **Measured on the test instance**, every step passed; the result is in
  ADR 0011 *Measured* (gap live on 0.44.0-dev and closed on 0.45.0-dev;
  the unit switch °C→°F: the °C approval did not run in °F and ran again
  in °C; MQTT humidifier ran). Cleaned up: YAML, thermostat, MQTT
  discovery, registry entries; unit metric; rules `d7dde984…`.
- **The test instance as it is left**: `demo:` stays; App 0.45.0-dev;
  the Mosquitto App was started by the measurement (its state before was
  not read) and left running; the client token (`m10-access`) and the
  SSH key (`measure_key`) are in `/tmp/claude-1000/s/070076314501/scratchpad/`
  (the driver hard-codes that path; it reads `.ha-test.cred` relative to
  the working directory, so run it from the repo root). After an App
  update the client token is refused: run `m10 auth` again.
- **Caution on the test instance**: it carries real-looking Homematic
  climates and switches (`switch.markise_ausfahren`,
  `switch.zirkulationspumpe_vch4`, `climate.*_wandthermostat_*`). Only
  demo entities and self-created ones are measurement targets.
- **Owner's choice for the next block (wizard, 2026-12-04):** the
  existence leak and the lows, one PR 0.45.1-dev, test-first. Fable found
  (pre-existing, low): `forwards` and `own_app` stop in `gate.Decide`
  before the rules, so a client without a rule learns that an id is a
  group or the App's own. Move both behind the rules as `unregistered`
  is (only where the rules allow or ask), with a guard on the pattern of
  `TestOnlyEntitiesARuleSelectsAreControlled` (a group id and an App id
  give the same refusal as an unknown id under no rule). Check that
  `own_app_unknown` and the page's cells (`inforce_test.go` "control of
  a group" expects `Stop: forwards` under an allowing rule — still true)
  keep their meaning. Fold in the open lows of the 0.42.3-dev section
  below (CheckForget `late`, Undo/Forget serialisation, journal before
  audit, pinned unconfirmed deletion) only where each is small; Fable
  plans the cut first.

## 2026-12-04 — 0.44.0-dev (ADR 0010, covers and valves) merged and measured

- PR #173 merged: eight R1 tools (cover open/close/stop/position, the
  valve's four), a percentage value (0–100 as digits, since Core coerces
  to int), sentences "Set x to 40% open" / "x auf 40 % offen stellen".
  The owner decided (wizard): **gas valves join the lock minimum**.
  Fable read the facts before and the diff after. One medium point was
  there before this work and is stated in ADR 0010 decision 3: an
  unregistered template cover (YAML, no `unique_id`) is not stopped as
  forwarding, because `Forwards` reads the state's members only. **The
  owner decided on 2026-12-04 (wizard) to fix it in PR 3 (ADR 0011),
  test-first**, against the recommendation of a separate PR 0.44.1-dev.
  The recommended shape was to refuse control of any entity without a
  registry entry as unresolved; Fable plans the exact cut with ADR 0011.
- Measured on the **test instance**; the result is in ADR 0010
  *Measured*. Every step passed.
- **The test instance as it is left** (needed for PR 3):
  - `demo:` in `/config/configuration.yaml`; the original is kept as
    `configuration.yaml.pre-demo`.
  - The ha-airlock App runs 0.44.0-dev with `public_url`
    `https://airlock-test.invalid` and port 8443 published. A client
    reaches it at `172.18.4.36:8443` with the Host header
    `airlock-test.invalid`; no TLS.
  - One client (Claude Code's client id) is approved for `local`. Its
    token is in the scratchpad (`m10-access`) and may be gone.
  - Rules are back at `d7dde984…` (read everything).
  - The SSH App `a0d7b954_ssh` has one authorized key,
    `ha-airlock-measure`, whose private half is in the session
    scratchpad (`measure_key`). If the scratchpad is gone, set a new
    key through `/addons/a0d7b954_ssh/options`. The user `hassio` has
    passwordless `sudo`.
- **Driver** `.measure/m10/main.go` (ignored by git). Build it with `go
  build -o <scratch>/m10 ./.measure/m10`. Commands: `auth`, `call:<tool>
  <json>`, `rules:<whole set>`, `rulesget`, `get:`/`getde:<path>`, `post:<path>
  <json>`. It works through the page's API (Ingress session and page
  token) and MCP through the published port.
- **Next**: PR 3, ADR 0011 (climate, fan, humidifier, 0.45.0-dev),
  following `notes/adr0007-step8-plan.md` §3 "Third". Fable reads first:
  the services and fields at the pin; `generic_thermostat` and
  `generic_hygrostat` go into `forwardingIntegrations`; how the instance's
  temperature unit is read for the sentence (this is the record's design
  question). The demo on the test instance has climate, fan and
  humidifier entities.

## Before: 2026-12-04 — 0.43.0-dev measured: plan §5 steps 0–7 pass

- The owner chose to update and measure in the same session. App updated
  by the admin token (store reload, update) to 0.43.0-dev; the six tools
  appeared in the MCP client without a reconnect.
- Steps 0–7 all pass; results under ADR 0009 *Measured*. Rules hash
  back to `a7fb472d…`, helpers deleted, none left in the states or the
  registry. Auto mode did not refuse the rule application, the approval
  or the kill switch this time.
- **6b decided**: `demo:` plus a Core restart — on the **test instance**
  `http://172.18.4.36:8123/` the owner gave on 2026-12-04 (CLAUDE.md,
  free to use, no question per write). Its admin token goes to
  `.ha-test.cred` (the owner creates it). Unread yet: whether it runs a
  Supervisor (HAOS/Supervised) — read 2026-12-04: Home Assistant OS
  19.0.dev20261022, Supervisor 2026.12.0 (beta channel), Core 2026.12.0,
  no `demo` yet. Through Core's `supervisor/api` passthrough `/addons`
  and `/apps` answer 404 while `/store`, `/info` and `/core/info` work
  (why: unread). ha-airlock reads `/addons/self/info` at start
  (`internal/supervisor/supervisor.go:50`): the first thing to check when
  the App is installed there. `.ha.cred` (the owner's instance) is absent
  until the owner puts its token back.
- **Next**: PR 2 (ADR 0010, covers and valves, 0.44.0-dev) in a fresh
  session; the record reads the demo cover platform at Core's pin.

## 2026-12-04 — 0.43.0-dev merged (ADR 0009, PR 1 of step 8)

- **Merged** as #167: ADR 0009; `input_number_set_value`,
  `input_select_select_option`, `input_button_press`,
  `counter_increment|decrement|reset`; sentence forms SetTo, Press,
  Increment, Decrement, Reset (en/de); `confined.Call` → `aimsAt`: a
  `call_service` passes only with `target` = `{entity_id: [decided ids]}`,
  no target key in `service_data`, no key but domain/service/target/
  service_data, no duplicate key; no REST endpoint under `/api/services`
  is valid. Guards G1–G6, G8 bite-proven (names in ADR 0009 *Guards*).
- **Fable read** (confine.go, control.go, citations): no path around the
  target check. Fixed in the PR: option shape is an allow-list (the
  block-list let U+FF02, U+2033, U+301E, U+275E, U+3164, U+2800, U+034F
  through); Core's refusal text (input_select options, input_number
  range) is no longer returned to a control-only client — only Core's
  error code; three citation ranges narrowed.
- **Deviation from the plan**: no bounded number (percent) yet — no tool
  of PR 1 has one; it comes with ADR 0010 (G2's "percentage of 101" moves
  there). G6 for 0009 is a table extension (`TestServedValueToolOnAForwardingEntityIsRefused`).
- **Next**: the owner's yes for the App update to 0.43.0-dev by the admin
  token (store reload, update); then plan §5 headless and by token, the
  helpers `*_ha_airlock_m8*` created and removed by the measurement.
  New for step 2 of §5: Core's refusal of 101 now reaches the client as
  `Home Assistant refused the call (<code>)`; the audit records the same.
  Then enter the result under ADR 0009 *Measured*, and decide 6b before
  PR 2 (covers, 0.44.0-dev).
- **Lesson**: Unicode escapes in a test written through a heredoc arrived
  as literal characters (one JSON case turned invalid and tested nothing);
  staticcheck ST1018 caught one. Check such lines with `cat -A`.

## 2026-12-04 — next block: ADR 0007 step 8 planned and decided

- **Owner chose** ADR 0007 step 8 (more control tools). Fable's plan:
  `notes/adr0007-step8-plan.md`; the owner decided §8 1–8 as
  recommended (recorded there). 6b (real cover/thermostat or `demo:`)
  is decided before PR 2.
- **Owner's rule for measuring**: admin token and headless browser, no
  owner interaction; the measurement creates and removes its own
  helpers `*_ha_airlock_m8*` and sets rules r1/r2 by the page API. If
  auto mode refuses a rule application or approval as self-approval,
  name exactly that step to the owner (plan §5).
- **Next**: build PR 1 (0.43.0-dev, branch `feature/control-values`) in a
  fresh session: ADR 0009, typed fields in `entityService`, sentence
  forms, target confinement at `confined.Call`, six helper tools,
  guards per plan §4. Security paths (`confine.go`, `control.go` tiers,
  composition root) in the coordinating session; Fable reads before
  merge.

## 2026-12-04 — 0.42.3-dev measured: control and Forget pass

Measured by the coordinator through the MCP tools, the page API and the
admin token; approvals, the rules and the Forget press were the owner's.

- **App update** by the admin token (owner's yes): `/store/reload`, then
  `/store/addons/<slug>/update`; 0.42.2-dev → 0.42.3-dev. `bundle_hash`
  d9e2c493… equals the hash over the committed `internal/panel/dist` of
  main (before the update: a70ce934…, the old build).
- **Rules** applied by the owner: `allow-read-all` plus
  `measure-helper-configure` (configure:helper ask, domain
  input_boolean), `measure-automation-configure` (configure:automation
  ask, domain automation), `measure-test-helper-control` (control allow,
  the test helper); hash 9c7da919….
- **(1) 0.42.2-dev control passes.** `input_boolean_create`
  `ha_airlock_measure_0423` asked, approved, ran: entity
  `input_boolean.ha_airlock_measure_0423`, `unique_id`
  `ha_airlock_measure_0423` (id `<domain>.<unique_id>`), no
  `restored_entry`; change 9e4fc4a5 as_left, undoable, not forgettable.
  Audit 428 ask, 429 approved, 430 ok, 431 `registry_opened` (new entity,
  configure:helper, as designed since 0.41.1).
- **(2) Forget passes.** `automation_create` „ha_airlock forget measure“
  (state trigger on the test helper, `for` 1 h, turn_off the helper)
  approved, ran: change d443bc7d, key 10825bdf…, written card lists it
  allowed with its entities. Control before the delete: `forgettable`
  false, undoable, as_left. Deleted in Core with the admin token (owner's
  yes): `DELETE /api/config/automation/config/<key>` 200, config 404,
  registry entry gone. Then: `check` gone, `forgettable` true, not
  undoable, written card empty; the helper's change stayed not
  forgettable. The owner pressed Forget: audit 436 `change_forgotten`
  („object automation.ha_airlock_forget_measure forgotten, changes
  d443bc7d…“), the change carries `forgotten` (by the owner, 04:01:37Z),
  neither forgettable nor undoable; the four older gone items
  (6c6f9a2c, cd109f08, 3151c993, 5de8380d) unchanged, still forgettable.
- **Not measured**: the page's rendering of the forgotten row (headless);
  the API is what the page renders, the guard covers the card.
- **Cleaned up** by the owner: audit 437 `change_undone` (helper create
  9e4fc4a5; helper and registry entry gone), 438 `rules` back to
  `allow-read-all` only (a7fb472d…). No measuring rule stands.
- **Next**: the owner chooses the next block. Open lows in the section
  below.

## 2026-12-03 — 0.42.3-dev merged (PR B, Forget)

- **Merged** #163 (`feature/adr0008-forget`): Forget in the list of
  changes. Owner's wizard (2026-12-03): changes are marked
  (`Change.Forgotten`), not deleted; the whole object is forgotten from
  its standing change. Offered and accepted only by the card's own gone
  test (`undoPlan` ErrGone + `entityGone`, extracted from
  `settleVanished`), read again on the press; refused while a write of
  the object runs (`changes.ErrWriting`, Fable's medium, fixed
  test-first). Forgotten changes do not stand, are cut, are not undone.
  Audit `change_forgotten` / `change_not_forgotten`. Guards with bite
  proofs: `TestServedForgetLetsGoOnlyAnObjectThatIsGone` (registry half,
  editor half, Standing filter, undo refusal),
  `TestForgetRefusesAChangeWhoseWriteIsStillRunning`.
- **Open lows** (Fable): CheckForget has no `late` timeout short-circuit;
  Undo and Forget not serialised against an external delete between two
  clicks; journal marked before the success audit (as undo); an
  unconfirmed deletion that landed stays pinned. From 0.42.2: the three
  lows of the lost-helper fix (git history of this file).
- **Not measured: 0.42.2-dev control.** `input_boolean_create` was
  refused by the rules (measuring rules removed). The owner was given
  the rule `measure-helper-configure` (configure:helper, ask, domain
  input_boolean, every client); not applied yet.
- **Next**: owner updates the App to 0.42.3-dev. Measure (1) the
  control: a fresh helper create succeeds, undo it; (2) Forget: an
  automation written through ha-airlock, deleted in Home Assistant with
  the admin token (owner's yes), the list offers Forget at its standing
  change only; before the delete no Forget (control); after Forget the
  card and the list as the guard says; audit `change_forgotten`. Then
  the owner removes the measuring rule(s).
- **Lessons**: `/tmp` (tmpfs, quota) can be full from other sessions:
  run the gate with `TMPDIR=~/.cache/airlock-gotmp`. The German page
  guard forbids "markiert" (developer's inside view).

## 2026-12-03 — 0.42.1-dev built: a creation is read back (fix/key-restore)

- **Built** test-first to `notes/key-restore-fix-plan.md` and the owner's
  four decisions: `catalog.Change.Restored` (`internal/catalog/restored.go`)
  on every entity creation; `Gate.readBack`/`undoCreation` take a creation
  back whose entry is not fresh or not readable (audit `restored_entry`),
  `Journal.MarkRestored` flags one that cannot be taken back (page state
  `restored`); nil `Restored` refused (`undeclared_change`); unconfirmed
  creation read back by key; helper without entity kept as made under its
  id (`Unconfirmed.Key`, `Journal.Unconfirm(..., key)`), undone by id; the
  watch prunes absent entities **with a registry entry** only.
- **Guards** (all bite-proven): `cmd/ha-airlock/restored_test.go`
  (restore taken back per field ×script/helper, not-taken-back flagged,
  no read-back refused, helper without entity undone by id),
  `opened_test.go` `TestServedReturningEntityIsNoticedAsNew` and
  `TestServedStateOnlyEntityAbsentForAPassIsNotNoticedAgain`; catalog
  `TestReadBackNamesEveryRestoredField`. Stand-in: helper stores
  (`Home.Helpers`), `KeepDeleted`, `device_class` restored.
  `startScriptServer` no longer cans `config/entity_registry/get`.
- **Fable read**: no HIGH. MEDIUM watch re-notice of state-only entities
  after a Core restart: fixed in the PR, test-first. MEDIUM (pre-existing)
  helper create whose answer is lost is booked "not made" though Core
  created it, unread: **owner chose (wizard) its own fix PR 0.42.2-dev,
  test-first** (lost answer = unconfirmed, find the item by its slug id in
  `<domain>/list`, read back); PR B (Forget) becomes 0.42.3-dev. LOWs:
  an entity registered after the 5 s poll returns success with a restored
  entry (watch covers it); a helper whose entity id was renamed earlier
  diverges from `<domain>.<id>` → false refusal (fail closed); a Settle
  failure leaves a helper with neither object nor key (take-back fails,
  audited); `from_storage` read for input_boolean only, seven inferred.
- **Next**: PR merged → owner updates the App → measure plan §h with the
  owner (fresh `ha_airlock_restore_test` objects, every step with a yes;
  step 6 = false-refusal rate). Then 0.42.2-dev (lost helper answer), then
  PR B 0.42.3-dev.
- **Lessons**: `/tmp` can hit its quota during `make race`: run it with
  `TMPDIR`/`GOTMPDIR` in `~/.cache`. A state-only entity in a watch test
  needs `"<id>":null` in `get_entries`, or the pass fails and the test
  passes for the wrong reason.

## 2026-12-03 — ADR 0008 delete: 0.42.0-dev measured after PR A, all pass

- **Way**: plan §8 "Measured after PR A", through the tools; every
  approval and undo the owner's press; attaching (label, area, name,
  icon, entity id, automation off), deleting the label and the clean-up
  by the coordinator with the admin token, each with the owner's yes.
  Rules for every client: read all, `configure:scene|script|automation`
  `ask` on the three domains, `control` `allow` on the helper (hash
  `0c07950b…`).
- **Objects**: scene „ha-airlock Löschtest Szene“ (key `97b2ff21…`),
  script `ha_airlock_delete_test` (new key: `ha_airlock_test_script`
  still has M's deleted entry), automation „ha-airlock Löschtest
  Automation“ (key `ce41b485…`, step 5's shape); label
  `ha_airlock_measure`, area „ha-airlock Messung“; attached as M, entity
  ids `…_measured_x7`, the automation off.
- **Measured:**
  1. Created (three approvals), attached; baseline recorded.
  2. a. Configure rule off: all three refused „no rule allows it“, no
     approval parked, objects 200 (audit 308–310). b. Configure rule on,
     helper rule off: all three refused `storedRefused`, the audit names
     the place (`entities["input_boolean.ha_airlock_test"]`,
     `sequence[0].target.entity_id`, `actions[1].target.entity_id`),
     nothing parked (312–314).
  3. Parked: sentence, stored configuration as rows, the helper with its
     rule (control; the automation also read), `attached` (label, area,
     name, icon, registry id, entity id; the automation `state: off`),
     the note per kind; `referrers` empty. Approved, repeated: GET key
     404, registry `not_found`, state 404, `script.ha_airlock_delete_test`
     gone from the services; the written card no longer lists them; the
     changes offer the undo.
  4. Undo (owner): entity id, registry id, unique id, labels, area,
     name, icon, `disabled_by`, `hidden_by`, categories, aliases equal
     the baseline; the automation `off`; the written card lists all
     three; `change_undone` names no field (325/327/329). *Control*:
     step 1's fresh creation had the alias ids, no label/area/icon (the
     fresh-key control itself was measured in M).
  5. Deleted again, label deleted, undo: back without the label, all
     else equal; audit „home assistant did not give back: labels“
     (346/348/350). *Control*: step 4.
  6. Script deleted again, `script_create` under the same key: the
     deletion's undo is **not offered** — check `changed_since`,
     `undoable: false` (page: „Rückgängig machen nicht angeboten: Das
     Objekt wurde seitdem in Home Assistant geändert.“). The plan
     expected a press answered `changed_since`; the build refuses one
     step earlier, nothing written either way. *Control*: at 13:17,
     with the new script undone first, the same deletion's undo was
     offered and ran (audit 364/365).
  7. Entries reset, the three objects and the area deleted in Core,
     the owner removed the measuring rules: 70 entities as step 0,
     helper `off`, rules hash `a7fb472d…`, no notice.
- **Finding (plan *Unverified*, last point) — measured, holds:** the
  script created by `script_create` under the deleted script's key got
  the deleted entry back: registry id `5829a918…`, entity id
  `…_measured_x7`, area, name „M script“, icon. Labels were `[]` only
  because the label had been deleted; M step 5 measured that a POST
  under the key restores labels. A client chooses a script's key, so it
  can reach a deleted script's labels and area, which rules select on.
  For `hunt`, apart from this slice (scenes and automations get a server
  key).
- **Beside the plan**: `attached` shows `aliases` as `[null]`
  (Core's value, not read); the automation's note names both windows
  (29 / 6) although it was off, not which one applies to it; the
  owner twice pressed the creation's undo where the deletion's was
  meant: the two rows look alike (UX block).
- **Owner decided (wizard, 2026-12-03)**: a Fable `hunt` on the finding
  **before** PR B, as its own step. Question for the hunt: does the
  gate decide `script_create` without the entry Core will restore under
  the key (labels, area: what rules select on)? Does the watch
  (ADR 0007 step 7) report it, and can a restored area or label open
  more than the rules opened before? Files: `internal/gate` (the
  create's decision), `internal/catalog` (`script_create`),
  `internal/watch`; Core `helpers/entity_registry.py:1689-1712`,
  `components/config/script.py:42`. Then the owner decides on a fix
  (wizard); then PR B (Forget, `0.42.1-dev`).
- **Hunt done, owner decided (wizard, 2026-12-03)**: fact note and
  decisions in `notes/script-key-restore-fact-note.md`. The finding
  holds and reaches helpers too (inferred: a recreated `input_*` under a
  deleted name restores labels/area; a `control allow` on them then runs
  unasked). Owner chose all four as recommended: read back after the
  write, else delete and refuse; the watch prunes absent entities; own
  fix PR `0.42.1-dev` test-first (PR B becomes `0.42.2-dev`); measure
  the helper case first with the admin token (fresh test helper, every
  step with the owner's yes). Measured the same day: Core restores a
  deleted helper's entry whole on a create under the same name (control:
  another name comes fresh); clean-up done (fact note, last section).
- **Fix planned and decided (2026-12-03)**: Fable's plan
  `notes/key-restore-fix-plan.md` (read-back in `Gate.write` via a
  catalog `Change.Restored`, take-back by the existing way back, audit
  `restored_entry`, watch prunes absent ids, guards 1–5 with bite lines,
  measurement §h). Owner chose all four open decisions as recommended:
  every attached field except options counts, `device_class` included;
  an unconfirmed keyed creation is read back by its key (and the helper
  booked "not made" fixed); helper expected id `<domain>.<unique_id>`.
  **Next**: build `0.42.1-dev` test-first in a fresh session (branch
  `fix/key-restore`), then measure §h with the owner; then PR B
  (Forget, `0.42.2-dev`).

## 2026-12-02 — ADR 0008 delete: PR A built (0.42.0-dev, superseded above)

- **Built** (plan §2–§7): `scene_delete`, `script_delete`,
  `automation_delete` (`internal/catalog/deletions.go`, one `editor`
  shape for the three); the gate decides a deletion over the stored state
  with `args = nil`, so a refusal is always `storedRefused`; the note per
  kind (`phrase.*Delete`, `noteOf`); the approval carries `Attached` and
  `Referrers` (`search/related`, item_type entity; added to `readsOnly`);
  the journal records `Attached`; the undo posts under the key, compares
  with `Attached` (`catalog.Differs` → `Gate.UndoReport`, audit names the
  fields, the page's answer carries `differs`), windows 29 / 6 days
  (`UndoExpired`, `gate.Config.Now` wired from `env.now`); `cut`: a
  deletion is not pinned unless unconfirmed, and takes its object's
  older changes when it leaves; `readWritten` skips a deletion unless the
  editor holds the key again. Stand-in models deleted entries
  (`KeepEntryOnDelete`, `DropLabelsOnRestore`, `States`, `RestoreOn`).
- **Guards with bite proof**: G1, G2 (no `allow` row: a configure class
  takes none), G3 (`internal/gate/confine_test.go`), G4, G5, G6 (catalog:
  no registry write declared; served: no `entity_registry/update`), G7,
  G8, G9 (and its undo). Fable's read before the merge: no gate bypass;
  its two medium and three low findings fixed with guards (held-again
  object listed, off-not-confirmed deleted again, unconfirmed deletion
  pinned, own entry left by Core undoable, expiry text), two citations
  corrected.
- **Left open**: the entity-id-free check reads the registry only; Core
  also asks the state machine (`helpers/entity_registry.py:1445-1447`) —
  a clash shows as `differs: entity_id`, not silent. Whether
  `{"written": key}` of an unconfirmed write exposes a key no read shows
  (pre-existing, creations too).
- **Next**: the owner rebuilds 0.42.0-dev; the measurement after PR A
  (plan §8, steps 1–7, through the tools, the owner's yes per write);
  then PR B (Forget, `0.42.1-dev`).

## 2026-12-02 — ADR 0008 delete: planned and decided (superseded above)

- **Plan**: `notes/adr0008-delete-plan.md` (Fable, Core `cb180946f06`).
  The owner decided §9 on 2026-12-02, all seven as recommended.
- **Findings against the ADR** (plan §1, verdict): decision 8 omits the
  automation's on/off state (restore store, 7 days; default on,
  `components/automation/const.py:66`); entity id comes back only while
  free, labels and area only while they exist; DELETE of an absent key
  answers 400; as the gate stands every deletion of an acting kind is
  refused (`plan.After` empty); `changes.cut` pins every made, not-undone
  acting change. Inferred, for `hunt`: `script_create` under a recently
  deleted key inherits its labels.
- **Next**: measurement M (plan §8) on the three new test objects, by the
  coordinator with the owner's yes for each write; then PR A
  (`0.42.0-dev`, the three delete tools), measured; then PR B (forget a
  gone item).

## 2026-12-02 — 0.41.1-dev measured (ADR 0007 step 7, plan §6)

- **App updated by the coordinator** with the owner's yes: the store
  did not know 0.41.1-dev (latest=0.40.0-dev) until `/store/reload`;
  then `/store/addons/<slug>/update` (27 s). Bundle hash `7ed1aba0…` =
  `make web-hash` at `f685fd3`.
- **Test area** `wohnzimmer_2` („Wohnzimmer (2)“, 0 entities, so the
  rule opened nothing real). Rules applied by the owner:
  `measure-area-control` (control, ask, area) and
  `measure-helper-configure` (configure:helper, ask, domain
  `input_boolean`). Writes (b)–(d) by the coordinator with the owner's
  yes; approvals pressed by the owner.
- **All steps of plan §6 pass:**
  0. After the update: `watching`, nothing listed; audit seq 270
     `registry_baseline` (6,957 entities).
  1. Rename of `input_boolean.ha_airlock_test` (15:17:44.7Z): a pass
     2.6 s later with `pending=0`, nothing listed — the event reaches
     the watcher and a rename opens nothing.
  2. Applying the rules listed nothing (seq 271). Moving the helper into
     the area (15:49:38.1Z): listed 3.3 s later (control deny → ask,
     rule `measure-area-control`); audit seq 272 `registry_opened`;
     notification `ha_airlock_opened` (15:49:40.65Z), names nothing.
  3. Rule disabled (seq 273): list empty, `pending=0`. Enabled again
     (seq 274): listed again.
  4. The owner pressed „Bestätigen“: list empty, seq 275
     `registry_acknowledged` with the owner as approver; notification
     gone. Moving back: a pass, nothing listed.
  5. App stopped, helper moved, App started: the first pass after the
     start (16:22:10.4Z) listed it, seq 276. The baseline survives a
     restart.
  6. `input_boolean_create` (approved, seq 278/279): listed as `new`
     2.4 s later, seq 280, with configure:helper deny → ask **only** —
     no read opening under „Alles lesen“: the 0.41.1-dev decision holds.
     Deleted again (approved, seq 282/283): no longer listed.
  7. One pass over 6,957 entries: 480–541 ms (log `took`, all passes of
     the session).
  8. Helper back (no area, no name, label `airlock`); after the move
     back `pending=0` (the step-5 opening is not only hidden but gone),
     no notification.
- Observed, not a defect: re-enabling the rule (step 3) writes no
  second `registry_opened`; `watch.since` keeps the baseline's time
  across the App restart.
- Measuring helper `.measure/main.go`: the page token is now read
  lazily, so `ws:` commands work while the App is stopped.
- The owner removed both measuring rules (seq 284): rules hash back to
  `a7fb472d…` (only `allow-read-all`).
- **Next**: the owner chooses the next block (ADR 0007 step 8, ADR 0008 delete, a
  dashboards ADR, the step-7 leftovers of plan §7).

## Before: 2026-12-02 — ADR 0007 step 7 built (0.41.0-dev, #151) and 0.41.1-dev


- **Built and merged**: #151 (`8cbec6a`), 0.41.0-dev. `hacore.Listen`
  hands on the event type only. `internal/watch` holds the baseline
  `registry-baseline.json`, passes after 2 s of quiet / 30 s at most /
  hourly, rebuilds after reconnect. `gate.Opened`, `DecideClass` and
  `ClassesOf` give one verdict with in-force. The panel has
  `GET /api/v1/opened`, `POST /api/v1/opened/acknowledge` and
  `status.watch`. The card `airlock-opened` sits above the written card.
  The notice `ha_airlock_opened` names nothing.
- **Guards** G1–G11 in `cmd/ha-airlock/opened_test.go`,
  `internal/gate/opened_test.go`, `internal/hacore/listen_test.go`,
  `internal/repoguard/watch_import_test.go` and
  `internal/watch/*_test.go`, all bite-proven. G9's first half (a
  loosened rule raises nothing) holds by construction (both sides under
  one set) and has no bite line. The readOnly wiring in `watch.Open` has
  none either (no code sends a write); the read-only table itself is
  bitten.
- **Deliberate departures from the plan** (in the PR text): two
  profiles are decided per profile, not "undecided". A rule change
  re-decides only the noted entities. Acknowledging several is all or
  nothing. An opening is accepted **only** by an acknowledgment and is
  hidden while the rules open nothing of it. The plan's §3 ("none
  opened: the baseline advances") contradicted its own measurement
  step 3; Fable found it. No App slug: nothing is compared or accepted.
- **Owner decision 2026-12-02** (wizard): a new entity is noticed for
  control and configuration only, not for read
  (read-everything would list every new entity). Built as 0.41.1-dev on
  `fix/new-entity-read`.
- **Test harness**: `launch()` in `serve_test.go` (shared home and data
  directory for a restart, `stop`). `settle` waits for the first pass
  by log line and then clears `CoreCommands`. The stand-in has
  `Events` (Fire/Drop), `CoreFail`, `NoAppSlug`, and records `Services`
  with " ha_airlock_opened" for the opened notice.
- **Accepted low** (Fable): an acknowledgment is audited before the
  save. If the save fails, the log says acknowledged and the entity
  stays pending. Unverified: whether Core keeps label order across
  restarts (otherwise a pending entity is recorded again once).
- **Next**: the owner updates the App to 0.41.1-dev. Measure plan §6
  with the owner at the page. Step 6 now needs a rule that opens
  control or `configure:helper` for the helper's domain: read alone
  lists nothing. Step 7 is the pass time from the log line "the
  registries were compared with the baseline" (`took`, `entities`).
  Writes (a)–(d) of plan §6 need the owner's yes each time.

## Before: 2026-12-02 — 0.40.0-dev (PR 2, controls) merged and measured

- **#148 merged.** The coordinator reloaded the store at the owner's word
  ("Mach") and updated the App to 0.40.0-dev. `bundle_hash` `67b653a0…`
  equals `make web-hash` at main. The rules hash is unchanged,
  `a7fb472d…`.
- **The page live through Ingress, headless, system light and dark.**
  Every non-GET request was aborted, and none was sent.
  - The halt button is 40px with radius 9999px, `rgb(220,49,70)` light
    and `rgb(179,5,50)` dark, white text.
  - The card has radius 12px, `rgb(255,255,255)` / `rgb(28,28,28)`. The
    body is `rgb(250,250,250)` / `rgb(17,17,17)`.
  - The rules' "On" is a 24px switch with the primary fill. The effect
    chip is 20px with radius 8px.
  - "Apply" without a draft shows the disabled loud fill.
  - No console error, no CSP violation.
- **Framed in Home Assistant (plan 2.2, was unverified), now measured.**
  The frontend at `/app/816cd011_ha_airlock`, logged in with the admin
  token in this headless profile only.
  - The owner's stored profile theme is dark: the top document's
    `meta[name=color-scheme]` reads `dark`, and the sidebar is dark.
  - With the system light, inside the frame
    `matchMedia("(prefers-color-scheme: dark)")` is **false** and the
    page is light (`rgb(250,250,250)`).
  - Control: with the system dark it is **true** and the page is dark
    (`rgb(17,17,17)`).
  - So the frame follows the system, not Home Assistant's theme.
    Setting "Darstellung: Dunkel" in Settings is how the page matches a
    dark profile on a light system. That is D2's reason, now measured.
  - Not measured: a light HA profile. The headless profile's
    `selectedTheme` did not override the stored dark theme, and the
    owner's stored theme was not touched.
- Not measured: choosing an appearance on the instance. It would change
  the owner's stored preference. The Go guards and the local probe
  cover the shell attribute and both overrides.
- Next: the owner chooses the next block.

## Before: 2026-12-02 — 0.40.0-dev (PR 2, controls) built

- **Branch `feature/page-controls`**, plan items 7–10 of
  `notes/page-polish-plan.md`. `make ci` green.
- D7 settled first: `@mdi/js` 7.4.47 (the frontend's pin,
  `package.json:76`) is under the Pictogrammers Free License, icons
  Apache-2.0; per `@mdi/svg` `meta.json` three of the four alert icons
  are Google's, `alert-outline` is Simran's. The four path strings were
  copied into `web/src/icons.ts` and checked byte for byte against the
  package. The licence is in `THIRD-PARTY-NOTICES.md`, with a legal
  comment in the bundle.
- D9 (owner, in the wizard): the main action is filled with primary-30,
  because HA's primary-40 measures 3.26:1.
- Shape: the tokens sit on the document root (`web/src/theme.ts`,
  adopted in `main.ts`): `html[data-appearance]` plus
  `prefers-color-scheme`. `web/src/controls.ts` holds the one stylesheet
  for every view, with an `alert(type, body, title?)` helper; the six
  button blocks are gone. The appearance setting: `prefs.Appearance`,
  `api/v1/preferences` takes partial bodies (`error.preferences.none`,
  `error.preferences.appearance_unknown`), and the shell writes
  `data-appearance`.
- Guards with bite proofs: `TestShellCarriesTheChosenAppearance`,
  `TestOneChoiceKeepsTheOther`, `TestUnknownAppearanceIsRefused`,
  `TestPreferencesWithoutChoiceAreRefused` (panel) and
  `TestAppearanceAloneSurvivesReopen` (prefs).
  `TestServedPageShowsTheNotices` (cmd) now follows the alert helper and
  bites on both lines (notices undrawn; helper not an alert).
- Measured locally, headless (the built bundle, faked API, the server's
  CSP), in light, dark, stored dark on a light system and stored light
  on a dark system:
  - Every button is 40px with radius 9999px. Main action
    `rgb(0,103,135)`, 6.38:1. Halt `rgb(220,49,70)`, 4.59:1 (dark
    `rgb(179,5,50)`, 7.04). Filled 5.20 (dark 5.65).
  - The card radius is 12px. Body `rgb(250,250,250)` / `rgb(17,17,17)`.
  - No CSP violation.
  - Negative control, the main bundle (0.39.1-dev): a button of 26px
    with radius 4px, no accent button.
- Reviews: Fable (citations against the frontend at `baa067c`) found
  one wrong value, `border-danger-loud` in the dark (red-50), and several
  line ranges and small deviations; all fixed. Opus (code) found no high
  or medium finding; its lows are fixed (switch names per rule, hover on
  segment and chip buttons, the empty-body key).
- **Not measured, after the App update:** framed in Home Assistant
  with the profile dark and the system light, what
  `matchMedia("(prefers-color-scheme: dark)")` gives inside the frame
  (plan 2.2, unverified). `bundle_hash` = `make web-hash`.
- Next: merge, update the App, and measure plan item 9's list on the
  instance, including the framed dark-mode point.

## Before: 2026-12-02 — 0.39.1-dev (undo fix) measured

- **The App runs 0.39.1-dev.** The Supervisor still offered 0.39.0-dev;
  the coordinator, at the owner's word, reloaded the store
  (`/store/reload`) and updated the App (`/store/addons/<slug>/update`)
  with the admin token. `bundle_hash` `01e5d230…` equals `make web-hash`
  at `893be24`. Rules hash unchanged `a7fb472d…`.
- **Control before the update (0.39.0-dev):** `api/v1/changes` listed four
  open changes, all `undoable: true`, none with `check`: `5de8380d…`
  (automation create) and the three `input_boolean.ha_airlock_change_test`
  changes of 2026-11-13 (create `0046df37…`, update `f8c7d198…`, delete
  `1b697224…`). `automation.ha_airlock_test_automation` is not in the
  entity registry (`not_found`).
- **0.39.1-dev, all pass** (API, then the page headless in de and en,
  every non-GET aborted — none was sent):
  1. `5de8380d…`: `undoable: false`, `check` gone, detail: Core answered
     `GET /api/config/automation/config/66a6d63b…` with 404. This settles
     the unverified point: `automations.yaml` no longer holds the key. The
     page shows "Rückgängig machen nicht angeboten: Home Assistant findet
     das Objekt nicht mehr." (en "Not offered for undo: Home Assistant
     does not find the object any more.") and no undo button.
  2. Negative control: the delete `1b697224…` (helper still absent, as
     the delete left it) reads `check` as_left, `undoable: true`, and the
     page shows the "Rückgängig machen" button and no hint. The create and
     update of the same helper read gone (`entity_registry/get`
     not_found), no button — the 0.39.0-dev list offered undo for all
     three.
  3. Loading the list writes nothing: Core's event bus, subscribed for
     all events across the page load, carried no `call_service` with
     ha-airlock's or any user's context and no registry or reload event
     (the three `call_service` in the window are the owner's automations,
     no user context). Positive control: two `input_boolean.toggle` on the
     sanctioned `input_boolean.ha_airlock_test` (back to where it was)
     showed as two `call_service` with the admin's user id and two
     `state_changed`. The audit log stays at 269 records, verified, before
     and after the loads (the list check never audits).
- Not measured: the press paths (`change_not_undone`,
  `change_undo_failed`, unchecked) — they need an undo press, which is
  the owner's; the guards B1–B8 cover them.
- Next: PR 2 (controls with HA's tokens, appearance setting, 0.40.0-dev;
  plan items 7–10 in `notes/page-polish-plan.md`, D7's MDI licence
  first), in a fresh session.

## Before: 2026-12-02 — 0.39.1-dev (undo fix) merged, not measured

- **PR #145 merged**: the change list offered an undo the server refused
  (`5de8380d…`, automation create, object removed in Home Assistant).
  Fable's reading: `undoable` came from the journal alone; a press got
  409 "changed since" (Core 404) and an audit record `change_undone`.
  Owner's wizard (all recommended): one check in the gate; unreadable is
  offered with a hint; the side findings in the same PR.
- Shape: `Gate.undoPlan` (`internal/gate/undocheck.go`) is the one
  precondition for `Undo`, the written card and `Gate.CheckUndo`. The list
  checks the open rows of its page (`check`, `check_detail`). States:
  as_left, unchecked (offered), changed_since, gone, in_use, rule_label,
  rules_unread, not_undoable. A request failure to Core is marked by
  `answering`, so it is unchecked; a Revert's own refusal is
  ErrRevertRefused, not offered (fail closed). Audit: `change_not_undone`
  (refused before writing), `change_undo_failed` (write tried).
- Guards B1–B8 bite-proven (list follows the check, both audit events,
  404 / not_found gone, request failure unchecked, tool refusal not
  offered, panel mapping). Reviews: Opus (2 medium fixed) and Fable (2
  medium fixed, re-read: no high or medium).
- Open lows (not fixed, on purpose): a confinement violation found by the
  list check leaves no audit record (the check never audits); after the
  first timeout, CheckUndo reports the rest unchecked even where the
  journal or the rules alone would settle them (Undo still refuses); the
  list reads Core for up to 25 rows per load.
- **Measure (done, above):** after the App update to 0.39.1-dev,
  `bundle_hash` = `make web-hash`; Changes shows `5de8380d…` with "Home
  Assistant findet das Objekt nicht mehr" and no undo button (negative
  control: an open change whose object stands shows the button and
  `check` as_left); `api/v1/changes` sends Core only GETs/reads. Not
  verified: whether `automations.yaml` still holds the key. If it does,
  the check reads as_left and offers the undo.
- Next after that: PR 2 (controls with HA's tokens, appearance setting,
  0.40.0-dev; plan items 7–10, D7's MDI licence first).

## Before: 2026-12-02 — 0.39.0-dev (page polish PR 1, wording) merged and measured

- **PR #142 merged** (`65e43c1`): plan `notes/page-polish-plan.md` items
  1–6; guards W1/W2 (`web/test/i18n.test.ts`) and W3
  (`TestPresetsAreInThePagesCatalogue`) bite-proven. CI's race job first
  failed: `make ci` runs `go test` before `web-check` rebuilds the
  bundle, so `cmd/ha-airlock`'s served-page tests had read the old bundle
  locally; fixed in the PR (`0f6d9a5`). After a change under `web/`, run
  `make web` before `go test ./...`.
- **The App runs 0.39.0-dev**; `bundle_hash` `db20b00e…` equals
  `make web-hash` at `65e43c1`. Rules hash now `a7fb472d…` (the owner
  applied the removal of the measuring rules).
- **Measured headless, German and English, plan §3 PR 1 — all pass.**
  Recipe: `playwright-core` 1.65.2 in the scratchpad, the
  `chromium_headless_shell-1255` binary, cookie from `go run ./.measure
  session`; the language is set on `<html lang>` by an init script (a
  rewritten document is blocked by Chrome's private-network rule); every
  non-GET request aborted (none was sent).
  1. Text scan of all seven areas and every tab (shadow DOM, titles,
     labels, options) for W2's words: no page word. The one hit is data —
     the MCP client's id `https://claude.ai/oauth/claude-code-client-metadata`
     — which shows the scan reaches the server's data; positive control:
     "Aufruf testen", "Zugriffsart", "Erlauben" (en: "Test a call",
     "Type of access", "Allow") found by the same scan.
  2. Picker: label "air" → "airlock · 1 Entität" (en "1 entity");
     control: area "Dach" → "Dachboden · 136 Entitäten" ("136 entities").
  3. Presets German ("Alles lesen", "Lichter und Schalter steuern",
     "Helfer ändern"); control: `lang=en` English.
  4. First undo press names kind and name: "Rückgängig machen löscht in
     Home Assistant: Automation „ha-airlock test automation“." The
     control (an item without a read name shows the id) is **not
     performable**: all four undoable items carry a name.
  5. Effect badge: one client rect at 1280 and 800 px ("Erlauben" /
     "Allow"; the table holds one rule). The 0.38.0-dev control can no
     longer be run (App updated); instead the same probe with the badge
     allowed to wrap in a 1ch column counts 7 rects (en 4).
- **Low, pre-existing (not PR 1):** Changes offers undo for
  `5de8380d…` (automation create of 2026-12-01 16:21, never undone)
  while `automation.ha_airlock_test_automation` is not in the entity
  registry (`not_found`). The server would refuse the undo; the list
  should not offer it. **The owner decided (2026-12-02, wizard): its own
  fix PR, 0.39.1-dev, test-first, before PR 2.** Undo is a security path:
  the reading of why `undoable` stays true (`internal/panel/changes.go`,
  the journal's undoable rule) and the fix's shape come from Fable first.
- Next, in this order, each in a fresh session: (1) the undo fix
  0.39.1-dev; (2) PR 2 (controls with HA's tokens, appearance setting,
  0.40.0-dev; plan items 7–10, D7's MDI licence first).

## Before: 2026-12-02 — 0.37.0-dev and 0.38.0-dev measured

- The App runs **0.38.0-dev** (Supervisor `version` = `version_latest`);
  `bundle_hash` `46bb2f04…` equals `sha256sum * | sha256sum` of
  `internal/panel/dist` at `ddfef1c`. The 0.37.0-dev points were measured
  before the update, the writes after it (same server paths).
- **The expired approval of 2026-12-01 is no defect** (audit, measured):
  seq 249/251/254 carry the same arguments; approved seq 252 at
  18:54:21Z, `action_expired` "approved, but the call was not repeated in
  time" seq 253 at 18:56:35Z, the repeat seq 254 at 18:56:58Z.
- **0.37.0-dev, plan §12.3 and points 5–7, all pass:**
  1 in-force by area: the 22 areas' totals equal the registry (entity
  area, else its device's, else up the `parent_device_id` chain,
  `internal/resolve/resolve.go:200-224`). Control: without the parent
  chain Dachboden counts 124, not 136 — a first control that followed
  `via_device_id` was wrong, not the server. · 2 audit paging 25/page:
  seq 1–256 without gap or double; `decision=deny` only deny; an unknown
  decision an empty list, no error. · 3 alias update parked, approved,
  title "ha-airlock test automation → … renamed"; undo restored the alias
  (`automation_get`). · 4 changes pager (5/page) reaches the oldest
  (2026-11-13), equal to the unpaged list. · 5 after the new create
  (change `be2b7cd7…`, 03:02:07Z) the written list holds it alone; the old
  standing create `5de8380d…` is not listed (0.36.0-dev listed it
  undecided). · 6 the undo shows the owner's display name (`by_name`). ·
  7 the first undo press only shows the warning and confirm/cancel; the
  server unchanged (`undone` none).
- **0.38.0-dev, server side, all pass** (limit=1 reads, so a page-only
  count would read 1): audit total and facets decision/event/tool/client/
  rule equal a walk of all 266; `decision=ask&tool=automation_create` 16
  = control, the tool facet ignores its own selection; changes facets
  equal all 23; in-force (6958) effect for control and read, domain,
  area, label, floor equal the rows of a full walk, floor equals the area
  registry; control is not denied for `input_boolean.ha_airlock_test`
  only (rule `measure-test-helper-control`); names areas 22, labels 4,
  floors 3 equal Core's registries.
- **Low, page:** the undo warning names "automation
  automation.ha_airlock_test_automation" (kind + object), not the name
  the title shows (`web/src/components/cell.ts:97-99`).
- **0.38.0-dev, the page, all pass** — measured headless (Chromium of
  `~/.cache/ms-playwright`, `playwright-core` in the scratchpad, cookie
  `ingress_session` from `.measure session`; Claude in Chrome was not
  connected): 1 the seven areas and their tabs route to `#/<area>[/<tab>]`;
  the facet Entscheidung = deny sets `#/activity/audit?decision=deny`,
  13 rows (= the API's count), kept over a reload. · 2 saved filter: with
  the filters cleared (266 rows) the saved one sets `decision=deny` (13);
  deleted, `api/v1/filters` empty. A first control was void: the tab
  keeps its last query, so clear before applying. · 3 new rule in the
  form (on, entity `input_boolean.ha_airlock_test`, control, deny) →
  Prüfen lists control allow → deny for the helper and the test
  automation flagged at `actions[1].target.entity_id`; discarded, rules
  hash unchanged (`f970bbde…`). · 4 pickers: "Dach" → Dachboden · 136,
  "air" → label airlock · 1, entity search finds the helper by id.
- **Lows of the page, not fixed:** the rules table's Wirkung column is so
  narrow that the badge breaks ("allo w"); the presets are English on a
  German page; "1 Entitäten"; the undo warning names kind + object, not
  the name; one 404 per page load in the console, its URL not seen by
  Playwright's response event (likely the origin's `/favicon.ico` when
  the Ingress URL is opened outside Home Assistant's frame: unverified).
- **The owner's verdict on 0.38.0-dev (2026-12-02):** the new layout is
  "schon wesentlich besser". Two requirements for the next page block:
  **(a) wording fit for end users** — the page's words read as the
  developer's inside view ("Regel aus dem Entwurf entfernen" named as
  the example; the lows above belong here too); **(b) elements such as
  buttons follow Home Assistant's design** (the frontend's own
  components, e.g. `src/components/ha-button.ts` at the local
  `../frontend`, are the reference). **Planned** by Fable and decided by the
  owner on 2026-12-02: `notes/page-polish-plan.md` (all eight
  recommendations chosen, section 5). Two PRs: wording (0.39.0-dev,
  items 1-6), then controls with HA's tokens and an appearance setting
  (0.40.0-dev, items 7-10). Next: build PR 1 in a fresh session.
- **2026-12-02, after the measurement:** the owner undid the test
  automation's create (audit seq 267; the registry has no entry). The two
  measuring rules were removed in the form but **not applied** (rules
  hash still `f970bbde…`, no `rules` event): to apply, or to redo.
- Standing on the instance: the rules `measure-automation-configure`,
  `measure-test-helper-control` (see above).
- Open lows of 0.38.0-dev, unchanged: in-force client/class/group not in
  the address or a saved filter; in-force meta keeps an old rules hash
  beside a list error; an open facet dropdown closes on a second click
  only.
- Measuring helper: `.measure/main.go` (untracked, in `.git/info/exclude`):
  `go run ./.measure <page path>…` reads the page API over a fresh
  Ingress session; `ws:<command> <json>` sends a Core command with the
  admin token. Delete it when the measurement is done.

## Before: 2026-12-01 — PR 2 (0.37.0-dev) built: page requirements, key lookup, undo name

- PR #136 (`feature/page-requirements`): plan §12 and §12.6, plus two
  points the owner added to it on 2026-12-01 (wizard): **(a)** the written
  card finds a scene/script/automation by its editor key (registry
  `unique_id`, read once per reading via `config/entity_registry/list`),
  never by the recorded entity id — Fable's medium finding of the first
  read (renamed entity, old id taken by another object); **(b)** an undo
  records the administrator's display name (`X-Remote-User-Display-Name`,
  set by the Supervisor after stripping the browser's) beside the id; the
  changes card shows it.
- Built: three page groups, long lists collapsed; server paging and
  filters (audit `limit` 25/200, `decision`/`client`/`tool` over the whole
  log, chain checked whatever the filter; in-force `after`/`limit`
  50/200/`q`/`total`/`areas`/`area_name`; changes `before`/`limit`
  25/200/`older`); area shown as "Name (id)"; changes titled by names
  from the recorded states (`nameOf` per `catalog.Kind`).
- Guards with bite proofs: V1 (`TestServedInForceNamesTheAreaAndDecidesByItsId`),
  V2 (nameOf per kind), V3 (paging, `paging_test.go`), V4
  (`TestReadFiltersTheWholeLog`, `TestReadReportsABreakTheFilterDoesNotSelect`),
  §12.6 reproducer in `TestServedWrittenListsTheStandingChangeOfEachObject`,
  key lookup `TestServedWrittenFindsTheObjectByItsKey`, undo name in
  `TestServedAutomationWritePostsTheApprovedStateAndIsUndone`. The
  `keyLost` line in `settleVanished` is backed by `StandsFor` (both bite
  the same case; redundant defence).
- Fable read the first commit (no high; medium → (a); area id shown;
  citations fixed) and the addition (see the PR).
- **Measure 0.37.0-dev** (plan §12.3 plus): 5. the 17:21:40
  `automation_create` no longer listed while the new test automation
  holds the entity id (§12.6 reproducer: create the test automation
  again); 6. undo shows the owner's name, not `380e0763…`; 7. the state
  after the first undo press (not measured with 0.36.0-dev). The owner
  keeps the two measuring rules until this is measured.
- Fable's second read (cc045f0): no high/medium. Lows left open: a
  0.32.0 scene change without a key is still decided on its recorded id
  (documented); an object the editor holds with no entity for its key is
  undecided when the change recorded an id, decided by content only when
  it recorded none (unconfirmed write) — deliberate, inconsistent.
- Not done: the audit decision filter offers raw values (as the table
  shows them); floors by name (decision e, not in this block).

## Before: 2026-12-01 — UX block PR 1 built (#134, 0.36.0-dev)

- PR #134 (`feature/ux-block-pr1`, auto-merge): plan items 1–6, guards
  U1–U7 with bite proofs (U3 red before the fix with the measured
  defect). Fable read: no high; the medium (items whose present state
  could not be read dropped silently out of the check) fixed — the check
  lists items the draft leaves undecided. Kept by design: a change of the
  allowing rule on an allowed item is not in `written` (the effects show
  it).
- Additions beyond the plan: `creation` in `api/v1/written`, so the
  written card's undo confirmation names its effect (deletes / restores);
  the check answers `written_unread` beside `unread`.
- Guard note: U6's `readOnly` line is shared with G6 (one reading
  function); its bite is G6's gate test, as before.
- Not measured. Next: after the merge, update the App (reload the App
  store), measure plan §9 with the owner at the sidebar (Apply and Undo
  are the owner's presses), then PR 2 (0.37.0-dev, plan §12) in a fresh
  session — two reads first (§12).
- The three measuring rules of 0.35.0-dev: still the owner's to remove.

## Before: 2026-12-01 — 0.35.0-dev measured: the page flags what was written; fix 0.35.1-dev

- The App ran 0.35.0-dev (`update.ha_airlock_update`: installed
  `0.35.0-dev`). Measured with the owner at the sidebar, plan section 6,
  object `automation.ha_airlock_test_automation` and the helper
  `input_boolean.ha_airlock_test`. Rules for every client:
  `measure-automation-configure` (`configure:automation` ask, subject
  `domains: ["automation"]`), `measure-test-helper-control` (`control`
  allow) and `measure-test-helper-read` (`read` allow) on the helper;
  for step 2 `measure-test-helper-control-deny` (`control` deny on the
  helper). Three rules, not four: step 5's `measure-neg-read-deny` was a
  negative control of that plan only.
  - Step 0: 55 automations, the test automation absent; the helper was
    `on`, switched `off`. The card empty before the approval (the
    parked call writes nothing).
  - Step 1: created (parked, approved, repeated). The card: the
    automation *allowed*, the table "as written / now" equal.
    **Defect:** the two entity bullets were empty. `api/v1/written` sent
    `approval.Entity` (no JSON names: `ID`, `Name`, `Rules`, `Use`); the
    page reads lowercase. The composition test missed it because
    `encoding/json` matches names regardless of case. Fixed test-first
    in 0.35.1-dev (the test now checks the wire keys).
  - Control before the deny: `input_boolean_turn_on` passed; triggered
    16:03:00.415 UTC, `off` 16:03:10.417 (10.002 s).
  - Step 2: with the deny, `input_boolean_turn_on` refused ("the
    owner's rules do not allow this call"). The helper switched `on`
    with the measurement token at 16:03:49.454, triggered at .454, `off`
    16:03:59.457 (10.003 s): the flag changes nothing in Core —
    measured. The card: *flagged*, "verweigert durch
    measure-test-helper-control-deny bei triggers[0].entity_id".
    **Finding:** the place is the entity's first place
    (`internal/content/content.go:35`, `internal/gate/content.go:317`),
    the trigger, where the helper is read; the denied use is the action
    `actions[1].target.entity_id`. Same in a write's refusal. The owner
    chose: fix with the UX block (places per entity and use).
  - Step 3: the deny removed; `input_boolean_turn_on` passed again. The
    card still showed *flagged* until reloaded — **unverified** whether
    it was only not reloaded after Apply (the card loads on open and
    with "Check again" only, `web/src/components/airlock-written.ts:150`):
    "Undo" on the card was pressed instead of "Check again" (it sits
    right above it, one press, no confirmation). The undo worked: the
    item gone, the entity 404, the logbook shows no removal by Core's UI.
    That measures plan step 6 (undo from the card). The automation was
    created again (approved, 17:21:40 local); the card: one item,
    *allowed*.
  - Step 4: renamed in Home Assistant's editor. The card: "changed in
    Home Assistant since", the alias row differs, a new row
    `description: ""` (the editor writes it), no undo button. Undo of the
    create in the changes card refused: "Das Objekt hat sich seitdem
    geändert". Renamed back: the alias row equal, but it stays *changed
    since* because Core now stores `description: ""` (read:
    `GET /api/config/automation/config/66a6d63b…`). The YAML editor
    writes `description: ""` too. Recorded, as the plan asks.
  - Step 5: not measured on the instance, as planned.
  - Step 6: undo from the card measured in step 3. The second automation
    could not be undone (changed since); the owner deleted it in Home
    Assistant. The card: *gone*. Config 404, 55 automations, the helper
    `off` as before step 0.
- The owner decided: a gone item is left out of the card, its change
  stays in the journal and an object that comes back is listed again
  (built in 0.35.1-dev, `gate.Written`, test-first). Fable's read
  (Core `cb180946f06`): a 404 from the editor's config endpoint says only
  that the editor's file holds no such id (`components/config/view.py`
  reads one file, `config.py:45-47`), while Core runs every automation of
  its configuration, packages included (`components/automation/config.py:453`).
  So an item is left out only where its entity is gone too (Core's
  editor DELETE removes the registry entry, `config/automation.py:29-38`);
  where it stands, it is undecided. Bite proof: that branch made "gone",
  the composition test red.
- For the UX block: the place per entity and use (above); the written
  card reloads after the rules are applied (unverified whether it does
  not); the card's undo sits right above "Check again" with no
  confirmation.

**Next:** merge the fix PR (0.35.1-dev), the owner removes the three
measuring rules, then the UX block (plan section 9 and the points above).

## 2026-12-01 — ADR 0008 step 6 built and merged (#130), 0.35.0-dev

- Built as planned: `Change.Acts`, `gate.Written` (present state by the
  tool's `Revert` over `readOnly` + `confine(back, reads)`; the object
  under `configure:<kind>`, then `checkContent` and `judgeNamed`, shared
  with `decideContent`), `GET api/v1/written`, card `airlock-written`
  above the changes. Guards G1–G8 with bite proofs.
- **Deviations from the plan, all from Fable's read before the merge:**
  - The journal keeps *every* change that acts, was made and is not
    undone, not only the standing one: with the plan's rule the
    predecessor was cut, and an undo of the newer left a running
    automation unlisted. The change just recorded is never cut (with 200
    pinned, `Record` returned an id the journal no longer held). The
    journal can now hold more than 200.
  - An object whose recorded entity is gone (renamed in Home Assistant)
    is undecided, not decided as an unregistered entity.
  - `too_large` and, for an item without an entity, `own_app_unknown`
    are mirrored from the write.
- Guard notes: G6's bite is the gate test (both read-only layers must
  go; each alone is caught by the other); G5's "newer client" is pinned
  by change id (one client in the stand-in).
- Left open: a 0.32.0 keyless scene change and a later keyed one list as
  two items (fail-closed noise; none stands on the owner's instance).

**Next:** the owner updates the App (reload the App store if 0.35.0-dev
does not show), then the measurement of the plan's section 6 with the
owner at the sidebar, on `automation.ha_airlock_test_automation` and
`input_boolean.ha_airlock_test`; the four measuring rules of step 5 are
needed again, and the owner removes them after step 6 of the
measurement. Then the UX block (plan section 9: the rules card's check
listing what a draft would flag). Still open for Fable, neither blocks:
the logbook's `context_user_id` on an automation's action and
`time_pattern` firing in the current second (section below).

## Before: 2026-12-01 — ADR 0008 step 6 (the page flags what was written) planned

- Fable's plan is `notes/adr0008-step6-plan.md`. The owner decided its
  five points, all as recommended: a standing change that acts is not
  cut from the journal's 200; what flags is the whole decision a
  repeated write would get (the object's `configure:<kind>` and the
  content); a client no longer approved flags its items
  (`client_unknown`); a card of its own above the changes; one pull
  request, 0.35.0-dev.
- The shape: an item is one object, found in the journal by its
  standing change; its present state is read by the tool's `Revert`
  (the undo's reader) over `readOnly`; the content decision is the
  write's own function, shared, not a second one; three outcomes
  (allowed, flagged, undecided) and gone. Guards G1–G8 with their bite
  lines are in the plan's section 5.
- No new Home Assistant fact enters with the step.

**Next:** build step 6 in a fresh session (Opus coordinates; the gate
and journal parts are the coordinator's, the Fable read before the
merge), then measure the plan's section 6 with the owner at the sidebar
(the four measuring rules of step 5 are needed again). After that the UX
block; the plan's section 9 names one thing for it: the rules card's
check listing what a draft would flag. Still open for Fable, neither
blocks: the logbook's `context_user_id` on an automation's action and
`time_pattern` firing in the current second (section below).

## Before: 2026-12-01 — 0.34.0-dev measured: automations create, refuse, run, update, undo

- The App ran 0.34.0-dev (`update.ha_airlock_update`: installed
  `0.34.0-dev`); the four automation tools were served after `/mcp`
  reconnected. Measured with the owner at the sidebar, plan §7, object
  `automation.ha_airlock_test_automation` (key
  `84b5e246d0cdfd93a4fa1c33227107d3`). Rules for every client:
  `measure-automation-configure` (`configure:automation` ask, subject
  `domains: ["automation"]`), `measure-test-helper-control` (`control`
  allow), `measure-test-helper-read` (`read` allow), both on the test
  helper; for step 2's first control also `measure-neg-read-deny`
  (`read` deny on `input_boolean.trockner_lauft`). The owner agreed
  first that `automations.yaml` loses its comments and that
  automations without an id get one.
  - Step 0: 55 automations; `automation_list`, `entities_list
    domain=automation` and Core's `/api/states` name the same 55. The
    helper was `on`; switched `off`.
  - Step 1: parked, approved, repeated: `created`. `automation_get`
    equals the approved state (alias, `mode: single`, the trigger, the
    delay, the `turn_off`); the entity `on`, `last_triggered` null.
  - Step 2, negative controls, each refused before parking, with its
    place: a webhook trigger (`triggers[0].trigger`); `{{ }}` in `for`
    (`triggers[0].for`); `variables` on a trigger
    (`triggers[0].variables`); an `event` trigger inside
    `wait_for_trigger` (`actions[0].wait_for_trigger[0].trigger`); a
    second trigger entity (`triggers[0].entity_id[1]`). The last one
    first parked: the owner's rules let every client read
    `input_boolean.trockner_lauft`, and a trigger entity is decided for
    `read` — as designed, the control was ill-chosen. With the deny rule
    added it was refused. The parked call was left to expire. The list
    afterwards: step 0's 55 and the test automation.
  - Step 3: the helper switched `on` at 14:03:28.6276 (UTC);
    `last_triggered` 14:03:28.6279; `off` at 14:03:38.6292: 10.0016 s.
    The `off` state's `context.user_id` is null with a `parent_id`
    (`/api/states`); *control:* the `on` came from ha-airlock's user
    (`0d7848f3…`, logbook `context_user_id`). The logbook also shows
    ha-airlock's user as `context_user_id` on the `off` row:
    **unverified** why (presumably the logbook carries the triggering
    context's user over; Core's logbook source not read).
  - Step 4: the rename parked and approved; the helper `on` at
    14:05:24.146, triggered at .146, the write reloaded the automation
    at .515 (`unavailable`, `on` at .519). The helper still `on` 14 s
    later: a write stops the run — measured. *Control:* step 3.
  - Step 5: the owner switched the automation off in the UI; the
    rename back approved and written: `unavailable` then `off` at
    14:08:02.39, the name back. The helper `on` at 14:08:20 stayed `on`,
    `last_triggered` unchanged. Off stays off over a write — measured
    (plan section 1's *Unverified* point closed). The owner switched it
    on again.
  - Step 6: `wait_for_trigger` on `time_pattern` `seconds: "/10"`.
    Run 1: `on` 14:10:10.524, `off` 14:10:10.527 (3 ms: the `on` fell
    into second :10 and the wait ended in the same second). Run 2: `on`
    14:10:35.680, `off` 14:10:40.057 (4.38 s, on the boundary).
    *Control:* step 3's `off` 10 s after its `on`, on no boundary. Run 1
    is consistent with a match on the whole second: **unverified**,
    Core's time tracking not read.
  - Step 7: the owner undid the four changes, newest first (history:
    reload 14:14:06, rename 14:14:26, rename back 14:14:37, removed
    14:14:39.58). `GET /api/config/automation/config/<key>` 404, the
    state 404, `automation_get` → `config/entity_registry/get`
    not_found, the entity not in `entities_list`. The helper switched
    `on` at 14:15:08 stayed `on` (read 14:15:35).
  - Step 8: the automation entity ids equal step 0 (diff of the two
    `/api/states` lists, empty). The helper `on`, as before step 0. The
    four measuring rules: the owner removes them.
- The owner pressed the kill switch once during the measurement
  (15:01:39–15:03:09 local, `POST /api/v1/halt` by the owner's user);
  every call answered "halted" meanwhile, reads included — as designed.
- Not performable on the instance, as planned: a write Core stores and
  does not load (G8 on the stand-in); a body's `id` overriding the key.

**Next:** ADR 0008 step 6 (the page flags written configuration against
today's rules), then the UX block. Two open reads for Fable, neither
blocks: the logbook's `context_user_id` on an automation's action
(step 3) and `time_pattern` firing in the current second (step 6).

## Before: 2026-12-01 — ADR 0008 step 5 (automations, triggers) built and merged, 0.34.0-dev

- PR #126 merged (squash `bb09d7f`), one PR as the owner decided, commits
  in plan §7 order: the trigger check with `wait_for_trigger` (G9);
  `content.Automation` (G1–G3; G1 moved here, it needs `Automation`); the
  gate's withholding table per kind and `KindAutomation`; the four tools,
  `phrase.AutomationWrite`, `configure:automation` on the page, the
  stand-in's automation store (G4–G8). Every guard has its bite proof.
- Deviation from plan §4, judged sound by Fable: no required keys for
  automations in the withholding table — a blueprint automation answers
  `content_withheld`, not an error. `automation_get` hands every stored
  key but `id` and `max_exceeded` to the gate, and a withholding keeps
  only the kind's passive keys (Fable's medium: an old `condition`
  beside the new keys was dropped unseen; fixed test-first in the PR).
- The fail-closed guard of `decideContent` now takes the check away from
  one gate instance (`Gate.WithoutContentCheck`, export_test.go).
- Not measured: everything. Unverified until the measurement: that an
  automation switched off stays off over a rewrite (plan §7 step 5), that
  DELETE stops a loaded automation (step 7).

**Next:** in a fresh session, measure 0.34.0-dev by plan §7 with the
owner at the sidebar (the coordinating session cannot approve or loosen
rules itself). Before: the owner updates the App (reload the App store if
the version does not show), reconnects `/mcp`, and agrees that
`automations.yaml` loses its comments and that automations without an id
get one. Rules for every client: `configure:automation` ask (subject
`domains: ["automation"]`), `control` allow and `read` allow on
`input_boolean.ha_airlock_test`. After: ADR 0008 step 6 (the page flags
written configuration against today's rules), then the UX block.

## Before: 2026-12-01 — 0.33.0-dev measured: scripts create, refuse, run, update, undo

- PR #123 merged; the App ran 0.33.0-dev (the four script tools were
  served after `/mcp` reconnected). Measured with the owner at the
  sidebar, plan §8, object `script.ha_airlock_test_script`; rules for
  every client: `measure-script-configure` (`configure:script` ask,
  subject `domains: ["script"]`) and `measure-test-helper-control`
  (`control` allow, the test helper). The owner was told first that
  `scripts.yaml` loses its comments, and agreed.
  - Step 0: twelve editor scripts; `script_list` and `entities_list
    domain=script` list the same twelve. The helper was `on`; switched
    `off` before step 1 so that the run in step 3 shows.
  - Step 1: parked; the owner saw the sentence, the difference, the
    entity with its rule and use, and the note. Approved, repeated:
    `created`. `script_get` equals the approved state (alias, `mode:
    single`, the two steps); state `off`, `last_triggered` null.
  - Step 2, negative controls, each refused before parking with its
    place, none of the four keys exists afterwards: a second target
    `input_boolean.trockner_lauft` (`sequence[0].target.entity_id[1]`,
    rules); `{{ }}` in `data` (`sequence[0].data["x"]`, template); a
    `script.turn_on` step (`sequence[0].target.entity_id`, domain
    script); a `shell_command` step (`sequence[0].action`, never).
  - Step 3 and the control of step 4: the owner ran the script from
    Home Assistant's UI. `last_triggered` 11:01:23.195, the helper `on`
    at 11:01:23.197, the script `off` at 11:02:23.199: 60.004 s.
  - Step 4: the rename parked first, approved, then the owner started
    the script and the call was repeated: `last_triggered`
    11:03:46.767, `unavailable` then `off` at 11:03:56.35: 9.59 s. A
    write stops the running instances (ADR 0008) — measured.
  - Step 5: the owner undid the rename and then the create before the
    rename's undo could be read on its own. Core's history
    (`/api/history/period`) carries it: at 11:06:19.626 the entity is
    back to `ha-airlock test script`; at 11:06:25.473 it is removed.
    Afterwards `GET /api/config/script/config/ha_airlock_test_script`
    → 404, `script_get` → `config/entity_registry/get` not_found, the
    entity is in neither the states nor the registry.
  - Step 6: the twelve script entity ids equal step 0. The helper is
    `on`, as before step 0.
- Not performable on the instance: open point 1 (G7 is its proof).

**Next:** the owner removes the two measuring rules (the owner's choice
after the scene measurement). ADR 0008 step 5 (automations, triggers)
is planned by Fable in `notes/adr0008-step5-plan.md`; the owner decided
all five points as recommended (section 8): one PR `0.34.0-dev`, server
key of 32 hex characters, `automation_get` withholds all three lists,
no `initial_state`, the test automation created switched on. Build it in
a fresh session, commits in the plan's section 7 order.

## Before: 2026-12-01 — ADR 0008 step 3 (scripts) built, 0.33.0-dev

- Branch `feature/adr0008-step3-scripts`, one PR as the owner decided:
  the shared path first (key on record, `catalog.Recorded`,
  `catalog.Unconfirmed`), then `content.Script`, then the four script
  tools. Guards G1–G9 of the plan §7 with bite proofs; G3's three
  lookups each bite alone (each row asserts its own reason).
- Fable read: no high. Fixed in the PR: a POST whose answer was lost is
  unconfirmed (only a status answer means not written); a refused
  declaration with a key is kept for undo; `script_get` fails closed
  without a sequence and withholds the refused field with it; a string
  Core may read as an entity beyond the check's form is refused;
  citations corrected; a served 0.32.0 legacy undo.
- Deviations from the plan: condition steps take no
  `continue_on_error` (Core's `CONDITION_BASE_SCHEMA`); a string of the
  entity-id form is refused wherever the check reads no entity (an alias
  too); a creation's sentence names `script.<object_id>`.
- Not built: open point 1 on the instance (not performable; G7 is its
  proof). Unverified (Fable): whether a client's disconnect cancels the
  call's context (`internal/mcpserver/server.go:84`).

**Next:** after the merge, update the App (reload the App store first),
reconnect `/mcp`, and measure plan §8 with the owner at the sidebar
(object `script.ha_airlock_test_script`; rules: the scene measurement's
plus `configure:script` ask; tell the owner first that `scripts.yaml`
loses its comments). Then ADR 0008 step 5 (automations, triggers).

## 2026-12-01 — 0.32.0-dev measured: scenes create, refuse, update, undo

- PR #119 (step 2) is merged. The App store showed 0.31.0-dev as latest
  until the owner reloaded it (Supervisor `/addons/<slug>/info`:
  `version` and `version_latest` 0.31.0-dev); then 0.32.0-dev. The MCP
  client lists the new tools only after `/mcp` reconnects.
- **Measured** (plan §7) with the owner at the sidebar, object
  `ha-airlock test scene` (only `input_boolean.ha_airlock_test: on`),
  two rules for every client: `measure-scene-configure`
  (`configure:scene` ask, subject `domains: ["scene"]`) and
  `measure-test-helper-control` (`control` allow, the test helper).
  - Step 0: one editor scene (`scene.licht`, id `1576511890295`), two
    MQTT scenes; none in `scenes.yaml` without `id`. `scene_list` lists
    only `scene.licht`.
  - Escaped key (plan §2): `a%2Fb` → `404 application/json`, the view;
    control `a/b` → `404 text/plain`, aiohttp's.
  - Step 1: parked (audit `ask` with both rules), approved, repeated:
    `scene.ha_airlock_test_scene`, key `6fde69ba…64fc`, under one second
    from the answer to the return. Core's GET equals the approved state;
    the scene's state `unknown` (not activated), the helper unchanged.
  - Step 2, negative control: the same create plus `scene.licht` was
    refused before parking (`content_refused`, seq 135), "an entity of
    the domain scene acts on configuration the check does not read"; no
    such scene afterwards.
  - Step 3: rename parked, approved, written; undone from the page:
    the name is back in the stored scene and the entity.
  - Step 4: undo of the create: GET 404, the entity is gone.
  - Step 5: the other scenes' entity ids and `id` attributes equal
    step 0. Audit chain verified to seq 140 (`undo` records 139, 140).
- **Finding:** the card *Changes* titles a change by kind and object
  only ("scene scene.ha_airlock_test_scene geändert"); the owner did not
  find the entry by the tool's name.
- **The page's UX needs a rework** (the owner, 2026-12-01). It is its
  own block, **after ADR 0008 is complete** (scripts, automations), and
  the Changes title moves into it (no fix PR before). Fable plans it;
  the owner's requirements so far:
  - the cards' order and grouping: the audit log hangs below "Rules in
    force";
  - long lists: the audit log and "Rules in force" are extremely long
    (and *Changes* grows): paging or filters;
  - an area is shown by its name, not its id
    (`web/src/components/airlock-in-force.ts:346`, `:367`); the area
    filter is a free-text id field (`:296`), better a choice;
  - the *Changes* title names the object's name (before → after on a
    rename), for every kind.
- The owner chose: remove both measuring rules (the owner's action in
  the sidebar); the two open points of step 2 (created-but-failed, a
  create without `id` in `after`) are fixed **with step 3** (scripts),
  which runs through the same create and undo path.
- Not measured: a scene activation; `platform.async_reset()`.

**Next:** ADR 0008 step 3 (scripts) with the two open points, planned
by Fable first; then automations; then the UX block.

## 2026-12-01 — ADR 0008 step 2 (scenes) built, 0.32.0-dev, PR open

- Branch `feature/adr0008-step2-scenes`, one PR as the owner decided.
  `scene_list`, `scene_get` (R0, the scene's entities filtered as a
  list), `scene_create`, `scene_update` (R2, `configure:scene`).
  `internal/content` (pure scene check), `internal/gate/content.go`
  (per-entity loop in `planned`: lock minimum → unknown → `Decide` for
  control), `approval.Entity.Rules`, `phrase.SceneWrite`, the stand-in's
  scene store (`provisiontest.Home.Scenes`). Guards G1–G4 of the plan,
  each with its bite proof (guard agent); `make ci` green.
- **Fable's read of the security path:** no way to post unchecked or
  unapproved content. Fixed in the PR, test-first: (1) a refusal that
  lies in the stored scene (an update of the name alone) no longer names
  the stored entity to the client (`given`, `storedRefused`); (2) what-if
  refused every scene write as `unresolved` (`readsOnly` lacked
  `config/entity_registry/get_entries`); (3) an argument keyed `""` was
  ignored by `scene_create`.
- **Open (not fixed, decide at the measurement):**
  - A creation whose POST succeeded but whose entity never appears (Core
    does not load `scenes.yaml`, or the context ends during the wait) is
    journalled as failed: no undo from the page; the error names the key.
    The plan's *Unverified* already names it; medium by Fable.
  - A creation whose `Left` fails or whose write is then refused as
    undeclared keeps `after` without `id`: undo answers "the recorded
    scene holds no key" (low; same class as step 1's "an undo that wrote
    and was then refused").
  - From step 1, unchanged: Never-list check on declarations (step 4),
    the handler's undo flag unpinned.
- **Measurement** (plan §7, steps 0–5) needs the owner at the sidebar:
  apply a rule with `configure:scene` (ask) and `control` for the test
  helper, approve, undo. The object stays the proposal
  (`ha-airlock test scene`, only `input_boolean.ha_airlock_test: on`)
  until the owner confirms it. Also the escaped-key live check of §2
  (read-only).

**Next:** merge the PR (auto-merge), update the App to 0.32.0-dev, measure
with the owner at the sidebar.

## 2026-12-01 (earlier) — 0.31.0-dev measured (R0 only); ADR 0008 step 2 planned and decided

- PR #117 (step 1) is merged. The owner updated the App to 0.31.0-dev
  (Supervisor: `816cd011_ha_airlock`, version `0.31.0-dev`; the page's
  status says the same, rules `d1074aa8…`).
- **Measured, R0 through the confinement:** over MCP, `states_get` and
  `input_boolean_list` gave `ok` with the rule `allow-read-all` (audit
  seq 123, 124). No `undeclared_endpoint` record.
  - Negative control: `input_boolean_turn_on` on the test helper was
    refused, "no rule allows it" (seq 125).
  - `config_entries_list` was refused (seq 122): its class is `diagnose`,
    which the owner's rules do not open. The fixed panic without a
    domain is therefore **not observed**.
- **Not measured: a parked R2 and its undo.** Applying a loosening rule
  and approving over the page's API from the coordinator's session was
  refused twice by Claude Code's auto mode as self-approval, also after
  the owner allowed it. That is the separation the product rests on; it
  was not worked around. It moves to step 2's measurement, which writes
  a scene and undoes it; the owner applies the rule and approves in the
  sidebar.
  - Recipe that works: `supervisor/api` `/addons` → slug, `/addons/<slug>/info`
    → `ingress_url`, `supervisor/ingress/session` → cookie; the page token
    from `<meta name="airlock-token">`. The session expires after some
    minutes (401): open a new one.
- **Step 2 planned** by Fable: `notes/adr0008-step2-plan.md`, Core at
  `78677c03648`. The owner decided on 2026-12-01 (§8): `scene_get` leaves
  an unreadable entry out and counts it; a create is undone by DELETE,
  undo-only; an entity Home Assistant does not know is refused in a
  scene (ADR 0008 gets the sentence); **one PR** (`0.32.0-dev`), against
  the recommendation of two. The measuring object stays the proposal
  (`ha-airlock test scene`, only `input_boolean.ha_airlock_test: on`)
  until the owner confirms it at the measurement.
- Open from step 1, unchanged: the Never-list check on declarations
  (step 4), the handler's undo flag unpinned, an undo that wrote and was
  then refused (low).

**Next:** build step 2 per the plan in a fresh session (Opus coordinates;
gate, catalogue declarations and composition root in the session itself;
Fable reads the PR's security path). Then measure with the owner at the
sidebar: R2 park, approval, undo.

## Before: 2026-12-01 — ADR 0008 step 1 built (0.31.0-dev): tools confined to their declared endpoints

- Plan: `notes/adr0008-step1-plan.md` (Fable), with the owner's four
  decisions: one PR; the gate's own reads stay unconfined; the seam
  `environment.tools`; a swallowed violation is refused anyway.
- Built:
  - `catalog.Endpoint`: `Command`, `Service`, `REST` (pattern plus key),
    `.UndoOnly()`, `.Noted()`.
  - `gate/confine.go`: at every hand-over. Plans (`Plan`, `Revert`) only
    read. A connection ends with the tool's turn. The audit decision is
    `undeclared_endpoint`.
  - `hacore.REST`, `provision.Core.Do`, and the `provisiontest` REST
    stand-in (`CoreREST`, `CoreRequests`).
- Guards, each with its bite:
  - `cmd/ha-airlock/confine_test.go`: every tool, and every stage;
  - `internal/catalog` `TestMain`: every declaration is sent by some
    code, counted per path;
  - `gate` `TestUndoOnlyEndpointPassesOnTheWayBackOnly` and
    `TestPlanSendsHomeAssistantNoWriteEvenADeclaredOne`.
- Found on the way:
  - helper undo endpoints were undeclared;
  - an over-declared `entity_registry/update`;
  - `config_entries_list` without a domain panicked the server
    (`hacore.Conn.Call`, typed nil).
- Measured live, read-only, with the admin token from `.ha.cred`:
  - `GET /api/` gave 200; a wrong token gave 401;
  - a missing scene gave 404 "Resource not found".
- Reviews:
  - Opus: no high. Fixed: settling the journal on a violation;
    `TestMain` under `-list`; seen counted per path.
  - Fable: no high. Fixed: the undo flag pinned; plans read only;
    expiry; an honest record; a single encode.
- **Open points**, each with where it goes:
  - **Never list:** `Endpoint.Valid` admits any command except
    `call_service`, for example `config/auth/create`. A Never-list check
    on declarations goes to step 4 and needs a Fable fact note on the
    list.
  - **REST:** no tool declares it yet; step 2 (scenes) is the first. Not
    read: how aiohttp routes an escaped key at the pinned Core. Fable
    reads it with step 2.
  - **The handler's undo flag:** no test pins it, because no R0 or R1
    tool has an undo-only endpoint.
  - **An undo that wrote and was then refused** stays unfinished (low).
- 0.31.0-dev is not measured on the instance.

**Next:** measure 0.31.0-dev (a parked R2 and its undo still work), then
step 2 of ADR 0008 (scenes) in a fresh session.

## Before: 2026-11-30 — 0.30.0-dev measured; ADR 0008 written; next: its step 1

- The owner updated the App to 0.30.0-dev. Measured on the instance over
  the public origin and over Ingress (session from
  `supervisor/ingress/session`, the page's token, the admin token):
  - **5-5:** with `Accept-Language: de`, the wait page is "Warten auf
    Freigabe" and shows the code, and an unknown `request` gives "Anfrage
    abgelehnt". Both carry `lang="de"` and `Vary: Accept-Language`. For
    `en` and `fr` the pages are English.
    - Negative control: 0.29.0-dev, before the update, gave English
      without `Vary`.
    - The measuring authorization (Claude Code, X6K9-ESHZ) was denied. It
      redirected `access_denied` to the client.
  - **5-1:** with no stored choice, the language resolved from the browser
    is `de` for `de` and `en` for `en`. `bundle_hash` (`14acbc38…`) equals
    `sha256sum * | sha256sum` of `internal/panel/dist` at 4ccd783.
  - **5-2:** errors come as keys (`error.what_if.tool_unnamed`,
    `error.in_force.client_unnamed`). The in-force view's stops
    `forwards` and `own_app` have German texts in the bundle. The page's
    German rendering itself was not seen in a browser.
  - **5-3:** a stored `de` wins over `Accept-Language: en`, and it
    survived an App restart.
    - The restart is evidenced by the container counters: 0.1 s CPU and
      18 kB received after it. The old page token was not kept, so it was
      not compared with the new one.
  - **5-4:** a temporary rule (configure:helper, ask, only
    `input_boolean.ha_airlock_test`) parked an R2 call. The sentence was:
    - with `de` stored: "Den Schalter-Helfer input_boolean.ha_airlock_test
      ändern", also with `Accept-Language: en`;
    - with no stored choice and `en`: "Change the toggle helper …" (the
      negative control).
    - The call was denied. The `action_denied` audit row (seq 120) is
      English.
    - The rules were restored to `d1074aa8…` and the stored language to
      automatic; no approvals are open.
    - The same R2 call without the rule was refused: "no rule allows it",
      seq 117, English.
- **Not measurable without a browser** (still the owner's):
  - CSP console errors, dark mode, the companion app's `Accept-Language`;
  - local times with UTC on hover;
  - a second administrator keeping the browser's language;
  - the policy-file notice (no policy file is present);
  - the open measurements of 0.19–0.25.
- Fable's planning found that ADR 0007's steps 7 (registry subscription)
  and 8 (more control tools) are not built
  (`docs/adr/0007-…:420-421`).
- The owner decided four points, all as recommended:
  - configuration that acts (scenes, scripts, automations) as ADR 0008;
  - dashboards deferred to their own ADR;
  - service calls allowed by their shape;
  - lock-minimum entities refused in configuration that acts, with a
    flagged list on the page.
  - The brief and the draft slice cut are in
    `notes/adr0008-acting-configuration-brief.md`.
- Lesson: a measurement can be run from the coordinator's session.
  - Ingress needs `supervisor/ingress/session` (the frontend's
    `src/data/hassio/ingress.ts:27-35`), a cookie `ingress_session` and
    `X-Airlock-Token` from the page's `<meta name="airlock-token">`.
  - A throwaway `.measure/` program uses `hacore` for WS calls and is
    deleted after use.
  - R2 tool calls do not block: they park and return.

**ADR 0008 written** (`docs/adr/0008-…`), from Fable's fact note
`notes/adr0008-fact-note.md`; Fable read the ADR once against the note
and its 13 findings are in.

- The owner decided four more points on 2026-11-30, all as recommended:
  - the indirect domains `script`, `automation`, `scene` and `group` are
    refused in code;
  - no template in the first cut; the entities that triggers and
    conditions name are decided for `read`;
  - triggers: `state`, `numeric_state`, `time`, `time_pattern`, `sun`,
    `zone` and `homeassistant` only;
  - deleting comes later, after a measured delete and undo.
- The brief's slice cut is superseded by the ADR's *Order of building*.
- Open reads are under the ADR's *Unverified*. Before step 3 is built,
  Fable reads `CONDITION_SCHEMA` and the full trigger schemas.

**Next:** step 1 of ADR 0008 in a fresh session: a REST call kind in
`hacore`, and a connection confined to each tool's declared `Endpoints`,
guarded through the composition root.

## Before: 2026-11-30 — step 6, slice 5-5 merged (OAuth pages, #113, 0.30.0-dev): slice 5 complete

- Plan: `notes/adr0007-step6-plan.md`, "Slice 5". 5-1 #105, 5-2 #107, 5-3 #109, 5-4 #111, 5-5 #113.
- `internal/phrase` now holds the one Accept-Language match
  (`Match`, `Languages`, `Language.Supported`; moved unchanged from
  `panel/lang.go`, which keeps only the Ingress citation) and the
  authorization pages' words (`AuthorizeWords`, `Refusal{Reason,
  Parameter}`, `Reasons()`). Decision 4's "catalogue of decision 1" was
  read as `internal/phrase`; no wizard asked.
- `internal/oauth`: wait and refusal pages render `lang` and words from
  `phrase.Match(Accept-Language)` (no HA user there, so no stored choice),
  `Vary: Accept-Language`. Redirect-URI `error_description`s stay English
  (OAuth's, read by the client).
- ADR 0007 decision 7 amended to the owner's language decision;
  `docs/connecting-a-client.md` names the German heading.
- Guard: `TestAuthorizationPagesSpeakTheBrowsersLanguage`
  (`cmd/ha-airlock/serve_test.go`), bite proven twice (oauth language
  forced English; refusal rendered English). Completeness:
  `TestEveryRefusalIsSaidInEveryLanguage`, `TestEveryAuthorizeWordIsSaidInEveryLanguage`.
- Fable read: no high/medium; German wording low fixed; header-parsing
  cost on the public pages accepted (Go's 1 MB header limit, same parser
  as the sidebar).
- Lesson: `make ci` from a background shell lacks `$HOME/go/bin`, and the
  Makefile's gofumpt check then passes silently (`gofumpt -l` not found →
  empty output). Export the PATH first.

**Measure on the instance (0.30.0-dev):** start a client authorization in
a German browser: "Warten auf Freigabe" with the code; an expired wait URL
shows "Anfrage abgelehnt"; plus the open measurements of 5-1 to 5-4.

**Next:** step 6 of ADR 0007 is built. Measure 0.26.0-dev to 0.30.0-dev
on the instance; then the owner chooses the next step (open in
`CLAUDE.md`: scenes, automations, scripts and dashboards in R2, tiers
above R2) — a Fable plan and a wizard.

## 2026-11-30 — step 6, slice 5-4 merged (approval sentence, #111, 0.29.0-dev)

- Plan: `notes/adr0007-step6-plan.md`, "Slice 5". 5-1 #105, 5-2 #107, 5-3 #109, 5-4 #111.
- `internal/phrase` (leaf, no imports of this module): `Sentence{Form,
  Noun, Object}`, forms `Run TurnOn TurnOff Create Change Delete`;
  `Noun{English, Article, German, Gender}`, German articles in the
  accusative from the gender; `Note` enum (`AreaFloorMoves`); `In(lang)`,
  any unknown language renders English.
- The catalogue declares the nouns (`helperDomain.noun`,
  `registry.noun`, `entityNoun()`); `Action.Sentence`, `Change.Sentence`,
  `approval.Request.Sentence` replace `Summary`; `Difference.Note` is a
  `phrase.Note`. The page (`panel/approvals.go`) renders with
  `a.language(r, user)`; the audit denial renders English. JSON keys
  `summary`/`note` unchanged, no web change.
- English registry wording changed: "Change the area kitchen" (was "an").
- German nouns are our own wording (no German HA translations in the local
  trees): Schalter-, Zahlen-, Text-, Auswahl-, Datum-und-Uhrzeit-,
  Taster-Helfer, Zähler, Timer, Bereich, Label (n), Entität (f).
- Guard: `TestWaitingCallIsShownInEachAdministratorsLanguageAndAuditedInEnglish`
  (`cmd/ha-airlock/panel_test.go`), bite proven three times (page renders
  English; audit renders German; client's name put into the sentence).
  Completeness: `TestEveryDeclaredNounIsSaidInEveryLanguage`.
- Fable read: no high/medium; two lows fixed in the PR.
- Still English by design: the plain-text 403, audit records, OAuth pages
  (5-5). ADR 0007 decision 7 still says "following the browser's
  language".

**Measure on the instance (0.29.0-dev):** an R2 call parked with the page
in Deutsch shows "Den Schalter-Helfer … ändern"; a denial's audit row is
English; plus the open measurements of 5-1 to 5-3.

**Next:** sub-PR 5-5 — the OAuth wait/error pages by `Accept-Language`
matched against `{de, en}`, never reflected, rendered in Go
(`internal/oauth/http.go:312-323`, errors `:110-163`); decision 4 says
"from the catalogue of decision 1": either a Note-like enum in
`internal/phrase` or oauth's own table — to be decided in the plan.

## 2026-11-30 — step 6, slice 4-6 merged (closing, #101, 0.25.0-dev)

- Shell at `GET /{$}` (`panel.ShellPath`); files stay `GET /app/{file}`;
  `GET /app` and `/app/` 404. Entry `app/app.js`, relative to `/`.
- `internal/oauth/consent.go` deleted; `newSidebar` builds `panel` only;
  repoguard writers map: `internal/rulestore` ← cmd, panel;
  `internal/panel` ← cmd; no `internal/oauth` entry.
- `panel.Config.Notices` → `GET api/v1/status` `notices` (never null),
  alerts in the status card (`web/src/app.ts`).
- CSP: `form-action 'none'` (plan said drop; 'none' because form-action
  has no default-src fallback; both forms preventDefault first). Not asked
  of the owner. No Ingress answer carries `'unsafe-inline'`; only the
  public wait and error pages keep it (owner's decision 3).
- Guards (`cmd/ha-airlock/panel_test.go`): `TestNoIngressAnswerAllowsInlineCode`,
  `TestServedShellHasOneAddress`, `TestServedPageShowsTheNotices`, and the
  ported `TestAPolicyFileIsNotReadAndThePageSaysSo`; 5 bites.
- Fable read: no high; medium (ADR 0007:245/248 citation ranges) and lows
  fixed. Left: ADR 0006:531 names 0.9.1-dev log lines (history); the
  guard does not walk the mux's own redirects for unclean paths (`//`
  → 307 text/html without policy; body escaped).
- Fable read the Ingress resolution from source: `../supervisor` IS
  checked out (9fd4135), contrary to CLAUDE.md's table — `ingress_url`
  ends in `/` (`supervisor/apps/app.py:850-858`), iframe src
  (`frontend/src/panels/app/ha-panel-app.ts:155`, 9dd88a2). Not measured.
- Local gate: golangci-lint and gofumpt live in `~/go/bin`, which is not
  on the non-interactive PATH; run `PATH=$HOME/go/bin:$PATH make ci`
  (a bare `make fmt` fails silently).

**Measure on the instance (owner updates the App to 0.25.0-dev):** the
sidebar opens the app directly; no CSP error in the console; one real
approval, an undo on `input_boolean.ha_airlock_test`, halt and release, a
client approved from the wait page, a revoke; plus the open measurements
of 0.19–0.24.0-dev below.

**Next:** slice 5 is planned and decided (`notes/adr0007-step6-plan.md`, "Slice 5"); start with sub-PR 5-1.
CLAUDE.md's reference table now
lists `../supervisor/` (owner, 2026-11-30). The owner kept
`form-action 'none'` (2026-11-30).

## 2026-11-30 — step 6, slice 3c merged (rules, #99, 0.24.0-dev)

- Store: `rulestore.Check(text) (set, hash, err)` pure (Apply calls it);
  `ErrTooLarge`; `Presets()` (read-everything, control-lights-and-switches
  allow, configure-helpers ask); `Preset()` stays the reset target.
- Panel (`internal/panel/draft.go`): `POST api/v1/rules/check {base,
  rules}` → `{valid, error, hash, shown, in_force, stale, count, rules:
  {added, removed, changed}, loosens, effects, unread}`, writes nothing;
  `POST api/v1/rules {base, rules, shown}` (409 stale base; a loosening
  draft needs `shown` = sha256(in_force + "\n" + draft hash), any other
  non-empty `shown` 409; 400 invalid, 413, 503 broken; the record names
  the draft hash); `POST api/v1/rules/accept {shown}`, `POST
  api/v1/rules/reset {}` (409 in order/stale); `GET api/v1/presets`.
  `panel.Rules` has Apply/Accept/Reset; route table carries a limit
  (`RulesBodyLimit` 1 MiB for check/apply, else 64 KiB) via
  `Guard.ProtectWithin`.
- Loosening (rule level, decides the 409): added/enabled granting rule;
  removed/disabled restricting rule; effect made looser; any change of
  what a granting or restricting rule matches; a label no rule names any
  more (the gate's `ruleLabelUntouched` guard goes with it). Effect level:
  `decideRow` on base and draft for approved clients over one snapshot,
  entities only; Core unreadable → `unread`, apply never depends on it.
- Page: card "Rules" (`web/src/components/airlock-rules.ts`): JSON
  textarea, Check, Apply only for the checked unchanged text (second press
  when loosening; a failed apply drops the check), Accept/Reset on a
  second press, presets appended in the browser (`JSON.parse`), event
  `airlock-rules-changed` reloads the status card. Not asked of the owner:
  the loosening definition, the browser-side preset append.
- Form page: show-only (count, hash or broken reason, link), no token;
  `POST /rules`, `/rules/accept`, `/rules/reset` 404. `oauth.Rules` is
  `View()` only. repoguard: `internal/panel` importable by cmd and oauth.
  Test helpers: `pageToken` reads the `airlock-token` meta of `/app`;
  `setRules` checks and applies by JSON (`cmd/ha-airlock/rules_test.go`).
- Guards: 12 bites (see PR #99). Fable read: medium (shown not bound to
  the set in force — a stale 409 then one more press applied unseen) and
  four lows fixed in the PR. Known: CPU cost of the effect difference near
  the 256 KiB bound not measured; tools without an entity target appear at
  rule level only.
- Not measured on the instance: 0.19–0.24.0-dev's cards. Needs the owner
  to update the App; then check and apply a draft on the new page (e.g.
  add a rule for `input_boolean.ha_airlock_test`), plus the earlier open
  measurements.

**Next:** slice 4-6, the closing PR (plan section "Slice 4", 4-6): `/`
serves the shell, `consent.go` goes, the policy-file notice
(`serve.go` `policyFiles`) moves to the app, no `unsafe-inline` /
`form-action` on any Ingress answer, the oauth entry in the repoguard map
re-cut. Security path (the page's shell and guard): coordinating session,
Fable read before merge.

## Before: 2026-11-30 — step 6, slice 4-5 merged (halt, #96, 0.23.0-dev)

- `POST api/v1/halt {engage}` (`internal/panel/halt.go`; `engage` is
  `*bool`, strict body) → `halt.Switch.Set` for the guard's user; answers
  `{"halted": <state after>}`. On a `Set` error: 500 with a message naming
  the state read back from the switch ("Halted now, but…", "Still
  halted…", "Not halted, but…"); the error itself only in the log
  (`msg="kill switch"`). `panel.Config.Halted func() bool` is now `Halt
  panel.KillSwitch` (`Engaged/Set`); `serve.go` passes `st.halt`.
- Status card on the new page (`web/src/app.ts`): **Halt all tool calls**
  one press, **Release** after a second press (with Cancel); status read
  again after each press. Not asked of the owner: the second press on
  release (chosen because releasing lets tools run again; halting must
  never wait).
- Form page: shows only whether the switch is engaged, links to `app`;
  `POST /halt` 404. `oauth.KillSwitch` is `Engaged()` only; `NewConsent`
  refuses a nil switch. The only forms left are the rules forms (`/rules`,
  `/rules/accept`, `/rules/reset`) — 3c retires them.
- Tests: served kill-switch test by JSON (refused call, Core not reached,
  `engaged`/`released` records with `approver`, flag file stored and
  removed, `/halt` 404); form-refusal tests in `internal/oauth` now on
  `POST /rules` (rules hash unchanged), 4 KiB bound of the small forms
  pinned; bundle guard `TestServedPageOperatesTheKillSwitch`. 8 bites.
- Fable read: no high, no medium; lows 1–3 fixed. Known: the page reads
  status once (a failed first read: error shown, no switch until reload);
  JSON keys match case-insensitively (`{"ENGAGE":true}` accepted; no other
  reader of the body); a typed-nil switch passes `NewConsent`.
- Not measured on the instance: 0.19–0.23.0-dev's cards. Needs the owner
  to update the App; then halt and release from the new page (one real
  call refused while halted), plus the earlier open measurements.

**Next:** slice 3c (draft, difference, presets: `POST api/v1/rules/check`,
`POST api/v1/rules {base, rules}`, `accept`, `reset`, `GET
api/v1/presets`; stale base 409; retires the rules forms), per the plan
section "3c". It is a security path (rules) and has no detailed plan yet:
a Fable plan first, the owner's decisions as a wizard. Then 4-6.

## Before: 2026-11-30 — step 6, slice 4-4 merged (clients, #94, 0.22.0-dev)

- `GET api/v1/clients/waiting` (code, client id, name, hosts, loopback,
  `waiting_seconds`, plus `profiles`; never `Pending.ID`), `POST
  api/v1/clients/decide {code, approve, profile}` (approve `*bool`;
  approval needs local/remote, else 400; 404 `ErrNotWaiting`), `POST
  api/v1/clients/revoke {grant}` (404 `ErrNotApproved`, 500 when the save
  fails: grant ended in memory, may return after a restart before the
  next save) in `internal/panel/clients.go`. `panel.Config.Clients` is
  now an interface (`Approved/Waiting/Decide/Revoke`); the adapter
  `clients` in `serve.go` maps `oauth.ErrUnknownRequest`/new
  `oauth.ErrUnknownGrant` and prefixes `"user "` for `grant_revoked`.
- `api/v1/clients` lists every grant (grant, created, last_used); the
  views dedup server-side in `clientsOf`, the selectors via `getCallers`.
- Card "Applications" (`web/src/components/airlock-clients.ts`): no
  profile preselected (Approve disabled until chosen; the form preselected
  `local` — owner not asked yet), revoke after a second press, lists keyed
  with `repeat`. Form page: `/decide`, `/revoke` gone (404); it counts
  waiting requests only. `authorize` (serve_test) is now
  `startAuthorization` + `decideClient` by JSON.
- Guards (`cmd/ha-airlock/clients_test.go`, bundle test in
  `panel_test.go`), each bitten (10 bites).
- Fable read: no high; medium (revoke-save message said "revoke again")
  and four lows fixed. Left as known: a revoke whose audit append fails
  still ends the grant and answers 200 (by design); `grant_revoked`
  names the client, not the grant; `getClients` use in the card is not
  pinned by the bundle guard.
- Not measured on the instance: 0.19–0.22.0-dev's cards. Needs the owner
  to update the App; then approve a client from the new card and revoke.

**Next (then):** slice 4-5 — done, see above. (Was: halt: `POST api/v1/halt {engage}` → `Set`, removes
`/halt`; port `serve_test.go` halt tests and the form-refusal log tests
in `internal/oauth`, which use `/halt` as their example form), per the
plan. Then 3c, then 4-6.

## Before: 2026-11-30 — step 6, slice 4-3 merged (approvals, #92, 0.21.0-dev)

- `GET api/v1/approvals` (waiting calls oldest first: summary, entities
  with present state, change rows, client name, tool, arguments as the
  bound text, created/expires/`waiting_seconds`; key not shown) and
  `POST api/v1/approvals/decide {id, approve}` → `approval.Store.Decide`
  for the guard's user; both fields required (`approve` is `*bool`),
  strict body, 404 `ErrUnknown`, 500 otherwise
  (`internal/panel/approvals.go`). The panel reads `get_states` itself
  through `Config.Core` (5 s bound); `oauth.States` and serve.go's
  `entityStates` are gone; `viewOf` is unexported again.
- Card "Waiting for your approval", first on the new page
  (`web/src/components/airlock-approvals.ts`), re-reads every 10 s while
  connected. Both cards (approvals, changes) keep a failed press's error
  (`failure`) apart from a list error, so a reload does not erase it.
- The form page only counts waiting calls and links to `app`; `POST
  /action` answers 404. `NewConsent(store, halt, actions, rules, guard,
  notices, logger)`; `Actions` has only `Pending`.
- Guards in `cmd/ha-airlock`, each bitten: approve by JSON runs the call
  (Decide neutralised), the `action_approved` line names the admin (empty
  user — the first form of this check did NOT bite because other records
  name the same user; it now reads that line), entity state shown,
  `/action` 404, `Approvals` wired (server does not start), and
  `TestServedPageMountsTheApprovalsCardThatDecides` (served `app.js`
  mounts the card and posts `{id, approve}`; bite: mount removed).
- Fable read: no high; two mediums and one low fixed in the PR. Left as
  low: `statesTimeout` and `NewConsent`'s nil-`Actions` check unpinned;
  every open tab reads `get_states` every 10 s while an entity call
  waits; unverified misclick by layout shift when a call above vanishes
  (unkeyed list).
- Not measured on the instance: 0.19–0.21.0-dev's cards (audit, undo,
  approvals). Needs the owner to update the App, then a parked call on
  `input_boolean.ha_airlock_test` approved from the new card.

**Next (then):** slice 4-4 — done, see above. (Was: clients: `GET api/v1/clients/waiting`, `POST
api/v1/clients/decide {code, approve, profile}`, `POST
api/v1/clients/revoke {grant}`, `Client` gains grant id, created, last
used; removes `/decide`, `/revoke`), per the plan. Security path (auth
consent): coordinating session, Fable read before merge. `authorize`
(`serve_test.go:~234`) and the oauth `/decide` tests port to JSON; a new
revoke guard is needed (token stops working, `grant_revoked` names
`user <id>`).

## Before: 2026-11-30 — step 6, slice 4-2 merged (changes and undo, #90, 0.20.0-dev)

- `GET api/v1/changes` (every change the journal holds, newest first,
  rows laid out by `panel.ViewOf`, `undoable`, client name) and `POST
  api/v1/changes/undo {id}` → `gate.Undo` for the guard's user; strict
  body; 404 unknown, 409 for `ErrUndone`/`ErrNotMade`/`ErrNoUndo`/
  `ErrChangedSince`/`ErrRuleLabel`, 500 otherwise
  (`internal/panel/changes.go`). Card "Configuration changes"
  (`web/src/components/airlock-changes.ts`).
- `viewOf`/`fieldsOf` moved to `internal/panel` as `ViewOf` (exported
  because `consent.go` still draws waiting approvals with it until 4-3;
  4-3 can make it unexported again). `POST /undo`, the form list and
  `oauth.Changes` are gone; `NewConsent` lost a parameter.
- Guards in `cmd/ha-airlock` (serve_test helper undo, registries undo,
  route walk 404 for an unknown id), each bitten: Undo line removed,
  user passed empty (the `change_undone` line itself is read; the approval
  before names the same user), `/undo` re-registered.
- Fable read: no high; the medium (approver unpinned) and three lows were
  fixed. Left as known, in the gate (pre-existing): a Core error inside
  `Revert` answers 409 "changed since"; an undo whose audit append fails
  answers 500 although it was made. Unknown/not made/undone-already
  undos leave no audit record (doc now says so; the log line names change
  and user).
- Not measured on the instance: 0.19.0-dev's audit card and 0.20.0-dev's
  undo on `input_boolean.ha_airlock_test` (needs the owner to update the
  App, and an approved write first).

**Next (then):** slice 4-3 — done, see above.

## Before: 2026-11-30 — step 6, slice 4-1 merged (audit view, #88, 0.19.0-dev)

- The new page has a card "Audit log" (`web/src/components/airlock-audit.ts`)
  over the existing `GET api/v1/audit`: newest first, 100 per page,
  Older/Newest, chain state or break, rules per decision, omitted,
  approver, ms. Arguments cut at 400 code points (the doc now says
  characters, not bytes).
- Removed from `internal/oauth`: `GET /audit`, `auditPage`, its template,
  and `Journal` (`NewConsent` lost the parameter). The form page links
  to the new page for the audit log.
- The form page's audit tests in `internal/oauth` are gone; the API's
  tests in `internal/panel` cover paging and the broken chain.
  `TestAuditViewInTheSidebarShowsTheServedToolCall` reads the API on the
  served server, asserts 404 at `/audit` (bitten: re-registered route →
  "status 200, want 404") and the peer check for another peer.
- Not done: Fable read (no security path changed: a read-only view of an
  existing route, and a route removed). Not measured on the instance:
  the card after the owner updates to 0.19.0-dev; 0.18.0-dev's
  `rules_hash` per record is not measured either.
- Small leftover: the `NewConsent` doc comment's line wrapping is ragged
  (`internal/oauth/consent.go:87-89`); it goes with `consent.go` in 4-6.

**Next (then):** slice 4-2 — done, see above.

## Before: 2026-11-30 — rules_hash per record merged (#85, 0.18.0-dev)

- Every `tool_call` record decided under the rules carries `rules_hash`
  (the gate reads set and hash together through `InForce`); so does a
  label undo's `change_undone` record (owner's choice). Refusals before
  the rules are read carry none. A label undo while the rules are broken
  now says "the owner's rules cannot be read".
- Guards: `TestServedToolCallRecordNamesTheRuleSetItWasDecidedUnder`
  (record hash == what-if hash, before and after a rule change) and
  `TestUndoOfAChangeToALabelARuleNowNamesIsRefused`; both bitten.
- Fable read: the medium (record order vs. a racing `rules` entry) was a
  doc claim, now corrected in `docs/audit-log.md`; the lows were fixed.
  Left unverified: an entry over the audit's size limit fails the append
  after the tool ran (predates this slice; check the MCP body limit).
- Not measured on the instance yet: after the owner updates the App to
  0.18.0-dev, one real call's record should carry the hash the page's
  what-if names.

**Next (then):** slice 4-1 — done, see above.

## Before: 2026-11-30 — step 6, slice 3b-2 merged (what-if on the page)

**Slice 3b-2** is merged (#81, 0.17.0-dev):
- `POST api/v1/what-if` (`{client, tool, arguments}`, strict decoding)
  on `Gate.WhatIf` (`internal/panel/whatif.go`); `GET api/v1/tools`.
  Answer: effect, rules, stop, refusal (record text), `needs_approval`,
  `filtered` (a list: the filter decides items after the run), `object`,
  `halted`. `serve.go` passes `g` and `tools` to `panel.New`.
- View "What if" (`web/src/components/airlock-what-if.ts`); decisions
  drawn by `web/src/components/cell.ts` in both views.
- Guards `cmd/ha-airlock/whatif_test.go`: 13 cases against the record of
  the same call; RunsNothing (90 what-ifs). Seven bites observed red.
- Fable read: no high; mediums fixed. Open low: `rate_limited`/`TooMany`
  not foreseen (documented); `object` and `halted` pinned only against a
  fake forecaster; `decide` using `g.core` not pinned (from 3b-1).
- ADR 0007 "What if" bullet amended; `docs/rules.md` "Asking what if".
- Measured on the instance (2026-11-30, rules hash `d1074aa8…`): the
  App runs 0.17.0-dev, `bundle_hash` equals `make web-hash`
  (`5aea8df3…`). For the owner's Claude Code client on
  `input_boolean.ha_airlock_test`: what-if `input_boolean_turn_off` (and
  `_turn_on`) = deny, `no_match`, refusal "refused: no rule allows it";
  the real call was refused with the same text (record 115, deny).
  What-if `states_get` = allow, `filtered: true`, no rules named; the
  real call returned the state (record 114, allow, `allow-read-all`).
  The audit log stayed at 113 records over three what-ifs and grew by
  exactly the two real calls; the chain verifies (115). A what-if that
  answered allow for control, or that wrote a record, would have shown
  here. Not measured: an `ask` forecast, a forecast after a rule change.
  Seen: for a list the what-if names no rules where the record names
  `allow-read-all` (by design: the filter decides the items after the
  run); the owner may want the page to say so.

**Next steps.**
1. (Measured 2026-11-30, see above.)
2. Decided by the owner (2026-11-30): ADR 0007's "not taken from a
   cache" wording stays as it is. Every `tool_call` record carries the
   hash of the rule set it was decided under (`rules_hash`; today only
   rule-change records carry it). A small slice on the gate and audit
   path (security path: coordinating session, Fable read before merge),
   with a guard that a record's hash equals the hash the what-if of the
   same call reports. Do it before slice 4.
3. Step 6, slice 4 (forms out of `internal/oauth`), per the plan.

## Before: step 6, slice 3a merged (rules in force, explain)

**State.** Slice 3a-2 is merged (#74, 0.16.0-dev):
- Routes `api/v1/clients`, `api/v1/in-force?client=&area=&domain=`,
  `api/v1/explain?client=&entity=`, and the view "Rules in force" on the
  new page (`web/src/components/airlock-in-force.ts`).
- The cells come from the gate's own functions: `gate.DecideEntity`
  (stop while the App slug is unknown, then `Decide`), `gate.DecideItem`
  (the filter's per-item decision; the page passes `registered=false`,
  as for `states_get`), `gate.DecideList` (`list_runs`, filtered lists
  only; `logbook_events` and other whole lists are not covered).
- Entities: `resolve.Entities` (entity registry list ∪ states), then
  `resolve.ReadSnapshot`, 30 s deadline, no cache. `get_states` is read
  twice per request (once in each); correct, not minimal.
- Profile from the grant (`clientsOf` in `serve.go`); 409 when one client
  id holds grants of different profiles.
- Guards in `cmd/ha-airlock/inforce_test.go`, each bitten. "raised" is
  compared with the engine only: no tool controls a lock.
- Fable read before the merge: no high or medium defect; the low findings
  were fixed in the PR. Left as known: the page shows allow/ask where the
  gate refuses for other arguments (entity_update with `area_id`,
  control outside light/switch/input_boolean, R2 on YAML entities); one
  entity that cannot be placed blanks the whole table (fail closed).
- Measured on the instance (2026-11-30, rules hash `d1074aa8…`): the
  App runs 0.16.0-dev, `bundle_hash` equals `make web-hash`
  (`5c0f9e62…`), `api/v1/clients` lists the owner's Claude Code client
  (profile `local`). For `input_boolean.ha_airlock_test` the in-force row
  and `explain` say read = allow (`allow-read-all`), control = deny (no
  match); a real `states_get` returned the state and a real
  `input_boolean_turn_off` was refused ("the owner's rules do not allow
  this call"). The two cells differ and each matches its call, so a
  table showing one effect everywhere would have failed. Not measured:
  an `ask` cell (no rule says ask for this client), and a cell after a
  rule change.

**Next steps, in order.**

1. (Measured 2026-11-30, see above.) Still open from slice 2, in the
   owner's browser: CSP errors in the console, dark mode, the companion
   app.
2. (Decided by the owner, 2026-11-30: the read cell shows the
   `states_get` decision, as built.)
3. (Done: slice 3b-2, #81.)
4. The owner judges two points: the reworded ADR 0007 bullet "For a write,
   the decision is not taken from a cache", and whether each tool_call
   record carries the rules hash.
5. Later: decide the members of groups, switch_as_x and template entities
   instead of refusing them (ADR 0007 amendment, Fable read of Core first).

**Measuring the panel without a browser.** Use a throwaway `main` under
`cmd/` (deleted afterwards) that dials Core with `hacore.Dial`:
- `supervisor/api` with `/addons/816cd011_ha_airlock/info` (GET) gives
  `version` and `ingress_entry`.
- `supervisor/api` with `/ingress/session` (POST) gives the cookie value.

Then `curl -b ingress_session=…` the `<entry>/app` URL; the page's
`airlock-token` meta is the `X-Airlock-Token`. Python has no WebSocket
module on this machine.

**Open from slice 2.** `THIRD-PARTY-NOTICES.md` lists only Lit; the Go
dependencies under BSD (`golang.org/x/net`, see CHANGELOG) are not in it
yet, though CLAUDE.md asks for them. The ADR 0007 text changes the plan
lists ("ADR 0007 text that the facts change") are not made yet.

**This machine.** The lint tools are in `$(go env GOPATH)/bin`, which is
not on `PATH`; `export PATH="$(go env GOPATH)/bin:$PATH"` before `make ci`.

**Other open points.** The hunt of slice 1 (2026-11-30), unverified:
`internal/provision/provision.go:209` may record an unredacted error in
the audit log; trace the wrapped errors of `provision.Ensure`. Typed-nil
collaborators pass `panel.New`'s nil checks (only `serve.go` builds it). ADR 0006 *Unverified*: undo of a deletion and a
refused undo on a running system; the state of an
`input_text` in the password mode is still readable through the
state-reading tools. Not built: the sidebar page showing the rules in
force; `remote` profile redaction; audit log rotation; repair of a torn
audit line; moving the forms out of `internal/oauth` (step 6, slice 4). The owner:
revoke the three tokens pasted in chat (2026-11-15, 2026-11-29 and
2026-11-30, three times that day; not confirmed).

**How to work with the instance.** Writes need the owner's approval and a
target the owner names (`CLAUDE.md`). A parked call waits five minutes; the
owner sees messages only after a turn ends, so: park the call, end the
turn, the owner approves and answers, repeat within two minutes. The
tools reach the server through `claude mcp` (`ha-airlock` at
`https://airlock.toonlan.de/mcp`). Reads beside ha-airlock use an admin
token kept outside the repository, on the machine of the earlier sessions
(Core at `172.18.4.22:8123`; the App log through Core's proxy
`/api/hassio/addons/816cd011_ha_airlock/logs`). **On another machine
that token is not there**: the owner provides one, kept outside the
repository.

**Lessons.**

- Read the App's version from `api/v1/status` before measuring: after
  #74 merged the instance still ran 0.15.0-dev (a new route gave 404)
  until the owner updated the App.

- The panel can be measured without a browser: with an admin token, open
  an ingress session over Core's WebSocket and call
  `/api/hassio_ingress/<entry>/` with the cookie `ingress_session`; the
  page's `csrf` field is the API token. The App's `info` is not on Core's
  REST proxy; `supervisor/ingress/info` gives the version.

- The rules page replaces the whole set: give the owner the full file,
  `{"version": 1, "rules": [...]}`, never a fragment. A rule's selector
  lists must all match, so one denial per kind of subject.
- A list without a rule allowing read is refused (`deny`, "no rule
  allows it"); an empty list means everything is denied or nothing is
  there. A refused read during a measurement means "check the rule set"
  first.
- After a reconnect the MCP client knows a new catalogue only through
  `/mcp` → Reconnect; a server added mid-session needs a new session.
- Read the tool list as the check that the App runs the merged code;
  the version string does not change between merges.

- Check the instance before trusting a reported action: the first "Undo
  pressed" had not reached it; the App log (a refused undo logs `WARN
  undo`) and a registry read told the difference.
- A bite script that replaces a line can leave a variable unused and fail
  to compile; read the output, a "RED" without a test message is not a
  bite.
- In zsh a `$LIST` does not split into words in a `for` loop; use an
  explicit list or an array.
- A bite script restores from a copy, never with `git checkout --`: the
  file carries the slice's uncommitted changes.
- The rulestore import guard (`internal/repoguard`) names every package
  allowed to import the rule store; a new page package joins it with a
  reason.
- Check `make ci`'s exit status directly; `gofumpt -w` before the gate.
- A bite that removes a line can fail to compile; replace it with a
  compiling negation (`[:0]`, `&& false`) and read the test message.
- A green guard written test-first can still have a hole the hunt
  finds: Go decodes a JSON key into a struct field whatever its case, so
  a gate that reads an argument by its exact key can disagree with the
  tool that decoded it.
- PRs go out with auto-merge (`gh pr merge --auto --squash`) and are
  watched until merged (owner, 2026-11-29).
- Core's type hints are not checked when it runs: an integration can
  put a number where Core declares a string. Decode a whole registry list
  tolerantly, because one odd entry must not refuse every call.
- When a call is refused, the reason is in the audit record on the
  sidebar page. Ask the owner for that line instead of guessing from the
  code.
- Home Assistant stores a validated configuration (defaults, coerced
  numbers, sets without order): compare against what was read back, never
  against what was sent.
- A Makefile recipe quoted inside a Bash heredoc trips Claude Code's
  removal check; edit the Makefile with the Edit tool and run bite
  scripts from a file in the scratchpad.
- A guard that compares two sets the build produces (dist vs. embed)
  misses a file committed by hand: pin the set to what the build writes.
- A new CI job is not on the merge path until it is a required check;
  auto-merge waits only for those.

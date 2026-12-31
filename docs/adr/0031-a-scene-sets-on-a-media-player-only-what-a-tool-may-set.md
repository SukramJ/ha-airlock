# ADR 0031 — A scene sets on a media player only what a tool may set

Status: accepted, 2026-12-17 (0.84.0-dev write, 0.85.0-dev run; scene
slice S11, [`notes/scene-source-plan.md`](../../notes/scene-source-plan.md)).
Amends ADR 0008 (*Scenes*), ADR 0026 decisions 4–5 and ADR 0030
decision 4 ("a scene callee names no source"). The reference facts were
read by Fable at core `4bd327bcfb7` and frontend `8d1d3f08a2`; paths
without a prefix are relative to `homeassistant/`. Every Core fact is
read from source, not measured, unless the section *Measured* says
otherwise.

## Context

ADR 0030 answers a source a script or an automation selects from the
player's `source_list`. A scene was the one path left on which a source
the player does not list reached the player by the rules alone (ADR
0030, case 8 measured): ADR 0008 decides a scene member as an entity,
for `control`, and the check accepted any attribute.

How Core activates a scene's media player:

- The reproduce acts on exactly six attributes
  (`components/media_player/reproduce_state.py:27-34`; names
  `components/media_player/const.py:164-187`): `source`
  (`select_source`, `:93-101`), `sound_mode` (`select_sound_mode`,
  `:103-110`), `volume_level` (`volume_set`, `:112-119`),
  `is_volume_muted` (`volume_mute`, `:121-128`), and
  `media_content_type` with `media_content_id` (`play_media`, both
  needed, `:132-142`). Every other attribute is ignored. Each service
  takes the attribute under the same name as its argument
  (`MediaPlayerServiceArgument`, `const.py:281-299`).
- The state maps only to services the tools call: `turn_off` (and then
  no attribute is applied, `:67-71`), `turn_on` (`:73-84`),
  `media_play`, `media_stop`, `media_pause` (`:145-156`).
- A scene entry is a state, or an object whose keys other than `state`
  are its attributes, read at the top level with their exact names
  (`components/homeassistant/scene.py:44-57`).
- A scene's state names only its entities and its id
  (`scene.py:375-382`); no command answers the loaded states.
- The scene editor's configuration is read by
  `GET /api/config/scene/config/{key}`, admin only, from `scenes.yaml`
  alone, by the first raw `id` match, and answers 404 for an id it
  does not hold (`components/config/view.py:90-101`, `:169`, `:218-222`,
  `:250-255`; `components/config/scene.py:42-51`). A UI scene's registry
  `unique_id` is that id (`components/homeassistant/scene.py:334`,
  `:371`).
- The frontend's editor stores every attribute of the captured state
  (frontend `src/panels/config/scene/ha-scene-editor.ts:1250-1255`):
  a scene made in the UI while a player was on usually carries
  `is_volume_muted`, and while it played `media_content_*` (inferred,
  not measured).

## Decision

1. **A scene sets what a script may call** (plan T1, owner chose,
   superseding S11 (a); T2). `content.Scene` reads each of the six
   attributes on a `media_player` member as the key of the same name in
   its service's data among the known services of ADR 0027
   (`mediaAttributes`, `internal/content/content.go`). `source` is
   returned in `Named.Sources`, for the gate to answer from the
   player's list as ADR 0030 answers a script's; `volume_level` must be
   a JSON number, as `volume_set` takes it; `sound_mode`,
   `is_volume_muted`, `media_content_type` and `media_content_id` are
   refused at their place, because no tool calls their services. A
   later tool for one of them opens the attribute with it.
2. **Whatever the state** (T3). Core applies no attribute to a player
   turned off, but a later edit of the state alone would make a dormant
   attribute act: the rule does not depend on the state.
3. **The write and the written view** (T9). They answer the sources
   through ADR 0030's seam (`decideContent`, `answerSources`): an
   unlisted source is `content_refused` at
   `entities["media_player.x"].source`, a refused attribute at its own
   place, and the written view flags a stored scene that holds either.
4. **The run reads the editor's file where a member is a player** (T4,
   amends ADR 0026 decision 4). `readScene` reads the file under the
   registry's `unique_id` (`readScenePlayers`,
   `internal/gate/run.go`) and checks it with `content.Scene`. A
   refused attribute makes the run not read whole; a source goes to
   `answerRun`: listed, the run proceeds by the rules; unlisted, it waits locally with the
   player marked and is refused to the remote profile. A scene without
   a media player makes no new read. The gate reads it on its own
   connection, as every fact (`internal/gate/gate.go`, the calls of
   `preflight` and `readFacts`); `RunContent`'s description names it.
5. **The file is what runs only while it names what is loaded** (T5).
   A file whose entities differ from the state's, and a 404 (a scene in
   an included file, or a reload pending), make the run not read whole.
   A failed read is `unresolved`.
6. **Binding** (T8, amends ADR 0026 decision 5 and ADR 0030 decision
   4). The SHA-256 of the file's media-player entries, taken before the
   check, is the scene's `ContentFact.Hash`; the answers are its
   `Sources`. A changed source, volume or refused attribute asks again,
   also for a scene not read whole. A scene callee's hash covers its
   members and that hash, and its sources are answered as the caller's.
7. **Unchanged:** a scene without a registry entry is refused before
   any read (T7, ADR 0026 decision 8); `scene_get` declares no kind
   that acts and is filtered by the read rules alone, so it shows a
   stored scene with a refused attribute as it is.
8. **A scene ha-airlock stored runs by its file only once Core loaded
   it** *(added 2026-12-31)*. Core answers a save when the file is
   written and reloads in a task of its own
   (`helpers/config_editor.py:103-113`,
   `components/scene/config.py:74-79`), which fires `scene_reloaded` when
   it has loaded and nothing when it failed
   (`components/homeassistant/scene.py:183-214`, all @cdb49efc161). The
   gate notes each scene it is about to store, an undo's too
   (`internal/gate/reloads.go`); the watcher hears the event. An event
   does not say which save it follows, so a scene counts as loaded after
   as many events as reloads could be under way when it was stored; a
   reload is taken as failed after a minute. A run of such a scene, or of
   a script that calls it, waits up to two seconds for the event and is
   then not read whole: it waits for the owner. A deletion reloads
   nothing and is not noted.

### Guards

- `TestSceneRefusesWhatAMediaPlayerHasNoToolFor`,
  `TestSceneReturnsTheSourceItSets`,
  `TestSceneMediaAttributesAreCoresSix` (`internal/content`).
- `TestServedSceneWriteWithAnUnlistedSourceIsRefused`,
  `TestServedWrittenSceneIsFlaggedForARefusedAttribute`,
  `TestServedSceneSettingAnUnlistedSourceWaits`,
  `TestServedSceneWithAttributeNoToolSetsIsUnread`,
  `TestServedSceneWhoseFileDiffersFromItsStateIsUnread` (member
  mismatch and 404), `TestSceneWithoutAPlayerReadsNoFile`,
  `TestAnApprovedSceneDoesNotRunAChangedSource`,
  `TestAnApprovedUnreadSceneDoesNotRunChangedAttributes`,
  `TestServedScriptCallingASceneWithAnUnlistedSourceWaits`
  (`cmd/ha-airlock`).

Each bit when its line was removed (PR #307, PR #308).

## Consequences

- A scene that sets a source the player lists runs by the rules; one
  that sets an unlisted source, mutes, picks a sound mode or plays
  media waits for the owner, and a client of the remote profile is
  refused it. Before, all of these ran by the rules (measured for an
  unlisted source; for the others read from the code before:
  `content.Scene` checked only the state and templates).
- A scene with such an attribute that ha-airlock wrote is flagged; its
  update without `entities` is answered as stored-refused and its
  delete is refused until the attribute is gone, as ADR 0030 accepted
  for a source. Plan §6 step 0 counted the owner's scenes before the
  change, read-only: 3, none with a media player (*Measured*).
- **Limits of decision 8.** What was stored is kept in memory: after a
  restart of ha-airlock a scene whose reload failed before it is decided
  by its file again. A reload someone else began before the save, and that
  ends after it, is taken for the save's own. An event missed while the
  connection was lost leaves the scene waiting for the owner until scenes
  are reloaded again.
- **Limits.** A hand edit of the attributes in `scenes.yaml` that Core
  has not reloaded is not seen: Core exposes the loaded states nowhere.
  A scene loaded from an included file or a package, beside a stale
  `scenes.yaml` entry with the same id and the same entities, is
  checked by the stale entry's attributes; only id and entities are
  compared, and ha-airlock never writes such a pair
  (`internal/catalog/scenes.go`, its key and creation paths).
  `TestSceneMediaAttributesAreCoresSix` compares with a copy of Core's
  table: a seventh attribute in a later Core is caught only when the
  table is read again at a new pin.
- **Not closed here** (T10): a scene reaches services no tool offers in
  other domains — `input_select.set_options`, which rewrites a
  helper's options, and `alarm_control_panel.alarm_trigger` first;
  climate presets, swing and fan modes, fan presets and direction,
  humidifier modes, cover tilt, and `number`, `select`, `text`,
  `input_text`, `input_datetime`, `timer`, `vacuum`, `water_heater`,
  `remote`, `counter.set_value` (plan §2). The cause is one doctrine
  difference: ADR 0008 decides a scene member as an entity, ADR 0027 a
  script by service. The follow-up is "a scene sets what a script may
  call", with one reproduce table per domain.

## Better than others, better than before, the right cut

**Better than the comparison targets.** Core reproduces any of the six
attributes on a player (`reproduce_state.py:93-142`) without checking a
source against any list. ha-mcp activates a scene by name and reads
nothing (Fable's account for the plan; not re-read on this machine).

**Better than before.** A scene was the one path on which an unlisted
source or `play_media` reached a player by the rules alone. Now
`source` means the same in the tool, a script and a scene.

**The cut.** `content` asks (`Sources`), the gate answers: a scene joins
ADR 0029/0030's seam instead of a mechanism of its own, and an
attribute is read through the same table that says which services a
script may call. The file is read only where a scene has a player.

**Not yet the best architecture.** A scene is still decided by entity
and a script by service (T10). The limits of decision 5 come from Core,
which exposes no loaded state, and are stated.

## Measured

On the owner's instance, 2026-12-17, read-only with an admin token
(`GET /api/states`, `GET /api/config/scene/config/{id}`): 3 scenes, none
with a `media_player` member. The script was first run on the test
instance against a scene holding five of the six attributes on a
player: it counted the scene and the five; after the scene's deletion,
none.

On the test instance, 2026-12-17 (Core 2026.12.0), with the player
`media_player.m32_player` of ADR 0030 (list `["m32_a", "m32_b"]`,
features `SELECT_SOURCE`, `TURN_ON`, `TURN_OFF`). Rules added for the
measurement: `control` allowed on the player, `scene.m32_s` and
`script.m32_c` for the local profile, `control` and `read` on the same
for the remote profile, `configure:scene` asked. Scenes, the script and
the rules were removed afterwards (rule set back to `454b1481…`); the
player stays. A client of each profile was approved, and again after
the update. The negative control ran on 0.83.0-dev, the rest on
0.85.0-dev; 0.84.0-dev was not installed on its own, its write
behaviour is unchanged in 0.85.0-dev:

- **Negative control** (0.83.0-dev). `scene.m32_s`, written with the
  admin token, sets `source: m32_not_listed`: activated by the remote
  client and then the local one without an approval, the player's
  source became `m32_not_listed` both times. `scene_create` with
  `is_volume_muted: true` waited and was written once approved.
- **A write** (0.85.0-dev). `scene_create` with `m32_not_listed` was
  refused at `entities["media_player.m32_player"].source`; with
  `sound_mode`, `is_volume_muted`, `media_content_*` at each
  attribute's place (`media_content_id` first); nothing waited. With
  `source: m32_a` and `volume_level: 0.4` it waited and was written
  once approved. The written view showed it `allowed`; with the list
  set to `["m32_b"]` (`m32_player.set_sources`) `flagged`,
  `content_refused` at `.source`; with the list restored `allowed`.
- **An unlisted source at a run.** The remote client was refused
  `remote_profile` ("… does not list the source"); locally the run
  waited, the approval "Activate scene.m32_s, which sets each entity
  listed below" marked the player `unlisted: true` and did not show
  the source; the player kept `m32_b` until the approval, then took
  `m32_not_listed`. The record's facts hold the hash and
  `{media_player.m32_player, m32_not_listed, Listed: false}`.
- **A listed source** (`m32_a`) ran at once for both clients; the facts
  hold `Listed: true`.
- **Binding.** Approved with `volume_level: 0.4`, the scene changed to
  `0.5` waited again and the player was not touched.
- **Media content.** A scene with `media_content_*` was refused
  remotely and waited locally as not read whole ("ha-airlock cannot
  read everything it does"); the facts name `play_media`.
- **A callee.** `script.m32_c` activates `scene.m32_s`: with `m32_a` it
  ran for the remote client; with `m32_not_listed` the remote client
  was refused and the local run waited with the player marked
  `unlisted: true`, the player untouched.
- **Not measured:** the 404 of decision 5 (a scene from an included
  file); it needs an edit of the test instance's configuration files,
  and is pinned by `TestServedSceneWhoseFileDiffersFromItsStateIsUnread`.

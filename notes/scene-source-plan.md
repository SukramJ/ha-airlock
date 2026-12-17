# Plan: a scene's media-player attributes (S11, ADR 0031)

Planned by Fable on 2026-12-17 at `0e0c1ca`, against Core `4bd327bcfb7`
and frontend `8d1d3f08a2`. Nothing was run or measured for this plan;
the only measured fact is ADR 0030 case 8. Core paths are relative to
`homeassistant/`. Follows
[source-in-script-plan §3 S11](./source-in-script-plan.md).

Two points went to the owner on 2026-12-17: **T1**, because it departs
from the owner's choice S11 (a), and **T6**, a scope question (a new
tool). The owner chose the recommendation for both.

## 1. Facts

**Read in Core:**

- A media player's reproduce acts on exactly six attributes
  (`components/media_player/reproduce_state.py:27-34`):

  | Attribute | Service called | Line | Tool exists? |
  | --- | --- | --- | --- |
  | `source` | `select_source` | `:93-101` | yes, list-checked |
  | `sound_mode` | `select_sound_mode` | `:103-110` | no |
  | `volume_level` | `volume_set` | `:112-119` | yes |
  | `is_volume_muted` | `volume_mute` | `:121-128` | no |
  | `media_content_type` + `media_content_id` (both needed) | `play_media` | `:132-142` | no |

- The state maps only to services that have tools: `turn_off`
  (`:67-71`, then returns, so no attribute is applied), `turn_on`
  (`:73-84`), `media_play` / `media_stop` / `media_pause` (`:145-156`).
- A scene entry is a state, or a dict whose other keys are all
  attributes (`components/homeassistant/scene.py:44-57`).
- The scene's state exposes only `entity_id` and `id`
  (`scene.py:375-382`). No WebSocket command exposes the loaded states:
  `scene_config.states` is used only at `scene.py:152`, `:167`, `:389`,
  and in `components/scene/llm.py:163`.
- `GET /api/config/scene/config/{key}` reads `scenes.yaml` by `id`,
  admin only, and answers 404 when absent
  (`components/config/view.py:90-101`, `:218-222`;
  `components/config/scene.py:42-51`).
- `scene.apply` and `scene.create` take entities from the caller
  (`scene.py:221-250`, `:252-284`).
- The frontend editor stores every attribute of the captured state
  (`src/panels/config/scene/ha-scene-editor.ts:1250-1255`).

**Read in the repo:**

- `content.Scene` checks only the state and templates
  (`internal/content/content.go:146-202`).
- `scene.apply` and `scene.create` are not in `knownServices`
  (`internal/content/services.go:92-141`) nor in `calledServices`
  (`:155-161`), and there is no tool for them
  (`internal/catalog/runs.go:59-60`). They do not reach ha-airlock.
- `decideContent` already answers `named.Sources` for every kind
  (`internal/gate/content.go:298-309`).
- The written view flags any check refusal
  (`internal/gate/written.go:556-559`) and judges sources (`:593-607`).
- `readScene` reads the registry entry and state only
  (`internal/gate/run.go:58-110`); a scene callee goes through it
  (`internal/gate/follow.go:175-186`).

**Read in PR 1 (Fable, confirmed):** `scene_get` does not pass the
content check: the tool declares no `Kind` (`internal/catalog/scenes.go:
175-215`), so `withholdUnreadable` is not reached (`internal/gate/
gate.go:422`). A stored scene with a refused attribute is read as it
is, filtered by the read rules; its attributes are what the state shows
anyway. Unchanged by default (recommendation).

**Stated limit of T5 (Fable, PR 2 read):** Core's scene editor reads
`scenes.yaml` only and answers the first raw `id` match
(`components/config/view.py:169`, `:222`, `:250-255` @4bd327bcfb7). A
scene loaded from an included file or a package, beside a stale
`scenes.yaml` entry with the same id and the same entities, is checked
by the stale entry's attributes. Only id and entities are compared;
ha-airlock never writes such a pair (`internal/catalog/scenes.go:466`,
`:555-562`). ADR 0031 names it beside the hand edit not reloaded.

**Stated limit of the guard:** `TestSceneMediaAttributesAreCoresSix`
compares with a copy of Core's table; a seventh attribute in a later
Core stays green. PR 3's ADR names it, and the check is read again at
each Core pin.

**Inferred, not measured:** a scene made in the UI while a player was
on usually carries `is_volume_muted`, and while playing carries
`media_content_*`.

**Unverified:** what `input_select.set_options` persists
(`components/input_select/entity.py:95` not read); where the gate's own REST read must be declared for the
confined connection (only `internal/catalog/catalog.go:661-669` read).

## 2. Other domains

No code gap: lock and alarm reproduce send the entity id only
(`components/lock/reproduce_state.py:48-59`,
`components/alarm_control_panel/reproduce_state.py:49-68`). The media
player is the only place a scene bypasses a check a tool makes (the
source list). Many domains, though, reach services no tool offers:

| Domain | Scene reaches | Line | Tool or known service? |
| --- | --- | --- | --- |
| `alarm_control_panel` | `alarm_arm_custom_bypass`, `alarm_trigger` | `:54`, `:64` | deliberately not offered (`internal/catalog/control.go`, comment before `:546`); the lock minimum still makes the run ask |
| `climate` | `set_preset_mode`, `set_swing_mode`, `set_swing_horizontal_mode`, `set_fan_mode`; `target_temp_high`/`low` | `:78-108`, `:63-73` | no |
| `fan` | `set_preset_mode`, `set_direction`, `oscillate` | `:24-38` | no |
| `humidifier` | `set_mode` | `:78-83` | no |
| `cover` | tilt services | `:91-99`, `:125-128`, `:153-156` | no |
| `input_select` | `set_options` (rewrites the helper's options) | `:40-48` | no |
| `number`, `select`, `text`, `input_text`, `input_datetime`, `timer`, `vacuum`, `water_heater`, `remote`, `counter.set_value` | their services | respective `reproduce_state.py` | no tool for the domain or service |

The cause is one doctrine difference: ADR 0008 decides a scene member
as an entity ("control of the member"), ADR 0027 decides a script by
service.

## 3. Decisions

| # | Question | Options | Choice | Made |
| --- | --- | --- | --- | --- |
| T1 | `source` in a scene write | (a) refused (owner's S11 choice); (b) answered from the player's list through ADR 0030's seam: `content.Scene` returns `Named.Sources{Entity, Source, Place}`, listed is written, unlisted is `content_refused` | (b), departing from S11 (a): the run side must answer `source` anyway (T4), or every UI-made scene with a player would ask; with that answerer built, refusing in the write gives one attribute two meanings. (b) costs no gate code for the write (`content.go:298-309`) and gives tool, script and scene one meaning. A non-string source is refused | owner chose (2026-12-17), superseding S11 (a) |
| T2 | The other five attributes | — | `sound_mode`, `is_volume_muted`, `media_content_id`, `media_content_type` refused at their place ("no tool does this"). `volume_level` passes as a JSON number, as `volume_set` does in a script (`services.go:139`). State unchanged. Other attributes stay open: Core ignores them (`:27-34`) | by default (recommendation) |
| T3 | Does the refusal depend on state (`off` applies nothing, `:67-71`)? | (a) yes; (b) no | (b): one rule; a later state edit cannot activate a dormant attribute | by default (recommendation) |
| T4 | How the run reads attributes | (a) the stored file, `GET scenePath` by the registry `unique_id`, only when a member is a `media_player`; (b) every scene with a player is unread | (a). `readScene` runs `content.Scene` on the file. A refusal makes the run unread; `Sources` go to `answerRun` (`run.go:373`): listed runs by the rules, unlisted asks with the player marked. Scenes without a player make no new read | by default (recommendation) |
| T5 | File differs from what is loaded (ADR 0026 decision 4) | — | File members not equal to the state's `entity_id` list: unread. 404 (YAML include with an id, or a reload pending): unread. Unread asks locally and is `remote_profile` remotely (`run.go:414`). A failed read: `unresolved`. Stated limit: a hand edit of attributes alone without a reload is not detectable; Core exposes no loaded states. Scenes ha-airlock writes are reloaded by Core (`components/config/scene.py:25-29`) | by default (recommendation) |
| T6 | `is_volume_muted` in UI-made scenes | (a) unread/refused, as T2; (b) a tool `media_player_volume_mute` with a boolean, so the service is known (ADR 0027 decision 1) and the attribute passes | count first (§6 step 0, read-only on the owner's instance): if the owner has such scenes, (b) in PR 1; otherwise (a) | owner chose (2026-12-17) |
| T7 | Scene without a registry entry (YAML without id, `scene.create`) | — | Unchanged: refused `forwards` or `unregistered` before any read (ADR 0026 decision 8) | by default (recommendation) |
| T8 | Binding | — | For a scene with a player, `ContentFact.Hash` is the SHA-256 of the file's media-player entries; the answers go in `Sources`. A changed source or volume asks again. `readCallee` (`follow.go:175`) hashes the same and returns the sources, superseding ADR 0030 decision 4's "a scene callee names no source" | by default (recommendation) |
| T9 | Written view | — | No new code: a stored scene with a refused attribute is flagged `content_refused` at the place (`written.go:556-559`); an unlisted source goes through `judgeSources` | by default (recommendation) |
| T10 | Other domains (§2) | (a) this slice; (b) a follow-up, "a scene sets what a script may call", with one reproduce table per domain | (b). Recorded in ADR 0031 as not closed, `input_select.set_options` and `alarm_trigger` named first | by default (recommendation) |

## 4. Compatibility

- Scenes ha-airlock wrote that hold a refused attribute become flagged.
  An update without `entities` is answered `storedRefused`
  (`content.go:296-298`). A delete is refused until the attribute is
  gone, as ADR 0030 accepted for a source.
- Owner-made scenes with a player and a refused attribute, or an
  unlisted source, stop running by the rules: they ask locally and are
  refused remotely.
- Not measured: how many such scenes the owner has. §6 step 0 counts
  them, read-only, before PR 2.

## 5. PRs and guards (bite: the named line removed)

**PR 1 (0.84.0-dev): content, write, written view.** `content.Scene`
gains the media-player member check and returns `Sources`; the tool
description in `internal/catalog/scenes.go:49` is updated.

- `TestSceneRefusesWhatAMediaPlayerHasNoToolFor`: the refusal line in `sceneState`.
- `TestSceneReturnsTheSourceItSets`: the append to `Sources`.
- `TestSceneMediaAttributesAreCoresSix` pins the table to `reproduce_state.py:27-34`: one key removed.
- `TestServedSceneWriteWithAnUnlistedSourceIsRefused`: `Sources` out of `Scene`.
- `TestServedWrittenSceneIsFlaggedForARefusedAttribute`.

**PR 2 (0.85.0-dev): run.** `readScene` reads the file; hash; callee
sources; `RunContent` wording (`catalog.go:664-667`);
`REST(GET, scenePath)` declared on `scene_turn_on` and the run tools
that follow.

- `TestServedSceneSettingAnUnlistedSourceWaits` (remote refused; the listed case runs, as control): the `Sources` assignment in `readScene`.
- `TestServedSceneWithAttributeNoToolSetsIsUnread`: the refusal-to-`Unread` line.
- `TestServedSceneWhoseFileDiffersFromItsStateIsUnread` (member mismatch, 404): the comparison.
- `TestSceneWithoutAPlayerReadsNoFile`: the domain condition.
- `TestAnApprovedSceneDoesNotRunAChangedSource`: the hash.
- `TestServedScriptCallingASceneWithAnUnlistedSourceWaits`: the sources out of `readCallee`.

**PR 3: ADR 0031, index, measurement, `notes/decisions.md`.** ADR 0031
amends ADR 0008 (scenes), ADR 0026 decisions 4–5 and ADR 0030
decision 4.

## 6. Measurement (172.18.4.36, objects `m32_*`, removed afterwards)

0. **Owner's instance, read-only:** count scenes with a `media_player`
   member and which of the six attributes each holds (informs T6).
   **Measured 2026-12-17:** 3 scenes, none with a `media_player` member
   (`GET /api/states`, `GET /api/config/scene/config/{id}`, admin token).
   The script was first checked on the test instance with a scene
   `m32_count` holding five of the six attributes on
   `media_player.vlc_telnet`: counted 1 and the five; after its deletion
   0. T6 is (a).
1. **Negative control on 0.83.0-dev:** case 8 again: `scene.m32_s` with
   `source: m32_not_listed` runs without approval and the integration
   logs the source; a `scene_create` with `is_volume_muted` is written.
2. **0.84.0-dev:** `scene_create` with `m32_not_listed` is
   `content_refused` at `entities["media_player.m32_player"].source`;
   with `m32_a` written after approval; after
   `m32_player.set_sources {"sources":["m32_b"]}` the written view flags
   it; `sound_mode`, `is_volume_muted`, `media_content_*` each refused;
   `volume_level: 0.4` written.
3. **0.85.0-dev:** an admin-written scene with `m32_not_listed` waits,
   the player marked unlisted; remote gets `remote_profile`; no log line
   before approval. With `m32_a` it runs at once, the facts hold
   `Listed: true`. With the list changed after approval it waits again.
   A scene with `media_content_*` waits as unread. A scene in an
   included YAML file with an id (404) waits as unread. A script calling
   the scene behaves as the scene does.

Had the claim been false, step 3's first case would run and log
`m32_not_listed`, exactly as step 1 does.

## 7. Better than others, better than before, the right cut

- **Others.** Core reproduces any attribute (`reproduce_state.py:93-142`).
  ha-mcp activates by name (not re-read here; unverified).
- **Before.** A scene was the one path on which an unlisted source or
  `play_media` reached a player by the rules alone. Now `source` means
  the same in the tool, a script and a scene.
- **The cut.** `content` asks (`Sources`), the gate answers: a scene
  joins ADR 0029/0030's seam instead of a mechanism of its own. The
  file is read only where a scene has a player.
- **Not yet the best architecture.** A scene is still decided by entity
  and a script by service (§2); T10 names the general slice. T5's limit
  comes from Core and is stated.

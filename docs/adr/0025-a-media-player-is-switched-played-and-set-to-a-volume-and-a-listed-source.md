# ADR 0025 — A media player is switched, played and set to a volume and a listed source

Status: accepted, 2026-12-12. The fifth kind of control tool in the form
ADR 0009 sets (*What every kind's record states*), and the second of the
R1 breadth slice ([`notes/r1-breadth-plan.md`](../../notes/r1-breadth-plan.md)
§4, PR 2; 0.78.0-dev). The reference facts were read by Fable at these
commits; paths without a prefix are relative to `homeassistant/`:

- Core `7cabde12812`;
- frontend `b92b7af8ab0`;
- this repository `50fefa0`.

## Context

A media player is the last common kind of entity the R1 tools did not
reach. Its plain services take the entity alone; two take a value that
the pattern of ADR 0009 does not yet hold:

- **The volume** is a number from 0 to 1: `volume_set` takes
  `volume_level`, `cv.small_float` (`components/media_player/services.py:168-182`,
  `helpers/config_validation.py:179`), a range from 0 to 1 inclusive in
  probatio 0.13.0, the validator library Core pins. The frontend sends
  the slider's percent divided by 100
  (`src/dialogs/more-info/controls/more-info-media_player.ts:678-683`,
  `src/data/media-player.ts:490-495`). A person reads a volume in
  percent; a sentence that says 0.4 is read wrongly as often as not.
- **The source** is any text: `select_source` takes `source`,
  `cv.string` (`components/media_player/services.py:223-228`,
  `helpers/config_validation.py:691-706`), and the base entity passes it
  to the integration unchecked (`components/media_player/entity.py:498-504`;
  the demo player too, `components/demo/media_player.py:403-406`). The
  sources an entity offers are its state attribute `source_list`
  (`components/media_player/const.py:33`, `:160`), a capability
  attribute set where the list is not empty and the entity supports
  `SELECT_SOURCE` (`components/media_player/entity.py:706-714`). A
  capability attribute is kept when the entity is off or unavailable
  (`helpers/entity.py:1152-1167`). The frontend offers the list
  (`more-info-media_player.ts:515`, `:685-694`).

Every service needs its feature, which Core checks; a missing one on a
named entity is refused `ServiceNotSupported` (`helpers/service.py:780-789`).

## Decision

1. **Services and fields.**

   | Tool | Core (`components/media_player/services.py`) | Sentence (English / German) |
   | --- | --- | --- |
   | `media_player_turn_on` | `:96-101`, `TURN_ON` | "Turn on media_player.x" / "media_player.x einschalten" |
   | `media_player_turn_off` | `:102-107`, `TURN_OFF` | "Turn off media_player.x" / "media_player.x ausschalten" |
   | `media_player_media_play` | `:132-137`, `PLAY` | "Play media_player.x" / "media_player.x abspielen" |
   | `media_player_media_pause` | `:138-143`, `PAUSE` | "Pause media_player.x" / "media_player.x pausieren" |
   | `media_player_media_stop` | `:144-149`, `STOP` | "Stop media_player.x" / "media_player.x anhalten" |
   | `media_player_media_next_track` | `:150-155`, `NEXT_TRACK` | "Skip media_player.x to the next track" / "media_player.x zum nächsten Titel springen lassen" |
   | `media_player_media_previous_track` | `:156-161`, `PREVIOUS_TRACK` | "Return media_player.x to the previous track" / "media_player.x zum vorherigen Titel springen lassen" |
   | `media_player_volume_set` | `:168-182`, `VOLUME_SET` | "Set the volume of media_player.x to 40%" / "Die Lautstärke von media_player.x auf 40 % stellen" |
   | `media_player_select_source` | `:223-228`, `SELECT_SOURCE` | "Switch media_player.x to the source “TV”" / "media_player.x auf die Quelle „TV“ umschalten" |

   Class `control`, tier R1. A media player is not under the lock
   minimum: a rule's `allow` runs the call, its `ask` waits, and a rule
   that names the remote profile opens the tools to it as any other
   control (ADR 0023).

2. **The volume is a whole percent, sent as its exact decimal.** The
   client gives `volume`, a whole number from 0 to 100 written with
   digits only (the shape of a cover's position, ADR 0010); the tool
   sends `volume_level` as the decimal of its hundredth, written by moving
   the digits, never computed in floating point: 40 is `0.4`, 5 is
   `0.05`, 100 is `1`. The sentence says the percent the client wrote.
   What the owner approves and what Core sets are one value. The
   decoding of `0.4` from JSON to Core's float was not read (unverified);
   the measurement reads the state back (decision 6).

3. **A source is one the player lists, as the gate read the list.** The
   client gives `source`, text of the closed shape every option has (ADR
   0009). The tool declares that it reads the source list
   (`catalog.SourceList`): the gate reads the entity's state at every
   call, through its own connection, never the tool's, and hands the
   tool the list; the tool refuses a source the list does not hold,
   compared exactly, before anything is sent. An entity without a list
   refuses every source; an entity without a state, or a list that is
   not a list of text, leaves the call undecided (`unresolved`). The
   approval is bound to the list as read (`Facts.Binding`, as ADR 0011
   binds the unit): a call repeated after the list changed waits again.
   The refusal does not name the list: what the entity holds is the
   class `read`, which a rule that allows `control` does not grant (as
   Core's refusal of an `input_select` option is not passed on, ADR
   0009). **The limit:** whether a guessed source is refused or runs
   (or waits) tells a client that may control the player whether the
   list holds it; the list can be probed one guess per call, each
   audited and under the client's rate. Closing that would need the
   class `read` for the check, which would take the tool from a rule
   that grants control alone.

4. **Forwarding.** Fable's sweep of the 113 `media_player.py`
   platforms:
   - `universal` is added to the gate's forwarding list
     (`internal/resolve`, `forwardingIntegrations`): every command runs
     the owner's configured `commands`, which may be any service, or the
     same `media_player` service on whichever child is active
     (`components/universal/media_player.py:227-256`, `:571-576`,
     `:678`), and its source list is another entity's attribute
     (`:447-451`);
   - `group` is listed already: a media player group forwards each call
     itself (`components/group/media_player.py:398-432`); it is no
     `GenericGroup`, so Core does not expand it (`helpers/group.py:192-194`);
   - `template` is listed already: it runs the owner's scripts
     (`components/template/media_player.py:447`, `:515-518`, `:612-614`);
   - `switch_as_x` has no media player platform.

   **Turning on runs the owner's turn-on automations, and stays
   offered.** `panasonic_viera` runs the owner's `turn_on_action`
   (`components/panasonic_viera/__init__.py:102-103`, `:257-261`);
   `webostv` (`components/webostv/media_player.py:270`), `lg_netcast`
   (`components/lg_netcast/media_player.py:236`), `philips_js`
   (`components/philips_js/media_player.py:124`) and `samsungtv`
   (`components/samsungtv/entity.py:77-79`) run, awaited and in the
   caller's context, the actions of the automations the owner attached to
   the device's turn-on trigger (`helpers/trigger/__init__.py:466-474`).
   These integrations are not listed: their turn-on is how the owner
   chose to wake a device that cannot be woken otherwise, and the
   actions are the owner's own automation, written for exactly that
   call, as any automation that reacts to a state ha-airlock sets. A
   listing would take every tool of these televisions away to keep one
   automation from running. The limit is stated: those actions are not
   decided by the rules, and they run with ha-airlock's user in the
   context. `kodi` fires an event on the bus for the owner's device
   triggers when it is turned on and off
   (`components/kodi/media_player.py:563-572`), `arcam_fmj` when it is
   turned on without a connection (`components/arcam_fmj/media_player.py:143-150`):
   the same case, kept on the same reason.

   **A player grouped with another is refused as forwarding.** A Sonos
   speaker in a group runs play, pause, stop, the track skips and its
   source on the group's coordinator
   (`components/sonos/media_player.py:192-195`, `:382-393`, `:454-480`),
   another entity the rules did not decide. The base entity states the
   group in the attribute `group_members`
   (`components/media_player/entity.py:728-732`), which nothing under
   `helpers/` reads. The gate reads it for every media player, with a
   registry entry or without (`internal/resolve`, `grouped`): a player
   whose `group_members` names an entity beside itself, or holds what
   is not a list of entity ids, is refused `forwards` for every tool,
   until a record decides the members as well. A player alone in its
   group, or without the attribute, is decided as any entity. This takes
   the volume of a grouped speaker too, which Sonos sets per speaker:
   one rule for every tool, closed where the integration's behaviour
   was not read (other grouping integrations, such as `heos`,
   `squeezebox` and `snapcast`, unverified).

   The sweep is a grep for service calls, `Script` and
   `PluggableAction`, with ADR 0010's limits: forwarding through a
   sibling file, a direct method call on another entity, a library or a
   custom integration is not found, and an entity without a registry
   entry is refused (`unregistered`, ADR 0011).

5. **Not offered.** `toggle`, `media_play_pause`, `volume_up`,
   `volume_down` and `volume_mute`: the sentence could not say the
   result (ADR 0010, decision 2). `media_seek`, `shuffle_set`,
   `repeat_set`, `select_sound_mode` and `clear_playlist`: addable on
   this record with a sentence each. `play_media` takes a content id, a
   URL among them, `join` and `unjoin` take other entities, browsing and
   searching return free data
   (`components/media_player/services.py:213-222`, `:236-250`): each
   needs a record of its own.

6. **The measurement** runs on the test instance (`CLAUDE.md`). Core's
   demo players are created without a unique id
   (`components/demo/media_player.py`, no `unique_id`; the demo light
   has one, `components/demo/light.py:121`), so they have no registry
   entry and ha-airlock refuses them `unregistered`, as it did the demo
   locks (ADR 0024, *Measured*). The measurement needs a registered
   player; its result is entered under *Measured* below.

### Guards

- `TestVolumeIsAWholePercentSentAsItsDecimalAndSaidAsPercent`
  (`internal/catalog`): 0, 1, 5, 10, 40, 45, 99 and 100 are sent as
  `0`, `0.01`, `0.05`, `0.1`, `0.4`, `0.45`, `0.99` and `1`, and said as
  the percent in both languages. Bite: the raw digits sent instead of
  their hundredth.
- `TestSourceIsOneTheGateReadInTheList` (`internal/catalog`): a listed
  source is said; one not listed, one in another case, any under an
  empty list or with nothing read is refused without naming the list;
  the binding holds the list.
- `TestServedSourceOutsideTheListIsRefused` (`cmd/ha-airlock`): on the
  server as main builds it, a source the player does not list is
  refused and nothing waits; a listed one waits under `ask`; approved, it
  waits again after the list changed and sends nothing; under the list
  it was approved for, it sends the source. Bites: the membership check
  (the unlisted source waits), and the list out of the binding (the
  approval runs under another list).
- `TestServedUniversalPlayerIsRefused` (`cmd/ha-airlock`): a pause on a
  `universal` player is refused `forwards` and nothing is sent; on a
  `demo` player it runs (the control). Bite: `universal` out of the list.
- `TestServedGroupedPlayerIsRefused` (`cmd/ha-airlock`): a pause on a
  registered player whose `group_members` names another is refused
  `forwards`; alone in its group, or without the attribute, it runs (the
  controls). Red before the fix (Fable's read of the diff found it);
  bite: the group read for a registered player.
- `TestAnEntityThatActsOnOthersIsToldApart` and
  `TestSnapshotResolvesLikeEntity` (`internal/resolve`): grouped, an
  unreadable `group_members`, and a grouped player without an entry
  forward, the one alone does not, in the gate's registries and in the
  page's snapshot alike. Bite: the group read in the snapshot.
- `TestControlToolsAreExactlyTheDeclaredServices` and the catalogue's
  control cases, `TestControlValuesAreClosed`, and the served
  confinement guard, which drives every tool of R1 and holds that each
  sends its one service only.

## Consequences

- An application can switch a media player, play, pause, stop and skip
  it, set its volume and pick one of its sources, under the owner's
  rules like a light.
- A source that is not on the player's list never reaches the
  integration, and an approval for one list does not run under another.
- A universal media player, and a player grouped with another, are not
  controlled at all; a media player group and a template player were not
  before either. Every decision about a media player reads Home
  Assistant's states once.

## Better than others, better than before, the right cut

**Better than the comparison targets.** ha-mcp is not on this machine;
the comparison is not performable here. Home Assistant's own frontend
offers the list, but Core accepts any source a caller sends; ha-airlock
sends only one the list holds, and says the volume as the percent the
owner reads.

**Better than before.** Media players had no tool; an owner had to
allow a script to reach one, and a script that names it is decided by
its content only once ADR 0026 is built.

**The right cut.** Table rows on ADR 0009's pattern, two field kinds and
one fact the gate reads, on the seam ADR 0011 built for the temperature
unit and ADR 0019 for an update: no new mechanism, no path around the
gate. The fact is read by the gate, not the tool, so a tool cannot
choose what it is checked against.

**Is it the best architecture?** Yes, with two stated limits: the
window between the gate's read of the list and Core's call stays (a list
changed in that moment is not seen, and Core would pass the source on
anyway, as it does for every caller); and a television's turn-on
automations run undecided (decision 4), which only a decision over the
content of automations could close, the subject of ADR 0026.

## Measured

On the test instance with 0.78.0-dev served, 2026-12-13 (Core 2026.12.0,
the client of the local profile through the published port, one rule
allowing `control` on the players named):

- **A registered player.** The official VLC App (`core_vlc`) was
  installed and its discovery confirmed: `media_player.vlc_telnet` takes
  its config entry's id as unique id
  (`components/vlc_telnet/media_player.py:130` at core `7cabde12812`),
  so the registry holds it. It lists no sources.
- **Volume in whole percent.** `media_player_volume_set` with `40` ran
  and sent `volume_level: 0.4`; the state read `0.4` with ha-airlock's
  user in the context. `15` gave `0.15`. `0.4` and `101` were refused
  `invalid_arguments` and recorded so.
- **A source the player does not list is refused by ha-airlock.**
  `media_player_select_source` with `Radio` returned *the source is not
  one media_player.vlc_telnet lists*. The control is the message: a call
  that reached Core would have come back as Core's refusal
  (`service_validation_error`, as `lock_open` on a lock without the
  feature did in the same run, ADR 0024 *Measured*). A listed source was
  not measured: no registered player on the test instance lists any;
  the stand-in holds it (`TestServedSourceOutsideTheListIsRefused`).
- **A media player group is refused.** A group helper over the VLC
  player and a demo player (`media_player.airlock_test_group`,
  registered) was refused `forwards` for `media_player_media_pause`
  under the same rule. A demo player was refused `unregistered`.
  A player grouped by `group_members` and a `universal` player were not
  measured: neither is on the test instance; the guards hold them.

# ADR 0030 — A source a script or an automation selects is answered from the player's list

Status: accepted, 2026-12-17 (0.83.0-dev; source in script slice,
[`notes/source-in-script-plan.md`](../../notes/source-in-script-plan.md)).
Supersedes ADR 0027 decision 5 ("a source is not read"). The reference
facts were read by Fable at core `4bd327bcfb7`; paths without a prefix
are relative to `homeassistant/`. Every Core fact is read from source,
not measured, unless the section *Measured* says otherwise.

## Context

ADR 0025 decision 3 lets `media_player_select_source` send only a source
the player lists: the gate reads `source_list` at every call and binds
the approval to it. ADR 0027 widened the content check to the services
the control tools call, but left `media_player.select_source` out
(decision 5): a script binds no list, so a script that selects a source
waited as not read whole, a client of the remote profile was refused it,
and a write was refused. It was the last service a control tool calls
that a script could not carry.

How Core handles a source:

- `source` is a required string, and the service needs the feature
  `SELECT_SOURCE` (`components/media_player/services.py:223-228`).
- Core hands the source to the integration without checking it against
  any list (`components/media_player/entity.py:498-504`).
- `source_list` is a capability attribute: it is in the state when the
  list is non-empty and the feature is set (`entity.py:704-714`), and,
  unlike the state attributes, it is kept while the player is off
  (`entity.py:734-735` returns early only for the state attributes;
  `helpers/entity.py:1152`, `:1159` write the capability attributes into
  the state in every case, `:1163-1165` the others only when available). An
  absent attribute therefore means "lists none". Whether an integration
  empties its own list while off is the integration's; it was not read.
- A universal player's list is an override attribute or the active
  child's, and its `select_source` runs the owner's command where one is
  configured, else the child's service
  (`components/universal/media_player.py:213-220`, `:234-252`,
  `:447-451`, `:678-683`): it forwards, and stays refused as ADR 0025
  refuses it.

## Decision

1. **`content` asks, the gate answers** (plan S1, S2).
   `media_player.select_source` is a known service whose one field is a
   literal string (`sourceValue`, `internal/content/services.go`); a
   template or a non-string stays unread. The `…Calling` reads of ADR
   0029 return each source on a list of its own, `Named.Sources`
   (entity, source, place), beside the calls; a source is a leaf, not a
   call to follow. The reads before them keep refusing the service, so a
   caller that does not answer cannot let one through.
2. **An answer is "does this player list this source"** (plan S4).
   `internal/gate/sources.go` reads the lists with one `get_states`,
   with the parse the direct tool uses, compared exactly. At a run and
   in a write a list is read only for the players the rules let in,
   after the entities are decided; a forwarding or unregistered player
   is unread or refused before any list is read. The written view reads
   them first (decision 8).
3. **A listed source runs by the rules; an unlisted one asks** (plan
   S3, owner chose). A source the player does not list, or a player
   without a state or whose list is not a list of text, makes the run
   wait for the owner, as unread content
   does (ADR 0026), and the approval marks the player
   (`approval.Entity.Unlisted`) without showing the source, which is
   configuration text, not an option the player offers. The direct tool
   refuses such a source; a run asks instead, so a player that lists
   nothing for a while does not make every script that uses it fail.
   A `get_states` that fails refuses the run `unresolved`, for both
   profiles.
4. **A callee's source is the run's own** (plan S5). `follow` collects
   the sources of every script or automation the run calls (ADR 0029)
   at the place of the root's call; a scene callee names no source (see
   *Consequences*).
5. **A write is decided against today's list, and every run again**
   (plan S6). `decideContent` refuses a script or an automation whose
   own or a callee's source is not listed, or whose list cannot be read,
   with `content_refused` at the source's place; the write is decided
   again when its approval is used, so a list that dropped the source
   meanwhile refuses it then. An automation fires without the gate, so
   the write is its only check; a script is checked again at every run.
   A deletion is decided by the stored configuration, so a script or an
   automation whose source is no longer listed cannot be deleted through
   ha-airlock until the list holds it again, as one holding a code
   cannot (ADR 0027).
6. **The answers bind the approval, not the lists** (plan S7).
   `ContentFact.Sources` holds each answer `{Entity, Source, Listed}`,
   sorted, in `Facts.Binding`, appended only where a source is named. A
   list that changes without flipping an answer does not ask again, and
   the record holds no list, which is data of the class `read`.
7. **The remote profile** (plan S8): a listed source is decided by the
   rules; an unlisted or unreadable one is refused `remote_profile`, as
   unread content is (ADR 0023).
8. **The written view** (plan S9) reads the lists once for every open
   item, before the rules decide it (the page is the owner's), and flags `content_refused` at the place once a written source
   is no longer listed; an item stays undecided while a list cannot be
   read.
9. **A read of the configuration** (plan S10) treats the service as any
   known service and reads no list.

### Guards

- `TestScriptWithoutCallingStillRefusesSelectSource` and the guards of
  PR #301 (`internal/content`); the catalogue guard
  `TestCalledServicesAreTheRunToolsServices` lost its exception for the
  service.
- `TestSourceListIsReadOnlyForPlayersTheRulesLetIn`,
  `TestAnswerRunIsClosedWhereNoListSaysTheSourceIsListed`
  (`internal/gate`).
- `TestServedRunSelectingAListedSourceRunsByTheRules` (membership, the
  remote case, the `Unlisted` mark),
  `TestServedSourceListChangedAfterApprovalWaitsAgain` (the answers in
  the binding), `TestServedWriteSelectingAnUnlistedSourceIsRefused`
  (with the repeat after the list changed),
  `TestServedRunSelectingASourceThroughACalleeIsChecked`,
  `TestServedWrittenScriptIsFlaggedWhenItsSourceIsNoLongerListed`
  (`cmd/ha-airlock`).

Each bit when its line was removed (PR #301, PR #303; plan §8).

## Consequences

- A script or an automation that selects a source the player lists, on
  a player the rules allow, runs without an approval, for the remote
  profile where a rule names it; before, it waited as unread and was
  refused remote.
- R2 may write a script or an automation that selects a listed source.
- A source the player does not list reaches the player through a
  script or an automation only with the owner's approval, in a run; a
  script's or an automation's write never carries it. A scene's write
  still does (below).
- A template source, a forwarding player and a player without a
  registry entry stay as before.
- **Not closed here: a scene.** A scene that sets `source` on a media
  player member makes Core call `select_source` with that text
  (`components/media_player/reproduce_state.py:93-101`), and a scene's
  state names only its entity ids
  (`components/homeassistant/scene.py:373-382`), so the gate cannot see
  the source; a scene's write accepts any attribute
  (`internal/content/content.go:188-202`). Measured below (case 8):
  such a scene runs by the rules and sets a source the player does not
  list. It is its own slice (plan S11).

## Better than others, better than before, the right cut

**Better than the comparison targets.** Core passes any text to the
integration (`entity.py:498-504`); a script's author is never told the
player does not offer it. Here the source is answered from the player's
own list before the run, at every depth, and the answer is bound to the
approval. ha-mcp runs a script by name and reads nothing (Fable's
account for the plan; not re-read on this machine).

**Better than before.** A script selecting a source was opaque: approved
unread, or refused in a write. Now it means what the direct tool means.

**The cut.** `content` stays pure and returns questions (`Sources`, as
it returns `Calls`); the gate, which alone reads Home Assistant, answers
them from live state after the verdict. The run, the write, the callee
and the written view share one answerer, so a source is an entry on ADR
0029's seam, not a mechanism of its own.

## Measured

On the test instance, 2026-12-17 (Core 2026.12.0). The VLC player
(`media_player.vlc_telnet`) the plan named lists no source (ADR 0025
*Measured*), so a measurement player was installed instead: a custom
integration `m32_player` whose one entity, `media_player.m32_player`,
has a unique id (so the registry holds it), the feature
`SELECT_SOURCE`, the list `["m32_a", "m32_b"]` and a service that sets
the list. Scripts `script.m32_a` … `m32_e`, `m32_t` and scene
`scene.m32_s` were written with the admin token; rules: `control`
allowed on the player, the scripts and the scene, `configure:script`
asked, and a rule for the remote profile allowing `control` and `read`
on the same entities. The scripts, the scene and the rules were removed
afterwards (rule set back to `454b1481…`); the player stays for the
scene slice. The negative control ran first on 0.82.0-dev, the rest on
0.83.0-dev:

- **A listed source** (`m32_a` selects `m32_a`). 0.82.0-dev: the run
  waited as unread (record: "ha-airlock does not know this service's
  data"), the remote client was refused `remote_profile`. 0.83.0-dev:
  it ran at once, the player's source became `m32_a`, the record's facts
  hold `{media_player.m32_player, m32_a, Listed: true}`; the remote
  client ran it too.
- **An unlisted source** (`m32_c` selects `m32_not_listed`). 0.83.0-dev:
  the run waited, the approval read "Run script.m32_c, which acts on or
  reads the entities listed below" with the player marked
  `unlisted: true`; the remote client was refused `remote_profile`.
- **The list changed after the approval.** `m32_e` selects
  `m32_not_listed` and `m32_a`. Approved, then the list set to
  `["m32_b"]`: the repeat returned *not run yet* and the player was not
  touched. The list set back: the repeat ran under the approval, and
  the integration logged `m32_not_listed`, then `m32_a`.
- **A template source** (`m32_t`) waited as unread: "a template is not
  accepted".
- **A write.** 0.82.0-dev refused `script_create` with a listed source
  and with an unlisted one alike (`content_refused`, "does not know this
  service's data"). 0.83.0-dev: an unlisted source was refused
  `content_refused` at `sequence[0].data["source"]`; a listed one waited
  for the approval and was written once approved. With its source taken
  off the list, the page's written view (`/api/v1/written`) turned the
  script from `allowed` to `flagged`, `content_refused` at the place.
- **A callee.** `m32_b` calls `m32_a`: ran locally and remotely, the
  facts holding the callee's hash and the answer. `m32_d` calls `m32_c`:
  waited locally, refused `remote_profile` remotely.
- **A scene** (`m32_s` sets `source: m32_not_listed` on the player), on
  both versions: allowed by the rules, no approval, and the player's
  source became `m32_not_listed`. The record's facts name only the
  player. This is the gap of plan §0, now measured.
- **While off**, the player's state kept `source_list` (Core keeps the
  capability attributes while off). This measures Core's base class with
  a player that does not empty its list; whether a real integration
  empties it is not measured.

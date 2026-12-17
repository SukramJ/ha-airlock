# Plan: `select_source` in a script or an automation (ADR 0030)

Planned by Fable on 2026-12-16 at `b77a9a7`, against Core `4bd327bcfb7`.
Every Core fact here was read in the source. None was measured, and
nothing was run on the test instance. The scene gap described below is
inferred from the code. It becomes a fact only through case 8 of the
measurement in §6.

## 0. Found first: a scene already carries a source, and nothing checks it

- A scene member `media_player.x` with the attribute `source` makes Core
  call `select_source` with that text
  (`components/media_player/reproduce_state.py:93-101`). The same path
  calls `play_media` from `media_content_id`/`media_content_type`
  (`:132-142`), a service no tool offers. It also sets the sound mode,
  the volume and the mute (`:103-128`).
- A scene's state names only its entity ids
  (`components/homeassistant/scene.py:373-382`). `readScene`
  (`internal/gate/run.go:58`) therefore cannot see the attribute.
  `content.Scene` leaves attributes open except for templates
  (`internal/content/content.go:126-165`, ADR 0008).
- Inferred, not yet measured: a scene that sets `source: "anything"` runs
  by the rules and bypasses the list of ADR 0025 decision 3. How it is handled: §3, S11.

## 1. The slice and why

A1 is built as ADR 0030. The content check learns `select_source` as a
known service. At every run, every write and in the written view, the
gate then answers one question: does this player list this source? It
is the last "unread" row of
[content-services-plan §3](./content-services-plan.md) (table, D5) that
has a tool of its own. ADR 0030 supersedes ADR 0027 decision 5 (D5 (c)).

## 2. Core facts (`homeassistant/`, `@4bd327bcfb7`, read, not measured)

- `source` is a required string. The service needs the feature
  `SELECT_SOURCE` (`components/media_player/services.py:223-228`).
- Core hands the source to the integration without checking it
  (`components/media_player/entity.py:498-504`).
- `source_list` is in the state only when the list is non-empty and the
  feature is set (`entity.py:704-714`). An absent attribute therefore
  means "lists none".
- A universal player's list is a child's attribute, and its
  `select_source` runs the owner's command
  (`components/universal/media_player.py:447-451`, `:678-683`).
- A scene is reproduced through the domain's platform
  (`helpers/state.py:53-62`).
- **Unverified:** whether common integrations drop the list while the
  player is off. S3 depends on it.

## 3. Decisions

| # | Question | Options | Choice | Made |
| --- | --- | --- | --- | --- |
| S1 | How the question rides ADR 0029's seam | (a) a `content.Call` with a new service; (b) a second list `Named.Sources []Source{Entity, Source, Place}` | (b). `Call` means "follow" (cycle, depth, the `Called` hash, `follow.go:113-131`), but a source is a leaf | by default (recommendation) |
| S2 | The content entry | — | `"media_player.select_source": keys(sourceValue, "source")` in `knownServices` (`services.go:76`); `sourceValue` takes a literal JSON string, recorded once per target. Only the `…Calling` reads return `Sources`; the old reads keep refusing. A template or a non-string stays unread | by default (recommendation) |
| S3 | An unlisted source at a run | (a) refused, as the tool refuses it (`control.go:272-275`); (b) unread: asks locally, refused remotely | (b): no regression for a player that lists nothing while it is off; the approval names the player and "not listed" | owner chose (2026-12-17) |
| S4 | Which lists are read | — | only for the members the rules let in, after `judgeNamed`; one `get_states` read; the parse of `readSources` (`facts.go:181`) is reused; a forwarding or unregistered player is unread or refused before any list is read (`run.go:283-298`) | by default (recommendation) |
| S5 | Callees | — | `readOwnRun` returns the sources, and `follow` collects them at the place of the root's call: the same meaning at every depth | by default (recommendation) |
| S6 | The write | (a) decided against today's list; (b) stays refused; (c) recorded, the run checks again | (a) and (c). An automation fires without the gate, so the write is its only check; a script is checked again at every run (ADR 0026 decision 4); S9 shows a list that changed later | by default (recommendation) |
| S7 | The binding | (a) each player's whole list, as the tool binds it (`catalog.go:765-767`); (b) the answers `ContentFact.Sources []{Entity, Source, Listed}`, sorted, appended only where a source is named | (b). An answer that flips gives another binding; whole lists would ask again on every unrelated change and put data of class `read` into the record | by default (recommendation) |
| S8 | Remote profile | — | listed: decided by the rules; unlisted or unreadable: `remote_profile` (`remoteUnread`, `run.go:311-315`); a write: `content_refused` for both profiles | by default (recommendation) |
| S9 | Written view | — | `readWritten` reads the lists. `judgeWritten` flags `content_refused` at the step once the source is no longer listed, and marks the item undecided while a list cannot be read (as `calledErr`, `written.go:519-522`) | by default (recommendation) |
| S10 | Reading such configuration | — | as for any known service; no list is read | by default (recommendation) |
| S11 | The scene gap (§0) | (a) its own slice: `content.Scene` refuses `source`, `sound_mode`, `media_content_*`, `is_volume_muted` on a media-player member in a write; (b) a scene with a media-player member is unread at a run; (c) accepted as "control of the member" | (a): case 8 measures the gap first; then its own slice for the write, the run side to follow if confirmed | owner chose (2026-12-17) |

**Open, to be checked in PR 2:** is a write's approval decided again
when the write runs? `gate.go:1332` is the only caller of
`decideContent`. If it is not decided again, the write's binding also
needs the S7 answers.

## 4. PRs

- **PR 1, `internal/content`.** `sourceValue`, the entry and
  `Named.Sources`. The "not read" exception is removed from the guard
  `internal/catalog/contentservices_test.go:19-24`.
- **PR 2, `internal/gate` + `internal/catalog`.** A security path, so the
  coordinator writes it. It adds `answerSources` and puts
  `ContentFact.Sources` into `Binding`. It wires the answers through
  `readRun`/`merge`, `follow`, `decideContent` and
  `readWritten`/`judgeWritten`. It adds the approval sentence for a
  source the player does not list. `config.yaml` goes from `0.82.0-dev`
  to `0.83.0-dev`, and the CHANGELOG entry goes in this PR.
- **PR 3.** ADR 0030 with its index entry, the measurement from §6 and
  the hand-over.

## 5. Guards (the bite is proved by removing the named line)

| Guard | Bites on |
| --- | --- |
| `TestServedRunSelectingAListedSourceRunsByTheRules` (an unlisted source waits) | the membership line of `answerSources` |
| `TestServedSourceListChangedAfterApprovalWaitsAgain` | `Sources` in `Binding` |
| `TestServedWriteSelectingAnUnlistedSourceIsRefused` | the line in `decideContent` that turns an unlisted source into a refusal |
| `TestSourceListIsReadOnlyForPlayersTheRulesLetIn` (the fake Core counts reads) | the ordering line of S4 |
| `TestServedRunSelectingASourceThroughACalleeIsChecked` | the collecting line in `follow.visit` |
| `TestScriptWithoutCallingStillRefusesSelectSource` | the `c.calling` condition on the entry |
| `TestServedWrittenScriptIsFlaggedWhenItsSourceIsNoLongerListed` | the sources line of `judgeWritten` |
| the remote-profile test, extended | `remoteUnread` for an unlisted source |

## 6. Measurement plan (172.18.4.36, objects `m32_*`, removed afterwards)

The negative control runs on 0.82.0-dev: case 1 waits as unread. The
player is `media_player.vlc_telnet`, which is registered. A `universal`
or `template` player forwards, so it does not serve.

1. `script.m32_a` selects a listed source on an allowed player. It runs
   without approval.
2. The same script with an unlisted source waits, and the approval names
   the player.
3. Approve case 2, then change the list. The run waits again.
4. A source given as a template is unread.
5. `script_create` with an unlisted source is refused with
   `content_refused`; with a listed source the script is written. After
   that list changes, the written view flags the script.
6. On the remote profile, case 2 is refused with `remote_profile` and
   case 1 runs.
7. `script.m32_b` calls `m32_a`. It behaves as case 1 and case 2 did.
8. Scene `m32_s` sets `source: "m32_not_listed"` on the player. Run it on
   both versions and record what Core sends (§0).

## 7. Better than others, better than before, the right cut

- **Others.** Core hands any text to the integration
  (`entity.py:498-504`). ha-mcp is not on this machine and was not read
  again.
- **Before.** A script that selects a source was opaque: the owner
  approved it unread, or a write refused it. Now it means what the tool
  means, at every depth.
- **The cut.** `content` only asks. The gate answers from live state,
  after the verdict. The run, the write, the callee and the written view
  share one answerer.

**Left out on purpose:** `select_sound_mode`, `play_media` and
`volume_mute`, which have no tool (D1); a feature check for
`SELECT_SOURCE`, since Core refuses it; the whole-list binding; scenes
(S11); any change to the direct tool.

## 8. PR 2 built (0.83.0-dev)

- `internal/gate/sources.go`: `readSourceLists` (one `get_states`, the
  parse of `readSources` shared as `sourceListOf`), `answer`,
  `answerSources`, `mergeSources`. `sourcesUnread` is gone.
- Run: `readOwnRun` puts the sources on `ContentFact.Sources`
  (`catalog.SourceAnswer{Entity, Source, Listed}`), `follow` collects a
  callee's at the root's call place, `merge` joins them. `decideRun`
  answers them after the entity loop, only on players the rules let in
  that neither forward nor lack an entry (`answerRun`). Unlisted or
  unreadable: ask locally with the player marked, `remote_profile`
  remotely. The binding appends the answers only where a source is
  named; the record's facts are set again after the answers.
- Write: `decideContent` answers its own and its callees' sources after
  `judgeNamed` and `decideCalled`; not listed or unreadable is
  `content_refused` at the source's place (a callee's with its own
  message). The open point of §3 is answered: the write is decided
  again at the repeat (decisions.md).
- Written view: `readWritten` reads the lists once for every open item;
  `judgeWritten` flags `content_refused` at the place, or leaves the
  item undecided while a list cannot be read.
- Guards and their bites (each line removed, red observed, restored):

| Guard | Bite |
| --- | --- |
| `TestServedRunSelectingAListedSourceRunsByTheRules` | membership in `answer`; the remote case in `decideRun`; the `Unlisted` mark |
| `TestServedSourceListChangedAfterApprovalWaitsAgain` | `c.Sources` in `Binding` |
| `TestServedWriteSelectingAnUnlistedSourceIsRefused` (with the repeat after the list changed) | the `answerSources` call in `decideContent` |
| `TestSourceListIsReadOnlyForPlayersTheRulesLetIn` (unit) | the skip of a player not let in, in `answerRun` |
| `TestAnswerRunIsClosedWhereNoListSaysTheSourceIsListed` (unit) | the fail-closed reason for a player not decided |
| `TestServedRunSelectingASourceThroughACalleeIsChecked` | the collecting loop in `follow.visit` |
| `TestServedWrittenScriptIsFlaggedWhenItsSourceIsNoLongerListed` | the flag in `judgeWritten` |
| `TestScriptWithoutCallingStillRefusesSelectSource` | PR 1 |

- The old "unread" examples (`runscripts_test.go`) use a template now;
  the "source" rows of the write tables a template source.
- Next: PR 3, ADR 0030 and the measurement of §6.

**Fable hunt over PR 2:** nothing high. Medium-low fixed: the written
view's reason for an unlisted source is redacted, as the write's is.
Lows kept, for PR 3 or later: a callee's source in a write and in the
written view has no served test (`calledSourceRefused` unpinned); a run
refused before `answerRun` records its sources as `Listed: false`;
the fail-closed branch for an undecided player is skipped where a run
names sources but no entity (unreachable: `content` puts every target in
`Control`); `calledSourceRefused` tells the client one bit about a
callee. Unverified: whether integrations drop `source_list` while the
player is off (plan §2), which would refuse writes and flag items then.

## 9. PR 3: ADR 0030 and the measurement

- [ADR 0030](../docs/adr/0030-a-source-a-script-or-an-automation-selects-is-answered-from-the-players-list.md)
  written, with its index entry; *Measured* there holds cases 1–8.
- `media_player.vlc_telnet` lists no source, so the measurement used a
  custom integration `m32_player` (`custom_components/m32_player` on the
  test instance, `media_player: - platform: m32_player` in
  `configuration.yaml`, the old file kept as
  `configuration.yaml.pre-m32`). Its entity has a unique id, the list
  `["m32_a", "m32_b"]`, and the service `m32_player.set_sources`
  (`{"sources": [...]}`) sets the list. It logs every `select_source`
  at WARNING (`/api/hassio/core/logs`). It stays for S11.
- Every case behaved as planned on 0.83.0-dev, and the negative control
  on 0.82.0-dev waited, was refused remote, or refused the write.
- **Case 8 confirmed the scene gap (§0)** on both versions: `scene.m32_s`
  with `source: m32_not_listed` ran by the rules, without an approval,
  and the player took the unlisted source. Next slice: S11.
- **Plan §2's open question:** Core keeps `source_list` while off (a
  capability attribute, `entity.py:704-714` against `:734-735`;
  measured with `m32_player`). Whether a real integration empties its
  own list while off is still not measured: VLC lists none in any
  state.
- Test instance left with: App 0.83.0-dev, rule set `454b1481…`, no
  `m32_*` script or scene, `media_player.m32_player` installed. Two
  clients approved anew (local, remote).
- **Fable's read of the ADR text:** seven sentences made precise, no
  code defect. Kept as lows: a script whose source the player no longer
  lists cannot be deleted through ha-airlock (deletion decided by the
  stored configuration, `gate.go:1322-1332`), as with a code; the
  written view reads the lists before the rules (the owner's page);
  a failed `get_states` refuses a run `unresolved` rather than asking.

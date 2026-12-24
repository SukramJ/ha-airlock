# Seam hunt, reads and the lock minimum: plan

Fable's plan for F1–F8 of [`seam-hunt-findings.md`](./seam-hunt-findings.md), 2026-12-23, on `main` at 94d008d.
Sources read: Core @357c709e39a, Supervisor @4774881 (nothing of it is needed), frontend @b87f81a6. **Nothing was run,
no instance was contacted, no guard was observed.** "Confirmed" below means: the path was read in this repository and
the Core lines named were read; none of it is measured. Section 9 says what the measurement is. Every choice is *by
default (recommendation)*; none was put to the owner.

## 0. Verdicts

All eight are confirmed at the source. F1 and F2 are wider than found (F1b, F1c, a stale capture). F1–F2 → PR 1,
F3 → PR 2, F4–F5 → PR 3, F6 and F8 → PR 4 (small fixes), F7 → no code, a recorded known weakness (PR 4, docs).

## 1. F1, F2: a text's secret, one notion

### Read

- `rows` leaves an item out by `secretState(t)`, and `t.Password` is positive evidence only:
  `password(e.Capabilities)` for an entry (`internal/resolve/resolve.go:194-196,382`), the state's `mode` for an id
  without one (`:370-372,519`). An id with neither entry nor state resolves to `Password: false`, and is kept for a
  local client; `causeUnregistered` is remote only (`internal/gate/filter.go:444-450`). An id another entity took
  resolves as that entity. **F1 confirmed.**
- Core builds a row from the recorder's row alone: `state` and `entity_id`
  (`components/logbook/processor.py:382-385`), `when` as a float of seconds for the command (`:425-433`,
  `websocket_api.py:464,508` `timestamp=True`), `context_state` and `context_entity_id` from the context's row
  (`processor.py:502-509`). The registry is asked only whether a sensor is continuous (`helpers.py:49-59`). New at
  this pin: a row may carry `attributes`, today `event_type` only (`processor.py:390-391`, `const.py:51`); it is not
  in `Rows.Keep`, so remote never gets it.
- **F1b (found while confirming), same severity as F1.** A text whose mode moved from password to text keeps its
  entry: `mode` is an option of the helper's update (`components/input_text/__init__.py:52,64-66,172`), and Core writes the
  new capabilities into the same entry (`helpers/entity.py:1259-1268`). An event names the id, so ADR 0042 cuts
  nothing; `history_read` then passes `secretState` and returns the old states, the passwords
  (`internal/gate/gate.go:1131-1133`), and so does the logbook.
- **F1c.** A local client's cut does not hold a predecessor removed before ha-airlock first saw the id
  (`gate.go:788-805`: `FirstObserved` is remote only). For a text that predecessor may have been a password.
- **F2 confirmed.** `scene_get` items go through `itemDecision` (`gate.go:1031`), the same positive predicate: a
  captured text that is gone, or whose id is another entity's now, is returned. Wider: an entry captured while the
  text was in password mode is returned once the text is in text mode; the same holds for the file read, whose
  `secretKey` asks the mode of today (`internal/gate/files.go:65-70`). Only the write path reads the captured entry's
  own `mode` (`gate.go:1514-1537`).
- A registered text whose `capabilities` are null (registered, never loaded: Core fills them at the first state write,
  `entity.py:1259-1268`) is `Password: false` today, for reads and for `Guarded`.

### Decision 1: `Password` means "not known to be in text mode"

One predicate, set in `internal/resolve` and nowhere else: for an entity of the domain `text` or `input_text`,
`Target.Password` is true unless the evidence states the mode `text`: the entry's `capabilities.mode` for a registered
one, the state's `mode` for one without an entry. Null capabilities, no state, another value: true. `secretState`
(reads) and `rules.Guarded` (control, configuration that acts) keep reading the one field, so both fail closed
together.

- Files: `internal/resolve/resolve.go` (`password` becomes `secretText(id, mode json.RawMessage) bool`; `registered`,
  `unregistered`, `states`: keep the raw `mode`), `internal/resolve/snapshot.go` (the same function; the page and the
  watcher must not differ), `internal/rules/rules.go:429-433` (the field's comment only; the JSON name in
  `internal/watch/store.go:66,76` stays, so the stored record keeps its shape).
- Options: (a) redefine `Password` — **chosen, by default (recommendation)**: one field, every consumer already wired,
  nothing can be forgotten. (b) a second field `PlainText` beside it: two notions that can disagree, the defect this
  finding is. (c) patch the three call sites: the convenience seam.
- Consequence to state in the ADR: a text never loaded since it was registered is refused to `text_set_value` as a
  password text is (`unsupported`-before-approval path of ADR 0033) until Core has written its capabilities.

### Decision 2: a recorded row of a text is read from when ha-airlock first saw it plain

`cutsOf` (`gate.go:788`) stays the one place that says from when an id's recorded rows leave. For a
`text`/`input_text` id, **for every profile**, the cut is the latest of `Removed`, `Lost`, `Unheard`, `FirstObserved`
and a new `Unveiled`; an id the record never saw is cut at now. This closes F1b and F1c for `history_read` too.

- `internal/lineage`: `Seen.Secret bool` (the read found a text not known plain); `Entry.Secret bool`
  (`json:"secret,omitempty"`), `Entry.Unveiled time.Time` (`json:"unveiled,omitzero"`): the time of the read that
  found the id plain where the read before found it secret — the same "time of the read" rule `Removed` uses
  (`lineage.go:74-79`), so the rows between the change and the read fall before the cut. `Cut` carries it. **File
  version 3**: a binary of version 2 would read the file, drop the two fields and write it back, losing cuts; with 3
  it sets the file aside and cuts every id (`lineage.go:48-57`, the precedent of version 2).
- `internal/watch/watch.go:503-505`: `Seen{…, Secret: snap.Secret(id)}`; `internal/resolve/snapshot.go`: `Secret(id)`
  from the entry's capabilities, by Decision 1's function (the snapshot reads `get_entries`, whose extended dict
  carries `capabilities`, `helpers/entity_registry.py:428,436`).
- Options: (a) the record learns the mode — **chosen, by default (recommendation)**: the cut stays one function,
  history and logbook cannot differ. (b) no recorded row of any text leaves (refuse `history_read`, drop every logbook
  row of the two domains): no file change, but it takes the history of every plain helper away for good; the fallback
  if (a)'s guard cannot be made to bite. (c) cut at the entry's `modified_at`: read as a time, which ADR 0042 forbids
  (`lineage.go:81-86`).

### Decision 3: the logbook's rows are cut like every recorder read

The logbook is a read of the recorder; ADR 0036 cut history and statistics and left it out. `Rows` gets `When string`
(`"when"`), and `rows` (`filter.go:375-470`) applies `g.cutsOf(caller, ids)` to every subject, every profile:

1. a row whose `entity_id` has a cut later than its `when` is left out, cause `cut` (new, counted like the others); a
   `when` that is not a number is treated as before every cut;
2. `context_state` is removed from a row whose `context_entity_id` has any cut: the context's row carries no time of
   its own in the answer, and a delayed action lies after the cut while its cause lies before it. Whether Core bounds
   context-only rows to the window (`components/logbook/queries/entities.py:74-86`) is **unverified** and the rule
   does not rest on it. For a remote client every id has a cut (`gate.go:796-801`), so `context_state` leaves
   `Rows.Keep` (`internal/catalog/diagnostics.go:122`);
3. no lineage record: the list is refused `lineage_unknown`, as `gate.go:765-769` does for history;
4. Decision 1 does the rest: a text without entry and state is `causeSecretState` for every profile.
- Options for the reach: (a) every subject, every profile — **chosen, by default (recommendation)**: one rule for a
  recorded row, and it closes for remote the predecessor that told where someone was (a proximity sensor's id taken by
  another sensor passes `filter.go:446-449` today). (b) texts only: a second rule beside ADR 0036 for the same
  recorder.
- Cost, stated: a local client loses the logbook rows before a removal, a lost record or an unheard change of the id,
  as it already loses the history; and `context_state` for such ids and for every text.

### Decision 4: what a scene captured

- **`scene_get`** (and `states_get`, same shape): an item of a `States` shape whose id is of the two domains is left
  out (`secret_state`) unless the item's own `attributes.mode` is `"text"` — the write path's `holdsTextState` rule
  (`gate.go:1514-1537`) as one function used by both, in `internal/gate`, applied in the item filter beside
  `itemDecision`. With Decision 1 this closes F2 and the stale capture.
- **File read**: the block under *every* `text.*`/`input_text.*` key is hidden. `plainTexts` and its `get_states` go
  (`files.go:105-125,205-210`), and with them the `unresolved` refusal of a file read. Options: (a) hide all —
  **chosen, by default (recommendation)**: the redactor reads lines, not entries (`internal/redact/yaml.go:53-61`), so
  it cannot read the captured `mode`, and what it cannot judge it hides; `scene_get` still shows a plain capture. (b)
  keep the mode of today: leaves the stale capture. (c) parse the YAML in the gate: a second YAML reader beside Core's
  loader, against ADR 0021's care.

### Guards (all `cmd/ha-airlock`, `secretstate_test.go`, built through `serve`'s constructor)

Unverified: whether `hacoretest` serves logbook rows with `when` and a lineage record through the composition root;
each guard's first step crosses that seam.

| Test | Asserts | Negative control | Bite line |
| --- | --- | --- | --- |
| `TestServedLogbookCarriesNoRowOfATextThatIsGone` | local and remote: a row of `input_text.gone` (no entry, no state) and a row it caused are absent; `omitted.secret_state` counts | the same row for `input_boolean.gone` is there for local | the `!plain` default in `secretText` |
| `TestServedLogbookCutsAPredecessorsRows` | id removed and created again as a plain text: rows before the removal absent (`omitted.cut`), rows after present; `context_state` absent on a row it caused after the cut | a row after the cut is present with its `state` | the `cutsOf` comparison in `rows` |
| `TestServedHistoryOfATextThatWasAPasswordIsCutWhereItBecamePlain` | mode password → text heard by the watcher: `history_read` and the logbook give nothing before the read that saw it plain, local profile | a text plain from its first observation gives its rows after `FirstObserved` | `Unveiled` in `cutsOf` |
| `TestServedLogbookIsRefusedWithoutALineageRecord` | `lineage_unknown` | with the record: served | the nil check in `rows` |
| `TestServedSceneReadLeavesOutATextNotKnownPlain` | three entries left out: id gone, id of a text with null capabilities, entry captured with `mode: password` of a text plain today | an entry with `mode: text` of a plain text is returned | the captured-mode check in the item filter |
| `TestServedFileReadHidesEveryCapturedText` | `scenes.yaml`: the block under a plain text's id is hidden too, and no `get_states` is sent | the block under `light.x` beside it is not | `secretKey` |
| `TestServedTextNeverLoadedIsNotSet` | `text_set_value` on an entry with null capabilities refused before the approval | with `mode: text` it waits or runs by the rule | `secretText` on null |
| `TestARecordOfVersion2IsTakenOverAndOfVersion4SetAside` (`internal/lineage`) | v2 read, written as v3; unknown version set aside, `Lost` set | — | the version switch in `load` |

`CLAUDE.md`'s guard list under "Never log or return a credential" gets the first, third, fifth and sixth name.

## 2. F3: `config_entries_list`

**Confirmed.** `passThrough` (`internal/catalog/diagnostics.go:81,205-214`) returns Core's fragment whole
(`config_entries.py:702-728`). `reason` is `str(exc)` of the integration's exception (`:779-782,801-802,819-820`), the
text Core also logs (`:786-793`); `title` is set by the flow and by the owner, and is a coordinate pair for
`buienradar/config_flow.py:106`, `weatherkit/config_flow.py:101`, `geo_json_events/config_flow.py:68`;
`error_reason_translation_placeholders` are free values. The frontend shows the translated
`error_reason_translation_key` and falls back to `reason`
(`src/panels/config/integrations/render-config-entry-error.ts:11-35` @b87f81a6): the key is the typed reason, the text
the fallback. The tool is not `LocalOnly`; `docs/rules.md:402` says coordinates leave no result in any case.

**Decision 5: the list leaves rebuilt** (ADR 0035's shape for traces). The handler decodes into a struct and returns
`{"entries":[…], "redactions":n}`, `Cleans: true`:

- every profile: `entry_id`, `domain`, `state`, `source`, `disabled_by`, `supports_options`, `supports_unload`,
  `supports_reconfigure`, `num_subentries`, `created_at`, `modified_at`, `error_reason_translation_domain`,
  `error_reason_translation_key`;
- local only: `title`, replaced by the mark where it holds two decimal numbers (a pair of coordinates), and `reason`
  through `redact.StrictText` (`internal/catalog/traces.go:108` is the caller to copy);
- never: the placeholders, and any key Core adds later.

The profile cut is the gate's: `Shape.RemoteKeep []string`, "the keys of an item a client of any profile but local is
given", applied where the remote presence keys are removed (`gate.go:1312`); `catalog`'s `TestMain` refuses a tool
that sets it without `Items`.

- Options: (a) rebuilt, two key sets — **chosen, by default (recommendation)**: the remote profile keeps the one
  diagnosis that says which integration failed, with a typed reason; consistent with ADR 0023 decision 5 (free text
  local only) without closing the tool. (b) `LocalOnly`: one line, but takes a clean, useful list from remote. (c)
  leave `reason` to the gate's redaction: free text "cannot be proven clean" (`docs/rules.md:419-421`).
- Guards: `TestServedConfigEntriesLeaveRebuilt` (local: a key Core adds is absent, a coordinate title is the mark, a
  `reason` with a URL is cleaned, count in the audit; control: a plain title is returned; bite: the struct's decode,
  by returning the raw message); `TestServedConfigEntriesGiveARemoteClientNoTitleAndNoReason` (control: the local
  client of the same test gets both; bite: the `RemoteKeep` application in the gate).
- Docs: `docs/tools.md` regenerated (description: "the reason of a failure as its key, and for a local client its
  text"); `docs/rules.md` "What no rule opens": one bullet for the remote cut.

## 3. F4: the switch behind a `switch_as_x`

**Confirmed.** The wrapper calls `switch.turn_on`/`turn_off` on the wrapped id
(`components/switch_as_x/lock.py:44-62`; `cover.py`, `valve.py` alike, not re-read line by line: **unverified**), the
switch stays registered and is only hidden (`config_flow.py:67-77`), and `Guarded` knows it by nothing
(`internal/rules/rules.go:719-741`).

Registry evidence, by commands the gate already sends:

| Evidence | Where | Use |
| --- | --- | --- |
| the wrapper's entry: `platform: "switch_as_x"`, `options.switch_as_x.entity_id` | written at every add (`entity.py:90-97,132-134`, `helpers/entity_registry.py:2380`); in `config/entity_registry/list` (`as_partial_dict`, `:393,420,422`; `components/config/entity_registry.py:60-65`) | **the evidence** |
| `hidden_by: integration` on the switch | `config_flow.py:72-74`, undone at removal (`__init__.py:137-138`) | none: the owner can unhide; a hint, not a link |
| same device | `entity.py:33-43` | none: a relay's other channels share it |
| the config entry's `options.entity_id` | not in `config_entries/get` (`config_entries.py:702-728`) | not readable |

**Decision 6.** `readGuardedDevices` (`resolve.go:220-277`, already one `list` per decision) also collects, for every
entry of the platform `switch_as_x` that `rules.Guarded` holds (a lock; a cover or valve by its class, Decision 7's
two classes), the id its options name: `r.guardedWraps`. `registered` sets `Target.GuardedDevice`'s sibling
`Target.GuardedWrap` for a `switch` so named; `Guarded` returns true for it. `e.setting(id)` (`:201`) is widened so
that a `switch` triggers the reading. The snapshot and `watch/store.go` carry the field. A wrapper whose options name
nothing (never loaded) guards nothing: recorded.

- An ordinary wrap stays open: a `light`, `fan` or `siren` wrapper is not `Guarded`, a cover without a guarded class
  neither; only the wrapper's own guard reaches through. A test pins it.
- Effect: the switch asks at every call, is refused to remote and is not named by configuration that acts — the
  wrapper's own treatment.
- **The limit, decided:** the minimum follows a link the *registry* states. Group locks and covers have guarded
  members already (a member is its own lock or classed cover). A template lock or cover, a script behind a helper, or
  an integration that offers a lock and a plain relay switch on one device names what it drives in its own
  configuration, which no registry command carries (`config_entries/get` holds no options). Those are not followed;
  `docs/rules.md` tells the owner to put `ask` or `deny` on the driven switch. Widening by "same device" was weighed
  and not taken (ADR 0033 drew that line at `config` entities and buttons).
- Options: (a) the options link — **chosen, by default (recommendation)**; (b) every hidden switch: guesses; (c) every
  switch on a device with a guarded entity: guards relays wholesale.
- Guards: `TestServedSwitchBehindALockIsUnderTheLockMinimum` (allow-all rule: `switch_turn_on` waits, remote refused
  `remote_profile`, a script naming it refused; control: the switch behind a `light` wrap runs; bite: the
  `guardedWraps` lookup in `registered`); `TestServedSwitchBehindAGarageCoverIsUnderTheLockMinimum` (class from the
  registry and, separately, from the state; control: cover without class).

## 4. F5: the class Core shows

**Confirmed.** Core writes `device_class` from the entry or the entity (`helpers/entity.py:1178-1182`), then lets
`customize:` overwrite any attribute (`:1321-1327`). A registered entity is resolved from the entry alone
(`resolve.go:281-286,381`); `readGuardedDevices` too (`:263`).

**Decision 7: two readings, each for its purpose.**

- `Target.DeviceClass`, which the `device_classes` selector matches (`rules.go:513`), is **the class Core shows**: the
  state's where the entity has a state, else the entry's. That is ADR 0007's definition and what the owner sees;
  today's code departs from it.
- `Guarded` asks the strictest: `Target.DeviceClass` **or** a new `Target.RegistryClass` (the entry's, where it
  differs). A `customize:` that takes `garage` away does not open the door; one that adds it guards.
- `readGuardedDevices` and the snapshot use the same helper `classes(entry, state)`.
- Options for the selector: (a) the shown class — **chosen, by default (recommendation)**; (b) match either class: an
  `allow` over `window` would then open what the owner sees as `garage`; (c) effect-dependent matching: breaks
  `rules`' one matching function.
- Cost: `get_states` once per decision that names a registered entity (cached in `r.read`; lists already share one
  `Registries`). Options: (a) always — **chosen, by default (recommendation)**, one path, the selector is right for
  every domain; (b) only for covers and valves: the selector stays wrong for a customised sensor; (c) only where the
  set holds a class selector: `resolve` would have to know the rules. Section 9 measures the call; above 100 ms on the
  owner-sized instance, (b) plus a recorded limit is the fallback.
- Fail closed: `get_states` fails → the decision is `unresolved`, as for an unregistered id today
  (`resolve.go:325-328`). No state: the entry's class alone.
- Guards: `TestServedCoverCustomisedOutOfGarageStillWaits` (entry `garage`, state `window`; control: both `window`
  runs; bite: `RegistryClass` in `Guarded`); `TestServedCoverCustomisedToGarageWaitsAndMatchesADenyOverTheClass`
  (bite: the state's class in `registered`); `TestServedSettingOnADeviceWhoseCoverIsCustomisedToGarageWaits` (bite:
  the helper in `readGuardedDevices`). Tiers: one case per effect of the selector (allow, ask, deny).

## 5. F6: a scene's members

**Confirmed** (`internal/gate/run.go:61-118`): the members are the state's `entity_id`; the file is compared only
where a member's entry decides. Writing that attribute takes an administrator's `POST /api/states` or the owner's
`customize:` — both inside what the owner already trusts, hence low.

**Decision 8 (smallest sound fix).** For a scene with a key, the editor's file is always read and its entities'
*names* compared with the state's members; a difference is "not read whole" (asks, refused remote). `content.Scene`
still runs only where a member's entry decides, so no scene that runs today is newly refused for its entries. A 404 or
a scene without key keeps today's behaviour: Core exposes the loaded entities nowhere (`run.go:125-137`), **recorded
as the limit**. Cost: one REST read per scene run. Not taken: treating every 404 as unread (every scene of an included
file would ask). Guard: `TestServedSceneWhoseStateNamesOtherEntitiesThanItsFileWaits` (control: equal names run by the
rule; bite: the comparison).

## 6. F7: denied or absent

**Confirmed.** Under *everything* allowed plus a deny by label, area, device or integration, an id without entry
matches the allow and is answered `unregistered` or by the handler (`gate.go:760-762,1179-1182`,
`internal/catalog/scenes.go:107`, `automations.go:86`), a denied one by the rules. A client that guesses an id learns
"exists and is held back".

**Decision 9: recorded, not fixed.** Options: (a) answer an absent id as denied wherever a deny by selector could
apply: every typing error then reads "the owner's rules do not allow this call" in the most common rule set, and a
model reports a prohibition that is none; (b) one vague sentence for both: degrades every refusal, and three answer
paths (gate, handlers, `states_get`'s `missing`) would have to be made alike and kept so; (c) record — **chosen, by
default (recommendation)**: the leak is one bit per guessed id, the id is in the audit record, and the owner has an
exact remedy. `docs/rules.md` says: a deny hides an entity from lists, not from a client that names its id; who wants
an entity's existence hidden allows by label or area instead of *everything*.

## 7. F8: the fresh reading's anchor

**Confirmed** (`internal/watch/watch.go:347-356,408-411`): `refused` survives failures of other kinds, and the window
starts at the subscription. **Decision 10:** the watcher keeps `refusedAt`, the time of the last refused connection,
and sets `freshUntil = refusedAt + freshWindow`; `RetryMin` is one second (`:116`), so a start still fits. A reading
later than that only adds, ADR 0048's safe side. Guard (`internal/watch`): `TestAReadingLongAfterTheRefusalOnlyAdds`
(refusal, a failure of another kind, clock +11 s, subscription: a url_path gone from the list stays learned; control:
within the window it leaves; bite: the anchor).

## 8. Pull requests, ADRs, documents

All four touch security paths: implemented in the coordinating session (Opus), Fable reads each before it merges. No
agent writes `resolve`, `gate`, `rules`, `lineage`.

1. **PR 1 `fix/seam-hunt-reads`** (high, first): Decisions 1–4. **ADR 0049** "A text's secret is what it was, and the
   logbook is cut like every recorded read": amends 0033 decision 4, 0036 (the logbook; a text's cut for every
   profile), 0023 decision 3 (`context_state`), 0042; carries Decision 5 with an order of building, and Decision 9
   under *Known weaknesses*.
2. **PR 2 `fix/config-entries-rebuilt`**: Decision 5; `docs/tools.md`.
3. **PR 3 `fix/minimum-follows-the-link`**: Decisions 6–7. **ADR 0051** "The lock minimum follows what the registry
   links and the class Core shows" (0050 is the state plan's): amends 0010, 0033, 0007's class; records the limit of
   Decision 6 and Decision 8.
4. **PR 4 `fix/seam-hunt-lows`**: Decisions 8, 10; `docs/rules.md` for F7. No ADR for F8: the code is brought to ADR
   0048 decision 3's "within ten seconds of it"; the index line of 0048 is not touched.

Landed ADRs are not edited; `docs/adr/README.md` gets the two lines with their "amends". `docs/rules.md`: `:399-403`
(the logbook: rows before an id's cut, no `context_state` for remote), the lock-minimum bullets near `:379-392` (the
wrapped switch, the stricter of two classes, a text never loaded), "What no rule opens" (F3, F7's sentence).
`CLAUDE.md`: the state paragraph's logbook and minimum clauses, the guard list.

`CHANGELOG.md`, `[Unreleased]`:

- Fixed (security): the logbook and the history no longer return what a text held while it was, or may have been, in
  password mode: a removed text, an id another entity took, a text switched to text mode.
- Fixed (security): `scene_get` leaves out a captured text not known to be plain; a file read hides every one.
- Changed: logbook rows before an id's cut are left out; remote gets no `context_state`; `entity-lineage.json` is v3.
- Fixed (security): `config_entries_list` is rebuilt; a remote client gets no title and no reason text.
- Fixed (security): the switch behind a `switch_as_x` lock, guarded cover or gas valve is under the lock minimum; a
  class set by `customize:` counts, the stricter of both.
- Fixed: a scene whose state and file name different entities waits; the fresh dashboard reading counts from the refusal.

A release follows PR 4 (the coordinator's call); `make race` before it.

## 9. To measure on the test instance (free to use; `m_*` objects and demo only)

Each on an unreleased build by `tools/measure` (ADR 0043), with its control:
1. `input_text.m_pw` in password mode, set twice, removed; a plain `input_text.m_pw` created under the same id:
   logbook and history, local, show nothing before the removal (control: 0.112.3 shows it — this is also the first
   *measurement* of F1).
2. `input_text.m_mode`: password → text through the helper's dialog; whether an event reaches the watcher and
   `Unveiled` is written (unverified: that Core fires `entity_registry_updated` for a capability change alone).
3. Whether a context row can predate the window (an automation with a delay): decides only how Decision 3.2 is worded.
4. A scene capturing a password text, then the text switched to text mode: `scene_get`, `config_file_read`.
5. A failing config entry and one of `buienradar` (demo coordinates): the list, local and remote.
6. `switch_as_x` over demo switches: a lock wrap and a light wrap; the entry's `options` as
   `list` returns them (the evidence itself — Decision 6 is **not performable** if the key is absent there), and after
   a rename of the switch.
7. `customize:` with `device_class` on a demo cover, both directions; the duration and size of `get_states` there and,
   read-only, on the owner's instance.
8. Core restart with a held-back connection: the fresh reading within and after ten seconds of the refusal.

### Point 5, measured 2026-12-24 (0.114.1, Core 2026.12.3)

A throwaway custom integration whose entries fail with a crafted text, a
`filesize` entry whose file was removed, and a `buienradar` entry:

- **As decided:** `retry`, `error` and `auth` failures with the text `Cannot
  connect to 'canary-quoted-57' for token=canary-token-57 at 47.1234, 8.5678`
  left as `Cannot connect to [redacted] for [redacted] at [redacted]` for a
  local client. `buienradar`'s title and `Home 47.1234, 8.5678` left as
  `[redacted]`. A remote client got `[redacted]` for every title and reason
  text, the state, and the key where it has a key's form. Control: Core's own
  answer to the administrator holds every canary.
- **Found, low: a placeholder's value leaves inside the text.** An exception
  raised with a translation key and domain and no message of its own has the
  translated message as its text,
  with the values filled in (`homeassistant/exceptions.py:50-52`,
  `helpers/translation.py:497-502` @357c709e39a). Core listed `No connection to
  canary-placeholder-57`, and the local client was given it whole;
  the key without a translation, replaced as a key (`[redacted]`),
  left as the text `Canary Key 57`. "Never: the placeholders" of decision 5
  holds for their own key only. The remote profile is not concerned. The
  served test does not see it: its placeholder's value is not in its reason.
  Fixed since: `cleanReason` in `internal/catalog/config_entries.go`,
  guard `TestServedConfigEntryReasonLosesItsPlaceholders`; measured below.
- **As stated:** what a text says without quotes stays, here the path in
  `Can not access file /config/www/m57-canary.txt`.

**The fix, measured 2026-12-24** (build of 16aeb74, Core 2026.12.3), the same
integration with more messages, each translated and filled in by Core. The
control is 0.114.1 against the same entries. `reason` for a local client:

| Core's text | 0.114.1 | the fix |
| --- | --- | --- |
| `No connection to canary-placeholder-57` | whole | `No connection to [redacted]` |
| `Host canary-placeholder-57 answered 4711 to canary-placeholder-57` | whole | `Host [redacted] answered [redacted] to [redacted]` |
| `Used 12.35 GB on canary-placeholder-57`, the value 12.3456 | whole | `[redacted]` |
| `Device canary-placeholder-57 rejected key 'canary-secret-57'` | the quoted value replaced, the other not | `[redacted]` |
| `Canary Key 57`, a key without a translation | whole | `[redacted]` |
| `No connection to {host} as {user}`, one value missing, so none filled in | `No connection to [redacted]` | `[redacted]` |
| `No answer in time`, no values | whole | whole |

The texts without a translation left as before, and a remote client got
`[redacted]` for every reason from both. No value of the integration was in
either client's answer from the fix.

## 10. Lines for `notes/decisions.md` (all *by default (recommendation)*, 2026-12-23, seam hunt)

- `Target.Password` means "a text not known to be in text mode"; null capabilities and no state are secret (ADR 0049, 1).
- A text's recorded rows leave from when ha-airlock first saw it plain, every profile; lineage file version 3 (0049, 2).
- The logbook is cut by `cutsOf`, every subject and profile; `context_state` goes where its id has a cut (0049, 3).
- A file read hides every captured text; `scene_get` returns one only where the entry states `mode: text` (0049, 4).
- `config_entries_list` is rebuilt; title and reason text local only, placeholders never; `Shape.RemoteKeep` (0049, 5).
- The minimum follows a guarded wrapper's `options.switch_as_x.entity_id`; template and same-device links are a
  recorded limit (ADR 0051, 1).
- The selector reads the class Core shows, the minimum the stricter of state and registry; `get_states` at every
  decision over a registered entity (ADR 0051, 2).
- A scene's file names are always compared with its state; one without a readable file stays as it was (0051, 3).
- F7 (denied or absent told apart under allow-everything) is a known weakness, documented with the remedy; not fixed.
- The fresh dashboard reading is counted from the last refusal.

## 11. For the owner

Nothing under `CLAUDE.md`'s hard limits: no Never-list boundary, no CGo, no dependency, no write to the owner's Home
Assistant, and the audit log only gains a cause (`cut`), which ADR 0037 allows. Named in the status, not asked: a
remote client loses `context_state`, and a file read hides plain texts' captures too.

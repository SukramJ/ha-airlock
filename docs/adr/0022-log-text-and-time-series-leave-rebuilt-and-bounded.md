# ADR 0022 — Log text and time series leave rebuilt and bounded; raw logs only for the local profile, through Core

Status: accepted, 2026-12-09. Continues tier R0 (`CONCEPT.md` §4: history
and statistics; Core, Supervisor, host and App logs). Decided by default
(recommendation); `notes/decisions.md`. The plan with the options is
[`notes/r0-diagnose-plan.md`](../../notes/r0-diagnose-plan.md) §2, D2–D11;
its facts were read by Fable at core@`7cabde12812`, frontend@`b92b7af`,
supervisor@`0097bc7`; the repository's own lines at `bc6dc8e`. The plan
named the ADR "proposed"; it is accepted, as every ADR here, because a
landed ADR is not edited. Decisions 7 to 11 are built only after the
measurements M5–M7 of the plan (§5); where a measurement contradicts a
fact below, a new ADR amends this one before anything is built on it.
Paths under `components/` are below `homeassistant/` of Core.

## Context

- **Log text quotes what the owner configured.** Core logs a schema error
  with the value it refused: the message ends in `'<path>', got <repr of
  the value>` (`config.py:496-503`) and replaces the value only where
  the schema library marks it secret (`:493-494`). Integrations log
  resource URLs and response bodies (`components/rest/data.py:182`,
  `:188-190`, `:217-221`). Measured on the test instance (Core
  2026.12.0): a `!secret` value of an invalid entry in a YAML
  integration's configuration reached `system_log/list` unmarked. `system_log_list` rebuilds its messages
  since 0.69.1-dev (`redact.LogText`); this ADR makes that the rule for
  every log text.
- **History and statistics are documented WebSocket reads.**
  `history/history_during_period` requires `start_time` and `entity_ids`
  (`components/history/websocket_api.py:97-107`; the frontend sends it
  from `src/data/history.ts:116-128`) and filters by the user's
  permission only (`:142-144`); ha-airlock's user is an administrator,
  so Core filters nothing. `recorder/statistics_during_period` requires
  `start_time`, non-empty `statistic_ids` and `period`
  (`components/recorder/websocket_api.py:287-311`; frontend
  `src/data/recorder.ts:236-253`); `recorder/list_statistic_ids` lists
  them (`:343-355`). No recorder read filters by permission
  (`:248-311`, `:329-355`). A statistic id is an entity id or an
  external `domain:name` (`components/recorder/statistics.py:476-489`).
  The recorder's writes (`clear_statistics`, `import_statistics` and
  three more, `components/recorder/websocket_api.py:393`, `:472`,
  `:523`, `:549`, `:615`) are administrator
  commands.
- **A state over time can be a location.** `redact.JSON` removes
  `latitude` and `longitude` by key anywhere; the state of a
  `device_tracker` is the zone it is in
  (`components/device_tracker/entity.py:340-354`), and its history is
  where a person was. A `person`'s state is taken to be the same
  (unverified, its source not read).
- **Supervisor, host and App logs reach Core's user through Core's view
  `/api/hassio/{path}`** (`components/hassio/http.py:115-120`): an
  administrator may GET `core`, `supervisor`, `host` and
  `addons/<slug>` logs (`PATHS_ADMIN`, `:52-65`); Core adds its own
  Supervisor token (`:160-161`) and forwards the query (`:180`). The
  Supervisor reads `?lines=`, 100 by default
  (`supervisor/api/host.py:112`, `:367-381`). The frontend reads the
  same paths (`src/data/hassio/supervisor.ts:163-186`, `:227-237`;
  `src/data/hassio/addon.ts:182`). The App's role stays `default`, as
  ADR 0018 decision 1 set it. The answer is text; `hacore`'s REST client
  decodes JSON only, and a declared endpoint admits no query.

## Decision

### Log text

1. **Every log text leaves through `redact.LogText`**, after ANSI colour
   codes are removed (as Core does for its raw log,
   `components/system_log/stream.py:47`). A line of a form Core's
   configuration check writes is rebuilt to where the error stands; for
   loggers that speak about the owner's files a line of no known form is
   replaced whole; other text loses mappings, lists, quoted texts other
   than entity ids, a `got` tail and a URL's user, path and query. This
   is the rule `config_check` (ADR 0020) and `system_log_list`
   (0.69.1-dev) already follow; there is one redactor for log text, not
   one per tool.
2. **The limit is stated, not hidden.** Free text from thousands of
   integrations cannot be proven clean. `docs/` and `SECURITY.md` say
   so; every log result carries `redactions` and is marked untrusted
   third-party text. A log read has no entity to decide on: it stays
   `SourceNone`, decided by `rules.Decide` as a call about no subject
   (`internal/gate/gate.go:668-669`, `:730`), so only a rule over
   everything that allows its class opens it.

### History and statistics

3. **`history_read`** on `history/history_during_period`: `SourceNamed`,
   `TargetEntity`, class `read`; every named entity is decided by the
   rules, and an id the registry does not know is denied, since Core
   would answer for any id of valid shape
   (`history/websocket_api.py:137-140`). Every parameter is sent
   explicitly; `no_attributes` and `significant_changes_only` are true
   by default. The answer is reshaped to
   `{entities: [{entity_id, states}], truncated}`. `history/stream`, a
   subscription (`:422-435`), is not built: it belongs to the event
   capture.
4. **History is bounded.** At most 20 entities, a window of at most
   7 days, 2000 states in all, cut oldest first with `truncated`; an end
   before the start is refused. The logbook, which Core builds whole
   before the limit cuts it (`components/logbook/websocket_api.py:463-515`
   @cdb49efc161), is read over at most 7 days for up to 20 named entities
   and at most 24 hours without.
5. **`statistics_list` and `statistics_read`.** The list is
   `SourceListed` over `statistic_id`; an external statistic drops out,
   because no rule can select it. The read, on
   `recorder/statistics_during_period`, is `SourceNamed` over entity ids
   only; an id holding `:` is refused by name. At most 20 ids, `period`
   required, 2000 rows, `truncated`. Not built: the single-statistic
   read, metadata and validation (later, on the same pattern); the
   recorder's writes are never R0.
6. **A location over time is decided like a location now.** Coordinates
   fall by key, and a pair of them under any key, as in every result
   (*amended 2026-12-31*); a log line loses such a pair as well. For the local profile the owner's
   rule over the entity decides. For the remote profile `history_read`
   refuses `device_tracker` and `person` in code, whatever the rules
   say. This is stricter than `states_get`, which today serves a
   person's present zone to the remote profile where a rule allows
   `read` (the remote floor is by tier only, `internal/gate/gate.go:500-509`
   @`bc6dc8e`): a path over a week says more than a place now. Whether
   `states_get` gets the same floor is decided with the remote profile's
   slice.

### Supervisor, host and App logs

7. **The route is Core's view.** `GET /api/hassio/<provider>/logs?lines=N`
   as ha-airlock's own Core user; no `follow`, no `boots`, no `Range`.
   The App gets no Supervisor role.
8. **Two tools.** `supervisor_log_read` over a closed set
   `core | supervisor | host`, class `diagnose`, `SourceNone`.
   `app_log_read`, class `diagnose`, `SourceNamed` over `TargetApp`.
   The own App and `self` are refused in `gate.Decide`, which does so
   for every named App tool (`internal/gate/gate.go:832-841`
   @`bc6dc8e`), and in the confined connection, which today checks the
   own App only for a service call (`internal/gate/confine.go:145-148`,
   `:355-372`) and gains the check for the log path (decision 11).
   An App is matched only by a rule over everything (ADR 0019); a rule
   `diagnose` over all opens both log tools, and, since `app_list`
   is declared `read` (see Open), the owner opens App logs apart from
   App reads by the class. Plugin logs
   (`dns`, `audio`, `cli`, `multicast`, `observer`) are not built.
   `host` stays in the set: the host journal measured (M7,
   `notes/r0-diagnose-plan.md` §5a) carries the host name, network
   addresses and a connection UUID, no credential and no hardware
   address; it is read by the local profile only (decision 9) and only
   where a rule over everything allows `diagnose`. Wi-Fi network names
   were not measurable on the wired test host. Core's view serves the own
   App's log as any other (M6): the refusal above is the only thing that
   closes it.
9. **No raw log reaches the remote profile**, a floor in code beside the
   one for R3 and R4. Whether `system_log_list`, which is rebuilt rather
   than raw, stays open to the remote profile is decided with the remote
   profile's slice.
10. **Bounds.** `lines` 100 by default, at most 500; a line is cut at
    2000 bytes; the answer is read to at most 256 KiB before redaction.
    The result is `{lines, redactions, truncated}`.
11. **Two seams in the confined connection** (a security path). A
    declared REST endpoint may name one fixed query key with an integer
    the gate bounds (`lines`), and the confined connection gains a text
    read with its own byte limit. Every other query, and a path that
    holds `?`, stays refused. The connection refuses an App log path
    that names the own App or `self`, as it does for an App service
    call. Rejected: a `Range` header (a byte offset
    the model would choose); wrapping text as JSON inside the tool (the
    connection would then not know the read is text and could not bound
    it).

## Better than others, better than before, the right cut

- **Better than others.** ha-mcp hands logs as they are to a client it
  trusts (`CONCEPT.md` §9); Core's own `mcp_server` reads Core and
  Supervisor logs as an LLM tool (`hassio/llm.py:45`, cited in §9). Here
  a log line is rebuilt before it leaves, a time series holds only the
  entities the rules allow, all or nothing per entity, and the remote
  profile reads no raw log and no presence history.
- **Better than before.** A leak that was served (`system_log_list`
  before 0.69.1-dev) is closed, and `config_check`, `system_log_list`,
  `repairs_list_issues` and the new log reads share one rule.
  History and statistics enter on the rules that already decide
  `states_get`, not on a rule of their own.
- **The right cut.** Text redaction lives in one package; time series
  stand on the entity rules; logs are decided as every read with no
  entity already is, by a rule over everything; the Supervisor is reached
  through Core, so no new role and no rating point are spent. The two
  seams are the smallest that let the connection, not the tool, bound
  what is read.

## Order of building

PR 1 (`redact.LogText`, `system_log_list`, 0.69.1-dev) is merged. PR 3:
`history_read`, `statistics_list`, `statistics_read` (decisions 3–6).
Measurements M5–M7. PR 4: the two seams (decision 11). PR 5: the two log
tools (decisions 7–10). PR 4 and 5 may form the next slice.

## Guards

Plan §4: G1–G3 (built with PR 1); G4
`TestHistoryIsDecidedPerNamedEntity`, G5
`TestRemoteClientReadsNoPresenceHistory` (PR 3); G6
`TestConfinedRestQueryIsTheDeclaredKeyOnly` (PR 4); G7
`TestOwnAppLogIsRefused`, `TestRawLogsAreRefusedForRemote` (PR 5). Each
with its bite proof.

## Open

- *Decided 2026-12-10, with PR 5:* `app_list` stays class `read`, as
  the code declares (`internal/catalog/apps.go:178` @`bc6dc8e`), and
  ADR 0019 decision 12's `diagnose` is the word corrected. `diagnose` is
  free text about no listed subject; `app_list` is a filtered list of
  Apps. So the owner opens the App list and the App logs apart, by the
  class (`notes/decisions.md`, 2026-12-10; `notes/r0-diagnose-plan.md`
  §5c).
- *Closed by [ADR 0044](0044-an-external-statistic-is-decided-by-its-source.md):*
  a rule selects an external statistic by *everything* or by
  `integrations` over its source, and two tools read them. Was:
  external statistics (`domain:name`) are not read (decision 5); how a
  rule could select one is left open.
- *Closed by [ADR 0045](0045-a-statistic-is-summarised-and-validated-as-its-rows-are-decided.md):*
  the single-statistic read is `statistics_summary` and
  `external_statistics_summary`, the validation `statistics_validate`;
  no metadata tool, the two lists carry every field of Core's metadata.
  Was: decision 5's "not built: the single-statistic read, metadata and
  validation".

## Unverified

- What an App prints beyond the five measured (M6); Wi-Fi network
  names in the host journal (M7, wired test host). M5 is measured:
  `text/plain`, the query passed on unchanged, no upper bound of the
  Supervisor's own (plan §5a).
- The history answer for an entity the recorder excludes; how long
  5-minute statistics are kept.
- What makes the schema library mark a value secret (`config.py:493-494`;
  the library was not read).
- `LogText` over a value that spans lines: the weakness left open for
  `config_check` carries over.

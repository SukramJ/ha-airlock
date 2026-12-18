# ADR 0036: a removed predecessor's rows and the cause per item (plan)

Fable's fact note, read at ha-airlock `0eee7bf`, core `4bd327bcfb7`.
Closes ADR 0023 *Open* (D9 and the in-force cause per item).

## 1. Facts (from the fact note; re-read before they enter code)

- A registered id answers `history_read`/`statistics_read` with a
  removed predecessor's rows (`docs/rules.md:412-417`, ADR 0023 Open).
- Core cannot tell them apart: a re-created entity gets its deleted
  entry's `created_at` back (`helpers/entity_registry.py:1688-1695`),
  kept 30 days (`:97`, `:2768`).
- The recorder acts on renames only
  (`components/recorder/entity_registry.py:39-44`); that it purges
  nothing on removal is inferred from that file alone (unverified).
- Removal fires `action="remove", entity_id`
  (`helpers/entity_registry.py:1867-1871`); the watcher subscribes
  (`internal/watch/watch.go:46-49`) and hands on the type only (`:297`).
- `itemDecision` returns bare denies (`internal/gate/gate.go:948-962`);
  the audit holds `Omitted int` (`internal/audit/audit.go:122-124`).

Unverified, to read first: the watcher's baseline record
(`internal/watch/store.go`); whether ha-airlock's user receives the
event's data (`auth/permissions/events.py:30-50`); ADR 0023's statistics
lines (`components/recorder/statistics.py:2095-2192`); how ha-mcp and
Core's `mcp_server` treat a predecessor (comparison targets).

## 2. Decisions

| # | Decision | Made |
| --- | --- | --- |
| R1 | Slice: remote-profile closure as ADR 0036, before the release slice | by default (recommendation, Fable) |
| R2 | An id whose predecessor may predate the first observation: cut at "first observed" for the remote profile only; local uncut, the limit stated | owner chose |
| R3 | The release and hardening slice (first tag, AppArmor allow-list) follows directly | owner chose |
| R4 | The audit counts filtered items per cause, never ids (keeps `gate.go:611-612`) | by default (recommendation) |
| R5 | Removals in a file of the watcher's own, not derived from the audit log | by default (recommendation) |
| R6 | A statistics `change` across the cut is refused, not recomputed | by default (recommendation) |
| R7 | A removal record is kept while the id is registered | by default (recommendation) |

## 3. PRs

1. The listen seam hands on `action` and `entity_id`; the watcher
   records removals in its own store; ids missing between two baseline
   passes are recorded at pass time (covers downtime); first-observed
   time per id (R2).
2. The gate cuts `history_read`/`statistics_read` at the last recorded
   removal (no start state before it, statistics from the next full
   period, no `change` across it); remote: at first observed as well.
3. `itemDecision` returns a cause (`removed`, `secret_state`,
   `presence`, `rules`); the audit counts per cause.
4. The page's in-force view shows the cause.
5. ADR 0036 with *Measured*, `docs/rules.md`, `CONCEPT.md`, ADR index.

## 4. Guards (bite line)

- `TestARemovedPredecessorsRowsDoNotLeave` — drop the cut.
- `TestARemovalWhileNotListeningIsRecordedAtTheNextPass` — skip the
  baseline comparison.
- `TestARemoteReadStartsAtFirstObserved` — drop the remote cut.
- `TestAFilteredItemsCauseIsCountedNeverNamed` — write an id into the
  entry.

## 5. Measurement (test instance)

Create `input_boolean.m37_x`, switch it, delete and re-create it, read
history and statistics as a local and a remote client: on 0.97.0-dev
(negative control: the predecessor's rows leave), then on the new
build. Repeat with the App stopped during the deletion.

# Seam hunt, 2026-12-23: findings

Three read-only hunts (Fable) over `main` at 94d008d (0.112.3), each
across slices that had been reviewed alone. Core @357c709e39a, Supervisor
@4774881. Read from the source; nothing measured yet. Plans:
[reads and minimum](./seam-hunt-reads-plan.md),
[state and restore](./seam-hunt-state-plan.md).

## Reads and the lock minimum

- **F1, high.** `logbook_events` gives a local client the rows of a
  password-mode text that was removed, or whose id another entity took:
  the row's `state` (and `context_state` of rows it caused) is the
  password. `internal/gate/filter.go:436-456` leaves out an unregistered
  id for remote only; `internal/resolve/resolve.go:370-372` knows no mode
  for it; the logbook declares no cutter. Core answers from the recorder
  without the registry (`components/logbook/helpers.py:49-59`,
  `processor.py:382-385`). `history_read` refuses the same id
  (`internal/gate/gate.go:758-762`). Remote rows are not cut either.
- **F2, medium.** `scene_get` returns what a scene captured of such a
  text (`internal/gate/gate.go:1024-1040`, `internal/catalog/scenes.go:191`);
  the file read (`internal/gate/files.go:60-71`) and the write path
  (`gate.go:1514-1537`) hide or refuse it.
- **F3, medium.** `config_entries_list` passes `reason` (an integration's
  exception text, `core/homeassistant/config_entries.py:779-793`) and
  `title` (coordinates for some integrations) through, to a remote client
  too (`internal/catalog/diagnostics.go:50-82,205-214`).
- **F4, medium.** The switch behind a `switch_as_x` lock (or garage,
  door, gate cover, gas valve) is controlled as a plain switch
  (`internal/rules/rules.go:719-741`;
  `core/homeassistant/components/switch_as_x/lock.py:44-62`,
  `config_flow.py:72-74`, `entity.py:34-43`).
- **F5, medium.** A cover or valve whose device class is set by
  `customize:` escapes the lock minimum and the device-class selector:
  the class is read from the registry only
  (`internal/resolve/resolve.go:288-293,381`;
  `core/homeassistant/helpers/entity.py:1178-1182,1321-1327`).
- **F6, low.** A scene run is decided over the state's `entity_id`
  attribute, which `POST /api/states` (administrator) or `customize:`
  overwrites; the file is compared only where a member's entry decides
  (`internal/gate/run.go:61-118`).
- **F7, low.** Under allow-everything plus a deny over a label, area,
  device or integration, a named call answers a denied registered id and
  one that does not exist differently (`internal/gate/gate.go:760-762`,
  `:1168-1171`, `:1219`; `internal/catalog/scenes.go:107`,
  `automations.go:86`).
- **F8, low.** The fresh dashboard reading is anchored at the
  subscription, not at the refusal: a failure of another kind between
  the two stretches ADR 0048's ten seconds
  (`internal/watch/watch.go:347-356,408-411`).

## State and restore

- **F9, medium.** A restore puts revoked grants, a released kill switch
  and older rules in force without a word on the page; a backup of the
  stopped App (no manifest) leaves no record at all
  (`cmd/ha-airlock/backup.go:37-45`, `internal/snapshot/snapshot.go:362-370,394-413`).
- **F10, medium.** A restore moves the lineage back: the removal of an id
  first seen after the backup is forgotten, a local client reads the
  predecessor's rows (`internal/lineage/lineage.go:149-155,281-290`,
  `internal/gate/gate.go:793-804`).
- **F11, low.** A restore unlearns a YAML dashboard learned after the
  backup (`internal/dashmodes/dashmodes.go:111-123`).
- **F12, low.** An unreadable lineage file is set aside before its
  replacement is written: a failure between makes the next start read "no
  record was kept", `Lost` empty (`internal/lineage/lineage.go:156-168`).
- **F13, low.** A revocation's write error is dropped and the start never
  reads the record: a kill or a failed write revives the grant
  (`internal/oauth/store.go:366-369,435-452`).
- **F14, low.** A snapshot between a write's intent and its journal
  record: after a restore the change stands in Home Assistant without an
  undo (`internal/gate/gate.go:1592-1607`). Not confirmed by the
  coordinator.
- **F15, low.** A rate-limited refusal is recorded without spending
  allowance, so the log grows without bound, against the comment at
  `internal/gate/gate.go:364-365`; the hook and the restore read the log
  whole (`internal/snapshot/snapshot.go:198,375`).

ADR 0048 *Unverified*, answered by reading: Core refuses no connection
while the same instance runs. The listener is bound once, listens from
`start()` and closes only in `stop()`
(`components/http/server.py:340-363,647-663,747-768`); a changed HTTP
configuration waits for a restart (`components/http/websocket_api.py:126-185`).
Causes outside Core (a host firewall, a full backlog with
`tcp_abort_on_overflow`) stay unverified.

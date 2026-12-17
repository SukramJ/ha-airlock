# Architecture Decision Records

One file per decision, `NNNN-short-title.md`, numbered in the order the
decisions were taken. A landed ADR is not edited; a decision that moves gets
a new ADR that supersedes the old one.

Every architectural ADR carries the section the architecture standard
requires (`CLAUDE.md`): better than the comparison targets, better than the
state before, and whether the cut is right.

- [0001 — One Go App, no integration inside Core](0001-one-go-app-no-core-integration.md)
- [0002 — Approval is given in the Ingress UI only](0002-approval-in-the-ingress-ui-only.md)
- [0003 — A dedicated Core user, reached directly](0003-a-dedicated-core-user-reached-directly.md)
- [0004 — The authorization server lives in the App; consent is given in the Ingress UI](0004-the-authorization-server-lives-in-the-app.md)
- [0005 — An action waits for approval and is repeated; entities are released by a label](0005-actions-wait-for-approval-and-entities-are-released-by-label.md) — the release by label is superseded by 0007
- [0006 — A configuration change is shown as a difference, bound to the state it was shown against, and can be undone](0006-configuration-changes-are-shown-as-a-difference-and-can-be-undone.md)
- [0007 — Access is decided by rules over Home Assistant's own selectors; a denial cannot be lifted](0007-access-is-decided-by-rules-over-home-assistant-selectors.md)
- [0008 — Configuration that acts is written only in a shape the server can read, and every entity it names is decided by the rules](0008-configuration-that-acts-is-checked-by-its-content.md) — supersedes 0006's *Configuration that acts* and *Dashboards*; its decision 2 taken by 0017
- [0009 — A control tool takes one entity and at most one value of a checked kind; each kind of entity gets its own record](0009-a-control-tool-takes-one-entity-and-a-checked-value.md) — supersedes 0005's "no service data"
- [0010 — Covers and valves are opened, closed, stopped and set to a position; gas valves join the lock minimum](0010-covers-and-valves-are-opened-closed-and-positioned.md) — amends 0007's minimum for locks
- [0011 — Climate devices, fans and humidifiers are set, a temperature in the unit Home Assistant reads it in; no entity without a registry entry is controlled](0011-climate-fans-and-humidifiers-are-set-in-the-units-home-assistant-reads.md) — supersedes 0010's sentence on unregistered template entities
- [0012 — A write is announced to the audit log before it is made; an announcement without an outcome is a finding](0012-a-write-is-announced-to-the-audit-log-before-it-is-made.md) — amended by 0016
- [0013 — One process appends to an audit log; the log takes the lock itself](0013-one-process-appends-to-an-audit-log.md) — makes the premise of 0012's point 9 hold; amended by 0014
- [0014 — The audit log's lock is the data directory's lock; every store is written durably](0014-the-audit-lock-is-the-data-directorys-lock.md) — amends 0013; amended by 0015
- [0015 — A stop ends the tool calls it cuts](0015-a-stop-ends-the-tool-calls-it-cuts.md) — amends 0014; its open point closed by 0016
- [0016 — A write whose answer is lost is recorded as unknown](0016-a-write-whose-answer-is-lost-is-recorded-as-unknown.md) — amends 0012
- [0017 — Dashboards are written in a shape whose every action the server sets](0017-dashboards-are-written-in-a-shape-whose-every-action-the-server-sets.md) — takes 0008's decision 2; reverses 0006's "no tool creates or deletes a dashboard"
- [0018 — System actions go through Core, always approved; a backup comes first](0018-system-actions-go-through-core-and-a-backup-comes-first.md) — opens R3
- [0019 — Apps are started, stopped and updated through Core, never the own App; configuring an App is not built](0019-apps-are-started-and-stopped-and-updated-through-core-never-the-own.md) — continues 0018; decides the `hassio/` floor 0018 left open
- [0020 — Home Assistant's configuration files are read through a read-only mount, never written](0020-home-assistants-configuration-files-are-read-never-written.md) — decides R4: reads behind a floor and the config check; no file write
- [0021 — The file floor after reading Home Assistant's YAML loader](0021-a-secrets-file-that-includes-stops-every-file-read.md) — supersedes 0020's decision 2 in part: names containing "secret", no read while a `secrets.yaml` holds a tag or is a link
- [0022 — Log text and time series leave rebuilt and bounded; raw logs only for the local profile, through Core](0022-log-text-and-time-series-leave-rebuilt-and-bounded.md) — continues R0: history, statistics, Supervisor / host / App logs
- [0023 — The remote profile is closed in code and opened by rules that name it](0023-the-remote-profile-is-closed-in-code-and-opened-by-rules-that-name-it.md) — phase 5: presence floor, one profile floor, rebuilt logbook rows, free-text diagnosis local only; remote opened only by rules that name it, R2 and the lock minimum closed to it; supersedes 0022's decision 6 in part, amends 0007's rule without clients
- [0024 — A lock and an alarm panel are controlled with an approval and without a code from the client](0024-a-lock-and-an-alarm-panel-are-controlled-with-an-approval-and-without-a-code-from-the-client.md) — R1 breadth: eight tools under the lock minimum; no tool takes a code, a code sent is redacted from every record
- [0025 — A media player is switched, played and set to a volume and a listed source](0025-a-media-player-is-switched-played-and-set-to-a-volume-and-a-listed-source.md) — R1 breadth: nine tools; the volume in percent sent as its exact hundredth, a source only one the list the gate read holds, bound to the approval; universal players refused as forwarding
- [0026 — A scene, a script and an automation are run as what they do](0026-a-scene-a-script-and-an-automation-are-run-as-what-they-do.md) — R1 breadth: a run decided for its entity and every entity its content names, read at the call and bound to the approval; a lock among them, or content not read whole, waits and is refused remote; scenes first
- [0027 — The content check knows the services the control tools call](0027-the-content-check-knows-the-services-the-control-tools-call.md) — 47 services, data closed to the tool's field, a code read only in what runs; supersedes 0008's first cut of the table and 0026's consequence that a script that locks waits as unread
- [0028 — A lock or a panel that cannot do it is refused before the owner is asked](0028-a-lock-or-a-panel-that-cannot-do-it-is-refused-before-the-owner-is-asked.md) — `lock_open` and the four arm tools read the entity's features and refuse `unsupported` after the rules, before the approval; supersedes 0024's sentence that this is Core's to refuse
- [0029 — A call to a scene, a script or an automation is read through](0029-a-call-to-a-scene-a-script-or-an-automation-is-read-through.md) — a run, a write and the written view follow `script.turn_on`, `scene.turn_on`, the `scene:` step and the automation services into the callee, depth 4 and 16 callees, a cycle unread, every callee bound to the approval; supersedes 0026 decision 9's "a call to another script" and 0027's consequence that such a call is not changed
- [0030 — A source a script or an automation selects is answered from the player's list](0030-a-source-a-script-or-an-automation-selects-is-answered-from-the-players-list.md) — `media_player.select_source` in a run, a callee, a write and the written view is answered from the player's `source_list`: listed runs by the rules, unlisted asks (remote refused) and is refused in a write, the answers bound to the approval; a scene's source is measured open; supersedes 0027 decision 5
- [0031 — A scene sets on a media player only what a tool may set](0031-a-scene-sets-on-a-media-player-only-what-a-tool-may-set.md) — a scene's media player is checked for Core's six reproduce attributes, each read as its service's data: a source answered from the player's list in a write, the written view and a run (the editor's file read where a member is a player, bound by its hash), `sound_mode`, `is_volume_muted` and `media_content_*` refused or unread; other domains open; amends 0008, 0026 decisions 4–5 and 0030 decision 4
- [0032 — A scene sets what a script may call](0032-a-scene-sets-what-a-script-may-call.md) — every scene entry is decided by what Core's reproduce calls for it, one table of Core's 25 platforms, each call by the services the control tools call: a call no tool makes refused in a write and unread at a run; eleven tools for climate, fan, humidifier modes and cover tilt; a dropdown's options and a select's state answered from the entity's live options; the editor's file read where a member needs it, bound by the whole entities' hash; amends 0008, 0026 decisions 4–5, 0027 decision 1 and 0031 decisions 1, 4, 6

Decisions without an ADR yet are recorded in
[`CONCEPT.md`](https://github.com/SukramJ/ha-airlock/blob/main/CONCEPT.md) §3.

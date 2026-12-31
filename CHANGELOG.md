# Changelog

All notable changes to ha-airlock are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/); versions follow
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.119.0] - 2026-12-31

### Added

- **The audit log records when an application receives its access**
  (`grant_issued`) and when an access ends because nobody used it for 30 days.
  Both name the grant (ADR 0004).
- **ha-airlock says when room runs short**: on the page and in the App's log
  when the audit log takes more than 1 GiB, or less than 1 GiB is free on its
  disk. The page links to where old files are removed.
- **The approval of a helper says more.** A new helper's names the entity id it
  will get, or that it cannot be told, and what in your configuration names that
  id already. A change's says when it can move the helper's present value, and
  a change's and a deletion's list what refers to the helper.
- The list of changes says how many changes that could have been undone are no
  longer kept. A filter with more than 100 values, and the name search in a
  rule, say how many they left out.
- The App's documentation says what stays when you remove the App.

### Changed

- **After you change `public_url`, approve your applications again**
  (ADR 0004). Access is given for one address. If you changed the address since
  you approved an application, this applies once with this update.
- **An application is refused if you could misread it**: an id or a redirect
  address with letters outside ASCII, a name with characters that are not seen or
  of more than 100, a metadata document that is not on port 443. Applications you
  approved go on working.
- **Before you have decided, a faulty request for access is explained on
  ha-airlock's own page**, and nobody is sent on to another address. One
  application can have ten requests waiting, and a denied one frees its place.
  The request shows the application's whole id.
- **Renewing an access ends the earlier token after a minute.** An application
  that renews more than five times a minute is told to wait.
- **Coordinates are removed for every application, a local one too**, from
  states, attributes and logs. A pair with fewer than three decimals is removed
  only under a key that names a place, such as `location` or `origin`.
- **More credentials are hidden**: values under `psk`, `pin`, `pass`, `auth`,
  `cookie`, `x-api-key`, `accessKey` and the like, quoted values with spaces,
  short values, webhook addresses and private keys. `config_file_read` also hides
  a value that a sensitive key takes by an alias.
- **Halting tool calls, or revoking an application, takes back what waits** and
  every approval not yet used (ADR 0056). After a release the application asks
  again.
- **The approval of a scene shows the state it sets on a lock, a cover or an
  alarm panel** and holds for that state only: if it changes, you are asked again
  (ADR 0026). The approval of a script or an automation holds only while what it
  calls stays the same (ADR 0029).
- **A script that reaches a forbidden service through another script is refused**
  also where one of them cannot be read whole (ADR 0026).
- A scene ha-airlock just saved waits for you until Home Assistant has loaded it,
  which usually takes a moment (ADR 0031). In a work session, a new helper whose
  entity id your configuration already names waits for you (ADR 0057).
- No area is created while an area your rules name is missing in Home Assistant,
  as was so for labels (ADR 0007). The application no longer learns which.
- **An error Home Assistant reports while an action runs is recorded as an unknown
  outcome**, since part of it may have been done (ADR 0016). This includes a
  backup or a restart that Home Assistant refuses.
- A value sent to a text is in the audit log only once the text is known not to be
  a password (ADR 0033).
- **A change that holds `[redacted]` is refused.** The mark stands for a value
  that was removed from what an application read; written back, it would replace
  the value.
- **A change or an undo writes nothing over an edit made in between**: directly
  before the write the object is read again (ADR 0006). An undo leaves another
  object alone that has the same entity id by now.
- **A new name or text with characters that are not seen is refused.** Emoji are
  fine, and what an object holds already may stay.
- An area's picture is an uploaded image or a file under `/local/`; one the area
  has already may stay.
- A scene with a state ha-airlock does not know for that kind of entity is
  refused; `unknown` and `unavailable` are accepted as before (ADR 0032).
- **A rule draft is refused** where it holds an empty client or profile name, a
  kind of class that does not exist, or a key twice or in another spelling.
  Stored rules load as before.
- **While no application is approved, changes in Home Assistant wait** and are
  compared once there is one. An entity whose area or device Home Assistant does
  not know no longer stops the comparison or a list: it is left out and counted.
- **Deletions have 100 places of their own among the changes kept**, so later
  changes no longer push them out. Of a scene, script or automation the change
  that stands, the ten before it and the first are kept (ADR 0006).
- `logbook_events` reads at most 24 hours, or 7 days with `entity_ids`.
  `backup_list` returns the newest 100 and says `truncated`.
  `repairs_list_issues` and `diagnostics_get` show an issue's id and key only
  where they are plain names, and of a link only the site.
  `update_release_notes` asks Home Assistant only once your rules allow the
  entity.
- Enter in a rule's name field takes what you typed. Take an offered name with a
  click, or with the arrow keys and Enter.

### Fixed

- **The page notices within ten seconds** when tool calls were halted elsewhere,
  the rules changed or the App was restarted, and marks what it can no longer
  read as not current.
- "What an application may do" and "Test a call" are read again when the rules
  change or you return to them. What you typed stays, and large numbers keep
  their digits.
- The check of a rule change shows what each rule selects and excepts, and its
  id.
- A notice that appears above a list no longer moves another button under your
  pointer: buttons wait a second.
- An automation that was off and comes back switched on through an undo is
  deleted again, also where the request ended or the answer was lost.
- A first start that is stopped or loses its connection removes the user it
  created. A Home Assistant that stops answering no longer holds the start.
- The check of the audit log reports anything added to a line beside its hash
  and its entry (ADR 0037).
- The warning that an answer goes to your own computer also appears for an https
  address. Error messages show characters that cannot be seen as their escape.
- The view of what ha-airlock wrote flags a code as a write does.

## [0.118.1] - 2026-12-31

### Changed

- **A rule that allows a group is enough to switch it** (ADR 0058). A member no
  rule is about goes with the group; 0.118.0 refused the group for it. A member
  that a rule denies, or that the group's rule names under its exceptions, still
  refuses the group, and one you want to be asked about makes it wait. A lock or
  a garage door among the members always waits for you. Alone, a member without a
  rule stays closed. A device put into an allowed group later is switched with
  it: deny what must never be switched.

## [0.118.0] - 2026-12-31

### Changed

- **A call's arguments are read in one way only.** ha-airlock refuses a call
  whose arguments give a name twice, at any depth, or spell a name otherwise
  than the tool declares it, upper and lower case included. This holds for
  every tool, before the rules are asked and before a call waits for you.
- **The record of a refused call is always short** (ADR 0052). The name of a
  tool that does not exist, the application's id, the names of fields and the
  result are cut to a bound in the audit log, measured as they stand in the
  file. An application whose id is longer than 512 bytes cannot connect.
- **Halting, revoking and changing the rules reach a call that is under way**
  (ADR 0057). Directly before a call sends Home Assistant its first write,
  ha-airlock looks again at the kill switch, the application's access and the
  rules, and stops the call if one of them changed. A write that has begun is
  finished. A request that was opened before you ended an application's access
  and completed after it runs nothing.
- **One request carries one message** of at most 1 MiB (ADR 0052). A JSON-RPC
  batch is refused, also for older versions of the protocol. Asking for the
  list of tools counts against the calls an application may make per minute.
- **A request has 30 seconds to arrive**, on the public port and on the
  sidebar's (ADR 0015). This does not limit how long a call waits for you or
  runs. The sidebar's port closes the connection of anyone but the Supervisor at
  once, without an answer; the App's log names the address, in at most ten
  lines a minute.
- **Every replaced refresh token ends the access** when it is presented again
  (ADR 0004), not only the last one replaced. Applications you approved stay
  connected over the update.
- **A group is controlled only where your rules let every member of it be**
  (ADR 0058). This holds for a room or a zone of a Hue bridge, a ZHA group and
  an MQTT entity with a `group`: the group and each member are decided, and the
  strictest answer wins. A rule that allows only the room is not enough: its
  lamps need a rule as well. A group that holds a lock or a garage door
  is held as strictly as that member. The page shows the members before you
  approve, and the approval is for those. A group whose members Home Assistant
  does not state, as while it is unavailable, is refused. Scenes, scripts and
  automations that name a group are decided the same way.
- **Groups made in Home Assistant can be switched**, under the same condition.
  They were refused before. After the update the view of what a change opened
  lists those your rules let in, once.
- **What cannot be seen is shown as its escape.** A character that is not
  visible or that turns the direction of the text around it, such as U+202E,
  is shown as `\u202e` wherever the page shows text of an application or of
  Home Assistant: in approvals, changes, what ha-airlock wrote, the audit log
  and the names in the rules. An emoji is shown as one. Names and the texts
  inside a configuration no longer affect the order of what stands beside them, and runs of spaces are kept.
- **An application is shown with its id beside its name** also in the rule
  form, the rule table, "What an application may do" and "Test a call". An
  undo names the object's identifier beside its name.
- **Buttons take no press for a second after a list changed**, and a second
  press that confirms counts only after a second, so that a double click
  confirms nothing. A release of the halt that is not confirmed within 30
  seconds is taken back.
- **Undoing the deletion of a helper gives its entity back**, also where the
  helper was renamed since it was created: entity id, labels, area and name, which
  your rules select by. The page shows them with the deletion and names after the
  undo what Home Assistant did not give back. A helper that would get another
  entity id is not kept, and the undo fails. From 29 days after the deletion on
  it is not offered. For helpers deleted before this version the page says that
  labels and area were not recorded.
- **A full disk no longer keeps the server from starting once space is free
  again** (ADR 0046). A write to the audit log that fails can leave part of a
  line; the running server now takes back exactly that part, which it had
  confirmed to nobody, and refuses every call until a restart, as before. A
  start still cuts nothing and refuses a log whose last line is incomplete.
- **A configuration a client writes is refused where it is nested deeper than 254
  levels**, which is as deep as Home Assistant itself can give one out, and a
  dashboard's where it is larger than 384 KiB, six times what can be put before
  you.
- **`config_file_read` hides a value under a sensitive key in every YAML
  notation**: inside a flow collection such as `{token: {value: x}}`, in JSON's
  style, behind an anchor or a tag, in a list whose dash stands alone, under an
  explicit key. Comments and the layout of the file stay as they are.
- **`config_file_read` no longer shows the value of a key `initial`.** It is what
  a text helper starts with, in password mode its password, and an included file
  does not say which helper it defines. The `initial` of a number, a counter or a
  dropdown is therefore hidden too.

### Fixed

- **The rule form said "any condition is enough"; the rules never worked that
  way.** Every kind of condition given must apply, and one value of a kind is
  enough, in what a rule applies to and in what it leaves out. The form now
  says so and marks a rule of several kinds as covering only what meets them
  all. No stored rule changes its meaning. **Check your rules with more than
  one kind of condition**: a "Deny" over an area and a domain covers only that
  domain in that area.
- **A press on Approve or Deny counts only for the call it was made on**, also
  when the list moves up at that moment. The same holds for the other lists
  with buttons.
- **The audit log offers "Older" also where a filter found nothing in the files
  searched**, and names the records it searched instead of saying that nothing
  matches.
- **The audit log shows large numbers in arguments as recorded**, not rounded.
- **After a failed read** the audit log no longer says that it is complete, nor
  the card of opened entities that nothing was opened, and the review of a work
  session says that its calls could not be read instead of "Nothing was done."

## [0.117.0] - 2026-12-29

### Added

- **A work session** (ADR 0057). For a time you choose, one application of the
  profile `local` does what you ticked without asking you each time: helpers,
  areas, labels and names; dashboards; scenes, scripts and automations, those
  that were there before only with a tick of their own; one backup; starting and
  stopping the Apps you name; switching what your rules ask about. You open it on the page,
  in the view **Approvals**; your rules still decide every call. While it is
  open the page and a notification in Home Assistant say so, and one press ends
  it. Afterwards you see every change, and undo one or all of them, and what no
  undo takes back; no other session opens before you have looked. What a session never covers is in
  `docs/changing-configuration.md`. The audit log has three new events,
  `session_opened`, `session_ended` and `session_reviewed`, and a new field,
  `session`.

### Changed

- **An approved call runs at once** (ADR 0056). A call that waits for you
  stays on the line for up to 45 seconds and runs when you approve it; the
  application need not repeat it, and you need not tell it. After the approval
  the call is checked from the start, as a repeated one is. Approved later, or
  after the application has hung up, it runs when it is repeated, as before.

## [0.116.0] - 2026-12-29

### Added

- **The App has an icon and a logo**, shown in Home Assistant's App store and
  on the App's page.
- **A script or an automation may send a notification** (ADR 0055, #437):
  `notify.send_message` to `notify` entities, with a `message` and an optional
  `title` of fixed text. Each recipient is decided by the rules for `control`,
  the write waits for approval, and the card shows the recipients and the
  whole text. Templates, groups of recipients and the services named after a
  recipient stay refused. No tool sends a message directly.

### Changed

- **A script or an automation you wrote that sends such a message is now read
  whole.** A client's run of it no longer waits where the rules allow every
  entity in it, recipients included; `script_get` and `automation_get` show
  its text to a client that may read every entity in it. A rule with `ask` for
  `control` over the domain `notify` keeps the question; for the remote
  profile it must name that profile.
- **The page shows escaped letters in a change as letters**: `\u00fc` as `ü`,
  `\u003c` as `<`. What cannot be seen stays an escape.
- **TypeScript 7.0.2 → 7.1.2**, which checks the panel's page at build time.
  The page does not contain it; its bundle is unchanged.

## [0.115.0] - 2026-12-24

### Added

- **The App's log shows the requests that reach the public port**: method,
  path and status, so that a client that cannot connect can be told apart from
  one that is refused. Successful MCP requests and the waiting page leave no
  line; each path and status is limited to ten lines a minute; nothing the
  other side wrote is copied into the log.

## [0.114.2] - 2026-12-24

### Fixed

- **`config_entries_list` no longer returns the values filled into a failure's
  text**, such as a host or an account's name, to a local client. They were
  left out under their own key but stood in `reason`. Where a value cannot be
  told apart in the text, the text is replaced whole; the reason's key stays. A
  remote client was never given the text.

## [0.114.1] - 2026-12-24

### Fixed

- **A second server cannot take over an audit log that goes on in a new file
  while it starts** (ADR 0054). It could where `audit.jsonl` had been moved
  away by hand under the running server. It now lists the log's files
  again once it holds the lock, a new file is locked before it has its name,
  and none replaces one that is there.
- **A start no longer deletes audit log files a backup may still be copying**
  (ADR 0054). A removal put off because of a backup now waits for a start
  that finds none under way, and a shorter removal is refused until then.

## [0.114.0] - 2026-12-23

### Added

- **The audit log is kept in files of 16 MiB** (ADR 0054). It had one
  file that grew for ever, and every start and every view of the page read
  all of it. A file that has grown is closed and the log goes on in the
  next; what is still in force, such as the rules, a halt and ended
  approvals, is carried over. `ha-airlock audit verify` takes the data
  folder and checks all of them. A version before this one does not start
  on a log with a closed file, and says that a newer one wrote it.
- **The page lists the audit log's files, and an administrator can remove
  the oldest** (ADR 0054). The removal is recorded with who made it before a
  file goes. A file that is broken or gone without a record is shown as a
  warning. Counts and filters name the records they speak of.

### Fixed

- **An audit log moved aside or removed no longer goes unnoticed** (ADR
  0053). The new log begins with a record of it, the access of every
  application ends, and the page says so: which applications had been
  revoked and when the data was restored was known to the old log. The
  recorded history of entities from before it is not given out, and an
  unknown outcome in the new log no longer marks an older change as
  unconfirmed.

## [0.113.0] - 2026-12-23

### Fixed

- **What a text held in password mode no longer leaves through the
  logbook, the history or a scene** (ADR 0049). The logbook gave a local
  client the recorded states of a password text that had been removed;
  the history and the logbook gave those of one switched to text mode;
  `scene_get` gave what a scene had captured of either. A text is now a
  secret unless Home Assistant states that it is in text mode, and its
  recorded states are read only from when ha-airlock saw that.

- **`config_entries_list` returns only the keys it knows**, not all Home
  Assistant sends. A title that is a position and what a failure's text
  quotes are replaced; a client of the remote profile is given neither the
  title nor the text, but the key of the reason. The answer is an object
  with `entries` and `redactions`, no longer a bare list.

- **The lock minimum follows two ways round it** (ADR 0050). The switch
  behind a lock, a garage, door or gate cover or a gas valve that Home
  Assistant's "Change device type of a switch" made of it asks as that
  entity does, and a client of the remote profile does not switch it. A
  garage door whose class is taken away under `customize:` stays guarded,
  and one given its class there is guarded. A rule over a device class now
  matches the class Home Assistant shows, also for a registered entity.

- A scene whose state names other entities than its configuration in the
  scene editor waits for the approval, and is refused to a client of the
  remote profile; until now only scenes that set certain domains were
  compared.
- A dashboard learned as YAML is unlearned only by a list read within ten
  seconds of Home Assistant refusing a connection, counted from the
  refusal, not from the connection that followed it, however late.

- A revoked application stays revoked where the list of approvals could
  not be written: the start reads the revocations from the audit log, whose
  record now names the approval that ended. The page says so where a
  revocation could not be recorded.
- A start that was killed after it set an unreadable record of entity ids
  aside no longer begins the next as if nothing had been lost.

- History and logbook of an entity first seen after ha-airlock's data was
  restored are read from the restore on: an earlier holder of its id may
  have been removed in between. An id changed after a restore counts as one
  first seen then.
- A backup that starts while ha-airlock starts after a restore fails instead
  of archiving data without its snapshot.

### Changed

- **An application that keeps calling after its limit loses its access**
  (ADR 0052): after as many refusals as it has calls per minute its
  approvals end, on record, because each refusal is a line in the audit log
  and could fill the disk. Calls refused while tool calls are halted count
  against the limit too. The record of a refused call or a read holds at
  most 16 KiB of its arguments, then their size and hash.
- **After a restore of the App's data every application is approved again**
  (ADR 0051), because one revoked after the backup would be back with it.
  The page says so, and that rules and the halt are the backup's, until an
  administrator acknowledges it. The same happens once on an update from a
  version before 0.112.0.
- **The logbook is cut as the history is** (ADR 0049): an entry from
  before the entity that holds its id now is left out for every client,
  and the state of a cause only comes where that entity has no such time,
  never for a text; a remote client is not given it. A text without a
  registry entry gives no entry.
- **A text's history starts anew with this version**: what mode a text
  was in before is not on record. A read of a file hides what a scene
  captured of every text.
- `entity-lineage.json` is of version 3; an older ha-airlock sets it
  aside and reads no history from before.

## [0.112.3] - 2026-12-22

### Fixed

- **The rule editor's list of external statistics without the recorder**
  (ADR 0045, *Measured*): on a Home Assistant that does not run the
  recorder, the picker showed that Home Assistant could not be read. It
  now offers no statistic and marks one a rule names as unknown, as the
  list of integrations already did. Any other failure is still shown.
- **A dashboard configuration refused as a whole is named `config: …`**
  (ADR 0017): the refusal the client reads ran the field and the reason
  together ("config.the …").
- **The page's word that an undo leaves an empty dashboard** (ADR 0017)
  is read from what the change left in Home Assistant also in the list
  of what ha-airlock wrote, as the list of changes already read it.

## [0.112.2] - 2026-12-21

### Fixed

- **A YAML dashboard stays closed when Core lists it as stored** (ADR
  0048, amends ADR 0017 decision 8). After an administrator's update of
  a stored dashboard that a YAML dashboard of the same URL path hides,
  Core lists the YAML dashboard as `storage` until it restarts, and
  `dashboard_get` returned what its file resolves, a `!secret` included.
  The registry watcher now reads the dashboard list at every connection
  and keeps the URL paths listed in YAML in `dashboard-modes.json`; only
  the reading after Core's start replaces that record. Every dashboard
  tool sees such a path as `yaml` and refuses it, also after a restart
  of ha-airlock in the same Core run, and `dashboard_create` refuses its
  URL path after the hidden dashboard is deleted. Until the watcher has
  read the list once, the dashboard tools refuse. New audit event
  `dashboard_modes`.

## [0.112.1] - 2026-12-21

### Fixed

- **A Core update no longer cuts the entries Core rewrites at its start**
  (ADR 0042, *Measured*): while Core starts, its address refuses the
  connection, and the registry watcher now tries again every second
  instead of waiting longer each time, logging the same failure once.
  Measured on an update from 2026.11.3 to 2026.12.3 and back: before, 10
  to 26 of the 27 entries Core described anew were cut from history as
  changed unheard, because the next try came up to 15 seconds after Core
  answered; now none.

## [0.112.0] - 2026-12-21

### Added

- **A backup snapshot of the data folder** (ADR 0047): the command
  `ha-airlock backup snapshot [--remove]`, which the App runs as its
  backup hooks from the release that sets them, writes the stores and the
  audit log's boundary at one instant into `backup-snapshot/`. A server
  that opens a data folder restored from such a backup puts that instant
  back: what was written after it, a line the copy cut in the middle
  among it, is set aside in `set-aside-after-<n>/`, never deleted, and
  recorded as `data_restored`. The server writes the file
  `not-in-a-backup` into its data folder, and removes a snapshot left
  behind when it stops.

### Changed

- **The App keeps running while a backup is made** (ADR 0047, replaces
  ADR 0046's cold backup). The App sets `backup: hot` and the hooks
  `backup_pre: /app/ha-airlock backup snapshot` and
  `backup_post: /app/ha-airlock backup snapshot --remove`, and excludes
  only the marker `not-in-a-backup`. A backup, an automatic one and one
  `backup_create` starts included, no longer stops the App: calls in
  flight go on and an approval waiting stays. A backup taken while the
  App is stopped holds its files as they are.

## [0.111.0] - 2026-12-21

### Changed

- **The App is stopped while a backup is made** (ADR 0046). A backup of
  ha-airlock, an automatic one and one `backup_create` starts included,
  stops the App for the seconds its data folder takes to copy and starts
  it again; calls in flight end and an approval waiting is gone. Before,
  the folder was copied while the server wrote it, and the copy could
  hold a line of the audit log cut in the middle, on which the restored
  App does not start.

### Fixed

- **A read refused before an entity id's cut names its command once**
  (ADR 0036, ADR 0045): the refusal of a history, statistics or summary
  read that reached back before an id was re-created read
  `recorder/statistic_during_period: recorder/statistic_during_period: …`;
  the gate no longer adds the command's name the tool already gives.

## [0.110.0] - 2026-12-21

### Added

- **External statistics are read where a rule selects them** (ADR 0044).
  The series an integration imports into Home Assistant without an
  entity (an id such as `tibber:energy_consumption_home`, a utility's
  consumption or an energy price) are served by two new tools,
  `external_statistics_list` and `external_statistics_read`. A rule
  selects one by *everything* or by `integrations` naming its source,
  the part of the id before the colon; no other selector reaches it. A
  series whose stored source is not its id's prefix is left out, and an
  id Home Assistant holds nothing of is refused. A client of the remote
  profile reads one where a rule naming it selects it.
- **A rule names an external statistic by its id** (ADR 0044): the
  selector list `statistics`, for example `["tibber:energy_home"]`, in
  the rule text and in the page's form, which offers the series Home
  Assistant holds by name. A rule set that uses it is not read by an
  earlier ha-airlock: that one refuses every call, cannot accept the set,
  and gets going only by resetting it to the preset, which replaces every
  rule. Take the list out before going back to an earlier version.
- **A statistic is summarised and validated** (ADR 0045):
  `statistics_summary` and `external_statistics_summary` return the
  maximum, mean, minimum and change of one statistic over a period, as
  Home Assistant computes them; `statistics_validate` lists what Home
  Assistant finds wrong with the sensors' statistics (a sensor not
  recorded, without a state or a state class, whose unit or mean type
  changed). Each is decided as the statistic's rows are. Where an earlier
  entity held the same id and was removed, a summary whose period starts
  before ha-airlock saw it change is refused, naming the time to start
  from, and one that starts after it has no change.
- **The rule editor offers the sources of external statistics**
  (ADR 0044): an integration that imports series into Home Assistant is
  offered under `integrations` with the number of its series beside the
  number of its entities, also one that has no entity, and is no longer
  marked unknown.

### Changed

- **A rule over an integration now also decides the external statistics
  it imported** (ADR 0044): a rule that allows reading `integrations:
  [tibber]` opens Tibber's imported series too, and a `deny` over it
  closes them. A rule over *everything* opens every external statistic;
  so does a rule over *everything* that names a client of the remote
  profile.

## [0.109.0] - 2026-12-20

### Changed

- **An entity removed and created again while ha-airlock did not listen
  is cut** (ADR 0042). Home Assistant gives such an entity its registry
  entry back with a new `modified_at`. A read of the registry now cuts
  each entity whose entry changed with no event naming it, also after a
  start or a reconnection, for every profile, so neither reads its
  predecessor's history or statistics. An entry edited while
  ha-airlock was stopped is cut too; the audit log counts them
  (`entity_lineage`). `entity-lineage.json` is now of version 2: a
  version 1 record is read and taken over; an older ha-airlock sets a
  version 2 record aside and reads every entity from then on.
- **`history_read` looks back for the state at the start** (ADR 0042):
  where Home Assistant's answer holds no state at the start of the
  period, as for an entity ha-airlock cut, the tool reads the day before
  the start, then the 7 days before it, and returns the last state found
  first, with its own time. What lies before the cut stays out.

## [0.108.0] - 2026-12-20

### Changed

- **A leftover user `ha-airlock` is named** (ADR 0041): when a user of
  ha-airlock's name exists and no credential is stored, for example after
  the App was uninstalled and installed again, the App still does not
  start. It now leaves a notification in Home Assistant that names the
  user's id and says what to do: delete the user, or restore a backup of
  the App. The error and the audit record name the id too. The App never
  deletes or takes over that user. The next start that has its user
  takes the notification away.

## [0.107.0] - 2026-12-19

### Added

- **A rule names a list of clients** (ADR 0040): `clients.client` and
  `clients.profile` each take one name or a list, so one rule serves,
  say, the local Claude Code and the remote Claude. A list counts for
  each client it names and no other; a remote client is still opened to
  only by a rule that names it or its profile. The page's editor offers
  the clients and the profiles as check boxes and marks a client that
  also holds a remote grant. A rule set without lists is stored as
  before, under the same hash; one holding a list is not read by an
  older version.

## [0.106.0] - 2026-12-19

### Changed

- **The repository is the App's channel** (ADR 0039), as in the owner's
  other App projects: add `https://github.com/SukramJ/ha-airlock`. The
  App lives in `addon/` and names its released image, which the
  Supervisor pulls; nothing is built on the device. The branch
  `release` and the development channel end; an App installed from
  `#release` is another App and is replaced by one from the repository.
  A release refuses a tag that is not newer than every earlier one.

### Fixed

- `DOCS.md` said the App's own user has no administrator rights; it is
  in Core's administrators' group, which its diagnostic commands and
  event subscriptions require, and local only.

## [0.105.1] - 2026-12-19

### Fixed

- The release workflow writes the release channel: for 0.105.0 it
  published both images and then failed to write the branch `release`,
  so 0.105.0 was never offered. 0.105.1 is the same App.

## [0.105.0] - 2026-12-19

The first release. From it on the audit log's format only grows
(ADR 0037), and the App is published as an attested image on the
release channel, `https://github.com/SukramJ/ha-airlock#release`.

### Changed

- Releases are published (0.105.0-dev): a tag `v<version>` runs the
  whole gate, builds one image per architecture
  (`ghcr.io/sukramj/ha-airlock-amd64`, `-aarch64`) with GitHub's
  provenance attestation (`actions/attest-build-provenance`, a new
  workflow dependency, first-party, pinned by commit), and then writes
  the release channel, the branch `release`, which installs the image
  instead of building it. `main` stays the development channel, now
  named "ha-airlock (development)". The Dockerfile pins both base images
  by digest (Dependabot moves them) and cross-compiles on the build
  host. `DOCS.md` is the App's documentation in the Supervisor, with how
  to check an image's attestation; `translations/en.yaml` names the
  App's option and port; `SECURITY.md` says which version is supported.
  A release is refused unless its tag is on `main`, names a version
  above the channel's and no pre-release. The image carries the licence
  texts of Go and of every vendored module in `/app/LICENSES`, and the
  gate builds the image for both architectures on every change.

- The App's AppArmor profile is an allow-list (ADR 0038, 0.104.0-dev):
  in place of Docker's default, the server holds one capability, to
  read past a file's mode, reads only what it was measured to need,
  writes only `/data` and executes only the helper that reads a
  `secrets.yaml`. It can no longer execute a file it wrote, change a
  file's owner, open a raw socket, make a device node or write in
  `/tmp`. The server is the container's first process (`init: false`).
  The page's AppArmor label counts as in force only when it is the App's
  own profile: Docker's default, which the Supervisor falls back to when
  the host refuses the profile, now warns too. `probe confinement` also
  prints the effective capability set.

- The sidebar page shows the AppArmor label the server runs under, as
  the kernel states it at start, and warns when the profile is not in
  enforce mode or no label can be read (ADR 0038, 0.103.0-dev). The
  server logs it too. `ha-airlock probe confinement` prints the label
  and tries, one line each, what a confined server must not do: execute
  a file it wrote, change a file's owner, write outside its data folder,
  read a file of the image it does not need, open a raw socket, make a
  device node.

- The audit log's format only grows from the first release on (ADR 0037,
  0.102.0-dev): the envelope, the hash, the chain and every field are
  kept, and a later version only adds. A line may name its format in
  `entry.v`; none does today. A line of a newer format than the server
  reads is reported as such when the chain holds through every line, a
  newer one included (0.102.1-dev: before, a changed line that named a
  newer format hid the change): `audit verify` exits with status 4, and
  the server does not start on such a log and says why.
  `docs/audit-log.md` lists every field, `rules`, `facts` and `time`
  among them.

- ADR 0036 is written, with its measurement on a test instance, and
  `docs/rules.md` corrects a limit it measured: an entity removed and
  created again under the same registry entry while ha-airlock was
  stopped hands its predecessor's rows to a client of either profile
  (a remote one those after ha-airlock first saw the id), not to a
  local client only; the successor's states until the next read of the
  registry are cut with the predecessor's.

- The sidebar page says why an item is left out (ADR 0036, 0.101.0-dev):
  the in-force view's `read` cell names a floor no rule opens,
  `secret_state` or `presence`, instead of a bare deny, and the audit
  view shows a list's left-out items by cause beside their count.

- The audit record of a list counts what it left out by cause as well
  (ADR 0036, 0.100.0-dev): `omitted_by` beside `omitted`, with `rules`,
  `removed`, `secret_state`, `presence`, `unregistered`, `no_entity` or
  `own_app`. It still names no item.

- `history_read` and `statistics_read` no longer hand out a removed
  entity's rows to the entity that holds its id next (ADR 0036,
  0.99.0-dev). An entity is read from the last time ha-airlock saw the
  entity holding its id change: no state before it and no state at the
  start of the period; statistics only from the rows that start then,
  without `sum` and without the first row's `change`. A client of the
  remote profile reads every entity only from when ha-airlock first saw
  it, and nothing of one it never saw. A renamed entity keeps the cut of
  the id it left. The cut is made by the gate's connection on Home
  Assistant's answer, before the tool sees it.

### Added

- The record of entity ids (ADR 0036, 0.98.0-dev):
  `entity-lineage.json` in the App's data directory holds, for each
  entity id, when ha-airlock first saw it and when the entity that holds
  it was last seen to be another: as an entity registry event names a
  removal or a rename away from it, or as a read of the registry finds it
  gone, under another registry entry, or registered where it had no
  entry before, also after a change made while ha-airlock was stopped. A record begun anew is recorded in
  the audit log as `entity_lineage`; one that cannot be read is kept
  beside it and nothing removed before is taken as known. Nothing reads
  it yet: the next step cuts `history_read` and `statistics_read` there.
- `hardware_info` and `network_info` (ADR 0035, 0.97.0-dev), through
  Core's own commands: the board and USB dongles Home Assistant's
  hardware platforms state, without a serial number and with a link's
  site only; the network adapters with their flags and how many IPv4
  and IPv6 addresses each holds, never an address. Open to the local
  profile only. Of the Supervisor's resolution centre, what Core files as
  a repair reaches you through `repairs_list_issues`; its suggestions
  and other issues do not.
- `trace_get`, `diagnostics_list` and `diagnostics_get` (ADR 0035,
  0.96.0-dev). `trace_get` returns one run of an automation or script,
  rebuilt: its steps' paths and times, the run each started, whether a
  condition held, the branch chosen and which service a step called;
  its errors as log text, strictly. The configuration, the variables, the
  states a condition read and a call's data are left out and counted:
  Core redacts nothing in a trace. `diagnostics_get` returns Core's part
  of a config entry's diagnostics (versions, the manifest's names and
  flags, custom integrations and their versions, setup times, repair
  issues without their data) and never the integration's own data,
  whose top-level keys it counts; the time zone is left out.
  `trace_get` and `diagnostics_get` are open to the local profile only;
  `diagnostics_list` is decided by your rules.
- Pressing a button, turning a siren on and off, and starting, pausing
  and docking a lawn mower (ADR 0034, 0.95.0-dev): six control tools,
  decided by your rules; a script, an automation or a scene that calls
  them is decided for each entity as the tools are. A siren's tone,
  duration and volume are not sent, and a script that sets one is
  refused at its key. A button on a device that holds a lock, an alarm
  panel, a garage, door or gate cover or a gas valve is under the lock
  minimum whatever its category: every press asks, a client of the
  remote profile never presses it, and a script that presses it is not
  written.
- `media_player_select_sound_mode` (ADR 0034, 0.94.0-dev): a sound mode
  only one the player's sound mode list holds, read at every call, the
  approval bound to the list. A script, an automation or a scene that
  selects a sound mode is answered from that list, never from the source
  list: a listed mode runs by the rules, another waits for the owner and
  is refused to the remote profile, and a write with one is refused.
- Three control tools for a media player (ADR 0034, 0.93.0-dev):
  `media_player_volume_mute`, `media_player_shuffle_set` and
  `media_player_repeat_set` (off, one, all). A script or an automation
  that calls these services with the values the tools send is decided by
  the rules alone, and a scene that mutes or unmutes a player is read
  whole and runs by the rules instead of waiting.
- Four control tools that turn a light on with one value (ADR 0034,
  0.92.0-dev): `light_turn_on_brightness_pct` (1 to 100),
  `light_turn_on_color_temp_kelvin`, `light_turn_on_rgb_color` (`#RRGGBB`,
  sent as its three bytes) and `light_turn_on_effect`. The gate reads the
  light's colour modes, effects and colour temperature range at every
  call; a value Home Assistant would drop or turn into something else,
  such as a colour on a light of colour temperature alone or an effect
  the light does not list, is refused before the owner is asked, and an
  approval holds while the light's abilities stay the same. A light
  group, whose members would each take the value by their own
  abilities, is refused; a colour temperature is taken only by a light
  that states its range. The page shows a swatch beside a colour that
  waits for approval.
- Twenty-four control tools for the domains a scene sets beside the
  others (ADR 0033, 0.90.0-dev): `number_set_value`,
  `select_select_option`, `text_set_value`, `input_text_set_value`,
  `input_datetime_set_datetime`, `timer_start` (with a duration or
  without), `timer_pause`, `timer_cancel`, `timer_finish`,
  `counter_set_value`, seven vacuum tools (start, pause, stop, return
  to the dock, locate, clean the spot, fan speed), five water heater
  tools (on, off, operation mode, temperature, away mode) and
  `remote_turn_on`/`remote_turn_off`. A text in password mode is
  refused before the owner is asked; a date is sent only in the form
  its helper holds, read at every call. A scene or a script that sets
  these entities, in the form the tools send, is now decided by the
  rules instead of waiting; a select's state is the call of
  `select_option`, no longer answered from the entity's options.

### Changed

- `trace_list` returns a run's keys as Core states them, its error and
  trigger with every quoted value replaced, and leaves out a key Core
  adds; it no longer passes Core's answer on (ADR 0035, 0.96.0-dev).
- The descriptions of the scene tools and of `scene_turn_on`, and the
  page's word for a scene that sets what its own list does not allow,
  say what holds since the control tools of ADR 0033: a select's,
  a text's, a number's, a counter's, a date helper's, a timer's, a
  vacuum's, a water heater's and a remote's state in a scene is the call
  of their tool, decided by the rules (0.91.1-dev). The select's answer
  from its own options (ADR 0032, T24) is gone with the code behind it.

### Security

- The password of a text or a text helper in password mode is read by no
  client (ADR 0033, 0.91.0-dev). Its state is the password: until now
  `states_get`, `history_read`, `logbook_events`, `scene_get` and
  `config_file_read` of `scenes.yaml` returned it to whoever the rules
  let read the entity, the remote profile included, and the page showed
  it in a waiting call. A call that would set one keeps only the entity
  in the audit log. A scene whose stored state holds a text's state
  without the mode `text` is not changed, as the journal would keep it. A
  list whose entries are not one entity each must declare its rows to run
  at all, for the local profile too. The App now needs Home Assistant
  2026.8.0 or newer, which states a text helper's mode in its registry
  (0.91.2-dev corrects the 2026.10.0 that 0.91.0-dev named).

- The lock minimum guards a lock's and an alarm panel's settings and
  secret texts (ADR 0033, 0.89.0-dev). An entity of the category
  `config` on a device that holds a lock, an alarm panel, a garage, door
  or gate cover or a gas valve — a lock's auto-relock switch, its users'
  permission switches, a mode select — now asks for the owner's approval
  even where a rule allows, is refused to a client of the remote
  profile, and is never named by a scene, a script or an automation
  ha-airlock writes. A text or a text helper in password mode is
  guarded the same way. Until now such settings were switched by the
  rules alone. A lock on a child device guards the settings of its
  parent and its siblings, and of the other splits of a composite
  device. The registry watch reports a setting whose device no longer
  holds a guarded entity, and a text out of password mode, as opened.

- Activating a scene is decided by every state and attribute it sets
  (ADR 0032, 0.88.0-dev). `scene_turn_on`, and a script or an
  automation that calls the scene, read the scene editor's configuration
  wherever a member's state or attributes may reach a service no control
  tool calls (a media player, a dropdown helper, a select, a counter, an
  alarm panel, a climate device, a timer, a number helper and others); a scene of
  switches, lights, locks, covers, fans and humidifiers alone is read
  from its state as before. A counter set by its state, an alarm
  `triggered` and the like make the run wait for the owner's approval
  and refuse it to a client of the remote profile; a dropdown helper's
  own `options` run by the rules, other ones wait with the helper
  marked. An approval of such a scene holds while all its entries stay
  the same, no longer only a media player's. Until now these states ran
  by the rules over the entities alone.
- A select entity's state in a scene is answered from the entity's own
  options (ADR 0032, T24): one it does not list, such as the `unknown`
  the scene editor captures from a light's effect select, selects
  nothing and is written and runs by the rules; one it lists is refused
  in a write and waits at a run. A counter's or a number's `unknown` or
  `unavailable` sets nothing and passes. Until 0.87.0-dev every select
  state in a scene was refused.

- A scene is written only where it sets what a tool may set (ADR 0032,
  0.87.0-dev). `scene_create` and `scene_update` read each entity's
  state and attributes as the service Home Assistant calls for them when
  it activates the scene, for all 25 domains that reproduce a scene, and
  refuse at its place what no control tool calls: an alarm panel's
  `triggered` and `armed_custom_bypass`, a counter's, timer's, text's,
  date's, `number`'s, `select`'s, remote's, vacuum's or water heater's
  state, a thermostat's `target_temp_high` and `target_temp_low`, and an
  entity of a domain whose integration ha-airlock has not read. A
  dropdown helper's `options` are written only where they equal the
  helper's own. The page's list of what ha-airlock wrote flags a scene
  that holds one, or whose helper no longer holds its options. A
  scene's run is unchanged where it sets no media player; one that does
  is read through the same check, and `options` there make it wait as
  not read whole. Until now Home Assistant applied these states and
  attributes through services no tool calls.

- Activating a scene that sets a media player is decided by what it
  sets on the player (ADR 0031, 0.85.0-dev). `scene_turn_on`, and a
  script or an automation that calls the scene, read the player's entry
  from the scene editor's configuration: a `source` the player lists
  runs by the rules; one it does not list waits for the owner, with the
  player marked, and a client of the remote profile is refused it. A
  `sound_mode`, `is_volume_muted` or `media_content_*`, a configuration
  that names other entities than the scene's state, and a scene the
  editor holds no configuration of make the run wait as not read whole.
  The approval is bound to the players' entries. Until now a scene set
  an unlisted source, or played media, by the rules alone. A scene
  without a media player is read as before.

- A scene's media player is checked for what Home Assistant reproduces
  on it (ADR 0031, 0.84.0-dev). `scene_create` and `scene_update` answer
  a player's `source` from the player's `source_list`, as a script's
  `media_player.select_source` is: one the player does not list, or on a
  player whose list cannot be read, is refused at its place. `volume_level`
  is taken as a number. `sound_mode`, `is_volume_muted`,
  `media_content_type` and `media_content_id`, which Home Assistant
  reproduces through services no tool calls, are refused at their
  place, whatever the player's state. The page's list of what
  ha-airlock wrote flags a scene that holds one, or whose player no
  longer lists its source. A scene's run still reads only its registry entry; it
  follows in 0.85.0-dev.

- A script or an automation that selects a source on a media player is
  decided by the player's list of sources (ADR 0030, 0.83.0-dev).
  `script_turn_on`, `automation_trigger`, `automation_turn_on` and
  `automation_turn_off` answer each source a step selects with
  `media_player.select_source`, in the run or in a scene, script or
  automation it calls, from the player's `source_list` when the call
  comes, and only on a player the owner's rules let in. A listed source
  runs by the rules, as `media_player_select_source` does; one the
  player does not list, or whose list cannot be read, waits for the
  owner, whose approval marks the player and does not show the source,
  and a client of the remote profile is refused it. The approval is
  bound to each answer. Until now every such run waited as not read
  whole. A script or an automation written through ha-airlock is refused
  where a source is not listed, also when the approved write is repeated
  after the list changed; the page's list of what ha-airlock wrote flags
  one whose player no longer lists its source.

- A script or an automation that calls a scene, a script or an
  automation is decided by what the callee does (ADR 0029, 0.82.0-dev).
  `script_turn_on`, `automation_trigger`, `automation_turn_on` and
  `automation_turn_off` read through a call of `scene.turn_on`, the
  `scene:` step, `script.turn_on`, `automation.trigger`,
  `automation.turn_on` or `automation.turn_off` without data, to four
  calls deep and sixteen callees: each callee is decided for `control`,
  every entity it acts on or reads as if the run did, and an approval is
  bound to every callee's configuration. Until now such a run waited for
  the owner as not read whole, with an approval that could not say what
  the callee does. A cycle, a callee past the bound, one of another
  integration or one that cannot be read whole still waits, and a
  client of the remote profile is refused it. A script or an automation
  written through ha-airlock, and the page's list of what it wrote, are
  decided through their calls the same way; a write whose callee cannot
  be read whole is refused, where until now every such call was.

- A lock's or an alarm panel's code that the owner wrote into a script or
  an automation in Home Assistant no longer reaches the journal of
  changes or the page (ADR 0027, 0.81.3-dev). Until now an update that
  replaced the step holding it showed the code in the approval and kept
  it in the journal, whose undo wrote it back. Such an update and such a
  deletion are now refused, and so is a script or an automation a
  client writes with a key `code`, `pin` or a name like them anywhere,
  which the page would hide from the owner; the undo of a change
  journalled before is refused; and the page shows a code in a
  script's or an automation's state as `[redacted]`.

- A light of the platform `switch`, a `flux` switch and a `wake_on_lan`
  switch are refused as forwarding (0.81.2-dev). Each acts on entities
  the owner named in YAML: the light switches the switch it wraps, flux
  sets those of its lights that are on, at once and then on a timer,
  Wake on LAN's turn-off runs the owner's script. Until now a rule that allowed the light or
  the switch let a call act on those entities, which no rule decided;
  measured on a Home Assistant 2026.12 test instance.

- A code a client sends is no longer written to the audit log (ADR 0024,
  0.77.0-dev). Until now a call of any tool with a key `code`, refused as
  it was, kept the code's value in the arguments the audit log records.
  The values of the keys `code`, `pin` and names like them in the
  arguments are now redacted at any depth, in the audit log and on a
  waiting approval; arguments that are not a JSON object are recorded
  as that fact only; `default_code` is redacted as a credential wherever
  it stands, in arguments and in results.

- A result served to a client of the remote profile no longer carries
  where someone is under an attribute's name (ADR 0023, 0.75.0-dev): the
  values of `in_zones`, `persons`, `device_trackers`, `gps_accuracy`,
  `vertical_accuracy`, `altitude`, `course`, `speed`, `location`,
  `location_name`, `origin` and `destination` are redacted wherever they
  stand, as on a template that copies a tracker or a travel-time sensor
  whose origin is a person. A local client is served them as before.
- A client of the remote profile is decided only by rules that name it
  (ADR 0023, 0.74.0-dev). A rule whose clients name neither a profile nor
  a client — the first start's "Read everything" and every preset among
  them — now allows or asks for clients of the local profile only, and
  still denies for every client; a remote client is refused every call
  until a rule names the profile `remote` or the client. Rules already
  stored are not changed: their allowances for every client stop
  reaching remote clients with this version, their denials keep holding
  them. The page
  calls such a rule "every local application", and the rule form offers
  both profiles whether or not a client of each is approved.
- A client of the remote profile is refused every change of
  configuration (R2) before the rules, and the control of a lock, an
  alarm panel, a garage, door or gate cover and a gas valve after them,
  whatever the rules say (ADR 0023, 0.74.0-dev). The in-force view and
  the what-if show both as the gate decides them.
- A client of the remote profile no longer learns where someone is,
  whatever the rules say (ADR 0023, 0.73.0-dev). Before, `states_get`
  served a person's or a tracker's zone to it under the first rule set,
  and `logbook_events` every arrival and departure. A device tracker, a
  person, a zone and a sensor of the proximity integration are now
  refused when named, left out of every list (`states_get` lists them
  as missing), and their history and statistics refused; the logbook
  gives a remote client each entry rebuilt without free text, and none
  about no entity, of an entity the registry no longer holds, or caused
  by such an entity, and cuts to `limit` only after that. `trace_list`,
  `system_log_list` and `repairs_list_issues`, whose texts can name a
  zone, are refused to a remote client. A list whose entries are
  not one subject each and that does not declare what a remote client
  is given of an entry is refused to one before it runs. The floors by
  profile (system actions, files, raw logs, presence) are decided in one
  place.
- `supervisor_log_read` and `app_log_read` no longer pass on a quoted
  value of a line Docker split (0.72.1-dev). Measured on the test
  instance: Docker cuts a container's line at 16 KiB into two journal
  entries, the Supervisor serves them as two lines, and a quoted value
  over the cut was served in both halves. A line of at least 16 KiB is
  now joined with the next before it is cleaned; one line more than
  asked for is read, and the first line of a full window, which can be
  the second half of such a line, is left out; a quote that is not
  closed on its line is replaced to the end of the line (an apostrophe
  inside or after a word opens none).
- The audit record of a tool that cleans its own result
  (`config_check`, `repairs_list_issues`, `system_log_list`, the log
  tools) and of a read of a configuration file now counts what the tool
  or the file read replaced, not only the gate's pass over the cleaned
  result, which recorded `0 redactions` (0.72.1-dev). A tool that
  declares it cleans and does not state how much is withheld.

- `system_log_list` and `repairs_list_issues` no longer pass on what
  Core's texts quote of the configuration (0.69.1-dev). Measured on Core
  2026.12.0: an invalid entry of a YAML integration is logged with its
  value ("…, got 'hunter2'"), a value taken from `secrets.yaml` by
  `!secret` as well, unmarked; the tool served both. Read at the same
  pin: an automation's validation error quotes the value (". Got …") in
  its log line and in its repair issue, a blueprint's error prints all
  its inputs, `command_line` and `shell_command` log the command, the
  template helper a template's source. Each message, traceback and issue
  placeholder is now rebuilt: a configuration error keeps its
  integration, file, line and key path; a mapping, a list, a quoted text
  other than an entity id and a "got" tail are replaced; a URL keeps its
  scheme and host only; the loggers that print the owner's files,
  commands or templates keep their known forms' words and no line of
  another form. A traceback keeps its frames and the exception's type.
  Only the fields Core is known to send leave, and the result counts the
  parts replaced (`redactions`). Free text from every integration cannot
  be proven clean: this removes the forms known to quote.

### Added

- Eleven control tools for the settings a scene of a thermostat, a fan,
  a humidifier or a tilting cover holds beside its state (ADR 0032,
  0.86.0-dev): `climate_set_preset_mode`, `climate_set_fan_mode`,
  `climate_set_swing_mode`, `climate_set_swing_horizontal_mode`,
  `fan_set_preset_mode`, `fan_set_direction` (`forward` or `reverse`),
  `fan_oscillate` (`true` or `false`), `humidifier_set_mode`,
  `cover_open_cover_tilt`, `cover_close_cover_tilt` and
  `cover_set_cover_tilt_position`. Each is decided by the rules as the
  other control tools are, and its value is shown in the approval as it
  is sent. A script or an automation that calls one of these services
  with the tool's one field now runs by the rules over its entities
  alone, where before it waited as not read whole.

- Scripts and automations are run as what they do (ADR 0026,
  0.80.0-dev): the control tools `script_turn_on`, `automation_trigger`,
  `automation_turn_on` and `automation_turn_off`. The owner's rules
  decide the script or automation, every entity its running
  configuration acts on (for `control`) and every entity it reads in a
  trigger, a condition or a wait (for `read`), read from Home Assistant
  at each call: one the rules do not allow refuses the call. What
  ha-airlock cannot read whole (a template, a service the check does not
  know, a call to another script, a lock or alarm step, the old keys
  `trigger`, `condition`, `action`) waits for the owner's approval,
  which says so, and is refused to a client of the remote profile. An
  approval holds for the configuration's exact text. One that names a
  service of the Never list anywhere, a template's text included, is
  refused and cannot be approved. `automation_trigger`
  checks the automation's conditions (`skip_condition: false`), unlike
  Home Assistant's default; `script_turn_on` sends no variables. The
  page's in-force view marks the control of a scene, script or
  automation the rules let through as decided by its content too. Note:
  a rule that allows `control` for all entities, an area or a label now
  also matches the scripts and automations there; each is still decided
  by what it does.

- Scenes are activated as what they set (ADR 0026, 0.79.0-dev): the
  control tool `scene_turn_on`. The owner's rules decide the scene and
  every entity it sets, read from Home Assistant at each call: one
  entity the rules do not allow refuses the run. A scene that sets a
  lock, an alarm panel, a garage, door or gate cover or a gas valve, or
  one ha-airlock cannot read whole (a scene of another integration, one
  that sets a script, an automation, another scene, a group or an entity
  without a registry entry) waits for the owner's approval, which says
  so, and is refused to a client of the remote profile. An approval
  holds for the entities the scene set when it was given. Note: a rule
  that allows `control` for all entities, an area or a label now also
  matches the scenes there; each is still decided by what it sets.

- Media players (ADR 0025, 0.78.0-dev): nine control tools,
  `media_player_turn_on`, `_turn_off`, `_media_play`, `_media_pause`,
  `_media_stop`, `_media_next_track`, `_media_previous_track`,
  `_volume_set` and `_select_source`. The volume is given as a whole
  percent, shown as such and sent as its exact hundredth; a source must
  be one the player's source list holds, read by ha-airlock at every
  call, and an approval holds for that list only. A universal media
  player, and a player grouped with another (its `group_members`), are
  refused as forwarding. No toggle, volume step, mute,
  `play_media` or `join`.

- Locks and alarm panels (ADR 0024, 0.77.0-dev): eight control tools,
  `lock_lock`, `lock_unlock`, `lock_open` (unlatch: the door opens),
  `alarm_control_panel_alarm_disarm` and arming for home, away, the night
  and vacation. Every call waits for the owner's approval, even under a
  rule that allows it, and a client of the remote profile is refused
  them. No tool takes a code: Home Assistant adds the default code the
  owner stored with the entity, and refuses a lock's call or arming that
  needs one where none is stored. Triggering an alarm and arming in a custom mode are
  not offered. A lock or a panel of `group`, `switch_as_x` or `template`
  is refused as forwarding.

- The page states what the remote profile never reaches (ADR 0023,
  0.76.0-dev): the approval form says it when `remote` is chosen; the
  list of approved applications marks a remote grant that no rule in
  force opens anything to, whose every call is refused; the rule form
  says when a rule names the profile `remote` with a change of
  configuration, a system action or the files, which it decides nothing
  for. A refusal of one of the remote profile's floors is still recorded
  as `remote_profile`, and its result now names the floor
  (`refused: a system action`, …) in place of a bare `refused`.

- Raw logs, two read-only tools of the class `diagnose` (ADR 0022,
  decisions 7–10; 0.72.0-dev). `supervisor_log_read` reads the log of
  Core, the Supervisor or the host's system journal, `app_log_read` the
  log of one App by its slug, both through Home Assistant's own
  Supervisor view; 100 lines by default, at most 500. Every line leaves
  through the log-text redactor of `system_log_list`, after colour codes
  and control characters are removed; a record in Core's or the
  Supervisor's format is cleaned under its logger, its traceback with it.
  A line is cut at 2000 bytes, the answer read to 256 KiB, and a line the
  limit cut is dropped. Neither is open to a client of the remote
  profile, whatever the rules; ha-airlock's own App's log is refused,
  which Home Assistant would serve (measured on Core 2026.12.1). The
  first rule set ("Read everything") opens both to local clients.

- History and statistics, three read-only tools (ADR 0022, decisions
  3–6; 0.70.0-dev). `history_read` returns the states of up to 20 named
  entities over at most 7 days, 2000 states in all with the oldest cut
  first; attributes only when asked. `statistics_list` lists the
  long-term statistics the rules let the client read; `statistics_read`
  returns their rows for up to 20 entities by `5minute`, `hour`, `day`,
  `week` or `month`, 2000 rows in all, over a window bounded by the
  period. Each named entity is decided by the rules. An entity the entity
  registry does not hold is refused, because the recorder keeps the
  history of a removed entity and answers for any id (measured on Core
  2026.12.0); an external statistic (`domain:name`) is neither listed nor
  read. A client of the remote profile reads no history of a device
  tracker or a person, whatever the rules.

- An AppArmor profile, `apparmor.txt` (ADR 0020, decision 4;
  0.69.0-dev): Docker's default profile plus the file floor, held under
  the process. The server cannot open a name containing "secret" or
  anything under `.storage/` in Home Assistant's configuration folder,
  nor write there. The search for a `secrets.yaml` that includes other
  files (ADR 0021) runs in a helper, `/app/ha-airlock-secrets`, the only
  program the profile lets read one; it takes no input and answers with
  one word, and any other answer refuses the read. The Supervisor's
  security rating of the App rises by one.

- The audit record of a file tool holds its accesses as a field of their
  own, `files` (0.68.0-dev): for each read the path, the bytes, the
  SHA-256 and the values redacted; for each listing the folder and what
  was shown and hidden. They were appended to `result` before. The page
  shows them in the record's detail under "Configuration files", and its
  search finds a read by the path or the hash. `README.md` and
  `SECURITY.md` say what the App can reach and read, and that no AppArmor
  profile confines it yet.
- `config_check` (tier R0, class `diagnose`, ADR 0020; 0.67.0-dev): runs
  Home Assistant's check of its configuration files and returns `valid` or
  `invalid` with Core's errors and warnings. Core's messages quote the
  configuration, so each is rebuilt from the integration, the file, the
  line and the path of keys, and the rest is replaced (`redact.CheckConfig`);
  a message of a form the server does not know is replaced whole. The
  gate's connection for R0 admits this one POST as a read.
- Reading Home Assistant's configuration files (tier R4, class `files`,
  ADR 0020 and ADR 0021; 0.66.0-dev): `config_file_list` lists one folder
  with a count of what is hidden, `config_file_read` returns one `*.yaml`
  file (or a template under `custom_templates/`) in a range of lines. The
  App maps the folder read-only (`homeassistant_config:ro`), and
  `internal/hafiles` is the only code that opens it. Never read, whatever
  the rules say: names containing `secret`, names starting with a dot,
  `.storage/`, the folders of code and served files, links, hard links,
  files over 256 KiB or not UTF-8, and anything while a `secrets.yaml`
  holds a tag or is a link. Local profile only; no rule set allows it by default. The
  text is redacted by `redact.YAML` (values and blocks under sensitive
  keys; `!secret name` kept); the audit record holds the path, the size
  and the SHA-256 of the bytes read, never the content. The rule editor
  offers the class. See `docs/files.md`.

- The concept (`CONCEPT.md`), the assistant guide (`CLAUDE.md`), and the
  repository skeleton: module, build and lint gates, licence-header guard.
- The read-out of phase 0 in `CONCEPT.md` §8 and §9, and the first two
  decision records: one Go App without an integration inside Core
  (ADR 0001), approval in the Ingress UI only (ADR 0002).
- `CONCEPT.md`: the App provisions its own Home Assistant user on first
  start, the scope of the Never list is stated against that, and the
  attribution of a dedicated user's calls is measured on a running system.
- `ha-airlock probe` and the packaging as a Home Assistant App
  (`config.yaml`, `Dockerfile`): run inside the App container, it reports
  whether Core is reachable through the Supervisor proxy and directly. It
  only reads.
- ADR 0003: ha-airlock acts in Core as a user of its own and connects
  directly; the probe showed that an App container reaches Core.
- The audit log (`internal/audit`): append-only JSON lines chained by
  SHA-256, and `ha-airlock audit verify FILE` to check a log. Nothing
  records into it yet. See `docs/audit-log.md`.
- `internal/hacore`: a client for Core's WebSocket API, and a fourth check
  of `ha-airlock probe` that reports which Home Assistant user the
  Supervisor proxy acts as.
- `ha-airlock provision` (`internal/provision`): on the first start the App
  creates its own Home Assistant user through the Supervisor proxy, logs
  in as it once and keeps the refresh token; the password is not stored.
  The creation is the first record of the audit log and is announced in
  the logbook and as a notification. A user of that name that the App did
  not create is never taken over. The App's container now runs this
  command. See `docs/own-user.md`.
- ADR 0004: the OAuth 2.1 authorization server is part of the App, clients
  are approved in the Ingress UI, and a profile is assigned per client.
  `CONCEPT.md` §3, §4, §5 and §10 follow. Not implemented yet.
- `CONCEPT.md` §9: provisioning measured on a running Home Assistant.
- The MCP server (`ha-airlock serve`), which the App's container now runs:
  - `internal/catalog`: the static tool catalogue, with a first tool,
    `system_log_list`.
  - `internal/policy`: default-deny per profile and tier, from an optional
    `policy.json`.
  - `internal/redact`: credentials and coordinates are removed from every
    result and from what the audit log keeps.
  - `internal/gate`: the one enforcement point — identity, policy, tool,
    redaction, audit record. A call that cannot be recorded returns
    nothing.
  - `internal/oauth`: the authorization server of ADR 0004 — clients
    identified by a metadata document, approved by an administrator in the
    Ingress page after comparing a code, PKCE, opaque tokens stored as
    hashes, rotating refresh tokens.
  - `internal/mcpserver`: the catalogue over MCP, Streamable HTTP.
  See `docs/connecting-a-client.md`.
- Four more read-only tools: `repairs_list_issues`, `config_entries_list`,
  `trace_list`, `logbook_events`.
- `ha-airlock tools` prints the list of tools from the catalogue;
  `docs/tools.md` is its output, and a test fails when they differ.
- The kill switch (`internal/halt`): one button in the sidebar page makes
  the gate refuse every tool call until it is released; the state survives
  a restart.
- A limit of tool calls per minute and client, 60 for the `local` profile
  and 30 for `remote`, adjustable with `limits` in `policy.json`.
- The audit log in Home Assistant: the ha-airlock page links to a view of
  the records, newest first, for administrators. Opening it checks the
  whole chain and compares the end of the file with the last line the
  server wrote, so lines cut off the end are reported while the server
  runs. See `docs/audit-log.md`.
- Control (tier R1): six tools turn entities of the domains `light`,
  `switch` and `input_boolean` on and off. An entity must carry the Home
  Assistant label the policy names (`control_label`, default `airlock`).
- Approval of actions: the policy knows the decision `approval`, and it is
  the default for R1 in the `local` profile. Such a call waits, is shown
  in the ha-airlock page with a description written by the server, and
  runs once when it is repeated after an administrator approved it. See
  `docs/approving-actions.md` and ADR 0005.
- Two more read-only tools: `entities_list` (the entity registry with
  labels, by domain or label) and `states_get` (state and attributes of
  up to 50 named entities).
- While an action waits for approval, ha-airlock keeps one notification
  in Home Assistant that says so and nothing more; it is dismissed when
  nothing waits. Expired requests are noticed and recorded within about
  twenty seconds.
- The approval page shows, beside a waiting action, the state its entity
  is in at that moment.
- **Undo.** The sidebar page lists the last twenty configuration changes
  with what was there before and after, and an administrator can take one
  back there. Nothing is written if the object has changed since. An
  application cannot undo. See `docs/changing-configuration.md`.
- ADR 0006 records the first configuration changes on a real system: a
  toggle helper created, changed and deleted through ha-airlock, each
  after the owner's approval.
- ADR 0006 records the first undo on a real system: a helper created
  through ha-airlock was taken back by the owner in the sidebar page.
- ADR 0006 records an undo on a real system of a helper that Home
  Assistant stored with more keys than were asked for (`input_number`).
- The first tools that change configuration (tier R2): `input_boolean_create`,
  `input_boolean_update` and `input_boolean_delete`, and the read-only
  `input_boolean_list`. They are off until the policy file opens the kind
  `helper`, never run without an approval, and show the owner the present
  configuration beside the requested one. See
  `docs/changing-configuration.md`. Undo is not built yet.
- The gate knows how a configuration change runs, ahead of the tools: the
  policy for the kind, the tool's plan read from Home Assistant, the
  release of the object, an approval bound to the state that was read,
  the journal, then the write; what was created is given the control
  label (ADR 0006).
- The policy file knows tier R2's rules, ahead of the tools: R2 cannot be
  set to `allow`, and a `configuration` object switches each kind of
  configuration on (`approval`) or off and says whether its objects are
  released by the label or all (ADR 0006). No tool of tier R2 exists yet.
- `internal/changes`: the journal a configuration change will be recorded
  in before it is written. Nothing uses it yet.
- ADR 0006: how configuration changes (tier R2) will work — a difference
  rendered by the server, an approval bound to the state it was shown
  against, a journal with undo in the sidebar page, a content check for
  automations, scripts and scenes, and what no policy can enable. Nothing
  of it is built yet.
- ADR 0004 and ADR 0005 record the first run on a real system: Claude
  Code connected by its metadata document, read a state, and switched the
  test helper after the owner's approval. `docs/connecting-a-client.md`
  says how Claude Code is connected.

- Helpers of seven more domains can be listed, created, changed and
  deleted, on the terms of the toggle helpers: `input_button`,
  `input_number`, `input_text`, `input_select`, `input_datetime`, `counter`
  and `timer`. A text helper in the password mode is withheld: its
  configuration is not returned, it is not changed or deleted, and none is
  created. The input schema of a tool names every field its domain
  requires.

- Areas, labels and the entity registry can be changed: `area_create`,
  `area_update`, `label_create`, `label_update` and `entity_update` (name,
  icon and area of a released entity), each changing only the fields it
  is given, and `area_list`, `label_list` and `floor_list` to read them.
  An area is released by carrying the owner's label itself and is given
  it when ha-airlock creates it; a label is of kind `label`, which the
  policy file opens for all labels but the control label. No tool deletes
  an area or a label; the undo of a creation does, while nothing refers
  to it. A floor or an area a change names must exist, and an area's
  picture must be a path on this Home Assistant. ADR 0006 records the
  narrowing.
- Every tool declares its action class (`read`, `diagnose`, `control`,
  `configure:<kind>`) and what a call of it is about: nothing, the
  entities or objects its arguments name, the items of its result, or a
  creation (ADR 0007, step 2). `docs/tools.md` shows the class. The gate
  does not decide by it yet.
- The owner's rules are stored (ADR 0007, step 3): `rules.json` in the
  App's data directory, changed only on the sidebar page, where an
  administrator edits the rule set as JSON. Every change is recorded in
  the audit log first, with the hash of the file after it (`rules_hash`).
  The first start creates the rule "Read everything" and nothing else. A
  file that does not hash to the value recorded last, or a record without
  a file, refuses every tool call until an administrator accepts the
  stored rules as shown or resets them to "Read everything". See
  `docs/rules.md`.
- The sidebar page's JSON interface (ADR 0007, step 6, slice 1), the
  ground for the page as an application: `api/v1/status` (version, kill
  switch, hash of the rules in force), `api/v1/rules` and
  `api/v1/audit?before=` (the records as the log holds them, `omitted`
  included). Every route answers only an administrator who sends the
  page's token in `X-Airlock-Token`, the same token the forms carry; a
  request that changes something must be JSON of at most 64 KiB. The
  check lives in the new package `internal/panel`.
- The audit page shows how many items a filtered list left out:
  "filtered · 3 omitted".
- **The sidebar page's new application, first view** (ADR 0007, step 6,
  slice 2). `app` (linked as "New page (preview)") serves a Lit
  application that shows the status: running or halted, the version, the
  rules hash and the hash of the page itself. The shell and its files
  answer an administrator only, under a Content-Security-Policy that
  allows scripts, styles and requests from the page's origin only, with
  no inline code; the page's token travels in a `<meta>` element. The
  colours are Home Assistant's defaults and follow the browser's light or
  dark scheme. The bundle is built from `web/` and committed under
  `internal/panel/dist`, so the image is built without Node.
  `GET api/v1/status` reports `bundle_hash`; `make web-hash` prints the
  same hash for a checkout.
- **Rules in force** (ADR 0007, step 6, slice 3a). The new page shows, for
  an approved client, what the gate decides for every entity per class of
  call (read, control, configure:entity, configure:helper), with the
  deciding rules and the checks that stop a call before the rules, and
  explains one entity: every rule that counts and what the rules select
  on. The page asks the gate's own decision with the registries read for
  the request, so it shows what a call would meet. New routes:
  `api/v1/clients`, `api/v1/in-force`, `api/v1/explain`. See
  `docs/rules.md`.
- **What if** (ADR 0007, step 6, slice 3b). The new page says what the
  gate would do with one call of an approved client — a tool and its
  arguments — by the rules in force and Home Assistant as it is now: the
  decision and the deciding rules, the check that stops it, the refusal
  its audit record would hold, whether it waits for an approval, what a
  change would change, and for a list that its filter decides the items. The gate runs the call's own steps up to the
  approval, a change's plan included, with Home Assistant reached for
  reads only; nothing runs, nothing is parked, nothing counts against the
  client's rate limit and nothing is written to the audit log. While the
  kill switch is engaged the answer says so and still gives the
  decision. New routes: `GET api/v1/tools`, `POST api/v1/what-if`. See
  `docs/rules.md`.

- Every tool call's audit record names the rule set it was decided under
  (`rules_hash`), refusals by the rules included; so does the record of
  an undo of a change to a label. A call refused before the rules are
  read carries none. The hash equals the one a what-if of the same call
  names. See `docs/audit-log.md`.

- The new sidebar page shows the audit log: a card "Audit log" with the
  records newest first, a hundred at a time, whether the chain holds or
  where it breaks, and the rules that set each decision. It reads
  `api/v1/audit`. The form page's own audit view (`GET /audit`) is
  removed; its address answers 404 (step 6, slice 4-1).

- The new sidebar page shows the configuration changes: a card
  "Configuration changes" with every change the journal holds, newest
  first, before and after field by field as the server lays them out, and
  Undo. It reads `api/v1/changes` and undoes through `POST
  api/v1/changes/undo {id}`, which answers 404 for a change the journal
  does not hold and 409 for one that cannot be taken back. The form
  page's list and its `POST /undo` are removed; that address answers 404
  (step 6, slice 4-2).

- The new sidebar page shows the tool calls that wait for approval: a
  card "Waiting for your approval", oldest first, with the summary
  ha-airlock wrote, the entities with their present state, a
  configuration change field by field, the client, the tool, the
  arguments and how long the call has waited; it reads the list again
  every ten seconds. It reads `api/v1/approvals` and decides through
  `POST api/v1/approvals/decide {id, approve}`, which needs both fields
  and answers 404 for a call that no longer waits. The form page only
  counts the waiting calls and links to the new page; its `POST /action`
  is removed and that address answers 404 (step 6, slice 4-3).

- The new sidebar page decides and revokes applications: a card
  "Applications" lists the requests that wait for approval (the code the
  application's browser shows, its name, the hosts, how long it has
  waited) and every grant (profile, approved, last used). It reads
  `api/v1/clients/waiting` and `api/v1/clients`, decides through
  `POST api/v1/clients/decide {code, approve, profile}` (an approval
  needs a profile; **Approve** stays disabled until one is chosen) and
  revokes through `POST api/v1/clients/revoke {grant}`, after a second
  press. A request that no longer waits and a grant that does not exist
  answer 404. `api/v1/clients` now lists every grant with its id and
  times, where it listed each client and profile once. The form page
  only counts the waiting requests and links to the new page; its
  `POST /decide` and `POST /revoke` are removed and answer 404 (step 6,
  slice 4-4).

- The new sidebar page operates the kill switch: the status card has
  **Halt all tool calls** (one press) and **Release** (after a second
  press), through `POST api/v1/halt {engage}`, which needs `engage` and
  answers with the switch's state. A press the switch reports a problem
  with answers 500 and says which way the switch stands: a failed halt
  still halts, a failed release does not release. The form page only
  shows whether the switch is engaged and links to the new page; its
  `POST /halt` is removed and answers 404 (step 6, slice 4-5).

- The new sidebar page edits the rules (ADR 0007): a **Rules** card with
  the set in force as a JSON draft, **Check**, which shows what the draft
  changes — the rules added, removed and changed, each marked where it
  loosens, and for every approved client the entities whose decision moves
  from one effect to another — and **Apply**, offered only for the text
  that was checked. A draft that loosens the rules needs a second press,
  and the server applies it only with the `shown` value its check answered
  for that text against the set in force (`POST api/v1/rules/check {base,
  rules}` writes nothing; `POST api/v1/rules {base, rules, shown}` answers
  409 for a stale base, or for a loosening draft without that value or
  with one from another check). A label that no rule names any more
  counts as a loosening, since the gate's guard on labels the rules name
  goes with it. Broken rules are accepted or
  reset on the page, each on a second press (`POST api/v1/rules/accept
  {shown}`, `POST api/v1/rules/reset {}`). Three presets — read
  everything, control lights and switches, configure helpers (ask) — are
  added to the draft from `GET api/v1/presets`. The routes that carry a
  rule set take a body of up to 1 MiB, the others 64 KiB as before. The
  form page only shows the number and hash of the rules, or why they are
  broken, and links to the new page; its `POST /rules`, `/rules/accept`
  and `/rules/reset` are removed and answer 404, and it no longer carries
  the page's token (step 6, slice 3c).
- **The sidebar page speaks German and English.** Every text the page
  draws itself comes from one catalogue per language
  (`web/src/i18n/`); the type checker refuses a German catalogue that
  lacks a key of the English one or has one more. The server chooses the
  language from the browser's `Accept-Language` among German and English,
  English when neither is asked for, and writes it into the page; nothing
  of the header is written into the page. Texts the server sends (error
  messages, notices, the approval sentence, the audit log's records) are
  still English (step 6, slice 5-1).
- **The page's error messages, notices and stops in German.** Every
  error answer of the page's API names ha-airlock's own sentence by a
  key, `{"key", "params", "error", "detail"}`: the page draws the key in
  its language; `error` is the whole answer in English, for a reader
  without the page; `detail` is a cause that is not ha-airlock's own
  sentence — what Home Assistant answered, why a rule is not valid — and
  stays English. A notice in the status is `{"key", "params"}` instead of
  an English sentence; the log keeps the English text. Where a call stops
  before the rules, the in-force view and the what-if name the gate's
  decision in the page's language. Guards: every key the server sends is
  in the page's English catalogue with the same text, every error answer
  and notice names a key constant, every decision the gate records has a
  stop text, and every refusal of the page's API carries a key the page
  knows. The approval sentence and the audit log's records are still
  English (step 6, slice 5-2).
- **Each administrator chooses the page's language.** The status card
  offers "As the browser", English and Deutsch; the choice is stored per
  Home Assistant user in the App's data directory
  (`preferences.json`, `internal/prefs`) and comes before the browser's
  `Accept-Language`. New routes `GET` and `POST api/v1/preferences`
  (`{"language": "" | "en" | "de"}`, answered with the language the page
  then speaks); any other value is refused and stores nothing. A stored
  value the page does not speak is ignored. Guard: a language stored by
  one administrator draws the shell in it for them and leaves another
  administrator's language unchanged (step 6, slice 5-3).
- **The approval sentence is said in the administrator's language.** The
  catalogue declares each sentence as a form (run, turn on, turn off,
  create, change, delete), a noun with its English and German words, and
  an identifier of a checked shape (`internal/phrase`); the server renders
  it when it is shown: on the sidebar page in the language the page
  speaks to that administrator, in the audit log in English. The remark
  that an area's entities move with it to a new floor is rendered the same
  way. The English wording of a registry change now reads like a helper's:
  "Change the area kitchen" instead of "Change an area kitchen". Guard: a
  waiting call is German for an administrator who chose German, English
  for one who did not, English in the audit log's denial, and a name the
  client sends is in neither (step 6, slice 5-4).
- **The authorization pages speak German and English.** The page a
  client's browser waits on and the page that refuses a request choose
  their language from the browser's `Accept-Language` among German and
  English, English otherwise; there is no Home Assistant user on these
  pages, so no stored choice comes first. Their words come from the same
  catalogue as the approval sentence (`internal/phrase`), which now also
  holds the one match of `Accept-Language` the sidebar page uses. Nothing
  of the header is written into a page, and the pages answer with
  `Vary: Accept-Language`. The errors sent to a client's redirect URI are
  OAuth's and stay English. Guard: the waiting page and a refusal, as the
  server is built, are German for a German browser, English for any
  other, and a header carrying markup is in neither (step 6, slice 5-5).
- **A tool reaches Home Assistant only through what it declares.** Every
  tool's endpoints are now a typed declaration: a WebSocket command, one
  service, or a REST method on a path with at most one key segment. The
  gate hands a tool's code a connection that refuses everything else, at
  every place it hands one over: the handler, a change's plan, its write
  and the reading back, and the way back an administrator asks for. An
  endpoint marked "undo only" passes only on the way back. A plan, made
  before the approval, and the plan of a way back may send reads only,
  even of what the tool declares, and a connection a tool keeps past its
  turn passes nothing. A refused request never reaches Home Assistant,
  and the call is refused and audited as `undeclared_endpoint` even when
  the tool's code swallowed the error; nothing of its answer goes out. This closes ADR 0006's
  known weakness that the commands a tool sends were declared, not
  enforced. `internal/hacore` also speaks Core's REST API with the same
  token, follows no redirect and keeps a key in its one path segment, for
  the configuration tools of ADR 0008. Guard: every tool of the
  catalogue, served as main builds the server, whose code sends a
  command, a service and a REST path it does not declare, is refused, and
  none of them reaches Home Assistant (ADR 0008, step 1).
- **Scenes (ADR 0008, step 2).** `scene_list` and `scene_get` read the
  scenes made in Home Assistant's scene editor; `scene_get` leaves out
  every entity of the scene the client may not read, as a list does, and
  the audit record counts them. `scene_create` and `scene_update` write a
  scene under the class `configure:scene`, always after an approval. The
  whole scene as the write would leave it is checked first, by a new pure
  package `internal/content`: no key beyond id, name, icon, entities and
  metadata, entity ids in Core's lower-case form, no entity of `script`,
  `automation`, `scene` or `group`, a state that is a string or a
  boolean, and no template anywhere. Then every entity it names is
  decided for `control` by the owner's rules, when the call is parked and
  again when it is repeated: one that is denied or that no rule allows,
  one under the lock minimum (locks, alarm panels, garage, door and gate
  covers), one Home Assistant does not know, a group that forwards and an
  entity of ha-airlock's own App each refuse the whole scene; the client
  is not told which of these it was, the audit record is. The approval
  page lists every entity with the rules that decided it, and a note that
  Home Assistant reloads every scene and rewrites `scenes.yaml`. A new
  scene gets a random key of 32 hexadecimal characters; undo deletes it
  (an endpoint declared for the way back only), and undo of an update
  writes the recorded scene back under its key. The rules page shows
  `configure:scene` for scene entities. A configuration kind that acts
  and has no content check wired is refused.
- **Scripts (ADR 0008, steps 3 and 4).** `script_list` and `script_get`
  read the scripts made in Home Assistant's script editor; `script_create`
  (under an `object_id` the client gives, so the approval names
  `script.<object_id>`) and `script_update` write one under the class
  `configure:script`, always after an approval. The whole script is
  checked first by `content.Script`: no template anywhere, every step one
  known action with its closed list of keys, a service call only to
  `turn_on`/`turn_off` of `light`, `switch` and `input_boolean` with its
  targets in `target.entity_id` and of the service's domain, no entity id
  in `data`, conditions `state`, `numeric_state`, `time`, `sun`, `zone`,
  `trigger`, `and`, `or`, `not`; events, devices, variables, scenes,
  `wait_template` and `wait_for_trigger` refused, and the Never list's
  services refused whatever the rules say. Every entity a call switches
  is decided for `control`, every entity a condition reads for `read`,
  each under the lock minimum and refused when Home Assistant does not
  know it. The approval page says for each entity whether the script
  switches or reads it, and notes that Home Assistant reloads its scripts,
  stops the runs of the one written and rewrites `scripts.yaml`.
  `script_get` withholds a sequence the check cannot read or that names
  an entity the client may not read, and says so. The rules page shows
  `configure:script` for script entities. A declaration of a command of
  user and token management or of a Never-list service is invalid.
- **Automations and triggers (ADR 0008, step 5).** `automation_list` and
  `automation_get` read the automations made in Home Assistant's
  automation editor; `automation_create` (under a key of 32 random
  hexadecimal characters the server chooses) and `automation_update`
  write one under the class `configure:automation`, always after an
  approval. The whole automation is checked first by
  `content.Automation`: its triggers are one of seven platforms —
  `state`, `numeric_state`, `time`, `time_pattern`, `sun`, `zone`,
  `homeassistant` — each with its closed list of keys, one level of
  `triggers:` sublist; every other platform, a platform with a dot,
  `variables`, `options` and `target` are refused. Its conditions and
  actions are a script's. At the top, `id` (it would move the automation
  to another key), the old keys `trigger`, `condition` and `action`
  (Core renames them in what it stores), `use_blueprint`, `variables`,
  `trigger_variables` and `initial_state` are refused. Every entity a
  trigger watches is decided for `read`. The approval page notes that the
  automation runs by itself without a user, that a new one is on at once,
  that a write stops its runs and rewrites `automations.yaml`.
  `automation_get` withholds triggers, conditions and actions together
  where it cannot show them, and says `content_withheld`. A script may
  now hold `wait_for_trigger` with the same triggers. The rules page
  shows `configure:automation` for automation entities.
- **The page flags what ha-airlock wrote that acts (ADR 0008, step 6).**
  A card **What ha-airlock wrote that acts**, above the changes, lists
  every scene, script and automation whose newest change through
  ha-airlock was made and not undone, read from Home Assistant now by the
  reader the undo uses, over a connection that passes reads only. Each is
  decided as a repeated write of its present state would be, up to the
  approval, under the rules in force and for the client that wrote it:
  the object itself under `configure:<kind>`, then the content check and
  every entity it names, by the very functions a write passes. An item
  is *allowed* (with its entities and the rules that allowed each),
  *flagged* (with the decision, the rule and the place), *undecided*
  (what could not be read is never shown as allowed); an object deleted in
  Home Assistant, its entity gone with it, is left out and listed again
  once it is back, one the editor's file no longer holds while its entity
  stands is undecided. A client
  that is no longer approved has its items flagged (`client_unknown`); an
  object whose recorded entity is no longer in Home Assistant (renamed)
  is undecided; a state too large to put before the owner is flagged. An
  edit made in Home Assistant since shows as its rows, and the undo is
  not offered for it. The flag changes nothing in Home Assistant. The
  listing is a view: nothing is audited, asked for or counted. New route
  `GET api/v1/written`.
- The rules check lists what the draft would decide otherwise of what
  ha-airlock wrote that acts: each scene, script or automation whose
  state moves (from allowed to flagged, or back), with the draft's rule
  and place. Both rule sets judge one reading of Home Assistant; where it
  cannot be read the page says so instead of listing nothing. Shown only:
  Apply reads nothing from Home Assistant and asks no second press for it
  (0.36.0-dev).
- The page: the card "What ha-airlock wrote that acts" is read again when
  the rules in force change and after an undo in either card, and its
  header and the status card show how many items are flagged, from the
  card's own answer. Undo in that card and in the changes card takes a
  second press, whose text says what the undo does in Home Assistant
  (0.36.0-dev).

- The page in three groups: *Waiting* (status, approvals), *What
  happened* (what ha-airlock wrote, the changes, the audit log) and *What
  may happen* (clients, rules, rules in force, what-if). The changes, the
  audit log and the rules in force start collapsed (0.37.0-dev).
- Long lists are paged by the server, with one pager on the page:
  `api/v1/audit` takes `limit` (25 by default, at most 200) and the
  filters `decision`, `client` and `tool`, which the server applies to the
  whole log; the chain is checked whatever the filter. `api/v1/in-force`
  takes `after`, `limit` (50, at most 200) and an id search `q`, and
  answers a `total`; `api/v1/changes` takes `before` and `limit` (25, at
  most 200) (0.37.0-dev).
- Areas by name: the rules in force show each row's area name and offer
  the areas by name in a select, read from the area registry the gate
  already reads for its decisions; every filter and decision stays on the
  area's id (0.37.0-dev).
- A change is titled by its object's names, before and after, read from
  the recorded states: "automation A → B changed (automation.x)"
  (0.37.0-dev).
- An undo records the name Home Assistant shows for the administrator
  (the Supervisor's `X-Remote-User-Display-Name`) beside the user id; the
  changes card shows the name. Undos recorded before keep the id
  (0.37.0-dev).
- The page in views with a side navigation: overview (what waits, what is
  flagged, the latest calls), approvals, activity (audit log, changes,
  what was written), rules, access (what applies, what if), applications,
  settings. Each view has its own address in the page, filters included,
  and keeps its state while another is shown (0.38.0-dev).
- One list for every long list: search, filters with several values and
  their counts over the whole list, saved filters per administrator
  (`api/v1/filters`, at most 20 per list), a counter and pages. The
  server answers every list in one shape (`items`, `total`, `next`,
  `facets`); the audit log is filtered by decision, client, tool, event
  and rule and searched in its arguments; what applies is decided for a
  chosen class over every entity, filtered by effect, area, floor, domain
  and label, and grouped by area or domain (0.38.0-dev).
- The rules editor as a form: the rules as a table with search and
  filters, a form beside it whose areas, floors, labels, devices and
  entities are picked by Home Assistant's names (`api/v1/names`) and
  stored by id, a draft bar with check, discard and apply, and the text
  as a switch. The form edits the draft text and keeps every field it
  does not know; the server checks and applies the text as before
  (0.38.0-dev).
- An appearance setting beside the language: light, dark, or as the
  browser. It is stored per administrator (`api/v1/preferences` takes
  `appearance` and keeps what a body leaves out) and written into the
  page's root element, so a dark choice does not flash light
  (0.40.0-dev).
- The registries are watched (ADR 0007, step 7): ha-airlock subscribes to
  Home Assistant's entity, device, area, floor and label registry events
  and, after each burst and every hour, reads every entity afresh and
  compares it with a baseline of what was last accepted. An entity a
  change there opened to an approved client under today's rules — a new
  entity, a move into an area, an area moved to a floor, a label — is
  recorded once in the audit log (`registry_opened`), listed in a new
  card above the card of what ha-airlock wrote, with the client, the class, the
  effect before and now and the rule, and announced by one notification
  in Home Assistant that names nothing. An administrator acknowledges it,
  bound to the state shown (`registry_acknowledged`). The event is a
  trigger only; a lost connection, missed events and a restart end in the
  same full read. The gate never reads the watcher. See
  `docs/rules.md` (0.41.0-dev).
- `scene_delete`, `script_delete` and `automation_delete` (ADR 0008,
  step 7): a client may delete what it could have written. The rule on
  the object decides the call, and the stored configuration is decided
  as a write of it is: every entity it names, with the lock minimum; an
  object the check cannot read (a template, a device trigger, a
  blueprint) is refused without saying where. A deletion always waits
  for an approval, which shows the stored configuration, the entities it
  names with their rules, what Home Assistant keeps beside the object
  (entity id, labels, area, name, icon, whether an automation is on) and
  what refers to it. Undo posts the recorded configuration under its key
  and lets Home Assistant give the rest back; it writes no label and no
  entity id, says which field Home Assistant did not give back, and is
  offered for 29 days, 6 for an automation recorded off (new undo state
  `expired`). What ha-airlock deleted leaves the card of what it wrote,
  and a deletion takes the object's earlier changes out of the journal
  when it leaves it. The catalogue holds 38 tools of R2 (0.42.0-dev).
- **Forget** in the list of changes (ADR 0008, step 7, decision 5): a
  scene, script or automation ha-airlock wrote that Home Assistant no
  longer holds, neither in its editor nor as an entity, can be forgotten
  by an administrator, from its standing change, with two presses. Its
  made changes no longer stand, the card of what ha-airlock wrote no
  longer reads it, the journal no longer keeps them for ever, and they
  are not undone; an object that comes back is not listed again. It is
  offered only where the server finds the object gone by the card's own
  test, read again on the press, and never while a write of the object
  still runs; the audit log records
  `change_forgotten`, or `change_not_forgotten` where Home Assistant
  still holds it. The list of changes has the state `forgotten`
  (0.42.3-dev).
- Control tools that set a value (ADR 0009, ADR 0007 step 8):
  `input_number_set_value`, `input_select_select_option`,
  `input_button_press`, `counter_increment`, `counter_decrement` and
  `counter_reset`, twelve R1 tools in all. A value is a number, sent and
  shown with the client's digits, or an option of a closed shape, shown
  in quotation marks; any other argument is refused. The approval
  sentence carries the value in the reader's language ("Set
  input_number.x to 21.5", "input_number.x auf 21,5 setzen"). Each
  further kind of entity comes under its own record (0.43.0-dev).
- Control tools for covers and valves (ADR 0010): `cover_open_cover`,
  `cover_close_cover`, `cover_stop_cover`, `cover_set_cover_position`,
  `valve_open_valve`, `valve_close_valve`, `valve_stop_valve` and
  `valve_set_valve_position`, twenty R1 tools in all. A position is a
  whole number from 0 to 100, said as how far it is open ("Set cover.x
  to 40% open", "cover.x auf 40 % offen stellen"); a decimal, `speed`,
  `toggle` and tilt are refused (0.44.0-dev).
- Control tools for climate devices, fans and humidifiers (ADR 0011):
  `climate_turn_on`, `climate_turn_off`, `climate_set_temperature`,
  `climate_set_hvac_mode`, `climate_set_humidity`, `fan_turn_on`,
  `fan_turn_off`, `fan_set_percentage`, `humidifier_turn_on`,
  `humidifier_turn_off` and `humidifier_set_humidity`, thirty-one R1
  tools in all. A temperature is said in the unit of Home Assistant's
  unit system, which the server reads at every call ("Set climate.x to
  21.5 °C"); the approval is bound to that unit and the audit record
  holds it (`facts`). A mode is one of Home Assistant's seven, said in
  the reader's language. Preset, fan and swing modes, `toggle`, the
  temperature range and a fan's speed steps are refused (0.45.0-dev).
- The audit log pairs an announced write with its outcome (ADR 0012): a
  record with `phase: "intent"` announces it, a later record with
  `intent: <seq>` closes it. An intent left open is reported, never a
  broken chain; an outcome that names no open intent breaks the chain,
  and the log refuses to append one. At start the server closes every
  intent a process before it left open with an `outcome_unknown` record,
  before it writes or serves anything else. `audit verify` exits with
  status 3 on a log whose chain holds but that records writes without a
  known outcome, and names them. The gate does not announce its writes
  yet; it does from the next step (0.46.0-dev).
- The page shows an announced write and its outcome as a pair (ADR 0012,
  0.49.0-dev): an announcement is named as one ("Undo announced"), never
  with the words of a done write, and says in which record its outcome
  is; an outcome names its announcement and shows the arguments it was
  announced with, also where the two are on different pages or one is
  outside the filter. Below the chain's state, a warning names the
  writes whose outcome is not known, and a note those announced without
  an outcome yet. `api/v1/audit` carries `pair` on each half of a write
  and `open` and `unknown` for the whole log; `?announcements=hide`
  leaves out the announcements, so the overview counts and shows each
  write once. An undo or a forget the audit log could not announce says
  on the page, in the reader's language, that nothing was changed.
- Dashboards in R2 (ADR 0017, 0.55.0-dev): `dashboard_list` and
  `dashboard_get` read them, `dashboard_create`, `dashboard_update`,
  `dashboard_save` and `dashboard_delete` change them, each after the
  owner's approval and with undo. A dashboard is selected only by a rule
  over everything (`configure:dashboard`). ha-airlock writes three cards
  (heading, tile, entities) and every action of them itself: none, or a
  tap on a tile's icon that toggles its light, switch or input_boolean.
  Every entity a dashboard shows is decided for `read`, one it toggles
  for `control`; a dashboard ha-airlock cannot read whole is withheld on
  read and never written over; the views are read again before a save
  and nothing is written when they changed since the approval. The
  sidebar page's "what acts" card decides a written dashboard like a
  repeated write of it. See `docs/changing-configuration.md`,
  *Dashboards*.
- The sidebar page names a dashboard by its title on the changes and the
  "what acts" card, and an undo that cannot give back what was before
  says so before its second press: a save over a dashboard Home
  Assistant held no views for is undone by empty views (0.56.0-dev).
- The first system action and its read (ADR 0018, 0.58.0-dev):
  `backup_create` (R3, class `system:backup`) starts a backup with the
  settings stored in Home Assistant and takes no argument; it waits for
  an administrator's approval every time, under a rule that asks, and the
  approval names the retention that may remove older automatic backups
  and that the backup is reported started, not finished. A busy backup
  manager and settings without a backup location are error results.
  `backup_list` (R0, class `diagnose`) returns the backups and the
  manager's state through a field allow-list: no password, no agent
  error text, no instance id.
- `core_restart` (R3, class `system:restart`, ADR 0018, 0.59.0-dev)
  restarts Home Assistant Core. It takes no argument and sends
  `homeassistant.restart` with no data: no safe mode, never a stop. It
  waits for an administrator's approval every time, under a rule that
  asks; the approval says that automations stop and ha-airlock cannot
  reach Home Assistant until Core is back. A restart that runs closes
  the connection without an answer and is recorded as an outcome
  unknown; Home Assistant's refusal over an invalid configuration is an
  error result that names Home Assistant's error code, not its text,
  which can quote a configuration value.
- The page knows the system actions (ADR 0018, 0.60.0-dev): the rule
  editor offers "Start a backup" (`system:backup`) and "Restart Home
  Assistant Core" (`system:restart`) with ask and deny, and marks a rule
  over one whose subject is not everything or that leaves something out;
  a waiting system action is marked on the approvals as one that cannot
  be undone. English and German. See `docs/system-actions.md`.
- The reads of Apps and updates (ADR 0019, 0.62.0-dev), all of class
  `read`, through Core only: `app_list` (the installed Apps with slug,
  name, version, repository and update entity; whether an App runs only
  where its running sensor is enabled, else null; no App's configuration
  is read), `update_list` (the update entities of the Supervisor
  integration, for Core, the Supervisor, the OS and each App, with the
  installed and the latest version and whether one is being installed)
  and `update_release_notes` (one update entity's release notes, marked
  as third-party text). Apps are listed only where the rules allow
  reading everything without an exception and hide nothing (an App's
  item names entities on its device), and ha-airlock's own App never,
  whatever the rules say; no App is listed while the own slug is
  unknown. An update entity the rules hide reads
  like one Home Assistant does not hold. See `docs/tools.md`.
- The App actions (ADR 0019, 0.63.0-dev): `app_start`, `app_stop` and
  `app_restart`, system actions of class `system:app`, each on one App
  named by its slug. Every call waits for an approval, which names the
  App by its slug and the name Home Assistant shows; the service is sent
  with the data `{app: slug}` and nothing else. ha-airlock's own App, by
  its slug or as `self`, and a slug Home Assistant holds no App for are
  refused whatever the rules say. A refusal passes on Home Assistant's
  error code, never the Supervisor's message, which can quote an App's
  options. The rule editor offers the class. See
  `docs/system-actions.md`.
- The update (ADR 0019, 0.64.0-dev): `update_install`, a system action
  of class `system:update` on one update entity, an App's or Core's.
  Every call waits for an approval, which names the App by its slug (or
  Core) and the installed and the latest version, and says that Home
  Assistant makes a backup first; for an App, that it then deletes the
  App's older update backups beyond the number it keeps. The service is
  sent aimed at the entity alone with `{backup: true}` and no version;
  the approval is bound to what the gate read of the entity, so a newer
  version Home Assistant reads while the call waits is asked for again;
  the Supervisor installs the latest it knows, which can be newer still. Refused
  whatever the rules say: the Supervisor's and the operating system's
  updates, every other integration's, ha-airlock's own App, and an
  entity that has no update available by its state (Home Assistant
  itself installs an older "latest" version where the two differ). An
  App's update answers once installed; Core's closes the connection and
  is recorded as an outcome unknown. The rule editor offers the class.
  See `docs/system-actions.md`.
- The page (ADR 0019, 0.65.0-dev): an App a waiting call acts on is
  listed as an App, by its slug and the name Home Assistant shows, with
  no state line, instead of an entity whose state is "not known"; no
  states are read for it.

### Security

- A credential in text, such as a log line, is now removed also where
  its key word ends a longer key (`mqtt_password`, `wpa_psk`), and the
  keys `psk` and `network_key` count as credentials: the Supervisor's
  refusal to start an App over invalid options quotes the App's options,
  and Core writes that refusal into its log, which `system_log_list`
  reads (0.63.0-dev).
- The frame for Apps and updates (ADR 0019, 0.61.0-dev): an App is a
  subject of its own, by its slug, read from the device registry where a
  device carries the identifier `("hassio", slug)` and the model of an
  App; only a rule over all reaches it, under the classes `system:app`
  and `system:update`. ha-airlock's own App, by its slug or as `self`, is
  refused to every App call whatever the rules say, and no App call runs
  while its slug is unknown. The services of system actions are a table
  of shapes, each declarable by a tool of R3 only and checked at the
  connection: `homeassistant.restart` bare; `hassio.app_start`,
  `app_stop`, `app_restart` with data exactly `{app: <decided slug>}`,
  never the own App or `self`; `update.install` aimed at the decided
  entity with data exactly `{backup: <bool>}`, no version. The Never
  floor gains `hassio/update/` (an update by slug past the own-App stop)
  and keeps `hassio.app_stdin` off; scripts and automations can call
  neither the App services nor `update.install`, `update.skip` or
  `update.clear_skipped`. **Tightened:** no entity of the `hassio`
  integration is controlled any more (`hassio_entity`): an App's switch,
  which starts and stops the App, was controllable at R1 where a rule
  allowed it, and is now refused whatever the rules say, also in
  scenes, scripts and automations. No tool uses the frame yet.
- The frame of system actions (ADR 0018, 0.57.0-dev): a rule class
  `system:<kind>` (`system:backup`, `system:restart`) that takes `ask` or
  `deny` only and selects nothing but `all`; every call of tier R3 waits
  for an approval whatever the rules say, and a client of the remote
  profile is refused it before the rules (`remote_profile`). The Never
  floor grows: no tool declares the Supervisor's commands (`supervisor/`,
  whose `supervisor/api` passes any Supervisor endpoint on), the backup
  commands that read or change the encryption key, delete, restore or
  test a key, or `backup/generate`, which takes a client's password.
  Restarting Core is declarable by a tool of R3 only and is sent bare,
  with no target and no data; scripts and automations still cannot
  restart. No REST path under `/api/hassio/` or `/api/backup/` is
  declarable. The gate runs tools of R0 to R3 only, and a `system:`
  class only on R3. An approval is never bound to a call without a key.
  No tool of R3 is in the catalogue yet.
- One process appends to an audit log (ADR 0013). The log takes an
  exclusive lock on its file when it is opened and holds it until the
  process ends; a second ha-airlock process on the same data directory
  is refused before it appends a byte, with `the audit log is in use`,
  and exits with status 1. Before, a second writer would have written
  the same sequence number again and broken the chain. A filesystem or a
  platform that does not take the lock does not start the server.
  `audit verify` and the page read without it. Nothing is left on disk
  after a crash (0.51.0-dev).
- A creation under a deleted entity's key got that entity's registry
  entry back from Home Assistant: its labels, area, device class, entity
  id, name and the rest, which the owner's rules select on and the
  approval never showed (measured on the owner's instance for a script and
  a helper; the client chooses a script's key and a helper's name). Every
  creation of an entity is now read back after the write; where the entry
  is not what a fresh one holds, or cannot be read, the creation is taken
  back, the client gets an error and the audit record says
  `restored_entry`. One that cannot be taken back stays in the journal,
  flagged on the page, with its undo. A creation whose entity has not
  appeared is read back by its key, and a helper created whose entity did
  not appear is kept as made, undone by its id, no longer as not made.
  The registry watch takes an entity with a registry entry that is gone
  out of its baseline, so that one coming back under its registry id is
  noticed as new
  (0.42.1-dev).
- A helper create whose answer was lost was listed as not made, though
  Home Assistant may have stored the helper: beyond undo, and never read
  back. The server now reads the helper list before the create; where the
  answer is lost or an error, the one helper added since that holds every
  field asked for is kept as made and unconfirmed under its id, read back
  and taken back like a confirmed creation, and undone by that id. A
  create that never reached Home Assistant (no token, no connection)
  stays not made. Where the helper cannot be told (several match, or a
  new one matches none, as a timer whose duration Home Assistant
  stores in another form than it was given), the change is kept unconfirmed without a key, so no undo
  deletes a helper the create did not add (0.42.2-dev).
- A service call is confined to the entities the rules decided for it,
  at the connection to Home Assistant: its target holds those entity ids
  and nothing else, its service data names no target, and the command
  holds no key ha-airlock does not send. A tool that aims a call
  elsewhere is refused as `undeclared_endpoint` and nothing reaches Home
  Assistant. No tool can declare a service over REST. A control tool
  that Home Assistant refuses tells the client the error code only: Core's
  message names an input_select's options and an input_number's range,
  which a rule that allows control does not open to reading (ADR 0009,
  0.43.0-dev).
- The minimum for locks reaches the new cover tools: a cover of class
  garage, door or gate waits for an approval whatever a rule allows. Gas
  valves join the minimum: they ask, and no scene, script or automation
  that ha-airlock writes may name one (ADR 0010, 0.44.0-dev).
- An entity without a registry entry is no longer controlled where the
  rules would allow or ask: a template entity or a generic thermostat
  written in YAML without a `unique_id` acted on entities no rule was
  asked about. The call is refused as `unregistered`, and a scene,
  script or automation that names such an entity is refused too. This
  takes away control of every YAML entity without a `unique_id`,
  harmless ones included; give it one. Generic thermostats and
  hygrostats are refused as `forwards` (ADR 0011, 0.45.0-dev).
- No tool reaches a dashboard's resources (ADR 0017, decision 7): the
  commands `lovelace/resources*` are on the floor no declaration passes,
  the list included, whose first call can import resources from the
  default dashboard. A dashboard defined in YAML is listed and its
  configuration never requested: Home Assistant resolves `!secret` when
  it reads one.

### Fixed

- The page's *What if* could show the answer to a question asked for
  another application or tool (0.81.5-dev): an answer still on its way
  when the application or the tool was changed was shown as the answer
  to the form as it now stood. It is now dropped. The facet *State* of
  *Written to Home Assistant* names its values in the page's language
  instead of `allowed`, `flagged` and `undecided`.

- The page's *Written to Home Assistant* left every item of an
  application that holds a local and a remote approval *not decided*,
  with an English reason on every language's page (0.81.4-dev). Such an
  item is now decided as the application writing it again through its
  local approval would be, so a rule tightened since flags it again; an
  application left with only a remote approval has its items flagged
  `remote_profile`. The in-force view, the explain and the what-if offered
  such an application once per profile and refused both; they now
  decide for the approval chosen (`profile` in the request).
- The record of a call refused `unsupported` (ADR 0028) now holds the
  `supported_features` the gate read, the reason of the refusal
  (0.81.3-dev).
- `lock_open` and the four arm tools no longer ask the owner to approve
  a call Home Assistant will refuse (ADR 0028, 0.81.1-dev): they read
  the entity's `supported_features` and refuse a lock that cannot be
  opened, or a panel without the arm mode, as `unsupported` after the
  rules let the call in and before it waits. A client the rules refuse
  is told nothing of the features. An entity with no state is now
  `unresolved` for these tools.
- A listed read that names what is missing (`states_get`,
  `update_release_notes`) returned `"missing": null` instead of an empty
  list when nothing was missing (0.62.1-dev).
- The documentation said a hold or a double tap on a tile's icon that
  toggles does nothing; Home Assistant's frontend takes them as one and
  two taps on that icon, measured on a test instance (ADR 0017,
  *Measured*). The approval of a dashboard write says so too
  (0.56.3-dev).
- A dashboard's earlier panel change (`dashboard_update`) can be undone
  after the undo of a later `dashboard_save` left the dashboard with
  empty views where it had none: the journal keeps what every undo
  left, read back from Home Assistant, and an older change's undo
  accepts that state; an undo whose result could not be read says so
  and vouches for nothing (0.56.2-dev).
- The sidebar page's "what acts" card said it lists scenes, scripts and
  automations; it names dashboards too (0.56.1-dev).
- A `dashboard_get` whose views ha-airlock could not read was withheld
  with the audit reason "the dashboard is not a JSON object"; the record
  now names why the stored views were refused and where (0.56.0-dev).
- A change that went to Home Assistant and got no answer — a timeout, a
  broken connection, a stop that cut the call — was recorded `error:`
  and, for an area, a label, the entity registry or a helper update or
  delete, listed as not made and beyond undo, though it may have landed.
  It is now recorded as `outcome_unknown` with `unknown: …`, kept as not
  confirmed and undoable; an R1 call and an undo get the same record,
  and the client is told the action may have been carried out
  (ADR 0016, 0.54.0-dev).
- A stop or the call's deadline right after a creation was made no
  longer takes the correct creation back: its read-back runs on a
  timeout of its own (ADR 0016, 0.54.0-dev).
- A change left running when the server stopped is listed as not
  confirmed at the next start, not as made (ADR 0016, 0.54.0-dev).
- A scene or script write whose token could not be obtained, or whose
  request never reached Home Assistant, is listed as not made, not as
  not confirmed (ADR 0016, 0.54.0-dev).

- A public address that cannot be listened on no longer lets the
  sidebar's listener accept first: every listener is opened before any
  is served, and a start that cannot open one has run no handler
  (ADR 0015, 0.53.0-dev).
- The kill switch stays engaged after its flag file was lost: it starts
  engaged when the flag exists or when the audit log's last
  `kill_switch` record says engaged, and writes the flag again; a start
  that cannot write it again stops. Deleting `/data/halted` by hand no
  longer releases it; it is released on the sidebar page (ADR 0014,
  0.52.0-dev).
- A listener that fails ends the server; before, the App hung with the
  audit log held until it was stopped (ADR 0014, 0.52.0-dev).
- A request that outlives the stop's grace has its connection closed,
  and the server waits one more grace for its handler before it releases
  the audit log's lock; a handler that outlives that is logged
  (ADR 0014, 0.52.0-dev).
- The page names the provisioning records ("Creation of own user") and
  their decision `bootstrap` as "first start"; it read "first rules"
  (0.50.0-dev).
- A start finds a user named `ha-airlock` without a login, as a start
  that stopped after creating the user leaves one, and stops, instead of
  creating a second administrator beside it (0.50.0-dev).
- An undo or a forget whose request has gone away is no longer answered
  and logged as a failed announcement: the page gets no sentence (status
  499), the App's log notes it as information, and the audit log holds
  what the gate did. When the audit log takes no more records after a
  failed write, an undo or a forget says so and asks for a restart
  (503, `error.audit.failed`), with the cause saying what became of
  this one; a tool call tells the client the same, and not to retry
  (0.49.2-dev).
- The audit list shows a chip for "each write once", which the
  overview's links set, so that filter can be removed alone; any other
  filter in the address that the list has no facet for gets a chip too
  (0.49.2-dev).
- A write or a sync of the audit log that fails no longer breaks the log
  for good. Before, the line could reach the file while the server did
  not count it, the next record repeated its number, and the server
  refused to start on the log. Now the log takes no more entries after
  such a failure until the server restarts: no write is made, every
  call's result is withheld, the server's log says so once, and the page
  shows the log as broken with the cause.
  At the restart, a write whose announcement did reach the file is
  closed as `outcome_unknown`. A line that was written only in part
  still stops the start; it is not cut off by the server (0.49.1-dev).
- The card of what ha-airlock wrote reads Home Assistant under one
  timeout for all its items, set by the gate itself rather than by the
  page: once Home Assistant has not answered in it, the items after are
  not asked and show as not decided, "home assistant did not answer in
  time; not read". A deletion Home Assistant was not asked about in time
  shows as not decided too instead of being left out (0.45.4-dev).
- The list of changes waits for Home Assistant once: whether a change can
  be undone and whether its object can be forgotten are one check per
  change under one timeout, and an object Home Assistant no longer holds
  is read once. An undo or a forget pressed while another is still
  running waits for one timeout at most and then answers that another is
  running, without asking Home Assistant; one whose request has ended
  is not made. A move of an entity is decided over one read of its registry
  entry (0.45.3-dev).
- A refusal by the rules no longer tells a client which areas exist: an
  area id Home Assistant does not hold, named by `area_update` or as the
  area `entity_update` moves an entity into, is decided by its id alone
  and refused under no rule as an area that exists is, recorded as
  `deny`. Where a rule would let the call go on it stops as `unresolved`.
  A registry read that fails while a move is placed is now `unresolved`
  before the rules, as every other read error (0.45.2-dev).
- A refusal by the rules no longer tells a client what Home Assistant
  holds about what it named: a group or another entity that acts on
  further entities, an entity of ha-airlock's own App, and a move of an
  entity into an area that cannot be placed (no registry entry, or an
  area Home Assistant does not hold) are refused under no rule as an
  entity that does not exist is, and recorded as `deny`. Where a rule
  would let the call go on they still stop it, as `forwards`, `own_app`
  and `unresolved` (0.45.1-dev).
- The list of changes waits once, not once per object, for a Home
  Assistant that does not answer when it checks which objects can be
  forgotten.
- An undo and a forget of one object no longer interleave: a forget
  waits until the undo has read and written the object.
- The list of changes offered an undo the server would refuse: a change
  whose object Home Assistant no longer held (measured on the owner's
  instance with 0.39.0-dev), one edited in Home Assistant since, or an
  older change of an object changed again. The list now checks the
  changes it shows by the undo's own reading, offers the undo only where
  the object is as the change left it, or where Home Assistant could not
  be read, and names why otherwise. A refused undo names its reason
  (gone, in use, not read) instead of reporting every failed reading as
  "changed since". An undo refused before it wrote is audited as
  `change_not_undone`, one whose write failed as `change_undo_failed`,
  no longer both as `change_undone` (0.39.1-dev).

- The card "What ha-airlock wrote that acts" found a scene, script or
  automation by the entity id its change recorded. Once that id belonged
  to another object, the card judged the wrong object: a change whose
  object the editor no longer held was listed as undecided (measured on the
  owner's instance with 0.36.0-dev), and an object whose entity the owner
  had renamed was decided on the entity that took its old id. The object
  is now found by its editor key, the entity's unique id in the entity
  registry: under its new id once renamed, left out when neither the
  editor nor an entity holds the key, undecided when the editor holds it
  but no entity does (0.37.0-dev).
- The card "What ha-airlock wrote that acts" showed an allowed item's
  entities as empty bullets: `api/v1/written` sent their fields as `ID`,
  `Name`, `Rules` and `Use`, the page reads `id`, `name`, `rules` and
  `use`. Measured on the owner's instance with 0.35.0-dev (0.35.1-dev).
- An entity a script or an automation both reads and acts on was refused
  at the first place that named it: a denied control of a helper an
  automation also triggers on was reported at `triggers[0].entity_id`,
  where it is only read (measured on the owner's instance with
  0.35.0-dev). An update that gave only the actions was then told the
  stored configuration was refused, because the place was not in what it
  gave. Each entity now has its place per use: a refusal for control
  names where it is acted on, one for read where it is read, and a read
  of the configuration withholds at the place it is read (0.36.0-dev).
- A configuration change Home Assistant accepted but could not confirm —
  a scene whose entity did not appear — was journalled as failed and
  could not be undone; one whose state could not be read back could not
  be undone because its key lived only in that state. The key is now
  recorded with the change before the write, a scene's states no longer
  carry it, and such a write is kept as made, shown as "written, but not
  confirmed" and undone by its key. Changes recorded by 0.32.0 are still
  undone by the key their states hold.
- The sidebar page said the rules did not decide tool calls yet, "the
  policy still does". They have decided every call since step 4; the
  page now says so.

- Every call the rules decide over entities was refused as `unresolved`
  on an instance where a device carries an identifier that is not a pair
  of strings, such as a number. Core types the identifier as a pair of
  strings but does not check it, so an integration's number reaches the
  device list as is. The registry is now read anyway, and such a part
  never matches the App's own slug.
- A form the sidebar page refuses — not from an administrator,
  unreadable, or from a page drawn before the last restart — is logged
  with its reason, and so is every request to the page that is not a
  read, with the answer it got, and every request from a peer that is
  not the Supervisor. Two presses of Undo had left no trace in the log.
- A new object whose control label Home Assistant did not keep is
  reported in the audit record: Home Assistant drops a label id it does
  not know and still answers success, and the gate now reads the answer.
- A notification that an action waits no longer stays in Home Assistant
  after ha-airlock was restarted: waiting requests do not outlive a
  restart, and the start takes the notification away.
- The pages were not readable in a dark colour scheme: they set dark text
  and no background. Every page now sets its own background and colours
  for the light and for the dark scheme.
- Undo compared a helper with the configuration that was asked for, not
  with the one Home Assistant stored. Where Home Assistant fills in a
  default or stores a number in another form, the two differ and the undo
  would have been refused. The journal now keeps the state read back
  after the write, and the list of changes shows it. Toggle helpers have
  no default and were not affected.
- `config_entries_list` without a domain crashed the server: the empty
  filter reached the WebSocket client as a typed nil, and adding the
  command's id to it panicked. The client now treats it as no fields.
- The helper tools' declarations did not match what they send: the undo
  of a creation reads and deletes the helper, and the undo of a deletion
  creates it again, but neither was declared; a creation declared a
  write of the new entity's labels that no code makes. The declarations
  now say exactly that, and a test holds every tool's code to its
  declaration, and every declaration to code that sends it.

### Changed

- Scripts and automations that call the services the control tools call
  are read whole (ADR 0027, 0.81.0-dev): the values of helpers, covers
  and valves, climate devices, fans and humidifiers, locks and alarm
  panels, and media players' switching, playing and volume, 47 services
  in all. Run, written, read and flagged on the page, each entity they
  act on is decided by the rules as for the tool itself: a script that
  sets a cover's position on entities the rules allow runs without an
  approval, and one that unlocks waits for the owner, who is shown the
  lock. A service's data may hold only the field its tool sends (a
  light keeps Home Assistant's light keys); anything else is no longer
  read, among it a light's `exclude`, which made a script act on fewer
  entities than the page listed, and any data on a switch. A lock's or
  an alarm panel's code in a running script is read and shown nowhere;
  ha-airlock never writes a script that holds one, nor shows one. A
  media player's source in a script is still not read.
- Go 1.27.5 (`go.mod`, the workflows and the Docker build image).
- The connection the gate hands a tool can read a text answer, for the
  Supervisor, host and App logs to come (ADR 0022, decision 11;
  0.71.0-dev). Only the four log paths of Core's Supervisor view are
  declarable, and only as such a read: `core`, `supervisor`, `host` and
  one App's by its slug; every other path below `/api/hassio/` stays
  refused. A tool may send the one query key it declares, with an
  integer within its declared bound, and nothing else. The answer must be
  `text/plain` and is read to 256 KiB, the rest cut and marked. An App's
  log is read only for an App the rules decided, never ha-airlock's own
  nor `self`. No tool uses it yet.
- ha-airlock reaches the Supervisor over the Unix socket the Supervisor
  mounts into the App's container (`SUPERVISOR_SOCKET`), sending no token
  there, and over TCP with `SUPERVISOR_TOKEN` only where no socket is
  named: the Supervisor deprecates an App's TCP API calls. The start logs
  the way taken (`way=socket` or `way=tcp`); without either the commands
  stop with a usage error (0.56.4-dev).
- The audit log's `outcome_unknown` is appended by the server when a
  write's answer is lost, not only at a start; the reason names the
  cause, such as "the server is stopping". `error:` now means Home
  Assistant refused the write or it was never sent. `audit verify` exits
  3 on a log with such a write. The page's warning says Home Assistant
  did not answer or the server stopped (ADR 0016, 0.54.0-dev).

- A tool call still running when a stop closes the connections is ended:
  its context ends with the cut, and its record — for a write, the
  outcome naming its intent — is written before the server returns. A
  call that ignores its context is logged and left as before; a write in
  it is closed as `outcome_unknown` at the next start. No new dependency
  (ADR 0015, 0.53.0-dev).
- Every file of the data directory — grants, journal of changes, rules,
  preferences, registry baseline, own credential and the kill switch's
  flag — is written to a temp file, synced, renamed into place, and its
  directory synced after the rename. Temp files a killed write left
  (one could hold the refresh token of ha-airlock's own user) are
  removed when the store is opened at start. The audit log's lock is the
  data directory's lock: nothing there is touched before it is taken.
  No new dependency (ADR 0014, 0.52.0-dev).
- `ha-airlock provision` beside a running server is refused, also when a
  credential is stored and it would have written nothing: the server
  holds the audit log (ADR 0013, 0.51.0-dev).

- Creating ha-airlock's own Home Assistant user is announced in the audit
  log before the user is created (ADR 0012): an intent `provisioning`
  with the parameters the user is created with, then its outcome, which
  says whether a user left by a failed start was removed. A refusal
  before anything is sent stays one record; an announcement the log
  refuses creates no user (0.50.0-dev).
- An administrator's undo and forget are announced to the audit log
  before they act (ADR 0012): an intent (`change_undone` or
  `change_forgotten`, the change as its arguments) before anything is
  sent to Home Assistant or marked in the journal, then the outcome that
  names it. One whose intent the log does not take does nothing and is
  one record, `change_not_undone` or `change_not_forgotten`. The
  journal's mark of an undo, a take-back or a forget names its intent
  (`intent`). The administrator's undo and the take-back share one path
  to Home Assistant. A forget no longer marks the journal for a request
  that has gone away.
- The server announces every write to the audit log before it makes it
  (ADR 0012): an action (R1), a change of configuration (R2) and the
  take-back of a creation Home Assistant gave a deleted entry back are
  each a record with `phase: "intent"` and the arguments, made before
  anything is sent or journalled, and an outcome that names it. A write
  whose intent the log does not take is not made, and an approval it used
  is used up. The take-back is a pair of its own inside the call's, as an
  undo (`change_undone` or `change_undo_failed`) by `ha-airlock` that
  names the change. A tool of R0, which is not announced, gets a
  connection that only reads: a write it declared is refused. A change
  in the journal names its intent (`intent`). The log refuses an intent
  whose fields beside the arguments exceed 1 MiB, so that every intent
  can be closed, and an outcome's `result` is cut at 64 KiB. Reads,
  refusals and waiting calls stay one record (0.47.0-dev).
- A new entity is noticed for control and configuration only, no longer
  for reading: under "read everything" every new entity was listed, and
  an integration that adds twenty entities raised twenty notices. A
  move, a label or an area moved to a floor is still noticed for reading
  (the owner's decision of 2026-12-02, 0.41.1-dev).
- The page's lists answer in one shape: `api/v1/audit` takes `after` and
  answers `items` and `next` (was `before`, `records`, `older`);
  `api/v1/changes` likewise (was `before`, `changes`, `older`);
  `api/v1/written` answers `items` and is paged; `api/v1/in-force`
  answers `items` (was `rows`). `make web` runs the page's tests with
  Node's own test runner, without a new dependency (0.38.0-dev).
- The page speaks the owner's words, not the developer's: the draft is
  "changes not applied", the class of a call its "type of access",
  "Rules in force" is "What an application may do", "What if" is "Test a
  call", the kill switch "Halted", a hash a "checksum", a flagged item
  "no longer allowed"; a rule is deleted with "Delete rule", which takes
  effect on "Apply". Effects, types of access, kinds of configuration and
  the audit log's events and decisions are shown in the page's language
  ("Erlauben / Nachfragen / Ablehnen"); the rules store `allow`, `ask`,
  `deny` unchanged. Presets are shown in the page's language by their id.
  A count has its singular ("1 Entität"). The undo's warning names the
  object by its kind and name, the header no longer shows the version and
  the rules' checksum (Settings does), and a request the page itself sent
  incomplete says to reload the page. The server's English texts of those
  keys changed with the page's (0.39.0-dev).
- The page looks like Home Assistant: its buttons, fields, switches,
  alerts, chips, tables, tabs and cards take the frontend's shapes and
  colour tokens, light and dark, copied at the frontend's commit
  `baa067c` and drawn on the browser's own elements, in one stylesheet
  instead of six. A view's main action is filled blue, an action that
  stops, removes or loosens is filled red, cancel has no fill. The main
  action's blue is one step darker than the frontend's so that its text
  is readable (6.4:1 instead of 3.3:1). Alerts carry the frontend's
  icons, four Material Design Icons copied as path strings
  (Pictogrammers Free License, Apache-2.0; `THIRD-PARTY-NOTICES.md`). No
  new dependency (0.40.0-dev).

- The journal of changes no longer cuts a change of a scene, a script or
  an automation that was made and not undone: what it wrote runs, or runs
  again once a newer change of its object is undone, and its flag must
  not disappear. The other changes go first; the journal holds 200 of
  them, and never drops the change it has just recorded.

- **Times on the page are local.** The audit log, the changes and the
  applications show times in the browser's time zone and in the page's
  language; the UTC time the log holds is shown when the pointer rests on
  it (step 6, slice 5-1).
- **The sidebar opens the page directly.** The page that is drawn by a
  script of the binary (`web/`) is now served at the address Ingress
  opens; its files stay under `app/`, and the old address `app` answers
  404. The server-rendered page that showed counts and linked to it is
  removed (`internal/oauth/consent.go`), and with it the last answer on
  the Ingress listener whose policy allowed inline style: no answer there
  carries `'unsafe-inline'`. The page's policy now sends no form anywhere
  (`form-action 'none'`, before `'self'`): its forms are read by its
  script, never submitted. A notice about a policy file of an earlier
  version is now in `GET api/v1/status` (`notices`, never null) and shown
  as an alert in the page's first card (step 6, slice 4-6).
- **New dependencies of the sidebar page** (`web/`, exact versions,
  installed with `--ignore-scripts`): Lit 3.3.3 (BSD-3-Clause), the
  page's only runtime dependency and bundled into the binary, its notice
  in the new `THIRD-PARTY-NOTICES.md`; esbuild 0.28.2 (MIT) and
  TypeScript 7.0.2 (Apache-2.0), which build and check the page and do
  not reach the binary. Node is pinned to 24.22.3 in `web/.nvmrc`. A new
  CI job `web` and `make web-check` (part of `make ci`) fail when the
  committed bundle is not what `web/` builds; a repository guard fails on
  a package outside the allow-list.
- **A list without a rule allowing read is refused** (ADR 0007).
  `entities_list`, `states_get`, the helper lists, `area_list`,
  `floor_list` and `label_list` are refused, with the decision `deny` and
  nothing read from Home Assistant, when no enabled rule that applies to
  the client allows `read`. Before, such a call returned an empty list
  recorded as `filtered`. With such a rule a list is filtered as before;
  beside a rule that denies everything it comes back empty.
- **Lists hold only what the owner's rules allow** (ADR 0007, step 5).
  `entities_list`, `states_get`, the helper lists, `area_list`,
  `floor_list` and `label_list` run, and the gate leaves out every item
  the rules do not allow the client to read, decided over the registries
  as they are at that call. `states_get` lists a denied entity under
  `missing`. The limit of `entities_list` is applied after the filter.
  `logbook_events`, and a helper without a registered entity, still need
  a rule that allows reading everything and no rule that denies a read.
  The audit record counts what was left out (`omitted`, decision
  `filtered`), never which. A result outside the shape its tool declares
  is withheld. The descriptions of the lists say so.
- **The owner's rules decide every tool call** (ADR 0007, step 4). The
  gate reads from Home Assistant's registries, at each decision, what a
  rule selects on — the entity, its device and the devices above it by
  `parent_device_id`, composite devices, its area and floor, the labels of
  entity, device and area — and takes the strictest effect: `deny` over
  `ask` over `allow`, no match denies. `ask` is the approval of ADR 0005
  and 0006; a call repeated after its approval is decided afresh. A move
  of an entity to another area, or of an area to another floor, is decided
  where it is and where it would be. Lists run only where a rule allows
  the class for all and no rule denies it, until reads are filtered. The
  audit record names the effect and the rules that set it. See
  `docs/rules.md`.
- **The policy file is no longer read**, and not carried over; the
  release by the label `airlock` and the labelling of what ha-airlock
  created are gone. A `policy.json` left in the configuration folder or
  the data directory no longer stops the start: the page and the log say
  it is not read. The call limits are fixed at 60 and 30 calls per minute.
  After the update, control and configuration are off until the owner
  writes rules for them.
- **ha-airlock's own App is controlled and configured by no call**,
  whatever a rule says: its entities lie on the device Home Assistant
  registers with the App's slug, which ha-airlock asks the Supervisor for
  (`/addons/self/info`). Until this version a client could switch off the
  switch that stops the App. Without the slug nothing is controlled or
  configured.
- **A label a rule names is changed by no tool**, and no label is created
  while one is missing; this replaces the protection of the control label.
- **Groups are not controlled**: an entity of the integrations `group`,
  `switch_as_x` or `template`, or one whose state lists members, would act
  on entities no rule was asked about, the App's own switch among them.
  Deciding the members as well comes with a later step.

- **`github.com/gorilla/websocket` v1.5.3 → v1.5.4-0.20240701034025-d67f41855da4**
  (BSD-2-Clause), for GO-2026-6278: the mask key of a client's frames came
  from a weak random source, and ha-airlock is a WebSocket client of Core.
  No tagged release carries the fix; the version is the commit govulncheck
  names. The fix takes `golang.org/x/net` (BSD-3-Clause) in as an indirect
  dependency, at v0.63.0 rather than the v0.26.0 it asks for, which carries
  known vulnerabilities; `golang.org/x/sys` v0.41.0 → v0.50.0 with it.
- **The policy file moved.** ha-airlock reads `policy.json` from the App's
  own configuration folder, which the owner can reach with a file editor
  and which is in backups, instead of the App's private data directory,
  which the owner cannot reach. The folder is mounted read-only. A
  `policy.json` left in the data directory stops the server from starting,
  with a message that says so.
- The minimum Go version is 1.27.4, which fixes GO-2026-6859 in `net/http`.
- New dependency: `github.com/gorilla/websocket` v1.5.3 (BSD-2-Clause, no
  dependencies of its own), for Core's WebSocket API. The first module
  besides the standard library.
- The App's container runs as root, because the Supervisor creates the
  App's data directory as root.
- Dependencies are vendored: `vendor/` holds the third-party code the
  build uses, `make lint` fails when it differs from `go.mod`, and the
  image build fetches nothing.
- New dependency: `github.com/modelcontextprotocol/go-sdk` v1.8.0 with
  seven transitive modules (`google/jsonschema-go`, `segmentio/asm`,
  `segmentio/encoding`, `yosida95/uritemplate`, `golang.org/x/oauth2`,
  `x/sync`, `x/sys`, `x/time`), all MIT or BSD-3-Clause. `vendor/` grows to
  about 64,000 lines of Go.
- The App is a service now: it starts with Home Assistant, has a page in
  the sidebar and declares port 8443, unpublished by default.
- The App's version is 0.1.0-dev, so that an installed App takes over the
  new configuration (sidebar page, port, options) as an update.

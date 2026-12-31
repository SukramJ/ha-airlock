# Changelog

Changes to the **ha-airlock** App. The App's version is the project's
release; the project's
[CHANGELOG.md](https://github.com/SukramJ/ha-airlock/blob/main/CHANGELOG.md)
has the details.

## 0.119.0

**Please read before you update:**

- **If you changed the public address since you approved an application**, approve
  the application again. Access is given for one address from now on.
- **Coordinates are hidden from every application**, a local one too. More
  passwords, keys and tokens are recognised and hidden.

What else changes:

- **Halting tool calls or revoking an application** also takes back calls that
  wait and approvals not yet used.
- **A scene with a lock, a cover or an alarm panel** shows you the state it sets.
  If the scene changes, you are asked again. The same holds for what a script or
  an automation calls.
- **Your edits are safe**: ha-airlock writes nothing over a change you made in the
  meantime.
- **New helpers**: the approval names the entity id and what refers to it already.
- **An error while an action runs** is recorded as "outcome not known": check in
  Home Assistant what was done.
- **Room for the audit log**: the page tells you when it takes more than 1 GiB or
  the disk is nearly full.
- **Removing the App**: the documentation says what stays.

## 0.118.1

- **A rule for a group is enough again.** If you allow a Hue room, a ZHA group,
  an MQTT group or a group made in Home Assistant, it is switched with all its
  devices. You need no rule for each lamp, as version 0.118.0 asked for.
- **What you deny stays denied.** A device in the group that a rule denies, or
  that the group's rule names under its exceptions, stops the whole group. One you
  want to be asked about makes it wait, and so does a lock or a garage door.
- A device without a rule of its own is switched with an allowed group, also when
  it is added to the group later. If it must never be switched, deny it.

## 0.118.0

**Please read before you update:** two things may ask for a change of your
rules.

- **A group needs a rule for every member** (no longer so since 0.118.1). A Hue room or zone, a ZHA group and
  an MQTT group are switched only where your rules allow the group and each lamp
  in it. If a room is refused after the update, add its lamps to the rule. A
  group with a lock or a garage door is treated as strictly as that member.
- **Check rules with more than one kind of condition.** The form said that any
  condition is enough; in fact all kinds given must apply. A "Deny" over an area
  and a domain covers only that domain in that area. The form now says so. No
  rule changes its meaning.
- **Groups made in Home Assistant can be switched**, where your rules allow every
  member. The view of what a change opened lists them once.
- **Stopping, ending an application's access and changing a rule** also stop a
  call that is under way, as long as it has written nothing.
- **Buttons wait for a second** after a list changed, so that a press counts only
  for the call you read. Hidden characters in names and texts are shown.
- **Undoing the deletion of a helper** gives back its entity id, labels and area.
- **After a full disk** the App starts again once there is space.
- **Reading configuration files** hides passwords and tokens in every way YAML can
  write them, and the value of `initial`.
- An application may send one message of at most 1 MiB per request. If one can no
  longer connect after the update, please report it.

## 0.117.0

- **A work session: approve once, for a time.** In the view **Approvals** you
  choose an application, what it may do and for how long (30 minutes, at most
  two hours). It then makes those changes without asking you each time: helpers,
  areas, labels, names, dashboards, scenes, scripts, automations, and if you tick
  it one backup, starting and stopping the Apps you name, and switching what your
  rules ask about. Your rules still decide every call, and one press ends it.
  Afterwards you see everything it did and can undo the changes, one or all.
  Locks, alarm panels, updates, a restart of Home Assistant, messages and
  running scenes, scripts or automations still wait for you.
- **What you approve runs at once.** You no longer have to tell the assistant to
  try again if you approve within 45 seconds.

## 0.116.0

- **An assistant can write scripts and automations that send you a
  notification**, with a fixed title and text. You approve each one and see
  the recipients and the whole text before you do. Only recipients your rules
  let the assistant control are accepted; groups of recipients and templates
  are not. The assistant cannot send a message directly.
- **A script or an automation of yours that sends such a message** no longer
  waits for you when an assistant runs it, where your rules allow everything
  in it, recipients included. A rule that asks for `control` over the domain
  `notify` keeps the question; for the remote profile it must name that
  profile.
- **Letters such as ü are shown as letters** in the changes you approve.
- **The App has an icon and a logo.**

## 0.115.0

- **The App's log shows the requests that reach the public port**, with
  method, path and status. A client that cannot connect can now be told apart
  from one that is refused; the documentation page on connecting a client says
  how to read the lines.

## 0.114.2

- **The list of integrations no longer gives an assistant the values Home
  Assistant filled into an error message**, such as a host or an account's
  name. Where such a value cannot be told apart in the message, the whole
  message is replaced; the error's key stays.

## 0.114.1

- **A start no longer deletes audit log files a backup may still be copying.**
  If a backup got in the way of a removal, the files stay until a start with
  no backup under way; until then the page refuses a shorter removal and says
  why.
- A second ha-airlock process can no longer take over the audit log while the
  running one goes on in a new file.

## 0.114.0

- **The audit log is kept in files of 16 MiB**, so that starting, the page
  and a backup no longer get slower as it grows. The page lists the files,
  and an administrator can remove the oldest; who did it is recorded, and the
  rules, a halt and ended approvals stay in force.
- **Going back to an earlier version** no longer works once a file has been
  closed: that version says that a newer one wrote the log, and does not
  start. Restore the backup made before the update instead.
- An audit log that was moved aside or removed is noticed: the page says so,
  and every application has to be approved again.

## 0.113.0

- **After a restore of the App, approve your applications again.** An
  application you had revoked after the backup would otherwise be back.
  The page says so until you acknowledge it; the rules, the audit log and
  the halt are then the backup's. An update from a version before 0.112.0
  asks for the same, once.
- **An application that keeps calling after its limit loses its access**
  and has to be approved again.
- What a text helper held in password mode no longer reaches a client
  through the logbook, the history or a scene. A text's history starts
  anew with this version.
- A switch that stands behind a lock, a garage door or a gate ("Change
  device type of a switch") asks for approval as the lock does, and a
  remote client cannot switch it.
- A scene whose state names other entities than its configuration asks for
  approval, and a remote client cannot activate it.
- The list of integrations holds only what ha-airlock knows; a remote
  client is given no titles.

## 0.112.3

- The rule editor's list of external statistics works on a Home Assistant
  without the recorder: it offers none, instead of an error.
- A dashboard configuration refused as a whole says so readably
  (`config: …`).

## 0.112.2

- A dashboard defined in YAML stays closed to clients when Home Assistant
  lists it as an ordinary one. That happened after an administrator
  changed a stored dashboard hidden behind a YAML dashboard of the same
  URL path, and a client could then read what the YAML file holds, a
  value from `secrets.yaml` included.

## 0.112.1

- A Home Assistant update no longer cuts the history of entities whose
  description Home Assistant renews when it starts: the App connects
  again within a second of Home Assistant answering, instead of up to
  fifteen seconds later.

## 0.112.0

- The App keeps running while a backup copies its data. Before the copy
  it writes a snapshot of its data at one instant; an App restored from
  the backup starts from that instant and keeps what it wrote during the
  copy in a folder `set-aside-after-<n>`. Calls in flight and approvals
  waiting on the page are no longer lost to a backup.

## 0.111.0

- The App is stopped while a backup copies its data and started again
  after it, for the seconds the copy takes. Calls in flight end and an
  approval waiting on the page is gone. A backup taken while the App
  wrote could otherwise hold half a line of the audit log, and an App
  restored from it would not start.
- A read refused before an entity's history begins names its command
  once.

## 0.110.0

- Statistics that an integration imports without an entity, such as a
  utility's consumption or an energy price, can be read where a rule
  selects them: by everything, by the integration that imported them,
  or by naming the statistic's id in the rule's new list `statistics`.
  A rule over an integration now decides its imported statistics too.
  A rule set that uses `statistics` is not read by an earlier version;
  take the list out before going back.
- A statistic can be summarised over a period (maximum, mean, minimum,
  change), and the sensors' statistics checked for what Home Assistant
  finds wrong with them.
- The rule editor offers the integrations that import statistics.

## 0.109.0

- An entity deleted and created again while the App was stopped, or not
  connected to Home Assistant's events, no longer hands out its
  predecessor's history or statistics, for every client. An entity
  edited while the App was stopped is treated the same way; the audit
  log counts how many, never which.
- A history read whose start finds no state, as for such an entity,
  now looks up to 7 days back and returns the last state before the
  start, with its own time.

## 0.108.0

- When a user `ha-airlock` that the App has no credential for stops its
  start, for example after the App was uninstalled and installed again,
  a notification in Home Assistant now names that user and says what to
  do: delete it, or restore the App's backup. The App still never
  deletes or takes over that user.

## 0.107.0

- A rule can name several clients or both profiles at once, so one
  rule serves, say, the local and the remote Claude. A remote client is
  still opened to only by a rule that names it or the profile `remote`.
  A rule set holding such a list is not read by an older version.

## 0.106.0

- Add the repository itself, `https://github.com/SukramJ/ha-airlock`:
  the App now lives in `addon/` and pulls its released image. An App
  installed from `#release` is another App; install this one in its
  place.
- The server is the same as 0.105.1's; `DOCS.md` now states that the
  App's own user is in Core's administrators' group.

## 0.105.1

- The release channel is written: 0.105.0 published its images but no
  channel. The same App as 0.105.0.

## 0.105.0

- The first release. The audit log's format only grows from here on
  (ADR 0037); the process runs under an AppArmor allow-list that the
  sidebar page shows (ADR 0038); one attested image per architecture.

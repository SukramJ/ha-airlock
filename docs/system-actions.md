# Letting an application start a backup, restart Home Assistant, start and stop an App or install an update

ha-airlock can start a backup of Home Assistant, restart Home
Assistant Core, start, stop or restart an App, and install an App's or
Core's update for an application you approved. These are system actions
(tier R3, ADR 0018): they act on Home Assistant as a whole, not on one
entity or one object of configuration, and they cannot be undone. Each
call waits for your approval on the page, whatever your rules say.

| Tool | Class | What it does |
| --- | --- | --- |
| `backup_create` | `system:backup` | Starts a backup with the settings stored in Home Assistant's backup settings: locations, contents, name and encryption. It takes no arguments. A backup that includes ha-airlock leaves it running: the App's hook writes a snapshot of its data folder at one instant first, and a restore starts from that instant (ADR 0047). |
| `core_restart` | `system:restart` | Restarts Home Assistant Core. It takes no arguments. |
| `app_start`, `app_stop`, `app_restart` | `system:app` | Starts, stops or restarts one App, named by its slug as `app_list` gives it (ADR 0019). |
| `update_install` | `system:update` | Installs the latest version of one App or of Home Assistant Core, named by its update entity as `update_list` gives it, with a backup first (ADR 0019). |
| `backup_list` | `diagnose` | Lists the backups and whether one is being made. A read, not a system action. |

`docs/tools.md` describes every tool as the application sees it.

## Open a system action with a rule

No rule opens a system action until you write one. A rule over a class
`system:<kind>` takes the effect `ask` or `deny`, never `allow`, and is
about the whole system: its subject is `all`, with no exception. For
example, to let every application of the `local` profile ask for a
backup:

```json
{
  "id": "backups",
  "name": "Backups after my approval",
  "enabled": true,
  "clients": { "profile": "local" },
  "subject": { "all": true },
  "except": {},
  "classes": ["system:backup"],
  "effect": "ask"
}
```

On the page, the rule editor offers the classes as "Start a backup",
"Restart Home Assistant Core", "Start, stop or restart an App" and "Install an App's or Core's update". It marks a rule over one of them whose
subject is not "everything" or that leaves something out; the check
refuses such a rule. As everywhere in the rules, the strictest effect
wins: a rule that denies `system:restart` beside one that asks denies it.

## What is refused before the rules

- **An application of the remote profile** is refused every system
  action, whatever a rule says; the audit log records the decision
  `remote_profile`. Only an application approved with the profile `local`
  can ask for one.
- **What no tool does.** No tool restores a backup, deletes one, reads or
  downloads its content, or reads or changes the backup settings, which
  hold the encryption key. No tool stops Home Assistant or restarts it
  into safe mode, and no tool reaches the Supervisor's API. These are on
  the Never list (`CONCEPT.md` §4): no rule opens them. No tool changes
  an App's configuration, writes to an App's input, or installs or
  removes an App.
- **ha-airlock's own App** is never started, stopped or restarted,
  named by its slug or as `self`, whatever a rule says; the audit log
  records `own_app`. While ha-airlock does not know its own slug, it acts
  on no App (`own_app_unknown`). A slug that names no App Home Assistant
  holds is refused as well (`unresolved`).
- **Updates other than an App's or Core's.** `update_install` refuses
  the Supervisor's update, the operating system's, and every other
  integration's update entity (HACS, device firmware), whatever a rule
  says: the Supervisor replaces itself under the call, and an update of
  the operating system takes effect only at the next reboot of the host.
  ha-airlock's own App is not updated (`own_app`). An entity whose state
  is not "on" has no update available and is refused: Home Assistant
  itself would install a "latest" version that is older than the
  installed one. No version can be chosen: the Supervisor installs the
  latest it knows, which can be newer than the one Home Assistant last
  read and the approval names.

## Approving a system action

A waiting system action is shown on the page under the approvals, with a
sentence ha-airlock wrote, not the application:

- for a backup, that it uses the settings stored in Home Assistant, that
  under their retention it may remove older automatic backups, and that
  it is reported when it starts, not when it finishes;
- for a restart, that every automation stops and ha-airlock cannot reach
  Home Assistant until Core is back, and that its outcome is recorded as
  unknown;
- for an App, its slug, and beside it the name Home Assistant shows for
  the App's device; for a stop or a restart, that what the App serves is
  gone until it is back. Below the sentence the App is listed as an App,
  by slug and name, with no state line: an App is not an entity, and its
  running sensor is off unless you enabled it, so `app_list` is where
  to read whether it runs;
- for an update, the App's slug or Core, the installed and the latest
  version, and that Home Assistant makes a backup first: for an App, of
  the App alone, after which it deletes the App's older update backups
  beyond the number it keeps (one, unless you changed it); for Core, with
  the backup settings stored in Home Assistant where they are set, whose
  retention may remove older automatic backups, else a backup of Core
  and its database without a password. For Core it says that
  every automation stops until Core is back and that the outcome is
  recorded as unknown.

The approval of an update is bound to what ha-airlock read of the
entity: when a newer version is published while the call waits, the
call is asked for again with the new version.

The page marks the call as a system action that cannot be undone. The
approval is for exactly this call, once, as every approval is
(`docs/approving-actions.md`).

## What follows

A system action is not a change of configuration: it is not kept in the
changes, and the page has no undo for it. The audit log records it twice,
as for every write (ADR 0012): announced before it is sent, then with its
outcome.

- **A backup** returns when it has started, with its job id. Home
  Assistant refuses it while another backup is being made and when no
  backup location is set; its answer does not say that nothing was
  started, so the audit log records `outcome_unknown` with the error.
  `backup_list` shows when it is done.
- **A restart** gives no answer once it runs: the call ends with the
  outcome unknown (ADR 0016), and the audit log records
  `outcome_unknown`. Home Assistant checks its configuration first and
  refuses the restart, with an error, when the configuration is not
  valid; its answer does not say that nothing ran, so the audit log
  records that as `outcome_unknown` too, with the error. ha-airlock itself is not restarted; its next call after Core is
  back connects anew.
- **An App action** returns once the Supervisor has done it. Where Home
  Assistant refuses it, the application is told Home Assistant's error
  code, not its message: the Supervisor's refusal of a start can quote
  the App's options, a password among them. The Supervisor's log says
  why.
- **An App's update** returns once the backup is made and the update
  installed; measured on a test instance at about 15 seconds. One that
  takes longer than the tool's 30 seconds ends with the outcome unknown;
  Home Assistant carries it on all the same, and `update_list` shows
  what is installed. Where Home Assistant refuses it, the application is
  told the error code, not the message.
- **An update of Core** gives no answer: Core stops for it and closes
  ha-airlock's connection, so the call ends with the outcome unknown
  (`outcome_unknown`), as a restart does. `update_list` shows the
  version once Core is back.

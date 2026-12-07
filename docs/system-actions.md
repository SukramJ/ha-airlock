# Letting an application start a backup, restart Home Assistant or start and stop an App

ha-airlock can start a backup of Home Assistant, restart Home
Assistant Core, and start, stop or restart an App for an application you
approved. These are system actions
(tier R3, ADR 0018): they act on Home Assistant as a whole, not on one
entity or one object of configuration, and they cannot be undone. Each
call waits for your approval on the page, whatever your rules say.

| Tool | Class | What it does |
| --- | --- | --- |
| `backup_create` | `system:backup` | Starts a backup with the settings stored in Home Assistant's backup settings: locations, contents, name and encryption. It takes no arguments. |
| `core_restart` | `system:restart` | Restarts Home Assistant Core. It takes no arguments. |
| `app_start`, `app_stop`, `app_restart` | `system:app` | Starts, stops or restarts one App, named by its slug as `app_list` gives it (ADR 0019). |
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
"Restart Home Assistant Core" and "Start, stop or restart an App". It marks a rule over one of them whose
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
  gone until it is back.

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
  backup location is set. `backup_list` shows when it is done.
- **A restart** gives no answer once it runs: the call ends with the
  outcome unknown (ADR 0016), and the audit log records
  `outcome_unknown`. Home Assistant checks its configuration first and
  refuses the restart, with an error, when the configuration is not
  valid. ha-airlock itself is not restarted; its next call after Core is
  back connects anew.
- **An App action** returns once the Supervisor has done it. Where Home
  Assistant refuses it, the application is told Home Assistant's error
  code, not its message: the Supervisor's refusal of a start can quote
  the App's options, a password among them. The Supervisor's log says
  why.

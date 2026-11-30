# Letting an application switch something

ha-airlock can turn lights, switches and toggle helpers on and off for an
application you approved. Nothing is switched until one of your rules
(`docs/rules.md`) allows the class `control` for the entity; with the
effect `ask`, you approve every single call.

## Open entities with a rule

A rule names the entities by Home Assistant's own means: a label, an area,
a floor, a device, a domain, the entities themselves. For example, to let
the `local` profile switch everything that carries the label `airlock`,
each time after your approval, add to the rules on the page:

```json
{
  "id": "control-airlock",
  "name": "Switch what carries the label airlock",
  "enabled": true,
  "clients": { "profile": "local" },
  "subject": { "labels": ["airlock"] },
  "except": {},
  "classes": ["control"],
  "effect": "ask"
}
```

A rule stores ids: the label's id, not its name. A label counts on the
entity, on its device and on its area. An entity no rule selects cannot be
switched. The application is told that the rules do not allow the call;
it is not told whether the entity exists.

ha-airlock's own App, the switch that stops it included, is never
switched, whatever a rule says.

## Approve a call

When an application asks to switch an entity a rule opens with `ask`,
the call does not run. The application is told to ask you, and to repeat the call after you
approved.

Open ha-airlock in Home Assistant. The first page counts the waiting
calls and links to the new page ("New page (preview)" while the form page
is still the sidebar's first page). Its card **Waiting for your approval**
shows one box per call, oldest first:

- the action in one line, for example "Turn on light.desk" — written by
  ha-airlock from the call, not by the application;
- the entity's id and the name Home Assistant shows for it;
- the state the entity is in when the list is read, or "not known" if
  Home Assistant did not say; the card reads the list again every ten
  seconds and after each decision;
- the application that asks, the tool and the arguments it sent, and
  how long the call has waited.

The card reads the list from `api/v1/approvals`; **Approve** and **Deny**
send the call's id and the decision to `api/v1/approvals/decide`. A call
that no longer waits (decided already, or expired) is answered with an
error, and nothing is decided.

**Approve** lets exactly this call run once, when the application repeats
it within two minutes. **Deny** refuses it. A call you do not decide
within five minutes expires.

While a call is waiting, Home Assistant shows a notification from
ha-airlock. It only says that something waits: you approve in the
ha-airlock page, never in the notification. It disappears when nothing
waits any more.

What can be switched: entities of the domains `light`, `switch` and
`input_boolean`, with `turn_on` and `turn_off`. There is no tool for
locks, alarm panels or covers. The full list is in `docs/tools.md`.

## Without asking each time

A rule with the effect `allow` lets the application switch what it
selects without asking. A rule with `deny` keeps an entity dark even where
another rule allows it: the strictest effect wins.

## What is recorded

Every call, waiting, refused or run, is in the audit log, and so is every
approval, denial and expiry, with the Home Assistant user who decided.
The kill switch on the same page stops approved calls as well.

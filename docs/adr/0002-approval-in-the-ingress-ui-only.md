# ADR 0002 — Approval is given in the Ingress UI only

Status: accepted, 2026-11-12 (owner decision).

## Context

`CONCEPT.md` §5 allowed the owner to confirm a parked action "in the Ingress
UI or by push notification". Read at Core `3f8160ce7ff`:

- Core does not define the event an actionable notification raises. The
  companion app sends it through the generic `fire_event` webhook, which
  fires any event type with any data
  (`homeassistant/components/mobile_app/webhook.py:304-321`).
- The event's context is the user who registered the device
  (`homeassistant/components/mobile_app/helpers.py:128-130`).

So an approval read from that event would be authenticated by a device
registration alone: any registered companion app could fire it, with
content of its choosing. The text of the action would also travel through
the push service.

For an Ingress request the Supervisor sets the user id itself
(`supervisor/api/ingress.py:400-418`, Supervisor `98a2322`).

## Decision

An approval is given in the Ingress UI and nowhere else. A push
notification only announces that an approval is waiting and links to the
UI. It carries no action button, and it does not carry the action's text
or arguments.

## Consequences

- The approval path contains no event that a third party can raise.
- The approver is the Home Assistant user the Supervisor names, not a
  device.
- Confirming costs the owner one tap more than a notification button would.
- ha-airlock does not need to subscribe to notification events at all.

## What the page knows the Supervisor by

*Added 2026-12-31.* The listener of the page accepts requests from the
Supervisor's address only and believes the user headers of what comes from
there. The Supervisor's own source says that an App keeps a capability which
"allows ARP and MAC spoofing on the shared internal network", dropped only
under a feature flag that is off (`supervisor/docker/app.py:413-415`,
Supervisor `2a4af0b`). Whether an App can take the Supervisor's address
towards another in practice was not measured.

The owner decided on a second proof beside the address, the App's own
Ingress path, provided that no other App can read it. The source says that
others can, so it was not built:

- Core sets `X-Ingress-Path` on every request
  (`homeassistant/components/hassio/ingress.py:269-272`, Core `54d338d0c8d`)
  and the Supervisor passes it on (`supervisor/api/ingress.py`,
  `_init_header`): it reaches the App unchanged.
- The App can read its own as `ingress_entry` of `/addons/self/info`
  (`supervisor/api/apps.py:302`; `supervisor/api/middleware/security.py`,
  `api_bypass`).
- So can every other App that asks for the Supervisor's API: with
  `hassio_api: true` and the default role, which needs no approval, any
  App's `/addons/<slug>/info` is open (`security.py:124-128`), and of what it
  returns only `options` is kept from another App (`apps.py:232-241`, `:257`),
  not `ingress_entry`.
- It stays the same over restarts and updates, is new after a reinstall,
  and a restore brings the backup's (`supervisor/apps/data.py:41-73`,
  `supervisor/apps/validate.py:640`).

What stays: another App on the same network that takes the Supervisor's
address, or that reads the traffic between the Supervisor, Core and
ha-airlock, is not kept out by ha-airlock. A proof of its own needs
something the Supervisor gives to one App alone.

## Better than others, better than before, the right cut

**Better than the comparison targets?** Home Assistant's own confirmable-
notification blueprint trusts the event; that is adequate for an automation
the owner wrote, not for an approval that stands between a manipulated model
and a door lock.

**Better than before?** The concept offered two approval channels of
unequal strength; the weaker one is now a notice.

**Is the cut right?** Yes. Notification is delivery, approval is
authorisation; they no longer share a channel.

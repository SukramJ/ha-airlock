# ADR 0010 — Covers and valves are opened, closed, stopped and set to a position; gas valves join the lock minimum

Status: accepted, 2026-12-04. The second kind of control tool in the form
ADR 0009 sets (*What every kind's record states*), step 8 of ADR 0007's
*Order of building* (0.44.0-dev). It amends ADR 0007's minimum for locks
(`docs/adr/0007-…:201-210`) by gas valves, the owner's decision of
2026-12-04 (recommended). The reference facts were read by Fable at
these commits:

- Core `640ddbbc619`; paths without a prefix are relative to
  `homeassistant/`;
- probatio 0.13.0, the validator library Core pins (`pyproject.toml:85`,
  `requirements.txt:42`), read from a copy of that version, not from
  Core's environment;
- this repository `40eb56f`.

## Context

A cover (a blind, a shutter, a garage door) and a valve (water, gas) are
the first kind of entity whose control tool moves something in the
house. Three things are new against ADR 0009.

- **The lock minimum meets a tool.** ADR 0007 raises `allow` to `ask` for
  covers of class garage, door and gate (`internal/rules/rules.go`,
  `Guarded`) and asked that every control tool that reaches them be
  tested against it (`docs/adr/0007-…:208-210`). Until now no tool did.
- **A value Core changes before it checks it.** The position of both is
  `All(Coerce(int), Percentage())` (`components/cover/services.py:35-45`,
  `components/valve/services.py:34-43`); `Coerce` returns `int(value)`
  (probatio `validators/coerce.py:80`), so `40.5` is set as `40`, and
  `Percentage` returns the value unchanged (`validators/comparison.py:383-386`).
- **Valves carry a class that is a hazard.** Core knows two valve classes,
  `water` and `gas` (`components/valve/const.py:28-33`). An open gas valve
  is a danger the owner does not see on the page.

## Decision

1. **Services and fields.**

   | Tool | Field | Core |
   | --- | --- | --- |
   | `cover_open_cover`, `cover_close_cover` | — | `components/cover/services.py:21-33` |
   | `cover_stop_cover` | — | `components/cover/services.py:47-49` |
   | `cover_set_cover_position` | `position`, a percentage | `components/cover/services.py:35-45` |
   | `valve_open_valve`, `valve_close_valve`, `valve_stop_valve` | — | `components/valve/services.py:20-32`, `:45-47` |
   | `valve_set_valve_position` | `position`, a percentage | `components/valve/services.py:34-43` |

   **A percentage** is a new kind of value: a whole number from 0 to 100,
   written with digits only — no sign, no point, no leading zero. Since
   Core coerces the position to an integer, a decimal would be shown as
   one value and set as another; the tool refuses it. It is sent with the
   client's digits and shown with the sign as the language writes it.
   A cover or a valve that cannot be set to a position, or opened, is
   Core's to refuse: `ServiceNotSupported` for an entity named in the
   call (`helpers/service.py:780-789`), a `ServiceValidationError`
   (`exceptions.py:442-458`), which the client reads as the code
   `service_validation_error` (measured below), as ADR 0009 has it.

2. **Refused.**
   - `speed` of `open_cover`, `close_cover` and `set_cover_position`: the
     schema takes any string (`components/cover/services.py:21-45`), and a
     speed the entity does not list is dropped without an error
     (`components/cover/entity.py:314-319`). It is not a value the
     owner could be shown as what will happen.
   - `toggle` of both (`components/cover/services.py:51-56`,
     `components/valve/services.py:49-54`): the sentence could not say whether
     it opens or closes.
   - The tilt services (`components/cover/services.py:58-95`): not refused
     for security; left out to keep the cut small, addable on this record
     without a new decision.

3. **Forwarding.** Fable's sweep of the 93 `cover.py` and 20 `valve.py`
   platforms found three integrations whose cover or valve acts on other
   entities: `group` (a valve group forwards open, close, position and
   stop, `group/valve.py:101`, `:155-224`; a cover group likewise,
   `group/cover.py`, not re-read), `switch_as_x` (a switch shown as a
   cover or a valve, `switch_as_x/cover.py:46-71`,
   `switch_as_x/valve.py:46-72`) and `template` (a cover that runs the
   owner's actions, `template/cover.py:440-493`). All three are in the
   gate's forwarding list already (`internal/resolve/resolve.go`,
   `forwardingIntegrations`); no entry is added. The sweep is a grep: it
   does not find forwarding through a library, MQTT, a shell command or a
   custom integration. The list decides an entity by the integration of
   its registry entry: an entity without one is judged by whether its
   state lists members (`internal/resolve/resolve.go`, `Forwards`), so a
   template cover written in YAML without a `unique_id` is not stopped as
   forwarding. That limit is older than this record (it holds for
   template lights and switches alike) and is not closed by it.

4. **The lock minimum reaches this kind, and gas valves join it.** A cover
   of class `garage`, `door` or `gate` and, new with this record, a valve
   of class `gas` are raised from `allow` to `ask` for `control` and are
   never named by configuration that acts (ADR 0008). Water valves are
   not: they are mostly irrigation, and `ask` for them is a rule the
   owner can set. The class is the one Core shows: the owner's choice in
   the registry, else the integration's
   (`helpers/entity.py:1178-1182`), the same order the resolver reads; an
   entity without a registry entry is read from its state. Two limits
   follow and are the owner's to know: an owner who sets a garage door's
   class to `shutter` lowers the minimum for it, and a cover or a valve
   without a class — a `switch_as_x` one, Core's demo valves — is decided
   by the rules alone.

5. **The sentences.** "Open cover.x" / "cover.x öffnen", "Close cover.x" /
   "cover.x schließen", "Stop cover.x" / "cover.x anhalten", the same for
   a valve, and "Set cover.x to 40% open" / "cover.x auf 40 % offen
   stellen". The position says how far it is open, as Core's position
   does (0 closed, 100 open), so that the sentence does not leave the
   owner to guess the direction.

6. **The measurement** runs on the test instance (`CLAUDE.md`), on Core's
   demo entities (`demo:` in `configuration.yaml`, owner's decision 6b;
   `components/demo/__init__.py:70-76`, `:191-196`), under rules it sets
   and removes through the page's API. The demo has a garage cover and a
   gate cover (`components/demo/cover.py:30-100`), blinds and a shutter
   that take a position, and four valves without a class, two with a
   position (`components/demo/valve.py:27-73`); none forwards. It has no
   door cover and no gas valve: the gas case is measured on the stand-in
   only. The demo valve rounds a position to tens
   (`components/demo/valve.py:136`). Its result is entered under
   *Measured* below.

### Guards

- `TestControlToolsAreExactlyTheDeclaredServices`,
  `TestControlValuesAreClosed`, `TestPositionIsAWholePercentSentAndShownAsWritten`
  (`internal/catalog`).
- `TestServedGuardedCoverOrValveWaitsUnderARuleThatAllows`: through the
  composition root, under a rule that allows control, a garage, door and
  gate cover, a blind the owner made a garage, an unregistered cover whose
  state says garage, and a gas valve wait and send nothing; a blind, a
  garage the owner made a shutter, a cover without a class, an unregistered
  blind and a water valve run. Bite: the raise in `rules.Decide` and the
  valve branch of `rules.Guarded`, each observed red.
- `TestServedValueIsShownAsItIsSent`, `TestServedValueToolsFollowEveryDecision`
  and `TestServedValueToolOnAForwardingEntityIsRefused` hold the percentage
  as a kind of value.
- `TestEveryFormIsSaidInEnglishAndGerman` (`internal/phrase`).

## Consequences

- The first tools that move something in the house wait for the owner
  where the lock minimum says so, whatever a rule allows.
- A gas valve can no longer be named by a scene, a script or an
  automation that ha-airlock writes.
- Rules still cannot tell services apart: a guarded cover asks even to
  close.

## Better than others, better than before, the right cut

**Better than the comparison targets.** ha-mcp was not read for this
record (not on this machine); the comparison of ADR 0009 stands and is
unverified here.

**Better than before.** Covers and valves could only be reached through
configuration that acts, which refused the guarded ones. They are now
controlled directly, each call decided and shown; the dangerous classes
ask, and the gas valve is among them.

**The right cut.** The record adds table rows, one kind of value and one
case of the minimum; no path around the gate. The minimum stays in the
engine, where configuration that acts reads it too.

**Is it the best architecture?** Not in one respect: the minimum reads a
device class that the owner can change and that many integrations do not
set. A minimum that does not depend on the class would guard every cover
and valve, and ask for every blind; the owner's rules can do that today.

## Measured

On the test instance (Home Assistant OS, Core 2026.12.0, ha-airlock
0.44.0-dev, 2026-12-04), with Core's demo entities (`demo:` added to
`configuration.yaml`, Core restarted). The MCP client was a driver that
the page's API approved as a client of the profile `local`. It reached the
published port under the configured public host. Rules were applied
through the page's API and removed at the end: allow `control` for the
domains `cover` and `valve`, and ask for `cover.bedroom_curtains`.
`valve.trees` was given the class `gas` in the registry for the
measurement and then given back its own.

- Before the rules, `cover_open_cover` on `cover.hall_window` is refused:
  no rule allows it. This is the negative control for every step below.
- Under `allow`, these calls ran: `cover.hall_window` set to 40 (state
  `current_position` 40), `cover.living_room_window` closed and stopped
  (stopped at 70), `valve.back_garden` set to 40, `valve.front_garden`
  closed and `valve.orchard` opened. Each state carries the context of
  the user `ha-airlock`.
- The lock minimum: `cover_open_cover` on `cover.garage_door` (garage),
  `cover_stop_cover` on `cover.front_gate` (gate) and `valve_open_valve`
  on `valve.trees` (gas) each waited under the rule that allows. Nothing
  was sent, and the states kept their earlier context. After approval on
  the page, the repeated call opened the garage door.
- Core refuses: a position on `cover.kitchen_window`, which cannot take
  one, and `open_cover` on `cover.pergola_roof`, which can only tilt. The
  client reads "Home Assistant refused the call
  (service_validation_error)".
- The server refuses: a position of `40.5` ("a whole number from 0 to
  100") and `speed` ("unknown field"). Nothing was sent.
- Under `ask`: the page shows "Set cover.bedroom_curtains to 30% open"
  and "cover.bedroom_curtains auf 30 % offen stellen". After approval the
  repeated call ran (position 30). 31 waited again.
- With the kill switch engaged, the call is refused as `halted`.
- Every call is in the audit log with its arguments and its decision
  (`deny`, `allow`, `ask`, `approved`, `invalid_arguments`, `halted`).
  The page reports the log verified. The rule set is back at the hash it
  had before (`d7dde984…`).

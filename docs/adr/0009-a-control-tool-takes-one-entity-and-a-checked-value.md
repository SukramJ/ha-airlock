# ADR 0009 — A control tool takes one entity and at most one value of a checked kind; each kind of entity gets its own record

Status: accepted, 2026-12-04. The owner decided the eight points of the
plan (`notes/adr0007-step8-plan.md`, section 8), all as recommended. This
record is step 8 of ADR 0007's *Order of building* for its first kind,
the helpers' values (0.43.0-dev). Supersedes ADR 0005's sentence that the
R1 tools take "no service data" (`docs/adr/0005-…:65-68`); the rest of ADR
0005 stands as ADR 0007 left it. The reference facts were read by Fable
for the plan, at these commits:

- Core `640ddbbc619`; paths without a prefix are relative to
  `homeassistant/`;
- the frontend `0a637a0d52a`;
- this repository `ea39765`.

## Context

The R1 tools switched three domains on and off: `entityService(domain,
service, …)` built a tool that takes `entity_id` and nothing else. Every
further control tool — a number helper set to a value, a cover to a
position, a thermostat to a temperature — sends service data beside the
entity. Three things the server held by construction become open with
it.

- **What is shown.** The approval sentence (`phrase.Sentence`) had no
  place for a value, and `catalog.Action` says that "nothing in it is text
  the client chose freely". A value is chosen by the client.
- **What is sent.** Core's `call_service` takes `domain`, `service`, an
  optional `target` and an optional `service_data`
  (`components/websocket_api/commands.py:347-352`). The target selects
  entities by `entity_id`, `device_id`, `area_id`, `floor_id` and
  `label_id`, with an exclusion (`helpers/config_validation.py:1384-1403`),
  and Core merges the target into the service data before the service's
  schema reads either (`core.py:2995-2996`). The confined connection
  admitted a `call_service` by its domain and service alone
  (`internal/gate/confine.go`); what it aimed at was held by the
  constructor and a test.
- **What is written down.** The audit log holds a call's arguments
  (`internal/audit/audit.go:59-60`); the approval is bound to their hash,
  with the digits as sent (`internal/approval/approval.go:199-221`).

ADR 0007 asks for each further kind of control tool to come "under its
own record" (`docs/adr/0007-…:427`) and for every tool that reaches a lock
to be tested against the lock minimum (`:208-210`).

## Decision

### The tool

A control tool is a pair of one domain and one service, named
`<domain>_<service>`, of tier R1 and class `control`. It takes one entity
of its domain and at most one value. Its one subject is that entity; its
one endpoint is `Service(domain, service)`. No new rule class and no new
selector: the owner's rules tell the kinds apart by domain and device
class, the lock minimum is in the engine, forwarding and the own App are
stopped by the gate (owner's decision 2).

### The value

A value is a field: Core's name for it, and a kind. One list of fields
per tool gives the input schema, the check, the service data and the
sentence (`internal/catalog/control.go`), so that no value is accepted
that is not shown and none is shown that is not sent.

- **A number** is a plain JSON decimal: an optional sign, at most nine
  digits before the point and six after it, no exponent. It is sent to
  Core with the client's digits and shown with them: `21.5` and `21.50`
  are different calls and different approvals. The German sentence writes
  the decimal point as a comma. A range that is the entity's own, such as
  an `input_number`'s, is Core's to refuse
  (`components/input_number/services.py:37-41`).
- **Core's refusal is told by its code.** Core's message for a refused
  value names what the entity holds: an `input_select`'s options
  (`components/input_select/entity.py:82-91`), an `input_number`'s range
  (`components/input_number/services.py:37-41`). That is for the class
  `read`, which a rule that allows `control` does not grant. A control
  tool returns "Home Assistant refused the call" with Core's error code,
  and the audit log records the same.
- **An option** is text of a closed shape: 1 to 255 characters — 255 is
  the longest state Core keeps (`const.py:61`), and an option is the
  state it selects — from an allow-list: letters, digits, a mark after a
  letter or a digit, ASCII punctuation without the quotation mark, the
  backslash and the backtick, and a few common signs (°, €, £, ¥, §, ·,
  dashes, the ellipsis). No space at either end, no two in a row. It is
  shown in the language's quotation marks. A block-list of quotation
  marks was not enough: Fable's read found characters that look like one
  (U+FF02, U+2033, U+301E, U+275E) and letters and marks that show
  nothing (U+3164, U+2800, U+034F); the allow-list admits none of them
  (owner's decision 4).
- **The arguments are closed.** An argument the tool does not declare, a
  value of another kind and a key that occurs twice are refused before
  anything is sent or shown. No field is one of the target keys, and none
  is `code`: a lock's or an alarm panel's code would be written to the
  audit log with the arguments.

### The sentence

The sentence is the server's, in the reader's language, with the value
in it (owner's decision 3): "Set input_number.x to 21.5" / "input_number.x
auf 21,5 setzen", "Set input_select.x to “Eco”" / "input_select.x auf
„Eco“ setzen", "Press input_button.x" / "input_button.x drücken",
"Increase counter.x" / "counter.x erhöhen", "Decrease counter.x" /
"counter.x verringern", "Reset counter.x" / "counter.x zurücksetzen".
One string is approved, shown and audited (in English). `catalog.Action`
now says "identifiers and values of a checked shape".

### The target is confined at the connection

The confined connection passes a `call_service` only if (owner's
decision 5):

- the command holds no key but `domain`, `service`, `target` and
  `service_data`; `return_response` is one ha-airlock never sends;
- the target holds `entity_id` and nothing beside it, as a list, and
  every entity in it is one the rules decided for this call;
- the service data holds none of the target keys;
- no key occurs twice in the command, its target or its service data.

The gate hands the connection the decided entities; a connection made
without them passes no service call. The check reads the WebSocket
command; a service called over Core's REST API would pass beside it, so
no endpoint under `/api/services` is valid in a declaration. A tool that sends an area, a device,
another entity or no target is refused at the connection, whatever its
code does, and the call is recorded as `undeclared_endpoint`.

### What every kind's record states

1. the services and, per service, the closed list of fields with kind and
   range, each cited at Core's pin;
2. the fields and services of the domain it refuses, and why;
3. the integrations that provide entities of the domain and forward,
   read at the pin, and the entries added to the gate's forwarding list;
4. whether the lock minimum reaches the domain;
5. the sentence of every tool, in English and German;
6. the entities its measurement ran on.

### The first kind: the helpers' values

Entities the owner made to hold a value, which control no device by
themselves.

1. **Services and fields.**

   | Tool | Field | Core |
   | --- | --- | --- |
   | `input_number_set_value` | `value`, a number | `components/input_number/services.py:36-41`, `:61-65` |
   | `input_select_select_option` | `option`, an option | `components/input_select/services.py:53-57` |
   | `input_button_press` | — | `components/input_button/services.py:35-37` |
   | `counter_increment`, `counter_decrement`, `counter_reset` | — | `components/counter/services.py:14-20` |

2. **Refused.** `input_select.set_options` changes the helper's
   configuration; that is `input_select_update`, R2. `input_text.set_value`
   takes free text (owner's decision 4). Not refused for security, left
   out to keep the cut small and addable on this record without a new
   decision: `input_number.increment` and `decrement`, `select_next` and
   its siblings, `counter.set_value`, the `timer` services.
3. **Forwarding.** A helper made by `<domain>/create` belongs to the
   integration of its own domain, which does not forward. No entry is
   added to the forwarding list. A helper whose registry entry names a
   forwarding integration is refused as `forwards` like any other entity;
   the served test builds that case with `template`.
4. **The lock minimum** does not reach these domains.
5. **The sentences** are those above.
6. **The measurement** runs on helpers it creates and removes itself,
   `*_ha_airlock_m8*`, under rules it sets and removes through the page's
   API (owner's decision 6; `notes/adr0007-step8-plan.md`, section 5).
   Its result is entered under *Measured* below.

### Guards

- `TestControlToolsAreExactlyTheDeclaredServices`: the R1 tools are
  exactly the table's pairs, each with its value.
- `TestControlValuesAreClosed`, `TestNoControlToolTakesATargetOrACode`,
  `TestNumberIsSentAndShownWithTheClientsDigits`
  (`internal/catalog`).
- `TestConfinedServiceCallActsOnTheDecidedEntitiesOnly`
  (`internal/gate`); served, `TestServedControlToolActsOnlyOnTheDecidedEntity`
  with its negative control `TestCallsAimedElsewhereReachAnUnconfinedCore`.
- `TestServedValueIsShownAsItIsSent`: the page shows the value in
  English and German, the approved call sends it unchanged with a target
  of the one entity, another value waits again.
- `TestServedValueToolsFollowEveryDecision`: allow, ask, deny, no rule
  and the kill switch for each kind of value.
- `TestServedValueToolOnAForwardingEntityIsRefused`.
- `TestControlToolDoesNotPassOnWhatCoresRefusalNames`; `TestEndpointValidity`
  for `/api/services`.
- `TestEveryFormIsSaidInEnglishAndGerman` (`internal/phrase`).

## Consequences

- The next kinds are records in this form: covers and valves (ADR 0010),
  climate, fan and humidifier (ADR 0011). Each adds table rows; none adds
  a path around the gate.
- A tool with service data cannot be built without the field list, and a
  field list cannot hold a target key or a code.
- A service call that aims elsewhere is refused at the connection, for
  every tool, the next ones included; no tool can declare a service over
  REST.
- A client told that Core refused a value learns the code, not the
  options or the range; an owner who wants the reason reads Core's log.
- An option is shown as the client wrote it, not as Home Assistant holds
  it. A wrong option is Core's to refuse; it is not checked against the
  entity's list before the call waits (owner's decision 4, the stronger
  form later).
- Locks and alarm panels get no tool in step 8 (owner's decision 7).

## Better than others, better than before, the right cut

**Better than the comparison targets.** ha-mcp was not read for this
record: it is not on this machine. ADR 0006 and `CONCEPT.md` §9 describe
it as offering a generic service call; if so, the comparison is one tool
that takes any domain, service and data against a list in which every
service and field is declared, shown and confined. Unverified here.

**Better than before.** A client could switch three domains on and off.
It can now set values, and the owner sees the value in the sentence they
approve, in his language, with the digits that are sent. The connection
now refuses a target the rules did not decide, which before was held by
the constructor and a test.

**The right cut.** One constructor derives schema, check, sentence and
service data from one field list: there is no second place where a field
could be accepted but not shown. What separates dangerous from harmless
stays where it is: the engine (lock minimum), the gate (forwarding, own
App) and the owner's rules. The tool declares; it does not decide.

**Is it the best architecture?** In three respects not yet. Forwarding
is a list of integrations someone read; an integration that forwards and
is not on it passes, and Core reports nothing that would decide it. An
option is shown as the client wrote it. Rules cannot tell services apart:
a guarded cover will ask even to close.

## Measured

On the owner's instance (Core 2026.12, ha-airlock 0.43.0-dev,
2026-12-04), by the admin token and the page's API, on helpers the
measurement created and deleted (`input_number.ha_airlock_m8_a`, `_b`,
`input_select.ha_airlock_m8`, `input_button.ha_airlock_m8`,
`counter.ha_airlock_m8`), under two rules it applied and removed:

- Before the rules, `input_number_set_value` on `_m8_a` is refused, no
  rule allows it (the negative control of everything after).
- Under `allow`: `_m8_a` set to 21.5, the select to `two`, the button
  pressed, the counter from 0 to 1; each state carries the context of
  ha-airlock's own user.
- 101 on a helper of range 0–100: Core refuses, the client reads
  "Home Assistant refused the call (invalid_format)" and no range; the
  state stays 21.5.
- An argument `unit` beside `value` is refused by the server as an
  unknown field; nothing is sent.
- Under `ask`: 7.5 on `_m8_b` waits; the page shows "input_number.ha_airlock_m8_b
  auf 7,5 setzen" and "Set input_number.ha_airlock_m8_b to 7.5"; after the
  approval the repeat runs and the state is 7.5. 8.5 waits again.
- With the kill switch engaged, the call is refused as `halted`.
- Every call above is in the audit log with its arguments and decision.

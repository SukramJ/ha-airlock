# ADR 0055 — A message of fixed text is sent by configuration the owner approved

- **Status:** accepted, 2026-12-29
- **Amends:** ADR 0008 (*A service call*: "a service without a target, such
  as `notify.*`, is refused"), ADR 0027 (decisions 1 and 7: the check's
  services are the control tools')
- **Issue:** #437

Core lines @357c709e39a; paths without a prefix are relative to
`homeassistant/components/`.

## Context

An automation that tells the owner something could not be written through
ha-airlock. ADR 0008 refused `notify.*` because it had no target. That holds
for the services named after a recipient (`notify.mobile_app_phone`), whose
recipient is part of the service's name. `notify.send_message` is an entity
service: Core registers it with a required `message` and an optional `title`,
both text, and nothing else (`notify/services.py:33-40`). Its recipients are
entities, which the rules decide like any other.

A message is not like switching a light. It carries text, and an entity can
lead out of the house: an e-mail address (`smtp/notify.py:210-217`), a chat
(`telegram_bot/notify.py:62-65`), a phone through a push service
(`mobile_app/notify.py`). A client that could choose the text and send it
unasked could carry out whatever it has read.

## Decision

1. **`notify.send_message` is a service the content check knows**, in a
   script and in an automation. Its targets are `notify` entities by their
   ids, its data `message` and `title`.
2. **No control tool sends a message.** The text a client chose leaves only
   in configuration, whose write always waits for the owner with the whole
   text. The service is the one entry of the table that no tool calls, and
   the guard of `internal/catalog` states it by name.
3. **No class of its own; `control` over the recipient decides.** A rule
   over the domain `notify`, or one recipient, already tells messages from
   lights, and no match denies. A class would say the same a second time,
   and every stored rule set would lack it.
4. **The text is fixed and shown whole.** A template is refused, as
   everywhere (ADR 0008). In a script or an automation that sends a message,
   a character the owner would not see is refused wherever it stands: a
   control character but the line break, a direction override, a zero-width
   space, a variation selector, a letter that shows nothing. Not only in
   the message, because the page shows the steps as one text, in which an
   alias could turn the message round. What an emoji is written with is
   taken beside one, once. The page shows an escaped letter as the letter.
5. **The message is required by the check.** Core asks for it only when the
   step runs, and the automation would fail then.
6. **A group of recipients is refused** as every entity that forwards is
   (ADR 0026): its members were not decided (`group/notify.py`,
   `NotifyGroup.async_send_message`).
7. **The page says what happens to a recipient**: "to send it a message",
   not "to switch it".

The services named after a recipient, `notify.notify` and
`notify.persistent_notification` stay refused.

## Consequences

- **A script or an automation the owner wrote with such a step is now read
  whole.** Where the rules allow every entity in it (`control` where it acts,
  `read` where it reads), a client's
  run no longer waits, and a client of the remote profile may start it where
  rules that name it allow that. It sends the text written there, never one of the client's.
  Before, it waited as unread, and the remote profile was refused it. An
  `ask` for `control` over the domain `notify` keeps the question; for the
  remote profile it must name that profile, as a rule for every client only
  denies there (ADR 0023, decision 7).
- `script_get` and `automation_get` show such content, its text included,
  where the client may read every entity in it. Before, it was withheld.
- An existing `control` rule over `all` covers the recipients too: a write
  with a message then waits instead of being refused.

## Limits

- A message cannot name what triggered it. Templates need an ADR of their
  own, with an analysis of what they read (ADR 0008, decision 6).
- A message or a title that is nothing but a word of the form of an entity
  id, such as `example.com`, is refused with the pass that refuses an entity
  id in data. Within a sentence it is taken.
- A text in a script that needs a zero-width non-joiner, as Persian does, is
  refused.
- A title is passed on also to a recipient that shows none; whether it is
  dropped is the integration's.
- What a recipient does with the text is the integration's: an MQTT entity
  publishes it to its command topic (`mqtt/notify.py:90-93`). The owner sees
  the recipient and the text, not that.

## Alternatives

- **A control tool.** Refused for now: under a rule that allows, it would
  send a client's text without a question, so it would need a minimum of
  its own, as a lock has. Nothing asked for needs it.
- **A class `notify`.** Decision 3. It would be right with a tool.

## Better than others, better than before, the right cut

- **Others.** Home Assistant's editor writes any message to anyone,
  template included. ha-mcp was not compared.
- **Before.** The owner pasted the automation by hand, unchecked. Now the
  recipients are decided one by one and the text is read before it is
  approved.
- **The cut.** One row in the table and one kind of value; the decision, the
  approval, the journal and the undo are those of every script. It is the
  best architecture as long as no client sends text of its own directly.

## Guards

`TestAMessageIsFixedTextTheOwnerCanSee`,
`TestNothingBesideAMessageHidesOrTurnsIt`,
`TestAMessageGoesToNotifyEntitiesAlone` (`internal/content`);
`TestAnEscapedTextIsShownReadable` (`internal/panel`);
`TestTheContentCheckKnowsExactlyTheControlToolsServices`
(`internal/catalog`); `TestServedMessageWaitsWithItsRecipientsAndItsWholeText`,
`TestServedMessageIsRefusedForOneRecipientOrATemplate`,
`TestServedScriptCallingAToolsServiceRunsByTheRulesAlone`
(`cmd/ha-airlock`); `web/test/use-label.test.ts`.

## Measured

On the test instance, 2026-12-29, Core 2026.12.3: 92a9501 by ADR 0043
against 0.115.0, the same `automation_create` calls to both. The recipient
was the demo integration's `notify.notifier`; the listener was the event
`notify` that this integration fires for a message.

- **0.115.0** refuses the service for every recipient and lets an ordinary
  action wait for the owner.
- **The build** lets the message to the demo recipient wait. The page, in
  English and German, names the recipient, "to send it a message" with the
  rule, the title and the whole text.
- Before the approval the trigger sent nothing. After it Core held the
  automation as shown, and one trigger sent one message with exactly that
  title and text.
- A group of recipients that a rule allows is refused as `forwards`, a
  recipient no rule allows as `deny`, a template as `content_refused`.

## Unverified

- A recipient other than the demo integration's was not sent a message.
- `script_create`, `script_update` and `automation_update` with a message ran
  against the stand-in Core only, and so did the refused characters.

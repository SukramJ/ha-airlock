# The rules

The owner's rules decide what a client may do (ADR 0007). This version
stores them, records every change and refuses every tool call when the
stored rules are not the ones last recorded. **It does not decide tool calls
by them yet:** the policy file still does.

## Where they are kept

The rules are the file `rules.json` in the App's data directory. No tool
reaches it. They are changed only on the ha-airlock page in Home
Assistant's sidebar, by an administrator, through a form that carries the
page's token.

The first start creates one rule, "Read everything" (`read` and `diagnose`
for every client), and records it.

## Changing them

The section **Rules** of the page shows the rule set as JSON:

```json
{
  "version": 1,
  "rules": [
    {
      "id": "read-everything",
      "name": "Read everything",
      "enabled": true,
      "clients": {},
      "subject": { "all": true },
      "except": {},
      "classes": ["read", "diagnose"],
      "effect": "allow"
    }
  ]
}
```

**Apply** takes the edited text. It is refused, and nothing changes, when

- it is not this shape: unknown fields, another `version` or text after the
  set are refused;
- a rule is one the engine does not run: no or a repeated `id`, an empty
  `name`, an effect a class does not accept (`read` and `diagnose` take
  `allow` or `deny`, `control` all three, `configure:<kind>` `ask` or
  `deny`), a subject that names nothing, an `except` of `all`, or clients
  that name both a profile and a client;
- the rules changed since the page was drawn, for example on another page;
- stored in ha-airlock's layout, the set would be longer than 256 KiB.

ha-airlock stores the set in a fixed layout of its own; the text you
applied is not kept as typed.

## The record

Every change is written to the audit log before the file: an entry with
`event` `rules`, the administrator, and `rules_hash`, the SHA-256 of the file
after the change (`docs/audit-log.md`). A change that cannot be recorded is
not made.

At start the file must hash to the last recorded `rules_hash`. If it does
not — the file was changed or removed outside the page, or there is a file
and no record — or the recorded file is one this version refuses, every
tool call is refused, the refusal is recorded with
the decision `rules_broken`, and the page says why. An administrator then
either

- **accepts** the stored rules: the page shows them as they would be in
  force, which can differ from the file's text (JSON field names match
  regardless of case, and the last one wins), and the acceptance holds
  only for exactly that file. A file that cannot be used is shown as it
  is and cannot be accepted; or
- **resets** them to "Read everything".

Both are recorded like a change.

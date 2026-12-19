# Plan: a leftover user `ha-airlock` (`ErrUserExists`)

Fable's plan, 2026-12-19. Spot-checked by the coordinator:
`admin_change_password` owner-only, `config/auth/delete` refusals, ADR 0003
"used once", `addon/config.yaml:27-29`, Supervisor `app.py:1290`.

## The case

The App stops with `ErrUserExists` when Core lists a user `ha-airlock` (or
one named so without a login) and no credential is stored. Typical cause:
the App was uninstalled and installed again. The Supervisor removes `/data`
on uninstall (`../supervisor/supervisor/apps/app.py:1290`, `:1189-1192`
@6ebc26e), so the credential and the audit log are gone. The Core user
stays. The App gets no uninstall signal: `unload()` has no other caller.

## Facts

Core `../core` @4bd327bcfb7. The lines marked * are the same at 7cabde12812.

- A user record carries no marker of who created it:
  `homeassistant/auth/models.py:58-79`.
- `config/auth/list` returns these fields: id, username, name, is_owner,
  is_active, local_only, system_generated, group_ids and the credential
  types (`components/config/auth.py:169-191`*).
- `config/auth/delete` refuses self, system_generated and the owner
  (`auth.py:48-77`*). A deletion removes the user's credentials and every
  refresh token (`auth/__init__.py:360-378`).
- Another user's refresh tokens cannot be listed:
  `components/auth/__init__.py:668-678`.
- `admin_change_password` is owner-only:
  `config/auth_provider_homeassistant.py:187`*.
- The Supervisor's user is a system-generated administrator, not the
  owner: `components/hassio/__init__.py:228-230`.
- `Ensure` fails before any listener exists
  (`cmd/ha-airlock/serve.go:451-460`, `:238-252`), so the sidebar page is
  not served at the stop.
- The username case of the stop names no user id
  (`internal/provision/provision.go:283`).

Unverified:

- how the logbook renders a deleted user's id;
- whether `persistent_notification.create` through the proxy succeeds on
  the instance.

## Options

The four options and why three of them fall:

- **A. The stop made legible.** A notification in Home Assistant through
  the proxy names the user id, the case and the step. The step is to
  delete the user and start the App again, or to restore the App's
  backup, which brings the credential back.
- **B. An owner-authorised replacement.** An App option
  `replace_user: <id>`, honoured only when no credential is stored,
  exactly that one listed user matches, and that user is neither the
  owner nor system-generated. Announced as intent and outcome. It needs
  the same administrator and as many steps as deleting by hand, and it
  adds a code path that deletes administrators.
- **C. Automatic replacement by shape.** Rejected: the shape is a
  convention, not proof. Any administrator can create the same shape.
- **D. Adopting the user by a new password.** Rejected: Core allows it to
  the owner only, and it would be a takeover.

ha-mcp acts as the Supervisor's user (`../ha-mcp/homeassistant-addon/start.py:584`
@aab8f38f). It has no user of its own, and so no such state.

## Decisions

| # | Decision | Choice |
|---|---|---|
| D1 | A only, or A + B | A only: owner chose |
| D2 | a second use of the proxy for the notification (amends ADR 0003 "used once") | yes: owner chose |
| D3 | reject C and D | by default (recommendation) |
| D4 | the notification is not announced in the audit log, as `provision.go:339` | by default (recommendation) |
| D5 | recorded as ADR 0041, with a cross-reference in ADR 0003 | by default (recommendation) |

## Design (A)

- At the stop, the App sends `persistent_notification.create` with the id
  `ha_airlock_user_exists`. The notification names the user id, the case
  and the step. When the user is the owner or system-generated, it says
  that Core will not delete it.
- The user id is checked to be 32 hex characters before it enters the
  markdown.
- A failed notification is logged and changes nothing.
- The error and the audit result name the id in both cases.
- After a successful provisioning, the new user dismisses the
  notification.

## Guards

| Guard | Asserts | Bite line |
|---|---|---|
| `TestAStopAtALeftoverUserTellsTheOwnerWhichUser` | the notification carries the id; nothing created or deleted | the call to tell the owner after `refuseExistingUser` |
| `TestTheRefusalNamesTheUserInBothCases` | the error and the audit result carry the id | the wrap at `:283` |
| `TestAFailedNoticeLeavesTheRefusalAsItIs` | `ErrUserExists`, one record | logging instead of returning |
| `TestAnIdThatIsNotHexIsNotWrittenIntoTheNotice` | a non-hex id is left out | the validation |
| `TestAStartedServerTakesAwayTheNoticeOfALeftoverUser` (`cmd/ha-airlock`) | the dismissal at every start | the dismissal in `serve.go` (moved there from `notify` after Fable's read) |

Files:

- `internal/provision/provision.go`
- `provisiontest/home.go`: record `call_service`; ids in hex
- `provision_test.go:211`
- `announce_test.go`
- `cmd/ha-airlock/provisioning_test.go`

## Measurement (test instance, after the release; ADR 0039)

1. Uninstall the App, install it again and start it. Expected: the App
   stops, the notification shows the id, and the user list is unchanged.
2. Delete the user and start the App. Expected: `created=true`, and the
   notification is gone.

Negative control: the same reinstall with the user deleted first shows
no notification.

## Docs

- `docs/own-user.md`
- ADR 0041, with a cross-reference in ADR 0003
- the comment at `addon/config.yaml:27-29`, in the release commit (CI refuses `addon/` outside one)
- `CHANGELOG.md`
- `notes/handover.md`

## Fable's read of the diff, and what changed

- Medium: the notification had no deadline. Now it is bounded to 15 s
  within the start's context.
- Medium: a restored backup left the notification standing. Now every
  start dismisses it, in `serve.go`, instead of `notify`.
- Low: the protected text was wrong for a user without a login. Now it
  is one text per case.
- Low: the guards missed the system user, the order against the audit
  record and the hex digits. Now each has a case.
- Low: the dismissal depended on the logbook call. Moving it to the
  start removed that.
- Low: a notification was sent even when the audit log had refused the
  record. Now it is sent only after the record.
- Citations: `models.py:63` and `config/auth.py:61-77` corrected.

## Bite proofs

Each production line was mutated, the guard run, and the line restored;
the guards were green again afterwards (`cmp` against the copy).

| Line changed | Guard | Red with |
|---|---|---|
| `tellOwner(…)` removed | `TestAStopAtALeftoverUserTellsTheOwnerWhichUser` | `records … when the notification was sent = 0` |
| `tellOwner(…)` before `refused` | the same | `service calls through the proxy = 2, want one notification` |
| `err != refusal` made false | `TestALeftoverUserIsNotNamedInHomeAssistantWhenTheAuditLogRefusedTheRecord` | `ensure error = …, want ErrUserExists and the log's refusal` |
| the id in `existingUser.err` | `TestTheRefusalNamesTheUserInBothCases` | `want ErrUserExists naming 7317…` |
| the warning in `tellOwner` | `TestAFailedNoticeLeavesTheRefusalAsItIs` | `the failed notification is not logged` |
| `len(id) != 32` made false | `TestAnIdThatIsNotHexIsNotWrittenIntoTheNotice` | `` (id `abc123`) `` |
| the hex digit test (`c == 'Z'`) | the same | `` (id `…abcde_`) `` |
| `if u.Protected` made false | `TestAStopAtTheOwnerSaysHomeAssistantDoesNotDeleteIt` | `… Delete this user …` |
| `|| u.SystemGenerated` removed | the same | the system user's text |
| `if u.NoLogin` in the protected text made false | the same | the system user's text |
| `tellOwner(…)` removed, composition root | `TestProvisionCommandStopsAtAUserItDidNotCreate` | `service calls through the proxy = []` |
| the dismissal in `serve.go` removed | `TestAStartedServerTakesAwayTheNoticeOfALeftoverUser` | `want the dismissal of ha_airlock_user_exists` |

# ADR 0041: A leftover user is named, not replaced

- **Status:** accepted, 2026-12-19
- **Decided by:** the owner (the App keeps stopping and does not replace
  the user; the proxy may carry one notification); the rest by default,
  as recommended (`notes/err-user-exists-plan.md`)
- **Amends:** ADR 0003, its sentence that the Supervisor proxy "is used
  once"

## Context

On its first start the App creates its own Core user `ha-airlock`
(ADR 0003) and keeps a refresh token for it in `/data`. If Core already
lists a user with the username `ha-airlock`, or a user named so without
a login, and no credential is stored, the App stops (`ErrUserExists`).
It never takes over a user it cannot show it created.

The usual cause is an App uninstalled and installed again. The
Supervisor removes `/data` on uninstall
(`supervisor/apps/app.py:1290`, `:1189-1192` @6ebc26e), so the credential
and the audit log are gone while the Core user stays. The App gets no
signal of the uninstall: `unload()` has no other caller.

Until now the reason was only in the App's log and in one audit record,
and that record did not name the user. The sidebar page is not served at
this point: `Ensure` fails before any listener exists
(`cmd/ha-airlock/serve.go:451-460`).

## Decision

1. **The App keeps stopping.** It never deletes, replaces or adopts the
   leftover user. There is no `replace_user` option.
2. **It names the user.** The error and the audit record's result carry
   the user's id in both cases.
3. **It tells the owner in Home Assistant.** Through the Supervisor
   proxy, which acts as the Supervisor's user, it creates a persistent
   notification with the id `ha_airlock_user_exists`. The notification
   names the user's id, which case it is and the step: delete the user
   under *Settings > People > Users* and start the App again, or restore
   a backup of the App, which brings the credential back. When the user
   is the owner or a system user, Core does not delete it
   (`homeassistant/components/config/auth.py:61-77` @4bd327bcfb7), and the
   notification says instead: if it is the owner, give it another
   username, or another name when it has no login. Only the owner may
   change a username (`config/auth_provider_homeassistant.py:223`), and
   Core changes no system user (`config/auth.py:136-143`).
4. **The id enters the notification only in Core's form.** The frontend
   renders the message as markdown. The id is written only when it is
   32 lowercase hex digits, the form Core gives ids (`uuid4().hex`,
   `homeassistant/auth/models.py:63` @4bd327bcfb7); otherwise it is left
   out.
5. **The notification is not announced in the audit log.** It changes
   nothing that acts, as the notification after a creation does
   (`internal/provision/provision.go`, `notify`). It is sent only after
   the log took the refusal, and is bounded to 15 seconds within the
   start. A notification that fails is logged, and the refusal stays as
   it is.
6. **A server that starts takes the notification away.** By then its
   user exists, created or restored with a backup, so every start
   dismisses `ha_airlock_user_exists` as its own user, beside the
   approval's notification (`cmd/ha-airlock/serve.go`). Core ignores the
   dismissal of a notification that is not there
   (`homeassistant/components/persistent_notification/helpers.py:92-93`
   @4bd327bcfb7).
7. **The proxy is used for these two things only:** creating the user
   and this notification. It still carries no tool call.

Rejected:

- **Replacing a user whose shape matches** (the name, an administrator,
  local only). The shape is a convention, not proof: a user record
  carries no mark of who created it (`homeassistant/auth/models.py:58-79`
  @4bd327bcfb7), and any administrator can create the same shape.
- **Adopting the user by setting a new password.**
  `admin_change_password` is for the owner only
  (`config/auth_provider_homeassistant.py:187` @4bd327bcfb7). The proxy's
  user is a system-generated administrator, not the owner
  (`components/hassio/__init__.py:228-230`). And it would be a takeover.
- **An option naming the user to replace.** It needs the same
  administrator and as many steps as deleting the user by hand (copy the
  id, set the option, restart, instead of delete, start). It would add a
  code path that deletes administrators, and a deletion cannot be undone.

## Consequences

- The owner sees the reason and the remedy in Home Assistant's
  notifications, not only in the App's log.
- A user deleted and created again gets a new id, so Core's records of
  what ha-airlock did continue under another user id. This holds under
  every option above and did not decide between them.
- What a user named `ha-airlock` that someone else created can do is
  unchanged: the App does not start beside it.

## Better than others, better than before, the right cut

- **Than others:** ha-mcp acts with the Supervisor's token as the
  Supervisor's user (`../ha-mcp/homeassistant-addon/start.py:584`
  @aab8f38f). It has no user of its own, so it has neither this state nor
  a record of its own in Core.
- **Than before:** the stop names its user and says what to do where the
  owner looks. The invariant is unchanged.
- **The cut:** one package (`internal/provision`) and its stand-in. The
  page, the gate and the catalogue are untouched.

## Guards

- `internal/provision`:
  - `TestAStopAtALeftoverUserTellsTheOwnerWhichUser`: both cases; the
    refusal is on record when the notification is sent; no user is
    created or deleted.
  - `TestALeftoverUserIsNotNamedInHomeAssistantWhenTheAuditLogRefusedTheRecord`.
  - `TestTheRefusalNamesTheUserInBothCases`.
  - `TestAFailedNoticeLeavesTheRefusalAsItIs`.
  - `TestAnIdThatIsNotHexIsNotWrittenIntoTheNotice`.
  - `TestAStopAtTheOwnerSaysHomeAssistantDoesNotDeleteIt`: the owner
    with a login, a system user without one.
  - `TestEnsureRefusesAUserItDidNotCreate`: the proxy carries the list and
    the notification only.
- `cmd/ha-airlock`: `TestProvisionCommandStopsAtAUserItDidNotCreate`,
  through the composition root;
  `TestAStartedServerTakesAwayTheNoticeOfALeftoverUser`.
- Not guarded: the 15-second bound on the notification (reviewed).

Each was observed red with its production line removed
(`notes/err-user-exists-plan.md`, *Bite proofs*).

## Measured

On the test instance (Home Assistant OS, amd64), 2026-12-20. The
released App 0.108.0 was installed from the store; the steps went through
Core's `supervisor/api` with an administrator's token. The users came
from `config/auth/list` and the notifications from
`persistent_notification/get`. The driver was `.measure/m41`, untracked.

| Step | App | User `ha-airlock` | `ha_airlock_user_exists` |
| --- | --- | --- | --- |
| Before: 0.107.0 running | started | `089d9402…` | absent |
| 1. Uninstall, install 0.108.0, start | `error` | `089d9402…`, unchanged; 5 users before and after | present, naming `089d940296f2438185c66ade821cc40d` and "holds the login" |
| 2. Delete `089d9402…`, start | started | `b15862fa…`, `created=true` | absent |
| Control: uninstall, delete `b15862fa…` first, install, start | started | `27a6ad1a…`, `created=true` | absent in 292 polls over 60 s, 200 ms apart |
| Backup: back up the App, uninstall, install, start | `error` | `27a6ad1a…`, unchanged | present, naming `27a6ad1a…` |
| … restore the backup, start | started | `27a6ad1a…`, `created=false` | absent |

- **The stop names its user in all three places.** The App's log reads
  `cannot start … the user "089d940296f2438185c66ade821cc40d" holds the
  login`. The new audit log's first record (seq 1) is the refusal with
  that id; seq 2 and 3 are the intent and the outcome of the creation in
  step 2. The page reports the chain verified, 6 of 6.
- **Nothing is deleted or adopted.** In both stops the user list keeps
  the user's id and its count.
- **The negative control:** without a leftover user, the start shows no
  notification. Had the notification come from anything but a leftover
  user, the control would have seen it.
- **Restoring the App's backup is a remedy.** The credential comes back,
  the same user stays in use, and the start takes the notification away.
- **After the restore the sidebar page answered 503 for about 12
  minutes:** from 10:06:52 to 10:16:54, polled once a minute; it was
  served again at 10:17:54. The cause is the Supervisor, not the App.
  The Supervisor logged `Ingress for <token> not available`. A restore
  reloads the Ingress tokens only when the App's `ingress_panel` changed
  (`supervisor/apps/manager.py:459-462` @6ebc26e); otherwise they are
  reloaded by its task every 930 seconds (`supervisor/misc/tasks.py:43`,
  `:84`). `docs/own-user.md` says so.

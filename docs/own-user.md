# ha-airlock's own Home Assistant user

ha-airlock acts in Home Assistant as a user of its own, so that Home
Assistant's records show what ha-airlock did
([ADR 0003](adr/0003-a-dedicated-core-user-reached-directly.md)). The App
creates that user itself.

## What happens on the first start

1. Through the Supervisor's proxy, the App asks Core for the list of users.
   If a user with the username `ha-airlock` exists, or a user named
   `ha-airlock` without a login, it stops here. It appends one
   `provisioning` record with the reason and the user's id to the audit
   log at `/data/audit.jsonl`, and leaves a notification in Home
   Assistant that names the user and what to do
   ([ADR 0041](adr/0041-a-leftover-user-is-named-not-replaced.md)).
2. It announces the user in the audit log: a `provisioning` record with
   `"phase": "intent"` whose arguments are the parameters the user is
   created with (name, group, local only, username). If the audit log
   does not take it, the App creates nothing and stops.
3. It creates the user `ha-airlock`: an administrator who may log in from
   local networks only.
4. It gives the user a random password of 32 bytes.
5. It logs in as that user once, directly at Core, and receives a refresh
   token.
6. It writes the user's id, the refresh token and the client id to
   `/data/core-credential.json`, readable by its owner only. The password
   is not written anywhere.
7. It appends the outcome: a `provisioning` record whose `intent` is the
   `seq` of the announcement, with the result `created home assistant
   user <id>`.
8. As the new user, it writes a logbook entry and creates a notification
   in Home Assistant saying that the user was created. This is not
   announced in the audit log.

If a step after 3 fails, the App deletes the user it just created; the
outcome's result is `failed: …` and ends with `the user <id> it created
was removed`, or `was NOT removed: …` when Home Assistant refused the
deletion or could not be reached. The deletion uses a connection of its own
and also runs when the App is stopped meanwhile; it has eight seconds. If the audit log does not take the outcome, the user and the
credential stay and the App stops; its next start closes the
announcement as `outcome_unknown` and uses the credential.

All of this has two minutes. If Home Assistant does not answer in that time,
the start ends as a failed one.

## What happens on every later start

The App reads the credential and asks Core for an access token with it.
It does not use the proxy and creates nothing. As its user, it takes
away the notification that named a leftover user, if one is there; so
does the first start after the user was created.

## When the App stops instead

A notification in Home Assistant, *ha-airlock cannot start*, names the
user's id in the first two cases below. It is not recorded in the audit
log; if Home Assistant does not take it, the App's log says so and the
App stops all the same.

- **A user `ha-airlock` exists and no credential is stored.** The App did
  not create that user, or its data was removed: uninstalling the App
  removes its data, but not the user. It never takes a user over. Delete
  the user in Home Assistant, then start the App again. If a backup of
  the App holds its data, restoring that backup brings the credential
  back instead, and the user stays in use. After a restore, the sidebar
  page can answer "503: Service Unavailable" for up to about 15 minutes,
  until the Supervisor reloads its Ingress tokens; the App itself is
  running. If the user is Home
  Assistant's owner, Home Assistant does not delete it; give it another
  username. A system user cannot be changed, and the App does not start
  beside it.
- **A user named `ha-airlock` without a login exists.** A start stopped
  after creating the user and before giving it a login; the audit log
  then holds an announcement closed as `outcome_unknown`. Delete the user
  in Home Assistant, then start the App again.
- **Home Assistant does not answer** while the user is created. The App stops
  after two minutes; the log says so. Start it again.
- **Core refuses the stored credential**, for example because the refresh
  token was revoked. Delete the user in Home Assistant and the file
  `core-credential.json`, then start the App again.

## What to know

- The user is an administrator. What an MCP client may do is limited by
  the owner's rules in ha-airlock (`docs/rules.md`), not by Home
  Assistant's permissions.
- The refresh token is in the App's data directory and therefore in
  backups of the App.
- Removing the App does not remove the user. Delete it yourself, under
  **Settings → People → Users**; with it the refresh token ends, in every
  backup too.
- You can revoke the token at any time in Home Assistant, in the user's
  profile; ha-airlock then stops as described above.
- No MCP tool can create, change or delete a user or a token. Creating
  this one user is part of the App's start and takes no input from a
  client.

## Where this was seen working

On Home Assistant OS 18.4 with Supervisor 2026.11.0 and Core 2026.11.1:
the first start created the user, the logbook entry and the notification;
the second start reused the credential; and with a user of the same name
already present the App stopped without creating anything.

With 0.108.0 on the test instance, a reinstall beside the old user
stopped with the notification naming that user's id; deleting the user,
or restoring the App's backup, let the next start through, and that start
took the notification away
([ADR 0041, *Measured*](adr/0041-a-leftover-user-is-named-not-replaced.md#measured)).

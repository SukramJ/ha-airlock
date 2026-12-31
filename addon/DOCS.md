# ha-airlock

An MCP server for Home Assistant that treats the AI assistant as
untrusted: every tool call is decided by your rules, a risky one waits
for your approval in the sidebar, credentials are redacted, and every
call is recorded in a hash-chained audit log. The full documentation is
at <https://github.com/SukramJ/ha-airlock/tree/main/docs>.

## Installing

Add the repository under **Settings → Apps → App store → Repositories**:

```
https://github.com/SukramJ/ha-airlock
```

The Supervisor finds the App in the folder `addon/` and pulls its
released image for your device's architecture; it builds nothing. The
address is part of the App's identity: an App added under another
address is another App, with its own, empty data.

After installing, open the sidebar page **ha-airlock**. It shows the
rules in force, the applications that asked to connect, the calls that
wait for you, and the audit log. On its first start the App creates its
own Home Assistant user (`ha-airlock`), local only and in Core's
administrators' group, which the diagnostic commands and event
subscriptions it reads require; what reaches a client is decided by
your rules, not by that group.

## Connecting a client

ha-airlock speaks to MCP clients over HTTPS only, through a reverse
proxy you control:

1. In the App's **Network** settings, publish port `8443`.
2. Point your proxy's hostname at that port, plain HTTP, with the `Host`
   header passed on unchanged.
3. In the App's **Configuration**, set `public_url` to the HTTPS origin,
   for example `https://airlock.example.org`, and restart the App.

The client connects to `public_url` followed by `/mcp`. Each client is
admitted only after you approve it on the sidebar page, under a profile:
`local`, or `remote`, which reaches far less
([connecting a client](https://github.com/SukramJ/ha-airlock/blob/main/docs/connecting-a-client.md)).

## What the App can reach

- Core, as its own user, and the Supervisor with the default role.
- Home Assistant's configuration folder, read-only. A floor in code and
  the App's AppArmor profile keep `secrets.yaml` and `.storage/` out of
  every result.
- Its data folder, the only one it writes: the audit log, the rules, the
  journal of changes and its Core credential.
- The internet only to fetch an OAuth client's metadata document.

The AppArmor profile is an allow-list. The page shows the label the
kernel confines the server to and warns when it is not enforced. Leave
the App's protection mode on.

## Checking what you run

Each release image is built by the repository's release workflow and
carries GitHub's provenance attestation. To check the image your device
runs, take its digest from `docker image inspect --format '{{index .RepoDigests 0}}'`
on the host and run:

```
gh attestation verify oci://ghcr.io/sukramj/ha-airlock-amd64@sha256:<digest> \
  --repo SukramJ/ha-airlock \
  --signer-workflow SukramJ/ha-airlock/.github/workflows/release.yml
```

The last line holds the check to the release workflow, which publishes
only a tag that `main` holds.

(`ha-airlock-aarch64` on a 64-bit ARM device.) The Supervisor itself
checks no signature, and `addon/config.yaml` names a version, not a
digest.

The audit log is `/data/audit.jsonl`, and from 16 MiB on further files in
`/data/audit`. The page lists them, and there you can remove the oldest;
what is still in force stays. `ha-airlock audit verify` checks the chain; its format only grows from the first release on, so a later
release reads every line an earlier one wrote
([audit log](https://github.com/SukramJ/ha-airlock/blob/main/docs/audit-log.md)).

## Backups

The App keeps running while a backup copies its data folder: an
automatic backup, one you start and one an assistant starts with
`backup_create` alike. Before the copy, the App writes a snapshot of its
stores and of where its audit log stands, at one instant. When a backup
is restored, the App starts from that instant: what it wrote during the
copy is set aside in a folder `set-aside-after-<n>` of its data folder,
never deleted, and the audit log records the restore as
`data_restored`. A backup taken while the App is stopped holds its files
as they are
([ADR 0047](https://github.com/SukramJ/ha-airlock/blob/main/docs/adr/0047-the-app-is-backed-up-running-through-a-snapshot.md)).

A restore ends the access of every application, because one you revoked
after the backup would be back with it: approve again those you still use.
The rules, the audit log and whether tool calls are halted are the
backup's; the page says so until you acknowledge it
([ADR 0051](https://github.com/SukramJ/ha-airlock/blob/main/docs/adr/0051-a-folder-without-the-marker-was-restored.md)).
An App restored from a backup taken while it was stopped stays stopped
until you start it.

## Removing the App

Uninstalling the App does not remove its Home Assistant user: the App is not
told that it is uninstalled, and the user is an administrator. After
uninstalling:

1. In Home Assistant, open **Settings → People → Users** and delete the user
   `ha-airlock`. This also ends the credential the App kept for it, which
   is in every backup of the App. If you mean to restore such a backup
   later, keep the user, or the restored App does not start.
2. Take the port and the hostname out of your reverse proxy.
3. Remove the connection in the applications you approved. Their access
   ended with the App.

What else stays: backups that hold the App's data, with its audit log; the
App's own configuration folder, unless you had it deleted too; what
was changed in Home Assistant through ha-airlock, such as helpers, scenes and
dashboards; and the entries it left in Home Assistant's logbook.

If you install the App again while the user still exists, it does not start
and names the user to delete.

## Updating and going back

An update keeps the data folder. Going back to an older release works as
long as the newer one has written no line of a newer audit format; if it
has, the older server does not start and says so. Restore the backup
the Supervisor took before the update, or move the log aside, `audit.jsonl`
and the folder `audit`, to start a new chain.

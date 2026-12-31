# Connecting an MCP client

ha-airlock gives an MCP client access to Home Assistant only after you
approved that client in Home Assistant. This page describes what you set
up and what happens.

So far ha-airlock offers tools that read and diagnose only; `tools.md`
lists them.

## What you need

- A reverse proxy that serves HTTPS and that you control — the one that
  already serves your Home Assistant will do.
- A hostname for ha-airlock on that proxy, for example
  `airlock.example.org`.

ha-airlock does not speak HTTPS itself, and it does not work without it:
the MCP specification requires an authorization server to be served over
HTTPS.

## Setting it up

1. In the App's **Network** settings, publish port `8443`. It is closed
   after installation.
2. Point your proxy's hostname at that port, plain HTTP. The proxy must
   pass the `Host` header on unchanged; ha-airlock answers only requests
   that name its public host.
3. In the App's **Configuration**, set `public_url` to the HTTPS origin,
   for example `https://airlock.example.org` — no path.
4. Restart the App.

Without a `public_url`, or with one that is not an HTTPS origin, the port
stays closed and the App's log says why.

The address a client connects to is `public_url` followed by `/mcp`.

## When a client cannot connect

The App's log has a line `public request` with the method, the path and the
status of a request that reached port `8443`:

- **No line at all**: most likely the request did not reach ha-airlock. Look
  at the DNS name, the proxy and the published port. A client that runs on
  the internet needs a name that leads to a public address. A proxy that
  speaks HTTPS to the port, which is plain HTTP, leaves no line either, nor
  does a request while the App stops.
- **`status=421`**: the proxy did not pass the `Host` header on, or
  `public_url` names another host.
- **`path=/mcp status=401`**: a request without a valid access token. The
  first request of a new client is answered like this; requests to
  `/.well-known/…` and `/oauth/authorize` should follow.
- **`path=/oauth/authorize` with a `reason`**: a request for access that was
  refused before you saw it. The line says why and names the host the
  application identifies itself by, and nothing else of the request.
- **`path=/oauth/token status=429`**: the application renews its access more
  than five times a minute. It is asked to wait; its access stays.
- **`path=other`**: a path ha-airlock does not serve. The log does not repeat
  what was asked for, and names no address and no host.

A refused request for access is explained in the browser window, on
ha-airlock's own page. Only an application on the same computer is told
instead: before you have decided, ha-airlock sends nobody on to an address
elsewhere.

Requests to `/mcp` and to the waiting page that succeed leave no line; tool
calls are in the [audit log](audit-log.md). Each path is limited to ten lines
a minute for each status. A line then says that further requests answered like
this are not logged, and the next one answered like this after that minute adds
how many there were. Anyone can send requests to a public port: while someone
floods it, a refusal of your own client with the same status may be only in
that count.

## Approving a client

1. Add the MCP address to your client. It opens a browser window.
2. The window shows **Waiting for approval** (in German **Warten auf
   Freigabe**, when the browser asks for German first) and a code such as
   `K7QM-2XHD`.
3. In Home Assistant, open **ha-airlock** in the sidebar. The view
   **Applications** lists the request under
   "Waiting for your approval" with the code, the application's name and its whole id, the
   host that identifies it, the host its answer goes to, and how long it
   has waited. It reads the list again every ten seconds.
4. Compare the code. Choose a profile and approve, or deny. **Approve**
   stays disabled until a profile is chosen.
5. The waiting window continues on its own.

Approve only a request you started yourself a moment ago. Someone else can
start a request and try to get you to approve it; the code and the hosts
shown are how you tell.

A request waits ten minutes. At most ten requests of one application wait at a
time, and fifty in all; a further one is refused until you deny one or one
runs out. Only a Home Assistant administrator can open
the page. The card reads the requests from `api/v1/clients/waiting` and
sends the code, the decision and the profile to `api/v1/clients/decide`;
a request that no longer waits (decided already, or expired) is answered
with an error, and nothing is decided. The decision is recorded in the
audit log as `client_approved` or `client_denied`, with the
administrator who took it.

## Profiles

A profile is a name the owner's rules can apply to (`docs/rules.md`). You
assign it when you approve: `local` or `remote`. The rules a first start
creates let every local client read and diagnose, and nothing else.

A client of the `remote` profile is decided only by rules that name the
profile `remote` or the client: a rule for every client does not reach
it, so after the first start it is refused every call until you add such
a rule (`docs/rules.md`, ADR 0023).

Some things no rule opens to a client of the `remote` profile: a change
of configuration, a system action, a read of Home Assistant's
configuration files, a raw log, the control of what the lock minimum
guards (a lock, an alarm panel, a garage, door or gate cover, a gas valve,
a setting or a button of a device that holds one, the switch one is made of, a text in password mode), and any
entity that tells
where someone is — a device tracker, a person, a zone, a sensor of the
proximity integration — named, listed, in its history or as the cause of
a logbook entry; in every other result the keys that state where someone
is are redacted (`docs/rules.md`, ADR 0023).

The page says so where it matters: the approval form states it when you
choose `remote`, and the list of approved applications marks a grant of
the `remote` profile that no rule in force opens anything to — every
call it makes is refused until you add one.

The policy file `policy.json` of earlier versions is not read any more; if
one is left in the App's configuration folder or data directory, the
page says so above every view until you remove it.

## Revoking

The view **Applications** lists every grant under "Approved", newest
first: the application, its profile, when it was approved and when it was
last used. An application approved twice has two grants, each listed and
revoked on its own. **Revoke access**, confirmed with **Revoke**, ends
that grant's access at once: its tokens stop working. The audit log
records `grant_revoked` with "revoked by user" and the administrator's
Home Assistant user id; its `arguments` name the grant. The access ends
even if that record cannot be written. If the revocation cannot be
recorded or the grants cannot be saved, the page says so. A grant whose
revocation is on record is not loaded again, even where the saved grants
still hold it; only where neither could be written can a restart bring it
back. The card reads the grants from `api/v1/clients`
and revokes through `api/v1/clients/revoke`.

The audit log records `grant_issued` when an approved application receives its
access. Its `arguments` name the grant, as those of `grant_revoked` do.

Access is given for one address. **After you change `public_url`, approve the
applications again**: what was approved for the earlier address is refused.
It stays listed until you revoke it or thirty days have passed, and works
again if you change the address back.

Access also ends by itself when an application has not used it for thirty
days, which the audit log records as `grant_revoked` with "not used for 30
days", and for every application when ha-airlock's data was restored from a
backup (ADR 0051): one you revoked after the backup would otherwise be back
with it. The page then says so, with the time, until an administrator
presses **I have checked it**: approve the applications you still use, and
check the rules, which are the backup's. The audit log records
`data_restored`, a `grant_revoked` for each grant and
`restore_acknowledged`. The same happens once on an update from a version
before 0.112.0, and when the audit log was moved aside or removed (ADR
0053), because which applications had been revoked was known to it.

## What a client receives, and what is recorded

- Every result is wrapped with a notice that it is untrusted data from
  Home Assistant.
- Passwords, tokens, keys, codes and coordinates are removed from
  results, for a local client too: values of keys with such names, text
  that has the shape of a credential, and a pair of coordinates under any
  key (`docs/rules.md` says what counts as one). This catches what logs and diagnostics commonly contain; it
  is not a proof that nothing sensitive is left.
- Every call — allowed, refused or failed — is a record in the audit log
  (`docs/audit-log.md`), with the client, the tool, the redacted
  arguments, the decision and a hash of the result. A call that writes
  is two: announced before it is made, then its outcome. Approvals, denials,
  the access issued and its end are records too.
- Switching something needs more than access: see
  `docs/approving-actions.md`.
- If a call cannot be recorded, its result is not returned.

## What ha-airlock connects to on the internet

An application identifies itself by an HTTPS address at which it publishes
a small document about itself. ha-airlock fetches that document when the
application asks for access. It fetches from public addresses only, over
HTTPS on port 443, without following redirects, and keeps an accepted
document for five minutes.

The document is refused if you could misread what it shows: a host with
letters outside ASCII (an international name must be given in its `xn--`
form), a name of more than 100 characters, or one with characters that are
not seen. Applications you approved before go on working.

An application that can only register itself dynamically (OAuth Dynamic
Client Registration) cannot connect.

## Stopping everything

The sidebar page has a kill switch, at the top of the page. **Halt all
tool calls** makes ha-airlock refuse every tool call of every application at
once, until you release it; **Release** asks for a second press. The state
survives a restart of the App. It comes back engaged also when its flag
file, `/data/halted`, was lost, as long as the audit log records it
engaged: the flag is written again at start. Deleting `/data/halted` by
hand therefore does not release it; release it on the page
([ADR 0014](adr/0014-the-audit-lock-is-the-data-directorys-lock.md)).
Halting works even if it cannot be written to
the audit log; releasing does not, and the page then says the switch is
still engaged. Both are recorded in the audit log with the Home Assistant
user who pressed.

A call that is already under way when you halt is stopped before it sends
Home Assistant its first write; so it is when you revoke the application's
access or change the rules. A write that has begun is finished, because half a
write is worse: a dashboard, for example, is created and then filled. The
audit log says why a call was stopped.

## How many calls an application may make

Each approved application may make a number of tool calls per minute: 60
with the `local` profile, 30 with `remote`. Calls that are refused count
too, also while tool calls are halted, and so does each time it asks for the
list of tools. Beyond that number a call is refused
(`rate_limited`), and an application that keeps calling, as many times
again, loses its access: every approval it has ends, the audit log records
`grant_revoked` with "kept calling after its allowance was spent", and you
approve it again if you want it back (ADR 0052). The numbers cannot be
changed in this version.

One request carries one message of at most 1 MiB and has 30 seconds to arrive;
ha-airlock closes the connection of one that takes longer. Several messages in
one request (a JSON-RPC batch) are refused.

## Clients this was tried with

- **Claude Code** (2.1.323): `claude mcp add --transport http ha-airlock
  https://<your address>/mcp`, then `claude mcp login ha-airlock` in a
  terminal, or `/mcp` in a session started after the server was added.
  It identifies itself with a metadata document, so nothing has to be
  registered beforehand.

No other client has been tried.

## Not there yet

- Tools that change the system or files, and most kinds of
  configuration: helpers, areas, labels and the entity registry can be
  changed, see `docs/changing-configuration.md`. What exists today is in
  `docs/tools.md`.

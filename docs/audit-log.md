# The audit log

ha-airlock records what it does in one file, one JSON line per event. Each
line is tied to the line before it by a hash, so a change to the file shows
when the file is checked.

The server writes it: every tool call, refused ones included, every
approval, denial and revocation of an application, every use of the kill
switch, and the creation of ha-airlock's own Home Assistant user. In the
App the file is `/data/audit.jsonl`, and once that has grown, further
files beside it ([segments](#segments)).

## Format

```json
{"hash":"9f2c…","entry":{"seq":2,"prev":"41ab…","time":"2026-11-12T18:00:00.123Z","event":"tool_call","client":"…","tool":"…","arguments":{},"decision":"allow"}}
```

- `entry.seq` counts the lines from 1.
- `entry.prev` is the `hash` of the line before; the first line carries 64
  zeros.
- `hash` is the SHA-256, in hex, of the bytes of `entry` exactly as they
  stand in the file.
- `entry.time` is when the line was written, in UTC.
- The other fields of `entry` describe the event: `event`, `client`,
  `tool`, `arguments`, `decision`, `rules` (the ids of the owner's rules
  that set the effect), `approver`, `diff`, `result`, `facts` (what the
  server read of Home Assistant for the approval's sentence and bound
  the approval to, as recorded after redaction; read it as a whole, its
  inner form is not part of the format), `duration_ms`, `omitted`, `omitted_by`, `files`,
  `rules_hash`, `phase`, `intent`, `session` (the work session, below).
  Empty ones are left out.
- `arguments` are the call's arguments as the application sent them,
  with credentials replaced by `[redacted]`: the values of keys that
  name a password, a token, a secret, a key, a position or a default
  code, pairs of coordinates, and of the keys `code`, `pin` and a few names like them, at any
  depth. No tool takes a code as an argument, so such a call is refused;
  its record keeps the rest. Arguments that are not a JSON object are
  recorded as `"[not a JSON object]"`. More than 16 KiB of them are kept
  only on the `intent` of a write and on the records of an approval that
  was asked for (`action_…`); the call's own record then holds their size
  and hash, `{"omitted_bytes": …, "sha256": "…"}`, and a call beyond the limit
  of calls per minute (`rate_limited`) none.
- What became of a call that waited for you has a record of its own:
  `action_approved`, `action_denied`, `action_expired`, and
  `action_withdrawn` where tool calls were halted or the application's access
  was revoked before the call ran (ADR 0056). `result` holds the sentence you
  were shown or the reason, with credentials replaced.
- The name of a `tool` that does not exist is kept up to 128 bytes and a
  `client` up to 512, then their size and SHA-256. The `result` of a call that
  announced no write, a refusal or a read, is cut at 4 KiB, marked `(cut)`.
  These bounds count the bytes in the file, where one character can take six.
- `files` lists, in order, what a tool reading Home Assistant's
  configuration files listed and read ([`files.md`](./files.md)): each
  access has `op` (`list` or `read`) and `path`; a listing `shown` and
  `hidden`, a read `bytes`, `sha256` (of the bytes read, before
  redaction) and `redactions`. Never the content.
- A write can be recorded as a pair: first a record with `phase:
  "intent"` that announces it, with its arguments, then its outcome, a
  record whose `intent` is the `seq` of that announcement; the server
  writes the outcome with the announcement's client, tool and decision
  and without the arguments. The check reads only the pairing: an
  outcome names an announcement before it that no other outcome has
  closed; anything else breaks the chain. Records without `phase` and
  `intent`, as every record written before the pairing, stand alone;
  only an `outcome_unknown` must name an announcement.
- The server announces every write before it makes it (ADR 0012): a
  tool call that switches something or changes configuration is two
  records, the intent, written before anything is sent to Home Assistant
  or kept in the journal of changes, and its outcome. The outcome repeats
  the intent's fields, `facts` included, without the arguments, and adds
  the `result` and `duration_ms`; where the write was stopped after the
  intent, its `decision` says why (`undeclared_endpoint`,
  `restored_entry`). A tool of tier R0 is not announced and cannot
  write: a write it declared is refused as an undeclared endpoint. A write whose intent cannot be
  appended is not made: the call is one record whose `result` is
  `refused: the write could not be announced in the audit log`, and an
  approval it used is used up. A read, a refusal and a call waiting for
  approval stay one record. Creating ha-airlock's own Home Assistant
  user on the first start is announced the same way (`provisioning`,
  see `docs/own-user.md`). A change in the journal names its intent
  (`intent`). An outcome's `result` is cut at 64 KiB, marked `(cut)`;
  the log refuses an intent whose fields beside the arguments exceed
  1 MiB, so that every intent can be closed.
- An outcome with the event `outcome_unknown` and a result `unknown: …`
  closes a write whose outcome is not known: it went to Home Assistant
  and no answer came, so it may have been carried out (ADR 0016). The
  server appends it when a write's answer is lost — the call's deadline,
  a broken connection, or a stop that cut the call (the result then
  names "the server is stopping") — and when Home Assistant reports an
  error that does not say that nothing ran, such as one a service raises
  while it works. `error: …` means Home Assistant refused the write before
  anything ran, or it was never sent. A change whose answer was
  lost is kept in the journal as not confirmed, and can be undone; an
  undo whose answer was lost is an `outcome_unknown` too.
- An announcement without an outcome means the server stopped between
  the two. When the server (`ha-airlock serve`) starts again, before it
  writes or serves anything else, it appends for each one a record with the event
  `outcome_unknown` that names it: the write was announced, and what
  became of it is not known. A change in the journal whose announcement
  was closed so is listed as not confirmed. It is a finding, not a
  broken log; the server starts on it. A stop is one way there: a write
  still running when the stop closes the connections is ended, and is
  closed with its outcome before the server exits; only a write that
  does not end in time is left open (ADR 0015).
- `omitted` counts the items left out of a list; the `decision` of such
  a call is `filtered`. `omitted_by` counts the same items by why each
  was left out (ADR 0036): `rules` (the owner's rules, also for an item
  about no entity or about an App, which is shown only where no rule
  could leave anything out), `removed` (read from the entity registry,
  the entity had no entry when it was decided), `secret_state` (it
  carries the state of a text in password mode, or not known to be in
  text mode, or was caused by one), `cut` (a logbook entry from before
  the time its entity's recorded rows are read from, ADR 0049),
  `presence` (it tells where someone is, for a client of the remote
  profile), `unregistered` and `no_entity` (in a list that is decided
  whole, such as the logbook: about an entity the registry does not
  hold, or about none, for a client of the remote profile; a text the
  registry does not hold, for every client), `unplaced` (the entity's
  area or device is not in Home Assistant's registries) and `own_app`
  (ha-airlock's own App). An item is counted once, under the first
  cause found: a floor before the rules. Without an item left out
  neither field is written. Which items were left out is not
  recorded. A list for which no rule allows reading is not run: its
  `decision` is `deny`, its `result` `refused: no rule allows it`, and it
  carries no `omitted`.
- A call whose tool tried to send Home Assistant a command, a service or a REST
  path it does not declare (`docs/tools.md`) has the `decision`
  `undeclared_endpoint`, and its `result` names the request — also a
  write a plan tried to send, since a plan made before the approval only
  reads. The request did not reach Home Assistant, and nothing of the
  tool's answer was returned. Where requests within the declaration had
  gone out before, the `result` says so. A change whose write was refused this way is kept in the
  journal for undo wherever its object is known, since the tool may have
  written within its declaration first; the `result` then names the
  change. An undo refused for the same reason is an entry whose `result`
  begins with `not undone: refused:`: with `event` `change_not_undone`
  where its reading tried it, before anything was written, and
  `change_undo_failed` where its write did, which may have sent requests
  within the declaration first. A write of an undo that Home Assistant
  answered with an error is `change_undo_failed` too.
- An administrator forgetting an object Home Assistant no longer holds
  (`docs/changing-configuration.md`) is an entry with `event`
  `change_forgotten`, `decision` `forget`, the administrator as
  `approver` and a `result` naming the object and the changes forgotten.
  A forget the server refused after reading Home Assistant is
  `change_not_forgotten`, its `result` beginning with `not forgotten:`.
  One refused from the journal alone (unknown, undone, already forgotten,
  not the standing change) writes no entry.
- An administrator's undo and forget are announced before they act, as
  a tool call's write is: an intent with the `event` `change_undone` or
  `change_forgotten`, the administrator as `approver` and the change as
  its `arguments` (`{"change": "…"}`), written before anything is sent
  to Home Assistant or marked in the journal of changes, then its
  outcome naming it: `change_undone` or `change_undo_failed`,
  `change_forgotten` or `change_not_forgotten` where the journal
  refused the forget after it was announced. The journal's mark of the
  undo or the forget names the intent (`intent`). An undo or a forget
  whose intent cannot be appended does nothing: it is one record,
  `change_not_undone` or `change_not_forgotten`, whose `result` says it
  could not be announced, and the page says so: nothing was changed. An undo or a
  forget refused after reading Home Assistant stays one record, without
  `phase` or `intent`: nothing was written.
- A creation Home Assistant gave a deleted entity's registry entry back,
  or whose entry could not be read back, has the `decision`
  `restored_entry`. Its `result` begins `refused:`, names the fields that
  were not fresh, and says `taken back` or `NOT taken back:` with the
  reason, and the change (`docs/changing-configuration.md`). The
  take-back is a write of its own, announced inside the call's pair: an
  intent with `event` `change_undone`, `decision` `undo`, `approver`
  `ha-airlock` and the change as its `arguments` (`{"change": "…"}`),
  then its outcome, `change_undone` with `result` `ok: change … taken
  back`, or `change_undo_failed` with `not undone: change …:` and the
  reason. A take-back whose intent cannot be appended sends nothing; the
  call's `result` then says `NOT taken back: the take-back could not be
  announced in the audit log`.
- An entry with `event` `grant_issued` records that an approved
  application received its access, and one with `grant_revoked` that the
  access ended: revoked, ended by ha-airlock for the reason in `result`, or
  not used for thirty days. The `arguments` of both name the `grant`.
- An entry with `event` `rules` records a change to the owner's rules:
  `decision` is `created`, `applied`, `accepted` or `reset`, `approver`
  the administrator (empty for the set the first start creates), and
  `rules_hash` the SHA-256 of the rule file after the change
  (`docs/rules.md`).
- An entry with `event` `registry_opened` records an entity a change in
  Home Assistant's registries opened under the rules in force:
  `arguments` holds the entity, whether it is new, and each opening
  (client, profile, class, the effect before and now, the rules); `rules`
  the rules that decide it now, `rules_hash` the set. It is recorded once
  per state of the entity. `registry_acknowledged` records an
  administrator's acknowledgment: `arguments` names the entity and the
  state, `approver` the administrator. `registry_baseline` records a
  baseline taken whole, with the reason in `result` (`docs/rules.md`).
- An entry with `event` `entity_lineage` records that the record of
  entity ids, when each was first seen and last removed
  (`entity-lineage.json` in the App's data directory), was begun anew,
  with the reason in `result`: `no record was kept` at the first start,
  or `the record could not be read: …`, in which case the old file is
  kept beside it as `entity-lineage.json.unreadable` and nothing removed
  before this entry is known.
- An entry with `event` `dashboard_modes` records the url_paths of the
  dashboards learned as defined in YAML (`dashboard-modes.json`, ADR
  0048). With `result`, the record was begun anew, as for
  `entity_lineage` (`dashboard-modes.json.unreadable` for one that could
  not be read). With `arguments`, a reading changed it: `yaml` the
  url_paths it now holds, `after_core_start` whether the reading came
  after Core's start and replaced the record, or only added to it.
- A work session (`docs/changing-configuration.md`) is three records, each
  with its id in `session` and the application in `client`: `session_opened`,
  with the administrator as `approver` and the scope and the numbers as
  `arguments`; `session_ended`, whose `arguments` hold the `reason` (`time`,
  `idle`, `clock`, `administrator`, `denied`, `refused`, `kill_switch`,
  `rules`, `revoked`, `profile` or `restart`) and what was `used`, unless a
  restart ended it, with the administrator as `approver` where one ended it;
  and `session_reviewed`, with the administrator who acknowledged it. A call
  that ran under the session names it in `session`, on its intent and on its
  outcome; its `decision` stays the rules' `ask`, and its `approver` is the
  administrator who opened the session.
- An entry with `event` `tool_call` carries the `rules_hash` of the rule
  set the call was decided under, the one a what-if of the same call on
  the sidebar page names. The set is read once, when the call begins: a
  `rules` entry for a change made while the call ran can stand before the
  call's own entry, which still names the set it ran under. A call
  refused before the rules are read — `unauthenticated`, `halted`,
  `rate_limited`, `rules_broken` — carries none. An entry with `event`
  `change_undone`, `change_not_undone` or `change_undo_failed` carries it where the undo
  decided by the rules: the undo of a change to a label, while the rules
  can be read.

The file is created readable and writable by its owner only, and every line
is flushed to stable storage before the append returns.

The server also reads the log at start. The last `session_opened`,
`session_ended` and `session_reviewed` say whether a work session was open
when the server stopped, whose end is then recorded, and whether one still
waits for its review. The last `kill_switch` record
(decision `engaged` or `released`, `approver` the Home Assistant user who
pressed) decides with the flag file `/data/halted` whether the kill switch
starts engaged: either one saying engaged is enough, so a lost flag does
not release the switch
([ADR 0014](adr/0014-the-audit-lock-is-the-data-directorys-lock.md)).

## Segments

A file of the log that has reached 16 MiB is closed, and the log goes on
in a new one (ADR 0054). `audit.jsonl` stays the first file, the later
ones are `audit/<number>.jsonl`, named after their first record's number
in 20 digits. Numbers and hashes run on: the first line of a file names
the hash of the last line of the file before. A file is closed only while
no announced write is open, so a write and its outcome stand in one file.

Three events are the log's own, and their lines have `"v": 2`:

- `segment_closed` is a file's last line; `next` names the number the
  next file begins with. Nothing is appended behind it.
- `segment_opened` is a later file's first line. `standing` names the
  events carried over and whether the `last` record or `all` are,
  `carried` how many follow, `events` the events all files before hold,
  `unknown` the last 10,000 writes closed as `outcome_unknown`, and
  `after_stop` that a start opened the file, not a call.
- `carried` repeats, byte for byte, a record of an earlier file that is
  still in force: the kill switch, the rules, every ended approval, every
  restore and its acknowledgment. So what is in force does not depend on
  an old file still being there.

A start checks the newest file in full and that it goes on from the one
before; the others are checked once in the background. A finding there is
logged and does not stop the server, which appends to the newest file
only. Files that are gone are recorded as `segments_missing`. If
`audit.jsonl` holds a log of its own beside the files of another in
`audit/`, as after an update from an older version that was started on a
log moved aside, the server does not start and says so: move the older of
the two aside.

An administrator can remove the oldest files on the page. The server first
records it as `segments_removed`: `through`, the last record that goes,
`head`, the hash the log goes on from, how many `segments` and `bytes`, and
the administrator as `approver`; `missing` names records up to there that
were gone before, which the removal does not answer for. Then it deletes the files, the oldest
first; a start ends a removal that was cut short. Nothing is removed while
a backup is under way, by a start neither: the files then stay until a start
without one. Once the first file is gone, `audit.jsonl` holds
one line, `log_moved`: it is no record of the log, and tells an older version
that a newer one wrote it. The check of the folder accepts what is gone
when the record names it, and that the log goes on from `head`. Copies of
removed files can still be checked one by one.

## One writer

One ha-airlock process appends to a log
([ADR 0013](adr/0013-one-process-appends-to-an-audit-log.md)). Opening
the log takes an exclusive lock on `audit.jsonl` and on the file it
appends to, held until the process ends. A second server, or `ha-airlock provision`, on the same data
directory is refused before it writes, logs `the audit log is in use`
and exits with status 1. `audit verify` and the sidebar page read
without the lock and work beside a running server. The lock is held by
the kernel: after a crash or a kill nothing has to be removed, and the
next start opens the log. A filesystem that does not take the lock
stops the server at start.

An entry larger than about 4 MB encoded is refused rather than written:
the check reads lines up to that size, and a longer one would make the
whole log fail it.

## The format only grows

From the first release on, the format of a line is kept (ADR 0037): the
envelope `{"hash","entry"}`, the hash, `seq`, `prev`, `time`, the pairing
of an announcement and its outcome, and every field's name and meaning.
A later version may add fields that can be left out, events, decisions
and `omitted_by` keys; it never renames, removes or retypes one. A
reader that ignores fields it does not know reads every later line. The
text of `result` is for a person and may change.

A line may carry `entry.v`, its format. Without it a line is format 1,
which is every line but the three of [segments](#segments). A version is raised only for a line
an older server could not read. The chain is the same in every format,
so an older server checks it through every line, a newer one included,
and leaves to the newer server only what such a line holds and the
pairing from it on. A changed line stays a break whatever its `v` says:
the hash has no key, so a `v` proves nothing about who wrote the line.

## Checking a log

```sh
ha-airlock audit verify /path/to/data
ha-airlock audit verify /path/to/data/audit.jsonl
```

checks the whole log in a folder, or one file of it. For a folder it also
checks that each file goes on from the one before, that what a file
carries over is what the earlier ones hold, and that none is missing,
which exits with status 1. A single later file is checked from its own
first line on, and the output says so. The check prints `ok: N records, head H` and exits with status 0, or names the first
line that does not fit and exits with status 1. A log whose chain holds
but that records writes without a known outcome — closed as
`outcome_unknown`, because no answer came or at a start, or still
open — prints `chain holds: N
records, head H; writes without a known outcome: closed as unknown …;
still open …` with their sequence numbers and exits with status 3. On a
running server an announcement may still be open because its write is
under way. A log that holds a line of a newer format than this server
reads, and whose chain holds to its end, prints which line is the first
newer one and exits with status 4; the ha-airlock that wrote it checks
what the newer lines hold. A wrong
invocation exits with status 2.

The server runs the same check when it opens the log and refuses to append
to a log that fails it, or that a newer ha-airlock wrote: it does not
start and says so.

When a write or a sync of the log fails while the server runs, the
server no longer knows whether the line reached the file. It then takes
no more entries until it restarts: no write is made, since none can be
announced, every tool call's result is withheld and the client is told
to stop and name it to the administrator, an undo or a forget on the
page says that a restart is needed, the server's log says
so once, and the page shows the log as broken, naming the failure. At
the restart the log is read again; a line that reached the
file whole is part of the chain, and an announcement among them is
closed as `outcome_unknown`.

A write that fails, as on a full disk, can leave part of its line. The
running server takes that part back at once: it knows how long the file
was before and which bytes it wrote, and it had confirmed the line to
nobody. Free some space and restart, and the log goes on after the last
confirmed record. The server's log shows when the part could not be taken
back; then it stays.

A start never does this. It cannot know who tore a line, so an incomplete
last line fails its check, and the server does not start on it: a start
that cut lines off its own log would let whoever can tear a line remove
one. Restore the log from a copy or cut the incomplete last line by hand,
then start the server.

Moving the whole log aside, `audit.jsonl` and the folder `audit`, begins a new chain, and costs what only the old
one knew (ADR 0053). The start records `data_restored` with `"log_begun":
true`, ends the access of every application, and shows it on the page. The
recorded history of entities from before that start is not given out any
more (external statistics and logbook entries that name no entity of their
own still are), and every tool call is refused until you accept or reset the
rules on the page, unless `rules.json` is gone too: then the first start's
rules are in force again. If tool calls were halted and the file `halted` is missing, only the
old log knew it: check the switch on the page.

## Reading the log in Home Assistant

The ha-airlock page in Home Assistant shows the log under **Activity →
Audit log**, to administrators only: newest first, 25 at a time (50 or
200 on request), with "Newer" and "Older" to page through it. A search
reads the records' text, arguments included; filters by decision,
client, tool, event and rule take several values each and show how many
records each value would find. Once the log is in several files, a page is
read from the newest and from older ones as far as it needs, at most four;
a page also ends where records are missing. Its counts say which records
they speak of, and "Older" goes on in the files
before, also where a filter found nothing in these: the page then names the
records it searched. A list below the
chain's state names each file with its records, its size and whether it was
checked, is broken, was removed or is missing; there the oldest ones can be
removed. A notice above every view, and a line in the App's log, say when the
log takes more than 1 GiB, or less than 1 GiB is free on its disk; both are
looked at when the server starts and every 15 minutes. A filter can be saved under a name; saved
filters belong to the administrator who saved them, and the page's
address carries the filter, so a link opens the same view. Times are shown in the browser's time zone, the UTC time
the log holds when the pointer rests on one. Arguments longer than 400 characters are
shortened on the page; the file holds them in full. What cannot be seen, or
turns the text around it, is shown as its escape. An announced write
is two rows: the intent, named as an announcement ("Undo announced") and
never with the words of a done write, says which record holds its
outcome, or that none does yet; the outcome says which record announced
it and shows the arguments it was announced with. Below the chain's
state the page warns of every write whose outcome is not known
(`outcome_unknown`), with a link to those records, and notes the writes
announced without an outcome yet; on a running server such a write may
still be in flight. A list the rules
filtered shows its count beside the decision, and the count by cause:
"filtered · 3 omitted (1 by the rules, 2 password)";
the rules that set a decision are named below it. A record of a file
tool names, under "Configuration files", each file it read with its
size, the values redacted and the SHA-256, and each folder it listed
with what was shown and hidden; the search finds it by the file's path
or the hash.

The page reads the same records as JSON from `api/v1/audit`, newest
first, in the shape every list of the page answers in: `items`, `total`,
`next`, `facets` and `facets_cut`, how many values a facet left out beyond
its 100 most frequent, beside `verified` and `broken`. `first` and `last`
name the records it was read from; what is said below of the whole log
holds for these once the log is in several files, and `segments` then lists
the files. A `carried` line has the record it repeats in `carried`. `?limit=` sets the
records of one page (25 when it names none, at most 200); `?after=N`
returns the ones older than record `N`, and `next` names the `N` of the
next page (absent on the last). `?decision=`, `?client=`, `?tool=`,
`?event=` and `?rule=` select by a field; each may be repeated, and a
record with any of the values is selected, while different fields must
all select it. `?q=` selects the records whose text holds it, letter case
aside: the event, client, tool, decision, rules, approver, session, result, the
paths and hashes of the files read, and the arguments as they were
written (redacted before). `total` counts every
record of the log the request selects, whatever the page; `facets` counts
the records of the whole log by decision, client, tool, event and rule,
each leaving out its own selection, so it shows what choosing another
value would find. The whole chain is checked whatever the filter: a break
is reported even when the filter selects none of the records around it.
Each record holds `seq`, `time`, `hash` and the fields of `entry` above,
in full. A record that is half of a write also holds `pair`, the other
half: on an outcome its intent's `seq`, `time`, `event` and `arguments`
(the outcome does not repeat them), on an intent its outcome's `seq`,
`time` and `event`; an intent no outcome closes yet has none. The pair is
named whatever the page and the filter, so a write split by either says
where its other half is. `open` lists, for the whole log, the intents no
outcome closes yet (`seq`, `time`, `event`, `client`, `tool`), and
`unknown` the intents closed as `outcome_unknown`; both are absent when
empty and on a broken chain. `?announcements=hide` leaves out the
intents, in `total` and `facets` too, so each write is selected once, by
its outcome, read as the whole write: a search finds it by the arguments
its intent holds, and an `outcome_unknown` is selected under the event
its intent was announced under, so `?event=tool_call&announcements=hide`
counts every tool call that wrote, its outcome known or not. An intent
no outcome closes yet is left out. The overview's count of tool calls
and its latest records use it; the page's list shows it as the filter
"each write once", removable on its own. Any other value of `announcements`, or
more than one, is refused. The route answers only an administrator, through Ingress, with
the token the page carries.

Every time the page is opened the server checks the chain of the files it
reads, and
compares the end of the file with the last line it wrote itself. So while
the server runs, the page also reports lines cut off the end of the file,
which the check of a file alone cannot. The comparison value lives in the
server's memory: it does not survive a restart, and it does not help
against someone who can change the running server.

If the log is not intact the page says so, names the place, and shows the
records before it.

## What the check shows, and what it does not

It shows that a line was changed, removed, inserted or moved, that the
last line was written incompletely, and that an outcome names a record
that is not an open announcement: one that is no announcement, a later
one, or one already closed. It also shows that something stands in a line
beside its hash and its entry: a key added there, or `entry` given twice,
which no hash covers.

It does not show that whole lines were cut off the end of the newest
file, or that this file was removed: the shorter log is still a valid
chain. And whoever can write the file can rewrite all of it
with fresh hashes. To notice either, compare the `head` the check prints
with a value noted earlier somewhere the writer of the file cannot reach.

A crash or a power cut while a line is being written leaves an incomplete
last line: the process that could take it back is gone. The
check reports it and the server does not start on that log; there is no
repair command yet.

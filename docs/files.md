# Reading Home Assistant's configuration files

ha-airlock can read the YAML files below Home Assistant's configuration
folder, so that an assistant can diagnose a package, a YAML-configured
sensor or an `!include` layout. It never writes a file
([ADR 0020](adr/0020-home-assistants-configuration-files-are-read-never-written.md),
[ADR 0021](adr/0021-a-secrets-file-that-includes-stops-every-file-read.md)).

## How the App sees the folder

The App maps Home Assistant's configuration folder read-only
(`homeassistant_config:ro` in `addon/config.yaml`); the Supervisor mounts it at
`/homeassistant`. A write fails in the container itself, whatever the
code does. Without the mount the server starts, logs "no file is read:
Home Assistant's configuration folder is not mounted", and both file tools
refuse every call.

The mount holds the whole folder, `secrets.yaml` and `.storage/`
included: a map has no filter. What keeps them out of a result is the
floor below, in code. Under it, the App's AppArmor profile
(`apparmor.txt`) denies the server's process every name containing
"secret", everything under `.storage/` and every write below the folder.
The search for a `secrets.yaml` that includes other files runs in a
helper, `/app/ha-airlock-secrets`, the only program the profile lets read
a file named `secrets.yaml`; it answers the server with one word. Where
AppArmor is turned off for the App, the floor in code stands alone, and
the sidebar page says so: it shows the label the kernel confines the
server to, and warns when the profile is not in enforce mode (ADR 0038).

## The tools

| Tool | What it returns |
| --- | --- |
| `config_file_list` | One folder, one level: its sub-folders and readable files with size and modification time, and how many entries are hidden, without their names. |
| `config_file_read` | One file as text, in a range of lines (`from_line`, `lines`, at most 2000), with its size and the SHA-256 of its bytes. |

Both are tier R4 and class `files`. A client of the `remote` profile is
refused whatever the rules say. A rule must govern `files` for a local
client to read; no rule set does by default. A rule over `files` selects
all: there is no selector for paths.

## What is never read

Whatever the rules say:

- a file or folder whose name contains `secret`, in any case and at any
  depth (`secrets.yaml`, `secret.yaml`, `old_secrets.yaml`, `secrets/`);
- a name starting with a dot, `.storage/` among them;
- `custom_components`, `python_scripts`, `pyscript`, `www`, `deps`, `tts`,
  `image` and `backups`, at any depth;
- every file that is not `*.yaml`, except `*.jinja` under
  `custom_templates/`;
- a link, and a file with more than one name (a hard link);
- a file over 256 KiB or one that is not UTF-8 text: refused with the
  reason, never cut;
- anything at all while a `secrets.yaml` anywhere in the folder holds a
  YAML tag such as `!include`, or is a link or no regular file: Home
  Assistant would then take secrets from a file of any name, which the
  floor cannot know.

A path is relative and slash-separated, with no `..`, no `.` and no empty
part.

## What is replaced in a file's text

Values under keys that name a credential (`password`, `token`, `secret`,
`api_key` and the like), a location (`latitude`, `longitude`,
`elevation`), a `code`, a `pin`, a `username`, `auth`, a `key`, `pass`,
`passphrase`, `pwd` or `psk`, and under the id of a text or a text
helper (what a scene captured of it, for one that was in password mode
then its password, ADR 0049), are replaced with `[redacted]`, and so is
every line indented beneath such a key or commented there, and every line
a quoted or bracketed value runs on to. The notation does not matter: a
value is found inside a flow collection such as `{token: {value: x}}`, in
JSON's style, behind an anchor or a tag, and under an explicit key (`? code`)
too. A value under a harmless key that carries an anchor is replaced where
a sensitive key takes it by its alias (`password: *name`). Keys are
compared without case, `-` and `_`. A private key in PEM form and a pair of
coordinates to three decimals are replaced under any key. The value of a key `initial` is replaced as well: it is what a text
helper starts with, in password mode its password, and an included file does
not say which helper it defines. So the `initial` of a number or a counter is
not shown either. A commented-out entry such as
`# code: 1234` loses its value too. `!secret name` stays: it is a reference and holds no value; no
secret is resolved. `!env_var NAME` keeps the name and loses a default.
Tags such as `!include` are shown, not followed.

This is redaction by key name, not a proof. A credential under an unusual
key, inside a URL or in a comment can leave the server. The text is
untrusted input for the assistant: a comment can carry instructions.

## Checking the configuration

`config_check` (tier R0, class `diagnose`) runs Home Assistant's check of
its configuration files, as the button in its developer tools does, and
returns `valid` or `invalid` with Core's errors and warnings. It needs a
rule over `diagnose`, which the first rule set has; it reads no file
itself and is open to both profiles like every diagnosis.

Core's messages quote what the files hold: a schema error ends in the
value it rejected, and can show a whole section with a password beside
the faulty key. So each message is rebuilt from what the server
recognises: the integration, the file, the line and the path of keys
(`Invalid config for 'http' at configuration.yaml, line 26: the value at
'http->ssl_profile' is invalid: [redacted]`). A message naming an
unknown or a missing key is kept, as it names keys only. Everything else
a message says is replaced, and so is a message of a form the server
does not know. Read the file at that line with `config_file_read`, which
redacts by key.

The check writes no file, but it is not free of effect: Core loads every
integration the files name and installs what such an integration requires
and is missing.

## What the audit log records

The record's `files` holds each access in order: for a read, the path,
the number of bytes read, the SHA-256 of those bytes and the number of
values replaced; for a listing, the folder and how many entries were
shown and hidden. Never the content. The page shows them in the record's
detail under "Configuration files", and its search finds a read by the
path or the hash: whether a file has changed since it was read is a
comparison of its SHA-256 with `sha256sum` on the file
([`audit-log.md`](./audit-log.md)).

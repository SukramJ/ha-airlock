# Security Policy

## Supported versions

The latest release, the version `addon/config.yaml` names on `main`,
is supported; a fix is a new release, not a patch to an older one.
Reports against unreleased code on `main` are welcome too.

## Reporting a vulnerability

Do not file a public issue. Use GitHub's private vulnerability reporting:
<https://github.com/SukramJ/ha-airlock/security/advisories/new>.

## Threat model

The design's premise is in [`CONCEPT.md`](./CONCEPT.md) §2 and §5: the MCP
client is **untrusted**. A report that shows a client reaching Home
Assistant around the policy, a result leaving unredacted or unaudited, or an
approval being obtained or forged through the model's channel is in scope by
definition.

## The Apps beside it

The sidebar page is served to the Supervisor's address on Home Assistant's
internal App network, and ha-airlock talks to Core there, over plain HTTP
where Core serves no HTTPS. Another App on that network that can take the
Supervisor's address, or read the traffic, is not kept out by ha-airlock: the
Supervisor offers no proof that other Apps cannot read as well (ADR 0002,
*What the page knows the Supervisor by*). Install only Apps you trust.

## What the App can read

The App maps Home Assistant's configuration folder read-only. Its process
can read every file there, `secrets.yaml` and `.storage/auth` included;
it cannot write any. What keeps secrets, `.storage/`, code folders and
links out of a tool's result is a floor in code (`internal/hafiles`, the
only package that opens the folder) that no rule can open, a refusal of
every read while a `secrets.yaml` holds a YAML tag, and redaction by key
of what is read ([`docs/files.md`](./docs/files.md), ADR 0020 and 0021).
The App's AppArmor profile keeps the server's process itself out of
every name containing "secret", out of `.storage/` and from writing the
folder; one helper with no input may read files named `secrets.yaml`
(`apparmor.txt`, ADR 0020 decision 4). The profile is an allow-list
(ADR 0038): the process holds one capability, to read past a file's
mode, writes only its data folder and executes only that helper; the
sidebar page shows the label the kernel confines it to and warns when
it is not enforced. Its network rules are not enforced by every kernel.
A way past the profile — an execution, a write outside `/data`, a
capability — is in scope. A way past the floor — a path, a link, a name, an
`!include` that yields a secret or anything under `.storage/` — is in
scope.

Core's log records and its check of the configuration quote what the
owner configured, a value taken from `secrets.yaml` included. The server
rebuilds those messages from the forms it recognises (`redact.LogText`,
`redact.CheckConfig`): where an error stands leaves, the value does not.
Free text from every integration cannot be proven clean; a log message
that carries a configured value past this is in scope.

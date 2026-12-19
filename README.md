# ha-airlock

An MCP server for Home Assistant that puts **transparency and security**
ahead of feature breadth. It makes Home Assistant — Core, the Supervisor and
the installed Apps — available to an AI assistant, and treats that assistant
as untrusted: every tool call passes one chain.

```
Auth → Profile → Rules → (Approval) → Execution → Redaction → Audit
```

> **Status: first release, 0.105.1.** Add this repository,
> `https://github.com/SukramJ/ha-airlock`, to Home Assistant's App store
> ([`addon/DOCS.md`](./addon/DOCS.md)). The server runs as a Home
> Assistant App; its tools are listed in [`docs/tools.md`](./docs/tools.md).
> The design is in [`CONCEPT.md`](./CONCEPT.md), the decisions in
> [`docs/adr/`](./docs/adr/).

## What it does

- **Diagnose** Home Assistant comprehensively: states, logs, traces,
  repairs, integration diagnostics — redacted before they leave the house.
- **Control** released entities, **configure** automations and dashboards,
  **operate** Apps, backups and updates — each opened by the owner's rules.
- **Ask first.** Risky actions are approved out-of-band inside Home
  Assistant, never through the model's own channel.
- **Show everything.** An append-only, hash-chained audit log and a UI in
  the Home Assistant sidebar.
- **Stay small.** One static Go binary with a dependency set small enough to
  read.

## What the App can reach

What the App's container is given, whatever the rules allow a client:

- **Core**, as a user of its own: an administrator who may log in from
  local networks only ([`docs/own-user.md`](./docs/own-user.md)). Every
  tool call that reaches Core passes the gate and is confined to the
  endpoints its tool declares.
- **The Supervisor**, with the default role, to learn where Core listens
  and the App's own slug. Apps and updates are handled through Core, never
  through the Supervisor's API.
- **Home Assistant's configuration folder, read-only** (`homeassistant_config:ro`):
  the App can read every file in it, `secrets.yaml` and `.storage/`
  included, and cannot write any. The file tools read YAML only through a
  floor in code that refuses secrets, `.storage/`, code folders and links
  whatever the rules say, and only for a client of the `local` profile
  ([`docs/files.md`](./docs/files.md)). The App's AppArmor profile
  keeps the server's process itself out of every name containing
  "secret" and out of `.storage/`; only a small helper may read a
  `secrets.yaml`, to see whether it includes other files. The profile
  is an allow-list: the server writes only its data folder, executes
  only that helper and holds no capability but reading past a file's
  mode; the sidebar page shows whether it is in force (ADR 0038).
- **Its own configuration folder, read-only**, and its own data folder,
  where the audit log, the rules, the journal of changes and its Core
  credential are kept.

## Development

```sh
make setup   # pinned lint tooling
make ci      # build, vet, test, lint
```

Go 1.27+, no CGo. [`CLAUDE.md`](./CLAUDE.md) has the rules that govern
changes.

## Licence

Apache-2.0, see [`LICENSE`](./LICENSE) and [`NOTICE`](./NOTICE).
Contributions come under [`CLA.md`](./CLA.md).

ha-airlock is an independent project, not affiliated with or endorsed by
Home Assistant, the Open Home Foundation or Nabu Casa.

---

<sub>☕ Like this project? [GitHub Sponsors](https://github.com/sponsors/SukramJ) · [Ko-fi](https://ko-fi.com/sukramj) · [Buy Me a Coffee](https://buymeacoffee.com/sukramj)</sub>

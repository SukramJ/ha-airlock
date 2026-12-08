# ADR 0021 — The file floor after reading Home Assistant's YAML loader: names containing "secret", and no read while a secrets.yaml includes

Status: accepted, 2026-12-08. Supersedes decision 2 of
[ADR 0020](0020-home-assistants-configuration-files-are-read-never-written.md)
in two points and adds one to its decision 9; everything else of ADR 0020
stands. Decided by default (recommendation); `notes/decisions.md`.
The facts are from `annotatedyaml` 1.0.2, the YAML loader Core pins
(`pyproject.toml:36` @`7cabde12812`), read by Fable and measured in a
scratch folder (`notes/r4-files-plan.md` §2, U3). Paths `loader.py:N` and
`const.py:N` are of the package `annotatedyaml`.

## Context

ADR 0020 refused "a file named `secrets.yaml` at any depth" and left
open whether the loader finds secrets under another name or path.

- **Only `secrets.yaml` is opened for `!secret`** (`const.py:3`,
  `loader.py:77`). The lookup starts in the folder of the file that
  carries the tag and goes upward to the configuration folder; the first
  file that defines the name wins (`loader.py:51-71`, `:360`).
- **`secrets.yaml` is loaded with the full loader** (`loader.py:82`), so
  `!include` and the `!include_dir_*` tags work inside it
  (`loader.py:251`, `:369-379`). Measured: a `secrets.yaml` holding
  `!include priv/creds.yaml` served `!secret k` from `creds.yaml`; with
  `k` removed from `creds.yaml`, the secret was not defined. A file of any
  name can therefore hold the secrets, and a floor by name cannot know it.
- **`!env_var NAME default`** puts the variable's value into the loaded
  configuration; the raw text shows the name and, if given, a default
  (`loader.py:342-352`). The default can be a credential under any key.
- Copies of `secrets.yaml` under other names exist on the test instance
  (`secrets.yaml.pre-m11`, plan §6a), and other tools keep `secret.yaml`
  or a `secrets.yaml` of their own beside Home Assistant's (unverified).

## Decision

1. **A name containing `secret` is refused**, case ignored, as a file
   or as a folder, at any depth. This replaces "a file named
   `secrets.yaml` at any depth" and covers `secret.yaml`,
   `secrets-old.yaml`, `old_secrets.yaml` and a folder `secrets/`.
2. **No file is read while a `secrets.yaml` may include.** Before every
   read, every `secrets.yaml` below the root is searched; the read is
   refused with the reason where one
   - holds a tag (a `!` that starts a token) or a `%TAG` directive: a
     tag can be written escaped (`!%69nclude`) or through a handle, so
     the search refuses every tag, not the word `!include` alone; a `!`
     inside a word, as in a password, is no tag;
   - is a link, or no regular file: a link makes its target hold the
     secrets under the target's own name, and a FIFO would block the
     search (both measured in the review).

   The search does not parse: a tag in a comment counts. A search that
   cannot finish (more than 200 000 entries, a `secrets.yaml` over
   1 MiB, an error) refuses as well. A listing names no content and is
   not stopped.
3. **`!env_var` keeps its name, never its default.** `redact.YAML`
   replaces what follows the variable's name; `!env_var NAME` alone
   stays.

## Better than others, better than before, the right cut

- **Better than others.** A floor by name alone, as ADR 0020 had it,
  would have read the file a `secrets.yaml` includes. Whether ha-mcp or
  the editor Apps know this is unverified (their sources were not read).
- **Better than before.** The include gap is closed by measurement, not
  by assumption; the copies the test instance holds are refused.
- **The right cut.** Refusing every read while the gap exists is
  coarser than resolving the include targets, but it needs no YAML
  parser and cannot miss a target, which a resolver of `!include_dir_*`
  or of an escaped tag could. An owner who includes secrets keeps Home Assistant's own
  editors; the refusal says why.

## Unverified

- That other tools keep `secret.yaml` or their own `secrets.yaml` under
  the configuration folder (Fable, from memory). Where such a file
  includes Home Assistant's (`<<: !include ../secrets.yaml`, an ESPHome
  pattern, unverified), no file is read on that installation.

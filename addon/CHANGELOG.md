# Changelog

Changes to the **ha-airlock** App. The App's version is the project's
release; the project's
[CHANGELOG.md](https://github.com/SukramJ/ha-airlock/blob/main/CHANGELOG.md)
has the details.

## 0.108.0

- When a user `ha-airlock` that the App has no credential for stops its
  start, for example after the App was uninstalled and installed again,
  a notification in Home Assistant now names that user and says what to
  do: delete it, or restore the App's backup. The App still never
  deletes or takes over that user.

## 0.107.0

- A rule can name several clients or both profiles at once, so one
  rule serves, say, the local and the remote Claude. A remote client is
  still opened to only by a rule that names it or the profile `remote`.
  A rule set holding such a list is not read by an older version.

## 0.106.0

- Add the repository itself, `https://github.com/SukramJ/ha-airlock`:
  the App now lives in `addon/` and pulls its released image. An App
  installed from `#release` is another App; install this one in its
  place.
- The server is the same as 0.105.1's; `DOCS.md` now states that the
  App's own user is in Core's administrators' group.

## 0.105.1

- The release channel is written: 0.105.0 published its images but no
  channel. The same App as 0.105.0.

## 0.105.0

- The first release. The audit log's format only grows from here on
  (ADR 0037); the process runs under an AppArmor allow-list that the
  sidebar page shows (ADR 0038); one attested image per architecture.

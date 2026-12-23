# Measuring an unreleased build (runbook)

ADR 0043. Test instance only (`.ha-test.cred`). Run from the repository's
root, on a clean tree at the commit to measure. Files go to
`.measure/unreleased/` (ignored by git). A downloaded backup holds the
App's credentials and is deleted once it has been rewritten.

| Step | Command | Reads back |
| --- | --- | --- |
| 1 | `go run ./tools/measure build` | the image `ghcr.io/sukramj/ha-airlock-amd64:0.0.0-m.<sha12>`, saved locally, never pushed |
| 2 | `go run ./tools/measure backup` | B0's slug, the installed version, the rule set's hash |
| 3 | `go run ./tools/measure put` | the version the Supervisor holds and the binary's, which should both name the build, and the rule set's hash |
| 3' | `go run ./tools/measure put -fresh` | the same on an empty `/data`; first delete the Core user `ha-airlock`, or ADR 0041 stops the App (which is itself a control) |
| — | `go run ./tools/measure control` | the negative control: a version whose image exists nowhere, with no image carried. The App must not start |
| 4 | `go run ./tools/measure back` | B0 restored, both versions the release's; dismisses a `missing_image` the control left |
| 4' | `go run ./tools/measure back -core` | after a fresh run: Core's part of B0 too, which brings the user back. Waits for Core's restart and starts the App again |
| 5 | `go run ./tools/measure clean` | the uploaded backups and B0 deleted on the instance |

Notes:

- **`put` and `back` are restores** (ADR 0051): each ends every approval
  on the instance, records `data_restored`, and the page shows it until
  acknowledged. Approve the measuring client again after each.
- **Build again after every commit.** `put` names the version by HEAD
  and looks for the image of that version.
- **`put` refuses** a build whose `addon/config.yaml` or
  `addon/apparmor.txt` differs from the installed release's tag. The
  restore keeps the installed ones, so such a build is not performable
  this way (D7 of the plan).
- **`put -grow N`** makes the backup's audit log longer by N MiB before the
  restore, in the one file it is, as a release without segments would have
  left it. The records are appended through `internal/audit`, so the
  chain holds, and the backup's snapshot is taken anew behind them, so
  the restore sets nothing aside (`backup-snapshot/`, ADR 0047).
- **`put -of 0.0.0-m.<sha12>`** puts another build whose image is in
  `.measure/unreleased/`: a release built from its tag is the control for
  a grown log.
- **`put -hot-backup`** writes ADR 0047's four backup keys into the
  App's system configuration in `addon.json`, as ADR 0046's hand
  measurement wrote `backup: cold`: the hot backup is measured before the
  release that sets them in `addon/config.yaml`. Read by Fable at
  supervisor `e56442f`: a backup writes the App's data as its system
  part (`apps/app.py:1905-1910`), the restore validates it and stores it
  as the App's (`:1998`, `:2012-2014`, `apps/data.py:68`), `App.data` is
  that entry (`apps/app.py:592-594`), and `apps/model.py:533-550` reads
  `backup`, `backup_pre`, `backup_post` and `backup_exclude` from it.
- **The way back is `back`, never the store's update.** A build that grew
  a format leaves data the release cannot read. `auto_update` is off in
  the rewritten backup.
- **The audit log and the other data written by the build are gone after
  `back`.** The data is B0's. Read what the measurement needs before going
  back.
- **The images the build leaves in the instance's Docker** are not listed
  by the Supervisor's API, so whether they are removed is not measured.

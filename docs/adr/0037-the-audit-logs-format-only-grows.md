# ADR 0037 — The audit log's format only grows

Status: accepted, 2026-12-19; decision 4 amended the same day, before
any release, after Fable's read of #344 (a forged line could turn a
change into "newer"). The release and hardening slice
(`notes/release-hardening-plan.md`, decisions H1-H3). The owner chose
H1 (freeze the format as it is, it only grows) and a 0.x version for the
first tag (H4); H2 and H3 were decided by default as recommended. Lines
of this repository are of `946e69d` unless a commit is named.

## Context

The first tag puts the audit log into the hands of people who keep it:
a log written by one release is read by every later one, and by
whatever an owner builds on it. Until now the format changed with the
code; nothing in a line said which format it was.

- A line is `{"hash","entry"}`; the hash is the SHA-256 of the entry's
  bytes as written (`internal/audit/audit.go:5-10`). The entry holds
  `seq`, `prev`, `time` and the fields of `Entry`.
- The reader decodes with `json.Unmarshal` and ignores keys it does not
  know: a field added later verifies under an older server.
- The pairing of an announcement and its outcome (ADR 0012) refuses a
  `phase` it does not know as a break. A line a later server writes
  with a new phase would therefore read as *broken* to an older one,
  though nothing was changed.
- `facts` is the string the approval is bound to
  (`internal/gate/gate.go:2206-2207`).

Under 0.x, Semantic Versioning promises nothing (H4): the version
number does not carry this promise, so this ADR and
`docs/audit-log.md` do.

## Decision

1. **Frozen** from the first tag: the envelope, the hash, `seq`, `prev`,
   `time`, the pairing, and every field of `Entry` and `FileAccess` with
   its name, its JSON type and its meaning.
2. **It only grows.** A later version may add optional fields, events,
   decisions and `omitted_by` keys. It never renames, removes or
   retypes a field. The text of `result` is for a person and is not
   frozen.
3. **A format marker that costs nothing.** `entry.v` is the line's
   format; a line without it is format 1, which every line written so
   far is, and this server writes none (`audit.Format`). A version is
   raised only for a line an older server could not check.
4. **Newer is not broken, and a `v` proves nothing.** The chain, the
   hash, `seq` and `prev`, is checked through every line whatever its
   format: the hash has no key, so whoever can write the file can give a
   changed line a matching hash and any `v`. Only what a newer line
   holds, and the pairing from the first newer line on, are left to the
   server that wrote it. A log whose chain holds to its end and that
   holds a line of a higher `v` is `ErrNewer`; any break is `ErrBroken`,
   before or after a newer line. `audit verify` exits with status 4; the
   server does not start and says why, and leaves the log untouched. A
   running server, the log's one writer, reads a newer line in its own
   log as a break. A negative `v` is broken.
   **The envelope is checked as written.** A line must be
   `{"hash":"…","entry":…}` byte for byte, with the entry's bytes as they
   stand: a key added or repeated beside them is covered by no hash, so it
   is a break, at a start too. This refuses no log of an earlier version:
   every commit that wrote lines assembled them from these same bytes and
   the entry's own, never by an encoder, and logs written by the code of
   each tag from 0.105.0 to 0.118.1 and of six development versions from
   2026-11-29 on, with characters an encoder escapes, verify under
   this check. How an entry is encoded inside is not compared
   (`TestALineHoldsNothingBesideItsHashAndItsEntry`,
   `TestALineIsReadWhateverItsEntryHolds`).
5. **`facts` stays opaque** (H3): it is documented as what the approval
   was bound to, as recorded after redaction, read whole.
6. **The format is held by a golden file**, `internal/audit/testdata/
   format-1.jsonl`: one entry with every field, an announcement and its
   outcome, and one closed as `outcome_unknown` at a start; a test fails
   when a field of `Entry` or `FileAccess` is set by none of them. It must verify, and this server must write it byte for byte
   (`TestTheReleasedFormatVerifiesAndEncodesAsItDid`). The file changes
   only when the format grows, and its diff is the change reviewed.

## Consequences

- Existing logs stay valid without migration; the first release reads
  every line 0.x development versions wrote.
- An owner who downgrades after a newer format was written gets a
  server that does not start, with the reason, instead of one that
  calls a sound log broken. Moving the log aside starts a new chain.
- A later change that wants another shape (a typed `outcome`, `facts`
  as an object) adds a field beside the old one; the old one stays.
- Guards: `TestTheReleasedFormatVerifiesAndEncodesAsItDid`,
  `TestALineOfANewerFormatIsRefusedNotCalledBroken`,
  `TestALineOfFormatOneMayNameItsVersion`,
  `TestAChangedLineThatNamesANewerFormatIsBroken`,
  `TestANewerLineInAnOpenLogIsABreak`,
  `TestTheReleasedFormatSetsEveryField` (`internal/audit`);
  `TestAuditVerifyCommandTellsANewerLogFromABrokenOne`,
  `TestServedServerDoesNotStartOnANewerLog` (`cmd/ha-airlock`). Bite
  proofs: the tag `omitted_by` renamed turns the first red; the
  version check removed turns the second red (the line then reads as
  broken); the server's branch for a newer log removed turns the last
  red.

## Measured

Measured with the first release, 0.105.1, on 2026-12-19 (plan §4, M5):

- **An earlier log opens.** On the test instance (HAOS, amd64) the App
  of 0.101.0-dev, with its data directory of several days (audit log,
  credential, record of entity ids), was updated to 0.105.1 on the
  development channel: the server started on the same log, kept its
  user (`created=false`) and listened. The negative control is
  `TestServedServerDoesNotStartOnANewerLog`: on a log it cannot read,
  the server does not start.
- **Newer and broken are told apart by the released binary.** The
  published image `ghcr.io/sukramj/ha-airlock-aarch64:0.105.1`
  (`sha256:9b8b0f4c…`, attested) ran `audit verify` on three copies of
  `internal/audit/testdata/format-1.jsonl`: the copy as it is exits 3
  (the chain holds; the golden log holds one write closed as unknown,
  ADR 0012); with one line of `"v":2` appended under a valid hash it
  exits 4, "records_checked=6"; with one byte of that line changed it
  exits 1, "line 6: hash does not match the entry". Each copy is the
  others' control.
- **Not measured:** the two refusals on the test instance's own log of
  0.101.0-dev, which went with that App's data when the release App
  replaced it (M4); the golden log is the format that build wrote
  (`TestTheReleasedFormatVerifiesAndEncodesAsItDid`).

## Better than others, better than before, the right cut

- **Than others:** ha-mcp and Core's `mcp_server` keep no hash-chained
  log of their own and so make no promise about one (unverified: the
  comparison read is not done).
- **Than before:** a log of an older release stays readable by every
  later one by rule and by test, and a line of a newer release is told
  apart from a broken chain without hiding a change in it.
- **The split:** the marker costs no byte on any line written today and
  no migration; the rule sits in the package that writes the log, and
  the golden file holds it where a refactoring would break it.

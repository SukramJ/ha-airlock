# Plan: a list of clients in a rule

Planned by Fable on 2026-12-19 (owner chose the slice, see
[`decisions.md`](./decisions.md)); written here by the coordinating
session. Every code fact carries its `path:line` at `main` 0242fb7;
what is not read from source is labelled unverified.

No ADR gives a reason for "one client": ADR 0007 states "one approved
client" without one (`docs/adr/0007*.md:62-64`); ADR 0023 decision 7
requires only that a rule "name its profile or the client"
(`docs/adr/0023*.md:116-128`). The other ADRs grepped for "one client":
one unrelated hit (`0004:79`).

## Findings that shape the plan

- **The store re-encodes every applied text.** `Apply` runs `Check`,
  then `encode(set)` (`json.MarshalIndent`) and hashes those bytes
  (`internal/rulestore/rulestore.go:283-296, 304-324, 431-441, 474`).
  The Go marshaller fixes the stored bytes and the hash; the page's
  writer does not.
- **A file at rest is never rewritten.** `Open` hashes the file bytes
  against the last record (`rulestore.go:199-214`).
- **Rule text does not enter the audit log**: `record` appends only
  `RulesHash` (`rulestore.go:386`); ADR 0037 does not bind the rule
  file. *Unverified:* whether other audit entries carry rule ids.
- **A named client is matched by id only**: `applies` returns
  `c.Client == to.Client`, no profile check (`internal/rules/rules.go:243-245`).
  One id can hold grants in both profiles (`internal/panel/clients.go:79-85`,
  `cmd/ha-airlock/serve.go:928-941`), so naming it opens its remote
  grant too. Today's behaviour, within ADR 0023's wording.
- **The editor offers ids, not grants**: it de-duplicates by id
  (`web/src/components/airlock-rule-form.ts:214`); the owner does not
  see that ticking a client covers its remote grant too.
- **Profile and client together are refused** (`rules.go:743-744`).
- **Unknown fields are refused** (`rulestore.go:405`): an older binary
  reading a list fails to decode, so its store is broken and refuses
  every call (`rulestore.go:210-214`). *Inferred from the code, not run.*
- **The panel reads `r.Clients` only through `rules.Opens`**
  (`clients.go:101-102`); `draft.go:471`, `inforce.go:42`,
  `written.go:39-77`, `gate.go:377` build a `Caller` and need no change.

## Decisions

All *by default (recommendation)* unless marked.

### 1. JSON shape

- Options: (a) a new key `{"clients": [...]}`; (b) an array of entries
  `[{"client":..},{"profile":..}]`; (c) the existing keys, each taking
  a string or a list: `{"client": ["a","b"]}`, `{"profile": "remote"}`.
- **Choice (c):** old files are valid as they are, no second spelling
  for one meaning, it reads like `Selector`'s lists (`rules.go:257-266`).
  (b) changes the type of `clients` and is more to hand-edit.
- Go: `type Names []string` with `UnmarshalJSON` (string or list) and
  `MarshalJSON` (one entry as a string, more as a list);
  `Clients{Profile Names; Client Names}`, `omitempty` kept.
- Profile beside client: stays refused. Union and intersection are both
  plausible readings; a wrong guess on a security path opens. A refusal
  can be lifted later, a stored meaning cannot be changed.
- Empty list `[]`: refused, or deleting the last id would turn the rule
  into "every local client", widening it by deletion. Absent and `""`
  read as today.
- Duplicates and `""` in a list: refused, as an id used twice is
  (`rules.go:690`).
- Unknown ids: accepted as today; `validateClients` knows no grants
  (`rules.go:741-749`); the page shows the raw id (`airlock-rules.ts:712`).
- Order: kept as written.

### 2. Semantics

- A list is a union: `applies` holds when `slices.Contains(c.Client,
  to.Client)` or `slices.Contains(c.Profile, to.Profile)`; both empty
  falls to today's last line (`rules.go:249`).
- Invariant, `applies`: a rule with a non-empty list counts for exactly
  the callers it lists, whatever its effect; only a rule naming nobody
  opens to local alone and denies for all.
- Invariant, `Opens`: `named` becomes `len(Client)+len(Profile) > 0`
  (`rules.go:201`); a non-local caller is opened to only by an enabled
  rule whose list holds its id or profile, for a class that is not
  `LocalOnly`.
- `matches`, `Unfiltered`, `Readable` call `applies`, no change
  (`rules.go:488, 585, 618`).

### 3. Compatibility

- Old files open under their recorded hash (`Open` hashes bytes).
- With one entry as a string, an old set re-encodes to identical bytes:
  the preset hash and `TestCheckAnswersTheHashApplyRecords`
  (`rulestore_test.go:503`) stay; a set without lists stays readable by
  an older version.
- A set with a list breaks an older version closed (findings);
  `docs/rules.md` and the CHANGELOG say so.
- The file's `version` stays: the format only grew.
- `setWhom` writes the same canon, or the "changed" mark, which compares
  `JSON.stringify` (`airlock-rules.ts:708`), flags untouched rules.

### 4. ADR

- **New ADR 0040, "A rule names a list of clients"**: amends ADR 0007's
  Clients paragraph, cites ADR 0023 decision 7 as unchanged. An
  amendment section would hide an owner decision.
- Better than the comparison targets: *to be supplied by the ADR's
  author* (Fable read no comparison target).
- Better than before: one rule replaces N copies that drift apart; an
  empty list can no longer widen.
- The right cut: the meaning sits in `Clients.applies` alone; store,
  gate and panel untouched.

### 5. Page

- `rule-text.ts:168-201`: `Whom` becomes `every | profiles: string[] |
  clients: string[]`; `whom()` reads a string or a list; `setWhom`
  writes the canon.
- Editor (`airlock-rule-form.ts:208-259`): the three segments stay;
  "Profile" becomes two checkboxes, "Client" a checkbox list of the
  approved ids plus named-but-unknown ids, at least one ticked.
- An id that holds a remote grant is labelled so; `closedToRemote`
  (`airlock-rule-form.ts:352-358`) fires when the profiles include
  `remote`.
- Summaries `airlock-rules.ts:41-46, 709-715` join the names;
  `web/src/api.ts:714` becomes `string | string[]`; i18n keys
  `rules.whom.clients`, `rules.whom.profiles`, `rules.form.whom.client`
  in `en.ts:273-275, 363-366`, `de.ts:274-276, 365-368`.
- What-if, in force, draft effects, Unopened: no server change (they
  decide through `Caller`). *Unverified:* how the draft diff's `normal`
  compares rules (`draft.go:366`); check it holds for slices.

### 6. Guards

| Test | Package | Bite line |
| --- | --- | --- |
| `TestARuleForAListOfClientsAppliesToEachNamedAndToNoOther` | `internal/rules` | `slices.Contains(c.Client, …)` in `applies` |
| `TestOpensCountsAListOnlyForTheCallersItNames` | `internal/rules` | the `named` condition (`rules.go:201`) |
| `TestAnEmptyListOfClientsIsRefusedAndNotReadAsEveryClient` | `internal/rulestore` | the empty-list refusal in `Names.UnmarshalJSON` |
| `TestAListNamingAClientTwiceOrAProfileBesideAClientIsRefused` | `internal/rules` | the duplicate check; `rules.go:743-744` |
| `TestAStoredSetOfTheOldShapeIsReadAndDecidesAsBefore` (literal old bytes) | `internal/rulestore` | the string branch of `UnmarshalJSON` |
| `TestASetOfSingleClientsIsStoredInTheBytesItHadBefore` | `internal/rulestore` | the one-entry branch of `MarshalJSON` |
| `TestServedRuleForAListOfClientsOpensToEachNamedRemoteClientAndToNoOther` (a third remote client: `deny`, no rule) | `cmd/ha-airlock` | `Client: principal.Client` (`gate.go:377`) |
| `TestServedListNamingOnlyALocalClientOpensNothingToARemoteClientOfAnotherId` (refused, marked Unopened) | `cmd/ha-airlock` | the fall-through `to.Profile == ProfileLocal \|\| effect == Deny` reached for a non-empty list |
| `TestServedRuleNamingAClientCountsForEachProfileItHoldsAGrantIn` (pins today's meaning; fixture as `inforce_test.go:447`) | `cmd/ha-airlock` | the membership line; depends on the open question below |
| `TestThePageMarksARemoteGrantUntilAListNamesIt` (extends `remote_test.go:171`) | `cmd/ha-airlock` | `rules.Opens` in `clients.go:102` |
| `TestServedListRuleCheckedByThePageIsAppliedUnderTheSameHashAndReadBackAsWritten` | `cmd/ha-airlock` | `Names.MarshalJSON` |
| whom reads a string and a list; setWhom writes one as a string, several as a list | `web` (vitest) | the canon branch in `setWhom` |

The first cmd test crosses the `setRules` and `authorize` seam
(`remote_test.go:174-175`). *Unverified:* how a test learns the
client ids.

### 7. Measurement on the test instance

- Setup: the built server, clients A (local), B (remote), C (remote);
  one rule `client: [A, B]`, allow `read`.
- Measure: `states_get` answers A and B; C in the same run is refused,
  audit `deny`, no rule.
- Negative control: the set without B; B is refused and the page marks
  it Unopened.
- Compatibility: the new binary on a data directory the current release
  wrote: same hash in the status, store not broken, same decisions.

### 8. PR cut

- **PR 1:** ADR 0040, `internal/rules`, the `internal/rulestore` tests,
  the cmd guards, the page's read side (`rule-text.ts`, both summaries,
  `api.ts`). The read side ships here because `whom()` shows a list rule
  as "every local application" today (`rule-text.ts:175`). Until PR 2
  the form answers "edit as text" for more than one entry.
- **PR 2:** the multi-select editor, i18n, the remote-grant label, the
  web tests.
- **As built (by default, recommendation):** one PR. The editor was the
  smaller part once the read side changed (`Whom` holds lists for both),
  and an intermediate page that answers "edit as text" would have shipped
  a step back.
- Docs in PR 1: `docs/rules.md:137-152`; one sentence in ADR 0007's
  Clients paragraph pointing to 0040; `docs/adr/README.md`; CHANGELOG;
  `notes/decisions.md`.

## Open: one grant of a client

Should a rule be able to name a client in one profile only? Today
naming an id counts for its local and its remote grant, and the editor
does not show it. Recommendation: keep the id-only meaning in this
slice, guarded and labelled on the page; a later "profile beside client
means both must match" (as `Selector`'s fields) only narrows and fits
this shape without a format break. Asked of the owner, because a stored
meaning is hard to reverse.

**Owner chose (2026-12-19): the recommendation.** A rule names a client
by its id; the page labels every id that holds a remote grant, and
`TestServedRuleNamingAClientCountsForEachProfileItHoldsAGrantIn` pins it.

## Bite proofs

Each guard observed red with its line changed, then green again
(`go test -run '^Name$'` per guard; the line restored by the script):

| Guard | Line changed | Red with |
| --- | --- | --- |
| `TestARuleForAListOfClientsAppliesToEachNamedAndToNoOther` | `slices.Contains(c.Client, to.Client)` → `c.Client[0] == to.Client` | "the second client named, remote: deny, want allow" |
| `TestOpensCountsAListOnlyForTheCallersItNames` | the same line → `true` | "remote client-c: true, want false" |
| `TestAnEmptyListOfClientsIsRefusedAndNotReadAsEveryClient` | the empty-list check in `validateClients` → `false` | "an empty client list: <nil>, want ErrInvalid" |
| `TestAListNamingAClientTwiceOrAProfileBesideAClientIsRefused` | the empty-list check; the duplicate check | "an empty list of clients …"; "a client twice …", "a profile twice …" |
| `TestAStoredSetOfTheOldShapeIsReadAndDecidesAsBefore` | the string branch of `Names.UnmarshalJSON` | "cannot unmarshal string into Go value of type []string" |
| `TestASetOfSingleClientsIsStoredInTheBytesItHadBefore` | the one-name branch of `Names.MarshalJSON` | the hash differs from the old bytes' |
| `TestServedRuleForAListOfClientsOpensToEachNamedRemoteClientAndToNoOther` | `Client: principal.Client` (`internal/gate/gate.go`) → `""` | "…/a/metadata.json: served false, want true" |
| `TestServedListNamingOnlyALocalClientOpensNothingToARemoteClientOfAnotherId` | `!rules.Opens(set, caller)` (`internal/panel/clients.go`) → `set[:0]` | "the remote grant a list names is still marked" |
| `TestServedRuleNamingAClientCountsForEachProfileItHoldsAGrantIn` | membership `&& to.Profile == ProfileLocal` | "want the named client served in both profiles" |
| `TestServedListRuleCheckedByThePageIsAppliedUnderTheSameHashAndReadBackAsWritten` | `MarshalJSON` writes the first name for every list | the stored text |
| `TestANullAfterANameKeepsTheName` (Fable's read) | the `null` no-op in `Names.UnmarshalJSON` | "another local client: allow, want deny" |
| `TestAListNamingAClientTwiceOrAProfileBesideAClientIsRefused` | the empty-name check | "an empty client: Validate = <nil>, want ErrInvalid" |
| web: whom reads a string and a list; setWhom writes … | `written` returns the list always | 2 tests fail |

The old shape's bytes in `oldShape` were produced by `main` at ae88be9
encoding the set, not written by hand.

## Fable's read of the PR

Taken: (medium) the editor's check boxes are bound `live` and the last
one is disabled, so a box cannot show unticked a name the rule still
holds (traced from Lit's source by Fable, not run in a browser);
(low) `null` leaves a name as it left the string before; (low) ADR 0040
said an older server's broken store could be accepted, it cannot; (low)
the old-shape guard is renamed to what it does (`Check`, not `Open`).

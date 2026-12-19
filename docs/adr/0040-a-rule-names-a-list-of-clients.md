# ADR 0040: A rule names a list of clients

- **Status:** accepted, 2026-12-19
- **Decided by:** the owner (one rule for e.g. the local Claude Code and
  the remote Claude, instead of two copies); the shape and its refusals
  by default, as recommended (`notes/client-list-plan.md`)
- **Amends:** ADR 0007, its paragraph *Clients*; ADR 0023 decision 7
  stands unchanged

## Context

- A rule's `clients` was empty (every client, opening to the local
  profile only), one `profile`, or one `client`; both together are
  refused (`internal/rules/rules.go`, `validateClients`). ADR 0007 states
  "one approved client" without a reason, and ADR 0023 decision 7 asks
  only that a rule opening to a remote client "name its profile or the
  client".
- An owner who wants the same rule for two clients writes it twice; the
  copies drift apart when one is edited and the other forgotten.
- The rule store re-encodes every applied text and hashes the stored
  bytes (`internal/rulestore/rulestore.go`, `Apply`, `encode`); a file
  at rest is hashed as it lies (`Open`). Rule text does not enter the
  audit log, only the set's hash (`record`), so ADR 0037 does not bind
  the file's shape.
- A client is named by its id, which is matched without its profile
  (`Clients.applies`): one id can hold a local and a remote grant
  (`internal/panel/clients.go`), and a rule naming it counts for both.

## Decision

1. **`client` and `profile` each take a string or a list.** One name is
   stored as a string and more as a list (`rules.Names`, its
   `MarshalJSON`), so a set that names one client or profile per rule is
   stored in the bytes, and so under the hash, it had before, and a
   server older than this ADR still reads it. The file's `version` stays
   1: the format only grew.
2. **A list is a union.** A rule with a non-empty list counts for exactly
   the callers it lists, by id or by profile, whatever its effect: its
   `deny` binds those it names and no other. Only a rule naming nobody
   opens to the local profile alone and denies for every client, as
   before.
3. **ADR 0023 decision 7 holds per entry.** A caller of a profile other
   than local is opened to only by an enabled rule whose list holds its
   id or its profile, for a class that is not local-only
   (`rules.Opens`). A list of local clients opens nothing to a remote
   client of another id, and the page marks such a grant as before.
4. **What is refused:** an empty list (read as absent, it would turn a
   rule whose last name was deleted into a rule for every local client,
   wider by a deletion); a name twice; an empty name; an unknown profile;
   and, as before, a profile beside a client, since union and
   intersection are both plausible readings and a wrong guess on this
   path opens. A refusal can be lifted later; a stored meaning cannot be
   changed.
5. **A client is named by its id** (owner chose, 2026-12-19): a rule that
   names it counts for every profile it holds a grant in, as before. The
   page's editor labels an id that holds a remote grant. Naming one grant
   only is left open; "a profile beside a client means both must match"
   would only narrow and fits this shape without a format break.
6. **The page writes the store's canon** (`setWhom`): one name as a
   string, more as a list, never an empty list, so an untouched rule is
   not shown as changed. Its editor offers the profiles and the clients
   as check boxes; the last one cannot be unticked.

## Consequences

- A set holding a list is refused by a server older than this ADR (an
  unknown shape where a string was expected): its store reads as broken
  and refuses every call; accepting the file there fails as well, so
  only a reset or editing the file helps. Going back to an older version
  means removing the lists first.
- Store, gate and panel decide through `rules.Caller` and are unchanged;
  the meaning sits in `Clients.applies` alone.

## Better than others, better than before, the right cut

- **Better than the comparison targets?** Of those `CONCEPT.md` §8
  weighs, ha-mcp treats the authenticated client as trusted and Home
  Assistant's `mcp_server` offers one read-only switch and an admin
  check; neither decides per client, so a list of named clients has no
  counterpart there.
- **Better than before?** One rule replaces copies that drift apart, and
  an emptied list can no longer widen a rule.
- **Is the cut right?** Yes: the file keeps one spelling per meaning, old
  sets keep their bytes, and the meaning lives in one function the gate,
  the page's marks and the what-if all pass through.

## Guards

- `internal/rules`: `TestARuleForAListOfClientsAppliesToEachNamedAndToNoOther`,
  `TestOpensCountsAListOnlyForTheCallersItNames`,
  `TestAListNamingAClientTwiceOrAProfileBesideAClientIsRefused`.
- `internal/rulestore`: `TestAStoredSetOfTheOldShapeIsReadAndDecidesAsBefore`
  (the bytes the server stored before), `TestASetOfSingleClientsIsStoredInTheBytesItHadBefore`,
  `TestAnEmptyListOfClientsIsRefusedAndNotReadAsEveryClient`,
  `TestANullAfterANameKeepsTheName` (`null` leaves a name as it left the
  string before).
- `cmd/ha-airlock`: `TestServedRuleForAListOfClientsOpensToEachNamedRemoteClientAndToNoOther`,
  `TestServedListNamingOnlyALocalClientOpensNothingToARemoteClientOfAnotherId`
  (with the page's mark), `TestServedRuleNamingAClientCountsForEachProfileItHoldsAGrantIn`,
  `TestServedListRuleCheckedByThePageIsAppliedUnderTheSameHashAndReadBackAsWritten`,
  and the form's fixtures, now with a list (`TestFormFixturesCheckToTheSameRuleSet`).
- `web`: whom reads a string and a list; setWhom writes one as a string,
  several as a list.

Each was observed red with its production line removed
(`notes/client-list-plan.md`, *Bite proofs*).

## Measured

On the test instance (Home Assistant OS, amd64), 2026-12-19, with the
released App 0.107.0 updated from 0.106.0 through the Supervisor (no
build), its listener opened for the measurement and closed again after
it. Three clients, approved through the page, each named by a public
metadata document the App fetched: A
`https://claude.ai/oauth/claude-code-client-metadata` (local), B
`https://claude.ai/oauth/mcp-oauth-client-metadata` (remote), C
`https://vscode.dev/oauth/client-metadata.json` (remote). Each called
`states_get` on `input_boolean.ha_airlock_test`; the results below are
the audit log's records (seq 9–19) and the page's client list.

| Rule set in force (hash) | A | B | C | Page marks Unopened |
| --- | --- | --- | --- | --- |
| `read-everything`, `clients: {}` (`d7dde984…`) | allow, rule `read-everything` | deny, no rule allows it | deny, no rule allows it | B, C |
| `listed`, `client: [A, B]`, `read` (`c8b6044d…`) | allow, rule `listed` | allow, rule `listed` | deny, no rule allows it | C |
| control: `listed`, `client: [A]` (`730c2966…`) | allow, rule `listed` | deny, no rule allows it | deny, no rule allows it | B, C |

- **A list opens to each remote client it names and to no other:** B is
  allowed under `[A, B]` and refused under `[A]`, the same call in the
  same run; C, named by neither, is refused under both. The control row
  is the measurement's negative control: had the list not been read as a
  union, or had a remote client been opened by a list that names a local
  client only, B would not change between the second and the third row.
- **One name is stored as a string:** the control set was sent as the
  list `[A]`; the set read back holds `"client": "https://claude.ai/…"`,
  a string.
- **The new binary keeps the hash of an earlier data directory:** the
  rule set recorded `created` with `d7dde984…` by the first install
  (audit seq 3) was read by 0.107.0 under the same hash (seq 9), and the
  same text applied again after the measurement gave the same hash. That
  set names no client; a set of 0.106.0 holding `client` as a string was
  not on the instance, so its hash across the update is pinned by the
  tests above only.
- **Not measured:** the page's check boxes in a browser (the rule sets
  were sent to the page's interface, `/api/v1/rules/check` then
  `/api/v1/rules`, as the page sends them).

The instance was left as found: the rule set `read-everything`, no
client, no `public_url`.

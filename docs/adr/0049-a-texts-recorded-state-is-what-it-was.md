# ADR 0049 — A text's recorded state is what it was, and the logbook is cut like every read of the recorder

- **Status:** accepted, 2026-12-23
- **Amends:** ADR 0033 (decision 4: what counts as a password text),
  ADR 0036 (the logbook; a text's cut for every profile), ADR 0023
  (decision 3: `context_state`), ADR 0042 (the lineage's file)
- **Plan:** `notes/seam-hunt-reads-plan.md`, decisions 1 to 4

## Context

A hunt across slices that had each been reviewed alone found the state of
a text in password mode, which is its password, leaving on paths where
Home Assistant no longer calls it one. Core lines @357c709e39a.

- **The logbook, a text that is gone.** The recorder keeps a removed
  entity's rows, and `logbook/get_events` answers them without asking the
  registry (`components/logbook/helpers.py:49-59`), with the state
  (`processor.py:382-385`) and the state of the entity that caused the row
  (`:502-509`). The gate knew a password text by positive evidence only: an
  id without an entry and without a state had none, and a local client got
  the row.
- **History and logbook, a text switched to text mode.** The mode is an
  option of the helper (`components/input_text/__init__.py:52,64-66,172`);
  Core writes the new capabilities into the same entry
  (`helpers/entity.py:1259-1268`). The old rows stay, and the text read as
  plain.
- **`scene_get`.** A scene the editor captured keeps the state the text had
  then. The read asked for the mode of now, or got none.
- The logbook is a read of the recorder that ADR 0036 did not cut: a
  removed predecessor's rows came with it, which `history_read` withholds.

## Decision

1. **One notion: a text not known to be in text mode.**
   `rules.Target.Password` is true for an entity of the domains `text` and
   `input_text` unless the mode `text` is stated: by its entry's
   capabilities, or by its state where it has no entry. No capabilities, no
   state and any other value are a secret. Reads and the lock minimum ask
   this one field, so both fail closed together.
2. **A text's recorded rows leave from when ha-airlock first saw it
   readable, for every profile.** The lineage keeps whether the last read
   found the text secret, and when a read found it readable after that
   (`secret`, `unveiled`; file version 3). A text's cut is the latest of
   that time, its first observation, and the causes of ADR 0036 and 0042;
   while the record holds it as secret, or does not know it, it is now.
   Texts of an older file are taken over as secret, since that file did not
   say.
3. **The logbook is cut as the history is**, for every entity and every
   profile: an entry from before its entity's cut is left out (counted as
   `cut`), as is one of such an entity without a readable time. A text
   without a registry entry gives no entry at all: no event names its
   changes, and `history_read` refuses it as well. `context_state` carries no
   time of its own, so it is taken out where its entity has any cut; for a
   remote client every id has one, so it is given none. Without a lineage
   the logbook is refused (`lineage_unknown`).
4. **A capture is judged by its own mode.** `scene_get` returns a text's
   captured state only where the capture itself states the mode `text`, and
   the text is one by decision 1. A file read hides what stands under every
   text's id: it is redacted by its lines, which do not say which mode stood
   beside a state.

## Consequences

- A text's history from before the update is withheld for good, for a local
  client too: the record cannot say what mode it was in. The same holds for
  one from before ha-airlock first saw it.
- A local client loses the logbook's entries from before an entity was
  removed, given another entry or changed unheard, as it already loses the
  history; a removed entity's own entries from before its removal are among
  them.
- A file read hides a plain text's capture too; `scene_get` shows it.
- A text whose registry entry states no capabilities is a secret and under
  the lock minimum. Core writes them where a platform registers the entity
  (`helpers/entity_platform.py:1135-1140`); an entry made another way has
  none until the entity's first state.
- A binary older than this one sets the version 3 file aside and cuts every
  id (ADR 0042's precedent).

## Known weakness

- **A mode changed and changed back between two passes is not seen.** Each
  change of a registered text fires an event, and an event starts a pass
  after a short wait; a password mode that began and ended before it ran
  leaves no trace in the record.
- **What a text's state set elsewhere** is not a text's row: an automation
  that copies a password into a sensor or a message records it under that
  entity. ADR 0033 states it.
- **Denied and absent are told apart by a named call** where the rules allow
  *everything* and deny by label, area, device or integration: an id that
  does not exist matches only the allow, and the refusal names the missing
  entry. A client learns one bit per id it guesses, on record. Answering
  both alike would report every typing error as a prohibition; who wants an
  entity's existence hidden allows by label or area instead of *everything*
  (`docs/rules.md`).

## Better than others, better than before, the right cut

- **Better than others.** ha-mcp passes the recorder's answer on (ADR
  0036); Core's logbook answers from the recorder without asking what the
  entity was (Context).
- **Better than before.** Three notions of a password text (the gate's, the
  file read's, the write check's) are one, and what is not known is closed.
  Two reads of the recorder no longer answer differently about the same row.
- **The right cut.** The lineage already says from when an id's rows are its
  own; that a text's rows are readable is the same question. No tool knows
  of it: the gate cuts.

## Guards

`cmd/ha-airlock/secretstate_test.go`, on the server as `main` builds it:
`TestServedLogbookCarriesNoRowOfATextThatIsGone`,
`TestServedLogbookCutsAPredecessorsRows`,
`TestServedRowsOfATextThatWasAPasswordAreCutWhereItBecameReadable`,
`TestServedSceneReadLeavesOutATextNotKnownToBeReadable`,
`TestServedFileReadHidesEveryCapturedText`. `internal/gate`:
`TestTheLogbookWithoutALineageIsRefused`. `internal/lineage`:
`TestARecordOfVersion2TakesItsTextsOverAsSecret`,
`TestARenamedTextKeepsWhenItBecameReadable`.

## Measured

Test instance, Core 2026.12.3, 2026-12-23: an unreleased build of the tree
that became 0.113.0 (ADR 0043), against 0.112.3 on the same objects.

- **A password text removed, a plain one created under its id.** 0.112.3
  returned the removed text's values in `logbook_events` to a local client.
  The build returns no entry from before; after the plain text was set,
  history and logbook return the new value only.
- **A password text switched to text mode.** 0.112.3 returned the values it
  held before in `history_read`, `logbook_events` and `scene_get`. The build
  returns none.
- **The switch made while the build watched.** The value set before is
  withheld, the one set after is returned by both: Core's event for the
  changed mode reaches the watcher.

Not measured: a file read of a scene that captured a text; a state's cause
that lies before the window.

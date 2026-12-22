Status: done; depends on: none; one button on the Rounds page exports every started round's results as one CSV
Labels:

# 40: Export the results of the whole contest

**Goal:** the organizer gets every round's results in one file, easy to work with when publishing them to the
participants. Asked after the first demo to Emi.

## Done when
- One button downloads one CSV with the ranking of every started round, in the setup's order, each row carrying its
  round's name.
- Team name and participants' names are in separate columns, beside the rank, number, time, pieces placed and flagged.
- It opens in Excel in a French locale as the round export does, and its name carries the contest's.
- With open flags the export is not blocked: the button warns, and the file marks the flagged teams.
- The export of a single round stays, with the same columns: its format may change, nothing depends on it yet.
- A solo participant's team name is empty.

Covered by tests; `./test.sh` passes.

## Approach
- `exportRound` in `src/server/organizer_views.go` writes one round, with a single "Names" column: share the row writing.
- One table with a round column rather than a file per round: it can be filtered, sorted and pasted at once.
- Not a backup: the data folder is already copied for that (`docs/design.md`, Setup and its edits).

## State
Done 2026-12-22.

## Open questions
None. Settled 2026-12-22: the button goes on the Rounds page, near the round cards.

## Outcome
- Columns, for all the rounds and for one: round, rank, number, team name, participants (separated by commas), time,
  pieces placed, flagged. The file is `<contest name>-results.csv` (`-resultats.csv` in French).
- The button is at the right of the Rounds page's title, disabled until a round has started; the space at its left is
  for task 35's link. The warning ("Provisional: 2 open flags") and the button refresh apart: a clicked link keeps the
  focus, which stops the refresh of the part it is in.
- A team of one that was given a team name has it left empty too.
- As in the other CSV exports, a name starting with `=`, `+`, `-` or `@` is written as is, so a spreadsheet may read it
  as a formula.

Status: todo; depends on: 30_deepen_contest/07_open_points
Labels:

# 01: One finish or count, as it now stands

**Goal:** `contest` answers what a finish or count is now, corrections and decisions included; no caller works it out.

## Done when
- One lookup by ID in `contest` gives a finish or count as it now stands: which of the two it is, its number, its
  finish time, its version, and whether it is discarded, cancelled or accepted.
- No production code in `server` reads `State.Finishes`, `State.Counts` or `State.Decisions`.
- A finish that ignores its corrections cannot be mistaken for the current one.
- The Undo checks of `TestEachDecisionSaysWhatWasDecidedAndItsUndoPutsItBack` (`server/rounds_test.go:79`, `:88`) read
  the current time and number, and fail when Undo restores a wrong value (seen by breaking it once).
- Tests in `contest` cover a finish or count corrected, discarded, cancelled, accepted and added by hand.
- Pages unchanged; `./test.sh` passes.

## Approach
- Today `State.Finishes` holds uncorrected finishes whose `Time()` and `CurrentNumber()` look current; only the copies
  from `LiveFinishes` have the corrections.
- Corrections are applied or looked up by hand in `doDecide` (`organizer.go`), `teamItems`, `itemNumber`, `itemNumbers`,
  `newItemFix` (`log.go`) and `tapTimeIfChanged` (`organizer_views.go`). `itemLabel`, `eventKind` (`log.go`) and
  `flagLine` (`rounds.go`) read the maps too.
- `teamItems` and `itemNumbers` need the original number as well as the current one.
- `LiveFinishes` and `LiveCounts` should come from the same place as the lookup.

## State
Not started.

## Open questions
- The shape of the lookup: settle it before coding, as subtasks 2 and 6 build on it.

## Outcome
(filled when done)

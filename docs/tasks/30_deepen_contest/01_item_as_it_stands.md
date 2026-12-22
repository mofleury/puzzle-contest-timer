Status: active; depends on: 30_deepen_contest/07_open_points
Labels:

# 01: One report, as it now stands

**Goal:** `contest` answers what a finish or count is now, corrections and decisions included; no caller works it out.

## Done when
- `state.Report(id)` gives a finish or count as it now stands, in the shape of `DESIGN.md` (Report).
- `State.Finishes`, `State.Counts` and `State.Decisions` are private; tests read reports.
- "Item" is "report" in Go names, URLs (`/reports/{id}/...`), translation keys and `docs/design.md`. The log file's
  kinds and keys, the judge page and what phones store are unchanged; a test opens a log holding `item_accepted`.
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
- `LiveFinishes` and `LiveCounts` return `[]Report` from the same place as the lookup.
- Do the renaming apart from the change of shape, so that each can be reviewed.

## State
Not started.

## Open questions

## Outcome
(filled when done)

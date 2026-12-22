Status: done; depends on: 30_deepen_contest/07_open_points; state.Report gives a finish or count as it now stands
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
Done.

## Open questions

## Outcome
- `contest/report.go`: `Report`, `State.Report(id)`, `State.Reports()`, `LiveFinishes`, `LiveCounts`, `Elapsed`,
  `PiecesPlaced`. `Build` ends by bringing each report to how it now stands (`settleReports`, `contest/decisions.go`),
  so the state holds no uncorrected report. `contest/report_test.go` covers it, and opens a log holding `item_accepted`.
- `server` works out no correction by hand: `organizer.go`, `log.go`, `rounds.go` and `organizer_views.go` read reports.
- Renamed: `ReportOf`, `ReportEntry`, `ReportHistory`, `FlagByReport`, `ReportAccepted`, `ReportAcceptanceWithdrawn`,
  `Flag.ReportKind` and `Flag.ReportID`, the refusals `report_*`, `/reports/{id}/{action}`, the translation keys.

Differences from the sketch:
- `State.Finishes`, `Counts` and `Decisions` are gone rather than private: one private map of reports replaces them.
- `State.Reports()` is added, for the log's list of a team's reports, which shows those that no longer count.
- `State.Version(id)` is gone: `Report.Version` says it. `Elapsed` takes a time instead of a finish.
- Four translation keys keep "item", since they are named after the log's kinds: `log.kind.item_accepted`,
  `log.kind.item_accepted_count`, `log.kind.item_acceptance_withdrawn`, `log.filter.item_accepted`.

For later subtasks:
- `Report` does not hold the phone's clock gap, nor the time before a correction: read the event for those.
- `TimeChanged` stays true when a correction is undone, as before: the ranking then still shows the tap time.
- A cancel that names a count has no effect on it, but `ReportHistory` still shows its decisions as without effect; no
  page can send one (subtask 06 may settle it).

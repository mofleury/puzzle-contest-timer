Status: done; depends on: none; rounds CSV export and import on the Import and export tab, rounds matched by name
Labels:

# 20: Rounds CSV

**Goal:** the organizer exports and imports the contest's rounds as a CSV, so a contest starts from two files (rounds,
then teams) with no round typed by hand, and the teams file always names rounds that exist.

## Done when
- The Import and export tab exports and imports a rounds CSV, `round;pieces;time limit (minutes)`, one row per round,
  English titles whatever the page's language, in the same separator and encoding as the teams CSV.
- The import is the complete list of rounds, with a preview and nothing saved before it is confirmed; one refused
  line refuses the whole file. Rounds are matched by name, case aside:
  - a known round gets the file's pieces and time limit; a started round whose pieces or time limit change is refused
    with its line;
  - a new name adds a round;
  - a round missing from the file is deleted with its teams, as the Rounds tab's Delete does; a started round missing
    is refused;
  - the file's row order is the rounds' order.
- A round deleted with teams shows a clear warning in the preview, the round and its team count, before the
  confirmation: a name mistyped in the file would otherwise delete its teams unnoticed.
- Export then import of the same file previews as unchanged.
- English and French texts; `./test.sh` passes, with a test for each rule above.

## Approach
`contest.PlanRoundsImport` (new `src/contest/roundsimport.go`) and `Setup.ExportRoundRows`, after the teams'
`contest.PlanImport`; saving goes through `Store.ChangeSetup`. `parseImportRows` (`src/server/importcsv.go`) takes the
expected column titles so both files share it. Separate file rather than round columns in the teams CSV
(organizer, 2026-12-21): columns repeated on every participant's row could disagree, and changing a time limit would
touch every row. A rename cannot be expressed in the file (the name is the key): it reads as a round deleted and one
added, so renaming stays on the Rounds tab. The reasons are in `docs/design.md` (Setup and its
edits).

## State
Done; the organizer tried it with `dist/demo-rounds.csv` and the demo teams.

## Open questions
-

## Outcome
- `contest.PlanRoundsImport` and `Setup.ExportRoundRows` (`src/contest/roundsimport.go`); routes, preview and confirm
  in `src/server/importrounds.go`; the preview's `rounds_preview` in `src/web/templates/setup.html`.
- `parseCSV` and `writeCSV` (`src/server/importcsv.go`) now serve both files: columns by title in any order, comma
  or semicolon. The header refusal names the titles of the file at hand (`{titles}`).
- The Import and export tab has a Rounds panel then a Teams panel; the teams import, with no round yet, points to the
  rounds file.
- An added round never takes the ID of a round kept further down the file (`newRoundIDBeside`).
- For task 16: the demo needs a rounds file imported before the teams.

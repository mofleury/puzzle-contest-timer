Status: done; depends on: none; the teams CSV is round;team name;participant, teams found by name, numbers automatic
Labels:

# 13: CSV format review

**Goal:** the teams CSV is a format the organizer is happy to fill in a spreadsheet and import, and the import's
refusals read cleanly.

## Done when
- The organizer has looked at an export and a filled-in template, and the format is settled with them: column titles
  (English `round;team name;participant` whatever the page's language), separator and encoding (`;` and a UTF-8 byte
  order mark for a French Excel), one row per participant, the round by its name.
- The file has no number column (organizer, 2026-12-21; reasons in `docs/design.md`, Setup and its edits):
  - a team is found again by its round and team name, case and spaces aside, and keeps its number; a new team gets
    an automatic number in its round's hundreds;
  - a blank team name means a team of one, found by its round and participant; several rows naming no team are as
    many teams;
  - a team name is unique within its round, and a team of two or more has a name: the import refuses otherwise with
    the line, and so does the Teams tab (and the store), so every export imports back;
  - a team of a started round renamed in the file reads as missing and is refused, its message pointing to the
    Teams tab.
- The rough edges left when the CSV round trip was built (task 08) are fixed:
  - the refused lines' table repeats the line number, since each message starts with "Line N:" too;
  - a team of a started round missing from the file is reported only once no line has an error, so it can appear
    after the others are fixed: every refusal shows at once.
  (The third, a team moved into a started round refused with the generic message, goes away with the numbers: a move
  is a team removed and one added, and adding a team to a started round is allowed.)
- An import deletes the participants it leaves in no team, listed in the preview as participants removed, so a name
  corrected in the file replaces the old one (organizer, 2026-12-21; the import kept them until now).
- `./test.sh` passes, with a test for each rule of the format, each rough edge and the participants removed.

## Approach
Start from the organizer's look at the format: the changes it brings may touch the same code. The import is
`contest.PlanImport` (`src/contest/csvimport.go`) and `src/server/importcsv.go`; its reasons are in `docs/design.md`
(Setup and its edits).

## State
Done; the organizer checked the export, the template and the import (2026-12-21).

## Open questions
-

## Outcome
The teams CSV is `round;team name;participant`: a team is found again by its round and team name, or, with no team
name, as a team of one by its participant, and keeps its number; new teams get automatic numbers in their round's
hundreds; a number column in an old file is ignored. `Setup.check` refuses a team of several without a name and a
team name used twice in a round, so the Teams tab follows the same rules and every export imports back. The import
deletes participants left in no team. The refused lines are a plain list, all shown at once. Code:
`src/contest/csvimport.go` (`PlanImport`, `teamKey`), `src/contest/setup.go`, `src/server/importcsv.go`; reasons in
`docs/design.md` (Setup and its edits). For task 16: the demo teams CSV uses these columns, with team names for every
team of two or more.

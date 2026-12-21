Status: todo; depends on: none
Labels:

# 13: CSV format review

**Goal:** the teams CSV is a format the organizer is happy to fill in a spreadsheet and import, and the import's
refusals read cleanly.

## Done when
- The organizer has looked at an export and a filled-in template, and the format is settled with them: column titles
  (today English `number;round;team name;participant` whatever the page's language), separator and encoding (`;` and
  a UTF-8 byte order mark for a French Excel), one row per participant, the round by its name.
- The three rough edges left when the CSV round trip was built (task 08) are fixed:
  - the refused lines' table repeats the line number, since each message starts with "Line N:" too;
  - a team of a started round missing from the file is reported only once no line has an error, so it can appear
    after the others are fixed: every refusal shows at once;
  - a team moved into a started round is refused by the store with the generic message, not by the preview with its
    line.
- An import deletes the participants it leaves in no team, listed in the preview as participants removed, so a name
  corrected in the file replaces the old one (organizer, 2026-12-21; the import kept them until now).
- `./test.sh` passes, with a test for each rough edge and for the participants removed.

## Approach
Start from the organizer's look at the format: the changes it brings may touch the same code. The import is
`contest.PlanImport` (`src/contest/csvimport.go`) and `src/server/importcsv.go`; its reasons are in `docs/design.md`
(Setup and its edits).

## State
Not started.

## Open questions
- What the organizer finds when filling in the template.

## Outcome
(filled when done)

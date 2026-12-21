Status: active; depends on: none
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
Built and tested (`./test.sh` passes): the number column is gone (a number column in an old file is ignored), teams
are found by round and team name or sole participant, the two team name rules are in `Setup.check` (so the Teams tab
refuses them too), the participants left in no team are removed and listed in the preview, the refused lines are a
plain list, and a started round's missing team is listed with the line errors. No migration of saved setups: still
in alpha, nobody has used the app (organizer, 2026-12-21). `Setup.WithTeam` names a team of several after its members.
Left: the organizer's look at an export and a filled-in template, and the wording of the new texts.

## Open questions
- What the organizer finds when filling in the template.

## Outcome
(filled when done)

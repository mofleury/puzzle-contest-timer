Status: todo; depends on: 08_organizer_rework/04_setup_tooling/01_setup_pages
Labels:

# 02: CSV round trip

**Goal:** export the setup, edit it in a spreadsheet, import it again, seeing what changes before anything is saved.

## Done when
- Export gives the full list of teams, one row per participant (`docs/design.md`, Setup and its edits); with no data
  yet, a blank CSV with only the headers, as a template.
- Import shows a preview of what changes (teams and participants added, changed, removed; rows refused and why) and
  saves only once confirmed; rows breaking the edit rules on started rounds are refused in the preview.
- An export imported unchanged changes nothing.
- Today's CSV import is replaced.
- `./test.sh` passes, with a chromedp test of import, preview and confirm.

## Approach
In the Import and export tab of 01. The import builds the next whole `Setup` and saves it through
`contest.Store.ChangeSetup`, which checks every rule; its refusals carry no CSV line number, so the preview needs its
own per-line checks first (`08_organizer_rework/03_setup_storage`, Outcome).

## State
Not started.

## Open questions
-

## Outcome
(filled when done)

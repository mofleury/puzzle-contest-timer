Status: todo; depends on: 08_organizer_rework/11_setup_details, 08_organizer_rework/12_date_fields_in_french
Labels:

# 01: Setup pages

**Goal:** the organizer adds, edits and removes the contest, its rounds, participants and teams by hand, a page per
thing (`DESIGN.md`, The setup is a page per thing).

## Done when
- Setup's sub-tabs: Contest and rounds, Teams, Participants, Import and export (filled by 02), Badges (filled by 03).
- Teams and Participants: a list with search (and a round filter for teams) beside the selected item's panel; with
  nothing selected, the panel says what to do (S2).
- Participants added only in their tab, a name already taken warning; the team panel assigns existing participants by
  name, suggestions showing their other teams.
- A team saved with an explicit button and checked as a whole; contest and round fields saved as they are left; every
  save offers Undo; an unsaved team edit handled as `08_organizer_rework/11_setup_details` settles.
- What is locked once a round has started shows greyed with its reason (`docs/design.md`, Setup and its edits).
- New team numbers and the Practice round as `08_organizer_rework/11_setup_details` settles; date and time fields as
  `08_organizer_rework/12_date_fields_in_french` found.
- Today's Setup forms are removed.
- `./test.sh` passes, with chromedp tests of adding a participant, a team with members, an edit refused on a started
  round, and Undo.

## Approach
Built on the store of `08_organizer_rework/03_setup_storage`, whose edit rules refuse with a code the page words.

## State
Not started.

## Open questions
- The team panel when the participant is missing: a way to add them without leaving the team being edited, if the
  organizer finds the trip to the Participants tab too long once the pages are built. Ask after trying them.

## Outcome
(filled when done)

Status: todo; depends on: 08_organizer_rework/03_setup_storage, 08_organizer_rework/05_in_round_redesign, 08_organizer_rework/07_prototypes
Labels:

# 04: Setup tooling

**Goal:** the organizer sets up and changes the contest's participants, teams and round entries easily, by hand or by
spreadsheet.

## Done when
- Pages to add, edit and remove participants, teams and their round entries, and rounds, in English and French,
  following `UX_GUIDELINES.md`.
- A CSV round trip: export the setup, edit it in a spreadsheet, import it again with a preview of what changes before
  anything is saved.
- With no data yet, the export gives a blank CSV with only the headers, as a template to fill in.
- Badges follow the new model.
- The setup findings of `08_organizer_rework/02_ux_review` are addressed, or written down as not addressed, with the
  reason.
- `./test.sh` passes, with chromedp tests of the main flows.

## Approach
Build what the setup prototype of `08_organizer_rework/07_prototypes` settled (`DESIGN.md`, The setup is a page
per thing), inside the shared header and views of
`08_organizer_rework/05_in_round_redesign`.

## State
Not started.

## Open questions
- Numbers: a new team gets the smallest unused number of the contest (`docs/design.md`), so a team added to Duos can
  get 63 among Solo's numbers. Keep it, or number by round (a range per round)? To check with the organizer.
- An edit in progress in the team panel when another team is picked or the tab changes: the prototype drops it
  silently, which breaks "nothing is lost silently". Ask, keep it as a draft, or save it?
- The Practice round and its practice badges (`docs/design.md`) were not in the prototype: where they show in Rounds
  and Badges.
- The team panel when the participant is missing: a way to add them without leaving the team being edited, if the
  organizer finds the trip to the Participants tab too long on the day.
- Date and time fields follow the browser's locale: check them in a French browser.

## Outcome
(filled when done)

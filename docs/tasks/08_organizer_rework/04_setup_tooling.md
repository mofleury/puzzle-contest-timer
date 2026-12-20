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
Build what the setup prototype of `08_organizer_rework/07_prototypes` settled, inside the shared header and views of
`08_organizer_rework/05_in_round_redesign`.

## State
Not started.

## Open questions
-

## Outcome
(filled when done)

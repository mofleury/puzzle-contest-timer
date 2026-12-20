Status: todo; depends on: 08_organizer_rework/03_setup_storage, 08_organizer_rework/07_prototypes
Labels:

# 05: In-round redesign

**Goal:** the organizer's views for the contest day are organized by job, following `DESIGN.md` (In-round views by
job): the rounds to run and settle, judges and devices, and the log for investigating.

## Done when
- The views are built as settled, in English and French, following `UX_GUIDELINES.md`, and `docs/design.md`
  (Organizer views) describes them.
- Each in-round finding of `08_organizer_rework/02_ux_review` (L1 to L15) is fixed, or written down as not fixed, with
  the reason.
- The judge page no longer says "participant" for a team's number ("Participant ›", "En attente d'un participant"):
  a participant is now a person (`GLOSSARY.md`). Wording checked with the organizer, since judges are trained on it.
- The missing closing brace of `.log-table pre` in `static/style.css` is fixed.
- `./test.sh` passes, with chromedp tests of the main flows.

## Approach
Build what the rounds-view prototype of `08_organizer_rework/07_prototypes` settled (`DESIGN.md`); judges and
devices, and the log, follow from it. This task sets the shared header and views that the setup pages of
`08_organizer_rework/04_setup_tooling` then fit into. Split into subtasks if the build is large.

## State
Not started. The direction is set in `DESIGN.md`; waits on the prototype and the setup storage.

## Open questions
-

## Outcome
(filled when done)

Status: todo; depends on: 08_organizer_rework/03_setup_storage, 08_organizer_rework/07_prototypes, 08_organizer_rework/08_prototypes_judges_and_log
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
- The to-do list stays workable when a big round reaches its time limit: checked with 60+ teams in a round and 40 of
  them with neither a finish nor a count, the flags still in view without scrolling past those teams.
- The missing closing brace of `.log-table pre` in `static/style.css` is fixed.
- `./test.sh` passes, with chromedp tests of the main flows.

## Approach
Build what the prototypes of `08_organizer_rework/07_prototypes` and `08_organizer_rework/08_prototypes_judges_and_log`
settled (`DESIGN.md`). This task sets the shared header and views that the setup pages of
`08_organizer_rework/04_setup_tooling` then fit into. Split into subtasks if the build is large.

## State
Not started. The direction is set in `DESIGN.md`; waits on the prototype and the setup storage.

## Open questions
- The Journal's tabs follow how the logs are split by round, which the organizer settles in a coming task; until
  then the tab of an event is its round, or that of its item's current number (a finish for 42 corrected to 24 is
  Solo's).
- A judge counts as silent after how long without a message while a round runs (the prototype: 10 min)?
- Where the judges' display leaves room for New PIN and sign-out: only on the dashboard, not on the full-screen display
  turned toward judges.
- Order of the to-do list: the prototype puts unknown numbers first, then each round's flags, then its teams with no
  result; or newest first, or by kind?
- A to-do line once decided: gone at once with Undo in a passing message (the prototype), or kept greyed out until the
  next refresh so the list does not jump under the organizer's finger?
- The live refresh with a decision panel open (finding L9): the open line and what is typed in it must survive a
  refresh while the rest of the list updates.
- Wording of the to-do tags and buttons ("Ni arrivée ni décompte", "Décider…", "Ajouter…"), checked with the
  organizer.
- Teams with neither a finish nor a count, at the time limit of a big round: dozens of lines appear at once, expected
  work (the judges are counting them right then) that buries the flags. The prototype had 5, so it did not show.
  Options: one line per round that unfolds ("Solo : 23 équipes encore à décompter"), flags always first, or those
  lines held back for a few minutes after the time limit. Settle with the organizer, on the prototype if needed.

## Outcome
(filled when done)

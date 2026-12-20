Status: todo; depends on: 08_organizer_rework/02_ux_review, 08_organizer_rework/03_setup_storage
Labels:

# 05: In-round redesign

**Goal:** the organizer's views for the contest day are organized by job, following `DESIGN.md` (In-round views by
job): the rounds to run and settle, judges and devices, and the log for investigating.

## Done when
- A throwaway prototype of the rounds view (`prototype` skill), with two rounds running in parallel, is checked with
  the organizer before the build; what it settles is written in `DESIGN.md`.
- The views are built as settled, in English and French, following `UX_GUIDELINES.md`, and `docs/design.md`
  (Organizer views) describes them.
- Each in-round finding of `08_organizer_rework/02_ux_review` (L1 to L15) is fixed, or written down as not fixed, with
  the reason.
- The judge page no longer says "participant" for a team's number ("Participant ›", "En attente d'un participant"):
  a participant is now a person (`GLOSSARY.md`). Wording checked with the organizer, since judges are trained on it.
- The missing closing brace of `.log-table pre` in `static/style.css` is fixed.
- `./test.sh` passes, with chromedp tests of the main flows.

## Approach
Prototype the rounds view first: it carries the open questions (parallel rounds, how much ranking, the to-do list
after the time limit). Judges and devices, and the log, follow from it. Split into subtasks after the prototype if
the build is large.

## State
Not started. The direction is set in `DESIGN.md`; the prototype comes first.

## Open questions
- Two running rounds: side by side, or tabs with each tab showing its state and open flags?
- How much ranking the rounds view shows, since the big screen shows it: the top few, or the full list folded?
- Where unknown-number flags (no round) go: in every running round's to-do, or a place of their own?

## Outcome
(filled when done)

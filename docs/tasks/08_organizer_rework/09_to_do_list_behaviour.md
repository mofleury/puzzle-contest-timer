Status: done; depends on: none; order: unknown numbers, then each round's flags oldest first, then its teams with no result; a decided line greys in place with Undo until the next refresh; no silent-judge status
Labels:

# 09: To-do list behaviour

**Goal:** the behaviour of the rounds view's to-do list and the judges' status is settled with the organizer, so
`08_organizer_rework/05_in_round_redesign` builds it without guessing.

## Done when
- Each question below has the organizer's answer, written in `DESIGN.md` (The rounds view is one to-do list; Judges
  and devices is a dashboard) with its reason.

## Approach
A conversation with the organizer: needs the `grilling` skill (and `domain-modeling` for any new term). The prototype
on branch `prototype/organizer-views` can be shown to react to.

Questions (moved from `08_organizer_rework/05_in_round_redesign`):
- Order of the to-do list: the prototype puts unknown numbers first, then each round's flags, then its teams with no
  result; or newest first, or by kind?
- A to-do line once decided: gone at once with Undo in a passing message (the prototype), or kept greyed out until the
  next refresh so the list does not jump under the organizer's finger?
- A judge counts as silent after how long without a message while a round runs (the prototype: 10 min)?

## State
Done.

## Open questions
-

## Outcome
The organizer's answers (2026-12-20) are in `DESIGN.md`: The rounds view is one to-do list (order, decided lines) and
Judges and devices is a dashboard (no silent-judge status: phones never poll, so silence means nothing). Updated to
match: `05_in_round_redesign/01_shared_frame`, `02_rounds_view`, `03_judges_and_devices`.

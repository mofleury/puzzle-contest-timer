Status: todo; depends on: 34_ux_review_fixes/03_big_screen_log_rounds
Labels:

# 35: Start several rounds at the same time

**Goal:** the organizer starts several rounds with one action and one start time, such as the categories (solo, duos,
teams) that play together. Asked after the first demo to Emi.

## Done when
- First, a small throwaway prototype of the Rounds page with a few variants, from which the user picks. What follows is
  the starting proposal; the choice replaces it here.
- The start dialog of a round lists the other rounds not started yet, unticked; those ticked start with it.
- Rounds started together have exactly the same start time in the log, and all start or none does.
- Starting one round alone takes the same taps as today; with no other round waiting, the dialog shows no list.
- The dialog says how many rounds and teams start.
- A round started meanwhile from another page keeps its start.

Covered by tests; `./test.sh` passes.

## Approach
- Prototype with the `mattpocock-skills:prototype` skill: compare at least the list in the start dialog, a selection on
  the round cards, and a separate "Start several rounds" action, with three and six rounds waiting, at 1024×768 in
  French. Look for: no round started by mistake, a single start as quick as today, clear sight of what is about to
  start.
- Each category stays a round of its own, with its ranking, time limit and start correction: no new "category" notion.
- `doStartRound` in `src/server/admin.go` records one round. `recordAll` in `src/contest/store.go` writes all or none but
  reads the clock for each event: the events of one call need a single time.
- Dialog: `src/web/templates/rounds.html`, `start-dialog`.

## State
The prototype goes first, on the branch `prototype/start-rounds-together`; it does not wait for 34/03, which edits the
same round cards. The real change does.

## Open questions
- Does a start correction of one of these rounds offer to correct the others too? Default: no, one at a time.

## Outcome
(filled when done)

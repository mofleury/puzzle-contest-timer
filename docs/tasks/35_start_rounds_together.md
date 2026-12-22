Status: todo; depends on: 34_ux_review_fixes/03_big_screen_log_rounds
Labels:

# 35: Start several rounds at the same time

**Goal:** the organizer starts several rounds with one action and one start time, such as the categories (solo, duos,
teams) that play together. Asked after the first demo to Emi.

## Done when
- The start dialog lists the round itself first, ticked and locked, then the other rounds not started yet, unticked, each
  with its teams and time limit; those ticked start with it.
- The title, the totals and the start button say how many rounds start; the start button does not move while ticking.
- While two rounds or more are waiting, a quiet link by the cards, "Démarrer plusieurs manches ensemble…" ("Start several
  rounds together…"), opens the same dialog with nothing ticked or locked, its start button disabled until a round is
  ticked. It makes the common start known before any start (settled 2026-12-22); it looks like text, not a button.
- When a participant is in several of the rounds about to start, the dialog names them and the rounds. It is a warning: the
  start is never blocked.
- Rounds started together have exactly the same start time in the log, and all start or none does.
- Starting one round alone takes the same taps as today; with no other round waiting, the dialog shows no list.
- A round started meanwhile from another page keeps its start, and the others chosen still start.

Covered by tests; `./test.sh` passes.

## Approach
- Settled 2026-12-22 on a prototype of three variants (branch `prototype/start-rounds-together`,
  `prototypes/start_rounds_together/index.html`): variant A, the list in the start dialog. Set aside: ticking on the cards
  (takes room, a forgotten tick blocks the single starts) and a separate dialog (a second way to do the same). The locked
  first row and the warning are not in the prototype.
- The dialogs are outside the part of the page that refreshes: a round started or added elsewhere must not stay wrong in
  the list.
- Each category stays a round of its own, with its ranking, time limit and start correction: no new "category" notion.
- `doStartRound` in `src/server/admin.go` records one round. `recordAll` in `src/contest/store.go` writes all or none but
  reads the clock for each event: the events of one call need a single time.
- Dialog: `src/web/templates/rounds.html`, `start-dialog`.

## State
Prototype done, variant chosen; the real change is not started.

## Open questions
- Does a start correction of one of these rounds offer to correct the others too? Default: no, one at a time.

## Outcome
(filled when done)

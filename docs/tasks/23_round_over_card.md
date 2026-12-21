Status: todo; depends on: none
Labels:

# 23: Round over card

**Goal:** once a round's time limit is reached, its card in the organizer's rounds view stops its clock and warns only
while the round has open actions: a team without a final status (a finish or a count), or a flag not yet decided.

## Done when
- The card's clock of a round past its time limit stops at the time limit, both as rendered and in the page's ticking.
- A round past its time limit with a team lacking a finish or a count, or with an undecided flag, shows a warning
	saying what is left (teams without a final status, flags to decide).
- A round past its time limit whose teams all have a finish or a count and whose flags are all decided shows a calm
	"over" state, no warning or error styling.
- Both languages, and browser tests covering the stopped clock and both over states.

## Approach
- Today: `src/web/templates/rounds.html` (`round_cards`, stage `over`) keeps rendering `.Elapsed` with `data-clock`, and
	`src/web/static/rounds.js` `tickClocks` keeps counting every `[data-start-ms]` card; the stage line shows
	`rounds.stage_over` ("Time limit reached · started at {time}") with `.stage-over-text` / `.round-card.stage-over`
	styling (`src/web/static/style.css`), read as an error.
- Which teams lack a final status, and which flags are undecided: check what the ranking (`src/contest/ranking.go`),
	the flags (`src/contest/flags.go`) or the card's to-do count already compute before adding a new one.
- Decided: the stopped clock shows the round's end, its elapsed time frozen at the time limit (a 90-minute round
	reads 1:30:00), not the time the last team got its final status.
- Decided: an undecided flag keeps the warning up, even when every team has a finish or a count.
- Follow `UX_GUIDELINES.md` for the warning's look.

## State
Not started.

## Open questions
-

## Outcome
(filled when done)

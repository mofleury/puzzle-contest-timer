Status: done; depends on: none; Enter acts with the field's own button, and never discards
Labels:

# 26: Enter in a to-do panel's field acts with that field's button

**Goal:** pressing Enter in a field of a to-do line's panel does what the button beside the field does, never the
panel's first button.

## Done when
- On a `late` flag, a time typed then Enter corrects the time; the finish is not accepted.
- The same for each field with its own button (new number, new time, pieces): Enter acts with that button.
- Enter in the note accepts where the panel's main action is Accept, and does nothing in the other panels: a stray
	Enter never discards or corrects.
- Browser test: a `late` flag, a time typed, Enter, the time corrected and not accepted.

## Consequence
- A finish arrives after the time limit and is flagged `late`. The organizer opens the line, types the right time in
	the new time field and presses Enter, which feels natural. The finish is accepted with its old time instead:
	- the team ranks below every on-time finisher even if its right time is within the limit, so other ranks can be
		wrong too;
	- a count the team has is ignored, unflagged;
	- the flag is gone, and the CSV export has no mark. The line greys out as after a correction ("Accepted"). Only the
		ranking panel ("late, accepted") and the log show it; Undo is offered until the next reload.
- In the other panels (first button by flag):
	- `dup`, `unknown` (finish): Enter in the new number corrects the number, right by chance; Enter in the note sends
		an empty number, refused with an error.
	- `beforeStart`: Enter in the note corrects the time to the value already in the field: the line greys out, the
		finish still out of the ranking.
	- `counted`: Enter in the note sends a count with no pieces, refused with an error.
	- `hasFinish` and count flags with no field: Enter in the note discards the item.

## Approach
- Cause: Enter submits a form with its first submit button, whatever the field (HTML implicit submission), and
	`rounds.js` sends `event.submitter`. On a `late` flag (`src/web/templates/rounds.html`, the `data-decide` form)
	the first button is Accept, so Enter in the new time accepts the finish with its old time.
- The log's folds had the same problem: `src/web/static/log.js` sends such a submission again with the button of the
	field's own row (`.fold-row`), from the submit event. The to-do panel's rows are `.todo-field`. Share the fix or
	repeat it, whichever keeps each page's script standing alone (`CODING_CONVENTIONS.md`, Components).
- `rounds.js` posts with `fetch` rather than a page load: the submitter has to be right before `submit()` builds the
	request.

## State
Done.

## Open questions

## Outcome
`decidingButton` in `src/web/static/rounds.js` picks the button when a field has the focus: the one in the field's own
`.todo-field`, else the panel's primary button, else none. Repeated rather than shared with `log.js`, which posts by page
load. Browser tests in `src/server/organizer_browser_test.go`. The log's folds still discard on Enter in the note, whose
row holds Discard.
